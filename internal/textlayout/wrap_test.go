package textlayout

import (
	"fmt"
	"math"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
	"unsafe"

	"github.com/ironpark/ggui/internal/fontsys"
	"github.com/ironpark/ggui/internal/grapheme"
	"github.com/ironpark/ggui/internal/third_party/text"
)

func TestWrapSpansCoverTheTextWithinWidth(t *testing.T) {
	t.Parallel()
	face := fontsys.Builtin().Face(14, 0, nil)
	for _, s := range []string{
		"", "one", "the quick brown fox jumps over the lazy dog",
		"line one\nline two\n\nafter blank", "  leading and   inner   spaces",
		"averyveryveryverylongwordwithoutanyspacesinit then short", "한글 텍스트도 잘 감싸야 합니다 한글 텍스트도",
	} {
		for _, w := range []float64{0, 40, 90, 1000} {
			spans := WrapSpans(s, face, w)
			if len(spans) == 0 {
				t.Errorf("%q at %v: no lines", s, w)
				continue
			}
			prev := 0
			for i, sp := range spans {
				if sp.Start < prev || sp.End < sp.Start || sp.End > len(s) {
					t.Fatalf("%q at %v: span %d = %+v out of order", s, w, i, sp)
				}
				for _, r := range s[prev:sp.Start] {
					if r != ' ' && r != '\t' && r != '\n' {
						t.Errorf("%q at %v: %q skipped between lines", s, w, r)
					}
				}
				line := s[sp.Start:sp.End]
				if w > 0 && utf8.RuneCountInString(line) > 1 && Width(line, face) > w {
					t.Errorf("%q at %v: line %q is too wide", s, w, line)
				}
				prev = sp.End
			}
		}
	}
	if got := len(WrapSpans("a\nb\n", face, 0)); got != 3 {
		t.Fatalf("trailing newline gives %d lines, want 3", got)
	}
	if got := len(WrapSpans("the quick brown fox", face, 1000)); got != 1 {
		t.Fatalf("wide line split into %d", got)
	}
	// All-whitespace line wider than maxW must wrap rather than collapse to {0, 0}.
	spaces := strings.Repeat(" ", 20)
	sp := WrapSpans(spaces, face, 20)
	if len(sp) < 2 || sp[0].End == 0 || sp[len(sp)-1].End != len(spaces) {
		t.Fatalf("wide spaces wrapped to %+v, want non-empty spans covering %d bytes", sp, len(spaces))
	}
}

func TestLineOf(t *testing.T) {
	t.Parallel()
	spans := []Span{{0, 3}, {4, 7}, {8, 8}}
	for pos, want := range map[int]int{0: 0, 3: 0, 4: 1, 7: 1, 8: 2, 20: 2} {
		if got := LineOf(spans, pos); got != want {
			t.Errorf("LineOf(%d) = %d, want %d", pos, got, want)
		}
	}
}

// TestWrapBreaksWhereUAX14Allows wraps with every rune ten wide, so the
// breaks are the line-breaking rules' and not a font's.
func TestWrapBreaksWhereUAX14Allows(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		s    string
		maxW float64
		want []string
	}{
		{"after a hyphen", "well-known", 60, []string{"well-", "known"}},
		{"after a slash", "and/or", 50, []string{"and/", "or"}},
		{"between ideographs, not before a full stop", "日本語の文章。次の文", 40, []string{"日本語の", "文章。次", "の文"}},
		{"between Hangul words at spaces", "한글 텍스트", 40, []string{"한글", "텍스트"}},
	} {
		width := func(a, b int) float64 { return 10 * float64(utf8.RuneCountInString(c.s[a:b])) }
		var got []string
		for _, sp := range wrapParagraph(c.s, width, c.maxW) {
			got = append(got, c.s[sp.Start:sp.End])
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: %q at %v wraps to %q, want %q", c.name, c.s, c.maxW, got, c.want)
		}
	}
}

// BenchmarkWrapParagraph wraps a paragraph to a new width each time, as a
// window being resized does.
func BenchmarkWrapParagraph(b *testing.B) {
	face := wrapFace()
	s := benchParagraph()
	w := 200.0
	for b.Loop() {
		w = 200 + math.Mod(w*1.618, 300)
		WrapSpans(s, face, w)
	}
}

// benchParagraph is about 2,000 bytes of words that do not repeat.
func benchParagraph() string {
	var b strings.Builder
	x := uint32(1)
	for b.Len() < 2000 {
		n := 2 + x%8
		for range n {
			x = x*1664525 + 1013904223
			b.WriteByte(byte('a' + x>>24%26))
		}
		b.WriteByte(' ')
	}
	return b.String()
}

