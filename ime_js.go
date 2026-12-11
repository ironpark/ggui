//go:build js

package ggui

import (
	"image"

	"github.com/ironpark/ggui/internal/platform/ime"
	"github.com/ironpark/ggwd"
)

// platformIME drives ime.Composer, exp/textinput's hidden text area, but
// only inside a running app: the package panics when used before ggfx has
// chosen its backend.
type platformIME struct {
	ime.Composer
	h IMEHandler
}

// newPlatformIME builds the platform's IME driver for h, after
// examples/textinput in the Ebitengine repository.
func newPlatformIME(h IMEHandler) IME {
	c := &platformIME{h: h}
	c.OnNewSession = func() *ime.SessionOptions {
		caret, before, after := h.Session()
		return &ime.SessionOptions{CaretBounds: caret, TextBeforeCaret: before, TextAfterCaret: after}
	}
	c.OnComposition = func(comp *ime.Composition) {
		start, _ := comp.SelectionRangeInBytes()
		if comp.IsSurroundingTextReplaced() {
			nb, na := comp.SurroundingText()
			if h.ReplaceComposition != nil {
				h.ReplaceComposition(nb, comp.Text(), na, start)
				return
			}
			h.Replace(nb, "", na)
		}
		h.Composition(comp.Text(), start)
	}
	c.OnCommit = func(commit *ime.Commit) {
		if before, after := commit.IsSurroundingTextReplaced(); before || after {
			nb, na := commit.SurroundingText()
			h.Replace(nb, commit.Text(), na)
			return
		}
		h.Commit(commit.Text())
	}
	c.OnEndByUser = h.End
	return c
}

func (c *platformIME) Rebase(before, after string) { ime.Rebase(&c.Composer, before, after) }

func (c *platformIME) Update(image.Rectangle) (bool, error) {
	if !appRunning.Load() {
		return false, nil
	}
	if l := runningLoop(); l != nil {
		l.input.ime.claim()
	}
	return c.Composer.Update()
}

// Typed commits text typed outside a running app, as under a Probe, where
// there is no platform IME and typed text arrives as KeyText instead, as
// it would without one. Inside one the IME delivers it.
func (c *platformIME) Typed(text string) {
	if !appRunning.Load() {
		c.h.Commit(text)
	}
}

// imePlatform is the browser's half of an imeRoute: exp/textinput composes
// in its hidden text area, out of the window's event stream, so there is
// nothing to hand events to.
type imePlatform struct{}

func (imePlatform) attach(*ggwd.Window)            {}
func (imePlatform) close()                         {}
func (imePlatform) holds() bool                    { return true }
func (imePlatform) enabled() bool                  { return false }
func (imePlatform) noteSeq(uint64)                 {}
func (imePlatform) deliver(*frameEvent, bool) bool { return false }
func (imePlatform) platformDisable()               { ime.Disable() }
func (imePlatform) setCaret(image.Rectangle, bool) {}
func (imePlatform) platformEndFrame()              {}
