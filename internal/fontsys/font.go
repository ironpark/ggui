// Package fontsys is ggui's font engine: fonts loaded from bytes and files,
// the faces they make at a size and weight and the fallback chains those
// faces draw through, the system's fonts and the fallbacks found among
// them, and the color emoji face that stands beside a chain.
//
// What a world chose, its default, monospaced and emoji fonts, is ggui's:
// a face is asked for here with the emoji choice already resolved.
package fontsys

import (
	"bytes"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/ironpark/ggui/internal/third_party/text"
	"github.com/ironpark/ggui/internal/xutil"
	"golang.org/x/image/font/gofont/goregular"
)

// Weight is a CSS font weight, from 100 (thin) to 900 (black). Zero asks
// for nothing.
type Weight int

// weightRegular is the weight between the lighter and the heavier, which
// decides which way a tie between two faces goes; see ForWeight.
const weightRegular Weight = 400

type weightFace struct {
	weight Weight
	font   *Font
}

// Font is a loaded TrueType or OpenType face, usable at any size, with the
// faces of other weights and the fallbacks it draws through.
type Font struct {
	src      *text.GoTextFaceSource
	load     func() *text.GoTextFaceSource // parses src on first use, for the built-in fonts and those of files
	loadOnce sync.Once
	// light, for a font read from a file, is its metrics, metadata,
	// variation axes and coverage, read without its glyphs: what a
	// fallback chain asks of a font before text needs one of its glyphs.
	// Until then its glyphs stay unread; see chainFace.
	light            *text.GoTextFaceSource
	lightLoad        func() *text.GoTextFaceSource // reads light on first use, for a font of the system's index
	lightOnce        sync.Once
	loaded           atomic.Bool // source has parsed src
	axisOnce         sync.Once   // caches the weight variation axis range from Meta()
	axisLo           float32
	axisHi           float32
	hasAxis          bool
	weight           Weight       // what src draws, from its metadata (immutable after creation)
	weights          []weightFace // the faces WithWeight added; guarded by mu
	alias            func() *Font // draws in the font this returns, as ggui's default mono font does
	fallbacks        []*Font      // guarded by mu
	hasAliasFallback bool         // guarded by mu; true when fallbacks holds an Alias
	noFallback       atomic.Bool
	// italic says f is an italic: see SetItalic.
	italic atomic.Bool
	chains atomic.Pointer[chainCache] // lock-free cache of resolved chains per (weight, configGen)

	// mu guards the cache, which probes on goroutines of their own fill
	// at once from a font they share.
	mu         sync.RWMutex
	used       bool // a face has been made, so something may have measured with f
	generation uint64
	configGen  uint64
	// faces and oldFaces are the faces asked for lately, in two
	// generations: once faces holds faceCacheMin and a frame has passed
	// since it began, it becomes oldFaces, and a face asked for again
	// from there moves back. A size animated frame by frame so keeps the
	// faces of the last frames, not one for every size it passed through,
	// while every face a frame draws stays however many there are.
	faces, oldFaces map[faceKey]text.Face
	facesTick       int64 // the text tick when faces began
}

// faceCacheMin is how many faces a Font keeps in its current generation
// before a new frame may turn it over.
const faceCacheMin = 32

// faceCacheMax is how many faces a generation holds before it turns
// over within a frame: a bound for a caller that never advances the
// text tick.
const faceCacheMax = 1024

// faceKey is what a face depends on beside the Font: its size and weight,
// the space it adds after each letter, and the emoji font the world
// measuring with it chose.
type faceKey struct {
	size    float64
	weight  Weight
	spacing float64
	emoji   *EmojiChoice
	slant   float64
}

// generation counts the changes to fonts something has measured with. It
// is shared by probes on goroutines of their own, so it is atomic.
var generation atomic.Uint64

// configGen counts every font configuration mutation (weights, fallbacks,
// noFallback) so cached fallback chains invalidate immediately without
// invalidating layout measurements of other probes' unused fonts.
var configGen atomic.Uint64

// Generation changes whenever a Font that something measured with
// changes, so a measurement made with it may no longer hold.
func Generation() uint64 { return generation.Load() }

