package ui

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ironpark/ggui/ui/internal/hangul"
)

// The weights of commandScore, those of the command-score cmdk ranks its
// items with: a match that carries on from the last one keeps the whole
// score, one that jumps to the start of a word keeps most of it, and one
// that jumps into the middle of a word very little.
const (
	scoreContinue     = 1.0
	scoreSpaceJump    = .9  // to a letter after a space or a hyphen
	scoreGapJump      = .8  // to a letter after other punctuation
	scoreLetterJump   = .17 // to a letter inside a word
	scoreTransposed   = .1  // two letters typed the wrong way round
	penaltySkipped    = .999
	penaltyCase       = .9999
	penaltyIncomplete = .99 // the text goes on after the query ends
	// penaltyJamo is for a Hangul letter of the query that finds a
	// syllable by its keys, not as itself: see hangul.Match.
	penaltyJamo = .99
)

// gapBreakBits is a 128-bit ASCII bitset for isGapBreak, avoiding
// strings.ContainsRune in the DP inner loop.
var gapBreakBits = func() [2]uint64 {
	var b [2]uint64
	for _, r := range `\/_+.#"@[({&` {
		b[r>>6] |= 1 << (uint(r) & 63)
	}
	return b
}()

// asciiMaskBit maps 64 distinct lowered ASCII characters to a unique bit in a
// uint64 presence bitmask. Characters outside this set map to 0, so
// (entryMask & qMask) != qMask rejects impossible matches in one instruction
// with zero false negatives.
var asciiMaskBit = func() [128]uint64 {
	var t [128]uint64
	const chars = "abcdefghijklmnopqrstuvwxyz0123456789 \\/_+.#\"@[({&:-'],)}!?;=$%^*"
	for i := 0; i < len(chars); i++ {
		t[chars[i]] = 1 << uint(i)
	}
	return t
}()

func asciiMaskOfRunes(ls []rune) uint64 {
	var m uint64
	for _, r := range ls {
		if uint32(r) < 128 {
			m |= asciiMaskBit[r]
		}
	}
	return m
}

func asciiMaskOfString(s string) uint64 {
	var m uint64
	for i := 0; i < len(s); i++ {
		if c := s[i]; c < 128 {
			m |= asciiMaskBit[c]
		}
	}
	return m
}

// commandScore is how well query abbreviates text, from 0 for not at all
// to 1 for the same text: the letters of query have to appear in text in
// their order, and score more the more of them run together or start a
// word. "tdt" finds "Toggle dark theme", and "dark" ranks it above
// "Drag marker".
//
// Korean is matched as it is typed: the query's last syllable, maybe
// still being composed, finds what its keys begin, and a lone consonant
// a syllable it begins, so "셋" and "ㅅㅅ" find "세션" (see hangul.Match).
// And a query typed in Hangul with the input method left on Korean finds
// what its keys spell on the 2-set layout, "ㄴㄷㅅ샤" finding "Settings".
func commandScore(text, query string) float64 {
	if text == "" {
		return 0
	}
	score := commandScoreOf(text, query)
	if keys, ok := hangul.Qwerty(query); ok {
		score = max(score, commandScoreOf(text, keys))
	}
	return score
}

// preparedQuery holds the per-query rune slices and ASCII presence mask
// computed once in rank() so scoring N entries does not repeat UTF-8 decoding,
// lowercasing, or Hangul decomposition N times.
type preparedQuery struct {
	q         []rune
	lq        []rune
	last      []rune
	asciiMask uint64
}

func prepareQuery(query string) preparedQuery {
	return prepareQueryInto(query, nil, nil, nil)
}

func prepareQueryInto(query string, qBuf, lqBuf, lastBuf []rune) preparedQuery {
	if query == "" {
		return preparedQuery{}
	}
	q := qBuf[:0]
	lq := lqBuf[:0]
	var mask uint64
	for _, r := range query {
		q = append(q, r)
		var lr rune
		if isSpaceBreak(r) {
			lr = ' '
		} else if uint32(r) < 128 {
			if r >= 'A' && r <= 'Z' {
				lr = r + ('a' - 'A')
			} else {
				lr = r
			}
		} else {
			lr = unicode.ToLower(r)
		}
		lq = append(lq, lr)
		if uint32(lr) < 128 {
			mask |= asciiMaskBit[lr]
		}
	}
	return preparedQuery{
		q:         q,
		lq:        lq,
		last:      hangul.Keys(lastBuf[:0], lq[len(lq)-1]),
		asciiMask: mask,
	}
}

