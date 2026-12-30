package sumtree

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	ropeB           = 16
	ropeMinChild    = 8
	ropeMinChunk    = 256
	ropeMaxChunk    = 1024
	ropeTargetChunk = 768
)

// Summary holds aggregated text metrics for a [Rope] subtree.
type Summary struct {
	Bytes    uint32
	Newlines uint32
	UTF16    uint32
}

func (a Summary) add(b Summary) Summary {
	return Summary{
		Bytes:    a.Bytes + b.Bytes,
		Newlines: a.Newlines + b.Newlines,
		UTF16:    a.UTF16 + b.UTF16,
	}
}

// ropeLeaf is an immutable leaf block holding 1..16 UTF-8 text chunks.
type ropeLeaf struct {
	summary  Summary
	count    uint8
	chunkSum [ropeB]Summary
	chunks   [ropeB]string
}

// ropeInternal is an immutable internal B+Tree node holding 2..16 children
// (1..16 transiently during construction). At height == 1, children are stored
// in leaves; at height >= 2, children are stored in nodes.
type ropeInternal struct {
	summary  Summary
	height   uint8
	count    uint8
	childSum [ropeB]Summary
	leaves   [ropeB]*ropeLeaf
	nodes    [ropeB]*ropeInternal
}

type ropeTree struct {
	leaf   *ropeLeaf
	node   *ropeInternal
	height uint8
}

func (rt ropeTree) empty() bool {
	return rt.leaf == nil && rt.node == nil
}

func (rt ropeTree) summary() Summary {
	if rt.leaf != nil {
		return rt.leaf.summary
	}
	if rt.node != nil {
		return rt.node.summary
	}
	return Summary{}
}

func (rt ropeTree) singleChunk() bool {
	return rt.height == 0 && rt.leaf != nil && rt.leaf.count == 1
}

func (rt ropeTree) firstChunk() string {
	if rt.height == 0 {
		return rt.leaf.chunks[0]
	}
	n := rt.node
	for n.height > 1 {
		n = n.nodes[0]
	}
	return n.leaves[0].chunks[0]
}

func (rt ropeTree) lastChunk() string {
	if rt.height == 0 {
		return rt.leaf.chunks[rt.leaf.count-1]
	}
	n := rt.node
	for n.height > 1 {
		n = n.nodes[n.count-1]
	}
	l := n.leaves[n.count-1]
	return l.chunks[l.count-1]
}

// Rope is a persistent Copy-on-Write chunked UTF-8 text B+Tree.
//
// Leaf chunks are maintained between 256 and 1024 bytes (for multi-chunk ropes)
// and never split valid UTF-8 rune boundaries or CRLF ("\r\n") pairs. Every
// node aggregates byte length, hard line-break count (matching UAX #14 hard
// line breaks: "\n", "\v", "\f", "\r\n", "\r", U+0085, U+2028, U+2029), and
// UTF-16 code-unit length.
//
// Because internal and leaf nodes are immutable once constructed, [Rope.Clone]
// is O(1) and shares structure safely across undo/redo snapshots.
//
// The zero Rope is an empty document ready for use.
type Rope struct {
	tree ropeTree
}

// FromString constructs a balanced Rope containing s.
func FromString(s string) *Rope {
	return &Rope{tree: buildRopeFromString(s)}
}

// Clone returns an O(1) shallow copy sharing all immutable subtrees with r.
// Subsequent edits to either Rope do not affect the other.
func (r *Rope) Clone() *Rope {
	if r == nil {
		return &Rope{}
	}
	return &Rope{tree: r.tree}
}

// Summary returns the total byte, hard line-break, and UTF-16 metrics of r.
func (r *Rope) Summary() Summary {
	if r == nil {
		return Summary{}
	}
	return r.tree.summary()
}

// Len returns the byte length of r.
func (r *Rope) Len() int {
	if r == nil {
		return 0
	}
	return int(r.tree.summary().Bytes)
}

// LineCount returns the number of hard lines in r (always at least 1, matching
// textlayout.LineCount semantics: one more than the number of hard line breaks).
func (r *Rope) LineCount() int {
	if r == nil {
		return 1
	}
	return int(r.tree.summary().Newlines) + 1
}

// UTF16Len returns the length of r in UTF-16 code units.
func (r *Rope) UTF16Len() int {
	if r == nil {
		return 0
	}
	return int(r.tree.summary().UTF16)
}

// String returns the full contents of r as a string.
func (r *Rope) String() string {
	if r == nil || r.tree.empty() {
		return ""
	}
	return r.Slice(0, r.Len())
}

// ByteAt returns the byte at offset off, or 0 if off is outside [0, Len()).
func (r *Rope) ByteAt(off int) byte {
	if r == nil || off < 0 || off >= r.Len() {
		return 0
	}
	rem := uint32(off)
	var leaf *ropeLeaf
	if r.tree.height == 0 {
		leaf = r.tree.leaf
	} else {
		n := r.tree.node
		for {
			cnt := int(n.count)
			j := 0
			for j < cnt-1 && rem >= n.childSum[j].Bytes {
				rem -= n.childSum[j].Bytes
				j++
			}
			if n.height == 1 {
				leaf = n.leaves[j]
				break
			}
			n = n.nodes[j]
		}
	}
	for j := range int(leaf.count) {
		b := leaf.chunkSum[j].Bytes
		if rem < b {
			return leaf.chunks[j][rem]
		}
		rem -= b
	}
	return 0
}

// Slice returns the substring covering byte range [lo, hi), clamped to [0, Len()).
// When the slice lies within a single leaf chunk, it returns directly with zero
// allocations.
func (r *Rope) Slice(lo, hi int) string {
	if r == nil || r.tree.empty() {
		return ""
	}
	n := r.Len()
	lo = min(max(lo, 0), n)
	hi = min(max(hi, 0), n)
	if lo >= hi {
		return ""
	}
	// Zero-alloc fast path when [lo, hi) falls within a single leaf chunk.
	if chunk, start, ok := r.findChunkAt(uint32(lo)); ok {
		localLo := lo - start
		localHi := hi - start
		if localHi <= len(chunk) {
			return chunk[localLo:localHi]
		}
	}
	var b strings.Builder
	b.Grow(hi - lo)
	r.ForEachChunk(lo, hi, func(chunk string) bool {
		b.WriteString(chunk)
		return true
	})
	return b.String()
}

// AppendSlice appends bytes in [lo, hi) (clamped to [0, Len())) to dst.
func (r *Rope) AppendSlice(dst []byte, lo, hi int) []byte {
	if r == nil || r.tree.empty() {
		return dst
	}
	n := r.Len()
	lo = min(max(lo, 0), n)
	hi = min(max(hi, 0), n)
	if lo >= hi {
		return dst
	}
	dst = slices.Grow(dst, hi-lo)
	r.ForEachChunk(lo, hi, func(chunk string) bool {
		dst = append(dst, chunk...)
		return true
	})
	return dst
}

// ForEachChunk invokes fn with each consecutive chunk slice overlapping byte
// range [lo, hi) (clamped to [0, Len())). Traversal stops immediately if fn
// returns false.
func (r *Rope) ForEachChunk(lo, hi int, fn func(chunk string) bool) {
	if r == nil || r.tree.empty() || fn == nil {
		return
	}
	n := r.Len()
	lo = min(max(lo, 0), n)
	hi = min(max(hi, 0), n)
	if lo >= hi {
		return
	}
	if r.tree.height == 0 {
		forEachChunkLeaf(r.tree.leaf, 0, uint32(lo), uint32(hi), fn)
		return
	}
	forEachChunkInternal(r.tree.node, 0, uint32(lo), uint32(hi), fn)
}