// Wrapping keeps no reference to the text it wrapped: the caches it fills,
// its own line breaks' and the shaper's, copy what they key on. An editor
// wraps a new copy of its document at every keystroke, and a cache that
// kept the lines it was given would keep a whole document for each.
func TestWrapKeepsNoTextItWasGiven(t *testing.T) {
	var b strings.Builder
	for i := range 200 {
		fmt.Fprintf(&b, "line %d of a document, 한글 and é and a word long enough to wrap\n", i)
	}
	buf := []byte(b.String())
	freed := make(chan struct{})
	runtime.AddCleanup(&buf[0], func(ch chan struct{}) { close(ch) }, freed)
	doc := unsafe.String(&buf[0], len(buf))
	before := WrapSpans(doc, wrapFace(), 120)
	WrapSpans(doc, fontsys.Builtin().Face(14, 0, nil), 120)
	if again := WrapSpans(strings.Clone(doc), wrapFace(), 120); !slices.Equal(before, again) {
		t.Fatalf("the same text wrapped from the caches as %v, want %v", again, before)
	}
	// Stepping by grapheme remembers the line it last stepped in, and the
	// text it is in: step in another.
	grapheme.Next("elsewhere", 0)
	buf, doc = nil, "" //nolint:ineffassign // drop the text, so that only a cache could keep it
	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	for range 20 {
		runtime.GC()
		select {
		case <-freed:
			return
		case <-tick.C:
		}
	}
	t.Fatal("the text wrapped is still reachable after it was dropped")
}

// breakWordByCluster is breakWord as it was, trying each cluster in turn:
// what breakWord must find, in fewer measures.
func breakWordByCluster(p string, lineStart, wend int, width func(a, b int) float64, maxW float64, lines []Span) ([]Span, int) {
	for j := lineStart; j < wend; {
		k := grapheme.Next(p, j)
		if k < wend && width(lineStart, grapheme.Next(p, k)) > maxW {
			lines = append(lines, Span{lineStart, k})
			lineStart, j = k, k
			continue
		}
		j = k
	}
	return lines, lineStart
}

// A word too wide for a line breaks where trying each cluster in turn
// breaks it: a URL, a run of Hangul (which breaks at spaces only), a run
// of emoji sequences, at widths from under a cluster to most of the word.
func TestBreakWordBreaksWhereEachClusterInTurnDoes(t *testing.T) {
	t.Parallel()
	face := fontsys.Builtin().Face(14, 0, nil)
	words := []string{
		"https://example.com/a/very/long/path/that/keeps/going?with=query&and=more#fragment",
		strings.Repeat("가나다라마바사아자차카타파하", 6),
		strings.Repeat("👩‍💻👨‍👩‍👧🇰🇷👍🏽", 8),
		strings.Repeat("éa", 40),
	}
	for _, w := range words {
		width := func(a, b int) float64 { return Width(w[a:b], face) }
		for _, maxW := range []float64{1, 9, 31, 80, 157, 400} {
			for _, start := range []int{0, grapheme.Next(w, 0)} {
				got, gotStart := breakWord(w, start, len(w), width, maxW, nil)
				want, wantStart := breakWordByCluster(w, start, len(w), width, maxW, nil)
				if !slices.Equal(got, want) || gotStart != wantStart {
					t.Errorf("breakWord(%q from %d, %v) = %v, %d; want %v, %d", w, start, maxW, got, gotStart, want, wantStart)
				}
			}
		}
	}
}

// BenchmarkWrapLongWord wraps a word of 5,000 characters, a pasted URL or
// a line of minified code, to a new width each time.
func BenchmarkWrapLongWord(b *testing.B) {
	face := wrapFace()
	s := strings.Repeat("abcdefghij", 500)
	w := 200.0
	for b.Loop() {
		w = 200 + math.Mod(w*1.618, 300)
		WrapSpans(s, face, w)
	}
}

func BenchmarkPrefixWidths(b *testing.B) {
	face := wrapFace()
	s := "The quick brown fox jumps over the lazy dog, again and again — coffee, office, fluff, AVATAR To We!"
	b.ReportAllocs()
	for b.Loop() {
		pw := PrefixWidths(s, face)
		_ = pw(len(s) / 2)
	}
}

func BenchmarkEllipsize(b *testing.B) {
	face := wrapFace()
	s := strings.Repeat("The quick brown fox jumps over the lazy dog. ", 6)
	pw := PrefixWidths(s, face)
	b.ReportAllocs()
	for b.Loop() {
		_ = EllipsizeBy(s, 0, len(s), pw, 420)
	}
}

