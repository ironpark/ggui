package sumtree

import (
	"fmt"
	"math"
	"math/bits"
)

const (
	extentB        = 16
	extentMinChild = 8
	extentLeafCap  = 32
	extentLeafMin  = 16
	extentMaxDepth = 16 // 8^16 > 2^48 leaves

	// leafDenseBit tags leaf handles:
	//   bit 31 == 0 => inline RLE unmeasured, unmarked leaf of length (handle &^ leafDenseBit) in [1, extentMaxRLE].
	//   bit 31 == 1 => index into ExtentTree.leaves at (handle &^ leafDenseBit).
	leafDenseBit uint32 = 1 << 31
	extentMaxRLE uint32 = leafDenseBit - 1
)

func isDenseLeaf(h uint32) bool       { return h&leafDenseBit != 0 }
func denseLeafIdx(h uint32) uint32    { return h &^ leafDenseBit }
func makeDenseHandle(i uint32) uint32 { return i | leafDenseBit }
func rleLeafCount(h uint32) uint32    { return h }

// extentInternal is a pointer-free 16-way internal B+Tree node.
// All fields are scalar values so []extentInternal lives in GC noscan memory.
type extentInternal struct {
	sums     [extentB]float64
	items    [extentB]uint32
	measured [extentB]uint32
	markers  [extentB]uint32
	children [extentB]uint32
	count    uint8
	_        [7]byte
}

// extentLeaf is a pointer-free dense 32-slot leaf storing measured row sizes
// and boolean marker bits.
type extentLeaf struct {
	sizes      [extentLeafCap]float64
	hasMask    uint32
	markerMask uint32
	count      uint8
	_          [7]byte
}

type extentSummary struct {
	sum      float64
	items    uint32
	measured uint32
	markers  uint32
}

type extentSubtree struct {
	handle  uint32
	height  uint8
	summary extentSummary
}

type extentPathStep struct {
	nodeIdx  uint32
	childIdx uint8
	itemBase uint32
}

// ExtentTree is a sparse run-length-encoded variable-height prefix-sum and
// marker B+Tree over indices [0, Len()).
//
// Unmeasured, unmarked rows are encoded inline inside leaf handles with zero
// leaf-arena storage: 1,000,000 unmeasured rows occupy less than 1 KB of RAM.
// Measuring or marking a row materializes a 32-slot pointer-free dense leaf
// around it; clearing all measurements and markers in a dense leaf coalesces
// it back into an inline RLE run and returns the dense leaf to the free list.
//
// Estimate and gap are folded analytically during queries so [SetEstimateGap]
// is O(1). Parent sums are recomputed fresh from their children on every edit
// so repeated [MeasureAt] updates accumulate zero floating-point drift.
//
// The zero ExtentTree is an empty tree ready for use.
type ExtentTree struct {
	nodes        []extentInternal
	leaves       []extentLeaf
	root         uint32
	rootItems    uint32
	rootMeas     uint32
	rootMarkers  uint32
	rootSum      float64
	estimate     float64
	gap          float64
	freeInternal uint32 // 1-based head of intrusive free list in nodes[idx].items[0]
	freeLeaf     uint32 // 1-based head of intrusive free list in leaves[idx].hasMask
	height       uint8
}

func (t *ExtentTree) allocInternal() uint32 {
	if t.freeInternal != 0 {
		idx := t.freeInternal - 1
		t.freeInternal = t.nodes[idx].items[0]
		t.nodes[idx] = extentInternal{}
		return idx
	}
	idx := uint32(len(t.nodes))
	t.nodes = append(t.nodes, extentInternal{})
	return idx
}

func (t *ExtentTree) freeInternalNode(idx uint32) {
	t.nodes[idx].count = 0
	t.nodes[idx].items[0] = t.freeInternal
	t.freeInternal = idx + 1
}

func (t *ExtentTree) allocLeaf() uint32 {
	if t.freeLeaf != 0 {
		idx := t.freeLeaf - 1
		t.freeLeaf = t.leaves[idx].hasMask
		t.leaves[idx] = extentLeaf{}
		return idx
	}
	idx := uint32(len(t.leaves))
	t.leaves = append(t.leaves, extentLeaf{})
	return idx
}

func (t *ExtentTree) freeLeafNode(idx uint32) {
	t.leaves[idx].count = 0
	t.leaves[idx].hasMask = t.freeLeaf
	t.freeLeaf = idx + 1
}

func (t *ExtentTree) leafSummary(h uint32) extentSummary {
	if !isDenseLeaf(h) {
		return extentSummary{items: rleLeafCount(h)}
	}
	l := &t.leaves[denseLeafIdx(h)]
	var sum float64
	m := l.hasMask
	for m != 0 {
		bit := bits.TrailingZeros32(m)
		sum += l.sizes[bit]
		m &= m - 1
	}
	return extentSummary{
		sum:      sum,
		items:    uint32(l.count),
		measured: uint32(bits.OnesCount32(l.hasMask)),
		markers:  uint32(bits.OnesCount32(l.markerMask)),
	}
}

func (t *ExtentTree) internalSummary(idx uint32) extentSummary {
	n := &t.nodes[idx]
	var s extentSummary
	for i := range int(n.count) {
		s.sum += n.sums[i]
		s.items += n.items[i]
		s.measured += n.measured[i]
		s.markers += n.markers[i]
	}
	return s
}

func (t *ExtentTree) setRoot(st extentSubtree) {
	if st.summary.items == 0 {
		t.root = 0
		t.height = 0
		t.rootItems = 0
		t.rootMeas = 0
		t.rootMarkers = 0
		t.rootSum = 0
		return
	}
	t.root = st.handle
	t.height = st.height
	t.rootItems = st.summary.items
	t.rootMeas = st.summary.measured
	t.rootMarkers = st.summary.markers
	t.rootSum = st.summary.sum
}

func (t *ExtentTree) rootSubtree() extentSubtree {
	return extentSubtree{
		handle: t.root,
		height: t.height,
		summary: extentSummary{
			sum:      t.rootSum,
			items:    t.rootItems,
			measured: t.rootMeas,
			markers:  t.rootMarkers,
		},
	}
}

// Reset clears the tree to n unmeasured, unmarked rows with the given estimate
// and gap, reusing existing arena capacity. Negative n is clamped to 0.
func (t *ExtentTree) Reset(n int, estimate, gap float64) {
	t.nodes = t.nodes[:0]
	t.leaves = t.leaves[:0]
	t.freeInternal = 0
	t.freeLeaf = 0
	t.estimate = estimate
	t.gap = gap
	if n <= 0 {
		t.setRoot(extentSubtree{})
		return
	}
	t.setRoot(t.makeRLETree(n))
}

// SetEstimateGap updates the unmeasured-row estimate and inter-row gap in O(1).
func (t *ExtentTree) SetEstimateGap(estimate, gap float64) {
	t.estimate = estimate
	t.gap = gap
}

// Len returns the total number of rows in the tree.
func (t *ExtentTree) Len() int { return int(t.rootItems) }

// MeasuredCount returns the number of rows with an explicit measured extent.
func (t *ExtentTree) MeasuredCount() int { return int(t.rootMeas) }

// MarkerCount returns the number of rows currently marked.
func (t *ExtentTree) MarkerCount() int { return int(t.rootMarkers) }

// Total returns the total extent of all rows without the gap after the last
// row, clamped to at least 0. Returns 0 for an empty tree.
func (t *ExtentTree) Total() float64 {
	if t.rootItems == 0 {
		return 0
	}
	end := t.rootSum + float64(t.rootItems-t.rootMeas)*t.estimate + float64(t.rootItems)*t.gap
	return max(end-t.gap, 0)
}

