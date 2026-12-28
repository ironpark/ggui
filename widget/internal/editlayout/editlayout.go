// Package editlayout is the layout behind widget.TextInput: its text cut
// into lines, wrapped to a width or broken at line breaks only, and each
// line holding right-to-left text laid out in visual order. It is kept by
// hard line inside a [sumtree.LineTree], so an edit wraps only the lines it
// changed and splices the tree in O(log H) with zero O(L) tail-offset shifts.
//
// It measures with the face and style its caller hands it, and paints
// nothing.
package editlayout

import (
	"image/color"
	"sort"
	"strings"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui/internal/fontsys"
	"github.com/ironpark/ggui/internal/grapheme"
	"github.com/ironpark/ggui/internal/paragraph"
	"github.com/ironpark/ggui/internal/textedit"
	"github.com/ironpark/ggui/internal/textlayout"
	"github.com/ironpark/ggui/internal/third_party/text"
	"github.com/ironpark/ggui/sumtree"
)

// Key is what measuring the text depends on beside the text: the face and
// the language right-to-left text is shaped in. Generation is the caller's
// count of font changes, which a measurement made before one may not
// survive.
type Key struct {
	Generation uint64
	Font       *fontsys.Font
	Weight     fontsys.Weight
	Size       float64
	Tracking   float64
	Lang       string
}

// Mode is how a text is cut into lines.
type Mode uint8

const (
	OneLine   Mode = iota // the text is one line, which scrolls sideways
	WrapWidth             // at line breaks and to the width
	BreakOnly             // at line breaks only, as NoWrap has it
)

// Style is what a wrap depends on beside the text.
type Style struct {
	Key   Key
	Width float64 // when wrapping to it
	Mode  Mode
}

// spanKey is what a wrap depends on.
type spanKey struct {
	text  string
	style Style
}

// Wrap is a text's wrap: its lines indexed in a [sumtree.LineTree] (or as a
// zero-copy IME overlay over the committed tree) so LineCount is O(1) and
// Span(i) / LineOf(pos) are O(log H) with zero allocations.
type Wrap struct {
	key   spanKey
	rev   uint64 // the editor's name for key.text, or 0 if it gave none
	owner *Cache

	oneLine     bool
	oneLineWrap *lineWrap

	// Multiline primary representation (base == nil).
	tree sumtree.LineTree

	// Multiline IME/secondary overlay over base (base != nil).
	base           *Wrap
	patchStartHard int
	patchDelHard   int
	patchByteStart int
	patchOldBytes  int
	patchNewBytes  int
	patchVisStart  int
	patchByteDelta int
	patchVisDelta  int
	patchEntries   []sumtree.LineEntry
	patchVisTotal  int

	// Lazily populated only when AllSpans is explicitly requested (e.g. tests).
	cachedSpans []textlayout.Span
	hasSpans    bool
}

// Text is the text r wraps.
func (r *Wrap) Text() string { return r.key.text }

// Rev is the name the editor gave r's text when it was wrapped, which its
// Changed knows again, or 0 if it gave none.
func (r *Wrap) Rev() uint64 { return r.rev }

// LineCount returns the total number of wrapped visual lines in r in O(1).
func (r *Wrap) LineCount() int {
	if r.oneLine {
		return 1
	}
	if r.base != nil {
		return r.base.tree.VisLineCount() + r.patchVisDelta
	}
	return r.tree.VisLineCount()
}

