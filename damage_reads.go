package ggui

import (
	"image"
	"slices"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui/internal/render"
	"github.com/ironpark/ggui/internal/shape"
)

// A blur shows, at each pixel, what lies around it: a change under a
// BackdropBlur or inside a Blur shows as far away as the blur spreads it,
// and a region painted again up to its middle would have it read what the
// region leaves out. A frame that paints part of the window therefore
// paints all that a blur it reaches reads, or none of it.

// noteRead keeps, in window pixels, the part of the window that a blur of
// sigma over r, painted now, reads for what c shows of it. spreads is set
// for one that draws as far past r as it blurs, a Blur's.
func (c *Canvas) noteRead(r Rect, sigma float64, spreads bool) {
	reach := 3 * sigma
	read := r.Grow(reach)
	if clip, ok := c.enclosingLayoutClip(); ok && c.space == nil {
		drawn := r
		if spreads {
			drawn = read
		}
		if drawn = drawn.Intersect(clip); drawn.Empty() {
			return
		}
		switch {
		case !spreads: // it reads what is drawn, which the clip cuts
			read = read.Intersect(clip)
		case render.BlurFactor(c.px(sigma)) == 1:
			read = read.Intersect(drawn.Grow(reach + c.dp(1)))
		}
		// A Blur worked on a smaller copy depends, by a rounding, on where
		// that copy starts: it reads all of it.
	}
	px := c.physical(c.toWindow(read))
	f := c.fs()
	if !px.Empty() && !slices.Contains(f.reads, px) {
		f.reads = append(f.reads, px)
	}
}

// cuts reports whether r reaches read and leaves some of it out, within
// bounds, the window's pixels.
func cuts(r, read, bounds image.Rectangle) bool {
	read = read.Intersect(bounds)
	return read.Overlaps(r) && !read.In(r)
}

// cutsRead reports whether a frame that painted only r cut what a blur in
// it reads: one that moved or widened as it was painted, past where the
// frame before had it.
func (w *Window) cutsRead(target *ggfx.Image, r image.Rectangle) bool {
	return slices.ContainsFunc(w.canvas.fs().reads, func(read image.Rectangle) bool {
		return cuts(r, read, target.Bounds())
	})
}

// withReads is now, the regions a frame paints in part, grown to hold all
// that each blur of the last frame they reach reads, with motionSlack around
// it for one that moves, and the overlays whose widgets they then paint.
func (w *Window) withReads(now []Rect, window Rect) []Rect {
	reads := w.canvas.fs().reads
	if len(reads) == 0 || len(now) == 0 {
		return now
	}
	return w.expandWithReads(now, window, reads)
}

func (w *Window) expandWithReads(now []Rect, window Rect, reads []image.Rectangle) []Rect {
	bounds := image.Rectangle{Max: w.motionSize}
	var moreBuf [16]Rect
	var pxBuf [mostMotionRegions]image.Rectangle
	pxNow := pxBuf[:0]
	for range len(reads) { // each round holds one more
		pxNow = pxNow[:0]
		for _, r := range now {
			pxNow = append(pxNow, w.canvas.physical(r))
		}
		more := moreBuf[:0]
		for _, read := range reads {
			clamped := read.Intersect(bounds)
			if clamped.Empty() {
				continue
			}
			for _, px := range pxNow {
				if clamped.Overlaps(px) && !clamped.In(px) {
					more = append(more, w.canvas.logicalOf(read).Grow(motionSlack))
					break
				}
			}
		}
		if len(more) == 0 {
			return now
		}
		w.damageMergeBuf = append(w.damageMergeBuf[:0], more...)
		w.damageMergeBuf = append(w.damageMergeBuf, now...)
		w.damageRegionsBuf = shape.MergeRegionsInto(w.damageRegionsBuf, w.damageMergeBuf, window, 0, mostMotionRegions)
		now = w.withOverlays(w.damageRegionsBuf, window)
	}
	return now
}

// holdingReads is r, the pixels a contained frame paints, grown the same way.
func (w *Window) holdingReads(r, bounds image.Rectangle) image.Rectangle {
	reads := w.canvas.fs().reads
	for i := 0; i < len(reads); i++ {
		if cuts(r, reads[i], bounds) {
			r = r.Union(reads[i].Intersect(bounds))
			i = -1 // it may reach one it missed
		}
	}
	return r
}

// forgetReads drops the reads damage holds within bounds: what paints it notes them anew.
func (w *Window) forgetReads(damage []Rect, bounds image.Rectangle) {
	f := w.canvas.fs()
	if len(f.reads) == 0 {
		return
	}
	w.forgetReadsWith(f, damage, bounds)
}

func (w *Window) forgetReadsWith(f *frameState, damage []Rect, bounds image.Rectangle) {
	var pxBuf [mostMotionRegions]image.Rectangle
	pxDamage := pxBuf[:0]
	for _, r := range damage {
		pxDamage = append(pxDamage, w.canvas.physical(r))
	}
	n := 0
	for i, read := range f.reads {
		clamped := read.Intersect(bounds)
		if clamped.Empty() {
			continue
		}
		covered := false
		for _, px := range pxDamage {
			if clamped.In(px) {
				covered = true
				break
			}
		}
		if !covered {
			if n != i {
				f.reads[n] = read
			}
			n++
		}
	}
	f.reads = f.reads[:n]
}

// logicalOf is the Rect that r, in pixels, covers.
func (c *Canvas) logicalOf(r image.Rectangle) Rect {
	return Rct(Pt(c.dp(float64(r.Min.X)), c.dp(float64(r.Min.Y))), Sz(c.dp(float64(r.Dx())), c.dp(float64(r.Dy()))))
}
