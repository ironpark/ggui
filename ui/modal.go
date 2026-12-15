package ui

import (
	"image/color"
	"reflect"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// modalBlur is how far the window behind a modal panel is blurred, in
// pixels: shadcn's backdrop-blur-xs.
const modalBlur = 4

// modal is the half of a modal panel that Dialog and Sheet share: what is
// shown, what it is called, whether a click beside it closes it, and the
// scrim, focus trap and sink that make it modal at all. The two differ only
// in where the panel goes and whether it slides there, which is the half
// each of them keeps.
type modal struct {
	open        ggui.Binding[bool]
	content     ggui.Widget
	title       *widget.TextWidget
	description *widget.TextWidget
	actions     []ggui.Widget // what Footer was given
	actionsRev  int           // counts the calls to setFooter
	evenActions bool          // the actions share the footer's width equally
	name        string
	defaultName func(*Strings) string // names the panel while name is empty, or nil
	words       *Strings              // the Strings of the last layout
	compact     bool
	dismissible bool
	onClose     func()
	hideClose   bool
	closeButton *ButtonWidget
	closeSize   ggui.Size

	// What build assembled, and from which parts: it is put together again
	// only when one of them is replaced, and restyled every layout.
	parts  modalParts
	shape  modalShape
	header *widget.ColumnWidget
	body   *widget.ColumnWidget
	stack  *widget.ColumnWidget // the body over a full-height panel's stacked footer, or nil
	inner  *widget.BoxWidget    // pads the header and the content, not the footer
	styled *widget.StyledWidget
	footer *modalFooter

	panel *widget.BoxWidget
	theme theme.Theme
	env   ggui.Env
	rect  ggui.Rect

	userKey any    // explicit key set by .Key(k)
	autoID  any    // positional AutoKey captured at construction
	kind    string // "dialog", "alertdialog", "sheet", or "drawer"
}

type (
	modalAutoKey struct {
		auto any
		kind string
	}
	modalTrapKey struct {
		id   any
		kind string
	}
	modalPartKey struct {
		id   any
		part string
	}
)

// comparableKey reports whether v can be compared with == without panicking,
// including structs/arrays that contain non-comparable interface payloads.
func comparableKey(v any) bool {
	if v == nil {
		return true
	}
	return comparableValue(reflect.ValueOf(v))
}

func comparableValue(v reflect.Value) bool {
	if !v.IsValid() {
		return true
	}
	if !v.Type().Comparable() {
		return false
	}
	switch v.Kind() {
	case reflect.Interface:
		return v.IsNil() || comparableValue(v.Elem())
	case reflect.Array:
		for i := range v.Len() {
			if !comparableValue(v.Index(i)) {
				return false
			}
		}
	case reflect.Struct:
		for i := range v.NumField() {
			if !comparableValue(v.Field(i)) {
				return false
			}
		}
	}
	return true
}

// autoKey returns the current reactive owner's positional AutoID, or nil
// outside any keyed root.
func autoKey() any {
	var i ggui.Interactive
	i.AutoKey()
	return i.HitID()
}

// stateKey returns the stable identity used to retain modal animation state
// and FocusTrap ownership across rebuilds, or nil when neither Key nor an
// active builder AutoID is available (in which case instance fields are used).
func (m *modal) stateKey() any {
	if m.userKey != nil {
		return m.userKey
	}
	if m.autoID != nil {
		return modalAutoKey{auto: m.autoID, kind: m.kind}
	}
	return nil
}

// trapOwner returns a stable FocusTrap scope owner across rebuilds while
// keeping fallback for unkeyed hoisted modals or uncomparable user keys.
func (m *modal) trapOwner(fallback any) any {
	if k := m.stateKey(); k != nil && comparableKey(k) {
		return modalTrapKey{id: k, kind: m.kind}
	}
	return fallback
}

// partKey returns a stable hit/focus key for an internal chrome button
// (such as close, confirm, or cancel) scoped to this modal's identity.
func (m *modal) partKey(part string) any {
	if k := m.stateKey(); k != nil {
		return modalPartKey{id: k, part: part}
	}
	return nil
}

// modalParts is what a panel was assembled from.
type modalParts struct {
	title, description *widget.TextWidget
	actionsRev         int
	evenActions        bool
	band, fill         bool
}

// modalShape is what a kind of panel decides about the parts all of them
// share. Each owner passes its own to build every layout.
type modalShape struct {
	headerGap float64 // between the title and the description
	// titleLeading is the title's line height as a multiple of its size: 1
	// for a Dialog's leading-none, 1.5 for the text-base a Sheet's title
	// is left in. Zero leaves the theme's Heading as it is.
	titleLeading float64
	closeInset   float64 // from the close button to the panel's top and outer edge
	// band draws the footer as Dialog's does: a tinted strip from edge to
	// edge under a line, its actions in a row at the end. Without it the
	// actions are stacked at full width, as a Sheet's are.
	band bool
	// fill says the panel is stretched along its height, so the footer goes
	// to its bottom rather than under the content.
	fill bool
	// topInset is room kept clear above the header, inside the padding or
	// without it: where a drawer's handle goes.
	topInset    float64
	fillColor   color.Color         // nil for an owner that paints the surface itself
	shadow      [2]ggui.ShadowStyle // the layers; a nil Color leaves one out
	borderWidth float64
	border      color.Color
	radius      float64
}

// mutedText is the style of a description: the theme's body text in its
// muted color.
func mutedText(t *theme.Theme) ggui.TextStyle {
	s := t.Text
	s.Color = t.MutedFg
	return s
}

// setTitle puts a heading above the content and names the panel with it.
func (m *modal) setTitle(s string) { m.title, m.name = Heading(s), s }

// setDescription puts a line of muted text under the title; an empty
// string takes it away.
func (m *modal) setDescription(s string) {
	switch {
	case s == "":
		m.description = nil
	case m.description == nil:
		m.description = widget.Text(s)
	default:
		m.description.Content(s)
	}
}

// setFooter puts actions at the foot of the panel; none takes the footer
// away.
func (m *modal) setFooter(actions []ggui.Widget) {
	m.actions = actions
	m.actionsRev++
}

// Close closes the panel.
func (m *modal) Close() {
	if !ggui.Untrack(m.open.Get) {
		return
	}
	m.open.Set(false)
	if !ggui.Untrack(m.open.Get) && m.onClose != nil {
		m.onClose()
	}
}

// Rect returns where the panel was last painted.
func (m *modal) Rect() ggui.Rect { return m.rect }

// Semantics implements ggui.Semantic.
func (m *modal) Semantics() (ggui.Role, string) {
	if m.name == "" && m.defaultName != nil {
		return ggui.RoleDialog, m.defaultName(m.words.orDefault())
	}
	return ggui.RoleDialog, m.name
}

// build makes the panel out of the title, the description, the content and
// the footer, on the surface every floating thing uses and in the shape its
// owner asks for. The caller lays it out when it knows the room.
func (m *modal) build(env ggui.Env, shape modalShape) {
	m.theme, m.env, m.shape = theme.Of(env), env, shape
	t := &m.theme
	if m.closeButton == nil {
		m.closeButton = ButtonWith(Icon(icons.Close), m.Close).Ghost().Size(ButtonIconSmall)
	}
	if pk := m.partKey("close"); pk != nil {
		m.closeButton.Key(pk)
	}
	m.words = stringsOf(env)
	m.closeButton.Name(m.words.Close)
	m.closeSize = m.closeButton.Layout(ggui.Loose(ggui.Sz(t.ControlSize*2, t.ControlSize*2)), env)
	parts := modalParts{m.title, m.description, m.actionsRev, m.evenActions, shape.band, shape.fill}
	if m.panel == nil || parts != m.parts {
		m.parts = parts
		m.assemble()
	}
	if m.description != nil {
		m.description.Style(mutedText(t))
	}
	if m.title != nil && shape.titleLeading != 0 {
		m.title.LineHeight(shape.titleLeading)
	}
	if m.header != nil {
		m.header.Gap(shape.headerGap)
	}
	m.body.Gap(t.Space * 2)
	if m.stack != nil {
		m.stack.Gap(t.Space * 2)
	}
	m.styled.Color(t.PopoverFg)
	pad := pick(m.compact, ggui.EdgeInsets{}, t.CardPad)
	pad.Top += shape.topInset
	m.inner.Padding(pad)
	m.panel.Fill(shape.fillColor).Shadow(shape.shadow[:]...).Outline(shape.borderWidth, shape.border).Radius(shape.radius)
}

// assemble puts the parts together: the header and the content in a padded
// column, and under it the footer, which a band takes to the panel's edges.
func (m *modal) assemble() {
	var rows []ggui.Widget
	m.header = nil
	if m.title != nil || m.description != nil {
		var lines []ggui.Widget
		if m.title != nil {
			lines = append(lines, m.title)
		}
		if m.description != nil {
			lines = append(lines, m.description)
		}
		m.header = widget.Column(lines...).Align(widget.AlignStretch)
		rows = append(rows, m.header)
	}
	m.footer = nil
	m.stack = nil
	if len(m.actions) > 0 {
		m.footer = &modalFooter{m: m, band: m.shape.band}
		m.footer.assemble(m.actions, m.evenActions)
	}
	var top ggui.Widget
	switch {
	case m.footer != nil && !m.shape.band && m.shape.fill:
		// Stacked actions belong with the content, inside its padding, at
		// the bottom of the panel. The content takes up to the room they
		// leave and no more, so content that flexes, a form in a Scroll
		// say, scrolls above them instead of pushing them out of the panel.
		m.body = widget.Column(append(rows, widget.Flexible(m.content))...).Align(widget.AlignStretch)
		m.stack = widget.Column(widget.Expanded(m.body), m.footer).Align(widget.AlignStretch)
		top = m.stack
	case m.footer != nil && !m.shape.band:
		m.body = widget.Column(append(rows, m.content, m.footer)...).Align(widget.AlignStretch)
		top = m.body
	default:
		m.body = widget.Column(append(rows, m.content)...).Align(widget.AlignStretch)
		top = m.body
	}
	m.styled = widget.Styled(top)
	m.inner = widget.Box(m.styled)
	if m.footer != nil && m.shape.band {
		m.panel = widget.Box(widget.Column(m.inner, m.footer).Align(widget.AlignStretch))
		return
	}
	m.panel = widget.Box(m.inner)
}

// modalFooter is a panel's actions. As a band it is the strip at the foot
// of a Dialog: tinted, under a line, as wide as the panel and rounded with
// it. Otherwise it is a Sheet's stack of full-width actions, which keeps to
// the bottom of whatever room it is given.
type modalFooter struct {
	m     *modal
	band  bool
	box   *widget.BoxWidget
	row   *widget.RowWidget
	stack *widget.ColumnWidget
	size  ggui.Size
}

func (f *modalFooter) assemble(actions []ggui.Widget, even bool) {
	if !f.band {
		f.stack = widget.Column(actions...).Align(widget.AlignStretch)
		f.box = widget.Box(f.stack)
		return
	}
	children := make([]ggui.Widget, 0, len(actions)+1)
	if !even {
		children = append(children, widget.Spacer())
	}
	for _, a := range actions {
		if even {
			a = widget.Expanded(a)
		}
		children = append(children, a)
	}
	f.row = widget.Row(children...)
	f.box = widget.Box(f.row)
}

// Layout implements ggui.Widget.
func (f *modalFooter) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	t := f.m.theme
	if !f.band {
		f.stack.Gap(t.Space)
		f.size = f.box.Layout(ggui.Constraints{MinW: c.MinW, MaxW: c.MaxW, MaxH: c.MaxH}, env)
		return c.Constrain(f.size)
	}
	f.row.Gap(t.Space)
	f.box.Padding(t.CardPad)
	f.size = f.box.Layout(c, env)
	return f.size
}