// lookupVis resolves visual line index i into its hard-line wrap, visual line
// offset within that hard line, and the hard line's starting byte offset.
func (r *Wrap) lookupVis(i int) (*lineWrap, int, int) {
	if r.oneLine {
		return r.oneLineWrap, 0, 0
	}
	if r.base != nil {
		if i < r.patchVisStart {
			_, byteStart, visStart, entry := r.base.tree.HardLineForVisLine(i)
			return r.owner.handles[entry.Handle], i - visStart, byteStart
		}
		if i < r.patchVisStart+r.patchVisTotal {
			accBytes := r.patchByteStart
			accVis := r.patchVisStart
			for idx, e := range r.patchEntries {
				if idx+1 == len(r.patchEntries) || accVis+int(e.VisLines) > i {
					return r.owner.handles[e.Handle], i - accVis, accBytes
				}
				accBytes += int(e.ByteLen)
				accVis += int(e.VisLines)
			}
		}
		_, byteStart, visStart, entry := r.base.tree.HardLineForVisLine(i - r.patchVisDelta)
		return r.owner.handles[entry.Handle], (i - r.patchVisDelta) - visStart, byteStart + r.patchByteDelta
	}
	_, byteStart, visStart, entry := r.tree.HardLineForVisLine(i)
	return r.owner.handles[entry.Handle], i - visStart, byteStart
}

// Span returns the byte range of visual line i in O(log H) with 0 allocations.
func (r *Wrap) Span(i int) textlayout.Span {
	if r.oneLine {
		return textlayout.Span{Start: 0, End: len(r.key.text)}
	}
	lw, sub, byteStart := r.lookupVis(i)
	sp := lw.spans[sub]
	return textlayout.Span{Start: byteStart + sp.Start, End: byteStart + sp.End}
}

// LineOf returns the visual line index containing byte offset pos in O(log H),
// matching textlayout.LineOf(spans, pos) identically.
func (r *Wrap) LineOf(pos int) int {
	if r.oneLine {
		return 0
	}
	var byteStart, visStart int
	var lw *lineWrap
	if r.base != nil {
		if pos < r.patchByteStart {
			_, bs, vs, entry := r.base.tree.HardLineForByte(pos)
			byteStart = bs
			visStart = vs
			lw = r.owner.handles[entry.Handle]
		} else if pos < r.patchByteStart+r.patchNewBytes || r.patchStartHard+r.patchDelHard >= r.base.tree.HardLineCount() {
			accBytes := r.patchByteStart
			accVis := r.patchVisStart
			for idx, e := range r.patchEntries {
				if idx+1 == len(r.patchEntries) || accBytes+int(e.ByteLen) > pos {
					byteStart = accBytes
					visStart = accVis
					lw = r.owner.handles[e.Handle]
					break
				}
				accBytes += int(e.ByteLen)
				accVis += int(e.VisLines)
			}
		} else {
			_, bs, vs, entry := r.base.tree.HardLineForByte(pos - r.patchByteDelta)
			byteStart = bs + r.patchByteDelta
			visStart = vs + r.patchVisDelta
			lw = r.owner.handles[entry.Handle]
		}
	} else {
		_, bs, vs, entry := r.tree.HardLineForByte(pos)
		byteStart = bs
		visStart = vs
		lw = r.owner.handles[entry.Handle]
	}
	if lw == nil || len(lw.spans) <= 1 {
		return visStart
	}
	rel := pos - byteStart
	k := sort.Search(len(lw.spans), func(j int) bool { return lw.spans[j].Start > rel })
	return visStart + max(k-1, 0)
}

// AllSpans materializes and caches the full slice of wrapped spans for r.
// Production paths should prefer LineCount, Span, and LineOf to stay O(log H).
func (r *Wrap) AllSpans() []textlayout.Span {
	if r.hasSpans {
		return r.cachedSpans
	}
	n := r.LineCount()
	out := r.cachedSpans[:0]
	if cap(out) < n {
		out = make([]textlayout.Span, 0, n)
	}
	if r.oneLine {
		out = append(out, textlayout.Span{Start: 0, End: len(r.key.text)})
	} else {
		for i := range n {
			out = append(out, r.Span(i))
		}
	}
	r.cachedSpans = out
	r.hasSpans = true
	return r.cachedSpans
}

// lineWraps holds the wraps of hard lines in one style by the line's text.
// Lines that neither primary nor overlay uses go once there are many more
// than those have.
type lineWraps struct {
	style  Style
	byText map[string]*lineWrap
	bytes  int // the keys' bytes
	gen    uint64
}

