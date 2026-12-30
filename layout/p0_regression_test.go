package layout_test

import (
	"math"
	"testing"

	"github.com/ironpark/ggui/layout"
)

func TestStackAndAlignSanitizeNaNInf(t *testing.T) {
	t.Parallel()
	var scratch layout.Scratch
	c := layout.Loose(layout.Sz(200, 100))

	st := scratch.StackWith(c, false, []bool{false, true}, 2, func(i int, _ layout.Constraints) layout.Measurement {
		if i == 0 {
			return layout.Measurement{
				Size:        layout.Sz(math.NaN(), math.Inf(1)),
				Baseline:    math.NaN(),
				HasBaseline: true,
			}
		}
		return layout.Measurement{
			Size:        layout.Sz(-50, math.Inf(-1)),
			Baseline:    math.Inf(1),
			HasBaseline: true,
		}
	})
	if math.IsNaN(st.Size.W) || math.IsInf(st.Size.W, 0) || st.Size.W < 0 ||
		math.IsNaN(st.Size.H) || math.IsInf(st.Size.H, 0) || st.Size.H < 0 {
		t.Fatalf("StackWith produced non-finite/negative size: %+v", st.Size)
	}
	for i, ch := range st.Children {
		if math.IsNaN(ch.Size.W) || math.IsInf(ch.Size.W, 0) || ch.Size.W < 0 ||
			math.IsNaN(ch.Size.H) || math.IsInf(ch.Size.H, 0) || ch.Size.H < 0 {
			t.Fatalf("StackWith child %d non-finite/negative: %+v", i, ch)
		}
	}

	al := layout.AlignWith(c, layout.AlignStyle{X: math.NaN(), Y: math.Inf(1)}, func(_ int, _ layout.Constraints) layout.Measurement {
		return layout.Measurement{
			Size:        layout.Sz(math.NaN(), 20),
			Baseline:    math.Inf(1),
			HasBaseline: true,
		}
	})
	if math.IsNaN(al.Size.W) || math.IsInf(al.Size.W, 0) || math.IsNaN(al.Child.Origin.X) || math.IsInf(al.Child.Origin.X, 0) ||
		math.IsNaN(al.Child.Origin.Y) || math.IsInf(al.Child.Origin.Y, 0) {
		t.Fatalf("AlignWith produced non-finite result: %+v", al)
	}
	if al.HasBaseline && (math.IsNaN(al.Baseline) || math.IsInf(al.Baseline, 0)) {
		t.Fatalf("AlignWith produced non-finite baseline: %v", al.Baseline)
	}
}