// Start returns where row i begins, or at i == Len() the end of the last row
// plus its trailing gap. Returns (0, false) if i is outside [0, Len()].
func (t *ExtentTree) Start(i int) (float64, bool) {
	if i < 0 || i > int(t.rootItems) {
		return 0, false
	}
	if i == 0 {
		return 0, true
	}
	if i == int(t.rootItems) {
		return t.rootSum + float64(t.rootItems-t.rootMeas)*t.estimate + float64(t.rootItems)*t.gap, true
	}

	rem := uint32(i)
	var accItems, accMeas uint32
	var accSum float64
	h := t.root
	for lvl := t.height; lvl > 0; lvl-- {
		n := &t.nodes[h]
		cnt := int(n.count)
		j := 0
		for j < cnt-1 && rem >= n.items[j] {
			rem -= n.items[j]
			accItems += n.items[j]
			accMeas += n.measured[j]
			accSum += n.sums[j]
			j++
		}
		h = n.children[j]
	}

	if !isDenseLeaf(h) {
		accItems += rem
	} else {
		l := &t.leaves[denseLeafIdx(h)]
		accItems += rem
		if rem > 0 {
			m := l.hasMask & ((uint32(1) << rem) - 1)
			accMeas += uint32(bits.OnesCount32(m))
			for m != 0 {
				bit := bits.TrailingZeros32(m)
				accSum += l.sizes[bit]
				m &= m - 1
			}
		}
	}
	return accSum + float64(accItems-accMeas)*t.estimate + float64(accItems)*t.gap, true
}

// RowAt returns the first row whose end (including its trailing gap) exceeds v,
// or Len() if all rows end at or before v (or if v is NaN). Returns 0 for an
// empty tree or negative v.
func (t *ExtentTree) RowAt(v float64) int {
	if t.rootItems == 0 {
		return 0
	}
	if math.IsNaN(v) {
		return int(t.rootItems)
	}
	if v < 0 {
		return 0
	}
	est, gap := t.estimate, t.gap
	rootEnd := t.rootSum + float64(t.rootItems-t.rootMeas)*est + float64(t.rootItems)*gap
	if rootEnd <= v {
		return int(t.rootItems)
	}

	var accItems, accMeas uint32
	var accSum float64
	h := t.root
	for lvl := t.height; lvl > 0; lvl-- {
		n := &t.nodes[h]
		cnt := int(n.count)
		j := 0
		for j < cnt-1 {
			nextItems := accItems + n.items[j]
			nextMeas := accMeas + n.measured[j]
			nextSum := accSum + n.sums[j]
			if nextSum+float64(nextItems-nextMeas)*est+float64(nextItems)*gap <= v {
				accItems = nextItems
				accMeas = nextMeas
				accSum = nextSum
				j++
			} else {
				break
			}
		}
		h = n.children[j]
	}

	if !isDenseLeaf(h) {
		cnt := rleLeafCount(h)
		if cnt <= 1 {
			return int(accItems)
		}
		eval := func(k uint32) float64 {
			ni := accItems + k
			return accSum + float64(ni-accMeas)*est + float64(ni)*gap
		}
		pitch := est + gap
		if pitch > 0 {
			base := eval(0)
			if v < base {
				return int(accItems)
			}
			f := math.Floor((v - base) / pitch)
			var k uint32
			if f >= float64(cnt-1) {
				k = cnt - 1
			} else if f > 0 {
				k = uint32(f)
			}
			if eval(k) <= v && (k == cnt-1 || eval(k+1) > v) {
				return int(accItems + k)
			}
			if k+1 < cnt && eval(k+1) <= v && (k+1 == cnt-1 || eval(k+2) > v) {
				return int(accItems + k + 1)
			}
			if k > 0 && eval(k) > v && eval(k-1) <= v {
				return int(accItems + k - 1)
			}
		}
		// Exact fallback binary search for the largest k in [0, cnt-1] with eval(k) <= v.
		lo, hi := uint32(0), cnt-1
		for lo < hi {
			mid := lo + (hi-lo+1)/2
			if eval(mid) <= v {
				lo = mid
			} else {
				hi = mid - 1
			}
		}
		return int(accItems + lo)
	}

	l := &t.leaves[denseLeafIdx(h)]
	lastSlot := int(l.count) - 1
	mask := l.hasMask
	for slot := range lastSlot {
		nextItems := accItems + 1
		nextMeas := accMeas
		nextSum := accSum
		if mask&(uint32(1)<<slot) != 0 {
			nextMeas++
			nextSum += l.sizes[slot]
		}
		if nextSum+float64(nextItems-nextMeas)*est+float64(nextItems)*gap <= v {
			accItems = nextItems
			accMeas = nextMeas
			accSum = nextSum
		} else {
			break
		}
	}
	return int(accItems)
}

// MeasuredAt returns the explicitly measured extent of row i and true, or
// (0, false) if row i is unmeasured or out of range.
func (t *ExtentTree) MeasuredAt(i int) (float64, bool) {
	if i < 0 || i >= int(t.rootItems) {
		return 0, false
	}
	h, slot := t.findLeaf(uint32(i))
	if !isDenseLeaf(h) {
		return 0, false
	}
	l := &t.leaves[denseLeafIdx(h)]
	if l.hasMask&(uint32(1)<<slot) == 0 {
		return 0, false
	}
	return l.sizes[slot], true
}

// SizeAt returns the effective extent of row i (its measured extent if
// measured, otherwise the current estimate). Returns 0 if i is out of range.
func (t *ExtentTree) SizeAt(i int) float64 {
	if i < 0 || i >= int(t.rootItems) {
		return 0
	}
	if sz, ok := t.MeasuredAt(i); ok {
		return sz
	}
	return t.estimate
}

// HasMarker reports whether row i is marked. Returns false if i is out of range.
func (t *ExtentTree) HasMarker(i int) bool {
	if i < 0 || i >= int(t.rootItems) || t.rootMarkers == 0 {
		return false
	}
	h, slot := t.findLeaf(uint32(i))
	if !isDenseLeaf(h) {
		return false
	}
	l := &t.leaves[denseLeafIdx(h)]
	return l.markerMask&(uint32(1)<<slot) != 0
}

func (t *ExtentTree) findLeaf(idx uint32) (leafHandle uint32, localIdx uint32) {
	rem := idx
	h := t.root
	for lvl := t.height; lvl > 0; lvl-- {
		n := &t.nodes[h]
		cnt := int(n.count)
		j := 0
		for j < cnt-1 && rem >= n.items[j] {
			rem -= n.items[j]
			j++
		}
		h = n.children[j]
	}
	return h, rem
}

func (t *ExtentTree) descendPath(idx uint32, path *[extentMaxDepth]extentPathStep) (leafHandle uint32, localIdx uint32, depth int) {
	rem := idx
	var base uint32
	h := t.root
	for lvl := t.height; lvl > 0; lvl-- {
		n := &t.nodes[h]
		cnt := int(n.count)
		j := 0
		for j < cnt-1 && rem >= n.items[j] {
			rem -= n.items[j]
			base += n.items[j]
			j++
		}
		path[depth] = extentPathStep{nodeIdx: h, childIdx: uint8(j), itemBase: base}
		depth++
		h = n.children[j]
	}
	return h, rem, depth
}

func (t *ExtentTree) updatePathSummaries(path *[extentMaxDepth]extentPathStep, depth int, childSum extentSummary) {
	s := childSum
	for d := depth - 1; d >= 0; d-- {
		step := path[d]
		n := &t.nodes[step.nodeIdx]
		j := int(step.childIdx)
		n.sums[j] = s.sum
		n.items[j] = s.items
		n.measured[j] = s.measured
		n.markers[j] = s.markers
		s = t.internalSummary(step.nodeIdx)
	}
	t.rootSum = s.sum
	t.rootItems = s.items
	t.rootMeas = s.measured
	t.rootMarkers = s.markers
}