func BenchmarkFindLineBreaksASCII(b *testing.B) {
	s := benchParagraph()
	b.SetBytes(int64(len(s)))
	b.ReportAllocs()
	for b.Loop() {
		_ = findLineBreaks(s)
	}
}

func BenchmarkFindLineBreaksMixed(b *testing.B) {
	s := strings.Repeat("The quick brown fox — 빠른 갈색 여우 — 素早い茶色の狐 👍🏽 é ", 30)
	b.SetBytes(int64(len(s)))
	b.ReportAllocs()
	for b.Loop() {
		_ = findLineBreaks(s)
	}
}

// A layout measures a line in the pixels it draws in, hands the width back
// in logical ones, and is given that width to draw the line in. At a
// display scale that is not a power of two the width comes back a rounding
// error short of the line, which must still fit: one line, not cut short.
func TestWrapKeepsALineThatFitsToARoundingError(t *testing.T) {
	t.Parallel()
	short := 0
	for _, scale := range []float64{1.25, 1.5, 1.75, float64(float32(1.6))} {
		for size := 10.0; size <= 16; size += 0.5 {
			face := fontsys.Builtin().Face(size*scale, 0, nil)
			for _, s := range []string{"Refresh", "Install", "Reset defaults", "Export diagnostic bundle", "한글 텍스트"} {
				w := Width(s, face)
				for _, pad := range []float64{0, 8, 13} {
					// What the text is handed back: its width in logical
					// pixels, through a parent that adds its padding to it
					// and takes it off again.
					maxW := ((w/scale + 2*pad) - 2*pad) * scale
					if maxW < w {
						short++
					}
					if lines := Wrap(s, face, maxW); len(lines) != 1 {
						t.Errorf("scale %v size %v pad %v: %q in its own width %v (measured %v) wrapped to %q", scale, size, pad, s, maxW, w, lines)
					}
					if got := Ellipsize(s, face, maxW, false); got != s {
						t.Errorf("scale %v size %v pad %v: %q in its own width %v (measured %v) cut to %q", scale, size, pad, s, maxW, w, got)
					}
				}
			}
		}
	}
	if short == 0 {
		t.Fatal("no width came back short of its line: the test exercises nothing")
	}
}

// Slack lets through a rounding error and nothing that shows: a line a
// hundredth of a pixel too wide still breaks.
func TestWrapBreaksALineWiderThanTheSlack(t *testing.T) {
	t.Parallel()
	face := fontsys.Builtin().Face(14, 0, nil)
	const s = "two words"
	w := Width(s, face)
	if lines := Wrap(s, face, w-0.01); len(lines) != 2 {
		t.Errorf("%q in %v, a hundredth short of its %v: %q, want two lines", s, w-0.01, w, lines)
	}
	if got := Ellipsize(s, face, w-0.01, false); got == s {
		t.Errorf("%q in %v, a hundredth short of its %v, was not cut", s, w-0.01, w)
	}
}

// TestWrapParagraphMatchesLinearExact verifies that the galloping/estimated
// wrapParagraph produces 100% identical spans to the exact word-by-word linear
// wrapParagraphLinear across Latin, CJK, Hangul, Arabic/RTL, ligatures,
// kerning, tracking, emoji, and edge cases.
func TestWrapParagraphMatchesLinearExact(t *testing.T) {
	t.Parallel()
	baseFace := fontsys.Builtin().Face(14, 0, nil)
	trackedPos := fontsys.Builtin().SpacedFace(14, 0, 2.5, nil)
	trackedNeg := fontsys.Builtin().SpacedFace(14, 0, -0.5, nil)

	samples := []struct {
		name string
		s    string
	}{
		{"latin", "The quick brown fox jumps over the lazy dog, again and again, testing word wrapping boundaries."},
		{"kerning_ligatures", "AVATAR To We VA coffee office fluff fjord difficult affine Waffle AV To We fi fl ffi ffl."},
		{"cjk", "日本語のテキストは空白なしで折り返すことができます。次の文も長く続けて確認しましょう。漢字とひらがなとカタカナ。"},
		{"hangul", "빠른 갈색 여우가 게으른 개를 뛰어넘습니다. 한글은 공백에서만 줄바꿈이 일어나야 합니다."},
		{"arabic_rtl", "مرحبا بالعالم هذا نص عربي طويل لاختبار التفاف الأسطر بدقة عالية مع الكلمات المختلفة"},
		{"hebrew_mixed", "Reply from שלום עולם at 10:42 — مرحبا بالعالم, see you soon in the meeting room."},
		{"emoji_combining", "Hello 👍🏽 world 👩‍👩‍👧‍👦 café e\u0301 🇰🇷🇺🇸 flag sequences and more words to wrap nicely."},
		{"long_word_tail", "   supercalifragilisticexpialidocious short next word anotherverylongwordwithoutspaces end"},
		{"spaces_only", strings.Repeat(" ", 40)},
		{"bench_para", benchParagraph()},
	}
	faceSet := []struct {
		name string
		face text.Face
	}{
		{"default", baseFace},
		{"track_pos", trackedPos},
		{"track_neg", trackedNeg},
	}
	widths := []float64{10, 35, 75, 120, 200, 333.3, 600}
	for _, fs := range faceSet {
		for _, sm := range samples {
			width := func(a, b int) float64 { return Width(sm.s[a:b], fs.face) }
			breaks := lineBreaks(sm.s)
			for _, maxW := range widths {
				got := wrapParagraph(sm.s, width, maxW)
				var want []Span
				if !(maxW > 0) || Fits(width(0, len(sm.s)), maxW) {
					want = []Span{{0, len(sm.s)}}
				} else {
					want = wrapParagraphLinear(sm.s, breaks, width, maxW)
				}
				if !slices.Equal(got, want) {
					t.Errorf("%s/%s at maxW=%v:\n got  %v\n want %v", fs.name, sm.name, maxW, got, want)
				}
			}
		}
	}
}

