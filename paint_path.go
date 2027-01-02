package ggui

import (
	"image"
	"image/color"
	"math"
	"runtime"
	"sync/atomic"

	"github.com/ggstaxx/ggfx"
	"github.com/ggstaxx/ggfx/vector"
	"github.com/ironpark/ggui/internal/framestats"
	"github.com/ironpark/ggui/internal/render"
	"github.com/ironpark/ggui/internal/shape"
	"github.com/ironpark/ggui/internal/xutil"
)

type strokeMaskKey struct {
	scale float64
	width float64
	cap   LineCap
}

// Path is a reusable vector outline in logical pixels. Mutating a path invalidates
// its device-scale cache. Like widgets, paths belong to the UI thread.
type Path struct {
	// gradientMask is the part of maskStore the coverage takes; maskBytes
	// counts maskStore's bytes for the PathMasks gauge, apart from the Path
	// so the cleanup that counts them gone does not keep it alive.
	gradientMask *ggfx.Image
	maskStore    *ggfx.Image
	maskBytes    *atomic.Int64
	gradientKey  gradientKey
	gradientRev  uint64
	// strokeMask caches the rasterized stroke coverage in local (0,0) device
	// pixels for StrokePathAt / StrokePathStyleAt so moving paths translate on
	// the GPU without mutating Path or rebuilding vector.subPaths.
	strokeMask      *ggfx.Image
	strokeMaskStore *ggfx.Image
	strokeMaskBytes *atomic.Int64
	strokeMaskOff   image.Point
	strokeMaskKey   strokeMaskKey
	strokeMaskRev   uint64
	path            vector.Path
	scaled          vector.Path
	local           vector.Path
	scale           float64
	scaledRev       uint64
	// revision counts mutations. Each cache records the revision it was built
	// from, so a new mutator only has to bump this one field to invalidate them
	// all rather than remember a flag per cache.
	revision uint64

	// outline is the path as its points, for Contains and Bounds.
	outline shape.Outline
}

func (p *Path) MoveTo(x, y float64) {
	p.path.MoveTo(float32(x), float32(y))
	p.outline.MoveTo(Pt(x, y))
	p.revision++
}
func (p *Path) LineTo(x, y float64) {
	p.path.LineTo(float32(x), float32(y))
	p.outline.LineTo(Pt(x, y))
	p.revision++
}

// QuadTo appends a quadratic Bezier segment.
func (p *Path) QuadTo(x1, y1, x2, y2 float64) {
	p.path.QuadTo(float32(x1), float32(y1), float32(x2), float32(y2))
	p.outline.QuadTo(Pt(x1, y1), Pt(x2, y2))
	p.revision++
}
func (p *Path) CubicTo(x1, y1, x2, y2, x3, y3 float64) {
	p.path.CubicTo(float32(x1), float32(y1), float32(x2), float32(y2), float32(x3), float32(y3))
	p.outline.CubicTo(Pt(x1, y1), Pt(x2, y2), Pt(x3, y3))
	p.revision++
}

// Arc starts a subpath on the circle about (cx, cy) of radius r, from angle
// start to end in radians, measured from +x and turning clockwise on
// screen as the angle grows. A sweep of 2π or more is the whole circle.
func (p *Path) Arc(cx, cy, r, start, end float64) {
	sweep := max(min(end-start, 2*math.Pi), -2*math.Pi)
	at := func(a float64) (float64, float64) { return cx + r*math.Cos(a), cy + r*math.Sin(a) }
	p.MoveTo(at(start))
	// A cubic per quarter turn or less stays within 0.03% of the circle.
	n := max(1, int(math.Ceil(math.Abs(sweep)/(math.Pi/2)-1e-9)))
	step := sweep / float64(n)
	k := 4.0 / 3 * math.Tan(step/4) * r
	for i := range n {
		a0, a1 := start+step*float64(i), start+step*float64(i+1)
		x0, y0 := at(a0)
		x1, y1 := at(a1)
		p.CubicTo(x0-k*math.Sin(a0), y0+k*math.Cos(a0), x1+k*math.Sin(a1), y1-k*math.Cos(a1), x1, y1)
	}
}

