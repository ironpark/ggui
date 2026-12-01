package grapheme

import (
	"slices"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

var fuzzPalette = []string{
	"a", "Z", " ", "_", ".", "héllo", "é", "\u0301", "\u200d", "\u200c",
	"\U0001F468\u200d\U0001F469\u200d\U0001F467", "\U0001F44D\U0001F3FD",
	"\U0001F1F0\U0001F1F7", "\U0001F1FA", "1\ufe0f\u20e3", "❤\ufe0f",
	"\U0001F3F4\U000E0067\U000E0062\U000E0065\U000E006E\U000E0067\U000E007F",
	"한글", "각", "漢字", "שלום", "مرحبا", "क्ष",
	"\r\n", "\n", "\t",
}

// boundaries returns the cluster boundaries of s, walking Next from the
// start, in order.
func boundaries(s string) []int {
	b := []int{0}
	for i := 0; i < len(s); {
		i = Next(s, i)
		b = append(b, i)
	}
	return b
}

// extends reports whether r attaches to the rune before it, unless that rune
// is a control: nonspacing and enclosing marks, variation selectors, emoji
// modifiers and tags, and the joiners. Spacing marks mostly attach too, but
// not all of them, so they are left out.
func extends(r rune) bool {
	switch {
	case unicode.In(r, unicode.Mn, unicode.Me):
		return true
	case r >= 0xFE00 && r <= 0xFE0F, r >= 0xE0100 && r <= 0xE01EF:
		return true
	case r >= 0x1F3FB && r <= 0x1F3FF:
		return true
	case r >= 0xE0020 && r <= 0xE007F:
		return true
	case r == 0x200D, r == 0x200C:
		return true
	}
	return false
}

// joinsNext reports whether r can take the rune after it into its cluster
// although that rune extends nothing: a regional indicator, CR, and the
// Prepend characters of Arabic and Syriac, the ones the palette holds.
func joinsNext(r rune) bool {
	switch {
	case r >= 0x1F1E6 && r <= 0x1F1FF, r == '\r':
		return true
	case r >= 0x0600 && r <= 0x0605, r == 0x06DD, r == 0x070F, r == 0x0890, r == 0x0891, r == 0x08E2:
		return true
	}
	return false
}

// isControl reports whether a cluster always ends after r (UAX #29 GB4):
// the controls, the line and paragraph separators, the format characters
// that neither extend nor prepend, and the unassigned default ignorables.
func isControl(r rune) bool {
	unassigned := !unicode.In(r, unicode.L, unicode.M, unicode.N, unicode.P, unicode.S, unicode.Z,
		unicode.Cc, unicode.Cf, unicode.Co, unicode.Cs)
	ignorable := r >= 0xE0000 && r <= 0xE0FFF || r >= 0xFFF0 && r <= 0xFFF8 || r >= 0x2060 && r <= 0x206F
	return unicode.Is(unicode.Cc, r) || r == 0x2028 || r == 0x2029 ||
		unicode.Is(unicode.Cf, r) && !extends(r) && !joinsNext(r) ||
		unassigned && ignorable && !extends(r)
}

// simple reports whether every rune of s is a cluster of its own: it holds
// nothing past the Latin letters and no CR LF. Further on, Prepend characters
// and the Hangul and Indic rules join runes that extend nothing.
func simple(s string) bool {
	return !strings.ContainsFunc(s, func(r rune) bool { return r >= 0x0300 }) && !strings.Contains(s, "\r\n")
}

// FuzzGraphemeBoundaries checks the segmentation helpers on any string:
// each step makes progress within bounds and lands on a rune start, walking
// forward and backward finds the same clusters, Bounds agrees with stepping,
// an extending rune joins what it follows, and simple text splits exactly at
// its runes.
func FuzzGraphemeBoundaries(f *testing.F) {
	for _, s := range fuzzPalette {
		f.Add(s)
	}
	for _, s := range []string{
		"", "abc", "a\r\nb", "\r\r\n\n", "\U0001F1F0\U0001F1F7\U0001F1FA", "é\u0302x",
		"\U0001F468\u200d\u200d\U0001F469", "\xff\u0301", "a\xe2\x80", "\n\u0301", "a\u200d\nb",
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 256 {
			return // checking every offset is quadratic
		}
		valid := utf8.ValidString(s)
		for i := 0; i <= len(s); i++ {
			n, p := Next(s, i), Prev(s, i)
			if i < len(s) && (n <= i || n > len(s)) || i == len(s) && n != len(s) {
				t.Fatalf("Next(%q, %d) = %d, want in (%d, %d]", s, i, n, i, len(s))
			}
			if i > 0 && (p >= i || p < 0) || i == 0 && p != 0 {
				t.Fatalf("Prev(%q, %d) = %d, want in [0, %d)", s, i, p, i)
			}
			if valid && i < len(s) && utf8.RuneStart(s[i]) {
				if n < len(s) && !utf8.RuneStart(s[n]) || !utf8.RuneStart(s[p]) {
					t.Fatalf("stepping from rune start %d in %q left a rune: next %d, prev %d", i, s, n, p)
				}
			}
		}

		forward := boundaries(s)
		if got := Bounds(s); !slices.Equal(got, forward) {
			t.Fatalf("Bounds(%q) = %v, want %v", s, got, forward)
		}
		{
			backward := []int{len(s)}
			for i := len(s); i > 0; {
				i = Prev(s, i)
				backward = append(backward, i)
			}
			slices.Reverse(backward)
			if !slices.Equal(forward, backward) {
				t.Fatalf("clusters of %q walking forward %v, backward %v", s, forward, backward)
			}
		}

		// A cluster starts with an extending rune only at the start, or after
		// a control, which takes nothing after it.
		for _, b := range forward {
			if b == 0 || b == len(s) {
				continue
			}
			r, _ := utf8.DecodeRuneInString(s[b:])
			q, _ := utf8.DecodeLastRuneInString(s[:b])
			if extends(r) && !isControl(q) {
				t.Fatalf("cluster at %d of %q starts with %U after %U, which it should extend", b, s, r, q)
			}
		}

		// Reference: in simple text every rune is a cluster.
		if valid && simple(s) {
			runes := []int{}
			for i := range s {
				runes = append(runes, i)
			}
			runes = append(runes, len(s))
			if !slices.Equal(forward, runes) {
				t.Fatalf("clusters of %q at %v, want every rune %v", s, forward, runes)
			}
		}
	})
}
