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

// go-text/typesetting already imports image/png, so the side effect is acceptable (#2336).

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"math"
	"slices"
	"strings"
	"sync"

	"github.com/ironpark/ggui/internal/third_party/typesetting/bidi"
	"github.com/ironpark/ggui/internal/third_party/typesetting/di"
	"github.com/ironpark/ggui/internal/third_party/typesetting/font"
	"github.com/ironpark/ggui/internal/third_party/typesetting/font/opentype"
	"github.com/ironpark/ggui/internal/third_party/typesetting/font/opentype/tables"
	"github.com/ironpark/ggui/internal/third_party/typesetting/language"
	"github.com/ironpark/ggui/internal/third_party/typesetting/shaping"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/tiff"
	xlanguage "golang.org/x/text/language"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui/internal/third_party/text/internal/chunk"
	"github.com/ironpark/ggui/internal/third_party/text/internal/textutil"
)

type goTextOutputCacheKey struct {
	text       string
	direction  Direction
	size       float64
	spacing    float64
	language   xlanguage.Tag
	variations string
	features   string
	slant      float64
}

// ownOutputKey is k with a text of its own: see cache.own.
func ownOutputKey(k goTextOutputCacheKey) goTextOutputCacheKey {
	k.text = strings.Clone(k.text)
	return k
}

// shapedGlyph is what drawing and measuring read of a glyph HarfBuzz
// shaped: its ID, advance, offset and bearings. A cache keeps this in
// place of the shaping.Glyph, a third its size, for every string shaped.
type shapedGlyph struct {
	GlyphID            font.GID
	Advance            fixed.Int26_6
	XOffset, YOffset   fixed.Int26_6
	XBearing, YBearing fixed.Int26_6
}

// runGlyph is a shaped glyph with the runes it was shaped from: its
// cluster's first rune and how many runes the cluster holds.
type runGlyph struct {
	shapedGlyph
	cluster, runes int32
}

// shapedRun is a shaping.Output as the caches keep it: the direction,
// size and advance of a run, and its glyphs in visual order.
type shapedRun struct {
	glyphs    []runGlyph
	advance   fixed.Int26_6
	size      fixed.Int26_6
	direction di.Direction
}

// compactRuns keeps of outputs what buildAdvances and buildGlyphs read,
// in one allocation for the glyphs of every run, with spacing added after
// every cluster that advances: to the advance of the last of its glyphs,
// which follow each other in a run.
func compactRuns(outputs []shaping.Output, spacing fixed.Int26_6) []shapedRun {
	var n int
	for i := range outputs {
		n += len(outputs[i].Glyphs)
	}
	glyphs := make([]runGlyph, 0, n)
	runs := make([]shapedRun, len(outputs))
	for i := range outputs {
		out := &outputs[i]
		start := len(glyphs)
		for j := range out.Glyphs {
			gl := &out.Glyphs[j]
			glyphs = append(glyphs, runGlyph{
				GlyphID:  gl.GlyphID,
				Advance:  gl.Advance,
				XOffset:  gl.XOffset,
				YOffset:  gl.YOffset,
				XBearing: gl.XBearing,
				YBearing: gl.YBearing,
				cluster:  int32(gl.TextIndex()),
				runes:    int32(gl.RunesCount()),
			})
		}
		advance := out.Advance
		if spacing != 0 {
			run := glyphs[start:]
			var cluster fixed.Int26_6 // the advance of the cluster so far
			for j := range run {
				cluster += run[j].Advance
				if j+1 < len(run) && run[j+1].cluster == run[j].cluster {
					continue
				}
				if cluster != 0 {
					run[j].Advance += spacing
					advance += spacing
				}
				cluster = 0
			}
		}
		runs[i] = shapedRun{
			glyphs:    glyphs[start:len(glyphs):len(glyphs)],
			advance:   advance,
			size:      out.Size,
			direction: out.Direction,
		}
	}
	return runs
}

type goTextGlyph struct {
	shapingGlyph shapedGlyph
	startIndex   int32
	endIndex     int32

	// render is a pointer to the shared render data (bounds plus the
	// lazily-realized segments and bitmap). It is nil for glyphs with
	// no outline and no bitmap (e.g. control characters).
	render *glyphRenderData
}

type goTextOutputCacheValue struct {
	runs []shapedRun

	// advances is lazily built by ensureAdvances from runs. The text
	// used to derive advances is implied by the cache key, so it is passed
	// in to ensureAdvances rather than retained on the value.
	advances     []fixed.Int26_6
	advancesOnce sync.Once

	// glyphs is lazily built by ensureGlyphs from runs plus the
	// (text, face) inputs implied by the cache key.
	glyphs     []goTextGlyph
	glyphsOnce sync.Once
}

// totalAdvance returns the total visual advance of the shaped runs without
// building the per-byte advances table. It matches a[len(text)] from
// buildAdvances.
func (v *goTextOutputCacheValue) totalAdvance() fixed.Int26_6 {
	var total fixed.Int26_6
	for i := range v.runs {
		total += v.runs[i].advance
	}
	return total
}

// ensureAdvances returns the leading-edge X for each byte position in
// text, building it on first access. See [GoTextFaceSource.advances]
// for the meaning of the returned slice.
func (v *goTextOutputCacheValue) ensureAdvances(text string) []fixed.Int26_6 {
	v.advancesOnce.Do(func() {
		v.advances = buildAdvances(v.runs, text)
	})
	return v.advances
}

// ensureGlyphs returns per-glyph data, building it on first access.
func (v *goTextOutputCacheValue) ensureGlyphs(g *GoTextFaceSource, text string, face *GoTextFace) []goTextGlyph {
	v.glyphsOnce.Do(func() {
		g.shapeMu.Lock()
		defer g.shapeMu.Unlock()
		v.glyphs = g.buildGlyphs(v.runs, text, face)
	})
	return v.glyphs
}

type goTextGlyphImageCacheKey struct {
	gid        opentype.GID
	xoffset    fixed.Int26_6
	yoffset    fixed.Int26_6
	variations string
	slant      float32
}

// glyphImageCachesSoftLimit indicates the soft limit of the number of the caches, one per face size.
const glyphImageCachesSoftLimit = 16

type glyphImageCacheEntry struct {
	cache *cache[goTextGlyphImageCacheKey, glyphImageSlot]

	// atime is the last time when the cache was accessed.
	atime int64
}

// glyphImageCaches is a set of glyph image caches, one per face size.
type glyphImageCaches struct {
	caches map[float64]*glyphImageCacheEntry

	// atime is the last time when the caches were cleaned up.
	atime int64

	// mu guards caches, not the caches in it: each cache has its own
	// mutex, and creating a glyph image must not block another size's
	// lookup.
	mu sync.Mutex
}

func (c *glyphImageCaches) getOrCreate(face *GoTextFace, key goTextGlyphImageCacheKey, create func() (glyphImageSlot, bool)) *ggfx.Image {
	return c.cacheForFace(face, currentTick()).getOrCreate(key, create).img
}

// cacheForFace returns the cache for the size of the given face, creating it if necessary.
// n is the current tick, which is the criterion of the staleness of the caches.
func (c *glyphImageCaches) cacheForFace(face *GoTextFace, n int64) *cache[goTextGlyphImageCacheKey, glyphImageSlot] {
	c.mu.Lock()
	var evicted []*cache[goTextGlyphImageCacheKey, glyphImageSlot]

	if e, ok := c.caches[face.Size]; ok {
		e.atime = n
		if n-c.atime >= sweepEvery {
			c.atime = n
			for size, ent := range c.caches {
				if size == face.Size {
					continue
				}
				if ent.atime < n-maxAge {
					evicted = append(evicted, ent.cache)
					delete(c.caches, size)
				}
			}
		}
		res := e.cache
		c.mu.Unlock()
		for _, ec := range evicted {
			ec.clear()
		}
		return res
	}

	if c.caches == nil {
		c.caches = map[float64]*glyphImageCacheEntry{}
	}
	gc := newCache[goTextGlyphImageCacheKey, glyphImageSlot](128 * glyphVariationCount(face))
	gc.onEvict = releaseGlyphSlot
	gc.valid = glyphSlotValid
	e := &glyphImageCacheEntry{
		cache: gc,
		atime: n,
	}
	c.caches[face.Size] = e

	// Clean up old caches, explicitly deallocating evicted glyph textures so
	// GPU atlas pages can reclaim space immediately without waiting for GC.
	if c.atime < n {
		if len(c.caches) > glyphImageCachesSoftLimit {
			for size, ent := range c.caches {
				if size == face.Size || ent.atime >= n-60 {
					continue
				}
				evicted = append(evicted, ent.cache)
				delete(c.caches, size)
			}
		}
	}

	c.atime = n
	c.mu.Unlock()

	for _, ec := range evicted {
		ec.clear()
	}

	return e.cache
}

