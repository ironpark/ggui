package text

import (
	"image"
	"math"
	"slices"

	"github.com/ggstaxx/ggfx"
	"golang.org/x/image/math/fixed"
)

// CachedGlyph is a compact (32-byte) laid-out glyph for repeated drawing via
// [DrawCachedGlyphs]. Compared to [LazyGlyph] (144 bytes), it stores only the
// glyph pointer, pixel bounds, and subpixel offset, with a single pointer field
// at offset 0 so GC scanning inspects only 8 bytes per glyph.
type CachedGlyph struct {
	glyph     *goTextGlyph
	minX      int32
	minY      int32
	maxX      int32
	maxY      int32
	subpixelX int32 // fixed.Int26_6
	subpixelY int32 // fixed.Int26_6
}

// resolveCachedFace unwraps face to a single *GoTextFace if face can be drawn
// with a single imager by [DrawCachedGlyphs]. For a *MultiFace it returns the
// primary face (m.faces[0]); [AppendCachedGlyphs] returns ok=false whenever any
// glyph requires a fallback face other than m.faces[0].
func resolveCachedFace(face Face) (*GoTextFace, bool) {
	for {
		switch f := face.(type) {
		case *GoTextFace:
			if f == nil {
				return nil, false
			}
			return f, true
		case *LazyFace:
			if f == nil {
				return nil, false
			}
			face = f.get()
		case *LimitedFace:
			if f == nil {
				return nil, false
			}
			face = f.face
		case *MultiFace:
			if f == nil || len(f.faces) == 0 {
				return nil, false
			}
			face = f.faces[0]
		default:
			return nil, false
		}
	}
}

func fitsInt32(v int) bool {
	return v >= math.MinInt32 && v <= math.MaxInt32
}

// AppendCachedGlyphs appends compact cached glyphs for s laid out with face
// (using default LayoutOptions, matching [AppendLazyGlyphs] with nil options)
// to dst, skipping empty-bounds glyphs such as spaces.
//
// It returns (dst, true) when face is a *GoTextFace or single-imager wrapper
// (such as *LazyFace, *LimitedFace, or a *MultiFace whose primary face handles
// every rune in s) and all glyph coordinates fit in int32. Otherwise it leaves
// dst at its original length and returns (dst, false).
//
// AppendCachedGlyphs is concurrent-safe.
func AppendCachedGlyphs(dst []CachedGlyph, s string, face Face) ([]CachedGlyph, bool) {
	if _, ok := resolveCachedFace(face); !ok {
		return dst, false
	}
	if s == "" {
		return dst, true
	}
	origLen := len(dst)
	ok := true
	forEachLine(s, face, nil, func(line string, indexOffset int, originX, originY float64) {
		if !ok {
			return
		}
		dst, ok = appendCachedGlyphsForLine(dst, face, line, originX, originY)
	})
	if !ok {
		clear(dst[origLen:])
		return dst[:origLen], false
	}
	return dst, true
}

func appendCachedGlyphsForLine(dst []CachedGlyph, face Face, line string, originX, originY float64) ([]CachedGlyph, bool) {
	switch f := face.(type) {
	case *GoTextFace:
		return f.appendCachedGlyphsForLine(dst, line, originX, originY)
	case *LazyFace:
		return appendCachedGlyphsForLine(dst, f.get(), line, originX, originY)
	case *LimitedFace:
		filtered := f.unicodeRanges.Filter(line)
		return appendCachedGlyphsForLine(dst, f.face, filtered, originX, originY)
	case *MultiFace:
		if len(f.faces) == 0 {
			return dst, false
		}
		chunks := f.splitText(line)
		for ci, c := range chunks {
			if c.faceIndex == -1 {
				continue
			}
			if c.faceIndex != 0 {
				return dst, false
			}
			t := line[c.textStartIndex:c.textEndIndex]
			var ok bool
			dst, ok = appendCachedGlyphsForLine(dst, f.faces[0], t, originX, originY)
			if !ok {
				return dst, false
			}
			if ci+1 < len(chunks) {
				a := f.faces[0].advanceAt(t, len(t))
				if f.faces[0].direction().isHorizontal() {
					originX += a
				} else {
					originY += a
				}
			}
		}
		return dst, true
	default:
		return dst, false
	}
}

func fitsFixed26_6(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= float64(math.MinInt32)/64 && v <= float64(math.MaxInt32)/64
}

