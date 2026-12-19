package i18n

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
)

const josaTrailingPunct = " \t\n\"')]}>»”’」』》〉"

// oracleJosa independently computes the expected Korean particle selection.
func oracleJosa(word, withFinal, without string) string {
	trimmed := strings.TrimRight(word, josaTrailingPunct)
	r, _ := utf8.DecodeLastRuneInString(trimmed)
	var final int
	var ok bool
	switch {
	case r >= 0xAC00 && r <= 0xD7A3:
		final = int(r-0xAC00) % 28
		ok = true
	case r >= '0' && r <= '9':
		final = oracleNumberFinal(trimmed)
		ok = true
	}
	if !ok || final == 0 {
		return without
	}
	if final == 8 && strings.HasPrefix(withFinal, "으로") {
		return without
	}
	return withFinal
}

func oracleNumberFinal(word string) int {
	// Korean digit finals: 0 영(21), 1 일(8), 2 이(0), 3 삼(16), 4 사(0),
	// 5 오(0), 6 육(1), 7 칠(8), 8 팔(8), 9 구(0).
	digits := [10]int{21, 8, 0, 16, 0, 0, 1, 8, 8, 0}
	zeros := 0
	for i := len(word) - 1; i >= 0; i-- {
		c := word[i]
		if c == ',' {
			continue
		}
		if c == '0' {
			zeros++
			continue
		}
		if c >= '1' && c <= '9' {
			switch {
			case zeros == 0:
				return digits[int(c-'0')]
			case zeros == 1:
				return 17 // 십 (ㅂ)
			case zeros == 2:
				return 1 // 백 (ㄱ)
			case zeros == 3:
				return 4 // 천 (ㄴ)
			case zeros < 8:
				return 4 // 만 (ㄴ)
			case zeros < 12:
				return 1 // 억 (ㄱ)
			case zeros < 16:
				return 0 // 조
			default:
				return 21 // 경 (ㅇ)
			}
		}
		break
	}
	if zeros > 0 {
		return 21 // 영 (ㅇ)
	}
	return 0
}

type josaPair struct {
	withFinal string
	without   string
}

var commonJosaPairs = []josaPair{
	{"을", "를"},
	{"이", "가"},
	{"은", "는"},
	{"과", "와"},
	{"으로", "로"},
	{"으로서", "로서"},
	{"으로써", "로써"},
}

func drawJosaStem(t *homun.T) (stem, kind string) {
	t.Choose("stem_kind",
		homun.Case("hangul_vowel", func(t *homun.T) {
			prefix := t.Draw("prefix_v", gen.OneOf("", "새 ", "abc", "파일-"))
			cho := t.Draw("cho_v", gen.IntRange(0, 18))
			jung := t.Draw("jung_v", gen.IntRange(0, 20))
			stem = prefix + string(rune(0xAC00+(cho*21+jung)*28))
			kind = "hangul_vowel"
		}),
		homun.Case("hangul_rieul", func(t *homun.T) {
			prefix := t.Draw("prefix_r", gen.OneOf("", "새 ", "abc", "파일-"))
			cho := t.Draw("cho_r", gen.IntRange(0, 18))
			jung := t.Draw("jung_r", gen.IntRange(0, 20))
			stem = prefix + string(rune(0xAC00+(cho*21+jung)*28+8))
			kind = "hangul_rieul"
		}),
		homun.Case("hangul_any", func(t *homun.T) {
			prefix := t.Draw("prefix", gen.OneOf("", "새 ", "abc", "파일-"))
			cho := t.Draw("cho", gen.IntRange(0, 18))
			jung := t.Draw("jung", gen.IntRange(0, 20))
			jong := t.Draw("jong", gen.IntRange(0, 27))
			stem = prefix + string(rune(0xAC00+(cho*21+jung)*28+jong))
			switch jong {
			case 0:
				kind = "hangul_vowel"
			case 8:
				kind = "hangul_rieul"
			default:
				kind = "hangul_consonant"
			}
		}),
		homun.Case("digit_unit", func(t *homun.T) {
			prefix := t.Draw("num_prefix", gen.OneOf("", "v2.", "item ", "#"))
			lead := t.Draw("lead_digit", gen.IntRange(1, 9))
			zeros := t.Draw("zeros", gen.IntRange(0, 18))
			useCommas := t.Draw("commas", gen.Bool())
			num := string(rune('0'+lead)) + strings.Repeat("0", zeros)
			if useCommas && len(num) > 3 {
				var b strings.Builder
				for i := 0; i < len(num); i++ {
					if i > 0 && (len(num)-i)%3 == 0 {
						b.WriteByte(',')
					}
					b.WriteByte(num[i])
				}
				num = b.String()
			}
			stem = prefix + num
			kind = "digit"
		}),
		homun.Case("zeros_only", func(t *homun.T) {
			prefix := t.Draw("zero_prefix", gen.OneOf("", "v2.", "0x"))
			n := t.Draw("zero_count", gen.IntRange(1, 5))
			stem = prefix + strings.Repeat("0", n)
			kind = "digit"
		}),
		homun.Case("ascii_emoji", func(t *homun.T) {
			stem = t.Draw("raw_stem", gen.OneOf("", "file", "PDF", "app.go", "🚀", "🍎", "日本語", "a+b", "(test)", "1,000,"))
			kind = "non_hangul"
		}),
		homun.Case("arbitrary_utf8", func(t *homun.T) {
			raw := t.Draw("utf8_bytes", gen.Bytes(0, 24))
			stem = string(raw)
			kind = "other"
		}),
	)
	return stem, kind
}

