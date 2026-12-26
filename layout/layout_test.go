package layout_test

import (
	"math"
	"reflect"
	"testing"

	"github.com/ironpark/ggui/layout"
)

func fixed(sizes ...layout.Size) layout.MeasureFunc {
	return func(i int, c layout.Constraints) layout.Measurement {
		return layout.Measurement{Size: c.Constrain(sizes[i])}
	}
}

func TestFlowAllocationAndMeasurementOrder(t *testing.T) {
	var scratch layout.Scratch
	var order []int
	items := []layout.Item{{Weight: 1}, {}, {Weight: 3, Loose: true}}
	got := scratch.Flow(layout.Loose(layout.Sz(120, 40)), layout.FlowStyle{Axis: layout.Horizontal, Gap: 5}, items, func(i int, c layout.Constraints) layout.Measurement {
		order = append(order, i)
		switch i {
		case 0:
			if c.MinW != 20 || c.MaxW != 20 {
				t.Fatalf("tight share: %+v", c)
			}
		case 1:
			if c.MaxW != 110 {
				t.Fatalf("rigid budget: %+v", c)
			}
		case 2:
			if c.MinW != 0 || c.MaxW != 60 {
				t.Fatalf("loose share: %+v", c)
			}
		}
		return layout.Measurement{Size: c.Constrain(layout.Sz(30, 10))}
	})
	if !reflect.DeepEqual(order, []int{1, 0, 2}) {
		t.Fatalf("order %v", order)
	}
	want := []layout.Rect{{Size: layout.Sz(20, 10)}, {Origin: layout.Pt(25, 0), Size: layout.Sz(30, 10)}, {Origin: layout.Pt(60, 0), Size: layout.Sz(30, 10)}}
	if got.Size != layout.Sz(120, 10) || !reflect.DeepEqual(got.Children, want) {
		t.Fatalf("layout %+v", got)
	}
}

func TestFlowBaselineAndDirection(t *testing.T) {
	for _, dir := range []layout.TextDirection{layout.LTR, layout.RTL} {
		var scratch layout.Scratch
		got := scratch.Flow(layout.Loose(layout.Sz(100, 100)), layout.FlowStyle{Axis: layout.Horizontal, Align: layout.AlignBaseline, Direction: dir}, make([]layout.Item, 3), func(i int, c layout.Constraints) layout.Measurement {
			return []layout.Measurement{
				{Size: layout.Sz(10, 20), Baseline: 15, HasBaseline: true},
				{Size: layout.Sz(20, 10), Baseline: 6, HasBaseline: true},
				{Size: layout.Sz(5, 18)},
			}[i]
		})
		if got.Size != layout.Sz(35, 23) || !got.HasBaseline || got.Baseline != 18 {
			t.Fatalf("baseline %+v", got)
		}
		for i, wantY := range []float64{3, 12, 0} {
			if got.Children[i].Origin.Y != wantY {
				t.Fatalf("child %d: %+v", i, got.Children[i])
			}
		}
		wantX := []float64{0, 10, 30}
		if dir == layout.RTL {
			wantX = []float64{25, 5, 0}
		}
		for i, x := range wantX {
			if got.Children[i].Origin.X != x {
				t.Fatalf("direction %s: %v", dir, got.Children)
			}
		}
	}
}

func TestAbsentAndZeroSizedChildrenHaveDifferentGaps(t *testing.T) {
	for _, absent := range []bool{true, false} {
		var scratch layout.Scratch
		got := scratch.Flow(layout.Loose(layout.Sz(100, 100)), layout.FlowStyle{Axis: layout.Horizontal, Gap: 5}, make([]layout.Item, 3), func(i int, c layout.Constraints) layout.Measurement {
			if i == 1 {
				return layout.Measurement{Absent: absent}
			}
			return layout.Measurement{Size: layout.Sz(10, 10)}
		})
		width, lastX := 30.0, 20.0
		if absent {
			width, lastX = 25, 15
		}
		if got.Size.W != width || got.Children[2].Origin.X != lastX {
			t.Fatalf("absent %v: %+v", absent, got)
		}
	}
}

