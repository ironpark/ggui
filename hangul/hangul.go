// Package hangul matches Korean text the way it is typed.
//
// A Korean word is typed a jamo at a time, and the input method composes
// the jamo into syllables as it goes, so what is typed partway seldom
// equals what it will become: "세션" is "셋" a key before its end, its last
// consonant taken as a final until the vowel after it moves it on. A
// search that compares runes misses it until the word is done. Match
// compares the last rune of a query by its keys instead, and a lone
// consonant before it as the initial of a syllable, so that "ㅅㅅ" finds
// "세션" as well, as Korean users expect of a search.
//
// And English typed with the input method left on Korean comes as Hangul:
// Qwerty reads it back as the keys that typed it on the 2-set layout.
package hangul

import (
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	syllableBase = 0xAC00
	syllableLast = 0xD7A3
	jungCount    = 21
	jongCount    = 28

	jamoBase  = 'ㄱ' // U+3131
	jamoLast  = 'ㅣ' // U+3163
	jamoCount = jamoLast - jamoBase + 1
)

var (
	choRunes  = [19]rune{'ㄱ', 'ㄲ', 'ㄴ', 'ㄷ', 'ㄸ', 'ㄹ', 'ㅁ', 'ㅂ', 'ㅃ', 'ㅅ', 'ㅆ', 'ㅇ', 'ㅈ', 'ㅉ', 'ㅊ', 'ㅋ', 'ㅌ', 'ㅍ', 'ㅎ'}
	jungRunes = [21]rune{'ㅏ', 'ㅐ', 'ㅑ', 'ㅒ', 'ㅓ', 'ㅔ', 'ㅕ', 'ㅖ', 'ㅗ', 'ㅘ', 'ㅙ', 'ㅚ', 'ㅛ', 'ㅜ', 'ㅝ', 'ㅞ', 'ㅟ', 'ㅠ', 'ㅡ', 'ㅢ', 'ㅣ'}
	jongRunes = [28]rune{' ', 'ㄱ', 'ㄲ', 'ㄳ', 'ㄴ', 'ㄵ', 'ㄶ', 'ㄷ', 'ㄹ', 'ㄺ', 'ㄻ', 'ㄼ', 'ㄽ', 'ㄾ', 'ㄿ', 'ㅀ', 'ㅁ', 'ㅂ', 'ㅄ', 'ㅅ', 'ㅆ', 'ㅇ', 'ㅈ', 'ㅊ', 'ㅋ', 'ㅌ', 'ㅍ', 'ㅎ'}

	// compounds are the jamo typed as two keys, the compound vowels and the
	// compound finals, indexed by r - 'ㄱ'.
	compounds = [jamoCount][2]rune{
		'ㅘ' - jamoBase: {'ㅗ', 'ㅏ'}, 'ㅙ' - jamoBase: {'ㅗ', 'ㅐ'}, 'ㅚ' - jamoBase: {'ㅗ', 'ㅣ'}, 'ㅝ' - jamoBase: {'ㅜ', 'ㅓ'},
		'ㅞ' - jamoBase: {'ㅜ', 'ㅔ'}, 'ㅟ' - jamoBase: {'ㅜ', 'ㅣ'}, 'ㅢ' - jamoBase: {'ㅡ', 'ㅣ'},
		'ㄳ' - jamoBase: {'ㄱ', 'ㅅ'}, 'ㄵ' - jamoBase: {'ㄴ', 'ㅈ'}, 'ㄶ' - jamoBase: {'ㄴ', 'ㅎ'}, 'ㄺ' - jamoBase: {'ㄹ', 'ㄱ'},
		'ㄻ' - jamoBase: {'ㄹ', 'ㅁ'}, 'ㄼ' - jamoBase: {'ㄹ', 'ㅂ'}, 'ㄽ' - jamoBase: {'ㄹ', 'ㅅ'}, 'ㄾ' - jamoBase: {'ㄹ', 'ㅌ'},
		'ㄿ' - jamoBase: {'ㄹ', 'ㅍ'}, 'ㅀ' - jamoBase: {'ㄹ', 'ㅎ'}, 'ㅄ' - jamoBase: {'ㅂ', 'ㅅ'},
	}

	// qwertyKeys are the letters of the keys the 2-set layout types each jamo
	// with, the shifted ones read in lower case as the rest, indexed by r - 'ㄱ'.
	qwertyKeys = [jamoCount]byte{
		'ㅂ' - jamoBase: 'q', 'ㅈ' - jamoBase: 'w', 'ㄷ' - jamoBase: 'e', 'ㄱ' - jamoBase: 'r', 'ㅅ' - jamoBase: 't',
		'ㅛ' - jamoBase: 'y', 'ㅕ' - jamoBase: 'u', 'ㅑ' - jamoBase: 'i', 'ㅐ' - jamoBase: 'o', 'ㅔ' - jamoBase: 'p',
		'ㅁ' - jamoBase: 'a', 'ㄴ' - jamoBase: 's', 'ㅇ' - jamoBase: 'd', 'ㄹ' - jamoBase: 'f', 'ㅎ' - jamoBase: 'g',
		'ㅗ' - jamoBase: 'h', 'ㅓ' - jamoBase: 'j', 'ㅏ' - jamoBase: 'k', 'ㅣ' - jamoBase: 'l',
		'ㅋ' - jamoBase: 'z', 'ㅌ' - jamoBase: 'x', 'ㅊ' - jamoBase: 'c', 'ㅍ' - jamoBase: 'v',
		'ㅠ' - jamoBase: 'b', 'ㅜ' - jamoBase: 'n', 'ㅡ' - jamoBase: 'm',
		'ㅃ' - jamoBase: 'q', 'ㅉ' - jamoBase: 'w', 'ㄸ' - jamoBase: 'e', 'ㄲ' - jamoBase: 'r', 'ㅆ' - jamoBase: 't',
		'ㅒ' - jamoBase: 'o', 'ㅖ' - jamoBase: 'p',
	}
)

