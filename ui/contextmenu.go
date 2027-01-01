package ui

import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// ContextMenuWidget wraps content with a secondary-click action menu.
// Keep the widget alive or assign a Key when rebuilding it.
type ContextMenuWidget struct {
	widgetseal.Impl
	inter     ggui.Interactive
	content   ggui.Widget
	menu      *MenuWidget
	rect      ggui.Rect
	at        *ggui.Point
	localAt   ggui.Point
	tookPress bool
	opener    ggui.KeyHandler // what had the focus when the menu opened, if not the menu
	wasOpen   bool
	theme     *theme.Theme
	words     *Strings // the Strings of the last layout
	room      menuRoom

	// entries makes a ContextMenuAt or ContextMenuFunc's entries into lazy as the menu opens.
	nativeEntries func(ggui.Point) []ggui.MenuItem
	entries       func(ggui.Point) []MenuEntry
	lazy          *lazyEntries

	// inner are where the context menus inside content were painted last,
	// whose secondary clicks are theirs and not this one's.
	inner []ggui.Rect
}

// ContextMenu opens entries at the right-click position. Shift+F10 and the
// menu key open it from whatever inside content has the focus, which gets it
// back as the menu closes. Around content that Tab does not stop at, the
// wrapper is a stop itself, where Enter and Space open it too. Entries are
// those of Menu, with the same arrow navigation and submenus.
func ContextMenu(content ggui.Widget, entries ...MenuEntry) *ContextMenuWidget {
	m := panelMenu()
	m.body.content = m.column(menuEntriesToWidgets(entries))
	return newContextMenu(content, m)
}

// panelMenu is a menu for a context menu: its items and the keys that move
// through them, shown in the context menu's popup, with no button of its
// own to open it nor popup under one. A list keeps a context menu for each
// of its rows, and those were tens of megabytes. Its panel is as wide as
// its entries rather than a dropdown's fixed width.
func panelMenu() *MenuWidget {
	m := newMenu()
	m.fit = true
	return m
}

// ContextMenuFunc is ContextMenu with entries made by entries as the menu
// opens rather than as it is built: for content rebuilt far more often than
// its menu opens, such as a row in a list that follows live state, whose
// entries would otherwise be made with every rebuild. Returning an empty slice
// suppresses the menu.
func ContextMenuFunc(content ggui.Widget, entries func() []MenuEntry) *ContextMenuWidget {
	return ContextMenuAt(content, func(ggui.Point) []MenuEntry {
		if entries == nil {
			return nil
		}
		return entries()
	})
}

// ContextMenuAt builds its entries on each invocation using the invocation
// position in content's local coordinates (the right-click offset, or
// (0, content.H) when opened from the keyboard or accessibility). Returning an
// empty slice suppresses the menu and leaves secondary pointer presses
// unconsumed.
func ContextMenuAt(content ggui.Widget, entries func(at ggui.Point) []MenuEntry) *ContextMenuWidget {
	m := panelMenu()
	lazy := &lazyEntries{}
	m.body.content = lazy
	c := newContextMenu(content, m)
	if entries == nil {
		entries = func(ggui.Point) []MenuEntry { return nil }
	}
	c.entries, c.lazy = entries, lazy
	return c
}

// NativeContextMenu uses the platform's context menu with the same model as
// App.SetMenu and App.AddTray. Where unavailable (including probes), it uses
// the regular widget menu. Keyboard and accessibility invocation work as usual.
func NativeContextMenu(content ggui.Widget, entries ...ggui.MenuItem) *ContextMenuWidget {
	return NativeContextMenuFunc(content, func() []ggui.MenuItem { return entries })
}

// NativeContextMenuFunc builds its entries each time the menu opens. Returning
// an empty slice suppresses the menu.
func NativeContextMenuFunc(content ggui.Widget, entries func() []ggui.MenuItem) *ContextMenuWidget {
	return NativeContextMenuAt(content, func(ggui.Point) []ggui.MenuItem {
		if entries == nil {
			return nil
		}
		return entries()
	})
}