func checkJosaProperty(t *homun.T) {
	stem, kind := drawJosaStem(t)
	trailing := t.Draw("trailing", gen.StringFrom(josaTrailingPunct, 0, 4))
	pair := t.Draw("pair", gen.ElementOf(commonJosaPairs))
	useCustom := t.Draw("use_custom_pair", gen.Chance(1, 5))
	if useCustom {
		pair.withFinal = t.Draw("custom_with", gen.StringUTF8(1, 6))
		pair.without = t.Draw("custom_without", gen.StringUTF8(1, 6))
	}

	t.CoverOneOf("stem", 5, kind, "hangul_vowel", "hangul_rieul", "hangul_consonant", "digit", "non_hangul", "other")
	t.CoverBool("euro_pair", 10, 20, strings.HasPrefix(pair.withFinal, "으로"))

	got := Josa(stem, pair.withFinal, pair.without)
	want := oracleJosa(stem, pair.withFinal, pair.without)
	if got != want {
		t.FailureID("i18n:josa_mismatch")
		t.Fatalf("Josa(%q, %q, %q) = %q, want %q", stem, pair.withFinal, pair.without, got, want)
	}
	if got != pair.withFinal && got != pair.without {
		t.FailureID("i18n:josa_unknown_output")
		t.Fatalf("Josa(%q, %q, %q) = %q not in pair", stem, pair.withFinal, pair.without, got)
	}

	// Appending closing punctuation/quotes/brackets/whitespace must not change selection.
	gotWithTrailing := Josa(stem+trailing, pair.withFinal, pair.without)
	if gotWithTrailing != got {
		t.FailureID("i18n:josa_trailing_punct")
		t.Fatalf("Josa(%q+%q) = %q != Josa(%q) = %q", stem, trailing, gotWithTrailing, stem, got)
	}
}

func TestJosaSelectionHomun(t *testing.T) {
	t.Parallel()
	homun.Check(t, checkJosaProperty, homun.WithPropID("i18n_josa_selection"), homun.WithStrictCoverage())
}

func FuzzJosaHomun(f *testing.F) {
	homun.Fuzz(f, checkJosaProperty, homun.WithPropID("i18n_josa_selection"))
}

