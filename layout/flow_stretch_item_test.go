package layout_test

import (
	"math"
	"testing"

	"github.com/ironpark/ggui/layout"
)

// rule measures like a vertical divider: 1 wide, and as tall as it is
// offered, or 0 tall when that is unbounded. It takes no notice of Hug.
func rule(c layout.Constraints) layout.Measurement {
	h := c.MaxH
	if math.IsInf(h, 1) {
		h = 0
	}
	return layout.Measurement{Size: c.Constrain(layout.Sz(1, h))}
}

// hrule is rule turned to fill the width it is offered.
func hrule(c layout.Constraints) layout.Measurement {
	w := c.MaxW
	if math.IsInf(w, 1) {
		w = 0
	}
	return layout.Measurement{Size: c.Constrain(layout.Sz(w, 1))}
}

// box measures as a child of a fixed size would, within c.
func box(c layout.Constraints, w, h float64) layout.Measurement {
	return layout.Measurement{Size: c.Constrain(layout.Sz(w, h))}
}

// A child with Stretch in a centered row is as tall as the other children
// make the row, and does not make it taller.
func TestFlowStretchItemTakesTheRowsHeight(t *testing.T) {
	for _, tc := range []struct {
		name string
		c    layout.Constraints
		want float64
	}{
		{"loose", layout.Loose(layout.Sz(400, 300)), 32},
		{"hugging", layout.Loose(layout.Sz(400, 300)).Hugging(layout.AxisY), 32},
		{"unbounded", layout.Constraints{MaxW: 400, MaxH: math.Inf(1)}, 32},
		{"tight", layout.Tight(layout.Sz(400, 300)), 300},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var s layout.Scratch
			items := []layout.Item{{}, {Stretch: true}, {}}
			r := s.Flow(tc.c, layout.FlowStyle{Axis: layout.Horizontal, Align: layout.AlignCenter, Gap: 4}, items,
				func(i int, c layout.Constraints) layout.Measurement {
					if i == 1 {
						return rule(c)
					}
					return layout.Measurement{Size: c.Constrain(layout.Sz(60, 32-8*float64(i)))}
				})
			if r.Size.H != tc.want {
				t.Fatalf("row = %v, want %v tall", r.Size, tc.want)
			}
			if got := r.Children[1]; got.Size != layout.Sz(1, tc.want) || got.Origin != layout.Pt(64, 0) {
				t.Fatalf("stretched child = %+v, want 1x%v at (64, 0)", got, tc.want)
			}
		})
	}
}

// Under AlignBaseline a stretched child spans the row from its top and
// takes no part in where the baseline is.
func TestFlowStretchItemOnABaseline(t *testing.T) {
	var s layout.Scratch
	items := []layout.Item{{}, {Stretch: true}, {}}
	r := s.Flow(layout.Loose(layout.Sz(400, 300)), layout.FlowStyle{Axis: layout.Horizontal, Align: layout.AlignBaseline}, items,
		func(i int, c layout.Constraints) layout.Measurement {
			switch i {
			case 0:
				return layout.Measurement{Size: layout.Sz(40, 30), Baseline: 24, HasBaseline: true}
			case 1:
				return rule(c)
			}
			return layout.Measurement{Size: layout.Sz(40, 16), Baseline: 12, HasBaseline: true}
		})
	if r.Size.H != 30 {
		t.Fatalf("row = %v, want 30 tall", r.Size)
	}
	if got := r.Children[1]; got.Size != layout.Sz(1, 30) || got.Origin.Y != 0 {
		t.Fatalf("stretched child = %+v, want 1x30 at the top", got)
	}
	if got := r.Children[2].Origin.Y; got != 12 {
		t.Fatalf("third child at y %v, want 12 to share the baseline", got)
	}
}

