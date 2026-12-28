package sumtree

import (
	"fmt"
	"math"
)

const (
	lineB        = 16
	lineMinChild = 8
	lineLeafCap  = 16
	lineLeafMin  = 8
	lineMaxDepth = 16
)

// LineEntry describes one hard line stored in a [LineTree].
type LineEntry struct {
	ByteLen  uint32
	VisLines uint32
	MaxWidth float64
	Handle   uint32
}

type lineSummary struct {
	totalBytes    uint64
	maxWidth      float64
	hardLines     uint32
	totalVisLines uint32
}

// lineLeaf is a pointer-free leaf node storing up to 16 hard-line entries.
type lineLeaf struct {
	entries [lineLeafCap]LineEntry
	count   uint8
	_       [7]byte
}

// lineInternal is a pointer-free 16-way internal B+Tree node aggregating
// total bytes, hard lines, visual lines, and maximum line width per child.
type lineInternal struct {
	totalBytes    [lineB]uint64
	maxWidth      [lineB]float64
	hardLines     [lineB]uint32
	totalVisLines [lineB]uint32
	children      [lineB]uint32
	count         uint8
	_             [7]byte
}

type lineSubtree struct {
	handle  uint32
	height  uint8
	summary lineSummary
}

type linePathStep struct {
	nodeIdx  uint32
	childIdx uint8
}

// LineTree is a flat, pointer-free augmented B+Tree indexing relative per-hard-line
// layout metrics (byte length, wrapped visual line count, maximum width, and an
// opaque caller handle).
//
// Because absolute byte offsets and visual line indices are derived on the fly
// during O(log L) descents, splicing or updating hard lines requires zero O(L)
// tail-offset shifts and zero steady-state allocations on warm queries and
// in-place updates.
//
// The zero LineTree is an empty tree ready for use.
type LineTree struct {
	nodes        []lineInternal
	leaves       []lineLeaf
	root         uint32
	rootSummary  lineSummary
	freeInternal uint32 // 1-based head of intrusive free list in nodes[idx].hardLines[0]
	freeLeaf     uint32 // 1-based head of intrusive free list in leaves[idx].entries[0].ByteLen
	height       uint8
}

func (t *LineTree) allocInternal() uint32 {
	if t.freeInternal != 0 {
		idx := t.freeInternal - 1
		t.freeInternal = t.nodes[idx].hardLines[0]
		t.nodes[idx] = lineInternal{}
		return idx
	}
	idx := uint32(len(t.nodes))
	t.nodes = append(t.nodes, lineInternal{})
	return idx
}

func (t *LineTree) freeInternalNode(idx uint32) {
	t.nodes[idx].count = 0
	t.nodes[idx].hardLines[0] = t.freeInternal
	t.freeInternal = idx + 1
}

func (t *LineTree) allocLeaf() uint32 {
	if t.freeLeaf != 0 {
		idx := t.freeLeaf - 1
		t.freeLeaf = t.leaves[idx].entries[0].ByteLen
		t.leaves[idx] = lineLeaf{}
		return idx
	}
	idx := uint32(len(t.leaves))
	t.leaves = append(t.leaves, lineLeaf{})
	return idx
}

func (t *LineTree) freeLeafNode(idx uint32) {
	t.leaves[idx].count = 0
	t.leaves[idx].entries[0].ByteLen = t.freeLeaf
	t.freeLeaf = idx + 1
}

func (t *LineTree) leafSummary(idx uint32) lineSummary {
	l := &t.leaves[idx]
	cnt := int(l.count)
	if cnt == 0 {
		return lineSummary{}
	}
	var s lineSummary
	s.hardLines = uint32(cnt)
	hasW := false
	for i := range cnt {
		e := l.entries[i]
		s.totalBytes += uint64(e.ByteLen)
		s.totalVisLines += e.VisLines
		if !math.IsNaN(e.MaxWidth) {
			if !hasW || e.MaxWidth > s.maxWidth {
				s.maxWidth = e.MaxWidth
				hasW = true
			}
		}
	}
	return s
}

func (t *LineTree) internalSummary(idx uint32) lineSummary {
	n := &t.nodes[idx]
	cnt := int(n.count)
	if cnt == 0 {
		return lineSummary{}
	}
	var s lineSummary
	hasW := false
	for i := range cnt {
		s.totalBytes += n.totalBytes[i]
		s.hardLines += n.hardLines[i]
		s.totalVisLines += n.totalVisLines[i]
		w := n.maxWidth[i]
		if !math.IsNaN(w) {
			if !hasW || w > s.maxWidth {
				s.maxWidth = w
				hasW = true
			}
		}
	}
	return s
}

