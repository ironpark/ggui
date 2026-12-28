package ui

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"unicode"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui/internal/hangul"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
)

// The scores are what cmdk's own commandScore (cmdk/src/command-score.ts)
// returns for the same text, query and keywords, computed by running it.
func TestCommandScoreMatchesCmdk(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		text, query string
		keywords    []string
		want        float64
	}{
		{"Toggle dark theme", "tdt", nil, 0.80181981},
		{"Toggle dark theme", "dark", nil, 0.891},
		{"Drag marker", "dark", nil, 0.16744343529970956},
		{"HTML", "HM", nil, 0.1681317},
		{"haml", "HM", nil, 0.16809807534131702},
		{"html", "html", nil, 1},
		{"html5", "html", nil, 0.99},
		{"ouch", "uc", nil, 0.1683},
		{"curtain", "uc", nil, 0.099},
		{"bad", "bd", nil, 0.16983},
		{"bard", "bd", nil, 0.16966017000000003},
		{"foo/bar", "b", nil, 0.792},
		{"foo bar", "b", nil, 0.891},
		{"foo-bar", "b", nil, 0.891},
		{"foo_bar.baz qux", "q", nil, 0.891},
		{"a/b/c/d", "ad", nil, 0.7984008},
		{"ab", "aab", nil, 0.1}, // a doubled letter at the very start of the text
		{"aab", "ab", nil, 0.17},
		{"llama", "lama", nil, 0.17},
		{"banana", "bnn", nil, 0.099},
		{"Profile", "rpofile", nil, 0.1},
		{"Settings", "stg", nil, 0.028493877878829454},
		{"Open Recent", "or", nil, 0.8908218089100001},
		{"Zoom In", "zoom in", nil, 0.9998000100000001},
		{"Zoom-In", "zoom in", nil, 0.9997000299990001},
		{"Copy", "copy", nil, 0.9999},
		{"Copy", "COPY", nil, 0.9997000299990001},
		{"New File", "nf", []string{"create", "document"}, 0.8908218089100001},
		{"New File", "doc", []string{"create", "document"}, 0.891},
		{"New File", "file create", []string{"create", "document"}, 0.8909109000000001},
		{"  New File ", "doc", []string{" create", "document "}, 0.891}, // cmdk trims the value and each keyword
		{"abc", "xyz", nil, 0},
		{"abc", "", nil, 0.99},
		{"", "doc", []string{"document"}, 0}, // no value, no match
		{"Calendar", "cal", nil, 0.989901},
		{"Calculator", "cal", nil, 0.989901},
		{"Search Emoji", "se", nil, 0.989901},
		{"Set theme", "se", nil, 0.989901},
	} {
		if got := commandScore(commandText(c.text, c.keywords), c.query); math.Abs(got-c.want) > 1e-12 {
			t.Errorf("commandScore(%q + %q, %q) = %v, want %v", c.text, c.keywords, c.query, got, c.want)
		}
	}
}

// What a query leaves is ordered as cmdk's sort leaves it: the entries
// outside any group, best first; then the groups, the one holding the best
// match first; and inside a group the best first. Equal scores keep the
// order the entries were given in.
func TestCommandRankOrdersAsCmdkSorts(t *testing.T) {
	t.Parallel()
	entry := func(label, group string) CommandEntry { return CommandItem(label, nil).Group(group) }
	c := Command(ggui.State(""),
		entry("Drag marker", "Edit"),       // 0: dark = 0.167
		entry("Dark reader", "Edit"),       // 1: dark = 0.99
		entry("Toggle dark theme", "View"), // 2: dark = 0.891
		entry("Dark", "View"),              // 3: dark = 0.9999
		entry("Sidebar", "View"),           // 4: no match
		entry("Darken", ""),                // 5: dark = 0.99
		entry("Dark mode", ""),             // 6: dark = 0.99, after 5 by the order given
		entry("A dark horse", ""),          // 7: dark = 0.891
	)
	got := c.rank("dark")
	want := []int{5, 6, 7, 3, 2, 1, 0}
	if len(got) != len(want) {
		t.Fatalf("rank = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("rank = %v, want %v", got, want)
		}
	}
}

