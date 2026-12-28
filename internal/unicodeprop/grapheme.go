package unicodeprop

import (
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	gmCR          uint16 = 1 << GCBCR
	gmControl     uint16 = 1 << GCBControl
	gmExtend      uint16 = 1 << GCBExtend
	gmL           uint16 = 1 << GCBL
	gmLF          uint16 = 1 << GCBLF
	gmLV          uint16 = 1 << GCBLV
	gmLVT         uint16 = 1 << GCBLVT
	gmPrepend     uint16 = 1 << GCBPrepend
	gmRI          uint16 = 1 << GCBRegionalIndicator
	gmSpacingMark uint16 = 1 << GCBSpacingMark
	gmT           uint16 = 1 << GCBT
	gmV           uint16 = 1 << GCBV
	gmZWJ         uint16 = 1 << GCBZWJ

	gmCtrlCRLF    = gmControl | gmCR | gmLF
	gmHangulLVLVT = gmL | gmV | gmLV | gmLVT
	gmExtendZWJSM = gmExtend | gmZWJ | gmSpacingMark
	// gmFastBase is the set of GCB classes that never join with each other
	// when the left code point has InCB == InCBNone.
	gmFastBase = (1 << GCBOther) | gmLV | gmLVT
)

const (
	pictoNone   uint8 = 0
	pictoExtend uint8 = 1 // Extended_Pictographic Extend*
	pictoZWJ    uint8 = 2 // Extended_Pictographic Extend* ZWJ
)

const (
	indicNone      uint8 = 0
	indicConsonant uint8 = 1 // Consonant (Extend | Linker)*
	indicLinker    uint8 = 2 // Consonant (Extend | Linker)* Linker (Extend | Linker)*
)

func nextPictoState(state uint8, p Props) uint8 {
	switch state {
	case pictoNone:
		if p.IsExtendedPictographic() {
			return pictoExtend
		}
		return pictoNone
	case pictoExtend:
		switch p.GCB() {
		case GCBExtend:
			return pictoExtend
		case GCBZWJ:
			return pictoZWJ
		default:
			if p.IsExtendedPictographic() {
				return pictoExtend
			}
			return pictoNone
		}
	default: // pictoZWJ
		if p.IsExtendedPictographic() {
			return pictoExtend
		}
		return pictoNone
	}
}

func nextIndicState(state uint8, p Props) uint8 {
	icb := p.InCB()
	switch state {
	case indicNone:
		if icb == InCBConsonant {
			return indicConsonant
		}
		return indicNone
	case indicConsonant:
		switch icb {
		case InCBExtend, InCBConsonant:
			return indicConsonant
		case InCBLinker:
			return indicLinker
		default:
			return indicNone
		}
	default: // indicLinker
		switch icb {
		case InCBExtend, InCBLinker:
			return indicLinker
		case InCBConsonant:
			return indicConsonant
		default:
			return indicNone
		}
	}
}

