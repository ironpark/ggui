package ui

import (
	"fmt"
	"maps"
	"math"
	"strconv"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/sumtree"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// TreeWidget is a hierarchy of keyed rows, each indented by its depth with a
// disclosure chevron when it has children. It follows the WAI-ARIA tree
// pattern: one row is the Tab stop and the arrow keys move between, open and
// close the rest. Build one with Tree.
type TreeWidget[T any, K comparable] struct {
	widgetseal.Impl
	props         property.Owner
	key           func(T) K
	children      func(T) []T
	expanded      *ggui.StateValue[ggui.Binding[map[K]bool]]
	ownedExpanded bool // true when expanded map is owned internally (O(1) toggle, no map clone)
	ownedMap      map[K]bool
	ownedVer      *ggui.StateValue[uint64]
	collapsed     bool // expanded holds the closed items, and the rest are open
	onToggle      func(T, bool)
	selected      ggui.Binding[K]
	localSelected *ggui.StateValue[K]
	onSelect      func(T)
	label         func(T) string
	name          string
	rowH          float64
	indent        float64
	noChevrons    bool
	height        float64

	// Pre-order flat arena rebuilt only when roots changes, plus a sumtree.VisTree
	// maintaining visible pre-order spans and per-collapsed detached fragments so
	// Expand/Collapse toggles run in O(log V) without DFS or []treeEntry rebuilds.
	arenaDerived     *reactive.DerivedValue[*treeArena[T, K]]
	nextArenaVer     uint64
	arena            *treeArena[T, K]
	vis              sumtree.VisTree
	isOpen           []bool
	detached         map[int32][]sumtree.Span
	spanScratch      []sumtree.Span
	appliedArenaVer  uint64
	appliedCollapsed bool
	appliedOwned     bool
	appliedBinding   ggui.Binding[map[K]bool]
	appliedOpen      map[K]bool
	syncedMapVer     uint64
	hasSyncedMapVer  bool

	labelFn func(ggui.Readable[T]) ggui.Widget
	body    *treeBody[T, K]
	scroll  *widget.ScrollWidget
	offset  *ggui.StateValue[float64]
	content ggui.Widget
	viewH   float64
	nav     rovingRows[treeEntry[T, K], K]

	// measuring is set in Layout, which a row that holds the tree itself
	// would enter again.
	measuring bool
}

// treeArenaNode is one item in the static pre-order flat node arena.
// Every descendant of node u lies in the contiguous half-open range [u+1, subEnd).
type treeArenaNode[T any, K comparable] struct {
	item        T
	key         K
	parent      int32 // parent nodeID in arena, or -1 for roots
	subEnd      int32 // exclusive end of subtree in pre-order
	depth       int32
	hasChildren bool
}

type treeArena[T any, K comparable] struct {
	nodes     []treeArenaNode[T, K]
	keyToNode map[K]int32
	ver       uint64
}

// treeEntry is one visible row of the flattened tree.
type treeEntry[T any, K comparable] struct {
	item        T
	key         K
	depth       int
	parent      int // the parent's arena nodeID, or -1
	hasChildren bool
	open        bool
}

type treeEntryMeta struct {
	depth       int32
	parent      int32
	hasChildren bool
	open        bool
}

// Tree creates a tree over roots: key identifies every item, unique across
// the whole tree, so a row's widgets survive expand, collapse and edits;
// children lists an item's children; label builds a row's content from its
// item as a Readable that follows the tree.
//
//	ui.Tree(roots, func(f File) string { return f.Path },
//		func(f File) []File { return f.Children },
//		func(f ggui.Readable[File]) ggui.Widget {
//			return widget.TextOf(ggui.Map(f, func(f File) string { return f.Name }))
//		},
//	).RowName(func(f File) string { return f.Name }).BindSelected(chosen).Height(320)
func Tree[T any, K comparable](roots ggui.Readable[[]T], key func(T) K, children func(T) []T, label func(ggui.Readable[T]) ggui.Widget) *TreeWidget[T, K] {
	t := &TreeWidget[T, K]{
		key:           key,
		children:      children,
		labelFn:       label,
		rowH:          32,
		indent:        16,
		ownedExpanded: true,
		ownedMap:      map[K]bool{},
		ownedVer:      ggui.State(uint64(1)),
	}
	t.label = func(item T) string { return sprint(key(item)) }
	t.expanded = ggui.State[ggui.Binding[map[K]bool]](nil)
	t.arenaDerived = reactive.Derived(func() *treeArena[T, K] {
		return t.buildArena(reactive.Get(roots))
	})
	t.offset = ggui.State(0.0)
	t.body = newTreeBody(t)
	t.scroll = widget.Scroll(t.body).BindOffset(t.offset)
	t.content = t.body
	return t
}

func (t *TreeWidget[T, K]) buildArena(roots []T) *treeArena[T, K] {
	capHint := len(roots)
	if t.arena != nil && len(t.arena.nodes) > capHint {
		capHint = len(t.arena.nodes)
	}
	nodes := make([]treeArenaNode[T, K], 0, capHint)
	keyToNode := make(map[K]int32, capHint)
	var walk func(items []T, depth, parent int32)
	walk = func(items []T, depth, parent int32) {
		for _, item := range items {
			kids := t.children(item)
			k := t.key(item)
			id := int32(len(nodes))
			nodes = append(nodes, treeArenaNode[T, K]{
				item:        item,
				key:         k,
				parent:      parent,
				depth:       depth,
				hasChildren: len(kids) > 0,
			})
			if _, dup := keyToNode[k]; !dup {
				keyToNode[k] = id
			}
			if len(kids) > 0 {
				walk(kids, depth+1, id)
			}
			nodes[id].subEnd = int32(len(nodes))
		}
	}
	walk(roots, 0, -1)
	t.nextArenaVer++
	return &treeArena[T, K]{
		nodes:     nodes,
		keyToNode: keyToNode,
		ver:       t.nextArenaVer,
	}
}

func (t *TreeWidget[T, K]) rebuildBody() {
	if t.height > 0 {
		t.content = t.scroll
	} else {
		t.content = t.body
	}
}

// sync updates the pre-order arena and VisTree to reflect the latest roots and
// expanded/collapsed state. On single toggles performed by setOpen, Layout hits
// the O(1) fast path without scanning the map or rebuilding VisTree.
func (t *TreeWidget[T, K]) sync(tracked bool) {
	var arena *treeArena[T, K]
	var b ggui.Binding[map[K]bool]
	var ownedVer uint64
	if tracked {
		arena = reactive.Get(t.arenaDerived)
		b = reactive.Get(t.expanded)
		if t.ownedExpanded {
			ownedVer = reactive.Get(t.ownedVer)
		}
	} else {
		arena = reactive.Peek(t.arenaDerived)
		b = reactive.Peek(t.expanded)
		if t.ownedExpanded {
			ownedVer = reactive.Peek(t.ownedVer)
		}
	}

	var curMap map[K]bool
	var mapVer uint64
	var hasMapVer bool
	if t.ownedExpanded {
		curMap = t.ownedMap
		mapVer = ownedVer
		hasMapVer = true
	} else if b != nil {
		if tracked {
			curMap = reactive.Get(b)
		} else {
			curMap = reactive.Peek(b)
		}
		if ls, ok := b.(reactive.LayoutSource); ok {
			mapVer = ls.LayoutVersion()
			hasMapVer = true
		}
	}

	arenaChanged := arena.ver != t.appliedArenaVer
	modeChanged := t.collapsed != t.appliedCollapsed || t.ownedExpanded != t.appliedOwned || (!t.ownedExpanded && !property.Same(b, t.appliedBinding))

	if !arenaChanged && !modeChanged {
		if hasMapVer && t.hasSyncedMapVer && mapVer == t.syncedMapVer {
			return
		}
		// External map update on the same arena and mode: apply incremental O(log V) toggles.
		t.diffExternalMap(curMap)
		t.syncedMapVer = mapVer
		t.hasSyncedMapVer = hasMapVer
		return
	}

	// Arena or expand/collapse mode changed: rebuild isOpen and VisTree once.
	t.arena = arena
	t.appliedArenaVer = arena.ver
	t.appliedCollapsed = t.collapsed
	t.appliedOwned = t.ownedExpanded
	t.appliedBinding = b
	t.syncedMapVer = mapVer
	t.hasSyncedMapVer = hasMapVer

	if t.detached != nil {
		clear(t.detached)
	}
	n := len(arena.nodes)
	if cap(t.isOpen) < n {
		t.isOpen = make([]bool, n)
	} else {
		t.isOpen = t.isOpen[:n]
	}
	for i := range n {
		nd := &arena.nodes[i]
		t.isOpen[i] = nd.hasChildren && (curMap[nd.key] != t.collapsed)
	}
	if !t.ownedExpanded {
		if t.appliedOpen == nil {
			t.appliedOpen = make(map[K]bool, len(curMap))
		} else {
			clear(t.appliedOpen)
		}
		for k, v := range curMap {
			if v {
				t.appliedOpen[k] = true
			}
		}
	} else if t.appliedOpen != nil {
		clear(t.appliedOpen)
	}

	t.rebuildVis()
	if arenaChanged && t.body != nil {
		t.body.pruneRemoved(arena.keyToNode)
	}
}

func (t *TreeWidget[T, K]) diffExternalMap(curMap map[K]bool) {
	if t.arena == nil {
		return
	}
	if t.appliedOpen == nil {
		t.appliedOpen = make(map[K]bool, len(curMap))
	}
	// If the map changed broadly relative to the tree size, a single-pass
	// subEnd-jumping VisTree rebuild is faster than many individual toggles.
	n := len(t.arena.nodes)
	if len(curMap)+len(t.appliedOpen) > max(64, n) {
		clear(t.appliedOpen)
		for k, v := range curMap {
			if v {
				t.appliedOpen[k] = true
			}
		}
		if t.detached != nil {
			clear(t.detached)
		}
		for i := range n {
			nd := &t.arena.nodes[i]
			t.isOpen[i] = nd.hasChildren && (curMap[nd.key] != t.collapsed)
		}
		t.rebuildVis()
		return
	}

	// Apply only the keys whose membership changed via O(log V) toggleNode.
	for k, v := range curMap {
		if v && !t.appliedOpen[k] {
			t.appliedOpen[k] = true
			t.toggleNode(k, !t.collapsed)
		}
	}
	for k := range t.appliedOpen {
		if !curMap[k] {
			delete(t.appliedOpen, k)
			t.toggleNode(k, t.collapsed)
		}
	}
}

func (t *TreeWidget[T, K]) rebuildVis() {
	n := int32(len(t.arena.nodes))
	if n == 0 {
		t.vis.Reset(0)
		return
	}
	spans := t.collectVisibleSpans(0, n)
	t.vis.ResetSpans(spans)
}

func (t *TreeWidget[T, K]) collectVisibleSpans(lo, hi int32) []sumtree.Span {
	nodes := t.arena.nodes
	isOpen := t.isOpen
	t.spanScratch = t.spanScratch[:0]
	for id := lo; id < hi; {
		if n := len(t.spanScratch); n > 0 && t.spanScratch[n-1].Hi == id {
			t.spanScratch[n-1].Hi = id + 1
		} else {
			t.spanScratch = append(t.spanScratch, sumtree.Span{Lo: id, Hi: id + 1})
		}
		if nodes[id].hasChildren && !isOpen[id] {
			id = nodes[id].subEnd
		} else {
			id++
		}
	}
	return t.spanScratch
}

func (t *TreeWidget[T, K]) toggleNode(k K, open bool) {
	arena := t.arena
	if arena == nil {
		return
	}
	id, ok := arena.keyToNode[k]
	if !ok {
		return
	}
	nd := &arena.nodes[id]
	if !nd.hasChildren || t.isOpen[id] == open {
		return
	}
	t.isOpen[id] = open
	if _, visible := t.vis.RankOf(id); !visible {
		// Hidden inside a collapsed ancestor: invalidate cached detached spans
		// on ancestors so expanding any ancestor reflects the updated nested state.
		delete(t.detached, id)
		for p := nd.parent; p >= 0; p = arena.nodes[p].parent {
			delete(t.detached, p)
		}
		return
	}
	if !open {
		if det := t.vis.RemoveRange(id+1, nd.subEnd); len(det) > 0 {
			if t.detached == nil {
				t.detached = make(map[int32][]sumtree.Span)
			}
			t.detached[id] = det
		}
		return
	}
	if det, ok := t.detached[id]; ok {
		delete(t.detached, id)
		t.vis.InsertSpans(det)
		return
	}
	if spans := t.collectVisibleSpans(id+1, nd.subEnd); len(spans) > 0 {
		t.vis.InsertSpans(spans)
	}
}

func (t *TreeWidget[T, K]) isVisibleKey(k K) bool {
	if t.arena == nil {
		return false
	}
	id, ok := t.arena.keyToNode[k]
	if !ok {
		return false
	}
	_, vis := t.vis.RankOf(id)
	return vis
}

func (t *TreeWidget[T, K]) firstVisibleKey() (K, bool) {
	var zero K
	if t.arena == nil || t.vis.VisibleCount() == 0 {
		return zero, false
	}
	id, ok := t.vis.At(0)
	if !ok {
		return zero, false
	}
	return t.arena.nodes[id].key, true
}

// BindExpanded binds the set of open items' keys: the chevrons, arrow keys
// and accessibility actions write it. Without it the tree keeps its own,
// starting fully collapsed.
func (t *TreeWidget[T, K]) BindExpanded(b ggui.Binding[map[K]bool]) *TreeWidget[T, K] {
	property.Require(b, "BindExpanded")
	t.bindOpen(b, false)
	return t
}

// BindCollapsed binds the set of closed items' keys instead: every item
// with children not in it is open, so a tree that grows shows its new
// items open, as a list of changes does.
func (t *TreeWidget[T, K]) BindCollapsed(b ggui.Binding[map[K]bool]) *TreeWidget[T, K] {
	property.Require(b, "BindCollapsed")
	t.bindOpen(b, true)
	return t
}

// Collapsed detaches a closed-set binding and closes the keys in closed,
// opening every other item, which the tree then keeps as its own state.
func (t *TreeWidget[T, K]) Collapsed(closed map[K]bool) *TreeWidget[T, K] {
	t.setOwnedOpen(closed, true)
	return t
}

func (t *TreeWidget[T, K]) bindOpen(b ggui.Binding[map[K]bool], collapsed bool) {
	if t.ownedExpanded || t.collapsed != collapsed || !property.Same(reactive.Peek(t.expanded), b) {
		t.ownedExpanded = false
		t.ownedMap = nil
		t.collapsed = collapsed
		t.hasSyncedMapVer = false
		reactive.Set(t.expanded, b)
		t.props.Changed()
	}
}

func (t *TreeWidget[T, K]) setOwnedOpen(m map[K]bool, collapsed bool) {
	t.ownedExpanded = true
	if m == nil {
		t.ownedMap = map[K]bool{}
	} else {
		t.ownedMap = maps.Clone(m)
	}
	t.collapsed = collapsed
	t.hasSyncedMapVer = false
	reactive.Set(t.expanded, nil)
	reactive.Set(t.ownedVer, reactive.Peek(t.ownedVer)+1)
	t.props.Changed()
}

// OnToggle runs when the user opens or closes an item, with the item and
// whether it is open now: a tree that reads its children lazily loads
// them here.
func (t *TreeWidget[T, K]) OnToggle(fn func(item T, open bool)) *TreeWidget[T, K] {
	t.onToggle = fn
	return t
}

// Expanded detaches an expanded-set binding and opens the keys in open,
// which the tree then keeps as its own state.
func (t *TreeWidget[T, K]) Expanded(open map[K]bool) *TreeWidget[T, K] {
	t.setOwnedOpen(open, false)
	return t
}

// BindSelected binds the key of the selected row: a click, Space or Enter
// sets it, and so does moving with the arrow keys.
func (t *TreeWidget[T, K]) BindSelected(b ggui.Binding[K]) *TreeWidget[T, K] {
	property.Require(b, "BindSelected")
	if !property.Same(t.selected, b) {
		t.selected = b
		t.props.Changed()
	}
	return t
}

// Selected detaches a selection binding and selects a local row key.
func (t *TreeWidget[T, K]) Selected(v K) *TreeWidget[T, K] {
	if t.localSelected == nil {
		t.localSelected = ggui.State(v)
	} else {
		reactive.Set(t.localSelected, v)
	}
	return t.BindSelected(t.localSelected)
}

// OnSelect fires with the item whose row was clicked or activated with
// Space or Enter. Arrow-key moves select without firing it.
func (t *TreeWidget[T, K]) OnSelect(fn func(T)) *TreeWidget[T, K] { t.onSelect = fn; return t }

// RowName names each row for Probe.Find, the inspector and screen readers;
// the default is the key.
func (t *TreeWidget[T, K]) RowName(fn func(T) string) *TreeWidget[T, K] { t.label = fn; return t }

// Name sets the tree's accessible name.
func (t *TreeWidget[T, K]) Name(name string) *TreeWidget[T, K] {
	defer property.Watch(&t.props, &t.name)()
	t.name = name
	return t
}

// RowHeight fixes every row's height; the default is 32. With Height the
// tree then lays out only the rows in view.
func (t *TreeWidget[T, K]) RowHeight(h float64) *TreeWidget[T, K] {
	defer property.Watch(&t.props, &t.rowH)()
	t.rowH = max(1, h)
	return t
}

// Indent sets how far each level is inset from its parent; the default is 16.
func (t *TreeWidget[T, K]) Indent(px float64) *TreeWidget[T, K] {
	defer property.Watch(&t.props, &t.indent)()
	t.indent = max(0, px)
	return t
}

// Chevrons shows or hides the chevron that turns as a row opens, and the
// room it takes; shown by default. A tree without them says a row opens
// in its label, as a folder's icon does, and a row still opens on a press
// that selects it only if OnSelect opens it.
func (t *TreeWidget[T, K]) Chevrons(show bool) *TreeWidget[T, K] {
	defer property.Watch(&t.props, &t.noChevrons)()
	t.noChevrons = !show
	return t
}

// Height bounds the tree and scrolls its rows. Without it the tree is as
// tall as its visible rows.
func (t *TreeWidget[T, K]) Height(h float64) *TreeWidget[T, K] {
	defer property.Watch(&t.props, &t.height)()
	was := t.height > 0
	t.height = h
	if was != (h > 0) {
		t.rebuildBody()
	}
	return t
}

func (t *TreeWidget[T, K]) row(key K, entry ggui.Source[treeEntry[T, K]], label func(ggui.Readable[T]) ggui.Widget) ggui.Widget {
	item := ggui.Map(entry, func(e treeEntry[T, K]) T { return e.item })
	e := reactive.Peek(entry)
	r := &treeRow[T, K]{tree: t, entry: entry, key: key, label: widget.Align(label(item)).At(0, .5)}
	r.toggle.row = r
	r.toggle.id = treeToggleID[K]{t.scroll.HitID(), key}
	r.box = widget.Box(r.label)
	r.Role = ggui.RoleTreeItem
	r.SetName(t.label(e.item))
	r.AutoKey()
	return r
}

// Layout implements Widget.
func (t *TreeWidget[T, K]) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	if t.measuring {
		reactive.PanicSelfNested(t, "")
	}
	t.measuring = true
	defer func() { t.measuring = false }()
	defer t.props.Layout().EndLayout()
	if t.height > 0 {
		h := min(t.height, c.MaxH)
		c.MinH, c.MaxH = h, h
	}
	sz := ggui.MeasureWidget(t.content, c, env)
	t.viewH = sz.H
	return sz
}

