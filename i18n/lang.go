package i18n

import (
	"strings"

	"github.com/ironpark/ggui"
)

// normalize returns tag lowercased with "-" between its subtags and any
// encoding or modifier dropped: "pt_BR.UTF-8" is "pt-br".
func normalize(tag string) string {
	if i := strings.IndexAny(tag, ".@"); i >= 0 {
		tag = tag[:i]
	}
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(tag), "_", "-"))
}

// base returns the language subtag of tag, normalized: "pt" of "pt_BR" or "PT-br".
func base(tag string) string {
	return baseNormalized(normalize(tag))
}

func baseNormalized(tag string) string {
	if before, _, ok := strings.Cut(tag, "-"); ok {
		return before
	}
	return tag
}

// fallbacks returns the tags a lookup for tag tries, most specific first:
// "zh-hant-tw", "zh-hant", "zh". It is empty for the empty tag.
func fallbacks(tag string) []string {
	tag = normalize(tag)
	var out []string
	for tag != "" {
		out = append(out, tag)
		i := strings.LastIndexByte(tag, '-')
		if i < 0 {
			break
		}
		tag = tag[:i]
	}
	return out
}

// Match returns the tag of supported that best serves a user who prefers
// the languages of preferred, most preferred first: for the first
// preference any supported tag serves, the supported tag equal to it, else
// one equal to it with subtags dropped ("pt" for "pt-BR"), else one of the
// same language ("en-US" for "en-GB"). It returns the first supported tag
// when no preference is served, and "" when supported is empty. Tags
// compare without regard to case or to "_" and "-".
//
//	lang := ggui.State(i18n.Match([]string{"en", "ko", "ja"}, runtime.SystemLanguages()))
func Match(supported, preferred []string) string {
	if len(supported) == 0 {
		return ""
	}
	norm := make([]string, len(supported))
	for i, s := range supported {
		norm[i] = normalize(s)
	}
	for _, p := range preferred {
		if tag, ok := matchPreferred(supported, norm, p); ok {
			return tag
		}
	}
	return supported[0]
}

// matchPreferred returns the supported tag serving the preference p: the
// supported tag equal to it, else one equal to it with subtags dropped,
// else one of the same language.
func matchPreferred(supported, norm []string, p string) (string, bool) {
	for _, f := range fallbacks(p) {
		for i, s := range norm {
			if s == f {
				return supported[i], true
			}
		}
	}
	if b := base(normalize(p)); b != "" {
		for i, s := range norm {
			if base(s) == b {
				return supported[i], true
			}
		}
	}
	return "", false
}

// rtl lists the languages written right to left.
var rtl = map[string]bool{
	"ar": true, "arc": true, "ckb": true, "dv": true, "fa": true, "he": true,
	"iw": true, "ji": true, "ks": true, "ps": true, "sd": true,
	"syr": true, "ug": true, "ur": true, "yi": true,
}

// Direction returns the direction text in the language tag reads in:
// DirRTL for Arabic, Hebrew, Persian, Urdu and the other languages written
// right to left, or for a tag naming a right-to-left script ("az-Arab"),
// and DirLTR for the rest, the empty tag included. Provide and Set set
// it for the language they follow.
func Direction(tag string) ggui.TextDirection {
	return directionNormalized(normalize(tag))
}

func directionNormalized(t string) ggui.TextDirection {
	rest := t
	first := true
	for rest != "" {
		sub, tail, ok := strings.Cut(rest, "-")
		if !first {
			switch sub {
			case "arab", "hebr", "thaa", "syrc", "nkoo", "adlm", "rohg", "mand", "samr":
				return ggui.DirRTL
			case "latn", "cyrl", "deva", "hans", "hant":
				return ggui.DirLTR
			}
		}
		first = false
		if !ok {
			break
		}
		rest = tail
	}
	if rtl[baseNormalized(t)] {
		return ggui.DirRTL
	}
	return ggui.DirLTR
}
