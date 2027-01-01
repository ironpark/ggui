package paragraph

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"slices"
	"sync"

	"github.com/ironpark/ggui/internal/fontsys"
	"github.com/ironpark/ggui/internal/grapheme"
	"github.com/ironpark/ggui/internal/textlayout"
	"github.com/ironpark/ggui/internal/third_party/typesetting/di"
	"github.com/ironpark/ggui/internal/third_party/typesetting/font"
	"github.com/ironpark/ggui/internal/third_party/typesetting/font/opentype"
	"github.com/ironpark/ggui/internal/third_party/typesetting/language"
	"github.com/ironpark/ggui/internal/third_party/typesetting/render"
	"github.com/ironpark/ggui/internal/third_party/typesetting/shaping"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"

	"github.com/ironpark/ggui/internal/third_party/text"
)

type cachedRenderFace struct {
	face   *font.Face
	wght   float32
	hasVar bool
	glyphs map[font.GID]font.GlyphData
}

const maxCachedGlyphsPerFace = 2048

func (cf *cachedRenderFace) glyphData(gid font.GID) font.GlyphData {
	if cf.glyphs == nil {
		cf.glyphs = make(map[font.GID]font.GlyphData, 128)
	}
	if d, ok := cf.glyphs[gid]; ok {
		return d
	}
	d := cf.face.GlyphData(gid)
	if len(cf.glyphs) >= maxCachedGlyphsPerFace {
		clear(cf.glyphs)
	}
	cf.glyphs[gid] = d
	return d
}

type renderScratch struct {
	seg     shaping.Segmenter
	shaper  shaping.HarfbuzzShaper
	wrap    shaping.LineWrapper
	pen     render.Renderer
	filler  vector.Rasterizer
	uniform image.Uniform

	runes map[rune]*font.Face
	faces map[*font.Font]*cachedRenderFace

	chain      []*font.Face
	shaped     []shaping.Line
	texts      [][]rune
	outs       []shaping.Output
	runsBuf    []shaping.Output
	runeBuf    []rune
	glyphsBuf  []shaping.Glyph
	glyphsUsed int
}

const (
	maxRenderCachedFaces  = 64
	maxRenderScratchRuns  = 4096
	maxRenderScratchGlyph = 16384
)

func newRenderScratch() *renderScratch {
	return &renderScratch{
		runes: make(map[rune]*font.Face, 64),
		faces: make(map[*font.Font]*cachedRenderFace, 8),
	}
}

var renderPool = sync.Pool{New: func() any { return newRenderScratch() }}

func (sc *renderScratch) reset() {
	clear(sc.runes)
	clear(sc.chain)
	sc.chain = sc.chain[:0]
	clear(sc.shaped)
	sc.shaped = sc.shaped[:0]
	clear(sc.texts)
	sc.texts = sc.texts[:0]
	clear(sc.outs)
	sc.outs = sc.outs[:0]
	clear(sc.runsBuf)
	if cap(sc.runsBuf) > maxRenderScratchRuns {
		sc.runsBuf = nil
	} else {
		sc.runsBuf = sc.runsBuf[:0]
	}
	if cap(sc.runeBuf) > maxRenderScratchGlyph {
		sc.runeBuf = nil
	} else {
		sc.runeBuf = sc.runeBuf[:0]
	}
	if cap(sc.glyphsBuf) > maxRenderScratchGlyph {
		sc.glyphsBuf = nil
	} else {
		sc.glyphsBuf = sc.glyphsBuf[:0]
	}
	sc.glyphsUsed = 0
	sc.pen.Color = nil
	sc.uniform.C = nil
	if sz := sc.filler.Size(); sz.X*sz.Y > 256*1024 {
		sc.filler = vector.Rasterizer{}
	}
	if len(sc.faces) > maxRenderCachedFaces {
		clear(sc.faces)
	}
}

