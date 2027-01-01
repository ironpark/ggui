package ui

import (
	"image/color"
	"slices"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// menuItemStyle is how a row is drawn: as a menu's, as those of a list that
// looks like a menu, or as a command list's.
type menuItemStyle uint8

const (
	menuStyle    menuItemStyle = iota
	listStyle                  // a menu's without the theme's MenuStyle: a combobox's
	commandStyle               // taller, with a muted highlight
)

func (s menuItemStyle) chrome() listChromeKind {
	if s == menuStyle {
		return chromeMenu
	}
	return chromeList
}

// menuItemWidget is one internal rendering row in a Menu: an action, a
// checkable action or the trigger of a submenu. Constructed from MenuEntry
// values inside menuPanel, or internally by CommandWidget.
type menuItemWidget struct {
	widgetseal.Impl
	props         property.Owner
	inter         ggui.Interactive
	text          *widget.TextWidget
	label         string
	onTap         ggui.Action
	menu          *MenuWidget
	active        bool
	pressCanceled bool // a close interrupted this row's press before PointerUp
	shortcut      *widget.TextWidget
	shortcutSize  ggui.Size
	onHover       func()
	motion        controlkit.PointerMotion
	hoverMotion   *controlkit.PointerMotion
	hoverDrift    *bool

	desc     *widget.TextWidget // the line under the label, if any
	descText string
	descSize ggui.Size

	icon        ggui.Widget
	iconSize    ggui.Size
	ownSize     bool // icon has no size but the one the row gives it
	inset       bool
	destructive bool
	checkable   bool
	radio       bool // checkable as one of several choices
	checked     ggui.Readable[bool]
	markHidden  bool // checkable, but with no mark drawn or room kept for one: a command entry beside its shortcut
	stay        bool // a click leaves the menu open, as a checkbox or radio row does

	commandIndex int // original entry index, independent of filtering
	commandRow   int // current position in filtered command results

	style  menuItemStyle
	radius float64 // the highlight's corner radius, or 0 for the style's own

	slider      *SliderWidget // the slider under the label, if any
	sliderSize  ggui.Size
	explicitKey any // key set via Key(), used to follow reordered rows across rebuilds

	sub      *MenuWidget         // the submenu this row opens, if any
	subPopup *widget.PopupWidget // the popup it opens in
	subRoom  menuRoom

	pad      ggui.EdgeInsets
	textSize ggui.Size
	textX    float64 // where the label starts, from the row's left edge
	look     menuLook
	theme    *theme.Theme
	env      ggui.Env
	popup    *widget.PopupWidget
}

// newMenuItem creates an internal row widget that runs onTap and closes the menu.
func newMenuItem(label string, onTap ggui.Action) *menuItemWidget {
	it := &menuItemWidget{text: widget.Text(label).NoWrap(), label: label, onTap: onTap}
	it.inter.Role = ggui.RoleMenuItem
	it.inter.SetName(label)
	it.inter.AutoKey()
	return it
}

// newMenuSub creates an internal row widget that opens entries as a submenu beside it.
func newMenuSub(label string, entries ...ggui.Widget) *menuItemWidget {
	it := newMenuItem(label, nil)
	it.sub = newMenu()
	it.sub.fit, it.sub.parent = true, it
	it.sub.body.content = it.sub.column(entries)
	it.subPopup = widget.Popup(menuItemFace{it: it}, menuSurface(it.sub.panel)).Gap(0).Modal(false).FocusOnOpen(false).Owner(it).
		Side(widget.PopupInlineEnd).Align(widget.PopupStart)
	return it
}

// menuIconSize is the side of an icon that has no size of its own.
const menuIconSize = 16.0

// shortcutTracking is the letter spacing of a shortcut hint in a menu,
// command, context-menu or menubar row: shadcn's tracking-widest.
const shortcutTracking = 0.1

// Shortcut displays a right-aligned key hint; it does not register a
// shortcut. A chord such as "cmd+shift+z" shows as the platform writes it,
// "⇧⌘Z" on macOS and "Ctrl+Shift+Z" elsewhere; other text, such as "⌘N",
// shows as it is.
func (it *menuItemWidget) Shortcut(s string) *menuItemWidget {
	defer property.Watch(&it.props, &it.shortcut)()
	s = shortcutLabel(s)
	if it.shortcut == nil {
		it.shortcut = Caption(s).NoWrap().Tracking(shortcutTracking)
	} else {
		it.shortcut.Content(s)
	}
	return it
}

// Icon puts w, usually an Icon, before the label. It is drawn in the
// row's text color.
func (it *menuItemWidget) Icon(w ggui.Widget) *menuItemWidget {
	if !property.Same(it.icon, w) {
		it.icon = w
		it.props.Changed()
	}
	return it
}

// Description puts a smaller, muted line under the label.
func (it *menuItemWidget) Description(s string) *menuItemWidget {
	defer property.Watch(&it.props, &it.desc)()
	it.desc, it.descText = nil, s
	if s != "" {
		it.desc = widget.Text(s).NoWrap() // layoutRow styles it
	}
	return it
}

// Inset starts the label where it would start after an icon, so a row
// without one lines up with the rows that have one.
func (it *menuItemWidget) Inset() *menuItemWidget {
	defer property.Watch(&it.props, &it.inset)()
	it.inset = true
	return it
}

// Destructive draws the row in the theme's Destructive color, for an
// action that deletes or cannot be undone.
func (it *menuItemWidget) Destructive() *menuItemWidget {
	defer property.Watch(&it.props, &it.destructive)()
	it.destructive = true
	return it
}

// Disabled greys the item out and ignores it while v is true.
func (it *menuItemWidget) Disabled(v bool) *menuItemWidget { it.inter.SetInert(v); return it }

// BindDisabled follows r for Disabled without a rebuild.
func (it *menuItemWidget) BindDisabled(r ggui.Readable[bool]) *menuItemWidget {
	it.inter.BindInert(r)
	return it
}

// Name sets the accessible name.
func (it *menuItemWidget) Name(name string) *menuItemWidget { it.inter.SetName(name); return it }

// BindName follows a non-nil accessible-name reader.
func (it *menuItemWidget) BindName(r ggui.Readable[string]) *menuItemWidget {
	it.inter.BindName(r)
	return it
}

// Key assigns an input identity.
func (it *menuItemWidget) Key(k any) *menuItemWidget {
	it.explicitKey = k
	it.inter.SetKey(k)
	return it
}

// HitID implements ggui.Identified.
func (it *menuItemWidget) HitID() any { return it.inter.HitID() }

// Adopt implements ggui.Adopter.
func (it *menuItemWidget) Adopt(prev any) {
	if p, ok := prev.(*menuItemWidget); ok {
		it.inter.Adopt(&p.inter)
		it.pressCanceled = p.pressCanceled
		it.motion = p.motion
		if it.slider != nil && p.slider != nil {
			it.slider.Adopt(p.slider)
		}
		return
	}
	it.inter.Adopt(prev)
}

// Semantics implements ggui.Semantic.
func (it *menuItemWidget) Semantics() (ggui.Role, string) { return it.inter.Semantics() }

// Checked makes the row checkable and shows a check mark at its right
// edge while v is true. A checkable row keeps room for the mark either
// way, so the label does not move as it comes and goes.
func (it *menuItemWidget) Checked(v bool) *menuItemWidget { return it.BindChecked(ggui.Const(v)) }

// BindChecked is Checked following r.
func (it *menuItemWidget) BindChecked(r ggui.Readable[bool]) *menuItemWidget {
	property.Require(r, "BindChecked")
	defer property.Watch(&it.props, &it.checkable)()
	it.checked, it.checkable = r, true
	return it
}

// isChecked reports whether the row shows its check mark.
func (it *menuItemWidget) isChecked() bool {
	return it.checked != nil && reactive.Peek(it.checked)
}

// Describe implements ggui.Describer: whether a checkable row is checked
// and whether a submenu is showing.
func (it *menuItemWidget) Describe() ggui.SemanticsNode {
	if it.slider != nil {
		n := it.slider.Describe()
		n.Name, n.Disabled = it.inter.SemanticName(), it.inter.IsInert()
		return n
	}
	n := ggui.SemanticsNode{Role: it.inter.Role, Name: it.inter.SemanticName(), Description: it.descText, Disabled: it.inter.IsInert(), Actions: ggui.ActionPress | ggui.ActionFocus}
	if it.checkable {
		n.Checked = ggui.Tri(it.isChecked())
		// A combobox's option is selected, as a Select's is, when checked.
		n.Selected = it.inter.Role == ggui.RoleOption && it.isChecked()
	}
	if it.sub != nil {
		open := it.subPopup.IsOpen()
		n.Expanded = ggui.Expandable(open)
		n.Actions |= pick(open, ggui.ActionCollapse, ggui.ActionExpand)
	}
	return n
}

// Act implements ggui.Actor: pressing the row, and opening or closing its
// submenu.
func (it *menuItemWidget) Act(a ggui.SemanticsAction) bool {
	if it.inter.IsInert() {
		return false
	}
	if a.Kind == ggui.ActionFocus {
		if it.menu == nil {
			return false
		}
		idx := slices.Index(it.menu.items, it)
		if idx < 0 {
			return false
		}
		it.menu.current, it.menu.hover, it.menu.pointed = idx, -1, false
		it.menu.body.needReveal = true
		it.menu.root().refocus = true
		ggui.Invalidate(it.env)
		return true
	}
	if it.slider != nil {
		return it.slider.Act(a)
	}
	switch {
	case a.Kind == ggui.ActionPress:
		it.run()
	case a.Kind == ggui.ActionExpand && it.sub != nil:
		it.openSub(true)
	case a.Kind == ggui.ActionCollapse && it.sub != nil && it.menu != nil:
		it.menu.closeSub()
	default:
		return false
	}
	return true
}

// dismiss closes the popup the row is in, and every menu it is a submenu
// of.
func (it *menuItemWidget) dismiss() {
	for it != nil {
		if it.menu != nil {
			it.menu.closeBranch()
		}
		if it.popup != nil {
			it.popup.Hide()
		}
		if it.menu == nil {
			return
		}
		it = it.menu.parent
	}
}

func (it *menuItemWidget) run() {
	if it.inter.IsInert() {
		return
	}
	if it.sub != nil {
		if it.menu == nil || it.menu.showing() != it {
			it.openSub(true)
		}
		return
	}
	if it.onTap != nil {
		ggui.InvokeAction(it.env, it.onTap)
	}
	if !it.stay {
		it.dismiss()
	}
}

// openSub shows the row's submenu, closing any other its menu was showing.
// first highlights the submenu's first item, as opening from the keyboard
// does.
func (it *menuItemWidget) openSub(first bool) {
	if it.sub == nil || it.inter.IsInert() {
		return
	}
	if it.menu != nil {
		if it.menu.sub != it {
			it.menu.closeSub()
		}
		it.menu.sub = it
		it.menu.hover = -1
	}
	it.sub.closeBranch()
	it.sub.current, it.sub.hover = -1, -1
	it.sub.search.clear()
	it.sub.body.rewind()
	for _, row := range it.sub.items {
		row.inter.Sync()
	}
	if first {
		it.sub.jumpFirst()
	}
	it.subPopup.Show()
}

// placeSub closes an open submenu whose menu has closed. The popup itself
// keeps it beside the row: at the end of it in the reading direction, or
// at the start where the window has no room, entering from that side.
func (it *menuItemWidget) placeSub() {
	if !it.subPopup.IsOpen() {
		return
	}
	// A submenu goes with the menu it is in.
	if it.popup != nil && !it.popup.IsOpen() || it.inter.IsInert() {
		it.sub.closeBranch()
		it.subPopup.Hide()
		return
	}
	// After a keyed rebuild, subPopup.Adopt can preserve open state before
	// it.menu.sub is re-linked; keep it attached so Escape/Left still close it.
	if it.menu != nil && it.menu.sub == nil {
		it.menu.sub = it
	}
}

// menuItemFace is a submenu row as its popup's anchor: the row itself.
type menuItemFace struct {
	widgetseal.Impl
	it *menuItemWidget
}

func (f menuItemFace) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	return f.it.layoutRow(c, env)
}
func (f menuItemFace) Paint(dst *ggui.Canvas, r ggui.Rect) { f.it.paintRow(dst, r) }