func TestAbsentRigidChildFreesGapForFollowingRigidChildren(t *testing.T) {
	var scratch layout.Scratch
	var budgets []float64
	got := scratch.Flow(layout.Loose(layout.Sz(100, 40)), layout.FlowStyle{Axis: layout.Horizontal, Gap: 20}, make([]layout.Item, 3), func(i int, c layout.Constraints) layout.Measurement {
		budgets = append(budgets, c.MaxW)
		if i < 2 {
			return layout.Measurement{Absent: true}
		}
		return layout.Measurement{Size: c.Constrain(layout.Sz(100, 10))}
	})
	// Child 0 sees 100 - 40 = 60, is absent -> frees 20;
	// Child 1 sees 100 - 20 = 80, is absent -> frees 20;
	// Child 2 sees full 100 and is not squeezed.
	want := []float64{60, 80, 100}
	if !reflect.DeepEqual(budgets, want) || got.Size.W != 100 {
		t.Fatalf("budgets = %v (want %v), size = %+v", budgets, want, got.Size)
	}
}

func TestUnboundedFlowMeasuresFlexNaturally(t *testing.T) {
	var scratch layout.Scratch
	got := scratch.Flow(layout.Loose(layout.Sz(math.Inf(1), 100)), layout.FlowStyle{Axis: layout.Horizontal, Justify: layout.SpaceBetween, Align: layout.AlignStretch}, []layout.Item{{Weight: 1}, {}}, fixed(layout.Sz(10, 5), layout.Sz(20, 8)))
	if got.Size != layout.Sz(30, 100) || got.Children[1].Origin.X != 10 {
		t.Fatalf("unbounded %+v", got)
	}
}

func TestColumnStretchAndRTL(t *testing.T) {
	var scratch layout.Scratch
	got := scratch.Flow(layout.Loose(layout.Sz(100, 100)), layout.FlowStyle{Gap: 5, Align: layout.AlignStretch, Direction: layout.RTL}, make([]layout.Item, 2), fixed(layout.Sz(10, 10), layout.Sz(30, 20)))
	if got.Size != layout.Sz(100, 35) || got.Children[1] != (layout.Rect{Origin: layout.Pt(0, 15), Size: layout.Sz(100, 20)}) {
		t.Fatalf("column %+v", got)
	}
}

func TestStretchUnboundedCrossMeasuresSmallerChildrenAgain(t *testing.T) {
	var scratch layout.Scratch
	type call struct {
		i int
		c layout.Constraints
	}
	var calls []call
	measure := fixed(layout.Sz(10, 20), layout.Sz(30, 50), layout.Sz(20, 50), layout.Sz(5, 5))
	items := []layout.Item{{}, {}, {Weight: 1}, {}}
	got := scratch.Flow(layout.Loose(layout.Sz(100, math.Inf(1))), layout.FlowStyle{Axis: layout.Horizontal, Align: layout.AlignStretch}, items, func(i int, c layout.Constraints) layout.Measurement {
		calls = append(calls, call{i, c})
		if i == 3 {
			return layout.Measurement{Absent: true}
		}
		return measure(i, c)
	})
	if got.Size != layout.Sz(100, 50) {
		t.Fatalf("size %+v", got)
	}
	for i, h := range []float64{50, 50, 50} {
		if got.Children[i].Size.H != h {
			t.Fatalf("child %d: %+v", i, got.Children)
		}
	}
	// Only child 0 is measured again, with the main bounds it first had.
	if len(calls) != 5 {
		t.Fatalf("calls %+v", calls)
	}
	last := calls[4]
	if last.i != 0 || last.c != (layout.Constraints{MaxW: 100, MinH: 50, MaxH: 50, Hug: layout.AxisX}) {
		t.Fatalf("second measure %+v", last)
	}

	// A column grows its children to the widest, or to its own minimum.
	got = scratch.Flow(layout.Constraints{MinW: 40, MaxW: math.Inf(1), MaxH: 100}, layout.FlowStyle{Align: layout.AlignStretch}, make([]layout.Item, 2), fixed(layout.Sz(10, 10), layout.Sz(30, 10)))
	if got.Size != layout.Sz(40, 20) || got.Children[0].Size.W != 40 || got.Children[1].Size.W != 40 {
		t.Fatalf("column %+v", got)
	}
}