func (t *LineTree) setRoot(st lineSubtree) {
	if st.summary.hardLines == 0 {
		t.root = 0
		t.height = 0
		t.rootSummary = lineSummary{}
		return
	}
	t.root = st.handle
	t.height = st.height
	t.rootSummary = st.summary
}

func (t *LineTree) rootSubtree() lineSubtree {
	return lineSubtree{handle: t.root, height: t.height, summary: t.rootSummary}
}

// Reset clears the tree to zero hard lines while retaining backing capacity.
func (t *LineTree) Reset() {
	t.nodes = t.nodes[:0]
	t.leaves = t.leaves[:0]
	t.freeInternal = 0
	t.freeLeaf = 0
	t.setRoot(lineSubtree{})
}

// HardLineCount returns the number of hard lines stored in the tree.
func (t *LineTree) HardLineCount() int { return int(t.rootSummary.hardLines) }

// VisLineCount returns the total number of visual lines across all hard lines.
func (t *LineTree) VisLineCount() int { return int(t.rootSummary.totalVisLines) }

// TotalBytes returns the sum of ByteLen across all hard lines.
func (t *LineTree) TotalBytes() int { return int(t.rootSummary.totalBytes) }

// MaxWidth returns the maximum MaxWidth across all hard lines (0 when empty).
func (t *LineTree) MaxWidth() float64 {
	if t.rootSummary.hardLines == 0 {
		return 0
	}
	return t.rootSummary.maxWidth
}

// Update replaces the entry at hardIdx in place in O(log L) with zero
// allocations. Out-of-range indices are ignored.
func (t *LineTree) Update(hardIdx int, e LineEntry) {
	if hardIdx < 0 || hardIdx >= int(t.rootSummary.hardLines) {
		return
	}
	var path [lineMaxDepth]linePathStep
	depth := 0
	rem := uint32(hardIdx)
	h := t.root
	for lvl := t.height; lvl > 0; lvl-- {
		n := &t.nodes[h]
		cnt := int(n.count)
		j := 0
		for j < cnt-1 && rem >= n.hardLines[j] {
			rem -= n.hardLines[j]
			j++
		}
		path[depth] = linePathStep{nodeIdx: h, childIdx: uint8(j)}
		depth++
		h = n.children[j]
	}
	l := &t.leaves[h]
	l.entries[rem] = e
	s := t.leafSummary(h)
	for d := depth - 1; d >= 0; d-- {
		step := path[d]
		n := &t.nodes[step.nodeIdx]
		j := int(step.childIdx)
		n.totalBytes[j] = s.totalBytes
		n.maxWidth[j] = s.maxWidth
		n.hardLines[j] = s.hardLines
		n.totalVisLines[j] = s.totalVisLines
		s = t.internalSummary(step.nodeIdx)
	}
	t.rootSummary = s
}

// HardLineAt returns the entry, starting byte offset, and starting visual line
// index of hard line hardIdx. Returns ok == false if hardIdx is out of range.
func (t *LineTree) HardLineAt(hardIdx int) (entry LineEntry, byteStart int, visStart int, ok bool) {
	if hardIdx < 0 || hardIdx >= int(t.rootSummary.hardLines) {
		return LineEntry{}, 0, 0, false
	}
	rem := uint32(hardIdx)
	var accBytes uint64
	var accVis uint32
	h := t.root
	for lvl := t.height; lvl > 0; lvl-- {
		n := &t.nodes[h]
		cnt := int(n.count)
		j := 0
		for j < cnt-1 && rem >= n.hardLines[j] {
			rem -= n.hardLines[j]
			accBytes += n.totalBytes[j]
			accVis += n.totalVisLines[j]
			j++
		}
		h = n.children[j]
	}
	l := &t.leaves[h]
	for i := range int(rem) {
		accBytes += uint64(l.entries[i].ByteLen)
		accVis += l.entries[i].VisLines
	}
	return l.entries[rem], int(accBytes), int(accVis), true
}

