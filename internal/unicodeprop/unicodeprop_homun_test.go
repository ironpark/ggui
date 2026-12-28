package unicodeprop_test

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/ironpark/ggui/internal/fontsys"
	"github.com/ironpark/ggui/internal/grapheme"
	"github.com/ironpark/ggui/internal/unicodeprop"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
)

var homunUnicodeTokens = []string{
	// ASCII prose, numbers, URLs, brackets, punctuation, control chars
	"a", "Z", "0", "9", " ", "\t", ".", ",", ":", ";", "!", "?", "-", "/", "\\",
	"(", ")", "[", "]", "{", "}", "\"", "'", "$", "%", "+", "#", "*", "_",
	"http://a.io/x-y", "1,000.50", "(100)%", "\x00", "\x1b", "\x7f",
	// Hard breaks
	"\r\n", "\r", "\n", "\v", "\f", "\u0085", "\u2028", "\u2029", "\r\r\n",
	// Combining marks, format, joiners, spaces, glue
	"e\u0301", "\u0301", "\u0308", "\u20dd", "\u200b", "\u200c", "\u200d",
	"\u2060", "\u00a0", "\u00ad", "\ufe0f", "\ufe0e", "\u20e3",
	// Smart quotes, East Asian punctuation, dashes, ellipsis
	"“", "”", "‘", "’", "«", "»", "—", "…", "（", "）", "「", "」", "。", "、",
	// Korean Hangul syllables and conjoining/compatibility jamo
	"한글", "빠른", "\u1100", "\u1161", "\u11a8", "\u1100\u1161\u11a8", "\u3131",
	// CJK BMP, Japanese kana (including CJ small kana), SIP Plane 2 ideograph
	"漢字", "素早い", "っ", "ゃ", "𠀀",
	// Emoji: default, text-default, skin tone, keycap, ZWJ families, double ZWJ, tag flag, unassigned ExtPict
	"😀", "❤", "❤\ufe0f", "©", "©\ufe0f", "😀\ufe0e", "1\ufe0f\u20e3", "#\u20e3",
	"\U0001F3FB", "\U0001F3FD", "\U0001F44D", "\U0001F44D\U0001F3FD",
	"\U0001F468\u200d\U0001F469\u200d\U0001F467",
	"\U0001F469\U0001F3FD\u200d\U0001F4BB",
	"\U0001F469\U0001F3FD\u200d\U0001F4BB\U0001F469\U0001F3FD\u200d\U0001F4BB",
	"\U0001F468\u200d\u200d\U0001F469",
	"\U0001F3F4\U000E0067\U000E0062\U000E0073\U000E0063\U000E0074\U000E007F",
	"\U0001FA60", "\U0001FC00",
	// Regional indicators (pairs & singles)
	"\U0001F1F0\U0001F1F7", "\U0001F1FA\U0001F1F8", "\U0001F1FA", "\U0001F1F7",
	// Indic conjuncts (GB9c) & Brahmic orthographic syllables (LB28a) & Thai SA
	"क्ष", "क\u094d\u200dष", "क\u094d", "कि", "◌", "\u094d", "กข\u0e34",
	// RTL: Arabic (including Prepend U+0600) & Hebrew (HL)
	"مرحبا", "\u0600", "שלום", "א",
	// Invalid UTF-8 / WTF-8 surrogate byte fragments
	"\xed\xa0\x80", "\xff", "\xfe", "\xc3", "\xe2\x80", "\xf0\x9f", "\x80",
}

func genUnicodeText() homun.Gen[string] {
	return homun.Custom(func(s *homun.Source) string {
		if s.Draw(gen.Chance(1, 8)) {
			return string(s.Draw(gen.Bytes(0, 48)))
		}
		if s.Draw(gen.Chance(1, 8)) {
			// Pure ASCII stress for fast path.
			return s.Draw(gen.StringFrom("abcXYZ012 -.,:;!?/()[]{}\"'$%+\t\r\n\x00\x7f", 0, 48))
		}
		parts := s.Draw(gen.SliceOf(gen.OneOfSlice(homunUnicodeTokens), 0, 20))
		return strings.Join(parts, "")
	})
}