// Korean is found as it is typed: a syllable still being composed, lone
// initials, and English typed with the input method left on Korean.
func TestCommandScoreReadsKoreanAsTyped(t *testing.T) {
	for _, tc := range []struct{ text, query string }{
		{"세션 닫기", "셋"},       // 세션's final, before the vowel after moves it on
		{"세션 닫기", "ㅅㅅ"},      // initials
		{"세션 닫기", "세션 다"},    // the last syllable begun
		{"Settings", "ㄴㄷㅅ샤"}, // "setti" on the 2-set layout
	} {
		if commandScore(tc.text, tc.query) <= 0 {
			t.Errorf("%q does not find %q", tc.query, tc.text)
		}
	}
	if commandScore("세션 닫기", "사") != 0 {
		t.Error("another vowel finds the syllable")
	}
	if exact, typed := commandScore("세션", "세션"), commandScore("세션", "셋"); typed >= exact {
		t.Errorf("a syllable being typed scores %v, the word itself %v", typed, exact)
	}
}

func TestCommandScorePrecheckEdgeCases(t *testing.T) {
	t.Parallel()
	// Chained transposition where greedy single-frontier skipping would miss.
	if got := commandScore("babc", "abac"); math.Abs(got-0.017) > 1e-12 {
		t.Fatalf("commandScore(babc, abac) = %v, want 0.017", got)
	}
	if got := commandScore("ab", "aa"); got <= 0 {
		t.Fatalf("commandScore(ab, aa) = %v, want > 0", got)
	}
	if got := commandScore("a", "aaa"); got != 0 {
		t.Fatalf("commandScore(a, aaa) = %v, want 0", got)
	}
	// Long non-matching string must short-circuit via canMatch.
	longText := string(make([]rune, 2000))
	if got := commandScore(longText, "notfound"); got != 0 {
		t.Fatalf("commandScore(longText, notfound) = %v, want 0", got)
	}
}

// refCommandScore is the exact original recursive memoized O(|s|^2 * |q|)
// commandScore algorithm used as the differential oracle for the O(|s| * |q|)
// suffix-max DP implementation.
func refCommandScore(text, query string) float64 {
	if text == "" {
		return 0
	}
	score := refCommandScoreOf(text, query)
	if keys, ok := hangul.Qwerty(query); ok {
		score = max(score, refCommandScoreOf(text, keys))
	}
	return score
}