// Layout implements Widget.
func (it *menuItemWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer it.props.Layout().EndLayout()
	it.inter.Sync()
	it.theme = themeOf(env)
	it.env = env
	it.popup, _ = widget.PopupOf(env)
	if it.sub == nil {
		return it.layoutRow(c, env)
	}
	// A submenu lifts further than the menu it opens from: shadcn's
	// shadow-lg, the theme's OverlayShadow over its OverlayContact.
	layers := [2]ggui.ShadowStyle{it.theme.OverlayShadow, it.theme.OverlayContact}
	it.sub.chrome(it.theme).Shadow(layers[:]...)
	// The submenu's first row lines up with this one: it rises by the
	// panel's padding less its border, shadcn's alignOffset of -3.
	look := menuLookOf(it.theme, env)
	it.subPopup.AlignOffset(-(it.theme.PanelPad.Top - it.theme.BorderWidth)).Gap(look.SubmenuGap)
	look.place(it.subPopup, &it.subRoom)
	if it.menu != nil {
		root := it.menu.root()
		it.sub.checkLeft = root.checkLeft
		it.subPopup.Keys(root.keys)
	}
	return it.subPopup.Layout(c, env)
}

// ink is the color the row's label, icon and marks are drawn in.
func (it *menuItemWidget) ink(lit bool) color.Color {
	t := themeOrDefault(it.theme)
	var c color.Color
	switch {
	case it.style == commandStyle:
		c = pick(it.destructive, t.Destructive, t.Fg)
	case it.destructive:
		c = it.look.Destructive
	default:
		c = pick(lit, it.look.lit, it.look.fg)
	}
	if it.inter.IsInert() {
		c = t.Disabled(c)
	}
	return c
}

