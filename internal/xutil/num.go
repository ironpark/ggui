package xutil

import "math"

// Finite reports whether v is neither NaN nor an infinity.
func Finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// FiniteOrZero preserves finite values, including negatives, and maps NaN,
// infinities, and negative zero to zero.
func FiniteOrZero(v float64) float64 {
	if !Finite(v) || v == 0 {
		return 0
	}
	return v
}

// NonNegFinite maps negative values, NaN and infinities to zero.
func NonNegFinite(v float64) float64 {
	if v > 0 && Finite(v) {
		return v
	}
	return 0
}