// MeasureAt records size as the measured extent of row i and reports whether
// row i's effective extent changed (comparing against its prior measured size,
// or the current estimate if previously unmeasured). Returns false if i is out
// of range.
func (t *ExtentTree) MeasureAt(i int, size float64) (changed bool) {
	if i < 0 || i >= int(t.rootItems) {
		return false
	}
	var path [extentMaxDepth]extentPathStep
	h, local, depth := t.descendPath(uint32(i), &path)
	if isDenseLeaf(h) {
		l := &t.leaves[denseLeafIdx(h)]
		bit := uint32(1) << local
		if l.hasMask&bit != 0 {
			if l.sizes[local] == size {
				return false
			}
			l.sizes[local] = size
			changed = true
		} else {
			l.hasMask |= bit
			l.sizes[local] = size
			changed = size != t.estimate
		}
		t.updatePathSummaries(&path, depth, t.leafSummary(h))
		return changed
	}

	// Materialize a dense window from the RLE leaf.
	changed = size != t.estimate
	t.materializeRLE(&path, depth, h, local, true, size, false)
	return changed
}

// ClearMeasureAt clears any recorded measurement for row i so it reverts to
// the current estimate, and reports whether row i's effective extent changed.
// Returns false if i is out of range or already unmeasured.
func (t *ExtentTree) ClearMeasureAt(i int) (changed bool) {
	if i < 0 || i >= int(t.rootItems) || t.rootMeas == 0 {
		return false
	}
	var path [extentMaxDepth]extentPathStep
	h, local, depth := t.descendPath(uint32(i), &path)
	if !isDenseLeaf(h) {
		return false
	}
	lIdx := denseLeafIdx(h)
	l := &t.leaves[lIdx]
	bit := uint32(1) << local
	if l.hasMask&bit == 0 {
		return false
	}
	oldSize := l.sizes[local]
	l.hasMask &^= bit
	l.sizes[local] = 0
	changed = oldSize != t.estimate
	if l.hasMask == 0 && l.markerMask == 0 {
		t.collapseDenseLeaf(&path, depth, lIdx, uint32(l.count))
	} else {
		t.updatePathSummaries(&path, depth, t.leafSummary(h))
	}
	return changed
}

// SetMarker sets or clears the marker bit on row i. Out-of-range indices are ignored.
func (t *ExtentTree) SetMarker(i int, on bool) {
	if i < 0 || i >= int(t.rootItems) {
		return
	}
	var path [extentMaxDepth]extentPathStep
	h, local, depth := t.descendPath(uint32(i), &path)
	if !on {
		if !isDenseLeaf(h) {
			return
		}
		lIdx := denseLeafIdx(h)
		l := &t.leaves[lIdx]
		bit := uint32(1) << local
		if l.markerMask&bit == 0 {
			return
		}
		l.markerMask &^= bit
		if l.hasMask == 0 && l.markerMask == 0 {
			t.collapseDenseLeaf(&path, depth, lIdx, uint32(l.count))
		} else {
			t.updatePathSummaries(&path, depth, t.leafSummary(h))
		}
		return
	}

	if isDenseLeaf(h) {
		l := &t.leaves[denseLeafIdx(h)]
		bit := uint32(1) << local
		if l.markerMask&bit != 0 {
			return
		}
		l.markerMask |= bit
		t.updatePathSummaries(&path, depth, t.leafSummary(h))
		return
	}

	t.materializeRLE(&path, depth, h, local, false, 0, true)
}

// materializeRLE replaces an RLE leaf handle h at path[depth-1] with 1..3
// leaves containing a materialized dense leaf for local index pos, setting
// either a measurement or a marker on pos.
func (t *ExtentTree) materializeRLE(path *[extentMaxDepth]extentPathStep, depth int, h uint32, pos uint32, setMeasure bool, size float64, setMarker bool) {
	total := rleLeafCount(h)
	var rep [3]uint32
	var repSum [3]extentSummary
	var repCnt int

	lIdx := t.allocLeaf()
	l := &t.leaves[lIdx]

	if total <= extentLeafCap {
		l.count = uint8(total)
		slot := pos
		if setMeasure {
			l.hasMask = uint32(1) << slot
			l.sizes[slot] = size
		}
		if setMarker {
			l.markerMask = uint32(1) << slot
		}
		dh := makeDenseHandle(lIdx)
		rep[0] = dh
		repSum[0] = t.leafSummary(dh)
		repCnt = 1
	} else {
		winStart := (pos / extentLeafCap) * extentLeafCap
		if winStart+extentLeafCap > total {
			winStart = total - extentLeafCap
		}
		winEnd := winStart + extentLeafCap
		slot := pos - winStart
		l.count = extentLeafCap
		if setMeasure {
			l.hasMask = uint32(1) << slot
			l.sizes[slot] = size
		}
		if setMarker {
			l.markerMask = uint32(1) << slot
		}
		dh := makeDenseHandle(lIdx)
		if winStart > 0 {
			rep[repCnt] = winStart
			repSum[repCnt] = extentSummary{items: winStart}
			repCnt++
		}
		rep[repCnt] = dh
		repSum[repCnt] = t.leafSummary(dh)
		repCnt++
		if winEnd < total {
			rightLen := total - winEnd
			rep[repCnt] = rightLen
			repSum[repCnt] = extentSummary{items: rightLen}
			repCnt++
		}
	}

	if depth == 0 {
		if repCnt == 1 {
			t.root = rep[0]
			t.height = 0
			t.rootSum = repSum[0].sum
			t.rootItems = repSum[0].items
			t.rootMeas = repSum[0].measured
			t.rootMarkers = repSum[0].markers
			return
		}
		rootIdx := t.allocInternal()
		rn := &t.nodes[rootIdx]
		rn.count = uint8(repCnt)
		for i := range repCnt {
			rn.children[i] = rep[i]
			rn.sums[i] = repSum[i].sum
			rn.items[i] = repSum[i].items
			rn.measured[i] = repSum[i].measured
			rn.markers[i] = repSum[i].markers
		}
		s := t.internalSummary(rootIdx)
		t.setRoot(extentSubtree{handle: rootIdx, height: 1, summary: s})
		return
	}

	t.replaceChildWithMany(path, depth, rep[:repCnt], repSum[:repCnt])
}

