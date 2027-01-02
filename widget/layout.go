package widget

import (
	"fmt"
	"log"
	"math"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"sync"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/bvh"
	"github.com/ironpark/ggui/inspect"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/internal/xutil"
	"github.com/ironpark/ggui/layout"
	"github.com/ironpark/ggui/property"
)

// Built-in widgets follow one shape: a constructor takes what the widget
// cannot do without (its text, its children), and chainable setters take the
// rest. Setters mutate and return the receiver, so
//
//	Box(Text("hi").Color(fg)).Pad(8).Fill(bg)
//
// reads as the tree it builds. Widget types end in Widget so the short names
// stay free for the constructors. Value setters work after mount; BindX borrows
// a reader and X replaces it with a literal. Configure structure, identity and
// construction modes before the first Layout.

// ContainWidget lays its child out under the constraints it is given,
// clips it to its own Rect and holds a change of size inside it there.
// Build one with Contain.
type ContainWidget struct {
	widgetseal.Impl
	child ggui.Widget
	size  ggui.Size // the child's, as laid out
	hold  ggui.LayoutBoundary
}

// Contain clips child to the Rect it is painted in and makes it a layout
// boundary: a disclosure easing open inside, or anything else that calls
// Invalidate, is painted within it alone, and what lies beside it is left
// as the last frame painted it, while its size stays as it was. Wrap a
// panel, a card or a pane whose size its parent decides: a Box of fixed
// Size, an Expanded share of a Row, a split's pane.
//
//	widget.Row(widget.Contain(widget.Box(details).Size(320, 480)), rest)
//
// A Contain whose size does follow its content's, as one under loose
// constraints may, costs a frame painted whole the first time its content
// grows, and holds nothing from then on; the boundary around it, a Scroll's
// or another Contain's, holds the change instead. Under a Transform it
// holds nothing either.
func Contain(child ggui.Widget) *ContainWidget {
	mustChild("Contain", child)
	return &ContainWidget{child: child}
}

// Layout implements Widget.
func (w *ContainWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	inner, check := w.hold.Begin(env)
	w.size = ggui.MeasureWidget(w.child, c, inner)
	size := c.Constrain(w.size)
	baseline, based := ggui.BaselineOf(w.child)
	w.hold.End(check, c, size, baseline, based)
	return size
}

// Baseline implements Baseliner: the child's.
func (w *ContainWidget) Baseline() (float64, bool) { return ggui.BaselineOf(w.child) }

// paintBoundary records where b was painted without triggering the AST-only
// paintdirect vet check (LayoutBoundary is a geometry tracker, not a Widget).
func paintBoundary(b *ggui.LayoutBoundary, dst *ggui.Canvas, r ggui.Rect) {
	b.Paint(dst, r)
}

// Paint implements Widget: the child, clipped to r.
func (w *ContainWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	paintBoundary(&w.hold, dst, r)
	dst.Clip(r).Paint(w.child, ggui.Rct(r.Origin, w.size))
}

// baselineAt is BaselineOf for a child painted dy below its parent's top.
func baselineAt(w ggui.Widget, dy float64) (float64, bool) {
	b, ok := ggui.BaselineOf(w)
	return b + dy, ok
}

// Justify distributes children along a flow's main axis.
type Justify = layout.Justify

const (
	JustifyStart  = layout.JustifyStart
	JustifyCenter = layout.JustifyCenter
	JustifyEnd    = layout.JustifyEnd
	SpaceBetween  = layout.SpaceBetween
	SpaceAround   = layout.SpaceAround
	SpaceEvenly   = layout.SpaceEvenly
)

// CrossAlign places children across a flow's main axis.
type CrossAlign = layout.CrossAlign

const (
	AlignStart    = layout.AlignStart
	AlignCenter   = layout.AlignCenter
	AlignEnd      = layout.AlignEnd
	AlignStretch  = layout.AlignStretch
	AlignBaseline = layout.AlignBaseline
)

type slotScope = ggui.SlotScope

// flow lays children out along one axis. Column and Row are the two
// orientations of it. FlexWidget children share whatever main-axis space the
// others leave, weighted by their flex.
type flow struct {
	slotScope
	slotHash  uint32
	slotMulti bool

	horizontal bool
	gap        float64
	space      float64 // gap in environment spacing units, when set
	justify    Justify
	align      CrossAlign
	children   []ggui.Widget

	// slotOwner, when set, names the identity child i's Custom mounts are
	// kept under, in place of the flow's slot i: EachWidget keys them by
	// row, so a row that moves keeps its mounts. See childSlot.
	slotOwner func(i int) any

	rects  []ggui.Rect // borrowed from engine, or EachWidget.virtualRects on its virtual paths
	engine layout.Scratch
	items  []layout.Item
	// ordered is set when rects lie one after another down the flow, for
	// paint to search, and empties are those of no size; see noteOrder.
	ordered bool
	empties []int
	spatial *rectIndex // lazy partial-paint BVH fallback when non-monotone
	// sharedItems is the scratch for the items of a placement after the
	// first, which keeps its own in its slot.
	sharedItems []layout.Item

	// Transient per-layout state read by measureFn (cached once to avoid a
	// closure allocation on every Row/Column layout).
	measureFn      layout.MeasureFunc
	measurePlainFn layout.MeasureFunc
	curEnv         ggui.Env
	curItems       []layout.Item
	hasFlex        []bool
	curAnyFlex     bool
	curFlex        bool
	curBase        bool
}

// Baseline implements Baseliner: the first child's that has one, but for a
// stretched child, moved by where it went. Under AlignBaseline every child
// but a stretched one was placed on the shared baseline, so that is what the
// first one reports. The engine's Result.Baseline is not used: layout only
// supplies child baselines under AlignBaseline, so it would be missing for
// every other alignment.
func (f *flow) Baseline() (float64, bool) {
	rects := slotRects(nil, f, f.slotMulti, f.rects)
	items := f.items
	if f.slotMulti {
		if placed, ok := ggui.LoadSlotState[[]layout.Item](&f.items); ok {
			items = placed
		}
	}
	for i := range min(len(rects), len(f.children)) { // empty before the first layout
		if i < len(items) && items[i].Stretch {
			continue // as tall as the flow, it is not on its baseline
		}
		child := f.children[i]
		parent, slot := f.childSlot(i)
		leave := ggui.EnterLayoutSlot(parent, slot)
		vacant := ggui.IsVacant(child)
		if vacant {
			leave()
			continue
		}
		b, ok := baselineAt(child, rects[i].Origin.Y)
		leave()
		if ok {
			return b, true
		}
	}
	return 0, false
}

// axis is the flow's main axis in the layout package's terms; main, cross,
// size and constraints read sizes and build bounds along it.
func (f *flow) axis() layout.Axis {
	return xutil.Pick(f.horizontal, layout.Horizontal, layout.Vertical)
}

func (f *flow) main(s ggui.Size) float64  { return f.axis().Main(s) }
func (f *flow) cross(s ggui.Size) float64 { return f.axis().Cross(s) }

func (f *flow) size(main, cross float64) ggui.Size { return f.axis().Size(main, cross) }

func (f *flow) constraints(mainMin, mainMax, crossMin, crossMax float64) ggui.Constraints {
	return f.axis().Constraints(mainMin, mainMax, crossMin, crossMax)
}

// stretched returns the cross-axis size to give a child (v = 0) or the
// flow itself (v = the widest child): with AlignStretch it fills the
// available cross space when that is bounded.
func (f *flow) stretched(crossMax, v float64) float64 { return f.align.Stretched(crossMax, v) }

// placeRow puts virtual row j at main along the axis, aligned across a
// list that came out as big as result.
func (f *flow) placeRow(j int, main float64, result ggui.Size) {
	s := f.rects[j].Size
	f.rects[j].Origin = f.axis().Point(main, (f.cross(result)-f.cross(s))*f.align.Fraction())
}

// gapFor returns the gap to use: Space times the environment unit, else Gap.
func (f *flow) gapFor(env ggui.Env) float64 {
	if f.space > 0 {
		return f.space * env.Spacing()
	}
	return f.gap
}

