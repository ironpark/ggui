package ggui

import (
	"image"
	"image/color"
	"iter"
	"math"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/ggstaxx/ggfx"
	"github.com/ggstaxx/ggfx/vector"
	"github.com/ironpark/ggui/internal/fontsys"
	"github.com/ironpark/ggui/internal/framestats"
	"github.com/ironpark/ggui/internal/grapheme"
	"github.com/ironpark/ggui/internal/render"
	"github.com/ironpark/ggui/internal/textlayout"
	"github.com/ironpark/ggui/internal/third_party/text"
	"github.com/ironpark/ggui/internal/xutil"
)

// Drawing on a Canvas. The rectangles, circles and lines a widget draws
// most go first: a rectangle as one batched image, the rest as signed
// distance fields the render package shades. Paths, gradients, clips to a
// shape and layers follow. Each culls what lands outside the image, while
// noting where it would have drawn for a frame painted in part. A line of
// text drawn by hand comes last.

// drewPath notes path, with extra around it, as drawn, in a frame painted
// in part: that one painted where a widget drew must catch what it now
// draws past its Rect. A whole frame skips the walk over every point of the
// path, which a chart's would make cost as much as drawing it: what a widget
// drew past its Rect there shows up as the frame painted in part after it
// finds the widget drawing past what it painted, and paints whole.
func (c *Canvas) drewPath(path *Path, extra float64) {
	if c.fs().partial {
		c.drew(path.Bounds(), extra)
	}
}

// visiblePaintBounds tests drawing only; callers must still collect input,
// semantics and traces. Keep one physical pixel for antialiasing and round to
// float32 like the vector API. Unusual geometry takes the original draw path.
func (c *Canvas) visiblePaintBounds(r Rect, extra float64) bool {
	if c == nil {
		return false
	}
	// Seen or not, it is where the widget painting draws.
	c.drew(r, extra)
	return c.overlaps(r, extra)
}

// Draws notes r, and as far as reach past it, as where the widget painting
// draws, and reports whether any of that lands where this frame paints: a
// widget that draws on Image itself, glyphs through a text engine say,
// skips what lies wholly outside, line by line, and still says where it
// would have drawn, which a frame painted in part needs to catch what it now
// draws past its Rect. A draw at the edge of what is painted counts, with a
// physical pixel to spare for antialiasing. Like Shows, it decides drawing
// only: the widget still collects input and semantics.
func (c *Canvas) Draws(r Rect, reach float64) bool { return c.visiblePaintBounds(r, reach) }

// Shows reports whether any of r, in the canvas's coordinates, lands where
// this frame paints. A frame painted in part paints only around what
// changed: a widget whose drawing costs more than the draws themselves,
// copying a screen out of a terminal say, need not do that work for a
// frame that keeps what it showed. It must still collect input and
// semantics, as all widgets do.
//
// Only r itself counts, not the pixel drawing at its edge may smear past
// it, and r's edge on the edge of what is painted does not.
func (c *Canvas) Shows(r Rect) bool {
	if c == nil || c.Image == nil {
		return false
	}
	return c.physical(r).Overlaps(c.Image.Bounds())
}

func (c *Canvas) overlaps(r Rect, extra float64) bool {
	if c.Image == nil {
		return false
	}
	bounds := c.Image.Bounds()
	if bounds.Empty() {
		return false
	}
	x, y, w, h := c.Px(r.Origin.X), c.Px(r.Origin.Y), c.Px(r.Size.W), c.Px(r.Size.H)
	pad := c.px(extra) + 1
	// Avoid culling huge coordinates where float32 intermediate rounding
	// can exceed the one-pixel guard.
	for _, v := range [...]float64{float64(x), float64(y), float64(w), float64(h), pad} {
		if math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v) > 1<<20 {
			return true
		}
	}
	if w < 0 || h < 0 || pad < 1 {
		return true
	}
	return float64(x+w)+pad > float64(bounds.Min.X) && float64(y+h)+pad > float64(bounds.Min.Y) &&
		float64(x)-pad < float64(bounds.Max.X) && float64(y)-pad < float64(bounds.Max.Y)
}

// snapPx rounds a physical pixel coordinate to the nearest pixel boundary.
// Using Floor(v+0.5) instead of math.Round keeps rounding translation-invariant
// across zero so a 1px band centered on 0 stays 1px wide rather than 2px.
func snapPx(v float64) float64 { return math.Floor(v + 0.5) }

func isFinite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// snapFillRect converts logical r to integer physical pixel coordinates so
// axis-aligned fills land on the pixel grid without anti-aliasing: adjacent
// rects share snapped boundaries with no seams or overlaps, and any positive
// logical width or height remains at least one physical pixel wide.
func (c *Canvas) snapFillRect(r Rect) (x, y, w, h float32, ok bool) {
	if !(r.Size.W > 0) || !(r.Size.H > 0) {
		return 0, 0, 0, 0, false
	}
	x0, x1 := snapPx(c.px(r.Origin.X)), snapPx(c.px(r.Origin.X+r.Size.W))
	y0, y1 := snapPx(c.px(r.Origin.Y)), snapPx(c.px(r.Origin.Y+r.Size.H))
	pw, ph := max(x1-x0, 1), max(y1-y0, 1)
	if !isFinite(x0) || !isFinite(y0) || !isFinite(pw) || !isFinite(ph) {
		return 0, 0, 0, 0, false
	}
	return float32(x0), float32(y0), float32(pw), float32(ph), true
}

