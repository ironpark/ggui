package widget

import (
	"image"
	"strings"
	"unicode/utf8"

	"github.com/ironpark/ggui"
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

// syncFromBindingIfPending takes in a write to the binding made earlier in the
// same frame, which the binding's effect only reaches the editor with after the
// frame's input: an OnSubmit that clears the field, followed in the frame by
// the next syllable the input method commits, has that syllable land in the
// cleared field rather than after the text submitted. The effect then finds
// the editor holding the binding's value already and does nothing, avoiding a
// double Reset. It waits while a composition shows: the write cancels that one,
// as the effect does.
func (t *TextInputWidget) syncFromBindingIfPending() {
	v, ok := t.pendingWrite()
	if !ok {
		return
	}
	atEnd := t.keepsCaretAtEnd()
	t.ed.SetText(v)
	if atEnd {
		t.ed.MoveTo(len(v), false)
	}
	t.freeScroll = false
	ggui.Invalidate(t.env)
	t.imeStart, t.imeEnd = 0, len(t.ed.Text)
}

// keepsCaretAtEnd reports whether a caret at the end stays there when the
// binding is written from outside, after a path appended or a message
// recalled into the field. Text loaded into an empty field not being typed
// in, as a file opened, is read from its start.
func (t *TextInputWidget) keepsCaretAtEnd() bool {
	return !t.ed.HasSelection() && t.ed.Caret == len(t.ed.Text) && (t.ed.Text != "" || t.Focused())
}

// pendingWrite is a value written to the binding that the editor has not
// taken in yet, which waits while a composition shows: the write cancels
// that one, as the binding's effect does.
func (t *TextInputWidget) pendingWrite() (string, bool) {
	if t.composition != "" {
		return "", false
	}
	v := ggui.Untrack(t.value.Get)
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
		t.ed.Replace("")
		t.commit()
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
	if t.imeReplaced {
		t.imeReplaced = false
		t.ed.MoveTo(t.ed.Caret, false)
	}
	t.imeComposition("", 0)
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
	// An empty replacement composition deletes the replaced span immediately
	// rather than leaving it highlighted as a selection after preedit clears.
	if text == "" {
		t.imeReplaced = false
		t.ed.Anchor, t.ed.Caret = start, end
		t.ed.Replace(before + after)
		t.ed.MoveTo(start+len(before), false)
		t.commit()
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
		t.ed.Anchor, t.ed.Caret = start, end
		t.ed.Replace(before + after)
		t.ed.MoveTo(start+len(before), false)
		t.commit()
		t.imeStart, t.imeEnd = 0, len(t.ed.Text)
	}
	t.imeComposition(text, caret)
}

// imeCommit inserts committed text in place of the selection.
func (t *TextInputWidget) imeCommit(text string) {
	t.syncFromBindingIfPending()
	t.imeReplaced = false
	t.ed.Replace(text)
	t.commit()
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
	t.ed.Anchor, t.ed.Caret = start, end
	t.ed.Replace(before + text + after)
	t.ed.MoveTo(start+len(before)+len(text), false)
	t.commit()
	t.imeStart, t.imeEnd = 0, len(t.ed.Text)
}

// HandleTick implements TickHandler: it runs the IME while focused.
func (t *TextInputWidget) HandleTick() bool {
	if !t.Focused() || t.IsDisabled() {
		t.ime.Confirm()
		return false
	}
	handled, err := t.ime.Update(t.caretBounds)
	if err != nil {
		t.imeErr = err
	}
	return handled
}
