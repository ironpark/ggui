package ui

import (
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// CarouselItemWidget is one slide. Basis is a fraction of the viewport.
type CarouselItemWidget struct {
	widgetseal.Impl
	props      property.Owner
	child      ggui.Widget
	basis      float64
	responsive func(ggui.Size) float64
}

func CarouselItem(child ggui.Widget) *CarouselItemWidget {
	return &CarouselItemWidget{child: child, basis: 1}
}
func (w *CarouselItemWidget) Basis(f float64) *CarouselItemWidget {
	defer property.Watch(&w.props, &w.basis)()
	w.basis = carouselBasis(f)
	return w
}

// BasisWhen computes a responsive fraction from the available viewport size.
func (w *CarouselItemWidget) BasisWhen(fn func(ggui.Size) float64) *CarouselItemWidget {
	w.responsive = fn
	return w
}
func (w *CarouselItemWidget) Layout(c ggui.Constraints, e ggui.Env) ggui.Size {
	defer w.props.Layout().EndLayout()
	return ggui.MeasureWidget(w.child, c, e)
}
func (w *CarouselItemWidget) Paint(d *ggui.Canvas, r ggui.Rect) { d.Paint(w.child, r) }
func carouselBasis(f float64) float64 {
	if math.IsNaN(f) || math.IsInf(f, 0) || f <= 0 {
		return 1
	}
	return min(f, 1)
}

// CarouselContentWidget groups slides for composition with Carousel.
type CarouselContentWidget struct {
	widgetseal.Impl
	items []ggui.Widget
	row   *widget.RowWidget
}

func CarouselContent(items ...ggui.Widget) *CarouselContentWidget {
	return &CarouselContentWidget{items: append([]ggui.Widget(nil), items...), row: widget.Row(items...)}
}
func (w *CarouselContentWidget) Layout(c ggui.Constraints, e ggui.Env) ggui.Size {
	return w.row.Layout(c, e)
}
func (w *CarouselContentWidget) Paint(d *ggui.Canvas, r ggui.Rect) {
	d.Paint(w.row, r)
}

// CarouselWidget is a clipped, draggable strip of arbitrary native widgets.
// Its binding selects a scroll snap (not necessarily an individual slide when
// several slides fit). Only visible slides paint or register input regions.
type CarouselWidget struct {
	widgetseal.Impl
	props                                      property.Owner
	inter                                      ggui.Interactive
	words                                      *Strings // the Strings of the last layout
	selected                                   ggui.Binding[int]
	items                                      []*CarouselItemWidget
	groups                                     rowGroups
	prev, next                                 *CarouselNavigationWidget
	vertical, rtl, loop, controls, dragEnabled bool
	rtlSet, gapSet                             bool // RTL and Gap were called; otherwise the Env and theme decide
	height, gap, align                         float64
	duration                                   time.Duration
	autoplay                                   time.Duration
	stopped, stopOnInteraction                 bool
	paused                                     bool // autoplay was paused when last painted
	onChange                                   func(int)
	env                                        ggui.Env
	theme                                      *theme.Theme
	reduced, canLoop                           bool
	viewport                                   ggui.Rect
	viewSize                                   ggui.Size
	starts, extents, snaps                     []float64
	layoutGen                                  uint64
	laidGen                                    []uint64
	slideNameFmt                               string
	slideNameCount                             int
	slideNames                                 map[int]string
	total, view, offset, from, target          float64
	began, lastAuto                            time.Time
	ready, dragging                            bool
	dragStart, dragOffset, lastDrag, velocity  float64
	dragTime                                   time.Time
}

// Carousel binds the selected snap to selected. Slides default to full width;
// wrap them with CarouselItem to set a smaller Basis. Navigation buttons reserve
// 48 logical pixels on either side, so controls never overflow their parent.
// Slides run in the Env's reading direction, two spacing units apart, unless
// RTL and Gap say otherwise.
func Carousel(selected ggui.Binding[int], items ...ggui.Widget) *CarouselWidget {
	property.Require(selected, "Carousel")
	c := &CarouselWidget{selected: selected, height: 240, gap: 16, align: .5, controls: true, dragEnabled: true, duration: 1800 * time.Millisecond, stopOnInteraction: true}
	c.inter.Role = ggui.RoleGroup
	c.inter.AutoKey()
	var add func(ggui.Widget)
	add = func(w ggui.Widget) {
		if w == nil {
			return
		}
		if group, ok := w.(*CarouselContentWidget); ok {
			for _, it := range group.items {
				add(it)
			}
			return
		}
		if it, ok := w.(*CarouselItemWidget); ok {
			c.items = append(c.items, it)
		} else {
			c.items = append(c.items, CarouselItem(w))
		}
	}
	for _, w := range items {
		add(w)
	}
	c.groups = make(rowGroups, len(c.items))
	c.prev, c.next = CarouselPrevious(c), CarouselNext(c)
	return c
}
func (c *CarouselWidget) Name(s string) *CarouselWidget { c.inter.SetName(s); return c }

// SetName implements Named.
func (c *CarouselWidget) SetName(s string) { c.inter.SetName(s) }

// HasName implements Named.
func (c *CarouselWidget) HasName() bool { return c.inter.HasName() }

// HitID implements ggui.Identified.
func (c *CarouselWidget) HitID() any { return c.inter.HitID() }
func (c *CarouselWidget) Height(h float64) *CarouselWidget {
	defer property.Watch(&c.props, &c.height)()
	c.height = max(0, h)
	return c
}
func (c *CarouselWidget) Vertical() *CarouselWidget { c.vertical = true; return c }

// RTL runs the slides right to left when v is true and left to right when
// it is false, whatever the Env's direction, which decides otherwise.
func (c *CarouselWidget) RTL(v bool) *CarouselWidget {
	defer property.Watch(&c.props, &c.rtl)()
	c.rtl, c.rtlSet = v, true
	return c
}
func (c *CarouselWidget) Loop(v bool) *CarouselWidget {
	defer property.Watch(&c.props, &c.loop)()
	c.loop = v
	return c
}
func (c *CarouselWidget) Controls(v bool) *CarouselWidget {
	defer property.Watch(&c.props, &c.controls)()
	c.controls = v
	return c
}
func (c *CarouselWidget) Draggable(v bool) *CarouselWidget {
	defer property.Watch(&c.props, &c.dragEnabled)()
	c.dragEnabled = v
	return c
}

// Gap sets the space between slides, which is otherwise two of the theme's
// spacing units.
func (c *CarouselWidget) Gap(g float64) *CarouselWidget {
	defer property.Watch(&c.props, &c.gap)()
	c.gap, c.gapSet = max(0, g), true
	return c
}

// Align sets snap alignment: 0 start, .5 center (default), 1 end.
func (c *CarouselWidget) Align(a float64) *CarouselWidget {
	defer property.Watch(&c.props, &c.align)()
	c.align = clamp(a, 0, 1)
	return c
}
func (c *CarouselWidget) Animation(d time.Duration) *CarouselWidget {
	defer property.Watch(&c.props, &c.duration)()
	c.duration = max(0, d)
	return c
}
func (c *CarouselWidget) Disabled(v bool) *CarouselWidget { c.inter.SetInert(v); return c }
func (c *CarouselWidget) BindDisabled(r ggui.Readable[bool]) *CarouselWidget {
	c.inter.BindInert(r)
	return c
}
func (c *CarouselWidget) OnChange(fn func(int)) *CarouselWidget { c.onChange = fn; return c }

// Autoplay advances at interval, pauses while hovered/focused, and respects
// reduced motion. User interaction stops playback until Play is called.
func (c *CarouselWidget) Autoplay(interval time.Duration) *CarouselWidget {
	defer property.Watch(&c.props, &c.autoplay)()
	c.autoplay = max(0, interval)
	return c
}
func (c *CarouselWidget) StopOnInteraction(v bool) *CarouselWidget {
	defer property.Watch(&c.props, &c.stopOnInteraction)()
	c.stopOnInteraction = v
	return c
}
func (c *CarouselWidget) Play()          { c.stopped = false; c.lastAuto = ggui.Now() }
func (c *CarouselWidget) Pause()         { c.stopped = true }
func (c *CarouselWidget) SnapCount() int { return len(c.snaps) }
func (c *CarouselWidget) Selected() int {
	if len(c.snaps) == 0 {
		return -1
	}
	return max(0, min(reactive.Peek(c.selected), len(c.snaps)-1))
}
func (c *CarouselWidget) CanPrevious() bool {
	return !c.inter.IsInert() && len(c.snaps) > 1 && (c.canLoop || c.Selected() > 0)
}
func (c *CarouselWidget) CanNext() bool {
	return !c.inter.IsInert() && len(c.snaps) > 1 && (c.canLoop || c.Selected() < len(c.snaps)-1)
}
func (c *CarouselWidget) Previous()          { c.scroll(c.Selected()-1, -1, true) }
func (c *CarouselWidget) Next()              { c.scroll(c.Selected()+1, 1, true) }
func (c *CarouselWidget) ScrollTo(index int) { c.scroll(index, 0, true) }
func (c *CarouselWidget) axis(p ggui.Point) float64 {
	if c.vertical {
		return p.Y
	}
	if c.rtl {
		return -p.X
	}
	return p.X
}
func (c *CarouselWidget) interact() {
	if c.stopOnInteraction {
		c.stopped = true
	}
	c.lastAuto = ggui.Now()
}
func (c *CarouselWidget) scroll(i, dir int, user bool) {
	if c.inter.IsInert() || len(c.snaps) == 0 {
		return
	}
	if user {
		c.interact()
	}
	n := len(c.snaps)
	if c.canLoop {
		i = (i%n + n) % n
	} else {
		i = max(0, min(i, n-1))
	}
	old := c.Selected()
	c.animate(c.snapTarget(i, dir))
	if old != i {
		setChanged(c.selected, i, c.onChange)
	}
}
func (c *CarouselWidget) snapTarget(i, dir int) float64 {
	v := c.snaps[i]
	if !c.canLoop {
		return v
	}
	v += math.Round((c.offset-v)/c.total) * c.total
	if dir > 0 && v < c.offset-.01 {
		v += c.total
	}
	if dir < 0 && v > c.offset+.01 {
		v -= c.total
	}
	return v
}
func (c *CarouselWidget) animate(target float64) {
	c.offset = c.position()
	c.from, c.target, c.began = c.offset, target, ggui.Now()
	if c.reduced || c.duration == 0 {
		c.offset = target
	}
}

// carouselSettle is how near its snap, in logical pixels, a glide stops.
const carouselSettle = .05

func (c *CarouselWidget) position() float64 {
	if c.dragging {
		return c.offset
	}
	if c.reduced || c.duration <= 0 || c.began.IsZero() {
		return c.target
	}
	t := clamp(float64(ggui.FrameTime().Sub(c.began))/float64(c.duration), 0, 1)
	// Closed form of Embla's 60 Hz spring (duration 25, friction .68).
	// This retains its glide without iterating physics steps or allocating.
	const friction = .68
	const trace = 1 + friction - friction/25
	root := math.Sqrt(trace*trace - 4*friction)
	r1, r2 := (trace+root)/2, (trace-root)/2
	a := (1 - friction/25 - r2) / (r1 - r2)
	remaining := a*math.Pow(r1, 108*t) + (1-a)*math.Pow(r2, 108*t)
	// Embla stops within a thousandth of a pixel: the glide's last half
	// second of frames, whole ones for a carousel filling most of the
	// window, creeping the last twentieth of a pixel, which no display
	// shows. It stops here within that twentieth.
	if t >= 1 || math.Abs((c.target-c.from)*remaining) < carouselSettle {
		return c.target
	}
	// Still gliding, so ask for the next frame; one at rest asks for none.
	ggui.Now()
	return c.target + (c.from-c.target)*remaining
}
func (c *CarouselWidget) Layout(con ggui.Constraints, e ggui.Env) ggui.Size {
	defer c.props.Layout().EndLayout()
	c.inter.Sync()
	c.env, c.theme, c.reduced = e, themeOf(e), e.ReducedMotion()
	c.words = stringsOf(e)
	if !c.rtlSet {
		c.rtl = e.Direction() == ggui.DirRTL
	}
	if !c.gapSet {
		c.gap = 2 * c.theme.Space
	}
	size := con.Constrain(ggui.Sz(bounded(con.MaxW, 416), c.height))
	oldView := c.view
	viewSize := c.fitViewport(size)
	c.starts = c.starts[:0]
	c.extents = c.extents[:0]
	c.snaps = c.snaps[:0]
	c.total = 0
	c.measureSlides(viewSize)
	c.placeSnaps()
	if !c.ready || oldView != c.view {
		if i := c.Selected(); i >= 0 {
			c.offset = c.snaps[i]
			c.target = c.offset
			c.from = c.offset
		}
		c.ready = true
		c.dragging = false
	}
	c.viewSize = viewSize
	c.layoutGen++
	if len(c.laidGen) != len(c.items) {
		c.laidGen = make([]uint64, len(c.items))
	}
	c.layoutVisibleSlides()
	side := carouselButtonSide(c.theme)
	c.prev.Layout(ggui.Tight(ggui.Sz(side, side)), e)
	c.next.Layout(ggui.Tight(ggui.Sz(side, side)), e)
	return size
}

// fitViewport sets the viewport the slides show through, size short of
// the gutters the buttons hang in along the carousel's axis, and is the
// viewport's size.
func (c *CarouselWidget) fitViewport(size ggui.Size) ggui.Size {
	th := themeOrDefault(c.theme)
	gutter := 0.
	if c.controls {
		// shadcn hangs the 28px buttons 48px outside the slides.
		gutter = carouselButtonSide(th) + 2.5*th.Space
	}
	if c.vertical {
		gutter = min(gutter, size.H/2)
	} else {
		gutter = min(gutter, size.W/2)
	}
	viewSize := size
	origin := ggui.Point{}
	if c.vertical {
		viewSize.H = max(0, size.H-2*gutter)
		origin.Y = gutter
	} else {
		viewSize.W = max(0, size.W-2*gutter)
		origin.X = gutter
	}
	c.viewport = ggui.Rct(origin, viewSize)
	c.view = viewSize.W
	if c.vertical {
		c.view = viewSize.H
	}
	return viewSize
}

// measureSlides records each slide's start and extent along the carousel's
// axis, and whether the slides are long enough to loop. Individual slides are
// laid out only when visible, avoiding O(N) layout work for offscreen slides.
func (c *CarouselWidget) measureSlides(viewSize ggui.Size) {
	maxExtent := 0.
	for _, it := range c.items {
		basis := it.basis
		if it.responsive != nil {
			basis = carouselBasis(it.responsive(viewSize))
		}
		extent := max(0, (c.view+c.gap)*basis-c.gap)
		c.starts = append(c.starts, c.total)
		c.extents = append(c.extents, extent)
		maxExtent = max(maxExtent, extent)
		c.total += extent + c.gap
	}
	c.canLoop = c.loop && len(c.items) > 1 && c.total-maxExtent >= c.view
}

func (c *CarouselWidget) layoutSlide(dst *ggui.Canvas, i int) {
	s := c.viewSize
	if c.vertical {
		s.H = c.extents[i]
	} else {
		s.W = c.extents[i]
	}
	dst.InternalMeasureChild(widgetseal.Token{}, c.items[i], ggui.Tight(s), c.env)
	if i < len(c.laidGen) {
		c.laidGen[i] = c.layoutGen
	}
}

func (c *CarouselWidget) layoutVisibleSlides() {
	if len(c.items) == 0 || c.view <= 0 {
		return
	}
	local := c.offset
	if c.canLoop && c.total > 0 {
		local = math.Mod(local, c.total)
		if local < 0 {
			local += c.total
		}
	}
	first := max(0, sort.SearchFloat64s(c.starts, local)-1)
	for step := 0; step < len(c.items); step++ {
		i := first + step
		cycle := 0.0
		if i >= len(c.items) {
			if !c.canLoop {
				break
			}
			i -= len(c.items)
			cycle = c.total
		}
		pos := c.starts[i] + cycle - local
		if pos >= c.view {
			break
		}
		if pos+c.extents[i] <= 0 {
			continue
		}
		if c.laidGen[i] != c.layoutGen {
			c.layoutSlide(nil, i)
		}
	}
}

func (c *CarouselWidget) slideName(i int) string {
	format := c.words.orDefault().SlideFormat
	n := len(c.items)
	if c.slideNameFmt != format || c.slideNameCount != n {
		c.slideNameFmt = format
		c.slideNameCount = n
		clear(c.slideNames)
	}
	if name, ok := c.slideNames[i]; ok {
		return name
	}
	if c.slideNames == nil {
		c.slideNames = make(map[int]string, min(n, 16))
	}
	name := fmt.Sprintf(format, i+1, n)
	c.slideNames[i] = name
	return name
}

// placeSnaps sets where the view stops for each slide, aligned in the
// view, held inside the slides unless they loop, and one stop for slides
// that would stop at the same place.
func (c *CarouselWidget) placeSnaps() {
	limit := max(0, c.total-c.gap-c.view)
	for i, start := range c.starts {
		snap := start - (c.view-c.extents[i])*c.align
		if !c.canLoop {
			snap = clamp(snap, 0, limit)
		}
		if len(c.snaps) == 0 || math.Abs(snap-c.snaps[len(c.snaps)-1]) > .01 {
			c.snaps = append(c.snaps, snap)
		}
	}
}
func (c *CarouselWidget) Paint(d *ggui.Canvas, r ggui.Rect) {
	th := themeOrDefault(c.theme)
	c.inter.Sync()
	_ = reactive.Get(c.selected)
	v := c.viewport
	v.Origin = v.Origin.Add(r.Origin)
	if i := c.Selected(); i >= 0 && !c.dragging {
		want := c.snapTarget(i, 0)
		if math.Abs(want-c.target) > .01 {
			c.animate(want)
		}
	}
	c.offset = c.position()
	c.runAutoplay(d, r)
	d.DescribeNode(r, c, func(d *ggui.Canvas) {
		if !c.inter.IsInert() {
			d.HitPointer(v, c)
			d.HitKey(v, c)
		}
		c.paintSlides(d, v)
		c.inter.FocusRing(d, v, th.Radius, th.Ring)
		c.paintButtons(d, r)
	})
}

// runAutoplay moves to the next slide each time the autoplay interval
// ends, and holds the interval at its start while autoplay waits.
func (c *CarouselWidget) runAutoplay(d *ggui.Canvas, r ggui.Rect) {
	// The time is read without asking for the next frame: a carousel at
	// rest needs none, and autoplay needs one only when its interval ends.
	now := ggui.FrameTime()
	paused := c.autoplayWaits(d, r)
	if c.autoplay > 0 && !c.inter.IsInert() {
		d.ObserveInput(r, c.interact)
	}
	// A pause holds the interval at its start. No frame comes while one
	// lasts, so the first frame after it starts the interval again, as the
	// last paused frame would have.
	if c.lastAuto.IsZero() || paused || c.paused {
		c.lastAuto = now
	}
	c.paused = paused
	if c.autoplay > 0 && !c.stopped && !paused {
		if now.Sub(c.lastAuto) >= c.autoplay {
			c.lastAuto = now
			i := c.Selected() + 1
			if i >= len(c.snaps) {
				i = 0
			}
			c.scroll(i, 1, false)
		}
		ggui.WakeAt(c.lastAuto.Add(c.autoplay))
	}
}

// autoplayWaits reports whether autoplay waits: while the carousel is
// inert, motion is reduced, a drag is under way, or the pointer or the
// focus is on the carousel in r.
func (c *CarouselWidget) autoplayWaits(d *ggui.Canvas, r ggui.Rect) bool {
	hover := d.PointerIn(r)
	return c.inter.IsInert() || c.reduced || c.env.DecorativePausedOr(ggui.DecorativePaused()) || c.dragging || hover || d.FocusWithin(r) || c.inter.Focused || c.prev.inter.Focused || c.next.inter.Focused
}

// paintSlides paints the slides that show in the view v, each a group
// named by its place among them.
func (c *CarouselWidget) paintSlides(d *ggui.Canvas, v ggui.Rect) {
	clip := d.Clip(v)
	rows := c.groups.begin(clip)
	// Locate the visible range once. Looping uses the same ordered lookup;
	// no cloned widgets or scan over offscreen slides is necessary.
	local := c.offset
	if c.canLoop {
		local = math.Mod(local, c.total)
		if local < 0 {
			local += c.total
		}
	}
	first := max(0, sort.SearchFloat64s(c.starts, local)-1)
	for step := 0; step < len(c.items); step++ {
		i := first + step
		cycle := 0.0
		if i >= len(c.items) {
			if !c.canLoop {
				break
			}
			i -= len(c.items)
			cycle = c.total
		}
		pos := c.starts[i] + cycle - local
		if pos >= c.view {
			break
		}
		if pos+c.extents[i] <= 0 {
			continue
		}
		if i < len(c.laidGen) && c.laidGen[i] != c.layoutGen {
			c.layoutSlide(clip, i)
		}
		at := c.slideRect(v, i, pos)
		clip.Node(at, ggui.SemanticsNode{Role: ggui.RoleGroup, Name: c.slideName(i)}, func(dst *ggui.Canvas) { rows.paint(dst, i, c.items[i], at) })
	}
	rows.finish(clip)
}

// slideRect is where in the view v the slide at index i lies, pos along
// the view from its start.
func (c *CarouselWidget) slideRect(v ggui.Rect, i int, pos float64) ggui.Rect {
	at := v
	if c.vertical {
		at.Origin.Y += pos
		at.Size.H = c.extents[i]
		return at
	}
	if c.rtl {
		pos = c.view - pos - c.extents[i]
	}
	at.Origin.X += pos
	at.Size.W = c.extents[i]
	return at
}

// paintButtons puts the previous and next buttons in the gutters at
// either end of the carousel in r, when it is long enough for both.
func (c *CarouselWidget) paintButtons(d *ggui.Canvas, r ggui.Rect) {
	side := carouselButtonSide(themeOrDefault(c.theme))
	if !c.controls || !((!c.vertical && r.Size.W >= 2*side) || (c.vertical && r.Size.H >= 2*side)) {
		return
	}
	a, b := ggui.Rct(ggui.Pt(r.Origin.X, r.Center().Y-side/2), ggui.Sz(side, side)), ggui.Rct(ggui.Pt(r.Origin.X+r.Size.W-side, r.Center().Y-side/2), ggui.Sz(side, side))
	if c.vertical {
		a.Origin = ggui.Pt(r.Center().X-side/2, r.Origin.Y)
		b.Origin = ggui.Pt(r.Center().X-side/2, r.Origin.Y+r.Size.H-side)
	} else if c.rtl {
		a, b = b, a
	}
	d.Paint(c.prev, a)
	d.Paint(c.next, b)
}
func (c *CarouselWidget) name() string {
	return pick(c.inter.SemanticName() != "", c.inter.SemanticName(), c.words.orDefault().CarouselName)
}

// Semantics implements ggui.Semantic, including the built-in fallback name.
func (c *CarouselWidget) Semantics() (ggui.Role, string) { return c.inter.Role, c.name() }

func (c *CarouselWidget) Describe() ggui.SemanticsNode {
	return ggui.SemanticsNode{Role: ggui.RoleGroup, Name: c.name(), Value: fmt.Sprintf(c.words.orDefault().SlideFormat, c.Selected()+1, len(c.snaps)), Disabled: c.inter.IsInert(), Min: 0, Max: float64(max(0, len(c.snaps)-1)), Now: float64(max(0, c.Selected())), Actions: ggui.ActionFocus | ggui.ActionIncrement | ggui.ActionDecrement | ggui.ActionSetValue}
}
func (c *CarouselWidget) Act(a ggui.SemanticsAction) bool {
	if c.inter.IsInert() {
		return false
	}
	switch a.Kind {
	case ggui.ActionIncrement:
		c.Next()
	case ggui.ActionDecrement:
		c.Previous()
	case ggui.ActionSetValue:
		if math.IsNaN(a.Num) || math.IsInf(a.Num, 0) {
			return false
		}
		c.ScrollTo(int(a.Num))
	default:
		return false
	}
	return true
}
func (c *CarouselWidget) ConsumesKey(e ggui.KeyEvent) bool {
	return navConsumes(e, pick(c.vertical, navVertical, navHorizontal))
}
func (c *CarouselWidget) HandleKey(e ggui.KeyEvent) {
	c.inter.Keyboard(e, nil)
	if c.inter.IsInert() || !c.ConsumesKey(e) {
		return
	}
	switch e.Key {
	case ggui.KeyHome:
		c.ScrollTo(0)
	case ggui.KeyEnd:
		c.ScrollTo(len(c.snaps) - 1)
	default:
		prev := e.Key == ggui.KeyArrowLeft || e.Key == ggui.KeyArrowUp
		if c.rtl && !c.vertical {
			prev = !prev
		}
		if prev {
			c.Previous()
		} else {
			c.Next()
		}
	}
}
func (c *CarouselWidget) CaptureTouchDrag() bool {
	return !c.inter.IsInert() && c.dragEnabled && len(c.snaps) > 1
}

// CaptureDrag implements ggui.DragCapturer: a carousel dragged by the mouse
// moves its slides, not a drag source around it.
func (c *CarouselWidget) CaptureDrag() bool { return c.CaptureTouchDrag() }
func (c *CarouselWidget) HandlePointer(e ggui.PointerEvent) bool {
	if e.Kind == ggui.PointerCancel {
		c.dragging, c.velocity = false, 0
		return c.inter.Pointer(e, nil)
	}
	if c.inter.IsInert() {
		return false
	}
	switch e.Kind {
	case ggui.PointerDown:
		if e.Button != ggui.MouseButtonLeft || !c.dragEnabled || len(c.snaps) < 2 {
			return false
		}
		c.startDrag(c.axis(e.Pos))
	case ggui.PointerDrag:
		if !c.dragging {
			return false
		}
		c.dragTo(c.axis(e.Pos))
		return true
	case ggui.PointerUp:
		if c.dragging {
			c.release()
		}
	}
	return c.inter.Pointer(e, nil)
}

// startDrag takes hold of the slides where they are, the pointer at p
// along the carousel's axis.
func (c *CarouselWidget) startDrag(p float64) {
	c.interact()
	c.offset = c.position()
	c.dragging = true
	c.dragStart = p
	c.dragOffset = c.offset
	c.lastDrag = c.dragStart
	c.dragTime = ggui.Now()
	c.velocity = 0
}

// dragTo moves the slides with the pointer, now at p along the carousel's
// axis, and follows its speed. Past either end of slides that do not loop
// they move a quarter as far.
func (c *CarouselWidget) dragTo(p float64) {
	dt := ggui.Now().Sub(c.dragTime).Seconds()
	if dt > 0 && p != c.lastDrag {
		c.velocity = (c.lastDrag - p) / dt
		c.lastDrag = p
		c.dragTime = ggui.Now()
	}
	v := c.dragOffset + c.dragStart - p
	if !c.canLoop {
		lo, hi := c.snaps[0], c.snaps[len(c.snaps)-1]
		if v < lo {
			v = lo + (v-lo)*.25
		}
		if v > hi {
			v = hi + (v-hi)*.25
		}
	}
	c.offset = v
}

// release lets go of the dragged slides and scrolls to a snap. The release
// is Embla's: a flick, faster than 100px a second when the pointer last
// moved within its 170ms, carries on for what it would cover in 300ms.
// Less than a fifth of the view (between 50 and 225px) only nudges where
// the nearest snap is looked for; more goes to the snap next to the
// selected one, however short the drag was.
func (c *CarouselWidget) release() {
	force := 0.0
	if ggui.Now().Sub(c.dragTime) <= 170*time.Millisecond && math.Abs(c.velocity) > 100 {
		force = c.velocity * .3
	}
	best, dir := 0, 0
	if math.Abs(force) >= clamp(c.view*.2, 50, 225) {
		dir = pick(force > 0, 1, -1)
		best = c.Selected() + dir
	} else {
		dist := math.Inf(1)
		for i := range c.snaps {
			v := c.snapTarget(i, 0)
			if delta := math.Abs(v - (c.offset + force)); delta < dist {
				dist = delta
				best = i
			}
		}
	}
	c.dragging = false
	c.target = c.offset
	c.began = time.Time{}
	c.scroll(best, dir, false)
}
func (c *CarouselWidget) Adopt(prev any) {
	p, ok := prev.(*CarouselWidget)
	if !ok {
		c.inter.Adopt(prev)
		return
	}
	c.inter.Adopt(&p.inter)
	c.offset, c.from, c.target, c.began = p.offset, p.from, p.target, p.began
	c.ready = p.ready
	c.view = p.view
	c.lastAuto, c.stopped = p.lastAuto, p.stopped
	c.dragging, c.dragStart, c.dragOffset, c.lastDrag, c.velocity, c.dragTime = p.dragging, p.dragStart, p.dragOffset, p.lastDrag, p.velocity, p.dragTime
}

// CarouselNavigationWidget is a standalone previous/next control: a round
// outline button of the small icon size. Use Controls(false) when placing
// these elsewhere in an application layout.
type CarouselNavigationWidget struct {
	widgetseal.Impl
	inter    ggui.Interactive
	carousel *CarouselWidget
	previous bool
	env      ggui.Env
	theme    *theme.Theme
	style    ButtonStyle
	motion   time.Duration
}

// carouselButtonSide is the side of a previous or next button: shadcn's
// icon-sm.
func carouselButtonSide(t *theme.Theme) float64 { return ButtonIconSmall.controlStyle(t).Height }

var carouselHoverSlot = ggui.NewSlot[*ggui.Motion]("carousel button hover")

func CarouselPrevious(c *CarouselWidget) *CarouselNavigationWidget {
	return carouselNavigation(c, true)
}
func CarouselNext(c *CarouselWidget) *CarouselNavigationWidget { return carouselNavigation(c, false) }
func carouselNavigation(c *CarouselWidget, prev bool) *CarouselNavigationWidget {
	b := &CarouselNavigationWidget{carousel: c, previous: prev}
	b.inter.Role = ggui.RoleButton
	return b
}

// SetName implements Named.
func (b *CarouselNavigationWidget) SetName(s string) { b.inter.SetName(s) }

// HasName implements Named.
func (b *CarouselNavigationWidget) HasName() bool { return b.inter.HasName() }

// HitID implements ggui.Identified.
func (b *CarouselNavigationWidget) HitID() any { return b.inter.HitID() }

// Adopt implements ggui.Adopter.
func (b *CarouselNavigationWidget) Adopt(prev any) {
	if p, ok := prev.(*CarouselNavigationWidget); ok {
		b.inter.Adopt(&p.inter)
		return
	}
	b.inter.Adopt(prev)
}

// name is the button's name, or the Strings' PreviousSlide or NextSlide.
func (b *CarouselNavigationWidget) name() string {
	if b.inter.SemanticName() != "" {
		return b.inter.SemanticName()
	}
	words := stringsOf(b.env)
	return pick(b.previous, words.PreviousSlide, words.NextSlide)
}

// Semantics implements ggui.Semantic, including the built-in fallback name.
func (b *CarouselNavigationWidget) Semantics() (ggui.Role, string) { return b.inter.Role, b.name() }
func (b *CarouselNavigationWidget) Layout(c ggui.Constraints, e ggui.Env) ggui.Size {
	b.env, b.theme = e, themeOf(e)
	b.style, b.motion = ButtonOutline.controlStyle(b.theme), e.Motion(b.theme.MotionFast)
	side := carouselButtonSide(b.theme)
	return c.Constrain(ggui.Sz(side, side))
}
func (b *CarouselNavigationWidget) enabled() bool {
	if b.previous {
		return b.carousel.CanPrevious()
	}
	return b.carousel.CanNext()
}
func (b *CarouselNavigationWidget) activate() {
	if !b.enabled() {
		return
	}
	if b.previous {
		b.carousel.Previous()
	} else {
		b.carousel.Next()
	}
}
func (b *CarouselNavigationWidget) Paint(d *ggui.Canvas, r ggui.Rect) {
	b.inter.SetInert(!b.enabled())
	b.inter.Hit(d, r, b, controlCursor(b.theme))
	t, st := themeOrDefault(b.theme), b.style
	fill, col, border := st.Fill, st.Label, st.Border
	hover := controlkit.Ease(d, t, ggui.Anchor{Rect: r, ID: b.HitID()}, carouselHoverSlot, pick(b.inter.Hovered && !b.inter.IsInert(), 1.0, 0.0), b.motion)
	// An outline Button to shadcn, which sets a pressed one a pixel lower.
	if b.inter.Pressed && b.inter.Hovered && !b.inter.IsInert() {
		r.Origin.Y++
	}
	if hover >= 1 {
		fill = st.Hover
	} else if hover > 0 {
		fill = mix(fill, st.Hover, hover)
	}
	if b.inter.IsInert() {
		fill, col, border = t.Disabled(fill), t.Disabled(col), t.Disabled(border)
	}
	d.FillRoundRect(r, min(r.Size.W, r.Size.H)/2, fill)
	d.StrokeRoundRect(r, min(r.Size.W, r.Size.H)/2, t.BorderWidth, border)
	role := icons.ChevronRight
	if b.previous {
		role = icons.ChevronLeft
	}
	angle := 0.
	if b.carousel.vertical {
		angle = math.Pi / 2
	} else if b.carousel.rtl {
		angle = math.Pi
	}
	controlkit.PaintIconAt(d, b.env, controlkit.IconMark{Role: role, Center: r.Center(), Size: t.IconSize, Color: col, Rotation: angle})
	FocusRing(d, &b.inter, Ring{Theme: t, Rect: r, Radius: min(r.Size.W, r.Size.H) / 2, Color: t.Ring, Motion: b.motion})
}
func (b *CarouselNavigationWidget) HandlePointer(e ggui.PointerEvent) bool {
	return b.inter.Pointer(e, b.activate)
}
func (b *CarouselNavigationWidget) HandleKey(e ggui.KeyEvent) {
	b.inter.Keyboard(e, b.activate)
	if b.carousel.ConsumesKey(e) {
		b.carousel.HandleKey(e)
	}
}
func (b *CarouselNavigationWidget) ConsumesKey(e ggui.KeyEvent) bool {
	return ggui.Activates(e) || b.carousel.ConsumesKey(e)
}
func (b *CarouselNavigationWidget) Describe() ggui.SemanticsNode {
	return ggui.SemanticsNode{Role: ggui.RoleButton, Name: b.name(), Disabled: !b.enabled(), Actions: ggui.ActionPress | ggui.ActionFocus}
}
func (b *CarouselNavigationWidget) Act(a ggui.SemanticsAction) bool {
	if a.Kind != ggui.ActionPress || !b.enabled() {
		return false
	}
	b.activate()
	return true
}
