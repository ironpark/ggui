// Package grapheme segments UTF-8 strings into Unicode extended grapheme
// clusters (UAX #29), which go-text's segmenter finds: the caret, Backspace,
// text wrapping and emoji font selection step over a base rune together with
// what attaches to it, a Hangul syllable written in jamo, an emoji ZWJ
// sequence or a flag. A cluster never spans a line break but CR LF, so each
// line is segmented apart.
package grapheme

import (
	"slices"
	"sort"
	"strings"
	"sync"
	"unicode/utf8"
	"unsafe"

	"github.com/ironpark/ggui/internal/third_party/typesetting/segmenter"
)

const clusterCacheSize = 512

// clusterCache holds the cluster boundaries of the strings last stepped
// through: lines, for Next and Prev. An entry holds a copy of its string,
// found again by its contents. Holding the caller's string would keep alive
// the whole text it was cut from, an editor's document, which each keystroke
// copies anew; and a line an edit left alone is found again in the text the
// edit made.
var clusterCache struct {
	mu      sync.Mutex
	seg     segmenter.Segmenter
	runes   []rune
	offsets []int
	cur     map[string][]int
	prev    map[string][]int

	// last is the line Next or Prev stepped in last, in the string it was
	// found in, which it keeps alive: one string, the one being stepped
	// through. A caret walking a long line finds it here, where finding the
	// line's ends again would cost a scan of the line a step.
	last lineEntry
}

// lineEntry is a line of s, s[start:end], and the bounds of its clusters.
type lineEntry struct {
	s          string
	start, end int
	bounds     []int
}

// clusterBounds returns the byte offsets where the clusters of s start, and
// len(s), in order.
func clusterBounds(s string) []int {
	c := &clusterCache
	c.mu.Lock()
	defer c.mu.Unlock()
	return clusterBoundsLocked(s)
}

// clusterBoundsLocked is clusterBounds for a caller that holds the cache's
// lock.
func clusterBoundsLocked(s string) []int {
	c := &clusterCache
	if bounds, ok := c.cur[s]; ok {
		return bounds
	}
	bounds, ok := c.prev[s]
	if !ok {
		// One more than the runes is the most bounds there can be, so the
		// slice is allocated once.
		bounds = appendBoundsLocked(make([]int, 0, utf8.RuneCountInString(s)+1), s)
	}
	if len(c.cur) >= clusterCacheSize {
		c.prev, c.cur = c.cur, c.prev
		clear(c.cur)
	}
	if c.cur == nil {
		c.cur = make(map[string][]int, clusterCacheSize)
	}
	c.cur[strings.Clone(s)] = bounds
	return bounds
}

func loadLE64(s string, i int) uint64 {
	b := s[i:]
	_ = b[7]
	return uint64(b[0]) | uint64(b[1])<<8 | uint64(b[2])<<16 | uint64(b[3])<<24 |
		uint64(b[4])<<32 | uint64(b[5])<<40 | uint64(b[6])<<48 | uint64(b[7])<<56
}

func isASCII(s string) bool {
	i := 0
	for len(s)-i >= 16 {
		w0 := loadLE64(s, i)
		w1 := loadLE64(s, i+8)
		if (w0|w1)&0x8080808080808080 != 0 {
			return false
		}
		i += 16
	}
	if len(s)-i >= 8 {
		if loadLE64(s, i)&0x8080808080808080 != 0 {
			return false
		}
		i += 8
	}
	for ; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

func appendASCIIBounds(bounds []int, s string, off int) []int {
	n := len(bounds)
	bounds = slices.Grow(bounds, len(s))
	if strings.IndexByte(s, '\r') < 0 {
		dst := bounds[n : n+len(s)]
		for i := range dst {
			dst[i] = off + i
		}
		return bounds[:n+len(s)]
	}
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' && i > 0 && s[i-1] == '\r' {
			continue
		}
		bounds = append(bounds, off+i)
	}
	return bounds
}

const maxClusterScratch = 65536

// appendBoundsLocked appends the bounds of s to bounds, segmenting with the
// cache's buffers, whose lock the caller holds.
func appendBoundsLocked(bounds []int, s string) []int {
	c := &clusterCache
	for start := 0; start < len(s); {
		end := len(s)
		if i := strings.IndexByte(s[start:], '\n'); i >= 0 {
			end = start + i + 1
		}
		if isASCII(s[start:end]) {
			bounds = appendASCIIBounds(bounds, s[start:end], start)
			start = end
			continue
		}
		// Decode by hand rather than with InitWithString, so that a byte of
		// invalid UTF-8 is one rune and every rune has its offset.
		c.runes, c.offsets = c.runes[:0], c.offsets[:0]
		for i := start; i < end; {
			r, n := utf8.DecodeRuneInString(s[i:end])
			c.runes = append(c.runes, r)
			c.offsets = append(c.offsets, i)
			i += n
		}
		c.seg.Init(c.runes)
		first := len(bounds)
		for it := c.seg.GraphemeIterator(); it.Next(); {
			bounds = append(bounds, it.Grapheme().Offset)
		}
		bounds = append(bounds[:first], joinEmojiSequences(c.runes, bounds[first:])...)
		for k := first; k < len(bounds); k++ {
			bounds[k] = c.offsets[bounds[k]]
		}
		start = end
	}
	bounds = append(bounds, len(s))
	if cap(c.runes) > maxClusterScratch {
		c.runes = nil
	}
	if cap(c.offsets) > maxClusterScratch {
		c.offsets = nil
	}
	return bounds
}

