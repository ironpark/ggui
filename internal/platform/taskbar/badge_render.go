package taskbar

import (
	"image"
	"image/color"
	"math"
	"strings"
	"unicode"
)

// font5x7 is a minimal 5x7 monochrome bitmap font for crisp taskbar overlay
// badges (5 columns wide, 7 rows tall; bit 4 is leftmost pixel).
var font5x7 = map[rune][7]uint8{
	'0': {0x0E, 0x11, 0x13, 0x15, 0x19, 0x11, 0x0E},
	'1': {0x04, 0x0C, 0x04, 0x04, 0x04, 0x04, 0x0E},
	'2': {0x0E, 0x11, 0x01, 0x02, 0x04, 0x08, 0x1F},
	'3': {0x1F, 0x02, 0x04, 0x02, 0x01, 0x11, 0x0E},
	'4': {0x02, 0x06, 0x0A, 0x12, 0x1F, 0x02, 0x02},
	'5': {0x1F, 0x10, 0x1E, 0x01, 0x01, 0x11, 0x0E},
	'6': {0x06, 0x08, 0x10, 0x1E, 0x11, 0x11, 0x0E},
	'7': {0x1F, 0x01, 0x02, 0x04, 0x08, 0x08, 0x08},
	'8': {0x0E, 0x11, 0x11, 0x0E, 0x11, 0x11, 0x0E},
	'9': {0x0E, 0x11, 0x11, 0x0F, 0x01, 0x02, 0x0C},
	'A': {0x0E, 0x11, 0x11, 0x1F, 0x11, 0x11, 0x11},
	'B': {0x1E, 0x11, 0x11, 0x1E, 0x11, 0x11, 0x1E},
	'C': {0x0E, 0x11, 0x10, 0x10, 0x10, 0x11, 0x0E},
	'D': {0x1C, 0x12, 0x11, 0x11, 0x11, 0x12, 0x1C},
	'E': {0x1F, 0x10, 0x10, 0x1E, 0x10, 0x10, 0x1F},
	'F': {0x1F, 0x10, 0x10, 0x1E, 0x10, 0x10, 0x10},
	'G': {0x0E, 0x11, 0x10, 0x17, 0x11, 0x11, 0x0F},
	'H': {0x11, 0x11, 0x11, 0x1F, 0x11, 0x11, 0x11},
	'I': {0x0E, 0x04, 0x04, 0x04, 0x04, 0x04, 0x0E},
	'J': {0x07, 0x02, 0x02, 0x02, 0x02, 0x12, 0x0C},
	'K': {0x11, 0x12, 0x14, 0x18, 0x14, 0x12, 0x11},
	'L': {0x10, 0x10, 0x10, 0x10, 0x10, 0x10, 0x1F},
	'M': {0x11, 0x1B, 0x15, 0x15, 0x11, 0x11, 0x11},
	'N': {0x11, 0x19, 0x15, 0x13, 0x11, 0x11, 0x11},
	'O': {0x0E, 0x11, 0x11, 0x11, 0x11, 0x11, 0x0E},
	'P': {0x1E, 0x11, 0x11, 0x1E, 0x10, 0x10, 0x10},
	'Q': {0x0E, 0x11, 0x11, 0x11, 0x15, 0x12, 0x0D},
	'R': {0x1E, 0x11, 0x11, 0x1E, 0x14, 0x12, 0x11},
	'S': {0x0F, 0x10, 0x10, 0x0E, 0x01, 0x01, 0x1E},
	'T': {0x1F, 0x04, 0x04, 0x04, 0x04, 0x04, 0x04},
	'U': {0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x0E},
	'V': {0x11, 0x11, 0x11, 0x11, 0x11, 0x0A, 0x04},
	'W': {0x11, 0x11, 0x11, 0x15, 0x15, 0x15, 0x0A},
	'X': {0x11, 0x11, 0x0A, 0x04, 0x0A, 0x11, 0x11},
	'Y': {0x11, 0x11, 0x0A, 0x04, 0x04, 0x04, 0x04},
	'Z': {0x1F, 0x01, 0x02, 0x04, 0x08, 0x10, 0x1F},
	'+': {0x00, 0x04, 0x04, 0x1F, 0x04, 0x04, 0x00},
	'-': {0x00, 0x00, 0x00, 0x1F, 0x00, 0x00, 0x00},
	'!': {0x04, 0x04, 0x04, 0x04, 0x04, 0x00, 0x04},
	'?': {0x0E, 0x11, 0x01, 0x02, 0x04, 0x00, 0x04},
	'.': {0x00, 0x00, 0x00, 0x00, 0x00, 0x0C, 0x0C},
	'*': {0x00, 0x15, 0x0E, 0x1F, 0x0E, 0x15, 0x00},
}

