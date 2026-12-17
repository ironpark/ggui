package widget_test

import (
	"fmt"
	"image/color"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
)

// TestIncrementalTreeStrictDiffHomun builds random widget trees mixing
// flows, grids (some in a horizontal Scroll, so with unbounded width),
// stacks, scrolls, boxes, flex items, Hug and Fill, dividers that fill a
// flow's cross axis, Measured under containers that measure more than once,
// If and View, and an interactive Custom node under a Transform. It runs
// several frames on a Strict probe, which checks every incremental, skipped
// and partial frame against a fresh full layout and paint, changing layout
// state on some frames and paint-only state on others, and checks what a
// frame leaves behind: no ErrCycle or panic, no diagnostic, finite
// non-negative rects, each Measured binding equal to the size its child was
// painted at, a divider as long as the flow across which it fills, a box
// whose paint-only state changed painted again by the frame, and a
// transformed Custom node's handlers seeing the pointer at the point it
// paints under it.
//
// The property found bugs it guards around, each reported; set
// GGUI_IST_UNGUARDED to run it without them (see istUnguarded).
func TestIncrementalTreeStrictDiffHomun(t *testing.T) {
	homun.Check(t, propIncrementalTreeStrictDiff, homun.WithPropID("tree_incremental_strict_diff"), homun.WithChecks(45))
}

func FuzzIncrementalTreeStrictDiffHomun(f *testing.F) {
	homun.Fuzz(f, propIncrementalTreeStrictDiff, homun.WithPropID("tree_incremental_strict_diff"))
}

// istUnguarded reports whether the guard around a previously discovered bug
// is off. All three guards (text, grid, merge) are off by default now that the
// underlying partial-paint and Probe.Strict merge bugs are fixed; set
// GGUI_IST_GUARDED=text|grid|merge (or 1/all) only to re-enable a guard while
// debugging.
func istUnguarded(guard string) bool {
	for _, g := range strings.Split(os.Getenv("GGUI_IST_GUARDED"), ",") {
		if g = strings.TrimSpace(g); g == guard || g == "1" || g == "all" {
			return false
		}
	}
	return true
}

// Node kinds.
const (
	isLeaf        = iota // a FromFuncs leaf recording where it is painted
	isBox                // an EmptyBox, its width bound to layout state, its fill and radius to paint state
	isText               // a Text whose color is bound to paint state
	isDivider            // a ui.Divider across the flow it is in
	isSpacer             // a Spacer in a flow, a leaf elsewhere
	isRow                // Row
	isColumn             // Column
	isGrid               // Grid
	isStack              // Stack with Under and Over layers
	isScroll             // vertical Scroll over a Column
	isScrollRow          // vertical Scroll over a stretched Row: its cross axis is unbounded
	isHScrollGrid        // horizontal Scroll over a Grid: unbounded width
	isBoxed              // Box around a child: padding bound to layout state, min/max width, fill, radius
	isTransform          // a non-interactive Transform around a child
	leafKinds     = isSpacer + 1
)

type istNode struct {
	kind     int
	kids     []istNode
	w, h     float64
	gap      float64
	justify  int  // 0..5: Start, Center, End, SpaceBetween, SpaceAround, SpaceEvenly
	align    int  // 0..4: Start, Center, End, Stretch, Baseline
	flex     int  // in a flow: 0 none, 1 Expanded, 2 Flexible, 3 Shrinkable
	hug      int  // 0 none, 1 Hug, 2 HugX, 3 HugY
	fill     int  // 0 none, 1 Fill, 2 FillX, 3 FillY
	measured bool // wrap in Measured
	bindW    bool // a box's width, a Boxed's padding: bound to layout state
	paint    int  // bit 1: BindFill, bit 2: BindRadius
	cols     int
	wrap     int  // a divider: 0 bare, 1 Padding, 2 Box with a set length
	reactive int  // 0 none, 1 If, 2 View
	vertical bool // a divider outside a flow
}