// IsHangul reports whether r is a syllable or a compatibility jamo, the
// runes Keys finds keys in.
func IsHangul(r rune) bool {
	return r >= syllableBase && r <= syllableLast || r >= jamoBase && r <= jamoLast
}

func appendKey(dst []rune, j rune) []rune {
	if j >= jamoBase && j <= jamoLast {
		if c := compounds[j-jamoBase]; c[0] != 0 {
			return append(dst, c[0], c[1])
		}
		return append(dst, j)
	}
	return dst
}

// Keys appends to dst the jamo keys r is typed with, in order: a
// syllable's initial, vowel and final, a compound vowel or final as its
// two, a lone jamo itself; and nothing for a rune that is not Hangul.
//
//	Keys(nil, '셋') // ㅅ ㅔ ㅅ
//	Keys(nil, '왜') // ㅇ ㅗ ㅐ
func Keys(dst []rune, r rune) []rune {
	switch {
	case r >= syllableBase && r <= syllableLast:
		i := int(r - syllableBase)
		dst = appendKey(dst, choRunes[i/(jungCount*jongCount)])
		dst = appendKey(dst, jungRunes[i/jongCount%jungCount])
		dst = appendKey(dst, jongRunes[i%jongCount])
	case r >= jamoBase && r <= jamoLast:
		dst = appendKey(dst, r)
	}
	return dst
}

// Initial is a syllable's initial consonant, 0 for any other rune.
func Initial(r rune) rune {
	if r < syllableBase || r > syllableLast {
		return 0
	}
	return choRunes[int(r-syllableBase)/(jungCount*jongCount)]
}

// Match reports how many runes of s, from s[i], the query's rune q takes
// by its keys, 0 for none: a search calls it where q is not s[i] itself.
//
// For the query's last rune, which may still be being typed, last is its
// Keys: it takes the syllable at s[i] when its keys begin that syllable's,
// and the next syllable too when they reach into it, "셋" taking "세션"'s
// two. For any rune before it, last is nil: a lone consonant takes a
// syllable it is the initial of.
func Match(s []rune, i int, q rune, last []rune) int {
	if last == nil {
		if q >= 'ㄱ' && q <= 'ㅎ' && Initial(s[i]) == q {
			return 1
		}
		return 0
	}
	if len(last) == 0 {
		return 0
	}
	var buf [10]rune // a syllable is at most 5 keys, and the next too
	have := Keys(buf[:0], s[i])
	n := len(have)
	if n == 0 {
		return 0
	}
	if i+1 < len(s) {
		have = Keys(have, s[i+1])
	}
	if len(last) > len(have) || !slices.Equal(last, have[:len(last)]) {
		return 0
	}
	if len(last) > n {
		return 2
	}
	return 1
}

// Qwerty is s with its Hangul read as the keys that typed it on the 2-set
// Korean layout, as a query typed with the input method left on Korean
// was meant in English, and whether s had any Hangul.
//
//	Qwerty("ㄴㄷㅅ샤") // "setti", true
func Qwerty(s string) (string, bool) {
	firstNonASCII := -1
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			firstNonASCII = i
			break
		}
	}
	if firstNonASCII < 0 {
		return s, false
	}

	firstHangul := -1
	hadInvalid := false
	for i, r := range s[firstNonASCII:] {
		if IsHangul(r) {
			firstHangul = firstNonASCII + i
			break
		}
		if r == utf8.RuneError {
			hadInvalid = true
		}
	}
	if firstHangul < 0 && !hadInvalid {
		return s, false
	}

	var b strings.Builder
	b.Grow(len(s))
	start := firstNonASCII
	if firstHangul >= 0 && !hadInvalid {
		start = firstHangul
	}
	b.WriteString(s[:start])

	var kbuf [5]rune
	hangul := false
	for _, r := range s[start:] {
		ks := Keys(kbuf[:0], r)
		if len(ks) == 0 {
			b.WriteRune(r)
			continue
		}
		hangul = true
		for _, k := range ks {
			if k >= jamoBase && k <= jamoLast {
				if l := qwertyKeys[k-jamoBase]; l != 0 {
					b.WriteByte(l)
				}
			}
		}
	}
	return b.String(), hangul
}