func scorePrepared(s, ls []rune, pq *preparedQuery, dpBuf *[]float64) float64 {
	if len(s) == 0 {
		return 0
	}
	if len(pq.q) == 0 {
		return penaltyIncomplete
	}
	m := scorer{s: s, q: pq.q, ls: ls, lq: pq.lq, last: pq.last}
	if !m.canMatch() {
		return 0
	}
	return m.scoreDP(dpBuf)
}

// commandEntrySpan is a pointer-free descriptor for one entry inside the flat
// commandSearchIndex arenas.
type commandEntrySpan struct {
	off       uint32 // rune offset in sArena/lsArena, or byte offset in lowerArena
	length    uint32 // rune length in sArena/lsArena, or byte length in lowerArena
	asciiMask uint64 // 64-bit ASCII presence bitmask for O(1) rejection
	groupID   int32  // -1 for ungrouped, >= 0 index into groupNames
}

// commandSearchIndex packs all entries' pre-decoded search text into flat
// contiguous pointer-free arenas so GC never scans per-entry rune slices.
type commandSearchIndex struct {
	spans      []commandEntrySpan
	sArena     []rune
	lsArena    []rune
	lowerArena string
	groupNames []string
	menuRows   bool
	valid      bool
}

type commandHit struct {
	index int
	score float64
}

type commandGroupHit struct {
	index   int32
	groupID int32
	score   float64
}

// commandRankScratch holds reusable buffers for CommandWidget.rankInto so
// filtering allocates zero maps or per-group slices across keystrokes.
type commandRankScratch struct {
	qBuf         []rune
	lqBuf        []rune
	lastBuf      []rune
	qQwBuf       []rune
	lqQwBuf      []rune
	lastQwBuf    []rune
	dp           []float64
	loose        []commandHit
	grouped      []commandGroupHit
	activeGroups []int32
	groupCount   []int32
	groupOff     []int32
	groupBest    []float64
	buckets      []commandHit
}

func (idx *commandSearchIndex) rebuild(entries []CommandEntry, menuRows bool) {
	n := len(entries)
	if cap(idx.spans) < n {
		idx.spans = make([]commandEntrySpan, n)
	} else {
		idx.spans = idx.spans[:n]
		clear(idx.spans)
	}
	idx.sArena = idx.sArena[:0]
	idx.lsArena = idx.lsArena[:0]
	idx.lowerArena = ""
	idx.groupNames = idx.groupNames[:0]
	idx.menuRows = menuRows
	idx.valid = true

	if n == 0 {
		return
	}

	if menuRows {
		var totalBytes int
		for _, e := range entries {
			if e.line {
				continue
			}
			totalBytes += len(e.label) + 1
			for _, kw := range e.keywords {
				totalBytes += len(kw) + 1
			}
		}
		var sb strings.Builder
		sb.Grow(totalBytes)
		for i, e := range entries {
			if e.line {
				idx.spans[i] = commandEntrySpan{groupID: -1}
				continue
			}
			off := uint32(sb.Len())
			var mask uint64
			mask = appendLowerBytes(&sb, e.label, mask)
			sb.WriteByte(' ')
			mask |= asciiMaskBit[' ']
			for j, kw := range e.keywords {
				if j > 0 {
					sb.WriteByte(' ')
				}
				mask = appendLowerBytes(&sb, kw, mask)
			}
			idx.spans[i] = commandEntrySpan{
				off:       off,
				length:    uint32(sb.Len()) - off,
				asciiMask: mask,
				groupID:   -1,
			}
		}
		idx.lowerArena = sb.String()
		return
	}

	var totalRunes int
	var groupMap map[string]int32
	for _, e := range entries {
		if e.line {
			continue
		}
		totalRunes += len(e.label)
		for _, kw := range e.keywords {
			totalRunes += 1 + len(kw)
		}
	}
	if cap(idx.sArena) < totalRunes {
		idx.sArena = make([]rune, 0, totalRunes)
		idx.lsArena = make([]rune, 0, totalRunes)
	}
	for i, e := range entries {
		if e.line {
			idx.spans[i] = commandEntrySpan{groupID: -1}
			continue
		}
		text := commandText(e.label, e.keywords)
		if text == "" {
			idx.spans[i] = commandEntrySpan{groupID: -1}
			continue
		}
		gid := int32(-1)
		if e.group != "" {
			if groupMap == nil {
				groupMap = make(map[string]int32, 8)
			}
			if existing, ok := groupMap[e.group]; ok {
				gid = existing
			} else {
				gid = int32(len(idx.groupNames))
				groupMap[e.group] = gid
				idx.groupNames = append(idx.groupNames, e.group)
			}
		}
		off := uint32(len(idx.sArena))
		var mask uint64
		for _, r := range text {
			idx.sArena = append(idx.sArena, r)
			var lr rune
			if isSpaceBreak(r) {
				lr = ' '
			} else if uint32(r) < 128 {
				if r >= 'A' && r <= 'Z' {
					lr = r + ('a' - 'A')
				} else {
					lr = r
				}
			} else {
				lr = unicode.ToLower(r)
			}
			idx.lsArena = append(idx.lsArena, lr)
			if uint32(lr) < 128 {
				mask |= asciiMaskBit[lr]
			}
		}
		idx.spans[i] = commandEntrySpan{
			off:       off,
			length:    uint32(len(idx.sArena)) - off,
			asciiMask: mask,
			groupID:   gid,
		}
	}
}

