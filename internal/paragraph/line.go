package paragraph

import (
	"image/color"
	"math"
	"math/bits"
	"slices"
	"sort"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/ggstaxx/ggfx"
	"github.com/ironpark/ggui/internal/fontsys"
	"github.com/ironpark/ggui/internal/grapheme"
	"github.com/ironpark/ggui/internal/textlayout"
	"github.com/ironpark/ggui/internal/third_party/text"
	"github.com/ironpark/ggui/internal/third_party/typesetting/bidi"
	"github.com/ironpark/ggui/internal/xutil"
	"golang.org/x/text/language"
)

// A line of text is drawn as pieces in visual order. Each piece is one
// style's stretch of one bidi level: the Unicode Bidirectional Algorithm
// gives every character a level, a line is cut where the level or the
// style changes, and rule L2 orders the pieces left to right. A left-to-
// right piece draws as any text does. A right-to-left one is shaped right
// to left, with the language of the tree, by each font of its fallback
// chain in turn, and those runs are laid out from the right: a fallback
// face draws the runs of a line in the order they were written, which is
// backwards for Arabic or Hebrew set in a Latin font's fallbacks.

// LineStyle is one style's stretch of a line: s[Start:End] in Style. Run
// is the caller's index for the style. PadStart and PadEnd are the space
// the line leaves before the stretch's first character and after its last,
// in reading order. A stretch with an Object is that box and not text: it
// is as wide as the Object and nothing is drawn for it.
type LineStyle struct {
	Start, End       int
	Style            Style
	Run              int
	PadStart, PadEnd float64
	Starts, Ends     bool // the stretch holds the first and the last of its run that a line shows
	Object           *Object
}

// Piece is a stretch of a line drawn in one direction and one style, at x
// from the line's left edge and w wide, in logical pixels. Before and After
// are the padding the line leaves to its left and right, which X is past:
// its style's, at the ends of the style the piece holds.
type piecePos struct {
	ltr  textlayout.PrefixTable
	segs []textlayout.PrefixTable
}

type Piece struct {
	// Pointer-bearing fields are placed first to minimize GC ptrdata.
	//
	// glyphs are the piece's glyphs laid out in glyphFace, the face it was
	// last drawn in: kept until the line is laid out again, so that a
	// frame that draws the line as it was, as a scroll's does, lays none
	// of it out again. drawFace is the style's Face (possibly an EmojiFace)
	// that glyphFace was resolved from, and plainState caches MayHoldEmoji
	// (0=unknown, 1=plain/no-emoji, 2=may-hold-emoji) so steady frames skip
	// scanning the text.
	glyphFace text.Face
	drawFace  text.Face
	pos       *piecePos  // cached prefix table(s) for OffsetX/CaretAt; built on first use
	lang      *shapeLang // what a right-to-left Piece is shaped in (nil for LTR)
	segs      []rtlSeg   // a right-to-left Piece's runs, in logical order
	glyphs    []text.LazyGlyph

	Start, End    int // in the line
	Style         int // index into the line's styles
	X, W          float64
	Before, After float64
	scale         float64 // display scale the piece was measured at (0 means 1)
	RTL           bool
	Object        bool // the piece is its style's Object: a box, not text
	plainState    uint8
}

// rtlSeg is a run of a right-to-left piece drawn by one face of its chain:
// face indexes rtlChain.faces, or is -1 for the emoji font.
type rtlSeg struct {
	glyphFace text.Face
	glyphs    []text.LazyGlyph

	Start, End  int
	face        int
	W           float64
	glyphScale  float64
	glyphGen    uint64
	glyphConfig uint64 // and the fontsys.ConfigGen
	glyphAsc    float64
}

func loadLE64(s string, i int) uint64 {
	b := s[i:]
	_ = b[7]
	return uint64(b[0]) | uint64(b[1])<<8 | uint64(b[2])<<16 | uint64(b[3])<<24 |
		uint64(b[4])<<32 | uint64(b[5])<<40 | uint64(b[6])<<48 | uint64(b[7])<<56
}

func isRTLRune(r rune) bool {
	switch {
	case r >= 0x0590 && r <= 0x08FF, r >= 0xFB1D && r <= 0xFDFF, r >= 0xFE70 && r <= 0xFEFF,
		r >= 0x10800 && r <= 0x10FFF, r >= 0x1E800 && r <= 0x1EFFF,
		r == 0x200F, r == 0x202B, r == 0x202E, r == 0x2067:
		return true
	}
	return false
}

