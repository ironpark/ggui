// Package render draws the shapes ggui's Canvas is built from onto a ggfx
// image, in device pixels. The Canvas turns logical coordinates into device
// ones and decides what to draw; this package owns the shaders, the vertices
// they read and the uniform blocks they fill.
package render

import (
	"image"
	"image/color"
	"math"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui/layout"
)

// Rounded rectangles are drawn from a signed distance field rather than
// traced as vector paths. ggfx fills an anti-aliased path by rendering it
// eight times into an offscreen stencil buffer and compositing the result,
// and every hop between the screen and that buffer commits the whole command
// buffer: one rounded rectangle costs two. A distance field needs no
// intermediate image at all, so the frame stays in one render pass, and its
// coverage is computed rather than sampled, which is also the more accurate
// edge.
//
// The same shape serves a fill, a border and a shadow. A border is the band
// just inside the outline, as wide as twice custom.w; at zero the field is
// filled to its outline instead. A line is this shape turned to lie along
// it, and a shadow is a fill whose edge fades over more than a pixel.
//
// Everything that differs from one shape to the next rides on the
// vertices, not in uniforms: ggfx merges consecutive draws only when their
// uniforms are equal, so shapes carried this way share one draw call. A
// shape is four quads, one to a corner, which is what lets each corner
// carry a radius of its own: custom.xy is how far the fragment lies beyond
// the two edges that meet at its corner, which is linear across the quad
// and so interpolates exactly; custom.z is that corner's radius and
// custom.w half the border's width; src_pos is the exponent of the
// corner's curve and the feather, and color is the tint.
const roundRectSource = cornerDistance + `
fn fragment(v: Vertex) -> vec4f {
	var distance = corner_distance(v.custom.xy, v.custom.z, v.src_pos.x);
	if (v.custom.w > 0.0) {
		distance = abs(distance + v.custom.w) - v.custom.w;
	}
	let feather = v.src_pos.y;
	let coverage = 1.0 - smoothstep(-feather, feather, distance);
	return v.color * coverage;
}
`

// cornerDistance is the signed distance from a fragment to the outline of a
// rectangle with rounded corners, negative inside; every shape uses it.
//
// corner_distance takes the fragment relative to the corner it is nearest:
// beyond is how far it lies past the two edges meeting there, each positive
// outside its edge. The corner is rounded by radius along a superellipse of
// the given exponent, |x|^n + |y|^n = radius^n: 2 is a circle's arc, 4 a
// squircle's. A superellipse has no distance in closed form, so the corner's
// is its implicit value over the length of its gradient, which is exact on
// the outline and to first order beside it: as far as an antialiased edge
// or a border reaches. Deep in the corner that estimate runs ahead of the
// distance, so it is held to the square corner's, which no point is past:
// the inner edge of a wide border stays within the rectangle that far in,
// where what is clipped to its inside ends. The gradient depends on
// direction alone, so the fragment is first scaled to the unit box, where
// no power overflows.
//
// round_rect_distance is the same for a rectangle centred on the origin,
// for a shader that has the whole shape in its uniforms: radii run from the
// top left corner clockwise, y pointing down.
const cornerDistance = `
fn corner_distance(beyond: vec2f, radius: f32, exponent: f32) -> f32 {
	let q = beyond + vec2f(radius);
	let inner = min(max(q.x, q.y), 0.0) - radius;
	let m = max(q, vec2f(0.0));
	if (exponent <= 2.0 || radius <= 0.0) {
		return length(m) + inner;
	}
	let far = max(m.x, m.y);
	if (far <= 0.0) {
		return inner;
	}
	let unit = m / far;
	let sum = pow(unit.x, exponent) + pow(unit.y, exponent);
	let slope = length(vec2f(pow(unit.x, exponent - 1.0), pow(unit.y, exponent - 1.0))) / pow(sum, (exponent - 1.0) / exponent);
	// far is past zero, so inner is the radius below it and adds nothing.
	// No point is deeper in the corner than in the square corner around
	// it, which the estimate takes it to be far from the outline.
	return max((far * pow(sum, 1.0 / exponent) - radius) / slope, far - radius);
}

fn round_rect_distance(p: vec2f, half_size: vec2f, radii: vec4f, exponent: f32) -> f32 {
	var side = radii.xw;
	if (p.x > 0.0) {
		side = radii.yz;
	}
	var radius = side.x;
	if (p.y > 0.0) {
		radius = side.y;
	}
	return corner_distance(abs(p) - half_size, radius, exponent);
}
`