func appendLowerBytes(sb *strings.Builder, s string, mask uint64) uint64 {
	for i := 0; i < len(s); {
		c := s[i]
		if c < utf8.RuneSelf {
			if c >= 'A' && c <= 'Z' {
				c += 'a' - 'A'
			}
			sb.WriteByte(c)
			mask |= asciiMaskBit[c]
			i++
			continue
		}
		r, sz := utf8.DecodeRuneInString(s[i:])
		lr := unicode.ToLower(r)
		sb.WriteRune(lr)
		if uint32(lr) < 128 {
			mask |= asciiMaskBit[lr]
		}
		i += sz
	}
	return mask
}

// commandScoreOf is commandScore for query as it is.
func commandScoreOf(text, query string) float64 {
	s, q := []rune(text), []rune(query)
	if len(q) == 0 {
		if len(s) == 0 {
			return scoreContinue
		}
		return penaltyIncomplete
	}
	if len(s) == 0 {
		return 0
	}
	ls := lowerRunes(s)
	lq := lowerRunes(q)
	if qMask := asciiMaskOfRunes(lq); qMask != 0 && (asciiMaskOfRunes(ls)&qMask) != qMask {
		return 0
	}
	last := hangul.Keys([]rune{}, lq[len(lq)-1])
	m := scorer{s: s, q: q, ls: ls, lq: lq, last: last}
	if !m.canMatch() {
		return 0
	}
	var dpBuf []float64
	return m.scoreDP(&dpBuf)
}

// scorer is one text scored against one query.
type scorer struct {
	s, q, ls, lq []rune
	last         []rune // the keys of the query's last rune
}

// canMatch reports in O(|s|) time whether q can match s under normal,
// transposed, doubled-letter, or Hangul transitions. It never returns false
// for a query that scoreDP would score > 0.
func (m *scorer) canMatch() bool {
	ls, lq := m.ls, m.lq
	qn := len(lq)
	if qn == 0 {
		return true
	}
	hi := 0
	for i := range ls {
		before := rune(-1)
		if i > 0 {
			before = ls[i-1]
		}
		switch {
		case m.take(i, hi) > 0:
			hi++
			if hi < qn && m.takesPair(before, hi-1) {
				hi++
			}
		case hi > 0 && m.take(i, hi-1) > 0 && m.takesPair(before, hi-1):
			hi++
		}
		if hi >= qn {
			return true
		}
	}
	return false
}

// takesPair reports whether the query's runes j and j+1 can both be taken
// at a rune of the text preceded by before: typed the wrong way round, or
// a letter the query doubles.
func (m *scorer) takesPair(before rune, j int) bool {
	lq := m.lq
	return before == lq[j+1] || (lq[j+1] == lq[j] && before != lq[j])
}

