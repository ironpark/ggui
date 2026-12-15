package widget

import (
	"cmp"
	"fmt"
	"slices"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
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
	props property.Owner
	flow
	mount        *ggui.ComponentWidget
	mounted      bool
	emptyBuild   func() ggui.Widget
	empty        ggui.Widget
	emptyDispose ggui.Cleanup
	key          func(int, T) K
	build        func(K, EachItem[T]) ggui.Widget
	retain       int               // offscreen rows kept mounted when virtualized (LRU limit)
	retainAll    bool              // when true, never evicts offscreen rows
	itemEq       func(a, b T) bool // how a row's item is compared; see ItemEqual
	origin       string            // where the list was constructed, in a ggui_debug build
	frame        uint64
	touch        uint64
	scope        ggui.Scope // the rows and the empty branch are mounted in
	items        []T
	keys         []K
	entries      map[K]*eachEntry[T]
	stale        bool     // items changed since children was last filled
	itemsGen     uint64   // counts the changes to items, for what is worked out from them
	env          ggui.Env // the last layout's, which a change of the items asks to lay out again under
	extent       float64  // fixed main-axis size per item; 0 lays every child out
	estimate     float64  // a row's size until it is laid out, virtualizing rows of any size; see EstimatedExtent
	est          virtual.Estimate[K]
	lead         float64 // virtual paths: where the list starts in its Scroll's content, as last painted
	unlisted     bool    // the rows describe their own place; see Unlisted

	// Transition wraps every row; removed rows then leave through it.
	transition func(ggui.Widget) *TransitionWidget
	leaving    []*eachEntry[T]
	leaveKeys  []K
	reduced    bool

	// Entries in the same paint order as children, including leaving rows,
	// and for each child the index of the last item at or before it: its
	// own item's, or for a leaving row the one before it, -1 for none. It
	// never decreases, so the child of an item is found by binary search.
	childEntries []*eachEntry[T]
	childItem    []int

	// The buffers placeLeaving merges children and leaving rows into, the
	// ones it last merged out of, kept so a list with rows leaving
	// allocates nothing frame to frame.
	spareChildren []ggui.Widget
	spareEntries  []*eachEntry[T]

	// The virtual path: the range of items laid out this frame and their
	// widgets; rects are indexed the same way. Those rects live in
	// virtualRects, owned here, never in the flow engine's borrowed buffer.
	first, last  int
	visible      []ggui.Widget
	virtualRects []ggui.Rect

	pin eachPin[T] // sticky headers and ScrollToKey; see scroll.go
}

type eachEntry[T any] struct {
	item     *ggui.StateValue[T]
	position *ggui.StateValue[int]
	widget   ggui.Widget
	dispose  func()
	seen     uint64 // the last frame the entry was laid out
	touch    uint64 // monotonic LRU sequence updated on each layout visit

	// While leaving: the row's last index, and when it was removed.
	index int
	since time.Time
}

// transition returns the row's Transition, when EachKeyed wraps rows in one.
func (e *eachEntry[T]) transition() *TransitionWidget {
	t, _ := e.widget.(*TransitionWidget)
	return t
}

// EachItem exposes a row's current value and position without rebuilding it.
type EachItem[T any] struct {
	Value ggui.Readable[T]
	Index ggui.Readable[int]
}

// EachKeyed reuses rows by a unique key and preserves their local state while
// values and indices change. The immutable row key is passed directly to build
// alongside the reactive EachItem. Factories run untracked once per row
// instance. Rows lay out vertically unless Horizontal is set. ItemExtent
// virtualizes fixed-size rows inside Scroll; Else mounts an empty-list branch.
//
// Panics at construction time if items, key, or build is nil.
//
// When the list changes, each kept row's Value is told of its item only if
// the item differs from the one it held, by T's Equal method or by ==. A T
// with neither, such as a struct holding a slice, cannot be compared, so
// every kept row is told and whatever reads its Value runs again, for any
// change to the list; ItemEqual supplies the comparison.
func EachKeyed[T any, K comparable](items ggui.Readable[[]T], key func(T) K, build func(key K, item EachItem[T]) ggui.Widget) *EachWidget[T, K] {
	property.Require(items, "EachKeyed")
	if key == nil {
		panic("widget: EachKeyed requires non-nil key")
	}
	if build == nil {
		panic("widget: EachKeyed requires non-nil build")
	}
	return each(items, func(_ int, value T) K { return key(value) }, build)
}

