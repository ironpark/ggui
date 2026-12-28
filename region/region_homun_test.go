package region

import (
	"image"
	"math"
	"math/bits"
	"slices"
	"testing"

	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
)

// --- Exact 24x24 pixel-grid bitmap oracle for IntRegion ---

const (
	gridMin  = -12
	gridSize = 24 // covers [-12, 12) x [-12, 12)
)

type gridBitmap [gridSize]uint32

func bitmapFromRect(r image.Rectangle) gridBitmap {
	var bm gridBitmap
	if r.Empty() {
		return bm
	}
	x0 := max(r.Min.X, gridMin)
	x1 := min(r.Max.X, gridMin+gridSize)
	y0 := max(r.Min.Y, gridMin)
	y1 := min(r.Max.Y, gridMin+gridSize)
	if x0 >= x1 || y0 >= y1 {
		return bm
	}
	rowMask := ((uint32(1) << uint(x1-x0)) - 1) << uint(x0-gridMin)
	for y := y0; y < y1; y++ {
		bm[y-gridMin] |= rowMask
	}
	return bm
}

func bitmapFromRects(rs []image.Rectangle) gridBitmap {
	var bm gridBitmap
	for _, r := range rs {
		bm = bm.union(bitmapFromRect(r))
	}
	return bm
}

func (b gridBitmap) union(o gridBitmap) gridBitmap {
	for i := range gridSize {
		b[i] |= o[i]
	}
	return b
}

func (b gridBitmap) subtract(o gridBitmap) gridBitmap {
	for i := range gridSize {
		b[i] &^= o[i]
	}
	return b
}

func (b gridBitmap) intersect(o gridBitmap) gridBitmap {
	for i := range gridSize {
		b[i] &= o[i]
	}
	return b
}

func (b gridBitmap) xor(o gridBitmap) gridBitmap {
	for i := range gridSize {
		b[i] ^= o[i]
	}
	return b
}

func (b gridBitmap) has(x, y int) bool {
	if x < gridMin || x >= gridMin+gridSize || y < gridMin || y >= gridMin+gridSize {
		return false
	}
	return (b[y-gridMin] & (uint32(1) << uint(x-gridMin))) != 0
}

func (b gridBitmap) area() int64 {
	var n int64
	for _, row := range b {
		n += int64(bits.OnesCount32(row))
	}
	return n
}

func (b gridBitmap) bounds() image.Rectangle {
	minX, minY := gridMin+gridSize, gridMin+gridSize
	maxX, maxY := gridMin, gridMin
	found := false
	for iy, row := range b {
		if row == 0 {
			continue
		}
		found = true
		y := gridMin + iy
		if y < minY {
			minY = y
		}
		if y+1 > maxY {
			maxY = y + 1
		}
		lx := gridMin + bits.TrailingZeros32(row)
		rx := gridMin + 32 - bits.LeadingZeros32(row)
		if lx < minX {
			minX = lx
		}
		if rx > maxX {
			maxX = rx
		}
	}
	if !found {
		return image.Rectangle{}
	}
	return image.Rect(minX, minY, maxX, maxY)
}

func (b gridBitmap) containsRect(r image.Rectangle) bool {
	if r.Empty() {
		return false
	}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if !b.has(x, y) {
				return false
			}
		}
	}
	return true
}

func (b gridBitmap) overlapsRect(r image.Rectangle) bool {
	if r.Empty() {
		return false
	}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if b.has(x, y) {
				return true
			}
		}
	}
	return false
}

func assertIntRegionMatchesBitmap(t *homun.T, label string, r *IntRegion, want gridBitmap) {
	if err := r.Validate(); err != nil {
		t.Fatalf("%s: Validate failed: %v (rects=%v)", label, err, r.Rects())
	}
	if got := bitmapFromRects(r.Rects()); got != want {
		t.Fatalf("%s: bitmap mismatch (rects=%v)", label, r.Rects())
	}
	if gotArea, wantArea := r.Area(), want.area(); gotArea != wantArea {
		t.Fatalf("%s: Area=%d, want %d", label, gotArea, wantArea)
	}
	if gotBounds, wantBounds := r.Bounds(), want.bounds(); gotBounds != wantBounds {
		t.Fatalf("%s: Bounds=%v, want %v", label, gotBounds, wantBounds)
	}
	if r.Empty() != (want.area() == 0) {
		t.Fatalf("%s: Empty=%v, want %v", label, r.Empty(), want.area() == 0)
	}
}

