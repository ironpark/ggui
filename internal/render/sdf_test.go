package render

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui/layout"
)

// Bounds decides the quad a distance-field shape is drawn over. It has to
// cover every pixel the shape can tint, including the edge it feathers over
// and a border drawn outside the outline, and nothing the target cannot show.
func TestSDFBoundsCoversTheShapeAndClipsToTheTarget(t *testing.T) {
	target := image.Rect(0, 0, 100, 60)
	for _, tc := range []struct {
		name                  string
		cx, cy, hw, hh, reach float64
		want                  image.Rectangle
		ok                    bool
	}{
		{"inside", 50, 30, 10, 5, 0, image.Rect(40, 25, 60, 35), true},
		{"reach widens the quad", 50, 30, 10, 5, 2, image.Rect(38, 23, 62, 37), true},
		{"a fractional edge rounds outwards", 50.4, 30, 10, 5, 0, image.Rect(40, 25, 61, 35), true},
		{"clipped at the left", 2, 30, 10, 5, 0, image.Rect(0, 25, 12, 35), true},
		{"clipped on every side", 50, 30, 500, 500, 0, target, true},
		{"entirely off the left", -20, 30, 5, 5, 0, image.Rectangle{}, false},
		{"entirely below", 50, 200, 5, 5, 0, image.Rectangle{}, false},
		{"touching the edge covers nothing", -5, 30, 5, 5, 0, image.Rectangle{}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := Bounds(target, tc.cx, tc.cy, tc.hw, tc.hh, tc.reach)
			if ok != tc.ok {
				t.Fatalf("ok = %v, want %v", ok, tc.ok)
			}
			if ok && got != tc.want {
				t.Fatalf("bounds = %v, want %v", got, tc.want)
			}
		})
	}
}

// A clip paints into a sub-image, whose bounds do not start at the origin.
// The quad has to stay inside them, or the shape would spill past the clip.
func TestSDFBoundsStaysInsideAClip(t *testing.T) {
	clip := image.Rect(20, 10, 60, 40)
	got, ok := Bounds(clip, 30, 20, 100, 100, 3)
	if !ok || got != clip {
		t.Fatalf("bounds = %v (%v), want the clip %v", got, ok, clip)
	}
	if _, ok := Bounds(clip, 5, 20, 5, 5, 0); ok {
		t.Fatal("a shape left of the clip was given a quad")
	}
}

// BUG-37: Square-corner gradient rects snap with Floor(v+0.5) so adjacent
// tiles at fractional scales share exact pixel boundaries without 1px overlap.
func TestSnappedRectBoundsTilesWithoutOverlap(t *testing.T) {
	target := image.Rect(-100, -100, 500, 500)
	for _, scale := range []float64{1, 1.25, 1.5, 1.75, 2} {
		edges := []float64{-10, -1, 0, 1, 10, 25.5, 40, 100}
		var prevMaxX, prevMaxY int
		for i := 0; i+1 < len(edges); i++ {
			x0, x1 := edges[i]*scale, edges[i+1]*scale
			y0, y1 := edges[i]*scale, edges[i+1]*scale
			b, ok := snappedRectBounds(target, (x0+x1)/2, (y0+y1)/2, (x1-x0)/2, (y1-y0)/2)
			if !ok {
				t.Fatalf("scale %g seg %d: snappedRectBounds failed", scale, i)
			}
			if b.Dx() < 1 || b.Dy() < 1 {
				t.Fatalf("scale %g seg %d: bounds %v too thin", scale, i, b)
			}
			if i > 0 && (b.Min.X != prevMaxX || b.Min.Y != prevMaxY) {
				t.Fatalf("scale %g seam/overlap between %d and %d: prevMax=(%d,%d), nextMin=(%d,%d)",
					scale, i-1, i, prevMaxX, prevMaxY, b.Min.X, b.Min.Y)
			}
			prevMaxX, prevMaxY = b.Max.X, b.Max.Y
		}
	}
	// Sub-pixel hairline stays 1px wide; huge coordinates clamp cleanly; NaN/Inf rejected.
	if b, ok := snappedRectBounds(target, 10.4, 20.4, 0.1, 0.1); !ok || b.Dx() != 1 || b.Dy() != 1 {
		t.Fatalf("hairline bounds = %v (%v), want 1x1", b, ok)
	}
	if b, ok := snappedRectBounds(target, 0, 0, 1e20, 1e20); !ok || b != target {
		t.Fatalf("huge bounds = %v (%v), want %v", b, ok, target)
	}
	for _, bad := range [][4]float64{
		{math.NaN(), 0, 10, 10},
		{0, 0, math.NaN(), 10},
		{0, 0, 0, 10},
		{0, 0, -5, 10},
		{math.Inf(1), 0, 10, 10},
	} {
		if _, ok := snappedRectBounds(target, bad[0], bad[1], bad[2], bad[3]); ok {
			t.Fatalf("snappedRectBounds(%v) unexpectedly succeeded", bad)
		}
	}
}

