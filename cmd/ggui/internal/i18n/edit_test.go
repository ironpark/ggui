package i18n

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// editable holds a catalog of each shape Write meets: keys in order and
// not, entries of several lines, comments, a table on one line, a table
// that is missing, and one that is built elsewhere.
const editable = `package main

import "github.com/ironpark/ggui/i18n"

// ko has its keys in order.
var ko = &i18n.Catalog{
	Lang: "ko",
	Messages: map[string]string{
		// Greetings.
		"Hello": "안녕", // said at launch
		"Open":  "열기",
		"Stale": "낡음",
	},
	Plurals: map[string]i18n.Forms{
		"%d file": {
			Other: "파일 %d개",
		},
		"%d stale": {
			One:   "x",
			Other: "y",
		},
	},
}

// ja does not, and has no plurals.
var ja = &i18n.Catalog{Lang: "ja", Messages: map[string]string{"Open": "開く", "Hello": greeting, "Stale": "x"}}

var greeting = "こんにちは"

var shared = map[string]string{"Hello": "Hallo"}

// de builds its messages elsewhere.
var de = &i18n.Catalog{
	Lang:     "de",
	Messages: shared,
	Plurals:  map[string]i18n.Forms{},
}

func main() {
	_ = i18n.T("Hello")
	_ = i18n.T("Open")
	_ = i18n.T("Apple")
	_ = i18n.T("Zebra \"quoted\"")
	_ = i18n.N(2, "%d file", "%d files")
	_ = i18n.N(2, "%d apple", "%d apples")
}
`

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// has fails the test for each of parts that text lacks.
func has(t *testing.T, text string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(text, p) {
			t.Errorf("lacks %q:\n%s", p, text)
		}
	}
}

// Missing entries go into a Go catalog's own tables, in the order of its
// keys when they are in order and else at the end; what it has stays as
// written, its comments with their entries.
func TestWriteGoAdds(t *testing.T) {
	dir := write(t, map[string]string{"catalogs.go": editable})
	s, err := Find(dir, DefaultGlobs)
	if err != nil {
		t.Fatal(err)
	}
	var changes []*Change
	for _, c := range s.Catalogs {
		ch := &Change{Catalog: c, Messages: map[string]string{}, Plurals: map[string]Forms{}}
		added, padded := c.Add(s)
		for _, k := range added {
			ch.Messages[k] = ""
		}
		for _, k := range padded {
			ch.Plurals[k] = Forms{"other": ""}
		}
		changes = append(changes, ch)
	}
	if err := Write(changes...); err != nil {
		t.Fatal(err)
	}
	got := readFile(t, filepath.Join(dir, "catalogs.go"))
	has(t, got,
		// ko, in order: before, between and after what it had.
		"\tMessages: map[string]string{\n\t\t\"Apple\": \"\",\n\t\t// Greetings.\n\t\t\"Hello\":            \"안녕\", // said at launch\n\t\t\"Open\":             \"열기\",\n\t\t\"Stale\":            \"낡음\",\n\t\t\"Zebra \\\"quoted\\\"\": \"\",\n\t},",
		"\t\t\"%d apple\": {Other: \"\"},\n\t\t\"%d file\": {\n\t\t\tOther: \"파일 %d개\",\n\t\t},",
		// ja, not in order: at the end of its line, and a table made.
		`"Stale": "x", "Apple": "", "Zebra \"quoted\"": ""}, Plurals: map[string]i18n.Forms{`,
		"\t\"%d apple\": {Other: \"\"},\n\t\"%d file\":  {Other: \"\"},\n}}",
		// de: its plurals are a literal, its messages are not.
		"\tPlurals: map[string]i18n.Forms{\n\t\t\"%d apple\": {Other: \"\"},\n\t\t\"%d file\":  {Other: \"\"},\n\t},",
		"\tMessages: shared,\n",
	)
	de := changes[2]
	if want := []string{"Apple", "Hello", "Open", `Zebra "quoted"`}; !slices.Equal(de.Unwritten, want) {
		t.Errorf("de left %q unwritten, want %q", de.Unwritten, want)
	}
	if len(changes[0].Unwritten)+len(changes[1].Unwritten) != 0 {
		t.Errorf("ko and ja left %q, %q unwritten", changes[0].Unwritten, changes[1].Unwritten)
	}

	// Read again, the catalogs lack nothing that could be written, and a
	// second run changes nothing.
	s, err = Find(dir, DefaultGlobs)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range s.Catalogs[:2] {
		if added, padded := c.Add(s); len(added)+len(padded) != 0 {
			t.Errorf("%s still lacks %q, %q", c, added, padded)
		}
	}
	if err := Write(&Change{Catalog: s.Catalogs[0]}); err != nil {
		t.Fatal(err)
	}
	if again := readFile(t, filepath.Join(dir, "catalogs.go")); again != got {
		t.Errorf("an empty change rewrote the file:\n%s", again)
	}
}