// fillsOf reports the axes w fills under env, fast-pathing common built-in
// non-proxy widgets to avoid reflection in ggui.FillsIn.
func fillsOf(w ggui.Widget, env ggui.Env) ggui.Axes {
	mask := ggui.AxisBoth
	for range 64 {
		switch c := w.(type) {
		case nil,
			*TextWidget, *RichTextWidget,
			*ColumnWidget, *RowWidget, *StackWidget, *GridWidget, *WrapWidget,
			*ScrollWidget, *AlignWidget, *ContainWidget,
			*StickyWidget, *PopupWidget, *ImageWidget, *SVGWidget,
			*TextInputWidget, *MaskWidget:
			return ggui.AxisNone
		case *BoxWidget:
			if c == nil || c.child == nil {
				return ggui.AxisNone
			}
			mask &^= c.ownAxes()
			if mask == ggui.AxisNone {
				return ggui.AxisNone
			}
			w = c.child
			continue
		}
		return ggui.FillsIn(w, env) & mask
	}
	return ggui.FillsIn(w, env) & mask
}

// flowItemFor resolves a flow child's layout.Item and whether it carries
// FlexRole, fast-pathing common concrete widgets to avoid reflection in
// ggui.RoleOfIn and ggui.FillsIn.
func flowItemFor(w ggui.Widget, env ggui.Env, across ggui.Axes) (layout.Item, bool) {
	switch c := w.(type) {
	case nil,
		*TextWidget, *RichTextWidget,
		*ColumnWidget, *RowWidget, *StackWidget, *GridWidget, *WrapWidget,
		*ScrollWidget, *AlignWidget, *ContainWidget,
		*StickyWidget, *PopupWidget, *ImageWidget, *SVGWidget,
		*TextInputWidget, *MaskWidget, *frozenLeavingRow:
		return layout.Item{}, false
	case *BoxWidget:
		if c == nil || c.child == nil {
			return layout.Item{}, false
		}
		own := c.ownAxes()
		if own == ggui.AxisBoth {
			return layout.Item{}, false
		}
		return layout.Item{Stretch: (fillsOf(c.child, env)&^own)&across != 0}, false
	case FlexItem:
		if c.role != nil {
			return layout.Item{
				Weight:  c.data.Weight,
				Loose:   c.data.Loose,
				Shrink:  c.data.Shrink,
				Stretch: fillsOf(c.child, env)&across != 0,
			}, true
		}
	case *FlexItem:
		if c != nil && c.role != nil {
			return layout.Item{
				Weight:  c.data.Weight,
				Loose:   c.data.Loose,
				Shrink:  c.data.Shrink,
				Stretch: fillsOf(c.child, env)&across != 0,
			}, true
		}
	}
	var item layout.Item
	var isFlex bool
	if data, ok := ggui.RoleOfIn(FlexRole, w, env); ok {
		item = layout.Item{Weight: data.Weight, Loose: data.Loose, Shrink: data.Shrink}
		isFlex = true
	}
	item.Stretch = fillsOf(w, env)&across != 0
	return item, isFlex
}

func (f *flow) layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer ggui.EndParentLayoutIn(env, f)
	shared := useRectSlot(env, &f.slotHash, &f.slotMulti, &f.rects)
	// The first placement keeps its items, as its rects, in the flow; a
	// placement after it builds them aside and keeps them in its slot.
	itemsAt := &f.items
	if shared {
		itemsAt = &f.sharedItems
	}
	n := len(f.children)
	if cap(*itemsAt) < n {
		*itemsAt = make([]layout.Item, n)
	} else {
		*itemsAt = (*itemsAt)[:n]
	}
	items := *itemsAt
	across := ggui.AxisBoth &^ f.axis().HugAxis()
	anyFlex := false
	for i, child := range f.children {
		item, isFlex := flowItemFor(child, env, across)
		if isFlex {
			if !anyFlex {
				f.hasFlex = resize(f.hasFlex, n)
				anyFlex = true
			}
			f.hasFlex[i] = true
		}
		items[i] = item
	}
	mainMax := c.MaxH
	if f.horizontal {
		mainMax = c.MaxW
	}
	f.curEnv = env
	f.curItems = items
	f.curAnyFlex = anyFlex
	f.curFlex = !math.IsInf(mainMax, 1)
	f.curBase = f.horizontal && f.align == AlignBaseline
	measure := f.measureFn
	if !anyFlex && f.slotOwner == nil && !f.curBase {
		if f.measurePlainFn == nil {
			f.measurePlainFn = f.measurePlainChild
		}
		measure = f.measurePlainFn
	} else if measure == nil {
		f.measureFn = f.measureChild
		measure = f.measureFn
	}
	result := f.engine.Flow(c, layout.FlowStyle{
		Axis: f.axis(), Gap: f.gapFor(env), Justify: f.justify, Align: f.align,
		Direction: env.Direction(),
	}, items, measure)
	f.curEnv = ggui.Env{}
	f.curItems = nil
	if shared {
		ggui.StoreSlotStateIn(env, f, slices.Clone(result.Children))
		// Which children were stretched can differ between placements too.
		ggui.StoreSlotStateIn(env, &f.items, slices.Clone(items))
	} else {
		f.rects = result.Children
		f.noteOrder()
		if f.spatial != nil {
			f.spatial.valid = false
		}
	}
	return result.Size
}

// mostScannedChildren is how many children a container asks one by one whether
// a frame painted in part reaches them, before it uses a spatial search.
const mostScannedChildren = 32

// emptyChildMask tags zero-size children in a container's OrderedIndex so
// partial-paint culling never skips them and paints them in exact paint order.
const emptyChildMask uint32 = 1

// rectIndex holds a lazily built order-preserving BVH over a container's
// layout-local child rects for partial-paint culling.
type rectIndex struct {
	tree  bvh.OrderedIndex
	valid bool
}

// paintReachIndexed paints every child whose local rect overlaps the
// container-local partial reach (plus any empty child) in exact paint order.
func paintReachIndexed(dst *ggui.Canvas, parent any, r, reach ggui.Rect, children []ggui.Widget, rects []ggui.Rect, idx **rectIndex) {
	ri := *idx
	if ri == nil {
		ri = &rectIndex{}
		*idx = ri
	}
	if !ri.valid {
		boxes, masks := ri.tree.PrepareMasked(len(rects))
		for i := range rects {
			rc := &rects[i]
			if rc.Empty() {
				boxes[i] = bvh.EmptyBox()
				masks[i] = emptyChildMask
			} else {
				boxes[i] = bvh.Box{
					MinX: rc.Origin.X,
					MinY: rc.Origin.Y,
					MaxX: rc.Origin.X + rc.Size.W,
					MaxY: rc.Origin.Y + rc.Size.H,
				}
				masks[i] = 0
			}
		}
		ri.tree.Finish()
		ri.valid = true
	}
	q := bvh.Box{
		MinX: reach.Origin.X - r.Origin.X,
		MinY: reach.Origin.Y - r.Origin.Y,
		MaxX: reach.Origin.X + reach.Size.W - r.Origin.X,
		MaxY: reach.Origin.Y + reach.Size.H - r.Origin.Y,
	}
	ri.tree.QueryBoxOrMask(q, emptyChildMask, func(i int) bool {
		rc := rects[i]
		dst.PaintSlot(parent, i, children[i], ggui.Rct(r.Origin.Add(rc.Origin), rc.Size))
		return true
	})
}

// noteOrder notes whether each of a long flow's rects starts and ends no
// earlier along the main axis than the one before it, as all but an absent
// child that has a size do, and which of them are empty, for paintReach.
func (f *flow) noteOrder() {
	f.ordered, f.empties = false, f.empties[:0]
	if len(f.rects) < mostScannedChildren {
		return
	}
	start, end := math.Inf(-1), math.Inf(-1)
	if f.horizontal {
		for i := range f.rects {
			r := &f.rects[i]
			rEnd := r.Origin.X + r.Size.W
			if !(r.Origin.X >= start && rEnd >= end) { // nor a NaN
				return
			}
			start, end = r.Origin.X, rEnd
			if r.Empty() {
				f.empties = append(f.empties, i)
			}
		}
	} else {
		for i := range f.rects {
			r := &f.rects[i]
			rEnd := r.Origin.Y + r.Size.H
			if !(r.Origin.Y >= start && rEnd >= end) { // nor a NaN
				return
			}
			start, end = r.Origin.Y, rEnd
			if r.Empty() {
				f.empties = append(f.empties, i)
			}
		}
	}
	f.ordered = true
}

