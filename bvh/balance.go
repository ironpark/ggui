package bvh

import "math"

// --- Dynamic SAH insertion, removal, and tree rotations ---

type sahCand struct {
	node      int32
	height    int32
	inherited float64
}

func halfPerimRaw(b Box) float64 {
	if b.MinX > b.MaxX {
		return 0
	}
	return (b.MaxX - b.MinX) + (b.MaxY - b.MinY)
}

func (t *Tree[T]) findBestSibling(leafBox Box) int32 {
	root := t.root()
	nodes := t.nodes
	leafPerim := halfPerimRaw(leafBox)

	best := root
	bestCost := halfPerimRaw(unionRaw(nodes[root].box, leafBox))
	bestHeight := nodes[root].height
	if nodes[root].isLeaf() {
		return root
	}

	// Branch-and-bound priority queue (min-heap on inheritedCost, breaking ties
	// by smaller subtree height so identical/degenerate boxes stay O(log N)).
	heap := t.candBuf[:0]
	rootDelta := bestCost - halfPerimRaw(nodes[root].box)
	if rootDelta != rootDelta || rootDelta < 0 {
		rootDelta = 0
	}
	if lb := leafPerim + rootDelta; lb < bestCost || (lb == bestCost && bestHeight > 0) {
		c1, c2 := nodes[root].child1, nodes[root].child2
		heap = pushCand(heap, sahCand{node: c1, height: nodes[c1].height, inherited: rootDelta})
		heap = pushCand(heap, sahCand{node: c2, height: nodes[c2].height, inherited: rootDelta})
	}

	for len(heap) > 0 {
		var cur sahCand
		cur, heap = popCand(heap)
		lb := leafPerim + cur.inherited
		if lb > bestCost || (lb == bestCost && (bestHeight == 0 || cur.height >= bestHeight)) {
			// Remaining candidates have >= cur.inherited (and if equal, >= cur.height),
			// so none can improve (bestCost, bestHeight).
			break
		}
		n := &nodes[cur.node]
		combined := halfPerimRaw(unionRaw(n.box, leafBox))
		cost := combined + cur.inherited
		if cost < bestCost || (cost == bestCost && n.height < bestHeight) {
			bestCost = cost
			bestHeight = n.height
			best = cur.node
		}
		if !n.isLeaf() {
			delta := combined - halfPerimRaw(n.box)
			if delta != delta || delta < 0 {
				delta = 0
			}
			childInherited := cur.inherited + delta
			if clb := leafPerim + childInherited; clb < bestCost || (clb == bestCost && bestHeight > 0) {
				c1, c2 := n.child1, n.child2
				heap = pushCand(heap, sahCand{node: c1, height: nodes[c1].height, inherited: childInherited})
				heap = pushCand(heap, sahCand{node: c2, height: nodes[c2].height, inherited: childInherited})
			}
		}
	}
	t.candBuf = heap[:0]
	return best
}

func candLess(a, b sahCand) bool {
	if a.inherited != b.inherited {
		return a.inherited < b.inherited
	}
	return a.height < b.height
}

func pushCand(h []sahCand, c sahCand) []sahCand {
	h = append(h, c)
	i := len(h) - 1
	for i > 0 {
		p := (i - 1) >> 1
		if !candLess(h[i], h[p]) {
			break
		}
		h[p], h[i] = h[i], h[p]
		i = p
	}
	return h
}

func popCand(h []sahCand) (sahCand, []sahCand) {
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
		if r := l + 1; r < last && candLess(h[r], h[l]) {
			s = r
		}
		if !candLess(h[s], h[i]) {
			break
		}
		h[i], h[s] = h[s], h[i]
		i = s
	}
	return top, h
}

// refitAndRotate walks up to the root, applying height-balancing and
// surface-area-reducing rotations (Erin Catto / Box2D v3 style) while
// refreshing node heights and bounding boxes.
func (t *Tree[T]) refitAndRotate(index int32) {
	nodes := t.nodes
	for index != nullNode {
		index = t.balance(index)
		n := &nodes[index]
		c1 := &nodes[n.child1]
		c2 := &nodes[n.child2]
		n.height = 1 + max(c1.height, c2.height)
		n.box = unionRaw(c1.box, c2.box)
		index = n.parent
	}
}