type glyphDataCacheKey struct {
	gid        font.GID
	variations string
	sideways   bool
	// size is 0 in outline mode and out.Size in bitmap mode. The outline
	// path is ppem-independent (GlyphData reads raw outline points and
	// variable-font axes route through SetVariations), so 0 is used for
	// every face size and they share an entry. Bitmap glyph data depends
	// on the face's currently-set ppem, so each size needs its own entry.
	//
	// The outline-uses-0 invariant assumes the underlying typesetting
	// library does not apply hinting at GlyphData time: today it reads
	// raw outline points from glyf/CFF/CFF2 and variable-font axes
	// (including opsz) route through SetVariations. If a hinting
	// interpreter is added in the future, outlines may vary per ppem
	// and the outline case will need a non-zero size here too.
	size fixed.Int26_6
}

// glyphRenderDataCacheKey identifies the render-data bundle for one glyph.
// Scaled segments depend on all four key fields; bitmap depends only on
// (gid, size) but is bundled here so a single cache entry yields every
// renderable form of the glyph. For fonts exercising multiple variations
// or sideways modes at the same size, the same bitmap image may be
// referenced from multiple entries — the image data is still shared via
// the interface's pointer, only the entry headers are duplicated.
//
// Bundling segments and bitmap together means [AppendVectorPath] retains
// access to the outline even for glyphs whose bitmap is also populated.
type glyphRenderDataCacheKey struct {
	gid        font.GID
	variations string
	sideways   bool
	size       fixed.Int26_6
	slant      float64
}

// glyphRenderData bundles the data needed to render one glyph. bounds
// is computed eagerly so layout decisions (image rectangle, culling,
// ImageBounds) don't pay for the GlyphData fetch. useBitmap is true
// when the glyph renders from a bitmap strike; layout consults it to
// pick the positioning convention and realize consults it to select
// bitmap-mode glyph data.
//
// The actual render forms (segments, bitmap, SVG document, COLRv0
// layers) are produced on first call to any of the accessors below,
// which fetch glyph data via the source's glyphDataCache.
type glyphRenderData struct {
	bounds    fixed.Rectangle26_6
	useBitmap bool

	realizeOnce sync.Once

	// Captured at build time for use by realize.
	source      *GoTextFaceSource
	gid         font.GID
	size        fixed.Int26_6
	sideways    bool
	yOffset     fixed.Int26_6
	variations  []font.Variation
	bitmapXPpem uint16
	bitmapYPpem uint16
	// slant is the lean of the outline, GoTextFace.Slant, or 0 for a
	// glyph drawn upright whatever the face says.
	slant float64

	// Populated by realize. Accessed via segments / bitmap / svg /
	// colrV0Layers so callers don't have to remember to drive the lazy
	// initialization.
	realizedSegments     []opentype.Segment
	realizedBitmap       image.Image
	realizedSVG          *svgGlyphData
	realizedCOLRV0Layers []colrV0Layer

	// realizedBitmapColored is true when realizedBitmap comes from a
	// color strike (PNG, JPEG, or TIFF) rather than a monochrome mask.
	realizedBitmapColored bool
}

// segments returns the scaled outline segments, realizing them on
// first call.
func (r *glyphRenderData) segments() []opentype.Segment {
	r.realizeOnce.Do(r.realize)
	return r.realizedSegments
}

// bitmap returns the decoded bitmap image, realizing it on first
// call. It returns nil when the glyph has no bitmap data.
func (r *glyphRenderData) bitmap() image.Image {
	r.realizeOnce.Do(r.realize)
	return r.realizedBitmap
}

// colored reports whether the glyph renders from a color form, realizing
// the render data on first call. This doesn't rasterize the glyph image.
// The actual image can still be grayscale when colored is true, e.g. for
// an SVG document whose rasterization fails and falls back to the outline.
func (r *glyphRenderData) colored() bool {
	r.realizeOnce.Do(r.realize)
	if r.realizedBitmap != nil {
		return r.realizedBitmapColored
	}
	return r.realizedSVG != nil || len(r.realizedCOLRV0Layers) > 0
}

// svg returns the OpenType SVG glyph description, realizing it on first
// call. It returns nil when the glyph has no SVG data.
func (r *glyphRenderData) svg() *svgGlyphData {
	r.realizeOnce.Do(r.realize)
	return r.realizedSVG
}

// colrV0Layers returns the COLRv0 color layers, realizing them on first
// call. It returns nil when the glyph has no COLRv0 data.
func (r *glyphRenderData) colrV0Layers() []colrV0Layer {
	r.realizeOnce.Do(r.realize)
	return r.realizedCOLRV0Layers
}

// realize delegates to [GoTextFaceSource.realizeRenderData], where
// the lock and the work both live.
func (r *glyphRenderData) realize() {
	r.source.realizeRenderData(r)
}

// GoTextFaceSource is a source of a GoTextFace. This can be shared by multiple GoTextFace objects.
type GoTextFaceSource struct {
	f             *font.Face
	metadata      Metadata
	variationAxes []VariationAxis

	outputCache *cache[goTextOutputCacheKey, *goTextOutputCacheValue]

	// chunkedGlyphsCache holds the glyphs of text made of more than one
	// bidi chunk, joined in visual order, so that drawing such text again
	// does not join them again.
	chunkedGlyphsCache *cache[goTextOutputCacheKey, []goTextGlyph]

	glyphImageCache glyphImageCaches

	// asciiGlyphs is an immutable bitmap of Cmap coverage for ASCII runes
	// [0, 128), populated once in newGoTextFaceSource so hasGlyph/HasRune
	// answer ASCII queries lock-free in O(1) without touching Cmap.
	asciiGlyphs [2]uint64

	// unscaledMetrics is in font units, for the default variation
	// coordinates. It is computed in newGoTextFaceSource, before the
	// source can be shared, so that reading it needs no lock even
	// though shaping mutates the variation coordinates of f.
	unscaledMetrics Metrics

	addr *GoTextFaceSource

	shaper shaping.HarfbuzzShaper
	seg    shaping.Segmenter
	// bidiPara runs the Unicode Bidirectional Algorithm to obtain
	// per-run levels. buildOutputs uses them to reorder runs into
	// visual order (UAX #9 rule L2); rules L3 and L4 are applied by
	// HarfBuzz during shaping.
	bidiPara bidi.Paragraph

	runes           []rune
	outputsBuf      []shaping.Output
	glyphsBuf       []shaping.Glyph
	glyphDataCache  *cache[glyphDataCacheKey, font.GlyphData]
	renderDataCache *cache[glyphRenderDataCacheKey, *glyphRenderData]
	chunkPlanCache  *cache[chunkPlanKey, []chunk.Chunk]

	// svgDocIndexes caches per-document indexes for OpenType SVG documents
	// shared by multiple glyphs, keyed by the document's backing array.
	// Uncompressed SVG documents are subslices of the font data, so the
	// address of the first byte identifies the document; a gzipped
	// document is decompressed into a fresh buffer per fetch and only
	// misses the cache. Guarded by shapeMu.
	svgDocIndexes map[*byte]*svgDocIndex

	// shapeMu serializes mutations of the shared font state (g.f) during shaping
	// and per-glyph data lookups. Lazy glyph builds happen outside of the
	// outputCache mutex, so this mutex is needed to keep the font state consistent.
	shapeMu sync.Mutex

	// lastVariationsString and lastXPpem/lastYPpem mirror the state
	// last pushed to g.f via SetVariations and SetPpem, so callers
	// can skip the Set call when it would be a no-op. Typesetting's
	// Set methods unconditionally reset the per-Face extents cache
	// on every call (an O(nGlyphs) reset each), so without this
	// elision a long shape + draw cycle would discard the cache
	// once per realized glyph. Guarded by shapeMu.
	lastVariationsString string
	lastXPpem            uint16
	lastYPpem            uint16

	bidiLevelsBuf  []bidi.Level
	visualOrderBuf []int
	inputsBuf      []shaping.Input

	bitmapSizesResult []font.BitmapSize
	bitmapSizesOnce   sync.Once

	// sbix, for a source read with NewGoTextFaceSourceAt, serves the
	// 'sbix' table from where the font is, a glyph at a time, in place
	// of the parser's copy of it. Nil otherwise.
	sbix *lazySbix
}

