package i18n

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
)

func drawVerbFormat(t *homun.T) (format string, simpleValid bool, expectedArgs int) {
	mode := t.Draw("mode", gen.IntRange(0, 3))
	switch mode {
	case 0:
		// Well-formed fmt directives, with optional %% and Korean particles.
		nToks := t.Draw("n_toks", gen.IntRange(0, 5))
		var b strings.Builder
		simpleValid = true
		next := 1
		for range nToks {
			tok := t.Draw("tok", gen.OneOf("lit", "pct", "verb", "indexed", "star_w", "star_p", "particle"))
			switch tok {
			case "lit":
				b.WriteString(t.Draw("lit", gen.OneOf("", " ", "item ", "총 ", ":")))
			case "pct":
				b.WriteString("%%")
			case "verb":
				flag := t.Draw("flag", gen.OneOf("", "+", "-", "#", " ", "0"))
				width := t.Draw("width", gen.OneOf("", "2", "10"))
				prec := t.Draw("prec", gen.OneOf("", ".2"))
				v := t.Draw("v", gen.OneOf("s", "d", "f", "v", "q", "x", "t"))
				b.WriteString("%" + flag + width + prec + v)
				if next > expectedArgs {
					expectedArgs = next
				}
				next++
			case "indexed":
				idx := t.Draw("idx", gen.IntRange(1, 5))
				pos := t.Draw("ipos", gen.OneOf("before", "after"))
				v := t.Draw("iv", gen.OneOf("s", "d", "f", "v"))
				if pos == "before" {
					fmt.Fprintf(&b, "%%[%d]%s", idx, v)
				} else {
					fmt.Fprintf(&b, "%%4.2[%d]%s", idx, v)
				}
				if idx > expectedArgs {
					expectedArgs = idx
				}
				next = idx + 1
			case "star_w":
				b.WriteString("%*v")
				if next+1 > expectedArgs {
					expectedArgs = next + 1
				}
				next += 2
			case "star_p":
				b.WriteString("%.*v")
				if next+1 > expectedArgs {
					expectedArgs = next + 1
				}
				next += 2
			case "particle":
				b.WriteString("%s{을/를}")
				if next > expectedArgs {
					expectedArgs = next
				}
				next++
			}
		}
		format = b.String()
	case 1:
		// Reordered valid explicit-index directives.
		n := t.Draw("n_perm", gen.IntRange(1, 4))
		idxs := make([]int, n)
		for i := range n {
			idxs[i] = i + 1
		}
		perm := t.Draw("perm", gen.Permutation(idxs))
		var b strings.Builder
		for i, idx := range perm {
			if i > 0 {
				b.WriteByte(' ')
			}
			fmt.Fprintf(&b, "%%[%d]v", idx)
		}
		format = b.String()
		simpleValid = true
		expectedArgs = n
	case 2:
		// Malformed / adversarial verb fragments.
		nToks := t.Draw("adv_n", gen.IntRange(1, 4))
		var b strings.Builder
		for range nToks {
			b.WriteString(t.Draw("adv", gen.OneOf(
				"%", "%%", "%s", "%d", "%*", "%.*", "%[2]10.*d", "%[2].*[1]d",
				"%[1]5[2]d", "%[0]s", "%[-1]s", "%[+1]s", "%[]s", "%[1",
				"%[99999999999999999999]s", "%[]*d", "%한", "%s{을/를}",
				"%[2]s{으로/로}", "%2.s", "%-5[2]d", "%[2]*[1]d",
			)))
		}
		format = b.String()
	case 3:
		format = t.Draw("raw", gen.StringUTF8(0, 24))
	}
	return format, simpleValid, expectedArgs
}