func forEachChunkLeaf(l *ropeLeaf, base, lo, hi uint32, fn func(string) bool) bool {
	pos := base
	for i := range int(l.count) {
		end := pos + l.chunkSum[i].Bytes
		if end <= lo {
			pos = end
			continue
		}
		if pos >= hi {
			return false
		}
		s := l.chunks[i]
		cLo := uint32(0)
		if lo > pos {
			cLo = lo - pos
		}
		cHi := l.chunkSum[i].Bytes
		if hi < end {
			cHi = hi - pos
		}
		if !fn(s[cLo:cHi]) {
			return false
		}
		if end >= hi {
			return false
		}
		pos = end
	}
	return true
}

func forEachChunkInternal(n *ropeInternal, base, lo, hi uint32, fn func(string) bool) bool {
	pos := base
	for i := range int(n.count) {
		end := pos + n.childSum[i].Bytes
		if end <= lo {
			pos = end
			continue
		}
		if pos >= hi {
			return false
		}
		var cont bool
		if n.height == 1 {
			cont = forEachChunkLeaf(n.leaves[i], pos, lo, hi, fn)
		} else {
			cont = forEachChunkInternal(n.nodes[i], pos, lo, hi, fn)
		}
		if !cont || end >= hi {
			return false
		}
		pos = end
	}
	return true
}

func (r *Rope) findChunkAt(off uint32) (chunk string, chunkStart int, ok bool) {
	if r.tree.empty() {
		return "", 0, false
	}
	rem := off
	var acc uint32
	var leaf *ropeLeaf
	if r.tree.height == 0 {
		leaf = r.tree.leaf
	} else {
		n := r.tree.node
		for {
			cnt := int(n.count)
			j := 0
			for j < cnt-1 && rem >= n.childSum[j].Bytes {
				b := n.childSum[j].Bytes
				rem -= b
				acc += b
				j++
			}
			if n.height == 1 {
				leaf = n.leaves[j]
				break
			}
			n = n.nodes[j]
		}
	}
	for j := range int(leaf.count) {
		b := leaf.chunkSum[j].Bytes
		if rem < b {
			return leaf.chunks[j], int(acc), true
		}
		rem -= b
		acc += b
	}
	return "", 0, false
}

// ByteToLine returns the 0-based hard line index containing byte offset off
// (clamped to [0, Len()]). Matches textlayout.LineOf(BreakSpans(s), off): a
// byte offset inside a multi-byte line break (such as between '\r' and '\n')
// belongs to the line ending with that break, while the offset immediately
// after the break starts the next line.
func (r *Rope) ByteToLine(off int) int {
	if r == nil || r.tree.empty() || off <= 0 {
		return 0
	}
	sum := r.tree.summary()
	if off >= int(sum.Bytes) {
		return int(sum.Newlines)
	}
	rem := uint32(off)
	var accLines uint32
	var leaf *ropeLeaf
	if r.tree.height == 0 {
		leaf = r.tree.leaf
	} else {
		n := r.tree.node
		for {
			cnt := int(n.count)
			j := 0
			for j < cnt-1 && rem >= n.childSum[j].Bytes {
				rem -= n.childSum[j].Bytes
				accLines += n.childSum[j].Newlines
				j++
			}
			if n.height == 1 {
				leaf = n.leaves[j]
				break
			}
			n = n.nodes[j]
		}
	}
	for j := range int(leaf.count) {
		b := leaf.chunkSum[j].Bytes
		if rem < b {
			if leaf.chunkSum[j].Newlines == 0 || rem == 0 {
				return int(accLines)
			}
			return int(accLines) + countBreaksEndingBy(leaf.chunks[j], int(rem))
		}
		rem -= b
		accLines += leaf.chunkSum[j].Newlines
	}
	return int(accLines)
}

// LineStart returns the starting byte offset of 0-based hard line line.
// Out-of-range lines are clamped: line <= 0 returns 0, line >= LineCount()
// returns Len().
func (r *Rope) LineStart(line int) int {
	if r == nil || r.tree.empty() || line <= 0 {
		return 0
	}
	sum := r.tree.summary()
	if line > int(sum.Newlines) {
		return int(sum.Bytes)
	}
	_, end := r.findBreak(uint32(line))
	return end
}

// LineEnd returns the byte offset at the end of 0-based hard line line,
// excluding its trailing line break (matching textlayout.Lines). Out-of-range
// lines are clamped: line < 0 returns 0, line >= LineCount()-1 returns Len().
func (r *Rope) LineEnd(line int) int {
	if r == nil || r.tree.empty() || line < 0 {
		return 0
	}
	sum := r.tree.summary()
	if line >= int(sum.Newlines) {
		return int(sum.Bytes)
	}
	start, _ := r.findBreak(uint32(line + 1))
	return start
}

// LineEndWithBreak returns the byte offset immediately after 0-based hard line
// line including its trailing line break (or Len() for the last line).
func (r *Rope) LineEndWithBreak(line int) int {
	if r == nil || r.tree.empty() || line < 0 {
		return 0
	}
	sum := r.tree.summary()
	if line >= int(sum.Newlines) {
		return int(sum.Bytes)
	}
	_, end := r.findBreak(uint32(line + 1))
	return end
}

// LineString returns the text of 0-based hard line line without its trailing
// line break, or "" if line is outside [0, LineCount()).
func (r *Rope) LineString(line int) string {
	if r == nil || line < 0 || line >= r.LineCount() {
		return ""
	}
	return r.Slice(r.LineStart(line), r.LineEnd(line))
}

// findBreak locates the 1-indexed k-th hard line break (1 <= k <= Newlines)
// and returns its [start, end) byte offsets.
func (r *Rope) findBreak(k uint32) (start, end int) {
	rem := k
	var accBytes uint32
	var leaf *ropeLeaf
	if r.tree.height == 0 {
		leaf = r.tree.leaf
	} else {
		n := r.tree.node
		for {
			j := 0
			for j < int(n.count)-1 && n.childSum[j].Newlines < rem {
				rem -= n.childSum[j].Newlines
				accBytes += n.childSum[j].Bytes
				j++
			}
			if n.height == 1 {
				leaf = n.leaves[j]
				break
			}
			n = n.nodes[j]
		}
	}
	for j := range int(leaf.count) {
		nl := leaf.chunkSum[j].Newlines
		if nl >= rem {
			at, brkLen := nthBreakInChunk(leaf.chunks[j], int(rem))
			return int(accBytes) + at, int(accBytes) + at + brkLen
		}
		rem -= nl
		accBytes += leaf.chunkSum[j].Bytes
	}
	return int(accBytes), int(accBytes)
}

// ByteToUTF16 converts a UTF-8 byte offset off (clamped to [0, Len()]) to its
// UTF-16 code-unit offset. An offset inside a multi-byte rune snaps to the
// start of that rune.
func (r *Rope) ByteToUTF16(off int) int {
	if r == nil || r.tree.empty() || off <= 0 {
		return 0
	}
	sum := r.tree.summary()
	if off >= int(sum.Bytes) {
		return int(sum.UTF16)
	}
	if sum.Bytes == sum.UTF16 {
		return off
	}
	rem := uint32(off)
	var accU16 uint32
	var leaf *ropeLeaf
	if r.tree.height == 0 {
		leaf = r.tree.leaf
	} else {
		n := r.tree.node
		for {
			cnt := int(n.count)
			j := 0
			for j < cnt-1 && rem >= n.childSum[j].Bytes {
				rem -= n.childSum[j].Bytes
				accU16 += n.childSum[j].UTF16
				j++
			}
			if n.height == 1 {
				leaf = n.leaves[j]
				break
			}
			n = n.nodes[j]
		}
	}
	for j := range int(leaf.count) {
		cs := leaf.chunkSum[j]
		if rem < cs.Bytes {
			if cs.Bytes == cs.UTF16 {
				return int(accU16 + rem)
			}
			return int(accU16) + chunkByteToUTF16(leaf.chunks[j], int(rem))
		}
		rem -= cs.Bytes
		accU16 += cs.UTF16
	}
	return int(accU16)
}

