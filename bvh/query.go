package bvh

import "math"

// --- Zero-Allocation Spatial Queries ---

// QueryPoint visits every live entry whose exact Box contains (x, y).
// Returning false from yield stops traversal immediately.
func (t *Tree[T]) QueryPoint(x, y float64, yield func(Handle, T) bool) {
	if t.rootPlus1 == 0 || x != x || y != y {
		return
	}
	nodes := t.nodes
	id := t.rootPlus1 - 1
	rb := &nodes[id].box
	if !(x >= rb.MinX && x <= rb.MaxX && y >= rb.MinY && y <= rb.MaxY) {
		return
	}

	var stackBuf [64]int32
	sp := 0
	var overflow []int32
	tight := t.tight
	gens := t.slotGen
	vals := t.values
	fattened := t.fattened

	for {
		n := &nodes[id]
		if n.child2 == nullNode {
			slot := n.child1
			if !fattened {
				if !yield(makeHandle(uint32(slot), gens[slot]), vals[slot]) {
					return
				}
			} else if tb := &tight[slot]; x >= tb.MinX && x <= tb.MaxX && y >= tb.MinY && y <= tb.MaxY {
				if !yield(makeHandle(uint32(slot), gens[slot]), vals[slot]) {
					return
				}
			}
		} else {
			c1, c2 := n.child1, n.child2
			b1 := &nodes[c1].box
			hit1 := x >= b1.MinX && x <= b1.MaxX && y >= b1.MinY && y <= b1.MaxY
			b2 := &nodes[c2].box
			hit2 := x >= b2.MinX && x <= b2.MaxX && y >= b2.MinY && y <= b2.MaxY
			if hit1 {
				if hit2 {
					if sp < len(stackBuf) {
						stackBuf[sp] = c2
						sp++
					} else {
						overflow = append(overflow, c2)
					}
				}
				id = c1
				continue
			}
			if hit2 {
				id = c2
				continue
			}
		}
		if sp == len(stackBuf) && len(overflow) > 0 {
			id = overflow[len(overflow)-1]
			overflow = overflow[:len(overflow)-1]
		} else if sp > 0 {
			sp--
			id = stackBuf[sp]
		} else {
			return
		}
	}
}

