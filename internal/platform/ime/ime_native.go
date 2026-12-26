// Copyright 2026 The ggfx Authors
// SPDX-License-Identifier: Apache-2.0

//go:build !js

// Package ime drives the platform's input method for ggui's text widgets on
// the desktop. ggwd reports what the input method does as CompositionEvent
// and TextEvent, in the order it happened and stamped with a sequence number
// (see ggwd.Window.SetTextInputOrdered); ggui hands each one, in turn, to the
// Driver of the widget that holds the window's input method, which applies
// it to the widget through its Handler at once. There is no queue and no
// session: the widget's text is the one copy of the truth, read back through
// Handler.Session whenever an event replaces text around the caret.
//
// The browser build keeps exp/textinput's backend, which composes in a
// hidden text area.
package ime

import (
	"image"
	"unicode/utf8"

	"github.com/ironpark/ggwd"
)

// Target is the part of a *ggwd.Window a Window drives, so that tests can
// substitute a fake for a native window.
type Target interface {
	DeviceScaleFactor() float64
	SetTextInputEnabled(enabled bool)
	SetTextInputRect(x, y, width, height float64)
	SetTextInputContextAt(before, after string, seq uint64)
	ResetTextInput(upToSeq uint64)
}

// contextFrames is how many frames ends a context push is kept pending for,
// re-pushed when newer IME input is seen meanwhile: ggwd drops a push whose
// sequence is older than input the user has made since, which the push only
// learns of when that input reaches the UI goroutine, a frame or so later.
const contextFrames = 2

// Window is the input-method state of one native window: whether text input
// is on, where the caret is, the surrounding text last handed over, the
// newest IME sequence seen, and the Driver holding it. Its methods run on the
// UI goroutine.
type Window struct {
	target   Target
	enabled  bool
	occluded bool            // the focused caret is clipped or covered on screen
	rect     image.Rectangle // the caret last asked for by the editor
	sent     image.Rectangle // the rect last handed to the window
	scale    float64         // the window's scale when sent was handed over
	rectSet  bool

	ctxSet        bool   // before and after were handed over
	before, after string // the context last handed to the window
	seq           uint64 // the newest IME event sequence dispatched for this window
	pushedSeq     uint64 // seq as the last context push carried it
	pending       int    // frame ends left to watch the last push for; see EndFrame

	owner *Driver
}

// NewWindow returns the state of a window whose text input t drives.
func NewWindow(t Target) *Window { return &Window{target: t} }

// Enabled reports whether native text input is on.
func (w *Window) Enabled() bool { return w.enabled }

// Owner returns the Driver holding the window's input method, or nil.
func (w *Window) Owner() *Driver { return w.owner }

// Seq returns the newest IME sequence number NoteSeq was given.
func (w *Window) Seq() uint64 { return w.seq }

// NoteSeq records that an IME event stamped seq was dispatched. Sequence
// numbers grow; 0, which a backend that stamps none reports, is ignored.
func (w *Window) NoteSeq(seq uint64) {
	if seq > w.seq {
		w.seq = seq
	}
}

// enable turns native text input on.
func (w *Window) enable() {
	if !w.enabled {
		w.target.SetTextInputEnabled(true)
		w.enabled = true
	}
}

// Disable turns native text input off, for a frame that ends with no editor
// holding the focus, and lets the Driver holding it go, dropping what it
// still composed without applying it.
func (w *Window) Disable() {
	if o := w.owner; o != nil {
		w.owner = nil
		o.cancelLocal()
	}
	if w.enabled {
		w.target.SetTextInputEnabled(false)
	}
	w.enabled = false
	w.occluded = false
	w.ctxSet = false
	w.pending = 0
}

// syncRect passes the effective caret rectangle on when it moved, its
// occlusion changed, or the window's scale changed: the window method is a
// synchronous main-thread hop, and the editor reports the caret on every
// tick it is focused, while a DPI change alters the physical position even
// when the logical rectangle stays. While occluded, an empty rectangle goes,
// so the platform hides what it anchors at the caret.
func (w *Window) syncRect() {
	want := w.rect
	if w.occluded {
		want = image.Rectangle{}
	}
	scale := w.target.DeviceScaleFactor()
	if w.rectSet && want == w.sent && scale == w.scale {
		return
	}
	w.sent, w.scale, w.rectSet = want, scale, true
	w.target.SetTextInputRect(float64(want.Min.X), float64(want.Min.Y), float64(want.Dx()), float64(want.Dy()))
}