func toFontResource(source io.Reader) (font.Resource, error) {
	// font.Resource has io.Seeker and io.ReaderAt in addition to io.Reader.
	// If source has it, use it as it is.
	if s, ok := source.(font.Resource); ok {
		return s, nil
	}

	// Read all the bytes and convert this to bytes.Reader.
	// This is a very rough solution, but it works.
	// TODO: Implement io.ReaderAt in a more efficient way when source is io.Seeker.
	bs, err := io.ReadAll(source)
	if err != nil {
		return nil, err
	}

	return bytes.NewReader(bs), nil
}

func newGoTextFaceSource(face *font.Face, loader *opentype.Loader) *GoTextFaceSource {
	s := &GoTextFaceSource{
		f: face,
	}
	s.addr = s
	s.metadata = metadataFromFace(face)
	s.variationAxes = variationAxesFromLoader(loader)
	// A UI shows a few hundred strings at most in a frame, and keeps them
	// shaped while they show; past these, those unused for 60 ticks go. A
	// shaped string holds its glyphs, a long one many.
	s.outputCache = newCache[goTextOutputCacheKey, *goTextOutputCacheValue](256)
	s.chunkedGlyphsCache = newCache[goTextOutputCacheKey, []goTextGlyph](256)
	s.chunkPlanCache = newCache[chunkPlanKey, []chunk.Chunk](512)
	s.outputCache.own = ownOutputKey
	s.chunkedGlyphsCache.own = ownOutputKey
	s.chunkPlanCache.own = func(k chunkPlanKey) chunkPlanKey { k.text = strings.Clone(k.text); return k }
	// 4 is an arbitrary number, which should not cause troubles.
	s.shaper.SetFontCacheSize(4)
	for r := range rune(128) {
		if _, ok := face.Cmap.Lookup(r); ok {
			s.asciiGlyphs[r>>6] |= 1 << (uint(r) & 63)
		}
	}
	s.initUnscaledMetrics()
	return s
}

// initUnscaledMetrics reads the metrics of g.f in font units.
// g.f must be at its default variation coordinates.
func (g *GoTextFaceSource) initUnscaledMetrics() {
	um := &g.unscaledMetrics
	if h, ok := g.f.FontHExtents(); ok {
		um.HLineGap = float64(h.LineGap)
		um.HAscent = float64(h.Ascender)
		um.HDescent = float64(-h.Descender)
	}
	if v, ok := g.f.FontVExtents(); ok {
		um.VLineGap = float64(v.LineGap)
		um.VAscent = float64(v.Ascender)
		um.VDescent = float64(-v.Descender)
	}
	um.XHeight = float64(g.f.LineMetric(font.XHeight))
	um.CapHeight = float64(g.f.LineMetric(font.CapHeight))
}

// NewGoTextFaceSource parses an OpenType or TrueType font and returns a GoTextFaceSource object.
func NewGoTextFaceSource(source io.Reader) (*GoTextFaceSource, error) {
	src, err := toFontResource(source)
	if err != nil {
		return nil, err
	}

	l, err := opentype.NewLoader(src)
	if err != nil {
		return nil, err
	}

	f, err := font.NewFont(l)
	if err != nil {
		return nil, err
	}

	s := newGoTextFaceSource(font.NewFace(f), l)
	return s, nil
}

// NewGoTextFaceSourcesFromCollection parses an OpenType or TrueType font collection and returns a slice of GoTextFaceSource objects.
func NewGoTextFaceSourcesFromCollection(source io.Reader) ([]*GoTextFaceSource, error) {
	src, err := toFontResource(source)
	if err != nil {
		return nil, err
	}

	ls, err := opentype.NewLoaders(src)
	if err != nil {
		return nil, err
	}

	sources := make([]*GoTextFaceSource, len(ls))
	for i, l := range ls {
		f, err := font.NewFont(l)
		if err != nil {
			return nil, err
		}
		s := newGoTextFaceSource(font.NewFace(f), l)
		sources[i] = s
	}
	return sources, nil
}

func (g *GoTextFaceSource) copyCheck() {
	if g.addr != g {
		panic("text: illegal use of non-zero GoTextFaceSource copied by value")
	}
}

// Metadata returns its metadata.
func (g *GoTextFaceSource) Metadata() Metadata {
	return g.metadata
}

// VariationAxis represents an axis of an OpenType font variation.
type VariationAxis struct {
	// Tag is the tag identifying the axis, like 'wght'.
	Tag Tag

	// Min is the minimum value of the axis.
	Min float32

	// Default is the default value of the axis.
	Default float32

	// Max is the maximum value of the axis.
	Max float32
}

// AppendVariationAxes appends the font's variation axes to axes and returns the extended slice,
// in the order they are defined in the font.
// The result is unchanged when the font is not a variable font.
func (g *GoTextFaceSource) AppendVariationAxes(axes []VariationAxis) []VariationAxis {
	return append(axes, g.variationAxes...)
}

// variationAxesFromLoader parses the font's 'fvar' table and returns its axes.
// variationAxesFromLoader returns nil when the table is missing or broken.
func variationAxesFromLoader(loader *opentype.Loader) []VariationAxis {
	raw, err := loader.RawTable(opentype.MustNewTag("fvar"))
	if err != nil {
		return nil
	}
	fvar, _, err := tables.ParseFvar(raw)
	if err != nil {
		return nil
	}
	if len(fvar.FvarRecords.Axis) == 0 {
		return nil
	}
	axes := make([]VariationAxis, 0, len(fvar.FvarRecords.Axis))
	for _, a := range fvar.FvarRecords.Axis {
		axes = append(axes, VariationAxis{
			Tag:     Tag(a.Tag),
			Min:     a.Minimum,
			Default: a.Default,
			Max:     a.Maximum,
		})
	}
	return axes
}

// UnsafeInternal returns its font.Face.
// The return value type is any since github.com/go-text/typesettings's API is now unstable.
//
// UnsafeInternal is unsafe since this might make internal cache states out of sync.
//
// UnsafeInternal might have breaking changes even in the same major version.
func (g *GoTextFaceSource) UnsafeInternal() any {
	return g.f
}

// buildAdvances returns a slice of length len(text)+1 where element i is the
// visual X of the caret at logical byte i, using the leading-edge
// convention: the value is the leading edge of the cluster that starts
// at byte i (left edge in an LTR run, right edge in an RTL run). A byte
// inside a cluster snaps to the cluster's leading-edge X in logical
// order.
//
// The final element a[len(text)] is defined as the total visual line
// width, which is one of several reasonable end-of-text conventions
// chosen here for caret-at-line-end semantics. Under the leading-edge
// rule alone this position is otherwise ambiguous when the last logical
// character is in a run whose direction differs from the base.
//
// The leading-edge convention picks one of the two visually valid carets
// at a bidi level boundary; affinity-aware positioning is not exposed.
func buildAdvances(outputs []shapedRun, text string) []fixed.Int26_6 {
	// Rune index → byte index, plus a final entry at len(text).
	runeToByte := make([]int, 0, len(text)+1)
	for i := range text {
		runeToByte = append(runeToByte, i)
	}
	runeToByte = append(runeToByte, len(text))

	// buildOutputs returns outputs in visual left-to-right order, so
	// walking the slice and accumulating each run's Advance yields
	// each run's left-edge X. Within a run HarfBuzz emits glyphs in
	// visual order (leftmost first) regardless of run direction; the
	// leading edge of a cluster is on the left side of its visual
	// glyph for an LTR run and on the right side for an RTL run.
	a := make([]fixed.Int26_6, len(text)+1)
	set := make([]bool, len(text)+1)
	var x fixed.Int26_6
	for oi := range outputs {
		out := &outputs[oi]
		runLeftX := x
		rtl := out.direction.Progression() == di.TowardTopLeft
		var cum fixed.Int26_6 // sum of advances of earlier glyphs in this run
		for gi := range out.glyphs {
			gl := &out.glyphs[gi]
			startByte := runeToByte[gl.cluster]
			var leading fixed.Int26_6
			if rtl {
				leading = runLeftX + cum + gl.Advance
			} else {
				leading = runLeftX + cum
			}
			// The first glyph of a multi-glyph cluster wins; later
			// glyphs in the same cluster share the leading edge.
			if !set[startByte] {
				a[startByte] = leading
				set[startByte] = true
			}
			cum += gl.Advance
		}
		x += out.advance
	}
	totalWidth := x

	// Bytes that don't start a cluster (interior bytes of a
	// multi-byte rune or a multi-rune cluster) snap to the cluster's
	// leading-edge X in logical order.
	for i := 1; i < len(a); i++ {
		if !set[i] {
			a[i] = a[i-1]
		}
	}
	// The end-of-text entry is the total visual line width.
	a[len(text)] = totalWidth
	return a
}

