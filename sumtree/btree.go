package sumtree

import "fmt"

const (
	btreeB        = 16
	btreeMinChild = 8
	btreeLeafCap  = 16
	btreeLeafMin  = 8
	btreeMaxDepth = 16
)

// btreeSummary defines domain-specific summary aggregation and comparison for a
// generic 16-way arena-backed [btree].
type btreeSummary[E, S any] interface {
	fromItems(items []E) S
	fromSummaries(summaries []S) S
	equal(other S) bool
}

// btreeLeaf is a pointer-free leaf storing up to 16 elements of type E.
// When on the free list (count == 0), nextFree stores the 1-based next index.
type btreeLeaf[E any] struct {
	items    [btreeLeafCap]E
	nextFree uint32
	count    uint8
}

// btreeInternal is a pointer-free 16-way internal B+Tree node storing child
// handles and their aggregated summaries. When on the free list (count == 0),
// children[0] stores the 1-based next index.
type btreeInternal[S any] struct {
	summaries [btreeB]S
	children  [btreeB]uint32
	count     uint8
}

type btreeSubtree[S any] struct {
	summary S
	handle  uint32
	height  uint8
	valid   bool
}

type btreePathStep struct {
	nodeIdx  uint32
	childIdx uint8
}

// btree implements the shared flat, pointer-free 16-way arena B+Tree mechanics
// (intrusive free lists, bulk balanced construction, split/join rebalancing,
// traversal, and structural validation) used by [LineTree] and [VisTree].
type btree[E any, S btreeSummary[E, S]] struct {
	nodes        []btreeInternal[S]
	leaves       []btreeLeaf[E]
	root         uint32
	rootSummary  S
	freeInternal uint32 // 1-based head of intrusive free list in nodes[idx].children[0]
	freeLeaf     uint32 // 1-based head of intrusive free list in leaves[idx].nextFree
	height       uint8
	hasRoot      bool
}

func (t *btree[E, S]) resetArena() {
	t.nodes = t.nodes[:0]
	t.leaves = t.leaves[:0]
	t.freeInternal = 0
	t.freeLeaf = 0
	t.setRoot(btreeSubtree[S]{})
}

func (t *btree[E, S]) allocInternal() uint32 {
	if t.freeInternal != 0 {
		idx := t.freeInternal - 1
		t.freeInternal = t.nodes[idx].children[0]
		t.nodes[idx] = btreeInternal[S]{}
		return idx
	}
	idx := uint32(len(t.nodes))
	t.nodes = append(t.nodes, btreeInternal[S]{})
	return idx
}

func (t *btree[E, S]) freeInternalNode(idx uint32) {
	t.nodes[idx].count = 0
	t.nodes[idx].children[0] = t.freeInternal
	t.freeInternal = idx + 1
}

func (t *btree[E, S]) allocLeaf() uint32 {
	if t.freeLeaf != 0 {
		idx := t.freeLeaf - 1
		t.freeLeaf = t.leaves[idx].nextFree
		t.leaves[idx] = btreeLeaf[E]{}
		return idx
	}
	idx := uint32(len(t.leaves))
	t.leaves = append(t.leaves, btreeLeaf[E]{})
	return idx
}

func (t *btree[E, S]) freeLeafNode(idx uint32) {
	t.leaves[idx].count = 0
	t.leaves[idx].nextFree = t.freeLeaf
	t.freeLeaf = idx + 1
}

func (t *btree[E, S]) leafSummary(idx uint32) S {
	var zero S
	l := &t.leaves[idx]
	return zero.fromItems(l.items[:l.count])
}

func (t *btree[E, S]) internalSummary(idx uint32) S {
	var zero S
	n := &t.nodes[idx]
	return zero.fromSummaries(n.summaries[:n.count])
}

func (t *btree[E, S]) setRoot(st btreeSubtree[S]) {
	if !st.valid {
		var zero S
		t.root = 0
		t.height = 0
		t.rootSummary = zero
		t.hasRoot = false
		return
	}
	t.root = st.handle
	t.height = st.height
	t.rootSummary = st.summary
	t.hasRoot = true
}

func (t *btree[E, S]) rootSubtree() btreeSubtree[S] {
	return btreeSubtree[S]{
		summary: t.rootSummary,
		handle:  t.root,
		height:  t.height,
		valid:   t.hasRoot,
	}
}

func childSubtree[S any](n *btreeInternal[S], idx int, childH uint8) btreeSubtree[S] {
	return btreeSubtree[S]{
		summary: n.summaries[idx],
		handle:  n.children[idx],
		height:  childH,
		valid:   true,
	}
}

