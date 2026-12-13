package ggui

import (
	"image"
	"time"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggfx/host"
	"github.com/ironpark/ggui/internal/framestats"
	"github.com/ironpark/ggui/internal/idlemem"
)

// frameOn runs one frame into screen: all of runFrameEvent that needs no
// native window, which a WindowProbe runs as well, so that a test sees the
// frames a window paints and asks for, not ones like them. It reports
// whether the next frame must run without waiting for input and, when it
// need not, the instant a widget asked to be painted again at, or zero.
// The cursor the frame leaves is w.cursor.
func (w *Window) frameOn(screen *ggfx.Image, scale float64, kept bool, setDamage func([]image.Rectangle), setOffload offloadSink) (next bool, wake time.Time, err error) {
	// Handlers dispatched below reach this window through CurrentHost.
	w.beginFrame()
	f := w.takeInput()
	cf := w.canvas.fs()
	moved := !cf.hasPointer || cf.pointer != f.pos
	was, hadPointer := cf.pointer, cf.hasPointer
	cf.pointerWas, cf.wasKnown = was, hadPointer
	cf.pointer, cf.hasPointer = f.pos, true
	hasUserInput := (hadPointer && moved) || len(f.keys) > 0 || f.text != "" || f.composed() ||
		len(f.down) > 0 || len(f.up) > 0 || f.wheel != (Point{}) || f.wheelPx != (Point{}) ||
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
	before := w.world().delivered
	w.dispatchInput(f)
	touched, touchedBy, placed := w.input.takeTouched()
	switch {
	case w.world().delivered != before:
		w.dirty.Or(uint32(dirtyInput))
	case !placed:
		w.dirty.Or(uint32(dirtyEvent))
	default:
		// What a pointer event reached is painted again, and what lies
		// beside it left as it was, unless a signal was written too.
		w.addRepaints(touched, touchedBy)
	}
	if moved && cf.pointerRead {
		w.pointerMoved(cf, was, hadPointer, f.pos)
	}
	if w.closed {
		return false, time.Time{}, nil
	}
	if err := w.tick(false); err != nil {
		return false, time.Time{}, err
	}
	w.frameSetOffload = setOffload
	defer func() { w.frameSetOffload = offloadSink{} }()
	w.draw(screen, scale, kept, setDamage)
	if w.frameErr != nil {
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
	if w.endFrame(f) {
		w.pacedStep.Store(int64(w.world().frame.takePacedStep()))
		return true, time.Time{}, nil
	}
	wake, step := w.world().frame.takeWakeAligned(w.alignPacedStep)
	w.pacedStep.Store(int64(step))
	return false, wake, nil
}

// idleRelease gives the Go heap's spare memory back to the system once the
// windows have gone a while without drawing: see idlemem.
var idleRelease = idlemem.New(idlemem.After)

// draw paints the tree to screen, which is in physical pixels at scale
// pixels per logical pixel, so that a HiDPI monitor gets a sharp image while
// widgets keep working in logical pixels.
func (w *Window) draw(screen *ggfx.Image, scale float64, kept bool, setDamage func([]image.Rectangle)) {
	setOffload := w.frameSetOffload
	dirtyBits := w.takeDirty(scale)
	asked := w.takeRepaints()
	pointer := w.pointerAsked
	w.pointerAsked = false
	if w.skipFrame(kept, dirtyBits, asked) {
		return
	}
	target, kept := w.paintTarget(screen, kept)
	contained := w.takeContained()
	defer w.frameLoop.endFrameFree(len(contained) > 0, false)
	// within is where a frame whose changes a scroll contains paints, in
	// pixels; empty, the frame paints all of it.
	var within image.Rectangle
	if wanted := len(w.motion) > 0 || len(asked) > 0; dirtyBits != 0 {
		if wanted || len(contained) > 0 {
			refusePartialDirty(dirtyBits)
		}
	} else if len(contained) > 0 {
		within = w.containedDamage(target, kept, contained, asked)
	} else if wanted && w.drawPartial(screen, target, kept, asked, pointer, setDamage, setOffload) {
		return
	}
	w.drawWhole(screen, target, within, setDamage, setOffload)
}

// paintKinds is each FramePaint as framestats counts it.
var paintKinds = [...]framestats.Kind{
	FrameSkipped: framestats.Skipped, FramePartial: framestats.Partial,
	FrameContained: framestats.Contained, FrameWhole: framestats.Whole,
}

// setDrew notes how the frame running painted.
func (w *Window) setDrew(p FramePaint) { w.drew, w.drewNow = p, true }

// takeDirty takes what marked the window dirty since the last frame, a
// change of scale and semantics someone now wants among it.
func (w *Window) takeDirty(scale float64) dirtyReason {
	dirtyBits := dirtyReason(w.dirty.Swap(0))
	if scale > 0 {
		if scale != w.canvas.scale {
			dirtyBits |= dirtyScale
			w.canvas.scale = scale
		}
	}
	if w.canvas.fs().semOff && (w.performs.Load() > 0 || w.semWanted.Load() || w.ax.Listening()) {
		dirtyBits |= dirtyOther
	}
	return dirtyBits
}

// skipFrame reports, counting the frame skipped, whether nothing changed
// since the last frame, which the screen kept.
func (w *Window) skipFrame(kept bool, dirtyBits dirtyReason, asked []Rect) bool {
	if !kept || dirtyBits != 0 || len(asked) != 0 || len(w.motion) != 0 || w.motionLost || len(w.frameLoop.contained) != 0 ||
		w.stateChanged() {
		return false
	}
	// Nothing changed: work was posted that wrote nothing, say. The
	// screen keeps the last frame, and untouched, nothing is presented.
	framestats.CountSkipped()
	w.setDrew(FrameSkipped)
	return true
}

// drawWhole paints the whole tree into target, or the part of it within
// when that is not empty, and presents it on screen.
func (w *Window) drawWhole(screen, target *ggfx.Image, within image.Rectangle, setDamage func([]image.Rectangle), setOffload offloadSink) {
	d := &w.drawing
	*d = windowDraw{w: w, screen: screen, target: target, dst: target, setDamage: setDamage}
	w.setDrew(FrameWhole)
	defer d.release()
	if !within.Empty() {
		d.dst = target.SubImage(within).(*ggfx.Image)
	}
	if within.Empty() {
		// All of it changes: the screen need not start from a copy of the last frame.
		d.damage(screen.Bounds())
	} else {
		d.damage(within)
	}
	if w.root == nil {
		d.dst.Fill(w.background())
		w.clearOffloads(setOffload)
		return
	}
	defer w.canvas.trimLayers()
	w.aim(d.dst)
	defer w.presentBackdrop(screen, target)
	logical := w.logicalSize(screen)
	if Untrack(w.viewport.Get) != logical {
		w.viewport.Set(logical)
	}
	d.tracing = w.inspect || len(w.sinks) > 0
	fs := w.canvas.fs()
	fs.offloadEnabled = setOffload.set != nil && !d.tracing && target == screen
	fs.offloadCaps = setOffload.caps
	fs.coveredLoops = w.coveredLoops
	pass := paintPass{
		size:    logical,
		tracing: d.tracing,
		semOff:  !w.semWanted.Load() && w.performs.Load() == 0 && !d.tracing && !w.ax.Listening(),
		hooks:   d,
		retryPaint: func(f *frameState) bool {
			if !w.recordNewlyCoveredLoops(f) {
				return false
			}
			// A popup/menu/toast painted later in the pass overlapped a NativeLoop
			// that skipped GPU drawing: clear target and re-paint the tree once
			// before publishing regions/semantics/hooks/overlays so zero blank
			// frame reaches the screen and no side effects run twice.
			f.coveredLoops = w.coveredLoops
			d.dst.Fill(w.background())
			return true
		},
	}
	_, err := w.paint(pass)
	if !d.filled {
		// The loop closed or lost its root as it settled: what is
		// presented is the background, not what the screen kept.
		d.dst.Fill(w.background())
	}
	if err != nil {
		w.frameErr = err
		return
	}
	// If d.settled() upgraded a FrameContained pass to FrameWhole (d.dst == d.target),
	// treat this as a full-window replacement so no stale/duplicate loops survive.
	effectiveWithin := within
	if d.dst == d.target {
		effectiveWithin = image.Rectangle{}
	}
	w.finishOffloads(fs, effectiveWithin, setOffload)
	w.noteMotion(target)
}

// recordNewlyCoveredLoops checks whether any NativeLoop accepted in this pass
// (which skipped GPU drawing) was subsequently overlapped by a later draw.
// If so, it records those IDs in w.coveredLoops and returns true.
func (w *Window) recordNewlyCoveredLoops(fs *frameState) bool {
	newlyCovered := false
	for _, lw := range fs.loopWatches {
		if lw.accepted && lw.covered {
			w.coverLoop(lw.id)
			newlyCovered = true
		}
	}
	return newlyCovered
}

// finishOffloads updates w.coveredLoops and w.activeOffloads after a whole or
// contained paint pass and delivers the updated list to setOffload.
func (w *Window) finishOffloads(fs *frameState, within image.Rectangle, setOffload offloadSink) {
	if !fs.offloadEnabled {
		w.clearOffloads(setOffload)
		return
	}
	if within.Empty() {
		clear(w.coveredLoops)
		w.activeOffloads = w.activeOffloads[:0]
		w.publishOffloads(fs, nil, setOffload)
		return
	}
	w.publishOffloads(fs, []image.Rectangle{within}, setOffload)
}

// publishOffloads updates watched IDs and replaces groups in repainted
// pixels. A whole frame has already cleared both coverage and groups.
func (w *Window) publishOffloads(f *frameState, pixels []image.Rectangle, sink offloadSink) {
	for _, lw := range f.loopWatches {
		if w.coveredLoops[lw.id] == lw.covered {
			continue
		}
		if lw.covered {
			w.coverLoop(lw.id)
		} else {
			delete(w.coveredLoops, lw.id)
		}
	}
	// A named group can move into the repaint from outside it.
	kept := 0
groups:
	for i := range w.activeOffloads {
		prev := &w.activeOffloads[i]
		if prev.id != 0 && offloadIndex(f.offloads, prev.id) >= 0 {
			continue
		}
		for _, r := range pixels {
			if prev.reach.Overlaps(r) {
				continue groups
			}
		}
		if kept != i {
			w.activeOffloads[kept] = *prev
		}
		kept++
	}
	w.activeOffloads = append(w.activeOffloads[:kept], f.offloads...)
	w.flushOffloads(sink)
}

func (w *Window) coverLoop(id uint64) {
	if w.coveredLoops == nil {
		w.coveredLoops = make(map[uint64]bool)
	}
	w.coveredLoops[id] = true
}

func (w *Window) clearOffloads(setOffload offloadSink) {
	w.activeOffloads = w.activeOffloads[:0]
	clear(w.coveredLoops)
	w.flushOffloads(setOffload)
}

func (w *Window) flushOffloads(setOffload offloadSink) {
	if setOffload.set == nil {
		w.hadOffloads = false
		return
	}
	if len(w.activeOffloads) == 0 && !w.hadOffloads {
		return
	}
	w.offloadLayers = w.offloadLayers[:0]
	for _, g := range w.activeOffloads {
		w.offloadLayers = append(w.offloadLayers, g.layers...)
	}
	setOffload.set(w.offloadLayers, host.MotionWithFrame)
	w.hadOffloads = len(w.activeOffloads) > 0
}

// windowDraw is what a Window's whole frame keeps while it paints, the
// paint's hooks among it: kept on the Window, a frame allocates none of it.
type windowDraw struct {
	w                   *Window
	screen, target, dst *ggfx.Image // dst is where the frame paints: target, or the part a scroll contains
	setDamage           func([]image.Rectangle)
	tracing             bool
	// filled is whether the background was filled: once the settle has
	// run, which may change the theme it comes from, or turn a frame a
	// scroll contains into a whole one.
	filled bool
}

// damage tells the host, when it asked, that r is what the frame changes.
func (d *windowDraw) damage(r image.Rectangle) {
	if d.setDamage != nil {
		d.w.damagePx = append(d.w.damagePx[:0], r)
		d.setDamage(d.w.damagePx)
	}
}

// release lets go of what the frame held. The damage last given stays in
// the Window's damagePx, which the host may read until the next frame.
func (d *windowDraw) release() { *d = windowDraw{} }

// settled implements paintHooks.
func (d *windowDraw) settled() {
	w := d.w
	unheld := w.frameLoop.unheld
	w.frameLoop.unheld = false
	if d.dst != d.target && (w.freeChanged() || unheld) {
		// The layout changed more than the boundaries held: paint all of
		// it.
		if unheld {
			framestats.Refuse("sized by content")
		} else {
			framestats.Refuse("state changed")
			w.frameLoop.endFrameFree(true, true)
		}
		d.dst = d.target
		w.aim(d.dst)
		d.damage(d.screen.Bounds())
	}
	d.dst.Fill(w.background())
	d.filled = true
}

// painted implements paintHooks.
func (d *windowDraw) painted() {
	w := d.w
	// Counted once the settle had its chance to paint it whole.
	if d.dst != d.target {
		framestats.CountContained()
		w.setDrew(FrameContained)
	}
	w.ax.Publish(w.semantics(), w.takeAnnouncements())
	if d.tracing {
		w.publishInspect(&w.canvas, w.semantics())
	}
}
