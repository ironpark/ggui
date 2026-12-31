package paragraph

import (
	"math"
	"sort"

	"github.com/ironpark/ggui/internal/grapheme"
	"github.com/ironpark/ggui/internal/textlayout"
	"github.com/ironpark/ggui/internal/third_party/text"
	"github.com/ironpark/ggui/layout"
)

// Paragraph is text in several styles laid out as one: it wraps across
// style boundaries, ends a cut line with "…", and orders each line's
// pieces by the bidi algorithm. Offsets are bytes of Text, the runs'
// strings one after another.
type Paragraph struct {
	// LineBox makes the first and last lines boxes of their line height
	// too, as CSS lays lines out: half of a line's leading goes above the
	// first and half below the last. Without it the paragraph starts at
	// the first line's ascent and ends at the last one's descent.
	LineBox bool

	Text     string
	Runs     []Run
	Base     Style   // what an empty paragraph is measured in
	Scale    float64 // display scale measured at (<= 0 defaults to 1); outputs remain logical pixels
	RTL      bool    // the paragraph's base direction is right to left
	Lang     string
	Lines    []Line
	MaxLineH float64
	Size     layout.Size

	// Scratch buffers reused across Layout calls (faces are cleared before retention).
	spanBuf []textlayout.Span
	faceBuf []text.Face
}

// Run is one style's stretch of the text. Span is the caller's index for
// it. Pad is the space a line leaves before the run's first character and
// after its last, as the padding of an inline box is: a line breaks around
// it, and a run a line break cuts keeps it at the ends that are its own.
//
// A run with an Object is not text but a box set in the line of it, a
// widget's: its text is ObjectText, which holds its place among the
// offsets, and it measures as the Object does whatever its Style.
type Run struct {
	Start, End int
	Style      Style
	Span       int
	Pad        float64
	Object     *Object
}

// Object is a box a line carries among its text: W wide, reaching Ascent
// above the baseline and Descent below it.
type Object struct {
	W, Ascent, Descent float64
}

// ObjectText is the text of a Run with an Object: the object replacement
// character, which a line breaks around as around a letter.
const ObjectText = "\uFFFC"

// measure is the width in logical pixels of Text[lo:hi], a part of r, in
// face, the run's at scale: an Object's width is logical as it is.
func (r *Run) measure(text string, face text.Face, scale float64) float64 {
	if r.Object != nil {
		return r.Object.W
	}
	return textlayout.Width(text, face) / scale
}

// prefixWidths is the width in logical pixels of each prefix of text, a
// part of r, in face, the run's at scale, as textlayout.PrefixWidths gives
// it: an Object's is its own from its first byte on.
func (r *Run) prefixWidths(text string, face text.Face, scale float64) func(b int) float64 {
	if r.Object != nil {
		w := r.Object.W
		return func(b int) float64 {
			if b > 0 {
				return w
			}
			return 0
		}
	}
	w := textlayout.PrefixWidths(text, face)
	if scale == 1 {
		return w
	}
	return func(b int) float64 { return w(b) / scale }
}

// ends reports whether Text[lo:hi], the part of r on a line that is
// Text[a:b], holds r's start and its end. It holds an end when nothing of r
// is past it, and also when what is past it is not shown: the spaces a
// line break fell on and the line break itself lie between two lines, so a
// run that ends in them ends on the line before, and one that starts with
// them starts on the line after.
func (p *Paragraph) ends(r *Run, a, b, lo, hi int) (starts, ends bool) {
	starts = lo == r.Start || lo == a && blank(p.Text[r.Start:lo])
	ends = hi == r.End || hi == b && blank(p.Text[hi:r.End])
	return starts, ends
}

// blank reports whether s is only what a line break leaves out of the
// lines beside it: spaces, tabs and line breaks.
func blank(s string) bool {
	for i := 0; i < len(s); {
		if c := s[i]; c == ' ' || c == '\t' {
			i++
			continue
		}
		n := grapheme.LineBreak(s, i)
		if n == 0 {
			return false
		}
		i += n
	}
	return true
}

