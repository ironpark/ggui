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

// SelectWidget is a dropdown that picks one of a list of values into a
// signal. Build one with Select.
type SelectWidget[T comparable] struct {
	widgetseal.Impl
	props         property.Owner
	inter         ggui.Interactive
	value         ggui.Binding[T]
	options       []T
	optionProp    property.Value[[]T]
	label         func(T) string
	group         func(T) string // the heading an option goes under, if grouped
	disabled      func(T) bool   // the options that cannot be chosen
	placeholder   string
	small         bool
	invalidProp   property.Value[bool] // set by Invalid or BindInvalid
	shownInvalid  bool                 // Invalid, or inside an invalid Field
	minWidth      float64
	onChange      func(T)
	alignItem     bool
	wasOpen       bool
	native        bool
	anchorRect    ggui.Rect
	alignedHeight float64
	placedAnchor  ggui.Rect
	placedScreen  ggui.Size

	popup          *widget.PopupWidget
	text           *widget.TextWidget
	box            *widget.BoxWidget // the field's fill and border
	viewport       *selectViewport[T]
	list           *widget.BoxWidget // the open list's panel
	items          []*selectItem[T]
	indexByVal     map[T]int // first option index for each value, for O(1) indexOf
	labelWidths    selectLabelWidths
	rowOf          []int // each option's place among the list's rows, which include headings and separators
	motion         time.Duration
	pad            ggui.EdgeInsets
	textSize       ggui.Size
	triggerContent ggui.Widget
	triggerSize    ggui.Size
	highlight      int         // the option the keyboard is on while open, or -1
	selectedIndex  int         // cached index of value in options for the current Layout/Paint
	sides          JoinedSides // the sides a ButtonGroup joins the field on
	search         typeahead   // the search by typing under way
	pointer        controlkit.PointerMotion
	theme          *theme.Theme
	env            ggui.Env
}

// Select creates a dropdown bound to value, showing each option through
// fmt.Sprint until Format says otherwise. Space, Enter, Up or Down opens it;
// the arrow keys, Home and End move through the options and Escape closes
// it. Typing letters goes to the option they start: it is highlighted in
// the open list, and chosen while the list is closed. The options slice is
// shallow-copied.
func Select[T comparable](value ggui.Binding[T]) *SelectWidget[T] {
	property.Require(value, "Select")
	s := &SelectWidget[T]{value: value, label: sprint[T], highlight: -1, selectedIndex: -1, alignItem: true}
	s.inter.Role = ggui.RoleSelect
	s.inter.AutoKey()
	s.box = widget.EmptyBox()
	s.text = widget.Text("").NoWrap()
	column := newMenuColumn(nil)
	column.fill = true
	s.viewport = &selectViewport[T]{owner: s, column: column, offset: ggui.State(0.0)}
	s.viewport.scroll = widget.Scroll(column).BindOffset(s.viewport.offset)
	s.list = widget.Box(s.viewport)
	s.popup = widget.Popup(selectAnchor[T]{s: s}, menuSurface(s.list)).Keys(s).Owner(s)
	return s
}

// NativeSelect prefers the platform's checked native menu and falls back to
// the regular Select popup when no native menu is available (including probes).
func NativeSelect[T comparable](value ggui.Binding[T]) *SelectWidget[T] {
	return Select(value).Native(true)
}

// Native chooses whether opening first attempts a platform-native menu.
func (s *SelectWidget[T]) Native(v bool) *SelectWidget[T] { s.native = v; return s }

func (s *SelectWidget[T]) show() {
	if s.inter.IsInert() {
		return
	}
	if s.native {
		entries := make([]ggui.MenuItem, len(s.options))
		selected := reactive.Peek(s.value)
		for j, value := range s.options {
			entries[j] = ggui.MenuAction(s.label(value), "", func() {
				if !s.inter.IsInert() {
					setChanged(s.value, value, s.onChange)
				}
			}).BindChecked(ggui.Const(value == selected))
			if s.disabled != nil && s.disabled(value) {
				entries[j] = entries[j].BindEnabled(ggui.Const(false))
			}
		}
		if w := ggui.CurrentWindow(); w != nil && w.ShowContextMenu(s.anchorRect.Origin.Add(ggui.Pt(0, s.anchorRect.Size.H)), entries...) {
			return
		}
	}
	s.popup.Show()
}