// QueryBox visits every live entry whose exact Box overlaps q.
// Returning false from yield stops traversal immediately.
func (t *Tree[T]) QueryBox(q Box, yield func(Handle, T) bool) {
	if t.rootPlus1 == 0 || q.IsEmpty() {
		return
	}
	nodes := t.nodes
	id := t.rootPlus1 - 1
	qMinX, qMinY, qMaxX, qMaxY := q.MinX, q.MinY, q.MaxX, q.MaxY
	rb := &nodes[id].box
	if !(rb.MinX <= rb.MaxX && rb.MinX <= qMaxX && rb.MaxX >= qMinX && rb.MinY <= qMaxY && rb.MaxY >= qMinY) {
		return
	}

	finite := qMinX > emptySentinel.MaxX && qMaxX < emptySentinel.MinX &&
		qMinY > emptySentinel.MaxY && qMaxY < emptySentinel.MinY
	var stackBuf [64]int32
	sp := 0
	var overflow []int32
	tight := t.tight
	gens := t.slotGen
	vals := t.values
	fattened := t.fattened

	if finite {
		for {
			n := &nodes[id]
			if n.child2 == nullNode {
				slot := n.child1
				if !fattened {
					if !yield(makeHandle(uint32(slot), gens[slot]), vals[slot]) {
						return
					}
				} else if tb := &tight[slot]; tb.MinX <= qMaxX && tb.MaxX >= qMinX && tb.MinY <= qMaxY && tb.MaxY >= qMinY {
					if !yield(makeHandle(uint32(slot), gens[slot]), vals[slot]) {
						return
					}
				}
			} else {
				c1, c2 := n.child1, n.child2
				b1 := &nodes[c1].box
				hit1 := b1.MinX <= qMaxX && b1.MaxX >= qMinX && b1.MinY <= qMaxY && b1.MaxY >= qMinY
				b2 := &nodes[c2].box
				hit2 := b2.MinX <= qMaxX && b2.MaxX >= qMinX && b2.MinY <= qMaxY && b2.MaxY >= qMinY
				if hit1 {
					if hit2 {
						if sp < len(stackBuf) {
							stackBuf[sp] = c2
							sp++
						} else {
							overflow = append(overflow, c2)
						}
					}
					id = c1
					continue
				}
				if hit2 {
					id = c2
					continue
				}
			}
			if len(overflow) > 0 {
				id = overflow[len(overflow)-1]
				overflow = overflow[:len(overflow)-1]
			} else if sp > 0 {
				sp--
				id = stackBuf[sp]
			} else {
				return
			}
		}
	}

	for {
		n := &nodes[id]
		if n.child2 == nullNode {
			slot := n.child1
			if !fattened {
				if !yield(makeHandle(uint32(slot), gens[slot]), vals[slot]) {
					return
				}
			} else if tb := &tight[slot]; tb.MinX <= tb.MaxX && tb.MinX <= qMaxX && tb.MaxX >= qMinX && tb.MinY <= qMaxY && tb.MaxY >= qMinY {
				if !yield(makeHandle(uint32(slot), gens[slot]), vals[slot]) {
					return
				}
			}
		} else {
			c1, c2 := n.child1, n.child2
			b1 := &nodes[c1].box
			hit1 := b1.MinX <= b1.MaxX && b1.MinX <= qMaxX && b1.MaxX >= qMinX && b1.MinY <= qMaxY && b1.MaxY >= qMinY
			b2 := &nodes[c2].box
			hit2 := b2.MinX <= b2.MaxX && b2.MinX <= qMaxX && b2.MaxX >= qMinX && b2.MinY <= qMaxY && b2.MaxY >= qMinY
			if hit1 {
				if hit2 {
					if sp < len(stackBuf) {
						stackBuf[sp] = c2
						sp++
					} else {
						overflow = append(overflow, c2)
					}
				}
				id = c1
				continue
			}
			if hit2 {
				id = c2
				continue
			}
		}
		if sp == len(stackBuf) && len(overflow) > 0 {
			id = overflow[len(overflow)-1]
			overflow = overflow[:len(overflow)-1]
		} else if sp > 0 {
			sp--
			id = stackBuf[sp]
		} else {
			return
		}
	}
}

func boxWithinRadius(b Box, cx, cy, r, r2 float64, r2Inf bool) bool {
	if b.MinX > b.MaxX {
		return false
	}
	if !r2Inf {
		return b.minDistSqRaw(cx, cy) <= r2
	}
	if math.IsInf(r, 1) {
		return true
	}
	var dx, dy float64
	if cx < b.MinX {
		dx = b.MinX - cx
	} else if cx > b.MaxX {
		dx = cx - b.MaxX
	}
	if cy < b.MinY {
		dy = b.MinY - cy
	} else if cy > b.MaxY {
		dy = cy - b.MaxY
	}
	return math.Hypot(dx, dy) <= r
}

// QueryCircle visits every live entry whose exact Box intersects the closed
// disk centered at (cx, cy) with radius r. Returning false stops traversal.
func (t *Tree[T]) QueryCircle(cx, cy, r float64, yield func(Handle, T) bool) {
	if t.rootPlus1 == 0 || !(r >= 0) || cx != cx || cy != cy {
		return
	}
	r2 := r * r
	r2Inf := math.IsInf(r2, 1)
	nodes := t.nodes
	id := t.rootPlus1 - 1
	if !boxWithinRadius(nodes[id].box, cx, cy, r, r2, r2Inf) {
		return
	}

	var stackBuf [64]int32
	sp := 0
	var overflow []int32
	tight := t.tight
	gens := t.slotGen
	vals := t.values
	fattened := t.fattened

	for {
		n := &nodes[id]
		if n.child2 == nullNode {
			slot := n.child1
			if !fattened || boxWithinRadius(tight[slot], cx, cy, r, r2, r2Inf) {
				if !yield(makeHandle(uint32(slot), gens[slot]), vals[slot]) {
					return
				}
			}
		} else {
			c1, c2 := n.child1, n.child2
			hit1 := boxWithinRadius(nodes[c1].box, cx, cy, r, r2, r2Inf)
			hit2 := boxWithinRadius(nodes[c2].box, cx, cy, r, r2, r2Inf)
			if hit1 {
				if hit2 {
					if sp < len(stackBuf) {
						stackBuf[sp] = c2
						sp++
					} else {
						overflow = append(overflow, c2)
					}
				}
				id = c1
				continue
			}
			if hit2 {
				id = c2
				continue
			}
		}
		if sp == len(stackBuf) && len(overflow) > 0 {
			id = overflow[len(overflow)-1]
			overflow = overflow[:len(overflow)-1]
		} else if sp > 0 {
			sp--
			id = stackBuf[sp]
		} else {
			return
		}
	}
}

