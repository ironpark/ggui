package ggui

import (
	"github.com/ironpark/ggui/internal/bridge"
	"image"
	"image/color"
	"math"
	"sync"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui/internal/render"
	"github.com/ironpark/ggui/internal/xutil"
)

// Blur paints a subtree blurred by a Gaussian of sigma logical pixels, as
// Flutter's ImageFiltered does: paint draws into a Layer covering r and as
// far beyond it as the blur spreads, which is blurred and composited onto
// c. Hit regions and semantics are where paint put them. A zero sigma is
// paint with no layer.
//
// The blur runs in two passes, one along each axis. A wide one is worked
// on a copy made smaller first and scaled back up, so its cost does not
// grow with sigma.
func (c *Canvas) Blur(r Rect, sigma float64, paint func(dst *Canvas)) {
	if c == nil || c.Image == nil || !(sigma > 0) || math.IsInf(sigma, 0) {
		paint(c)
		return
	}
	reach := 3 * sigma
	// What paint draws is smeared as far as reach past it.
	c.drew(r, reach)
	c.noteRead(r, sigma, true)
	area := c.physical(r.Grow(reach)).Intersect(c.root().Image.Bounds())
	if area.Empty() || !area.Overlaps(c.Image.Bounds()) {
		paint(c.into(nil))
		return
	}
	c.layer(area, clearExact, paint, func(img *ggfx.Image) {
		c.blurImage(img, c.px(sigma), false)
		op := &ggfx.DrawImageOptions{}
		op.GeoM.Translate(float64(img.Bounds().Min.X), float64(img.Bounds().Min.Y))
		c.Image.DrawImage(img, op)
	})
}

// BackdropBlur blurs what has been painted under r so far by a Gaussian of
// sigma logical pixels, with corners rounded by radius: frosted glass behind
// a panel painted next. It reads the image c draws into, so inside a Layer
// it blurs only what that layer holds. Pixels beyond the edge of what can be
// read repeat its edge, so the backdrop does not darken there. A window
// reads its screen where the graphics driver can (Metal); elsewhere the
// first frame a window paints one in goes without it, and the window paints
// into a backbuffer while they last.
func (c *Canvas) BackdropBlur(r Rect, radius, sigma float64) {
	c.BackdropBlurRounded(r, AllCorners(radius), sigma)
}

// BackdropBlurRounded is BackdropBlur with a radius for each corner.
func (c *Canvas) BackdropBlurRounded(r Rect, k Corners, sigma float64) {
	if c == nil || !(sigma > 0) || math.IsInf(sigma, 0) {
		return
	}
	c.noteCover(r, nil)
	f := c.fs()
	if f.presenting {
		f.blursUnder = true
	}
	f.blurred = f.blurred.Cover(c.toWindow(r.Grow(3 * sigma)))
	if c.Image == nil {
		return
	}
	if c.window {
		// A screen that cannot be read has the window paint into a
		// backbuffer from the next frame on, and this one goes without;
		// one that can needs none (see presentBackdrop).
		c.fs().backdrop = true
	}
	c.drew(r, 0)
	c.noteRead(r, sigma, false)
	if !c.readable() {
		return
	}
	bounds := c.Image.Bounds()
	target := c.physical(r).Intersect(bounds)
	area := c.physical(r.Grow(3 * sigma)).Intersect(bounds)
	if target.Empty() || area.Empty() {
		return
	}
	c.scratch(area, clearNone, func(backdrop *ggfx.Image) {
		op := &ggfx.DrawImageOptions{Blend: ggfx.BlendCopy}
		op.GeoM.Translate(float64(area.Min.X), float64(area.Min.Y))
		srcPart := c.Image
		if srcPart.Bounds() != area {
			sub := c.Image.RecyclableSubImage(area)
			defer sub.Recycle()
			srcPart = sub
		}
		backdrop.DrawImage(srcPart, op)
		c.blurImage(backdrop, c.px(sigma), true)
		part := backdrop
		if part.Bounds() != target {
			sub := backdrop.RecyclableSubImage(target)
			defer sub.Recycle()
			part = sub
		}
		if !k.IsZero() {
			c.maskRounded(part, r, k, 0)
			return
		}
		op = &ggfx.DrawImageOptions{}
		op.GeoM.Translate(float64(target.Min.X), float64(target.Min.Y))
		c.Image.DrawImage(part, op)
	})
}

