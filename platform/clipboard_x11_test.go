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
	if _, ok := toPNG(encodeJPEG(t), "image/bmp"); ok {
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
	if !clipboardImageFits(png.DecodeConfig, resizedPNG(t, 4, 3)) {
		t.Error("turned away a PNG of 4x3")
	}
	for _, size := range [][2]uint32{{1 << 13, 1 << 14}, {1 << 21, 1}, {40000, 40000}} {
		if clipboardImageFits(png.DecodeConfig, resizedPNG(t, size[0], size[1])) {
			t.Errorf("took a PNG of %dx%d", size[0], size[1])
		}
	}
}
