package ui

import (
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// ListBoxWidget is a list of keyed rows of which one is selected, as in a
// file list or a master-detail sidebar. It follows the WAI-ARIA listbox
// pattern: the list is one Tab stop, on the selected row; Up and Down move
// the selection, Home and End go to the ends, and Space or Enter, like a
// click, activates the row. Build one with ListBox.
//
// A selection changed from elsewhere, such as a canvas the same items are
// drawn on, scrolls the enclosing Scroll to its row without moving focus.
type ListBoxWidget[T any, K comparable] struct {
	widgetseal.Impl
	props         property.Owner
	items         ggui.Readable[[]T]
	key           func(T) K
	selected      ggui.Binding[K]
	localSelected *ggui.StateValue[K]
	onSelect      func(T)
	label         func(T) string
	labelGen      uint64
	name          string

	body  *widget.EachWidget[T, K]
	index *reactive.DerivedValue[*tableIndex[T, K]]
	nav   rovingRows[T, K]

	shown  rowCursor[K] // the selection as of the last paint
	reveal bool         // the selected row is to be scrolled into view
}

// ListBox creates a list over items: key identifies every item, so a row's
// widgets survive edits and reordering, and row builds a row's content from
// its item as a Readable that follows the list.
//
//	ui.ListBox(files, func(f File) string { return f.Path },
//		func(f ggui.Readable[File]) ggui.Widget {
//			return widget.TextOf(ggui.Map(f, func(f File) string { return f.Name }))
//		},
//	).RowName(func(f File) string { return f.Name }).BindSelected(chosen)
func ListBox[T any, K comparable](items ggui.Readable[[]T], key func(T) K, row func(ggui.Readable[T]) ggui.Widget) *ListBoxWidget[T, K] {
	l := &ListBoxWidget[T, K]{items: items, key: key}
	l.label = func(item T) string { return sprint(key(item)) }
	l.index = reactive.Derived(func() *tableIndex[T, K] { return newTableIndex(reactive.Get(l.items), l.key) })
	l.body = widget.EachKeyed(items, key, func(_ ggui.Build, k K, it ggui.Source[T]) ggui.Widget { return l.row(k, it, row) }).
		Gap(2).Align(widget.AlignStretch).Unlisted()
	return l
}

// BindSelected binds the key of the selected row: a click, the arrow keys,
// Space and Enter set it. A key no row has selects none.
func (l *ListBoxWidget[T, K]) BindSelected(b ggui.Binding[K]) *ListBoxWidget[T, K] {
	property.Require(b, "BindSelected")
	if !property.Same(l.selected, b) {
		l.selected = b
		l.props.Changed()
	}
	return l
}

// Selected detaches a selection binding and selects a local row key.
func (l *ListBoxWidget[T, K]) Selected(v K) *ListBoxWidget[T, K] {
	if l.localSelected == nil {
		l.localSelected = ggui.State(v)
	} else {
		reactive.Set(l.localSelected, v)
	}
	return l.BindSelected(l.localSelected)
}

// OnSelect fires with the item whose row was clicked or activated with
// Space or Enter. Arrow-key moves select without firing it.
func (l *ListBoxWidget[T, K]) OnSelect(fn func(T)) *ListBoxWidget[T, K] { l.onSelect = fn; return l }

// RowName names each row for Probe.Find, the inspector and screen readers;
// the default is the key.
func (l *ListBoxWidget[T, K]) RowName(fn func(T) string) *ListBoxWidget[T, K] {
	if fn == nil {
		fn = func(item T) string { return sprint(l.key(item)) }
	}
	l.label = fn
	l.labelGen++
	return l
}

// Name sets the list's accessible name.
func (l *ListBoxWidget[T, K]) Name(name string) *ListBoxWidget[T, K] {
	defer property.Watch(&l.props, &l.name)()
	l.name = name
	return l
}

// Gap sets the space between rows; the default is 2.
func (l *ListBoxWidget[T, K]) Gap(v float64) *ListBoxWidget[T, K] { l.body.Gap(v); return l }

// Else shows build's widget in place of the rows while there are none.
func (l *ListBoxWidget[T, K]) Else(build func() ggui.Widget) *ListBoxWidget[T, K] {
	l.body.Else(build)
	return l
}

// Layout implements Widget.
func (l *ListBoxWidget[T, K]) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer l.props.Layout().EndLayout()
	return l.body.Layout(c, env)
}

