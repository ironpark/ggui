//go:build !darwin && !windows && !js

package platform

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

func TestToPNG(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 4, 3))
	src.Set(1, 1, color.RGBA{R: 255, A: 255})
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, src, nil); err != nil {
		t.Fatal(err)
	}
	out, ok := toPNG(buf.Bytes())
	if !ok {
		t.Fatal("toPNG failed on a JPEG")
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(out))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Width != 4 || cfg.Height != 3 {
		t.Fatalf("got %dx%d, want 4x3", cfg.Width, cfg.Height)
	}
	if _, ok := toPNG([]byte("not an image")); ok {
		t.Fatal("toPNG took bytes that are no image")
	}
}
