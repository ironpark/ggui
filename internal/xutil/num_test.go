package xutil

import (
	"math"
	"testing"
)

func TestNumericContracts(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		v              float64
		finite         bool
		signed, nonneg float64
	}{
		{-1, true, -1, 0},
		{0, true, 0, 0},
		{.25, true, .25, .25},
		{math.NaN(), false, 0, 0},
		{math.Inf(1), false, 0, 0},
		{math.Inf(-1), false, 0, 0},
		{1e300, true, 1e300, 1e300},
	} {
		if got := Finite(tc.v); got != tc.finite {
			t.Errorf("Finite(%v) = %v, want %v", tc.v, got, tc.finite)
		}
		if got := FiniteOrZero(tc.v); got != tc.signed {
			t.Errorf("FiniteOrZero(%v) = %v, want %v", tc.v, got, tc.signed)
		}
		if got := NonNegFinite(tc.v); got != tc.nonneg {
			t.Errorf("NonNegFinite(%v) = %v, want %v", tc.v, got, tc.nonneg)
		}
	}
}