// Paint implements Widget.
func (t *TreeWidget[T, K]) Paint(dst *ggui.Canvas, r ggui.Rect) {
	dst.Node(r, ggui.SemanticsNode{Role: ggui.RoleTree, Name: t.name}, func(dst *ggui.Canvas) { dst.Paint(t.content, r) })
}

// setOpen opens or closes item, keyed k, updating VisTree in O(log V).
func (t *TreeWidget[T, K]) setOpen(item T, k K, open bool) {
	t.sync(false)
	stored := open != t.collapsed
	if t.ownedExpanded {
		if t.ownedMap[k] == stored {
			return
		}
		if stored {
			t.ownedMap[k] = true
		} else {
			delete(t.ownedMap, k)
		}
		t.toggleNode(k, open)
		nextVer := reactive.Peek(t.ownedVer) + 1
		t.syncedMapVer = nextVer
		t.hasSyncedMapVer = true
		reactive.Set(t.ownedVer, nextVer)
		ggui.Relayout(t.body.env)
		if t.onToggle != nil {
			t.onToggle(item, open)
		}
		return
	}
	b := reactive.Peek(t.expanded)
	if b == nil {
		return
	}
	cur := reactive.Peek(b)
	if cur[k] == stored {
		return
	}
	t.toggleNode(k, open)
	if t.appliedOpen == nil {
		t.appliedOpen = make(map[K]bool, len(cur)+1)
	}
	if stored {
		t.appliedOpen[k] = true
	} else {
		delete(t.appliedOpen, k)
	}
	reactive.Set(b, controlkit.WithKey(cur, k, stored))
	if ls, ok := b.(reactive.LayoutSource); ok {
		t.syncedMapVer = ls.LayoutVersion()
		t.hasSyncedMapVer = true
	}
	ggui.Relayout(t.body.env)
	if t.onToggle != nil {
		t.onToggle(item, open)
	}
}

