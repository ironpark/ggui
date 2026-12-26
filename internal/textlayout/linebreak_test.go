package textlayout

import (
	"slices"
	"strings"
	"testing"
)

// A paragraph that grows by a word at a time, as a reply streaming in does,
// is a new string at each step, and the cache of line breaks holds no more
// of them than its budget: it is counted in bytes, not in strings alone.
func TestLineBreakCacheIsBoundedInBytes(t *testing.T) {
	c := &lineBreakCache
	c.Lock()
	cur, prev, size := c.cur, c.prev, c.bytes
	c.cur, c.prev, c.bytes = nil, nil, 0
	c.Unlock()
	defer func() {
		c.Lock()
		c.cur, c.prev, c.bytes = cur, prev, size
		c.Unlock()
	}()

	held := func() (n int) {
		c.Lock()
		defer c.Unlock()
		for _, gen := range []map[string][]int{c.cur, c.prev} {
			for s, breaks := range gen {
				n += len(s) + 8*cap(breaks)
			}
		}
		return n
	}
	const steps = 900 // fewer strings than a generation holds
	doc := strings.Repeat("streamed ", 2000+steps)
	largest, total := 0, 0
	for i := range steps {
		p := doc[:9*(2000+i)]
		breaks := lineBreaks(p)
		one := len(p) + 8*cap(breaks)
		largest, total = max(largest, one), total+one
		// Each generation takes one string past its budget at most.
		if n, limit := held(), 2*(lineBreakCacheBytes+largest); n > limit {
			t.Fatalf("after %d strings the cache holds %d bytes, want at most %d", i+1, n, limit)
		}
	}
	if total < 8*lineBreakCacheBytes {
		t.Fatalf("the strings are %d bytes in all, too few to turn the cache over", total)
	}
	// The latest is still there: asked again, it is the same slice.
	last := doc[:9*(2000+steps-1)]
	if a, b := lineBreaks(last), lineBreaks(strings.Clone(last)); &a[0] != &b[0] {
		t.Error("the breaks of the string asked about last were found again")
	}
}

// PERF-11: findLineBreaksASCII must match findLineBreaksUnicode (go-text UAX #14
// segmenter) identically on every ASCII byte, every ASCII pair (128x128), every
// triple across all 18 ASCII line-break classes (18x18x18), and representative prose.
func TestFindLineBreaksASCIIMatchesUnicodeExhaustive(t *testing.T) {
	t.Parallel()
	check := func(s string) {
		t.Helper()
		got := findLineBreaksASCII(s)
		want := findLineBreaksUnicode(s)
		if !slices.Equal(got, want) {
			t.Fatalf("findLineBreaksASCII(%q) = %v, want %v", s, got, want)
		}
	}

	check("")
	// All 128 single ASCII bytes.
	for b := range 128 {
		check(string([]byte{byte(b)}))
	}
	// All 128 x 128 = 16,384 ASCII byte pairs.
	var pair [2]byte
	for a := range 128 {
		pair[0] = byte(a)
		for b := range 128 {
			pair[1] = byte(b)
			check(string(pair[:]))
		}
	}
	// One representative byte per ASCII UAX #14 class: all 18^3 = 5,832 triples.
	reps := []byte{
		0x00, '\t', '\n', '\v', '\r', ' ', '!', '"', 'a', '$', '%', '(', ')', '}', '.', '-', '/', '0',
	}
	var triple [3]byte
	for _, a := range reps {
		triple[0] = a
		for _, b := range reps {
			triple[1] = b
			for _, c := range reps {
				triple[2] = c
				check(string(triple[:]))
			}
		}
	}
	// Representative 4+ byte edge sequences and prose.
	for _, s := range []string{
		"(  a", "[  1", "{ -a", " .5 ", " ,5 ", " :a", " ;a", " -a", "--a",
		"$100", "$(100)", "$-100", "100%", "(100)%", "1,000.50", "1/2", "100$",
		"100)%", "100}%", "+(5)", "-(5)", "/(5)", "1.2.3)a", "a(b)c", "1(2)3",
		"\"hello\" 'world'", "well-known and/or a|b\tc", "a\r\nb\rc\nd",
		"\x00-a", " \x00-a", "(\x00 a", "1\x00.5", "a\x7fb",
		benchParagraph(),
	} {
		check(s)
	}
}
