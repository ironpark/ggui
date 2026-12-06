package widget

import (
	"fmt"
	"image/color"
	"math"
	"slices"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/inspect"
	"github.com/ironpark/ggui/internal/render"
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
	corners     ggui.Corners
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
	dashes        dashedBorder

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

// Radius rounds the corners of the fill and border, and of the shadows,
// gradient and Clip with them, in the shape the Env's ggui.CornerShapeKey
// names.
func (b *BoxWidget) Radius(r float64) *BoxWidget { return b.Corners(ggui.AllCorners(r)) }

// Corners is Radius with a radius for each corner: a bubble with one tight
// corner, a sheet rounded at the top alone.
func (b *BoxWidget) Corners(k ggui.Corners) *BoxWidget {
	b.corners = k
	return b
}

// Clip paints the child clipped to the inside of the box: within the
// border's inner edge, whose corners are the box's own that far in, or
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
// logical pixels, along its straight edges and round its corners in the
// shape they are rounded in. Both are stretched or squeezed a little so
// that a whole number of them goes round. A non-positive dash draws a solid
// border.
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
			dst.ShadowRounded(r, b.corners, s)
		}
	}
	dst.FillRounded(r, b.corners, b.fill.shown)
	if b.deco != nil {
		dst.FillGradientRounded(r, b.corners, b.deco.shownGradient)
	}
	if b.borderWidth > 0 {
		if b.deco != nil && b.deco.dash > 0 {
			b.paintDashedBorder(dst, r)
		} else {
			dst.StrokeRounded(r, b.corners, b.borderWidth, b.borderColor.shown)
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
	b.deco.childAt = at
	// To the border's own inner edge, which in a squircle is no smaller
	// squircle: content clipped to one would stop short of the border.
	dst.ClipRoundedInset(r, b.corners, b.borderWidth, b.deco.paintClipped)
}

// InspectFields implements inspect.Fielder.
func (b *BoxWidget) InspectFields() []inspect.Field {
	out := []inspect.Field{{Key: "Box style"}, {Key: "background", Value: inspect.Color(b.fill.shown)}, {Key: "border", Value: inspect.Num(b.borderWidth) + " px " + inspect.Color(b.borderColor.shown)}, {Key: "radius", Value: b.inspectRadius(), Number: true}, {Key: "padding", Value: fmt.Sprintf("%s %s %s %s", inspect.Num(b.padding.Top), inspect.Num(b.padding.Right), inspect.Num(b.padding.Bottom), inspect.Num(b.padding.Left)), Number: true}}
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
		dst.StrokeRounded(r, b.corners, bw, col)
		return
	}
	half := ggui.Sz(r.Size.W/2, r.Size.H/2)
	k := render.Corners{Radii: [4]float64{b.corners.TopLeft, b.corners.TopRight, b.corners.BottomRight, b.corners.BottomLeft}, Exponent: render.RoundExponent}
	if !k.Square() {
		k.Exponent = dst.CornerShape().Exponent()
	}
	key := dashKey{rect: r, corners: k.Fit(half), width: bw, dash: d.dash, gap: d.dashGap}
	if d.dashes.key != key {
		// The dashes run down the middle of the band the solid border
		// fills, which is the same line whatever shape rounds the corners.
		d.dashes.line = key.corners.Contour(d.dashes.line[:0], r.Center(), half, bw/2)
		d.dashes.key, d.dashes.whole = key, !dashAlong(&d.dashes.path, d.dashes.line, d.dash, d.dashGap)
	}
	if d.dashes.whole {
		dst.StrokeRounded(r, b.corners, bw, col)
		return
	}
	dst.StrokePath(&d.dashes.path, bw, col)
}

// inspectRadius is the radius the inspector shows: one when every corner
// shares it, else each from the top left clockwise.
func (b *BoxWidget) inspectRadius() string {
	if r, ok := b.corners.Uniform(); ok {
		return inspect.Num(r) + " px"
	}
	return fmt.Sprintf("%s %s %s %s px", inspect.Num(b.corners.TopLeft), inspect.Num(b.corners.TopRight), inspect.Num(b.corners.BottomRight), inspect.Num(b.corners.BottomLeft))
}

// dashedBorder is the dashes of a border as last painted: the path they
// are stroked along, built again only when what it was built from changes.
type dashedBorder struct {
	key   dashKey
	line  []ggui.Point // the middle of the border all the way round
	path  ggui.Path    // the dashes along line
	whole bool         // the border is not one to dash and is drawn solid
}

// dashKey is what a border's dashes are built from: the box, its corners
// as they are drawn, the border's width and the dashes asked for.
type dashKey struct {
	rect      ggui.Rect
	corners   render.Corners
	width     float64
	dash, gap float64
}

// maxDashes is the most dashes a border is cut into; one that would take
// more, whose dashes are too fine to see apart, is drawn solid.
const maxDashes = 4096

// dashAlong builds in p the dashes of the closed line through pts, from
// its first point: each rawDash long and rawGap from the next, both
// stretched or squeezed alike so that a whole number goes round. An
// infinite gap leaves the one dash. It reports false, and builds nothing,
// for a line that is not dashed: one no longer than a dash, or one of more
// than maxDashes.
func dashAlong(p *ggui.Path, pts []ggui.Point, rawDash, rawGap float64) bool {
	p.Reset()
	length := 0.0
	for i, a := range pts {
		b := pts[(i+1)%len(pts)]
		length += math.Hypot(b.X-a.X, b.Y-a.Y)
	}
	if !(length > rawDash) || math.IsInf(length, 0) {
		return false
	}
	dash, gap := rawDash, length
	if !math.IsInf(rawGap, 1) {
		period := rawDash + rawGap
		if length/period > maxDashes {
			return false
		}
		scale := length / (math.Max(1, math.Round(length/period)) * period)
		dash, gap = rawDash*scale, rawGap*scale
	}

	// left is how much of the dash or gap being walked is still to go.
	drawing, started, left := true, false, dash
	for i, a := range pts {
		b := pts[(i+1)%len(pts)]
		run := math.Hypot(b.X-a.X, b.Y-a.Y)
		if run <= 1e-9 {
			continue
		}
		at := func(dist float64) (float64, float64) {
			t := dist / run
			return a.X + (b.X-a.X)*t, a.Y + (b.Y-a.Y)*t
		}
		for pos := 0.0; pos < run-1e-9; {
			if left <= 1e-9 {
				drawing = !drawing
				left = xutil.Pick(drawing, dash, gap)
				started = false
			}
			step := min(left, run-pos)
			if drawing {
				if !started {
					p.MoveTo(at(pos))
					started = true
				}
				p.LineTo(at(pos + step))
			}
			pos += step
			left -= step
		}
	}
	return true
}