// RoundRect adds r with its corners rounded by radius as a closed subpath,
// running clockwise on screen from where the top-left corner meets the top
// edge. The
// radius is clamped to half the shorter side, so a large one makes a
// pill; zero or less leaves the corners square.
func (p *Path) RoundRect(r Rect, radius float64) {
	x0, y0 := r.Origin.X, r.Origin.Y
	x1, y1 := x0+r.Size.W, y0+r.Size.H
	rad := max(min(radius, r.Size.W/2, r.Size.H/2), 0)
	if rad == 0 {
		p.MoveTo(x0, y0)
		p.LineTo(x1, y0)
		p.LineTo(x1, y1)
		p.LineTo(x0, y1)
		p.Close()
		return
	}
	const k = 0.5522847498307936 // 4/3·(√2−1), a quarter circle's handle
	h := rad * (1 - k)
	p.MoveTo(x0+rad, y0)
	p.LineTo(x1-rad, y0)
	p.CubicTo(x1-h, y0, x1, y0+h, x1, y0+rad)
	p.LineTo(x1, y1-rad)
	p.CubicTo(x1, y1-h, x1-h, y1, x1-rad, y1)
	p.LineTo(x0+rad, y1)
	p.CubicTo(x0+h, y1, x0, y1-h, x0, y1-rad)
	p.LineTo(x0, y0+rad)
	p.CubicTo(x0, y0+h, x0+h, y0, x0+rad, y0)
	p.Close()
}

func (p *Path) Close() { p.path.Close(); p.outline.Close(); p.revision++ }
func (p *Path) Reset() { p.path.Reset(); p.outline.Reset(); p.revision++ }

// Contains reports whether pt is inside the path as FillPath fills it: by
// the nonzero rule, with every subpath closed. Curves are followed to within
// a sixteenth of their length.
func (p *Path) Contains(pt Point) bool {
	if p == nil {
		return false
	}
	return p.outline.Contains(pt)
}

// Bounds returns the smallest Rect holding the path's outline, or the zero
// Rect for an empty path.
func (p *Path) Bounds() Rect {
	if p == nil {
		return Rect{}
	}
	return p.outline.Bounds()
}

// ovalPath is the ellipse inscribed in r, as four cubic arcs.
func ovalPath(r Rect) *Path {
	const k = 0.5522847498307936 // 4/3·(√2−1), a quarter circle's handle
	cx, cy := r.Origin.X+r.Size.W/2, r.Origin.Y+r.Size.H/2
	rx, ry := r.Size.W/2, r.Size.H/2
	p := &Path{}
	p.MoveTo(cx+rx, cy)
	p.CubicTo(cx+rx, cy+k*ry, cx+k*rx, cy+ry, cx, cy+ry)
	p.CubicTo(cx-k*rx, cy+ry, cx-rx, cy+k*ry, cx-rx, cy)
	p.CubicTo(cx-rx, cy-k*ry, cx-k*rx, cy-ry, cx, cy-ry)
	p.CubicTo(cx+k*rx, cy-ry, cx+rx, cy-k*ry, cx+rx, cy)
	p.Close()
	return p
}
func (p *Path) device(scale float64) *vector.Path {
	if scale == 1 {
		return &p.path
	}
	if p.scaledRev != p.revision || p.scale != scale {
		p.scaled.Reset()
		op := &vector.AddPathOptions{}
		op.GeoM.Scale(scale, scale)
		p.scaled.AddPath(&p.path, op)
		p.scale = scale
		p.scaledRev = p.revision
	}
	return &p.scaled
}

func isZeroAlpha(col color.Color) bool {
	switch cc := col.(type) {
	case color.RGBA:
		return cc.A == 0
	case color.NRGBA:
		return cc.A == 0
	default:
		_, _, _, a := col.RGBA()
		return a == 0
	}
}