// UTF16ToByte converts a UTF-16 code-unit offset u16 (clamped to [0, UTF16Len()])
// to its UTF-8 byte offset. An offset inside a surrogate pair snaps to the
// start of that astral rune.
func (r *Rope) UTF16ToByte(u16 int) int {
	if r == nil || r.tree.empty() || u16 <= 0 {
		return 0
	}
	sum := r.tree.summary()
	if u16 >= int(sum.UTF16) {
		return int(sum.Bytes)
	}
	if sum.Bytes == sum.UTF16 {
		return u16
	}
	rem := uint32(u16)
	var accBytes uint32
	var leaf *ropeLeaf
	if r.tree.height == 0 {
		leaf = r.tree.leaf
	} else {
		n := r.tree.node
		for {
			cnt := int(n.count)
			j := 0
			for j < cnt-1 && rem >= n.childSum[j].UTF16 {
				rem -= n.childSum[j].UTF16
				accBytes += n.childSum[j].Bytes
				j++
			}
			if n.height == 1 {
				leaf = n.leaves[j]
				break
			}
			n = n.nodes[j]
		}
	}
	for j := range int(leaf.count) {
		cs := leaf.chunkSum[j]
		if rem < cs.UTF16 {
			if cs.Bytes == cs.UTF16 {
				return int(accBytes + rem)
			}
			return int(accBytes) + chunkUTF16ToByte(leaf.chunks[j], int(rem))
		}
		rem -= cs.UTF16
		accBytes += cs.Bytes
	}
	return int(accBytes)
}

// Insert inserts s at byteOff (clamped to [0, Len()]) using Copy-on-Write path
// updates, leaving any existing [Rope.Clone] snapshots untouched.
func (r *Rope) Insert(byteOff int, s string) {
	if s == "" {
		return
	}
	if r.tree.empty() {
		r.tree = buildRopeFromString(s)
		return
	}
	n := r.Len()
	byteOff = min(max(byteOff, 0), n)

	// Fast Copy-on-Write path: strictly interior insert fitting in a single chunk.
	if len(s) <= ropeMaxChunk {
		if updated, ok := tryInsertInterior(r.tree, uint32(byteOff), s); ok {
			r.tree = updated
			return
		}
	}

	left, right := splitRopeAt(r.tree, uint32(byteOff))
	mid := buildRopeFromString(s)
	r.tree = joinRope(joinRope(left, mid), right)
}

// Delete removes byte range [lo, hi) (clamped to [0, Len()]) using
// Copy-on-Write updates, leaving any existing [Rope.Clone] snapshots untouched.
func (r *Rope) Delete(lo, hi int) {
	if r.tree.empty() {
		return
	}
	n := r.Len()
	lo = min(max(lo, 0), n)
	hi = min(max(hi, 0), n)
	if lo >= hi {
		return
	}
	if lo == 0 && hi == n {
		r.tree = ropeTree{}
		return
	}

	// Fast Copy-on-Write path: strictly interior delete keeping chunk >= minChunk (or singleton).
	if updated, ok := tryDeleteInterior(r.tree, uint32(lo), uint32(hi)); ok {
		r.tree = updated
		return
	}

	left, rest := splitRopeAt(r.tree, uint32(lo))
	_, right := splitRopeAt(rest, uint32(hi-lo))
	if left.empty() {
		r.tree = normalizeEdgeChunk(right, false)
		return
	}
	if right.empty() {
		r.tree = normalizeEdgeChunk(left, true)
		return
	}
	r.tree = joinRope(left, right)
}

// Replace replaces byte range [lo, hi) (clamped to [0, Len()]) with s using
// Copy-on-Write updates.
func (r *Rope) Replace(lo, hi int, s string) {
	n := r.Len()
	lo = min(max(lo, 0), n)
	hi = min(max(hi, 0), n)
	if lo > hi {
		lo, hi = hi, lo
	}
	if lo == hi {
		r.Insert(lo, s)
		return
	}
	if s == "" {
		r.Delete(lo, hi)
		return
	}
	if lo == 0 && hi == n {
		r.tree = buildRopeFromString(s)
		return
	}
	if len(s) <= ropeMaxChunk {
		if updated, ok := tryReplaceInterior(r.tree, uint32(lo), uint32(hi), s); ok {
			r.tree = updated
			return
		}
	}
	left, rest := splitRopeAt(r.tree, uint32(lo))
	_, right := splitRopeAt(rest, uint32(hi-lo))
	mid := buildRopeFromString(s)
	r.tree = joinRope(joinRope(left, mid), right)
}

// tryInsertInterior attempts an O(log N) single-path CoW update when off falls
// strictly inside an existing chunk, or at BOF/EOF (where no adjacent seam
// exists on that side), and the combined chunk fits within ropeMaxChunk.
func tryInsertInterior(rt ropeTree, off uint32, s string) (ropeTree, bool) {
	if rt.height == 0 {
		nl, ok := tryInsertInteriorLeaf(rt.leaf, off, s, true, true)
		if !ok {
			return ropeTree{}, false
		}
		return ropeTree{leaf: nl, height: 0}, true
	}
	nn, ok := tryInsertInteriorInternal(rt.node, off, s, true, true)
	if !ok {
		return ropeTree{}, false
	}
	return ropeTree{node: nn, height: rt.height}, true
}

func tryInsertInteriorLeaf(l *ropeLeaf, off uint32, s string, atStart, atEnd bool) (*ropeLeaf, bool) {
	rem := off
	cnt := int(l.count)
	for i := range cnt {
		b := l.chunkSum[i].Bytes
		isFirst := atStart && i == 0
		isLast := atEnd && i == cnt-1
		if rem < b || (isLast && rem == b) {
			if rem == 0 && !isFirst {
				return nil, false
			}
			c := l.chunks[i]
			if len(c)+len(s) > ropeMaxChunk {
				return nil, false
			}
			var sb strings.Builder
			sb.Grow(len(c) + len(s))
			sb.WriteString(c[:rem])
			sb.WriteString(s)
			sb.WriteString(c[rem:])
			nc := sb.String()
			ns := summarizeChunk(nc)
			nl := *l
			nl.chunks[i] = nc
			nl.chunkSum[i] = ns
			nl.summary = sumSummaries(nl.chunkSum[:nl.count])
			return &nl, true
		}
		rem -= b
	}
	return nil, false
}

func tryInsertInteriorInternal(n *ropeInternal, off uint32, s string, atStart, atEnd bool) (*ropeInternal, bool) {
	rem := off
	cnt := int(n.count)
	j := 0
	for j < cnt-1 && rem >= n.childSum[j].Bytes {
		rem -= n.childSum[j].Bytes
		j++
	}
	childStart := atStart && j == 0
	childEnd := atEnd && j == cnt-1
	if n.height == 1 {
		nl, ok := tryInsertInteriorLeaf(n.leaves[j], rem, s, childStart, childEnd)
		if !ok {
			return nil, false
		}
		nn := *n
		nn.leaves[j] = nl
		nn.childSum[j] = nl.summary
		nn.summary = sumSummaries(nn.childSum[:nn.count])
		return &nn, true
	}
	nc, ok := tryInsertInteriorInternal(n.nodes[j], rem, s, childStart, childEnd)
	if !ok {
		return nil, false
	}
	nn := *n
	nn.nodes[j] = nc
	nn.childSum[j] = nc.summary
	nn.summary = sumSummaries(nn.childSum[:nn.count])
	return &nn, true
}

