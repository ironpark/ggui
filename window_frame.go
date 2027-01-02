package ggui

import (
	"image"
	"slices"
	"time"

	"github.com/ggstaxx/ggfx"
	"github.com/ggstaxx/ggwd"
	"github.com/ironpark/ggui/internal/framestats"
	"github.com/ironpark/ggui/internal/idlemem"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/wdfx"
)

// runFrameEvent runs one frame: the OnFrame handlers and posted work, then
// the input gathered since the last frame, then the reactive settle, layout
// and paint. It asks for the next frame while something is still moving.
func (w *Window) runFrameEvent(ev ggwd.FrameEvent) error {
	if w.frameErr != nil {
		return w.frameErr
	}
	if w.closed {
		return nil
	}
	start := time.Now()
	defer func() {
		if w.drewNow {
			framestats.FramePainted(paintKinds[w.drew], time.Since(start))
		} else {
			framestats.Frame(time.Since(start))
		}
	}()
	cursor := w.cursor
	view, _ := wdfx.Frame(ev)
	w.natives.sink = w.windowUnderlaySink(ev.Window, view.SupportsUnderlay, view.SetOpaque, view.SyncNextPresent)
	next, wake, err := w.frameOn(view.Screen, ev.Scale, view.Kept, view.SetDamage, offloadSink{
		set:       view.SetMotion,
		hasSprite: view.HasMotionSprite,
		caps:      view.Motion,
	})
	if err != nil {
		return err
	}
	if w.closed {
		return nil
	}
	w.syncTextInput()
	// The regions just painted decide the cursor, so one a widget changed
	// over this frame's input shows now rather than at the next event.
	if w.cursor != cursor {
		ev.Window.SetCursorShape(w.cursor)
	}
	w.scheduleFrame(ev.Window, next, wake)
	return nil
}

// scheduleFrame replaces the previous deadline even when the window
// has just become hidden and should stop waking altogether.
func (w *Window) scheduleFrame(window *ggwd.Window, next bool, wake time.Time) {
	w.stopWakeTimer()
	if w.isHiddenOrMinimized() {
		// Hidden or minimized windows are not shown on screen: drop leaving
		// exit animations at once and do not keep firing animation timers or
		// requesting frames until Show / restore. Still expire timed overlays
		// (e.g. toasts) on schedule via posted UI work without GPU repaints.
		w.overlays.dropLeaving()
		w.world().dropLeavingOutros()
		w.scheduleHiddenOverlayExpiry()
		return
	}
	if next {
		window.RequestFrame()
	} else if !wake.IsZero() {
		// A caret or a delayed tooltip changes at a known time; sleep
		// until then rather than painting every frame.
		w.wakeTimer = time.AfterFunc(max(wake.Sub(FrameTime()), 0), w.wakeFrame)
	}
}

func (w *Window) isHiddenOrMinimized() bool {
	return !w.Visible() || reactive.Peek(w.state) == WindowMinimized
}

func (w *Window) scheduleHiddenOverlayExpiry() {
	w.stopWakeTimer()
	if w.closed {
		return
	}
	if exp := w.overlays.nextExpiry(); !exp.IsZero() {
		w.wakeTimer = time.AfterFunc(max(exp.Sub(w.world().frame.raw()), 0), w.expireHiddenOverlays)
	}
}

func (w *Window) expireHiddenOverlays() {
	w.Post(func() {
		if w.closed {
			return
		}
		w.overlays.expire(w.world().frame.raw())
		if w.isHiddenOrMinimized() {
			w.scheduleHiddenOverlayExpiry()
		}
	})
}

func (w *Window) stopWakeTimer() {
	if w.wakeTimer != nil {
		w.wakeTimer.Stop()
		w.wakeTimer = nil
	}
}

// frameOn runs one frame into screen: all of runFrameEvent that needs no
// native window, which a WindowProbe runs as well, so that a test sees the
// frames a window paints and asks for, not ones like them. It reports
// whether the next frame must run without waiting for input and, when it
// need not, the instant a widget asked to be painted again at, or zero.
// The cursor the frame leaves is w.cursor.
func (w *Window) frameOn(screen *ggfx.Image, scale float64, kept bool, setDamage func([]image.Rectangle), setOffload offloadSink) (next bool, wake time.Time, err error) {
	// Handlers dispatched below reach this window through CurrentHost.
	w.drew, w.drewNow, w.handled = FrameSkipped, false, false
	// The frame's factor before anything it runs reads it: OnFrame and
	// posted work in beginFrame, then input and the effects it runs.
	reactive.MarkUIThread(w.runtime())
	w.setScale(scale)
	w.beginFrame()
	if w.closed {
		return false, time.Time{}, nil
	}
	f := w.takeInput()
	w.routeFrameInput(&f)
	if w.closed {
		return false, time.Time{}, nil
	}
	// A cycle is terminal in either flush. Both the native event loop
	// and WindowProbe check frameErr before attempting another frame.
	if err := w.tick(false); err != nil || w.closed {
		w.frameErr = err
		return false, time.Time{}, err
	}
	w.draw(screen, scale, kept, setDamage, setOffload)
	// A partial or skipped paint reused all the existing scrims.
	w.input.openingPress = false
	if w.frameErr != nil || w.closed {
		// A layout effect may close the window and drop its statistics
		// after draw has already chosen the paint mode.
		w.drew, w.drewNow = FrameSkipped, false
		return false, time.Time{}, w.frameErr
	}
	if w.drew != FrameSkipped {
		framestats.Submitted(w.statsID, w.world().frame.raw())
		idleRelease.Drew()
	}
	w.cursor = w.cursorAt(f.pos)
	if w.closed {
		return false, time.Time{}, nil
	}
	next, wake = w.endFrame(f.drag)
	return next, wake, nil
}