// Paint implements ggui.Widget.
func (f *modalFooter) Paint(dst *ggui.Canvas, r ggui.Rect) {
	if !f.band {
		// At the bottom of the room: a sheet's actions sit at its foot.
		dst.Paint(f.box, ggui.Rct(ggui.Pt(r.Origin.X, r.Origin.Y+r.Size.H-f.size.H), ggui.Sz(r.Size.W, f.size.H)))
		return
	}
	t, s := f.m.theme, f.m.shape
	// The tint stays inside the panel's border and follows its bottom
	// corners: a rounded box as tall again as the corners, with only the
	// footer's part of it let through.
	bw := s.borderWidth
	in := ggui.Rct(r.Origin.Add(ggui.Pt(bw, 0)), ggui.Sz(max(r.Size.W-2*bw, 0), max(r.Size.H-bw, 0)))
	radius := max(s.radius-bw, 0)
	tall := ggui.Rct(in.Origin.Sub(ggui.Pt(0, radius)), ggui.Sz(in.Size.W, in.Size.H+radius))
	dst.Clip(in).FillRoundRect(tall, radius, fade(t.Muted, .5))
	dst.FillRect(ggui.Rct(in.Origin, ggui.Sz(in.Size.W, t.BorderWidth)), t.Border)
	dst.Paint(f.box, r)
}

