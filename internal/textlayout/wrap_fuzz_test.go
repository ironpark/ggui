package textlayout

import (
	"math"
	"os"
	"strings"
	"sync"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/ironpark/ggui/internal/fontsys"
	"github.com/ironpark/ggui/internal/grapheme"
	"github.com/ironpark/ggui/internal/third_party/text"
)

// wrapFace is Go Regular at 14px with no fallbacks, so wrapping measures
// the same on every machine.
var wrapFace = sync.OnceValue(func() text.Face {
	return &text.GoTextFace{Source: fontsys.Builtin().Source(), Size: 14}
})

// graphemes counts the grapheme clusters in s.
func graphemes(s string) int {
	n := 0
	for i := 0; i < len(s); i = grapheme.Next(s, i) {
		n++
	}
	return n
}

// onGrapheme reports whether byte offset i of s is a grapheme boundary.
func onGrapheme(s string, i int) bool {
	return i == 0 || i == len(s) || grapheme.Next(s, grapheme.Prev(s, i)) == i
}

// breaksInsideWord reports whether a line break at byte offset i of s
// cuts a grapheme cluster within a word. A break beside a space, a tab or
// a line break is where wrapping breaks, even when a combining mark after
// the space would otherwise have joined across it.
func breaksInsideWord(s string, i int) bool {
	if i == 0 || i == len(s) || strings.IndexByte(" \t", s[i-1]) >= 0 || strings.IndexByte(" \t", s[i]) >= 0 {
		return false
	}
	if at, n := grapheme.LineBreakBefore(s, i); n > 0 && at+n == i || grapheme.LineBreak(s, i) > 0 {
		return false
	}
	return !onGrapheme(s, i)
}

// withoutSpace drops the runes unicode.IsSpace reports, reading s as
// strings.Fields does, so invalid bytes are kept.
func withoutSpace(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError || !unicode.IsSpace(r) {
			b.WriteString(s[i : i+size])
		}
		i += size
	}
	return b.String()
}

// wrapSeeds are texts worth wrapping: spaces in odd places, words wider
// than a line, scripts without spaces, emoji and joined sequences.
var wrapSeeds = []string{
	"", " ", "\n", "a\nb\n", "one", "the quick brown fox jumps over the lazy dog",
	"  leading and   inner   spaces  ", "tabs\tbetween\twords", "line one\nline two\n\nafter blank",
	"averyveryveryverylongwordwithoutanyspacesinit then short", "한글 텍스트도 잘 감싸야 합니다",
	"日本語のテキストは空白なしで折り返す", "ééé café", "👩🏽\u200d💻👨\u200d👩\u200d👧\u200d👦🇰🇷 flags",
	"\xff\xfe bad bytes \xc3", "nbsp joined em space", "a \u0301b", "\r\n windows",
	// The line breaks other than "\n", which end a line as it does.
	"ab\rcd efgh", "aaaa\rbbbb cccc dddd", "one\r\ntwo\r\n", "a\vb\fc", "next\u0085line", "line\u2028separator\u2029paragraph",
	"\r\r\n\n\r", "\xc2\x85\xe2\x80", "שלום\rעולם\u2028abc",
}

// hardBreaks is every character a line ends at: what lies between two
// lines beside the spaces a soft break fell on.
const hardBreaks = "\n\v\f\r\u0085\u2028\u2029"

// holdsOneLine fails the test when line, a line of s wrapped at maxW,
// holds a line break, or is not as wide by Width as by PrefixWidths: the
// two that a line with a line break in it disagreed about.
func holdsOneLine(t *testing.T, s string, maxW float64, i int, line string, face text.Face) {
	t.Helper()
	if strings.ContainsAny(line, hardBreaks) {
		t.Fatalf("%q at %v: line %d = %q holds a hard break", s, maxW, i, line)
	}
	if !utf8.ValidString(line) {
		return
	}
	if w, pw := Width(line, face), PrefixWidths(line, face)(len(line)); math.Abs(w-pw) > 0.01 {
		t.Fatalf("%q at %v: line %d = %q is %v wide, and %v by its prefixes", s, maxW, i, line, w, pw)
	}
}