// NativeContextMenuAt builds native menu entries on each invocation using the
// invocation position in content's local coordinates. Returning an empty slice
// suppresses the menu and leaves secondary pointer presses unconsumed.
func NativeContextMenuAt(content ggui.Widget, entries func(at ggui.Point) []ggui.MenuItem) *ContextMenuWidget {
	if entries == nil {
		entries = func(ggui.Point) []ggui.MenuItem { return nil }
	}
	c := ContextMenuAt(content, func(at ggui.Point) []MenuEntry { return menuEntries(entries(at)) })
	c.nativeEntries = entries
	return c
}

// contextMenuDrop is how far under the point pressed a context menu's top
// is.
const contextMenuDrop = 4

func newContextMenu(content ggui.Widget, m *MenuWidget) *ContextMenuWidget {
	c := &ContextMenuWidget{content: content, menu: m}
	c.inter.Role = ggui.RoleMenu
	c.inter.AutoKey()
	c.menu.keys = c
	// shadcn's side="right" sideOffset=0 align="start" alignOffset=4 about
	// the point pressed: the panel's corner is at the pointer and four
	// pixels under it, and it opens to the left where the right has no
	// room.
	c.menu.popup = widget.Popup(content, menuSurface(c.menu.panel)).Gap(0).Keys(c).Owner(c).
		Side(widget.PopupRight).Align(widget.PopupStart).AlignOffset(contextMenuDrop)
	return c
}

// build makes a lazy context menu's entries when laid out open after a rebuild.
func (c *ContextMenuWidget) build() {
	if c.entries == nil || c.lazy.col != nil {
		return
	}
	entries := menuEntriesToWidgets(c.entries(c.localAt))
	if len(entries) == 0 {
		c.menu.hide()
		return
	}
	c.lazy.col = c.menu.column(entries)
}

// Name sets the accessible name of the context-menu target.
func (c *ContextMenuWidget) Name(name string) *ContextMenuWidget { c.inter.SetName(name); return c }

// SetName implements Named.
func (c *ContextMenuWidget) SetName(name string) { c.inter.SetName(name) }

// HasName implements Named.
func (c *ContextMenuWidget) HasName() bool { return c.inter.HasName() }

// HitID implements ggui.Identified.
func (c *ContextMenuWidget) HitID() any { return c.inter.HitID() }

// Disabled disables menu invocation while leaving the wrapped content usable.
func (c *ContextMenuWidget) Disabled(v bool) *ContextMenuWidget {
	c.inter.SetInert(v)
	if v {
		c.menu.hide()
	}
	return c
}

// Popup returns the menu's popup.
func (c *ContextMenuWidget) Popup() *widget.PopupWidget { return c.menu.popup }

func (c *ContextMenuWidget) open(at, localAt ggui.Point, first bool) bool {
	if c.inter.IsInert() {
		return false
	}
	c.localAt = localAt
	if c.nativeEntries != nil {
		entries := c.nativeEntries(localAt)
		if len(entries) == 0 {
			c.menu.hide()
			return false
		}
		if w := ggui.CurrentWindow(); w != nil && w.ShowContextMenu(at, entries...) {
			return true
		}
		// Rebuild the fallback from this invocation's snapshot.
		c.menu.closeBranch()
		c.menu.items = nil
		c.lazy.col = c.menu.column(menuEntriesToWidgets(menuEntries(entries)))
	} else if c.entries != nil {
		c.lazy.col = nil
		c.menu.closeBranch()
		c.menu.items = nil
		entries := menuEntriesToWidgets(c.entries(localAt))
		if len(entries) == 0 {
			c.menu.hide()
			return false
		}
		c.lazy.col = c.menu.column(entries)
	}
	c.at = &at
	c.menu.reopen(first)
	c.menu.popup.ShowAt(at)
	return true
}

// Describe exposes menu invocation to accessibility clients.
func (c *ContextMenuWidget) Describe() ggui.SemanticsNode {
	return ggui.SemanticsNode{Role: c.inter.Role, Name: c.name(), Disabled: c.inter.IsInert(),
		Expanded: ggui.Expandable(c.Popup().IsOpen()),
		Actions:  ggui.ActionFocus | ggui.ActionPress | ggui.ActionExpand | ggui.ActionCollapse}
}