var sharedRoundRect = compile("round rect shader", roundRectSource)

// Bounds returns the pixels of target a shape in its pixels covers: the
// silhouette centred at cx, cy with half size hw, hh, grown by reach for the
// edge it feathers over. Anything the target cannot show is left out, so an
// offscreen shape needs no quad.
func Bounds(target image.Rectangle, cx, cy, hw, hh, reach float64) (image.Rectangle, bool) {
	left, top := max(cx-hw-reach, float64(target.Min.X)), max(cy-hh-reach, float64(target.Min.Y))
	right, bottom := min(cx+hw+reach, float64(target.Max.X)), min(cy+hh+reach, float64(target.Max.Y))
	if right <= left || bottom <= top {
		return image.Rectangle{}, false
	}
	b := image.Rect(int(math.Floor(left)), int(math.Floor(top)), int(math.Ceil(right)), int(math.Ceil(bottom))).Intersect(target)
	return b, !b.Empty()
}

// Feather is the width in pixels of the edge a distance field fades across,
// half to either side, which is the narrowest ramp that still antialiases.
const Feather = .5

// The exponents of the superellipse a corner follows: a circle's arc, and
// the most a corner is drawn with, past which it is square to the eye.
const (
	RoundExponent = 2
	maxExponent   = 64
)

// Corners is how a rectangle's corners are rounded, in a target's pixels:
// the radius of each, from the top left clockwise, and the Exponent of the
// superellipse they follow, RoundExponent for a circle's arc and 4 for a
// squircle's. The zero value is square corners.
type Corners struct {
	Radii    [4]float64
	Exponent float64
}

// Uniform is every corner rounded by radius along a circle's arc.
func Uniform(radius float64) Corners {
	return Corners{Radii: [4]float64{radius, radius, radius, radius}, Exponent: RoundExponent}
}

// Square reports whether no corner of k is rounded.
func (k Corners) Square() bool {
	for _, r := range k.Radii {
		if r > 0 {
			return false
		}
	}
	return true
}

// Grown is k with d added to every radius that rounds a corner, none
// falling below zero: the corners of an outline d outside k's, or inside
// it when d is negative. A square corner stays square.
func (k Corners) Grown(d float64) Corners {
	for i, r := range k.Radii {
		if r > 0 {
			k.Radii[i] = max(r+d, 0)
		}
	}
	return k
}

// Scaled is k with every radius multiplied by s.
func (k Corners) Scaled(s float64) Corners {
	for i := range k.Radii {
		k.Radii[i] *= s
	}
	return k
}

// Fit is k as a rectangle of half size half can show it: no radius below
// zero or above half the shorter side, where a corner is a semicircle's
// end, and an Exponent the shader can raise to. A radius that is not a
// number is zero.
func (k Corners) Fit(half layout.Size) Corners {
	most := max(min(half.W, half.H), 0)
	for i, r := range k.Radii {
		if !(r > 0) {
			r = 0
		}
		k.Radii[i] = min(r, most)
	}
	if !(k.Exponent > RoundExponent) {
		k.Exponent = RoundExponent
	}
	k.Exponent = min(k.Exponent, maxExponent)
	return k
}

// set fills the radii and exponent of u, a block of a shader that calls
// round_rect_distance, with k as a rectangle of half size half shows it.
func (k Corners) set(u *ggfx.Uniforms, half layout.Size) {
	k = k.Fit(half)
	u.SetSlice("radii", []float32{float32(k.Radii[0]), float32(k.Radii[1]), float32(k.Radii[2]), float32(k.Radii[3])})
	u.Set("exponent", float32(k.Exponent))
}

// Field is a shape for the shader to draw, in pixels. Axis is the unit
// vector the half size's width runs along, which is how a line is placed,
// and Corners rounds the corners. A Stroke is the width of a border drawn
// just inside the outline instead of filling it. Feather is how far the
// edge fades to either side of the outline: zero is the antialiased edge
// of the package's Feather, and more is a shadow's blur.
type Field struct {
	Centre, Axis layout.Point
	Half         layout.Size
	Corners      Corners
	Stroke       float64
	Feather      float64
}

