package theme

import (
	"math"
	"testing"

	"github.com/ironpark/ggui"
)

func TestCurveEasingBuiltinsZeroAllocs(t *testing.T) {
	builtins := []struct {
		name string
		c    Curve
		ref  Curve
	}{
		{"zero", Curve{}, EaseDefault},
		{"EaseDefault", EaseDefault, EaseDefault},
		{"EaseCSS", EaseCSS, EaseCSS},
		{"EaseOutCSS", EaseOutCSS, EaseOutCSS},
	}
	for _, tc := range builtins {
		got := tc.c.Easing()
		want := ggui.CubicBezier(tc.ref.X1, tc.ref.Y1, tc.ref.X2, tc.ref.Y2)
		for _, x := range []float64{0, 0.25, 0.5, 0.75, 1} {
			if math.Abs(got(x)-want(x)) > 1e-12 {
				t.Fatalf("%s: Easing()(%v) = %v, want %v", tc.name, x, got(x), want(x))
			}
		}
		if allocs := testing.AllocsPerRun(100, func() {
			if tc.c.Easing() == nil {
				t.Fatal("nil easing")
			}
		}); allocs != 0 {
			t.Fatalf("%s: Curve.Easing() allocated %v times, want 0", tc.name, allocs)
		}
	}
}
