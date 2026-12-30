package region

import (
	"image"
	"math"
	"reflect"
	"slices"
	"testing"
	"unsafe"
)

func hasPointers(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Pointer, reflect.UnsafePointer, reflect.Chan, reflect.Map, reflect.Func, reflect.Slice, reflect.String, reflect.Interface:
		return true
	case reflect.Array:
		return t.Len() > 0 && hasPointers(t.Elem())
	case reflect.Struct:
		for i := range t.NumField() {
			if hasPointers(t.Field(i).Type) {
				return true
			}
		}
	}
	return false
}

func TestElementLayoutsArePointerFree(t *testing.T) {
	t.Parallel()
	if hasPointers(reflect.TypeFor[Box]()) {
		t.Fatal("Box must be pointer-free for GC noscan")
	}
	if hasPointers(reflect.TypeFor[image.Rectangle]()) {
		t.Fatal("image.Rectangle must be pointer-free for GC noscan")
	}
	if hasPointers(reflect.TypeFor[intRun]()) {
		t.Fatal("intRun must be pointer-free for GC noscan")
	}
	if hasPointers(reflect.TypeFor[floatRun]()) {
		t.Fatal("floatRun must be pointer-free for GC noscan")
	}
	if sz := unsafe.Sizeof(Box{}); sz != 32 {
		t.Errorf("sizeof(Box) = %d, want 32", sz)
	}
	// Verify exact memory layout equivalence relied upon by zero-copy Rects().
	var b Box
	var rf rect[float64]
	if unsafe.Sizeof(b) != unsafe.Sizeof(rf) || unsafe.Alignof(b) != unsafe.Alignof(rf) ||
		unsafe.Offsetof(b.MinX) != unsafe.Offsetof(rf.minX) ||
		unsafe.Offsetof(b.MinY) != unsafe.Offsetof(rf.minY) ||
		unsafe.Offsetof(b.MaxX) != unsafe.Offsetof(rf.maxX) ||
		unsafe.Offsetof(b.MaxY) != unsafe.Offsetof(rf.maxY) {
		t.Fatal("Box layout diverges from rect[float64]")
	}
	var ir image.Rectangle
	var ri rect[int]
	if unsafe.Sizeof(ir) != unsafe.Sizeof(ri) || unsafe.Alignof(ir) != unsafe.Alignof(ri) ||
		unsafe.Offsetof(ir.Min)+unsafe.Offsetof(ir.Min.X) != unsafe.Offsetof(ri.minX) ||
		unsafe.Offsetof(ir.Min)+unsafe.Offsetof(ir.Min.Y) != unsafe.Offsetof(ri.minY) ||
		unsafe.Offsetof(ir.Max)+unsafe.Offsetof(ir.Max.X) != unsafe.Offsetof(ri.maxX) ||
		unsafe.Offsetof(ir.Max)+unsafe.Offsetof(ir.Max.Y) != unsafe.Offsetof(ri.maxY) {
		t.Fatal("image.Rectangle layout diverges from rect[int]")
	}
}

func TestBoxPrimitivesAndSpecialFloats(t *testing.T) {
	t.Parallel()
	nan := math.NaN()
	posInf := math.Inf(1)
	negInf := math.Inf(-1)

	if !(Box{}).Empty() {
		t.Fatal("zero Box must be empty")
	}
	for _, bad := range []Box{
		NewBox(10, 0, 10, 5),
		NewBox(0, 5, 10, 5),
		NewBox(10, 0, 5, 5),
		NewBox(0, 10, 5, 5),
		NewBox(nan, 0, 5, 5),
		NewBox(0, nan, 5, 5),
		NewBox(0, 0, nan, 5),
		NewBox(0, 0, 5, nan),
		NewBox(negInf, 0, 5, 5),
		NewBox(0, 0, posInf, 5),
		FromXYWH(0, 0, 0, 10),
		FromXYWH(0, 0, -1, 10),
		FromXYWH(nan, 0, 10, 10),
		FromXYWH(0, 0, posInf, 10),
		FromXYWH(1e16, 0, 1e-10, 10),  // ULP collapse: x+w == x
		FromXYWH(1e308, 0, 1e308, 10), // overflow: x+w == +Inf
	} {
		if !bad.Empty() {
			t.Fatalf("expected empty box for %+v", bad)
		}
		if bad.Width() != 0 || bad.Height() != 0 || bad.Area() != 0 {
			t.Fatalf("empty box metrics non-zero for %+v", bad)
		}
		if bad.ContainsPoint(0, 0) {
			t.Fatalf("empty box %+v must not contain any point", bad)
		}
	}

	a := FromXYWH(0, 0, 10, 20)
	if a.Empty() || a.Width() != 10 || a.Height() != 20 || a.Area() != 200 {
		t.Fatalf("unexpected box metrics: %+v", a)
	}
	// Half-open boundary semantics: [MinX, MaxX) x [MinY, MaxY).
	if !a.ContainsPoint(0, 0) || !a.ContainsPoint(9.999999, 19.999999) {
		t.Fatal("interior/min-edge points must be contained")
	}
	if a.ContainsPoint(10, 0) || a.ContainsPoint(0, 20) || a.ContainsPoint(10, 20) || a.ContainsPoint(nan, 0) {
		t.Fatal("max-edge and NaN points must not be contained")
	}

	// Touching boxes do not overlap.
	b := FromXYWH(10, 0, 10, 20)
	if a.Overlaps(b) || !a.Intersect(b).Empty() {
		t.Fatal("touching boxes must not overlap")
	}
	c := FromXYWH(5, 5, 10, 10)
	if !a.Overlaps(c) || a.Intersect(c) != NewBox(5, 5, 10, 15) {
		t.Fatalf("unexpected Intersect: %+v", a.Intersect(c))
	}
	if u := (Box{}).Union(Box{}); !u.Empty() {
		t.Fatalf("empty Union empty = %+v, want empty", u)
	}
	if u := a.Union(Box{}); u != a {
		t.Fatalf("Union with empty = %+v, want %+v", u, a)
	}
	if u := (Box{}).Union(a); u != a {
		t.Fatalf("empty Union a = %+v, want %+v", u, a)
	}
	if u := a.Union(b); u != NewBox(0, 0, 20, 20) {
		t.Fatalf("Union(a, b) = %+v", u)
	}
	if !a.ContainsBox(NewBox(0, 0, 10, 20)) || a.ContainsBox(Box{}) {
		t.Fatal("ContainsBox edge case failed")
	}

	// -0.0 normalization.
	negZero := math.Copysign(0, -1)
	nz := FromXYWH(negZero, negZero, 5, 5)
	if math.Signbit(nz.MinX) || math.Signbit(nz.MinY) {
		t.Fatalf("FromXYWH did not normalize -0.0: %+v", nz)
	}
}

