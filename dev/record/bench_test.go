package record

import (
	"bytes"
	"image"
	"image/color"
	"math/rand/v2"
	"testing"
)

func benchGradientImage(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	flat := [4]color.RGBA{
		{R: 0xf6, G: 0xf6, B: 0xf7, A: 0xff},
		{R: 0x1e, G: 0x20, B: 0x28, A: 0xff},
		{R: 0x3b, G: 0x82, B: 0xf6, A: 0xff},
		{R: 0x22, G: 0xc5, B: 0x5e, A: 0xff},
	}
	for y := range h {
		for x := range w {
			var c color.RGBA
			switch {
			case y < h/5:
				c = flat[0]
			case y < h/4 && x < w/2:
				c = flat[1]
			case y < h/3 && x < w/4:
				c = flat[2]
			case y < h/3 && x < w/2:
				c = flat[3]
			default:
				c = color.RGBA{
					R: uint8((x * 255) / max(w-1, 1)),
					G: uint8((y * 255) / max(h-1, 1)),
					B: uint8(((x + y) * 255) / max(w+h-2, 1)),
					A: 0xff,
				}
			}
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

func BenchmarkPaletteRefine(b *testing.B) {
	img := benchGradientImage(320, 200)
	h := new(histogram)
	h.add(img, img.Rect)
	baseEntries := h.entries()
	total := toOklab(baseEntries)
	anchors := keepAnchors(baseEntries, total, 256)
	boxes := medianCut(baseEntries, 256-len(anchors))
	baseCenters := centersOf(anchors, boxes)
	centers := make([][3]float64, len(baseCenters))

	b.ReportAllocs()
	for b.Loop() {
		copy(centers, baseCenters)
		refine(baseEntries, centers, len(anchors), 4)
	}
}

func BenchmarkPaletteRefineBrute(b *testing.B) {
	img := benchGradientImage(320, 200)
	h := new(histogram)
	h.add(img, img.Rect)
	baseEntries := h.entries()
	total := toOklab(baseEntries)
	anchors := keepAnchors(baseEntries, total, 256)
	boxes := medianCut(baseEntries, 256-len(anchors))
	baseCenters := centersOf(anchors, boxes)
	centers := make([][3]float64, len(baseCenters))

	b.ReportAllocs()
	for b.Loop() {
		copy(centers, baseCenters)
		bruteRefine(baseEntries, centers, len(anchors), 4)
	}
}

func BenchmarkKDTreeVsBrute256(b *testing.B) {
	img := benchGradientImage(320, 200)
	h := new(histogram)
	h.add(img, img.Rect)
	pal := h.palette(256)
	centers := make([][3]float64, len(pal))
	for i, c := range pal {
		centers[i] = oklabOf(c)
	}
	var kd kdTree
	kd.build(centers)

	rng := rand.New(rand.NewPCG(1, 2))
	queries := make([][3]float64, 1024)
	for i := range queries {
		queries[i] = oklabU8(uint8(rng.Uint32()), uint8(rng.Uint32()), uint8(rng.Uint32()))
	}

	b.Run("kdTree", func(b *testing.B) {
		b.ReportAllocs()
		var sink int
		for b.Loop() {
			for _, q := range queries {
				idx, _ := kd.nearest(q)
				sink ^= idx
			}
		}
		if sink == -1 {
			b.Fatal()
		}
	})

	b.Run("brute", func(b *testing.B) {
		b.ReportAllocs()
		var sink int
		for b.Loop() {
			for _, q := range queries {
				idx, _ := bruteNearest(centers, q)
				sink ^= idx
			}
		}
		if sink == -1 {
			b.Fatal()
		}
	})
}

func BenchmarkMapperIndex(b *testing.B) {
	img := benchGradientImage(320, 200)
	h := new(histogram)
	h.add(img, img.Rect)
	pal := h.palette(256)

	for _, tc := range []struct {
		name   string
		dither float64
	}{
		{"nodither", 0},
		{"dither", 0.5},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				m := newMapper(pal, tc.dither)
				var sink uint8
				for y := range img.Rect.Dy() {
					p := img.PixOffset(0, y)
					for x := range img.Rect.Dx() {
						sink ^= m.index(img.Pix[p], img.Pix[p+1], img.Pix[p+2], x, y)
						p += 4
					}
				}
				if sink == 255 && false {
					b.Fatal()
				}
			}
		})
	}
}

func BenchmarkLZWEncode(b *testing.B) {
	rng := rand.New(rand.NewPCG(42, 99))

	// Small dirty rect (cursor / button hover): reset cost dominates!
	smallWant := make([]byte, 24*24)
	smallUnder := make([]byte, len(smallWant))
	for i := range smallWant {
		smallWant[i] = byte(rng.IntN(16))
		smallUnder[i] = smallWant[i]
		if rng.IntN(4) == 0 {
			smallUnder[i] = byte(rng.IntN(16))
		}
	}
	smallChosen := make([]byte, len(smallWant))

	b.Run("small_24x24_dirty_rect", func(b *testing.B) {
		var e lzwEncoder
		var buf bytes.Buffer
		fc := frameCodes{want: smallWant, under: smallUnder, clear: 255, chosen: smallChosen}
		b.ReportAllocs()
		for b.Loop() {
			buf.Reset()
			if err := e.encode(&buf, 8, fc); err != nil {
				b.Fatal(err)
			}
		}
	})

	// Larger frame crossing 4095 dictionary resets multiple times.
	largeWant := make([]byte, 320*200)
	for i := range largeWant {
		largeWant[i] = byte((i/7 + rng.IntN(8)) & 0xff)
	}
	largeChosen := make([]byte, len(largeWant))

	b.Run("large_320x200_frame", func(b *testing.B) {
		var e lzwEncoder
		var buf bytes.Buffer
		fc := frameCodes{want: largeWant, clear: -1, chosen: largeChosen}
		b.ReportAllocs()
		for b.Loop() {
			buf.Reset()
			if err := e.encode(&buf, 8, fc); err != nil {
				b.Fatal(err)
			}
		}
	})
}
