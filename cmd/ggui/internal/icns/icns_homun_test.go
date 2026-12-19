package icns

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"slices"
	"testing"

	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	zicns "github.com/ironpark/zapp/pkg/icns"
)

type imgKind int

const (
	imgNRGBA imgKind = iota
	imgRGBA
	imgNRGBASubImage
	imgGray
)

func makeTestImage(kind imgKind, w, h int, c color.NRGBA, bg color.NRGBA, minPt image.Point) image.Image {
	rect := image.Rect(minPt.X, minPt.Y, minPt.X+w, minPt.Y+h)
	switch kind {
	case imgRGBA:
		img := image.NewRGBA(rect)
		for y := rect.Min.Y; y < rect.Max.Y; y++ {
			for x := rect.Min.X; x < rect.Max.X; x++ {
				if (x-rect.Min.X) < w/2 && (y-rect.Min.Y) < h/2 {
					img.Set(x, y, c)
				} else {
					img.Set(x, y, bg)
				}
			}
		}
		return img
	case imgNRGBASubImage:
		pad := 5
		parent := image.NewNRGBA(image.Rect(minPt.X-pad, minPt.Y-pad, minPt.X+w+pad, minPt.Y+h+pad))
		for y := rect.Min.Y; y < rect.Max.Y; y++ {
			for x := rect.Min.X; x < rect.Max.X; x++ {
				if x-rect.Min.X == w/2 || y-rect.Min.Y == h/2 {
					parent.SetNRGBA(x, y, c)
				} else {
					parent.SetNRGBA(x, y, bg)
				}
			}
		}
		return parent.SubImage(rect)
	case imgGray:
		img := image.NewGray(rect)
		for y := rect.Min.Y; y < rect.Max.Y; y++ {
			for x := rect.Min.X; x < rect.Max.X; x++ {
				if (x+y)%2 == 0 {
					img.SetGray(x, y, color.Gray{Y: c.R})
				} else {
					img.SetGray(x, y, color.Gray{Y: bg.R})
				}
			}
		}
		return img
	default:
		img := image.NewNRGBA(rect)
		for y := rect.Min.Y; y < rect.Max.Y; y++ {
			for x := rect.Min.X; x < rect.Max.X; x++ {
				dx := x - (rect.Min.X + w/2)
				dy := y - (rect.Min.Y + h/2)
				if dx*dx+dy*dy <= (min(w, h)*min(w, h))/9 {
					img.SetNRGBA(x, y, c)
				} else {
					img.SetNRGBA(x, y, bg)
				}
			}
		}
		return img
	}
}

func checkICNSRoundTrip(t *homun.T, src image.Image) {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	var buf bytes.Buffer
	skipped, err := Encode(&buf, src)

	if w != h || w < MinSize {
		if err == nil {
			t.FailureID("icns:accepted_invalid_dim")
			t.Fatalf("Encode(%dx%d) succeeded, want error", w, h)
		}
		return
	}
	if err != nil {
		t.FailureID("icns:encode_err")
		t.Fatalf("Encode(%dx%d) unexpected error: %v", w, h, err)
	}

	var wantTypes []string
	var wantSkipped []int
	for _, s := range sizes {
		if s.pixels > w {
			if len(wantSkipped) == 0 || wantSkipped[len(wantSkipped)-1] != s.pixels {
				wantSkipped = append(wantSkipped, s.pixels)
			}
			continue
		}
		wantTypes = append(wantTypes, s.typ)
	}
	if !slices.Equal(skipped, wantSkipped) {
		t.FailureID("icns:skipped_mismatch")
		t.Fatalf("skipped = %v, want %v (size=%d)", skipped, wantSkipped, w)
	}

	raw := buf.Bytes()
	if len(raw) < 8 || string(raw[:4]) != "icns" {
		t.FailureID("icns:bad_header")
		t.Fatalf("bad icns header: %x", raw[:min(len(raw), 8)])
	}
	decoded, err := zicns.Decode(bytes.NewReader(raw))
	if err != nil {
		t.FailureID("icns:decode_err")
		t.Fatalf("zapp icns.Decode failed for size %d: %v", w, err)
	}
	gotTypes := make([]string, len(decoded.Elements))
	for i, e := range decoded.Elements {
		gotTypes[i] = e.Type
	}
	if !slices.Equal(gotTypes, wantTypes) {
		t.FailureID("icns:types_mismatch")
		t.Fatalf("types = %v, want %v (size=%d)", gotTypes, wantTypes, w)
	}
	for i, e := range decoded.Elements {
		wantPx := 0
		for _, s := range sizes {
			if s.typ == e.Type {
				wantPx = s.pixels
				break
			}
		}
		img, err := png.Decode(bytes.NewReader(e.Data))
		if err != nil {
			t.FailureID("icns:bad_png")
			t.Fatalf("element %d (%s): png.Decode: %v", i, e.Type, err)
		}
		if eb := img.Bounds(); eb.Dx() != wantPx || eb.Dy() != wantPx {
			t.FailureID("icns:bad_elem_size")
			t.Fatalf("element %s bounds = %v, want %dx%d", e.Type, eb, wantPx, wantPx)
		}
	}
}