// HardLineForByte returns the last hard line whose starting byte offset is
// <= byteOff (clamping negative offsets to hard line 0), along with its
// byteStart, visStart, and entry. Returns hardIdx == -1 if the tree is empty.
func (t *LineTree) HardLineForByte(byteOff int) (hardIdx int, byteStart int, visStart int, entry LineEntry) {
	if t.rootSummary.hardLines == 0 {
		return -1, 0, 0, LineEntry{}
	}
	if byteOff < 0 {
		e, bs, vs, _ := t.HardLineAt(0)
		return 0, bs, vs, e
	}
	target := uint64(byteOff)
	var accHard, accVis uint32
	var accBytes uint64
	h := t.root
	for lvl := t.height; lvl > 0; lvl-- {
		n := &t.nodes[h]
		cnt := int(n.count)
		j := 0
		for j+1 < cnt && accBytes+n.totalBytes[j] <= target {
			accBytes += n.totalBytes[j]
			accHard += n.hardLines[j]
			accVis += n.totalVisLines[j]
			j++
		}
		h = n.children[j]
	}
	l := &t.leaves[h]
	cnt := int(l.count)
	slot := 0
	for slot+1 < cnt && accBytes+uint64(l.entries[slot].ByteLen) <= target {
		accBytes += uint64(l.entries[slot].ByteLen)
		accVis += l.entries[slot].VisLines
		accHard++
		slot++
	}
	return int(accHard), int(accBytes), int(accVis), l.entries[slot]
}

// HardLineForVisLine returns the last hard line whose starting visual line
// index is <= visIdx (clamping negative indices to hard line 0), along with
// its byteStart, visStart, and entry. Returns hardIdx == -1 if the tree is empty.
func (t *LineTree) HardLineForVisLine(visIdx int) (hardIdx int, byteStart int, visStart int, entry LineEntry) {
	if t.rootSummary.hardLines == 0 {
		return -1, 0, 0, LineEntry{}
	}
	if visIdx < 0 {
		e, bs, vs, _ := t.HardLineAt(0)
		return 0, bs, vs, e
	}
	target := uint32(visIdx)
	var accHard, accVis uint32
	var accBytes uint64
	h := t.root
	for lvl := t.height; lvl > 0; lvl-- {
		n := &t.nodes[h]
		cnt := int(n.count)
		j := 0
		for j+1 < cnt && accVis+n.totalVisLines[j] <= target {
			accBytes += n.totalBytes[j]
			accHard += n.hardLines[j]
			accVis += n.totalVisLines[j]
			j++
		}
		h = n.children[j]
	}
	l := &t.leaves[h]
	cnt := int(l.count)
	slot := 0
	for slot+1 < cnt && accVis+l.entries[slot].VisLines <= target {
		accBytes += uint64(l.entries[slot].ByteLen)
		accVis += l.entries[slot].VisLines
		accHard++
		slot++
	}
	return int(accHard), int(accBytes), int(accVis), l.entries[slot]
}

// Splice removes delCount hard lines starting at hardIdx and inserts ins in
// their place. Out-of-range arguments are clamped to valid bounds.
func (t *LineTree) Splice(hardIdx, delCount int, ins []LineEntry) {
	n := int(t.rootSummary.hardLines)
	hardIdx = min(max(hardIdx, 0), n)
	delCount = max(delCount, 0)
	if hardIdx+delCount > n {
		delCount = n - hardIdx
	}
	if delCount == 0 && len(ins) == 0 {
		return
	}
	if delCount == 1 && len(ins) == 1 {
		t.Update(hardIdx, ins[0])
		return
	}
	if hardIdx == 0 && delCount == n {
		t.Reset()
		if len(ins) > 0 {
			t.setRoot(t.buildFromEntries(ins))
		}
		return
	}

	root := t.rootSubtree()
	left, rest := t.splitSubtree(root, uint32(hardIdx))
	mid, right := t.splitSubtree(rest, uint32(delCount))
	t.freeSubtree(mid)

	var insST lineSubtree
	if len(ins) > 0 {
		insST = t.buildFromEntries(ins)
	}
	t.setRoot(t.joinSubtrees(t.joinSubtrees(left, insST), right))
}

func (t *LineTree) buildFromEntries(entries []LineEntry) lineSubtree {
	if len(entries) == 0 {
		return lineSubtree{}
	}
	if len(entries) <= lineLeafCap {
		lIdx := t.allocLeaf()
		l := &t.leaves[lIdx]
		l.count = uint8(len(entries))
		copy(l.entries[:], entries)
		return lineSubtree{handle: lIdx, height: 0, summary: t.leafSummary(lIdx)}
	}

	// Build balanced leaves directly and join bottom-up using a stack of level subtrees.
	// To keep zero temporary heap allocations for small/moderate splices while remaining
	// O(len(entries)) for huge bulk loads, build via bounded recursive subdivision.
	return t.buildRange(entries)
}