// HasRTL reports whether s holds a right-to-left character or an explicit
// right-to-left mark, embedding or isolate.
func HasRTL(s string) bool {
	i := 0
	for len(s)-i >= 8 {
		w := loadLE64(s, i)
		if (w & 0x8080808080808080) != 0 {
			lo7 := w & 0x7F7F7F7F7F7F7F7F
			geD6 := (lo7 + 0x2A2A2A2A2A2A2A2A) & w
			// Skip 0xE3..0xEE (CJK/Hangul/Kana: no RTL rune starts in 0xE3..0xEE).
			geE3 := (lo7 + 0x1D1D1D1D1D1D1D1D) & w
			geEF := (lo7 + 0x1111111111111111) & w
			if m := ((geD6 & ^geE3) | geEF) & 0x8080808080808080; m != 0 {
				i += bits.TrailingZeros64(m) >> 3
				b := s[i]
				if b == 0xE1 || b >= 0xF1 {
					i++
					continue
				}
				r, n := utf8.DecodeRuneInString(s[i:])
				if isRTLRune(r) {
					return true
				}
				i += n
				continue
			}
		}
		i += 8
	}
	for i < len(s) {
		b := s[i]
		if b < 0xD6 || (b >= 0xE3 && b <= 0xEE) || b == 0xE1 || b >= 0xF1 {
			i++
			continue
		}
		r, n := utf8.DecodeRuneInString(s[i:])
		if isRTLRune(r) {
			return true
		}
		i += n
	}
	return false
}

// NeedsBidi reports whether a line must be reordered: it is in a right-to-
// left paragraph, or holds right-to-left text.
func NeedsBidi(s string, rtl bool) bool { return rtl || HasRTL(s) }

type bidiScratch struct {
	para   bidi.Paragraph
	starts []int
	levels []bidi.Level
	order  []int
}

const maxBidiScratch = 16384

var bidiPool = sync.Pool{New: func() any { return new(bidiScratch) }}

// LayoutLine cuts s into pieces in visual order and measures them at scale
// 1. A line with no right-to-left text in a left-to-right paragraph is one
// piece per style.
func LayoutLine(s string, styles []LineStyle, rtl bool, lang string) []Piece {
	return LayoutLineAt(s, styles, rtl, lang, 1)
}

// LayoutLineAt is LayoutLine measured with faces scaled by scale so piece
// advances agree with painting at display scale, returning logical coordinates.
func LayoutLineAt(s string, styles []LineStyle, rtl bool, lang string, scale float64) []Piece {
	return LayoutLineAtInto(nil, s, styles, rtl, lang, scale)
}

// LayoutLineAtInto is LayoutLineAt appending into dst[:0], reusing its backing
// array when it has sufficient capacity.
func LayoutLineAtInto(dst []Piece, s string, styles []LineStyle, rtl bool, lang string, scale float64) []Piece {
	out, _ := layoutLineAtInto(dst, nil, s, styles, rtl, lang, scale, nil, nil)
	return out
}

func lineStyleFace(st LineStyle, sc float64, runFaces []text.Face, baseFace *text.Face) text.Face {
	if runFaces != nil {
		if st.Run >= 0 && st.Run < len(runFaces) {
			if f := runFaces[st.Run]; f != nil {
				return f
			}
		} else if st.Run < 0 && baseFace != nil && *baseFace != nil {
			return *baseFace
		}
	}
	return st.Style.Face(sc)
}

