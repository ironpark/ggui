package shape

import (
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