// Render draws s in st and col on the CPU, with no GPU, window or App,
// into an image just large enough to hold it. Lines break at hard breaks
// and, when maxWidth is positive, wrap to maxWidth as Text wraps them. A
// pixel of the image is a pixel of st.Size.
//
// Glyphs come from st.Font and its fallbacks, as Text draws them, and emoji
// from the emoji font, in color. Text is shaped with go-text and drawn with
// go-text/render; emoji are drawn as Text draws them, from sbix, CBDT,
// COLRv0 or SVG glyphs, rasterized on the CPU.
func Render(s string, st Style, col color.Color, maxWidth float64) *image.RGBA {
	sc := renderPool.Get().(*renderScratch)
	defer func() {
		sc.reset()
		renderPool.Put(sc)
	}()

	var r textRenderer
	r.init(sc, st, fontsys.MayHoldEmoji(s))
	lines := textlayout.Wrap(s, r.face, max(maxWidth, 0))
	sc.shaped = slices.Grow(sc.shaped[:0], len(lines))[:len(lines)]
	sc.texts = slices.Grow(sc.texts[:0], len(lines))[:len(lines)]
	sc.runsBuf = sc.runsBuf[:0]
	sc.glyphsUsed = 0
	if len(s) > 0 && cap(sc.glyphsBuf) < len(s) {
		sc.glyphsBuf = make([]shaping.Glyph, 0, len(s))
	}

	width := 0.0
	for i, line := range lines {
		sc.shaped[i], sc.texts[i] = r.shapeLine(line)
		w := 0.0
		for _, run := range sc.shaped[i] {
			w += float64(run.Advance) / 64
			if slant := r.slant(run.Face); slant != 0 {
				// The top of its last glyph leans past where the run ends.
				width = max(width, w+float64(slant)*st.Size)
			}
		}
		width = max(width, w)
	}
	m := r.face.Metrics()
	lh := st.LineHeight * st.Size
	height := m.HAscent + float64(max(len(lines)-1, 0))*lh + m.HDescent
	img := image.NewRGBA(image.Rect(0, 0, int(math.Ceil(width)), int(math.Ceil(height))))
	pen := &sc.pen
	pen.PixScale = 1
	pen.Color = col
	sc.uniform.C = col
	for i, line := range sc.shaped {
		x, y := 0, int(math.Round(m.HAscent+float64(i)*lh))
		for _, run := range line {
			if r.emoji != nil && run.Face == r.emoji {
				x = r.drawEmoji(img, string(sc.texts[i][run.Runes.Offset:run.Runes.Offset+run.Runes.Count]), x, y)
				continue
			}
			fontSize := float32(run.Size) / 64
			if nextX, ok := sc.drawOutlineRun(run, fontSize, r.slant(run.Face), img, x, y); ok {
				x = nextX
				continue
			}
			pen.FontSize = fontSize
			x = pen.DrawShapedRunAt(run, img, x, y)
		}
	}
	sc.chain = r.chain
	return img
}

const (
	maxRenderLinesDim    = 16384
	maxRenderLinesPixels = 16 * 1024 * 1024 // 64 MiB RGBA cap
)

