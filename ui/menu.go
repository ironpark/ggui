package ui

import (
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// MenuWidget is a button that opens a list of actions. Build one with Menu
// or MenuWith, with MenuItem, MenuCheck, MenuRadio, MenuRadioGroup, MenuSlider,
// Submenu, MenuLabel and MenuSeparator as the entries.
type MenuWidget struct {
	widgetseal.Impl
	props    property.Owner
	button   *ButtonWidget
	popup    *widget.PopupWidget
	panel    *widget.BoxWidget
	body     *menuBody
	items    []*menuItemWidget
	current  int // the item the keyboard is on while open, or -1
	width    float64
	widthSet bool
	theme    *theme.Theme
	room     menuRoom

	// fit sizes the panel to its entries, as a context menu, a menubar's
	// menu and a submenu are; a dropdown takes the theme's MenuWidth
	// instead.
	fit bool
	// checkLeft draws check marks in a gutter before the label, as a
	// menubar's menus do, instead of at the right edge.
	checkLeft bool

	// keys is the handler that has the keyboard while the menu is open: the
	// menu itself, or the context menu or menubar showing its panel.
	keys      ggui.KeyHandler
	popupKeys ggui.KeyHandler // distinct handler for the open popup so RequestFocus hits FocusTrap scope
	parent    *menuItemWidget // the row this submenu opens from, nil for a top menu
	sub       *menuItemWidget // the row whose submenu is showing, if any

	hover   int       // the row the pointer came to and has not been acted on, or -1
	hoverAt time.Time // when it came there
	took    time.Time // the frame a submenu last used Escape, Left or Right

	pointed    bool                     // the pointer, not the keyboard, put the highlight where it is
	refocus    bool                     // restore keyboard focus to keys after clicking inside a submenu overlay
	wasOpen    bool                     // whether the owning popup was open on the last paint
	needRewind bool                     // rewind scroll on the next open, including direct Popup().Show()
	search     typeahead                // the search by typing under way
	motion     controlkit.PointerMotion // shared by the tree, preserved across reopen and adoption
}

// Menu creates a secondary button labelled label that opens entries below
// it. Space or Enter opens the menu, the arrow keys move through the
// items, Enter runs one and Escape closes it. Right or Enter opens a
// submenu, and Left or Escape closes just that submenu. Typing moves to the
// next row whose label starts with what was typed.
func Menu(label string, entries ...MenuEntry) *MenuWidget {
	m := newMenu()
	m.button = Button(label, func(ggui.UI) { m.toggle() }).Outline()
	m.button.inter.Role = ggui.RoleMenu
	m.init(menuEntriesToWidgets(entries))
	return m
}

// MenuWith is Menu with any content as the button's face.
func MenuWith(content ggui.Widget, entries ...MenuEntry) *MenuWidget {
	m := newMenu()
	m.button = ButtonWith(content, func(ggui.UI) { m.toggle() }).Outline()
	m.button.inter.Role = ggui.RoleMenu
	m.init(menuEntriesToWidgets(entries))
	return m
}

// newMenu is a menu with no entries, button or popup yet.
func newMenu() *MenuWidget {
	m := &MenuWidget{current: -1, hover: -1}
	m.body = &menuBody{m: m, offset: ggui.State(0.0), revealed: -1}
	m.panel = widget.Box(m.body)
	return m
}

// Name names a MenuWith for Probe.Find and the inspector.
func (m *MenuWidget) Name(s string) *MenuWidget { m.button.SetName(s); return m }

// Disabled disables this menu's trigger and closes it.
func (m *MenuWidget) Disabled(v bool) *MenuWidget {
	m.button.Disabled(v)
	if v {
		m.hide()
	}
	return m
}

// hide closes any open submenus and hides m's popup.
func (m *MenuWidget) hide() {
	m.refocus = false
	m.closeBranch()
	if m.popup != nil {
		m.popup.Hide()
	}
}

// Semantics implements ggui.Semantic through the button.
func (m *MenuWidget) Semantics() (ggui.Role, string) { return m.button.Semantics() }

// HitID implements ggui.Identified so semantic focus tracks the menu trigger
// while MenuWidget handles its keyboard region above the button.
func (m *MenuWidget) HitID() any {
	if m.button == nil {
		return nil
	}
	return m.button.HitID()
}

// menuTrigger paints m's trigger button with MenuWidget as its single Tab stop
// and keyboard handler, avoiding the duplicate Tab stop where ButtonWidget's
// own HitKey would sit ahead of MenuWidget and bypass keyActivate/jumpFirst.
type menuTrigger struct {
	widgetseal.Impl
	m *MenuWidget
}

func (t menuTrigger) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	return t.m.button.Layout(c, env)
}

