package widget

import (
	"image"
	"image/color"
	"math"
	"strings"
	"time"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/fontsys"
	"github.com/ironpark/ggui/internal/textlayout"
	"github.com/ironpark/ggui/internal/third_party/text"
	"github.com/ironpark/ggui/internal/xutil"
	"github.com/ironpark/ggui/widget/internal/editlayout"
)

// caretBlink is how long the caret shows and hides for.
const caretBlink = 530 * time.Millisecond

// caretBlinkTimeout stops caret blinking after 10 s without input (GTK-style),
// resting solid visible so an idle focused editor lets the GPU reach 0 fps.
const caretBlinkTimeout = 10 * time.Second

// blinkWake returns when a caret that toggles every period since start next
// changes, for WakeAt.
func blinkWake(start, now time.Time, period time.Duration) time.Time {
	n := now.Sub(start)/period + 1
	return start.Add(n * period)
}

// px converts a logical length or coordinate to dst's Image pixels, as
// Canvas.Px does, in the float64 a GeoM takes.
func px(dst *ggui.Canvas, v float64) float64 { return v * dst.Scale() }

// inputView is the part of the editor's text a paint shows: the lines
// first to last of shown, as wrapped breaks it, drawn in clip, line i's
// top left at x0 and i spacings below y0, each line h tall, and the
// caret's top left at caret.
type inputView struct {
	clip        *ggui.Canvas
	shown       string
	wrapped     *editlayout.Wrap
	first, last int
	x0, y0      float64
	spacing, h  float64
	caret       ggui.Point
}

// top is where line i of v starts down the canvas.
func (v *inputView) top(i int) float64 { return v.y0 + float64(i)*v.spacing }

// setCaretBounds records the caret's visible rectangle for the native IME
// and CaretRect, and reports it to dst when this editor has focus so overlays
// painted later in the frame can mark it occluded.
func (t *TextInputWidget) setCaretBounds(dst *ggui.Canvas, r, caret ggui.Rect) {
	vis := r
	if dst != nil {
		vis = dst.Visible(r)
	}
	c := caret.Intersect(vis)
	if dst != nil {
		if sz := dst.Size(); sz.W > 0 && sz.H > 0 {
			if _, placed := dst.WindowRect(c); placed {
				c = c.Intersect(ggui.Rect{Size: sz})
			}
		}
	}
	if c.Empty() {
		t.caretBounds = image.Rectangle{}
		t.caretRect = ggui.Rect{}
	} else {
		x0, y0 := int(c.Origin.X), int(c.Origin.Y)
		x1, y1 := max(x0+1, int(c.Origin.X+c.Size.W)), max(y0+1, int(c.Origin.Y+c.Size.H))
		t.caretBounds = image.Rect(x0, y0, x1, y1)
		t.caretRect = c
	}
	if dst != nil && t.Focused() && !t.IsDisabled() {
		dst.ReportCaret(c)
	}
}

// Paint implements Widget.
func (t *TextInputWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	t.inter.Sync()
	// Where it is being painted is recorded first: describing it reports
	// where its characters are, which is measured from here.
	t.rect = r
	if dst != nil {
		t.scale = dst.Scale()
	}
	if !t.IsDisabled() {
		dst.HitPointer(r, t)
		dst.HitKey(r, t)
		dst.HitCursor(r, ggui.CursorShapeText)
	}
	// Hit registration adopts the previous selection. Describe it in
	// this frame, and keep disabled editors readable as well.
	dst.Describe(r, t)
	if t.multiline {
		t.paintLines(dst, r)
		return
	}

	shown, caret := t.rendered()
	v := inputView{shown: shown, last: 1, y0: r.Origin.Y, h: t.height()}
	v.wrapped = t.wrap(shown)
	bl := t.bidiAt(v.wrapped, 0)
	var caretX, total float64
	if bl != nil {
		scale := t.measureScale()
		caretX, total = bl.X(caret)/scale, bl.Width()/scale
	} else {
		caretX, total = t.advanceTo(shown, caret), t.advanceTo(shown, len(shown))
	}
	t.caretScroll(caretX, caretX, r.Size.W-1, total-r.Size.W+1)
	v.x0 = r.Origin.X - t.scroll
	v.caret = ggui.Pt(v.x0+caretX, v.y0)
	caretRect := ggui.Rct(v.caret, ggui.Sz(1, v.h))
	if dst == nil || dst.Image == nil {
		t.setCaretBounds(dst, r, caretRect)
		return
	}
	v.clip = dst.Clip(r)
	t.paintAtomBackgrounds(&v)
	t.paintSelection(&v)

	op := &t.drawOp
	*op = text.DrawOptions{}
	op.GeoM.Translate(px(dst, v.x0), px(dst, v.y0))
	if placeholder := t.placeholder.Current(); shown == "" && placeholder != "" {
		op.ColorScale.ScaleWithColor(t.muted)
		fontsys.DrawText(v.clip.Image, placeholderLines(placeholder, false)[0], t.face(dst.Scale()), op)
	} else {
		var batch text.GlyphBatch
		t.drawText(&batch, &v, 0, t.textColors(shown), op)
		batch.Flush(v.clip.Image)
		t.paintAtomWidgets(v.clip, &v)
	}

	t.paintComposition(&v)
	t.paintCaret(&v)
	t.setCaretBounds(dst, r, caretRect)
}

