package ggui

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/ggstaxx/ggfx"
	"github.com/ironpark/ggui/internal/framestats"
	"github.com/ironpark/ggui/internal/render"
	"github.com/ironpark/ggui/internal/widgetseal"
)

// target is a fixed-size widget that records the pointer events it is given.
type target struct {
	widgetseal.Impl
	size   Size
	events []PointerEvent
	rect   Rect
}

func (t *target) Layout(c Constraints, _ Env) Size { return c.Constrain(t.size) }
func (t *target) Paint(dst *Canvas, r Rect) {
	t.rect = r
	dst.HitPointer(r, t)
	dst.Describe(r, t)
}
func (t *target) Semantics() (Role, string) { return RoleButton, "target" }
func (t *target) HandlePointer(ev PointerEvent) bool {
	t.events = append(t.events, ev)
	return ev.Kind == PointerDown || ev.Kind == PointerTap || ev.Kind == PointerUp
}

func (t *target) taps() []Point {
	var out []Point
	for _, ev := range t.events {
		if ev.Kind == PointerTap {
			out = append(out, ev.Pos)
		}
	}
	return out
}

func nearPt(a, b Point) bool { return math.Abs(a.X-b.X) < 1e-9 && math.Abs(a.Y-b.Y) < 1e-9 }

func TestPathContainsAndBounds(t *testing.T) {
	t.Parallel()
	var p Path
	if !p.Bounds().Empty() || p.Contains(Pt(0, 0)) {
		t.Fatal("an empty path has area")
	}
	// A square with a square hole wound the other way.
	p.MoveTo(0, 0)
	p.LineTo(10, 0)
	p.LineTo(10, 10)
	p.LineTo(0, 10)
	p.Close()
	p.MoveTo(3, 3)
	p.LineTo(3, 7)
	p.LineTo(7, 7)
	p.LineTo(7, 3)
	p.Close()
	if !p.Contains(Pt(1, 1)) || p.Contains(Pt(5, 5)) || p.Contains(Pt(11, 5)) {
		t.Fatal("nonzero rule: want the ring filled and the hole empty")
	}
	if b := p.Bounds(); b != Rct(Pt(0, 0), Sz(10, 10)) {
		t.Fatalf("bounds %v", b)
	}
	oval := ovalPath(Rct(Pt(0, 0), Sz(20, 10)))
	if !oval.Contains(Pt(10, 5)) || oval.Contains(Pt(1, 1)) || !oval.Contains(Pt(19.5, 5)) {
		t.Fatal("oval outline is off")
	}
	var q Path
	q.MoveTo(0, 0)
	q.QuadTo(10, 20, 20, 0)
	if !q.Contains(Pt(10, 5)) || q.Contains(Pt(10, 11)) {
		t.Fatal("a quadratic curve is not followed")
	}
	before := q.outline.Polygons()
	q.Reset()
	if len(before) != 1 || len(q.outline.Polygons()) != 0 {
		t.Fatal("Reset did not drop the outline, or changed one handed out")
	}
}

func TestGradientStopsAndPlacement(t *testing.T) {
	t.Parallel()
	red, blue := color.RGBA{R: 255, A: 255}, color.RGBA{B: 255, A: 255}
	s := Stops(red, blue, red)
	if len(s) != 3 || s[0].Offset != 0 || s[1].Offset != 0.5 || s[2].Offset != 1 {
		t.Fatalf("Stops %v", s)
	}
	if one := Stops(red); len(one) != 1 || one[0].Offset != 0 {
		t.Fatalf("a single stop %v", one)
	}
	g := LinearGradient(0, GradientStop{1.5, blue}, GradientStop{-1, red})
	if g.stops[0].Color != red || g.stops[0].Offset != 0 || g.stops[1].Offset != 1 {
		t.Fatalf("stops not clamped and sorted: %v", g.stops)
	}
	c := &Canvas{scale: 2}
	r := Rct(Pt(10, 10), Sz(100, 50))
	d := g.device(c, r)
	if !nearPt(d.Start, Pt(20, 70)) || !nearPt(d.End, Pt(220, 70)) {
		t.Fatalf("horizontal line %v -> %v; want across the middle in device pixels", d.Start, d.End)
	}
	diag := LinearGradient(math.Atan2(50, 100), s...).device(&Canvas{}, Rct(Pt(0, 0), Sz(100, 50)))
	if !nearPt(diag.Start, Pt(0, 0)) && math.Hypot(diag.Start.X, diag.Start.Y) > 1e-6 {
		t.Fatalf("a diagonal gradient should start at the corner, starts at %v", diag.Start)
	}
	rad := RadialGradient(s...).Center(0, 0).Radius(1).device(c, r)
	if !nearPt(rad.Start, Pt(20, 20)) || !nearPt(rad.End, Pt(100, 100)) {
		t.Fatalf("radial centre %v radius %v", rad.Start, rad.End)
	}
	sweep := SweepGradient(s...).StartAngle(1).device(c, r)
	if sweep.End.X != 1 || !nearPt(sweep.Start, Pt(120, 70)) {
		t.Fatalf("sweep %v", sweep)
	}
	if !(Gradient{}).IsZero() || g.IsZero() {
		t.Fatal("IsZero")
	}
}

func linearParamAt(d render.Gradient, p Point) float64 {
	dx, dy := d.End.X-d.Start.X, d.End.Y-d.Start.Y
	return ((p.X-d.Start.X)*dx+(p.Y-d.Start.Y)*dy)/(dx*dx+dy*dy) - d.Phase
}

