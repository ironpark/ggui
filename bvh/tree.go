package bvh

import (
	"errors"
	"fmt"
	"math"
)

// Handle uniquely identifies an entry stored in a [Tree].
//
// Handles are generational: removing an entry invalidates its handle even
// after the underlying slot is reused by a future Insert. The zero Handle is
// always invalid.
type Handle uint64

// Valid reports whether h is a non-zero handle. It does not check liveness
// against a specific Tree; use [Tree.Has] or [Tree.Get] for liveness.
func (h Handle) Valid() bool { return h != 0 }

func makeHandle(slot, gen uint32) Handle { return Handle(gen)<<32 | Handle(slot) }
func (h Handle) slot() uint32            { return uint32(h) }
func (h Handle) gen() uint32             { return uint32(h >> 32) }

// Entry pairs a bounding box and payload value for bulk [Tree.Build].
type Entry[T any] struct {
	Box   Box
	Value T
}

// Options configures optional AABB fattening on a [Tree].
//
// The zero Options uses exact (unfattened) leaf boxes, which works across all
// coordinate scales with zero false positives and optimal SAH quality.
// Dynamic scenes with moving objects can set FatMargin (absolute padding)
// and/or FatRatio (padding proportional to each box's width/height) plus
// DisplacementMultiplier to absorb small movements in O(1) without reinserting
// nodes into the tree.
type Options struct {
	FatMargin              float64
	FatRatio               float64
	DisplacementMultiplier float64
}

const nullNode int32 = -1

// treeNode is a 48-byte, pointer-free node in the flat BVH arena.
// Because it holds no Go pointers, []treeNode is allocated in noscan memory
// and never scanned by the garbage collector.
type treeNode struct {
	box    Box   // fattened AABB for leaves; exact union of children for internal nodes
	parent int32 // parent node index, or next free node index when height < 0
	child1 int32 // left child index for internal nodes; item slot index for leaves
	child2 int32 // right child index for internal nodes; nullNode for leaves
	height int32 // 0 = leaf, >0 = internal, -1 = free
}

func (n *treeNode) isLeaf() bool { return n.child2 == nullNode }

// Tree is a generic, cache-friendly 2D dynamic and bulk-buildable spatial BVH.
//
// Its zero value is an empty Tree ready for use without initialization.
// Tree supports:
//   - Incremental Insert, Update, UpdateDisplaced, and Remove with Erin Catto's
//     branch-and-bound SAH sibling search and surface-area-reducing tree rotations.
//   - Fast O(N log N) top-down binned-SAH bulk Build and handle-preserving Rebuild.
//   - Zero-allocation point, box, circle, raycast, nearest-neighbor, and
//     overlapping-pair queries.
//
// Tree is not safe for concurrent mutation; concurrent read-only queries are
// safe once mutation finishes.
type Tree[T any] struct {
	nodes    []treeNode
	tight    []Box
	slotNode []int32
	slotGen  []uint32
	slotNext []int32
	values   []T

	// Stored as index+1 so the zero value Tree[T]{} represents all-null cleanly.
	rootPlus1     int32
	freeNodePlus1 int32
	freeSlotPlus1 int32
	count         int

	fatMargin float64
	fatRatio  float64
	dispMult  float64
	fattened  bool

	// Reusable scratch buffers for SAH insertion and bulk Build/Rebuild.
	candBuf []sahCand
	primBuf []buildPrim
}

type buildPrim struct {
	box  Box
	slot int32
}

type sahCand struct {
	node      int32
	height    int32
	inherited float64
}

// New creates an empty Tree configured with opts and preallocated capacity for
// capHint entries.
func New[T any](capHint int, opts Options) *Tree[T] {
	t := &Tree[T]{}
	t.SetOptions(opts)
	if capHint > 0 {
		t.Reserve(capHint)
	}
	return t
}

// SetOptions updates the AABB fattening configuration used for subsequent
// inserts and updates. Negative values are clamped to 0.
func (t *Tree[T]) SetOptions(opts Options) {
	if opts.FatMargin > 0 && !math.IsNaN(opts.FatMargin) {
		t.fatMargin = opts.FatMargin
	} else {
		t.fatMargin = 0
	}
	if opts.FatRatio > 0 && !math.IsNaN(opts.FatRatio) {
		t.fatRatio = opts.FatRatio
	} else {
		t.fatRatio = 0
	}
	if opts.DisplacementMultiplier > 0 && !math.IsNaN(opts.DisplacementMultiplier) {
		t.dispMult = opts.DisplacementMultiplier
	} else {
		t.dispMult = 0
	}
	if t.fatMargin > 0 || t.fatRatio > 0 || t.dispMult > 0 {
		t.fattened = true
	}
}

