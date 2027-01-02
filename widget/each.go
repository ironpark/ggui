package widget

import (
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/internal/xutil"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/widget/internal/virtual"
)

// DefaultVirtualRetain is the default maximum number of offscreen rows kept
// mounted by virtualized lists (VirtualList, and EachKeyed/Each with
// ItemExtent or EstimatedExtent) before least-recently-seen offscreen rows
// are evicted and disposed.
const DefaultVirtualRetain = 32

// EachWidget is a keyed, reactive list: it watches a Readable of items, keeps one
// child per key across changes, and hands each child its item as a StateValue so
// the child can react to updates on its own. Build one with EachKeyed.
type EachWidget[T any, K comparable] struct {
	widgetseal.Impl
	props property.Owner
	flow
	mount        *ggui.ComponentWidget
	mounted      bool
	emptyBuild   func() ggui.Widget
	empty        ggui.Widget
	emptyDispose ggui.Cleanup
	key          func(int, T) K
	build        func(ggui.Build, K, *ggui.StateValue[T], *ggui.StateValue[int]) ggui.Widget
	retain       int               // offscreen rows kept mounted when virtualized (LRU limit)
	retainAll    bool              // when true, never evicts offscreen rows
	itemEq       func(a, b T) bool // how a row's item is compared; see ItemEqual
	origin       string            // where the list was constructed, in a ggui_debug build
	frame        uint64
	seenCount    int        // distinct entries marked seen on the current frame
	scope        ggui.Scope // the rows and the empty branch are mounted in
	items        []T
	keys         []K
	spareKeys    []K // double-buffered keys slice so removeGone still sees previous keys
	keyIdx       map[K]int
	entries      map[K]*eachEntry[T, K]
	lruHead      *eachEntry[T, K] // most recently seen entry
	lruTail      *eachEntry[T, K] // least recently seen entry, evicted first
	positional   bool             // true for Each/Lines where key(i, _) == i (unique, monotone)
	measuring    bool             // in Layout, which a row that is the list itself would enter again
	stale        bool             // items changed since children was last filled
	estDirty     bool             // items/keys changed since f.est was last synced
	itemsGen     uint64           // counts the changes to items, for what is worked out from them
	env          ggui.Env         // the last layout's, which a change of the items asks to lay out again under
	extent       float64          // fixed main-axis size per item; 0 lays every child out
	estimate     float64          // a row's size until it is laid out, virtualizing rows of any size; see EstimatedExtent
	est          virtual.Estimate[K]
	lead         float64 // virtual paths: where the list starts in its Scroll's content, as last painted
	unlisted     bool    // the rows describe their own place; see Unlisted

	// Transition wraps every row; removed rows then leave through it.
	transition     func(ggui.Widget) *TransitionWidget
	leaving        []*eachEntry[T, K]
	leaveKeys      []K
	spareLeaving   []*eachEntry[T, K]
	spareLeaveKeys []K
	reduced        bool

	// Entries in the same paint order as children, including leaving rows,
	// and for each child the index of the last item at or before it: its
	// own item's, or for a leaving row the one before it, -1 for none. It
	// never decreases, so the child of an item is found by binary search.
	childEntries []*eachEntry[T, K]
	childItem    []int

	// The buffers placeLeaving merges children and leaving rows into, the
	// ones it last merged out of, kept so a list with rows leaving
	// allocates nothing frame to frame.
	spareChildren []ggui.Widget
	spareEntries  []*eachEntry[T, K]

	// The virtual path: the range of items laid out this frame and their
	// entries; rects are indexed the same way. Those rects live in
	// virtualRects, owned here, never in the flow engine's borrowed buffer.
	first, last  int
	visible      []*eachEntry[T, K]
	virtualRects []ggui.Rect
	rowEnv       ggui.ViewportFork // what those rows are laid out under

	// Reusable per-list state for zero-closure row mounting.
	rowEnvFn   func() (ggui.Env, bool)
	mountRowFn func(ggui.Build) ggui.Widget
	mountEntry *eachEntry[T, K]

	pin eachPin[T] // sticky headers and ScrollToKey; see scroll.go
}

// frozenLeavingRow holds the last laid-out size of a halted outro-leaving row
// so flow layout reserves its space without re-running user layout or sweeping
// its Custom mount slot.
type frozenLeavingRow struct {
	widgetseal.Impl
	size ggui.Size
}

func (r *frozenLeavingRow) Layout(c ggui.Constraints, _ ggui.Env) ggui.Size {
	return c.Constrain(r.size)
}

func (r *frozenLeavingRow) Paint(*ggui.Canvas, ggui.Rect) {}

// eachEntry is one row. It is also the identity the row lays out and
// paints in (slot 0 of it), which Custom nodes in the row are mounted
// under, so they follow the row wherever its index goes.
type eachEntry[T any, K comparable] struct {
	item     ggui.StateValue[T]
	position ggui.StateValue[int]
	widget   ggui.Widget
	trans    *TransitionWidget
	owner    *reactive.Computation
	dispose  func()
	key      K
	seen     uint64 // the last frame the entry was laid out
	lruPrev  *eachEntry[T, K]
	lruNext  *eachEntry[T, K]
	inLRU    bool
	leaving  bool
	laidOnce bool
	lastSize ggui.Size

	// While leaving: the row's last index, and when it was removed.
	index        int
	since        time.Time
	outroLeaving bool
	outro        *ggui.OutroHandle
	frozen       frozenLeavingRow
}

func (e *eachEntry[T, K]) GroupKey() any { return e.key }

// transition returns the row's Transition, when EachKeyed wraps rows in one.
func (e *eachEntry[T, K]) transition() *TransitionWidget {
	return e.trans
}

func intEqual(a, b int) bool { return a == b }

// formatRowKey formats a row key without boxing or fmt.Sprint for common key types.
func formatRowKey[K comparable](k K) string {
	switch v := any(&k).(type) {
	case *string:
		return *v
	case *int:
		return strconv.Itoa(*v)
	case *int64:
		return strconv.FormatInt(*v, 10)
	case *uint64:
		return strconv.FormatUint(*v, 10)
	case *int32:
		return strconv.FormatInt(int64(*v), 10)
	case *uint32:
		return strconv.FormatUint(uint64(*v), 10)
	}
	return fmt.Sprint(k)
}

