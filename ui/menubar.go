package ui

import (
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// MenubarWidget coordinates Menu triggers through one popup and one tab stop.
// Menus belong exclusively to the bar; do not also paint them independently.
type MenubarWidget struct {
	widgetseal.Impl
	props        property.Owner
	inter        ggui.Interactive
	menus        []*MenuWidget
	active       int
	popup        *widget.PopupWidget
	sizes        []ggui.Size
	rects        []ggui.Rect
	theme        *theme.Theme
	room         menuRoom
	motion       controlkit.PointerMotion
	compact      bool
	naturalWidth float64
	env          ggui.Env

	// Moving from one open menu to another is two popups in shadcn: the
	// one left plays its exit where it was while the one moved to plays
	// its entrance. The bar has one popup, so it replays the entrance in
	// swap and paints the menu left as a ghost on its way out.
	swap            *widget.TransitionWidget
	ghost           *widget.TransitionWidget
	arrive          ggui.Motion
	depart          ggui.Motion
	arriving        bool
	shown           int       // the menu the popup was last opened with
	left            int       // the menu on its way out, or -1
	leftAt          ggui.Rect // where it was
	hoverSwitched   int       // menu switched to by PointerMove drift, or -1
	hoverSwitchedAt time.Time // when PointerMove switched to hoverSwitched
}

// Menubar creates an application menu strip. Left/Right wrap top-level menus;
// Up/Down and Enter/Space open actions. Escape closes without invoking an action.
func Menubar(menus ...*MenuWidget) *MenubarWidget {
	b := &MenubarWidget{menus: menus, active: 0, left: -1, hoverSwitched: -1, sizes: make([]ggui.Size, len(menus)), rects: make([]ggui.Rect, len(menus))}
	b.inter.Role = ggui.RoleToolbar
	b.inter.AutoKey()
	b.swap = widget.PopIn(menuSurface(menubarPanel{b: b}))
	b.ghost = widget.PopIn(menuSurface(menubarGhost{b: b}))
	b.popup = widget.Popup(menubarAnchor{b: b}, b.swap).Keys(b).Owner(b)
	for i, m := range menus {
		m.fit, m.checkLeft, m.keys = true, true, b
		m.button.onTap = func(ggui.UI) { b.toggle(i, false) }
		m.button.Expands(func() bool { return b.popup.IsOpen() && b.active == i }).Opens(menubarAction{b, i})
	}
	return b
}

// Name sets the accessible name of the menu strip.
func (b *MenubarWidget) Name(s string) *MenubarWidget { b.inter.SetName(s); return b }

// SetName implements Named.
func (b *MenubarWidget) SetName(s string) { b.inter.SetName(s) }

// HasName implements Named.
func (b *MenubarWidget) HasName() bool { return b.inter.HasName() }

// HitID implements ggui.Identified.
func (b *MenubarWidget) HitID() any { return b.inter.HitID() }

// Compact paints the menu strip at its content width, even in a stretched layout.
func (b *MenubarWidget) Compact() *MenubarWidget {
	defer property.Watch(&b.props, &b.compact)()
	b.compact = true
	return b
}

// Popup returns the shared popup.
func (b *MenubarWidget) Popup() *widget.PopupWidget { return b.popup }
func (b *MenubarWidget) open(i int, first bool) {
	if b.inter.IsInert() || i < 0 || i >= len(b.menus) || b.menus[i].button.inter.IsInert() {
		return
	}
	if b.popup.IsOpen() && b.shown != i && b.shown >= 0 && b.shown < len(b.menus) {
		// The menu left goes out where it is as the other comes in.
		now, d := ggui.FrameTime(), b.env.Motion(b.env.PopupDuration())
		b.left, b.leftAt = b.shown, b.popup.Rect()
		b.menus[b.left].closeSub()
		b.depart, b.arrive, b.arriving = ggui.Motion{}, ggui.Motion{}, true
		b.depart.MoveTo(1, now, 0)
		b.depart.MoveTo(0, now, d)
		b.arrive.MoveTo(0, now, 0)
		b.arrive.MoveTo(1, now, d)
	}
	b.active, b.shown, b.hoverSwitched = i, i, -1
	b.menus[i].reopen(first)
	r := b.rects[i]
	// The panel hangs a little left of its trigger, clear of the bar.
	b.popup.ShowAt(r.Origin.Add(ggui.Pt(-b.inset(), r.Size.H)))
}
func (b *MenubarWidget) hide() {
	b.hoverSwitched = -1
	if b.active >= 0 && b.active < len(b.menus) {
		b.menus[b.active].closeSub()
	}
	if b.shown >= 0 && b.shown < len(b.menus) {
		b.menus[b.shown].closeSub()
	}
	b.popup.Hide()
}
func (b *MenubarWidget) toggle(i int, first bool) {
	if b.popup.IsOpen() && i == b.active {
		b.hide()
	} else {
		b.open(i, first)
	}
}

// Layout implements ggui.Widget.
func (b *MenubarWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer b.props.Layout().EndLayout()
	for _, m := range b.menus {
		m.button.inter.Sync()
	}
	b.theme, b.env = themeOf(env), env
	t := b.theme
	b.popup.Gap(t.Space)
	menuLookOf(t, env).place(b.popup, &b.room)
	if len(b.menus) > 0 && (b.active < 0 || b.active >= len(b.menus) || b.menus[b.active].button.inter.IsInert()) {
		b.hide()
		b.active = controlkit.StepIndex(max(b.active, -1), 1, len(b.menus), b.enabled)
	}
	return b.popup.Layout(c, env)
}

// Adopt retains the active menu and highlighted action across keyed rebuilds.
func (b *MenubarWidget) Adopt(prev any) {
	p, ok := prev.(*MenubarWidget)
	if !ok {
		b.inter.Adopt(prev)
		return
	}
	b.inter.Adopt(&p.inter)
	if p.active < len(b.menus) && p.active >= 0 && !b.menus[p.active].button.inter.IsInert() {
		b.active = p.active
		b.motion = p.motion
		if len(p.rects) == len(b.rects) {
			copy(b.rects, p.rects)
		}
		if b.theme == nil {
			b.theme = p.theme
		}
		if p.popup.IsOpen() {
			b.open(b.active, false)
			b.menus[b.active].adoptState(p.menus[p.active])
		} else {
			b.menus[b.active].motion = p.menus[p.active].motion
		}
	}
}

// Paint implements ggui.Widget.
func (b *MenubarWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	th := themeOrDefault(b.theme)
	if !b.popup.IsOpen() {
		if b.active >= 0 && b.active < len(b.menus) {
			b.menus[b.active].releaseSliders()
			if b.menus[b.active].sub != nil {
				b.menus[b.active].closeSub()
			}
		}
		if b.shown >= 0 && b.shown < len(b.menus) {
			b.menus[b.shown].releaseSliders()
			if b.menus[b.shown].sub != nil {
				b.menus[b.shown].closeSub()
			}
		}
	}
	if b.compact {
		r.Size.W = min(r.Size.W, b.naturalWidth)
	}
	dst.Describe(r, b)
	// Only a border: the bar takes the surface it is on.
	dst.StrokeRoundRect(r, th.Radius, th.BorderWidth, th.Border)
	now, side := ggui.FrameTime(), b.popup.PlacedSide()
	if b.left >= 0 {
		out := b.depart.Value(now)
		if out <= 0 || !b.popup.IsOpen() || b.left >= len(b.menus) {
			b.left = -1
		} else {
			// Under the popup, which is painted after it, and inert.
			dst.Overlay(func(dst *ggui.Canvas) {
				b.ghost.PopFrom(side, 0).InternalFollow(b.depart, true, widgetseal.Token{})
				// The ghost is measured and painted together on this overlay.
				b.ghost.Layout(ggui.Tight(b.leftAt.Size), b.env)
				dst.Inert().Paint(b.ghost, b.leftAt)
			})
		}
	}
	b.swap.PopFrom(side, 0).Progress(1, false)
	if b.arriving {
		b.arriving = b.arrive.Value(now) < 1
		b.swap.InternalFollow(b.arrive, false, widgetseal.Token{})
	}
	dst.Paint(b.popup, r)
}

// HandlePointer lets the bar serve as an input-state identity without consuming events.
func (b *MenubarWidget) HandlePointer(ggui.PointerEvent) bool { return false }

// ConsumesKey implements ggui.KeyConsumer.
func (b *MenubarWidget) ConsumesKey(e ggui.KeyEvent) bool {
	if b.inter.IsInert() || e.Kind != ggui.KeyPress {
		return false
	}
	m := b.activeMenu()
	return navConsumes(e, navBoth) || ggui.Activates(e) || b.popup.IsOpen() && m != nil && m.consumes(e)
}

// inset is the space between the bar's edge and its triggers: the border
// and the padding inside it.
func (b *MenubarWidget) inset() float64 {
	return themeOrDefault(b.theme).BorderWidth + themeOrDefault(b.theme).Space*.375
}

// gap is the space between two triggers.
func (b *MenubarWidget) gap() float64 { return themeOrDefault(b.theme).Space / 4 }

// enabled reports whether menu i can take the keyboard.
func (b *MenubarWidget) enabled(i int) bool { return !b.menus[i].button.inter.IsInert() }

// HandleKey implements ggui.KeyHandler.
func (b *MenubarWidget) HandleKey(e ggui.KeyEvent) {
	b.inter.Keyboard(e, nil)
	if b.inter.IsInert() {
		return
	}
	m, open := b.activeMenu(), b.popup.IsOpen()
	if e.Kind == ggui.KeyText && m != nil && open {
		m.typeahead(e.Text)
		return
	}
	if e.Kind != ggui.KeyPress || len(b.menus) == 0 {
		return
	}
	switch {
	case open && m != nil && m.key(e):
		// The open menu moved or ran an item; Left, Right and Escape
		// belong to a submenu of it before they belong to the bar.
	case e.Key == ggui.KeyEscape:
		b.hide()
	case open:
		b.keyAlongOpen(e)
	default:
		b.keyClosed(e)
	}
}

// activeMenu is the menu the bar's keyboard is on, or nil.
func (b *MenubarWidget) activeMenu() *MenuWidget {
	if b.active < 0 || b.active >= len(b.menus) {
		return nil
	}
	return b.menus[b.active]
}

// keyAlongOpen takes the open menu along the bar with Left and Right. Up,
// Down, Home and End reach the bar only when the menu had nothing to move
// to, and do nothing.
func (b *MenubarWidget) keyAlongOpen(e ggui.KeyEvent) {
	if along := navMoveOf(e.Key, navHorizontal); along == navPrev || along == navNext {
		b.moveActive(e)
		b.open(b.active, true)
	}
}

// keyClosed moves along the bar with Left, Right, Home and End, and opens
// the menu on its first item with Down, Enter or Space. Up does nothing:
// Base UI opens a menu of a horizontal bar on the cross-axis key that
// points into it only.
func (b *MenubarWidget) keyClosed(e ggui.KeyEvent) {
	switch {
	case navMoveOf(e.Key, navHorizontal) != navNone:
		b.moveActive(e)
	case e.Key == ggui.KeyArrowDown || ggui.Activates(e):
		b.open(b.active, true)
	}
}

// moveActive moves the active menu along the bar, to its ends with Home
// and End. Active is never -1, which stays put only when every menu is
// disabled.
func (b *MenubarWidget) moveActive(e ggui.KeyEvent) {
	i, _ := navIndex(e, navHorizontal, b.active, len(b.menus), b.enabled)
	b.active = max(i, 0)
}

type menubarAction struct {
	b *MenubarWidget
	i int
}

func (a menubarAction) Act(e ggui.SemanticsAction) bool {
	switch e.Kind {
	case ggui.ActionExpand:
		a.b.open(a.i, true)
	case ggui.ActionCollapse:
		a.b.hide()
	default:
		return false
	}
	return true
}

type menubarAnchor struct {
	widgetseal.Impl
	b *MenubarWidget
}

func (a menubarAnchor) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	b := a.b
	t := themeOrDefault(b.theme)
	triggerEnv := env.With(buttonDefaultsKey, buttonDefaults{
		variant:      ButtonGhost,
		forceVariant: true,
		pad:          ggui.Insets(t.Space/4, t.Space*.75),
		hasPad:       true,
		radius:       t.Radius * .6,
		hasRadius:    true,
	})
	w, h := 2*b.inset(), 0.0
	for i, m := range b.menus {
		b.sizes[i] = m.button.Layout(c.Loosen(), triggerEnv)
		w += b.sizes[i].W
		h = max(h, b.sizes[i].H)
	}
	w += b.gap() * float64(max(len(b.menus)-1, 0))
	b.naturalWidth = w
	return c.Constrain(ggui.Sz(w, h+2*b.inset()))
}
func (a menubarAnchor) Paint(dst *ggui.Canvas, r ggui.Rect) {
	b := a.b
	inset, radius := b.inset(), themeOrDefault(b.theme).Radius*.6
	cursor := controlCursor(b.theme)
	x := r.Origin.X + inset
	for i, m := range b.menus {
		rr := ggui.Rct(ggui.Pt(x, r.Origin.Y+inset), ggui.Sz(b.sizes[i].W, max(0, r.Size.H-2*inset)))
		b.rects[i] = rr
		lit := (b.popup.IsOpen() && b.active == i) || m.button.inter.Hovered
		if lit {
			dst.FillRoundRect(rr, radius, themeOrDefault(b.theme).Muted)
		}
		dst.Describe(rr, m.button)
		pad := m.button.pad
		inner := ggui.Rct(
			ggui.Pt(rr.Origin.X+pad.Left, rr.Origin.Y+pad.Top),
			ggui.Sz(max(0, rr.Size.W-pad.Left-pad.Right), max(0, rr.Size.H-pad.Top-pad.Bottom)),
		)
		dst.Paint(m.button.content, inner)
		if !m.button.inter.IsInert() {
			dst.HitPointer(rr, menubarTarget{b, i})
			dst.HitCursor(rr, cursor)
		}
		if b.inter.Focused && b.inter.FocusVisible && i == b.active {
			dst.StrokeRoundRect(rr, radius, themeOrDefault(b.theme).BorderWidth, themeOrDefault(b.theme).Ring)
			controlkit.FieldHalo(dst, themeOrDefault(b.theme), rr, radius, themeOrDefault(b.theme).Ring)
		}
		x += rr.Size.W + b.gap()
	}
	if len(b.menus) > 0 {
		dst.HitKey(r, b)
	}
}