func drawFormatAndArgs(t *homun.T) (format string, args []any, hasParticle bool, expectExactFmt bool) {
	mode := t.Draw("fmt_mode", gen.IntRange(0, 3))
	nArgs := t.Draw("n_args", gen.IntRange(0, 4))
	args = make([]any, nArgs)
	for i := range nArgs {
		t.Choose(fmt.Sprintf("arg_%d", i),
			homun.Case("str", func(t *homun.T) {
				args[i] = t.Draw("s", gen.OneOf("사과", "수박", "서울", "3", "10", "go", "🚀", "", "a(b)"))
			}),
			homun.Case("int", func(t *homun.T) { args[i] = t.Draw("n", gen.IntRange(-10000, 100000)) }),
			homun.Case("float", func(t *homun.T) { args[i] = t.Draw("f", gen.FloatRange(-100.0, 100.0)) }),
			homun.Case("bool", func(t *homun.T) { args[i] = t.Draw("b", gen.Bool()) }),
		)
	}

	switch mode {
	case 0:
		// Pure fmt directives (no particles): must match fmt.Sprintf exactly
		// when all directives stay within valid indexes and no extra args remain.
		nToks := t.Draw("n_toks", gen.IntRange(1, 5))
		var b strings.Builder
		expectExactFmt = true
		nextIdx := 1
		maxUsed := 0
		for range nToks {
			tok := t.Draw("tok", gen.OneOf("lit", "pct", "verb", "indexed", "width_star", "prec_star"))
			switch tok {
			case "lit":
				b.WriteString(t.Draw("lit", gen.OneOf("", " ", "항목 ", "x=", "!")))
			case "pct":
				b.WriteString("%%")
			case "verb":
				flag := t.Draw("flag", gen.OneOf("", "+", "-", "#", " ", "0"))
				width := t.Draw("width", gen.OneOf("", "0", "3", "10"))
				prec := t.Draw("prec", gen.OneOf("", ".", ".0", ".2"))
				verb := t.Draw("verb", gen.OneOf("v", "s", "d", "f", "q", "t", "x"))
				b.WriteString("%" + flag + width + prec + verb)
				if nextIdx > maxUsed {
					maxUsed = nextIdx
				}
				nextIdx++
			case "indexed":
				idx := t.Draw("idx", gen.IntRange(1, max(1, nArgs+1)))
				flag := t.Draw("iflag", gen.OneOf("", "-", "0"))
				width := t.Draw("iwidth", gen.OneOf("", "4"))
				prec := t.Draw("iprec", gen.OneOf("", ".2"))
				verb := t.Draw("iverb", gen.OneOf("v", "s", "d", "f"))
				fmt.Fprintf(&b, "%%%s%s%s[%d]%s", flag, width, prec, idx, verb)
				if idx > maxUsed {
					maxUsed = idx
				}
				nextIdx = idx + 1
			case "width_star":
				b.WriteString("%*v")
				if nextIdx+1 > maxUsed {
					maxUsed = nextIdx + 1
				}
				nextIdx += 2
			case "prec_star":
				b.WriteString("%.*v")
				if nextIdx+1 > maxUsed {
					maxUsed = nextIdx + 1
				}
				nextIdx += 2
			}
		}
		format = b.String()
		if maxUsed <= nArgs {
			args = args[:maxUsed]
		} else {
			expectExactFmt = false
		}
	case 1:
		// Verb directly followed by a particle pair (possibly indexed or missing arg).
		idx := t.Draw("p_idx", gen.IntRange(0, 3))
		verb := t.Draw("p_verb", gen.OneOf("%s", "%d", "%v", "%[1]s", "%[2]s", "%*s", "%[0]s", "%[+1]s", "%.[2]*s"))
		pair := t.Draw("p_pair", gen.ElementOf(commonJosaPairs))
		suffix := t.Draw("p_suffix", gen.OneOf("", " 삭제", " 옮김", " 선택"))
		_ = idx
		format = verb + "{" + pair.withFinal + "/" + pair.without + "}" + suffix
		hasParticle = true
	case 2:
		// Adversarial directive fragments.
		nToks := t.Draw("adv_toks", gen.IntRange(1, 5))
		var b strings.Builder
		for range nToks {
			b.WriteString(t.Draw("adv_part", gen.OneOf(
				"%", "%%", "%s", "%d", "%*", "%.*", "%.[1]*s", "%[1]*s",
				"%[+1]s", "%[-1]s", "%[0]s", "%[]s", "%[1", "%[99999999999999999999]s",
				"%1[2]d", "%[2]1[1]d", "%[1]s%s", "{을/를}", "{/}", "{a/b/c}", "{a b/c}",
				"{a{b}/c}", "{을/를", "가", "한글", "%한", "%10.2s", "%#x",
			)))
		}
		format = b.String()
	case 3:
		// Completely arbitrary UTF-8 format string.
		format = t.Draw("raw_fmt", gen.StringUTF8(0, 24))
	}
	return format, args, hasParticle, expectExactFmt
}

