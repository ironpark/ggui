package fontsys

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"golang.org/x/image/font/gofont/goregular"
)

func inRanges(r rune, ranges [][2]rune) bool {
	_, ok := slices.BinarySearchFunc(ranges, r, func(p [2]rune, r rune) int {
		if p[1] < r {
			return -1
		}
		if p[0] > r {
			return 1
		}
		return 0
	})
	return ok
}

// inRangesLinear is the reference for inRanges: a plain scan, which needs
// neither sorted nor disjoint ranges.
func inRangesLinear(r rune, ranges [][2]rune) bool {
	for _, p := range ranges {
		if p[0] <= r && r <= p[1] {
			return true
		}
	}
	return false
}

// isClusterRef restates IsEmojiCluster's documented rules over the linear scan.
func isClusterRef(s string) bool {
	r, _ := utf8.DecodeRuneInString(s)
	switch {
	case strings.ContainsRune(s, '\ufe0e'):
		return false
	case strings.ContainsRune(s, '\u20e3') && strings.ContainsRune("#*0123456789", r):
		return true
	case strings.ContainsRune(s, '\ufe0f'):
		return inRangesLinear(r, codepoints[:])
	}
	return inRangesLinear(r, presentation[:])
}

// mayHoldRef is the reference for MayHoldEmoji on valid UTF-8: whether any rune
// is U+FE0F, U+20E3 or one that presents as emoji by default.
func mayHoldRef(s string) bool {
	for _, r := range s {
		if r == '\ufe0f' || r == '\u20e3' || inRangesLinear(r, presentation[:]) {
			return true
		}
	}
	return false
}

func TestTablesAreSortedAndDisjoint(t *testing.T) {
	t.Parallel()
	for name, table := range map[string][][2]rune{"codepoints": codepoints[:], "presentation": presentation[:]} {
		for i, p := range table {
			if p[0] > p[1] {
				t.Errorf("%s[%d] = %#x..%#x runs backwards", name, i, p[0], p[1])
			}
			if i > 0 && table[i-1][1] >= p[0] {
				t.Errorf("%s[%d] = %#x..%#x overlaps or precedes %#x..%#x; binary search needs sorted disjoint ranges",
					name, i, p[0], p[1], table[i-1][0], table[i-1][1])
			}
		}
	}
}

// Every code point that presents as emoji by default is an emoji code point,
// and encodes with a lead byte MayHoldEmoji looks for.
func TestPresentationIsWithinCodepointsAndMayHold(t *testing.T) {
	t.Parallel()
	for _, p := range presentation {
		for r := p[0]; r <= p[1]; r++ {
			if !inRangesLinear(r, codepoints[:]) {
				t.Errorf("%U presents as emoji but is not an emoji code point", r)
			}
			var buf [utf8.UTFMax]byte
			n := utf8.EncodeRune(buf[:], r)
			lead := buf[0]
			if lead < 0xE2 || (lead > 0xE2 && lead < 0xEF) {
				t.Errorf("%U has UTF-8 lead byte %#x which would be skipped by MayHoldEmoji fast filter", r, lead)
			}
			if !MayHoldEmoji(string(buf[:n])) {
				t.Errorf("MayHoldEmoji(%U) = false for an emoji-presentation code point", r)
			}
		}
	}
	for _, r := range []rune{'\ufe0f', '\u20e3'} {
		var buf [utf8.UTFMax]byte
		n := utf8.EncodeRune(buf[:], r)
		lead := buf[0]
		if lead < 0xE2 || (lead > 0xE2 && lead < 0xEF) {
			t.Errorf("%U has UTF-8 lead byte %#x which would be skipped by MayHoldEmoji fast filter", r, lead)
		}
		if !MayHoldEmoji(string(buf[:n])) {
			t.Errorf("MayHoldEmoji(%U) = false", r)
		}
	}
}

// Binary search agrees with the linear scan at and around every range edge,
// where an off-by-one would show.
func TestInRangesAgreesWithLinearScanAtEdges(t *testing.T) {
	t.Parallel()
	for name, table := range map[string][][2]rune{"codepoints": codepoints[:], "presentation": presentation[:]} {
		for _, p := range table {
			for _, r := range []rune{p[0] - 1, p[0], p[0] + 1, p[1] - 1, p[1], p[1] + 1} {
				if got, want := inRanges(r, table), inRangesLinear(r, table); got != want {
					t.Errorf("inRanges(%U, %s) = %v, want %v", r, name, got, want)
				}
			}
		}
	}
}

