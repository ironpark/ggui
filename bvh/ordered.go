package bvh

import "slices"

const (
	orderedLeafShift = 3 // 8 leaves per Level-1 summary node
	orderedLeafSize  = 1 << orderedLeafShift
	orderedFanShift  = 2 // 4 children per Level-2+ internal node
	orderedFanout    = 1 << orderedFanShift
	orderedMaxLevels = 16 // supports > 2 billion items without dynamic stack
)

// OrderedIndex is a flat, pointer-free, order-preserving 2D AABB tree over
// indices [0, Len()).
//
// Items are summarized bottom-up in their exact original order (blocks of 8 at
// the leaf level, 4-wide above that) with zero sorting. Because every internal
// node covers a contiguous index range, descending queries visit matches in
// strict topmost-first order (Len()-1 down to 0) and ascending queries visit
// matches in exact paint order (0 up to Len()-1).
//
// Each item may optionally carry a uint32 bitmask; every internal node stores
// the bitwise OR of its descendants' masks so flag-filtered queries (such as
// cursor regions, key handlers, drag sources, or unskippable empty widgets)
// prune non-matching subtrees in a single bitwise instruction.
//
// All backing slices contain only scalar values (no pointers) and are reused
// across Reset/Finish cycles for zero steady-state allocations and zero GC
// scanning overhead.
type OrderedIndex struct {
	boxes    []Box
	masks    []uint32
	off      [orderedMaxLevels]int32
	cnt      [orderedMaxLevels]int32
	n        int32
	levels   int32
	hasMask  bool
	built    bool
	prepared bool
}

// orderedTotalNodes returns the total node count across all levels for n leaves.
func orderedTotalNodes(n int) int {
	if n <= 0 {
		return 0
	}
	total := n
	if n <= orderedLeafSize {
		return total + 1
	}
	c := (n + orderedLeafSize - 1) >> orderedLeafShift
	for {
		total += c
		if c == 1 {
			return total
		}
		c = (c + orderedFanout - 1) >> orderedFanShift
	}
}

// Reset clears the index for a new build, preallocating storage for capHint
// items (when capHint > 0) while reusing existing capacity.
// Call Add or AddBox for each item in order, then Finish.
func (o *OrderedIndex) Reset(capHint int) {
	o.n = 0
	o.levels = 0
	o.hasMask = false
	o.built = false
	o.prepared = false
	o.boxes = o.boxes[:0]
	o.masks = o.masks[:0]
	if capHint > 0 {
		need := orderedTotalNodes(capHint)
		if cap(o.boxes) < need {
			o.boxes = make([]Box, 0, need)
		}
	}
}

// ResetMasked is like Reset, but also preallocates the bitmask array for
// capHint items so Add never needs to grow or backfill masks mid-build.
func (o *OrderedIndex) ResetMasked(capHint int) {
	o.Reset(capHint)
	if capHint > 0 {
		need := orderedTotalNodes(capHint)
		if cap(o.masks) < need {
			o.masks = make([]uint32, 0, need)
		}
	}
}

// Prepare sizes the leaf box slice to exactly n items (reusing capacity) and
// returns it for direct indexed population without per-item append overhead.
// Fill every entry [0, n) and call Finish to build the hierarchy.
func (o *OrderedIndex) Prepare(n int) []Box {
	o.n = 0
	o.levels = 0
	o.hasMask = false
	o.built = false
	o.prepared = true
	o.masks = o.masks[:0]
	if n <= 0 {
		o.boxes = o.boxes[:0]
		return nil
	}
	need := orderedTotalNodes(n)
	if cap(o.boxes) < need {
		o.boxes = make([]Box, n, need)
	} else {
		o.boxes = o.boxes[:n]
	}
	return o.boxes
}

// PrepareMasked is like Prepare, returning both the leaf box slice and the
// parallel bitmask slice of length n for direct indexed population.
// Fill every entry [0, n) of both slices and call Finish.
func (o *OrderedIndex) PrepareMasked(n int) ([]Box, []uint32) {
	boxes := o.Prepare(n)
	if n <= 0 {
		return nil, nil
	}
	o.hasMask = true
	need := orderedTotalNodes(n)
	if cap(o.masks) < need {
		o.masks = make([]uint32, n, need)
	} else {
		o.masks = o.masks[:n]
	}
	return boxes, o.masks
}

