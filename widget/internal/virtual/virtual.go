// Package virtual is the arithmetic of a list that lays out only the rows
// in view: which rows a window over the list reaches, where each row
// starts when only some have been measured, and how far the row a window
// started on has moved since, so that what is in view can stay in place.
// It knows rows by index and key and sizes along the list's axis only;
// building, laying out and painting them is its caller's.
package virtual

import (
	"math"
	"slices"

	"github.com/ironpark/ggui/internal/xutil"
	"github.com/ironpark/ggui/sumtree"
)

// Fixed returns the rows [first, last) of n, each pitch apart (a row's
// size and the gap after it), that a window of extent starting at at
// reaches.
func Fixed(n int, pitch, at, extent float64) (first, last int) {
	if n <= 0 || !(pitch > 0) {
		return 0, max(n, 0)
	}
	first = clampIndex(math.Floor(at/pitch), 0, n)
	if math.IsInf(extent, 1) {
		return first, n
	}
	last = clampIndex(math.Ceil((at+extent)/pitch), first, n)
	return first, last
}

// clampIndex converts v to an int in [lo, hi] without overflowing on Inf, NaN,
// or values outside [lo, hi].
func clampIndex(v float64, lo, hi int) int {
	if math.IsNaN(v) || v <= float64(lo) {
		return lo
	}
	if v >= float64(hi) {
		return hi
	}
	return xutil.Clamp(int(v), lo, hi)
}

type pendingMeasure struct {
	index int
	size  float64
}

// Estimate places rows of any size: each at the size it had when last
// measured, and the rest at an estimate, until they are. It keeps the row
// a window last started on, its anchor, to tell how far that row has moved
// as the sizes above it came to be known. The zero Estimate is ready to
// use.
//
// Internally, Estimate is backed by a sparse run-length-encoded
// [sumtree.ExtentTree] so unmeasured rows require sub-kilobyte storage even
// at 1,000,000+ rows, repeated updates accumulate zero floating-point drift,
// and dynamic splices run in O(log N).
type Estimate[K comparable] struct {
	measured      map[K]float64 // main-axis size, by key
	measuredSpare map[K]float64 // spare map swapped and reused by KeysChanged

	tree     sumtree.ExtentTree
	placed   bool
	estimate float64 // as last placed
	gap      float64

	// measuredIdx maps keys seen during the last Place rebuild (or resolved
	// incrementally via pendingKeys) to their unique index (-1 if a key
	// appeared more than once), allowing index-less Measure updates to apply
	// in O(log N) without rebuilding the tree.
	measuredIdx map[K]int
	pending     []pendingMeasure
	pendingKeys []K  // unindexed keys queued by Measure, resolved on Place
	lastRowAt   int  // most recent index returned by RowAt, used as scan hint
	dirty       bool // tree must be rebuilt from keys on the next Place

	anchored bool
	anchor   K       // the row at the window's start
	anchorI  int     // its index when anchored, where Moved looks first
	anchorAt float64 // where it started
}

// Measure records the size of the row k, and reports whether it differs
// from the size the last Place gave it, so that the rows need placing
// again. MeasureAt is the same for a row whose index is known, and lets
// the next Place update only that row in O(log N).
func (e *Estimate[K]) Measure(k K, size float64) (changed bool) {
	if e.measured == nil {
		e.measured = map[K]float64{}
	}
	was, ok := e.measured[k]
	if !ok {
		was = e.estimate
	}
	e.measured[k] = size
	changed = size != was
	if !e.placed || e.dirty {
		return changed
	}
	if idx, known := e.measuredIdx[k]; known {
		if idx < 0 {
			if changed || !ok {
				e.dirty = true
				e.pending = e.pending[:0]
				clear(e.pendingKeys)
				e.pendingKeys = e.pendingKeys[:0]
			}
			return changed
		}
		if idx < e.tree.Len() && (changed || !ok) {
			e.pending = append(e.pending, pendingMeasure{index: idx, size: size})
		}
		return changed
	}
	if changed || !ok {
		e.pendingKeys = append(e.pendingKeys, k)
	}
	return changed
}

// MeasureAt is Measure for the row at index i of the keys the next Place
// is given.
func (e *Estimate[K]) MeasureAt(i int, k K, size float64) (changed bool) {
	if e.measured == nil {
		e.measured = map[K]float64{}
	}
	was, ok := e.measured[k]
	if !ok {
		was = e.estimate
	}
	e.measured[k] = size
	changed = size != was
	if !e.placed || e.dirty {
		return changed
	}
	if i >= 0 && i < e.tree.Len() {
		if changed || !ok {
			e.pending = append(e.pending, pendingMeasure{index: i, size: size})
		}
		if e.measuredIdx != nil {
			if prev, exists := e.measuredIdx[k]; !exists {
				e.measuredIdx[k] = i
			} else if prev != i {
				e.measuredIdx[k] = -1
			}
		}
		return changed
	}
	if changed || !ok {
		e.pendingKeys = append(e.pendingKeys, k)
	}
	return changed
}