func istGenerator() homun.Gen[istNode] {
	attrs := func(s *homun.Source, n *istNode) {
		n.w = s.Draw(gen.FloatRange(4., 70.))
		n.h = s.Draw(gen.FloatRange(4., 40.))
		n.gap = s.Draw(gen.FloatRange(0., 8.))
		n.justify = s.Draw(gen.IntRange(0, 5))
		n.align = s.Draw(gen.IntRange(0, 4))
		n.flex = s.Draw(gen.Weighted(gen.Weight(3, gen.Const(0)), gen.Weight(1, gen.IntRange(1, 3))))
		n.hug = s.Draw(gen.Weighted(gen.Weight(3, gen.Const(0)), gen.Weight(1, gen.IntRange(1, 3))))
		n.fill = s.Draw(gen.Weighted(gen.Weight(3, gen.Const(0)), gen.Weight(1, gen.IntRange(1, 3))))
		n.measured = s.Draw(gen.Weighted(gen.Weight(3, gen.Const(false)), gen.Weight(2, gen.Const(true))))
		n.bindW = s.Draw(gen.Bool())
		n.paint = s.Draw(gen.IntRange(0, 3))
		n.cols = s.Draw(gen.IntRange(1, 3))
		n.wrap = s.Draw(gen.IntRange(0, 2))
		n.reactive = s.Draw(gen.Weighted(gen.Weight(4, gen.Const(0)), gen.Weight(1, gen.IntRange(1, 2))))
		n.vertical = s.Draw(gen.Bool())
	}
	leaf := homun.Custom(func(s *homun.Source) istNode {
		n := istNode{kind: s.Draw(gen.IntRange(0, leafKinds-1))}
		attrs(s, &n)
		return n
	})
	return gen.Recursive(3, leaf, func(sub homun.Gen[istNode]) homun.Gen[istNode] {
		return homun.Custom(func(s *homun.Source) istNode {
			n := istNode{kind: s.Draw(gen.IntRange(isRow, isTransform))}
			attrs(s, &n)
			count := 1
			switch n.kind {
			case isRow, isColumn, isScroll, isScrollRow, isStack:
				count = s.Draw(gen.IntRange(1, 3))
			case isGrid, isHScrollGrid:
				count = s.Draw(gen.IntRange(1, 4))
			}
			n.kids = s.Draw(gen.SliceOf(sub, count, count))
			return n
		})
	})
}

// istRec records the Rect a widget was last painted in, in which frame,
// and how many times it was painted: a Strict frame paints the tree twice,
// as the frame and as its reference.
type istRec struct {
	rect   ggui.Rect
	stamp  int
	paints int
}

// istMeasured is a Measured binding and where its child was painted.
type istMeasured struct {
	size  *ggui.StateValue[ggui.Size]
	rec   *istRec
	multi bool // under a container that measures more than once
}

// istDivider is a Measured divider directly in a flow, and where the flow was painted.
type istDivider struct {
	size     *ggui.StateValue[ggui.Size]
	flow     *istRec
	vertical bool
}

// istBound is a paint-only state of one widget, and, for a box, where the
// box was painted and the viewports of the Scrolls around it; a Text is
// not recorded, which would cut it off from its baseline.
type istBound[V any] struct {
	state *ggui.StateValue[V]
	rec   *istRec
	clips []*istRec
	moved bool // under a Transform, which paints it elsewhere than its Rect
	id    int
}

// istWatch is a box whose paint-only state a step changed, and how many
// times it had been painted.
type istWatch struct {
	rec    *istRec
	clips  []*istRec
	moved  bool
	paints int
}

// istHit is a Custom node's record of where it painted and saw the pointer.
type istHit struct {
	size         ggui.Size
	rect         ggui.Rect
	down, scroll ggui.Point
	downs        int
}

func (n *istHit) Layout(_ *ggui.Layout, c ggui.Constraints) ggui.Size { return c.Constrain(n.size) }
func (n *istHit) Paint(pc *ggui.Paint)                                { n.rect = pc.Rect() }

type istScene struct {
	frame int

	width, rotate *ggui.StateValue[float64]
	pad           *ggui.StateValue[ggui.EdgeInsets]
	show          *ggui.StateValue[bool]
	variant       *ggui.StateValue[int]
	nudge         *ggui.StateValue[int] // read by nothing: writing it asks for a whole frame

	// Paint-only state, a value for each widget that paints it: fills and
	// radii of boxes, colors of texts.
	fills []istBound[color.Color]
	radii []istBound[float64]
	texts []istBound[color.Color]
	ids   int

	recs     []*istRec
	measured []istMeasured
	dividers []istDivider

	// What the tree is built of, counted on the first build.
	multiMeasured, fillUnderHug, depth int
	counting                           bool
}

func (sc *istScene) newRec() *istRec {
	r := &istRec{stamp: -1}
	sc.recs = append(sc.recs, r)
	return r
}

func (sc *istScene) record(child ggui.Widget) (ggui.Widget, *istRec) {
	r := sc.newRec()
	return sc.recordInto(r, child), r
}

