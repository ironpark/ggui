package region

import (
	"slices"
	"unsafe"
)

type coord interface {
	~int | ~float64
}

type boolOp uint8

const (
	opUnion boolOp = iota
	opSubtract
	opIntersect
	opXor
)

type invariantError string

func (e invariantError) Error() string { return string(e) }

// rect is a canonical half-open rectangle [minX, maxX) x [minY, maxY).
// Its memory layout is identical to Box (for float64) and image.Rectangle
// (for int), allowing zero-copy pointer-free slice views in Rects().
type rect[T coord] struct {
	minX, minY, maxX, maxY T
}

type bandRun[T coord] struct {
	start, end int
	bounds     rect[T]
}

type scratchCore[T coord] struct {
	out   []rect[T]
	bufA  []rect[T]
	bufB  []rect[T]
	runsA []bandRun[T]
	runsB []bandRun[T]
}

func (s *scratchCore[T]) reset() {
	if s == nil {
		return
	}
	s.out = s.out[:0]
	s.bufA = s.bufA[:0]
	s.bufB = s.bufB[:0]
	s.runsA = s.runsA[:0]
	s.runsB = s.runsB[:0]
}

type regionCore[T coord] struct {
	rects  []rect[T]
	bounds rect[T]
}

func sliceAs[Dst, Src any](s []Src) []Dst {
	if len(s) == 0 {
		return nil
	}
	return unsafe.Slice((*Dst)(unsafe.Pointer(unsafe.SliceData(s))), len(s))
}

func (r *regionCore[T]) reset() {
	r.rects = r.rects[:0]
	r.bounds = rect[T]{}
}

func (r *regionCore[T]) setValidRect(b rect[T]) {
	r.rects = append(r.rects[:0], b)
	r.bounds = b
}

func (r *regionCore[T]) copyFrom(src *regionCore[T]) {
	if r == src {
		return
	}
	if src == nil || len(src.rects) == 0 {
		r.reset()
		return
	}
	r.copySlice(src.rects, src.bounds)
}

func (r *regionCore[T]) copySlice(src []rect[T], bounds rect[T]) {
	if len(src) == 0 {
		r.reset()
		return
	}
	r.rects = append(r.rects[:0], src...)
	r.bounds = bounds
}

func (r *regionCore[T]) finishSetRects(scratch *scratchCore[T]) {
	switch len(scratch.bufB) {
	case 0:
		r.reset()
		return
	case 1:
		r.setValidRect(scratch.bufB[0])
		return
	}
	r.canonicalizeBuf(scratch)
}

func mergeRunsPass[T coord](srcBuf []rect[T], srcRuns []bandRun[T], dstBuf []rect[T], dstRuns []bandRun[T]) ([]rect[T], []bandRun[T]) {
	dstBuf = dstBuf[:0]
	dstRuns = dstRuns[:0]
	for i := 0; i < len(srcRuns); i += 2 {
		if i+1 == len(srcRuns) {
			a := srcRuns[i]
			start := len(dstBuf)
			dstBuf = append(dstBuf, srcBuf[a.start:a.end]...)
			dstRuns = append(dstRuns, bandRun[T]{start: start, end: len(dstBuf), bounds: a.bounds})
			continue
		}
		a, b := srcRuns[i], srcRuns[i+1]
		start := len(dstBuf)
		dstBuf = mergeTwoRuns(dstBuf, srcBuf[a.start:a.end], a.bounds, srcBuf[b.start:b.end], b.bounds)
		dstRuns = append(dstRuns, bandRun[T]{start: start, end: len(dstBuf), bounds: unionRectBounds(a.bounds, b.bounds)})
	}
	return dstBuf, dstRuns
}

func (r *regionCore[T]) canonicalizeBuf(scratch *scratchCore[T]) {
	srcBuf, srcRuns := canonicalizeRuns(scratch)
	if len(srcRuns) == 1 {
		r.copySlice(srcBuf, srcRuns[0].bounds)
		scratch.bufA = srcBuf[:0]
		scratch.runsA = srcRuns[:0]
		return
	}
	dstBuf := scratch.bufB[:0]
	dstRuns := scratch.runsB[:0]
	for len(srcRuns) > 2 {
		dstBuf, dstRuns = mergeRunsPass(srcBuf, srcRuns, dstBuf, dstRuns)
		srcBuf, dstBuf = dstBuf, srcBuf
		srcRuns, dstRuns = dstRuns, srcRuns
	}
	a, b := srcRuns[0], srcRuns[1]
	r.rects = mergeTwoRuns(r.rects[:0], srcBuf[a.start:a.end], a.bounds, srcBuf[b.start:b.end], b.bounds)
	r.bounds = unionRectBounds(a.bounds, b.bounds)
	scratch.bufA, scratch.bufB = srcBuf[:0], dstBuf[:0]
	scratch.runsA, scratch.runsB = srcRuns[:0], dstRuns[:0]
}