func (t *LineTree) buildRange(entries []LineEntry) lineSubtree {
	n := len(entries)
	if n <= lineLeafCap {
		lIdx := t.allocLeaf()
		l := &t.leaves[lIdx]
		l.count = uint8(n)
		copy(l.entries[:], entries)
		return lineSubtree{handle: lIdx, height: 0, summary: t.leafSummary(lIdx)}
	}
	// Compute optimal number of leaves and height.
	nLeaves := (n + lineLeafCap - 1) / lineLeafCap
	height := uint8(0)
	capAtHeight := 1
	for capAtHeight < nLeaves {
		height++
		capAtHeight *= lineB
	}
	return t.buildLevel(entries, nLeaves, height)
}

func (t *LineTree) buildLevel(entries []LineEntry, nLeaves int, height uint8) lineSubtree {
	if height == 0 {
		lIdx := t.allocLeaf()
		l := &t.leaves[lIdx]
		l.count = uint8(len(entries))
		copy(l.entries[:], entries)
		return lineSubtree{handle: lIdx, height: 0, summary: t.leafSummary(lIdx)}
	}
	// Divide nLeaves evenly across childCount groups in [2, lineB] (or [lineMinChild, lineB]
	// for non-root subtrees because nLeaves is chosen tightly to the minimum height).
	maxPerChild := 1
	for range int(height - 1) {
		maxPerChild *= lineB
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
		remEntries := len(entries) - pos
		// Proportional entry split matching takeLeaves / remLeaves, bounded to valid leaf counts.
		takeEntries := (remEntries*takeLeaves + remLeaves - 1) / remLeaves
		maxForTake := takeLeaves * lineLeafCap
		minForRest := (remLeaves - takeLeaves) * lineLeafMin
		if takeEntries > maxForTake {
			takeEntries = maxForTake
		}
		if remEntries-takeEntries < minForRest {
			takeEntries = remEntries - minForRest
		}
		if takeEntries < takeLeaves*lineLeafMin && takeLeaves > 1 {
			takeEntries = min(remEntries, takeLeaves*lineLeafMin)
		}
		child := t.buildLevel(entries[pos:pos+takeEntries], takeLeaves, height-1)
		// Re-fetch pointer after recursive allocInternal/allocLeaf calls.
		nd := &t.nodes[nIdx]
		nd.children[c] = child.handle
		nd.totalBytes[c] = child.summary.totalBytes
		nd.maxWidth[c] = child.summary.maxWidth
		nd.hardLines[c] = child.summary.hardLines
		nd.totalVisLines[c] = child.summary.totalVisLines
		pos += takeEntries
		remLeaves -= takeLeaves
	}
	t.nodes[nIdx].count = uint8(childCount)
	return lineSubtree{handle: nIdx, height: height, summary: t.internalSummary(nIdx)}
}

func (t *LineTree) freeSubtree(st lineSubtree) {
	if st.summary.hardLines == 0 {
		return
	}
	if st.height == 0 {
		t.freeLeafNode(st.handle)
		return
	}
	n := t.nodes[st.handle]
	t.freeInternalNode(st.handle)
	for i := range int(n.count) {
		t.freeSubtree(lineSubtree{
			handle:  n.children[i],
			height:  st.height - 1,
			summary: lineSummary{hardLines: n.hardLines[i]},
		})
	}
}