// EachItem exposes a row's current value and position without rebuilding it.
type EachItem[T any] struct {
	Value ggui.Readable[T]
	Index ggui.Readable[int]
}

// EachKeyed reuses rows by a unique key and preserves their local state while
// values and indices change. Each row receives a live ggui.Build capability
// bound to the row's mount lifetime, the immutable row key, and a reactive
// ggui.Source[T] for the item's value. Factories run untracked once per row
// instance. Rows lay out vertically unless Horizontal is set; Else mounts an
// empty-list branch. For virtualized large lists, use VirtualList.
//
// Panics at construction time if src, keyFn, or build is nil.
func EachKeyed[T any, K comparable](src ggui.Source[[]T], keyFn func(T) K, build func(b ggui.Build, key K, item ggui.Source[T]) ggui.Widget) *EachWidget[T, K] {
	property.Require(src, "EachKeyed")
	if keyFn == nil {
		panic("widget: EachKeyed requires non-nil key")
	}
	if build == nil {
		panic("widget: EachKeyed requires non-nil build")
	}
	return each(src, func(_ int, value T) K { return keyFn(value) }, func(b ggui.Build, k K, item *ggui.StateValue[T], _ *ggui.StateValue[int]) ggui.Widget {
		return build(b, k, item)
	})
}

// Each reuses rows by position, passing the slot's index and reactive EachItem
// to build. Duplicate values are allowed. Panics if items or build is nil.
func Each[T any](items ggui.Readable[[]T], build func(index int, item EachItem[T]) ggui.Widget) *EachWidget[T, int] {
	property.Require(items, "Each")
	if build == nil {
		panic("widget: Each requires non-nil build")
	}
	f := each(items, func(index int, _ T) int { return index }, func(_ ggui.Build, k int, item *ggui.StateValue[T], pos *ggui.StateValue[int]) ggui.Widget {
		return build(k, EachItem[T]{Value: item, Index: pos})
	})
	f.positional = true
	return f
}

func each[T any, K comparable](items ggui.Readable[[]T], key func(int, T) K, build func(ggui.Build, K, *ggui.StateValue[T], *ggui.StateValue[int]) ggui.Widget) *EachWidget[T, K] {
	f := &EachWidget[T, K]{
		key:     key,
		build:   build,
		retain:  DefaultVirtualRetain,
		entries: map[K]*eachEntry[T, K]{},
		itemEq:  reactive.ComparableEqual[T](),
		origin:  reactive.Origin(),
	}
	f.rowEnvFn = func() (ggui.Env, bool) { return f.env, true }
	f.mountRowFn = func(b ggui.Build) ggui.Widget {
		e := f.mountEntry
		if owner := reactive.CurrentOwner(); owner != nil {
			owner.MarkOutroHost()
			e.owner = owner
		}
		w := f.build(b, e.key, &e.item, &e.position)
		if f.transition == nil {
			return w
		}
		t := f.transition(w)
		t.id = eachRowKey[K]{e.key} // the row keeps its animation when it moves
		e.trans = t
		return t
	}
	// Every row lays out and paints in a slot of its own entry, not in the
	// flow's slot of its index: a Custom node in a row keeps its mount when
	// the rows around it come, go or move. See measureRow and paintRow.
	f.slotOwner = func(i int) any { return f.childEntries[i] }
	f.mount = ggui.Component(func(ggui.Build) ggui.Widget {
		f.mounted = true
		f.scope = ggui.CurrentScope()
		reactive.OnCleanup(func() {
			f.mounted = false
			for _, e := range f.entries {
				e.dispose()
			}
			for _, e := range f.leaving {
				if e.outro != nil {
					e.outro.Cancel(widgetseal.Token{})
					e.outro = nil
				}
				e.dispose()
			}
			if f.emptyDispose != nil {
				f.emptyDispose()
				f.emptyDispose, f.empty = nil, nil
			}
			clear(f.entries)
			clear(f.children)
			f.children = f.children[:0]
			clear(f.childEntries)
			f.childEntries = f.childEntries[:0]
			f.childItem = f.childItem[:0]
			clear(f.visible)
			f.visible = f.visible[:0]
			f.stale = true // put up again, it has rows to build whatever its keys
			f.estDirty = true
			f.lruHead, f.lruTail = nil, nil
			f.leaving = nil
			f.leaveKeys = nil
			f.spareLeaving = nil
			f.spareLeaveKeys = nil
		})
		reactive.Observe(func() { f.setItems(reactive.Get(items)) })
		return nil
	})
	return f
}

// indexOfKey returns the index of k in f.keys in O(1) via positional arithmetic
// or f.keyIdx, falling back to slices.Index only before keyIdx is populated.
func (f *EachWidget[T, K]) indexOfKey(k K) int {
	if f.positional {
		if p, ok := any(&k).(*int); ok {
			if i := *p; i >= 0 && i < len(f.items) {
				return i
			}
			return -1
		}
	}
	if f.keyIdx != nil {
		if i, ok := f.keyIdx[k]; ok {
			return i
		}
		return -1
	}
	return slices.Index(f.keys, k)
}

// setItems takes the list the items now are: rows whose keys are gone are
// removed, rows on their way out whose keys came back return, every row
// is told its item and place, and the empty branch follows the list.
// Duplicate keys are deterministically isolated (first occurrence wins) and
// reported via ggui.ReportDiagnostic without panicking.
func (f *EachWidget[T, K]) setItems(list []T) {
	if f.positional {
		f.setItemsPositional(list)
		return
	}
	if f.sameKeys(list) {
		// No row comes, goes or moves: only those built, which the LRU
		// list holds, are told of their items. Rows on their way out are
		// not in it.
		for e := f.lruTail; e != nil; e = e.lruPrev {
			reactive.Set(&e.item, list[reactive.Peek(&e.position)])
		}
		f.items = list
		f.itemsGen++
		ggui.Relayout(f.env)
		return
	}
	if f.keyIdx == nil {
		f.keyIdx = make(map[K]int, len(list))
	} else {
		clear(f.keyIdx)
	}
	keyIdx := f.keyIdx
	items, keys := f.keysOf(list, keyIdx)
	f.removeGone(keyIdx)
	f.returnLeaving(keyIdx)
	for k, e := range f.entries {
		if i, ok := keyIdx[k]; ok {
			reactive.Set(&e.item, items[i])
			reactive.Set(&e.position, i)
		}
	}
	if len(items) != 0 && f.emptyDispose != nil {
		f.emptyDispose()
		f.emptyDispose, f.empty = nil, nil
	}
	if len(items) == 0 && f.emptyBuild != nil && f.emptyDispose == nil {
		f.empty, f.emptyDispose = f.scope.Mount(f.emptyBuild)
	}
	clear(f.keys)
	f.spareKeys = f.keys[:0]
	f.items, f.keys, f.stale, f.estDirty = items, keys, true, true
	f.itemsGen++
	// A whole layout, not one the Scroll around holds: Invalidate
	// would have that Scroll check its size by it.
	ggui.Relayout(f.env)
}

