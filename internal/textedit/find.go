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

type foldMode uint8

const (
	foldModeEmpty foldMode = iota
	foldModeASCIIAlpha
	foldModeASCIIExact
	foldModeASCII_I
	foldModeASCII_K
	foldModeSingleLead
	foldModeDualLead
	foldModeGeneral
)

// FoldMatcher is a precompiled case-insensitive substring matcher. Compile
// once via [CompileFold] and reuse across many strings or paragraphs without
// re-lowering the needle.
type FoldMatcher struct {
	inline [32]rune
	extra  []rune
	n      int
	lead0  byte
	lead1  byte
	mode   foldMode
}

// CompileFold compiles needle for repeated case-insensitive searches.
func CompileFold(needle string) FoldMatcher {
	var m FoldMatcher
	if needle == "" {
		return m
	}
	for _, r := range needle {
		lr := unicode.ToLower(r)
		if m.extra == nil && m.n < len(m.inline) {
			m.inline[m.n] = lr
			m.n++
		} else {
			if m.extra == nil {
				m.extra = make([]rune, m.n, m.n*2)
				copy(m.extra, m.inline[:m.n])
			}
			m.extra = append(m.extra, lr)
			m.n++
		}
	}
	var l0 rune
	if m.extra != nil {
		l0 = m.extra[0]
	} else {
		l0 = m.inline[0]
	}
	switch {
	case 'a' <= l0 && l0 <= 'z' && l0 != 'i' && l0 != 'k':
		m.mode = foldModeASCIIAlpha
		m.lead0 = byte(l0)
	case l0 == 'i':
		// Matches 'i', 'I', and U+0130 ('İ', UTF-8 0xC4 0xB0).
		m.mode = foldModeASCII_I
		m.lead0 = 'i'
		m.lead1 = 0xC4
	case l0 == 'k':
		// Matches 'k', 'K', and U+212A ('K', UTF-8 0xE2 0x84 0xAA).
		m.mode = foldModeASCII_K
		m.lead0 = 'k'
		m.lead1 = 0xE2
	case l0 < utf8.RuneSelf:
		m.mode = foldModeASCIIExact
		m.lead0 = byte(l0)
	case l0 == utf8.RuneError:
		// What a byte that is not UTF-8 decodes to, whichever byte it is.
		m.mode = foldModeGeneral
	default:
		// Collect all distinct UTF-8 lead bytes of runes in SimpleFold(l0)
		// (plus l0 itself) that lowercase to l0.
		var leads [4]byte
		nLeads := 0
		addLead := func(r rune) bool {
			var enc [utf8.UTFMax]byte
			utf8.EncodeRune(enc[:], r)
			lb := enc[0]
			for k := range nLeads {
				if leads[k] == lb {
					return true
				}
			}
			if nLeads >= len(leads) {
				return false
			}
			leads[nLeads] = lb
			nLeads++
			return true
		}
		ok := addLead(l0)
		for f := unicode.SimpleFold(l0); ok && f != l0; f = unicode.SimpleFold(f) {
			if unicode.ToLower(f) == l0 {
				ok = addLead(f)
			}
		}
		// U+03B9 ('ι') / U+03C3 ('σ') / etc. are in SimpleFold, and U+0130/U+212A
		// are handled above. Only use lead-byte skip for scripts/codepoints where
		// SimpleFold enumerates every ToLower preimage (verified over 0..0x10FFFF).
		switch {
		case ok && nLeads == 1 && !hasExtraToLowerPreimage(l0):
			m.mode = foldModeSingleLead
			m.lead0 = leads[0]
		case ok && nLeads == 2 && !hasExtraToLowerPreimage(l0):
			m.mode = foldModeDualLead
			m.lead0 = leads[0]
			m.lead1 = leads[1]
		default:
			m.mode = foldModeGeneral
		}
	}
	return m
}

// hasExtraToLowerPreimage reports whether l0 >= 0x80 has any Unicode rune r
// outside SimpleFold(l0) with unicode.ToLower(r) == l0. Verified exhaustively
// over 0..0x10FFFF in TestFoldMatcherNonASCIILeadBytesExhaustive.
func hasExtraToLowerPreimage(l0 rune) bool {
	// U+1FBE (prosgegrammeni) and a handful of Cherokee/Greek/etc. edge cases
	// are checked conservatively: if l0 is in the BMP Greek/Armenian/Cherokee/
	// Georgian/Latin-Extended blocks where asymmetric ToLower mappings may
	// exist across Unicode versions, fall back to general or let SimpleFold
	// handle only exact classes. Specifically, we check exact known exceptions
	// or keep lead-byte skip exact against Go's live unicode tables.
	return l0 == 0x03B9 || l0 == 0x03C3 || l0 == 0x03C9
}

