package pixelconv_test

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math/rand/v2"
	"testing"

	"github.com/ironpark/ggui/internal/pixelconv"
)

func TestNRGBAToRGBAExhaustive(t *testing.T) {
	// Test all 256 * 256 = 65,536 (c, a) combinations across R, G, and B channels.
	const w, h = 256, 256
	src := image.NewNRGBA(image.Rect(0, 0, w, h))
	for a := range 256 {
		for c := range 256 {
			i := src.PixOffset(c, a)
			src.Pix[i+0] = uint8(c)
			src.Pix[i+1] = uint8(255 - c)
			src.Pix[i+2] = uint8((c*37 + a*13) & 0xff)
			src.Pix[i+3] = uint8(a)
		}
	}

	want := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(want, want.Rect, src, src.Rect.Min, draw.Src)

	got := image.NewRGBA(image.Rect(0, 0, w, h))
	pixelconv.NRGBAToRGBA(got, src)

	for a := range 256 {
		for c := range 256 {
			i := got.PixOffset(c, a)
			for ch := range 4 {
				if got.Pix[i+ch] != want.Pix[i+ch] {
					t.Fatalf("mismatch at (c=%d, a=%d) ch=%d: got %d, want %d (src=%v)",
						c, a, ch, got.Pix[i+ch], want.Pix[i+ch], src.Pix[i:i+4])
				}
			}
		}
	}
}

func TestNRGBAToRGBAWidthsAndSubImages(t *testing.T) {
	widths := []int{0, 1, 2, 3, 4, 7, 8, 15, 16, 17, 31, 32, 33, 129}
	heights := []int{1, 3, 7}
	rng := rand.New(rand.NewPCG(1, 2))

	for _, w := range widths {
		for _, h := range heights {
			src := image.NewNRGBA(image.Rect(0, 0, w, h))
			fillRand(rng, src.Pix)

			want := image.NewRGBA(image.Rect(0, 0, w, h))
			draw.Draw(want, want.Rect, src, src.Rect.Min, draw.Src)

			got := image.NewRGBA(image.Rect(0, 0, w, h))
			pixelconv.NRGBAToRGBA(got, src)
			assertEqualRGBA(t, fmt.Sprintf("nrgba %dx%d", w, h), got, want)
		}
	}

	// Sub-image with non-zero Rect.Min and padded strides on both src and dst.
	fullSrc := image.NewNRGBA(image.Rect(0, 0, 80, 40))
	fillRand(rng, fullSrc.Pix)
	subSrc := fullSrc.SubImage(image.Rect(5, 7, 5+37, 7+19)).(*image.NRGBA)

	fullWant := image.NewRGBA(image.Rect(0, 0, 80, 40))
	fullGot := image.NewRGBA(image.Rect(0, 0, 80, 40))
	fillRand(rng, fullWant.Pix)
	copy(fullGot.Pix, fullWant.Pix)

	subWant := fullWant.SubImage(image.Rect(3, 4, 3+37, 4+19)).(*image.RGBA)
	subGot := fullGot.SubImage(image.Rect(3, 4, 3+37, 4+19)).(*image.RGBA)

	draw.Draw(subWant, subWant.Rect, subSrc, subSrc.Rect.Min, draw.Src)
	pixelconv.NRGBAToRGBA(subGot, subSrc)
	assertEqualRGBA(t, "nrgba subimage full backing", fullGot, fullWant)
}