func checkParseVerbsProperty(t *homun.T) {
	format, simpleValid, expectedArgs := drawVerbFormat(t)
	vs := ParseVerbs(format)

	t.CoverBool("simple_valid", 10, 10, simpleValid)
	t.CoverBool("has_verbs", 10, 5, len(vs) > 0)

	// Algebraic invariants on sameVerbs.
	if !sameVerbs(vs, vs, false) || !sameVerbs(vs, vs, true) {
		t.FailureID("cmd_i18n:same_verbs_not_reflexive")
		t.Fatalf("sameVerbs not reflexive for %q: %+v", format, vs)
	}
	alt := ParseVerbs(t.Draw("alt_fmt", gen.OneOf("", "%s", "%d", "%[2]s %[1]d", "%%")))
	if sameVerbs(vs, alt, false) != sameVerbs(alt, vs, false) {
		t.FailureID("cmd_i18n:same_verbs_not_symmetric")
		t.Fatalf("sameVerbs asymmetry between %q and %+v", format, alt)
	}
	if sameVerbs(vs, alt, false) && !sameVerbs(vs, alt, true) {
		t.FailureID("cmd_i18n:same_verbs_subset_broken")
		t.Fatalf("sameVerbs equal but not subset for %q", format)
	}

	// Escaped %% prefix must not change parsed verbs (suffix %% can merge into a trailing incomplete directive like "%*" or "%[1").
	if got := ParseVerbs("%%" + format); !slices.Equal(got, vs) {
		t.FailureID("cmd_i18n:pct_escape_drift")
		t.Fatalf("prefixing with %%%% changed verbs for %q: %+v vs %+v", format, got, vs)
	}
	if simpleValid {
		if got := ParseVerbs(format + "%%"); !slices.Equal(got, vs) {
			t.FailureID("cmd_i18n:pct_escape_drift_suffix")
			t.Fatalf("suffixing with %%%% changed verbs for %q: %+v vs %+v", format, got, vs)
		}
	}

	// Cross-check malformed-looking formats: if ParseVerbs emits no '!' verb
	// and has no '{', fmt.Sprintf with enough args must not report BADINDEX/BADVERB.
	if !simpleValid && !strings.Contains(format, "{") && !slices.ContainsFunc(vs, func(v Verb) bool { return v.Verb == '!' }) {
		maxArg := 0
		for _, v := range vs {
			maxArg = max(maxArg, v.Arg)
		}
		if maxArg <= 16 {
			args := make([]any, maxArg)
			for i := range args {
				args[i] = 1
			}
			rendered := fmt.Sprintf(format, args...)
			if strings.Contains(rendered, "BADINDEX") || strings.Contains(rendered, "BADVERB") {
				t.FailureID("cmd_i18n:verbs_missed_bad_fmt")
				t.Fatalf("ParseVerbs(%q) accepted invalid fmt directive (%+v), fmt.Sprintf=%q", format, vs, rendered)
			}
		}
	}

	// For well-formed directives without particles, verify against Go's fmt.Sprintf.
	if simpleValid && !strings.Contains(format, "{") {
		gotMax := 0
		for _, v := range vs {
			if v.Verb == '!' {
				t.FailureID("cmd_i18n:valid_fmt_badverb")
				t.Fatalf("ParseVerbs(%q) produced '!' verb: %+v", format, vs)
			}
			gotMax = max(gotMax, v.Arg)
		}
		if gotMax != expectedArgs {
			t.FailureID("cmd_i18n:arg_count_mismatch")
			t.Fatalf("ParseVerbs(%q) maxArg=%d, want %d (%+v)", format, gotMax, expectedArgs, vs)
		}
		// Supply exact count of dummy args and ensure fmt.Sprintf reports no MISSING/EXTRA/BADINDEX/BADVERB.
		args := make([]any, expectedArgs)
		for i := range args {
			args[i] = 1
		}
		rendered := fmt.Sprintf(format, args...)
		if strings.Contains(rendered, "%!(") {
			// Skip random %[2]s where %[1]s wasn't consumed (fmt prints no error) or mismatched verb type (%s with int).
			if strings.Contains(rendered, "BADINDEX") || strings.Contains(rendered, "MISSING") || strings.Contains(rendered, "EXTRA") {
				t.FailureID("cmd_i18n:fmt_oracle_mismatch")
				t.Fatalf("fmt.Sprintf(%q, %d args) = %q, verbs=%+v", format, expectedArgs, rendered, vs)
			}
		}
	}

	// Korean particle suffix immediately after a plain verb must not alter parsed verbs.
	pBase := t.Draw("p_base", gen.OneOf("%s", "%d", "%[1]s", "%[2]d", "%v"))
	if !slices.Equal(ParseVerbs(pBase+"{을/를}"), ParseVerbs(pBase)) {
		t.FailureID("cmd_i18n:particle_altered_verbs")
		t.Fatalf("particle altered verbs for %q", pBase)
	}
}

