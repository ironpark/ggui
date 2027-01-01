package pixeltest_test

import (
	"image"
	"image/color"
	"math"
	"testing"

	"golang.org/x/image/font/gofont/gomono"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/dev/uitest"
	"github.com/ironpark/ggui/widget"
)

func colorClose(got color.RGBA, want color.NRGBA, tol int) bool {
	diff := func(a, b uint8) int {
		d := int(a) - int(b)
		if d < 0 {
			return -d
		}
		return d
	}
	return diff(got.R, want.R) <= tol &&
		diff(got.G, want.G) <= tol &&
		diff(got.B, want.B) <= tol &&
		diff(got.A, want.A) <= tol
}

// TestLinearGradientToCorners verifies that LinearGradientTo chooses its angle
// from the target Rect's aspect ratio (CSS "to <corner>" semantics): the start
// and end colors land on the opposite corners and the 50% midpoint runs through
// the other two corners, even on strongly non-square rectangles and at 2x scale.
func TestLinearGradientToCorners(t *testing.T) {
	red := color.NRGBA{255, 0, 0, 255}
	green := color.NRGBA{0, 255, 0, 255}
	blue := color.NRGBA{0, 0, 255, 255}

	cases := []struct {
		name           string
		size           ggui.Size
		scale          float64
		dx, dy         float64
		tl, tr, bl, br color.NRGBA
	}{
		{"wide-br-1x", ggui.Sz(200, 40), 1, 1, 1, red, green, green, blue},
		{"wide-br-2x", ggui.Sz(200, 40), 2, 1, 1, red, green, green, blue},
		{"tall-br-1x", ggui.Sz(40, 200), 1, 1, 1, red, green, green, blue},
		{"wide-bl-1x", ggui.Sz(200, 40), 1, -1, 1, green, red, blue, green},
		{"wide-tr-1x", ggui.Sz(200, 40), 1, 1, -1, green, blue, red, green},
		{"wide-tl-1x", ggui.Sz(200, 40), 1, -1, -1, blue, green, green, red},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := ggui.LinearGradientTo(tc.dx, tc.dy, ggui.Stops(red, green, blue)...)
			p := ggui.NewProbe(widget.EmptyBox().Size(tc.size.W, tc.size.H).Gradient(g), tc.size)
			defer p.Close()
			img := uitest.Render(p, tc.size, tc.scale)
			b := img.Bounds()
			// Sample 1 device pixel inside each corner.
			pts := []struct {
				label string
				x, y  int
				want  color.NRGBA
			}{
				{"TL", b.Min.X + 1, b.Min.Y + 1, tc.tl},
				{"TR", b.Max.X - 2, b.Min.Y + 1, tc.tr},
				{"BL", b.Min.X + 1, b.Max.Y - 2, tc.bl},
				{"BR", b.Max.X - 2, b.Max.Y - 2, tc.br},
			}
			for _, pt := range pts {
				got := img.RGBAAt(pt.x, pt.y)
				if !colorClose(got, pt.want, 25) {
					t.Errorf("%s at (%d,%d) = %v, want close to %v", pt.label, pt.x, pt.y, got, pt.want)
				}
			}
		})
	}
}