// SetCaret records the caret as the frame painted it and whether it is
// clipped or covered. While occluded, an empty rectangle is handed over
// until a frame shows the caret again.
func (w *Window) SetCaret(bounds image.Rectangle, occluded bool) {
	w.occluded = occluded
	if !occluded && !bounds.Empty() {
		w.rect = bounds
	}
	if w.enabled {
		w.syncRect()
	}
}

// push hands before and after to the window as the context the input method
// reads and replaces, stamped with the newest sequence dispatched, unless it
// is what was handed over last and force is unset. A push stays pending for
// EndFrame to repeat.
func (w *Window) push(before, after string, force bool) {
	if !force && w.ctxSet && before == w.before && after == w.after {
		return
	}
	w.before, w.after, w.ctxSet = before, after, true
	w.pushedSeq, w.pending = w.seq, contextFrames
	w.target.SetTextInputContextAt(before, after, w.seq)
}

// EndFrame ends a frame: a context push that IME input newer than it has
// overtaken since may have been dropped by ggwd as stale, so the context is
// read from the owner again and pushed with the newest sequence, until the
// push has outlived contextFrames frame ends with no newer input seen. A
// composition in progress holds the push back: the input method's own
// context is the one composing, and the next commit pushes anew.
func (w *Window) EndFrame() {
	if w.pending == 0 {
		return
	}
	if !w.enabled || w.owner == nil {
		w.pending = 0
		return
	}
	if w.seq == w.pushedSeq {
		w.pending--
		return
	}
	if w.owner.composing != "" {
		return
	}
	w.owner.pushContext(true)
}

// reset discards what the platform's input method holds up to the newest
// sequence dispatched: ggwd skips it when the user has typed since.
func (w *Window) reset() {
	if w.enabled {
		w.target.ResetTextInput(w.seq)
	}
}

// Handler is how a Driver edits the widget it serves; see ggui.IMEHandler.
type Handler struct {
	Session            func() (caret image.Rectangle, before, after string)
	Composition        func(text string, caret int)
	ReplaceComposition func(before, text, after string, caret int)
	Commit             func(text string)
	Replace            func(before, text, after string)
	CancelComposition  func()
}

// Composition is a ggwd.CompositionEvent as a Driver takes it. Deleted is
// set on an empty, finished composition the user removed with a deleting
// key, which the event alone does not tell from one cancelled: the key
// that made it follows it in an ordered stream.
type Composition struct {
	Text         string
	Start, End   int
	Replacement  *ggwd.TextRange
	ReplacedText string
	Done         bool
	Deleted      bool
	Seq          uint64
}

// Text is a ggwd.TextEvent as a Driver takes it.
type Text struct {
	Text         string
	Replacement  *ggwd.TextRange
	ReplacedText string
	Seq          uint64
}

// Driver drives the platform's input method for one widget, applying the
// events of the window it holds through its Handler as they come.
type Driver struct {
	h   Handler
	win *Window // the window it last held

	composing string // the composition shown, "" for none
	replaced  bool   // the composition replaces surrounding text, held selected in the widget
	ctxDirty  bool   // the widget's text may differ from what the window was handed
}

// NewDriver returns a Driver editing through h.
func NewDriver(h Handler) *Driver { return &Driver{h: h, ctxDirty: true} }

// Composing reports whether d shows a composition.
func (d *Driver) Composing() bool { return d.composing != "" }

// Owns reports whether d holds w's input method.
func (d *Driver) Owns(w *Window) bool { return w != nil && w.owner == d }

// Update makes d the holder of w's input method, turns native text input on
// with the caret at caret, and hands the window the widget's text when it
// may have changed since it last did.
func (d *Driver) Update(w *Window, caret image.Rectangle) {
	if w.owner != d {
		if prev := w.owner; prev != nil && (prev.composing != "" || prev.replaced) {
			prev.Cancel()
		}
		w.owner = d
		d.ctxDirty = true
	}
	d.win = w
	w.rect = caret
	w.syncRect()
	if d.ctxDirty && d.composing == "" {
		d.pushContext(false)
	}
	w.enable()
}

// pushContext hands the window the widget's text around the caret.
func (d *Driver) pushContext(force bool) {
	_, before, after := d.h.Session()
	d.win.push(before, after, force)
	d.ctxDirty = false
}