// paintLines is Paint for a Multiline editor: wrapped lines that scroll
// vertically (and horizontally with NoWrap) with the wheel, scrollbar thumb,
// or caret movement.
func (t *TextInputWidget) paintLines(dst *ggui.Canvas, r ggui.Rect) {
	t.width = r.Size.W
	shown, caret := t.rendered()
	if shown != t.scrollText || caret != t.scrollCaret {
		t.freeScroll = false
		t.scrollText, t.scrollCaret = shown, caret
	}
	wrapped := t.wrap(shown)
	nLines := wrapped.LineCount()
	li := wrapped.LineOf(caret)
	caretX := t.xAt(wrapped, li, caret)
	caretY := float64(li) * t.spacing()
	h := t.height()
	contentH := t.linesHeight(nLines)
	t.contentH = contentH
	maxY := contentH - r.Size.H
	if maxY < scrollSlack {
		maxY = 0
	}
	if t.freeScroll {
		t.scroll = xutil.Clamp(t.scroll, 0, maxY)
	} else {
		t.scroll = scrollToFit(t.scroll, caretY, caretY+h, r.Size.H, maxY)
	}
	v := inputView{shown: shown, wrapped: wrapped, x0: r.Origin.X, y0: r.Origin.Y - t.scroll, spacing: t.spacing(), h: h}
	v.first, v.last = t.visibleLines(&v, nLines, r)
	if t.noWrap {
		maxW := 0.0
		for i := v.first; i < v.last; i++ {
			if w := t.wrappedLineWidth(wrapped, i, t.bidiAt(wrapped, i)); w > maxW {
				maxW = w
			}
		}
		if !t.freeScroll {
			if w := t.wrappedLineWidth(wrapped, li, t.bidiAt(wrapped, li)); w > maxW {
				maxW = w
			}
		}
		t.contentW = maxW
		maxX := max(maxW-(r.Size.W-1), 0)
		if t.freeScroll {
			t.scrollX = xutil.Clamp(t.scrollX, 0, maxX)
		} else {
			t.scrollX = scrollToFit(t.scrollX, caretX, caretX, r.Size.W-1, maxX)
		}
	} else {
		t.scrollX = 0
		t.contentW = 0
	}
	v.x0 = r.Origin.X - t.scrollX
	v.caret = ggui.Pt(v.x0+caretX, v.y0+caretY)
	caretRect := ggui.Rct(v.caret, ggui.Sz(1, v.h))
	if dst != nil && dst.Image != nil {
		v.clip = dst.Clip(r)
		t.paintAtomBackgrounds(&v)
		t.paintSelection(&v)

		op := &t.drawOp
		*op = text.DrawOptions{}
		if placeholder := t.placeholder.Current(); shown == "" && placeholder != "" {
			// The text drawer stacks no lines of its own: each line of the
			// placeholder goes on a line of the field, as typed text would.
			op.ColorScale.ScaleWithColor(t.muted)
			lines := placeholderLines(placeholder, true)
			pFirst, pLast := t.visibleLines(&v, len(lines), r)
			for i := pFirst; i < pLast; i++ {
				op.GeoM.Reset()
				op.GeoM.Translate(px(dst, v.x0), px(dst, v.top(i)))
				fontsys.DrawText(v.clip.Image, lines[i], t.face(dst.Scale()), op)
			}
		} else {
			colors := t.textColors(shown)
			var batch text.GlyphBatch
			for i := v.first; i < v.last; i++ {
				t.drawText(&batch, &v, i, colors, op)
			}
			batch.Flush(v.clip.Image)
			t.paintAtomWidgets(v.clip, &v)
		}

		t.paintComposition(&v)
		t.paintCaret(&v)
	}
	t.paintScrollBar(dst, r, contentH, maxY)
	t.setCaretBounds(dst, r, caretRect)
}

