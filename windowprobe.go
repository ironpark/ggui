package ggui

import (
	"image"
	"time"

	"github.com/ggstaxx/ggfx"
	"github.com/ggstaxx/ggwd"

	"github.com/ironpark/ggui/internal/platform/webview"
	"github.com/ironpark/ggui/internal/reactive"
)

// WindowProbe runs a widget tree through a Window's own frames with no
// native window, for a test about what a window does with no input coming:
// whether a frame is skipped, painted in part or within a scroll's
// viewport, or painted whole, and whether the window asks for the next
// one. A Probe cannot tell: it paints every frame whole and runs one
// whenever it is told, so a widget that moves on only because the window
// asks for its next frame, as a disclosure easing open does, passes under
// a Probe and stands still in a window.
//
// Each frame is the one a window's FrameEvent runs, on a screen its driver
// keeps from frame to frame, as Metal's is, at one pixel per logical pixel.
// Input queued with Move, Press and the rest reaches it as the platform's
// events would, gathered until the frame; a signal written between frames
// is a write the window sees at its next one.
//
//	p := ggui.NewWindowProbe(func() ggui.Widget { return ui.Collapsible(open, "More", body) }, ggui.Sz(300, 200))
//	defer p.Close()
//	p.Step(0)
//	ggui.RunAction(ggui.SetTo(open, true))
//	frames := p.Run(16*time.Millisecond, 60)
//	// frames[len(frames)-1].Next is false: the window came to rest
//
// What marks a frame whole includes an event handed to any widget in the
// process, as the one UI thread of an App would hand it; a test asserting
// how frames are painted runs without t.Parallel, beside no other probe.
type WindowProbe struct {
	w          *Window
	screen     *ggfx.Image
	damage     []Rect      // what the frame being run gave setDamage last
	setOffload offloadSink // optional compositor sink, for tests of offloaded motion
	frames     int         // run so far
	last       WindowFrame // what the last frame did, for Idle

	webOpaque           bool
	webPassThrough      []image.Rectangle
	webSyncPresents     int
	webSupportsUnderlay *bool
	webDeferPresents    bool
	webPendingPresents  []func()

	setDamageFn func([]image.Rectangle)
	webSinkFn   underlaySink // cached closures; supportsUnderlay refreshed each frame
}

// FramePaint is how a window painted a frame.
type FramePaint uint8

// The ways a frame is painted; see damage.go.
const (
	// FrameSkipped painted nothing: nothing changed, and the screen keeps
	// the last frame.
	FrameSkipped FramePaint = iota
	// FramePartial painted over the last frame where widgets that read the
	// clock, widgets that read the pointer as it moved, or regions
	// RepaintRect asked for, are, and registered nothing.
	FramePartial
	// FrameContained laid out and painted the tree as a whole frame does,
	// into the viewports of scrolls that held every change alone.
	FrameContained
	// FrameWhole painted all of the window.
	FrameWhole
)

func (p FramePaint) String() string {
	switch p {
	case FrameSkipped:
		return "skipped"
	case FramePartial:
		return "partial"
	case FrameContained:
		return "contained"
	case FrameWhole:
		return "whole"
	}
	return "FramePaint(?)"
}

// WindowFrame is what one of a WindowProbe's frames did.
type WindowFrame struct {
	// At is the instant the frame's widgets read.
	At time.Time
	// Painted is how the frame was painted.
	Painted FramePaint
	// Damage is the part of the window the frame painted, in logical
	// pixels: all of it for a whole frame, nothing for a skipped one.
	Damage []Rect
	// Next is whether the window asked for the next frame, with no input
	// coming. A window at rest asks for none.
	Next bool
	// Wake is the instant a widget asked to be painted again at, as a
	// caret blinking does, when the window asked for no next frame; zero
	// when none did.
	Wake time.Time
}

// NewWindowProbe makes a window of size, not open, that shows the tree
// build makes. build runs at the first frame, under a root owner of its
// own, after the functions Window().Setup registered.
func NewWindowProbe(build Builder, size Size) *WindowProbe {
	w := newWindow(nil, nil, Config{Width: int(size.W), Height: int(size.H)}, build)
	w.headless()
	return &WindowProbe{w: w, screen: ggfx.NewImage(int(size.W), int(size.H)), webOpaque: true}
}

// Window returns the window the probe runs, for what a test asks of it
// directly: Post, Setup, OnFrame, RepaintRect, Shortcut.
func (p *WindowProbe) Window() *Window { return p.w }

// SetFocused simulates the window gaining or losing OS keyboard focus.
func (p *WindowProbe) SetFocused(focused bool) {
	_ = p.w.handle(ggwd.FocusEvent{Focused: focused})
}

