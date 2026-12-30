// Package textlayout measures and wraps text set in a face: the width of a
// line and of each of its prefixes, lines broken where UAX #14 allows and
// between grapheme clusters when a word is wider than the line, and a line
// cut short with an ellipsis. A face that holds an emoji font (see
// fontsys.EmojiFace) is measured as it draws, each emoji in its own font.
package textlayout

import (
	"iter"
	"math"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/ironpark/ggui/internal/fontsys"
	"github.com/ironpark/ggui/internal/grapheme"
	"github.com/ironpark/ggui/internal/third_party/text"
	"github.com/ironpark/ggui/internal/xutil"
)

var clusterAdvancePool = xutil.Pool[*[]text.ClusterAdvance]{
	New: func() *[]text.ClusterAdvance {
		s := make([]text.ClusterAdvance, 0, 128)
		return &s
	},
}

// Slack is how far past a width a line may reach and still fit in it, in
// the pixels the width is in. A line is measured in the pixels it draws
// in and laid out in logical ones, so a width a layout hands back to the
// text it measured comes back a rounding error short of it whenever the
// display scale is not a power of two: 49.010416 logical pixels at 150%
// are 73.51562499999999 where the line measured 73.515625. Without the
// slack a label that fits its button to the pixel breaks in two. It is
// far below what shows and far above what arithmetic on a layout loses.
const Slack = 1.0 / 1024

// Fits reports whether a line w wide fits in maxW, to within Slack.
func Fits(w, maxW float64) bool { return w <= maxW+Slack }

// Width is how wide s draws in face. s is one line, as Lines yields them:
// the text engine measures a line and stops at the first line break, which
// PrefixWidths and drawing go past.
func Width(s string, face text.Face) float64 {
	// Text with no emoji in it is one run, measured without the iterator,
	// whose closure and sum would go to the heap: wrapping measures a
	// line once a word.
	if f := fontsys.PlainFace(face, s); f != nil {
		return text.AdvanceAt(s, len(s), f)
	}
	width := 0.0
	it := fontsys.NewTextRunIter(s, face)
	for {
		run, f, ok := it.Next()
		if !ok {
			break
		}
		width += text.AdvanceAt(run, len(run), f)
	}
	return width
}

type prefixCluster struct {
	start, end int
	x, w       float64 // width before cluster, and cluster's own advance
}

// PrefixTable stores the sorted, merged per-cluster cumulative advances of one
// shaped line so callers can compute both byte-to-X ([PrefixTable.X]) and
// X-to-grapheme-boundary ([PrefixTable.OffsetAt]) in O(log M) with zero
// closure allocations.
type PrefixTable struct {
	clusters     []prefixCluster
	total        float64
	nonMonotonic bool
}

// NewPrefixTable shapes s once in face and builds a reusable [PrefixTable].
func NewPrefixTable(s string, face text.Face) PrefixTable {
	var cs []prefixCluster
	advP := clusterAdvancePool.Get()
	advs := (*advP)[:0]
	defer func() {
		if cap(advs) <= 4096 {
			*advP = advs[:0]
			clusterAdvancePool.Put(advP)
		}
	}()
	sorted := true
	prevStart := 0
	if plain := fontsys.PlainFace(face, s); plain != nil {
		advs = text.AppendClusterAdvances(advs, s, plain)
		cs = make([]prefixCluster, len(advs))
		for i, g := range advs {
			if g.StartIndexInBytes < prevStart {
				sorted = false
			}
			prevStart = g.StartIndexInBytes
			cs[i] = prefixCluster{start: g.StartIndexInBytes, end: g.EndIndexInBytes, w: g.AdvanceX}
		}
	} else {
		off := 0
		it := fontsys.NewTextRunIter(s, face)
		for {
			run, f, ok := it.Next()
			if !ok {
				break
			}
			advs = text.AppendClusterAdvances(advs[:0], run, f)
			cs = slices.Grow(cs, len(advs))
			for _, g := range advs {
				st := off + g.StartIndexInBytes
				if st < prevStart {
					sorted = false
				}
				prevStart = st
				cs = append(cs, prefixCluster{start: st, end: off + g.EndIndexInBytes, w: g.AdvanceX})
			}
			off += len(run)
		}
	}
	// Glyphs come in visual order and a cluster may have several; put
	// them in the order of the text, one entry a cluster.
	if !sorted {
		slices.SortStableFunc(cs, func(a, b prefixCluster) int { return a.start - b.start })
	}
	merged := cs[:0]
	x := 0.0
	nonMonotonic := false
	for _, c := range cs {
		if n := len(merged); n > 0 && merged[n-1].start == c.start {
			merged[n-1].w += c.w
		} else {
			c.x = x
			merged = append(merged, c)
		}
		x += c.w
	}
	for _, c := range merged {
		if c.w < 0 {
			nonMonotonic = true
			break
		}
	}
	return PrefixTable{clusters: merged, total: x, nonMonotonic: nonMonotonic}
}

// Total returns the total advance width of the line.
func (t PrefixTable) Total() float64 { return t.total }

