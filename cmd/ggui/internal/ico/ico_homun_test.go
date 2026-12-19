package ico

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"slices"
	"testing"

	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
)

type imgKind int

const (
	imgNRGBA imgKind = iota
	imgRGBA
	imgNRGBASubImage
	imgGray
)

func makeTestImage(kind imgKind, w, h int, fg, bg color.NRGBA, minPt image.Point) image.Image {
	rect := image.Rect(minPt.X, minPt.Y, minPt.X+w, minPt.Y+h)
	switch kind {
	case imgRGBA:
		img := image.NewRGBA(rect)
		for y := rect.Min.Y; y < rect.Max.Y; y++ {
			for x := rect.Min.X; x < rect.Max.X; x++ {
				if (x-rect.Min.X) < w/2 && (y-rect.Min.Y) < h/2 {
					img.Set(x, y, fg)
				} else {
					img.Set(x, y, bg)
				}
			}
		}
		return img
	case imgNRGBASubImage:
		pad := 4
		parent := image.NewNRGBA(image.Rect(minPt.X-pad, minPt.Y-pad, minPt.X+w+pad, minPt.Y+h+pad))
		for y := rect.Min.Y; y < rect.Max.Y; y++ {
			for x := rect.Min.X; x < rect.Max.X; x++ {
				if (x-rect.Min.X+y-rect.Min.Y)%3 == 0 {
					parent.SetNRGBA(x, y, fg)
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
					img.SetGray(x, y, color.Gray{Y: fg.R})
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
					img.SetNRGBA(x, y, fg)
				} else {
					img.SetNRGBA(x, y, bg)
				}
			}
		}
		return img
	}
}

// parseICO strictly parses an .ico stream with overflow-safe bounds checks.
func parseICO(data []byte) ([]dirEntry, [][]byte, error) {
	if len(data) < 6 {
		return nil, nil, errors.New("short ICONDIR")
	}
	le := binary.LittleEndian
	if le.Uint16(data[0:]) != 0 || le.Uint16(data[2:]) != 1 {
		return nil, nil, errors.New("invalid ICONDIR header")
	}
	n := uint64(le.Uint16(data[4:]))
	if n == 0 || 6+16*n > uint64(len(data)) {
		return nil, nil, errors.New("invalid ICONDIR count")
	}
	entries := make([]dirEntry, 0, n)
	blobs := make([][]byte, 0, n)
	for i := range n {
		b := data[6+16*i:]
		e := dirEntry{
			width: b[0], height: b[1], colors: b[2], reserved: b[3],
			planes: le.Uint16(b[4:]), bitCount: le.Uint16(b[6:]),
			size: le.Uint32(b[8:]), offset: le.Uint32(b[12:]),
		}
		if uint64(e.offset)+uint64(e.size) > uint64(len(data)) {
			return nil, nil, fmt.Errorf("entry %d out of bounds", i)
		}
		entries = append(entries, e)
		blobs = append(blobs, data[e.offset:e.offset+e.size])
	}
	return entries, blobs, nil
}

// parseDIB strictly validates and decodes a 32-bit BI_RGB icon DIB.
func parseDIB(data []byte, size int) (*image.NRGBA, []byte, error) {
	if size <= 0 || size > 256 || len(data) < 40 {
		return nil, nil, errors.New("invalid DIB size or header")
	}
	le := binary.LittleEndian
	if le.Uint32(data[0:]) != 40 || le.Uint32(data[4:]) != uint32(size) || le.Uint32(data[8:]) != uint32(2*size) ||
		le.Uint16(data[12:]) != 1 || le.Uint16(data[14:]) != 32 || le.Uint32(data[16:]) != 0 {
		return nil, nil, errors.New("invalid BITMAPINFOHEADER")
	}
	stride := (size + 31) / 32 * 4
	colors := size * size * 4
	maskLen := stride * size
	if len(data) != 40+colors+maskLen || int(le.Uint32(data[20:])) != colors+maskLen {
		return nil, nil, errors.New("invalid DIB byte length")
	}
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	px, mk := data[40:40+colors], data[40+colors:]
	for y := range size {
		row := size - 1 - y
		for x := range size {
			o := (row*size + x) * 4
			a := px[o+3]
			img.SetNRGBA(x, y, color.NRGBA{R: px[o+2], G: px[o+1], B: px[o], A: a})
			bit := mk[row*stride+x/8]&(0x80>>(x%8)) != 0
			if (a == 0) != bit {
				return nil, nil, fmt.Errorf("mask mismatch at (%d,%d): alpha=%d bit=%v", x, y, a, bit)
			}
		}
	}
	return img, mk, nil
}

