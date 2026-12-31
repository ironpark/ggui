package pixeltest_test

import (
	"image"
	"image/color"
	"math"
	"os"
	"testing"

	"github.com/ggstaxx/ggfx"
	"golang.org/x/image/font/gofont/gomono"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/dev/uitest"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/render"
	"github.com/ironpark/ggui/widget"
)

type fxEnvColor struct {
	key      ggui.EnvKey[color.Color]
	fallback color.Color
}

func (c fxEnvColor) RGBA() (uint32, uint32, uint32, uint32) {
	if c.fallback == nil {
		return 0, 0, 0, 0
	}
	return c.fallback.RGBA()
}

func (c fxEnvColor) Resolve(env ggui.Env) color.Color {
	if v, ok := env.Get(c.key); ok && v != nil {
		return v
	}
	return c.fallback
}

func rgbaOf(img *ggfx.Image) *image.RGBA {
	out := image.NewRGBA(img.Bounds())
	img.ReadPixels(out.Pix)
	return out
}

func TestDilateMaskCircularAndBoundsIsolated(t *testing.T) {
	t.Run("circular disc dilation and subpixel anti-aliasing", func(t *testing.T) {
		src := ggfx.NewImage(40, 40)
		defer src.Deallocate()
		dst := ggfx.NewImage(40, 40)
		defer dst.Deallocate()
		// Place a single opaque white pixel at (20, 20).
		src.SubImage(image.Rect(20, 20, 21, 21)).(*ggfx.Image).Fill(color.White)

		red := color.NRGBA{255, 0, 0, 255}
		render.DilateMask(dst, src, 3.0, red, ggfx.BlendCopy)
		got := rgbaOf(dst)

		// Center and axial pixels at distance 3 must be solid red.
		for _, pt := range []image.Point{{20, 20}, {23, 20}, {17, 20}, {20, 23}, {20, 17}} {
			c := got.RGBAAt(pt.X, pt.Y)
			if c.R < 220 || c.G > 5 || c.B > 5 || c.A < 220 {
				t.Fatalf("axial pixel %v = %v, want solid red", pt, c)
			}
		}
		// Square corner (23, 23) is at distance sqrt(18) ~= 4.24 > reach (4.0): must stay transparent.
		if c := got.RGBAAt(23, 23); c.A != 0 {
			t.Fatalf("square corner (23,23) = %v, want alpha 0 (circular disc, not square)", c)
		}

		// Subpixel radius 0.5 produces partial coverage at distance 1.
		dst.Clear()
		render.DilateMask(dst, src, 0.5, red, ggfx.BlendCopy)
		sub := rgbaOf(dst)
		cCenter := sub.RGBAAt(20, 20)
		cAdj := sub.RGBAAt(21, 20)
		if cCenter.A < 240 || cAdj.A < 80 || cAdj.A > 180 {
			t.Fatalf("subpixel r=0.5 center=%v adj=%v, want full center and ~50%% adjacent alpha", cCenter, cAdj)
		}
	})

	t.Run("sub-image bounds isolation prevents pooled backing texture bleed", func(t *testing.T) {
		backing := ggfx.NewImage(40, 40)
		defer backing.Deallocate()
		backing.Fill(color.White)
		subRect := image.Rect(10, 10, 30, 30)
		src := backing.SubImage(subRect).(*ggfx.Image)
		src.Clear()

		dstBacking := ggfx.NewImage(40, 40)
		defer dstBacking.Deallocate()
		dst := dstBacking.SubImage(subRect).(*ggfx.Image)

		render.DilateMask(dst, src, 4.0, color.NRGBA{0, 255, 0, 255}, ggfx.BlendCopy)
		got := rgbaOf(dst)
		for y := subRect.Min.Y; y < subRect.Max.Y; y++ {
			for x := subRect.Min.X; x < subRect.Max.X; x++ {
				if c := got.RGBAAt(x, y); c.A != 0 {
					t.Fatalf("pooled backing bled into empty sub-image at (%d,%d): %v", x, y, c)
				}
			}
		}
	})

	t.Run("zero negative NaN Inf and nil safety", func(t *testing.T) {
		src := ggfx.NewImage(16, 16)
		defer src.Deallocate()
		dst := ggfx.NewImage(16, 16)
		defer dst.Deallocate()
		src.SubImage(image.Rect(8, 8, 9, 9)).(*ggfx.Image).Fill(color.NRGBA{0, 200, 100, 255})

		render.DilateMask(nil, src, 2, color.White, ggfx.BlendCopy)
		render.DilateMask(dst, nil, 2, color.White, ggfx.BlendCopy)
		render.DilateMask(dst, src, 2, nil, ggfx.BlendCopy)
		render.DilateMask(dst, src, math.NaN(), color.White, ggfx.BlendCopy)
		render.DilateMask(dst, src, math.Inf(1), color.White, ggfx.BlendCopy)
		// Radius 0 converts arbitrary colored alpha into pure white alpha without expanding.
		render.DilateMask(dst, src, 0, color.White, ggfx.BlendCopy)
		got := rgbaOf(dst)
		if c := got.RGBAAt(8, 8); c.R < 240 || c.G < 240 || c.B < 240 || c.A < 240 {
			t.Fatalf("r=0 pixel (8,8) = %v, want pure white", c)
		}
		if c := got.RGBAAt(9, 8); c.A != 0 {
			t.Fatalf("r=0 neighbor (9,8) = %v, want transparent", c)
		}
	})
}