func (f *flow) measurePlainChild(i int, c ggui.Constraints) layout.Measurement {
	child := f.children[i]
	env := f.curEnv
	defer ggui.EnterLayoutSlotIn(env, f, i).Leave()
	return measureWidget(child, c, env)
}

func (f *flow) measureChild(i int, c ggui.Constraints) layout.Measurement {
	child := f.children[i]
	if fr, ok := child.(*frozenLeavingRow); ok {
		return layout.Measurement{Size: c.Constrain(fr.size)}
	}
	env := f.curEnv
	var guard *flexGuard
	if f.curAnyFlex && f.hasFlex[i] {
		if fi, ok := child.(FlexItem); ok {
			guard = fi.guard
		} else if fi, ok := child.(*FlexItem); ok && fi != nil {
			guard = fi.guard
		} else {
			guard = findFlexGuard(child, env)
		}
	}
	if reactive.Debug && !f.curFlex && f.curItems[i].Weight > 0 {
		origin := ""
		if guard != nil {
			origin = guard.origin
		}
		reactive.ReportOnce("flex-unbounded "+origin,
			"ggui: %s Flex/Expanded/Spacer was laid out inside an unbounded Row or Column (received an unbounded constraint, such as inside a Scroll), so its flex weight had no effect",
			origin)
	}
	if guard != nil {
		guard.inFlow = true
		defer func() { guard.inFlow = false }()
	}
	var parent any = f
	slot := i
	if f.slotOwner != nil {
		parent, slot = f.slotOwner(i), 0
		if parent != any(f) {
			// A slot of its own: the flow's sweep never sees it.
			defer ggui.EndParentLayoutIn(env, parent)
		}
	}
	defer ggui.EnterLayoutSlotIn(env, parent, slot).Leave()
	m := measureWidget(child, c, env)
	if f.curBase {
		m.Baseline, m.HasBaseline = ggui.BaselineOf(child)
	}
	return m
}

// childSlot is the layout slot child i is measured in: the flow's slot i,
// or slot 0 of the identity slotOwner gives it.
func (f *flow) childSlot(i int) (any, int) {
	if f.slotOwner != nil {
		return f.slotOwner(i), 0
	}
	return f, i
}

// measureWidget is the boundary between widget state and geometry calculation.
func measureWidget(w ggui.Widget, c ggui.Constraints, env ggui.Env) layout.Measurement {
	if reactive.Debug {
		if math.IsNaN(c.MinW) || math.IsNaN(c.MinH) || math.IsNaN(c.MaxW) || math.IsNaN(c.MaxH) {
			reactive.ReportOnce(fmt.Sprintf("nan-constraints:%T", w),
				"ggui: %T.Layout received NaN constraints %+v", w, c)
		}
	}
	size := ggui.MeasureWidget(w, c, env)
	if reactive.Debug {
		if math.IsNaN(size.W) || math.IsNaN(size.H) {
			reactive.ReportOnce(fmt.Sprintf("nan-size:%T", w),
				"ggui: %T.Layout returned NaN size %+v", w, size)
		}
	}
	return layout.Measurement{Size: size, Absent: ggui.IsVacant(w)}
}

// Engine results borrow scratch space overwritten by the next layout.
// The first placement lives in the widget until its cache measures again.
// Once shared, all new placements go into their measuring cache, leaving
// that first geometry intact for a sibling whose cache is still valid.
func useSlot(env ggui.Env, hash *uint32, multi *bool) bool {
	h := ggui.LayoutSlotHashIn(env)
	if h == 0 {
		return false
	}
	if *hash == 0 {
		*hash = h
	} else if *hash != h {
		*multi = true
	}
	return *multi
}

// The engine belongs to this widget. Detach its first result before the
// second placement resets the scratch buffer.
func useRectSlot(env ggui.Env, hash *uint32, multi *bool, rects *[]ggui.Rect) bool {
	wasMulti := *multi
	shared := useSlot(env, hash, multi)
	if shared && !wasMulti {
		*rects = slices.Clone(*rects)
	}
	return shared
}

func slotRects(dst *ggui.Canvas, owner any, multi bool, fallback []ggui.Rect) []ggui.Rect {
	if !multi {
		return fallback
	}
	if rects, ok := ggui.LoadSlotStateFrom[[]ggui.Rect](dst, owner); ok {
		return rects
	}
	return fallback
}

var unlaidPaintWarning sync.Once

// Check all geometry before emitting even the first child. Equal lengths
// cannot detect stale rectangles, which require the matching layout slot.
func paintLaid(parent any, layer string, children, laid int) bool {
	if children == laid {
		return true
	}
	name := fmt.Sprintf("%T", parent)
	if f, ok := parent.(*flow); ok {
		name = xutil.Pick(f.horizontal, "widget.RowWidget", "widget.ColumnWidget")
	}
	msg := fmt.Sprintf("ggui: %s%s.Paint without matching Layout (children=%d, laid=%d)", name, layer, children, laid)
	if reactive.Debug {
		panic(msg)
	}
	unlaidPaintWarning.Do(func() { log.Print(msg) })
	return false
}

// paintRects paints each child at its rectangle, moved to r's origin, within parent's slot i.
func paintRects(dst *ggui.Canvas, parent any, r ggui.Rect, children []ggui.Widget, rects []ggui.Rect) {
	if !paintLaid(parent, "", len(children), len(rects)) {
		return
	}
	for i, child := range children {
		dst.PaintSlot(parent, i, child, ggui.Rct(r.Origin.Add(rects[i].Origin), rects[i].Size))
	}
}

func (f *flow) paint(dst *ggui.Canvas, r ggui.Rect) {
	if !f.slotMulti && len(f.rects) >= mostScannedChildren {
		if !paintLaid(f, "", len(f.children), len(f.rects)) {
			return
		}
		if reach, ok := dst.InternalPartialReach(widgetseal.Token{}); ok {
			if f.ordered {
				f.paintReach(dst, r, reach)
				return
			}
			if f.slotOwner == nil {
				paintReachIndexed(dst, f, r, reach, f.children, f.rects, &f.spatial)
				return
			}
		}
	}
	paintRects(dst, f, r, f.children, slotRects(dst, f, f.slotMulti, f.rects))
}

// reached returns the children, from lo to before hi, that may reach the
// part of the window reach, with the flow painted at r. Its rects are ordered.
func (f *flow) reached(r, reach ggui.Rect) (lo, hi int) {
	if f.horizontal {
		left := reach.Origin.X
		right := left + reach.Size.W
		lo = sort.Search(len(f.rects), func(i int) bool { return r.Origin.X+f.rects[i].Origin.X+f.rects[i].Size.W >= left })
		hi = lo + sort.Search(len(f.rects)-lo, func(i int) bool { return r.Origin.X+f.rects[lo+i].Origin.X > right })
		return lo, hi
	}
	top := reach.Origin.Y
	bottom := top + reach.Size.H
	lo = sort.Search(len(f.rects), func(i int) bool { return r.Origin.Y+f.rects[i].Origin.Y+f.rects[i].Size.H >= top })
	hi = lo + sort.Search(len(f.rects)-lo, func(i int) bool { return r.Origin.Y+f.rects[lo+i].Origin.Y > bottom })
	return lo, hi
}