func TestYCbCrToRGBABitExactValues(t *testing.T) {
	// Test exhaustive (Y, Cr) and (Y, Cb) sweeps + all boundary triples for all 3 ratios.
	for _, ratio := range []image.YCbCrSubsampleRatio{
		image.YCbCrSubsampleRatio444,
		image.YCbCrSubsampleRatio422,
		image.YCbCrSubsampleRatio420,
	} {
		t.Run(ratio.String(), func(t *testing.T) {
			// 256x256 sweep covering every (y, c) pair plus varied third channel.
			src := image.NewYCbCr(image.Rect(0, 0, 256, 256), ratio)
			for y := range 256 {
				for x := range 256 {
					src.Y[src.YOffset(x, y)] = uint8(x)
					ci := src.COffset(x, y)
					src.Cb[ci] = uint8(y)
					src.Cr[ci] = uint8((x*7 + y*13) & 0xff)
				}
			}

			want := image.NewRGBA(src.Rect)
			draw.Draw(want, want.Rect, src, src.Rect.Min, draw.Src)

			got := image.NewRGBA(src.Rect)
			if !pixelconv.YCbCrToRGBA(got, src) {
				t.Fatalf("YCbCrToRGBA returned false for %v", ratio)
			}
			assertEqualRGBA(t, "sweep1 "+ratio.String(), got, want)

			// Second sweep focusing on Cr variation with extreme Cb.
			for y := range 256 {
				for x := range 256 {
					src.Y[src.YOffset(x, y)] = uint8(y)
					ci := src.COffset(x, y)
					src.Cr[ci] = uint8(x)
					if (y & 1) == 0 {
						src.Cb[ci] = 0
					} else {
						src.Cb[ci] = 255
					}
				}
			}
			draw.Draw(want, want.Rect, src, src.Rect.Min, draw.Src)
			if !pixelconv.YCbCrToRGBA(got, src) {
				t.Fatalf("YCbCrToRGBA returned false for %v", ratio)
			}
			assertEqualRGBA(t, "sweep2 "+ratio.String(), got, want)
		})
	}
}

func TestYCbCrToRGBAGeometriesAndSubImages(t *testing.T) {
	ratios := []image.YCbCrSubsampleRatio{
		image.YCbCrSubsampleRatio420,
		image.YCbCrSubsampleRatio422,
		image.YCbCrSubsampleRatio444,
	}
	widths := []int{0, 1, 2, 3, 7, 8, 15, 16, 17, 31, 32, 33, 129}
	heights := []int{1, 2, 3, 7, 16, 17}
	origins := []image.Point{
		{0, 0},
		{1, 0},
		{0, 1},
		{1, 1},
		{2, 3},
		{3, 5},
		{17, 19},
	}

	rng := rand.New(rand.NewPCG(42, 99))

	for _, ratio := range ratios {
		for _, origin := range origins {
			for _, w := range widths {
				for _, h := range heights {
					r := image.Rect(origin.X, origin.Y, origin.X+w, origin.Y+h)
					src := image.NewYCbCr(r, ratio)
					fillRand(rng, src.Y)
					fillRand(rng, src.Cb)
					fillRand(rng, src.Cr)

					want := image.NewRGBA(image.Rect(0, 0, w, h))
					draw.Draw(want, want.Rect, src, src.Rect.Min, draw.Src)

					got := image.NewRGBA(image.Rect(0, 0, w, h))
					if !pixelconv.YCbCrToRGBA(got, src) {
						t.Fatalf("YCbCrToRGBA returned false for %v", ratio)
					}
					assertEqualRGBA(t, fmt.Sprintf("%s origin=%v %dx%d", ratio, origin, w, h), got, want)
				}
			}
		}

		// Test SubImage with padded strides and odd/even offsets.
		full := image.NewYCbCr(image.Rect(0, 0, 96, 56), ratio)
		fillRand(rng, full.Y)
		fillRand(rng, full.Cb)
		fillRand(rng, full.Cr)

		for _, crop := range []image.Rectangle{
			image.Rect(0, 0, 33, 17),
			image.Rect(1, 0, 34, 17),
			image.Rect(1, 1, 36, 18),
			image.Rect(5, 7, 5+35, 7+19),
			image.Rect(16, 12, 16+49, 12+25),
		} {
			sub := full.SubImage(crop).(*image.YCbCr)
			fullWant := image.NewRGBA(image.Rect(0, 0, 100, 60))
			fullGot := image.NewRGBA(image.Rect(0, 0, 100, 60))
			fillRand(rng, fullWant.Pix)
			copy(fullGot.Pix, fullWant.Pix)

			dstRect := image.Rect(3, 5, 3+crop.Dx(), 5+crop.Dy())
			subWant := fullWant.SubImage(dstRect).(*image.RGBA)
			subGot := fullGot.SubImage(dstRect).(*image.RGBA)

			draw.Draw(subWant, subWant.Rect, sub, sub.Rect.Min, draw.Src)
			if !pixelconv.YCbCrToRGBA(subGot, sub) {
				t.Fatalf("YCbCrToRGBA returned false for subimage %v %v", ratio, crop)
			}
			assertEqualRGBA(t, fmt.Sprintf("subimage %s crop=%v", ratio, crop), fullGot, fullWant)
		}
	}
}

