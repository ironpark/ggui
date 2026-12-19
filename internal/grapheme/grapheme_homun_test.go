package grapheme

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
)

var homunGraphemeTokens = []string{
	// ASCII and punctuation
	"a", "Z", "0", " ", "\t", ".", "-", "_",
	// Combining marks (nonspacing & enclosing)
	"e\u0301", "\u0301", "\u0302", "\u0308", "\u20dd", "a\u0301\u0308",
	// ZWJ emoji sequences, skin tones, variation selectors, keycaps, tags
	"\u200d", "\u200c", "\ufe0f", "\ufe0e", "\u20e3",
	"\U0001F468\u200d\U0001F469\u200d\U0001F467",
	"\U0001F469\U0001F3FD\u200d\U0001F4BB",
	"\U0001F469\U0001F3FD\u200d\U0001F4BB\U0001F469\U0001F3FD\u200d\U0001F4BB",
	"\u2764\ufe0f\u200d\U0001F525",
	"\U0001F468\u200d\u200d\U0001F469",
	"\U0001F3FB", "\U0001F3FF", "\U0001F44D", "\U0001F44D\U0001F3FD",
	"1\ufe0f\u20e3",
	"\U0001F3F4\U000E0067\U000E0062\U000E0065\U000E006E\U000E0067\U000E007F",
	// Regional indicator flags (pairs and singles)
	"\U0001F1F0\U0001F1F7", "\U0001F1FA\U0001F1F8", "\U0001F1FA", "\U0001F1F7",
	// Hangul syllables and jamo (L, V, T, LV, LVT)
	"한글", "\u1100", "\u1161", "\u11a8", "\u1100\u1161\u11a8", "\u1100\u1100\u1161\u11a8\u11a8",
	// CJK, RTL, Indic, Prepend
	"漢字", "שלום", "مرحبا", "क्ष", "\u0600",
	// Hard line breaks (CRLF, CR, LF, VT, FF, NEL, LS, PS)
	"\r\n", "\r", "\n", "\v", "\f", "\u0085", "\u2028", "\u2029", "\r\r\n",
	// Lone surrogates encoded as WTF-8 bytes and invalid UTF-8 sequences
	"\xed\xa0\x80", "\xed\xb0\x80", "\xff", "\xfe", "\xc3", "\xc2", "\xe2\x80", "\xf0\x9f", "\x80",
	// Control & format
	"\x00", "\x1b", "\u200b", "\u2060",
}

func genGraphemeInput() homun.Gen[string] {
	return homun.Custom(func(s *homun.Source) string {
		if s.Draw(gen.Chance(1, 5)) {
			// Raw arbitrary bytes for invalid UTF-8 / surrogate stress.
			return string(s.Draw(gen.Bytes(0, 48)))
		}
		parts := s.Draw(gen.SliceOf(gen.OneOfSlice(homunGraphemeTokens), 0, 18))
		return strings.Join(parts, "")
	})
}

