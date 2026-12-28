package unicodeprop

import "unicode/utf8"

type lbBits uint64

const (
	mAL  lbBits = 1 << LBAL
	mAK  lbBits = 1 << LBAK
	mAP  lbBits = 1 << LBAP
	mAS  lbBits = 1 << LBAS
	mB2  lbBits = 1 << LBB2
	mBA  lbBits = 1 << LBBA
	mBB  lbBits = 1 << LBBB
	mBK  lbBits = 1 << LBBK
	mCB  lbBits = 1 << LBCB
	mCL  lbBits = 1 << LBCL
	mCM  lbBits = 1 << LBCM
	mCP  lbBits = 1 << LBCP
	mCR  lbBits = 1 << LBCR
	mEB  lbBits = 1 << LBEB
	mEM  lbBits = 1 << LBEM
	mEX  lbBits = 1 << LBEX
	mGL  lbBits = 1 << LBGL
	mH2  lbBits = 1 << LBH2
	mH3  lbBits = 1 << LBH3
	mHH  lbBits = 1 << LBHH
	mHL  lbBits = 1 << LBHL
	mHY  lbBits = 1 << LBHY
	mID  lbBits = 1 << LBID
	mIN  lbBits = 1 << LBIN
	mIS  lbBits = 1 << LBIS
	mJL  lbBits = 1 << LBJL
	mJT  lbBits = 1 << LBJT
	mJV  lbBits = 1 << LBJV
	mLF  lbBits = 1 << LBLF
	mNL  lbBits = 1 << LBNL
	mNS  lbBits = 1 << LBNS
	mNU  lbBits = 1 << LBNU
	mOP  lbBits = 1 << LBOP
	mPO  lbBits = 1 << LBPO
	mPR  lbBits = 1 << LBPR
	mRI  lbBits = 1 << LBRI
	mSP  lbBits = 1 << LBSP
	mSY  lbBits = 1 << LBSY
	mVF  lbBits = 1 << LBVF
	mVI  lbBits = 1 << LBVI
	mWJ  lbBits = 1 << LBWJ
	mZW  lbBits = 1 << LBZW
	mZWJ lbBits = 1 << LBZWJ
	mQU  lbBits = 1 << LBQU

	mMandatory   = mBK | mLF | mNL
	mLB6         = mBK | mCR | mLF | mNL
	mLB6_7       = mBK | mCR | mLF | mNL | mSP | mZW
	mLB9_Exclude = mBK | mCR | mLF | mNL | mSP | mZW
	mLB13        = mCL | mCP | mEX | mSY
	mLB15aPrev   = mBK | mCR | mLF | mNL | mOP | mQU | mGL | mSP | mZW
	mLB15bNext   = mSP | mGL | mWJ | mCL | mQU | mCP | mEX | mIS | mSY | mBK | mCR | mLF | mNL | mZW
	mLB20aPrev   = mBK | mCR | mLF | mNL | mSP | mZW | mCB | mGL
	mLB21Next    = mBA | mHH | mHY | mNS
	mHangulLB    = mJL | mJV | mJT | mH2 | mH3
)

const (
	numSeqNone  uint8 = 0 // not in a numeric sequence
	numSeqIn    uint8 = 1 // NU (NU | SY | IS)*
	numSeqClose uint8 = 2 // NU (NU | SY | IS)* (CL | CP)
)

func lbBit(lb LB) lbBits {
	return lbBits(1) << lb
}

// isHangul reports whether r is a Hangul syllable or jamo, matching CSS
// word-break: keep-all suppression in internal/textlayout.
func isHangul(r rune) bool {
	if uint32(r-0xAC00) <= 0xD7A3-0xAC00 {
		return true
	}
	if r < 0x1100 || r > 0xD7FF {
		return false
	}
	return r <= 0x11FF ||
		(r >= 0x3130 && r <= 0x318F) ||
		(r >= 0xA960 && r <= 0xA97F) ||
		r >= 0xD7B0
}

