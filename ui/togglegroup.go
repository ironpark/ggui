package ui

import (
	"image/color"
	"slices"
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

// ToggleGroupWidget is a row of toggles bound to one choice: one option of
// several, picked by clicking it or by the arrow keys. Build one with
// ToggleGroup, or with ToggleGroupMultiple for options pressed
// independently.
//
// Each option is drawn as a Toggle is: no surface until the pointer is
// over it or it is chosen, when it rests on the Muted one. Outline borders
// them, Size takes the Toggle's sizes, and Spacing sets the gap between
// them, where none joins them into one strip.
//
// The group is one tab stop with a roving focus, as Base UI's ToggleGroup
// is: Left and Right (Up and Down when Vertical) move the keyboard from
// one option to the next and wrap around, Home and End go to the ends, and
// none of them changes the choice. Space or Enter presses the option the
// keyboard is on. Pressing the chosen option leaves it chosen unless the
// group is Optional.
type ToggleGroupWidget[T comparable] struct {
	widgetseal.Impl
	optionProp     property.Value[[]T]
	label          func(T) string
	optionsVersion uint64

	props            property.Owner
	inter            ggui.Interactive // hover holds the segment under the pointer instead
	value            ggui.Binding[T]
	multiple         ggui.Binding[[]T]
	onMultipleChange func([]T)
	active           int  // the option the keyboard is on, -1 before it has been on any
	optional         bool // a press on the chosen option clears the choice
	focusPending     bool
	options          []T
	labels           []*widget.TextWidget
	names            []string
	icon             func(T) *icons.Widget // nil without icons
	icons            []*icons.Widget       // by option, nil where the option has none
	iconOnly         bool
	tips             []*TooltipWidget // by option, for IconOnly
	onChange         func(T)
	vertical         bool
	rtl              bool
	hover            int
	variant          *ButtonVariant
	size             *ButtonSizeVariant
	spacing          float64 // the gap, in halves of the theme's Space
	// defaultName names the group while it has no name of its own, in
	// place of the Strings' ToggleGroupName; nil keeps that.
	defaultName func(*Strings) string
	// defaultFormat words an option in the Strings, until Format is
	// called; nil leaves the options to label.
	defaultFormat func(*Strings, T) string
	formatted     bool     // Format was called
	words         *Strings // the Strings of the last layout

	theme *theme.Theme
	style ButtonStyle
	sizes []ggui.Size    // each segment's content
	parts []segmentParts // and what is in it
	rects []ggui.Rect
	// segs are the segments' handlers, made once for each version of the
	// options: a segment painted as a value would be boxed twice a frame.
	segs []*toggleSegment[T]
	pad  ggui.EdgeInsets
	cur  int // the chosen segment, found once a frame by paint

	side     float64 // the least a segment measures either way
	radius   float64
	gap      float64 // between segments
	iconGap  float64 // between a segment's icon and its label
	iconSize float64
	motion   time.Duration
}

// ToggleGroup creates one segment per option, bound to value and labelled
// through fmt.Sprint until Format says otherwise. The options slice is
// shallow-copied; configure the group before layout.
//
//	align := ggui.State("left")
//	ui.ToggleGroup(align).Options([]string{"left", "center", "right"})
func newToggleGroup[T comparable]() *ToggleGroupWidget[T] {
	g := &ToggleGroupWidget[T]{label: sprint[T], hover: -1, active: -1, variant: ToggleDefault, size: ButtonDefault, spacing: 2}
	g.inter.Role = ggui.RoleGroup
	g.inter.AutoKey()
	if g.inter.HitID() == nil {
		g.Key(g)
	}
	return g
}

func ToggleGroup[T comparable](value ggui.Binding[T]) *ToggleGroupWidget[T] {
	property.Require(value, "ToggleGroup")
	g := newToggleGroup[T]()
	g.value = value
	return g
}

// ToggleGroupMultiple binds a group of independently pressed options. Arrow keys
// move focus without changing the selection; Space and Enter toggle that option.
func ToggleGroupMultiple[T comparable](values ggui.Binding[[]T]) *ToggleGroupWidget[T] {
	property.Require(values, "ToggleGroupMultiple")
	g := newToggleGroup[T]()
	g.multiple = values
	return g
}

// OnValuesChange reports multiple selection changes with an owned snapshot.
func (g *ToggleGroupWidget[T]) OnValuesChange(fn func([]T)) *ToggleGroupWidget[T] {
	g.onMultipleChange = fn
	return g
}

func (g *ToggleGroupWidget[T]) chosen(i int) bool {
	if i < 0 || i >= len(g.options) {
		return false
	}
	if g.multiple != nil {
		return slices.Contains(reactive.Peek(g.multiple), g.options[i])
	}
	return i == g.chosenIndex()
}

// Optional lets a press on the chosen option clear the choice, as a press
// on the pressed item of Base UI's ToggleGroup does: the binding is set to
// T's zero value, which stands for no choice and should not be one of the
// options. Without it the group is a segmented control that always keeps
// one option chosen. It has no effect on ToggleGroupMultiple, whose
// options are each cleared by a second press already.
func (g *ToggleGroupWidget[T]) Optional() *ToggleGroupWidget[T] { g.optional = true; return g }

// Options replaces the option snapshot without changing the selected value.
func (g *ToggleGroupWidget[T]) Options(options []T) *ToggleGroupWidget[T] {
	changed := g.setOptions(options)
	detached := g.optionProp.Set(g.options)
	if changed || detached {
		g.props.Changed()
	}
	return g
}

// BindOptions follows a non-nil options reader during layout.
func (g *ToggleGroupWidget[T]) BindOptions(r ggui.Readable[[]T]) *ToggleGroupWidget[T] {
	if g.optionProp.Bind(r, "BindOptions") {
		g.props.Changed()
	}
	return g
}
func (g *ToggleGroupWidget[T]) setOptions(options []T) bool {
	if slices.Equal(g.options, options) {
		return false
	}
	g.options = slices.Clone(options)
	g.optionsVersion++
	g.hover = -1
	g.cur = -1
	g.names = make([]string, len(options))
	g.labels = make([]*widget.TextWidget, len(options))
	g.sizes = nil
	g.rects = nil
	for i, v := range options {
		g.names[i] = g.label(v)
		g.labels[i] = widget.Text(g.names[i]).NoWrap()
	}
	g.makeIcons()
	return true
}

// makeIcons makes the segments' icons, and for IconOnly the tooltips
// naming them.
func (g *ToggleGroupWidget[T]) makeIcons() {
	g.icons, g.tips = nil, nil
	if g.icon == nil {
		return
	}
	g.icons = make([]*icons.Widget, len(g.options))
	for i, v := range g.options {
		g.icons[i] = g.icon(v)
	}
	if g.iconOnly {
		g.tips = make([]*TooltipWidget, len(g.options))
		for i := range g.options {
			g.tips[i] = Tooltip(widget.EmptyBox(), g.names[i])
		}
	}
}

// Icon puts an icon before each option's label, tinted as the label is;
// fn may return nil for an option without one.
//
//	ui.ToggleGroup(view).Options([]string{"grid", "list"}).
//		Icon(func(v string) *icons.Widget { return icons.Icon(glyphs[v]) })
func (g *ToggleGroupWidget[T]) Icon(fn func(T) *icons.Widget) *ToggleGroupWidget[T] {
	g.icon = fn
	g.makeIcons()
	g.props.Changed()
	return g
}

// IconOnly shows the icons without the labels, which name the segments
// for a screen reader and in a tooltip each.
func (g *ToggleGroupWidget[T]) IconOnly() *ToggleGroupWidget[T] {
	g.iconOnly = true
	g.makeIcons()
	g.props.Changed()
	return g
}

// segmentParts are the sizes of a segment's icon and label, zero for one
// it does not show.
type segmentParts struct{ icon, label ggui.Size }

// Format sets how each option is shown and named.
func (g *ToggleGroupWidget[T]) Format(fn func(T) string) *ToggleGroupWidget[T] {
	if fn == nil {
		g.formatted = false
		fn = sprint[T]
	} else {
		g.formatted = true
	}
	g.relabel(fn)
	return g
}

// relabel shows and names every option as fn words it.
func (g *ToggleGroupWidget[T]) relabel(fn func(T) string) {
	g.label = fn
	for i, o := range g.options {
		g.names[i] = fn(o)
		g.labels[i].Content(g.names[i])
	}
	g.makeIcons()
}

// Name sets the accessible name of the group.
func (g *ToggleGroupWidget[T]) Name(s string) *ToggleGroupWidget[T] { g.inter.SetName(s); return g }

// SetName implements Named.
func (g *ToggleGroupWidget[T]) SetName(s string) { g.inter.SetName(s) }

// HasName implements Named.
func (g *ToggleGroupWidget[T]) HasName() bool { return g.inter.HasName() }

// HitID implements ggui.Identified.
func (g *ToggleGroupWidget[T]) HitID() any { return g.inter.HitID() }

// Vertical stacks the segments instead of lining them up.
func (g *ToggleGroupWidget[T]) Vertical() *ToggleGroupWidget[T] { g.vertical = true; return g }

// Variant draws every segment in v: ToggleDefault, ToggleOutline or a
// variant of your own. A segment takes its border, its label and the
// surface under the pointer from it; the chosen one rests on Muted.
func (g *ToggleGroupWidget[T]) Variant(v *ButtonVariant) *ToggleGroupWidget[T] {
	defer property.Watch(&g.props, &g.variant)()
	g.variant = v
	return g
}

// Outline draws a border around every segment, as ToggleOutline does.
func (g *ToggleGroupWidget[T]) Outline() *ToggleGroupWidget[T] { return g.Variant(ToggleOutline) }

// Size sets the size of every segment: ButtonSmall, ButtonDefault or
// ButtonLarge, as for a Toggle.
func (g *ToggleGroupWidget[T]) Size(v *ButtonSizeVariant) *ToggleGroupWidget[T] {
	defer property.Watch(&g.props, &g.size)()
	g.size = v
	return g
}

// Spacing sets the gap between segments in shadcn/ui's spacing units, half
// the theme's Space each; the default is 2. With 0 the segments join into
// one strip: only the corners at its ends are rounded, the padding
// narrows, and outlined segments share the border between them.
func (g *ToggleGroupWidget[T]) Spacing(units float64) *ToggleGroupWidget[T] {
	defer property.Watch(&g.props, &g.spacing)()
	g.spacing = max(units, 0)
	return g
}

// Disabled greys every segment out and ignores input while v is true.
func (g *ToggleGroupWidget[T]) Disabled(v bool) *ToggleGroupWidget[T] { g.inter.SetInert(v); return g }

// BindDisabled follows r for Disabled without a rebuild.
func (g *ToggleGroupWidget[T]) BindDisabled(r ggui.Readable[bool]) *ToggleGroupWidget[T] {
	g.inter.BindInert(r)
	return g
}

// OnChange fires with the value after the user picked another segment.
func (g *ToggleGroupWidget[T]) OnChange(fn func(T)) *ToggleGroupWidget[T] { g.onChange = fn; return g }

// index returns the segment the keyboard is on, the group's stop in the
// Tab order, or -1 with no options: the one it last went to, and until
// then the chosen one, or the first.
func (g *ToggleGroupWidget[T]) index() int {
	if len(g.options) == 0 {
		return -1
	}
	if g.active < 0 && g.multiple == nil {
		return max(g.chosenIndex(), 0)
	}
	return min(max(g.active, 0), len(g.options)-1)
}

// chosenIndex returns the segment a single choice's binding names, or -1.
func (g *ToggleGroupWidget[T]) chosenIndex() int {
	if g.multiple != nil {
		return -1
	}
	cur := reactive.Peek(g.value)
	for i, o := range g.options {
		if o == cur {
			return i
		}
	}
	return -1
}

func (g *ToggleGroupWidget[T]) pick(i int) {
	if i >= 0 && i < len(g.options) && !g.inter.IsInert() {
		g.active = i
		if g.multiple != nil {
			current := reactive.Peek(g.multiple)
			next := withValue(current, g.options[i], !slices.Contains(current, g.options[i]))
			reactive.Set(g.multiple, next)
			if g.onMultipleChange != nil {
				g.onMultipleChange(slices.Clone(next))
			}
		} else if g.optional && i == g.chosenIndex() {
			var none T
			setChanged(g.value, none, g.onChange)
		} else {
			setChanged(g.value, g.options[i], g.onChange)
		}
	}
}

// Layout implements ggui.Widget.
func (g *ToggleGroupWidget[T]) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer g.props.Layout().EndLayout()
	g.words = stringsOf(env)
	var word func(T) string
	if g.defaultFormat != nil && !g.formatted {
		words := g.words
		word = func(v T) string { return g.defaultFormat(words, v) }
		g.label = word
	}
	g.setOptions(g.optionProp.Get())
	if word != nil {
		for i, o := range g.options {
			if g.names[i] != word(o) {
				g.relabel(word)
				break
			}
		}
	}
	g.inter.Sync()
	g.theme = themeOf(env)
	t := g.theme
	size := g.size.controlStyle(t)
	g.style = g.variant.controlStyle(t)
	g.motion = env.Motion(t.MotionFast)
	g.rtl = env.Direction() == ggui.DirRTL
	g.gap = g.spacing * t.Space / 2
	// Joined segments are padded as shadcn's px-2 rather than px-2.5.
	g.pad = ggui.Insets(size.Pad.Top, pick(g.spacing > 0, size.Pad.Left, max(size.Pad.Left-2, 0)))
	g.side = pick(size.Height > 0, size.Height, 20+2*t.ButtonPad.Top)
	g.radius = pick(size.Radius > 0, size.Radius, t.Radius)
	g.iconGap = t.Space / 2
	g.iconSize = pick(size.IconSize > 0, size.IconSize, t.IconSize)
	fg := pick(g.inter.IsInert(), t.Disabled(g.style.Label), g.style.Label)
	text := t.Text.Merge(t.Label).Merge(ggui.TextStyle{Color: fg})
	if size.TextSize > 0 {
		text.Size, text.LineHeight = size.TextSize, size.LineHeight
	}
	env = env.WithText(text)
	g.sizes = g.sizes[:0]
	var main, cross float64
	g.parts = g.parts[:0]
	for i, l := range g.labels {
		l.Color(fg)
		var p segmentParts
		if !g.iconOnly || g.iconAt(i) == nil {
			p.label = l.Layout(ggui.Loose(ggui.Sz(ggui.Unbounded, c.MaxH)), env)
		}
		s := p.label
		if ic := g.iconAt(i); ic != nil {
			p.icon = ic.Color(fg).Layout(ggui.Tight(ggui.Sz(g.iconSize, g.iconSize)), env)
			if s.W > 0 {
				s.W += g.iconGap
			}
			s = ggui.Sz(s.W+p.icon.W, max(s.H, p.icon.H))
		}
		g.parts = append(g.parts, p)
		g.sizes = append(g.sizes, s)
		o := g.outer(s)
		if g.vertical {
			main, cross = main+o.H, max(cross, o.W)
		} else {
			main, cross = main+o.W, max(cross, o.H)
		}
	}
	inert := g.inter.IsInert()
	for i, tip := range g.tips {
		tip.Disabled(inert)
		tip.Layout(ggui.Tight(g.outer(g.sizes[i])), env)
	}
	main += float64(max(len(g.sizes)-1, 0)) * g.gap
	return c.Constrain(pick(g.vertical, ggui.Sz(cross, main), ggui.Sz(main, cross)))
}

