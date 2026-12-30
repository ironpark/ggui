// Package pixelconv provides SIMD-accelerated, bit-exact pixel format
// conversions to premultiplied *image.RGBA matching Go's standard library
// image/draw output.
package pixelconv

import (
	"image"
	"image/draw"
)

// DrawToRGBA writes src into dst (aligning src.Bounds().Min with dst.Rect.Min)
// using fast SIMD kernels for *image.YCbCr and *image.NRGBA, row copies for
// *image.RGBA, and falling back to image/draw for all other image types.
func DrawToRGBA(dst *image.RGBA, src image.Image) {
	if dst == nil || src == nil || dst.Rect.Empty() || src.Bounds().Empty() {
		return
	}
	switch s := src.(type) {
	case *image.YCbCr:
		if YCbCrToRGBA(dst, s) {
			return
		}
	case *image.NRGBA:
		NRGBAToRGBA(dst, s)
		return
	case *image.RGBA:
		copyRGBA(dst, s)
		return
	}
	draw.Draw(dst, dst.Rect, src, src.Bounds().Min, draw.Src)
}

// DrawToRGBAAt copies src starting at sp into dst within r using draw.Src
// semantics, using SIMD fast paths for *image.RGBA, *image.NRGBA, and
// *image.YCbCr sub-rectangles without heap allocations.
func DrawToRGBAAt(dst *image.RGBA, r image.Rectangle, src image.Image, sp image.Point) {
	if dst == nil || src == nil {
		return
	}
	dr := r.Intersect(dst.Rect)
	if dr.Empty() {
		return
	}
	sp = sp.Add(dr.Min.Sub(r.Min))
	sb := src.Bounds()
	sr := image.Rectangle{Min: sp, Max: sp.Add(dr.Size())}.Intersect(sb)
	if sr.Empty() {
		return
	}
	dr = image.Rectangle{Min: dr.Min.Add(sr.Min.Sub(sp)), Max: dr.Min.Add(sr.Max.Sub(sp))}
	dstSub := image.RGBA{
		Pix:    dst.Pix[dst.PixOffset(dr.Min.X, dr.Min.Y):],
		Stride: dst.Stride,
		Rect:   dr,
	}
	switch s := src.(type) {
	case *image.RGBA:
		srcSub := image.RGBA{
			Pix:    s.Pix[s.PixOffset(sr.Min.X, sr.Min.Y):],
			Stride: s.Stride,
			Rect:   sr,
		}
		copyRGBA(&dstSub, &srcSub)
		return
	case *image.NRGBA:
		srcSub := image.NRGBA{
			Pix:    s.Pix[s.PixOffset(sr.Min.X, sr.Min.Y):],
			Stride: s.Stride,
			Rect:   sr,
		}
		NRGBAToRGBA(&dstSub, &srcSub)
		return
	case *image.YCbCr:
		if sr == s.Rect {
			if YCbCrToRGBA(&dstSub, s) {
				return
			}
		} else if sub, ok := s.SubImage(sr).(*image.YCbCr); ok && YCbCrToRGBA(&dstSub, sub) {
			return
		}
	}
	draw.Draw(dst, dr, src, sr.Min, draw.Src)
}

func copyRGBA(dst, src *image.RGBA) {
	w := min(dst.Rect.Dx(), src.Rect.Dx())
	h := min(dst.Rect.Dy(), src.Rect.Dy())
	if w <= 0 || h <= 0 {
		return
	}
	rowBytes := 4 * w
	if dst.Stride == rowBytes && src.Stride == rowBytes {
		copy(dst.Pix[:rowBytes*h], src.Pix[:rowBytes*h])
		return
	}
	for y := range h {
		dOff := y * dst.Stride
		sOff := y * src.Stride
		copy(dst.Pix[dOff:dOff+rowBytes], src.Pix[sOff:sOff+rowBytes])
	}
}