// snapAxisLine converts a horizontal or vertical stroke of logical width w to
// integer physical pixel coordinates. Endpoints snap so collinear segments join
// cleanly, while thickness snaps from w alone so parallel lines of the same
// logical width keep a uniform physical pixel width at fractional scales.
func (c *Canvas) snapAxisLine(start, end, cross, w float64, horizontal bool) (x, y, pw, ph float32, ok bool) {
	if !(w > 0) || start == end {
		return 0, 0, 0, 0, false
	}
	p0, p1 := snapPx(c.px(min(start, end))), snapPx(c.px(max(start, end)))
	length := max(p1-p0, 1)
	thick := max(snapPx(c.px(w)), 1)
	c0 := snapPx(c.px(cross) - thick/2)
	if !isFinite(p0) || !isFinite(length) || !isFinite(c0) || !isFinite(thick) {
		return 0, 0, 0, 0, false
	}
	if horizontal {
		return float32(p0), float32(c0), float32(length), float32(thick), true
	}
	return float32(c0), float32(p0), float32(thick), float32(length), true
}

// FillRect fills the logical Rect r with col.
//
// A rectangle is drawn without anti-aliasing, which its axis-aligned edges
// have no use for. That matters more than it sounds: ggfx draws an
// anti-aliased shape by rendering it eight times into an offscreen stencil
// buffer the size of the shape and compositing the result, which breaks the
// batch both ways. A plain rectangle is instead one batched image, and most
// of the large fills in a frame are rectangles: table rows, sidebars, text
// selection, a modal's scrim.
func (c *Canvas) FillRect(r Rect, col color.Color) {
	if c == nil || col == nil || !(r.Size.W > 0) || !(r.Size.H > 0) {
		return
	}
	c.noteCover(r, col)
	c.noteStrictDraw(strictDrawFillRect, r, col, "")
	if c.Image == nil || !c.visiblePaintBounds(r, 0) {
		return
	}
	if x, y, w, h, ok := c.snapFillRect(r); ok {
		vector.FillRect(c.Image, x, y, w, h, col, false)
	}
}

// FillCircle fills a circle of logical radius around center with col.
func (c *Canvas) FillCircle(center Point, radius float64, col color.Color) {
	if c == nil || col == nil || !(radius > 0) {
		return
	}
	r := Rct(center.Add(Pt(-radius, -radius)), Sz(2*radius, 2*radius))
	c.noteCover(r, col)
	c.noteStrictDraw(strictDrawFillCircle, r, col, "")
	if c.Image == nil || !c.visiblePaintBounds(r, 0) {
		return
	}
	// A circle is a rounded rectangle whose corner is its own half size,
	// and a circle whatever shape c rounds corners in.
	c.shade(r, render.Uniform(c.px(radius)), 0, col)
}

// StrokeCircle outlines the circle about center of radius in col, w
// logical pixels wide inward from its edge: a circle whatever shape c
// rounds corners in, as FillCircle's is, where a StrokeRoundRect rounded
// by half its size takes that shape. A ring, a hollow bullet.
func (c *Canvas) StrokeCircle(center Point, radius, w float64, col color.Color) {
	if c == nil || col == nil || !(radius > 0) || !(w > 0) {
		return
	}
	if w >= radius {
		c.FillCircle(center, radius, col)
		return
	}
	r := Rct(center.Add(Pt(-radius, -radius)), Sz(2*radius, 2*radius))
	c.noteLoopCoverAnnulus(center, radius, w, col)
	c.noteStrictDraw(strictDrawStrokeCircle, r, col, "")
	if c.Image == nil || c.Image.Bounds().Empty() {
		return
	}
	if !c.visiblePaintBounds(r, w) {
		return
	}
	c.shade(r, render.Uniform(c.px(radius)), w, col)
}

// StrokeLine draws a line of logical width w from a to b in col. The ends
// are cut square, so a line drawn in pieces joins up.
func (c *Canvas) StrokeLine(a, b Point, w float64, col color.Color) {
	if c == nil || col == nil || !(w > 0) || a == b {
		return
	}
	bounds := Rct(Pt(min(a.X, b.X), min(a.Y, b.Y)), Sz(math.Abs(b.X-a.X), math.Abs(b.Y-a.Y)))
	c.noteLoopCover(bounds.Grow(w/2), col)
	c.noteStrictDraw(strictDrawStrokeLine, bounds, col, "")
	if c.Image == nil || c.Image.Bounds().Empty() {
		return
	}
	if !c.visiblePaintBounds(bounds, w/2) {
		return
	}
	// A line along an axis is a rectangle, and a rectangle draws as one
	// batched image rather than a shaded quad of its own. Rules, table
	// borders and the straight runs of a dashed outline are all this.
	switch {
	case a.Y == b.Y:
		if x, y, pw, ph, ok := c.snapAxisLine(a.X, b.X, a.Y, w, true); ok {
			vector.FillRect(c.Image, x, y, pw, ph, col, false)
		}
	case a.X == b.X:
		if x, y, pw, ph, ok := c.snapAxisLine(a.Y, b.Y, a.X, w, false); ok {
			vector.FillRect(c.Image, x, y, pw, ph, col, false)
		}
	default:
		c.shadeSegment(a, b, w, col)
	}
}