// outer is the size of a segment around content: padded, and at least as
// wide and as tall as the size variant's height, as a Toggle is.
func (g *ToggleGroupWidget[T]) outer(content ggui.Size) ggui.Size {
	return ggui.Sz(max(content.W+g.pad.Left+g.pad.Right, g.side), max(content.H+g.pad.Top+g.pad.Bottom, g.side))
}

// sidesAt are the sides on which segment i meets a neighbour: none unless
// Spacing is 0.
func (g *ToggleGroupWidget[T]) sidesAt(i int) JoinedSides {
	if g.spacing > 0 {
		return JoinedSides{}
	}
	before, after := i > 0, i < len(g.sizes)-1
	switch {
	case g.vertical:
		return JoinedSides{Top: before, Bottom: after}
	case g.rtl:
		return JoinedSides{Right: before, Left: after}
	}
	return JoinedSides{Left: before, Right: after}
}

// iconAt is option i's icon, or nil.
func (g *ToggleGroupWidget[T]) iconAt(i int) *icons.Widget {
	if i < len(g.icons) {
		return g.icons[i]
	}
	return nil
}

// Paint implements ggui.Widget. The group is one node holding a segment
// each, which the hit regions alone could not say: the group's key region
// and the segments' pointer regions are siblings.
func (g *ToggleGroupWidget[T]) Paint(dst *ggui.Canvas, r ggui.Rect) {
	dst.DescribeNode(r, g, func(dst *ggui.Canvas) { g.paint(dst, r) })
}

