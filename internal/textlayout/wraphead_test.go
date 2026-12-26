package textlayout

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/ironpark/ggui/internal/fontsys"
	"github.com/ironpark/ggui/internal/third_party/text"
)

// wrapUnshortened is wrapParagraph as it would be were all of p measured
// first, however long.
func wrapUnshortened(p string, width func(a, b int) float64, maxW float64) []Span {
	w := width(0, len(p))
	if !(maxW > 0) || Fits(w, maxW) {
		return []Span{{0, len(p)}}
	}
	bytesPerPx := 0.0
	if w > 0 {
		bytesPerPx = float64(len(p)) / w
	}
	return wrapWide(p, width, maxW, bytesPerPx)
}

// A long paragraph in a narrow place is never measured whole, which would
// shape it once more than its lines need, and one that fits is.
func TestWrapDoesNotMeasureALongParagraphWhole(t *testing.T) {
	face := wrapFace()
	for name, p := range map[string]string{
		"words":     strings.Repeat("some words to wrap ", 200),
		"no spaces": strings.Repeat("漢字", 600),
	} {
		longest := 0
		width := func(a, b int) float64 {
			longest = max(longest, b-a)
			return Width(p[a:b], face)
		}
		spans := WrapSpansBy(p, width, 200)
		if len(spans) < 10 {
			t.Fatalf("%s: %d lines, too few to test", name, len(spans))
		}
		if longest > 2*headBytes {
			t.Errorf("%s: %d of its %d bytes were measured at once, want no more than a few lines of them", name, longest, len(p))
		}
		if spans := WrapSpansBy(p, width, 1e6); !slices.Equal(spans, []Span{{0, len(p)}}) || longest != len(p) {
			t.Errorf("%s: where it fits it is %v, measured by %d bytes; want it whole", name, spans, longest)
		}
	}
}

// Going by the head of a paragraph changes no line of it: random long texts
// of scripts that join, kern, stack and turn around wrap as they would
// measured whole, at widths about that of the head and of the whole text,
// where a wrong guess would show, and at any other.
func TestWrapByTheHeadMatchesMeasuringTheWhole(t *testing.T) {
	t.Parallel()
	tokens := []string{
		"AVATAR", "To", "We", "office", "ffi", "fjord", "i", "l.", "a-b", "https://example.com/a/long/path?q=1",
		"日本語のテキスト", "漢", "한글은", "뛰어넘습니다", "مرحبا", "بالعالم", "لا", "שלום", "42", "नमस्ते", "กำลัง",
		"e\u0301", "a\u0301\u0323\u0302\u0304", "\u0301", "\u200b", "\u200d", "\u00ad", "\u2060", "\u200f", "\ufe0f",
		"👩\u200d💻", "👨\u200d👩\u200d👧\u200d👦", "👍🏽", "🇰🇷🇺🇸", "\xff", "\xe2\x80",
	}
	spaces := []string{" ", " ", " ", "", "", "  ", "\t", "\u00a0", strings.Repeat(" ", 40)}
	system := fontsys.Builtin()
	faces := map[string]text.Face{
		"builtin alone":    wrapFace(),
		"with fallbacks":   system.Face(14, 0, nil),
		"with emoji":       fontsys.WithEmoji(wrapFace(), 14, testEmoji(t)),
		"tracked together": system.SpacedFace(14, 0, -1.5, nil),
		"tracked apart":    system.SpacedFace(14, 0, 2.5, nil),
	}
	rng := rand.New(rand.NewPCG(20, 26))
	shortened := 0
	for range 30 {
		// Texts of few tokens repeat, and are all of one script or of marks.
		some := make([]string, 1+rng.IntN(6))
		for i := range some {
			some[i] = tokens[rng.IntN(len(tokens))]
		}
		gap := spaces[:1+rng.IntN(len(spaces))]
		var b strings.Builder
		for size := 2*headBytes + rng.IntN(900); b.Len() < size; {
			b.WriteString(some[rng.IntN(len(some))])
			b.WriteString(gap[rng.IntN(len(gap))])
		}
		p := b.String()
		for name, face := range faces {
			width := func(a, b int) float64 { return Width(p[a:b], face) }
			head, whole := width(0, headEnd(p)), width(0, len(p))
			for _, maxW := range []float64{
				1, 5 + 300*rng.Float64(), head * rng.Float64(), head / 1.25, head / 1.26, head / 1.24,
				head, whole - 1, whole, whole + 1, whole * rng.Float64(),
			} {
				if head > 1.25*maxW {
					shortened++
				}
				got, want := wrapParagraph(p, width, maxW), wrapUnshortened(p, width, maxW)
				if !slices.Equal(got, want) {
					t.Fatalf("%q, %s, at %v (head %v, whole %v):\n got %v\nwant %v", p, name, maxW, head, whole, got, want)
				}
			}
		}
	}
	if shortened < 300 {
		t.Fatalf("only %d wraps went by the head", shortened)
	}
}

// The head never ends inside a cluster: an emoji cut from its sequence is
// drawn as several, and the paragraph would seem wider than it is.
func TestWrapHeadKeepsClustersWhole(t *testing.T) {
	t.Parallel()
	face := fontsys.WithEmoji(wrapFace(), 14, testEmoji(t))
	const family = "👨\u200d👩\u200d👧\u200d👦"
	for shift := range len(family) + 2 {
		// All but one emoji is of no width.
		p := strings.Repeat("\u0301", headBytes/2-shift/2) + "x"[:shift%2] + family + strings.Repeat("\u0301", headBytes)
		if n := headEnd(p); !onGrapheme(p, n) {
			t.Errorf("%d: the head ends at %d, inside a cluster", shift, n)
		}
		width := func(a, b int) float64 { return Width(p[a:b], face) }
		for _, maxW := range []float64{width(0, len(p)), width(0, len(p)) + 1} {
			if got := wrapParagraph(p, width, maxW); len(got) != 1 {
				t.Errorf("%d: at its own width of %v it is %d lines, want one", shift, maxW, len(got))
			}
		}
	}
	// One cluster longer than the head is no head at all.
	if n := headEnd("e" + strings.Repeat("\u0301", 2*headBytes)); n != 0 {
		t.Errorf("a head of %d bytes of one cluster, want none", n)
	}
}
