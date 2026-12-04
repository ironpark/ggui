package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ironpark/ggui/cmd/ggui/internal/i18n"
)

func i18nProject(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"go.mod": "module example.com/app\n",
		"main.go": `package main

import "github.com/ironpark/ggui/i18n"

var ko = i18n.Catalog{Lang: "ko", Messages: map[string]string{"Hello": "안녕"}}

func main() {
	_ = i18n.T("Hello")
	_ = i18n.T("Open").Context("verb")
	_ = i18n.N(2, "%d file", "%d files", 2)
}
`,
	}
	for name, src := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestI18nCheckAndExtract(t *testing.T) {
	dir := i18nProject(t)
	var out, errOut bytes.Buffer
	if code := run([]string{"i18n", "check", dir}, &out, &errOut); code != 1 {
		t.Errorf("check with missing translations exited %d, want 1: %s", code, errOut.String())
	}
	if code := run([]string{"i18n", "check", dir, "--allow-missing"}, &out, &errOut); code != 0 {
		t.Errorf("check --allow-missing exited %d, want 0: %s", code, errOut.String())
	}

	ja := filepath.Join(dir, "locales", "ja.json")
	if code := run([]string{"i18n", "extract", dir, "--lang", "ja"}, &out, &errOut); code != 0 {
		t.Fatalf("extract --lang exited %d: %s", code, errOut.String())
	}
	c, err := i18n.ReadJSON(ja)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Messages) != 2 || c.Messages["Open [verb]"] != "" || len(c.Plurals) != 1 {
		t.Errorf("new catalog = %+v", c)
	}
	if code := run([]string{"i18n", "extract", dir, "--lang", "ja"}, &out, &errOut); code != 1 {
		t.Errorf("extract --lang over an existing catalog exited %d, want 1", code)
	}

	for _, args := range [][]string{
		{"i18n"},
		{"i18n", "translate"},
		{"i18n", "check", "--lang", "ko"},
		{"i18n", "extract", "--out", "x.json"},
		{"i18n", "extract", dir, "--lang", "../evil"},
		{"i18n", "extract", dir, "--lang", "en/us"},
		{"i18n", "extract", dir, "--lang", `en\us`},
		{"i18n", "extract", dir, "--lang", ".."},
		{"i18n", "check", "--catalog", "[a"},
	} {
		code := run(args, &out, &errOut)
		if code == 0 {
			t.Errorf("%q succeeded", args)
		}
	}
}

// With --print the entries a Go catalog lacks are printed as Go, ready to
// paste, and its file is left alone.
func TestExtractGoCatalog(t *testing.T) {
	src, err := i18n.Find(i18nProject(t), i18n.DefaultGlobs)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := extract(&out, src, "", "", true); err != nil {
		t.Fatal(err)
	}
	want := "// ko (main.go:5)\n// Messages:\n\t\"Open [verb]\": \"\",\n// Plurals:\n\t\"%d file\": {Other: \"\"},\n"
	if out.String() != want {
		t.Errorf("printed:\n%s\nwant:\n%s", out.String(), want)
	}
}

