package widget

import (
	"math"
	"runtime"
	"strings"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/grapheme"
	"github.com/ironpark/ggui/internal/textedit"
	"github.com/ironpark/ggui/internal/textlayout"
	"github.com/ironpark/ggui/internal/xutil"
	"github.com/ironpark/ggui/platform"
	"github.com/ironpark/ggui/widget/internal/editlayout"
)

// isDarwin reports macOS, whose redo is Shift+Cmd+Z rather than Ctrl+Y.
const isDarwin = runtime.GOOS == "darwin"

// ConsumesKey implements KeyConsumer: editing keys stay with the editor.
// Escape and the function keys pass through, to a dialog's Escape or a
// bare-key shortcut such as F3, unless the editor used them: during a
// composition, where the input method may use them, Escape to drop a
// held-back edit, or OnKey to take either.
func (t *TextInputWidget) ConsumesKey(ev ggui.KeyEvent) bool {
	return !t.IsDisabled() && ev.Kind == ggui.KeyPress && (!passesThrough(ev.Key) || t.passUsed)
}

// passesThrough reports whether the editor leaves k to what comes after
// it, unless it used the key: Escape, and F1 to F24, which edit nothing.
func passesThrough(k ggui.KeyboardKey) bool {
	return k == ggui.KeyEscape || k >= ggui.KeyF1 && k <= ggui.KeyF24
}

// ClaimsChord implements ChordClaimer: the editing chords stay with the
// editor while it has the focus, ahead of any shortcut or menu action on
// the same chord. Those are the clipboard, undo and select-all chords, and
// the modified arrows, Home, End and deletes; ⌘/Ctrl+Enter too when the
// editor submits with it; and any key ClaimKeys claims.
func (t *TextInputWidget) ClaimsChord(ev ggui.KeyEvent) bool {
	if ev.Kind != ggui.KeyPress || t.IsDisabled() {
		return false
	}
	if t.claims != nil && t.composition == "" && t.claims(ev) {
		return true
	}
	return t.editingChord(ev)
}

// editingChord reports whether ev is one of the editor's own chords: a
// clipboard, undo or select-all chord, a modified arrow, Home, End or
// delete, or ⌘/Ctrl+Enter when the editor submits with it.
func (t *TextInputWidget) editingChord(ev ggui.KeyEvent) bool {
	m := ev.Mods
	if !(m.Ctrl || m.Alt || m.Meta) {
		return false
	}
	switch ev.Key {
	case ggui.KeyA, ggui.KeyC, ggui.KeyX, ggui.KeyV, ggui.KeyZ:
		return m.Cmd()
	case ggui.KeyY:
		return m.Cmd() && !isDarwin
	case ggui.KeyArrowLeft, ggui.KeyArrowRight, ggui.KeyHome, ggui.KeyEnd, ggui.KeyBackspace, ggui.KeyDelete:
		return true
	case ggui.KeyArrowUp, ggui.KeyArrowDown:
		return t.multiline
	case ggui.KeyEnter, ggui.KeyNumpadEnter:
		return t.multiline && t.onSubmit != nil && m.Cmd()
	}
	return false
}

// indexAt returns the byte offset in the text nearest to a logical point.
func (t *TextInputWidget) indexAt(p ggui.Point) int {
	r := t.wrap(t.ed.Text)
	li := 0
	if t.multiline {
		li = xutil.Clamp(int((p.Y-t.rect.Origin.Y+t.scroll)/t.spacing()), 0, r.LineCount()-1)
	}
	x := p.X - t.rect.Origin.X
	if t.multiline {
		x += t.scrollX
	} else {
		x += t.scroll
	}
	return t.indexOnLine(r, li, x)
}

// indexOnLine returns the grapheme boundary on line i of r nearest x.
// Measuring partial emoji sequences can give the same width as the whole
// glyph, so rune boundaries would put the caret inside a joined emoji or
// modifier.
func (t *TextInputWidget) indexOnLine(r *editlayout.Wrap, i int, x float64) int {
	sp := r.Span(i)
	if bl := t.bidiAt(r, i); bl != nil {
		return sp.Start + bl.At(x*t.measureScale())
	}
	if !t.password && t.multiline {
		scale := t.measureScale()
		tbl := t.layout.PrefixTable(r, i)
		return sp.Start + tbl.OffsetAt(t.ed.Text[sp.Start:sp.End], x*scale)
	}
	best, bestDist := sp.Start, math.Inf(1)
	width := t.prefixWidths(sp)
	for pos := sp.Start; ; pos = grapheme.Next(t.ed.Text, pos) {
		d := math.Abs(width(pos) - x)
		if d < bestDist {
			best, bestDist = pos, d
		}
		if pos >= sp.End {
			break
		}
	}
	return best
}