// Rebase hands the window new text around the caret, written outside the
// input method, when d holds it.
func (d *Driver) Rebase(before, after string) {
	if !d.Owns(d.win) {
		d.ctxDirty = true
		return
	}
	d.win.push(before, after, d.ctxDirty)
	d.ctxDirty = false
}

// resolve maps r, caret-relative byte offsets into the widget's text around
// the caret as Session reports it now, to the text left on either side once
// the range is taken out, and reports whether there is a range to take out.
// Offsets snap outward to UTF-8 rune and CRLF boundaries, so a range can never
// split one. When replacedText is non-empty and does not match the slice
// covered by r in the widget's current surrounding text (e.g. a preceding
// same-frame app Backspace shifted the document), mismatched is reported so
// the caller falls back to inserting at the caret without deleting the wrong
// rune.
func (d *Driver) resolve(r *ggwd.TextRange, replacedText string) (before, after string, ok, mismatched bool) {
	if r == nil {
		return "", "", false, false
	}
	_, b, a := d.h.Session()
	preLen := len(b)
	start := snapSurroundingOffset(b, a, preLen+r.Start, false)
	end := max(snapSurroundingOffset(b, a, preLen+r.End, true), start)
	if start == preLen && end == preLen {
		return "", "", false, replacedText != ""
	}
	if start <= preLen {
		before = b[:start]
	} else {
		before = b + a[:start-preLen]
	}
	if end >= preLen {
		after = a[end-preLen:]
	} else {
		after = b[end:] + a
	}
	if replacedText != "" {
		var target string
		switch {
		case end <= preLen:
			target = b[start:end]
		case start >= preLen:
			target = a[start-preLen : end-preLen]
		default:
			target = b[start:] + a[:end-preLen]
		}
		if target != replacedText {
			return "", "", false, true
		}
	}
	return before, after, true, false
}

// replaceComposition shows text composed in place of surrounding text,
// leaving before and after around it.
func (d *Driver) replaceComposition(before, text, after string, caret int) {
	if d.h.ReplaceComposition != nil {
		d.h.ReplaceComposition(before, text, after, caret)
		return
	}
	d.h.Replace(before, "", after)
	d.h.Composition(text, caret)
}

// Composition applies a composition event. A non-empty one shows its text,
// in place of the surrounding text it replaces if it does. An empty one ends
// the composition in one of three ways: after a commit, which the Text that
// carried it already cleaned up, nothing is left to do; the user removing
// what was composed (an unfinished one, one replacing text, or one Deleted)
// takes what it replaced out with it; and one cancelled or reset by the
// platform clears it and leaves the text it replaced as it was.
func (d *Driver) Composition(ev Composition) {
	if ev.Text == "" {
		if ev.Done && ev.Replacement == nil && !ev.Deleted {
			d.cancelLocal()
			return
		}
		if before, after, ok, mismatched := d.resolve(ev.Replacement, ev.ReplacedText); ok {
			d.replaceComposition(before, "", after, 0)
			d.markContextDirty()
		} else if mismatched {
			if d.composing != "" || d.replaced {
				d.cancelLocal()
			}
			d.markContextDirty()
		} else if d.composing != "" || d.replaced {
			d.h.Composition("", 0)
			if d.replaced {
				d.markContextDirty()
			}
		}
		d.composing, d.replaced = "", false
		return
	}
	caret := snapCaret(ev.Text, ev.Start)
	if before, after, ok, mismatched := d.resolve(ev.Replacement, ev.ReplacedText); ok {
		d.replaced = true
		if d.win != nil && d.win.ctxSet {
			d.win.before, d.win.after = before, after
		}
		d.replaceComposition(before, ev.Text, after, caret)
	} else {
		if mismatched {
			d.markContextDirty()
		}
		d.h.Composition(ev.Text, caret)
	}
	d.composing = ev.Text
}