// paintScrollBar draws a vertical scrollbar thumb when a multiline editor's
// text is taller than its painted height, matching ScrollWidget's thumb style
// and interaction.
func (t *TextInputWidget) paintScrollBar(dst *ggui.Canvas, r ggui.Rect, contentH, maxY float64) {
	t.thumbHit = ggui.Rect{}
	track := r.Size.H
	style := t.env.ScrollStyle()
	bar := ggui.ResolveColor(style.Color, t.env)
	if dst == nil || bar == nil || contentH-track < scrollSlack || track <= 0 || maxY <= 0 {
		t.thumbDragging, t.thumbHovered = false, false
		return
	}
	active := t.thumbHovered || t.thumbDragging
	amount := dst.Ease(ggui.Anchor{Rect: r, ID: textInputThumb{t}.HitID()}, scrollThumbHoverSlot, xutil.Pick(active, 1.0, 0.0), t.env.Motion(style.Duration))
	fill := bar
	if amount > 0 {
		fill = ggui.LerpColor(bar, style.HoverColor, amount*xutil.Pick(t.thumbDragging, .28, .18))
	}
	thumb := t.thumbLength()
	at := (track - thumb) * t.scroll / maxY
	var visual ggui.Rect
	visual, t.thumbHit = thumbRects(style, r, false, at, thumb, amount)
	if !t.IsDisabled() {
		dst.HitPointer(t.thumbHit, textInputThumb{t})
		dst.HitCursor(t.thumbHit, ggui.CursorShapePointer)
	}
	dst.Clip(r).FillRoundRect(visual, min(visual.Size.W, visual.Size.H)/2, fill)
}

func (t *TextInputWidget) thumbLength() float64 {
	track := t.rect.Size.H
	if t.contentH <= 0 {
		return 0
	}
	return min(track, max(track*track/t.contentH, 16))
}

// caretScroll clamps the scroll to between zero and limit, then moves it
// as little as keeps the caret's stretch, lo to hi along the scroll, in a
// window view long.
func (t *TextInputWidget) caretScroll(lo, hi, view, limit float64) {
	t.scroll = scrollToFit(t.scroll, lo, hi, view, limit)
}

func scrollToFit(scroll, lo, hi, view, limit float64) float64 {
	scroll = xutil.Clamp(scroll, 0, max(limit, 0))
	if hi-scroll > view {
		scroll = hi - view
	}
	if lo-scroll < 0 {
		scroll = lo
	}
	return scroll
}

// visibleLines returns the [first, last) lines of n, spaced as v's, that
// intersect r, in O(1), so lines scrolled out of view are neither
// measured nor drawn.
func (t *TextInputWidget) visibleLines(v *inputView, n int, r ggui.Rect) (first, last int) {
	sp, h := v.spacing, v.h
	if n <= 0 || !(sp > 0) {
		return 0, max(n, 0)
	}
	lo := math.Floor((t.scroll - h) / sp)
	hi := math.Ceil((t.scroll+r.Size.H)/sp) + 1
	if lo >= float64(n) {
		return n, n
	}
	if lo > 0 {
		first = int(lo)
	}
	if hi <= float64(first) {
		return first, first
	}
	if hi >= float64(n) {
		last = n
	} else {
		last = int(hi)
	}
	for first < last && v.top(first)+h < r.Origin.Y {
		first++
	}
	for last > first && v.top(last-1) > r.Origin.Y+r.Size.H {
		last--
	}
	return first, last
}

