package pixeltest_test

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/dev/uitest"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// painter is a widget that fills what it is given and paints as it says.
type painter func(dst *ggui.Canvas, r ggui.Rect)

func (painter) Layout(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Max() }
func (p painter) Paint(dst *ggui.Canvas, r ggui.Rect)           { p(dst, r) }

// paintedAlpha is what paint draws over a transparent size, as the alpha of
// each device pixel from 0 to 1.
func paintedAlpha(size ggui.Size, scale float64, w ggui.Widget) (alpha func(x, y int) float64, b image.Rectangle) {
	p := ggui.NewProbe(w, size)
	defer p.Close()
	img := uitest.Render(p, size, scale)
	return func(x, y int) float64 { return float64(img.RGBAAt(x, y).A) / 255 }, img.Bounds()
}

// cornerInside reports whether the device point x, y is within r with its
// corners rounded by radii, from the top left clockwise, along the
// superellipse of exponent n: the shape itself, with no distance to it.
func cornerInside(x, y float64, r image.Rectangle, radii [4]float64, n float64) bool {
	x0, y0, x1, y1 := float64(r.Min.X), float64(r.Min.Y), float64(r.Max.X), float64(r.Max.Y)
	if x < x0 || x > x1 || y < y0 || y > y1 {
		return false
	}
	// The corner whose box the point is in, and how far into the box it
	// lies from the box's inner corner, where the curve is centred.
	cx, cy := (x0+x1)/2, (y0+y1)/2
	var radius, dx, dy float64
	switch {
	case x < cx && y < cy:
		radius = radii[0]
		dx, dy = x0+radius-x, y0+radius-y
	case x >= cx && y < cy:
		radius = radii[1]
		dx, dy = x-(x1-radius), y0+radius-y
	case x >= cx && y >= cy:
		radius = radii[2]
		dx, dy = x-(x1-radius), y-(y1-radius)
	default:
		radius = radii[3]
		dx, dy = x0+radius-x, y-(y1-radius)
	}
	if dx <= 0 || dy <= 0 {
		return true
	}
	return math.Pow(dx, n)+math.Pow(dy, n) <= math.Pow(radius, n)
}

// cornerCoverage is how much of the device pixel at x, y the shape covers,
// from a grid of samples across it.
func cornerCoverage(x, y int, r image.Rectangle, radii [4]float64, n float64) float64 {
	const grid = 8
	in := 0
	for j := range grid {
		for i := range grid {
			if cornerInside(float64(x)+(float64(i)+.5)/grid, float64(y)+(float64(j)+.5)/grid, r, radii, n) {
				in++
			}
		}
	}
	return float64(in) / (grid * grid)
}

