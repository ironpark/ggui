package region

import (
	"cmp"
	"math"
	"slices"
)

// Box is a 2D axis-aligned half-open rectangle covering [MinX, MaxX) x
// [MinY, MaxY). Its field layout matches bvh.Box (32 bytes, pointer-free).
// A Box with MinX >= MaxX, MinY >= MaxY, or any non-finite (NaN or ±Inf)
// coordinate is empty.
type Box struct {
	MinX, MinY float64
	MaxX, MaxY float64
}

// NewBox constructs a Box from minimum and maximum coordinates.
func NewBox(minX, minY, maxX, maxY float64) Box {
	return Box{MinX: minX, MinY: minY, MaxX: maxX, MaxY: maxY}
}

// FromXYWH constructs a Box from an origin (x, y) and extents (w, h).
// Non-positive extents, non-finite coordinates, or precision collapse where
// x+w <= x or y+h <= y produce an empty Box.
func FromXYWH(x, y, w, h float64) Box {
	if !(w > 0 && h > 0) || !isFinite(x) || !isFinite(y) {
		return Box{}
	}
	b := Box{MinX: x, MinY: y, MaxX: x + w, MaxY: y + h}
	if b.Empty() {
		return Box{}
	}
	return normalizeBox(b)
}

func isFinite(v float64) bool {
	return math.Abs(v) <= math.MaxFloat64
}

func normZero(v float64) float64 {
	if v == 0 {
		return 0
	}
	return v
}

func normalizeBox(b Box) Box {
	return Box{
		MinX: normZero(b.MinX),
		MinY: normZero(b.MinY),
		MaxX: normZero(b.MaxX),
		MaxY: normZero(b.MaxY),
	}
}

// Empty reports whether b has zero/negative area or any non-finite coordinate.
func (b Box) Empty() bool {
	return !(b.MinX < b.MaxX && b.MinY < b.MaxY) ||
		!isFinite(b.MinX) || !isFinite(b.MinY) || !isFinite(b.MaxX) || !isFinite(b.MaxY)
}

// Width returns MaxX - MinX, or 0 for an empty box.
func (b Box) Width() float64 {
	if b.Empty() {
		return 0
	}
	return b.MaxX - b.MinX
}

// Height returns MaxY - MinY, or 0 for an empty box.
func (b Box) Height() float64 {
	if b.Empty() {
		return 0
	}
	return b.MaxY - b.MinY
}

// Area returns (MaxX - MinX) * (MaxY - MinY), or 0 for an empty box.
func (b Box) Area() float64 {
	if b.Empty() {
		return 0
	}
	return (b.MaxX - b.MinX) * (b.MaxY - b.MinY)
}

// ContainsPoint reports whether (x, y) lies inside b (half-open).
func (b Box) ContainsPoint(x, y float64) bool {
	return !b.Empty() && x >= b.MinX && x < b.MaxX && y >= b.MinY && y < b.MaxY
}

// ContainsBox reports whether b and o are non-empty and b fully covers o.
func (b Box) ContainsBox(o Box) bool {
	return !b.Empty() && !o.Empty() &&
		b.MinX <= o.MinX && o.MaxX <= b.MaxX &&
		b.MinY <= o.MinY && o.MaxY <= b.MaxY
}

// Overlaps reports whether b and o share strictly positive area.
// Touching edges do not overlap.
func (b Box) Overlaps(o Box) bool {
	return !b.Empty() && !o.Empty() &&
		b.MinX < o.MaxX && o.MinX < b.MaxX &&
		b.MinY < o.MaxY && o.MinY < b.MaxY
}

// Intersect returns the overlap of b and o, or the zero Box if disjoint or empty.
func (b Box) Intersect(o Box) Box {
	if !b.Overlaps(o) {
		return Box{}
	}
	return normalizeBox(intersectBoxRaw(b, o))
}

// Union returns the tightest Box covering both b and o, ignoring empty inputs.
func (b Box) Union(o Box) Box {
	bEmpty := b.Empty()
	oEmpty := o.Empty()
	if bEmpty && oEmpty {
		return Box{}
	}
	if bEmpty {
		return normalizeBox(o)
	}
	if oEmpty {
		return normalizeBox(b)
	}
	return normalizeBox(unionBoxBounds(b, o))
}

type floatRun struct {
	start, end int
	bounds     Box
}

// Scratch holds reusable pointer-free scratch buffers for [Region] operations.
// Passing a warm *Scratch eliminates steady-state heap allocations across
// Union, Subtract, Intersect, Xor, SetRects, and SubtractRects. A nil *Scratch
// is always valid and allocates temporary buffers as needed.
type Scratch struct {
	out   []Box
	bufA  []Box
	bufB  []Box
	runsA []floatRun
	runsB []floatRun
}

// Reset clears scratch slice lengths while retaining backing capacities.
func (s *Scratch) Reset() {
	if s == nil {
		return
	}
	s.out = s.out[:0]
	s.bufA = s.bufA[:0]
	s.bufB = s.bufB[:0]
	s.runsA = s.runsA[:0]
	s.runsB = s.runsB[:0]
}