// paintContent dims the window, takes what lands on it, and paints content
// at rect inside a focus trap. owner is the widget the node belongs to, so a
// screen reader and Probe.Find see the dialog or the sheet rather than this.
func (m *modal) paintContent(dst *ggui.Canvas, screen ggui.Size, rect ggui.Rect, scrim color.Color, owner ggui.Semantic, content ggui.Widget) {
	m.rect = rect
	dst.BackdropBlur(ggui.Rect{Size: screen}, 0, modalBlur)
	dst.FillRect(ggui.Rect{Size: screen}, scrim)
	dst.HitPointer(ggui.Rect{Size: screen}, modalScrim{m})
	// Nothing under the scrim can be pointed at, so nothing there chooses
	// the cursor: the panel's own controls ask over it.
	dst.HitCursor(ggui.Rect{Size: screen}, ggui.CursorShapeDefault)
	// The panel is the node; the scrim is a way of taking clicks, not an
	// element, so it describes nothing.
	dst.DescribeNode(rect, owner, func(dst *ggui.Canvas) {
		dst.FocusTrap(m.trapOwner(owner), m.Close, func(dst *ggui.Canvas) {
			sink := modalSink{owner: owner, rtl: m.env.Direction() == ggui.DirRTL}
			dst.HitPointer(rect, sink)
			dst.HitWithin(rect, sink)
			dst.Paint(content, rect)
		})
	})
}

