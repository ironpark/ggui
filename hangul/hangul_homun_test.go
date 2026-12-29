package hangul

import (
	"slices"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
)

const hangulUntrustedPropID = "hangul_qwerty_and_untrusted"

// Independent reference tables derived from the Unicode Hangul Syllables standard
// (U+AC00..U+D7A3) and KS X 5002 2-set (Dubeolsik) layout. Kept separate from
// production tables to avoid circular assertions.
var (
	refCho = []rune{
		'ㄱ', 'ㄲ', 'ㄴ', 'ㄷ', 'ㄸ', 'ㄹ', 'ㅁ', 'ㅂ', 'ㅃ',
		'ㅅ', 'ㅆ', 'ㅇ', 'ㅈ', 'ㅉ', 'ㅊ', 'ㅋ', 'ㅌ', 'ㅍ', 'ㅎ',
	}
	refJungExpanded = []string{
		"ㅏ", "ㅐ", "ㅑ", "ㅒ", "ㅓ", "ㅔ", "ㅕ", "ㅖ", "ㅗ",
		"ㅗㅏ", "ㅗㅐ", "ㅗㅣ", "ㅛ", "ㅜ", "ㅜㅓ", "ㅜㅔ", "ㅜㅣ",
		"ㅠ", "ㅡ", "ㅡㅣ", "ㅣ",
	}
	refJongExpanded = []string{
		"", "ㄱ", "ㄲ", "ㄱㅅ", "ㄴ", "ㄴㅈ", "ㄴㅎ", "ㄷ", "ㄹ",
		"ㄹㄱ", "ㄹㅁ", "ㄹㅂ", "ㄹㅅ", "ㄹㅌ", "ㄹㅍ", "ㄹㅎ",
		"ㅁ", "ㅂ", "ㅂㅅ", "ㅅ", "ㅆ", "ㅇ", "ㅈ", "ㅊ", "ㅋ", "ㅌ", "ㅍ", "ㅎ",
	}
	refCompoundJamo = map[rune]string{
		'ㅘ': "ㅗㅏ", 'ㅙ': "ㅗㅐ", 'ㅚ': "ㅗㅣ", 'ㅝ': "ㅜㅓ",
		'ㅞ': "ㅜㅔ", 'ㅟ': "ㅜㅣ", 'ㅢ': "ㅡㅣ",
		'ㄳ': "ㄱㅅ", 'ㄵ': "ㄴㅈ", 'ㄶ': "ㄴㅎ", 'ㄺ': "ㄹㄱ",
		'ㄻ': "ㄹㅁ", 'ㄼ': "ㄹㅂ", 'ㄽ': "ㄹㅅ", 'ㄾ': "ㄹㅌ",
		'ㄿ': "ㄹㅍ", 'ㅀ': "ㄹㅎ", 'ㅄ': "ㅂㅅ",
	}
	refAtomicJamo = []rune(
		"ㄱㄲㄴㄷㄸㄹㅁㅂㅃㅅㅆㅇㅈㅉㅊㅋㅌㅍㅎ" +
			"ㅏㅐㅑㅒㅓㅔㅕㅖㅗㅛㅜㅠㅡㅣ",
	)
	refCompoundJamoList = []rune("ㅘㅙㅚㅝㅞㅟㅢㄳㄵㄶㄺㄻㄼㄽㄾㄿㅀㅄ")
	refQwertyMap        = map[rune]rune{
		'ㅂ': 'q', 'ㅃ': 'q', 'ㅈ': 'w', 'ㅉ': 'w', 'ㄷ': 'e', 'ㄸ': 'e',
		'ㄱ': 'r', 'ㄲ': 'r', 'ㅅ': 't', 'ㅆ': 't', 'ㅛ': 'y', 'ㅕ': 'u',
		'ㅑ': 'i', 'ㅐ': 'o', 'ㅒ': 'o', 'ㅔ': 'p', 'ㅖ': 'p',
		'ㅁ': 'a', 'ㄴ': 's', 'ㅇ': 'd', 'ㄹ': 'f', 'ㅎ': 'g',
		'ㅗ': 'h', 'ㅓ': 'j', 'ㅏ': 'k', 'ㅣ': 'l',
		'ㅋ': 'z', 'ㅌ': 'x', 'ㅊ': 'c', 'ㅍ': 'v', 'ㅠ': 'b', 'ㅜ': 'n', 'ㅡ': 'm',
	}
)