func TestJustification(t *testing.T) {
	for _, tc := range []struct {
		j           layout.Justify
		first, last float64
	}{
		{layout.JustifyStart, 0, 10}, {layout.JustifyCenter, 40, 50}, {layout.JustifyEnd, 80, 90},
		{layout.SpaceBetween, 0, 90}, {layout.SpaceAround, 20, 70}, {layout.SpaceEvenly, 80.0 / 3, 10 + 160.0/3},
	} {
		var scratch layout.Scratch
		got := scratch.Flow(layout.Tight(layout.Sz(100, 10)), layout.FlowStyle{Axis: layout.Horizontal, Justify: tc.j}, make([]layout.Item, 2), fixed(layout.Sz(10, 10), layout.Sz(10, 10)))
		if math.Abs(got.Children[0].Origin.X-tc.first) > 1e-9 || math.Abs(got.Children[1].Origin.X-tc.last) > 1e-9 {
			t.Fatalf("justify %d: %v", tc.j, got.Children)
		}
	}
}

func TestWrapAndGrid(t *testing.T) {
	var scratch layout.Scratch
	got := scratch.Wrap(layout.Loose(layout.Sz(65, 100)), layout.WrapStyle{Gap: 5, RunGap: 7, Align: layout.AlignEnd}, 3, fixed(layout.Sz(30, 10), layout.Sz(30, 20), layout.Sz(30, 8)))
	want := []layout.Rect{{Origin: layout.Pt(0, 10), Size: layout.Sz(30, 10)}, {Origin: layout.Pt(35, 0), Size: layout.Sz(30, 20)}, {Origin: layout.Pt(0, 27), Size: layout.Sz(30, 8)}}
	if got.Size != layout.Sz(65, 35) || !reflect.DeepEqual(got.Children, want) {
		t.Fatalf("wrap %+v", got)
	}
	grid := scratch.Grid(layout.Loose(layout.Sz(65, 100)), layout.GridStyle{Columns: 2, Gap: 5, RowGap: 7}, 3, fixed(layout.Sz(5, 10), layout.Sz(5, 20), layout.Sz(5, 8)))
	if grid.Size != layout.Sz(65, 35) || grid.Children[2].Origin != layout.Pt(0, 27) || grid.Children[0].Size.W != 30 || grid.CellWidth != 30 {
		t.Fatalf("grid %+v", grid)
	}
}

func TestUnboundedGridMeasuresTwice(t *testing.T) {
	var scratch layout.Scratch
	calls := 0
	measure := fixed(layout.Sz(10, 10), layout.Sz(30, 15))
	got := scratch.Grid(layout.Loose(layout.Sz(math.Inf(1), 100)), layout.GridStyle{Columns: 2, Gap: 5}, 2, func(i int, c layout.Constraints) layout.Measurement {
		calls++
		return measure(i, c)
	})
	if calls != 4 || got.Size != layout.Sz(65, 15) || got.Children[0].Size.W != 30 || got.CellWidth != 30 {
		t.Fatalf("grid calls %d: %+v", calls, got)
	}
}