// PERF-9: Identity Axis == (1,0) fast path in Extent matches general projection.
func TestFieldExtentAxisAlignedMatchesGeneral(t *testing.T) {
	f := Field{
		Centre: layout.Pt(50, 40),
		Axis:   layout.Pt(1, 0),
		Half:   layout.Sz(30, 20),
	}
	for _, target := range []image.Rectangle{
		image.Rect(0, 0, 200, 200),
		image.Rect(35, 30, 100, 80),
		image.Rect(60, 45, 70, 55),
		image.Rect(200, 200, 300, 300),
	} {
		ax0, ay0, ax1, ay1, aok := f.Extent(target)
		// Compute via the 4-corner local projection directly.
		reach := f.reach()
		gx0, gy0, gx1, gy1 := -f.Half.W-reach, -f.Half.H-reach, f.Half.W+reach, f.Half.H+reach
		tx0, ty0, tx1, ty1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
		for _, c := range [4]image.Point{target.Min, {X: target.Max.X, Y: target.Min.Y}, {X: target.Min.X, Y: target.Max.Y}, target.Max} {
			x, y := f.local(float64(c.X), float64(c.Y))
			tx0, ty0, tx1, ty1 = min(tx0, x), min(ty0, y), max(tx1, x), max(ty1, y)
		}
		gx0, gy0, gx1, gy1 = max(gx0, tx0), max(gy0, ty0), min(gx1, tx1), min(gy1, ty1)
		gok := gx1 > gx0 && gy1 > gy0
		if aok != gok || (aok && (ax0 != gx0 || ay0 != gy0 || ax1 != gx1 || ay1 != gy1)) {
			t.Fatalf("target %v: fast=(%v,%v,%v,%v,%v) vs general=(%v,%v,%v,%v,%v)",
				target, ax0, ay0, ax1, ay1, aok, gx0, gy0, gx1, gy1, gok)
		}
	}
}

// cpuCornerDistance mirrors corner_distance in sdf.go for numerical verification.
func cpuCornerDistance(bx, by, radius, exponent float64) float64 {
	qx, qy := bx+radius, by+radius
	inner := min(max(qx, qy), 0) - radius
	mx, my := max(qx, 0), max(qy, 0)
	if exponent <= 2 || radius <= 0 {
		return math.Hypot(mx, my) + inner
	}
	far := max(mx, my)
	if far <= 0 {
		return inner
	}
	ux, uy := mx/far, my/far
	sum := math.Pow(ux, exponent) + math.Pow(uy, exponent)
	slope := math.Hypot(math.Pow(ux, exponent-1), math.Pow(uy, exponent-1)) / math.Pow(sum, (exponent-1)/exponent)
	return max((far*math.Pow(sum, 1/exponent)-radius)/slope, far-radius)
}

// PERF-9: Every point inside strokeHole's excluded interior must have strictly
// zero stroke coverage across round, squircle, superellipse, uniform, and
// non-uniform corners.
func TestStrokeHoleInteriorGuaranteedZeroCoverage(t *testing.T) {
	cases := []struct {
		name    string
		half    layout.Size
		corners Corners
		stroke  float64
		feather float64
	}{
		{"panel round", layout.Sz(400, 300), Uniform(16), 2, Feather},
		{"panel squircle", layout.Sz(400, 300), Corners{Radii: [4]float64{24, 24, 24, 24}, Exponent: 4}, 4, Feather},
		{"circle", layout.Sz(100, 100), Uniform(100), 6, Feather},
		{"squircle circle", layout.Sz(100, 100), Corners{Radii: [4]float64{100, 100, 100, 100}, Exponent: 4}, 6, Feather},
		{"superellipse 64", layout.Sz(120, 80), Corners{Radii: [4]float64{40, 20, 60, 0}, Exponent: 64}, 3, Feather},
		{"pill", layout.Sz(100, 30), Uniform(30), 2, Feather},
		{"blurred stroke", layout.Sz(200, 200), Uniform(20), 4, 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := tc.corners.Fit(tc.half)
			hx, hy, ok := strokeHole(tc.half, c, tc.stroke, tc.feather)
			if !ok {
				t.Fatalf("expected non-empty strokeHole")
			}
			// Sample corners and perimeter of [-hx, hx] x [-hy, hy] for every corner radius.
			halfStroke := tc.stroke / 2
			for _, r := range c.Radii {
				for i := 0; i <= 10; i++ {
					px := hx * float64(i) / 10
					for j := 0; j <= 10; j++ {
						py := hy * float64(j) / 10
						d := cpuCornerDistance(px-tc.half.W, py-tc.half.H, r, c.Exponent)
						ds := math.Abs(d+halfStroke) - halfStroke
						if ds < tc.feather {
							t.Fatalf("point (%v,%v) inside hole (%v,%v) has stroke distance %v < feather %v (r=%v exp=%v)",
								px, py, hx, hy, ds, tc.feather, r, c.Exponent)
						}
					}
				}
			}
		})
	}
}