type rayFrame struct {
	node   int32
	tEnter float64
}

// rayBoxHit computes the entry parameter t in [0, maxT] where ray (ox, oy) + t*(dx, dy)
// intersects box b. It handles axis-parallel rays (dx == 0 or dy == 0) safely without NaN.
func rayBoxHit(b Box, ox, oy, dx, dy, invDX, invDY, maxT float64) (float64, bool) {
	if b.MinX > b.MaxX {
		return 0, false
	}
	tMin := 0.0
	tMax := maxT

	if dx == 0 {
		if ox < b.MinX || ox > b.MaxX {
			return 0, false
		}
	} else {
		t1 := (b.MinX - ox) * invDX
		t2 := (b.MaxX - ox) * invDX
		if t1 > t2 {
			t1, t2 = t2, t1
		}
		if t1 > tMin {
			tMin = t1
		}
		if t2 < tMax {
			tMax = t2
		}
		if tMin > tMax {
			return 0, false
		}
	}

	if dy == 0 {
		if oy < b.MinY || oy > b.MaxY {
			return 0, false
		}
	} else {
		t1 := (b.MinY - oy) * invDY
		t2 := (b.MaxY - oy) * invDY
		if t1 > t2 {
			t1, t2 = t2, t1
		}
		if t1 > tMin {
			tMin = t1
		}
		if t2 < tMax {
			tMax = t2
		}
		if tMin > tMax {
			return 0, false
		}
	}
	return tMin, true
}

// QueryRay casts a ray starting at (ox, oy) along direction (dx, dy) for
// parameter t in [0, maxT], visiting every intersecting entry's exact Box in
// approximate front-to-back order.
//
// yield receives the entry handle, value, and entry hit parameter t in [0, maxT],
// and returns (newMaxT, cont): shrinking newMaxT immediately prunes farther
// subtrees (ideal for closest-hit raycasts), and returning cont == false stops
// traversal immediately.
func (t *Tree[T]) QueryRay(ox, oy, dx, dy, maxT float64, yield func(h Handle, v T, hitT float64) (newMaxT float64, cont bool)) {
	if t.rootPlus1 == 0 || !(maxT >= 0) ||
		ox != ox || oy != oy || dx != dx || dy != dy ||
		math.IsInf(ox, 0) || math.IsInf(oy, 0) || math.IsInf(dx, 0) || math.IsInf(dy, 0) {
		return
	}
	var invDX, invDY float64
	if dx != 0 {
		invDX = 1 / dx
	}
	if dy != 0 {
		invDY = 1 / dy
	}
	nodes := t.nodes
	cur := rayFrame{node: t.rootPlus1 - 1}
	rt, ok := rayBoxHit(nodes[cur.node].box, ox, oy, dx, dy, invDX, invDY, maxT)
	if !ok {
		return
	}
	cur.tEnter = rt

	var stackBuf [64]rayFrame
	sp := 0
	var overflow []rayFrame
	tight := t.tight
	gens := t.slotGen
	vals := t.values
	fattened := t.fattened

	for {
		n := &nodes[cur.node]
		if n.child2 == nullNode {
			slot := n.child1
			hitT := cur.tEnter
			if !fattened {
				newMax, cont := yield(makeHandle(uint32(slot), gens[slot]), vals[slot], hitT)
				if !cont {
					return
				}
				if newMax < maxT {
					if !(newMax >= 0) {
						return
					}
					maxT = newMax
				}
			} else if tHit, ok := rayBoxHit(tight[slot], ox, oy, dx, dy, invDX, invDY, maxT); ok {
				newMax, cont := yield(makeHandle(uint32(slot), gens[slot]), vals[slot], tHit)
				if !cont {
					return
				}
				if newMax < maxT {
					if !(newMax >= 0) {
						return
					}
					maxT = newMax
				}
			}
		} else {
			c1, c2 := n.child1, n.child2
			t1, ok1 := rayBoxHit(nodes[c1].box, ox, oy, dx, dy, invDX, invDY, maxT)
			t2, ok2 := rayBoxHit(nodes[c2].box, ox, oy, dx, dy, invDX, invDY, maxT)
			if ok1 && ok2 {
				var far rayFrame
				if t1 <= t2 {
					cur = rayFrame{node: c1, tEnter: t1}
					far = rayFrame{node: c2, tEnter: t2}
				} else {
					cur = rayFrame{node: c2, tEnter: t2}
					far = rayFrame{node: c1, tEnter: t1}
				}
				if sp < len(stackBuf) {
					stackBuf[sp] = far
					sp++
				} else {
					overflow = append(overflow, far)
				}
				continue
			}
			if ok1 {
				cur = rayFrame{node: c1, tEnter: t1}
				continue
			}
			if ok2 {
				cur = rayFrame{node: c2, tEnter: t2}
				continue
			}
		}
		for {
			if sp == len(stackBuf) && len(overflow) > 0 {
				cur = overflow[len(overflow)-1]
				overflow = overflow[:len(overflow)-1]
			} else if sp > 0 {
				sp--
				cur = stackBuf[sp]
			} else {
				return
			}
			if cur.tEnter <= maxT {
				break
			}
		}
	}
}

