package grapheme

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
)

// clusters splits s by stepping Next from the start.
func clusters(s string) []string {
	var out []string
	for i := 0; i < len(s); {
		j := Next(s, i)
		out = append(out, s[i:j])
		i = j
	}
	return out
}

func TestClustersKeepAttachedRunesWithTheirBase(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		s    string
		want []string
	}{
		{"text variation selector", "❤\ufe0ex", []string{"❤\ufe0e", "x"}},
		{"ideographic variation selector", "葛\U000E0100x", []string{"葛\U000E0100", "x"}},
		{"skin tone", "\U0001F44D\U0001F3FDx", []string{"\U0001F44D\U0001F3FD", "x"}},
		{"tag flag", "\U0001F3F4\U000E0067\U000E0062\U000E0073\U000E0063\U000E0074\U000E007Fx",
			[]string{"\U0001F3F4\U000E0067\U000E0062\U000E0073\U000E0063\U000E0074\U000E007F", "x"}},
		{"zero-width non-joiner", "a\u200cb", []string{"a\u200c", "b"}},
		{"conjoining jamo", "각가", []string{"각", "가"}},
		{"keycap", "1\ufe0f\u20e3#", []string{"1\ufe0f\u20e3", "#"}},
		{"lone regional indicator", "\U0001F1F0x", []string{"\U0001F1F0", "x"}},
		{"odd regional indicators", "\U0001F1F0\U0001F1F7\U0001F1FA", []string{"\U0001F1F0\U0001F1F7", "\U0001F1FA"}},
		{"lone line feed", "a\nb", []string{"a", "\n", "b"}},
		{"CR then LF", "\r\r\n", []string{"\r", "\r\n"}},
		{"mark at the start", "\u0301a", []string{"\u0301", "a"}},
		// What the segmenter gets right that runes alone do not tell.
		{"Devanagari conjunct", "क्षa", []string{"क्ष", "a"}},
		{"leading and vowel jamo", "\u1100\u1161\u1100", []string{"\u1100\u1161", "\u1100"}},
		{"prepended concatenation mark", "\u0600١٢x", []string{"\u0600١", "٢", "x"}},
		{"spacing mark", "कि", []string{"कि"}},
		{"mark after a tab", "\t\u0301", []string{"\t", "\u0301"}},
		{"ZWJ sequences in a row", "👩🏽\u200d💻👩🏽\u200d💻👨\u200d👩\u200d👧\u200d👦x",
			[]string{"👩🏽\u200d💻", "👩🏽\u200d💻", "👨\u200d👩\u200d👧\u200d👦", "x"}},
		{"joiner after a letter", "a\u200d💻", []string{"a\u200d", "💻"}},
	} {
		got := clusters(c.s)
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: %q splits into %q, want %q", c.name, c.s, got, c.want)
		}
	}
}

func TestPrevStepsBackOverLineBreaks(t *testing.T) {
	t.Parallel()
	s := "a\nb\r\nc"
	want := []int{6, 5, 3, 2, 1, 0}
	i := len(s)
	for _, w := range want[1:] {
		i = Prev(s, i)
		if i != w {
			t.Fatalf("Prev(%q) stepped to %d, want %d (steps %v)", s, i, w, want)
		}
	}
}

func TestStepsClampAtTextEdges(t *testing.T) {
	t.Parallel()
	s := "héllo"
	for _, c := range []struct {
		name      string
		got, want int
	}{
		{"Next at end", Next(s, len(s)), len(s)},
		{"Next past end", Next(s, len(s)+3), len(s)},
		{"Next before start", Next(s, -2), 1},
		{"Prev at start", Prev(s, 0), 0},
		{"Prev before start", Prev(s, -1), 0},
		{"Prev past end", Prev(s, len(s)+3), len(s) - 1},
	} {
		if c.got != c.want {
			t.Errorf("%s = %d, want %d", c.name, c.got, c.want)
		}
	}
}

// A line feed is a cluster of its own both ways, so arrows and Backspace
// agree on where clusters are.
func TestLineFeedEndsCluster(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		s    string
		i    int
		want int
	}{
		{"\n\u0301", 0, 1},   // a mark does not attach to a line feed
		{"a\u200d\nb", 0, 4}, // a joiner does not glue a line feed
	} {
		if got := Next(c.s, c.i); got != c.want {
			t.Errorf("Next(%q, %d) = %d, want %d where Prev(%q, %d) = %d",
				c.s, c.i, got, c.want, c.s, len(c.s), Prev(c.s, len(c.s)))
		}
	}
}