func TestShadeAndMaskEllipseExerciseAllPaths(t *testing.T) {
	img := ggfx.NewImage(200, 200)
	defer img.Deallocate()
	src := ggfx.NewImage(100, 60)
	defer src.Deallocate()
	src.Fill(color.White)

	// Uniform filled, clipped to 2 quads, clipped to 1 quad.
	Shade(img, Field{Centre: layout.Pt(100, 100), Axis: layout.Pt(1, 0), Half: layout.Sz(40, 30), Corners: Uniform(10)}, color.White)
	Shade(img, Field{Centre: layout.Pt(195, 100), Axis: layout.Pt(1, 0), Half: layout.Sz(40, 30), Corners: Uniform(10)}, color.White)
	Shade(img, Field{Centre: layout.Pt(195, 195), Axis: layout.Pt(1, 0), Half: layout.Sz(40, 30), Corners: Uniform(10)}, color.White)
	// Large hollow stroked borders (uniform & non-uniform, full & clipped).
	Shade(img, Field{Centre: layout.Pt(100, 100), Axis: layout.Pt(1, 0), Half: layout.Sz(80, 70), Corners: Uniform(12), Stroke: 2}, color.White)
	Shade(img, Field{Centre: layout.Pt(100, 100), Axis: layout.Pt(1, 0), Half: layout.Sz(80, 70), Corners: Corners{Radii: [4]float64{16, 4, 12, 0}, Exponent: 4}, Stroke: 3}, color.White)
	Shade(img, Field{Centre: layout.Pt(180, 180), Axis: layout.Pt(1, 0), Half: layout.Sz(80, 70), Corners: Uniform(12), Stroke: 2}, color.White)
	// Non-uniform filled & rotated line.
	Shade(img, Field{Centre: layout.Pt(100, 100), Axis: layout.Pt(1, 0), Half: layout.Sz(30, 20), Corners: Corners{Radii: [4]float64{8, 0, 12, 4}, Exponent: 2}}, color.White)
	Shade(img, Field{Centre: layout.Pt(100, 100), Axis: layout.Pt(math.Sqrt2/2, math.Sqrt2/2), Half: layout.Sz(30, 2)}, color.White)
	// MaskEllipse valid and degenerate.
	MaskEllipse(img, src, layout.Pt(50, 30), layout.Sz(50, 30))
	MaskEllipse(img, src, layout.Pt(50, 30), layout.Sz(0, 30))
	// FillGradientRoundRect square & rounded.
	g := Gradient{
		Kind:      Linear,
		Start:     layout.Pt(0, 0),
		End:       layout.Pt(100, 0),
		StopCount: 2,
	}
	g.Stops[0] = Stop{Offset: 0, Color: [4]float32{1, 0, 0, 1}}
	g.Stops[1] = Stop{Offset: 1, Color: [4]float32{0, 0, 1, 1}}
	FillGradientRoundRect(img, &g, layout.Pt(50.3, 50.3), layout.Sz(20, 20), Corners{})
	FillGradientRoundRect(img, &g, layout.Pt(50.3, 50.3), layout.Sz(20, 20), Uniform(8))
}

func BenchmarkShade(b *testing.B) {
	img := ggfx.NewImage(800, 600)
	defer img.Deallocate()
	b.Run("uniform_fill", func(b *testing.B) {
		f := Field{Centre: layout.Pt(400, 300), Axis: layout.Pt(1, 0), Half: layout.Sz(120, 80), Corners: Uniform(12)}
		b.ReportAllocs()
		for b.Loop() {
			Shade(img, f, color.White)
		}
	})
	b.Run("large_stroke_hollow", func(b *testing.B) {
		f := Field{Centre: layout.Pt(400, 300), Axis: layout.Pt(1, 0), Half: layout.Sz(380, 280), Corners: Uniform(16), Stroke: 2}
		b.ReportAllocs()
		for b.Loop() {
			Shade(img, f, color.White)
		}
	})
}
