package sumtree

import (
	"fmt"
	"slices"
)

const (
	visB        = 16
	visMinChild = 8
	visLeafCap  = 16
	visLeafMin  = 8
)

// Span is a half-open pre-order node range [Lo, Hi) with Lo < Hi.
type Span struct {
	Lo, Hi int32
}

// Len returns the number of nodes in s (0 if Lo >= Hi).
func (s Span) Len() int {
	if s.Hi <= s.Lo {
		return 0
	}
	return int(s.Hi - s.Lo)
}

type visSummary struct {
	visCount uint32
	minLo    int32
	maxHi    int32
}

// visLeaf is a pointer-free leaf storing up to 16 strictly sorted, non-adjacent
// half-open visible spans (spans[i].Hi < spans[i+1].Lo).
type visLeaf struct {
	spans [visLeafCap]Span
	count uint8
	_     [3]byte
}

// visInternal is a pointer-free 16-way internal B+Tree node storing subtree
// visible node counts and [minLo, maxHi) key bounds for O(log V) select and rank.
type visInternal struct {
	visCount [visB]uint32
	minLo    [visB]int32
	maxHi    [visB]int32
	children [visB]uint32
	count    uint8
	_        [3]byte
}

type visSubtree struct {
	handle  uint32
	height  uint8
	summary visSummary
}

// VisTree is a flat, pointer-free order-statistic B+Tree over sorted, disjoint,
// coalesced visible pre-order node spans [Lo, Hi).
//
// It accelerates hierarchical tree views where a static pre-order arena maps
// every subtree of node u to a contiguous range [u+1, subEnd(u)):
//   - [VisTree.At] maps a visible row index to its pre-order node ID in O(log V).
//   - [VisTree.RankOf] maps a pre-order node ID to its visible row index in O(log V).
//   - [VisTree.RemoveRange] detaches the visible spans intersecting [lo, hi) in
//     O(log V + detached) and returns them as a reusable fragment preserving all
//     nested collapsed/expanded state.
//   - [VisTree.InsertSpans] re-inserts sorted disjoint spans in O(log V + len(spans))
//     and automatically coalesces touching boundaries.
//
// The zero VisTree is an empty tree ready for use.
type VisTree struct {
	nodes        []visInternal
	leaves       []visLeaf
	root         uint32
	rootSummary  visSummary
	freeInternal uint32 // 1-based head of intrusive free list in nodes[idx].visCount[0]
	freeLeaf     uint32 // 1-based head of intrusive free list in leaves[idx].spans[0].Lo
	height       uint8
}

func (t *VisTree) allocInternal() uint32 {
	if t.freeInternal != 0 {
		idx := t.freeInternal - 1
		t.freeInternal = t.nodes[idx].visCount[0]
		t.nodes[idx] = visInternal{}
		return idx
	}
	idx := uint32(len(t.nodes))
	t.nodes = append(t.nodes, visInternal{})
	return idx
}

func (t *VisTree) freeInternalNode(idx uint32) {
	t.nodes[idx].count = 0
	t.nodes[idx].visCount[0] = t.freeInternal
	t.freeInternal = idx + 1
}

func (t *VisTree) allocLeaf() uint32 {
	if t.freeLeaf != 0 {
		idx := t.freeLeaf - 1
		t.freeLeaf = uint32(t.leaves[idx].spans[0].Lo)
		t.leaves[idx] = visLeaf{}
		return idx
	}
	idx := uint32(len(t.leaves))
	t.leaves = append(t.leaves, visLeaf{})
	return idx
}

func (t *VisTree) freeLeafNode(idx uint32) {
	t.leaves[idx].count = 0
	t.leaves[idx].spans[0].Lo = int32(t.freeLeaf)
	t.freeLeaf = idx + 1
}

func (t *VisTree) leafSummary(idx uint32) visSummary {
	l := &t.leaves[idx]
	cnt := int(l.count)
	if cnt == 0 {
		return visSummary{}
	}
	var vis uint32
	for i := range cnt {
		vis += uint32(l.spans[i].Hi - l.spans[i].Lo)
	}
	return visSummary{
		visCount: vis,
		minLo:    l.spans[0].Lo,
		maxHi:    l.spans[cnt-1].Hi,
	}
}

func (t *VisTree) internalSummary(idx uint32) visSummary {
	n := &t.nodes[idx]
	cnt := int(n.count)
	if cnt == 0 {
		return visSummary{}
	}
	var vis uint32
	for i := range cnt {
		vis += n.visCount[i]
	}
	return visSummary{
		visCount: vis,
		minLo:    n.minLo[0],
		maxHi:    n.maxHi[cnt-1],
	}
}