// setItemsPositional reconciles a positional list (Each/Lines, key(i, _) == i)
// in O(mounted + |delta| + log N) without allocating or hashing a key map.
func (f *EachWidget[T, K]) setItemsPositional(list []T) {
	oldN, newN := len(f.items), len(list)
	if oldN == newN && newN > 0 {
		for e := f.lruTail; e != nil; e = e.lruPrev {
			reactive.Set(&e.item, list[reactive.Peek(&e.position)])
		}
		f.items = list
		f.itemsGen++
		ggui.Relayout(f.env)
		return
	}
	if newN > oldN {
		f.keys = slices.Grow(f.keys, newN-oldN)
		for i := oldN; i < newN; i++ {
			f.keys = append(f.keys, f.key(i, list[i]))
		}
	} else if newN < oldN {
		// Remove entries at indices [newN, oldN).
		if len(f.entries) > 0 {
			if f.virtual() || f.reduced {
				for k, e := range f.entries {
					if reactive.Peek(&e.position) >= newN {
						delete(f.entries, k)
						f.lruRemove(e)
						e.dispose()
					}
				}
			} else {
				prevLeaving := len(f.leaving)
				var now time.Time
				hasNow := false
				for i := newN; i < oldN; i++ {
					k := f.keys[i]
					e := f.entries[k]
					if e == nil {
						continue
					}
					f.removeOrLeaveEntry(i, k, e, &now, &hasNow)
				}
				if prevLeaving > 0 && len(f.leaving) > prevLeaving && f.leaving[prevLeaving-1].index > f.leaving[prevLeaving].index {
					f.mergeLeaving(prevLeaving)
				}
			}
		}
		clear(f.keys[newN:])
		f.keys = f.keys[:newN]
	}
	if len(f.leaving) > 0 {
		kept := 0
		for i, e := range f.leaving {
			k := f.leaveKeys[i]
			if e.index >= 0 && e.index < newN {
				if e.outroLeaving {
					if e.outro != nil {
						e.outro.Cancel(widgetseal.Token{})
						e.outro = nil
					}
					e.leaving = false
					e.outroLeaving = false
					e.dispose()
					continue
				}
				e.leaving = false
				f.entries[k] = e
				f.lruPushFront(e)
				e.transition().drive(1, false)
				continue
			}
			f.leaving[kept], f.leaveKeys[kept] = e, k
			kept++
		}
		clear(f.leaving[kept:])
		clear(f.leaveKeys[kept:])
		f.leaving, f.leaveKeys = f.leaving[:kept], f.leaveKeys[:kept]
	}
	for e := f.lruTail; e != nil; e = e.lruPrev {
		pos := reactive.Peek(&e.position)
		if pos >= 0 && pos < newN {
			reactive.Set(&e.item, list[pos])
		}
	}
	if newN != 0 && f.emptyDispose != nil {
		f.emptyDispose()
		f.emptyDispose, f.empty = nil, nil
	}
	if newN == 0 && f.emptyBuild != nil && f.emptyDispose == nil {
		f.empty, f.emptyDispose = f.scope.Mount(f.emptyBuild)
	}
	if f.estimated() {
		f.est.SplicePositional(oldN, newN, func(i int) K {
			var zero T
			return f.key(i, zero)
		})
	} else {
		f.estDirty = true
	}
	f.items, f.stale = list, true
	f.itemsGen++
	ggui.Relayout(f.env)
}

// sameKeys reports whether list has the keys the items have now, in their
// order, as when one of them is edited. The keys held repeat none, so
// neither do list's, and a key that is not equal to itself is never the same.
func (f *EachWidget[T, K]) sameKeys(list []T) bool {
	if len(list) == 0 || len(list) != len(f.keys) {
		return false
	}
	for i, value := range list {
		if f.key(i, value) != f.keys[i] {
			return false
		}
	}
	return true
}

// keysOf returns the deduplicated items and keys of list, recording each unique
// key's final index in keyIdx. If a key repeats, the first occurrence is kept
// at its index, subsequent duplicates are skipped, and a structured
// "duplicate-key" diagnostic is reported instead of panicking.
func (f *EachWidget[T, K]) keysOf(list []T, keyIdx map[K]int) ([]T, []K) {
	keys := slices.Grow(f.spareKeys[:0], len(list))[:0]
	var uniqueItems []T
	for i, value := range list {
		k := f.key(i, value)
		if _, dup := keyIdx[k]; dup {
			if uniqueItems == nil {
				uniqueItems = make([]T, 0, len(list)-1)
				uniqueItems = append(uniqueItems, list[:i]...)
			}
			ggui.ReportDiagnostic(ggui.Diagnostic{
				Kind:    "duplicate-key",
				Message: fmt.Sprintf("widget: duplicate key %v in list at index %d", k, i),
				Origin:  f.origin,
			})
			continue
		}
		keyIdx[k] = len(keys)
		keys = append(keys, k)
		if uniqueItems != nil {
			uniqueItems = append(uniqueItems, value)
		}
	}
	if uniqueItems != nil {
		return uniqueItems, keys
	}
	return list, keys
}

