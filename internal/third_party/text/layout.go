// Copyright 2023 The Ebitengine Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package text

import (
	"image"
	"math"
	"slices"

	"github.com/ggstaxx/ggfx"
	"github.com/ggstaxx/ggfx/vector"
	"github.com/ironpark/ggui/internal/third_party/text/internal/textutil"
	"github.com/ironpark/ggui/internal/xutil"
)

// Align is the alignment that determines how to put a text.
type Align int

const (
	AlignStart Align = iota
	AlignCenter
	AlignEnd
)

// DrawOptions represents options for the Draw function.
//
// DrawOptions embeds ggfx.DrawImageOptions.
// DrawImageOptions.GeoM is an additional geometry transformation
// after putting the rendering region along with the specified alignments.
// DrawImageOptions.ColorScale scales the text color.
// For color glyphs like color emojis, only the alpha of ColorScale is
// applied and the other components are ignored, so that the glyphs keep
// their own colors.
type DrawOptions struct {
	ggfx.DrawImageOptions
	LayoutOptions
}

// LayoutOptions represents options for layouting texts.
//
// PrimaryAlign and SecondaryAlign determine where to put the text in the given region at Draw.
// Draw might render the text outside of the specified image bounds, so you might have to specify GeoM to make the text visible.
type LayoutOptions struct {
	// LineSpacing is a distance between two adjacent lines's baselines.
	// The unit is in pixels.
	LineSpacing float64

	// PrimaryAlign is an alignment of the primary direction, in which a text in one line is rendered.
	// The primary direction is the horizontal direction for a horizontal-direction face,
	// and the vertical direction for a vertical-direction face.
	// The meaning of the start and the end depends on the face direction.
	PrimaryAlign Align

	// SecondaryAlign is an alignment of the secondary direction, in which multiple lines are rendered.
	// The secondary direction is the vertical direction for a horizontal-direction face,
	// and the horizontal direction for a vertical-direction face.
	// The meaning of the start and the end depends on the face direction.
	SecondaryAlign Align
}

var theDrawGlyphsPool = xutil.Pool[*[]LazyGlyph]{
	New: func() *[]LazyGlyph {
		// 64 is an arbitrary number for the initial capacity.
		s := make([]LazyGlyph, 0, 64)
		// Return a pointer instead of a slice, or go-vet warns at Put.
		return &s
	},
}

// theDrawGlyphEntriesPool holds the realized glyph images [Draw] collects,
// each with its destination-space translation and color scale, so that it
// draws them in one DrawImages once all are rasterized.
var theDrawGlyphEntriesPool = xutil.Pool[*[]ggfx.ImageDraw]{
	New: func() *[]ggfx.ImageDraw {
		s := make([]ggfx.ImageDraw, 0, 64)
		return &s
	},
}