// resolvePendingKeys locates keys queued by index-less Measure calls inside
// keys via an O(visible) cursor/anchor-window scan and updates the ExtentTree
// in O(log N) per key. Returns false if any key cannot be resolved locally
// (or is duplicated), signaling Place to fall back to rebuild.
func (e *Estimate[K]) resolvePendingKeys(keys []K, keyIdx map[K]int) bool {
	n := len(keys)
	m := len(e.pendingKeys)
	if m == 0 {
		return true
	}
	if keyIdx != nil {
		if e.measuredIdx == nil {
			e.measuredIdx = make(map[K]int, m)
		}
		for _, k := range e.pendingKeys {
			idx, ok := keyIdx[k]
			if !ok || idx < 0 || idx >= n {
				return false
			}
			e.measuredIdx[k] = idx
			e.tree.MeasureAt(idx, e.measured[k])
		}
		clear(e.pendingKeys)
		e.pendingKeys = e.pendingKeys[:0]
		return true
	}
	if n > 256 && m > n/4 {
		return false
	}
	if e.measuredIdx == nil {
		e.measuredIdx = make(map[K]int, m)
	}
	if n <= 256 {
		for _, k := range e.pendingKeys {
			if idx, ok := e.measuredIdx[k]; ok {
				if idx < 0 {
					return false
				}
				if idx < n && keys[idx] == k {
					e.tree.MeasureAt(idx, e.measured[k])
					continue
				}
			}
			found := -1
			for i, cand := range keys {
				if cand == k {
					if found >= 0 {
						e.measuredIdx[k] = -1
						return false
					}
					found = i
				}
			}
			if found < 0 {
				return false
			}
			e.measuredIdx[k] = found
			e.tree.MeasureAt(found, e.measured[k])
		}
		clear(e.pendingKeys)
		e.pendingKeys = e.pendingKeys[:0]
		return true
	}

	hint := e.lastRowAt
	if hint < 0 || hint >= n {
		if e.anchored && e.anchorI >= 0 && e.anchorI < n {
			hint = e.anchorI
		} else {
			hint = 0
		}
	}
	window := max(128, 4*m)
	cursor := hint
	for _, k := range e.pendingKeys {
		if idx, ok := e.measuredIdx[k]; ok {
			if idx < 0 {
				return false
			}
			if idx < n && keys[idx] == k {
				e.tree.MeasureAt(idx, e.measured[k])
				cursor = idx + 1
				continue
			}
		}
		found := -1
		fwdEnd := min(n, cursor+window)
		for i := cursor; i < fwdEnd; i++ {
			if keys[i] == k {
				found = i
				break
			}
		}
		if found < 0 {
			lo := max(0, hint-window)
			hi := min(cursor, hint+window)
			for i := hi - 1; i >= lo; i-- {
				if keys[i] == k {
					found = i
					break
				}
			}
		}
		if found < 0 && e.anchored && e.anchorI >= 0 && e.anchorI < n && e.anchorI != hint {
			lo := max(0, e.anchorI-window)
			hi := min(n, e.anchorI+window)
			for i := lo; i < hi; i++ {
				if keys[i] == k {
					found = i
					break
				}
			}
		}
		if found < 0 {
			return false
		}
		e.measuredIdx[k] = found
		e.tree.MeasureAt(found, e.measured[k])
		cursor = found + 1
	}
	clear(e.pendingKeys)
	e.pendingKeys = e.pendingKeys[:0]
	return true
}

// Place works out where each row of keys starts, at the sizes measured and
// estimate for the rest, with gap after each. It takes keys to be the ones
// it was given last unless KeysChanged was called since, and updates only
// rows measured differently since the last Place: a caller whose rows
// changed calls KeysChanged before placing them.
func (e *Estimate[K]) Place(keys []K, estimate, gap float64) {
	e.PlaceWithIndex(keys, nil, estimate, gap)
}

// PlaceWithIndex is [Estimate.Place] with an optional O(1) unique key->index
// map. When keyIdx is non-nil and far fewer rows are measured than len(keys),
// rebuild populates the sparse ExtentTree in O(measured * log N) instead of
// scanning all len(keys).
func (e *Estimate[K]) PlaceWithIndex(keys []K, keyIdx map[K]int, estimate, gap float64) {
	if !e.placed || e.dirty || len(keys) != e.tree.Len() {
		e.rebuild(keys, keyIdx, estimate, gap)
		return
	}
	e.estimate = estimate
	e.gap = gap
	e.tree.SetEstimateGap(estimate, gap)
	e.flushPending()
	if len(e.pendingKeys) > 0 && !e.resolvePendingKeys(keys, keyIdx) {
		e.rebuild(keys, keyIdx, estimate, gap)
	}
}