// blurImage blurs src in place by sigma Image pixels, its passes taking
// turns with one scratch image. clampEdge repeats src's edge beyond it
// rather than reading transparency there.
func (c *Canvas) blurImage(src *ggfx.Image, sigma float64, clampEdge bool) {
	area := src.Bounds()
	if area.Empty() {
		return
	}
	k := render.BlurFactor(sigma)
	if k == 1 {
		c.scratch(area, clearNone, func(across *ggfx.Image) {
			render.BlurPass(across, src, sigma, true, clampEdge)
			render.BlurPass(src, across, sigma, false, clampEdge)
		})
		return
	}
	// src is read once, to shrink it, so its corner holds the first pass.
	// Use exact ratios between small and area so non-divisible dimensions do
	// not leave unfilled fringe pixels in shrunk or shift on upscale.
	small := render.Shrunk(area, k)
	sx := float64(small.Dx()) / float64(area.Dx())
	sy := float64(small.Dy()) / float64(area.Dy())
	across := src
	if small != area {
		sub := src.RecyclableSubImage(small)
		defer sub.Recycle()
		across = sub
	}
	c.scratch(small, clearNone, func(shrunk *ggfx.Image) {
		op := &ggfx.DrawImageOptions{Filter: ggfx.FilterLinear, Blend: ggfx.BlendCopy}
		op.GeoM.Scale(sx, sy)
		op.GeoM.Translate(float64(area.Min.X), float64(area.Min.Y))
		shrunk.DrawImage(src, op)
		render.BlurPass(across, shrunk, sigma*sx, true, clampEdge)
		render.BlurPass(shrunk, across, sigma*sy, false, clampEdge)
		render.Enlarge(src, shrunk)
	})
}

// ShadowStyle describes an outer, rounded-rectangle shadow in logical pixels.
// Blur is the feather distance on either side of the edge, not Gaussian sigma.
// Positive Spread grows the silhouette and the radius of its rounded corners;
// negative Spread shrinks them, and a square corner stays square. Nil Color
// disables the shadow. Shadows do not change layout or pointer hit regions.
type ShadowStyle struct {
	Offset       Point
	Blur, Spread float64
	Color        color.Color
}

// shadowGeometry is the silhouette s casts behind r rounded as k says, in
// c's pixels, and false when it is not one or c shows none of it.
func (c *Canvas) shadowGeometry(r Rect, k Corners, s ShadowStyle) (render.Field, bool) {
	for _, v := range [...]float64{r.Origin.X, r.Origin.Y, r.Size.W, r.Size.H, k.TopLeft, k.TopRight, k.BottomRight, k.BottomLeft, s.Offset.X, s.Offset.Y, s.Blur, s.Spread, c.Scale()} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return render.Field{}, false
		}
	}
	if r.Size.W <= 0 || r.Size.H <= 0 {
		return render.Field{}, false
	}
	w, h := r.Size.W+2*s.Spread, r.Size.H+2*s.Spread
	if w <= 0 || h <= 0 {
		return render.Field{}, false
	}
	scale := c.Scale()
	center := r.Origin.Add(s.Offset).Add(Pt(r.Size.W/2, r.Size.H/2))
	f := render.Field{
		Centre: Pt(c.px(center.X), c.px(center.Y)),
		Axis:   Pt(1, 0),
		Half:   Sz(w*scale/2, h*scale/2),
		// A corner never exceeds half the rect and grows with the spread;
		// drawn, it never exceeds half the silhouette either.
		Corners: c.rounding(k).Fit(Sz(r.Size.W*scale/2, r.Size.H*scale/2)).Grown(s.Spread * scale),
		Feather: max(max(s.Blur, 0)*scale, render.Feather),
	}
	// An offscreen shadow, however large, is no quad at all.
	if _, _, _, _, ok := f.Extent(c.Image.Bounds()); !ok {
		return render.Field{}, false
	}
	return f, true
}