func genGridIntRect() homun.Gen[image.Rectangle] {
	return homun.Custom(func(s *homun.Source) image.Rectangle {
		if s.Draw(gen.Chance(1, 16)) {
			// Empty / degenerate / inverted rect
			x := s.Draw(gen.IntRange(gridMin, gridMin+gridSize))
			y := s.Draw(gen.IntRange(gridMin, gridMin+gridSize))
			return image.Rectangle{Min: image.Pt(x, y), Max: image.Pt(x-s.Draw(gen.IntRange(0, 2)), y)}
		}
		x0 := s.Draw(gen.IntRange(gridMin, gridMin+gridSize-1))
		y0 := s.Draw(gen.IntRange(gridMin, gridMin+gridSize-1))
		w := s.Draw(gen.IntRange(1, min(10, gridMin+gridSize-x0)))
		h := s.Draw(gen.IntRange(1, min(10, gridMin+gridSize-y0)))
		return image.Rect(x0, y0, x0+w, y0+h)
	})
}

func genWideIntRect() homun.Gen[image.Rectangle] {
	return homun.Custom(func(s *homun.Source) image.Rectangle {
		if s.Draw(gen.Chance(1, 16)) {
			return image.Rectangle{}
		}
		x0 := s.Draw(gen.IntRange(-200, 200))
		y0 := s.Draw(gen.IntRange(-200, 200))
		w := s.Draw(gen.IntRange(1, 120))
		h := s.Draw(gen.IntRange(1, 120))
		return image.Rect(x0, y0, x0+w, y0+h)
	})
}

func TestIntRegionBitmapOracleHomun(t *testing.T) {
	t.Parallel()
	homun.Check(t, func(t *homun.T) {
		rsA := t.Draw("rsA", gen.SliceOf(genGridIntRect(), 0, 14))
		rsB := t.Draw("rsB", gen.SliceOf(genGridIntRect(), 0, 14))
		probeInside := t.Draw("probeInside", gen.Chance(1, 3))
		qRect := t.Draw("qRect", genGridIntRect())
		opRect := t.Draw("opRect", genGridIntRect())
		base := t.Draw("base", genGridIntRect())
		occs := t.Draw("occs", gen.SliceOf(genGridIntRect(), 0, 10))
		dx := t.Draw("dx", gen.IntRange(-4, 4))
		dy := t.Draw("dy", gen.IntRange(-4, 4))

		var sc IntScratch
		var regA, regB, out IntRegion
		regA.SetRects(rsA, &sc)
		regB.SetRects(rsB, &sc)
		if probeInside && !regA.Empty() {
			b := regA.Bounds()
			px := t.Draw("px", gen.IntRange(b.Min.X, b.Max.X-1))
			py := t.Draw("py", gen.IntRange(b.Min.Y, b.Max.Y-1))
			pw := t.Draw("pw", gen.IntRange(1, min(5, b.Max.X-px)))
			ph := t.Draw("ph", gen.IntRange(1, min(5, b.Max.Y-py)))
			qRect = image.Rect(px, py, px+pw, py+ph)
		}

		bmA := bitmapFromRects(rsA)
		bmB := bitmapFromRects(rsB)
		assertIntRegionMatchesBitmap(t, "SetRects(A)", &regA, bmA)
		assertIntRegionMatchesBitmap(t, "SetRects(B)", &regB, bmB)

		// Exhaustive ContainsPoint / ContainsXY across the entire bounded grid + 1-cell border.
		for y := gridMin - 1; y <= gridMin+gridSize; y++ {
			for x := gridMin - 1; x <= gridMin+gridSize; x++ {
				want := bmA.has(x, y)
				if got := regA.ContainsXY(x, y); got != want {
					t.Fatalf("ContainsXY(%d,%d) = %v, want %v (rects=%v)", x, y, got, want, regA.Rects())
				}
				if got := regA.ContainsPoint(image.Pt(x, y)); got != want {
					t.Fatalf("ContainsPoint(%d,%d) = %v, want %v", x, y, got, want)
				}
			}
		}

		// ContainsRect & OverlapsRect
		gotContains := regA.ContainsRect(qRect)
		wantContains := bmA.containsRect(qRect)
		if gotContains != wantContains {
			t.Fatalf("ContainsRect(%v) = %v, want %v (rects=%v)", qRect, gotContains, wantContains, regA.Rects())
		}
		gotOverlaps := regA.OverlapsRect(qRect)
		wantOverlaps := bmA.overlapsRect(qRect)
		if gotOverlaps != wantOverlaps {
			t.Fatalf("OverlapsRect(%v) = %v, want %v (rects=%v)", qRect, gotOverlaps, wantOverlaps, regA.Rects())
		}

		// Multi-band ContainsRect coverage signal
		multiBandHit := gotContains && func() bool {
			for _, rc := range regA.Rects() {
				if intRectContains(rc, qRect) {
					return false
				}
			}
			return true
		}()
		t.Sometimes("multi_band_contains_rect", multiBandHit)
		t.CoverBool("contains_rect", 5, 50, gotContains)
		t.CoverBool("overlaps_rect", 20, 10, gotOverlaps)

		// Binary boolean operations + aliasing + Equal
		bmU := bmA.union(bmB)
		out.Union(&regA, &regB, &sc)
		assertIntRegionMatchesBitmap(t, "Union", &out, bmU)
		if out.Equal(&regA) != (bmU == bmA) {
			t.Fatalf("Equal mismatch after Union")
		}
		alias := regA.Clone()
		alias.Union(&alias, &regB, &sc)
		if !alias.Equal(&out) || alias.Validate() != nil {
			t.Fatalf("aliased Union mismatch")
		}

		bmS := bmA.subtract(bmB)
		out.Subtract(&regA, &regB, &sc)
		assertIntRegionMatchesBitmap(t, "Subtract", &out, bmS)
		alias = regA.Clone()
		alias.Subtract(&alias, &regB, &sc)
		if !alias.Equal(&out) || alias.Validate() != nil {
			t.Fatalf("aliased Subtract mismatch")
		}

		bmI := bmA.intersect(bmB)
		out.Intersect(&regA, &regB, &sc)
		assertIntRegionMatchesBitmap(t, "Intersect", &out, bmI)
		alias = regA.Clone()
		alias.Intersect(&alias, &regB, &sc)
		if !alias.Equal(&out) || alias.Validate() != nil {
			t.Fatalf("aliased Intersect mismatch")
		}

		bmX := bmA.xor(bmB)
		out.Xor(&regA, &regB, &sc)
		assertIntRegionMatchesBitmap(t, "Xor", &out, bmX)
		alias = regA.Clone()
		alias.Xor(&alias, &regB, &sc)
		if !alias.Equal(&out) || alias.Validate() != nil {
			t.Fatalf("aliased Xor mismatch")
		}

		// Single-rect mutations
		bmOp := bitmapFromRect(opRect)
		rMut := regA.Clone()
		rMut.UnionRect(opRect, &sc)
		assertIntRegionMatchesBitmap(t, "UnionRect", &rMut, bmA.union(bmOp))

		rMut = regA.Clone()
		rMut.SubtractRect(opRect, &sc)
		assertIntRegionMatchesBitmap(t, "SubtractRect", &rMut, bmA.subtract(bmOp))

		rMut = regA.Clone()
		rMut.IntersectRect(opRect, &sc)
		assertIntRegionMatchesBitmap(t, "IntersectRect", &rMut, bmA.intersect(bmOp))

		// SubtractRects
		out.SubtractRects(base, occs, &sc)
		bmSub := bitmapFromRect(base).subtract(bitmapFromRects(occs))
		assertIntRegionMatchesBitmap(t, "SubtractRects", &out, bmSub)
		t.Cover("subtract_rects_nonempty", 30, !out.Empty())
		t.Cover("subtract_rects_many_occs", 20, len(occs) > 4)

		// Translate (verified via shifting every source rect)
		shiftedSrc := make([]image.Rectangle, 0, len(rsA))
		for _, rc := range rsA {
			if !rc.Empty() {
				shiftedSrc = append(shiftedSrc, rc.Add(image.Pt(dx, dy)))
			}
		}
		var wantTrans IntRegion
		wantTrans.SetRects(shiftedSrc, &sc)
		gotTrans := regA.Clone()
		gotTrans.Translate(dx, dy)
		if err := gotTrans.Validate(); err != nil {
			t.Fatalf("Translate Validate: %v", err)
		}
		if !gotTrans.Equal(&wantTrans) {
			t.Fatalf("Translate(%d,%d) got %v, want %v", dx, dy, gotTrans.Rects(), wantTrans.Rects())
		}
	}, homun.WithChecks(250), homun.WithStrictCoverage())
}