func TestEllipsizeByMatchesLinear(t *testing.T) {
	t.Parallel()
	linear := func(s string, a, b int, width func(int) float64, room float64) int {
		keep := a
		for i := a; i < b; {
			end := grapheme.Next(s, i)
			if end > b || !Fits(width(end), room) {
				break
			}
			keep, i = end, end
		}
		return keep
	}
	face := wrapFace()
	for _, s := range []string{
		"hello world, this is pure ASCII!",
		"a\r\nb\r\ncd",
		"한글과 emoji 👍🏽 and e\u0301te\u0301",
		"ab\u0301cd",
	} {
		pw := PrefixWidths(s, face)
		for _, room := range []float64{-10, 0, 5, 25, 60, 120, 500, math.NaN()} {
			if got, want := EllipsizeBy(s, 0, len(s), pw, room), linear(s, 0, len(s), pw, room); got != want {
				t.Errorf("EllipsizeBy(%q, room=%v) = %d, want %d", s, room, got, want)
			}
		}
		// Interior non-boundary slice on combining mark.
		if s == "ab\u0301cd" {
			if got, want := EllipsizeBy(s, 0, 2, pw, 500), linear(s, 0, 2, pw, 500); got != want {
				t.Errorf("EllipsizeBy(%q, 0, 2) = %d, want %d", s, got, want)
			}
		}
	}
	// Decreasing width function triggers monotonicity fallback to linear behavior.
	nonMono := func(x int) float64 {
		return float64(20-x) * 5
	}
	s := "abcdefghij"
	if got, want := EllipsizeBy(s, 0, len(s), nonMono, 60), linear(s, 0, len(s), nonMono, 60); got != want {
		t.Errorf("EllipsizeBy non-monotonic = %d, want %d", got, want)
	}
}

func TestWrapSpansByIntoReusesBufferAndMatchesWrapSpansBy(t *testing.T) {
	t.Parallel()
	face := wrapFace()
	s := "line one is long enough to wrap cleanly\nline two\n\n" + benchParagraph()
	width := func(a, b int) float64 { return Width(s[a:b], face) }

	want := WrapSpansBy(s, width, 180)
	buf := make([]Span, 0, len(want)+8)
	got := WrapSpansByInto(buf, s, width, 180)
	if !slices.Equal(got, want) {
		t.Fatalf("WrapSpansByInto = %v, want %v", got, want)
	}
	if cap(got) != cap(buf) || &got[0] != &buf[:1][0] {
		t.Fatal("WrapSpansByInto did not reuse caller-provided backing array")
	}

	// Verify ASCII breakWord fast path matches cluster-by-cluster with and without CR.
	for _, word := range []string{
		strings.Repeat("abcdefghij", 20),
		"abc\r\ndef\r\nghi\r\njklmnop",
	} {
		wfn := func(a, b int) float64 { return Width(word[a:b], face) }
		for _, maxW := range []float64{5, 25, 80} {
			g, gs := breakWord(word, 0, len(word), wfn, maxW, nil)
			w, ws := breakWordByCluster(word, 0, len(word), wfn, maxW, nil)
			if !slices.Equal(g, w) || gs != ws {
				t.Errorf("breakWord(%q, %v) = %v/%d, want %v/%d", word, maxW, g, gs, w, ws)
			}
		}
	}
}