func (t *VisTree) setRoot(st visSubtree) {
	if st.summary.visCount == 0 {
		t.root = 0
		t.height = 0
		t.rootSummary = visSummary{}
		return
	}
	t.root = st.handle
	t.height = st.height
	t.rootSummary = st.summary
}

func (t *VisTree) rootSubtree() visSubtree {
	return visSubtree{handle: t.root, height: t.height, summary: t.rootSummary}
}

// Reset initializes the tree to a single visible span [0, totalNodes) in O(1),
// reusing arena capacity. If totalNodes <= 0, the tree becomes empty.
func (t *VisTree) Reset(totalNodes int) {
	t.nodes = t.nodes[:0]
	t.leaves = t.leaves[:0]
	t.freeInternal = 0
	t.freeLeaf = 0
	if totalNodes <= 0 {
		t.setRoot(visSubtree{})
		return
	}
	lIdx := t.allocLeaf()
	l := &t.leaves[lIdx]
	l.count = 1
	l.spans[0] = Span{Lo: 0, Hi: int32(totalNodes)}
	t.setRoot(visSubtree{
		handle:  lIdx,
		height:  0,
		summary: visSummary{visCount: uint32(totalNodes), minLo: 0, maxHi: int32(totalNodes)},
	})
}

// ResetSpans replaces the tree's contents with spans in O(len(spans)) (or
// O(N log N) if spans are unsorted), filtering empty spans and coalescing
// touching or overlapping spans.
func (t *VisTree) ResetSpans(spans []Span) {
	t.nodes = t.nodes[:0]
	t.leaves = t.leaves[:0]
	t.freeInternal = 0
	t.freeLeaf = 0
	norm := normalizeSpans(spans)
	if len(norm) == 0 {
		t.setRoot(visSubtree{})
		return
	}
	t.setRoot(t.buildFromSpans(norm))
}

// VisibleCount returns the total number of visible nodes across all spans.
func (t *VisTree) VisibleCount() int { return int(t.rootSummary.visCount) }

// At returns the pre-order node ID at 0-based visible index visIdx in O(log V)
// with zero allocations. Returns (0, false) if visIdx is out of range.
func (t *VisTree) At(visIdx int) (nodeID int32, ok bool) {
	if visIdx < 0 || visIdx >= int(t.rootSummary.visCount) {
		return 0, false
	}
	rem := uint32(visIdx)
	h := t.root
	for lvl := t.height; lvl > 0; lvl-- {
		n := &t.nodes[h]
		cnt := int(n.count)
		j := 0
		for j < cnt-1 && rem >= n.visCount[j] {
			rem -= n.visCount[j]
			j++
		}
		h = n.children[j]
	}
	l := &t.leaves[h]
	for i := range int(l.count) {
		sp := l.spans[i]
		spanLen := uint32(sp.Hi - sp.Lo)
		if rem < spanLen {
			return sp.Lo + int32(rem), true
		}
		rem -= spanLen
	}
	return 0, false
}

// RankOf returns the 0-based visible row index of nodeID in O(log V) with zero
// allocations. Returns (0, false) if nodeID is not currently visible.
func (t *VisTree) RankOf(nodeID int32) (visIdx int, visible bool) {
	if t.rootSummary.visCount == 0 || nodeID < t.rootSummary.minLo || nodeID >= t.rootSummary.maxHi {
		return 0, false
	}
	var acc uint32
	h := t.root
	for lvl := t.height; lvl > 0; lvl-- {
		n := &t.nodes[h]
		cnt := int(n.count)
		j := 0
		for j < cnt && n.maxHi[j] <= nodeID {
			acc += n.visCount[j]
			j++
		}
		if j == cnt || nodeID < n.minLo[j] {
			return 0, false
		}
		h = n.children[j]
	}
	l := &t.leaves[h]
	for i := range int(l.count) {
		sp := l.spans[i]
		if nodeID < sp.Lo {
			return 0, false
		}
		if nodeID < sp.Hi {
			return int(acc) + int(nodeID-sp.Lo), true
		}
		acc += uint32(sp.Hi - sp.Lo)
	}
	return 0, false
}

// ForEachSpan visits every stored coalesced visible span in ascending order,
// stopping early if fn returns false. Zero allocations.
func (t *VisTree) ForEachSpan(fn func(Span) bool) {
	if t.rootSummary.visCount == 0 || fn == nil {
		return
	}
	t.forEachSpanNode(t.root, t.height, fn)
}

func (t *VisTree) forEachSpanNode(h uint32, height uint8, fn func(Span) bool) bool {
	if height == 0 {
		l := &t.leaves[h]
		for i := range int(l.count) {
			if !fn(l.spans[i]) {
				return false
			}
		}
		return true
	}
	n := &t.nodes[h]
	for i := range int(n.count) {
		if !t.forEachSpanNode(n.children[i], height-1, fn) {
			return false
		}
	}
	return true
}