// valid reports whether f has finite numbers and an area.
func (f *Field) valid() bool {
	for _, v := range [...]float64{f.Centre.X, f.Centre.Y, f.Axis.X, f.Axis.Y, f.Half.W, f.Half.H, f.Stroke, f.Feather, f.Corners.Exponent} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
	}
	return f.Half.W > 0 && f.Half.H > 0
}

// reach is how far past its outline f tints a pixel: the edge it fades
// over, and a pixel more for an edge antialiased across one.
func (f *Field) reach() float64 {
	if f.Feather > Feather {
		return f.Feather
	}
	return Feather + 1
}

// Extent is the part of f a target shows, in f's own frame: its centre at
// the origin, x along its Axis. It is f's box grown by as far as its edge
// fades, cut to the target, and false when the target shows none of it, so
// that an offscreen shape needs no quad. A turned shape is cut to the box
// the target's corners reach in its frame, which holds all of the target.
func (f *Field) Extent(target image.Rectangle) (x0, y0, x1, y1 float64, ok bool) {
	if !f.valid() || target.Empty() {
		return 0, 0, 0, 0, false
	}
	reach := f.reach()
	x0, y0, x1, y1 = -f.Half.W-reach, -f.Half.H-reach, f.Half.W+reach, f.Half.H+reach
	if f.Axis.X == 1 && f.Axis.Y == 0 {
		tx0 := float64(target.Min.X) - f.Centre.X
		ty0 := float64(target.Min.Y) - f.Centre.Y
		tx1 := float64(target.Max.X) - f.Centre.X
		ty1 := float64(target.Max.Y) - f.Centre.Y
		x0, y0, x1, y1 = max(x0, tx0), max(y0, ty0), min(x1, tx1), min(y1, ty1)
		return x0, y0, x1, y1, x1 > x0 && y1 > y0
	}
	tx0, ty0, tx1, ty1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, c := range [4]image.Point{target.Min, {X: target.Max.X, Y: target.Min.Y}, {X: target.Min.X, Y: target.Max.Y}, target.Max} {
		x, y := f.local(float64(c.X), float64(c.Y))
		tx0, ty0, tx1, ty1 = min(tx0, x), min(ty0, y), max(tx1, x), max(ty1, y)
	}
	x0, y0, x1, y1 = max(x0, tx0), max(y0, ty0), min(x1, tx1), min(y1, ty1)
	return x0, y0, x1, y1, x1 > x0 && y1 > y0
}

// local is the pixel at x, y in f's frame.
func (f *Field) local(x, y float64) (float64, float64) {
	x, y = x-f.Centre.X, y-f.Centre.Y
	return x*f.Axis.X + y*f.Axis.Y, y*f.Axis.X - x*f.Axis.Y
}

// hollowHole returns the half-size (hx, hy) of the interior rectangle
// guaranteed to have zero stroke coverage for a stroked Field, or (0, 0, false)
// when no worthwhile empty interior exists.
func strokeHole(half layout.Size, corners Corners, stroke, feather float64) (hx, hy float64, ok bool) {
	if !(stroke > 0) {
		return 0, 0, false
	}
	margin := stroke + feather + 1
	maxR := max(corners.Radii[0], corners.Radii[1], corners.Radii[2], corners.Radii[3])
	inset := margin
	if maxR > margin {
		inset += (maxR - margin) * (1 - math.Sqrt2/2)
	}
	hx, hy = math.Floor(half.W-inset), math.Floor(half.H-inset)
	return hx, hy, hx > 0 && hy > 0
}

// minHollowArea is the smallest empty interior area (in px²) worth splitting
// a stroked border into an 8-quad frame instead of 4 solid quadrants.
const minHollowArea = 64