// SetMotionHook stands for a surface whose compositor runs motion layers,
// fn taking each list the window gives it, so a test sees motion handed
// off, its fallback under an overlay and its retention across frames
// painted in part without a live macOS window. Pass nil for a surface
// whose compositor runs none.
func (p *WindowProbe) SetMotionHook(fn func([]MotionLayer) bool) {
	if fn == nil {
		p.setOffload = offloadSink{}
		return
	}
	p.setOffload = offloadSink{
		set:  func(layers []MotionLayer, _ MotionCommit) bool { return fn(layers) },
		caps: MotionCaps{Tracks: true, Frames: true, ClipFade: true},
	}
}

// SetWebViewDriver injects a test webview.Driver (such as webview.MockDriver)
// into the probe window without needing a live OS window.
func (p *WindowProbe) SetWebViewDriver(d webview.Driver) {
	p.w.webDriver = d
}

// SetSupportsUnderlay overrides whether the probe surface reports underlay support
// (nil defaults to true when the injected driver uses RenderUnderlay).
func (p *WindowProbe) SetSupportsUnderlay(supported bool) {
	p.webSupportsUnderlay = &supported
}

// SetDeferredPresents switches the probe between inline present hook execution
// (false, default) and queued execution (true) so tests can delay, reorder, or
// drop present hooks across multiple windows.
func (p *WindowProbe) SetDeferredPresents(deferPresents bool) {
	p.webDeferPresents = deferPresents
}

// FlushPresents runs all queued deferred native view present hooks in FIFO order.
func (p *WindowProbe) FlushPresents() {
	hooks := p.webPendingPresents
	p.webPendingPresents = nil
	for _, fn := range hooks {
		fn()
	}
}

// DropPresents discards all queued deferred native view present hooks
// (simulating a skipped or failed presentation).
func (p *WindowProbe) DropPresents() {
	p.webPendingPresents = nil
}

// Opaque reports the last surface opacity value requested by the probe window's
// native view host (true = opaque, false = transparent underlay hole active).
func (p *WindowProbe) Opaque() bool { return p.webOpaque }

// PassThrough returns the last pass-through rectangles published by the probe
// window for unoccluded underlay native view slots.
func (p *WindowProbe) PassThrough() []image.Rectangle {
	out := make([]image.Rectangle, len(p.webPassThrough))
	copy(out, p.webPassThrough)
	return out
}

// SyncPresents returns how many synchronized main-thread presents were
// requested by the probe window's native view host.
func (p *WindowProbe) SyncPresents() int { return p.webSyncPresents }

// SetDeferredWebPresents is an alias for SetDeferredPresents kept for
// compatibility with existing WebView tests.
func (p *WindowProbe) SetDeferredWebPresents(deferPresents bool) {
	p.SetDeferredPresents(deferPresents)
}

// FlushWebPresents is an alias for FlushPresents kept for compatibility with
// existing WebView tests.
func (p *WindowProbe) FlushWebPresents() { p.FlushPresents() }

// DropWebPresents is an alias for DropPresents kept for compatibility with
// existing WebView tests.
func (p *WindowProbe) DropWebPresents() { p.DropPresents() }

// WebViewOpaque is an alias for Opaque kept for compatibility with existing
// WebView tests.
func (p *WindowProbe) WebViewOpaque() bool { return p.Opaque() }

// WebViewPassThrough is an alias for PassThrough kept for compatibility with
// existing WebView tests.
func (p *WindowProbe) WebViewPassThrough() []image.Rectangle { return p.PassThrough() }

// WebViewSyncPresents is an alias for SyncPresents kept for compatibility with
// existing WebView tests.
func (p *WindowProbe) WebViewSyncPresents() int { return p.SyncPresents() }

// ShortcutSnapshot returns the immutable keyboard shortcut snapshot published
// by the last frame of the probe window.
func (p *WindowProbe) ShortcutSnapshot() *ShortcutSnapshot { return p.w.ShortcutSnapshot() }