// RenderBadgeRGBA rasterizes a taskbar overlay badge for label at size×size
// pixels in premultiplied RGBA. Up to 3 ASCII glyphs are rendered with the
// built-in 5×7 bitmap font; non-ASCII, unsupported symbols, or longer labels
// render as a crisp notification dot. Returns nil for empty labels.
func RenderBadgeRGBA(label string, size int) *image.RGBA {
	trimmed := strings.TrimSpace(label)
	if trimmed == "" {
		return nil
	}
	if size <= 0 {
		size = 16
	}

	var glyphs [][7]uint8
	renderDot := false
	runes := []rune(trimmed)
	if len(runes) > 3 {
		renderDot = true
	} else {
		for _, r := range runes {
			g, ok := font5x7[unicode.ToUpper(r)]
			if !ok {
				renderDot = true
				break
			}
			glyphs = append(glyphs, g)
		}
	}

	// Render into an internal hi-res canvas when needed so 3 glyphs at 16px and
	// circular edges are clean and legible, then downsample if necessary.
	workSize := size
	if !renderDot && len(glyphs) == 3 && workSize < 24 {
		workSize = size * 2
	} else if workSize < 16 {
		workSize = 16
	}

	canvas := image.NewRGBA(image.Rect(0, 0, workSize, workSize))

	// Draw circular red badge with a crisp white rim.
	cx := float64(workSize) / 2.0
	cy := float64(workSize) / 2.0
	outerR := float64(workSize)/2.0 - 0.5
	borderW := math.Max(1.0, float64(workSize)/14.0)
	innerR := outerR - borderW

	badgeFill := color.NRGBA{R: 229, G: 57, B: 53, A: 255}
	badgeBorder := color.NRGBA{R: 255, G: 255, B: 255, A: 235}

	for y := range workSize {
		for x := range workSize {
			dx := float64(x) + 0.5 - cx
			dy := float64(y) + 0.5 - cy
			dist := math.Hypot(dx, dy)
			outerCov := clamp01(outerR + 0.5 - dist)
			if outerCov <= 0 {
				continue
			}
			innerCov := clamp01(innerR + 0.5 - dist)
			// Blend border and interior fill.
			r := lerp(float64(badgeBorder.R), float64(badgeFill.R), innerCov)
			g := lerp(float64(badgeBorder.G), float64(badgeFill.G), innerCov)
			b := lerp(float64(badgeBorder.B), float64(badgeFill.B), innerCov)
			a := lerp(float64(badgeBorder.A), float64(badgeFill.A), innerCov) * outerCov
			blendOverRGBA(canvas, x, y, uint8(math.Round(r)), uint8(math.Round(g)), uint8(math.Round(b)), uint8(math.Round(a)))
		}
	}

	if renderDot {
		// Inner white indicator dot for non-ASCII / symbol / overflow badges.
		dotR := math.Max(2.0, float64(workSize)*0.22)
		for y := range workSize {
			for x := range workSize {
				dx := float64(x) + 0.5 - cx
				dy := float64(y) + 0.5 - cy
				cov := clamp01(dotR + 0.5 - math.Hypot(dx, dy))
				if cov > 0 {
					blendOverRGBA(canvas, x, y, 255, 255, 255, uint8(math.Round(255*cov)))
				}
			}
		}
	} else {
		// Fit 1..3 glyphs of 5x7 inside the inner circle.
		const glyphW, glyphH = 5, 7
		gap := 1
		totalW := len(glyphs)*glyphW + (len(glyphs)-1)*gap
		scale := 1
		if workSize >= 28 && totalW*2 <= workSize-6 && glyphH*2 <= workSize-6 {
			scale = 2
		} else if workSize >= 44 && totalW*3 <= workSize-8 && glyphH*3 <= workSize-8 {
			scale = 3
		}
		drawW := totalW * scale
		drawH := glyphH * scale
		startX := (workSize - drawW) / 2
		startY := (workSize - drawH) / 2

		for gi, g := range glyphs {
			gx0 := startX + gi*(glyphW+gap)*scale
			for row := range glyphH {
				bits := g[row]
				for col := range glyphW {
					if bits&(1<<uint(4-col)) == 0 {
						continue
					}
					for sy := range scale {
						for sx := range scale {
							px := gx0 + col*scale + sx
							py := startY + row*scale + sy
							if px >= 0 && px < workSize && py >= 0 && py < workSize {
								blendOverRGBA(canvas, px, py, 255, 255, 255, 255)
							}
						}
					}
				}
			}
		}
	}

	if workSize == size {
		return canvas
	}
	return downsampleRGBA(canvas, size)
}