// AppendBounds finds what Bounds does, and into a slice it is given, so a
// caller stepping through a new string each time allocates nothing.
func TestAppendBoundsFindsBoundsWithoutAllocating(t *testing.T) {
	texts := []string{"áb", "한글", "한", "👩\u200d💻 ok", "🇰🇷x", "a\r\nb\nc", "\xffz", "❯ go test"}
	for _, s := range texts {
		if got, want := AppendBounds(nil, s), Bounds(s); !slices.Equal(got, want) {
			t.Errorf("AppendBounds(%q) = %v, want %v", s, got, want)
		}
	}
	dst := make([]int, 0, 64)
	row := []byte("❯ go build ./... && echo ok")
	if allocs := testing.AllocsPerRun(100, func() {
		row[len(row)-1] ^= 1 // a new string each run, as a terminal's rows are
		dst = AppendBounds(dst[:0], string(row))
	}); allocs > 1 { // the string conversion
		t.Errorf("AppendBounds allocates %v times, want at most the string's", allocs)
	}
}

func TestClusterScratchCapped(t *testing.T) {
	// Huge single non-ASCII line must not pin cached clusterScratch buffers above maxClusterScratch.
	AppendBounds(nil, strings.Repeat("한", maxClusterScratch+1024))
	sc := getClusterScratch()
	rc, oc := cap(sc.runes), cap(sc.offsets)
	putClusterScratch(sc)
	if rc > maxClusterScratch || oc > maxClusterScratch {
		t.Fatalf("clusterScratch retained cap runes=%d offsets=%d > %d", rc, oc, maxClusterScratch)
	}
}

// Next and Prev segment only the line around the offset. What they find must
// be what segmenting the whole text finds, at every offset, inside a rune
// too: at a line's ends, where a mark, a joiner or a flag's half meets a
// line break, and across CR LF.
func TestSteppingALineFindsWhatTheWholeTextHas(t *testing.T) {
	t.Parallel()
	texts := []string{
		"é\né",
		"👩\u200d💻\n👩\u200d💻\n",
		"\n\ńx\u200d\n🇰🇷\n🇰",
		"a\r\nb\r\n\r\nc",
		"\xff\n\xe2\x80\nz",
		"한글\n안녕 👍🏽\nok",
		"no breaks at all, é and 👨\u200d👩\u200d👧",
		"",
		"\n",
	}
	for _, s := range texts {
		bounds := AppendBounds(nil, s) // the whole text segmented at once
		for i := -1; i <= len(s)+1; i++ {
			at := min(max(i, 0), len(s)) // an offset outside the text is its nearer end
			next := len(s)
			if k := slices.IndexFunc(bounds, func(b int) bool { return b > at }); k >= 0 {
				next = bounds[k]
			}
			prev := 0
			for _, b := range bounds {
				if b < at {
					prev = b
				}
			}
			if got := Next(s, i); got != next {
				t.Errorf("Next(%q, %d) = %d, want %d", s, i, got, next)
			}
			if got := Prev(s, i); got != prev {
				t.Errorf("Prev(%q, %d) = %d, want %d", s, i, got, prev)
			}
		}
	}
}

// The line last stepped in is remembered with the text it is in. A text
// of the same length with its lines elsewhere, as an edit that moves a
// line break makes, must not be stepped by the other's line.
func TestSteppingAnotherTextDoesNotReuseItsLine(t *testing.T) {
	t.Parallel()
	a, b := "ab\ncd é", "a\nbcd é"
	for _, c := range []struct {
		s             string
		i, next, prev int
	}{
		{a, 1, 2, 0}, {b, 1, 2, 0}, {a, 2, 3, 1}, {b, 2, 3, 1}, {a, len(a) - 1, len(a), len(a) - 3}, {b, 3, 4, 2},
	} {
		if got := Next(c.s, c.i); got != c.next {
			t.Errorf("Next(%q, %d) = %d, want %d", c.s, c.i, got, c.next)
		}
		if got := Prev(c.s, c.i); got != c.prev {
			t.Errorf("Prev(%q, %d) = %d, want %d", c.s, c.i, got, c.prev)
		}
	}
}

func TestRunsGroupsMaximalGraphemeRuns(t *testing.T) {
	t.Parallel()
	type run struct {
		text string
		kind bool
	}
	collect := func(s string, pick func(string) bool, stopAfter int) []run {
		var out []run
		Runs(s, pick, func(start, end int, k bool) bool {
			out = append(out, run{s[start:end], k})
			return stopAfter <= 0 || len(out) < stopAfter
		})
		return out
	}
	isASCII := func(g string) bool { return len(g) == 1 && g[0] < 128 }

	if got := collect("", isASCII, 0); len(got) != 0 {
		t.Fatalf("Runs(\"\") = %v, want empty", got)
	}
	if got, want := collect("abc", isASCII, 0), []run{{"abc", true}}; !slices.Equal(got, want) {
		t.Fatalf("Runs(\"abc\") = %v, want %v", got, want)
	}
	mixed := "hi 👩🏽\u200d💻🇰🇷 ok!"
	want := []run{
		{"hi ", true},
		{"👩🏽\u200d💻🇰🇷", false},
		{" ok!", true},
	}
	if got := collect(mixed, isASCII, 0); !slices.Equal(got, want) {
		t.Fatalf("Runs(%q) = %v, want %v", mixed, got, want)
	}
	if got := collect(mixed, isASCII, 2); !slices.Equal(got, want[:2]) {
		t.Fatalf("Runs(%q) early stop = %v, want %v", mixed, got, want[:2])
	}
}