// stepGrapheme advances UAX #29 grapheme-break state from prev (p0) to cur (p1)
// and reports whether there is a grapheme cluster boundary between them.
func stepGrapheme(p0, p1 Props, picto, indic *uint8, riOdd *bool) bool {
	// Update GB9c (Indic Conjunct Break) state.
	var triggerGB9c bool
	icb := p1.InCB()
	switch *indic {
	case indicNone:
		if icb == InCBConsonant {
			*indic = indicConsonant
		}
	case indicConsonant:
		switch icb {
		case InCBExtend, InCBConsonant:
			// stay indicConsonant
		case InCBLinker:
			*indic = indicLinker
		default:
			*indic = indicNone
		}
	default: // indicLinker
		switch icb {
		case InCBExtend, InCBLinker:
			// stay indicLinker
		case InCBConsonant:
			*indic = indicConsonant
			triggerGB9c = true
		default:
			*indic = indicNone
		}
	}

	// Update GB11 (Extended_Pictographic Extend* ZWJ × Extended_Pictographic) state.
	g1 := p1.GCB()
	var triggerGB11 bool
	switch *picto {
	case pictoNone:
		if p1.IsExtendedPictographic() {
			*picto = pictoExtend
		}
	case pictoExtend:
		switch g1 {
		case GCBExtend:
			// stay pictoExtend
		case GCBZWJ:
			*picto = pictoZWJ
		default:
			if p1.IsExtendedPictographic() {
				*picto = pictoExtend
			} else {
				*picto = pictoNone
			}
		}
	default: // pictoZWJ
		if p1.IsExtendedPictographic() {
			*picto = pictoExtend
			triggerGB11 = true
		} else {
			*picto = pictoNone
		}
	}

	// Update GB12/GB13 (Regional Indicator pair) parity.
	var triggerRI bool
	if g1 == GCBRegionalIndicator {
		triggerRI = *riOdd
		*riOdd = !*riOdd
	} else {
		*riOdd = false
	}

	g0 := p0.GCB()
	m0, m1 := uint16(1)<<g0, uint16(1)<<g1
	switch {
	case g0 == GCBCR && g1 == GCBLF:
		return false // GB3
	case (m0|m1)&gmCtrlCRLF != 0:
		return true // GB4 & GB5
	case g0 == GCBL && m1&gmHangulLVLVT != 0:
		return false // GB6
	case m0&(gmLV|gmV) != 0 && m1&(gmV|gmT) != 0:
		return false // GB7
	case m0&(gmLVT|gmT) != 0 && g1 == GCBT:
		return false // GB8
	case m1&gmExtendZWJSM != 0:
		return false // GB9 & GB9a
	case g0 == GCBPrepend:
		return false // GB9b
	case triggerGB9c:
		return false // GB9c
	case triggerGB11:
		return false // GB11
	case triggerRI:
		return false // GB12 & GB13
	default:
		return true // GB999
	}
}

func decodeRuneAt(s string, i int) (rune, int) {
	if b := s[i]; b < utf8.RuneSelf {
		return rune(b), 1
	}
	return utf8.DecodeRuneInString(s[i:])
}

func decodeLastRuneBefore(s string, pos int) (rune, int) {
	if b := s[pos-1]; b < utf8.RuneSelf {
		return rune(b), 1
	}
	return utf8.DecodeLastRuneInString(s[:pos])
}

// runeStart returns the byte offset of the UTF-8 rune containing byte i
// (0 <= i < len(s)). If s[i] is a continuation byte of a valid multi-byte
// UTF-8 sequence starting 1..3 bytes earlier, it returns that lead byte's
// offset; otherwise it returns i.
func runeStart(s string, i int) int {
	if s[i]&0xC0 != 0x80 {
		return i
	}
	lo := max(i-3, 0)
	for j := i - 1; j >= lo; j-- {
		if s[j]&0xC0 != 0x80 {
			_, n := utf8.DecodeRuneInString(s[j:])
			if j+n > i {
				return j
			}
			return i
		}
	}
	return i
}

// hasIndicConjunctBefore reports whether the runes immediately before pos match
// GB9c's left-hand side: InCB=Consonant (InCB=Extend|InCB=Linker)* InCB=Linker (InCB=Extend|InCB=Linker)*.
func hasIndicConjunctBefore(s string, pos int) bool {
	seenLinker := false
	for pos > 0 {
		r, n := decodeLastRuneBefore(s, pos)
		pos -= n
		switch Lookup(r).InCB() {
		case InCBLinker:
			seenLinker = true
		case InCBExtend:
			// continue walking back
		case InCBConsonant:
			return seenLinker
		default:
			return false
		}
	}
	return false
}

// hasExtPictBeforeZWJ reports whether the runes immediately before zwjStart
// match GB11's left-hand prefix: Extended_Pictographic Extend*.
func hasExtPictBeforeZWJ(s string, zwjStart int) bool {
	pos := zwjStart
	for pos > 0 {
		r, n := decodeLastRuneBefore(s, pos)
		pos -= n
		p := Lookup(r)
		if p.IsExtendedPictographic() {
			return true
		}
		if p.GCB() != GCBExtend {
			return false
		}
	}
	return false
}