// take is how many runes of the text from at the query's rune qi takes: 1
// for itself, as Hangul by its keys maybe 2, and 0 for none.
func (m *scorer) take(at, qi int) int {
	if m.ls[at] == m.lq[qi] {
		return 1
	}
	if !hangul.IsHangul(m.lq[qi]) {
		return 0
	}
	var last []rune
	if qi == len(m.lq)-1 {
		last = m.last
	}
	return hangul.Match(m.ls, at, m.lq[qi], last)
}

// commandText is what an entry is scored on, as cmdk builds it: the label
// and then the keywords, each trimmed and a space apart. An entry with no
// label is not found, whatever its keywords.
func commandText(label string, keywords []string) string {
	text := strings.TrimSpace(label)
	if text == "" {
		return ""
	}
	if len(keywords) == 0 {
		return text
	}
	var sb strings.Builder
	extra := len(text)
	for _, k := range keywords {
		extra += 1 + len(k)
	}
	sb.Grow(extra)
	sb.WriteString(text)
	for _, k := range keywords {
		sb.WriteByte(' ')
		sb.WriteString(strings.TrimSpace(k))
	}
	return sb.String()
}

// lowerRunes is s in lower case with a hyphen or any space as one space,
// rune for rune.
func lowerRunes(s []rune) []rune {
	out := make([]rune, len(s))
	for i, r := range s {
		if isSpaceBreak(r) {
			out[i] = ' '
		} else if uint32(r) < 128 {
			if r >= 'A' && r <= 'Z' {
				out[i] = r + ('a' - 'A')
			} else {
				out[i] = r
			}
		} else {
			out[i] = unicode.ToLower(r)
		}
	}
	return out
}

func isSpaceBreak(r rune) bool {
	if uint32(r) < 128 {
		return r == '-' || r == ' ' || (r >= '\t' && r <= '\r')
	}
	return unicode.IsSpace(r)
}

func isGapBreak(r rune) bool {
	return uint32(r) < 128 && (gapBreakBits[r>>6]&(1<<(uint(r)&63))) != 0
}