func TestParseVerbsDiffHomun(t *testing.T) {
	t.Parallel()
	homun.Check(t, checkParseVerbsProperty, homun.WithPropID("cmd_i18n_parse_verbs"), homun.WithStrictCoverage())
}

func FuzzParseVerbsHomun(f *testing.F) {
	homun.Fuzz(f, checkParseVerbsProperty, homun.WithPropID("cmd_i18n_parse_verbs"))
}

func TestParseVerbsRegressionHomun(t *testing.T) {
	t.Parallel()
	// Regression cases mined by TestParseVerbsDiffHomun:
	//   %[2]10.*d   -> v1:01f190c5:4:99e6376d1b97f328:02000600
	//   %[2].*[1]d  -> v1:01f190c5:4:99e6376d1b97f328:02000700
	for _, format := range []string{"%[2]10.*d", "%[2].*[1]d", "%[1]4v", "%[2].*d", "%[1]5[2]d", "%[+1]s"} {
		t.Run(format, func(t *testing.T) {
			t.Parallel()
			vs := ParseVerbs(format)
			if !slices.ContainsFunc(vs, func(v Verb) bool { return v.Verb == '!' }) {
				t.Fatalf("ParseVerbs(%q) = %+v, expected '!' invalid verb", format, vs)
			}
		})
	}
}

func TestParseVerbsPermutationHomun(t *testing.T) {
	t.Parallel()
	homun.Check(t, func(t *homun.T) {
		verbs := []rune{'s', 'd', 'f', 'v'}
		n := t.Draw("n", gen.IntRange(1, 4))
		picked := make([]rune, n)
		idxs := make([]int, n)
		var orig strings.Builder
		for i := range n {
			picked[i] = t.Draw(fmt.Sprintf("v_%d", i), gen.ElementOf(verbs))
			idxs[i] = i + 1
			if i > 0 {
				orig.WriteByte(' ')
			}
			fmt.Fprintf(&orig, "%%%c", picked[i])
		}
		perm := t.Draw("perm", gen.Permutation(idxs))
		var reordered strings.Builder
		for i, idx := range perm {
			if i > 0 {
				reordered.WriteByte(' ')
			}
			fmt.Fprintf(&reordered, "%%[%d]%c", idx, picked[idx-1])
			if picked[idx-1] == 's' {
				reordered.WriteString("{을/를}")
			}
		}
		if !sameVerbs(ParseVerbs(orig.String()), ParseVerbs(reordered.String()), false) {
			t.FailureID("cmd_i18n:perm_mismatch")
			t.Fatalf("%q vs %q should match verbs", orig.String(), reordered.String())
		}
	}, homun.WithChecks(200))
}

func drawJSONKey(t *homun.T, name string) string {
	return t.Draw(name, gen.OneOf(
		"Hello", "Open [verb]", "Delete %s?", "Save <ok> & \"now\"",
		"a\\nb", "한글 키", "100% done", "line1\nline2",
	))
}

func drawJSONVal(t *homun.T, name string) string {
	return t.Draw(name, gen.OneOf(
		"", "안녕", "%s{을/를} 삭제", "<tag>&\"q\"", "line1\nline2", "100%", "ok",
	))
}