// FillPath fills a closed outline, honoring the canvas clip and device scale.
func (c *Canvas) FillPath(path *Path, col color.Color) {
	if c == nil || skipPaintColor(col) || path == nil {
		return
	}
	if c.needsCover() {
		c.noteCover(path.Bounds(), col)
	}
	c.drewPath(path, 0)
	if c.Image == nil || c.Image.Bounds().Empty() || path.outline.Empty() {
		return
	}
	if b := path.Bounds(); b.Empty() || !c.overlaps(b, 0) {
		return
	}
	vector.FillPath(c.Image, path.device(c.Scale()), nil, pathOptions(col))
}

// LineCap is how the ends of a stroked line are drawn.
type LineCap int

const (
	// CapButt cuts the line square at its end points, so that lines drawn
	// end to end join up.
	CapButt LineCap = iota
	// CapRound ends the line in a semicircle about each end point: the end
	// of a progress arc, a tick or a hand-drawn stroke.
	CapRound
	// CapSquare cuts the line square half its width past each end point.
	CapSquare
)

// StrokeStyle says how StrokePathStyle draws a line: its logical Width and
// how its ends are capped. Its corners are round.
type StrokeStyle struct {
	Width float64
	Cap   LineCap
}

// A finite logical width can still overflow the vector renderer's float32
// device width. Skip it before recording coverage or building a stroke mask.
func (c *Canvas) validStrokeWidth(w float64) bool {
	if xutil.NonNegFinite(w) <= 0 {
		return false
	}
	px := c.px(w)
	return px > 0 && px <= math.MaxFloat32
}

func strokeCapAndReach(s StrokeStyle) (vector.LineCap, float64) {
	switch s.Cap {
	case CapRound:
		return vector.LineCapRound, s.Width / 2
	case CapSquare:
		// A square end's corners lie further from the line than its sides.
		return vector.LineCapSquare, s.Width / math.Sqrt2
	default:
		return vector.LineCapButt, s.Width / 2
	}
}

// StrokePath strokes an outline with round joins and a logical pixel width,
// its ends cut square where they are.
func (c *Canvas) StrokePath(path *Path, width float64, col color.Color) {
	c.StrokePathStyle(path, StrokeStyle{Width: width}, col)
}

// StrokePathStyle is StrokePath with the line's ends capped as s says.
func (c *Canvas) StrokePathStyle(path *Path, s StrokeStyle, col color.Color) {
	checkPaintColor(col)
	if c == nil || path == nil || !c.validStrokeWidth(s.Width) || col == nil || isZeroAlpha(col) {
		return
	}
	lineCap, reach := strokeCapAndReach(s)
	if !path.outline.Empty() {
		c.noteLoopCover(path.Bounds().Grow(reach), col)
	}
	c.drewPath(path, reach)
	if c.Image == nil || c.Image.Bounds().Empty() || path.outline.Empty() {
		return
	}
	if !c.overlaps(path.Bounds(), reach) {
		return
	}
	vector.StrokePath(c.Image, path.device(c.Scale()), &vector.StrokeOptions{Width: c.Px(s.Width), LineJoin: vector.LineJoinRound, LineCap: lineCap}, pathOptions(col))
}

// StrokePathAt strokes path translated by origin in logical pixels with round
// joins, butt caps, and logical pixel width, without mutating path. Keeping
// path in local (0, 0) coordinates lets a moving shape (such as a scrolled
// dashed border) reuse its rasterized stroke across positions.
func (c *Canvas) StrokePathAt(path *Path, origin Point, width float64, col color.Color) {
	c.StrokePathStyleAt(path, origin, StrokeStyle{Width: width}, col)
}