func paintedBBox(img *image.RGBA) (minX, minY, maxX, maxY int, count int) {
	b := img.Bounds()
	minX, minY = b.Max.X, b.Max.Y
	maxX, maxY = b.Min.X, b.Min.Y
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if img.RGBAAt(x, y).A > 20 {
				count++
				minX = min(minX, x)
				minY = min(minY, y)
				maxX = max(maxX, x)
				maxY = max(maxY, y)
			}
		}
	}
	return minX, minY, maxX, maxY, count
}

func TestTextGradientPixels(t *testing.T) {
	font := ggui.MustFont(gomono.TTF).NoFallback()
	size := ggui.Sz(300, 70)
	red := color.NRGBA{255, 0, 0, 255}
	blue := color.NRGBA{0, 0, 255, 255}
	green := color.NRGBA{0, 255, 0, 255}
	grad := ggui.LinearGradient(0, ggui.Stops(red, blue)...)

	txt := widget.Text("MMMMMM").Font(font).Size(36).Color(green).Align(0.5).Gradient(grad)
	p := ggui.NewProbe(widget.Box(txt).Width(size.W).Height(size.H), size)
	defer p.Close()
	img := uitest.Render(p, size, 1)

	minX, _, maxX, _, n := paintedBBox(img)
	if n < 200 {
		t.Fatalf("gradient text painted only %d pixels", n)
	}
	// Outer empty margin must remain transparent.
	if c := img.RGBAAt(2, 20); c.A != 0 {
		t.Fatalf("margin pixel (2,20) = %v, want transparent", c)
	}
	// Left quarter of the text box must be predominantly red; right quarter predominantly blue.
	midL := minX + (maxX-minX)/4
	midR := maxX - (maxX-minX)/4
	var leftRed, leftBlue, rightRed, rightBlue int64
	for y := range img.Bounds().Dy() {
		for x := minX; x <= midL; x++ {
			c := img.RGBAAt(x, y)
			if c.A > 120 {
				leftRed += int64(c.R)
				leftBlue += int64(c.B)
			}
		}
		for x := midR; x <= maxX; x++ {
			c := img.RGBAAt(x, y)
			if c.A > 120 {
				rightRed += int64(c.R)
				rightBlue += int64(c.B)
			}
		}
	}
	if leftRed <= leftBlue*2 {
		t.Fatalf("left quarter of gradient text not red enough: R=%d B=%d", leftRed, leftBlue)
	}
	if rightBlue <= rightRed*2 {
		t.Fatalf("right quarter of gradient text not blue enough: R=%d B=%d", rightRed, rightBlue)
	}

	// Clearing with zero Gradient must restore solid green fill.
	txt.Gradient(ggui.Gradient{})
	cleared := uitest.Render(p, size, 1)
	greenPx := 0
	for y := range cleared.Bounds().Dy() {
		for x := range cleared.Bounds().Dx() {
			c := cleared.RGBAAt(x, y)
			if c.A > 120 {
				if c.G < 120 || c.R > 10 || c.B > 10 {
					t.Fatalf("cleared text pixel (%d,%d) = %v, want solid green", x, y, c)
				}
				greenPx++
			}
		}
	}
	if greenPx < 100 {
		t.Fatalf("cleared solid text had only %d green pixels", greenPx)
	}
}

