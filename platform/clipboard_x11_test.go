//go:build !darwin && !windows && !js

package platform

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"testing"

	"golang.org/x/image/bmp"
)

// testImage is a small image with a pixel unlike the rest.
func testImage() *image.Paletted {
	img := image.NewPaletted(image.Rect(0, 0, 4, 3), color.Palette{color.Black, color.White})
	img.SetColorIndex(1, 1, 1)
	return img
}

func encodeJPEG(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, testImage(), nil); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func encodeBMP(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := bmp.Encode(&buf, testImage()); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func encodeGIF(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := gif.Encode(&buf, testImage(), nil); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// wantPNG fails t unless out is a PNG of the test image's size.
func wantPNG(t *testing.T, out []byte, ok bool) {
	t.Helper()
	if !ok {
		t.Fatal("got no image")
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(out))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Width != 4 || cfg.Height != 3 {
		t.Fatalf("got %dx%d, want 4x3", cfg.Width, cfg.Height)
	}
}

func TestToPNG(t *testing.T) {
	for typ, data := range map[string][]byte{
		"image/jpeg": encodeJPEG(t),
		"image/bmp":  encodeBMP(t),
		"image/gif":  encodeGIF(t),
	} {
		t.Run(typ, func(t *testing.T) {
			out, ok := toPNG(data, typ)
			wantPNG(t, out, ok)
		})
	}
	if _, ok := toPNG([]byte("not an image"), "image/jpeg"); ok {
		t.Error("took bytes that are no image")
	}
	// The type the clipboard names decides the decoder, not the bytes.
	if _, ok := toPNG(encodeGIF(t), "image/jpeg"); ok {
		t.Error("read a GIF named image/jpeg")
	}
	if _, ok := toPNG(encodeJPEG(t), "image/webp"); ok {
		t.Error("read a type it does not decode")
	}
}

// hugeGIF is a GIF of a few bytes whose header claims 65535x65535 pixels,
// which decoded would take gigabytes.
func hugeGIF() []byte {
	return []byte("GIF89a\xff\xff\xff\xff\x80\x00\x00" + // header, screen
		"\x00\x00\x00\xff\xff\xff" + // a color table of 2
		",\x00\x00\x00\x00\xff\xff\xff\xff\x00" + // a frame filling the screen
		"\x02\x02\x44\x01\x00;")
}

// resizedPNG is a PNG of the test image with the size in its header
// changed to w by h.
func resizedPNG(t *testing.T, w, h uint32) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, testImage()); err != nil {
		t.Fatal(err)
	}
	b := buf.Bytes()
	// The IHDR chunk follows the 8-byte signature: length, type, data, CRC.
	binary.BigEndian.PutUint32(b[16:], w)
	binary.BigEndian.PutUint32(b[20:], h)
	binary.BigEndian.PutUint32(b[29:], crc32.ChecksumIEEE(b[12:29]))
	return b
}

func TestClipboardImageTooLarge(t *testing.T) {
	if _, ok := toPNG(hugeGIF(), "image/gif"); ok {
		t.Error("decoded a GIF of 65535x65535")
	}
	if _, ok := clipboardImage(resizedPNG(t, 4, 3), "image/png"); !ok {
		t.Error("turned away a PNG of 4x3")
	}
	for _, size := range [][2]uint32{{1 << 13, 1 << 14}, {1 << 21, 1}, {40000, 40000}} {
		if _, ok := clipboardImage(resizedPNG(t, size[0], size[1]), "image/png"); ok {
			t.Errorf("took a PNG of %dx%d", size[0], size[1])
		}
	}
}

func TestClipboardImagePNG(t *testing.T) {
	whole := resizedPNG(t, 4, 3)
	if out, ok := clipboardImage(append(bytes.Clone(whole), "junk after IEND"...), "image/png"); !ok || !bytes.Equal(out, whole) {
		t.Errorf("did not trim what follows IEND: ok=%v, %d bytes, want %d", ok, len(out), len(whole))
	}
	for _, n := range []int{0, 8, 20, len(whole) - 1} {
		if _, ok := clipboardImage(whole[:n], "image/png"); ok {
			t.Errorf("took a PNG cut to %d of %d bytes", n, len(whole))
		}
	}
	if _, ok := clipboardImage(encodeGIF(t), "image/png"); ok {
		t.Error("took a GIF as PNG")
	}
}

// fakeClipboard is the clipboard holding offers, keyed by MIME type, as
// clipboardData reads it.
func fakeClipboard(t *testing.T, offers map[string][]byte) {
	t.Helper()
	old := clipboardData
	t.Cleanup(func() { clipboardData = old })
	clipboardData = func(types ...string) ([]byte, string, error) {
		for _, typ := range types {
			if data, ok := offers[typ]; ok {
				return data, typ, nil
			}
		}
		return nil, "", nil
	}
}

func TestReadImage(t *testing.T) {
	whole := resizedPNG(t, 4, 3)
	c := &x11Clipboard{}

	fakeClipboard(t, map[string][]byte{"image/png": whole, "image/jpeg": encodeJPEG(t)})
	if out, ok := c.ReadImage(); !ok || !bytes.Equal(out, whole) {
		t.Errorf("did not give the PNG as it is: ok=%v", ok)
	}

	// A PNG cut short gives way to the JPEG offered with it.
	fakeClipboard(t, map[string][]byte{"image/png": whole[:len(whole)-4], "image/jpeg": encodeJPEG(t)})
	out, ok := c.ReadImage()
	wantPNG(t, out, ok)
	if bytes.Equal(out, whole[:len(whole)-4]) {
		t.Error("gave the PNG cut short")
	}

	for name, offers := range map[string]map[string][]byte{
		"cut PNG only":  {"image/png": whole[:len(whole)-4]},
		"empty PNG":     {"image/png": nil},
		"huge GIF only": {"image/gif": hugeGIF()},
		"text only":     {"text/plain": []byte("text")},
	} {
		fakeClipboard(t, offers)
		if _, ok := c.ReadImage(); ok {
			t.Errorf("%s: gave an image", name)
		}
	}
}

// hugeBMP is the 54-byte header of a BMP of 40000x40000 pixels, which
// decoded would take gigabytes.
func hugeBMP() []byte {
	b := make([]byte, 54)
	copy(b, "BM")
	binary.LittleEndian.PutUint32(b[10:], 54) // pixels follow the headers
	binary.LittleEndian.PutUint32(b[14:], 40) // BITMAPINFOHEADER
	binary.LittleEndian.PutUint32(b[18:], 40000)
	binary.LittleEndian.PutUint32(b[22:], 40000)
	binary.LittleEndian.PutUint16(b[26:], 1)  // planes
	binary.LittleEndian.PutUint16(b[28:], 24) // bits per pixel
	return b
}

func TestClipboardImageHugeBMP(t *testing.T) {
	cfg, err := bmp.DecodeConfig(bytes.NewReader(hugeBMP()))
	if err != nil || cfg.Width != 40000 || cfg.Height != 40000 {
		t.Fatalf("the header does not read as 40000x40000: %v %dx%d", err, cfg.Width, cfg.Height)
	}
	if _, ok := toPNG(hugeBMP(), "image/bmp"); ok {
		t.Error("decoded a BMP of 40000x40000")
	}
}
