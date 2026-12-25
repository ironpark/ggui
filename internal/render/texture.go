package render

import (
	"image"
	"math/bits"
	"sync"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui/internal/pixelconv"
)

// LargeImage is the side past which an image is a texture of its own: the
// atlas would round it up to a page of powers of two, 2048×2048 and 16 MB
// for a 1254-pixel square, and it packs badly with the small images the
// atlas batches.
const LargeImage = 512

const (
	minStagingShift = 12 // 4 KiB
	maxStagingShift = 24 // 16 MiB
	maxStagingBytes = 1 << maxStagingShift
)

// stagingPools holds power-of-two scratch buffers for converting non-RGBA
// images to tightly packed RGBA pixels prior to WritePixels upload. Buffers
// larger than maxStagingBytes are not pooled so huge textures are not retained.
var stagingPools [maxStagingShift - minStagingShift + 1]sync.Pool

func stagingBucket(n int) int {
	if n <= 1<<minStagingShift {
		return 0
	}
	return bits.Len(uint(n-1)) - minStagingShift
}

func getStagingBuf(n int) (*[]byte, bool) {
	if n > maxStagingBytes {
		b := make([]byte, n)
		return &b, false
	}
	idx := stagingBucket(n)
	if p, ok := stagingPools[idx].Get().(*[]byte); ok {
		return p, true
	}
	b := make([]byte, 1<<(idx+minStagingShift))
	return &b, true
}

func putStagingBuf(p *[]byte, pooled bool) {
	if !pooled || p == nil {
		return
	}
	c := cap(*p)
	if c < 1<<minStagingShift || c > maxStagingBytes {
		return
	}
	stagingPools[stagingBucket(c)].Put(p)
}

// Large reports whether a w×h image is past LargeImage on a side.
func Large(w, h int) bool { return w > LargeImage || h > LargeImage }

// NewTexture uploads img, a texture of exactly its size when it is large.
func NewTexture(img image.Image) *ggfx.Image { return NewTextureOf(img, ggfx.PixelFormatRGBA) }

// NewTextureOf is NewTexture in format f: [ggfx.PixelFormatAlpha] keeps
// only img's alpha, for a white mask to tint.
func NewTextureOf(img image.Image, f ggfx.PixelFormat) *ggfx.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if f != ggfx.PixelFormatRGBA || w <= 0 || h <= 0 {
		return newTextureDirect(img, f, w, h)
	}
	switch m := img.(type) {
	case *ggfx.Image:
		return newTextureDirect(img, f, w, h)
	case *image.RGBA:
		if len(m.Pix) == 4*w*h && (h == 1 || m.Stride == 4*w) {
			return newTextureDirect(img, f, w, h)
		}
	}

	n := 4 * w * h
	bp, pooled := getStagingBuf(n)
	defer putStagingBuf(bp, pooled)
	buf := (*bp)[:n]

	dst := image.RGBA{
		Pix:    buf,
		Stride: 4 * w,
		Rect:   image.Rect(0, 0, w, h),
	}
	pixelconv.DrawToRGBA(&dst, img)

	tex := ggfx.NewImageWithOptions(image.Rect(0, 0, w, h), &ggfx.NewImageOptions{
		Unmanaged: Large(w, h),
		Format:    f,
	})
	tex.WritePixels(buf)
	return tex
}

func newTextureDirect(img image.Image, f ggfx.PixelFormat, w, h int) *ggfx.Image {
	op := &ggfx.NewImageFromImageOptions{Format: f}
	if Large(w, h) {
		op.Unmanaged = true
	}
	return ggfx.NewImageFromImageWithOptions(img, op)
}

// NewBlank makes a clear w×h image to draw into, a texture of exactly its
// size when it is large.
func NewBlank(w, h int) *ggfx.Image { return NewBlankOf(w, h, ggfx.PixelFormatRGBA) }

// NewBlankOf is NewBlank in format f: [ggfx.PixelFormatAlpha] for white
// coverage drawn into it, such as a mask.
func NewBlankOf(w, h int, f ggfx.PixelFormat) *ggfx.Image {
	return ggfx.NewImageWithOptions(image.Rect(0, 0, w, h), &ggfx.NewImageOptions{Unmanaged: Large(w, h), Format: f})
}
