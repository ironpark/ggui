package textlayout

import (
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/ironpark/ggui/internal/grapheme"
	"github.com/ironpark/ggui/internal/third_party/typesetting/segmenter"
)

// lineBreaks returns where p may be broken across lines, by the rules of
// UAX #14 as go-text's segmenter finds them: the byte offsets after each
// break opportunity, the last being len(p). The spaces before an
// opportunity belong to the text before it, so a line broken there ends
// with them. Breaks are allowed after spaces and hyphens, between
// ideographs, and not before closing punctuation or after opening
// punctuation. Korean breaks at spaces only, as CSS's word-break: keep-all
// has it: UAX #14 would break between any two syllables.
//
// The breaks of the strings last asked about are kept, since text wraps
// again at each width it is laid out at, and finding them takes as long as
// the rest of wrapping. The slice returned is shared: do not change it.
func lineBreaks(p string) []int {
	c := &lineBreakCache
	c.Lock()
	if breaks, ok := c.cur[p]; ok {
		c.Unlock()
		return breaks
	}
	if breaks, ok := c.prev[p]; ok {
		storeLineBreaksLocked(p, breaks)
		c.Unlock()
		return breaks
	}
	c.Unlock()

	breaks := findLineBreaks(p)

	c.Lock()
	if existing, ok := c.cur[p]; ok {
		c.Unlock()
		return existing
	}
	storeLineBreaksLocked(p, breaks)
	c.Unlock()
	return breaks
}

func storeLineBreaksLocked(p string, breaks []int) {
	c := &lineBreakCache
	if len(c.cur) >= lineBreakCacheSize || c.bytes >= lineBreakCacheBytes {
		// Forget what was not asked about since the last turnover.
		c.prev, c.cur, c.bytes = c.cur, make(map[string][]int, lineBreakCacheSize), 0
	}
	if c.cur == nil {
		c.cur = make(map[string][]int, lineBreakCacheSize)
	}
	// The key is a copy: p is most often a line cut from a longer text,
	// an editor's document, which a new one replaces at each keystroke,
	// and as a key it would keep that whole text alive for each line.
	c.cur[strings.Clone(p)] = breaks
	c.bytes += len(p) + 8*cap(breaks)
}

// lineBreakCacheSize is how many paragraphs' breaks lineBreakCache holds at
// least, unless they are long (see lineBreakCacheBytes): every paragraph of
// a window of text, which a resize wraps again all at once.
const lineBreakCacheSize = 1024

// lineBreakCacheBytes is how many bytes of text and breaks one generation of
// lineBreakCache takes in before it turns over early. A long paragraph being
// typed, or a reply streaming in, is a new string at each change: counted in
// strings alone, a thousand copies of it would be kept.
const lineBreakCacheBytes = 1 << 20

// lineBreakCache holds the breaks of the strings lineBreaks found last, in
// two generations: a lookup that finds its string in prev moves it to cur,
// and when cur is full, it becomes prev and the old prev is dropped.
var lineBreakCache struct {
	sync.Mutex
	cur, prev map[string][]int
	bytes     int // the text and breaks in cur
}

type lineBreakScratch struct {
	runes   []rune
	offsets []int
	breaks  []int
	seg     segmenter.Segmenter
}

const maxLineBreakScratch = 16384

var lineBreakPool = sync.Pool{New: func() any { return new(lineBreakScratch) }}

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

// asciiLBTable maps each ASCII byte (0..127) to its UAX #14 LineBreak class
// as used by the vendored go-text segmenter.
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
	case 0: // noNumSequence
		if br1 == albNU {
			*numSeq = 1
		}
		return false
	case 1: // inNumSequence
		switch br1 {
		case albNU, albSY, albIS:
			return true
		case albCL, albCP:
			*numSeq = 2
			return true
		case albPO, albPR:
			*numSeq = 0
			return true
		default:
			*numSeq = 0
			return false
		}
	default: // seenCloseNum
		*numSeq = 0
		return br1&(albPO|albPR) != 0
	}
}

func asciiAllowsBreak(brm1, br0, br1, br2, spaceM1 asciiLB, isPrevSot, triggerNum bool, ch byte) bool {
	// LB4 and LB5
	if br0&(albBK|albLF) != 0 || (br0 == albCR && ch != '\n') {
		return true
	}
	// LB6 and LB7
	if br1&(albBK|albCR|albLF|albSP) != 0 {
		return false
	}
	// LB9
	if br1 == albCM && br0&(albBK|albCR|albLF|albSP) == 0 {
		return false
	}
	// LB13
	if br1&(albCL|albCP|albEX|albSY) != 0 {
		return false
	}
	// LB14
	if spaceM1 == albOP {
		return false
	}
	// LB15c and LB15d
	if br0 == albSP && br1 == albIS && br2 == albNU {
		return true
	}
	if br1 == albIS {
		return false
	}
	// LB18
	if br0 == albSP {
		return true
	}
	// LB19 and LB19a (ASCII QU has General Category Po and is not East Asian)
	if br1 == albQU || br0 == albQU {
		return false
	}
	// LB20a
	if (isPrevSot || brm1&(albBK|albCR|albLF|albSP) != 0) && br0 == albHY && br1 == albAL {
		return false
	}
	// LB21
	if br1&(albBA|albHY) != 0 {
		return false
	}
	// LB23
	if (br0 == albAL && br1 == albNU) || (br0 == albNU && br1 == albAL) {
		return false
	}
	// LB24
	if (br0&(albPR|albPO) != 0 && br1 == albAL) || (br0 == albAL && br1&(albPR|albPO) != 0) {
		return false
	}
	// LB25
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
	// LB28
	if br0 == albAL && br1 == albAL {
		return false
	}
	// LB29
	if br0 == albIS && br1 == albAL {
		return false
	}
	// LB30 (ASCII OP/CP are not East Asian)
	if (br0&(albAL|albNU) != 0 && br1 == albOP) || (br0 == albCP && br1&(albAL|albNU) != 0) {
		return false
	}
	// LB31: default allow
	return true
}