// advanceAt returns the advance from the start of text to indexInBytes.
// indexInBytes that falls inside a glyph cluster snaps to the cluster's start.
func (g *GoTextFaceSource) advanceAt(text string, face *GoTextFace, indexInBytes int) fixed.Int26_6 {
	g.copyCheck()

	if indexInBytes <= 0 {
		return 0
	}

	if ch, ok := g.singleChunk(text, face); ok {
		chunkText := text[ch.Start:ch.End]
		v := g.outputCacheValue(chunkText, face)
		if indexInBytes >= ch.End {
			return v.totalAdvance()
		}
		a := v.ensureAdvances(chunkText)
		local := indexInBytes - ch.Start
		if local >= len(a) {
			return a[len(a)-1]
		}
		return a[local]
	}

	chunks := g.chunks(text, face)
	if len(chunks) == 1 {
		// Single-chunk path: index into the chunk's advance slice
		// directly. The chunk may end before len(text) when a line
		// break trimmed the first line shorter than the input.
		ch := chunks[0]
		chunkText := text[ch.Start:ch.End]
		v := g.outputCacheValue(chunkText, face)
		if indexInBytes >= ch.End {
			return v.totalAdvance()
		}
		a := v.ensureAdvances(chunkText)
		local := indexInBytes - ch.Start
		if local >= len(a) {
			return a[len(a)-1]
		}
		return a[local]
	}

	// Stack arrays rather than reusable struct fields: this path
	// runs without shapeMu, so a shared buffer would race.
	var levelsArr [16]bidi.Level
	var orderArr [16]int
	order := appendChunksVisualOrder(orderArr[:0], levelsArr[:0], chunks)

	targetLogical := -1
	for li, ch := range chunks {
		if indexInBytes < ch.End {
			targetLogical = li
			break
		}
	}

	var x fixed.Int26_6
	for _, li := range order {
		ch := chunks[li]
		chunkText := text[ch.Start:ch.End]
		v := g.outputCacheValue(chunkText, face)
		if li == targetLogical {
			chunkAdv := v.ensureAdvances(chunkText)
			local := max(indexInBytes-ch.Start, 0)
			if local >= len(chunkAdv) {
				local = len(chunkAdv) - 1
			}
			return x + chunkAdv[local]
		}
		x += v.totalAdvance()
	}
	// indexInBytes is past every chunk: return the total visual width.
	return x
}

// glyphs returns per-glyph wrappers for text, computed from the cached
// shape outputs.
func (g *GoTextFaceSource) glyphs(text string, face *GoTextFace) []goTextGlyph {
	g.copyCheck()

	if ch, ok := g.singleChunk(text, face); ok {
		chunkText := text[ch.Start:ch.End]
		return g.outputCacheValue(chunkText, face).ensureGlyphs(g, chunkText, face)
	}

	chunks := g.chunks(text, face)
	if len(chunks) == 1 {
		ch := chunks[0]
		chunkText := text[ch.Start:ch.End]
		return g.outputCacheValue(chunkText, face).ensureGlyphs(g, chunkText, face)
	}
	return g.chunkedGlyphsCache.getOrCreate(face.outputCacheKey(text), func() ([]goTextGlyph, bool) {
		return g.joinChunkGlyphs(text, face, chunks), true
	})
}

// appendClusterAdvances appends per-glyph byte ranges and horizontal advances
// for text directly from cached shaping runs without building goTextGlyphs or
// computing glyph extents.
func (g *GoTextFaceSource) appendClusterAdvances(dst []ClusterAdvance, text string, face *GoTextFace, indexOffset int) []ClusterAdvance {
	g.copyCheck()
	horizontal := face.direction().isHorizontal()

	if ch, ok := g.singleChunk(text, face); ok {
		chunkText := text[ch.Start:ch.End]
		v := g.outputCacheValue(chunkText, face)
		return appendRunClusterAdvances(dst, v.runs, chunkText, indexOffset+ch.Start, horizontal)
	}

	chunks := g.chunks(text, face)
	if len(chunks) == 1 {
		ch := chunks[0]
		chunkText := text[ch.Start:ch.End]
		v := g.outputCacheValue(chunkText, face)
		return appendRunClusterAdvances(dst, v.runs, chunkText, indexOffset+ch.Start, horizontal)
	}

	var levelsArr [16]bidi.Level
	var orderArr [16]int
	order := appendChunksVisualOrder(orderArr[:0], levelsArr[:0], chunks)
	for _, li := range order {
		ch := chunks[li]
		chunkText := text[ch.Start:ch.End]
		v := g.outputCacheValue(chunkText, face)
		dst = appendRunClusterAdvances(dst, v.runs, chunkText, indexOffset+ch.Start, horizontal)
	}
	return dst
}

func appendRunClusterAdvances(dst []ClusterAdvance, runs []shapedRun, text string, byteOffset int, horizontal bool) []ClusterAdvance {
	var total int
	for i := range runs {
		total += len(runs[i].glyphs)
	}
	if total == 0 {
		return dst
	}
	dst = slices.Grow(dst, total)

	if isASCIIString(text) {
		for i := range runs {
			glyphs := runs[i].glyphs
			for j := range glyphs {
				gl := &glyphs[j]
				var advX float64
				if horizontal {
					advX = fixed26_6ToFloat64(gl.Advance)
				}
				dst = append(dst, ClusterAdvance{
					StartIndexInBytes: byteOffset + int(gl.cluster),
					EndIndexInBytes:   byteOffset + int(gl.cluster+gl.runes),
					AdvanceX:          advX,
				})
			}
		}
		return dst
	}

	var idxBuf [128]int
	indices := idxBuf[:0]
	for i := range text {
		indices = append(indices, i)
	}
	indices = append(indices, len(text))

	for i := range runs {
		glyphs := runs[i].glyphs
		for j := range glyphs {
			gl := &glyphs[j]
			var advX float64
			if horizontal {
				advX = fixed26_6ToFloat64(gl.Advance)
			}
			dst = append(dst, ClusterAdvance{
				StartIndexInBytes: byteOffset + indices[gl.cluster],
				EndIndexInBytes:   byteOffset + indices[gl.cluster+gl.runes],
				AdvanceX:          advX,
			})
		}
	}
	return dst
}

// joinChunkGlyphs returns the glyphs of the chunks of text in visual order.
func (g *GoTextFaceSource) joinChunkGlyphs(text string, face *GoTextFace, chunks []chunk.Chunk) []goTextGlyph {
	// Stack arrays rather than reusable struct fields: this path
	// runs without shapeMu, so a shared buffer would race.
	var levelsArr [16]bidi.Level
	var orderArr [16]int
	order := appendChunksVisualOrder(orderArr[:0], levelsArr[:0], chunks)

	chunkGlyphs := make([][]goTextGlyph, len(chunks))
	var total int
	for i, ch := range chunks {
		chunkText := text[ch.Start:ch.End]
		chunkGlyphs[i] = g.outputCacheValue(chunkText, face).ensureGlyphs(g, chunkText, face)
		total += len(chunkGlyphs[i])
	}
	result := make([]goTextGlyph, 0, total)
	for _, li := range order {
		ch := chunks[li]
		for _, gl := range chunkGlyphs[li] {
			translated := gl
			translated.startIndex += int32(ch.Start)
			translated.endIndex += int32(ch.Start)
			result = append(result, translated)
		}
	}
	return result
}

// outputCacheValue returns the cached shape-output bundle for the
// (text, face) pair, shaping it on first lookup. Both
// [GoTextFaceSource.advances] and [GoTextFaceSource.glyphs] derive
// their results from this single shaped form, so one piece of text is
// shaped at most once regardless of which path arrives first.
func (g *GoTextFaceSource) outputCacheValue(text string, face *GoTextFace) *goTextOutputCacheValue {
	key := face.outputCacheKey(text)
	return g.outputCache.getOrCreate(key, func() (*goTextOutputCacheValue, bool) {
		g.shapeMu.Lock()
		defer g.shapeMu.Unlock()
		runs := compactRuns(g.buildOutputs(text, face), float64ToFixed26_6(face.LetterSpacing))
		const maxRetainedShapeCap = 4096
		clear(g.outputsBuf)
		if cap(g.outputsBuf) > maxRetainedShapeCap {
			g.outputsBuf = nil
		}
		if cap(g.glyphsBuf) > maxRetainedShapeCap {
			g.glyphsBuf = nil
		}
		if cap(g.runes) > maxRetainedShapeCap {
			g.runes = nil
		}
		if cap(g.bidiLevelsBuf) > maxRetainedShapeCap {
			g.bidiLevelsBuf = nil
		}
		if cap(g.visualOrderBuf) > maxRetainedShapeCap {
			g.visualOrderBuf = nil
		}
		if cap(g.inputsBuf) > maxRetainedShapeCap {
			g.inputsBuf = nil
		}
		g.shaper.TrimScratch(maxRetainedShapeCap)
		g.seg.TrimScratch(maxRetainedShapeCap)
		g.bidiPara.TrimScratch(maxRetainedShapeCap)
		return &goTextOutputCacheValue{
			runs: runs,
		}, true
	})
}