// FillRoundRect fills the logical Rect r with col, with corners rounded by
// radius in the shape c rounds corners in (see CornerShape). A zero radius
// is FillRect.
func (c *Canvas) FillRoundRect(r Rect, radius float64, col color.Color) {
	c.FillRounded(r, AllCorners(radius), col)
}

// FillRounded is FillRoundRect with a radius for each corner.
func (c *Canvas) FillRounded(r Rect, k Corners, col color.Color) {
	if c == nil || col == nil || !(r.Size.W > 0) || !(r.Size.H > 0) {
		return
	}
	if k.IsZero() {
		c.FillRect(r, col)
		return
	}
	c.noteCover(r, col)
	c.noteStrictDraw(strictDrawFillRounded, r, col, "")
	if c.Image == nil || !c.visiblePaintBounds(r, 0) {
		return
	}
	c.shade(r, c.rounding(k), 0, col)
}

// StrokeRoundRect draws a line of logical width w in col just inside r,
// with corners rounded by radius: its outer edge is the outline
// FillRoundRect fills to, and its inner edge runs w inside that.
func (c *Canvas) StrokeRoundRect(r Rect, radius, w float64, col color.Color) {
	c.StrokeRounded(r, AllCorners(radius), w, col)
}

// StrokeRounded is StrokeRoundRect with a radius for each corner.
func (c *Canvas) StrokeRounded(r Rect, k Corners, w float64, col color.Color) {
	if c == nil || col == nil || !(r.Size.W > 0) || !(r.Size.H > 0) || !(w > 0) {
		return
	}
	// A border at least half as thick as the box leaves no interior hole
	// (and at exactly half would leave a 50%-alpha center seam), so fill it.
	if 2*w >= r.Size.W || 2*w >= r.Size.H {
		c.FillRounded(r, k, col)
		return
	}
	c.noteLoopCoverStrokeRect(r, k, w, col)
	c.noteStrictDraw(strictDrawStrokeRounded, r, col, "")
	if c.Image == nil || c.Image.Bounds().Empty() {
		return
	}
	if !c.visiblePaintBounds(r, w) {
		return
	}
	c.shade(r, c.rounding(k), w, col)
}

func pathOptions(col color.Color) *vector.DrawPathOptions {
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(col)
	return op
}

// The shapes below are drawn by the render package from signed distance
// fields; these methods turn logical coordinates into the Image's pixels.

// shade draws the logical Rect shape in col, its corners rounded as k says,
// which is in pixels already. A zero stroke fills it; otherwise a border of
// that logical width is drawn just inside its outline.
func (c *Canvas) shade(shape Rect, k render.Corners, stroke float64, col color.Color) {
	scale := c.Scale()
	if math.IsNaN(scale) || math.IsInf(scale, 0) {
		return
	}
	render.Shade(c.Image, render.Field{
		Centre:  Pt(c.px(shape.Origin.X+shape.Size.W/2), c.px(shape.Origin.Y+shape.Size.H/2)),
		Axis:    Pt(1, 0),
		Half:    Sz(shape.Size.W*scale/2, shape.Size.H*scale/2),
		Corners: k,
		Stroke:  stroke * scale,
	}, col)
}

// shadeSegment draws the line from a to b, w wide, in col. The ends are cut
// square, as the vector renderer's default cap is.
func (c *Canvas) shadeSegment(a, b Point, w float64, col color.Color) {
	scale := c.Scale()
	if math.IsNaN(scale) || math.IsInf(scale, 0) {
		return
	}
	dx, dy := c.px(b.X-a.X), c.px(b.Y-a.Y)
	length := math.Hypot(dx, dy)
	if length == 0 || math.IsNaN(length) || math.IsInf(length, 0) {
		return
	}
	render.Shade(c.Image, render.Field{
		Centre: Pt(c.px((a.X+b.X)/2), c.px((a.Y+b.Y)/2)),
		Axis:   Pt(dx/length, dy/length),
		Half:   Sz(length/2, w*scale/2),
	}, col)
}

// maskRounded draws img, a part of a layer, onto c where it lies inset or
// more inside the logical Rect r with corners rounded as k says.
func (c *Canvas) maskRounded(img *ggfx.Image, r Rect, k Corners, inset float64) {
	scale := c.Scale()
	centre := r.Center()
	render.MaskRoundRect(c.Image, img, Pt(c.px(centre.X), c.px(centre.Y)), Sz(r.Size.W*scale/2, r.Size.H*scale/2), c.rounding(k), inset*scale)
}

// clearMode says how scratch clears a borrowed pooled layer image before use.
type clearMode uint8

const (
	clearNone   clearMode = iota // caller overwrites every pixel via BlendCopy
	clearExact                   // clear area itself (1:1 translate or shader within area)
	clearPad1px                  // clear area.Inset(-1) intersected with backing image (FilterLinear scaled/turned)
)