// isPrecedingRIOdd reports whether the contiguous run of Regional_Indicator
// runes ending at the rune starting at prevStart has odd length (so the RI at
// prevStart pairs with a following RI under GB12/GB13).
func isPrecedingRIOdd(s string, prevStart int) bool {
	odd := true
	pos := prevStart
	for pos > 0 {
		if s[pos-1] < utf8.RuneSelf {
			break
		}
		r, n := utf8.DecodeLastRuneInString(s[:pos])
		if Lookup(r).GCB() != GCBRegionalIndicator {
			break
		}
		pos -= n
		odd = !odd
	}
	return odd
}

func isGraphemeBoundaryAt(s string, pos, prevStart int, p0, p1 Props) bool {
	g0, g1 := p0.GCB(), p1.GCB()
	m0, m1 := uint16(1)<<g0, uint16(1)<<g1
	switch {
	case g0 == GCBCR && g1 == GCBLF:
		return false // GB3
	case (m0|m1)&gmCtrlCRLF != 0:
		return true // GB4 & GB5
	case g0 == GCBL && m1&gmHangulLVLVT != 0:
		return false // GB6
	case m0&(gmLV|gmV) != 0 && m1&(gmV|gmT) != 0:
		return false // GB7
	case m0&(gmLVT|gmT) != 0 && g1 == GCBT:
		return false // GB8
	case m1&gmExtendZWJSM != 0:
		return false // GB9 & GB9a
	case g0 == GCBPrepend:
		return false // GB9b
	case p1.InCB() == InCBConsonant && (p0.InCB() == InCBExtend || p0.InCB() == InCBLinker):
		return !hasIndicConjunctBefore(s, pos) // GB9c
	case g0 == GCBZWJ && p1.IsExtendedPictographic():
		return !hasExtPictBeforeZWJ(s, prevStart) // GB11
	case g0 == GCBRegionalIndicator && g1 == GCBRegionalIndicator:
		return !isPrecedingRIOdd(s, prevStart) // GB12 & GB13
	default:
		return true // GB999
	}
}

// NextGrapheme returns the byte offset of the first UAX #29 grapheme cluster
// boundary strictly greater than i, clamping i < 0 to 0 and returning len(s)
// when i >= len(s).
//
// It operates directly on UTF-8 bytes in O(cluster_len) time with zero
// allocations and no global lock or cache.
func NextGrapheme(s string, i int) int {
	if i < 0 {
		i = 0
	}
	if i >= len(s) {
		return len(s)
	}
	// Fast path: ASCII byte followed by end-of-string or another ASCII byte,
	// or CR/LF which never join with non-ASCII runes.
	if b := s[i]; b < utf8.RuneSelf {
		if b == '\r' {
			if i+1 < len(s) && s[i+1] == '\n' {
				return i + 2
			}
			return i + 1
		}
		if b == '\n' || i+1 == len(s) || s[i+1] < utf8.RuneSelf {
			return i + 1
		}
	}

	prevStart := runeStart(s, i)
	r0, n0 := decodeRuneAt(s, prevStart)
	pos := prevStart + n0
	if pos >= len(s) {
		return len(s)
	}
	p0 := Lookup(r0)

	// Fast path 1: non-ASCII rune followed by ASCII byte breaks immediately
	// unless r0 is Prepend (ASCII is never Extend/ZWJ/SpacingMark/Hangul/RI/InCB).
	if s[pos] < utf8.RuneSelf {
		if p0.GCB() != GCBPrepend {
			return pos
		}
	} else {
		// Fast path 2: two adjacent base runes (Other/LV/LVT, e.g. CJK/Hangul/Latin)
		// with p0.InCB() == InCBNone always break on iteration 1 without setting up
		// GB9c/GB11/RI tracking state.
		r1, n1 := utf8.DecodeRuneInString(s[pos:])
		p1 := Lookup(r1)
		g0, g1 := p0.GCB(), p1.GCB()
		if (uint16(1)<<g0)&gmFastBase != 0 && (uint16(1)<<g1)&gmFastBase != 0 && p0.InCB() == InCBNone {
			return pos
		}
		// Check stateless single-step break/no-break or fall through with r1/p1 already decoded.
		return nextGraphemeLoop(s, prevStart, pos, p0, pos+n1, p1)
	}

	r1, n1 := decodeRuneAt(s, pos)
	return nextGraphemeLoop(s, prevStart, pos, p0, pos+n1, Lookup(r1))
}

