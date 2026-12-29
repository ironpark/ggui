package ui

import (
	"image/color"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// WashedWidget fills behind its child with a soft theme-aware wash of Color,
// rounded to Radius (or a full pill when Radius <= 0). Build one with Washed.
type WashedWidget struct {
	widgetseal.Impl
	child  ggui.Widget
	color  color.Color
	radius float64
	tint   color.Color
}

// Washed wraps child in a soft translucent wash of c (alpha ~17%) rounded to
// radius (or a pill when radius <= 0).
func Washed(child ggui.Widget, c color.Color, radius float64) *WashedWidget {
	return &WashedWidget{child: child, color: c, radius: radius}
}

// Tint returns the last resolved wash color from Layout.
func (w *WashedWidget) Tint() color.Color { return w.tint }

// Layout implements ggui.Widget.
func (w *WashedWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	w.tint = color.Transparent
	if col := ggui.ResolveColor(w.color, env); col != nil {
		w.tint = theme.Fade(col, float64(0x2B)/255)
	}
	return ggui.MeasureWidget(w.child, c, env)
}

// Paint implements ggui.Widget.
func (w *WashedWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	rad := w.radius
	if rad <= 0 {
		rad = r.Size.H / 2
	}
	dst.FillRoundRect(r, rad, w.tint)
	dst.Paint(w.child, r)
}

// Pill renders label in color c over a soft wash pill of c.
func Pill(label string, c color.Color) ggui.Widget {
	return Washed(
		widget.Box(widget.Text(label).Size(10.5).Weight(ggui.WeightMedium).Color(c).NoWrap()).Pad(2, 7),
		c, 0,
	)
}

// Chip renders a compact monospace identifier (commit hash, branch, item ID).
func Chip(text string) ggui.Widget {
	return widget.Box(widget.Text(text).Size(10.5).Font(ggui.DefaultMonoFont()).Color(theme.MutedFg).NoWrap().Ellipsis()).
		Pad(1, 5).Radius(4).Fill(theme.Muted).MaxWidth(140)
}