func TestIntRegionAlgebraicLawsHomun(t *testing.T) {
	t.Parallel()
	homun.Check(t, func(t *homun.T) {
		rsA := t.Draw("rsA", gen.SliceOf(genWideIntRect(), 0, 12))
		rsB := t.Draw("rsB", gen.SliceOf(genWideIntRect(), 0, 12))
		rsC := t.Draw("rsC", gen.SliceOf(genWideIntRect(), 0, 12))
		permA := t.Draw("permA", gen.Permutation(rsA))
		base := t.Draw("base", genWideIntRect())
		occs := t.Draw("occs", gen.SliceOf(genWideIntRect(), 0, 10))
		permOccs := t.Draw("permOccs", gen.Permutation(occs))

		var sc IntScratch
		var a, b, c, pA, lhs, rhs, tmp1, tmp2 IntRegion
		a.SetRects(rsA, &sc)
		b.SetRects(rsB, &sc)
		c.SetRects(rsC, &sc)
		pA.SetRects(permA, &sc)

		for _, r := range []*IntRegion{&a, &b, &c, &pA} {
			if err := r.Validate(); err != nil {
				t.Fatalf("Validate: %v", err)
			}
		}

		// Order independence of SetRects and SubtractRects.
		if !a.Equal(&pA) {
			t.Fatalf("SetRects order-dependent: %v != %v", a.Rects(), pA.Rects())
		}
		lhs.SubtractRects(base, occs, &sc)
		rhs.SubtractRects(base, permOccs, &sc)
		if lhs.Validate() != nil || rhs.Validate() != nil || !lhs.Equal(&rhs) {
			t.Fatalf("SubtractRects order-dependent: %v != %v", lhs.Rects(), rhs.Rects())
		}

		// Commutativity: Union, Intersect, Xor.
		lhs.Union(&a, &b, &sc)
		rhs.Union(&b, &a, &sc)
		if !lhs.Equal(&rhs) {
			t.Fatalf("Union not commutative")
		}
		lhs.Intersect(&a, &b, &sc)
		rhs.Intersect(&b, &a, &sc)
		if !lhs.Equal(&rhs) {
			t.Fatalf("Intersect not commutative")
		}
		lhs.Xor(&a, &b, &sc)
		rhs.Xor(&b, &a, &sc)
		if !lhs.Equal(&rhs) {
			t.Fatalf("Xor not commutative")
		}

		// Associativity: Union, Intersect, Xor.
		tmp1.Union(&a, &b, &sc)
		lhs.Union(&tmp1, &c, &sc)
		tmp2.Union(&b, &c, &sc)
		rhs.Union(&a, &tmp2, &sc)
		if !lhs.Equal(&rhs) {
			t.Fatalf("Union not associative")
		}

		tmp1.Intersect(&a, &b, &sc)
		lhs.Intersect(&tmp1, &c, &sc)
		tmp2.Intersect(&b, &c, &sc)
		rhs.Intersect(&a, &tmp2, &sc)
		if !lhs.Equal(&rhs) {
			t.Fatalf("Intersect not associative")
		}

		tmp1.Xor(&a, &b, &sc)
		lhs.Xor(&tmp1, &c, &sc)
		tmp2.Xor(&b, &c, &sc)
		rhs.Xor(&a, &tmp2, &sc)
		if !lhs.Equal(&rhs) {
			t.Fatalf("Xor not associative")
		}

		// Idempotence & self-cancellation.
		lhs.Union(&a, &a, &sc)
		if !lhs.Equal(&a) {
			t.Fatalf("Union not idempotent")
		}
		lhs.Intersect(&a, &a, &sc)
		if !lhs.Equal(&a) {
			t.Fatalf("Intersect not idempotent")
		}
		lhs.Subtract(&a, &a, &sc)
		if !lhs.Empty() {
			t.Fatalf("Subtract self not empty")
		}
		lhs.Xor(&a, &a, &sc)
		if !lhs.Empty() {
			t.Fatalf("Xor self not empty")
		}

		// Distributivity: A ∩ (B ∪ C) == (A ∩ B) ∪ (A ∩ C) and A ∪ (B ∩ C) == (A ∪ B) ∩ (A ∪ C).
		tmp1.Union(&b, &c, &sc)
		lhs.Intersect(&a, &tmp1, &sc)
		tmp1.Intersect(&a, &b, &sc)
		tmp2.Intersect(&a, &c, &sc)
		rhs.Union(&tmp1, &tmp2, &sc)
		if !lhs.Equal(&rhs) {
			t.Fatalf("Intersect does not distribute over Union")
		}

		tmp1.Intersect(&b, &c, &sc)
		lhs.Union(&a, &tmp1, &sc)
		tmp1.Union(&a, &b, &sc)
		tmp2.Union(&a, &c, &sc)
		rhs.Intersect(&tmp1, &tmp2, &sc)
		if !lhs.Equal(&rhs) {
			t.Fatalf("Union does not distribute over Intersect")
		}

		// De Morgan inside bounding universe U.
		tmp1.Union(&a, &b, &sc)
		u := FromIntRect(tmp1.Bounds())
		lhs.Subtract(&u, &tmp1, &sc) // U \ (A ∪ B)
		tmp1.Subtract(&u, &a, &sc)
		tmp2.Subtract(&u, &b, &sc)
		rhs.Intersect(&tmp1, &tmp2, &sc) // (U \ A) ∩ (U \ B)
		if !lhs.Equal(&rhs) {
			t.Fatalf("De Morgan (union) failed")
		}

		tmp1.Intersect(&a, &b, &sc)
		lhs.Subtract(&u, &tmp1, &sc) // U \ (A ∩ B)
		tmp1.Subtract(&u, &a, &sc)
		tmp2.Subtract(&u, &b, &sc)
		rhs.Union(&tmp1, &tmp2, &sc) // (U \ A) ∪ (U \ B)
		if !lhs.Equal(&rhs) {
			t.Fatalf("De Morgan (intersect) failed")
		}

		// Symmetric difference & Inclusion-Exclusion area law.
		lhs.Xor(&a, &b, &sc)
		tmp1.Subtract(&a, &b, &sc)
		tmp2.Subtract(&b, &a, &sc)
		rhs.Union(&tmp1, &tmp2, &sc)
		if !lhs.Equal(&rhs) {
			t.Fatalf("Xor != (A\\B) ∪ (B\\A)")
		}
		tmp1.Union(&a, &b, &sc)
		tmp2.Intersect(&a, &b, &sc)
		if tmp1.Area() != a.Area()+b.Area()-tmp2.Area() {
			t.Fatalf("inclusion-exclusion area mismatch: %d != %d + %d - %d", tmp1.Area(), a.Area(), b.Area(), tmp2.Area())
		}
		t.Cover("nonempty_intersection", 20, !tmp2.Empty())
	}, homun.WithChecks(200), homun.WithStrictCoverage())
}

