package widget

import (
	"fmt"
	"image/color"
	"math"
	"slices"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/inspect"
	"github.com/ironpark/ggui/internal/xutil"
	"github.com/ironpark/ggui/layout"
	"github.com/ironpark/ggui/property"
)

// BoxWidget paints a rectangle and lays an optional child inside its padding.
// Build one with Box.
type BoxWidget struct {
	widthProp   property.Value[float64]
	heightProp  property.Value[float64]
	props       property.Owner
	fill        shownColor
	deco        *boxDeco // shadows and gradient, made when one is first set
	radius      float64
	borderWidth float64
	borderColor shownColor

	padding    ggui.EdgeInsets
	width      float64 // 0 means "as small as the child allows"
	height     float64
	maxW, maxH float64 // 0 means no limit
	child      ggui.Widget

	childRect ggui.Rect // inside the padding, from the last Layout
}

// boxDeco is what few boxes paint: shadows, a gradient, a dashed border and
// a clip. A BoxWidget makes one only when one is set.
type boxDeco struct {
	shadows       []ggui.ShadowStyle
	gradient      ggui.Gradient      // as given; see BoxWidget.Gradient
	shownShadows  []ggui.ShadowStyle // shadows with their colors resolved
	shownGradient ggui.Gradient      // gradient with its colors resolved

	dash, dashGap float64
	dashPath      ggui.Path
	dashRect      ggui.Rect
	dashRadius    float64
	dashBuilt     bool

	// paintClipped paints the child at childAt; it is made once, when
	// Clip is first called, so a clipped Paint makes no closure.
	paintClipped func(dst *ggui.Canvas)
	childAt      ggui.Rect
}

// shownColor is a color property as it was given and as it is painted: the
// given color itself, or an EnvColor's value in the Env of the last layout.
type shownColor struct{ given, shown color.Color }

// set gives the property c. A widget lays out again for an EnvColor, given
// or replaced, since only layout knows its Env.
func (s *shownColor) set(c color.Color, changed func()) {
	if c == s.given {
		return
	}
	if ggui.IsEnvColor(c) || ggui.IsEnvColor(s.given) {
		changed()
	}
	s.given, s.shown = c, c
}

func (s *shownColor) layout(env ggui.Env) { s.shown = ggui.ResolveColor(s.given, env) }

// decorate returns the box's boxDeco, making it on first use.
func (b *BoxWidget) decorate() *boxDeco {
	if b.deco == nil {
		b.deco = new(boxDeco)
	}
	return b.deco
}

// Gradient fills the box with g, over its Fill and under its border, with
// the same rounded corners. A zero Gradient removes it. EnvColor stops are
// resolved at layout, as Fill's color is.
func (b *BoxWidget) Gradient(g ggui.Gradient) *BoxWidget {
	var was ggui.Gradient
	if b.deco != nil {
		was = b.deco.gradient
	}
	if property.Equal(g, was) {
		return b
	}
	if g.Themed() || was.Themed() {
		b.props.Changed()
	}
	d := b.decorate()
	d.gradient, d.shownGradient = g, g
	return b
}

// Box wraps at most one child. With no child it is an empty rectangle, sized
// with Size, Width or Height.
func Box(child ...ggui.Widget) *BoxWidget {
	b := &BoxWidget{}
	switch len(child) {
	case 0:
	case 1:
		b.child = child[0]
	default:
		panic("ggui: Box takes at most one child; wrap several in a Column")
	}
	return b
}

// Child returns the single child wrapped by the box, or nil when empty.
func (b *BoxWidget) Child() ggui.Widget {
	if b == nil {
		return nil
	}
	return b.child
}

// Fill sets the background color. Nil paints nothing.
func (b *BoxWidget) Fill(c color.Color) *BoxWidget {
	b.fill.set(c, b.props.Changed)
	return b
}

// Shadow replaces the outer shadow layers. Calling it without arguments clears
// them. Shadows paint in argument order and do not reserve layout space.
func (b *BoxWidget) Shadow(styles ...ggui.ShadowStyle) *BoxWidget {
	if b.deco == nil && len(styles) == 0 {
		return b
	}
	d := b.decorate()
	themed := func(s ggui.ShadowStyle) bool { return ggui.IsEnvColor(s.Color) }
	if !slices.Equal(d.shadows, styles) && (slices.ContainsFunc(d.shadows, themed) || slices.ContainsFunc(styles, themed)) {
		b.props.Changed()
	}
	d.shadows = append(d.shadows[:0], styles...)
	d.shownShadows = append(d.shownShadows[:0], styles...)
	return b
}

// Radius rounds the corners of the fill and border.
func (b *BoxWidget) Radius(r float64) *BoxWidget {
	b.radius = r
	return b
}