func TestIntRegionEmptySingleAndNil(t *testing.T) {
	t.Parallel()
	var nilR *IntRegion
	if !nilR.Empty() || nilR.Len() != 0 || nilR.Area() != 0 || nilR.Bounds() != (image.Rectangle{}) || nilR.Rects() != nil {
		t.Fatal("nil IntRegion queries failed")
	}
	if nilR.ContainsPoint(image.Pt(0, 0)) || nilR.ContainsXY(0, 0) || nilR.ContainsRect(image.Rect(0, 0, 1, 1)) || nilR.OverlapsRect(image.Rect(0, 0, 1, 1)) {
		t.Fatal("nil IntRegion containment/overlap must be false")
	}
	if err := nilR.Validate(); err != nil {
		t.Fatalf("nil Validate: %v", err)
	}
	if !nilR.Equal(nil) {
		t.Fatal("nil must equal nil")
	}

	var empty IntRegion
	if !empty.Empty() || !empty.Equal(nilR) || !nilR.Equal(&empty) {
		t.Fatal("empty IntRegion must equal nil")
	}
	if c := empty.Clone(); !c.Empty() {
		t.Fatal("Clone of empty must be empty")
	}

	// Inverted / zero-area rects become empty.
	empty.SetRect(image.Rectangle{Min: image.Pt(10, 10), Max: image.Pt(10, 20)})
	if !empty.Empty() || empty.Validate() != nil {
		t.Fatal("zero-width rect must yield empty region")
	}
	empty.SetRect(image.Rectangle{Min: image.Pt(20, 10), Max: image.Pt(10, 20)})
	if !empty.Empty() || empty.Validate() != nil {
		t.Fatal("inverted rect must yield empty region")
	}

	single := FromIntRect(image.Rect(2, 3, 10, 15))
	if single.Empty() || single.Len() != 1 || single.Area() != 8*12 || single.Bounds() != image.Rect(2, 3, 10, 15) {
		t.Fatalf("single IntRegion broken: len=%d area=%d bounds=%v", single.Len(), single.Area(), single.Bounds())
	}
	if err := single.Validate(); err != nil {
		t.Fatalf("single Validate: %v", err)
	}
	if !single.ContainsXY(2, 3) || !single.ContainsXY(9, 14) || single.ContainsXY(10, 3) || single.ContainsXY(2, 15) {
		t.Fatal("single half-open point check failed")
	}
	if !single.ContainsRect(image.Rect(2, 3, 10, 15)) || single.ContainsRect(image.Rect(2, 3, 11, 15)) || single.ContainsRect(image.Rectangle{}) {
		t.Fatal("single ContainsRect failed")
	}
	if !single.OverlapsRect(image.Rect(9, 14, 20, 20)) || single.OverlapsRect(image.Rect(10, 3, 20, 15)) {
		t.Fatal("single OverlapsRect failed")
	}

	cp := single.Clone()
	if !cp.Equal(&single) {
		t.Fatal("Clone must Equal original")
	}
	cp.Reset()
	if !cp.Empty() || single.Empty() {
		t.Fatal("Clone must be independent from original")
	}
}