// Draw draws a given text on a given destination image dst.
// face is the font for text rendering.
//
// New line characters like '\n' put the following text on the next line.
// The next line starts at the position shifted by LayoutOptions.LineSpacing.
// By default, LayoutOptions.LineSpacing is 0, so you need to specify LineSpacing explicitly if you want to put multiple lines.
//
// Glyphs used for rendering are cached in least-recently-used way.
// Then old glyphs might be evicted from the cache.
// As the cache capacity has limit, it is not guaranteed that all the glyphs for runes given at Draw are cached.
//
// It is OK to call Draw with a same text and a same face at every frame in terms of performance.
//
// Draw is concurrent-safe.
//
// # Rendering region
//
// A rectangle region where a text is put is called a 'rendering region'.
// The position of the text in the rendering region is determined by the specified primary and secondary alignments.
//
// The actual rendering position of the rendering region depends on the alignments in DrawOptions.
// By default, if the face's primary direction is left-to-right, the rendering region's upper-left position is (0, 0).
// Note that this is different from text v1. In text v1, (0, 0) is always the origin position.
//
// # Alignments
//
// For horizontal directions, the start and end depends on the face.
// If the face is GoTextFace, the start and the end depend on the Direction property.
// If the face is GoXFace, the start and the end are always left and right respectively.
//
// For vertical directions, the start and end are top and bottom respectively.
//
// If the horizontal alignment is left, the rendering region's left X comes to the destination image's origin (0, 0).
// If the horizontal alignment is center, the rendering region's middle X comes to the origin.
// If the horizontal alignment is right, the rendering region's right X comes to the origin.
//
// If the vertical alignment is top, the rendering region's top Y comes to the destination image's origin (0, 0).
// If the vertical alignment is center, the rendering region's middle Y comes to the origin.
// If the vertical alignment is bottom, the rendering region's bottom Y comes to the origin.
func Draw(dst *ggfx.Image, text string, face Face, options *DrawOptions) {
	var layoutOp LayoutOptions
	var drawOp ggfx.DrawImageOptions

	if options != nil {
		layoutOp = options.LayoutOptions
		drawOp = options.DrawImageOptions
	}

	geoM := drawOp.GeoM
	dstBounds := dst.Bounds()

	glyphs := theDrawGlyphsPool.Get()
	defer func() {
		// Clear the content to avoid memory leaks.
		// The capacity is kept so that the next call to Draw can reuse it.
		*glyphs = slices.Delete(*glyphs, 0, len(*glyphs))
		theDrawGlyphsPool.Put(glyphs)
	}()
	*glyphs = appendLazyGlyphs((*glyphs)[:0], text, face, 0, 0, &layoutOp, newGlyphCull(face, geoM, dstBounds))
	drawLazyGlyphs(dst, *glyphs, &drawOp, nil)
}

// DrawLazyGlyphs draws glyphs, as AppendLazyGlyphs laid them out with no
// LayoutOptions, as Draw would draw their text with options: a widget that
// keeps a text's glyphs from frame to frame draws them without laying the
// text out again.
func DrawLazyGlyphs(dst *ggfx.Image, glyphs []LazyGlyph, options *DrawOptions) {
	var drawOp ggfx.DrawImageOptions
	if options != nil {
		drawOp = options.DrawImageOptions
	}
	drawLazyGlyphs(dst, glyphs, &drawOp, nil)
}

// GlyphColor is the color scale of the glyphs of a stretch of a text: from
// where the GlyphColor before it ends, or the text's start, to End.
type GlyphColor struct {
	End   int
	Scale ggfx.ColorScale
}

// DrawColoredGlyphs is DrawLazyGlyphs with each glyph in the color of the
// text it was shaped from, given by colors in the order of the text, in
// place of the options' ColorScale. The glyphs are drawn as one, so a glyph
// that reaches over its neighbor has its own color there too.
//
// It draws nothing and returns false when a glyph has no one color: a
// ligature of text in two, or text past the last of colors.
func DrawColoredGlyphs(dst *ggfx.Image, glyphs []LazyGlyph, options *DrawOptions, colors []GlyphColor) bool {
	find := glyphColors{colors: colors}
	for i := range glyphs {
		if find.of(&glyphs[i]) == nil {
			return false
		}
	}
	var drawOp ggfx.DrawImageOptions
	if options != nil {
		drawOp = options.DrawImageOptions
	}
	drawLazyGlyphs(dst, glyphs, &drawOp, colors)
	return true
}

// glyphColors finds the colors of glyphs asked about in about the order of
// their text, as shaping leaves them, each from where the last was found.
type glyphColors struct {
	colors []GlyphColor
	i      int // the color found last
	start  int // where its text starts
}

// of returns the color of the whole of g's text, or nil when it has none.
func (c *glyphColors) of(g *LazyGlyph) *ggfx.ColorScale {
	if g.StartIndexInBytes < c.start {
		c.i, c.start = 0, 0
	}
	for c.i < len(c.colors) && c.colors[c.i].End <= g.StartIndexInBytes {
		c.start = c.colors[c.i].End
		c.i++
	}
	if c.i == len(c.colors) || g.EndIndexInBytes > c.colors[c.i].End {
		return nil
	}
	return &c.colors[c.i].Scale
}

const maxPooledGlyphEntries = 4096

// GlyphFilter selects which glyphs a GlyphBatch submits.
type GlyphFilter uint8