// moveToVis focuses visible row visIdx (holding arena nodeID), selects it when
// selection is bound, and scrolls it into view.
func (t *TreeWidget[T, K]) moveToVis(visIdx int, nodeID int32) {
	if t.arena == nil || int(nodeID) < 0 || int(nodeID) >= len(t.arena.nodes) {
		return
	}
	k := t.arena.nodes[nodeID].key
	t.nav.ask(k)
	if t.selected != nil {
		reactive.Set(t.selected, k)
	}
	if t.height > 0 {
		revealRow(t.offset, visIdx, t.rowH, t.viewH)
	}
	t.props.Changed()
}

func (t *TreeWidget[T, K]) activate(item T, k K) {
	if t.selected != nil {
		reactive.Set(t.selected, k)
	}
	if t.onSelect != nil {
		t.onSelect(item)
	}
}

// treeMountedRow is one mounted row widget keyed by K with intrusive LRU links
// for bounded offscreen retention when virtualized.
type treeMountedRow[T any, K comparable] struct {
	entry    ggui.StateValue[treeEntry[T, K]]
	widget   ggui.Widget
	dispose  func()
	key      K
	arenaVer uint64
	meta     treeEntryMeta
	seen     uint64
	lruPrev  *treeMountedRow[T, K]
	lruNext  *treeMountedRow[T, K]
	inLRU    bool
}