// RenderLines draws pre-laid-out lines in st and col on the CPU into a w×h
// premultiplied RGBA image. Each line i starts horizontally at xs[i] and its
// top is at ys[i] in pixels; baselines sit HAscent below ys[i], matching
// go-text's text.Draw. Returns nil when w <= 0, h <= 0, dimensions exceed
// bounds, or lines is empty.
func RenderLines(lines []string, xs, ys []float64, st Style, col color.Color, w, h int) *image.RGBA {
	if w <= 0 || h <= 0 || w > maxRenderLinesDim || h > maxRenderLinesDim || w > maxRenderLinesPixels/h ||
		len(lines) == 0 || len(xs) < len(lines) || len(ys) < len(lines) || col == nil {
		return nil
	}
	sc := renderPool.Get().(*renderScratch)
	defer func() {
		sc.reset()
		renderPool.Put(sc)
	}()

	mayEmoji := false
	totalLen := 0
	for _, line := range lines {
		totalLen += len(line)
		if !mayEmoji && fontsys.MayHoldEmoji(line) {
			mayEmoji = true
		}
	}
	var r textRenderer
	r.init(sc, st, mayEmoji)
	sc.runsBuf = sc.runsBuf[:0]
	sc.glyphsUsed = 0
	prealloc := min(totalLen, maxRenderScratchGlyph)
	if prealloc > 0 && cap(sc.glyphsBuf) < prealloc {
		sc.glyphsBuf = make([]shaping.Glyph, 0, prealloc)
	}

	m := r.face.Metrics()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	pen := &sc.pen
	pen.PixScale = 1
	pen.Color = col
	sc.uniform.C = col
	for i, line := range lines {
		if line == "" {
			continue
		}
		shaped, runes := r.shapeLine(line)
		x, y := int(math.Round(xs[i])), int(math.Round(ys[i]+m.HAscent))
		for _, run := range shaped {
			if r.emoji != nil && run.Face == r.emoji {
				x = r.drawEmoji(img, string(runes[run.Runes.Offset:run.Runes.Offset+run.Runes.Count]), x, y)
				continue
			}
			fontSize := float32(run.Size) / 64
			if nextX, ok := sc.drawOutlineRun(run, fontSize, r.slant(run.Face), img, x, y); ok {
				x = nextX
				continue
			}
			pen.FontSize = fontSize
			x = pen.DrawShapedRunAt(run, img, x, y)
		}
	}
	sc.chain = r.chain
	return img
}

// drawOutlineRun rasterizes an outline-only shaped run using cached GlyphData
// and sc's reusable vector.Rasterizer, matching render.Renderer.DrawShapedRunAt.
// slant leans it about the baseline, as text.GoTextFace.Slant does.
// It returns (0, false) if any glyph requires bitmap/SVG rendering so the caller
// can fall back to render.Renderer.DrawShapedRunAt.
func (sc *renderScratch) drawOutlineRun(run shaping.Output, fontSize, slant float32, img *image.RGBA, startX, startY int) (int, bool) {
	cf := sc.faces[run.Face.Font]
	if cf == nil || cf.face != run.Face {
		return 0, false
	}
	b := img.Bounds()
	scale := fontSize / float32(run.Face.Upem())

	// Pass 1: verify outline-only and compute a tight pixel bounding box for
	// the run so vector.Rasterizer only clears and composites the run's band
	// rather than the entire paragraph image.
	x, y := float32(startX), float32(startY)
	var minX, minY, maxX, maxY float32
	hasOutline := false
	for i := range run.Glyphs {
		g := &run.Glyphs[i]
		data := cf.glyphData(g.GlyphID)
		switch format := data.(type) {
		case font.GlyphOutline:
			xPos := x + float32(float64(g.XOffset)/64)
			yPos := y - float32(float64(g.YOffset)/64)
			for _, s := range format.Segments {
				var n int
				switch s.Op {
				case opentype.SegmentOpMoveTo, opentype.SegmentOpLineTo:
					n = 1
				case opentype.SegmentOpQuadTo:
					n = 2
				case opentype.SegmentOpCubeTo:
					n = 3
				}
				for k := range n {
					px := (s.Args[k].X+slant*s.Args[k].Y)*scale + xPos
					py := -s.Args[k].Y*scale + yPos
					if !hasOutline {
						minX, maxX, minY, maxY = px, px, py, py
						hasOutline = true
					} else {
						if px < minX {
							minX = px
						}
						if px > maxX {
							maxX = px
						}
						if py < minY {
							minY = py
						}
						if py > maxY {
							maxY = py
						}
					}
				}
			}
		case nil:
		default:
			return 0, false
		}
		x += float32(float64(g.Advance) / 64)
	}
	endX := int(math.Ceil(float64(x)))
	if !hasOutline {
		return endX, true
	}
	sub := image.Rect(
		int(math.Floor(float64(minX)))-1,
		int(math.Floor(float64(minY)))-1,
		int(math.Ceil(float64(maxX)))+1,
		int(math.Ceil(float64(maxY)))+1,
	).Intersect(b)
	if sub.Empty() {
		return endX, true
	}

	// Pass 2: rasterize into sub and composite only sub onto img.
	f := &sc.filler
	f.Reset(sub.Dx(), sub.Dy())
	ox, oy := float32(sub.Min.X), float32(sub.Min.Y)
	x, y = float32(startX), float32(startY)
	for i := range run.Glyphs {
		g := &run.Glyphs[i]
		if format, ok := cf.glyphData(g.GlyphID).(font.GlyphOutline); ok {
			xPos := x + float32(float64(g.XOffset)/64) - ox
			yPos := y - float32(float64(g.YOffset)/64) - oy
			open := false
			for _, s := range format.Segments {
				switch s.Op {
				case opentype.SegmentOpMoveTo:
					if open {
						f.ClosePath()
					}
					f.MoveTo((s.Args[0].X+slant*s.Args[0].Y)*scale+xPos, -s.Args[0].Y*scale+yPos)
					open = true
				case opentype.SegmentOpLineTo:
					f.LineTo((s.Args[0].X+slant*s.Args[0].Y)*scale+xPos, -s.Args[0].Y*scale+yPos)
				case opentype.SegmentOpQuadTo:
					f.QuadTo((s.Args[0].X+slant*s.Args[0].Y)*scale+xPos, -s.Args[0].Y*scale+yPos,
						(s.Args[1].X+slant*s.Args[1].Y)*scale+xPos, -s.Args[1].Y*scale+yPos)
				case opentype.SegmentOpCubeTo:
					f.CubeTo((s.Args[0].X+slant*s.Args[0].Y)*scale+xPos, -s.Args[0].Y*scale+yPos,
						(s.Args[1].X+slant*s.Args[1].Y)*scale+xPos, -s.Args[1].Y*scale+yPos,
						(s.Args[2].X+slant*s.Args[2].Y)*scale+xPos, -s.Args[2].Y*scale+yPos)
				}
			}
			if open {
				f.ClosePath()
			}
		}
		x += float32(float64(g.Advance) / 64)
	}
	f.Draw(img, sub, &sc.uniform, image.Point{})
	return endX, true
}

