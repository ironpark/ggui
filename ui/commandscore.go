package ui

import (
	"math"
	"slices"
	"strings"
	"unicode"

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

// preparedQuery holds the per-query rune slices computed once in rank() so
// scoring N entries does not repeat UTF-8 decoding, lowercasing, or Hangul
// decomposition N times.
type preparedQuery struct {
	q    []rune
	lq   []rune
	last []rune
}

func prepareQuery(query string) preparedQuery {
	q := []rune(query)
	if len(q) == 0 {
		return preparedQuery{}
	}
	lq := lowerRunes(q)
	return preparedQuery{q: q, lq: lq, last: hangul.Keys([]rune{}, lq[len(lq)-1])}
}

func scorePrepared(s, ls []rune, pq *preparedQuery, memo *[]float64) float64 {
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
	need := len(s) * len(pq.q)
	buf := *memo
	if cap(buf) < need {
		buf = make([]float64, need)
		*memo = buf
	} else {
		buf = buf[:need]
	}
	for i := range buf {
		buf[i] = -1
	}
	m.memo = buf
	return m.from(0, 0)
}

// commandSearchEntry caches the pre-decoded search forms of one CommandEntry.
type commandSearchEntry struct {
	lowerText string // strings.ToLower(label + " " + keywords) for menuRows substring filter
	s         []rune // []rune(commandText(label, keywords)) for commandScore
	ls        []rune // lowerRunes(s)
}

func makeCommandSearchEntry(e CommandEntry, menuRows bool) commandSearchEntry {
	if e.line {
		return commandSearchEntry{}
	}
	if menuRows {
		if len(e.keywords) == 0 {
			return commandSearchEntry{lowerText: strings.ToLower(e.label + " ")}
		}
		return commandSearchEntry{lowerText: strings.ToLower(e.label + " " + strings.Join(e.keywords, " "))}
	}
	text := commandText(e.label, e.keywords)
	if text == "" {
		return commandSearchEntry{}
	}
	s := []rune(text)
	return commandSearchEntry{s: s, ls: lowerRunes(s)}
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
	lq := lowerRunes(q)
	last := hangul.Keys([]rune{}, lq[len(lq)-1])
	m := scorer{s: s, q: q, ls: lowerRunes(s), lq: lq, last: last}
	if !m.canMatch() {
		return 0
	}
	m.memo = make([]float64, len(s)*len(q))
	for i := range m.memo {
		m.memo[i] = -1
	}
	return m.from(0, 0)
}

// scorer is one text scored against one query.
type scorer struct {
	s, q, ls, lq []rune
	last         []rune // the keys of the query's last rune
	memo         []float64
}

// canMatch reports in O(|s|) time whether q can match s under normal,
// transposed, doubled-letter, or Hangul transitions. It never returns false
// for a query that from(0, 0) would score > 0.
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
	for _, k := range keywords {
		text += " " + strings.TrimSpace(k)
	}
	return text
}

// lowerRunes is s in lower case with a hyphen or any space as one space,
// rune for rune.
func lowerRunes(s []rune) []rune {
	out := make([]rune, len(s))
	for i, r := range s {
		if isSpaceBreak(r) {
			out[i] = ' '
		} else {
			out[i] = unicode.ToLower(r)
		}
	}
	return out
}

func isSpaceBreak(r rune) bool { return r == '-' || unicode.IsSpace(r) }

func isGapBreak(r rune) bool { return strings.ContainsRune(`\/_+.#"@[({&`, r) }

// skipped counts the breaks a jump passes over between the last match and
// the next: punctuation gaps, and spaces or hyphens.
type skipped struct{ gaps, spaces int }

func (k *skipped) pass(r rune) {
	if isGapBreak(r) {
		k.gaps++
	}
	if isSpaceBreak(r) {
		k.spaces++
	}
}