const (
	// GlyphsAll draws both monochrome and color glyphs (the default).
	GlyphsAll GlyphFilter = iota
	// GlyphsMonochrome draws only monochrome (alpha-mask) glyphs and records
	// whether any color glyphs were skipped (see GlyphBatch.HasColored).
	GlyphsMonochrome
	// GlyphsColorOnly draws only color glyphs such as color emoji.
	GlyphsColorOnly
)

// GlyphBatch collects realized glyph draws across multiple pieces, runs, or
// lines so they are submitted to dst in a single DrawImages call on Flush.
// The zero value is ready to use. Always call Flush(dst) to submit queued
// glyphs and return the pooled scratch buffer.
type GlyphBatch struct {
	Filter     GlyphFilter
	dst        *ggfx.Image
	entries    *[]ggfx.ImageDraw
	baseOp     ggfx.DrawImageOptions
	pureTrans  bool
	hasEntries bool
	hasColored bool
}

// HasColored reports whether any color glyph was encountered by this batch
// (including color glyphs skipped when Filter is GlyphsMonochrome).
func (b *GlyphBatch) HasColored() bool { return b.hasColored }

// AddLazyGlyphs queues glyphs to be drawn on dst with options.
func (b *GlyphBatch) AddLazyGlyphs(dst *ggfx.Image, glyphs []LazyGlyph, options *DrawOptions) {
	var drawOp ggfx.DrawImageOptions
	if options != nil {
		drawOp = options.DrawImageOptions
	}
	b.add(dst, glyphs, &drawOp, nil)
}

// AddColoredGlyphs queues glyphs to be drawn on dst with per-range colors,
// matching DrawColoredGlyphs. It queues nothing and returns false when a glyph
// spans multiple colors or extends past colors.
func (b *GlyphBatch) AddColoredGlyphs(dst *ggfx.Image, glyphs []LazyGlyph, options *DrawOptions, colors []GlyphColor) bool {
	find := glyphColors{colors: colors}
	for i := range glyphs {
		if find.of(&glyphs[i]) == nil {
			return false
		}
	}
	var drawOp ggfx.DrawImageOptions
	if options != nil {
		drawOp = options.DrawImageOptions
	}
	b.add(dst, glyphs, &drawOp, colors)
	return true
}

func isPureTranslation(g ggfx.GeoM) bool {
	return g.Element(0, 0) == 1 && g.Element(0, 1) == 0 &&
		g.Element(1, 0) == 0 && g.Element(1, 1) == 1
}

func translatedRectOverlaps(tx, ty float64, rect, dst image.Rectangle) bool {
	minX := int(math.Floor(float64(rect.Min.X) + tx))
	minY := int(math.Floor(float64(rect.Min.Y) + ty))
	maxX := int(math.Ceil(float64(rect.Max.X) + tx))
	maxY := int(math.Ceil(float64(rect.Max.Y) + ty))
	return image.Rect(minX, minY, maxX, maxY).Overlaps(dst)
}

func (b *GlyphBatch) add(dst *ggfx.Image, glyphs []LazyGlyph, drawOpIn *ggfx.DrawImageOptions, colors []GlyphColor) {
	if dst == nil || len(glyphs) == 0 {
		return
	}
	dstBounds := dst.Bounds()
	if dstBounds.Empty() {
		return
	}

	drawOp := *drawOpIn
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

	find := glyphColors{colors: colors}

	// Realize images, then draw, in two passes: interleaving DrawImage
	// with glyph realization flushes the pending atlas write-pixels batch
	// on each glyph and fragments draw calls (#3455).
	for i := range glyphs {
		g := &glyphs[i]
		if g.ImageBounds.Empty() {
			continue
		}
		// Cull glyphs whose transformed bounding box does not overlap dst.
		// This avoids rasterizing offscreen glyphs.
		if pure {
			if !translatedRectOverlaps(tx, ty, g.ImageBounds, dstBounds) {
				continue
			}
		} else if !transformedRectOverlaps(geoM, g.ImageBounds, dstBounds) {
			continue
		}
		colored := g.Colored()
		if colored {
			b.hasColored = true
		}
		if b.Filter == GlyphsMonochrome && colored || b.Filter == GlyphsColorOnly && !colored {
			continue
		}
		img := g.Image()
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
			X:          float64(g.ImageBounds.Min.X) + tx,
			Y:          float64(g.ImageBounds.Min.Y) + ty,
			ColorScale: drawOp.ColorScale,
		}
		if len(colors) > 0 {
			e.ColorScale = *find.of(g)
		}
		if colored {
			// A color glyph must not be tinted by the text color, so only
			// the alpha of the color scale is applied to it (see DrawOptions).
			alpha := e.ColorScale.A()
			e.ColorScale.Reset()
			e.ColorScale.ScaleAlpha(alpha)
		}
		*b.entries = append(*b.entries, e)
		if len(*b.entries) >= maxDrawImagesBatch {
			b.flushChunk()
		}
	}
}

