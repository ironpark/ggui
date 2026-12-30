package bvh

import "math"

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

// Height returns the height of the tree (0 for empty or single-leaf tree).
func (t *Tree[T]) Height() int {
	if t.rootPlus1 == 0 {
		return 0
	}
	return int(t.nodes[t.rootPlus1-1].height)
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
