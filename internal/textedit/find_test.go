package textedit

import (
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

func TestIndexFoldIgnoresCase(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		s, needle string
		from      int
		lo, hi    int
	}{
		{"Hello World", "world", 0, 6, 11},
		{"ÄBC äbc", "äbc", 1, 5, 9},
		{"abc", "x", 0, -1, -1},
		{"abc", "", 0, -1, -1},
		{"Kelvin", "kelvin", 0, 0, 8},     // the Kelvin sign lowers to k
		{"kelvin", "Kelvin", 0, 0, 6},     // Kelvin needle matches ASCII k
		{"İstanbul", "istanbul", 0, 0, 9}, // U+0130 lowers to i
		{"foo 123 bar", "123", 0, 4, 7},
		{"abc", "abc", -3, 0, 3},
		{"ab", "abc", 0, -1, -1},
		{"ab\xffcd", "\xc3", 0, 2, 3}, // bytes that are not UTF-8 are all one
		{"ab\xffcd", "\ufffdC", 0, 2, 4},
		{"ab\ufffdcd", "\xff", 0, 2, 5},
	} {
		if lo, hi := IndexFold(c.s, c.needle, c.from); lo != c.lo || hi != c.hi {
			t.Errorf("IndexFold(%q, %q, %d) = %d, %d; want %d, %d", c.s, c.needle, c.from, lo, hi, c.lo, c.hi)
		}
	}
}

// TestIndexFoldNonASCIIToLowerInvariant proves that among all non-ASCII
// Unicode code points, only U+0130 ('i') and U+212A ('k') lower into ASCII.
func TestIndexFoldNonASCIIToLowerInvariant(t *testing.T) {
	t.Parallel()
	for r := rune(utf8.RuneSelf); r <= unicode.MaxRune; r++ {
		if l := unicode.ToLower(r); l < utf8.RuneSelf {
			if l != 'i' && l != 'k' {
				t.Fatalf("unexpected non-ASCII rune %U lowers to ASCII %q (%U)", r, l, l)
			}
		}
	}
}

// A page's find over a document with no match: every position tried.
func BenchmarkIndexFold(b *testing.B) {
	b.SetBytes(int64(len(benchDoc)))
	b.ReportAllocs()
	for b.Loop() {
		IndexFold(benchDoc, "Brown Fax", 0)
	}
}

func BenchmarkIndexFoldASCII(b *testing.B) {
	doc := strings.Repeat("The quick brown fox jumps over the lazy dog. ", 16<<10/45)
	b.SetBytes(int64(len(doc)))
	b.ReportAllocs()
	for b.Loop() {
		IndexFold(doc, "Lazy Cat", 0)
	}
}

// indexFoldSlow is IndexFold as it was before its ASCII fast path: every
// position decoded and compared rune by rune.
func indexFoldSlow(s, needle string, from int) (int, int) {
	if needle == "" {
		return -1, -1
	}
	for i := max(from, 0); i < len(s); {
	next:
		for j, k := i, 0; ; {
			if k == len(needle) {
				return i, j
			}
			if j >= len(s) {
				break next
			}
			r, w := utf8.DecodeRuneInString(s[j:])
			p, pw := utf8.DecodeRuneInString(needle[k:])
			if r != p && unicode.ToLower(r) != unicode.ToLower(p) {
				break next
			}
			j, k = j+w, k+pw
		}
		_, w := utf8.DecodeRuneInString(s[i:])
		i += w
	}
	return -1, -1
}

func FuzzIndexFold(f *testing.F) {
	f.Add("Hello World", "WORLD", 0)
	f.Add("Kelvin K k", "k", 1)
	f.Add("ÄBC äbc \xff", "Äb", 2)
	f.Add("0000ä000\xff", "\xc3", 2)
	f.Fuzz(func(t *testing.T, s, needle string, from int) {
		lo, hi := IndexFold(s, needle, from)
		wlo, whi := indexFoldSlow(s, needle, from)
		if lo != wlo || hi != whi {
			t.Fatalf("IndexFold(%q, %q, %d) = %d, %d; the plain search finds %d, %d", s, needle, from, lo, hi, wlo, whi)
		}
	})
}