func tryDeleteInterior(rt ropeTree, lo, hi uint32) (ropeTree, bool) {
	singleton := rt.singleChunk()
	if rt.height == 0 {
		nl, ok := tryDeleteInteriorLeaf(rt.leaf, lo, hi, singleton, true, true)
		if !ok {
			return ropeTree{}, false
		}
		return ropeTree{leaf: nl, height: 0}, true
	}
	nn, ok := tryDeleteInteriorInternal(rt.node, lo, hi, true, true)
	if !ok {
		return ropeTree{}, false
	}
	return ropeTree{node: nn, height: rt.height}, true
}

func tryDeleteInteriorLeaf(l *ropeLeaf, lo, hi uint32, singleton, atStart, atEnd bool) (*ropeLeaf, bool) {
	var pos uint32
	cnt := int(l.count)
	for i := range cnt {
		b := l.chunkSum[i].Bytes
		end := pos + b
		if lo < end {
			if hi > end {
				return nil, false
			}
			lLo := lo - pos
			lHi := hi - pos
			newLen := int(b) - int(lHi-lLo)
			if newLen <= 0 {
				return nil, false
			}
			isFirst := atStart && i == 0
			isLast := atEnd && i == cnt-1
			if !singleton && (newLen < ropeMinChunk || (lLo == 0 && !isFirst) || (lHi == b && !isLast)) {
				return nil, false
			}
			c := l.chunks[i]
			var sb strings.Builder
			sb.Grow(newLen)
			sb.WriteString(c[:lLo])
			sb.WriteString(c[lHi:])
			nc := sb.String()
			ns := summarizeChunk(nc)
			nl := *l
			nl.chunks[i] = nc
			nl.chunkSum[i] = ns
			nl.summary = sumSummaries(nl.chunkSum[:nl.count])
			return &nl, true
		}
		pos = end
	}
	return nil, false
}

func tryDeleteInteriorInternal(n *ropeInternal, lo, hi uint32, atStart, atEnd bool) (*ropeInternal, bool) {
	var pos uint32
	cnt := int(n.count)
	for j := range cnt {
		b := n.childSum[j].Bytes
		end := pos + b
		if lo < end {
			if hi > end {
				return nil, false
			}
			childStart := atStart && j == 0
			childEnd := atEnd && j == cnt-1
			if n.height == 1 {
				nl, ok := tryDeleteInteriorLeaf(n.leaves[j], lo-pos, hi-pos, false, childStart, childEnd)
				if !ok {
					return nil, false
				}
				nn := *n
				nn.leaves[j] = nl
				nn.childSum[j] = nl.summary
				nn.summary = sumSummaries(nn.childSum[:nn.count])
				return &nn, true
			}
			nc, ok := tryDeleteInteriorInternal(n.nodes[j], lo-pos, hi-pos, childStart, childEnd)
			if !ok {
				return nil, false
			}
			nn := *n
			nn.nodes[j] = nc
			nn.childSum[j] = nc.summary
			nn.summary = sumSummaries(nn.childSum[:nn.count])
			return &nn, true
		}
		pos = end
	}
	return nil, false
}

func tryReplaceInterior(rt ropeTree, lo, hi uint32, s string) (ropeTree, bool) {
	singleton := rt.singleChunk()
	if rt.height == 0 {
		nl, ok := tryReplaceInteriorLeaf(rt.leaf, lo, hi, s, singleton, true, true)
		if !ok {
			return ropeTree{}, false
		}
		return ropeTree{leaf: nl, height: 0}, true
	}
	nn, ok := tryReplaceInteriorInternal(rt.node, lo, hi, s, true, true)
	if !ok {
		return ropeTree{}, false
	}
	return ropeTree{node: nn, height: rt.height}, true
}

func tryReplaceInteriorLeaf(l *ropeLeaf, lo, hi uint32, s string, singleton, atStart, atEnd bool) (*ropeLeaf, bool) {
	var pos uint32
	cnt := int(l.count)
	for i := range cnt {
		b := l.chunkSum[i].Bytes
		end := pos + b
		if lo < end {
			if hi > end {
				return nil, false
			}
			lLo := lo - pos
			lHi := hi - pos
			newLen := int(b) - int(lHi-lLo) + len(s)
			if newLen <= 0 || newLen > ropeMaxChunk {
				return nil, false
			}
			isFirst := atStart && i == 0
			isLast := atEnd && i == cnt-1
			if !singleton && (newLen < ropeMinChunk || (lLo == 0 && !isFirst) || (lHi == b && !isLast)) {
				return nil, false
			}
			c := l.chunks[i]
			var sb strings.Builder
			sb.Grow(newLen)
			sb.WriteString(c[:lLo])
			sb.WriteString(s)
			sb.WriteString(c[lHi:])
			nc := sb.String()
			ns := summarizeChunk(nc)
			nl := *l
			nl.chunks[i] = nc
			nl.chunkSum[i] = ns
			nl.summary = sumSummaries(nl.chunkSum[:nl.count])
			return &nl, true
		}
		pos = end
	}
	return nil, false
}

func tryReplaceInteriorInternal(n *ropeInternal, lo, hi uint32, s string, atStart, atEnd bool) (*ropeInternal, bool) {
	var pos uint32
	cnt := int(n.count)
	for j := range cnt {
		b := n.childSum[j].Bytes
		end := pos + b
		if lo < end {
			if hi > end {
				return nil, false
			}
			childStart := atStart && j == 0
			childEnd := atEnd && j == cnt-1
			if n.height == 1 {
				nl, ok := tryReplaceInteriorLeaf(n.leaves[j], lo-pos, hi-pos, s, false, childStart, childEnd)
				if !ok {
					return nil, false
				}
				nn := *n
				nn.leaves[j] = nl
				nn.childSum[j] = nl.summary
				nn.summary = sumSummaries(nn.childSum[:nn.count])
				return &nn, true
			}
			nc, ok := tryReplaceInteriorInternal(n.nodes[j], lo-pos, hi-pos, s, childStart, childEnd)
			if !ok {
				return nil, false
			}
			nn := *n
			nn.nodes[j] = nc
			nn.childSum[j] = nc.summary
			nn.summary = sumSummaries(nn.childSum[:nn.count])
			return &nn, true
		}
		pos = end
	}
	return nil, false
}

// normalizeEdgeChunk ensures that after a split/delete leaves an edge chunk
// smaller than ropeMinChunk on a multi-chunk rope, it is coalesced with its
// neighbor so every chunk in a multi-chunk rope remains in [ropeMinChunk, ropeMaxChunk].
func normalizeEdgeChunk(rt ropeTree, atEnd bool) ropeTree {
	if rt.empty() || rt.singleChunk() {
		return rt
	}
	if atEnd {
		last := rt.lastChunk()
		if len(last) >= ropeMinChunk {
			return rt
		}
		rest, edge := splitRopeAt(rt, rt.summary().Bytes-uint32(len(last)))
		return joinRope(rest, edge)
	}
	first := rt.firstChunk()
	if len(first) >= ropeMinChunk {
		return rt
	}
	edge, rest := splitRopeAt(rt, uint32(len(first)))
	return joinRope(edge, rest)
}

func sumSummaries(xs []Summary) Summary {
	var s Summary
	for _, x := range xs {
		s.Bytes += x.Bytes
		s.Newlines += x.Newlines
		s.UTF16 += x.UTF16
	}
	return s
}

func makeLeafFromChunks(chunks []string) *ropeLeaf {
	l := &ropeLeaf{count: uint8(len(chunks))}
	for i, c := range chunks {
		cs := summarizeChunk(c)
		l.chunks[i] = c
		l.chunkSum[i] = cs
		l.summary = l.summary.add(cs)
	}
	return l
}