// AddBox appends an item with bounds b and a zero mask, returning its index.
func (o *OrderedIndex) AddBox(b Box) int {
	idx := len(o.boxes)
	o.boxes = append(o.boxes, b.sanitize())
	if o.hasMask {
		o.masks = append(o.masks, 0)
	}
	return idx
}

// Add appends an item with bounds b and bitmask mask, returning its index.
func (o *OrderedIndex) Add(b Box, mask uint32) int {
	idx := len(o.boxes)
	o.boxes = append(o.boxes, b.sanitize())
	if o.hasMask {
		o.masks = append(o.masks, mask)
	} else if mask != 0 {
		o.enableMask(idx, mask)
	}
	return idx
}

//go:noinline
func (o *OrderedIndex) enableMask(idx int, mask uint32) {
	o.hasMask = true
	o.masks = slices.Grow(o.masks[:0], idx+1)[:idx]
	clear(o.masks)
	o.masks = append(o.masks, mask)
}

// Finish builds the internal AABB hierarchy over all items added since Reset.
// It runs in O(N) time with zero sorting and zero allocations when capacity is warm.
// Calling Finish more than once without Reset or Prepare is a no-op.
func (o *OrderedIndex) Finish() {
	if o.built {
		return
	}
	n := len(o.boxes)
	o.n = int32(n)
	o.built = true
	if n == 0 {
		o.prepared = false
		o.levels = 0
		return
	}

	// Compute level offsets and counts.
	total := n
	o.off[0] = 0
	o.cnt[0] = int32(n)
	lvl := 1
	c := (n + orderedLeafSize - 1) >> orderedLeafShift
	for {
		o.off[lvl] = int32(total)
		o.cnt[lvl] = int32(c)
		total += c
		lvl++
		if c == 1 {
			break
		}
		c = (c + orderedFanout - 1) >> orderedFanShift
	}
	o.levels = int32(lvl)

	// Grow boxes (and masks if used) to hold all internal levels.
	if cap(o.boxes) < total {
		nb := make([]Box, total)
		copy(nb, o.boxes)
		o.boxes = nb
	} else {
		o.boxes = o.boxes[:total]
	}
	if o.hasMask {
		if cap(o.masks) < total {
			nm := make([]uint32, total)
			copy(nm, o.masks)
			o.masks = nm
		} else {
			o.masks = o.masks[:total]
		}
	}

	// Level 0 -> Level 1: fold leaf blocks of 8 using pairwise tree reduction
	// to shorten FP dependency chains. When populated via Prepare*, sanitize
	// empty/NaN boxes inline during the same single memory pass.
	boxes := o.boxes
	dstOff := int(o.off[1])
	dstCnt := int(o.cnt[1])
	full := n >> orderedLeafShift
	if o.prepared {
		o.prepared = false
		for k := range full {
			s := boxes[k<<orderedLeafShift : k<<orderedLeafShift+orderedLeafSize : k<<orderedLeafShift+orderedLeafSize]
			for j := range orderedLeafSize {
				if !(s[j].MinX <= s[j].MaxX && s[j].MinY <= s[j].MaxY) {
					s[j] = emptySentinel
				}
			}
			u0 := unionRaw(s[0], s[1])
			u1 := unionRaw(s[2], s[3])
			u2 := unionRaw(s[4], s[5])
			u3 := unionRaw(s[6], s[7])
			boxes[dstOff+k] = unionRaw(unionRaw(u0, u1), unionRaw(u2, u3))
		}
		if remStart := full << orderedLeafShift; remStart < n {
			if !(boxes[remStart].MinX <= boxes[remStart].MaxX && boxes[remStart].MinY <= boxes[remStart].MaxY) {
				boxes[remStart] = emptySentinel
			}
			acc := boxes[remStart]
			for i := remStart + 1; i < n; i++ {
				if !(boxes[i].MinX <= boxes[i].MaxX && boxes[i].MinY <= boxes[i].MaxY) {
					boxes[i] = emptySentinel
				}
				acc = unionRaw(acc, boxes[i])
			}
			boxes[dstOff+full] = acc
		}
	} else {
		for k := range full {
			s := boxes[k<<orderedLeafShift : k<<orderedLeafShift+orderedLeafSize : k<<orderedLeafShift+orderedLeafSize]
			u0 := unionRaw(s[0], s[1])
			u1 := unionRaw(s[2], s[3])
			u2 := unionRaw(s[4], s[5])
			u3 := unionRaw(s[6], s[7])
			boxes[dstOff+k] = unionRaw(unionRaw(u0, u1), unionRaw(u2, u3))
		}
		if remStart := full << orderedLeafShift; remStart < n {
			acc := boxes[remStart]
			for i := remStart + 1; i < n; i++ {
				acc = unionRaw(acc, boxes[i])
			}
			boxes[dstOff+full] = acc
		}
	}

	if o.hasMask {
		masks := o.masks
		var anyMask uint32
		for k := range full {
			m := masks[k<<orderedLeafShift : k<<orderedLeafShift+orderedLeafSize : k<<orderedLeafShift+orderedLeafSize]
			v := (m[0] | m[1] | m[2] | m[3]) | (m[4] | m[5] | m[6] | m[7])
			masks[dstOff+k] = v
			anyMask |= v
		}
		if remStart := full << orderedLeafShift; remStart < n {
			var acc uint32
			for i := remStart; i < n; i++ {
				acc |= masks[i]
			}
			masks[dstOff+full] = acc
			anyMask |= acc
		}
		if anyMask == 0 {
			o.hasMask = false
		}
	}

	// Level 1 -> Level 2 -> ... -> Root: 4-wide reduction.
	for l := 2; l < lvl; l++ {
		srcOff := int(o.off[l-1])
		srcCnt := int(o.cnt[l-1])
		dstOff = int(o.off[l])
		dstCnt = int(o.cnt[l])
		full4 := srcCnt >> orderedFanShift
		for k := range full4 {
			base := srcOff + k<<orderedFanShift
			s := boxes[base : base+orderedFanout : base+orderedFanout]
			boxes[dstOff+k] = unionRaw(unionRaw(s[0], s[1]), unionRaw(s[2], s[3]))
		}
		if remStart := full4 << orderedFanShift; remStart < srcCnt {
			acc := boxes[srcOff+remStart]
			for i := remStart + 1; i < srcCnt; i++ {
				acc = unionRaw(acc, boxes[srcOff+i])
			}
			boxes[dstOff+full4] = acc
		}
		if o.hasMask {
			masks := o.masks
			for k := range full4 {
				base := srcOff + k<<orderedFanShift
				m := masks[base : base+orderedFanout : base+orderedFanout]
				masks[dstOff+k] = (m[0] | m[1]) | (m[2] | m[3])
			}
			if remStart := full4 << orderedFanShift; remStart < srcCnt {
				var acc uint32
				for i := remStart; i < srcCnt; i++ {
					acc |= masks[srcOff+i]
				}
				masks[dstOff+full4] = acc
			}
		}
		_ = dstCnt
	}
}