func (e *Estimate[K]) flushPending() {
	if len(e.pending) == 0 {
		return
	}
	n := e.tree.Len()
	for _, p := range e.pending {
		i := p.index
		if i < 0 || i >= n {
			continue
		}
		e.tree.MeasureAt(i, p.size)
	}
	e.pending = e.pending[:0]
}

func (e *Estimate[K]) rebuild(keys []K, keyIdx map[K]int, estimate, gap float64) {
	n := len(keys)
	e.placed = true
	e.dirty = false
	e.pending = e.pending[:0]
	clear(e.pendingKeys)
	e.pendingKeys = e.pendingKeys[:0]
	e.estimate = estimate
	e.gap = gap
	e.tree.Reset(n, estimate, gap)
	if e.measuredIdx != nil {
		clear(e.measuredIdx)
	}
	if len(e.measured) == 0 || n == 0 {
		return
	}
	if e.measuredIdx == nil {
		e.measuredIdx = make(map[K]int, len(e.measured))
	}
	if keyIdx != nil && len(e.measured)*4 < n {
		for k, sz := range e.measured {
			if i, ok := keyIdx[k]; ok && i >= 0 && i < n {
				e.tree.MeasureAt(i, sz)
				e.measuredIdx[k] = i
			}
		}
		return
	}
	for i, k := range keys {
		if sz, ok := e.measured[k]; ok {
			e.tree.MeasureAt(i, sz)
			if _, dup := e.measuredIdx[k]; dup {
				e.measuredIdx[k] = -1
			} else {
				e.measuredIdx[k] = i
			}
		}
	}
}

// Splice updates the underlying ExtentTree by removing delCount rows starting
// at idx and inserting insCount unmeasured rows in O(log N).
func (e *Estimate[K]) Splice(idx, delCount, insCount int) {
	if !e.placed || e.dirty {
		e.dirty = true
		return
	}
	e.flushPending()
	e.tree.Splice(idx, delCount, insCount)
	if e.measuredIdx != nil {
		clear(e.measuredIdx)
	}
}

// Append appends k unmeasured rows to the end of the ExtentTree in O(log N).
func (e *Estimate[K]) Append(k int) {
	if !e.placed || e.dirty {
		e.dirty = true
		return
	}
	e.flushPending()
	e.tree.Append(k)
}

// Prepend prepends k unmeasured rows to the start of the ExtentTree in O(log N).
func (e *Estimate[K]) Prepend(k int) {
	if !e.placed || e.dirty {
		e.dirty = true
		return
	}
	e.flushPending()
	e.tree.Prepend(k)
	if e.measuredIdx != nil {
		clear(e.measuredIdx)
	}
}

// DropPrefix removes the first k rows from the ExtentTree in O(log N).
func (e *Estimate[K]) DropPrefix(k int) {
	if !e.placed || e.dirty {
		e.dirty = true
		return
	}
	e.flushPending()
	e.tree.DropPrefix(k)
	if e.measuredIdx != nil {
		clear(e.measuredIdx)
	}
}

// SplicePositional updates a positional (0..N-1) list from oldLen to newLen
// in O(log N) without rebuilding the ExtentTree or scanning all keys.
func (e *Estimate[K]) SplicePositional(oldLen, newLen int, dropKey func(int) K) {
	if newLen < oldLen && len(e.measured) > 0 {
		switch {
		case newLen <= 0:
			clear(e.measured)
			clear(e.measuredIdx)
		case oldLen-newLen <= len(e.measured):
			for i := newLen; i < oldLen; i++ {
				k := dropKey(i)
				delete(e.measured, k)
				delete(e.measuredIdx, k)
			}
		case len(e.measuredIdx) == len(e.measured):
			for k, idx := range e.measuredIdx {
				if idx >= newLen {
					delete(e.measured, k)
					delete(e.measuredIdx, k)
				}
			}
		default:
			e.dirty = true
		}
	}
	if !e.placed || e.dirty || e.tree.Len() != oldLen {
		e.dirty = true
		return
	}
	if newLen > oldLen {
		e.tree.Append(newLen - oldLen)
	} else if newLen < oldLen {
		e.tree.Splice(newLen, oldLen-newLen, 0)
	}
}

// SetMarker sets or clears the boolean marker bit (e.g. sticky header flag) at row i.
func (e *Estimate[K]) SetMarker(i int, on bool) {
	if !e.placed || i < 0 || i >= e.tree.Len() {
		return
	}
	e.tree.SetMarker(i, on)
}