func checkICORoundTrip(t *homun.T, src image.Image, firstID uint16) {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	imgs, skipped, err := Images(src)
	if w != h || w < MinSize {
		if err == nil {
			t.FailureID("ico:accepted_invalid_dim")
			t.Fatalf("Images(%dx%d) succeeded, want error", w, h)
		}
		return
	}
	if err != nil {
		t.FailureID("ico:images_err")
		t.Fatalf("Images(%dx%d) unexpected error: %v", w, h, err)
	}

	var wantSizes, wantSkipped []int
	for _, s := range Sizes {
		if s > w {
			wantSkipped = append(wantSkipped, s)
		} else {
			wantSizes = append(wantSizes, s)
		}
	}
	if !slices.Equal(skipped, wantSkipped) {
		t.FailureID("ico:skipped_mismatch")
		t.Fatalf("skipped = %v, want %v (size=%d)", skipped, wantSkipped, w)
	}
	if len(imgs) != len(wantSizes) {
		t.FailureID("ico:count_mismatch")
		t.Fatalf("len(imgs) = %d, want %d", len(imgs), len(wantSizes))
	}

	var buf bytes.Buffer
	if err := Encode(&buf, imgs); err != nil {
		t.FailureID("ico:encode_err")
		t.Fatalf("Encode error: %v", err)
	}
	es, blobs, err := parseICO(buf.Bytes())
	if err != nil {
		t.FailureID("ico:parse_err")
		t.Fatalf("parseICO error: %v", err)
	}
	if len(es) != len(imgs) {
		t.FailureID("ico:entry_count_mismatch")
		t.Fatalf("parsed %d entries, want %d", len(es), len(imgs))
	}

	grp := Group(imgs, firstID)
	if len(grp) != 6+14*len(imgs) {
		t.FailureID("ico:group_len")
		t.Fatalf("Group len = %d, want %d", len(grp), 6+14*len(imgs))
	}
	le := binary.LittleEndian
	for i, im := range imgs {
		if im.Size != wantSizes[i] || im.PNG() != (im.Size >= pngFrom) {
			t.FailureID("ico:size_or_png_flag")
			t.Fatalf("img[%d]: size=%d png=%v want=%d", i, im.Size, im.PNG(), wantSizes[i])
		}
		e := es[i]
		dim := byte(im.Size)
		if e.width != dim || e.height != dim || e.colors != 0 || e.reserved != 0 || e.planes != 1 || e.bitCount != 32 || int(e.size) != len(im.Data) {
			t.FailureID("ico:bad_entry")
			t.Fatalf("entry[%d] mismatch: %+v (want size %d, len %d)", i, e, im.Size, len(im.Data))
		}
		if !bytes.Equal(blobs[i], im.Data) {
			t.FailureID("ico:blob_mismatch")
			t.Fatalf("blob[%d] differs from im.Data", i)
		}
		if im.PNG() {
			p, err := png.Decode(bytes.NewReader(blobs[i]))
			if err != nil {
				t.FailureID("ico:bad_png")
				t.Fatalf("png.Decode(%d): %v", im.Size, err)
			}
			if pb := p.Bounds(); pb.Dx() != im.Size || pb.Dy() != im.Size {
				t.FailureID("ico:png_dim")
				t.Fatalf("png bounds = %v, want %dx%d", pb, im.Size, im.Size)
			}
		} else {
			if _, _, err := parseDIB(blobs[i], im.Size); err != nil {
				t.FailureID("ico:bad_dib")
				t.Fatalf("parseDIB(%d): %v", im.Size, err)
			}
		}
		ge := grp[6+14*i:]
		if !bytes.Equal(ge[:12], buf.Bytes()[6+16*i:6+16*i+12]) || le.Uint16(ge[12:]) != firstID+uint16(i) {
			t.FailureID("ico:group_entry_mismatch")
			t.Fatalf("group entry[%d] mismatch", i)
		}
	}
}

