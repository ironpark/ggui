//go:build !js

package ggui

import (
	"image"

	"github.com/ironpark/ggui/internal/platform/ime"
	"github.com/ironpark/ggwd"
)

// nativeIME is the platform's IME on the desktop: a direct driver of ggwd's
// ordered composition and text events, which the window's input routing
// hands it in the order they came, once its widget's tick has claimed the
// window's input method through Update.
type nativeIME struct {
	d *ime.Driver
	h IMEHandler
}

// newPlatformIME builds the platform's IME driver for h.
func newPlatformIME(h IMEHandler) IME {
	return &nativeIME{h: h, d: ime.NewDriver(ime.Handler{
		Session:            h.Session,
		Composition:        h.Composition,
		ReplaceComposition: h.ReplaceComposition,
		Commit:             h.Commit,
		Replace:            h.Replace,
		CancelComposition:  h.CancelComposition,
	})}
}

// Update claims the input method of the window whose frame runs for the
// widget whose tick calls it, turns native text input on with the caret at
// caret, and hands the window the widget's text when it changed. It never
// reports keys taken: the input routing withholds a key the platform says
// the input method consumed, key by key. Outside a window, as under a
// Probe, it does nothing.
func (c *nativeIME) Update(caret image.Rectangle) (bool, error) {
	l := runningLoop()
	if l == nil || l.input.ime.win == nil {
		return false, nil
	}
	c.d.Update(l.input.ime.win, caret)
	l.input.ime.claim()
	return false, nil
}

// Confirm commits the composition, as the input method would have, and
// resets the platform's input method up to the input handled so far.
func (c *nativeIME) Confirm() { c.d.Confirm() }

// Cancel drops the composition, leaving text it replaced as it was, and
// resets the platform's input method up to the input handled so far.
func (c *nativeIME) Cancel() { c.d.Cancel() }

// Rebase hands the window new text around the caret, written outside the
// input method.
func (c *nativeIME) Rebase(before, after string) { c.d.Rebase(before, after) }

// Typed commits text typed outside a running app, as under a Probe, where
// there is no platform IME and typed text arrives as KeyText instead, as
// it would without one. Inside one the IME delivers it.
func (c *nativeIME) Typed(text string) {
	if !appRunning.Load() {
		c.h.Commit(text)
	}
}

// imePlatform is the desktop's half of an imeRoute: the window's
// input-method state, nil outside a native window.
type imePlatform struct {
	win *ime.Window
}

// attach gives the route the native window nw's input method.
func (p *imePlatform) attach(nw *ggwd.Window) { p.win = ime.NewWindow(nw) }

// close lets the native window's input method go as the window closes.
func (p *imePlatform) close() {
	if p.win != nil {
		p.win.Disable()
		p.win = nil
	}
}

// holds reports whether an IME holds the window's input method.
func (p *imePlatform) holds() bool { return p.win != nil && p.win.Owner() != nil }

// enabled reports whether native text input is currently enabled on the window.
func (p *imePlatform) enabled() bool { return p.win != nil && p.win.Enabled() }

// noteSeq records the sequence of an IME event dispatched.
func (p *imePlatform) noteSeq(seq uint64) {
	if p.win != nil {
		p.win.NoteSeq(seq)
	}
}

// deliver hands a composition or text event to the IME holding the
// window's input method, and reports whether one did. deleted marks an
// empty, finished composition the user removed with a deleting key.
func (p *imePlatform) deliver(ev *frameEvent, deleted bool) bool {
	if p.win == nil {
		return false
	}
	d := p.win.Owner()
	if d == nil {
		return false
	}
	switch ev.kind {
	case frameEventComposition:
		d.Composition(ime.Composition{Text: ev.text, Start: ev.start, End: ev.end, Replacement: ev.replacement, ReplacedText: ev.replacedText, Done: ev.done, Deleted: deleted, Seq: ev.seq})
	case frameEventText:
		d.Text(ime.Text{Text: ev.text, Replacement: ev.replacement, ReplacedText: ev.replacedText, Seq: ev.seq})
	default:
		return false
	}
	return true
}

// platformDisable turns native text input off.
func (p *imePlatform) platformDisable() {
	if p.win != nil {
		p.win.Disable()
	}
}

// setCaret hands the window the caret as the frame painted it.
func (p *imePlatform) setCaret(r image.Rectangle, occluded bool) {
	if p.win != nil {
		p.win.SetCaret(r, occluded)
	}
}

// platformEndFrame re-pushes a context push newer IME input may have
// overtaken; see ime.Window.EndFrame.
func (p *imePlatform) platformEndFrame() {
	if p.win != nil {
		p.win.EndFrame()
	}
}