func TestIntRegionCanonicalCoalescingAndTopology(t *testing.T) {
	t.Parallel()
	var sc IntScratch

	// 1. Horizontal touching coalesces.
	var r IntRegion
	r.SetRects([]image.Rectangle{
		image.Rect(10, 0, 20, 10),
		image.Rect(0, 0, 10, 10),
		image.Rect(20, 0, 25, 10),
	}, &sc)
	if err := r.Validate(); err != nil {
		t.Fatalf("horizontal coalesce Validate: %v", err)
	}
	if !slices.Equal(r.Rects(), []image.Rectangle{image.Rect(0, 0, 25, 10)}) {
		t.Fatalf("horizontal coalesce got %v", r.Rects())
	}

	// 2. Vertical touching with identical X-spans coalesces.
	r.SetRects([]image.Rectangle{
		image.Rect(0, 10, 10, 20),
		image.Rect(20, 10, 30, 20),
		image.Rect(0, 0, 10, 10),
		image.Rect(20, 0, 30, 10),
	}, &sc)
	if err := r.Validate(); err != nil {
		t.Fatalf("vertical coalesce Validate: %v", err)
	}
	wantVert := []image.Rectangle{
		image.Rect(0, 0, 10, 20),
		image.Rect(20, 0, 30, 20),
	}
	if !slices.Equal(r.Rects(), wantVert) {
		t.Fatalf("vertical coalesce got %v, want %v", r.Rects(), wantVert)
	}

	// 3. T-junction: top bar [0,30)x[0,10) + stem [10,20)x[10,30).
	// Must NOT coalesce across y=10, and ContainsRect spanning y=10 MUST be true.
	r.SetRects([]image.Rectangle{
		image.Rect(0, 0, 30, 10),
		image.Rect(10, 10, 20, 30),
	}, &sc)
	if err := r.Validate(); err != nil {
		t.Fatalf("T-junction Validate: %v", err)
	}
	if r.Len() != 2 || r.Area() != 300+200 {
		t.Fatalf("T-junction len=%d area=%d", r.Len(), r.Area())
	}
	if !r.ContainsRect(image.Rect(10, 0, 20, 30)) {
		t.Fatal("T-junction must contain vertical rect spanning both bands")
	}
	if r.ContainsRect(image.Rect(9, 0, 20, 30)) || r.ContainsRect(image.Rect(10, 0, 21, 30)) {
		t.Fatal("T-junction must reject rect extending past stem")
	}

	// 4. Punch hole in center -> 4 bands/rects -> fill hole back -> 1 rect!
	r.SetRect(image.Rect(0, 0, 100, 100))
	r.SubtractRect(image.Rect(20, 30, 70, 80), &sc)
	if err := r.Validate(); err != nil {
		t.Fatalf("hole punch Validate: %v", err)
	}
	wantHole := []image.Rectangle{
		image.Rect(0, 0, 100, 30),
		image.Rect(0, 30, 20, 80),
		image.Rect(70, 30, 100, 80),
		image.Rect(0, 80, 100, 100),
	}
	if !slices.Equal(r.Rects(), wantHole) {
		t.Fatalf("hole punch got %v, want %v", r.Rects(), wantHole)
	}
	if r.ContainsRect(image.Rect(0, 0, 100, 100)) || r.ContainsRect(image.Rect(15, 25, 25, 35)) {
		t.Fatal("hole region must not contain rect touching hole")
	}
	if !r.ContainsRect(image.Rect(0, 0, 20, 100)) || !r.ContainsRect(image.Rect(70, 0, 100, 100)) {
		t.Fatal("hole region must contain left and right full-height pillars spanning 3 bands")
	}
	r.UnionRect(image.Rect(20, 30, 70, 80), &sc)
	if err := r.Validate(); err != nil {
		t.Fatalf("hole refill Validate: %v", err)
	}
	if !slices.Equal(r.Rects(), []image.Rectangle{image.Rect(0, 0, 100, 100)}) {
		t.Fatalf("hole refill must coalesce back to 1 rect, got %v", r.Rects())
	}

	// 5. IntersectRect triggering vertical band coalescing.
	r.SetRects([]image.Rectangle{
		image.Rect(0, 0, 10, 5),
		image.Rect(20, 0, 30, 5),
		image.Rect(0, 5, 10, 10),
	}, &sc)
	if r.Len() != 3 {
		t.Fatalf("pre-clip len=%d, want 3", r.Len())
	}
	r.IntersectRect(image.Rect(0, 0, 15, 10), &sc)
	if err := r.Validate(); err != nil {
		t.Fatalf("IntersectRect coalesce Validate: %v", err)
	}
	if !slices.Equal(r.Rects(), []image.Rectangle{image.Rect(0, 0, 10, 10)}) {
		t.Fatalf("IntersectRect did not coalesce vertically: got %v", r.Rects())
	}

	// 6. Checkerboard 4x4 XOR inverse checkerboard -> single 40x40 square!
	var even, odd, both IntRegion
	var evenRs, oddRs []image.Rectangle
	for y := range 4 {
		for x := range 4 {
			cell := image.Rect(x*10, y*10, (x+1)*10, (y+1)*10)
			if (x+y)%2 == 0 {
				evenRs = append(evenRs, cell)
			} else {
				oddRs = append(oddRs, cell)
			}
		}
	}
	even.SetRects(evenRs, &sc)
	odd.SetRects(oddRs, &sc)
	if err := even.Validate(); err != nil {
		t.Fatalf("checkerboard even Validate: %v", err)
	}
	if even.Len() != 8 || odd.Len() != 8 || even.Area() != 800 {
		t.Fatalf("checkerboard len/area unexpected: even=%d odd=%d area=%d", even.Len(), odd.Len(), even.Area())
	}
	both.Xor(&even, &odd, &sc)
	if err := both.Validate(); err != nil {
		t.Fatalf("checkerboard Xor Validate: %v", err)
	}
	if !slices.Equal(both.Rects(), []image.Rectangle{image.Rect(0, 0, 40, 40)}) {
		t.Fatalf("checkerboard Xor got %v, want single 40x40 rect", both.Rects())
	}
}