type compoundFinalSpillSpec struct {
	firstJongIdx int // jong index of the single final consonant in s[i]
	nextChoIdx   int // cho index of the initial consonant in s[i+1]
}

var refCompoundFinalSpills = []compoundFinalSpillSpec{
	{1, 9},  // ㄱ + ㅅ -> ㄳ
	{4, 12}, // ㄴ + ㅈ -> ㄵ
	{4, 18}, // ㄴ + ㅎ -> ㄶ
	{8, 0},  // ㄹ + ㄱ -> ㄺ
	{8, 6},  // ㄹ + ㅁ -> ㄻ
	{8, 7},  // ㄹ + ㅂ -> ㄼ
	{8, 9},  // ㄹ + ㅅ -> ㄽ
	{8, 16}, // ㄹ + ㅌ -> ㄾ
	{8, 17}, // ㄹ + ㅍ -> ㄿ
	{8, 18}, // ㄹ + ㅎ -> ㅀ
	{17, 9}, // ㅂ + ㅅ -> ㅄ
}

func refComposeSyllable(choIdx, jungIdx, jongIdx int) rune {
	return rune(0xAC00 + (choIdx*21+jungIdx)*28 + jongIdx)
}

func refIsSyllable(r rune) bool {
	return r >= 0xAC00 && r <= 0xD7A3
}

func refIsCompatJamo(r rune) bool {
	return r >= 'ㄱ' && r <= 'ㅣ'
}

func refIsHangul(r rune) bool {
	return refIsSyllable(r) || refIsCompatJamo(r)
}

func refKeys(r rune) []rune {
	if refIsSyllable(r) {
		idx := int(r - 0xAC00)
		cho := idx / (21 * 28)
		jung := (idx / 28) % 21
		jong := idx % 28
		var out []rune
		out = append(out, refCho[cho])
		out = append(out, []rune(refJungExpanded[jung])...)
		out = append(out, []rune(refJongExpanded[jong])...)
		return out
	}
	if refIsCompatJamo(r) {
		if exp, ok := refCompoundJamo[r]; ok {
			return []rune(exp)
		}
		return []rune{r}
	}
	return nil
}

// refComposeFromKeys returns the single Hangul rune (compatibility jamo or
// composed syllable) typed by keys on a 2-set IME, if keys form exactly one rune.
func refComposeFromKeys(keys []rune) (rune, bool) {
	if len(keys) == 0 {
		return 0, false
	}
	if len(keys) == 1 {
		if refIsCompatJamo(keys[0]) {
			if _, isComp := refCompoundJamo[keys[0]]; !isComp {
				return keys[0], true
			}
		}
		return 0, false
	}
	if len(keys) == 2 {
		pair := string(keys)
		for comp, exp := range refCompoundJamo {
			if exp == pair {
				return comp, true
			}
		}
	}
	choIdx := slices.Index(refCho, keys[0])
	if choIdx < 0 {
		return 0, false
	}
	rest := keys[1:]
	jungIdx := -1
	consumed := 0
	if len(rest) >= 2 {
		if idx := slices.Index(refJungExpanded, string(rest[:2])); idx >= 0 {
			jungIdx = idx
			consumed = 2
		}
	}
	if jungIdx < 0 && len(rest) >= 1 {
		if idx := slices.Index(refJungExpanded, string(rest[:1])); idx >= 0 {
			jungIdx = idx
			consumed = 1
		}
	}
	if jungIdx < 0 {
		return 0, false
	}
	tail := rest[consumed:]
	jongIdx := 0
	if len(tail) > 0 {
		idx := slices.Index(refJongExpanded[1:], string(tail))
		if idx < 0 {
			return 0, false
		}
		jongIdx = idx + 1
	}
	return refComposeSyllable(choIdx, jungIdx, jongIdx), true
}