func (t *btree[E, S]) makeSingleLeaf(item E) btreeSubtree[S] {
	lIdx := t.allocLeaf()
	l := &t.leaves[lIdx]
	l.count = 1
	l.items[0] = item
	return btreeSubtree[S]{
		summary: t.leafSummary(lIdx),
		handle:  lIdx,
		height:  0,
		valid:   true,
	}
}

func (t *btree[E, S]) firstItem(st btreeSubtree[S]) E {
	h := st.handle
	for lvl := st.height; lvl > 0; lvl-- {
		h = t.nodes[h].children[0]
	}
	return t.leaves[h].items[0]
}

func (t *btree[E, S]) lastItem(st btreeSubtree[S]) E {
	h := st.handle
	for lvl := st.height; lvl > 0; lvl-- {
		n := &t.nodes[h]
		h = n.children[n.count-1]
	}
	l := &t.leaves[h]
	return l.items[l.count-1]
}

func (t *btree[E, S]) forEachItem(fn func(E) bool) {
	if !t.hasRoot || fn == nil {
		return
	}
	t.forEachItemNode(t.root, t.height, fn)
}

func (t *btree[E, S]) forEachItemNode(h uint32, height uint8, fn func(E) bool) bool {
	if height == 0 {
		l := &t.leaves[h]
		for i := range int(l.count) {
			if !fn(l.items[i]) {
				return false
			}
		}
		return true
	}
	n := &t.nodes[h]
	for i := range int(n.count) {
		if !t.forEachItemNode(n.children[i], height-1, fn) {
			return false
		}
	}
	return true
}

func (t *btree[E, S]) collectAndFree(st btreeSubtree[S], dst *[]E) {
	if !st.valid {
		return
	}
	if st.height == 0 {
		l := &t.leaves[st.handle]
		*dst = append(*dst, l.items[:l.count]...)
		t.freeLeafNode(st.handle)
		return
	}
	n := t.nodes[st.handle]
	t.freeInternalNode(st.handle)
	for i := range int(n.count) {
		t.collectAndFree(childSubtree(&n, i, st.height-1), dst)
	}
}

func (t *btree[E, S]) freeSubtree(st btreeSubtree[S]) {
	if !st.valid {
		return
	}
	if st.height == 0 {
		t.freeLeafNode(st.handle)
		return
	}
	n := t.nodes[st.handle]
	t.freeInternalNode(st.handle)
	for i := range int(n.count) {
		t.freeSubtree(childSubtree(&n, i, st.height-1))
	}
}

// buildFromSlice constructs a balanced B+Tree subtree from items in O(len(items))
// with zero temporary heap allocations beyond arena growth.
func (t *btree[E, S]) buildFromSlice(items []E) btreeSubtree[S] {
	n := len(items)
	if n == 0 {
		return btreeSubtree[S]{}
	}
	if n <= btreeLeafCap {
		lIdx := t.allocLeaf()
		l := &t.leaves[lIdx]
		l.count = uint8(n)
		copy(l.items[:], items)
		return btreeSubtree[S]{summary: t.leafSummary(lIdx), handle: lIdx, height: 0, valid: true}
	}
	nLeaves := (n + btreeLeafCap - 1) / btreeLeafCap
	height := uint8(0)
	capAtHeight := 1
	for capAtHeight < nLeaves {
		height++
		capAtHeight *= btreeB
	}
	return t.buildLevel(items, nLeaves, height)
}

func (t *btree[E, S]) buildLevel(items []E, nLeaves int, height uint8) btreeSubtree[S] {
	if height == 0 {
		lIdx := t.allocLeaf()
		l := &t.leaves[lIdx]
		l.count = uint8(len(items))
		copy(l.items[:], items)
		return btreeSubtree[S]{summary: t.leafSummary(lIdx), handle: lIdx, height: 0, valid: true}
	}
	maxPerChild := 1
	for range int(height - 1) {
		maxPerChild *= btreeB
	}
	childCount := (nLeaves + maxPerChild - 1) / maxPerChild
	if childCount < 2 {
		childCount = 2
	}
	nIdx := t.allocInternal()
	pos := 0
	remLeaves := nLeaves
	for c := range childCount {
		remChildren := childCount - c
		takeLeaves := (remLeaves + remChildren - 1) / remChildren
		remItems := len(items) - pos
		takeItems := (remItems*takeLeaves + remLeaves - 1) / remLeaves
		maxForTake := takeLeaves * btreeLeafCap
		minForRest := (remLeaves - takeLeaves) * btreeLeafMin
		if takeItems > maxForTake {
			takeItems = maxForTake
		}
		if remItems-takeItems < minForRest {
			takeItems = remItems - minForRest
		}
		if takeItems < takeLeaves*btreeLeafMin && takeLeaves > 1 {
			takeItems = min(remItems, takeLeaves*btreeLeafMin)
		}
		child := t.buildLevel(items[pos:pos+takeItems], takeLeaves, height-1)
		// Re-fetch pointer after recursive allocations.
		nd := &t.nodes[nIdx]
		nd.children[c] = child.handle
		nd.summaries[c] = child.summary
		pos += takeItems
		remLeaves -= takeLeaves
	}
	t.nodes[nIdx].count = uint8(childCount)
	return btreeSubtree[S]{summary: t.internalSummary(nIdx), handle: nIdx, height: height, valid: true}
}