func (e *treeMountedRow[T, K]) InternalGroupKey(widgetseal.Token) any { return e.key }

// treeBody renders the visible rows of a TreeWidget directly from its
// sumtree.VisTree and pre-order arena without materializing a flat []treeEntry.
type treeBody[T any, K comparable] struct {
	widgetseal.Impl
	tree       *TreeWidget[T, K]
	mount      *ggui.ComponentWidget
	scope      ggui.Scope
	env        ggui.Env
	rows       map[K]*treeMountedRow[T, K]
	lruHead    *treeMountedRow[T, K]
	lruTail    *treeMountedRow[T, K]
	frame      uint64
	seenCount  int
	retain     int
	visible    []*treeMountedRow[T, K]
	rects      []ggui.Rect
	rowEnv     ggui.InternalViewportFork
	rowEnvFn   func() (ggui.Env, bool)
	mountRowFn func(ggui.Build) ggui.Widget
	mountEntry *treeMountedRow[T, K]
}

func formatTreeKey[K comparable](k K) string {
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

func newTreeBody[T any, K comparable](t *TreeWidget[T, K]) *treeBody[T, K] {
	b := &treeBody[T, K]{
		tree:   t,
		rows:   make(map[K]*treeMountedRow[T, K]),
		retain: widget.DefaultVirtualRetain,
	}
	b.rowEnvFn = func() (ggui.Env, bool) { return b.env, true }
	b.mountRowFn = func(ggui.Build) ggui.Widget {
		e := b.mountEntry
		return b.tree.row(e.key, &e.entry, b.tree.labelFn)
	}
	b.mount = ggui.Component(func(ggui.Build) ggui.Widget {
		b.scope = ggui.CurrentScope()
		reactive.OnCleanup(func() {
			for _, e := range b.rows {
				e.dispose()
			}
			clear(b.rows)
			clear(b.visible)
			b.visible = b.visible[:0]
			b.rects = b.rects[:0]
			b.lruHead, b.lruTail = nil, nil
		})
		return nil
	})
	return b
}

func (b *treeBody[T, K]) pruneRemoved(keyToNode map[K]int32) {
	for k, e := range b.rows {
		if _, ok := keyToNode[k]; !ok {
			b.lruRemove(e)
			delete(b.rows, k)
			e.dispose()
		}
	}
}

func (b *treeBody[T, K]) ensureRow(nd *treeArenaNode[T, K], open bool, arenaVer uint64) *treeMountedRow[T, K] {
	meta := treeEntryMeta{
		depth:       nd.depth,
		parent:      nd.parent,
		hasChildren: nd.hasChildren,
		open:        open,
	}
	if e := b.rows[nd.key]; e != nil {
		if e.arenaVer != arenaVer || e.meta != meta {
			e.arenaVer = arenaVer
			e.meta = meta
			reactive.Set(&e.entry, treeEntry[T, K]{
				item:        nd.item,
				key:         nd.key,
				depth:       int(nd.depth),
				parent:      int(nd.parent),
				hasChildren: nd.hasChildren,
				open:        open,
			})
		}
		return e
	}
	e := &treeMountedRow[T, K]{
		key:      nd.key,
		arenaVer: arenaVer,
		meta:     meta,
	}
	reactive.InitState(&e.entry, treeEntry[T, K]{
		item:        nd.item,
		key:         nd.key,
		depth:       int(nd.depth),
		parent:      int(nd.parent),
		hasChildren: nd.hasChildren,
		open:        open,
	}, nil)
	prev := b.mountEntry
	b.mountEntry = e
	defer func() { b.mountEntry = prev }()
	e.widget, e.dispose = b.scope.MountBuildAs(e, formatTreeKey(nd.key), b.rowEnvFn, b.mountRowFn)
	b.rows[nd.key] = e
	b.lruPushFront(e)
	return e
}

func (b *treeBody[T, K]) markSeen(e *treeMountedRow[T, K]) {
	if e.seen != b.frame {
		e.seen = b.frame
		b.seenCount++
	}
	b.lruMoveToFront(e)
}

func (b *treeBody[T, K]) lruPushFront(e *treeMountedRow[T, K]) {
	if e.inLRU {
		b.lruMoveToFront(e)
		return
	}
	e.inLRU = true
	e.lruPrev = nil
	e.lruNext = b.lruHead
	if b.lruHead != nil {
		b.lruHead.lruPrev = e
	} else {
		b.lruTail = e
	}
	b.lruHead = e
}

func (b *treeBody[T, K]) lruRemove(e *treeMountedRow[T, K]) {
	if !e.inLRU {
		return
	}
	if e.lruPrev != nil {
		e.lruPrev.lruNext = e.lruNext
	} else {
		b.lruHead = e.lruNext
	}
	if e.lruNext != nil {
		e.lruNext.lruPrev = e.lruPrev
	} else {
		b.lruTail = e.lruPrev
	}
	e.lruPrev, e.lruNext, e.inLRU = nil, nil, false
}

func (b *treeBody[T, K]) lruMoveToFront(e *treeMountedRow[T, K]) {
	if b.lruHead == e {
		return
	}
	if e.inLRU {
		if e.lruPrev != nil {
			e.lruPrev.lruNext = e.lruNext
		}
		if e.lruNext != nil {
			e.lruNext.lruPrev = e.lruPrev
		} else {
			b.lruTail = e.lruPrev
		}
	}
	e.inLRU = true
	e.lruPrev = nil
	e.lruNext = b.lruHead
	if b.lruHead != nil {
		b.lruHead.lruPrev = e
	} else {
		b.lruTail = e
	}
	b.lruHead = e
}

func (b *treeBody[T, K]) evict() {
	if len(b.rows)-b.seenCount <= b.retain {
		return
	}
	kept := 0
	evict := b.lruTail
	for cur := b.lruTail; cur != nil && cur.seen != b.frame; {
		prev := cur.lruPrev
		if ggui.GroupBusy(cur) {
			cur = prev
			continue
		}
		if kept < b.retain {
			kept++
			cur = prev
			continue
		}
		for evict != nil && ggui.GroupBusy(evict) {
			evict = evict.lruPrev
		}
		if evict == nil {
			break
		}
		victim := evict
		evict = victim.lruPrev
		b.lruRemove(victim)
		delete(b.rows, victim.key)
		victim.dispose()
		cur = prev
	}
}

func treeFixedRange(n int, pitch, at, extent float64) (first, last int) {
	if n <= 0 || math.IsNaN(at) || math.IsNaN(extent) {
		return 0, 0
	}
	if pitch <= 0 || math.IsNaN(pitch) {
		return 0, n
	}
	if math.IsInf(at, 1) {
		return n, n
	}
	if at > 0 {
		f := math.Floor(at / pitch)
		if f >= float64(n) {
			return n, n
		}
		first = int(f)
	}
	end := at + extent
	if math.IsInf(end, 1) {
		return first, n
	}
	if end <= 0 {
		return first, first
	}
	l := math.Ceil(end / pitch)
	if l >= float64(n) {
		return first, n
	}
	last = max(int(l), first)
	return first, last
}

func (b *treeBody[T, K]) measureRow(e *treeMountedRow[T, K], c ggui.Constraints, env ggui.Env) ggui.Size {
	defer ggui.EndParentLayoutIn(env, e)
	defer ggui.EnterLayoutSlotIn(env, e, 0).Leave()
	return ggui.MeasureWidget(e.widget, c, env)
}

func (b *treeBody[T, K]) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	t := b.tree
	b.env = env
	b.mount.Layout(c, env)
	t.sync(true)

	visCount := t.vis.VisibleCount()
	if visCount == 0 {
		clear(b.visible)
		b.visible = b.visible[:0]
		b.rects = b.rects[:0]
		b.frame++
		b.seenCount = 0
		b.evict()
		return c.Constrain(ggui.Size{})
	}

	pitch := t.rowH
	totalH := float64(visCount) * pitch
	first, last := 0, visCount
	if t.height > 0 {
		if vp, ok := widget.ScrollViewportOf(env); ok && !vp.Horizontal {
			first, last = treeFixedRange(visCount, pitch, vp.Offset, vp.Extent)
		}
	}

	shown := last - first
	prevVis := len(b.visible)
	if cap(b.visible) < shown {
		b.visible = make([]*treeMountedRow[T, K], shown)
		b.rects = make([]ggui.Rect, shown)
	} else {
		b.visible = b.visible[:shown]
		b.rects = b.rects[:shown]
	}

	rowEnv := env
	if t.height > 0 {
		rowEnv = b.rowEnv.Env(env, widgetseal.Token{})
	}
	rowMinW := c.MinW
	if c.MaxW < ggui.Unbounded {
		rowMinW = c.MaxW
	}
	rowCS := ggui.Constraints{MinW: rowMinW, MaxW: c.MaxW, MinH: pitch, MaxH: pitch}

	b.frame++
	b.seenCount = 0
	nodes := t.arena.nodes
	isOpen := t.isOpen
	arenaVer := t.arena.ver
	maxW := rowMinW
	for j := range shown {
		visIdx := first + j
		nodeID, _ := t.vis.At(visIdx)
		nd := &nodes[nodeID]
		e := b.ensureRow(nd, nd.hasChildren && isOpen[nodeID], arenaVer)
		b.markSeen(e)
		sz := b.measureRow(e, rowCS, rowEnv)
		b.visible[j] = e
		b.rects[j] = ggui.Rct(ggui.Pt(0, float64(visIdx)*pitch), sz)
		maxW = max(maxW, sz.W)
	}
	if shown < prevVis {
		clear(b.visible[shown:prevVis])
	}
	result := c.Constrain(ggui.Sz(maxW, totalH))
	for j := range shown {
		b.rects[j].Size.W = result.W
	}
	b.evict()
	return result
}