func checkSprintfKoreanProperty(t *homun.T) {
	format, args, hasParticle, expectExactFmt := drawFormatAndArgs(t)
	t.CoverBool("exact_fmt_parity", 10, 20, expectExactFmt)
	t.CoverBool("has_particle", 10, 20, hasParticle)

	got := sprintfKorean(format, args)

	if expectExactFmt && !strings.Contains(format, "{") {
		want := fmt.Sprintf(format, args...)
		if got != want {
			t.FailureID("i18n:sprintf_korean_fmt_mismatch")
			t.Fatalf("sprintfKorean(%q, %#v) = %q, fmt.Sprintf = %q", format, args, got, want)
		}
	}

	// Specifically check indexed and plain "%s{을/를}" / "%d{이/가}" style substitutions.
	if hasParticle && strings.HasPrefix(format, "%s{") && len(args) >= 1 {
		argText := fmt.Sprintf("%s", args[0])
		if wf, wo, pn, ok := particle(format[2:]); ok {
			want := argText + Josa(argText, wf, wo) + format[2+pn:]
			if got != want {
				t.FailureID("i18n:sprintf_korean_particle_mismatch")
				t.Fatalf("sprintfKorean(%q, %#v) = %q, want %q", format, args, got, want)
			}
		}
	}

	// Specifically verify sprintfKorean strips/omits EXTRA just like non-Korean format
	// and never falsely accepts %[+1] or %.[2]* (only when unescaped, i.e., not inside %%).
	if !hasParticle && !strings.Contains(format, "{") &&
		(strings.HasPrefix(format, "%[+1]") || strings.HasPrefix(format, "%.[2]*s")) {
		want := fmt.Sprintf(format, args...)
		if i := strings.LastIndex(want, "%!(EXTRA "); i >= 0 && strings.HasSuffix(want, ")") {
			want = want[:i]
		}
		if got != want {
			t.FailureID("i18n:sprintf_korean_bad_index_mismatch")
			t.Fatalf("sprintfKorean(%q, %#v) = %q, fmt.Sprintf(no EXTRA) = %q", format, args, got, want)
		}
	}
}

func TestSprintfKoreanDiffHomun(t *testing.T) {
	t.Parallel()
	homun.Check(t, checkSprintfKoreanProperty, homun.WithPropID("i18n_sprintf_korean"), homun.WithStrictCoverage())
}

func FuzzSprintfKoreanHomun(f *testing.F) {
	homun.Fuzz(f, checkSprintfKoreanProperty, homun.WithPropID("i18n_sprintf_korean"))
}

func TestSprintfKoreanEdgeCasesHomun(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		format string
		args   []any
	}{
		{"plus_index", "%[+1]s", []any{"사과"}},
		{"index_before_width", "%[1]4v%[3]v", []any{"사과", "사과", "사과"}},
		{"prec_indexed_star", "%.[2]*s", []any{"abcdef", 3}},
		{"prec_indexed_star_particle", "%.[2]*s{을/를}", []any{"사과나무", 2}},
		{"width_indexed_star", "%[2]*s", []any{"hi", 5}},
		{"double_index", "%[1]10[2]s", []any{"a", "b"}},
		{"missing_arg", "%s{을/를}", nil},
		{"extra_pct_verb", "%s%", []any{"가"}},
		{"negative_index", "%[-1]s", []any{"가"}},
		{"zero_index", "%[0]s", []any{"가"}},
		{"trailing_open_bracket", "%[1", []any{"가"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := sprintfKorean(tc.format, tc.args)
			if !strings.Contains(tc.format, "{") {
				want := fmt.Sprintf(tc.format, tc.args...)
				if got != want {
					t.Errorf("sprintfKorean(%q, %#v) = %q, fmt.Sprintf = %q", tc.format, tc.args, got, want)
				}
			}
		})
	}
}