// Update updates the bounds and bitmask of item i in O(log N) time, refitting
// only its ancestor chain up to the root.
func (o *OrderedIndex) Update(i int, b Box, mask uint32) {
	if !o.built || i < 0 || i >= int(o.n) {
		return
	}
	nb := b.sanitize()
	oldBox := o.boxes[i]
	o.boxes[i] = nb

	var oldMask uint32
	if o.hasMask {
		oldMask = o.masks[i]
		o.masks[i] = mask
	} else if mask != 0 {
		o.hasMask = true
		total := len(o.boxes)
		if cap(o.masks) < total {
			o.masks = make([]uint32, total)
		} else {
			o.masks = o.masks[:total]
			clear(o.masks)
		}
		o.masks[i] = mask
	}
	if nb == oldBox && (!o.hasMask || mask == oldMask) {
		return
	}

	node := int32(i)
	for l := int32(1); l < o.levels; l++ {
		var p, cStart, cEnd int32
		if l == 1 {
			p = node >> orderedLeafShift
			cStart = p << orderedLeafShift
			cEnd = min(cStart+orderedLeafSize, o.cnt[0])
		} else {
			p = node >> orderedFanShift
			cStart = p << orderedFanShift
			cEnd = min(cStart+orderedFanout, o.cnt[l-1])
		}
		srcOff := o.off[l-1]
		dstIdx := o.off[l] + p

		acc := o.boxes[srcOff+cStart]
		for c := cStart + 1; c < cEnd; c++ {
			acc = unionRaw(acc, o.boxes[srcOff+c])
		}
		boxUnchanged := acc == o.boxes[dstIdx]
		o.boxes[dstIdx] = acc

		maskUnchanged := true
		if o.hasMask {
			var mAcc uint32
			for c := cStart; c < cEnd; c++ {
				mAcc |= o.masks[srcOff+c]
			}
			maskUnchanged = mAcc == o.masks[dstIdx]
			o.masks[dstIdx] = mAcc
		}
		if boxUnchanged && maskUnchanged {
			return
		}
		node = p
	}
}