// removeGone removes the rows whose keys are not in keyIdx. When leaving
// transitions are active, walking f.keys directly finds each removed row at
// its exact previous index in ascending order, avoiding both an auxiliary
// index map and post-hoc sorting except when interleaving with rows that were
// already leaving.
func (f *EachWidget[T, K]) removeOrLeaveEntry(i int, k K, e *eachEntry[T, K], now *time.Time, hasNow *bool) {
	delete(f.entries, k)
	f.lruRemove(e)
	if f.transition != nil {
		t := e.transition()
		if t == nil || t.exitDuration() <= 0 {
			e.dispose()
			return
		}
		if !*hasNow {
			*now = ggui.Now()
			*hasNow = true
		}
		e.index = i
		e.since = *now
		e.leaving = true
		f.leaving = append(f.leaving, e)
		f.leaveKeys = append(f.leaveKeys, k)
		return
	}
	if e.laidOnce && e.owner != nil {
		if h, ok := ggui.InternalBeginOutro(widgetseal.Token{}, f.env, e.owner, func() { f.finishOutroRow(e) }); ok {
			e.index = i
			e.leaving = true
			e.outroLeaving = true
			e.outro = h
			e.frozen = frozenLeavingRow{size: e.lastSize}
			f.leaving = append(f.leaving, e)
			f.leaveKeys = append(f.leaveKeys, k)
			return
		}
	}
	e.dispose()
}

func (f *EachWidget[T, K]) finishOutroRow(e *eachEntry[T, K]) {
	idx := slices.Index(f.leaving, e)
	if idx < 0 {
		return
	}
	f.leaving = slices.Delete(f.leaving, idx, idx+1)
	f.leaveKeys = slices.Delete(f.leaveKeys, idx, idx+1)
	e.outro = nil
	e.leaving = false
	e.outroLeaving = false
	e.dispose()
	f.stale = true
	ggui.Relayout(f.env)
	ggui.RepaintAll()
}

func (f *EachWidget[T, K]) removeGone(keyIdx map[K]int) {
	if len(f.entries) == 0 {
		return
	}
	if f.virtual() || f.reduced {
		for k, e := range f.entries {
			if _, ok := keyIdx[k]; ok {
				continue
			}
			delete(f.entries, k)
			f.lruRemove(e)
			e.dispose()
		}
		return
	}
	prevLeaving := len(f.leaving)
	var now time.Time
	hasNow := false
	for i, k := range f.keys {
		if _, ok := keyIdx[k]; ok {
			continue
		}
		e := f.entries[k]
		if e == nil {
			continue
		}
		f.removeOrLeaveEntry(i, k, e, &now, &hasNow)
	}
	if prevLeaving > 0 && len(f.leaving) > prevLeaving && f.leaving[prevLeaving-1].index > f.leaving[prevLeaving].index {
		f.mergeLeaving(prevLeaving)
	}
}

// returnLeaving brings back the rows on their way out whose keys are in
// keyIdx again, in one pass over the rows leaving.
func (f *EachWidget[T, K]) returnLeaving(keyIdx map[K]int) {
	kept := 0
	for i, e := range f.leaving {
		k := f.leaveKeys[i]
		if _, ok := keyIdx[k]; ok {
			if e.outroLeaving {
				// Halted outro rows are never resurrected; dispose cleanly so
				// entry() mounts a fresh instance for the returned key.
				if e.outro != nil {
					e.outro.Cancel(widgetseal.Token{})
					e.outro = nil
				}
				e.leaving = false
				e.outroLeaving = false
				e.dispose()
				continue
			}
			e.leaving = false
			f.entries[k] = e
			f.lruPushFront(e)
			e.transition().drive(1, false)
			continue
		}
		f.leaving[kept], f.leaveKeys[kept] = e, k
		kept++
	}
	clear(f.leaving[kept:])
	clear(f.leaveKeys[kept:])
	f.leaving, f.leaveKeys = f.leaving[:kept], f.leaveKeys[:kept]
}

// Else mounts an empty-list branch. Configure it before the first layout.
func (f *EachWidget[T, K]) Else(build func() ggui.Widget) *EachWidget[T, K] {
	if f.mounted {
		panic("ggui: Each configured after mount")
	}
	f.emptyBuild = build
	return f
}

// mergeLeaving stably merges the two sorted halves f.leaving[:mid] and
// f.leaving[mid:] by e.index (ties keep the earlier half first), reusing
// spare buffers so interleaving leaving rows allocates nothing steady-state.
func (f *EachWidget[T, K]) mergeLeaving(mid int) {
	n := len(f.leaving)
	dst := resize(f.spareLeaving, n)[:0]
	dstKeys := resize(f.spareLeaveKeys, n)[:0]
	a, b := 0, mid
	for a < mid && b < n {
		if f.leaving[a].index <= f.leaving[b].index {
			dst = append(dst, f.leaving[a])
			dstKeys = append(dstKeys, f.leaveKeys[a])
			a++
		} else {
			dst = append(dst, f.leaving[b])
			dstKeys = append(dstKeys, f.leaveKeys[b])
			b++
		}
	}
	dst = append(dst, f.leaving[a:mid]...)
	dstKeys = append(dstKeys, f.leaveKeys[a:mid]...)
	dst = append(dst, f.leaving[b:n]...)
	dstKeys = append(dstKeys, f.leaveKeys[b:n]...)
	clear(f.leaving)
	clear(f.leaveKeys)
	f.spareLeaving, f.spareLeaveKeys = f.leaving[:0], f.leaveKeys[:0]
	f.leaving, f.leaveKeys = dst, dstKeys
}

// Transition wraps every row in the Transition wrap returns, so a row
// plays its enter animation when it appears and the same animation
// backwards when its item is removed, inert to input meanwhile, the way
// Presence does for one child. It applies without ItemExtent; a
// virtualized list removes rows at once.
//
//	widget.EachKeyed(todos, key, row).Transition(func(w ggui.Widget) *widget.TransitionWidget {
//		return widget.Transition(w).Fade().Slide(-16, 0)
//	})
func (f *EachWidget[T, K]) Transition(wrap func(ggui.Widget) *TransitionWidget) *EachWidget[T, K] {
	f.checkConfig()
	f.transition = wrap
	return f
}

// Gap sets the space between consecutive children.
func (f *EachWidget[T, K]) Gap(v float64) *EachWidget[T, K] {
	defer property.Watch(&f.props, &f.gap)()
	defer property.Watch(&f.props, &f.space)()
	f.gap, f.space = v, 0
	return f
}

// Space sets the gap to n times the environment spacing unit, resolved at layout.
func (f *EachWidget[T, K]) Space(n float64) *EachWidget[T, K] {
	defer property.Watch(&f.props, &f.gap)()
	defer property.Watch(&f.props, &f.space)()
	f.gap, f.space = 0, n
	return f
}

