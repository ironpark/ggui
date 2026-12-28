package region

import (
	"cmp"
	"image"
	"math"
	"slices"
)

type boolOp uint8

const (
	opUnion boolOp = iota
	opSubtract
	opIntersect
	opXor
)

type invariantError string

func (e invariantError) Error() string { return string(e) }

type intRun struct {
	start, end int
	bounds     image.Rectangle
}

// IntScratch holds reusable pointer-free scratch buffers for [IntRegion]
// operations. Passing a warm *IntScratch eliminates steady-state heap
// allocations across Union, Subtract, Intersect, Xor, SetRects, and
// SubtractRects. A nil *IntScratch is always valid and allocates temporary
// buffers as needed.
type IntScratch struct {
	out   []image.Rectangle
	bufA  []image.Rectangle
	bufB  []image.Rectangle
	runsA []intRun
	runsB []intRun
}

// Reset clears scratch slice lengths while retaining backing capacities.
func (s *IntScratch) Reset() {
	if s == nil {
		return
	}
	s.out = s.out[:0]
	s.bufA = s.bufA[:0]
	s.bufB = s.bufB[:0]
	s.runsA = s.runsA[:0]
	s.runsB = s.runsB[:0]
}

// IntRegion is a canonical Y-X banded set of integer half-open rectangles
// [Min.X, Max.X) x [Min.Y, Max.Y). The zero value is a valid empty region.
type IntRegion struct {
	rects  []image.Rectangle
	bounds image.Rectangle
}

// FromIntRect returns an [IntRegion] containing rect, or an empty region if
// rect is empty.
func FromIntRect(rect image.Rectangle) IntRegion {
	var r IntRegion
	r.SetRect(rect)
	return r
}

// Reset empties the region while retaining backing slice capacity.
func (r *IntRegion) Reset() {
	r.rects = r.rects[:0]
	r.bounds = image.Rectangle{}
}

// SetRect replaces the region with the single rectangle rect, or empties it if
// rect is empty.
func (r *IntRegion) SetRect(rect image.Rectangle) {
	if rect.Empty() {
		r.Reset()
		return
	}
	r.rects = append(r.rects[:0], rect)
	r.bounds = rect
}

// CopyFrom replaces r with a copy of src, reusing r's backing capacity.
func (r *IntRegion) CopyFrom(src *IntRegion) {
	if r == src {
		return
	}
	if src == nil || len(src.rects) == 0 {
		r.Reset()
		return
	}
	r.copySlice(src.rects, src.bounds)
}

func (r *IntRegion) copySlice(src []image.Rectangle, bounds image.Rectangle) {
	if len(src) == 0 {
		r.Reset()
		return
	}
	r.rects = append(r.rects[:0], src...)
	r.bounds = bounds
}

// SetRects canonicalizes an arbitrary (possibly unsorted, overlapping,
// touching, or empty) slice of rectangles into r without mutating rects.
func (r *IntRegion) SetRects(rects []image.Rectangle, scratch *IntScratch) {
	if len(rects) == 0 {
		r.Reset()
		return
	}
	if scratch == nil {
		var local IntScratch
		scratch = &local
	}
	buf := scratch.bufB[:0]
	for _, rc := range rects {
		if !rc.Empty() {
			buf = append(buf, rc)
		}
	}
	scratch.bufB = buf
	switch len(buf) {
	case 0:
		r.Reset()
		return
	case 1:
		r.SetRect(buf[0])
		return
	}
	r.canonicalizeIntBuf(scratch)
}

// canonicalizeIntBuf turns scratch.bufB (non-empty valid rects) into a
// canonical Y-X banded region in r.
func (r *IntRegion) canonicalizeIntBuf(scratch *IntScratch) {
	srcBuf, srcRuns := canonicalizeIntRuns(scratch)
	if len(srcRuns) == 1 {
		r.copySlice(srcBuf, srcRuns[0].bounds)
		scratch.bufA = srcBuf[:0]
		scratch.runsA = srcRuns[:0]
		return
	}
	dstBuf := scratch.bufB[:0]
	dstRuns := scratch.runsB[:0]
	for len(srcRuns) > 1 {
		if len(srcRuns) == 2 {
			a, b := srcRuns[0], srcRuns[1]
			r.rects = mergeTwoIntRuns(r.rects[:0], srcBuf[a.start:a.end], a.bounds, srcBuf[b.start:b.end], b.bounds)
			r.bounds = unionIntBounds(a.bounds, b.bounds)
			break
		}
		dstBuf = dstBuf[:0]
		dstRuns = dstRuns[:0]
		for i := 0; i < len(srcRuns); i += 2 {
			if i+1 == len(srcRuns) {
				a := srcRuns[i]
				start := len(dstBuf)
				dstBuf = append(dstBuf, srcBuf[a.start:a.end]...)
				dstRuns = append(dstRuns, intRun{start: start, end: len(dstBuf), bounds: a.bounds})
				continue
			}
			a, b := srcRuns[i], srcRuns[i+1]
			start := len(dstBuf)
			dstBuf = mergeTwoIntRuns(dstBuf, srcBuf[a.start:a.end], a.bounds, srcBuf[b.start:b.end], b.bounds)
			dstRuns = append(dstRuns, intRun{start: start, end: len(dstBuf), bounds: unionIntBounds(a.bounds, b.bounds)})
		}
		srcBuf, dstBuf = dstBuf, srcBuf
		srcRuns, dstRuns = dstRuns, srcRuns
	}
	scratch.bufA, scratch.bufB = srcBuf[:0], dstBuf[:0]
	scratch.runsA, scratch.runsB = srcRuns[:0], dstRuns[:0]
}

