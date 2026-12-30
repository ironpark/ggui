package bvh

import "math"

// --- Fast Top-Down Binned SAH Bulk Build & Rebuild ---

const sahBins = 12

type buildPrim struct {
	box  Box
	slot int32
}

// Build replaces all contents of t with entries using a fast top-down
// binned-SAH builder, returning the created handles in the same order as
// entries. Pass a reusable dst slice (or nil) to avoid allocating the handle
// slice. All previously issued handles become invalid.
func (t *Tree[T]) Build(entries []Entry[T], dst []Handle) []Handle {
	t.Clear()
	n := len(entries)
	out := dst[:0]
	if n == 0 {
		return out
	}
	if cap(out) < n {
		out = make([]Handle, n)
	} else {
		out = out[:n]
	}
	t.Reserve(n)
	prims := t.primBuf[:0]
	if cap(prims) < n {
		prims = make([]buildPrim, n)
	} else {
		prims = prims[:n]
	}

	cMinX, cMinY := math.Inf(1), math.Inf(1)
	cMaxX, cMaxY := math.Inf(-1), math.Inf(-1)
	validCount := 0
	for i := range entries {
		tb := entries[i].Box.sanitize()
		slot, h := t.allocSlot(tb, entries[i].Value)
		out[i] = h
		prims[i] = buildPrim{box: tb, slot: slot}
		if tb.MinX <= tb.MaxX {
			validCount++
			cx := tb.MinX + tb.MaxX
			cy := tb.MinY + tb.MaxY
			if cx < cMinX {
				cMinX = cx
			}
			if cx > cMaxX {
				cMaxX = cx
			}
			if cy < cMinY {
				cMinY = cy
			}
			if cy > cMaxY {
				cMaxY = cy
			}
		}
	}
	t.count = n
	t.buildFromPrims(prims, cMinX, cMinY, cMaxX, cMaxY, validCount)
	t.primBuf = prims[:0]
	return out
}

// Rebuild reconstructs the BVH hierarchy from scratch using top-down binned
// SAH to restore optimal query quality and compact the node arena. Every live
// Handle remains valid.
func (t *Tree[T]) Rebuild() {
	if t.count == 0 {
		t.nodes = t.nodes[:0]
		t.rootPlus1 = 0
		t.freeNodePlus1 = 0
		t.fattened = t.fatMargin > 0 || t.fatRatio > 0 || t.dispMult > 0
		return
	}
	prims := t.primBuf[:0]
	if cap(prims) < t.count {
		prims = make([]buildPrim, 0, t.count)
	}
	cMinX, cMinY := math.Inf(1), math.Inf(1)
	cMaxX, cMaxY := math.Inf(-1), math.Inf(-1)
	validCount := 0
	for s, node := range t.slotNode {
		if node != nullNode {
			tb := t.tight[s]
			prims = append(prims, buildPrim{box: tb, slot: int32(s)})
			if tb.MinX <= tb.MaxX {
				validCount++
				cx := tb.MinX + tb.MaxX
				cy := tb.MinY + tb.MaxY
				if cx < cMinX {
					cMinX = cx
				}
				if cx > cMaxX {
					cMaxX = cx
				}
				if cy < cMinY {
					cMinY = cy
				}
				if cy > cMaxY {
					cMaxY = cy
				}
			}
		}
	}
	t.buildFromPrims(prims, cMinX, cMinY, cMaxX, cMaxY, validCount)
	t.primBuf = prims[:0]
}

func (t *Tree[T]) buildFromPrims(prims []buildPrim, cMinX, cMinY, cMaxX, cMaxY float64, validCount int) {
	n := len(prims)
	t.freeNodePlus1 = 0
	t.rootPlus1 = 0
	if n == 0 {
		t.nodes = t.nodes[:0]
		return
	}
	need := 2*n - 1
	if cap(t.nodes) < need {
		t.nodes = make([]treeNode, need)
	} else {
		t.nodes = t.nodes[:need]
	}
	t.fattened = t.fatMargin > 0 || t.fatRatio > 0 || t.dispMult > 0
	nextNode := int32(0)
	root := t.buildSubtree(prims, nullNode, cMinX, cMinY, cMaxX, cMaxY, validCount, &nextNode)
	t.setRoot(root)
}

func centroidBounds(prims []buildPrim) (cMinX, cMinY, cMaxX, cMaxY float64, validCount int) {
	cMinX, cMinY = math.Inf(1), math.Inf(1)
	cMaxX, cMaxY = math.Inf(-1), math.Inf(-1)
	for i := range prims {
		b := &prims[i].box
		if b.MinX > b.MaxX {
			continue
		}
		validCount++
		cx := b.MinX + b.MaxX
		cy := b.MinY + b.MaxY
		if cx < cMinX {
			cMinX = cx
		}
		if cx > cMaxX {
			cMaxX = cx
		}
		if cy < cMinY {
			cMinY = cy
		}
		if cy > cMaxY {
			cMaxY = cy
		}
	}
	return cMinX, cMinY, cMaxX, cMaxY, validCount
}

