package layout_test

import (
	"math"
	"testing"

	"github.com/ironpark/ggui/layout"
)

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func assertFiniteResult(t *testing.T, name string, r layout.Result) {
	t.Helper()
	if !isFinite(r.Size.W) || !isFinite(r.Size.H) || r.Size.W < 0 || r.Size.H < 0 {
		t.Fatalf("%s: non-finite or negative Size: %+v", name, r.Size)
	}
	for i, ch := range r.Children {
		if !isFinite(ch.Origin.X) || !isFinite(ch.Origin.Y) || !isFinite(ch.Size.W) || !isFinite(ch.Size.H) || ch.Size.W < 0 || ch.Size.H < 0 {
			t.Fatalf("%s: child %d has invalid rect: %+v", name, i, ch)
		}
	}
}

func TestFlowStretchCrossHugInColumn(t *testing.T) {
	// Simulates Column(Row(50x50, 50x20).Stretch(), foot(100x30)) @ Tight(400, 400).
	// Column measures Row with Hug: AxisY, MaxH: 400. Row must hug its tallest
	// child (50) and stretch the shorter child (20 -> 50), NOT inflate to 400.
	var colScratch, rowScratch layout.Scratch
	var rowResult layout.Result

	colRes := colScratch.Flow(
		layout.Tight(layout.Sz(400, 400)),
		layout.FlowStyle{Axis: layout.Vertical},
		make([]layout.Item, 2),
		func(i int, c layout.Constraints) layout.Measurement {
			if i == 0 {
				rowResult = rowScratch.Flow(
					c,
					layout.FlowStyle{Axis: layout.Horizontal, Align: layout.AlignStretch},
					make([]layout.Item, 2),
					fixed(layout.Sz(50, 50), layout.Sz(50, 20)),
				)
				return layout.Measurement{Size: rowResult.Size}
			}
			return layout.Measurement{Size: c.Constrain(layout.Sz(100, 30))}
		},
	)

	if rowResult.Size != layout.Sz(100, 50) {
		t.Fatalf("Row.Stretch() inside Column size = %+v, want 100x50", rowResult.Size)
	}
	if rowResult.Children[0].Size != layout.Sz(50, 50) || rowResult.Children[1].Size != layout.Sz(50, 50) {
		t.Fatalf("Row.Stretch() children = %+v, want both 50x50", rowResult.Children)
	}
	if colRes.Children[1].Origin != layout.Pt(0, 50) || colRes.Children[1].Size != layout.Sz(100, 30) {
		t.Fatalf("footer rect = %+v, want origin (0,50) size 100x30", colRes.Children[1])
	}
}