type nearFrame struct {
	node   int32
	distSq float64
}

// Nearest finds the entry whose exact Box has the smallest Euclidean distance
// to (x, y) within maxDist (pass math.Inf(1) for unbounded search).
// It allocates nothing and returns the handle, value, Euclidean distance, and
// whether any entry was found within maxDist.
func (t *Tree[T]) Nearest(x, y, maxDist float64) (h Handle, v T, dist float64, ok bool) {
	if t.rootPlus1 == 0 || !(maxDist >= 0) || x != x || y != y {
		return 0, v, 0, false
	}
	bestDistSq := maxDist * maxDist
	nodes := t.nodes
	cur := nearFrame{node: t.rootPlus1 - 1}
	rb := &nodes[cur.node].box
	if rb.MinX > rb.MaxX {
		return 0, v, 0, false
	}
	cur.distSq = rb.minDistSqRaw(x, y)
	if cur.distSq > bestDistSq {
		return 0, v, 0, false
	}

	var stackBuf [64]nearFrame
	sp := 0
	var overflow []nearFrame
	tight := t.tight
	fattened := t.fattened
	bestSlot := int32(-1)

	for {
		n := &nodes[cur.node]
		if n.child2 == nullNode {
			slot := n.child1
			d := cur.distSq
			valid := true
			if fattened {
				tb := &tight[slot]
				if tb.MinX > tb.MaxX {
					valid = false
				} else {
					d = tb.minDistSqRaw(x, y)
				}
			}
			if valid && (d < bestDistSq || (bestSlot < 0 && d <= bestDistSq)) {
				bestDistSq = d
				bestSlot = slot
				if bestDistSq == 0 {
					break
				}
			}
		} else {
			c1, c2 := n.child1, n.child2
			b1, b2 := &nodes[c1].box, &nodes[c2].box
			var d1, d2 float64
			ok1 := b1.MinX <= b1.MaxX
			if ok1 {
				d1 = b1.minDistSqRaw(x, y)
				ok1 = d1 < bestDistSq || (bestSlot < 0 && d1 <= bestDistSq)
			}
			ok2 := b2.MinX <= b2.MaxX
			if ok2 {
				d2 = b2.minDistSqRaw(x, y)
				ok2 = d2 < bestDistSq || (bestSlot < 0 && d2 <= bestDistSq)
			}
			if ok1 && ok2 {
				var far nearFrame
				if d1 <= d2 {
					cur = nearFrame{node: c1, distSq: d1}
					far = nearFrame{node: c2, distSq: d2}
				} else {
					cur = nearFrame{node: c2, distSq: d2}
					far = nearFrame{node: c1, distSq: d1}
				}
				if sp < len(stackBuf) {
					stackBuf[sp] = far
					sp++
				} else {
					overflow = append(overflow, far)
				}
				continue
			}
			if ok1 {
				cur = nearFrame{node: c1, distSq: d1}
				continue
			}
			if ok2 {
				cur = nearFrame{node: c2, distSq: d2}
				continue
			}
		}
		for {
			if sp == len(stackBuf) && len(overflow) > 0 {
				cur = overflow[len(overflow)-1]
				overflow = overflow[:len(overflow)-1]
			} else if sp > 0 {
				sp--
				cur = stackBuf[sp]
			} else {
				goto doneNear
			}
			if cur.distSq < bestDistSq || (bestSlot < 0 && cur.distSq <= bestDistSq) {
				break
			}
		}
	}
doneNear:

	if bestSlot < 0 {
		return 0, v, 0, false
	}
	return makeHandle(uint32(bestSlot), t.slotGen[bestSlot]), t.values[bestSlot], math.Sqrt(bestDistSq), true
}

