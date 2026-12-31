package render

import (
	"image/color"
	"math"

	"github.com/ggstaxx/ggfx"
)

// MaxDilateRadius is the maximum Euclidean dilation radius (in pixels) a
// single DilateMask pass performs. Wider outlines chain multiple passes via
// Minkowski addition of discs: B(0, r1) + B(0, r2) = B(0, r1 + r2).
const MaxDilateRadius = 8.0

// dilateSource expands the alpha silhouette of src0 by a circular disc of
// radius u.radius pixels with subpixel anti-aliasing (reach = radius + 1.0)
// and tints the result with premultiplied u.color. Samples outside src0's
// sub-image bounds return 0 so pooled backing textures never bleed.
const dilateSource = `
struct Uniforms {
	color: vec4f,
	radius: f32,
	steps: i32,
}
@group(1) @binding(0) var<uniform> u: Uniforms;

fn mask_at(p: vec2f) -> f32 {
	let lo = src0_origin();
	let hi = lo + src0_size();
	if (p.x < lo.x || p.y < lo.y || p.x >= hi.x || p.y >= hi.y) {
		return 0.0;
	}
	return src0_at(p).a;
}

fn fragment(v: Vertex) -> vec4f {
	let reach = u.radius + 1.0;
	let reach2 = reach * reach;
	var best = 0.0;
	for (var dy = -u.steps; dy <= u.steps; dy++) {
		let fy = f32(dy);
		let y2 = fy * fy;
		if (y2 >= reach2) {
			continue;
		}
		for (var dx = -u.steps; dx <= u.steps; dx++) {
			let fx = f32(dx);
			let d2 = fx * fx + y2;
			if (d2 >= reach2) {
				continue;
			}
			let w = clamp(reach - sqrt(d2), 0.0, 1.0);
			let a = mask_at(v.src_pos + vec2f(fx, fy)) * w;
			if (a > best) {
				best = a;
			}
		}
	}
	if (best <= 0.0) {
		return vec4f(0.0);
	}
	return u.color * best;
}
`

var (
	sharedDilate   = compile("dilate shader", dilateSource)
	dilateUniforms = newUniformBlocks(sharedDilate)
)

// DilateMask draws src's alpha silhouette dilated by radius pixels (clamped to
// [0, MaxDilateRadius]) and tinted with c onto dst at src's bounds origin.
func DilateMask(dst, src *ggfx.Image, radius float64, c color.Color, blend ggfx.Blend) {
	if dst == nil || src == nil || c == nil || math.IsNaN(radius) || math.IsInf(radius, 0) {
		return
	}
	b := src.Bounds()
	if b.Empty() {
		return
	}
	r := min(max(radius, 0), MaxDilateRadius)
	u := dilateUniforms.get()
	defer dilateUniforms.put(u)
	col := Premul(c)
	u.SetSlice("color", col[:])
	u.Set("radius", float32(r))
	u.Set("steps", int32(math.Ceil(r)))
	op := &ggfx.DrawRectShaderOptions{Uniforms: u, Blend: blend}
	op.Images[0] = src
	op.GeoM.Translate(float64(b.Min.X), float64(b.Min.Y))
	dst.DrawRectShader(b.Dx(), b.Dy(), sharedDilate(), op)
}