// A rounded rectangle is drawn from a distance to its outline that the
// shader computes, exactly for a circle's arc and approximately for a
// superellipse's. Whatever the shape and whichever corner, what is drawn is
// the shape itself: each pixel covered as far as the shape covers it, and
// the whole of it the shape's area.
func TestRoundedCornersDrawTheShapeTheyName(t *testing.T) {
	size := ggui.Sz(120, 90)
	rect := ggui.Rct(ggui.Pt(10, 10), ggui.Sz(100, 70))
	for _, tc := range []struct {
		name     string
		shape    ggui.CornerShape
		exponent float64
		corners  ggui.Corners
	}{
		{"round", ggui.CornerRound, 2, ggui.AllCorners(24)},
		{"squircle", ggui.CornerSquircle, 4, ggui.AllCorners(24)},
		{"squircle pill", ggui.CornerSquircle, 4, ggui.AllCorners(999)},
		{"superellipse(3)", ggui.Superellipse(3), 8, ggui.AllCorners(30)},
		{"a bubble's corners", ggui.CornerSquircle, 4, ggui.Corners{TopLeft: 27, TopRight: 27, BottomRight: 8, BottomLeft: 27}},
		{"round, top only", ggui.CornerRound, 2, ggui.Corners{TopLeft: 16, TopRight: 16}},
		{"one corner", ggui.CornerSquircle, 4, ggui.Corners{BottomLeft: 35}},
	} {
		for _, scale := range []float64{1, 2} {
			alpha, b := paintedAlpha(size, scale, painter(func(dst *ggui.Canvas, _ ggui.Rect) {
				dst.WithCornerShape(tc.shape).FillRounded(rect, tc.corners, color.White)
			}))
			device := image.Rect(int(rect.Origin.X*scale), int(rect.Origin.Y*scale), int((rect.Origin.X+rect.Size.W)*scale), int((rect.Origin.Y+rect.Size.H)*scale))
			most := float64(min(device.Dx(), device.Dy())) / 2
			var radii [4]float64
			for i, r := range [4]float64{tc.corners.TopLeft, tc.corners.TopRight, tc.corners.BottomRight, tc.corners.BottomLeft} {
				radii[i] = min(r*scale, most)
			}
			var drawn, want, worst float64
			var wx, wy int
			for y := b.Min.Y; y < b.Max.Y; y++ {
				for x := b.Min.X; x < b.Max.X; x++ {
					got, ref := alpha(x, y), cornerCoverage(x, y, device, radii, tc.exponent)
					drawn, want = drawn+got, want+ref
					if d := math.Abs(got - ref); d > worst {
						worst, wx, wy = d, x, y
					}
				}
			}
			// An edge antialiased from its distance and one sampled across
			// the pixel differ by a fraction of a pixel's coverage; a
			// different curve differs by whole pixels along the corner.
			if worst > 0.2 {
				t.Errorf("%s at scale %v: pixel %d,%d is covered %.2f off the shape", tc.name, scale, wx, wy, worst)
			}
			if d := math.Abs(drawn-want) / want; d > 0.002 {
				t.Errorf("%s at scale %v: drew an area of %.1f px, the shape's is %.1f", tc.name, scale, drawn, want)
			}
		}
	}
}

// A squircle of the same radius hugs its corner closer than a circle's arc
// does, so the two must not be mistaken for each other by the test above:
// along the corner's diagonal there are pixels only the squircle covers.
func TestASquircleCoversMoreOfItsCornerThanACircle(t *testing.T) {
	size := ggui.Sz(100, 100)
	draw := func(shape ggui.CornerShape) func(x, y int) float64 {
		alpha, _ := paintedAlpha(size, 1, painter(func(dst *ggui.Canvas, r ggui.Rect) {
			dst.WithCornerShape(shape).FillRoundRect(r, 40, color.White)
		}))
		return alpha
	}
	round, squircle := draw(ggui.CornerRound), draw(ggui.CornerSquircle)
	// The arc crosses the diagonal 40(√2-1) ≈ 16.6 px from the corner, at
	// x = y ≈ 11.7; the squircle 40(√2-2^¼) ≈ 9 px from it, at x = y ≈ 6.4.
	if round(9, 9) != 0 || squircle(9, 9) != 1 {
		t.Fatalf("at 9,9 the circle covers %.2f and the squircle %.2f, want 0 and 1", round(9, 9), squircle(9, 9))
	}
	if round(50, 50) != 1 || squircle(50, 50) != 1 || round(0, 0) != 0 || squircle(0, 0) != 0 {
		t.Fatal("the middle is not filled or the corner is")
	}
}