func updateNumSeq(state *uint8, br1 lbBits) bool {
	// LB9: CM and ZWJ do not change the numeric sequence state.
	if br1&(mCM|mZWJ) != 0 {
		return false
	}
	switch *state {
	case numSeqNone:
		if br1 == mNU {
			*state = numSeqIn
		}
		return false
	case numSeqIn:
		switch br1 {
		case mNU, mSY, mIS:
			return true
		case mCL, mCP:
			*state = numSeqClose
			return true
		case mPO, mPR:
			*state = numSeqNone
			return true
		default:
			*state = numSeqNone
			return false
		}
	default: // numSeqClose
		*state = numSeqNone
		return br1&(mPO|mPR) != 0
	}
}

// lineAllowsBreak evaluates UAX #14 rules LB4..LB31 for the boundary before curR.
// It returns true for allowed or mandatory breaks, and false for prohibited breaks.
func lineAllowsBreak(
	brm1, br0, br1, br2 lbBits,
	prevLineRaw, spaceM1, spaceM2, beforeSpaceLineRaw lbBits,
	curR rune, curP Props, isLast bool,
	isPrevSot, beforeSpacesAtSot, beforeSpacesIsPi bool,
	isPrevFinalQuote, isPrevLargeEA, isPrevPrevLargeEA, nextLargeEA bool,
	isPrevDotted, isPrevPrevDotted, isPrevNonAssignedExtPict bool,
	isPrevRIOdd, triggerNum bool,
) bool {
	// LB4 and LB5: BK !, CR !, LF !, NL ! (CR × LF handled in LB6)
	if br0&mMandatory != 0 || (br0 == mCR && curR != '\n') {
		return true
	}

	// LB6 & LB7: × (BK | CR | LF | NL | SP | ZW)
	if br1&mLB6_7 != 0 {
		return false
	}

	// LB8 (ZW SP* ÷) and LB8a (ZWJ ×) operate on raw classes before LB9/LB10.
	if beforeSpaceLineRaw == mZW {
		return true
	}
	if prevLineRaw == mZWJ {
		return false
	}

	// LB9: Do not break a combining character sequence.
	if br1&(mCM|mZWJ) != 0 && br0&mLB9_Exclude == 0 {
		return false
	}

	// LB11: × WJ, WJ ×
	if br0 == mWJ || br1 == mWJ {
		return false
	}

	// LB12 (GL ×) and LB12a ([^SP BA HY HH] × GL)
	if br0 == mGL || (br1 == mGL && br0&(mSP|mBA|mHY|mHH) == 0) {
		return false
	}

	// LB13: × CL, × CP, × EX, × SY
	if br1&mLB13 != 0 {
		return false
	}

	// LB14: OP SP* ×
	if spaceM1 == mOP {
		return false
	}

	// LB15a: (sot | BK | CR | LF | NL | OP | QU | GL | SP | ZW) [\p{Pi}&QU] SP* ×
	if spaceM1 == mQU && beforeSpacesIsPi && (beforeSpacesAtSot || spaceM2&mLB15aPrev != 0) {
		return false
	}

	// LB15b: × [\p{Pf}&QU] (SP | GL | WJ | CL | QU | CP | EX | IS | SY | BK | CR | LF | NL | ZW | eot)
	if br1 == mQU && curP.IsFinalQuote() && (isLast || br2&mLB15bNext != 0) {
		return false
	}
	// LB15c: SP ÷ IS NU
	if br0 == mSP && br1 == mIS && br2 == mNU {
		return true
	}
	// LB15d: × IS
	if br1 == mIS {
		return false
	}

	// LB16: (CL | CP) SP* × NS
	if spaceM1&(mCL|mCP) != 0 && br1 == mNS {
		return false
	}

	// LB17: B2 SP* × B2
	if spaceM1 == mB2 && br1 == mB2 {
		return false
	}

	// LB18: SP ÷
	if br0 == mSP {
		return true
	}

	// LB19: × [QU - \p{Pi}], [QU - \p{Pf}] ×
	if (br1 == mQU && !curP.IsInitialQuote()) || (br0 == mQU && !isPrevFinalQuote) {
		return false
	}

	// LB19a: East Asian quotation marks
	if br1 == mQU && (!isPrevLargeEA || isLast || !nextLargeEA) {
		return false
	}
	if br0 == mQU && (!curP.IsLargeEastAsian() || isPrevSot || !isPrevPrevLargeEA) {
		return false
	}

	// LB20: ÷ CB, CB ÷
	if br0 == mCB || br1 == mCB {
		return true
	}

	// LB20a: (sot | BK | CR | LF | NL | SP | ZW | CB | GL) (HY | HH) × (AL | HL)
	if (isPrevSot || brm1&mLB20aPrev != 0) && br0&(mHY|mHH) != 0 && br1&(mAL|mHL) != 0 {
		return false
	}

	// LB21: × BA, × HH, × HY, × NS, BB ×
	if br1&mLB21Next != 0 || br0 == mBB {
		return false
	}
	// LB21a: HL (HY | HH) × [^HL]
	if brm1 == mHL && br0&(mHY|mHH) != 0 && br1 != mHL {
		return false
	}
	// LB21b: SY × HL
	if br0 == mSY && br1 == mHL {
		return false
	}

	// LB22: × IN
	if br1 == mIN {
		return false
	}

	// LB23: (AL | HL) × NU, NU × (AL | HL)
	if (br0&(mAL|mHL) != 0 && br1 == mNU) || (br0 == mNU && br1&(mAL|mHL) != 0) {
		return false
	}

	// LB23a: PR × (ID | EB | EM), (ID | EB | EM) × PO
	if (br0 == mPR && br1&(mID|mEB|mEM) != 0) || (br0&(mID|mEB|mEM) != 0 && br1 == mPO) {
		return false
	}

	// LB24: (PR | PO) × (AL | HL), (AL | HL) × (PR | PO)
	if (br0&(mPR|mPO) != 0 && br1&(mAL|mHL) != 0) || (br0&(mAL|mHL) != 0 && br1&(mPR|mPO) != 0) {
		return false
	}

	// LB25: Numeric sequences
	if br0&(mPR|mPO) != 0 && (br1 == mNU || (br1&(mOP|mHY) != 0 && br2 == mNU)) {
		return false
	}
	if br0&(mOP|mHY|mIS) != 0 && br1 == mNU {
		return false
	}
	if br0 == mNU && br1&(mNU|mSY|mIS) != 0 {
		return false
	}
	if triggerNum {
		return false
	}

	// LB26: Hangul Jamo & Syllables
	if br0 == mJL && br1&(mJL|mJV|mH2|mH3) != 0 {
		return false
	}
	if br0&(mJV|mH2) != 0 && br1&(mJV|mJT) != 0 {
		return false
	}
	if br0&(mJT|mH3) != 0 && br1 == mJT {
		return false
	}

	// LB27: (JL | JV | JT | H2 | H3) × PO, PR × (JL | JV | JT | H2 | H3)
	if (br0&mHangulLB != 0 && br1 == mPO) || (br0 == mPR && br1&mHangulLB != 0) {
		return false
	}

	// LB28a: Orthographic syllables of Brahmic scripts
	isCurDotted := curR == 0x25CC
	if (br0 == mAP && (isCurDotted || br1&(mAK|mAS) != 0)) ||
		((isPrevDotted || br0&(mAK|mAS) != 0) && br1&(mVF|mVI) != 0) ||
		((isPrevPrevDotted || brm1&(mAK|mAS) != 0) && br0 == mVI && (br1 == mAK || isCurDotted)) ||
		((isPrevDotted || br0&(mAK|mAS) != 0) && (isCurDotted || br1&(mAK|mAS) != 0) && br2 == mVF) {
		return false
	}

	// LB28: (AL | HL) × (AL | HL)
	if br0&(mAL|mHL) != 0 && br1&(mAL|mHL) != 0 {
		return false
	}

	// LB29: IS × (AL | HL)
	if br0 == mIS && br1&(mAL|mHL) != 0 {
		return false
	}

	// LB30a: (RI RI)* RI × RI
	if isPrevRIOdd && br1 == mRI {
		return false
	}

	// LB30b: EB × EM, [\p{Extended_Pictographic}&\p{Cn}] × EM
	if (br0 == mEB || isPrevNonAssignedExtPict) && br1 == mEM {
		return false
	}

	// LB30: (AL | HL | NU) × [OP - EA(F/W/H)], [CP - EA(F/W/H)] × (AL | HL | NU)
	if br0&(mAL|mHL|mNU) != 0 && br1 == mOP && !curP.IsLargeEastAsian() {
		return false
	}
	if br0 == mCP && !isPrevLargeEA && br1&(mAL|mHL|mNU) != 0 {
		return false
	}

	// LB31: Break everywhere else.
	return true
}