// canonicalizeIntRuns sorts scratch.bufB by (Min.Y, Max.Y, Min.X, Max.X) and
// greedily packs non-Y-overlapping canonical runs into scratch.bufA / runsA.
func canonicalizeIntRuns(scratch *IntScratch) ([]image.Rectangle, []intRun) {
	in := scratch.bufB
	if !isIntRectsSorted(in) {
		slices.SortFunc(in, cmpIntRect)
	}
	out := scratch.bufA[:0]
	runs := scratch.runsA[:0]

	first := in[0]
	out = append(out, first)
	runStart := 0
	prevBand := -1
	curBand := 0
	curY0, curY1 := first.Min.Y, first.Max.Y
	runBounds := first

	for _, rc := range in[1:] {
		if rc.Min.Y == curY0 && rc.Max.Y == curY1 {
			last := &out[len(out)-1]
			if rc.Min.X <= last.Max.X {
				if rc.Max.X > last.Max.X {
					last.Max.X = rc.Max.X
				}
			} else {
				out = append(out, rc)
			}
			if rc.Max.X > runBounds.Max.X {
				runBounds.Max.X = rc.Max.X
			}
		} else if rc.Min.Y >= curY1 {
			out, prevBand = coalesceIntBand(out, prevBand, curBand)
			curBand = len(out)
			out = append(out, rc)
			curY0, curY1 = rc.Min.Y, rc.Max.Y
			runBounds = unionIntBounds(runBounds, rc)
		} else {
			out, _ = coalesceIntBand(out, prevBand, curBand)
			runs = append(runs, intRun{start: runStart, end: len(out), bounds: runBounds})
			runStart = len(out)
			prevBand = -1
			curBand = runStart
			out = append(out, rc)
			curY0, curY1 = rc.Min.Y, rc.Max.Y
			runBounds = rc
		}
	}
	out, _ = coalesceIntBand(out, prevBand, curBand)
	runs = append(runs, intRun{start: runStart, end: len(out), bounds: runBounds})
	scratch.bufA = out
	scratch.runsA = runs
	return out, runs
}

// canonicalizeIntToScratch canonicalizes scratch.bufB (non-empty valid rects)
// into a single canonical slice and returns it along with its tight bounds.
// The returned slice aliases scratch.bufA or scratch.bufB and stays valid until
// the next scratch mutation.
func canonicalizeIntToScratch(scratch *IntScratch) ([]image.Rectangle, image.Rectangle) {
	srcBuf, srcRuns := canonicalizeIntRuns(scratch)
	dstBuf := scratch.bufB[:0]
	dstRuns := scratch.runsB[:0]
	for len(srcRuns) > 1 {
		dstBuf = dstBuf[:0]
		dstRuns = dstRuns[:0]
		for i := 0; i < len(srcRuns); i += 2 {
			if i+1 == len(srcRuns) {
				a := srcRuns[i]
				start := len(dstBuf)
				dstBuf = append(dstBuf, srcBuf[a.start:a.end]...)
				dstRuns = append(dstRuns, intRun{start: start, end: len(dstBuf), bounds: a.bounds})
				continue
			}
			a, b := srcRuns[i], srcRuns[i+1]
			start := len(dstBuf)
			dstBuf = mergeTwoIntRuns(dstBuf, srcBuf[a.start:a.end], a.bounds, srcBuf[b.start:b.end], b.bounds)
			dstRuns = append(dstRuns, intRun{start: start, end: len(dstBuf), bounds: unionIntBounds(a.bounds, b.bounds)})
		}
		srcBuf, dstBuf = dstBuf, srcBuf
		srcRuns, dstRuns = dstRuns, srcRuns
	}
	bounds := srcRuns[0].bounds
	scratch.bufA, scratch.bufB = srcBuf, dstBuf[:0]
	scratch.runsA, scratch.runsB = srcRuns[:0], dstRuns[:0]
	return srcBuf, bounds
}

// Union sets r to the union of a and b (a ∪ b). r may alias a or b.
func (r *IntRegion) Union(a, b *IntRegion, scratch *IntScratch) {
	r.applyOp(a, b, opUnion, scratch)
}

// Subtract sets r to the set difference of a and b (a \ b). r may alias a or b.
func (r *IntRegion) Subtract(a, b *IntRegion, scratch *IntScratch) {
	r.applyOp(a, b, opSubtract, scratch)
}

// Intersect sets r to the intersection of a and b (a ∩ b). r may alias a or b.
func (r *IntRegion) Intersect(a, b *IntRegion, scratch *IntScratch) {
	r.applyOp(a, b, opIntersect, scratch)
}

// Xor sets r to the symmetric difference of a and b (a ⊕ b). r may alias a or b.
func (r *IntRegion) Xor(a, b *IntRegion, scratch *IntScratch) {
	r.applyOp(a, b, opXor, scratch)
}