func canonicalizeRuns[T coord](scratch *scratchCore[T]) ([]rect[T], []bandRun[T]) {
	in := scratch.bufB
	if !isRectsSorted(in) {
		slices.SortFunc(in, cmpRect)
	}
	out := scratch.bufA[:0]
	runs := scratch.runsA[:0]

	first := in[0]
	out = append(out, first)
	runStart := 0
	prevBand := -1
	curBand := 0
	curY0, curY1 := first.minY, first.maxY
	runBounds := first

	for _, rc := range in[1:] {
		if rc.minY == curY0 && rc.maxY == curY1 {
			last := &out[len(out)-1]
			if rc.minX <= last.maxX {
				if rc.maxX > last.maxX {
					last.maxX = rc.maxX
				}
			} else {
				out = append(out, rc)
			}
			if rc.maxX > runBounds.maxX {
				runBounds.maxX = rc.maxX
			}
		} else if rc.minY >= curY1 {
			out, prevBand = coalesceBand(out, prevBand, curBand)
			curBand = len(out)
			out = append(out, rc)
			curY0, curY1 = rc.minY, rc.maxY
			runBounds = unionRectBounds(runBounds, rc)
		} else {
			out, _ = coalesceBand(out, prevBand, curBand)
			runs = append(runs, bandRun[T]{start: runStart, end: len(out), bounds: runBounds})
			runStart = len(out)
			prevBand = -1
			curBand = runStart
			out = append(out, rc)
			curY0, curY1 = rc.minY, rc.maxY
			runBounds = rc
		}
	}
	out, _ = coalesceBand(out, prevBand, curBand)
	runs = append(runs, bandRun[T]{start: runStart, end: len(out), bounds: runBounds})
	scratch.bufA = out
	scratch.runsA = runs
	return out, runs
}

func canonicalizeToScratch[T coord](scratch *scratchCore[T]) ([]rect[T], rect[T]) {
	srcBuf, srcRuns := canonicalizeRuns(scratch)
	dstBuf := scratch.bufB[:0]
	dstRuns := scratch.runsB[:0]
	for len(srcRuns) > 1 {
		dstBuf, dstRuns = mergeRunsPass(srcBuf, srcRuns, dstBuf, dstRuns)
		srcBuf, dstBuf = dstBuf, srcBuf
		srcRuns, dstRuns = dstRuns, srcRuns
	}
	bounds := srcRuns[0].bounds
	scratch.bufA, scratch.bufB = srcBuf, dstBuf[:0]
	scratch.runsA, scratch.runsB = srcRuns[:0], dstRuns[:0]
	return srcBuf, bounds
}

func (r *regionCore[T]) unionValidRect(rc rect[T], scratch *scratchCore[T]) {
	if len(r.rects) == 0 {
		r.setValidRect(rc)
		return
	}
	if rectContainsRaw(rc, r.bounds) {
		r.setValidRect(rc)
		return
	}
	if len(r.rects) == 1 && rectContainsRaw(r.rects[0], rc) {
		return
	}
	if r.bounds.maxY < rc.minY {
		r.rects = append(r.rects, rc)
		r.bounds = unionRectBounds(r.bounds, rc)
		return
	}
	var out []rect[T]
	if scratch != nil {
		out = scratch.out[:0]
	}
	if rc.maxY < r.bounds.minY {
		out = append(out, rc)
		out = append(out, r.rects...)
	} else {
		var one [1]rect[T]
		one[0] = rc
		out = sweepOp(out, r.rects, one[:], opUnion)
	}
	if scratch != nil {
		scratch.out = r.rects[:0]
	}
	r.rects = out
	r.bounds = unionRectBounds(r.bounds, rc)
}

