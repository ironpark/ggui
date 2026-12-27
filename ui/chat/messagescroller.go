package chat

import (
	"image/color"
	"math"
	"slices"
	"sort"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
)

// MessageEntry is a stable transcript row. Content can be a Message, Marker,
// loading control or any widget. Anchor starts a new conversational turn.
type MessageEntry struct {
	ID      string
	Content ggui.Widget
	Anchor  bool
}
type ScrollPosition string

const (
	ScrollStart      ScrollPosition = "start"
	ScrollEnd        ScrollPosition = "end"
	ScrollLastAnchor ScrollPosition = "last-anchor"
)

type ScrollAlignment string

const (
	ScrollAlignStart   ScrollAlignment = "start"
	ScrollAlignCenter  ScrollAlignment = "center"
	ScrollAlignEnd     ScrollAlignment = "end"
	ScrollAlignNearest ScrollAlignment = "nearest"
)

// TranscriptPosition survives history prepends and height changes by naming
// the top visible row and the offset within it rather than only a pixel value.
type TranscriptPosition struct {
	MessageID string
	Offset    float64
	Following bool
}
type TranscriptVisibility struct {
	CurrentAnchorID              string
	VisibleMessageIDs            []string
	CanScrollStart, CanScrollEnd bool
}

type transcriptIndex struct {
	rows    []MessageEntry
	idToIdx map[string]int
	anchors []int
}

// MessageScrollerWidget owns viewport behavior, never message storage or I/O.
// Keep it alive across transcript updates. AutoScroll defaults to false; the
// first nonempty transcript opens at the end without painting at the wrong edge.
type MessageScrollerWidget struct {
	widgetseal.Impl
	props                                                         property.Owner
	inter                                                         ggui.Interactive
	words                                                         *ui.Strings // the Strings of the last layout
	source                                                        ggui.Readable[[]MessageEntry]
	idx                                                           *reactive.DerivedValue[*transcriptIndex]
	curIdx                                                        *transcriptIndex
	rows                                                          []MessageEntry
	starts                                                        []float64
	sizes                                                         []ggui.Size
	offset, total, viewport, height, gap, margin, peek, threshold float64
	opening                                                       ScrollPosition
	opened, auto, following                                       bool
	anchor                                                        string
	rect                                                          ggui.Rect
	theme                                                         *theme.Theme
	env                                                           ggui.Env
	duration                                                      time.Duration
	animFrom, animTo                                              float64
	animStart                                                     time.Time
	// animFor is how long the move under way takes, and stepping that it
	// is a wheel's notch easing, which the next notch adds to.
	animFor                time.Duration
	stepping               bool
	reduced                bool
	pendingID              string
	pendingAlign           ScrollAlignment
	restore                *TranscriptPosition
	visibility             TranscriptVisibility
	visScratch             []string
	onVisibility           func(TranscriptVisibility)
	startButton, endButton *ui.ButtonWidget
	pause                  func()
	// The scroll-to-edge buttons: their sizes, how far each has eased in,
	// and how long easing in and out takes.
	startSize, endSize   ggui.Size
	startShown, endShown ggui.Motion
	noStart, noEnd       bool // StartButton(false) and EndButton(false): the button is never offered
	buttonIn, buttonOut  time.Duration
	fadeLen, buttonInset float64 // the faded end's length, and a button's distance from its edge
	// What paintRows paints into and reports to, and paintRows as a value,
	// so painting the rows behind a fade makes no closure a frame.
	rowsRect    ggui.Rect
	painting    *TranscriptVisibility
	paintRowsFn func(*ggui.Canvas)
}

