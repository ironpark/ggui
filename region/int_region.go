package region

import (
	"image"
	"math"
)

type intRun = bandRun[int]

func intToRect(r image.Rectangle) rect[int] {
	return rect[int]{minX: r.Min.X, minY: r.Min.Y, maxX: r.Max.X, maxY: r.Max.Y}
}

func rectToInt(r rect[int]) image.Rectangle {
	return image.Rectangle{
		Min: image.Point{X: r.minX, Y: r.minY},
		Max: image.Point{X: r.maxX, Y: r.maxY},
	}
}

func isInvalidIntRect(rc rect[int]) bool {
	return rc.minX >= rc.maxX || rc.minY >= rc.maxY
}

func intRectContains(outer, inner image.Rectangle) bool {
	return rectContainsRaw(intToRect(outer), intToRect(inner))
}

// IntScratch holds reusable pointer-free scratch buffers for [IntRegion]
// operations. Passing a warm *IntScratch eliminates steady-state heap
// allocations across Union, Subtract, Intersect, Xor, SetRects, and
// SubtractRects. A nil *IntScratch is always valid and allocates temporary
// buffers as needed.
type IntScratch struct {
	core scratchCore[int]
}

func (s *IntScratch) corePtr() *scratchCore[int] {
	if s == nil {
		return nil
	}
	return &s.core
}

// Reset clears scratch slice lengths while retaining backing capacities.
func (s *IntScratch) Reset() {
	s.corePtr().reset()
}

// IntRegion is a canonical Y-X banded set of integer half-open rectangles
// [Min.X, Max.X) x [Min.Y, Max.Y). The zero value is a valid empty region.
type IntRegion struct {
	core regionCore[int]
}

func (r *IntRegion) corePtr() *regionCore[int] {
	if r == nil {
		return nil
	}
	return &r.core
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
	r.core.reset()
}

// SetRect replaces the region with the single rectangle rect, or empties it if
// rect is empty.
func (r *IntRegion) SetRect(rect image.Rectangle) {
	if rect.Empty() {
		r.core.reset()
		return
	}
	r.core.setValidRect(intToRect(rect))
}

// CopyFrom replaces r with a copy of src, reusing r's backing capacity.
func (r *IntRegion) CopyFrom(src *IntRegion) {
	r.core.copyFrom(src.corePtr())
}

// SetRects canonicalizes an arbitrary (possibly unsorted, overlapping,
// touching, or empty) slice of rectangles into r without mutating rects.
func (r *IntRegion) SetRects(rects []image.Rectangle, scratch *IntScratch) {
	if len(rects) == 0 {
		r.core.reset()
		return
	}
	sc := scratch.corePtr()
	if sc == nil {
		var local scratchCore[int]
		sc = &local
	}
	buf := sc.bufB[:0]
	for _, rc := range rects {
		if !rc.Empty() {
			buf = append(buf, intToRect(rc))
		}
	}
	sc.bufB = buf
	r.core.finishSetRects(sc)
}

// Union sets r to the union of a and b (a ∪ b). r may alias a or b.
func (r *IntRegion) Union(a, b *IntRegion, scratch *IntScratch) {
	r.core.applyOp(a.corePtr(), b.corePtr(), opUnion, scratch.corePtr())
}

// Subtract sets r to the set difference of a and b (a \ b). r may alias a or b.
func (r *IntRegion) Subtract(a, b *IntRegion, scratch *IntScratch) {
	r.core.applyOp(a.corePtr(), b.corePtr(), opSubtract, scratch.corePtr())
}

// Intersect sets r to the intersection of a and b (a ∩ b). r may alias a or b.
func (r *IntRegion) Intersect(a, b *IntRegion, scratch *IntScratch) {
	r.core.applyOp(a.corePtr(), b.corePtr(), opIntersect, scratch.corePtr())
}

// Xor sets r to the symmetric difference of a and b (a ⊕ b). r may alias a or b.
func (r *IntRegion) Xor(a, b *IntRegion, scratch *IntScratch) {
	r.core.applyOp(a.corePtr(), b.corePtr(), opXor, scratch.corePtr())
}

// UnionRect merges rect into r (r = r ∪ rect).
func (r *IntRegion) UnionRect(rect image.Rectangle, scratch *IntScratch) {
	if rect.Empty() {
		return
	}
	r.core.unionValidRect(intToRect(rect), scratch.corePtr())
}

// SubtractRect removes rect from r (r = r \ rect).
func (r *IntRegion) SubtractRect(rect image.Rectangle, scratch *IntScratch) {
	if rect.Empty() {
		return
	}
	r.core.subtractValidRect(intToRect(rect), scratch.corePtr())
}

// SubtractRects sets r to base minus the union of occluders. It provides a
// direct fast path for clipping a base rectangle against occluding layers
// without mutating occluders.
func (r *IntRegion) SubtractRects(base image.Rectangle, occluders []image.Rectangle, scratch *IntScratch) {
	if base.Empty() {
		r.core.reset()
		return
	}
	nb := intToRect(base)
	if len(occluders) == 0 {
		r.core.setValidRect(nb)
		return
	}
	sc := scratch.corePtr()
	if sc == nil {
		var local scratchCore[int]
		sc = &local
	}
	clipped := sc.bufB[:0]
	for _, occ := range occluders {
		if occ.Empty() {
			continue
		}
		ro := intToRect(occ)
		if !rectsOverlapRaw(nb, ro) {
			continue
		}
		if rectContainsRaw(ro, nb) {
			sc.bufB = clipped[:0]
			r.core.reset()
			return
		}
		clipped = append(clipped, intersectRectRaw(nb, ro))
	}
	sc.bufB = clipped
	r.core.finishSubtractRects(nb, sc)
}

