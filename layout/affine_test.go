package layout

import (
	"math"
	"testing"
)

func nearPt(a, b Point) bool { return math.Abs(a.X-b.X) < 1e-9 && math.Abs(a.Y-b.Y) < 1e-9 }

func TestAffineComposesAndInverts(t *testing.T) {
	t.Parallel()
	if !(Affine{}).IsIdentity() || !nearPt(Affine{}.Apply(Pt(3, 4)), Pt(3, 4)) {
		t.Fatal("zero Affine is not the identity")
	}
	turn := Affine{}.Rotate(math.Pi / 2)
	if got := turn.Apply(Pt(1, 0)); !nearPt(got, Pt(0, 1)) {
		t.Fatalf("a quarter turn takes (1, 0) to %v; want (0, 1), clockwise on screen", got)
	}
	m := Affine{}.Scale(2, 3).Translate(10, 0)
	if got := m.Apply(Pt(1, 1)); !nearPt(got, Pt(12, 3)) {
		t.Fatalf("scale then move gives %v; want (12, 3)", got)
	}
	inv, ok := m.Rotate(0.3).Skew(0.2, 0).Invert()
	if !ok {
		t.Fatal("an invertible transform has no inverse")
	}
	p := Pt(5, -7)
	if got := inv.Apply(m.Rotate(0.3).Skew(0.2, 0).Apply(p)); math.Abs(got.X-p.X) > 1e-9 || math.Abs(got.Y-p.Y) > 1e-9 {
		t.Fatalf("inverse round trip gives %v; want %v", got, p)
	}
	if _, ok := (Affine{}).Scale(0, 1).Invert(); ok {
		t.Fatal("a zero scale has an inverse")
	}
	about := Affine{}.Scale(2, 2).About(Pt(10, 10))
	if got := about.Apply(Pt(10, 10)); !nearPt(got, Pt(10, 10)) {
		t.Fatalf("About moved its own centre to %v", got)
	}
	b := turn.Bounds(Rct(Pt(0, 0), Sz(10, 4)))
	if !nearPt(b.Origin, Pt(-4, 0)) || math.Abs(b.Size.W-4) > 1e-9 || math.Abs(b.Size.H-10) > 1e-9 {
		t.Fatalf("turned bounds %v; want (-4,0) 4x10", b)
	}
}

func BenchmarkAffineThenApply(b *testing.B) {
	m := Affine{}.Scale(2, 2).Rotate(0.3)
	p := Pt(3, 4)
	for b.Loop() {
		p = m.Then(Affine{}.Translate(1, 0)).Apply(p)
		if p.X > 1e6 {
			p = Pt(3, 4)
		}
	}
}

// Bounds runs for every region registered under a transform: it must
// allocate nothing.
func TestAffineBoundsAllocatesNothing(t *testing.T) {
	m := Affine{}.Rotate(0.3).Scale(2, 1)
	r := Rct(Pt(1, 2), Sz(10, 4))
	var b Rect
	if n := testing.AllocsPerRun(100, func() { b = m.Bounds(r) }); n != 0 {
		t.Fatalf("Bounds allocates %v times", n)
	}
	want := PointBounds(func(yield func(Point) bool) {
		for _, p := range []Point{r.Origin, {X: 11, Y: 2}, {X: 1, Y: 6}, {X: 11, Y: 6}} {
			if !yield(m.Apply(p)) {
				return
			}
		}
	})
	if !nearPt(b.Origin, want.Origin) || math.Abs(b.Size.W-want.Size.W) > 1e-9 || math.Abs(b.Size.H-want.Size.H) > 1e-9 {
		t.Fatalf("Bounds %v; PointBounds of its corners %v", b, want)
	}
}

// BUG-25: Affine.Invert must reject subnormal determinants / non-finite results.
func TestAffineInvertRejectsNonFinite(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		m    Affine
	}{
		{"subnormal scale", Affine{}.Scale(1e-309, 1)},
		{"overflowing inverse translation", Affine{}.Scale(1e-200, 1).Translate(1e200, 0)},
		{"NaN translation", Affine{}.Translate(math.NaN(), 0)},
		{"Inf translation", Affine{}.Translate(math.Inf(1), 0)},
	}
	for _, tc := range cases {
		if inv, ok := tc.m.Invert(); ok {
			t.Errorf("%s: Invert returned ok=true with %+v", tc.name, inv)
		}
	}
}

// BUG-26: PointBounds and Affine.Bounds return zero Rect on NaN points.
func TestPointBoundsNaNReturnsZero(t *testing.T) {
	t.Parallel()
	seq := func(pts ...Point) func(func(Point) bool) {
		return func(yield func(Point) bool) {
			for _, p := range pts {
				if !yield(p) {
					return
				}
			}
		}
	}
	for i, pts := range [][]Point{
		{{X: math.NaN(), Y: 1}},
		{{X: 1, Y: math.NaN()}},
		{{X: 0, Y: 0}, {X: 10, Y: math.NaN()}},
		{{X: math.NaN(), Y: 0}, {X: 10, Y: 10}},
	} {
		if got := PointBounds(seq(pts...)); got != (Rect{}) {
			t.Errorf("case %d: PointBounds = %+v, want zero Rect", i, got)
		}
	}
	if got := (Affine{}).Translate(math.NaN(), 0).Bounds(Rct(Pt(0, 0), Sz(10, 10))); got != (Rect{}) {
		t.Errorf("NaN Affine.Bounds = %+v, want zero Rect", got)
	}
}