type menubarPanel struct {
	widgetseal.Impl
	b *MenubarWidget
}

func (p menubarPanel) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	b := p.b
	if b.active < 0 || b.active >= len(b.menus) {
		return ggui.Size{}
	}
	t := themeOf(env)
	return b.menus[b.active].chrome(t).Layout(c, env)
}
func (p menubarPanel) Paint(dst *ggui.Canvas, r ggui.Rect) {
	b := p.b
	if b.active < 0 || b.active >= len(b.menus) {
		return
	}
	dst.Paint(b.menus[b.active].panel, r)
	cursor := controlCursor(b.theme)
	for i, rr := range b.rects {
		if !b.menus[i].button.inter.IsInert() {
			dst.HitPointer(rr, menubarTarget{b, i})
			dst.HitCursor(rr, cursor)
			// Keep keyboard focus on b when clicking another trigger while open.
			dst.HitKey(rr, b)
		}
	}
}

// menubarGhost is the panel of the menu the bar has just left.
type menubarGhost struct {
	widgetseal.Impl
	b *MenubarWidget
}

func (g menubarGhost) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	b := g.b
	if b.left < 0 || b.left >= len(b.menus) {
		return ggui.Size{}
	}
	t := themeOf(env)
	return b.menus[b.left].chrome(t).Layout(c, env)
}