// StrokePathStyleAt is StrokePathAt with the line's ends capped as s says.
func (c *Canvas) StrokePathStyleAt(path *Path, origin Point, s StrokeStyle, col color.Color) {
	checkPaintColor(col)
	if c == nil || path == nil || !c.validStrokeWidth(s.Width) || col == nil || isZeroAlpha(col) {
		return
	}
	scale := c.Scale()
	if !isFinite(origin.X) || !isFinite(origin.Y) || !isFinite(scale) || !(scale > 0) {
		return
	}
	lineCap, reach := strokeCapAndReach(s)
	if path.outline.Empty() {
		return
	}
	b := path.Bounds()
	shifted := Rct(b.Origin.Add(origin), b.Size)
	c.noteLoopCover(shifted.Grow(reach), col)
	if c.fs().partial {
		c.drew(shifted, reach)
	}
	if c.Image == nil || c.Image.Bounds().Empty() || !c.overlaps(shifted, reach) {
		return
	}
	if mask, off, ok := path.strokeCoverage(scale, s, lineCap, reach); ok {
		tx := c.px(origin.X) + float64(off.X)
		ty := c.px(origin.Y) + float64(off.Y)
		var op ggfx.DrawImageOptions
		op.GeoM.Translate(tx, ty)
		op.ColorScale.ScaleWithColor(col)
		if tx != math.Trunc(tx) || ty != math.Trunc(ty) {
			op.Filter = ggfx.FilterLinear
		}
		c.Image.DrawImage(mask, &op)
		return
	}
	// Fallback for oversized paths that exceed the cached mask limit: translate
	// into the reused path.local buffer without mutating path.
	dev := path.device(scale)
	path.local.Reset()
	addOp := &vector.AddPathOptions{}
	addOp.GeoM.Translate(c.px(origin.X), c.px(origin.Y))
	path.local.AddPath(dev, addOp)
	vector.StrokePath(c.Image, &path.local, &vector.StrokeOptions{
		Width:    c.Px(s.Width),
		LineJoin: vector.LineJoinRound,
		LineCap:  lineCap,
	}, pathOptions(col))
}

// FillPathGradient fills a path with a vertical premultiplied color gradient
// from top to bottom of bounds: FillGradientPath with a LinearGradient at
// π/2. A reusable GPU coverage mask avoids translucent fan-triangulation
// artifacts. The mask is rebuilt only when geometry, bounds or device scale
// changes.
func (c *Canvas) FillPathGradient(path *Path, bounds Rect, top, bottom color.Color) {
	skipTop, skipBottom := skipPaintColor(top), skipPaintColor(bottom)
	if top == nil || bottom == nil || (skipTop && skipBottom) {
		return
	}
	stops := [2]GradientStop{{Offset: 0, Color: top}, {Offset: 1, Color: bottom}}
	c.FillGradientPath(path, bounds, Gradient{kind: gradientLinear, stops: stops[:], angle: math.Pi / 2})
}

// coverage returns the path's coverage mask within bounds on c and where
// its first pixel goes, building it if the path, bounds or scale changed.
func (p *Path) coverage(c *Canvas, bounds Rect) (*ggfx.Image, image.Point, bool) {
	scale := c.Scale()
	device := p.device(scale)
	whole := device.Bounds()
	coverage := whole.Intersect(c.physical(bounds))
	w, h := coverage.Dx(), coverage.Dy()
	if w <= 0 || h <= 0 {
		return nil, image.Point{}, false
	}
	key := gradientKey{bounds: bounds, coverage: coverage, scale: scale}
	if p.gradientRev != p.revision || p.gradientKey != key || p.gradientMask == nil {
		// Where bounds cut the path short on the right or below, the mask
		// is the coverage exactly, so the path is cut there too; else it
		// may run past the coverage, on maskSide's grid, clear beyond it.
		cut := whole.Max.X > coverage.Max.X || whole.Max.Y > coverage.Max.Y
		p.gradientMask = p.maskFor(w, h, cut)
		p.gradientMask.Clear()
		p.local.Reset()
		op := &vector.AddPathOptions{}
		op.GeoM.Translate(-float64(coverage.Min.X), -float64(coverage.Min.Y))
		p.local.AddPath(device, op)
		vector.FillPath(p.gradientMask, &p.local, nil, pathOptions(color.White))
		p.gradientKey = key
		p.gradientRev = p.revision
	}
	return p.gradientMask, coverage.Min, true
}