func (t *LineTree) splitSubtree(st lineSubtree, pos uint32) (left, right lineSubtree) {
	if st.summary.hardLines == 0 || pos == 0 {
		return lineSubtree{}, st
	}
	if pos >= st.summary.hardLines {
		return st, lineSubtree{}
	}
	if st.height == 0 {
		lIdx := st.handle
		orig := t.leaves[lIdx]
		rc := int(orig.count) - int(pos)
		ln := &t.leaves[lIdx]
		*ln = lineLeaf{count: uint8(pos)}
		copy(ln.entries[:pos], orig.entries[:pos])

		rIdx := t.allocLeaf()
		rn := &t.leaves[rIdx]
		rn.count = uint8(rc)
		copy(rn.entries[:rc], orig.entries[pos:orig.count])
		return lineSubtree{handle: lIdx, height: 0, summary: t.leafSummary(lIdx)},
			lineSubtree{handle: rIdx, height: 0, summary: t.leafSummary(rIdx)}
	}

	node := t.nodes[st.handle]
	t.freeInternalNode(st.handle)
	childH := st.height - 1

	rem := pos
	j := 0
	for j < int(node.count)-1 && rem >= node.hardLines[j] {
		rem -= node.hardLines[j]
		j++
	}

	childST := lineSubtree{
		handle: node.children[j],
		height: childH,
		summary: lineSummary{
			totalBytes:    node.totalBytes[j],
			maxWidth:      node.maxWidth[j],
			hardLines:     node.hardLines[j],
			totalVisLines: node.totalVisLines[j],
		},
	}
	midL, midR := t.splitSubtree(childST, rem)

	var leftPart lineSubtree
	if j == 1 {
		leftPart = lineSubtree{
			handle: node.children[0],
			height: childH,
			summary: lineSummary{
				totalBytes:    node.totalBytes[0],
				maxWidth:      node.maxWidth[0],
				hardLines:     node.hardLines[0],
				totalVisLines: node.totalVisLines[0],
			},
		}
	} else if j >= 2 {
		lIdx := t.allocInternal()
		ln := &t.nodes[lIdx]
		ln.count = uint8(j)
		for k := range j {
			ln.children[k] = node.children[k]
			ln.totalBytes[k] = node.totalBytes[k]
			ln.maxWidth[k] = node.maxWidth[k]
			ln.hardLines[k] = node.hardLines[k]
			ln.totalVisLines[k] = node.totalVisLines[k]
		}
		leftPart = lineSubtree{handle: lIdx, height: st.height, summary: t.internalSummary(lIdx)}
	}

	var rightPart lineSubtree
	rc := int(node.count) - (j + 1)
	if rc == 1 {
		k := j + 1
		rightPart = lineSubtree{
			handle: node.children[k],
			height: childH,
			summary: lineSummary{
				totalBytes:    node.totalBytes[k],
				maxWidth:      node.maxWidth[k],
				hardLines:     node.hardLines[k],
				totalVisLines: node.totalVisLines[k],
			},
		}
	} else if rc >= 2 {
		rIdx := t.allocInternal()
		rn := &t.nodes[rIdx]
		rn.count = uint8(rc)
		for k := range rc {
			src := j + 1 + k
			rn.children[k] = node.children[src]
			rn.totalBytes[k] = node.totalBytes[src]
			rn.maxWidth[k] = node.maxWidth[src]
			rn.hardLines[k] = node.hardLines[src]
			rn.totalVisLines[k] = node.totalVisLines[src]
		}
		rightPart = lineSubtree{handle: rIdx, height: st.height, summary: t.internalSummary(rIdx)}
	}

	return t.joinSubtrees(leftPart, midL), t.joinSubtrees(midR, rightPart)
}

