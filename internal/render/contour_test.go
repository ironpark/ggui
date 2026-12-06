package render

import (
	"math"
	"testing"

	"github.com/ironpark/ggui/layout"
)

// outline is the outline of a rectangle of half size half about the origin
// with corners k, from the definition of the superellipse a corner
// follows, as a polyline too fine to tell from it.
func outline(k Corners, half layout.Size) []layout.Point {
	var pts []layout.Point
	for i, sign := range [4][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		r := k.Radii[i]
		ox, oy := sign[0]*(half.W-r), sign[1]*(half.H-r)
		const steps = 4000
		for s := range steps + 1 {
			// Each corner from its vertical edge to its horizontal one;
			// the order the corners join in does not matter to a distance.
			sin, cos := math.Sincos(float64(s) / steps * math.Pi / 2)
			pts = append(pts, layout.Pt(ox+sign[0]*r*math.Pow(cos, 2/k.Exponent), oy+sign[1]*r*math.Pow(sin, 2/k.Exponent)))
		}
	}
	return pts
}

// distanceTo is how far p is from the nearest of the corner curves in
// line, 4001 points to a corner, and of the straight edges of a rectangle
// of half size half.
func distanceTo(line []layout.Point, half layout.Size, p layout.Point) float64 {
	best := min(half.W-math.Abs(p.X), half.H-math.Abs(p.Y))
	for i := 0; i+1 < len(line); i++ {
		if (i+1)%4001 == 0 {
			continue // from one corner's curve to the next's
		}
		a, b := line[i], line[i+1]
		dx, dy := b.X-a.X, b.Y-a.Y
		t := 0.0
		if l := dx*dx + dy*dy; l > 0 {
			t = max(0, min(1, ((p.X-a.X)*dx+(p.Y-a.Y)*dy)/l))
		}
		best = min(best, math.Hypot(a.X+t*dx-p.X, a.Y+t*dy-p.Y))
	}
	return best
}

// A contour runs its depth inside the outline all the way round: along the
// straight edges, round a circle's arc and round a squircle's, where no
// offset has a formula and the line is the field's level set instead. Its
// chords stay that close too, so that a stroke along it is the curve's.
func TestAContourRunsItsDepthInsideTheOutline(t *testing.T) {
	t.Parallel()
	half := layout.Sz(90, 60)
	for _, k := range []Corners{
		Uniform(16),
		{Radii: [4]float64{40, 6, 24, 0}, Exponent: RoundExponent},
		{Radii: [4]float64{16, 16, 16, 16}, Exponent: 4},
		{Radii: [4]float64{40, 6, 24, 0}, Exponent: 4},
		{Radii: [4]float64{60, 60, 60, 60}, Exponent: 4}, // a pill's ends
	} {
		edge := outline(k, half)
		for _, depth := range []float64{0, 0.5, 1.5} {
			pts := k.Contour(nil, layout.Pt(0, 0), half, depth)
			// The outline is its own level set; a level set beside it is
			// off the true offset by the square of its depth over the
			// radius of the bend, far below a pixel for a border's depth.
			const tolerance = 0.05
			area := 0.0
			for i, a := range pts {
				b := pts[(i+1)%len(pts)]
				area += a.X*b.Y - b.X*a.Y
				for _, p := range []layout.Point{a, layout.Pt((a.X+b.X)/2, (a.Y+b.Y)/2)} {
					if math.Abs(p.X) > half.W || math.Abs(p.Y) > half.H {
						t.Fatalf("%+v at depth %v: %v is outside the rectangle", k, depth, p)
					}
					if got := distanceTo(edge, half, p); math.Abs(got-depth) > tolerance {
						t.Fatalf("%+v at depth %v: the line at %v is %.3f from the outline", k, depth, p, got)
					}
				}
			}
			// Clockwise on screen, where y points down, and from the top edge.
			if area <= 0 {
				t.Fatalf("%+v at depth %v: the line goes round the wrong way", k, depth)
			}
			if first := pts[0]; first.Y != -half.H+depth || first.X < 0 {
				t.Fatalf("%+v at depth %v: the line starts at %v, want the right of the top edge", k, depth, first)
			}
		}
	}
}

// A corner whose radius the depth reaches is square in the line, as the
// inner edge of a border wider than the radius is; the others stay round.
func TestAContourSquaresACornerItsDepthReaches(t *testing.T) {
	t.Parallel()
	half := layout.Sz(50, 40)
	pts := Corners{Radii: [4]float64{3, 20, 0, 5}, Exponent: 4}.Contour(nil, layout.Pt(100, 100), half, 5)
	has := func(x, y float64) bool {
		for _, p := range pts {
			if math.Hypot(p.X-x, p.Y-y) < 1e-9 {
				return true
			}
		}
		return false
	}
	// The top left, 3; the bottom right, square; and the bottom left, 5,
	// which the depth just reaches.
	for _, corner := range [][2]float64{{55, 65}, {145, 135}, {55, 135}} {
		if !has(corner[0], corner[1]) {
			t.Fatalf("the line has no corner at %v: %v", corner, pts)
		}
	}
	if has(145, 65) {
		t.Fatal("the top right corner, of radius 20, is square in a line 5 deep")
	}
}