// Reserve preallocates backing storage for at least n entries.
func (t *Tree[T]) Reserve(n int) {
	if n <= 0 {
		return
	}
	needNodes := max(2*n-1, 1)
	if cap(t.nodes) < needNodes {
		nn := make([]treeNode, len(t.nodes), needNodes)
		copy(nn, t.nodes)
		t.nodes = nn
	}
	if cap(t.tight) < n {
		nt := make([]Box, len(t.tight), n)
		copy(nt, t.tight)
		t.tight = nt
		sn := make([]int32, len(t.slotNode), n)
		copy(sn, t.slotNode)
		t.slotNode = sn
		sg := make([]uint32, len(t.slotGen), n)
		copy(sg, t.slotGen)
		t.slotGen = sg
		sx := make([]int32, len(t.slotNext), n)
		copy(sx, t.slotNext)
		t.slotNext = sx
		nv := make([]T, len(t.values), n)
		copy(nv, t.values)
		t.values = nv
	}
}

// Len returns the number of live entries in the tree.
func (t *Tree[T]) Len() int { return t.count }

// Bounds returns the root bounding box enclosing all entries, or EmptyBox if empty.
func (t *Tree[T]) Bounds() Box {
	if t.rootPlus1 == 0 {
		return emptySentinel
	}
	return t.nodes[t.rootPlus1-1].box
}

// Clear removes all entries while keeping allocated capacity for reuse.
// All previously issued handles become invalid.
func (t *Tree[T]) Clear() {
	if t.count == 0 && len(t.nodes) == 0 {
		t.fattened = t.fatMargin > 0 || t.fatRatio > 0 || t.dispMult > 0
		return
	}
	clear(t.values)
	// Keep generations monotonic across Clear so stale handles stay invalid forever.
	for i := range t.slotNode {
		if t.slotNode[i] != nullNode {
			t.slotNode[i] = nullNode
			g := t.slotGen[i] + 1
			if g == 0 {
				g = 1
			}
			t.slotGen[i] = g
			t.slotNext[i] = t.freeSlotPlus1 - 1
			t.freeSlotPlus1 = int32(i) + 1
		}
	}
	t.nodes = t.nodes[:0]
	t.rootPlus1 = 0
	t.freeNodePlus1 = 0
	t.count = 0
	t.fattened = t.fatMargin > 0 || t.fatRatio > 0 || t.dispMult > 0
}

func (t *Tree[T]) root() int32 { return t.rootPlus1 - 1 }
func (t *Tree[T]) setRoot(r int32) {
	t.rootPlus1 = r + 1
}

func (t *Tree[T]) allocNode() int32 {
	if t.freeNodePlus1 != 0 {
		id := t.freeNodePlus1 - 1
		t.freeNodePlus1 = t.nodes[id].parent + 1
		t.nodes[id].parent = nullNode
		t.nodes[id].child1 = nullNode
		t.nodes[id].child2 = nullNode
		t.nodes[id].height = 0
		return id
	}
	id := int32(len(t.nodes))
	t.nodes = append(t.nodes, treeNode{
		parent: nullNode,
		child1: nullNode,
		child2: nullNode,
	})
	return id
}

func (t *Tree[T]) freeNode(id int32) {
	t.nodes[id].parent = t.freeNodePlus1 - 1
	t.nodes[id].child1 = nullNode
	t.nodes[id].child2 = nullNode
	t.nodes[id].height = -1
	t.freeNodePlus1 = id + 1
}

func (t *Tree[T]) allocSlot(box Box, v T) (int32, Handle) {
	if t.freeSlotPlus1 != 0 {
		s := t.freeSlotPlus1 - 1
		t.freeSlotPlus1 = t.slotNext[s] + 1
		t.tight[s] = box
		t.values[s] = v
		t.slotNode[s] = nullNode
		t.slotNext[s] = nullNode
		return s, makeHandle(uint32(s), t.slotGen[s])
	}
	s := int32(len(t.tight))
	t.tight = append(t.tight, box)
	t.slotNode = append(t.slotNode, nullNode)
	t.slotGen = append(t.slotGen, 1)
	t.slotNext = append(t.slotNext, nullNode)
	t.values = append(t.values, v)
	return s, makeHandle(uint32(s), 1)
}