// RemoveRange detaches all visible nodes in [lo, hi) in O(log V + detached) and
// returns the detached spans in ascending order (nil if nothing intersected).
func (t *VisTree) RemoveRange(lo, hi int32) []Span {
	if lo >= hi || t.rootSummary.visCount == 0 {
		return nil
	}
	if hi <= t.rootSummary.minLo || lo >= t.rootSummary.maxHi {
		return nil
	}

	root := t.rootSubtree()
	left, rest := t.splitByKey(root, lo)
	mid, right := t.splitByKey(rest, hi)
	if mid.summary.visCount == 0 {
		t.setRoot(t.joinSubtrees(left, right))
		return nil
	}
	var detached []Span
	t.collectAndFree(mid, &detached)
	t.setRoot(t.joinSubtrees(left, right))
	return detached
}

// InsertSpans inserts spans into the tree in pre-order position, coalescing
// touching boundaries. When spans are sorted, disjoint, and lie inside a single
// unoccupied gap (the standard tree-expand case), insertion runs in
// O(log V + len(spans)). Arbitrary unsorted or overlapping spans are also
// supported safely with set-union semantics.
func (t *VisTree) InsertSpans(spans []Span) {
	if len(spans) == 0 {
		return
	}
	norm := normalizeSpans(spans)
	if len(norm) == 0 {
		return
	}
	if t.rootSummary.visCount == 0 {
		t.setRoot(t.buildFromSpans(norm))
		return
	}

	firstLo := norm[0].Lo
	lastHi := norm[len(norm)-1].Hi
	// Fast path: entire norm lies outside existing range or inside one clean gap.
	if lastHi <= t.rootSummary.minLo {
		mid := t.buildFromSpans(norm)
		t.setRoot(t.joinSubtrees(mid, t.rootSubtree()))
		return
	}
	if firstLo >= t.rootSummary.maxHi {
		mid := t.buildFromSpans(norm)
		t.setRoot(t.joinSubtrees(t.rootSubtree(), mid))
		return
	}

	left, right := t.splitByKey(t.rootSubtree(), firstLo)
	if right.summary.visCount == 0 || right.summary.minLo >= lastHi {
		mid := t.buildFromSpans(norm)
		t.setRoot(t.joinSubtrees(t.joinSubtrees(left, mid), right))
		return
	}

	// General fallback: spans interleave with or overlap existing visible spans.
	t.setRoot(t.joinSubtrees(left, right))
	for _, sp := range norm {
		l, rest := t.splitByKey(t.rootSubtree(), sp.Lo)
		ov, r := t.splitByKey(rest, sp.Hi)
		t.freeSubtree(ov)
		lIdx := t.allocLeaf()
		lf := &t.leaves[lIdx]
		lf.count = 1
		lf.spans[0] = sp
		one := visSubtree{
			handle:  lIdx,
			height:  0,
			summary: visSummary{visCount: uint32(sp.Hi - sp.Lo), minLo: sp.Lo, maxHi: sp.Hi},
		}
		t.setRoot(t.joinSubtrees(t.joinSubtrees(l, one), r))
	}
}

// normalizeSpans checks whether spans are already strictly sorted, non-empty,
// and non-adjacent (returning spans with zero allocation in that fast path);
// otherwise it returns a freshly normalized, sorted, coalesced slice.
func normalizeSpans(spans []Span) []Span {
	if len(spans) == 0 {
		return nil
	}
	clean := true
	for i, sp := range spans {
		if sp.Lo >= sp.Hi {
			clean = false
			break
		}
		if i > 0 && spans[i-1].Hi >= sp.Lo {
			clean = false
			break
		}
	}
	if clean {
		return spans
	}
	tmp := make([]Span, 0, len(spans))
	for _, sp := range spans {
		if sp.Lo < sp.Hi {
			tmp = append(tmp, sp)
		}
	}
	if len(tmp) == 0 {
		return nil
	}
	slices.SortFunc(tmp, func(a, b Span) int {
		if a.Lo != b.Lo {
			if a.Lo < b.Lo {
				return -1
			}
			return 1
		}
		if a.Hi < b.Hi {
			return -1
		}
		if a.Hi > b.Hi {
			return 1
		}
		return 0
	})
	out := tmp[:1]
	for _, sp := range tmp[1:] {
		last := &out[len(out)-1]
		if sp.Lo <= last.Hi {
			if sp.Hi > last.Hi {
				last.Hi = sp.Hi
			}
		} else {
			out = append(out, sp)
		}
	}
	return out
}

