package ggui

import (
	"image/color"
	"math"

	"github.com/ggstaxx/ggfx"
	"github.com/ironpark/ggui/internal/bridge"
	"github.com/ironpark/ggui/internal/render"
)

const (
	maxTextOutlineLogical = 32.0
	maxTextOutlinePx      = 64.0
	maxTextShadowBlur     = 128.0
)

func init() {
	bridge.PaintTextEffects = paintTextEffects
}

func colorAlpha(c color.Color) uint32 {
	if c == nil {
		return 0
	}
	_, _, _, a := c.RGBA()
	return a
}

// paintTextEffects composites glyph-level shadow/glow, circular outline, and
// gradient fill onto c using c's pooled offscreen layers and partial-paint
// damage tracking.
func paintTextEffects(
	c *Canvas,
	bounds Rect,
	gradBounds Rect,
	overhang float64,
	gradient Gradient,
	outlineWidth float64,
	outlineColor color.Color,
	shadow ShadowStyle,
	paintMask func(img *ggfx.Image, monochromeOnly bool) (hasColored bool),
	paintColorOnly func(img *ggfx.Image),
	paintFill func(img *ggfx.Image),
) {
	hasOutline := outlineWidth > 0 && isFinite(outlineWidth) && outlineColor != nil && colorAlpha(outlineColor) > 0
	if hasOutline {
		outlineWidth = min(outlineWidth, maxTextOutlineLogical)
	} else {
		outlineWidth = 0
	}

	hasShadow := shadow.Color != nil && colorAlpha(shadow.Color) > 0 &&
		isFinite(shadow.Offset.X) && isFinite(shadow.Offset.Y) &&
		isFinite(shadow.Blur) && isFinite(shadow.Spread)
	var shadowBlur, shadowSpread float64
	if hasShadow {
		shadowBlur = min(max(shadow.Blur, 0), maxTextShadowBlur)
		shadowSpread = min(max(shadow.Spread, 0), maxTextOutlineLogical)
	}

	hasGradient := !gradient.IsZero()
	if !hasGradient && !hasOutline && !hasShadow {
		if c != nil && c.Image != nil && !c.Image.Bounds().Empty() && paintFill != nil {
			paintFill(c.Image)
		}
		return
	}

	if !(overhang > 0) || !isFinite(overhang) {
		overhang = 0
	}
	base := bounds.Grow(overhang)
	outlineReach := 0.0
	if hasOutline {
		outlineReach = outlineWidth + 1
	}
	shadowReach := 0.0
	if hasShadow {
		shadowReach = shadowSpread + 1.5*shadowBlur + 1
	}

	if c != nil {
		c.drew(base, 0)
		c.noteLoopCover(base, nil)
		if hasOutline {
			c.drew(base, outlineReach)
			c.noteLoopCover(base.Grow(outlineReach), outlineColor)
		}
		if hasShadow {
			shadowBox := Rct(base.Origin.Add(shadow.Offset), base.Size)
			c.drew(shadowBox, shadowReach)
			c.noteLoopCover(shadowBox.Grow(shadowReach), shadow.Color)
		}
	}

	if c == nil || c.Image == nil || c.Image.Bounds().Empty() {
		return
	}

	visRect := base.Grow(outlineReach)
	if hasShadow {
		visRect = visRect.Union(Rct(base.Origin.Add(shadow.Offset), base.Size).Grow(shadowReach))
	}
	if !c.visiblePaintBounds(visRect, 0) {
		return
	}

	scale := c.Scale()
	if !(scale > 0) || !isFinite(scale) {
		scale = 1
	}
	maskPad := max(outlineReach, shadowReach)
	clipMarginPx := int(math.Ceil((maskPad+max(math.Abs(shadow.Offset.X), math.Abs(shadow.Offset.Y)))*scale)) + 2
	visibleClip := c.Image.Bounds().Inset(-clipMarginPx).Intersect(c.root().Image.Bounds())
	maskArea := c.physical(base.Grow(maskPad)).Intersect(visibleClip)
	if maskArea.Empty() {
		return
	}

	outlinePx := min(outlineWidth*scale, maxTextOutlinePx)
	spreadPx := min(shadowSpread*scale, maxTextOutlinePx)
	sigmaPx := (shadowBlur / 2) * scale
	shadowOffsetPx := Pt(shadow.Offset.X*scale, shadow.Offset.Y*scale)

	c.scratch(maskArea, clearExact, func(mask *ggfx.Image) {
		if !hasGradient {
			hasColored := paintMask(mask, false)
			if hasShadow {
				c.drawMaskedShadow(mask, shadow.Color, shadowOffsetPx, sigmaPx, spreadPx, hasColored)
			}
			if hasOutline {
				c.drawMaskedOutline(mask, outlinePx, outlineColor)
			}
			if paintFill != nil {
				paintFill(c.Image)
			}
			return
		}

		// Gradient mode: render monochrome glyphs into mask so FillGradientMask
		// does not overwrite color emoji; draw color emoji separately on top.
		hasColored := paintMask(mask, true)
		if hasShadow || hasOutline {
			if hasColored && paintColorOnly != nil {
				c.scratch(maskArea, clearNone, func(allMask *ggfx.Image) {
					b := mask.Bounds()
					var copyOp ggfx.DrawImageOptions
					copyOp.Blend = ggfx.BlendCopy
					copyOp.GeoM.Translate(float64(b.Min.X), float64(b.Min.Y))
					allMask.DrawImage(mask, &copyOp)
					paintColorOnly(allMask)
					if hasShadow {
						c.drawMaskedShadow(allMask, shadow.Color, shadowOffsetPx, sigmaPx, spreadPx, true)
					}
					if hasOutline {
						c.drawMaskedOutline(allMask, outlinePx, outlineColor)
					}
				})
			} else {
				if hasShadow {
					c.drawMaskedShadow(mask, shadow.Color, shadowOffsetPx, sigmaPx, spreadPx, false)
				}
				if hasOutline {
					c.drawMaskedOutline(mask, outlinePx, outlineColor)
				}
			}
		}

		gb := gradBounds
		if gb.Empty() {
			gb = bounds
		}
		d := gradient.device(c, gb)
		render.FillGradientMask(c.Image, mask, &d, mask.Bounds().Min)
		if hasColored && paintColorOnly != nil {
			paintColorOnly(c.Image)
		}
	})
}

