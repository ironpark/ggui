package a11y

import (
	"math"
	"strings"
	"testing"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
)

var homunA11yTokens = []string{
	"a", "Z", " ", "\t",
	"e\u0301", "\u0301", "é",
	"\U0001F600", "\U0001F468\u200d\U0001F469\u200d\U0001F467",
	"\U0001F469\U0001F3FD\u200d\U0001F4BB",
	"\U0001F1F0\U0001F1F7", "\U0001F1FA",
	"한글", "\u1100\u1161\u11a8", "漢字", "שלום",
	"\r\n", "\r", "\n", "\u2028",
	"\xed\xa0\x80", "\xff", "\xfe", "\xc3", "\xe2\x80",
}

type a11yTextCase struct {
	s      string
	u      int
	length int
	selA   int
	selB   int
	breaks uint64
}

func genA11yTextCase() homun.Gen[a11yTextCase] {
	return homun.Custom(func(s *homun.Source) a11yTextCase {
		var str string
		if s.Draw(gen.Chance(1, 5)) {
			str = string(s.Draw(gen.Bytes(0, 40)))
		} else {
			parts := s.Draw(gen.SliceOf(gen.OneOfSlice(homunA11yTokens), 0, 14))
			str = strings.Join(parts, "")
		}
		edgeOffset := gen.OneOfGen(
			gen.IntRange(-4, 40),
			gen.OneOf(0, -1, math.MinInt, math.MaxInt-1, math.MaxInt),
		)
		edgeSel := gen.OneOfGen(
			gen.IntRange(-2, max(len(str)+2, 2)),
			gen.OneOf(0, len(str), -1, math.MinInt, math.MaxInt),
		)
		return a11yTextCase{
			s:      str,
			u:      s.Draw(edgeOffset),
			length: s.Draw(edgeOffset),
			selA:   s.Draw(edgeSel),
			selB:   s.Draw(edgeSel),
			breaks: s.Draw(gen.Uint64()),
		}
	})
}