// idleRelease gives the Go heap's spare memory back to the system once the
// windows have gone a while without drawing: see idlemem.
var idleRelease = idlemem.New(idlemem.After)

// routeFrameInput records pointer history before dispatch, then uses the
// handlers reached and signals written to decide how much to repaint.
func (w *Window) routeFrameInput(f *frameInput) {
	// When the pointer enters an unoccluded native view hole while no button
	// or drag is captured, substitute an off-window sentinel so ggui delivers a
	// synthetic PointerExit to whichever widget was previously hovered.
	capturing := w.input.pressed != nil || w.input.drag != nil || len(f.down) > 0
	if !capturing && w.natives.hadSlots && w.natives.pointInPassThrough(f.pos) {
		f.pos = Pt(-1e6, -1e6)
	}

	cf := w.canvas.fs()
	moved := !cf.hasPointer || cf.pointer != f.pos
	was, hadPointer := cf.pointer, cf.hasPointer
	cf.pointerWas, cf.wasKnown = was, hadPointer
	cf.pointer, cf.hasPointer = f.pos, true
	hasUserInput := (hadPointer && moved) || len(f.keys) > 0 || f.text != "" || f.composed() ||
		len(f.down) > 0 || len(f.up) > 0 || f.scrolled() ||
		f.touch || f.drag || len(f.drop) > 0
	var idleChanged bool
	idleNow := w.world().frame.raw()
	if hasUserInput {
		idleChanged = w.frameLoop.noteUserInput(idleNow)
	} else {
		idleChanged = w.frameLoop.updateIdleMotion(idleNow)
	}
	if idleChanged {
		w.dirty.Or(uint32(dirtyOther))
	}
	before, state, layout := w.world().delivered, reactive.StateGen(), layoutGen()
	w.dispatchInput(*f)
	w.handled = f.discrete() || w.world().delivered != before || reactive.StateGen() != state || layoutGen() != layout
	if w.closed {
		return
	}
	touched, touchedBy, placed := w.input.takeTouched()
	switch {
	case w.world().delivered != before:
		w.dirty.Or(uint32(dirtyInput))
	case !placed:
		w.dirty.Or(uint32(dirtyEvent))
	default:
		// What a pointer event reached is painted again, and what lies
		// beside it left as it was, unless the handler requested a full repaint.
		w.addRepaints(touched, touchedBy)
	}
	if moved && cf.pointerRead {
		w.pointerMoved(cf, was, hadPointer, f.pos)
	}
}

// discrete reports whether f holds a press, a release, a key, text or a drop,
// which come one at a time, rather than a pointer or a wheel only moving.
func (f *frameInput) discrete() bool {
	return len(f.down) > 0 || len(f.up) > 0 || len(f.keys) > 0 || f.text != "" || f.composed() || len(f.drop) > 0
}

// dispatchInput lets an existing app drag finish before the overlay can
// take the pointer. Otherwise a release over the inspector's panel would
// leave a slider or text selection captured indefinitely.
func (w *Window) dispatchInput(f frameInput) {
	w.deliver(f)
	if !w.closed && w.inspect && w.panel.Closed() {
		w.Inspector(false)
	}
}

// takeInput turns the events gathered since the last frame into this frame's
// input. Positions arrive in logical pixels already.
func (w *Window) takeInput() frameInput {
	f := w.pending
	w.pending = frameInput{}
	w.legacyIME.key = -1
	f.pos = w.pos
	// The union gathered from the frame's key presses, or the held keys
	// alone when there were none.
	f.mods = f.mods.Or(w.keyboard.Mods())
	var idBuf [8]ggwd.TouchID
	ids := idBuf[:0]
	if len(w.touches) > 0 {
		if len(w.touches) > len(idBuf) {
			ids = make([]ggwd.TouchID, 0, len(w.touches))
		}
		for id := range w.touches {
			ids = append(ids, id)
		}
		slices.Sort(ids)
	}
	if w.touch.apply(&f, ids, func(id ggwd.TouchID) Point { return w.touches[id] }) {
		f.touchEdges()
	}
	f.drag, f.dragAt = w.dragOver, w.dragAt
	return f
}

