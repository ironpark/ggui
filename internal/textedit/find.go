package textedit

import (
	"math/bits"
	"strings"
	"unicode"
	"unicode/utf8"
)

func loadLE64(s string, i int) uint64 {
	b := s[i:]
	_ = b[7]
	return uint64(b[0]) | uint64(b[1])<<8 | uint64(b[2])<<16 | uint64(b[3])<<24 |
		uint64(b[4])<<32 | uint64(b[5])<<40 | uint64(b[6])<<48 | uint64(b[7])<<56
}

// IndexFold returns where needle is first found in s at or after byte from,
// ignoring case, as the byte range [lo, hi) of s; lo is -1 when it is not
// found. The range is s's own, which may differ in length from needle.
func IndexFold(s, needle string, from int) (lo, hi int) {
	if needle == "" {
		return -1, -1
	}
	var buf [32]rune
	lower := buf[:0]
	for _, r := range needle {
		lower = append(lower, unicode.ToLower(r))
	}
	l0 := lower[0]
	start := max(from, 0)
	if start >= len(s) {
		return -1, -1
	}

	// Fast paths for ASCII first runes:
	// Among all Unicode runes >= 0x80, only U+0130 ('İ' -> 'i') and
	// U+212A ('K' -> 'k') lowercase to ASCII via unicode.ToLower.
	if 'a' <= l0 && l0 <= 'z' && l0 != 'i' && l0 != 'k' {
		b0 := byte(l0)
		bc := uint64(b0) * 0x0101010101010101
		i := start
		for len(s)-i >= 8 {
			w := loadLE64(s, i)
			x := (w | 0x2020202020202020) ^ bc
			m := (x - 0x0101010101010101) & ^x & 0x8080808080808080
			for m != 0 {
				pos := i + (bits.TrailingZeros64(m) >> 3)
				if s[pos]|0x20 == b0 {
					if j, ok := prefixFoldRunes(s[pos:], lower); ok {
						return pos, pos + j
					}
				}
				m &= m - 1
			}
			i += 8
		}
		for ; i < len(s); i++ {
			if s[i]|0x20 != b0 {
				continue
			}
			if j, ok := prefixFoldRunes(s[i:], lower); ok {
				return i, i + j
			}
		}
		return -1, -1
	}
	if l0 < utf8.RuneSelf && (l0 < 'a' || l0 > 'z') {
		b0 := byte(l0)
		for i := start; i < len(s); {
			k := strings.IndexByte(s[i:], b0)
			if k < 0 {
				return -1, -1
			}
			i += k
			if j, ok := prefixFoldRunes(s[i:], lower); ok {
				return i, i + j
			}
			i++
		}
		return -1, -1
	}

	// General path: handles 'i' (U+0130), 'k' (U+212A), and non-ASCII needles.
	for i := start; i < len(s); {
		b := s[i]
		if b < utf8.RuneSelf {
			if lowerASCII(rune(b)) != l0 {
				i++
				continue
			}
		}
		if j, ok := prefixFoldRunes(s[i:], lower); ok {
			return i, i + j
		}
		if b < utf8.RuneSelf {
			i++
		} else {
			_, w := utf8.DecodeRuneInString(s[i:])
			i += w
		}
	}
	return -1, -1
}

// prefixFoldRunes reports whether s begins with lower (pre-lowered runes),
// ignoring case, and how many bytes of s that takes.
func prefixFoldRunes(s string, lower []rune) (int, bool) {
	i := 0
	for _, lp := range lower {
		if i >= len(s) {
			return 0, false
		}
		b := s[i]
		if b < utf8.RuneSelf {
			if lowerASCII(rune(b)) != lp {
				return 0, false
			}
			i++
			continue
		}
		r, w := utf8.DecodeRuneInString(s[i:])
		if r != lp && unicode.ToLower(r) != lp {
			return 0, false
		}
		i += w
	}
	return i, true
}

// lowerASCII is unicode.ToLower for an ASCII rune.
func lowerASCII(r rune) rune {
	if 'A' <= r && r <= 'Z' {
		return r + 'a' - 'A'
	}
	return r
}