// MarkerBefore returns the greatest row index <= i with its marker bit set, or -1.
func (e *Estimate[K]) MarkerBefore(i int) int {
	if !e.placed {
		return -1
	}
	return e.tree.MarkerBefore(i)
}

// MarkerAfter returns the least row index > i with its marker bit set, or -1.
func (e *Estimate[K]) MarkerAfter(i int) int {
	if !e.placed {
		return -1
	}
	return e.tree.MarkerAfter(i)
}

// Start returns where row i starts as last placed, and, at i equal to the
// count of rows, the end of the last plus its gap. It is false for an i
// out of that range.
func (e *Estimate[K]) Start(i int) (float64, bool) {
	if !e.placed {
		return 0, false
	}
	return e.tree.Start(i)
}

// Total is the length of the rows as last placed, without the gap after
// the last.
func (e *Estimate[K]) Total() float64 {
	if !e.placed {
		return 0
	}
	return e.tree.Total()
}

// RowAt returns the row that reaches past v: the first whose end, with the
// gap after it, is beyond v.
func (e *Estimate[K]) RowAt(v float64) int {
	n := e.tree.Len()
	if !e.placed || n == 0 {
		return 0
	}
	if math.IsNaN(v) {
		return n
	}
	pos := e.tree.RowAt(v)
	e.lastRowAt = pos
	return pos
}

// Moved returns how far the anchor has moved since it was set, as keys
// are placed now: 0 when there is none, or it is no longer among them.
func (e *Estimate[K]) Moved(keys []K) float64 {
	return e.MovedWith(keys, nil)
}

// MovedWith is [Estimate.Moved] using an optional O(1) indexOf lookup before
// falling back to a linear scan of keys.
func (e *Estimate[K]) MovedWith(keys []K, indexOf func(K) int) float64 {
	if !e.anchored || !e.placed {
		return 0
	}
	i := e.anchorI
	if i < 0 || i >= len(keys) || keys[i] != e.anchor {
		if indexOf != nil {
			i = indexOf(e.anchor)
		} else {
			i = slices.Index(keys, e.anchor)
		}
		if i < 0 {
			return 0
		}
		e.anchorI = i
	}
	if i >= e.tree.Len() {
		return 0
	}
	at, _ := e.Start(i)
	return at - e.anchorAt
}

// TakeMoved returns Moved and forgets the anchor.
func (e *Estimate[K]) TakeMoved(keys []K) float64 {
	return e.TakeMovedWith(keys, nil)
}

// TakeMovedWith returns MovedWith and forgets the anchor.
func (e *Estimate[K]) TakeMovedWith(keys []K, indexOf func(K) int) float64 {
	d := e.MovedWith(keys, indexOf)
	e.anchored = false
	return d
}

// Anchor makes the row at v, of keys as last placed, the one Moved
// measures from.
func (e *Estimate[K]) Anchor(keys []K, v float64) {
	a := e.RowAt(v)
	if !e.placed || a >= len(keys) || a >= e.tree.Len() {
		e.anchored = false
		return
	}
	at, _ := e.Start(a)
	e.anchored, e.anchor, e.anchorI, e.anchorAt = true, keys[a], a, at
}

// KeysChanged tells the estimate the rows are now keys: the next Place
// works out every row's start afresh, and the sizes of rows no longer
// among keys are forgotten.
func (e *Estimate[K]) KeysChanged(keys []K) {
	e.KeysChangedIndex(keys, nil)
}

// KeysChangedIndex is [Estimate.KeysChanged] with an optional unique
// key->index map. When keyIdx is non-nil and len(measured) is smaller than
// len(keys), stale keys are pruned in O(measured) without scanning len(keys).
func (e *Estimate[K]) KeysChangedIndex(keys []K, keyIdx map[K]int) {
	e.dirty = true
	e.pending = e.pending[:0]
	clear(e.pendingKeys)
	e.pendingKeys = e.pendingKeys[:0]
	if e.measuredIdx != nil {
		clear(e.measuredIdx)
	}
	if len(e.measured) == 0 {
		return
	}
	if len(keys) == 0 {
		clear(e.measured)
		return
	}
	if keyIdx != nil && len(e.measured)*2 < len(keys) {
		for k := range e.measured {
			if _, ok := keyIdx[k]; !ok {
				delete(e.measured, k)
			}
		}
		return
	}
	keep := e.measuredSpare
	if keep == nil {
		keep = make(map[K]float64, min(len(e.measured), len(keys)))
	} else {
		clear(keep)
	}
	for _, k := range keys {
		if v, ok := e.measured[k]; ok {
			keep[k] = v
		}
	}
	clear(e.measured)
	e.measured, e.measuredSpare = keep, e.measured
}