// faceBitmapState describes how bitmap strikes apply to a face size.
type faceBitmapState struct {
	// xPpem and yPpem are the pixel-per-em values pushed to the font,
	// used to select a bitmap strike. Both are zero when the font has
	// no bitmap strikes.
	xPpem, yPpem uint16

	// useBitmap indicates that the font has bitmap strikes and bitmap
	// glyph data should be considered for rendering.
	useBitmap bool

	// exact indicates that face.Size matches a strike's pixel size, so
	// bitmaps render pixel-perfect without scaling. When false, a
	// glyph's outline takes precedence over its scaled bitmap.
	exact bool
}

// applyFaceState updates the shared font state to reflect face and
// returns the resulting bitmap state.
//
// The caller must hold g.shapeMu.
func (g *GoTextFaceSource) applyFaceState(face *GoTextFace) faceBitmapState {
	if s := face.variationsString; s != g.lastVariationsString {
		g.f.SetVariations(face.variations)
		g.lastVariationsString = s
	}

	var bm faceBitmapState
	if sizes := g.bitmapSizes(); len(sizes) > 0 {
		for _, bs := range sizes {
			if float64(bs.YPpem) == face.Size {
				bm = faceBitmapState{xPpem: bs.XPpem, yPpem: bs.YPpem, useBitmap: true, exact: true}
				break
			}
		}
		if !bm.exact && face.Size > 0 {
			// No strike matches the size exactly. Request the size as
			// the ppem so that the font selects the best strike (the
			// smallest strike not smaller than the request, if any),
			// whose bitmap is scaled at rendering (#2649).
			p := uint16(min(math.Ceil(face.Size), math.MaxUint16))
			bm = faceBitmapState{xPpem: p, yPpem: p, useBitmap: true}
		}
	}
	if bm.xPpem != g.lastXPpem || bm.yPpem != g.lastYPpem {
		g.f.SetPpem(bm.xPpem, bm.yPpem)
		g.lastXPpem, g.lastYPpem = bm.xPpem, bm.yPpem
	}
	return bm
}

// buildOutputs runs HarfBuzz shaping on text and returns the per-segment
// outputs, including per-glyph extents.
//
// The caller must hold g.shapeMu.
func (g *GoTextFaceSource) buildOutputs(text string, face *GoTextFace) []shaping.Output {
	_ = g.applyFaceState(face)

	g.runes = g.runes[:0]
	for _, r := range text {
		g.runes = append(g.runes, r)
	}
	input := shaping.Input{
		Text:         g.runes,
		RunStart:     0,
		RunEnd:       len(g.runes),
		Direction:    face.diDirection(),
		Face:         g.f,
		FontFeatures: face.features,
		Size:         float64ToFixed26_6(face.Size),
		Script:       face.gScript(),
		Language:     language.Language(face.Language.String()),
	}

	inputs := g.seg.Split(input, &singleFontmap{face: g.f})

	// Reorder inputs into visual (left-to-right) order by running the
	// Unicode Bidirectional Algorithm to obtain per-run levels and
	// applying rule L2. The segmenter already splits the text at bidi
	// boundaries, so every input is at a single uniform level. L2 is
	// skipped for vertical faces. Rule L1 is applied by
	// bidi.Paragraph.Segment itself.
	if !face.diDirection().IsVertical() && len(inputs) > 1 {
		defaultBidiDir := bidi.LeftToRight
		if face.diDirection().Progression() == di.TowardTopLeft {
			defaultBidiDir = bidi.RightToLeft
		}
		bidiRuns := g.bidiPara.Segment(g.runes, defaultBidiDir)

		g.bidiLevelsBuf = slices.Grow(g.bidiLevelsBuf[:0], len(inputs))
		var bi int
		for _, in := range inputs {
			for bi+1 < bidiRuns.NumRuns() && bidiRuns.Run(bi).End <= in.RunStart {
				bi++
			}
			var level bidi.Level
			if bidiRuns.NumRuns() > 0 {
				level = bidiRuns.Run(bi).Level
			}
			g.bidiLevelsBuf = append(g.bidiLevelsBuf, level)
		}

		g.visualOrderBuf = appendL2VisualOrder(g.visualOrderBuf, g.bidiLevelsBuf)
		g.inputsBuf = slices.Grow(g.inputsBuf[:0], len(inputs))
		for _, li := range g.visualOrderBuf {
			g.inputsBuf = append(g.inputsBuf, inputs[li])
		}
		inputs = g.inputsBuf
	}

	g.outputsBuf = slices.Grow(g.outputsBuf[:0], len(inputs))[:len(inputs)]
	if len(inputs) == 1 {
		out := g.shaper.ShapeInto(inputs[0], g.glyphsBuf)
		g.glyphsBuf = out.Glyphs
		(shaping.Line{out}).AdjustBaselines()
		g.outputsBuf[0] = out
		return g.outputsBuf
	}
	used := 0
	for i, input := range inputs {
		var dst []shaping.Glyph
		if used < cap(g.glyphsBuf) {
			dst = g.glyphsBuf[used:used:cap(g.glyphsBuf)]
		}
		out := g.shaper.ShapeInto(input, dst)
		if n := len(out.Glyphs); n > 0 && used+n <= cap(g.glyphsBuf) && &out.Glyphs[0] == &g.glyphsBuf[:cap(g.glyphsBuf)][used] {
			used += n
			g.glyphsBuf = g.glyphsBuf[:used]
		}
		(shaping.Line{out}).AdjustBaselines()
		g.outputsBuf[i] = out
	}
	return g.outputsBuf
}

// appendL2VisualOrder appends to dst[:0] a permutation of
// [0, len(levels)) that lists the input indices in visual
// left-to-right order, per the Unicode Bidirectional Algorithm rule
// L2: from the highest level in the line down to the lowest odd
// level, reverse each contiguous run of indices whose level is at
// least the current pass level.
func appendL2VisualOrder(dst []int, levels []bidi.Level) []int {
	dst = slices.Grow(dst[:0], len(levels))
	for i := range levels {
		dst = append(dst, i)
	}
	if len(levels) <= 1 {
		return dst
	}

	var maxLevel bidi.Level
	minOddLevel := bidi.Level(127)
	for _, l := range levels {
		maxLevel = max(maxLevel, l)
		if l%2 == 1 && l < minOddLevel {
			minOddLevel = l
		}
	}
	if minOddLevel > maxLevel {
		return dst
	}

	for level := maxLevel; level >= minOddLevel; level-- {
		for i := 0; i < len(dst); {
			if levels[dst[i]] < level {
				i++
				continue
			}
			j := i
			for j < len(dst) && levels[dst[j]] >= level {
				j++
			}
			slices.Reverse(dst[i:j])
			i = j
		}
	}
	return dst
}

// appendChunksVisualOrder appends to dstOrder[:0] a permutation of
// [0, len(chunks)) that lists the chunks in UAX #9 L2 visual order.
// levelsBuf is used as scratch space for the per-chunk level slice;
// pass nil if no buffer is available.
func appendChunksVisualOrder(dstOrder []int, levelsBuf []bidi.Level, chunks []chunk.Chunk) []int {
	levelsBuf = slices.Grow(levelsBuf[:0], len(chunks))
	for _, ch := range chunks {
		levelsBuf = append(levelsBuf, ch.Level)
	}
	return appendL2VisualOrder(dstOrder, levelsBuf)
}