// ASCII fast path for pure-ASCII strings.
type asciiLB uint32

const (
	albCM asciiLB = 1 << iota // 0x00..0x08, 0x0E..0x1F, 0x7F
	albBA                     // '\t', '|'
	albLF                     // '\n'
	albBK                     // '\v', '\f'
	albCR                     // '\r'
	albSP                     // ' '
	albEX                     // '!', '?'
	albQU                     // '"', '\''
	albAL                     // letters and other alphabetic symbols
	albPR                     // '$', '+', '\\'
	albPO                     // '%'
	albOP                     // '(', '[', '{'
	albCP                     // ')', ']'
	albCL                     // '}'
	albIS                     // ',', '.', ':', ';'
	albHY                     // '-'
	albSY                     // '/'
	albNU                     // '0'..'9'
)

var asciiLBTable = [128]asciiLB{
	// 0x00..0x0F
	albCM, albCM, albCM, albCM, albCM, albCM, albCM, albCM,
	albCM, albBA, albLF, albBK, albBK, albCR, albCM, albCM,
	// 0x10..0x1F
	albCM, albCM, albCM, albCM, albCM, albCM, albCM, albCM,
	albCM, albCM, albCM, albCM, albCM, albCM, albCM, albCM,
	// 0x20..0x2F: ' ' '!' '"' '#' '$' '%' '&' '\'' '(' ')' '*' '+' ',' '-' '.' '/'
	albSP, albEX, albQU, albAL, albPR, albPO, albAL, albQU,
	albOP, albCP, albAL, albPR, albIS, albHY, albIS, albSY,
	// 0x30..0x3F: '0'..'9' ':' ';' '<' '=' '>' '?'
	albNU, albNU, albNU, albNU, albNU, albNU, albNU, albNU,
	albNU, albNU, albIS, albIS, albAL, albAL, albAL, albEX,
	// 0x40..0x4F: '@' 'A'..'O'
	albAL, albAL, albAL, albAL, albAL, albAL, albAL, albAL,
	albAL, albAL, albAL, albAL, albAL, albAL, albAL, albAL,
	// 0x50..0x5F: 'P'..'Z' '[' '\\' ']' '^' '_'
	albAL, albAL, albAL, albAL, albAL, albAL, albAL, albAL,
	albAL, albAL, albAL, albOP, albPR, albCP, albAL, albAL,
	// 0x60..0x6F: '`' 'a'..'o'
	albAL, albAL, albAL, albAL, albAL, albAL, albAL, albAL,
	albAL, albAL, albAL, albAL, albAL, albAL, albAL, albAL,
	// 0x70..0x7F: 'p'..'z' '{' '|' '}' '~' DEL
	albAL, albAL, albAL, albAL, albAL, albAL, albAL, albAL,
	albAL, albAL, albAL, albOP, albBA, albCL, albAL, albCM,
}