// X returns the width of s[:b] for byte offset b. An offset inside a glyph
// cluster (such as a ligature) receives its proportional rune share.
func (t PrefixTable) X(s string, b int) float64 {
	lo, hi := 0, len(t.clusters)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if t.clusters[mid].end > b {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	if lo == len(t.clusters) {
		return t.total
	}
	c := t.clusters[lo]
	if b <= c.start {
		return c.x
	}
	return c.x + c.w*float64(utf8.RuneCountInString(s[c.start:b]))/float64(utf8.RuneCountInString(s[c.start:c.end]))
}

// OffsetAt returns the grapheme boundary in s whose X(s, pos) is nearest x,
// breaking equal-distance ties in favor of the earlier boundary. Runs in
// O(log M) for monotonic advances.
func (t PrefixTable) OffsetAt(s string, x float64) int {
	if len(s) == 0 {
		return 0
	}
	if t.nonMonotonic || len(t.clusters) == 0 {
		best, bestDist := 0, math.Inf(1)
		for pos := 0; ; pos = grapheme.Next(s, pos) {
			d := math.Abs(t.X(s, pos) - x)
			if d < bestDist {
				best, bestDist = pos, d
			}
			if pos >= len(s) {
				break
			}
		}
		return best
	}
	if x <= 0 {
		return 0
	}
	// Binary search for the first cluster whose right edge reaches x.
	lo, hi := 0, len(t.clusters)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if t.clusters[mid].x+t.clusters[mid].w >= x {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	var startByte, endByte int
	if lo >= len(t.clusters) {
		// x >= t.total: walk back across any trailing zero-width clusters so
		// ties pick the earliest grapheme boundary with X == t.total.
		k := len(t.clusters) - 1
		for k > 0 && t.clusters[k].x == t.total {
			k--
		}
		startByte = t.clusters[k].start
		endByte = len(s)
	} else {
		// Step back over any adjacent zero-width clusters sharing clusters[lo].x.
		k := lo
		baseX := t.clusters[lo].x
		for k > 0 && t.clusters[k-1].x == baseX {
			k--
		}
		startByte = t.clusters[k].start
		endByte = t.clusters[lo].end
	}
	if startByte > len(s) {
		startByte = len(s)
	}
	if endByte > len(s) {
		endByte = len(s)
	}
	// Snap startByte back to a grapheme boundary, and step back over any
	// preceding grapheme boundary with the exact same X value.
	pos := startByte
	if pos > 0 && !isGraphemeBoundary(s, pos) {
		pos = grapheme.Prev(s, pos)
	}
	posX := t.X(s, pos)
	for pos > 0 {
		prev := grapheme.Prev(s, pos)
		if t.X(s, prev) != posX {
			break
		}
		pos = prev
	}
	best, bestDist := pos, math.Abs(posX-x)
	for pos < len(s) {
		next := grapheme.Next(s, pos)
		nx := t.X(s, next)
		d := math.Abs(nx - x)
		if d < bestDist {
			best, bestDist = next, d
		}
		pos = next
		if pos >= endByte && nx >= x {
			break
		}
	}
	return best
}

// PrefixWidths shapes s once and returns the width of s[:b] for any byte
// offset b on a rune boundary, which measuring each prefix would shape
// once per offset. An offset inside a glyph cluster, a ligature say, gets
// the share of the cluster's width that the runes before it have.
func PrefixWidths(s string, face text.Face) func(b int) float64 {
	tbl := NewPrefixTable(s, face)
	return func(b int) float64 { return tbl.X(s, b) }
}

// Wrap breaks s into lines no wider than maxW. Hard line breaks are
// kept; soft breaks fall where UAX #14 allows, or between grapheme clusters
// when a single word is wider than the line.
func Wrap(s string, face text.Face, maxW float64) []string {
	var out []string
	for _, para := range Lines(s) {
		out = append(out, wrapLine(para, face, maxW)...)
	}
	return out
}

// WrapLimit breaks s into lines no wider than maxW, stopping as soon as a
// (maxLines+1)-th line is known to exist. When maxLines > 0 and s would wrap
// into more than maxLines lines, it returns the first maxLines lines and
// truncated=true; otherwise it returns all lines and truncated=false. When
// maxLines <= 0, WrapLimit wraps all of s like Wrap and returns truncated=false.
func WrapLimit(s string, face text.Face, maxW float64, maxLines int) ([]string, bool) {
	if maxLines <= 0 || maxLines > len(s) {
		return Wrap(s, face, maxW), false
	}
	if !(maxW > 0) {
		out := make([]string, 0, min(maxLines, 16))
		for start := 0; ; {
			end, n := grapheme.NextLineBreak(s, start)
			out = append(out, s[start:end])
			if len(out) == maxLines {
				return out, n > 0
			}
			if n == 0 {
				return out, false
			}
			start = end + n
		}
	}
	var spanBuf [16]Span
	spans, truncated := WrapSpansByLimitInto(spanBuf[:0], s, func(a, b int) float64 { return Width(s[a:b], face) }, maxW, maxLines)
	lines := make([]string, len(spans))
	for i, sp := range spans {
		lines[i] = s[sp.Start:sp.End]
	}
	return lines, truncated
}

// wrapLine wraps a line without hard breaks as wrapParagraph does, the
// spaces a break falls on left out.
func wrapLine(line string, face text.Face, maxW float64) []string {
	spans := wrapParagraph(line, func(a, b int) float64 { return Width(line[a:b], face) }, maxW)
	lines := make([]string, len(spans))
	for i, sp := range spans {
		lines[i] = line[sp.Start:sp.End]
	}
	return lines
}

// Ellipsis ends a line cut short.
const Ellipsis = "…"

// Ellipsize cuts s at a grapheme boundary and ends it with "…", so that it
// fits in maxW. When cut is false, s that already fits comes back whole.
// Spaces before the cut go, and the ellipsis is all that is left when not
// even one grapheme fits beside it.
func Ellipsize(s string, face text.Face, maxW float64, cut bool) string {
	if !cut && Fits(Width(s, face), maxW) {
		return s
	}
	keep := EllipsizeBy(s, 0, len(s), PrefixWidths(s, face), maxW-Width(Ellipsis, face))
	return strings.TrimRight(s[:keep], " \t") + Ellipsis
}

// EllipsizeBy returns where s[a:b] ends so that it fits in room, at a
// grapheme boundary of s, width(x) measuring s[a:x].
func EllipsizeBy(s string, a, b int, width func(int) float64, room float64) int {
	if a >= b || math.IsNaN(room) {
		return a
	}
	if isGraphemeBoundary(s, a) && isGraphemeBoundary(s, b) {
		if isASCII(s[a:b]) {
			lo, hi := a, b
			loW, hiW := 0.0, math.Inf(1)
			monotonic := true
			for lo < hi {
				mid := int(uint(lo+hi+1) >> 1)
				if mid < b && s[mid] == '\n' && mid > a && s[mid-1] == '\r' {
					if mid-1 == lo {
						if mid+1 <= hi {
							mid++
						} else {
							break
						}
					} else {
						mid--
					}
				}
				w := width(mid)
				if w < loW-Slack || w > hiW+Slack {
					monotonic = false
					break
				}
				if Fits(w, room) {
					lo, loW = mid, w
				} else {
					hi, hiW = mid-1, w
					if hi > a && s[hi] == '\n' && s[hi-1] == '\r' {
						hi--
					}
				}
			}
			if monotonic {
				return lo
			}
		} else {
			bounds := grapheme.Bounds(s[a:b])
			lo, hi := 0, len(bounds)-1
			loW, hiW := 0.0, math.Inf(1)
			monotonic := true
			for lo < hi {
				mid := int(uint(lo+hi+1) >> 1)
				w := width(a + bounds[mid])
				if w < loW-Slack || w > hiW+Slack {
					monotonic = false
					break
				}
				if Fits(w, room) {
					lo, loW = mid, w
				} else {
					hi, hiW = mid-1, w
				}
			}
			if monotonic {
				return a + bounds[lo]
			}
		}
	}
	keep := a
	for i := a; i < b; {
		end := grapheme.Next(s, i)
		if end > b || !Fits(width(end), room) {
			break
		}
		keep, i = end, end
	}
	return keep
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
		if (loadLE64(s, i)|loadLE64(s, i+8))&0x8080808080808080 != 0 {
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

func isGraphemeBoundary(s string, i int) bool {
	if i <= 0 || i >= len(s) {
		return true
	}
	if s[i-1] < utf8.RuneSelf && s[i] < utf8.RuneSelf {
		return !(s[i-1] == '\r' && s[i] == '\n')
	}
	return grapheme.Next(s, grapheme.Prev(s, i)) == i
}

// Span is one drawn line of a wrapped string as byte offsets: the text
// drawn is s[start:end]. A hard line break or the spaces a soft break fell
// on sit between one span's end and the next one's start.
type Span struct{ Start, End int }

// WrapSpans is Wrap for an editor: the same breaks, as offsets into s
// rather than copies, so a caret position maps to a line and back.
func WrapSpans(s string, face text.Face, maxW float64) []Span {
	return WrapSpansBy(s, func(a, b int) float64 { return Width(s[a:b], face) }, maxW)
}

// WrapSpansBy is WrapSpans with width measuring s[a:b] however the caller
// draws it, so text in several styles wraps as one paragraph.
func WrapSpansBy(s string, width func(a, b int) float64, maxW float64) []Span {
	return WrapSpansByInto(nil, s, width, maxW)
}

// WrapSpansByInto is WrapSpansBy appending directly into dst[:0], reusing
// its backing array when capacity permits.
func WrapSpansByInto(dst []Span, s string, width func(a, b int) float64, maxW float64) []Span {
	out := dst[:0]
	for start := 0; ; {
		end, n := grapheme.NextLineBreak(s, start)
		out = wrapParagraphInto(out, s[start:end], start, width, maxW)
		if n == 0 {
			return out
		}
		start = end + n
	}
}

// WrapSpansLimit is WrapSpans stopping as soon as a (maxLines+1)-th line is
// known to exist. When maxLines <= 0, all spans are returned with truncated=false.
func WrapSpansLimit(s string, face text.Face, maxW float64, maxLines int) ([]Span, bool) {
	return WrapSpansByLimit(s, func(a, b int) float64 { return Width(s[a:b], face) }, maxW, maxLines)
}

// WrapSpansByLimit is WrapSpansBy stopping as soon as a (maxLines+1)-th line
// is known to exist. When maxLines <= 0, all spans are returned with truncated=false.
func WrapSpansByLimit(s string, width func(a, b int) float64, maxW float64, maxLines int) ([]Span, bool) {
	return WrapSpansByLimitInto(nil, s, width, maxW, maxLines)
}

// WrapSpansByLimitInto appends up to maxLines spans of s into dst[:0],
// stopping as soon as a (maxLines+1)-th line is known to exist and returning
// truncated=true. When maxLines <= 0, all spans are returned with truncated=false.
func WrapSpansByLimitInto(dst []Span, s string, width func(a, b int) float64, maxW float64, maxLines int) ([]Span, bool) {
	if maxLines <= 0 || maxLines > len(s) {
		return WrapSpansByInto(dst, s, width, maxW), false
	}
	out := dst[:0]
	for start := 0; ; {
		end, n := grapheme.NextLineBreak(s, start)
		out = wrapParagraphLimitInto(out, s[start:end], start, width, maxW, maxLines)
		if len(out) > maxLines {
			return out[:maxLines], true
		}
		if len(out) == maxLines {
			return out, n > 0
		}
		if n == 0 {
			return out, false
		}
		start = end + n
	}
}

// Lines yields the hard lines of s, each without its line break, and the
// offset in s where it starts: one empty line for an empty s, and an empty
// last line after a line break that ends s, as a caret can stand there.
//
// A line ends at each line break grapheme.LineBreak finds, so no line
// holds one: what measures a line and what draws it are given text of one
// line, and agree about it.
func Lines(s string) iter.Seq2[int, string] {
	return func(yield func(int, string) bool) {
		for start := 0; ; {
			end, n := grapheme.NextLineBreak(s, start)
			if !yield(start, s[start:end]) || n == 0 {
				return
			}
			start = end + n
		}
	}
}

// OneLine is s for a surface that shows one line, a label or a field of a
// single line: each hard line break is one space, which is what joining
// the lines would leave between them, and what is measured, drawn and cut
// short is then the same line. s without a line break comes back as it is.
func OneLine(s string) string {
	at, n := grapheme.NextLineBreak(s, 0)
	if n == 0 {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	from := 0
	for ; n > 0; at, n = grapheme.NextLineBreak(s, from) {
		b.WriteString(s[from:at])
		b.WriteByte(' ')
		from = at + n
	}
	b.WriteString(s[from:])
	return b.String()
}

// OneLineMap maps the byte offsets of a text to those of OneLine of it and
// back: they differ past a line break longer than the space it is shown
// as, a "\r\n" or one of the breaks of two and three bytes. The zero value
// maps a text with none, each offset to itself.
type OneLineMap struct {
	breaks []longBreak
}

// longBreak is a line break of more than a byte: where it starts in the
// text, how long it is, and how many bytes shorter the line is than the
// text up to it.
type longBreak struct{ at, n, saved int }

// MapOneLine returns the map from s to OneLine(s), kept in m's memory.
func MapOneLine(s string, m OneLineMap) OneLineMap {
	m.breaks = m.breaks[:0]
	saved := 0
	for at, n := grapheme.NextLineBreak(s, 0); n > 0; at, n = grapheme.NextLineBreak(s, at+n) {
		if n > 1 {
			m.breaks = append(m.breaks, longBreak{at, n, saved})
			saved += n - 1
		}
	}
	return m
}

// To returns the offset in the line of the offset b in the text. An
// offset inside a line break is the break's start.
func (m OneLineMap) To(b int) int {
	// The breaks that start before b.
	i := sort.Search(len(m.breaks), func(i int) bool { return m.breaks[i].at >= b })
	if i == 0 {
		return b
	}
	k := m.breaks[i-1]
	if b < k.at+k.n {
		return k.at - k.saved
	}
	return b - k.saved - (k.n - 1)
}

// From returns the offset in the text of the offset d in the line, the
// inverse of To: the end of a line break for the offset after its space.
func (m OneLineMap) From(d int) int {
	// The breaks whose space starts before d.
	i := sort.Search(len(m.breaks), func(i int) bool { return m.breaks[i].at-m.breaks[i].saved >= d })
	if i == 0 {
		return d
	}
	k := m.breaks[i-1]
	return d + k.saved + (k.n - 1)
}

// Identity reports whether m maps every offset to itself.
func (m OneLineMap) Identity() bool { return len(m.breaks) == 0 }

// LineCount returns how many hard lines s has: one more than its line
// breaks.
func LineCount(s string) int {
	lines := 1
	for at, n := grapheme.NextLineBreak(s, 0); n > 0; at, n = grapheme.NextLineBreak(s, at+n) {
		lines++
	}
	return lines
}

type wrapWord struct{ start, end int }

const maxPooledWrapWords = 16384

var wrapWordPool = xutil.Pool[*[]wrapWord]{
	New: func() *[]wrapWord {
		s := make([]wrapWord, 0, 256)
		return &s
	},
}

// wrapParagraph wraps text without hard breaks, width measuring p[a:b]:
// greedily at the break opportunities of UAX #14, and between grapheme
// clusters when a word alone is wider than maxW. The spaces before a soft
// break end no line: they lie between it and the next.
func wrapParagraph(p string, width func(a, b int) float64, maxW float64) []Span {
	return wrapParagraphInto(nil, p, 0, width, maxW)
}

// wrapParagraphInto wraps p (located at byte offset base in the caller's
// string, with width taking offsets in the caller's string) and appends the
// resulting spans directly into dst.
func wrapParagraphInto(dst []Span, p string, base int, width func(a, b int) float64, maxW float64) []Span {
	return wrapParagraphLimitInto(dst, p, base, width, maxW, 0)
}

// wrapParagraphLimitInto is wrapParagraphInto stopping once maxLines > 0 and
// len(dst) > maxLines (indicating at least one more line exists beyond maxLines).
func wrapParagraphLimitInto(dst []Span, p string, base int, width func(a, b int) float64, maxW float64, maxLines int) []Span {
	if !(maxW > 0) {
		return append(dst, Span{base, base + len(p)})
	}
	n := headEnd(p)
	w := width(base, base+n)
	// Lines get wider as text goes on, and a head cut from the rest is as
	// wide as in it but for a letter or two that join or kern across the
	// cut: one wider than a line by a quarter says that p does not fit.
	if n < len(p) && !(w > 1.25*maxW) {
		n, w = len(p), width(base, base+len(p))
	}
	if n == len(p) && Fits(w, maxW) {
		return append(dst, Span{base, base + len(p)})
	}
	bytesPerPx := 0.0
	if w > 0 && !math.IsInf(w, 0) {
		bytesPerPx = float64(n) / w
	}
	return wrapWideLimitInto(dst, p, base, width, maxW, bytesPerPx, maxLines)
}

// headBytes is how much of a long paragraph wrapParagraph measures first.
const headBytes = 256

// headEnd returns where the head of p ends, which wrapParagraph measures to
// learn that p is wider than a line: at p's end when p is short. Measuring
// all of a long paragraph would shape it once for that alone, and keep it
// shaped beside its lines.
//
// The head ends before a space, where letters neither join nor kern to
// speak of, or in text without them between two grapheme clusters: part of
// a cluster can be wider than the whole, as an emoji cut from its sequence.
func headEnd(p string) int {
	if len(p) < 2*headBytes {
		return len(p)
	}
	if n := strings.LastIndexByte(p[:headBytes], ' '); n > 0 {
		return n
	}
	n := headBytes
	for n > 0 && !utf8.RuneStart(p[n]) {
		n--
	}
	return grapheme.Prev(p[:n], n)
}

// wrapWide is wrapParagraph for text known to be wider than maxW, of about
// bytesPerPx bytes to a pixel, or 0 when that is not known.
func wrapWide(p string, width func(a, b int) float64, maxW, bytesPerPx float64) []Span {
	return wrapWideInto(nil, p, 0, width, maxW, bytesPerPx)
}

func putWrapWords(pooled *[]wrapWord, words []wrapWord) {
	if pooled != nil && cap(words) <= maxPooledWrapWords {
		*pooled = words[:0]
		wrapWordPool.Put(pooled)
	}
}

// wrapWideInto is wrapParagraphInto for text known to be wider than maxW, of
// about bytesPerPx bytes to a pixel, or 0 when that is not known.
func wrapWideInto(dst []Span, p string, base int, width func(a, b int) float64, maxW, bytesPerPx float64) []Span {
	return wrapWideLimitInto(dst, p, base, width, maxW, bytesPerPx, 0)
}

func wrapWideLimitInto(dst []Span, p string, base int, width func(a, b int) float64, maxW, bytesPerPx float64, maxLines int) []Span {
	var breaks []int
	if maxLines > 0 && len(p) >= 2048 {
		rem := maxLines - len(dst)
		estLineBytes := 256
		if bytesPerPx > 0 && maxW > 0 {
			est := maxW * bytesPerPx
			if est >= float64(len(p)/4) {
				estLineBytes = len(p)
			} else if est >= 1 {
				estLineBytes = int(est)
			}
		}
		cut := len(p)
		if rem >= 0 && estLineBytes < len(p)/4 {
			if limit := len(p) / (estLineBytes * 4); limit > 2 && rem < limit-2 {
				cut = max(1024, (rem+2)*estLineBytes*2)
			}
		}
		if cached, hit := lineBreaksCached(p); hit {
			breaks = cached
			if len(breaks) > 64 && cut < len(p)/2 {
				if out, ok := tryWrapPrefixBreaks(dst, p, base, breaks, cut, width, maxW, bytesPerPx, maxLines); ok {
					return out
				}
			}
		} else if cut < len(p)/2 {
			sc := lineBreakPool.Get().(*lineBreakScratch)
			prefixBreaks := appendLineBreaksPrefix(sc.breaks[:0], p, cut)
			out, ok := tryWrapPrefixBreaks(dst, p, base, prefixBreaks, len(p), width, maxW, bytesPerPx, maxLines)
			if cap(prefixBreaks) <= maxLineBreakScratch {
				sc.breaks = prefixBreaks[:0]
			} else {
				sc.breaks = nil
			}
			lineBreakPool.Put(sc)
			if ok {
				return out
			}
		}
	}
	if breaks == nil {
		breaks = lineBreaks(p)
	}
	if len(breaks) <= 4 {
		return wrapParagraphLinearLimitInto(dst, p, base, breaks, width, maxW, bytesPerPx, maxLines)
	}
	var wordBuf [64]wrapWord
	var words []wrapWord
	var pooled *[]wrapWord
	var pooledWords []wrapWord
	if len(breaks) > len(wordBuf) {
		pooled = wrapWordPool.Get()
		pooledWords = slices.Grow((*pooled)[:0], len(breaks))
		wstart := 0
		for _, brk := range breaks {
			wend := brk
			for wend > wstart && (p[wend-1] == ' ' || p[wend-1] == '\t') {
				wend--
			}
			if wend > wstart {
				pooledWords = append(pooledWords, wrapWord{wstart, wend})
			}
			wstart = brk
		}
		words = pooledWords
	} else {
		nStack := 0
		wstart := 0
		for _, brk := range breaks {
			wend := brk
			for wend > wstart && (p[wend-1] == ' ' || p[wend-1] == '\t') {
				wend--
			}
			if wend > wstart {
				wordBuf[nStack] = wrapWord{wstart, wend}
				nStack++
			}
			wstart = brk
		}
		words = wordBuf[:nStack]
	}
	if len(words) == 0 {
		putWrapWords(pooled, pooledWords)
		if len(p) > 0 {
			dst, lineStart := breakWordLimitInto(p, base, 0, len(p), width, maxW, dst, bytesPerPx, maxLines)
			return append(dst, Span{base + lineStart, base + len(p)})
		}
		return append(dst, Span{base, base})
	}
	est := 4
	if bytesPerPx > 0 && maxW > 0 {
		if e := int(float64(len(p))/(maxW*bytesPerPx)*1.2) + 4; e > est {
			est = min(e, len(words)+1)
		}
	}
	if maxLines > 0 {
		if rem := maxLines + 1 - len(dst); rem < est {
			est = max(rem, 0)
		}
	}
	dst = slices.Grow(dst, est)
	dst, _ = wrapWordsLimitInto(dst, p, base, words, width, maxW, bytesPerPx, maxLines, false)
	putWrapWords(pooled, pooledWords)
	return dst
}

// tryWrapPrefixBreaks attempts to wrap up to maxLines using only the prefix of
// breaks at or before maxBrk. If the prefix runs out before proving truncation
// (more than maxLines lines), it returns (dst, false) so the caller falls back
// to the full paragraph breaks.
func tryWrapPrefixBreaks(dst []Span, p string, base int, breaks []int, maxBrk int, width func(a, b int) float64, maxW, bytesPerPx float64, maxLines int) ([]Span, bool) {
	var wordBuf [64]wrapWord
	nStack := 0
	var pooled *[]wrapWord
	var pooledWords []wrapWord
	wstart := 0
	for _, brk := range breaks {
		if brk > maxBrk {
			break
		}
		wend := brk
		for wend > wstart && (p[wend-1] == ' ' || p[wend-1] == '\t') {
			wend--
		}
		if wend > wstart {
			if pooled == nil {
				if nStack < len(wordBuf) {
					wordBuf[nStack] = wrapWord{wstart, wend}
					nStack++
				} else {
					pooled = wrapWordPool.Get()
					pooledWords = append((*pooled)[:0], wordBuf[:]...)
					pooledWords = append(pooledWords, wrapWord{wstart, wend})
				}
			} else {
				pooledWords = append(pooledWords, wrapWord{wstart, wend})
			}
		}
		wstart = brk
	}
	words := wordBuf[:nStack]
	if pooled != nil {
		words = pooledWords
	}
	if len(words) < 5 {
		putWrapWords(pooled, pooledWords)
		return dst, false
	}
	if rem := maxLines + 1 - len(dst); rem > 0 {
		dst = slices.Grow(dst, min(rem, 16))
	}
	out, ok := wrapWordsLimitInto(dst, p, base, words, width, maxW, bytesPerPx, maxLines, true)
	putWrapWords(pooled, pooledWords)
	return out, ok
}

// wrapWordsLimitInto wraps words of p into dst. When prefix is true, words is a
// strict prefix of p's words; if wrapping reaches the end of words without
// already having emitted maxLines lines with more text remaining, ok is false
// and dst is rolled back to its original length.
func wrapWordsLimitInto(dst []Span, p string, base int, words []wrapWord, width func(a, b int) float64, maxW, bytesPerPx float64, maxLines int, prefix bool) ([]Span, bool) {
	origLen := len(dst)
	lineStart, lineEnd := 0, 0
	for i := 0; i < len(words); {
		if lineEnd > lineStart {
			if !Fits(width(base+lineStart, base+words[i].end), maxW) {
				dst = append(dst, Span{base + lineStart, base + lineEnd})
				if maxLines > 0 && len(dst) >= maxLines {
					return append(dst, Span{base + words[i].start, base + words[i].end}), true
				}
				lineStart, lineEnd = words[i].start, words[i].start
				continue
			}
			j := fitWords(base, lineStart, words, i, width, maxW, &bytesPerPx)
			if j < i {
				j = i
			}
			if prefix && j >= len(words)-1 {
				return dst[:origLen], false
			}
			lineEnd = words[j].end
			i = j + 1
			if i < len(words) {
				dst = append(dst, Span{base + lineStart, base + lineEnd})
				if maxLines > 0 && len(dst) >= maxLines {
					return append(dst, Span{base + words[i].start, base + words[i].end}), true
				}
				lineStart, lineEnd = words[i].start, words[i].start
			}
			continue
		}
		j := fitWords(base, lineStart, words, i, width, maxW, &bytesPerPx)
		if j < 0 {
			dst, lineStart = breakWordLimitInto(p, base, lineStart, words[i].end, width, maxW, dst, bytesPerPx, maxLines)
			if maxLines > 0 && len(dst) >= maxLines {
				return append(dst, Span{base + lineStart, base + words[i].end}), true
			}
			lineEnd = words[i].end
			i++
			continue
		}
		if prefix && j >= len(words)-1 {
			return dst[:origLen], false
		}
		lineEnd = words[j].end
		i = j + 1
		if i < len(words) {
			dst = append(dst, Span{base + lineStart, base + lineEnd})
			if maxLines > 0 && len(dst) >= maxLines {
				return append(dst, Span{base + words[i].start, base + words[i].end}), true
			}
			lineStart, lineEnd = words[i].start, words[i].start
		}
	}
	if prefix {
		return dst[:origLen], false
	}
	return append(dst, Span{base + lineStart, base + lineEnd}), true
}

// fitWords finds the largest word index j in [i, len(words)-1] such that
// Fits(width(base+lineStart, base+words[j].end), maxW), or -1 if words[i] does not fit.
// It uses bytesPerPx to jump straight to the expected break point, then
// gallops and binary-searches around it, verifying exact width at the boundary.
func fitWords(base, lineStart int, words []wrapWord, i int, width func(a, b int) float64, maxW float64, bytesPerPx *float64) int {
	n := len(words)
	g := i
	if *bytesPerPx > 0 {
		target := lineStart + int(maxW*(*bytesPerPx))
		k := sort.Search(n-i, func(d int) bool { return words[i+d].end > target })
		if k > 0 {
			g = i + k - 1
		}
	}
	w := width(base+lineStart, base+words[g].end)
	if w > 0 && !math.IsInf(w, 0) {
		*bytesPerPx = float64(words[g].end-lineStart) / w
	}
	if Fits(w, maxW) {
		lo := g
		step := 1
		for lo+1 < n {
			probe := min(lo+step, n-1)
			pw := width(base+lineStart, base+words[probe].end)
			if !Fits(pw, maxW) {
				hi := probe
				for lo+1 < hi {
					mid := int(uint(lo+hi) >> 1)
					if Fits(width(base+lineStart, base+words[mid].end), maxW) {
						lo = mid
					} else {
						hi = mid
					}
				}
				return lo
			}
			if pw > 0 && !math.IsInf(pw, 0) {
				*bytesPerPx = float64(words[probe].end-lineStart) / pw
			}
			lo = probe
			step *= 2
		}
		return lo
	}
	if g == i {
		return -1
	}
	hi := g
	step := 1
	for hi > i {
		probe := max(hi-step, i)
		pw := width(base+lineStart, base+words[probe].end)
		if Fits(pw, maxW) {
			if pw > 0 && !math.IsInf(pw, 0) {
				*bytesPerPx = float64(words[probe].end-lineStart) / pw
			}
			lo := probe
			for lo+1 < hi {
				mid := int(uint(lo+hi) >> 1)
				if Fits(width(base+lineStart, base+words[mid].end), maxW) {
					lo = mid
				} else {
					hi = mid
				}
			}
			return lo
		}
		hi = probe
		step *= 2
	}
	return -1
}

func wrapParagraphLinear(p string, breaks []int, width func(a, b int) float64, maxW float64) []Span {
	return wrapParagraphLinearInto(nil, p, 0, breaks, width, maxW, 0)
}

func wrapParagraphLinearInto(dst []Span, p string, base int, breaks []int, width func(a, b int) float64, maxW, bytesPerPx float64) []Span {
	return wrapParagraphLinearLimitInto(dst, p, base, breaks, width, maxW, bytesPerPx, 0)
}

func wrapParagraphLinearLimitInto(dst []Span, p string, base int, breaks []int, width func(a, b int) float64, maxW, bytesPerPx float64, maxLines int) []Span {
	startLen := len(dst)
	lineStart, lineEnd := 0, 0
	wstart := 0
	for _, brk := range breaks {
		wend := brk
		for wend > wstart && (p[wend-1] == ' ' || p[wend-1] == '\t') {
			wend--
		}
		start := wstart
		wstart = brk
		if wend == start {
			continue // spaces alone, before the first word
		}
		w := width(base+lineStart, base+wend)
		if lineEnd > lineStart && !Fits(w, maxW) {
			dst = append(dst, Span{base + lineStart, base + lineEnd})
			if maxLines > 0 && len(dst) >= maxLines {
				return append(dst, Span{base + start, base + wend})
			}
			lineStart = start
			w = width(base+lineStart, base+wend)
		}
		if Fits(w, maxW) {
			lineEnd = wend
			continue
		}
		dst, lineStart = breakWordLimitInto(p, base, lineStart, wend, width, maxW, dst, bytesPerPx, maxLines)
		if maxLines > 0 && len(dst) >= maxLines {
			return append(dst, Span{base + lineStart, base + wend})
		}
		lineEnd = wend
	}
	if len(dst) == startLen && lineEnd == 0 && len(p) > 0 {
		dst, lineStart = breakWordLimitInto(p, base, 0, len(p), width, maxW, dst, bytesPerPx, maxLines)
		if maxLines > 0 && len(dst) >= maxLines {
			return append(dst, Span{base + lineStart, base + len(p)})
		}
		lineEnd = len(p)
	}
	return append(dst, Span{base + lineStart, base + lineEnd})
}

// breakWord breaks p[lineStart:wend], a word too wide for a line, between
// grapheme clusters, appending each full line to lines, and returns them
// and where the last, which may take more words, starts. A line ends
// before the first cluster that takes it past maxW, and holds one cluster
// at least.
func breakWord(p string, lineStart, wend int, width func(a, b int) float64, maxW float64, lines []Span) ([]Span, int) {
	return breakWordLimitInto(p, 0, lineStart, wend, width, maxW, lines, 0, 0)
}

func breakWordLimitInto(p string, base, lineStart, wend int, width func(a, b int) float64, maxW float64, lines []Span, bytesPerPx float64, maxLines int) ([]Span, int) {
	wordBase := lineStart
	word := p[wordBase:wend]
	if bytesPerPx > 0 && maxW > 0 {
		if est := int(float64(len(word))/(maxW*bytesPerPx)) + 2; est > 4 {
			est = min(est, len(word)+1)
			if maxLines > 0 {
				if rem := maxLines + 1 - len(lines); rem < est {
					est = max(rem, 0)
				}
			}
			lines = slices.Grow(lines, est)
		}
	}
	// Fast path for pure ASCII without CR: every byte is one grapheme cluster,
	// avoiding grapheme.Bounds's mutex and clusterCache allocation.
	if isASCII(word) && strings.IndexByte(word, '\r') < 0 {
		end := wend - wordBase
		for k := 1; k < end; {
			first, step := end, 1
			for k < end {
				probe := min(k+step-1, end-1)
				if !Fits(width(base+lineStart, base+wordBase+probe+1), maxW) {
					lo, hi := k, probe
					for lo < hi {
						mid := int(uint(lo+hi) >> 1)
						if !Fits(width(base+lineStart, base+wordBase+mid+1), maxW) {
							hi = mid
						} else {
							lo = mid + 1
						}
					}
					first = lo
					break
				}
				k, step = probe+1, step*2
			}
			if first == end {
				break
			}
			atFirst := wordBase + first
			lines = append(lines, Span{base + lineStart, base + atFirst})
			lineStart, k = atFirst, first+1
			if maxLines > 0 && len(lines) >= maxLines {
				return lines, lineStart
			}
		}
		return lines, lineStart
	}

	// Incremental grapheme segmentation for bounded long non-ASCII words so
	// MaxLines never scans tens of thousands of clusters past the cut point.
	if maxLines > 0 && len(word) > 2048 {
		var stackBounds [128]int
		bounds := append(stackBounds[:0], 0)
		pos := 0
		ensure := func(idx int) int {
			for len(bounds) <= idx && pos < len(word) {
				pos = grapheme.Next(word, pos)
				bounds = append(bounds, pos)
			}
			return len(bounds) - 1
		}
		for k := 1; ensure(k+1) >= k+1; {
			first, step := -1, 1
			for {
				probe := k + step - 1
				avail := ensure(probe + 1)
				if avail < k+1 {
					break
				}
				if probe+1 > avail {
					probe = avail - 1
				}
				if !Fits(width(base+lineStart, base+wordBase+bounds[probe+1]), maxW) {
					lo, hi := k, probe
					for lo < hi {
						mid := int(uint(lo+hi) >> 1)
						if !Fits(width(base+lineStart, base+wordBase+bounds[mid+1]), maxW) {
							hi = mid
						} else {
							lo = mid + 1
						}
					}
					first = lo
					break
				}
				if probe+1 == avail && pos >= len(word) {
					break
				}
				k, step = probe+1, step*2
			}
			if first < 0 {
				break
			}
			atFirst := wordBase + bounds[first]
			lines = append(lines, Span{base + lineStart, base + atFirst})
			lineStart, k = atFirst, first+1
			if len(lines) >= maxLines {
				return lines, lineStart
			}
		}
		return lines, lineStart
	}

	// The word's clusters alone, as offsets from its start, wordBase: the
	// whole paragraph's would cost each long word in it the paragraph.
	bounds := grapheme.Bounds(word)
	end := len(bounds) - 1 // the lines end before cluster end, the word's end
	for k := 1; k < end; {
		// Every candidate before k fits; find the first that does not.
		first, step := end, 1
		for k < end {
			probe := min(k+step-1, end-1)
			if !Fits(width(base+lineStart, base+wordBase+bounds[probe+1]), maxW) {
				lo, hi := k, probe
				for lo < hi {
					mid := int(uint(lo+hi) >> 1)
					if !Fits(width(base+lineStart, base+wordBase+bounds[mid+1]), maxW) {
						hi = mid
					} else {
						lo = mid + 1
					}
				}
				first = lo
				break
			}
			k, step = probe+1, step*2
		}
		if first == end {
			break
		}
		atFirst := wordBase + bounds[first]
		lines = append(lines, Span{base + lineStart, base + atFirst})
		lineStart, k = atFirst, first+1
		if maxLines > 0 && len(lines) >= maxLines {
			return lines, lineStart
		}
	}
	return lines, lineStart
}

// BreakSpans splits s at its line breaks only.
func BreakSpans(s string) []Span {
	spans := make([]Span, 0, LineCount(s))
	for start, line := range Lines(s) {
		spans = append(spans, Span{start, start + len(line)})
	}
	return spans
}

// LineOf returns the index of the span that holds byte offset pos: the
// last one starting at or before it.
func LineOf(spans []Span, pos int) int {
	i := sort.Search(len(spans), func(i int) bool { return spans[i].Start > pos })
	return max(i-1, 0)
}