// iconInk is the color the row's icon and chevron are drawn in: the label's,
// unless the MenuStyle has one for a row at rest.
func (it *menuItemWidget) iconInk(lit bool) color.Color {
	if it.look.Icon != nil && !lit && !it.destructive {
		if it.inter.IsInert() {
			return themeOrDefault(it.theme).Disabled(it.look.Icon)
		}
		return it.look.Icon
	}
	return it.ink(lit)
}

// layoutRow measures the row: an icon, the label over its description, and
// a shortcut, a check mark or a submenu's chevron at the right edge.
func (it *menuItemWidget) layoutRow(c ggui.Constraints, env ggui.Env) ggui.Size {
	t := themeOrDefault(it.theme)
	it.look = entryLook(t, env, it.style.chrome())
	if it.style == commandStyle {
		it.look.pad, it.look.gap = ggui.Insets(t.Space*.75, t.Space), t.Space
	}
	it.pad = it.look.pad
	look := it.look
	markLeft := it.menu != nil && it.menu.checkLeft
	switch {
	case it.inset, it.checkable && markLeft:
		it.pad.Left = look.inset()
		if it.style == commandStyle {
			it.pad.Left = t.ItemPad.Left + t.IconSize + menuGap(t)
		}
	}
	if it.checkable && !markLeft && !it.markHidden {
		it.pad.Right = look.markRoom
		if look.Marks == MenuMarksControl {
			it.pad.Right = look.pad.Right + look.icon + look.gap
		}
	}
	ink := it.ink(false)
	it.text.Color(ink) // Paint swaps in AccentFg under the highlight
	inner := it.pad.Shrink(c).Loosen()
	lead, trail := 0.0, 0.0
	it.iconSize = ggui.Size{}
	if it.icon != nil {
		if icon, ok := it.icon.(*icons.Widget); ok && it.ownSize {
			icon.Size(pick(look.IconSize.IsSet(), look.icon, menuIconSize))
		}
		it.iconSize = ggui.MeasureWidget(it.icon, ggui.Loose(ggui.Sz(look.icon, look.icon)), env.WithText(ggui.TextStyle{Color: it.iconInk(false)}))
		lead = it.iconSize.W + look.gap
	}
	it.shortcutSize = ggui.Size{}
	if it.shortcut != nil {
		it.shortcut.Color(pick(it.inter.IsInert(), t.Disabled(t.MutedFg), t.MutedFg))
		it.shortcutSize = it.shortcut.Layout(inner, env)
		trail = it.shortcutSize.W + t.Space*3
	}
	if it.sub != nil {
		trail += look.icon + pick(it.style == commandStyle, menuGap(t), look.gap)
	}
	it.textX = it.pad.Left + lead
	inner.MaxW = max(0, inner.MaxW-lead-trail)
	// The styles come down with env, not set on the texts, which would keep
	// what a theme no longer says once another takes its place.
	it.textSize = it.text.Layout(inner, env.WithText(look.Text))
	it.descSize = ggui.Size{}
	if it.desc != nil {
		it.desc.Color(it.descInk())
		it.descSize = it.desc.Layout(inner, env.WithText(t.Caption.Merge(look.Description)))
	}
	if it.slider != nil {
		it.sliderSize = it.layoutSlider(max(it.textSize.W, c.MinW-it.pad.Horizontal()), inner, env)
		sz := ggui.Sz(max(it.textSize.W, it.sliderSize.W), it.textSize.H+menuSliderGap(t)+it.sliderSize.H)
		return c.Constrain(it.pad.Inflate(sz))
	}
	h := max(it.textSize.H+it.descSize.H, it.shortcutSize.H, it.iconSize.H)
	if (it.sub != nil || it.checkable && !it.markHidden) && look.IconSize.IsSet() {
		h = max(h, look.icon)
	}
	return c.Constrain(it.pad.Inflate(ggui.Sz(lead+max(it.textSize.W, it.descSize.W)+trail, h)))
}