func oraclePlural(tag string, n int) category {
	var u uint
	if n < 0 {
		u = uint(-(n + 1)) + 1
	} else {
		u = uint(n)
	}
	for _, f := range fallbacks(tag) {
		switch f {
		case "en", "de", "nl", "sv", "da", "nb", "no", "nn", "fi", "et", "el", "hu",
			"tr", "bg", "ka", "az", "ur", "sw", "mr", "ca", "gl":
			if u == 1 {
				return one
			}
			return other
		case "es", "it", "pt-pt":
			if u == 1 {
				return one
			}
			if u != 0 && u%1000000 == 0 {
				return many
			}
			return other
		case "fr", "pt":
			if u <= 1 {
				return one
			}
			if u%1000000 == 0 {
				return many
			}
			return other
		case "hi", "bn", "fa", "gu", "kn", "zu", "am":
			if u <= 1 {
				return one
			}
			return other
		case "ko", "ja", "zh", "vi", "th", "id", "ms", "lo", "my", "km":
			return other
		case "ru", "uk", "be":
			d, h := u%10, u%100
			if d == 1 && h != 11 {
				return one
			}
			if d >= 2 && d <= 4 && (h < 12 || h > 14) {
				return few
			}
			return many
		case "pl":
			d, h := u%10, u%100
			if u == 1 {
				return one
			}
			if d >= 2 && d <= 4 && (h < 12 || h > 14) {
				return few
			}
			return many
		case "cs", "sk":
			if u == 1 {
				return one
			}
			if u >= 2 && u <= 4 {
				return few
			}
			return other
		case "lt":
			d, h := u%10, u%100
			if d == 1 && (h < 11 || h > 19) {
				return one
			}
			if d >= 2 && (h < 11 || h > 19) {
				return few
			}
			return other
		case "lv":
			d, h := u%10, u%100
			if d == 0 || (h >= 11 && h <= 19) {
				return zero
			}
			if d == 1 && h != 11 {
				return one
			}
			return other
		case "ro":
			h := u % 100
			if u == 1 {
				return one
			}
			if u == 0 || (h >= 1 && h <= 19) {
				return few
			}
			return other
		case "hr", "sr", "bs":
			d, h := u%10, u%100
			if d == 1 && h != 11 {
				return one
			}
			if d >= 2 && d <= 4 && (h < 12 || h > 14) {
				return few
			}
			return other
		case "sl":
			h := u % 100
			switch h {
			case 1:
				return one
			case 2:
				return two
			case 3, 4:
				return few
			default:
				return other
			}
		case "ar":
			h := u % 100
			switch {
			case u == 0:
				return zero
			case u == 1:
				return one
			case u == 2:
				return two
			case h >= 3 && h <= 10:
				return few
			case h >= 11:
				return many
			default:
				return other
			}
		case "he", "iw":
			switch u {
			case 1:
				return one
			case 2:
				return two
			default:
				return other
			}
		case "ga":
			switch {
			case u == 1:
				return one
			case u == 2:
				return two
			case u >= 3 && u <= 6:
				return few
			case u >= 7 && u <= 10:
				return many
			default:
				return other
			}
		case "cy":
			switch u {
			case 0:
				return zero
			case 1:
				return one
			case 2:
				return two
			case 3:
				return few
			case 6:
				return many
			default:
				return other
			}
		}
	}
	return other
}