// maxDrawImagesBatch caps a single ggfx.Image.DrawImages submission so ggfx's
// internal drawScratch slices (pooled up to 2048 quads) never exceed their
// pool retention limit and get reallocated on every frame.
const maxDrawImagesBatch = 1024

func submitDrawImages(dst *ggfx.Image, entries []ggfx.ImageDraw, op *ggfx.DrawImageOptions) {
	for len(entries) > 0 {
		n := min(len(entries), maxDrawImagesBatch)
		dst.DrawImages(entries[:n], op)
		entries = entries[n:]
	}
}

func (b *GlyphBatch) flushChunk() {
	if b.hasEntries && b.entries != nil && len(*b.entries) > 0 && b.dst != nil {
		submitDrawImages(b.dst, *b.entries, &b.baseOp)
		clear(*b.entries)
		*b.entries = (*b.entries)[:0]
	}
}

func (b *GlyphBatch) flushKeepPool() {
	if b.hasEntries && b.entries != nil && len(*b.entries) > 0 && b.dst != nil {
		submitDrawImages(b.dst, *b.entries, &b.baseOp)
	}
	if b.entries != nil {
		clear(*b.entries)
		*b.entries = (*b.entries)[:0]
	}
	b.dst = nil
	b.baseOp = ggfx.DrawImageOptions{}
	b.pureTrans = false
	b.hasEntries = false
}

// Flush draws any queued glyphs onto dst and returns the pooled scratch buffer.
func (b *GlyphBatch) Flush(dst *ggfx.Image) {
	if b.entries == nil {
		b.dst = nil
		b.baseOp = ggfx.DrawImageOptions{}
		b.pureTrans = false
		b.hasEntries = false
		return
	}
	if b.hasEntries && len(*b.entries) > 0 && dst != nil {
		target := b.dst
		if target == nil {
			target = dst
		}
		submitDrawImages(target, *b.entries, &b.baseOp)
	}
	clear(*b.entries)
	if cap(*b.entries) <= maxPooledGlyphEntries {
		*b.entries = (*b.entries)[:0]
		theDrawGlyphEntriesPool.Put(b.entries)
	}
	b.entries = nil
	b.dst = nil
	b.baseOp = ggfx.DrawImageOptions{}
	b.pureTrans = false
	b.hasEntries = false
}

// drawLazyGlyphs draws the glyphs that reach dst, with drawOp, and in
// colors, which has one for each glyph, unless it is empty.
func drawLazyGlyphs(dst *ggfx.Image, glyphs []LazyGlyph, drawOpIn *ggfx.DrawImageOptions, colors []GlyphColor) {
	var b GlyphBatch
	b.add(dst, glyphs, drawOpIn, colors)
	b.Flush(dst)
}

// glyphCull drops the glyphs whose text-space origin, after a geoM
// transform, is far enough outside dst that no plausible glyph image can
// reach into dst from there. Glyphs near the edge are kept and re-checked by
// the precise per-glyph cull in Draw. The zero glyphCull keeps every glyph.
//
// It is a value rather than a func so that passing it through the Face
// methods allocates nothing.
type glyphCull struct {
	on                     bool
	a, d, tx, ty           float64
	minX, maxX, minY, maxY float64
}

// keep reports whether the glyph at the text-space origin is kept.
func (c glyphCull) keep(originX, originY float64) bool {
	if !c.on {
		return true
	}
	dx := c.a*originX + c.tx
	dy := c.d*originY + c.ty
	return dx >= c.minX && dx <= c.maxX && dy >= c.minY && dy <= c.maxY
}