// scratch lends fn the part of a borrowed layer image within area, the whole
// window when empty: a Layer's, or one more for an effect that needs it.
func (c *Canvas) scratch(area image.Rectangle, mode clearMode, fn func(img *ggfx.Image)) {
	f := c.fs()
	whole := c.root().Image.Bounds()
	if area.Empty() {
		area = whole
	}
	img := f.layers.Borrow(whole, area, newLayerImage)
	defer f.layers.Return()
	if mode == clearPad1px {
		// A layer scaled or turned is filtered with the texels beside it, which
		// are cleared too: they hold what a layer before it left.
		if around := area.Inset(-1).Intersect(img.Bounds()); around != img.Bounds() {
			sub := img.RecyclableSubImage(around)
			sub.Clear()
			sub.Recycle()
		} else {
			img.Clear()
		}
	}
	if img.Bounds() != area {
		sub := img.RecyclableSubImage(area)
		defer sub.Recycle()
		img = sub
	}
	if mode == clearExact {
		img.Clear()
	}
	fn(img)
}

// LayerOptions says how Layer draws the finished layer. The zero value draws
// it as it was painted.
type LayerOptions struct {
	// Fade is how far the layer fades out: 0 draws it opaque, 1 not at all.
	Fade float64
	// Scale sizes the layer about the logical point About. 0 and 1 leave it
	// at its size.
	Scale float64
	About Point
	// Bounds, when not empty, is the Rect of what the layer paints: the
	// layer covers it and as far around it as a widget may draw past its
	// Rect, which a frame painted in part repaints, rather than the whole
	// window. Nothing painted further out shows.
	Bounds Rect
}

// Layer paints into an offscreen image the size of the window, then draws
// that image onto c as o says: the way to apply an opacity or a transform to
// a subtree as a whole, which a Transition's fade and scale do. paint gets a
// Canvas like c in every respect but the image it draws into, so hit regions,
// clipping, focus traps and inertness are what they would be without the
// layer. Layers nest.
//
// The image is the window's, not the caller's: it goes back when paint
// returns, the next Layer reuses it, and one no Layer needed during a frame
// is freed when the frame ends. A widget holds no texture of its own, so
// nothing is left for the garbage collector when it goes away.
//
// Without an image to draw into, Layer calls paint with c.
func (c *Canvas) Layer(o LayerOptions, paint func(layer *Canvas)) {
	if c == nil {
		paint(nil)
		return
	}
	if o.Fade >= 1 || math.IsNaN(o.Fade) {
		paint(c.Invisible())
		return
	}
	scaled := o.Scale != 0 && o.Scale != 1
	if scaled {
		f := c.fs()
		f.scaledLayers++
		defer func() { f.scaledLayers-- }()
	}
	// Unscaled, nothing painted outside the clip can show, so the layer
	// is cleared and composited over the clip alone.
	var area image.Rectangle
	if !scaled && c.Image != nil {
		area = c.Image.Bounds()
		if area.Empty() {
			paint(c.Invisible())
			return
		}
	}
	if c.Image != nil && c.root().Image != nil && !o.Bounds.Empty() {
		around := c.physical(o.Bounds.Grow(damageReach))
		if scaled {
			area = around.Intersect(c.root().Image.Bounds())
		} else {
			area = area.Intersect(around)
		}
		if area.Empty() { // nothing of it can show
			paint(c.Invisible())
			return
		}
	}
	fade := min(max(o.Fade, 0), 1)
	mode := clearExact
	if scaled {
		mode = clearPad1px
	}
	c.layer(area, mode, paint, func(img *ggfx.Image) {
		op := &ggfx.DrawImageOptions{}
		// A source is drawn from its corner, a destination's coordinates
		// are the window's.
		op.GeoM.Translate(float64(img.Bounds().Min.X), float64(img.Bounds().Min.Y))
		if scaled {
			op.Filter = ggfx.FilterLinear
			cx, cy := c.px(o.About.X), c.px(o.About.Y)
			op.GeoM.Translate(-cx, -cy)
			op.GeoM.Scale(o.Scale, o.Scale)
			op.GeoM.Translate(cx, cy)
		}
		if fade != 0 {
			op.ColorScale.ScaleAlpha(float32(1 - fade))
		}
		c.Image.DrawImage(img, op)
	})
}

// ClipRoundRect is Clip with the corners of r rounded by radius, antialiased,
// for a subtree: a card whose content runs to its rounded edge, say. paint
// draws into a Layer covering r alone, which is composited through the
// rounded shape. Hit regions are clipped to r as a rectangle. A zero radius
// is Clip. A single image is cheaper drawn with ImageOptions.Radius.
func (c *Canvas) ClipRoundRect(r Rect, radius float64, paint func(dst *Canvas)) {
	c.ClipRounded(r, AllCorners(radius), paint)
}

// ClipRounded is ClipRoundRect with a radius for each corner.
func (c *Canvas) ClipRounded(r Rect, k Corners, paint func(dst *Canvas)) {
	clip := c.Clip(r)
	if k.IsZero() || clip == nil || clip.Image == nil || clip.Image.Bounds().Empty() {
		paint(clip)
		return
	}
	// The shape is c's: paint may be handed a Canvas of another.
	clip.layer(clip.Image.Bounds(), clearExact, paint, func(img *ggfx.Image) { clip.maskRounded(img, r, k, 0) })
}