func TestIntRegionAliasingAndNilScratch(t *testing.T) {
	t.Parallel()
	aInit := FromIntRect(image.Rect(0, 0, 20, 20))
	bInit := FromIntRect(image.Rect(10, 10, 30, 30))

	for _, withScratch := range []bool{false, true} {
		var sc *IntScratch
		if withScratch {
			sc = &IntScratch{}
		}
		// Test aliasing r == a, r == b, a == b across all 4 binary ops.
		for _, op := range []struct {
			name string
			fn   func(dst, x, y *IntRegion)
		}{
			{"Union", func(d, x, y *IntRegion) { d.Union(x, y, sc) }},
			{"Subtract", func(d, x, y *IntRegion) { d.Subtract(x, y, sc) }},
			{"Intersect", func(d, x, y *IntRegion) { d.Intersect(x, y, sc) }},
			{"Xor", func(d, x, y *IntRegion) { d.Xor(x, y, sc) }},
		} {
			var ref, r1, r2, r3 IntRegion
			a, b := aInit.Clone(), bInit.Clone()
			op.fn(&ref, &a, &b)
			if err := ref.Validate(); err != nil {
				t.Fatalf("%s ref Validate: %v", op.name, err)
			}

			r1 = a.Clone()
			op.fn(&r1, &r1, &b) // dst == a
			if err := r1.Validate(); err != nil || !r1.Equal(&ref) {
				t.Fatalf("%s dst==a mismatch: err=%v got=%v want=%v", op.name, err, r1.Rects(), ref.Rects())
			}

			r2 = b.Clone()
			op.fn(&r2, &a, &r2) // dst == b
			if err := r2.Validate(); err != nil || !r2.Equal(&ref) {
				t.Fatalf("%s dst==b mismatch: err=%v got=%v want=%v", op.name, err, r2.Rects(), ref.Rects())
			}

			var selfRef IntRegion
			op.fn(&selfRef, &a, &a)
			r3 = a.Clone()
			op.fn(&r3, &r3, &r3) // dst == a == b
			if err := r3.Validate(); err != nil || !r3.Equal(&selfRef) {
				t.Fatalf("%s dst==a==b mismatch: err=%v got=%v want=%v", op.name, err, r3.Rects(), selfRef.Rects())
			}
		}

		// Aliasing own Rects() into SetRects and SubtractRects.
		r := aInit.Clone()
		r.UnionRect(image.Rect(10, 10, 30, 30), sc)
		want := r.Clone()
		r.SetRects(r.Rects(), sc)
		if err := r.Validate(); err != nil || !r.Equal(&want) {
			t.Fatalf("self-aliased SetRects failed: err=%v", err)
		}
		r.SubtractRects(image.Rect(0, 0, 30, 30), r.Rects(), sc)
		if err := r.Validate(); err != nil || r.Area() != 200 {
			t.Fatalf("self-aliased SubtractRects failed: err=%v area=%d", err, r.Area())
		}
	}
}

