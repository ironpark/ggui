package ui

import (
	"slices"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/internal/controlkit"
)

// menuSubDelay is how long the pointer rests on a row before its submenu
// opens, or before the submenu of another row closes.
const menuSubDelay = 100 * time.Millisecond

// ConsumesKey implements ggui.KeyConsumer: Up and Down open and move,
// Home and End move while open, and Left, Right and Escape belong to an
// open submenu.
func (m *MenuWidget) ConsumesKey(ev ggui.KeyEvent) bool {
	return ggui.Activates(ev) || ev.Kind == ggui.KeyPress && (ev.Key == ggui.KeyArrowUp || ev.Key == ggui.KeyArrowDown) ||
		m.popup.IsOpen() && (navConsumes(ev, navVertical) || m.consumes(ev))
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