func layoutLineAtInto(dst []Piece, segBuf []rtlSeg, s string, styles []LineStyle, rtl bool, lang string, scale float64, runFaces []text.Face, baseFace *text.Face) ([]Piece, []rtlSeg) {
	out := dst[:0]
	sc := sanitizeScale(scale)
	if !NeedsBidi(s, rtl) {
		out = slices.Grow(out, len(styles))
		x := 0.0
		for i, st := range styles {
			if st.Start == st.End {
				continue
			}
			w := 0.0
			if st.Object != nil {
				w = st.Object.W
			} else {
				w = textlayout.Width(s[st.Start:st.End], lineStyleFace(st, sc, runFaces, baseFace)) / sc
			}
			x += st.PadStart
			out = append(out, Piece{Start: st.Start, End: st.End, Style: i, X: x, W: w, Before: st.PadStart, After: st.PadEnd, Object: st.Object != nil, scale: sc})
			x += w + st.PadEnd
		}
		return out, segBuf
	}
	bs := bidiPool.Get().(*bidiScratch)
	defer func() {
		if cap(bs.starts) > maxBidiScratch {
			bs.starts = nil
			bs.para = bidi.Paragraph{}
		}
		if cap(bs.levels) > maxBidiScratch {
			bs.levels = nil
		}
		if cap(bs.order) > maxBidiScratch {
			bs.order = nil
		}
		bidiPool.Put(bs)
	}()
	para := &bs.para
	dir := bidi.LeftToRight
	if rtl {
		dir = bidi.RightToLeft
	}
	base := bidi.Level(0)
	if rtl {
		base = 1
	}
	starts := bs.starts[:0] // rune index to byte offset, for the runs' rune ranges
	levels := bs.levels[:0]
	out = slices.Grow(out, len(styles))
	// piece appends the pieces of s[a:b], a run at level, one a style.
	piece := func(a, b int, level bidi.Level) {
		si := sort.Search(len(styles), func(i int) bool { return styles[i].End > a })
		for ; si < len(styles); si++ {
			st := styles[si]
			if st.Start >= b {
				break
			}
			lo, hi := max(a, st.Start), min(b, st.End)
			if lo >= hi {
				continue
			}
			pc := Piece{Start: lo, End: hi, Style: si, RTL: level%2 == 1, Object: st.Object != nil, scale: sc}
			// Where the style starts is the left of a piece read left
			// to right and the right of one read right to left.
			if lo == st.Start {
				pc.Before = st.PadStart
			}
			if hi == st.End {
				pc.After = st.PadEnd
			}
			if pc.RTL {
				pc.Before, pc.After = pc.After, pc.Before
			}
			out = append(out, pc)
			levels = append(levels, level)
		}
	}
	// The algorithm orders a paragraph and stops at the first paragraph
	// separator, a character of bidi class B: U+001C to U+001E, and the
	// line breaks of that class when a caller's line holds one. A line is
	// one paragraph's, so what follows a separator is still on it: each
	// part between separators is ordered on its own, and a separator is at
	// the paragraph's level, as rule X8 has it.
	for off := 0; off < len(s); {
		part := s[off:]
		runs := para.SegmentString(part, dir)
		starts = starts[:0]
		for i := range part {
			starts = append(starts, i)
		}
		starts = append(starts, len(part))
		end := 0
		for i := 0; i < runs.NumRuns(); i++ {
			r := runs.Run(i)
			a, b := starts[r.Start], starts[r.End]
			piece(off+a, off+b, r.Level)
			end = max(end, b)
		}
		off += end
		if off < len(s) {
			_, n := utf8.DecodeRuneInString(s[off:])
			piece(off, off+n, base)
			off += n
		}
	}
	order := visualOrderInto(bs.order, levels)
	bs.starts, bs.levels, bs.order = starts, levels, order
	if len(out) > 1 {
		// Reorder out in-place so out[i] = oldOut[order[i]], marking visited
		// positions in order with -1.
		for i := range out {
			if order[i] < 0 || order[i] == i {
				order[i] = -1
				continue
			}
			tmp := out[i]
			cur := i
			for {
				next := order[cur]
				order[cur] = -1
				if next == i {
					out[cur] = tmp
					break
				}
				out[cur] = out[next]
				cur = next
			}
		}
	}
	if segBuf == nil {
		rtlCount := 0
		for i := range out {
			if out[i].RTL && !out[i].Object {
				rtlCount++
			}
		}
		if rtlCount > 0 {
			segBuf = make([]rtlSeg, 0, rtlCount*2)
		}
	}
	x := 0.0
	for i := range out {
		p := &out[i]
		st := styles[p.Style]
		if p.Object {
			// A box has no direction of its own to be shaped in.
			p.RTL, p.W = false, st.Object.W
		} else if p.RTL {
			p.lang = newShapeLang(lang, s[p.Start:p.End])
			p.segs, segBuf, p.W = rtlSegsInto(segBuf, s[p.Start:p.End], p.Start, rtlFaces(st.Style, sc, p.lang), sc)
		} else {
			p.W = textlayout.Width(s[p.Start:p.End], lineStyleFace(st, sc, runFaces, baseFace)) / sc
		}
		p.X = x + p.Before
		x = p.X + p.W + p.After
	}
	return out, segBuf
}

// visualOrder returns the indexes of runs at levels in left-to-right
// order, by rule L2: from the highest level down to the lowest odd one,
// reverse every maximal sequence at that level or above.
func visualOrder(levels []bidi.Level) []int {
	return visualOrderInto(nil, levels)
}

func visualOrderInto(order []int, levels []bidi.Level) []int {
	order = slices.Grow(order[:0], len(levels))[:len(levels)]
	for i := range order {
		order[i] = i
	}
	if len(levels) < 2 {
		return order
	}
	hi, lowOdd := bidi.Level(0), bidi.Level(127)
	for _, l := range levels {
		hi = max(hi, l)
		if l%2 == 1 {
			lowOdd = min(lowOdd, l)
		}
	}
	for lvl := hi; lvl >= lowOdd && lvl > 0; lvl-- {
		for i := 0; i < len(order); {
			if levels[order[i]] < lvl {
				i++
				continue
			}
			j := i
			for j < len(order) && levels[order[j]] >= lvl {
				j++
			}
			slices.Reverse(order[i:j])
			i = j
		}
	}
	return order
}

// Width returns the line's width: where its last piece ends, padding
// included.
func Width(ps []Piece) float64 {
	if len(ps) == 0 {
		return 0
	}
	last := ps[len(ps)-1]
	return last.X + last.W + last.After
}

// rtlSegs cuts s, a right-to-left run starting at off in its line, into
// runs by the face of chain that draws each grapheme, and measures them in
// logical pixels (dividing by scale).
func rtlSegs(s string, off int, chain *rtlChain, scale float64) ([]rtlSeg, float64) {
	segs, _, total := rtlSegsInto(nil, s, off, chain, scale)
	return segs, total
}