// strokeCoverage returns the path's cached local-space stroke coverage mask and
// its device-pixel offset, rebuilding only when geometry, scale, width or cap
// changes. Returns false if the stroked path is empty or exceeds the mask limit.
func (p *Path) strokeCoverage(scale float64, s StrokeStyle, lineCap vector.LineCap, reach float64) (*ggfx.Image, image.Point, bool) {
	key := strokeMaskKey{scale: scale, width: s.Width, cap: s.Cap}
	if p.strokeMaskRev == p.revision && p.strokeMaskKey == key {
		return p.strokeMask, p.strokeMaskOff, p.strokeMask != nil
	}
	dev := p.device(scale)
	whole := dev.Bounds()
	pad := int(math.Ceil(reach*scale)) + 2
	padded := whole.Inset(-pad)
	w, h := padded.Dx(), padded.Dy()
	const maxStrokeMaskSide = 2048
	const maxStrokeMaskArea = 1 << 20
	if w <= 0 || h <= 0 || w > maxStrokeMaskSide || h > maxStrokeMaskSide || w*h > maxStrokeMaskArea {
		p.freeStrokeMask()
		p.strokeMaskKey = key
		p.strokeMaskRev = p.revision
		return nil, image.Point{}, false
	}
	mask := p.strokeMaskFor(w, h)
	// Clear the mask plus a 1px border inside strokeMaskStore so linear
	// filtering at fractional translations never samples stale texels.
	sb := p.strokeMaskStore.Bounds()
	clearRect := image.Rect(0, 0, min(w+1, sb.Dx()), min(h+1, sb.Dy()))
	if clearRect == sb {
		p.strokeMaskStore.Clear()
	} else {
		sub := p.strokeMaskStore.RecyclableSubImage(clearRect)
		sub.Clear()
		sub.Recycle()
	}
	p.local.Reset()
	addOp := &vector.AddPathOptions{}
	addOp.GeoM.Translate(-float64(padded.Min.X), -float64(padded.Min.Y))
	p.local.AddPath(dev, addOp)
	vector.StrokePath(mask, &p.local, &vector.StrokeOptions{
		Width:    float32(s.Width * scale),
		LineJoin: vector.LineJoinRound,
		LineCap:  lineCap,
	}, pathOptions(color.White))
	p.strokeMask = mask
	p.strokeMaskOff = padded.Min
	p.strokeMaskKey = key
	p.strokeMaskRev = p.revision
	return mask, padded.Min, true
}

func (p *Path) strokeMaskFor(w, h int) *ggfx.Image {
	if s := p.strokeMaskStore; s != nil {
		if b := s.Bounds(); w > b.Dx() || h > b.Dy() || 4*w*h < b.Dx()*b.Dy() {
			p.freeStrokeMask()
		}
	}
	if p.strokeMaskStore == nil {
		p.strokeMaskStore = render.NewBlankOf(maskSide(w), maskSide(h), maskFormat)
		if p.strokeMaskBytes == nil {
			p.strokeMaskBytes = new(atomic.Int64)
			runtime.AddCleanup(p, func(n *atomic.Int64) {
				framestats.AddTexture(framestats.PathMasks, -n.Swap(0))
			}, p.strokeMaskBytes)
		}
		b := p.strokeMaskStore.Bounds()
		p.strokeMaskBytes.Store(framestats.ImageBytesOf(b.Dx(), b.Dy(), maskFormat))
		framestats.KeptOf(framestats.PathMasks, b, maskFormat)
	}
	if g := p.strokeMask; g != nil && g.Bounds() == image.Rect(0, 0, w, h) {
		return g
	}
	return maskCorner(p.strokeMaskStore, w, h)
}

func (p *Path) freeStrokeMask() {
	if p.strokeMaskStore == nil {
		return
	}
	p.strokeMaskStore.Deallocate()
	p.strokeMaskStore, p.strokeMask = nil, nil
	framestats.AddTexture(framestats.PathMasks, -p.strokeMaskBytes.Swap(0))
}

// maskFormat is the pixel format of a path's gradient mask.
const maskFormat = ggfx.PixelFormatAlpha