// Shade draws f in col onto dst, over no more of dst than f can reach.
func Shade(dst *ggfx.Image, f Field, col color.Color) {
	tint := Premul(col)
	if tint[3] == 0 {
		return
	}
	x0, y0, x1, y1, ok := f.Extent(dst.Bounds())
	if !ok {
		return
	}
	corners := f.Corners.Fit(f.Half)
	strokeHalf := float32(max(f.Stroke, 0) / 2)
	featherVal := max(f.Feather, Feather)
	feather := float32(featherVal)
	exp := float32(corners.Exponent)
	axisAligned := f.Axis.X == 1 && f.Axis.Y == 0

	// Build a single vertex in f's local frame for quadrant signs (sx, sy).
	makeVertex := func(px, py, sx, sy float64, radius float32) ggfx.Vertex {
		var dx, dy float32
		if axisAligned {
			dx = float32(f.Centre.X + px)
			dy = float32(f.Centre.Y + py)
		} else {
			dx = float32(f.Centre.X + px*f.Axis.X - py*f.Axis.Y)
			dy = float32(f.Centre.Y + px*f.Axis.Y + py*f.Axis.X)
		}
		return ggfx.Vertex{
			DstX: dx, DstY: dy,
			SrcX: exp, SrcY: feather,
			ColorR: tint[0], ColorG: tint[1], ColorB: tint[2], ColorA: tint[3],
			Custom0: float32(sx*px - f.Half.W), Custom1: float32(sy*py - f.Half.H),
			Custom2: radius, Custom3: strokeHalf,
		}
	}

	// The shape is cut in four at its centre, or at the edge of what shows
	// when the centre does not, and each quad measures from its own corner.
	xm, ym := min(max(0, x0), x1), min(max(0, y0), y1)

	// Large stroked borders skip their mathematically empty interior by
	// emitting at most 2 quads per visible quadrant around the hole.
	if hx, hy, hasHole := strokeHole(f.Half, corners, f.Stroke, featherVal); hasHole {
		ix0, iy0 := max(x0, -hx), max(y0, -hy)
		ix1, iy1 := min(x1, hx), min(y1, hy)
		if ix1 > ix0 && iy1 > iy0 && (ix1-ix0)*(iy1-iy0) >= minHollowArea {
			var vs [32]ggfx.Vertex
			nq := 0
			emitQuad := func(qx0, qy0, qx1, qy1, sx, sy float64, radius float32) {
				if qx1 <= qx0 || qy1 <= qy0 {
					return
				}
				base := nq * 4
				vs[base] = makeVertex(qx0, qy0, sx, sy, radius)
				vs[base+1] = makeVertex(qx1, qy0, sx, sy, radius)
				vs[base+2] = makeVertex(qx0, qy1, sx, sy, radius)
				vs[base+3] = makeVertex(qx1, qy1, sx, sy, radius)
				nq++
			}
			// Top-left quadrant [x0, xm] x [y0, ym], hole [ix0, xm] x [iy0, ym]
			if xm > x0 && ym > y0 {
				r := float32(corners.Radii[0])
				emitQuad(x0, y0, xm, iy0, -1, -1, r)
				emitQuad(x0, iy0, ix0, ym, -1, -1, r)
			}
			// Top-right quadrant [xm, x1] x [y0, ym], hole [xm, ix1] x [iy0, ym]
			if x1 > xm && ym > y0 {
				r := float32(corners.Radii[1])
				emitQuad(xm, y0, x1, iy0, 1, -1, r)
				emitQuad(ix1, iy0, x1, ym, 1, -1, r)
			}
			// Bottom-right quadrant [xm, x1] x [ym, y1], hole [xm, ix1] x [ym, iy1]
			if x1 > xm && y1 > ym {
				r := float32(corners.Radii[2])
				emitQuad(xm, iy1, x1, y1, 1, 1, r)
				emitQuad(ix1, ym, x1, iy1, 1, 1, r)
			}
			// Bottom-left quadrant [x0, xm] x [ym, y1], hole [ix0, xm] x [ym, iy1]
			if xm > x0 && y1 > ym {
				r := float32(corners.Radii[3])
				emitQuad(x0, iy1, xm, y1, -1, 1, r)
				emitQuad(x0, ym, ix0, iy1, -1, 1, r)
			}
			if nq > 0 {
				dst.DrawTrianglesShader(vs[:nq*4], quads8Indices[:nq*6], sharedRoundRect(), nil)
			}
			return
		}
	}

	// Uniform-radius shapes share vertices across x = 0 and y = 0: 9 vertices
	// for all four quadrants, 6 for two, or 4 for one clipped quadrant.
	r0 := corners.Radii[0]
	if r0 == corners.Radii[1] && r0 == corners.Radii[2] && r0 == corners.Radii[3] {
		radius := float32(r0)
		var xs [3]float64
		nx := 2
		if xm > x0 && x1 > xm {
			xs, nx = [3]float64{x0, xm, x1}, 3
		} else {
			xs = [3]float64{x0, x1}
		}
		var ys [3]float64
		ny := 2
		if ym > y0 && y1 > ym {
			ys, ny = [3]float64{y0, ym, y1}, 3
		} else {
			ys = [3]float64{y0, y1}
		}
		var vs [9]ggfx.Vertex
		for j := range ny {
			py := ys[j]
			cy := float32(math.Abs(py) - f.Half.H)
			for i := range nx {
				px := xs[i]
				var dx, dy float32
				if axisAligned {
					dx = float32(f.Centre.X + px)
					dy = float32(f.Centre.Y + py)
				} else {
					dx = float32(f.Centre.X + px*f.Axis.X - py*f.Axis.Y)
					dy = float32(f.Centre.Y + px*f.Axis.Y + py*f.Axis.X)
				}
				vs[j*nx+i] = ggfx.Vertex{
					DstX: dx, DstY: dy,
					SrcX: exp, SrcY: feather,
					ColorR: tint[0], ColorG: tint[1], ColorB: tint[2], ColorA: tint[3],
					Custom0: float32(math.Abs(px) - f.Half.W), Custom1: cy,
					Custom2: radius, Custom3: strokeHalf,
				}
			}
		}
		var indices []uint32
		switch {
		case nx == 3 && ny == 3:
			indices = grid3x3Indices[:]
		case nx == 3 && ny == 2:
			indices = grid3x2Indices[:]
		case nx == 2 && ny == 3:
			indices = grid2x3Indices[:]
		default:
			indices = quadIndices[:]
		}
		dst.DrawTrianglesShader(vs[:nx*ny], indices, sharedRoundRect(), nil)
		return
	}

	// Non-uniform corner radii: emit only non-empty visible quadrants.
	var vs [16]ggfx.Vertex
	nq := 0
	for i, quad := range [4]struct{ x0, y0, x1, y1, sx, sy float64 }{
		{x0, y0, xm, ym, -1, -1}, {xm, y0, x1, ym, 1, -1}, {xm, ym, x1, y1, 1, 1}, {x0, ym, xm, y1, -1, 1},
	} {
		if quad.x1 <= quad.x0 || quad.y1 <= quad.y0 {
			continue
		}
		radius := float32(corners.Radii[i])
		base := nq * 4
		vs[base] = makeVertex(quad.x0, quad.y0, quad.sx, quad.sy, radius)
		vs[base+1] = makeVertex(quad.x1, quad.y0, quad.sx, quad.sy, radius)
		vs[base+2] = makeVertex(quad.x0, quad.y1, quad.sx, quad.sy, radius)
		vs[base+3] = makeVertex(quad.x1, quad.y1, quad.sx, quad.sy, radius)
		nq++
	}
	if nq > 0 {
		dst.DrawTrianglesShader(vs[:nq*4], quads8Indices[:nq*6], sharedRoundRect(), nil)
	}
}