func TestGraphemeParityHomun(t *testing.T) {
	t.Parallel()
	homun.Check(t, func(t *homun.T) {
		s := t.Draw("s", genUnicodeText())

		hasValid := utf8.ValidString(s)
		hasZWJ := strings.Contains(s, "\u200d")
		hasHangul := strings.ContainsFunc(s, isHangulRef)
		hasRI := strings.ContainsFunc(s, func(r rune) bool { return r >= 0x1F1E6 && r <= 0x1F1FF })
		hasIndic := strings.ContainsRune(s, '\u094d')
		hasCRLF := strings.Contains(s, "\r\n")
		t.CoverBool("grapheme:valid_utf8", 25, 10, hasValid)
		t.CoverBool("grapheme:zwj", 10, 20, hasZWJ)
		t.CoverBool("grapheme:hangul", 10, 20, hasHangul)
		t.CoverBool("grapheme:flag_ri", 10, 20, hasRI)
		t.CoverBool("grapheme:indic", 5, 30, hasIndic)
		t.CoverBool("grapheme:crlf", 5, 30, hasCRLF)

		// 1. AppendGraphemeBounds matches internal/grapheme.Bounds and preserves prefix.
		const sentinel = -777
		appended := unicodeprop.AppendGraphemeBounds([]int{sentinel}, s)
		if appended[0] != sentinel {
			t.FailureID("grapheme:prefix_corrupted")
			t.Fatalf("prefix corrupted: got %v", appended)
		}
		gotBounds := appended[1:]
		wantBounds := grapheme.AppendBounds(nil, s)
		if !slices.Equal(gotBounds, wantBounds) {
			t.FailureID("grapheme:bounds_parity")
			t.Fatalf("AppendGraphemeBounds(%q) = %v, want %v", s, gotBounds, wantBounds)
		}

		// 2. Forward NextGrapheme walk == AppendGraphemeBounds.
		fwd := []int{0}
		for i := 0; i < len(s); {
			n := unicodeprop.NextGrapheme(s, i)
			if n <= i || n > len(s) {
				t.FailureID("grapheme:next_range")
				t.Fatalf("NextGrapheme(%q, %d) = %d", s, i, n)
			}
			fwd = append(fwd, n)
			i = n
		}
		if !slices.Equal(fwd, gotBounds) {
			t.FailureID("grapheme:fwd_mismatch")
			t.Fatalf("NextGrapheme walk %v != AppendGraphemeBounds %v for %q", fwd, gotBounds, s)
		}

		// 3. Backward PrevGrapheme walk == reverse(AppendGraphemeBounds).
		bwd := []int{len(s)}
		for i := len(s); i > 0; {
			p := unicodeprop.PrevGrapheme(s, i)
			if p < 0 || p >= i {
				t.FailureID("grapheme:prev_range")
				t.Fatalf("PrevGrapheme(%q, %d) = %d", s, i, p)
			}
			bwd = append(bwd, p)
			i = p
		}
		slices.Reverse(bwd)
		if !slices.Equal(bwd, gotBounds) {
			t.FailureID("grapheme:bwd_mismatch")
			t.Fatalf("PrevGrapheme walk %v != AppendGraphemeBounds %v for %q", bwd, gotBounds, s)
		}

		// 4. Every byte offset (including mid-rune, mid-cluster, and out-of-bounds) matches grapheme.Next/Prev.
		for i := -1; i <= len(s)+1; i++ {
			if gn, wn := unicodeprop.NextGrapheme(s, i), grapheme.Next(s, i); gn != wn {
				t.FailureID("grapheme:mid_next_parity")
				t.Fatalf("NextGrapheme(%q, %d) = %d, want %d (bounds=%v)", s, i, gn, wn, wantBounds)
			}
			if gp, wp := unicodeprop.PrevGrapheme(s, i), grapheme.Prev(s, i); gp != wp {
				t.FailureID("grapheme:mid_prev_parity")
				t.Fatalf("PrevGrapheme(%q, %d) = %d, want %d (bounds=%v)", s, i, gp, wp, wantBounds)
			}
		}
	}, homun.WithChecks(400), homun.WithStrictCoverage())
}