// Shadow draws a soft rounded-rectangle silhouette behind a surface. Paint the
// surface afterward. It is drawn by the shader that fills the surface, in the
// draw call of the shapes around it, with no intermediate images or CPU
// rasterization. This distance-field feather approximates UI shadows; it is
// not an image blur. Parent clipping is respected.
func (c *Canvas) Shadow(r Rect, radius float64, s ShadowStyle) {
	c.ShadowRounded(r, AllCorners(radius), s)
}

// ShadowRounded is Shadow with a radius for each corner.
func (c *Canvas) ShadowRounded(r Rect, k Corners, s ShadowStyle) {
	if c == nil || c.Image == nil || s.Color == nil {
		return
	}
	if _, _, _, alpha := s.Color.RGBA(); alpha == 0 {
		return
	}
	// Seen or not, the shadow is where the widget painting draws, as far
	// past r as it spreads and blurs.
	c.drew(Rct(r.Origin.Add(s.Offset), r.Size), max(s.Spread, 0)+max(s.Blur, 0)+1)
	f, ok := c.shadowGeometry(r, k, s)
	if !ok {
		return
	}
	render.Shade(c.Image, f, s.Color)
}

// FadeEdges paints paint into a layer over r and draws it with its ends
// along an axis faded out: the first lead logical pixels from clear to
// opaque, and the last trail from opaque to clear, across x when
// horizontal and across y otherwise. What is under r shows through the
// faded ends, as it would through the content's own transparency. What
// paint draws outside r is not shown.
func (c *Canvas) FadeEdges(r Rect, horizontal bool, lead, trail float64, paint func(dst *Canvas)) {
	if !(lead > 0) {
		lead = 0
	}
	if !(trail > 0) {
		trail = 0
	}
	if lead == 0 && trail == 0 || c == nil || c.Image == nil || c.Image.Bounds().Empty() {
		paint(c)
		return
	}
	// The layer is r's, as a Blur's is: what paint draws past r would show
	// unfaded beyond the faded ends. One of all c holds was the whole window
	// for a list that fades out at its foot, 78 MB on a 6K display.
	area := c.physical(r).Intersect(c.Image.Bounds())
	if area.Empty() {
		paint(c.into(nil))
		return
	}
	extent := xutil.Pick(horizontal, r.Size.W, r.Size.H)
	lead = min(lead, extent)
	trail = min(trail, extent)
	// Between its ends the layer shows what was drawn as it was.
	clearRect := area
	if horizontal {
		clearRect.Min.X = max(clearRect.Min.X, int(math.Ceil(c.px(r.Origin.X+lead))))
		clearRect.Max.X = min(clearRect.Max.X, int(math.Floor(c.px(r.Origin.X+r.Size.W-trail))))
	} else {
		clearRect.Min.Y = max(clearRect.Min.Y, int(math.Ceil(c.px(r.Origin.Y+lead))))
		clearRect.Max.Y = min(clearRect.Max.Y, int(math.Floor(c.px(r.Origin.Y+r.Size.H-trail))))
	}
	if clearRect.Empty() {
		clearRect = image.Rectangle{}
	}
	c.layer(area, clearExact, func(dst *Canvas) {
		if dst.window || dst.Image == nil {
			paint(dst)
			return
		}
		// A layer within a layer reaches the window only where both do, and
		// fades as both do, which no one clip's fade is.
		if c.window {
			dst.clear = clearRect
			if c.fs().offloadEnabled {
				dst.fade = &fadeClip{rect: c.physical(r), horizontal: horizontal,
					lead:  float32(c.px(lead)),
					trail: float32(c.px(trail))}
			}
		} else {
			dst.clear = clearRect.Intersect(c.clear)
		}
		paint(dst)
	}, func(img *ggfx.Image) {
		ramp, zero := fadeRampImages()
		startPx := c.px(xutil.Pick(horizontal, r.Origin.X, r.Origin.Y))
		stopPx := c.px(xutil.Pick(horizontal, r.Origin.X+r.Size.W, r.Origin.Y+r.Size.H))
		if lead > 0 {
			fadeEdgeEnd(img, ramp, zero, area, horizontal, startPx, c.px(lead), false)
		}
		if trail > 0 {
			fadeEdgeEnd(img, ramp, zero, area, horizontal, stopPx, c.px(trail), true)
		}
		op := &ggfx.DrawImageOptions{}
		op.GeoM.Translate(float64(img.Bounds().Min.X), float64(img.Bounds().Min.Y))
		c.Image.DrawImage(img, op)
	})
}