func TestTextOutlinePixels(t *testing.T) {
	font := ggui.MustFont(gomono.TTF).NoFallback()
	size := ggui.Sz(120, 90)
	red := color.NRGBA{255, 0, 0, 255}
	green := color.NRGBA{0, 255, 0, 255}

	renderWithOutline := func(width float64, c color.Color) *image.RGBA {
		w := widget.Padding(widget.Text("H").Font(font).Size(44).Color(green).Outline(width, c), 20, 20, 20, 20)
		p := ggui.NewProbe(w, size)
		defer p.Close()
		return uitest.Render(p, size, 1)
	}

	plain := renderWithOutline(0, nil)
	outlined3 := renderWithOutline(3, red)
	outlined12 := renderWithOutline(12, red) // > MaxDilateRadius (8), exercises multi-pass Minkowski dilation

	halo3, halo12, interiorGreen := 0, 0, 0
	for y := range int(size.H) {
		for x := range int(size.W) {
			pc := plain.RGBAAt(x, y)
			c3 := outlined3.RGBAAt(x, y)
			c12 := outlined12.RGBAAt(x, y)
			if pc.A > 200 && c3.G > 180 && c3.R < 80 {
				interiorGreen++
			}
			if pc.A == 0 && c3.R > 150 && c3.G < 30 && c3.B < 30 {
				halo3++
			}
			if pc.A == 0 && c12.R > 150 && c12.G < 30 && c12.B < 30 {
				halo12++
			}
		}
	}
	if interiorGreen < 50 {
		t.Fatalf("outlined glyph interior green pixels = %d, want fill drawn on top of outline", interiorGreen)
	}
	if halo3 < 80 {
		t.Fatalf("3px outline halo red pixels = %d, want visible red outline outside glyph", halo3)
	}
	if halo12 <= halo3*2 {
		t.Fatalf("12px multi-pass outline halo (%d) should be substantially wider than 3px halo (%d)", halo12, halo3)
	}
}