// MessageScroller creates a transcript viewport over items, 320px tall, with
// three spaces between rows until Gap says otherwise. A round icon button
// eases in at an edge the reader has scrolled away from and scrolls back to it.
func MessageScroller(items ggui.Readable[[]MessageEntry]) *MessageScrollerWidget {
	property.Require(items, "chat.MessageScroller")
	s := &MessageScrollerWidget{source: items, height: 320, gap: -1, peek: 64, threshold: 8, opening: ScrollEnd, duration: 200 * time.Millisecond}
	s.idx = reactive.Derived(func() *transcriptIndex {
		rows := slices.Clone(reactive.Get(items))
		idToIdx := make(map[string]int, len(rows))
		var anchors []int
		for i, row := range rows {
			if row.ID == "" {
				panic("chat.MessageScroller: message IDs must be nonempty and unique")
			}
			if _, dup := idToIdx[row.ID]; dup {
				panic("chat.MessageScroller: message IDs must be nonempty and unique")
			}
			if row.Content == nil {
				panic("chat.MessageScroller: nil content")
			}
			idToIdx[row.ID] = i
			if row.Anchor {
				anchors = append(anchors, i)
			}
		}
		return &transcriptIndex{rows: rows, idToIdx: idToIdx, anchors: anchors}
	})
	s.inter.Role = ggui.RoleGroup
	s.inter.AutoKey()
	s.pause = s.Pause
	s.paintRowsFn = s.paintRows
	s.startButton = ui.ButtonWith(&scrollEdgeGlyph{up: true}, func(ggui.UI) { s.ScrollToStart() }).Variant(scrollEdgeButton).Size(ui.ButtonIconSmall)
	s.endButton = ui.ButtonWith(&scrollEdgeGlyph{}, func(ggui.UI) { s.ScrollToEnd() }).Variant(scrollEdgeButton).Size(ui.ButtonIconSmall)
	return s
}

// scrollEdgeButton is the look of a transcript's scroll-to-edge button: the
// page's background inside a border, and the muted surface under the pointer.
var scrollEdgeButton = ui.NewVariant("message-scroller", func(t *theme.Theme) ui.ButtonStyle {
	return ui.ButtonStyle{Fill: t.Bg, Hover: t.Muted, Label: t.Fg, HoverLabel: t.Fg, Border: t.Border}
})

// The curves a scroll-to-edge button eases in and out along.
var (
	scrollButtonIn  = ggui.CubicBezier(.23, 1, .32, 1)
	scrollButtonOut = ggui.CubicBezier(.7, 0, .84, 0)
)

// scrollEdgeGlyph is the arrow on a scroll-to-edge button, pointing down to
// the end or up to the start.
type scrollEdgeGlyph struct {
	widgetseal.Impl
	up  bool
	env ggui.Env
	ink color.Color
}

func (g *scrollEdgeGlyph) Layout(cs ggui.Constraints, env ggui.Env) ggui.Size {
	t := themeOf(env)
	g.env, g.ink = env, controlkit.ColorOr(env.Text().Color, t.Fg)
	return cs.Constrain(ggui.Sz(t.IconSize, t.IconSize))
}

func (g *scrollEdgeGlyph) Paint(dst *ggui.Canvas, r ggui.Rect) {
	ui.PaintIcon(dst, g.env, icons.ArrowDown, r, g.ink, pick(g.up, math.Pi, 0))
}

// Key assigns this control an input identity. Configure it before mount.
func (s *MessageScrollerWidget) Key(k any) *MessageScrollerWidget { s.inter.SetKey(k); return s }

// HitID implements ggui.Identified.
func (s *MessageScrollerWidget) HitID() any { return s.inter.HitID() }

// Adopt implements ggui.Adopter.
func (s *MessageScrollerWidget) Adopt(prev any) {
	if p, ok := prev.(*MessageScrollerWidget); ok {
		s.inter.Adopt(&p.inter)
		return
	}
	s.inter.Adopt(prev)
}

// Name names the transcript for assistive technology.
func (s *MessageScrollerWidget) Name(v string) *MessageScrollerWidget { s.inter.SetName(v); return s }

// BindName follows a non-nil accessible-name reader.
func (s *MessageScrollerWidget) BindName(r ggui.Readable[string]) *MessageScrollerWidget {
	s.inter.BindName(r)
	return s
}