// moveLine moves the caret to the nearest position on the line above
// (dir < 0) or below, keeping its x.
func (t *TextInputWidget) moveLine(dir int, extend bool) {
	r := t.wrap(t.ed.Text)
	li := r.LineOf(t.ed.Caret)
	x := t.xAt(r, li, t.ed.Caret)
	to := li + dir
	switch {
	case to < 0:
		t.ed.MoveTo(0, extend)
	case to >= r.LineCount():
		t.ed.MoveTo(len(t.ed.Text), extend)
	default:
		t.ed.MoveTo(t.indexOnLine(r, to, x), extend)
	}
}

// metaLine returns the ends Meta moves and deletes to, the macOS form of
// Home and End: the ends of the line the caret is on, which in a
// single-line field are the ends of the text.
func (t *TextInputWidget) metaLine() (int, int) {
	if !t.multiline {
		return 0, len(t.ed.Text)
	}
	return t.lineBounds()
}

// lineBounds returns the start and end of the line the caret is on.
func (t *TextInputWidget) lineBounds() (int, int) {
	r := t.wrap(t.ed.Text)
	sp := r.Span(r.LineOf(t.ed.Caret))
	return sp.Start, sp.End
}

// HandleKey implements KeyHandler.
func (t *TextInputWidget) HandleKey(ev ggui.KeyEvent) {
	if t.IsDisabled() && ev.Kind != ggui.KeyBlur {
		t.passUsed = false
		return
	}
	switch ev.Kind {
	case ggui.KeyFocus:
		t.inter.Focused = true
		t.blink = ggui.Now()
	case ggui.KeyBlur:
		t.syncBeforeEdit()
		t.ime.Confirm()
		t.inter.Focused = false
		t.committed()
		if t.onBlur != nil {
			t.onBlur(t.out(t.ed.Text))
		}
	case ggui.KeyText:
		// Text arrives through the IME, on every platform. Outside a running
		// app, as under a Probe, there is no platform IME, so typed text
		// arrives here instead, as it would without one, and the IME
		// commits it then.
		t.ime.Typed(ev.Text)
	case ggui.KeyPress:
		t.syncBeforeEdit()
		// A key that passes through stays during a composition, where the
		// input method may use it, as a Japanese one converts with F6 to F10.
		t.passUsed = passesThrough(ev.Key) && t.composition != ""
		if t.composition == "" && t.onKey != nil && t.onKey(ev) {
			t.passUsed = passesThrough(ev.Key)
			return
		}
		// Escape drops an edit a Committer holds back, and only then stays
		// with the editor, so a dialog around a clean field still closes.
		if c, ok := t.committer(); ok && ev.Key == ggui.KeyEscape && t.composition == "" && c.Revert() {
			t.passUsed = true
			t.syncBeforeEdit()
			t.rebaseIME()
			return
		}
		t.key(ev.Key, ev.Mods)
	}
}

// key applies one key press. It is split by what the key does, and each
// group reports whether anything it changed has to reach the binding: a key
// the editor does not act on, or one that bailed out (Undo with nothing to
// undo, an arrow in a single-line field), leaves the value alone.
func (t *TextInputWidget) key(k ggui.KeyboardKey, m ggui.Mods) {
	before := t.ed.Caret
	if t.editKey(k, m) || t.clipboardKey(k, m) || t.historyKey(k, m) {
		t.commit()
		t.settleAtoms(before, false)
		t.rebaseIME()
		return
	}
	t.moveKey(k, m)
	if t.atoms != nil {
		// Left and Right step over an atom; any other key leaves the caret
		// at the nearer end of one.
		t.settleAtoms(before, k == ggui.KeyArrowLeft || k == ggui.KeyArrowRight)
		t.rebaseIME()
	}
}

// wordWise reports whether the modifiers held ask for the word-wise form of
// a motion or a delete: Alt (Option) anywhere, or Ctrl without Meta. Ctrl
// stands in for Cmd off macOS, but no Cmd shortcut uses an arrow or a
// delete, which is why Ctrl+Left jumps a word on Windows and Linux.
func wordWise(m ggui.Mods) bool { return m.Alt || (m.Ctrl && !m.Meta) }