// fadeEdgeClearStrip returns the subpixel fringe rectangle between area's
// integer edge and the faded edge fromPx that lies outside the ramp quad, or
// ok=false when fromPx is already aligned with or outside area's edge.
func fadeEdgeClearStrip(area image.Rectangle, horizontal bool, fromPx float64, flip bool) (x, y, w, h float64, ok bool) {
	if horizontal {
		across := float64(area.Dy())
		if !flip && float64(area.Min.X) < fromPx {
			return float64(area.Min.X), float64(area.Min.Y), fromPx - float64(area.Min.X), across, true
		}
		if flip && fromPx < float64(area.Max.X) {
			return fromPx, float64(area.Min.Y), float64(area.Max.X) - fromPx, across, true
		}
		return 0, 0, 0, 0, false
	}
	across := float64(area.Dx())
	if !flip && float64(area.Min.Y) < fromPx {
		return float64(area.Min.X), float64(area.Min.Y), across, fromPx - float64(area.Min.Y), true
	}
	if flip && fromPx < float64(area.Max.Y) {
		return float64(area.Min.X), fromPx, across, float64(area.Max.Y) - fromPx, true
	}
	return 0, 0, 0, 0, false
}

// fadeEdgeEnd masks one end of img with ramp, spanning the full cross-axis of
// area and clearing any subpixel fringe between area's integer edge and fromPx
// so fractional boundaries never leave a 1px unfaded strip.
func fadeEdgeEnd(img, ramp, zero *ggfx.Image, area image.Rectangle, horizontal bool, fromPx, lengthPx float64, flip bool) {
	if !(lengthPx > 0) {
		return
	}
	along := lengthPx / fadeRampLength
	if flip {
		along = -along
	}
	var op ggfx.DrawImageOptions
	op.Blend = ggfx.BlendDestinationIn
	op.Filter = ggfx.FilterLinear
	if horizontal {
		across := float64(area.Dy())
		op.GeoM.Scale(along, across)
		op.GeoM.Translate(fromPx, float64(area.Min.Y))
		img.DrawImage(ramp, &op)
	} else {
		across := float64(area.Dx())
		// Exact 90-degree clockwise rotation: ramp x runs down y from fromPx,
		// ramp y runs left across x from area.Max.X to area.Min.X.
		op.GeoM.SetElement(0, 0, 0)
		op.GeoM.SetElement(0, 1, -across)
		op.GeoM.SetElement(0, 2, float64(area.Max.X))
		op.GeoM.SetElement(1, 0, along)
		op.GeoM.SetElement(1, 1, 0)
		op.GeoM.SetElement(1, 2, fromPx)
		img.DrawImage(ramp, &op)
	}
	if cx, cy, cw, ch, ok := fadeEdgeClearStrip(area, horizontal, fromPx, flip); ok {
		var clearOp ggfx.DrawImageOptions
		clearOp.Blend = ggfx.BlendDestinationIn
		clearOp.GeoM.Scale(cw, ch)
		clearOp.GeoM.Translate(cx, cy)
		img.DrawImage(zero, &clearOp)
	}
}