// drawEmoji draws emoji s with its baseline at y from x as Text draws
// them, and returns the x after them.
func (r *textRenderer) drawEmoji(img *image.RGBA, s string, x, y int) int {
	top := y - int(math.Round(r.emojiFace.Metrics().HAscent))
	for _, g := range text.AppendLazyGlyphs(nil, s, r.emojiFace, nil) {
		if px := g.Pixels(); px != nil {
			draw.Draw(img, g.ImageBounds.Add(image.Pt(x, top)), px, px.Bounds().Min, draw.Over)
		}
	}
	return x + int(math.Ceil(text.AdvanceAt(s, len(s), r.emojiFace)))
}

// track adds spacing after every cluster of out that advances, as a
// GoTextFace with a LetterSpacing does.
func track(out *shaping.Output, spacing fixed.Int26_6) {
	if spacing == 0 {
		return
	}
	var cluster fixed.Int26_6
	for i := range out.Glyphs {
		g := &out.Glyphs[i]
		cluster += g.Advance
		if i+1 < len(out.Glyphs) && out.Glyphs[i+1].TextIndex() == g.TextIndex() {
			continue
		}
		if cluster != 0 {
			g.Advance += spacing
			//lint:ignore SA1019 the shaper keeps the old field level with Advance
			g.XAdvance += spacing //nolint:staticcheck:SA1019 // the shaper keeps the old field level with Advance
		}
		cluster = 0
	}
	out.RecomputeAdvance()
}

// textRenderer shapes text in a style with go-text's own faces: a Face is
// not safe for concurrent use, so each Render borrows its own renderScratch
// from renderPool.
type textRenderer struct {
	style     Style
	face      text.Face       // the style's face, as Text has it, for wrapping and metrics
	picker    *fontsys.Picker // the font and its fallbacks, at the style's weight
	chain     []*font.Face    // the picker's fonts' faces, in its order
	emoji     *font.Face      // the emoji font, nil without one
	emojiFace text.Face       // the emoji font as Text draws it, fitted to the line box
	esize     float64         // the size emoji are shaped at
	scratch   *renderScratch
}