func TestPluralCategoriesHomun(t *testing.T) {
	t.Parallel()
	allTags := make([]string, 0, len(pluralRules)+6)
	for tag := range pluralRules {
		allTags = append(allTags, tag)
	}
	slices.Sort(allTags)
	allTags = append(allTags, "pt-BR", "pt-PT", "zh-Hant-TW", "en-US", "xx-YY", "")
	edgeInts := []int{
		math.MinInt, math.MinInt + 1, -1000000, -11, -2, -1,
		0, 1, 2, 3, 4, 5, 6, 7, 10, 11, 12, 14, 15, 19, 20, 21, 22, 25,
		100, 101, 102, 103, 110, 111, 112, 114, 119, 121, 1000000, 2000000, math.MaxInt,
	}

	homun.Check(t, func(t *homun.T) {
		var tag string
		if t.Draw("bias_zero_two", gen.Chance(1, 4)) {
			tag = t.Draw("zt_tag", gen.OneOf("ar", "lv", "cy", "sl", "he", "ga"))
		} else {
			tag = t.Draw("tag", gen.ElementOf(allTags))
		}
		var n int
		if t.Draw("use_edge", gen.Bool()) {
			n = t.Draw("edge_n", gen.ElementOf(edgeInts))
		} else if t.Draw("small_n", gen.Bool()) {
			n = t.Draw("tiny_n", gen.IntRange(0, 2))
		} else {
			n = t.Draw("rand_n", gen.IntRange(-200, 200))
		}
		got := pluralOf(tag, n)
		want := oraclePlural(tag, n)
		t.CoverOneOf("cat", 3, got, other, zero, one, two, few, many)
		if got != want {
			t.FailureID("i18n:plural_mismatch")
			t.Fatalf("pluralOf(%q, %d) = %d, want %d", tag, n, got, want)
		}

		// Normalization invariance (case, underscore, encoding/modifier).
		variant := strings.ToUpper(strings.ReplaceAll(tag, "-", "_"))
		if tag != "" {
			variant += ".UTF-8@mod"
		}
		if got2 := pluralOf(variant, n); got2 != got {
			t.FailureID("i18n:plural_norm_mismatch")
			t.Fatalf("pluralOf(%q, %d) = %d != pluralOf(%q, %d) = %d", variant, n, got2, tag, n, got)
		}

		// Sign symmetry (excluding math.MinInt whose negation wraps).
		if n != math.MinInt {
			if gotNeg := pluralOf(tag, -n); gotNeg != got {
				t.FailureID("i18n:plural_sign_asymmetry")
				t.Fatalf("pluralOf(%q, %d) = %d != pluralOf(%q, %d) = %d", tag, -n, gotNeg, tag, n, got)
			}
		}
	}, homun.WithChecks(400), homun.WithStrictCoverage())
}

