package ggui

import (
	"image/color"

	"github.com/ironpark/ggui/internal/a11y"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
)

// Role says what kind of element a node or region is. The ui package fills
// it in; Probe.Find, the inspector and the semantics tree read it. The
// control roles name things the user acts on, the rest name content and
// structure a screen reader still has to read out.
//
// It is defined in the a11y package, so that a bridge can read a role
// without importing this one.
type Role = a11y.Role

// The control roles: things the user acts on.
const (
	RoleButton     = a11y.RoleButton
	RoleCheckbox   = a11y.RoleCheckbox
	RoleRadio      = a11y.RoleRadio
	RoleSwitch     = a11y.RoleSwitch
	RoleSlider     = a11y.RoleSlider
	RoleTextField  = a11y.RoleTextField
	RoleSelect     = a11y.RoleSelect
	RoleOption     = a11y.RoleOption
	RoleMenu       = a11y.RoleMenu
	RoleMenuItem   = a11y.RoleMenuItem
	RoleTab        = a11y.RoleTab
	RoleTabs       = a11y.RoleTabs
	RoleDisclosure = a11y.RoleDisclosure
	RoleDialog     = a11y.RoleDialog
	RoleRow        = a11y.RoleRow
	RoleAccordion  = a11y.RoleAccordion
	RoleCombobox   = a11y.RoleCombobox
	RoleSeparator  = a11y.RoleSeparator
	RoleSpinButton = a11y.RoleSpinButton
	RoleTreeItem   = a11y.RoleTreeItem
)

// Content and structure: these describe what is on screen rather than what
// takes input, so they live in the semantics tree alone and never register
// a hit region.
const (
	RoleText     = a11y.RoleText
	RoleHeading  = a11y.RoleHeading
	RoleImage    = a11y.RoleImage
	RoleList     = a11y.RoleList
	RoleListItem = a11y.RoleListItem
	RoleGroup    = a11y.RoleGroup
	RoleProgress = a11y.RoleProgress
	RoleLink     = a11y.RoleLink
	RoleToolbar  = a11y.RoleToolbar
	RoleStatus   = a11y.RoleStatus
	RoleWindow   = a11y.RoleWindow
	RoleTable    = a11y.RoleTable
	RoleTree     = a11y.RoleTree
	RoleCell     = a11y.RoleCell
	RoleHeader   = a11y.RoleHeader
)

// Control is a widget that takes both pointer and keyboard input.
type Control interface {
	PointerHandler
	KeyHandler
}

// Semantic is a handler that reports a role and a label for its region;
// Interactive implements it. Probe.Find looks regions up by them.
type Semantic interface {
	Semantics() (Role, string)
}

// Interactive is the input state a control shares with every other:
// whether it takes input, hover, press, keyboard focus and whether that
// focus should be shown. Embed it, call Hit from Paint and Pointer and
// Keyboard from the handlers, and the state carries across a rebuild
// through Adopt for free. The ui package's controls are built on it.
type Interactive struct {
	Hovered      bool
	Pressed      bool
	Focused      bool
	FocusVisible bool
	Role         Role
	id           any
	auto         any
	properties   property.Owner
	name         property.Value[string]
	inert        property.Value[bool]
}

// SetName sets the accessible name and removes a name binding.
func (s *Interactive) SetName(name string) {
	if s.name.Set(name) {
		s.properties.Changed()
	}
}

// SemanticName returns the resolved explicit name without a control's fallback.
func (s *Interactive) SemanticName() string { s.properties.Read(); return s.name.Get() }

// HasName reports whether a name was set or bound, including an empty binding.
func (s *Interactive) HasName() bool { return s.name.Bound() || s.name.Current() != "" }

// BindName borrows a non-nil name reader until SetName or another BindName.
func (s *Interactive) BindName(r Readable[string]) {
	if s.name.Bind(r, "BindName") {
		s.properties.Changed()
	}
}

// SetInert changes input availability and removes an inert binding.
func (s *Interactive) SetInert(v bool) {
	if s.inert.Set(v) {
		s.properties.Changed()
	}
}

// IsInert reports whether the control currently ignores input.
func (s *Interactive) IsInert() bool { s.properties.Read(); return s.inert.Get() }

// AutoKey takes the identity the keyed component being built gives the
// control, if any; a constructor calls it. SetKey overrides it.
func (s *Interactive) AutoKey() { s.auto = reactive.AutoID() }