// Everything a surface is built from keeps one silhouette: a border's outer
// edge is the outline its fill is filled to, and a gradient, a clip, a hard
// shadow and a backdrop are cut to that outline too, in every shape and
// with every corner its own. A border that ran a different curve from its
// fill would let the fill show past it along the corner.
func TestTheLayersOfARoundedSurfaceShareOneOutline(t *testing.T) {
	size := ggui.Sz(96, 72)
	rect := ggui.Rct(ggui.Pt(8, 8), ggui.Sz(80, 56))
	white := ggui.LinearGradient(0, ggui.Stops(color.White, color.White)...)
	for _, tc := range []struct {
		name    string
		shape   ggui.CornerShape
		corners ggui.Corners
	}{
		{"round", ggui.CornerRound, ggui.AllCorners(18)},
		{"squircle", ggui.CornerSquircle, ggui.AllCorners(18)},
		{"squircle, each corner its own", ggui.CornerSquircle, ggui.Corners{TopLeft: 27, TopRight: 20, BottomRight: 6, BottomLeft: 27}},
		{"round, each corner its own", ggui.CornerRound, ggui.Corners{TopLeft: 4, BottomRight: 24}},
	} {
		for _, scale := range []float64{1, 1.5} {
			draw := func(paint func(dst *ggui.Canvas)) func(x, y int) float64 {
				alpha, _ := paintedAlpha(size, scale, painter(func(dst *ggui.Canvas, _ ggui.Rect) { paint(dst.WithCornerShape(tc.shape)) }))
				return alpha
			}
			fill := draw(func(dst *ggui.Canvas) { dst.FillRounded(rect, tc.corners, color.White) })
			layers := map[string]func(x, y int) float64{
				"gradient": draw(func(dst *ggui.Canvas) { dst.FillGradientRounded(rect, tc.corners, white) }),
				"clip": draw(func(dst *ggui.Canvas) {
					dst.ClipRounded(rect, tc.corners, func(in *ggui.Canvas) { in.FillRect(rect, color.White) })
				}),
				"hard shadow": draw(func(dst *ggui.Canvas) { dst.ShadowRounded(rect, tc.corners, ggui.ShadowStyle{Color: color.White}) }),
			}
			const border = 3
			stroke := draw(func(dst *ggui.Canvas) { dst.StrokeRounded(rect, tc.corners, border, color.White) })
			w, h := int(math.Ceil(size.W*scale)), int(math.Ceil(size.H*scale))
			for y := range h {
				for x := range w {
					want := fill(x, y)
					for name, layer := range layers {
						if got := layer(x, y); math.Abs(got-want) > 0.02 {
							t.Fatalf("%s at scale %v: the %s covers %d,%d by %.3f, the fill by %.3f", tc.name, scale, name, x, y, got, want)
						}
					}
					// Where the fill thins out is its outer edge, and the
					// border's is the same edge.
					if want < 1 {
						if got := stroke(x, y); math.Abs(got-want) > 0.02 {
							t.Fatalf("%s at scale %v: the border covers %d,%d by %.3f, the fill by %.3f", tc.name, scale, x, y, got, want)
						}
					}
				}
			}
			// The border is a band: nothing is drawn in the middle.
			if got := stroke(w/2, h/2); got != 0 {
				t.Fatalf("%s at scale %v: the border fills the middle by %.3f", tc.name, scale, got)
			}
		}
	}
}

// A border is as wide as it is asked to be all the way round, corners
// included: its inner edge runs that far inside the outline.
func TestABorderIsItsWidthAlongStraightEdgesAndRoundCorners(t *testing.T) {
	size := ggui.Sz(100, 100)
	const border, radius = 6.0, 30.0
	for _, shape := range []ggui.CornerShape{ggui.CornerRound, ggui.CornerSquircle} {
		alpha, _ := paintedAlpha(size, 1, painter(func(dst *ggui.Canvas, r ggui.Rect) {
			dst.WithCornerShape(shape).StrokeRoundRect(r, radius, border, color.White)
		}))
		// Across the top edge, and along the corner's diagonal, the ink
		// adds up to the border's width.
		across := 0.0
		for y := range 50 {
			across += alpha(50, y)
		}
		if math.Abs(across-border) > 0.05 {
			t.Errorf("shape %v: the top edge is %.2f px of border, want %v", shape, across, border)
		}
		diagonal := 0.0
		for i := range 50 {
			diagonal += alpha(i, i) * math.Sqrt2
		}
		if math.Abs(diagonal-border) > 0.6 {
			t.Errorf("shape %v: the corner is %.2f px of border along its diagonal, want %v", shape, diagonal, border)
		}
	}
}

