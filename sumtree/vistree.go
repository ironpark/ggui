package sumtree

import (
	"fmt"
	"slices"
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

func (visSummary) fromItems(spans []Span) visSummary {
	if len(spans) == 0 {
		return visSummary{}
	}
	var vis uint32
	for i := range spans {
		vis += uint32(spans[i].Hi - spans[i].Lo)
	}
	return visSummary{
		visCount: vis,
		minLo:    spans[0].Lo,
		maxHi:    spans[len(spans)-1].Hi,
	}
}

func (visSummary) fromSummaries(summaries []visSummary) visSummary {
	if len(summaries) == 0 {
		return visSummary{}
	}
	var vis uint32
	for i := range summaries {
		vis += summaries[i].visCount
	}
	return visSummary{
		visCount: vis,
		minLo:    summaries[0].minLo,
		maxHi:    summaries[len(summaries)-1].maxHi,
	}
}

func (a visSummary) equal(b visSummary) bool { return a == b }

type visLeaf = btreeLeaf[Span]
type visInternal = btreeInternal[visSummary]
type visSubtree = btreeSubtree[visSummary]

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
	btree[Span, visSummary]
}

// Reset initializes the tree to a single visible span [0, totalNodes) in O(1),
// reusing arena capacity. If totalNodes <= 0, the tree becomes empty.
func (t *VisTree) Reset(totalNodes int) {
	t.resetArena()
	if totalNodes <= 0 {
		return
	}
	t.setRoot(t.makeSingleLeaf(Span{Lo: 0, Hi: int32(totalNodes)}))
}