// UnionRect merges rect into r (r = r ∪ rect).
func (r *IntRegion) UnionRect(rect image.Rectangle, scratch *IntScratch) {
	if rect.Empty() {
		return
	}
	if len(r.rects) == 0 {
		r.SetRect(rect)
		return
	}
	if intRectContains(rect, r.bounds) {
		r.SetRect(rect)
		return
	}
	if len(r.rects) == 1 && intRectContains(r.rects[0], rect) {
		return
	}
	if r.bounds.Max.Y < rect.Min.Y {
		r.rects = append(r.rects, rect)
		r.bounds = unionIntBounds(r.bounds, rect)
		return
	}
	var out []image.Rectangle
	if scratch != nil {
		out = scratch.out[:0]
	}
	if rect.Max.Y < r.bounds.Min.Y {
		out = append(out, rect)
		out = append(out, r.rects...)
	} else {
		var one [1]image.Rectangle
		one[0] = rect
		out = sweepIntOp(out, r.rects, one[:], opUnion)
	}
	if scratch != nil {
		scratch.out = r.rects[:0]
	}
	r.rects = out
	r.bounds = unionIntBounds(r.bounds, rect)
}

// SubtractRect removes rect from r (r = r \ rect).
func (r *IntRegion) SubtractRect(rect image.Rectangle, scratch *IntScratch) {
	if rect.Empty() || len(r.rects) == 0 || !intRectsOverlap(r.bounds, rect) {
		return
	}
	if intRectContains(rect, r.bounds) {
		r.Reset()
		return
	}
	if len(r.rects) == 1 {
		r.setDiffSingleInt(r.rects[0], r.rects[0].Intersect(rect))
		return
	}
	var out []image.Rectangle
	if scratch != nil {
		out = scratch.out[:0]
	}
	var one [1]image.Rectangle
	one[0] = rect
	out = sweepIntOp(out, r.rects, one[:], opSubtract)
	if scratch != nil {
		scratch.out = r.rects[:0]
	}
	r.rects = out
	r.bounds = computeIntBounds(r.rects)
}

// SubtractRects sets r to base minus the union of occluders. It provides a
// direct fast path for clipping a base rectangle against occluding layers
// without mutating occluders.
func (r *IntRegion) SubtractRects(base image.Rectangle, occluders []image.Rectangle, scratch *IntScratch) {
	if base.Empty() {
		r.Reset()
		return
	}
	if len(occluders) == 0 {
		r.SetRect(base)
		return
	}
	if scratch == nil {
		var local IntScratch
		scratch = &local
	}
	clipped := scratch.bufB[:0]
	for _, occ := range occluders {
		if occ.Empty() || !intRectsOverlap(base, occ) {
			continue
		}
		if intRectContains(occ, base) {
			scratch.bufB = clipped[:0]
			r.Reset()
			return
		}
		clipped = append(clipped, base.Intersect(occ))
	}
	scratch.bufB = clipped
	switch len(clipped) {
	case 0:
		r.SetRect(base)
		return
	case 1:
		r.setDiffSingleInt(base, clipped[0])
		scratch.bufB = clipped[:0]
		return
	}
	if len(clipped) <= 4 {
		r.SetRect(base)
		for _, c := range clipped {
			r.SubtractRect(c, scratch)
			if len(r.rects) == 0 {
				break
			}
		}
		scratch.bufB = clipped[:0]
		return
	}
	occRects, _ := canonicalizeIntToScratch(scratch)
	var baseArr [1]image.Rectangle
	baseArr[0] = base
	r.rects = sweepIntOp(r.rects[:0], baseArr[:], occRects, opSubtract)
	r.bounds = computeIntBounds(r.rects)
	scratch.bufA = scratch.bufA[:0]
	scratch.bufB = scratch.bufB[:0]
}

// setDiffSingleInt sets r to base \ cut, where cut is non-empty and contained
// within base.
func (r *IntRegion) setDiffSingleInt(base, cut image.Rectangle) {
	out := r.rects[:0]
	if base.Min.Y < cut.Min.Y {
		out = append(out, image.Rectangle{
			Min: base.Min,
			Max: image.Point{X: base.Max.X, Y: cut.Min.Y},
		})
	}
	if base.Min.X < cut.Min.X {
		out = append(out, image.Rectangle{
			Min: image.Point{X: base.Min.X, Y: cut.Min.Y},
			Max: image.Point{X: cut.Min.X, Y: cut.Max.Y},
		})
	}
	if cut.Max.X < base.Max.X {
		out = append(out, image.Rectangle{
			Min: image.Point{X: cut.Max.X, Y: cut.Min.Y},
			Max: image.Point{X: base.Max.X, Y: cut.Max.Y},
		})
	}
	if cut.Max.Y < base.Max.Y {
		out = append(out, image.Rectangle{
			Min: image.Point{X: base.Min.X, Y: cut.Max.Y},
			Max: base.Max,
		})
	}
	r.rects = out
	r.bounds = computeIntBounds(r.rects)
}