func FuzzWrapSpans(f *testing.F) {
	for _, s := range wrapSeeds {
		for _, w := range []float64{0, 1, 20, 60, 1000} {
			f.Add(s, w)
		}
	}
	f.Add("x y", math.NaN())
	f.Add("x y", math.Inf(1))
	f.Add("x y", -5.0)
	f.Fuzz(func(t *testing.T, s string, maxW float64) {
		if len(s) > 512 {
			return // measuring is quadratic in a word's length
		}
		face := wrapFace()
		spans := WrapSpans(s, face, maxW)
		if len(spans) < LineCount(s) {
			t.Fatalf("%q at %v: %d lines for %d hard breaks", s, maxW, len(spans), LineCount(s)-1)
		}
		prev := 0
		for i, sp := range spans {
			if sp.Start < prev || sp.End < sp.Start || sp.End > len(s) {
				t.Fatalf("%q at %v: span %d = %+v is out of order after %d", s, maxW, i, sp, prev)
			}
			// Between lines lie only the spaces a soft break fell on and
			// the hard breaks.
			if gap := strings.Trim(s[prev:sp.Start], " \t"+hardBreaks); gap != "" {
				t.Fatalf("%q at %v: %q was dropped before line %d", s, maxW, gap, i)
			}
			line := s[sp.Start:sp.End]
			holdsOneLine(t, s, maxW, i, line, face)
			// Invalid bytes make no clusters to keep whole.
			if utf8.ValidString(s) && (!utf8.ValidString(line) || breaksInsideWord(s, sp.Start) || breaksInsideWord(s, sp.End)) {
				t.Fatalf("%q at %v: line %d = %q cuts a grapheme", s, maxW, i, line)
			}
			if maxW > 0 && graphemes(line) > 1 && Width(line, face) > maxW {
				t.Fatalf("%q at %v: line %d = %q is %v wide", s, maxW, i, line, Width(line, face))
			}
			if got := LineOf(spans, sp.Start); got != i {
				t.Fatalf("%q at %v: LineOf(%d) = %d, want %d", s, maxW, sp.Start, got, i)
			}
			prev = sp.End
		}
		if gap := strings.Trim(s[prev:], " \t"+hardBreaks); gap != "" {
			t.Fatalf("%q at %v: %q was dropped after the last line", s, maxW, gap)
		}
		// With no width to wrap to, every paragraph is one line as it is.
		if !(maxW > 0) || math.IsInf(maxW, 1) {
			if want := LineCount(s); len(spans) != want {
				t.Fatalf("%q at %v: %d lines, want one per paragraph (%d)", s, maxW, len(spans), want)
			}
		}
	})
}

func FuzzWrapText(f *testing.F) {
	for _, s := range wrapSeeds {
		for _, w := range []float64{0, 1, 20, 60, 1000} {
			f.Add(s, w)
		}
	}
	f.Fuzz(func(t *testing.T, s string, maxW float64) {
		if len(s) > 512 {
			return
		}
		face := wrapFace()
		lines := Wrap(s, face, maxW)
		if len(lines) < LineCount(s) {
			t.Fatalf("%q at %v: %d lines for %d hard breaks", s, maxW, len(lines), LineCount(s)-1)
		}
		for i, line := range lines {
			holdsOneLine(t, s, maxW, i, line, face)
			if maxW > 0 && graphemes(line) > 1 && Width(line, face) > maxW {
				t.Fatalf("%q at %v: line %d = %q is %v wide", s, maxW, i, line, Width(line, face))
			}
		}
		// The lines rejoin to the text: only the spaces breaks fell on
		// differ. Each line is stripped on its own, since bytes that are
		// invalid apart may join into a space.
		var joined strings.Builder
		for _, line := range lines {
			joined.WriteString(withoutSpace(line))
		}
		if got, want := joined.String(), withoutSpace(s); got != want {
			t.Fatalf("%q at %v: lines %q hold %q, want %q", s, maxW, lines, got, want)
		}
	})
}

