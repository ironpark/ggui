// Copyright 2026 The ggfx Authors
// SPDX-License-Identifier: Apache-2.0

//go:build !js

package ime

import (
	"image"

	"github.com/ironpark/ggwd"
)

// All accesses are from ggfx's event-handler goroutine. Each window keeps its
// own session queue; WithWindow selects the context while that window runs a
// frame. Sessions retain their owner even when another window handles events.
var windowInputs = map[*ggwd.Window]*textInput{}

// textInputWindow is the subset of *ggwd.Window called by textInputImpl,
// allowing unit tests to substitute a fake without a native window.
type textInputWindow interface {
	DeviceScaleFactor() float64
	SetTextInputContext(before, after string)
	SetTextInputEnabled(enabled bool)
	SetTextInputRect(x, y, width, height float64)
}

func newTextInput(w *ggwd.Window) *textInput {
	t := &textInput{}
	t.impl.events = &t.events
	if w != nil {
		t.impl.window = w
	}
	return t
}

func inputFor(w *ggwd.Window) *textInput {
	t := windowInputs[w]
	if t == nil {
		t = newTextInput(w)
		windowInputs[w] = t
	}
	return t
}

func WithWindow(w *ggwd.Window) func() {
	old := theTextInput
	theTextInput = inputFor(w)
	return func() {
		// Text arriving before focus was dispatched may seed a session in this
		// frame, but must not leak into a target focused in a later frame.
		if !theTextInput.impl.enabled {
			theTextInput.events.clearQueue()
		}
		theTextInput = old
	}
}

func CloseWindow(w *ggwd.Window) {
	if t := windowInputs[w]; t != nil {
		t.cancelSessionIfNeeded()
		t.abandonTarget()
		delete(windowInputs, w)
	}
}

// WindowEnabled reports whether native text input is currently enabled for w.
func WindowEnabled(w *ggwd.Window) bool {
	t := windowInputs[w]
	return t != nil && t.impl.enabled
}

// HandleEvent feeds the owning window's session without polling the platform.
// A true result means a TextEvent was consumed by its editable target.
func HandleEvent(event ggwd.Event) bool {
	switch e := event.(type) {
	case ggwd.CompositionEvent:
		t := windowInputs[e.Window]
		if t == nil || !t.impl.enabled {
			return false
		}
		st := textInputState{Text: e.Text,
			CompositionSelectionStartInBytes: e.Start, CompositionSelectionEndInBytes: e.End,
			ReplacementStartInBytes: noReplacement, ReplacementEndInBytes: noReplacement}
		if r := e.Replacement; r != nil {
			st.ReplacementStartInBytes, st.ReplacementEndInBytes = r.Start, r.End
			st.ReplacementRelativeToCaret = true
			t.impl.contextDirty = true
		}
		t.events.send(st)
		return true
	case ggwd.TextEvent:
		// The window's entry is made here if need be: the first character
		// can arrive in the frame that focuses the field it is for.
		t := inputFor(e.Window)
		t.impl.contextDirty = true
		st := textInputState{Text: e.Text, CommitKind: commitRegular,
			ReplacementStartInBytes: noReplacement, ReplacementEndInBytes: noReplacement}
		if e.Passthrough {
			// The IME passed the key on: it still reaches the editor.
			st.CommitKind = commitWithPassthroughKey
		}
		if r := e.Replacement; r != nil {
			st.ReplacementStartInBytes, st.ReplacementEndInBytes = r.Start, r.End
			st.ReplacementRelativeToCaret = true
		}
		t.events.send(st)
		t.events.end()
		return t.impl.enabled
	}
	return false
}

type textInputImpl struct {
	events       *textInputEvents
	window       textInputWindow
	enabled      bool
	occluded     bool            // true while the focused caret is clipped or covered on screen
	rect         image.Rectangle // the caret last requested by the editor
	sent         image.Rectangle // the rect last handed to the window
	scale        float64         // the window's scale when sent was last handed to it
	rectSet      bool
	contextDirty bool   // true once native surrounding text may differ from before/after
	before       string // the context last handed to the window
	after        string
}

// setContext passes the surrounding text on only when it changed or when the
// native backend mutated its own copy on commit/replacement; the window method
// is a synchronous main-thread hop.
func (t *textInputImpl) setContext(before, after string) {
	if t.window == nil {
		return
	}
	if !t.contextDirty && before == t.before && after == t.after {
		return
	}
	t.before, t.after, t.contextDirty = before, after, false
	t.window.SetTextInputContext(before, after)
}

// syncRect passes the effective caret rectangle on when it moved, its
// occlusion state changed, or the window's scale changed: the window method
// is a synchronous main-thread hop, and the editor reports the caret on every
// tick it is focused, while a DPI change alters the physical pixel coordinates
// even when the logical caret rectangle is unchanged. When occluded is true,
// an empty rectangle is sent so the platform hides cursor-anchored indicators.
func (t *textInputImpl) syncRect() {
	if t.window == nil {
		return
	}
	want := t.rect
	if t.occluded {
		want = image.Rectangle{}
	}
	scale := t.window.DeviceScaleFactor()
	if t.rectSet && want == t.sent && scale == t.scale {
		return
	}
	t.sent, t.scale, t.rectSet = want, scale, true
	t.window.SetTextInputRect(float64(want.Min.X), float64(want.Min.Y), float64(want.Dx()), float64(want.Dy()))
}

func (t *textInputImpl) setRect(bounds image.Rectangle) {
	t.rect = bounds
	t.syncRect()
}

func (t *textInputImpl) markIMEDiscardNeeded() {
	if t.window != nil && t.enabled {
		t.window.SetTextInputEnabled(false)
	}
	t.enabled = false
	t.occluded = false
	t.contextDirty = true
}

func (t *textInputImpl) Start(bounds image.Rectangle, before, after string) (<-chan textInputState, func()) {
	if t.window == nil {
		return nil, nil
	}
	t.setRect(bounds)
	t.setContext(before, after)
	if !t.enabled {
		t.window.SetTextInputEnabled(true)
		t.enabled = true
	}
	return t.events.start()
}

// UpdateCaret follows scrolling and layout even while a composition is active.
func UpdateCaret(bounds image.Rectangle) {
	t := &theTextInput.impl
	if t.window != nil && t.enabled {
		t.setRect(bounds)
	}
}

// SetCaret updates the current window's caret rectangle and whether it is
// clipped or covered on screen. While occluded is true, subsequent UpdateCaret
// ticks keep sending an empty rectangle until a full paint shows the caret again.
func SetCaret(bounds image.Rectangle, occluded bool) {
	t := &theTextInput.impl
	t.occluded = occluded
	if !occluded && !bounds.Empty() {
		t.rect = bounds
	}
	if t.window != nil && t.enabled {
		t.syncRect()
	}
}

// Disable turns off native text input on the current window and cancels any
// active session, for frames where no editable widget remains focused in scope.
func Disable() {
	theTextInput.cancelSessionIfNeeded()
	theTextInput.abandonTarget()
}

// Composing reports whether the current window's active IME session currently
// holds a non-empty preedit composition.
func Composing() bool {
	if !theTextInput.impl.enabled {
		return false
	}
	s := theTextInput.events.getActiveSession()
	if s == nil || s.IsClosed() {
		return false
	}
	return s.loadComposition().text != ""
}