func icoEncodeProp(t *homun.T) {
	mode := t.Draw("mode", gen.Weighted(
		gen.Weight(35, gen.Const("valid_square")),
		gen.Weight(25, gen.Const("non_square")),
		gen.Weight(25, gen.Const("too_small")),
		gen.Weight(15, gen.Const("large_square")),
	))
	kind := t.Draw("kind", gen.OneOf(imgNRGBA, imgRGBA, imgNRGBASubImage, imgGray))
	minX := t.Draw("minX", gen.IntRangeEdges(-16, 16, 0))
	minY := t.Draw("minY", gen.IntRangeEdges(-16, 16, 0))
	firstID := t.Draw("firstID", gen.Uint16())
	fg := color.NRGBA{
		R: t.Draw("r", gen.Byte()),
		G: t.Draw("g", gen.Byte()),
		B: t.Draw("b", gen.Byte()),
		A: t.Draw("a", gen.Byte()),
	}
	bg := color.NRGBA{R: 0, G: 255, B: 0, A: t.Draw("bgA", gen.OneOf(uint8(0), uint8(127), uint8(255)))}

	var w, h int
	switch mode {
	case "valid_square":
		w = t.Draw("size", gen.IntRangeEdges(MinSize, 97, MinSize, 65, 95, 96, 97))
		h = w
	case "non_square":
		w = t.Draw("w", gen.IntRangeEdges(1, 140, 1, 64, 65))
		h = t.Draw("h", gen.Excluding(1, 140, w))
	case "too_small":
		w = t.Draw("small", gen.IntRangeEdges(0, MinSize-1, 0, 1, 2, 16, 32, MinSize-1))
		h = w
	case "large_square":
		w = t.Draw("large", gen.Weighted(
			gen.Weight(4, gen.Const(255)),
			gen.Weight(4, gen.Const(256)),
			gen.Weight(3, gen.Const(257)),
			gen.Weight(1, gen.Const(512)),
			gen.Weight(1, gen.Const(1024)),
		))
		h = w
		img := image.NewNRGBA(image.Rect(minX, minY, minX+w, minY+h))
		checkICORoundTrip(t, img, firstID)
		t.CoverOneOf("mode", 5, mode, "valid_square", "non_square", "too_small", "large_square")
		t.CoverOneOf("kind", 5, kind, imgNRGBA, imgRGBA, imgNRGBASubImage, imgGray)
		return
	}

	t.CoverOneOf("mode", 5, mode, "valid_square", "non_square", "too_small", "large_square")
	t.CoverOneOf("kind", 5, kind, imgNRGBA, imgRGBA, imgNRGBASubImage, imgGray)

	checkICORoundTrip(t, makeTestImage(kind, w, h, fg, bg, image.Point{X: minX, Y: minY}), firstID)
}

func TestICOEncodeHomun(t *testing.T) {
	homun.Check(t, icoEncodeProp, homun.WithChecks(40), homun.WithPropID("ico_encode_roundtrip"))
}

func FuzzICOEncodeHomun(f *testing.F) {
	homun.Fuzz(f, icoEncodeProp, homun.WithPropID("ico_encode_roundtrip"))
}

func TestICODIBOddAndSubImageHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		size := t.Draw("size", gen.IntRangeEdges(1, 64, 1, 2, 3, 7, 15, 31, 32, 33, 49, 63, 64))
		zeroMin := t.Draw("zeroMin", gen.BoolP(0.25))
		var minX, minY int
		if !zeroMin {
			minX = t.Draw("minX", gen.IntRangeEdges(-8, 8, -1, 1))
			minY = t.Draw("minY", gen.IntRangeEdges(-8, 8, -1, 1))
		}
		a := t.Draw("alpha", gen.OneOf(uint8(0), uint8(1), uint8(128), uint8(255)))
		t.CoverBool("non_zero_min", 10, 5, minX != 0 || minY != 0)
		t.CoverBool("odd_size", 10, 10, size%2 == 1)

		img := image.NewNRGBA(image.Rect(minX, minY, minX+size, minY+size))
		for y := minY; y < minY+size; y++ {
			for x := minX; x < minX+size; x++ {
				if (x+y)%2 == 0 {
					img.SetNRGBA(x, y, color.NRGBA{R: 12, G: 34, B: 56, A: a})
				} else {
					img.SetNRGBA(x, y, color.NRGBA{R: 200, G: 100, B: 50, A: 0})
				}
			}
		}

		raw := dib(img)
		got, _, err := parseDIB(raw, size)
		if err != nil {
			t.FailureID("ico:dib_parse")
			t.Fatalf("parseDIB(%dx%d, min=(%d,%d)) failed: %v", size, size, minX, minY, err)
		}
		for y := range size {
			for x := range size {
				want := img.NRGBAAt(minX+x, minY+y)
				have := got.NRGBAAt(x, y)
				if have != want {
					t.FailureID("ico:dib_pixel_mismatch")
					t.Fatalf("size=%d min=(%d,%d) pixel (%d,%d) = %v, want %v", size, minX, minY, x, y, have, want)
				}
			}
		}
	}, homun.WithPropID("ico_dib_odd_subimage"))
}

func icoParseCorruptProp(valid []byte) func(*homun.T) {
	return func(t *homun.T) {
		mode := t.Draw("mode", gen.OneOf("arbitrary", "truncate", "tamper", "encode_edge"))
		t.CoverOneOf("mode", 5, mode, "arbitrary", "truncate", "tamper", "encode_edge")
		switch mode {
		case "arbitrary":
			raw := t.Draw("raw", gen.Bytes(0, 128))
			_, _, _ = parseICO(raw)
			_, _, _ = parseDIB(raw, t.Draw("sz", gen.IntRangeEdges(0, 64, 0, 1, 16, 32)))
		case "truncate":
			n := t.Draw("n", gen.IntRange(0, len(valid)))
			if _, _, err := parseICO(valid[:n]); err == nil && n < len(valid) {
				// Truncated valid ICO may still pass if trailing data was inside last image?
				// Check entries never go out of bounds (already enforced by parseICO).
				_ = err
			}
		case "tamper":
			mut := t.Draw("tampered", gen.TamperBytes(slices.Clone(valid)))
			if _, blobs, err := parseICO(mut); err == nil {
				for _, b := range blobs {
					if bytes.HasPrefix(b, []byte("\x89PNG")) {
						_, _ = png.Decode(bytes.NewReader(b))
					} else if len(b) >= 40 {
						w := int(binary.LittleEndian.Uint32(b[4:]))
						if w > 0 && w <= 256 {
							_, _, _ = parseDIB(b, w)
						}
					}
				}
			}
		case "encode_edge":
			// Ensure Encode handles empty input cleanly and never panics on odd sizes/IDs.
			n := t.Draw("count", gen.IntRange(0, 4))
			if n == 0 {
				var buf bytes.Buffer
				if err := Encode(&buf, nil); err == nil {
					t.FailureID("ico:encode_empty_accepted")
					t.Fatal("Encode(nil) succeeded, want error")
				}
				return
			}
			imgs := make([]Image, n)
			for i := range n {
				sz := t.Draw("imgSize", gen.OneOf(-1, 0, 1, 16, 255, 256, 257, 512))
				payload := t.Draw("payload", gen.Bytes(0, 32))
				imgs[i] = Image{Size: sz, Data: payload}
			}
			var buf bytes.Buffer
			if err := Encode(&buf, imgs); err == nil {
				es, blobs, perr := parseICO(buf.Bytes())
				if perr != nil {
					t.FailureID("ico:encode_invalid_output")
					t.Fatalf("Encode produced unparseable ICO: %v", perr)
				}
				for i, im := range imgs {
					if im.Size <= 0 || im.Size > 256 {
						t.FailureID("ico:encode_accepted_bad_size")
						t.Fatalf("Encode accepted invalid Image.Size=%d (encoded width byte=%d)", im.Size, es[i].width)
					}
					if !bytes.Equal(blobs[i], im.Data) {
						t.FailureID("ico:encode_data_corrupt")
						t.Fatalf("encoded data mismatch at %d", i)
					}
				}
			}
		}
	}
}