// Len returns the number of indexed items.
func (o *OrderedIndex) Len() int { return int(o.n) }

// Bounds returns the enclosing bounding box of all items, or EmptyBox if empty.
func (o *OrderedIndex) Bounds() Box {
	if !o.built || o.n == 0 {
		return emptySentinel
	}
	return o.boxes[o.off[o.levels-1]]
}

// Mask returns the bitwise OR of all item masks, or 0 if no masks were set.
func (o *OrderedIndex) Mask() uint32 {
	if !o.built || o.n == 0 || !o.hasMask {
		return 0
	}
	return o.masks[o.off[o.levels-1]]
}

// BoxAt returns the sanitized Box of item i.
func (o *OrderedIndex) BoxAt(i int) Box {
	if i < 0 || i >= int(o.n) {
		return emptySentinel
	}
	return o.boxes[i]
}

type orderedFrame struct {
	level int32
	node  int32
}

// QueryPoint visits every item i whose Box contains (x, y) in ascending index
// order (0 .. Len()-1). If mask != 0, only items with (itemMask & mask) != 0
// are visited. Returning false from yield stops traversal immediately.
func (o *OrderedIndex) QueryPoint(x, y float64, mask uint32, yield func(i int) bool) {
	if !o.built || o.n == 0 || x != x || y != y {
		return
	}
	rootIdx := o.off[o.levels-1]
	if mask != 0 {
		if !o.hasMask || o.masks[rootIdx]&mask == 0 {
			return
		}
	}
	rb := &o.boxes[rootIdx]
	if !(x >= rb.MinX && x <= rb.MaxX && y >= rb.MinY && y <= rb.MaxY) {
		return
	}

	boxes := o.boxes
	var stack [64]orderedFrame
	sp := 1
	stack[0] = orderedFrame{level: o.levels - 1, node: 0}

	if mask == 0 {
		for sp > 0 {
			sp--
			f := stack[sp]
			if f.level == 1 {
				start := f.node << orderedLeafShift
				end := min(start+orderedLeafSize, o.n)
				leaves := boxes[start:end]
				for j := range leaves {
					b := &leaves[j]
					if x >= b.MinX && x <= b.MaxX && y >= b.MinY && y <= b.MaxY {
						if !yield(int(start) + j) {
							return
						}
					}
				}
				continue
			}
			childLevel := f.level - 1
			cStart := f.node << orderedFanShift
			cEnd := min(cStart+orderedFanout, o.cnt[childLevel])
			cOff := o.off[childLevel]
			for c := cEnd - 1; c >= cStart; c-- {
				b := &boxes[cOff+c]
				if x >= b.MinX && x <= b.MaxX && y >= b.MinY && y <= b.MaxY {
					stack[sp] = orderedFrame{level: childLevel, node: c}
					sp++
				}
			}
		}
		return
	}

	masks := o.masks
	for sp > 0 {
		sp--
		f := stack[sp]
		if f.level == 1 {
			start := f.node << orderedLeafShift
			end := min(start+orderedLeafSize, o.n)
			leaves := boxes[start:end]
			lmasks := masks[start:end]
			for j := range leaves {
				if lmasks[j]&mask == 0 {
					continue
				}
				b := &leaves[j]
				if x >= b.MinX && x <= b.MaxX && y >= b.MinY && y <= b.MaxY {
					if !yield(int(start) + j) {
						return
					}
				}
			}
			continue
		}
		childLevel := f.level - 1
		cStart := f.node << orderedFanShift
		cEnd := min(cStart+orderedFanout, o.cnt[childLevel])
		cOff := o.off[childLevel]
		for c := cEnd - 1; c >= cStart; c-- {
			ci := cOff + c
			if masks[ci]&mask == 0 {
				continue
			}
			b := &boxes[ci]
			if x >= b.MinX && x <= b.MaxX && y >= b.MinY && y <= b.MaxY {
				stack[sp] = orderedFrame{level: childLevel, node: c}
				sp++
			}
		}
	}
}