// Each reuses rows by position, passing the slot's index and reactive EachItem
// to build. Duplicate values are allowed. Panics if items or build is nil.
func Each[T any](items ggui.Readable[[]T], build func(index int, item EachItem[T]) ggui.Widget) *EachWidget[T, int] {
	property.Require(items, "Each")
	if build == nil {
		panic("widget: Each requires non-nil build")
	}
	return each(items, func(index int, _ T) int { return index }, build)
}

func each[T any, K comparable](items ggui.Readable[[]T], key func(int, T) K, build func(K, EachItem[T]) ggui.Widget) *EachWidget[T, K] {
	f := &EachWidget[T, K]{
		key:     key,
		build:   build,
		retain:  DefaultVirtualRetain,
		entries: map[K]*eachEntry[T]{},
		itemEq:  reactive.ComparableEqual[T](),
		origin:  reactive.Origin(),
	}
	f.mount = ggui.Component(func() ggui.Widget {
		f.mounted = true
		f.scope = ggui.CurrentScope()
		ggui.OnCleanup(func() {
			for _, e := range f.entries {
				e.dispose()
			}
			for _, e := range f.leaving {
				e.dispose()
			}
			if f.emptyDispose != nil {
				f.emptyDispose()
			}
			clear(f.entries)
			f.leaving = nil
			f.leaveKeys = nil
		})
		reactive.Observe(func() { f.setItems(items.Get()) })
		return nil
	})
	return f
}

// setItems takes the list the items now are: rows whose keys are gone are
// removed, rows on their way out whose keys came back return, every row
// is told its item and place, and the empty branch follows the list.
// Duplicate keys are deterministically isolated (first occurrence wins) and
// reported via ggui.ReportDiagnostic without panicking.
func (f *EachWidget[T, K]) setItems(list []T) {
	seen := make(map[K]bool, len(list))
	items, keys := f.keysOf(list, seen)
	f.removeGone(seen)
	f.returnLeaving(seen)
	for i, k := range keys {
		if e := f.entries[k]; e != nil {
			e.item.Set(items[i])
			e.position.Set(i)
		}
	}
	if len(items) != 0 && f.emptyDispose != nil {
		f.emptyDispose()
		f.emptyDispose, f.empty = nil, nil
	}
	if len(items) == 0 && f.emptyBuild != nil && f.emptyDispose == nil {
		f.empty, f.emptyDispose = f.scope.Mount(f.emptyBuild)
	}
	f.items, f.keys, f.stale = items, keys, true
	f.itemsGen++
	// A whole layout, not one the Scroll around holds: Invalidate
	// would have that Scroll check its size by it.
	ggui.Relayout(f.env)
}

