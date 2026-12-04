package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// i18nFile is a project of one Go file, and a function that reads it.
func i18nFile(t *testing.T, src string) (dir string, read func() string) {
	t.Helper()
	dir = t.TempDir()
	path := filepath.Join(dir, "main.go")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir, func() string {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
}

// A message with a context falls back on the translation of its text
// alone, so prune keeps that key for it.
func TestPruneKeepsTheKeyAContextFallsBackOn(t *testing.T) {
	dir, read := i18nFile(t, `package main

import "github.com/ironpark/ggui/i18n"

var ko = i18n.Catalog{Lang: "ko", Messages: map[string]string{"Dead": "x", "Open": "열기"}, Plurals: map[string]i18n.Forms{
	"%d dead": {Other: "x"},
	"%d file": {Other: "파일 %d개"},
}}

func main() {
	_ = i18n.T("Open").Context("verb")
	_ = i18n.N(2, "%d file", "%d files").Context("list")
}
`)
	var out, errOut bytes.Buffer
	if code := run([]string{"i18n", "prune", dir}, &out, &errOut); code != 0 {
		t.Fatalf("prune exited %d: %s", code, errOut.String())
	}
	got := read()
	for _, kept := range []string{`"Open": "열기"`, `"%d file": {Other: "파일 %d개"}`} {
		if !strings.Contains(got, kept) {
			t.Errorf("prune took out %s, which a message with a context falls back on:\n%s", kept, got)
		}
	}
	for _, gone := range []string{`"Dead"`, `"%d dead"`} {
		if strings.Contains(got, gone) {
			t.Errorf("prune left %s:\n%s", gone, got)
		}
	}
}

// A localizer's method given a message that is not a literal may use any
// key, and check says nothing of it: prune stops for it all the same.
func TestPruneStopsForALocalizerCallThatIsNotALiteral(t *testing.T) {
	dir, read := i18nFile(t, `package main

import "github.com/ironpark/ggui/i18n"

var ko = i18n.Catalog{Lang: "ko", Messages: map[string]string{"Open": "열기"}}

func label(loc *i18n.Localizer, key string) string { return loc.S(key) }

func main() {}
`)
	before := read()
	var out, errOut bytes.Buffer
	if code := run([]string{"i18n", "prune", dir}, &out, &errOut); code == 0 || read() != before {
		t.Fatalf("prune exited %d and left the file changed=%v; want it to stop: %s", code, read() != before, errOut.String())
	}
	if code := run([]string{"i18n", "prune", dir, "--force"}, &out, &errOut); code != 0 || strings.Contains(read(), `"Open"`) {
		t.Fatalf("prune --force exited %d, or left the key: %s", code, errOut.String())
	}
}

// A key written as a constant may be the one a message seems to lack:
// adding it beside the constant would be the same key twice, which does
// not compile. It is printed to paste instead.
func TestExtractDoesNotWriteBesideAKeyThatIsNotALiteral(t *testing.T) {
	dir, read := i18nFile(t, `package main

import "github.com/ironpark/ggui/i18n"

const key = "Hello"

var ko = i18n.Catalog{Lang: "ko", Messages: map[string]string{key: "안녕"}}

func main() { _ = i18n.T(key) }
`)
	before := read()
	var out, errOut bytes.Buffer
	if code := run([]string{"i18n", "extract", dir}, &out, &errOut); code != 0 {
		t.Fatalf("extract exited %d: %s", code, errOut.String())
	}
	if got := read(); got != before {
		t.Fatalf("extract wrote into a table with a key that is not a literal:\n%s", got)
	}
}

// Two catalogs of one language in the translations give a key once.
func TestMergeWritesAKeyGivenTwiceOnce(t *testing.T) {
	dir, read := i18nFile(t, `package main

import "github.com/ironpark/ggui/i18n"

var ko = i18n.Catalog{Lang: "ko", Messages: map[string]string{}, Plurals: map[string]i18n.Forms{}}

func main() {
	_ = i18n.T("Hello")
	_ = i18n.N(2, "%d file", "%d files")
}
`)
	tr := filepath.Join(dir, "tr.json")
	os.WriteFile(tr, []byte(`[
		{"lang": "ko", "messages": {"Hello": "안녕"}, "plurals": {"%d file": {"one": "파일 하나"}}},
		{"lang": "ko", "messages": {"Hello": "안녕하세요"}, "plurals": {"%d file": {"other": "파일 %d개"}}}
	]`), 0o644)
	var out, errOut bytes.Buffer
	if code := run([]string{"i18n", "merge", tr, dir}, &out, &errOut); code != 0 {
		t.Fatalf("merge exited %d: %s", code, errOut.String())
	}
	got := read()
	if strings.Count(got, `"Hello"`) != 2 || !strings.Contains(got, `"Hello": "안녕하세요"`) { // the call and one entry
		t.Errorf("merge wrote the key given twice other than once, as the later one:\n%s", got)
	}
	if !strings.Contains(got, `"%d file": {One: "파일 하나", Other: "파일 %d개"}`) {
		t.Errorf("merge did not lay the forms given apart over each other:\n%s", got)
	}
}

// Two catalogs in one file each get what they lack.
func TestExtractFillsEveryCatalogOfAFile(t *testing.T) {
	dir, read := i18nFile(t, `package main

import "github.com/ironpark/ggui/i18n"

var ko = i18n.Catalog{Lang: "ko", Messages: map[string]string{}}

var ja = i18n.Catalog{Lang: "ja", Messages: map[string]string{}}

func main() { _ = i18n.T("Hello") }
`)
	var out, errOut bytes.Buffer
	if code := run([]string{"i18n", "extract", dir}, &out, &errOut); code != 0 {
		t.Fatalf("extract exited %d: %s", code, errOut.String())
	}
	if got := read(); strings.Count(got, `"Hello": ""`) != 2 {
		t.Fatalf("extract did not add the message to both catalogs:\n%s", got)
	}
}