func (t *VisTree) collectAndFree(st visSubtree, dst *[]Span) {
	if st.summary.visCount == 0 {
		return
	}
	if st.height == 0 {
		l := &t.leaves[st.handle]
		*dst = append(*dst, l.spans[:l.count]...)
		t.freeLeafNode(st.handle)
		return
	}
	n := t.nodes[st.handle]
	t.freeInternalNode(st.handle)
	for i := range int(n.count) {
		t.collectAndFree(visSubtree{
			handle:  n.children[i],
			height:  st.height - 1,
			summary: visSummary{visCount: n.visCount[i], minLo: n.minLo[i], maxHi: n.maxHi[i]},
		}, dst)
	}
}

func (t *VisTree) freeSubtree(st visSubtree) {
	if st.summary.visCount == 0 {
		return
	}
	if st.height == 0 {
		t.freeLeafNode(st.handle)
		return
	}
	n := t.nodes[st.handle]
	t.freeInternalNode(st.handle)
	for i := range int(n.count) {
		t.freeSubtree(visSubtree{
			handle:  n.children[i],
			height:  st.height - 1,
			summary: visSummary{visCount: n.visCount[i]},
		})
	}
}

func (t *VisTree) buildFromSpans(spans []Span) visSubtree {
	n := len(spans)
	if n == 0 {
		return visSubtree{}
	}
	if n <= visLeafCap {
		lIdx := t.allocLeaf()
		l := &t.leaves[lIdx]
		l.count = uint8(n)
		copy(l.spans[:], spans)
		return visSubtree{handle: lIdx, height: 0, summary: t.leafSummary(lIdx)}
	}
	nLeaves := (n + visLeafCap - 1) / visLeafCap
	height := uint8(0)
	capAtHeight := 1
	for capAtHeight < nLeaves {
		height++
		capAtHeight *= visB
	}
	return t.buildLevel(spans, nLeaves, height)
}

func (t *VisTree) buildLevel(spans []Span, nLeaves int, height uint8) visSubtree {
	if height == 0 {
		lIdx := t.allocLeaf()
		l := &t.leaves[lIdx]
		l.count = uint8(len(spans))
		copy(l.spans[:], spans)
		return visSubtree{handle: lIdx, height: 0, summary: t.leafSummary(lIdx)}
	}
	maxPerChild := 1
	for range int(height - 1) {
		maxPerChild *= visB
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
		remSpans := len(spans) - pos
		takeSpans := (remSpans*takeLeaves + remLeaves - 1) / remLeaves
		maxForTake := takeLeaves * visLeafCap
		minForRest := (remLeaves - takeLeaves) * visLeafMin
		if takeSpans > maxForTake {
			takeSpans = maxForTake
		}
		if remSpans-takeSpans < minForRest {
			takeSpans = remSpans - minForRest
		}
		if takeSpans < takeLeaves*visLeafMin && takeLeaves > 1 {
			takeSpans = min(remSpans, takeLeaves*visLeafMin)
		}
		child := t.buildLevel(spans[pos:pos+takeSpans], takeLeaves, height-1)
		nd := &t.nodes[nIdx]
		nd.children[c] = child.handle
		nd.visCount[c] = child.summary.visCount
		nd.minLo[c] = child.summary.minLo
		nd.maxHi[c] = child.summary.maxHi
		pos += takeSpans
		remLeaves -= takeLeaves
	}
	t.nodes[nIdx].count = uint8(childCount)
	return visSubtree{handle: nIdx, height: height, summary: t.internalSummary(nIdx)}
}