// keysOf returns the deduplicated items and keys of list, adding each unique
// key to seen. If a key repeats, the first occurrence is kept at its index,
// subsequent duplicates are skipped, and a structured "duplicate-key"
// diagnostic is reported instead of panicking.
func (f *EachWidget[T, K]) keysOf(list []T, seen map[K]bool) ([]T, []K) {
	keys := make([]K, 0, len(list))
	var uniqueItems []T
	for i, value := range list {
		k := f.key(i, value)
		if seen[k] {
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
		seen[k] = true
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

// removeGone removes the rows whose keys are not in seen. Where each
// removed row was is looked up in one map of the last list, made only
// when a row is removed with a Transition: searching the list for every
// removed key made clearing a long list quadratic.
func (f *EachWidget[T, K]) removeGone(seen map[K]bool) {
	var was map[K]int
	leaving := len(f.leaving)
	for k, e := range f.entries {
		if seen[k] {
			continue
		}
		if was == nil && f.leaves(e) {
			was = make(map[K]int, len(f.keys))
			for i, k := range f.keys {
				was[k] = i
			}
		}
		f.remove(k, e, was)
	}
	if len(f.leaving) > leaving {
		f.sortLeaving()
	}
}

// returnLeaving brings back the rows on their way out whose keys are in
// seen again, in one pass over the rows leaving.
func (f *EachWidget[T, K]) returnLeaving(seen map[K]bool) {
	kept := 0
	for i, e := range f.leaving {
		k := f.leaveKeys[i]
		if seen[k] {
			f.entries[k] = e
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

// leaves reports whether the row e, once its item is removed, plays its
// Transition backwards rather than going at once.
func (f *EachWidget[T, K]) leaves(e *eachEntry[T]) bool {
	return f.transition != nil && !f.virtual() && !f.reduced && e.transition() != nil
}

// remove takes the row for k out of the list: disposed at once, or kept
// while it plays its Transition backwards. was holds each key's index in
// the list before this change, wherever a row leaves.
func (f *EachWidget[T, K]) remove(k K, e *eachEntry[T], was map[K]int) {
	delete(f.entries, k)
	if !f.leaves(e) {
		e.dispose()
		return
	}
	i, ok := was[k]
	if !ok {
		i = -1
	}
	e.index = i
	e.since = ggui.Now()
	f.leaving = append(f.leaving, e)
	f.leaveKeys = append(f.leaveKeys, k)
}

// sortLeaving puts the rows on their way out in the order of the places
// they left, which placeLeaving merges them back in by. Rows were removed
// in the order a map ranges, so without it one leaving row could land
// beside another's place instead of its own.
func (f *EachWidget[T, K]) sortLeaving() {
	order := make([]int, len(f.leaving))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(f.leaving[a].index, f.leaving[b].index) })
	leaving := make([]*eachEntry[T], len(order))
	keys := make([]K, len(order))
	for i, j := range order {
		leaving[i], keys[i] = f.leaving[j], f.leaveKeys[j]
	}
	f.leaving, f.leaveKeys = leaving, keys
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

// ItemExtent fixes every child's height (width, with Horizontal) to v. The
// list's size then follows from the count alone, and inside a Scroll only
// the children in view are built, laid out and painted: a list of tens of
// thousands of rows costs what the visible ones do.
func (f *EachWidget[T, K]) ItemExtent(v float64) *EachWidget[T, K] {
	defer property.Watch(&f.props, &f.extent)()
	f.extent = v
	return f
}

// Retain keeps at most n rows that are out of view mounted when virtualized
// inside a Scroll (defaults to DefaultVirtualRetain); negative values clamp
// to 0. Evicted rows are disposed and rebuilt, with fresh local state, when
// they scroll back in. A row holding focus or a pointer capture is never
// evicted. Use RetainAll to keep every built offscreen row mounted.
func (f *EachWidget[T, K]) Retain(n int) *EachWidget[T, K] {
	f.checkConfig()
	if n < 0 {
		n = 0
	}
	f.retain = n
	f.retainAll = false
	return f
}

// RetainAll disables LRU offscreen eviction for virtualized lists so every
// built row stays mounted until its key is removed or the list is disposed.
func (f *EachWidget[T, K]) RetainAll() *EachWidget[T, K] {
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
func (f *EachWidget[T, K]) entry(i int) *eachEntry[T] {
	k := f.keys[i]
	e := f.entries[k]
	if e == nil {
		e = &eachEntry[T]{item: ggui.State(f.items[i]), position: ggui.State(i)}
		e.item.WithEqual(f.itemEq) // nil, as for State, tells the row of every write
		e.widget, e.dispose = f.scope.MountAs(e, fmt.Sprint(k), func() ggui.Widget {
			w := f.build(k, EachItem[T]{Value: e.item, Index: e.position})
			if f.transition == nil {
				return w
			}
			t := f.transition(w)
			t.id = eachRowKey[K]{k} // the row keeps its animation when it moves
			return t
		})
		f.entries[k] = e
	}
	return e
}

// Layout implements Widget.
func (f *EachWidget[T, K]) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer f.props.Layout().EndLayout()
	f.env = env
	f.pin.port = scrollPortAlong(env, f.horizontal)
	f.mount.Layout(c, env)
	if len(f.items) == 0 && len(f.leaving) == 0 && f.empty != nil {
		return f.empty.Layout(c, env)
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
		return f.empty.Layout(c, env)
	}
	return f.layout(c, env)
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
	f.frame++
	f.visible = resize(f.visible, shown)
	f.virtualRects = resize(f.virtualRects, shown)
	f.rects = f.virtualRects
	crossMax := f.cross(c.Max())
	crossMin := f.stretched(crossMax, 0)
	var crossUsed float64
	for j := range shown {
		e := f.entry(f.first + j)
		f.touch++
		e.seen, e.touch = f.frame, f.touch
		w := e.widget
		f.visible[j] = w
		f.rects[j].Size = w.Layout(f.constraints(f.extent, f.extent, crossMin, crossMax), env)
		crossUsed = max(crossUsed, f.cross(f.rects[j].Size))
	}
	f.layoutPinned(pitch, gap, crossMin, crossMax, env)
	result := c.Constrain(f.size(total, f.stretched(crossMax, crossUsed)))
	f.evict()
	for j := range f.rects {
		f.placeRow(j, float64(f.first+j)*pitch, result)
	}
	return result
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
	for i, e := range f.leaving {
		t := e.transition()
		p := 0.0
		if t.duration > 0 {
			p = 1 - float64(now.Sub(e.since))/float64(t.duration)
		}
		if p <= 0 {
			e.dispose()
			continue
		}
		t.drive(p, true)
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
			children, entries = append(children, e.widget), append(entries, e)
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
	if len(f.leaving) > 0 {
		ggui.Invalidate(env)
	}
}

// evict disposes offscreen entries beyond Retain, least-recently-seen first.
func (f *EachWidget[T, K]) evict() {
	if f.retainAll || len(f.entries) <= f.retain {
		return
	}
	offscreen := 0
	for _, e := range f.entries {
		if e.seen != f.frame {
			offscreen++
		}
	}
	if offscreen <= f.retain {
		return
	}
	// A row holding the focus or a capture stays, off screen or not.
	out := make([]K, 0, offscreen)
	for k, e := range f.entries {
		if e.seen != f.frame && !ggui.GroupBusy(e) {
			out = append(out, k)
		}
	}
	if len(out) <= f.retain {
		return
	}
	slices.SortFunc(out, func(a, b K) int { return cmp.Compare(f.entries[a].touch, f.entries[b].touch) })
	for _, k := range out[:len(out)-f.retain] {
		f.entries[k].dispose()
		delete(f.entries, k)
	}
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
			child := f.visible[i]
			if ggui.IsVacant(child) {
				continue
			}
			if b, ok := baselineAt(child, f.virtualRects[i].Origin.Y); ok {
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
		f.paintLead(r)
	}
	f.placeKey(r)
	pinned, pinIndex, pinRect := f.pinned(r)
	list := func(dst *ggui.Canvas) {
		defer func() {
			if pinned != nil {
				dst.Group(pinned, func() { f.paintRow(dst, pinned.widget, pinRect, pinIndex, n) })
			}
		}()
		if !f.virtual() {
			for i, child := range f.children {
				if f.childEntries[i] == pinned {
					continue
				}
				rc := ggui.Rct(r.Origin.Add(f.rects[i].Origin), f.rects[i].Size)
				dst.Group(f.childEntries[i], func() { f.paintRow(dst, child, rc, i, n) })
			}
			return
		}
		for j, w := range f.visible {
			e := f.entries[f.keys[f.first+j]]
			if e == pinned {
				continue
			}
			rc := ggui.Rct(r.Origin.Add(f.rects[j].Origin), f.rects[j].Size)
			dst.Group(e, func() { f.paintRow(dst, w, rc, f.first+j, n) })
		}
	}
	if f.unlisted {
		list(dst)
		return
	}
	dst.Node(r, listNode(n), list)
}

// paintRow paints one row inside a list item that knows its place.
func (f *EachWidget[T, K]) paintRow(dst *ggui.Canvas, w ggui.Widget, rc ggui.Rect, i, n int) {
	if f.unlisted {
		dst.Paint(w, rc)
		return
	}
	dst.Node(rc, listItem(i, n), func(dst *ggui.Canvas) { dst.Paint(w, rc) })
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

// EstimatedExtent virtualizes rows of any size inside a Scroll: only the
// rows in view, and some way either side, are built, laid out and
// painted. A row is v long, along the list's axis, until it has been laid
// out, and as long as it was after. As the size of rows above the window
// comes to be known, or rows come in above it, the Scroll moves by as much,
// so what is in view stays where it is. ItemExtent, for rows all of one
// size, takes precedence. StickyHeaders keep to their rows.
//
//	widget.EachKeyed(messages, Message.ID, bubble).EstimatedExtent(120)
func (f *EachWidget[T, K]) EstimatedExtent(v float64) *EachWidget[T, K] {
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
	if f.stale {
		est.KeysChanged(f.keys)
		f.stale = false
	}
	n := len(f.items)
	gap := f.gapFor(env)
	est.Place(f.keys, f.estimate, gap)

	vp, ok := viewportAlong(env, f.horizontal)
	port := scrollPortAlong(env, f.horizontal)
	windowed := ok && n > 0
	// The window, in the list's own coordinates, where it will be once the
	// Scroll keeps the rows in view in place; and as far again either side,
	// so that a wheel's step finds its rows laid out, as does a window a
	// frame off where the list starts in it.
	lo := vp.Offset - f.lead + est.Moved(f.keys)
	reach := vp.Extent / 2
	f.first, f.last = 0, n
	if windowed {
		f.first = est.RowAt(max(lo-reach, 0))
	}

	crossMax := f.cross(c.Max())
	crossMin := f.stretched(crossMax, 0)
	var crossUsed float64
	f.frame++
	f.visible, f.virtualRects = f.visible[:0], f.virtualRects[:0]
	at, _ := est.Start(f.first)
	i, resized := f.first, false
	for ; i < n && (!windowed || at < lo+vp.Extent+reach); i++ {
		e := f.entry(i)
		f.touch++
		e.seen, e.touch = f.frame, f.touch
		s := e.widget.Layout(f.constraints(0, ggui.Unbounded, crossMin, crossMax), env)
		resized = est.MeasureAt(i, f.keys[i], f.main(s)) || resized
		f.visible = append(f.visible, e.widget)
		f.virtualRects = append(f.virtualRects, ggui.Rect{Size: s})
		crossUsed = max(crossUsed, f.cross(s))
		at += f.main(s) + gap
	}
	f.rects = f.virtualRects
	f.last = i
	if resized {
		est.Place(f.keys, f.estimate, gap)
	}

	total := est.Total()
	result := c.Constrain(f.size(total, f.stretched(crossMax, crossUsed)))
	f.evict()
	for j := range f.rects {
		at, _ := est.Start(f.first + j)
		f.placeRow(j, at, result)
	}

	d := est.TakeMoved(f.keys)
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
// lays out again when that moved: under a header, or padded.
func (f *EachWidget[T, K]) paintLead(r ggui.Rect) {
	p := f.pin.port
	if p == nil {
		return
	}
	lead := xutil.Pick(f.horizontal, r.Origin.X-p.rect.Origin.X, r.Origin.Y-p.rect.Origin.Y) + p.visualOffset()
	if lead != f.lead {
		f.lead = lead
		ggui.Relayout(f.env)
		reactive.RequestLayout()
	}
}