// A child with Stretch in a column is as wide as the column's other
// children make it, whatever its Align, though it came out as wide as it
// was offered.
func TestFlowStretchItemInAColumn(t *testing.T) {
	for _, tc := range []struct {
		align layout.CrossAlign
		x     float64 // where the narrower box goes
	}{
		{layout.AlignStart, 0},
		{layout.AlignCenter, 10},
		{layout.AlignEnd, 20},
	} {
		var s layout.Scratch
		r := s.Flow(layout.Loose(layout.Sz(400, 300)), layout.FlowStyle{Axis: layout.Vertical, Align: tc.align},
			[]layout.Item{{}, {Stretch: true}, {}},
			func(i int, c layout.Constraints) layout.Measurement {
				switch i {
				case 0:
					return box(c, 60, 20)
				case 1:
					return hrule(c)
				}
				return box(c, 40, 20)
			})
		if r.Size != layout.Sz(60, 41) {
			t.Errorf("align %v: column = %v, want 60x41", tc.align, r.Size)
		}
		if got := r.Children[1]; got != layout.Rct(layout.Pt(0, 20), layout.Sz(60, 1)) {
			t.Errorf("align %v: stretched child = %+v, want 60x1 at (0, 20)", tc.align, got)
		}
		if got := r.Children[2].Origin; got != layout.Pt(tc.x, 21) {
			t.Errorf("align %v: last child at %v, want (%v, 21)", tc.align, got, tc.x)
		}
	}
}

// Under AlignEnd and right to left, a stretched child still spans the row
// from its top, at its mirrored place.
func TestFlowStretchItemAlignEndRTL(t *testing.T) {
	var s layout.Scratch
	r := s.Flow(layout.Loose(layout.Sz(400, 300)), layout.FlowStyle{Axis: layout.Horizontal, Align: layout.AlignEnd, Gap: 4, Direction: layout.RTL},
		[]layout.Item{{}, {Stretch: true}, {}},
		func(i int, c layout.Constraints) layout.Measurement {
			switch i {
			case 0:
				return box(c, 60, 32)
			case 1:
				return rule(c)
			}
			return box(c, 60, 16)
		})
	if r.Size != layout.Sz(129, 32) {
		t.Fatalf("row = %v, want 129x32", r.Size)
	}
	want := []layout.Rect{
		layout.Rct(layout.Pt(69, 0), layout.Sz(60, 32)),
		layout.Rct(layout.Pt(64, 0), layout.Sz(1, 32)),
		layout.Rct(layout.Pt(0, 16), layout.Sz(60, 16)),
	}
	for i, w := range want {
		if got := r.Children[i]; got != w {
			t.Errorf("child %d = %+v, want %+v", i, got, w)
		}
	}
}

// Under AlignStretch a stretched child is as tall as the row: measured
// once when the row's height is bounded and it does not hug, and again at
// the row's height otherwise, even when it first came out taller.
func TestFlowStretchItemUnderAlignStretch(t *testing.T) {
	for _, tc := range []struct {
		name  string
		c     layout.Constraints
		want  float64
		times int
	}{
		{"bounded", layout.Loose(layout.Sz(400, 300)), 300, 1},
		{"unbounded", layout.Constraints{MaxW: 400, MaxH: math.Inf(1)}, 32, 2},
		{"hugging", layout.Loose(layout.Sz(400, 300)).Hugging(layout.AxisY), 32, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var s layout.Scratch
			times := 0
			r := s.Flow(tc.c, layout.FlowStyle{Axis: layout.Horizontal, Align: layout.AlignStretch, Gap: 4},
				[]layout.Item{{}, {Stretch: true}, {}},
				func(i int, c layout.Constraints) layout.Measurement {
					switch i {
					case 0:
						return box(c, 60, 32)
					case 1:
						times++
						return rule(c)
					}
					return box(c, 60, 16)
				})
			if r.Size.H != tc.want {
				t.Fatalf("row = %v, want %v tall", r.Size, tc.want)
			}
			if got := r.Children[1]; got != layout.Rct(layout.Pt(64, 0), layout.Sz(1, tc.want)) {
				t.Fatalf("stretched child = %+v, want 1x%v at (64, 0)", got, tc.want)
			}
			if times != tc.times {
				t.Fatalf("stretched child measured %d times, want %d", times, tc.times)
			}
		})
	}
}