// IntersectRect clips r in place to rect (r = r ∩ rect).
func (r *IntRegion) IntersectRect(rect image.Rectangle, _ *IntScratch) {
	if rect.Empty() || len(r.rects) == 0 || !intRectsOverlap(r.bounds, rect) {
		r.Reset()
		return
	}
	if intRectContains(rect, r.bounds) {
		return
	}
	rects := r.rects
	n := len(rects)
	// Find first band with Max.Y > rect.Min.Y.
	lo, hi := 0, n
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if rects[mid].Max.Y > rect.Min.Y {
			hi = mid
		} else {
			lo = mid + 1
		}
	}

	write := 0
	prevBand := -1
	for i := lo; i < n && rects[i].Min.Y < rect.Max.Y; {
		origY0 := rects[i].Min.Y
		origY1 := rects[i].Max.Y
		y0 := max(origY0, rect.Min.Y)
		y1 := min(origY1, rect.Max.Y)
		curBand := write
		for i < n && rects[i].Min.Y == origY0 {
			rc := rects[i]
			i++
			x0 := max(rc.Min.X, rect.Min.X)
			x1 := min(rc.Max.X, rect.Max.X)
			if x0 < x1 {
				rects[write] = image.Rectangle{
					Min: image.Point{X: x0, Y: y0},
					Max: image.Point{X: x1, Y: y1},
				}
				write++
			}
		}
		if write > curBand {
			var trimmed []image.Rectangle
			trimmed, prevBand = coalesceIntBand(rects[:write], prevBand, curBand)
			write = len(trimmed)
		}
	}
	r.rects = rects[:write]
	r.bounds = computeIntBounds(r.rects)
}

// Translate shifts every rectangle in r by (dx, dy) in place. On integer
// overflow, coordinates saturate to [math.MinInt, math.MaxInt], collapsing any
// degenerate spans and preserving the canonical invariant.
func (r *IntRegion) Translate(dx, dy int) {
	if len(r.rects) == 0 || (dx == 0 && dy == 0) {
		return
	}
	b := r.bounds
	bMinX, ov1 := addIntOverflow(b.Min.X, dx)
	bMaxX, ov2 := addIntOverflow(b.Max.X, dx)
	bMinY, ov3 := addIntOverflow(b.Min.Y, dy)
	bMaxY, ov4 := addIntOverflow(b.Max.Y, dy)
	if !ov1 && !ov2 && !ov3 && !ov4 {
		for i := range r.rects {
			r.rects[i].Min.X += dx
			r.rects[i].Min.Y += dy
			r.rects[i].Max.X += dx
			r.rects[i].Max.Y += dy
		}
		r.bounds = image.Rectangle{
			Min: image.Point{X: bMinX, Y: bMinY},
			Max: image.Point{X: bMaxX, Y: bMaxY},
		}
		return
	}
	// Saturating monotonic shift: preserves Y-band ordering while dropping
	// collapsed spans and coalescing any newly touching spans/bands.
	rects := r.rects
	n := len(rects)
	write := 0
	prevBand := -1
	for i := 0; i < n; {
		origY0 := rects[i].Min.Y
		origY1 := rects[i].Max.Y
		y0, _ := addIntOverflow(origY0, dy)
		y1, _ := addIntOverflow(origY1, dy)
		if y0 >= y1 {
			for i < n && rects[i].Min.Y == origY0 {
				i++
			}
			continue
		}
		curBand := write
		for i < n && rects[i].Min.Y == origY0 {
			rc := rects[i]
			i++
			x0, _ := addIntOverflow(rc.Min.X, dx)
			x1, _ := addIntOverflow(rc.Max.X, dx)
			if x0 >= x1 {
				continue
			}
			if write > curBand && x0 <= rects[write-1].Max.X {
				if x1 > rects[write-1].Max.X {
					rects[write-1].Max.X = x1
				}
			} else {
				rects[write] = image.Rectangle{
					Min: image.Point{X: x0, Y: y0},
					Max: image.Point{X: x1, Y: y1},
				}
				write++
			}
		}
		if write > curBand {
			var trimmed []image.Rectangle
			trimmed, prevBand = coalesceIntBand(rects[:write], prevBand, curBand)
			write = len(trimmed)
		}
	}
	r.rects = rects[:write]
	r.bounds = computeIntBounds(r.rects)
}

// ContainsPoint reports whether pt lies inside the region (half-open).
func (r *IntRegion) ContainsPoint(pt image.Point) bool {
	return r.ContainsXY(pt.X, pt.Y)
}