func refMatch(s []rune, i int, q rune, last []rune) int {
	if last == nil {
		if q >= 'ㄱ' && q <= 'ㅎ' && refIsSyllable(s[i]) {
			if refCho[int(s[i]-0xAC00)/(21*28)] == q {
				return 1
			}
		}
		return 0
	}
	if len(last) == 0 {
		return 0
	}
	k1 := refKeys(s[i])
	if len(k1) == 0 {
		return 0
	}
	have := slices.Clone(k1)
	if i+1 < len(s) {
		have = append(have, refKeys(s[i+1])...)
	}
	if len(last) > len(have) || !slices.Equal(last, have[:len(last)]) {
		return 0
	}
	if len(last) > len(k1) {
		return 2
	}
	return 1
}

func refQwerty(s string) (string, bool) {
	var b strings.Builder
	hasHangul := false
	for _, r := range s {
		ks := refKeys(r)
		if len(ks) == 0 {
			b.WriteRune(r)
			continue
		}
		hasHangul = true
		for _, k := range ks {
			b.WriteRune(refQwertyMap[k])
		}
	}
	return b.String(), hasHangul
}

// --- Generators ---

var (
	// Syllable generator with balanced final-consonant distribution (no final,
	// single final, compound final) so partial-typing and spillover cases occur
	// at realistic rates instead of the uniform 1/28 no-final bias.
	genBalancedSyllable = homun.Custom(func(s *homun.Source) rune {
		cho := s.Draw(gen.IntRange(0, 18))
		jung := s.Draw(gen.IntRange(0, 20))
		jongKind := s.Draw(gen.IntRange(0, 2))
		var jong int
		switch jongKind {
		case 0:
			jong = 0
		case 1:
			singleFinals := []int{1, 2, 4, 7, 8, 16, 17, 19, 20, 21, 22, 23, 24, 25, 26, 27}
			jong = s.Draw(gen.OneOf(singleFinals...))
		default:
			compoundFinals := []int{3, 5, 6, 9, 10, 11, 12, 13, 14, 15, 18}
			jong = s.Draw(gen.OneOf(compoundFinals...))
		}
		return refComposeSyllable(cho, jung, jong)
	})

	genUniformSyllable = gen.IntRange(rune(0xAC00), rune(0xD7A3))

	genCompatJamo = gen.Weighted(
		gen.Weight(6, gen.OneOf(refAtomicJamo...)),
		gen.Weight(4, gen.OneOf(refCompoundJamoList...)),
	)

	genEdgeNonHangulRune = gen.Weighted(
		gen.Weight(3, gen.ASCII()),
		gen.Weight(2, gen.OneOf(
			rune(0),
			rune(-1),
			' ',
			'ㄱ'-1,        // U+3130 (before compatibility jamo)
			'ㅣ'+1,        // U+3164 (Hangul Filler, outside 'ㄱ'..'ㅣ')
			rune(0x1100), // Hangul Jamo Choseong Kiyeok (not compat jamo)
			rune(0x1161), // Hangul Jamo Jungseong A
			rune(0x11A8), // Hangul Jamo Jongseong Kiyeok
			rune(0x318E), // Hangul Compatibility Jamo Araea
			rune(0xABFF), // just before syllableBase
			rune(0xD7A4), // just after syllableLast
			rune(0xD800), // UTF-16 high surrogate start
			rune(0xDFFF), // UTF-16 low surrogate end
			utf8.RuneError,
			unicode.MaxRune,
		)),
		gen.Weight(2, gen.OneOf('漢', '字', '日', '本', 'あ', 'カ', '😀', '🔥', '🇰', '🇷', '\u200d', '\ufeff')),
		gen.Weight(1, gen.IntRange(rune(0xD800), rune(0xDFFF))), // arbitrary surrogates
	)

	genMixedTargetRune = gen.Weighted(
		gen.Weight(7, genBalancedSyllable),
		gen.Weight(2, genCompatJamo),
		gen.Weight(2, gen.OneOf('a', 'Z', '0', ' ', '-', '_', '/', '漢', '😀')),
	)
)