func (g *GoTextFace) appendCachedGlyphsForLine(dst []CachedGlyph, line string, originX, originY float64) ([]CachedGlyph, bool) {
	if !fitsFixed26_6(originX) || !fitsFixed26_6(originY) {
		return dst, false
	}
	origin := fixed.Point26_6{
		X: float64ToFixed26_6(originX),
		Y: float64ToFixed26_6(originY),
	}
	horizontal := g.direction().isHorizontal()
	granularity := granularityFactor(g)
	gs := g.Source.glyphs(line, g)

	dst = slices.Grow(dst, len(gs))
	for i := range gs {
		glyph := &gs[i]
		o := origin.Add(fixed.Point26_6{
			X: glyph.shapingGlyph.XOffset,
			Y: -glyph.shapingGlyph.YOffset,
		})
		bounds, args, hasImage := goTextGlyphImageInfo(g, glyph, o, granularity)
		if hasImage && !bounds.Empty() {
			if !fitsInt32(bounds.Min.X) || !fitsInt32(bounds.Min.Y) || !fitsInt32(bounds.Max.X) || !fitsInt32(bounds.Max.Y) {
				return dst, false
			}
			dst = append(dst, CachedGlyph{
				glyph:     args.glyph,
				minX:      int32(bounds.Min.X),
				minY:      int32(bounds.Min.Y),
				maxX:      int32(bounds.Max.X),
				maxY:      int32(bounds.Max.Y),
				subpixelX: int32(args.subpixelOffset.X),
				subpixelY: int32(args.subpixelOffset.Y),
			})
		}
		if horizontal {
			origin = origin.Add(fixed.Point26_6{
				X: glyph.shapingGlyph.Advance,
				Y: 0,
			})
		} else {
			origin = origin.Add(fixed.Point26_6{
				X: 0,
				Y: -glyph.shapingGlyph.Advance,
			})
		}
	}
	return dst, true
}

// AddCachedGlyphs queues glyphs produced by [AppendCachedGlyphs] for face onto
// dst with options so adjacent calls and lines submit together in a single
// chunked DrawImages pass.
func (b *GlyphBatch) AddCachedGlyphs(dst *ggfx.Image, glyphs []CachedGlyph, face Face, options *DrawOptions) {
	if len(glyphs) == 0 || dst == nil {
		return
	}
	dstBounds := dst.Bounds()
	if dstBounds.Empty() {
		return
	}
	g, ok := resolveCachedFace(face)
	if !ok {
		return
	}
	var drawOp ggfx.DrawImageOptions
	if options != nil {
		drawOp = options.DrawImageOptions
	}
	geoM := drawOp.GeoM
	pure := isPureTranslation(geoM)
	var tx, ty float64
	if pure {
		tx, ty = geoM.Element(0, 2), geoM.Element(1, 2)
	}

	if b.hasEntries {
		compatible := b.dst == dst &&
			b.baseOp.Blend == drawOp.Blend &&
			b.baseOp.Filter == drawOp.Filter &&
			b.baseOp.DisableMipmaps == drawOp.DisableMipmaps &&
			((b.pureTrans && pure) || (!b.pureTrans && !pure && b.baseOp.GeoM == geoM))
		if !compatible {
			b.flushKeepPool()
		}
	}

	// A color glyph must not be tinted by the text color, so only the
	// alpha of the color scale is applied to it (see DrawOptions).
	var colored ggfx.ColorScale
	colored.ScaleAlpha(drawOp.ColorScale.A())

	for i := range glyphs {
		cg := &glyphs[i]
		bounds := image.Rectangle{
			Min: image.Point{X: int(cg.minX), Y: int(cg.minY)},
			Max: image.Point{X: int(cg.maxX), Y: int(cg.maxY)},
		}
		if bounds.Empty() {
			continue
		}
		if pure {
			if !translatedRectOverlaps(tx, ty, bounds, dstBounds) {
				continue
			}
		} else if !transformedRectOverlaps(geoM, bounds, dstBounds) {
			continue
		}
		args := glyphImageArgs{
			glyph: cg.glyph,
			subpixelOffset: fixed.Point26_6{
				X: fixed.Int26_6(cg.subpixelX),
				Y: fixed.Int26_6(cg.subpixelY),
			},
		}
		isColored := g.glyphColored(args)
		if isColored {
			b.hasColored = true
		}
		if b.Filter == GlyphsMonochrome && isColored || b.Filter == GlyphsColorOnly && !isColored {
			continue
		}
		img := g.glyphImage(args)
		if img == nil {
			continue
		}
		if b.entries == nil {
			b.entries = theDrawGlyphEntriesPool.Get()
		}
		if !b.hasEntries {
			b.dst = dst
			b.baseOp = drawOp
			b.baseOp.ColorScale.Reset()
			if pure {
				b.baseOp.GeoM.Reset()
			}
			b.pureTrans = pure
			b.hasEntries = true
		}
		e := ggfx.ImageDraw{
			Image:      img,
			X:          float64(cg.minX) + tx,
			Y:          float64(cg.minY) + ty,
			ColorScale: drawOp.ColorScale,
		}
		if isColored {
			e.ColorScale = colored
		}
		*b.entries = append(*b.entries, e)
		if len(*b.entries) >= maxDrawImagesBatch {
			b.flushChunk()
		}
	}
}

// DrawCachedGlyphs draws glyphs produced by [AppendCachedGlyphs] for face onto
// dst using options, rendering through the same batched DrawImages path as
// [DrawLazyGlyphs].
func DrawCachedGlyphs(dst *ggfx.Image, glyphs []CachedGlyph, face Face, options *DrawOptions) {
	var b GlyphBatch
	b.AddCachedGlyphs(dst, glyphs, face, options)
	b.Flush(dst)
}