// Region is a canonical Y-X banded set of float64 half-open rectangles
// [MinX, MaxX) x [MinY, MaxY). The zero value is a valid empty region.
type Region struct {
	rects  []Box
	bounds Box
}

// FromBox returns a [Region] containing b, or an empty region if b is empty.
func FromBox(b Box) Region {
	var r Region
	r.SetRect(b)
	return r
}

// Reset empties the region while retaining backing slice capacity.
func (r *Region) Reset() {
	r.rects = r.rects[:0]
	r.bounds = Box{}
}

// SetRect replaces the region with the single rectangle b, or empties it if b
// is empty or contains non-finite coordinates.
func (r *Region) SetRect(b Box) {
	if b.Empty() {
		r.Reset()
		return
	}
	b = normalizeBox(b)
	r.rects = append(r.rects[:0], b)
	r.bounds = b
}

// CopyFrom replaces r with a copy of src, reusing r's backing capacity.
func (r *Region) CopyFrom(src *Region) {
	if r == src {
		return
	}
	if src == nil || len(src.rects) == 0 {
		r.Reset()
		return
	}
	r.copySlice(src.rects, src.bounds)
}

func (r *Region) copySlice(src []Box, bounds Box) {
	if len(src) == 0 {
		r.Reset()
		return
	}
	r.rects = append(r.rects[:0], src...)
	r.bounds = bounds
}

// SetRects canonicalizes an arbitrary (possibly unsorted, overlapping,
// touching, empty, or non-finite) slice of boxes into r without mutating rects.
func (r *Region) SetRects(rects []Box, scratch *Scratch) {
	if len(rects) == 0 {
		r.Reset()
		return
	}
	if scratch == nil {
		var local Scratch
		scratch = &local
	}
	buf := scratch.bufB[:0]
	for _, rc := range rects {
		if !rc.Empty() {
			buf = append(buf, normalizeBox(rc))
		}
	}
	scratch.bufB = buf
	switch len(buf) {
	case 0:
		r.Reset()
		return
	case 1:
		r.rects = append(r.rects[:0], buf[0])
		r.bounds = buf[0]
		return
	}
	r.canonicalizeBoxBuf(scratch)
}

func (r *Region) canonicalizeBoxBuf(scratch *Scratch) {
	srcBuf, srcRuns := canonicalizeBoxRuns(scratch)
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
			r.rects = mergeTwoBoxRuns(r.rects[:0], srcBuf[a.start:a.end], a.bounds, srcBuf[b.start:b.end], b.bounds)
			r.bounds = unionBoxBounds(a.bounds, b.bounds)
			break
		}
		dstBuf = dstBuf[:0]
		dstRuns = dstRuns[:0]
		for i := 0; i < len(srcRuns); i += 2 {
			if i+1 == len(srcRuns) {
				a := srcRuns[i]
				start := len(dstBuf)
				dstBuf = append(dstBuf, srcBuf[a.start:a.end]...)
				dstRuns = append(dstRuns, floatRun{start: start, end: len(dstBuf), bounds: a.bounds})
				continue
			}
			a, b := srcRuns[i], srcRuns[i+1]
			start := len(dstBuf)
			dstBuf = mergeTwoBoxRuns(dstBuf, srcBuf[a.start:a.end], a.bounds, srcBuf[b.start:b.end], b.bounds)
			dstRuns = append(dstRuns, floatRun{start: start, end: len(dstBuf), bounds: unionBoxBounds(a.bounds, b.bounds)})
		}
		srcBuf, dstBuf = dstBuf, srcBuf
		srcRuns, dstRuns = dstRuns, srcRuns
	}
	scratch.bufA, scratch.bufB = srcBuf[:0], dstBuf[:0]
	scratch.runsA, scratch.runsB = srcRuns[:0], dstRuns[:0]
}

func canonicalizeBoxRuns(scratch *Scratch) ([]Box, []floatRun) {
	in := scratch.bufB
	if !isBoxesSorted(in) {
		slices.SortFunc(in, cmpBox)
	}
	out := scratch.bufA[:0]
	runs := scratch.runsA[:0]

	first := in[0]
	out = append(out, first)
	runStart := 0
	prevBand := -1
	curBand := 0
	curY0, curY1 := first.MinY, first.MaxY
	runBounds := first

	for _, rc := range in[1:] {
		if rc.MinY == curY0 && rc.MaxY == curY1 {
			last := &out[len(out)-1]
			if rc.MinX <= last.MaxX {
				if rc.MaxX > last.MaxX {
					last.MaxX = rc.MaxX
				}
			} else {
				out = append(out, rc)
			}
			if rc.MaxX > runBounds.MaxX {
				runBounds.MaxX = rc.MaxX
			}
		} else if rc.MinY >= curY1 {
			out, prevBand = coalesceBoxBand(out, prevBand, curBand)
			curBand = len(out)
			out = append(out, rc)
			curY0, curY1 = rc.MinY, rc.MaxY
			runBounds = unionBoxBounds(runBounds, rc)
		} else {
			out, _ = coalesceBoxBand(out, prevBand, curBand)
			runs = append(runs, floatRun{start: runStart, end: len(out), bounds: runBounds})
			runStart = len(out)
			prevBand = -1
			curBand = runStart
			out = append(out, rc)
			curY0, curY1 = rc.MinY, rc.MaxY
			runBounds = rc
		}
	}
	out, _ = coalesceBoxBand(out, prevBand, curBand)
	runs = append(runs, floatRun{start: runStart, end: len(out), bounds: runBounds})
	scratch.bufA = out
	scratch.runsA = runs
	return out, runs
}