// pads is the padding before and after Text[lo:hi], the part of r on a
// line that is Text[a:b]: r's own at each of its ends the part holds.
func (p *Paragraph) pads(r *Run, a, b, lo, hi int) (before, after float64) {
	starts, ends := p.ends(r, a, b, lo, hi)
	if starts {
		before = r.Pad
	}
	if ends {
		after = r.Pad
	}
	return before, after
}

// Line is one laid-out line. S is what it draws: Text[Start:End], then
// "…" when the line was cut.
type Line struct {
	Start, End int
	S          string
	Styles     []LineStyle // their Run is the index of the run in Runs, -1 for Base
	Pieces     []Piece
	Width      float64
	Ascent     float64
	Descent    float64
	Baseline   float64 // below the paragraph's top

	// What Ascent and Descent are the larger of: the line's text, zero
	// when it has none, and the objects set in it.
	textAscent, textDescent float64
	objAscent, objDescent   float64
	hasText, hasObject      bool

	// rtlSegs backs all RTL pieces' segs on this line, reused across Layout calls.
	rtlSegs []rtlSeg
}

// StyleOf returns run i's style, or the base style for -1.
func (p *Paragraph) StyleOf(i int) Style {
	if i < 0 {
		return p.Base
	}
	return p.Runs[i].Style
}

// sanitizeScale returns s when it is a finite positive display scale, else 1.
func sanitizeScale(s float64) float64 {
	if s > 0 && !math.IsNaN(s) && !math.IsInf(s, 0) {
		return s
	}
	return 1
}

func (p *Paragraph) scale() float64 { return sanitizeScale(p.Scale) }