func (b *treeBody[T, K]) Paint(dst *ggui.Canvas, r ggui.Rect) {
	tok := widgetseal.Token{}
	if e, ok := dst.InternalPressedGroup(tok).(*treeMountedRow[T, K]); ok && e.seen != b.frame && b.rows[e.key] == e && b.tree.isVisibleKey(e.key) {
		dst.InternalPreservePressedGroup(tok, e)
	}
	for j, e := range b.visible {
		if e == nil {
			continue
		}
		rc := ggui.Rct(r.Origin.Add(b.rects[j].Origin), b.rects[j].Size)
		dst.Group(e, func() { dst.PaintSlot(e, 0, e.widget, rc) })
	}
}

// treeRow is one visible item: indent, chevron and label.
type treeRow[T any, K comparable] struct {
	widgetseal.Impl
	ggui.Interactive
	tree   *TreeWidget[T, K]
	entry  ggui.Readable[treeEntry[T, K]]
	key    K
	label  ggui.Widget
	box    *widget.BoxWidget
	toggle treeToggle[T, K]
	env    ggui.Env
	theme  *theme.Theme
	motion time.Duration
	clip   ggui.Canvas // the Canvas its content paints through, made anew each frame
}

// treeToggle is the chevron's click target.
type treeToggle[T any, K comparable] struct {
	row *treeRow[T, K]
	id  any
}