// ClipRoundedInset is ClipRounded to what lies inset or more inside the
// shape r and k make: inside the inner edge of a border inset wide stroked
// on that shape, which is where the content of a bordered, rounded box
// belongs. The edge is that border's own, in any corner shape. Clipping to
// r made smaller with k.Inset(inset) is the same for round corners alone:
// a squircle's inner edge is not a squircle of a smaller radius, and
// content clipped to one stops short of the border.
//
// Hit regions are clipped to r less inset on every side, as a rectangle. No
// inset is ClipRounded.
func (c *Canvas) ClipRoundedInset(r Rect, k Corners, inset float64, paint func(dst *Canvas)) {
	if !(inset > 0) {
		c.ClipRounded(r, k, paint)
		return
	}
	inner := Rct(r.Origin.Add(Pt(inset, inset)), Sz(max(r.Size.W-2*inset, 0), max(r.Size.H-2*inset, 0)))
	clip := c.Clip(inner)
	// A corner rounded by no more than the inset is square that far in.
	if k.Inset(inset).IsZero() || clip == nil || clip.Image == nil || clip.Image.Bounds().Empty() {
		paint(clip)
		return
	}
	clip.layer(clip.Image.Bounds(), clearExact, paint, func(img *ggfx.Image) { clip.maskRounded(img, r, k, inset) })
}

// layer paints into the part of a borrowed layer image within area, the
// whole window when empty, and hands that part to draw. Without an image it
// paints into c.
func (c *Canvas) layer(area image.Rectangle, mode clearMode, paint func(*Canvas), draw func(*ggfx.Image)) {
	if c == nil || c.Image == nil || c.root().Image == nil {
		paint(c)
		return
	}
	c.scratch(area, mode, func(img *ggfx.Image) {
		paint(c.into(img))
		draw(img)
	})
}

// newLayerImage makes an image for a layer. Unmanaged, the layer is a
// texture of its own size: on the atlas it would take a page rounded up to
// powers of two, 4096×2048 for a 3252×1534 window, 32 MB rather than 20.
func newLayerImage(b image.Rectangle) *ggfx.Image {
	return ggfx.NewImageWithOptions(b, &ggfx.NewImageOptions{Unmanaged: true})
}

// gaugeLayer counts the bytes of a layer image made or freed, by the
// widget whose paint made it: the first caller outside this package, as a
// Layer or a rounded clip is opened from a widget's Paint.
func (f *frameState) gaugeLayer(img *ggfx.Image, bytes int64) {
	if bytes > 0 {
		if f.layerBy == nil {
			f.layerBy = map[*ggfx.Image]uintptr{}
		}
		f.layerBy[img] = widgetCaller()
	}
	framestats.AddLayer(f.layerBy[img], bytes)
	if bytes < 0 {
		delete(f.layerBy, img)
	}
}

type callerPCClass uint8

const (
	callerPCOwn                callerPCClass = 1 << iota // all frames at pc are ggui own (and not *_test.go)
	callerPCLayerOpener                                  // at least one own frame at pc is a layer-opening Canvas method
	callerPCExternalAfterLayer                           // inlined layer-opener followed by non-own frame at same pc
)

var callerPCCache sync.Map // uintptr → callerPCClass

func isLayerOpenerFunc(fn string) bool {
	const prefix = "github.com/ironpark/ggui.(*Canvas)."
	if !strings.HasPrefix(fn, prefix) {
		return false
	}
	rest := fn[len(prefix):]
	return strings.HasPrefix(rest, "layer") ||
		strings.HasPrefix(rest, "Blur") ||
		strings.HasPrefix(rest, "FadeEdges") ||
		strings.HasPrefix(rest, "Transform") ||
		strings.HasPrefix(rest, "masked") ||
		rest == "into"
}

func classifyCallerPC(pc uintptr) callerPCClass {
	if v, ok := callerPCCache.Load(pc); ok {
		return v.(callerPCClass)
	}
	frames := runtime.CallersFrames([]uintptr{pc})
	hasExternal := false
	sawLayer := false
	extAfterLayer := false
	for {
		f, more := frames.Next()
		own := framestats.Own(f.Function) && !strings.HasSuffix(f.File, "_test.go")
		if own {
			if isLayerOpenerFunc(f.Function) {
				sawLayer = true
			}
		} else {
			hasExternal = true
			if sawLayer {
				extAfterLayer = true
			}
		}
		if !more {
			break
		}
	}
	var cls callerPCClass
	if !hasExternal {
		cls |= callerPCOwn
	}
	if sawLayer {
		cls |= callerPCLayerOpener
	}
	if extAfterLayer {
		cls |= callerPCExternalAfterLayer
	}
	callerPCCache.Store(pc, cls)
	return cls
}