func refCommandScoreOf(text, query string) float64 {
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
	refLower := func(rs []rune) []rune {
		out := make([]rune, len(rs))
		for i, r := range rs {
			if r == '-' || unicode.IsSpace(r) {
				out[i] = ' '
			} else {
				out[i] = unicode.ToLower(r)
			}
		}
		return out
	}
	ls, lq := refLower(s), refLower(q)
	last := hangul.Keys([]rune{}, lq[len(lq)-1])
	memo := make([]float64, len(s)*len(q))
	for i := range memo {
		memo[i] = -1
	}
	refGap := func(r rune) bool { return strings.ContainsRune(`\/_+.#"@[({&`, r) }
	refSpace := func(r rune) bool { return r == '-' || unicode.IsSpace(r) }
	take := func(at, qi int) int {
		if ls[at] == lq[qi] {
			return 1
		}
		if !hangul.IsHangul(lq[qi]) {
			return 0
		}
		var lk []rune
		if qi == len(lq)-1 {
			lk = last
		}
		return hangul.Match(ls, at, lq[qi], lk)
	}
	var from func(si, qi int) float64
	from = func(si, qi int) float64 {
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
		if v := memo[idx]; v >= 0 {
			return v
		}
		high := 0.0
		gaps, spaces := 0, 0
		for at := si; at < len(s); at++ {
			if at >= si+2 {
				r := s[at-2]
				if refGap(r) {
					gaps++
				}
				if refSpace(r) {
					spaces++
				}
			}
			n := take(at, qi)
			if n == 0 {
				continue
			}
			score := from(at+n, qi+1)
			if n > 1 || ls[at] != lq[qi] {
				score *= penaltyJamo
			}
			if score > high {
				switch {
				case at == si:
					score *= scoreContinue
				case refGap(s[at-1]):
					score *= scoreGapJump
					if gaps > 0 && si > 0 {
						score *= math.Pow(penaltySkipped, float64(gaps))
					}
				case refSpace(s[at-1]):
					score *= scoreSpaceJump
					if spaces > 0 && si > 0 {
						score *= math.Pow(penaltySkipped, float64(spaces))
					}
				default:
					score *= scoreLetterJump
					if si > 0 {
						score *= math.Pow(penaltySkipped, float64(at-si))
					}
				}
				if s[at] != q[qi] {
					score *= penaltyCase
				}
			}
			before := rune(-1)
			if at > 0 {
				before = ls[at-1]
			}
			if qi+1 < len(lq) && (score < scoreTransposed && before == lq[qi+1] || lq[qi+1] == lq[qi] && before != lq[qi]) {
				if swapped := from(at+1, qi+2) * scoreTransposed; swapped > score {
					score = swapped
				}
			}
			high = max(high, score)
		}
		memo[idx] = high
		return high
	}
	return from(0, 0)
}

type scoreDiffInput struct {
	Text  string
	Query string
}