// buildRopeFromString builds a well-packed balanced rope from s in O(len(s)).
func buildRopeFromString(s string) ropeTree {
	if s == "" {
		return ropeTree{}
	}
	if len(s) <= ropeMaxChunk {
		l := &ropeLeaf{count: 1}
		cs := summarizeChunk(s)
		l.chunks[0] = s
		l.chunkSum[0] = cs
		l.summary = cs
		return ropeTree{leaf: l, height: 0}
	}
	chunks := splitStringIntoChunks(s)
	return buildRopeFromChunks(chunks)
}

func buildRopeFromChunks(chunks []string) ropeTree {
	if len(chunks) == 0 {
		return ropeTree{}
	}
	if len(chunks) <= ropeB {
		return ropeTree{leaf: makeLeafFromChunks(chunks), height: 0}
	}

	// Pack chunks into leaves so every leaf has ropeMinChild..ropeB chunks.
	nLeaves := (len(chunks) + ropeB - 1) / ropeB
	leaves := make([]*ropeLeaf, nLeaves)
	pos := 0
	for i := range nLeaves {
		rem := len(chunks) - pos
		remLeaves := nLeaves - i
		take := (rem + remLeaves - 1) / remLeaves
		leaves[i] = makeLeafFromChunks(chunks[pos : pos+take])
		pos += take
	}

	// Build height-1 internal nodes above leaves.
	nNodes := (len(leaves) + ropeB - 1) / ropeB
	nodes := make([]*ropeInternal, nNodes)
	pos = 0
	for i := range nNodes {
		rem := len(leaves) - pos
		remNodes := nNodes - i
		take := (rem + remNodes - 1) / remNodes
		nd := &ropeInternal{height: 1, count: uint8(take)}
		for k := range take {
			lf := leaves[pos+k]
			nd.leaves[k] = lf
			nd.childSum[k] = lf.summary
			nd.summary = nd.summary.add(lf.summary)
		}
		nodes[i] = nd
		pos += take
	}

	height := uint8(1)
	for len(nodes) > 1 {
		height++
		nextCount := (len(nodes) + ropeB - 1) / ropeB
		next := make([]*ropeInternal, nextCount)
		pos = 0
		for i := range nextCount {
			rem := len(nodes) - pos
			remNodes := nextCount - i
			take := (rem + remNodes - 1) / remNodes
			nd := &ropeInternal{height: height, count: uint8(take)}
			for k := range take {
				ch := nodes[pos+k]
				nd.nodes[k] = ch
				nd.childSum[k] = ch.summary
				nd.summary = nd.summary.add(ch.summary)
			}
			next[i] = nd
			pos += take
		}
		nodes = next
	}
	return ropeTree{node: nodes[0], height: height}
}

// splitStringIntoChunks slices s into non-empty chunks of at most ropeMaxChunk
// bytes (and >= ropeMinChunk when len(s) > ropeMaxChunk), never splitting valid
// UTF-8 rune boundaries or CRLF pairs.
func splitStringIntoChunks(s string) []string {
	if s == "" {
		return nil
	}
	if len(s) <= ropeMaxChunk {
		return []string{s}
	}
	est := len(s)/ropeTargetChunk + 2
	out := make([]string, 0, est)
	rem := s
	for len(rem) > ropeMaxChunk {
		var target int
		if len(rem) <= 2*ropeMaxChunk-16 {
			target = len(rem) / 2
		} else {
			target = ropeTargetChunk
		}
		cut := snapChunkSplit(rem, target)
		out = append(out, rem[:cut])
		rem = rem[cut:]
	}
	if rem != "" {
		out = append(out, rem)
	}
	return out
}

// snapChunkSplit finds a split point near target in (0, len(s)) that avoids
// splitting a valid UTF-8 rune or a "\r\n" pair while keeping the left piece
// within [1, ropeMaxChunk].
func snapChunkSplit(s string, target int) int {
	p := min(target, ropeMaxChunk)
	for p > 0 && !utf8.RuneStart(s[p]) {
		p--
	}
	if p == 0 {
		// Pathological invalid UTF-8 run of continuation bytes: advance to next
		// rune start within ropeMaxChunk or cut at target.
		for p = target; p < len(s) && p <= ropeMaxChunk && !utf8.RuneStart(s[p]); p++ {
		}
		if p >= len(s) || p > ropeMaxChunk {
			p = min(target, ropeMaxChunk)
		}
	}
	if p > 0 && p < len(s) && s[p-1] == '\r' && s[p] == '\n' {
		if p+1 < len(s) && p+1 <= ropeMaxChunk {
			p++
		} else if p > 1 {
			p--
		}
	}
	return p
}

// splitsUTF8Sequence reports whether concatenating a and b could complete a
// multi-byte UTF-8 rune across the chunk boundary.
func splitsUTF8Sequence(a, b string) bool {
	if len(a) == 0 || len(b) == 0 || utf8.RuneStart(b[0]) {
		return false
	}
	start := max(0, len(a)-3)
	for i := len(a) - 1; i >= start; i-- {
		if utf8.RuneStart(a[i]) {
			return a[i] >= 0xC0 && !utf8.FullRuneInString(a[i:])
		}
	}
	return false
}

// splitRopeAt persistently splits rt at byte offset off into two valid B+Trees
// covering [0, off) and [off, Bytes).
func splitRopeAt(rt ropeTree, off uint32) (left, right ropeTree) {
	if rt.empty() || off == 0 {
		return ropeTree{}, rt
	}
	if off >= rt.summary().Bytes {
		return rt, ropeTree{}
	}
	if rt.height == 0 {
		return splitRopeLeaf(rt.leaf, off)
	}

	n := rt.node
	childH := rt.height - 1
	rem := off
	j := 0
	for j < int(n.count)-1 && rem >= n.childSum[j].Bytes {
		rem -= n.childSum[j].Bytes
		j++
	}

	var childRT ropeTree
	if n.height == 1 {
		childRT = ropeTree{leaf: n.leaves[j], height: 0}
	} else {
		childRT = ropeTree{node: n.nodes[j], height: childH}
	}
	midL, midR := splitRopeAt(childRT, rem)

	var leftPart ropeTree
	if j == 1 {
		if n.height == 1 {
			leftPart = ropeTree{leaf: n.leaves[0], height: 0}
		} else {
			leftPart = ropeTree{node: n.nodes[0], height: childH}
		}
	} else if j >= 2 {
		ln := &ropeInternal{height: n.height, count: uint8(j)}
		for k := range j {
			ln.childSum[k] = n.childSum[k]
			ln.summary = ln.summary.add(n.childSum[k])
			if n.height == 1 {
				ln.leaves[k] = n.leaves[k]
			} else {
				ln.nodes[k] = n.nodes[k]
			}
		}
		leftPart = ropeTree{node: ln, height: n.height}
	}

	var rightPart ropeTree
	rc := int(n.count) - (j + 1)
	if rc == 1 {
		k := j + 1
		if n.height == 1 {
			rightPart = ropeTree{leaf: n.leaves[k], height: 0}
		} else {
			rightPart = ropeTree{node: n.nodes[k], height: childH}
		}
	} else if rc >= 2 {
		rn := &ropeInternal{height: n.height, count: uint8(rc)}
		for k := range rc {
			src := j + 1 + k
			rn.childSum[k] = n.childSum[src]
			rn.summary = rn.summary.add(n.childSum[src])
			if n.height == 1 {
				rn.leaves[k] = n.leaves[src]
			} else {
				rn.nodes[k] = n.nodes[src]
			}
		}
		rightPart = ropeTree{node: rn, height: n.height}
	}

	return joinRopeRaw(leftPart, midL), joinRopeRaw(midR, rightPart)
}

