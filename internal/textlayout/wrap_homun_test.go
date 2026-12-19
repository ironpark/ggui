package textlayout

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/ironpark/ggui/internal/grapheme"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
)

var homunWrapTokens = []string{
	"a", "word", "superlongwordwithoutbreaks", " ", "   ", "\t", "-",
	"e\u0301", "한글", "日本語", "שלום",
	"\U0001F469\U0001F3FD\u200d\U0001F4BB", "\U0001F1F0\U0001F1F7",
	"\r\n", "\r", "\n", "\v", "\f", "\u0085", "\u2028", "\u2029", "\r\r\n",
	"\u00a0", "a\u0301b", "\xed\xa0\x80", "\xff\xfe",
}

type wrapDiffInput struct {
	s      string
	maxW   float64
	splits []int
}

func (in wrapDiffInput) String() string {
	return fmt.Sprintf("s=%q maxW=%v splits=%v", in.s, in.maxW, in.splits)
}

func genWrapWidth() homun.Gen[float64] {
	return gen.OneOfGen(
		gen.FloatRange(0.0, 220.0),
		gen.OneOf(
			0.0,
			math.Copysign(0, -1),
			-1.0,
			-100.0,
			1e-6,
			12.0,
			40.0,
			120.0,
			math.Inf(1),
			math.Inf(-1),
			math.NaN(),
		),
	)
}

func genWrapDiffInput() homun.Gen[wrapDiffInput] {
	return homun.Custom(func(s *homun.Source) wrapDiffInput {
		parts := s.Draw(gen.SliceOf(gen.OneOfSlice(homunWrapTokens), 0, 14))
		text := strings.Join(parts, "")
		maxW := s.Draw(genWrapWidth())
		// Choose arbitrary interior byte offsets on grapheme boundaries to mimic styled spans.
		bounds := grapheme.Bounds(text)
		var splits []int
		if len(bounds) > 2 {
			raw := s.Draw(gen.SliceOf(gen.IntRange(1, len(bounds)-2), 0, 8))
			slices.Sort(raw)
			raw = slices.Compact(raw)
			for _, idx := range raw {
				splits = append(splits, bounds[idx])
			}
		}
		return wrapDiffInput{s: text, maxW: maxW, splits: splits}
	})
}

type wrapDiffOutput struct {
	lines  []string
	widths []float64
}

func equalWrapDiff(a, b wrapDiffOutput) bool {
	if !slices.Equal(a.lines, b.lines) || len(a.widths) != len(b.widths) {
		return false
	}
	for i := range a.widths {
		if a.widths[i] != b.widths[i] {
			return false
		}
	}
	return true
}

// additiveMetric measures s[a:b] additively per grapheme cluster using integer
// advance widths so whole-line and arbitrary-span sums match exactly when
// font metrics match.
func additiveMetric(s string) func(a, b int) float64 {
	bounds := grapheme.Bounds(s)
	prefix := make([]float64, len(bounds))
	for i := 0; i+1 < len(bounds); i++ {
		g := s[bounds[i]:bounds[i+1]]
		adv := 7.0
		switch {
		case g == " ":
			adv = 4.0
		case g == "\t":
			adv = 16.0
		case len(g) > 2:
			adv = 14.0
		}
		prefix[i+1] = prefix[i] + adv
	}
	lookup := func(off int) float64 {
		idx, _ := slices.BinarySearch(bounds, off)
		if idx >= len(prefix) {
			return prefix[len(prefix)-1]
		}
		return prefix[idx]
	}
	return func(a, b int) float64 {
		if b <= a {
			return 0
		}
		return lookup(b) - lookup(a)
	}
}

// splitSpanMetric sums the base metric over arbitrary caller span boundaries.
func splitSpanMetric(base func(a, b int) float64, splits []int) func(a, b int) float64 {
	return func(a, b int) float64 {
		if b <= a {
			return 0
		}
		sum := 0.0
		cur := a
		for _, sp := range splits {
			if sp <= cur {
				continue
			}
			if sp >= b {
				break
			}
			sum += base(cur, sp)
			cur = sp
		}
		sum += base(cur, b)
		return sum
	}
}

var wrapSpansVsWrapDiff = homun.DiffSpec[wrapDiffInput, wrapDiffOutput]{
	Gen: genWrapDiffInput(),
	Reference: func(in wrapDiffInput) (wrapDiffOutput, error) {
		face := wrapFace()
		lines := Wrap(in.s, face, in.maxW)
		widths := make([]float64, len(lines))
		for i, ln := range lines {
			widths[i] = Width(ln, face)
		}
		return wrapDiffOutput{lines: lines, widths: widths}, nil
	},
	Candidate: func(in wrapDiffInput) (wrapDiffOutput, error) {
		face := wrapFace()
		spans := WrapSpans(in.s, face, in.maxW)
		lines := make([]string, len(spans))
		widths := make([]float64, len(spans))
		for i, sp := range spans {
			lines[i] = in.s[sp.Start:sp.End]
			widths[i] = Width(lines[i], face)
		}
		return wrapDiffOutput{lines: lines, widths: widths}, nil
	},
	Equal: equalWrapDiff,
}