// newGlyphCull returns the glyphCull of drawing face's glyphs with geoM
// into dstBounds.
//
// The cull applies only when geoM has no shear or rotation. Otherwise the
// zero glyphCull is returned and no glyph-level cull happens.
func newGlyphCull(face Face, geoM ggfx.GeoM, dstBounds image.Rectangle) glyphCull {
	// Nonzero off-diagonal elements mean a rotation or a skew, where a
	// glyph's extent depends on both axes. The origin projection below and
	// its per-axis margins hold only for a diagonal geoM.
	if geoM.Element(0, 1) != 0 || geoM.Element(1, 0) != 0 {
		return glyphCull{}
	}
	// advanceMarginFactor is the cull slack on each side of dst along
	// the advance (text-progression) axis, as a multiple of the line
	// height. It must be large enough to cover the widest single glyph
	// in any real font: Arabic ligatures such as U+FDFD can span ~10
	// line heights, and decorative or composite glyphs in some fonts go
	// further. 100 is well above anything observed without sacrificing
	// the cull benefit.
	const advanceMarginFactor = 100
	m := face.Metrics()
	var marginX, marginY float64
	if face.direction().isHorizontal() {
		height := m.HAscent + m.HDescent
		marginX = advanceMarginFactor * height
		marginY = height + m.HLineGap
	} else {
		width := m.VAscent + m.VDescent
		marginY = advanceMarginFactor * width
		marginX = width + m.VLineGap
	}
	a := geoM.Element(0, 0)
	d := geoM.Element(1, 1)
	tx := geoM.Element(0, 2)
	ty := geoM.Element(1, 2)
	// The margins are distances in the text space, while the predicate
	// compares positions in dst's space. Scale them so that they still
	// cover the glyph extents after the transform.
	marginX *= math.Abs(a)
	marginY *= math.Abs(d)
	return glyphCull{
		on:   true,
		a:    a,
		d:    d,
		tx:   tx,
		ty:   ty,
		minX: float64(dstBounds.Min.X) - marginX,
		maxX: float64(dstBounds.Max.X) + marginX,
		minY: float64(dstBounds.Min.Y) - marginY,
		maxY: float64(dstBounds.Max.Y) + marginY,
	}
}

// transformedRectOverlaps reports whether rect's image under geoM overlaps
// dst. The transformed rectangle is expanded to integer pixel boundaries
// before the overlap check.
func transformedRectOverlaps(geoM ggfx.GeoM, rect, dst image.Rectangle) bool {
	x0f, y0f := float64(rect.Min.X), float64(rect.Min.Y)
	x1f, y1f := float64(rect.Max.X), float64(rect.Max.Y)
	// Transform the four corners of the rectangle into destination space.
	ax, ay := geoM.Apply(x0f, y0f)
	bx, by := geoM.Apply(x1f, y0f)
	cx, cy := geoM.Apply(x0f, y1f)
	dx, dy := geoM.Apply(x1f, y1f)

	minX := min(ax, bx, cx, dx)
	minY := min(ay, by, cy, dy)
	maxX := max(ax, bx, cx, dx)
	maxY := max(ay, by, cy, dy)

	transformed := image.Rect(
		int(math.Floor(minX)),
		int(math.Floor(minY)),
		int(math.Ceil(maxX)),
		int(math.Ceil(maxY)),
	)
	return transformed.Overlaps(dst)
}

