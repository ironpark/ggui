package ggui

import (
	"image/color"
	"math"
)

func markLoopCover(f *frameState, win Rect, dm uint64) {
	if f.loopTileMask == 0 {
		for i := f.loopWatchBase; i < len(f.loopWatches); i++ {
			lw := &f.loopWatches[i]
			if lw.armed && !lw.covered {
				lw.tileMask = f.tileMask(lw.rect)
				f.loopTileMask |= lw.tileMask
			}
		}
	}
	if dm&f.loopTileMask == 0 {
		return
	}
	for i := f.loopWatchBase; i < len(f.loopWatches); i++ {
		lw := &f.loopWatches[i]
		if lw.armed && !lw.covered && (lw.tileMask == 0 || dm&lw.tileMask != 0) && win.Overlaps(lw.rect) {
			lw.covered = true
			f.activeLoops--
			if f.activeLoops == 0 {
				f.loopTileMask = 0
				break
			}
		}
	}
}

// NoteLoopCover marks any active compositor-offloaded motion layer whose
// bounds overlap r (in c's logical coordinates) as covered so it falls back
// below subsequent text, lines, or strokes instead of bleeding above them.
// Unlike fill occlusion, it does not subtract from OS pass-through regions of
// native underlays or hide text carets. Passing a zero-alpha col is a no-op;
// a nil col is treated as visible.
func (c *Canvas) NoteLoopCover(r Rect, col color.Color) {
	c.noteLoopCover(r, col)
}

func (c *Canvas) noteLoopCover(r Rect, col color.Color) {
	if c == nil || c.invisible || r.Empty() {
		return
	}
	f := c.fs()
	if f.activeLoops == 0 {
		return
	}
	if col != nil && isZeroAlpha(col) {
		return
	}
	win := c.visibleWindowRect(r)
	if win.Empty() {
		return
	}
	markLoopCover(f, win, f.tileMask(win))
}

// noteLoopCoverStrokeRect marks active motion layers overlapped by the four
// w-thick perimeter strips of r and any rounded corner arcs of k whose radius
// exceeds w, without treating the hollow interior as covering (so a border
// drawn around a spinner does not demote it).
func (c *Canvas) noteLoopCoverStrokeRect(r Rect, k Corners, w float64, col color.Color) {
	if c == nil || c.invisible || r.Empty() || !(w > 0) || c.fs().activeLoops == 0 {
		return
	}
	if col != nil && isZeroAlpha(col) {
		return
	}
	c.noteLoopCover(Rct(r.Origin, Sz(r.Size.W, w)), nil)
	c.noteLoopCover(Rct(Pt(r.Origin.X, r.Origin.Y+r.Size.H-w), Sz(r.Size.W, w)), nil)
	if innerH := r.Size.H - 2*w; innerH > 0 {
		c.noteLoopCover(Rct(Pt(r.Origin.X, r.Origin.Y+w), Sz(w, innerH)), nil)
		c.noteLoopCover(Rct(Pt(r.Origin.X+r.Size.W-w, r.Origin.Y+w), Sz(w, innerH)), nil)
	}
	if k.IsZero() || c.fs().activeLoops == 0 {
		return
	}
	norm := func(v float64) float64 {
		if !(v > 0) || !isFinite(v) {
			return 0
		}
		return v
	}
	tl, tr, br, bl := norm(k.TopLeft), norm(k.TopRight), norm(k.BottomRight), norm(k.BottomLeft)
	scale := 1.0
	if s := tl + tr; s > r.Size.W {
		scale = min(scale, r.Size.W/s)
	}
	if s := bl + br; s > r.Size.W {
		scale = min(scale, r.Size.W/s)
	}
	if s := tl + bl; s > r.Size.H {
		scale = min(scale, r.Size.H/s)
	}
	if s := tr + br; s > r.Size.H {
		scale = min(scale, r.Size.H/s)
	}
	tl, tr, br, bl = tl*scale, tr*scale, br*scale, bl*scale

	x0, y0 := r.Origin.X, r.Origin.Y
	x1, y1 := x0+r.Size.W, y0+r.Size.H
	corners := [4]struct {
		rad    float64
		quad   Rect
		center Point
	}{
		{tl, Rct(Pt(x0, y0), Sz(tl, tl)), Pt(x0+tl, y0+tl)},
		{tr, Rct(Pt(x1-tr, y0), Sz(tr, tr)), Pt(x1-tr, y0+tr)},
		{br, Rct(Pt(x1-br, y1-br), Sz(br, br)), Pt(x1-br, y1-br)},
		{bl, Rct(Pt(x0, y1-bl), Sz(bl, bl)), Pt(x0+bl, y1-bl)},
	}
	for _, corner := range corners {
		if corner.rad > w {
			c.noteLoopCoverCornerArc(corner.quad, corner.center, corner.rad, w)
			if c.fs().activeLoops == 0 {
				return
			}
		}
	}
}