// Options replaces the options with a shallow copy, including after mount,
// and removes any BindOptions binding. It leaves the value and open state
// unchanged and does not call OnChange. If the value is absent it remains
// displayed, with no highlighted option until keyboard or pointer input.
func (s *SelectWidget[T]) Options(options []T) *SelectWidget[T] {
	changed := s.setOptions(options)
	detached := s.optionProp.Set(s.options)
	if changed || detached {
		s.props.Changed()
	}
	return s
}

// BindOptions follows r at layout without rebuilding the control. Changes
// use the same snapshot and selection rules as Options. The last setting
// wins; r must be non-nil. Use Options to detach the source.
func (s *SelectWidget[T]) BindOptions(r ggui.Readable[[]T]) *SelectWidget[T] {
	if s.optionProp.Bind(r, "BindOptions") {
		s.props.Changed()
	}
	return s
}

func (s *SelectWidget[T]) setOptions(options []T) bool {
	if slices.Equal(s.options, options) {
		return false
	}
	s.options = slices.Clone(options)
	s.build()
	return true
}

// build makes the list's rows of the options: one row an option, under a
// heading where GroupBy names one, with a separator between groups.
func (s *SelectWidget[T]) build() {
	s.labelWidths = selectLabelWidths{}
	s.items = make([]*selectItem[T], len(s.options))
	s.rowOf = make([]int, len(s.options))
	if len(s.options) > 0 {
		if s.indexByVal == nil {
			s.indexByVal = make(map[T]int, len(s.options))
		} else {
			clear(s.indexByVal)
		}
	} else if s.indexByVal != nil {
		clear(s.indexByVal)
	}
	rows := make([]ggui.Widget, 0, len(s.options))
	previous := ""
	for i, value := range s.options {
		if _, dup := s.indexByVal[value]; !dup {
			s.indexByVal[value] = i
		}
		if s.group != nil {
			group := s.group(value)
			if i > 0 && group != previous {
				rows = append(rows, &menuDivider{plain: true})
			}
			if group != "" && (i == 0 || group != previous) {
				rows = append(rows, &menuLabelWidget{text: Caption(group).NoWrap(), plain: true})
			}
			previous = group
		}
		name := s.label(value)
		it := &selectItem[T]{owner: s, index: i, text: widget.Text(name).NoWrap()}
		it.Role = ggui.RoleOption
		it.SetName(name)
		it.SetInert(s.disabled != nil && s.disabled(value))
		// Replaced rows must not adopt a removed row's pointer state by position.
		it.SetKey(it)
		s.items[i], s.rowOf[i] = it, len(rows)
		rows = append(rows, it)
	}
	s.viewport.column = newMenuColumn(rows)
	s.viewport.column.fill = true
	s.viewport.column.cacheable = true
	s.viewport.scroll = widget.Scroll(s.viewport.column).BindOffset(s.viewport.offset)
	s.selectedIndex = s.index()
	s.highlight = s.selectedIndex
	s.viewport.reveal = true
}

// Format sets how each option is shown.
func (s *SelectWidget[T]) Format(fn func(T) string) *SelectWidget[T] {
	if fn == nil {
		fn = sprint[T]
	}
	s.label = fn
	s.build()
	s.props.Changed()
	return s
}

// GroupBy puts each option under the heading fn names for it, with a
// separator between one group and the next. Options of a group are the
// ones that follow each other; an empty name gives a group no heading.
// Passing nil lists the options flat again.
func (s *SelectWidget[T]) GroupBy(fn func(T) string) *SelectWidget[T] {
	s.group = fn
	s.build()
	s.props.Changed()
	return s
}

// DisabledOption greys out the options fn reports and keeps the pointer
// and the keyboard from choosing them. Passing nil enables them all.
func (s *SelectWidget[T]) DisabledOption(fn func(T) bool) *SelectWidget[T] {
	s.disabled = fn
	s.build()
	s.props.Changed()
	return s
}