// Act implements ggui.Actor.
func (c *ContextMenuWidget) Act(a ggui.SemanticsAction) bool {
	if c.inter.IsInert() {
		return false
	}
	switch a.Kind {
	case ggui.ActionPress, ggui.ActionExpand:
		return c.openAtFoot()
	case ggui.ActionCollapse:
		c.menu.hide()
	default:
		return false
	}
	return true
}

// Layout implements ggui.Widget.
func (c *ContextMenuWidget) Layout(cs ggui.Constraints, env ggui.Env) ggui.Size {
	c.inter.Sync()
	if c.inter.IsInert() {
		c.menu.hide()
	}
	if c.Popup().IsOpen() {
		c.build()
	}
	c.theme = themeOf(env)
	c.words = stringsOf(env)
	t := c.theme
	c.menu.chrome(t)
	menuLookOf(t, env).place(c.Popup(), &c.room)
	return c.Popup().Layout(cs, env)
}

// Paint implements ggui.Widget.
func (c *ContextMenuWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	th := themeOrDefault(c.theme)
	open := c.Popup().IsOpen()
	if !open {
		c.menu.closeBranch()
	}
	c.menu.trackOpen(open)
	c.rect = r
	if !c.inter.IsInert() {
		dst.HitKey(r, c)
		dst.HitWithin(r, c)
		if dst.TakesInput() && open && !c.wasOpen && !c.hasFocus(dst) {
			c.opener = dst.Focused()
		}
	}
	dst.Describe(r, c)
	// A context menu inside another tells it where it is, in a frame whose
	// regions take input; one painted in part keeps the last whole frame's.
	if dst.TakesInput() {
		if outer, ok := dst.Enclosing().(*ContextMenuWidget); ok && !c.inter.IsInert() {
			outer.inner = append(outer.inner, dst.Visible(r))
		}
		c.inner = c.inner[:0]
	}
	dst.Enclose(c, func() { dst.Paint(c.Popup(), r) })
	if dst.TakesInput() {
		// The menu took the keys from what is inside, which has them back
		// unless they went elsewhere. It is kept until they have left.
		if !open && c.opener != nil && !(c.hasFocus(dst) && dst.RestoreFocus(c.opener)) {
			c.opener = nil
		}
		c.wasOpen = open
	}
	// Secondary clicks take precedence over child controls, though not over
	// a context menu inside this one, as a row's in a list that has its own;
	// other events pass on.
	if !c.inter.IsInert() {
		dst.HitPointer(r, c)
	}
	// A ring around the whole while its menu is used from inside it would
	// move the eye off what the menu is for.
	if c.opener == nil {
		c.inter.FocusRing(dst, r, th.Radius, th.Ring)
	}
}

// hasFocus reports whether c has the focus, or what c was before it was built
// again in this frame.
func (c *ContextMenuWidget) hasFocus(dst *ggui.Canvas) bool {
	if dst.HasFocus(c) {
		return true
	}
	was, ok := dst.Focused().(*ContextMenuWidget)
	return ok && c.HitID() != nil && property.Same(was.HitID(), c.HitID())
}

// HandlePointer implements ggui.PointerHandler.
func (c *ContextMenuWidget) HandlePointer(ev ggui.PointerEvent) bool {
	if ev.Kind == ggui.PointerCancel {
		c.tookPress = false
		return true
	}
	if c.inter.IsInert() || ev.Button != ggui.MouseButtonRight {
		return false
	}
	for _, r := range c.inner {
		if r.Contains(ev.Pos) {
			return false
		}
	}
	switch ev.Kind {
	case ggui.PointerDown:
		c.tookPress = c.open(ev.Pos, ev.Pos.Sub(c.rect.Origin), false)
		if c.tookPress {
			c.menu.motion.Moved(ev.Pos)
		}
		return c.tookPress
	case ggui.PointerUp, ggui.PointerTap:
		return c.tookPress
	}
	return false
}