// A tree rebuild replaces its row groups. Identify each chevron by the
// tree and row key so it keeps its press across that rebuild.
type treeToggleID[K comparable] struct {
	tree any
	key  K
}

func (g *treeToggle[T, K]) HitID() any {
	return g.id
}

// HandlePointer implements PointerHandler: a click opens or closes the row.
func (g *treeToggle[T, K]) HandlePointer(ev ggui.PointerEvent) bool {
	if ev.Kind == ggui.PointerTap && ev.Button == ggui.MouseButtonLeft {
		g.row.setOpen(!reactive.Peek(g.row.entry).open)
	}
	return ev.Kind != ggui.PointerScroll
}

// chevronX is where the row's chevron starts, and inset where its label
// does.
func (r *treeRow[T, K]) chevronX(e treeEntry[T, K]) float64 {
	return themeOrDefault(r.theme).Space + float64(e.depth)*r.tree.indent
}
func (r *treeRow[T, K]) inset(e treeEntry[T, K]) float64 {
	th := themeOrDefault(r.theme)
	if r.tree.noChevrons {
		return r.chevronX(e)
	}
	return r.chevronX(e) + th.IconSize + th.Space/2
}

func (r *treeRow[T, K]) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	r.env, r.theme = env, themeOf(env)
	r.Sync()
	e := reactive.Get(r.entry)
	r.SetName(r.tree.label(e.item))
	r.motion = env.Motion(r.theme.MotionFast)
	r.box.Padding(ggui.EdgeInsets{Left: r.inset(e), Right: 8}).Height(r.tree.rowH)
	return r.box.Layout(c, env)
}