func (s *MessageScrollerWidget) Height(v float64) *MessageScrollerWidget {
	defer property.Watch(&s.props, &s.height)()
	s.height = max(0, v)
	return s
}
func (s *MessageScrollerWidget) Gap(v float64) *MessageScrollerWidget {
	defer property.Watch(&s.props, &s.gap)()
	s.gap = max(0, v)
	return s
}
func (s *MessageScrollerWidget) AutoScroll(v bool) *MessageScrollerWidget {
	defer property.Watch(&s.props, &s.auto)()
	defer property.Watch(&s.props, &s.following)()
	s.auto = v
	if !v {
		s.following = false
	}
	return s
}
func (s *MessageScrollerWidget) Opening(v ScrollPosition) *MessageScrollerWidget {
	defer property.Watch(&s.props, &s.opening)()
	s.opening = v
	return s
}
func (s *MessageScrollerWidget) ScrollMargin(v float64) *MessageScrollerWidget {
	defer property.Watch(&s.props, &s.margin)()
	s.margin = max(0, v)
	return s
}
func (s *MessageScrollerWidget) PreviousPeek(v float64) *MessageScrollerWidget {
	defer property.Watch(&s.props, &s.peek)()
	s.peek = max(0, v)
	return s
}
func (s *MessageScrollerWidget) EdgeThreshold(v float64) *MessageScrollerWidget {
	defer property.Watch(&s.props, &s.threshold)()
	s.threshold = max(0, v)
	return s
}

// StartButton says whether the button that scrolls to the start is offered
// once the reader has scrolled away from it, as it is until this says
// otherwise. A transcript that loads older messages as the reader nears its
// start has no use for it. ScrollToStart and Visibility are as before.
func (s *MessageScrollerWidget) StartButton(v bool) *MessageScrollerWidget {
	defer property.Watch(&s.props, &s.noStart)()
	s.noStart = !v
	return s
}

// EndButton says whether the button that scrolls to the end is offered once
// the reader has scrolled away from it, as it is until this says otherwise.
func (s *MessageScrollerWidget) EndButton(v bool) *MessageScrollerWidget {
	defer property.Watch(&s.props, &s.noEnd)()
	s.noEnd = !v
	return s
}
func (s *MessageScrollerWidget) Animation(d time.Duration) *MessageScrollerWidget {
	defer property.Watch(&s.props, &s.duration)()
	s.duration = max(0, d)
	return s
}
func (s *MessageScrollerWidget) OnVisibility(fn func(TranscriptVisibility)) *MessageScrollerWidget {
	s.onVisibility = fn
	return s
}
func (s *MessageScrollerWidget) Position() float64 { return s.offset }
func (s *MessageScrollerWidget) Visibility() TranscriptVisibility {
	v := s.visibility
	v.VisibleMessageIDs = slices.Clone(v.VisibleMessageIDs)
	return v
}
func (s *MessageScrollerWidget) limit() float64 { return max(0, s.total-s.viewport) }
func (s *MessageScrollerWidget) index(id string) int {
	if s.curIdx != nil {
		if i, ok := s.curIdx.idToIdx[id]; ok {
			return i
		}
	}
	return -1
}

// clearTargets drops every queued scroll destination; the caller sets its own.
func (s *MessageScrollerWidget) clearTargets() { s.pendingID, s.restore, s.anchor = "", nil, "" }

// Pause releases output following and smooth scrolling, without moving the reader.
// Pause stops following the end, and a move a command began. A wheel's
// notch easing goes on: it is the reader's own scroll, and the input that
// pauses, a move of the pointer among it, comes while it eases.
func (s *MessageScrollerWidget) Pause() {
	s.following = false
	if !s.stepping {
		s.animStart = time.Time{}
	}
}
func (s *MessageScrollerWidget) jump(v float64, animate bool) {
	v = clamp(v, 0, s.limit())
	if animate && !s.reduced && s.duration > 0 {
		s.animFrom, s.animTo, s.animStart = s.offset, v, ggui.Now()
		s.animFor, s.stepping = s.duration, false
	} else {
		s.offset = v
		s.animStart, s.stepping = time.Time{}, false
	}
}
func (s *MessageScrollerWidget) ScrollToStart() {
	s.clearTargets()
	s.Pause()
	s.jump(0, true)
	ggui.Invalidate(s.env)
}
func (s *MessageScrollerWidget) ScrollToEnd() {
	s.clearTargets()
	s.following = s.auto
	s.jump(s.limit(), true)
	ggui.Invalidate(s.env)
}

