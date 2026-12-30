package sumtree

import "math"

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

func summarizeLineLeaf(entries []LineEntry) lineSummary {
	if len(entries) == 0 {
		return lineSummary{}
	}
	var s lineSummary
	s.hardLines = uint32(len(entries))
	hasW := false
	for i := range entries {
		e := entries[i]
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

func summarizeLineInternal(summaries []lineSummary) lineSummary {
	if len(summaries) == 0 {
		return lineSummary{}
	}
	var s lineSummary
	hasW := false
	for i := range summaries {
		c := summaries[i]
		s.totalBytes += c.totalBytes
		s.hardLines += c.hardLines
		s.totalVisLines += c.totalVisLines
		if !math.IsNaN(c.maxWidth) {
			if !hasW || c.maxWidth > s.maxWidth {
				s.maxWidth = c.maxWidth
				hasW = true
			}
		}
	}
	return s
}

func (lineSummary) fromItems(entries []LineEntry) lineSummary {
	return summarizeLineLeaf(entries)
}

func (lineSummary) fromSummaries(sums []lineSummary) lineSummary {
	return summarizeLineInternal(sums)
}

func (a lineSummary) equal(b lineSummary) bool {
	return a.totalBytes == b.totalBytes &&
		a.hardLines == b.hardLines &&
		a.totalVisLines == b.totalVisLines &&
		math.Float64bits(a.maxWidth) == math.Float64bits(b.maxWidth)
}

type lineLeaf = btreeLeaf[LineEntry]
type lineInternal = btreeInternal[lineSummary]
type lineSubtree = btreeSubtree[lineSummary]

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
	btree[LineEntry, lineSummary]
}

// Reset clears the tree to zero hard lines while retaining backing capacity.
func (t *LineTree) Reset() {
	t.resetArena()
}

// HardLineCount returns the number of hard lines stored in the tree.
func (t *LineTree) HardLineCount() int { return int(t.rootSummary.hardLines) }

// VisLineCount returns the total number of visual lines across all hard lines.
func (t *LineTree) VisLineCount() int { return int(t.rootSummary.totalVisLines) }

// TotalBytes returns the sum of ByteLen across all hard lines.
func (t *LineTree) TotalBytes() int { return int(t.rootSummary.totalBytes) }

// MaxWidth returns the maximum MaxWidth across all hard lines (0 when empty).
func (t *LineTree) MaxWidth() float64 {
	if !t.hasRoot {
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
	var path [btreeMaxDepth]btreePathStep
	depth := 0
	rem := uint32(hardIdx)
	h := t.root
	for lvl := t.height; lvl > 0; lvl-- {
		n := &t.nodes[h]
		cnt := int(n.count)
		j := 0
		for j < cnt-1 && rem >= n.summaries[j].hardLines {
			rem -= n.summaries[j].hardLines
			j++
		}
		path[depth] = btreePathStep{nodeIdx: h, childIdx: uint8(j)}
		depth++
		h = n.children[j]
	}
	l := &t.leaves[h]
	l.items[rem] = e
	s := summarizeLineLeaf(l.items[:l.count])
	for d := depth - 1; d >= 0; d-- {
		step := path[d]
		n := &t.nodes[step.nodeIdx]
		n.summaries[step.childIdx] = s
		s = summarizeLineInternal(n.summaries[:n.count])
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
		for j < cnt-1 && rem >= n.summaries[j].hardLines {
			s := n.summaries[j]
			rem -= s.hardLines
			accBytes += s.totalBytes
			accVis += s.totalVisLines
			j++
		}
		h = n.children[j]
	}
	l := &t.leaves[h]
	for i := range int(rem) {
		accBytes += uint64(l.items[i].ByteLen)
		accVis += l.items[i].VisLines
	}
	return l.items[rem], int(accBytes), int(accVis), true
}

// HardLineForByte returns the last hard line whose starting byte offset is
// <= byteOff (clamping negative offsets to hard line 0), along with its
// byteStart, visStart, and entry. Returns hardIdx == -1 if the tree is empty.
func (t *LineTree) HardLineForByte(byteOff int) (hardIdx int, byteStart int, visStart int, entry LineEntry) {
	if !t.hasRoot {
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
		for j+1 < cnt && accBytes+n.summaries[j].totalBytes <= target {
			s := n.summaries[j]
			accBytes += s.totalBytes
			accHard += s.hardLines
			accVis += s.totalVisLines
			j++
		}
		h = n.children[j]
	}
	l := &t.leaves[h]
	cnt := int(l.count)
	slot := 0
	for slot+1 < cnt && accBytes+uint64(l.items[slot].ByteLen) <= target {
		accBytes += uint64(l.items[slot].ByteLen)
		accVis += l.items[slot].VisLines
		accHard++
		slot++
	}
	return int(accHard), int(accBytes), int(accVis), l.items[slot]
}

// HardLineForVisLine returns the last hard line whose starting visual line
// index is <= visIdx (clamping negative indices to hard line 0), along with
// its byteStart, visStart, and entry. Returns hardIdx == -1 if the tree is empty.
func (t *LineTree) HardLineForVisLine(visIdx int) (hardIdx int, byteStart int, visStart int, entry LineEntry) {
	if !t.hasRoot {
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
		for j+1 < cnt && accVis+n.summaries[j].totalVisLines <= target {
			s := n.summaries[j]
			accBytes += s.totalBytes
			accHard += s.hardLines
			accVis += s.totalVisLines
			j++
		}
		h = n.children[j]
	}
	l := &t.leaves[h]
	cnt := int(l.count)
	slot := 0
	for slot+1 < cnt && accVis+l.items[slot].VisLines <= target {
		accBytes += uint64(l.items[slot].ByteLen)
		accVis += l.items[slot].VisLines
		accHard++
		slot++
	}
	return int(accHard), int(accBytes), int(accVis), l.items[slot]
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
			t.setRoot(t.buildFromSlice(ins))
		}
		return
	}

	root := t.rootSubtree()
	left, rest := t.splitSubtree(root, uint32(hardIdx))
	mid, right := t.splitSubtree(rest, uint32(delCount))
	t.freeSubtree(mid)

	var insST lineSubtree
	if len(ins) > 0 {
		insST = t.buildFromSlice(ins)
	}
	t.setRoot(t.joinRaw(t.joinRaw(left, insST), right))
}

func (t *LineTree) splitSubtree(st lineSubtree, pos uint32) (left, right lineSubtree) {
	if !st.valid || pos == 0 {
		return lineSubtree{}, st
	}
	if pos >= st.summary.hardLines {
		return st, lineSubtree{}
	}
	if st.height == 0 {
		return t.splitLeafAt(st.handle, int(pos))
	}

	node := t.nodes[st.handle]
	t.freeInternalNode(st.handle)
	childH := st.height - 1

	rem := pos
	j := 0
	for j < int(node.count)-1 && rem >= node.summaries[j].hardLines {
		rem -= node.summaries[j].hardLines
		j++
	}

	midL, midR := t.splitSubtree(childSubtree(&node, j, childH), rem)
	leftPart := t.sliceInternal(&node, 0, j, st.height)
	rightPart := t.sliceInternal(&node, j+1, int(node.count), st.height)
	return t.joinRaw(leftPart, midL), t.joinRaw(midR, rightPart)
}

// Validate checks all B+Tree structural, balance, and aggregate invariants.
func (t *LineTree) Validate() error {
	return t.validate("LineTree", nil)
}