func (r *treeRow[T, K]) chosen() bool {
	return r.tree.selected != nil && reactive.Get(r.tree.selected) == r.key
}

// Describe implements ggui.Describer: a tree item reports its depth, whether
// it is open when it has children, and whether it is selected.
func (r *treeRow[T, K]) Describe() ggui.SemanticsNode {
	e := reactive.Peek(r.entry)
	n := ggui.SemanticsNode{Role: ggui.RoleTreeItem, Name: r.SemanticName(), Level: e.depth + 1, Selected: r.chosen(), Disabled: r.IsInert(),
		Actions: ggui.ActionSelect | ggui.ActionPress | ggui.ActionFocus}
	if e.hasChildren {
		n.Expanded = ggui.Expandable(e.open)
		n.Actions |= pick(e.open, ggui.ActionCollapse, ggui.ActionExpand)
	}
	return n
}

func (r *treeRow[T, K]) Paint(dst *ggui.Canvas, rc ggui.Rect) {
	dst.DescribeNode(rc, r, func(dst *ggui.Canvas) { r.paint(dst, rc) })
}

func (r *treeRow[T, K]) paint(dst *ggui.Canvas, rc ggui.Rect) {
	th, t := themeOrDefault(r.theme), r.tree
	e := reactive.Peek(r.entry)
	hitPressable(&r.Interactive, dst, rc, r, th)
	target := 0.0
	if r.chosen() {
		target = 1
	} else if r.Hovered && !r.IsInert() {
		target = .5
	}
	if amount := controlkit.Ease(dst, th, r.Anchor(rc), treeRowFillSlot, target, r.motion); amount > 0 {
		dst.FillRoundRect(rc, th.Radius, fade(th.Muted, amount))
	}
	if e.hasChildren && !r.tree.noChevrons {
		x := rc.Origin.X + r.chevronX(e)
		turn := controlkit.Ease(dst, th, r.Anchor(rc), treeChevronSlot, pick(e.open, 1.0, 0.0), r.motion)
		controlkit.PaintIconAt(dst, r.env, controlkit.IconMark{Role: icons.ChevronRight, Center: ggui.Pt(x+th.IconSize/2, rc.Center().Y), Size: th.IconSize, Color: th.MutedFg, Rotation: turn * math.Pi / 2})
		if !r.IsInert() {
			dst.HitPointer(ggui.Rct(ggui.Pt(x-th.Space/2, rc.Origin.Y), ggui.Sz(th.IconSize+th.Space, rc.Size.H)), &r.toggle)
		}
	}
	dst.ClipReusing(&r.clip, rc).Paint(r.box, rc)
	FocusRing(dst, &r.Interactive, Ring{Theme: th, Rect: rc, Radius: th.Radius, Color: th.Ring, Motion: r.motion})
	if t.nav.claim(r.key) {
		dst.RequestFocus(r)
	}
}