func newTextRenderer(st Style, mayEmoji bool) *textRenderer {
	r := &textRenderer{}
	r.init(newRenderScratch(), st, mayEmoji)
	return r
}

func (r *textRenderer) init(sc *renderScratch, st Style, mayEmoji bool) {
	r.scratch = sc
	r.style = st
	r.face = st.Face(1)
	r.picker = st.Font.Picker(st.Weight)
	r.chain = sc.chain[:0]
	r.emoji = nil
	r.emojiFace = nil
	r.esize = 0
	if mayEmoji {
		if ef, ok := r.face.(*fontsys.EmojiFace); ok {
			if e, ok := ef.ColorFace().(*text.GoTextFace); ok && e != nil {
				r.emoji = sc.ownFace(e.Source, 0, false)
				r.emojiFace, r.esize = e, e.Size
			}
		}
	}
}

var wghtAxis = opentype.MustNewTag("wght")

// ownFace returns a Face of its own for src from sc's cache, setting wght on
// its weight axis when axis is set and resetting variations when they change.
func (sc *renderScratch) ownFace(src *text.GoTextFaceSource, wght float32, axis bool) *font.Face {
	raw := src.UnsafeInternal().(*font.Face).Font
	if cf, ok := sc.faces[raw]; ok {
		if cf.hasVar != axis || (axis && cf.wght != wght) {
			if axis {
				cf.face.SetVariations([]font.Variation{{Tag: wghtAxis, Value: wght}})
			} else {
				cf.face.SetVariations(nil)
			}
			cf.hasVar, cf.wght = axis, wght
			clear(cf.glyphs)
		}
		return cf.face
	}
	face := font.NewFace(raw)
	if axis {
		face.SetVariations([]font.Variation{{Tag: wghtAxis, Value: wght}})
	}
	sc.faces[raw] = &cachedRenderFace{face: face, wght: wght, hasVar: axis}
	return face
}

// faceAt returns the font.Face for picker index i, materializing it lazily
// only when first needed so unused fallback fonts are never loaded or wrapped.
func (r *textRenderer) faceAt(i int) *font.Face {
	if i >= len(r.chain) {
		n := max(r.picker.Len(), i+1)
		if cap(r.chain) >= n {
			oldLen := len(r.chain)
			r.chain = r.chain[:n]
			clear(r.chain[oldLen:])
		} else {
			grown := make([]*font.Face, n)
			copy(grown, r.chain)
			r.chain = grown
		}
	}
	if f := r.chain[i]; f != nil {
		return f
	}
	cf := r.picker.Font(i)
	var wght float32
	if cf.Axis {
		wght = cf.Font.AxisWeight(r.style.Weight)
	}
	f := r.scratch.ownFace(cf.Font.Source(), wght, cf.Axis)
	r.chain[i] = f
	return f
}

// slant is how far the outlines of face lean, as fontsys.Font.Face leans
// them in the same chain.
func (r *textRenderer) slant(face *font.Face) float32 {
	for i, f := range r.chain {
		if f == face && f != nil {
			slant := r.picker.Slant(i)
			if slant != 0 && r.picker.Font(i).Font.Source().Metadata().Style == text.StyleItalic {
				return 0
			}
			return float32(slant)
		}
	}
	return 0
}

// ResolveFace implements shaping.Fontmap: the face of the font the picker
// finds for r, else the font's own.
func (r *textRenderer) ResolveFace(c rune) *font.Face {
	if f, ok := r.scratch.runes[c]; ok {
		return f
	}
	var face *font.Face
	if i, ok := r.picker.Pick(c); ok {
		face = r.faceAt(i)
	} else {
		face = r.faceAt(0)
	}
	r.scratch.runes[c] = face
	return face
}