func (t menuTrigger) Paint(dst *ggui.Canvas, r ggui.Rect) {
	m, b := t.m, t.m.button
	th := themeOrDefault(b.theme)
	if b.variantSrc != nil && th.ID() != 0 {
		v := reactive.Get(b.variantSrc)
		if v == nil {
			v = ButtonPrimary
		}
		if v != b.effVariant || v != b.variant {
			b.variant = v
			b.effVariant = v
			b.style = v.controlStyle(th)
		}
	}
	effVar := b.effVariant
	if effVar == nil {
		effVar = b.variant
	}
	_ = b.selectedProp.Get()
	b.inter.Sync()
	k := buttonPaint{inert: b.inter.IsInert(), toggle: b.toggleValue != nil}
	b.easeHover(dst, r, &k)
	if k.inert {
		k.fill, k.label = th.Disabled(k.fill), th.Disabled(k.label)
	}
	if b.label != nil {
		b.label.Color(k.label)
	}
	b.content.tint(k.label)
	b.easeInvalid(dst, &k)
	if !k.inert {
		dst.HitPointer(r, b)
		dst.HitCursor(r, pick(effVar == ButtonLink, ggui.CursorShapePointer, controlCursor(th)))
		dst.HitKey(r, m)
	}
	dst.Describe(r, b)
	if b.chorded && !k.inert && b.onTap != nil {
		dst.Shortcut(b.chord, b.invokeTap)
	}
	k.shape.rect = r
	b.paintSurface(dst, &k)
	b.paintUnderline(dst, &k)
	b.paintFocusRing(dst, &k)
}

// menuPopupKeys wraps MenuWidget as the open popup's KeyHandler so that
// Canvas.RequestFocus targets the popup region inside FocusTrap rather than
// stopping at the trigger's outer region in focus.go:applyFocusRequest.
type menuPopupKeys struct{ m *MenuWidget }

func (k *menuPopupKeys) HandleKey(ev ggui.KeyEvent)        { k.m.handleKey(ev, true) }
func (k *menuPopupKeys) ConsumesKey(ev ggui.KeyEvent) bool { return k.m.ConsumesKey(ev) }
func (k *menuPopupKeys) Semantics() (ggui.Role, string)    { return k.m.Semantics() }
func (k *menuPopupKeys) HitID() any                        { return k.m.HitID() }
func (k *menuPopupKeys) Adopt(prev any) {
	if p, ok := prev.(*menuPopupKeys); ok {
		k.m.Adopt(p.m)
	} else {
		k.m.Adopt(prev)
	}
}

func (m *MenuWidget) init(entries []ggui.Widget) {
	m.body.content = m.column(entries)
	m.keys = m
	m.popupKeys = &menuPopupKeys{m: m}
	m.popup = widget.Popup(menuTrigger{m: m}, menuSurface(m.panel)).Keys(m.popupKeys).Owner(m.button)
	m.button.Expands(m.popup.IsOpen).Opens(m)
}

// adopt makes the item rows among entries m's own.
func (m *MenuWidget) adopt(entries []ggui.Widget) {
	for _, e := range entries {
		switch e := e.(type) {
		case *menuItemWidget:
			e.menu = m
			index := len(m.items)
			e.onHover = func() { m.pointAt(index) }
			m.items = append(m.items, e)
		case *menuLabelWidget:
			e.menu = m
		}
	}
}

// column makes m's items of entries and lays them out as its panel does.
func (m *MenuWidget) column(entries []ggui.Widget) menuRowsProvider {
	m.adopt(entries)
	return newMenuColumn(entries)
}

// Width sets the popup panel width, constrained to the available space.
// Without one the panel takes the theme's MenuWidth.
func (m *MenuWidget) Width(w float64) *MenuWidget {
	defer property.Watch(&m.props, &m.width)()
	defer property.Watch(&m.props, &m.widthSet)()
	m.width, m.widthSet = max(w, 0), true
	return m
}

// Trigger returns the button for variant, size, icon and name customization.
func (m *MenuWidget) Trigger() *ButtonWidget { return m.button }

// Popup returns the popup the entries open in.
func (m *MenuWidget) Popup() *widget.PopupWidget { return m.popup }