// sliceInternal materializes children [start, end) of a detached internal node
// copy as an empty subtree, a single child subtree, or a newly allocated internal node.
func (t *btree[E, S]) sliceInternal(node *btreeInternal[S], start, end int, height uint8) btreeSubtree[S] {
	cnt := end - start
	if cnt <= 0 {
		return btreeSubtree[S]{}
	}
	if cnt == 1 {
		return childSubtree(node, start, height-1)
	}
	idx := t.allocInternal()
	dst := &t.nodes[idx]
	dst.count = uint8(cnt)
	copy(dst.children[:cnt], node.children[start:end])
	copy(dst.summaries[:cnt], node.summaries[start:end])
	return btreeSubtree[S]{
		summary: t.internalSummary(idx),
		handle:  idx,
		height:  height,
		valid:   true,
	}
}

// splitLeafAt splits leaf lIdx at item boundary pos in (0, count).
func (t *btree[E, S]) splitLeafAt(lIdx uint32, pos int) (left, right btreeSubtree[S]) {
	orig := t.leaves[lIdx]
	cnt := int(orig.count)
	rc := cnt - pos

	ln := &t.leaves[lIdx]
	*ln = btreeLeaf[E]{count: uint8(pos)}
	copy(ln.items[:pos], orig.items[:pos])

	rIdx := t.allocLeaf()
	rn := &t.leaves[rIdx]
	rn.count = uint8(rc)
	copy(rn.items[:rc], orig.items[pos:cnt])
	return btreeSubtree[S]{summary: t.leafSummary(lIdx), handle: lIdx, height: 0, valid: true},
		btreeSubtree[S]{summary: t.leafSummary(rIdx), handle: rIdx, height: 0, valid: true}
}

func (t *btree[E, S]) joinRaw(left, right btreeSubtree[S]) btreeSubtree[S] {
	if !left.valid {
		return right
	}
	if !right.valid {
		return left
	}
	if left.height == right.height {
		a, b, two := t.joinSameHeight(left, right)
		if !two {
			return a
		}
		return t.newRootPair(a, b)
	}
	if left.height > right.height {
		a, b, two := t.joinRight(left, right)
		if !two {
			return a
		}
		return t.newRootPair(a, b)
	}
	a, b, two := t.joinLeft(left, right)
	if !two {
		return a
	}
	return t.newRootPair(a, b)
}

func (t *btree[E, S]) newRootPair(a, b btreeSubtree[S]) btreeSubtree[S] {
	rIdx := t.allocInternal()
	rn := &t.nodes[rIdx]
	rn.count = 2
	rn.children[0], rn.summaries[0] = a.handle, a.summary
	rn.children[1], rn.summaries[1] = b.handle, b.summary
	return btreeSubtree[S]{summary: t.internalSummary(rIdx), handle: rIdx, height: a.height + 1, valid: true}
}