func TestIntRegionExtremeCoordsAndTranslate(t *testing.T) {
	t.Parallel()
	var r IntRegion
	var sc IntScratch

	r.SetRects([]image.Rectangle{
		image.Rect(math.MinInt, math.MinInt, math.MinInt+10, math.MinInt+10),
		image.Rect(math.MaxInt-10, math.MaxInt-10, math.MaxInt, math.MaxInt),
	}, &sc)
	if err := r.Validate(); err != nil {
		t.Fatalf("extreme coords Validate: %v", err)
	}
	if !r.ContainsXY(math.MinInt, math.MinInt) || r.ContainsXY(math.MaxInt, math.MaxInt) || !r.ContainsXY(math.MaxInt-1, math.MaxInt-1) {
		t.Fatal("extreme coords ContainsXY failed")
	}

	// Normal Translate
	r2 := FromIntRect(image.Rect(-5, -5, 5, 5))
	r2.Translate(10, -3)
	if err := r2.Validate(); err != nil || !slices.Equal(r2.Rects(), []image.Rectangle{image.Rect(5, -8, 15, 2)}) {
		t.Fatalf("normal Translate failed: err=%v rects=%v", err, r2.Rects())
	}

	// Overflowing Translate that drops a span and causes vertical coalescing!
	r3 := IntRegion{}
	r3.SetRects([]image.Rectangle{
		image.Rect(0, math.MaxInt-20, 10, math.MaxInt-10),
		image.Rect(0, math.MaxInt-10, 10, math.MaxInt),
		image.Rect(20, math.MaxInt-10, 30, math.MaxInt),
	}, &sc)
	if r3.Len() != 3 {
		t.Fatalf("pre-overflow len=%d, want 3", r3.Len())
	}
	r3.Translate(math.MaxInt-15, 0)
	if err := r3.Validate(); err != nil {
		t.Fatalf("overflowing Translate violated invariant: %v", err)
	}
	want := []image.Rectangle{image.Rect(math.MaxInt-15, math.MaxInt-20, math.MaxInt-5, math.MaxInt)}
	if !slices.Equal(r3.Rects(), want) {
		t.Fatalf("overflowing Translate got %v, want %v", r3.Rects(), want)
	}

	// Complete saturation drops entire region cleanly (both +MaxInt and -MaxInt underflow).
	r3.Translate(0, math.MaxInt)
	if err := r3.Validate(); err != nil || !r3.Empty() {
		t.Fatalf("full saturation Translate must produce valid empty region: err=%v rects=%v", err, r3.Rects())
	}
	r4 := FromIntRect(image.Rect(math.MinInt+5, math.MinInt+5, math.MinInt+20, math.MinInt+20))
	r4.Translate(-10, -10)
	if err := r4.Validate(); err != nil || r4.Bounds() != image.Rect(math.MinInt, math.MinInt, math.MinInt+10, math.MinInt+10) {
		t.Fatalf("negative saturation Translate failed: err=%v bounds=%v", err, r4.Bounds())
	}

	// Scratch.Reset, CopyFrom (self/nil), UnionRect strictly above/below with nil scratch.
	var nilSc *IntScratch
	nilSc.Reset()
	sc.Reset()
	r4.CopyFrom(&r4)
	r4.CopyFrom(nil)
	if !r4.Empty() {
		t.Fatal("CopyFrom(nil) must empty region")
	}
	r4.SetRect(image.Rect(0, 20, 10, 30))
	r4.UnionRect(image.Rect(0, 0, 10, 5), nil)   // strictly above
	r4.UnionRect(image.Rect(0, 40, 10, 50), nil) // strictly below
	if err := r4.Validate(); err != nil || r4.Len() != 3 {
		t.Fatalf("UnionRect strictly separated failed: err=%v rects=%v", err, r4.Rects())
	}
}