func TestICOParseCorruptHomun(t *testing.T) {
	imgs, _, err := Images(disc(64))
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := Encode(&buf, imgs); err != nil {
		t.Fatal(err)
	}
	homun.Check(t, icoParseCorruptProp(buf.Bytes()), homun.WithPropID("ico_parse_corrupt"))
}

func FuzzICOParseCorruptHomun(f *testing.F) {
	imgs, _, err := Images(disc(64))
	if err != nil {
		f.Fatal(err)
	}
	var buf bytes.Buffer
	if err := Encode(&buf, imgs); err != nil {
		f.Fatal(err)
	}
	homun.Fuzz(f, icoParseCorruptProp(buf.Bytes()), homun.WithPropID("ico_parse_corrupt"))
}

func TestICORegressions(t *testing.T) {
	t.Run("dib_nonzero_min", func(t *testing.T) {
		homun.Replay(t, "v1:08aa9342:4:15117ec805f05566:00000100", func(t *homun.T) {
			size := t.Draw("size", gen.IntRangeEdges(1, 64, 1, 2, 3, 7, 15, 31, 32, 33, 49, 63, 64))
			minX := t.Draw("minX", gen.IntRangeEdges(-8, 8, 0))
			minY := t.Draw("minY", gen.IntRangeEdges(-8, 8, 0))
			a := t.Draw("alpha", gen.OneOf(uint8(0), uint8(1), uint8(128), uint8(255)))
			img := image.NewNRGBA(image.Rect(minX, minY, minX+size, minY+size))
			for y := minY; y < minY+size; y++ {
				for x := minX; x < minX+size; x++ {
					if (x+y)%2 == 0 {
						img.SetNRGBA(x, y, color.NRGBA{R: 12, G: 34, B: 56, A: a})
					} else {
						img.SetNRGBA(x, y, color.NRGBA{R: 200, G: 100, B: 50, A: 0})
					}
				}
			}
			got, _, err := parseDIB(dib(img), size)
			if err != nil {
				t.Fatalf("parseDIB failed: %v", err)
			}
			if have, want := got.NRGBAAt(0, 0), img.NRGBAAt(minX, minY); have != want {
				t.Fatalf("pixel (0,0) = %v, want %v", have, want)
			}
		}, homun.WithPropID("ico_dib_odd_subimage"))
	})

	t.Run("encode_bad_size", func(t *testing.T) {
		imgs, _, err := Images(disc(64))
		if err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		if err := Encode(&buf, imgs); err != nil {
			t.Fatal(err)
		}
		homun.Replay(t, "v1:3f309c1c:4:9d3cad6d9560e2c5:03010000", icoParseCorruptProp(buf.Bytes()), homun.WithPropID("ico_parse_corrupt"))
	})
}
