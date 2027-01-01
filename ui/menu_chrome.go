package ui

import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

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

// menuGap is the space between the parts of a row: an icon and its label.
func menuGap(t *theme.Theme) float64 { return t.Space * .75 }

// menuMarkRoom is the right padding of a row that can carry a check mark.
func menuMarkRoom(t *theme.Theme) float64 { return t.IconSize + 2*t.Space }

// Only menu chrome reads the theme's MenuStyle. Select, Combobox and
// Command keep their own metrics and colors even inside a menu surface.
type listChromeKind uint8

const (
	chromeList listChromeKind = iota
	chromeMenu
)

func entryLook(t *theme.Theme, env ggui.Env, kind listChromeKind) menuLook {
	if kind == chromeMenu {
		return menuLookOf(t, env)
	}
	return MenuStyle{}.look(t, env)
}

// menuDivider is MenuSeparator's internal line widget. The panel's padding is
// around the rows, so the line paints across it to reach the panel's edges.
type menuDivider struct {
	widgetseal.Impl
	kind  listChromeKind
	theme *theme.Theme
	look  menuLook
}

func newMenuDivider(kind listChromeKind) *menuDivider { return &menuDivider{kind: kind} }

func (d *menuDivider) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	d.theme = themeOf(env)
	d.look = entryLook(d.theme, env, d.kind)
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

// menuLabelWidget is an internal heading widget over a group of menu entries.
type menuLabelWidget struct {
	widgetseal.Impl
	props property.Owner
	text  *widget.TextWidget
	menu  *MenuWidget // the menu the heading is in, which sets its size
	inset bool
	kind  listChromeKind
	pad   ggui.EdgeInsets
	size  ggui.Size
}

func newMenuLabel(label string, kind listChromeKind) *menuLabelWidget {
	text := Caption(label).NoWrap()
	if kind == chromeMenu {
		text.Weight(ggui.WeightMedium)
	}
	return &menuLabelWidget{text: text, kind: kind}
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
	look := entryLook(t, env, l.kind)
	l.pad = look.pad
	if l.inset {
		l.pad.Left = look.inset()
	}
	var size, lineHeight float64
	if l.menu != nil && l.menu.checkLeft {
		// shadcn's MenubarLabel passes text-sm over the dropdown label's
		// text-xs and keeps its text-muted-foreground.
		size, lineHeight = t.Text.Size, t.Text.LineHeight
	}
	// Zero restores the inherited caption metrics when leaving a menubar.
	l.text.Size(size).LineHeight(lineHeight)
	l.size = l.text.Color(t.MutedFg).Layout(l.pad.Shrink(c).Loosen(), env)
	return c.Constrain(l.pad.Inflate(l.size))
}

// Paint implements Widget.
func (l *menuLabelWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	dst.Clip(r).Paint(l.text, ggui.Rct(ggui.Pt(r.Origin.X+l.pad.Left, r.Origin.Y+(r.Size.H-l.size.H)/2), l.size))
}