// replaceChildWithMany replaces path[depth-1].childIdx with rep[0..len(rep)-1]
// (1 <= len(rep) <= 3), splitting internal nodes upward if capacity is exceeded.
func (t *ExtentTree) replaceChildWithMany(path *[extentMaxDepth]extentPathStep, depth int, rep []uint32, repSum []extentSummary) {
	curRep := [3]uint32{}
	curSum := [3]extentSummary{}
	curCnt := len(rep)
	copy(curRep[:], rep)
	copy(curSum[:], repSum)

	for d := depth - 1; d >= 0; d-- {
		step := path[d]
		pIdx := step.nodeIdx
		j := int(step.childIdx)
		p := &t.nodes[pIdx]
		oldCnt := int(p.count)
		newCnt := oldCnt - 1 + curCnt

		if newCnt <= extentB {
			shift := curCnt - 1
			if shift > 0 {
				for k := oldCnt - 1; k > j; k-- {
					p.children[k+shift] = p.children[k]
					p.sums[k+shift] = p.sums[k]
					p.items[k+shift] = p.items[k]
					p.measured[k+shift] = p.measured[k]
					p.markers[k+shift] = p.markers[k]
				}
			}
			for m := range curCnt {
				p.children[j+m] = curRep[m]
				p.sums[j+m] = curSum[m].sum
				p.items[j+m] = curSum[m].items
				p.measured[j+m] = curSum[m].measured
				p.markers[j+m] = curSum[m].markers
			}
			p.count = uint8(newCnt)
			t.updatePathSummaries(path, d, t.internalSummary(pIdx))
			return
		}

		// Overflow (17 or 18 children): assemble into stack scratch and split evenly.
		var ch [extentB + 2]uint32
		var sm [extentB + 2]float64
		var it [extentB + 2]uint32
		var ms [extentB + 2]uint32
		var mk [extentB + 2]uint32
		pos := 0
		for k := range j {
			ch[pos] = p.children[k]
			sm[pos] = p.sums[k]
			it[pos] = p.items[k]
			ms[pos] = p.measured[k]
			mk[pos] = p.markers[k]
			pos++
		}
		for m := range curCnt {
			ch[pos] = curRep[m]
			sm[pos] = curSum[m].sum
			it[pos] = curSum[m].items
			ms[pos] = curSum[m].measured
			mk[pos] = curSum[m].markers
			pos++
		}
		for k := j + 1; k < oldCnt; k++ {
			ch[pos] = p.children[k]
			sm[pos] = p.sums[k]
			it[pos] = p.items[k]
			ms[pos] = p.measured[k]
			mk[pos] = p.markers[k]
			pos++
		}

		leftCnt := newCnt / 2
		rightCnt := newCnt - leftCnt
		rightIdx := t.allocInternal()
		// Re-fetch p after allocInternal in case t.nodes reallocated.
		p = &t.nodes[pIdx]
		rn := &t.nodes[rightIdx]
		*p = extentInternal{count: uint8(leftCnt)}
		for k := range leftCnt {
			p.children[k] = ch[k]
			p.sums[k] = sm[k]
			p.items[k] = it[k]
			p.measured[k] = ms[k]
			p.markers[k] = mk[k]
		}
		rn.count = uint8(rightCnt)
		for k := range rightCnt {
			rn.children[k] = ch[leftCnt+k]
			rn.sums[k] = sm[leftCnt+k]
			rn.items[k] = it[leftCnt+k]
			rn.measured[k] = ms[leftCnt+k]
			rn.markers[k] = mk[leftCnt+k]
		}

		curRep[0] = pIdx
		curSum[0] = t.internalSummary(pIdx)
		curRep[1] = rightIdx
		curSum[1] = t.internalSummary(rightIdx)
		curCnt = 2
	}

	// Root split: allocate new root internal node.
	newRootIdx := t.allocInternal()
	nr := &t.nodes[newRootIdx]
	nr.count = 2
	for i := range 2 {
		nr.children[i] = curRep[i]
		nr.sums[i] = curSum[i].sum
		nr.items[i] = curSum[i].items
		nr.measured[i] = curSum[i].measured
		nr.markers[i] = curSum[i].markers
	}
	t.setRoot(extentSubtree{
		handle:  newRootIdx,
		height:  t.height + 1,
		summary: t.internalSummary(newRootIdx),
	})
}

// collapseDenseLeaf converts an empty (unmeasured, unmarked) dense leaf back
// into an inline RLE handle, coalescing with adjacent RLE siblings in its
// parent and fixing any internal underflow.
func (t *ExtentTree) collapseDenseLeaf(path *[extentMaxDepth]extentPathStep, depth int, lIdx uint32, count uint32) {
	t.freeLeafNode(lIdx)
	if depth == 0 {
		t.setRoot(extentSubtree{
			handle:  count,
			height:  0,
			summary: extentSummary{items: count},
		})
		return
	}

	step := path[depth-1]
	pIdx := step.nodeIdx
	j := int(step.childIdx)
	p := &t.nodes[pIdx]
	p.children[j] = count
	p.sums[j] = 0
	p.items[j] = count
	p.measured[j] = 0
	p.markers[j] = 0

	// Coalesce with right RLE sibling if possible.
	if j+1 < int(p.count) && !isDenseLeaf(p.children[j+1]) {
		combined := uint64(p.items[j]) + uint64(p.items[j+1])
		if combined <= uint64(extentMaxRLE) {
			p.children[j] = uint32(combined)
			p.items[j] = uint32(combined)
			removeInternalSlot(p, j+1)
		}
	}
	// Coalesce with left RLE sibling if possible.
	if j > 0 && !isDenseLeaf(p.children[j-1]) {
		combined := uint64(p.items[j-1]) + uint64(p.items[j])
		if combined <= uint64(extentMaxRLE) {
			p.children[j-1] = uint32(combined)
			p.items[j-1] = uint32(combined)
			removeInternalSlot(p, j)
		}
	}

	t.fixUnderflowUpward(path, depth-1)
}

func removeInternalSlot(n *extentInternal, idx int) {
	last := int(n.count) - 1
	for k := idx; k < last; k++ {
		n.children[k] = n.children[k+1]
		n.sums[k] = n.sums[k+1]
		n.items[k] = n.items[k+1]
		n.measured[k] = n.measured[k+1]
		n.markers[k] = n.markers[k+1]
	}
	n.children[last] = 0
	n.sums[last] = 0
	n.items[last] = 0
	n.measured[last] = 0
	n.markers[last] = 0
	n.count--
}

func (t *ExtentTree) fixUnderflowUpward(path *[extentMaxDepth]extentPathStep, startLevel int) {
	for d := startLevel; d >= 0; d-- {
		nIdx := path[d].nodeIdx
		n := &t.nodes[nIdx]
		if d == 0 {
			// Root node.
			if n.count == 1 {
				onlyChild := n.children[0]
				onlySum := extentSummary{
					sum:      n.sums[0],
					items:    n.items[0],
					measured: n.measured[0],
					markers:  n.markers[0],
				}
				t.freeInternalNode(nIdx)
				t.setRoot(extentSubtree{
					handle:  onlyChild,
					height:  t.height - 1,
					summary: onlySum,
				})
				return
			}
			s := t.internalSummary(nIdx)
			t.rootSum = s.sum
			t.rootItems = s.items
			t.rootMeas = s.measured
			t.rootMarkers = s.markers
			return
		}

		if n.count >= extentMinChild {
			t.updatePathSummaries(path, d, t.internalSummary(nIdx))
			return
		}

		// Non-root underflow: redistribute with or merge into an adjacent sibling.
		pIdx := path[d-1].nodeIdx
		j := int(path[d-1].childIdx)
		p := &t.nodes[pIdx]

		// Choose left sibling when available, else right sibling.
		var leftIdx, rightIdx uint32
		var leftPos int
		if j > 0 {
			leftIdx = p.children[j-1]
			rightIdx = nIdx
			leftPos = j - 1
		} else {
			leftIdx = nIdx
			rightIdx = p.children[j+1]
			leftPos = j
		}
		left := &t.nodes[leftIdx]
		right := &t.nodes[rightIdx]
		lc, rc := int(left.count), int(right.count)
		total := lc + rc

		if total <= extentB {
			for k := range rc {
				left.children[lc+k] = right.children[k]
				left.sums[lc+k] = right.sums[k]
				left.items[lc+k] = right.items[k]
				left.measured[lc+k] = right.measured[k]
				left.markers[lc+k] = right.markers[k]
			}
			left.count = uint8(total)
			t.freeInternalNode(rightIdx)
			ls := t.internalSummary(leftIdx)
			p.sums[leftPos], p.items[leftPos], p.measured[leftPos], p.markers[leftPos] = ls.sum, ls.items, ls.measured, ls.markers
			removeInternalSlot(p, leftPos+1)
			continue
		}

		// Redistribute evenly so both siblings satisfy >= extentMinChild.
		var ch [extentB * 2]uint32
		var sm [extentB * 2]float64
		var it [extentB * 2]uint32
		var ms [extentB * 2]uint32
		var mk [extentB * 2]uint32
		for k := range lc {
			ch[k], sm[k], it[k], ms[k], mk[k] = left.children[k], left.sums[k], left.items[k], left.measured[k], left.markers[k]
		}
		for k := range rc {
			ch[lc+k], sm[lc+k], it[lc+k], ms[lc+k], mk[lc+k] = right.children[k], right.sums[k], right.items[k], right.measured[k], right.markers[k]
		}
		newL := total / 2
		newR := total - newL
		*left = extentInternal{count: uint8(newL)}
		for k := range newL {
			left.children[k], left.sums[k], left.items[k], left.measured[k], left.markers[k] = ch[k], sm[k], it[k], ms[k], mk[k]
		}
		*right = extentInternal{count: uint8(newR)}
		for k := range newR {
			right.children[k], right.sums[k], right.items[k], right.measured[k], right.markers[k] = ch[newL+k], sm[newL+k], it[newL+k], ms[newL+k], mk[newL+k]
		}
		ls := t.internalSummary(leftIdx)
		p.sums[leftPos], p.items[leftPos], p.measured[leftPos], p.markers[leftPos] = ls.sum, ls.items, ls.measured, ls.markers
		rs := t.internalSummary(rightIdx)
		p.sums[leftPos+1], p.items[leftPos+1], p.measured[leftPos+1], p.markers[leftPos+1] = rs.sum, rs.items, rs.measured, rs.markers
		t.updatePathSummaries(path, d-1, t.internalSummary(pIdx))
		return
	}
}