func TestRegionFloatEdgeCases(t *testing.T) {
	t.Parallel()
	var r Region
	var sc Scratch
	nan := math.NaN()
	posInf := math.Inf(1)
	negInf := math.Inf(-1)

	// Nil receiver safety.
	var nilR *Region
	if !nilR.Empty() || nilR.Len() != 0 || nilR.Area() != 0 || !nilR.Bounds().Empty() || nilR.Rects() != nil || nilR.Validate() != nil {
		t.Fatal("nil Region queries failed")
	}
	if nilR.ContainsPoint(0, 0) || nilR.ContainsRect(NewBox(0, 0, 1, 1)) || nilR.OverlapsRect(NewBox(0, 0, 1, 1)) {
		t.Fatal("nil Region containment must be false")
	}

	// Mixing valid fractional boxes with NaN, ±Inf, inverted, zero-area, and -0.0.
	negZero := math.Copysign(0, -1)
	r.SetRects([]Box{
		NewBox(nan, 0, 10, 10),
		NewBox(negInf, 0, 10, 10),
		NewBox(0, 0, posInf, 10),
		NewBox(5, 5, 5, 10),
		NewBox(10, 0, 5, 10),
		NewBox(negZero, negZero, 2.5, 1.5),
		NewBox(2.5, 0, 5.25, 1.5), // touches at x=2.5 -> coalesces to [0, 5.25)
		NewBox(0, 1.5, 5.25, 4.0), // touches at y=1.5 with identical X -> coalesces to [0, 5.25)x[0, 4.0)
	}, &sc)
	if err := r.Validate(); err != nil {
		t.Fatalf("float SetRects Validate: %v", err)
	}
	if !slices.Equal(r.Rects(), []Box{NewBox(0, 0, 5.25, 4.0)}) {
		t.Fatalf("float coalescing got %+v", r.Rects())
	}
	if math.Signbit(r.Rects()[0].MinX) || math.Signbit(r.Rects()[0].MinY) {
		t.Fatal("Region stored unnormalized -0.0")
	}

	// Half-open float boundary checks down to 1 ULP.
	if !r.ContainsPoint(0, 0) {
		t.Fatal("min corner must be contained")
	}
	if r.ContainsPoint(5.25, 0) || r.ContainsPoint(0, 4.0) || r.ContainsPoint(nan, 1) || r.ContainsPoint(posInf, 1) {
		t.Fatal("max edges and non-finite points must not be contained")
	}
	justInsideX := math.Nextafter(5.25, 0)
	justInsideY := math.Nextafter(4.0, 0)
	if !r.ContainsPoint(justInsideX, justInsideY) {
		t.Fatal("1-ULP inside point must be contained")
	}

	// SubtractRects with 0, 1, 2, 4, 5, 32 occluders (including NaN/Inf/full-cover).
	base := NewBox(0, 0, 100, 100)
	r.SubtractRects(base, nil, &sc)
	if !r.Equal(ptrRegion(FromBox(base))) {
		t.Fatal("SubtractRects with nil occluders must equal base")
	}
	r.SubtractRects(base, []Box{NewBox(nan, 0, 10, 10), NewBox(200, 200, 300, 300)}, &sc)
	if !r.Equal(ptrRegion(FromBox(base))) {
		t.Fatal("SubtractRects with non-overlapping/NaN occluders must equal base")
	}
	r.SubtractRects(base, []Box{NewBox(-10, -10, 110, 110)}, &sc)
	if !r.Empty() || r.Validate() != nil {
		t.Fatal("SubtractRects with full-cover occluder must be empty")
	}
	// Multi-occluder (>4 triggers canonicalizeBoxToScratch path)
	var occs []Box
	for i := range 10 {
		occs = append(occs, NewBox(float64(i*10), 0, float64((i+1)*10), 50))
	}
	r.SubtractRects(base, occs, &sc)
	if err := r.Validate(); err != nil {
		t.Fatalf("multi-occluder SubtractRects Validate: %v", err)
	}
	if !slices.Equal(r.Rects(), []Box{NewBox(0, 50, 100, 100)}) {
		t.Fatalf("multi-occluder SubtractRects got %+v", r.Rects())
	}

	// ULP-loss float Translate: two narrowly separated spans collapse to touching under large shift.
	eps := math.Nextafter(1.0, 2.0) // 1.0 + 2^-52
	r.SetRects([]Box{
		NewBox(0, 0, 1.0, 10),
		NewBox(eps, 0, 2.0, 10),
	}, &sc)
	if r.Len() != 2 || r.Validate() != nil {
		t.Fatalf("expected 2 separated spans before large Translate, got %+v", r.Rects())
	}
	r.Translate(1e10, 0)
	if err := r.Validate(); err != nil {
		t.Fatalf("ULP-loss Translate violated invariant: %v", err)
	}
	if r.Len() != 1 {
		t.Fatalf("ULP-loss Translate expected coalescing to 1 span, got %+v", r.Rects())
	}

	// Non-finite Translate and Y-band ULP-collapse Translate empty region cleanly.
	r.Translate(nan, 0)
	if !r.Empty() || r.Validate() != nil {
		t.Fatal("NaN Translate must yield valid empty region")
	}
	r.SetRect(NewBox(0, 0, 10, 10))
	r.Translate(0, posInf)
	if !r.Empty() || r.Validate() != nil {
		t.Fatal("+Inf Translate must yield valid empty region")
	}
	r.SetRect(NewBox(0, 0, 10, eps-1.0))
	r.Translate(0, 1e10) // Y-band collapses to zero height
	if !r.Empty() || r.Validate() != nil {
		t.Fatalf("Y-collapse Translate must yield valid empty region, got %+v", r.Rects())
	}

	// Scratch.Reset, CopyFrom (self/nil), SetRects with nil scratch, aliasing with nil scratch.
	var nilFSc *Scratch
	nilFSc.Reset()
	sc.Reset()
	r.SetRects(nil, nil)
	if !r.Empty() {
		t.Fatal("SetRects(nil, nil) must be empty")
	}
	r.SetRects([]Box{NewBox(0, 20, 10, 30), NewBox(0, 0, 10, 5)}, nil)
	r.CopyFrom(&r)
	r.Union(&r, &r, nil)
	if err := r.Validate(); err != nil || r.Len() != 2 {
		t.Fatalf("nil-scratch float SetRects/Union failed: err=%v rects=%+v", err, r.Rects())
	}
	r.CopyFrom(nil)
	if !r.Empty() {
		t.Fatal("Region.CopyFrom(nil) must empty region")
	}
}

func ptrRegion(r Region) *Region { return &r }

func rawIntRegion(bounds image.Rectangle, rects ...image.Rectangle) IntRegion {
	rs := make([]rect[int], len(rects))
	for i, rc := range rects {
		rs[i] = intToRect(rc)
	}
	return IntRegion{core: regionCore[int]{rects: rs, bounds: intToRect(bounds)}}
}

func rawFloatRegion(bounds Box, rects ...Box) Region {
	rs := make([]rect[float64], len(rects))
	for i, rc := range rects {
		rs[i] = boxToRect(rc)
	}
	return Region{core: regionCore[float64]{rects: rs, bounds: boxToRect(bounds)}}
}

