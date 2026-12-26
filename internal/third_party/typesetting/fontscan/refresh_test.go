package fontscan

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/goregular"
)

// fontDir is a directory of fonts and the index cached for it, neither of
// them the machine's.
type fontDir struct {
	*testing.T
	dir, cache string
	dirs       []string
}

func newFontDir(t *testing.T) *fontDir {
	dir := t.TempDir()
	return &fontDir{T: t, dir: dir, cache: filepath.Join(t.TempDir(), "index.cache"), dirs: []string{dir}}
}

// put writes a file last modified day days after an arbitrary one.
func (d *fontDir) put(name string, data []byte, day int) string {
	d.Helper()
	path := filepath.Join(d.dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		d.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		d.Fatal(err)
	}
	at := time.Date(2020, 1, 1+day, 0, 0, 0, 0, time.UTC)
	if err := os.Chtimes(path, at, at); err != nil {
		d.Fatal(err)
	}
	return path
}

// refresh indexes the directory as a start of the program does, checks the
// index is of the files want, by the family of the font in each, and
// reports whether the cache was written.
func (d *fontDir) refresh(want map[string]string) (written bool) {
	d.Helper()
	// Date the cache back, so that writing it shows.
	old := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := os.Chtimes(d.cache, old, old); err != nil && !os.IsNotExist(err) {
		d.Fatal(err)
	}
	index, err := refreshFontsIndex(d, d.cache, d.dirs...)
	if err != nil {
		d.Fatal(err)
	}
	d.checkIndex("the index", index, want)
	cached, err := deserializeIndexFile(d.cache)
	if err != nil {
		d.Fatalf("the cache does not read back: %v", err)
	}
	d.checkIndex("the cached index", cached, want)
	info, err := os.Stat(d.cache)
	if err != nil {
		d.Fatal(err)
	}
	return !info.ModTime().Equal(old)
}

func (d *fontDir) checkIndex(what string, index systemFontsIndex, want map[string]string) {
	d.Helper()
	if len(index) != len(want) {
		d.Fatalf("%s is of %d files, want %d", what, len(index), len(want))
	}
	for _, f := range index {
		family, ok := want[f.path]
		if !ok || len(f.footprints) != 1 || f.footprints[0].Family != family {
			d.Fatalf("%s has %+v at %s, want the family %q", what, f.footprints, f.path, family)
		}
	}
}

func (d *fontDir) Printf(format string, args ...any) { d.Logf(format, args...) }

// A start of the program that finds the fonts it found last time leaves the
// cached index alone. One that finds them changed in any way updates it.
func TestIndexIsWrittenOnlyWhenFontsChange(t *testing.T) {
	const regular, mono = "go", "gomono"
	check := func(d *fontDir, what string, want map[string]string) {
		t.Helper()
		if !d.refresh(want) {
			t.Errorf("%s: the cache was not written", what)
		}
		if d.refresh(want) {
			t.Errorf("%s: the cache was written again with nothing changed", what)
		}
	}

	d := newFontDir(t)
	a, b := d.put("a.ttf", goregular.TTF, 0), d.put("b.ttf", gomono.TTF, 0)
	check(d, "no cache", map[string]string{a: regular, b: mono})

	c := d.put("c.ttf", gobold.TTF, 0)
	check(d, "a font added", map[string]string{a: regular, b: mono, c: regular})

	if err := os.Remove(c); err != nil {
		t.Fatal(err)
	}
	check(d, "a font deleted beside others unchanged", map[string]string{a: regular, b: mono})

	d.put("b.ttf", goregular.TTF, 1)
	check(d, "a font replaced in place", map[string]string{a: regular, b: regular})

	d.put("b.ttf", gomono.TTF, 0)
	check(d, "a font replaced by an older one", map[string]string{a: regular, b: mono})

	// One added as another goes: as many files as before.
	if err := os.Rename(b, c); err != nil {
		t.Fatal(err)
	}
	check(d, "a font renamed", map[string]string{a: regular, c: mono})

	whole, err := os.ReadFile(d.cache)
	if err != nil {
		t.Fatal(err)
	}
	for what, data := range map[string][]byte{
		"an empty cache":     {},
		"a cache cut short":  whole[:len(whole)/2],
		"a cache of garbage": []byte("not an index"),
	} {
		if err := os.WriteFile(d.cache, data, 0o600); err != nil {
			t.Fatal(err)
		}
		check(d, what, map[string]string{a: regular, c: mono})
	}
}

// A font file reached by two paths is indexed at each, and one in a
// directory that is searched twice, once.
func TestIndexOfAFontReachedTwice(t *testing.T) {
	d := newFontDir(t)
	a := d.put("sub/a.ttf", goregular.TTF, 0)
	d.dirs = append(d.dirs, filepath.Dir(a))
	link := filepath.Join(d.dir, "link.ttf")
	if err := os.Symlink(a, link); err != nil {
		t.Skipf("no symbolic links: %v", err)
	}
	both := map[string]string{a: "go", link: "go"}
	if !d.refresh(both) || d.refresh(both) {
		t.Error("two paths to one font: want the cache written the first time only")
	}
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	one := map[string]string{a: "go"}
	if !d.refresh(one) || d.refresh(one) {
		t.Error("one of two paths gone: want the cache written once")
	}
}

// With no font there is an error, and no index to start from next time,
// whether or not there was a cache.
func TestIndexWithNoFontIsAnError(t *testing.T) {
	d := newFontDir(t)
	refused := func(what string) {
		t.Helper()
		if index, err := refreshFontsIndex(d, d.cache, d.dirs...); err == nil {
			t.Errorf("%s: the index is of %d files, want an error", what, len(index))
		}
	}
	refused("no font and no cache")
	if err := (systemFontsIndex{}).serializeToFile(d.cache); err != nil {
		t.Fatal(err)
	}
	refused("no font and an empty index cached")
	d.put("notes.txt", []byte("not a font"), 0)
	refused("a file that is no font")
	if _, err := os.Stat(d.cache); err != nil {
		t.Fatal(err)
	}
	if cached, _ := deserializeIndexFile(d.cache); len(cached) != 0 {
		t.Errorf("an index of %d files with no font in them was cached", len(cached))
	}

	a := d.put("a.ttf", goregular.TTF, 0)
	index, err := refreshFontsIndex(d, d.cache, d.dirs...)
	if err != nil || !slices.ContainsFunc(index, func(f fileFootprints) bool { return f.path == a }) {
		t.Fatalf("with a font the index is of %d files, %v; want one of them it", len(index), err)
	}
	if err := os.Remove(a); err != nil {
		t.Fatal(err)
	}
	refused("the only font deleted")
}