func TestLineBreakParityHomun(t *testing.T) {
	t.Parallel()
	homun.Check(t, func(t *homun.T) {
		s := t.Draw("s", genUnicodeText())
		keepAll := t.Draw("keepAll", gen.Bool())

		hasHangul := strings.ContainsFunc(s, isHangulRef)
		hasQuote := strings.ContainsAny(s, "“”‘’«»\"'")
		hasNum := strings.ContainsAny(s, "0123456789")
		hasCJK := strings.ContainsAny(s, "漢字素早いっゃ𠀀")
		hasHebrew := strings.ContainsAny(s, "שלוםא")
		hasIndic := strings.ContainsAny(s, "कष◌\u094d")
		hasEmoji := unicodeprop.MayHoldEmoji(s)
		t.CoverBool("lb:keep_all", 25, 25, keepAll)
		t.CoverBool("lb:hangul", 10, 20, hasHangul)
		t.CoverBool("lb:quote", 15, 20, hasQuote)
		t.CoverBool("lb:num", 15, 20, hasNum)
		t.CoverBool("lb:cjk", 10, 20, hasCJK)
		t.CoverBool("lb:hebrew", 5, 30, hasHebrew)
		t.CoverBool("lb:indic", 5, 30, hasIndic)
		t.CoverBool("lb:emoji", 15, 20, hasEmoji)

		// 1. AppendLineBreaks matches reference UAX #14 + grapheme + keepAll and preserves prefix.
		const sentinel = -555
		appended := unicodeprop.AppendLineBreaks([]int{sentinel}, s, keepAll)
		if appended[0] != sentinel {
			t.FailureID("lb:prefix_corrupted")
			t.Fatalf("prefix corrupted: %v", appended)
		}
		got := appended[1:]
		want := findLineBreaksRef(s, keepAll)
		if !slices.Equal(got, want) {
			t.FailureID("lb:parity_mismatch")
			t.Fatalf("AppendLineBreaks(%q, keepAll=%v) = %v, want %v", s, keepAll, got, want)
		}

		// 2. Structural invariants: strictly ascending, ends at len(s), never splits a grapheme cluster.
		if len(got) == 0 || got[len(got)-1] != len(s) {
			t.FailureID("lb:end_invariant")
			t.Fatalf("AppendLineBreaks(%q) = %v, must end at %d", s, got, len(s))
		}
		if len(s) > 0 && got[0] <= 0 {
			t.FailureID("lb:lb2_violated")
			t.Fatalf("AppendLineBreaks(%q) emitted break at %d (violates LB2)", s, got[0])
		}
		gbounds := unicodeprop.AppendGraphemeBounds(nil, s)
		prev := -1
		for _, b := range got {
			if b <= prev || b > len(s) {
				t.FailureID("lb:monotonic")
				t.Fatalf("AppendLineBreaks(%q) not strictly ascending: %v", s, got)
			}
			if _, ok := slices.BinarySearch(gbounds, b); !ok {
				t.FailureID("lb:split_grapheme")
				t.Fatalf("AppendLineBreaks(%q) broke at %d inside grapheme cluster (gbounds=%v)", s, b, gbounds)
			}
			prev = b
		}
	}, homun.WithChecks(500), homun.WithStrictCoverage())
}

func TestEmojiParityHomun(t *testing.T) {
	t.Parallel()
	homun.Check(t, func(t *homun.T) {
		s := t.Draw("s", genUnicodeText())

		gotMay := unicodeprop.MayHoldEmoji(s)
		wantMay := fontsys.MayHoldEmoji(s)
		t.CoverBool("emoji:may_hold", 20, 20, gotMay)
		if gotMay != wantMay {
			t.FailureID("emoji:may_hold_parity")
			t.Fatalf("MayHoldEmoji(%q) = %v, want %v", s, gotMay, wantMay)
		}

		bounds := unicodeprop.AppendGraphemeBounds(nil, s)
		anyEmojiCluster := false
		for k := 0; k+1 < len(bounds); k++ {
			g := s[bounds[k]:bounds[k+1]]
			gotCl := unicodeprop.IsEmojiCluster(g)
			wantCl := fontsys.IsEmojiCluster(g)
			if gotCl != wantCl {
				t.FailureID("emoji:cluster_parity")
				t.Fatalf("IsEmojiCluster(%q) = %v, want %v", g, gotCl, wantCl)
			}
			if gotCl {
				anyEmojiCluster = true
				if !gotMay {
					t.FailureID("emoji:may_hold_false_negative")
					t.Fatalf("IsEmojiCluster(%q)=true inside %q, but MayHoldEmoji=false", g, s)
				}
			}
			if unicodeprop.IsEmojiCluster(g + "\ufe0e") {
				t.FailureID("emoji:vs15_override")
				t.Fatalf("IsEmojiCluster(%q + U+FE0E) = true, want false", g)
			}
		}
		t.CoverBool("emoji:has_cluster", 15, 20, anyEmojiCluster)
	}, homun.WithChecks(400), homun.WithStrictCoverage())
}