func splitRopeLeaf(l *ropeLeaf, off uint32) (left, right ropeTree) {
	rem := off
	j := 0
	for j < int(l.count) && rem >= l.chunkSum[j].Bytes {
		rem -= l.chunkSum[j].Bytes
		j++
	}
	if rem == 0 {
		// Exact chunk boundary between chunks[j-1] and chunks[j].
		var lt, rt ropeTree
		if j > 0 {
			ll := &ropeLeaf{count: uint8(j)}
			for k := range j {
				ll.chunks[k] = l.chunks[k]
				ll.chunkSum[k] = l.chunkSum[k]
				ll.summary = ll.summary.add(l.chunkSum[k])
			}
			lt = ropeTree{leaf: ll, height: 0}
		}
		if j < int(l.count) {
			rc := int(l.count) - j
			rl := &ropeLeaf{count: uint8(rc)}
			for k := range rc {
				rl.chunks[k] = l.chunks[j+k]
				rl.chunkSum[k] = l.chunkSum[j+k]
				rl.summary = rl.summary.add(l.chunkSum[j+k])
			}
			rt = ropeTree{leaf: rl, height: 0}
		}
		return lt, rt
	}

	// Split inside chunk j at rem (0 < rem < len(chunks[j])).
	c := l.chunks[j]
	cL, cR := c[:rem], c[rem:]
	sL, sR := summarizeChunk(cL), summarizeChunk(cR)

	ll := &ropeLeaf{count: uint8(j + 1)}
	for k := range j {
		ll.chunks[k] = l.chunks[k]
		ll.chunkSum[k] = l.chunkSum[k]
		ll.summary = ll.summary.add(l.chunkSum[k])
	}
	ll.chunks[j] = cL
	ll.chunkSum[j] = sL
	ll.summary = ll.summary.add(sL)

	rc := int(l.count) - j
	rl := &ropeLeaf{count: uint8(rc)}
	rl.chunks[0] = cR
	rl.chunkSum[0] = sR
	rl.summary = sR
	for k := 1; k < rc; k++ {
		src := j + k
		rl.chunks[k] = l.chunks[src]
		rl.chunkSum[k] = l.chunkSum[src]
		rl.summary = rl.summary.add(l.chunkSum[src])
	}

	return ropeTree{leaf: ll, height: 0}, ropeTree{leaf: rl, height: 0}
}

// joinRope joins left and right while enforcing all chunk-size, UTF-8, and CRLF
// boundary invariants at the join seam.
func joinRope(left, right ropeTree) ropeTree {
	if left.empty() {
		return right
	}
	if right.empty() {
		return left
	}
	a := left.lastChunk()
	b := right.firstChunk()
	needsFix := len(a)+len(b) <= ropeMaxChunk ||
		len(a) < ropeMinChunk || len(b) < ropeMinChunk ||
		(a[len(a)-1] == '\r' && b[0] == '\n') ||
		splitsUTF8Sequence(a, b)
	if !needsFix {
		return joinRopeRaw(left, right)
	}

	leftTrim, _ := splitRopeAt(left, left.summary().Bytes-uint32(len(a)))
	_, rightTrim := splitRopeAt(right, uint32(len(b)))
	var sb strings.Builder
	sb.Grow(len(a) + len(b))
	sb.WriteString(a)
	sb.WriteString(b)
	mid := buildRopeFromChunks(splitStringIntoChunks(sb.String()))
	return joinRope(joinRope(leftTrim, mid), rightTrim)
}

func joinRopeRaw(left, right ropeTree) ropeTree {
	if left.empty() {
		return right
	}
	if right.empty() {
		return left
	}
	if left.height == right.height {
		a, b, two := joinRopeSameHeight(left, right)
		if !two {
			return a
		}
		return newRopeRootPair(a, b)
	}
	if left.height > right.height {
		a, b, two := joinRopeRight(left, right)
		if !two {
			return a
		}
		return newRopeRootPair(a, b)
	}
	a, b, two := joinRopeLeft(left, right)
	if !two {
		return a
	}
	return newRopeRootPair(a, b)
}

func newRopeRootPair(a, b ropeTree) ropeTree {
	nr := &ropeInternal{height: a.height + 1, count: 2}
	nr.childSum[0] = a.summary()
	nr.childSum[1] = b.summary()
	nr.summary = nr.childSum[0].add(nr.childSum[1])
	if a.height == 0 {
		nr.leaves[0] = a.leaf
		nr.leaves[1] = b.leaf
	} else {
		nr.nodes[0] = a.node
		nr.nodes[1] = b.node
	}
	return ropeTree{node: nr, height: nr.height}
}

func joinRopeSameHeight(left, right ropeTree) (a, b ropeTree, two bool) {
	if left.height == 0 {
		ll, rl := left.leaf, right.leaf
		lc, rc := int(ll.count), int(rl.count)
		total := lc + rc
		if total <= ropeB {
			m := &ropeLeaf{count: uint8(total)}
			for k := range lc {
				m.chunks[k] = ll.chunks[k]
				m.chunkSum[k] = ll.chunkSum[k]
			}
			for k := range rc {
				m.chunks[lc+k] = rl.chunks[k]
				m.chunkSum[lc+k] = rl.chunkSum[k]
			}
			m.summary = ll.summary.add(rl.summary)
			return ropeTree{leaf: m, height: 0}, ropeTree{}, false
		}
		// Redistribute evenly so both leaves have >= ropeMinChild chunks.
		newL := total / 2
		newR := total - newL
		nl := &ropeLeaf{count: uint8(newL)}
		nr := &ropeLeaf{count: uint8(newR)}
		for k := range total {
			var ch string
			var cs Summary
			if k < lc {
				ch, cs = ll.chunks[k], ll.chunkSum[k]
			} else {
				ch, cs = rl.chunks[k-lc], rl.chunkSum[k-lc]
			}
			if k < newL {
				nl.chunks[k] = ch
				nl.chunkSum[k] = cs
				nl.summary = nl.summary.add(cs)
			} else {
				idx := k - newL
				nr.chunks[idx] = ch
				nr.chunkSum[idx] = cs
				nr.summary = nr.summary.add(cs)
			}
		}
		return ropeTree{leaf: nl, height: 0}, ropeTree{leaf: nr, height: 0}, true
	}

	ln, rn := left.node, right.node
	lc, rc := int(ln.count), int(rn.count)
	total := lc + rc
	if total <= ropeB {
		m := &ropeInternal{height: ln.height, count: uint8(total)}
		for k := range lc {
			m.childSum[k] = ln.childSum[k]
			if ln.height == 1 {
				m.leaves[k] = ln.leaves[k]
			} else {
				m.nodes[k] = ln.nodes[k]
			}
		}
		for k := range rc {
			m.childSum[lc+k] = rn.childSum[k]
			if ln.height == 1 {
				m.leaves[lc+k] = rn.leaves[k]
			} else {
				m.nodes[lc+k] = rn.nodes[k]
			}
		}
		m.summary = ln.summary.add(rn.summary)
		return ropeTree{node: m, height: m.height}, ropeTree{}, false
	}

	newL := total / 2
	newR := total - newL
	nl := &ropeInternal{height: ln.height, count: uint8(newL)}
	nr := &ropeInternal{height: ln.height, count: uint8(newR)}
	for k := range total {
		var cs Summary
		var lf *ropeLeaf
		var nd *ropeInternal
		if k < lc {
			cs, lf, nd = ln.childSum[k], ln.leaves[k], ln.nodes[k]
		} else {
			cs, lf, nd = rn.childSum[k-lc], rn.leaves[k-lc], rn.nodes[k-lc]
		}
		if k < newL {
			nl.childSum[k] = cs
			nl.leaves[k] = lf
			nl.nodes[k] = nd
			nl.summary = nl.summary.add(cs)
		} else {
			idx := k - newL
			nr.childSum[idx] = cs
			nr.leaves[idx] = lf
			nr.nodes[idx] = nd
			nr.summary = nr.summary.add(cs)
		}
	}
	return ropeTree{node: nl, height: nl.height}, ropeTree{node: nr, height: nr.height}, true
}