// lineWrap is a hard line's wrap, its spans relative to its start, and
// each span laid out in visual order or measured, when first asked for.
type lineWrap struct {
	id        uint32 // 1-based index into Cache.handles (0 for OneLine wraps)
	spans     []textlayout.Span
	bidi      []*Line                  // noBidi for a span that needs no reordering
	widths    []float64                // cached physical advance width per span; <0 when unmeasured
	prefix    []textlayout.PrefixTable // cached physical prefix-width tables per span
	hasPrefix []bool                   // whether prefix[i] has been populated
	glyphs    [][]text.LazyGlyph       // cached plain-face lazy glyphs per span
	hasG      []bool                   // whether glyphs[i] has been populated
	used      uint64                   // the gen of the last pruning that found it in use
}

// Cache wraps an editor's texts, and keeps what it measured for the next
// edit. Its zero value is ready once Face and Style are set.
type Cache struct {
	// Face is the face the text is measured in to wrap it to a width, at a
	// scale of 1.
	Face func() text.Face
	// Style is the style a line holding right-to-left text is laid out in.
	// It is asked only for a line not laid out before.
	Style func() paragraph.Style

	// primary owns the sumtree.LineTree for the committed document; overlay
	// holds an optional O(log H) patch over primary (for IME composition or
	// alternating between two texts without copying the tree).
	primary *Wrap
	overlay *Wrap
	last    *Wrap

	// lines caches each hard line's wrap and visual layout by its text.
	lines       lineWraps
	handles     []*lineWrap // 1-based handle table referenced by LineTree entries
	freeHandles []uint32    // recycled handles from pruned hard lines
	spliceBuf   []sumtree.LineEntry
}

// Wrap wraps s in style. ed is the editor s is the text of, or was: what
// it knows of its last edit spares comparing the text with the one before.
// The result is shared, and lasts until two other texts are wrapped, which
// reuse its memory: callers must not change it or keep it.
func (c *Cache) Wrap(s string, style Style, ed *textedit.Editor) *Wrap {
	key := spanKey{s, style}
	if c.primary != nil && c.primary.key == key {
		c.last = c.primary
		return c.primary
	}
	if c.overlay != nil && c.overlay.key == key {
		c.last = c.overlay
		return c.overlay
	}
	r := c.wrapText(key, ed)
	c.last = r
	return r
}

// Last is the wrap asked for last, or nil before any.
func (c *Cache) Last() *Wrap { return c.last }

// Held reports how many hard lines' wraps c keeps for the next edit, and
// the bytes of their text.
func (c *Cache) Held() (lines, bytes int) { return len(c.lines.byText), c.lines.bytes }

func (c *Cache) allocHandle(lw *lineWrap) uint32 {
	if len(c.handles) == 0 {
		c.handles = append(c.handles, nil)
	}
	if n := len(c.freeHandles); n > 0 {
		id := c.freeHandles[n-1]
		c.freeHandles = c.freeHandles[:n-1]
		c.handles[id] = lw
		lw.id = id
		return id
	}
	id := uint32(len(c.handles))
	c.handles = append(c.handles, lw)
	lw.id = id
	return id
}