var wrapArbitrarySpansDiff = homun.DiffSpec[wrapDiffInput, wrapDiffOutput]{
	Gen: genWrapDiffInput(),
	Reference: func(in wrapDiffInput) (wrapDiffOutput, error) {
		m := additiveMetric(in.s)
		spans := WrapSpansBy(in.s, m, in.maxW)
		lines := make([]string, len(spans))
		widths := make([]float64, len(spans))
		for i, sp := range spans {
			lines[i] = in.s[sp.Start:sp.End]
			widths[i] = m(sp.Start, sp.End)
		}
		return wrapDiffOutput{lines: lines, widths: widths}, nil
	},
	Candidate: func(in wrapDiffInput) (wrapDiffOutput, error) {
		base := additiveMetric(in.s)
		split := splitSpanMetric(base, in.splits)
		spans := WrapSpansBy(in.s, split, in.maxW)
		lines := make([]string, len(spans))
		widths := make([]float64, len(spans))
		for i, sp := range spans {
			lines[i] = in.s[sp.Start:sp.End]
			widths[i] = split(sp.Start, sp.End)
		}
		return wrapDiffOutput{lines: lines, widths: widths}, nil
	},
	Equal: equalWrapDiff,
}

func TestWrapDiffHomun(t *testing.T) {
	homun.CheckDiff(t, wrapSpansVsWrapDiff, homun.WithPropID("textlayout_wrap_vs_spans"), homun.WithChecks(200))
	homun.CheckDiff(t, wrapArbitrarySpansDiff, homun.WithPropID("textlayout_wrap_arbitrary_spans"), homun.WithChecks(200))
}

func FuzzWrapDiffHomun(f *testing.F) {
	homun.Fuzz(f, homun.DiffProperty(wrapArbitrarySpansDiff), homun.WithPropID("textlayout_wrap_arbitrary_spans"))
}