// NRGBAToRGBA converts straight-alpha NRGBA pixels from src into premultiplied
// RGBA pixels in dst (aligning src.Rect.Min with dst.Rect.Min). The output is
// bit-exact with Go's standard library image/draw (drawNRGBASrc) for all
// 256×256 (channel, alpha) combinations.
func NRGBAToRGBA(dst *image.RGBA, src *image.NRGBA) {
	w := min(dst.Rect.Dx(), src.Rect.Dx())
	h := min(dst.Rect.Dy(), src.Rect.Dy())
	if w <= 0 || h <= 0 {
		return
	}
	rowBytes := 4 * w
	if dst.Stride == rowBytes && src.Stride == rowBytes {
		total := w * h
		nrgbaRowConv(dst.Pix[:4*total], src.Pix[:4*total], total)
		return
	}
	for y := range h {
		dOff := y * dst.Stride
		sOff := y * src.Stride
		nrgbaRowConv(dst.Pix[dOff:dOff+rowBytes], src.Pix[sOff:sOff+rowBytes], w)
	}
}

func nrgbaRowConv(dst, src []byte, n int) {
	i := 0
	if nrgbaSIMDStep > 0 {
		if vec := n &^ (nrgbaSIMDStep - 1); vec > 0 {
			nrgbaRowSIMD(&dst[0], &src[0], vec)
			i = vec
		}
	}
	for ; i < n; i++ {
		off := i * 4
		s := src[off : off+4 : off+4]
		d := dst[off : off+4 : off+4]
		a := uint32(s[3])
		// Bit-exact with stdlib drawNRGBASrc: ((c * (a * 0x101)) / 0xff) >> 8.
		// Verified exhaustively for all 65,536 (c, a) pairs:
		//   p = c * a
		//   (p + ((p + (p >> 8)) >> 7)) >> 8
		pr := uint32(s[0]) * a
		pg := uint32(s[1]) * a
		pb := uint32(s[2]) * a
		d[0] = uint8((pr + ((pr + (pr >> 8)) >> 7)) >> 8)
		d[1] = uint8((pg + ((pg + (pg >> 8)) >> 7)) >> 8)
		d[2] = uint8((pb + ((pb + (pb >> 8)) >> 7)) >> 8)
		d[3] = uint8(a)
	}
}

// YCbCrToRGBA converts YCbCr pixels from src into RGBA pixels in dst (aligning
// src.Rect.Min with dst.Rect.Min) using Go's exact BT.601 fixed-point math
// (bit-exact with image/color.YCbCrToRGB and image/draw).
//
// Supported subsample ratios are 4:2:0, 4:2:2, and 4:4:4. For other subsample
// ratios (e.g. 4:4:0, 4:1:1, 4:1:0), it returns false without modifying dst.
func YCbCrToRGBA(dst *image.RGBA, src *image.YCbCr) bool {
	switch src.SubsampleRatio {
	case image.YCbCrSubsampleRatio420,
		image.YCbCrSubsampleRatio422,
		image.YCbCrSubsampleRatio444:
	default:
		return false
	}

	w := min(dst.Rect.Dx(), src.Rect.Dx())
	h := min(dst.Rect.Dy(), src.Rect.Dy())
	if w <= 0 || h <= 0 {
		return true
	}

	switch src.SubsampleRatio {
	case image.YCbCrSubsampleRatio444:
		ycbcr444ToRGBA(dst, src, w, h)
	case image.YCbCrSubsampleRatio422:
		ycbcr42xToRGBA(dst, src, w, h, false)
	case image.YCbCrSubsampleRatio420:
		ycbcr42xToRGBA(dst, src, w, h, true)
	}
	return true
}