// MarkerBefore returns the greatest marked index <= i, or -1 if none exists.
func (t *ExtentTree) MarkerBefore(i int) int {
	if t.rootItems == 0 || t.rootMarkers == 0 || i < 0 {
		return -1
	}
	if i >= int(t.rootItems) {
		i = int(t.rootItems) - 1
	}
	var path [extentMaxDepth]extentPathStep
	h, local, depth := t.descendPath(uint32(i), &path)
	leafBase := uint32(i) - local

	if isDenseLeaf(h) {
		l := &t.leaves[denseLeafIdx(h)]
		m := l.markerMask & (math.MaxUint32 >> (31 - local))
		if m != 0 {
			return int(leafBase) + 31 - bits.LeadingZeros32(m)
		}
	}

	// Walk upward looking for the nearest left sibling subtree with markers > 0.
	for d := depth - 1; d >= 0; d-- {
		step := path[d]
		n := &t.nodes[step.nodeIdx]
		base := step.itemBase
		for j := int(step.childIdx) - 1; j >= 0; j-- {
			base -= n.items[j]
			if n.markers[j] > 0 {
				return t.lastMarkerInSubtree(n.children[j], uint8(depth-1-d), base)
			}
		}
	}
	return -1
}

func (t *ExtentTree) lastMarkerInSubtree(h uint32, height uint8, base uint32) int {
	for lvl := height; lvl > 0; lvl-- {
		n := &t.nodes[h]
		// Compute end offset of this subtree then scan right-to-left.
		var total uint32
		for k := range int(n.count) {
			total += n.items[k]
		}
		cur := base + total
		for j := int(n.count) - 1; j >= 0; j-- {
			cur -= n.items[j]
			if n.markers[j] > 0 {
				base = cur
				h = n.children[j]
				break
			}
		}
	}
	l := &t.leaves[denseLeafIdx(h)]
	return int(base) + 31 - bits.LeadingZeros32(l.markerMask)
}

// MarkerAfter returns the smallest marked index >= i, or -1 if none exists.
func (t *ExtentTree) MarkerAfter(i int) int {
	if t.rootItems == 0 || t.rootMarkers == 0 || i >= int(t.rootItems) {
		return -1
	}
	if i < 0 {
		i = 0
	}
	var path [extentMaxDepth]extentPathStep
	h, local, depth := t.descendPath(uint32(i), &path)
	leafBase := uint32(i) - local

	if isDenseLeaf(h) {
		l := &t.leaves[denseLeafIdx(h)]
		m := l.markerMask & (math.MaxUint32 << local)
		if m != 0 {
			return int(leafBase) + bits.TrailingZeros32(m)
		}
	}

	// Walk upward looking for the nearest right sibling subtree with markers > 0.
	for d := depth - 1; d >= 0; d-- {
		step := path[d]
		n := &t.nodes[step.nodeIdx]
		base := step.itemBase + n.items[step.childIdx]
		for j := int(step.childIdx) + 1; j < int(n.count); j++ {
			if n.markers[j] > 0 {
				return t.firstMarkerInSubtree(n.children[j], uint8(depth-1-d), base)
			}
			base += n.items[j]
		}
	}
	return -1
}

func (t *ExtentTree) firstMarkerInSubtree(h uint32, height uint8, base uint32) int {
	for lvl := height; lvl > 0; lvl-- {
		n := &t.nodes[h]
		for j := range int(n.count) {
			if n.markers[j] > 0 {
				h = n.children[j]
				break
			}
			base += n.items[j]
		}
	}
	l := &t.leaves[denseLeafIdx(h)]
	return int(base) + bits.TrailingZeros32(l.markerMask)
}

// Splice removes delCount rows starting at idx and inserts insCount unmeasured,
// unmarked rows at idx. Out-of-range arguments are clamped to valid bounds.
func (t *ExtentTree) Splice(idx, delCount, insCount int) {
	n := int(t.rootItems)
	idx = min(max(idx, 0), n)
	delCount = max(delCount, 0)
	if idx+delCount > n {
		delCount = n - idx
	}
	insCount = max(insCount, 0)
	if delCount == 0 && insCount == 0 {
		return
	}
	if idx == 0 && delCount == n {
		t.Reset(insCount, t.estimate, t.gap)
		return
	}
	if delCount == 0 && insCount > 0 {
		if idx == n && t.tryFastEdgeRLE(true, insCount) {
			return
		}
		if idx == 0 && t.tryFastEdgeRLE(false, insCount) {
			return
		}
	}

	root := t.rootSubtree()
	left, rest := t.splitSubtree(root, uint32(idx))
	mid, right := t.splitSubtree(rest, uint32(delCount))
	t.freeSubtree(mid)

	var ins extentSubtree
	if insCount > 0 {
		ins = t.makeRLETree(insCount)
	}
	merged := t.joinSubtrees(t.joinSubtrees(left, ins), right)
	t.setRoot(merged)
}

// Append adds k unmeasured, unmarked rows to the end of the tree.
func (t *ExtentTree) Append(k int) {
	if k <= 0 {
		return
	}
	if t.rootItems == 0 {
		t.setRoot(t.makeRLETree(k))
		return
	}
	if t.tryFastEdgeRLE(true, k) {
		return
	}
	t.Splice(int(t.rootItems), 0, k)
}

// Prepend adds k unmeasured, unmarked rows to the beginning of the tree.
func (t *ExtentTree) Prepend(k int) {
	if k <= 0 {
		return
	}
	if t.rootItems == 0 {
		t.setRoot(t.makeRLETree(k))
		return
	}
	if t.tryFastEdgeRLE(false, k) {
		return
	}
	t.Splice(0, 0, k)
}

// DropPrefix removes the first k rows from the tree (clamped to Len()).
func (t *ExtentTree) DropPrefix(k int) {
	if k <= 0 || t.rootItems == 0 {
		return
	}
	t.Splice(0, k, 0)
}

// tryFastEdgeRLE extends the leftmost (atEnd=false) or rightmost (atEnd=true)
// leaf in place when it is an inline RLE leaf with room for k more items.
func (t *ExtentTree) tryFastEdgeRLE(atEnd bool, k int) bool {
	if k <= 0 || uint64(k) > uint64(extentMaxRLE) {
		return false
	}
	var path [extentMaxDepth]extentPathStep
	depth := 0
	h := t.root
	for lvl := t.height; lvl > 0; lvl-- {
		n := &t.nodes[h]
		j := 0
		if atEnd {
			j = int(n.count) - 1
		}
		path[depth] = extentPathStep{nodeIdx: h, childIdx: uint8(j)}
		depth++
		h = n.children[j]
	}
	if isDenseLeaf(h) {
		return false
	}
	combined := uint64(rleLeafCount(h)) + uint64(k)
	if combined > uint64(extentMaxRLE) {
		return false
	}
	newH := uint32(combined)
	if depth == 0 {
		t.root = newH
		t.rootItems = newH
		return true
	}
	step := path[depth-1]
	t.nodes[step.nodeIdx].children[step.childIdx] = newH
	t.updatePathSummaries(&path, depth, extentSummary{items: newH})
	return true
}