func TestBoxConstraintsAndParentMinimum(t *testing.T) {
	for _, tc := range []struct {
		c                    layout.Constraints
		width, wantW, innerW float64
	}{
		{layout.Loose(layout.Sz(500, 100)), 300, 100, 80},
		{layout.Tight(layout.Sz(500, 100)), 300, 500, 480},
		{layout.Loose(layout.Sz(500, 100)), 0, 70, 80},
	} {
		got := layout.Box(tc.c, layout.BoxStyle{Width: tc.width, MaxWidth: 100, Padding: layout.EdgeInsets{Top: 10, Right: 10, Bottom: 10, Left: 10}}, func(_ int, c layout.Constraints) layout.Measurement {
			if c.MaxW != tc.innerW {
				t.Fatalf("inner %+v", c)
			}
			return layout.Measurement{Size: c.Constrain(layout.Sz(50, 20)), Baseline: 15, HasBaseline: true}
		})
		if got.Size.W != tc.wantW || got.Child.Origin != layout.Pt(10, 10) || got.Baseline != 25 {
			t.Fatalf("box %+v", got)
		}
	}
}

func TestAlignStackAndEmptyLayouts(t *testing.T) {
	var scratch layout.Scratch
	aligned := layout.Align(layout.Loose(layout.Sz(100, 50)), .5, 1, func(_ int, c layout.Constraints) layout.Measurement {
		return layout.Measurement{Size: layout.Sz(20, 10), Baseline: 7, HasBaseline: true}
	})
	if aligned.Child.Origin != layout.Pt(40, 40) || aligned.Baseline != 47 {
		t.Fatalf("align %+v", aligned)
	}
	got := scratch.Stack(layout.Loose(layout.Sz(100, math.Inf(1))), true, 2, fixed(layout.Sz(20, 10), layout.Sz(10, 30)))
	if got.Size != layout.Sz(100, 30) {
		t.Fatalf("stack %+v", got)
	}
	for _, run := range []func() layout.Result{
		func() layout.Result { return scratch.Flow(layout.Constraints{}, layout.FlowStyle{}, nil, nil) },
		func() layout.Result { return scratch.Wrap(layout.Constraints{}, layout.WrapStyle{}, 0, nil) },
		func() layout.Result { return scratch.Grid(layout.Constraints{}, layout.GridStyle{}, 0, nil).Result },
		func() layout.Result { return scratch.Stack(layout.Constraints{}, false, 0, nil) },
	} {
		got = run()
		if got.Size != (layout.Size{}) || len(got.Children) != 0 || got.HasBaseline {
			t.Fatalf("empty %+v", got)
		}
	}
}

func TestBoxWithoutChild(t *testing.T) {
	got := layout.Box(layout.Loose(layout.Sz(100, 100)), layout.BoxStyle{Width: 50, Height: 30}, nil)
	if got.Size != layout.Sz(50, 30) || got.HasChild || got.HasBaseline {
		t.Fatalf("empty box %+v", got)
	}
}

func BenchmarkFlow(b *testing.B) {
	var scratch layout.Scratch
	items := make([]layout.Item, 20)
	items[19].Weight = 1
	measure := func(_ int, c layout.Constraints) layout.Measurement {
		return layout.Measurement{Size: c.Constrain(layout.Sz(20, 10))}
	}
	c := layout.Loose(layout.Sz(1000, 100))
	style := layout.FlowStyle{Axis: layout.Horizontal, Gap: 5}
	scratch.Flow(c, style, items, measure)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		scratch.Flow(c, style, items, measure)
	}
}