func nextGraphemeLoop(s string, prevStart, pos int, p0 Props, nextPos int, p1 Props) int {
	startedMid := prevStart > 0
	picto := nextPictoState(pictoNone, p0)
	indic := nextIndicState(indicNone, p0)
	riKnown := p0.GCB() != GCBRegionalIndicator || !startedMid
	riOdd := p0.GCB() == GCBRegionalIndicator && !startedMid

	for {
		g0, g1 := p0.GCB(), p1.GCB()
		m0, m1 := uint16(1)<<g0, uint16(1)<<g1

		brk := false
		switch {
		case g0 == GCBCR && g1 == GCBLF:
			// GB3
		case (m0|m1)&gmCtrlCRLF != 0:
			brk = true // GB4 & GB5
		case g0 == GCBL && m1&gmHangulLVLVT != 0:
			// GB6
		case m0&(gmLV|gmV) != 0 && m1&(gmV|gmT) != 0:
			// GB7
		case m0&(gmLVT|gmT) != 0 && g1 == GCBT:
			// GB8
		case m1&gmExtendZWJSM != 0:
			// GB9 & GB9a
		case g0 == GCBPrepend:
			// GB9b
		case p1.InCB() == InCBConsonant && (p0.InCB() == InCBExtend || p0.InCB() == InCBLinker):
			// GB9c
			if indic != indicLinker && !(startedMid && indic == indicNone && hasIndicConjunctBefore(s, pos)) {
				brk = true
			}
		case g0 == GCBZWJ && p1.IsExtendedPictographic():
			// GB11
			if picto != pictoZWJ && !(startedMid && picto == pictoNone && hasExtPictBeforeZWJ(s, prevStart)) {
				brk = true
			}
		case g0 == GCBRegionalIndicator && g1 == GCBRegionalIndicator:
			// GB12 & GB13
			if !riKnown {
				riOdd = isPrecedingRIOdd(s, prevStart)
				riKnown = true
			}
			if !riOdd {
				brk = true
			}
		default:
			brk = true // GB999
		}

		if brk {
			return pos
		}

		if nextPos >= len(s) {
			return len(s)
		}

		picto = nextPictoState(picto, p1)
		indic = nextIndicState(indic, p1)
		if g1 == GCBRegionalIndicator {
			if riKnown {
				riOdd = !riOdd
			}
		} else {
			riKnown = true
			riOdd = false
		}

		prevStart = pos
		pos = nextPos
		p0 = p1

		r1, n1 := decodeRuneAt(s, pos)
		nextPos = pos + n1
		p1 = Lookup(r1)
	}
}

