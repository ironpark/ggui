package render

import (
	"image"
	"image/color"
	"testing"

	"github.com/ironpark/ggfx"
)

func TestStagingBucketAndPool(t *testing.T) {
	cases := []struct {
		n       int
		wantIdx int
		wantCap int
	}{
		{1, 0, 1 << minStagingShift},
		{1 << minStagingShift, 0, 1 << minStagingShift},
		{(1 << minStagingShift) + 1, 1, 1 << (minStagingShift + 1)},
		{1024 * 768 * 4, 10, 4 << 20},
		{maxStagingBytes, maxStagingShift - minStagingShift, maxStagingBytes},
	}
	for _, tc := range cases {
		if got := stagingBucket(tc.n); got != tc.wantIdx {
			t.Fatalf("stagingBucket(%d) = %d, want %d", tc.n, got, tc.wantIdx)
		}
		bp, pooled := getStagingBuf(tc.n)
		if !pooled {
			t.Fatalf("getStagingBuf(%d) pooled=false, want true", tc.n)
		}
		if cap(*bp) != tc.wantCap {
			t.Fatalf("getStagingBuf(%d) cap=%d, want %d", tc.n, cap(*bp), tc.wantCap)
		}
		putStagingBuf(bp, pooled)
	}

	// Oversized buffer (> maxStagingBytes) must not be pooled.
	bp, pooled := getStagingBuf(maxStagingBytes + 4)
	if pooled {
		t.Fatalf("oversized staging buffer should not be pooled")
	}
	if len(*bp) != maxStagingBytes+4 {
		t.Fatalf("oversized len = %d, want %d", len(*bp), maxStagingBytes+4)
	}
	putStagingBuf(bp, pooled)
}

func TestNewTextureFormats(t *testing.T) {
	ycc := image.NewYCbCr(image.Rect(0, 0, 33, 19), image.YCbCrSubsampleRatio420)
	for i := range ycc.Y {
		ycc.Y[i] = uint8(i)
	}
	nrgba := image.NewNRGBA(image.Rect(0, 0, 17, 13))
	nrgba.SetNRGBA(5, 5, color.NRGBA{200, 100, 50, 128})
	rgba := image.NewRGBA(image.Rect(0, 0, 24, 16))
	rgbaSub := rgba.SubImage(image.Rect(3, 2, 19, 14))
	alpha := image.NewAlpha(image.Rect(0, 0, 16, 16))

	for _, tc := range []struct {
		name string
		img  image.Image
		fmt  ggfx.PixelFormat
	}{
		{"YCbCr", ycc, ggfx.PixelFormatRGBA},
		{"NRGBA", nrgba, ggfx.PixelFormatRGBA},
		{"RGBA", rgba, ggfx.PixelFormatRGBA},
		{"RGBASub", rgbaSub, ggfx.PixelFormatRGBA},
		{"Alpha", alpha, ggfx.PixelFormatAlpha},
	} {
		tex := NewTextureOf(tc.img, tc.fmt)
		if tex == nil {
			t.Fatalf("%s: NewTextureOf returned nil", tc.name)
		}
		if got, want := tex.Bounds().Size(), tc.img.Bounds().Size(); got != want {
			t.Fatalf("%s: bounds size = %v, want %v", tc.name, got, want)
		}
		if tex.Format() != tc.fmt {
			t.Fatalf("%s: format = %v, want %v", tc.name, tex.Format(), tc.fmt)
		}
		tex.Deallocate()
	}
}