// modalScrim covers the window under an open panel: a press closes it when
// it may be dismissed, and nothing reaches what is beneath either way.
type modalScrim struct{ m *modal }

func (s modalScrim) HandlePointer(ev ggui.PointerEvent) bool {
	if ev.Kind == ggui.PointerDown && ev.Button == ggui.MouseButtonLeft && s.m.dismissible {
		s.m.Close()
		return true
	}
	// The scrim covers the window and looks the same whatever reaches it.
	ggui.NoRepaint()
	return true
}

// modalSink keeps presses inside the panel from reaching the scrim, steps
// focus on unconsumed bare arrow keys, and names the panel for Probe.Find.
type modalSink struct {
	owner ggui.Semantic
	rtl   bool
}

func (s modalSink) HandlePointer(ev ggui.PointerEvent) bool {
	ggui.NoRepaint() // it shows nothing of its own: the panel's controls paint for what reaches them
	return ev.Kind != ggui.PointerScroll
}

func (s modalSink) HandleKeyWithin(ev ggui.KeyEvent) bool {
	if ev.Kind != ggui.KeyPress || ev.Mods != (ggui.Mods{}) {
		return false
	}
	switch controlkit.DirectionalKey(ev, s.rtl).Key {
	case ggui.KeyArrowLeft, ggui.KeyArrowUp:
		ggui.MoveFocus(-1)
		return true
	case ggui.KeyArrowRight, ggui.KeyArrowDown:
		ggui.MoveFocus(1)
		return true
	}
	return false
}

func (s modalSink) Semantics() (ggui.Role, string) { return s.owner.Semantics() }

func (m *modal) paintSurface(dst *ggui.Canvas, r ggui.Rect) {
	dst.Paint(m.panel, r)
	m.paintClose(dst, r)
}

// paintClose paints the close button in the panel's top trailing corner.
func (m *modal) paintClose(dst *ggui.Canvas, r ggui.Rect) {
	if m.hideClose {
		return
	}
	inset := m.shape.closeInset
	btn := ggui.Rct(ggui.Pt(r.Origin.X+r.Size.W-m.closeSize.W-inset, r.Origin.Y+inset), m.closeSize)
	dst.Paint(m.closeButton, mirrorHorizontal(btn, r, m.env.Direction() == ggui.DirRTL))
}