func (c *Canvas) drawMaskedOutline(mask *ggfx.Image, radiusPx float64, col color.Color) {
	if !(radiusPx > 0) || col == nil {
		return
	}
	if radiusPx <= render.MaxDilateRadius {
		render.DilateMask(c.Image, mask, radiusPx, col, ggfx.BlendSourceOver)
		return
	}
	passes := int(math.Ceil(radiusPx / render.MaxDilateRadius))
	step := radiusPx / float64(passes)
	area := mask.Bounds()
	c.scratch(area, clearNone, func(a *ggfx.Image) {
		render.DilateMask(a, mask, step, color.White, ggfx.BlendCopy)
		if passes == 2 {
			render.DilateMask(c.Image, a, step, col, ggfx.BlendSourceOver)
			return
		}
		c.scratch(area, clearNone, func(b *ggfx.Image) {
			src, dst := a, b
			for range passes - 2 {
				render.DilateMask(dst, src, step, color.White, ggfx.BlendCopy)
				src, dst = dst, src
			}
			render.DilateMask(c.Image, src, step, col, ggfx.BlendSourceOver)
		})
	})
}

func (c *Canvas) drawMaskedShadow(mask *ggfx.Image, col color.Color, offsetPx Point, sigmaPx, spreadPx float64, hasColored bool) {
	if col == nil {
		return
	}
	composite := func(src *ggfx.Image) {
		b := src.Bounds()
		var op ggfx.DrawImageOptions
		op.ColorScale.ScaleWithColor(col)
		op.GeoM.Translate(float64(b.Min.X)+offsetPx.X, float64(b.Min.Y)+offsetPx.Y)
		c.Image.DrawImage(src, &op)
	}
	if !(spreadPx > 0) && !(sigmaPx > 0) && !hasColored {
		composite(mask)
		return
	}
	area := mask.Bounds()
	c.scratch(area, clearNone, func(sh *ggfx.Image) {
		switch {
		case spreadPx > 0 && spreadPx <= render.MaxDilateRadius:
			render.DilateMask(sh, mask, spreadPx, color.White, ggfx.BlendCopy)
		case spreadPx > render.MaxDilateRadius:
			passes := int(math.Ceil(spreadPx / render.MaxDilateRadius))
			step := spreadPx / float64(passes)
			c.scratch(area, clearNone, func(tmp *ggfx.Image) {
				src, dst := mask, tmp
				if passes%2 == 1 {
					dst = sh
				}
				for i := range passes {
					render.DilateMask(dst, src, step, color.White, ggfx.BlendCopy)
					if i == 0 {
						if dst == sh {
							src, dst = sh, tmp
						} else {
							src, dst = tmp, sh
						}
					} else {
						src, dst = dst, src
					}
				}
			})
		case hasColored:
			// Convert color glyphs' RGB into a pure white alpha mask so
			// ColorScale tints the shadow/glow cleanly to col.
			render.DilateMask(sh, mask, 0, color.White, ggfx.BlendCopy)
		default:
			b := mask.Bounds()
			var copyOp ggfx.DrawImageOptions
			copyOp.Blend = ggfx.BlendCopy
			copyOp.GeoM.Translate(float64(b.Min.X), float64(b.Min.Y))
			sh.DrawImage(mask, &copyOp)
		}
		if sigmaPx > 0 {
			c.blurImage(sh, sigmaPx, false)
		}
		composite(sh)
	})
}