func (p *WindowProbe) webSink() underlaySink {
	drv := webViewDriverFor(p.w)
	supports := drv != nil && drv.Available() && drv.RenderMode() == webview.RenderUnderlay
	if p.webSupportsUnderlay != nil {
		supports = *p.webSupportsUnderlay
	}
	if p.webSinkFn.setOpaque == nil {
		p.webSinkFn.setOpaque = func(opaque bool) {
			p.webOpaque = opaque
		}
		p.webSinkFn.syncNextPresent = func(fn func()) bool {
			if !p.webSinkFn.supportsUnderlay {
				return false
			}
			p.webSyncPresents++
			if fn != nil {
				if p.webDeferPresents {
					p.webPendingPresents = append(p.webPendingPresents, fn)
				} else {
					fn()
				}
			}
			return true
		}
		p.webSinkFn.setPassThrough = func(rects []image.Rectangle) {
			p.webPassThrough = append(p.webPassThrough[:0], rects...)
		}
	}
	p.webSinkFn.supportsUnderlay = supports
	return p.webSinkFn
}

// Screen returns the image the window paints its frames into, which keeps
// the last frame as a driver's screen does: a frame painted in part or
// within a boundary paints over what it holds. A test reads it with
// ReadPixels inside a frame of the renderer, as gfxtest.MainInFrame runs
// one, to tell that such a frame shows what one painted whole would.
func (p *WindowProbe) Screen() *ggfx.Image { return p.screen }

// Close closes the window and disposes everything built under it.
func (p *WindowProbe) Close() {
	p.w.Close()
	reactive.UnmarkUIThread(p.w.runtime())
	p.screen.Deallocate()
}

// Step moves the window's clock forward by d and runs one frame, as the
// window does when its FrameEvent comes, and reports what the frame did.
// The first call fixes the clock at the current time; from then on frames
// see only the time Step adds. As in a window, a frame moves the clock at
// most 100ms past the last, however long d is, but for the frame the last
// one's Wake asked for, which may move as far as that instant. A closed
// window runs no frame and reports the zero WindowFrame. Step panics with
// the error a window's frame would have ended App.Run with.
func (p *WindowProbe) Step(d time.Duration) WindowFrame {
	w := p.w
	if w.frameErr != nil {
		panic(w.frameErr)
	}
	if w.Closed() {
		return WindowFrame{}
	}
	w.start()
	w.advanceClock(d)
	p.damage = p.damage[:0]
	if p.setDamageFn == nil {
		p.setDamageFn = p.setDamage
	}
	// The first frame finds nothing on the screen to keep.
	w.natives.sink = p.webSink()
	next, wake, err := w.frameOn(p.screen, 1, p.frames > 0, p.setDamageFn, p.setOffload)
	p.frames++
	if err != nil {
		panic(err)
	}
	fr := WindowFrame{At: FrameTime(), Painted: w.drew, Next: next, Wake: wake}
	if fr.Painted != FrameSkipped {
		fr.Damage = append([]Rect(nil), p.damage...)
	}
	p.last = fr
	return fr
}

// Run runs a frame d after the last, as the event that changed something
// would bring one, then more, each d after the last, while the window asks
// for the next, and returns what each did: the last asks for none when the
// window came to rest within most frames. It does not follow Wake.
func (p *WindowProbe) Run(d time.Duration, most int) []WindowFrame {
	var out []WindowFrame
	for range most {
		fr := p.Step(d)
		out = append(out, fr)
		if !fr.Next {
			break
		}
	}
	return out
}

// Idle runs the frames a window with no input runs over span: a refresh d
// after a frame that asks for the next, at the Wake of one that asks for
// none, however near, or a millisecond on when that has passed, and none
// after one that asks for neither. It returns what each did; a window at rest returns
// none.
func (p *WindowProbe) Idle(d, span time.Duration) []WindowFrame {
	var out []WindowFrame
	last := p.last
	for passed := time.Duration(0); ; {
		step := d
		if !last.Next {
			if last.Wake.IsZero() {
				break
			}
			// A window's timer fires at the wake, so a wake still ahead is
			// met at its instant; one already passed runs a millisecond on.
			if step = last.Wake.Sub(last.At); step <= 0 {
				step = time.Millisecond
			}
		}
		if passed += step; passed > span {
			break
		}
		last = p.Step(step)
		out = append(out, last)
	}
	return out
}

// setDamage keeps what a frame says it changed, in logical pixels. A frame
// a scroll was to contain may say all of the window after, painting it
// whole: the last word stands.
func (p *WindowProbe) setDamage(rs []image.Rectangle) {
	c := &p.w.canvas
	p.damage = p.damage[:0]
	for _, r := range rs {
		p.damage = append(p.damage, Rct(Pt(c.dp(float64(r.Min.X)), c.dp(float64(r.Min.Y))), Sz(c.dp(float64(r.Dx())), c.dp(float64(r.Dy())))))
	}
}

// Find returns the first region the last frame registered with label,
// without running a frame.
func (p *WindowProbe) Find(label string) (Found, bool) {
	for _, f := range foundIn(&p.w.input, "") {
		if f.Label == label {
			return f, true
		}
	}
	return Found{}, false
}