// ScrollToMessage queues a target even before the first layout. A missing ID
// stays pending until it arrives; later commands replace the pending target.
func (s *MessageScrollerWidget) ScrollToMessage(id string, align ScrollAlignment) {
	s.Pause()
	s.clearTargets()
	s.pendingID, s.pendingAlign = id, align
	ggui.Invalidate(s.env)
}
func (s *MessageScrollerWidget) Save() TranscriptPosition {
	n := len(s.rows)
	if n == 0 {
		return TranscriptPosition{Following: s.following}
	}
	i := sort.Search(n, func(i int) bool {
		return s.starts[i]+s.sizes[i].H > s.offset
	})
	if i < n {
		return TranscriptPosition{s.rows[i].ID, s.offset - s.starts[i], s.following}
	}
	return TranscriptPosition{Following: s.following}
}
func (s *MessageScrollerWidget) Restore(p TranscriptPosition) {
	s.clearTargets()
	s.restore = &p
	s.Pause()
	ggui.Invalidate(s.env)
}
func (s *MessageScrollerWidget) target(i int, align ScrollAlignment) float64 {
	start, end := s.starts[i], s.starts[i]+s.sizes[i].H
	switch align {
	case ScrollAlignCenter:
		return (start + end - s.viewport) / 2
	case ScrollAlignEnd:
		return end - s.viewport + s.margin
	case ScrollAlignNearest:
		if start >= s.offset+s.margin && end <= s.offset+s.viewport-s.margin {
			return s.offset
		}
		if start < s.offset+s.margin {
			return start - s.margin
		}
		return end - s.viewport + s.margin
	}
	return start - s.margin
}
func (s *MessageScrollerWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer s.props.Layout().EndLayout()
	saved := s.Save()
	oldRows := s.rows
	s.theme, s.env, s.reduced = themeOf(env), env, env.ReducedMotion()
	s.words = ui.StringsOf(env)
	s.startButton.Name(s.words.ScrollToStart)
	s.endButton.Name(s.words.ScrollToEnd)
	t := s.theme
	s.fadeLen, s.buttonInset = 3*t.Space, 2*t.Space
	s.buttonIn, s.buttonOut = env.Motion(t.MotionSlow), env.Motion(2*t.MotionSlow)
	size := c.Constrain(ggui.Sz(bounded(c.MaxW, 400), min(c.MaxH, s.height)))
	s.viewport = size.H
	cur := reactive.Get(s.idx)
	s.curIdx = cur
	rows := cur.rows
	s.rows = rows
	s.measureRows(rows, size.W, env)
	if len(rows) > 0 && !s.opened {
		s.open(rows)
	} else if len(rows) > 0 {
		s.keepPosition(saved, rows, oldRows)
	}
	if i := s.index(s.anchor); s.anchor != "" && i >= 0 {
		start := max(0, s.starts[i]-s.margin-s.peek)
		s.total = max(s.total, start+s.viewport)
		if s.following {
			s.offset = max(start, s.limit())
		}
	}
	s.offset = clamp(s.offset, 0, s.limit())
	s.startSize = s.startButton.Layout(c.Loosen(), env)
	s.endSize = s.endButton.Layout(c.Loosen(), env)
	return size
}

// measureRows lays rows out at width, a gap apart, and records where each
// starts and the transcript's total height.
func (s *MessageScrollerWidget) measureRows(rows []MessageEntry, width float64, env ggui.Env) {
	gap := s.gap
	if gap < 0 {
		gap = 3 * s.theme.Space
	}
	if cap(s.starts) < len(rows) {
		s.starts = make([]float64, 0, len(rows))
		s.sizes = make([]ggui.Size, 0, len(rows))
	} else {
		s.starts, s.sizes = s.starts[:0], s.sizes[:0]
	}
	s.total = 0
	for i, row := range rows {
		if i > 0 {
			s.total += gap
		}
		s.starts = append(s.starts, s.total)
		sz := ggui.MeasureWidget(row.Content, ggui.Loose(ggui.Sz(width, ggui.Unbounded)), env)
		s.sizes = append(s.sizes, sz)
		s.total += sz.H
	}
}