// Placeholder sets the muted text the field shows while its value is not
// one of the options. Without one the field shows the value itself.
func (s *SelectWidget[T]) Placeholder(text string) *SelectWidget[T] {
	defer property.Watch(&s.props, &s.placeholder)()
	s.placeholder = text
	return s
}

// Small makes the field 28 pixels tall instead of 32, for dense toolbars
// and table rows.
func (s *SelectWidget[T]) Small() *SelectWidget[T] {
	defer property.Watch(&s.props, &s.small)()
	s.small = true
	return s
}

// Invalid marks the field as holding a value that failed validation: a
// Destructive border and ring. A Select inside a Field with an error is
// marked without it.
func (s *SelectWidget[T]) Invalid(v bool) *SelectWidget[T] {
	property.Set(&s.props, &s.invalidProp, v)
	return s
}

// BindInvalid follows r for Invalid without a rebuild.
func (s *SelectWidget[T]) BindInvalid(r ggui.Readable[bool]) *SelectWidget[T] {
	property.Bind(&s.props, &s.invalidProp, r, "BindInvalid")
	return s
}

// enabled reports whether option i can be chosen.
func (s *SelectWidget[T]) enabled(i int) bool { return !s.items[i].IsInert() }

// rowSpan is where option i sits in the list: its top, from the top of
// the first row, and its height.
func (s *SelectWidget[T]) rowSpan(i int) (top, height float64) {
	col := s.viewport.column
	r := s.rowOf[i]
	return col.tops[r], col.sizes[r].H
}

// radius is the field's corner radius.
func (s *SelectWidget[T]) radius(t *theme.Theme) float64 {
	if s.small {
		return min(t.RadiusSm, 10)
	}
	return t.Radius
}

// Describe implements ggui.Describer: the chosen option and whether the
// list is showing. The options themselves paint through the popup's
// overlay and hang under this node, not beside the tree.
func (s *SelectWidget[T]) Describe() ggui.SemanticsNode {
	return ggui.SemanticsNode{
		Role:     ggui.RoleSelect,
		Name:     s.inter.SemanticName(),
		Value:    s.label(reactive.Peek(s.value)),
		Expanded: ggui.Expandable(s.popup.IsOpen()),
		Disabled: s.inter.IsInert(),
		Actions: ggui.ActionPress | ggui.ActionFocus | ggui.ActionSelect |
			pick(s.popup.IsOpen(), ggui.ActionCollapse, ggui.ActionExpand),
	}
}

// Act implements ggui.Actor: opening and closing the list, and choosing
// the option a Select action names by value.
func (s *SelectWidget[T]) Act(a ggui.SemanticsAction) bool {
	if s.inter.IsInert() {
		return false
	}
	switch a.Kind {
	case ggui.ActionExpand:
		s.highlight = s.index()
		s.viewport.reveal = true
		s.show()
	case ggui.ActionCollapse:
		s.popup.Hide()
	case ggui.ActionSetValue, ggui.ActionSelect:
		for i, o := range s.options {
			if s.label(o) == a.Text && s.enabled(i) {
				s.choose(i)
				return true
			}
		}
		return false
	default:
		return false
	}
	return true
}

// Name names the dropdown for Probe.Find and the inspector.
func (s *SelectWidget[T]) Name(name string) *SelectWidget[T] { s.inter.SetName(name); return s }

// SetName implements Named.
func (s *SelectWidget[T]) SetName(name string) { s.inter.SetName(name) }

// HasName implements Named.
func (s *SelectWidget[T]) HasName() bool { return s.inter.HasName() }

// Semantics implements ggui.Semantic.
func (s *SelectWidget[T]) Semantics() (ggui.Role, string) { return s.inter.Semantics() }

// HitID implements ggui.Identified.
func (s *SelectWidget[T]) HitID() any { return s.inter.HitID() }

// ConsumesKey implements ggui.KeyConsumer: Up and Down open the list or
// move through it, and Home and End go to its ends while it is open.
func (s *SelectWidget[T]) ConsumesKey(ev ggui.KeyEvent) bool {
	if ev.Kind != ggui.KeyPress {
		return false
	}
	switch ev.Key {
	case ggui.KeyArrowUp, ggui.KeyArrowDown:
		return true
	case ggui.KeyHome, ggui.KeyEnd:
		return s.popup.IsOpen()
	}
	return ggui.Activates(ev)
}