func TestCatalogAndFallbackHomun(t *testing.T) {
	t.Parallel()
	homun.Check(t, func(t *homun.T) {
		langTag := t.Draw("lang", gen.OneOf("ko", "pt", "pt-BR", "zh", "zh-Hant", "zh-Hant-TW", "ar", "he", "en-US", "az-Arab", "ar-Latn"))
		key := t.Draw("key", gen.OneOf("Hello", "Open", "Delete %s?", "100%", "Save <ok> & close", "키", "a\nb"))
		ctx := t.Draw("ctx", gen.OneOf("", "verb", "noun", "status"))
		baseVal := t.Draw("base_val", gen.OneOf("", "base-tr", "기본", "100% ok"))
		ctxVal := t.Draw("ctx_val", gen.OneOf("", "ctx-tr", "문맥"))
		subVal := t.Draw("sub_val", gen.OneOf("", "sub-tr", "하위"))

		t.CoverBool("has_ctx", 20, 20, ctx != "")
		t.CoverBool("has_sub_val", 20, 20, subVal != "")

		// 1. JSON Parse round-trip invariance.
		orig := &Catalog{
			Lang: langTag,
			Messages: map[string]string{
				key: baseVal,
			},
			Plurals: map[string]Forms{
				"%d item": {
					Zero:  t.Draw("f_zero", gen.OneOf("", "z")),
					One:   t.Draw("f_one", gen.OneOf("", "1")),
					Two:   t.Draw("f_two", gen.OneOf("", "2")),
					Few:   t.Draw("f_few", gen.OneOf("", "f")),
					Many:  t.Draw("f_many", gen.OneOf("", "m")),
					Other: t.Draw("f_other", gen.OneOf("", "%d items")),
				},
			},
		}
		if ctx != "" {
			orig.Messages[contextKey(key, ctx)] = ctxVal
		}
		encoded, err := json.Marshal(orig)
		if err != nil {
			t.Fatalf("marshal failed: %v", err)
		}
		parsed, err := Parse(encoded)
		if err != nil {
			t.FailureID("i18n:catalog_parse_failed")
			t.Fatalf("Parse failed: %v", err)
		}
		if parsed.Lang != orig.Lang || len(parsed.Messages) != len(orig.Messages) || parsed.Messages[key] != baseVal {
			t.FailureID("i18n:catalog_roundtrip_mismatch")
			t.Fatalf("round-trip mismatch: got %+v, want %+v", parsed, orig)
		}
		if parsed.Plurals["%d item"] != orig.Plurals["%d item"] {
			t.FailureID("i18n:catalog_plural_roundtrip_mismatch")
			t.Fatalf("plural round-trip mismatch: got %+v, want %+v", parsed.Plurals, orig.Plurals)
		}

		// 2. Fallback order, override, and mutation isolation.
		baseTag := base(langTag)
		cBase := &Catalog{Lang: baseTag, Messages: map[string]string{}}
		if baseVal != "" {
			cBase.Messages[key] = baseVal
		}
		cFull := &Catalog{Lang: langTag, Messages: map[string]string{}}
		if subVal != "" {
			cFull.Messages[key] = subVal
		}
		if ctx != "" && ctxVal != "" {
			cFull.Messages[contextKey(key, ctx)] = ctxVal
		}
		langState := ggui.State(langTag)
		loc := New(langState, cBase, cFull)
		// Mutating original catalogs after New must not change Localizer output.
		cBase.Messages[key] = "MUTATED"
		cFull.Messages[key] = "MUTATED"
		if ctx != "" {
			cFull.Messages[contextKey(key, ctx)] = "MUTATED"
		}

		msg := T(key)
		if ctx != "" {
			msg = msg.Context(ctx)
		}
		got := loc.message(msg)
		if got == "MUTATED" {
			t.FailureID("i18n:catalog_mutation_leak")
			t.Fatalf("Localizer leaked post-New catalog mutation for %q", key)
		}

		// Determine expected fallback value.
		want := key
		if ctx != "" && ctxVal != "" {
			want = ctxVal
		} else if subVal != "" {
			want = subVal
		} else if baseVal != "" {
			want = baseVal
		}
		if got != want {
			t.FailureID("i18n:fallback_mismatch")
			t.Fatalf("loc(%q).message(%q, ctx=%q) = %q, want %q", langTag, key, ctx, got, want)
		}

		// Normalization variant resolves identically.
		altTag := strings.ToUpper(strings.ReplaceAll(langTag, "-", "_")) + ".UTF-8@test"
		reactive.Set(langState, altTag)
		if gotAlt := loc.message(msg); gotAlt != got {
			t.FailureID("i18n:lang_variant_mismatch")
			t.Fatalf("variant %q gave %q, %q gave %q", altTag, gotAlt, langTag, got)
		}

		// 3. Match & Direction invariants.
		supported := []string{"en", "ko", "pt", "pt-BR", "ar"}
		matched := Match(supported, []string{altTag, "fr"})
		if !slices.Contains(supported, matched) {
			t.FailureID("i18n:match_not_supported")
			t.Fatalf("Match returned %q not in %v", matched, supported)
		}
		dir := Direction(langTag)
		switch langTag {
		case "ar", "he", "az-Arab":
			if dir != ggui.DirRTL {
				t.FailureID("i18n:direction_wrong")
				t.Fatalf("Direction(%q) = %v, want DirRTL", langTag, dir)
			}
		case "ar-Latn", "en-US", "ko", "pt", "pt-BR", "zh", "zh-Hant", "zh-Hant-TW":
			if dir != ggui.DirLTR {
				t.FailureID("i18n:direction_wrong")
				t.Fatalf("Direction(%q) = %v, want DirLTR", langTag, dir)
			}
		}

		// 4. Built-in formatters must never panic on extreme values.
		locZero := New(ggui.State(langTag))
		n64 := t.Draw("n64", gen.OneOf(int64(math.MinInt64), -1000, -999, -1, 0, 1, 999, 1000, 999500, 999999999, math.MaxInt64))
		_ = locZero.message(Bytes(n64))
		_ = locZero.message(Number(n64))
		f64 := t.Draw("f64", gen.Float64(gen.WithSpecialFloats()))
		_ = locZero.message(Number(f64))
		style := DateStyle(t.Draw("style", gen.IntRange(0, 4)))
		ts := time.Unix(t.Draw("unix", gen.IntRange[int64](-1_000_000_000, 2_000_000_000)), 0).UTC()
		_ = locZero.message(Date(ts, style))
		_ = locZero.since(langTag, ts, false)
	}, homun.WithStrictCoverage())
}
