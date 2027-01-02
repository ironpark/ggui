package ui

import (
	"image/color"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/layout"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// MenuMarks is how the checkable rows of a menu show whether they are
// checked.
type MenuMarks uint8

const (
	// MenuMarksCheck draws a check mark on a checked row and nothing on the
	// others, as shadcn/ui does.
	MenuMarksCheck MenuMarks = iota
	// MenuMarksControl draws the control itself: a box on every row that is
	// checked or not on its own, and a circle on every row that is one of
	// several choices, filled with the theme's Primary where chosen.
	MenuMarksControl
)

// MenuStyle is what a design has of its own about menus, for one whose menus
// are not shadcn/ui's: Menu, ContextMenu, Menubar and their submenus follow
// it. It travels with a theme, and what is left at its zero value is as it
// is without a MenuStyle:
//
//	th = th.Set(ui.MenuStyleKey, ui.MenuStyle{
//		RowPad:         ggui.Insets(8),
//		RowRadius:      layout.Px(2),
//		InsetSeparator: true,
//		Marks:          ui.MenuMarksControl,
//	})
//
// The rows of a Select, a Combobox and a Command keep their own look.
type MenuStyle struct {
	// Border outlines the panel. Nil is a tenth of the theme's Fg.
	Border color.Color

	// Text is laid over the theme's Text for the labels of rows. Its Color
	// is the labels' at rest, and nil the theme's PopoverFg.
	Text ggui.TextStyle
	// Description is laid over the theme's Caption for the line under a
	// label. Its Color nil is the theme's MutedFg.
	Description ggui.TextStyle
	// Icon is the color of a row's icon and of a submenu's chevron while the
	// row is not highlighted. Nil follows the label.
	Icon color.Color
	// Highlight fills the row the pointer or the keyboard is on, a
	// destructive one too. Nil is the theme's Accent, and a tint of
	// Destructive for a destructive row.
	Highlight color.Color
	// Destructive is the color of a destructive row's label and icon. Nil is
	// the theme's Destructive.
	Destructive color.Color

	// RowPad is the padding of a row, the zero EdgeInsets being the theme's
	// ItemPad, and RowRadius the highlight's corner radius, RadiusSm unset.
	RowPad    ggui.EdgeInsets
	RowRadius layout.Length
	// IconSize is the side of icons, chevrons and marks, the theme's IconSize
	// unset, and IconGap the room between them and the label.
	IconSize layout.Length
	IconGap  layout.Length

	// InsetSeparator keeps separators within the panel's padding rather than
	// running from edge to edge.
	InsetSeparator bool
	// SeparatorColor is the theme's Border when nil.
	SeparatorColor color.Color
	// SeparatorGap is the room above and below a separator, the panel's
	// padding unset.
	SeparatorGap layout.Length

	// Marks is how checkable rows show their state.
	Marks MenuMarks
	// Bar is the scroll bar of a menu taller than its room, which is beside
	// its rows: in the panel's padding where it fits there, and else in a lane
	// that makes the panel wider. What it leaves unset is as in the bar of
	// what the menu opened in.
	Bar ggui.ScrollStyle
	// Edge is how far a menu keeps from the edges of the window,
	// widget.PopupCollisionPadding unset.
	Edge float64
	// SpareHeight is how much of the window's height a menu leaves free at
	// least. See widget.PopupWidget.SpareHeight.
	SpareHeight float64
	// SubmenuGap is the room between a row and the submenu it opens, none
	// when negative.
	SubmenuGap float64
}

// MenuStyleKey is the token a theme keeps its MenuStyle under.
var MenuStyleKey = ggui.NewEnvKey[MenuStyle]("menu style")

// menuLook is a theme's MenuStyle with everything it leaves unset filled in.
type menuLook struct {
	MenuStyle
	pad              ggui.EdgeInsets
	radius           float64
	icon, gap        float64
	sepTop, sepBelow float64
	fg, lit          color.Color
	// A check mark's room from the edge of the row, and what a row keeps for
	// it there.
	markEdge, markRoom float64
}

// menuLookOf resolves the MenuStyle of t, its colors as env has them.
func menuLookOf(t *theme.Theme, env ggui.Env) menuLook {
	s, _ := t.Get(MenuStyleKey)
	return s.look(t, env)
}

// bar is env with the scroll bar s has for menus: what s.Bar sets, over the
// bar env has.
func (s MenuStyle) bar(env ggui.Env) ggui.Env {
	was := env.ScrollStyle()
	b := was
	if s.Bar.Color != nil {
		b.Color = s.Bar.Color
	}
	if s.Bar.HoverColor != nil {
		b.HoverColor = s.Bar.HoverColor
	}
	if s.Bar.Duration > 0 {
		b.Duration = s.Bar.Duration
	}
	b.Thickness = finiteOr(s.Bar.Thickness, b.Thickness)
	// A thumb of another thickness grows under the pointer as env's does.
	b.HoverThickness *= b.Thickness / was.Thickness
	b.HoverThickness = finiteOr(s.Bar.HoverThickness, b.HoverThickness)
	b.Margin = finiteOr(s.Bar.Margin, b.Margin)
	if property.Same(b, was) {
		return env
	}
	return env.With(ggui.ScrollStyleKey, b)
}

// finiteOr is v, or other where v is not set: zero, negative or no finite
// number.
func finiteOr(v, other float64) float64 {
	if x := controlkit.NonNegFinite(v); x > 0 {
		return x
	}
	return other
}

// menuRoom records whether Edge or SpareHeight on a menu's popup came from a
// theme's MenuStyle so switching back to a theme without them restores the
// popup defaults without clobbering explicit Popup().CollisionPadding or
// Popup().SpareHeight calls.
type menuRoom struct {
	edge  bool
	spare bool
}

// place has p, a menu's popup, keep to what s says of its room.
func (s MenuStyle) place(p *widget.PopupWidget, room *menuRoom) {
	if edge := controlkit.NonNegFinite(s.Edge); edge > 0 {
		p.CollisionPadding(edge)
		room.edge = true
	} else if room.edge {
		p.CollisionPadding(widget.PopupCollisionPadding)
		room.edge = false
	}
	if spare := controlkit.NonNegFinite(s.SpareHeight); spare > 0 {
		p.SpareHeight(spare)
		room.spare = true
	} else if room.spare {
		p.SpareHeight(0)
		room.spare = false
	}
}

// look is s with what it leaves unset taken from t. The zero MenuStyle's is
// that of a list that is no menu, whatever t says of menus.
func (s MenuStyle) look(t *theme.Theme, env ggui.Env) menuLook {
	s.RowPad = nonNegInsets(s.RowPad)
	s.SubmenuGap = controlkit.NonNegFinite(s.SubmenuGap)
	l := menuLook{MenuStyle: s, pad: t.ItemPad, radius: t.RadiusSm, icon: t.IconSize, gap: t.Space * .75,
		sepTop: t.PanelPad.Top, sepBelow: t.PanelPad.Bottom, fg: t.PopoverFg, lit: t.AccentFg, markEdge: t.Space}
	between := t.Space
	if s.RowPad != (ggui.EdgeInsets{}) {
		l.pad, l.markEdge = s.RowPad, s.RowPad.Right
	}
	if s.RowRadius.IsSet() {
		l.radius = s.RowRadius.Value()
	}
	if s.IconSize.IsSet() {
		l.icon = s.IconSize.Value()
	}
	if s.IconGap.IsSet() {
		l.gap = s.IconGap.Value()
		between = l.gap
	}
	l.markRoom = l.markEdge + l.icon + between
	if s.SeparatorGap.IsSet() {
		l.sepTop, l.sepBelow = s.SeparatorGap.Value(), s.SeparatorGap.Value()
	}
	if s.Text.Color != nil {
		l.fg = s.Text.Color
	}
	if l.Border == nil {
		l.Border = fade(t.Fg, .1)
	}
	if l.SeparatorColor == nil {
		l.SeparatorColor = t.Border
	}
	if l.Destructive == nil {
		l.Destructive = t.Destructive
	}
	if l.Description.Color == nil {
		l.Description.Color = t.MutedFg
	}
	// Some of these are painted straight on the canvas, which would resolve
	// a theme's color as the window has it, not as the menu's theme does.
	for _, c := range []*color.Color{&l.Border, &l.fg, &l.lit, &l.Icon, &l.Highlight, &l.SeparatorColor, &l.Destructive, &l.Description.Color} {
		if *c != nil {
			*c = ggui.ResolveColor(*c, env)
		}
	}
	return l
}

// nonNegInsets is e with none for a side that is negative or no number.
func nonNegInsets(e ggui.EdgeInsets) ggui.EdgeInsets {
	return ggui.EdgeInsets{
		Top:    controlkit.NonNegFinite(e.Top),
		Right:  controlkit.NonNegFinite(e.Right),
		Bottom: controlkit.NonNegFinite(e.Bottom),
		Left:   controlkit.NonNegFinite(e.Left),
	}
}

// inset is where the label of a row starts when room is kept for an icon.
func (l menuLook) inset() float64 { return l.pad.Left + l.icon + l.gap }