// descInk is the color of the line under the label.
func (it *menuItemWidget) descInk() color.Color {
	t := themeOrDefault(it.theme)
	c := it.look.Description.Color
	if c == nil {
		c = t.MutedFg
	}
	if it.inter.IsInert() {
		c = t.Disabled(c)
	}
	return c
}

// Paint implements Widget.
func (it *menuItemWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	if it.sub == nil {
		it.paintRow(dst, r)
		return
	}
	it.placeSub()
	dst.Paint(it.subPopup, r)
}

// paintRow paints the row and registers its input.
func (it *menuItemWidget) paintRow(dst *ggui.Canvas, r ggui.Rect) {
	t := themeOrDefault(it.theme)
	if it.checked != nil {
		_ = reactive.Get(it.checked)
	}
	// A disabled item takes no input but is still part of the menu.
	dst.Describe(r, it)
	lit := it.paintHighlight(dst, r)
	ink, iconInk, look := it.ink(lit), it.iconInk(lit), it.look
	it.text.Color(ink)
	right := r.Origin.X + r.Size.W - it.pad.Right
	if it.icon != nil {
		if icon, ok := it.icon.(*icons.Widget); ok {
			icon.Color(iconInk)
		}
		dst.Paint(it.icon, ggui.Rct(ggui.Pt(r.Origin.X+it.pad.Left, r.Origin.Y+(r.Size.H-it.iconSize.H)/2), it.iconSize))
	}
	switch {
	case !it.checkable || it.markHidden:
	case look.Marks == MenuMarksControl:
		x := r.Origin.X + r.Size.W - look.pad.Right - look.icon/2
		if it.menu != nil && it.menu.checkLeft {
			x = r.Origin.X + look.pad.Left + look.icon/2
		}
		it.paintControl(dst, ggui.Pt(x, r.Origin.Y+r.Size.H/2))
	case it.isChecked():
		x := r.Origin.X + r.Size.W - look.markEdge - look.icon/2
		if it.menu != nil && it.menu.checkLeft {
			x = r.Origin.X + look.pad.Left + look.icon/2
		}
		controlkit.PaintIconAt(dst, it.env, controlkit.IconMark{Role: icons.Check, Center: ggui.Pt(x, r.Origin.Y+r.Size.H/2), Size: look.icon, Color: ink})
	}
	if it.sub != nil {
		controlkit.PaintIconAt(dst, it.env, controlkit.IconMark{Role: icons.ChevronRight, Center: ggui.Pt(right-look.icon/2, r.Origin.Y+r.Size.H/2), Size: look.icon, Color: iconInk})
		right -= look.icon + look.gap
	}
	if it.shortcut != nil {
		if !it.inter.IsInert() {
			it.shortcut.Color(pick(lit, pick(it.style == commandStyle, t.Fg, t.AccentFg), t.MutedFg))
		}
		dst.Paint(it.shortcut, ggui.Rct(ggui.Pt(right-it.shortcutSize.W, r.Origin.Y+(r.Size.H-it.shortcutSize.H)/2), it.shortcutSize))
		right -= it.shortcutSize.W
	}
	text := dst
	if it.textX+max(it.textSize.W, it.descSize.W) > right-r.Origin.X {
		text = dst.Clip(r)
	}
	if it.slider != nil {
		at := ggui.Pt(r.Origin.X+it.textX, r.Origin.Y+it.pad.Top)
		text.Paint(it.text, ggui.Rct(at, it.textSize))
		at.Y += it.textSize.H + menuSliderGap(t)
		it.slider.paintFace(dst, ggui.Rct(at, ggui.Sz(max(0, right-at.X), it.sliderSize.H)), it.active && (it.menu == nil || !it.menu.pointed))
		return
	}
	top := r.Origin.Y + (r.Size.H-it.textSize.H-it.descSize.H)/2
	text.Paint(it.text, ggui.Rct(ggui.Pt(r.Origin.X+it.textX, top), it.textSize))
	if it.desc != nil {
		text.Paint(it.desc, ggui.Rct(ggui.Pt(r.Origin.X+it.textX, top+it.textSize.H), it.descSize))
	}
}