// Disabled greys the dropdown out and ignores input while v is true.
func (s *SelectWidget[T]) Disabled(v bool) *SelectWidget[T] { s.inter.SetInert(v); return s }

// BindDisabled follows r for Disabled without a rebuild.
func (s *SelectWidget[T]) BindDisabled(r ggui.Readable[bool]) *SelectWidget[T] {
	s.inter.BindInert(r)
	return s
}

// TriggerContent replaces the visible label and chevron with a decorative
// widget inside the field's padding. The Select keeps its own input handling,
// accessible name, formatted value and option list; the face cannot take focus
// or intercept presses. Bind the face's text to value when it shows selection.
// Passing nil restores the default label and chevron.
func (s *SelectWidget[T]) TriggerContent(child ggui.Widget) *SelectWidget[T] {
	if !property.Same(s.triggerContent, child) {
		s.triggerContent = child
		s.props.Changed()
	}
	return s
}

// MinWidth sets the least width the field asks for; it is otherwise as
// wide as its widest option or custom trigger content, and fills a tight width.
func (s *SelectWidget[T]) MinWidth(w float64) *SelectWidget[T] {
	defer property.Watch(&s.props, &s.minWidth)()
	s.minWidth = w
	return s
}

// OnChange fires with the new value after the user picks one.
func (s *SelectWidget[T]) OnChange(fn func(T)) *SelectWidget[T] { s.onChange = fn; return s }

// AlignItemWithTrigger places the selected row over the trigger when opening
// (the default). Near window edges the list scrolls to preserve that alignment.
// False restores the usual below/above dropdown placement.
func (s *SelectWidget[T]) AlignItemWithTrigger(v bool) *SelectWidget[T] {
	defer property.Watch(&s.props, &s.alignItem)()
	if s.alignItem != v {
		s.wasOpen = false
	}
	s.alignItem = v
	return s
}

// Popup returns the popup the options open in.
func (s *SelectWidget[T]) Popup() *widget.PopupWidget { return s.popup }

// Layout implements Widget.
func (s *SelectWidget[T]) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer s.props.Layout().EndLayout()
	s.setOptions(s.optionProp.Get())
	s.inter.Sync()
	inert := s.inter.IsInert()
	if inert {
		s.popup.Hide()
	}
	s.theme = themeOf(env)
	t := s.theme
	// The sides a ButtonGroup joins the field on are the field's own: the
	// list it opens is laid out without them.
	s.sides, env = takeJoinedSides(env)
	s.env = env
	s.motion = env.Motion(t.MotionFast)
	inField, _ := env.Get(fieldInvalid)
	s.shownInvalid = s.invalidProp.Get() || inField
	s.pad = t.FieldPad
	if s.small {
		s.pad.Top, s.pad.Bottom = max(s.pad.Top-t.Space/4, 0), max(s.pad.Bottom-t.Space/4, 0)
	}
	if s.triggerContent == nil {
		// The chevron stands 8px in from the edge of a Select, shadcn's
		// pr-2, and 10px in from a NativeSelect's, its right-2.5.
		s.pad.Right = pick(s.native, t.Space*1.25, t.Space)
	}
	s.box.Radius(s.radius(t))
	panelBox(s.list, t.InternalMenu(widgetseal.Borrow()))
	// A list that opens over its trigger appears at once: it has no side
	// to come from. Read value tracked so Cached layouts invalidate on change.
	val := reactive.Get(s.value)
	index := s.indexOf(val)
	s.selectedIndex = index
	if s.highlight >= 0 && s.highlight < len(s.items) && !s.enabled(s.highlight) && s.highlight != s.selectedIndex {
		s.highlight = -1
	}
	s.popup.Animated(!(s.alignItem && index >= 0))
	least := t.Space * 18 // the list is never narrower than this
	// The label is one Text for the field's life, so its shaping survives
	// a relayout that changes neither the value nor the style.
	var ink color.Color = t.Fg
	content := ""
	if index < 0 && s.placeholder != "" {
		ink, content = t.MutedFg, s.placeholder
	} else {
		content = s.label(val)
	}
	if inert {
		ink = t.Disabled(ink)
	}
	s.text.Content(content).Color(ink)
	minH := 20 + s.pad.Vertical()
	if s.triggerContent != nil {
		// A custom face owns all available inner width, including the space the
		// default chevron occupies. Measure again at the chosen width so wrapped
		// labels and trailing icons respond to MinWidth and stretched layouts.
		faceEnv := env.WithText(ggui.TextStyle{Color: ink})
		inner := s.pad.Shrink(c).Loosen()
		natural := ggui.MeasureWidget(s.triggerContent, inner, faceEnv)
		w := clamp(max(s.pad.Inflate(natural).W, s.minWidth), c.MinW, c.MaxW)
		inner.MinW = max(0, w-s.pad.Horizontal())
		inner.MaxW = inner.MinW
		s.triggerSize = ggui.MeasureWidget(s.triggerContent, inner, faceEnv)
		s.list.Width(max(w, least))
		return s.popup.Layout(ggui.Constraints{MinW: w, MaxW: w, MinH: min(c.MaxH, max(c.MinH, minH)), MaxH: c.MaxH}, env)
	}
	widest := s.widestLabel(c, env, index)
	// The field holds its label, a gap and the chevron; the list under it,
	// just as wide, holds the same label and the room for a check mark.
	trail := s.chevronRoom(t)
	natural := widest + max(s.pad.Left+trail, t.PanelPad.Horizontal()+t.ItemPad.Left+menuMarkRoom(t))
	w := clamp(max(natural, s.minWidth), c.MinW, c.MaxW)
	s.list.Width(max(w, least)) // the popup follows its trigger, not the window width
	s.textSize = s.text.Layout(ggui.Loose(ggui.Sz(max(w-s.pad.Left-trail, 0), c.MaxH)), env)
	inner := ggui.Constraints{MinW: w, MaxW: w, MinH: min(c.MaxH, max(c.MinH, minH)), MaxH: c.MaxH}
	return s.popup.Layout(inner, env)
}