// PERF-12: clusterCache stays bounded by its 1 MiB per-generation byte cap
// and skips caching single strings larger than the budget.
func TestClusterCacheIsBoundedInBytes(t *testing.T) {
	c := &clusterCache
	c.mu.Lock()
	cur, prev, bytesHeld, last := c.cur, c.prev, c.bytes, c.last
	c.cur, c.prev, c.bytes, c.last = nil, nil, 0, lineEntry{}
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		c.cur, c.prev, c.bytes, c.last = cur, prev, bytesHeld, last
		c.mu.Unlock()
	}()

	held := func() (n int) {
		c.mu.Lock()
		defer c.mu.Unlock()
		for _, gen := range []map[string][]int{c.cur, c.prev} {
			for s, bounds := range gen {
				n += len(s) + 8*cap(bounds)
			}
		}
		return n
	}

	// Stream 200 distinct ~40 KiB non-ASCII lines (~8 MiB total, well under 512 entry cap).
	base := strings.Repeat("한글😀", 1600)
	for i := range 200 {
		s := fmt.Sprintf("%04d:%s", i, base)
		_ = Bounds(s)
		if n := held(); n > 2*clusterCacheBytes {
			t.Fatalf("after %d strings clusterCache holds %d bytes, want <= %d", i+1, n, 2*clusterCacheBytes)
		}
	}

	// A single giant string exceeding clusterCacheBytes must not bloat or flush the cache.
	giant := strings.Repeat("한", clusterCacheBytes/8)
	_ = Bounds(giant)
	if n := held(); n > 2*clusterCacheBytes {
		t.Fatalf("after giant string clusterCache holds %d bytes, want <= %d", n, 2*clusterCacheBytes)
	}
}

// PERF-12: bounded ZWJ re-segmentation handles repeated ZWJ emojis, arbitrarily
// long ZWJ chains (doubling window), and non-emoji ZWJ sequences accurately.
func TestJoinEmojiSequencesBounded(t *testing.T) {
	t.Parallel()
	// 1. Many consecutive ZWJ emojis stay intact as one cluster each.
	const n = 200
	const unit = "👩🏽\u200d💻"
	repeated := strings.Repeat(unit, n)
	got := clusters(repeated)
	if len(got) != n {
		t.Fatalf("repeated ZWJ emojis split into %d clusters, want %d", len(got), n)
	}
	for i, g := range got {
		if g != unit {
			t.Fatalf("cluster %d = %q, want %q", i, g, unit)
		}
	}

	// 2. Single mega-ZWJ chain longer than the initial window (win=8) stays one cluster.
	mega := strings.Repeat("👩\u200d", 20) + "💻x"
	if got := clusters(mega); !slices.Equal(got, []string{strings.Repeat("👩\u200d", 20) + "💻", "x"}) {
		t.Fatalf("mega ZWJ chain split into %d clusters: %q", len(got), got)
	}

	// 3. Repeated non-emoji letter+ZWJ sequences split after every joiner.
	nonEmoji := strings.Repeat("a\u200d", 50) + "b"
	gotNE := clusters(nonEmoji)
	if len(gotNE) != 51 || gotNE[0] != "a\u200d" || gotNE[50] != "b" {
		t.Fatalf("non-emoji ZWJ split into %d clusters (first=%q last=%q), want 51", len(gotNE), gotNE[0], gotNE[len(gotNE)-1])
	}
}

// PERF-12: concurrent Bounds/AppendBounds/Next/Prev with clusterCache.mu unlocked
// during segmentation must be race-free and deterministic.
func TestBoundsConcurrentNoRace(t *testing.T) {
	t.Parallel()
	lines := make([]string, 32)
	want := make([][]int, 32)
	for i := range lines {
		lines[i] = fmt.Sprintf("row-%02d: 빠른 갈색 여우 👩🏽\u200d💻 e\u0301 %d", i, i*17)
		want[i] = AppendBounds(nil, lines[i])
	}
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Go(func() {
			var dst []int
			for iter := range 16 {
				idx := (g + iter) % len(lines)
				s := lines[idx]
				if b := Bounds(s); !slices.Equal(b, want[idx]) {
					t.Errorf("Bounds mismatch on %d: got %v want %v", idx, b, want[idx])
				}
				dst = AppendBounds(dst[:0], s)
				if !slices.Equal(dst, want[idx]) {
					t.Errorf("AppendBounds mismatch on %d: got %v want %v", idx, dst, want[idx])
				}
				for pos := 0; pos < len(s); {
					pos = Next(s, pos)
				}
				for pos := len(s); pos > 0; {
					pos = Prev(s, pos)
				}
			}
		})
	}
	wg.Wait()
}