// widgetCaller is the first caller outside this package and its render
// package, or in a test: the widget method that opened the layer being
// made, or painted the motion being handed over.
func widgetCaller() uintptr {
	// A layer is opened deep in a frame's paint, well past the 24 callers
	// first kept, which stopped at a ggui control and named it.
	var pcs [128]uintptr
	n := runtime.Callers(3, pcs[:])
	// The site is a return address as Callers gives it, not a Frame's PC:
	// only the one stands for every function inlined there, the widget's
	// among them, when the site is named.
	for i := range n {
		if classifyCallerPC(pcs[i])&callerPCOwn == 0 || i == n-1 {
			return pcs[i]
		}
	}
	return 0
}

// offloadCallers resolves both the widget requesting offload (mover) and,
// when needLayer is true, the widget that opened the innermost layer on the
// call stack (layerAt), in a single stack walk.
func offloadCallers(needLayer bool) (mover, layerAt uintptr) {
	var pcs [128]uintptr
	n := runtime.Callers(3, pcs[:])
	seenLayer := false
	for i := range n {
		cls := classifyCallerPC(pcs[i])
		external := cls&callerPCOwn == 0
		if mover == 0 && (external || i == n-1) {
			mover = pcs[i]
			if !needLayer {
				return mover, 0
			}
		}
		if needLayer {
			if cls&callerPCExternalAfterLayer != 0 {
				return mover, pcs[i]
			}
			if seenLayer && (external || i == n-1) {
				return mover, pcs[i]
			}
			if cls&callerPCLayerOpener != 0 {
				seenLayer = true
			}
		}
	}
	return mover, layerAt
}

// trimLayers ends a frame for the layer images: on a whole paint it keeps as
// many as the frame had open at once and frees the rest; on a partial paint it
// keeps the pool intact so layers outside the dirty regions are not churned.
func (c *Canvas) trimLayers() {
	if f := c.frameState; f != nil {
		if f.partial {
			f.layers.EndPartialFrame()
			return
		}
		f.layers.EndFrame()
	}
}

// freeLayers frees every layer image, for an App or Probe that is closing.
func (c *Canvas) freeLayers() {
	if f := c.frameState; f != nil {
		f.layers.FreeAll()
	}
}

// DrawText draws s as one unwrapped line with its top-left corner at the
// logical point at, in font at size logical pixels; a nil font is the
// default. A custom widget's Paint draws a label with it in the style its
// Layout kept from Env.ResolveText, so the label follows the theme; text
// that wraps, selects or is read by a screen reader is a Text painted with
// Canvas.Paint.
//
// A line break in s is drawn as a space, here and by every method that
// draws or measures a line: DrawTextStyle, DrawTextCells, TextWidth,
// TextStyleWidth and FitText take the same s to be the same line. Draw
// lines of text one to a call, as HardLines splits them.
func (c *Canvas) DrawText(s string, font *Font, size float64, at Point, col color.Color) {
	if c == nil || col == nil || s == "" {
		return
	}
	c.noteStrictDraw(strictDrawText, Rct(at, Sz(0, size)), col, s)
	if c.Image == nil {
		if c.fs().activeLoops > 0 && !isZeroAlpha(col) {
			if w := c.TextWidth(s, font, size); w > 0 {
				c.noteLoopCover(Rct(at, Sz(w, size)), col)
			}
		}
		return
	}
	if font == nil {
		font = fallbackFont()
	}
	c.drawTextFace(textlayout.OneLine(s), font.face(c.px(size), 0), at, col)
}

// TextWidth measures s as DrawText would draw it, in logical pixels.
func (c *Canvas) TextWidth(s string, font *Font, size float64) float64 {
	if font == nil {
		font = fallbackFont()
	}
	return c.dp(textlayout.Width(textlayout.OneLine(s), font.face(c.px(size), 0)))
}

// TextAscent returns the distance in logical pixels from the top of a
// line drawn by [Canvas.DrawText] to its baseline. To draw at a given
// baseline, subtract this distance from its y coordinate.
//
// Fonts added with [Font.Fallback] can increase the ascent. Automatic
// system fallbacks leave it unchanged.
func (c *Canvas) TextAscent(font *Font, size float64) float64 {
	if font == nil {
		font = fallbackFont()
	}
	return c.dp(font.face(c.px(size), 0).Metrics().HAscent)
}

// DrawTextStyle is DrawText in a whole TextStyle: its Font, Size, Color
// and Tracking, and its Weight, drawn with the font's face nearest it or
// along the weight axis of a variable font. A label kept from Env.ResolveText keeps its
// weight this way; zero fields fall back as a Text's would.
func (c *Canvas) DrawTextStyle(s string, st TextStyle, at Point) {
	if c == nil || s == "" {
		return
	}
	st = st.resolved()
	c.noteStrictDraw(strictDrawText, Rct(at, Sz(0, st.Size)), st.Color, s)
	if c.Image == nil {
		if c.fs().activeLoops > 0 && st.Color != nil && !isZeroAlpha(st.Color) {
			if w := c.TextStyleWidth(s, st); w > 0 {
				c.noteLoopCover(Rct(at, Sz(w, st.Size)), st.Color)
			}
		}
		return
	}
	c.drawTextFace(textlayout.OneLine(s), st.face(c.Scale()), at, st.Color)
}

var theTextGlyphsPool = xutil.Pool[*[]text.LazyGlyph]{
	New: func() *[]text.LazyGlyph { return new([]text.LazyGlyph) },
}