// editKey handles the keys that change the text: Enter, Escape and the two
// deletes, which with Meta delete to the ends of the line, as Cmd+Backspace
// and Cmd+Fn+Backspace do on macOS. Enter in a single-line field submits
// instead, which commits through committed rather than through the caller.
func (t *TextInputWidget) editKey(k ggui.KeyboardKey, m ggui.Mods) bool {
	switch k {
	case ggui.KeyEnter, ggui.KeyNumpadEnter:
		if t.multiline && !m.Cmd() {
			t.confirmComposition()
			return t.replace("\n")
		}
		// End the IME session on submit so platforms whose surrounding-text
		// updates are a no-op (notably macOS TSM) flush and discard any
		// buffered word or autocorrect state before the next input.
		t.ime.Confirm()
		if t.onSubmit != nil {
			t.onSubmit(t.out(t.ed.Text))
		}
		t.committed()
		t.syncBeforeEdit()
		t.rebaseIME()
	case ggui.KeyEscape:
		if t.composition != "" {
			t.imeReplaced = false
			t.ime.Cancel()
		}
		t.ed.MoveTo(t.ed.Caret, false)
		t.rebaseIME()
		t.freeScroll = false
		t.blink = ggui.Now()
	case ggui.KeyBackspace:
		t.confirmComposition()
		if m.Meta && !t.ed.HasSelection() {
			lo, _ := t.metaLine()
			to := min(lo, t.ed.Caret)
			return t.deleteWith(func(ed *textedit.Editor) bool { return ed.DeleteTo(to) })
		}
		word := wordWise(m)
		return t.deleteWith(func(ed *textedit.Editor) bool { return ed.Backspace(word) })
	case ggui.KeyDelete:
		t.confirmComposition()
		if m.Meta && !t.ed.HasSelection() {
			_, hi := t.metaLine()
			to := max(hi, t.ed.Caret)
			return t.deleteWith(func(ed *textedit.Editor) bool { return ed.DeleteTo(to) })
		}
		word := wordWise(m)
		return t.deleteWith(func(ed *textedit.Editor) bool { return ed.DeleteForward(word) })
	}
	return false
}

// deleteWith runs a deletion as applyDelete does, an atom it reaches into
// going whole.
func (t *TextInputWidget) deleteWith(run func(*textedit.Editor) bool) bool {
	anchor, caret := t.ed.Anchor, t.ed.Caret
	t.deleteAtoms(run)
	if t.applyDelete(run) {
		return true
	}
	// Refused by Filter: what it would have taken does not stay selected.
	t.ed.Anchor, t.ed.Caret = anchor, caret
	return false
}

// moveKey handles the keys that move the caret. Shift extends the selection
// and Meta jumps to the ends of the text; in a multiline field Up and Down
// step by line and Home and End stay within one.
func (t *TextInputWidget) moveKey(k ggui.KeyboardKey, m ggui.Mods) {
	switch k {
	case ggui.KeyArrowUp, ggui.KeyArrowDown:
		if !t.multiline {
			return
		}
		t.confirmComposition()
		if m.Meta {
			t.ed.MoveTo(xutil.Pick(k == ggui.KeyArrowUp, 0, len(t.ed.Text)), m.Shift)
		} else {
			t.moveLine(xutil.Pick(k == ggui.KeyArrowUp, -1, 1), m.Shift)
		}
		t.rebaseIME()
		t.freeScroll = false
		t.blink = ggui.Now()
	case ggui.KeyArrowLeft, ggui.KeyArrowRight:
		t.confirmComposition()
		dir := xutil.Pick(k == ggui.KeyArrowLeft, -1, 1)
		if m.Meta {
			lo, hi := t.metaLine()
			t.ed.MoveTo(xutil.Pick(dir < 0, lo, hi), m.Shift)
		} else {
			t.ed.MoveBy(dir, wordWise(m), m.Shift)
		}
		t.rebaseIME()
		t.freeScroll = false
		t.blink = ggui.Now()
	case ggui.KeyHome, ggui.KeyEnd:
		t.confirmComposition()
		lo, hi := 0, len(t.ed.Text)
		if t.multiline && !m.Cmd() {
			lo, hi = t.lineBounds()
		}
		t.ed.MoveTo(xutil.Pick(k == ggui.KeyHome, lo, hi), m.Shift)
		t.rebaseIME()
		t.freeScroll = false
		t.blink = ggui.Now()
	}
}