func TestValidateRejectsMalformedRegions(t *testing.T) {
	t.Parallel()

	badInts := []struct {
		name string
		reg  IntRegion
	}{
		{"empty_with_bounds", rawIntRegion(image.Rect(0, 0, 1, 1))},
		{"empty_rect", rawIntRegion(image.Rect(5, 5, 5, 10), image.Rect(5, 5, 5, 10))},
		{"inconsistent_band_maxY", rawIntRegion(
			image.Rect(0, 0, 10, 11),
			image.Rect(0, 0, 5, 10), image.Rect(6, 0, 10, 11),
		)},
		{"touching_x_spans", rawIntRegion(
			image.Rect(0, 0, 10, 10),
			image.Rect(0, 0, 5, 10), image.Rect(5, 0, 10, 10),
		)},
		{"overlapping_x_spans", rawIntRegion(
			image.Rect(0, 0, 10, 10),
			image.Rect(0, 0, 6, 10), image.Rect(4, 0, 10, 10),
		)},
		{"overlapping_y_bands", rawIntRegion(
			image.Rect(0, 0, 10, 10),
			image.Rect(0, 0, 10, 6), image.Rect(0, 5, 5, 10),
		)},
		{"uncoalesced_vertical_bands", rawIntRegion(
			image.Rect(0, 0, 10, 10),
			image.Rect(0, 0, 10, 5), image.Rect(0, 5, 10, 10),
		)},
		{"wrong_bounds", rawIntRegion(
			image.Rect(0, 0, 11, 10),
			image.Rect(0, 0, 10, 10),
		)},
	}
	for _, tc := range badInts {
		if err := tc.reg.Validate(); err == nil || err.Error() == "" {
			t.Errorf("IntRegion.Validate(%s) unexpectedly returned %v", tc.name, err)
		}
	}

	badFloats := []struct {
		name string
		reg  Region
	}{
		{"empty_with_bounds", rawFloatRegion(NewBox(0, 0, 1, 1))},
		{"nan_box", rawFloatRegion(NewBox(0, 0, 1, 1), NewBox(math.NaN(), 0, 1, 1))},
		{"inf_box", rawFloatRegion(NewBox(0, 0, math.Inf(1), 1), NewBox(0, 0, math.Inf(1), 1))},
		{"inconsistent_band_maxY", rawFloatRegion(
			NewBox(0, 0, 10, 11),
			NewBox(0, 0, 5, 10), NewBox(6, 0, 10, 11),
		)},
		{"touching_x_spans", rawFloatRegion(
			NewBox(0, 0, 10, 10),
			NewBox(0, 0, 5, 10), NewBox(5, 0, 10, 10),
		)},
		{"overlapping_x_spans", rawFloatRegion(
			NewBox(0, 0, 10, 10),
			NewBox(0, 0, 6, 10), NewBox(4, 0, 10, 10),
		)},
		{"overlapping_y_bands", rawFloatRegion(
			NewBox(0, 0, 10, 10),
			NewBox(0, 0, 10, 6), NewBox(0, 5, 5, 10),
		)},
		{"uncoalesced_vertical_bands", rawFloatRegion(
			NewBox(0, 0, 10, 10),
			NewBox(0, 0, 10, 5), NewBox(0, 5, 10, 10),
		)},
		{"wrong_bounds", rawFloatRegion(
			NewBox(0, 0, 11, 10),
			NewBox(0, 0, 10, 10),
		)},
	}
	for _, tc := range badFloats {
		if err := tc.reg.Validate(); err == nil {
			t.Errorf("Region.Validate(%s) unexpectedly returned nil", tc.name)
		}
	}
}

