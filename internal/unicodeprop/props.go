package unicodeprop

//go:generate go run gen_tables.go

import (
	"math/bits"
	"unicode/utf8"
)

// Props packs all UAX #29, UAX #14 (LB1-resolved), East_Asian_Width (F/W/H),
// Indic_Conjunct_Break, Extended_Pictographic, and emoji presentation
// properties for a single Unicode code point into 16 bits.
//
// Bit layout:
//
//	bits  0..3  (4 bits): GCB (Grapheme_Cluster_Break, 0..13)
//	bits  4..9  (6 bits): LB1-resolved Line_Break + QU Pi/Pf qualifiers (0..45)
//	bits 10..11 (2 bits): InCB (Indic_Conjunct_Break, 0..3)
//	bits 12..14 (3 bits): emoji / Extended_Pictographic / Cn state
//	bit  15     (1 bit) : IsLargeEastAsian (East_Asian_Width in {F, W, H})
//
// The zero value represents a default unassigned code point: GCBOther, LBAL
// (XX resolved by LB1), InCBNone, non-pictographic, non-emoji, non-large-EA.
type Props uint16

// GCB is the Unicode UAX #29 Grapheme_Cluster_Break property value.
type GCB uint8

const (
	GCBOther             GCB = 0
	GCBCR                GCB = 1
	GCBControl           GCB = 2
	GCBExtend            GCB = 3
	GCBL                 GCB = 4
	GCBLF                GCB = 5
	GCBLV                GCB = 6
	GCBLVT               GCB = 7
	GCBPrepend           GCB = 8
	GCBRegionalIndicator GCB = 9
	GCBSpacingMark       GCB = 10
	GCBT                 GCB = 11
	GCBV                 GCB = 12
	GCBZWJ               GCB = 13
)

// LB is the UAX #14 Line_Break class after applying mandatory rule LB1:
// AI, SG, and XX resolve to LBAL; SA resolves to LBCM for General_Category
// Mn/Mc and LBAL otherwise; CJ resolves to LBNS.
type LB uint8

const (
	LBAL  LB = 0  // Alphabetic (also LB1-resolved AI, SG, XX, non-mark SA)
	LBAK  LB = 1  // Aksara
	LBAP  LB = 2  // Aksara_Prebase
	LBAS  LB = 3  // Aksara_Start
	LBB2  LB = 4  // Break_Both
	LBBA  LB = 5  // Break_After
	LBBB  LB = 6  // Break_Before
	LBBK  LB = 7  // Mandatory_Break
	LBCB  LB = 8  // Contingent_Break
	LBCL  LB = 9  // Close_Punctuation
	LBCM  LB = 10 // Combining_Mark (also LB1-resolved Mn/Mc SA)
	LBCP  LB = 11 // Close_Parenthesis
	LBCR  LB = 12 // Carriage_Return
	LBEB  LB = 13 // E_Base
	LBEM  LB = 14 // E_Modifier
	LBEX  LB = 15 // Exclamation
	LBGL  LB = 16 // Glue
	LBH2  LB = 17 // H2
	LBH3  LB = 18 // H3
	LBHH  LB = 19 // Unambiguous_Hyphen
	LBHL  LB = 20 // Hebrew_Letter
	LBHY  LB = 21 // Hyphen
	LBID  LB = 22 // Ideographic
	LBIN  LB = 23 // Inseparable
	LBIS  LB = 24 // Infix_Numeric
	LBJL  LB = 25 // JL
	LBJT  LB = 26 // JT
	LBJV  LB = 27 // JV
	LBLF  LB = 28 // Line_Feed
	LBNL  LB = 29 // Next_Line
	LBNS  LB = 30 // Nonstarter (also LB1-resolved CJ)
	LBNU  LB = 31 // Numeric
	LBOP  LB = 32 // Open_Punctuation
	LBPO  LB = 33 // Postfix_Numeric
	LBPR  LB = 34 // Prefix_Numeric
	LBRI  LB = 35 // Regional_Indicator
	LBSP  LB = 36 // Space
	LBSY  LB = 37 // Break_Symbols
	LBVF  LB = 38 // Virama_Final
	LBVI  LB = 39 // Virama
	LBWJ  LB = 40 // Word_Joiner
	LBZW  LB = 41 // ZWSpace
	LBZWJ LB = 42 // ZWJ
	LBQU  LB = 43 // Quotation (plain, Pi, and Pf share LBQU via LB())
)

