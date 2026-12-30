package region

import "math"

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

func normalizeFloatRect(r rect[float64]) rect[float64] {
	return rect[float64]{
		minX: normZero(r.minX),
		minY: normZero(r.minY),
		maxX: normZero(r.maxX),
		maxY: normZero(r.maxY),
	}
}

func boxToRect(b Box) rect[float64] {
	return rect[float64]{minX: b.MinX, minY: b.MinY, maxX: b.MaxX, maxY: b.MaxY}
}

func rectToBox(r rect[float64]) Box {
	return Box{MinX: r.minX, MinY: r.minY, MaxX: r.maxX, MaxY: r.maxY}
}

func isInvalidFloatRect(rc rect[float64]) bool {
	return !(rc.minX < rc.maxX && rc.minY < rc.maxY) ||
		!isFinite(rc.minX) || !isFinite(rc.minY) || !isFinite(rc.maxX) || !isFinite(rc.maxY)
}

func boxContainsRaw(outer, inner Box) bool {
	return rectContainsRaw(boxToRect(outer), boxToRect(inner))
}

func unionBoxBounds(a, b Box) Box {
	return rectToBox(unionRectBounds(boxToRect(a), boxToRect(b)))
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
	return rectToBox(normalizeFloatRect(intersectRectRaw(boxToRect(b), boxToRect(o))))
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

type floatRun = bandRun[float64]

// Scratch holds reusable pointer-free scratch buffers for [Region] operations.
// Passing a warm *Scratch eliminates steady-state heap allocations across
// Union, Subtract, Intersect, Xor, SetRects, and SubtractRects. A nil *Scratch
// is always valid and allocates temporary buffers as needed.
type Scratch struct {
	core scratchCore[float64]
}

func (s *Scratch) corePtr() *scratchCore[float64] {
	if s == nil {
		return nil
	}
	return &s.core
}

// Reset clears scratch slice lengths while retaining backing capacities.
func (s *Scratch) Reset() {
	s.corePtr().reset()
}

// Region is a canonical Y-X banded set of float64 half-open rectangles
// [MinX, MaxX) x [MinY, MaxY). The zero value is a valid empty region.
type Region struct {
	core regionCore[float64]
}

func (r *Region) corePtr() *regionCore[float64] {
	if r == nil {
		return nil
	}
	return &r.core
}

// FromBox returns a [Region] containing b, or an empty region if b is empty.
func FromBox(b Box) Region {
	var r Region
	r.SetRect(b)
	return r
}

// Reset empties the region while retaining backing slice capacity.
func (r *Region) Reset() {
	r.core.reset()
}

// SetRect replaces the region with the single rectangle b, or empties it if b
// is empty or contains non-finite coordinates.
func (r *Region) SetRect(b Box) {
	if b.Empty() {
		r.core.reset()
		return
	}
	r.core.setValidRect(boxToRect(normalizeBox(b)))
}

// CopyFrom replaces r with a copy of src, reusing r's backing capacity.
func (r *Region) CopyFrom(src *Region) {
	r.core.copyFrom(src.corePtr())
}

// SetRects canonicalizes an arbitrary (possibly unsorted, overlapping,
// touching, empty, or non-finite) slice of boxes into r without mutating rects.
func (r *Region) SetRects(rects []Box, scratch *Scratch) {
	if len(rects) == 0 {
		r.core.reset()
		return
	}
	sc := scratch.corePtr()
	if sc == nil {
		var local scratchCore[float64]
		sc = &local
	}
	buf := sc.bufB[:0]
	for _, rc := range rects {
		if !rc.Empty() {
			buf = append(buf, boxToRect(normalizeBox(rc)))
		}
	}
	sc.bufB = buf
	r.core.finishSetRects(sc)
}

// Union sets r to the union of a and b (a ∪ b). r may alias a or b.
func (r *Region) Union(a, b *Region, scratch *Scratch) {
	r.core.applyOp(a.corePtr(), b.corePtr(), opUnion, scratch.corePtr())
}

// Subtract sets r to the set difference of a and b (a \ b). r may alias a or b.
func (r *Region) Subtract(a, b *Region, scratch *Scratch) {
	r.core.applyOp(a.corePtr(), b.corePtr(), opSubtract, scratch.corePtr())
}

// Intersect sets r to the intersection of a and b (a ∩ b). r may alias a or b.
func (r *Region) Intersect(a, b *Region, scratch *Scratch) {
	r.core.applyOp(a.corePtr(), b.corePtr(), opIntersect, scratch.corePtr())
}

// Xor sets r to the symmetric difference of a and b (a ⊕ b). r may alias a or b.
func (r *Region) Xor(a, b *Region, scratch *Scratch) {
	r.core.applyOp(a.corePtr(), b.corePtr(), opXor, scratch.corePtr())
}

// UnionRect merges rect into r (r = r ∪ rect).
func (r *Region) UnionRect(rect Box, scratch *Scratch) {
	if rect.Empty() {
		return
	}
	r.core.unionValidRect(boxToRect(normalizeBox(rect)), scratch.corePtr())
}

// SubtractRect removes rect from r (r = r \ rect).
func (r *Region) SubtractRect(rect Box, scratch *Scratch) {
	if rect.Empty() {
		return
	}
	r.core.subtractValidRect(boxToRect(normalizeBox(rect)), scratch.corePtr())
}

// SubtractRects sets r to base minus the union of occluders without mutating
// occluders.
func (r *Region) SubtractRects(base Box, occluders []Box, scratch *Scratch) {
	if base.Empty() {
		r.core.reset()
		return
	}
	nb := boxToRect(normalizeBox(base))
	if len(occluders) == 0 {
		r.core.setValidRect(nb)
		return
	}
	sc := scratch.corePtr()
	if sc == nil {
		var local scratchCore[float64]
		sc = &local
	}
	clipped := sc.bufB[:0]
	for _, occ := range occluders {
		if occ.Empty() {
			continue
		}
		ro := boxToRect(occ)
		if !rectsOverlapRaw(nb, ro) {
			continue
		}
		if rectContainsRaw(ro, nb) {
			sc.bufB = clipped[:0]
			r.core.reset()
			return
		}
		clipped = append(clipped, normalizeFloatRect(intersectRectRaw(nb, ro)))
	}
	sc.bufB = clipped
	r.core.finishSubtractRects(nb, sc)
}

// IntersectRect clips r in place to rect (r = r ∩ rect).
func (r *Region) IntersectRect(rect Box, _ *Scratch) {
	if rect.Empty() {
		r.core.reset()
		return
	}
	r.core.intersectValidRect(boxToRect(normalizeBox(rect)))
}

// Translate shifts every box in r by (dx, dy) in place. Non-finite offsets
// empty the region. Any spans that overflow to infinity or collapse to empty
// under float64 rounding are dropped, and any spans/bands that become adjacent
// under rounding are coalesced in place to preserve the canonical invariant.
func (r *Region) Translate(dx, dy float64) {
	if len(r.core.rects) == 0 || (dx == 0 && dy == 0) {
		return
	}
	if !isFinite(dx) || !isFinite(dy) {
		r.core.reset()
		return
	}
	rects := r.core.rects
	n := len(rects)
	write := 0
	prevBand := -1
	for i := 0; i < n; {
		origY0 := rects[i].minY
		origY1 := rects[i].maxY
		y0 := normZero(origY0 + dy)
		y1 := normZero(origY1 + dy)
		if !isFinite(y0) || !isFinite(y1) || !(y0 < y1) {
			for i < n && rects[i].minY == origY0 {
				i++
			}
			continue
		}
		curBand := write
		for i < n && rects[i].minY == origY0 {
			rc := rects[i]
			i++
			x0 := normZero(rc.minX + dx)
			x1 := normZero(rc.maxX + dx)
			if !isFinite(x0) || !isFinite(x1) || !(x0 < x1) {
				continue
			}
			if write > curBand && x0 <= rects[write-1].maxX {
				if x1 > rects[write-1].maxX {
					rects[write-1].maxX = x1
				}
			} else {
				rects[write] = rect[float64]{minX: x0, minY: y0, maxX: x1, maxY: y1}
				write++
			}
		}
		if write > curBand {
			var trimmed []rect[float64]
			trimmed, prevBand = coalesceBand(rects[:write], prevBand, curBand)
			write = len(trimmed)
		}
	}
	r.core.rects = rects[:write]
	r.core.bounds = computeBounds(r.core.rects)
}

// ContainsPoint reports whether (x, y) lies inside the region (half-open) in
// O(log N) time.
func (r *Region) ContainsPoint(x, y float64) bool {
	if r == nil {
		return false
	}
	return r.core.containsPoint(x, y)
}

// ContainsRect reports whether rect is non-empty and every point in rect lies
// inside the region (including across multiple vertically contiguous bands) in
// O(log N + k) time.
func (r *Region) ContainsRect(rect Box) bool {
	if r == nil || rect.Empty() {
		return false
	}
	return r.core.containsValidRect(boxToRect(rect))
}

// OverlapsRect reports whether rect shares strictly positive area with r in
// O(log N + k) time. Touching edges do not overlap.
func (r *Region) OverlapsRect(rect Box) bool {
	if r == nil || rect.Empty() {
		return false
	}
	return r.core.overlapsValidRect(boxToRect(rect))
}

// Bounds returns the tight bounding box of the region, or the zero Box if the
// region is empty.
func (r *Region) Bounds() Box {
	if r == nil {
		return Box{}
	}
	return rectToBox(r.core.bounds)
}

// Area returns the exact disjoint sum of rectangle areas in the region.
func (r *Region) Area() float64 {
	if r == nil || len(r.core.rects) == 0 {
		return 0
	}
	var total float64
	for _, rc := range r.core.rects {
		total += (rc.maxX - rc.minX) * (rc.maxY - rc.minY)
	}
	return total
}

// Empty reports whether the region contains no rectangles.
func (r *Region) Empty() bool {
	return r == nil || len(r.core.rects) == 0
}

// Len returns the number of canonical rectangles in the region.
func (r *Region) Len() int {
	if r == nil {
		return 0
	}
	return len(r.core.rects)
}

// Rects returns the canonical Y-X banded boxes backing the region. The returned
// slice is valid until the next mutation of r and must not be modified by the
// caller.
func (r *Region) Rects() []Box {
	if r == nil {
		return nil
	}
	return sliceAs[Box](r.core.rects)
}

// Equal reports whether r and other represent the exact same 2D point set.
// Because the Y-X banded representation is canonical, this is an exact slice
// comparison.
func (r *Region) Equal(other *Region) bool {
	return r.corePtr().equal(other.corePtr())
}

// Clone returns an independent copy of r.
func (r *Region) Clone() Region {
	return Region{core: r.corePtr().clone()}
}

// Validate checks that r satisfies every canonical Y-X banded invariant. It
// returns nil if valid and allocates nothing on valid regions.
func (r *Region) Validate() error {
	return r.corePtr().validate(isInvalidFloatRect)
}