// AppendGlyphs appends glyphs to the given slice and returns a slice.
//
// AppendGlyphs is a low-level API, and you can use AppendGlyphs to have more control than Draw.
// AppendGlyphs is also available to precache glyphs.
//
// AppendGlyphs rasterizes every glyph eagerly. If you do not need the
// rasterized images for every glyph (for example, for hit testing or
// visibility culling), consider [AppendLazyGlyphs] instead, which defers
// rasterization until [LazyGlyph.Image] is called.
//
// For the details of options, see Draw function.
//
// AppendGlyphs is concurrent-safe.
func AppendGlyphs(glyphs []Glyph, text string, face Face, options *LayoutOptions) []Glyph {
	lazyBufP := theAppendGlyphsLazyBufPool.Get()
	lazyBuf := (*lazyBufP)[:0]
	defer func() {
		*lazyBufP = slices.Delete(lazyBuf, 0, len(lazyBuf))
		theAppendGlyphsLazyBufPool.Put(lazyBufP)
	}()
	forEachLine(text, face, options, func(line string, indexOffset int, originX, originY float64) {
		before := len(lazyBuf)
		lazyBuf = face.appendLazyGlyphsForLine(lazyBuf, line, indexOffset, originX, originY, glyphCull{})
		for i := before; i < len(lazyBuf); i++ {
			lg := lazyBuf[i]
			glyphs = append(glyphs, Glyph{
				StartIndexInBytes: lg.StartIndexInBytes,
				EndIndexInBytes:   lg.EndIndexInBytes,
				GID:               lg.GID,
				Image:             lg.Image(),
				Colored:           lg.Colored(),
				X:                 float64(lg.ImageBounds.Min.X),
				Y:                 float64(lg.ImageBounds.Min.Y),
				OriginX:           lg.OriginX,
				OriginY:           lg.OriginY,
				OriginOffsetX:     lg.OriginOffsetX,
				OriginOffsetY:     lg.OriginOffsetY,
				AdvanceX:          lg.AdvanceX,
				AdvanceY:          lg.AdvanceY,
			})
		}
	})
	return glyphs
}

// AppendLazyGlyphs appends lazy glyphs to the given slice and returns a slice.
//
// AppendLazyGlyphs is similar to [AppendGlyphs] but each [LazyGlyph] defers
// rasterization until [LazyGlyph.Image] is called. This is useful when only
// glyph layout is needed (such as hit testing) or when a custom draw loop
// culls glyphs that fall outside a viewport.
//
// For the details of options, see Draw function.
//
// AppendLazyGlyphs is concurrent-safe.
func AppendLazyGlyphs(glyphs []LazyGlyph, text string, face Face, options *LayoutOptions) []LazyGlyph {
	return appendLazyGlyphs(glyphs, text, face, 0, 0, options, glyphCull{})
}

// ClusterAdvance describes the byte range and horizontal advance of one shaped
// glyph or cluster along a line.
type ClusterAdvance struct {
	StartIndexInBytes int
	EndIndexInBytes   int
	AdvanceX          float64
}

// clusterAdvancer is an optional Face fast path that appends per-glyph byte
// ranges and horizontal advances for a single line directly from cached
// shaping runs, without computing glyph bounds or render data.
type clusterAdvancer interface {
	appendClusterAdvancesForLine(dst []ClusterAdvance, line string, indexOffset int) []ClusterAdvance
}

// AppendClusterAdvances appends per-glyph byte ranges and horizontal advances
// for s to dst and returns the extended slice. It produces the same
// StartIndexInBytes, EndIndexInBytes, and AdvanceX values as AppendLazyGlyphs
// with nil LayoutOptions, without computing glyph image bounds or render data.
//
// AppendClusterAdvances is concurrent-safe.
func AppendClusterAdvances(dst []ClusterAdvance, s string, face Face) []ClusterAdvance {
	if s == "" {
		return dst
	}
	if textutil.FirstLineLen(s) == len(s) {
		return appendClusterAdvancesForLine(dst, face, s, 0)
	}
	var indexOffset int
	for line := range textutil.Lines(s) {
		l := len(line)
		trimmed := textutil.TrimTailingLineBreak(line)
		dst = appendClusterAdvancesForLine(dst, face, trimmed, indexOffset)
		indexOffset += l
	}
	return dst
}

func appendClusterAdvancesForLine(dst []ClusterAdvance, face Face, line string, indexOffset int) []ClusterAdvance {
	if ca, ok := face.(clusterAdvancer); ok {
		return ca.appendClusterAdvancesForLine(dst, line, indexOffset)
	}
	lazyBufP := theAppendGlyphsLazyBufPool.Get()
	lazyBuf := (*lazyBufP)[:0]
	defer func() {
		*lazyBufP = slices.Delete(lazyBuf, 0, len(lazyBuf))
		theAppendGlyphsLazyBufPool.Put(lazyBufP)
	}()
	lazyBuf = face.appendLazyGlyphsForLine(lazyBuf, line, indexOffset, 0, 0, glyphCull{})
	dst = slices.Grow(dst, len(lazyBuf))
	for i := range lazyBuf {
		lg := &lazyBuf[i]
		dst = append(dst, ClusterAdvance{
			StartIndexInBytes: lg.StartIndexInBytes,
			EndIndexInBytes:   lg.EndIndexInBytes,
			AdvanceX:          lg.AdvanceX,
		})
	}
	return dst
}