func TestLinearGradientToPlacement(t *testing.T) {
	t.Parallel()
	s := Stops(color.RGBA{R: 255, A: 255}, color.RGBA{G: 255, A: 255}, color.RGBA{B: 255, A: 255})
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

	// All four corners on wide, tall, and square rectangles (1x and 2x scale):
	// CSS "to <corner>" places t=0 on the opposite corner, t=1 on the target
	// corner, and t=0.5 on both remaining corners.
	rects := []Rect{
		Rct(Pt(0, 0), Sz(200, 40)),
		Rct(Pt(10, 20), Sz(40, 200)),
		Rct(Pt(5, 5), Sz(80, 80)),
	}
	corners := []struct {
		name   string
		dx, dy float64
		tl, tr float64
		bl, br float64
	}{
		{"bottom-right", 1, 1, 0, 0.5, 0.5, 1},
		{"bottom-left", -1, 1, 0.5, 0, 1, 0.5},
		{"top-right", 1, -1, 0.5, 1, 0, 0.5},
		{"top-left", -1, -1, 1, 0.5, 0.5, 0},
		{"scaled-br", 3, 3, 0, 0.5, 0.5, 1},
		{"huge-br", 1e308, 1e308, 0, 0.5, 0.5, 1},
		{"tiny-br", 1e-320, 1e-320, 0, 0.5, 0.5, 1},
		{"right", 1, 0, 0, 1, 0, 1},
		{"left", -1, 0, 1, 0, 1, 0},
		{"bottom", 0, 1, 0, 0, 1, 1},
		{"top", 0, -1, 1, 1, 0, 0},
		{"zero-defaults-right", 0, 0, 0, 1, 0, 1},
	}
	for _, scale := range []float64{1, 2} {
		c := &Canvas{scale: scale}
		for _, r := range rects {
			tl := Pt(c.px(r.Origin.X), c.px(r.Origin.Y))
			tr := Pt(c.px(r.Origin.X+r.Size.W), c.px(r.Origin.Y))
			bl := Pt(c.px(r.Origin.X), c.px(r.Origin.Y+r.Size.H))
			br := Pt(c.px(r.Origin.X+r.Size.W), c.px(r.Origin.Y+r.Size.H))
			for _, tc := range corners {
				d := LinearGradientTo(tc.dx, tc.dy, s...).device(c, r)
				if d.Kind != render.Linear || d.Repeat || d.Phase != 0 {
					t.Fatalf("%s: unexpected device fields %+v", tc.name, d)
				}
				for _, pt := range []struct {
					label string
					p     Point
					want  float64
				}{
					{"TL", tl, tc.tl},
					{"TR", tr, tc.tr},
					{"BL", bl, tc.bl},
					{"BR", br, tc.br},
				} {
					if got := linearParamAt(d, pt.p); !near(got, pt.want) {
						t.Fatalf("scale=%.0f rect=%v %s %s: t=%v, want %v", scale, r, tc.name, pt.label, got, pt.want)
					}
				}
			}
		}
	}

	// Non-finite direction produces NaN geometry and does not panic when drawn.
	img := ggfx.NewImage(20, 20)
	defer img.Deallocate()
	(&Canvas{Image: img}).FillGradientRect(Rct(Pt(0, 0), Sz(20, 20)), LinearGradientTo(math.NaN(), 1, s...))
	if !(LinearGradientTo(1, 1)).IsZero() {
		t.Fatal("LinearGradientTo without stops should be zero")
	}
}

func TestGradientRepeatAndOffsetPlacement(t *testing.T) {
	t.Parallel()
	s := Stops(color.RGBA{R: 255, A: 255}, color.RGBA{B: 255, A: 255})
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

	c := &Canvas{scale: 2}
	r := Rct(Pt(10, 20), Sz(200, 40))

	// Linear Repeat(40).Offset(10) at 2x scale: one cycle spans 80 device px, phase=0.25.
	d := LinearGradient(0, s...).Repeat(40).Offset(10).device(c, r)
	if !d.Repeat || !near(d.Phase, 0.25) {
		t.Fatalf("linear repeat/offset: Repeat=%v Phase=%v, want true / 0.25", d.Repeat, d.Phase)
	}
	if !nearPt(d.Start, Pt(20, 80)) || !nearPt(d.End, Pt(100, 80)) {
		t.Fatalf("linear repeat start/end = %v -> %v, want (20,80) -> (100,80)", d.Start, d.End)
	}
	// Logical x=20 (10 logical px right of origin) lands at t=0.
	if got := linearParamAt(d, Pt(c.px(20), c.px(40))); !near(got, 0) {
		t.Fatalf("shifted start param = %v, want 0", got)
	}

	// Large and negative offsets wrap modulo cycle length cleanly in [0, 1).
	for _, off := range []float64{10, 50, -30, 1_000_010, -999_990} {
		g := LinearGradient(0, s...).Repeat(40).Offset(off).device(c, r)
		if !near(g.Phase, 0.25) {
			t.Fatalf("offset %v: phase = %v, want 0.25", off, g.Phase)
		}
	}
	// Tiny negative offset that rounds to repeat when added must wrap to 0, not 1.
	tinyNeg := LinearGradient(0, s...).Repeat(100).Offset(-1e-20).device(c, r)
	if tinyNeg.Phase < 0 || tinyNeg.Phase >= 1 {
		t.Fatalf("tiny negative offset phase = %v, want in [0, 1)", tinyNeg.Phase)
	}

	// LinearGradientTo composes with Repeat and Offset along the corner-derived angle.
	dt := LinearGradientTo(1, 1, s...).Repeat(20).Offset(5).device(&Canvas{}, Rct(Pt(0, 0), Sz(200, 40)))
	if !dt.Repeat || !near(dt.Phase, 0.25) {
		t.Fatalf("LinearGradientTo repeat/offset: %+v", dt)
	}
	if dist := math.Hypot(dt.End.X-dt.Start.X, dt.End.Y-dt.Start.Y); !near(dist, 20) {
		t.Fatalf("LinearGradientTo repeat length = %v, want 20", dist)
	}

	// Non-repeating Linear Offset shifts phase in logical rect-span units.
	nonRep := LinearGradient(0, s...).Offset(50).device(c, r)
	if nonRep.Repeat || !near(nonRep.Phase, 0.25) {
		t.Fatalf("non-repeating linear offset: Repeat=%v Phase=%v, want false / 0.25", nonRep.Repeat, nonRep.Phase)
	}

	// Radial Repeat and Offset.
	radRep := RadialGradient(s...).Repeat(20).Offset(5).device(c, r)
	if !radRep.Repeat || !near(radRep.Phase, 0.25) || !nearPt(radRep.End, Pt(40, 40)) {
		t.Fatalf("radial repeat/offset: %+v", radRep)
	}
	radShift := RadialGradient(s...).Radius(0.5).Offset(5).device(c, r)
	// min(200, 40) * 0.5 = 20 logical px -> phase = 5/20 = 0.25.
	if radShift.Repeat || !near(radShift.Phase, 0.25) || !nearPt(radShift.End, Pt(40, 40)) {
		t.Fatalf("radial non-repeat offset: %+v", radShift)
	}

	// Sweep ignores Repeat and Offset.
	sw := SweepGradient(s...).StartAngle(1).Repeat(20).Offset(5).device(c, r)
	if sw.Repeat || sw.Phase != 0 || sw.End.X != 1 {
		t.Fatalf("sweep should ignore Repeat/Offset: %+v", sw)
	}

	// Non-positive/non-finite Repeat turns repeating off; non-finite Offset becomes 0.
	base := LinearGradient(0, s...)
	for _, bad := range []float64{0, -10, math.NaN(), math.Inf(1), math.Inf(-1)} {
		if got := base.Repeat(40).Repeat(bad); !got.Equal(base) {
			t.Fatalf("Repeat(%v) did not clear repeat: %+v", bad, got)
		}
	}
	for _, bad := range []float64{0, math.Copysign(0, -1), math.NaN(), math.Inf(1), math.Inf(-1)} {
		if got := base.Offset(12).Offset(bad); !got.Equal(base) {
			t.Fatalf("Offset(%v) did not clear offset: %+v", bad, got)
		}
	}
}