// clipboardKey handles the Cmd/Ctrl shortcuts that move text in and out of
// the field: select all, copy, cut and paste. A password field is never
// copied out of, though cutting still deletes. Reports whether the text
// mutated.
func (t *TextInputWidget) clipboardKey(k ggui.KeyboardKey, m ggui.Mods) bool {
	if !m.Cmd() {
		return false
	}
	switch k {
	case ggui.KeyA:
		t.confirmComposition()
		t.ed.SelectAll()
		t.rebaseIME()
		t.freeScroll = false
		t.blink = ggui.Now()
	case ggui.KeyC:
		if t.ed.HasSelection() && !t.password {
			ggui.CurrentClipboard().Write(t.out(t.ed.Selected()))
		}
	case ggui.KeyX:
		if t.ed.HasSelection() {
			t.confirmComposition()
			if !t.password {
				ggui.CurrentClipboard().Write(t.out(t.ed.Selected()))
			}
			return t.replace("")
		}
	case ggui.KeyV:
		return t.paste()
	}
	return false
}

// paste replaces the selection with the clipboard's text, its line breaks
// made \n, and in a single-line field spaces. With no text there, an image
// goes to OnPasteImage instead, which leaves the text alone when it takes
// it. Reports whether the text mutated.
func (t *TextInputWidget) paste() bool {
	t.confirmComposition()
	clip := ggui.CurrentClipboard().Read()
	if clip == "" {
		if t.onPasteImage != nil {
			if png, ok := platform.ReadImage(ggui.CurrentClipboard()); ok {
				t.onPasteImage(png)
			}
		}
		return false
	}
	// Every line break comes in as "\n", or in a field of one line as a
	// space: "\r\n", and the rarer ones a line would break at as well.
	var b strings.Builder
	for start, line := range textlayout.Lines(clip) {
		if start > 0 {
			b.WriteString(xutil.Pick(t.multiline, "\n", " "))
		}
		b.WriteString(line)
	}
	return t.replace(t.in(b.String()))
}

// historyKey handles the Cmd/Ctrl shortcuts for undo and redo. Both report
// false with nothing left on the stack, so an exhausted history writes
// nothing back.
func (t *TextInputWidget) historyKey(k ggui.KeyboardKey, m ggui.Mods) bool {
	if !m.Cmd() {
		return false
	}
	switch k {
	case ggui.KeyZ:
		t.confirmComposition()
		if m.Shift {
			return t.ed.Redo()
		}
		return t.ed.Undo()
	case ggui.KeyY:
		// Ctrl+Y is redo everywhere but macOS, which uses Shift+Cmd+Z.
		if isDarwin {
			return false
		}
		t.confirmComposition()
		return t.ed.Redo()
	}
	return false
}

// CaptureDrag implements ggui.DragCapturer: a drag that selects in a field
// inside a drag source selects, and does not drag the source.
func (t *TextInputWidget) CaptureDrag() bool { return !t.IsDisabled() }

// HandlePointer implements PointerHandler: clicks place the caret, drags
// and repeated clicks select, and the wheel scrolls a multiline editor.
func (t *TextInputWidget) HandlePointer(ev ggui.PointerEvent) bool {
	if ev.Kind == ggui.PointerCancel {
		t.clicks = textedit.Clicks{}
		return true
	}
	if t.IsDisabled() {
		return false
	}
	switch ev.Kind {
	case ggui.PointerDown:
		if ev.Button != ggui.MouseButtonLeft {
			return false
		}
		t.syncBeforeEdit()
		t.confirmComposition()
		t.clicks.Press(&t.ed, ggui.ClockTime(), ev.Pos, t.indexAt, ev.Mods.Shift)
		if !t.multiline && t.clicks.Count() >= 3 {
			// The line of a single-line field is all of its text,
			// whatever line breaks its value holds.
			t.ed.SelectAll()
		}
		t.settleAtoms(t.ed.Caret, false)
		t.rebaseIME()
		t.freeScroll = false
		t.blink = ggui.Now()
		return true
	case ggui.PointerDrag:
		if t.clicks.Drag(&t.ed, ev.Pos, t.indexAt) {
			t.settleAtoms(t.ed.Caret, false)
			t.rebaseIME()
			t.freeScroll = false
			t.blink = ggui.Now()
		} else {
			ggui.NoRepaint()
		}
		return true
	case ggui.PointerScroll:
		if !t.multiline {
			return false
		}
		return t.scrollWheel(ev)
	case ggui.PointerUp, ggui.PointerTap, ggui.PointerMove, ggui.PointerEnter, ggui.PointerExit:
		ggui.NoRepaint()
		return true
	}
	return false
}

func (t *TextInputWidget) maxScrollY() float64 {
	over := t.contentH - t.rect.Size.H
	if over < scrollSlack {
		return 0
	}
	return over
}