func checkA11yTextProps(t *homun.T, c a11yTextCase, recordCoverage bool) {
	s := c.s
	valid := utf8.ValidString(s)
	hasAstral := strings.ContainsFunc(s, func(r rune) bool { return r > 0xFFFF })
	hasZWJ := strings.Contains(s, "\u200d")
	hasCRLF := strings.Contains(s, "\r\n")
	backwardsSel := c.selA > c.selB
	overflowProbe := c.u > math.MaxInt/2 || c.length > math.MaxInt/2 || c.u < math.MinInt/2 || c.length < math.MinInt/2
	if recordCoverage {
		t.CoverBool("a11y:valid_utf8", 25, 10, valid)
		t.CoverBool("a11y:astral", 20, 15, hasAstral)
		t.CoverBool("a11y:zwj", 15, 25, hasZWJ)
		t.CoverBool("a11y:crlf", 5, 30, hasCRLF)
		t.CoverBool("a11y:backwards_sel", 15, 15, backwardsSel)
		t.CoverBool("a11y:overflow_probe", 5, 30, overflowProbe)
	}

	starts := runeStarts(s)
	isStart := make(map[int]bool, len(starts))
	for _, b := range starts {
		isStart[b] = true
	}
	units := len(utf16.Encode([]rune(s)))
	if got := axUTF16Len(s); got != units {
		t.FailureID("a11y:utf16_len")
		t.Fatalf("axUTF16Len(%q) = %d, want %d", s, got, units)
	}

	// Exact round-trip symmetry for every rune start.
	for _, b := range starts {
		u := axUTF16At(s, b)
		if back := axByteAt(s, u); back != b {
			t.FailureID("a11y:roundtrip")
			t.Fatalf("byte %d -> utf16 %d -> byte %d in %q", b, u, back, s)
		}
	}

	// axByteAt always lands on a valid boundary in [0, len(s)] and never splits UTF-8.
	b := axByteAt(s, c.u)
	if b < 0 || b > len(s) || !isStart[b] {
		t.FailureID("a11y:byte_at_boundary")
		t.Fatalf("axByteAt(%q, %d) = %d, not a rune boundary", s, c.u, b)
	}
	if valid && b < len(s) && !utf8.RuneStart(s[b]) {
		t.FailureID("a11y:byte_at_utf8")
		t.Fatalf("axByteAt(%q, %d) = %d split UTF-8", s, c.u, b)
	}

	// ByteRange must remain ordered, valid UTF-8, and immune to loc+length integer overflow.
	n := Node{Value: s, Runs: layOut(s, c.breaks)}
	n.indexRuns()
	unindexed := Node{Value: s, Runs: n.Runs}

	start, end := ByteRange(n, c.u, c.length)
	if start < 0 || start > end || end > len(s) || !isStart[start] || !isStart[end] {
		t.FailureID("a11y:byte_range_bounds")
		t.Fatalf("ByteRange(%q, %d, %d) = [%d:%d]", s, c.u, c.length, start, end)
	}
	if c.length > 0 && c.u >= 0 && c.u < units {
		// Adding positive length to a valid offset must never shrink end below what max uint would reach.
		if c.u > math.MaxInt-c.length && end != len(s) {
			t.FailureID("a11y:byte_range_overflow")
			t.Fatalf("ByteRange(%q, %d, %d) overflowed to [%d:%d], want end=%d", s, c.u, c.length, start, end, len(s))
		}
	}
	if got := StringForRange(n, c.u, c.length); valid && !utf8.ValidString(got) {
		t.FailureID("a11y:string_for_range_utf8")
		t.Fatalf("StringForRange(%q, %d, %d) = %q invalid UTF-8", s, c.u, c.length, got)
	}

	// Indexed vs unindexed parity across queries.
	if CharCount(n) != CharCount(unindexed) {
		t.FailureID("a11y:index_char_count")
		t.Fatalf("CharCount mismatch on %q: indexed=%d raw=%d", s, CharCount(n), CharCount(unindexed))
	}
	if LineForIndex(n, c.u) != LineForIndex(unindexed, c.u) {
		t.FailureID("a11y:index_line_for")
		t.Fatalf("LineForIndex(%d) mismatch on %q", c.u, s)
	}
	us, ue := ByteRange(unindexed, c.u, c.length)
	if start != us || end != ue {
		t.FailureID("a11y:index_byte_range")
		t.Fatalf("ByteRange(%d, %d) mismatch on %q: indexed=[%d:%d] raw=[%d:%d]", c.u, c.length, s, start, end, us, ue)
	}

	// Concatenating all line ranges must equal input string and sum to total UTF-16 units.
	lines := max(len(n.Runs), 1)
	var concat strings.Builder
	totalUnits := 0
	for i := range lines {
		loc, ln, ok := RangeForLine(n, i)
		if !ok || loc != totalUnits || ln < 0 {
			t.FailureID("a11y:range_for_line")
			t.Fatalf("RangeForLine(%d) = (%d, %d, %v), want loc=%d", i, loc, ln, ok, totalUnits)
		}
		concat.WriteString(StringForRange(n, loc, ln))
		totalUnits += ln
	}
	if totalUnits != units || concat.String() != s {
		t.FailureID("a11y:line_concat")
		t.Fatalf("line concat mismatch for %q: units=%d/%d got=%q", s, totalUnits, units, concat.String())
	}

	// Selection handles backwards and out-of-bounds byte offsets cleanly.
	n.SelStart, n.SelEnd = c.selA, c.selB
	unindexed.SelStart, unindexed.SelEnd = c.selA, c.selB
	loc, ln := Selection(n)
	uloc, uln := Selection(unindexed)
	if loc != uloc || ln != uln || loc < 0 || ln < 0 || loc+ln > units {
		t.FailureID("a11y:selection_bounds")
		t.Fatalf("Selection(%q, %d, %d) = %d+%d (raw %d+%d), units=%d", s, c.selA, c.selB, loc, ln, uloc, uln, units)
	}
	if sel := Selected(n); valid && !utf8.ValidString(sel) {
		t.FailureID("a11y:selected_utf8")
		t.Fatalf("Selected(%q, %d, %d) = %q invalid UTF-8", s, c.selA, c.selB, sel)
	}
	if il := InsertionLine(n); il < 0 || il >= lines || il != InsertionLine(unindexed) {
		t.FailureID("a11y:insertion_line")
		t.Fatalf("InsertionLine mismatch/bounds on %q: %d", s, il)
	}

	// RectForRange is finite and within layout bounds.
	full := Rct(Pt(0, 0), Sz(100, 20))
	rect := RectForRange(SemNode{Node: n, Full: full}, c.u, c.length)
	if math.IsNaN(rect.Origin.X) || math.IsNaN(rect.Origin.Y) || math.IsNaN(rect.Size.W) || math.IsNaN(rect.Size.H) ||
		math.IsInf(rect.Origin.X, 0) || math.IsInf(rect.Size.W, 0) || rect.Size.W < 0 || rect.Size.H < 0 {
		t.FailureID("a11y:rect_invalid")
		t.Fatalf("RectForRange(%q, %d, %d) = %+v", s, c.u, c.length, rect)
	}
}

func TestA11yTextHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		c := t.Draw("case", genA11yTextCase())
		checkA11yTextProps(t, c, true)
	}, homun.WithPropID("a11y_text_offsets"), homun.WithChecks(200))
}

func FuzzA11yTextHomun(f *testing.F) {
	homun.Fuzz(f, func(t *homun.T) {
		c := t.Draw("case", genA11yTextCase())
		checkA11yTextProps(t, c, false)
	}, homun.WithPropID("a11y_text_offsets"))
}

func TestA11yByteRangeOverflowRegressionHomun(t *testing.T) {
	homun.Replay(t, "v1:3a57284a:13:c0036fa0305b1c1d:00010800000301030000000000", func(t *homun.T) {
		c := t.Draw("case", genA11yTextCase())
		checkA11yTextProps(t, c, false)
	}, homun.WithPropID("a11y_text_offsets"))
	n := Node{Value: "\U0001F468\u200d\U0001F469\u200d\U0001F467"}
	if start, end := ByteRange(n, 2, math.MaxInt-1); start != 4 || end != len(n.Value) {
		t.Fatalf("ByteRange overflow regression: got [%d:%d], want [4:%d]", start, end, len(n.Value))
	}
	if start, end := ByteRange(n, math.MaxInt, 10); start != len(n.Value) || end != len(n.Value) {
		t.Fatalf("ByteRange max loc regression: got [%d:%d], want [%d:%d]", start, end, len(n.Value), len(n.Value))
	}
	if start, end := ByteRange(n, -5, 10); start != 0 || end != 11 {
		t.Fatalf("ByteRange neg loc+pos len: got [%d:%d], want [0:11]", start, end)
	}
}