func TestBlurPaintsTheSubtreeOnceAndReturnsItsImages(t *testing.T) {
	t.Parallel()
	img := ggfx.NewImage(80, 80)
	defer img.Deallocate()
	c := &Canvas{Image: img}
	for _, sigma := range []float64{0, 2, 30} {
		painted := 0
		c.Blur(Rct(Pt(10, 10), Sz(20, 20)), sigma, func(dst *Canvas) {
			painted++
			dst.FillRect(Rct(Pt(10, 10), Sz(20, 20)), color.White)
		})
		c.BackdropBlur(Rct(Pt(10, 10), Sz(20, 20)), 4, sigma)
		c.BackdropBlur(Rct(Pt(10, 10), Sz(20, 20)), 0, sigma)
		if painted != 1 || c.fs().layers.Depth() != 0 {
			t.Fatalf("sigma %v: painted %d times, %d layers open", sigma, painted, c.fs().layers.Depth())
		}
	}
	// The passes take turns with the image blurred, so a blur borrows
	// two at most: the layer or backdrop, and one scratch.
	if n := layerCount(c); n != 2 {
		t.Fatalf("blurs borrowed %d layers; want 2", n)
	}
	c.freeLayers()
}

func TestBackdropBlurNeverReadsTheScreen(t *testing.T) {
	t.Parallel()
	img := ggfx.NewImage(80, 80)
	defer img.Deallocate()
	// The zero Image, which cannot be a source, stands in for a screen its
	// driver cannot sample.
	c := &Canvas{Image: &ggfx.Image{}, window: true}
	f := c.fs()
	// Reading a screen its driver cannot sample panics; on it the blur must
	// not touch it, only ask for a backbuffer.
	c.BackdropBlur(Rct(Pt(10, 10), Sz(20, 20)), 4, 3)
	if !f.backdrop || layerCount(c) != 0 {
		t.Fatalf("backdrop wanted %v, %d layers borrowed", f.backdrop, layerCount(c))
	}
	// Inside a layer the image read is the layer's, which is allowed.
	f.backdrop = false
	c.Image = img
	c.Layer(LayerOptions{}, func(dst *Canvas) {
		dst.BackdropBlur(Rct(Pt(10, 10), Sz(20, 20)), 4, 3)
	})
	if f.backdrop {
		t.Fatal("a blur inside a layer asked for a backbuffer")
	}
	// On the backbuffer it reads the window's image and keeps asking.
	c.Clip(Rct(Pt(0, 0), Sz(40, 40))).BackdropBlur(Rct(Pt(10, 10), Sz(20, 20)), 4, 3)
	if !f.backdrop {
		t.Fatal("a blur on the backbuffer let it go")
	}
	c.freeLayers()
}

// TestBackdropBlurReadsAReadableScreen paints a blur on a screen its driver
// can sample, an offscreen image standing in for it: the first frame blurs
// it in place, and the window never makes a backbuffer. (What it reads is
// checked on a real Metal screen in ggfx's rendertest.)
func TestBackdropBlurReadsAReadableScreen(t *testing.T) {
	t.Parallel()
	screen := ggfx.NewImage(40, 40)
	defer screen.Deallocate()
	w := &Window{}
	target, _ := w.paintTarget(screen, false)
	if target != screen {
		t.Fatal("a readable screen painted off screen")
	}
	w.aim(screen)
	c := &w.canvas
	if !c.readable() {
		t.Fatal("the Canvas on a readable screen cannot read it")
	}
	// The blur reads the screen this frame: it borrows its scratch layers.
	c.BackdropBlur(Rct(Pt(10, 10), Sz(20, 20)), 4, 3)
	if layerCount(c) == 0 {
		t.Fatal("the blur on a readable screen went without")
	}
	w.presentBackdrop(screen, target)
	// The blur wanted it, and the next frame still goes without a backbuffer.
	if target, _ := w.paintTarget(screen, true); target != screen || w.backbuf != nil || w.backdropTTL != 0 {
		t.Fatal("a readable screen made a backbuffer")
	}
	c.freeLayers()
}