// Semantics implements Semantic.
func (s *Interactive) Semantics() (Role, string) {
	return s.Role, s.SemanticName()
}

// ConsumesKey implements KeyConsumer: a control acts on Space and Enter.
// A control that acts on more keys overrides it.
func (s *Interactive) ConsumesKey(ev KeyEvent) bool { return Activates(ev) }

// BindInert borrows a non-nil reader for input availability.
func (s *Interactive) BindInert(r Readable[bool]) {
	if s.inert.Bind(r, "BindInert") {
		s.properties.Changed()
	}
}

// Sync resolves input properties in the current tracking scope. Layout and
// Paint call it before consuming the control's state.
func (s *Interactive) Sync() { s.properties.Read(); s.name.Get(); s.inert.Get() }

// SetKey gives the control an identity, so a rebuilt one that also moved
// keeps its state. Without one its Rect identifies it.
func (s *Interactive) SetKey(k any) { s.id = k }

// HitID implements Identified: what SetKey set, else what AutoKey took, else nil.
func (s *Interactive) HitID() any {
	if s.id != nil {
		return s.id
	}
	return s.auto
}

// Anchor returns where to retain state for r: the control's ID when it has
// one, else r.
func (s *Interactive) Anchor(r Rect) Anchor { return Anchor{Rect: r, ID: s.HitID()} }

func (s *Interactive) state() *Interactive { return s }

// Hit registers r for pointer, keys and the cursor, unless Inert, and
// describes the control into the frame's semantics tree either way. A
// disabled control takes no input, which is why the regions are skipped,
// but it is still on screen and a screen reader must still read it out,
// which is why the node is not. cursor is what the pointer shows over the
// control whatever it is painted over: one asking for CursorShapeDefault
// inside a text field shows the arrow there, not the field's beam.
func (s *Interactive) Hit(dst *Canvas, r Rect, h Control, cursor CursorShape) {
	s.HitReach(dst, r, Rect{}, h, cursor)
}

// HitReach is Hit with the pointer landing in reach as well as in r: a
// small control is easier to hit than to see, as a checkbox with a margin
// around its box is. r stays the control's Rect in every other way, the
// one a probe finds, a reveal scrolls to and a rebuilt control is matched
// by, and the two are one region: the pointer crossing from one into the
// other neither leaves nor enters. An empty reach adds nothing.
func (s *Interactive) HitReach(dst *Canvas, r, reach Rect, h Control, cursor CursorShape) {
	s.properties.Read()
	_ = s.name.Get()
	inert := s.inert.Get()
	if dst == nil {
		return
	}
	if dst.explicitInert {
		return
	}
	if dst.inert {
		if !inert && dst.HasFocus(h) {
			dst.fs().focusPainted = true
		}
		return
	}
	id := idOf(h)
	var role Role
	var label string
	hasSem := false
	if !inert {
		// Register all three handlers together so adoption runs once.
		reg := hitRegion{
			rect:    r,
			reach:   reach,
			pointer: h,
			key:     h,
			cursor:  cursor,
			shaped:  true,
			id:      id,
			scope:   dst.scope,
			group:   dst.group,
		}
		if i, merged := dst.addRegion(&reg, nil); i >= 0 {
			if sem, ok := h.(Semantic); ok {
				role, label = sem.Semantics()
				hasSem = true
				if !merged || role != "" {
					hits := dst.fs().hits
					hits[i].role, hits[i].label = role, label
				}
			}
		}
	}
	// Describe the adopted state, including a rebuilt field's selection.
	if !dst.fs().semOff {
		dst.describeControl(r, h, id, s, role, label, hasSem)
	}
}

// Pointer tracks hover and press and calls onTap on a left click. Press is
// cleared by PointerUp or PointerCancel, not by leaving, so a drag that strays outside keeps
// going. Scroll is left to whatever is behind.
func (s *Interactive) Pointer(ev PointerEvent, onTap func()) bool {
	switch ev.Kind {
	case PointerEnter, PointerMove:
		s.Hovered = true
	case PointerExit:
		s.Hovered = false
	case PointerDown:
		s.Pressed = ev.Button == MouseButtonLeft
	case PointerUp:
		s.Pressed = false
	case PointerCancel:
		s.Pressed, s.Hovered = false, false
	case PointerTap:
		if ev.Button == MouseButtonLeft && onTap != nil {
			onTap()
		}
	case PointerScroll:
		return false
	}
	return true
}