// Index tables for quads and shared-vertex grids, as uint32 so draws pass them
// without converting.
var (
	quadIndices    = [...]uint32{0, 1, 2, 1, 3, 2}
	grid3x3Indices = [...]uint32{
		0, 1, 3, 1, 4, 3,
		1, 2, 4, 2, 5, 4,
		3, 4, 6, 4, 7, 6,
		4, 5, 7, 5, 8, 7,
	}
	grid3x2Indices = [...]uint32{
		0, 1, 3, 1, 4, 3,
		1, 2, 4, 2, 5, 4,
	}
	grid2x3Indices = [...]uint32{
		0, 1, 2, 1, 3, 2,
		2, 3, 4, 3, 5, 4,
	}
	quads8Indices = [...]uint32{
		0, 1, 2, 1, 3, 2,
		4, 5, 6, 5, 7, 6,
		8, 9, 10, 9, 11, 10,
		12, 13, 14, 13, 15, 14,
		16, 17, 18, 17, 19, 18,
		20, 21, 22, 21, 23, 22,
		24, 25, 26, 25, 27, 26,
		28, 29, 30, 29, 31, 30,
	}
)

// Premul is col as the premultiplied floats a shader takes.
func Premul(col color.Color) [4]float32 {
	r, g, b, a := col.RGBA()
	return [4]float32{float32(r) / 0xffff, float32(g) / 0xffff, float32(b) / 0xffff, float32(a) / 0xffff}
}

