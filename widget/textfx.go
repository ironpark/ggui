package widget

import (
	"image/color"
	"math"

	"github.com/ggstaxx/ggfx"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/bridge"
)

// textEffects holds optional glyph-level rendering effects for a Text or
// TextSpan: a gradient fill, a circular glyph outline, and a glyph shadow/glow.
type textEffects struct {
	gradient     ggui.Gradient
	outlineWidth float64
	outlineColor color.Color
	shadow       ggui.ShadowStyle
}

func finiteFloat64(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func (e textEffects) active() bool {
	if !e.gradient.IsZero() {
		return true
	}
	if e.outlineWidth > 0 && finiteFloat64(e.outlineWidth) && e.outlineColor != nil {
		return true
	}
	if e.shadow.Color != nil &&
		finiteFloat64(e.shadow.Offset.X) && finiteFloat64(e.shadow.Offset.Y) &&
		finiteFloat64(e.shadow.Blur) && finiteFloat64(e.shadow.Spread) {
		return true
	}
	return false
}

func (e textEffects) themed() bool {
	return e.gradient.Themed() ||
		ggui.IsEnvColor(e.outlineColor) ||
		ggui.IsEnvColor(e.shadow.Color)
}

func (e textEffects) resolve(env ggui.Env) textEffects {
	if !e.active() {
		return textEffects{}
	}
	out := e
	if !out.gradient.IsZero() {
		out.gradient = out.gradient.Resolve(env)
	}
	if out.outlineColor != nil {
		out.outlineColor = ggui.ResolveColor(out.outlineColor, env)
	}
	if out.shadow.Color != nil {
		out.shadow.Color = ggui.ResolveColor(out.shadow.Color, env)
	}
	return out
}

func (e textEffects) same(o textEffects) bool {
	return e.gradient.Equal(o.gradient) &&
		sameFloat64(e.outlineWidth, o.outlineWidth) &&
		sameColorValue(e.outlineColor, o.outlineColor) &&
		sameShadowStyleValue(e.shadow, o.shadow)
}

func sameShadowStyleValue(a, b ggui.ShadowStyle) bool {
	return sameFloat64(a.Offset.X, b.Offset.X) &&
		sameFloat64(a.Offset.Y, b.Offset.Y) &&
		sameFloat64(a.Blur, b.Blur) &&
		sameFloat64(a.Spread, b.Spread) &&
		sameColorValue(a.Color, b.Color)
}

// rotatedAABB returns the axis-aligned bounding box of r rotated clockwise by
// radians around center.
func rotatedAABB(r ggui.Rect, center ggui.Point, radians float64) ggui.Rect {
	if radians == 0 || r.Empty() {
		return r
	}
	sin, cos := math.Sincos(radians)
	x0, y0 := r.Origin.X, r.Origin.Y
	x1, y1 := x0+r.Size.W, y0+r.Size.H
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for _, p := range [4]ggui.Point{{X: x0, Y: y0}, {X: x1, Y: y0}, {X: x0, Y: y1}, {X: x1, Y: y1}} {
		dx, dy := p.X-center.X, p.Y-center.Y
		rx := center.X + dx*cos - dy*sin
		ry := center.Y + dx*sin + dy*cos
		minX = min(minX, rx)
		minY = min(minY, ry)
		maxX = max(maxX, rx)
		maxY = max(maxY, ry)
	}
	return ggui.Rct(ggui.Pt(minX, minY), ggui.Sz(maxX-minX, maxY-minY))
}

var paintTextEffectsBridge = bridge.PaintTextEffects.(func(
	c *ggui.Canvas,
	bounds ggui.Rect,
	gradBounds ggui.Rect,
	overhang float64,
	gradient ggui.Gradient,
	outlineWidth float64,
	outlineColor color.Color,
	shadow ggui.ShadowStyle,
	paintMask func(img *ggfx.Image, monochromeOnly bool) (hasColored bool),
	paintColorOnly func(img *ggfx.Image),
	paintFill func(img *ggfx.Image),
))