func (m *MenuWidget) toggle() {
	if m.button != nil && m.button.inter.IsInert() {
		return
	}
	if m.popup.IsOpen() {
		m.hide()
		return
	}
	m.closeBranch()
	m.current, m.hover = -1, -1
	m.search.clear()
	m.body.rewind()
	m.popup.Show()
}

// Act implements ggui.Actor. The node is the button's, so the button hands
// the action on to the menu that owns it.
func (m *MenuWidget) Act(a ggui.SemanticsAction) bool {
	if m.button.inter.IsInert() {
		return false
	}
	switch a.Kind {
	case ggui.ActionExpand:
		// An assistive technology's open is not a pointer's: like Base
		// UI's virtual click, and like the keyboard, it starts the menu
		// on its first row.
		m.closeBranch()
		m.current, m.hover = -1, -1
		m.search.clear()
		m.body.rewind()
		m.popup.Show()
		m.jumpFirst()
	case ggui.ActionCollapse:
		m.hide()
	default:
		return false
	}
	return true
}

// Layout implements Widget.
func (m *MenuWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer m.props.Layout().EndLayout()
	m.button.inter.Sync()
	if m.button.inter.IsInert() {
		m.hide()
	}
	m.theme = themeOf(env)
	m.chrome(m.theme)
	menuLookOf(m.theme, env).place(m.popup, &m.room)
	return m.popup.Layout(c, env)
}

var menuMotionSlot = ggui.NewSlot[*controlkit.PointerMotion]("menu motion")

// Paint implements Widget.
func (m *MenuWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	open := m.popup.IsOpen()
	if !open {
		m.closeBranch()
	}
	m.trackOpen(open)
	// Keep pointer motion across rebuilds even while the trigger is inert
	// and skips HitKey/Adopt, so a stationary pointer cannot steal the
	// first-row highlight when the re-enabled menu reopens from the keyboard.
	anchor := ggui.Anchor{Rect: r, ID: m.HitID()}
	if m.motion == (controlkit.PointerMotion{}) {
		if prev, ok := dst.Retained(anchor, menuMotionSlot); ok && prev != nil {
			m.motion = *prev
		}
	}
	dst.Retain(anchor, menuMotionSlot, &m.motion)
	dst.Paint(m.popup, r)
}

func (m *MenuWidget) updateActiveRows() {
	shown := m.showing()
	for i, it := range m.items {
		it.active = i == m.current || it == shown
	}
}

// trackOpen rewinds a menu's scroll position when its popup reopens after
// closing, including through the exported Popup().Hide()/Show() handle,
// without snapping the scroll position during a close exit animation.
func (m *MenuWidget) trackOpen(open bool) {
	if open && m.needRewind {
		m.body.rewind()
	} else if !open && m.wasOpen {
		m.needRewind = true
	}
	m.wasOpen = open
}

// reopen refreshes the items and, when first is set, highlights the first
// one: a menu opened from the keyboard starts there, and one the pointer
// opened shows no highlight until the pointer or a key gives it one.
// Owners that show the panel through their own popup call it in place of
// toggle.
func (m *MenuWidget) reopen(first bool) {
	m.closeBranch()
	m.hover, m.current = -1, -1
	m.search.clear()
	m.body.rewind()
	for _, it := range m.items {
		it.inter.Sync()
		if it.slider != nil {
			it.slider.inter.Sync()
		}
	}
	if first {
		m.jumpFirst()
	}
}

// Adopt implements ggui.Adopter: an open menu carries across a rebuild.
func (m *MenuWidget) Adopt(prev any) {
	if p, ok := prev.(*MenuWidget); ok {
		m.adoptState(p)
		m.button.Adopt(p.button)
		if p.popup.IsOpen() {
			m.popup.Show()
		}
	}
}

// SetName names the trigger for Field.
func (m *MenuWidget) SetName(s string) { m.Name(s) }

// HasName reports whether the trigger has an explicit name.
func (m *MenuWidget) HasName() bool { return m.button.HasName() }

// BindDisabled follows r and closes the popup while disabled.
func (m *MenuWidget) BindDisabled(r ggui.Readable[bool]) *MenuWidget {
	m.button.BindDisabled(r)
	return m
}

// BindName follows the accessible name on the same targets as Name.
func (m *MenuWidget) BindName(r ggui.Readable[string]) *MenuWidget { m.button.BindName(r); return m }