var toggleSegmentSlot = ggui.NewSlot[*ggui.Motion]("toggle group segment")

func (g *ToggleGroupWidget[T]) paint(dst *ggui.Canvas, r ggui.Rect) {
	t, st := themeOrDefault(g.theme), g.style
	if g.multiple != nil {
		_ = reactive.Get(g.multiple)
	} else {
		_ = reactive.Get(g.value)
	}
	inert := g.inter.IsInert()
	// Layout is skipped on a still frame, so the segment the keyboard is
	// on is found here, where the segments' own nodes read it back.
	g.cur = g.index()
	cur, hover := g.cur, pick(inert, -1, g.hover)
	g.rects = g.rects[:0]
	at := r.Origin
	cross := pick(g.vertical, r.Size.W, r.Size.H)
	border := st.Border
	if border != nil && inert {
		border = t.Disabled(border)
	}
	cursor := controlCursor(t)
	for i, s := range g.sizes {
		o := g.outer(s)
		main := pick(g.vertical, o.H, o.W)
		seg := ggui.Rct(at, pick(g.vertical, ggui.Sz(cross, main), ggui.Sz(main, cross)))
		seg = mirrorHorizontal(seg, r, g.rtl && !g.vertical)
		g.rects = append(g.rects, seg)
		h := g.segment(i)
		dst.Describe(seg, h)
		if !inert {
			dst.HitPointer(seg, h)
			dst.HitKey(seg, h)
			dst.HitCursor(seg, cursor)
		}
		// A segment is a Toggle: nothing under it until it is chosen or the
		// pointer is over it, and then the surface eases in.
		on := g.chosen(i)
		shown := controlkit.Ease(dst, t, ggui.Anchor{Rect: seg}, toggleSegmentSlot, pick(on || i == hover, 1.0, 0.0), g.motion)
		fill := st.Fill
		if shown > 0 {
			fill = mix(controlkit.ColorOr(st.Fill, color.Transparent), pick(on, t.Muted, controlkit.ColorOr(st.Hover, t.Muted)), shown)
		}
		if inert && fill != nil {
			fill = t.Disabled(fill)
		}
		paintJoinedBox(dst, joinedBox{rect: seg, radius: g.radius, sides: g.sidesAt(i)}, fill, t.BorderWidth, border)
		g.paintContent(dst, i, seg)
		if i < len(g.tips) {
			if g.tips[i].disabled != inert {
				g.tips[i].Disabled(inert)
			}
			dst.Paint(g.tips[i], seg)
		}
		at = at.Add(pick(g.vertical, ggui.Pt(0, main+g.gap), ggui.Pt(main+g.gap, 0)))
	}
	if g.focusPending && cur >= 0 {
		dst.RequestFocus(g.segment(cur))
		g.focusPending = false
	}
	g.paintFocusRing(dst, r)
}