// TestWindowKeepsABackbufferWhileBackdropsPaint is not parallel: it reads
// the backbuffer gauge, which every window adds to.
func TestWindowKeepsABackbufferWhileBackdropsPaint(t *testing.T) {
	before := framestats.ReadTextures().Backbuffer
	screen := ggfx.NewImage(40, 30)
	defer screen.Deallocate()
	w := &Window{}
	target := func() *ggfx.Image { img, _ := w.paintTarget(screen, false); return img }
	if target() != screen {
		t.Fatal("a window with no backdrop painted off screen")
	}
	// A frame on a screen that cannot be read, the zero Image standing in
	// for it, that wanted a blur turns the backbuffer on.
	w.canvas.fs().backdrop = true
	unreadable := &ggfx.Image{}
	w.presentBackdrop(unreadable, unreadable)
	back, kept := w.paintTarget(screen, false)
	if back == screen || back.Bounds() != screen.Bounds() || kept {
		t.Fatalf("backbuffer %v, kept %v, for screen %v; want a new one", back.Bounds(), kept, screen.Bounds())
	}
	if _, kept := w.paintTarget(screen, false); !kept {
		t.Fatal("the backbuffer did not keep the last frame")
	}
	if got, want := framestats.ReadTextures().Backbuffer-before, framestats.ImageBytes(40, 30); got != want {
		t.Fatalf("backbuffer gauged at %d bytes, want %d", got, want)
	}
	// Frames without one count it down and free it.
	w.canvas.fs().backdrop = false
	for range backdropFrames {
		w.presentBackdrop(screen, target())
	}
	if w.backbuf != nil || target() != screen {
		t.Fatal("the backbuffer outlived its backdrops")
	}
	if got := framestats.ReadTextures().Backbuffer; got != before {
		t.Fatalf("backbuffer gauged at %d bytes once freed, want %d", got, before)
	}
}

func TestShadowGeometryScaleClipAndSpread(t *testing.T) {
	t.Parallel()
	img := ggfx.NewImage(200, 200)
	defer img.Deallocate()
	c := &Canvas{Image: img, scale: 2}
	s := ShadowStyle{Offset: Pt(3, 4), Blur: 5, Spread: 2, Color: color.Black}
	r := Rct(Pt(20, 20), Sz(40, 30))
	// shown is the pixels of dst the silhouette g is drawn over.
	shown := func(dst *Canvas, g render.Field) image.Rectangle {
		x0, y0, x1, y1, _ := g.Extent(dst.Image.Bounds())
		return image.Rect(int(g.Centre.X+x0), int(g.Centre.Y+y0), int(g.Centre.X+x1), int(g.Centre.Y+y1))
	}
	g, ok := c.shadowGeometry(r, AllCorners(8), s)
	if !ok || shown(c, g) != image.Rect(32, 34, 140, 122) || g.Corners.Radii != [4]float64{20, 20, 20, 20} || g.Feather != 10 {
		t.Fatalf("scaled geometry: %+v", g)
	}
	// Each rounded corner grows with the spread from its own radius, and
	// a square one stays square, as CSS's box-shadow keeps it.
	g, _ = c.shadowGeometry(r, Corners{TopLeft: 8, BottomRight: 3}, s)
	if g.Corners.Radii != [4]float64{20, 0, 10, 0} {
		t.Fatalf("corner radii: %v", g.Corners.Radii)
	}
	clipped := c.Clip(Rct(Pt(25, 25), Sz(20, 20)))
	g, ok = clipped.shadowGeometry(r, AllCorners(8), s)
	if !ok || shown(clipped, g) != image.Rect(50, 50, 90, 90) || g.Centre != Pt(86, 78) {
		t.Fatalf("clipped geometry: %+v", g)
	}
	for _, bad := range []ShadowStyle{{Spread: -30}, {Blur: math.NaN()}, {Offset: Pt(math.Inf(1), 0)}} {
		if _, ok := c.shadowGeometry(r, AllCorners(8), bad); ok {
			t.Fatal("invalid geometry accepted", bad)
		}
	}
}

func TestTransformLayerCoversOnlyWhatShows(t *testing.T) {
	t.Parallel()
	img := ggfx.NewImage(100, 100)
	defer img.Deallocate()
	c := (&Canvas{Image: img}).Clip(Rct(Pt(0, 0), Sz(50, 50)))
	inv, _ := Affine{}.Translate(30, 0).Invert()
	area, ok := c.transformArea(inv)
	if !ok || area != image.Rect(0, 0, 22, 52) {
		t.Fatalf("area %v %v; want the clip moved back, a pixel or two to spare, cut to the window", area, ok)
	}
	inv, _ = Affine{}.Translate(500, 0).Invert()
	if _, ok := c.transformArea(inv); ok {
		t.Fatal("a layer moved wholly out of the clip still shows")
	}
	tg := &target{}
	c.Transform(Affine{}.Translate(500, 0), func(dst *Canvas) { tg.Paint(dst, Rct(Pt(0, 0), Sz(10, 10))) })
	if c.fs().layers.Depth() != 0 || layerCount(c.root()) != 0 {
		t.Fatal("a transform with nothing to show borrowed a layer")
	}
	c.Transform(Affine{}.Translate(30, 0), func(dst *Canvas) { tg.Paint(dst, Rct(Pt(0, 0), Sz(10, 10))) })
	if c.fs().layers.Depth() != 0 || layerCount(c.root()) != 1 {
		t.Fatal("a visible transform did not paint through one returned layer")
	}
	c.root().freeLayers()
}