// AppendVectorPath appends a vector path for glyphs to the given path.
//
// AppendVectorPath works only when the face is *GoTextFace or a composite face using *GoTextFace so far.
// For other types, AppendVectorPath does nothing.
func AppendVectorPath(path *vector.Path, text string, face Face, options *LayoutOptions) {
	forEachLine(text, face, options, func(line string, indexOffset int, originX, originY float64) {
		face.appendVectorPathForLine(path, line, originX, originY)
	})
}

// appendLazyGlyphs appends lazy glyphs to the given slice and returns a slice.
//
// appendLazyGlyphs assumes the text is rendered with the position (x, y).
// (x, y) might affect the subpixel rendering results.
//
// cull is forwarded to each face's appendLazyGlyphsForLine so glyphs whose
// text-space origin it does not keep are skipped without their image
// bounds being computed.
func appendLazyGlyphs(glyphs []LazyGlyph, text string, face Face, x, y float64, options *LayoutOptions, cull glyphCull) []LazyGlyph {
	forEachLine(text, face, options, func(line string, indexOffset int, originX, originY float64) {
		glyphs = face.appendLazyGlyphsForLine(glyphs, line, indexOffset, originX+x, originY+y, cull)
	})
	return glyphs
}

var theAppendGlyphsLazyBufPool = xutil.Pool[*[]LazyGlyph]{
	New: func() *[]LazyGlyph {
		s := make([]LazyGlyph, 0, 64)
		return &s
	},
}

// forEachLine iterates lines.
func forEachLine(text string, face Face, options *LayoutOptions, f func(text string, indexOffset int, originX, originY float64)) {
	if text == "" {
		return
	}

	if options == nil {
		options = &LayoutOptions{}
	}

	d := face.direction()
	m := face.Metrics()
	h, v := calcAligns(d, options.PrimaryAlign, options.SecondaryAlign)

	// The lines' advances place them only when they are aligned at their
	// center or end, along the direction of the text; text aligned at its
	// start, as nearly all is, is laid out without measuring each line
	// first, which would look its shaping up twice.
	needAdvances := h != horizontalAlignLeft
	if !d.isHorizontal() {
		needAdvances = v != verticalAlignTop
	}
	var advances []float64
	var longestAdvance float64
	var lineCount int
	for line := range textutil.Lines(text) {
		lineCount++
		if !needAdvances {
			continue
		}
		l := textutil.TrimTailingLineBreak(line)
		a := face.advanceAt(l, len(l))
		advances = append(advances, a)
		longestAdvance = max(longestAdvance, a)
	}

	var boundaryWidth, boundaryHeight float64
	if d.isHorizontal() {
		boundaryWidth = longestAdvance
		boundaryHeight = float64(lineCount-1)*options.LineSpacing + m.HAscent + m.HDescent
	} else {
		// TODO: Perhaps HAscent and HDescent should be used for sideways glyphs.
		boundaryWidth = float64(lineCount-1)*options.LineSpacing + m.VAscent + m.VDescent
		boundaryHeight = longestAdvance
	}

	var offsetX, offsetY float64

	// Adjust the offset based on the secondary alignments.
	switch d {
	case DirectionLeftToRight, DirectionRightToLeft:
		offsetY += m.HAscent
		switch v {
		case verticalAlignTop:
		case verticalAlignCenter:
			offsetY -= boundaryHeight / 2
		case verticalAlignBottom:
			offsetY -= boundaryHeight
		}
	case DirectionTopToBottomAndLeftToRight:
		// TODO: Perhaps HDescent should be used for sideways glyphs.
		offsetX += m.VDescent
		switch h {
		case horizontalAlignLeft:
		case horizontalAlignCenter:
			offsetX -= boundaryWidth / 2
		case horizontalAlignRight:
			offsetX -= boundaryWidth
		}
	case DirectionTopToBottomAndRightToLeft:
		// TODO: Perhaps HAscent should be used for sideways glyphs.
		offsetX -= m.VAscent
		switch h {
		case horizontalAlignLeft:
			offsetX += boundaryWidth
		case horizontalAlignCenter:
			offsetX += boundaryWidth / 2
		case horizontalAlignRight:
		}
	}

	var indexOffset int
	var originX, originY float64
	var i int
	for line := range textutil.Lines(text) {
		// Adjust the origin position based on the primary alignments.
		switch d {
		case DirectionLeftToRight, DirectionRightToLeft:
			switch h {
			case horizontalAlignLeft:
				originX = 0
			case horizontalAlignCenter:
				originX = -advances[i] / 2
			case horizontalAlignRight:
				originX = -advances[i]
			}
		case DirectionTopToBottomAndLeftToRight, DirectionTopToBottomAndRightToLeft:
			switch v {
			case verticalAlignTop:
				originY = 0
			case verticalAlignCenter:
				originY = -advances[i] / 2
			case verticalAlignBottom:
				originY = -advances[i]
			}
		}

		l := len(line)
		line = textutil.TrimTailingLineBreak(line)
		f(line, indexOffset, originX+offsetX, originY+offsetY)

		indexOffset += l
		i++

		// Advance the origin position in the secondary direction.
		switch face.direction() {
		case DirectionLeftToRight:
			originY += options.LineSpacing
		case DirectionRightToLeft:
			originY += options.LineSpacing
		case DirectionTopToBottomAndLeftToRight:
			originX += options.LineSpacing
		case DirectionTopToBottomAndRightToLeft:
			originX -= options.LineSpacing
		}
	}
}

