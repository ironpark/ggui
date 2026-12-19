//go:build (unix && !ios && !android) || windows

package main

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"os"

	"github.com/ironpark/ggfx"
	ggfxremote "github.com/ironpark/ggfx/remote"
	"github.com/ironpark/ggwd"
	"github.com/ironpark/ggwd/remote"
)

var background = color.RGBA{0x1f, 0x1f, 0x23, 0xff}

// service frees the apps that went away and replays the shown app's
// batches. It runs inside a frame: a background frame, which comes
// whatever the window is doing, or a window's FrameEvent (composing != nil).
func (v *session) service(windowFrame bool, composing *ggwd.Window) {
	v.mu.Lock()
	gone := v.gone
	v.gone = nil
	a := v.cur
	v.mu.Unlock()
	for _, g := range gone {
		v.freeApp(g)
	}
	v.replayPending(a, windowFrame, composing)
	for _, d := range v.dumps {
		if err := v.dump(d); err != nil {
			log.Printf("dumping window %d: %v", d.windowID, err)
		}
		v.events.send(event{Type: evDumped, Path: d.path, WindowID: d.windowID})
	}
	v.dumps = nil
}

// freeApp frees one gone app: its replayer and its shared memory.
func (v *session) freeApp(g *app) {
	if r := v.replayers[g]; r != nil {
		images, shaders := r.Live()
		if err := r.Dispose(); err != nil {
			log.Printf("freeing app %d: %v", g.pid, err)
		}
		if v.opts.debug {
			li, ls := r.Live()
			log.Printf("app %d freed: %d images and %d shaders, %d and %d left", g.pid, images, shaders, li, ls)
		}
		delete(v.replayers, g)
	}
	g.mu.Lock()
	for _, b := range append(g.oldShm, g.shm) {
		if b != nil {
			_ = remote.Unmap(b)
		}
	}
	g.shm, g.oldShm, g.pending = nil, nil, nil
	g.mu.Unlock()
}

// replayPending replays the shown app's queued batches, if this frame should
// show them.
func (v *session) replayPending(a *app, windowFrame bool, composing *ggwd.Window) {
	if a == nil || !(windowFrame || !v.opts.windowFramesOnly) {
		return
	}
	a.mu.Lock()
	pending, old := a.pending, a.oldShm
	a.pending, a.oldShm = nil, nil
	a.mu.Unlock()
	r := v.replayers[a]
	if r == nil && len(pending) > 0 {
		r = ggfxremote.NewReplayer()
		v.replayers[a] = r
	}
	for _, p := range pending {
		if !v.replay(a, r, p.shm, p.batch, composing) {
			break
		}
	}
	for _, b := range old {
		_ = remote.Unmap(b)
	}
}

// replay replays one batch of a's into its referenced window screen targets
// and always acks it. It reports false when the app is dropped for a bad batch.
func (v *session) replay(a *app, r *ggfxremote.Replayer, shm []byte, b *remote.Batch, composing *ggwd.Window) bool {
	drop := func(err error) bool {
		log.Printf("app %d's batch %d: %v; dropping the app", a.pid, b.Seq, err)
		_ = a.conn.Close()
		return false
	}
	if b.Offset < 0 || b.Length < 0 || b.Offset > int64(len(shm)) || b.Length > int64(len(shm))-b.Offset {
		return drop(errors.New("outside its shared memory"))
	}
	batch := shm[b.Offset : b.Offset+b.Length]
	screens, err := r.ScreenSizes(batch)
	if err != nil {
		return drop(err)
	}
	var targets map[uint32]*ggfx.Image
	if len(screens) > 0 {
		targets = make(map[uint32]*ggfx.Image, len(screens))
		for _, sd := range screens {
			targets[sd.SurfaceID] = v.targetFor(a, sd.SurfaceID, sd.Width, sd.Height)
		}
	}
	if b.Read != nil {
		return v.replayRead(a, r, batch, targets, b)
	}
	res, err := r.ReplayMulti(batch, targets)
	if err != nil {
		return drop(err)
	}
	// Always ack every replayed batch (even non-presenting batches) so the
	// app's 2-slot SHM backpressure never stalls.
	_ = a.conn.Send(&remote.Ack{Seq: b.Seq})
	for _, id := range res.Disposed {
		v.disposedSurfaces[id] = struct{}{}
		if img := v.orphanedScreens[id]; img != nil {
			img.Deallocate()
			delete(v.orphanedScreens, id)
		}
	}
	if len(res.Presents) > 0 {
		v.notePresented(a)
		// Selective redraw: request a host frame only for bound windows of a
		// that presented and are not already being composed right now.
		for _, p := range res.Presents {
			if vw := v.wins[p.SurfaceID]; vw != nil && vw.owner == a && vw.win != nil && vw.win != composing {
				vw.win.RequestFrame()
			}
		}
	}
	return true
}