// visitReach calls fn for each child index whose layout-local rect overlaps
// reach (plus every empty child) in exact paint order, using binary search for
// monotone flows and a lazily built bvh.OrderedIndex otherwise.
func (f *flow) visitReach(r, reach ggui.Rect, fn func(i int)) {
	if f.ordered {
		lo, hi := f.reached(r, reach)
		above, _ := slices.BinarySearch(f.empties, lo)
		below, _ := slices.BinarySearch(f.empties, hi)
		for _, i := range f.empties[:above] {
			fn(i)
		}
		for i := lo; i < hi; i++ {
			fn(i)
		}
		for _, i := range f.empties[below:] {
			fn(i)
		}
		return
	}
	ri := f.spatial
	if ri == nil {
		ri = &rectIndex{}
		f.spatial = ri
	}
	if !ri.valid {
		boxes, masks := ri.tree.PrepareMasked(len(f.rects))
		for i := range f.rects {
			rc := &f.rects[i]
			if rc.Empty() {
				boxes[i] = bvh.EmptyBox()
				masks[i] = emptyChildMask
			} else {
				boxes[i] = bvh.Box{
					MinX: rc.Origin.X,
					MinY: rc.Origin.Y,
					MaxX: rc.Origin.X + rc.Size.W,
					MaxY: rc.Origin.Y + rc.Size.H,
				}
				masks[i] = 0
			}
		}
		ri.tree.Finish()
		ri.valid = true
	}
	q := bvh.Box{
		MinX: reach.Origin.X - r.Origin.X,
		MinY: reach.Origin.Y - r.Origin.Y,
		MaxX: reach.Origin.X + reach.Size.W - r.Origin.X,
		MaxY: reach.Origin.Y + reach.Size.H - r.Origin.Y,
	}
	ri.tree.QueryBoxOrMask(q, emptyChildMask, func(i int) bool {
		fn(i)
		return true
	})
}

// paintReach is paint for a frame painted in part, which skips the children
// that miss reach: it goes through those that may not, and Paint judges
// each. One of no size is never skipped, wherever it is.
func (f *flow) paintReach(dst *ggui.Canvas, r, reach ggui.Rect) {
	f.visitReach(r, reach, func(i int) {
		dst.PaintSlot(f, i, f.children[i], ggui.Rct(r.Origin.Add(f.rects[i].Origin), f.rects[i].Size))
	})
}

func (f *flow) inspectFields() []inspect.Field {
	justify := []string{"start", "center", "end", "space-between", "space-around", "space-evenly"}
	align := []string{"start", "center", "end", "stretch", "baseline"}
	out := []inspect.Field{{Key: "Flex layout"}, {Key: "direction", Value: xutil.Pick(f.horizontal, "row", "column")}, {Key: "justify", Value: justify[xutil.Clamp(int(f.justify), 0, len(justify)-1)]}, {Key: "align", Value: align[xutil.Clamp(int(f.align), 0, len(align)-1)]}}
	if f.space > 0 {
		return append(out, inspect.Field{Key: "gap token", Value: inspect.Num(f.space) + " × env.spacing"})
	}
	return append(out, inspect.Field{Key: "gap", Value: inspect.Num(f.gap) + " px", Number: true})
}

// resize returns s with length n and every element zeroed, reusing s's array
// and clearing any shrunk tail so references to evicted elements are released.
func resize[T any](s []T, n int) []T {
	if n < len(s) {
		clear(s[n:])
	}
	s = slices.Grow(s[:0], n)[:n]
	clear(s)
	return s
}

// ColumnWidget stacks its children vertically. Build one with Column.
type ColumnWidget struct {
	widgetseal.Impl
	props property.Owner
	flow
}

// isNilWidget reports whether w is nil or holds a typed-nil reference.
func isNilWidget(w ggui.Widget) bool {
	if w == nil {
		return true
	}
	v := reflect.ValueOf(w)
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return v.IsNil()
	default:
		return false
	}
}

// mustChild panics immediately if child is nil or a typed nil so callers get
// a clear stack trace at construction instead of a nil dereference in Layout.
func mustChild(caller string, child ggui.Widget) {
	if child == nil {
		panic(fmt.Sprintf("widget.%s: child is nil — return nil from View/If or use ggui.Empty()", caller))
	}
	if isNilWidget(child) {
		panic(fmt.Sprintf("widget.%s: child is typed nil (%T) — return nil from View/If or use ggui.Empty()", caller, child))
	}
}

// checkChildren panics immediately if any child is nil (including typed-nil
// pointers/interfaces) so callers get a clear stack trace at construction
// instead of a nil dereference inside Layout.
func checkChildren(container string, children []ggui.Widget) {
	for i, child := range children {
		if child == nil {
			panic(fmt.Sprintf("widget.%s: child #%d is nil — return nil from View/If or use ggui.Empty()", container, i+1))
		}
		if isNilWidget(child) {
			panic(fmt.Sprintf("widget.%s: child #%d is typed nil (%T) — return nil from View/If or use ggui.Empty()", container, i+1, child))
		}
	}
}

// Column stacks children top to bottom.
func Column(children ...ggui.Widget) *ColumnWidget {
	checkChildren("Column", children)
	return &ColumnWidget{children: children}
}

// Gap sets the space between consecutive children.
func (col *ColumnWidget) Gap(v float64) *ColumnWidget {
	defer property.Watch(&col.props, &col.gap)()
	defer property.Watch(&col.props, &col.space)()
	col.gap, col.space = v, 0
	return col
}

// Space sets the gap to n times the environment spacing unit, resolved at layout.
func (col *ColumnWidget) Space(n float64) *ColumnWidget {
	defer property.Watch(&col.props, &col.gap)()
	defer property.Watch(&col.props, &col.space)()
	col.gap, col.space = 0, n
	return col
}

// Justify distributes children along the vertical axis.
func (col *ColumnWidget) Justify(j Justify) *ColumnWidget {
	defer property.Watch(&col.props, &col.justify)()
	col.justify = j
	return col
}

// Align places children horizontally within the column.
func (col *ColumnWidget) Align(a CrossAlign) *ColumnWidget {
	defer property.Watch(&col.props, &col.align)()
	col.align = a
	return col
}

// Stretch makes every child as wide as the column: Align(AlignStretch),
// the arrangement of a form or a page. When the column's width is
// unbounded it is as wide as its widest child, and the others are laid out
// again at that width.
func (col *ColumnWidget) Stretch() *ColumnWidget { return col.Align(AlignStretch) }

// Layout implements Widget.
func (col *ColumnWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer col.props.Layout().EndLayout()
	return col.layout(c, env)
}

// Paint implements Widget.
func (col *ColumnWidget) Paint(dst *ggui.Canvas, r ggui.Rect) { col.paint(dst, r) }

// InspectFields implements inspect.Fielder.
func (col *ColumnWidget) InspectFields() []inspect.Field { return col.flow.inspectFields() }

// InspectKind implements inspect.Kinder.
func (col *ColumnWidget) InspectKind() string { return "flex" }

// RowWidget lines its children up horizontally. Build one with Row.
type RowWidget struct {
	widgetseal.Impl
	props property.Owner
	flow
}

// Row lines children up left to right, centered on the row's height; a
// Column starts its children at the left.
func Row(children ...ggui.Widget) *RowWidget {
	checkChildren("Row", children)
	return &RowWidget{horizontal: true, align: AlignCenter, children: children}
}

// Gap sets the space between consecutive children.
func (row *RowWidget) Gap(v float64) *RowWidget {
	defer property.Watch(&row.props, &row.gap)()
	defer property.Watch(&row.props, &row.space)()
	row.gap, row.space = v, 0
	return row
}

// Space sets the gap to n times the environment spacing unit, resolved at layout.
func (row *RowWidget) Space(n float64) *RowWidget {
	defer property.Watch(&row.props, &row.gap)()
	defer property.Watch(&row.props, &row.space)()
	row.gap, row.space = 0, n
	return row
}

// Justify distributes children along the horizontal axis.
func (row *RowWidget) Justify(j Justify) *RowWidget {
	defer property.Watch(&row.props, &row.justify)()
	row.justify = j
	return row
}

// Align places children vertically within the row.
func (row *RowWidget) Align(a CrossAlign) *RowWidget {
	defer property.Watch(&row.props, &row.align)()
	row.align = a
	return row
}

// Stretch makes every child as tall as the row: Align(AlignStretch). When
// the row's height is unbounded, as in a vertical Scroll, it is as tall as
// its tallest child, and the others are laid out again at that height: two
// cards side by side come out equally tall.
func (row *RowWidget) Stretch() *RowWidget { return row.Align(AlignStretch) }

// Layout implements Widget.
func (row *RowWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer row.props.Layout().EndLayout()
	return row.layout(c, env)
}