// eachLine calls fn with the part of [lo, hi) that falls on each line of
// v in view, as x offsets, extending to the line's end when the range
// runs on.
func (t *TextInputWidget) eachLine(v *inputView, lo, hi int, fn func(i int, a, b float64)) {
	if v.first >= v.last {
		return
	}
	nLines := v.wrapped.LineCount()
	start := max(v.first, v.wrapped.LineOf(lo))
	for i := start; i < v.last; i++ {
		sp := v.wrapped.Span(i)
		if sp.Start > hi {
			break
		}
		if lo > sp.End {
			continue
		}
		// A range that runs on past the line takes a space's width at
		// its end, which shows the line break in it.
		runOn := 0.0
		if hi > sp.End && i+1 < nLines {
			runOn = t.advance(" ")
		}
		t.spanX(shownLine{text: v.shown, span: sp, bidi: t.bidiAt(v.wrapped, i), wrap: v.wrapped, line: i}, lo, hi, runOn, func(a, b float64) { fn(i, a, b) })
	}
}

// paintSelection fills the selection behind the text on the lines of v in
// view, while the editor has the focus and nothing is being composed.
func (t *TextInputWidget) paintSelection(v *inputView) {
	if !t.Focused() || t.composition != "" || !t.ed.HasSelection() {
		return
	}
	lo, hi := t.ed.Selection()
	t.eachLine(v, lo, hi, func(i int, a, b float64) {
		v.clip.FillRect(ggui.Rct(ggui.Pt(v.x0+a, v.top(i)), ggui.Sz(b-a, v.h)), t.selection)
	})
}

// paintComposition underlines the text the IME is composing.
func (t *TextInputWidget) paintComposition(v *inputView) {
	if t.composition == "" {
		return
	}
	lo, _ := t.ed.Selection()
	t.eachLine(v, lo, lo+len(t.composition), func(i int, a, b float64) {
		v.clip.FillRect(ggui.Rct(ggui.Pt(v.x0+a, v.top(i)+v.h-1), ggui.Sz(b-a, 1)), t.resolved.Color)
	})
}

// paintCaret draws the caret while the editor has the focus, in the half
// of each blink it shows in, and wakes the frame for the blink's next turn.
// After caretBlinkTimeout without input (or while the OS window is unfocused),
// the caret rests solid visible without scheduling further wakes.
func (t *TextInputWidget) paintCaret(v *inputView) {
	if !t.Focused() {
		return
	}
	now := ggui.FrameTime()
	if !ggui.WindowFocused() {
		t.winBlurred = true
		v.clip.FillRect(ggui.Rct(v.caret, ggui.Sz(1, v.h)), t.resolved.Color)
		return
	}
	if t.winBlurred {
		t.winBlurred = false
		t.blink = now
	}
	if t.blink.IsZero() || now.Before(t.blink) {
		t.blink = now
	}
	if now.Sub(t.blink) >= caretBlinkTimeout {
		v.clip.FillRect(ggui.Rct(v.caret, ggui.Sz(1, v.h)), t.resolved.Color)
		return
	}
	caret := ggui.Rct(v.caret, ggui.Sz(1, v.h))
	if t.offloadCaret(v.clip, caret) {
		return
	}
	if (now.Sub(t.blink)/caretBlink)%2 == 0 {
		v.clip.FillRect(caret, t.resolved.Color)
	}
	ggui.WakeAt(blinkWake(t.blink, now, caretBlink))
}

// offloadCaret hands the caret's blink to the OS compositor: shown and
// hidden by turns from when it last moved, as many times as fit in
// caretBlinkTimeout, then shown, all while the window draws nothing. A
// window that draws keeps the GPU's memory for two seconds after, so a
// caret blinking by frames keeps it for as long as it blinks.
func (t *TextInputWidget) offloadCaret(dst *ggui.Canvas, caret ggui.Rect) bool {
	if !dst.SupportsOffload() {
		return false
	}
	if t.caretLayer == 0 {
		t.caretLayer = ggui.NextNativeLoopID()
	}
	return dst.Offload(caret, ggui.OffloadSpec{
		ID:     t.caretLayer,
		Layers: []ggui.MotionLayer{ggui.BlinkLayer(t.caretLayer, t.resolved.Color, t.blink, caretBlink, caretBlinkTimeout)},
	})
}

