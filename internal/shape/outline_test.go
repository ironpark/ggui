package shape

import (
	"math"
	"testing"

	"github.com/ironpark/ggui/layout"
)

func TestOutlineContainsByTheNonzeroRule(t *testing.T) {
	t.Parallel()
	var o Outline
	// A square with a square hole wound the other way.
	for _, sub := range [][]Point{
		{layout.Pt(0, 0), layout.Pt(10, 0), layout.Pt(10, 10), layout.Pt(0, 10)},
		{layout.Pt(3, 3), layout.Pt(3, 7), layout.Pt(7, 7), layout.Pt(7, 3)},
	} {
		o.MoveTo(sub[0])
		for _, p := range sub[1:] {
			o.LineTo(p)
		}
		o.Close()
	}
	if !o.Contains(layout.Pt(1, 1)) || o.Contains(layout.Pt(5, 5)) || o.Contains(layout.Pt(11, 5)) {
		t.Fatal("want the ring filled and the hole empty")
	}
	if b := o.Bounds(); b != layout.Rct(layout.Pt(0, 0), layout.Sz(10, 10)) {
		t.Fatalf("bounds %v", b)
	}
	var curve Outline
	curve.MoveTo(layout.Pt(0, 0))
	curve.CubicTo(layout.Pt(0, 20), layout.Pt(20, 20), layout.Pt(20, 0))
	if !curve.Contains(layout.Pt(10, 10)) || curve.Contains(layout.Pt(10, 16)) {
		t.Fatal("a cubic curve is not followed")
	}
	if got := len(curve.Polygons()[0]); got != CurveSteps+1 {
		t.Fatalf("a curve flattened into %d points, want %d", got, CurveSteps+1)
	}
	var empty Outline
	if empty.Contains(layout.Pt(0, 0)) || empty.Bounds() != (Rect{}) {
		t.Fatal("an empty outline holds something")
	}
}

// benchOutline is a rounded rectangle of four lines and four curves.
func benchOutline() *Outline {
	var o Outline
	o.MoveTo(layout.Pt(10, 0))
	o.LineTo(layout.Pt(190, 0))
	o.QuadTo(layout.Pt(200, 0), layout.Pt(200, 10))
	o.LineTo(layout.Pt(200, 90))
	o.QuadTo(layout.Pt(200, 100), layout.Pt(190, 100))
	o.LineTo(layout.Pt(10, 100))
	o.QuadTo(layout.Pt(0, 100), layout.Pt(0, 90))
	o.LineTo(layout.Pt(0, 10))
	o.QuadTo(layout.Pt(0, 0), layout.Pt(10, 0))
	o.Close()
	return &o
}

var sinkBool bool

// BenchmarkOutlineContains hit tests a flattened outline, as a pointer
// moving over a clipped or shaped widget does each frame.
func BenchmarkOutlineContains(b *testing.B) {
	o := benchOutline()
	o.Polygons()
	i := 0
	for b.Loop() {
		sinkBool = o.Contains(layout.Pt(float64(i%220)-10, float64(i%120)-10))
		i += 7
	}
}

func BenchmarkOutlineContainsOutside(b *testing.B) {
	o := benchOutline()
	o.Polygons()
	i := 0
	for b.Loop() {
		sinkBool = o.Contains(layout.Pt(float64(300+i%200), float64(200+i%100)))
		i += 7
	}
}

// BenchmarkOutlinePolygons flattens an outline again after a change.
func BenchmarkOutlinePolygons(b *testing.B) {
	o := benchOutline()
	b.ReportAllocs()
	for b.Loop() {
		o.stale = true
		o.Polygons()
	}
}