// QueryPointReverse visits every item i whose Box contains (x, y) in strict
// descending index order (Len()-1 down to 0, topmost-first). If mask != 0,
// only items with (itemMask & mask) != 0 are visited. Returning false from
// yield stops traversal immediately.
func (o *OrderedIndex) QueryPointReverse(x, y float64, mask uint32, yield func(i int) bool) {
	if !o.built || o.n == 0 || x != x || y != y {
		return
	}
	rootIdx := o.off[o.levels-1]
	if mask != 0 {
		if !o.hasMask || o.masks[rootIdx]&mask == 0 {
			return
		}
	}
	rb := &o.boxes[rootIdx]
	if !(x >= rb.MinX && x <= rb.MaxX && y >= rb.MinY && y <= rb.MaxY) {
		return
	}

	boxes := o.boxes
	var stack [64]orderedFrame
	sp := 1
	stack[0] = orderedFrame{level: o.levels - 1, node: 0}

	if mask == 0 {
		for sp > 0 {
			sp--
			f := stack[sp]
			if f.level == 1 {
				start := f.node << orderedLeafShift
				end := min(start+orderedLeafSize, o.n)
				leaves := boxes[start:end]
				for j := len(leaves) - 1; j >= 0; j-- {
					b := &leaves[j]
					if x >= b.MinX && x <= b.MaxX && y >= b.MinY && y <= b.MaxY {
						if !yield(int(start) + j) {
							return
						}
					}
				}
				continue
			}
			childLevel := f.level - 1
			cStart := f.node << orderedFanShift
			cEnd := min(cStart+orderedFanout, o.cnt[childLevel])
			cOff := o.off[childLevel]
			for c := cStart; c < cEnd; c++ {
				b := &boxes[cOff+c]
				if x >= b.MinX && x <= b.MaxX && y >= b.MinY && y <= b.MaxY {
					stack[sp] = orderedFrame{level: childLevel, node: c}
					sp++
				}
			}
		}
		return
	}

	masks := o.masks
	for sp > 0 {
		sp--
		f := stack[sp]
		if f.level == 1 {
			start := f.node << orderedLeafShift
			end := min(start+orderedLeafSize, o.n)
			leaves := boxes[start:end]
			lmasks := masks[start:end]
			for j := len(leaves) - 1; j >= 0; j-- {
				if lmasks[j]&mask == 0 {
					continue
				}
				b := &leaves[j]
				if x >= b.MinX && x <= b.MaxX && y >= b.MinY && y <= b.MaxY {
					if !yield(int(start) + j) {
						return
					}
				}
			}
			continue
		}
		childLevel := f.level - 1
		cStart := f.node << orderedFanShift
		cEnd := min(cStart+orderedFanout, o.cnt[childLevel])
		cOff := o.off[childLevel]
		for c := cStart; c < cEnd; c++ {
			ci := cOff + c
			if masks[ci]&mask == 0 {
				continue
			}
			b := &boxes[ci]
			if x >= b.MinX && x <= b.MaxX && y >= b.MinY && y <= b.MaxY {
				stack[sp] = orderedFrame{level: childLevel, node: c}
				sp++
			}
		}
	}
}