// A weighted child with Stretch takes its share along the row and the
// row's height across.
func TestFlowStretchItemWithWeight(t *testing.T) {
	var s layout.Scratch
	r := s.Flow(layout.Loose(layout.Sz(400, 300)), layout.FlowStyle{Axis: layout.Horizontal, Align: layout.AlignCenter, Gap: 4},
		[]layout.Item{{}, {Weight: 1, Stretch: true}},
		func(i int, c layout.Constraints) layout.Measurement {
			if i == 0 {
				return box(c, 60, 32)
			}
			return box(c, 0, c.MaxH)
		})
	if r.Size != layout.Sz(400, 32) {
		t.Fatalf("row = %v, want 400x32", r.Size)
	}
	if got := r.Children[1]; got != layout.Rct(layout.Pt(64, 0), layout.Sz(336, 32)) {
		t.Fatalf("stretched child = %+v, want 336x32 at (64, 0)", got)
	}
}

// A shrinking child with Stretch gives up its part of the excess, and is
// then as tall as the row at the width it was left.
func TestFlowStretchItemWithShrink(t *testing.T) {
	var s layout.Scratch
	r := s.Flow(layout.Loose(layout.Sz(400, 300)), layout.FlowStyle{Axis: layout.Horizontal, Align: layout.AlignCenter},
		[]layout.Item{{Shrink: 1, Stretch: true}, {Shrink: 1}},
		func(i int, c layout.Constraints) layout.Measurement {
			if i == 0 {
				h := c.MaxH
				if math.IsInf(h, 1) {
					h = 0
				}
				return box(c, 300, h)
			}
			return box(c, 300, 32)
		})
	if r.Size != layout.Sz(400, 32) {
		t.Fatalf("row = %v, want 400x32", r.Size)
	}
	if got := r.Children[0]; got != layout.Rct(layout.Pt(0, 0), layout.Sz(200, 32)) {
		t.Fatalf("stretched child = %+v, want 200x32 at the start", got)
	}
	if got := r.Children[1]; got != layout.Rct(layout.Pt(200, 0), layout.Sz(200, 32)) {
		t.Fatalf("other child = %+v, want 200x32 at x 200", got)
	}
}

// An absent child with Stretch is measured once and leaves no gap.
func TestFlowStretchItemAbsent(t *testing.T) {
	var s layout.Scratch
	times := 0
	r := s.Flow(layout.Loose(layout.Sz(400, 300)), layout.FlowStyle{Axis: layout.Horizontal, Align: layout.AlignCenter, Gap: 4},
		[]layout.Item{{}, {Stretch: true}, {}},
		func(i int, c layout.Constraints) layout.Measurement {
			if i == 1 {
				times++
				return layout.Measurement{Absent: true}
			}
			return box(c, 60, 32)
		})
	if r.Size != layout.Sz(124, 32) {
		t.Fatalf("row = %v, want 124x32", r.Size)
	}
	if got := r.Children[2].Origin.X; got != 64 {
		t.Fatalf("last child at x %v, want 64", got)
	}
	if times != 1 {
		t.Fatalf("absent child measured %d times, want 1", times)
	}
}

// Without Stretch, a child that takes the height it is offered makes the
// row that tall.
func TestFlowWithoutStretchAFillingChildTakesTheOffer(t *testing.T) {
	var s layout.Scratch
	r := s.Flow(layout.Loose(layout.Sz(400, 300)), layout.FlowStyle{Axis: layout.Horizontal, Align: layout.AlignCenter},
		[]layout.Item{{}, {}},
		func(i int, c layout.Constraints) layout.Measurement {
			if i == 0 {
				return box(c, 60, 32)
			}
			return rule(c)
		})
	if r.Size.H != 300 {
		t.Fatalf("row = %v, want 300 tall", r.Size)
	}
}