func (t *ExtentTree) makeRLETree(n int) extentSubtree {
	if n <= 0 {
		return extentSubtree{}
	}
	if uint64(n) <= uint64(extentMaxRLE) {
		u := uint32(n)
		return extentSubtree{handle: u, height: 0, summary: extentSummary{items: u}}
	}
	var res extentSubtree
	rem := uint64(n)
	for rem > 0 {
		chunk := min(rem, uint64(extentMaxRLE))
		u := uint32(chunk)
		res = t.joinSubtrees(res, extentSubtree{handle: u, height: 0, summary: extentSummary{items: u}})
		rem -= chunk
	}
	return res
}

func (t *ExtentTree) freeSubtree(st extentSubtree) {
	if st.summary.items == 0 {
		return
	}
	if st.height == 0 {
		if isDenseLeaf(st.handle) {
			t.freeLeafNode(denseLeafIdx(st.handle))
		}
		return
	}
	n := t.nodes[st.handle]
	t.freeInternalNode(st.handle)
	for i := range int(n.count) {
		t.freeSubtree(extentSubtree{
			handle:  n.children[i],
			height:  st.height - 1,
			summary: extentSummary{items: n.items[i]},
		})
	}
}

// splitSubtree splits st at item offset pos into two valid B+Trees covering
// [0, pos) and [pos, st.summary.items).
func (t *ExtentTree) splitSubtree(st extentSubtree, pos uint32) (left, right extentSubtree) {
	if st.summary.items == 0 || pos == 0 {
		return extentSubtree{}, st
	}
	if pos >= st.summary.items {
		return st, extentSubtree{}
	}
	if st.height == 0 {
		return t.splitLeaf(st.handle, pos)
	}

	// Copy node data to stack and free the internal node so joinSubtrees can reuse it.
	node := t.nodes[st.handle]
	t.freeInternalNode(st.handle)
	childH := st.height - 1

	rem := pos
	j := 0
	for j < int(node.count)-1 && rem >= node.items[j] {
		rem -= node.items[j]
		j++
	}

	childST := extentSubtree{
		handle: node.children[j],
		height: childH,
		summary: extentSummary{
			sum:      node.sums[j],
			items:    node.items[j],
			measured: node.measured[j],
			markers:  node.markers[j],
		},
	}
	midL, midR := t.splitSubtree(childST, rem)

	var leftPart extentSubtree
	if j == 1 {
		leftPart = extentSubtree{
			handle: node.children[0],
			height: childH,
			summary: extentSummary{
				sum:      node.sums[0],
				items:    node.items[0],
				measured: node.measured[0],
				markers:  node.markers[0],
			},
		}
	} else if j >= 2 {
		lIdx := t.allocInternal()
		ln := &t.nodes[lIdx]
		ln.count = uint8(j)
		for k := range j {
			ln.children[k] = node.children[k]
			ln.sums[k] = node.sums[k]
			ln.items[k] = node.items[k]
			ln.measured[k] = node.measured[k]
			ln.markers[k] = node.markers[k]
		}
		leftPart = extentSubtree{handle: lIdx, height: st.height, summary: t.internalSummary(lIdx)}
	}

	var rightPart extentSubtree
	rc := int(node.count) - (j + 1)
	if rc == 1 {
		k := j + 1
		rightPart = extentSubtree{
			handle: node.children[k],
			height: childH,
			summary: extentSummary{
				sum:      node.sums[k],
				items:    node.items[k],
				measured: node.measured[k],
				markers:  node.markers[k],
			},
		}
	} else if rc >= 2 {
		rIdx := t.allocInternal()
		rn := &t.nodes[rIdx]
		rn.count = uint8(rc)
		for k := range rc {
			src := j + 1 + k
			rn.children[k] = node.children[src]
			rn.sums[k] = node.sums[src]
			rn.items[k] = node.items[src]
			rn.measured[k] = node.measured[src]
			rn.markers[k] = node.markers[src]
		}
		rightPart = extentSubtree{handle: rIdx, height: st.height, summary: t.internalSummary(rIdx)}
	}

	return t.joinSubtrees(leftPart, midL), t.joinSubtrees(midR, rightPart)
}

func (t *ExtentTree) splitLeaf(h uint32, pos uint32) (left, right extentSubtree) {
	if !isDenseLeaf(h) {
		total := rleLeafCount(h)
		return extentSubtree{handle: pos, height: 0, summary: extentSummary{items: pos}},
			extentSubtree{handle: total - pos, height: 0, summary: extentSummary{items: total - pos}}
	}

	lIdx := denseLeafIdx(h)
	orig := t.leaves[lIdx]
	leftMask := (uint32(1) << pos) - 1
	lHas := orig.hasMask & leftMask
	lMark := orig.markerMask & leftMask
	rHas := orig.hasMask >> pos
	rMark := orig.markerMask >> pos
	rc := uint32(orig.count) - pos

	// Reuse lIdx for whichever side needs a dense leaf.
	usedOrig := false
	if lHas == 0 && lMark == 0 {
		left = extentSubtree{handle: pos, height: 0, summary: extentSummary{items: pos}}
	} else {
		usedOrig = true
		ln := &t.leaves[lIdx]
		*ln = extentLeaf{hasMask: lHas, markerMask: lMark, count: uint8(pos)}
		copy(ln.sizes[:pos], orig.sizes[:pos])
		lh := makeDenseHandle(lIdx)
		left = extentSubtree{handle: lh, height: 0, summary: t.leafSummary(lh)}
	}

	if rHas == 0 && rMark == 0 {
		if !usedOrig {
			t.freeLeafNode(lIdx)
		}
		right = extentSubtree{handle: rc, height: 0, summary: extentSummary{items: rc}}
	} else {
		rIdx := lIdx
		if usedOrig {
			rIdx = t.allocLeaf()
		}
		rn := &t.leaves[rIdx]
		*rn = extentLeaf{hasMask: rHas, markerMask: rMark, count: uint8(rc)}
		copy(rn.sizes[:rc], orig.sizes[pos:orig.count])
		rh := makeDenseHandle(rIdx)
		right = extentSubtree{handle: rh, height: 0, summary: t.leafSummary(rh)}
	}
	return left, right
}