// chevronRoom is the width the field keeps right of its label: a gap, the
// chevron and the padding beside it.
func (s *SelectWidget[T]) chevronRoom(t *theme.Theme) float64 {
	return menuGap(t) + t.IconSize + s.pad.Right
}

// The option texts are fixed until build replaces them. Their unwrapped
// widths depend only on the inherited typography, display scale and fonts.
// The current placeholder is measured separately.
type selectLabelWidths struct {
	style            ggui.TextStyle
	scale, textScale float64
	generation       uint64
	widest           float64
}

// widestLabel is the width of the widest option's label, or of the
// placeholder while nothing is chosen: the field is as wide as that, so it
// does not resize as the value changes, and never wider than the row wants
// unless told to.
func (s *SelectWidget[T]) widestLabel(c ggui.Constraints, env ggui.Env, index int) float64 {
	style := env.Text()
	style.Color = nil
	scale, textScale, gen := ggui.CurrentScale(), env.TextScale(), ggui.InternalFontGeneration(widgetseal.Token{})
	cached := &s.labelWidths
	if cached.scale != scale || cached.textScale != textScale || cached.generation != gen || cached.style != style {
		widest := 0.0
		for _, it := range s.items {
			widest = max(widest, it.text.Layout(ggui.Loose(ggui.Sz(ggui.Unbounded, c.MaxH)), env).W)
		}
		*cached = selectLabelWidths{style: style, scale: scale, textScale: textScale, generation: gen, widest: widest}
	}
	widest := cached.widest
	if s.placeholder != "" && index < 0 {
		widest = max(widest, s.text.Layout(ggui.Loose(ggui.Sz(ggui.Unbounded, c.MaxH)), env).W)
	}
	return widest
}

// selectHoverSlot keeps the field's hover fill easing across rebuilds.
var selectHoverSlot = ggui.NewSlot[*ggui.Motion]("select hover")