func (c *Cache) wrapText(key spanKey, ed *textedit.Editor) *Wrap {
	s, style := key.text, key.style
	rev := ed.Rev(s)
	l := &c.lines
	styleChanged := l.byText == nil || l.style != style
	if styleChanged {
		l.style, l.byText, l.bytes = style, map[string]*lineWrap{}, 0
		if len(c.handles) > 1 {
			clear(c.handles[1:])
			c.handles = c.handles[:1]
		}
		c.freeHandles = c.freeHandles[:0]
		c.overlay = nil
	}

	if style.Mode == OneLine {
		// OneLine wraps never enter l.byText; support 2-slot caching (primary +
		// overlay) so alternating between committed and IME composed single-line
		// text keeps both cached.
		useOverlay := c.primary != nil && c.primary.oneLine && c.primary.key.style == style &&
			((ed != nil && rev == 0 && c.primary.rev != 0) || (ed == nil && c.overlay == nil))
		var r *Wrap
		if useOverlay {
			if c.overlay == nil {
				c.overlay = &Wrap{owner: c}
			}
			r = c.overlay
		} else {
			if c.primary == nil {
				c.primary = &Wrap{owner: c}
			}
			r = c.primary
			c.overlay = nil
		}
		r.key = key
		r.rev = rev
		r.oneLine = true
		r.oneLineWrap = c.newLineWrap(s)
		r.base = nil
		r.hasSpans = false
		return r
	}

	// Multiline path: incremental O(log H) splice over c.primary when styles match.
	if !styleChanged && c.primary != nil && !c.primary.oneLine && c.primary.key.style == style {
		base := c.primary
		old := base.key.text
		a, cut, _, ok := ed.Changed(base.rev, s)
		z := len(old) - a - cut
		if !ok {
			a = textedit.CommonPrefix(old, s)
			z = textedit.CommonSuffix(old[a:], s[a:])
		}
		if maxCommon := min(len(old), len(s)) - a; z > maxCommon {
			z = maxCommon
		}
		delta := len(s) - len(old)

		// Align `from` to a hard-line boundary <= a without splitting \r\n or UTF-8.
		aSafe := a
		for aSafe > 0 && aSafe < len(s) && s[aSafe]&0xC0 == 0x80 {
			aSafe--
		}
		if aSafe > 0 && ((aSafe < len(s) && s[aSafe-1] == '\r' && s[aSafe] == '\n') ||
			(aSafe < len(old) && old[aSafe-1] == '\r' && old[aSafe] == '\n')) {
			aSafe--
		}
		brkAt, brkLen := grapheme.LineBreakBefore(s, aSafe)
		from := brkAt + brkLen
		hStart, hStartByte, hStartVis, _ := base.tree.HardLineForByte(from)
		if hStart < 0 {
			hStart, hStartByte, hStartVis = 0, 0, 0
		}
		if hStartByte != from {
			from = hStartByte
		}

		// Align `newEnd` to the first hard-line start at or after len(s)-z.
		newEditEnd := len(s) - z
		for newEditEnd < len(s) && s[newEditEnd]&0xC0 == 0x80 {
			newEditEnd++
		}
		if newEditEnd > from && newEditEnd < len(s) && s[newEditEnd-1] == '\r' && s[newEditEnd] == '\n' {
			newEditEnd++
		}
		newEnd := len(s)
		hEnd := base.tree.HardLineCount()
		hEndByte := len(old)
		hEndVis := base.tree.VisLineCount()
		toEndOfString := true
		if endBrkAt, endBrkLen := grapheme.NextLineBreak(s, newEditEnd); endBrkLen > 0 {
			candNewEnd := endBrkAt + endBrkLen
			candOldEnd := candNewEnd - delta
			if candNewEnd > from && candOldEnd >= from && candOldEnd <= len(old) {
				if ch, cb, cv, _ := base.tree.HardLineForByte(candOldEnd); ch >= hStart && cb == candOldEnd {
					newEnd = candNewEnd
					hEnd = ch
					hEndByte = cb
					hEndVis = cv
					toEndOfString = false
				}
			}
		}

		// Wrap only the affected hard lines in s[from:newEnd].
		entries := c.spliceBuf[:0]
		newVis := 0
		if toEndOfString {
			for pos := from; ; {
				end, n := grapheme.NextLineBreak(s, pos)
				lw := c.lineWrap(s[pos:end])
				entries = append(entries, sumtree.LineEntry{
					ByteLen:  uint32((end - pos) + n),
					VisLines: uint32(len(lw.spans)),
					Handle:   lw.id,
				})
				newVis += len(lw.spans)
				if n == 0 {
					break
				}
				pos = end + n
			}
		} else {
			for pos := from; pos < newEnd; {
				end, n := grapheme.NextLineBreak(s, pos)
				lw := c.lineWrap(s[pos:end])
				entries = append(entries, sumtree.LineEntry{
					ByteLen:  uint32((end - pos) + n),
					VisLines: uint32(len(lw.spans)),
					Handle:   lw.id,
				})
				newVis += len(lw.spans)
				pos = end + n
			}
		}
		c.spliceBuf = entries[:0]

		// Keep c.primary untouched and patch into c.overlay for transient IME
		// compositions (rev == 0 over a committed rev != 0) or nil-editor
		// 2-text alternation.
		useOverlay := (ed != nil && rev == 0 && base.rev != 0) || (ed == nil && c.overlay == nil)
		if useOverlay {
			if c.overlay == nil {
				c.overlay = &Wrap{owner: c}
			}
			ov := c.overlay
			ov.key = key
			ov.rev = rev
			ov.oneLine = false
			ov.oneLineWrap = nil
			ov.base = base
			ov.patchStartHard = hStart
			ov.patchDelHard = hEnd - hStart
			ov.patchByteStart = hStartByte
			ov.patchOldBytes = hEndByte - hStartByte
			ov.patchNewBytes = newEnd - from
			ov.patchVisStart = hStartVis
			ov.patchByteDelta = delta
			ov.patchVisDelta = newVis - (hEndVis - hStartVis)
			ov.patchEntries = append(ov.patchEntries[:0], entries...)
			ov.patchVisTotal = newVis
			ov.hasSpans = false
			c.prune()
			return ov
		}

		// Commit edit in-place on primary LineTree in O(log H).
		base.tree.Splice(hStart, hEnd-hStart, entries)
		base.key = key
		base.rev = rev
		base.hasSpans = false
		c.overlay = nil
		c.prune()
		return base
	}

	// Full initial build (first wrap or style change).
	if c.primary == nil {
		c.primary = &Wrap{owner: c}
	}
	r := c.primary
	r.key = key
	r.rev = rev
	r.oneLine = false
	r.oneLineWrap = nil
	r.base = nil
	r.hasSpans = false
	r.tree.Reset()
	entries := c.spliceBuf[:0]
	for pos := 0; ; {
		end, n := grapheme.NextLineBreak(s, pos)
		lw := c.lineWrap(s[pos:end])
		entries = append(entries, sumtree.LineEntry{
			ByteLen:  uint32((end - pos) + n),
			VisLines: uint32(len(lw.spans)),
			Handle:   lw.id,
		})
		if n == 0 {
			break
		}
		pos = end + n
	}
	r.tree.Splice(0, 0, entries)
	c.spliceBuf = entries[:0]
	c.overlay = nil
	c.prune()
	return r
}