const fadeRampLength = 64

// fadeRampImages returns the smoothstep alpha ramp FadeEdges masks with and a
// 1x1 transparent sub-image from the same texture for clearing subpixel fringes.
// The ramp sits inside a larger image whose texels around it repeat its edges so
// linear filtering blends with itself at its ends and sides.
var fadeRampImages = sync.OnceValues(func() (ramp, zero *ggfx.Image) {
	const w, h = fadeRampLength + 2, 3
	src := image.NewAlpha(image.Rect(0, 0, w, h))
	for x := range w {
		t := xutil.Clamp(float64(x-1)/(fadeRampLength-1), 0, 1)
		a := uint8(math.Round(t * t * (3 - 2*t) * 255))
		for y := range h {
			src.Pix[y*src.Stride+x] = a
		}
	}
	full := ggfx.NewImageFromImageWithOptions(src, &ggfx.NewImageFromImageOptions{Format: ggfx.PixelFormatAlpha})
	return full.SubImage(image.Rect(1, 1, 1+fadeRampLength, 2)).(*ggfx.Image),
		full.SubImage(image.Rect(0, 1, 1, 2)).(*ggfx.Image)
})

func fadeRamp() *ggfx.Image {
	ramp, _ := fadeRampImages()
	return ramp
}

// Transform paints through m: what paint draws is moved by m, and so is the
// input its hit regions receive. A pointer is matched through the inverse
// of m, and the handler is told where it landed in the coordinates it
// painted in, so a slider turned on its side still reads its own x. The
// semantics nodes paint registers are reported at the window Rect holding
// them.
//
// paint draws into a Layer the size of the window, untransformed, which is
// then composited through m; what lies outside the window before m moves
// it is not drawn. A transform with no inverse, such as a zero scale,
// draws nothing and takes no input.
func (c *Canvas) Transform(m Affine, paint func(dst *Canvas)) {
	c.transform(Rect{}, false, m, paint)
}

// TransformBounds is Transform when paint draws only within bounds (in c's
// logical coordinates before m moves it): the offscreen layer is sized to
// bounds rather than the whole window, analogous to LayerOptions.Bounds.
// Nothing painted outside bounds shows.
func (c *Canvas) TransformBounds(bounds Rect, m Affine, paint func(dst *Canvas)) {
	c.transform(bounds, true, m, paint)
}

func (c *Canvas) transform(bounds Rect, bounded bool, m Affine, paint func(dst *Canvas)) {
	if c == nil {
		paint(nil)
		return
	}
	if m.IsIdentity() {
		paint(c)
		return
	}
	inverse, ok := m.Invert()
	if !ok {
		// Nothing to see and nowhere to point, but the subtree still
		// paints, so what it retains survives a scale passing zero. The
		// space it paints in takes no point, and an overlay scheduled in
		// it goes through m too, and so shows nothing either.
		paint(c.into(nil).Inert().enter(m, Affine{}, func(Point) bool { return false }))
		return
	}
	area, visible := c.transformAreaBounds(m, inverse, bounds, bounded)
	if !visible {
		// Nothing of the layer would land on c, but the subtree still
		// registers its input and semantics, which the clip then trims.
		paint(c.into(nil).enter(m, inverse, nil))
		return
	}
	c.layer(area, clearPad1px, func(layer *Canvas) { paint(layer.enter(m, inverse, nil)) }, func(img *ggfx.Image) {
		op := &ggfx.DrawImageOptions{Filter: ggfx.FilterLinear}
		op.GeoM.Translate(float64(img.Bounds().Min.X), float64(img.Bounds().Min.Y))
		op.GeoM.Concat(affineGeoM(m, c.Scale()))
		c.Image.DrawImage(img, op)
	})
}