// A subtree's corner shape is its Env's, which is how a theme turns every
// surface below it into a squircle with no widget asking: a Box draws the
// shape, and a circle stays a circle.
func TestTheEnvNamesTheShapeCornersAreRoundedIn(t *testing.T) {
	size := ggui.Sz(100, 100)
	box := func() ggui.Widget { return widget.EmptyBox().Size(100, 100).Radius(40).Fill(color.White) }
	plain, _ := paintedAlpha(size, 1, box())
	themed, _ := paintedAlpha(size, 1, ggui.Provide(ggui.CornerShapeKey, ggui.CornerSquircle, box()))
	if plain(9, 9) != 0 || themed(9, 9) != 1 {
		t.Fatalf("at 9,9 a Box covers %.2f and one under a squircle Env %.2f, want 0 and 1", plain(9, 9), themed(9, 9))
	}
	circle, _ := paintedAlpha(size, 1, ggui.Provide(ggui.CornerShapeKey, ggui.CornerSquircle, painter(func(dst *ggui.Canvas, r ggui.Rect) {
		dst.FillCircle(r.Center(), 50, color.White)
	})))
	// The circle crosses its diagonal at x = y ≈ 14.6.
	if circle(11, 11) != 0 || circle(18, 18) != 1 {
		t.Fatalf("a circle under a squircle Env covers 11,11 by %.2f and 18,18 by %.2f, want 0 and 1", circle(11, 11), circle(18, 18))
	}
	// A widget's own shape wins over the Env's for what it draws.
	own, _ := paintedAlpha(size, 1, ggui.Provide(ggui.CornerShapeKey, ggui.CornerSquircle, painter(func(dst *ggui.Canvas, r ggui.Rect) {
		dst.WithCornerShape(ggui.CornerRound).FillRoundRect(r, 40, color.White)
	})))
	if own(9, 9) != 0 {
		t.Fatalf("a Canvas told to round corners covers 9,9 by %.2f under a squircle Env", own(9, 9))
	}
}

// A theme's CornerShape reaches the controls drawn under it with nothing
// asked of them: a button's corner under a squircle theme covers what a
// round one leaves bare, and its middle is the same button.
func TestAThemeRoundsItsControlsInItsCornerShape(t *testing.T) {
	size := ggui.Sz(120, 60)
	button := func(shape ggui.CornerShape) (func(x, y int) color.RGBA, image.Rectangle) {
		th := theme.Dark()
		th.Radius, th.CornerShape = 18, shape
		w := theme.ProvideStatic(th, widget.Box(ui.Button("Send", func(ggui.UI) {})).Size(size.W, size.H))
		p := ggui.NewProbe(w, size)
		defer p.Close()
		img := uitest.Render(p, size, 2)
		return img.RGBAAt, img.Bounds()
	}
	round, b := button(ggui.CornerRound)
	squircle, _ := button(ggui.CornerSquircle)
	differ, first := 0, image.Point{}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if round(x, y) != squircle(x, y) {
				if differ == 0 {
					first = image.Pt(x, y)
				}
				differ++
			}
		}
	}
	if differ == 0 {
		t.Fatal("a button is drawn alike under a round theme and a squircle one")
	}
	// What differs is the corners alone: the first pixel that does is
	// within the button's radius of one of its corners, not along an edge.
	if got := squircle(first.X, first.Y); got.A == 0 {
		t.Fatalf("the squircle leaves %v bare where the circle covers it: a squircle covers more of a corner, not less", first)
	}
}

// A Box rounds each corner by its own radius in every layer it paints: the
// child it clips, and the fill, gradient, border and shadow under it, keep
// to the same four corners.
func TestABoxKeepsEachCornersRadiusThroughItsLayers(t *testing.T) {
	size := ggui.Sz(100, 60)
	corners := ggui.Corners{TopLeft: 27, TopRight: 27, BottomRight: 8, BottomLeft: 27}
	rect := image.Rect(0, 0, 100, 60)
	radii := [4]float64{27, 27, 8, 27}
	white := ggui.LinearGradient(0, ggui.Stops(color.White, color.White)...)
	for name, box := range map[string]*widget.BoxWidget{
		"clipped child": widget.Box(widget.EmptyBox().Fill(color.White)).Corners(corners).Clip(),
		"fill":          widget.EmptyBox().Corners(corners).Fill(color.White),
		"gradient":      widget.EmptyBox().Corners(corners).Gradient(white),
		"border":        widget.EmptyBox().Corners(corners).Border(30, color.White),
		"shadow":        widget.EmptyBox().Corners(corners).Shadow(ggui.ShadowStyle{Color: color.White}),
	} {
		alpha, _ := paintedAlpha(size, 1, box.Size(size.W, size.H))
		for y := range 60 {
			for x := range 100 {
				if got, want := alpha(x, y), cornerCoverage(x, y, rect, radii, 2); math.Abs(got-want) > 0.2 {
					t.Fatalf("%s: pixel %d,%d is covered %.2f, the shape covers it %.2f", name, x, y, got, want)
				}
			}
		}
	}
}