// open places the first nonempty transcript at the edge or the last anchor
// Opening names, and follows the end if it opened there.
func (s *MessageScrollerWidget) open(rows []MessageEntry) {
	s.opened = true
	s.offset = s.limit()
	if s.opening == ScrollStart {
		s.offset = 0
	}
	if s.opening == ScrollLastAnchor && s.curIdx != nil && len(s.curIdx.anchors) > 0 {
		last := s.curIdx.anchors[len(s.curIdx.anchors)-1]
		s.offset = min(s.starts[last]-s.margin, s.limit())
	}
	s.following = s.auto && s.limit()-s.offset <= s.threshold
}

// keepPosition holds the reader's place as the rows change: at the end
// while following it, else on the row saved names. An anchor among the rows
// added after the last of oldRows takes the place, a peek below the margin.
func (s *MessageScrollerWidget) keepPosition(saved TranscriptPosition, rows, oldRows []MessageEntry) {
	if s.following && s.auto {
		s.offset = s.limit()
	} else if i := s.index(saved.MessageID); i >= 0 {
		s.offset = s.starts[i] + saved.Offset
	}
	if len(oldRows) == 0 {
		return
	}
	lastOld := s.index(oldRows[len(oldRows)-1].ID)
	if lastOld < 0 {
		return
	}
	for i := lastOld + 1; i < len(rows); i++ {
		if rows[i].Anchor {
			s.anchor = rows[i].ID
			s.offset = max(0, s.starts[i]-s.margin-s.peek)
			s.following = s.auto
		}
	}
}
func (s *MessageScrollerWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	s.rect = r
	dst.HitPointer(r, s)
	dst.HitKey(r, s)
	dst.ObserveInput(r, s.pause)
	if s.restore != nil {
		if i := s.index(s.restore.MessageID); i >= 0 {
			s.jump(s.starts[i]+s.restore.Offset, false)
			s.following = s.restore.Following && s.auto
			s.restore = nil
		}
	}
	if s.pendingID != "" {
		if i := s.index(s.pendingID); i >= 0 {
			s.jump(s.target(i, s.pendingAlign), true)
			s.pendingID = ""
		}
	}
	if !s.animStart.IsZero() {
		f := min(1, float64(ggui.Now().Sub(s.animStart))/float64(s.animFor))
		s.offset = s.animFrom + (s.animTo-s.animFrom)*(1-math.Pow(1-f, 3))
		if f >= 1 {
			s.animStart, s.stepping = time.Time{}, false
		}
	}
	s.offset = clamp(s.offset, 0, s.limit())
	s.visScratch = s.visScratch[:0]
	v := TranscriptVisibility{
		VisibleMessageIDs: s.visScratch,
		CanScrollStart:    s.offset > s.threshold,
		CanScrollEnd:      s.limit()-s.offset > s.threshold,
	}
	dst.DescribeNode(r, s, func(dst *ggui.Canvas) {
		clip := dst.Clip(r)
		// The rows fade out toward an end there is more beyond, by as much
		// as there is, up to fadeLen: a mask, so whatever surface is behind
		// the transcript shows through it.
		s.rowsRect, s.painting = r, &v
		clip.FadeEdges(r, false, 0, min(s.limit()-s.offset, s.fadeLen), s.paintRowsFn)
		s.painting = nil
		s.paintEdgeButton(clip, r, edgeButton{button: s.startButton, shown: &s.startShown, size: s.startSize, side: -1}, v.CanScrollStart && !s.noStart)
		s.paintEdgeButton(clip, r, edgeButton{button: s.endButton, shown: &s.endShown, size: s.endSize, side: 1}, v.CanScrollEnd && !s.noEnd)
	})
	s.visScratch = v.VisibleMessageIDs
	changed := v.CurrentAnchorID != s.visibility.CurrentAnchorID || v.CanScrollStart != s.visibility.CanScrollStart || v.CanScrollEnd != s.visibility.CanScrollEnd || !slices.Equal(v.VisibleMessageIDs, s.visibility.VisibleMessageIDs)
	if changed {
		s.visibility.CurrentAnchorID = v.CurrentAnchorID
		s.visibility.CanScrollStart = v.CanScrollStart
		s.visibility.CanScrollEnd = v.CanScrollEnd
		s.visibility.VisibleMessageIDs = append(s.visibility.VisibleMessageIDs[:0], v.VisibleMessageIDs...)
		if s.onVisibility != nil {
			s.onVisibility(s.Visibility())
		}
	}
	s.inter.FocusRing(dst, r, 0, themeOrDefault(s.theme).Ring)
}