// --- Exact half-open coordinate-compressed grid oracle for float64 Region ---

type compressedGrid struct {
	xs, ys []float64
	nx, ny int
}

func buildCompressedGrid(boxLists ...[]Box) compressedGrid {
	var xs, ys []float64
	for _, list := range boxLists {
		for _, b := range list {
			if b.Empty() {
				continue
			}
			b = normalizeBox(b)
			xs = append(xs, b.MinX, b.MaxX)
			ys = append(ys, b.MinY, b.MaxY)
		}
	}
	slices.Sort(xs)
	xs = slices.Compact(xs)
	slices.Sort(ys)
	ys = slices.Compact(ys)
	nx := max(len(xs)-1, 0)
	ny := max(len(ys)-1, 0)
	return compressedGrid{xs: xs, ys: ys, nx: nx, ny: ny}
}

func (g compressedGrid) emptyCells() []bool {
	return make([]bool, g.nx*g.ny)
}

func (g compressedGrid) fillBox(cells []bool, b Box) {
	if b.Empty() || g.nx == 0 || g.ny == 0 {
		return
	}
	b = normalizeBox(b)
	ix0, _ := slices.BinarySearch(g.xs, b.MinX)
	ix1, _ := slices.BinarySearch(g.xs, b.MaxX)
	iy0, _ := slices.BinarySearch(g.ys, b.MinY)
	iy1, _ := slices.BinarySearch(g.ys, b.MaxY)
	for iy := iy0; iy < iy1; iy++ {
		row := iy * g.nx
		for ix := ix0; ix < ix1; ix++ {
			cells[row+ix] = true
		}
	}
}