func checkWrapEdgesProps(t *homun.T, in wrapDiffInput, recordCoverage bool) {
	s, maxW := in.s, in.maxW
	if recordCoverage {
		kind := "finite_pos"
		switch {
		case math.IsNaN(maxW):
			kind = "nan"
		case math.IsInf(maxW, 1):
			kind = "pos_inf"
		case math.IsInf(maxW, -1):
			kind = "neg_inf"
		case maxW == 0:
			kind = "zero"
		case maxW < 0:
			kind = "neg"
		}
		t.CoverOneOf("wrap:width_kind", 3, kind, "finite_pos", "zero", "neg", "pos_inf", "neg_inf", "nan")
		t.CoverBool("wrap:crlf", 5, 30, strings.Contains(s, "\r\n"))
		t.CoverBool("wrap:lone_cr", 5, 30, strings.Contains(strings.ReplaceAll(s, "\r\n", ""), "\r"))
	}

	face := wrapFace()
	spans := WrapSpans(s, face, maxW)
	lines := Wrap(s, face, maxW)
	if len(spans) != len(lines) {
		t.FailureID("wrap:len_mismatch")
		t.Fatalf("WrapSpans(%q, %v)=%d != Wrap=%d", s, maxW, len(spans), len(lines))
	}
	lineCount := LineCount(s)
	if len(BreakSpans(s)) != lineCount {
		t.FailureID("wrap:break_spans_count")
		t.Fatalf("BreakSpans(%q) != LineCount=%d", s, lineCount)
	}
	if len(spans) < lineCount {
		t.FailureID("wrap:fewer_than_hard_lines")
		t.Fatalf("WrapSpans(%q, %v) produced %d spans < LineCount %d", s, maxW, len(spans), lineCount)
	}
	if !(maxW > 0) || math.IsInf(maxW, 1) {
		if len(spans) != lineCount {
			t.FailureID("wrap:degenerate_width_splits")
			t.Fatalf("WrapSpans(%q, %v) produced %d spans, want %d hard lines", s, maxW, len(spans), lineCount)
		}
	}

	valid := utf8.ValidString(s)
	prev := 0
	for i, sp := range spans {
		if sp.Start < prev || sp.End < sp.Start || sp.End > len(s) {
			t.FailureID("wrap:span_order")
			t.Fatalf("span %d %+v out of order after %d for %q", i, sp, prev, s)
		}
		ln := s[sp.Start:sp.End]
		if ln != lines[i] {
			t.FailureID("wrap:span_line_mismatch")
			t.Fatalf("span %d %q != Wrap line %q", i, ln, lines[i])
		}
		if strings.ContainsAny(ln, hardBreaks) {
			t.FailureID("wrap:hard_break_inside_line")
			t.Fatalf("line %d %q contains hard break for %q", i, ln, s)
		}
		if valid && (!utf8.ValidString(ln) || breaksInsideWord(s, sp.Start) || breaksInsideWord(s, sp.End)) {
			t.FailureID("wrap:cut_grapheme")
			t.Fatalf("line %d %q cuts grapheme in %q", i, ln, s)
		}
		if got := LineOf(spans, sp.Start); got != i {
			t.FailureID("wrap:line_of")
			t.Fatalf("LineOf(%d) = %d, want %d", sp.Start, got, i)
		}
		prev = sp.End
	}

	// OneLine & OneLineMap round-trip invariants (CRLF / lone CR / Unicode line breaks).
	one := OneLine(s)
	if _, n := grapheme.NextLineBreak(one, 0); n != 0 {
		t.FailureID("wrap:oneline_has_break")
		t.Fatalf("OneLine(%q) = %q still contains hard break", s, one)
	}
	reused := MapOneLine("a\r\nb\u2028c", OneLineMap{})
	om := MapOneLine(s, reused)
	for b, d := 0, 0; b <= len(s); d++ {
		n := max(grapheme.LineBreak(s, b), 1)
		if om.To(b) != d || om.From(d) != b {
			t.FailureID("wrap:oneline_map")
			t.Fatalf("OneLineMap mismatch on %q at b=%d d=%d: To=%d From=%d", s, b, d, om.To(b), om.From(d))
		}
		if b == len(s) {
			break
		}
		b += n
	}

	// PrefixWidths must stay finite and monotonic on every hard line.
	for _, ln := range lines {
		if !utf8.ValidString(ln) {
			continue
		}
		pw := PrefixWidths(ln, face)
		prevW := 0.0
		for b := range ln {
			w := pw(b)
			if math.IsNaN(w) || math.IsInf(w, 0) || w < prevW-1e-6 {
				t.FailureID("wrap:prefix_widths_invalid")
				t.Fatalf("PrefixWidths(%q)(%d) = %v (prev=%v)", ln, b, w, prevW)
			}
			prevW = w
		}
		fullW := pw(len(ln))
		if math.IsNaN(fullW) || math.IsInf(fullW, 0) || math.Abs(fullW-Width(ln, face)) > 0.01 {
			t.FailureID("wrap:prefix_widths_mismatch")
			t.Fatalf("PrefixWidths(%q)(len) = %v != Width=%v", ln, fullW, Width(ln, face))
		}
	}

	// Ellipsize invariants across 0, negative, Inf, NaN widths.
	for _, cut := range []bool{false, true} {
		ell := Ellipsize(s, face, maxW, cut)
		if valid && !utf8.ValidString(ell) {
			t.FailureID("wrap:ellipsize_utf8")
			t.Fatalf("Ellipsize(%q, %v, %v) = %q invalid UTF-8", s, maxW, cut, ell)
		}
		if (math.IsNaN(maxW) || maxW <= 0) && (cut || (len(s) > 0 && Width(s, face) > maxW) || math.IsNaN(maxW)) && ell != Ellipsis {
			if math.IsNaN(maxW) && len(s) == 0 && !cut {
				continue
			}
			t.FailureID("wrap:ellipsize_nan_or_neg_width")
			t.Fatalf("Ellipsize(%q, %v, %v) = %q, want %q", s, maxW, cut, ell, Ellipsis)
		}
		if math.IsInf(maxW, 1) && !cut && ell != s {
			t.FailureID("wrap:ellipsize_inf")
			t.Fatalf("Ellipsize(%q, +Inf, false) = %q, want input", s, ell)
		}
	}
}

func TestWrapEdgesHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		in := t.Draw("in", genWrapDiffInput())
		checkWrapEdgesProps(t, in, true)
	}, homun.WithPropID("textlayout_wrap_edges"), homun.WithChecks(200))
}

func FuzzWrapEdgesHomun(f *testing.F) {
	homun.Fuzz(f, func(t *homun.T) {
		in := t.Draw("in", genWrapDiffInput())
		checkWrapEdgesProps(t, in, false)
	}, homun.WithPropID("textlayout_wrap_edges"))
}

func TestWrapEllipsizeNaNRegressionHomun(t *testing.T) {
	homun.Replay(t, "v1:31ad8eec:5:512e4638e8bf6eed:010000010a", func(t *homun.T) {
		in := t.Draw("in", genWrapDiffInput())
		checkWrapEdgesProps(t, in, false)
	}, homun.WithPropID("textlayout_wrap_edges"))
	face := wrapFace()
	if got := Ellipsize("a", face, math.NaN(), false); got != Ellipsis {
		t.Fatalf("Ellipsize(NaN, false) = %q, want %q", got, Ellipsis)
	}
	if got := Ellipsize("hello", face, math.NaN(), true); got != Ellipsis {
		t.Fatalf("Ellipsize(NaN, true) = %q, want %q", got, Ellipsis)
	}
}