// Align places children across the list's axis.
func (f *EachWidget[T, K]) Align(a CrossAlign) *EachWidget[T, K] {
	defer property.Watch(&f.props, &f.align)()
	f.align = a
	return f
}

// Stretch makes every row as wide as the list: Align(AlignStretch).
func (f *EachWidget[T, K]) Stretch() *EachWidget[T, K] { return f.Align(AlignStretch) }

// Horizontal lays the children out like a Row instead of a Column.
func (f *EachWidget[T, K]) Horizontal() *EachWidget[T, K] {
	f.checkConfig()
	f.horizontal = true
	return f
}

// Unlisted leaves out the list and list-item nodes Each describes its rows
// with, for a container whose rows describe themselves and their place, as
// a table's or a tree's do.
func (f *EachWidget[T, K]) Unlisted() *EachWidget[T, K] {
	defer property.Watch(&f.props, &f.unlisted)()
	f.unlisted = true
	return f
}

// setItemExtent configures fixed main-axis virtualization (exposed via VirtualList).
func (f *EachWidget[T, K]) setItemExtent(v float64) *EachWidget[T, K] {
	defer property.Watch(&f.props, &f.extent)()
	f.extent = v
	return f
}

// setRetain configures LRU offscreen retention (exposed via VirtualList).
func (f *EachWidget[T, K]) setRetain(n int) *EachWidget[T, K] {
	f.checkConfig()
	if n < 0 {
		n = 0
	}
	f.retain = n
	f.retainAll = false
	return f
}

// setRetainAll disables LRU offscreen eviction (exposed via VirtualList).
func (f *EachWidget[T, K]) setRetainAll() *EachWidget[T, K] {
	f.checkConfig()
	f.retainAll = true
	return f
}

// ItemEqual compares a row's item with the one it held when the list
// changes, so that a row whose item is the same is not told of it, for an
// item type with no Equal method that == cannot compare:
//
//	widget.EachKeyed(files, File.Path, row).ItemEqual(func(a, b File) bool {
//		return a.Path == b.Path && a.Size == b.Size && slices.Equal(a.Tags, b.Tags)
//	})
//
// It replaces the comparison T has of its own, and nil makes every kept row
// told of every change. An item changed in place, through a pointer or a
// slice it shares with the one before, compares equal to itself however
// eq is written: give the list a new item for a row that should update.
func (f *EachWidget[T, K]) ItemEqual(eq func(a, b T) bool) *EachWidget[T, K] {
	f.checkConfig()
	f.itemEq = eq
	return f
}

// Len returns the number of items the list currently holds.
func (f *EachWidget[T, K]) Len() int { return len(f.items) }

// entry returns the child for item i, building it on first use.
func (f *EachWidget[T, K]) entry(i int) *eachEntry[T, K] {
	k := f.keys[i]
	if e := f.entries[k]; e != nil {
		return e
	}
	return f.createEntry(i, k)
}

func (f *EachWidget[T, K]) createEntry(i int, k K) *eachEntry[T, K] {
	e := &eachEntry[T, K]{key: k}
	reactive.InitState(&e.item, f.items[i], f.itemEq) // nil, as for State, tells the row of every write
	reactive.InitState(&e.position, i, intEqual)
	prev := f.mountEntry
	f.mountEntry = e
	defer func() { f.mountEntry = prev }()
	e.widget, e.dispose = f.scope.MountBuildAs(e, formatRowKey(k), f.rowEnvFn, f.mountRowFn)
	f.entries[k] = e
	f.lruPushFront(e)
	return e
}

// Layout implements Widget.
func (f *EachWidget[T, K]) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	if f.measuring {
		reactive.PanicSelfNested(f, f.origin)
	}
	f.measuring = true
	defer func() { f.measuring = false }()
	defer f.props.Layout().EndLayout()
	f.env = env
	f.pin.port = scrollPortAlong(env, f.horizontal)
	f.mount.Layout(c, env)
	if len(f.items) == 0 && len(f.leaving) == 0 && f.empty != nil {
		f.first, f.last = 0, 0
		clear(f.children)
		f.children = f.children[:0]
		clear(f.childEntries)
		f.childEntries = f.childEntries[:0]
		f.childItem = f.childItem[:0]
		clear(f.visible)
		f.visible = f.visible[:0]
		f.virtualRects = f.virtualRects[:0]
		f.rects = f.virtualRects
		f.pin.row = -1
		return ggui.MeasureWidget(f.empty, c, env)
	}
	f.reduced = env.ReducedMotion()
	if f.estimated() {
		return f.layoutEstimated(c, env)
	}
	if f.extent <= 0 {
		return f.layoutEvery(c, env)
	}
	return f.layoutFixed(c, env)
}

// layoutEvery lays every row out, rows leaving among them, filling the
// children again when the items or the rows leaving have changed.
func (f *EachWidget[T, K]) layoutEvery(c ggui.Constraints, env ggui.Env) ggui.Size {
	n := len(f.items)
	if f.stale || len(f.leaving) > 0 {
		clear(f.childEntries)
		f.childEntries = resize(f.childEntries, n)
		f.children = resize(f.children, n)
		f.childItem = resize(f.childItem, n)
		for i := range n {
			e := f.entry(i)
			f.children[i], f.childEntries[i], f.childItem[i] = e.widget, e, i
		}
		f.stale = false
		f.placeLeaving(env)
	}
	if n == 0 && len(f.leaving) == 0 && f.empty != nil {
		return ggui.MeasureWidget(f.empty, c, env)
	}
	size := f.layout(c, env)
	if len(f.rects) == len(f.childEntries) {
		for i, e := range f.childEntries {
			if e != nil && !e.leaving {
				e.lastSize = f.rects[i].Size
				e.laidOnce = true
			}
		}
	}
	return size
}

