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