// maskFor returns the top-left part of the mask the path keeps for a w×h
// coverage: w×h when exact, else its sides rounded up by maskSide, so that
// a coverage changing size by a little every frame, as an animated one
// does, takes the same part rather than a sub-image of its own each frame.
// The mask is kept while the coverage fits it and takes at least a quarter
// of it; past that a new one is made, its sides rounded up a little so the
// next frame's growth fits too.
func (p *Path) maskFor(w, h int, exact bool) *ggfx.Image {
	if s := p.maskStore; s != nil {
		if b := s.Bounds(); w > b.Dx() || h > b.Dy() || 4*w*h < b.Dx()*b.Dy() {
			p.freeMask()
		}
	}
	if p.maskStore == nil {
		// A large mask is a texture of its own size, as a large image is.
		// It holds white coverage only, so it is alpha-only, a byte a pixel.
		p.maskStore = render.NewBlankOf(maskSide(w), maskSide(h), maskFormat)
		if p.maskBytes == nil {
			// A Path the app drops takes its mask with it: ggfx frees the
			// texture once it is collected, and this counts its bytes gone.
			p.maskBytes = new(atomic.Int64)
			runtime.AddCleanup(p, func(n *atomic.Int64) {
				framestats.AddTexture(framestats.PathMasks, -n.Swap(0))
			}, p.maskBytes)
		}
		b := p.maskStore.Bounds()
		p.maskBytes.Store(framestats.ImageBytesOf(b.Dx(), b.Dy(), maskFormat))
		framestats.KeptOf(framestats.PathMasks, b, maskFormat)
	}
	if !exact {
		w, h = maskSide(w), maskSide(h)
	}
	if g := p.gradientMask; g != nil && g.Bounds() == image.Rect(0, 0, w, h) {
		return g
	}
	return maskCorner(p.maskStore, w, h)
}

// maskCorner is the w×h part of img at its corner, img itself when that is
// all of it.
func maskCorner(img *ggfx.Image, w, h int) *ggfx.Image {
	if b := img.Bounds(); b.Dx() == w && b.Dy() == h {
		return img
	}
	return img.SubImage(image.Rect(0, 0, w, h)).(*ggfx.Image)
}

// maskSide rounds a coverage mask's side up: to 16 pixels for one on the
// atlas, to render.LayerGrid for a texture of its own.
func maskSide(n int) int {
	grid := 16
	if n > render.LargeImage {
		grid = render.LayerGrid
	}
	return (n + grid - 1) &^ (grid - 1)
}

// freeMask frees the path's coverage mask.
func (p *Path) freeMask() {
	if p.maskStore == nil {
		return
	}
	p.maskStore.Deallocate()
	p.maskStore, p.gradientMask = nil, nil
	framestats.AddTexture(framestats.PathMasks, -p.maskBytes.Swap(0))
}

// ClipPath is Clip to the inside of path, antialiased, for a subtree: paint
// draws into a Layer covering the path's bounds, which is composited through
// the path filled as FillPath fills it. Input is clipped to the same shape,
// so a pointer outside the path does not reach what paint registers there.
// A nil path draws nothing.
func (c *Canvas) ClipPath(path *Path, paint func(dst *Canvas)) {
	if path == nil {
		return
	}
	polys := path.outline.Polygons()
	clip := c.Clip(path.Bounds())
	if clip == nil {
		paint(nil)
		return
	}
	shaped := clip.enter(Affine{}, Affine{}, func(p Point) bool { return shape.PolygonsContain(polys, p) })
	if shaped.Image == nil || shaped.Image.Bounds().Empty() {
		paint(shaped)
		return
	}
	// Draw the internal clip mask directly onto the scratch image so it never
	// triggers noteCover, noteStrictDraw, or partial-damage drew tracking.
	shaped.layer(shaped.Image.Bounds(), clearExact, paint, func(img *ggfx.Image) {
		shaped.scratch(img.Bounds(), clearExact, func(m *ggfx.Image) {
			vector.FillPath(m, path.device(shaped.Scale()), nil, pathOptions(color.White))
			op := &ggfx.DrawImageOptions{Blend: ggfx.BlendSourceIn}
			op.GeoM.Translate(float64(img.Bounds().Min.X), float64(img.Bounds().Min.Y))
			m.DrawImage(img, op)
			op = &ggfx.DrawImageOptions{}
			op.GeoM.Translate(float64(m.Bounds().Min.X), float64(m.Bounds().Min.Y))
			shaped.Image.DrawImage(m, op)
		})
	})
}

