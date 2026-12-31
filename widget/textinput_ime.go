package widget

import (
	"image"
	"strings"
	"unicode/utf8"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/textedit"
)

// IME callbacks, the editor's ggui.IMEHandler, after examples/textinput in
// the Ebitengine repository. The IME is the platform's when an app runs;
// tests substitute a fake through ggui.SetIME that feeds compositions and
// commits by hand.

// noIME is the IME of an editor another rebuilt over it took its own
// from: it composes nothing.
type noIME struct{}

func (noIME) Update(image.Rectangle) (bool, error) { return false, nil }
func (noIME) Confirm()                             {}
func (noIME) Cancel()                              {}
func (noIME) Rebase(string, string)                {}
func (noIME) Typed(string)                         {}

// imeOwner is the editor an IME serves. It is the IME's handler's one way
// to the editor, so that an editor rebuilt over another takes the IME over
// by pointing it at itself.
type imeOwner struct{ t *TextInputWidget }

// imeSession tells a new session where the caret is and the text around
// it, which is the range a replacing commit replaces.
func (t *TextInputWidget) imeSession() (caret image.Rectangle, before, after string) {
	t.syncFromBindingIfPending()
	lo, hi := t.ed.Selection()
	t.imeStart, t.imeEnd = 0, len(t.ed.Text)
	return t.caretBounds, t.ed.Text[:lo], t.ed.Text[hi:]
}

// confirmComposition commits any active IME preedit before a direct edit or
// caret move. When no composition is active, it leaves the platform IME
// session alive so Backspace, Delete, arrows, and clicks do not deactivate
// and reactivate the OS input context on every keystroke.
func (t *TextInputWidget) confirmComposition() {
	if t.composition != "" {
		t.ime.Confirm()
	}
}

// rebaseIME updates the active IME session and native surrounding-text context
// to match t.ed's current text and selection immediately.
func (t *TextInputWidget) rebaseIME() {
	lo, hi := t.ed.Selection()
	t.imeStart, t.imeEnd = 0, len(t.ed.Text)
	t.ime.Rebase(t.ed.Text[:lo], t.ed.Text[hi:])
}

// IME callbacks may pick up a same-frame write (such as a submit that
// cleared the field) but must never cancel a composition reentrantly.
func (t *TextInputWidget) syncFromBindingIfPending() {
	if t.composition == "" {
		t.syncBeforeEdit()
	}
}

// Direct input may confirm a preedit before the binding observer runs.
// Cancel a stale preedit first so it cannot overwrite the external write.
func (t *TextInputWidget) syncBeforeEdit() {
	v := reactive.Peek(t.value)
	if v == t.ed.Text {
		return
	}
	if t.composition != "" {
		t.cancelForBinding(v)
	}
	t.applyBinding(v)
	ggui.Invalidate(t.env)
}

// cancelForBinding runs outside the IME callbacks. A marked replacement
// temporarily selects the replaced span. Cancel it without deleting that
// span or carrying the IME's selection into the new text.
func (t *TextInputWidget) cancelForBinding(v string) {
	if t.composition != "" || (v == "" && t.Focused()) {
		t.collapseReplacement()
		t.ime.Cancel()
	}
}

// bindingSelection predicts the selection without sharing undo or redo
// storage with the live editor. An empty, unfocused field opens at the
// beginning. A collapsed caret at the end otherwise follows the text.
func (t *TextInputWidget) bindingSelection(v string) (anchor, caret int) {
	if !t.ed.HasSelection() && t.ed.Caret == len(t.ed.Text) && (t.ed.Text != "" || t.Focused()) {
		return len(v), len(v)
	}
	next := textedit.Editor{Text: v}
	if a := t.atoms; a != nil {
		// The same places of the value: an atom is not as long shown as
		// it is there.
		return next.Snap(a.fromSource(v, a.toSource(t.ed.Text, t.ed.Anchor))), next.Snap(a.fromSource(v, a.toSource(t.ed.Text, t.ed.Caret)))
	}
	return next.Snap(t.ed.Anchor), next.Snap(t.ed.Caret)
}

// applyBinding updates only local state. A session callback may call this
// while the IME is reading its context, so the caller owns any Rebase.
func (t *TextInputWidget) applyBinding(v string) {
	a, c := t.bindingSelection(v)
	t.ed.SetText(v)
	t.ed.Anchor, t.ed.Caret = a, c
	t.freeScroll = false
	t.imeStart, t.imeEnd = 0, len(v)
}

// pendingWrite is a value written to the binding that the editor has not
// taken in yet, which waits while a composition shows: the write cancels
// that one, as the binding's effect does.
func (t *TextInputWidget) pendingWrite() (string, bool) {
	if t.composition != "" {
		return "", false
	}
	v := reactive.Peek(t.value)
	return v, v != t.ed.Text
}

// snapPreeditCaret clamps a preedit caret offset into [0, len(text)] on a valid
// UTF-8 rune and CRLF boundary before rendering.
func snapPreeditCaret(text string, caret int) int {
	caret = min(max(caret, 0), len(text))
	for caret > 0 && caret < len(text) && !utf8.RuneStart(text[caret]) {
		caret--
	}
	if caret > 0 && caret < len(text) && text[caret-1] == '\r' && text[caret] == '\n' {
		caret--
	}
	return caret
}