func findLineBreaksASCII(p string) []int {
	n := len(p)
	if n == 0 {
		return []int{0}
	}
	sc := lineBreakPool.Get().(*lineBreakScratch)
	breaks := sc.breaks[:0]

	var prevPrev, prev, beforeSpaces asciiLB
	var numSeq uint8
	var isPrevSot bool

	// Index 0: update state without emitting a break (LB2).
	br0 := asciiLBTable[p[0]]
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
		ch := p[i]
		br1 := asciiLBTable[ch]
		// Fast path for the common AL/SP prose transitions.
		if prev == albAL {
			if br1 == albAL {
				numSeq = 0
				beforeSpaces = albAL
				prevPrev = albAL
				isPrevSot = false
				continue
			}
			if br1 == albSP {
				numSeq = 0
				prevPrev = albAL
				prev = albSP
				isPrevSot = false
				continue
			}
		} else if prev == albSP && br1 == albAL && beforeSpaces != albOP {
			breaks = append(breaks, i)
			numSeq = 0
			beforeSpaces = albAL
			prevPrev = albSP
			prev = albAL
			isPrevSot = false
			continue
		}

		br2 := albBK
		if i+1 < n {
			br2 = asciiLBTable[p[i+1]]
		}
		triggerNum := updateASCIINumSeq(&numSeq, br1)
		if asciiAllowsBreak(prevPrev, prev, br1, br2, beforeSpaces, isPrevSot, triggerNum, ch) {
			breaks = append(breaks, i)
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
	breaks = append(breaks, n)

	out := make([]int, len(breaks))
	copy(out, breaks)
	if cap(breaks) <= maxLineBreakScratch {
		sc.breaks = breaks[:0]
	} else {
		sc.breaks = nil
	}
	lineBreakPool.Put(sc)
	return out
}

func findLineBreaks(p string) []int {
	if isASCII(p) {
		return findLineBreaksASCII(p)
	}
	return findLineBreaksUnicode(p)
}

func findLineBreaksUnicode(p string) []int {
	sc := lineBreakPool.Get().(*lineBreakScratch)
	defer func() {
		if cap(sc.runes) > maxLineBreakScratch {
			sc.runes = nil
			sc.seg = segmenter.Segmenter{}
		} else {
			sc.runes = sc.runes[:0]
		}
		if cap(sc.offsets) > maxLineBreakScratch {
			sc.offsets = nil
		} else {
			sc.offsets = sc.offsets[:0]
		}
		if cap(sc.breaks) > maxLineBreakScratch {
			sc.breaks = nil
		} else {
			sc.breaks = sc.breaks[:0]
		}
		lineBreakPool.Put(sc)
	}()

	// Decode by hand rather than with InitWithString, so that a byte of
	// invalid UTF-8 is one rune and every rune has its offset.
	runes := sc.runes[:0]
	offsets := sc.offsets[:0]
	for i := 0; i < len(p); {
		r, n := utf8.DecodeRuneInString(p[i:])
		runes = append(runes, r)
		offsets = append(offsets, i)
		i += n
	}
	offsets = append(offsets, len(p))
	sc.runes, sc.offsets = runes, offsets

	sc.seg.Init(runes)
	breaks := sc.breaks[:0]
	var gbounds []int
	gi := 0
	for it := sc.seg.LineIterator(); it.Next(); {
		l := it.Line()
		end := l.Offset + len(l.Text)
		if end < len(runes) && isHangul(runes[end-1]) && isHangul(runes[end]) {
			continue
		}
		// UAX #14 and #29 class some runes apart: an emoji modifier after a
		// combining mark is a break opportunity, though the two make one
		// grapheme cluster. A line never breaks a cluster.
		if b := offsets[end]; b < len(p) {
			if !(b > 0 && p[b-1] < utf8.RuneSelf && p[b] < utf8.RuneSelf && !(p[b-1] == '\r' && p[b] == '\n')) {
				if gbounds == nil {
					gbounds = grapheme.Bounds(p)
				}
				for gi < len(gbounds) && gbounds[gi] < b {
					gi++
				}
				if gi >= len(gbounds) || gbounds[gi] != b {
					continue
				}
			}
		}
		breaks = append(breaks, offsets[end])
	}
	if len(breaks) == 0 || breaks[len(breaks)-1] != len(p) {
		breaks = append(breaks, len(p))
	}
	sc.breaks = breaks
	out := make([]int, len(breaks))
	copy(out, breaks)
	return out
}

// isHangul reports whether r is a Hangul syllable or jamo.
func isHangul(r rune) bool {
	return r >= 0xAC00 && r <= 0xD7A3 || r >= 0x1100 && r <= 0x11FF || r >= 0x3130 && r <= 0x318F ||
		r >= 0xA960 && r <= 0xA97F || r >= 0xD7B0 && r <= 0xD7FF
}