// RenderBadgeBGRA returns size×size premultiplied BGRA pixels suitable for
// Windows CreateDIBSection / CreateIconIndirect overlay icons.
func RenderBadgeBGRA(label string, size int) []byte {
	img := RenderBadgeRGBA(label, size)
	if img == nil {
		return nil
	}
	out := make([]byte, len(img.Pix))
	for i := 0; i < len(img.Pix); i += 4 {
		// image.RGBA already stores premultiplied R, G, B, A.
		out[i] = img.Pix[i+2]   // B
		out[i+1] = img.Pix[i+1] // G
		out[i+2] = img.Pix[i]   // R
		out[i+3] = img.Pix[i+3] // A
	}
	return out
}

// RenderDockProgress composites a clean horizontal progress bar over base
// (returning a fresh premultiplied RGBA image). phase controls the animated
// stripe offset in [0, 1) when state == ProgressIndeterminate.
func RenderDockProgress(base *image.RGBA, state ProgressState, value float64, phase float64) *image.RGBA {
	var dst *image.RGBA
	if base != nil && base.Bounds().Dx() > 0 && base.Bounds().Dy() > 0 {
		b := base.Bounds()
		dst = image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
		copy(dst.Pix, base.Pix)
	} else {
		dst = image.NewRGBA(image.Rect(0, 0, 128, 128))
	}

	if state == ProgressNone {
		return dst
	}
	value = NormalizeProgress(value)

	w := dst.Bounds().Dx()
	h := dst.Bounds().Dy()
	marginX := math.Round(float64(w) * 0.08)
	barH := math.Max(8, math.Round(float64(h)*0.15))
	barW := float64(w) - 2*marginX
	if barW < 8 {
		barW = float64(w)
		marginX = 0
	}
	x0 := marginX
	y0 := float64(h) - barH - math.Round(float64(h)*0.08)
	if y0 < 0 {
		y0 = 0
	}
	x1 := x0 + barW
	y1 := y0 + barH
	radius := barH / 2.0

	var fillColor color.NRGBA
	switch state {
	case ProgressPaused:
		fillColor = color.NRGBA{R: 255, G: 159, B: 10, A: 255} // Amber
	case ProgressError:
		fillColor = color.NRGBA{R: 255, G: 69, B: 58, A: 255} // Red
	default:
		fillColor = color.NRGBA{R: 10, G: 132, B: 255, A: 255} // Blue
	}
	stripeColor := color.NRGBA{R: 112, G: 215, B: 255, A: 255}

	trackBg := color.NRGBA{R: 28, G: 28, B: 32, A: 225}
	trackBorder := color.NRGBA{R: 255, G: 255, B: 255, A: 200}

	border := math.Max(1.0, barH*0.10)
	ix0 := x0 + border
	iy0 := y0 + border
	ix1 := x1 - border
	iy1 := y1 - border
	innerRadius := math.Max(1.0, (iy1-iy0)/2.0)
	innerW := math.Max(0, ix1-ix0)
	fillEndX := ix0 + innerW*value

	stripePeriod := math.Max(10.0, barH*1.1)
	phaseShift := math.Mod(phase, 1.0)
	if phaseShift < 0 {
		phaseShift += 1.0
	}

	minY := max(0, int(math.Floor(y0))-1)
	maxY := min(h, int(math.Ceil(y1))+1)
	minX := max(0, int(math.Floor(x0))-1)
	maxX := min(w, int(math.Ceil(x1))+1)

	for py := minY; py < maxY; py++ {
		fy := float64(py) + 0.5
		for px := minX; px < maxX; px++ {
			fx := float64(px) + 0.5
			outerDist := capsuleSDF(fx, fy, x0, y0, x1, y1, radius)
			outerCov := clamp01(0.5 - outerDist)
			if outerCov <= 0 {
				continue
			}

			innerDist := capsuleSDF(fx, fy, ix0, iy0, ix1, iy1, innerRadius)
			innerCov := clamp01(0.5 - innerDist)

			// Track + border layer.
			tr := lerp(float64(trackBorder.R), float64(trackBg.R), innerCov)
			tg := lerp(float64(trackBorder.G), float64(trackBg.G), innerCov)
			tb := lerp(float64(trackBorder.B), float64(trackBg.B), innerCov)
			ta := lerp(float64(trackBorder.A), float64(trackBg.A), innerCov) * outerCov
			blendOverRGBA(dst, px, py, uint8(math.Round(tr)), uint8(math.Round(tg)), uint8(math.Round(tb)), uint8(math.Round(ta)))

			if innerCov <= 0 {
				continue
			}

			if state == ProgressIndeterminate {
				diag := (fx - ix0) + (fy - iy0) - phaseShift*stripePeriod
				pos := math.Mod(diag, stripePeriod)
				if pos < 0 {
					pos += stripePeriod
				}
				c := fillColor
				if pos < stripePeriod*0.45 {
					c = stripeColor
				}
				blendOverRGBA(dst, px, py, c.R, c.G, c.B, uint8(math.Round(float64(c.A)*innerCov)))
			} else if value > 0 {
				fillCov := clamp01(fillEndX - fx + 0.5)
				cov := innerCov * fillCov
				if cov > 0 {
					blendOverRGBA(dst, px, py, fillColor.R, fillColor.G, fillColor.B, uint8(math.Round(float64(fillColor.A)*cov)))
				}
			}
		}
	}
	return dst
}