// scoreDP computes the exact command-score in O(|s| · |q|) time using a
// right-to-left suffix-max bottom-up DP over si for each qi, maintaining
// four running suffix maxima (bestGap, bestSpace, bestLetter, bestTrans)
// and folding penaltySkipped incrementally with zero math.Pow calls.
func (m *scorer) scoreDP(dpBuf *[]float64) float64 {
	s, q, ls, lq := m.s, m.q, m.ls, m.lq
	sn, qn := len(s), len(q)
	if qn == 0 {
		if sn == 0 {
			return scoreContinue
		}
		return penaltyIncomplete
	}
	if sn == 0 {
		return 0
	}

	// Single-rune query fast path: no DP rows and no transposition possible.
	if qn == 1 {
		best := 0.0
		q0, lq0 := q[0], lq[0]
		for at := range sn {
			n := m.take(at, 0)
			if n == 0 {
				continue
			}
			sc := penaltyIncomplete
			if at+n == sn {
				sc = scoreContinue
			}
			if n > 1 || ls[at] != lq0 {
				sc *= penaltyJamo
			}
			if at > 0 {
				prev := s[at-1]
				switch {
				case isGapBreak(prev):
					sc *= scoreGapJump
				case isSpaceBreak(prev):
					sc *= scoreSpaceJump
				default:
					sc *= scoreLetterJump
				}
			}
			if s[at] != q0 {
				sc *= penaltyCase
			}
			if sc > best {
				best = sc
			}
		}
		return best
	}

	stride := sn + 1
	need := 3 * stride
	var buf []float64
	if dpBuf != nil {
		buf = *dpBuf
		if cap(buf) < need {
			buf = make([]float64, need)
			*dpBuf = buf
		} else {
			buf = buf[:need]
		}
	} else {
		buf = make([]float64, need)
	}

	// Base row for qi == qn: scoreContinue at end of text, penaltyIncomplete earlier.
	dpNext := buf[:stride]
	dpNext2 := buf[stride : 2*stride]
	dpCur := buf[2*stride : 3*stride]
	for i := range sn {
		dpNext[i] = penaltyIncomplete
	}
	dpNext[sn] = scoreContinue

	// Fill rows qi = qn-1 down to 1 for si in [1, sn-1].
	// (si == 0 is only ever evaluated at qi == 0 because every match advances at+n >= 1.)
	for qi := qn - 1; qi >= 1; qi-- {
		dpCur[sn] = 0
		qch, lqch := q[qi], lq[qi]
		hasNext := qi+1 < qn
		var lqNext rune
		if hasNext {
			lqNext = lq[qi+1]
		}
		var bestGap, bestSpace, bestLetter, bestTrans, nextVal float64
		for si := sn - 1; si >= 1; si-- {
			if si < sn-1 {
				ch := s[si]
				gapCh := isGapBreak(ch)
				spaceCh := !gapCh && isSpaceBreak(ch)
				if gapCh {
					bestGap *= penaltySkipped
				} else if spaceCh {
					bestSpace *= penaltySkipped
				}
				bestLetter *= penaltySkipped
				if nextVal > 0 {
					switch {
					case gapCh:
						if v := nextVal * scoreGapJump; v > bestGap {
							bestGap = v
						}
					case spaceCh:
						if v := nextVal * scoreSpaceJump; v > bestSpace {
							bestSpace = v
						}
					default:
						if v := nextVal * scoreLetterJump * penaltySkipped; v > bestLetter {
							bestLetter = v
						}
					}
				}
			}

			curVal := 0.0
			if n := m.take(si, qi); n > 0 {
				base := dpNext[si+n]
				if n > 1 || ls[si] != lqch {
					base *= penaltyJamo
				}
				curVal = base
				if s[si] != qch {
					curVal *= penaltyCase
				}
				if hasNext {
					before := ls[si-1]
					if before == lqNext || (lqNext == lqch && before != lqch) {
						if swapped := dpNext2[si+1] * scoreTransposed; swapped > bestTrans {
							bestTrans = swapped
						}
					}
				}
			}

			high := curVal
			if bestGap > high {
				high = bestGap
			}
			if bestSpace > high {
				high = bestSpace
			}
			if bestLetter > high {
				high = bestLetter
			}
			if bestTrans > high {
				high = bestTrans
			}
			dpCur[si] = high
			nextVal = curVal
		}
		dpNext2, dpNext, dpCur = dpNext, dpCur, dpNext2
	}

	// Final row qi == 0 at si == 0 (no penaltySkipped applies when si == 0).
	best := 0.0
	q0, lq0, lq1 := q[0], lq[0], lq[1]
	for at := range sn {
		n := m.take(at, 0)
		if n == 0 {
			continue
		}
		sc := dpNext[at+n]
		if n > 1 || ls[at] != lq0 {
			sc *= penaltyJamo
		}
		if at > 0 {
			prev := s[at-1]
			switch {
			case isGapBreak(prev):
				sc *= scoreGapJump
			case isSpaceBreak(prev):
				sc *= scoreSpaceJump
			default:
				sc *= scoreLetterJump
			}
		}
		if s[at] != q0 {
			sc *= penaltyCase
		}
		before := rune(-1)
		if at > 0 {
			before = ls[at-1]
		}
		if before == lq1 || (lq1 == lq0 && before != lq0) {
			if swapped := dpNext2[at+1] * scoreTransposed; swapped > sc {
				sc = swapped
			}
		}
		if sc > best {
			best = sc
		}
	}
	return best
}

// rank filters the command's entries by how well query abbreviates each
// one's label and keywords, and orders what is left as cmdk does: the
// entries outside any group first, then the groups, the group with the best
// match first; and inside each of those the best match first. Entries that
// score the same keep the order they were given in.
func (c *CommandWidget) rank(query string) []int {
	return c.rankInto(nil, query)
}