func updateASCIINumSeq(numSeq *uint8, br1 asciiLB) bool {
	if br1 == albCM {
		return false
	}
	switch *numSeq {
	case numSeqNone:
		if br1 == albNU {
			*numSeq = numSeqIn
		}
		return false
	case numSeqIn:
		switch br1 {
		case albNU, albSY, albIS:
			return true
		case albCL, albCP:
			*numSeq = numSeqClose
			return true
		case albPO, albPR:
			*numSeq = numSeqNone
			return true
		default:
			*numSeq = numSeqNone
			return false
		}
	default: // numSeqClose
		*numSeq = numSeqNone
		return br1&(albPO|albPR) != 0
	}
}

func asciiAllowsBreak(brm1, br0, br1, br2, spaceM1 asciiLB, isPrevSot, triggerNum bool, ch byte) bool {
	if br0&(albBK|albLF) != 0 || (br0 == albCR && ch != '\n') {
		return true
	}
	if br1&(albBK|albCR|albLF|albSP) != 0 {
		return false
	}
	if br1 == albCM && br0&(albBK|albCR|albLF|albSP) == 0 {
		return false
	}
	if br1&(albCL|albCP|albEX|albSY) != 0 {
		return false
	}
	if spaceM1 == albOP {
		return false
	}
	if br0 == albSP && br1 == albIS && br2 == albNU {
		return true
	}
	if br1 == albIS {
		return false
	}
	if br0 == albSP {
		return true
	}
	if br1 == albQU || br0 == albQU {
		return false
	}
	if (isPrevSot || brm1&(albBK|albCR|albLF|albSP) != 0) && br0 == albHY && br1 == albAL {
		return false
	}
	if br1&(albBA|albHY) != 0 {
		return false
	}
	if (br0 == albAL && br1 == albNU) || (br0 == albNU && br1 == albAL) {
		return false
	}
	if (br0&(albPR|albPO) != 0 && br1 == albAL) || (br0 == albAL && br1&(albPR|albPO) != 0) {
		return false
	}
	if br0&(albPR|albPO) != 0 && (br1 == albNU || br1&(albOP|albHY) != 0 && br2 == albNU) {
		return false
	}
	if br0&(albOP|albHY|albIS) != 0 && br1 == albNU {
		return false
	}
	if br0 == albNU && br1&(albNU|albSY|albIS) != 0 {
		return false
	}
	if triggerNum {
		return false
	}
	if br0 == albAL && br1 == albAL {
		return false
	}
	if br0 == albIS && br1 == albAL {
		return false
	}
	if (br0&(albAL|albNU) != 0 && br1 == albOP) || (br0 == albCP && br1&(albAL|albNU) != 0) {
		return false
	}
	return true
}