func (sc *istScene) recordInto(r *istRec, child ggui.Widget) ggui.Widget {
	return ggui.FromFuncs(func(c ggui.Constraints, env ggui.Env) ggui.Size {
		return ggui.MeasureWidget(child, c, env)
	}, func(dst *ggui.Canvas, rect ggui.Rect) {
		r.rect, r.stamp = rect, sc.frame
		r.paints++
		dst.Paint(child, rect)
	})
}

// istCtx is what a node's ancestors make of it.
type istCtx struct {
	parent    int  // the parent's kind, or -1 at the root
	multi     bool // an ancestor measures its children more than once
	hugOrFlex bool // an ancestor is a Hug or a Flexible
	flow      *istRec
	clips     []*istRec // viewports of the Scrolls around it
	moved     bool      // under a Transform
	depth     int
}

var istJustify = []widget.Justify{widget.JustifyStart, widget.JustifyCenter, widget.JustifyEnd, widget.SpaceBetween, widget.SpaceAround, widget.SpaceEvenly}
var istAlign = []widget.CrossAlign{widget.AlignStart, widget.AlignCenter, widget.AlignEnd, widget.AlignStretch, widget.AlignBaseline}

// istColor is a color of a widget's own, so two widgets in one Rect never
// draw the same (see istUnguarded).
func istColor(id int, v float64) color.Color {
	if istUnguarded("merge") {
		id = 0
	}
	return color.NRGBA{R: uint8(v * 255), G: 90 ^ uint8(id>>8), B: uint8(id), A: 255}
}