func checkCatalogJSONMergeProperty(t *homun.T) {
	lang := t.Draw("lang", gen.OneOf("ko", "ja", "pt-BR", "ar"))
	nMsg := t.Draw("n_msg", gen.IntRange(0, 4))
	msgs := make(map[string]string, nMsg)
	srcMsgs := make(map[string]*Message, nMsg)
	for i := range nMsg {
		k := drawJSONKey(t, fmt.Sprintf("mk_%d", i))
		v := drawJSONVal(t, fmt.Sprintf("mv_%d", i))
		msgs[k] = v
		srcMsgs[k] = &Message{Key: k, Source: k, Uses: []token.Position{{Filename: "a.go", Line: i + 1}}}
	}
	nPl := t.Draw("n_pl", gen.IntRange(0, 2))
	plurals := make(map[string]Forms, nPl)
	srcPlurals := make(map[string]*Message, nPl)
	for i := range nPl {
		k := t.Draw(fmt.Sprintf("pk_%d", i), gen.OneOf("%d file", "%d item", "%d개"))
		f := Forms{}
		for _, fn := range FormNames {
			if t.Draw(fmt.Sprintf("pf_%d_%s", i, fn), gen.Bool()) {
				f[fn] = t.Draw(fmt.Sprintf("pv_%d_%s", i, fn), gen.OneOf("", "%d개", "%d item", "%d items", "하나"))
			}
		}
		plurals[k] = f
		srcPlurals[k] = &Message{Key: k, Source: k, Other: k + "s", Plural: true, Uses: []token.Position{{Filename: "a.go", Line: i + 1}}}
	}
	extraVal := t.Draw("extra_val", gen.OneOf(`"note"`, `42`, `true`, `["a","b"]`))
	cat := &Catalog{
		Lang:     lang,
		Messages: msgs,
		Plurals:  plurals,
		rest:     map[string]json.RawMessage{"_meta": json.RawMessage(extraVal)},
	}
	enc1, err := cat.EncodeJSON()
	if err != nil {
		t.Fatalf("EncodeJSON failed: %v", err)
	}
	enc2, err := cat.EncodeJSON()
	if err != nil {
		t.Fatalf("EncodeJSON #2 failed: %v", err)
	}
	if !bytes.Equal(enc1, enc2) {
		t.FailureID("cmd_i18n:encode_json_nondeterministic")
		t.Fatalf("EncodeJSON not deterministic:\n%s\nvs\n%s", enc1, enc2)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, lang+".json")
	if err := os.WriteFile(path, enc1, 0o644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	rt, err := ReadJSON(path)
	if err != nil {
		t.FailureID("cmd_i18n:read_json_failed")
		t.Fatalf("ReadJSON failed: %v\n%s", err, enc1)
	}
	if rt.Lang != cat.Lang || !maps.Equal(rt.Messages, cat.Messages) || len(rt.Plurals) != len(cat.Plurals) {
		t.FailureID("cmd_i18n:json_roundtrip_mismatch")
		t.Fatalf("round-trip mismatch:\ngot  %+v\nwant %+v", rt, cat)
	}
	var gotMeta, wantMeta bytes.Buffer
	if err := json.Compact(&gotMeta, rt.rest["_meta"]); err != nil {
		t.Fatalf("compact got _meta failed: %v", err)
	}
	if err := json.Compact(&wantMeta, []byte(extraVal)); err != nil {
		t.Fatalf("compact want _meta failed: %v", err)
	}
	if !bytes.Equal(gotMeta.Bytes(), wantMeta.Bytes()) {
		t.FailureID("cmd_i18n:json_rest_lost")
		t.Fatalf("extra field _meta = %s, want %s", rt.rest["_meta"], extraVal)
	}

	// Test Merge overlay invariants across all 3 ParseTranslations shapes.
	shape := t.Draw("tr_shape", gen.OneOf("single", "array", "map"))
	t.CoverOneOf("tr_shape", 10, shape, "single", "array", "map")

	newMsgs := make(map[string]string)
	for k := range msgs {
		newMsgs[k] = drawJSONVal(t, "nm_"+k)
	}
	unknownKey := "__unknown_key__"
	newMsgs[unknownKey] = "ignored"
	tr := &Catalog{Lang: lang, Messages: newMsgs, Plurals: map[string]Forms{}}
	for k := range plurals {
		tr.Plurals[k] = Forms{"one": t.Draw("np_one_"+k, gen.OneOf("", "one-new")), "other": t.Draw("np_other_"+k, gen.OneOf("", "other-new"))}
	}
	var payload []byte
	switch shape {
	case "single":
		payload, err = json.Marshal(map[string]any{"lang": lang, "messages": tr.Messages, "plurals": tr.Plurals})
	case "array":
		payload, err = json.Marshal([]any{map[string]any{"lang": lang, "messages": tr.Messages, "plurals": tr.Plurals}})
	case "map":
		payload, err = json.Marshal(map[string]any{lang: map[string]any{"messages": tr.Messages, "plurals": tr.Plurals}})
	}
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	parsedTrs, err := ParseTranslations(payload)
	if err != nil || len(parsedTrs) != 1 {
		t.FailureID("cmd_i18n:parse_translations_failed")
		t.Fatalf("ParseTranslations(%s) failed: %v, len=%d", shape, err, len(parsedTrs))
	}

	sources := &Sources{Root: dir, Messages: srcMsgs, Plurals: srcPlurals, Catalogs: []*Catalog{rt}}
	m1 := Merge(sources, parsedTrs[0])
	if !m1.Found {
		t.FailureID("cmd_i18n:merge_not_found")
		t.Fatalf("Merge did not find catalog %q", lang)
	}
	if !slices.Contains(m1.Unknown, unknownKey) {
		t.FailureID("cmd_i18n:merge_unknown_missing")
		t.Fatalf("Merge did not report %q in Unknown: %v", unknownKey, m1.Unknown)
	}
	// Empty translation must never overwrite an existing non-empty translation.
	for _, ch := range m1.Changes {
		for k, v := range ch.Messages {
			if v == "" {
				t.FailureID("cmd_i18n:merge_wrote_empty")
				t.Fatalf("Merge wrote empty string for %q", k)
			}
		}
	}
	if err := Write(m1.Changes...); err != nil {
		t.FailureID("cmd_i18n:write_json_failed")
		t.Fatalf("Write JSON failed: %v", err)
	}
	// Re-merging identical translations must yield zero Changes.
	m2 := Merge(sources, parsedTrs[0])
	if len(m2.Changes) != 0 {
		t.FailureID("cmd_i18n:merge_not_idempotent")
		t.Fatalf("second Merge not idempotent: %+v", m2.Changes)
	}
}

func TestCatalogJSONMergeHomun(t *testing.T) {
	t.Parallel()
	homun.Check(t, checkCatalogJSONMergeProperty, homun.WithPropID("cmd_i18n_json_merge"), homun.WithChecks(100), homun.WithStrictCoverage())
}

func FuzzCatalogJSONMergeHomun(f *testing.F) {
	homun.Fuzz(f, checkCatalogJSONMergeProperty, homun.WithPropID("cmd_i18n_json_merge"))
}

func TestWriteGoCatalogHomun(t *testing.T) {
	t.Parallel()
	homun.Check(t, func(t *homun.T) {
		layout := t.Draw("layout", gen.OneOf("sorted_multiline", "unsorted_multiline", "oneline", "empty", "missing_tables", "crlf"))
		t.CoverOneOf("layout", 5, layout, "sorted_multiline", "unsorted_multiline", "oneline", "empty", "missing_tables", "crlf")

		origMsgs := map[string]string{}
		var src strings.Builder
		src.WriteString("package main\n\nimport \"github.com/ironpark/ggui/i18n\"\n\n")
		switch layout {
		case "sorted_multiline", "crlf":
			origMsgs = map[string]string{"Alpha": "가", "Middle": "나", "Zeta": "다"}
			src.WriteString("var ko = &i18n.Catalog{\n\tLang: \"ko\",\n\tMessages: map[string]string{\n")
			src.WriteString("\t\t// keep-alpha\n\t\t\"Alpha\": \"가\", // inline-alpha\n")
			src.WriteString("\t\t// keep-middle\n\t\t\"Middle\": \"나\", // inline-middle\n")
			src.WriteString("\t\t\"Zeta\": \"다\",\n\t},\n\tPlurals: map[string]i18n.Forms{\n")
			src.WriteString("\t\t\"%d file\": {Other: \"%d개\"}, // keep-plural\n\t},\n}\n")
		case "unsorted_multiline":
			origMsgs = map[string]string{"Zeta": "다", "Alpha": "가", "Middle": "나"}
			src.WriteString("var ko = &i18n.Catalog{\n\tLang: \"ko\",\n\tMessages: map[string]string{\n")
			src.WriteString("\t\t\"Zeta\": \"다\", // inline-zeta\n\t\t\"Alpha\": \"가\",\n\t\t\"Middle\": \"나\",\n\t},\n}\n")
		case "oneline":
			origMsgs = map[string]string{"Alpha": "가", "Middle": "나"}
			src.WriteString("var ko = &i18n.Catalog{Lang: \"ko\", Messages: map[string]string{\"Alpha\": \"가\", \"Middle\": \"나\"}}\n")
		case "empty":
			src.WriteString("var ko = &i18n.Catalog{\n\tLang: \"ko\",\n\tMessages: map[string]string{},\n\tPlurals: map[string]i18n.Forms{},\n}\n")
		case "missing_tables":
			src.WriteString("var ko = &i18n.Catalog{Lang: \"ko\"}\n")
		}
		goText := src.String()
		if layout == "crlf" {
			goText = strings.ReplaceAll(goText, "\n", "\r\n")
		}
		dir := t.TempDir()
		file := filepath.Join(dir, "cat.go")
		if err := os.WriteFile(file, []byte(goText), 0o644); err != nil {
			t.Fatalf("write file: %v", err)
		}
		s, err := Scan(dir)
		if err != nil || len(s.Catalogs) != 1 {
			t.Fatalf("Scan failed: %v, cats=%d", err, len(s.Catalogs))
		}
		cat := s.Catalogs[0]

		setMsgs := map[string]string{}
		removeMsgs := []string{}
		poolKeys := []string{"00_First", "Alpha", "Beta", "Middle", "Zeta", "zzz \"q\" 한글\nline", "100% {a/b}"}
		for _, k := range poolKeys {
			op := t.Draw("op_"+k, gen.OneOf("skip", "set", "remove", "both"))
			switch op {
			case "set":
				setMsgs[k] = t.Draw("val_"+k, gen.OneOf("", "새값", "quote \"x\" \\ y", "line1\nline2"))
			case "remove":
				removeMsgs = append(removeMsgs, k)
			case "both":
				setMsgs[k] = "override"
				removeMsgs = append(removeMsgs, k)
			}
		}
		ch := &Change{
			Catalog:  cat,
			Messages: setMsgs,
			Plurals:  map[string]Forms{},
			Remove:   removeMsgs,
		}
		if t.Draw("add_plural", gen.Bool()) {
			ch.Plurals["%d item"] = Forms{"one": "하나", "other": "%d개"}
		}
		if t.Draw("remove_plural", gen.Bool()) {
			ch.RemovePlurals = []string{"%d file"}
		}

		// Compute expected messages after change (set wins over remove).
		wantMsgs := maps.Clone(origMsgs)
		for _, k := range removeMsgs {
			if _, alsoSet := setMsgs[k]; !alsoSet {
				delete(wantMsgs, k)
			}
		}
		maps.Copy(wantMsgs, setMsgs)

		if err := Write(ch); err != nil {
			t.FailureID("cmd_i18n:write_go_failed")
			t.Fatalf("Write failed (layout=%s, set=%v, remove=%v):\n%s\nerr=%v", layout, setMsgs, removeMsgs, goText, err)
		}

		afterBytes, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read after: %v", err)
		}
		fset := token.NewFileSet()
		if _, err := parser.ParseFile(fset, file, afterBytes, 0); err != nil {
			t.FailureID("cmd_i18n:write_go_invalid_syntax")
			t.Fatalf("edited Go does not parse: %v\n%s", err, afterBytes)
		}
		// Comments on surviving entries must be preserved.
		afterText := string(afterBytes)
		if (layout == "sorted_multiline" || layout == "crlf") && wantMsgs["Alpha"] == origMsgs["Alpha"] {
			if !strings.Contains(afterText, "// keep-alpha") || !strings.Contains(afterText, "// inline-alpha") {
				t.FailureID("cmd_i18n:write_go_lost_comment")
				t.Fatalf("lost Alpha comments:\n%s", afterText)
			}
		}
		s2, err := Scan(dir)
		if err != nil || len(s2.Catalogs) != 1 {
			t.Fatalf("rescan failed: %v", err)
		}
		if !maps.Equal(s2.Catalogs[0].Messages, wantMsgs) {
			t.FailureID("cmd_i18n:write_go_messages_mismatch")
			t.Fatalf("messages mismatch (layout=%s):\ngot  %#v\nwant %#v\nfile:\n%s", layout, s2.Catalogs[0].Messages, wantMsgs, afterText)
		}
		// Verify Write rejects unedited stale catalog only if changed externally; idempotency check via fresh empty Change.
		if err := Write(&Change{Catalog: s2.Catalogs[0]}); err != nil {
			t.Fatalf("empty re-write failed: %v", err)
		}
		after2, _ := os.ReadFile(file)
		if !bytes.Equal(afterBytes, after2) {
			t.FailureID("cmd_i18n:write_go_empty_changed_file")
			t.Fatalf("empty change modified file")
		}
	}, homun.WithChecks(60), homun.WithStrictCoverage())
}