// joinEmojiSequences mends the cluster starts of runes, as rune indices,
// that go-text's segmenter (v0.3.5) puts inside an emoji ZWJ sequence: after
// a sequence ends with a pictograph, it does not start a new one at the
// pictograph that follows, so the next "👩🏽‍💻" splits after its joiner
// (UAX #29 GB11). A segmenter started afresh at the cluster before the
// joiner finds the whole sequence.
func joinEmojiSequences(runes []rune, starts []int) []int {
	out := starts[:0]
	for k := 0; k < len(starts); k++ {
		b := starts[k]
		if len(out) == 0 || b == 0 || runes[b-1] != 0x200D {
			out = append(out, b)
			continue
		}
		var seg segmenter.Segmenter
		from := out[len(out)-1]
		seg.Init(runes[from:])
		it := seg.GraphemeIterator()
		it.Next()
		end := from + len(it.Grapheme().Text)
		if end <= b {
			out = append(out, b)
			continue
		}
		// Drop the starts inside the sequence, and start a cluster after it
		// unless one already does.
		for k+1 < len(starts) && starts[k+1] < end {
			k++
		}
		if end < len(runes) && (k+1 == len(starts) || starts[k+1] != end) {
			out = append(out, end)
		}
	}
	return out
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
	if isASCII(s) {
		dst = slices.Grow(dst, len(s)+1)
		dst = appendASCIIBounds(dst, s, 0)
		return append(dst, len(s))
	}
	c := &clusterCache
	c.mu.Lock()
	defer c.mu.Unlock()
	return appendBoundsLocked(dst, s)
}

// Next returns the byte offset after the cluster starting at i.
func Next(s string, i int) int {
	i = max(i, 0)
	if i >= len(s) {
		return len(s)
	}
	if b := s[i]; b < utf8.RuneSelf {
		if b == '\r' {
			if i+1 < len(s) && s[i+1] == '\n' {
				return i + 2
			}
			return i + 1
		}
		if b == '\n' || i+1 == len(s) || s[i+1] < utf8.RuneSelf {
			return i + 1
		}
	}
	start, bounds := lineClusters(s, i)
	return start + bounds[sort.SearchInts(bounds, i-start+1)]
}

// Prev returns the byte offset of the cluster ending at i.
func Prev(s string, i int) int {
	i = min(i, len(s))
	if i <= 0 {
		return 0
	}
	if b := s[i-1]; b < utf8.RuneSelf && (i < 2 || s[i-2] < utf8.RuneSelf) {
		if b == '\n' && i >= 2 && s[i-2] == '\r' {
			return i - 2
		}
		return i - 1
	}
	start, bounds := lineClusters(s, i-1)
	return start + bounds[sort.SearchInts(bounds, i-start)-1]
}

// lineClusters returns where the line holding byte i of s starts, and the
// bounds of its clusters from there.
func lineClusters(s string, i int) (int, []int) {
	c := &clusterCache
	c.mu.Lock()
	defer c.mu.Unlock()
	if l := &c.last; len(l.s) == len(s) && unsafe.StringData(l.s) == unsafe.StringData(s) && l.start <= i && i < l.end {
		return l.start, l.bounds
	}
	start, end := lineAround(s, i)
	bounds := clusterBoundsLocked(s[start:end])
	c.last = lineEntry{s: s, start: start, end: end, bounds: bounds}
	return start, bounds
}

// lineAround returns the line that holds byte i of s, its line break
// included, as appendBoundsLocked segments s: no cluster crosses its ends,
// so stepping by cluster segments that line alone. Segmenting all of s
// instead would cost a keystroke in a long text as much as the text,
// since each one makes a new string.
func lineAround(s string, i int) (start, end int) {
	start = strings.LastIndexByte(s[:i], '\n') + 1
	end = len(s)
	if k := strings.IndexByte(s[i:], '\n'); k >= 0 {
		end = i + k + 1
	}
	return start, end
}

// Runs yields the maximal runs of s, as byte ranges, whose graphemes pick
// maps to one value, with that value; it stops when yield returns false.
func Runs[K comparable](s string, pick func(g string) K, yield func(start, end int, k K) bool) {
	start := 0
	var cur K
	bounds := Bounds(s)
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
	if len(s) > 0 {
		yield(start, len(s), cur)
	}
}