// targetFor returns the unmanaged screen target image for surfaceID at w×h,
// using the bound window's screen (when owned by a) or an orphaned screen
// image for a window that closed while this batch was in flight.
func (v *session) targetFor(a *app, surfaceID uint32, w, h int) *ggfx.Image {
	if w <= 0 || h <= 0 {
		return nil
	}
	if vw := v.wins[surfaceID]; vw != nil && vw.owner == a {
		if vw.screen == nil || vw.screen.Bounds().Size() != image.Pt(w, h) {
			if vw.screen != nil {
				vw.screen.Deallocate()
			}
			vw.screen = ggfx.NewImageWithOptions(image.Rect(0, 0, w, h), &ggfx.NewImageOptions{Unmanaged: true})
		}
		vw.screenOwner = a
		return vw.screen
	}
	img := v.orphanedScreens[surfaceID]
	if img == nil || img.Bounds().Size() != image.Pt(w, h) {
		if img != nil {
			img.Deallocate()
		}
		img = ggfx.NewImageWithOptions(image.Rect(0, 0, w, h), &ggfx.NewImageOptions{Unmanaged: true})
		v.orphanedScreens[surfaceID] = img
	}
	return img
}

// allocReadBuffers allocates RGBA8 pixel buffers for regions while rejecting
// integer overflow and aggregate payloads that exceed maxBytes.
func allocReadBuffers(regions []image.Rectangle, maxBytes int64) ([][]byte, error) {
	if maxBytes < 0 {
		return nil, errors.New("pixel read exceeds frame limit")
	}
	var total int64
	sizes := make([]int, len(regions))
	for k, rect := range regions {
		// Reserve 4 bytes per region for the remote.Pixels slice length prefix.
		if 4 > maxBytes-total {
			return nil, errors.New("pixel read exceeds frame limit")
		}
		total += 4
		w := max(int64(rect.Max.X)-int64(rect.Min.X), 0)
		h := max(int64(rect.Max.Y)-int64(rect.Min.Y), 0)
		if w == 0 || h == 0 {
			continue
		}
		rem := maxBytes - total
		if h > (rem/4)/w {
			return nil, fmt.Errorf("pixel read region %v exceeds frame limit", rect)
		}
		sz := 4 * w * h
		total += sz
		sizes[k] = int(sz)
	}
	dsts := make([][]byte, len(regions))
	for k, sz := range sizes {
		if sz > 0 {
			dsts[k] = make([]byte, sz)
		}
	}
	return dsts, nil
}

// replayRead answers a batch's read of an image's pixels.
func (v *session) replayRead(a *app, r *ggfxremote.Replayer, batch []byte, targets map[uint32]*ggfx.Image, b *remote.Batch) bool {
	dsts, err := allocReadBuffers(b.Read.Regions, remote.MaxFrameSize-64)
	if err != nil {
		log.Printf("app %d's batch %d: %v; dropping the app", a.pid, b.Seq, err)
		_ = a.conn.Close()
		return false
	}
	reply := &remote.Pixels{Seq: b.Seq, Pixels: dsts}
	if err := r.ReadPixelsMulti(batch, targets, b.Read.Image, b.Read.Regions, dsts); err != nil {
		reply.Err = err.Error()
	}
	_ = a.conn.Send(reply)
	return true
}

// notePresented records the app's first presented frame, clears any transient
// overlay, emits evFirstFrame, and tightens the reusable-window reaper timer
// to the short post-first-frame grace period.
func (v *session) notePresented(a *app) {
	if a.shown {
		return
	}
	a.shown = true
	v.mu.Lock()
	active := v.cur == a
	if active {
		v.ov = overlay{}
		v.ovSerial++
		if len(v.reusable) > 0 {
			v.armReapLocked(a, reapGraceDelay)
		} else {
			v.stopReapTimerLocked()
		}
	}
	v.mu.Unlock()
	if active && v.mainWin != nil && v.mainWin.win != nil {
		v.mainWin.win.RequestFrame()
	}
	v.events.send(event{Type: evFirstFrame, PID: a.pid})
}