// paintField paints the box with the current label and a chevron; it is
// what the popup's anchor draws.
func (s *SelectWidget[T]) paintField(dst *ggui.Canvas, r ggui.Rect) {
	t := themeOrDefault(s.theme)
	inert := s.inter.IsInert()
	s.anchorRect = r
	s.inter.Hit(dst, r, s, controlCursor(s.theme))
	s.positionList(dst, r)
	radius := s.radius(t)
	// On a dark theme the field lightens under the pointer.
	fill := t.Input
	if hover := controlkit.Ease(dst, t, s.inter.Anchor(r), selectHoverSlot, pick(s.inter.Hovered && !inert && controlkit.IsDark(t.Bg), 1.0, 0.0), s.motion); hover > 0 {
		fill = mix(fill, fade(t.InputBorder, .5), hover)
	}
	// The border keeps the InputBorder while the list is open or the field
	// was clicked: the Ring is the keyboard's, drawn by FocusRing
	// below, as shadcn's focus-visible:border-ring.
	border := t.InputBorder
	if s.shownInvalid {
		border = pick(controlkit.IsDark(t.Bg), fade(t.Destructive, .5), t.Destructive)
	}
	muted := t.MutedFg
	if inert {
		fill, border, muted = t.Disabled(fill), t.Disabled(border), t.Disabled(muted)
	}
	// In a ButtonGroup the field is joined to its neighbours as a button
	// is: square corners and no border of its own on the joined sides, the
	// group's radius, and its ring drawn by the group over them.
	sides := s.sides.within(dst)
	if sides.Any() {
		radius = t.Radius
		s.box.Fill(nil).Outline(0, nil)
		shape := joinedBox{rect: r, radius: radius, sides: sides}
		paintJoinedBox(dst, shape, fill, t.BorderWidth, border)
		if !inert {
			s.ringJoined(dst, shape, border)
		}
	} else {
		if s.shownInvalid && !inert {
			controlkit.FieldHalo(dst, t, r, radius, fieldRing(t, true))
		}
		s.box.Fill(fill).Outline(t.BorderWidth, border)
	}
	dst.Paint(s.box, r)
	if s.triggerContent != nil {
		inner := ggui.Rct(r.Origin.Add(ggui.Pt(s.pad.Left, s.pad.Top)), ggui.Sz(max(0, r.Size.W-s.pad.Horizontal()), max(0, r.Size.H-s.pad.Vertical())))
		at := ggui.Rct(inner.Origin.Add(ggui.Pt(0, (inner.Size.H-s.triggerSize.H)/2)), s.triggerSize)
		dst.Clip(inner).Inert().Paint(s.triggerContent, at)
	} else {
		dst.Clip(r).Paint(s.text, ggui.Rct(ggui.Pt(r.Origin.X+s.pad.Left, r.Origin.Y+(r.Size.H-s.textSize.H)/2), s.textSize))
		// The chevron is muted and points down whether or not the list is open.
		center := ggui.Pt(r.Origin.X+r.Size.W-s.pad.Right-t.IconSize/2, r.Origin.Y+r.Size.H/2)
		controlkit.PaintIconAt(dst, s.env, controlkit.IconMark{Role: icons.ChevronDown, Center: center, Size: t.IconSize, Color: muted})
	}
	if !s.shownInvalid && !sides.Any() {
		FocusRing(dst, &s.inter, Ring{Theme: t, Rect: r, Radius: radius, Color: t.Ring, Motion: s.motion})
	}
}

// ringJoined hands the ButtonGroup the field is joined in the field's
// ring, which the group draws over the neighbours painted after it: the
// destructive ring while the field is invalid, the keyboard's while it
// has visible focus, and none otherwise.
func (s *SelectWidget[T]) ringJoined(dst *ggui.Canvas, shape joinedBox, border color.Color) {
	t := themeOrDefault(s.theme)
	ring := joinedFocus{joinedBox: shape, on: true, width: t.BorderWidth}
	switch {
	case s.shownInvalid:
		ring.line, ring.halo = border, t.Halo(fieldRing(t, true))
	case s.inter.Focused && s.inter.FocusVisible:
		ring.line, ring.halo = t.Ring, t.Halo(t.Ring)
	default:
		return
	}
	if g, ok := dst.Enclosing().(*ButtonGroupWidget); ok {
		g.ring(ring)
	}
}

// selectAlignMargin is how far a list aligned to its selected item keeps
// from the top and the bottom of the window: the margin Base UI's
// SelectPopup falls back to there, where the positioner's collision
// padding does not apply.
const selectAlignMargin = 10.0