// layoutFixed lays out rows of a fixed extent: it sizes the list from the
// count and lays out only what a Scroll shows.
func (f *EachWidget[T, K]) layoutFixed(c ggui.Constraints, env ggui.Env) ggui.Size {
	n := len(f.items)
	gap := f.gapFor(env)
	pitch := f.extent + gap
	total := max(float64(n)*pitch-gap, 0)
	f.first, f.last = 0, n
	if vp, ok := viewportAlong(env, f.horizontal); ok && n > 0 {
		f.first, f.last = virtual.Fixed(n, pitch, vp.Offset-f.lead, vp.Extent)
	}
	shown := f.last - f.first
	rowEnv := f.rowEnv.Env(env)
	f.frame++
	f.seenCount = 0
	f.visible = resize(f.visible, shown)
	f.virtualRects = resize(f.virtualRects, shown)
	f.rects = f.virtualRects
	crossMax := f.cross(c.Max())
	crossMin := f.stretched(crossMax, 0)
	var crossUsed float64
	for j := range shown {
		e := f.entry(f.first + j)
		f.markSeen(e)
		f.visible[j] = e
		f.rects[j].Size = f.measureRow(e, f.constraints(f.extent, f.extent, crossMin, crossMax), rowEnv)
		crossUsed = max(crossUsed, f.cross(f.rects[j].Size))
	}
	f.layoutPinned(pitch, gap, crossMin, crossMax, rowEnv)
	result := c.Constrain(f.size(total, f.stretched(crossMax, crossUsed)))
	f.evict()
	for j := range f.rects {
		f.placeRow(j, float64(f.first+j)*pitch, result)
	}
	return result
}

// measureRow measures row e in its own slot, then sweeps the Custom mounts
// in that slot that this layout did not reach: those a View's cache hit
// shielded stay, whatever index the row moved to.
func (f *EachWidget[T, K]) measureRow(e *eachEntry[T, K], c ggui.Constraints, env ggui.Env) ggui.Size {
	defer ggui.EndParentLayoutIn(env, e)
	defer ggui.EnterLayoutSlotIn(env, e, 0).Leave()
	return ggui.MeasureWidget(e.widget, c, env)
}

// eachRowKey identifies a row's Transition by its item key.
type eachRowKey[K comparable] struct{ k K }

// placeLeaving puts the rows on their way out back among the children at
// their old places, drives their Transitions by the time since removal,
// and drops the ones that finished. The list lays out every frame while
// any is leaving, asking for the next layout as a size on its way does:
// the rows hold their places until they have gone.
//
// The rows still leaving are merged with the children in one pass, in the
// order of their places, as inserting each where it was would have put
// them: inserting them one at a time moved the whole list for each.
func (f *EachWidget[T, K]) placeLeaving(env ggui.Env) {
	now := ggui.FrameTime()
	kept := 0
	hasLegacyLeaving := false
	for i, e := range f.leaving {
		if e.outroLeaving {
			if f.reduced || e.outro == nil || e.outro.Done(widgetseal.Token{}) {
				if e.outro != nil {
					e.outro.Cancel(widgetseal.Token{})
					e.outro = nil
				}
				e.leaving = false
				e.outroLeaving = false
				e.dispose()
				continue
			}
			f.leaving[kept], f.leaveKeys[kept] = e, f.leaveKeys[i]
			kept++
			continue
		}
		t := e.transition()
		p := 0.0
		if dur := t.exitDuration(); !f.reduced && dur > 0 {
			p = 1 - float64(now.Sub(e.since))/float64(dur)
		}
		if p <= 0 {
			e.dispose()
			continue
		}
		t.drive(p, true)
		hasLegacyLeaving = true
		f.leaving[kept], f.leaveKeys[kept] = e, f.leaveKeys[i]
		kept++
	}
	clear(f.leaving[kept:])
	clear(f.leaveKeys[kept:])
	f.leaving, f.leaveKeys = f.leaving[:kept], f.leaveKeys[:kept]
	if kept > 0 {
		n := len(f.children) + kept
		children := resize(f.spareChildren, n)[:0]
		entries := resize(f.spareEntries, n)[:0]
		// Before the merge child c is item c, so childItem is written
		// afresh rather than merged.
		items := resize(f.childItem, n)[:0]
		c := 0
		for _, e := range f.leaving {
			for len(children) < e.index && c < len(f.children) {
				children, entries = append(children, f.children[c]), append(entries, f.childEntries[c])
				items = append(items, c)
				c++
			}
			if e.outroLeaving {
				children = append(children, &e.frozen)
			} else {
				children = append(children, e.widget)
			}
			entries = append(entries, e)
			items = append(items, c-1)
		}
		children = append(children, f.children[c:]...)
		entries = append(entries, f.childEntries[c:]...)
		for ; c < len(f.children); c++ {
			items = append(items, c)
		}
		f.childItem = items
		// The arrays merged out of become the spares, emptied so that they
		// keep no row that has gone alive.
		clear(f.children)
		clear(f.childEntries)
		f.spareChildren, f.spareEntries = f.children[:0], f.childEntries[:0]
		f.children, f.childEntries = children, entries
	}
	if hasLegacyLeaving {
		ggui.Invalidate(env)
	}
}

// markSeen records e as laid out on the current frame and promotes it to the
// front of the intrusive LRU list.
func (f *EachWidget[T, K]) markSeen(e *eachEntry[T, K]) {
	if e.seen != f.frame {
		e.seen = f.frame
		f.seenCount++
	}
	f.lruMoveToFront(e)
}

func (f *EachWidget[T, K]) lruPushFront(e *eachEntry[T, K]) {
	if e.inLRU {
		f.lruMoveToFront(e)
		return
	}
	e.inLRU = true
	e.lruPrev = nil
	e.lruNext = f.lruHead
	if f.lruHead != nil {
		f.lruHead.lruPrev = e
	} else {
		f.lruTail = e
	}
	f.lruHead = e
}

func (f *EachWidget[T, K]) lruRemove(e *eachEntry[T, K]) {
	if !e.inLRU {
		return
	}
	if e.lruPrev != nil {
		e.lruPrev.lruNext = e.lruNext
	} else {
		f.lruHead = e.lruNext
	}
	if e.lruNext != nil {
		e.lruNext.lruPrev = e.lruPrev
	} else {
		f.lruTail = e.lruPrev
	}
	e.lruPrev, e.lruNext, e.inLRU = nil, nil, false
}