func TestFlowStretchCrossHugInPopup(t *testing.T) {
	// Simulates Popup(anchor, Row(50x50, 50x20).Stretch()) @ Loose(300, 600).Hugging(AxisBoth).
	var scratch layout.Scratch
	res := scratch.Flow(
		layout.Loose(layout.Sz(300, 600)).Hugging(layout.AxisBoth),
		layout.FlowStyle{Axis: layout.Horizontal, Align: layout.AlignStretch},
		make([]layout.Item, 2),
		fixed(layout.Sz(50, 50), layout.Sz(50, 20)),
	)
	if res.Size != layout.Sz(100, 50) {
		t.Fatalf("Popup Row.Stretch() size = %+v, want 100x50", res.Size)
	}
	if res.Children[0].Size != layout.Sz(50, 50) || res.Children[1].Size != layout.Sz(50, 50) {
		t.Fatalf("Popup Row.Stretch() children = %+v, want both 50x50", res.Children)
	}

	// Column.Stretch() with Hugging(AxisX) stretches children to widest sibling, not MaxW.
	colRes := scratch.Flow(
		layout.Loose(layout.Sz(300, 600)).Hugging(layout.AxisX),
		layout.FlowStyle{Axis: layout.Vertical, Align: layout.AlignStretch},
		make([]layout.Item, 2),
		fixed(layout.Sz(40, 20), layout.Sz(90, 25)),
	)
	if colRes.Size != layout.Sz(90, 45) {
		t.Fatalf("Column.Stretch() with Hug AxisX size = %+v, want 90x45", colRes.Size)
	}
	if colRes.Children[0].Size != layout.Sz(90, 20) || colRes.Children[1].Size != layout.Sz(90, 25) {
		t.Fatalf("Column.Stretch() children = %+v, want widths 90", colRes.Children)
	}

	// MinH floor is respected under AlignStretch + Hugging(AxisY).
	floorRes := scratch.Flow(
		layout.Constraints{MaxW: 300, MinH: 80, MaxH: 600, Hug: layout.AxisY},
		layout.FlowStyle{Axis: layout.Horizontal, Align: layout.AlignStretch},
		make([]layout.Item, 2),
		fixed(layout.Sz(50, 50), layout.Sz(50, 20)),
	)
	if floorRes.Size != layout.Sz(100, 80) {
		t.Fatalf("Row.Stretch() with MinH=80 Hug AxisY size = %+v, want 100x80", floorRes.Size)
	}
	if floorRes.Children[0].Size.H != 80 || floorRes.Children[1].Size.H != 80 {
		t.Fatalf("Row.Stretch() children heights = (%v, %v), want (80, 80)", floorRes.Children[0].Size.H, floorRes.Children[1].Size.H)
	}

	// Non-hugging Row.Stretch() still stretches to bounded crossMax.
	nonHug := scratch.Flow(
		layout.Loose(layout.Sz(100, 60)),
		layout.FlowStyle{Axis: layout.Horizontal, Align: layout.AlignStretch},
		make([]layout.Item, 1),
		fixed(layout.Sz(10, 10)),
	)
	if nonHug.Size != layout.Sz(10, 60) || nonHug.Children[0].Size != layout.Sz(10, 60) {
		t.Fatalf("non-hugging Row.Stretch() = %+v, want 10x60", nonHug)
	}
}

func TestFlowStretchCrossHugPreservesTightFlexSecondPass(t *testing.T) {
	// Row(rigid(50x50), Expanded(child(50x20))).Stretch() with MaxW=200, Hug: AxisY.
	// Child 1 is re-measured to height 50 while keeping its tight width 150 and no main-axis Hug.
	var scratch layout.Scratch
	var secondPassC layout.Constraints
	calls := 0
	res := scratch.Flow(
		layout.Loose(layout.Sz(200, 400)).Hugging(layout.AxisY),
		layout.FlowStyle{Axis: layout.Horizontal, Align: layout.AlignStretch},
		[]layout.Item{{}, {Weight: 1}},
		func(i int, c layout.Constraints) layout.Measurement {
			if i == 0 {
				return layout.Measurement{Size: c.Constrain(layout.Sz(50, 50))}
			}
			calls++
			secondPassC = c
			return layout.Measurement{Size: c.Constrain(layout.Sz(50, 20))}
		},
	)
	if res.Size != layout.Sz(200, 50) {
		t.Fatalf("size = %+v, want 200x50", res.Size)
	}
	if calls != 2 {
		t.Fatalf("expanded child measured %d times, want 2", calls)
	}
	wantC := layout.Constraints{MinW: 150, MaxW: 150, MinH: 50, MaxH: 50, Hug: layout.AxisNone}
	if secondPassC != wantC {
		t.Fatalf("second pass constraints = %+v, want %+v", secondPassC, wantC)
	}
}