// paintRows paints the transcript's rows over rowsRect and notes in painting
// which are in view and which anchor leads them.
func (s *MessageScrollerWidget) paintRows(dst *ggui.Canvas) {
	r, v := s.rowsRect, s.painting
	n := len(s.rows)
	if n == 0 {
		return
	}
	if s.curIdx != nil && len(s.curIdx.anchors) > 0 {
		threshold := s.offset + s.margin + s.peek
		pos := sort.Search(len(s.curIdx.anchors), func(k int) bool {
			return s.starts[s.curIdx.anchors[k]] > threshold
		})
		if pos > 0 {
			v.CurrentAnchorID = s.rows[s.curIdx.anchors[pos-1]].ID
		}
	}
	first := sort.Search(n, func(i int) bool {
		return s.starts[i]+s.sizes[i].H > s.offset
	})
	if dst != nil && dst.Image != nil {
		for i := first; i < n; i++ {
			y := s.starts[i] - s.offset
			if y >= r.Size.H {
				break
			}
			row := s.rows[i]
			v.VisibleMessageIDs = append(v.VisibleMessageIDs, row.ID)
			dst.Paint(row.Content, ggui.Rct(r.Origin.Add(ggui.Pt(0.0, y)), ggui.Sz(r.Size.W, s.sizes[i].H)))
		}
		return
	}
	// Headless paints (dst == nil || dst.Image == nil) keep emitting offscreen
	// semantics for ActionScrollIntoView.
	for i, row := range s.rows {
		y := s.starts[i] - s.offset
		if i >= first && y < r.Size.H {
			v.VisibleMessageIDs = append(v.VisibleMessageIDs, row.ID)
		}
		dst.Paint(row.Content, ggui.Rct(r.Origin.Add(ggui.Pt(0.0, y)), ggui.Sz(r.Size.W, s.sizes[i].H)))
	}
}

// edgeButton is a scroll-to-edge button as it paints: the button, how far it
// has eased in, its laid-out size, and the edge its side names, -1 the start
// and 1 the end.
type edgeButton struct {
	button *ui.ButtonWidget
	shown  *ggui.Motion
	size   ggui.Size
	side   float64
}

// paintEdgeButton paints e in the middle of its edge. It eases in while
// active, and out, twice as slowly, when the reader is back at the edge:
// fading, shrinking a little and sliding its own height toward the edge,
// taking no input on its way out.
func (s *MessageScrollerWidget) paintEdgeButton(dst *ggui.Canvas, r ggui.Rect, e edgeButton, active bool) {
	b, size, side := e.button, e.size, e.side
	e.shown.Easing(pick(active, scrollButtonIn, scrollButtonOut))
	v := e.shown.Toggle(active, ggui.FrameTime(), pick(active, s.buttonIn, s.buttonOut))
	if v <= 0 {
		return
	}
	y := s.buttonInset
	if side > 0 {
		y = max(0, r.Size.H-s.buttonInset-size.H)
	}
	at := ggui.Rct(r.Origin.Add(ggui.Pt((r.Size.W-size.W)/2, y+side*(1-v)*size.H)), size)
	if v >= 1 && active {
		dst.Paint(b, at)
		return
	}
	dst.Layer(ggui.LayerOptions{Fade: 1 - v, Scale: .95 + .05*v, About: at.Center()}, func(dst *ggui.Canvas) {
		if !active {
			dst = dst.Inert()
		}
		dst.Paint(b, at)
	})
}