// Paint implements Widget.
func (l *ListBoxWidget[T, K]) Paint(dst *ggui.Canvas, r ggui.Rect) {
	if l.selected != nil {
		_ = reactive.Get(l.selected)
	}
	if sel, ok := l.current(); ok != l.shown.ok || sel != l.shown.key {
		l.shown, l.reveal = rowCursor[K]{sel, ok}, ok
	}
	dst.Node(r, ggui.SemanticsNode{Role: ggui.RoleList, Name: l.name}, func(dst *ggui.Canvas) { dst.Paint(l.body, r) })
}

// current returns the selected key, if a selection is bound.
func (l *ListBoxWidget[T, K]) current() (K, bool) {
	if l.selected == nil {
		var zero K
		return zero, false
	}
	return reactive.Peek(l.selected), true
}

// moveTo selects row i and focuses it, which scrolls it into view.
func (l *ListBoxWidget[T, K]) moveTo(list []T, i int) {
	if i < 0 || i >= len(list) {
		return
	}
	k := l.key(list[i])
	l.nav.ask(k)
	changed := false
	if l.selected != nil {
		changed = reactive.Peek(l.selected) != k
		reactive.Set(l.selected, k)
	}
	if !changed {
		l.props.Changed()
	}
}

func (l *ListBoxWidget[T, K]) activate(item T, k K) {
	if l.selected != nil {
		reactive.Set(l.selected, k)
	}
	if l.onSelect != nil {
		l.onSelect(item)
	}
}

func (l *ListBoxWidget[T, K]) row(key K, it ggui.Source[T], content func(ggui.Readable[T]) ggui.Widget) ggui.Widget {
	item := reactive.Peek(it)
	r := &listRow[T, K]{list: l, item: it, key: key}
	r.box = widget.Box(content(it))
	r.Role = ggui.RoleOption
	r.SetName(l.label(item))
	if sv, ok := it.(*ggui.StateValue[T]); ok {
		r.itemVer = sv.LayoutVersion()
		r.labelGen = l.labelGen
		r.nameReady = true
	}
	r.paintFn = r.paintCurrent
	r.AutoKey()
	return r
}

// listRow is one row: its content over the selection fill.
type listRow[T any, K comparable] struct {
	widgetseal.Impl
	ggui.Interactive
	list      *ListBoxWidget[T, K]
	item      ggui.Readable[T]
	key       K
	box       *widget.BoxWidget
	theme     *theme.Theme
	motion    time.Duration
	itemVer   uint64
	labelGen  uint64
	nameReady bool
	paintRect ggui.Rect
	paintFn   func(*ggui.Canvas)
}

func (r *listRow[T, K]) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	r.theme = themeOf(env)
	r.Sync()
	if sv, ok := r.item.(*ggui.StateValue[T]); ok {
		ver := sv.LayoutVersion()
		reactive.RecordLayout(sv, ver)
		if !r.nameReady || ver != r.itemVer || r.labelGen != r.list.labelGen {
			r.SetName(r.list.label(reactive.Peek(sv)))
			r.itemVer = ver
			r.labelGen = r.list.labelGen
			r.nameReady = true
		}
	} else {
		r.SetName(r.list.label(reactive.Get(r.item)))
	}
	r.motion = env.Motion(r.theme.MotionFast)
	r.box.Padding(r.theme.ItemPad)
	return r.box.Layout(c, env)
}

// Baseline implements Baseliner: the content's.
func (r *listRow[T, K]) Baseline() (float64, bool) { return r.box.Baseline() }

func (r *listRow[T, K]) chosen() bool {
	sel, ok := r.list.current()
	return ok && sel == r.key
}