func TestYCbCrUnsupportedRatiosFallback(t *testing.T) {
	rng := rand.New(rand.NewPCG(7, 8))
	for _, ratio := range []image.YCbCrSubsampleRatio{
		image.YCbCrSubsampleRatio440,
		image.YCbCrSubsampleRatio411,
		image.YCbCrSubsampleRatio410,
	} {
		src := image.NewYCbCr(image.Rect(0, 0, 33, 17), ratio)
		fillRand(rng, src.Y)
		fillRand(rng, src.Cb)
		fillRand(rng, src.Cr)

		dst := image.NewRGBA(image.Rect(0, 0, 33, 17))
		for i := range dst.Pix {
			dst.Pix[i] = 0xAA
		}
		if pixelconv.YCbCrToRGBA(dst, src) {
			t.Fatalf("YCbCrToRGBA returned true for unsupported ratio %v", ratio)
		}
		for i, v := range dst.Pix {
			if v != 0xAA {
				t.Fatalf("dst modified at %d for unsupported ratio %v", i, ratio)
			}
		}

		// DrawToRGBA must still convert correctly via draw.Draw fallback.
		want := image.NewRGBA(image.Rect(0, 0, 33, 17))
		draw.Draw(want, want.Rect, src, src.Rect.Min, draw.Src)
		pixelconv.DrawToRGBA(dst, src)
		assertEqualRGBA(t, "DrawToRGBA fallback "+ratio.String(), dst, want)
	}
}

func TestDrawToRGBADispatch(t *testing.T) {
	rng := rand.New(rand.NewPCG(11, 22))
	r := image.Rect(0, 0, 37, 23)

	// RGBA (including sub-image with non-tight stride)
	rgbaFull := image.NewRGBA(image.Rect(0, 0, 50, 40))
	fillRand(rng, rgbaFull.Pix)
	rgbaSub := rgbaFull.SubImage(image.Rect(3, 5, 3+37, 5+23))

	// Gray
	gray := image.NewGray(r)
	fillRand(rng, gray.Pix)

	// Paletted
	pal := color.Palette{
		color.NRGBA{255, 0, 0, 255},
		color.NRGBA{0, 255, 0, 128},
		color.NRGBA{0, 0, 255, 64},
		color.NRGBA{255, 255, 255, 0},
	}
	palImg := image.NewPaletted(r, pal)
	for i := range palImg.Pix {
		palImg.Pix[i] = uint8(i % len(pal))
	}

	// NRGBA
	nrgba := image.NewNRGBA(r)
	fillRand(rng, nrgba.Pix)

	// YCbCr 420
	ycc := image.NewYCbCr(r, image.YCbCrSubsampleRatio420)
	fillRand(rng, ycc.Y)
	fillRand(rng, ycc.Cb)
	fillRand(rng, ycc.Cr)

	for _, tc := range []struct {
		name string
		src  image.Image
	}{
		{"RGBA", rgbaFull},
		{"RGBASub", rgbaSub},
		{"Gray", gray},
		{"Paletted", palImg},
		{"NRGBA", nrgba},
		{"YCbCr420", ycc},
	} {
		b := tc.src.Bounds()
		want := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
		draw.Draw(want, want.Rect, tc.src, b.Min, draw.Src)

		got := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
		pixelconv.DrawToRGBA(got, tc.src)
		assertEqualRGBA(t, tc.name, got, want)
	}
}