func (t *Tree[T]) freeSlot(s int32) {
	var zero T
	t.values[s] = zero
	t.tight[s] = emptySentinel
	t.slotNode[s] = nullNode
	g := t.slotGen[s] + 1
	if g == 0 {
		g = 1
	}
	t.slotGen[s] = g
	t.slotNext[s] = t.freeSlotPlus1 - 1
	t.freeSlotPlus1 = s + 1
}

func (t *Tree[T]) resolve(h Handle) (int32, bool) {
	if h == 0 {
		return -1, false
	}
	s := h.slot()
	if int(s) >= len(t.slotNode) {
		return -1, false
	}
	if t.slotNode[s] == nullNode || t.slotGen[s] != h.gen() {
		return -1, false
	}
	return int32(s), true
}

func (t *Tree[T]) fattenBox(b Box, dx, dy float64) Box {
	if b.IsEmpty() {
		return emptySentinel
	}
	if t.fatMargin == 0 && t.fatRatio == 0 && (dx == 0 && dy == 0 || t.dispMult == 0) {
		return b
	}
	mx := t.fatMargin + t.fatRatio*(b.MaxX-b.MinX)
	my := t.fatMargin + t.fatRatio*(b.MaxY-b.MinY)
	out := Box{
		MinX: b.MinX - mx,
		MinY: b.MinY - my,
		MaxX: b.MaxX + mx,
		MaxY: b.MaxY + my,
	}
	if t.dispMult > 0 {
		if pdx := dx * t.dispMult; !math.IsNaN(pdx) {
			if pdx < 0 {
				out.MinX += pdx
			} else {
				out.MaxX += pdx
			}
		}
		if pdy := dy * t.dispMult; !math.IsNaN(pdy) {
			if pdy < 0 {
				out.MinY += pdy
			} else {
				out.MaxY += pdy
			}
		}
	}
	return out.sanitize()
}

// Has reports whether h refers to a live entry in the tree.
func (t *Tree[T]) Has(h Handle) bool {
	_, ok := t.resolve(h)
	return ok
}

// Get returns the value associated with h and true, or the zero value and
// false if h is invalid or was removed.
func (t *Tree[T]) Get(h Handle) (T, bool) {
	s, ok := t.resolve(h)
	if !ok {
		var zero T
		return zero, false
	}
	return t.values[s], true
}

// SetValue replaces the payload stored at live handle h without modifying its
// bounding box or tree structure. Returns false if h is invalid.
func (t *Tree[T]) SetValue(h Handle, v T) bool {
	s, ok := t.resolve(h)
	if !ok {
		return false
	}
	t.values[s] = v
	return true
}

// BoundsOf returns the exact (unfattened) Box of h and true, or EmptyBox and
// false if h is invalid or was removed.
func (t *Tree[T]) BoundsOf(h Handle) (Box, bool) {
	s, ok := t.resolve(h)
	if !ok {
		return emptySentinel, false
	}
	return t.tight[s], true
}

// Insert adds value v with bounds b to the tree and returns its Handle.
func (t *Tree[T]) Insert(b Box, v T) Handle {
	tb := b.sanitize()
	fb := t.fattenBox(tb, 0, 0)
	if fb != tb {
		t.fattened = true
	}
	slot, h := t.allocSlot(tb, v)
	leaf := t.allocNode()
	t.nodes[leaf] = treeNode{
		box:    fb,
		parent: nullNode,
		child1: slot,
		child2: nullNode,
		height: 0,
	}
	t.slotNode[slot] = leaf
	t.insertLeaf(leaf)
	t.count++
	return h
}

// Remove deletes the entry identified by h in O(log N) time.
// Returns false if h is invalid or was already removed.
func (t *Tree[T]) Remove(h Handle) bool {
	slot, ok := t.resolve(h)
	if !ok {
		return false
	}
	leaf := t.slotNode[slot]
	t.removeLeaf(leaf)
	t.freeNode(leaf)
	t.freeSlot(slot)
	t.count--
	return true
}