func icnsEncodeProp(t *homun.T) {
	mode := t.Draw("mode", gen.Weighted(
		gen.Weight(35, gen.Const("valid_square")),
		gen.Weight(25, gen.Const("non_square")),
		gen.Weight(25, gen.Const("too_small")),
		gen.Weight(15, gen.Const("large_square")),
	))
	kind := t.Draw("kind", gen.OneOf(imgNRGBA, imgRGBA, imgNRGBASubImage, imgGray))
	minX := t.Draw("minX", gen.IntRangeEdges(-16, 16, 0))
	minY := t.Draw("minY", gen.IntRangeEdges(-16, 16, 0))
	r := t.Draw("r", gen.Byte())
	g := t.Draw("g", gen.Byte())
	b := t.Draw("b", gen.Byte())
	a := t.Draw("a", gen.Byte())
	bgA := t.Draw("bgA", gen.OneOf(uint8(0), uint8(128), uint8(255)))
	fg := color.NRGBA{R: r, G: g, B: b, A: a}
	bg := color.NRGBA{R: 0, G: 255, B: 0, A: bgA}

	var w, h int
	switch mode {
	case "valid_square":
		w = t.Draw("size", gen.IntRangeEdges(MinSize, 96, MinSize, 65, 77, 95, 96))
		h = w
	case "non_square":
		w = t.Draw("w", gen.IntRangeEdges(1, 140, 1, 64, 65))
		h = t.Draw("h", gen.Excluding(1, 140, w))
	case "too_small":
		w = t.Draw("small", gen.IntRangeEdges(0, MinSize-1, 0, 1, 2, 16, 32, MinSize-1))
		h = w
	case "large_square":
		// Use solid fill with weighted sizes so default -race stays well under 2.5s
		// while still exercising 255, 256, 257, 512, and 1024 dimensions.
		w = t.Draw("large", gen.Weighted(
			gen.Weight(4, gen.Const(255)),
			gen.Weight(4, gen.Const(256)),
			gen.Weight(3, gen.Const(257)),
			gen.Weight(1, gen.Const(512)),
			gen.Weight(1, gen.Const(1024)),
		))
		h = w
		img := image.NewNRGBA(image.Rect(minX, minY, minX+w, minY+h))
		checkICNSRoundTrip(t, img)
		t.CoverOneOf("mode", 5, mode, "valid_square", "non_square", "too_small", "large_square")
		t.CoverOneOf("kind", 5, kind, imgNRGBA, imgRGBA, imgNRGBASubImage, imgGray)
		return
	}

	t.CoverOneOf("mode", 5, mode, "valid_square", "non_square", "too_small", "large_square")
	t.CoverOneOf("kind", 5, kind, imgNRGBA, imgRGBA, imgNRGBASubImage, imgGray)

	src := makeTestImage(kind, w, h, fg, bg, image.Point{X: minX, Y: minY})
	checkICNSRoundTrip(t, src)
}

func TestICNSEncodeHomun(t *testing.T) {
	homun.Check(t, icnsEncodeProp, homun.WithChecks(40), homun.WithPropID("icns_encode_roundtrip"))
}

func FuzzICNSEncodeHomun(f *testing.F) {
	homun.Fuzz(f, icnsEncodeProp, homun.WithPropID("icns_encode_roundtrip"))
}

func TestICNSInsetAndFullBleedHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		size := t.Draw("size", gen.IntRangeEdges(0, 128, 0, 1, 2, 3, 31, 32, 33, 64, 65, 128))
		minX := t.Draw("minX", gen.IntRangeEdges(-8, 8, 0))
		minY := t.Draw("minY", gen.IntRangeEdges(-8, 8, 0))
		full := t.Draw("full", gen.Bool())
		alpha := t.Draw("alpha", gen.OneOf(uint8(0), uint8(127), uint8(128), uint8(255)))

		t.CoverBool("is_tiny", 5, 5, size <= 2)
		t.CoverBool("is_full", 10, 10, full)

		img := image.NewNRGBA(image.Rect(minX, minY, minX+size, minY+size))
		if size > 0 {
			for y := minY; y < minY+size; y++ {
				for x := minX; x < minX+size; x++ {
					if full || (x == minX+size/2 && y == minY+size/2) {
						img.SetNRGBA(x, y, color.NRGBA{R: 200, G: 40, B: 40, A: alpha})
					}
				}
			}
		}

		// FullBleed must never panic even for 0x0, 1x1, or non-zero Min bounds.
		gotBleed := FullBleed(img)
		if size == 0 && gotBleed {
			t.FailureID("icns:empty_fullbleed")
			t.Fatalf("empty image reported FullBleed=true")
		}
		if size > 0 && full && alpha >= 0x80 && !gotBleed {
			t.FailureID("icns:missed_fullbleed")
			t.Fatalf("solid %dx%d alpha=%d reported FullBleed=false", size, size, alpha)
		}
		if size > 0 && alpha < 0x80 && gotBleed {
			t.FailureID("icns:false_fullbleed_alpha")
			t.Fatalf("translucent %dx%d alpha=%d reported FullBleed=true", size, size, alpha)
		}

		if size > 0 {
			out := Inset(img)
			wantBody := int(math.Round(float64(size) * gridBody / gridCanvas))
			if ob := out.Bounds(); ob.Dx() != size || ob.Dy() != size {
				t.FailureID("icns:inset_bad_bounds")
				t.Fatalf("Inset(%dx%d) bounds = %v", size, size, ob)
			}
			if size >= 64 && wantBody < size && FullBleed(out) {
				t.FailureID("icns:inset_still_fullbleed")
				t.Fatalf("Inset(%dx%d) still FullBleed=true", size, size)
			}
			if wantBody > 0 && full && alpha == 255 {
				c := out.NRGBAAt(size/2, size/2)
				if c.A != 255 {
					t.FailureID("icns:inset_center_alpha")
					t.Fatalf("Inset(%dx%d) center alpha = %d, want 255", size, size, c.A)
				}
			}
		}
	}, homun.WithPropID("icns_inset_fullbleed"))
}

func icnsDecodeCorruptProp(valid []byte) func(*homun.T) {
	return func(t *homun.T) {
		mode := t.Draw("mode", gen.OneOf("arbitrary", "truncate", "tamper"))
		var input []byte
		switch mode {
		case "arbitrary":
			input = t.Draw("raw", gen.Bytes(0, 128))
		case "truncate":
			n := t.Draw("n", gen.IntRange(0, len(valid)))
			input = slices.Clone(valid[:n])
		case "tamper":
			input = t.Draw("tampered", gen.TamperBytes(slices.Clone(valid)))
		}
		t.CoverOneOf("mode", 5, mode, "arbitrary", "truncate", "tamper")
		// Verify zapp's icns decoder never panics or OOMs on malformed input.
		if decoded, err := zicns.Decode(bytes.NewReader(input)); err == nil {
			for _, e := range decoded.Elements {
				_, _ = png.Decode(bytes.NewReader(e.Data))
			}
		}
	}
}

func TestICNSDecodeCorruptHomun(t *testing.T) {
	var validBuf bytes.Buffer
	if _, err := Encode(&validBuf, disc(64)); err != nil {
		t.Fatal(err)
	}
	homun.Check(t, icnsDecodeCorruptProp(validBuf.Bytes()), homun.WithPropID("icns_decode_corrupt"))
}

func FuzzICNSDecodeCorruptHomun(f *testing.F) {
	var validBuf bytes.Buffer
	if _, err := Encode(&validBuf, disc(64)); err != nil {
		f.Fatal(err)
	}
	homun.Fuzz(f, icnsDecodeCorruptProp(validBuf.Bytes()), homun.WithPropID("icns_decode_corrupt"))
}