// rtlSegsInto appends the segments of s into dst and returns the piece's
// sub-slice (capacity-clipped), the updated dst buffer, and the total logical
// width.
func rtlSegsInto(dst []rtlSeg, s string, off int, chain *rtlChain, scale float64) ([]rtlSeg, []rtlSeg, float64) {
	type rawSeg struct {
		start, end int
		faceIdx    int
		face       text.Face
	}
	var rawBuf [8]rawSeg
	raw := rawBuf[:0]
	var emojiFace text.Face
	if chain.emoji != nil && fontsys.MayHoldEmoji(s) {
		emojiFace = chain.emoji.ColorFace()
	}
	chain.mu.Lock()
	grapheme.Runs(s, func(g string) int {
		if emojiFace != nil && fontsys.IsEmojiCluster(g) {
			return -1
		}
		return chain.pickLocked(g)
	}, func(start, end, faceIdx int) bool {
		f := emojiFace
		if faceIdx >= 0 {
			f = chain.faces[faceIdx]
		}
		raw = append(raw, rawSeg{start, end, faceIdx, f})
		return true
	})
	chain.mu.Unlock()
	startIdx := len(dst)
	dst = slices.Grow(dst, len(raw))
	total := 0.0
	for _, rs := range raw {
		w := text.AdvanceAt(s[rs.start:rs.end], rs.end-rs.start, rs.face) / scale
		dst = append(dst, rtlSeg{Start: off + rs.start, End: off + rs.end, face: rs.faceIdx, W: w})
		total += w
	}
	endIdx := len(dst)
	return dst[startIdx:endIdx:endIdx], dst, total
}

// rtlChain is a Font's faces at one size, weight and language, set right
// to left, in the order its Picker finds them: a font is loaded only once a
// glyph only it has is drawn, as in fontsys.Font.Face's chain.
type rtlChain struct {
	// mu guards picker and faces, which grow as pick finds system fonts:
	// a chain is shared by every line laid out in it.
	mu     sync.Mutex
	picker *fontsys.Picker
	faces  []text.Face        // the picker's fonts' faces, in its order
	last   int                // the face a rune no font has falls to: the chain's last own one
	emoji  *fontsys.EmojiFace // the emoji fallback, if the font has one

	size    float64
	weight  fontsys.Weight
	spacing float64 // pixels added after each letter
	tag     language.Tag
}