// paintContent paints segment i's icon and label in seg, centred together
// and each on the line.
func (g *ToggleGroupWidget[T]) paintContent(dst *ggui.Canvas, i int, seg ggui.Rect) {
	p, x := g.parts[i], seg.Origin.X+(seg.Size.W-g.sizes[i].W)/2
	if ic := g.iconAt(i); ic != nil {
		dst.Paint(ic, g.middle(seg, x, p.icon))
		x += p.icon.W + g.iconGap
	}
	if p.label.W > 0 {
		dst.Paint(g.labels[i], g.middle(seg, x, p.label))
	}
}

// paintFocusRing draws the ring around the segment the keyboard is on
// after every segment, so in a joined strip its halo lies over the
// neighbours rather than under the one painted next. It eases in and out
// over the group's motion, as a Toggle's does.
func (g *ToggleGroupWidget[T]) paintFocusRing(dst *ggui.Canvas, r ggui.Rect) {
	t, st, cur := themeOrDefault(g.theme), g.style, g.cur
	focused := cur >= 0 && g.inter.Focused && g.inter.FocusVisible && !g.inter.IsInert()
	if k := controlkit.Ease(dst, t, g.inter.Anchor(r), focusRingSlot, pick(focused, 1.0, 0.0), g.motion); k > 0 && cur >= 0 {
		ring := controlkit.ColorOr(st.Ring, t.Ring)
		f := joinedFocus{rect: g.rects[cur], radius: g.radius, sides: g.sidesAt(cur), width: t.BorderWidth, line: fade(controlkit.ColorOr(st.FocusBorder, ring), k), halo: fade(t.Halo(ring), k)}
		f.paint(dst)
	}
}