// Paint implements Widget.
func (row *RowWidget) Paint(dst *ggui.Canvas, r ggui.Rect) { row.paint(dst, r) }

// InspectFields implements inspect.Fielder.
func (row *RowWidget) InspectFields() []inspect.Field { return row.flow.inspectFields() }

// InspectKind implements inspect.Kinder.
func (row *RowWidget) InspectKind() string { return "flex" }

// FlexData describes a child's flex participation inside a Row or Column.
type FlexData struct {
	Weight float64
	Loose  bool
	Shrink float64
}

// FlexRole is the typed role tag carrying FlexData for Row and Column.
var FlexRole = ggui.NewRole[FlexData]()

type flexGuard struct {
	inFlow bool
	origin string
}

// FlexItem marks a child of a Row or Column as one that takes a share of
// the leftover main-axis space, or as one that gives way when there is not
// enough. Build one with Flex, Expanded, Flexible, Shrinkable or Spacer.
// FlexItem is intentionally non-fluent; apply styling or padding to the child
// wrapped inside it.
type FlexItem struct {
	widgetseal.Impl
	data  FlexData
	child ggui.Widget
	role  ggui.Widget
	guard *flexGuard
}

func newFlexItem(child ggui.Widget, data FlexData) FlexItem {
	return FlexItem{
		data:  data,
		child: child,
		role:  ggui.WithRole(FlexRole, data, child),
		guard: &flexGuard{origin: reactive.Origin()},
	}
}

func findFlexGuard(w ggui.Widget, env ggui.Env) *flexGuard {
	for range 64 {
		if w == nil {
			return nil
		}
		if fi, ok := w.(FlexItem); ok {
			return fi.guard
		}
		if fi, ok := w.(*FlexItem); ok {
			if fi == nil {
				return nil
			}
			return fi.guard
		}
		if ep, ok := w.(ggui.EnvProxyWidget); ok {
			w, env = ep.ProxyChildIn(env)
			continue
		}
		p, ok := w.(ggui.ProxyWidget)
		if !ok {
			return nil
		}
		w = p.ProxyChild()
	}
	return nil
}

// Flex gives child weight shares of the space its Row or Column has left
// after the rigid children are placed.
func Flex(child ggui.Widget, weight float64) FlexItem {
	mustChild("Flex", child)
	return newFlexItem(child, FlexData{Weight: weight})
}

// Expanded is Flex with weight 1.
func Expanded(child ggui.Widget) FlexItem {
	mustChild("Expanded", child)
	return newFlexItem(child, FlexData{Weight: 1})
}

// Flexible is Flex with weight 1 that takes up to its share, and no more
// than it needs: a Scroll of tabs as wide as its tabs until they fill the
// row, so what follows them follows them until it is pushed to the end.
func Flexible(child ggui.Widget) FlexItem {
	mustChild("Flexible", child)
	return newFlexItem(child, FlexData{Weight: 1, Loose: true})
}

// Shrinkable takes the space its child asks for, and gives way when its Row
// or Column runs out: CSS's flex: 0 1 auto. The rigid children keep their
// sizes whichever side of it they are on, and several Shrinkables give up
// the excess in proportion to what each asked for.
func Shrinkable(child ggui.Widget) FlexItem {
	mustChild("Shrinkable", child)
	return newFlexItem(child, FlexData{Shrink: 1})
}

// Spacer is an empty Expanded: it pushes its neighbours apart.
func Spacer() FlexItem { return Expanded(EmptyBox()) }

// Child returns the wrapped child widget.
func (f FlexItem) Child() ggui.Widget { return f.child }

// ProxyChild implements ggui.ProxyWidget so ggui.RoleOf extracts FlexRole.
func (f FlexItem) ProxyChild() ggui.Widget { return f.role }

// Layout implements Widget. Panics immediately if laid out outside a Row or Column.
func (f FlexItem) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	if f.guard == nil || !f.guard.inFlow {
		panic("ggui: Flex/Expanded/Flexible/Shrinkable/Spacer must be placed inside a Row or Column")
	}
	return ggui.MeasureWidget(f.child, c, env)
}

// Baseline implements Baseliner: the child's.
func (f FlexItem) Baseline() (float64, bool) { return ggui.BaselineOf(f.child) }

// Paint implements Widget.
func (f FlexItem) Paint(dst *ggui.Canvas, r ggui.Rect) { dst.Paint(f.child, r) }

// Vacant implements ggui.Vacant for a Shrinkable: one around an If that
// shows nothing takes no gap, as the If would on its own. A child with a
// share of the free space is given it whatever it shows.
func (f FlexItem) Vacant() bool {
	return f.data.Weight <= 0 && f.data.Shrink > 0 && ggui.IsVacant(f.child)
}

// InspectFields implements inspect.Fielder.
func (f FlexItem) InspectFields() []inspect.Field {
	if f.data.Shrink > 0 {
		return []inspect.Field{{Key: "shrink", Value: inspect.Num(f.data.Shrink), Number: true}}
	}
	return []inspect.Field{{Key: "flex", Value: inspect.Num(f.data.Weight), Number: true}}
}

// stackLayer is an overlay child of a Stack with optional edge insets.
type stackLayer struct {
	child  ggui.Widget
	insets ggui.EdgeInsets
}

// StackWidget layers its children on top of each other, first at the bottom.
// Build one with Stack, and attach non-sizing background or overlay layers
// with Under and Over.
type StackWidget struct {
	widgetseal.Impl
	slotScope
	slotHash  uint32
	slotMulti bool

	engine layout.Scratch

	props    property.Owner
	expand   bool
	children []ggui.Widget
	under    []ggui.Widget
	over     []stackLayer

	rects      []ggui.Rect // borrowed from engine
	underRects []ggui.Rect
	overRects  []ggui.Rect
	spatial    *rectIndex
	curEnv     ggui.Env
	measureFn  layout.MeasureFunc
}

func (st *StackWidget) measureChild(i int, c ggui.Constraints) layout.Measurement {
	defer ggui.EnterLayoutSlotIn(st.curEnv, st, i).Leave()
	return measureWidget(st.children[i], c, st.curEnv)
}

// Stack layers children in order, all anchored at the top-left corner. It is
// as large as its largest child unless Expand is set. Attach non-sizing
// backgrounds with Under and non-sizing overlays with Over.
func Stack(children ...ggui.Widget) *StackWidget {
	checkChildren("Stack", children)
	return &StackWidget{children: children}
}

// Expand makes the stack fill the space it is given instead of hugging its
// largest child.
func (st *StackWidget) Expand() *StackWidget {
	defer property.Watch(&st.props, &st.expand)()
	st.expand = true
	return st
}

// Under attaches child as a non-sizing background layer painted beneath the
// stack's base children, sized tightly to the stack's resolved size.
func (st *StackWidget) Under(child ggui.Widget) *StackWidget {
	mustChild("Stack.Under", child)
	st.under = append(st.under, child)
	st.props.Changed()
	return st
}

// Over attaches child as a non-sizing overlay layer painted above the stack's
// base children, sized tightly to the stack's resolved size inset by optional
// EdgeInsets. A negative inset grows the layer past that edge of the stack
// without growing the stack, which is how a badge sits on a corner:
//
//	widget.Stack(avatar).Over(widget.Align(dot).Right().Bottom(),
//		ggui.EdgeInsets{Right: -3, Bottom: -3})
//
// What is painted past the stack is not clipped by it, and takes no room in
// the stack's parent.
func (st *StackWidget) Over(child ggui.Widget, insets ...ggui.EdgeInsets) *StackWidget {
	mustChild("Stack.Over", child)
	if len(insets) > 1 {
		panic("widget.Stack.Over: at most one EdgeInsets argument is allowed")
	}
	var in ggui.EdgeInsets
	if len(insets) == 1 {
		in = insets[0]
	}
	st.over = append(st.over, stackLayer{child: child, insets: in})
	st.props.Changed()
	return st
}

const stackOverSlotBase = 1 << 30

