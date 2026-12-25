package ui

import (
	"maps"
	"math"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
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

	index       *reactive.DerivedValue[*treeIndex[T, K]]
	flat        *ggui.DerivedValue[[]treeEntry[T, K]]
	lastFlatLen int
	labelFn     func(ggui.Readable[T]) ggui.Widget
	vbody       *widget.VirtualListWidget[treeEntry[T, K], K]
	ebody       *widget.EachWidget[treeEntry[T, K], K]
	scroll      *widget.ScrollWidget
	offset      *ggui.StateValue[float64]
	content     ggui.Widget
	viewH       float64
	nav         rovingRows[treeEntry[T, K], K]
}

// treeIndex is the flattened visible rows of a tree and where each key sits.
type treeIndex[T any, K comparable] struct {
	rows     []treeEntry[T, K]
	at       map[K]int
	firstKey K
}

// treeEntry is one visible row of the flattened tree.
type treeEntry[T any, K comparable] struct {
	item        T
	key         K
	depth       int
	parent      int // the parent's index in the flattened tree, or -1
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
	t := &TreeWidget[T, K]{key: key, children: children, labelFn: label, rowH: 32, indent: 16}
	t.label = func(item T) string { return sprint(key(item)) }
	t.expanded = ggui.State[ggui.Binding[map[K]bool]](ggui.State(map[K]bool{}))
	t.index = reactive.Derived(func() *treeIndex[T, K] {
		return t.flattenIndex(reactive.Get(roots), reactive.Get(reactive.Get(t.expanded)))
	})
	t.flat = ggui.Derived(func(ggui.Read) []treeEntry[T, K] {
		return reactive.Get(t.index).rows
	})
	t.offset = ggui.State(0.0)
	t.rebuildBody()
	return t
}

func (t *TreeWidget[T, K]) rebuildBody() {
	keyFn := func(e treeEntry[T, K]) K { return e.key }
	buildFn := func(_ ggui.Build, k K, row ggui.Source[treeEntry[T, K]]) ggui.Widget {
		return t.row(k, row, t.labelFn)
	}
	if t.height > 0 {
		t.vbody = widget.VirtualList(t.flat, keyFn, buildFn).Gap(0).Align(widget.AlignStretch).Unlisted().ItemExtent(t.rowH)
		t.ebody = nil
		t.scroll = widget.Scroll(t.vbody).BindOffset(t.offset)
		t.content = t.scroll
	} else {
		t.ebody = widget.EachKeyed(t.flat, keyFn, buildFn).Gap(0).Align(widget.AlignStretch).Unlisted()
		t.vbody = nil
		t.scroll = nil
		t.content = t.ebody
	}
}

// flattenIndex lists the visible items depth first and indexes their positions
// by key in one pass, presizing from the previous length.
func (t *TreeWidget[T, K]) flattenIndex(roots []T, open map[K]bool) *treeIndex[T, K] {
	capHint := max(len(roots), t.lastFlatLen)
	out := make([]treeEntry[T, K], 0, capHint)
	idx := make(map[K]int, capHint)
	var walk func(items []T, depth, parent int)
	walk = func(items []T, depth, parent int) {
		for _, item := range items {
			kids := t.children(item)
			k := t.key(item)
			e := treeEntry[T, K]{item: item, key: k, depth: depth, parent: parent, hasChildren: len(kids) > 0}
			e.open = e.hasChildren && open[k] != t.collapsed
			pos := len(out)
			out = append(out, e)
			if _, dup := idx[k]; !dup {
				idx[k] = pos
			}
			if e.open {
				walk(kids, depth+1, pos)
			}
		}
	}
	walk(roots, 0, -1)
	t.lastFlatLen = len(out)
	x := &treeIndex[T, K]{rows: out, at: idx}
	if len(out) > 0 {
		x.firstKey = out[0].key
	}
	return x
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
	return t.BindCollapsed(ggui.State(maps.Clone(closed)))
}

func (t *TreeWidget[T, K]) bindOpen(b ggui.Binding[map[K]bool], collapsed bool) {
	if t.collapsed != collapsed || !property.Same(reactive.Peek(t.expanded), b) {
		t.collapsed = collapsed
		reactive.Set(t.expanded, b)
	}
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
	return t.BindExpanded(ggui.State(maps.Clone(open)))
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
	if t.vbody != nil {
		t.vbody.ItemExtent(t.rowH)
	}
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
	r.box = widget.Box(r.label)
	r.Role = ggui.RoleTreeItem
	r.SetName(t.label(e.item))
	r.AutoKey()
	return r
}

// Layout implements Widget.
func (t *TreeWidget[T, K]) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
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

// setOpen opens or closes item, keyed k.
func (t *TreeWidget[T, K]) setOpen(item T, k K, open bool) {
	b := reactive.Peek(t.expanded)
	cur := reactive.Peek(b)
	stored := open != t.collapsed
	if cur[k] == stored {
		return
	}
	reactive.Set(b, controlkit.WithKey(cur, k, stored))
	if t.onToggle != nil {
		t.onToggle(item, open)
	}
}

// moveTo focuses row i, selects it when selection is bound and scrolls it
// into view.
func (t *TreeWidget[T, K]) moveTo(list []treeEntry[T, K], i int) {
	if i < 0 || i >= len(list) {
		return
	}
	k := list[i].key
	t.nav.ask(k)
	if t.selected != nil {
		reactive.Set(t.selected, k)
	}
	if t.height > 0 {
		revealRow(t.offset, i, t.rowH, t.viewH)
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
type treeToggle[T any, K comparable] struct{ row *treeRow[T, K] }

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
	r.Hit(dst, rc, r, ggui.CursorShapePointer)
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
	var sel rowCursor[K]
	if t.selected != nil {
		sel = at(reactive.Peek(t.selected))
	}
	x := reactive.Peek(t.index)
	return t.nav.isStopIndexed(r.key, x.firstKey, len(x.rows), x.at, sel)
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
	x := reactive.Peek(t.index)
	list := x.rows
	i, ok := x.at[r.key]
	if !ok || i < 0 || i >= len(list) {
		return
	}
	e := list[i]
	if to, ok := navTarget(ev.Key, navVertical, i, len(list)); ok {
		t.moveTo(list, to)
		return
	}
	// Right and Left open and close a branch, or move into and out of it.
	switch ev.Key {
	case ggui.KeyArrowRight:
		if e.hasChildren && !e.open {
			r.setOpen(true)
		} else if e.open {
			t.moveTo(list, i+1)
		}
	case ggui.KeyArrowLeft:
		if e.open {
			r.setOpen(false)
		} else {
			t.moveTo(list, e.parent)
		}
	}
}

// HandlePointer implements PointerHandler: a click activates the row.
func (r *treeRow[T, K]) HandlePointer(ev ggui.PointerEvent) bool {
	if r.IsInert() {
		return false
	}
	return r.Pointer(ev, r.activate)
}

var (
	treeRowFillSlot = ggui.NewSlot[*ggui.Motion]("tree row fill")
	treeChevronSlot = ggui.NewSlot[*ggui.Motion]("tree chevron")
)