// Text applies committed text: in place of the surrounding text it
// replaces, if it does, else of the selection, which holds what a
// replacing composition replaced. That is one edit, after which clearing
// the composition takes nothing more out.
func (d *Driver) Text(ev Text) {
	if ev.Text == "" && ev.Replacement == nil {
		return
	}
	var expBefore, expAfter string
	hasExp := d.win != nil && d.win.ctxSet
	mismatched := false
	if before, after, ok, mm := d.resolve(ev.Replacement, ev.ReplacedText); ok {
		expBefore, expAfter = before+ev.Text, after
		d.h.Replace(before, ev.Text, after)
	} else {
		mismatched = mm
		if mismatched && ev.Text == "" {
			d.cancelLocal()
			d.markContextDirty()
			return
		}
		if hasExp {
			expBefore, expAfter = d.win.before+ev.Text, d.win.after
		}
		if ev.Text != "" {
			d.h.Commit(ev.Text)
		}
	}
	hadComp := d.composing != "" || d.replaced
	d.composing, d.replaced = "", false
	if hadComp {
		d.h.Composition("", 0)
	}
	if !mismatched && hasExp {
		_, gotBefore, gotAfter := d.h.Session()
		if gotBefore == expBefore && gotAfter == expAfter {
			d.win.before, d.win.after = gotBefore, gotAfter
			return
		}
	}
	d.markContextDirty()
}

// markContextDirty notes that the platform's surrounding text may have
// diverged from the widget's (for example after a filtered commit or a
// reset), so the next push must not be deduplicated against the stale cache.
func (d *Driver) markContextDirty() {
	d.ctxDirty = true
	if d.Owns(d.win) {
		d.win.ctxSet = false
	}
}

// Confirm commits what d composes, as the input method would have, and
// resets the platform's input method up to the input dispatched so far, so
// it holds nothing over for the text the widget is about to change.
func (d *Driver) Confirm() {
	if d.composing != "" {
		text := d.composing
		d.composing, d.replaced = "", false
		d.h.Commit(text)
		d.h.Composition("", 0)
	}
	d.reset()
}

// Cancel drops what d composes, leaving any text it replaced as it was, and
// resets the platform's input method as Confirm does.
func (d *Driver) Cancel() {
	d.cancelLocal()
	d.reset()
}

// cancelLocal drops what d composes without touching the platform.
func (d *Driver) cancelLocal() {
	if d.composing == "" && !d.replaced {
		return
	}
	d.composing, d.replaced = "", false
	if d.h.CancelComposition != nil {
		d.h.CancelComposition()
	} else {
		d.h.Composition("", 0)
	}
	d.markContextDirty()
}

// reset resets the platform's input method when d holds it.
func (d *Driver) reset() {
	d.markContextDirty()
	if d.Owns(d.win) {
		d.win.reset()
	}
}

// snapCaret clamps a caret into text and onto a UTF-8 rune and CRLF boundary.
func snapCaret(text string, caret int) int {
	caret = min(max(caret, 0), len(text))
	for caret > 0 && caret < len(text) && !utf8.RuneStart(text[caret]) {
		caret--
	}
	if caret > 0 && caret < len(text) && text[caret-1] == '\r' && text[caret] == '\n' {
		caret--
	}
	return caret
}

// snapSurroundingOffset clamps pos into [0, len(before)+len(after)] and snaps
// it to a valid UTF-8 rune and CRLF boundary within before or after so relative
// replacement offsets can never split a multi-byte character or CRLF pair.
// When roundUp is false it snaps backward (for start offsets); when roundUp is
// true it snaps forward (for end offsets).
func snapSurroundingOffset(before, after string, pos int, roundUp bool) int {
	preLen := len(before)
	total := preLen + len(after)
	pos = min(max(pos, 0), total)
	if pos > 0 && pos < preLen {
		if roundUp {
			for pos < preLen && !utf8.RuneStart(before[pos]) {
				pos++
			}
			if pos > 0 && pos < preLen && before[pos-1] == '\r' && before[pos] == '\n' {
				pos++
			}
		} else {
			for pos > 0 && !utf8.RuneStart(before[pos]) {
				pos--
			}
			if pos > 0 && pos < preLen && before[pos-1] == '\r' && before[pos] == '\n' {
				pos--
			}
		}
		return pos
	}
	if pos > preLen && pos < total {
		rel := pos - preLen
		if roundUp {
			for rel < len(after) && !utf8.RuneStart(after[rel]) {
				rel++
			}
			if rel > 0 && rel < len(after) && after[rel-1] == '\r' && after[rel] == '\n' {
				rel++
			}
		} else {
			for rel > 0 && !utf8.RuneStart(after[rel]) {
				rel--
			}
			if rel > 0 && rel < len(after) && after[rel-1] == '\r' && after[rel] == '\n' {
				rel--
			}
		}
		return preLen + rel
	}
	return pos
}