func TestFlowMainHugWithExpandedAndJustify(t *testing.T) {
	var scratch layout.Scratch

	// 1) Popup-style Hugging(AxisBoth): Column(a(80x30), Expanded(b(60x40))) hugs naturally.
	var expandedC layout.Constraints
	hugRes := scratch.Flow(
		layout.Loose(layout.Sz(300, 600)).Hugging(layout.AxisBoth),
		layout.FlowStyle{Axis: layout.Vertical, Gap: 10},
		[]layout.Item{{}, {Weight: 1}},
		func(i int, c layout.Constraints) layout.Measurement {
			if i == 0 {
				return layout.Measurement{Size: c.Constrain(layout.Sz(80, 30))}
			}
			expandedC = c
			return layout.Measurement{Size: c.Constrain(layout.Sz(60, 40))}
		},
	)
	if hugRes.Size != layout.Sz(80, 80) {
		t.Fatalf("hugging Column(a, Expanded(b)) size = %+v, want 80x80", hugRes.Size)
	}
	if expandedC.MinH != 0 || expandedC.MaxH != 560 || expandedC.Hug != layout.AxisBoth {
		t.Fatalf("Expanded under Hug received %+v, want MinH=0 MaxH=560 Hug=AxisBoth", expandedC)
	}
	if hugRes.Children[1] != (layout.Rect{Origin: layout.Pt(0, 40), Size: layout.Sz(60, 40)}) {
		t.Fatalf("Expanded child rect = %+v, want (0,40) 60x40", hugRes.Children[1])
	}

	// 2) Tall Expanded child between rigid header and footer under Hug:
	// header and footer keep their natural space and Expanded caps to remaining space.
	capped := scratch.Flow(
		layout.Loose(layout.Sz(300, 600)).Hugging(layout.AxisBoth),
		layout.FlowStyle{Axis: layout.Vertical},
		[]layout.Item{{}, {Weight: 1}, {}},
		fixed(layout.Sz(100, 30), layout.Sz(100, 1000), layout.Sz(100, 30)),
	)
	if capped.Size != layout.Sz(100, 600) {
		t.Fatalf("capped Column size = %+v, want 100x600", capped.Size)
	}
	if capped.Children[1].Size.H != 540 || capped.Children[2].Size.H != 30 || capped.Children[2].Origin.Y != 570 {
		t.Fatalf("capped children = %+v, want header=30 body=540 footer=30@570", capped.Children)
	}

	// 3) Non-hugging Tight(400, 400): Column(a(80x30), Expanded(b(60x40))) still expands b to fill.
	tightRes := scratch.Flow(
		layout.Tight(layout.Sz(400, 400)),
		layout.FlowStyle{Axis: layout.Vertical},
		[]layout.Item{{}, {Weight: 1}},
		fixed(layout.Sz(80, 30), layout.Sz(60, 40)),
	)
	if tightRes.Size != layout.Sz(400, 400) {
		t.Fatalf("Tight Column(a, Expanded(b)) size = %+v, want 400x400", tightRes.Size)
	}
	if tightRes.Children[1] != (layout.Rect{Origin: layout.Pt(0, 30), Size: layout.Sz(60, 370)}) {
		t.Fatalf("Tight Expanded child rect = %+v, want (0,30) 60x370", tightRes.Children[1])
	}

	// 4) Justify != JustifyStart under Hugging(AxisY) does not inflate to MaxH.
	justifyHug := scratch.Flow(
		layout.Loose(layout.Sz(300, 600)).Hugging(layout.AxisY),
		layout.FlowStyle{Axis: layout.Vertical, Justify: layout.SpaceBetween},
		make([]layout.Item, 2),
		fixed(layout.Sz(80, 30), layout.Sz(60, 40)),
	)
	if justifyHug.Size != layout.Sz(80, 70) {
		t.Fatalf("hugging SpaceBetween size = %+v, want 80x70", justifyHug.Size)
	}

	// Without Hug, SpaceBetween still fills bounded mainMax.
	justifyFill := scratch.Flow(
		layout.Loose(layout.Sz(300, 600)),
		layout.FlowStyle{Axis: layout.Vertical, Justify: layout.SpaceBetween},
		make([]layout.Item, 2),
		fixed(layout.Sz(80, 30), layout.Sz(60, 40)),
	)
	if justifyFill.Size != layout.Sz(80, 600) || justifyFill.Children[1].Origin.Y != 560 {
		t.Fatalf("non-hugging SpaceBetween = %+v, want 80x600 with child 1 at y=560", justifyFill)
	}
}