// ResetSpans replaces the tree's contents with spans in O(len(spans)) (or
// O(N log N) if spans are unsorted), filtering empty spans and coalescing
// touching or overlapping spans.
func (t *VisTree) ResetSpans(spans []Span) {
	t.resetArena()
	norm := normalizeSpans(spans)
	if len(norm) == 0 {
		return
	}
	t.setRoot(t.buildFromSlice(norm))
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
		for j < cnt-1 && rem >= n.summaries[j].visCount {
			rem -= n.summaries[j].visCount
			j++
		}
		h = n.children[j]
	}
	l := &t.leaves[h]
	for i := range int(l.count) {
		sp := l.items[i]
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
	if !t.hasRoot || nodeID < t.rootSummary.minLo || nodeID >= t.rootSummary.maxHi {
		return 0, false
	}
	var acc uint32
	h := t.root
	for lvl := t.height; lvl > 0; lvl-- {
		n := &t.nodes[h]
		cnt := int(n.count)
		j := 0
		for j < cnt && n.summaries[j].maxHi <= nodeID {
			acc += n.summaries[j].visCount
			j++
		}
		if j == cnt || nodeID < n.summaries[j].minLo {
			return 0, false
		}
		h = n.children[j]
	}
	l := &t.leaves[h]
	for i := range int(l.count) {
		sp := l.items[i]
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
	t.forEachItem(fn)
}

// RemoveRange detaches all visible nodes in [lo, hi) in O(log V + detached) and
// returns the detached spans in ascending order (nil if nothing intersected).
func (t *VisTree) RemoveRange(lo, hi int32) []Span {
	if lo >= hi || !t.hasRoot {
		return nil
	}
	if hi <= t.rootSummary.minLo || lo >= t.rootSummary.maxHi {
		return nil
	}

	root := t.rootSubtree()
	left, rest := t.splitByKey(root, lo)
	mid, right := t.splitByKey(rest, hi)
	if !mid.valid {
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
	if !t.hasRoot {
		t.setRoot(t.buildFromSlice(norm))
		return
	}

	firstLo := norm[0].Lo
	lastHi := norm[len(norm)-1].Hi
	// Fast path: entire norm lies outside existing range or inside one clean gap.
	if lastHi <= t.rootSummary.minLo {
		mid := t.buildFromSlice(norm)
		t.setRoot(t.joinSubtrees(mid, t.rootSubtree()))
		return
	}
	if firstLo >= t.rootSummary.maxHi {
		mid := t.buildFromSlice(norm)
		t.setRoot(t.joinSubtrees(t.rootSubtree(), mid))
		return
	}

	left, right := t.splitByKey(t.rootSubtree(), firstLo)
	if !right.valid || right.summary.minLo >= lastHi {
		mid := t.buildFromSlice(norm)
		t.setRoot(t.joinSubtrees(t.joinSubtrees(left, mid), right))
		return
	}

	// General fallback: spans interleave with or overlap existing visible spans.
	t.setRoot(t.joinSubtrees(left, right))
	for _, sp := range norm {
		l, rest := t.splitByKey(t.rootSubtree(), sp.Lo)
		ov, r := t.splitByKey(rest, sp.Hi)
		t.freeSubtree(ov)
		one := t.makeSingleLeaf(sp)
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

// splitByKey splits st into left (all nodes < key) and right (all nodes >= key).
// A span [a, b) straddling key (a < key < b) is split into [a, key) and [key, b).
func (t *VisTree) splitByKey(st visSubtree, key int32) (left, right visSubtree) {
	if !st.valid || key <= st.summary.minLo {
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
	for j < int(node.count) && node.summaries[j].maxHi <= key {
		j++
	}
	// If key <= node.summaries[j].minLo, the split falls cleanly between child j-1 and child j.
	var midL, midR visSubtree
	rightStart := j
	if j < int(node.count) && key > node.summaries[j].minLo {
		midL, midR = t.splitByKey(childSubtree(&node, j, childH), key)
		rightStart = j + 1
	}

	leftPart := t.sliceInternal(&node, 0, j, st.height)
	rightPart := t.sliceInternal(&node, rightStart, int(node.count), st.height)
	return t.joinRaw(leftPart, midL), t.joinRaw(midR, rightPart)
}

func (t *VisTree) splitLeafByKey(lIdx uint32, key int32) (left, right visSubtree) {
	orig := t.leaves[lIdx]
	cnt := int(orig.count)
	j := 0
	for j < cnt && orig.items[j].Hi <= key {
		j++
	}

	if j < cnt && key > orig.items[j].Lo {
		// Split straddling span j into [Lo, key) and [key, Hi).
		ln := &t.leaves[lIdx]
		*ln = visLeaf{count: uint8(j + 1)}
		copy(ln.items[:j], orig.items[:j])
		ln.items[j] = Span{Lo: orig.items[j].Lo, Hi: key}

		rIdx := t.allocLeaf()
		rn := &t.leaves[rIdx]
		rc := cnt - j
		rn.count = uint8(rc)
		rn.items[0] = Span{Lo: key, Hi: orig.items[j].Hi}
		copy(rn.items[1:rc], orig.items[j+1:cnt])
		return visSubtree{summary: t.leafSummary(lIdx), handle: lIdx, height: 0, valid: true},
			visSubtree{summary: t.leafSummary(rIdx), handle: rIdx, height: 0, valid: true}
	}

	// Clean boundary between items[j-1] and items[j].
	return t.splitLeafAt(lIdx, j)
}

// joinSubtrees joins left and right (requiring left.maxHi <= right.minLo),
// automatically coalescing touching boundary spans (left.maxHi == right.minLo).
func (t *VisTree) joinSubtrees(left, right visSubtree) visSubtree {
	if !left.valid {
		return right
	}
	if !right.valid {
		return left
	}
	if left.summary.maxHi == right.summary.minLo {
		left, right = t.coalesceSeam(left, right)
		if !left.valid {
			return right
		}
		if !right.valid {
			return left
		}
	}
	return t.joinRaw(left, right)
}

func (t *VisTree) coalesceSeam(left, right visSubtree) (visSubtree, visSubtree) {
	// Pop rightmost span from left and leftmost span from right, merge them, and rejoin.
	lastSpan := t.lastItem(left)
	firstSpan := t.firstItem(right)
	leftTrim, poppedL := t.splitByKey(left, lastSpan.Lo)
	poppedR, rightTrim := t.splitByKey(right, firstSpan.Hi)
	t.freeSubtree(poppedL)
	t.freeSubtree(poppedR)

	merged := t.makeSingleLeaf(Span{Lo: lastSpan.Lo, Hi: firstSpan.Hi})
	return t.joinRaw(leftTrim, merged), rightTrim
}

// Validate checks all B+Tree balance, strict span ordering/coalescing, and
// order-statistic summary invariants.
func (t *VisTree) Validate() error {
	hasPrev := false
	var prevHi int32
	return t.validate("VisTree", func(spans []Span) error {
		for _, sp := range spans {
			if sp.Lo >= sp.Hi {
				return fmt.Errorf("sumtree.VisTree: invalid span %+v", sp)
			}
			if hasPrev && sp.Lo <= prevHi {
				return fmt.Errorf("sumtree.VisTree: uncoalesced or out-of-order spans: prevHi=%d next=%+v", prevHi, sp)
			}
			hasPrev = true
			prevHi = sp.Hi
		}
		return nil
	})
}
