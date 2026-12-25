package fontsys

// Text is classified here by Unicode's emoji properties, so the text
// renderer can hand an emoji grapheme to the emoji font and leave
// everything else to the text face.

import (
	"math/bits"
	"slices"
	"strings"
	"unicode/utf8"
)

func loadLE64(s string, i int) uint64 {
	b := s[i:]
	_ = b[7]
	return uint64(b[0]) | uint64(b[1])<<8 | uint64(b[2])<<16 | uint64(b[3])<<24 |
		uint64(b[4])<<32 | uint64(b[5])<<40 | uint64(b[6])<<48 | uint64(b[7])<<56
}

// MayHoldEmoji reports whether s may hold a grapheme IsEmojiCluster takes for an
// emoji, cheaply, so that text without one needs no cluster walk: such a
// grapheme holds U+FE0F or U+20E3, or starts with a code point that presents
// as emoji by default, all of which encode with a lead byte of 0xE2 or
// above. Korean, Chinese or Japanese text, whose letters encode so too, is
// told apart by the code points themselves.
func MayHoldEmoji(s string) bool {
	i := 0
	for len(s)-i >= 8 {
		w := loadLE64(s, i)
		if (w & 0x8080808080808080) != 0 {
			x := w ^ 0xE2E2E2E2E2E2E2E2
			hasE2 := (x - 0x0101010101010101) & ^x
			hasGE := ((w & 0x7F7F7F7F7F7F7F7F) + 0x1111111111111111) & w
			if m := (hasE2 | hasGE) & 0x8080808080808080; m != 0 {
				i += bits.TrailingZeros64(m) >> 3
				r, n := utf8.DecodeRuneInString(s[i:])
				if r == '\ufe0f' || r == '\u20e3' || inRanges(r, presentation[:]) {
					return true
				}
				i += n
				continue
			}
		}
		i += 8
	}
	for i < len(s) {
		b := s[i]
		if b < 0xE2 || (b > 0xE2 && b < 0xEF) {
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

// IsEmojiCluster reports whether the grapheme cluster s renders as an emoji: a
// keycap sequence, an emoji-capable code point with the emoji variation
// selector, or a code point that presents as emoji by default. U+FE0E asks
// for text presentation and wins.
func IsEmojiCluster(s string) bool {
	if strings.ContainsRune(s, '\ufe0e') {
		return false
	}
	r, _ := utf8.DecodeRuneInString(s)
	if strings.ContainsRune(s, '\u20e3') && (r == '#' || r == '*' || r >= '0' && r <= '9') {
		return true
	}
	if strings.ContainsRune(s, '\ufe0f') {
		return inRanges(r, codepoints[:])
	}
	return inRanges(r, presentation[:])
}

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