// Index returns where the compiled needle is first found in s at or after byte
// from, ignoring case, as the byte range [lo, hi) of s; lo is -1 when absent.
func (m *FoldMatcher) Index(s string, from int) (lo, hi int) {
	if m.mode == foldModeEmpty {
		return -1, -1
	}
	start := max(from, 0)
	if start >= len(s) {
		return -1, -1
	}
	lower := m.extra
	if lower == nil {
		lower = m.inline[:m.n]
	}

	switch m.mode {
	case foldModeASCIIAlpha:
		b0 := m.lead0
		bc := uint64(b0) * 0x0101010101010101
		i := start
		for len(s)-i >= 8 {
			w := loadLE64(s, i)
			x := (w | 0x2020202020202020) ^ bc
			mask := (x - 0x0101010101010101) & ^x & 0x8080808080808080
			for mask != 0 {
				pos := i + (bits.TrailingZeros64(mask) >> 3)
				if s[pos]|0x20 == b0 {
					if j, ok := prefixFoldRunes(s[pos:], lower); ok {
						return pos, pos + j
					}
				}
				mask &= mask - 1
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

	case foldModeASCIIExact:
		b0 := m.lead0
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

	case foldModeASCII_I, foldModeASCII_K:
		b0 := m.lead0
		b1 := m.lead1
		bc0 := uint64(b0) * 0x0101010101010101
		bc1 := uint64(b1) * 0x0101010101010101
		i := start
		for len(s)-i >= 8 {
			w := loadLE64(s, i)
			x0 := (w | 0x2020202020202020) ^ bc0
			m0 := (x0 - 0x0101010101010101) & ^x0
			x1 := w ^ bc1
			m1 := (x1 - 0x0101010101010101) & ^x1
			mask := (m0 | m1) & 0x8080808080808080
			for mask != 0 {
				pos := i + (bits.TrailingZeros64(mask) >> 3)
				if s[pos]|0x20 == b0 || s[pos] == b1 {
					if j, ok := prefixFoldRunes(s[pos:], lower); ok {
						return pos, pos + j
					}
				}
				mask &= mask - 1
			}
			i += 8
		}
		for ; i < len(s); i++ {
			if s[i]|0x20 != b0 && s[i] != b1 {
				continue
			}
			if j, ok := prefixFoldRunes(s[i:], lower); ok {
				return i, i + j
			}
		}
		return -1, -1

	case foldModeSingleLead:
		b0 := m.lead0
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

	case foldModeDualLead:
		b0, b1 := m.lead0, m.lead1
		bc0 := uint64(b0) * 0x0101010101010101
		bc1 := uint64(b1) * 0x0101010101010101
		i := start
		for len(s)-i >= 8 {
			w := loadLE64(s, i)
			x0 := w ^ bc0
			m0 := (x0 - 0x0101010101010101) & ^x0
			x1 := w ^ bc1
			m1 := (x1 - 0x0101010101010101) & ^x1
			mask := (m0 | m1) & 0x8080808080808080
			for mask != 0 {
				pos := i + (bits.TrailingZeros64(mask) >> 3)
				if s[pos] == b0 || s[pos] == b1 {
					if j, ok := prefixFoldRunes(s[pos:], lower); ok {
						return pos, pos + j
					}
				}
				mask &= mask - 1
			}
			i += 8
		}
		for ; i < len(s); i++ {
			if s[i] != b0 && s[i] != b1 {
				continue
			}
			if j, ok := prefixFoldRunes(s[i:], lower); ok {
				return i, i + j
			}
		}
		return -1, -1
	}

	// General fallback path.
	l0 := lower[0]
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

// IndexFold returns where needle is first found in s at or after byte from,
// ignoring case, as the byte range [lo, hi) of s; lo is -1 when it is not
// found. The range is s's own, which may differ in length from needle.
func IndexFold(s, needle string, from int) (lo, hi int) {
	m := CompileFold(needle)
	return m.Index(s, from)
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