// buildGlyphs converts already-shaped outputs into per-glyph render
// data entries (each carrying eager bounds plus the parameters needed
// for a later realize).
//
// The caller must hold g.shapeMu.
func (g *GoTextFaceSource) buildGlyphs(runs []shapedRun, text string, face *GoTextFace) []goTextGlyph {
	bm := g.applyFaceState(face)

	var indices []int
	for i := range text {
		indices = append(indices, i)
	}
	indices = append(indices, len(text))

	variations := face.variationsString

	// Snapshot the variations slice once; every glyphRenderData built
	// in this call shares the same underlying copy. The user-facing
	// face.variations may be replaced by a later SetVariation, so each
	// buildGlyphs call needs its own copy, but all glyphs within one
	// call can safely point at the same snapshot.
	variationsSnapshot := slices.Clone(face.variations)

	var n int
	for i := range runs {
		n += len(runs[i].glyphs)
	}
	gs := make([]goTextGlyph, 0, n)
	for _, out := range runs {
		sideways := out.direction.IsSideways()
		slant := face.slant()
		if out.direction.IsVertical() {
			slant = 0
		}
		for _, gl := range out.glyphs {
			if g.renderDataCache == nil {
				g.renderDataCache = newCache[glyphRenderDataCacheKey, *glyphRenderData](512)
			}
			renderKey := glyphRenderDataCacheKey{
				gid:        gl.GlyphID,
				variations: variations,
				sideways:   sideways,
				size:       out.size,
				slant:      slant,
			}
			render := g.renderDataCache.getOrCreate(renderKey, func() (*glyphRenderData, bool) {
				return g.buildRenderData(gl.shapedGlyph, out.size, sideways, variationsSnapshot, variations, bm, slant)
			})

			gs = append(gs, goTextGlyph{
				shapingGlyph: gl.shapedGlyph,
				startIndex:   int32(indices[gl.cluster]),
				endIndex:     int32(indices[gl.cluster+gl.runes]),
				render:       render,
			})
		}
	}
	return gs
}

// buildRenderData computes the eager parts of a glyph's render data —
// its bounding rectangle and the bitmap-mode discriminator — and
// captures the parameters needed to defer everything else (the
// GlyphData fetch, segment scaling, bitmap decoding) to a later
// [GoTextFaceSource.realizeRenderData] call. It returns (nil, false)
// for glyphs that produce no bounds (control characters, glyphs
// absent from the font) when not in bitmap mode; in bitmap mode a
// render data is returned even if GlyphExtents fails, in case the
// realize step finds a usable bitmap entry for the glyph.
//
// The caller must hold g.shapeMu.
func (g *GoTextFaceSource) buildRenderData(gl shapedGlyph, size fixed.Int26_6, sideways bool, variations []font.Variation, variationsString string, bm faceBitmapState, slant float64) (*glyphRenderData, bool) {
	useBitmap := bm.useBitmap
	if useBitmap && !bm.exact {
		// At a size without a pixel-perfect strike, decide per glyph
		// whether to scale the strike's bitmap. Color bitmaps (color
		// emoji fonts) are always used since these glyphs have no other
		// renderable form. A monochrome bitmap is dropped in favor of
		// the glyph's outline, which renders with better fidelity at
		// arbitrary sizes; color bitmap fonts typically have only stub
		// outlines, which must not win here.
		switch d := g.fetchGlyphData(gl.GlyphID, variationsString, sideways, size, gl.YOffset, true).(type) {
		case font.GlyphBitmap:
			switch d.Format {
			case font.BlackAndWhite, font.BlackAndWhiteByteAligned:
				if d.Outline != nil && len(d.Outline.Segments) > 0 {
					useBitmap = false
				}
			}
		default:
			useBitmap = false
		}
	}
	// bounds is the source of truth for the glyph's rendered
	// rectangle on both the outline and bitmap render paths. In
	// outline mode [font.Face.GlyphExtents] resolves through glyf or
	// CFF and matches the bounds of the eventually-realized segments.
	// In bitmap mode it resolves through sbix or CBDT/EBDT and
	// matches the dimensions of the bitmap that realize will decode.
	var bounds fixed.Rectangle26_6
	if ext, ok := g.glyphExtents(gl.GlyphID); ok {
		var yOffset float32
		if sideways {
			yOffset = fixed26_6ToFloat32(-gl.YOffset) / fixed26_6ToFloat32(size) * float32(g.f.Upem())
		}
		scale := float32(g.scale(fixed26_6ToFloat64(size)))
		bounds = glyphExtentsToBounds(ext, scale, sideways, yOffset)
	}

	if bounds.Empty() && !useBitmap {
		return nil, false
	}
	// Only an outline leans: a strike of pixels and the layers of a color
	// glyph are drawn as they are.
	if slant != 0 && (useBitmap || g.hasColorGlyph(gl.GlyphID)) {
		slant = 0
	}
	bounds = slantBounds(bounds, slant)

	// variations is a caller-owned snapshot — taken by buildGlyphs
	// once per call and shared across every glyph it builds. Storing
	// the slice header by value is safe because the caller never
	// mutates the underlying array.
	return &glyphRenderData{
		bounds:      bounds,
		useBitmap:   useBitmap,
		source:      g,
		gid:         gl.GlyphID,
		size:        size,
		sideways:    sideways,
		yOffset:     gl.YOffset,
		variations:  variations,
		bitmapXPpem: bm.xPpem,
		bitmapYPpem: bm.yPpem,
		slant:       slant,
	}, true
}

// slantBounds is the box of an outline within bounds once it leans by
// slant about the baseline: what is above the baseline moves right and
// what is below it left, so the box grows on both sides.
func slantBounds(bounds fixed.Rectangle26_6, slant float64) fixed.Rectangle26_6 {
	if slant == 0 || bounds.Empty() {
		return bounds
	}
	lean := func(y fixed.Int26_6) fixed.Int26_6 { return fixed.Int26_6(math.Round(-slant * float64(y))) }
	top, bottom := lean(bounds.Min.Y), lean(bounds.Max.Y)
	bounds.Min.X += min(top, bottom)
	bounds.Max.X += max(top, bottom)
	return bounds
}

// hasColorGlyph reports whether gid is drawn from color layers or an SVG
// document, not from its outline alone.
//
// The caller must hold g.shapeMu.
func (g *GoTextFaceSource) hasColorGlyph(gid font.GID) bool {
	// Not GlyphData, which decodes the outline of a glyph that is neither.
	if _, ok := g.f.GlyphDataColor(gid); ok {
		return true
	}
	_, ok := g.f.GlyphDataSVG(gid)
	return ok
}

// svgGlyphData returns the rasterization data for gid's OpenType SVG glyph:
// the document reduced to the glyph's own description, plus the
// resolved viewBox. It returns nil when the glyph cannot be extracted
// from a document shared by multiple glyphs.
//
// The caller must hold g.shapeMu.
func (g *GoTextFaceSource) svgGlyphData(svg font.GlyphSVG, gid font.GID) *svgGlyphData {
	if len(svg.Source) == 0 {
		return nil
	}
	key := &svg.Source[0]
	idx, ok := g.svgDocIndexes[key]
	if !ok {
		idx = newSVGDocIndex(svg.Source)
		if g.svgDocIndexes == nil {
			g.svgDocIndexes = map[*byte]*svgDocIndex{}
		}
		// The cache grows by one entry per document for uncompressed
		// SVG tables. Gzipped documents miss the cache on every fetch;
		// the reset keeps such fonts from accumulating entries forever.
		if len(g.svgDocIndexes) >= 512 {
			clear(g.svgDocIndexes)
		}
		g.svgDocIndexes[key] = idx
	}
	source := idx.glyphDocument(uint32(gid))
	if source == nil {
		return nil
	}
	return &svgGlyphData{
		source:  source,
		viewBox: svg.ViewBox,
	}
}

// glyphExtents returns the extents of gid. A COLRv0 color glyph
// resolves to the union of its layers' extents: the layers, not the
// base glyph's own outline, are what is rendered, and they may extend
// beyond it. A COLRv1 color glyph resolves to its clip box, if any:
// such glyphs typically have an empty base outline, and the clip box
// also bounds the SVG fallback used to render them.
//
// The caller must hold g.shapeMu.
func (g *GoTextFaceSource) glyphExtents(gid font.GID) (font.GlyphExtents, bool) {
	if g.f.COLR != nil {
		if c, ok := g.f.GlyphDataColor(gid); ok {
			if layers, ok := c.Paint.(tables.PaintColrLayersResolved); ok {
				if ext, ok := g.colrV0LayersExtents(layers); ok {
					return ext, true
				}
			} else if ext, ok := colrClipBoxExtents(g.f.COLR.ClipList, gid); ok {
				return ext, true
			}
		}
	}
	// The parser looks in 'sbix' first, at the resolution last set.
	if g.sbix != nil {
		if ext, ok := g.sbix.extents(gid, g.lastXPpem, g.lastYPpem); ok {
			return ext, true
		}
	}
	return g.f.GlyphExtents(gid)
}