// Move puts the pointer at pos, for the next frame.
func (p *WindowProbe) Move(pos Point) {
	p.handle(ggwd.MouseMoveEvent{X: pos.X, Y: pos.Y})
}

// SetMotionCaps sets what of motion the compositor SetMotionHook stands
// for runs: by default all of it.
func (p *WindowProbe) SetMotionCaps(caps MotionCaps) {
	p.setOffload.caps = caps
}

// SetMotionSpriteResidency stands for a surface whose compositor supports
// GPU-resident keyed sprites and flip books (MotionCaps.ResidentSprites):
// fn reports whether (id, version) is currently resident on the surface.
// Passing a non-nil fn sets ResidentSprites true; passing nil clears it.
// Call after SetMotionHook.
func (p *WindowProbe) SetMotionSpriteResidency(fn func(id, version uint64) bool) {
	p.setOffload.hasSprite = fn
	p.setOffload.caps.ResidentSprites = fn != nil
}

// Press pushes the left button down at pos, for the next frame.
func (p *WindowProbe) Press(pos Point) {
	p.handle(ggwd.MouseButtonEvent{Button: MouseButtonLeft, Pressed: true, X: pos.X, Y: pos.Y})
}

// Release lets the left button go at pos, for the next frame.
func (p *WindowProbe) Release(pos Point) {
	p.handle(ggwd.MouseButtonEvent{Button: MouseButtonLeft, X: pos.X, Y: pos.Y})
}

// Click presses and releases the left button at pos, both for the next
// frame, as a quick click between two frames comes.
func (p *WindowProbe) Click(pos Point) {
	p.Press(pos)
	p.Release(pos)
}

// Scroll turns the wheel by delta, in lines, over pos, for the next frame,
// as an event that does not say how far a line goes: each moves a view
// WheelLine, at once. Wheel and Trackpad scroll as a platform's devices do.
func (p *WindowProbe) Scroll(pos, delta Point) {
	p.Move(pos)
	p.handle(ggwd.ScrollEvent{X: delta.X, Y: delta.Y})
}

// Wheel turns a wheel by notches over pos, for the next frame, on a
// platform that scrolls line logical pixels for each: 100 on Windows as it
// ships and in a browser. A view eases over the step.
func (p *WindowProbe) Wheel(pos, notches Point, line float64) {
	p.Move(pos)
	p.handle(ggwd.ScrollEvent{X: notches.X, Y: notches.Y, Line: line})
}

// Trackpad scrolls by pixels, in logical pixels, over pos, for the next
// frame, as a trackpad does, or a browser for any scroll that is not a
// wheel's whole notches: a view follows it as it comes.
func (p *WindowProbe) Trackpad(pos, pixels Point) {
	p.Move(pos)
	p.handle(ggwd.ScrollEvent{X: pixels.X / ggwd.PreciseLine, Y: pixels.Y / ggwd.PreciseLine, Line: ggwd.PreciseLine, Precise: true})
}

// TrackpadGesture is Trackpad in a phase of a gesture, as a platform that
// reports them sends it: ScrollPhaseBegan as the fingers start to move,
// ScrollPhaseChanged as they move on, ScrollPhaseEnded as they lift, then
// ScrollPhaseMomentum and ScrollPhaseMomentumEnded. A gesture stays with
// the view that took it as it began.
func (p *WindowProbe) TrackpadGesture(pos, pixels Point, phase ScrollPhase) {
	p.Move(pos)
	p.handle(ggwd.ScrollEvent{X: pixels.X / ggwd.PreciseLine, Y: pixels.Y / ggwd.PreciseLine, Line: ggwd.PreciseLine, Precise: true, Phase: phase})
}

// Key presses and releases each chord, written as ParseChord reads it,
// all for the next frame. It panics on a malformed chord.
func (p *WindowProbe) Key(chords ...string) {
	for _, s := range chords {
		c := MustChord(s)
		p.handle(ggwd.KeyEvent{Key: c.Key, Pressed: true, Modifiers: c.held()})
		p.handle(ggwd.KeyEvent{Key: c.Key, Modifiers: c.held()})
	}
}

// Text delivers typed characters to the focused widget, for the next
// frame, as a platform without an IME would.
func (p *WindowProbe) Text(s string) { p.handle(ggwd.TextEvent{Text: s}) }

// handle hands ev to the window as its native window would.
func (p *WindowProbe) handle(ev ggwd.Event) {
	if err := p.w.handle(ev); err != nil {
		panic(err)
	}
}