func (r *regionCore[T]) subtractValidRect(rc rect[T], scratch *scratchCore[T]) {
	if len(r.rects) == 0 || !rectsOverlapRaw(r.bounds, rc) {
		return
	}
	if rectContainsRaw(rc, r.bounds) {
		r.reset()
		return
	}
	if len(r.rects) == 1 {
		r.setDiffSingle(r.rects[0], intersectRectRaw(r.rects[0], rc))
		return
	}
	var out []rect[T]
	if scratch != nil {
		out = scratch.out[:0]
	}
	var one [1]rect[T]
	one[0] = rc
	out = sweepOp(out, r.rects, one[:], opSubtract)
	if scratch != nil {
		scratch.out = r.rects[:0]
	}
	r.rects = out
	r.bounds = computeBounds(r.rects)
}

func (r *regionCore[T]) finishSubtractRects(base rect[T], scratch *scratchCore[T]) {
	clipped := scratch.bufB
	switch len(clipped) {
	case 0:
		r.setValidRect(base)
		return
	case 1:
		r.setDiffSingle(base, clipped[0])
		scratch.bufB = clipped[:0]
		return
	}
	if len(clipped) <= 4 {
		r.setValidRect(base)
		for _, c := range clipped {
			r.subtractValidRect(c, scratch)
			if len(r.rects) == 0 {
				break
			}
		}
		scratch.bufB = clipped[:0]
		return
	}
	occRects, _ := canonicalizeToScratch(scratch)
	var baseArr [1]rect[T]
	baseArr[0] = base
	r.rects = sweepOp(r.rects[:0], baseArr[:], occRects, opSubtract)
	r.bounds = computeBounds(r.rects)
	scratch.bufA = scratch.bufA[:0]
	scratch.bufB = scratch.bufB[:0]
}

func (r *regionCore[T]) setDiffSingle(base, cut rect[T]) {
	out := r.rects[:0]
	if base.minY < cut.minY {
		out = append(out, rect[T]{minX: base.minX, minY: base.minY, maxX: base.maxX, maxY: cut.minY})
	}
	if base.minX < cut.minX {
		out = append(out, rect[T]{minX: base.minX, minY: cut.minY, maxX: cut.minX, maxY: cut.maxY})
	}
	if cut.maxX < base.maxX {
		out = append(out, rect[T]{minX: cut.maxX, minY: cut.minY, maxX: base.maxX, maxY: cut.maxY})
	}
	if cut.maxY < base.maxY {
		out = append(out, rect[T]{minX: base.minX, minY: cut.maxY, maxX: base.maxX, maxY: base.maxY})
	}
	r.rects = out
	r.bounds = computeBounds(r.rects)
}

func (r *regionCore[T]) intersectValidRect(rc rect[T]) {
	if len(r.rects) == 0 || !rectsOverlapRaw(r.bounds, rc) {
		r.reset()
		return
	}
	if rectContainsRaw(rc, r.bounds) {
		return
	}
	rects := r.rects
	n := len(rects)
	lo, hi := 0, n
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if rects[mid].maxY > rc.minY {
			hi = mid
		} else {
			lo = mid + 1
		}
	}

	write := 0
	prevBand := -1
	for i := lo; i < n && rects[i].minY < rc.maxY; {
		origY0 := rects[i].minY
		origY1 := rects[i].maxY
		y0 := maxCoord(origY0, rc.minY)
		y1 := minCoord(origY1, rc.maxY)
		curBand := write
		for i < n && rects[i].minY == origY0 {
			cur := rects[i]
			i++
			x0 := maxCoord(cur.minX, rc.minX)
			x1 := minCoord(cur.maxX, rc.maxX)
			if x0 < x1 {
				rects[write] = rect[T]{minX: x0, minY: y0, maxX: x1, maxY: y1}
				write++
			}
		}
		if write > curBand {
			var trimmed []rect[T]
			trimmed, prevBand = coalesceBand(rects[:write], prevBand, curBand)
			write = len(trimmed)
		}
	}
	r.rects = rects[:write]
	r.bounds = computeBounds(r.rects)
}