func (sc *istScene) build(n istNode, ctx istCtx) ggui.Widget {
	if sc.counting {
		sc.depth = max(sc.depth, ctx.depth)
	}
	inFlow := ctx.parent == isRow || ctx.parent == isColumn || ctx.parent == isScroll || ctx.parent == isScrollRow
	rowLike := ctx.parent == isRow || ctx.parent == isScrollRow

	if n.reactive == 2 {
		// Rebuilt from the spec on every change, at a padding the variant
		// picks, and laid out in the View rather than the flow.
		spec, c := n, ctx
		spec.reactive, spec.flex, c.parent = 0, 0, -1
		w := ggui.View(sc.variant, func(v int) ggui.Widget {
			return widget.Padding(sc.build(spec, c), float64(v%3))
		})
		return istFlexed(w, n, inFlow)
	}

	// A divider directly in a flow fills the flow's cross axis: as tall as a
	// Row, as wide as a Column.
	if n.kind == isDivider {
		vertical := n.vertical
		if inFlow {
			vertical = rowLike
		}
		d := ui.Divider()
		if vertical {
			d = d.Vertical()
		}
		var w ggui.Widget = d
		switch n.wrap {
		case 1:
			if vertical {
				w = widget.Padding(d, 0, n.gap)
			} else {
				w = widget.Padding(d, n.gap, 0)
			}
		case 2:
			if vertical {
				w = widget.Box(d).Height(n.h)
			} else {
				w = widget.Box(d).Width(n.w)
			}
		}
		if n.measured {
			size := ggui.State(ggui.Size{})
			w = widget.Measured(w, size)
			if inFlow && n.wrap != 2 && ctx.flow != nil {
				sc.dividers = append(sc.dividers, istDivider{size: size, flow: ctx.flow, vertical: vertical})
			}
		}
		return w
	}

	// kids builds the children of a node of kind, in a container that
	// measures them more than once when multi, recorded as flow, within
	// the viewport clip.
	kids := func(kind int, multi bool, flow, clip *istRec) []ggui.Widget {
		c := istCtx{
			parent: kind, multi: ctx.multi || multi, flow: flow, clips: ctx.clips,
			hugOrFlex: ctx.hugOrFlex || n.hug != 0 || inFlow && n.flex == 2,
			moved:     ctx.moved || kind == isTransform, depth: ctx.depth + 1,
		}
		if clip != nil {
			c.clips = append(append([]*istRec(nil), ctx.clips...), clip)
		}
		ws := make([]ggui.Widget, len(n.kids))
		for i, k := range n.kids {
			ws[i] = sc.build(k, c)
		}
		return ws
	}
	// scrolled records the viewport of a Scroll around content.
	scrolled := func(clip *istRec, content ggui.Widget, horizontal bool) ggui.Widget {
		s := widget.Scroll(content)
		if horizontal {
			s = s.Horizontal()
		}
		return sc.recordInto(clip, s)
	}
	var w ggui.Widget
	switch n.kind {
	case isLeaf, isSpacer:
		if n.kind == isSpacer && inFlow {
			return widget.Spacer()
		}
		w, _ = sc.record(ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size {
			return c.Constrain(ggui.Sz(n.w, n.h))
		}, func(*ggui.Canvas, ggui.Rect) {}))
	case isBox:
		b := widget.EmptyBox().Height(n.h)
		if n.bindW {
			b = b.BindWidth(sc.width)
		} else {
			b = b.Width(n.w)
		}
		w = sc.paintBox(b, n, ctx)
	case isText:
		sc.ids++
		label := fmt.Sprintf("Ag %d", sc.ids)
		if istUnguarded("merge") {
			label = fmt.Sprintf("Ag %.0f", n.w)
		}
		state := ggui.State(istColor(sc.ids, 0))
		sc.texts = append(sc.texts, istBound[color.Color]{state: state, id: sc.ids})
		w = widget.Text(label).BindColor(state)
	case isRow, isScrollRow:
		// Flows are recorded so a divider in them can be checked against them.
		var clip *istRec
		if n.kind == isScrollRow {
			clip = sc.newRec()
		}
		rec := sc.newRec()
		multi := n.align == 3 || n.align == 4 || n.kind == isScrollRow
		row := widget.Row(kids(n.kind, multi, rec, clip)...).Gap(n.gap).Justify(istJustify[n.justify]).Align(istAlign[n.align])
		if n.kind == isScrollRow {
			row = row.Stretch()
		}
		w = sc.recordInto(rec, row)
		if clip != nil {
			w = scrolled(clip, w, false)
		}
	case isColumn, isScroll:
		var clip *istRec
		if n.kind == isScroll {
			clip = sc.newRec()
		}
		rec := sc.newRec()
		col := widget.Column(kids(n.kind, n.align == 3, rec, clip)...).Gap(n.gap).Justify(istJustify[n.justify]).Align(istAlign[n.align])
		w = sc.recordInto(rec, col)
		if clip != nil {
			w = scrolled(clip, w, false)
		}
	case isGrid:
		var clip *istRec
		if !istUnguarded("grid") {
			// A Grid given less height than its rows take draws them past
			// its Rect (see istUnguarded); in a Scroll it has the room.
			clip = sc.newRec()
		}
		w = widget.Grid(n.cols, kids(isGrid, false, nil, clip)...).Gap(n.gap)
		if clip != nil {
			w = scrolled(clip, w, false)
		}
	case isHScrollGrid:
		clip := sc.newRec()
		w = scrolled(clip, widget.Grid(n.cols, kids(isHScrollGrid, true, nil, clip)...).Gap(n.gap), true)
	case isStack:
		ws := kids(isStack, true, nil, nil)
		st := widget.Stack(ws[0])
		if len(ws) > 1 {
			st = st.Under(ws[1])
		}
		if len(ws) > 2 {
			st = st.Over(ws[2], ggui.Insets(n.gap))
		}
		w = st
	case isBoxed:
		b := widget.Box(kids(isBoxed, false, nil, nil)[0]).MinWidth(n.gap).MaxWidth(n.w + 40)
		if n.bindW {
			b = b.BindPadding(sc.pad)
		} else {
			b = b.Pad(n.gap)
		}
		w = sc.paintBox(b, n, ctx)
	case isTransform:
		w = widget.Transform(kids(isTransform, false, nil, nil)[0]).Translate(n.gap, -n.gap).Scale(1 + n.gap/16)
	}

	if n.measured {
		size := ggui.State(ggui.Size{})
		inner, rec := sc.record(w)
		w = widget.Measured(inner, size)
		multi := ctx.multi || inFlow && n.flex == 3
		sc.measured = append(sc.measured, istMeasured{size: size, rec: rec, multi: multi})
		if sc.counting && multi {
			sc.multiMeasured++
		}
	}
	switch n.fill {
	case 1:
		w = widget.Fill(w)
	case 2:
		w = widget.FillX(w)
	case 3:
		w = widget.FillY(w)
	}
	if sc.counting && n.fill != 0 && (ctx.hugOrFlex || n.hug != 0 || inFlow && n.flex == 2) {
		sc.fillUnderHug++
	}
	switch n.hug {
	case 1:
		w = widget.Hug(w)
	case 2:
		w = widget.HugX(w)
	case 3:
		w = widget.HugY(w)
	}
	if n.reactive == 1 {
		inner := w
		w = ggui.If(sc.show, func() ggui.Widget { return inner })
	}
	return istFlexed(w, n, inFlow)
}