func appendLineBreaksASCII(dst []int, s string) []int {
	n := len(s)
	var prevPrev, prev, beforeSpaces asciiLB
	var numSeq uint8
	var isPrevSot bool

	br0 := asciiLBTable[s[0]]
	updateASCIINumSeq(&numSeq, br0)
	if br0 == albCM {
		prev = albAL
	} else {
		isPrevSot = true
		if br0 != albSP {
			beforeSpaces = br0
		}
		prev = br0
	}

	for i := 1; i < n; i++ {
		ch := s[i]
		br1 := asciiLBTable[ch]
		if prev == albAL {
			if br1 == albAL {
				numSeq = numSeqNone
				beforeSpaces = albAL
				prevPrev = albAL
				isPrevSot = false
				continue
			}
			if br1 == albSP {
				numSeq = numSeqNone
				prevPrev = albAL
				prev = albSP
				isPrevSot = false
				continue
			}
		} else if prev == albSP && br1 == albAL && beforeSpaces != albOP {
			dst = append(dst, i)
			numSeq = numSeqNone
			beforeSpaces = albAL
			prevPrev = albSP
			prev = albAL
			isPrevSot = false
			continue
		}

		br2 := albBK
		if i+1 < n {
			br2 = asciiLBTable[s[i+1]]
		}
		triggerNum := updateASCIINumSeq(&numSeq, br1)
		if asciiAllowsBreak(prevPrev, prev, br1, br2, beforeSpaces, isPrevSot, triggerNum, ch) {
			dst = append(dst, i)
		}
		if br1 == albCM {
			if prev&(albBK|albCR|albLF|albSP) != 0 {
				prev = albAL
			}
		} else {
			isPrevSot = false
			if br1 != albSP {
				beforeSpaces = br1
			}
			prevPrev = prev
			prev = br1
		}
	}
	return append(dst, n)
}