// joinLeaves merges or balances two adjacent leaf handles. If they merge into
// a single leaf, ok2 is false.
func (t *ExtentTree) joinLeaves(lh, rh uint32) (a extentSubtree, b extentSubtree, two bool) {
	lDense, rDense := isDenseLeaf(lh), isDenseLeaf(rh)
	if !lDense && !rDense {
		combined := uint64(rleLeafCount(lh)) + uint64(rleLeafCount(rh))
		if combined <= uint64(extentMaxRLE) {
			u := uint32(combined)
			return extentSubtree{handle: u, summary: extentSummary{items: u}}, extentSubtree{}, false
		}
		return extentSubtree{handle: lh, summary: extentSummary{items: lh}},
			extentSubtree{handle: rh, summary: extentSummary{items: rh}}, true
	}
	if lDense && rDense {
		lIdx, rIdx := denseLeafIdx(lh), denseLeafIdx(rh)
		la, rb := &t.leaves[lIdx], &t.leaves[rIdx]
		ac, bc := int(la.count), int(rb.count)
		if ac+bc <= extentLeafCap {
			copy(la.sizes[ac:ac+bc], rb.sizes[:bc])
			la.hasMask |= rb.hasMask << ac
			la.markerMask |= rb.markerMask << ac
			la.count = uint8(ac + bc)
			t.freeLeafNode(rIdx)
			return extentSubtree{handle: lh, summary: t.leafSummary(lh)}, extentSubtree{}, false
		}
		if ac < extentLeafMin || bc < extentLeafMin {
			targetA := (ac + bc) / 2
			if ac < targetA {
				d := targetA - ac
				lowMask := (uint32(1) << d) - 1
				copy(la.sizes[ac:targetA], rb.sizes[:d])
				la.hasMask |= (rb.hasMask & lowMask) << ac
				la.markerMask |= (rb.markerMask & lowMask) << ac
				la.count = uint8(targetA)
				rem := bc - d
				copy(rb.sizes[:rem], rb.sizes[d:bc])
				clear(rb.sizes[rem:bc])
				rb.hasMask >>= d
				rb.markerMask >>= d
				rb.count = uint8(rem)
			} else {
				d := ac - targetA
				copy(rb.sizes[d:bc+d], rb.sizes[:bc])
				copy(rb.sizes[:d], la.sizes[targetA:ac])
				rb.hasMask = (rb.hasMask << d) | (la.hasMask >> targetA)
				rb.markerMask = (rb.markerMask << d) | (la.markerMask >> targetA)
				rb.count = uint8(bc + d)
				keepMask := (uint32(1) << targetA) - 1
				clear(la.sizes[targetA:ac])
				la.hasMask &= keepMask
				la.markerMask &= keepMask
				la.count = uint8(targetA)
			}
		}
		// Collapse either side to RLE if redistribution emptied its masks.
		if la.hasMask == 0 && la.markerMask == 0 {
			cnt := uint32(la.count)
			t.freeLeafNode(lIdx)
			a = extentSubtree{handle: cnt, summary: extentSummary{items: cnt}}
		} else {
			a = extentSubtree{handle: lh, summary: t.leafSummary(lh)}
		}
		if rb.hasMask == 0 && rb.markerMask == 0 {
			cnt := uint32(rb.count)
			t.freeLeafNode(rIdx)
			b = extentSubtree{handle: cnt, summary: extentSummary{items: cnt}}
		} else {
			b = extentSubtree{handle: rh, summary: t.leafSummary(rh)}
		}
		return a, b, true
	}
	return extentSubtree{handle: lh, summary: t.leafSummary(lh)},
		extentSubtree{handle: rh, summary: t.leafSummary(rh)}, true
}

// joinSameHeight joins two non-empty subtrees of equal height, returning 1 or 2
// valid subtrees of that same height (when 2 are returned and height > 0, both
// are guaranteed to have >= extentMinChild children).
func (t *ExtentTree) joinSameHeight(left, right extentSubtree) (a, b extentSubtree, two bool) {
	if left.height == 0 {
		return t.joinLeaves(left.handle, right.handle)
	}
	ln := &t.nodes[left.handle]
	rn := &t.nodes[right.handle]
	lc, rc := int(ln.count), int(rn.count)
	total := lc + rc
	if total <= extentB {
		for k := range rc {
			ln.children[lc+k] = rn.children[k]
			ln.sums[lc+k] = rn.sums[k]
			ln.items[lc+k] = rn.items[k]
			ln.measured[lc+k] = rn.measured[k]
			ln.markers[lc+k] = rn.markers[k]
		}
		ln.count = uint8(total)
		t.freeInternalNode(right.handle)
		return extentSubtree{handle: left.handle, height: left.height, summary: t.internalSummary(left.handle)},
			extentSubtree{}, false
	}

	// Redistribute children evenly so both halves satisfy >= extentMinChild.
	var ch [extentB * 2]uint32
	var sm [extentB * 2]float64
	var it [extentB * 2]uint32
	var ms [extentB * 2]uint32
	var mk [extentB * 2]uint32
	for k := range lc {
		ch[k], sm[k], it[k], ms[k], mk[k] = ln.children[k], ln.sums[k], ln.items[k], ln.measured[k], ln.markers[k]
	}
	for k := range rc {
		ch[lc+k], sm[lc+k], it[lc+k], ms[lc+k], mk[lc+k] = rn.children[k], rn.sums[k], rn.items[k], rn.measured[k], rn.markers[k]
	}
	newL := total / 2
	newR := total - newL
	*ln = extentInternal{count: uint8(newL)}
	for k := range newL {
		ln.children[k], ln.sums[k], ln.items[k], ln.measured[k], ln.markers[k] = ch[k], sm[k], it[k], ms[k], mk[k]
	}
	*rn = extentInternal{count: uint8(newR)}
	for k := range newR {
		rn.children[k], rn.sums[k], rn.items[k], rn.measured[k], rn.markers[k] = ch[newL+k], sm[newL+k], it[newL+k], ms[newL+k], mk[newL+k]
	}
	return extentSubtree{handle: left.handle, height: left.height, summary: t.internalSummary(left.handle)},
		extentSubtree{handle: right.handle, height: right.height, summary: t.internalSummary(right.handle)}, true
}