// Clip paints the child clipped to the inside of the box: within the
// border, with the corners rounded by Radius less the border's width, or
// square when there is no Radius. Content that runs to the box's edge, the
// last row of a table or an image, then keeps to its rounded corners. Input
// is clipped to that inside as a rectangle.
func (b *BoxWidget) Clip() *BoxWidget {
	d := b.decorate()
	if d.paintClipped == nil {
		d.paintClipped = func(dst *ggui.Canvas) { dst.Paint(b.child, d.childAt) }
	}
	return b
}

// Border draws a line of width w in color c just inside the edge.
func (b *BoxWidget) Border(w float64, c color.Color) *BoxWidget {
	b.borderWidth = w
	b.borderColor.set(c, b.props.Changed)
	return b
}

// Dashed strokes the border with dashes of length dash separated by gap
// logical pixels along straight edges and rounded corners. A non-positive dash
// draws a solid border.
func (b *BoxWidget) Dashed(dash, gap float64) *BoxWidget {
	if math.IsNaN(dash) || dash < 0 {
		dash = 0
	}
	if math.IsNaN(gap) || gap < 0 {
		gap = 0
	}
	if b.deco == nil && dash == 0 && gap == 0 {
		return b
	}
	d := b.decorate()
	defer property.Watch(&b.props, &d.dash)()
	defer property.Watch(&b.props, &d.dashGap)()
	d.dash, d.dashGap = dash, gap
	d.dashBuilt = false
	return b
}

// Pad sets padding with the CSS shorthand Insets accepts.
func (b *BoxWidget) Pad(sides ...float64) *BoxWidget {
	defer property.Watch(&b.props, &b.padding)()
	b.padding = ggui.Insets(sides...)
	return b
}

// Padding sets per-side padding.
func (b *BoxWidget) Padding(e ggui.EdgeInsets) *BoxWidget {
	defer property.Watch(&b.props, &b.padding)()
	b.padding = e
	return b
}

// Size fixes both dimensions. Zero leaves that dimension to the child.
func (b *BoxWidget) Size(w, h float64) *BoxWidget { return b.Width(w).Height(h) }

// Width fixes the width. Zero leaves it to the child.
func (b *BoxWidget) Width(w float64) *BoxWidget {
	if b.widthProp.Set(w) {
		b.props.Changed()
	}
	b.width = w
	return b
}

// BindWidth follows a non-nil width reader without rebuilding the box.
func (b *BoxWidget) BindWidth(r ggui.Readable[float64]) *BoxWidget {
	if b.widthProp.Bind(r, "BindWidth") {
		b.props.Changed()
	}
	return b
}

// Height fixes the height. Zero leaves it to the child.
func (b *BoxWidget) Height(h float64) *BoxWidget {
	if b.heightProp.Set(h) {
		b.props.Changed()
	}
	b.height = h
	return b
}

// BindHeight follows a non-nil height reader without rebuilding the box.
func (b *BoxWidget) BindHeight(r ggui.Readable[float64]) *BoxWidget {
	if b.heightProp.Bind(r, "BindHeight") {
		b.props.Changed()
	}
	return b
}

// MaxWidth caps the width, padding included, so a form or a paragraph
// stops growing in a wide window; zero removes the cap. A parent that
// demands more, such as a stretching Column, still wins: put the box in an
// Align or Center to keep it narrow there. A fixed Width above the cap is
// cut to it.
func (b *BoxWidget) MaxWidth(w float64) *BoxWidget {
	defer property.Watch(&b.props, &b.maxW)()
	b.maxW = w
	return b
}

// MaxHeight caps the height the way MaxWidth caps the width.
func (b *BoxWidget) MaxHeight(h float64) *BoxWidget {
	defer property.Watch(&b.props, &b.maxH)()
	b.maxH = h
	return b
}

// Layout implements Widget.
func (b *BoxWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer b.props.Layout().EndLayout()
	b.fill.layout(env)
	b.borderColor.layout(env)
	if d := b.deco; d != nil {
		d.shownGradient = d.gradient.Resolve(env)
		for i, s := range d.shadows {
			d.shownShadows[i].Color = ggui.ResolveColor(s.Color, env)
		}
	}
	b.width, b.height = b.widthProp.Get(), b.heightProp.Get()
	var measure layout.MeasureFunc
	if b.child != nil {
		measure = func(_ int, c ggui.Constraints) layout.Measurement { return measureWidget(b.child, c, env) }
	}
	result := layout.Box(c, layout.BoxStyle{
		Padding: b.padding, Width: b.width, Height: b.height,
		MaxWidth: b.maxW, MaxHeight: b.maxH,
	}, measure)
	b.childRect = result.Child
	return result.Size
}