// roundRectMaskSource draws source image 0 through the rounded rectangle
// half_size around center, both relative to the image's own origin, which is
// how ClipRoundRect composites its layer. inset is how far inside the
// rectangle's outline the mask ends: the inner edge of a border that wide,
// which is the same field's level there.
const roundRectMaskSource = cornerDistance + `
struct Uniforms {
	radii: vec4f,
	center: vec2f,
	half_size: vec2f,
	exponent: f32,
	feather: f32,
	inset: f32,
}
@group(1) @binding(0) var<uniform> u: Uniforms;
fn fragment(v: Vertex) -> vec4f {
	let distance = round_rect_distance(v.src_pos - src0_origin() - u.center, u.half_size, u.radii, u.exponent) + u.inset;
	return src0_at(v.src_pos) * (1.0 - smoothstep(-u.feather, u.feather, distance));
}
`

var (
	sharedRoundRectMask   = compile("round rect mask shader", roundRectMaskSource)
	roundRectMaskUniforms = newUniformBlocks(sharedRoundRectMask)
)

// MaskRoundRect draws img onto dst where it lies inset or more inside the
// rounded rectangle centred at centre with half size half and corners
// rounded as corners says, all in dst's pixels: within the rectangle for no
// inset, and within the inner edge of a border inset wide for one. img is
// drawn at its own bounds.
func MaskRoundRect(dst, img *ggfx.Image, centre layout.Point, half layout.Size, corners Corners, inset float64) {
	b := img.Bounds()
	u := roundRectMaskUniforms.get()
	defer roundRectMaskUniforms.put(u)
	u.SetSlice("center", []float32{float32(centre.X - float64(b.Min.X)), float32(centre.Y - float64(b.Min.Y))})
	u.SetSlice("half_size", []float32{float32(half.W), float32(half.H)})
	corners.set(u, half)
	u.Set("feather", float32(Feather))
	u.Set("inset", float32(max(inset, 0)))
	op := &ggfx.DrawRectShaderOptions{Uniforms: u}
	op.Images[0] = img
	op.GeoM.Translate(float64(b.Min.X), float64(b.Min.Y))
	dst.DrawRectShader(b.Dx(), b.Dy(), sharedRoundRectMask(), op)
}

// ellipseMaskSource draws source image 0 through the ellipse with semi-axes
// half_size around center, both relative to the image's own origin, using the
// gradient-normalized signed distance k0*(k0 - 1)/k1 for uniform 1px
// antialiasing around the entire perimeter.
const ellipseMaskSource = `
struct Uniforms {
	center: vec2f,
	half_size: vec2f,
	feather: f32,
}
@group(1) @binding(0) var<uniform> u: Uniforms;
fn fragment(v: Vertex) -> vec4f {
	let p = v.src_pos - src0_origin() - u.center;
	let q = p / u.half_size;
	let k0 = length(q);
	let k1 = length(q / u.half_size);
	var distance = -min(u.half_size.x, u.half_size.y);
	if (k1 > 1e-6) {
		distance = k0 * (k0 - 1.0) / k1;
	}
	return src0_at(v.src_pos) * (1.0 - smoothstep(-u.feather, u.feather, distance));
}
`

var (
	sharedEllipseMask   = compile("ellipse mask shader", ellipseMaskSource)
	ellipseMaskUniforms = newUniformBlocks(sharedEllipseMask)
)