func TestFlowSanitizesNonFiniteInputs(t *testing.T) {
	nan := math.NaN()
	posInf := math.Inf(1)
	negInf := math.Inf(-1)

	cases := []struct {
		name  string
		c     layout.Constraints
		style layout.FlowStyle
		items []layout.Item
		sizes []layout.Size
	}{
		{
			name:  "Gap NaN",
			c:     layout.Loose(layout.Sz(200, 100)),
			style: layout.FlowStyle{Axis: layout.Horizontal, Gap: nan},
			items: make([]layout.Item, 2),
			sizes: []layout.Size{layout.Sz(30, 20), layout.Sz(40, 20)},
		},
		{
			name:  "Gap +Inf",
			c:     layout.Loose(layout.Sz(200, 100)),
			style: layout.FlowStyle{Axis: layout.Horizontal, Gap: posInf},
			items: make([]layout.Item, 2),
			sizes: []layout.Size{layout.Sz(30, 20), layout.Sz(40, 20)},
		},
		{
			name:  "Gap -Inf and negative",
			c:     layout.Loose(layout.Sz(200, 100)),
			style: layout.FlowStyle{Axis: layout.Horizontal, Gap: negInf},
			items: make([]layout.Item, 2),
			sizes: []layout.Size{layout.Sz(30, 20), layout.Sz(40, 20)},
		},
		{
			name:  "Weight +Inf",
			c:     layout.Loose(layout.Sz(200, 100)),
			style: layout.FlowStyle{Axis: layout.Horizontal},
			items: []layout.Item{{Weight: posInf}, {Weight: 1}},
			sizes: []layout.Size{layout.Sz(30, 20), layout.Sz(40, 20)},
		},
		{
			name:  "Weight NaN",
			c:     layout.Loose(layout.Sz(200, 100)),
			style: layout.FlowStyle{Axis: layout.Horizontal},
			items: []layout.Item{{Weight: nan}, {Weight: 1}},
			sizes: []layout.Size{layout.Sz(30, 20), layout.Sz(40, 20)},
		},
		{
			name:  "Weight overflow sum",
			c:     layout.Loose(layout.Sz(200, 100)),
			style: layout.FlowStyle{Axis: layout.Horizontal},
			items: []layout.Item{{Weight: math.MaxFloat64}, {Weight: math.MaxFloat64}},
			sizes: []layout.Size{layout.Sz(30, 20), layout.Sz(40, 20)},
		},
		{
			name:  "Shrink NaN",
			c:     layout.Loose(layout.Sz(100, 100)),
			style: layout.FlowStyle{Axis: layout.Horizontal},
			items: []layout.Item{{Shrink: nan}, {Shrink: 1}},
			sizes: []layout.Size{layout.Sz(80, 20), layout.Sz(80, 20)},
		},
		{
			name:  "Shrink -Inf and negative",
			c:     layout.Loose(layout.Sz(100, 100)),
			style: layout.FlowStyle{Axis: layout.Horizontal},
			items: []layout.Item{{Shrink: negInf}, {Shrink: -5}, {Shrink: 1}},
			sizes: []layout.Size{layout.Sz(40, 20), layout.Sz(40, 20), layout.Sz(80, 20)},
		},
		{
			name:  "Combined non-finite with Stretch and SpaceEvenly",
			c:     layout.Loose(layout.Sz(200, 100)).Hugging(layout.AxisY),
			style: layout.FlowStyle{Axis: layout.Horizontal, Gap: nan, Align: layout.AlignStretch, Justify: layout.SpaceEvenly},
			items: []layout.Item{{Weight: nan, Shrink: nan}, {Weight: posInf}, {Shrink: posInf}, {Weight: 1}},
			sizes: []layout.Size{layout.Sz(30, 20), layout.Sz(40, 50), layout.Sz(20, 10), layout.Sz(25, 15)},
		},
	}

	var scratch layout.Scratch
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := scratch.Flow(tc.c, tc.style, tc.items, fixed(tc.sizes...))
			assertFiniteResult(t, tc.name, res)
		})
	}

	// Verify Gap: NaN and Gap: +Inf clamp to 0 (children placed adjacent with no gap).
	for _, badGap := range []float64{nan, posInf, negInf, -10} {
		res := scratch.Flow(
			layout.Loose(layout.Sz(200, 100)),
			layout.FlowStyle{Axis: layout.Horizontal, Gap: badGap},
			make([]layout.Item, 2),
			fixed(layout.Sz(30, 20), layout.Sz(40, 20)),
		)
		if res.Size != layout.Sz(70, 20) || res.Children[1].Origin.X != 30 {
			t.Fatalf("badGap=%v: got size=%+v child1=%+v, want 70x20 with child1 at x=30", badGap, res.Size, res.Children[1])
		}
	}
}
