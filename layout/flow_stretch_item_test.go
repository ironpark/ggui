package layout_test

import (
	"math"
	"testing"

	"github.com/ironpark/ggui/layout"
)

// rule measures like a vertical divider: 1 wide, and as tall as it is
// offered unless it is asked to hug its height.
func rule(c layout.Constraints) layout.Measurement {
	h := c.MaxH
	if c.Hug&layout.AxisY != 0 || h > 1e9 {
		h = 0
	}
	return layout.Measurement{Size: c.Constrain(layout.Sz(1, h))}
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
