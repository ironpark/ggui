package controlkit

import (
	"cmp"
	"math"
)

// Pick returns a when cond holds, else b.
func Pick[T any](cond bool, a, b T) T {
	if cond {
		return a
	}
	return b
}

// Clamp keeps v within [lo, hi]. lo wins when the bounds contradict.
func Clamp[T cmp.Ordered](v, lo, hi T) T {
	if v > hi {
		v = hi
	}
	if v < lo {
		v = lo
	}
	return v
}

// Bounded returns v, or fallback when v is an unbounded (+Inf) constraint.
func Bounded(v, fallback float64) float64 {
	if math.IsInf(v, 1) {
		return fallback
	}
	return v
}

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
