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
	"sync/atomic"
	"unicode/utf8"
	"unsafe"

	"github.com/ironpark/ggui/internal/third_party/typesetting/segmenter"
)

const (
	clusterCacheSize  = 512
	clusterCacheBytes = 1 << 20 // 1 MiB per generation
)

type clusterScratch struct {
	seg      segmenter.Segmenter
	zwjSeg   segmenter.Segmenter
	runes    []rune
	offsets  []int
	zwjLarge bool
}

var (
	fastClusterScratch atomic.Pointer[clusterScratch]
	clusterScratchPool = sync.Pool{New: func() any { return new(clusterScratch) }}
)

func getClusterScratch() *clusterScratch {
	if sc := fastClusterScratch.Swap(nil); sc != nil {
		return sc
	}
	return clusterScratchPool.Get().(*clusterScratch)
}

func putClusterScratch(sc *clusterScratch) {
	if cap(sc.runes) > maxClusterScratch {
		sc.runes = nil
		sc.seg = segmenter.Segmenter{}
	}
	if cap(sc.offsets) > maxClusterScratch {
		sc.offsets = nil
	}
	if sc.zwjLarge {
		sc.zwjSeg = segmenter.Segmenter{}
		sc.zwjLarge = false
	}
	if fastClusterScratch.CompareAndSwap(nil, sc) {
		return
	}
	clusterScratchPool.Put(sc)
}

// clusterCache holds the cluster boundaries of the strings last stepped
// through: lines, for Next and Prev. An entry holds a copy of its string,
// found again by its contents. Holding the caller's string would keep alive
// the whole text it was cut from, an editor's document, which each keystroke
// copies anew; and a line an edit left alone is found again in the text the
// edit made.
var clusterCache struct {
	mu    sync.Mutex
	cur   map[string][]int
	prev  map[string][]int
	bytes int // text and bounds bytes in cur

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
// len(s), in order. Segmentation runs outside clusterCache.mu so concurrent
// callers never block each other on segmentation.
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

	// One more than the runes is the most bounds there can be, so the
	// slice is allocated once.
	bounds := appendBounds(make([]int, 0, utf8.RuneCountInString(s)+1), s)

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

// appendBounds appends the bounds of s to bounds using a pooled scratch
// segmenter with no global lock held.
func appendBounds(bounds []int, s string) []int {
	var sc *clusterScratch
	defer func() {
		if sc != nil {
			putClusterScratch(sc)
		}
	}()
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
		if sc == nil {
			sc = getClusterScratch()
		}
		// Decode by hand rather than with InitWithString, so that a byte of
		// invalid UTF-8 is one rune and every rune has its offset.
		sc.runes, sc.offsets = sc.runes[:0], sc.offsets[:0]
		for i := start; i < end; {
			r, n := utf8.DecodeRuneInString(s[i:end])
			sc.runes = append(sc.runes, r)
			sc.offsets = append(sc.offsets, i)
			i += n
		}
		sc.seg.Init(sc.runes)
		first := len(bounds)
		for it := sc.seg.GraphemeIterator(); it.Next(); {
			bounds = append(bounds, it.Grapheme().Offset)
		}
		bounds = append(bounds[:first], joinEmojiSequences(sc, sc.runes, bounds[first:])...)
		for k := first; k < len(bounds); k++ {
			bounds[k] = sc.offsets[bounds[k]]
		}
		start = end
	}
	return append(bounds, len(s))
}

// joinEmojiSequences mends the cluster starts of runes, as rune indices,
// that go-text's segmenter (v0.3.5) puts inside an emoji ZWJ sequence: after
// a sequence ends with a pictograph, it does not start a new one at the
// pictograph that follows, so the next "👩🏽‍💻" splits after its joiner
// (UAX #29 GB11). A segmenter started afresh at the cluster before the
// joiner finds the whole sequence.
func joinEmojiSequences(sc *clusterScratch, runes []rune, starts []int) []int {
	out := starts[:0]
	for k := 0; k < len(starts); k++ {
		b := starts[k]
		if len(out) == 0 || b == 0 || runes[b-1] != 0x200D {
			out = append(out, b)
			continue
		}
		from := out[len(out)-1]
		// Bound re-segmentation to a small window around the ZWJ split,
		// doubling only if a single cluster reaches the window edge.
		var end int
		for win := 8; ; win *= 2 {
			m := k
			for m-k < win && m+1 < len(starts) && starts[m+1] > 0 && runes[starts[m+1]-1] == 0x200D {
				m++
			}
			hitCap := m-k == win
			limit := len(runes)
			if m+1 < len(starts) {
				limit = min(starts[m+1]+1, len(runes))
			}
			if limit-from > maxClusterScratch {
				sc.zwjLarge = true
			}
			sc.zwjSeg.Init(runes[from:limit])
			it := sc.zwjSeg.GraphemeIterator()
			it.Next()
			end = from + len(it.Grapheme().Text)
			if !hitCap || limit == len(runes) || end < limit-1 {
				break
			}
		}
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
	return appendBounds(dst, s)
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
	if l := &c.last; len(l.s) == len(s) && unsafe.StringData(l.s) == unsafe.StringData(s) && l.start <= i && i < l.end {
		start, bounds := l.start, l.bounds
		c.mu.Unlock()
		return start, bounds
	}
	start, end := lineAround(s, i)
	sub := s[start:end]
	if bounds, ok := c.cur[sub]; ok {
		c.last = lineEntry{s: s, start: start, end: end, bounds: bounds}
		c.mu.Unlock()
		return start, bounds
	}
	if bounds, ok := c.prev[sub]; ok {
		storeClusterBoundsLocked(sub, bounds)
		c.last = lineEntry{s: s, start: start, end: end, bounds: bounds}
		c.mu.Unlock()
		return start, bounds
	}
	c.mu.Unlock()

	bounds := appendBounds(make([]int, 0, utf8.RuneCountInString(sub)+1), sub)

	c.mu.Lock()
	if existing, ok := c.cur[sub]; ok {
		bounds = existing
	} else {
		storeClusterBoundsLocked(sub, bounds)
	}
	c.last = lineEntry{s: s, start: start, end: end, bounds: bounds}
	c.mu.Unlock()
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
