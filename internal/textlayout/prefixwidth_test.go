package textlayout

import (
	"math"
	"testing"
	"unicode/utf8"

	"github.com/ironpark/ggui/internal/fontsys"
	"github.com/ironpark/ggui/internal/grapheme"
)

func TestPrefixWidthsMatchMeasuringEachPrefix(t *testing.T) {
	t.Parallel()
	emoji := testEmoji(t)
	face := fontsys.Builtin().Face(20, 0, func() *fontsys.EmojiChoice { return emoji })
	for _, s := range []string{"", "Hello, world", "a b  c", "안녕하세요 세계", "été", "ok 👍🏽 then 👨‍👩‍👧‍👦!", "1️⃣2"} {
		width := PrefixWidths(s, face)
		for b := 0; ; b = grapheme.Next(s, b) {
			if got, want := width(b), Width(s[:b], face); math.Abs(got-want) > 0.5 {
				t.Errorf("%q[:%d]: width %v, measured %v", s, b, got, want)
			}
			if b >= len(s) {
				break
			}
		}
		// Inside a cluster the width grows with the runes before the
		// offset, and stays between the cluster's edges.
		last := 0.0
		for b := 0; ; {
			w := width(b)
			if w < last {
				t.Errorf("%q[:%d]: width %v went back from %v", s, b, w, last)
			}
			last = w
			if b >= len(s) {
				break
			}
			_, n := utf8.DecodeRuneInString(s[b:])
			b += n
		}
	}
}

func TestPrefixTableOffsetAtMatchesLinearScan(t *testing.T) {
	t.Parallel()
	emoji := testEmoji(t)
	face := fontsys.Builtin().Face(20, 0, func() *fontsys.EmojiChoice { return emoji })
	samples := []string{
		"",
		"a",
		"Hello, world!",
		"fi fl ffi ffl office",
		"a  b   c",
		"안녕하세요 세계",
		"e\u0301te\u0301",
		"ok 👍🏽 then 👨‍👩‍👧‍👦! 🇰🇷🇺🇸",
		"1\ufe0f\u20e32\u200b3",
		"a\u200d\u200cb",
	}
	linearOffsetAt := func(tbl PrefixTable, s string, x float64) int {
		best, bestDist := 0, math.Inf(1)
		for pos := 0; ; pos = grapheme.Next(s, pos) {
			d := math.Abs(tbl.X(s, pos) - x)
			if d < bestDist {
				best, bestDist = pos, d
			}
			if pos >= len(s) {
				break
			}
		}
		return best
	}
	for _, s := range samples {
		tbl := NewPrefixTable(s, face)
		total := tbl.Total()
		xs := []float64{-10, -0.01, 0, 0.01, total - 0.01, total, total + 10}
		for b := 0; ; b = grapheme.Next(s, b) {
			bx := tbl.X(s, b)
			xs = append(xs, bx-0.1, bx, bx+0.1)
			if b >= len(s) {
				break
			}
		}
		for step := 0; step <= 40; step++ {
			xs = append(xs, total*float64(step)/40.0)
		}
		for _, x := range xs {
			got := tbl.OffsetAt(s, x)
			want := linearOffsetAt(tbl, s, x)
			if got != want {
				t.Errorf("%q OffsetAt(%v) = %d (x=%v), want %d (x=%v)",
					s, x, got, tbl.X(s, got), want, tbl.X(s, want))
			}
		}
	}
}