func istFlexed(w ggui.Widget, n istNode, inFlow bool) ggui.Widget {
	if inFlow {
		switch n.flex {
		case 1:
			w = widget.Expanded(w)
		case 2:
			w = widget.Flexible(w)
		case 3:
			w = widget.Shrinkable(w)
		}
	}
	return w
}

// paintBox fills b in a color of its own, bound to a paint-only state of
// its own when the node says so, as its radius may be.
func (sc *istScene) paintBox(b *widget.BoxWidget, n istNode, ctx istCtx) ggui.Widget {
	sc.ids++
	id := sc.ids
	if n.paint == 0 {
		return b.Fill(istColor(id, 0.2))
	}
	var fill *ggui.StateValue[color.Color]
	var radius *ggui.StateValue[float64]
	if n.paint&1 != 0 {
		fill = ggui.State(istColor(id, 0.8))
		b = b.BindFill(fill)
	} else {
		b = b.Fill(istColor(id, 0.2))
	}
	if n.paint&2 != 0 {
		radius = ggui.State(2.)
		b = b.BindRadius(radius)
	}
	w, rec := sc.record(b)
	if fill != nil {
		sc.fills = append(sc.fills, istBound[color.Color]{state: fill, rec: rec, clips: ctx.clips, moved: ctx.moved, id: id})
	}
	if radius != nil {
		sc.radii = append(sc.radii, istBound[float64]{state: radius, rec: rec, clips: ctx.clips, moved: ctx.moved, id: id})
	}
	return w
}

type istStep struct {
	op    int // 0 idle, 1 layout, 2 paint, 3 layout and paint, 4 pointer
	which int
	value float64
	all   bool // a paint step changes every widget of the kind, not one
}

// paintStep writes the paint-only state of one widget of a kind (fill,
// radius or text color), or of every one, so a frame painted in part has
// more than one region. It returns the boxes painted in the last frame
// whose state it wrote.
func (sc *istScene) paintStep(p *ggui.Probe, st istStep, step int) []istWatch {
	var watch []istWatch
	pick := func(n int) (lo, hi int) {
		if st.all || n == 0 {
			return 0, n
		}
		i := min(int(st.value*float64(n)), n-1)
		return i, i + 1
	}
	watched := func(rec *istRec, clips []*istRec, moved bool) {
		if rec != nil && rec.stamp == sc.frame {
			watch = append(watch, istWatch{rec: rec, clips: clips, moved: moved, paints: rec.paints})
		}
	}
	setColor := func(b istBound[color.Color]) {
		c := istColor(b.id, float64(step+1)/8)
		if p.Read(b.state) == c {
			c = istColor(b.id, 1)
		}
		p.Set(b.state, c)
		watched(b.rec, b.clips, b.moved)
	}
	switch st.which % 3 {
	case 0:
		lo, hi := pick(len(sc.fills))
		for _, b := range sc.fills[lo:hi] {
			setColor(b)
		}
	case 1:
		lo, hi := pick(len(sc.radii))
		for _, b := range sc.radii[lo:hi] {
			r := st.value * 14
			if r == p.Read(b.state) {
				r++
			}
			p.Set(b.state, r)
			watched(b.rec, b.clips, b.moved)
		}
	case 2:
		lo, hi := pick(len(sc.texts))
		for _, b := range sc.texts[lo:hi] {
			setColor(b)
		}
	}
	return watch
}

// istRepainted returns a box of watch that shows in the window and that
// the last frame painted only as Strict's reference, not as the frame, or
// nil if there is none: the frame left it as it was.
func istRepainted(watch []istWatch, win ggui.Size, frame int) *istWatch {
	for i, w := range watch {
		if w.moved || w.rec.stamp != frame {
			continue
		}
		shown := w.rec.rect.Intersect(ggui.Rct(ggui.Point{}, win))
		for _, clip := range w.clips {
			shown = shown.Intersect(clip.rect)
		}
		if !shown.Empty() && w.rec.paints-w.paints < 2 {
			return &watch[i]
		}
	}
	return nil
}

func finiteRect(r ggui.Rect) bool {
	return isFinite(r.Origin.X) && isFinite(r.Origin.Y) && isFinite(r.Size.W) && isFinite(r.Size.H) && r.Size.W >= 0 && r.Size.H >= 0
}

