// Package virtual is the arithmetic of a list that lays out only the rows
// in view: which rows a window over the list reaches, where each row
// starts when only some have been measured, and how far the row a window
// started on has moved since, so that what is in view can stay in place.
// It knows rows by index and key and sizes along the list's axis only;
// building, laying out and painting them is its caller's.
package virtual

import (
	"math"
	"math/bits"
	"slices"

	"github.com/ironpark/ggui/internal/xutil"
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

type bitNode struct {
	sum   float64
	count int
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
type Estimate[K comparable] struct {
	measured      map[K]float64 // main-axis size, by key
	measuredSpare map[K]float64 // spare map swapped and reused by KeysChanged

	// Fenwick tree (1-indexed, length n+1) storing prefix sums of measured
	// row sizes and counts of measured rows. Because estimate and gap are
	// folded in analytically during queries, Start(i) and RowAt(v) are
	// O(log N), Total() is O(1), MeasureAt updates are O(log N), and
	// estimate/gap changes are O(1).
	tree       []bitNode
	rowVal     []float64
	rowHas     []bool
	n          int
	placed     bool
	totalSum   float64
	totalCount int
	estimate   float64 // as last placed
	gap        float64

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
		if idx < e.n && (changed || !ok) {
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
	if i >= 0 && i < e.n {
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

// applyIndex updates row i's measured size in the Fenwick tree in O(log N).
func (e *Estimate[K]) applyIndex(i int, size float64) {
	var deltaSum float64
	var deltaCnt int
	if e.rowHas[i] {
		deltaSum = size - e.rowVal[i]
	} else {
		e.rowHas[i] = true
		deltaSum = size
		deltaCnt = 1
	}
	e.rowVal[i] = size
	if deltaSum != 0 || deltaCnt != 0 {
		e.totalSum += deltaSum
		e.totalCount += deltaCnt
		for idx := i + 1; idx <= e.n; idx += idx & -idx {
			e.tree[idx].sum += deltaSum
			e.tree[idx].count += deltaCnt
		}
	}
}

// resolvePendingKeys locates keys queued by index-less Measure calls inside
// keys via an O(visible) cursor/anchor-window scan and updates the Fenwick
// tree in O(log N) per key. Returns false if any key cannot be resolved
// locally (or is duplicated), signaling Place to fall back to rebuild.
func (e *Estimate[K]) resolvePendingKeys(keys []K) bool {
	n := len(keys)
	m := len(e.pendingKeys)
	if m == 0 {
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
					e.applyIndex(idx, e.measured[k])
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
			e.applyIndex(found, e.measured[k])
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
				e.applyIndex(idx, e.measured[k])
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
		e.applyIndex(found, e.measured[k])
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
	if !e.placed || e.dirty || len(keys) != e.n {
		e.rebuild(keys, estimate, gap)
		return
	}
	e.estimate = estimate
	e.gap = gap
	if len(e.pendingKeys) > 0 && !e.resolvePendingKeys(keys) {
		e.rebuild(keys, estimate, gap)
		return
	}
	if len(e.pending) == 0 {
		return
	}
	for _, p := range e.pending {
		i := p.index
		if i < 0 || i >= e.n {
			continue
		}
		e.applyIndex(i, p.size)
	}
	e.pending = e.pending[:0]
}

func (e *Estimate[K]) rebuild(keys []K, estimate, gap float64) {
	n := len(keys)
	e.n = n
	e.placed = true
	e.dirty = false
	e.pending = e.pending[:0]
	clear(e.pendingKeys)
	e.pendingKeys = e.pendingKeys[:0]
	e.estimate = estimate
	e.gap = gap
	e.rowVal = slices.Grow(e.rowVal[:0], n)[:n]
	e.rowHas = slices.Grow(e.rowHas[:0], n)[:n]
	e.tree = slices.Grow(e.tree[:0], n+1)[:n+1]
	clear(e.tree)
	if e.measuredIdx != nil {
		clear(e.measuredIdx)
	}
	var totalSum float64
	var totalCount int
	if len(e.measured) > 0 && n > 0 {
		if e.measuredIdx == nil {
			e.measuredIdx = make(map[K]int, len(e.measured))
		}
		for i, k := range keys {
			if sz, ok := e.measured[k]; ok {
				e.rowVal[i] = sz
				e.rowHas[i] = true
				e.tree[i+1].sum = sz
				e.tree[i+1].count = 1
				totalSum += sz
				totalCount++
				if _, dup := e.measuredIdx[k]; dup {
					e.measuredIdx[k] = -1
				} else {
					e.measuredIdx[k] = i
				}
			} else {
				e.rowVal[i] = 0
				e.rowHas[i] = false
			}
		}
		// Linear-time O(N) Fenwick tree construction.
		for i := 1; i <= n; i++ {
			if j := i + (i & -i); j <= n {
				e.tree[j].sum += e.tree[i].sum
				e.tree[j].count += e.tree[i].count
			}
		}
	} else {
		clear(e.rowVal)
		clear(e.rowHas)
	}
	e.totalSum = totalSum
	e.totalCount = totalCount
}

// Start returns where row i starts as last placed, and, at i equal to the
// count of rows, the end of the last plus its gap. It is false for an i
// out of that range.
func (e *Estimate[K]) Start(i int) (float64, bool) {
	if !e.placed || i < 0 || i > e.n {
		return 0, false
	}
	if i == 0 {
		return 0, true
	}
	if i == e.n {
		return e.totalSum + float64(e.n-e.totalCount)*e.estimate + float64(e.n)*e.gap, true
	}
	var sum float64
	var cnt int
	for idx := i; idx > 0; idx &= idx - 1 {
		sum += e.tree[idx].sum
		cnt += e.tree[idx].count
	}
	return sum + float64(i-cnt)*e.estimate + float64(i)*e.gap, true
}

// Total is the length of the rows as last placed, without the gap after
// the last.
func (e *Estimate[K]) Total() float64 {
	if !e.placed || e.n == 0 {
		return 0
	}
	end := e.totalSum + float64(e.n-e.totalCount)*e.estimate + float64(e.n)*e.gap
	return max(end-e.gap, 0)
}

// RowAt returns the row that reaches past v: the first whose end, with the
// gap after it, is beyond v.
func (e *Estimate[K]) RowAt(v float64) int {
	if !e.placed || e.n == 0 {
		return 0
	}
	if math.IsNaN(v) {
		return e.n
	}
	if v < 0 {
		return 0
	}
	pos := 0
	var sum float64
	var cnt int
	for bit := 1 << (bits.Len(uint(e.n)) - 1); bit > 0; bit >>= 1 {
		next := pos + bit
		if next <= e.n {
			nextSum := sum + e.tree[next].sum
			nextCnt := cnt + e.tree[next].count
			if nextSum+float64(next-nextCnt)*e.estimate+float64(next)*e.gap <= v {
				pos = next
				sum = nextSum
				cnt = nextCnt
			}
		}
	}
	e.lastRowAt = pos
	return pos
}

// Moved returns how far the anchor has moved since it was set, as keys
// are placed now: 0 when there is none, or it is no longer among them.
func (e *Estimate[K]) Moved(keys []K) float64 {
	if !e.anchored || !e.placed {
		return 0
	}
	i := e.anchorI
	if i < 0 || i >= len(keys) || keys[i] != e.anchor {
		if i = slices.Index(keys, e.anchor); i < 0 {
			return 0
		}
		e.anchorI = i
	}
	if i >= e.n {
		return 0
	}
	at, _ := e.Start(i)
	return at - e.anchorAt
}

// TakeMoved returns Moved and forgets the anchor.
func (e *Estimate[K]) TakeMoved(keys []K) float64 {
	d := e.Moved(keys)
	e.anchored = false
	return d
}

// Anchor makes the row at v, of keys as last placed, the one Moved
// measures from.
func (e *Estimate[K]) Anchor(keys []K, v float64) {
	a := e.RowAt(v)
	if !e.placed || a >= len(keys) || a >= e.n {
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