// QueryBox visits every non-empty item i whose Box overlaps q in ascending
// index order (0 .. Len()-1). If mask != 0, only items with (itemMask & mask) != 0
// are visited. Returning false from yield stops traversal immediately.
func (o *OrderedIndex) QueryBox(q Box, mask uint32, yield func(i int) bool) {
	if !o.built || o.n == 0 || q.IsEmpty() {
		return
	}
	rootIdx := o.off[o.levels-1]
	if mask != 0 {
		if !o.hasMask || o.masks[rootIdx]&mask == 0 {
			return
		}
	}
	qMinX, qMinY, qMaxX, qMaxY := q.MinX, q.MinY, q.MaxX, q.MaxY
	rb := &o.boxes[rootIdx]
	if !(rb.MinX <= rb.MaxX && rb.MinX <= qMaxX && rb.MaxX >= qMinX && rb.MinY <= qMaxY && rb.MaxY >= qMinY) {
		return
	}

	// For finite query boxes, emptySentinel (+Inf..-Inf) fails MinX <= qMaxX
	// automatically without an extra MinX <= MaxX check per node/leaf.
	finite := qMinX > emptySentinel.MaxX && qMaxX < emptySentinel.MinX &&
		qMinY > emptySentinel.MaxY && qMaxY < emptySentinel.MinY
	boxes := o.boxes
	var stack [64]orderedFrame
	sp := 1
	stack[0] = orderedFrame{level: o.levels - 1, node: 0}

	if mask == 0 && finite {
		for sp > 0 {
			sp--
			f := stack[sp]
			if f.level == 1 {
				start := f.node << orderedLeafShift
				end := min(start+orderedLeafSize, o.n)
				leaves := boxes[start:end]
				for j := range leaves {
					b := &leaves[j]
					if b.MinX <= qMaxX && b.MaxX >= qMinX && b.MinY <= qMaxY && b.MaxY >= qMinY {
						if !yield(int(start) + j) {
							return
						}
					}
				}
				continue
			}
			childLevel := f.level - 1
			cStart := f.node << orderedFanShift
			cEnd := min(cStart+orderedFanout, o.cnt[childLevel])
			cOff := o.off[childLevel]
			for c := cEnd - 1; c >= cStart; c-- {
				b := &boxes[cOff+c]
				if b.MinX <= qMaxX && b.MaxX >= qMinX && b.MinY <= qMaxY && b.MaxY >= qMinY {
					stack[sp] = orderedFrame{level: childLevel, node: c}
					sp++
				}
			}
		}
		return
	}

	if mask == 0 {
		for sp > 0 {
			sp--
			f := stack[sp]
			if f.level == 1 {
				start := f.node << orderedLeafShift
				end := min(start+orderedLeafSize, o.n)
				leaves := boxes[start:end]
				for j := range leaves {
					b := &leaves[j]
					if b.MinX <= b.MaxX && b.MinX <= qMaxX && b.MaxX >= qMinX && b.MinY <= qMaxY && b.MaxY >= qMinY {
						if !yield(int(start) + j) {
							return
						}
					}
				}
				continue
			}
			childLevel := f.level - 1
			cStart := f.node << orderedFanShift
			cEnd := min(cStart+orderedFanout, o.cnt[childLevel])
			cOff := o.off[childLevel]
			for c := cEnd - 1; c >= cStart; c-- {
				b := &boxes[cOff+c]
				if b.MinX <= b.MaxX && b.MinX <= qMaxX && b.MaxX >= qMinX && b.MinY <= qMaxY && b.MaxY >= qMinY {
					stack[sp] = orderedFrame{level: childLevel, node: c}
					sp++
				}
			}
		}
		return
	}

	masks := o.masks
	for sp > 0 {
		sp--
		f := stack[sp]
		if f.level == 1 {
			start := f.node << orderedLeafShift
			end := min(start+orderedLeafSize, o.n)
			leaves := boxes[start:end]
			lmasks := masks[start:end]
			for j := range leaves {
				if lmasks[j]&mask == 0 {
					continue
				}
				b := &leaves[j]
				if (finite || b.MinX <= b.MaxX) && b.MinX <= qMaxX && b.MaxX >= qMinX && b.MinY <= qMaxY && b.MaxY >= qMinY {
					if !yield(int(start) + j) {
						return
					}
				}
			}
			continue
		}
		childLevel := f.level - 1
		cStart := f.node << orderedFanShift
		cEnd := min(cStart+orderedFanout, o.cnt[childLevel])
		cOff := o.off[childLevel]
		for c := cEnd - 1; c >= cStart; c-- {
			ci := cOff + c
			if masks[ci]&mask == 0 {
				continue
			}
			b := &boxes[ci]
			if (finite || b.MinX <= b.MaxX) && b.MinX <= qMaxX && b.MaxX >= qMinX && b.MinY <= qMaxY && b.MaxY >= qMinY {
				stack[sp] = orderedFrame{level: childLevel, node: c}
				sp++
			}
		}
	}
}