// A translation replaces the one written, whatever lines it took, and a
// removal takes its entry's lines or its place among others on a line.
func TestWriteGoSetsAndRemoves(t *testing.T) {
	dir := write(t, map[string]string{"catalogs.go": editable})
	s, err := Find(dir, DefaultGlobs)
	if err != nil {
		t.Fatal(err)
	}
	ko, ja := s.Catalogs[0], s.Catalogs[1]
	koChange := &Change{
		Catalog:       ko,
		Messages:      map[string]string{"Hello": "안녕하세요", "Apple": "사과"},
		Plurals:       map[string]Forms{"%d file": {"one": "파일 하나", "other": "파일 %d개"}},
		Remove:        []string{"Stale"},
		RemovePlurals: []string{"%d stale"},
	}
	jaChange := &Change{
		Catalog:  ja,
		Messages: map[string]string{"Hello": "やあ", "Open": "ひらく"},
		Remove:   []string{"Stale"},
	}
	if err := Write(koChange, jaChange); err != nil {
		t.Fatal(err)
	}
	got := readFile(t, filepath.Join(dir, "catalogs.go"))
	has(t, got,
		"\t\t\"Apple\": \"사과\",\n\t\t// Greetings.\n\t\t\"Hello\": \"안녕하세요\", // said at launch\n\t\t\"Open\":  \"열기\",\n\t},",
		"\tPlurals: map[string]i18n.Forms{\n\t\t\"%d file\": {One: \"파일 하나\", Other: \"파일 %d개\"},\n\t},",
		// Hello's translation in ja is a variable: left alone, and said.
		`Messages: map[string]string{"Open": "ひらく", "Hello": greeting}}`,
	)
	if !slices.Equal(jaChange.Unwritten, []string{"Hello"}) || len(koChange.Unwritten) != 0 {
		t.Errorf("unwritten: ko %q, ja %q", koChange.Unwritten, jaChange.Unwritten)
	}
	if ko.Messages["Hello"] != "안녕하세요" || ko.Plurals["%d file"]["one"] != "파일 하나" {
		t.Errorf("the catalog in memory was not changed: %+v", ko)
	}
	if _, ok := ko.Plurals["%d stale"]; ok {
		t.Error("the removed plural is still in the catalog")
	}

	// Every entry of a line taken out leaves the braces.
	s, err = Find(dir, DefaultGlobs)
	if err != nil {
		t.Fatal(err)
	}
	ja = s.Catalogs[1]
	if err := Write(&Change{Catalog: ja, Remove: []string{"Open", "Hello"}}); err != nil {
		t.Fatal(err)
	}
	has(t, readFile(t, filepath.Join(dir, "catalogs.go")), `var ja = &i18n.Catalog{Lang: "ja", Messages: map[string]string{}}`)
}