func (g compressedGrid) fromBoxes(bs []Box) []bool {
	cells := g.emptyCells()
	for _, b := range bs {
		g.fillBox(cells, b)
	}
	return cells
}

func (g compressedGrid) area(cells []bool) float64 {
	var total float64
	for iy := range g.ny {
		h := g.ys[iy+1] - g.ys[iy]
		row := iy * g.nx
		for ix := range g.nx {
			if cells[row+ix] {
				total += (g.xs[ix+1] - g.xs[ix]) * h
			}
		}
	}
	return total
}

func (g compressedGrid) bounds(cells []bool) Box {
	first := true
	var out Box
	for iy := range g.ny {
		row := iy * g.nx
		for ix := range g.nx {
			if !cells[row+ix] {
				continue
			}
			c := Box{MinX: g.xs[ix], MinY: g.ys[iy], MaxX: g.xs[ix+1], MaxY: g.ys[iy+1]}
			if first {
				out = c
				first = false
			} else {
				out = unionBoxBounds(out, c)
			}
		}
	}
	return out
}

func (g compressedGrid) containsBox(cells []bool, b Box) bool {
	if b.Empty() {
		return false
	}
	b = normalizeBox(b)
	ix0, ok0 := slices.BinarySearch(g.xs, b.MinX)
	ix1, ok1 := slices.BinarySearch(g.xs, b.MaxX)
	iy0, ok2 := slices.BinarySearch(g.ys, b.MinY)
	iy1, ok3 := slices.BinarySearch(g.ys, b.MaxY)
	if !ok0 || !ok1 || !ok2 || !ok3 {
		return false
	}
	for iy := iy0; iy < iy1; iy++ {
		row := iy * g.nx
		for ix := ix0; ix < ix1; ix++ {
			if !cells[row+ix] {
				return false
			}
		}
	}
	return true
}

func (g compressedGrid) overlapsBox(cells []bool, b Box) bool {
	if b.Empty() {
		return false
	}
	b = normalizeBox(b)
	ix0, _ := slices.BinarySearch(g.xs, b.MinX)
	ix1, _ := slices.BinarySearch(g.xs, b.MaxX)
	iy0, _ := slices.BinarySearch(g.ys, b.MinY)
	iy1, _ := slices.BinarySearch(g.ys, b.MaxY)
	for iy := iy0; iy < iy1; iy++ {
		row := iy * g.nx
		for ix := ix0; ix < ix1; ix++ {
			if cells[row+ix] {
				return true
			}
		}
	}
	return false
}

func combineCells(a, b []bool, op boolOp) []bool {
	out := make([]bool, len(a))
	for i := range a {
		switch op {
		case opUnion:
			out[i] = a[i] || b[i]
		case opSubtract:
			out[i] = a[i] && !b[i]
		case opIntersect:
			out[i] = a[i] && b[i]
		case opXor:
			out[i] = a[i] != b[i]
		}
	}
	return out
}

