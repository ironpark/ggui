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
	stroke, feather := float32(max(f.Stroke, 0)/2), float32(max(f.Feather, Feather))
	// The shape is cut in four at its centre, or at the edge of what shows
	// when the centre does not, and each quad measures from its own corner.
	xm, ym := min(max(0, x0), x1), min(max(0, y0), y1)
	var vs [16]ggfx.Vertex
	for i, quad := range [4]struct{ x0, y0, x1, y1, sx, sy float64 }{
		{x0, y0, xm, ym, -1, -1}, {xm, y0, x1, ym, 1, -1}, {xm, ym, x1, y1, 1, 1}, {x0, ym, xm, y1, -1, 1},
	} {
		radius := float32(corners.Radii[i])
		for j, p := range [4][2]float64{{quad.x0, quad.y0}, {quad.x1, quad.y0}, {quad.x0, quad.y1}, {quad.x1, quad.y1}} {
			vs[i*4+j] = ggfx.Vertex{
				DstX:   float32(f.Centre.X + p[0]*f.Axis.X - p[1]*f.Axis.Y),
				DstY:   float32(f.Centre.Y + p[0]*f.Axis.Y + p[1]*f.Axis.X),
				SrcX:   float32(corners.Exponent),
				SrcY:   feather,
				ColorR: tint[0], ColorG: tint[1], ColorB: tint[2], ColorA: tint[3],
				Custom0: float32(quad.sx*p[0] - f.Half.W), Custom1: float32(quad.sy*p[1] - f.Half.H),
				Custom2: radius, Custom3: stroke,
			}
		}
	}
	dst.DrawTrianglesShader(vs[:], shapeIndices[:], sharedRoundRect(), nil)
}

// quadIndices are the two triangles of a quad whose corners run top left,
// top right, bottom left, bottom right, as uint32, which a draw takes
// without converting. shapeIndices are those of the four quads of a shape.
var (
	quadIndices  = [...]uint32{0, 1, 2, 1, 3, 2}
	shapeIndices = [...]uint32{0, 1, 2, 1, 3, 2, 4, 5, 6, 5, 7, 6, 8, 9, 10, 9, 11, 10, 12, 13, 14, 13, 15, 14}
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
	op := &ggfx.DrawRectShaderOptions{UniformBlock: u}
	op.Images[0] = img
	op.GeoM.Translate(float64(b.Min.X), float64(b.Min.Y))
	dst.DrawRectShader(b.Dx(), b.Dy(), sharedRoundRectMask(), op)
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
	op := &ggfx.DrawTrianglesShaderOptions{UniformBlock: u}
	op.Images[0] = img
	dst.DrawTrianglesShader(vs[:], quadIndices[:], sharedRoundRectImage(), op)
}