func TestDrawToRGBAAtSubRects(t *testing.T) {
	rng := rand.New(rand.NewPCG(99, 101))
	srcBounds := image.Rect(0, 0, 48, 36)
	nrgba := image.NewNRGBA(srcBounds)
	fillRand(rng, nrgba.Pix)
	rgba := image.NewRGBA(srcBounds)
	fillRand(rng, rgba.Pix)
	ycc := image.NewYCbCr(srcBounds, image.YCbCrSubsampleRatio420)
	fillRand(rng, ycc.Y)
	fillRand(rng, ycc.Cb)
	fillRand(rng, ycc.Cr)

	dstRect := image.Rect(0, 0, 64, 48)
	target := image.Rect(7, 5, 7+31, 5+22)
	sp := image.Pt(4, 3)

	for _, tc := range []struct {
		name string
		src  image.Image
	}{
		{"NRGBA", nrgba},
		{"RGBA", rgba},
		{"YCbCr420", ycc},
	} {
		want := image.NewRGBA(dstRect)
		got := image.NewRGBA(dstRect)
		fillRand(rand.New(rand.NewPCG(7, 8)), want.Pix)
		copy(got.Pix, want.Pix)
		draw.Draw(want, target, tc.src, sp, draw.Src)
		pixelconv.DrawToRGBAAt(got, target, tc.src, sp)
		assertEqualRGBA(t, "DrawToRGBAAt/"+tc.name, got, want)
	}
}

func fillRand(rng *rand.Rand, b []byte) {
	for i := range b {
		b[i] = byte(rng.Uint32())
	}
}

func assertEqualRGBA(t *testing.T, label string, got, want *image.RGBA) {
	t.Helper()
	if len(got.Pix) != len(want.Pix) {
		t.Fatalf("%s: len(Pix) = %d, want %d", label, len(got.Pix), len(want.Pix))
	}
	for i := range got.Pix {
		if got.Pix[i] != want.Pix[i] {
			px := (i % got.Stride) / 4
			py := i / got.Stride
			ch := (i % got.Stride) % 4
			t.Fatalf("%s: mismatch at (%d,%d) ch=%d (byte %d): got %d, want %d",
				label, px, py, ch, i, got.Pix[i], want.Pix[i])
		}
	}
}

func BenchmarkYCbCrToRGBA(b *testing.B) {
	const w, h = 1024, 768
	rng := rand.New(rand.NewPCG(123, 456))
	dst := image.NewRGBA(image.Rect(0, 0, w, h))

	for _, ratio := range []image.YCbCrSubsampleRatio{
		image.YCbCrSubsampleRatio420,
		image.YCbCrSubsampleRatio422,
		image.YCbCrSubsampleRatio444,
	} {
		src := image.NewYCbCr(image.Rect(0, 0, w, h), ratio)
		fillRand(rng, src.Y)
		fillRand(rng, src.Cb)
		fillRand(rng, src.Cr)

		b.Run("pixelconv/"+ratio.String(), func(b *testing.B) {
			b.SetBytes(int64(w * h * 4))
			b.ReportAllocs()
			for b.Loop() {
				pixelconv.YCbCrToRGBA(dst, src)
			}
		})
		b.Run("stdlib/"+ratio.String(), func(b *testing.B) {
			b.SetBytes(int64(w * h * 4))
			b.ReportAllocs()
			for b.Loop() {
				draw.Draw(dst, dst.Rect, src, src.Rect.Min, draw.Src)
			}
		})
	}
}

func BenchmarkNRGBAToRGBA(b *testing.B) {
	const w, h = 1024, 768
	rng := rand.New(rand.NewPCG(789, 1011))
	src := image.NewNRGBA(image.Rect(0, 0, w, h))
	fillRand(rng, src.Pix)
	dst := image.NewRGBA(image.Rect(0, 0, w, h))

	b.Run("pixelconv", func(b *testing.B) {
		b.SetBytes(int64(w * h * 4))
		b.ReportAllocs()
		for b.Loop() {
			pixelconv.NRGBAToRGBA(dst, src)
		}
	})
	b.Run("stdlib", func(b *testing.B) {
		b.SetBytes(int64(w * h * 4))
		b.ReportAllocs()
		for b.Loop() {
			draw.Draw(dst, dst.Rect, src, src.Rect.Min, draw.Src)
		}
	})
}
