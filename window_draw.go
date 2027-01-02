package ggui

import (
	"image"
	"time"

	"github.com/ggstaxx/ggfx"
	"github.com/ggstaxx/ggfx/host"
	"github.com/ironpark/ggui/internal/framestats"
	"github.com/ironpark/ggui/internal/reactive"
)

// draw paints the tree to screen, which is in physical pixels at scale
// pixels per logical pixel, so that a HiDPI monitor gets a sharp image while
// widgets keep working in logical pixels.
func (w *Window) draw(screen *ggfx.Image, scale float64, kept bool, setDamage func([]image.Rectangle), setOffload offloadSink) {
	dirtyBits := w.takeDirty(scale)
	if done := w.world().anims.done; done != w.animsDone {
		w.animsDone = done
		dirtyBits |= dirtyAnim
	}
	if w.overlays.hasLeaving() {
		dirtyBits |= dirtyAnim
	}
	if !w.semBehind.IsZero() && FrameTime().Sub(w.semBehind) >= mostSemBehind {
		dirtyBits |= dirtyOther
	}
	asked := w.takeRepaints()
	frames := -len(asked)
	asked, whole := w.natives.takeFrames(asked)
	frames += len(asked)
	if whole {
		dirtyBits |= dirtyOther
	}
	pointer := w.pointerAsked
	w.pointerAsked = false
	if (dirtyBits == 0 || dirtyBits == dirtySignal) && w.paintedLayoutCount == w.layoutCount && !w.effectsRan() && w.paintOnlyChange(w.logicalSize(screen)) {
		dirtyBits = 0
		w.commitPaintDepVersions()
		asked = append(asked, w.paintDamages...)
		w.paintDirty = false
		w.paintDamages = w.paintDamages[:0]
		w.laidGen, w.laidFree = layoutGen(), freeGen()
		w.motionGen, w.seenGen = reactive.StateGen(), layoutGen()
		// Even when all changed paint-only widgets have empty (0x0) bounds,
		// user Effect/Watch callbacks attached to those signals must still run.
		if len(asked) == 0 && len(w.motion) == 0 {
			setRunning(&w.frameLoop)
			w.laidThisFrame = false
			if err := w.settle(w.logicalSize(screen)); err != nil {
				w.frameErr = err
				return
			}
			if w.closed {
				return
			}
			if w.laidThisFrame || w.stateChanged() || w.frameLoop.unheld || w.effectsRan() {
				dirtyBits |= dirtySignal
			}
		}
	}
	w.framesOnly = len(asked) == frames
	if w.skipFrame(kept, dirtyBits, asked) {
		return
	}
	target, kept := w.paintTarget(screen, kept)
	contained := w.takeContained()
	defer w.frameLoop.endFrameFree(len(contained) > 0, false)
	// within is where a frame whose changes a scroll contains paints, in
	// pixels; empty, the frame paints all of it.
	var within image.Rectangle
	// Only a whole frame reconciles the native view slots. One is painted
	// while they are still settling, or when a scroll moved, which may carry a
	// slot with it. Any other frame leaves the slots where they are:
	// drawPartial refuses one that reaches an underlay, or finds a texture's
	// slot other than it was.
	forceWholeNative := w.natives.pendingResync() || len(contained) > 0 && w.natives.activeOrPrevious()
	if wanted := len(w.motion) > 0 || len(asked) > 0; dirtyBits != 0 || forceWholeNative {
		if wanted || len(contained) > 0 {
			refusePartialDirty(dirtyBits)
			if dirtyBits == 0 {
				framestats.Refuse(nativeViewReached)
			}
		}
	} else if len(contained) > 0 {
		within = w.containedDamage(target, kept, contained, asked)
	} else if wanted && w.drawPartial(screen, target, kept, asked, pointer, setDamage, setOffload) {
		return
	}
	if w.animated && dirtyBits == 0 && within.Empty() {
		w.world().anims.noteDirtiers()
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

// setScale takes scale, the device pixels per logical pixel a frame is
// drawn at, as the canvas's and Scale's, and marks the window dirty for a
// change. A frame takes it before its input and effects run, so that they
// and its layout see one factor. Zero, a negative or NaN scale is none.
func (w *Window) setScale(scale float64) {
	if !(scale > 0) || scale == w.canvas.scale {
		return
	}
	w.canvas.scale = scale
	w.offloadFlush.invalidate()
	w.dirty.Or(uint32(dirtyScale))
	reactive.Set(w.scale, scale)
}

// takeDirty takes what marked the window dirty since the last frame, a
// change of scale and semantics someone now wants among it.
func (w *Window) takeDirty(scale float64) dirtyReason {
	w.setScale(scale)
	dirtyBits := dirtyReason(w.dirty.Swap(0))
	// After the swap, not before: a native view's invalidation that finds the
	// flag still set is dropped, and this frame, which paints after this,
	// shows what it announced. One that comes later marks the window dirty
	// again. See nativeWindowHost.invalidate.
	w.natives.invalidated.Store(false)
	if w.canvas.fs().semOff && (w.performs.Load() > 0 || w.semWanted.Load() || w.ax.Listening()) {
		dirtyBits |= dirtyOther
	}
	return dirtyBits
}

// skipFrame reports, counting the frame skipped, whether nothing changed
// since the last frame, which the screen kept.
func (w *Window) skipFrame(kept bool, dirtyBits dirtyReason, asked []Rect) bool {
	if !kept || dirtyBits != 0 || len(asked) != 0 || len(w.motion) != 0 || w.motionLost || len(w.frameLoop.contained) != 0 ||
		w.natives.pendingResync() {
		return false
	}
	if w.stateChanged() && (reactive.LayoutGen() != reactive.StateGen() || !w.unaffected()) {
		return false
	}
	w.flushAnnouncements()
	// Nothing changed: work was posted that wrote nothing, say. The
	// screen keeps the last frame, and untouched, nothing is presented.
	framestats.CountSkipped()
	w.setDrew(FrameSkipped)
	return true
}

// flushAnnouncements drains queued live-region announcements and delivers them
// to the accessibility bridge when assistive technology is listening.
func (w *Window) flushAnnouncements() {
	if notices := w.takeAnnouncements(); len(notices) > 0 && w.ax.Listening() {
		w.ax.Publish(w.semantics(), notices)
	}
}

// drawWhole paints the whole tree into target, or the part of it within
// when that is not empty, and presents it on screen.
func (w *Window) drawWhole(screen, target *ggfx.Image, within image.Rectangle, setDamage func([]image.Rectangle), setOffload offloadSink) {
	d := &w.drawing
	retryFn := d.retryFn
	if retryFn == nil {
		retryFn = d.retryPaint
	}
	*d = windowDraw{w: w, screen: screen, target: target, dst: target, setDamage: setDamage, retryFn: retryFn}
	w.setDrew(FrameWhole)
	defer d.release()
	if !within.Empty() && target.Bounds() != within {
		sub := target.RecyclableSubImage(within)
		d.dst = sub
		d.dstSub = sub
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
		fs := w.canvas.fs()
		clear(fs.nativeSlots)
		fs.nativeSlots = fs.nativeSlots[:0]
		fs.nativeTileMask = 0
		w.reconcileNativeViews(fs, w.canvas.Scale(), w.natives.sink)
		return
	}
	defer w.canvas.trimLayers()
	w.aim(d.dst)
	defer w.presentBackdrop(screen, target)
	logical := w.logicalSize(screen)
	if reactive.Peek(w.viewport) != logical {
		reactive.Set(w.viewport, logical)
	}
	d.tracing = w.inspect || len(w.sinks) > 0
	d.axListening = w.ax.Listening()
	fs := w.canvas.fs()
	fs.offloadEnabled = setOffload.set != nil && !d.tracing && target == screen
	fs.offloadCaps = setOffload.caps
	fs.offloadHasSprite = setOffload.hasSprite
	fs.offloadForceUpload = w.offloadForceUpload
	w.offloadForceUpload = false
	fs.coveredLoops = w.coveredLoops
	fs.nativeWindow = w
	w.resetPassOffloadLayers()
	if w.natives.activeOrPrevious() {
		// Before the slots paint: what a driver staged since the last frame
		// is what they draw in this one.
		w.natives.drainOnPaint()
	}
	pass := paintPass{
		size:       logical,
		tracing:    d.tracing,
		semOff:     !w.semWanted.Load() && w.performs.Load() == 0 && !d.tracing && !d.axListening,
		hooks:      d,
		retryPaint: d.retryFn,
	}
	_, err := w.paint(pass)
	if err != nil || w.closed {
		clear(fs.offloads)
		fs.offloads = fs.offloads[:0]
		w.resetPassOffloadLayers()
		w.frameErr = err
		return
	}
	w.semBehind = time.Time{}
	if !d.filled {
		d.dst.Fill(w.background())
	}
	// If d.settled() upgraded a FrameContained pass to FrameWhole (d.dst == d.target),
	// treat this as a full-window replacement so no stale/duplicate loops survive.
	effectiveWithin := within
	if d.dst == d.target {
		effectiveWithin = image.Rectangle{}
	}
	w.finishOffloads(fs, effectiveWithin, setOffload)
	clear(fs.offloads)
	fs.offloads = fs.offloads[:0]
	w.reconcileNativeViews(fs, w.canvas.Scale(), w.natives.sink)
	clear(fs.nativeSlots)
	fs.nativeSlots = fs.nativeSlots[:0]
	fs.nativeTileMask = 0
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
		clear(w.activeOffloads)
		w.activeOffloads = w.activeOffloads[:0]
		w.publishOffloads(fs, nil, setOffload)
		return
	}
	w.drawing.withinBuf[0] = within
	w.publishOffloads(fs, w.drawing.withinBuf[:1], setOffload)
}

// publishOffloads updates watched IDs and replaces groups in repainted
// pixels. A whole frame has already cleared both coverage and groups.
func (w *Window) publishOffloads(f *frameState, pixels []image.Rectangle, sink offloadSink) {
	for _, lw := range f.loopWatches {
		if w.coveredLoops[lw.id] == lw.covered {
			continue
		}
		if !lw.covered && f.partial && (w.overlays.active() || !heldBy(f.regions, lw.rect)) {
			// A presented overlay or a covering sibling outside the repainted
			// regions may still cover the loop. Only clear coverage once all
			// of lw.rect was repainted (or on a whole frame).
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
	oldLen := len(w.activeOffloads)
	startNew := kept
	w.activeOffloads = append(w.activeOffloads[:kept], f.offloads...)
	for i := startNew; i < len(w.activeOffloads); i++ {
		w.activeOffloads[i].onUploaded = nil
	}
	if len(w.activeOffloads) < oldLen {
		clear(w.activeOffloads[len(w.activeOffloads):oldLen])
	}
	w.compactActiveOffloadLayers()
	w.resetPassOffloadLayers()
	if w.flushOffloadLayers(sink) {
		for i := range f.offloads {
			framestats.RecordOffload()
			if fn := f.offloads[i].onUploaded; fn != nil {
				f.offloads[i].onUploaded = nil
				fn()
			}
		}
	}
}

func (w *Window) coverLoop(id uint64) {
	if w.coveredLoops == nil {
		w.coveredLoops = make(map[uint64]bool)
	}
	w.coveredLoops[id] = true
}

func (w *Window) resetPassOffloadLayers() {
	if len(w.passOffloadLayers) > 0 {
		clear(w.passOffloadLayers)
		w.passOffloadLayers = w.passOffloadLayers[:0]
	}
}

func (w *Window) resetOffloadState() {
	clear(w.activeOffloads)
	w.activeOffloads = w.activeOffloads[:0]
	clear(w.offloadLayers)
	w.offloadLayers = w.offloadLayers[:0]
	w.resetPassOffloadLayers()
	clear(w.coveredLoops)
	w.hadOffloads = false
	w.offloadForceUpload = false
	w.offloadFlush.invalidate()
}

// compactActiveOffloadLayers packs every active group's layers contiguously
// into w.offloadLayers and repoints each group's layers sub-slice to it.
// Surviving groups from the previous publish occupy strictly ascending offsets
// within w.offloadLayers, so in-place compaction when total <= cap(w.offloadLayers)
// never overwrites unread surviving layers while detaching newly painted groups
// from w.passOffloadLayers.
func (w *Window) compactActiveOffloadLayers() {
	total := 0
	for i := range w.activeOffloads {
		total += len(w.activeOffloads[i].layers)
	}
	if total == 0 {
		clear(w.offloadLayers)
		w.offloadLayers = w.offloadLayers[:0]
		for i := range w.activeOffloads {
			w.activeOffloads[i].layers = nil
		}
		return
	}
	if cap(w.offloadLayers) < total {
		next := make([]host.MotionLayer, total)
		pos := 0
		for i := range w.activeOffloads {
			g := &w.activeOffloads[i]
			n := len(g.layers)
			if n == 0 {
				g.layers = nil
				continue
			}
			copy(next[pos:pos+n], g.layers)
			g.layers = next[pos : pos+n : pos+n]
			pos += n
		}
		clear(w.offloadLayers)
		w.offloadLayers = next
		return
	}
	oldLen := len(w.offloadLayers)
	buf := w.offloadLayers[:total]
	pos := 0
	for i := range w.activeOffloads {
		g := &w.activeOffloads[i]
		n := len(g.layers)
		if n == 0 {
			g.layers = nil
			continue
		}
		if &buf[pos] != &g.layers[0] {
			copy(buf[pos:pos+n], g.layers)
		}
		g.layers = buf[pos : pos+n : pos+n]
		pos += n
	}
	if total < oldLen {
		clear(w.offloadLayers[total:oldLen])
	}
	w.offloadLayers = buf
}

func (w *Window) offloadSurfaceSize() image.Point {
	if w.drawing.screen != nil {
		return w.drawing.screen.Bounds().Size()
	}
	if w.canvas.Image != nil {
		return w.canvas.Image.Bounds().Size()
	}
	return image.Point{}
}

func (w *Window) clearOffloads(setOffload offloadSink) {
	clear(w.activeOffloads)
	w.activeOffloads = w.activeOffloads[:0]
	clear(w.offloadLayers)
	w.offloadLayers = w.offloadLayers[:0]
	w.resetPassOffloadLayers()
	clear(w.coveredLoops)
	w.offloadForceUpload = false
	w.offloadFlush.invalidate()
	w.flushOffloadLayers(setOffload)
}

func (w *Window) flushOffloadLayers(setOffload offloadSink) bool {
	if setOffload.set == nil {
		w.hadOffloads = false
		w.offloadFlush.invalidate()
		return false
	}
	if len(w.offloadLayers) == 0 && !w.hadOffloads {
		return true
	}
	size := w.offloadSurfaceSize()
	const commit = host.MotionWithFrame
	if w.offloadFlush.matches(w.offloadLayers, setOffload, size, commit) {
		if setOffload.caps.ResidentSprites {
			stripResidentPixels(w.offloadLayers)
		}
		return true
	}
	if setOffload.set(w.offloadLayers, commit) {
		w.hadOffloads = len(w.offloadLayers) > 0
		if w.hadOffloads {
			w.offloadFlush.save(w.offloadLayers, setOffload, size, commit)
			if setOffload.caps.ResidentSprites {
				stripResidentPixels(w.offloadLayers)
			}
		} else {
			w.offloadFlush.invalidate()
		}
		return true
	}
	w.offloadFlush.invalidate()
	if setOffload.caps.ResidentSprites && hasPixelLessResidentLayer(w.offloadLayers) {
		// A resident sprite or flip book was evicted, dropped, or tint-mismatched
		// between HasOffloadSprite and SetMotionLayers (or on a surviving partial
		// layer). Clear retained active layers and schedule a whole recovery frame
		// with HasOffloadSprite forced false so widgets supply fresh CPU pixels.
		clear(w.activeOffloads)
		w.activeOffloads = w.activeOffloads[:0]
		clear(w.offloadLayers)
		w.offloadLayers = w.offloadLayers[:0]
		w.offloadForceUpload = true
		w.markDirty(dirtyOther)
	}
	return false
}

// windowDraw is what a Window's whole frame keeps while it paints, the
// paint's hooks among it: kept on the Window, a frame allocates none of it.
type windowDraw struct {
	w                   *Window
	screen, target, dst *ggfx.Image // dst is where the frame paints: target, or the part a scroll contains
	dstSub              *ggfx.Image // recyclable sub-image when dst != target
	setDamage           func([]image.Rectangle)
	retryFn             func(*frameState) bool
	withinBuf           [1]image.Rectangle
	tracing             bool
	axListening         bool
	// filled is whether the background was filled: once the settle has
	// run, which may change the theme it comes from, or turn a frame a
	// scroll contains into a whole one.
	filled bool
}

func (d *windowDraw) retryPaint(f *frameState) bool {
	w := d.w
	covered := w.recordNewlyCoveredLoops(f)
	attached := w.attachPendingUnderlaySlots(f, w.canvas.Scale())
	cut := d.dst != d.target && w.cutsRead(d.target, d.dst.Bounds())
	if !covered && !attached && !cut {
		return false
	}
	if cut {
		framestats.Refuse("spilled")
		d.dst = d.target
		w.aim(d.dst)
		d.damage(d.screen.Bounds())
	}
	// Either a popup/menu/toast overlapped a NativeLoop that skipped GPU
	// drawing, or a newly mounted underlay view just attached and
	// needs its hole punched in exact Z-order: clear target and re-paint
	// once before publishing regions/semantics/hooks/overlays.
	w.resetPassOffloadLayers()
	f.coveredLoops = w.coveredLoops
	d.dst.Fill(w.background())
	return true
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
func (d *windowDraw) release() {
	if d.dstSub != nil {
		if d.w != nil && d.w.canvas.Image == d.dstSub {
			d.w.canvas.Image = d.target
		}
		d.dstSub.Recycle()
	}
	retryFn := d.retryFn
	*d = windowDraw{retryFn: retryFn}
}

// settled implements paintHooks.
func (d *windowDraw) settled() {
	w := d.w
	unheld := w.frameLoop.unheld
	w.frameLoop.unheld = false
	bg := w.background()
	if d.dst != d.target && (w.freeChanged() || unheld || bg != w.drawnBg) {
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
	w.drawnBg = bg
	if appRunning.Load() && !w.cfg.Transparent && Appearance(appearance.Load()) == AppearanceSystem {
		syncSurfaceAppearance(bg)
	}
	d.dst.Fill(bg)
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
	notices := w.takeAnnouncements()
	if d.axListening {
		w.ax.Publish(w.semantics(), notices)
	}
	if d.tracing {
		w.publishInspect(&w.canvas, w.semantics())
	}
}