// MaskEllipse draws img onto dst masked to the ellipse centred at centre with
// semi-axes half, all in dst's pixels. img is drawn at its own bounds.
func MaskEllipse(dst, img *ggfx.Image, centre layout.Point, half layout.Size) {
	b := img.Bounds()
	if b.Empty() || !(half.W > 0) || !(half.H > 0) {
		return
	}
	u := ellipseMaskUniforms.get()
	defer ellipseMaskUniforms.put(u)
	center := [2]float32{float32(centre.X - float64(b.Min.X)), float32(centre.Y - float64(b.Min.Y))}
	halfSize := [2]float32{float32(half.W), float32(half.H)}
	u.SetSlice("center", center[:])
	u.SetSlice("half_size", halfSize[:])
	u.Set("feather", float32(Feather))
	op := &ggfx.DrawRectShaderOptions{Uniforms: u}
	op.Images[0] = img
	op.GeoM.Translate(float64(b.Min.X), float64(b.Min.Y))
	dst.DrawRectShader(b.Dx(), b.Dy(), sharedEllipseMask(), op)
}

// roundRectImageSource draws source image 0 cut to a rounded rectangle in
// one pass. custom.xy is the fragment's place relative to the rectangle's
// centre, unturned. The image is filtered here rather than by a mipmap,
// which a shader does not get: bilinear at one texel a pixel or more, and
// shrunk further, the average of a grid of bilinear taps spread over the
// pixel's footprint, up to eight each way.
const roundRectImageSource = cornerDistance + `
struct Uniforms {
	radii: vec4f,
	half_size: vec2f,
	exponent: f32,
	feather: f32,
	pixelated: i32,
}
@group(1) @binding(0) var<uniform> u: Uniforms;
fn bilinear(p: vec2f) -> vec4f {
	let q = clamp(p, src0_origin() + 0.5, src0_origin() + src0_size() - 0.5);
	if (u.pixelated != 0) {
		return src0_at(q);
	}
	let p0 = q - 0.5;
	let p1 = q + 0.5;
	let rate = fract(p1);
	let top = mix(src0_at(p0), src0_at(vec2f(p1.x, p0.y)), rate.x);
	let bottom = mix(src0_at(vec2f(p0.x, p1.y)), src0_at(p1), rate.x);
	return mix(top, bottom, rate.y);
}
fn fragment(v: Vertex) -> vec4f {
	let dx = dpdx(v.src_pos);
	let dy = dpdy(v.src_pos);
	let coverage = 1.0 - smoothstep(-u.feather, u.feather, round_rect_distance(v.custom.xy, u.half_size, u.radii, u.exponent));
	if (coverage <= 0.0) {
		return vec4f(0.0);
	}
	var n = vec2i(1, 1);
	if (u.pixelated == 0) {
		n = vec2i(clamp(ceil(vec2f(length(dx), length(dy))), vec2f(1.0), vec2f(8.0)));
	}
	var sum = vec4f(0.0);
	for (var j = 0; j < n.y; j++) {
		for (var i = 0; i < n.x; i++) {
			let t = (vec2f(f32(i), f32(j)) + 0.5) / vec2f(n) - 0.5;
			sum += bilinear(v.src_pos + t.x * dx + t.y * dy);
		}
	}
	return sum / f32(n.x * n.y) * v.color * coverage;
}
`

var (
	sharedRoundRectImage   = compile("round rect image shader", roundRectImageSource)
	roundRectImageUniforms = newUniformBlocks(sharedRoundRectImage)
)

// RoundRectImage draws img through the quad vs, cut to a rounded rectangle
// with half size half and corners rounded as corners says, in dst's pixels. Each
// vertex carries its place in img as its source, its tint as its colour and
// its offset from the rectangle's centre, unturned, in Custom0 and Custom1.
func RoundRectImage(dst, img *ggfx.Image, vs [4]ggfx.Vertex, half layout.Size, corners Corners, pixelated bool) {
	u := roundRectImageUniforms.get()
	defer roundRectImageUniforms.put(u)
	u.SetSlice("half_size", []float32{float32(half.W), float32(half.H)})
	corners.set(u, half)
	u.Set("feather", float32(Feather))
	u.SetBool("pixelated", pixelated)
	op := &ggfx.DrawTrianglesShaderOptions{Uniforms: u}
	op.Images[0] = img
	dst.DrawTrianglesShader(vs[:], quadIndices[:], sharedRoundRectImage(), op)
}