func (t *TextInputWidget) maxScrollX() float64 {
	if !t.noWrap {
		return 0
	}
	over := t.contentW - (t.rect.Size.W - 1)
	if over < scrollSlack {
		return 0
	}
	return over
}

func (t *TextInputWidget) scrollWheel(ev ggui.PointerEvent) bool {
	by := ev.ScrollBy()
	moved := false
	if by.Y != 0 {
		if limit := t.maxScrollY(); limit > 0 {
			next := xutil.Clamp(t.scroll-by.Y, 0, limit)
			if next != t.scroll {
				t.scroll = next
				moved = true
			}
		}
	}
	if by.X != 0 && t.noWrap {
		if limit := t.maxScrollX(); limit > 0 {
			next := xutil.Clamp(t.scrollX-by.X, 0, limit)
			if next != t.scrollX {
				t.scrollX = next
				moved = true
			}
		}
	}
	if moved {
		t.freeScroll = true
	}
	return moved
}

func (t *TextInputWidget) thumbGrab(ev ggui.PointerEvent) bool {
	if ev.Button != ggui.MouseButtonLeft || !t.thumbHit.Contains(ev.Pos) || t.rect.Size.H <= t.thumbLength() {
		return false
	}
	t.thumbDragging = true
	t.thumbDragStart = ev.Pos.Y
	t.thumbDragOffset = t.scroll
	t.freeScroll = true
	return true
}

func (t *TextInputWidget) thumbDrag(ev ggui.PointerEvent) bool {
	if !t.thumbDragging {
		return false
	}
	travel := t.rect.Size.H - t.thumbLength()
	if travel > 0 {
		if limit := t.maxScrollY(); limit > 0 {
			next := xutil.Clamp(t.thumbDragOffset+(ev.Pos.Y-t.thumbDragStart)*limit/travel, 0, limit)
			if next != t.scroll {
				t.scroll = next
				ggui.RepaintAll()
			} else {
				ggui.NoRepaint()
			}
			t.freeScroll = true
			return true
		}
	}
	ggui.NoRepaint()
	return true
}

func (t *TextInputWidget) thumbRelease(ev ggui.PointerEvent) bool {
	if !t.thumbDragging || ev.Button != ggui.MouseButtonLeft {
		return false
	}
	t.thumbDragging = false
	return true
}

// textInputThumb handles pointer interaction for a multiline editor's
// vertical scrollbar thumb without registering a separate key handler.
type textInputThumb struct{ input *TextInputWidget }

func (h textInputThumb) HandlePointer(ev ggui.PointerEvent) bool {
	t := h.input
	switch ev.Kind {
	case ggui.PointerMove, ggui.PointerEnter:
		hovered := t.thumbHit.Contains(ev.Pos)
		if hovered == t.thumbHovered {
			ggui.NoRepaint()
		}
		t.thumbHovered = hovered
		return hovered
	case ggui.PointerExit:
		if !t.thumbHovered {
			ggui.NoRepaint()
		}
		t.thumbHovered = false
		return true
	case ggui.PointerDown:
		return t.thumbGrab(ev)
	case ggui.PointerDrag:
		return t.thumbDrag(ev)
	case ggui.PointerCancel:
		t.thumbDragging, t.thumbHovered = false, false
		return true
	case ggui.PointerUp:
		return t.thumbRelease(ev)
	case ggui.PointerTap:
		if t.thumbHit.Contains(ev.Pos) {
			ggui.NoRepaint()
			return true
		}
		return false
	case ggui.PointerScroll:
		// Let wheel events fall through to the underlying TextInputWidget hit
		// region (t.rect) so scrolling damages only t.rect instead of RepaintAll.
		return false
	}
	return false
}

func (h textInputThumb) CaptureTouchDrag() bool { return h.input.thumbDragging }
func (h textInputThumb) CaptureDrag() bool      { return h.input.thumbDragging }
func (h textInputThumb) HitID() any {
	t := h.input
	if id := t.HitID(); id != nil {
		if cur, ok := t.thumbID.(struct{ InputThumb any }); !ok || !xutil.Same(cur.InputThumb, id) {
			t.thumbID = struct{ InputThumb any }{id}
		}
		return t.thumbID
	}
	if cur, ok := t.thumbID.(struct{ InputThumb ggui.Rect }); !ok || cur.InputThumb != t.rect {
		t.thumbID = struct{ InputThumb ggui.Rect }{t.rect}
	}
	return t.thumbID
}
