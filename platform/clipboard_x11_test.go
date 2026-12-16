//go:build !darwin && !windows && !js

package platform

import (
	"bytes"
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