func (r *treeRow[T, K]) setOpen(open bool) {
	if e := reactive.Peek(r.entry); !r.IsInert() && e.hasChildren {
		r.tree.setOpen(e.item, r.key, open)
	}
}

func (r *treeRow[T, K]) activate() {
	if !r.IsInert() {
		r.tree.activate(reactive.Peek(r.entry).item, r.key)
	}
}

// TabStop implements ggui.TabStopper: only one row of the tree is in the
// Tab order.
func (r *treeRow[T, K]) TabStop() bool {
	t := r.tree
	t.sync(false)
	if t.vis.VisibleCount() == 0 {
		return false
	}
	if t.nav.active.ok && t.isVisibleKey(t.nav.active.key) {
		return r.key == t.nav.active.key
	}
	if t.selected != nil {
		sel := reactive.Peek(t.selected)
		if t.isVisibleKey(sel) {
			return r.key == sel
		}
	}
	firstKey, ok := t.firstVisibleKey()
	return ok && r.key == firstKey
}

// Act implements ggui.Actor: expanding, collapsing and selecting the row.
func (r *treeRow[T, K]) Act(a ggui.SemanticsAction) bool {
	if r.IsInert() {
		return false
	}
	switch a.Kind {
	case ggui.ActionExpand, ggui.ActionCollapse:
		if !reactive.Peek(r.entry).hasChildren {
			return false
		}
		r.setOpen(a.Kind == ggui.ActionExpand)
	case ggui.ActionSelect, ggui.ActionPress:
		r.activate()
	default:
		return false
	}
	return true
}

// ConsumesKey implements ggui.KeyConsumer: a row acts on Space, Enter,
// the arrows, Home and End.
func (r *treeRow[T, K]) ConsumesKey(ev ggui.KeyEvent) bool {
	if ggui.Activates(ev) {
		return true
	}
	return ev.Mods == (ggui.Mods{}) && navConsumes(ev, navBoth)
}

// HandleKey implements KeyHandler: the WAI-ARIA tree keys.
func (r *treeRow[T, K]) HandleKey(ev ggui.KeyEvent) {
	if r.IsInert() {
		return
	}
	t := r.tree
	if ev.Kind == ggui.KeyFocus {
		t.nav.active = at(r.key)
	}
	r.Keyboard(ev, r.activate)
	if !r.ConsumesKey(ev) || ggui.Activates(ev) {
		return
	}
	t.sync(false)
	if t.arena == nil {
		return
	}
	nodeID, ok := t.arena.keyToNode[r.key]
	if !ok {
		return
	}
	visIdx, vis := t.vis.RankOf(nodeID)
	visCount := t.vis.VisibleCount()
	if !vis || visIdx < 0 || visIdx >= visCount {
		return
	}
	nd := &t.arena.nodes[nodeID]
	open := nd.hasChildren && t.isOpen[nodeID]
	if to, ok := navTarget(ev.Key, navVertical, visIdx, visCount); ok {
		if toID, ok := t.vis.At(to); ok {
			t.moveToVis(to, toID)
		}
		return
	}
	// Right and Left open and close a branch, or move into and out of it.
	switch ev.Key {
	case ggui.KeyArrowRight:
		if nd.hasChildren && !open {
			r.setOpen(true)
		} else if open && visIdx+1 < visCount {
			if nextID, ok := t.vis.At(visIdx + 1); ok {
				t.moveToVis(visIdx+1, nextID)
			}
		}
	case ggui.KeyArrowLeft:
		if open {
			r.setOpen(false)
		} else if nd.parent >= 0 {
			if pVis, ok := t.vis.RankOf(nd.parent); ok {
				t.moveToVis(pVis, nd.parent)
			}
		}
	}
}

// HandlePointer implements PointerHandler: a click activates the row.
func (r *treeRow[T, K]) HandlePointer(ev ggui.PointerEvent) bool {
	if ev.Kind != ggui.PointerCancel && r.IsInert() {
		return false
	}
	return r.Pointer(ev, r.activate)
}

var (
	treeRowFillSlot = ggui.NewSlot[*ggui.Motion]("tree row fill")
	treeChevronSlot = ggui.NewSlot[*ggui.Motion]("tree chevron")
)