func TestIsClusterPresentationSelectors(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		s    string
		want bool
	}{
		{"", false},
		{"#\u20e3", true},              // keycap without the variation selector
		{"*\ufe0f\u20e3", true},        // keycap
		{"a\u20e3", false},             // a keycap needs # * or a digit
		{"1\ufe0e\u20e3", false},       // text presentation wins over the keycap
		{"❤", false},                   // heavy heart: text by default
		{"❤\ufe0f", true},              // and emoji when asked
		{"a️", false},                  // the selector makes no emoji of a letter
		{"\U0001F44D\U0001F3FD", true}, // skin tone modifier
		{"\U0001F1F0\U0001F1F7", true}, // flag
		{"\U0001F468\u200d\U0001F469", true},
		{"\xff", false},
	} {
		if got := IsEmojiCluster(c.s); got != c.want {
			t.Errorf("IsEmojiCluster(%q) = %v, want %v", c.s, got, c.want)
		}
	}
}

// FuzzIsEmojiCluster checks that IsEmojiCluster and MayHoldEmoji never panic, agree with
// their references, and that MayHoldEmoji never rules out a cluster IsEmojiCluster
// accepts, which is what lets the renderer skip the cluster walk.
func FuzzIsEmojiCluster(f *testing.F) {
	for _, s := range []string{
		"", "a", "😀", "©", "©\ufe0f", "😀\ufe0e", "1\ufe0f\u20e3", "#\u20e3",
		"\U0001F1F0\U0001F1F7", "\U0001F468\u200d\U0001F469\u200d\U0001F467",
		"\U0001F3F4\U000E0067\U000E0062\U000E0065\U000E006E\U000E0067\U000E007F",
		"⌚", "™\ufe0f", "\xe2", "\xff\ufe0f", "한", "\u20e3",
	} {
		f.Add(s)
	}
	for _, p := range presentation[:8] {
		f.Add(string(p[0]))
	}
	f.Fuzz(func(t *testing.T, s string) {
		got := IsEmojiCluster(s)
		if want := isClusterRef(s); got != want {
			t.Fatalf("IsEmojiCluster(%q) = %v, reference says %v", s, got, want)
		}
		may := MayHoldEmoji(s)
		if want := mayHoldRef(s); utf8.ValidString(s) && may != want {
			t.Fatalf("MayHoldEmoji(%q) = %v, reference says %v", s, may, want)
		}
		if got && !may {
			t.Fatalf("IsEmojiCluster(%q) = true but MayHoldEmoji = false: the renderer would skip an emoji", s)
		}
		if IsEmojiCluster(s + "\ufe0e") {
			t.Fatalf("IsEmojiCluster(%q + U+FE0E) = true; the text selector must win", s)
		}
	})
}

func TestIsEmojiCluster(t *testing.T) {
	for _, c := range []struct {
		s    string
		want bool
	}{
		{"a", false},
		{"😀", true},
		{"©", false},  // text presentation by default
		{"©️", true},  // asked to present as emoji
		{"😀︎", false}, // asked to present as text
		{"1️⃣", true}, // keycap
	} {
		if got := IsEmojiCluster(c.s); got != c.want {
			t.Errorf("IsEmojiCluster(%q) = %v, want %v", c.s, got, c.want)
		}
	}
	if MayHoldEmoji("plain ascii") || !MayHoldEmoji("😀") {
		t.Error("MayHoldEmoji")
	}
}

// mayHoldScalar is the original byte-by-byte scalar implementation of MayHoldEmoji.
func mayHoldScalar(s string) bool {
	for i := 0; i < len(s); {
		b := s[i]
		if b < 0xE2 {
			i++
			continue
		}
		if b > 0xE2 && b < 0xEF {
			i++
			continue
		}
		r, n := utf8.DecodeRuneInString(s[i:])
		if r == '\ufe0f' || r == '\u20e3' || inRanges(r, presentation[:]) {
			return true
		}
		i += n
	}
	return false
}