func TestTextShadowGlowAndCombinedOrderPixels(t *testing.T) {
	font := ggui.MustFont(gomono.TTF).NoFallback()
	size := ggui.Sz(140, 100)
	red := color.NRGBA{255, 0, 0, 255}
	green := color.NRGBA{0, 255, 0, 255}
	blue := color.NRGBA{0, 0, 255, 255}

	// Plain baseline for glyph location.
	baseProbe := ggui.NewProbe(widget.Padding(widget.Text("H").Font(font).Size(44).Color(green), 24, 24, 24, 24), size)
	baseImg := uitest.Render(baseProbe, size, 1)
	baseProbe.Close()
	bMinX, bMinY, bMaxX, bMaxY, _ := paintedBBox(baseImg)

	// Zero-offset glow expands symmetrically around the glyph.
	glowProbe := ggui.NewProbe(widget.Padding(
		widget.Text("H").Font(font).Size(44).Color(color.White).
			Shadow(ggui.ShadowStyle{Blur: 10, Color: blue}),
		24, 24, 24, 24,
	), size)
	glowImg := uitest.Render(glowProbe, size, 1)
	glowProbe.Close()
	leftGlow, rightGlow := 0, 0
	for y := bMinY; y <= bMaxY; y++ {
		for x := max(0, bMinX-10); x < bMinX-1; x++ {
			if c := glowImg.RGBAAt(x, y); c.B > 25 && c.R < 15 {
				leftGlow++
			}
		}
		for x := bMaxX + 2; x <= min(int(size.W)-1, bMaxX+10); x++ {
			if c := glowImg.RGBAAt(x, y); c.B > 25 && c.R < 15 {
				rightGlow++
			}
		}
	}
	if leftGlow < 20 || rightGlow < 20 {
		t.Fatalf("symmetric glow missing: left=%d right=%d", leftGlow, rightGlow)
	}

	// Combined Shadow -> Outline -> Gradient fill order.
	combProbe := ggui.NewProbe(widget.Padding(
		widget.Text("H").Font(font).Size(44).
			Gradient(ggui.LinearGradient(0, ggui.Stops(green, green)...)).
			Outline(3, red).
			Shadow(ggui.ShadowStyle{Offset: ggui.Pt(14, 0), Blur: 0, Color: blue}),
		24, 24, 24, 24,
	), size)
	combImg := uitest.Render(combProbe, size, 1)
	combProbe.Close()

	var fillGreen, outlineRed, shadowBlue int
	for y := bMinY - 4; y <= bMaxY+4; y++ {
		for x := bMinX - 4; x <= min(int(size.W)-1, bMaxX+20); x++ {
			c := combImg.RGBAAt(x, y)
			if baseImg.RGBAAt(x, y).A > 200 && c.G > 180 && c.R < 40 && c.B < 40 {
				fillGreen++
			}
			if x >= bMinX-3 && x < bMinX && baseImg.RGBAAt(x, y).A == 0 && c.R > 150 && c.G < 40 && c.B < 40 {
				outlineRed++
			}
			if x > bMaxX+5 && c.B > 150 && c.R < 40 && c.G < 40 {
				shadowBlue++
			}
		}
	}
	if fillGreen < 50 || outlineRed < 20 || shadowBlue < 50 {
		t.Fatalf("combined z-order counts fillGreen=%d outlineRed=%d shadowBlue=%d", fillGreen, outlineRed, shadowBlue)
	}
}

func TestTextGradientPreservesColorEmojiAndCastsTintedShadow(t *testing.T) {
	data, err := os.ReadFile("../../assets/testdata/emoji-subset.ttf")
	if err != nil {
		t.Fatal(err)
	}
	font := ggui.MustFont(gomono.TTF)
	size := ggui.Sz(180, 100)
	blue := color.NRGBA{0, 0, 255, 255}
	red := color.NRGBA{255, 0, 0, 255}

	w := widget.Padding(
		widget.Text("A👍").Font(font).Size(36).
			Gradient(ggui.LinearGradient(0, ggui.Stops(blue, blue)...)).
			Shadow(ggui.ShadowStyle{Offset: ggui.Pt(0, 24), Blur: 0, Color: red}),
		10, 10, 10, 10,
	)
	p := ggui.NewProbe(w, size).Setup(func() { ggui.SetEmojiFont(ggui.MustFont(data)) })
	defer p.Close()
	img := uitest.Render(p, size, 1)

	var blueMono, warmEmoji, redEmojiShadow int
	for y := 0; y < 52; y++ {
		for x := 0; x < 40; x++ {
			c := img.RGBAAt(x, y)
			if c.B > 180 && c.R < 40 && c.G < 40 {
				blueMono++
			}
		}
		for x := 30; x < 110; x++ {
			c := img.RGBAAt(x, y)
			if c.R > 160 && c.G > 120 && c.B < 100 {
				warmEmoji++
			}
		}
	}
	// Below the emoji (shifted +22px down), shadow must be pure red, NOT yellow emoji color.
	for y := 50; y < 85; y++ {
		for x := 30; x < 110; x++ {
			c := img.RGBAAt(x, y)
			if c.R > 150 && c.G < 40 && c.B < 40 {
				redEmojiShadow++
			}
		}
	}
	if blueMono < 30 {
		t.Fatalf("monochrome 'A' blue pixels = %d, want gradient applied to monochrome glyph", blueMono)
	}
	if warmEmoji < 40 {
		t.Fatalf("color emoji warm pixels = %d, want original emoji colors preserved under Gradient", warmEmoji)
	}
	if redEmojiShadow < 30 {
		t.Fatalf("emoji tinted red shadow pixels = %d, want pure red shadow beneath color emoji", redEmojiShadow)
	}

	// Verify RichText TextSpan also preserves color emoji under Gradient and tints its shadow.
	rich := widget.Padding(
		widget.RichText(
			widget.Span("A👍").
				Gradient(ggui.LinearGradient(0, ggui.Stops(blue, blue)...)).
				Shadow(ggui.ShadowStyle{Offset: ggui.Pt(0, 24), Blur: 0, Color: red}),
		).Font(font).Size(36),
		10, 10, 10, 10,
	)
	pr := ggui.NewProbe(rich, size).Setup(func() { ggui.SetEmojiFont(ggui.MustFont(data)) })
	defer pr.Close()
	rimg := uitest.Render(pr, size, 1)
	var rBlue, rWarm, rShadow int
	for y := 0; y < 52; y++ {
		for x := 0; x < 40; x++ {
			c := rimg.RGBAAt(x, y)
			if c.B > 180 && c.R < 40 && c.G < 40 {
				rBlue++
			}
		}
		for x := 30; x < 110; x++ {
			c := rimg.RGBAAt(x, y)
			if c.R > 160 && c.G > 120 && c.B < 100 {
				rWarm++
			}
		}
	}
	for y := 50; y < 85; y++ {
		for x := 30; x < 110; x++ {
			c := rimg.RGBAAt(x, y)
			if c.R > 150 && c.G < 40 && c.B < 40 {
				rShadow++
			}
		}
	}
	if rBlue < 30 || rWarm < 40 || rShadow < 30 {
		t.Fatalf("RichText span emoji fx counts blue=%d warm=%d shadow=%d", rBlue, rWarm, rShadow)
	}
}