// middle is the Rect of a part of a segment's content starting at x,
// centred on the segment's line.
func (g *ToggleGroupWidget[T]) middle(seg ggui.Rect, x float64, size ggui.Size) ggui.Rect {
	return mirrorHorizontal(ggui.Rct(ggui.Pt(x, seg.Origin.Y+(seg.Size.H-size.H)/2), size), seg, g.rtl)
}

// HandleKey implements ggui.KeyHandler: the arrows along the group, Home
// and End move the keyboard from option to option without pressing any,
// and Space or Enter presses the one it is on.
func (g *ToggleGroupWidget[T]) HandleKey(ev ggui.KeyEvent) {
	g.inter.Keyboard(ev, func() { g.pick(g.index()) })
	if g.inter.IsInert() || ev.Kind != ggui.KeyPress || len(g.options) == 0 {
		return
	}
	if i, ok := navIndex(controlkit.DirectionalKey(ev, g.rtl && !g.vertical), g.axis(), g.index(), len(g.options), nil); ok {
		g.active = i
		g.focusPending = true
	}
}

// axis is the arrows that move along the group: Base UI's ToggleGroup
// gives its CompositeRoot the group's orientation.
func (g *ToggleGroupWidget[T]) axis() navAxis { return pick(g.vertical, navVertical, navHorizontal) }