// IntersectRect clips r in place to rect (r = r ∩ rect).
func (r *IntRegion) IntersectRect(rect image.Rectangle, _ *IntScratch) {
	if rect.Empty() {
		r.core.reset()
		return
	}
	r.core.intersectValidRect(intToRect(rect))
}

// Translate shifts every rectangle in r by (dx, dy) in place. On integer
// overflow, coordinates saturate to [math.MinInt, math.MaxInt], collapsing any
// degenerate spans and preserving the canonical invariant.
func (r *IntRegion) Translate(dx, dy int) {
	if len(r.core.rects) == 0 || (dx == 0 && dy == 0) {
		return
	}
	b := r.core.bounds
	bMinX, ov1 := addIntOverflow(b.minX, dx)
	bMaxX, ov2 := addIntOverflow(b.maxX, dx)
	bMinY, ov3 := addIntOverflow(b.minY, dy)
	bMaxY, ov4 := addIntOverflow(b.maxY, dy)
	if !ov1 && !ov2 && !ov3 && !ov4 {
		for i := range r.core.rects {
			r.core.rects[i].minX += dx
			r.core.rects[i].minY += dy
			r.core.rects[i].maxX += dx
			r.core.rects[i].maxY += dy
		}
		r.core.bounds = rect[int]{minX: bMinX, minY: bMinY, maxX: bMaxX, maxY: bMaxY}
		return
	}
	// Saturating monotonic shift: preserves Y-band ordering while dropping
	// collapsed spans and coalescing any newly touching spans/bands.
	rects := r.core.rects
	n := len(rects)
	write := 0
	prevBand := -1
	for i := 0; i < n; {
		origY0 := rects[i].minY
		origY1 := rects[i].maxY
		y0, _ := addIntOverflow(origY0, dy)
		y1, _ := addIntOverflow(origY1, dy)
		if y0 >= y1 {
			for i < n && rects[i].minY == origY0 {
				i++
			}
			continue
		}
		curBand := write
		for i < n && rects[i].minY == origY0 {
			rc := rects[i]
			i++
			x0, _ := addIntOverflow(rc.minX, dx)
			x1, _ := addIntOverflow(rc.maxX, dx)
			if x0 >= x1 {
				continue
			}
			if write > curBand && x0 <= rects[write-1].maxX {
				if x1 > rects[write-1].maxX {
					rects[write-1].maxX = x1
				}
			} else {
				rects[write] = rect[int]{minX: x0, minY: y0, maxX: x1, maxY: y1}
				write++
			}
		}
		if write > curBand {
			var trimmed []rect[int]
			trimmed, prevBand = coalesceBand(rects[:write], prevBand, curBand)
			write = len(trimmed)
		}
	}
	r.core.rects = rects[:write]
	r.core.bounds = computeBounds(r.core.rects)
}

// ContainsPoint reports whether pt lies inside the region (half-open).
func (r *IntRegion) ContainsPoint(pt image.Point) bool {
	if r == nil {
		return false
	}
	return r.core.containsPoint(pt.X, pt.Y)
}

// ContainsXY reports whether (x, y) lies inside the region in O(log N) time.
func (r *IntRegion) ContainsXY(x, y int) bool {
	if r == nil {
		return false
	}
	return r.core.containsPoint(x, y)
}

// ContainsRect reports whether rect is non-empty and every point in rect lies
// inside the region (including across multiple vertically contiguous bands) in
// O(log N + k) time.
func (r *IntRegion) ContainsRect(rect image.Rectangle) bool {
	if r == nil || rect.Empty() {
		return false
	}
	return r.core.containsValidRect(intToRect(rect))
}

// OverlapsRect reports whether rect shares strictly positive area with r in
// O(log N + k) time. Touching edges do not overlap.
func (r *IntRegion) OverlapsRect(rect image.Rectangle) bool {
	if r == nil || rect.Empty() {
		return false
	}
	return r.core.overlapsValidRect(intToRect(rect))
}

// Bounds returns the tight bounding box of the region, or the zero
// image.Rectangle if the region is empty.
func (r *IntRegion) Bounds() image.Rectangle {
	if r == nil {
		return image.Rectangle{}
	}
	return rectToInt(r.core.bounds)
}

// Area returns the exact total pixel area covered by the region.
func (r *IntRegion) Area() int64 {
	if r == nil || len(r.core.rects) == 0 {
		return 0
	}
	var total int64
	for _, rc := range r.core.rects {
		total += int64(rc.maxX-rc.minX) * int64(rc.maxY-rc.minY)
	}
	return total
}

// Empty reports whether the region contains no rectangles.
func (r *IntRegion) Empty() bool {
	return r == nil || len(r.core.rects) == 0
}

// Len returns the number of canonical rectangles in the region.
func (r *IntRegion) Len() int {
	if r == nil {
		return 0
	}
	return len(r.core.rects)
}

// Rects returns the canonical Y-X banded rectangles backing the region. The
// returned slice is valid until the next mutation of r and must not be modified
// by the caller.
func (r *IntRegion) Rects() []image.Rectangle {
	if r == nil {
		return nil
	}
	return sliceAs[image.Rectangle](r.core.rects)
}

// Equal reports whether r and other represent the exact same 2D point set.
// Because the Y-X banded representation is canonical, this is an exact slice
// comparison.
func (r *IntRegion) Equal(other *IntRegion) bool {
	return r.corePtr().equal(other.corePtr())
}

// Clone returns an independent copy of r.
func (r *IntRegion) Clone() IntRegion {
	return IntRegion{core: r.corePtr().clone()}
}

// Validate checks that r satisfies every canonical Y-X banded invariant. It
// returns nil if valid and allocates nothing on valid regions.
func (r *IntRegion) Validate() error {
	return r.corePtr().validate(isInvalidIntRect)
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