// paintControl paints the box or the circle of a checkable row, centered on
// at, under MenuMarksControl.
func (it *menuItemWidget) paintControl(dst *ggui.Canvas, at ggui.Point) {
	t, side := themeOrDefault(it.theme), it.look.icon
	box := ggui.Rct(at.Sub(ggui.Pt(side/2, side/2)), ggui.Sz(side, side))
	radius := pick(it.radio, side/2, min(side/5, t.RadiusSm))
	inert := it.inter.IsInert()
	tone := func(c color.Color) color.Color { return pick(inert, t.Disabled(c), c) }
	if !it.isChecked() {
		dst.StrokeRoundRect(box, radius, t.BorderWidth, tone(fade(t.MutedFg, .75)))
		return
	}
	dst.FillRoundRect(box, radius, tone(t.Primary))
	if it.radio {
		dst.FillCircle(at, side/5, tone(t.PrimaryFg))
		return
	}
	controlkit.PaintIconAt(dst, it.env, controlkit.IconMark{Role: icons.Check, Center: at, Size: side * .8, Color: tone(t.PrimaryFg)})
}

// paintHighlight registers the row's pointer input and paints the
// highlight under it while it is active or hovered, and reports whether
// it is lit.
func (it *menuItemWidget) paintHighlight(dst *ggui.Canvas, r ggui.Rect) bool {
	if it.inter.IsInert() {
		return false
	}
	if it.slider != nil {
		dst.HitPointer(r, menuSliderHit{it})
		dst.HitCursor(r, ggui.CursorShapeDefault)
	} else {
		dst.HitPointer(r, it)
		dst.HitCursor(r, controlCursor(it.theme))
	}
	if lit := it.active || (it.onHover == nil && it.inter.Hovered); !lit {
		return false
	}
	t := themeOrDefault(it.theme)
	var fill color.Color = t.Accent
	radius := pick(it.style == commandStyle, t.RadiusSm, it.look.radius)
	switch {
	case it.look.Highlight != nil:
		fill = it.look.Highlight
	case it.destructive:
		fill = fade(t.Destructive, pick(controlkit.IsDark(t.Bg), .2, .1))
	case it.style == commandStyle:
		fill, radius = t.Muted, t.Radius*.6
	}
	dst.FillRoundRect(r, pick(it.radius > 0, it.radius, radius), fill)
	return true
}

