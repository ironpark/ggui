package iconimg

import (
	"image"
	"image/color"
	"testing"
)

// Averaging must keep the mean: an image half white and half black, by
// columns, comes out as the gray that is half the light, not half the
// sRGB value, which is what working in linear light buys.
func TestResizeAveragesLight(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	for y := range 64 {
		for x := range 64 {
			v := uint8(0)
			if x%2 == 0 {
				v = 255
			}
			src.SetNRGBA(x, y, color.NRGBA{v, v, v, 255})
		}
	}
	got := Resize(src, 16).NRGBAAt(8, 8)
	// Half of linear white is sRGB 188.
	if got.R < 186 || got.R > 190 || got.A != 255 {
		t.Errorf("resized = %v, want sRGB 188 gray", got)
	}
}

// Premultiplied alpha ensures a transparent pixel's meaningless RGB channels
// never tint the edge of an adjacent opaque shape, and a single Resizer can
// produce multiple output sizes consistently.
func TestResizerPremultipliedAlphaAndReuse(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	for y := range 64 {
		for x := range 64 {
			if x < 32 {
				src.SetNRGBA(x, y, color.NRGBA{220, 30, 30, 255})
			} else {
				src.SetNRGBA(x, y, color.NRGBA{0, 255, 0, 0})
			}
		}
	}
	r := NewResizer(src)
	for _, sz := range []int{32, 16, 15} {
		out := r.Resize(sz)
		if b := out.Bounds(); b.Dx() != sz || b.Dy() != sz {
			t.Fatalf("Resize(%d) bounds = %v", sz, b)
		}
		// At odd size (15), the middle column straddles red opaque and green transparent.
		// Its color must stay pure red (no green bleed), with ~half alpha.
		mid := out.NRGBAAt(sz/2, sz/2)
		if sz == 15 && (mid.R < 215 || mid.G > 35 || mid.A < 120 || mid.A > 135) {
			t.Errorf("Resize(15) edge pixel = %v, want pure red with ~50%% alpha", mid)
		}
	}
}