func TestOutlineBernsteinLUTMatchesFormula(t *testing.T) {
	t.Parallel()
	const tol = 1e-12
	p0, c1, c2, end := layout.Pt(1.5, -2.0), layout.Pt(10.0, 25.0), layout.Pt(30.0, -5.0), layout.Pt(40.0, 12.0)

	var quad Outline
	quad.MoveTo(p0)
	quad.QuadTo(c1, end)
	qPoly := quad.Polygons()[0]
	if len(qPoly) != CurveSteps+1 {
		t.Fatalf("quad len = %d, want %d", len(qPoly), CurveSteps+1)
	}
	for i := 1; i <= CurveSteps; i++ {
		tt := float64(i) / CurveSteps
		u := 1 - tt
		wx := u*u*p0.X + 2*u*tt*c1.X + tt*tt*end.X
		wy := u*u*p0.Y + 2*u*tt*c1.Y + tt*tt*end.Y
		if math.Abs(qPoly[i].X-wx) > tol || math.Abs(qPoly[i].Y-wy) > tol {
			t.Fatalf("quad step %d = %v, want (%v, %v)", i, qPoly[i], wx, wy)
		}
	}
	if qPoly[CurveSteps] != end {
		t.Fatalf("quad endpoint = %v, want %v", qPoly[CurveSteps], end)
	}

	var cubic Outline
	cubic.MoveTo(p0)
	cubic.CubicTo(c1, c2, end)
	cPoly := cubic.Polygons()[0]
	if len(cPoly) != CurveSteps+1 {
		t.Fatalf("cubic len = %d, want %d", len(cPoly), CurveSteps+1)
	}
	for i := 1; i <= CurveSteps; i++ {
		tt := float64(i) / CurveSteps
		u := 1 - tt
		wx := u*u*u*p0.X + 3*u*u*tt*c1.X + 3*u*tt*tt*c2.X + tt*tt*tt*end.X
		wy := u*u*u*p0.Y + 3*u*u*tt*c1.Y + 3*u*tt*tt*c2.Y + tt*tt*tt*end.Y
		if math.Abs(cPoly[i].X-wx) > tol || math.Abs(cPoly[i].Y-wy) > tol {
			t.Fatalf("cubic step %d = %v, want (%v, %v)", i, cPoly[i], wx, wy)
		}
	}
	if cPoly[CurveSteps] != end {
		t.Fatalf("cubic endpoint = %v, want %v", cPoly[CurveSteps], end)
	}
}

func TestOutlineBoundsZeroAllocAndMatchesPolygons(t *testing.T) {
	cases := []struct {
		name  string
		build func(*Outline)
	}{
		{"empty", func(*Outline) {}},
		{"single move", func(o *Outline) { o.MoveTo(layout.Pt(10, 20)) }},
		{"line without move", func(o *Outline) { o.LineTo(layout.Pt(15, 25)) }},
		{"close then line", func(o *Outline) {
			o.MoveTo(layout.Pt(5, 5))
			o.LineTo(layout.Pt(10, 5))
			o.Close()
			o.LineTo(layout.Pt(20, 30))
		}},
		{"quad and cubic", func(o *Outline) {
			o.MoveTo(layout.Pt(10, 0))
			o.LineTo(layout.Pt(190, 0))
			o.QuadTo(layout.Pt(220, -15), layout.Pt(200, 10))
			o.LineTo(layout.Pt(200, 90))
			o.CubicTo(layout.Pt(210, 120), layout.Pt(-10, 130), layout.Pt(0, 90))
			o.Close()
		}},
		{"convex hull inner curve", func(o *Outline) {
			o.MoveTo(layout.Pt(0, 0))
			o.LineTo(layout.Pt(100, 0))
			o.LineTo(layout.Pt(100, 100))
			o.LineTo(layout.Pt(0, 100))
			o.Close()
			o.MoveTo(layout.Pt(20, 20))
			o.QuadTo(layout.Pt(50, 80), layout.Pt(80, 20))
			o.CubicTo(layout.Pt(70, 40), layout.Pt(30, 60), layout.Pt(20, 20))
			o.Close()
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var a, b Outline
			tc.build(&a)
			tc.build(&b)
			got := a.Bounds()
			if a.flat != nil {
				t.Fatalf("Bounds() unexpectedly allocated flat polygons")
			}
			// Flattening b produces reference bounds via Polygons().
			b.Polygons()
			if got != b.bounds {
				t.Fatalf("Bounds() = %+v, Polygons() bounds = %+v", got, b.bounds)
			}
			// Calling Polygons() on a after Bounds() must still build polygons.
			polysA := a.Polygons()
			polysB := b.Polygons()
			if len(polysA) != len(polysB) {
				t.Fatalf("Polygons() len = %d, want %d", len(polysA), len(polysB))
			}
		})
	}

	// Verify Bounds() performs zero allocations even when recomputing from ops.
	o := benchOutline()
	allocs := testing.AllocsPerRun(100, func() {
		o.boundsStale = true
		_ = o.Bounds()
	})
	if allocs != 0 {
		t.Fatalf("Outline.Bounds() allocated %v times, want 0", allocs)
	}

	// Contains() on a point outside bounds must also avoid flattening.
	var fresh Outline
	fresh.MoveTo(layout.Pt(10, 10))
	fresh.LineTo(layout.Pt(50, 10))
	fresh.LineTo(layout.Pt(50, 50))
	fresh.Close()
	if fresh.Contains(layout.Pt(200, 200)) {
		t.Fatal("outside point reported inside")
	}
	if fresh.flat != nil {
		t.Fatal("Contains() on outside point unexpectedly flattened polygons")
	}
}

func BenchmarkOutlineBounds(b *testing.B) {
	o := benchOutline()
	b.ReportAllocs()
	var sink Rect
	for b.Loop() {
		o.boundsStale = true
		sink = o.Bounds()
	}
	if sink.Empty() {
		b.Fatal("empty bounds")
	}
}