// QueryBoxReverse visits every non-empty item i whose Box overlaps q in strict
// descending index order (Len()-1 down to 0). If mask != 0, only items with
// (itemMask & mask) != 0 are visited. Returning false from yield stops
// traversal immediately.
func (o *OrderedIndex) QueryBoxReverse(q Box, mask uint32, yield func(i int) bool) {
	if !o.built || o.n == 0 || q.IsEmpty() {
		return
	}
	rootIdx := o.off[o.levels-1]
	if mask != 0 {
		if !o.hasMask || o.masks[rootIdx]&mask == 0 {
			return
		}
	}
	rb := &o.boxes[rootIdx]
	if !(rb.MinX <= rb.MaxX && rb.MinX <= q.MaxX && rb.MaxX >= q.MinX && rb.MinY <= q.MaxY && rb.MaxY >= q.MinY) {
		return
	}

	qMinX, qMinY, qMaxX, qMaxY := q.MinX, q.MinY, q.MaxX, q.MaxY
	boxes := o.boxes
	var stack [64]orderedFrame
	sp := 1
	stack[0] = orderedFrame{level: o.levels - 1, node: 0}

	if mask == 0 {
		for sp > 0 {
			sp--
			f := stack[sp]
			if f.level == 1 {
				start := f.node << orderedLeafShift
				end := min(start+orderedLeafSize, o.n)
				leaves := boxes[start:end]
				for j := len(leaves) - 1; j >= 0; j-- {
					b := &leaves[j]
					if b.MinX <= b.MaxX && b.MinX <= qMaxX && b.MaxX >= qMinX && b.MinY <= qMaxY && b.MaxY >= qMinY {
						if !yield(int(start) + j) {
							return
						}
					}
				}
				continue
			}
			childLevel := f.level - 1
			cStart := f.node << orderedFanShift
			cEnd := min(cStart+orderedFanout, o.cnt[childLevel])
			cOff := o.off[childLevel]
			for c := cStart; c < cEnd; c++ {
				b := &boxes[cOff+c]
				if b.MinX <= b.MaxX && b.MinX <= qMaxX && b.MaxX >= qMinX && b.MinY <= qMaxY && b.MaxY >= qMinY {
					stack[sp] = orderedFrame{level: childLevel, node: c}
					sp++
				}
			}
		}
		return
	}

	masks := o.masks
	for sp > 0 {
		sp--
		f := stack[sp]
		if f.level == 1 {
			start := f.node << orderedLeafShift
			end := min(start+orderedLeafSize, o.n)
			leaves := boxes[start:end]
			lmasks := masks[start:end]
			for j := len(leaves) - 1; j >= 0; j-- {
				if lmasks[j]&mask == 0 {
					continue
				}
				b := &leaves[j]
				if b.MinX <= b.MaxX && b.MinX <= qMaxX && b.MaxX >= qMinX && b.MinY <= qMaxY && b.MaxY >= qMinY {
					if !yield(int(start) + j) {
						return
					}
				}
			}
			continue
		}
		childLevel := f.level - 1
		cStart := f.node << orderedFanShift
		cEnd := min(cStart+orderedFanout, o.cnt[childLevel])
		cOff := o.off[childLevel]
		for c := cStart; c < cEnd; c++ {
			ci := cOff + c
			if masks[ci]&mask == 0 {
				continue
			}
			b := &boxes[ci]
			if b.MinX <= b.MaxX && b.MinX <= qMaxX && b.MaxX >= qMinX && b.MinY <= qMaxY && b.MaxY >= qMinY {
				stack[sp] = orderedFrame{level: childLevel, node: c}
				sp++
			}
		}
	}
}

// QueryBoxOrMask visits every item i in ascending index order (0 .. Len()-1)
// that EITHER has a non-empty Box overlapping q OR has (itemMask & alwaysMask) != 0.
//
// This is designed for partial-repaint culling where zero-size or sentinel
// widgets (tagged with alwaysMask) must never be skipped and must be painted
// in their exact original paint order alongside spatially overlapping siblings.
func (o *OrderedIndex) QueryBoxOrMask(q Box, alwaysMask uint32, yield func(i int) bool) {
	if !o.built || o.n == 0 {
		return
	}
	rootIdx := o.off[o.levels-1]
	hasAlways := alwaysMask != 0 && o.hasMask && o.masks[rootIdx]&alwaysMask != 0
	if !hasAlways {
		o.QueryBox(q, 0, yield)
		return
	}

	qEmpty := q.IsEmpty()
	qMinX, qMinY, qMaxX, qMaxY := q.MinX, q.MinY, q.MaxX, q.MaxY
	boxes := o.boxes
	masks := o.masks
	var stack [64]orderedFrame
	sp := 1
	stack[0] = orderedFrame{level: o.levels - 1, node: 0}

	for sp > 0 {
		sp--
		f := stack[sp]
		if f.level == 1 {
			start := f.node << orderedLeafShift
			end := min(start+orderedLeafSize, o.n)
			leaves := boxes[start:end]
			lmasks := masks[start:end]
			for j := range leaves {
				if lmasks[j]&alwaysMask != 0 {
					if !yield(int(start) + j) {
						return
					}
					continue
				}
				if !qEmpty {
					b := &leaves[j]
					if b.MinX <= b.MaxX && b.MinX <= qMaxX && b.MaxX >= qMinX && b.MinY <= qMaxY && b.MaxY >= qMinY {
						if !yield(int(start) + j) {
							return
						}
					}
				}
			}
			continue
		}
		childLevel := f.level - 1
		cStart := f.node << orderedFanShift
		cEnd := min(cStart+orderedFanout, o.cnt[childLevel])
		cOff := o.off[childLevel]
		for c := cEnd - 1; c >= cStart; c-- {
			ci := cOff + c
			if masks[ci]&alwaysMask != 0 {
				stack[sp] = orderedFrame{level: childLevel, node: c}
				sp++
				continue
			}
			if !qEmpty {
				b := &boxes[ci]
				if b.MinX <= b.MaxX && b.MinX <= qMaxX && b.MaxX >= qMinX && b.MinY <= qMaxY && b.MaxY >= qMinY {
					stack[sp] = orderedFrame{level: childLevel, node: c}
					sp++
				}
			}
		}
	}
}