var floatCoordPool = []float64{
	-10.5, -5.25, -2.5, -1.1, -0.5, -0.125, 0.0,
	0.125, 0.3333333333333333, 0.5, 1.0, 1.5, 2.75, 4.2, 6.5, 10.25,
}

func genFloatBox() homun.Gen[Box] {
	return homun.Custom(func(s *homun.Source) Box {
		if s.Draw(gen.Chance(1, 14)) {
			// Invalid / empty / special float box
			return s.Draw(gen.OneOf(
				Box{},
				NewBox(1.5, 1.5, 1.5, 4.0),
				NewBox(5.0, 0, 2.0, 4.0),
				NewBox(math.NaN(), 0, 2.0, 4.0),
				NewBox(0, 0, math.Inf(1), 4.0),
				NewBox(math.Inf(-1), 0, 2.0, 4.0),
			))
		}
		ix0 := s.Draw(gen.IntRange(0, len(floatCoordPool)-2))
		ix1 := s.Draw(gen.IntRange(ix0+1, len(floatCoordPool)-1))
		iy0 := s.Draw(gen.IntRange(0, len(floatCoordPool)-2))
		iy1 := s.Draw(gen.IntRange(iy0+1, len(floatCoordPool)-1))
		x0 := floatCoordPool[ix0]
		if x0 == 0 && s.Draw(gen.Chance(1, 4)) {
			x0 = math.Copysign(0, -1) // inject -0.0 to verify normalization
		}
		return NewBox(x0, floatCoordPool[iy0], floatCoordPool[ix1], floatCoordPool[iy1])
	})
}

func assertFloatRegionMatchesGrid(t *homun.T, label string, r *Region, g compressedGrid, want []bool) {
	if err := r.Validate(); err != nil {
		t.Fatalf("%s: Validate failed: %v (rects=%+v)", label, err, r.Rects())
	}
	got := g.fromBoxes(r.Rects())
	if !slices.Equal(got, want) {
		t.Fatalf("%s: compressed-grid mismatch (rects=%+v)", label, r.Rects())
	}
	if gotBounds, wantBounds := r.Bounds(), g.bounds(want); gotBounds != wantBounds {
		t.Fatalf("%s: Bounds=%+v, want %+v", label, gotBounds, wantBounds)
	}
	gotArea, wantArea := r.Area(), g.area(want)
	if math.Abs(gotArea-wantArea) > 1e-9*(1+wantArea) {
		t.Fatalf("%s: Area=%v, want %v", label, gotArea, wantArea)
	}
	wantEmpty := !slices.Contains(want, true)
	if r.Empty() != wantEmpty {
		t.Fatalf("%s: Empty=%v, want %v", label, r.Empty(), wantEmpty)
	}
}