// joinSubtrees joins two valid B+Trees of arbitrary heights into a single valid B+Tree.
func (t *ExtentTree) joinSubtrees(left, right extentSubtree) extentSubtree {
	if left.summary.items == 0 {
		return right
	}
	if right.summary.items == 0 {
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

func (t *ExtentTree) newRootPair(a, b extentSubtree) extentSubtree {
	rIdx := t.allocInternal()
	rn := &t.nodes[rIdx]
	rn.count = 2
	rn.children[0], rn.sums[0], rn.items[0], rn.measured[0], rn.markers[0] = a.handle, a.summary.sum, a.summary.items, a.summary.measured, a.summary.markers
	rn.children[1], rn.sums[1], rn.items[1], rn.measured[1], rn.markers[1] = b.handle, b.summary.sum, b.summary.items, b.summary.measured, b.summary.markers
	return extentSubtree{handle: rIdx, height: a.height + 1, summary: t.internalSummary(rIdx)}
}

// joinRight attaches right onto the right spine of left (where left.height > right.height).
func (t *ExtentTree) joinRight(left, right extentSubtree) (a, b extentSubtree, two bool) {
	ln := &t.nodes[left.handle]
	last := int(ln.count) - 1
	lastChild := extentSubtree{
		handle: ln.children[last],
		height: left.height - 1,
		summary: extentSummary{
			sum:      ln.sums[last],
			items:    ln.items[last],
			measured: ln.measured[last],
			markers:  ln.markers[last],
		},
	}

	var c1, c2 extentSubtree
	var split bool
	if lastChild.height == right.height {
		c1, c2, split = t.joinSameHeight(lastChild, right)
	} else {
		c1, c2, split = t.joinRight(lastChild, right)
	}

	ln = &t.nodes[left.handle]
	ln.children[last], ln.sums[last], ln.items[last], ln.measured[last], ln.markers[last] =
		c1.handle, c1.summary.sum, c1.summary.items, c1.summary.measured, c1.summary.markers
	if !split {
		return extentSubtree{handle: left.handle, height: left.height, summary: t.internalSummary(left.handle)},
			extentSubtree{}, false
	}
	if ln.count < extentB {
		k := int(ln.count)
		ln.children[k], ln.sums[k], ln.items[k], ln.measured[k], ln.markers[k] =
			c2.handle, c2.summary.sum, c2.summary.items, c2.summary.measured, c2.summary.markers
		ln.count++
		return extentSubtree{handle: left.handle, height: left.height, summary: t.internalSummary(left.handle)},
			extentSubtree{}, false
	}

	// Split full node (16 + 1 = 17 children -> 8 + 9).
	rIdx := t.allocInternal()
	ln = &t.nodes[left.handle]
	rn := &t.nodes[rIdx]
	const leftCnt = extentB / 2
	const rightCnt = extentB - leftCnt + 1
	rn.count = rightCnt
	for k := range extentB - leftCnt {
		src := leftCnt + k
		rn.children[k], rn.sums[k], rn.items[k], rn.measured[k], rn.markers[k] =
			ln.children[src], ln.sums[src], ln.items[src], ln.measured[src], ln.markers[src]
		ln.children[src], ln.sums[src], ln.items[src], ln.measured[src], ln.markers[src] = 0, 0, 0, 0, 0
	}
	rn.children[rightCnt-1], rn.sums[rightCnt-1], rn.items[rightCnt-1], rn.measured[rightCnt-1], rn.markers[rightCnt-1] =
		c2.handle, c2.summary.sum, c2.summary.items, c2.summary.measured, c2.summary.markers
	ln.count = leftCnt
	return extentSubtree{handle: left.handle, height: left.height, summary: t.internalSummary(left.handle)},
		extentSubtree{handle: rIdx, height: left.height, summary: t.internalSummary(rIdx)}, true
}

// joinLeft attaches left onto the left spine of right (where left.height < right.height).
func (t *ExtentTree) joinLeft(left, right extentSubtree) (a, b extentSubtree, two bool) {
	rn := &t.nodes[right.handle]
	firstChild := extentSubtree{
		handle: rn.children[0],
		height: right.height - 1,
		summary: extentSummary{
			sum:      rn.sums[0],
			items:    rn.items[0],
			measured: rn.measured[0],
			markers:  rn.markers[0],
		},
	}

	var c1, c2 extentSubtree
	var split bool
	if firstChild.height == left.height {
		c1, c2, split = t.joinSameHeight(left, firstChild)
	} else {
		c1, c2, split = t.joinLeft(left, firstChild)
	}

	rn = &t.nodes[right.handle]
	if !split {
		rn.children[0], rn.sums[0], rn.items[0], rn.measured[0], rn.markers[0] =
			c1.handle, c1.summary.sum, c1.summary.items, c1.summary.measured, c1.summary.markers
		return extentSubtree{handle: right.handle, height: right.height, summary: t.internalSummary(right.handle)},
			extentSubtree{}, false
	}
	if rn.count < extentB {
		for k := int(rn.count); k > 1; k-- {
			rn.children[k], rn.sums[k], rn.items[k], rn.measured[k], rn.markers[k] =
				rn.children[k-1], rn.sums[k-1], rn.items[k-1], rn.measured[k-1], rn.markers[k-1]
		}
		rn.children[0], rn.sums[0], rn.items[0], rn.measured[0], rn.markers[0] =
			c1.handle, c1.summary.sum, c1.summary.items, c1.summary.measured, c1.summary.markers
		rn.children[1], rn.sums[1], rn.items[1], rn.measured[1], rn.markers[1] =
			c2.handle, c2.summary.sum, c2.summary.items, c2.summary.measured, c2.summary.markers
		rn.count++
		return extentSubtree{handle: right.handle, height: right.height, summary: t.internalSummary(right.handle)},
			extentSubtree{}, false
	}

	// Split full node (1 + 16 = 17 children -> 8 + 9).
	lIdx := t.allocInternal()
	rn = &t.nodes[right.handle]
	ln := &t.nodes[lIdx]
	const leftCnt = extentB / 2
	const rightCnt = extentB - leftCnt + 1
	ln.count = leftCnt
	ln.children[0], ln.sums[0], ln.items[0], ln.measured[0], ln.markers[0] =
		c1.handle, c1.summary.sum, c1.summary.items, c1.summary.measured, c1.summary.markers
	ln.children[1], ln.sums[1], ln.items[1], ln.measured[1], ln.markers[1] =
		c2.handle, c2.summary.sum, c2.summary.items, c2.summary.measured, c2.summary.markers
	for k := 2; k < leftCnt; k++ {
		src := k - 1
		ln.children[k], ln.sums[k], ln.items[k], ln.measured[k], ln.markers[k] =
			rn.children[src], rn.sums[src], rn.items[src], rn.measured[src], rn.markers[src]
	}
	for k := range rightCnt {
		src := (leftCnt - 1) + k
		rn.children[k], rn.sums[k], rn.items[k], rn.measured[k], rn.markers[k] =
			rn.children[src], rn.sums[src], rn.items[src], rn.measured[src], rn.markers[src]
	}
	for k := rightCnt; k < extentB; k++ {
		rn.children[k], rn.sums[k], rn.items[k], rn.measured[k], rn.markers[k] = 0, 0, 0, 0, 0
	}
	rn.count = rightCnt
	return extentSubtree{handle: lIdx, height: right.height, summary: t.internalSummary(lIdx)},
		extentSubtree{handle: right.handle, height: right.height, summary: t.internalSummary(right.handle)}, true
}

// Validate checks all B+Tree structural, balance, mask, and aggregate summary
// invariants, returning an error if any violation is detected.
func (t *ExtentTree) Validate() error {
	if t.rootItems == 0 {
		if t.height != 0 || t.root != 0 || t.rootMeas != 0 || t.rootMarkers != 0 || t.rootSum != 0 {
			return fmt.Errorf("sumtree.ExtentTree: non-zero fields on empty tree")
		}
		return nil
	}
	got, err := t.validateNode(t.root, t.height, true)
	if err != nil {
		return err
	}
	if got.items != t.rootItems || got.measured != t.rootMeas || got.markers != t.rootMarkers || math.Float64bits(got.sum) != math.Float64bits(t.rootSum) {
		return fmt.Errorf("sumtree.ExtentTree: root summary mismatch: got %+v, root=(items=%d meas=%d markers=%d sum=%v)",
			got, t.rootItems, t.rootMeas, t.rootMarkers, t.rootSum)
	}
	return nil
}

func (t *ExtentTree) validateNode(h uint32, height uint8, isRoot bool) (extentSummary, error) {
	if height == 0 {
		if !isDenseLeaf(h) {
			cnt := rleLeafCount(h)
			if cnt == 0 || cnt > extentMaxRLE {
				return extentSummary{}, fmt.Errorf("sumtree.ExtentTree: invalid RLE leaf count %d", cnt)
			}
			return extentSummary{items: cnt}, nil
		}
		idx := denseLeafIdx(h)
		if int(idx) >= len(t.leaves) {
			return extentSummary{}, fmt.Errorf("sumtree.ExtentTree: dense leaf index %d out of range", idx)
		}
		l := &t.leaves[idx]
		if l.count == 0 || l.count > extentLeafCap {
			return extentSummary{}, fmt.Errorf("sumtree.ExtentTree: dense leaf %d invalid count %d", idx, l.count)
		}
		if l.count < extentLeafCap {
			validMask := (uint32(1) << l.count) - 1
			if l.hasMask&^validMask != 0 || l.markerMask&^validMask != 0 {
				return extentSummary{}, fmt.Errorf("sumtree.ExtentTree: dense leaf %d has out-of-range mask bits", idx)
			}
		}
		return t.leafSummary(h), nil
	}

	if int(h) >= len(t.nodes) {
		return extentSummary{}, fmt.Errorf("sumtree.ExtentTree: internal node index %d out of range", h)
	}
	n := &t.nodes[h]
	minC := extentMinChild
	if isRoot {
		minC = 2
	}
	if int(n.count) < minC || int(n.count) > extentB {
		return extentSummary{}, fmt.Errorf("sumtree.ExtentTree: internal node %d count %d outside [%d,%d]", h, n.count, minC, extentB)
	}
	var total extentSummary
	for i := range int(n.count) {
		cs, err := t.validateNode(n.children[i], height-1, false)
		if err != nil {
			return extentSummary{}, err
		}
		if cs.items != n.items[i] || cs.measured != n.measured[i] || cs.markers != n.markers[i] || math.Float64bits(cs.sum) != math.Float64bits(n.sums[i]) {
			return extentSummary{}, fmt.Errorf("sumtree.ExtentTree: internal node %d child %d summary mismatch: got %+v, stored=(items=%d meas=%d markers=%d sum=%v)",
				h, i, cs, n.items[i], n.measured[i], n.markers[i], n.sums[i])
		}
		total.sum += cs.sum
		total.items += cs.items
		total.measured += cs.measured
		total.markers += cs.markers
	}
	return total, nil
}