func (s *MessageScrollerWidget) name() string {
	return pick(s.inter.SemanticName() != "", s.inter.SemanticName(), s.words.OrDefault().ConversationName)
}

// Semantics implements ggui.Semantic, including the built-in fallback name.
func (s *MessageScrollerWidget) Semantics() (ggui.Role, string) { return s.inter.Role, s.name() }

// Describe implements ggui.Describer.
func (s *MessageScrollerWidget) Describe() ggui.SemanticsNode {
	return ggui.SemanticsNode{Role: ggui.RoleGroup, Name: s.name(), Actions: ggui.ActionFocus | ggui.ActionScrollIntoView}
}

// wheelEase is how long a wheel's notch takes to scroll a transcript, as
// long as a Scroll takes.
const wheelEase = 150 * time.Millisecond

func (s *MessageScrollerWidget) HandlePointer(ev ggui.PointerEvent) bool {
	if ev.Kind != ggui.PointerScroll || ev.Scroll.Y == 0 {
		return false
	}
	before, by := s.offset, ev.ScrollBy().Y
	if ev.ScrollStep && !ev.ScrollMomentum && !s.reduced && s.duration > 0 {
		// A wheel's notch is eased over, as Scroll eases it, and one that
		// comes while the last is easing adds to where that was heading.
		heading := before
		if s.stepping && !s.animStart.IsZero() {
			heading = s.animTo
		}
		s.Pause()
		s.anchor = ""
		if to := clamp(heading-by, 0, s.limit()); to != before {
			s.animFrom, s.animTo, s.animStart = before, to, ggui.Now()
			s.animFor, s.stepping = wheelEase, true
		}
		return s.limit() > 0
	}
	s.Pause()
	s.anchor = ""
	s.jump(before-by, false)
	return s.limit() > 0 && (!ev.ScrollMomentum || s.offset != before)
}
func (s *MessageScrollerWidget) HandleKey(ev ggui.KeyEvent) {
	s.inter.Keyboard(ev, nil)
	if ev.Kind != ggui.KeyPress {
		return
	}
	switch ev.Key {
	case ggui.KeyArrowUp:
		s.Pause()
		s.anchor = ""
		s.jump(s.offset-40, false)
	case ggui.KeyArrowDown:
		s.Pause()
		s.anchor = ""
		s.jump(s.offset+40, false)
	case ggui.KeyPageUp:
		s.Pause()
		s.anchor = ""
		s.jump(s.offset-s.viewport*.9, false)
	case ggui.KeyPageDown:
		s.Pause()
		s.anchor = ""
		s.jump(s.offset+s.viewport*.9, false)
	case ggui.KeyHome:
		s.Pause()
		s.anchor = ""
		s.jump(0, false)
	case ggui.KeyEnd:
		s.ScrollToEnd()
	}
}
func (s *MessageScrollerWidget) ConsumesKey(ev ggui.KeyEvent) bool {
	switch ev.Key {
	case ggui.KeyArrowUp, ggui.KeyArrowDown, ggui.KeyPageUp, ggui.KeyPageDown, ggui.KeyHome, ggui.KeyEnd:
		return ev.Kind == ggui.KeyPress
	}
	return false
}
func (s *MessageScrollerWidget) Reveal(target ggui.Rect) {
	if target.Origin.X+target.Size.W <= s.rect.Origin.X || target.Origin.X >= s.rect.Origin.X+s.rect.Size.W {
		return
	}
	s.Pause()
	top, bottom := target.Origin.Y-s.rect.Origin.Y, target.Origin.Y+target.Size.H-s.rect.Origin.Y
	if top < 0 {
		s.jump(s.offset+top, false)
		ggui.Invalidate(s.env)
	} else if bottom > s.viewport {
		s.jump(s.offset+bottom-s.viewport, false)
		ggui.Invalidate(s.env)
	}
}