// Update updates the bounds of live entry h. If the new bounds remain inside
// the leaf's fattened AABB, Update finishes in O(1) without modifying the tree.
// Returns false if h is invalid or was removed.
func (t *Tree[T]) Update(h Handle, b Box) bool {
	return t.UpdateDisplaced(h, b, 0, 0)
}

// UpdateDisplaced is like Update, extending the new fattened AABB along the
// displacement vector (dx, dy) scaled by Options.DisplacementMultiplier when
// the entry moves outside its current fattened AABB.
func (t *Tree[T]) UpdateDisplaced(h Handle, b Box, dx, dy float64) bool {
	slot, ok := t.resolve(h)
	if !ok {
		return false
	}
	tb := b.sanitize()
	oldTight := t.tight[slot]
	t.tight[slot] = tb
	leaf := t.slotNode[slot]
	fat := t.nodes[leaf].box

	// Fast O(1) path: if both old and new boxes are empty, or if the new box
	// fits inside the existing fattened box without becoming excessively loose,
	// keep the tree untouched.
	if tb.IsEmpty() && oldTight.IsEmpty() {
		return true
	}
	if !tb.IsEmpty() && fat.ContainsBox(tb) {
		if t.fatMargin == 0 && t.fatRatio == 0 && t.dispMult == 0 {
			if fat == tb {
				return true
			}
		} else {
			// Avoid letting a drastically shrunk object keep a huge stale fat box.
			huge := t.fattenBox(tb, dx, dy)
			huge = huge.Expand(2*(t.fatMargin+t.fatRatio*(tb.MaxX-tb.MinX+tb.MaxY-tb.MinY)) + 1e-9)
			if huge.ContainsBox(fat) {
				return true
			}
		}
	}

	fb := t.fattenBox(tb, dx, dy)
	if fb != tb {
		t.fattened = true
	}
	t.removeLeaf(leaf)
	t.nodes[leaf].box = fb
	t.nodes[leaf].parent = nullNode
	t.nodes[leaf].height = 0
	t.insertLeaf(leaf)
	return true
}

// --- Dynamic SAH insertion, removal, and tree rotations ---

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

func (t *Tree[T]) insertLeaf(leaf int32) {
	if t.rootPlus1 == 0 {
		t.setRoot(leaf)
		t.nodes[leaf].parent = nullNode
		return
	}

	leafBox := t.nodes[leaf].box
	sibling := t.findBestSibling(leafBox)

	oldParent := t.nodes[sibling].parent
	newParent := t.allocNode()
	t.nodes[newParent] = treeNode{
		box:    unionRaw(leafBox, t.nodes[sibling].box),
		parent: oldParent,
		child1: sibling,
		child2: leaf,
		height: t.nodes[sibling].height + 1,
	}
	t.nodes[sibling].parent = newParent
	t.nodes[leaf].parent = newParent

	if oldParent != nullNode {
		if t.nodes[oldParent].child1 == sibling {
			t.nodes[oldParent].child1 = newParent
		} else {
			t.nodes[oldParent].child2 = newParent
		}
	} else {
		t.setRoot(newParent)
	}

	t.refitAndRotate(t.nodes[leaf].parent)
}

func (t *Tree[T]) removeLeaf(leaf int32) {
	if leaf == t.root() {
		t.setRoot(nullNode)
		return
	}
	parent := t.nodes[leaf].parent
	grandParent := t.nodes[parent].parent
	sibling := t.nodes[parent].child1
	if sibling == leaf {
		sibling = t.nodes[parent].child2
	}
	if grandParent != nullNode {
		if t.nodes[grandParent].child1 == parent {
			t.nodes[grandParent].child1 = sibling
		} else {
			t.nodes[grandParent].child2 = sibling
		}
		t.nodes[sibling].parent = grandParent
		t.freeNode(parent)
		t.refitAndRotate(grandParent)
	} else {
		t.setRoot(sibling)
		t.nodes[sibling].parent = nullNode
		t.freeNode(parent)
	}
}