func TestFloatRegionCoordCompressedOracleHomun(t *testing.T) {
	t.Parallel()
	homun.Check(t, func(t *homun.T) {
		bsA := t.Draw("bsA", gen.SliceOf(genFloatBox(), 0, 12))
		bsB := t.Draw("bsB", gen.SliceOf(genFloatBox(), 0, 12))
		qBox := t.Draw("qBox", genFloatBox())
		opBox := t.Draw("opBox", genFloatBox())
		base := t.Draw("base", genFloatBox())
		occs := t.Draw("occs", gen.SliceOf(genFloatBox(), 0, 10))

		grid := buildCompressedGrid(bsA, bsB, []Box{qBox, opBox, base}, occs)

		var sc Scratch
		var regA, regB, out Region
		regA.SetRects(bsA, &sc)
		regB.SetRects(bsB, &sc)

		cellsA := grid.fromBoxes(bsA)
		cellsB := grid.fromBoxes(bsB)
		assertFloatRegionMatchesGrid(t, "SetRects(A)", &regA, grid, cellsA)
		assertFloatRegionMatchesGrid(t, "SetRects(B)", &regB, grid, cellsB)

		// Verify ContainsPoint on every cell midpoint AND lower-left corner (exact half-open edges),
		// plus outside upper/right boundaries!
		for iy := range grid.ny {
			midY := 0.5 * (grid.ys[iy] + grid.ys[iy+1])
			cornerY := grid.ys[iy]
			row := iy * grid.nx
			for ix := range grid.nx {
				want := cellsA[row+ix]
				midX := 0.5 * (grid.xs[ix] + grid.xs[ix+1])
				cornerX := grid.xs[ix]
				if got := regA.ContainsPoint(midX, midY); got != want {
					t.Fatalf("ContainsPoint midpoint (%v,%v) = %v, want %v", midX, midY, got, want)
				}
				if got := regA.ContainsPoint(cornerX, cornerY); got != want {
					t.Fatalf("ContainsPoint min-corner (%v,%v) = %v, want %v", cornerX, cornerY, got, want)
				}
			}
			// Rightmost outer edge must never be contained (half-open).
			if grid.nx > 0 && regA.ContainsPoint(grid.xs[grid.nx], midY) {
				t.Fatalf("ContainsPoint on outer MaxX=%v unexpectedly true", grid.xs[grid.nx])
			}
		}
		if grid.nx > 0 && grid.ny > 0 {
			if regA.ContainsPoint(grid.xs[0], grid.ys[grid.ny]) {
				t.Fatalf("ContainsPoint on outer MaxY=%v unexpectedly true", grid.ys[grid.ny])
			}
		}

		// ContainsRect & OverlapsRect
		gotContains := regA.ContainsRect(qBox)
		wantContains := grid.containsBox(cellsA, qBox)
		if gotContains != wantContains {
			t.Fatalf("ContainsRect(%+v) = %v, want %v (rects=%+v)", qBox, gotContains, wantContains, regA.Rects())
		}
		gotOverlaps := regA.OverlapsRect(qBox)
		wantOverlaps := grid.overlapsBox(cellsA, qBox)
		if gotOverlaps != wantOverlaps {
			t.Fatalf("OverlapsRect(%+v) = %v, want %v (rects=%+v)", qBox, gotOverlaps, wantOverlaps, regA.Rects())
		}
		floatMultiBandHit := gotContains && func() bool {
			for _, rc := range regA.Rects() {
				if boxContainsRaw(rc, qBox) {
					return false
				}
			}
			return true
		}()
		t.Sometimes("float_multi_band_contains_rect", floatMultiBandHit)
		t.CoverBool("float_contains_rect", 5, 40, gotContains)
		t.CoverBool("float_overlaps_rect", 20, 10, gotOverlaps)

		// All 4 binary operations + Equal + aliasing
		for _, tc := range []struct {
			name string
			op   boolOp
			fn   func(dst, a, b *Region)
		}{
			{"Union", opUnion, func(d, a, b *Region) { d.Union(a, b, &sc) }},
			{"Subtract", opSubtract, func(d, a, b *Region) { d.Subtract(a, b, &sc) }},
			{"Intersect", opIntersect, func(d, a, b *Region) { d.Intersect(a, b, &sc) }},
			{"Xor", opXor, func(d, a, b *Region) { d.Xor(a, b, &sc) }},
		} {
			wantCells := combineCells(cellsA, cellsB, tc.op)
			tc.fn(&out, &regA, &regB)
			assertFloatRegionMatchesGrid(t, tc.name, &out, grid, wantCells)
			if out.Equal(&regA) != slices.Equal(wantCells, cellsA) {
				t.Fatalf("%s: Equal mismatch", tc.name)
			}
			alias := regA.Clone()
			tc.fn(&alias, &alias, &regB)
			if !alias.Equal(&out) || alias.Validate() != nil {
				t.Fatalf("%s: aliased mismatch", tc.name)
			}
		}

		// Single-rect mutations
		cellsOp := grid.fromBoxes([]Box{opBox})
		rMut := regA.Clone()
		rMut.UnionRect(opBox, &sc)
		assertFloatRegionMatchesGrid(t, "UnionRect", &rMut, grid, combineCells(cellsA, cellsOp, opUnion))

		rMut = regA.Clone()
		rMut.SubtractRect(opBox, &sc)
		assertFloatRegionMatchesGrid(t, "SubtractRect", &rMut, grid, combineCells(cellsA, cellsOp, opSubtract))

		rMut = regA.Clone()
		rMut.IntersectRect(opBox, &sc)
		assertFloatRegionMatchesGrid(t, "IntersectRect", &rMut, grid, combineCells(cellsA, cellsOp, opIntersect))

		// SubtractRects
		out.SubtractRects(base, occs, &sc)
		wantSub := combineCells(grid.fromBoxes([]Box{base}), grid.fromBoxes(occs), opSubtract)
		assertFloatRegionMatchesGrid(t, "SubtractRects", &out, grid, wantSub)
		t.Cover("float_subtract_rects_nonempty", 25, !out.Empty())
	}, homun.WithChecks(250), homun.WithStrictCoverage())
}