// These tests check that the parity tracks compose: text under paint
// effects, animation values driving paint effects, and selectable text
// inside the scroll track's sticky headers.

// FadeEdges' ramp is white coverage, alpha-only.
func TestFadeRampIsAlpha(t *testing.T) {
	if f := fadeRamp().Format(); f != ggfx.PixelFormatAlpha {
		t.Fatalf("fade ramp of format %v, want alpha", f)
	}
}

// A Canvas fills a rectangle, a path and a path's vertical ramp with a
// gradient, and a nil one draws nothing without failing.
func TestCanvasFillsGradientsAndToleratesNone(t *testing.T) {
	t.Parallel()
	img := ggfx.NewImage(50, 50)
	defer img.Deallocate()
	c := &Canvas{Image: img}
	c.FillGradientRect(Rct(Pt(0, 0), Sz(10, 10)), SweepGradient(Stops(color.White, color.Black)...))
	var path Path
	path.MoveTo(0, 0)
	path.LineTo(20, 0)
	path.LineTo(0, 20)
	path.Close()
	c.FillGradientPath(&path, Rct(Pt(0, 0), Sz(20, 20)), RadialGradient(Stops(color.White, color.Black)...))
	c.FillPathGradient(&path, Rct(Pt(0, 0), Sz(20, 20)), color.White, color.Black)
	var none *Canvas
	none.FillGradientRoundRect(Rct(Pt(0, 0), Sz(1, 1)), 1, LinearGradient(0, Stops(color.White, color.Black)...))
}

// A region painted under a Canvas transform takes the pointer where the
// transform moved it, in its own coordinates, and not where it was laid
// out.
func TestInputFollowsACanvasTransform(t *testing.T) {
	t.Parallel()
	tg := &target{size: Sz(40, 20)}
	moved := FromFuncs(tg.Layout, func(dst *Canvas, r Rect) {
		dst.Transform(Affine{}.Translate(100, 50), func(dst *Canvas) { tg.Paint(dst, r) })
	})
	p := NewProbe(stack(moved), Sz(300, 200))
	defer p.Close()
	p.Click(Pt(10, 10))
	if len(tg.taps()) != 0 {
		t.Fatal("a click where the target was laid out reached it after it moved")
	}
	p.Click(Pt(110, 60))
	if taps := tg.taps(); len(taps) != 1 || !nearPt(taps[0], Pt(10, 10)) {
		t.Fatalf("taps %v; want one at the target's own (10, 10)", taps)
	}
}

// Transforms nested on a Canvas paint through a layer each, and have given
// every one back once they return.
func TestNestedCanvasTransformsReturnTheirLayers(t *testing.T) {
	t.Parallel()
	img := ggfx.NewImage(100, 100)
	defer img.Deallocate()
	c := &Canvas{Image: img}
	tg := &target{size: Sz(10, 10)}
	c.Transform(Affine{}.Scale(2, 2), func(dst *Canvas) {
		dst.Transform(Affine{}.Translate(10, 0), func(dst *Canvas) { tg.Paint(dst, Rct(Pt(0, 0), Sz(10, 10))) })
	})
	if c.fs().layers.Depth() != 0 || layerCount(c) != 2 {
		t.Fatalf("depth %d with %d layers; want two nested layers, all returned", c.fs().layers.Depth(), layerCount(c))
	}
	c.freeLayers()
}

// An oval clip paints through layers and has given them back once it
// returns.
func TestClipOvalReturnsItsLayer(t *testing.T) {
	t.Parallel()
	img := ggfx.NewImage(100, 100)
	defer img.Deallocate()
	c := &Canvas{Image: img}
	c.ClipOval(Rct(Pt(0, 0), Sz(100, 100)), func(dst *Canvas) { dst.FillRect(Rct(Pt(0, 0), Sz(100, 100)), color.White) })
	if c.fs().layers.Depth() != 0 || layerCount(c) == 0 {
		t.Fatalf("depth %d with %d layers; want layers, all returned", c.fs().layers.Depth(), layerCount(c))
	}
	c.freeLayers()
}

// FadeEdges paints through a layer of r, not of all its canvas holds: a list
// fading out at its foot, painted on the window's canvas, took a layer of
// the whole window.
func TestFadeEdgesLayerCoversR(t *testing.T) {
	t.Parallel()
	img := ggfx.NewImage(1000, 800)
	defer img.Deallocate()
	c := &Canvas{Image: img}
	r := Rct(Pt(10, 700), Sz(200, 60))
	var in image.Rectangle
	c.FadeEdges(r, false, 0, 20, func(dst *Canvas) { in = dst.Image.Bounds() })
	if in != c.physical(r) {
		t.Fatalf("painted into %v; want r, %v", in, c.physical(r))
	}
	c.freeLayers()
	// Outside what c holds, it paints into an invisible canvas (nil Image)
	// through no layer so nothing escapes unfaded onto c.Image.
	var onto *ggfx.Image
	c.FadeEdges(Rct(Pt(2000, 0), Sz(10, 10)), false, 0, 20, func(dst *Canvas) { onto = dst.Image })
	if onto != nil || layerCount(c) != 0 {
		t.Fatalf("outside the canvas: painted into image %v, %d layers; want nil and 0", onto != nil, layerCount(c))
	}
}