func (r *textRenderer) shapeRun(in shaping.Input, spacing fixed.Int26_6) shaping.Output {
	sc := r.scratch
	var dst []shaping.Glyph
	if sc.glyphsUsed < cap(sc.glyphsBuf) {
		dst = sc.glyphsBuf[sc.glyphsUsed:sc.glyphsUsed:cap(sc.glyphsBuf)]
	}
	out := sc.shaper.ShapeInto(in, dst)
	if n := len(out.Glyphs); n > 0 {
		if sc.glyphsUsed+n <= cap(sc.glyphsBuf) && &out.Glyphs[0] == &sc.glyphsBuf[:cap(sc.glyphsBuf)][sc.glyphsUsed] {
			sc.glyphsUsed += n
			sc.glyphsBuf = sc.glyphsBuf[:sc.glyphsUsed]
		} else if sc.glyphsUsed == 0 && cap(out.Glyphs) > cap(sc.glyphsBuf) {
			sc.glyphsBuf = out.Glyphs
			sc.glyphsUsed = n
		}
	}
	track(&out, spacing)
	return out
}

var noLigatureFeatures = []shaping.FontFeature{
	{Tag: opentype.MustNewTag("liga"), Value: 0},
	{Tag: opentype.MustNewTag("clig"), Value: 0},
}

// shapeLine shapes line into runs in visual order, with the runes their
// offsets index: each emoji grapheme in the emoji font, the rest split by
// direction, script and the face that has each rune.
func (r *textRenderer) shapeLine(line string) (shaping.Line, []rune) {
	sc := r.scratch
	var runes []rune
	var retRunes []rune
	if r.emoji == nil {
		sc.runeBuf = sc.runeBuf[:0]
		for _, c := range line {
			sc.runeBuf = append(sc.runeBuf, c)
		}
		runes = sc.runeBuf
	} else {
		runes = []rune(line)
		retRunes = runes
	}
	sc.outs = sc.outs[:0]
	size := fixed.Int26_6(math.Round(r.style.Size * 64))
	spacing := fixed.Int26_6(math.Round(r.style.Tracking * r.style.Size * 64))
	var features []shaping.FontFeature
	if spacing != 0 {
		features = noLigatureFeatures
	}
	if r.emoji == nil {
		if len(runes) == 0 {
			return nil, retRunes
		}
		in := shaping.Input{Text: runes, RunStart: 0, RunEnd: len(runes), Direction: di.DirectionLTR, Size: size, FontFeatures: features}
		for _, part := range sc.seg.Split(in, r) {
			sc.outs = append(sc.outs, r.shapeRun(part, spacing))
		}
	} else {
		runeAt := make([]int, len(line)+1) // the index in runes of each byte offset that starts a rune
		n := 0
		for i := range line {
			runeAt[i] = n
			n++
		}
		runeAt[len(line)] = n
		pick := func(g string) bool { return fontsys.IsEmojiCluster(g) }
		grapheme.Runs(line, pick, func(start, end int, emoji bool) bool {
			in := shaping.Input{Text: runes, RunStart: runeAt[start], RunEnd: runeAt[end], Direction: di.DirectionLTR, Size: size}
			if emoji {
				in.Face, in.Size, in.Script = r.emoji, fixed.Int26_6(math.Round(r.esize*64)), language.Common
				sc.outs = append(sc.outs, r.shapeRun(in, spacing))
				return true
			}
			in.FontFeatures = features
			for _, part := range sc.seg.Split(in, r) {
				sc.outs = append(sc.outs, r.shapeRun(part, spacing))
			}
			return true
		})
	}
	if len(sc.outs) == 0 {
		return nil, retRunes
	}
	sc.wrap.Prepare(shaping.WrapConfig{Direction: di.DirectionLTR}, runes, shaping.NewSliceIterator(sc.outs))
	wrapped, _ := sc.wrap.WrapNextLine(math.MaxInt32)
	start := len(sc.runsBuf)
	sc.runsBuf = append(sc.runsBuf, wrapped.Line...)
	visual := sc.runsBuf[start:len(sc.runsBuf):len(sc.runsBuf)]
	if len(visual) > 1 {
		slices.SortStableFunc(visual, func(a, b shaping.Output) int { return int(a.VisualIndex - b.VisualIndex) })
	}
	return visual, retRunes
}