// A file that changed under the catalogs is not edited by guess.
func TestWriteGoStale(t *testing.T) {
	dir := write(t, map[string]string{"catalogs.go": editable})
	s, err := Find(dir, DefaultGlobs)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "catalogs.go")
	if err := os.WriteFile(path, []byte("package main\n\n"+strings.TrimPrefix(editable, "package main\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	err = Write(&Change{Catalog: s.Catalogs[0], Messages: map[string]string{"Apple": ""}})
	if err == nil || !strings.Contains(err.Error(), "changed since it was read") {
		t.Errorf("Write over a changed file: %v", err)
	}
}

// A catalog that changed where it stood is not written over either: the
// translations read for one language would go into another's.
func TestWriteGoStaleInPlace(t *testing.T) {
	dir := write(t, map[string]string{"catalogs.go": editable})
	s, err := Find(dir, DefaultGlobs)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "catalogs.go")
	changed := strings.Replace(editable, `Lang: "ko"`, `Lang: "ja"`, 1)
	if err := os.WriteFile(path, []byte(changed), 0o644); err != nil {
		t.Fatal(err)
	}
	err = Write(&Change{Catalog: s.Catalogs[0], Messages: map[string]string{"Apple": "사과"}})
	if err == nil || !strings.Contains(err.Error(), "changed since it was read") {
		t.Errorf("Write over a catalog that changed in place: %v", err)
	}
	if got := readFile(t, path); got != changed {
		t.Errorf("the file was written:\n%s", got)
	}
}

// A key is added beside one that is taken out in the same change, and a
// message whose key begins as a plural's mark does is kept apart from
// the plural messages.
func TestWriteGoAddsBesideWhatItRemoves(t *testing.T) {
	const src = `package main

import "github.com/ironpark/ggui/i18n"

var ko = &i18n.Catalog{
	Lang: "ko",
	Messages: map[string]string{
		"Alpha": "a",
		"Beta":  "b",
		"Gamma": "g",
	},
}

var shared = map[string]string{}

var ja = &i18n.Catalog{Lang: "ja", Messages: shared, Plurals: map[string]i18n.Forms{}}

func main() {
	_ = i18n.T("Alpha")
	_ = i18n.T("Charlie")
	_ = i18n.T("Gamma")
	_ = i18n.T("plural forms")
	_ = i18n.N(2, "forms", "forms")
}
`
	dir := write(t, map[string]string{"catalogs.go": src})
	s, err := Find(dir, DefaultGlobs)
	if err != nil {
		t.Fatal(err)
	}
	ko, ja := s.Catalogs[0], s.Catalogs[1]
	koChange := &Change{Catalog: ko, Messages: map[string]string{"Charlie": "c", "Gamma": "G"}, Remove: []string{"Beta", "Gamma"}}
	jaChange := &Change{Catalog: ja, Messages: map[string]string{"plural forms": "x"}, Plurals: map[string]Forms{"forms": {"other": "y"}}}
	if err := Write(koChange, jaChange); err != nil {
		t.Fatal(err)
	}
	got := readFile(t, filepath.Join(dir, "catalogs.go"))
	has(t, got, "\t\t\"Alpha\":   \"a\",\n\t\t\"Charlie\": \"c\",\n\t\t\"Gamma\":   \"G\",\n\t},")
	if strings.Contains(got, `"Beta"`) {
		t.Errorf("the key taken out is still there:\n%s", got)
	}
	// ja's messages are built elsewhere, its plurals are written.
	if !slices.Equal(jaChange.Unwritten, []string{"plural forms"}) || len(jaChange.UnwrittenPlurals) != 0 {
		t.Errorf("ja left %q and plural %q unwritten, want the message alone", jaChange.Unwritten, jaChange.UnwrittenPlurals)
	}
	if ja.Plurals["forms"]["other"] != "y" {
		t.Errorf("the plural message written is not in the catalog: %v", ja.Plurals)
	}
}