func TestEffectsEmptyAreaSingularTransformAndPartialBackdrop(t *testing.T) {
	t.Parallel()
	img := ggfx.NewImage(100, 100)
	defer img.Deallocate()
	c := &Canvas{Image: img}

	// Blur with empty area paints with nil Image and borrows no layer.
	var blurImg *ggfx.Image = img
	c.Blur(Rct(Pt(500, 500), Sz(10, 10)), 2, func(dst *Canvas) { blurImg = dst.Image })
	if blurImg != nil || layerCount(c) != 0 {
		t.Fatalf("offscreen Blur: img=%v layers=%d, want nil and 0", blurImg != nil, layerCount(c))
	}

	// Singular Transform paints with nil Image, inert, and borrows no layer.
	var singImg *ggfx.Image = img
	var singInert bool
	c.Transform(Affine{}.Scale(0, 0), func(dst *Canvas) {
		singImg = dst.Image
		singInert = dst.inert
	})
	if singImg != nil || !singInert || layerCount(c) != 0 {
		t.Fatalf("singular Transform: img=%v inert=%v layers=%d", singImg != nil, singInert, layerCount(c))
	}

	// Transform records transformed bounds in parent scope, and unplaced local
	// child bounds do not pollute the placed parent scope.
	f := c.fs()
	f.startMotion()
	child := FromFuncs(func(Constraints, Env) Size { return Sz(10, 10) }, func(dst *Canvas, r Rect) {
		dst.FillRect(r, color.White)
	})
	host := FromFuncs(func(Constraints, Env) Size { return Sz(10, 10) }, func(dst *Canvas, _ Rect) {
		dst.Transform(Affine{}.Translate(40, 50), func(tDst *Canvas) {
			tDst.Paint(child, Rct(Pt(0, 0), Sz(10, 10)))
		})
	})
	f.openScope(c, Rct(Pt(40, 50), Sz(10, 10)), 0)
	c.Paint(host, Rct(Pt(40, 50), Sz(10, 10)))
	bounds := f.scopes[len(f.scopes)-1].bounds
	f.closeScope(host, 0)
	if bounds.Origin.X < 30 || bounds.Origin.Y < 40 {
		t.Fatalf("parent scope bounds polluted by local coords: %+v", bounds)
	}
	c.freeLayers()

	// Partial frame without backdrop must not decrement backdropTTL.
	screen := ggfx.NewImage(40, 30)
	defer screen.Deallocate()
	w := &Window{}
	w.canvas.fs().backdrop = true
	unreadable := &ggfx.Image{}
	w.presentBackdrop(unreadable, unreadable)
	ttl := w.backdropTTL
	w.canvas.fs().backdrop = false
	back, _ := w.paintTarget(screen, false)
	w.finishBackdrop(screen, back, true)
	if w.backdropTTL != ttl {
		t.Fatalf("partial frame decremented backdropTTL from %d to %d", ttl, w.backdropTTL)
	}
	w.freeBackbuf()
}

func TestTransformBoundsSizeClippingAndPartialStability(t *testing.T) {
	t.Parallel()
	img := ggfx.NewImage(1000, 1000)
	defer img.Deallocate()
	root := &Canvas{Image: img, scale: 1}
	root.fs().logical = Sz(1000, 1000)

	// 1. Small 8x8 arrow rotated 45 deg allocates only a 64x64 (LayerGrid) layer,
	// NOT a 1000x1000 full-window texture!
	arrow := Rct(Pt(200, 300), Sz(8, 8))
	ctr := arrow.Center()
	m := Affine{}.Translate(-ctr.X, -ctr.Y).Rotate(math.Pi/4).Translate(ctr.X, ctr.Y)
	var layerBounds image.Rectangle
	root.TransformBounds(arrow, m, func(dst *Canvas) {
		layerBounds = dst.Image.Bounds()
		dst.FillRect(arrow, color.White)
	})
	if layerBounds != image.Rect(200, 300, 208, 308) {
		t.Fatalf("TransformBounds layer bounds = %v, want (200,300)-(208,308)", layerBounds)
	}
	if layerCount(root) != 1 || root.fs().layers.Depth() != 0 {
		t.Fatalf("layers = %d depth = %d, want 1 and 0", layerCount(root), root.fs().layers.Depth())
	}
	// Verify the pooled backing texture is small (LayerGrid x LayerGrid), not full-window.
	root.fs().layers.FreeAll()

	// 2. Partial-frame stability: transformAreaBounds produces the exact same area
	// on whole frames and on partial damage-clipped frames overlapping the transformed bounds.
	inv, ok := m.Invert()
	if !ok {
		t.Fatal("expected invertible transform")
	}
	wholeArea, wholeOK := root.transformAreaBounds(m, inv, arrow, true)
	partial := root.clipDamage(Rct(Pt(196, 296), Sz(16, 16)))
	partialArea, partialOK := partial.transformAreaBounds(m, inv, arrow, true)
	if !wholeOK || !partialOK || wholeArea != partialArea {
		t.Fatalf("whole area=%v (%v) vs partial area=%v (%v); must match to prevent subpixel shift",
			wholeArea, wholeOK, partialArea, partialOK)
	}

	// 3. Partial damage far from transformed bounds skips layer allocation completely.
	far := root.clipDamage(Rct(Pt(0, 0), Sz(20, 20)))
	var farImg *ggfx.Image = img
	far.TransformBounds(arrow, m, func(dst *Canvas) {
		farImg = dst.Image
	})
	if farImg != nil || layerCount(root) != 0 {
		t.Fatalf("non-overlapping partial TransformBounds: img=%v layers=%d, want nil and 0", farImg != nil, layerCount(root))
	}

	// 4. Empty bounds skips layer allocation while still calling paint with nil Image.
	var emptyImg *ggfx.Image = img
	called := false
	root.TransformBounds(Rect{}, m, func(dst *Canvas) {
		called = true
		emptyImg = dst.Image
	})
	if !called || emptyImg != nil || layerCount(root) != 0 {
		t.Fatalf("empty bounds TransformBounds: called=%v img=%v layers=%d", called, emptyImg != nil, layerCount(root))
	}

	// 5. Identity transform fast-path borrows no layer.
	root.TransformBounds(arrow, Affine{}, func(dst *Canvas) {
		if dst != root {
			t.Fatal("identity TransformBounds did not pass caller Canvas")
		}
	})
	if layerCount(root) != 0 {
		t.Fatalf("identity TransformBounds borrowed %d layers, want 0", layerCount(root))
	}

	// 6. Positioning parity with Transform: hit region registered inside TransformBounds
	// lands at the exact same window rect as Transform.
	root.fs().beginPass(nil)
	var hA, hB hitRegion
	btnA := &target{}
	btnB := &target{}
	root.Transform(m, func(dst *Canvas) { dst.HitPointer(arrow, btnA) })
	hA = root.fs().hits[len(root.fs().hits)-1]
	root.TransformBounds(arrow, m, func(dst *Canvas) { dst.HitPointer(arrow, btnB) })
	hB = root.fs().hits[len(root.fs().hits)-1]
	if hA.rect != hB.rect || hA.full != hB.full {
		t.Fatalf("hit region parity mismatch: Transform=%+v TransformBounds=%+v", hA.rect, hB.rect)
	}
	root.fs().endPass()
	root.freeLayers()
}