// istTB lets Probe.StrictDiagnostics fail the property rather than the outer test.
type istTB struct {
	testing.TB
	t *homun.T
}

func (tb istTB) Helper()                           {}
func (tb istTB) Fatalf(format string, args ...any) { tb.t.Fatalf(format, args...) }
func (tb istTB) Fatal(args ...any)                 { tb.t.Fatal(args...) }
func (tb istTB) Errorf(format string, args ...any) { tb.t.Errorf(format, args...) }

func propIncrementalTreeStrictDiff(t *homun.T) {
	dim := gen.FloatRange(200., 480.)
	win := ggui.Sz(t.Draw("width", dim), t.Draw("height", dim))
	tree := t.Draw("tree", istGenerator())
	flow := t.Draw("root", gen.IntRange(isRow, isColumn))
	branches := t.Draw("branches", gen.SliceOf(istGenerator(), 0, 2))
	tf := struct {
		scale, rotate, dx, dy, fx, fy float64
	}{
		scale:  t.Draw("scale", gen.FloatRange(0.5, 2.)),
		rotate: t.Draw("rotate", gen.FloatRange(-math.Pi, math.Pi)),
		dx:     t.Draw("dx", gen.FloatRange(-20., 20.)),
		dy:     t.Draw("dy", gen.FloatRange(-20., 20.)),
		fx:     t.Draw("fx", gen.FloatRange(0.05, 0.95)),
		fy:     t.Draw("fy", gen.FloatRange(0.05, 0.95)),
	}
	steps := t.Draw("steps", gen.SliceOf(homun.Custom(func(s *homun.Source) istStep {
		return istStep{
			op: s.Draw(gen.IntRange(0, 4)), which: s.Draw(gen.IntRange(0, 4)),
			value: s.Draw(gen.FloatRange(0., 1.)), all: s.Draw(gen.Bool()),
		}
	}), 3, 4))

	sc := &istScene{
		width: ggui.State(40.), rotate: ggui.State(tf.rotate),
		pad: ggui.State(ggui.Insets(4)), show: ggui.State(true), variant: ggui.State(0), nudge: ggui.State(0),
		counting: true,
	}
	root := istNode{kind: flow, kids: append([]istNode{tree}, branches...), align: 3}
	content := sc.build(root, istCtx{parent: -1})
	sc.counting = false

	hit := &istHit{size: ggui.Sz(60, 40)}
	custom := ggui.Custom(func(m *ggui.Mount) *istHit {
		m.Handle(ggui.Handlers{
			Pointer: func(_ ggui.UI, ev ggui.PointerEvent) bool {
				if ev.Kind == ggui.PointerDown {
					hit.down = ev.Pos
					hit.downs++
				}
				return true
			},
			Scroll: func(ev ggui.ScrollEvent) bool {
				hit.scroll = ev.Pos
				return true
			},
		})
		return hit
	})
	transformed := widget.Transform(custom).Scale(tf.scale).BindRotate(sc.rotate).Translate(tf.dx, tf.dy)
	// The transformed node is painted last, over the tree, so the pointer
	// reaches it wherever it is turned to.
	p := ggui.NewProbe(widget.Column(
		widget.Expanded(content),
		widget.Box(widget.Align(transformed).Left()).Height(60),
	).Stretch(), win).Strict()
	defer p.Close()

	var paintOnly, hitChecked, multiChecked, dividerChecked bool
	// run runs a frame and returns what it panicked with, if anything.
	run := func() (msg string) {
		sc.frame++
		defer func() {
			if r := recover(); r != nil {
				msg = fmt.Sprint(r)
			}
		}()
		p.Frame()
		return ""
	}
	// check checks what the last frame left behind.
	check := func(label string) {
		p.StrictDiagnostics(istTB{t.TB(), t})
		for i, r := range sc.recs {
			if r.stamp == sc.frame && !finiteRect(r.rect) {
				t.Fatalf("%s: record %d painted at invalid %+v", label, i, r.rect)
			}
		}
		if hit.rect.Size != hit.size || !finiteRect(hit.rect) {
			t.Fatalf("%s: transformed custom node painted at %+v", label, hit.rect)
		}
		for i, m := range sc.measured {
			if m.rec.stamp != sc.frame {
				continue
			}
			if got := p.Read(m.size); got != m.rec.rect.Size {
				t.Fatalf("%s: Measured %d reports %v, its child was painted at %v (multi-measure=%v)", label, i, got, m.rec.rect.Size, m.multi)
			}
			multiChecked = multiChecked || m.multi
		}
		for i, d := range sc.dividers {
			if d.flow.stamp != sc.frame {
				continue
			}
			got, flowSize := p.Read(d.size), d.flow.rect.Size
			across, want := got.W, flowSize.W
			if d.vertical {
				across, want = got.H, flowSize.H
			}
			if !isFinite(across) || math.Abs(across-want) > 1e-9 {
				t.Fatalf("%s: divider %d (vertical=%v) is %v, the flow it fills across is %v", label, i, d.vertical, got, flowSize)
			}
			dividerChecked = true
		}
	}
	frame := func(label string) {
		if msg := run(); msg != "" {
			t.Fatalf("%s: frame %d panicked: %s", label, sc.frame, msg)
		}
		check(label)
	}

	frame("first")
	for i, st := range steps {
		label := fmt.Sprintf("step %d %+v", i, st)
		if st.op&2 != 0 && st.which%3 == 2 && istZeroAreaText(p) {
			// A Text with no area is not recolored (see istUnguarded).
			t.Classify("known_bug_zero_area_text_recolor", true)
			if !istUnguarded("text") {
				st.op &^= 2
			}
		}
		before := p.LayoutCount()
		if st.op&1 != 0 {
			switch st.which {
			case 0:
				p.Set(sc.width, 10+st.value*90)
			case 1:
				p.Set(sc.pad, ggui.Insets(st.value*12))
			case 2:
				p.Set(sc.show, !p.Read(sc.show))
			case 3:
				p.Set(sc.variant, p.Read(sc.variant)+1)
			case 4:
				p.Set(sc.rotate, (st.value*2-1)*math.Pi)
			}
		}
		var watch []istWatch
		if st.op&2 != 0 {
			watch = sc.paintStep(p, st, i)
		}
		msg := run()
		partial, layouts := p.LastPaintDamage() != nil, p.LayoutCount()-before
		if msg != "" && (istUnguarded("merge") || !partial || !strings.HasPrefix(msg, "ggui: Probe.Strict paint mismatch (partial(")) {
			t.Fatalf("%s: frame %d panicked: %s", label, sc.frame, msg)
		}
		if stale := istRepainted(watch, win, sc.frame); stale != nil {
			t.Fatalf("%s: a box whose paint-only state changed, painted at %+v, was not painted again by the frame (Strict: %q)", label, stale.rec.rect, msg)
		}
		if msg != "" {
			// Strict's merge of a frame painted in part, which painted
			// again what changed (see istUnguarded). A whole frame
			// checks the tree again, with no allowance.
			t.Classify("known_strict_partial_merge", true)
			p.Set(sc.nudge, p.Read(sc.nudge)+1)
			frame(label + " repainted whole")
			if p.LastPaintDamage() != nil {
				t.Fatalf("%s: a write read by nothing painted in part", label)
			}
		} else {
			check(label)
		}
		if st.op == 2 {
			if len(watch) > 0 && layouts != 0 {
				t.Fatalf("%s: a paint-only change to a painted box laid the tree out %d times", label, layouts)
			}
			if partial && layouts != 0 {
				t.Fatalf("%s: a partial paint laid the tree out %d times", label, layouts)
			}
			t.Classify("partial_damage", partial)
			paintOnly = paintOnly || len(watch) > 0 || partial
		}
		if st.op == 4 {
			hitChecked = istCheckHit(t, p, hit, tf.scale, p.Read(sc.rotate), tf.dx, tf.dy, tf.fx, tf.fy, win, label) || hitChecked
			// The pointer's frames are checked as any other.
			frame(label + " after pointer")
		}
	}

	t.Cover("measured_under_multi_measure", 10, multiChecked)
	t.Cover("fill_under_hug_or_flexible", 5, sc.fillUnderHug > 0)
	t.Cover("divider_cross_stretch", 5, dividerChecked)
	t.Cover("paint_only_mutation", 15, paintOnly)
	t.Cover("transformed_custom_hit", 20, hitChecked)
	t.TargetNamed("multi_measure", float64(sc.multiMeasured))
	t.TargetNamed("depth", float64(sc.depth))
}