// noteLoopCoverCornerArc marks active motion layers whose intersection with
// corner quadrant quad extends past the inner arc of radius (radius - w)
// centered at center. All ggui CornerShape curves have exponent >= 2, so the
// circular inner arc lies wholly inside the stroke's inner boundary.
func (c *Canvas) noteLoopCoverCornerArc(quad Rect, center Point, radius, w float64) {
	f := c.fs()
	if f.activeLoops == 0 || quad.Empty() {
		return
	}
	win := c.visibleWindowRect(quad)
	if win.Empty() {
		return
	}
	dm := f.tileMask(win)
	if c.space != nil {
		markLoopCover(f, win, dm)
		return
	}
	if f.loopTileMask == 0 {
		for i := f.loopWatchBase; i < len(f.loopWatches); i++ {
			lw := &f.loopWatches[i]
			if lw.armed && !lw.covered {
				lw.tileMask = f.tileMask(lw.rect)
				f.loopTileMask |= lw.tileMask
			}
		}
	}
	if dm&f.loopTileMask == 0 {
		return
	}
	inner := max(0, radius-w)
	innerSq := inner * inner
	for i := f.loopWatchBase; i < len(f.loopWatches); i++ {
		lw := &f.loopWatches[i]
		if !lw.armed || lw.covered || (lw.tileMask != 0 && dm&lw.tileMask == 0) {
			continue
		}
		sub := win.Intersect(lw.rect)
		if sub.Empty() {
			continue
		}
		if innerSq > 0 && rectInsideCircle(sub, center, innerSq) {
			continue
		}
		lw.covered = true
		f.activeLoops--
		if f.activeLoops == 0 {
			f.loopTileMask = 0
			break
		}
	}
}

// noteLoopCoverAnnulus marks active motion layers that overlap the ring of
// outer radius and stroke width w around center, leaving layers wholly inside
// the hollow interior untouched.
func (c *Canvas) noteLoopCoverAnnulus(center Point, radius, w float64, col color.Color) {
	if c == nil || c.invisible || !(radius > 0) || !(w > 0) {
		return
	}
	f := c.fs()
	if f.activeLoops == 0 {
		return
	}
	if col != nil && isZeroAlpha(col) {
		return
	}
	r := Rct(center.Add(Pt(-radius, -radius)), Sz(2*radius, 2*radius))
	win := c.visibleWindowRect(r)
	if win.Empty() {
		return
	}
	dm := f.tileMask(win)
	if c.space != nil {
		markLoopCover(f, win, dm)
		return
	}
	if f.loopTileMask == 0 {
		for i := f.loopWatchBase; i < len(f.loopWatches); i++ {
			lw := &f.loopWatches[i]
			if lw.armed && !lw.covered {
				lw.tileMask = f.tileMask(lw.rect)
				f.loopTileMask |= lw.tileMask
			}
		}
	}
	if dm&f.loopTileMask == 0 {
		return
	}
	inner := max(0, radius-w)
	innerSq := inner * inner
	for i := f.loopWatchBase; i < len(f.loopWatches); i++ {
		lw := &f.loopWatches[i]
		if !lw.armed || lw.covered || (lw.tileMask != 0 && dm&lw.tileMask == 0) || !win.Overlaps(lw.rect) {
			continue
		}
		// If every corner of lw.rect lies strictly inside the inner circle,
		// the stroke ring surrounds the loop without crossing it.
		if innerSq > 0 && rectInsideCircle(lw.rect, center, innerSq) {
			continue
		}
		lw.covered = true
		f.activeLoops--
		if f.activeLoops == 0 {
			f.loopTileMask = 0
			break
		}
	}
}

func rectInsideCircle(r Rect, center Point, radiusSq float64) bool {
	x0, x1 := r.Origin.X-center.X, r.Origin.X+r.Size.W-center.X
	y0, y1 := r.Origin.Y-center.Y, r.Origin.Y+r.Size.H-center.Y
	dx := max(math.Abs(x0), math.Abs(x1))
	dy := max(math.Abs(y0), math.Abs(y1))
	return dx*dx+dy*dy < radiusSq
}