// PaintCustom replaces the standard text drawing, for segmented editors such
// as Input OTP. The callback returns the logical caret bounds used by the native
// IME. The caller owns hit regions and semantics and forwards keyboard events
// and HandleTick to this editor. Layout must have run first.
func (t *TextInputWidget) PaintCustom(dst *ggui.Canvas, r ggui.Rect, paint func(*ggui.Canvas, ggui.Rect, TextInputState) ggui.Rect) {
	t.rect = r
	if dst != nil {
		t.scale = dst.Scale()
	}
	caret := paint(dst, r, t.EditingState())
	t.setCaretBounds(dst, r, caret)
}

// placeholderLines splits a placeholder into the lines a field shows: one
// per line of a multiline field, and one line with spaces for its breaks
// in a single-line field, which has room for no other.
func placeholderLines(s string, multiline bool) []string {
	var lines []string
	for _, line := range textlayout.Lines(s) {
		lines = append(lines, line)
	}
	if multiline {
		return lines
	}
	return []string{strings.Join(lines, " ")}
}

type shownLine struct {
	text string
	span textlayout.Span
	bidi *editlayout.Line
	wrap *editlayout.Wrap
	line int
}

// spanX calls fn with the stretches, from the line's left edge, that the
// offsets lo to hi of the text cover on the line's span of it, laid out as
// its bidi layout, or as it is when that is nil: one stretch, or one per
// piece of a reordered line. runOn more is covered past the line's end.
func (t *TextInputWidget) spanX(line shownLine, lo, hi int, runOn float64, fn func(a, b float64)) {
	sp, bl := line.span, line.bidi
	a, b := max(lo, sp.Start), min(hi, sp.End)
	if bl == nil {
		if !t.password && t.multiline && line.wrap != nil {
			scale := t.measureScale()
			prefix := t.layout.Prefix(line.wrap, line.line)
			fn(prefix(a-sp.Start)/scale, prefix(b-sp.Start)/scale+runOn)
			return
		}
		if sp.Start == 0 {
			fn(t.advanceTo(line.text, a), t.advanceTo(line.text, b)+runOn)
			return
		}
		fn(t.advance(line.text[sp.Start:a]), t.advance(line.text[sp.Start:b])+runOn)
		return
	}
	scale := t.measureScale()
	bl.SpanX(a-sp.Start, b-sp.Start, func(x0, x1 float64) { fn(x0/scale, x1/scale) })
	if runOn > 0 {
		end := bl.Width() / scale
		fn(end, end+runOn)
	}
}

// drawText draws line i of v: in the style's colour, and the pieces colors
// colours each in its own. The line is shaped once, in either direction, and
// queued into batch glyph by glyph in its piece's colour, or, where it keeps
// no glyphs, again within where each piece stands. op is reused.
func (t *TextInputWidget) drawText(batch *text.GlyphBatch, v *inputView, i int, colors []TextColor, op *text.DrawOptions) {
	s, sp, bl := v.shown, v.wrapped.Span(i), t.bidiAt(v.wrapped, i)
	origin := ggui.Pt(v.x0, v.top(i))
	line := s[sp.Start:sp.End]
	if len(colors) == 0 {
		t.drawWrappedLine(batch, v.clip, v.wrapped, i, line, bl, origin, op, t.resolved.Color)
		return
	}
	t.pieces = colorPieces(t.pieces[:0], sp, colors)
	if len(t.pieces) == 1 {
		t.drawWrappedLine(batch, v.clip, v.wrapped, i, line, bl, origin, op, t.pieceColor(t.pieces[0]))
		return
	}
	if bl == nil {
		var glyphs []text.LazyGlyph
		if scale := t.measureScale(); !t.password && t.multiline && sanitizeScale(v.clip.Scale()) == scale {
			if plain := fontsys.PlainFace(t.face(scale), line); plain != nil {
				glyphs = t.layout.Glyphs(v.wrapped, i, plain)
				if t.drawGlyphs(batch, v.clip, glyphs, sp, origin, op) {
					return
				}
			}
		}
		if batch != nil {
			batch.Flush(v.clip.Image)
		}
		t.drawPieces(v, i, line, glyphs, origin, op)
		return
	}
	if batch != nil {
		batch.Flush(v.clip.Image)
	}
	h := t.height()
	w := t.wrappedLineWidth(v.wrapped, i, bl)
	for _, p := range t.pieces {
		col := t.pieceColor(p)
		t.spanX(shownLine{text: s, span: sp, bidi: bl, wrap: v.wrapped, line: i}, p.Start, p.End, 0, func(a, b float64) {
			// A glyph may stand out past the line's ends, as an italic's
			// does: the clip there runs on.
			if a <= 0 {
				a -= h
			}
			if b >= w {
				b += h
			}
			t.drawLine(nil, v.clip.ClipReusing(&t.pieceClip, ggui.Rct(ggui.Pt(origin.X+a, origin.Y), ggui.Sz(b-a, h))), line, bl, origin, op, col)
		})
	}
}