// glyphInk returns the logical bounding box of glyphs translated by (tx, ty)
// in device pixels, or false when no glyph has a non-empty image.
func (c *Canvas) glyphInk(glyphs []text.LazyGlyph, tx, ty float64) (Rect, bool) {
	var px image.Rectangle
	for _, g := range glyphs {
		if !g.ImageBounds.Empty() {
			px = px.Union(g.ImageBounds)
		}
	}
	if px.Empty() {
		return Rect{}, false
	}
	return Rct(
		Pt(c.dp(tx+float64(px.Min.X)), c.dp(ty+float64(px.Min.Y))),
		Sz(c.dp(float64(px.Dx())), c.dp(float64(px.Dy()))),
	), true
}

// drawTextFace shapes s once, records its glyph ink bounds for partial-frame
// damage tracking, culls offscreen runs, and draws the shaped glyphs.
func (c *Canvas) drawTextFace(s string, face text.Face, at Point, col color.Color) {
	if col == nil || s == "" {
		return
	}
	op := text.DrawOptions{}
	op.ColorScale.ScaleWithColor(col)
	tx, ty := c.px(at.X), c.px(at.Y)
	op.GeoM.Translate(tx, ty)

	gp := theTextGlyphsPool.Get()
	defer func() {
		clear(*gp)
		*gp = (*gp)[:0]
		theTextGlyphsPool.Put(gp)
	}()

	if pf := fontsys.PlainFace(face, s); pf != nil {
		*gp = text.AppendLazyGlyphs((*gp)[:0], s, pf, nil)
		ink, ok := c.glyphInk(*gp, tx, ty)
		if !ok {
			return
		}
		c.noteLoopCover(ink, col)
		if !c.visiblePaintBounds(ink, 0) {
			return
		}
		text.DrawLazyGlyphs(c.Image, *gp, &op)
		return
	}
	x := 0.0
	baseline := face.Metrics().HAscent
	for run, f := range fontsys.TextRuns(s, face) {
		dy := baseline - f.Metrics().HAscent
		*gp = text.AppendLazyGlyphs((*gp)[:0], run, f, nil)
		if ink, ok := c.glyphInk(*gp, tx+x, ty+dy); ok {
			c.noteLoopCover(ink, col)
			if c.visiblePaintBounds(ink, 0) {
				runOp := op
				var local ggfx.GeoM
				local.Translate(x, dy)
				local.Concat(runOp.GeoM)
				runOp.GeoM = local
				text.DrawLazyGlyphs(c.Image, *gp, &runOp)
			}
		}
		x += text.AdvanceAt(run, len(run), f)
	}
}

// DrawTextCells draws s as DrawTextStyle does, but with each grapheme at
// the start of a cell of its own, cellW wide, from at: the layout of a
// terminal or any other grid of monospaced text. A grid's cells are best a
// whole number of device pixels, so that fills meet without seams, while a
// font's advance rarely is (SF Mono is 8.03 pixels wide at 13pt), and text
// drawn at its own advance would drift off the grid along a row. Each
// grapheme is placed on a whole device pixel, so the error stays under
// half a pixel instead of growing with the column. The run is shaped
// once, so it costs what DrawTextStyle does rather than a draw per cell.
func (c *Canvas) DrawTextCells(s string, st TextStyle, at Point, cellW float64) {
	if c == nil || s == "" {
		return
	}
	// A line break takes a cell, as the space it is drawn as.
	s = textlayout.OneLine(s)
	st = st.resolved()
	if c.Image == nil {
		if c.fs().activeLoops > 0 && cellW > 0 && isFinite(cellW) && st.Size > 0 && isFinite(st.Size) && st.Color != nil && !isZeroAlpha(st.Color) {
			n := 0
			for i := 0; i < len(s); i = grapheme.Next(s, i) {
				n++
			}
			if n > 0 {
				c.noteLoopCover(Rct(at, Sz(float64(n)*cellW, st.Size)), st.Color)
			}
		}
		return
	}
	// A terminal draws a run per row and colour every frame, each a string
	// of its own: the run's graphemes, glyphs, shifts and images are kept
	// in buffers it reuses.
	buf := theCellsBufPool.Get()
	defer func() {
		clear(buf.glyphs)
		clear(buf.entries)
		theCellsBufPool.Put(buf)
	}()
	buf.bounds = grapheme.AppendBounds(buf.bounds[:0], s)
	// A grid sets its own advance, so a cell's glyph is the font's, with
	// no tracking.
	face := st.Font.face(c.px(st.Size), st.Weight)
	face = fontsys.PlainFace(face, s)
	if face == nil {
		// An emoji is drawn from a font of its own, with its own
		// metrics: one grapheme at a time keeps it in its cell.
		x := at.X
		for k := 0; k+1 < len(buf.bounds); k++ {
			c.DrawTextStyle(s[buf.bounds[k]:buf.bounds[k+1]], st, Pt(x, at.Y))
			x += cellW
		}
		return
	}

	var tint, colored ggfx.ColorScale
	tint.ScaleWithColor(st.Color)
	colored.ScaleAlpha(tint.A())
	x0, y0, cell := c.px(at.X), c.px(at.Y), c.px(cellW)

	buf.glyphs = text.AppendLazyGlyphs(buf.glyphs[:0], s, face, nil)
	buf.shifts = cellShifts(buf.shifts, buf.bounds, buf.glyphs, x0, cell)
	var minX, minY, maxX, maxY float64
	hasInk := false
	for i, g := range buf.glyphs {
		if g.ImageBounds.Empty() {
			continue
		}
		gx := x0 + (float64(g.ImageBounds.Min.X) + buf.shifts[i])
		gy := y0 + float64(g.ImageBounds.Min.Y)
		gx1, gy1 := gx+float64(g.ImageBounds.Dx()), gy+float64(g.ImageBounds.Dy())
		if !hasInk {
			minX, minY, maxX, maxY, hasInk = gx, gy, gx1, gy1, true
		} else {
			minX, minY = min(minX, gx), min(minY, gy)
			maxX, maxY = max(maxX, gx1), max(maxY, gy1)
		}
	}
	if !hasInk {
		return
	}
	ink := Rct(Pt(c.dp(minX), c.dp(minY)), Sz(c.dp(maxX-minX), c.dp(maxY-minY)))
	c.noteLoopCover(ink, st.Color)
	if !c.visiblePaintBounds(ink, 0) {
		return
	}
	// Realize every image before drawing any, as text.Draw does, so the
	// atlas is written in one batch, then draw those on one atlas page as
	// one.
	buf.entries = buf.entries[:0]
	for i, g := range buf.glyphs {
		if g.ImageBounds.Empty() {
			continue
		}
		if img := g.Image(); img != nil {
			e := ggfx.ImageDraw{Image: img, X: x0 + (float64(g.ImageBounds.Min.X) + buf.shifts[i]), Y: y0 + float64(g.ImageBounds.Min.Y), ColorScale: tint}
			if g.Colored() {
				e.ColorScale = colored
			}
			buf.entries = append(buf.entries, e)
		}
	}
	c.Image.DrawImages(buf.entries, nil)
}

