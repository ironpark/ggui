package chart

import (
	"cmp"
	"fmt"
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
	if !math.IsNaN(v) && !math.IsInf(v, 0) {
		if r, err := strconv.ParseFloat(strconv.FormatFloat(v, 'g', 12, 64), 64); err == nil {
			v = r
		}
	}
	return fmt.Sprintf("%g", v)
}