// A stretched child whose width grows with the height it is given keeps
// the width it first came out at, so the children after it stay where
// they were, inside the row.
func TestFlowStretchItemKeepsItsMainSize(t *testing.T) {
	var s layout.Scratch
	r := s.Flow(layout.Loose(layout.Sz(100, 300)), layout.FlowStyle{Axis: layout.Horizontal, Align: layout.AlignCenter},
		[]layout.Item{{}, {Stretch: true}, {}},
		func(i int, c layout.Constraints) layout.Measurement {
			switch i {
			case 0:
				return box(c, 40, 40)
			case 1:
				return box(c, 10+c.MinH, c.MinH)
			}
			return box(c, 50, 20)
		})
	if got := r.Children[1]; got != layout.Rct(layout.Pt(40, 0), layout.Sz(10, 40)) {
		t.Fatalf("stretched child = %+v, want 10x40 at (40, 0)", got)
	}
	if got := r.Children[2]; got.Origin.X != 50 || got.Origin.X+got.Size.W > r.Size.W {
		t.Fatalf("last child = %+v in a row %v, want it at x 50 and inside", got, r.Size)
	}
}

// The baseline a baseline-aligned row reports is not a stretched child's,
// even when that comes first and has one.
func TestFlowStretchItemIsNotTheRowsBaseline(t *testing.T) {
	var s layout.Scratch
	r := s.Flow(layout.Loose(layout.Sz(400, 300)), layout.FlowStyle{Axis: layout.Horizontal, Align: layout.AlignBaseline},
		[]layout.Item{{Stretch: true}, {}, {}},
		func(i int, c layout.Constraints) layout.Measurement {
			switch i {
			case 0:
				m := rule(c)
				m.Baseline, m.HasBaseline = 5, true
				return m
			case 1:
				return layout.Measurement{Size: layout.Sz(40, 30), Baseline: 24, HasBaseline: true}
			}
			return layout.Measurement{Size: layout.Sz(40, 16), Baseline: 12, HasBaseline: true}
		})
	if !r.HasBaseline || r.Baseline != 24 {
		t.Fatalf("row baseline = %v (%v), want 24", r.Baseline, r.HasBaseline)
	}
}

// A flow whose present children all stretch has nothing to size it across
// but its constraints: unlike CSS's align-self: stretch, which still counts
// the child's content, it comes out at its cross minimum, unless it is
// AlignStretch with a bounded cross axis it does not hug.
func TestFlowOfOnlyStretchItemsTakesItsCrossMinimum(t *testing.T) {
	for _, tc := range []struct {
		name  string
		c     layout.Constraints
		align layout.CrossAlign
		want  float64
	}{
		{"loose", layout.Loose(layout.Sz(400, 300)), layout.AlignCenter, 0},
		{"minimum", layout.Constraints{MinH: 24, MaxW: 400, MaxH: 300}, layout.AlignCenter, 24},
		{"unbounded", layout.Constraints{MaxW: 400, MaxH: math.Inf(1)}, layout.AlignStart, 0},
		{"hugging stretch", layout.Loose(layout.Sz(400, 300)).Hugging(layout.AxisY), layout.AlignStretch, 0},
		{"bounded stretch", layout.Loose(layout.Sz(400, 300)), layout.AlignStretch, 300},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var s layout.Scratch
			items := []layout.Item{{Stretch: true}, {Stretch: true}}
			r := s.Flow(tc.c, layout.FlowStyle{Axis: layout.Horizontal, Align: tc.align}, items,
				func(i int, c layout.Constraints) layout.Measurement {
					if i == 0 {
						return rule(c)
					}
					return box(c, 20, 40)
				})
			if r.Size.H != tc.want {
				t.Fatalf("row = %v, want %v tall", r.Size, tc.want)
			}
			for i, ch := range r.Children {
				if ch.Size.H != tc.want {
					t.Errorf("child %d = %+v, want %v tall", i, ch, tc.want)
				}
			}
		})
	}
}