// positionList uses Popup's point placement, retaining its focus scope and
// dismissal behavior. Measuring selectViewport does not reset its scroll state.
func (s *SelectWidget[T]) positionList(dst *ggui.Canvas, r ggui.Rect) {
	open := s.popup.IsOpen()
	opening := open && !s.wasOpen
	s.wasOpen = open
	if !open {
		return
	}
	index := s.selectedIndex
	screen := dst.Size()
	if !s.alignItem || index < 0 || screen.H <= 0 {
		s.list.AutoMaxHeight()
		s.popup.AnchorPosition()
		s.popup.Gap(4)
		return
	}
	// Keep placement stable while the user highlights or scrolls other rows.
	if !opening && r == s.placedAnchor && screen == s.placedScreen {
		return
	}
	s.placedAnchor, s.placedScreen = r, screen
	s.list.AutoMaxHeight()
	natural := s.list.Layout(ggui.Loose(ggui.Sz(screen.W, ggui.Unbounded)), theme.MenuEnv(s.env))
	top, rowHeight := s.rowSpan(index)
	th := themeOrDefault(s.theme)
	center := th.PanelPad.Top + top + rowHeight/2
	wantedY := r.Center().Y - center
	// An aligned list keeps selectAlignMargin from the window's top and
	// bottom.
	room := max(screen.H-2*selectAlignMargin, 0)
	height := min(natural.H, room)
	y := clamp(wantedY, selectAlignMargin, selectAlignMargin+room-height)
	offset := clamp(y-wantedY, 0, max(0, natural.H-height))
	if natural.H > room {
		// For a scrolling list, reserve only the room needed below the
		// selected row. This permits exact alignment even near the last row.
		y = max(selectAlignMargin, wantedY)
		offset = max(0, selectAlignMargin-wantedY)
		height = max(0, min(natural.H-offset, selectAlignMargin+room-y))
	}
	s.alignedHeight = height
	s.list.MaxHeight(height)
	reactive.Set(s.viewport.offset, offset)
	s.viewport.reveal = true
	// Align label starts as well where the window has enough horizontal room.
	x := r.Origin.X + s.pad.Left - th.PanelPad.Left - th.ItemPad.Left
	s.popup.Gap(0).ShowAt(ggui.Pt(x, y))
}

// Paint implements Widget.
func (s *SelectWidget[T]) Paint(dst *ggui.Canvas, r ggui.Rect) {
	s.selectedIndex = s.index()
	if s.highlight >= 0 && s.highlight < len(s.items) && !s.enabled(s.highlight) && s.highlight != s.selectedIndex {
		s.highlight = -1
	}
	dst.Paint(s.popup, r)
}

func (s *SelectWidget[T]) indexOf(v T) int {
	if i, ok := s.indexByVal[v]; ok {
		return i
	}
	return -1
}

func (s *SelectWidget[T]) index() int {
	return s.indexOf(reactive.Peek(s.value))
}

func (s *SelectWidget[T]) choose(i int) {
	if i < 0 || i >= len(s.options) || !s.enabled(i) {
		return
	}
	setChanged(s.value, s.options[i], s.onChange)
	s.selectedIndex = s.index()
	s.popup.Hide()
}

func (s *SelectWidget[T]) toggle() {
	if s.popup.IsOpen() {
		s.popup.Hide()
		return
	}
	s.highlight = s.index()
	s.viewport.reveal = true
	s.search.clear()
	s.show()
}

// HandleKey implements KeyHandler.
func (s *SelectWidget[T]) HandleKey(ev ggui.KeyEvent) {
	if s.inter.IsInert() {
		return
	}
	s.inter.Keyboard(ev, nil)
	if ev.Kind == ggui.KeyBlur {
		s.popup.Hide()
		s.search.clear()
	}
	if ev.Kind == ggui.KeyText {
		s.typeahead(ev.Text)
		return
	}
	if ev.Kind != ggui.KeyPress {
		return
	}
	if ev.Key == ggui.KeySpace && s.search.active(ggui.Now(), selectTypeaheadReset) {
		// A space in the middle of a search is part of it, as Base UI's
		// typeahead has it; the text event that follows adds it.
		return
	}
	if ggui.Activates(ev) {
		s.keyActivate()
		return
	}
	switch ev.Key {
	case ggui.KeyEscape:
		s.popup.Hide()
	case ggui.KeyArrowUp, ggui.KeyArrowDown, ggui.KeyHome, ggui.KeyEnd:
		s.keyMove(ev)
	}
}