// Internal packed LB codes for QU with General_Category Pi or Pf.
// Placing them immediately above LBQU keeps LB() a single clamp.
const (
	lbQUPi = 44
	lbQUPf = 45
)

// InCB is the Unicode Indic_Conjunct_Break property value used by UAX #29 GB9c.
type InCB uint8

const (
	InCBNone      InCB = 0
	InCBLinker    InCB = 1
	InCBConsonant InCB = 2
	InCBExtend    InCB = 3
)

const (
	gcbMask   = 0x000F
	lbShift   = 4
	lbMask    = 0x003F
	incbShift = 10
	incbMask  = 0x0003

	// Bits 12..14 encode (ExtPict, EmojiCapable, EmojiPres | CnExtPict):
	//   bit 14: Extended_Pictographic
	//   bit 13: EmojiCapable
	//   bit 12: EmojiPres (when bit 13 == 1) OR Cn/Unassigned (when bit 14 == 1 && bit 13 == 0)
	flagPresOrCn     Props = 1 << 12
	flagEmojiCapable Props = 1 << 13
	flagExtPict      Props = 1 << 14
	emojiStateMask   Props = flagExtPict | flagEmojiCapable | flagPresOrCn
	stateEmojiPres   Props = flagEmojiCapable | flagPresOrCn
	stateCnExtPict   Props = flagExtPict | flagPresOrCn

	flagLargeEA Props = 1 << 15
)

// Lookup returns the packed Unicode properties for r.
//
// For all BMP and SMP code points (U+0000..U+1FFFF), Lookup performs two flat
// array loads with zero allocations and no synchronization.
func Lookup(r rune) Props {
	if uint32(r) < 0x20000 {
		return stage2[uint32(stage1[r>>5])+uint32(r&31)]
	}
	return lookupHigh(r)
}

// GCB returns the UAX #29 Grapheme_Cluster_Break property.
func (p Props) GCB() GCB {
	return GCB(p & gcbMask)
}

// LB returns the UAX #14 Line_Break property (resolved per rule LB1).
func (p Props) LB() LB {
	v := LB((p >> lbShift) & lbMask)
	if v > LBQU {
		return LBQU
	}
	return v
}

// InCB returns the Indic_Conjunct_Break property.
func (p Props) InCB() InCB {
	return InCB((p >> incbShift) & incbMask)
}

// IsExtendedPictographic reports whether the code point has the Unicode
// Extended_Pictographic property.
func (p Props) IsExtendedPictographic() bool {
	return p&flagExtPict != 0
}

// IsLargeEastAsian reports whether the code point has East_Asian_Width
// Fullwidth (F), Wide (W), or Halfwidth (H), used by UAX #14 LB19a and LB30.
func (p Props) IsLargeEastAsian() bool {
	return p&flagLargeEA != 0
}

// IsEmojiCapable reports whether the code point has the Unicode Emoji property
// (may present as emoji when followed by U+FE0F or by default).
func (p Props) IsEmojiCapable() bool {
	return p&flagEmojiCapable != 0
}

// HasEmojiPresentation reports whether the code point presents as emoji by
// default (Unicode Emoji_Presentation property).
func (p Props) HasEmojiPresentation() bool {
	return p&stateEmojiPres == stateEmojiPres
}