// lineWrap returns line's wrap in c.lines' style, wrapping it when c.lines
// holds none.
func (c *Cache) lineWrap(line string) *lineWrap {
	l := &c.lines
	if lw := l.byText[line]; lw != nil {
		return lw
	}
	lw := c.newLineWrap(line)
	c.allocHandle(lw)
	// The key is a copy: the line is cut from a text the next keystroke
	// replaces, which it would otherwise keep.
	l.byText[strings.Clone(line)] = lw
	l.bytes += len(line)
	return lw
}

// newLineWrap wraps line in c.lines' style.
func (c *Cache) newLineWrap(line string) *lineWrap {
	if c.lines.style.Mode == WrapWidth {
		return &lineWrap{spans: textlayout.WrapSpans(line, c.Face(), c.lines.style.Width)}
	}
	return &lineWrap{spans: []textlayout.Span{{Start: 0, End: len(line)}}}
}

// prune lets go of the lines neither primary nor overlay uses, once there are
// many more than they have, or many more bytes, as a long line typed in leaves
// a copy of itself at each keystroke: an edit's leftovers.
func (c *Cache) prune() {
	l := &c.lines
	ref := c.primary
	if ref == nil || ref.oneLine {
		return
	}
	vis := ref.LineCount()
	if c.overlay != nil && !c.overlay.oneLine {
		vis = max(vis, c.overlay.LineCount())
	}
	if len(l.byText) <= 2*vis+64 && l.bytes <= 2*len(ref.key.text)+4096 {
		return
	}
	l.gen++
	if ref.key.style == l.style {
		nHard := ref.tree.HardLineCount()
		for h := range nHard {
			entry, _, _, _ := ref.tree.HardLineAt(h)
			if lw := c.handles[entry.Handle]; lw != nil {
				lw.used = l.gen
			}
		}
	}
	if c.overlay != nil && !c.overlay.oneLine && c.overlay.key.style == l.style {
		for _, e := range c.overlay.patchEntries {
			if lw := c.handles[e.Handle]; lw != nil {
				lw.used = l.gen
			}
		}
	}
	for k, lw := range l.byText {
		if lw.used != l.gen {
			delete(l.byText, k)
			l.bytes -= len(k)
			if lw.id != 0 && int(lw.id) < len(c.handles) {
				c.handles[lw.id] = nil
				c.freeHandles = append(c.freeHandles, lw.id)
			}
		}
	}
}