func (t *LineTree) joinSameHeight(left, right lineSubtree) (a, b lineSubtree, two bool) {
	if left.height == 0 {
		la, rb := &t.leaves[left.handle], &t.leaves[right.handle]
		lc, rc := int(la.count), int(rb.count)
		total := lc + rc
		if total <= lineLeafCap {
			copy(la.entries[lc:total], rb.entries[:rc])
			la.count = uint8(total)
			t.freeLeafNode(right.handle)
			return lineSubtree{handle: left.handle, height: 0, summary: t.leafSummary(left.handle)},
				lineSubtree{}, false
		}
		var buf [lineLeafCap * 2]LineEntry
		copy(buf[:lc], la.entries[:lc])
		copy(buf[lc:total], rb.entries[:rc])
		newL := total / 2
		newR := total - newL
		*la = lineLeaf{count: uint8(newL)}
		copy(la.entries[:newL], buf[:newL])
		*rb = lineLeaf{count: uint8(newR)}
		copy(rb.entries[:newR], buf[newL:total])
		return lineSubtree{handle: left.handle, height: 0, summary: t.leafSummary(left.handle)},
			lineSubtree{handle: right.handle, height: 0, summary: t.leafSummary(right.handle)}, true
	}

	ln, rn := &t.nodes[left.handle], &t.nodes[right.handle]
	lc, rc := int(ln.count), int(rn.count)
	total := lc + rc
	if total <= lineB {
		for k := range rc {
			ln.children[lc+k] = rn.children[k]
			ln.totalBytes[lc+k] = rn.totalBytes[k]
			ln.maxWidth[lc+k] = rn.maxWidth[k]
			ln.hardLines[lc+k] = rn.hardLines[k]
			ln.totalVisLines[lc+k] = rn.totalVisLines[k]
		}
		ln.count = uint8(total)
		t.freeInternalNode(right.handle)
		return lineSubtree{handle: left.handle, height: left.height, summary: t.internalSummary(left.handle)},
			lineSubtree{}, false
	}

	var ch [lineB * 2]uint32
	var tb [lineB * 2]uint64
	var mw [lineB * 2]float64
	var hl [lineB * 2]uint32
	var vl [lineB * 2]uint32
	for k := range lc {
		ch[k], tb[k], mw[k], hl[k], vl[k] = ln.children[k], ln.totalBytes[k], ln.maxWidth[k], ln.hardLines[k], ln.totalVisLines[k]
	}
	for k := range rc {
		ch[lc+k], tb[lc+k], mw[lc+k], hl[lc+k], vl[lc+k] = rn.children[k], rn.totalBytes[k], rn.maxWidth[k], rn.hardLines[k], rn.totalVisLines[k]
	}
	newL := total / 2
	newR := total - newL
	*ln = lineInternal{count: uint8(newL)}
	for k := range newL {
		ln.children[k], ln.totalBytes[k], ln.maxWidth[k], ln.hardLines[k], ln.totalVisLines[k] = ch[k], tb[k], mw[k], hl[k], vl[k]
	}
	*rn = lineInternal{count: uint8(newR)}
	for k := range newR {
		rn.children[k], rn.totalBytes[k], rn.maxWidth[k], rn.hardLines[k], rn.totalVisLines[k] = ch[newL+k], tb[newL+k], mw[newL+k], hl[newL+k], vl[newL+k]
	}
	return lineSubtree{handle: left.handle, height: left.height, summary: t.internalSummary(left.handle)},
		lineSubtree{handle: right.handle, height: right.height, summary: t.internalSummary(right.handle)}, true
}