func TestFloatRegionAlgebraicLawsHomun(t *testing.T) {
	t.Parallel()
	homun.Check(t, func(t *homun.T) {
		bsA := t.Draw("bsA", gen.SliceOf(genFloatBox(), 0, 10))
		bsB := t.Draw("bsB", gen.SliceOf(genFloatBox(), 0, 10))
		bsC := t.Draw("bsC", gen.SliceOf(genFloatBox(), 0, 10))
		permA := t.Draw("permA", gen.Permutation(bsA))
		base := t.Draw("base", genFloatBox())
		occs := t.Draw("occs", gen.SliceOf(genFloatBox(), 0, 10))
		permOccs := t.Draw("permOccs", gen.Permutation(occs))

		var sc Scratch
		var a, b, c, pA, lhs, rhs, tmp1, tmp2 Region
		a.SetRects(bsA, &sc)
		b.SetRects(bsB, &sc)
		c.SetRects(bsC, &sc)
		pA.SetRects(permA, &sc)

		// Order independence
		if !a.Equal(&pA) {
			t.Fatalf("Region.SetRects order-dependent")
		}
		lhs.SubtractRects(base, occs, &sc)
		rhs.SubtractRects(base, permOccs, &sc)
		if lhs.Validate() != nil || rhs.Validate() != nil || !lhs.Equal(&rhs) {
			t.Fatalf("Region.SubtractRects order-dependent")
		}

		// Commutativity
		lhs.Union(&a, &b, &sc)
		rhs.Union(&b, &a, &sc)
		if !lhs.Equal(&rhs) {
			t.Fatalf("Region.Union not commutative")
		}
		lhs.Intersect(&a, &b, &sc)
		rhs.Intersect(&b, &a, &sc)
		if !lhs.Equal(&rhs) {
			t.Fatalf("Region.Intersect not commutative")
		}
		lhs.Xor(&a, &b, &sc)
		rhs.Xor(&b, &a, &sc)
		if !lhs.Equal(&rhs) {
			t.Fatalf("Region.Xor not commutative")
		}

		// Associativity
		tmp1.Union(&a, &b, &sc)
		lhs.Union(&tmp1, &c, &sc)
		tmp2.Union(&b, &c, &sc)
		rhs.Union(&a, &tmp2, &sc)
		if !lhs.Equal(&rhs) {
			t.Fatalf("Region.Union not associative")
		}
		tmp1.Intersect(&a, &b, &sc)
		lhs.Intersect(&tmp1, &c, &sc)
		tmp2.Intersect(&b, &c, &sc)
		rhs.Intersect(&a, &tmp2, &sc)
		if !lhs.Equal(&rhs) {
			t.Fatalf("Region.Intersect not associative")
		}
		tmp1.Xor(&a, &b, &sc)
		lhs.Xor(&tmp1, &c, &sc)
		tmp2.Xor(&b, &c, &sc)
		rhs.Xor(&a, &tmp2, &sc)
		if !lhs.Equal(&rhs) {
			t.Fatalf("Region.Xor not associative")
		}

		// Idempotence & self-cancellation
		lhs.Union(&a, &a, &sc)
		if !lhs.Equal(&a) {
			t.Fatalf("Region.Union not idempotent")
		}
		lhs.Intersect(&a, &a, &sc)
		if !lhs.Equal(&a) {
			t.Fatalf("Region.Intersect not idempotent")
		}
		lhs.Subtract(&a, &a, &sc)
		if !lhs.Empty() {
			t.Fatalf("Region.Subtract self not empty")
		}
		lhs.Xor(&a, &a, &sc)
		if !lhs.Empty() {
			t.Fatalf("Region.Xor self not empty")
		}

		// Distributivity
		tmp1.Union(&b, &c, &sc)
		lhs.Intersect(&a, &tmp1, &sc)
		tmp1.Intersect(&a, &b, &sc)
		tmp2.Intersect(&a, &c, &sc)
		rhs.Union(&tmp1, &tmp2, &sc)
		if !lhs.Equal(&rhs) {
			t.Fatalf("Region.Intersect does not distribute over Union")
		}
		tmp1.Intersect(&b, &c, &sc)
		lhs.Union(&a, &tmp1, &sc)
		tmp1.Union(&a, &b, &sc)
		tmp2.Union(&a, &c, &sc)
		rhs.Intersect(&tmp1, &tmp2, &sc)
		if !lhs.Equal(&rhs) {
			t.Fatalf("Region.Union does not distribute over Intersect")
		}

		// De Morgan inside bounding universe U
		tmp1.Union(&a, &b, &sc)
		u := FromBox(tmp1.Bounds())
		lhs.Subtract(&u, &tmp1, &sc)
		tmp1.Subtract(&u, &a, &sc)
		tmp2.Subtract(&u, &b, &sc)
		rhs.Intersect(&tmp1, &tmp2, &sc)
		if !lhs.Equal(&rhs) {
			t.Fatalf("Region De Morgan (union) failed")
		}

		// Translate with exact dyadic shift preserves validity and shifted geometry.
		dx := float64(t.Draw("dx", gen.IntRange(-8, 8))) * 0.25
		dy := float64(t.Draw("dy", gen.IntRange(-8, 8))) * 0.25
		tr := a.Clone()
		tr.Translate(dx, dy)
		if err := tr.Validate(); err != nil {
			t.Fatalf("Region.Translate Validate: %v", err)
		}
		// Spot-check shifted membership for each rect's midpoint.
		for _, rc := range a.Rects() {
			mx := 0.5 * (rc.MinX + rc.MaxX)
			my := 0.5 * (rc.MinY + rc.MaxY)
			if !tr.ContainsPoint(mx+dx, my+dy) {
				t.Fatalf("shifted midpoint (%v,%v) not contained after Translate(%v,%v)", mx+dx, my+dy, dx, dy)
			}
		}
		t.Cover("float_nonempty_region", 40, !a.Empty())
	}, homun.WithChecks(200), homun.WithStrictCoverage())
}