// imeComposition shows preedit text at the caret; "" clears it.
func (t *TextInputWidget) imeComposition(text string, caret int) {
	if text != "" {
		t.syncFromBindingIfPending()
	}
	// If a replaced-composition preedit (holding the replaced surrounding text
	// selected in ed.Text) is cleared to empty by Backspace/unmark, delete the
	// replaced span now so it does not reappear selected and desync offsets.
	if text == "" && t.imeReplaced {
		t.imeReplaced = false
		if t.replace("") {
			t.commit()
		}
		t.imeStart, t.imeEnd = 0, len(t.ed.Text)
	}
	caret = snapPreeditCaret(text, caret)
	changed := t.composition != text
	t.composition, t.compCaret = text, caret
	if changed || text != "" {
		t.freeScroll = false
		t.blink = ggui.Now()
	}
	if changed && t.multiline {
		ggui.Invalidate(t.env)
	}
}

// imeCancelComposition ends a composition without applying it, as an input
// method that was cancelled or reset does: a composition that replaced
// surrounding text leaves that text as it was, the selection holding it
// collapsed to its end, where Escape leaves it.
func (t *TextInputWidget) imeCancelComposition() {
	t.collapseReplacement()
	t.imeComposition("", 0)
}

func (t *TextInputWidget) collapseReplacement() {
	if t.imeReplaced {
		t.imeReplaced = false
		t.ed.MoveTo(t.ed.Caret, false)
	}
}

// imeReplaceComposition selects the surrounding-text span replaced by a marked
// composition so the preedit renders in place without mutating ed.Text or
// firing reactive value writes until commit.
func (t *TextInputWidget) imeReplaceComposition(before, text, after string, caret int) {
	t.syncFromBindingIfPending()
	start, end := t.ed.Snap(t.imeStart), t.ed.Snap(t.imeEnd)
	if start > end {
		start, end = end, start
	}
	before, after = t.wholeAtoms(start, end, before, after)
	// An empty replacement composition deletes the replaced span immediately
	// rather than leaving it highlighted as a selection after preedit clears.
	if text == "" {
		t.imeReplaced = false
		oldA, oldC := t.ed.Anchor, t.ed.Caret
		t.ed.Anchor, t.ed.Caret = start, end
		if t.replace(before + after) {
			t.ed.MoveTo(start+len(before), false)
			t.commit()
		} else {
			t.ed.Anchor, t.ed.Caret = oldA, oldC
		}
		t.imeStart, t.imeEnd = 0, len(t.ed.Text)
		t.imeComposition("", 0)
		return
	}
	window := t.ed.Text[start:end]
	if len(before)+len(after) <= len(window) && strings.HasPrefix(window, before) && strings.HasSuffix(window, after) {
		lo := t.ed.Snap(start + len(before))
		hi := t.ed.Snap(end - len(after))
		t.ed.Anchor, t.ed.Caret = lo, max(lo, hi)
		t.imeReplaced = lo < hi
	} else {
		t.imeReplaced = false
		oldA, oldC := t.ed.Anchor, t.ed.Caret
		t.ed.Anchor, t.ed.Caret = start, end
		if t.replace(before + after) {
			t.ed.MoveTo(start+len(before), false)
			t.commit()
		} else {
			t.ed.Anchor, t.ed.Caret = oldA, oldC
		}
		t.imeStart, t.imeEnd = 0, len(t.ed.Text)
	}
	t.imeComposition(text, caret)
}

// imeCommit inserts committed text in place of the selection.
func (t *TextInputWidget) imeCommit(text string) {
	t.syncFromBindingIfPending()
	t.imeReplaced = false
	if t.replace(t.in(text)) {
		t.commit()
	}
	t.imeStart, t.imeEnd = 0, len(t.ed.Text)
}

// imeReplace applies a commit that rewrote the surrounding text the session
// was given: before + text + after replace that whole range.
func (t *TextInputWidget) imeReplace(before, text, after string) {
	t.syncFromBindingIfPending()
	t.imeReplaced = false
	start, end := t.ed.Snap(t.imeStart), t.ed.Snap(t.imeEnd)
	if start > end {
		start, end = end, start
	}
	before, after = t.wholeAtoms(start, end, before, after)
	text = t.in(text)
	oldA, oldC := t.ed.Anchor, t.ed.Caret
	t.ed.Anchor, t.ed.Caret = start, end
	if t.replace(before + text + after) {
		t.ed.MoveTo(start+len(before)+len(text), false)
		t.commit()
	} else {
		t.ed.Anchor, t.ed.Caret = oldA, oldC
	}
	t.imeStart, t.imeEnd = 0, len(t.ed.Text)
}

// HandleTick implements TickHandler: it runs the IME while focused.
func (t *TextInputWidget) HandleTick() bool {
	if !t.Focused() || t.IsDisabled() {
		if t.composition != "" {
			t.syncBeforeEdit()
		}
		t.ime.Confirm()
		return false
	}
	handled, err := t.ime.Update(t.caretBounds)
	if err != nil {
		t.imeErr = err
	}
	return handled
}