// cellsBuf holds what DrawTextCells works out for a run between runs.
type cellsBuf struct {
	bounds  []int
	glyphs  []text.LazyGlyph
	shifts  []float64
	entries []ggfx.ImageDraw
}

var theCellsBufPool = xutil.Pool[*cellsBuf]{
	New: func() *cellsBuf { return &cellsBuf{} },
}

// cellShifts is how far each glyph moves from where its run shaped it, in
// device pixels, to start its grapheme's cell: the kth grapheme, from
// bounds[k] to bounds[k+1] of the run as grapheme.Bounds gives them, has
// its first glyph at the whole pixel nearest x0+k·cell, and the rest of a
// grapheme, its marks or the parts of a ligature, move with it. It is kept
// in dst's storage when that has room.
func cellShifts(dst []float64, bounds []int, glyphs []text.LazyGlyph, x0, cell float64) []float64 {
	shifts := slices.Grow(dst[:0], len(glyphs))[:len(glyphs)]
	k, shift := -1, 0.0
	for i, g := range glyphs {
		if g.StartIndexInBytes >= bounds[k+1] {
			for k+1 < len(bounds)-1 && g.StartIndexInBytes >= bounds[k+1] {
				k++
			}
			shift = math.Round(x0+float64(k)*cell) - x0 - g.OriginX
		}
		shifts[i] = shift
	}
	return shifts
}

// TextStyleWidth measures s as DrawTextStyle would draw it, in logical
// pixels.
func (c *Canvas) TextStyleWidth(s string, st TextStyle) float64 {
	st = st.resolved()
	return c.dp(textlayout.Width(textlayout.OneLine(s), st.face(c.Scale())))
}

// FitText returns s as it fits in width at size, cut with "…" when it is
// too wide: what Text's Ellipsis draws, for a widget drawing its own. s
// that fits comes back as it is, its line breaks with it, which DrawText
// draws as the spaces they were measured as; cut short, it is the line
// DrawText would draw, with those spaces in it.
func (c *Canvas) FitText(s string, font *Font, size, width float64) string {
	if font == nil {
		font = fallbackFont()
	}
	line := textlayout.OneLine(s)
	if fit := textlayout.Ellipsize(line, font.face(c.px(size), 0), c.px(width), false); fit != line {
		return fit
	}
	return s
}

// HardLines yields the lines of s as text is broken into them, each
// without its line break, and the byte offset in s where it starts: one
// empty line for an empty s, and an empty last line after a line break
// that ends s. A line ends at "\n", "\r\n", "\r", "\v", "\f", U+0085,
// U+2028 and U+2029, the breaks of UAX #14, as a Text or a multiline
// TextInput ends it: a widget that draws lines of its own with DrawText,
// or numbers them, splits its text here and has the lines they have.
// Splitting on "\n" alone leaves the other breaks inside a line, where
// DrawText draws them as spaces.
func HardLines(s string) iter.Seq2[int, string] { return textlayout.Lines(s) }

// Physical is r in the pixels of Image, for an Overlay that keeps an image
// of its own the size of what it draws.
func (c *Canvas) Physical(r Rect) image.Rectangle { return c.physical(r) }