// --- 1. Keys & Initial Properties ---

func TestHangulKeysAndInitialPropertiesHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		r := t.Draw("r", gen.Weighted(
			gen.Weight(4, genUniformSyllable),
			gen.Weight(2, genBalancedSyllable),
			gen.Weight(3, genCompatJamo),
			gen.Weight(4, genEdgeNonHangulRune),
		))
		dstPrefix := t.Draw("dstPrefix", gen.SliceOf(gen.OneOf('a', 'ㄱ', '가', ' ', '😀'), 0, 5))

		// 1. IsHangul(r) iff len(Keys(nil, r)) > 0.
		gotKeys := Keys(nil, r)
		wantHangul := refIsHangul(r)
		if IsHangul(r) != wantHangul {
			t.Fatalf("IsHangul(%U) = %v, want %v", r, IsHangul(r), wantHangul)
		}
		if IsHangul(r) != (len(gotKeys) > 0) {
			t.Fatalf("IsHangul(%U) = %v, but len(Keys(nil, %U)) = %d (%q)", r, IsHangul(r), r, len(gotKeys), string(gotKeys))
		}

		// 2. Keys(dst, r) bounds, prefix preservation, and atomic key domain.
		if len(gotKeys) > 5 {
			t.Fatalf("Keys(nil, %U) emitted %d keys (> 5 invariant backing buf [10]rune): %q", r, len(gotKeys), string(gotKeys))
		}
		dstCopy := slices.Clone(dstPrefix)
		appended := Keys(dstCopy, r)
		if !slices.Equal(appended[:len(dstPrefix)], dstPrefix) {
			t.Fatalf("Keys(dst, %U) clobbered prefix: got %q, want prefix %q", r, string(appended), string(dstPrefix))
		}
		if !slices.Equal(appended[len(dstPrefix):], gotKeys) {
			t.Fatalf("Keys(dst, %U) suffix %q != Keys(nil, r) %q", r, string(appended[len(dstPrefix):]), string(gotKeys))
		}
		for idx, k := range gotKeys {
			if k == ' ' {
				t.Fatalf("Keys(nil, %U)[%d] emitted space", r, idx)
			}
			if _, isComp := refCompoundJamo[k]; isComp {
				t.Fatalf("Keys(nil, %U)[%d] emitted compound jamo %q", r, idx, k)
			}
			if k < jamoBase || k > jamoLast || qwertyKeys[k-jamoBase] == 0 {
				t.Fatalf("Keys(nil, %U)[%d] = %U is not an atomic 2-set key in qwertyKeys", r, idx, k)
			}
		}

		// 3. Initial(r) returns non-zero iff r is a composed syllable, and equals Keys(nil, r)[0].
		gotInit := Initial(r)
		if refIsSyllable(r) {
			if gotInit == 0 {
				t.Fatalf("Initial(%U) = 0 for composed syllable", r)
			}
			if gotInit != gotKeys[0] {
				t.Fatalf("Initial(%U) = %q, but Keys(nil, r)[0] = %q", r, gotInit, gotKeys[0])
			}
			if !slices.Contains(refCho, gotInit) {
				t.Fatalf("Initial(%U) = %q is not a valid initial consonant", r, gotInit)
			}
		} else if gotInit != 0 {
			t.Fatalf("Initial(%U) = %q for non-syllable rune, want 0", r, gotInit)
		}

		// 4. Independent syllable-composition round-trip for (cho, jung, jong).
		// Weight jong==0 alongside uniform 0..27 so no-final, single-final, and
		// compound-final syllables are all well-represented.
		cho := t.Draw("cho", gen.IntRange(0, 18))
		jung := t.Draw("jung", gen.IntRange(0, 20))
		jong := t.Draw("jong", gen.Weighted(
			gen.Weight(1, gen.Const(0)),
			gen.Weight(3, gen.IntRange(0, 27)),
		))
		syl := refComposeSyllable(cho, jung, jong)
		wantSylKeys := append(
			append([]rune{refCho[cho]}, []rune(refJungExpanded[jung])...),
			[]rune(refJongExpanded[jong])...,
		)
		gotSylKeys := Keys(nil, syl)
		if !slices.Equal(gotSylKeys, wantSylKeys) {
			t.Fatalf("Keys(nil, %q) [cho=%d,jung=%d,jong=%d] = %q, want %q",
				syl, cho, jung, jong, string(gotSylKeys), string(wantSylKeys))
		}
		if len(gotSylKeys) < 2 || len(gotSylKeys) > 5 {
			t.Fatalf("syllable %q produced %d keys, want 2..5", syl, len(gotSylKeys))
		}
		if Initial(syl) != refCho[cho] {
			t.Fatalf("Initial(%q) = %q, want %q", syl, Initial(syl), refCho[cho])
		}

		// Coverage guards against vacuous distributions.
		hasCompJung := len([]rune(refJungExpanded[jung])) == 2
		hasCompJong := len([]rune(refJongExpanded[jong])) == 2
		_, rIsCompJamo := refCompoundJamo[r]
		t.Cover("syllable_simple", 10, !hasCompJung && jong == 0)
		t.Cover("syllable_compound_vowel", 15, hasCompJung)
		t.Cover("syllable_compound_final", 15, hasCompJong)
		t.Cover("syllable_max_5_keys", 5, hasCompJung && hasCompJong && len(gotSylKeys) == 5)
		t.Cover("compat_jamo_atomic", 5, refIsCompatJamo(r) && !rIsCompJamo)
		t.Cover("compat_jamo_compound", 5, refIsCompatJamo(r) && rIsCompJamo)
		t.Cover("non_hangul_edge", 15, !refIsHangul(r))
	}, homun.WithChecks(500), homun.WithPropID("hangul_keys_and_initial"))
}