// Describe implements ggui.Describer: an option says whether it is selected.
func (r *listRow[T, K]) Describe() ggui.SemanticsNode {
	return ggui.SemanticsNode{Role: ggui.RoleOption, Name: r.SemanticName(), Selected: r.chosen(), Disabled: r.IsInert(),
		Actions: ggui.ActionSelect | ggui.ActionPress | ggui.ActionFocus}
}

func (r *listRow[T, K]) Paint(dst *ggui.Canvas, rc ggui.Rect) {
	r.paintRect = rc
	dst.DescribeNode(rc, r, r.paintFn)
}

func (r *listRow[T, K]) paintCurrent(dst *ggui.Canvas) {
	r.paint(dst, r.paintRect)
}

func (r *listRow[T, K]) paint(dst *ggui.Canvas, rc ggui.Rect) {
	th, l := themeOrDefault(r.theme), r.list
	hitPressable(&r.Interactive, dst, rc, r, th)
	chosen := r.chosen()
	target := 0.0
	if chosen {
		target = 1
	} else if r.Hovered && !r.IsInert() {
		target = .5
	}
	if amount := controlkit.Ease(dst, th, r.Anchor(rc), listRowFillSlot, target, r.motion); amount > 0 {
		dst.FillRoundRect(rc, th.Radius, fade(th.Accent, amount))
	}
	dst.Clip(rc).Paint(r.box, rc)
	FocusRing(dst, &r.Interactive, Ring{Theme: th, Rect: rc, Radius: th.Radius, Color: th.Ring, Motion: r.motion})
	if l.nav.claim(r.key) {
		dst.RequestFocus(r)
	} else if chosen && l.reveal {
		dst.RequestReveal(rc)
	}
	if chosen {
		l.reveal = false
	}
}

func (r *listRow[T, K]) activate() {
	if !r.IsInert() {
		r.list.nav.active = at(r.key)
		r.list.activate(reactive.Peek(r.item), r.key)
	}
}

// TabStop implements ggui.TabStopper: only one row of the list is in the
// Tab order.
func (r *listRow[T, K]) TabStop() bool {
	l := r.list
	var sel rowCursor[K]
	if k, ok := l.current(); ok {
		sel = at(k)
	}
	x := reactive.Peek(l.index)
	return l.nav.isStopIndexed(r.key, x.firstKey, len(x.rows), x.at, sel)
}

// Act implements ggui.Actor: selecting the row.
func (r *listRow[T, K]) Act(a ggui.SemanticsAction) bool {
	if r.IsInert() || (a.Kind != ggui.ActionSelect && a.Kind != ggui.ActionPress) {
		return false
	}
	r.activate()
	return true
}

// ConsumesKey implements ggui.KeyConsumer: a row acts on Space, Enter,
// Up, Down, Home and End.
func (r *listRow[T, K]) ConsumesKey(ev ggui.KeyEvent) bool {
	if ggui.Activates(ev) {
		return true
	}
	return ev.Mods == (ggui.Mods{}) && navConsumes(ev, navVertical)
}

// HandleKey implements KeyHandler: the WAI-ARIA listbox keys.
func (r *listRow[T, K]) HandleKey(ev ggui.KeyEvent) {
	if r.IsInert() {
		return
	}
	l := r.list
	if ev.Kind == ggui.KeyFocus {
		l.nav.active = at(r.key)
	}
	r.Keyboard(ev, r.activate)
	if !r.ConsumesKey(ev) || ggui.Activates(ev) {
		return
	}
	x := reactive.Peek(l.index)
	list := x.rows
	i, ok := x.at[r.key]
	if !ok {
		return
	}
	if to, ok := navTarget(ev.Key, navVertical, i, len(list)); ok {
		l.moveTo(list, to)
	}
}

// HandlePointer implements PointerHandler: a click activates the row.
func (r *listRow[T, K]) HandlePointer(ev ggui.PointerEvent) bool {
	if ev.Kind != ggui.PointerCancel && r.IsInert() {
		return false
	}
	return r.Pointer(ev, r.activate)
}

var listRowFillSlot = ggui.NewSlot[*ggui.Motion]("list row fill")