func joinRopeRight(left, right ropeTree) (a, b ropeTree, two bool) {
	ln := left.node
	last := int(ln.count) - 1
	var lastChild ropeTree
	if ln.height == 1 {
		lastChild = ropeTree{leaf: ln.leaves[last], height: 0}
	} else {
		lastChild = ropeTree{node: ln.nodes[last], height: ln.height - 1}
	}

	var c1, c2 ropeTree
	var split bool
	if lastChild.height == right.height {
		c1, c2, split = joinRopeSameHeight(lastChild, right)
	} else {
		c1, c2, split = joinRopeRight(lastChild, right)
	}

	if !split {
		nn := *ln
		nn.childSum[last] = c1.summary()
		if nn.height == 1 {
			nn.leaves[last] = c1.leaf
		} else {
			nn.nodes[last] = c1.node
		}
		nn.summary = sumSummaries(nn.childSum[:nn.count])
		return ropeTree{node: &nn, height: nn.height}, ropeTree{}, false
	}

	if ln.count < ropeB {
		nn := *ln
		nn.childSum[last] = c1.summary()
		nn.childSum[nn.count] = c2.summary()
		if nn.height == 1 {
			nn.leaves[last] = c1.leaf
			nn.leaves[nn.count] = c2.leaf
		} else {
			nn.nodes[last] = c1.node
			nn.nodes[nn.count] = c2.node
		}
		nn.count++
		nn.summary = sumSummaries(nn.childSum[:nn.count])
		return ropeTree{node: &nn, height: nn.height}, ropeTree{}, false
	}

	// Split 16 + 1 = 17 children into 8 + 9.
	const leftCnt = ropeB / 2
	const rightCnt = ropeB - leftCnt + 1
	nl := &ropeInternal{height: ln.height, count: leftCnt}
	nr := &ropeInternal{height: ln.height, count: rightCnt}
	for k := range leftCnt {
		nl.childSum[k] = ln.childSum[k]
		nl.leaves[k] = ln.leaves[k]
		nl.nodes[k] = ln.nodes[k]
		nl.summary = nl.summary.add(ln.childSum[k])
	}
	for k := range rightCnt - 2 {
		src := leftCnt + k
		nr.childSum[k] = ln.childSum[src]
		nr.leaves[k] = ln.leaves[src]
		nr.nodes[k] = ln.nodes[src]
		nr.summary = nr.summary.add(ln.childSum[src])
	}
	nr.childSum[rightCnt-2] = c1.summary()
	nr.childSum[rightCnt-1] = c2.summary()
	if ln.height == 1 {
		nr.leaves[rightCnt-2] = c1.leaf
		nr.leaves[rightCnt-1] = c2.leaf
	} else {
		nr.nodes[rightCnt-2] = c1.node
		nr.nodes[rightCnt-1] = c2.node
	}
	nr.summary = nr.summary.add(c1.summary()).add(c2.summary())
	return ropeTree{node: nl, height: nl.height}, ropeTree{node: nr, height: nr.height}, true
}

func joinRopeLeft(left, right ropeTree) (a, b ropeTree, two bool) {
	rn := right.node
	var firstChild ropeTree
	if rn.height == 1 {
		firstChild = ropeTree{leaf: rn.leaves[0], height: 0}
	} else {
		firstChild = ropeTree{node: rn.nodes[0], height: rn.height - 1}
	}

	var c1, c2 ropeTree
	var split bool
	if firstChild.height == left.height {
		c1, c2, split = joinRopeSameHeight(left, firstChild)
	} else {
		c1, c2, split = joinRopeLeft(left, firstChild)
	}

	if !split {
		nn := *rn
		nn.childSum[0] = c1.summary()
		if nn.height == 1 {
			nn.leaves[0] = c1.leaf
		} else {
			nn.nodes[0] = c1.node
		}
		nn.summary = sumSummaries(nn.childSum[:nn.count])
		return ropeTree{node: &nn, height: nn.height}, ropeTree{}, false
	}

	if rn.count < ropeB {
		nn := &ropeInternal{height: rn.height, count: rn.count + 1}
		nn.childSum[0] = c1.summary()
		nn.childSum[1] = c2.summary()
		if rn.height == 1 {
			nn.leaves[0] = c1.leaf
			nn.leaves[1] = c2.leaf
		} else {
			nn.nodes[0] = c1.node
			nn.nodes[1] = c2.node
		}
		for k := 1; k < int(rn.count); k++ {
			nn.childSum[k+1] = rn.childSum[k]
			nn.leaves[k+1] = rn.leaves[k]
			nn.nodes[k+1] = rn.nodes[k]
		}
		nn.summary = sumSummaries(nn.childSum[:nn.count])
		return ropeTree{node: nn, height: nn.height}, ropeTree{}, false
	}

	// Split 1 + 16 = 17 children into 8 + 9.
	const leftCnt = ropeB / 2
	const rightCnt = ropeB - leftCnt + 1
	nl := &ropeInternal{height: rn.height, count: leftCnt}
	nr := &ropeInternal{height: rn.height, count: rightCnt}
	nl.childSum[0] = c1.summary()
	nl.childSum[1] = c2.summary()
	if rn.height == 1 {
		nl.leaves[0] = c1.leaf
		nl.leaves[1] = c2.leaf
	} else {
		nl.nodes[0] = c1.node
		nl.nodes[1] = c2.node
	}
	nl.summary = c1.summary().add(c2.summary())
	for k := 2; k < leftCnt; k++ {
		src := k - 1
		nl.childSum[k] = rn.childSum[src]
		nl.leaves[k] = rn.leaves[src]
		nl.nodes[k] = rn.nodes[src]
		nl.summary = nl.summary.add(rn.childSum[src])
	}
	for k := range rightCnt {
		src := (leftCnt - 1) + k
		nr.childSum[k] = rn.childSum[src]
		nr.leaves[k] = rn.leaves[src]
		nr.nodes[k] = rn.nodes[src]
		nr.summary = nr.summary.add(rn.childSum[src])
	}
	return ropeTree{node: nl, height: nl.height}, ropeTree{node: nr, height: nr.height}, true
}

// --- Low-level chunk scanning helpers ---

func loadLE64String(s string, i int) uint64 {
	b := s[i:]
	_ = b[7]
	return uint64(b[0]) | uint64(b[1])<<8 | uint64(b[2])<<16 | uint64(b[3])<<24 |
		uint64(b[4])<<32 | uint64(b[5])<<40 | uint64(b[6])<<48 | uint64(b[7])<<56
}

// ropeLineBreak returns the length in bytes of the UAX #14 hard line break at
// s[i], or 0 if none starts there. Matches internal/grapheme.LineBreak.
func ropeLineBreak(s string, i int) int {
	switch s[i] {
	case '\n', '\v', '\f':
		return 1
	case '\r':
		if i+1 < len(s) && s[i+1] == '\n' {
			return 2
		}
		return 1
	case 0xC2:
		if i+1 < len(s) && s[i+1] == 0x85 {
			return 2
		}
	case 0xE2:
		if i+2 < len(s) && s[i+1] == 0x80 && (s[i+2] == 0xA8 || s[i+2] == 0xA9) {
			return 3
		}
	}
	return 0
}