// PrevGrapheme returns the byte offset of the last UAX #29 grapheme cluster
// boundary strictly less than i, clamping i > len(s) to len(s) and returning 0
// when i <= 0.
//
// It operates directly on UTF-8 bytes in O(cluster_len) time with zero
// allocations and no global lock or cache.
func PrevGrapheme(s string, i int) int {
	if i > len(s) {
		i = len(s)
	}
	if i <= 0 {
		return 0
	}
	// Fast path: ASCII byte preceded by start-of-string or another ASCII byte.
	if b := s[i-1]; b < utf8.RuneSelf {
		if i == 1 {
			return 0
		}
		if prev := s[i-2]; prev < utf8.RuneSelf {
			if b == '\n' && prev == '\r' {
				return i - 2
			}
			return i - 1
		}
	}

	pos := i
	if pos < len(s) {
		pos = runeStart(s, pos)
	}
	var p1 Props
	if pos == i {
		r, n := decodeLastRuneBefore(s, pos)
		pos -= n
		if pos == 0 {
			return 0
		}
		p1 = Lookup(r)
	} else {
		r, _ := decodeRuneAt(s, pos)
		p1 = Lookup(r)
	}

	for pos > 0 {
		// Fast path: ASCII byte before non-ASCII rune breaks immediately unless
		// p1 attaches via GB9/GB9a (Extend/ZWJ/SpacingMark).
		if s[pos-1] < utf8.RuneSelf {
			if (uint16(1)<<p1.GCB())&gmExtendZWJSM == 0 {
				return pos
			}
			r0 := rune(s[pos-1])
			prevStart := pos - 1
			p0 := stage2[r0]
			if isGraphemeBoundaryAt(s, pos, prevStart, p0, p1) {
				return pos
			}
			pos = prevStart
			p1 = p0
			continue
		}
		r0, n0 := utf8.DecodeLastRuneInString(s[:pos])
		prevStart := pos - n0
		p0 := Lookup(r0)
		if (uint16(1)<<p0.GCB())&gmFastBase != 0 && (uint16(1)<<p1.GCB())&gmFastBase != 0 && p0.InCB() == InCBNone {
			return pos
		}
		if isGraphemeBoundaryAt(s, pos, prevStart, p0, p1) {
			return pos
		}
		pos = prevStart
		p1 = p0
	}
	return 0
}

func appendASCIIGraphemeBounds(dst []int, s string) []int {
	n := len(dst)
	dst = slices.Grow(dst, len(s)+1)
	if strings.IndexByte(s, '\r') < 0 {
		out := dst[n : n+len(s)+1]
		for i := range out {
			out[i] = i
		}
		return dst[:n+len(s)+1]
	}
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' && i > 0 && s[i-1] == '\r' {
			continue
		}
		dst = append(dst, i)
	}
	return append(dst, len(s))
}

// AppendGraphemeBounds appends the byte offsets where each UAX #29 grapheme
// cluster of s starts, followed by len(s), to dst. For an empty string it
// appends 0.
//
// It performs a single linear UTF-8 pass with zero heap allocations when dst
// has sufficient capacity.
func AppendGraphemeBounds(dst []int, s string) []int {
	if len(s) == 0 {
		return append(dst, 0)
	}
	if isASCII(s) {
		return appendASCIIGraphemeBounds(dst, s)
	}

	dst = append(dst, 0)

	r0, i := decodeRuneAt(s, 0)
	p0 := Lookup(r0)
	picto := nextPictoState(pictoNone, p0)
	indic := nextIndicState(indicNone, p0)
	riOdd := p0.GCB() == GCBRegionalIndicator

	for i < len(s) {
		// Inline ASCII run shortcut: once the previous rune is plain ASCII
		// (so picto/indic/riOdd are already cleared and g0 != Prepend),
		// consecutive ASCII bytes always break except for CR LF.
		if r0 < utf8.RuneSelf && s[i] < utf8.RuneSelf {
			for i < len(s) && s[i] < utf8.RuneSelf {
				b := s[i]
				if !(r0 == '\r' && b == '\n') {
					dst = append(dst, i)
				}
				r0 = rune(b)
				i++
			}
			p0 = stage2[r0]
			if i >= len(s) {
				break
			}
		}

		r1, n1 := decodeRuneAt(s, i)
		p1 := Lookup(r1)
		// Fast path: two base runes (CJK/Hangul/Latin) with no ExtPict/InCB
		// state transitions always break cleanly with zero state mutation.
		if (p0|p1)&(flagExtPict|incbMask<<incbShift) == 0 &&
			(uint16(1)<<p0.GCB())&gmFastBase != 0 &&
			(uint16(1)<<p1.GCB())&gmFastBase != 0 {
			dst = append(dst, i)
		} else if stepGrapheme(p0, p1, &picto, &indic, &riOdd) {
			dst = append(dst, i)
		}
		r0 = r1
		p0 = p1
		i += n1
	}

	return append(dst, len(s))
}