// HandlePointer implements PointerHandler.
func (it *menuItemWidget) HandlePointer(ev ggui.PointerEvent) bool {
	switch ev.Kind {
	case ggui.PointerDown, ggui.PointerCancel:
		it.pressCanceled = false
	case ggui.PointerTap:
		// A tap can follow the release in the same batch as Escape.
		// Standalone accessibility taps have no preceding press.
		if it.pressCanceled {
			it.pressCanceled = false
			return true
		}
	}
	if ev.Kind == ggui.PointerDown && ev.Button == ggui.MouseButtonLeft && !it.inter.IsInert() {
		if it.onHover != nil {
			it.onHover()
		}
		if it.menu != nil && it.menu.parent != nil {
			// Submenu overlays paint outside the root FocusTrap scope, so clicking
			// inside a submenu blurs the root handler; request focus back on it.
			it.menu.root().refocus = true
		}
	}
	if ev.Kind == ggui.PointerMove {
		var moved bool
		switch {
		case it.menu != nil:
			moved = it.menu.root().motion.Moved(ev.Pos)
		case it.hoverMotion != nil:
			if it.hoverDrift != nil && *it.hoverDrift {
				moved = it.hoverMotion.Drifted(ev.Pos)
				if moved {
					*it.hoverDrift = false
				}
			} else {
				moved = it.hoverMotion.Moved(ev.Pos)
			}
		default:
			moved = it.motion.Moved(ev.Pos)
		}
		if moved && !it.inter.IsInert() && it.onHover != nil {
			it.onHover()
		}
	}
	if ev.Kind == ggui.PointerExit && it.menu != nil {
		it.menu.pointLeft(it)
	}
	return it.inter.Pointer(ev, it.run)
}
