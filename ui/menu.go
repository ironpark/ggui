package ui

import (
	"math"
	"slices"
	"sort"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// menuSubDelay is how long the pointer rests on a row before its submenu
// opens, or before the submenu of another row closes.
const menuSubDelay = 100 * time.Millisecond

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
	motion     controlkit.PointerMotion // last pointer position seen by this menu tree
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
	m.releaseSliders()
	m.closeSub()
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

// ConsumesKey implements ggui.KeyConsumer: Up and Down open and move,
// Home and End move while open, and Left, Right and Escape belong to an
// open submenu.
func (m *MenuWidget) ConsumesKey(ev ggui.KeyEvent) bool {
	return ggui.Activates(ev) || ev.Kind == ggui.KeyPress && (ev.Key == ggui.KeyArrowUp || ev.Key == ggui.KeyArrowDown) ||
		m.popup.IsOpen() && (navConsumes(ev, navVertical) || m.consumes(ev))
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
func (m *MenuWidget) column(entries []ggui.Widget) ggui.Widget {
	m.adopt(entries)
	return newMenuColumn(entries)
}

type menuColumnCacheKey struct {
	minW, maxW       float64
	fill             bool
	inert            bool
	theme            *theme.Theme
	envText          ggui.TextStyle
	scale, textScale float64
	fontGen          uint64
	dir              ggui.TextDirection
	lang             string
}

func (k menuColumnCacheKey) same(o menuColumnCacheKey) bool {
	return k.minW == o.minW && k.maxW == o.maxW && k.fill == o.fill && k.inert == o.inert &&
		k.theme == o.theme && k.envText.Equal(o.envText) && k.scale == o.scale &&
		k.textScale == o.textScale && k.fontGen == o.fontGen && k.dir == o.dir && k.lang == o.lang
}

// menuColumn stacks a menu's entries at one width: the widest entry's,
// within what its constraints allow. A Column would stretch them to all
// the room there is, and a panel as wide as its entries has none to give.
type menuColumn struct {
	widgetseal.Impl
	entries   []ggui.Widget
	groups    rowGroups
	sizes     []ggui.Size
	tops      []float64
	fill      bool // take all the width there is, as a Select's list does
	cacheable bool // true when entries are static (e.g. Select rows) and safe to cache across passes
	laidValid bool
	laidKey   menuColumnCacheKey
	laidSize  ggui.Size
}

func newMenuColumn(entries []ggui.Widget) *menuColumn {
	return &menuColumn{entries: entries, groups: make(rowGroups, len(entries)), sizes: make([]ggui.Size, len(entries)), tops: make([]float64, len(entries))}
}

// menuEntryWidthIndependent reports whether e's internal layout and height are
// unchanged when widened from its loose natural width to the column width w.
func menuEntryWidthIndependent(e ggui.Widget) bool {
	switch e := e.(type) {
	case *menuItemWidget:
		return e.sub == nil && e.slider == nil
	case *menuDivider, *menuLabelWidget:
		return true
	default:
		return false
	}
}

func (col *menuColumn) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	if col.cacheable {
		envText := env.Text()
		envText.Color = nil
		key := menuColumnCacheKey{
			minW:      c.MinW,
			maxW:      c.MaxW,
			fill:      col.fill,
			inert:     env.Inert(),
			theme:     themeOf(env),
			envText:   envText,
			scale:     ggui.CurrentScale(),
			textScale: env.TextScale(),
			fontGen:   ggui.InternalFontGeneration(widgetseal.Token{}),
			dir:       env.Direction(),
			lang:      env.Language(),
		}
		if col.laidValid && key.same(col.laidKey) {
			return c.Constrain(col.laidSize)
		}
		col.laidKey = key
		col.laidValid = false
	}
	w := c.MaxW
	measured := false
	if c.MinW < c.MaxW && !(col.fill && c.MaxW < ggui.Unbounded) {
		measured = true
		w = 0
		for i, e := range col.entries {
			sz := ggui.MeasureWidget(e, ggui.Constraints{MaxW: c.MaxW, MaxH: ggui.Unbounded}, env)
			col.sizes[i] = sz
			w = max(w, sz.W)
		}
		w = clamp(w, c.MinW, c.MaxW)
	}
	h := 0.0
	for i, e := range col.entries {
		col.tops[i] = h
		if !measured || !menuEntryWidthIndependent(e) {
			col.sizes[i] = ggui.MeasureWidget(e, ggui.Constraints{MinW: w, MaxW: w, MaxH: ggui.Unbounded}, env)
		} else {
			col.sizes[i].W = w
		}
		h += col.sizes[i].H
	}
	if col.cacheable {
		col.laidSize = ggui.Sz(w, h)
		col.laidValid = true
	}
	return c.Constrain(ggui.Sz(w, h))
}

func (col *menuColumn) Paint(dst *ggui.Canvas, r ggui.Rect) {
	n := len(col.entries)
	if n == 0 {
		return
	}
	visible := dst.Visible(r)
	first, visBot := 0, math.Inf(1)
	if visible.Empty() {
		// Headless probes keep emitting semantics past the window edge.
		if dst != nil && dst.Image != nil {
			first = n
		}
	} else {
		visTop := visible.Origin.Y - r.Origin.Y
		visBot = visTop + visible.Size.H
		if visTop > 0 {
			first = sort.Search(n, func(i int) bool {
				return col.tops[i]+col.sizes[i].H > visTop
			})
		}
	}
	rows := col.groups.begin(dst)
	for i := first; i < n; i++ {
		top := col.tops[i]
		if top >= visBot {
			break
		}
		at := ggui.Rct(ggui.Pt(r.Origin.X, r.Origin.Y+top), ggui.Sz(r.Size.W, col.sizes[i].H))
		rows.paint(dst, i, col.entries[i], at)
	}
	rows.finish(dst)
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
	m.releaseSliders()
	m.closeSub()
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
		m.closeSub()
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

// Paint implements Widget.
func (m *MenuWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	open := m.popup.IsOpen()
	if !open {
		m.releaseSliders()
		if m.sub != nil {
			m.closeSub()
		}
	}
	m.trackOpen(open)
	dst.Paint(m.popup, r)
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

// HandleKey implements KeyHandler for the trigger button region.
func (m *MenuWidget) HandleKey(ev ggui.KeyEvent) {
	m.handleKey(ev, false)
}

func (m *MenuWidget) handleKey(ev ggui.KeyEvent, inPopup bool) {
	// Only blur from the popup handler closes the menu: when FocusTrap transfers
	// focus from the trigger to menuPopupKeys, the trigger receives KeyBlur.
	// Also keep open while a submenu overlay is showing (clicking a submenu item
	// blurs root because Canvas.Overlay paints outside FocusTrap's scope).
	if ev.Kind == ggui.KeyBlur && inPopup && m.showing() == nil {
		m.hide()
	}
	if ev.Kind == ggui.KeyText && m.popup.IsOpen() {
		m.typeahead(ev.Text)
		return
	}
	if ev.Kind != ggui.KeyPress {
		m.button.HandleKey(ev)
		return
	}
	open := m.popup.IsOpen()
	if len(m.items) == 0 {
		if open {
			if ev.Key == ggui.KeyEscape {
				m.hide()
			}
			return
		}
		m.button.HandleKey(ev)
		return
	}
	switch ev.Key {
	case ggui.KeyEscape:
		if !open || !m.key(ev) {
			m.hide()
		}
	case ggui.KeyArrowUp, ggui.KeyArrowDown:
		if !open {
			m.toggle()
		}
		m.key(ev)
	case ggui.KeyHome, ggui.KeyEnd, ggui.KeyArrowLeft, ggui.KeyArrowRight:
		if !open || !m.key(ev) {
			m.button.HandleKey(ev)
		}
	case ggui.KeyEnter, ggui.KeyNumpadEnter, ggui.KeySpace:
		m.keyActivate(ev)
	default:
		m.button.HandleKey(ev)
	}
}

// keyActivate runs the highlighted row of an open menu, or opens a closed
// one on its first row.
func (m *MenuWidget) keyActivate(ev ggui.KeyEvent) {
	if m.popup.IsOpen() {
		// With no row highlighted there is nothing to run, and the
		// menu stays as it is.
		m.key(ev)
		return
	}
	m.button.HandleKey(ev)
	if m.popup.IsOpen() {
		// Opened from the keyboard, the menu starts on its first row.
		m.jumpFirst()
	}
}

// chrome dresses the panel. A menubar and a context menu paint the panel
// through their own popup, so the width lives here rather than in Layout.
func (m *MenuWidget) chrome(t *theme.Theme) *widget.BoxWidget {
	t = themeOrDefault(t)
	m.theme = t
	t = t.InternalMenu(widgetseal.Borrow())
	panelBox(m.panel, t)
	if s, ok := t.Get(MenuStyleKey); ok && s.Border != nil {
		m.panel.Outline(t.BorderWidth, s.Border)
	}
	switch {
	case m.widthSet:
		m.panel.Width(m.width)
	case !m.fit:
		m.panel.Width(t.MenuWidth)
	}
	return m.panel
}

// enabled reports whether item i can take the highlight.
func (m *MenuWidget) enabled(i int) bool { return !m.items[i].inter.IsInert() }

// navigate moves the highlight for Up, Down, Home or End, wrapping and
// skipping disabled items, and reports whether ev was one of them.
func (m *MenuWidget) navigate(ev ggui.KeyEvent) bool {
	i, ok := navIndex(ev, navVertical, m.current, len(m.items), m.enabled)
	if ok {
		m.current, m.hover, m.pointed = i, -1, false
		m.body.needReveal = true
	}
	return ok
}

// jumpFirst puts the highlight on the first enabled item from the top.
func (m *MenuWidget) jumpFirst() {
	m.current, m.pointed = controlkit.StepIndex(-1, 1, len(m.items), m.enabled), false
	m.body.needReveal = true
}

// reopen refreshes the items and, when first is set, highlights the first
// one: a menu opened from the keyboard starts there, and one the pointer
// opened shows no highlight until the pointer or a key gives it one.
// Owners that show the panel through their own popup call it in place of
// toggle.
func (m *MenuWidget) reopen(first bool) {
	m.releaseSliders()
	m.closeSub()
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

// activate runs the highlighted item, or opens its submenu, and reports
// whether there was one.
func (m *MenuWidget) activate() bool {
	if m.current < 0 || m.current >= len(m.items) {
		return false
	}
	m.items[m.current].run()
	return true
}

// root is the top menu m is a submenu of, or m itself.
func (m *MenuWidget) root() *MenuWidget {
	for m.parent != nil && m.parent.menu != nil {
		m = m.parent.menu
	}
	return m
}

// showing is the row of m whose submenu is open, or nil.
func (m *MenuWidget) showing() *menuItemWidget {
	if m.sub != nil && m.sub.subPopup.IsOpen() {
		return m.sub
	}
	return nil
}

// leaf is the innermost open submenu under m, or m itself: the menu the
// keyboard is in.
func (m *MenuWidget) leaf() *MenuWidget {
	for {
		it := m.showing()
		if it == nil {
			return m
		}
		m = it.sub
	}
}

// closeSub closes the submenu m is showing, and the ones inside it.
func (m *MenuWidget) closeSub() {
	if it := m.sub; it != nil {
		it.sub.releaseSliders()
		it.sub.closeSub()
		it.subPopup.Hide()
	}
	m.sub = nil
}

// consumes reports whether ev is a key an open submenu of m keeps from its
// owner: Escape and Left close it. Right opens the submenu of the
// highlighted row.
func (m *MenuWidget) consumes(ev ggui.KeyEvent) bool {
	if ev.Kind != ggui.KeyPress {
		return false
	}
	leaf := m.leaf()
	if leaf.slides() && (ev.Key == ggui.KeyArrowLeft || ev.Key == ggui.KeyArrowRight) {
		return true
	}
	switch ev.Key {
	case ggui.KeyEscape, ggui.KeyArrowLeft:
		// The focus scope asks after the key was handled, by when the
		// submenu it closed is gone: the frame it was used in still counts.
		return leaf != m || m.took.Equal(ggui.FrameTime()) && !m.took.IsZero()
	case ggui.KeyArrowRight:
		return leaf.opens() || m.took.Equal(ggui.FrameTime()) && !m.took.IsZero()
	}
	return false
}

// opens reports whether the highlighted row of m opens a submenu.
func (m *MenuWidget) opens() bool {
	return m.current >= 0 && m.current < len(m.items) && m.items[m.current].sub != nil && !m.items[m.current].inter.IsInert()
}

// typing reports whether a search by typing is under way in m.
func (m *MenuWidget) typing() bool {
	return m.search.active(ggui.FrameTime(), menuTypeaheadReset)
}

// typeahead gives typed text to the innermost open menu under m, which
// moves its highlight to the next enabled row whose label starts with what
// has been typed since the last pause, searching on from the row the
// highlight was on when the typing began. The same letter again moves on
// to the next row that starts with it.
func (m *MenuWidget) typeahead(text string) {
	leaf := m.leaf()
	i := leaf.search.search(text, ggui.FrameTime(), menuTypeaheadReset, max(leaf.current, -1),
		typeaheadRows{n: len(leaf.items), label: func(i int) string { return leaf.items[i].label }, available: leaf.enabled})
	if i < 0 {
		return
	}
	leaf.current, leaf.hover, leaf.pointed = i, -1, false
	leaf.body.needReveal = true
}

// key gives a key press to the innermost open menu under m and reports
// whether it was used: the arrows, Home and End move, Enter and Space run
// the highlighted item or open its submenu, Right opens a submenu, and
// Left and Escape close one. With no submenu open, Left and Escape are
// left to the owner. On a row with a slider Left and Right move its value.
func (m *MenuWidget) key(ev ggui.KeyEvent) bool {
	if ev.Kind != ggui.KeyPress {
		return false
	}
	leaf := m.leaf()
	switch {
	case leaf.slides() && (ev.Key == ggui.KeyArrowLeft || ev.Key == ggui.KeyArrowRight):
		leaf.pointed, leaf.hover = false, -1
		leaf.body.needReveal = true
		leaf.items[leaf.current].slider.HandleKey(ev)
		m.took = ggui.FrameTime()
		return true
	case ev.Key == ggui.KeyEscape, ev.Key == ggui.KeyArrowLeft:
		if leaf == m {
			return false
		}
		leaf.parent.menu.closeSub()
		leaf.parent.menu.pointed = false
		m.took = ggui.FrameTime()
		return true
	case ev.Key == ggui.KeyArrowRight:
		if !leaf.opens() {
			return false
		}
		leaf.items[leaf.current].openSub(true)
		m.took = ggui.FrameTime()
		return true
	case ev.Key == ggui.KeySpace && leaf.typing():
		// A space in the middle of a search is part of it.
		return true
	case ggui.Activates(ev):
		return leaf.activate()
	}
	return leaf.navigate(ev)
}

// pointAt moves the highlight to the row the pointer came to, and notes
// when, for the submenu that opens or closes once it has rested there.
func (m *MenuWidget) pointAt(i int) {
	if m.root().sliding() {
		return
	}
	m.current, m.pointed = i, true
	if p := m.parent; p != nil && p.menu != nil {
		// The pointer is inside this submenu: the row it opened from keeps
		// the highlight of the menu around it.
		p.menu.hover = -1
		for j, row := range p.menu.items {
			if row == p {
				p.menu.current = j
			}
		}
	}
	it, shown := m.items[i], m.showing()
	if it.sub != nil && shown == it || it.sub == nil && shown == nil {
		m.hover = -1
		return
	}
	if m.hover != i {
		m.hover, m.hoverAt = i, ggui.FrameTime()
	}
}

// pointLeft forgets a row the pointer left before resting on it, so a
// pointer crossing other rows on its way into a submenu does not close it,
// and takes the highlight off the row if the pointer gave it: a row is lit
// under the pointer, not where the pointer last was. The row of an open
// submenu stays lit through that submenu.
func (m *MenuWidget) pointLeft(it *menuItemWidget) {
	if m.hover >= 0 && m.hover < len(m.items) && m.items[m.hover] == it {
		m.hover = -1
	}
	if m.current >= 0 && m.current < len(m.items) && m.items[m.current] == it && m.pointed && m.showing() != it {
		m.current, m.pointed = -1, false
	}
}

// cancelSettle forgets pending switches along the open branch, even for
// a short slider drag that starts and ends between two settle passes.
func (m *MenuWidget) cancelSettle() {
	m.hover = -1
	if it := m.showing(); it != nil {
		it.sub.cancelSettle()
	}
}

// settle acts on a pointer that has rested on a row: the row's submenu
// opens and any other closes.
func (m *MenuWidget) settle() {
	if m.root().sliding() {
		m.hover = -1
		return
	}
	if m.hover < 0 || m.hover >= len(m.items) {
		return
	}
	due := m.hoverAt.Add(menuSubDelay)
	if ggui.FrameTime().Before(due) {
		ggui.WakeAt(due)
		return
	}
	it := m.items[m.hover]
	m.hover = -1
	switch {
	case it.sub != nil && !it.inter.IsInert():
		if m.showing() != it {
			it.openSub(false)
		}
	case m.showing() != nil:
		m.closeSub()
	}
}

// adoptState carries keyboard highlight, pointer motion, and any open submenu
// chain from p onto a rebuilt menu m.
func (m *MenuWidget) adoptState(p *MenuWidget) {
	if m == p {
		return
	}
	cur := -1
	if p.current >= 0 && p.current < len(p.items) {
		if key := p.items[p.current].explicitKey; key != nil {
			for i, it := range m.items {
				if property.Same(it.explicitKey, key) {
					cur = i
					break
				}
			}
		} else if p.current < len(m.items) {
			cur = p.current
		}
	}
	m.current = cur
	m.pointed = p.pointed
	m.search = p.search
	m.motion = p.motion
	m.body.revealed = p.body.revealed
	m.body.needReveal = p.body.needReveal
	m.body.lastH = p.body.lastH
	m.wasOpen = p.wasOpen
	m.needRewind = p.needRewind
	if at := reactive.Peek(p.body.offset); at != reactive.Peek(m.body.offset) {
		reactive.Set(m.body.offset, at)
	}
	if p.sub == nil || !p.sub.subPopup.IsOpen() {
		return
	}
	idx := slices.Index(p.items, p.sub)
	var target *menuItemWidget
	if idx >= 0 && idx < len(m.items) && m.items[idx].sub != nil && m.items[idx].label == p.sub.label {
		target = m.items[idx]
	} else {
		for _, it := range m.items {
			if it.sub != nil && it.label == p.sub.label {
				target = it
				break
			}
		}
	}
	if target != nil && !target.inter.IsInert() {
		m.sub = target
		target.subPopup.Show()
		target.sub.adoptState(p.sub.sub)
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

// menuBody is a menu panel's content: the column of entries, at least as
// wide as a fitted panel's minimum. A column taller than the room the popup
// has scrolls in it.
type menuBody struct {
	widgetseal.Impl
	m       *MenuWidget
	content ggui.Widget

	scroll     *widget.ScrollWidget // around scrolled
	scrolled   ggui.Widget
	ctrl       widget.ScrollController
	offset     *ggui.StateValue[float64]
	env        ggui.Env
	pad        ggui.EdgeInsets // the panel's padding, which a scrolled column moves through
	natural    float64         // the height of the whole column
	lastH      float64         // viewport height of the last scrolling paint
	revealed   int             // the row the keyboard last scrolled to, or -1
	needReveal bool            // explicit keyboard movement asked to reveal m.current
}

// menuScrollContent keeps a scrolled menu column at the scroll viewport's
// full width instead of letting widget.Scroll's loose child measurement shrink
// row highlights, hit targets, dividers, and trailing marks to the longest
// entry's natural width.
type menuScrollContent struct {
	widgetseal.Impl
	child ggui.Widget
	pad   *ggui.EdgeInsets // the panel's, around child
}

func (w menuScrollContent) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	if c.MaxW < ggui.Unbounded {
		c.MinW = c.MaxW
	}
	h, v := w.pad.Horizontal(), w.pad.Vertical()
	c.MinW, c.MaxW = max(0, c.MinW-h), max(0, c.MaxW-h)
	c.MinH, c.MaxH = max(0, c.MinH-v), max(0, c.MaxH-v)
	size := ggui.MeasureWidget(w.child, c, env)
	return ggui.Sz(size.W+h, size.H+v)
}

func (w menuScrollContent) Paint(dst *ggui.Canvas, r ggui.Rect) {
	dst.Paint(w.child, ggui.Rct(ggui.Pt(r.Origin.X+w.pad.Left, r.Origin.Y+w.pad.Top), ggui.Sz(r.Size.W-w.pad.Horizontal(), r.Size.H-w.pad.Vertical())))
}

// column returns the menuColumn backing b.content, unwrapping lazyEntries
// used by ContextMenuFunc, ContextMenuAt, and NativeContextMenu fallbacks.
func (b *menuBody) column() *menuColumn {
	switch c := b.content.(type) {
	case *menuColumn:
		return c
	case *lazyEntries:
		col, _ := c.col.(*menuColumn)
		return col
	default:
		return nil
	}
}

// rewind goes back to the first entry, for a menu that opens again.
func (b *menuBody) rewind() {
	b.m.needRewind = false
	b.revealed = -1
	b.needReveal = false
	b.lastH = 0
	b.scroll = nil
	b.scrolled = nil
	b.ctrl = widget.ScrollController{}
	if reactive.Peek(b.offset) != 0 {
		reactive.Set(b.offset, 0)
	}
}

func (b *menuBody) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	m := b.m
	if m.fit && !m.widthSet {
		// A context menu or a menubar's menu is at least 144 wide, and a
		// submenu 96.
		t := themeOf(env)
		least := t.Space * pick(m.parent != nil, 12.0, 18.0)
		c.MinW = max(c.MinW, min(least-t.PanelPad.Horizontal(), c.MaxW))
	} else if c.MaxW < ggui.Unbounded {
		c.MinW = c.MaxW
	}
	if b.content == nil {
		return c.Constrain(ggui.Size{})
	}
	room := c
	room.MaxH = ggui.Unbounded
	size := ggui.MeasureWidget(b.content, room, env)
	b.env, b.natural, b.pad = env, size.H, themeOf(env).PanelPad
	return c.Constrain(size)
}

func (b *menuBody) Paint(dst *ggui.Canvas, r ggui.Rect) {
	m := b.m
	if m.refocus && m.parent == nil {
		m.refocus = false
		if m.popupKeys != nil {
			dst.RequestFocus(m.popupKeys)
		} else if m.keys != nil {
			dst.RequestFocus(m.keys)
		}
	}
	if dst.TakesInput() {
		m.settle()
	}
	shown := m.showing()
	for i, it := range m.items {
		it.active = i == m.current || it == shown
	}
	switch {
	case b.content == nil:
	case b.natural <= r.Size.H+selectScrollTolerance, r.Size.H < themeOf(b.env).Space:
		// It fits, or has no room to show anything by scrolling: a button
		// that fills its window leaves its menu none.
		b.lastH = 0
		dst.Paint(b.content, r)
	default:
		if b.scroll == nil || b.scrolled != b.content {
			b.ctrl = widget.ScrollController{}
			b.scroll = widget.Scroll(menuScrollContent{child: b.content, pad: &b.pad}).BindOffset(b.offset).Controller(&b.ctrl)
			b.scrolled = b.content
		}
		if dst.TakesInput() {
			b.reveal(r.Size.H)
		}
		// The panel's padding scrolls too, so that rows go to its edges and
		// the bar is beside them rather than over them.
		outer := ggui.Rct(ggui.Pt(r.Origin.X-b.pad.Left, r.Origin.Y-b.pad.Top), ggui.Sz(r.Size.W+b.pad.Horizontal(), r.Size.H+b.pad.Vertical()))
		dst.InternalMeasureChild(widgetseal.Token{}, b.scroll, ggui.Tight(outer.Size), menuLookOf(themeOf(b.env), b.env).bar(b.env))
		if dst.TakesInput() && b.closeCulledSub(r.Size.H) {
			shown = m.showing()
			for i, it := range m.items {
				it.active = i == m.current || it == shown
			}
		}
		dst.Paint(b.scroll, outer)
	}
}

// closeCulledSub closes an open submenu whose anchor row scrolled out of the
// visible viewport, preventing keyboard input from staying routed to a hidden
// submenu panel.
func (b *menuBody) closeCulledSub(height float64) bool {
	m := b.m
	shown := m.showing()
	if shown == nil {
		return false
	}
	col := b.column()
	if col == nil {
		return false
	}
	off := reactive.Peek(b.offset)
	if math.IsNaN(off) {
		off = 0
	}
	for i, e := range col.entries {
		if e != ggui.Widget(shown) {
			continue
		}
		top, bottom := col.tops[i], col.tops[i]+col.sizes[i].H
		if bottom <= off-b.pad.Top || top >= off+height+b.pad.Bottom {
			m.closeSub()
			return true
		}
		return false
	}
	return false
}

// reveal scrolls to the row the keyboard moved to. The pointer has its row
// under it already.
func (b *menuBody) reveal(height float64) {
	m := b.m
	limit := max(0, b.natural-height)
	cur := reactive.Peek(b.offset)
	if math.IsNaN(cur) {
		cur = 0
	}
	offset := clamp(cur, 0, limit)
	resized := b.lastH > 0 && height != b.lastH
	b.lastH = height
	if m.pointed || m.current < 0 || m.current >= len(m.items) {
		b.revealed, b.needReveal = -1, false
	} else if col := b.column(); col != nil && (m.current != b.revealed || b.needReveal || resized) {
		b.revealed, b.needReveal = m.current, false
		row := m.items[m.current]
		for i, e := range col.entries {
			if e != ggui.Widget(row) {
				continue
			}
			top, bottom := col.tops[i], col.tops[i]+col.sizes[i].H
			switch {
			case top < offset:
				offset = top
			case bottom > offset+height:
				offset = bottom - height
			}
			// What stands before the first row or after the last comes with it,
			// provided the row itself stays inside the viewport.
			if m.current == 0 && bottom <= height {
				offset = 0
			} else if m.current == len(m.items)-1 && top >= limit {
				offset = limit
			}
			break
		}
		// Cancel any in-flight wheel easing animation so ScrollWidget.Layout's
		// phys.step does not overwrite the keyboard jump on this frame.
		b.ctrl.JumpTo(offset)
	}
	if cur := reactive.Peek(b.offset); math.IsNaN(cur) || offset != cur {
		reactive.Set(b.offset, offset)
	}
}

// menuGap is the space between the parts of a row: an icon and its label.
func menuGap(t *theme.Theme) float64 { return t.Space * .75 }

// menuMarkRoom is the right padding of a row that can carry a check mark.
func menuMarkRoom(t *theme.Theme) float64 { return t.IconSize + 2*t.Space }

// menuDivider is MenuSeparator's internal line widget. The panel's padding is
// around the rows, so the line paints across it to reach the panel's edges.
type menuDivider struct {
	widgetseal.Impl
	plain bool // in a list that is no menu, which takes no MenuStyle
	theme *theme.Theme
	look  menuLook
}

func (d *menuDivider) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	d.theme = themeOf(env)
	d.look = entryLook(d.theme, env, d.plain)
	return c.Constrain(ggui.Sz(c.MinW, d.look.sepTop+d.look.sepBelow+d.theme.BorderWidth))
}

func (d *menuDivider) Paint(dst *ggui.Canvas, r ggui.Rect) {
	t := themeOrDefault(d.theme)
	dst.Leaf(r, ggui.SemanticsNode{Role: ggui.RoleSeparator})
	look := d.look
	line := ggui.Rct(ggui.Pt(r.Origin.X, r.Origin.Y+look.sepTop), ggui.Sz(r.Size.W, t.BorderWidth))
	if !look.InsetSeparator {
		line.Origin.X -= t.PanelPad.Left
		line.Size.W += t.PanelPad.Horizontal()
	}
	dst.FillRect(line, look.SeparatorColor)
}

// entryLook is the look of what stands between the rows of a menu, or plain,
// between those of a list that is no menu.
func entryLook(t *theme.Theme, env ggui.Env, plain bool) menuLook {
	if plain {
		return MenuStyle{}.look(t, env)
	}
	return menuLookOf(t, env)
}

// menuLabelWidget is an internal heading widget over a group of menu entries.
type menuLabelWidget struct {
	widgetseal.Impl
	props property.Owner
	text  *widget.TextWidget
	menu  *MenuWidget // the menu the heading is in, which sets its size
	inset bool
	plain bool // in a list that is no menu, which takes no MenuStyle
	pad   ggui.EdgeInsets
	size  ggui.Size
}

func newMenuLabel(label string) *menuLabelWidget {
	return &menuLabelWidget{text: Caption(label).Weight(ggui.WeightMedium).NoWrap()}
}

// Inset starts the heading where an inset row's label starts.
func (l *menuLabelWidget) Inset() *menuLabelWidget {
	defer property.Watch(&l.props, &l.inset)()
	l.inset = true
	return l
}

// Layout implements Widget.
func (l *menuLabelWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer l.props.Layout().EndLayout()
	t := themeOf(env)
	look := entryLook(t, env, l.plain)
	l.pad = look.pad
	if l.inset {
		l.pad.Left = look.inset()
	}
	if l.menu != nil && l.menu.checkLeft {
		// shadcn's MenubarLabel passes text-sm over the dropdown label's
		// text-xs and keeps its text-muted-foreground.
		l.text.Style(ggui.TextStyle{Size: t.Text.Size, LineHeight: t.Text.LineHeight})
	}
	l.size = l.text.Color(t.MutedFg).Layout(l.pad.Shrink(c).Loosen(), env)
	return c.Constrain(l.pad.Inflate(l.size))
}

// Paint implements Widget.
func (l *menuLabelWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	dst.Clip(r).Paint(l.text, ggui.Rct(ggui.Pt(r.Origin.X+l.pad.Left, r.Origin.Y+(r.Size.H-l.size.H)/2), l.size))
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