// Line is a line holding right-to-left text, laid out in visual order by
// paragraph as Text lays out such a line: the caret, the selection, a
// click and the drawing all go by its pieces. A line of left-to-right text
// alone is measured and drawn as it is.
//
// The offsets a Line takes and gives are those of the text it was laid out
// from. In a field of one line that text may hold line breaks, which the
// line shows as a space each: shown maps its offsets to the line's.
type Line struct {
	s      string
	pieces []paragraph.Piece
	styles []paragraph.LineStyle
	shown  textlayout.OneLineMap
}

// X is where the caret at offset b of the line stands.
func (l *Line) X(b int) float64 { return paragraph.CaretX(l.s, l.pieces, l.styles, l.shown.To(b)) }

// At is the offset of the line nearest x.
func (l *Line) At(x float64) int {
	return l.shown.From(paragraph.CaretAt(l.s, l.pieces, l.styles, x))
}

// Width is the line's width.
func (l *Line) Width() float64 { return paragraph.Width(l.pieces) }

// SpanX calls fn with the stretches, from the line's left edge, that the
// offsets lo to hi of the line cover: one per piece they reach.
func (l *Line) SpanX(lo, hi int, fn func(a, b float64)) {
	paragraph.SpanX(l.s, l.pieces, l.styles, l.shown.To(lo), l.shown.To(hi), fn)
}

// Draw draws the line into dst at scale, its baseline that far below the
// top, as paragraph.Draw does: op is reused for each piece, col gives its
// color and place moves it to where the line is.
func (l *Line) Draw(dst *ggfx.Image, op *text.DrawOptions, scale, baseline float64, col func(int) color.Color, place func(*text.DrawOptions)) {
	paragraph.Draw(dst, op, paragraph.DrawSpec{S: l.s, Pieces: l.pieces, Styles: l.styles, Scale: scale, Baseline: baseline}, col, place)
}

// DrawBatch queues the line's pieces into batch so callers drawing multiple
// lines can submit them in a single DrawImages call.
func (l *Line) DrawBatch(batch *text.GlyphBatch, dst *ggfx.Image, op *text.DrawOptions, scale, baseline float64, col func(int) color.Color, place func(*text.DrawOptions)) {
	paragraph.DrawBatch(batch, dst, op, paragraph.DrawSpec{S: l.s, Pieces: l.pieces, Styles: l.styles, Scale: scale, Baseline: baseline}, col, place)
}

// noBidi marks a line that needs no reordering.
var noBidi = new(Line)

// Width returns the physical advance width of line i of r in the face
// c.Face returns, caching it on the hard line's wrap so unchanged lines
// are measured at most once across scroll and paint frames.
func (c *Cache) Width(r *Wrap, i int) float64 {
	lw, sub, byteStart := r.lookupVis(i)
	if lw.widths == nil {
		lw.widths = make([]float64, len(lw.spans))
		for j := range lw.widths {
			lw.widths[j] = -1
		}
	}
	if w := lw.widths[sub]; w >= 0 {
		return w
	}
	sp := lw.spans[sub]
	w := textlayout.Width(r.key.text[byteStart+sp.Start:byteStart+sp.End], c.Face())
	lw.widths[sub] = w
	return w
}