// --- 2. Match Properties ---

func TestHangulMatchPropertiesHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		s := t.Draw("s", gen.SliceOf(genMixedTargetRune, 1, 12))
		i := t.Draw("i", gen.IntRange(0, len(s)-1))

		// Optionally inject a structured spillover pair at (s[i], s[i+1]) so both
		// no-final spillover ("셋"->"세션", "한"->"하늘") and compound-final spillover
		// ("닭"->"달가") are deeply exercised alongside organic random target slices.
		pairMode := t.Draw("pairMode", gen.Weighted(
			gen.Weight(6, gen.Const(0)), // organic random s
			gen.Weight(2, gen.Const(1)), // no-final spillover pair
			gen.Weight(2, gen.Const(2)), // compound-final spillover pair
		))
		if i+1 < len(s) {
			switch pairMode {
			case 1:
				cho1 := t.Draw("noFinalCho1", gen.IntRange(0, 18))
				jung1 := t.Draw("noFinalJung1", gen.IntRange(0, 20))
				// Valid single-final initial consonants (all cho except ㄸ=4, ㅃ=8, ㅉ=13).
				nextCho := t.Draw("noFinalNextCho", gen.OneOf(0, 1, 2, 3, 5, 6, 7, 9, 10, 11, 12, 14, 15, 16, 17, 18))
				jung2 := t.Draw("noFinalJung2", gen.IntRange(0, 20))
				jong2 := t.Draw("noFinalJong2", gen.IntRange(0, 27))
				s[i] = refComposeSyllable(cho1, jung1, 0)
				s[i+1] = refComposeSyllable(nextCho, jung2, jong2)
			case 2:
				spec := t.Draw("spillSpec", gen.OneOf(refCompoundFinalSpills...))
				cho1 := t.Draw("spillCho1", gen.IntRange(0, 18))
				jung1 := t.Draw("spillJung1", gen.IntRange(0, 20))
				jung2 := t.Draw("spillJung2", gen.IntRange(0, 20))
				jong2 := t.Draw("spillJong2", gen.IntRange(0, 27))
				s[i] = refComposeSyllable(cho1, jung1, spec.firstJongIdx)
				s[i+1] = refComposeSyllable(spec.nextChoIdx, jung2, jong2)
			}
		}

		// Draw query rune q: sometimes the exact initial of s[i] so initial-mode
		// hits are well-covered alongside random queries and boundary runes.
		useExactInitial := t.Draw("useExactInitial", gen.Weighted(
			gen.Weight(3, gen.Const(false)),
			gen.Weight(1, gen.Const(true)),
		))
		var q rune
		if useExactInitial && refIsSyllable(s[i]) {
			q = refCho[int(s[i]-0xAC00)/(21*28)]
		} else {
			q = t.Draw("q", gen.Weighted(
				gen.Weight(3, genBalancedSyllable),
				gen.Weight(3, genCompatJamo),
				gen.Weight(2, genEdgeNonHangulRune),
			))
		}

		// 1. Initial-consonant mode (last == nil).
		gotInitMode := Match(s, i, q, nil)
		wantInitMode := refMatch(s, i, q, nil)
		if gotInitMode != wantInitMode {
			t.Fatalf("Match(%q, %d, %U, nil) = %d, want %d", string(s), i, q, gotInitMode, wantInitMode)
		}
		if gotInitMode < 0 || gotInitMode > 2 || i+gotInitMode > len(s) {
			t.Fatalf("Match(%q, %d, %U, nil) out-of-bounds return %d", string(s), i, q, gotInitMode)
		}
		// NUL query must never match a non-syllable rune whose Initial is 0.
		if gotNul := Match(s, i, 0, nil); gotNul != 0 {
			t.Fatalf("Match(%q, %d, 0, nil) = %d, want 0", string(s), i, gotNul)
		}
		// Non-nil empty last slice must always return 0 (never fall back to initial mode).
		if gotEmptyLast := Match(s, i, q, []rune{}); gotEmptyLast != 0 {
			t.Fatalf("Match(%q, %d, %U, []rune{}) = %d, want 0", string(s), i, q, gotEmptyLast)
		}

		// 2. Key-prefix mode with q's keys AND with an arbitrary key sequence.
		qKeys := Keys([]rune{}, q)
		gotQKeys := Match(s, i, q, qKeys)
		wantQKeys := refMatch(s, i, q, qKeys)
		if gotQKeys != wantQKeys {
			t.Fatalf("Match(%q, %d, %U, Keys(%U)=%q) = %d, want %d",
				string(s), i, q, q, string(qKeys), gotQKeys, wantQKeys)
		}
		if gotQKeys < 0 || gotQKeys > 2 || i+gotQKeys > len(s) {
			t.Fatalf("Match(%q, %d, %U, qKeys) out-of-bounds return %d", string(s), i, q, gotQKeys)
		}

		randLast := t.Draw("randLast", gen.SliceOf(gen.Weighted(
			gen.Weight(4, gen.OneOf(refAtomicJamo...)),
			gen.Weight(1, gen.OneOf('a', ' ', 'ㅘ', rune(0))),
		), 0, 7))
		gotRandLast := Match(s, i, q, randLast)
		wantRandLast := refMatch(s, i, q, randLast)
		if gotRandLast != wantRandLast {
			t.Fatalf("Match(%q, %d, %U, %q) = %d, want %d",
				string(s), i, q, string(randLast), gotRandLast, wantRandLast)
		}
		if gotRandLast < 0 || gotRandLast > 2 || i+gotRandLast > len(s) {
			t.Fatalf("Match(%q, %d, %U, randLast) out-of-bounds return %d", string(s), i, q, gotRandLast)
		}

		// 3. Self-match invariant: for any Hangul rune r = s[i], Match(s, i, r, Keys(nil, r)) == 1.
		self := s[i]
		selfKeys := Keys(nil, self)
		gotSelf := Match(s, i, self, selfKeys)
		if IsHangul(self) {
			if gotSelf != 1 {
				t.Fatalf("self-match failed: Match(%q, %d, %q, %q) = %d, want 1",
					string(s), i, self, string(selfKeys), gotSelf)
			}
		} else if gotSelf != 0 {
			t.Fatalf("non-Hangul self-match returned %d, want 0 (s=%q, i=%d)", gotSelf, string(s), i)
		}

		// 4. Partial-typing prefix monotonicity across s[i] and spillover into s[i+1].
		hitWithinPartial := false
		hitSpillNoFinal := false
		hitSpillCompoundFinal := false
		if refIsSyllable(s[i]) {
			k1 := refKeys(s[i])
			combined := slices.Clone(k1)
			hasNextSyllable := i+1 < len(s) && refIsSyllable(s[i+1])
			if i+1 < len(s) {
				combined = append(combined, refKeys(s[i+1])...)
			}

			// Every prefix strictly within or equal to s[i]'s keys composes to a valid
			// intermediate IME rune and must match consuming 1 rune.
			for L := 1; L <= len(k1); L++ {
				imeRune, ok := refComposeFromKeys(combined[:L])
				if !ok {
					t.Fatalf("prefix %q of syllable %q failed IME composition", string(combined[:L]), s[i])
				}
				imeKeys := Keys(nil, imeRune)
				if !slices.Equal(imeKeys, combined[:L]) {
					t.Fatalf("Keys(nil, %q) = %q, want prefix %q", imeRune, string(imeKeys), string(combined[:L]))
				}
				got := Match(s, i, imeRune, imeKeys)
				if got != 1 {
					t.Fatalf("within-syllable partial Match(%q, %d, %q, %q) = %d, want 1",
						string(s), i, imeRune, string(imeKeys), got)
				}
				if L < len(k1) {
					hitWithinPartial = true
				}
			}

			// Every spillover prefix (L > len(k1)) that forms a valid single IME syllable
			// (e.g. "셋"->"세션", "한"->"하늘", "닭"->"달가") must match consuming 2 runes.
			for L := len(k1) + 1; L <= len(combined); L++ {
				imeRune, ok := refComposeFromKeys(combined[:L])
				if !ok {
					continue
				}
				imeKeys := Keys(nil, imeRune)
				if !slices.Equal(imeKeys, combined[:L]) {
					t.Fatalf("spillover Keys(nil, %q) = %q, want prefix %q", imeRune, string(imeKeys), string(combined[:L]))
				}
				got := Match(s, i, imeRune, imeKeys)
				if got != 2 {
					t.Fatalf("spillover partial Match(%q, %d, %q, %q) = %d, want 2",
						string(s), i, imeRune, string(imeKeys), got)
				}
				if i+got > len(s) {
					t.Fatalf("spillover Match returned %d exceeding len(s)=%d at i=%d", got, len(s), i)
				}
				if hasNextSyllable {
					jong1 := int(s[i]-0xAC00) % 28
					if jong1 == 0 {
						hitSpillNoFinal = true
					} else {
						hitSpillCompoundFinal = true
					}
				}
			}
		}

		// Coverage guards.
		t.Cover("initial_mode_hit", 10, gotInitMode == 1)
		t.Cover("initial_mode_miss", 40, gotInitMode == 0)
		t.Cover("self_match_hangul", 40, IsHangul(self) && gotSelf == 1)
		t.Cover("non_hangul_target", 5, !IsHangul(self))
		t.Cover("within_syllable_partial", 40, hitWithinPartial)
		t.Cover("spillover_no_final", 8, hitSpillNoFinal)
		t.Cover("spillover_compound_final", 8, hitSpillCompoundFinal)
		t.Cover("at_end_of_slice", 5, i == len(s)-1)
	}, homun.WithChecks(600), homun.WithPropID("hangul_match_properties"))
}