func (t *Tree[T]) makeLeafIn(p buildPrim, parent int32, nextNode *int32) int32 {
	fb := p.box
	if t.fattened {
		fb = t.fattenBox(p.box, 0, 0)
	}
	id := *nextNode
	*nextNode++
	t.nodes[id] = treeNode{
		box:    fb,
		parent: parent,
		child1: p.slot,
		child2: nullNode,
		height: 0,
	}
	t.slotNode[p.slot] = id
	return id
}

func (t *Tree[T]) makePairIn(a, b buildPrim, parent int32, nextNode *int32) int32 {
	id := *nextNode
	*nextNode++
	c1 := t.makeLeafIn(a, id, nextNode)
	c2 := t.makeLeafIn(b, id, nextNode)
	t.nodes[id] = treeNode{
		box:    unionRaw(t.nodes[c1].box, t.nodes[c2].box),
		parent: parent,
		child1: c1,
		child2: c2,
		height: 1,
	}
	return id
}

func (t *Tree[T]) buildSubtree(prims []buildPrim, parent int32, cMinX, cMinY, cMaxX, cMaxY float64, validCount int, nextNode *int32) int32 {
	n := len(prims)
	switch n {
	case 1:
		return t.makeLeafIn(prims[0], parent, nextNode)
	case 2:
		return t.makePairIn(prims[0], prims[1], parent, nextNode)
	case 3:
		// Exact optimal SAH for 3 items: group the tightest pair under one internal node.
		p01 := halfPerimRaw(unionRaw(prims[0].box, prims[1].box))
		p02 := halfPerimRaw(unionRaw(prims[0].box, prims[2].box))
		p12 := halfPerimRaw(unionRaw(prims[1].box, prims[2].box))
		var solo, a, b buildPrim
		switch {
		case p01 <= p02 && p01 <= p12:
			solo, a, b = prims[2], prims[0], prims[1]
		case p02 <= p12:
			solo, a, b = prims[1], prims[0], prims[2]
		default:
			solo, a, b = prims[0], prims[1], prims[2]
		}
		id := *nextNode
		*nextNode++
		c1 := t.makeLeafIn(solo, id, nextNode)
		c2 := t.makePairIn(a, b, id, nextNode)
		t.nodes[id] = treeNode{
			box:    unionRaw(t.nodes[c1].box, t.nodes[c2].box),
			parent: parent,
			child1: c1,
			child2: c2,
			height: 2,
		}
		return id
	case 4:
		// Exact optimal 2+2 SAH pairing for 4 items in 6 unions, zero loops.
		c01 := halfPerimRaw(unionRaw(prims[0].box, prims[1].box)) + halfPerimRaw(unionRaw(prims[2].box, prims[3].box))
		c02 := halfPerimRaw(unionRaw(prims[0].box, prims[2].box)) + halfPerimRaw(unionRaw(prims[1].box, prims[3].box))
		c03 := halfPerimRaw(unionRaw(prims[0].box, prims[3].box)) + halfPerimRaw(unionRaw(prims[1].box, prims[2].box))
		var a, b, c, d buildPrim
		switch {
		case c01 <= c02 && c01 <= c03:
			a, b, c, d = prims[0], prims[1], prims[2], prims[3]
		case c02 <= c03:
			a, b, c, d = prims[0], prims[2], prims[1], prims[3]
		default:
			a, b, c, d = prims[0], prims[3], prims[1], prims[2]
		}
		id := *nextNode
		*nextNode++
		c1 := t.makePairIn(a, b, id, nextNode)
		c2 := t.makePairIn(c, d, id, nextNode)
		t.nodes[id] = treeNode{
			box:    unionRaw(t.nodes[c1].box, t.nodes[c2].box),
			parent: parent,
			child1: c1,
			child2: c2,
			height: 2,
		}
		return id
	}

	mid := n / 2
	var lMinX, lMinY, lMaxX, lMaxY float64
	var rMinX, rMinY, rMaxX, rMaxY float64
	var lValid, rValid int
	partitioned := false

	extX := cMaxX - cMinX
	extY := cMaxY - cMinY
	if validCount >= 2 && (extX > 0 || extY > 0) && !math.IsInf(extX, 0) && !math.IsInf(extY, 0) {
		useX := extX >= extY
		cMin, ext := cMinY, extY
		if useX {
			cMin, ext = cMinX, extX
		}

		// For small partitions (5..16), split directly at the spatial midpoint
		// of the longest centroid axis in a single pass (skipping 12-bin SAH
		// setup), while keeping full 12-bin SAH for all upper levels (n > 16).
		var splitVal float64
		haveSplit := false
		if n <= 16 {
			splitVal = cMin + 0.5*ext
			haveSplit = true
		} else {
			var binBox [sahBins]Box
			var binCnt [sahBins]int32
			for i := range sahBins {
				binBox[i] = emptySentinel
			}
			scale := float64(sahBins) / ext
			if useX {
				for i := range prims {
					b := &prims[i].box
					if b.MinX > b.MaxX {
						binCnt[0]++
						continue
					}
					bi := int(((b.MinX + b.MaxX) - cMin) * scale)
					if bi < 0 {
						bi = 0
					} else if bi >= sahBins {
						bi = sahBins - 1
					}
					binCnt[bi]++
					binBox[bi] = unionRaw(binBox[bi], *b)
				}
			} else {
				for i := range prims {
					b := &prims[i].box
					if b.MinX > b.MaxX {
						binCnt[0]++
						continue
					}
					bi := int(((b.MinY + b.MaxY) - cMin) * scale)
					if bi < 0 {
						bi = 0
					} else if bi >= sahBins {
						bi = sahBins - 1
					}
					binCnt[bi]++
					binBox[bi] = unionRaw(binBox[bi], *b)
				}
			}

			var leftBox [sahBins - 1]Box
			var leftCnt [sahBins - 1]int32
			lb := emptySentinel
			var lc int32
			for i := range sahBins - 1 {
				lb = unionRaw(lb, binBox[i])
				lc += binCnt[i]
				leftBox[i] = lb
				leftCnt[i] = lc
			}

			rb := emptySentinel
			var rc int32
			bestSplit := -1
			bestCost := math.Inf(1)
			for i := sahBins - 2; i >= 0; i-- {
				rb = unionRaw(rb, binBox[i+1])
				rc += binCnt[i+1]
				if leftCnt[i] == 0 || rc == 0 {
					continue
				}
				cost := float64(leftCnt[i])*halfPerimRaw(leftBox[i]) + float64(rc)*halfPerimRaw(rb)
				if cost < bestCost {
					bestCost = cost
					bestSplit = i
				}
			}
			if bestSplit >= 0 {
				splitVal = cMin + float64(bestSplit+1)*(ext/float64(sahBins))
				haveSplit = true
			}
		}

		if haveSplit {
			// Single-threshold in-place Hoare partition while simultaneously
			// accumulating child centroid bounds (eliminating a full pass).
			lMinX, lMinY = math.Inf(1), math.Inf(1)
			lMaxX, lMaxY = math.Inf(-1), math.Inf(-1)
			rMinX, rMinY = math.Inf(1), math.Inf(1)
			rMaxX, rMaxY = math.Inf(-1), math.Inf(-1)

			i, j := 0, n-1
			for i <= j {
				b := &prims[i].box
				if b.MinX > b.MaxX {
					i++
					continue
				}
				cx := b.MinX + b.MaxX
				cy := b.MinY + b.MaxY
				goLeft := cy < splitVal
				if useX {
					goLeft = cx < splitVal
				}
				if goLeft {
					lValid++
					if cx < lMinX {
						lMinX = cx
					}
					if cx > lMaxX {
						lMaxX = cx
					}
					if cy < lMinY {
						lMinY = cy
					}
					if cy > lMaxY {
						lMaxY = cy
					}
					i++
				} else {
					rValid++
					if cx < rMinX {
						rMinX = cx
					}
					if cx > rMaxX {
						rMaxX = cx
					}
					if cy < rMinY {
						rMinY = cy
					}
					if cy > rMaxY {
						rMaxY = cy
					}
					prims[i], prims[j] = prims[j], prims[i]
					j--
				}
			}
			if i > 0 && i < n {
				mid = i
				partitioned = true
			}
		}
	}

	if !partitioned {
		lMinX, lMinY, lMaxX, lMaxY, lValid = centroidBounds(prims[:mid])
		rMinX, rMinY, rMaxX, rMaxY, rValid = centroidBounds(prims[mid:])
	}

	id := *nextNode
	*nextNode++
	c1 := t.buildSubtree(prims[:mid], id, lMinX, lMinY, lMaxX, lMaxY, lValid, nextNode)
	c2 := t.buildSubtree(prims[mid:], id, rMinX, rMinY, rMaxX, rMaxY, rValid, nextNode)
	t.nodes[id] = treeNode{
		box:    unionRaw(t.nodes[c1].box, t.nodes[c2].box),
		parent: parent,
		child1: c1,
		child2: c2,
		height: 1 + max(t.nodes[c1].height, t.nodes[c2].height),
	}
	return id
}