// A shrinking child has the size it asks for while the flow has room, with
// the weighted children sharing what it leaves, and the rigid children
// keep theirs on both sides of it when it has not.
func TestShrinkingChildGivesWayToRigidOnes(t *testing.T) {
	var scratch layout.Scratch
	style := layout.FlowStyle{Axis: layout.Horizontal, Gap: 10}
	items := []layout.Item{{}, {Shrink: 1}, {Weight: 1}, {}}
	widths := func(sizes ...float64) layout.MeasureFunc {
		return func(i int, c layout.Constraints) layout.Measurement {
			return layout.Measurement{Size: c.Constrain(layout.Sz(sizes[i], 10))}
		}
	}
	xs := func(r layout.Result) []float64 {
		var out []float64
		for _, c := range r.Children {
			out = append(out, c.Origin.X, c.Size.W)
		}
		return out
	}

	got := scratch.Flow(layout.Loose(layout.Sz(300, 40)), style, items, widths(20, 100, 0, 50))
	// 300 - 3 gaps - 20 - 50 = 200 left: 100 asked for, 100 to the weight.
	if want := []float64{0, 20, 30, 100, 140, 100, 250, 50}; !reflect.DeepEqual(xs(got), want) {
		t.Fatalf("with room: %v, want %v", xs(got), want)
	}
	got = scratch.Flow(layout.Loose(layout.Sz(300, 40)), style, items, widths(20, 900, 0, 50))
	// The shrinking child has the 200 the rigid ones left, the weight none.
	if want := []float64{0, 20, 30, 200, 240, 0, 250, 50}; !reflect.DeepEqual(xs(got), want) {
		t.Fatalf("without room: %v, want %v", xs(got), want)
	}
}

// Several shrinking children give up the excess in proportion to what each
// asked for times its Shrink, and an absent one takes its gap with it.
// A child with a least size of its own gives what it can, and the others
// make up the rest.
func TestShrinkingChildWithALeastSize(t *testing.T) {
	var scratch layout.Scratch
	least := []float64{60, 0}
	got := scratch.Flow(layout.Loose(layout.Sz(100, 40)), layout.FlowStyle{Axis: layout.Horizontal},
		[]layout.Item{{Shrink: 1}, {Shrink: 1}}, func(i int, c layout.Constraints) layout.Measurement {
			return layout.Measurement{Size: layout.Sz(max(min(80, c.MaxW), least[i]), 10)}
		})
	if w := []float64{got.Children[0].Size.W, got.Children[1].Size.W}; w[0] != 60 || w[1] != 40 {
		t.Fatalf("widths %v, want 60, the first one's least, and 40", w)
	}
}

func TestShrinkingChildrenShareTheExcess(t *testing.T) {
	var scratch layout.Scratch
	style := layout.FlowStyle{Axis: layout.Horizontal}
	sized := func(sizes ...float64) layout.MeasureFunc {
		return func(i int, c layout.Constraints) layout.Measurement {
			if sizes[i] < 0 {
				return layout.Measurement{Absent: true}
			}
			return layout.Measurement{Size: c.Constrain(layout.Sz(sizes[i], 10))}
		}
	}
	for _, tc := range []struct {
		name  string
		gap   float64
		items []layout.Item
		ask   []float64
		want  []float64
	}{
		{"by size", 0, []layout.Item{{Shrink: 1}, {Shrink: 1}}, []float64{120, 180}, []float64{80, 120}},
		{"by weight", 0, []layout.Item{{Shrink: 3}, {Shrink: 1}}, []float64{150, 150}, []float64{75, 125}},
		{"asked of what is left", 0, []layout.Item{{Shrink: 1}, {Shrink: 1}}, []float64{900, 900}, []float64{100, 100}},
		{"fits", 0, []layout.Item{{Shrink: 1}, {Shrink: 1}}, []float64{50, 100}, []float64{50, 100}},
		// One that gives all it has leaves the rest of its part to the others.
		{"gives all", 0, []layout.Item{{Shrink: 100}, {Shrink: 1}, {Shrink: 1}}, []float64{20, 200, 200}, []float64{0, 100, 100}},
		{"absent", 20, []layout.Item{{Shrink: 1}, {Shrink: 1}, {}}, []float64{-1, 500, 60}, []float64{0, 120, 60}},
		{"absent after", 20, []layout.Item{{Shrink: 1}, {Shrink: 1}, {}}, []float64{500, -1, 60}, []float64{120, 0, 60}},
		// A Shrink that is no number to share by is none.
		{"infinite", 0, []layout.Item{{Shrink: math.Inf(1)}, {Shrink: 1}}, []float64{150, 150}, []float64{150, 50}},
	} {
		got := scratch.Flow(layout.Loose(layout.Sz(200, 40)), layout.FlowStyle{Axis: style.Axis, Gap: tc.gap}, tc.items, sized(tc.ask...))
		var w []float64
		for _, c := range got.Children {
			w = append(w, c.Size.W)
		}
		if !reflect.DeepEqual(w, tc.want) {
			t.Errorf("%s: widths %v, want %v", tc.name, w, tc.want)
		}
	}
	// On an unbounded axis there is nothing to give way to.
	got := scratch.Flow(layout.Loose(layout.Sz(math.Inf(1), 40)), style, []layout.Item{{Shrink: 1}, {}}, sized(500, 60))
	if got.Size.W != 560 {
		t.Errorf("unbounded: %v wide, want 560", got.Size.W)
	}
}