// TestLinearGradientRepeatAndOffset verifies tiling at a logical pixel length,
// positive/negative/large phase offsets, HiDPI scaling, and non-repeating offset
// clamping.
func TestLinearGradientRepeatAndOffset(t *testing.T) {
	red := color.NRGBA{255, 0, 0, 255}
	blue := color.NRGBA{0, 0, 255, 255}
	size := ggui.Sz(200, 20)

	renderGrad := func(g ggui.Gradient, scale float64) *image.RGBA {
		p := ggui.NewProbe(widget.EmptyBox().Size(size.W, size.H).Gradient(g), size)
		defer p.Close()
		return uitest.Render(p, size, scale)
	}

	// Repeating every 40 logical pixels across 200 logical pixels produces 5 identical cycles.
	for _, scale := range []float64{1, 2} {
		img := renderGrad(ggui.LinearGradient(0, ggui.Stops(red, blue)...).Repeat(40), scale)
		y := int(10 * scale)
		for cycle := range 5 {
			startX := int(float64(cycle*40+2) * scale)
			endX := int(float64(cycle*40+38) * scale)
			cStart := img.RGBAAt(startX, y)
			cEnd := img.RGBAAt(endX, y)
			if cStart.R < 200 || cStart.B > 60 {
				t.Fatalf("scale=%.0f cycle %d start (%d,%d) = %v, want red", scale, cycle, startX, y, cStart)
			}
			if cEnd.B < 200 || cEnd.R > 60 {
				t.Fatalf("scale=%.0f cycle %d end (%d,%d) = %v, want blue", scale, cycle, endX, y, cEnd)
			}
		}
	}

	// Offset(+20) moves stop 0 forward to x=20; -20 and +1_000_020 wrap to the
	// exact same visual pattern without float32 precision loss.
	shifted20 := renderGrad(ggui.LinearGradient(0, ggui.Stops(red, blue)...).Repeat(40).Offset(20), 1)
	if c := shifted20.RGBAAt(22, 10); c.R < 200 || c.B > 60 {
		t.Fatalf("offset +20 at x=22: %v, want red (stop 0 shifted right by 20)", c)
	}
	if c := shifted20.RGBAAt(18, 10); c.B < 200 || c.R > 60 {
		t.Fatalf("offset +20 at x=18: %v, want blue (previous cycle tail)", c)
	}
	for _, off := range []float64{-20, 1_000_020} {
		other := renderGrad(ggui.LinearGradient(0, ggui.Stops(red, blue)...).Repeat(40).Offset(off), 1)
		for x := range 200 {
			a, b := shifted20.RGBAAt(x, 10), other.RGBAAt(x, 10)
			if !colorClose(a, color.NRGBA(b), 2) {
				t.Fatalf("offset %v pixel x=%d = %v, want %v (same as +20)", off, x, b, a)
			}
		}
	}

	// Non-repeating Offset(+100) on 200px width clamps [0..100] to red and blends [100..200] to mid-purple.
	clamped := renderGrad(ggui.LinearGradient(0, ggui.Stops(red, blue)...).Offset(100), 1)
	for _, x := range []int{5, 50, 95} {
		if c := clamped.RGBAAt(x, 10); !colorClose(c, red, 4) {
			t.Fatalf("non-repeating offset +100 at x=%d = %v, want clamped red", x, c)
		}
	}
	if c := clamped.RGBAAt(198, 10); c.R < 100 || c.B < 100 {
		t.Fatalf("non-repeating offset +100 at x=198 = %v, want ~50%% blend of red and blue", c)
	}

	// LinearGradientTo(1, 1) composed with Repeat+Offset keeps stripes parallel
	// to the BL-TR diagonal on a non-square box: pixel centers (197.5, 0.5),
	// (97.5, 20.5), and (2.5, 39.5) all satisfy x/200 + y/40 = 1, so they share
	// the exact same phase and color.
	diagSize := ggui.Sz(200, 40)
	diagGrad := ggui.LinearGradientTo(1, 1, ggui.Stops(red, blue, red)...).Repeat(20).Offset(5)
	dp := ggui.NewProbe(widget.EmptyBox().Size(diagSize.W, diagSize.H).Gradient(diagGrad), diagSize)
	defer dp.Close()
	diagImg := uitest.Render(dp, diagSize, 1)
	tr := diagImg.RGBAAt(197, 0)
	mid := diagImg.RGBAAt(97, 20)
	bl := diagImg.RGBAAt(2, 39)
	if !colorClose(tr, color.NRGBA(mid), 4) || !colorClose(tr, color.NRGBA(bl), 4) {
		t.Fatalf("LinearGradientTo+Repeat+Offset diagonal iso-line mismatch: TR=%v MID=%v BL=%v", tr, mid, bl)
	}
}

// TestRadialGradientRepeatAndOffset verifies concentric tiling and outward shift.
func TestRadialGradientRepeatAndOffset(t *testing.T) {
	red := color.NRGBA{255, 0, 0, 255}
	blue := color.NRGBA{0, 0, 255, 255}
	size := ggui.Sz(120, 120)

	g := ggui.RadialGradient(ggui.Stops(red, blue, red)...).Repeat(20).Offset(5)
	p := ggui.NewProbe(widget.EmptyBox().Size(size.W, size.H).Gradient(g), size)
	defer p.Close()
	img := uitest.Render(p, size, 1)

	// Center is at (60, 60). With Repeat(20) and Offset(5), red rings land at
	// r = 5, 25, 45 and blue rings land at r = 15, 35, 55.
	for _, r := range []int{5, 25, 45} {
		c := img.RGBAAt(60+r, 60)
		if c.R < 200 || c.B > 60 {
			t.Fatalf("radial red ring at r=%d: %v, want red", r, c)
		}
	}
	for _, r := range []int{15, 35, 55} {
		c := img.RGBAAt(60+r, 60)
		if c.B < 200 || c.R > 60 {
			t.Fatalf("radial blue ring at r=%d: %v, want blue", r, c)
		}
	}
}