// Ordered is a generic order-preserving 2D BVH storing values of type T
// alongside their bounding boxes and optional bitmasks.
type Ordered[T any] struct {
	idx   OrderedIndex
	items []T
}

// Reset clears the container while reusing backing storage for capHint items.
func (o *Ordered[T]) Reset(capHint int) {
	clear(o.items)
	o.items = o.items[:0]
	if capHint > 0 && cap(o.items) < capHint {
		o.items = make([]T, 0, capHint)
	}
	o.idx.Reset(capHint)
}

// ResetMasked is like Reset, preallocating per-item mask storage as well.
func (o *Ordered[T]) ResetMasked(capHint int) {
	clear(o.items)
	o.items = o.items[:0]
	if capHint > 0 && cap(o.items) < capHint {
		o.items = make([]T, 0, capHint)
	}
	o.idx.ResetMasked(capHint)
}

// Add appends value v with bounds b and bitmask mask, returning its index.
func (o *Ordered[T]) Add(b Box, mask uint32, v T) int {
	o.items = append(o.items, v)
	return o.idx.Add(b, mask)
}

// Finish builds the hierarchy over all items added since Reset.
func (o *Ordered[T]) Finish() { o.idx.Finish() }

// Update updates item i's bounds and bitmask in O(log N) time.
func (o *Ordered[T]) Update(i int, b Box, mask uint32) { o.idx.Update(i, b, mask) }

// Len returns the number of items.
func (o *Ordered[T]) Len() int { return o.idx.Len() }

// Bounds returns the enclosing Box of all items.
func (o *Ordered[T]) Bounds() Box { return o.idx.Bounds() }

// At returns the value at index i.
func (o *Ordered[T]) At(i int) T { return o.items[i] }

// Set replaces the value stored at index i without changing its bounding box.
func (o *Ordered[T]) Set(i int, v T) { o.items[i] = v }

// All visits every item in ascending index order (compatible with range-over-func).
func (o *Ordered[T]) All(yield func(i int, v T) bool) {
	for i, v := range o.items {
		if !yield(i, v) {
			return
		}
	}
}

// BoxAt returns the sanitized Box of item i.
func (o *Ordered[T]) BoxAt(i int) Box { return o.idx.BoxAt(i) }

// QueryPoint visits matching items containing (x, y) in ascending index order.
func (o *Ordered[T]) QueryPoint(x, y float64, mask uint32, yield func(i int, v T) bool) {
	o.idx.QueryPoint(x, y, mask, func(i int) bool { return yield(i, o.items[i]) })
}

// QueryPointReverse visits matching items containing (x, y) in strict
// descending index order (topmost-first).
func (o *Ordered[T]) QueryPointReverse(x, y float64, mask uint32, yield func(i int, v T) bool) {
	o.idx.QueryPointReverse(x, y, mask, func(i int) bool { return yield(i, o.items[i]) })
}

// QueryBox visits matching items overlapping q in ascending index order.
func (o *Ordered[T]) QueryBox(q Box, mask uint32, yield func(i int, v T) bool) {
	o.idx.QueryBox(q, mask, func(i int) bool { return yield(i, o.items[i]) })
}

// QueryBoxReverse visits matching items overlapping q in descending index order.
func (o *Ordered[T]) QueryBoxReverse(q Box, mask uint32, yield func(i int, v T) bool) {
	o.idx.QueryBoxReverse(q, mask, func(i int) bool { return yield(i, o.items[i]) })
}

// QueryBoxOrMask visits items overlapping q or matching alwaysMask in ascending
// index order.
func (o *Ordered[T]) QueryBoxOrMask(q Box, alwaysMask uint32, yield func(i int, v T) bool) {
	o.idx.QueryBoxOrMask(q, alwaysMask, func(i int) bool { return yield(i, o.items[i]) })
}