func TestCheckAndMatchGlobHomun(t *testing.T) {
	t.Parallel()
	homun.Check(t, func(t *homun.T) {
		key := t.Draw("key", gen.OneOf("Save", "Open %s", "%d item", " Padded "))
		tr := t.Draw("tr", gen.OneOf("", "Save", "Open %d", "Open %s", "Padded", " Padded "))
		allowMissing := t.Draw("allow_missing", gen.Bool())
		src := &Sources{
			Messages: map[string]*Message{key: {Key: key, Source: key, Uses: []token.Position{{Filename: "a.go", Line: 1}}}},
			Plurals:  map[string]*Message{"%d file": {Key: "%d file", Source: "%d file", Other: "%d files", Plural: true, Uses: []token.Position{{Filename: "a.go", Line: 2}}}},
		}
		cat := &Catalog{
			Lang:     "ko",
			Messages: map[string]string{key: tr, "unused_key": "x"},
			Plurals:  map[string]Forms{"%d file": {"one": "하나", "bogus": "y"}},
		}
		probs := Check(cat, src, Options{AllowMissing: allowMissing})
		t.CoverBool("allow_missing", 20, 20, allowMissing)
		for i := 1; i < len(probs); i++ {
			if kindRank(probs[i-1].Kind) > kindRank(probs[i].Kind) {
				t.FailureID("cmd_i18n:check_unsorted_kinds")
				t.Fatalf("problems not sorted by kindOrder: %+v", probs)
			}
		}
		hasKind := func(k Kind) bool {
			return slices.ContainsFunc(probs, func(p Problem) bool { return p.Kind == k })
		}
		if !hasKind(BadForm) || !hasKind(NoOther) || !hasKind(Unused) {
			t.FailureID("cmd_i18n:check_missing_expected_kind")
			t.Fatalf("expected BadForm, NoOther, Unused in %+v", probs)
		}
		if tr == "" && !hasKind(Missing) {
			t.FailureID("cmd_i18n:check_missed_empty")
			t.Fatalf("empty translation not flagged Missing: %+v", probs)
		}
		if key == "Open %s" && tr == "Open %d" && !hasKind(Verbs) {
			t.FailureID("cmd_i18n:check_missed_verbs")
			t.Fatalf("mismatched verbs not flagged: %+v", probs)
		}
		if key == " Padded " && tr == "Padded" && !hasKind(Whitespace) {
			t.FailureID("cmd_i18n:check_missed_whitespace")
			t.Fatalf("whitespace diff not flagged: %+v", probs)
		}
		pat := t.Draw("pat", gen.OneOf("**/i18n/*.json", "locales/*.json", "**/*.json", "a/b/c.json"))
		name := t.Draw("name", gen.OneOf("i18n/ko.json", "app/i18n/ko.json", "locales/en.json", "a/b/c.json", "x.go"))
		if err := ValidGlob(pat); err != nil {
			t.Fatalf("ValidGlob(%q) failed: %v", pat, err)
		}
		_ = matchGlob(pat, name)
	}, homun.WithStrictCoverage())
}