func canonicalizeBoxToScratch(scratch *Scratch) ([]Box, Box) {
	srcBuf, srcRuns := canonicalizeBoxRuns(scratch)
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
				dstRuns = append(dstRuns, floatRun{start: start, end: len(dstBuf), bounds: a.bounds})
				continue
			}
			a, b := srcRuns[i], srcRuns[i+1]
			start := len(dstBuf)
			dstBuf = mergeTwoBoxRuns(dstBuf, srcBuf[a.start:a.end], a.bounds, srcBuf[b.start:b.end], b.bounds)
			dstRuns = append(dstRuns, floatRun{start: start, end: len(dstBuf), bounds: unionBoxBounds(a.bounds, b.bounds)})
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
func (r *Region) Union(a, b *Region, scratch *Scratch) {
	r.applyOp(a, b, opUnion, scratch)
}

// Subtract sets r to the set difference of a and b (a \ b). r may alias a or b.
func (r *Region) Subtract(a, b *Region, scratch *Scratch) {
	r.applyOp(a, b, opSubtract, scratch)
}

// Intersect sets r to the intersection of a and b (a ∩ b). r may alias a or b.
func (r *Region) Intersect(a, b *Region, scratch *Scratch) {
	r.applyOp(a, b, opIntersect, scratch)
}

// Xor sets r to the symmetric difference of a and b (a ⊕ b). r may alias a or b.
func (r *Region) Xor(a, b *Region, scratch *Scratch) {
	r.applyOp(a, b, opXor, scratch)
}

// UnionRect merges rect into r (r = r ∪ rect).
func (r *Region) UnionRect(rect Box, scratch *Scratch) {
	if rect.Empty() {
		return
	}
	rect = normalizeBox(rect)
	if len(r.rects) == 0 {
		r.rects = append(r.rects[:0], rect)
		r.bounds = rect
		return
	}
	if boxContainsRaw(rect, r.bounds) {
		r.rects = append(r.rects[:0], rect)
		r.bounds = rect
		return
	}
	if len(r.rects) == 1 && boxContainsRaw(r.rects[0], rect) {
		return
	}
	if r.bounds.MaxY < rect.MinY {
		r.rects = append(r.rects, rect)
		r.bounds = unionBoxBounds(r.bounds, rect)
		return
	}
	var out []Box
	if scratch != nil {
		out = scratch.out[:0]
	}
	if rect.MaxY < r.bounds.MinY {
		out = append(out, rect)
		out = append(out, r.rects...)
	} else {
		var one [1]Box
		one[0] = rect
		out = sweepBoxOp(out, r.rects, one[:], opUnion)
	}
	if scratch != nil {
		scratch.out = r.rects[:0]
	}
	r.rects = out
	r.bounds = unionBoxBounds(r.bounds, rect)
}

// SubtractRect removes rect from r (r = r \ rect).
func (r *Region) SubtractRect(rect Box, scratch *Scratch) {
	if rect.Empty() || len(r.rects) == 0 || !boxesOverlapRaw(r.bounds, rect) {
		return
	}
	rect = normalizeBox(rect)
	if boxContainsRaw(rect, r.bounds) {
		r.Reset()
		return
	}
	if len(r.rects) == 1 {
		r.setDiffSingleBox(r.rects[0], intersectBoxRaw(r.rects[0], rect))
		return
	}
	var out []Box
	if scratch != nil {
		out = scratch.out[:0]
	}
	var one [1]Box
	one[0] = rect
	out = sweepBoxOp(out, r.rects, one[:], opSubtract)
	if scratch != nil {
		scratch.out = r.rects[:0]
	}
	r.rects = out
	r.bounds = computeBoxBounds(r.rects)
}

