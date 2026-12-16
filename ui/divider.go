package ui

import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/ui/theme"
)

// DividerWidget is a line of the theme's BorderWidth in its Border color.
// Build one with Divider.
type DividerWidget struct {
	widgetseal.Impl
	vertical bool
	margin   float64 // room on either side of the line, in the theme's Space
	theme    *theme.Theme
}

// Divider creates a horizontal rule that fills the width it is given. In a
// Column it is as wide as the column's other children make it, and in a
// Row it is as long as an Expanded is.
func Divider() *DividerWidget { return &DividerWidget{} }

// Vertical turns the rule to fill the height it is given instead: in a Row,
// between a toolbar's buttons, it is as tall as they make the row.
func (d *DividerWidget) Vertical() *DividerWidget { d.vertical = true; return d }

// Fills implements ggui.Filler: the rule has no length of its own.
func (d *DividerWidget) Fills() ggui.Axes {
	if d.vertical {
		return ggui.AxisY
	}
	return ggui.AxisX
}

// Layout implements Widget. Along its length it takes all it is given, or
// none when its constraints hug that axis.
func (d *DividerWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	d.theme = themeOf(env)
	across := d.theme.BorderWidth + 2*d.margin*d.theme.Space
	if d.vertical {
		return c.Constrain(ggui.Sz(across, ruleLength(c.MaxH, c.Hug&ggui.AxisY != 0)))
	}
	return c.Constrain(ggui.Sz(ruleLength(c.MaxW, c.Hug&ggui.AxisX != 0), across))
}

// ruleLength is how long a rule is that is offered so much along its length.
func ruleLength(offered float64, hug bool) float64 {
	if hug {
		return 0
	}
	return bounded(offered, 0)
}

// Paint implements Widget.
func (d *DividerWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	dst.FillRect(d.line(r), themeOrDefault(d.theme).Border)
}

// line is the rule within r: all of it, or its middle when a margin keeps
// room on either side.
func (d *DividerWidget) line(r ggui.Rect) ggui.Rect {
	w := themeOrDefault(d.theme).BorderWidth
	if d.vertical {
		w = min(w, r.Size.W)
		return ggui.Rct(ggui.Pt(r.Origin.X+(r.Size.W-w)/2, r.Origin.Y), ggui.Sz(w, r.Size.H))
	}
	w = min(w, r.Size.H)
	return ggui.Rct(ggui.Pt(r.Origin.X, r.Origin.Y+(r.Size.H-w)/2), ggui.Sz(r.Size.W, w))
}