// summarizeChunk computes byte length, hard line-break count, and UTF-16 code
// unit count of s in one pass with an 8-byte SWAR fast path for printable ASCII.
func summarizeChunk(s string) Summary {
	n := len(s)
	var newlines, u16 uint32
	i := 0
	for n-i >= 8 {
		w := loadLE64String(s, i)
		if (w&0x8080808080808080) == 0 && ((w-0x0E0E0E0E0E0E0E0E)&^w&0x8080808080808080) == 0 {
			u16 += 8
			i += 8
			continue
		}
		break
	}
	for i < n {
		if n-i >= 8 {
			w := loadLE64String(s, i)
			if (w&0x8080808080808080) == 0 && ((w-0x0E0E0E0E0E0E0E0E)&^w&0x8080808080808080) == 0 {
				u16 += 8
				i += 8
				continue
			}
		}
		b := s[i]
		if b < utf8.RuneSelf {
			if b == '\r' {
				newlines++
				if i+1 < n && s[i+1] == '\n' {
					u16 += 2
					i += 2
					continue
				}
				u16++
				i++
				continue
			}
			if b == '\n' || b == '\v' || b == '\f' {
				newlines++
			}
			u16++
			i++
			continue
		}
		if b == 0xC2 && i+1 < n && s[i+1] == 0x85 {
			newlines++
			u16++
			i += 2
			continue
		}
		if b == 0xE2 && i+2 < n && s[i+1] == 0x80 && (s[i+2] == 0xA8 || s[i+2] == 0xA9) {
			newlines++
			u16++
			i += 3
			continue
		}
		r, sz := utf8.DecodeRuneInString(s[i:])
		if r > 0xFFFF {
			u16 += 2
		} else {
			u16++
		}
		i += sz
	}
	return Summary{
		Bytes:    uint32(n),
		Newlines: newlines,
		UTF16:    u16,
	}
}

// countBreaksEndingBy counts how many hard line breaks in s end at or before off.
func countBreaksEndingBy(s string, off int) int {
	cnt := 0
	i := 0
	for i < off {
		if off-i >= 8 {
			w := loadLE64String(s, i)
			if (w&0x8080808080808080) == 0 && ((w-0x0E0E0E0E0E0E0E0E)&^w&0x8080808080808080) == 0 {
				i += 8
				continue
			}
		}
		if n := ropeLineBreak(s, i); n > 0 {
			if i+n <= off {
				cnt++
			}
			i += n
			continue
		}
		i++
	}
	return cnt
}

// nthBreakInChunk returns the start offset and byte length of the 1-indexed
// k-th hard line break in s.
func nthBreakInChunk(s string, k int) (at, length int) {
	seen := 0
	n := len(s)
	i := 0
	for i < n {
		if n-i >= 8 {
			w := loadLE64String(s, i)
			if (w&0x8080808080808080) == 0 && ((w-0x0E0E0E0E0E0E0E0E)&^w&0x8080808080808080) == 0 {
				i += 8
				continue
			}
		}
		if bl := ropeLineBreak(s, i); bl > 0 {
			seen++
			if seen == k {
				return i, bl
			}
			i += bl
			continue
		}
		i++
	}
	return n, 0
}

func chunkByteToUTF16(s string, off int) int {
	u16 := 0
	i := 0
	for i < off {
		b := s[i]
		if b < utf8.RuneSelf {
			u16++
			i++
			continue
		}
		r, sz := utf8.DecodeRuneInString(s[i:])
		if i+sz > off {
			break
		}
		if r > 0xFFFF {
			u16 += 2
		} else {
			u16++
		}
		i += sz
	}
	return u16
}

func chunkUTF16ToByte(s string, targetU16 int) int {
	rem := targetU16
	i := 0
	n := len(s)
	for i < n && rem > 0 {
		b := s[i]
		if b < utf8.RuneSelf {
			rem--
			i++
			continue
		}
		r, sz := utf8.DecodeRuneInString(s[i:])
		units := 1
		if r > 0xFFFF {
			units = 2
		}
		if rem < units {
			break
		}
		rem -= units
		i += sz
	}
	return i
}

// Validate checks all B+Tree balance, chunk-size, UTF-8/CRLF boundary, and
// aggregate summary invariants, returning an error if any violation is found.
func (r *Rope) Validate() error {
	if r == nil || r.tree.empty() {
		return nil
	}
	singleton := r.tree.singleChunk()
	var prevChunk string
	checkLeaf := func(l *ropeLeaf, isRoot bool) (Summary, error) {
		minC := ropeMinChild
		if isRoot {
			minC = 1
		}
		if int(l.count) < minC || int(l.count) > ropeB {
			return Summary{}, fmt.Errorf("sumtree.Rope: leaf count %d outside [%d,%d]", l.count, minC, ropeB)
		}
		var total Summary
		for i := range int(l.count) {
			c := l.chunks[i]
			if len(c) == 0 || len(c) > ropeMaxChunk {
				return Summary{}, fmt.Errorf("sumtree.Rope: chunk length %d outside [1,%d]", len(c), ropeMaxChunk)
			}
			if !singleton && len(c) < ropeMinChunk {
				return Summary{}, fmt.Errorf("sumtree.Rope: multi-chunk rope has undersized chunk len=%d (<%d)", len(c), ropeMinChunk)
			}
			if prevChunk != "" {
				if prevChunk[len(prevChunk)-1] == '\r' && c[0] == '\n' {
					return Summary{}, fmt.Errorf("sumtree.Rope: CRLF split across chunk boundary")
				}
				if splitsUTF8Sequence(prevChunk, c) {
					return Summary{}, fmt.Errorf("sumtree.Rope: UTF-8 rune split across chunk boundary")
				}
			}
			prevChunk = c
			want := summarizeChunk(c)
			if want != l.chunkSum[i] {
				return Summary{}, fmt.Errorf("sumtree.Rope: chunk summary mismatch: got %+v, want %+v", l.chunkSum[i], want)
			}
			total = total.add(want)
		}
		if total != l.summary {
			return Summary{}, fmt.Errorf("sumtree.Rope: leaf summary mismatch: got %+v, want %+v", l.summary, total)
		}
		return total, nil
	}

	var checkNode func(n *ropeInternal, wantH uint8, isRoot bool) (Summary, error)
	checkNode = func(n *ropeInternal, wantH uint8, isRoot bool) (Summary, error) {
		if n.height != wantH {
			return Summary{}, fmt.Errorf("sumtree.Rope: node height %d != expected %d", n.height, wantH)
		}
		minC := ropeMinChild
		if isRoot {
			minC = 2
		}
		if int(n.count) < minC || int(n.count) > ropeB {
			return Summary{}, fmt.Errorf("sumtree.Rope: internal count %d outside [%d,%d]", n.count, minC, ropeB)
		}
		var total Summary
		for i := range int(n.count) {
			var cs Summary
			var err error
			if n.height == 1 {
				cs, err = checkLeaf(n.leaves[i], false)
			} else {
				cs, err = checkNode(n.nodes[i], wantH-1, false)
			}
			if err != nil {
				return Summary{}, err
			}
			if cs != n.childSum[i] {
				return Summary{}, fmt.Errorf("sumtree.Rope: internal child %d summary mismatch: got %+v, want %+v", i, n.childSum[i], cs)
			}
			total = total.add(cs)
		}
		if total != n.summary {
			return Summary{}, fmt.Errorf("sumtree.Rope: internal summary mismatch: got %+v, want %+v", n.summary, total)
		}
		return total, nil
	}

	if r.tree.height == 0 {
		if r.tree.node != nil || r.tree.leaf == nil {
			return fmt.Errorf("sumtree.Rope: invalid height-0 root pointers")
		}
		_, err := checkLeaf(r.tree.leaf, true)
		return err
	}
	if r.tree.leaf != nil || r.tree.node == nil {
		return fmt.Errorf("sumtree.Rope: invalid internal root pointers")
	}
	_, err := checkNode(r.tree.node, r.tree.height, true)
	return err
}