// splitByKey splits st into left (all nodes < key) and right (all nodes >= key).
// A span [a, b) straddling key (a < key < b) is split into [a, key) and [key, b).
func (t *VisTree) splitByKey(st visSubtree, key int32) (left, right visSubtree) {
	if st.summary.visCount == 0 || key <= st.summary.minLo {
		return visSubtree{}, st
	}
	if key >= st.summary.maxHi {
		return st, visSubtree{}
	}
	if st.height == 0 {
		return t.splitLeafByKey(st.handle, key)
	}

	node := t.nodes[st.handle]
	t.freeInternalNode(st.handle)
	childH := st.height - 1

	// Find first child with maxHi > key.
	j := 0
	for j < int(node.count) && node.maxHi[j] <= key {
		j++
	}
	// If key <= node.minLo[j], the split falls cleanly between child j-1 and child j.
	var midL, midR visSubtree
	var rightStart int
	if j < int(node.count) && key > node.minLo[j] {
		childST := visSubtree{
			handle: node.children[j],
			height: childH,
			summary: visSummary{
				visCount: node.visCount[j],
				minLo:    node.minLo[j],
				maxHi:    node.maxHi[j],
			},
		}
		midL, midR = t.splitByKey(childST, key)
		rightStart = j + 1
	} else {
		rightStart = j
	}

	var leftPart visSubtree
	if j == 1 {
		leftPart = visSubtree{
			handle:  node.children[0],
			height:  childH,
			summary: visSummary{visCount: node.visCount[0], minLo: node.minLo[0], maxHi: node.maxHi[0]},
		}
	} else if j >= 2 {
		lIdx := t.allocInternal()
		ln := &t.nodes[lIdx]
		ln.count = uint8(j)
		for k := range j {
			ln.children[k] = node.children[k]
			ln.visCount[k] = node.visCount[k]
			ln.minLo[k] = node.minLo[k]
			ln.maxHi[k] = node.maxHi[k]
		}
		leftPart = visSubtree{handle: lIdx, height: st.height, summary: t.internalSummary(lIdx)}
	}

	var rightPart visSubtree
	rc := int(node.count) - rightStart
	if rc == 1 {
		k := rightStart
		rightPart = visSubtree{
			handle:  node.children[k],
			height:  childH,
			summary: visSummary{visCount: node.visCount[k], minLo: node.minLo[k], maxHi: node.maxHi[k]},
		}
	} else if rc >= 2 {
		rIdx := t.allocInternal()
		rn := &t.nodes[rIdx]
		rn.count = uint8(rc)
		for k := range rc {
			src := rightStart + k
			rn.children[k] = node.children[src]
			rn.visCount[k] = node.visCount[src]
			rn.minLo[k] = node.minLo[src]
			rn.maxHi[k] = node.maxHi[src]
		}
		rightPart = visSubtree{handle: rIdx, height: st.height, summary: t.internalSummary(rIdx)}
	}

	return t.joinSubtreesRaw(leftPart, midL), t.joinSubtreesRaw(midR, rightPart)
}

func (t *VisTree) splitLeafByKey(lIdx uint32, key int32) (left, right visSubtree) {
	orig := t.leaves[lIdx]
	cnt := int(orig.count)
	j := 0
	for j < cnt && orig.spans[j].Hi <= key {
		j++
	}

	if j < cnt && key > orig.spans[j].Lo {
		// Split straddling span j into [Lo, key) and [key, Hi).
		ln := &t.leaves[lIdx]
		*ln = visLeaf{count: uint8(j + 1)}
		copy(ln.spans[:j], orig.spans[:j])
		ln.spans[j] = Span{Lo: orig.spans[j].Lo, Hi: key}

		rIdx := t.allocLeaf()
		rn := &t.leaves[rIdx]
		rc := cnt - j
		rn.count = uint8(rc)
		rn.spans[0] = Span{Lo: key, Hi: orig.spans[j].Hi}
		copy(rn.spans[1:rc], orig.spans[j+1:cnt])
		return visSubtree{handle: lIdx, height: 0, summary: t.leafSummary(lIdx)},
			visSubtree{handle: rIdx, height: 0, summary: t.leafSummary(rIdx)}
	}

	// Clean boundary between spans[j-1] and spans[j].
	ln := &t.leaves[lIdx]
	*ln = visLeaf{count: uint8(j)}
	copy(ln.spans[:j], orig.spans[:j])

	rIdx := t.allocLeaf()
	rn := &t.leaves[rIdx]
	rc := cnt - j
	rn.count = uint8(rc)
	copy(rn.spans[:rc], orig.spans[j:cnt])
	return visSubtree{handle: lIdx, height: 0, summary: t.leafSummary(lIdx)},
		visSubtree{handle: rIdx, height: 0, summary: t.leafSummary(rIdx)}
}

// joinSubtrees joins left and right (requiring left.maxHi <= right.minLo),
// automatically coalescing touching boundary spans (left.maxHi == right.minLo).
func (t *VisTree) joinSubtrees(left, right visSubtree) visSubtree {
	if left.summary.visCount == 0 {
		return right
	}
	if right.summary.visCount == 0 {
		return left
	}
	if left.summary.maxHi == right.summary.minLo {
		// Coalesce the touching seam span by popping rightmost span of left and
		// extending leftmost span of right (which guarantees strictly separated spans).
		left, right = t.coalesceSeam(left, right)
		if left.summary.visCount == 0 {
			return right
		}
		if right.summary.visCount == 0 {
			return left
		}
	}
	return t.joinSubtreesRaw(left, right)
}

func (t *VisTree) coalesceSeam(left, right visSubtree) (visSubtree, visSubtree) {
	// Pop rightmost span from left and leftmost span from right, merge them, and rejoin.
	lastSpan := t.rightmostSpan(left)
	firstSpan := t.leftmostSpan(right)
	leftTrim, poppedL := t.splitByKey(left, lastSpan.Lo)
	poppedR, rightTrim := t.splitByKey(right, firstSpan.Hi)
	t.freeSubtree(poppedL)
	t.freeSubtree(poppedR)

	lIdx := t.allocLeaf()
	lf := &t.leaves[lIdx]
	lf.count = 1
	lf.spans[0] = Span{Lo: lastSpan.Lo, Hi: firstSpan.Hi}
	merged := visSubtree{
		handle: lIdx,
		height: 0,
		summary: visSummary{
			visCount: uint32(firstSpan.Hi - lastSpan.Lo),
			minLo:    lastSpan.Lo,
			maxHi:    firstSpan.Hi,
		},
	}
	return t.joinSubtreesRaw(leftTrim, merged), rightTrim
}