func TestStackWithPositionedAndFallback(t *testing.T) {
	var scratch layout.Scratch
	var seen []layout.Constraints
	got := scratch.StackWith(layout.Loose(layout.Sz(800, 600)), false, []bool{false, true}, 2, func(i int, c layout.Constraints) layout.Measurement {
		seen = append(seen, c)
		if i == 0 {
			return layout.Measurement{Size: c.Constrain(layout.Sz(240, 80))}
		}
		return layout.Measurement{Size: c.Constrain(layout.Sz(800, 600))}
	})
	if got.Size != layout.Sz(240, 80) || seen[1] != layout.Tight(layout.Sz(240, 80)) {
		t.Fatalf("StackWith = %+v, positioned constraints = %+v", got, seen)
	}

	// Fallback when every non-absent child is positioned.
	fallback := scratch.StackWith(layout.Loose(layout.Sz(800, 600)), false, []bool{false, true}, 2, func(i int, c layout.Constraints) layout.Measurement {
		if i == 0 {
			return layout.Measurement{Absent: true}
		}
		return layout.Measurement{Size: c.Constrain(layout.Sz(90, 45))}
	})
	if fallback.Size != layout.Sz(90, 45) {
		t.Fatalf("fallback StackWith = %+v, want {90 45}", fallback)
	}
}

func TestAlignWithPerAxisShrink(t *testing.T) {
	measure := func(_ int, c layout.Constraints) layout.Measurement {
		return layout.Measurement{Size: c.Constrain(layout.Sz(30, 20))}
	}
	c := layout.Loose(layout.Sz(100, 80))
	gotH := layout.AlignWith(c, layout.AlignStyle{X: 1, Y: 0.5, ShrinkHeight: true}, measure)
	if gotH.Size != layout.Sz(100, 20) || gotH.Child.Origin != layout.Pt(70, 0) {
		t.Fatalf("ShrinkHeight = %+v", gotH)
	}
	gotW := layout.AlignWith(c, layout.AlignStyle{X: 0.5, Y: 1, ShrinkWidth: true}, measure)
	if gotW.Size != layout.Sz(30, 80) || gotW.Child.Origin != layout.Pt(0, 60) {
		t.Fatalf("ShrinkWidth = %+v", gotW)
	}
	gotBoth := layout.AlignWith(c, layout.AlignStyle{X: 1, Y: 1, ShrinkWidth: true, ShrinkHeight: true}, measure)
	if gotBoth.Size != layout.Sz(30, 20) || gotBoth.Child.Origin != layout.Pt(0, 0) {
		t.Fatalf("Shrink both = %+v", gotBoth)
	}
}