// firstRunAfter returns the smallest index i in p.Runs with p.Runs[i].End > pos,
// or len(p.Runs) when none.
func (p *Paragraph) firstRunAfter(pos int) int {
	lo, hi := 0, len(p.Runs)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if p.Runs[mid].End <= pos {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}

type faceCache struct {
	sc        float64
	faces     []text.Face
	baseFace  text.Face
	lastStyle Style
	lastFace  text.Face
}

func sameFaceStyle(a, b Style) bool {
	return a.Font == b.Font && a.Size == b.Size && a.Weight == b.Weight && a.Tracking == b.Tracking && a.Emoji == b.Emoji
}

// faceFrom returns run i's resolved face, populating faces[i] lazily and
// deduplicating consecutive identical run styles.
func (p *Paragraph) faceFrom(i int, fc *faceCache) text.Face {
	if i >= 0 && i < len(fc.faces) {
		if f := fc.faces[i]; f != nil {
			return f
		}
		st := p.Runs[i].Style
		var f text.Face
		if fc.lastFace != nil && sameFaceStyle(st, fc.lastStyle) {
			f = fc.lastFace
		} else {
			f = st.Face(fc.sc)
			fc.lastStyle, fc.lastFace = st, f
		}
		fc.faces[i] = f
		return f
	}
	if i >= 0 && i < len(p.Runs) {
		return p.Runs[i].Style.Face(fc.sc)
	}
	if fc.baseFace == nil {
		if fc.lastFace != nil && sameFaceStyle(p.Base, fc.lastStyle) {
			fc.baseFace = fc.lastFace
		} else {
			fc.baseFace = p.Base.Face(fc.sc)
			fc.lastStyle, fc.lastFace = p.Base, fc.baseFace
		}
	}
	return fc.baseFace
}

// width measures Text[a:b] in logical pixels, each run's part in its own
// face, with the padding of the runs' ends it holds.
func (p *Paragraph) width(a, b int) float64 {
	fc := faceCache{sc: p.scale()}
	return p.widthWith(a, b, &fc)
}

func (p *Paragraph) widthWith(a, b int, fc *faceCache) float64 {
	if a >= b {
		return 0
	}
	w := 0.0
	for i := p.firstRunAfter(a); i < len(p.Runs); i++ {
		r := &p.Runs[i]
		if r.Start >= b {
			break
		}
		lo, hi := max(a, r.Start), min(b, r.End)
		if lo < hi {
			before, after := p.pads(r, a, b, lo, hi)
			var face text.Face
			if r.Object == nil {
				face = p.faceFrom(i, fc)
			}
			w += before + r.measure(p.Text[lo:hi], face, fc.sc) + after
		}
	}
	return w
}

// prefix returns the logical width of Text[a:x] for any x in [a, b],
// shaping each run once. A run's padding counts from its first character
// on, and the padding after it once x is past its last.
func (p *Paragraph) prefix(a, b int) func(x int) float64 {
	fc := faceCache{sc: p.scale()}
	return p.prefixWith(a, b, &fc)
}

func (p *Paragraph) prefixWith(a, b int, fc *faceCache) func(x int) float64 {
	type part struct {
		lo, hi         int
		before         float64 // the width of the parts before this one
		padded, closed float64 // the padding before the part's text, and after it
		w              func(int) float64
	}
	var parts []part
	total := 0.0
	if a < b {
		for i := p.firstRunAfter(a); i < len(p.Runs); i++ {
			r := &p.Runs[i]
			if r.Start >= b {
				break
			}
			lo, hi := max(a, r.Start), min(b, r.End)
			if lo >= hi {
				continue
			}
			var face text.Face
			if r.Object == nil {
				face = p.faceFrom(i, fc)
			}
			w := r.prefixWidths(p.Text[lo:hi], face, fc.sc)
			padded, closed := p.pads(r, a, b, lo, hi)
			parts = append(parts, part{lo, hi, total, padded, closed, w})
			total += padded + w(hi-lo) + closed
		}
	}
	return func(x int) float64 {
		lo, hi := 0, len(parts)
		for lo < hi {
			mid := int(uint(lo+hi) >> 1)
			if parts[mid].hi < x {
				lo = mid + 1
			} else {
				hi = mid
			}
		}
		if lo < len(parts) {
			pt := parts[lo]
			switch {
			case x <= pt.lo:
				return pt.before
			case x >= pt.hi:
				return pt.before + pt.padded + pt.w(pt.hi-pt.lo) + pt.closed
			}
			return pt.before + pt.padded + pt.w(x-pt.lo)
		}
		return total
	}
}

// RunAt returns the run holding offset pos, the one before it when pos
// ends the text or falls in an empty run, or -1 when there is none.
func (p *Paragraph) RunAt(pos int) int {
	lo, hi := 0, len(p.Runs)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if p.Runs[mid].Start <= pos {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo - 1
}

// Layout breaks the text into lines no wider than maxW, as Text does: at
// spaces when wrap is set, else at hard breaks only; at most maxLines when
// that is positive, the last cut with "…" when text goes on past it; and
// with ellipsis every line too wide cut to fit.
func (p *Paragraph) Layout(maxW float64, wrap bool, maxLines int, ellipsis bool) {
	sc := p.scale()
	var faceArr [8]text.Face
	var faces []text.Face
	nRuns := len(p.Runs)
	usedFaceBuf := false
	switch {
	case nRuns <= len(faceArr):
		faces = faceArr[:nRuns]
	case cap(p.faceBuf) >= nRuns:
		faces = p.faceBuf[:nRuns]
		usedFaceBuf = true
	default:
		faces = make([]text.Face, nRuns)
		usedFaceBuf = true
	}
	fc := faceCache{sc: sc, faces: faces}
	widthFn := func(a, b int) float64 { return p.widthWith(a, b, &fc) }

	hasWidthLimit := maxW > 0
	wrapMaxW := 0.0
	if wrap && hasWidthLimit {
		wrapMaxW = maxW
	}
	var spanArr [16]textlayout.Span
	spanDst := spanArr[:0]
	if cap(p.spanBuf) > len(spanArr) {
		spanDst = p.spanBuf[:0]
	}
	var spans []textlayout.Span
	var truncated bool
	if maxLines > 0 {
		spans, truncated = textlayout.WrapSpansByLimitInto(spanDst, p.Text, widthFn, wrapMaxW, maxLines)
	} else {
		spans = textlayout.WrapSpansByInto(spanDst, p.Text, widthFn, wrapMaxW)
	}
	oldLen := len(p.Lines)
	if cap(p.Lines) < len(spans) {
		p.Lines = append(p.Lines[:cap(p.Lines)], make([]Line, len(spans)-cap(p.Lines))...)
	}
	p.Lines = p.Lines[:len(spans)]
	for i := len(spans); i < oldLen; i++ {
		p.Lines[:oldLen][i] = Line{}
	}
	for i, sp := range spans {
		styles := p.Lines[i].Styles
		clear(styles)
		pieces := p.Lines[i].Pieces
		clear(pieces)
		rtlSegs := p.Lines[i].rtlSegs
		clear(rtlSegs)
		p.Lines[i] = Line{Start: sp.Start, End: sp.End, Styles: styles[:0], Pieces: pieces[:0], rtlSegs: rtlSegs[:0]}
		ln := &p.Lines[i]
		if truncated && i == len(spans)-1 {
			var ell int
			ln.End, ell = p.cutWith(sp.Start, sp.End, maxW, &fc)
			p.buildLineWith(ln, true, ell, &fc)
			continue
		}
		if ellipsis && hasWidthLimit {
			if wrap {
				// Wrapped lines already fit maxW except for a single cluster or
				// object wider than maxW; build once and re-cut only on overflow.
				p.buildLineWith(ln, false, -1, &fc)
				if !textlayout.Fits(ln.Width, maxW) {
					styles = ln.Styles
					clear(styles)
					pieces = ln.Pieces
					clear(pieces)
					rtlSegs = ln.rtlSegs
					clear(rtlSegs)
					*ln = Line{Start: sp.Start, End: sp.End, Styles: styles[:0], Pieces: pieces[:0], rtlSegs: rtlSegs[:0]}
					var ell int
					ln.End, ell = p.cutWith(sp.Start, sp.End, maxW, &fc)
					p.buildLineWith(ln, true, ell, &fc)
				}
				continue
			}
			if !textlayout.Fits(widthFn(sp.Start, sp.End), maxW) {
				var ell int
				ln.End, ell = p.cutWith(sp.Start, sp.End, maxW, &fc)
				p.buildLineWith(ln, true, ell, &fc)
				continue
			}
		}
		p.buildLineWith(ln, false, -1, &fc)
	}
	if cap(spans) > len(spanArr) && cap(spans) <= 2048 {
		p.spanBuf = spans[:0]
	} else if cap(p.spanBuf) > 2048 {
		p.spanBuf = nil
	}
	if usedFaceBuf {
		clear(faces)
		if cap(faces) <= 1024 {
			p.faceBuf = faces[:0]
		} else {
			p.faceBuf = nil
		}
	}
	// Baselines: a line's ascent below the previous one's descent, with
	// the larger of the two lines' leading between, so that one style
	// spaces its lines exactly as Text does.
	w, y, maxH := 0.0, 0.0, 0.0
	for i := range p.Lines {
		ln := &p.Lines[i]
		maxH = max(maxH, ln.Ascent+ln.Descent)
		above, _ := p.reach(ln)
		if i == 0 {
			y = ln.Ascent
			if p.LineBox {
				// Half the leading above the first line, which is
				// less than nothing where an object makes the line
				// taller than its text is spaced: not into the object.
				y += p.leading(ln) / 2
				if ln.hasObject {
					y = max(y, above)
				}
			}
		} else {
			prev := &p.Lines[i-1]
			_, below := p.reach(prev)
			// For text this is never less than the two reaches: the
			// larger leading is at least the halves of both. It is
			// less between two lines an object makes tall, whose
			// leading is how much taller than their spacing they are,
			// and those are set no closer than their objects reach.
			step := prev.Descent + ln.Ascent + max(p.leading(prev), p.leading(ln))
			// Whichever side of its baseline an object is on: one that
			// stands on it reaches nothing below, and still makes its
			// line taller than the text is spaced. Line boxes stand
			// right on each other, so there the step is the
			// reaches alone: the larger leading would add half of the
			// text's again to a line its object already fills.
			if prev.hasObject || ln.hasObject {
				if p.LineBox {
					step = below + above
				} else {
					step = max(step, below+above)
				}
			}
			y += step
		}
		ln.Baseline = y
		w = max(w, ln.Width)
	}
	h := 0.0
	if n := len(p.Lines); n > 0 {
		last := &p.Lines[n-1]
		h = last.Baseline + last.Descent
		if p.LineBox {
			h += p.leading(last) / 2
			if _, below := p.reach(last); last.hasObject {
				h = max(h, last.Baseline+below)
			}
		}
	}
	p.MaxLineH = maxH
	p.Size = layout.Sz(w, h)
}

// leading is the space a line's styles ask for beyond its glyphs: the
// largest line height there less the ascent and descent.
func (p *Paragraph) leading(ln *Line) float64 {
	spacing := 0.0
	for _, st := range ln.Styles {
		r := p.StyleOf(st.Run)
		spacing = max(spacing, r.Size*r.LineHeight)
	}
	if len(ln.Styles) == 0 {
		r := p.StyleOf(p.RunAt(ln.Start))
		spacing = r.Size * r.LineHeight
	}
	return spacing - ln.Ascent - ln.Descent
}

// reach is how far ln reaches above its baseline and below it, to where
// the next line may begin: its text with half of the text's own leading on
// either side, as a line box has it, and its objects whole. Leading is the
// text's to give up, in lines set closer than their font is tall; an
// object is a box, and no line is set over it.
func (p *Paragraph) reach(ln *Line) (above, below float64) {
	if !ln.hasText {
		return ln.objAscent, ln.objDescent
	}
	half := (p.leading(ln) + ln.Ascent + ln.Descent - ln.textAscent - ln.textDescent) / 2
	above, below = ln.textAscent+half, ln.textDescent+half
	if ln.hasObject {
		above, below = max(above, ln.objAscent), max(below, ln.objDescent)
	}
	return above, below
}

// cutWith returns where Text[a:b] ends so that it and "…" fit in maxW, at a
// grapheme boundary with the spaces before it dropped, and the run whose
// style draws the "…". When maxW <= 0 (unconstrained width), the line's text
// is kept intact (with trailing spaces trimmed before "…").
func (p *Paragraph) cutWith(a, b int, maxW float64, fc *faceCache) (int, int) {
	ell := p.RunAt(max(b-1, a))
	if !(maxW > 0) {
		keep := b
		for keep > a && (p.Text[keep-1] == ' ' || p.Text[keep-1] == '\t') {
			keep--
		}
		return keep, ell
	}
	room := maxW - textlayout.Width(textlayout.Ellipsis, p.faceFrom(ell, fc))/fc.sc
	keep := textlayout.EllipsizeBy(p.Text, a, b, p.prefixWith(a, b, fc), room)
	for keep > a && (p.Text[keep-1] == ' ' || p.Text[keep-1] == '\t') {
		keep--
	}
	return keep, ell
}

// buildLineWith fills in ln's styles, pieces and metrics. A cut line ends in
// "…" drawn in run ell's style, or the base style for -1.
func (p *Paragraph) buildLineWith(ln *Line, cut bool, ell int, fc *faceCache) {
	ln.S = p.Text[ln.Start:ln.End]
	if ln.Start < ln.End {
		for i := p.firstRunAfter(ln.Start); i < len(p.Runs); i++ {
			r := &p.Runs[i]
			if r.Start >= ln.End {
				break
			}
			lo, hi := max(ln.Start, r.Start), min(ln.End, r.End)
			if lo >= hi {
				continue
			}
			st := LineStyle{Start: lo - ln.Start, End: hi - ln.Start, Style: r.Style, Run: i, Object: r.Object}
			st.Starts, st.Ends = p.ends(r, ln.Start, ln.End, lo, hi)
			st.PadStart, st.PadEnd = p.pads(r, ln.Start, ln.End, lo, hi)
			ln.Styles = append(ln.Styles, st)
		}
	}
	if cut {
		n := len(ln.S)
		ln.S += textlayout.Ellipsis
		ln.Styles = append(ln.Styles, LineStyle{Start: n, End: len(ln.S), Style: p.StyleOf(ell), Run: ell})
	}
	for _, st := range ln.Styles {
		if st.Object != nil {
			if !ln.hasObject {
				ln.objAscent, ln.objDescent, ln.hasObject = st.Object.Ascent, st.Object.Descent, true
				continue
			}
			ln.objAscent, ln.objDescent = max(ln.objAscent, st.Object.Ascent), max(ln.objDescent, st.Object.Descent)
			continue
		}
		m := p.faceFrom(st.Run, fc).Metrics()
		ln.textAscent, ln.textDescent, ln.hasText = max(ln.textAscent, m.HAscent/fc.sc), max(ln.textDescent, m.HDescent/fc.sc), true
	}
	if len(ln.Styles) == 0 {
		m := p.faceFrom(p.RunAt(ln.Start), fc).Metrics()
		ln.textAscent, ln.textDescent, ln.hasText = m.HAscent/fc.sc, m.HDescent/fc.sc, true
	}
	ln.Ascent, ln.Descent = max(ln.textAscent, ln.objAscent), max(ln.textDescent, ln.objDescent)
	ln.Pieces, ln.rtlSegs = layoutLineAtInto(ln.Pieces, ln.rtlSegs, ln.S, ln.Styles, p.RTL, p.Lang, fc.sc, fc.faces, &fc.baseFace)
	ln.Width = Width(ln.Pieces)
}

// LineX is where line i starts in a paragraph w wide aligned at align.
func (p *Paragraph) LineX(i int, w, align float64) float64 {
	return (w - p.Lines[i].Width) * align
}

// LineAt returns the line at y below the paragraph's top: the one whose
// band, split halfway between baselines, holds it.
func (p *Paragraph) LineAt(y float64) int {
	n := len(p.Lines)
	if n <= 1 {
		return 0
	}
	return sort.Search(n-1, func(i int) bool {
		a, b := &p.Lines[i], &p.Lines[i+1]
		return y < (a.Baseline+a.Descent+b.Baseline-b.Ascent)/2
	})
}

// OffsetAt returns the text offset nearest at, a point relative to the
// paragraph's top-left corner in a box w wide aligned at align.
func (p *Paragraph) OffsetAt(at layout.Point, w, align float64) int {
	if len(p.Lines) == 0 {
		return 0
	}
	i := p.LineAt(at.Y)
	ln := &p.Lines[i]
	b := CaretAt(ln.S, ln.Pieces, ln.Styles, at.X-p.LineX(i, w, align))
	return ln.Start + min(b, ln.End-ln.Start)
}

// Rects yields the boxes, relative to the paragraph's top-left corner,
// that cover Text[lo:hi] in a box w wide aligned at align.
func (p *Paragraph) Rects(lo, hi int, w, align float64, yield func(layout.Rect)) {
	if lo >= hi || len(p.Lines) == 0 {
		return
	}
	i := sort.Search(len(p.Lines), func(i int) bool { return p.Lines[i].End > lo })
	for ; i < len(p.Lines); i++ {
		ln := &p.Lines[i]
		if ln.Start >= hi {
			break
		}
		a, b := max(lo, ln.Start), min(hi, ln.End)
		if a >= b {
			continue
		}
		x := p.LineX(i, w, align)
		top := ln.Baseline - ln.Ascent
		SpanX(ln.S, ln.Pieces, ln.Styles, a-ln.Start, b-ln.Start, func(x0, x1 float64) {
			yield(layout.Rct(layout.Pt(x+x0, top), layout.Sz(x1-x0, ln.Ascent+ln.Descent)))
		})
	}
}
