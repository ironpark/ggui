package layout

import (
	"math"
	"testing"
)

func TestConstraintsHugAndExpand(t *testing.T) {
	t.Parallel()

	c := Loose(Size{W: 400, H: 600})
	if got := c.Expand(Size{W: 100, H: 40}); got != (Size{W: 400, H: 600}) {
		t.Fatalf("non-hug Expand = %v, want {400 600}", got)
	}
	if got := c.Hugging(AxisY).Expand(Size{W: 100, H: 40}); got != (Size{W: 400, H: 40}) {
		t.Fatalf("Hug(AxisY) Expand = %v, want {400 40}", got)
	}
	if got := c.Hugging(AxisX).Expand(Size{W: 100, H: 40}); got != (Size{W: 100, H: 600}) {
		t.Fatalf("Hug(AxisX) Expand = %v, want {100 600}", got)
	}
	if got := c.Hugging(AxisBoth).Expand(Size{W: 100, H: 40}); got != (Size{W: 100, H: 40}) {
		t.Fatalf("Hug(AxisBoth) Expand = %v, want {100 40}", got)
	}
	if got := c.Hugging(AxisBoth).Expanding(AxisY).Expand(Size{W: 100, H: 40}); got != (Size{W: 100, H: 600}) {
		t.Fatalf("Expanding(AxisY) Expand = %v, want {100 600}", got)
	}
	// Tight minimums still win over Hug.
	if got := Tight(Size{W: 200, H: 80}).Hugging(AxisBoth).Expand(Size{W: 50, H: 20}); got != (Size{W: 200, H: 80}) {
		t.Fatalf("Tight+Hug Expand = %v, want {200 80}", got)
	}
	// Loosen preserves Hug.
	if lo := Tight(Size{W: 200, H: 80}).Hugging(AxisY).Loosen(); lo.Hug != AxisY || lo.MinW != 0 || lo.MinH != 0 {
		t.Fatalf("Loosen lost Hug: %+v", lo)
	}
}

func TestFlowPassesMainAxisHugToRigidAndExpandingToExpanded(t *testing.T) {
	t.Parallel()

	var sc Scratch
	// Column(Center(header 100x30), body 100x50) in 400x600:
	// header must hug vertically (height=30, width=400) so body is NOT crushed!
	res := sc.Flow(Tight(Size{W: 400, H: 600}), FlowStyle{Axis: Vertical}, []Item{{}, {}}, func(i int, c Constraints) Measurement {
		if i == 0 {
			r := Align(c, 0.5, 0.5, func(_ int, inner Constraints) Measurement {
				return Measurement{Size: inner.Constrain(Size{W: 100, H: 30})}
			})
			return Measurement{Size: r.Size}
		}
		return Measurement{Size: c.Constrain(Size{W: 100, H: 50})}
	})
	if res.Children[0].Size != (Size{W: 400, H: 30}) {
		t.Fatalf("Column Center header = %v, want {400 30}", res.Children[0].Size)
	}
	if res.Children[1].Origin.Y != 30 || res.Children[1].Size != (Size{W: 100, H: 50}) {
		t.Fatalf("Column body = %+v, want origin Y=30 size {100 50}", res.Children[1])
	}

	// Column(Expanded(Center(empty 80x20))) in 400x600:
	// Expanded clears AxisY hug, so Center fills full 400x600!
	res2 := sc.Flow(Tight(Size{W: 400, H: 600}), FlowStyle{Axis: Vertical}, []Item{{Weight: 1}}, func(_ int, c Constraints) Measurement {
		r := Align(c, 0.5, 0.5, func(_ int, inner Constraints) Measurement {
			return Measurement{Size: inner.Constrain(Size{W: 80, H: 20})}
		})
		return Measurement{Size: r.Size}
	})
	if res2.Children[0].Size != (Size{W: 400, H: 600}) {
		t.Fatalf("Expanded Center = %v, want {400 600}", res2.Children[0].Size)
	}
}

func TestLengthAutoVsPxZeroAndTwoLayerLimits(t *testing.T) {
	t.Parallel()

	if !Auto.IsAuto() || Auto.IsSet() {
		t.Fatal("Auto must report IsAuto=true, IsSet=false")
	}
	zero := Px(0)
	if zero.IsAuto() || !zero.IsSet() || zero.Value() != 0 {
		t.Fatalf("Px(0) = %+v, want set 0", zero)
	}
	if Px(-10).Value() != 0 || Px(math.NaN()).Value() != 0 {
		t.Fatal("Px must clamp negative and NaN to 0")
	}

	// Explicit Px(0) width collapses box to 0 even when child wants 100.
	res0 := BoxWithLimits(Loose(Size{W: 300, H: 200}), EdgeInsets{}, Limits{Width: Px(0)}, func(_ int, c Constraints) Measurement {
		return Measurement{Size: c.Constrain(Size{W: 100, H: 40})}
	})
	if res0.RenderSize != (Size{W: 0, H: 40}) || res0.Size != (Size{W: 0, H: 40}) {
		t.Fatalf("Px(0) width box = slot %v render %v, want {0 40}", res0.Size, res0.RenderSize)
	}

	// Two-layer invariant: Column.Stretch() gives Tight width=1200 to Box.MaxWidth(640).
	// Slot size satisfies parent MinW=1200, while RenderSize honors MaxWidth=640!
	resStretch1200 := BoxWithLimits(
		Constraints{MinW: 1200, MaxW: 1200, MinH: 0, MaxH: 800},
		EdgeInsets{Left: 10, Right: 10, Top: 5, Bottom: 5},
		Limits{MaxW: Px(640)},
		func(_ int, c Constraints) Measurement {
			return Measurement{Size: c.Constrain(Size{W: 1000, H: 50})}
		},
	)
	if resStretch1200.Size.W != 1200 {
		t.Fatalf("slot width under Stretch(1200) = %v, want 1200", resStretch1200.Size.W)
	}
	if resStretch1200.RenderSize.W != 640 {
		t.Fatalf("render width under Stretch(1200)+MaxWidth(640) = %v, want 640", resStretch1200.RenderSize.W)
	}
	if resStretch1200.Child.Size.W != 620 {
		t.Fatalf("child width inside 640-20 inset = %v, want 620", resStretch1200.Child.Size.W)
	}

	// In a 480px window, MaxWidth(640) shrinks cleanly to 480px.
	resStretch480 := BoxWithLimits(
		Constraints{MinW: 480, MaxW: 480, MinH: 0, MaxH: 800},
		EdgeInsets{},
		Limits{MaxW: Px(640)},
		func(_ int, c Constraints) Measurement {
			return Measurement{Size: c.Constrain(Size{W: 1000, H: 50})}
		},
	)
	if resStretch480.Size.W != 480 || resStretch480.RenderSize.W != 480 {
		t.Fatalf("under 480px window got slot=%v render=%v, want 480", resStretch480.Size.W, resStretch480.RenderSize.W)
	}
}