func (t *VisTree) leftmostSpan(st visSubtree) Span {
	h := st.handle
	for lvl := st.height; lvl > 0; lvl-- {
		h = t.nodes[h].children[0]
	}
	return t.leaves[h].spans[0]
}

func (t *VisTree) rightmostSpan(st visSubtree) Span {
	h := st.handle
	for lvl := st.height; lvl > 0; lvl-- {
		n := &t.nodes[h]
		h = n.children[n.count-1]
	}
	l := &t.leaves[h]
	return l.spans[l.count-1]
}

func (t *VisTree) joinSubtreesRaw(left, right visSubtree) visSubtree {
	if left.summary.visCount == 0 {
		return right
	}
	if right.summary.visCount == 0 {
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

func (t *VisTree) newRootPair(a, b visSubtree) visSubtree {
	rIdx := t.allocInternal()
	rn := &t.nodes[rIdx]
	rn.count = 2
	rn.children[0], rn.visCount[0], rn.minLo[0], rn.maxHi[0] = a.handle, a.summary.visCount, a.summary.minLo, a.summary.maxHi
	rn.children[1], rn.visCount[1], rn.minLo[1], rn.maxHi[1] = b.handle, b.summary.visCount, b.summary.minLo, b.summary.maxHi
	return visSubtree{handle: rIdx, height: a.height + 1, summary: t.internalSummary(rIdx)}
}

func (t *VisTree) joinSameHeight(left, right visSubtree) (a, b visSubtree, two bool) {
	if left.height == 0 {
		la, rb := &t.leaves[left.handle], &t.leaves[right.handle]
		lc, rc := int(la.count), int(rb.count)
		total := lc + rc
		if total <= visLeafCap {
			copy(la.spans[lc:total], rb.spans[:rc])
			la.count = uint8(total)
			t.freeLeafNode(right.handle)
			return visSubtree{handle: left.handle, height: 0, summary: t.leafSummary(left.handle)},
				visSubtree{}, false
		}
		var buf [visLeafCap * 2]Span
		copy(buf[:lc], la.spans[:lc])
		copy(buf[lc:total], rb.spans[:rc])
		newL := total / 2
		newR := total - newL
		*la = visLeaf{count: uint8(newL)}
		copy(la.spans[:newL], buf[:newL])
		*rb = visLeaf{count: uint8(newR)}
		copy(rb.spans[:newR], buf[newL:total])
		return visSubtree{handle: left.handle, height: 0, summary: t.leafSummary(left.handle)},
			visSubtree{handle: right.handle, height: 0, summary: t.leafSummary(right.handle)}, true
	}

	ln, rn := &t.nodes[left.handle], &t.nodes[right.handle]
	lc, rc := int(ln.count), int(rn.count)
	total := lc + rc
	if total <= visB {
		for k := range rc {
			ln.children[lc+k] = rn.children[k]
			ln.visCount[lc+k] = rn.visCount[k]
			ln.minLo[lc+k] = rn.minLo[k]
			ln.maxHi[lc+k] = rn.maxHi[k]
		}
		ln.count = uint8(total)
		t.freeInternalNode(right.handle)
		return visSubtree{handle: left.handle, height: left.height, summary: t.internalSummary(left.handle)},
			visSubtree{}, false
	}

	var ch [visB * 2]uint32
	var vc [visB * 2]uint32
	var lo [visB * 2]int32
	var hi [visB * 2]int32
	for k := range lc {
		ch[k], vc[k], lo[k], hi[k] = ln.children[k], ln.visCount[k], ln.minLo[k], ln.maxHi[k]
	}
	for k := range rc {
		ch[lc+k], vc[lc+k], lo[lc+k], hi[lc+k] = rn.children[k], rn.visCount[k], rn.minLo[k], rn.maxHi[k]
	}
	newL := total / 2
	newR := total - newL
	*ln = visInternal{count: uint8(newL)}
	for k := range newL {
		ln.children[k], ln.visCount[k], ln.minLo[k], ln.maxHi[k] = ch[k], vc[k], lo[k], hi[k]
	}
	*rn = visInternal{count: uint8(newR)}
	for k := range newR {
		rn.children[k], rn.visCount[k], rn.minLo[k], rn.maxHi[k] = ch[newL+k], vc[newL+k], lo[newL+k], hi[newL+k]
	}
	return visSubtree{handle: left.handle, height: left.height, summary: t.internalSummary(left.handle)},
		visSubtree{handle: right.handle, height: right.height, summary: t.internalSummary(right.handle)}, true
}

func (t *VisTree) joinRight(left, right visSubtree) (a, b visSubtree, two bool) {
	ln := &t.nodes[left.handle]
	last := int(ln.count) - 1
	lastChild := visSubtree{
		handle:  ln.children[last],
		height:  left.height - 1,
		summary: visSummary{visCount: ln.visCount[last], minLo: ln.minLo[last], maxHi: ln.maxHi[last]},
	}

	var c1, c2 visSubtree
	var split bool
	if lastChild.height == right.height {
		c1, c2, split = t.joinSameHeight(lastChild, right)
	} else {
		c1, c2, split = t.joinRight(lastChild, right)
	}

	ln = &t.nodes[left.handle]
	ln.children[last], ln.visCount[last], ln.minLo[last], ln.maxHi[last] =
		c1.handle, c1.summary.visCount, c1.summary.minLo, c1.summary.maxHi
	if !split {
		return visSubtree{handle: left.handle, height: left.height, summary: t.internalSummary(left.handle)},
			visSubtree{}, false
	}
	if ln.count < visB {
		k := int(ln.count)
		ln.children[k], ln.visCount[k], ln.minLo[k], ln.maxHi[k] =
			c2.handle, c2.summary.visCount, c2.summary.minLo, c2.summary.maxHi
		ln.count++
		return visSubtree{handle: left.handle, height: left.height, summary: t.internalSummary(left.handle)},
			visSubtree{}, false
	}

	rIdx := t.allocInternal()
	ln = &t.nodes[left.handle]
	rn := &t.nodes[rIdx]
	const leftCnt = visB / 2
	const rightCnt = visB - leftCnt + 1
	rn.count = rightCnt
	for k := range visB - leftCnt {
		src := leftCnt + k
		rn.children[k], rn.visCount[k], rn.minLo[k], rn.maxHi[k] =
			ln.children[src], ln.visCount[src], ln.minLo[src], ln.maxHi[src]
		ln.children[src], ln.visCount[src], ln.minLo[src], ln.maxHi[src] = 0, 0, 0, 0
	}
	rn.children[rightCnt-1], rn.visCount[rightCnt-1], rn.minLo[rightCnt-1], rn.maxHi[rightCnt-1] =
		c2.handle, c2.summary.visCount, c2.summary.minLo, c2.summary.maxHi
	ln.count = leftCnt
	return visSubtree{handle: left.handle, height: left.height, summary: t.internalSummary(left.handle)},
		visSubtree{handle: rIdx, height: left.height, summary: t.internalSummary(rIdx)}, true
}

func (t *VisTree) joinLeft(left, right visSubtree) (a, b visSubtree, two bool) {
	rn := &t.nodes[right.handle]
	firstChild := visSubtree{
		handle:  rn.children[0],
		height:  right.height - 1,
		summary: visSummary{visCount: rn.visCount[0], minLo: rn.minLo[0], maxHi: rn.maxHi[0]},
	}

	var c1, c2 visSubtree
	var split bool
	if firstChild.height == left.height {
		c1, c2, split = t.joinSameHeight(left, firstChild)
	} else {
		c1, c2, split = t.joinLeft(left, firstChild)
	}

	rn = &t.nodes[right.handle]
	if !split {
		rn.children[0], rn.visCount[0], rn.minLo[0], rn.maxHi[0] =
			c1.handle, c1.summary.visCount, c1.summary.minLo, c1.summary.maxHi
		return visSubtree{handle: right.handle, height: right.height, summary: t.internalSummary(right.handle)},
			visSubtree{}, false
	}
	if rn.count < visB {
		for k := int(rn.count); k > 1; k-- {
			rn.children[k], rn.visCount[k], rn.minLo[k], rn.maxHi[k] =
				rn.children[k-1], rn.visCount[k-1], rn.minLo[k-1], rn.maxHi[k-1]
		}
		rn.children[0], rn.visCount[0], rn.minLo[0], rn.maxHi[0] =
			c1.handle, c1.summary.visCount, c1.summary.minLo, c1.summary.maxHi
		rn.children[1], rn.visCount[1], rn.minLo[1], rn.maxHi[1] =
			c2.handle, c2.summary.visCount, c2.summary.minLo, c2.summary.maxHi
		rn.count++
		return visSubtree{handle: right.handle, height: right.height, summary: t.internalSummary(right.handle)},
			visSubtree{}, false
	}

	lIdx := t.allocInternal()
	rn = &t.nodes[right.handle]
	ln := &t.nodes[lIdx]
	const leftCnt = visB / 2
	const rightCnt = visB - leftCnt + 1
	ln.count = leftCnt
	ln.children[0], ln.visCount[0], ln.minLo[0], ln.maxHi[0] =
		c1.handle, c1.summary.visCount, c1.summary.minLo, c1.summary.maxHi
	ln.children[1], ln.visCount[1], ln.minLo[1], ln.maxHi[1] =
		c2.handle, c2.summary.visCount, c2.summary.minLo, c2.summary.maxHi
	for k := 2; k < leftCnt; k++ {
		src := k - 1
		ln.children[k], ln.visCount[k], ln.minLo[k], ln.maxHi[k] =
			rn.children[src], rn.visCount[src], rn.minLo[src], rn.maxHi[src]
	}
	for k := range rightCnt {
		src := (leftCnt - 1) + k
		rn.children[k], rn.visCount[k], rn.minLo[k], rn.maxHi[k] =
			rn.children[src], rn.visCount[src], rn.minLo[src], rn.maxHi[src]
	}
	for k := rightCnt; k < visB; k++ {
		rn.children[k], rn.visCount[k], rn.minLo[k], rn.maxHi[k] = 0, 0, 0, 0
	}
	rn.count = rightCnt
	return visSubtree{handle: lIdx, height: right.height, summary: t.internalSummary(lIdx)},
		visSubtree{handle: right.handle, height: right.height, summary: t.internalSummary(right.handle)}, true
}

// Validate checks all B+Tree balance, strict span ordering/coalescing, and
// order-statistic summary invariants.
func (t *VisTree) Validate() error {
	if t.rootSummary.visCount == 0 {
		if t.height != 0 || t.root != 0 || t.rootSummary != (visSummary{}) {
			return fmt.Errorf("sumtree.VisTree: non-zero fields on empty tree")
		}
		return nil
	}
	hasPrev := false
	var prevHi int32
	got, err := t.validateNode(t.root, t.height, true, &hasPrev, &prevHi)
	if err != nil {
		return err
	}
	if got != t.rootSummary {
		return fmt.Errorf("sumtree.VisTree: root summary mismatch: got %+v, root=%+v", got, t.rootSummary)
	}
	return nil
}

func (t *VisTree) validateNode(h uint32, height uint8, isRoot bool, hasPrev *bool, prevHi *int32) (visSummary, error) {
	if height == 0 {
		if int(h) >= len(t.leaves) {
			return visSummary{}, fmt.Errorf("sumtree.VisTree: leaf %d out of range", h)
		}
		l := &t.leaves[h]
		minC := visLeafMin
		if isRoot {
			minC = 1
		}
		if int(l.count) < minC || int(l.count) > visLeafCap {
			return visSummary{}, fmt.Errorf("sumtree.VisTree: leaf %d count %d outside [%d,%d]", h, l.count, minC, visLeafCap)
		}
		var vis uint32
		for i := range int(l.count) {
			sp := l.spans[i]
			if sp.Lo >= sp.Hi {
				return visSummary{}, fmt.Errorf("sumtree.VisTree: invalid span %+v", sp)
			}
			if *hasPrev && sp.Lo <= *prevHi {
				return visSummary{}, fmt.Errorf("sumtree.VisTree: uncoalesced or out-of-order spans: prevHi=%d next=%+v", *prevHi, sp)
			}
			*hasPrev = true
			*prevHi = sp.Hi
			vis += uint32(sp.Hi - sp.Lo)
		}
		return visSummary{visCount: vis, minLo: l.spans[0].Lo, maxHi: l.spans[l.count-1].Hi}, nil
	}
	if int(h) >= len(t.nodes) {
		return visSummary{}, fmt.Errorf("sumtree.VisTree: internal node %d out of range", h)
	}
	n := &t.nodes[h]
	minC := visMinChild
	if isRoot {
		minC = 2
	}
	if int(n.count) < minC || int(n.count) > visB {
		return visSummary{}, fmt.Errorf("sumtree.VisTree: internal %d count %d outside [%d,%d]", h, n.count, minC, visB)
	}
	var vis uint32
	for i := range int(n.count) {
		cs, err := t.validateNode(n.children[i], height-1, false, hasPrev, prevHi)
		if err != nil {
			return visSummary{}, err
		}
		if cs.visCount != n.visCount[i] || cs.minLo != n.minLo[i] || cs.maxHi != n.maxHi[i] {
			return visSummary{}, fmt.Errorf("sumtree.VisTree: internal %d child %d summary mismatch: got %+v", h, i, cs)
		}
		vis += cs.visCount
	}
	return visSummary{visCount: vis, minLo: n.minLo[0], maxHi: n.maxHi[n.count-1]}, nil
}