// ConfigGen changes on every font configuration mutation (weights, fallbacks,
// noFallback) so face and shaping caches invalidate even when a nested fallback
// font had not yet been measured directly.
func ConfigGen() uint64 { return configGen.Load() }

// newFont is the font src draws.
func newFont(src *text.GoTextFaceSource) *Font {
	return &Font{src: src, weight: Weight(src.Metadata().Weight)}
}

// Load parses TTF or OTF bytes.
func Load(data []byte) (*Font, error) {
	src, err := text.NewGoTextFaceSource(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	return newFont(src), nil
}

// LoadCollection parses a TTC or OTC collection into one Font per face.
func LoadCollection(data []byte) ([]*Font, error) {
	srcs, err := text.NewGoTextFaceSourcesFromCollection(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	fonts := make([]*Font, len(srcs))
	for i, src := range srcs {
		fonts[i] = newFont(src)
	}
	return fonts, nil
}

// LoadFile loads the font file at path: a TTF or OTF, or the first face of
// a TTC or OTC collection, read as it draws; see openFontFile.
func LoadFile(path string) (*Font, error) {
	return LoadFileIndex(path, 0)
}

// LoadFileIndex loads face index of the font file at path (0 for TTF/OTF or
// the first face of a TTC/OTC collection), lazily parsed on first draw without
// loading sibling faces in the collection.
func LoadFileIndex(path string, index int) (*Font, error) {
	r, size, err := openFontFile(path)
	if err != nil {
		return nil, err
	}
	return fileFont(r, size, index)
}

// lazy is a font of weight w parsed from data the first time it draws.
func lazy(data []byte, w Weight) *Font {
	return &Font{weight: w, load: func() *text.GoTextFaceSource {
		src, err := text.NewGoTextFaceSource(bytes.NewReader(data))
		if err != nil {
			panic(err)
		}
		return src
	}}
}

// Alias is a Font that draws in whichever font to returns when it draws.
func Alias(to func() *Font) *Font { return &Font{alias: to} }

// Builtin is Go Regular, parsed on first use, which covers Latin, Greek
// and Cyrillic: the floor under every default, and what a font of the
// system's index draws as when its file is gone.
var Builtin = sync.OnceValue(func() *Font { return lazy(goregular.TTF, weightRegular) })

// Resolve follows f's aliases to the font it draws in now.
func (f *Font) Resolve() *Font {
	for f != nil && f.alias != nil {
		f = f.alias()
	}
	return f
}

// Source returns the parsed face source, parsing it now for a lazy font.
func (f *Font) Source() *text.GoTextFaceSource {
	f = f.Resolve()
	if f == nil {
		return nil
	}
	if f.load != nil {
		f.loadOnce.Do(func() {
			f.src = f.load()
			f.loaded.Store(true)
		})
	}
	return f.src
}

// Meta is what f's metadata, variation axes and metrics are read from:
// its light source, for a font of a file, which does not parse its glyphs.
func (f *Font) Meta() *text.GoTextFaceSource {
	f = f.Resolve()
	if f == nil {
		return nil
	}
	if l := f.lightSource(); l != nil {
		return l
	}
	return f.Source()
}

// lightSource returns f's light source, reading it now for a font of the
// system's index; nil for a font with none.
func (f *Font) lightSource() *text.GoTextFaceSource {
	if f.lightLoad != nil {
		f.lightOnce.Do(func() { f.light = f.lightLoad() })
	}
	return f.light
}

// WithWeight adds face as f's face for weight w.
func (f *Font) WithWeight(w Weight, face *Font) {
	f = f.Resolve()
	face = face.Resolve()
	if f == nil || face == nil || face == f {
		return
	}
	f.mu.Lock()
	f.weights = append(f.weights, weightFace{weight: w, font: face})
	used := f.changedLocked()
	f.mu.Unlock()
	if used {
		generation.Add(1)
	}
}

// AddFallbacks appends fonts to draw the glyphs f lacks, in order of
// preference. A Font with none set falls back to SystemFonts.
func (f *Font) AddFallbacks(fonts ...*Font) {
	f = f.Resolve()
	if f == nil {
		return
	}
	f.mu.Lock()
	added := false
	for _, fb := range fonts {
		if fb == nil {
			continue
		}
		if fb.alias != nil {
			f.hasAliasFallback = true
		}
		f.fallbacks = append(f.fallbacks, fb)
		added = true
	}
	var used bool
	if added {
		used = f.changedLocked()
	}
	f.mu.Unlock()
	if used {
		generation.Add(1)
	}
}

// SetNoFallback makes f draw only its own glyphs, with no system fonts
// behind it.
func (f *Font) SetNoFallback() {
	f = f.Resolve()
	if f == nil {
		return
	}
	f.mu.Lock()
	f.noFallback.Store(true)
	used := f.changedLocked()
	f.mu.Unlock()
	if used {
		generation.Add(1)
	}
}

// changedLocked drops f's cached faces and resolved chains and reports whether
// anything has measured with f. f.mu must be held. A font configured before
// its first use, as a loaded font nearly always is, has nothing measured with
// it, and a probe setting one up on its own goroutine must not lay out every
// other probe again.
func (f *Font) changedLocked() bool {
	configGen.Add(1)
	f.chains.Store(nil)
	f.faces, f.oldFaces = nil, nil
	return f.used
}

// ForWeight returns the face of f nearest w, and whether it has a weight
// axis to draw w exactly. Between two equally near, the heavier wins above
// regular and the lighter below it, as CSS matches weights. Zero asks for
// no weight and is f itself, drawn regular if it has a weight axis: a
// variable font's default can be any weight, Thin in Noto Sans CJK.
func (f *Font) ForWeight(w Weight) (*Font, bool) {
	f = f.Resolve()
	if f == nil {
		return nil, false
	}
	if w == 0 {
		_, _, axis := f.weightAxis()
		return f, axis
	}
	if lo, hi, ok := f.weightAxis(); ok && float32(w) >= lo && float32(w) <= hi {
		return f, true
	}
	f.mu.RLock()
	best := f.nearestWeightLocked(w)
	f.mu.RUnlock()
	_, _, axis := best.weightAxis()
	return best, axis
}

// forWeightLocked is ForWeight with f.mu already held.
func (f *Font) forWeightLocked(w Weight) (*Font, bool) {
	if w == 0 {
		_, _, axis := f.weightAxis()
		return f, axis
	}
	if lo, hi, ok := f.weightAxis(); ok && float32(w) >= lo && float32(w) <= hi {
		return f, true
	}
	best := f.nearestWeightLocked(w)
	_, _, axis := best.weightAxis()
	return best, axis
}

// nearestWeightLocked returns f or the entry in f.weights nearest w.
// f.mu must be held.
func (f *Font) nearestWeightLocked(w Weight) *Font {
	best := f
	bestWeight := f.weight
	for _, c := range f.weights {
		d, bd := abs(int(c.weight-w)), abs(int(bestWeight-w))
		if d < bd || d == bd && (c.weight > bestWeight) == (w > weightRegular) {
			best = c.font
			bestWeight = c.weight
		}
	}
	return best
}

var wghtTag = text.MustParseTag("wght")

// weightAxis reports the range of f's weight axis, if it is a variable font.
func (f *Font) weightAxis() (lo, hi float32, ok bool) {
	f.axisOnce.Do(func() {
		for _, a := range f.Meta().AppendVariationAxes(nil) {
			if a.Tag == wghtTag {
				f.axisLo, f.axisHi, f.hasAxis = a.Min, a.Max, true
				return
			}
		}
	})
	return f.axisLo, f.axisHi, f.hasAxis
}

// goFace is a face of f's own glyphs at size, set to weight w along a
// weight axis when axis is true.
func (f *Font) goFace(size float64, w Weight, axis bool) *text.GoTextFace {
	g := &text.GoTextFace{Source: f.Source(), Size: size}
	f.setWeight(g, w, axis)
	return g
}

// setWeight sets g to weight w along f's weight axis when axis is true;
// see AxisWeight.
func (f *Font) setWeight(g *text.GoTextFace, w Weight, axis bool) {
	if axis {
		g.SetVariation(wghtTag, f.AxisWeight(w))
	}
}

// AxisWeight is where f draws weight w on its weight axis: w clamped to
// the axis, and regular for zero, which asks for no weight. If f has no
// weight axis, it returns w (or regular for zero) unclamped.
func (f *Font) AxisWeight(w Weight) float32 {
	f = f.Resolve()
	if w == 0 {
		w = weightRegular
	}
	if f == nil {
		return float32(w)
	}
	lo, hi, ok := f.weightAxis()
	if !ok {
		return float32(w)
	}
	return xutil.Clamp(float32(w), lo, hi)
}

// chainFace is goFace as a fallback chain holds it: a font of a file
// stands in as a LazyFace, answering from its light source, until text
// needs one of its glyphs, so a chain of fonts for many scripts reads
// only those of the scripts drawn.
//
// The font leans by slant: see text.GoTextFace.Slant.
func (f *Font) chainFace(size float64, w Weight, axis bool, spacing, slant float64) text.Face {
	if spacing == 0 && slant == 0 {
		return f.ChainFaceWith(size, w, axis, nil)
	}
	return f.ChainFaceWith(size, w, axis, func(g *text.GoTextFace) {
		SetLetterSpacing(g, spacing)
		SetSlant(g, slant)
	})
}

var (
	ligaTag = text.MustParseTag("liga")
	cligTag = text.MustParseTag("clig")
)

// SetLetterSpacing has g add spacing pixels after each letter, and, as CSS
// letter-spacing does, draw no optional ligatures, whose letters could not
// be spaced.
func SetLetterSpacing(g *text.GoTextFace, spacing float64) {
	g.LetterSpacing = spacing
	if spacing != 0 {
		g.SetFeature(ligaTag, 0)
		g.SetFeature(cligTag, 0)
	}
}

// SetSlant leans g by slant, unless its font is an italic by its own
// metadata: one given as a fallback without being said to be one
// (SetItalic) would lean twice. g has its Source by now, so nothing is
// parsed to ask.
func SetSlant(g *text.GoTextFace, slant float64) {
	if slant != 0 && g.Source.Metadata().Style != text.StyleItalic {
		g.Slant = slant
	}
}

// ChainFaceWith is chainFace with set, when not nil, applied to each
// GoTextFace made, the light one and the loaded one alike: to shape right
// to left, say.
func (f *Font) ChainFaceWith(size float64, w Weight, axis bool, set func(*text.GoTextFace)) text.Face {
	f = f.Resolve()
	face := func() text.Face {
		g := f.goFace(size, w, axis)
		if set != nil {
			set(g)
		}
		return g
	}
	if f.lightLoad == nil && f.light == nil || f.loaded.Load() {
		return face()
	}
	light := &text.GoTextFace{Source: f.lightSource(), Size: size}
	f.setWeight(light, w, axis)
	if set != nil {
		set(light)
	}
	return text.NewLazyFace(light, face)
}

func abs(n int) int { return max(n, -n) }

// Face returns f's face at size and weight: its own glyphs, then its
// fallbacks', then, unless it has fallbacks of its own, the system's, and
// beside them the emoji font emoji returns, nil for the system's. emoji is
// asked only for a font that draws emoji at all, and may itself be nil.
// Faces are cached until f or the generation changes, and while they are
// asked for: one no frame has asked for lately goes.
func (f *Font) Face(size float64, weight Weight, emoji func() *EmojiChoice) text.Face {
	f = f.Resolve()
	var choice *EmojiChoice
	if !f.noFallback.Load() && emoji != nil {
		choice = emoji()
	}
	return f.FaceFor(size, weight, choice)
}

// SpacedFace is Face with spacing pixels added after each letter.
func (f *Font) SpacedFace(size float64, weight Weight, spacing float64, emoji func() *EmojiChoice) text.Face {
	f = f.Resolve()
	var choice *EmojiChoice
	if !f.noFallback.Load() && emoji != nil {
		choice = emoji()
	}
	return f.SpacedFaceFor(size, weight, spacing, choice)
}

// FaceFor is Face with the emoji choice already made: emoji is the font's
// beside f's faces, nil for the system's, and ignored for a font that
// draws no emoji.
func (f *Font) FaceFor(size float64, weight Weight, emoji *EmojiChoice) text.Face {
	return f.SpacedFaceFor(size, weight, 0, emoji)
}

// SpacedFaceFor is FaceFor with spacing pixels added after each letter.
func (f *Font) SpacedFaceFor(size float64, weight Weight, spacing float64, emoji *EmojiChoice) text.Face {
	return f.slantedFaceFor(size, weight, spacing, 0, emoji)
}

// ObliqueSlant is how far a font with no italic leans where text beside it
// is italic: a quarter of its height, about 14 degrees, as browsers lean a
// synthetic oblique.
const ObliqueSlant = 0.25

// SetItalic says f is an italic, the face text styled italic is drawn in.
// Its face leans the fonts it falls back to that are not italics
// themselves. It is said, not read from the font, since reading it would
// parse every font of a chain that only stands by. An Alias is not marked:
// the font it stands for is upright text's as well.
func (f *Font) SetItalic() {
	if f != nil && f.alias == nil && !f.italic.Swap(true) {
		f.mu.Lock()
		used := f.changedLocked()
		f.mu.Unlock()
		if used {
			generation.Add(1)
		}
	}
}

// slantedFaceFor is SpacedFaceFor with the fonts of the chain that are not
// italic leaning by slant; see text.GoTextFace.Slant. The face of a font
// said to be an italic (SetItalic) leans the fonts it falls back to by
// ObliqueSlant without being asked, so that text of a script the italic
// lacks is not left upright in the middle of it.
func (f *Font) slantedFaceFor(size float64, weight Weight, spacing, slant float64, emoji *EmojiChoice) text.Face {
	f = f.Resolve()
	gen := generation.Load()
	cgen := configGen.Load()
	f.mu.RLock()
	noFb := f.noFallback.Load()
	key := faceKey{size: size, weight: weight, spacing: spacing, slant: slant}
	if !noFb {
		key.emoji = emoji
	}
	if f.generation == gen && f.configGen == cgen {
		if face, ok := f.faces[key]; ok {
			f.mu.RUnlock()
			return face
		}
	}
	f.mu.RUnlock()

	f.mu.Lock()
	noFb = f.noFallback.Load()
	key = faceKey{size: size, weight: weight, spacing: spacing, slant: slant}
	if !noFb {
		key.emoji = emoji
	}
	gen = generation.Load()
	cgen = configGen.Load()
	if f.generation != gen || f.configGen != cgen {
		f.faces, f.oldFaces = nil, nil
		f.generation = gen
		f.configGen = cgen
	}
	f.used = true
	if face, ok := f.faces[key]; ok {
		f.mu.Unlock()
		return face
	}
	if face, ok := f.oldFaces[key]; ok {
		f.keepFaceLocked(key, face)
		f.mu.Unlock()
		return face
	}
	own, axis := f.forWeightLocked(weight)
	fallbacks := slices.Clone(f.fallbacks)
	sys := f.systemFallbackLocked()
	f.mu.Unlock()

	face := f.buildFace(chainSpec{own: own, axis: axis, sys: sys, noFb: noFb, slant: slant}, fallbacks, size, weight, spacing, key.emoji)

	f.mu.Lock()
	defer f.mu.Unlock()
	if generation.Load() != gen || configGen.Load() != cgen {
		return face
	}
	if existing, ok := f.faces[key]; ok {
		return existing
	}
	f.keepFaceLocked(key, face)
	return face
}

// keepFaceLocked puts face in the current generation, turning the
// generations over first when the current one is full: past
// faceCacheMin with a frame gone by since it began, or past faceCacheMax
// at all. f.mu must be held.
func (f *Font) keepFaceLocked(key faceKey, face text.Face) {
	now := text.Tick()
	if n := len(f.faces); n >= faceCacheMax || n >= faceCacheMin && now != f.facesTick {
		f.faces, f.oldFaces = f.oldFaces, f.faces
		clear(f.faces)
		f.facesTick = now
	}
	if f.faces == nil {
		f.faces = make(map[faceKey]text.Face)
		f.facesTick = now
	}
	f.faces[key] = face
}

// chainSpec is which fonts a face falls back through, resolved under
// f.mu: f's own font for the weight, and whether the system's fonts join.
type chainSpec struct {
	own  *Font
	axis bool
	sys  bool
	noFb bool
	// slant leans the fonts of the chain that are not italic.
	slant float64
}

// buildFace makes f's face at size and weight beside emoji, with spacing
// after each letter, from a snapshot taken under f.mu so fallback fonts
// are never locked while f.mu is held.
func (f *Font) buildFace(spec chainSpec, fallbacks []*Font, size float64, weight Weight, spacing float64, emoji *EmojiChoice) text.Face {
	fonts, multi := f.resolveChain(spec, fallbacks, weight)
	slant := spec.slant
	if slant == 0 && multi && fonts[0].Italic {
		slant = ObliqueSlant
	}
	lean := func(cf ChainFont) float64 {
		if cf.Italic {
			return 0
		}
		return slant
	}
	var face text.Face = fonts[0].Font.chainFace(size, weight, fonts[0].Axis, spacing, lean(fonts[0]))
	if multi {
		extra := 0
		if spec.sys {
			extra = 1
		}
		faces := make([]text.Face, 1, len(fonts)+extra)
		faces[0] = face
		for _, cf := range fonts[1:] {
			faces = append(faces, cf.Font.chainFace(size, weight, cf.Axis, spacing, lean(cf)))
		}
		if spec.sys {
			faces = append(faces, systemFallbackFace(size, weight, spacing, slant, face))
		}
		if m, err := text.NewMultiFace(faces...); err == nil {
			if fallbacks == nil {
				// The fonts of the system that stand in for fallbacks of f's own draw
				// what f lacks and do not size its lines: which of them a machine has
				// would otherwise decide how tall all text is, drawn with them or not.
				m.SetSizingFaces(1)
			}
			face = m
		}
	}
	if !spec.noFb {
		face = WithEmoji(face, size, emoji)
		if ef, ok := face.(*EmojiFace); ok {
			ef.spacing = spacing
		}
	}
	return face
}

// ChainFont is one font of a fallback chain, as ForWeight picks it.
type ChainFont struct {
	Font *Font
	Axis bool // it draws the weight on its weight axis
	// Italic says the font, or the one it is a weight of, is an italic,
	// which a slant leaves alone.
	Italic bool
}

// systemFallbackLocked reports whether f falls back to the system's fonts:
// to SystemFonts, and then to any font that has a glyph they lack.
// f.mu must be held.
func (f *Font) systemFallbackLocked() bool {
	return f.fallbacks == nil && !f.noFallback.Load() && runtime.GOOS != "js"
}

// resolveChain returns the fonts f draws weight w with, in order: own for w,
// then each fallback's for w. multi reports whether f has fallbacks at all,
// its own or the system's, which makes the face a fallback chain even when
// the only one is f itself.
func (f *Font) resolveChain(spec chainSpec, fallbacks []*Font, w Weight) (fonts []ChainFont, multi bool) {
	if fallbacks == nil && !spec.noFb {
		fallbacks = SystemFonts()
	}
	fonts = make([]ChainFont, 1, 1+len(fallbacks))
	fonts[0] = ChainFont{spec.own, spec.axis, f.italic.Load() || spec.own.italic.Load()}
	for _, fb := range fallbacks {
		fb = fb.Resolve()
		if fb == nil || fb == f {
			continue
		}
		fbFont, fbAxis := fb.ForWeight(w)
		if fbFont != nil {
			fonts = append(fonts, ChainFont{fbFont, fbAxis, fb.italic.Load() || fbFont.italic.Load()})
		}
	}
	return fonts, len(fonts) > 1 || spec.sys
}