func TestSelectableTextAndRichTextSpanEffectsPixels(t *testing.T) {
	font := ggui.MustFont(gomono.TTF).NoFallback()
	size := ggui.Sz(260, 140)
	red := color.NRGBA{255, 0, 0, 255}
	green := color.NRGBA{0, 255, 0, 255}
	blue := color.NRGBA{0, 0, 255, 255}

	key := ggui.NewEnvKey[color.Color]("pixel-span-fx")
	dyn := fxEnvColor{key: key, fallback: red}
	themeCol := ggui.State[color.Color](red)

	sel := widget.Text("MMMM").Font(font).Size(28).Selectable().
		Gradient(ggui.LinearGradient(0, ggui.Stops(red, blue)...)).
		Outline(2, green)
	rich := widget.RichText(
		widget.Span("AA ").Color(color.White),
		widget.Span("MMMM").Gradient(ggui.LinearGradient(0, ggui.Stops(dyn, blue)...)).Outline(2, green).Underline(),
		widget.Span(" BB").Color(color.White).Shadow(ggui.ShadowStyle{Blur: 6, Color: dyn}),
	).Font(font).Size(24)

	p := ggui.NewProbe(ggui.WithEnv(func(e ggui.Env) ggui.Env {
		return e.With(key, reactive.Get(themeCol))
	}, widget.Padding(widget.Column(sel, rich).Gap(12), 10, 10, 10, 10)), size)
	defer p.Close()
	img1 := uitest.Render(p, size, 1)

	var topRed, topBlue, topGreen, botWhite, botRed, botGreen int
	for y := 0; y < 55; y++ {
		for x := range int(size.W) {
			c := img1.RGBAAt(x, y)
			if c.R > 160 && c.B < 60 && c.G < 60 {
				topRed++
			}
			if c.B > 160 && c.R < 60 && c.G < 60 {
				topBlue++
			}
			if c.G > 140 && c.R < 60 && c.B < 60 {
				topGreen++
			}
		}
	}
	for y := 55; y < int(size.H); y++ {
		for x := range int(size.W) {
			c := img1.RGBAAt(x, y)
			if c.R > 200 && c.G > 200 && c.B > 200 {
				botWhite++
			}
			if c.R > 140 && c.G < 60 && c.B < 60 {
				botRed++
			}
			if c.G > 140 && c.R < 60 && c.B < 60 {
				botGreen++
			}
		}
	}
	if topRed < 20 || topBlue < 20 || topGreen < 20 {
		t.Fatalf("selectable Text effects missing: red=%d blue=%d green=%d", topRed, topBlue, topGreen)
	}
	if botWhite < 20 || botRed < 20 || botGreen < 20 {
		t.Fatalf("RichText span effects missing: white=%d red=%d green=%d", botWhite, botRed, botGreen)
	}

	// Switch EnvColor from red to cyan-like yellow/green: red pixels in bottom row must vanish.
	reactive.Set(themeCol, color.Color(color.NRGBA{0, 255, 255, 255}))
	img2 := uitest.Render(p, size, 1)
	botCyan := 0
	for y := 55; y < int(size.H); y++ {
		for x := range int(size.W) {
			c := img2.RGBAAt(x, y)
			if c.G > 160 && c.B > 160 && c.R < 40 {
				botCyan++
			}
		}
	}
	if botCyan < 20 {
		t.Fatalf("EnvColor switch did not update RichText span effects: cyan=%d", botCyan)
	}
}