func (r *regionCore[T]) containsPoint(x, y T) bool {
	if len(r.rects) == 0 {
		return false
	}
	b := r.bounds
	// Negated conjunctive check also rejects NaN for float64.
	if !(x >= b.minX && x < b.maxX && y >= b.minY && y < b.maxY) {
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
		if rc.maxY > y && (rc.minY > y || rc.maxX > x) {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	if lo == len(rects) {
		return false
	}
	rc := rects[lo]
	return rc.minY <= y && y < rc.maxY && rc.minX <= x && x < rc.maxX
}

func (r *regionCore[T]) containsValidRect(rc rect[T]) bool {
	if len(r.rects) == 0 {
		return false
	}
	if !rectContainsRaw(r.bounds, rc) {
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
		if rects[mid].maxY > rc.minY {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	coveredY := rc.minY
	for i := lo; i < n && coveredY < rc.maxY; {
		bandY0 := rects[i].minY
		bandY1 := rects[i].maxY
		if bandY0 > coveredY {
			return false
		}
		covered := false
		for i < n && rects[i].minY == bandY0 {
			cur := rects[i]
			i++
			if !covered && cur.maxX > rc.minX {
				if cur.minX > rc.minX || cur.maxX < rc.maxX {
					return false
				}
				if bandY1 >= rc.maxY {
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
	return coveredY >= rc.maxY
}

func (r *regionCore[T]) overlapsValidRect(rc rect[T]) bool {
	if len(r.rects) == 0 {
		return false
	}
	if !rectsOverlapRaw(r.bounds, rc) {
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
		if rects[mid].maxY > rc.minY {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	for i := lo; i < n && rects[i].minY < rc.maxY; i++ {
		cur := rects[i]
		if cur.minX < rc.maxX && rc.minX < cur.maxX {
			return true
		}
	}
	return false
}

func (r *regionCore[T]) equal(other *regionCore[T]) bool {
	if r == other {
		return true
	}
	var as, bs []rect[T]
	var aBounds, bBounds rect[T]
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

func (r *regionCore[T]) clone() regionCore[T] {
	if r == nil || len(r.rects) == 0 {
		return regionCore[T]{}
	}
	cp := make([]rect[T], len(r.rects))
	copy(cp, r.rects)
	return regionCore[T]{rects: cp, bounds: r.bounds}
}

func (r *regionCore[T]) validate(isInvalid func(rect[T]) bool) error {
	if r == nil {
		return nil
	}
	rects := r.rects
	if len(rects) == 0 {
		if r.bounds != (rect[T]{}) {
			return invariantError("region: empty region has non-zero bounds")
		}
		return nil
	}
	minX := rects[0].minX
	maxX := rects[0].maxX
	prevBand := -1
	curBand := 0
	for i, rc := range rects {
		if isInvalid(rc) {
			return invariantError("region: region contains empty, inverted, or non-finite rectangle")
		}
		if rc.minX < minX {
			minX = rc.minX
		}
		if rc.maxX > maxX {
			maxX = rc.maxX
		}
		if i == 0 {
			continue
		}
		if rc.minY == rects[curBand].minY {
			if rc.maxY != rects[curBand].maxY {
				return invariantError("region: region Y-band has inconsistent MaxY")
			}
			if rects[i-1].maxX == rc.minX {
				return invariantError("region: region Y-band has uncoalesced touching X-spans")
			}
			if rects[i-1].maxX > rc.minX {
				return invariantError("region: region Y-band has overlapping or unsorted X-spans")
			}
		} else {
			if prevBand >= 0 && bandsCanCoalesce(rects[prevBand:curBand], rects[curBand:i]) {
				return invariantError("region: region has uncoalesced adjacent Y-bands")
			}
			if rects[curBand].maxY > rc.minY {
				return invariantError("region: region Y-bands overlap or are unsorted")
			}
			prevBand = curBand
			curBand = i
		}
	}
	if prevBand >= 0 && bandsCanCoalesce(rects[prevBand:curBand], rects[curBand:]) {
		return invariantError("region: region has uncoalesced adjacent Y-bands")
	}
	wantBounds := rect[T]{
		minX: minX,
		minY: rects[0].minY,
		maxX: maxX,
		maxY: rects[len(rects)-1].maxY,
	}
	if r.bounds != wantBounds {
		return invariantError("region: region cached bounds do not match rectangles")
	}
	return nil
}

// --- Internal sweep-line & band helpers ---

func (r *regionCore[T]) applyOp(a, b *regionCore[T], op boolOp, scratch *scratchCore[T]) {
	if a == b {
		switch op {
		case opUnion, opIntersect:
			if r != a {
				r.copyFrom(a)
			}
		case opSubtract, opXor:
			r.reset()
		}
		return
	}
	var as, bs []rect[T]
	var aBounds, bBounds rect[T]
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
			r.reset()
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
			r.reset()
		}
		return
	}
	if !rectsOverlapRaw(aBounds, bBounds) {
		switch op {
		case opIntersect:
			r.reset()
			return
		case opSubtract:
			if r != a {
				r.copySlice(as, aBounds)
			}
			return
		case opUnion, opXor:
			if aBounds.maxY < bBounds.minY {
				r.concatDisjoint(a, b, as, bs, unionRectBounds(aBounds, bBounds), scratch)
				return
			}
			if bBounds.maxY < aBounds.minY {
				r.concatDisjoint(b, a, bs, as, unionRectBounds(aBounds, bBounds), scratch)
				return
			}
		}
	}

	aliased := r == a || r == b
	var out []rect[T]
	if !aliased {
		out = r.rects[:0]
	} else if scratch != nil {
		out = scratch.out[:0]
	}
	out = sweepOp(out, as, bs, op)
	if aliased && scratch != nil {
		scratch.out = r.rects[:0]
	}
	r.rects = out
	if op == opUnion {
		r.bounds = unionRectBounds(aBounds, bBounds)
	} else {
		r.bounds = computeBounds(r.rects)
	}
}

func (r *regionCore[T]) concatDisjoint(first, second *regionCore[T], fs, ss []rect[T], bounds rect[T], scratch *scratchCore[T]) {
	if r == first {
		r.rects = append(r.rects, ss...)
		r.bounds = bounds
		return
	}
	if r == second {
		var out []rect[T]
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

func mergeTwoRuns[T coord](out, as []rect[T], aBounds rect[T], bs []rect[T], bBounds rect[T]) []rect[T] {
	if aBounds.maxY < bBounds.minY {
		return append(append(out, as...), bs...)
	}
	if bBounds.maxY < aBounds.minY {
		return append(append(out, bs...), as...)
	}
	return sweepOp(out, as, bs, opUnion)
}

func sweepOp[T coord](out, as, bs []rect[T], op boolOp) []rect[T] {
	ia := 0
	iaEnd := bandEnd(as, 0)
	ib := 0
	ibEnd := bandEnd(bs, 0)
	yBot := minCoord(as[0].minY, bs[0].minY)
	prevBand := -1

	for ia < len(as) && ib < len(bs) {
		aY0, aY1 := as[ia].minY, as[ia].maxY
		bY0, bY1 := bs[ib].minY, bs[ib].maxY
		aTop := maxCoord(aY0, yBot)
		bTop := maxCoord(bY0, yBot)

		curBand := len(out)
		var y1 T
		if aTop < bTop {
			y1 = minCoord(aY1, bTop)
			if op != opIntersect {
				out = appendBand(out, as[ia:iaEnd], aTop, y1)
			}
		} else if bTop < aTop {
			y1 = minCoord(bY1, aTop)
			if op == opUnion || op == opXor {
				out = appendBand(out, bs[ib:ibEnd], bTop, y1)
			}
		} else {
			y1 = minCoord(aY1, bY1)
			aBand := as[ia:iaEnd]
			bBand := bs[ib:ibEnd]
			switch op {
			case opUnion:
				out = mergeUnionBand(out, aBand, bBand, aTop, y1)
			case opSubtract:
				if aBand[len(aBand)-1].maxX <= bBand[0].minX || bBand[len(bBand)-1].maxX <= aBand[0].minX {
					out = appendBand(out, aBand, aTop, y1)
				} else {
					out = mergeSubtractBand(out, aBand, bBand, aTop, y1)
				}
			case opIntersect:
				if aBand[len(aBand)-1].maxX > bBand[0].minX && bBand[len(bBand)-1].maxX > aBand[0].minX {
					out = mergeIntersectBand(out, aBand, bBand, aTop, y1)
				}
			case opXor:
				out = mergeXorBand(out, aBand, bBand, aTop, y1)
			}
		}

		if len(out) > curBand {
			out, prevBand = coalesceBand(out, prevBand, curBand)
		}
		yBot = y1
		if yBot == aY1 {
			ia = iaEnd
			if ia < len(as) {
				iaEnd = bandEnd(as, ia)
			}
		}
		if yBot == bY1 {
			ib = ibEnd
			if ib < len(bs) {
				ibEnd = bandEnd(bs, ib)
			}
		}
	}

	if ia < len(as) && op != opIntersect {
		curBand := len(out)
		aTop := maxCoord(as[ia].minY, yBot)
		out = appendBand(out, as[ia:iaEnd], aTop, as[ia].maxY)
		out, _ = coalesceBand(out, prevBand, curBand)
		out = append(out, as[iaEnd:]...)
	}
	if ib < len(bs) && (op == opUnion || op == opXor) {
		curBand := len(out)
		bTop := maxCoord(bs[ib].minY, yBot)
		out = appendBand(out, bs[ib:ibEnd], bTop, bs[ib].maxY)
		out, _ = coalesceBand(out, prevBand, curBand)
		out = append(out, bs[ibEnd:]...)
	}
	return out
}

func bandEnd[T coord](rects []rect[T], start int) int {
	y0 := rects[start].minY
	i := start + 1
	for i < len(rects) && rects[i].minY == y0 {
		i++
	}
	return i
}

func appendBand[T coord](out, band []rect[T], y0, y1 T) []rect[T] {
	for _, rc := range band {
		out = append(out, rect[T]{minX: rc.minX, minY: y0, maxX: rc.maxX, maxY: y1})
	}
	return out
}

func coalesceBand[T coord](out []rect[T], prevBand, curBand int) ([]rect[T], int) {
	if prevBand < 0 {
		return out, curBand
	}
	prevLen := curBand - prevBand
	if prevLen != len(out)-curBand || out[prevBand].maxY != out[curBand].minY {
		return out, curBand
	}
	for k := range prevLen {
		if out[prevBand+k].minX != out[curBand+k].minX || out[prevBand+k].maxX != out[curBand+k].maxX {
			return out, curBand
		}
	}
	newMaxY := out[curBand].maxY
	for k := range prevLen {
		out[prevBand+k].maxY = newMaxY
	}
	return out[:curBand], prevBand
}

func bandsCanCoalesce[T coord](prev, cur []rect[T]) bool {
	if len(prev) != len(cur) || len(prev) == 0 || prev[0].maxY != cur[0].minY {
		return false
	}
	for k := range prev {
		if prev[k].minX != cur[k].minX || prev[k].maxX != cur[k].maxX {
			return false
		}
	}
	return true
}

func mergeUnionBand[T coord](out, a, b []rect[T], y0, y1 T) []rect[T] {
	i, j := 0, 0
	var curX0, curX1 T
	if a[0].minX < b[0].minX {
		curX0, curX1 = a[0].minX, a[0].maxX
		i = 1
	} else {
		curX0, curX1 = b[0].minX, b[0].maxX
		j = 1
	}
	for i < len(a) || j < len(b) {
		var x0, x1 T
		if j >= len(b) || (i < len(a) && a[i].minX < b[j].minX) {
			x0, x1 = a[i].minX, a[i].maxX
			i++
		} else {
			x0, x1 = b[j].minX, b[j].maxX
			j++
		}
		if x0 <= curX1 {
			if x1 > curX1 {
				curX1 = x1
			}
		} else {
			out = append(out, rect[T]{minX: curX0, minY: y0, maxX: curX1, maxY: y1})
			curX0, curX1 = x0, x1
		}
	}
	return append(out, rect[T]{minX: curX0, minY: y0, maxX: curX1, maxY: y1})
}

func mergeIntersectBand[T coord](out, a, b []rect[T], y0, y1 T) []rect[T] {
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		x0 := maxCoord(a[i].minX, b[j].minX)
		x1 := minCoord(a[i].maxX, b[j].maxX)
		if x0 < x1 {
			out = append(out, rect[T]{minX: x0, minY: y0, maxX: x1, maxY: y1})
		}
		if a[i].maxX < b[j].maxX {
			i++
		} else if b[j].maxX < a[i].maxX {
			j++
		} else {
			i++
			j++
		}
	}
	return out
}

func mergeSubtractBand[T coord](out, a, b []rect[T], y0, y1 T) []rect[T] {
	i, j := 0, 0
	x0 := a[0].minX
	for i < len(a) && j < len(b) {
		if b[j].maxX <= x0 {
			j++
		} else if b[j].minX >= a[i].maxX {
			out = append(out, rect[T]{minX: x0, minY: y0, maxX: a[i].maxX, maxY: y1})
			i++
			if i < len(a) {
				x0 = a[i].minX
			}
		} else {
			if b[j].minX > x0 {
				out = append(out, rect[T]{minX: x0, minY: y0, maxX: b[j].minX, maxY: y1})
			}
			if b[j].maxX < a[i].maxX {
				x0 = b[j].maxX
				j++
			} else {
				i++
				if i < len(a) {
					x0 = a[i].minX
				}
			}
		}
	}
	if i < len(a) {
		out = append(out, rect[T]{minX: x0, minY: y0, maxX: a[i].maxX, maxY: y1})
		for i++; i < len(a); i++ {
			out = append(out, rect[T]{minX: a[i].minX, minY: y0, maxX: a[i].maxX, maxY: y1})
		}
	}
	return out
}

func spanEdge[T coord](s []rect[T], e int) T {
	if e&1 == 0 {
		return s[e>>1].minX
	}
	return s[e>>1].maxX
}

func mergeXorBand[T coord](out, a, b []rect[T], y0, y1 T) []rect[T] {
	ea, eb := 0, 0
	na, nb := len(a)*2, len(b)*2
	inA, inB, wasIn := false, false, false
	var startX T
	for ea < na || eb < nb {
		var x T
		if ea < na && eb < nb {
			ax := spanEdge(a, ea)
			bx := spanEdge(b, eb)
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
			x = spanEdge(a, ea)
			inA = !inA
			ea++
		} else {
			x = spanEdge(b, eb)
			inB = !inB
			eb++
		}
		nowIn := inA != inB
		if !wasIn && nowIn {
			startX = x
			wasIn = true
		} else if wasIn && !nowIn {
			out = append(out, rect[T]{minX: startX, minY: y0, maxX: x, maxY: y1})
			wasIn = false
		}
	}
	return out
}

func minCoord[T coord](a, b T) T {
	if a < b {
		return a
	}
	return b
}

func maxCoord[T coord](a, b T) T {
	if a > b {
		return a
	}
	return b
}

func rectsOverlapRaw[T coord](a, b rect[T]) bool {
	return a.minX < b.maxX && b.minX < a.maxX && a.minY < b.maxY && b.minY < a.maxY
}

func rectContainsRaw[T coord](outer, inner rect[T]) bool {
	return outer.minX <= inner.minX && inner.maxX <= outer.maxX &&
		outer.minY <= inner.minY && inner.maxY <= outer.maxY
}

func intersectRectRaw[T coord](a, b rect[T]) rect[T] {
	return rect[T]{
		minX: maxCoord(a.minX, b.minX),
		minY: maxCoord(a.minY, b.minY),
		maxX: minCoord(a.maxX, b.maxX),
		maxY: minCoord(a.maxY, b.maxY),
	}
}

func unionRectBounds[T coord](a, b rect[T]) rect[T] {
	return rect[T]{
		minX: minCoord(a.minX, b.minX),
		minY: minCoord(a.minY, b.minY),
		maxX: maxCoord(a.maxX, b.maxX),
		maxY: maxCoord(a.maxY, b.maxY),
	}
}

func computeBounds[T coord](rects []rect[T]) rect[T] {
	if len(rects) == 0 {
		return rect[T]{}
	}
	minX := rects[0].minX
	maxX := rects[0].maxX
	for i := 1; i < len(rects); i++ {
		if rects[i].minX < minX {
			minX = rects[i].minX
		}
		if rects[i].maxX > maxX {
			maxX = rects[i].maxX
		}
	}
	return rect[T]{
		minX: minX,
		minY: rects[0].minY,
		maxX: maxX,
		maxY: rects[len(rects)-1].maxY,
	}
}

func cmpRect[T coord](a, b rect[T]) int {
	if a.minY != b.minY {
		if a.minY < b.minY {
			return -1
		}
		return 1
	}
	if a.maxY != b.maxY {
		if a.maxY < b.maxY {
			return -1
		}
		return 1
	}
	if a.minX != b.minX {
		if a.minX < b.minX {
			return -1
		}
		return 1
	}
	if a.maxX < b.maxX {
		return -1
	}
	if a.maxX > b.maxX {
		return 1
	}
	return 0
}

func isRectsSorted[T coord](rs []rect[T]) bool {
	for i := 1; i < len(rs); i++ {
		if cmpRect(rs[i-1], rs[i]) > 0 {
			return false
		}
	}
	return true
}