// A dashed border is its solid one with gaps: its dashes lie in the band
// the solid border fills, round corners of any radius in whatever shape the
// Env rounds them in, and fill the band's width for as much of the way
// round as dashes are of dashes and gaps.
func TestADashedBorderLiesInTheBandItsSolidOneFills(t *testing.T) {
	size := ggui.Sz(140, 100)
	corners := ggui.Corners{TopLeft: 36, TopRight: 30, BottomRight: 8}
	border := func() *widget.BoxWidget {
		return widget.EmptyBox().Size(120, 80).Corners(corners).Border(4, color.White)
	}
	for _, scale := range []float64{1, 2} {
		for _, shape := range []ggui.CornerShape{ggui.CornerRound, ggui.CornerSquircle} {
			in := func(w ggui.Widget) ggui.Widget {
				return ggui.Provide(ggui.CornerShapeKey, shape, widget.Padding(w, 10))
			}
			solid, b := paintedAlpha(size, scale, in(border()))
			dashed, _ := paintedAlpha(size, scale, in(border().Dashed(9, 6)))
			var whole, part float64
			for y := b.Min.Y; y < b.Max.Y; y++ {
				for x := b.Min.X; x < b.Max.X; x++ {
					// The dashes are a path's and the border a distance
					// field's, which antialias the one edge up to a
					// quarter of a pixel's coverage apart. A dash off the
					// band by a pixel covers one the band does not.
					if dashed(x, y) > solid(x, y)+0.3 {
						t.Fatalf("shape %v at scale %v: a dash covers %.2f of the pixel at %d, %d, of which the solid border covers %.2f",
							shape, scale, dashed(x, y), x, y, solid(x, y))
					}
					whole += solid(x, y)
					part += dashed(x, y)
				}
			}
			if got, want := part/whole, 9.0/15; math.Abs(got-want) > 0.01 {
				t.Fatalf("shape %v at scale %v: the dashes cover %.3f of the border, want %.3f", shape, scale, got, want)
			}
		}
	}
}

// A circle outlined is a circle under every shape, as one filled is: the
// ring a squircle theme draws is the ring a round one does, pixel for pixel,
// and a ProgressRing's track is round under the arc that moves along it.
func TestAnOutlinedCircleIsACircleUnderEveryShape(t *testing.T) {
	size := ggui.Sz(60, 60)
	for name, w := range map[string]func() ggui.Widget{
		"ring": func() ggui.Widget {
			return painter(func(dst *ggui.Canvas, _ ggui.Rect) { dst.StrokeCircle(ggui.Pt(30, 30), 24, 3, color.White) })
		},
		"progress track": func() ggui.Widget {
			return ui.ProgressRing(ggui.Const(0.0)).Size(60).Stroke(4).Track(color.White)
		},
	} {
		draw := func(shape ggui.CornerShape) func(x, y int) float64 {
			alpha, _ := paintedAlpha(size, 2, ggui.Provide(ggui.CornerShapeKey, shape, w()))
			return alpha
		}
		round, squircle := draw(ggui.CornerRound), draw(ggui.CornerSquircle)
		for y := range 120 {
			for x := range 120 {
				if round(x, y) != squircle(x, y) {
					t.Fatalf("%s: at %d,%d a squircle theme covers %.2f and a round one %.2f", name, x, y, squircle(x, y), round(x, y))
				}
			}
		}
		// Along the diagonal, past the circle, where a squircle's would reach.
		if c := round(14, 14); c != 0 {
			t.Fatalf("%s: the corner is covered %.2f", name, c)
		}
	}
}
func (painter) GGUIWidget(widgetseal.Token) {}