func checkGraphemeProps(t *homun.T, s string, recordCoverage bool) {
	if recordCoverage {
		hasZWJ := strings.Contains(s, "\u200d")
		hasHangulJamo := strings.ContainsFunc(s, func(r rune) bool { return r >= 0x1100 && r <= 0x11FF })
		hasRI := strings.ContainsFunc(s, func(r rune) bool { return r >= 0x1F1E6 && r <= 0x1F1FF })
		hasCRLF := strings.Contains(s, "\r\n")
		hasLoneCR := strings.Contains(strings.ReplaceAll(s, "\r\n", ""), "\r")
		hasValid := utf8.ValidString(s)
		t.CoverBool("grapheme:valid_utf8", 25, 10, hasValid)
		t.CoverBool("grapheme:zwj", 15, 30, hasZWJ)
		t.CoverBool("grapheme:hangul_jamo", 10, 30, hasHangulJamo)
		t.CoverBool("grapheme:flag_ri", 10, 30, hasRI)
		t.CoverBool("grapheme:crlf", 5, 30, hasCRLF)
		t.CoverBool("grapheme:lone_cr", 5, 30, hasLoneCR)
	}

	valid := utf8.ValidString(s)

	// Forward vs backward cluster iteration exact mirror symmetry.
	fwd := []int{0}
	for i := 0; i < len(s); {
		n := Next(s, i)
		if n <= i || n > len(s) {
			t.FailureID("grapheme:next_bounds")
			t.Fatalf("Next(%q, %d) = %d, want in (%d, %d]", s, i, n, i, len(s))
		}
		fwd = append(fwd, n)
		i = n
	}

	bwd := []int{len(s)}
	for i := len(s); i > 0; {
		p := Prev(s, i)
		if p >= i || p < 0 {
			t.FailureID("grapheme:prev_bounds")
			t.Fatalf("Prev(%q, %d) = %d, want in [0, %d)", s, i, p, i)
		}
		bwd = append(bwd, p)
		i = p
	}
	slices.Reverse(bwd)
	if !slices.Equal(fwd, bwd) {
		t.FailureID("grapheme:mirror_mismatch")
		t.Fatalf("mirror mismatch for %q: fwd=%v bwd=%v", s, fwd, bwd)
	}

	// Bounds and AppendBounds agree with forward walk and preserve dst prefix.
	gotBounds := Bounds(s)
	if !slices.Equal(gotBounds, fwd) {
		t.FailureID("grapheme:bounds_mismatch")
		t.Fatalf("Bounds(%q) = %v, want %v", s, gotBounds, fwd)
	}
	const sentinel = -999
	appended := AppendBounds([]int{sentinel}, s)
	if appended[0] != sentinel || !slices.Equal(appended[1:], fwd) {
		t.FailureID("grapheme:append_bounds_mismatch")
		t.Fatalf("AppendBounds(%q) = %v, want [%d ... %v]", s, appended, sentinel, fwd)
	}

	// Cluster concatenation == input, and valid UTF-8 boundaries preserved.
	var joined strings.Builder
	for j := 0; j+1 < len(fwd); j++ {
		a, b := fwd[j], fwd[j+1]
		chunk := s[a:b]
		if valid {
			if !utf8.RuneStart(s[a]) || (b < len(s) && !utf8.RuneStart(s[b])) || !utf8.ValidString(chunk) {
				t.FailureID("grapheme:invalid_utf8_boundary")
				t.Fatalf("invalid UTF-8 boundary [%d:%d] in %q -> %q", a, b, s, chunk)
			}
		}
		joined.WriteString(chunk)
	}
	if joined.String() != s {
		t.FailureID("grapheme:concat_mismatch")
		t.Fatalf("cluster concat %q != input %q", joined.String(), s)
	}

	// Extending rune attaches unless preceded by control.
	for _, b := range fwd {
		if b == 0 || b == len(s) {
			continue
		}
		r, _ := utf8.DecodeRuneInString(s[b:])
		q, _ := utf8.DecodeLastRuneInString(s[:b])
		if extends(r) && !isControl(q) {
			t.FailureID("grapheme:split_extending")
			t.Fatalf("cluster split at %d of %q: %U after %U", b, s, r, q)
		}
	}

	// Out-of-bounds clamping on Next and Prev.
	if Next(s, -5) != Next(s, 0) || Next(s, len(s)+5) != len(s) {
		t.FailureID("grapheme:next_clamp")
		t.Fatalf("Next clamp mismatch on %q", s)
	}
	if Prev(s, -5) != 0 || Prev(s, len(s)+5) != Prev(s, len(s)) {
		t.FailureID("grapheme:prev_clamp")
		t.Fatalf("Prev clamp mismatch on %q", s)
	}

	// Step strictly progresses from every byte offset (including mid-rune bytes).
	for i := 0; i <= len(s); i++ {
		n := Next(s, i)
		p := Prev(s, i)
		if i < len(s) && (n <= i || n > len(s)) {
			t.FailureID("grapheme:mid_next_bounds")
			t.Fatalf("Next(%q, %d) = %d", s, i, n)
		}
		if i > 0 && (p < 0 || p >= i) {
			t.FailureID("grapheme:mid_prev_bounds")
			t.Fatalf("Prev(%q, %d) = %d", s, i, p)
		}
		if valid && i < len(s) && utf8.RuneStart(s[i]) {
			if (n < len(s) && !utf8.RuneStart(s[n])) || !utf8.RuneStart(s[p]) {
				t.FailureID("grapheme:mid_utf8_split")
				t.Fatalf("stepping from rune start %d in %q split rune: next=%d prev=%d", i, s, n, p)
			}
		}
	}

	// Runs covers [0, len(s)] with maximal non-empty contiguous slices.
	var runJoined strings.Builder
	prevEnd := 0
	var prevKey int
	firstRun := true
	Runs(s, func(g string) int { return len(g) % 3 }, func(start, end, k int) bool {
		if start != prevEnd || end <= start || end > len(s) {
			t.FailureID("grapheme:runs_bounds")
			t.Fatalf("Runs(%q) bad range [%d:%d] after %d", s, start, end, prevEnd)
		}
		if !firstRun && k == prevKey {
			t.FailureID("grapheme:runs_not_maximal")
			t.Fatalf("Runs(%q) emitted adjacent runs with same key %d", s, k)
		}
		runJoined.WriteString(s[start:end])
		prevEnd, prevKey, firstRun = end, k, false
		return true
	})
	if runJoined.String() != s {
		t.FailureID("grapheme:runs_concat")
		t.Fatalf("Runs(%q) joined to %q", s, runJoined.String())
	}

	// LineBreak forward vs backward mirror symmetry.
	type brk struct{ at, n int }
	var fwdBrk []brk
	for at, n := NextLineBreak(s, 0); n > 0; at, n = NextLineBreak(s, at+n) {
		if at < 0 || at+n > len(s) {
			t.FailureID("grapheme:linebreak_bounds")
			t.Fatalf("NextLineBreak(%q) returned invalid (%d, %d)", s, at, n)
		}
		fwdBrk = append(fwdBrk, brk{at, n})
	}
	var bwdBrk []brk
	for to := len(s); ; {
		at, n := LineBreakBefore(s, to)
		if n == 0 {
			break
		}
		if at < 0 || at+n > to {
			t.FailureID("grapheme:linebreak_before_bounds")
			t.Fatalf("LineBreakBefore(%q, %d) = (%d, %d)", s, to, at, n)
		}
		bwdBrk = append(bwdBrk, brk{at, n})
		to = at
	}
	slices.Reverse(bwdBrk)
	if !slices.Equal(fwdBrk, bwdBrk) {
		t.FailureID("grapheme:linebreak_mirror")
		t.Fatalf("line break mirror mismatch for %q: fwd=%v bwd=%v", s, fwdBrk, bwdBrk)
	}
	if valid {
		for _, b := range fwdBrk {
			if b.at > 0 && b.at < len(s) && Next(s, Prev(s, b.at)) != b.at {
				t.FailureID("grapheme:linebreak_mid_cluster")
				t.Fatalf("line break at %d splits cluster in %q", b.at, s)
			}
		}
	}

	// Negative index safety on LineBreak helpers.
	if got := LineBreak(s, -1); got != 0 {
		t.FailureID("grapheme:linebreak_neg_idx")
		t.Fatalf("LineBreak(%q, -1) = %d, want 0", s, got)
	}
	wantAt, wantN := NextLineBreak(s, 0)
	if at, n := NextLineBreak(s, -1); at != wantAt || n != wantN {
		t.FailureID("grapheme:next_linebreak_neg_idx")
		t.Fatalf("NextLineBreak(%q, -1) = (%d, %d), want (%d, %d)", s, at, n, wantAt, wantN)
	}
	if at, n := LineBreakBefore(s, -1); at != 0 || n != 0 {
		t.FailureID("grapheme:linebreak_before_neg_idx")
		t.Fatalf("LineBreakBefore(%q, -1) = (%d, %d), want (0, 0)", s, at, n)
	}
}

func TestGraphemeHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		s := t.Draw("s", genGraphemeInput())
		checkGraphemeProps(t, s, true)
	}, homun.WithPropID("grapheme_clusters"), homun.WithChecks(200))
}

func FuzzGraphemeHomun(f *testing.F) {
	homun.Fuzz(f, func(t *homun.T) {
		s := t.Draw("s", genGraphemeInput())
		checkGraphemeProps(t, s, false)
	}, homun.WithPropID("grapheme_clusters"))
}

func TestGraphemeLineBreakNegIndexRegressionHomun(t *testing.T) {
	homun.Replay(t, "v1:bb5986be:2:21114107018495ee:0000", func(t *homun.T) {
		s := t.Draw("s", genGraphemeInput())
		checkGraphemeProps(t, s, false)
	}, homun.WithPropID("grapheme_clusters"))
	// Also verify NextLineBreak with negative from clamps to 0.
	if at, n := NextLineBreak("ab\r\nc", -5); at != 2 || n != 2 {
		t.Fatalf("NextLineBreak(\"ab\\r\\nc\", -5) = (%d, %d), want (2, 2)", at, n)
	}
	// Verify canonical UAX #29 clusters: ZWJ chain, Hangul jamo, flag pair/odd RI, CRLF.
	for _, tc := range []struct {
		s    string
		want int
	}{
		{"\U0001F469\U0001F3FD\u200d\U0001F4BB\U0001F469\U0001F3FD\u200d\U0001F4BB", 2},
		{"\u1100\u1161\u11a8", 1},
		{"\U0001F1F0\U0001F1F7\U0001F1FA", 2},
		{"\r\n", 1},
		{"\r\r\n", 2},
		{"\r\u0301", 2},
	} {
		if got := len(Bounds(tc.s)) - 1; got != tc.want {
			t.Fatalf("cluster count(%q) = %d, want %d (bounds=%v)", tc.s, got, tc.want, Bounds(tc.s))
		}
	}
}