type pqEntry struct {
	id     int32 // node index when !isItem, slot index when isItem
	isItem bool
	distSq float64
}

func pushPQ(h []pqEntry, e pqEntry) []pqEntry {
	h = append(h, e)
	i := len(h) - 1
	for i > 0 {
		p := (i - 1) >> 1
		if h[p].distSq <= h[i].distSq {
			break
		}
		h[p], h[i] = h[i], h[p]
		i = p
	}
	return h
}

func popPQ(h []pqEntry) (pqEntry, []pqEntry) {
	top := h[0]
	last := len(h) - 1
	h[0] = h[last]
	h = h[:last]
	i := 0
	for {
		l := 2*i + 1
		if l >= last {
			break
		}
		s := l
		if r := l + 1; r < last && h[r].distSq < h[l].distSq {
			s = r
		}
		if h[i].distSq <= h[s].distSq {
			break
		}
		h[i], h[s] = h[s], h[i]
		i = s
	}
	return top, h
}

// QueryNearest visits live non-empty entries in monotonically non-decreasing
// Euclidean distance order from (x, y), up to maxDist (pass math.Inf(1) for
// unbounded k-nearest search). Returning false from yield stops immediately.
func (t *Tree[T]) QueryNearest(x, y, maxDist float64, yield func(h Handle, v T, dist float64) bool) {
	if t.rootPlus1 == 0 || !(maxDist >= 0) || x != x || y != y {
		return
	}
	maxDistSq := maxDist * maxDist
	nodes := t.nodes
	root := t.rootPlus1 - 1
	rb := &nodes[root].box
	if rb.MinX > rb.MaxX {
		return
	}
	rd := rb.minDistSqRaw(x, y)
	if rd > maxDistSq {
		return
	}

	var pqBuf [64]pqEntry
	pq := pqBuf[:1]
	pq[0] = pqEntry{id: root, distSq: rd}
	tight := t.tight
	gens := t.slotGen
	vals := t.values
	fattened := t.fattened

	for len(pq) > 0 {
		var cur pqEntry
		cur, pq = popPQ(pq)
		if cur.distSq > maxDistSq {
			return
		}
		if cur.isItem {
			if !yield(makeHandle(uint32(cur.id), gens[cur.id]), vals[cur.id], math.Sqrt(cur.distSq)) {
				return
			}
			continue
		}
		n := &nodes[cur.id]
		if n.child2 == nullNode {
			slot := n.child1
			if !fattened {
				if !yield(makeHandle(uint32(slot), gens[slot]), vals[slot], math.Sqrt(cur.distSq)) {
					return
				}
				continue
			}
			tb := &tight[slot]
			if tb.MinX <= tb.MaxX {
				if d := tb.minDistSqRaw(x, y); d <= maxDistSq {
					pq = pushPQ(pq, pqEntry{id: slot, isItem: true, distSq: d})
				}
			}
			continue
		}
		c1 := n.child1
		if b1 := &nodes[c1].box; b1.MinX <= b1.MaxX {
			if d1 := b1.minDistSqRaw(x, y); d1 <= maxDistSq {
				pq = pushPQ(pq, pqEntry{id: c1, distSq: d1})
			}
		}
		c2 := n.child2
		if b2 := &nodes[c2].box; b2.MinX <= b2.MaxX {
			if d2 := b2.minDistSqRaw(x, y); d2 <= maxDistSq {
				pq = pushPQ(pq, pqEntry{id: c2, distSq: d2})
			}
		}
	}
}

type pairFrame struct {
	a, b int32
}