func TestCommandScoreSuffixMaxDPDiffHomun(t *testing.T) {
	t.Parallel()
	alphabet := "abcdeABCDE012 -_/.+#\"@[({&세션닫기설정열기한글셋ㅅㄴㄷ샤ㄱㅎㅏㅣéÉß"
	puncAlphabet := "abAB/\\_+.#\"@[({&- \t"
	koAlphabet := "세션 닫기 설정-열기/검색 셋 ㅅㅅ ㄴㄷㅅ샤 가나다라 ㄱㄴㄷㄹ"
	smallAlphabet := "abcAB /"
	inputGen := homun.Custom(func(s *homun.Source) scoreDiffInput {
		mode := s.Draw(gen.IntRange(0, 4))
		switch mode {
		case 0:
			// Independent arbitrary query across ASCII, punctuation, Hangul, Jamo, Unicode.
			return scoreDiffInput{
				Text:  s.Draw(gen.StringFrom(alphabet, 0, 28)),
				Query: s.Draw(gen.StringFrom(alphabet, 0, 12)),
			}
		case 1:
			// Subsequence of text with random case flips, transpositions, and doubled letters.
			text := s.Draw(gen.StringFrom(alphabet, 0, 28))
			rs := []rune(text)
			if len(rs) == 0 {
				return scoreDiffInput{Text: text, Query: ""}
			}
			var q []rune
			for _, r := range rs {
				if s.Draw(gen.BoolP(0.45)) {
					if s.Draw(gen.BoolP(0.3)) {
						if unicode.IsLower(r) {
							r = unicode.ToUpper(r)
						} else if unicode.IsUpper(r) {
							r = unicode.ToLower(r)
						}
					}
					q = append(q, r)
					if s.Draw(gen.BoolP(0.2)) {
						q = append(q, r)
					}
				}
			}
			if len(q) >= 2 && s.Draw(gen.BoolP(0.4)) {
				i := s.Draw(gen.IntRange(0, len(q)-2))
				q[i], q[i+1] = q[i+1], q[i]
			}
			return scoreDiffInput{Text: text, Query: string(q)}
		case 2:
			// Dense punctuation & gap/space breaks to stress skipped break penalties.
			return scoreDiffInput{
				Text:  s.Draw(gen.StringFrom(puncAlphabet, 1, 24)),
				Query: s.Draw(gen.StringFrom(puncAlphabet, 0, 8)),
			}
		case 3:
			// Hangul syllables, partial Jamo, and 2-set Qwerty queries.
			return scoreDiffInput{
				Text:  s.Draw(gen.StringFrom(koAlphabet, 1, 20)),
				Query: s.Draw(gen.StringFrom(koAlphabet, 0, 8)),
			}
		default:
			// Short dense transposition / doubled-letter stress ("a", "b", "c").
			return scoreDiffInput{
				Text:  s.Draw(gen.StringFrom(smallAlphabet, 1, 14)),
				Query: s.Draw(gen.StringFrom(smallAlphabet, 0, 8)),
			}
		}
	})

	homun.CheckDiff(t, homun.DiffSpec[scoreDiffInput, float64]{
		Gen: inputGen,
		Reference: func(in scoreDiffInput) (float64, error) {
			return refCommandScore(in.Text, in.Query), nil
		},
		Candidate: func(in scoreDiffInput) (float64, error) {
			// Verify both direct commandScore and the flat arena + asciiMask + scorePrepared path.
			direct := commandScore(in.Text, in.Query)
			var idx commandSearchIndex
			idx.rebuild([]CommandEntry{CommandItem(in.Text, nil)}, false)
			var arenaScore float64
			if len(idx.spans) == 1 && idx.spans[0].length > 0 {
				sp := idx.spans[0]
				pq := prepareQuery(in.Query)
				var dp []float64
				if (sp.asciiMask & pq.asciiMask) == pq.asciiMask {
					arenaScore = scorePrepared(idx.sArena[sp.off:sp.off+sp.length], idx.lsArena[sp.off:sp.off+sp.length], &pq, &dp)
				}
				if keys, ok := hangul.Qwerty(in.Query); ok {
					pqQ := prepareQuery(keys)
					if (sp.asciiMask & pqQ.asciiMask) == pqQ.asciiMask {
						arenaScore = max(arenaScore, scorePrepared(idx.sArena[sp.off:sp.off+sp.length], idx.lsArena[sp.off:sp.off+sp.length], &pqQ, &dp))
					}
				}
			}
			// Compare arena path only when TrimSpace didn't alter in.Text (commandText trims label).
			if strings.TrimSpace(in.Text) == in.Text && math.Abs(direct-arenaScore) > 1e-12 {
				return arenaScore, fmt.Errorf("arena path %v != direct %v", arenaScore, direct)
			}
			return direct, nil
		},
		Equal: func(ref, cand float64) bool {
			return math.Abs(ref-cand) <= 1e-12
		},
	}, homun.WithChecks(2000))
}

func TestTypeaheadFoldedPrefixZeroAllocs(t *testing.T) {
	for _, tc := range []struct {
		s, lowerPrefix string
		want           bool
	}{
		{"New York", "new y", true},
		{"New York", "new z", false},
		{"Éclair", "écl", true},
		{"Kelvin", "kel", true},
		{"세션 닫기", "세션", true},
		{"a", "ab", false},
	} {
		if got := hasFoldedPrefix(tc.s, tc.lowerPrefix); got != tc.want {
			t.Errorf("hasFoldedPrefix(%q, %q) = %v, want %v", tc.s, tc.lowerPrefix, got, tc.want)
		}
	}
	for _, tc := range []struct {
		s    string
		want bool
	}{
		{"Llama", true},
		{"AAron", true},
		{"Ééclair", true},
		{"Apple", false},
		{"a", false},
		{"", false},
	} {
		if got := hasDoubledInitial(tc.s); got != tc.want {
			t.Errorf("hasDoubledInitial(%q) = %v, want %v", tc.s, got, tc.want)
		}
	}
	if allocs := testing.AllocsPerRun(50, func() {
		_ = hasFoldedPrefix("Toggle Dark Theme", "toggle")
		_ = hasDoubledInitial("Llama")
	}); allocs != 0 {
		t.Fatalf("typeahead folding allocated %v times, want 0", allocs)
	}
}