// Layout implements Widget.
func (st *StackWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer st.props.Layout().EndLayout()
	defer ggui.EndParentLayoutIn(env, st)
	shared := useRectSlot(env, &st.slotHash, &st.slotMulti, &st.rects)
	under, over := st.underRects, st.overRects
	if shared {
		under, over = nil, nil
	}
	st.curEnv = env
	if st.measureFn == nil {
		st.measureFn = st.measureChild
	}
	result := st.engine.Stack(c, st.expand, len(st.children), st.measureFn)
	st.curEnv = ggui.Env{}

	stackSize := result.Size
	if len(st.under) > 0 {
		under = resize(under, len(st.under))
		tight := ggui.Tight(stackSize)
		for i, u := range st.under {
			leave := ggui.EnterLayoutSlotIn(env, st, -(i + 1))
			m := measureWidget(u, tight, env)
			leave.Leave()
			under[i] = ggui.Rct(ggui.Point{}, m.Size)
		}
	} else {
		under = under[:0]
	}
	if len(st.over) > 0 {
		over = resize(over, len(st.over))
		for i, layer := range st.over {
			in := sanitizeEdgeInsets(layer.insets)
			inner := ggui.Sz(
				max(stackSize.W-in.Horizontal(), 0),
				max(stackSize.H-in.Vertical(), 0),
			)
			leave := ggui.EnterLayoutSlotIn(env, st, stackOverSlotBase+i)
			m := measureWidget(layer.child, ggui.Tight(inner), env)
			leave.Leave()
			over[i] = ggui.Rct(ggui.Pt(in.Left, in.Top), m.Size)
		}
	} else {
		over = over[:0]
	}
	if shared {
		ggui.StoreSlotStateIn(env, st, stackGeometry{slices.Clone(result.Children), under, over})
	} else {
		st.rects, st.underRects, st.overRects = result.Children, under, over
		if st.spatial != nil {
			st.spatial.valid = false
		}
	}
	return stackSize
}

type stackGeometry struct{ rects, underRects, overRects []ggui.Rect }

// sanitizeEdgeInsets takes an inset that is no number for none. A negative
// one is kept: it is how a layer reaches past the stack.
func sanitizeEdgeInsets(in ggui.EdgeInsets) ggui.EdgeInsets {
	return ggui.EdgeInsets{
		Top:    xutil.FiniteOrZero(in.Top),
		Right:  xutil.FiniteOrZero(in.Right),
		Bottom: xutil.FiniteOrZero(in.Bottom),
		Left:   xutil.FiniteOrZero(in.Left),
	}
}

// Paint implements Widget.
func (st *StackWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	g := stackGeometry{st.rects, st.underRects, st.overRects}
	if st.slotMulti {
		if saved, ok := ggui.LoadSlotStateFrom[stackGeometry](dst, st); ok {
			g = saved
		}
	}
	if !paintLaid(st, ".Under", len(st.under), len(g.underRects)) ||
		!paintLaid(st, "", len(st.children), len(g.rects)) ||
		!paintLaid(st, ".Over", len(st.over), len(g.overRects)) {
		return
	}
	for i, child := range st.under {
		dst.PaintSlot(st, -(i + 1), child, ggui.Rct(r.Origin.Add(g.underRects[i].Origin), g.underRects[i].Size))
	}
	if !st.slotMulti && len(g.rects) >= mostScannedChildren {
		if reach, ok := dst.InternalPartialReach(widgetseal.Token{}); ok {
			paintReachIndexed(dst, st, r, reach, st.children, g.rects, &st.spatial)
		} else {
			paintRects(dst, st, r, st.children, g.rects)
		}
	} else {
		paintRects(dst, st, r, st.children, g.rects)
	}
	for i, layer := range st.over {
		dst.PaintSlot(st, stackOverSlotBase+i, layer.child, ggui.Rct(r.Origin.Add(g.overRects[i].Origin), g.overRects[i].Size))
	}
}

// HugWidget adds per-axis shrink-to-content intent (Constraints.Hug) to the
// constraints handed to its child. Build one with Hug, HugX or HugY.
type HugWidget struct {
	widgetseal.Impl
	child ggui.Widget
	axes  ggui.Axes
}

// Hug asks child to hug its content on both axes.
func Hug(child ggui.Widget) *HugWidget {
	mustChild("Hug", child)
	return &HugWidget{child: child, axes: ggui.AxisBoth}
}

// HugX asks child to hug its content horizontally.
func HugX(child ggui.Widget) *HugWidget {
	mustChild("HugX", child)
	return &HugWidget{child: child, axes: ggui.AxisX}
}

// HugY asks child to hug its content vertically.
func HugY(child ggui.Widget) *HugWidget {
	mustChild("HugY", child)
	return &HugWidget{child: child, axes: ggui.AxisY}
}

// Child returns the wrapped child widget.
func (h *HugWidget) Child() ggui.Widget {
	if h == nil {
		return nil
	}
	return h.child
}

// ProxyChild implements ggui.ProxyWidget so ggui.RoleOf sees through Hug.
func (h *HugWidget) ProxyChild() ggui.Widget {
	if h == nil {
		return nil
	}
	return h.child
}

// Layout implements Widget.
func (h *HugWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	return ggui.MeasureWidget(h.child, c.Hugging(h.axes), env)
}

// Baseline implements Baseliner: the child's.
func (h *HugWidget) Baseline() (float64, bool) { return ggui.BaselineOf(h.child) }

// Vacant implements ggui.Vacant: the child's.
func (h *HugWidget) Vacant() bool { return ggui.IsVacant(h.child) }

// Paint implements Widget.
func (h *HugWidget) Paint(dst *ggui.Canvas, r ggui.Rect) { dst.Paint(h.child, r) }

// FillWidget clears per-axis shrink-to-content intent (Constraints.Hug) from
// the constraints handed to its child, the opposite of HugWidget: under a
// parent that asks for hugging, such as Flexible or a Popup, an Expanded,
// Spacer or Justify inside the child fills the room it is offered again.
// Build one with Fill, FillX or FillY.
type FillWidget struct {
	widgetseal.Impl
	child ggui.Widget
	axes  ggui.Axes
}

// Fill asks child to fill the room it is offered on both axes.
func Fill(child ggui.Widget) *FillWidget {
	mustChild("Fill", child)
	return &FillWidget{child: child, axes: ggui.AxisBoth}
}

// FillX asks child to fill the room it is offered horizontally.
func FillX(child ggui.Widget) *FillWidget {
	mustChild("FillX", child)
	return &FillWidget{child: child, axes: ggui.AxisX}
}

// FillY asks child to fill the room it is offered vertically.
func FillY(child ggui.Widget) *FillWidget {
	mustChild("FillY", child)
	return &FillWidget{child: child, axes: ggui.AxisY}
}

// Child returns the wrapped child widget.
func (f *FillWidget) Child() ggui.Widget {
	if f == nil {
		return nil
	}
	return f.child
}

// ProxyChild implements ggui.ProxyWidget so ggui.RoleOf sees through Fill.
func (f *FillWidget) ProxyChild() ggui.Widget {
	if f == nil {
		return nil
	}
	return f.child
}

// Layout implements Widget.
func (f *FillWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	return ggui.MeasureWidget(f.child, c.Expanding(f.axes), env)
}

// Baseline implements Baseliner: the child's.
func (f *FillWidget) Baseline() (float64, bool) { return ggui.BaselineOf(f.child) }

// Vacant implements ggui.Vacant: the child's.
func (f *FillWidget) Vacant() bool { return ggui.IsVacant(f.child) }

// Paint implements Widget.
func (f *FillWidget) Paint(dst *ggui.Canvas, r ggui.Rect) { dst.Paint(f.child, r) }

// AlignWidget fills non-hugged bounded axes and places one child within them.
// Build one with Align or Center. Wrap in Hug, HugX or HugY to hug an axis.
type AlignWidget struct {
	widgetseal.Impl
	slotScope
	slotHash  uint32
	slotMulti bool

	props property.Owner
	x, y  float64
	child ggui.Widget

	childRect ggui.Rect // where child sits, from the last Layout
	curEnv    ggui.Env
	measureFn layout.MeasureFunc
}

func (a *AlignWidget) measureChild(_ int, c ggui.Constraints) layout.Measurement {
	defer ggui.EnterLayoutSlotIn(a.curEnv, a, 0).Leave()
	return measureWidget(a.child, c, a.curEnv)
}