func (g menubarGhost) Paint(dst *ggui.Canvas, r ggui.Rect) {
	if b := g.b; b.left >= 0 && b.left < len(b.menus) {
		dst.Paint(b.menus[b.left].panel, r)
	}
}

type menubarTarget struct {
	b *MenubarWidget
	i int
}

func (t menubarTarget) HandlePointer(e ggui.PointerEvent) bool {
	if t.b.menus[t.i].button.inter.IsInert() {
		return false
	}
	switch e.Kind {
	case ggui.PointerEnter:
		t.b.menus[t.i].button.inter.Hovered = true
		return true
	case ggui.PointerExit:
		t.b.menus[t.i].button.inter.Hovered = false
		if t.b.hoverSwitched == t.i {
			t.b.hoverSwitched = -1
		}
		return true
	case ggui.PointerMove:
		if active := t.b.activeMenu(); active != nil && active.sliding() {
			return true
		}
		if t.b.motion.Drifted(e.Pos) && t.b.popup.IsOpen() && t.b.active != t.i {
			t.b.open(t.i, false)
			t.b.hoverSwitched, t.b.hoverSwitchedAt = t.i, ggui.FrameTime()
		}
		return true
	case ggui.PointerDown:
		if e.Button == ggui.MouseButtonLeft {
			// A PointerMove synthesized immediately before PointerDown switches
			// to the hovered menu; keep it open instead of immediately closing it.
			justHovered := t.b.hoverSwitched == t.i && ggui.FrameTime().Sub(t.b.hoverSwitchedAt) <= 150*time.Millisecond
			t.b.hoverSwitched = -1
			if !justHovered {
				t.b.toggle(t.i, false)
			}
		}
		return true
	case ggui.PointerUp, ggui.PointerTap:
		return true
	}
	return false
}

func (t menubarTarget) Semantics() (ggui.Role, string) { return t.b.menus[t.i].button.Semantics() }

func (b *MenubarWidget) name() string {
	return pick(b.inter.SemanticName() != "", b.inter.SemanticName(), stringsOf(b.env).MenubarName)
}

// Semantics implements ggui.Semantic, including the built-in fallback name.
func (b *MenubarWidget) Semantics() (ggui.Role, string) { return b.inter.Role, b.name() }

// Describe implements ggui.Describer.
func (b *MenubarWidget) Describe() ggui.SemanticsNode {
	return ggui.SemanticsNode{
		Role:     b.inter.Role,
		Name:     b.name(),
		Disabled: b.inter.IsInert(),
		Actions:  ggui.ActionPress | ggui.ActionFocus,
	}
}