func (t *btree[E, S]) joinSameHeight(left, right btreeSubtree[S]) (a, b btreeSubtree[S], two bool) {
	if left.height == 0 {
		la, rb := &t.leaves[left.handle], &t.leaves[right.handle]
		lc, rc := int(la.count), int(rb.count)
		total := lc + rc
		if total <= btreeLeafCap {
			copy(la.items[lc:total], rb.items[:rc])
			la.count = uint8(total)
			t.freeLeafNode(right.handle)
			return btreeSubtree[S]{summary: t.leafSummary(left.handle), handle: left.handle, height: 0, valid: true},
				btreeSubtree[S]{}, false
		}
		var buf [btreeLeafCap * 2]E
		copy(buf[:lc], la.items[:lc])
		copy(buf[lc:total], rb.items[:rc])
		newL := total / 2
		newR := total - newL
		*la = btreeLeaf[E]{count: uint8(newL)}
		copy(la.items[:newL], buf[:newL])
		*rb = btreeLeaf[E]{count: uint8(newR)}
		copy(rb.items[:newR], buf[newL:total])
		return btreeSubtree[S]{summary: t.leafSummary(left.handle), handle: left.handle, height: 0, valid: true},
			btreeSubtree[S]{summary: t.leafSummary(right.handle), handle: right.handle, height: 0, valid: true}, true
	}

	ln, rn := &t.nodes[left.handle], &t.nodes[right.handle]
	lc, rc := int(ln.count), int(rn.count)
	total := lc + rc
	if total <= btreeB {
		copy(ln.children[lc:total], rn.children[:rc])
		copy(ln.summaries[lc:total], rn.summaries[:rc])
		ln.count = uint8(total)
		t.freeInternalNode(right.handle)
		return btreeSubtree[S]{summary: t.internalSummary(left.handle), handle: left.handle, height: left.height, valid: true},
			btreeSubtree[S]{}, false
	}

	var ch [btreeB * 2]uint32
	var sm [btreeB * 2]S
	copy(ch[:lc], ln.children[:lc])
	copy(ch[lc:total], rn.children[:rc])
	copy(sm[:lc], ln.summaries[:lc])
	copy(sm[lc:total], rn.summaries[:rc])
	newL := total / 2
	newR := total - newL
	*ln = btreeInternal[S]{count: uint8(newL)}
	copy(ln.children[:newL], ch[:newL])
	copy(ln.summaries[:newL], sm[:newL])
	*rn = btreeInternal[S]{count: uint8(newR)}
	copy(rn.children[:newR], ch[newL:total])
	copy(rn.summaries[:newR], sm[newL:total])
	return btreeSubtree[S]{summary: t.internalSummary(left.handle), handle: left.handle, height: left.height, valid: true},
		btreeSubtree[S]{summary: t.internalSummary(right.handle), handle: right.handle, height: right.height, valid: true}, true
}

func (t *btree[E, S]) joinRight(left, right btreeSubtree[S]) (a, b btreeSubtree[S], two bool) {
	ln := &t.nodes[left.handle]
	last := int(ln.count) - 1
	lastChild := childSubtree(ln, last, left.height-1)

	var c1, c2 btreeSubtree[S]
	var split bool
	if lastChild.height == right.height {
		c1, c2, split = t.joinSameHeight(lastChild, right)
	} else {
		c1, c2, split = t.joinRight(lastChild, right)
	}

	ln = &t.nodes[left.handle]
	ln.children[last], ln.summaries[last] = c1.handle, c1.summary
	if !split {
		return btreeSubtree[S]{summary: t.internalSummary(left.handle), handle: left.handle, height: left.height, valid: true},
			btreeSubtree[S]{}, false
	}
	if ln.count < btreeB {
		k := int(ln.count)
		ln.children[k], ln.summaries[k] = c2.handle, c2.summary
		ln.count++
		return btreeSubtree[S]{summary: t.internalSummary(left.handle), handle: left.handle, height: left.height, valid: true},
			btreeSubtree[S]{}, false
	}

	rIdx := t.allocInternal()
	ln = &t.nodes[left.handle]
	rn := &t.nodes[rIdx]
	const leftCnt = btreeB / 2
	const rightCnt = btreeB - leftCnt + 1
	rn.count = rightCnt
	copy(rn.children[:btreeB-leftCnt], ln.children[leftCnt:btreeB])
	copy(rn.summaries[:btreeB-leftCnt], ln.summaries[leftCnt:btreeB])
	clear(ln.children[leftCnt:btreeB])
	clear(ln.summaries[leftCnt:btreeB])
	rn.children[rightCnt-1], rn.summaries[rightCnt-1] = c2.handle, c2.summary
	ln.count = leftCnt
	return btreeSubtree[S]{summary: t.internalSummary(left.handle), handle: left.handle, height: left.height, valid: true},
		btreeSubtree[S]{summary: t.internalSummary(rIdx), handle: rIdx, height: left.height, valid: true}, true
}