// ClipOval is ClipPath to the ellipse inscribed in r: a round avatar of
// widgets, or a circular reveal. It composites content through a single
// distance-field mask pass (MaskRoundRect for circles, MaskEllipse for ovals)
// with one offscreen layer and no internal cover/strict-draw side effects.
func (c *Canvas) ClipOval(r Rect, paint func(dst *Canvas)) {
	if r.Empty() {
		return
	}
	centre := r.Center()
	rx, ry := r.Size.W/2, r.Size.H/2
	inside := func(p Point) bool {
		dx, dy := (p.X-centre.X)/rx, (p.Y-centre.Y)/ry
		return dx*dx+dy*dy <= 1
	}
	clip := c.Clip(r)
	if clip == nil {
		paint(nil)
		return
	}
	shaped := clip.enter(Affine{}, Affine{}, inside)
	if shaped.Image == nil || shaped.Image.Bounds().Empty() {
		paint(shaped)
		return
	}
	shaped.layer(shaped.Image.Bounds(), clearExact, paint, func(img *ggfx.Image) {
		scale := shaped.Scale()
		pxCentre := Pt(shaped.px(centre.X), shaped.px(centre.Y))
		pxHalf := Sz(rx*scale, ry*scale)
		if rx == ry {
			render.MaskRoundRect(shaped.Image, img, pxCentre, pxHalf, render.Uniform(rx*scale), 0)
			return
		}
		render.MaskEllipse(shaped.Image, img, pxCentre, pxHalf)
	})
}

// Mask paints content and shows it only where mask painted, and by as much
// as mask is opaque there: content is multiplied by the alpha of what mask
// draws, whatever its colour. It is the way to fill a shape that can be
// drawn but not described: text filled with a gradient or crossed by a
// highlight, a photo showing through a row of glyphs.
//
//	dst.Mask(r, func(m *ggui.Canvas) { m.Paint(title, r) },
//		func(d *ggui.Canvas) { d.FillGradientRect(r, gradient) })
//
// Both paint on a Canvas like c's, clipped to r, each into a Layer covering
// what of r shows. Hit regions and semantics are where either registered
// them, clipped to r as a rectangle. A shape that has a clip of its own,
// ClipRoundRect, ClipOval or ClipPath, is cheaper clipped by that.
func (c *Canvas) Mask(r Rect, mask, content func(dst *Canvas)) {
	clip := c.Clip(r)
	if clip == nil || clip.Image == nil || clip.Image.Bounds().Empty() {
		// Nothing to draw into: what they register is still registered,
		// in the order drawing paints them.
		content(clip)
		mask(clip)
		return
	}
	clip.masked(mask, content)
}

// masked paints content into a layer over all that c shows and draws it
// onto c where mask, painted into a second one, is opaque.
func (c *Canvas) masked(mask, content func(*Canvas)) {
	c.layer(c.Image.Bounds(), clearExact, content, func(img *ggfx.Image) {
		c.scratch(img.Bounds(), clearExact, func(m *ggfx.Image) {
			mask(c.into(m))
			// The mask keeps the layer where it is opaque.
			op := &ggfx.DrawImageOptions{Blend: ggfx.BlendSourceIn}
			op.GeoM.Translate(float64(img.Bounds().Min.X), float64(img.Bounds().Min.Y))
			m.DrawImage(img, op)
			op = &ggfx.DrawImageOptions{}
			op.GeoM.Translate(float64(m.Bounds().Min.X), float64(m.Bounds().Min.Y))
			c.Image.DrawImage(m, op)
		})
	})
}