// Baseline implements Baseliner: the child's, below the top padding.
func (b *BoxWidget) Baseline() (float64, bool) { return baselineAt(b.child, b.padding.Top) }

// Paint implements Widget.
func (b *BoxWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	if b.deco != nil {
		for _, s := range b.deco.shownShadows {
			dst.Shadow(r, b.radius, s)
		}
	}
	dst.FillRoundRect(r, b.radius, b.fill.shown)
	if b.deco != nil {
		dst.FillGradientRoundRect(r, b.radius, b.deco.shownGradient)
	}
	if b.borderWidth > 0 {
		if b.deco != nil && b.deco.dash > 0 {
			b.paintDashedBorder(dst, r)
		} else {
			dst.StrokeRoundRect(r, b.radius, b.borderWidth, b.borderColor.shown)
		}
	}
	if b.child == nil {
		return
	}
	at := ggui.Rct(r.Origin.Add(b.childRect.Origin), b.childRect.Size)
	if b.deco == nil || b.deco.paintClipped == nil {
		dst.Paint(b.child, at)
		return
	}
	bw := b.borderWidth
	inner := ggui.Rct(r.Origin.Add(ggui.Pt(bw, bw)), ggui.Sz(max(r.Size.W-2*bw, 0), max(r.Size.H-2*bw, 0)))
	b.deco.childAt = at
	dst.ClipRoundRect(inner, max(min(b.radius-bw, inner.Size.W/2, inner.Size.H/2), 0), b.deco.paintClipped)
}

// InspectFields implements inspect.Fielder.
func (b *BoxWidget) InspectFields() []inspect.Field {
	out := []inspect.Field{{Key: "Box style"}, {Key: "background", Value: inspect.Color(b.fill.shown)}, {Key: "border", Value: inspect.Num(b.borderWidth) + " px " + inspect.Color(b.borderColor.shown)}, {Key: "radius", Value: inspect.Num(b.radius) + " px", Number: true}, {Key: "padding", Value: fmt.Sprintf("%s %s %s %s", inspect.Num(b.padding.Top), inspect.Num(b.padding.Right), inspect.Num(b.padding.Bottom), inspect.Num(b.padding.Left)), Number: true}}
	if b.width > 0 {
		out = append(out, inspect.Field{Key: "fixed width", Value: inspect.Num(b.width) + " px", Number: true})
	}
	if b.height > 0 {
		out = append(out, inspect.Field{Key: "fixed height", Value: inspect.Num(b.height) + " px", Number: true})
	}
	if b.maxW > 0 {
		out = append(out, inspect.Field{Key: "max width", Value: inspect.Num(b.maxW) + " px", Number: true})
	}
	if b.maxH > 0 {
		out = append(out, inspect.Field{Key: "max height", Value: inspect.Num(b.maxH) + " px", Number: true})
	}
	return out
}

// InspectBox implements inspect.Boxer: the box model as painted at size,
// its padding and border around the child, or around the space left when
// it has none.
func (b *BoxWidget) InspectBox(size ggui.Size) inspect.Box {
	content := b.childRect.Size
	if b.child == nil {
		content = ggui.Sz(max(size.W-b.padding.Horizontal(), 0), max(size.H-b.padding.Vertical(), 0))
	}
	p := b.padding
	return inspect.Box{Padding: inspect.Insets{Top: p.Top, Right: p.Right, Bottom: p.Bottom, Left: p.Left}, Border: b.borderWidth, Content: content, Valid: true}
}

// Padding surrounds child with empty space, using the CSS shorthand Insets
// accepts: Padding(w, 8), Padding(w, 4, 12) or Padding(w, 1, 2, 3, 4). It is
// a Box with no fill, so the rest of Box's setters stay available.
func Padding(child ggui.Widget, sides ...float64) *BoxWidget { return Box(child).Pad(sides...) }