// ContainsXY reports whether (x, y) lies inside the region in O(log N) time.
func (r *IntRegion) ContainsXY(x, y int) bool {
	if r == nil || len(r.rects) == 0 {
		return false
	}
	b := r.bounds
	if x < b.Min.X || x >= b.Max.X || y < b.Min.Y || y >= b.Max.Y {
		return false
	}
	if len(r.rects) == 1 {
		return true
	}
	rects := r.rects
	lo, hi := 0, len(rects)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		rc := rects[mid]
		if rc.Max.Y > y && (rc.Min.Y > y || rc.Max.X > x) {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	if lo == len(rects) {
		return false
	}
	rc := rects[lo]
	return rc.Min.Y <= y && y < rc.Max.Y && rc.Min.X <= x && x < rc.Max.X
}

// ContainsRect reports whether rect is non-empty and every point in rect lies
// inside the region (including across multiple vertically contiguous bands) in
// O(log N + k) time.
func (r *IntRegion) ContainsRect(rect image.Rectangle) bool {
	if r == nil || len(r.rects) == 0 || rect.Empty() {
		return false
	}
	if !intRectContains(r.bounds, rect) {
		return false
	}
	if len(r.rects) == 1 {
		return true
	}
	rects := r.rects
	n := len(rects)
	lo, hi := 0, n
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if rects[mid].Max.Y > rect.Min.Y {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	coveredY := rect.Min.Y
	for i := lo; i < n && coveredY < rect.Max.Y; {
		bandY0 := rects[i].Min.Y
		bandY1 := rects[i].Max.Y
		if bandY0 > coveredY {
			return false
		}
		covered := false
		for i < n && rects[i].Min.Y == bandY0 {
			rc := rects[i]
			i++
			if !covered && rc.Max.X > rect.Min.X {
				if rc.Min.X > rect.Min.X || rc.Max.X < rect.Max.X {
					return false
				}
				if bandY1 >= rect.Max.Y {
					return true
				}
				covered = true
			}
		}
		if !covered {
			return false
		}
		coveredY = bandY1
	}
	return coveredY >= rect.Max.Y
}

// OverlapsRect reports whether rect shares strictly positive area with r in
// O(log N + k) time. Touching edges do not overlap.
func (r *IntRegion) OverlapsRect(rect image.Rectangle) bool {
	if r == nil || len(r.rects) == 0 || rect.Empty() {
		return false
	}
	if !intRectsOverlap(r.bounds, rect) {
		return false
	}
	if len(r.rects) == 1 {
		return true
	}
	rects := r.rects
	n := len(rects)
	lo, hi := 0, n
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if rects[mid].Max.Y > rect.Min.Y {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	for i := lo; i < n && rects[i].Min.Y < rect.Max.Y; i++ {
		rc := rects[i]
		if rc.Min.X < rect.Max.X && rect.Min.X < rc.Max.X {
			return true
		}
	}
	return false
}

// Bounds returns the tight bounding box of the region, or the zero
// image.Rectangle if the region is empty.
func (r *IntRegion) Bounds() image.Rectangle {
	if r == nil {
		return image.Rectangle{}
	}
	return r.bounds
}

// Area returns the exact total pixel area covered by the region.
func (r *IntRegion) Area() int64 {
	if r == nil || len(r.rects) == 0 {
		return 0
	}
	var total int64
	for _, rc := range r.rects {
		total += int64(rc.Max.X-rc.Min.X) * int64(rc.Max.Y-rc.Min.Y)
	}
	return total
}

// Empty reports whether the region contains no rectangles.
func (r *IntRegion) Empty() bool {
	return r == nil || len(r.rects) == 0
}

// Len returns the number of canonical rectangles in the region.
func (r *IntRegion) Len() int {
	if r == nil {
		return 0
	}
	return len(r.rects)
}

// Rects returns the canonical Y-X banded rectangles backing the region. The
// returned slice is valid until the next mutation of r and must not be modified
// by the caller.
func (r *IntRegion) Rects() []image.Rectangle {
	if r == nil {
		return nil
	}
	return r.rects
}

// Equal reports whether r and other represent the exact same 2D point set.
// Because the Y-X banded representation is canonical, this is an exact slice
// comparison.
func (r *IntRegion) Equal(other *IntRegion) bool {
	if r == other {
		return true
	}
	var as, bs []image.Rectangle
	var aBounds, bBounds image.Rectangle
	if r != nil {
		as, aBounds = r.rects, r.bounds
	}
	if other != nil {
		bs, bBounds = other.rects, other.bounds
	}
	if len(as) != len(bs) {
		return false
	}
	if len(as) == 0 {
		return true
	}
	if aBounds != bBounds {
		return false
	}
	return slices.Equal(as, bs)
}

// Clone returns an independent copy of r.
func (r *IntRegion) Clone() IntRegion {
	if r == nil || len(r.rects) == 0 {
		return IntRegion{}
	}
	cp := make([]image.Rectangle, len(r.rects))
	copy(cp, r.rects)
	return IntRegion{rects: cp, bounds: r.bounds}
}

// Validate checks that r satisfies every canonical Y-X banded invariant. It
// returns nil if valid and allocates nothing on valid regions.
func (r *IntRegion) Validate() error {
	if r == nil {
		return nil
	}
	rects := r.rects
	if len(rects) == 0 {
		if r.bounds != (image.Rectangle{}) {
			return invariantError("region: empty IntRegion has non-zero bounds")
		}
		return nil
	}
	minX := rects[0].Min.X
	maxX := rects[0].Max.X
	prevBand := -1
	curBand := 0
	for i, rc := range rects {
		if rc.Min.X >= rc.Max.X || rc.Min.Y >= rc.Max.Y {
			return invariantError("region: IntRegion contains empty or inverted rectangle")
		}
		if rc.Min.X < minX {
			minX = rc.Min.X
		}
		if rc.Max.X > maxX {
			maxX = rc.Max.X
		}
		if i == 0 {
			continue
		}
		if rc.Min.Y == rects[curBand].Min.Y {
			if rc.Max.Y != rects[curBand].Max.Y {
				return invariantError("region: IntRegion Y-band has inconsistent Max.Y")
			}
			if rects[i-1].Max.X == rc.Min.X {
				return invariantError("region: IntRegion Y-band has uncoalesced touching X-spans")
			}
			if rects[i-1].Max.X > rc.Min.X {
				return invariantError("region: IntRegion Y-band has overlapping or unsorted X-spans")
			}
		} else {
			if prevBand >= 0 && intBandsCanCoalesce(rects[prevBand:curBand], rects[curBand:i]) {
				return invariantError("region: IntRegion has uncoalesced adjacent Y-bands")
			}
			if rects[curBand].Max.Y > rc.Min.Y {
				return invariantError("region: IntRegion Y-bands overlap or are unsorted")
			}
			prevBand = curBand
			curBand = i
		}
	}
	if prevBand >= 0 && intBandsCanCoalesce(rects[prevBand:curBand], rects[curBand:]) {
		return invariantError("region: IntRegion has uncoalesced adjacent Y-bands")
	}
	wantBounds := image.Rectangle{
		Min: image.Point{X: minX, Y: rects[0].Min.Y},
		Max: image.Point{X: maxX, Y: rects[len(rects)-1].Max.Y},
	}
	if r.bounds != wantBounds {
		return invariantError("region: IntRegion cached bounds do not match rectangles")
	}
	return nil
}

// --- Internal sweep-line & band helpers ---

func (r *IntRegion) applyOp(a, b *IntRegion, op boolOp, scratch *IntScratch) {
	if a == b {
		switch op {
		case opUnion, opIntersect:
			if r != a {
				r.CopyFrom(a)
			}
		case opSubtract, opXor:
			r.Reset()
		}
		return
	}
	var as, bs []image.Rectangle
	var aBounds, bBounds image.Rectangle
	if a != nil {
		as, aBounds = a.rects, a.bounds
	}
	if b != nil {
		bs, bBounds = b.rects, b.bounds
	}
	if len(as) == 0 {
		switch op {
		case opUnion, opXor:
			if r != b {
				r.copySlice(bs, bBounds)
			}
		case opSubtract, opIntersect:
			r.Reset()
		}
		return
	}
	if len(bs) == 0 {
		switch op {
		case opUnion, opSubtract, opXor:
			if r != a {
				r.copySlice(as, aBounds)
			}
		case opIntersect:
			r.Reset()
		}
		return
	}
	if !intRectsOverlap(aBounds, bBounds) {
		switch op {
		case opIntersect:
			r.Reset()
			return
		case opSubtract:
			if r != a {
				r.copySlice(as, aBounds)
			}
			return
		case opUnion, opXor:
			if aBounds.Max.Y < bBounds.Min.Y {
				r.concatDisjointInt(a, b, as, bs, unionIntBounds(aBounds, bBounds), scratch)
				return
			}
			if bBounds.Max.Y < aBounds.Min.Y {
				r.concatDisjointInt(b, a, bs, as, unionIntBounds(aBounds, bBounds), scratch)
				return
			}
		}
	}

	aliased := r == a || r == b
	var out []image.Rectangle
	if !aliased {
		out = r.rects[:0]
	} else if scratch != nil {
		out = scratch.out[:0]
	}
	out = sweepIntOp(out, as, bs, op)
	if aliased {
		if scratch != nil {
			scratch.out = r.rects[:0]
		}
		r.rects = out
	} else {
		r.rects = out
	}
	if op == opUnion {
		r.bounds = unionIntBounds(aBounds, bBounds)
	} else {
		r.bounds = computeIntBounds(r.rects)
	}
}

func (r *IntRegion) concatDisjointInt(first, second *IntRegion, fs, ss []image.Rectangle, bounds image.Rectangle, scratch *IntScratch) {
	if r == first {
		r.rects = append(r.rects, ss...)
		r.bounds = bounds
		return
	}
	if r == second {
		var out []image.Rectangle
		if scratch != nil {
			out = scratch.out[:0]
		}
		out = append(out, fs...)
		out = append(out, ss...)
		if scratch != nil {
			scratch.out = r.rects[:0]
		}
		r.rects = out
		r.bounds = bounds
		return
	}
	r.rects = append(append(r.rects[:0], fs...), ss...)
	r.bounds = bounds
}

func mergeTwoIntRuns(out, as []image.Rectangle, aBounds image.Rectangle, bs []image.Rectangle, bBounds image.Rectangle) []image.Rectangle {
	if aBounds.Max.Y < bBounds.Min.Y {
		return append(append(out, as...), bs...)
	}
	if bBounds.Max.Y < aBounds.Min.Y {
		return append(append(out, bs...), as...)
	}
	return sweepIntOp(out, as, bs, opUnion)
}

func sweepIntOp(out, as, bs []image.Rectangle, op boolOp) []image.Rectangle {
	ia := 0
	iaEnd := intBandEnd(as, 0)
	ib := 0
	ibEnd := intBandEnd(bs, 0)
	yBot := min(as[0].Min.Y, bs[0].Min.Y)
	prevBand := -1

	for ia < len(as) && ib < len(bs) {
		aY0, aY1 := as[ia].Min.Y, as[ia].Max.Y
		bY0, bY1 := bs[ib].Min.Y, bs[ib].Max.Y
		aTop := max(aY0, yBot)
		bTop := max(bY0, yBot)

		curBand := len(out)
		var y1 int
		if aTop < bTop {
			y1 = min(aY1, bTop)
			if op != opIntersect {
				out = appendIntBand(out, as[ia:iaEnd], aTop, y1)
			}
		} else if bTop < aTop {
			y1 = min(bY1, aTop)
			if op == opUnion || op == opXor {
				out = appendIntBand(out, bs[ib:ibEnd], bTop, y1)
			}
		} else {
			y1 = min(aY1, bY1)
			aBand := as[ia:iaEnd]
			bBand := bs[ib:ibEnd]
			switch op {
			case opUnion:
				out = mergeIntUnionBand(out, aBand, bBand, aTop, y1)
			case opSubtract:
				if aBand[len(aBand)-1].Max.X <= bBand[0].Min.X || bBand[len(bBand)-1].Max.X <= aBand[0].Min.X {
					out = appendIntBand(out, aBand, aTop, y1)
				} else {
					out = mergeIntSubtractBand(out, aBand, bBand, aTop, y1)
				}
			case opIntersect:
				if aBand[len(aBand)-1].Max.X > bBand[0].Min.X && bBand[len(bBand)-1].Max.X > aBand[0].Min.X {
					out = mergeIntIntersectBand(out, aBand, bBand, aTop, y1)
				}
			case opXor:
				out = mergeIntXorBand(out, aBand, bBand, aTop, y1)
			}
		}

		if len(out) > curBand {
			out, prevBand = coalesceIntBand(out, prevBand, curBand)
		}
		yBot = y1
		if yBot == aY1 {
			ia = iaEnd
			if ia < len(as) {
				iaEnd = intBandEnd(as, ia)
			}
		}
		if yBot == bY1 {
			ib = ibEnd
			if ib < len(bs) {
				ibEnd = intBandEnd(bs, ib)
			}
		}
	}

	if ia < len(as) && op != opIntersect {
		curBand := len(out)
		aTop := max(as[ia].Min.Y, yBot)
		out = appendIntBand(out, as[ia:iaEnd], aTop, as[ia].Max.Y)
		out, _ = coalesceIntBand(out, prevBand, curBand)
		out = append(out, as[iaEnd:]...)
	}
	if ib < len(bs) && (op == opUnion || op == opXor) {
		curBand := len(out)
		bTop := max(bs[ib].Min.Y, yBot)
		out = appendIntBand(out, bs[ib:ibEnd], bTop, bs[ib].Max.Y)
		out, _ = coalesceIntBand(out, prevBand, curBand)
		out = append(out, bs[ibEnd:]...)
	}
	return out
}

func intBandEnd(rects []image.Rectangle, start int) int {
	y0 := rects[start].Min.Y
	i := start + 1
	for i < len(rects) && rects[i].Min.Y == y0 {
		i++
	}
	return i
}

func appendIntBand(out, band []image.Rectangle, y0, y1 int) []image.Rectangle {
	for _, rc := range band {
		out = append(out, image.Rectangle{
			Min: image.Point{X: rc.Min.X, Y: y0},
			Max: image.Point{X: rc.Max.X, Y: y1},
		})
	}
	return out
}

func coalesceIntBand(out []image.Rectangle, prevBand, curBand int) ([]image.Rectangle, int) {
	if prevBand < 0 {
		return out, curBand
	}
	prevLen := curBand - prevBand
	if prevLen != len(out)-curBand || out[prevBand].Max.Y != out[curBand].Min.Y {
		return out, curBand
	}
	for k := range prevLen {
		if out[prevBand+k].Min.X != out[curBand+k].Min.X || out[prevBand+k].Max.X != out[curBand+k].Max.X {
			return out, curBand
		}
	}
	newMaxY := out[curBand].Max.Y
	for k := range prevLen {
		out[prevBand+k].Max.Y = newMaxY
	}
	return out[:curBand], prevBand
}

func intBandsCanCoalesce(prev, cur []image.Rectangle) bool {
	if len(prev) != len(cur) || len(prev) == 0 || prev[0].Max.Y != cur[0].Min.Y {
		return false
	}
	for k := range prev {
		if prev[k].Min.X != cur[k].Min.X || prev[k].Max.X != cur[k].Max.X {
			return false
		}
	}
	return true
}

func mergeIntUnionBand(out, a, b []image.Rectangle, y0, y1 int) []image.Rectangle {
	i, j := 0, 0
	var curX0, curX1 int
	if a[0].Min.X < b[0].Min.X {
		curX0, curX1 = a[0].Min.X, a[0].Max.X
		i = 1
	} else {
		curX0, curX1 = b[0].Min.X, b[0].Max.X
		j = 1
	}
	for i < len(a) || j < len(b) {
		var x0, x1 int
		if j >= len(b) || (i < len(a) && a[i].Min.X < b[j].Min.X) {
			x0, x1 = a[i].Min.X, a[i].Max.X
			i++
		} else {
			x0, x1 = b[j].Min.X, b[j].Max.X
			j++
		}
		if x0 <= curX1 {
			if x1 > curX1 {
				curX1 = x1
			}
		} else {
			out = append(out, image.Rectangle{
				Min: image.Point{X: curX0, Y: y0},
				Max: image.Point{X: curX1, Y: y1},
			})
			curX0, curX1 = x0, x1
		}
	}
	return append(out, image.Rectangle{
		Min: image.Point{X: curX0, Y: y0},
		Max: image.Point{X: curX1, Y: y1},
	})
}

func mergeIntIntersectBand(out, a, b []image.Rectangle, y0, y1 int) []image.Rectangle {
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		x0 := max(a[i].Min.X, b[j].Min.X)
		x1 := min(a[i].Max.X, b[j].Max.X)
		if x0 < x1 {
			out = append(out, image.Rectangle{
				Min: image.Point{X: x0, Y: y0},
				Max: image.Point{X: x1, Y: y1},
			})
		}
		if a[i].Max.X < b[j].Max.X {
			i++
		} else if b[j].Max.X < a[i].Max.X {
			j++
		} else {
			i++
			j++
		}
	}
	return out
}

func mergeIntSubtractBand(out, a, b []image.Rectangle, y0, y1 int) []image.Rectangle {
	i, j := 0, 0
	x0 := a[0].Min.X
	for i < len(a) && j < len(b) {
		if b[j].Max.X <= x0 {
			j++
		} else if b[j].Min.X >= a[i].Max.X {
			out = append(out, image.Rectangle{
				Min: image.Point{X: x0, Y: y0},
				Max: image.Point{X: a[i].Max.X, Y: y1},
			})
			i++
			if i < len(a) {
				x0 = a[i].Min.X
			}
		} else {
			if b[j].Min.X > x0 {
				out = append(out, image.Rectangle{
					Min: image.Point{X: x0, Y: y0},
					Max: image.Point{X: b[j].Min.X, Y: y1},
				})
			}
			if b[j].Max.X < a[i].Max.X {
				x0 = b[j].Max.X
				j++
			} else {
				i++
				if i < len(a) {
					x0 = a[i].Min.X
				}
			}
		}
	}
	if i < len(a) {
		out = append(out, image.Rectangle{
			Min: image.Point{X: x0, Y: y0},
			Max: image.Point{X: a[i].Max.X, Y: y1},
		})
		for i++; i < len(a); i++ {
			out = append(out, image.Rectangle{
				Min: image.Point{X: a[i].Min.X, Y: y0},
				Max: image.Point{X: a[i].Max.X, Y: y1},
			})
		}
	}
	return out
}

func intSpanEdge(s []image.Rectangle, e int) int {
	if e&1 == 0 {
		return s[e>>1].Min.X
	}
	return s[e>>1].Max.X
}

func mergeIntXorBand(out, a, b []image.Rectangle, y0, y1 int) []image.Rectangle {
	ea, eb := 0, 0
	na, nb := len(a)*2, len(b)*2
	inA, inB, wasIn := false, false, false
	var startX int
	for ea < na || eb < nb {
		var x int
		if ea < na && eb < nb {
			ax := intSpanEdge(a, ea)
			bx := intSpanEdge(b, eb)
			if ax < bx {
				x = ax
				inA = !inA
				ea++
			} else if bx < ax {
				x = bx
				inB = !inB
				eb++
			} else {
				x = ax
				inA = !inA
				inB = !inB
				ea++
				eb++
			}
		} else if ea < na {
			x = intSpanEdge(a, ea)
			inA = !inA
			ea++
		} else {
			x = intSpanEdge(b, eb)
			inB = !inB
			eb++
		}
		nowIn := inA != inB
		if !wasIn && nowIn {
			startX = x
			wasIn = true
		} else if wasIn && !nowIn {
			out = append(out, image.Rectangle{
				Min: image.Point{X: startX, Y: y0},
				Max: image.Point{X: x, Y: y1},
			})
			wasIn = false
		}
	}
	return out
}

func intRectsOverlap(a, b image.Rectangle) bool {
	return a.Min.X < b.Max.X && b.Min.X < a.Max.X && a.Min.Y < b.Max.Y && b.Min.Y < a.Max.Y
}

func intRectContains(outer, inner image.Rectangle) bool {
	return outer.Min.X <= inner.Min.X && inner.Max.X <= outer.Max.X &&
		outer.Min.Y <= inner.Min.Y && inner.Max.Y <= outer.Max.Y
}

func unionIntBounds(a, b image.Rectangle) image.Rectangle {
	return image.Rectangle{
		Min: image.Point{X: min(a.Min.X, b.Min.X), Y: min(a.Min.Y, b.Min.Y)},
		Max: image.Point{X: max(a.Max.X, b.Max.X), Y: max(a.Max.Y, b.Max.Y)},
	}
}

func computeIntBounds(rects []image.Rectangle) image.Rectangle {
	if len(rects) == 0 {
		return image.Rectangle{}
	}
	minX := rects[0].Min.X
	maxX := rects[0].Max.X
	for i := 1; i < len(rects); i++ {
		if rects[i].Min.X < minX {
			minX = rects[i].Min.X
		}
		if rects[i].Max.X > maxX {
			maxX = rects[i].Max.X
		}
	}
	return image.Rectangle{
		Min: image.Point{X: minX, Y: rects[0].Min.Y},
		Max: image.Point{X: maxX, Y: rects[len(rects)-1].Max.Y},
	}
}

func cmpIntRect(a, b image.Rectangle) int {
	if c := cmp.Compare(a.Min.Y, b.Min.Y); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Max.Y, b.Max.Y); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Min.X, b.Min.X); c != 0 {
		return c
	}
	return cmp.Compare(a.Max.X, b.Max.X)
}

func isIntRectsSorted(rs []image.Rectangle) bool {
	for i := 1; i < len(rs); i++ {
		if cmpIntRect(rs[i-1], rs[i]) > 0 {
			return false
		}
	}
	return true
}

func addIntOverflow(a, b int) (int, bool) {
	s := a + b
	if b > 0 && s < a {
		return math.MaxInt, true
	}
	if b < 0 && s > a {
		return math.MinInt, true
	}
	return s, false
}