// BUG-15: When a shrinking child hits >=1 share and its min equals asked
// (spent == 0), shrink must still recompute scaled so remaining shrinkers fit.
func TestShrinkZeroSpentRecomputesScaled(t *testing.T) {
	var scratch layout.Scratch
	mins := []float64{50, 0, 0}
	asked := []float64{50, 80, 80}
	items := []layout.Item{{Shrink: 100}, {Shrink: 1}, {Shrink: 1}}
	got := scratch.Flow(layout.Loose(layout.Sz(100, 40)), layout.FlowStyle{Axis: layout.Horizontal}, items, func(i int, c layout.Constraints) layout.Measurement {
		w := max(min(asked[i], c.MaxW), mins[i])
		return layout.Measurement{Size: layout.Sz(w, 10)}
	})
	if math.Abs(got.Size.W-100) > 1e-6 {
		t.Fatalf("container width = %v, want 100 (children=%+v)", got.Size.W, got.Children)
	}
	wantW := []float64{50, 25, 25}
	for i, w := range wantW {
		if math.Abs(got.Children[i].Size.W-w) > 1e-6 {
			t.Fatalf("child %d width = %v, want %v (children=%+v)", i, got.Children[i].Size.W, w, got.Children)
		}
	}
}

// BUG-17: Leading Absent children in Wrap must not insert a phantom RunGap
// before a wide child on line 0.
func TestWrapLeadingAbsentNoPhantomRunGap(t *testing.T) {
	var scratch layout.Scratch
	got := scratch.Wrap(layout.Loose(layout.Sz(100, 200)), layout.WrapStyle{Gap: 5, RunGap: 20}, 2, func(i int, _ layout.Constraints) layout.Measurement {
		if i == 0 {
			return layout.Measurement{Absent: true}
		}
		return layout.Measurement{Size: layout.Sz(150, 30)}
	})
	if got.Children[1].Origin != layout.Pt(0, 0) || got.Size.H != 30 {
		t.Fatalf("Wrap with leading Absent: size=%+v child1=%+v, want H=30 at (0,0)", got.Size, got.Children[1])
	}
	allAbsent := scratch.Wrap(layout.Loose(layout.Sz(100, 200)), layout.WrapStyle{Gap: 5, RunGap: 20}, 2, func(_ int, _ layout.Constraints) layout.Measurement {
		return layout.Measurement{Absent: true}
	})
	if allAbsent.Size != (layout.Size{}) {
		t.Fatalf("Wrap all Absent size = %+v, want zero", allAbsent.Size)
	}
}

// BUG-18: layout.Box must clamp to MaxWidth/MaxHeight when Width/Height is
// unset and padding exceeds the cap (while parent minimums still win).
func TestBoxMaxClampsPaddingOverflow(t *testing.T) {
	pad := layout.EdgeInsets{Top: 20, Right: 20, Bottom: 20, Left: 20}
	got := layout.Box(layout.Loose(layout.Sz(200, 200)), layout.BoxStyle{
		Padding:   pad,
		MaxWidth:  30,
		MaxHeight: 25,
	}, func(_ int, c layout.Constraints) layout.Measurement {
		return layout.Measurement{Size: c.Constrain(layout.Sz(10, 10))}
	})
	if got.Size != layout.Sz(30, 25) {
		t.Fatalf("Box with padding > MaxWidth/MaxHeight = %+v, want 30x25", got.Size)
	}
	empty := layout.Box(layout.Loose(layout.Sz(200, 200)), layout.BoxStyle{
		Padding:   pad,
		MaxWidth:  30,
		MaxHeight: 25,
	}, nil)
	if empty.Size != layout.Sz(30, 25) {
		t.Fatalf("empty Box with padding > Max = %+v, want 30x25", empty.Size)
	}
	parentMin := layout.Box(layout.Constraints{MinW: 50, MaxW: 200, MinH: 45, MaxH: 200}, layout.BoxStyle{
		Padding:   pad,
		MaxWidth:  30,
		MaxHeight: 25,
	}, nil)
	if parentMin.Size != layout.Sz(50, 45) {
		t.Fatalf("Box parent min must win: got %+v, want 50x45", parentMin.Size)
	}
}