// ConsumesKey implements ggui.KeyConsumer: the arrows, Home and End move.
func (g *ToggleGroupWidget[T]) ConsumesKey(ev ggui.KeyEvent) bool {
	if navMoveOf(ev.Key, g.axis()) != navNone {
		return ev.Kind == ggui.KeyPress
	}
	return g.inter.ConsumesKey(ev)
}

// Adopt implements ggui.Adopter.
func (g *ToggleGroupWidget[T]) Adopt(prev any) {
	p, ok := prev.(*ToggleGroupWidget[T])
	if !ok {
		g.inter.Adopt(prev)
		return
	}
	g.inter.Adopt(&p.inter)
	g.hover = p.hover
	g.active = p.active
}

// segment returns segment i's handler for the options' current version.
func (g *ToggleGroupWidget[T]) segment(i int) *toggleSegment[T] {
	if len(g.segs) > 0 && g.segs[0].version != g.optionsVersion {
		g.segs = g.segs[:0]
	}
	for len(g.segs) <= i {
		g.segs = append(g.segs, &toggleSegment[T]{g: g, i: len(g.segs), version: g.optionsVersion})
	}
	return g.segs[i]
}

// toggleSegment is one option's pointer handler and node.
type toggleSegment[T comparable] struct {
	version uint64
	g       *ToggleGroupWidget[T]
	i       int
}