func TestIndexFoldSWAREdgeCases(t *testing.T) {
	t.Parallel()
	// Every length 0..32, match at every lane 0..len, uppercase/lowercase,
	// false-positive borrow triggers (e.g., byte with (b|0x20)^b0 == 1 right after a match candidate),
	// non-zero from offsets, CJK/RTL/emoji, and boundary bytes.
	needles := []string{"a", "A", "ab", "AbC", "z", "Z", "mN", "fox", "i", "k", "0", "!", "한", "שלום", "😀"}
	for n := 0; n <= 32; n++ {
		for pos := 0; pos <= n; pos++ {
			for _, needle := range []string{"a", "Ax", "zZ", "m", "i", "k"} {
				// Build string with borrow-adjacent characters ('`' has '`'|0x20 == '`' = 'a'^1).
				prefix := strings.Repeat("`", pos)
				suffix := strings.Repeat("`", n-pos)
				s := prefix + strings.ToUpper(needle) + suffix
				for _, from := range []int{0, 1, 7, 8, pos, pos + 1} {
					if from > len(s) {
						continue
					}
					lo, hi := IndexFold(s, needle, from)
					wlo, whi := indexFoldSlow(s, needle, from)
					if lo != wlo || hi != whi {
						t.Fatalf("IndexFold(%q, %q, %d) = (%d,%d), want (%d,%d)", s, needle, from, lo, hi, wlo, whi)
					}
				}
			}
		}
	}

	// Test every byte 0x00..0xFF at every lane 0..7 against scalar reference.
	for lane := range 8 {
		for bv := range 256 {
			var buf [16]byte
			for k := range buf {
				buf[k] = '0'
			}
			buf[lane] = byte(bv)
			s := string(buf[:])
			for _, needle := range needles {
				lo, hi := IndexFold(s, needle, 0)
				wlo, whi := indexFoldSlow(s, needle, 0)
				if lo != wlo || hi != whi {
					t.Fatalf("lane=%d byte=%#02x needle=%q: got (%d,%d), want (%d,%d)", lane, bv, needle, lo, hi, wlo, whi)
				}
			}
		}
	}

	// Mixed CJK, RTL, emoji, and boundary bytes.
	mixed := "01234567한글테스트مرحباשלום😀\xe2\xee\xef\xf0\xd5\xd6\xffTargetMatch!"
	for _, needle := range []string{"targetmatch", "TARGET", "match!", "한글", "مرحبا", "😀", "zzz"} {
		for from := 0; from <= len(mixed); from++ {
			if from > 0 && from < len(mixed) && mixed[from]&0xC0 == 0x80 {
				continue // skip mid-UTF-8 continuation bytes
			}
			lo, hi := IndexFold(mixed, needle, from)
			wlo, whi := indexFoldSlow(mixed, needle, from)
			if lo != wlo || hi != whi {
				t.Fatalf("IndexFold(mixed, %q, %d) = (%d,%d), want (%d,%d)", needle, from, lo, hi, wlo, whi)
			}
		}
	}
}

// TestFoldMatcherAllToLowerPreimagesExhaustive verifies that for every Unicode
// code point r in [0, MaxRune], compiling its lowercased rune as a needle finds
// r in a UTF-8 string identically to indexFoldSlow.
func TestFoldMatcherAllToLowerPreimagesExhaustive(t *testing.T) {
	t.Parallel()
	var buf [utf8.UTFMax]byte
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if r >= 0xD800 && r <= 0xDFFF {
			continue
		}
		l := unicode.ToLower(r)
		if l == r {
			continue
		}
		n := utf8.EncodeRune(buf[:], r)
		haystack := "prefix_" + string(buf[:n]) + "_suffix"
		needle := string(l)
		m := CompileFold(needle)
		lo, hi := m.Index(haystack, 0)
		wlo, whi := indexFoldSlow(haystack, needle, 0)
		if lo != wlo || hi != whi {
			t.Fatalf("rune %U (lower %U): FoldMatcher = (%d,%d), want (%d,%d)", r, l, lo, hi, wlo, whi)
		}
	}
}