func (c *CommandWidget) rankInto(dst []int, query string) []int {
	c.ensureSearchEntries()
	sc := &c.rankScratch
	pq := prepareQueryInto(query, sc.qBuf, sc.lqBuf, sc.lastBuf)
	sc.qBuf, sc.lqBuf, sc.lastBuf = pq.q, pq.lq, pq.last
	keys, hasQwerty := hangul.Qwerty(query)
	var pqQwerty preparedQuery
	if hasQwerty {
		pqQwerty = prepareQueryInto(keys, sc.qQwBuf, sc.lqQwBuf, sc.lastQwBuf)
		sc.qQwBuf, sc.lqQwBuf, sc.lastQwBuf = pqQwerty.q, pqQwerty.lq, pqQwerty.last
	}

	idx := &c.searchIdx
	numGroups := len(idx.groupNames)
	if cap(sc.groupCount) < numGroups {
		sc.groupCount = make([]int32, numGroups)
		sc.groupOff = make([]int32, numGroups)
		sc.groupBest = make([]float64, numGroups)
	} else {
		sc.groupCount = sc.groupCount[:numGroups]
		sc.groupOff = sc.groupOff[:numGroups]
		sc.groupBest = sc.groupBest[:numGroups]
	}
	sc.loose = sc.loose[:0]
	sc.grouped = sc.grouped[:0]
	sc.activeGroups = sc.activeGroups[:0]

	sArena, lsArena := idx.sArena, idx.lsArena
	qMask, qwMask := pq.asciiMask, pqQwerty.asciiMask
	for i := range idx.spans {
		sp := idx.spans[i]
		if sp.length == 0 {
			continue
		}
		matchMain := (sp.asciiMask & qMask) == qMask
		matchQwerty := hasQwerty && (sp.asciiMask&qwMask) == qwMask
		if !matchMain && !matchQwerty {
			continue
		}
		end := sp.off + sp.length
		s := sArena[sp.off:end]
		ls := lsArena[sp.off:end]
		var score float64
		if matchMain {
			score = scorePrepared(s, ls, &pq, &sc.dp)
		}
		if matchQwerty {
			score = max(score, scorePrepared(s, ls, &pqQwerty, &sc.dp))
		}
		if score <= 0 {
			continue
		}
		gid := sp.groupID
		if gid < 0 {
			sc.loose = append(sc.loose, commandHit{index: i, score: score})
			continue
		}
		if sc.groupCount[gid] == 0 {
			sc.activeGroups = append(sc.activeGroups, gid)
			sc.groupBest[gid] = score
		} else if score > sc.groupBest[gid] {
			sc.groupBest[gid] = score
		}
		sc.groupCount[gid]++
		sc.grouped = append(sc.grouped, commandGroupHit{index: int32(i), groupID: gid, score: score})
	}

	best := func(a, b commandHit) int {
		switch {
		case a.score > b.score:
			return -1
		case a.score < b.score:
			return 1
		}
		return 0
	}
	if len(sc.loose) > 1 {
		slices.SortStableFunc(sc.loose, best)
	}

	totalHits := len(sc.loose) + len(sc.grouped)
	if dst == nil {
		dst = make([]int, 0, totalHits)
	} else {
		dst = slices.Grow(dst[:0], totalHits)
	}
	for _, h := range sc.loose {
		dst = append(dst, h.index)
	}

	if len(sc.grouped) > 0 {
		off := int32(0)
		for _, gid := range sc.activeGroups {
			sc.groupOff[gid] = off
			off += sc.groupCount[gid]
		}
		if cap(sc.buckets) < int(off) {
			sc.buckets = make([]commandHit, off)
		} else {
			sc.buckets = sc.buckets[:off]
		}
		for _, h := range sc.grouped {
			pos := sc.groupOff[h.groupID]
			sc.buckets[pos] = commandHit{index: int(h.index), score: h.score}
			sc.groupOff[h.groupID] = pos + 1
		}
		if len(sc.activeGroups) > 1 {
			slices.SortStableFunc(sc.activeGroups, func(a, b int32) int {
				sa, sb := sc.groupBest[a], sc.groupBest[b]
				switch {
				case sa > sb:
					return -1
				case sa < sb:
					return 1
				}
				return 0
			})
		}
		for _, gid := range sc.activeGroups {
			cnt := sc.groupCount[gid]
			end := sc.groupOff[gid]
			start := end - cnt
			hits := sc.buckets[start:end]
			if len(hits) > 1 {
				slices.SortStableFunc(hits, best)
			}
			for _, h := range hits {
				dst = append(dst, h.index)
			}
			sc.groupCount[gid] = 0
		}
	}
	return dst
}