// colrV0LayersExtents returns the union of the extents of COLRv0 layers.
//
// The caller must hold g.shapeMu.
func (g *GoTextFaceSource) colrV0LayersExtents(layers tables.PaintColrLayersResolved) (font.GlyphExtents, bool) {
	var x0, x1, y0, y1 float32
	var found bool
	for _, l := range layers {
		e, ok := g.f.GlyphExtents(font.GID(l.GlyphID))
		if !ok {
			continue
		}
		// YBearing is the top edge and Height is negative.
		ex0, ex1 := e.XBearing, e.XBearing+e.Width
		ey0, ey1 := e.YBearing+e.Height, e.YBearing
		if !found {
			x0, x1, y0, y1 = ex0, ex1, ey0, ey1
			found = true
			continue
		}
		x0, x1 = min(x0, ex0), max(x1, ex1)
		y0, y1 = min(y0, ey0), max(y1, ey1)
	}
	if !found {
		return font.GlyphExtents{}, false
	}
	return font.GlyphExtents{
		XBearing: x0,
		YBearing: y1,
		Width:    x1 - x0,
		Height:   y0 - y1,
	}, true
}

// colrClipBoxExtents returns the extents of gid's COLRv1 clip box, if
// present in the clip list.
func colrClipBoxExtents(clips tables.ClipList, gid font.GID) (font.GlyphExtents, bool) {
	if gid > math.MaxUint16 {
		return font.GlyphExtents{}, false
	}
	box, ok := clips.Search(tables.GlyphID(gid))
	if !ok {
		return font.GlyphExtents{}, false
	}
	var xMin, yMin, xMax, yMax int16
	switch b := box.(type) {
	case tables.ClipBoxFormat1:
		xMin, yMin, xMax, yMax = b.XMin, b.YMin, b.XMax, b.YMax
	case tables.ClipBoxFormat2:
		// Variation deltas are not applied.
		xMin, yMin, xMax, yMax = b.XMin, b.YMin, b.XMax, b.YMax
	default:
		return font.GlyphExtents{}, false
	}
	return font.GlyphExtents{
		XBearing: float32(xMin),
		YBearing: float32(yMax),
		Width:    float32(xMax) - float32(xMin),
		Height:   float32(yMin) - float32(yMax),
	}, true
}

// fetchGlyphData returns the glyph data for gid via the glyph data
// cache. Cached entries are reusable across glyph instances sharing
// (gid, variations, sideways, size). useBitmap selects the bitmap-mode
// cache key; the outline path is ppem-independent and shares one entry
// across sizes (see glyphDataCacheKey).
//
// The caller must hold g.shapeMu, and the shared font state must
// reflect the given variations and the bitmap-mode ppem.
func (g *GoTextFaceSource) fetchGlyphData(gid font.GID, variationsString string, sideways bool, size, yOffset fixed.Int26_6, useBitmap bool) font.GlyphData {
	if g.glyphDataCache == nil {
		g.glyphDataCache = newCache[glyphDataCacheKey, font.GlyphData](512)
	}
	var keySize fixed.Int26_6
	if useBitmap {
		keySize = size
	}
	key := glyphDataCacheKey{
		gid:        gid,
		variations: variationsString,
		sideways:   sideways,
		size:       keySize,
	}
	return g.glyphDataCache.getOrCreate(key, func() (font.GlyphData, bool) {
		d := g.glyphData(gid)
		if d == nil {
			return nil, false
		}
		if outline, ok := d.(font.GlyphOutline); ok && sideways {
			outline.Sideways(fixed26_6ToFloat32(-yOffset) / fixed26_6ToFloat32(size) * float32(g.f.Upem()))
		}
		return d, true
	})
}

// glyphData is gid's data as the parser's GlyphData finds it: a color
// glyph, a bitmap, an SVG glyph or an outline, the first there is. The
// bitmap of a source with a lazy 'sbix' table comes from it.
//
// The caller must hold g.shapeMu.
func (g *GoTextFaceSource) glyphData(gid font.GID) font.GlyphData {
	if g.sbix == nil {
		return g.f.GlyphData(gid)
	}
	if d, ok := g.f.GlyphDataColor(gid); ok {
		return d
	}
	if d, ok := g.sbix.bitmap(gid, g.lastXPpem, g.lastYPpem); ok {
		if o, ok := g.f.GlyphDataOutline(gid); ok {
			d.Outline = &o
		}
		return d
	}
	return g.f.GlyphData(gid)
}

// realizeRenderData performs the deferred work that buildRenderData
// captured params for: fetching glyph data, scaling outline segments,
// and decoding bitmaps, then writes the results back onto rd.
//
// realizeRenderData acquires g.shapeMu because it mutates shared
// font state (g.f variations and ppem) and reads from g.glyphDataCache.
func (g *GoTextFaceSource) realizeRenderData(rd *glyphRenderData) {
	g.shapeMu.Lock()
	defer g.shapeMu.Unlock()

	// Re-apply the face state captured at build time. The current
	// g.f state may belong to a different face configuration if
	// shaping or another realize has run since.
	variationsString := encodeVariations(rd.variations)
	if variationsString != g.lastVariationsString {
		g.f.SetVariations(rd.variations)
		g.lastVariationsString = variationsString
	}
	var wantX, wantY uint16
	if rd.useBitmap {
		wantX, wantY = rd.bitmapXPpem, rd.bitmapYPpem
	}
	if wantX != g.lastXPpem || wantY != g.lastYPpem {
		g.f.SetPpem(wantX, wantY)
		g.lastXPpem, g.lastYPpem = wantX, wantY
	}

	data := g.fetchGlyphData(rd.gid, variationsString, rd.sideways, rd.size, rd.yOffset, rd.useBitmap)
	if data == nil {
		return
	}

	var rawSegs []opentype.Segment
	var rawBitmap font.GlyphBitmap
	var hasRawBitmap bool
	switch d := data.(type) {
	case font.GlyphOutline:
		rawSegs = d.Segments
	case font.GlyphSVG:
		rawSegs = d.Outline.Segments
		// A sideways SVG glyph would need a rotated rasterization, which
		// is not supported; the fallback outline is used instead.
		if !rd.sideways {
			rd.realizedSVG = g.svgGlyphData(d, rd.gid)
		}
	case font.GlyphBitmap:
		if d.Outline != nil {
			rawSegs = d.Outline.Segments
		}
		if rd.useBitmap {
			rawBitmap = d
			hasRawBitmap = true
		}
	case font.GlyphColor:
		// Only COLRv0 layer lists are supported. A COLRv1 paint graph
		// (gradients, transforms, compositions) falls back to the SVG
		// table, if any, and then to the base glyph's outline. A
		// sideways color glyph would need a rotated rasterization,
		// which is not supported either.
		if layers, ok := d.Paint.(tables.PaintColrLayersResolved); ok && !rd.sideways {
			scale := float32(g.scale(fixed26_6ToFloat64(rd.size)))
			rd.realizedCOLRV0Layers = g.appendCOLRV0Layers(nil, layers, scale)
		}
		if len(rd.realizedCOLRV0Layers) == 0 && !rd.sideways {
			if svg, ok := g.f.GlyphDataSVG(rd.gid); ok {
				rd.realizedSVG = g.svgGlyphData(svg, rd.gid)
			}
			if rd.realizedSVG == nil {
				if o, ok := g.f.GlyphDataOutline(rd.gid); ok {
					rawSegs = o.Segments
				}
			}
		}
	}

	if len(rawSegs) > 0 {
		scale := float32(g.scale(fixed26_6ToFloat64(rd.size)))
		segs := make([]opentype.Segment, len(rawSegs))
		for i, seg := range rawSegs {
			segs[i] = seg
			for j := range seg.Args {
				segs[i].Args[j].X *= scale
				segs[i].Args[j].Y *= -scale
				// Y grows downward here, so a point above the baseline
				// moves right.
				segs[i].Args[j].X -= float32(rd.slant) * segs[i].Args[j].Y
			}
		}
		rd.realizedSegments = segs
	}
	if hasRawBitmap {
		rd.realizedBitmap = scaleBitmapToBounds(decodeBitmapGlyph(rawBitmap), rd.bounds)
		if rd.realizedBitmap != nil {
			switch rawBitmap.Format {
			case font.PNG, font.JPG, font.TIFF:
				rd.realizedBitmapColored = true
			}
		}
	}
}