// BUG-23: Wrap and Grid sanitize NaN, ±Inf, and negative gaps/bounds.
func TestWrapAndGridSanitizeNonFiniteAndNegativeGaps(t *testing.T) {
	var scratch layout.Scratch
	nan, posInf, negInf := math.NaN(), math.Inf(1), math.Inf(-1)

	// 1-column Grid with Gap: +Inf previously evaluated +Inf * 0 = NaN.
	g := scratch.Grid(layout.Loose(layout.Sz(100, 100)), layout.GridStyle{Columns: 1, Gap: posInf, RowGap: nan}, 2, fixed(layout.Sz(20, 10), layout.Sz(20, 10)))
	if math.IsNaN(g.CellWidth) || math.IsInf(g.CellWidth, 0) || g.CellWidth != 100 || g.Size != layout.Sz(100, 20) {
		t.Fatalf("1-col Grid with +Inf gap: %+v", g)
	}

	// Negative gaps clamp to 0 (no overlapping cells).
	gNeg := scratch.Grid(layout.Loose(layout.Sz(100, 100)), layout.GridStyle{Columns: 2, Gap: -10, RowGap: -5}, 4, fixed(layout.Sz(10, 10), layout.Sz(10, 10), layout.Sz(10, 10), layout.Sz(10, 10)))
	if gNeg.CellWidth != 50 || gNeg.Children[1].Origin.X != 50 || gNeg.Children[2].Origin.Y != 10 {
		t.Fatalf("negative gap Grid: %+v", gNeg)
	}

	// Wrap with NaN/Inf/negative gaps and NaN MaxW produces finite geometry.
	for _, bad := range []float64{nan, posInf, negInf, -8} {
		w := scratch.Wrap(layout.Loose(layout.Sz(100, 100)), layout.WrapStyle{Gap: bad, RunGap: bad}, 3, fixed(layout.Sz(60, 10), layout.Sz(60, 10), layout.Sz(20, 10)))
		if math.IsNaN(w.Size.W) || math.IsNaN(w.Size.H) || w.Children[1].Origin.X < 0 || w.Children[1].Origin.Y != 10 {
			t.Fatalf("Wrap bad gap %v: %+v", bad, w)
		}
	}
}

// BUG-24: AlignBaseline sanitizes NaN/±Inf child baselines and heights.
func TestFlowBaselineSanitizesNonFinite(t *testing.T) {
	var scratch layout.Scratch
	badMeasurements := []layout.Measurement{
		{Size: layout.Sz(20, 20), Baseline: math.NaN(), HasBaseline: true},
		{Size: layout.Sz(20, 20), Baseline: math.Inf(1), HasBaseline: true},
		{Size: layout.Sz(20, 20), Baseline: math.Inf(-1), HasBaseline: true},
		{Size: layout.Sz(20, math.NaN()), HasBaseline: false},
		{Size: layout.Sz(20, 16), Baseline: 12, HasBaseline: true},
	}
	res := scratch.Flow(layout.Loose(layout.Sz(200, 100)), layout.FlowStyle{Axis: layout.Horizontal, Align: layout.AlignBaseline}, make([]layout.Item, len(badMeasurements)), func(i int, _ layout.Constraints) layout.Measurement {
		return badMeasurements[i]
	})
	if math.IsNaN(res.Size.W) || math.IsNaN(res.Size.H) || math.IsInf(res.Size.W, 0) || math.IsInf(res.Size.H, 0) {
		t.Fatalf("non-finite Flow size under AlignBaseline: %+v", res.Size)
	}
	if res.HasBaseline && (math.IsNaN(res.Baseline) || math.IsInf(res.Baseline, 0)) {
		t.Fatalf("non-finite Flow baseline: %v", res.Baseline)
	}
	for i, ch := range res.Children {
		if math.IsNaN(ch.Origin.X) || math.IsNaN(ch.Origin.Y) || math.IsInf(ch.Origin.X, 0) || math.IsInf(ch.Origin.Y, 0) {
			t.Fatalf("child %d poisoned with non-finite origin: %+v", i, ch)
		}
	}
}