func TestZeroAllocOperations(t *testing.T) {
	// IntRegion warm-state zero-alloc checks.
	var intA, intB, intDst IntRegion
	var intSc IntScratch
	intInputA := make([]image.Rectangle, 32)
	intInputB := make([]image.Rectangle, 32)
	intOccSmall := make([]image.Rectangle, 4)
	intOccLarge := make([]image.Rectangle, 32)
	for i := range 32 {
		x := (i % 8) * 15
		y := (i / 8) * 15
		intInputA[i] = image.Rect(x, y, x+20, y+20)
		intInputB[i] = image.Rect(x+7, y+7, x+27, y+27)
		intOccLarge[i] = image.Rect(x+4, y+4, x+16, y+16)
	}
	copy(intOccSmall, intOccLarge[:4])
	intBase := image.Rect(0, 0, 200, 200)

	// Warm up capacities across all paths.
	intA.SetRects(intInputA, &intSc)
	intB.SetRects(intInputB, &intSc)
	intDst.Union(&intA, &intB, &intSc)
	intDst.Subtract(&intA, &intB, &intSc)
	intDst.Intersect(&intA, &intB, &intSc)
	intDst.Xor(&intA, &intB, &intSc)
	intDst.SubtractRects(intBase, intOccSmall, &intSc)
	intDst.SubtractRects(intBase, intOccLarge, &intSc)
	intDst.Union(&intDst, &intB, &intSc) // warm scratch.out too
	intDst.UnionRect(image.Rect(5, 5, 50, 50), &intSc)
	intDst.SubtractRect(image.Rect(10, 10, 30, 30), &intSc)
	intDst.IntersectRect(image.Rect(0, 0, 100, 100), &intSc)

	if allocs := testing.AllocsPerRun(50, func() {
		intDst.SetRects(intInputA, &intSc)
		intDst.Union(&intA, &intB, &intSc)
		intDst.Subtract(&intA, &intB, &intSc)
		intDst.Intersect(&intA, &intB, &intSc)
		intDst.Xor(&intA, &intB, &intSc)
		intDst.Union(&intDst, &intB, &intSc)
		intDst.SubtractRects(intBase, intOccSmall, &intSc)
		intDst.SubtractRects(intBase, intOccLarge, &intSc)
		intDst.UnionRect(image.Rect(5, 5, 50, 50), &intSc)
		intDst.SubtractRect(image.Rect(10, 10, 30, 30), &intSc)
		intDst.IntersectRect(image.Rect(0, 0, 100, 100), &intSc)
		intDst.Translate(3, -2)
		intDst.Translate(-3, 2)
		_ = intDst.ContainsPoint(image.Pt(25, 25))
		_ = intDst.ContainsXY(25, 25)
		_ = intDst.ContainsRect(image.Rect(10, 10, 20, 20))
		_ = intDst.OverlapsRect(image.Rect(10, 10, 20, 20))
		_ = intDst.Area()
		_ = intDst.Bounds()
		_ = intDst.Equal(&intA)
		_ = intDst.Validate()
	}); allocs != 0 {
		t.Fatalf("IntRegion warm operations allocated %v times, want 0", allocs)
	}

	// Region (float64) warm-state zero-alloc checks.
	var fltA, fltB, fltDst Region
	var fltSc Scratch
	fltInputA := make([]Box, 32)
	fltInputB := make([]Box, 32)
	fltOccSmall := make([]Box, 4)
	fltOccLarge := make([]Box, 32)
	for i := range 32 {
		x := float64((i % 8) * 15)
		y := float64((i / 8) * 15)
		fltInputA[i] = NewBox(x+0.25, y+0.25, x+20.5, y+20.5)
		fltInputB[i] = NewBox(x+7.5, y+7.5, x+27.75, y+27.75)
		fltOccLarge[i] = NewBox(x+4.1, y+4.1, x+16.9, y+16.9)
	}
	copy(fltOccSmall, fltOccLarge[:4])
	fltBase := NewBox(0, 0, 200, 200)

	fltA.SetRects(fltInputA, &fltSc)
	fltB.SetRects(fltInputB, &fltSc)
	fltDst.Union(&fltA, &fltB, &fltSc)
	fltDst.Subtract(&fltA, &fltB, &fltSc)
	fltDst.Intersect(&fltA, &fltB, &fltSc)
	fltDst.Xor(&fltA, &fltB, &fltSc)
	fltDst.SubtractRects(fltBase, fltOccSmall, &fltSc)
	fltDst.SubtractRects(fltBase, fltOccLarge, &fltSc)
	fltDst.Union(&fltDst, &fltB, &fltSc)
	fltDst.UnionRect(NewBox(5, 5, 50, 50), &fltSc)
	fltDst.SubtractRect(NewBox(10, 10, 30, 30), &fltSc)
	fltDst.IntersectRect(NewBox(0, 0, 100, 100), &fltSc)

	if allocs := testing.AllocsPerRun(50, func() {
		fltDst.SetRects(fltInputA, &fltSc)
		fltDst.Union(&fltA, &fltB, &fltSc)
		fltDst.Subtract(&fltA, &fltB, &fltSc)
		fltDst.Intersect(&fltA, &fltB, &fltSc)
		fltDst.Xor(&fltA, &fltB, &fltSc)
		fltDst.Union(&fltDst, &fltB, &fltSc)
		fltDst.SubtractRects(fltBase, fltOccSmall, &fltSc)
		fltDst.SubtractRects(fltBase, fltOccLarge, &fltSc)
		fltDst.UnionRect(NewBox(5, 5, 50, 50), &fltSc)
		fltDst.SubtractRect(NewBox(10, 10, 30, 30), &fltSc)
		fltDst.IntersectRect(NewBox(0, 0, 100, 100), &fltSc)
		fltDst.Translate(3.25, -2.5)
		fltDst.Translate(-3.25, 2.5)
		_ = fltDst.ContainsPoint(25.5, 25.5)
		_ = fltDst.ContainsRect(NewBox(10, 10, 20, 20))
		_ = fltDst.OverlapsRect(NewBox(10, 10, 20, 20))
		_ = fltDst.Area()
		_ = fltDst.Bounds()
		_ = fltDst.Equal(&fltA)
		_ = fltDst.Validate()
	}); allocs != 0 {
		t.Fatalf("Region warm operations allocated %v times, want 0", allocs)
	}
}