// The app's own functions are named in ggui.toml and with flags, which
// add to it.
func TestI18nFuncs(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"go.mod":    "module example.com/app\n",
		"ggui.toml": "[i18n]\nfuncs = [\"tr\"]\n",
		"main.go": `package main

func tr(key string, args ...any) string { return key }

func trn(n int, one, other string) string { return one }

var k = "dynamic"

var _, _, _ = tr("Hello"), trn(2, "%d file", "%d files"), tr(k)
`,
		"locales/ko.json": `{"lang": "ko", "messages": {"Hello": "안녕"}}`,
	} {
		p := filepath.Join(dir, name)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	if code := run([]string{"i18n", "check", dir}, &out, &errOut); code != 0 {
		t.Errorf("check with ggui.toml's tr exited %d, want 0: %s", code, errOut.String())
	}
	if code := run([]string{"i18n", "check", dir, "--plural", "trn"}, &out, &errOut); code != 1 {
		t.Errorf("check --plural trn exited %d, want 1 for the missing plural", code)
	}

	funcs, _ := i18n.ParseFuncs([]string{"tr"}, []string{"trn"})
	src, err := i18n.Find(dir, i18n.DefaultGlobs, funcs...)
	if err != nil {
		t.Fatal(err)
	}
	var report bytes.Buffer
	printCheck(&report, src, i18n.Options{}, false)
	for _, s := range []string{
		"warn  sources",
		"tr at main.go:9:59: the message is not a string literal",
		`fail  ko (locales/ko.json)  missing plural "%d file", used at main.go:9:28`,
	} {
		if !strings.Contains(report.String(), s) {
			t.Errorf("report lacks %q:\n%s", s, report.String())
		}
	}

	if code := run([]string{"i18n", "extract", dir, "--plural", "trn"}, &out, &errOut); code != 0 {
		t.Fatalf("extract exited %d: %s", code, errOut.String())
	}
	c, err := i18n.ReadJSON(filepath.Join(dir, "locales", "ko.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := c.Plurals["%d file"]; !ok || c.Messages["Hello"] != "안녕" || len(c.Messages) != 1 {
		t.Errorf("extracted catalog = %+v", c)
	}

	for _, args := range [][]string{
		{"i18n", "check", dir, "--func", "(*M).tr"},
		{"i18n", "check", dir, "--plural", "trn:1"},
		{"i18n", "extract", dir, "--func", "tr:x"},
	} {
		if code := run(args, &out, &errOut); code == 0 {
			t.Errorf("%q succeeded", args)
		}
	}
	os.WriteFile(filepath.Join(dir, "ggui.toml"), []byte("[i18n]\nplurals = [\"trn:2,2\"]\n"), 0o644)
	errOut.Reset()
	if code := run([]string{"i18n", "check", dir}, &out, &errOut); code == 0 || !strings.Contains(errOut.String(), "i18n.plurals") {
		t.Errorf("a bad i18n.plurals exited %d: %s", code, errOut.String())
	}
}

func TestPrintCheck(t *testing.T) {
	src, err := i18n.Find(i18nProject(t), i18n.DefaultGlobs)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if !printCheck(&out, src, i18n.Options{}, false) {
		t.Error("missing translations did not fail")
	}
	text := out.String()
	for _, s := range []string{
		`fail  ko (main.go:5)  missing "Open [verb]", used at main.go:9:6`,
		"→ ggui i18n extract adds them, empty, to translate there or with ggui i18n merge",
		`warn  sources         i18n.N at main.go:10:6: plural "%d file" formats 1 argument and is passed 2, the count among them`,
		"→ drop the arguments the message does not format",
		"2 errors, 1 warnings.",
	} {
		if !strings.Contains(text, s) {
			t.Errorf("report lacks %q:\n%s", s, text)
		}
	}
}

// extract writes into a Go catalog's own file, merge fills the
// translations in, and prune takes out what no message has.
func TestI18nGoCatalogRoundTrip(t *testing.T) {
	dir := i18nProject(t)
	main := filepath.Join(dir, "main.go")
	read := func() string {
		t.Helper()
		data, err := os.ReadFile(main)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	before := read()
	var out, errOut bytes.Buffer
	if code := run([]string{"i18n", "extract", dir, "--print"}, &out, &errOut); code != 0 || read() != before {
		t.Fatalf("extract --print exited %d, or wrote the file: %s", code, errOut.String())
	}
	if code := run([]string{"i18n", "extract", dir}, &out, &errOut); code != 0 {
		t.Fatalf("extract exited %d: %s", code, errOut.String())
	}
	want := `var ko = i18n.Catalog{Lang: "ko", Messages: map[string]string{"Hello": "안녕", "Open [verb]": ""}, Plurals: map[string]i18n.Forms{
	"%d file": {Other: ""},
}}`
	if got := read(); !strings.Contains(got, want) {
		t.Fatalf("extract wrote:\n%s\nwant in it:\n%s", got, want)
	}

	// A file of translations by language, one of them for a key the app
	// does not have.
	tr := filepath.Join(dir, "tr.json")
	os.WriteFile(tr, []byte(`{"ko": {"messages": {"Open [verb]": "열기", "Typo": "x", "Stale": "x"}, "plurals": {"%d file": {"other": "파일 %d개"}}}, "ja": {"messages": {"Hello": "こんにちは"}}}`), 0o644)
	if code := run([]string{"i18n", "merge", tr, dir}, &out, &errOut); code != 0 {
		t.Fatalf("merge exited %d: %s", code, errOut.String())
	}
	want = `Messages: map[string]string{"Hello": "안녕", "Open [verb]": "열기"}, Plurals: map[string]i18n.Forms{
	"%d file": {Other: "파일 %d개"},
}}`
	if got := read(); !strings.Contains(got, want) {
		t.Fatalf("merge wrote:\n%s\nwant in it:\n%s", got, want)
	}
	if code := run([]string{"i18n", "check", dir}, &out, &errOut); code != 0 {
		t.Errorf("check after extract and merge exited %d: %s", code, out.String())
	}

	// A key no call passes any more is pruned, but not while a call
	// passes a message that cannot be read, unless forced.
	src := strings.Replace(read(), `_ = i18n.T("Hello")`, "key := \"Hello\"\n\t_ = i18n.T(key)", 1)
	os.WriteFile(main, []byte(src), 0o644)
	errOut.Reset()
	if code := run([]string{"i18n", "prune", dir}, &out, &errOut); code == 0 || !strings.Contains(errOut.String(), "--force") || read() != src {
		t.Errorf("prune with a message that is not a literal exited %d, or wrote: %s", code, errOut.String())
	}
	if code := run([]string{"i18n", "prune", dir, "--force"}, &out, &errOut); code != 0 {
		t.Errorf("prune --force exited %d: %s", code, errOut.String())
	}
	if got := read(); !strings.Contains(got, `Messages: map[string]string{"Open [verb]": "열기"}`) {
		t.Errorf("prune left:\n%s", got)
	}

	for _, args := range [][]string{
		{"i18n", "merge"},
		{"i18n", "merge", filepath.Join(dir, "missing.json"), dir},
		{"i18n", "merge", main, dir},
		{"i18n", "merge", tr, dir, "extra"},
		{"i18n", "prune", dir, "--unused"},
		{"i18n", "check", dir, "--force"},
		{"i18n", "check", dir, "--print"},
		{"i18n", "extract", dir, "--lang", "ja", "--print"},
		{"i18n", "check", dir, "--package", "-x"},
	} {
		if code := run(args, &out, &errOut); code == 0 {
			t.Errorf("%q succeeded", args)
		}
	}
}

// More unused keys than a few are counted in one line, and listed with
// --unused; a package named with --package has its messages read.
func TestI18nUnusedAndPackages(t *testing.T) {
	// The module made here is in no workspace the tests may run under.
	t.Setenv("GOWORK", "off")
	dir := t.TempDir()
	stale := ""
	for _, k := range []string{"a", "b", "c", "d", "e", "f"} {
		stale += `, "stale ` + k + `": "x"`
	}
	for name, src := range map[string]string{
		"go.mod": "module example.com/m\n\ngo 1.24\n",
		"app/main.go": `package main

import "github.com/ironpark/ggui/i18n"

var ko = i18n.Catalog{Lang: "ko", Messages: map[string]string{"Hello": "안녕", "Later": "나중에"` + stale + `}}

func main() { _ = i18n.T("Hello") }
`,
		"lib/lib.go": `package lib

import "github.com/ironpark/ggui/i18n"

var Later = i18n.T("Later")
`,
	} {
		p := filepath.Join(dir, name)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	app := filepath.Join(dir, "app")
	src, err := i18n.Find(app, i18n.DefaultGlobs)
	if err != nil {
		t.Fatal(err)
	}
	var report bytes.Buffer
	if printCheck(&report, src, i18n.Options{}, false) {
		t.Errorf("unused keys failed the check:\n%s", report.String())
	}
	for _, s := range []string{"warn  ko (main.go:5)  7 keys are not used", "→ ggui i18n check --unused lists them; ggui i18n prune removes them", "No errors; 1 warnings."} {
		if !strings.Contains(report.String(), s) {
			t.Errorf("check did not say %q:\n%s", s, report.String())
		}
	}
	if err := i18n.AddPackages(t.Context(), src, []string{"example.com/m/lib"}, nil); err != nil {
		t.Fatal(err)
	}
	report.Reset()
	printCheck(&report, src, i18n.Options{}, true)
	for _, s := range []string{`"stale a" is not used`, `"stale f" is not used`, "→ ggui i18n prune removes them", "No errors; 6 warnings."} {
		if !strings.Contains(report.String(), s) {
			t.Errorf("check --unused --package did not say %q:\n%s", s, report.String())
		}
	}
	if strings.Contains(report.String(), `"Later"`) {
		t.Errorf("the package's message counts as unused:\n%s", report.String())
	}

	// The same from ggui.toml, which prune reads too.
	os.WriteFile(filepath.Join(app, "ggui.toml"), []byte("[i18n]\npackages = [\"example.com/m/lib\"]\n"), 0o644)
	var out, errOut bytes.Buffer
	if code := run([]string{"i18n", "prune", app}, &out, &errOut); code != 0 {
		t.Fatalf("prune exited %d: %s", code, errOut.String())
	}
	data, _ := os.ReadFile(filepath.Join(app, "main.go"))
	if !strings.Contains(string(data), `Messages: map[string]string{"Hello": "안녕", "Later": "나중에"}}`) {
		t.Errorf("prune left:\n%s", data)
	}
	errOut.Reset()
	if code := run([]string{"i18n", "check", app, "--package", "example.com/m/nowhere"}, &out, &errOut); code == 0 || !strings.Contains(errOut.String(), "example.com/m/nowhere") {
		t.Errorf("check with a package that is not there exited %d: %s", code, errOut.String())
	}
}