// capsuleSDF returns the signed distance from (px, py) to a horizontal rounded
// rectangle [x0, x1] × [y0, y1] with corner radius r (negative inside).
func capsuleSDF(px, py, x0, y0, x1, y1, r float64) float64 {
	cx := (x0 + x1) * 0.5
	cy := (y0 + y1) * 0.5
	hx := math.Max(0, (x1-x0)*0.5-r)
	hy := math.Max(0, (y1-y0)*0.5-r)
	dx := math.Abs(px-cx) - hx
	dy := math.Abs(py-cy) - hy
	out := math.Hypot(math.Max(dx, 0), math.Max(dy, 0))
	in := math.Min(math.Max(dx, dy), 0)
	return out + in - r
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

// blendOverRGBA composites straight (r,g,b,a) over premultiplied dst pixel.
func blendOverRGBA(dst *image.RGBA, x, y int, r, g, b, a uint8) {
	if a == 0 {
		return
	}
	off := dst.PixOffset(x, y)
	if a == 255 {
		dst.Pix[off] = r
		dst.Pix[off+1] = g
		dst.Pix[off+2] = b
		dst.Pix[off+3] = 255
		return
	}
	sa := uint32(a)
	inv := 255 - sa
	sr := (uint32(r) * sa) / 255
	sg := (uint32(g) * sa) / 255
	sb := (uint32(b) * sa) / 255

	dr := uint32(dst.Pix[off])
	dg := uint32(dst.Pix[off+1])
	db := uint32(dst.Pix[off+2])
	da := uint32(dst.Pix[off+3])

	dst.Pix[off] = uint8(min(255, sr+(dr*inv+127)/255))
	dst.Pix[off+1] = uint8(min(255, sg+(dg*inv+127)/255))
	dst.Pix[off+2] = uint8(min(255, sb+(db*inv+127)/255))
	dst.Pix[off+3] = uint8(min(255, sa+(da*inv+127)/255))
}

func downsampleRGBA(src *image.RGBA, dstSize int) *image.RGBA {
	srcSize := src.Bounds().Dx()
	dst := image.NewRGBA(image.Rect(0, 0, dstSize, dstSize))
	scale := float64(srcSize) / float64(dstSize)
	for dy := range dstSize {
		sy0 := int(math.Floor(float64(dy) * scale))
		sy1 := int(math.Ceil(float64(dy+1) * scale))
		if sy1 <= sy0 {
			sy1 = sy0 + 1
		}
		if sy1 > srcSize {
			sy1 = srcSize
		}
		for dx := range dstSize {
			sx0 := int(math.Floor(float64(dx) * scale))
			sx1 := int(math.Ceil(float64(dx+1) * scale))
			if sx1 <= sx0 {
				sx1 = sx0 + 1
			}
			if sx1 > srcSize {
				sx1 = srcSize
			}
			var r, g, b, a, n uint32
			for sy := sy0; sy < sy1; sy++ {
				for sx := sx0; sx < sx1; sx++ {
					off := src.PixOffset(sx, sy)
					r += uint32(src.Pix[off])
					g += uint32(src.Pix[off+1])
					b += uint32(src.Pix[off+2])
					a += uint32(src.Pix[off+3])
					n++
				}
			}
			if n > 0 {
				off := dst.PixOffset(dx, dy)
				dst.Pix[off] = uint8((r + n/2) / n)
				dst.Pix[off+1] = uint8((g + n/2) / n)
				dst.Pix[off+2] = uint8((b + n/2) / n)
				dst.Pix[off+3] = uint8((a + n/2) / n)
			}
		}
	}
	return dst
}