func FuzzTextRunsCoverTheTextByGrapheme(f *testing.F) {
	for _, s := range wrapSeeds {
		f.Add(s)
	}
	f.Add("a👍b👍🏽c1\ufe0f\u20e3❤\ufe0f")
	f.Add("🏳\ufe0f\u200d🌈x🫩")
	emoji := testEmoji(f)
	f.Fuzz(func(t *testing.T, s string) {
		face := fontsys.WithEmoji(wrapFace(), 14, emoji)
		var joined strings.Builder
		var last text.Face
		for run, rf := range fontsys.TextRuns(s, face) {
			if run == "" && s != "" {
				t.Fatalf("%q: an empty run", s)
			}
			if last != nil && rf == last {
				t.Fatalf("%q: two runs in a row in one face; they should be one", s)
			}
			at := joined.Len()
			if !onGrapheme(s, at) {
				t.Fatalf("%q: a run starts at %d, inside a grapheme", s, at)
			}
			joined.WriteString(run)
			last = rf
		}
		if joined.String() != s {
			t.Fatalf("%q: runs join to %q", s, joined.String())
		}
	})
}

// testEmoji is the emoji subset ggui's tests draw with, as an emoji choice.
func testEmoji(tb testing.TB) *fontsys.EmojiChoice {
	tb.Helper()
	data, err := os.ReadFile("../../assets/testdata/emoji-subset.ttf")
	if err != nil {
		tb.Fatal(err)
	}
	f, err := fontsys.Load(data)
	if err != nil {
		tb.Fatal(err)
	}
	return &fontsys.EmojiChoice{Font: f}
}

// OneLine shows each line break as one space, and its map takes every
// offset of the text to where it is in that line and back: an offset
// inside a break to the break's start, the others to themselves less what
// the breaks before them are longer than a space, in order.
func FuzzOneLineMapsItsOffsets(f *testing.F) {
	for _, s := range []string{"", "one", "a\nb", "a\r\nb\u2028c\u0085d\r\re\v\f", "\r\n", "\u2029\u2029", "\r\r\n\n", "x\u00c2y\u00e2\u0080z"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		line := OneLine(s)
		if _, n := grapheme.NextLineBreak(line, 0); n != 0 {
			t.Fatalf("%q as one line is %q, which has a line break", s, line)
		}
		m := MapOneLine(s, OneLineMap{})
		if m.Identity() != (len(line) == len(s)) {
			t.Fatalf("%q: the map is the identity %v, the line %q", s, m.Identity(), line)
		}
		// Counted out: a break is one byte of the line.
		d := 0
		for b := 0; b <= len(s); d++ {
			n := max(grapheme.LineBreak(s, b), 1)
			if got := m.To(b); got != d {
				t.Fatalf("%q: offset %d is at %d of the line, want %d", s, b, got, d)
			}
			if got := m.From(d); got != b {
				t.Fatalf("%q: offset %d of the line is %d of the text, want %d", s, d, got, b)
			}
			if grapheme.LineBreak(s, b) > 0 && line[d] != ' ' {
				t.Fatalf("%q: the break at %d is %q in the line, want a space", s, b, line[d])
			}
			for in := b + 1; in < b+n && in < len(s); in++ {
				if got := m.To(in); got != d {
					t.Fatalf("%q: offset %d, inside the break at %d, is at %d of the line, want its start %d", s, in, b, got, d)
				}
			}
			if b == len(s) {
				break
			}
			b += n
		}
		if d != len(line) {
			t.Fatalf("%q: the line %q is %d long, the text counts out to %d", s, line, len(line), d)
		}
	})
}