// istZeroAreaText reports whether the last frame laid out a Text with no area.
func istZeroAreaText(p *ggui.Probe) bool {
	for _, n := range p.Semantics().Nodes(ggui.RoleText) {
		if n.Full.Empty() {
			return true
		}
	}
	return false
}

// istCheckHit presses and scrolls at the window point under the node's
// local point (fx, fy) of its size, and checks the handlers saw it at that
// point of the Rect it painted in. It reports whether the point was in the
// window, so the check ran.
func istCheckHit(t *homun.T, p *ggui.Probe, hit *istHit, scale, rotate, dx, dy, fx, fy float64, win ggui.Size, label string) bool {
	r := hit.rect
	local := ggui.Pt(r.Size.W*fx, r.Size.H*fy)
	painted := ggui.Pt(r.Origin.X+local.X, r.Origin.Y+local.Y)
	center := ggui.Pt(r.Origin.X+r.Size.W/2, r.Origin.Y+r.Size.H/2)
	m := ggui.Affine{}.Scale(scale, scale).Rotate(rotate).Translate(dx, dy).About(center)
	at := m.Apply(painted)
	if at.X < 1 || at.Y < 1 || at.X > win.W-1 || at.Y > win.H-1 {
		return false
	}
	downs := hit.downs
	p.Scroll(at, ggui.Pt(0, -1))
	p.Press(at)
	p.Release(at)
	if hit.downs != downs+1 {
		t.Fatalf("%s: press at %v (local %v of %+v) did not reach the transformed node", label, at, local, r)
	}
	for name, pos := range map[string]ggui.Point{"pointer": hit.down, "scroll": hit.scroll} {
		got := pos.Sub(r.Origin)
		if math.Abs(got.X-local.X) > 1e-9 || math.Abs(got.Y-local.Y) > 1e-9 {
			t.Fatalf("%s: %s Pos - Rect.Origin = %v, want %v (window point %v, rect %+v)", label, name, got, local, at, r)
		}
	}
	return true
}