type horizontalAlign int

const (
	horizontalAlignLeft horizontalAlign = iota
	horizontalAlignCenter
	horizontalAlignRight
)

type verticalAlign int

const (
	verticalAlignTop verticalAlign = iota
	verticalAlignCenter
	verticalAlignBottom
)

func calcAligns(direction Direction, primaryAlign, secondaryAlign Align) (horizontalAlign, verticalAlign) {
	var h horizontalAlign
	var v verticalAlign

	switch direction {
	case DirectionLeftToRight:
		switch primaryAlign {
		case AlignStart:
			h = horizontalAlignLeft
		case AlignCenter:
			h = horizontalAlignCenter
		case AlignEnd:
			h = horizontalAlignRight
		}
		switch secondaryAlign {
		case AlignStart:
			v = verticalAlignTop
		case AlignCenter:
			v = verticalAlignCenter
		case AlignEnd:
			v = verticalAlignBottom
		}
	case DirectionRightToLeft:
		switch primaryAlign {
		case AlignStart:
			h = horizontalAlignRight
		case AlignCenter:
			h = horizontalAlignCenter
		case AlignEnd:
			h = horizontalAlignLeft
		}
		switch secondaryAlign {
		case AlignStart:
			v = verticalAlignTop
		case AlignCenter:
			v = verticalAlignCenter
		case AlignEnd:
			v = verticalAlignBottom
		}
	case DirectionTopToBottomAndLeftToRight:
		switch primaryAlign {
		case AlignStart:
			v = verticalAlignTop
		case AlignCenter:
			v = verticalAlignCenter
		case AlignEnd:
			v = verticalAlignBottom
		}
		switch secondaryAlign {
		case AlignStart:
			h = horizontalAlignLeft
		case AlignCenter:
			h = horizontalAlignCenter
		case AlignEnd:
			h = horizontalAlignRight
		}
	case DirectionTopToBottomAndRightToLeft:
		switch primaryAlign {
		case AlignStart:
			v = verticalAlignTop
		case AlignCenter:
			v = verticalAlignCenter
		case AlignEnd:
			v = verticalAlignBottom
		}
		switch secondaryAlign {
		case AlignStart:
			h = horizontalAlignRight
		case AlignCenter:
			h = horizontalAlignCenter
		case AlignEnd:
			h = horizontalAlignLeft
		}
	}

	return h, v
}