// IsInitialQuote reports whether the code point has Line_Break=QU and
// General_Category=Pi (Initial_Punctuation), used by UAX #14 LB15a and LB19.
func (p Props) IsInitialQuote() bool {
	return (p>>lbShift)&lbMask == lbQUPi
}

// IsFinalQuote reports whether the code point has Line_Break=QU and
// General_Category=Pf (Final_Punctuation), used by UAX #14 LB15b and LB19.
func (p Props) IsFinalQuote() bool {
	return (p>>lbShift)&lbMask == lbQUPf
}

// IsUnassignedExtendedPictographic reports whether the code point is both
// Extended_Pictographic and General_Category=Cn (Unassigned), used by
// UAX #14 LB30b.
func (p Props) IsUnassignedExtendedPictographic() bool {
	return p&emojiStateMask == stateCnExtPict
}

// IsEmojiCapable reports whether r has the Unicode Emoji property.
func IsEmojiCapable(r rune) bool {
	return Lookup(r).IsEmojiCapable()
}

// HasEmojiPresentation reports whether r presents as emoji by default.
func HasEmojiPresentation(r rune) bool {
	return Lookup(r).HasEmojiPresentation()
}

func loadLE64(s string, i int) uint64 {
	b := s[i:]
	_ = b[7]
	return uint64(b[0]) | uint64(b[1])<<8 | uint64(b[2])<<16 | uint64(b[3])<<24 |
		uint64(b[4])<<32 | uint64(b[5])<<40 | uint64(b[6])<<48 | uint64(b[7])<<56
}

func isASCII(s string) bool {
	i := 0
	for len(s)-i >= 16 {
		w0 := loadLE64(s, i)
		w1 := loadLE64(s, i+8)
		if (w0|w1)&0x8080808080808080 != 0 {
			return false
		}
		i += 16
	}
	if len(s)-i >= 8 {
		if loadLE64(s, i)&0x8080808080808080 != 0 {
			return false
		}
		i += 8
	}
	for ; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// MayHoldEmoji reports cheaply whether s may contain a grapheme cluster that
// [IsEmojiCluster] classifies as an emoji. Such a cluster contains U+FE0F or
// U+20E3, or starts with a default emoji-presentation code point, all of which
// encode with a UTF-8 lead byte of 0xE2 or >= 0xEF. ASCII, Latin, Hangul, and
// CJK spans are skipped in 8-byte SWAR chunks; candidate code points are
// resolved via O(1) trie [Lookup].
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
				if r == '\ufe0f' || r == '\u20e3' || Lookup(r).HasEmojiPresentation() {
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
		if r == '\ufe0f' || r == '\u20e3' || Lookup(r).HasEmojiPresentation() {
			return true
		}
		i += n
	}
	return false
}

// IsEmojiCluster reports whether the grapheme cluster s renders as an emoji:
// a keycap sequence (#, *, or 0-9 with U+20E3), an emoji-capable code point
// with U+FE0F, or a code point with default emoji presentation. U+FE0E
// requests text presentation and always wins.
func IsEmojiCluster(s string) bool {
	if len(s) < 3 {
		return false
	}
	r, n := utf8.DecodeRuneInString(s)
	if n == len(s) {
		return Lookup(r).HasEmojiPresentation()
	}
	if r == '\ufe0e' {
		return false
	}
	hasFE0F := r == '\ufe0f'
	has20E3 := r == '\u20e3'
	for i := n; i < len(s); {
		if s[i] < utf8.RuneSelf {
			i++
			continue
		}
		c, sz := utf8.DecodeRuneInString(s[i:])
		switch c {
		case '\ufe0e':
			return false
		case '\ufe0f':
			hasFE0F = true
		case '\u20e3':
			has20E3 = true
		}
		i += sz
	}
	if has20E3 && (r == '#' || r == '*' || (r >= '0' && r <= '9')) {
		return true
	}
	if hasFE0F {
		return Lookup(r).IsEmojiCapable()
	}
	return Lookup(r).HasEmojiPresentation()
}