// drawGlyphs queues glyphs, the line sp's, each in the colour of the piece of
// t.pieces its text is in. It queues nothing and returns false when a glyph
// is of two pieces, as a ligature may be.
func (t *TextInputWidget) drawGlyphs(batch *text.GlyphBatch, dst *ggui.Canvas, glyphs []text.LazyGlyph, sp textlayout.Span, origin ggui.Point, op *text.DrawOptions) bool {
	t.pieceColors = t.pieceColors[:0]
	for _, p := range t.pieces {
		var c ggfx.ColorScale
		c.ScaleWithColor(t.pieceColor(p))
		t.pieceColors = append(t.pieceColors, text.GlyphColor{End: p.End - sp.Start, Scale: c})
	}
	op.GeoM.Reset()
	op.ColorScale.Reset()
	op.GeoM.Translate(px(dst, origin.X), px(dst, origin.Y))
	if batch != nil {
		return batch.AddColoredGlyphs(dst.Image, glyphs, op, t.pieceColors)
	}
	return text.DrawColoredGlyphs(dst.Image, glyphs, op, t.pieceColors)
}

// drawPieces draws line i of v, which has no right-to-left text, once for
// each of t.pieces, within where the piece stands: from glyphs, or shaped
// as it is drawn when those are nil.
func (t *TextInputWidget) drawPieces(v *inputView, i int, line string, glyphs []text.LazyGlyph, origin ggui.Point, op *text.DrawOptions) {
	sp, h := v.wrapped.Span(i), t.height()
	var prefix func(int) float64
	if !t.password && t.multiline {
		scale := t.measureScale()
		tbl := t.layout.PrefixTable(v.wrapped, i)
		prefix = func(b int) float64 { return tbl.X(line, b-sp.Start) / scale }
	} else {
		prefix = t.prefixWidthsOf(v.shown, sp)
	}
	w := prefix(sp.End)
	for _, p := range t.pieces {
		col := t.pieceColor(p)
		a, b := prefix(p.Start), prefix(p.End)
		// A glyph may stand out past the line's ends, as an italic's
		// does: the clip there runs on.
		if a <= 0 {
			a -= h
		}
		if b >= w {
			b += h
		}
		clipped := v.clip.ClipReusing(&t.pieceClip, ggui.Rct(ggui.Pt(origin.X+a, origin.Y), ggui.Sz(b-a, h)))
		if glyphs == nil {
			t.drawLine(nil, clipped, line, nil, origin, op, col)
			continue
		}
		op.GeoM.Reset()
		op.ColorScale.Reset()
		op.GeoM.Translate(px(clipped, origin.X), px(clipped, origin.Y))
		op.ColorScale.ScaleWithColor(col)
		text.DrawLazyGlyphs(clipped.Image, glyphs, op)
	}
}

// pieceColor is the colour p is drawn in: its own, or the style's.
func (t *TextInputWidget) pieceColor(p TextColor) color.Color {
	if p.Color == nil {
		return t.resolved.Color
	}
	return ggui.ResolveColor(p.Color, t.env)
}