// Semantics implements ggui.Semantic.
func (s toggleSegment[T]) Semantics() (ggui.Role, string) {
	if !s.valid() {
		return ggui.RoleRadio, ""
	}
	return pick(s.g.multiple != nil, ggui.RoleButton, ggui.RoleRadio), s.g.names[s.i]
}
func (s toggleSegment[T]) valid() bool {
	return s.version == s.g.optionsVersion && s.i >= 0 && s.i < len(s.g.options)
}

// Describe implements ggui.Describer: a segment is one of a set, and says
// whether it is the one chosen.
func (s toggleSegment[T]) Describe() ggui.SemanticsNode {
	if !s.valid() {
		return ggui.SemanticsNode{Role: ggui.RoleRadio, Disabled: true}
	}
	chosen := s.g.chosen(s.i)
	return ggui.SemanticsNode{
		Role:     pick(s.g.multiple != nil, ggui.RoleButton, ggui.RoleRadio),
		Name:     s.g.names[s.i],
		Checked:  ggui.Tri(chosen),
		Selected: chosen,
		Disabled: s.g.inter.IsInert(),
		Actions:  ggui.ActionSelect | ggui.ActionPress | ggui.ActionFocus,
	}
}

// Act implements ggui.Actor.
func (s toggleSegment[T]) Act(a ggui.SemanticsAction) bool {
	if !s.valid() {
		return false
	}
	if s.g.inter.IsInert() || (a.Kind != ggui.ActionSelect && a.Kind != ggui.ActionPress) {
		return false
	}
	s.g.pick(s.i)
	return true
}

func (s toggleSegment[T]) HandlePointer(ev ggui.PointerEvent) bool {
	if !s.valid() {
		return false
	}
	return hoverPick(ev, s.i, &s.g.hover, func() { s.g.pick(s.i) })
}

func (s toggleSegment[T]) Adopt(prev any) {
	if p, ok := prev.(*toggleSegment[T]); ok && s.valid() && p.valid() {
		s.g.inter.Adopt(&p.g.inter)
		s.g.active = p.g.active
		if p.g.hover == p.i {
			s.g.hover = s.i
		}
	}
}

func (g *ToggleGroupWidget[T]) name() string {
	if g.inter.SemanticName() != "" {
		return g.inter.SemanticName()
	}
	words := g.words.orDefault()
	if g.defaultName != nil {
		return g.defaultName(words)
	}
	return words.ToggleGroupName
}

// Semantics implements ggui.Semantic, including the built-in fallback name.
func (g *ToggleGroupWidget[T]) Semantics() (ggui.Role, string) { return g.inter.Role, g.name() }

// Describe implements ggui.Describer.
func (g *ToggleGroupWidget[T]) Describe() ggui.SemanticsNode {
	return ggui.SemanticsNode{
		Role:     g.inter.Role,
		Name:     g.name(),
		Disabled: g.inter.IsInert(),
		Actions:  ggui.ActionPress | ggui.ActionFocus,
	}
}

func (s *toggleSegment[T]) TabStop() bool {
	return s.valid() && s.i == s.g.index()
}
func (s *toggleSegment[T]) HitID() any {
	if owner := s.g.HitID(); owner != nil {
		return childKey{owner: owner, part: s.i}
	}
	return nil
}
func (s *toggleSegment[T]) ConsumesKey(ev ggui.KeyEvent) bool { return s.g.ConsumesKey(ev) }
func (s *toggleSegment[T]) HandleKey(ev ggui.KeyEvent) {
	if !s.valid() {
		return
	}
	if ev.Kind == ggui.KeyFocus {
		s.g.active = s.i
	}
	s.g.HandleKey(ev)
}

// Act forwards the group's focus to its roving option.
func (g *ToggleGroupWidget[T]) Act(a ggui.SemanticsAction) bool {
	if a.Kind != ggui.ActionFocus || g.inter.IsInert() || g.index() < 0 {
		return false
	}
	g.focusPending = true
	return true
}