// transformArea returns the part of a layer that m, the inverse of which is
// given, takes onto what c can show, with a pixel to spare for filtering,
// and false when none of it shows now. Only that part is cleared, painted
// and composited.
//
// Outside a Transform, the part is the one the layout's clips give, not
// the region a frame painted in part clips c to: ggfx snaps a quad's
// corners to a third of a pixel (adjustDestinationPixel), so a turned or
// scaled layer of another size lands a fraction of a pixel apart, and the
// region would show it moved from what lies around it. The region's clip
// cuts the composite all the same.
func (c *Canvas) transformArea(inverse Affine) (image.Rectangle, bool) {
	return c.transformAreaBounds(Affine{}, inverse, Rect{}, false)
}

func (c *Canvas) transformAreaBounds(m, inverse Affine, bounds Rect, bounded bool) (image.Rectangle, bool) {
	if bounded && bounds.Empty() {
		return image.Rectangle{}, false
	}
	window := Rct(Point{}, c.Size())
	shown := window
	if c.clipped {
		shown = c.clip
	}
	if c.Image != nil {
		b := c.Image.Bounds()
		shown = shown.Intersect(Rct(Pt(c.dp(float64(b.Min.X)), c.dp(float64(b.Min.Y))), Sz(c.dp(float64(b.Dx())), c.dp(float64(b.Dy())))))
	}
	if shown.Empty() {
		return image.Rectangle{}, false
	}
	if bounded && !shown.Overlaps(m.Bounds(bounds).Grow(c.dp(2))) {
		return image.Rectangle{}, false
	}
	dest := shown
	if c.space == nil || c.space.affine().IsIdentity() {
		dest = window
		if lc, ok := c.enclosingLayoutClip(); ok {
			dest = dest.Intersect(lc)
		}
	}
	area := c.physical(inverse.Bounds(dest).Grow(c.dp(2)))
	if bounded {
		area = area.Intersect(c.physical(bounds))
	}
	if c.root().Image != nil {
		// A contained frame's root image covers only the destination
		// damage. The source can lie outside it before the transform.
		area = area.Intersect(c.physical(window))
	}
	return area, !area.Empty()
}

// affineGeoM returns m as a ggfx transform on Image pixels, at scale
// pixels to a logical one.
func affineGeoM(m Affine, scale float64) ggfx.GeoM {
	a, b, c, d, tx, ty := m.Matrix()
	var g ggfx.GeoM
	g.SetElement(0, 0, a)
	g.SetElement(0, 1, c)
	g.SetElement(0, 2, tx*scale)
	g.SetElement(1, 0, b)
	g.SetElement(1, 1, d)
	g.SetElement(1, 2, ty*scale)
	return g
}

// paintSpace is the coordinate space a Canvas paints in when it is not the
// window's: inside a Transform, whose child paints untransformed, or inside
// a shape clip, which hit-tests against a shape rather than a Rect. A hit
// region keeps the space it was registered in, so input finds it through the
// transform and is told where it landed in the child's own coordinates.
// A nil space is the window's.
type paintSpace struct {
	parent *paintSpace
	// toParent takes this space's points to the parent's, and toLocal back.
	toParent, toLocal Affine
	// outer is the parent's clip where the space began, in the parent's
	// coordinates, when clipped is set. A transformed space starts
	// unclipped, so the clip it was painted under is kept here.
	outer   Rect
	clipped bool
	// outerLayout is the parent's real layout clip (excluding paintDamage's
	// transient damage clip) saved when entering a transformed space.
	outerLayout    Rect
	hasOuterLayout bool
	// inside reports whether a point in this space is within the shape a
	// ClipPath or ClipOval clips to; nil takes every point.
	inside func(Point) bool
}

// local returns where the window point p is in s, ignoring clips.
func (s *paintSpace) local(p Point) Point {
	if s == nil {
		return p
	}
	return s.toLocal.Apply(s.parent.local(p))
}