// --- 3. Qwerty & Untrusted Input Property + Fuzz ---

var genUntrustedHangulString = gen.Weighted(
	gen.Weight(3, gen.StringOf(gen.Weighted(
		gen.Weight(3, genBalancedSyllable),
		gen.Weight(1, genCompatJamo),
	), 1, 16)),
	gen.Weight(3, gen.StringOf(genMixedTargetRune, 1, 20)),
	gen.Weight(2, gen.StringUTF8Edge(0, 32)),
	gen.Weight(2, gen.Bytes(0, 48).Map(func(b []byte) string { return string(b) })),
)

func hangulQwertyAndUntrustedProp(t *homun.T) {
	s := t.Draw("s", genUntrustedHangulString)

	// 1. Qwerty correctness against independent reference & hasHangul iff any IsHangul rune.
	got, hasHangul := Qwerty(s)
	want, wantHasHangul := refQwerty(s)

	anyHangul := false
	anyNonHangul := false
	for _, r := range s {
		if IsHangul(r) {
			anyHangul = true
		} else {
			anyNonHangul = true
		}
	}
	if hasHangul != anyHangul {
		t.Fatalf("Qwerty(%q) hasHangul = %v, want %v", s, hasHangul, anyHangul)
	}
	if hasHangul != wantHasHangul || got != want {
		t.Fatalf("Qwerty(%q) = (%q, %v), want (%q, %v)", s, got, hasHangul, want, wantHasHangul)
	}

	// 2. Non-Hangul valid UTF-8 strings pass through completely unchanged.
	validUTF8 := utf8.ValidString(s)
	if validUTF8 && !hasHangul && got != s {
		t.Fatalf("Qwerty(%q) altered non-Hangul UTF-8 string to %q", s, got)
	}

	// 3. Idempotence: Qwerty(out) has hasHangul == false and returns out unchanged,
	//    and out contains zero Hangul runes.
	for _, r := range got {
		if IsHangul(r) {
			t.Fatalf("Qwerty(%q) output %q still contains Hangul rune %U", s, got, r)
		}
	}
	got2, hasHangul2 := Qwerty(got)
	if hasHangul2 || got2 != got {
		t.Fatalf("Qwerty not idempotent: Qwerty(%q) = (%q, %v), Qwerty(out) = (%q, %v)",
			s, got, hasHangul, got2, hasHangul2)
	}

	// 4. Rune count bounds for valid UTF-8: each rune produces 1..5 output runes.
	if validUTF8 {
		inCount := utf8.RuneCountInString(s)
		outCount := utf8.RuneCountInString(got)
		if outCount < inCount || outCount > 5*inCount {
			t.Fatalf("Qwerty(%q) rune count %d outside [%d, %d]", s, outCount, inCount, 5*inCount)
		}
	}

	// 5. Untrusted string safety across Keys, Initial, IsHangul, and Match.
	runes := []rune(s)
	var keyBuf [16]rune
	for idx, r := range runes {
		ks := Keys(keyBuf[:0], r)
		if len(ks) > 5 {
			t.Fatalf("Keys emitted %d runes (>5) for %U in %q", len(ks), r, s)
		}
		_ = Initial(r)
		_ = IsHangul(r)

		// Exercise Match in all three calling modes at every index without panicking.
		if ret := Match(runes, idx, r, nil); ret < 0 || ret > 2 || idx+ret > len(runes) {
			t.Fatalf("Match(%q, %d, %U, nil) invalid return %d", s, idx, r, ret)
		}
		if ret := Match(runes, idx, r, []rune{}); ret != 0 {
			t.Fatalf("Match(%q, %d, %U, []rune{}) = %d, want 0", s, idx, r, ret)
		}
		if ret := Match(runes, idx, r, ks); ret < 0 || ret > 2 || idx+ret > len(runes) {
			t.Fatalf("Match(%q, %d, %U, ks) invalid return %d", s, idx, r, ret)
		}
	}

	// Coverage guards (evaluated during homun.Check; ignored per-seed in homun.Fuzz).
	t.Cover("qwerty_pure_hangul", 15, anyHangul && !anyNonHangul)
	t.Cover("qwerty_mixed", 15, anyHangul && anyNonHangul)
	t.Cover("qwerty_no_hangul", 15, !anyHangul)
	t.Cover("untrusted_invalid_utf8", 5, !validUTF8)
}

func TestHangulQwertyAndUntrustedHomun(t *testing.T) {
	homun.Check(t, hangulQwertyAndUntrustedProp,
		homun.WithChecks(500),
		homun.WithPropID(hangulUntrustedPropID),
	)
}

func FuzzHangulUntrustedHomun(f *testing.F) {
	homun.Fuzz(f, hangulQwertyAndUntrustedProp,
		homun.WithPropID(hangulUntrustedPropID),
	)
}