// pick returns the index of the face that draws grapheme g: the emoji
// font's for an emoji, else the face of the font the picker finds for its
// first rune, else the chain's last, as a fallback face picks.
func (c *rtlChain) pick(g string) int {
	if c.emoji != nil && fontsys.IsEmojiCluster(g) && c.emoji.ColorFace() != nil {
		return -1
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.pickLocked(g)
}

// pickLocked picks the non-emoji face index for g. c.mu must be held.
func (c *rtlChain) pickLocked(g string) int {
	r, _ := utf8.DecodeRuneInString(g)
	i, ok := c.picker.Pick(r)
	if !ok {
		return c.last
	}
	for len(c.faces) < c.picker.Len() {
		c.faces = append(c.faces, c.chainFace(len(c.faces)))
	}
	return i
}

// chainFace is the face of the font at i of c's chain, leaning where
// fontsys.Font.Face leans it: beside an italic it is no italic for.
func (c *rtlChain) chainFace(i int) text.Face {
	cf, slant := c.picker.Font(i), c.picker.Slant(i)
	return cf.Font.ChainFaceWith(c.size, c.weight, cf.Axis, func(g *text.GoTextFace) {
		c.setRTL(g)
		fontsys.SetSlant(g, slant)
	})
}

// setRTL sets g to shape right to left in c's language.
func (c *rtlChain) setRTL(g *text.GoTextFace) {
	g.Direction = text.DirectionRightToLeft
	g.Language = c.tag
	fontsys.SetLetterSpacing(g, c.spacing)
}

func (c *rtlChain) face(i int) text.Face {
	if i < 0 {
		return c.emoji.ColorFace()
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.faces[i]
}

// faceOf is the face c draws seg's text t with, and whether it shapes
// right to left (every face of the chain does; the emoji fallback does
// not). seg's face indexes the chain it was measured with, at scale 1: a
// chain at another size has a picker of its own, which adds the system
// fonts in the order its own picks need them, so the same index may name
// another font there, or none yet. A segment is one face's run, so its
// first grapheme picks it again.
func (c *rtlChain) faceOf(t string) (text.Face, bool) {
	i := c.pick(t[:grapheme.Next(t, 0)])
	return c.face(i), i >= 0
}

type rtlKey struct {
	font      *fontsys.Font
	size      float64
	weight    fontsys.Weight
	spacing   float64
	emoji     *fontsys.EmojiChoice
	lang      string
	gen       uint64
	configGen uint64
}

// rtlCache holds the chains asked for lately in two generations, as
// envMemo does: once the current one is full it becomes the previous,
// and a chain asked for again from there moves back.
var rtlCache struct {
	sync.Mutex
	gen       uint64
	configGen uint64
	cur, prev map[rtlKey]*rtlChain
}

// rtlCacheMin is the size below which rtlCache never ages anything out.
const rtlCacheMin = 64

// rtlFaces returns st's chain at scale, shaping in lang.
// rtlCache.Mutex is released across newRTLChain so font I/O does not stall
// concurrent layouts on other goroutines.
func rtlFaces(st Style, scale float64, lang *shapeLang) *rtlChain {
	var langKey string
	var langTag language.Tag
	if lang != nil {
		langKey, langTag = lang.key, lang.tag
	}
	f, size := st.Font.Resolve(), st.Size*scale
	spacing := st.Tracking * size
	gen := fontsys.Generation()
	cgen := fontsys.ConfigGen()
	key := rtlKey{f, size, st.Weight, spacing, st.Emoji, langKey, gen, cgen}

	rtlCache.Lock()
	if rtlCache.gen != gen || rtlCache.configGen != cgen {
		rtlCache.cur, rtlCache.prev, rtlCache.gen, rtlCache.configGen = nil, nil, gen, cgen
	}
	if c, ok := rtlCache.cur[key]; ok {
		rtlCache.Unlock()
		return c
	}
	if c, ok := rtlCache.prev[key]; ok {
		storeRTLChainLocked(key, c)
		rtlCache.Unlock()
		return c
	}
	rtlCache.Unlock()

	c := newRTLChain(f, size, st.Weight, spacing, st.Emoji, langTag)

	rtlCache.Lock()
	defer rtlCache.Unlock()
	if fontsys.Generation() != gen || fontsys.ConfigGen() != cgen {
		return c
	}
	if rtlCache.gen != gen || rtlCache.configGen != cgen {
		rtlCache.cur, rtlCache.prev, rtlCache.gen, rtlCache.configGen = nil, nil, gen, cgen
	}
	if existing, ok := rtlCache.cur[key]; ok {
		return existing
	}
	storeRTLChainLocked(key, c)
	return c
}

func storeRTLChainLocked(key rtlKey, c *rtlChain) {
	if rtlCache.cur == nil {
		rtlCache.cur = map[rtlKey]*rtlChain{}
	}
	if len(rtlCache.cur) >= max(rtlCacheMin, len(rtlCache.prev)) {
		rtlCache.prev, rtlCache.cur = rtlCache.cur, rtlCache.prev
		if rtlCache.cur == nil {
			rtlCache.cur = map[rtlKey]*rtlChain{}
		}
		clear(rtlCache.cur)
	}
	rtlCache.cur[key] = c
}

// newRTLChain builds f's chain at size and weight, shaping in tag: the
// same faces fontsys.Font.Face puts in its fallback chain, in its order,
// with the emoji font choice resolves to.
func newRTLChain(f *fontsys.Font, size float64, sw fontsys.Weight, spacing float64, choice *fontsys.EmojiChoice, tag language.Tag) *rtlChain {
	picker := f.Picker(sw)
	c := &rtlChain{
		picker:  picker,
		faces:   make([]text.Face, 0, picker.Len()),
		size:    size,
		weight:  sw,
		spacing: spacing,
		tag:     tag,
	}
	for i := range c.picker.Len() {
		c.faces = append(c.faces, c.chainFace(i))
	}
	c.last = len(c.faces) - 1
	if f.DrawsEmoji() {
		c.emoji, _ = f.SpacedFaceFor(size, sw, spacing, choice).(*fontsys.EmojiFace)
	}
	return c
}

// shapeLang is the language a right-to-left piece is shaped in, resolved
// once at layout, with its tag's string, which keys rtlCache.
type shapeLang struct {
	tag language.Tag
	key string
}

// newShapeLang is shapingLanguage's tag for lang and sample. Each tag is
// made once: a line is laid out again at every width.
func newShapeLang(lang, sample string) *shapeLang {
	// The script counts even with a lang, which may not parse.
	k := shapeLangKey{lang: lang, script: rtlScriptOf(sample)}
	shapeLangs.Lock()
	defer shapeLangs.Unlock()
	if l, ok := shapeLangs.cur[k]; ok {
		return l
	}
	l, ok := shapeLangs.prev[k]
	if !ok {
		tag := shapingLanguage(lang, sample)
		l = &shapeLang{tag: tag, key: tag.String()}
	}
	if shapeLangs.cur == nil {
		shapeLangs.cur = map[shapeLangKey]*shapeLang{}
	}
	if len(shapeLangs.cur) >= max(shapeLangsMin, len(shapeLangs.prev)) {
		shapeLangs.prev, shapeLangs.cur = shapeLangs.cur, shapeLangs.prev
		if shapeLangs.cur == nil {
			shapeLangs.cur = map[shapeLangKey]*shapeLang{}
		}
		clear(shapeLangs.cur)
	}
	shapeLangs.cur[k] = l
	return l
}

// shapeLangKey is what decides newShapeLang's result: lang, and the index
// in rtlScripts of the sample's script, -1 for none.
type shapeLangKey struct {
	lang   string
	script int
}

const shapeLangsMin = 64

var shapeLangs struct {
	sync.Mutex
	cur, prev map[shapeLangKey]*shapeLang
}

// shapingLanguage is lang as a tag, or, when lang is unset, the
// undetermined language in the script of the first right-to-left letter
// of sample, which tells the shaper what it is shaping.
func shapingLanguage(lang, sample string) language.Tag {
	if lang != "" {
		if t, err := language.Parse(lang); err == nil {
			return t
		}
	}
	if i := rtlScriptOf(sample); i >= 0 {
		return language.Make("und-" + rtlScripts[i].code)
	}
	return language.Und
}

// rtlScriptOf returns the index in rtlScripts of the script of the first
// right-to-left letter of s, or -1.
func rtlScriptOf(s string) int {
	for _, r := range s {
		for i, sc := range rtlScripts {
			if unicode.Is(sc.table, r) {
				return i
			}
		}
	}
	return -1
}

var rtlScripts = []struct {
	code  string
	table *unicode.RangeTable
}{
	{"Arab", unicode.Arabic}, {"Hebr", unicode.Hebrew}, {"Syrc", unicode.Syriac},
	{"Thaa", unicode.Thaana}, {"Nkoo", unicode.Nko}, {"Adlm", unicode.Adlam},
}

// ensurePos initializes p's cached prefix table(s).
func (p *Piece) ensurePos(s string, styles []LineStyle) *piecePos {
	if p.pos != nil {
		return p.pos
	}
	sc := sanitizeScale(p.scale)
	st := styles[p.Style]
	if !p.RTL {
		p.pos = &piecePos{
			ltr: textlayout.NewPrefixTable(s[p.Start:p.End], st.Style.Face(sc)),
		}
		return p.pos
	}
	chain := rtlFaces(st.Style, sc, p.lang)
	widths := make([]textlayout.PrefixTable, len(p.segs))
	for i, sg := range p.segs {
		face, _ := chain.faceOf(s[sg.Start:sg.End])
		widths[i] = textlayout.NewPrefixTable(s[sg.Start:sg.End], face)
	}
	p.pos = &piecePos{segs: widths}
	return p.pos
}

// OffsetX returns the logical x, from the line's left edge, of offset b
// within p: a right-to-left piece counts from its right edge.
func (p *Piece) OffsetX(s string, styles []LineStyle, b int) float64 {
	b = min(max(b, p.Start), p.End)
	if p.Object {
		off := 0.0
		if b > p.Start {
			off = p.W
		}
		if p.RTL {
			return p.X + p.W - off
		}
		return p.X + off
	}
	sc := sanitizeScale(p.scale)
	pp := p.ensurePos(s, styles)
	if !p.RTL {
		return p.X + pp.ltr.X(s[p.Start:p.End], b-p.Start)/sc
	}
	x := 0.0
	for i, sg := range p.segs {
		if b < sg.End {
			return p.X + p.W - (x + pp.segs[i].X(s[sg.Start:sg.End], max(b-sg.Start, 0))/sc)
		}
		x += sg.W
	}
	return p.X + p.W - x
}

// CaretX returns the x, from the line's left edge at scale 1, where the
// caret at offset b of a line laid out as ps stands: in the piece that
// holds the text at b, or at the end of the piece that b ends, the line's
// last offset.
func CaretX(s string, ps []Piece, styles []LineStyle, b int) float64 {
	for i := range ps {
		if p := &ps[i]; p.Start <= b && b < p.End {
			return p.OffsetX(s, styles, b)
		}
	}
	for i := range ps {
		if p := &ps[i]; b == p.End {
			return p.OffsetX(s, styles, b)
		}
	}
	return 0
}

// CaretAt returns the offset in s nearest x on a line laid out as ps: past
// either end, the offset at that visual edge.
func CaretAt(s string, ps []Piece, styles []LineStyle, x float64) int {
	if len(ps) == 0 {
		return 0
	}
	edge := func(p *Piece, right bool) int { return xutil.Pick(p.RTL != right, p.End, p.Start) }
	if x <= ps[0].X {
		return edge(&ps[0], false)
	}
	if last := &ps[len(ps)-1]; x >= last.X+last.W {
		return edge(last, true)
	}
	pi := sort.Search(len(ps), func(i int) bool { return x <= ps[i].X+ps[i].W })
	if pi >= len(ps) {
		return len(s)
	}
	p := &ps[pi]
	if pi > 0 && x < p.X {
		prev := &ps[pi-1]
		if x-(prev.X+prev.W) <= p.X-x {
			return edge(prev, true)
		}
		return edge(p, false)
	}
	if p.Object {
		d0 := absFloat(p.OffsetX(s, styles, p.Start) - x)
		d1 := absFloat(p.OffsetX(s, styles, p.End) - x)
		if d0 <= d1 {
			return p.Start
		}
		return p.End
	}
	if isGraphemeBoundary(s, p.Start) && isGraphemeBoundary(s, p.End) {
		sub := s[p.Start:p.End]
		if !p.RTL {
			pp := p.ensurePos(s, styles)
			return p.Start + pp.ltr.OffsetAt(sub, (x-p.X)*sanitizeScale(p.scale))
		}
		if isASCII(sub) && !strings.Contains(sub, "\r\n") {
			n := p.End - p.Start + 1
			return caretAtSearch(p, s, styles, x, n, func(k int) int { return p.Start + k })
		}
		bounds := grapheme.Bounds(sub)
		return caretAtSearch(p, s, styles, x, len(bounds), func(k int) int { return p.Start + bounds[k] })
	}
	best, bestD := p.Start, -1.0
	for b := p.Start; ; b = grapheme.Next(s, b) {
		d := absFloat(p.OffsetX(s, styles, b) - x)
		if bestD < 0 || d < bestD {
			best, bestD = b, d
		}
		if b >= p.End {
			break
		}
	}
	return best
}

func absFloat(v float64) float64 { return max(v, -v) }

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

func isGraphemeBoundary(s string, i int) bool {
	if i <= 0 || i >= len(s) {
		return true
	}
	if s[i-1] < utf8.RuneSelf && s[i] < utf8.RuneSelf {
		return !(s[i-1] == '\r' && s[i] == '\n')
	}
	return grapheme.Next(s, grapheme.Prev(s, i)) == i
}

func caretAtSearch(p *Piece, s string, styles []LineStyle, x float64, n int, at func(int) int) int {
	if n <= 1 {
		return p.Start
	}
	var k int
	if !p.RTL {
		k = sort.Search(n, func(i int) bool { return p.OffsetX(s, styles, at(i)) >= x })
	} else {
		k = sort.Search(n, func(i int) bool { return p.OffsetX(s, styles, at(i)) <= x })
	}
	best := 0
	bestD := math.Inf(1)
	if k > 0 {
		prev := k - 1
		prevX := p.OffsetX(s, styles, at(prev))
		for prev > 0 && p.OffsetX(s, styles, at(prev-1)) == prevX {
			prev--
		}
		best = prev
		bestD = absFloat(prevX - x)
	}
	if k < n {
		curX := p.OffsetX(s, styles, at(k))
		if d := absFloat(curX - x); d < bestD {
			best = k
		}
	}
	return at(best)
}

// SpanX returns the stretches, from the line's left edge, that the offsets
// lo to hi of the line cover, one per piece they touch.
func SpanX(s string, ps []Piece, styles []LineStyle, lo, hi int, yield func(x0, x1 float64)) {
	for i := range ps {
		p := &ps[i]
		a, b := max(lo, p.Start), min(hi, p.End)
		if a >= b {
			continue
		}
		x0, x1 := p.OffsetX(s, styles, a), p.OffsetX(s, styles, b)
		yield(min(x0, x1), max(x0, x1))
	}
}

// DrawSpec is what Draw draws: the line's text, its pieces and styles,
// and how it is scaled and placed.
type DrawSpec struct {
	S        string
	Pieces   []Piece
	Styles   []LineStyle
	Scale    float64
	Baseline float64
	// PieceFilter, when non-nil, limits drawing to pieces whose style index
	// satisfies the predicate.
	PieceFilter func(style int) bool
}

// Draw draws a laid-out line. spec.Scale is the Canvas's, spec.Baseline
// the line's baseline below where place puts the line's origin, in image
// pixels, and col the color of a style; place moves a freshly translated
// GeoM to the line. col and place are parameters rather than spec fields
// so a closure that does not escape stays on the stack. op is scratch
// space the caller keeps, so that drawing allocates no options.
func Draw(dst *ggfx.Image, op *text.DrawOptions, spec DrawSpec, col func(style int) color.Color, place func(op *text.DrawOptions)) {
	if dst == nil || dst.Bounds().Empty() {
		return
	}
	var batch text.GlyphBatch
	DrawBatch(&batch, dst, op, spec, col, place)
	batch.Flush(dst)
}

// DrawBatch queues a laid-out line's pieces and RTL segments into batch so
// callers drawing multiple lines can submit them in a single DrawImages call
// when batch.Flush(dst) is called.
func DrawBatch(batch *text.GlyphBatch, dst *ggfx.Image, op *text.DrawOptions, spec DrawSpec, col func(style int) color.Color, place func(op *text.DrawOptions)) {
	if dst == nil || dst.Bounds().Empty() {
		return
	}
	for i := range spec.Pieces {
		p := &spec.Pieces[i]
		if p.Object {
			continue
		}
		if spec.PieceFilter != nil && !spec.PieceFilter(p.Style) {
			continue
		}
		st := spec.Styles[p.Style]
		*op = text.DrawOptions{}
		c := col(p.Style)
		if c == nil {
			c = color.Black // as a style resolves no color
		}
		op.ColorScale.ScaleWithColor(c)
		if !p.RTL {
			face := st.Style.Face(spec.Scale)
			if p.drawFace == face {
				if p.glyphFace != nil {
					op.GeoM.Translate(p.X*spec.Scale, spec.Baseline-face.Metrics().HAscent)
					place(op)
					batch.AddLazyGlyphs(dst, p.glyphs, op)
					continue
				}
				if p.plainState == 2 {
					for j := range p.segs {
						sg := &p.segs[j]
						op.GeoM.Reset()
						op.GeoM.Translate(p.X*spec.Scale+sg.W, spec.Baseline-sg.glyphAsc)
						place(op)
						batch.AddLazyGlyphs(dst, sg.glyphs, op)
					}
					continue
				}
			}
			t := spec.S[p.Start:p.End]
			var plain text.Face
			if ef, ok := face.(*fontsys.EmojiFace); ok {
				if p.plainState == 0 {
					if fontsys.MayHoldEmoji(t) {
						p.plainState = 2
					} else {
						p.plainState = 1
					}
				}
				if p.plainState == 1 {
					plain = ef.Face
				}
			} else {
				plain = face
			}
			if plain == nil {
				// Cache shaped LazyGlyph runs on LTR pieces that may contain
				// emoji (reusing Piece.segs, which is unused for LTR pieces)
				// so steady frames skip grapheme.Runs and shaping and batch
				// all runs into one DrawImages call.
				x := 0.0
				n := 0
				it := fontsys.NewTextRunIter(t, face)
				for {
					run, f, ok := it.Next()
					if !ok {
						break
					}
					var glyphs []text.LazyGlyph
					if n < len(p.segs) {
						glyphs = p.segs[n].glyphs[:0]
					}
					glyphs = text.AppendLazyGlyphs(glyphs, run, f, nil)
					sg := rtlSeg{
						glyphFace: f,
						glyphs:    glyphs,
						W:         x,
						glyphAsc:  f.Metrics().HAscent,
					}
					if n < len(p.segs) {
						p.segs[n] = sg
					} else {
						p.segs = append(p.segs, sg)
					}
					n++
					x += text.AdvanceAt(run, len(run), f)
				}
				if n < len(p.segs) {
					clear(p.segs[n:])
					p.segs = p.segs[:n]
				}
				p.glyphFace = nil
				p.drawFace = face
				for j := range p.segs {
					sg := &p.segs[j]
					op.GeoM.Reset()
					op.GeoM.Translate(p.X*spec.Scale+sg.W, spec.Baseline-sg.glyphAsc)
					place(op)
					batch.AddLazyGlyphs(dst, sg.glyphs, op)
				}
				continue
			}
			if p.glyphFace != plain {
				p.glyphs = text.AppendLazyGlyphs(p.glyphs[:0], t, plain, nil)
				p.glyphFace = plain
			}
			if len(p.segs) > 0 {
				clear(p.segs)
				p.segs = nil
			}
			p.drawFace = face
			op.GeoM.Translate(p.X*spec.Scale, spec.Baseline-face.Metrics().HAscent)
			place(op)
			batch.AddLazyGlyphs(dst, p.glyphs, op)
			continue
		}
		gen, config := fontsys.Generation(), fontsys.ConfigGen()
		var chain *rtlChain
		right := p.X + p.W
		for j := range p.segs {
			sg := &p.segs[j]
			right -= sg.W
			if sg.glyphFace == nil || sg.glyphScale != spec.Scale || sg.glyphGen != gen || sg.glyphConfig != config {
				if chain == nil {
					chain = rtlFaces(st.Style, spec.Scale, p.lang)
				}
				t := spec.S[sg.Start:sg.End]
				face, rtl := chain.faceOf(t)
				var layoutOp text.LayoutOptions
				if rtl {
					// A right-to-left face starts at the right; its end is the left.
					layoutOp.PrimaryAlign = text.AlignEnd
				}
				sg.glyphs = text.AppendLazyGlyphs(sg.glyphs[:0], t, face, &layoutOp)
				sg.glyphFace = face
				sg.glyphScale = spec.Scale
				sg.glyphGen, sg.glyphConfig = gen, config
				sg.glyphAsc = face.Metrics().HAscent
			}
			op.GeoM.Reset()
			op.GeoM.Translate(right*spec.Scale, spec.Baseline-sg.glyphAsc)
			place(op)
			batch.AddLazyGlyphs(dst, sg.glyphs, op)
		}
	}
}