// drawWrappedLine draws line i of r, reusing cached lazy glyphs on r's hard
// line for plain LTR multiline text and batching them into batch.
func (t *TextInputWidget) drawWrappedLine(batch *text.GlyphBatch, dst *ggui.Canvas, r *editlayout.Wrap, i int, line string, bl *editlayout.Line, origin ggui.Point, op *text.DrawOptions, col color.Color) {
	if bl == nil && !t.password && t.multiline {
		scale := sanitizeScale(dst.Scale())
		if scale == t.measureScale() {
			if plain := fontsys.PlainFace(t.face(scale), line); plain != nil {
				glyphs := t.layout.Glyphs(r, i, plain)
				op.GeoM.Reset()
				op.ColorScale.Reset()
				op.GeoM.Translate(px(dst, origin.X), px(dst, origin.Y))
				op.ColorScale.ScaleWithColor(col)
				if batch != nil {
					batch.AddLazyGlyphs(dst.Image, glyphs, op)
				} else {
					text.DrawLazyGlyphs(dst.Image, glyphs, op)
				}
				return
			}
		}
	}
	t.drawLine(batch, dst, line, bl, origin, op, col)
}

// wrappedLineWidth is how wide line i of r is laid out as bl, reusing the
// cached physical width on r's hard line when available.
func (t *TextInputWidget) wrappedLineWidth(r *editlayout.Wrap, i int, bl *editlayout.Line) float64 {
	if bl != nil {
		return bl.Width() / t.measureScale()
	}
	if !t.password && t.multiline {
		return t.layout.Width(r, i) / t.measureScale()
	}
	return t.lineWidth(r.Text(), r.Span(i), nil)
}

// lineWidth is how wide the line sp of s is laid out as bl, or as it is
// when bl is nil.
func (t *TextInputWidget) lineWidth(s string, sp textlayout.Span, bl *editlayout.Line) float64 {
	if bl != nil {
		return bl.Width() / t.measureScale()
	}
	return t.advance(s[sp.Start:sp.End])
}

// drawLine draws line, laid out as bl or as it is when bl is nil, with its
// top left at origin, in col. op is reused.
func (t *TextInputWidget) drawLine(batch *text.GlyphBatch, dst *ggui.Canvas, line string, bl *editlayout.Line, origin ggui.Point, op *text.DrawOptions, col color.Color) {
	if bl == nil {
		if batch != nil {
			batch.Flush(dst.Image)
		}
		op.GeoM.Reset()
		op.ColorScale.Reset()
		op.GeoM.Translate(px(dst, origin.X), px(dst, origin.Y))
		op.ColorScale.ScaleWithColor(col)
		fontsys.DrawText(dst.Image, t.display(line), t.face(dst.Scale()), op)
		return
	}
	scale := sanitizeScale(dst.Scale())
	baseline := t.face(scale).Metrics().HAscent
	if batch != nil {
		bl.DrawBatch(batch, dst.Image, &t.pieceOp, scale/t.measureScale(), baseline,
			func(int) color.Color { return col },
			func(op *text.DrawOptions) { op.GeoM.Translate(px(dst, origin.X), px(dst, origin.Y)) })
		return
	}
	bl.Draw(dst.Image, &t.pieceOp, scale/t.measureScale(), baseline,
		func(int) color.Color { return col },
		func(op *text.DrawOptions) { op.GeoM.Translate(px(dst, origin.X), px(dst, origin.Y)) })
}

// textColors is what Colors says of shown, nil for none or a password.
func (t *TextInputWidget) textColors(shown string) []TextColor {
	if t.password || shown == "" {
		return nil
	}
	if t.colors == nil {
		return t.atomColors(shown, nil)
	}
	return t.atomColors(shown, t.colors(shown))
}

// colorPieces appends to out the pieces of the line sp that colors
// colours, those between them with no Color: in order, none empty,
// covering the line. A stretch out of order, overlapping the one before,
// is left out.
func colorPieces(out []TextColor, sp textlayout.Span, colors []TextColor) []TextColor {
	add := func(a, b int, c color.Color) {
		if a < b {
			out = append(out, TextColor{Start: a, End: b, Color: c})
		}
	}
	lo, hi := 0, len(colors)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if colors[mid].End <= sp.Start {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	at := sp.Start
	for _, c := range colors[lo:] {
		if c.Start >= sp.End {
			break
		}
		a, b := max(c.Start, sp.Start), min(c.End, sp.End)
		if b <= a || a < at {
			continue
		}
		add(at, a, nil)
		add(a, b, c.Color)
		at = b
	}
	add(at, sp.End, nil)
	return out
}