// TestMayHoldEmojiSWARExhaustive verifies every single byte value 0x00..0xFF at
// every lane position 0..7, lengths 0..32, boundary bytes (0xE2, 0xEE, 0xEF,
// 0xF0, 0xFF), and CJK/RTL/emoji prefixes and suffixes against the scalar
// reference.
func TestMayHoldEmojiSWARExhaustive(t *testing.T) {
	// Every byte value 0x00..0xFF at every lane 0..7 inside an 8-byte and 16-byte word,
	// with both ASCII fill ('a') and non-ASCII CJK fill (0xEA, 0x80) to exercise
	// both the ASCII fast-path and the non-ASCII SWAR path.
	for _, fill := range []byte{'a', 0xEA, 0xEE, 0x80} {
		for lane := range 8 {
			for bv := range 256 {
				var buf [16]byte
				for k := range buf {
					buf[k] = fill
				}
				buf[lane] = byte(bv)
				for _, n := range []int{lane + 1, 8, 9, 15, 16} {
					s := string(buf[:n])
					if got, want := MayHoldEmoji(s), mayHoldScalar(s); got != want {
						t.Fatalf("fill=%#02x lane=%d byte=%#02x len=%d: MayHoldEmoji=%v, want %v", fill, lane, bv, n, got, want)
					}
				}
			}
		}
	}

	// Valid emoji runes and non-emoji boundary runes placed at every offset 0..32.
	samples := []string{
		"😀",                // 0xF0 lead
		"⌚",                // 0xE2 lead (default emoji presentation)
		"©\ufe0f",          // 0xEF lead (U+FE0F)
		"1\u20e3",          // 0xE2 lead (U+20E3)
		"—",                // U+2014 (0xE2 lead, NOT emoji)
		"한",                // U+D55C (0xED lead, Hangul)
		"中",                // U+4E2D (0xE4 lead, CJK)
		"あ",                // U+3042 (0xE3 lead, Hiragana)
		"שלום",             // Hebrew RTL
		"مرحبا",            // Arabic RTL
		"\xee\x80\x80",     // U+E000 (0xEE lead, boundary below 0xEF)
		"\xef\x80\x80",     // U+F000 (0xEF lead, NOT emoji)
		"\xf0\x90\x80\x80", // U+10000 (0xF0 lead, NOT emoji)
		"\xff",             // invalid UTF-8 0xFF
		"\xe2",             // truncated 0xE2
		"\xef\xb8",         // truncated 0xEF
	}
	for _, tok := range samples {
		for preLen := 0; preLen <= 32; preLen++ {
			for _, prefix := range []string{
				strings.Repeat("a", preLen),
				strings.Repeat("한", preLen/3) + strings.Repeat("a", preLen%3),
			} {
				for _, suffix := range []string{"", "x", "12345678", "한글테스트"} {
					s := prefix + tok + suffix
					if got, want := MayHoldEmoji(s), mayHoldScalar(s); got != want {
						t.Fatalf("MayHoldEmoji(%q) = %v, want %v", s, got, want)
					}
				}
			}
		}
	}

	// Zero-allocation verification on ASCII, CJK, and emoji strings.
	for _, s := range []string{
		strings.Repeat("The quick brown fox jumps over the lazy dog. ", 4),
		strings.Repeat("빠른 갈색 여우 素早い茶色の狐 敏捷的棕色狐狸 ", 4),
		strings.Repeat("abc", 10) + "😀",
	} {
		allocs := testing.AllocsPerRun(100, func() {
			_ = MayHoldEmoji(s)
		})
		if allocs != 0 {
			t.Errorf("MayHoldEmoji(%q) allocated %v times/op, want 0", s[:min(len(s), 24)], allocs)
		}
	}
}

func TestTextRunIterZeroAllocs(t *testing.T) {
	f := mustLoad(t, goregular.TTF)
	face := WithEmoji(f.Face(14, 400, nil), 14, nil)
	// Warm emoji color face resolution once before measuring.
	if ef, ok := face.(*EmojiFace); ok {
		_ = ef.ColorFace()
	}
	for _, s := range []string{"", "plain ASCII text", "Hello 😀 world 🎉!"} {
		var wantRuns []string
		for run := range TextRuns(s, face) {
			wantRuns = append(wantRuns, run)
		}
		var gotRuns []string
		it := NewTextRunIter(s, face)
		for {
			run, _, ok := it.Next()
			if !ok {
				break
			}
			gotRuns = append(gotRuns, run)
		}
		if len(gotRuns) != len(wantRuns) {
			t.Fatalf("TextRunIter(%q) yielded %q, want %q", s, gotRuns, wantRuns)
		}
		for i := range wantRuns {
			if gotRuns[i] != wantRuns[i] {
				t.Fatalf("TextRunIter(%q)[%d] = %q, want %q", s, i, gotRuns[i], wantRuns[i])
			}
		}
		allocs := testing.AllocsPerRun(100, func() {
			it := NewTextRunIter(s, face)
			for {
				_, _, ok := it.Next()
				if !ok {
					break
				}
			}
		})
		if allocs != 0 {
			t.Fatalf("TextRunIter(%q) allocated %v times/op, want 0", s, allocs)
		}
	}
}