func TestTextRotatedWithEffectsPixels(t *testing.T) {
	font := ggui.MustFont(gomono.TTF).NoFallback()
	size := ggui.Sz(140, 140)
	red := color.NRGBA{255, 0, 0, 255}
	blue := color.NRGBA{0, 0, 255, 255}
	green := color.NRGBA{0, 255, 0, 255}

	rot := widget.Text("MMMM").Font(font).Size(24).
		Gradient(ggui.LinearGradient(math.Pi/2, ggui.Stops(red, blue)...)).
		Outline(2, green)

	p := ggui.NewProbe(ggui.FromFuncs(
		func(c ggui.Constraints, env ggui.Env) ggui.Size {
			rot.Layout(ggui.Loose(size), env)
			return c.Constrain(size)
		},
		func(dst *ggui.Canvas, r ggui.Rect) {
			// Place text box centered in r and rotate 90 degrees clockwise -> tall vertical band.
			nat := ggui.MeasureWidget(rot, ggui.Loose(size), ggui.Env{})
			box := ggui.Rct(ggui.Pt((r.Size.W-nat.W)/2, (r.Size.H-nat.H)/2), nat)
			rot.PaintRotated(dst, box, math.Pi/2)
		},
	), size)
	defer p.Close()
	img := uitest.Render(p, size, 1)

	minX, minY, maxX, maxY, count := paintedBBox(img)
	if count < 100 || (maxY-minY) <= (maxX-minX) {
		t.Fatalf("rotated text bbox = (%d,%d)-(%d,%d) count=%d, want taller than wide", minX, minY, maxX, maxY, count)
	}
	greenOutline := 0
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			c := img.RGBAAt(x, y)
			if c.G > 140 && c.R < 60 && c.B < 60 {
				greenOutline++
			}
		}
	}
	if greenOutline < 20 {
		t.Fatalf("rotated text outline pixels = %d, want green outline", greenOutline)
	}
}

func TestTextEffectsPartialPaintParity(t *testing.T) {
	font := ggui.MustFont(gomono.TTF).NoFallback()
	size := ggui.Sz(260, 140)
	red := color.NRGBA{255, 0, 0, 255}
	blue := color.NRGBA{0, 0, 255, 255}
	green := color.NRGBA{0, 255, 0, 255}

	sameAsWhole(t, size, func() (ggui.Builder, func(*ggui.WindowProbe)) {
		label := ggui.State("HELLO")
		return func() ggui.Widget {
				return widget.Padding(widget.Column(
					widget.TextOf(label).Font(font).Size(28).
						Gradient(ggui.LinearGradient(0, ggui.Stops(red, blue)...)).
						Outline(3, green).
						Shadow(ggui.ShadowStyle{Offset: ggui.Pt(8, 6), Blur: 10, Color: color.NRGBA{0, 0, 0, 200}}),
					widget.RichText(
						widget.Span("pre ").Color(color.White),
						widget.Span("glow").Gradient(ggui.LinearGradient(0, ggui.Stops(green, blue)...)).Shadow(ggui.ShadowStyle{Blur: 8, Color: red}),
					).Font(font).Size(22),
				).Gap(16), 16, 16, 16, 16)
			}, func(p *ggui.WindowProbe) {
				reactive.Set(label, "WORLD!")
			}
	})
}