func (t *LineTree) joinSubtrees(left, right lineSubtree) lineSubtree {
	if left.summary.hardLines == 0 {
		return right
	}
	if right.summary.hardLines == 0 {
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

func (t *LineTree) newRootPair(a, b lineSubtree) lineSubtree {
	rIdx := t.allocInternal()
	rn := &t.nodes[rIdx]
	rn.count = 2
	rn.children[0], rn.totalBytes[0], rn.maxWidth[0], rn.hardLines[0], rn.totalVisLines[0] =
		a.handle, a.summary.totalBytes, a.summary.maxWidth, a.summary.hardLines, a.summary.totalVisLines
	rn.children[1], rn.totalBytes[1], rn.maxWidth[1], rn.hardLines[1], rn.totalVisLines[1] =
		b.handle, b.summary.totalBytes, b.summary.maxWidth, b.summary.hardLines, b.summary.totalVisLines
	return lineSubtree{handle: rIdx, height: a.height + 1, summary: t.internalSummary(rIdx)}
}

func (t *LineTree) joinRight(left, right lineSubtree) (a, b lineSubtree, two bool) {
	ln := &t.nodes[left.handle]
	last := int(ln.count) - 1
	lastChild := lineSubtree{
		handle: ln.children[last],
		height: left.height - 1,
		summary: lineSummary{
			totalBytes:    ln.totalBytes[last],
			maxWidth:      ln.maxWidth[last],
			hardLines:     ln.hardLines[last],
			totalVisLines: ln.totalVisLines[last],
		},
	}

	var c1, c2 lineSubtree
	var split bool
	if lastChild.height == right.height {
		c1, c2, split = t.joinSameHeight(lastChild, right)
	} else {
		c1, c2, split = t.joinRight(lastChild, right)
	}

	ln = &t.nodes[left.handle]
	ln.children[last], ln.totalBytes[last], ln.maxWidth[last], ln.hardLines[last], ln.totalVisLines[last] =
		c1.handle, c1.summary.totalBytes, c1.summary.maxWidth, c1.summary.hardLines, c1.summary.totalVisLines
	if !split {
		return lineSubtree{handle: left.handle, height: left.height, summary: t.internalSummary(left.handle)},
			lineSubtree{}, false
	}
	if ln.count < lineB {
		k := int(ln.count)
		ln.children[k], ln.totalBytes[k], ln.maxWidth[k], ln.hardLines[k], ln.totalVisLines[k] =
			c2.handle, c2.summary.totalBytes, c2.summary.maxWidth, c2.summary.hardLines, c2.summary.totalVisLines
		ln.count++
		return lineSubtree{handle: left.handle, height: left.height, summary: t.internalSummary(left.handle)},
			lineSubtree{}, false
	}

	rIdx := t.allocInternal()
	ln = &t.nodes[left.handle]
	rn := &t.nodes[rIdx]
	const leftCnt = lineB / 2
	const rightCnt = lineB - leftCnt + 1
	rn.count = rightCnt
	for k := range lineB - leftCnt {
		src := leftCnt + k
		rn.children[k], rn.totalBytes[k], rn.maxWidth[k], rn.hardLines[k], rn.totalVisLines[k] =
			ln.children[src], ln.totalBytes[src], ln.maxWidth[src], ln.hardLines[src], ln.totalVisLines[src]
		ln.children[src], ln.totalBytes[src], ln.maxWidth[src], ln.hardLines[src], ln.totalVisLines[src] = 0, 0, 0, 0, 0
	}
	rn.children[rightCnt-1], rn.totalBytes[rightCnt-1], rn.maxWidth[rightCnt-1], rn.hardLines[rightCnt-1], rn.totalVisLines[rightCnt-1] =
		c2.handle, c2.summary.totalBytes, c2.summary.maxWidth, c2.summary.hardLines, c2.summary.totalVisLines
	ln.count = leftCnt
	return lineSubtree{handle: left.handle, height: left.height, summary: t.internalSummary(left.handle)},
		lineSubtree{handle: rIdx, height: left.height, summary: t.internalSummary(rIdx)}, true
}

func (t *LineTree) joinLeft(left, right lineSubtree) (a, b lineSubtree, two bool) {
	rn := &t.nodes[right.handle]
	firstChild := lineSubtree{
		handle: rn.children[0],
		height: right.height - 1,
		summary: lineSummary{
			totalBytes:    rn.totalBytes[0],
			maxWidth:      rn.maxWidth[0],
			hardLines:     rn.hardLines[0],
			totalVisLines: rn.totalVisLines[0],
		},
	}

	var c1, c2 lineSubtree
	var split bool
	if firstChild.height == left.height {
		c1, c2, split = t.joinSameHeight(left, firstChild)
	} else {
		c1, c2, split = t.joinLeft(left, firstChild)
	}

	rn = &t.nodes[right.handle]
	if !split {
		rn.children[0], rn.totalBytes[0], rn.maxWidth[0], rn.hardLines[0], rn.totalVisLines[0] =
			c1.handle, c1.summary.totalBytes, c1.summary.maxWidth, c1.summary.hardLines, c1.summary.totalVisLines
		return lineSubtree{handle: right.handle, height: right.height, summary: t.internalSummary(right.handle)},
			lineSubtree{}, false
	}
	if rn.count < lineB {
		for k := int(rn.count); k > 1; k-- {
			rn.children[k], rn.totalBytes[k], rn.maxWidth[k], rn.hardLines[k], rn.totalVisLines[k] =
				rn.children[k-1], rn.totalBytes[k-1], rn.maxWidth[k-1], rn.hardLines[k-1], rn.totalVisLines[k-1]
		}
		rn.children[0], rn.totalBytes[0], rn.maxWidth[0], rn.hardLines[0], rn.totalVisLines[0] =
			c1.handle, c1.summary.totalBytes, c1.summary.maxWidth, c1.summary.hardLines, c1.summary.totalVisLines
		rn.children[1], rn.totalBytes[1], rn.maxWidth[1], rn.hardLines[1], rn.totalVisLines[1] =
			c2.handle, c2.summary.totalBytes, c2.summary.maxWidth, c2.summary.hardLines, c2.summary.totalVisLines
		rn.count++
		return lineSubtree{handle: right.handle, height: right.height, summary: t.internalSummary(right.handle)},
			lineSubtree{}, false
	}

	lIdx := t.allocInternal()
	rn = &t.nodes[right.handle]
	ln := &t.nodes[lIdx]
	const leftCnt = lineB / 2
	const rightCnt = lineB - leftCnt + 1
	ln.count = leftCnt
	ln.children[0], ln.totalBytes[0], ln.maxWidth[0], ln.hardLines[0], ln.totalVisLines[0] =
		c1.handle, c1.summary.totalBytes, c1.summary.maxWidth, c1.summary.hardLines, c1.summary.totalVisLines
	ln.children[1], ln.totalBytes[1], ln.maxWidth[1], ln.hardLines[1], ln.totalVisLines[1] =
		c2.handle, c2.summary.totalBytes, c2.summary.maxWidth, c2.summary.hardLines, c2.summary.totalVisLines
	for k := 2; k < leftCnt; k++ {
		src := k - 1
		ln.children[k], ln.totalBytes[k], ln.maxWidth[k], ln.hardLines[k], ln.totalVisLines[k] =
			rn.children[src], rn.totalBytes[src], rn.maxWidth[src], rn.hardLines[src], rn.totalVisLines[src]
	}
	for k := range rightCnt {
		src := (leftCnt - 1) + k
		rn.children[k], rn.totalBytes[k], rn.maxWidth[k], rn.hardLines[k], rn.totalVisLines[k] =
			rn.children[src], rn.totalBytes[src], rn.maxWidth[src], rn.hardLines[src], rn.totalVisLines[src]
	}
	for k := rightCnt; k < lineB; k++ {
		rn.children[k], rn.totalBytes[k], rn.maxWidth[k], rn.hardLines[k], rn.totalVisLines[k] = 0, 0, 0, 0, 0
	}
	rn.count = rightCnt
	return lineSubtree{handle: lIdx, height: right.height, summary: t.internalSummary(lIdx)},
		lineSubtree{handle: right.handle, height: right.height, summary: t.internalSummary(right.handle)}, true
}

// Validate checks all B+Tree structural, balance, and aggregate invariants.
func (t *LineTree) Validate() error {
	if t.rootSummary.hardLines == 0 {
		if t.height != 0 || t.root != 0 || t.rootSummary != (lineSummary{}) {
			return fmt.Errorf("sumtree.LineTree: non-zero fields on empty tree")
		}
		return nil
	}
	got, err := t.validateNode(t.root, t.height, true)
	if err != nil {
		return err
	}
	if got.totalBytes != t.rootSummary.totalBytes || got.hardLines != t.rootSummary.hardLines ||
		got.totalVisLines != t.rootSummary.totalVisLines || math.Float64bits(got.maxWidth) != math.Float64bits(t.rootSummary.maxWidth) {
		return fmt.Errorf("sumtree.LineTree: root summary mismatch: got %+v, root=%+v", got, t.rootSummary)
	}
	return nil
}

func (t *LineTree) validateNode(h uint32, height uint8, isRoot bool) (lineSummary, error) {
	if height == 0 {
		if int(h) >= len(t.leaves) {
			return lineSummary{}, fmt.Errorf("sumtree.LineTree: leaf %d out of range", h)
		}
		l := &t.leaves[h]
		minC := lineLeafMin
		if isRoot {
			minC = 1
		}
		if int(l.count) < minC || int(l.count) > lineLeafCap {
			return lineSummary{}, fmt.Errorf("sumtree.LineTree: leaf %d count %d outside [%d,%d]", h, l.count, minC, lineLeafCap)
		}
		return t.leafSummary(h), nil
	}
	if int(h) >= len(t.nodes) {
		return lineSummary{}, fmt.Errorf("sumtree.LineTree: internal node %d out of range", h)
	}
	n := &t.nodes[h]
	minC := lineMinChild
	if isRoot {
		minC = 2
	}
	if int(n.count) < minC || int(n.count) > lineB {
		return lineSummary{}, fmt.Errorf("sumtree.LineTree: internal node %d count %d outside [%d,%d]", h, n.count, minC, lineB)
	}
	var total lineSummary
	hasW := false
	for i := range int(n.count) {
		cs, err := t.validateNode(n.children[i], height-1, false)
		if err != nil {
			return lineSummary{}, err
		}
		if cs.totalBytes != n.totalBytes[i] || cs.hardLines != n.hardLines[i] ||
			cs.totalVisLines != n.totalVisLines[i] || math.Float64bits(cs.maxWidth) != math.Float64bits(n.maxWidth[i]) {
			return lineSummary{}, fmt.Errorf("sumtree.LineTree: internal %d child %d summary mismatch: got %+v", h, i, cs)
		}
		total.totalBytes += cs.totalBytes
		total.hardLines += cs.hardLines
		total.totalVisLines += cs.totalVisLines
		if !math.IsNaN(cs.maxWidth) && (!hasW || cs.maxWidth > total.maxWidth) {
			total.maxWidth = cs.maxWidth
			hasW = true
		}
	}
	return total, nil
}