// from scores q[qi:] against s[si:].
func (m *scorer) from(si, qi int) float64 {
	s, q, ls, lq := m.s, m.q, m.ls, m.lq
	if qi == len(q) {
		if si == len(s) {
			return scoreContinue
		}
		return penaltyIncomplete
	}
	if si >= len(s) {
		return 0
	}
	idx := si*len(q) + qi
	if v := m.memo[idx]; v >= 0 {
		return v
	}
	high := 0.0
	var k skipped
	for at := si; at < len(s); at++ {
		if at >= si+2 {
			k.pass(s[at-2])
		}
		n := m.take(at, qi)
		if n == 0 {
			continue
		}
		score := m.from(at+n, qi+1)
		if n > 1 || ls[at] != lq[qi] {
			score *= penaltyJamo
		}
		if score > high {
			score = m.weigh(score, si, at, qi, k)
		}
		high = max(high, m.transposed(score, at, qi))
	}
	m.memo[idx] = high
	return high
}

// weigh is score for the query's rune qi taken at at, the last match
// having ended before si: whole where it carries on from there, most where
// it jumps to the start of a word and little where into one, less for each
// break or letter it skips and for a letter in the other case.
func (m *scorer) weigh(score float64, si, at, qi int, k skipped) float64 {
	s := m.s
	switch {
	case at == si:
		score *= scoreContinue
	case isGapBreak(s[at-1]):
		score *= scoreGapJump
		if k.gaps > 0 && si > 0 {
			score *= math.Pow(penaltySkipped, float64(k.gaps))
		}
	case isSpaceBreak(s[at-1]):
		score *= scoreSpaceJump
		if k.spaces > 0 && si > 0 {
			score *= math.Pow(penaltySkipped, float64(k.spaces))
		}
	default:
		score *= scoreLetterJump
		if si > 0 {
			score *= math.Pow(penaltySkipped, float64(at-si))
		}
	}
	if s[at] != m.q[qi] {
		score *= penaltyCase
	}
	return score
}

// transposed is score, or more where the query's rune qi taken at at
// scores better as the second of two letters the wrong way round, for
// little, or as a letter the query doubles. before is the letter ahead of
// this one, none at the start of the text, where cmdk compares an empty
// string.
func (m *scorer) transposed(score float64, at, qi int) float64 {
	ls, lq := m.ls, m.lq
	before := rune(-1)
	if at > 0 {
		before = ls[at-1]
	}
	if qi+1 < len(lq) &&
		(score < scoreTransposed && before == lq[qi+1] || lq[qi+1] == lq[qi] && before != lq[qi]) {
		if swapped := m.from(at+1, qi+2) * scoreTransposed; swapped > score {
			return swapped
		}
	}
	return score
}

// rank filters the command's entries by how well query abbreviates each
// one's label and keywords, and orders what is left as cmdk does: the
// entries outside any group first, then the groups, the group with the best
// match first; and inside each of those the best match first. Entries that
// score the same keep the order they were given in.
func (c *CommandWidget) rank(query string) []int {
	c.ensureSearchEntries()
	pq := prepareQuery(query)
	keys, hasQwerty := hangul.Qwerty(query)
	var pqQwerty preparedQuery
	if hasQwerty {
		pqQwerty = prepareQuery(keys)
	}
	type hit struct {
		index int
		score float64
	}
	var loose []hit
	var names []string
	groups := map[string][]hit{}
	for i, e := range c.entries {
		if e.line {
			continue
		}
		se := &c.searchEntries[i]
		if len(se.s) == 0 {
			continue
		}
		score := scorePrepared(se.s, se.ls, &pq, &c.scoreMemo)
		if hasQwerty {
			score = max(score, scorePrepared(se.s, se.ls, &pqQwerty, &c.scoreMemo))
		}
		if score <= 0 {
			continue
		}
		if e.group == "" {
			loose = append(loose, hit{i, score})
			continue
		}
		if _, ok := groups[e.group]; !ok {
			names = append(names, e.group)
		}
		groups[e.group] = append(groups[e.group], hit{i, score})
	}
	best := func(a, b hit) int {
		switch {
		case a.score > b.score:
			return -1
		case a.score < b.score:
			return 1
		}
		return 0
	}
	slices.SortStableFunc(loose, best)
	for _, hits := range groups {
		slices.SortStableFunc(hits, best)
	}
	slices.SortStableFunc(names, func(a, b string) int { return best(groups[a][0], groups[b][0]) })
	out := make([]int, 0, len(c.entries))
	for _, h := range loose {
		out = append(out, h.index)
	}
	for _, name := range names {
		for _, h := range groups[name] {
			out = append(out, h.index)
		}
	}
	return out
}