// TestIncrementalStrictKnownBugs is the smallest tree for each bug the
// property guards around: a paint-only change, then a Strict frame. Each
// is skipped while its guard is on; GGUI_IST_UNGUARDED=all runs them all.
func TestIncrementalStrictKnownBugs(t *testing.T) {
	box := func(w, h float64) *widget.BoxWidget { return widget.EmptyBox().Size(w, h) }
	top := func(w ggui.Widget) ggui.Widget { return widget.Align(w).Top().Left() }
	for _, tc := range []struct {
		name, guard string
		build       func(ggui.Source[color.Color]) ggui.Widget
	}{
		// A Text with no area, recolored, keeps its old color.
		{"zero-area text", "text", func(c ggui.Source[color.Color]) ggui.Widget {
			return top(widget.Box(widget.Text("Ag").BindColor(c)).Width(0))
		}},
		// A box drawn past damageReach from its Grid's Rect is not painted again.
		{"overflowing grid", "grid", func(c ggui.Source[color.Color]) ggui.Widget {
			return top(widget.Stack(box(4, 4)).Over(widget.Grid(1, box(4, 100), box(4, 4).BindFill(c))))
		}},
		// Strict keeps one of two identical draws.
		{"identical draws", "merge", func(c ggui.Source[color.Color]) ggui.Widget {
			return top(widget.Box(box(4, 4).BindFill(c)).BindFill(c))
		}},
		// Strict drops a draw repeated in a second region, out of order.
		{"two regions", "merge", func(c ggui.Source[color.Color]) ggui.Widget {
			return top(widget.Stack(box(4, 9).Fill(color.White)).Under(widget.Column(box(4, 4).BindFill(c), box(4, 4).BindFill(c))))
		}},
		// Strict replaces a draw clipped out of the region by its unclipped Rect.
		{"clipped overflow", "merge", func(c ggui.Source[color.Color]) ggui.Widget {
			return top(widget.Column(
				box(44, 4).BindFill(c),
				widget.Box(widget.Scroll(widget.Transform(box(4, 4).Fill(color.White)).Translate(0, -2))).Size(44, 4),
			))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if !istUnguarded(tc.guard) {
				t.Skipf("known bug, guarded; GGUI_IST_UNGUARDED=%s runs it", tc.guard)
			}
			c := ggui.State[color.Color](color.NRGBA{R: 200, A: 255})
			p := ggui.NewProbe(tc.build(c), ggui.Sz(200, 200)).Strict()
			defer p.Close()
			p.Frame()
			p.Set(c, color.Color(color.NRGBA{G: 80, B: 120, A: 255}))
			defer func() {
				if r := recover(); r != nil {
					t.Fatal(r)
				}
			}()
			p.Frame()
		})
	}
}