// PrefixTable returns the cached physical PrefixTable for line i of r
// (taking byte offsets relative to the start of the line).
func (c *Cache) PrefixTable(r *Wrap, i int) textlayout.PrefixTable {
	lw, sub, byteStart := r.lookupVis(i)
	if lw.hasPrefix == nil {
		lw.prefix = make([]textlayout.PrefixTable, len(lw.spans))
		lw.hasPrefix = make([]bool, len(lw.spans))
	}
	if lw.hasPrefix[sub] {
		return lw.prefix[sub]
	}
	sp := lw.spans[sub]
	tbl := textlayout.NewPrefixTable(r.key.text[byteStart+sp.Start:byteStart+sp.End], c.Face())
	lw.prefix[sub] = tbl
	lw.hasPrefix[sub] = true
	return tbl
}

// Prefix returns a physical prefix-width lookup function for line i of r
// (taking byte offsets relative to the start of the line).
func (c *Cache) Prefix(r *Wrap, i int) func(int) float64 {
	lw, sub, byteStart := r.lookupVis(i)
	tbl := c.PrefixTable(r, i)
	sp := lw.spans[sub]
	line := r.key.text[byteStart+sp.Start : byteStart+sp.End]
	return func(b int) float64 { return tbl.X(line, b) }
}

// Glyphs returns cached lazy glyphs for line i of r shaped with plain,
// populating them on first use.
func (c *Cache) Glyphs(r *Wrap, i int, plain text.Face) []text.LazyGlyph {
	lw, sub, byteStart := r.lookupVis(i)
	if lw.hasG == nil {
		lw.glyphs = make([][]text.LazyGlyph, len(lw.spans))
		lw.hasG = make([]bool, len(lw.spans))
	}
	if lw.hasG[sub] {
		return lw.glyphs[sub]
	}
	sp := lw.spans[sub]
	line := r.key.text[byteStart+sp.Start : byteStart+sp.End]
	if line != "" {
		lw.glyphs[sub] = text.AppendLazyGlyphs(nil, line, plain, nil)
	}
	lw.hasG[sub] = true
	return lw.glyphs[sub]
}

// Bidi returns line i of r laid out in visual order, or nil when it holds
// no right-to-left text. The layout is kept with the line's wrap, so a
// line an edit did not change is not laid out again.
func (c *Cache) Bidi(r *Wrap, i int) *Line {
	lw, sub, byteStart := r.lookupVis(i)
	if lw.bidi == nil {
		lw.bidi = make([]*Line, len(lw.spans))
	}
	bl := lw.bidi[sub]
	if bl == nil {
		sp := lw.spans[sub]
		bl = c.layoutBidi(r.key.text[byteStart+sp.Start:byteStart+sp.End], r.key.style.Key.Lang, r.key.style.Mode == OneLine)
		lw.bidi[sub] = bl
	}
	if bl == noBidi {
		return nil
	}
	return bl
}

// layoutBidi lays line out in visual order, shaped in lang, or returns
// noBidi when it holds no right-to-left text.
//
// oneLine is for the line of a field that shows one: its line breaks are
// laid out as the spaces they are shown as, where a break itself would end
// a paragraph of the right-to-left text and turn what follows around.
func (c *Cache) layoutBidi(line, lang string, oneLine bool) *Line {
	if !paragraph.NeedsBidi(line, false) {
		return noBidi
	}
	l := &Line{}
	if shown := line; oneLine {
		if line = textlayout.OneLine(line); len(line) != len(shown) {
			l.shown = textlayout.MapOneLine(shown, l.shown)
		}
	}
	l.s = strings.Clone(line) // it outlives the text it was cut from
	l.styles = []paragraph.LineStyle{{Start: 0, End: len(l.s), Style: c.Style()}}
	l.pieces = paragraph.LayoutLine(l.s, l.styles, false, lang)
	return l
}