func (f *EachWidget[T, K]) lruMoveToFront(e *eachEntry[T, K]) {
	if f.lruHead == e {
		return
	}
	if e.inLRU {
		if e.lruPrev != nil {
			e.lruPrev.lruNext = e.lruNext
		}
		if e.lruNext != nil {
			e.lruNext.lruPrev = e.lruPrev
		} else {
			f.lruTail = e.lruPrev
		}
	}
	e.inLRU = true
	e.lruPrev = nil
	e.lruNext = f.lruHead
	if f.lruHead != nil {
		f.lruHead.lruPrev = e
	} else {
		f.lruTail = e
	}
	f.lruHead = e
}

// evict disposes offscreen entries beyond Retain, least-recently-seen first,
// using the intrusive LRU list in O(excess) time without allocating.
func (f *EachWidget[T, K]) evict() {
	if f.retainAll {
		return
	}
	offscreen := len(f.entries) - f.seenCount
	if offscreen <= f.retain {
		return
	}
	// All entries seen on f.frame were promoted to the front of the LRU list,
	// so offscreen entries occupy a contiguous suffix ending at lruTail in
	// newest-to-oldest order. Inspect the active world's busy groups once
	// to count busy offscreen rows belonging to this list, then evict exactly
	// excess non-busy rows from lruTail.
	var busyBuf [4]any
	nBusy, overflow := ggui.InternalBusyGroups(&busyBuf, widgetseal.Token{})
	if nBusy == 0 {
		excess := offscreen - f.retain
		for cur := f.lruTail; excess > 0 && cur != nil && cur.seen != f.frame; {
			prev := cur.lruPrev
			f.lruRemove(cur)
			delete(f.entries, cur.key)
			cur.dispose()
			excess--
			cur = prev
		}
		return
	}
	busy := busyBuf[:nBusy]
	if len(overflow) > 0 {
		busy = append(append(make([]any, 0, nBusy+len(overflow)), busy...), overflow...)
	}
	busyOffscreen := 0
	for _, g := range busy {
		e, ok := g.(*eachEntry[T, K])
		if !ok || e == nil || !e.inLRU || e.seen == f.frame || f.entries[e.key] != e {
			continue
		}
		busyOffscreen++
	}
	excess := offscreen - busyOffscreen - f.retain
	if excess <= 0 {
		return
	}
	for cur := f.lruTail; excess > 0 && cur != nil && cur.seen != f.frame; {
		prev := cur.lruPrev
		if busyOffscreen > 0 && isBusyGroup(busy, cur) {
			cur = prev
			continue
		}
		f.lruRemove(cur)
		delete(f.entries, cur.key)
		cur.dispose()
		excess--
		cur = prev
	}
}

func isBusyGroup(busy []any, g any) bool {
	for _, b := range busy {
		if b == g {
			return true
		}
	}
	return false
}

// Baseline implements Baseliner: the empty branch's when shown, else the first
// laid-out child's that has one.
func (f *EachWidget[T, K]) Baseline() (float64, bool) {
	if len(f.items) == 0 && len(f.leaving) == 0 && f.empty != nil {
		return ggui.BaselineOf(f.empty)
	}
	if f.virtual() {
		n := min(len(f.visible), len(f.virtualRects))
		for i := range n {
			e := f.visible[i]
			if e == nil {
				continue
			}
			// In the row's slot, where its layout found its Custom nodes.
			leave := ggui.EnterLayoutSlot(e, 0)
			var b float64
			var ok bool
			if !ggui.IsVacant(e.widget) {
				b, ok = baselineAt(e.widget, f.virtualRects[i].Origin.Y)
			}
			leave()
			if ok {
				return b, true
			}
		}
		return 0, false
	}
	return f.flow.Baseline()
}

// Paint implements Widget. The list describes itself as a list of Len
// items and each row as the item it is, so "item 3 of 200" can be said of
// a virtualized list where only a dozen rows exist at all.
func (f *EachWidget[T, K]) Paint(dst *ggui.Canvas, r ggui.Rect) {
	if len(f.items) == 0 && len(f.leaving) == 0 && f.empty != nil {
		dst.Paint(f.empty, r)
		return
	}
	n := len(f.items)
	if f.virtual() {
		// A retained row is still mounted while culled. Visible rows must
		// register their own hits so hiding a child still cancels a press.
		if e, ok := dst.PressedGroup().(*eachEntry[T, K]); ok && e.seen != f.frame && f.entries[e.key] == e {
			dst.PreservePressedGroup(e)
		}
		f.paintLead(dst, r)
	}
	f.placeKey(dst, r)
	pinned, pinIndex, pinRect := f.pinned(r)
	list := func(dst *ggui.Canvas) {
		defer func() {
			if pinned != nil {
				dst.Group(pinned, func() { f.paintRow(dst, pinned, pinRect, pinIndex, n) })
			}
		}()
		if !f.virtual() {
			rects := slotRects(dst, &f.flow, f.slotMulti, f.rects)
			paintAt := func(i int) {
				e := f.childEntries[i]
				if e == pinned {
					return
				}
				rc := ggui.Rct(r.Origin.Add(rects[i].Origin), rects[i].Size)
				if e.leaving {
					if e.outroLeaving {
						dst.Group(e, func() { dst.Inert().PaintSlot(e, 0, e.widget, rc) })
					} else {
						dst.Group(e, func() { dst.PaintSlot(e, 0, e.widget, rc) })
					}
					return
				}
				itemIdx := i
				if i < len(f.childItem) {
					itemIdx = f.childItem[i]
				}
				dst.Group(e, func() { f.paintRow(dst, e, rc, itemIdx, n) })
			}
			if !f.slotMulti && len(f.childEntries) >= mostScannedChildren && len(rects) == len(f.childEntries) {
				if reach, ok := dst.InternalPartialReach(widgetseal.Token{}); ok {
					f.visitReach(r, reach, paintAt)
					return
				}
			}
			for i := range f.childEntries {
				paintAt(i)
			}
			return
		}
		for j, e := range f.visible {
			if e == nil || e == pinned {
				continue
			}
			rc := ggui.Rct(r.Origin.Add(f.rects[j].Origin), f.rects[j].Size)
			dst.Group(e, func() { f.paintRow(dst, e, rc, f.first+j, n) })
		}
	}
	if f.unlisted {
		list(dst)
		return
	}
	dst.Node(r, listNode(n), list)
}