// BUG-31 + PERF-10: FadeEdges sanitizes negative/NaN lead & trail, never
// fabricates a non-empty clear rect via Canon() when lead+trail > extent, and
// skips allocating fadeClip when offload is disabled.
func TestFadeEdgesSanitizeClearAndOffloadGuard(t *testing.T) {
	t.Parallel()
	img := ggfx.NewImage(200, 200)
	defer img.Deallocate()

	// Narrow bounds (lead + trail > extent): clear must be empty (not inverted by Canon).
	c := &Canvas{Image: img, window: true}
	c.fs().offloadEnabled = true
	var gotClear image.Rectangle
	var gotFade *fadeClip
	c.FadeEdges(Rct(Pt(10, 10), Sz(20, 40)), true, 15, 15, func(dst *Canvas) {
		gotClear, gotFade = dst.clear, dst.fade
	})
	if !gotClear.Empty() {
		t.Fatalf("narrow FadeEdges clear = %v, want empty", gotClear)
	}
	if gotFade == nil || gotFade.lead != 15 || gotFade.trail != 15 {
		t.Fatalf("offload fadeClip = %+v, want lead=15 trail=15", gotFade)
	}

	// Negative / NaN lead must clamp to 0 and never leak into fadeClip.
	c.FadeEdges(Rct(Pt(10, 10), Sz(100, 40)), true, -12, 20, func(dst *Canvas) {
		gotClear, gotFade = dst.clear, dst.fade
	})
	if gotFade == nil || gotFade.lead != 0 || gotFade.trail != 20 {
		t.Fatalf("negative lead fadeClip = %+v, want lead=0 trail=20", gotFade)
	}
	if gotClear != image.Rect(10, 10, 90, 50) {
		t.Fatalf("negative lead clear = %v, want (10,10)-(90,50)", gotClear)
	}
	c.FadeEdges(Rct(Pt(10, 10), Sz(100, 40)), false, math.NaN(), 20, func(dst *Canvas) {
		gotFade = dst.fade
	})
	if gotFade == nil || gotFade.lead != 0 || gotFade.trail != 20 {
		t.Fatalf("NaN lead fadeClip = %+v, want lead=0 trail=20", gotFade)
	}
	// Both NaN / negative returns directly without borrowing layers.
	c.freeLayers()
	called := false
	c.FadeEdges(Rct(Pt(10, 10), Sz(100, 40)), true, math.NaN(), -5, func(dst *Canvas) {
		called = dst == c
	})
	if !called || layerCount(c) != 0 {
		t.Fatalf("both invalid: called=%v layers=%d", called, layerCount(c))
	}

	// Offload disabled: dst.fade must remain nil (PERF-10).
	c.fs().offloadEnabled = false
	c.FadeEdges(Rct(Pt(10, 10), Sz(100, 40)), true, 10, 10, func(dst *Canvas) {
		gotFade = dst.fade
	})
	if gotFade != nil {
		t.Fatalf("offload disabled allocated fadeClip %+v, want nil", gotFade)
	}
	c.freeLayers()
}