// AppendLineBreaks appends the byte offsets after each UAX #14 line break
// opportunity in s, always ending with len(s) (or 0 for an empty string), to dst.
//
// Line breaks are computed in a single streaming UTF-8 pass in lockstep with
// UAX #29 grapheme cluster tracking so a break opportunity never splits a
// grapheme cluster. When keepAll is true, breaks between adjacent Hangul
// syllables or jamo are suppressed (CSS word-break: keep-all).
//
// It performs zero heap allocations when dst has sufficient capacity.
func AppendLineBreaks(dst []int, s string, keepAll bool) []int {
	if len(s) == 0 {
		return append(dst, 0)
	}
	if isASCII(s) {
		return appendLineBreaksASCII(dst, s)
	}

	var (
		prevPrevLine, prevLine, prevLineRaw                lbBits
		beforeSpacesLine, prevBeforeSpacesLine             lbBits
		beforeSpaceLineRaw                                 lbBits
		beforeSpacesAtSot, beforeSpacesIsPi                bool
		isPrevSot                                          bool
		isPrevDotted, isPrevPrevDotted                     bool
		isPrevNonAssignedExtPict                           bool
		isPrevLargeEA, isPrevPrevLargeEA, isPrevFinalQuote bool
		isPrevRIOdd                                        bool
		numSeq                                             uint8
	)

	// Decode rune 0 and initialize both UAX #14 and UAX #29 states (LB2: no break before index 0).
	var r0 rune
	var curOff int
	var p0 Props
	if b := s[0]; b < utf8.RuneSelf {
		r0, curOff, p0 = rune(b), 1, stage2[b]
	} else {
		r0, curOff = utf8.DecodeRuneInString(s)
		p0 = Lookup(r0)
	}
	if curOff >= len(s) {
		return append(dst, len(s))
	}

	br0 := lbBit(p0.LB())
	updateNumSeq(&numSeq, br0)
	if br0&(mCM|mZWJ) != 0 {
		prevLine = mAL // LB10 at sot
	} else {
		isPrevSot = true
		if br0 != mSP {
			beforeSpacesAtSot = true
			beforeSpacesIsPi = p0.IsInitialQuote()
			beforeSpacesLine = br0
		}
		prevLine = br0
		isPrevDotted = r0 == 0x25CC
		isPrevNonAssignedExtPict = p0.IsUnassignedExtendedPictographic()
	}
	prevLineRaw = br0
	if prevLine != mSP {
		beforeSpaceLineRaw = br0
	}
	if br0 == mRI {
		isPrevRIOdd = true
	}
	isPrevLargeEA = p0.IsLargeEastAsian()
	isPrevFinalQuote = p0.IsFinalQuote()

	// Grapheme state initialized from rune 0.
	prevR := r0
	prevP := p0
	gPicto := nextPictoState(pictoNone, p0)
	gIndic := nextIndicState(indicNone, p0)
	gRIOdd := p0.GCB() == GCBRegionalIndicator

	// Decode rune 1.
	var curR rune
	var curSz int
	var curP Props
	if b := s[curOff]; b < utf8.RuneSelf {
		curR, curSz, curP = rune(b), 1, stage2[b]
	} else {
		curR, curSz = utf8.DecodeRuneInString(s[curOff:])
		curP = Lookup(curR)
	}

	for {
		// Inline fast path for common AL/SP ASCII prose inside mixed Unicode text:
		// when prev was plain ASCII AL/SP with clean state and cur is ASCII AL/SP,
		// avoid decoding lookahead nextR or invoking lineAllowsBreak/stepGrapheme.
		if curR < utf8.RuneSelf && prevR < utf8.RuneSelf && numSeq == numSeqNone &&
			prevLineRaw == prevLine && !isPrevRIOdd && !isPrevDotted && !isPrevPrevDotted &&
			!isPrevNonAssignedExtPict && !isPrevLargeEA && !isPrevPrevLargeEA && !isPrevFinalQuote &&
			gPicto == pictoNone && gIndic == indicNone && !gRIOdd {
			if prevLine == mAL {
				if curP == stage2['a'] { // AL (same Props as 'a': Other, LBAL, no emoji)
					isPrevSot = false
					beforeSpacesAtSot = false
					beforeSpacesIsPi = false
					beforeSpacesLine = mAL
					prevBeforeSpacesLine = mAL
					prevPrevLine = mAL
					beforeSpaceLineRaw = mAL
					prevR = curR
					prevP = curP
					curOff++
					if curOff >= len(s) {
						break
					}
					if b := s[curOff]; b < utf8.RuneSelf {
						curR, curSz, curP = rune(b), 1, stage2[b]
					} else {
						curR, curSz = utf8.DecodeRuneInString(s[curOff:])
						curP = Lookup(curR)
					}
					continue
				}
				if curR == ' ' {
					isPrevSot = false
					prevPrevLine = mAL
					prevLine = mSP
					prevLineRaw = mSP
					prevR = ' '
					prevP = curP
					curOff++
					if curOff >= len(s) {
						break
					}
					if b := s[curOff]; b < utf8.RuneSelf {
						curR, curSz, curP = rune(b), 1, stage2[b]
					} else {
						curR, curSz = utf8.DecodeRuneInString(s[curOff:])
						curP = Lookup(curR)
					}
					continue
				}
			} else if prevLine == mSP && curP == stage2['a'] && beforeSpacesLine != mOP &&
				beforeSpaceLineRaw != mZW && !(beforeSpacesLine == mQU && beforeSpacesIsPi && (beforeSpacesAtSot || prevBeforeSpacesLine&mLB15aPrev != 0)) {
				dst = append(dst, curOff)
				isPrevSot = false
				beforeSpacesAtSot = false
				beforeSpacesIsPi = false
				beforeSpacesLine = mAL
				prevBeforeSpacesLine = mSP
				prevPrevLine = mSP
				prevLine = mAL
				prevLineRaw = mAL
				beforeSpaceLineRaw = mAL
				prevR = curR
				prevP = curP
				curOff++
				if curOff >= len(s) {
					break
				}
				if b := s[curOff]; b < utf8.RuneSelf {
					curR, curSz, curP = rune(b), 1, stage2[b]
				} else {
					curR, curSz = utf8.DecodeRuneInString(s[curOff:])
					curP = Lookup(curR)
				}
				continue
			}
		}

		nextOff := curOff + curSz
		var nextR rune
		var nextSz int
		var nextP Props
		var br2 lbBits
		var nextLargeEA bool
		isLast := nextOff >= len(s)
		if isLast {
			br2 = mBK
		} else if b := s[nextOff]; b < utf8.RuneSelf {
			nextR, nextSz, nextP = rune(b), 1, stage2[b]
			br2 = lbBit(nextP.LB())
		} else {
			nextR, nextSz = utf8.DecodeRuneInString(s[nextOff:])
			nextP = Lookup(nextR)
			br2 = lbBit(nextP.LB())
			nextLargeEA = nextP.IsLargeEastAsian()
		}

		br1 := lbBit(curP.LB())
		triggerNum := updateNumSeq(&numSeq, br1)
		isGB := stepGrapheme(prevP, curP, &gPicto, &gIndic, &gRIOdd)

		if isGB && !(keepAll && isHangul(prevR) && isHangul(curR)) {
			if lineAllowsBreak(
				prevPrevLine, prevLine, br1, br2,
				prevLineRaw, beforeSpacesLine, prevBeforeSpacesLine, beforeSpaceLineRaw,
				curR, curP, isLast,
				isPrevSot, beforeSpacesAtSot, beforeSpacesIsPi,
				isPrevFinalQuote, isPrevLargeEA, isPrevPrevLargeEA, nextLargeEA,
				isPrevDotted, isPrevPrevDotted, isPrevNonAssignedExtPict,
				isPrevRIOdd, triggerNum,
			) {
				dst = append(dst, curOff)
			}
		}

		if isLast {
			break
		}

		// endIteration for curR
		if br1&(mCM|mZWJ) != 0 {
			if prevLine&mLB9_Exclude != 0 {
				prevLine = mAL // LB10
			}
		} else {
			isPrevSot = false
			if br1 != mSP {
				beforeSpacesAtSot = false
				beforeSpacesIsPi = curP.IsInitialQuote()
				beforeSpacesLine = br1
				prevBeforeSpacesLine = prevLine
			}
			prevPrevLine = prevLine
			prevLine = br1
			isPrevPrevDotted = isPrevDotted
			isPrevDotted = curR == 0x25CC
			isPrevNonAssignedExtPict = curP.IsUnassignedExtendedPictographic()
		}
		prevLineRaw = br1
		if prevLine != mSP {
			beforeSpaceLineRaw = br1
		}
		if br1 == mRI {
			isPrevRIOdd = !isPrevRIOdd
		} else if br1&(mCM|mZWJ) == 0 {
			isPrevRIOdd = false
		}

		isPrevPrevLargeEA = isPrevLargeEA
		isPrevLargeEA = curP.IsLargeEastAsian()
		isPrevFinalQuote = curP.IsFinalQuote()
		prevR = curR
		prevP = curP

		curOff = nextOff
		curR, curSz, curP = nextR, nextSz, nextP
	}

	return append(dst, len(s))
}