// TestGradientToAndRepeatOnTextAndPath confirms that Text.Gradient, RichText
// spans, and Canvas.FillGradientPath all inherit LinearGradientTo, Repeat, and
// Offset without extra layers.
func TestGradientToAndRepeatOnTextAndPath(t *testing.T) {
	font := ggui.MustFont(gomono.TTF).NoFallback()
	red := color.NRGBA{255, 0, 0, 255}
	green := color.NRGBA{0, 255, 0, 255}
	blue := color.NRGBA{0, 0, 255, 255}

	// 1. Wide Text with LinearGradientTo(1, 1, red -> green -> blue):
	// top-left glyphs lean red, bottom-right glyphs lean blue, while top-right
	// and bottom-left corners lean green (unlike a fixed 45-degree angle).
	t.Run("text-corner-to-corner", func(t *testing.T) {
		size := ggui.Sz(320, 70)
		grad := ggui.LinearGradientTo(1, 1, ggui.Stops(red, green, blue)...)
		txt := widget.Text("██████████").Font(font).Size(44).Gradient(grad)
		p := ggui.NewProbe(widget.Box(txt).Width(size.W).Height(size.H), size)
		defer p.Close()
		img := uitest.Render(p, size, 1)

		minX, minY, maxX, maxY, n := paintedBBox(img)
		if n < 500 {
			t.Fatalf("text painted only %d pixels", n)
		}
		// Sample inner corner neighborhoods of the glyph bounding box.
		sample := func(x0, y0, x1, y1 int) (r, g, b, cnt int64) {
			for y := y0; y <= y1; y++ {
				for x := x0; x <= x1; x++ {
					c := img.RGBAAt(x, y)
					if c.A > 180 {
						r += int64(c.R)
						g += int64(c.G)
						b += int64(c.B)
						cnt++
					}
				}
			}
			return
		}
		w, h := maxX-minX, maxY-minY
		dx, dy := max(w/8, 2), max(h/4, 2)

		tlR, _, tlB, tlN := sample(minX, minY, minX+dx, minY+dy)
		brR, _, brB, brN := sample(maxX-dx, maxY-dy, maxX, maxY)
		trR, trG, trB, trN := sample(maxX-dx, minY, maxX, minY+dy)
		blR, blG, blB, blN := sample(minX, maxY-dy, minX+dx, maxY)
		if tlN == 0 || brN == 0 || trN == 0 || blN == 0 {
			t.Fatalf("missing corner ink samples: tl=%d br=%d tr=%d bl=%d", tlN, brN, trN, blN)
		}
		if tlR <= tlB*2 {
			t.Fatalf("top-left of text not red enough: R=%d B=%d", tlR, tlB)
		}
		if brB <= brR*2 {
			t.Fatalf("bottom-right of text not blue enough: R=%d B=%d", brR, brB)
		}
		// Both off-corners must be predominantly green (near t=0.5).
		if trG <= trR || trG <= trB {
			t.Fatalf("top-right of text not green enough: R=%d G=%d B=%d", trR, trG, trB)
		}
		if blG <= blR || blG <= blB {
			t.Fatalf("bottom-left of text not green enough: R=%d G=%d B=%d", blR, blG, blB)
		}
	})

	// 2. RichText span with Repeat + Offset tiles smoothly across the line and
	// shifts when Offset changes.
	t.Run("richtext-repeat-offset", func(t *testing.T) {
		size := ggui.Sz(300, 60)
		renderOffset := func(off float64) *image.RGBA {
			g := ggui.LinearGradient(0, ggui.Stops(red, blue, red)...).Repeat(40).Offset(off)
			rt := widget.RichText(widget.Span("██████████").Font(font).Size(40).Gradient(g))
			p := ggui.NewProbe(widget.Box(rt).Width(size.W).Height(size.H), size)
			defer p.Close()
			return uitest.Render(p, size, 1)
		}
		img0 := renderOffset(0)
		img20 := renderOffset(20)
		minX, minY, maxX, maxY, n := paintedBBox(img0)
		if n < 500 {
			t.Fatalf("richtext painted only %d pixels", n)
		}
		midY := (minY + maxY) / 2
		// Shifting by half a 40px cycle flips red peaks to blue peaks along the middle row.
		flipped := 0
		for x := minX + 2; x <= maxX-2; x++ {
			a, b := img0.RGBAAt(x, midY), img20.RGBAAt(x, midY)
			if a.A > 180 && b.A > 180 && math.Abs(float64(int(a.R)-int(b.R))) > 120 {
				flipped++
			}
		}
		if flipped < 40 {
			t.Fatalf("offset shift changed only %d strongly contrasting pixels, want >= 40", flipped)
		}
	})

	// 3. FillGradientPath inherits Repeat + Offset + LinearGradientTo cleanly.
	t.Run("fill-gradient-path", func(t *testing.T) {
		size := ggui.Sz(120, 40)
		g := ggui.LinearGradient(0, ggui.Stops(red, blue)...).Repeat(40).Offset(20)
		w := painter(func(dst *ggui.Canvas, r ggui.Rect) {
			var p ggui.Path
			p.MoveTo(r.Origin.X, r.Origin.Y)
			p.LineTo(r.Origin.X+r.Size.W, r.Origin.Y)
			p.LineTo(r.Origin.X+r.Size.W, r.Origin.Y+r.Size.H)
			p.LineTo(r.Origin.X, r.Origin.Y+r.Size.H)
			p.Close()
			dst.FillGradientPath(&p, r, g)
		})
		p := ggui.NewProbe(w, size)
		defer p.Close()
		img := uitest.Render(p, size, 1)
		if c := img.RGBAAt(22, 20); c.R < 200 || c.B > 60 {
			t.Fatalf("path repeat+offset at (22,20) = %v, want red", c)
		}
		if c := img.RGBAAt(58, 20); c.B < 200 || c.R > 60 {
			t.Fatalf("path repeat+offset at (58,20) = %v, want blue", c)
		}
	})
}