func (t *btree[E, S]) joinLeft(left, right btreeSubtree[S]) (a, b btreeSubtree[S], two bool) {
	rn := &t.nodes[right.handle]
	firstChild := childSubtree(rn, 0, right.height-1)

	var c1, c2 btreeSubtree[S]
	var split bool
	if firstChild.height == left.height {
		c1, c2, split = t.joinSameHeight(left, firstChild)
	} else {
		c1, c2, split = t.joinLeft(left, firstChild)
	}

	rn = &t.nodes[right.handle]
	if !split {
		rn.children[0], rn.summaries[0] = c1.handle, c1.summary
		return btreeSubtree[S]{summary: t.internalSummary(right.handle), handle: right.handle, height: right.height, valid: true},
			btreeSubtree[S]{}, false
	}
	if rn.count < btreeB {
		copy(rn.children[2:rn.count+1], rn.children[1:rn.count])
		copy(rn.summaries[2:rn.count+1], rn.summaries[1:rn.count])
		rn.children[0], rn.summaries[0] = c1.handle, c1.summary
		rn.children[1], rn.summaries[1] = c2.handle, c2.summary
		rn.count++
		return btreeSubtree[S]{summary: t.internalSummary(right.handle), handle: right.handle, height: right.height, valid: true},
			btreeSubtree[S]{}, false
	}

	lIdx := t.allocInternal()
	rn = &t.nodes[right.handle]
	ln := &t.nodes[lIdx]
	const leftCnt = btreeB / 2
	const rightCnt = btreeB - leftCnt + 1
	ln.count = leftCnt
	ln.children[0], ln.summaries[0] = c1.handle, c1.summary
	ln.children[1], ln.summaries[1] = c2.handle, c2.summary
	copy(ln.children[2:leftCnt], rn.children[1:leftCnt-1])
	copy(ln.summaries[2:leftCnt], rn.summaries[1:leftCnt-1])
	copy(rn.children[:rightCnt], rn.children[leftCnt-1:btreeB])
	copy(rn.summaries[:rightCnt], rn.summaries[leftCnt-1:btreeB])
	clear(rn.children[rightCnt:btreeB])
	clear(rn.summaries[rightCnt:btreeB])
	rn.count = rightCnt
	return btreeSubtree[S]{summary: t.internalSummary(lIdx), handle: lIdx, height: right.height, valid: true},
		btreeSubtree[S]{summary: t.internalSummary(right.handle), handle: right.handle, height: right.height, valid: true}, true
}

func (t *btree[E, S]) validate(name string, checkLeaf func([]E) error) error {
	var zero S
	if !t.hasRoot {
		if t.height != 0 || t.root != 0 || !t.rootSummary.equal(zero) {
			return fmt.Errorf("sumtree.%s: non-zero fields on empty tree", name)
		}
		return nil
	}
	got, err := t.validateNode(name, t.root, t.height, true, checkLeaf)
	if err != nil {
		return err
	}
	if !got.equal(t.rootSummary) {
		return fmt.Errorf("sumtree.%s: root summary mismatch: got %+v, root=%+v", name, got, t.rootSummary)
	}
	return nil
}

func (t *btree[E, S]) validateNode(name string, h uint32, height uint8, isRoot bool, checkLeaf func([]E) error) (S, error) {
	var zero S
	if height == 0 {
		if int(h) >= len(t.leaves) {
			return zero, fmt.Errorf("sumtree.%s: leaf %d out of range", name, h)
		}
		l := &t.leaves[h]
		minC := btreeLeafMin
		if isRoot {
			minC = 1
		}
		if int(l.count) < minC || int(l.count) > btreeLeafCap {
			return zero, fmt.Errorf("sumtree.%s: leaf %d count %d outside [%d,%d]", name, h, l.count, minC, btreeLeafCap)
		}
		if checkLeaf != nil {
			if err := checkLeaf(l.items[:l.count]); err != nil {
				return zero, err
			}
		}
		return zero.fromItems(l.items[:l.count]), nil
	}
	if int(h) >= len(t.nodes) {
		return zero, fmt.Errorf("sumtree.%s: internal node %d out of range", name, h)
	}
	n := &t.nodes[h]
	minC := btreeMinChild
	if isRoot {
		minC = 2
	}
	if int(n.count) < minC || int(n.count) > btreeB {
		return zero, fmt.Errorf("sumtree.%s: internal %d count %d outside [%d,%d]", name, h, n.count, minC, btreeB)
	}
	for i := range int(n.count) {
		cs, err := t.validateNode(name, n.children[i], height-1, false, checkLeaf)
		if err != nil {
			return zero, err
		}
		if !cs.equal(n.summaries[i]) {
			return zero, fmt.Errorf("sumtree.%s: internal %d child %d summary mismatch: got %+v", name, h, i, cs)
		}
	}
	return zero.fromSummaries(n.summaries[:n.count]), nil
}