// ConsumesKey implements ggui.KeyConsumer.
func (c *ContextMenuWidget) ConsumesKey(ev ggui.KeyEvent) bool {
	if c.inter.IsInert() || ev.Kind != ggui.KeyPress {
		return false
	}
	return ggui.Activates(ev) || opensMenu(ev) ||
		(c.Popup().IsOpen() && (navConsumes(ev, navVertical) || c.menu.consumes(ev)))
}

// TabStopAround implements ggui.TabStopAround: what is inside is the stop, and
// the keys that open a menu do so from there. See HandleKeyWithin.
func (c *ContextMenuWidget) TabStopAround() bool { return true }

// opensMenu reports whether ev is a press that asks for the context menu of
// what has the focus, whatever that is.
func opensMenu(ev ggui.KeyEvent) bool {
	return ev.Key == ggui.KeyF10 && ev.Mods == ggui.Mods{Shift: true} || ev.Key == ggui.KeyContextMenu && ev.Mods == ggui.Mods{}
}

// HandleKeyWithin implements ggui.KeyWithinHandler: Shift+F10 and the menu key
// open the menu from what is inside. They are this menu's even where it is
// open already or has no entries, and not those of one around it, as a
// secondary click is.
func (c *ContextMenuWidget) HandleKeyWithin(ev ggui.KeyEvent) bool {
	if c.inter.IsInert() || ev.Kind != ggui.KeyPress || !opensMenu(ev) {
		return false
	}
	if !c.Popup().IsOpen() {
		c.openAtFoot()
	}
	return true
}

// openAtFoot opens the menu under the content, its first row chosen.
func (c *ContextMenuWidget) openAtFoot() bool {
	local := ggui.Pt(0, c.rect.Size.H)
	return c.open(c.rect.Origin.Add(local), local, true)
}

// HandleKey implements ggui.KeyHandler.
func (c *ContextMenuWidget) HandleKey(ev ggui.KeyEvent) {
	c.inter.Keyboard(ev, nil)
	if ev.Kind == ggui.KeyText && !c.inter.IsInert() && c.Popup().IsOpen() {
		c.menu.typeahead(ev.Text)
		return
	}
	if c.inter.IsInert() || ev.Kind != ggui.KeyPress {
		return
	}
	if !c.Popup().IsOpen() {
		if ggui.Activates(ev) || opensMenu(ev) {
			c.openAtFoot()
		}
		return
	}
	// The menu takes the keys that move through it and its submenus; an
	// Escape it leaves, with no submenu open, closes it.
	if !c.menu.key(ev) && ev.Key == ggui.KeyEscape {
		c.menu.hide()
	}
}

// Adopt retains an open menu and its position across keyed rebuilds.
func (c *ContextMenuWidget) Adopt(prev any) {
	if p, ok := prev.(*ContextMenuWidget); ok {
		c.inter.Adopt(&p.inter)
		if !c.inter.IsInert() {
			c.tookPress = p.tookPress
			c.opener, c.wasOpen = p.opener, p.wasOpen
			if p.Popup().IsOpen() && p.at != nil {
				c.at = p.at
				c.localAt = p.localAt
				c.build()
				if c.entries == nil || c.lazy.col != nil {
					c.Popup().ShowAt(*c.at)
				}
			}
			c.menu.adoptState(p.menu)
		}
		return
	}
	c.inter.Adopt(prev)
}

// BindDisabled follows r for Disabled without rebuilding the control.
func (c *ContextMenuWidget) BindDisabled(r ggui.Readable[bool]) *ContextMenuWidget {
	c.inter.BindInert(r)
	return c
}

func (c *ContextMenuWidget) name() string {
	return pick(c.inter.SemanticName() != "", c.inter.SemanticName(), c.words.orDefault().ContextMenuName)
}

// Semantics implements ggui.Semantic, including the built-in fallback name.
func (c *ContextMenuWidget) Semantics() (ggui.Role, string) { return c.inter.Role, c.name() }