// keyActivate chooses the highlighted option of the open list, or else
// opens or closes the list.
func (s *SelectWidget[T]) keyActivate() {
	open := s.popup.IsOpen()
	if open && s.highlight >= 0 {
		s.choose(s.highlight)
		return
	}
	s.toggle()
	if !open && s.highlight < 0 && len(s.options) > 0 {
		// Opened from the keyboard with nothing chosen, the list
		// starts on its first option.
		s.highlight = controlkit.StepIndex(-1, 1, len(s.options), s.enabled)
	}
}

// keyMove moves the highlight of the open list on an arrow, Home or End,
// and opens the closed list on an arrow.
func (s *SelectWidget[T]) keyMove(ev ggui.KeyEvent) {
	if len(s.options) == 0 {
		return
	}
	if s.popup.IsOpen() {
		// The list does not wrap: Base UI's Select leaves loopFocus off.
		s.highlight, _ = navIndexBounded(ev, navVertical, s.highlight, len(s.options), s.enabled)
		s.viewport.reveal = true
		return
	}
	if ev.Key == ggui.KeyArrowUp || ev.Key == ggui.KeyArrowDown {
		// An arrow opens the list on the chosen option, as Base UI's
		// trigger does, or on the near end when nothing is chosen.
		s.toggle()
		if s.highlight < 0 {
			s.highlight, _ = navIndex(ev, navVertical, -1, len(s.options), s.enabled)
		}
	}
}

// typeahead takes typed text as a search of the options' labels: while the
// list is open the match is highlighted, and while it is closed the match
// becomes the value. Letters typed in quick succession spell a prefix; one
// letter repeated steps through the options starting with it. A search
// starts after the chosen option, or after the highlighted one when
// nothing is chosen, as Base UI's does.
func (s *SelectWidget[T]) typeahead(text string) {
	open := s.popup.IsOpen()
	start := s.index()
	if start < 0 && open {
		start = s.highlight
	}
	i := s.search.search(text, ggui.Now(), selectTypeaheadReset, start,
		typeaheadRows{n: len(s.options), label: func(i int) string { return s.items[i].SemanticName() }, available: s.enabled})
	switch {
	case i < 0:
	case open:
		s.highlight, s.viewport.reveal = i, true
	case i != s.index():
		setChanged(s.value, s.options[i], s.onChange)
	}
}

// Adopt implements ggui.Adopter: an open list carries across a rebuild.
func (s *SelectWidget[T]) Adopt(prev any) {
	if p, ok := prev.(*SelectWidget[T]); ok {
		s.inter.Adopt(&p.inter)
		if p.highlight < 0 || len(s.options) == 0 {
			s.highlight = -1
		} else {
			s.highlight = min(p.highlight, len(s.options)-1)
		}
		s.search = p.search
		s.pointer = p.pointer
		reactive.Set(s.viewport.offset, reactive.Peek(p.viewport.offset))
		s.viewport.reveal = p.viewport.reveal
		s.wasOpen = p.wasOpen
		s.alignedHeight = p.alignedHeight
		s.placedAnchor, s.placedScreen = p.placedAnchor, p.placedScreen
		s.list.MaxHeight(s.alignedHeight)
		if p.popup.IsOpen() {
			s.popup.Show()
		}
		return
	}
	s.inter.Adopt(prev)
}

// HandlePointer implements PointerHandler.
func (s *SelectWidget[T]) HandlePointer(ev ggui.PointerEvent) bool {
	if ev.Kind != ggui.PointerCancel && s.inter.IsInert() {
		return false
	}
	if ev.Kind == ggui.PointerMove || ev.Kind == ggui.PointerDown || ev.Kind == ggui.PointerUp {
		s.pointer.Moved(ev.Pos)
	}
	return s.inter.Pointer(ev, s.toggle)
}