// Align fills non-hugged available space and places child in it, centered
// until At or one of Left, Right, Top, Bottom moves it.
func Align(child ggui.Widget) *AlignWidget {
	mustChild("Align", child)
	return &AlignWidget{x: 0.5, y: 0.5, child: child}
}

// Center is Align with the child in the middle.
func Center(child ggui.Widget) *AlignWidget {
	mustChild("Center", child)
	return &AlignWidget{x: 0.5, y: 0.5, child: child}
}

// Child returns the aligned child widget.
func (a *AlignWidget) Child() ggui.Widget {
	if a == nil {
		return nil
	}
	return a.child
}

// At places the child at a fraction of the free space on each axis: (0, 0)
// is the top-left corner, (1, 1) the bottom-right, (0.5, 0.5) the center.
func (a *AlignWidget) At(x, y float64) *AlignWidget {
	defer property.Watch(&a.props, &a.x)()
	defer property.Watch(&a.props, &a.y)()
	a.x, a.y = x, y
	return a
}

// Left snaps the child to the left edge.
func (a *AlignWidget) Left() *AlignWidget {
	defer property.Watch(&a.props, &a.x)()
	a.x = 0
	return a
}

// Right snaps the child to the right edge.
func (a *AlignWidget) Right() *AlignWidget {
	defer property.Watch(&a.props, &a.x)()
	a.x = 1
	return a
}

// Top snaps the child to the top edge.
func (a *AlignWidget) Top() *AlignWidget {
	defer property.Watch(&a.props, &a.y)()
	a.y = 0
	return a
}

// Bottom snaps the child to the bottom edge.
func (a *AlignWidget) Bottom() *AlignWidget {
	defer property.Watch(&a.props, &a.y)()
	a.y = 1
	return a
}

// Layout implements Widget.
func (a *AlignWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer a.props.Layout().EndLayout()
	defer ggui.EndParentLayoutIn(env, a)
	a.curEnv = env
	if a.measureFn == nil {
		a.measureFn = a.measureChild
	}
	result := layout.Align(c, a.x, a.y, a.measureFn)
	a.curEnv = ggui.Env{}
	if useSlot(env, &a.slotHash, &a.slotMulti) {
		ggui.StoreSlotStateIn(env, a, result.Child)
	} else {
		a.childRect = result.Child
	}
	return result.Size
}

// Baseline implements Baseliner: the child's, moved by where it sits.
func (a *AlignWidget) Baseline() (float64, bool) {
	rect := a.placement(nil)
	defer ggui.EnterLayoutSlot(a, 0)()
	return baselineAt(a.child, rect.Origin.Y)
}

// Paint implements Widget.
func (a *AlignWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	rect := a.placement(dst)
	dst.PaintSlot(a, 0, a.child, ggui.Rct(r.Origin.Add(rect.Origin), rect.Size))
}

func (a *AlignWidget) placement(dst *ggui.Canvas) ggui.Rect {
	if a.slotMulti {
		if rect, ok := ggui.LoadSlotStateFrom[ggui.Rect](dst, a); ok {
			return rect
		}
	}
	return a.childRect
}

// List builds one child per item and stacks them like a Column, which is
// what it returns: every Column setter applies to it.
func List[T any](items []T, item func(T) ggui.Widget) *ColumnWidget {
	return Column(ggui.Children(items, item)...)
}

// axisGap stores a single axis gap in either logical pixels or environment
// spacing units so Gap, RunGap/RowGap and Space follow last-assignment-wins
// independently per axis.
type axisGap struct {
	value   float64
	inSpace bool
}

func pxGap(v float64) axisGap    { return axisGap{value: v} }
func spaceGap(n float64) axisGap { return axisGap{value: n, inSpace: true} }

func (g axisGap) resolve(env ggui.Env) float64 {
	if g.inSpace {
		return g.value * env.Spacing()
	}
	return g.value
}

// WrapWidget lines its children up like a Row and starts a new line when
// the next child would not fit. Build one with Wrap.
type WrapWidget struct {
	widgetseal.Impl
	slotScope
	slotHash  uint32
	slotMulti bool

	engine layout.Scratch

	props    property.Owner
	children []ggui.Widget
	gap      axisGap // between children on a line
	runGap   axisGap // between lines
	align    CrossAlign

	rects     []ggui.Rect // borrowed from engine
	spatial   *rectIndex
	curEnv    ggui.Env
	measureFn layout.MeasureFunc
}

func (w *WrapWidget) measureChild(i int, c ggui.Constraints) layout.Measurement {
	defer ggui.EnterLayoutSlotIn(w.curEnv, w, i).Leave()
	return measureWidget(w.children[i], c, w.curEnv)
}

// Wrap flows children left to right, wrapping onto new lines at the width
// it is given, the way words fill a paragraph; tags and toolbars want it.
func Wrap(children ...ggui.Widget) *WrapWidget {
	checkChildren("Wrap", children)
	return &WrapWidget{children: children}
}

// Gap sets the space between children on a line and between lines.
func (w *WrapWidget) Gap(v float64) *WrapWidget {
	defer property.Watch(&w.props, &w.gap)()
	defer property.Watch(&w.props, &w.runGap)()
	w.gap, w.runGap = pxGap(v), pxGap(v)
	return w
}

// RunGap sets the space between lines alone.
func (w *WrapWidget) RunGap(v float64) *WrapWidget {
	defer property.Watch(&w.props, &w.runGap)()
	w.runGap = pxGap(v)
	return w
}

// Space sets both gaps to n times the environment spacing unit, resolved at layout.
func (w *WrapWidget) Space(n float64) *WrapWidget {
	defer property.Watch(&w.props, &w.gap)()
	defer property.Watch(&w.props, &w.runGap)()
	w.gap, w.runGap = spaceGap(n), spaceGap(n)
	return w
}

// Align places children vertically within their line.
func (w *WrapWidget) Align(a CrossAlign) *WrapWidget {
	defer property.Watch(&w.props, &w.align)()
	w.align = a
	return w
}

// Layout implements Widget.
func (w *WrapWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer w.props.Layout().EndLayout()
	defer ggui.EndParentLayoutIn(env, w)
	shared := useRectSlot(env, &w.slotHash, &w.slotMulti, &w.rects)
	w.curEnv = env
	if w.measureFn == nil {
		w.measureFn = w.measureChild
	}
	result := w.engine.Wrap(c, layout.WrapStyle{Gap: w.gap.resolve(env), RunGap: w.runGap.resolve(env), Align: w.align}, len(w.children), w.measureFn)
	w.curEnv = ggui.Env{}
	if shared {
		ggui.StoreSlotStateIn(env, w, slices.Clone(result.Children))
	} else {
		w.rects = result.Children
		if w.spatial != nil {
			w.spatial.valid = false
		}
	}
	return result.Size
}

// Paint implements Widget.
func (w *WrapWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	if !w.slotMulti && len(w.rects) >= mostScannedChildren {
		if !paintLaid(w, "", len(w.children), len(w.rects)) {
			return
		}
		if reach, ok := dst.InternalPartialReach(widgetseal.Token{}); ok {
			paintReachIndexed(dst, w, r, reach, w.children, w.rects, &w.spatial)
			return
		}
	}
	paintRects(dst, w, r, w.children, slotRects(dst, w, w.slotMulti, w.rects))
}

// InspectFields implements inspect.Fielder.
func (w *WrapWidget) InspectFields() []inspect.Field {
	return []inspect.Field{{Key: "Wrapping layout"}, {Key: "gap", Value: inspect.Num(w.gap.value) + " px", Number: true}, {Key: "run gap", Value: inspect.Num(w.runGap.value) + " px", Number: true}}
}

// InspectKind implements inspect.Kinder.
func (w *WrapWidget) InspectKind() string { return "wrap" }

// GridWidget lays its children out in equal-width columns. Build one with
// Grid.
type GridWidget struct {
	widgetseal.Impl
	slotScope
	slotHash  uint32
	slotMulti bool

	engine layout.Scratch

	props    property.Owner
	cols     int
	minCol   float64 // see MinColumnWidth
	shown    int     // the columns of the last layout
	children []ggui.Widget
	gap      axisGap
	rowGap   axisGap

	rects     []ggui.Rect // borrowed from engine
	cellW     float64
	spatial   *rectIndex
	curEnv    ggui.Env
	measureFn layout.MeasureFunc
}