func (t *Tree[T]) balance(iA int32) int32 {
	nodes := t.nodes
	a := &nodes[iA]
	if a.isLeaf() {
		return iA
	}
	iB := a.child1
	iC := a.child2
	b := &nodes[iB]
	c := &nodes[iC]
	if b.isLeaf() && c.isLeaf() {
		return iA
	}

	// First check AVL height balance to guarantee O(log N) worst-case depth
	// even when many identical or degenerate boxes are inserted.
	bal := c.height - b.height
	if bal > 1 {
		// Rotate C up (C is guaranteed internal since c.height >= b.height + 2 >= 2).
		iF := c.child1
		iG := c.child2
		f := &nodes[iF]
		g := &nodes[iG]

		c.child1 = iA
		c.parent = a.parent
		a.parent = iC
		if c.parent != nullNode {
			if nodes[c.parent].child1 == iA {
				nodes[c.parent].child1 = iC
			} else {
				nodes[c.parent].child2 = iC
			}
		} else {
			t.setRoot(iC)
		}

		// Pick the child of C that yields the smaller A bounding box when
		// height is tied, or keep the taller child directly under C.
		keepF := f.height > g.height
		if f.height == g.height {
			keepF = halfPerimRaw(unionRaw(b.box, g.box)) < halfPerimRaw(unionRaw(b.box, f.box))
		}
		if keepF {
			c.child2 = iF
			a.child2 = iG
			g.parent = iA
			a.box = unionRaw(b.box, g.box)
			c.box = unionRaw(a.box, f.box)
			a.height = 1 + max(b.height, g.height)
			c.height = 1 + max(a.height, f.height)
		} else {
			c.child2 = iG
			a.child2 = iF
			f.parent = iA
			a.box = unionRaw(b.box, f.box)
			c.box = unionRaw(a.box, g.box)
			a.height = 1 + max(b.height, f.height)
			c.height = 1 + max(a.height, g.height)
		}
		return iC
	}
	if bal < -1 {
		// Rotate B up.
		iD := b.child1
		iE := b.child2
		d := &nodes[iD]
		e := &nodes[iE]

		b.child1 = iA
		b.parent = a.parent
		a.parent = iB
		if b.parent != nullNode {
			if nodes[b.parent].child1 == iA {
				nodes[b.parent].child1 = iB
			} else {
				nodes[b.parent].child2 = iB
			}
		} else {
			t.setRoot(iB)
		}

		keepD := d.height > e.height
		if d.height == e.height {
			keepD = halfPerimRaw(unionRaw(c.box, e.box)) < halfPerimRaw(unionRaw(c.box, d.box))
		}
		if keepD {
			b.child2 = iD
			a.child1 = iE
			e.parent = iA
			a.box = unionRaw(c.box, e.box)
			b.box = unionRaw(a.box, d.box)
			a.height = 1 + max(c.height, e.height)
			b.height = 1 + max(a.height, d.height)
		} else {
			b.child2 = iE
			a.child1 = iD
			d.parent = iA
			a.box = unionRaw(c.box, d.box)
			b.box = unionRaw(a.box, e.box)
			a.height = 1 + max(c.height, d.height)
			b.height = 1 + max(a.height, e.height)
		}
		return iB
	}

	// Height is balanced: check the 4 single SAH rotations (swapping a child
	// with a nephew) and apply the one that strictly shrinks child perimeter
	// without breaking height balance.
	baseCost := halfPerimRaw(b.box) + halfPerimRaw(c.box)
	if math.IsInf(baseCost, 0) || baseCost != baseCost {
		return iA
	}
	bestCost := baseCost
	bestMove := 0

	if !b.isLeaf() {
		iD, iE := b.child1, b.child2
		d, e := &nodes[iD], &nodes[iE]
		// Move 1: swap C and D -> B holds (C, E), A holds (B, D).
		if abs32(max(c.height, e.height)+1-d.height) <= 1 {
			cost := halfPerimRaw(unionRaw(c.box, e.box)) + halfPerimRaw(d.box)
			if cost < bestCost {
				bestCost, bestMove = cost, 1
			}
		}
		// Move 2: swap C and E -> B holds (D, C), A holds (B, E).
		if abs32(max(d.height, c.height)+1-e.height) <= 1 {
			cost := halfPerimRaw(unionRaw(d.box, c.box)) + halfPerimRaw(e.box)
			if cost < bestCost {
				bestCost, bestMove = cost, 2
			}
		}
	}
	if !c.isLeaf() {
		iF, iG := c.child1, c.child2
		f, g := &nodes[iF], &nodes[iG]
		// Move 3: swap B and F -> C holds (B, G), A holds (F, C).
		if abs32(max(b.height, g.height)+1-f.height) <= 1 {
			cost := halfPerimRaw(unionRaw(b.box, g.box)) + halfPerimRaw(f.box)
			if cost < bestCost {
				bestCost, bestMove = cost, 3
			}
		}
		// Move 4: swap B and G -> C holds (F, B), A holds (G, C).
		if abs32(max(f.height, b.height)+1-g.height) <= 1 {
			cost := halfPerimRaw(unionRaw(f.box, b.box)) + halfPerimRaw(g.box)
			if cost < bestCost {
				bestCost, bestMove = cost, 4
			}
		}
	}

	switch bestMove {
	case 1: // swap C and D
		iD, iE := b.child1, b.child2
		b.child1 = iC
		c.parent = iB
		a.child2 = iD
		nodes[iD].parent = iA
		b.box = unionRaw(c.box, nodes[iE].box)
		b.height = 1 + max(c.height, nodes[iE].height)
	case 2: // swap C and E
		iD, iE := b.child1, b.child2
		b.child2 = iC
		c.parent = iB
		a.child2 = iE
		nodes[iE].parent = iA
		b.box = unionRaw(nodes[iD].box, c.box)
		b.height = 1 + max(nodes[iD].height, c.height)
	case 3: // swap B and F
		iF, iG := c.child1, c.child2
		c.child1 = iB
		b.parent = iC
		a.child1 = iF
		nodes[iF].parent = iA
		c.box = unionRaw(b.box, nodes[iG].box)
		c.height = 1 + max(b.height, nodes[iG].height)
	case 4: // swap B and G
		iF, iG := c.child1, c.child2
		c.child2 = iB
		b.parent = iC
		a.child1 = iG
		nodes[iG].parent = iA
		c.box = unionRaw(nodes[iF].box, b.box)
		c.height = 1 + max(nodes[iF].height, b.height)
	}
	return iA
}

func abs32(x int32) int32 {
	if x < 0 {
		return -x
	}
	return x
}