func ycbcr444ToRGBA(dst *image.RGBA, src *image.YCbCr, w, h int) {
	vec := 0
	if ycbcr444SIMDStep > 0 {
		vec = w &^ (ycbcr444SIMDStep - 1)
	}
	for y := range h {
		dRow := dst.Pix[y*dst.Stride : y*dst.Stride+4*w]
		yRow := src.Y[y*src.YStride : y*src.YStride+w]
		cbRow := src.Cb[y*src.CStride : y*src.CStride+w]
		crRow := src.Cr[y*src.CStride : y*src.CStride+w]

		x := 0
		if vec > 0 {
			ycbcr444RowSIMD(&dRow[0], &yRow[0], &cbRow[0], &crRow[0], vec)
			x = vec
		}
		for ; x < w; x++ {
			r, g, b := ycbcrPixel(yRow[x], cbRow[x], crRow[x])
			d := dRow[4*x : 4*x+4 : len(dRow)]
			d[0] = r
			d[1] = g
			d[2] = b
			d[3] = 255
		}
	}
}

func ycbcr42xToRGBA(dst *image.RGBA, src *image.YCbCr, w, h int, verticalSubsample bool) {
	minX := src.Rect.Min.X
	minY := src.Rect.Min.Y
	minXHalf := minX / 2
	minYHalf := minY / 2
	xEnd := minX + w

	for y := range h {
		sy := minY + y
		diRow := y * dst.Stride
		yiRow := y * src.YStride
		var ciRow int
		if verticalSubsample {
			ciRow = (sy/2 - minYHalf) * src.CStride
		} else {
			ciRow = y * src.CStride
		}

		sx := minX
		// Handle negative coordinates (where Go's truncating sx/2 is non-uniform
		// across zero) and any odd starting X so the SIMD span starts at an even
		// non-negative sx where pairs (2k, 2k+1) share chroma index ci.
		for sx < xEnd && (sx < 0 || sx&1 != 0) {
			dx := sx - minX
			ci := ciRow + (sx/2 - minXHalf)
			r, g, b := ycbcrPixel(src.Y[yiRow+dx], src.Cb[ci], src.Cr[ci])
			d := dst.Pix[diRow+4*dx : diRow+4*dx+4]
			d[0] = r
			d[1] = g
			d[2] = b
			d[3] = 255
			sx++
		}

		if ycbcr42xSIMDStep > 0 {
			rem := xEnd - sx
			if vec := rem &^ (ycbcr42xSIMDStep - 1); vec > 0 {
				dx := sx - minX
				di := diRow + 4*dx
				yi := yiRow + dx
				ci := ciRow + (sx/2 - minXHalf)
				dSlice := dst.Pix[di : di+4*vec]
				ySlice := src.Y[yi : yi+vec]
				cbSlice := src.Cb[ci : ci+vec/2]
				crSlice := src.Cr[ci : ci+vec/2]
				ycbcr42xRowSIMD(&dSlice[0], &ySlice[0], &cbSlice[0], &crSlice[0], vec)
				sx += vec
			}
		}

		for ; sx < xEnd; sx++ {
			dx := sx - minX
			ci := ciRow + (sx/2 - minXHalf)
			r, g, b := ycbcrPixel(src.Y[yiRow+dx], src.Cb[ci], src.Cr[ci])
			d := dst.Pix[diRow+4*dx : diRow+4*dx+4]
			d[0] = r
			d[1] = g
			d[2] = b
			d[3] = 255
		}
	}
}

// ycbcrPixel matches image/color.YCbCrToRGB and image/internal/imageutil.DrawYCbCr.
func ycbcrPixel(y, cb, cr uint8) (uint8, uint8, uint8) {
	yy1 := int32(y) * 0x10101
	cb1 := int32(cb) - 128
	cr1 := int32(cr) - 128

	r := yy1 + 91881*cr1
	if uint32(r)&0xff000000 == 0 {
		r >>= 16
	} else {
		r = ^(r >> 31)
	}

	g := yy1 - 22554*cb1 - 46802*cr1
	if uint32(g)&0xff000000 == 0 {
		g >>= 16
	} else {
		g = ^(g >> 31)
	}

	b := yy1 + 116130*cb1
	if uint32(b)&0xff000000 == 0 {
		b >>= 16
	} else {
		b = ^(b >> 31)
	}

	return uint8(r), uint8(g), uint8(b)
}