// compose draws vw's last frame (and the viewer overlay on mainWin) to dst.
func (v *session) compose(vw *viewerWindow, dst *ggfx.Image) {
	db := dst.Bounds()
	if vw.screen == nil {
		dst.Fill(background)
	} else if sb := vw.screen.Bounds(); sb.Size() == db.Size() {
		dst.DrawImage(vw.screen, &ggfx.DrawImageOptions{Blend: ggfx.BlendCopy})
	} else {
		// The app has not caught up with a resize: letterbox its last frame.
		dst.Fill(background)
		s := min(float64(db.Dx())/float64(sb.Dx()), float64(db.Dy())/float64(sb.Dy()))
		op := &ggfx.DrawImageOptions{Filter: ggfx.FilterLinear}
		op.GeoM.Scale(s, s)
		op.GeoM.Translate((float64(db.Dx())-s*float64(sb.Dx()))/2, (float64(db.Dy())-s*float64(sb.Dy()))/2)
		dst.DrawImage(vw.screen, op)
	}
	if vw == v.mainWin {
		v.updateOverlay(vw, db.Dx(), db.Dy())
		if vw.ovImage != nil {
			op := &ggfx.DrawImageOptions{}
			op.GeoM.Translate(float64(vw.ovLayout.rect.Min.X), float64(vw.ovLayout.rect.Min.Y))
			dst.DrawImage(vw.ovImage, op)
		}
	}
}

// updateOverlay draws the overlay again if it or vw's size changed since it
// was drawn.
func (v *session) updateOverlay(vw *viewerWindow, w, h int) {
	v.mu.Lock()
	ov, serial := v.ov, v.ovSerial
	v.mu.Unlock()
	key := [4]float64{float64(serial), float64(w), float64(h), vw.scale}
	if key == vw.ovKey {
		return
	}
	vw.ovKey = key
	img, layout := ov.render(w, h, vw.scale)
	v.mu.Lock()
	if v.ovSerial == serial {
		v.ov.scroll = ov.scroll
	}
	v.mu.Unlock()
	vw.ovLayout = layout
	if img == nil {
		if vw.ovImage != nil {
			vw.ovImage.Deallocate()
			vw.ovImage = nil
		}
		return
	}
	if vw.ovImage == nil || vw.ovImage.Bounds().Size() != img.Rect.Size() {
		if vw.ovImage != nil {
			vw.ovImage.Deallocate()
		}
		vw.ovImage = ggfx.NewImage(img.Rect.Dx(), img.Rect.Dy())
	}
	vw.ovImage.WritePixels(img.Pix)
}

// scrollOverlay scrolls the overlay's output when the pointer is over it on
// mainWin, and reports whether it did.
func (v *session) scrollOverlay(vw *viewerWindow, ev ggwd.ScrollEvent) bool {
	if vw != v.mainWin {
		return false
	}
	l := vw.ovLayout
	p := image.Pt(int(vw.mouse[0]*vw.scale), int(vw.mouse[1]*vw.scale))
	if !l.scrollable() || !p.In(l.rect) || l.lineHeight == 0 {
		return false
	}
	vw.scrolled -= ev.Y * ev.Line * vw.scale / float64(l.lineHeight)
	n := int(vw.scrolled)
	if n != 0 {
		vw.scrolled -= float64(n)
		v.mu.Lock()
		v.ov.scroll = max(v.ov.scroll+n, 0)
		v.ovSerial++
		v.mu.Unlock()
		if vw.win != nil {
			vw.win.RequestFrame()
		}
	}
	return true
}

// dump writes what the targeted window shows to a PNG at d.path.
func (v *session) dump(d dumpReq) error {
	vw := v.resolveWindow(d.windowID)
	if vw == nil {
		return fmt.Errorf("no window %d to dump", d.windowID)
	}
	size := vw.pixels
	if size.X <= 0 || size.Y <= 0 {
		if vw.screen == nil {
			return errors.New("the window has no size yet")
		}
		size = vw.screen.Bounds().Size()
	}
	img := ggfx.NewImage(size.X, size.Y)
	defer img.Deallocate()
	v.compose(vw, img)
	rgba := image.NewRGBA(image.Rectangle{Max: size})
	img.ReadPixels(rgba.Pix)
	f, err := os.Create(d.path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, rgba); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}
