package chart

import (
	"cmp"
	"image/color"
	"math"
	"strconv"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
)

func themeOf(env ggui.Env) *theme.Theme { return theme.InternalOf(env, widgetseal.Borrow()) }

func themeOrDefault(t *theme.Theme) *theme.Theme {
	if t == nil {
		return theme.InternalDefault(widgetseal.Borrow())
	}
	return t
}

func pick[T any](cond bool, a, b T) T { return controlkit.Pick(cond, a, b) }

func clamp[T cmp.Ordered](v, lo, hi T) T { return controlkit.Clamp(v, lo, hi) }

func bounded(v, fallback float64) float64 { return controlkit.Bounded(v, fallback) }

func fade(c color.Color, alpha float64) color.Color { return theme.Fade(c, alpha) }

// chartNumber writes a value of the chart as a person reads it: rounded to
// twelve significant digits first, so the error of the arithmetic that made
// it, as in the ticks of an axis whose top is 3×0.1, does not show as
// 0.30000000000000004 or 0.07500000000000001.
func chartNumber(v float64) string {
	if v == 0 {
		return "0" // and not -0
	}
	if math.IsNaN(v) {
		return "NaN"
	}
	if math.IsInf(v, 0) {
		if v > 0 {
			return "+Inf"
		}
		return "-Inf"
	}
	if math.Abs(v) < 1e-307 {
		// Subnormals have fewer than 15 decimal digits of float64 precision, so
		// rounding to 12 sig figs and formatting shortest %g can shorten further.
		var buf [32]byte
		if r, err := strconv.ParseFloat(string(strconv.AppendFloat(buf[:0], v, 'g', 12, 64)), 64); err == nil {
			v = r
		}
		return strconv.FormatFloat(v, 'g', -1, 64)
	}
	// Format in scientific notation with 12 significant digits onto a stack
	// buffer, then render using Go's %g exponent thresholds (exp < -4 || exp >= 6)
	// with zero ParseFloat and zero fmt.Sprintf overhead.
	var sciBuf [32]byte
	sci := strconv.AppendFloat(sciBuf[:0], v, 'e', 11, 64)
	neg := false
	pos := 0
	if sci[0] == '-' {
		neg = true
		pos = 1
	}
	var digits [12]byte
	digits[0] = sci[pos]
	copy(digits[1:], sci[pos+2:pos+13])
	sigLen := 12
	for sigLen > 1 && digits[sigLen-1] == '0' {
		sigLen--
	}
	expIdx := pos + 14
	expSign := 1
	if sci[expIdx] == '-' {
		expSign = -1
	}
	exp := 0
	for i := expIdx + 1; i < len(sci); i++ {
		exp = exp*10 + int(sci[i]-'0')
	}
	exp *= expSign

	var out [32]byte
	n := 0
	if neg {
		out[n] = '-'
		n++
	}
	if exp < -4 || exp >= 6 {
		out[n] = digits[0]
		n++
		if sigLen > 1 {
			out[n] = '.'
			n++
			n += copy(out[n:], digits[1:sigLen])
		}
		n += copy(out[n:], sci[pos+13:])
		return string(out[:n])
	}
	if exp < 0 {
		out[n] = '0'
		out[n+1] = '.'
		n += 2
		for range -exp - 1 {
			out[n] = '0'
			n++
		}
		n += copy(out[n:], digits[:sigLen])
		return string(out[:n])
	}
	intDigits := exp + 1
	if intDigits >= sigLen {
		n += copy(out[n:], digits[:sigLen])
		for range intDigits - sigLen {
			out[n] = '0'
			n++
		}
		return string(out[:n])
	}
	n += copy(out[n:], digits[:intDigits])
	out[n] = '.'
	n++
	n += copy(out[n:], digits[intDigits:sigLen])
	return string(out[:n])
}