// localBounds returns the bounds in s of the window Rect r, ignoring clips.
func (s *paintSpace) localBounds(r Rect) Rect {
	if s == nil {
		return r
	}
	return s.toLocal.Bounds(s.parent.localBounds(r))
}

// reach returns where the window point p is in s, and false when a clip or
// a shape between the window and s hides it.
func (s *paintSpace) reach(p Point) (Point, bool) {
	if s == nil {
		return p, true
	}
	q, ok := s.parent.reach(p)
	if !ok || s.clipped && !s.outer.Contains(q) {
		return q, false
	}
	q = s.toLocal.Apply(q)
	if s.inside != nil && !s.inside(q) {
		return q, false
	}
	return q, true
}

// affine returns the transform from s's coordinates to the window's,
// leaving out the clips and shapes on the way.
func (s *paintSpace) affine() Affine {
	var m Affine
	for ; s != nil; s = s.parent {
		m = m.Then(s.toParent)
	}
	return m
}

// window returns the window Rect that holds r in s, cut to the clips
// between; full skips the cuts.
func (s *paintSpace) window(r Rect, full bool) Rect {
	for ; s != nil; s = s.parent {
		r = s.toParent.Bounds(r)
		if s.clipped && !full {
			r = r.Intersect(s.outer)
		}
	}
	return r
}

// layoutWindow returns the window Rect that holds r in s, cut only to real
// layout clips saved on enclosing transformed spaces.
func (s *paintSpace) layoutWindow(r Rect) Rect {
	for ; s != nil; s = s.parent {
		r = s.toParent.Bounds(r)
		if s.hasOuterLayout {
			r = r.Intersect(s.outerLayout)
		}
	}
	return r
}

// canvasSpace is what package widget reaches through bridge.CanvasSpace:
// c's space, or nil in the window's. A space is entered anew each paint,
// so two widgets painted in one frame compare theirs.
func canvasSpace(c *Canvas) any {
	if c == nil || c.space == nil {
		return nil
	}
	return c.space
}

func init() { bridge.CanvasSpace = canvasSpace }

// toWindow returns the window Rect that holds the Rect r in c's space.
func (c *Canvas) toWindow(r Rect) Rect {
	if c == nil || c.space == nil {
		return r
	}
	return c.space.window(r, true)
}

// enter returns a Canvas like c that paints in a space reached from c's by
// m, in which a point counts only when inside accepts it. A space that moves
// nothing keeps c's clip, which is already in its coordinates; one that
// does starts unclipped and keeps c's clip as its outer bound.
func (c *Canvas) enter(m, inverse Affine, inside func(Point) bool) *Canvas {
	child := c.derive()
	s := &paintSpace{parent: c.space, toParent: m, toLocal: inverse, inside: inside}
	if !m.IsIdentity() {
		s.outer, s.clipped = c.clip, c.clipped
		s.outerLayout, s.hasOuterLayout = c.layoutClip, c.hasLayoutClip
		child.clip, child.clipped = Rect{}, false
		child.layoutClip, child.hasLayoutClip = Rect{}, false
	}
	child.space = s
	return child
}

// placeRegion finishes a region registered in s: rect becomes the window
// Rect that holds it and local keeps it as it was painted. It reports false
// for a region left with no area and no key handler.
func (s *paintSpace) placeRegion(h *hitRegion) bool {
	h.space, h.local, h.origin = s, h.rect, h.full.Origin
	h.full = s.window(h.full, true)
	h.rect = s.window(h.rect, false)
	if h.local.Empty() || h.rect.Empty() {
		if h.key == nil {
			return false
		}
		h.rect, h.reach = Rect{Origin: h.full.Origin}, Rect{}
	}
	if !h.reach.Empty() {
		h.near, h.reach = h.reach, s.window(h.reach, false)
	}
	return true
}

// at returns the window point p in the coordinates r was painted in, which
// is where its handler expects an event.
func (r *hitRegion) at(p Point) Point { return r.space.local(p) }