// BUG-38: FadeEdges at fractional boundaries must cover the full cross-axis
// and clear any subpixel fringe between area's integer edges and r's fractional
// edges, while emitting no extra clear strip on integer boundaries.
func TestFadeEdgesFractionalBoundaryNoUnfadedFringe(t *testing.T) {
	t.Parallel()
	img := ggfx.NewImage(200, 200)
	defer img.Deallocate()

	// Integer-aligned boundaries emit no extra fringe clear strip.
	intArea := image.Rect(10, 10, 70, 40)
	for _, horiz := range []bool{true, false} {
		if _, _, _, _, ok := fadeEdgeClearStrip(intArea, horiz, 10, false); ok {
			t.Fatalf("horiz=%v: unexpected leading clear strip on integer boundary", horiz)
		}
		stop := float64(xutilPickInt(horiz, intArea.Max.X, intArea.Max.Y))
		if _, _, _, _, ok := fadeEdgeClearStrip(intArea, horiz, stop, true); ok {
			t.Fatalf("horiz=%v: unexpected trailing clear strip on integer boundary", horiz)
		}
	}

	// Fractional boundaries in both axes & scales cover [area.Min, startPx] and
	// [stopPx, area.Max] across the full cross-axis of area.
	for _, scale := range []float64{1, 1.25, 1.5} {
		c := &Canvas{Image: img, scale: scale}
		for _, horiz := range []bool{true, false} {
			for _, frac := range []float64{0.3, 0.5, 0.7} {
				r := Rct(Pt(10+frac, 10+frac), Sz(40.6, 30.6))
				area := c.physical(r).Intersect(img.Bounds())
				startPx := c.px(r.Origin.X)
				stopPx := c.px(r.Origin.X + r.Size.W)
				if !horiz {
					startPx = c.px(r.Origin.Y)
					stopPx = c.px(r.Origin.Y + r.Size.H)
				}
				if float64(xutilPickInt(horiz, area.Min.X, area.Min.Y)) < startPx {
					cx, cy, cw, ch, ok := fadeEdgeClearStrip(area, horiz, startPx, false)
					if !ok {
						t.Fatalf("scale=%g horiz=%v frac=%g: missing leading fringe clear strip", scale, horiz, frac)
					}
					if horiz {
						if cx != float64(area.Min.X) || cx+cw != startPx || cy != float64(area.Min.Y) || ch != float64(area.Dy()) {
							t.Fatalf("horiz leading strip (%g,%g,%g,%g) mismatch area=%v startPx=%g", cx, cy, cw, ch, area, startPx)
						}
					} else {
						if cy != float64(area.Min.Y) || cy+ch != startPx || cx != float64(area.Min.X) || cw != float64(area.Dx()) {
							t.Fatalf("vert leading strip (%g,%g,%g,%g) mismatch area=%v startPx=%g", cx, cy, cw, ch, area, startPx)
						}
					}
				}
				if stopPx < float64(xutilPickInt(horiz, area.Max.X, area.Max.Y)) {
					cx, cy, cw, ch, ok := fadeEdgeClearStrip(area, horiz, stopPx, true)
					if !ok {
						t.Fatalf("scale=%g horiz=%v frac=%g: missing trailing fringe clear strip", scale, horiz, frac)
					}
					if horiz {
						if cx != stopPx || cx+cw != float64(area.Max.X) || cy != float64(area.Min.Y) || ch != float64(area.Dy()) {
							t.Fatalf("horiz trailing strip (%g,%g,%g,%g) mismatch area=%v stopPx=%g", cx, cy, cw, ch, area, stopPx)
						}
					} else {
						if cy != stopPx || cy+ch != float64(area.Max.Y) || cx != float64(area.Min.X) || cw != float64(area.Dx()) {
							t.Fatalf("vert trailing strip (%g,%g,%g,%g) mismatch area=%v stopPx=%g", cx, cy, cw, ch, area, stopPx)
						}
					}
				}
				// Exercise end-to-end FadeEdges cleanly with no leaked layers.
				c.FadeEdges(r, horiz, 12, 12, func(in *Canvas) {
					in.FillRect(r.Grow(2), color.White)
				})
				if c.fs().layers.Depth() != 0 {
					t.Fatalf("leaked layer depth %d", c.fs().layers.Depth())
				}
			}
		}
		c.freeLayers()
	}
}

func xutilPickInt(cond bool, a, b int) int {
	if cond {
		return a
	}
	return b
}

// PERF-10: Blur clipped completely outside c.Image.Bounds() (while still inside
// root image bounds) must cull without borrowing a layer.
func TestBlurOffscreenClippedCulled(t *testing.T) {
	t.Parallel()
	img := ggfx.NewImage(200, 200)
	defer img.Deallocate()
	root := &Canvas{Image: img}
	clipped := root.Clip(Rct(Pt(0, 0), Sz(20, 20)))
	var gotImg *ggfx.Image = img
	clipped.Blur(Rct(Pt(80, 80), Sz(30, 30)), 4, func(dst *Canvas) {
		gotImg = dst.Image
	})
	if gotImg != nil || layerCount(root) != 0 {
		t.Fatalf("clipped offscreen Blur: img=%v layers=%d; want nil and 0", gotImg != nil, layerCount(root))
	}
}

// BUG-32: Canvas.enter saves/clears layoutClip when entering a transformed
// space so visible transformed widgets are not falsely hidden and nested local
// clips are not corrupted by pre-transform coordinates.
func TestTransformEnterLayoutClipSpaceAware(t *testing.T) {
	t.Parallel()
	var visHidden, offHidden bool
	var nestedClip Rect
	var nestedHas bool

	visChild := FromFuncs(func(cs Constraints, _ Env) Size { return cs.Max() }, func(dst *Canvas, r Rect) {
		visHidden = dst.fs().hiddenDepth > 0
		sub := dst.Clip(Rct(Pt(0, 0), Sz(50, 50)))
		nestedClip, nestedHas = sub.enclosingLayoutClip()
	})
	offChild := FromFuncs(func(cs Constraints, _ Env) Size { return cs.Max() }, func(dst *Canvas, r Rect) {
		offHidden = dst.fs().hiddenDepth > 0
	})

	p := NewProbe(FromFuncs(
		func(cs Constraints, _ Env) Size { return cs.Max() },
		func(dst *Canvas, _ Rect) {
			// Outer layout clip is [100,100)-(200,200). Translate(100,100)
			// maps local (0,0)-(50,50) right inside the clip, and local
			// (200,0)-(250,50) outside the clip.
			outer := dst.Clip(Rct(Pt(100, 100), Sz(100, 100)))
			outer.Transform(Affine{}.Translate(100, 100), func(tDst *Canvas) {
				tDst.Paint(visChild, Rct(Pt(0, 0), Sz(50, 50)))
				tDst.Paint(offChild, Rct(Pt(200, 0), Sz(50, 50)))
			})
		},
	), Sz(400, 400))
	defer p.Close()
	p.Frame()

	if visHidden {
		t.Fatal("visible transformed child was falsely marked hidden by pre-transform layoutClip")
	}
	if !offHidden {
		t.Fatal("off-clip transformed child should be marked hidden")
	}
	if !nestedHas || nestedClip != Rct(Pt(0, 0), Sz(50, 50)) {
		t.Fatalf("nested layoutClip inside Transform = (%v, %v), want ({0 0 50 50}, true)", nestedClip, nestedHas)
	}
}