// refitAndRotate walks up to the root, applying height-balancing and
// surface-area-reducing rotations (Erin Catto / Box2D v3 style) while
// refreshing node heights and bounding boxes.
func (t *Tree[T]) refitAndRotate(index int32) {
	nodes := t.nodes
	for index != nullNode {
		index = t.balance(index)
		nodes = t.nodes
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

// --- Fast Top-Down Binned SAH Bulk Build & Rebuild ---

const sahBins = 12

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

// Height returns the height of the tree (0 for empty or single-leaf tree).
func (t *Tree[T]) Height() int {
	if t.rootPlus1 == 0 {
		return 0
	}
	return int(t.nodes[t.rootPlus1-1].height)
}

// Validate checks all structural and geometric invariants of the tree.
// It is intended for testing and debugging.
func (t *Tree[T]) Validate() error {
	if t.rootPlus1 == 0 {
		if t.count != 0 {
			return fmt.Errorf("bvh: null root with count=%d", t.count)
		}
		for s, node := range t.slotNode {
			if node != nullNode {
				return fmt.Errorf("bvh: live slot %d -> node %d with null root", s, node)
			}
		}
		return nil
	}
	root := t.rootPlus1 - 1
	if root < 0 || int(root) >= len(t.nodes) {
		return fmt.Errorf("bvh: root %d out of range [0, %d)", root, len(t.nodes))
	}
	if t.nodes[root].parent != nullNode {
		return fmt.Errorf("bvh: root %d has non-null parent %d", root, t.nodes[root].parent)
	}

	visited := make([]bool, len(t.nodes))
	liveLeaves := 0

	var check func(id, expectedParent int32) (int32, Box, error)
	check = func(id, expectedParent int32) (int32, Box, error) {
		if id < 0 || int(id) >= len(t.nodes) {
			return 0, emptySentinel, fmt.Errorf("bvh: node %d out of range", id)
		}
		if visited[id] {
			return 0, emptySentinel, fmt.Errorf("bvh: cycle detected at node %d", id)
		}
		visited[id] = true
		n := &t.nodes[id]
		if n.parent != expectedParent {
			return 0, emptySentinel, fmt.Errorf("bvh: node %d parent=%d, want %d", id, n.parent, expectedParent)
		}
		if n.isLeaf() {
			if n.height != 0 {
				return 0, emptySentinel, fmt.Errorf("bvh: leaf %d has height=%d", id, n.height)
			}
			slot := n.child1
			if slot < 0 || int(slot) >= len(t.slotNode) {
				return 0, emptySentinel, fmt.Errorf("bvh: leaf %d slot=%d out of range", id, slot)
			}
			if t.slotNode[slot] != id {
				return 0, emptySentinel, fmt.Errorf("bvh: slot %d points to %d, want leaf %d", slot, t.slotNode[slot], id)
			}
			tb := t.tight[slot]
			if !tb.IsEmpty() && !n.box.ContainsBox(tb) {
				return 0, emptySentinel, fmt.Errorf("bvh: leaf %d fat box %+v does not contain tight %+v", id, n.box, tb)
			}
			liveLeaves++
			return 0, n.box, nil
		}
		h1, b1, err := check(n.child1, id)
		if err != nil {
			return 0, emptySentinel, err
		}
		h2, b2, err := check(n.child2, id)
		if err != nil {
			return 0, emptySentinel, err
		}
		wantH := 1 + max(h1, h2)
		if n.height != wantH {
			return 0, emptySentinel, fmt.Errorf("bvh: node %d height=%d, want %d", id, n.height, wantH)
		}
		wantBox := unionRaw(b1, b2)
		if n.box != wantBox {
			return 0, emptySentinel, fmt.Errorf("bvh: node %d box=%+v, want %+v", id, n.box, wantBox)
		}
		return wantH, wantBox, nil
	}

	if _, _, err := check(root, nullNode); err != nil {
		return err
	}
	if liveLeaves != t.count {
		return fmt.Errorf("bvh: reachable leaves=%d, want count=%d", liveLeaves, t.count)
	}
	// Verify every unvisited node is on the free list.
	freeSeen := 0
	for cur := t.freeNodePlus1 - 1; cur != nullNode; cur = t.nodes[cur].parent {
		if cur < 0 || int(cur) >= len(t.nodes) {
			return fmt.Errorf("bvh: corrupt free node list index %d", cur)
		}
		if visited[cur] {
			return errors.New("bvh: free list overlaps live tree or contains cycle")
		}
		if t.nodes[cur].height != -1 {
			return fmt.Errorf("bvh: free node %d has height=%d, want -1", cur, t.nodes[cur].height)
		}
		visited[cur] = true
		freeSeen++
	}
	for id, seen := range visited {
		if !seen {
			return fmt.Errorf("bvh: leaked node %d not in tree or free list", id)
		}
	}
	_ = freeSeen
	return nil
}