func (g *GridWidget) measureChild(i int, c ggui.Constraints) layout.Measurement {
	defer ggui.EnterLayoutSlotIn(g.curEnv, g, i).Leave()
	return measureWidget(g.children[i], c, g.curEnv)
}

// Grid places children in rows of cols cells, left to right then top to
// bottom. Each column takes an equal share of the width; each row is as
// tall as its tallest cell, and children are given the cell width tight, so
// text and boxes align down the columns.
func Grid(cols int, children ...ggui.Widget) *GridWidget {
	checkChildren("Grid", children)
	return &GridWidget{cols: max(cols, 1), children: children}
}

// GridFill is a Grid with as many columns as fit the width it is given
// when none is narrower than minWidth: Grid(1, children...).MinColumnWidth(minWidth).
func GridFill(minWidth float64, children ...ggui.Widget) *GridWidget {
	return Grid(1, children...).MinColumnWidth(minWidth)
}

// MinColumnWidth has the grid take as many columns as fit the width it is
// given with none narrower than w, and at least one, in place of the count
// it was made with: the columns of a gallery of cards, which grow in number
// with the window. The columns share the width equally, so each is w or
// wider. It is CSS's repeat(auto-fill, minmax(w, 1fr)). Under an unbounded
// width the grid keeps the count it was made with. Zero or less turns it
// off.
func (g *GridWidget) MinColumnWidth(w float64) *GridWidget {
	defer property.Watch(&g.props, &g.minCol)()
	g.minCol = w
	return g
}

// columns is how many columns the grid has in the width avail.
func (g *GridWidget) columns(avail, gap float64) int {
	if !(g.minCol > 0) || math.IsInf(avail, 0) || math.IsNaN(avail) {
		return g.cols
	}
	if math.IsInf(g.minCol, 0) {
		return 1
	}
	if !(gap > 0) || math.IsInf(gap, 0) {
		gap = 0 // as the engine takes it
	}
	avail = max(avail, 0)
	// n columns and the gaps between them fit: n*w + (n-1)*gap <= avail. A
	// width that holds them to the pixel must not lose one to rounding.
	q := (avail+gap)/(g.minCol+gap) + 1e-9
	if math.IsNaN(q) || q <= 1 {
		return 1
	}
	if q >= math.MaxInt32 {
		return math.MaxInt32
	}
	return int(q)
}

// Gap sets the space between columns and between rows.
func (g *GridWidget) Gap(v float64) *GridWidget {
	defer property.Watch(&g.props, &g.gap)()
	defer property.Watch(&g.props, &g.rowGap)()
	g.gap, g.rowGap = pxGap(v), pxGap(v)
	return g
}

// RowGap sets the space between rows alone.
func (g *GridWidget) RowGap(v float64) *GridWidget {
	defer property.Watch(&g.props, &g.rowGap)()
	g.rowGap = pxGap(v)
	return g
}

// Space sets both gaps to n times the environment spacing unit, resolved at layout.
func (g *GridWidget) Space(n float64) *GridWidget {
	defer property.Watch(&g.props, &g.gap)()
	defer property.Watch(&g.props, &g.rowGap)()
	g.gap, g.rowGap = spaceGap(n), spaceGap(n)
	return g
}

// Layout implements Widget.
func (g *GridWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer g.props.Layout().EndLayout()
	defer ggui.EndParentLayoutIn(env, g)
	shared := useRectSlot(env, &g.slotHash, &g.slotMulti, &g.rects)
	g.curEnv = env
	if g.measureFn == nil {
		g.measureFn = g.measureChild
	}
	gap := g.gap.resolve(env)
	g.shown = g.columns(c.Max().W, gap)
	result := g.engine.Grid(c, layout.GridStyle{Columns: g.shown, Gap: gap, RowGap: g.rowGap.resolve(env)}, len(g.children), g.measureFn)
	g.curEnv = ggui.Env{}
	g.cellW = result.CellWidth
	if shared {
		ggui.StoreSlotStateIn(env, g, slices.Clone(result.Children))
	} else {
		g.rects = result.Children
		if g.spatial != nil {
			g.spatial.valid = false
		}
	}
	return result.Size
}

// Paint implements Widget.
func (g *GridWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	if !g.slotMulti && len(g.rects) >= mostScannedChildren {
		if !paintLaid(g, "", len(g.children), len(g.rects)) {
			return
		}
		if reach, ok := dst.InternalPartialReach(widgetseal.Token{}); ok {
			paintReachIndexed(dst, g, r, reach, g.children, g.rects, &g.spatial)
			return
		}
	}
	paintRects(dst, g, r, g.children, slotRects(dst, g, g.slotMulti, g.rects))
}

// InspectFields implements inspect.Fielder.
func (g *GridWidget) InspectFields() []inspect.Field {
	cols := g.shown
	if cols <= 0 {
		cols = g.cols
	}
	return []inspect.Field{{Key: "Grid layout"}, {Key: "columns", Value: strconv.Itoa(cols), Number: true}, {Key: "column width", Value: inspect.Num(g.cellW) + " px", Number: true}, {Key: "column gap", Value: inspect.Num(g.gap.value) + " px", Number: true}, {Key: "row gap", Value: inspect.Num(g.rowGap.value) + " px", Number: true}}
}

// InspectKind implements inspect.Kinder.
func (g *GridWidget) InspectKind() string { return "grid" }

// ResponsiveWidget lays out one of two arrangements by the width it is
// given. Build one with Responsive.
type ResponsiveWidget struct {
	widgetseal.Impl
	breakpoint   float64
	wide, narrow ggui.Widget
	current      ggui.Widget
}

// Responsive lays out wide while it is given at least breakpoint of width,
// and narrow below that. The two arrangements may hold the same widgets, so
// a control keeps its state, focus included, as the window crosses the
// breakpoint:
//
//	title, actions := ui.Title("Tasks"), ui.Button("New", create)
//	widget.Responsive(680,
//		widget.Row(widget.Expanded(title), actions),
//		widget.Column(title, actions).Stretch())
func Responsive(breakpoint float64, wide, narrow ggui.Widget) *ResponsiveWidget {
	mustChild("Responsive", wide)
	mustChild("Responsive", narrow)
	return &ResponsiveWidget{breakpoint: breakpoint, wide: wide, narrow: narrow, current: wide}
}

// Layout implements Widget.
func (r *ResponsiveWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	r.current = xutil.Pick(c.MaxW < r.breakpoint, r.narrow, r.wide)
	return ggui.MeasureWidget(r.current, c, env)
}

// Baseline implements Baseliner: the shown arrangement's.
func (r *ResponsiveWidget) Baseline() (float64, bool) { return ggui.BaselineOf(r.current) }

// Paint implements Widget.
func (r *ResponsiveWidget) Paint(dst *ggui.Canvas, rect ggui.Rect) { dst.Paint(r.current, rect) }

// aspectFit is the size a widget with a natural aspect ratio takes: the
// fixed width and height when both are set, one side deriving the other
// from the ratio, or the natural size shrunk to what fits.
func aspectFit(natural ggui.Size, width, height float64, c ggui.Constraints) ggui.Size {
	want := natural
	ratio := 1.0
	if natural.W > 0 && natural.H > 0 {
		ratio = natural.W / natural.H
	}
	switch {
	case width > 0 && height > 0:
		want = ggui.Sz(width, height)
	case width > 0:
		want = ggui.Sz(width, width/ratio)
	case height > 0:
		want = ggui.Sz(height*ratio, height)
	default:
		// Natural size, shrunk to what fits.
		if want.W > c.MaxW {
			want = ggui.Sz(c.MaxW, c.MaxW/ratio)
		}
		if want.H > c.MaxH {
			want = ggui.Sz(c.MaxH*ratio, c.MaxH)
		}
	}
	return c.Constrain(want)
}

// GGUIViewport marks scroll bindings for layout dependency tracking.
func (ScrollViewport) GGUIViewport(widgetseal.Token) {}