// SubtractRects sets r to base minus the union of occluders without mutating
// occluders.
func (r *Region) SubtractRects(base Box, occluders []Box, scratch *Scratch) {
	if base.Empty() {
		r.Reset()
		return
	}
	base = normalizeBox(base)
	if len(occluders) == 0 {
		r.rects = append(r.rects[:0], base)
		r.bounds = base
		return
	}
	if scratch == nil {
		var local Scratch
		scratch = &local
	}
	clipped := scratch.bufB[:0]
	for _, occ := range occluders {
		if occ.Empty() || !boxesOverlapRaw(base, occ) {
			continue
		}
		if boxContainsRaw(occ, base) {
			scratch.bufB = clipped[:0]
			r.Reset()
			return
		}
		clipped = append(clipped, normalizeBox(intersectBoxRaw(base, occ)))
	}
	scratch.bufB = clipped
	switch len(clipped) {
	case 0:
		r.rects = append(r.rects[:0], base)
		r.bounds = base
		return
	case 1:
		r.setDiffSingleBox(base, clipped[0])
		scratch.bufB = clipped[:0]
		return
	}
	if len(clipped) <= 4 {
		r.rects = append(r.rects[:0], base)
		r.bounds = base
		for _, c := range clipped {
			r.SubtractRect(c, scratch)
			if len(r.rects) == 0 {
				break
			}
		}
		scratch.bufB = clipped[:0]
		return
	}
	occRects, _ := canonicalizeBoxToScratch(scratch)
	var baseArr [1]Box
	baseArr[0] = base
	r.rects = sweepBoxOp(r.rects[:0], baseArr[:], occRects, opSubtract)
	r.bounds = computeBoxBounds(r.rects)
	scratch.bufA = scratch.bufA[:0]
	scratch.bufB = scratch.bufB[:0]
}

func (r *Region) setDiffSingleBox(base, cut Box) {
	out := r.rects[:0]
	if base.MinY < cut.MinY {
		out = append(out, Box{MinX: base.MinX, MinY: base.MinY, MaxX: base.MaxX, MaxY: cut.MinY})
	}
	if base.MinX < cut.MinX {
		out = append(out, Box{MinX: base.MinX, MinY: cut.MinY, MaxX: cut.MinX, MaxY: cut.MaxY})
	}
	if cut.MaxX < base.MaxX {
		out = append(out, Box{MinX: cut.MaxX, MinY: cut.MinY, MaxX: base.MaxX, MaxY: cut.MaxY})
	}
	if cut.MaxY < base.MaxY {
		out = append(out, Box{MinX: base.MinX, MinY: cut.MaxY, MaxX: base.MaxX, MaxY: base.MaxY})
	}
	r.rects = out
	r.bounds = computeBoxBounds(r.rects)
}

// IntersectRect clips r in place to rect (r = r ∩ rect).
func (r *Region) IntersectRect(rect Box, _ *Scratch) {
	if rect.Empty() || len(r.rects) == 0 || !boxesOverlapRaw(r.bounds, rect) {
		r.Reset()
		return
	}
	rect = normalizeBox(rect)
	if boxContainsRaw(rect, r.bounds) {
		return
	}
	rects := r.rects
	n := len(rects)
	lo, hi := 0, n
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if rects[mid].MaxY > rect.MinY {
			hi = mid
		} else {
			lo = mid + 1
		}
	}

	write := 0
	prevBand := -1
	for i := lo; i < n && rects[i].MinY < rect.MaxY; {
		origY0 := rects[i].MinY
		origY1 := rects[i].MaxY
		y0 := maxFloat(origY0, rect.MinY)
		y1 := minFloat(origY1, rect.MaxY)
		curBand := write
		for i < n && rects[i].MinY == origY0 {
			rc := rects[i]
			i++
			x0 := maxFloat(rc.MinX, rect.MinX)
			x1 := minFloat(rc.MaxX, rect.MaxX)
			if x0 < x1 {
				rects[write] = Box{MinX: x0, MinY: y0, MaxX: x1, MaxY: y1}
				write++
			}
		}
		if write > curBand {
			var trimmed []Box
			trimmed, prevBand = coalesceBoxBand(rects[:write], prevBand, curBand)
			write = len(trimmed)
		}
	}
	r.rects = rects[:write]
	r.bounds = computeBoxBounds(r.rects)
}

// Translate shifts every box in r by (dx, dy) in place. Non-finite offsets
// empty the region. Any spans that overflow to infinity or collapse to empty
// under float64 rounding are dropped, and any spans/bands that become adjacent
// under rounding are coalesced in place to preserve the canonical invariant.
func (r *Region) Translate(dx, dy float64) {
	if len(r.rects) == 0 || (dx == 0 && dy == 0) {
		return
	}
	if !isFinite(dx) || !isFinite(dy) {
		r.Reset()
		return
	}
	rects := r.rects
	n := len(rects)
	write := 0
	prevBand := -1
	for i := 0; i < n; {
		origY0 := rects[i].MinY
		origY1 := rects[i].MaxY
		y0 := normZero(origY0 + dy)
		y1 := normZero(origY1 + dy)
		if !isFinite(y0) || !isFinite(y1) || !(y0 < y1) {
			for i < n && rects[i].MinY == origY0 {
				i++
			}
			continue
		}
		curBand := write
		for i < n && rects[i].MinY == origY0 {
			rc := rects[i]
			i++
			x0 := normZero(rc.MinX + dx)
			x1 := normZero(rc.MaxX + dx)
			if !isFinite(x0) || !isFinite(x1) || !(x0 < x1) {
				continue
			}
			if write > curBand && x0 <= rects[write-1].MaxX {
				if x1 > rects[write-1].MaxX {
					rects[write-1].MaxX = x1
				}
			} else {
				rects[write] = Box{MinX: x0, MinY: y0, MaxX: x1, MaxY: y1}
				write++
			}
		}
		if write > curBand {
			var trimmed []Box
			trimmed, prevBand = coalesceBoxBand(rects[:write], prevBand, curBand)
			write = len(trimmed)
		}
	}
	r.rects = rects[:write]
	r.bounds = computeBoxBounds(r.rects)
}

