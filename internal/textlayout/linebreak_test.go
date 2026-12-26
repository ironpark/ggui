package textlayout

import (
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