// paintRow paints row e inside a list item that knows its place, in the
// row's own slot, which its layout was measured in.
func (f *EachWidget[T, K]) paintRow(dst *ggui.Canvas, e *eachEntry[T, K], rc ggui.Rect, i, n int) {
	if f.unlisted {
		dst.PaintSlot(e, 0, e.widget, rc)
		return
	}
	dst.Node(rc, listItem(i, n), func(dst *ggui.Canvas) { dst.PaintSlot(e, 0, e.widget, rc) })
}

// listNode and listItem are how a list of n rows, and its row i, are
// described: EachKeyed's rows and Reorderable's alike, so that "item 3 of
// 200" is said of both the same way. Each paints its rows itself: a shared
// painting helper between them cost a list of rows at rest 6% a frame.
func listNode(n int) ggui.SemanticsNode {
	return ggui.SemanticsNode{Role: ggui.RoleList, Min: 1, Max: float64(n)}
}

func listItem(i, n int) ggui.SemanticsNode {
	return ggui.SemanticsNode{Role: ggui.RoleListItem, Min: 1, Now: float64(i + 1), Max: float64(n)}
}

func (f *EachWidget[T, K]) checkConfig() {
	if f.mounted {
		panic("ggui: Each configured after mount")
	}
}

// setEstimatedExtent configures variable-size virtualization (exposed via VirtualList).
func (f *EachWidget[T, K]) setEstimatedExtent(v float64) *EachWidget[T, K] {
	defer property.Watch(&f.props, &f.estimate)()
	f.estimate = v
	return f
}

// estimated reports whether rows of any size are virtualized.
func (f *EachWidget[T, K]) estimated() bool { return f.extent <= 0 && f.estimate > 0 }

// virtual reports whether only the rows in view are laid out.
func (f *EachWidget[T, K]) virtual() bool { return f.extent > 0 || f.estimate > 0 }

// layoutEstimated lays out the rows in or near a Scroll's window, each at
// its own size, and places the rest from their sizes as last known.
func (f *EachWidget[T, K]) layoutEstimated(c ggui.Constraints, env ggui.Env) ggui.Size {
	est := &f.est
	if f.estDirty {
		est.KeysChangedIndex(f.keys, f.keyIdx)
		f.estDirty = false
	}
	f.stale = false
	n := len(f.items)
	gap := f.gapFor(env)
	est.PlaceWithIndex(f.keys, f.keyIdx, f.estimate, gap)

	vp, ok := viewportAlong(env, f.horizontal)
	port := scrollPortAlong(env, f.horizontal)
	rowEnv := f.rowEnv.Env(env)
	windowed := ok && n > 0
	// The window, in the list's own coordinates, where it will be once the
	// Scroll keeps the rows in view in place; and as far again either side,
	// so that a wheel's step finds its rows laid out, as does a window a
	// frame off where the list starts in it.
	lo := vp.Offset - f.lead + est.MovedWith(f.keys, f.indexOfKey)
	reach := vp.Extent / 2
	// The Scroll moves only as far as its content reaches: a window that
	// would pass either end of it stops short of lo, at the list's start
	// or as far back as where the list's end meets the window's end. The
	// rows are laid out for wherever between it stops, or those it stops
	// on would be left blank with no move of the Scroll to lay them out.
	from, to := min(lo, est.Total()-vp.Extent), max(lo, 0)
	f.first, f.last = 0, n
	if windowed {
		f.first = est.RowAt(max(from-reach, 0))
	}

	crossMax := f.cross(c.Max())
	crossMin := f.stretched(crossMax, 0)
	var crossUsed float64
	f.frame++
	f.seenCount = 0
	prevVis := len(f.visible)
	f.visible, f.virtualRects = f.visible[:0], f.virtualRects[:0]
	at, _ := est.Start(f.first)
	i, resized := f.first, false
	for ; i < n && (!windowed || at < to+vp.Extent+reach); i++ {
		e := f.entry(i)
		f.markSeen(e)
		s := f.measureRow(e, f.constraints(0, ggui.Unbounded, crossMin, crossMax), rowEnv)
		resized = est.MeasureAt(i, f.keys[i], f.main(s)) || resized
		f.visible = append(f.visible, e)
		f.virtualRects = append(f.virtualRects, ggui.Rect{Size: s})
		crossUsed = max(crossUsed, f.cross(s))
		at += f.main(s) + gap
	}
	if len(f.visible) < prevVis {
		clear(f.visible[len(f.visible):prevVis])
	}
	f.rects = f.virtualRects
	f.last = i
	if resized {
		est.PlaceWithIndex(f.keys, f.keyIdx, f.estimate, gap)
	}

	total := est.Total()
	result := c.Constrain(f.size(total, f.stretched(crossMax, crossUsed)))
	f.evict()
	if len(f.rects) > 0 {
		pos, _ := est.Start(f.first)
		for j := range f.rects {
			f.placeRow(j, pos, result)
			pos += f.main(f.rects[j].Size) + gap
		}
	}

	d := est.TakeMovedWith(f.keys, f.indexOfKey)
	if !windowed || port == nil {
		return result
	}
	if d != 0 {
		port.keepInView(d)
	}
	// The window's start once the Scroll has moved, inside the list: the
	// row there is the one the next layout keeps in place.
	if start := vp.Offset - f.lead + d; start >= 0 && start < total {
		est.Anchor(f.keys, start)
	}
	return result
}

// paintLead notes, on a virtual path, where the list starts in its
// Scroll's content, which the next layout's window is reckoned from, and
// lays out again when that moved: under a header, or padded. When running
// inside a frame loop it defers updating f.lead via Post so the current
// paint pass never mutates state read by Layout.
func (f *EachWidget[T, K]) paintLead(dst *ggui.Canvas, r ggui.Rect) {
	p := f.pin.port
	if p == nil || (dst != nil && !dst.TakesInput()) {
		return
	}
	lead := xutil.Pick(f.horizontal, r.Origin.X-p.rect.Origin.X, r.Origin.Y-p.rect.Origin.Y) + p.visualOffset()
	if lead == f.lead {
		return
	}
	apply := func() {
		if f.lead != lead {
			f.lead = lead
			ggui.Relayout(f.env)
			reactive.RequestLayout()
		}
	}
	if post, ok := reactive.RunningLoop().(interface{ Post(func()) }); ok {
		post.Post(func() {
			if f.mounted {
				apply()
			}
		})
		return
	}
	apply()
}