// ContainsPoint reports whether (x, y) lies inside the region (half-open) in
// O(log N) time.
func (r *Region) ContainsPoint(x, y float64) bool {
	if r == nil || len(r.rects) == 0 {
		return false
	}
	b := r.bounds
	if !(x >= b.MinX && x < b.MaxX && y >= b.MinY && y < b.MaxY) {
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
		if rc.MaxY > y && (rc.MinY > y || rc.MaxX > x) {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	if lo == len(rects) {
		return false
	}
	rc := rects[lo]
	return rc.MinY <= y && y < rc.MaxY && rc.MinX <= x && x < rc.MaxX
}

// ContainsRect reports whether rect is non-empty and every point in rect lies
// inside the region (including across multiple vertically contiguous bands) in
// O(log N + k) time.
func (r *Region) ContainsRect(rect Box) bool {
	if r == nil || len(r.rects) == 0 || rect.Empty() {
		return false
	}
	if !boxContainsRaw(r.bounds, rect) {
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
		if rects[mid].MaxY > rect.MinY {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	coveredY := rect.MinY
	for i := lo; i < n && coveredY < rect.MaxY; {
		bandY0 := rects[i].MinY
		bandY1 := rects[i].MaxY
		if bandY0 > coveredY {
			return false
		}
		covered := false
		for i < n && rects[i].MinY == bandY0 {
			rc := rects[i]
			i++
			if !covered && rc.MaxX > rect.MinX {
				if rc.MinX > rect.MinX || rc.MaxX < rect.MaxX {
					return false
				}
				if bandY1 >= rect.MaxY {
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
	return coveredY >= rect.MaxY
}

// OverlapsRect reports whether rect shares strictly positive area with r in
// O(log N + k) time. Touching edges do not overlap.
func (r *Region) OverlapsRect(rect Box) bool {
	if r == nil || len(r.rects) == 0 || rect.Empty() {
		return false
	}
	if !boxesOverlapRaw(r.bounds, rect) {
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
		if rects[mid].MaxY > rect.MinY {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	for i := lo; i < n && rects[i].MinY < rect.MaxY; i++ {
		rc := rects[i]
		if rc.MinX < rect.MaxX && rect.MinX < rc.MaxX {
			return true
		}
	}
	return false
}

// Bounds returns the tight bounding box of the region, or the zero Box if the
// region is empty.
func (r *Region) Bounds() Box {
	if r == nil {
		return Box{}
	}
	return r.bounds
}

// Area returns the exact disjoint sum of rectangle areas in the region.
func (r *Region) Area() float64 {
	if r == nil || len(r.rects) == 0 {
		return 0
	}
	var total float64
	for _, rc := range r.rects {
		total += (rc.MaxX - rc.MinX) * (rc.MaxY - rc.MinY)
	}
	return total
}

// Empty reports whether the region contains no rectangles.
func (r *Region) Empty() bool {
	return r == nil || len(r.rects) == 0
}

// Len returns the number of canonical rectangles in the region.
func (r *Region) Len() int {
	if r == nil {
		return 0
	}
	return len(r.rects)
}

// Rects returns the canonical Y-X banded boxes backing the region. The returned
// slice is valid until the next mutation of r and must not be modified by the
// caller.
func (r *Region) Rects() []Box {
	if r == nil {
		return nil
	}
	return r.rects
}

// Equal reports whether r and other represent the exact same 2D point set.
// Because the Y-X banded representation is canonical, this is an exact slice
// comparison.
func (r *Region) Equal(other *Region) bool {
	if r == other {
		return true
	}
	var as, bs []Box
	var aBounds, bBounds Box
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
func (r *Region) Clone() Region {
	if r == nil || len(r.rects) == 0 {
		return Region{}
	}
	cp := make([]Box, len(r.rects))
	copy(cp, r.rects)
	return Region{rects: cp, bounds: r.bounds}
}

// Validate checks that r satisfies every canonical Y-X banded invariant. It
// returns nil if valid and allocates nothing on valid regions.
func (r *Region) Validate() error {
	if r == nil {
		return nil
	}
	rects := r.rects
	if len(rects) == 0 {
		if r.bounds != (Box{}) {
			return invariantError("region: empty Region has non-zero bounds")
		}
		return nil
	}
	minX := rects[0].MinX
	maxX := rects[0].MaxX
	prevBand := -1
	curBand := 0
	for i, rc := range rects {
		if rc.Empty() {
			return invariantError("region: Region contains empty, inverted, or non-finite box")
		}
		if rc.MinX < minX {
			minX = rc.MinX
		}
		if rc.MaxX > maxX {
			maxX = rc.MaxX
		}
		if i == 0 {
			continue
		}
		if rc.MinY == rects[curBand].MinY {
			if rc.MaxY != rects[curBand].MaxY {
				return invariantError("region: Region Y-band has inconsistent MaxY")
			}
			if rects[i-1].MaxX == rc.MinX {
				return invariantError("region: Region Y-band has uncoalesced touching X-spans")
			}
			if rects[i-1].MaxX > rc.MinX {
				return invariantError("region: Region Y-band has overlapping or unsorted X-spans")
			}
		} else {
			if prevBand >= 0 && boxBandsCanCoalesce(rects[prevBand:curBand], rects[curBand:i]) {
				return invariantError("region: Region has uncoalesced adjacent Y-bands")
			}
			if rects[curBand].MaxY > rc.MinY {
				return invariantError("region: Region Y-bands overlap or are unsorted")
			}
			prevBand = curBand
			curBand = i
		}
	}
	if prevBand >= 0 && boxBandsCanCoalesce(rects[prevBand:curBand], rects[curBand:]) {
		return invariantError("region: Region has uncoalesced adjacent Y-bands")
	}
	wantBounds := Box{
		MinX: minX,
		MinY: rects[0].MinY,
		MaxX: maxX,
		MaxY: rects[len(rects)-1].MaxY,
	}
	if r.bounds != wantBounds {
		return invariantError("region: Region cached bounds do not match boxes")
	}
	return nil
}

// --- Internal sweep-line & band helpers ---

func (r *Region) applyOp(a, b *Region, op boolOp, scratch *Scratch) {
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
	var as, bs []Box
	var aBounds, bBounds Box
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
	if !boxesOverlapRaw(aBounds, bBounds) {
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
			if aBounds.MaxY < bBounds.MinY {
				r.concatDisjointBox(a, b, as, bs, unionBoxBounds(aBounds, bBounds), scratch)
				return
			}
			if bBounds.MaxY < aBounds.MinY {
				r.concatDisjointBox(b, a, bs, as, unionBoxBounds(aBounds, bBounds), scratch)
				return
			}
		}
	}

	aliased := r == a || r == b
	var out []Box
	if !aliased {
		out = r.rects[:0]
	} else if scratch != nil {
		out = scratch.out[:0]
	}
	out = sweepBoxOp(out, as, bs, op)
	if aliased {
		if scratch != nil {
			scratch.out = r.rects[:0]
		}
		r.rects = out
	} else {
		r.rects = out
	}
	if op == opUnion {
		r.bounds = unionBoxBounds(aBounds, bBounds)
	} else {
		r.bounds = computeBoxBounds(r.rects)
	}
}

func (r *Region) concatDisjointBox(first, second *Region, fs, ss []Box, bounds Box, scratch *Scratch) {
	if r == first {
		r.rects = append(r.rects, ss...)
		r.bounds = bounds
		return
	}
	if r == second {
		var out []Box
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

func mergeTwoBoxRuns(out, as []Box, aBounds Box, bs []Box, bBounds Box) []Box {
	if aBounds.MaxY < bBounds.MinY {
		return append(append(out, as...), bs...)
	}
	if bBounds.MaxY < aBounds.MinY {
		return append(append(out, bs...), as...)
	}
	return sweepBoxOp(out, as, bs, opUnion)
}

func sweepBoxOp(out, as, bs []Box, op boolOp) []Box {
	ia := 0
	iaEnd := boxBandEnd(as, 0)
	ib := 0
	ibEnd := boxBandEnd(bs, 0)
	yBot := minFloat(as[0].MinY, bs[0].MinY)
	prevBand := -1

	for ia < len(as) && ib < len(bs) {
		aY0, aY1 := as[ia].MinY, as[ia].MaxY
		bY0, bY1 := bs[ib].MinY, bs[ib].MaxY
		aTop := maxFloat(aY0, yBot)
		bTop := maxFloat(bY0, yBot)

		curBand := len(out)
		var y1 float64
		if aTop < bTop {
			y1 = minFloat(aY1, bTop)
			if op != opIntersect {
				out = appendBoxBand(out, as[ia:iaEnd], aTop, y1)
			}
		} else if bTop < aTop {
			y1 = minFloat(bY1, aTop)
			if op == opUnion || op == opXor {
				out = appendBoxBand(out, bs[ib:ibEnd], bTop, y1)
			}
		} else {
			y1 = minFloat(aY1, bY1)
			aBand := as[ia:iaEnd]
			bBand := bs[ib:ibEnd]
			switch op {
			case opUnion:
				out = mergeBoxUnionBand(out, aBand, bBand, aTop, y1)
			case opSubtract:
				if aBand[len(aBand)-1].MaxX <= bBand[0].MinX || bBand[len(bBand)-1].MaxX <= aBand[0].MinX {
					out = appendBoxBand(out, aBand, aTop, y1)
				} else {
					out = mergeBoxSubtractBand(out, aBand, bBand, aTop, y1)
				}
			case opIntersect:
				if aBand[len(aBand)-1].MaxX > bBand[0].MinX && bBand[len(bBand)-1].MaxX > aBand[0].MinX {
					out = mergeBoxIntersectBand(out, aBand, bBand, aTop, y1)
				}
			case opXor:
				out = mergeBoxXorBand(out, aBand, bBand, aTop, y1)
			}
		}

		if len(out) > curBand {
			out, prevBand = coalesceBoxBand(out, prevBand, curBand)
		}
		yBot = y1
		if yBot == aY1 {
			ia = iaEnd
			if ia < len(as) {
				iaEnd = boxBandEnd(as, ia)
			}
		}
		if yBot == bY1 {
			ib = ibEnd
			if ib < len(bs) {
				ibEnd = boxBandEnd(bs, ib)
			}
		}
	}

	if ia < len(as) && op != opIntersect {
		curBand := len(out)
		aTop := maxFloat(as[ia].MinY, yBot)
		out = appendBoxBand(out, as[ia:iaEnd], aTop, as[ia].MaxY)
		out, _ = coalesceBoxBand(out, prevBand, curBand)
		out = append(out, as[iaEnd:]...)
	}
	if ib < len(bs) && (op == opUnion || op == opXor) {
		curBand := len(out)
		bTop := maxFloat(bs[ib].MinY, yBot)
		out = appendBoxBand(out, bs[ib:ibEnd], bTop, bs[ib].MaxY)
		out, _ = coalesceBoxBand(out, prevBand, curBand)
		out = append(out, bs[ibEnd:]...)
	}
	return out
}

func boxBandEnd(rects []Box, start int) int {
	y0 := rects[start].MinY
	i := start + 1
	for i < len(rects) && rects[i].MinY == y0 {
		i++
	}
	return i
}

func appendBoxBand(out, band []Box, y0, y1 float64) []Box {
	for _, rc := range band {
		out = append(out, Box{MinX: rc.MinX, MinY: y0, MaxX: rc.MaxX, MaxY: y1})
	}
	return out
}

func coalesceBoxBand(out []Box, prevBand, curBand int) ([]Box, int) {
	if prevBand < 0 {
		return out, curBand
	}
	prevLen := curBand - prevBand
	if prevLen != len(out)-curBand || out[prevBand].MaxY != out[curBand].MinY {
		return out, curBand
	}
	for k := range prevLen {
		if out[prevBand+k].MinX != out[curBand+k].MinX || out[prevBand+k].MaxX != out[curBand+k].MaxX {
			return out, curBand
		}
	}
	newMaxY := out[curBand].MaxY
	for k := range prevLen {
		out[prevBand+k].MaxY = newMaxY
	}
	return out[:curBand], prevBand
}

func boxBandsCanCoalesce(prev, cur []Box) bool {
	if len(prev) != len(cur) || len(prev) == 0 || prev[0].MaxY != cur[0].MinY {
		return false
	}
	for k := range prev {
		if prev[k].MinX != cur[k].MinX || prev[k].MaxX != cur[k].MaxX {
			return false
		}
	}
	return true
}

func mergeBoxUnionBand(out, a, b []Box, y0, y1 float64) []Box {
	i, j := 0, 0
	var curX0, curX1 float64
	if a[0].MinX < b[0].MinX {
		curX0, curX1 = a[0].MinX, a[0].MaxX
		i = 1
	} else {
		curX0, curX1 = b[0].MinX, b[0].MaxX
		j = 1
	}
	for i < len(a) || j < len(b) {
		var x0, x1 float64
		if j >= len(b) || (i < len(a) && a[i].MinX < b[j].MinX) {
			x0, x1 = a[i].MinX, a[i].MaxX
			i++
		} else {
			x0, x1 = b[j].MinX, b[j].MaxX
			j++
		}
		if x0 <= curX1 {
			if x1 > curX1 {
				curX1 = x1
			}
		} else {
			out = append(out, Box{MinX: curX0, MinY: y0, MaxX: curX1, MaxY: y1})
			curX0, curX1 = x0, x1
		}
	}
	return append(out, Box{MinX: curX0, MinY: y0, MaxX: curX1, MaxY: y1})
}

func mergeBoxIntersectBand(out, a, b []Box, y0, y1 float64) []Box {
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		x0 := maxFloat(a[i].MinX, b[j].MinX)
		x1 := minFloat(a[i].MaxX, b[j].MaxX)
		if x0 < x1 {
			out = append(out, Box{MinX: x0, MinY: y0, MaxX: x1, MaxY: y1})
		}
		if a[i].MaxX < b[j].MaxX {
			i++
		} else if b[j].MaxX < a[i].MaxX {
			j++
		} else {
			i++
			j++
		}
	}
	return out
}

func mergeBoxSubtractBand(out, a, b []Box, y0, y1 float64) []Box {
	i, j := 0, 0
	x0 := a[0].MinX
	for i < len(a) && j < len(b) {
		if b[j].MaxX <= x0 {
			j++
		} else if b[j].MinX >= a[i].MaxX {
			out = append(out, Box{MinX: x0, MinY: y0, MaxX: a[i].MaxX, MaxY: y1})
			i++
			if i < len(a) {
				x0 = a[i].MinX
			}
		} else {
			if b[j].MinX > x0 {
				out = append(out, Box{MinX: x0, MinY: y0, MaxX: b[j].MinX, MaxY: y1})
			}
			if b[j].MaxX < a[i].MaxX {
				x0 = b[j].MaxX
				j++
			} else {
				i++
				if i < len(a) {
					x0 = a[i].MinX
				}
			}
		}
	}
	if i < len(a) {
		out = append(out, Box{MinX: x0, MinY: y0, MaxX: a[i].MaxX, MaxY: y1})
		for i++; i < len(a); i++ {
			out = append(out, Box{MinX: a[i].MinX, MinY: y0, MaxX: a[i].MaxX, MaxY: y1})
		}
	}
	return out
}

func boxSpanEdge(s []Box, e int) float64 {
	if e&1 == 0 {
		return s[e>>1].MinX
	}
	return s[e>>1].MaxX
}

func mergeBoxXorBand(out, a, b []Box, y0, y1 float64) []Box {
	ea, eb := 0, 0
	na, nb := len(a)*2, len(b)*2
	inA, inB, wasIn := false, false, false
	var startX float64
	for ea < na || eb < nb {
		var x float64
		if ea < na && eb < nb {
			ax := boxSpanEdge(a, ea)
			bx := boxSpanEdge(b, eb)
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
			x = boxSpanEdge(a, ea)
			inA = !inA
			ea++
		} else {
			x = boxSpanEdge(b, eb)
			inB = !inB
			eb++
		}
		nowIn := inA != inB
		if !wasIn && nowIn {
			startX = x
			wasIn = true
		} else if wasIn && !nowIn {
			out = append(out, Box{MinX: startX, MinY: y0, MaxX: x, MaxY: y1})
			wasIn = false
		}
	}
	return out
}

func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func maxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func boxesOverlapRaw(a, b Box) bool {
	return a.MinX < b.MaxX && b.MinX < a.MaxX && a.MinY < b.MaxY && b.MinY < a.MaxY
}

func boxContainsRaw(outer, inner Box) bool {
	return outer.MinX <= inner.MinX && inner.MaxX <= outer.MaxX &&
		outer.MinY <= inner.MinY && inner.MaxY <= outer.MaxY
}

func intersectBoxRaw(a, b Box) Box {
	return Box{
		MinX: maxFloat(a.MinX, b.MinX),
		MinY: maxFloat(a.MinY, b.MinY),
		MaxX: minFloat(a.MaxX, b.MaxX),
		MaxY: minFloat(a.MaxY, b.MaxY),
	}
}

func unionBoxBounds(a, b Box) Box {
	return Box{
		MinX: minFloat(a.MinX, b.MinX),
		MinY: minFloat(a.MinY, b.MinY),
		MaxX: maxFloat(a.MaxX, b.MaxX),
		MaxY: maxFloat(a.MaxY, b.MaxY),
	}
}

func computeBoxBounds(rects []Box) Box {
	if len(rects) == 0 {
		return Box{}
	}
	minX := rects[0].MinX
	maxX := rects[0].MaxX
	for i := 1; i < len(rects); i++ {
		if rects[i].MinX < minX {
			minX = rects[i].MinX
		}
		if rects[i].MaxX > maxX {
			maxX = rects[i].MaxX
		}
	}
	return Box{
		MinX: minX,
		MinY: rects[0].MinY,
		MaxX: maxX,
		MaxY: rects[len(rects)-1].MaxY,
	}
}

func cmpBox(a, b Box) int {
	if c := cmp.Compare(a.MinY, b.MinY); c != 0 {
		return c
	}
	if c := cmp.Compare(a.MaxY, b.MaxY); c != 0 {
		return c
	}
	if c := cmp.Compare(a.MinX, b.MinX); c != 0 {
		return c
	}
	return cmp.Compare(a.MaxX, b.MaxX)
}

func isBoxesSorted(rs []Box) bool {
	for i := 1; i < len(rs); i++ {
		if cmpBox(rs[i-1], rs[i]) > 0 {
			return false
		}
	}
	return true
}