// endFrame marks the layout as seen and records the raw pacing period
// for other windows even when this one needs another frame immediately.
// Only the waiting path updates the clock's wake deadline.
func (w *Window) endFrame(drag bool) (bool, time.Time) {
	w.seenGen = layoutGen()
	if exp := w.overlays.nextExpiry(); !exp.IsZero() {
		w.world().frame.requestWake(exp)
	}
	if exp := w.world().nextLeavingOutroExpiry(); !exp.IsZero() {
		w.world().frame.requestWake(exp)
	}
	w.followed = w.wantsFrame(drag)
	if w.followed {
		w.pacedStep.Store(int64(w.world().frame.takePacedStep(&w.frameLoop)))
		return true, time.Time{}
	}
	wake, step := w.world().frame.takeWakeAligned(&w.frameLoop, w.alignPacedStep)
	w.pacedStep.Store(int64(step))
	return false, wake
}

// wantsFrame reports whether the next frame must run without waiting for
// input: an animation or a momentum scroll is moving, a widget read the
// clock while painting (a Motion, a caret blink), work is posted or runs
// every frame, a touch is down or files are being dragged over.
func (w *Window) wantsFrame(drag bool) bool {
	wd := w.world()
	// A layout asked for since the tree was last laid out, by a widget as
	// it painted or by the layout itself (a disclosure easing open asks
	// there, through Motion.LayoutTo), is run in a frame of its own. Nothing else
	// records it: seenGen takes the request as seen, and the frame would be
	// skipped as one nothing changed for, leaving the widget where it stood
	// until the next input. The frame is painted whole unless every such
	// request was held within a scroll's viewport, which is then noted as
	// contained; see Invalidate.
	//
	// A focus the frame moved shows in one more, but one that moves it again
	// asks for none: two widgets that each take it as they paint would have
	// the window never rest.
	w.refocusFrame = w.refocused && !w.refocusFrame
	w.refocused = false
	anim := wd.anims.active() || w.overlays.hasLeaving() || wd.hasUnstartedLeavingOutros()
	if anim && w.drew == FrameSkipped && w.drewNow && w.unaffected() && w.otherVisibleAnimDriver() {
		anim = false
	}
	wants := frameWants{
		relayout: w.root != nil && layoutGen() != w.laidGen,
		anim:     anim,
		callback: !w.frame.empty(),
		input: drag || w.touch.active || w.touch.waiting || w.input.touchMotion.target != nil || len(w.input.deferred) > 0 ||
			w.refocusFrame || w.input.needsPressCancel(),
	}
	w.markWanted(wants)
	switch {
	case wants.relayout:
		framestats.For(framestats.Layout)
	case wants.anim:
		framestats.For(framestats.Animation)
	case wd.frame.timeRead():
		// Only what read the time changes: the frame may be painted in
		// part. What else changes by then marks it dirty itself.
		framestats.For(framestats.Time)
	case wants.callback:
		framestats.For(framestats.Callback)
	case w.hasPosted() || (w.app != nil && w.app.hasAppPosted()):
		framestats.For(framestats.Posted)
	case wants.input:
		framestats.For(framestats.Input)
	case !w.semBehind.IsZero():
		w.dirty.Or(uint32(dirtyOther))
		framestats.For(framestats.Time)
	case w.offloadForceUpload:
		w.dirty.Or(uint32(dirtyOther))
		framestats.For(framestats.Time)
	default:
		return false
	}
	return true
}

// frameWants is what, besides time read and posted work, wants the next
// frame to run without waiting for input: a layout, an animation, work
// run every frame, a touch or a drag in progress, or a focus that moved to
// what the frame had painted, as a dialog's does to its first control as it
// opens: the ring shows painted again.
type frameWants struct {
	relayout, anim, callback, input bool
}

// markWanted marks the window dirty for each of wants, a layout only when
// a request for it was not held within a scroll's viewport. An animation
// marks nothing: it writes a signal as it steps, and the frame it steps in
// tells from what reads that how much of the window to paint.
func (w *Window) markWanted(wants frameWants) {
	if wants.relayout && (freeGen() != w.laidFree || len(w.frameLoop.contained) == 0) {
		w.dirty.Or(uint32(dirtyLayout))
	}
	if wants.callback {
		w.dirty.Or(uint32(dirtyCallback))
	}
	if wants.input {
		w.dirty.Or(uint32(dirtyInput))
	}
}

// otherVisibleAnimDriver reports whether another open, visible, non-minimized
// sibling window in the same App is already driving shared world animations.
func (w *Window) otherVisibleAnimDriver() bool {
	if w.app == nil {
		return false
	}
	w.app.mu.Lock()
	defer w.app.mu.Unlock()
	for _, other := range w.app.windows {
		if other == w || other.closed {
			continue
		}
		if other.followed && other.Visible() && reactive.Peek(other.state) != WindowMinimized {
			return true
		}
	}
	return false
}

// wakeOtherVisibleWindow wakes one open, visible, non-minimized sibling window
// so shared world animations continue progressing if this window hides/closes.
func (w *Window) wakeOtherVisibleWindow() {
	if w.app == nil {
		return
	}
	w.app.mu.Lock()
	var target *Window
	for _, other := range w.app.windows {
		if other == w || other.closed {
			continue
		}
		if other.Visible() && reactive.Peek(other.state) != WindowMinimized {
			target = other
			break
		}
	}
	w.app.mu.Unlock()
	if target != nil {
		target.wakeFrame()
	}
}