// scaleBitmapToBounds scales a decoded bitmap glyph image to the pixel
// dimensions of bounds, which is where layout places the glyph image.
// The image is returned as is when it already matches, in particular
// when the face size equals the strike's pixel size.
func scaleBitmapToBounds(img image.Image, bounds fixed.Rectangle26_6) image.Image {
	if img == nil {
		return nil
	}
	w, h := (bounds.Max.X - bounds.Min.X).Ceil(), (bounds.Max.Y - bounds.Min.Y).Ceil()
	if w <= 0 || h <= 0 {
		return img
	}
	if b := img.Bounds(); b.Dx() == w && b.Dy() == h {
		return img
	}
	scaled := image.NewRGBA(image.Rect(0, 0, w, h))
	xdraw.BiLinear.Scale(scaled, scaled.Bounds(), img, img.Bounds(), xdraw.Over, nil)
	return scaled
}

func (g *GoTextFaceSource) scale(size float64) float64 {
	return size / float64(g.f.Upem())
}

func (g *GoTextFaceSource) getOrCreateGlyphImage(goTextFace *GoTextFace, key goTextGlyphImageCacheKey, create func() (glyphImageSlot, bool)) *ggfx.Image {
	return g.glyphImageCache.getOrCreate(goTextFace, key, create)
}

func (g *GoTextFaceSource) metrics(size float64) Metrics {
	um := g.unscaledMetrics
	scale := g.scale(size)
	return Metrics{
		HLineGap:  um.HLineGap * scale,
		HAscent:   um.HAscent * scale,
		HDescent:  um.HDescent * scale,
		VLineGap:  um.VLineGap * scale,
		VAscent:   um.VAscent * scale,
		VDescent:  um.VDescent * scale,
		XHeight:   um.XHeight * scale,
		CapHeight: um.CapHeight * scale,
	}
}

// HasRune reports whether the font's cmap maps r to a glyph. It reads the
// immutable ASCII bitmap or the read-only cmap directly, so it takes no lock
// and is safe from any goroutine.
func (g *GoTextFaceSource) HasRune(r rune) bool {
	return g.hasGlyph(r)
}

func (g *GoTextFaceSource) hasGlyph(r rune) bool {
	if uint32(r) < 128 {
		return g.asciiGlyphs[r>>6]&(1<<(uint(r)&63)) != 0
	}
	if r < 0 {
		return false
	}
	_, ok := g.f.Cmap.Lookup(r)
	return ok
}

// maxInlineASCIIChunkBytes matches chunk.fallbackBytes (4 KiB): an ASCII LTR
// string of at most this length with no line breaks or sentence terminators
// always forms a single chunk [0, len(text)) at bidi level 0.
const maxInlineASCIIChunkBytes = 4 * 1024

// asciiChunkSpecialMask marks every ASCII byte that can terminate a line or
// start a sentence-terminator cluster in chunk.AppendChunks: '\n', '\v', '\f',
// '\r', '!', '.', '?'. All seven have codepoints < 64.
const asciiChunkSpecialMask uint64 = (1 << '\n') | (1 << '\v') | (1 << '\f') | (1 << '\r') | (1 << '!') | (1 << '.') | (1 << '?')

func loadLE64(s string, i int) uint64 {
	b := s[i:]
	_ = b[7]
	return uint64(b[0]) | uint64(b[1])<<8 | uint64(b[2])<<16 | uint64(b[3])<<24 |
		uint64(b[4])<<32 | uint64(b[5])<<40 | uint64(b[6])<<48 | uint64(b[7])<<56
}

func isASCIIString(s string) bool {
	i := 0
	for len(s)-i >= 16 {
		w0 := loadLE64(s, i)
		w1 := loadLE64(s, i+8)
		if (w0|w1)&0x8080808080808080 != 0 {
			return false
		}
		i += 16
	}
	if len(s)-i >= 8 {
		if loadLE64(s, i)&0x8080808080808080 != 0 {
			return false
		}
		i += 8
	}
	for ; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

// isSingleASCIIPlainChunk reports whether text is guaranteed to produce the
// single chunk {0, len(text), 0} under chunk.AppendChunks(nil, text, 0).
func isSingleASCIIPlainChunk(text string) bool {
	if len(text) > maxInlineASCIIChunkBytes {
		return false
	}
	i := 0
	for len(text)-i >= 8 {
		w := loadLE64(text, i)
		if (w & 0x8080808080808080) != 0 {
			return false
		}
		x1 := w ^ 0x2121212121212121 // '!'
		x2 := w ^ 0x2E2E2E2E2E2E2E2E // '.'
		x3 := w ^ 0x3F3F3F3F3F3F3F3F // '?'
		if (((x1-0x0101010101010101)&^x1)|
			((x2-0x0101010101010101)&^x2)|
			((x3-0x0101010101010101)&^x3))&0x8080808080808080 != 0 {
			return false
		}
		if ((w - 0x2020202020202020) &^ w & 0x8080808080808080) != 0 {
			end := i + 8
			for j := i; j < end; j++ {
				b := text[j]
				if b < 64 && asciiChunkSpecialMask&(1<<b) != 0 {
					return false
				}
			}
		}
		i += 8
	}
	for ; i < len(text); i++ {
		b := text[i]
		if b >= 0x80 || (b < 64 && asciiChunkSpecialMask&(1<<b) != 0) {
			return false
		}
	}
	return true
}

// singleChunk returns the sole chunk for text without consulting
// chunkPlanCache whenever text is guaranteed to form a single chunk (vertical
// faces, or short plain-ASCII LTR text).
func (g *GoTextFaceSource) singleChunk(text string, face *GoTextFace) (chunk.Chunk, bool) {
	if face.diDirection().IsVertical() {
		return chunk.Chunk{Start: 0, End: textutil.FirstLineLen(text)}, true
	}
	if face.Direction == DirectionLeftToRight && isSingleASCIIPlainChunk(text) {
		return chunk.Chunk{Start: 0, End: len(text)}, true
	}
	return chunk.Chunk{}, false
}

// chunkPlanKey keys the memo so a Source shared by faces of different
// paragraph direction can't return one face's chunk plan to the other.
type chunkPlanKey struct {
	text  string
	level bidi.Level
}

// chunks returns the chunk plan for text under face. Vertical faces
// fall back to a single chunk covering only the first line, since the
// chunker only handles horizontal text (LTR or RTL base). The result
// is memoized so repeated calls within a frame don't re-walk the
// input.
func (g *GoTextFaceSource) chunks(text string, face *GoTextFace) []chunk.Chunk {
	if face.diDirection().IsVertical() {
		n := textutil.FirstLineLen(text)
		return []chunk.Chunk{{Start: 0, End: n}}
	}

	var paragraphLevel bidi.Level
	if face.Direction == DirectionRightToLeft {
		paragraphLevel = 1
	}
	key := chunkPlanKey{text: text, level: paragraphLevel}
	return g.chunkPlanCache.getOrCreate(key, func() ([]chunk.Chunk, bool) {
		return chunk.AppendChunks(nil, text, paragraphLevel), true
	})
}

func (g *GoTextFaceSource) bitmapSizes() []font.BitmapSize {
	g.bitmapSizesOnce.Do(func() {
		if g.sbix != nil {
			g.bitmapSizesResult = g.sbix.sizes
			return
		}
		g.bitmapSizesResult = g.f.BitmapSizes()
	})
	return g.bitmapSizesResult
}

func decodeBitmapGlyph(data font.GlyphBitmap) image.Image {
	switch data.Format {
	case font.BlackAndWhite:
		img := image.NewAlpha(image.Rect(0, 0, data.Width, data.Height))
		for j := range data.Height {
			for i := range data.Width {
				idx := j*data.Width + i
				if data.Data[idx/8]&(1<<(7-idx%8)) != 0 {
					img.Pix[j*img.Stride+i] = 0xff
				}
			}
		}
		return img
	case font.BlackAndWhiteByteAligned:
		img := image.NewAlpha(image.Rect(0, 0, data.Width, data.Height))
		rowBytes := (data.Width + 7) / 8
		for j := range data.Height {
			for i := range data.Width {
				byteIdx := j*rowBytes + i/8
				if data.Data[byteIdx]&(1<<(7-i%8)) != 0 {
					img.Pix[j*img.Stride+i] = 0xff
				}
			}
		}
		return img
	case font.PNG:
		img, err := png.Decode(bytes.NewReader(data.Data))
		if err != nil {
			return nil
		}
		return img
	case font.JPG:
		img, err := jpeg.Decode(bytes.NewReader(data.Data))
		if err != nil {
			return nil
		}
		return img
	case font.TIFF:
		img, err := tiff.Decode(bytes.NewReader(data.Data))
		if err != nil {
			return nil
		}
		return img
	}
	return nil
}

type singleFontmap struct {
	face *font.Face
}

func (s *singleFontmap) ResolveFace(r rune) *font.Face {
	return s.face
}
