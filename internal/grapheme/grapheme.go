// Package grapheme segments UTF-8 strings into Unicode extended grapheme
// clusters (UAX #29): the caret, Backspace, text wrapping and emoji font
// selection step over a base rune together with what attaches to it, a Hangul
// syllable written in jamo, an emoji ZWJ sequence or a flag. A cluster never
// spans a line break except CR LF.
package grapheme

import (
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/ironpark/ggui/internal/unicodeprop"
)

const (
	clusterCacheSize  = 512
	clusterCacheBytes = 1 << 20 // 1 MiB per generation
)

// clusterCache holds the cluster boundaries of the strings last passed to
// Bounds. An entry holds a cloned copy of its string so holding a line slice
// never pins the whole document it was cut from.
var clusterCache struct {
	mu    sync.Mutex
	cur   map[string][]int
	prev  map[string][]int
	bytes int // text and bounds bytes in cur
}

// clusterBounds returns the byte offsets where the clusters of s start, and
// len(s), in order. Segmentation runs outside clusterCache.mu so concurrent
// callers never block each other.
func clusterBounds(s string) []int {
	c := &clusterCache
	c.mu.Lock()
	if bounds, ok := c.cur[s]; ok {
		c.mu.Unlock()
		return bounds
	}
	if bounds, ok := c.prev[s]; ok {
		storeClusterBoundsLocked(s, bounds)
		c.mu.Unlock()
		return bounds
	}
	c.mu.Unlock()

	bounds := unicodeprop.AppendGraphemeBounds(make([]int, 0, utf8.RuneCountInString(s)+1), s)

	c.mu.Lock()
	if existing, ok := c.cur[s]; ok {
		c.mu.Unlock()
		return existing
	}
	storeClusterBoundsLocked(s, bounds)
	c.mu.Unlock()
	return bounds
}

func storeClusterBoundsLocked(s string, bounds []int) {
	c := &clusterCache
	entryBytes := len(s) + 8*cap(bounds)
	if entryBytes > clusterCacheBytes {
		return
	}
	if len(c.cur) >= clusterCacheSize || c.bytes+entryBytes > clusterCacheBytes {
		c.prev, c.cur, c.bytes = c.cur, c.prev, 0
		clear(c.cur)
	}
	if c.cur == nil {
		c.cur = make(map[string][]int, clusterCacheSize)
	}
	c.cur[strings.Clone(s)] = bounds
	c.bytes += entryBytes
}

func loadLE64(s string, i int) uint64 {
	b := s[i:]
	_ = b[7]
	return uint64(b[0]) | uint64(b[1])<<8 | uint64(b[2])<<16 | uint64(b[3])<<24 |
		uint64(b[4])<<32 | uint64(b[5])<<40 | uint64(b[6])<<48 | uint64(b[7])<<56
}

// Bounds returns the byte offsets where the clusters of s start, and len(s)
// last: what stepping through s with Next finds, found at once. The slice is
// shared: do not change it.
func Bounds(s string) []int {
	return clusterBounds(s)
}

// AppendBounds appends what Bounds returns to dst, without keeping it: for
// a caller that steps through each string once and reuses dst, as a
// terminal drawing new rows every frame does.
func AppendBounds(dst []int, s string) []int {
	return unicodeprop.AppendGraphemeBounds(dst, s)
}

// Next returns the byte offset after the cluster starting at i.
func Next(s string, i int) int {
	return unicodeprop.NextGrapheme(s, i)
}

// Prev returns the byte offset of the cluster ending at i.
func Prev(s string, i int) int {
	return unicodeprop.PrevGrapheme(s, i)
}

// Runs yields the maximal runs of s, as byte ranges, whose graphemes pick
// maps to one value, with that value; it stops when yield returns false.
func Runs[K comparable](s string, pick func(g string) K, yield func(start, end int, k K) bool) {
	if len(s) == 0 {
		return
	}
	var stack [128]int
	bounds := unicodeprop.AppendGraphemeBounds(stack[:0], s)
	start := 0
	var cur K
	for j := 0; j+1 < len(bounds); j++ {
		i, end := bounds[j], bounds[j+1]
		k := pick(s[i:end])
		if i > 0 && k != cur {
			if !yield(start, i, cur) {
				return
			}
			start = i
		}
		cur = k
	}
	yield(start, len(s), cur)
}