func (b *BoxWidget) paintDashedBorder(dst *ggui.Canvas, r ggui.Rect) {
	col := b.borderColor.shown
	if dst == nil || col == nil {
		return
	}
	bw := b.borderWidth
	d := b.deco
	if math.IsNaN(bw) || math.IsInf(bw, 0) || !(r.Size.W > 0) || !(r.Size.H > 0) ||
		math.IsNaN(r.Origin.X) || math.IsNaN(r.Origin.Y) || math.IsInf(r.Size.W, 0) || math.IsInf(r.Size.H, 0) {
		return
	}
	if bw >= r.Size.W || bw >= r.Size.H || d.dashGap <= 0 {
		dst.StrokeRoundRect(r, b.radius, bw, col)
		return
	}
	rad := b.radius
	if math.IsNaN(rad) {
		rad = 0
	}
	inset := ggui.Rct(r.Origin.Add(ggui.Pt(bw/2, bw/2)), ggui.Sz(r.Size.W-bw, r.Size.H-bw))
	cr := max(min(rad-bw/2, inset.Size.W/2, inset.Size.H/2), 0)
	topLen := max(inset.Size.W-2*cr, 0)
	sideLen := max(inset.Size.H-2*cr, 0)
	arcLen := 0.5 * math.Pi * cr
	perim := 2*topLen + 2*sideLen + 4*arcLen
	if !(perim > 0) || math.IsInf(perim, 0) {
		return
	}
	if perim <= d.dash {
		dst.StrokeRoundRect(r, rad, bw, col)
		return
	}
	const maxDashSegments = 4096
	if !math.IsInf(d.dashGap, 1) && perim/(d.dash+d.dashGap) > maxDashSegments {
		dst.StrokeRoundRect(r, rad, bw, col)
		return
	}
	if !d.dashBuilt || d.dashRect != inset || d.dashRadius != cr {
		buildDashedRoundRect(&d.dashPath, inset, cr, d.dash, d.dashGap, topLen, sideLen, arcLen, perim)
		d.dashRect, d.dashRadius, d.dashBuilt = inset, cr, true
	}
	dst.StrokePath(&d.dashPath, bw, col)
}

type dashSeg struct {
	arc            bool
	len            float64
	x0, y0, x1, y1 float64
}

func (s dashSeg) pointAt(dist, cr float64) (float64, float64) {
	if s.arc {
		a := s.x1 + dist/cr
		return s.x0 + cr*math.Cos(a), s.y0 + cr*math.Sin(a)
	}
	t := dist / s.len
	return s.x0 + (s.x1-s.x0)*t, s.y0 + (s.y1-s.y0)*t
}

func buildDashedRoundRect(p *ggui.Path, r ggui.Rect, cr, rawDash, rawGap, topLen, sideLen, arcLen, perim float64) {
	p.Reset()
	dash, gap := rawDash, rawGap
	if math.IsInf(rawGap, 1) {
		dash, gap = min(rawDash, perim), perim
	} else {
		period := rawDash + rawGap
		n := max(1, int(math.Round(perim/period)))
		scale := perim / (float64(n) * period)
		dash, gap = rawDash*scale, rawGap*scale
	}

	x0, y0 := r.Origin.X, r.Origin.Y
	x1, y1 := x0+r.Size.W, y0+r.Size.H
	segs := [8]dashSeg{
		{len: topLen, x0: x0 + cr, y0: y0, x1: x1 - cr, y1: y0},
		{arc: true, len: arcLen, x0: x1 - cr, y0: y0 + cr, x1: -math.Pi / 2},
		{len: sideLen, x0: x1, y0: y0 + cr, x1: x1, y1: y1 - cr},
		{arc: true, len: arcLen, x0: x1 - cr, y0: y1 - cr, x1: 0},
		{len: topLen, x0: x1 - cr, y0: y1, x1: x0 + cr, y1: y1},
		{arc: true, len: arcLen, x0: x0 + cr, y0: y1 - cr, x1: math.Pi / 2},
		{len: sideLen, x0: x0, y0: y1 - cr, x1: x0, y1: y0 + cr},
		{arc: true, len: arcLen, x0: x0 + cr, y0: y0 + cr, x1: math.Pi},
	}

	drawing, started := true, false
	rem := dash
	for _, sg := range segs {
		if sg.len <= 1e-9 {
			continue
		}
		pos := 0.0
		for pos < sg.len-1e-9 {
			if rem <= 1e-9 {
				drawing = !drawing
				rem = xutil.Pick(drawing, dash, gap)
				if !drawing {
					started = false
				}
			}
			step := min(rem, sg.len-pos)
			next := pos + step
			if drawing {
				if !started {
					px, py := sg.pointAt(pos, cr)
					p.MoveTo(px, py)
					started = true
				}
				if sg.arc {
					cubicArcTo(p, sg.x0, sg.y0, cr, sg.x1+pos/cr, sg.x1+next/cr)
				} else {
					ex, ey := sg.pointAt(next, cr)
					p.LineTo(ex, ey)
				}
			}
			pos = next
			rem -= step
		}
	}
}

func cubicArcTo(p *ggui.Path, cx, cy, r, a0, a1 float64) {
	sweep := a1 - a0
	if math.Abs(sweep) <= 1e-9 {
		return
	}
	k := 4.0 / 3 * math.Tan(sweep/4) * r
	c0, s0 := math.Cos(a0), math.Sin(a0)
	c1, s1 := math.Cos(a1), math.Sin(a1)
	x0, y0 := cx+r*c0, cy+r*s0
	x1, y1 := cx+r*c1, cy+r*s1
	p.CubicTo(x0-k*s0, y0+k*c0, x1+k*s1, y1-k*c1, x1, y1)
}