// Keyboard tracks focus and calls onActivate for Space or Enter.
func (s *Interactive) Keyboard(ev KeyEvent, onActivate func()) {
	switch ev.Kind {
	case KeyFocus:
		s.Focused, s.FocusVisible = true, ev.Key == KeyTab
	case KeyBlur:
		s.Focused, s.FocusVisible = false, false
	}
	if Activates(ev) && onActivate != nil {
		onActivate()
	}
}

// Activates reports whether ev is the key press that triggers a control:
// Space or Enter.
func Activates(ev KeyEvent) bool {
	return ev.Kind == KeyPress && (ev.Key == KeySpace || ev.Key == KeyEnter || ev.Key == KeyNumpadEnter)
}

// FocusRing outlines r in c when focus is visible.
func (s *Interactive) FocusRing(dst *Canvas, r Rect, radius float64, c color.Color) {
	if !s.Focused || !s.FocusVisible {
		return
	}
	ring := Rct(r.Origin.Add(Pt(-2, -2)), Sz(r.Size.W+4, r.Size.H+4))
	dst.StrokeRoundRect(ring, radius+2, 2, c)
}

// Adopt implements Adopter: hover, press and focus carry across a rebuild.
// Inert is the new widget's to decide.
func (s *Interactive) Adopt(prev any) {
	if p, ok := prev.(interface{ state() *Interactive }); ok {
		q := p.state()
		s.Hovered, s.Pressed, s.Focused, s.FocusVisible = q.Hovered, q.Pressed, q.Focused, q.FocusVisible
	}
}

// FocusRef focuses a widget from code: a form that failed validation
// focuses the first bad field, a search panel its input when it opens.
// Attach it around the widget, then call Focus from a handler, an effect or
// posted work; the zero value is ready to use.
//
//	var name ggui.FocusRef
//	form := widget.Column(name.Attach(ui.TextField(value)), save)
//	...
//	name.Focus()
type FocusRef struct {
	in      *Window // the window that last painted the attached widget, if one has
	pending bool
	focused bool
}

// Focus moves keyboard focus to the first focusable widget inside the
// attached one when it is next painted, which for a call from a handler or
// posted work is this frame. Focus inside an open dialog's trap stays
// there; a widget outside it is not focused. It does nothing to an attached
// widget with nothing focusable, such as a disabled field.
func (f *FocusRef) Focus() {
	f.pending = true
	// The widget may stand in another window than the one the call is from.
	w := f.in
	if w == nil || w.closed {
		h, _ := LookupHost()
		w, _ = h.(*Window)
	}
	if w != nil {
		w.markDirty(dirtyOther)
	}
}

// Focused reports whether focus was inside the attached widget when it
// was last painted.
func (f *FocusRef) Focused() bool { return f.focused }

// Attach wraps child as the widget Focus focuses.
func (f *FocusRef) Attach(child Widget) Widget { return &focusRefWidget{ref: f, child: child} }

type focusRefWidget struct {
	widgetseal.Impl
	ref   *FocusRef
	child Widget
}

// Layout implements Widget.
func (w *focusRefWidget) Layout(c Constraints, env Env) Size { return MeasureWidget(w.child, c, env) }

// Baseline implements Baseliner: the child's.
func (w *focusRefWidget) Baseline() (float64, bool) { return BaselineOf(w.child) }

// ProxyChild implements ProxyWidget so RoleOf transparently sees through FocusRef.Attach.
func (w *focusRefWidget) ProxyChild() Widget {
	if w == nil {
		return nil
	}
	return w.child
}

// Paint implements Widget: while a Focus is pending, the first key region
// the child registers claims it.
func (w *focusRefWidget) Paint(dst *Canvas, r Rect) {
	if dst == nil {
		dst.Paint(w.child, r)
		return
	}
	w.ref.focused, w.ref.in = dst.FocusWithin(r), dst.fs().nativeWindow
	if !w.ref.pending {
		dst.Paint(w.child, r)
		return
	}
	w.ref.pending = false
	f := dst.fs()
	f.consumedFocusRefs = append(f.consumedFocusRefs, w.ref)
	prev := f.focusClaim
	f.focusClaim = w.ref
	defer func() { f.focusClaim = prev }()
	dst.Paint(w.child, r)
}