// Pairs visits every unordered pair of distinct live entries whose exact Boxes
// overlap, yielding each overlapping pair exactly once. Returning false stops
// traversal immediately.
func (t *Tree[T]) Pairs(yield func(a Handle, av T, b Handle, bv T) bool) {
	if t.rootPlus1 == 0 || t.count < 2 {
		return
	}
	nodes := t.nodes
	root := t.rootPlus1 - 1
	if nodes[root].isLeaf() {
		return
	}

	var stackBuf [128]pairFrame
	stack := stackBuf[:1]
	stack[0] = pairFrame{a: root, b: root}
	tight := t.tight
	gens := t.slotGen
	vals := t.values
	fattened := t.fattened

	for len(stack) > 0 {
		f := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		if f.a == f.b {
			n := &nodes[f.a]
			if n.child2 == nullNode {
				continue
			}
			c1, c2 := n.child1, n.child2
			if !nodes[c2].isLeaf() {
				stack = append(stack, pairFrame{a: c2, b: c2})
			}
			if !nodes[c1].isLeaf() {
				stack = append(stack, pairFrame{a: c1, b: c1})
			}
			b1, b2 := &nodes[c1].box, &nodes[c2].box
			if b1.MinX <= b1.MaxX && b2.MinX <= b2.MaxX &&
				b1.MinX <= b2.MaxX && b1.MaxX >= b2.MinX &&
				b1.MinY <= b2.MaxY && b1.MaxY >= b2.MinY {
				stack = append(stack, pairFrame{a: c1, b: c2})
			}
			continue
		}

		na, nb := &nodes[f.a], &nodes[f.b]
		leafA := na.child2 == nullNode
		leafB := nb.child2 == nullNode
		if leafA && leafB {
			sa, sb := na.child1, nb.child1
			if fattened {
				ta, tb := &tight[sa], &tight[sb]
				if !(ta.MinX <= ta.MaxX && tb.MinX <= tb.MaxX &&
					ta.MinX <= tb.MaxX && ta.MaxX >= tb.MinX &&
					ta.MinY <= tb.MaxY && ta.MaxY >= tb.MinY) {
					continue
				}
			}
			if !yield(makeHandle(uint32(sa), gens[sa]), vals[sa], makeHandle(uint32(sb), gens[sb]), vals[sb]) {
				return
			}
			continue
		}

		// Descend the taller (or internal) node to split larger volumes first.
		if leafB || (!leafA && na.height >= nb.height) {
			c1, c2 := na.child1, na.child2
			bb := &nb.box
			if b2 := &nodes[c2].box; b2.MinX <= b2.MaxX &&
				b2.MinX <= bb.MaxX && b2.MaxX >= bb.MinX &&
				b2.MinY <= bb.MaxY && b2.MaxY >= bb.MinY {
				stack = append(stack, pairFrame{a: c2, b: f.b})
			}
			if b1 := &nodes[c1].box; b1.MinX <= b1.MaxX &&
				b1.MinX <= bb.MaxX && b1.MaxX >= bb.MinX &&
				b1.MinY <= bb.MaxY && b1.MaxY >= bb.MinY {
				stack = append(stack, pairFrame{a: c1, b: f.b})
			}
		} else {
			c1, c2 := nb.child1, nb.child2
			ba := &na.box
			if b2 := &nodes[c2].box; b2.MinX <= b2.MaxX &&
				ba.MinX <= b2.MaxX && ba.MaxX >= b2.MinX &&
				ba.MinY <= b2.MaxY && ba.MaxY >= b2.MinY {
				stack = append(stack, pairFrame{a: f.a, b: c2})
			}
			if b1 := &nodes[c1].box; b1.MinX <= b1.MaxX &&
				ba.MinX <= b1.MaxX && ba.MaxX >= b1.MinX &&
				ba.MinY <= b1.MaxY && ba.MaxY >= b1.MinY {
				stack = append(stack, pairFrame{a: f.a, b: c1})
			}
		}
	}
}

// All visits every live entry in the tree (compatible with Go range-over-func).
func (t *Tree[T]) All(yield func(Handle, T) bool) {
	if t.count == 0 {
		return
	}
	for s, node := range t.slotNode {
		if node == nullNode {
			continue
		}
		if !yield(makeHandle(uint32(s), t.slotGen[s]), t.values[s]) {
			return
		}
	}
}
