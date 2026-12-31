package ggui

import (
	"fmt"
	"image"
	"sync"
	"sync/atomic"

	"github.com/ironpark/ggui/internal/bridge"
	"github.com/ironpark/ggui/internal/fontsys"
	"github.com/ironpark/ggui/internal/paragraph"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/third_party/text"
	"github.com/ironpark/ggui/internal/widgetseal"
)

// Font is a loaded TrueType or OpenType face, usable at any size. Glyphs
// it lacks are drawn from its fallbacks: the ones given with Fallback, or
// else the system fonts SystemFonts finds, so Korean, Japanese and Chinese
// text renders with the built-in Latin font on a machine that has a CJK
// font installed.
type Font struct {
	f      *fontsys.Font // the engine's font; see internal/fontsys
	italic *Font         // drawn for text styled Italic; see WithItalic
}

// wrapFont is the Font that draws f, nil for nil. Each call makes a new
// Font, and styles compare fonts by pointer (see TextStyle.Equal), so
// a font handed out more than once is wrapped once and kept, as
// SystemFonts and the defaults are.
func wrapFont(f *fontsys.Font) *Font {
	if f == nil {
		return nil
	}
	return &Font{f: f}
}

// engine is f's font in the engine, nil for a nil Font.
func (f *Font) engine() *fontsys.Font {
	if f == nil {
		return nil
	}
	return f.f
}

// FontWeight is a CSS font weight, from 100 (thin) to 900 (black). Zero
// asks for nothing, so a TextStyle without one inherits it.
type FontWeight int

const (
	WeightThin       FontWeight = 100
	WeightExtraLight FontWeight = 200
	WeightLight      FontWeight = 300
	WeightRegular    FontWeight = 400
	WeightMedium     FontWeight = 500
	WeightSemibold   FontWeight = 600
	WeightBold       FontWeight = 700
	WeightExtraBold  FontWeight = 800
	WeightBlack      FontWeight = 900
)

// LoadFont parses TTF or OTF bytes.
func LoadFont(data []byte) (*Font, error) {
	f, err := fontsys.Load(data)
	if err != nil {
		return nil, fmt.Errorf("ggui: load font: %w", err)
	}
	return wrapFont(f), nil
}

// LoadFontCollection parses a TTC or OTC collection into one Font per face.
func LoadFontCollection(data []byte) ([]*Font, error) {
	fs, err := fontsys.LoadCollection(data)
	if err != nil {
		return nil, fmt.Errorf("ggui: load font collection: %w", err)
	}
	return wrapFonts(fs), nil
}

func wrapFonts(fs []*fontsys.Font) []*Font {
	fonts := make([]*Font, len(fs))
	for i, f := range fs {
		fonts[i] = wrapFont(f)
	}
	return fonts
}

// LoadFontFile loads the font file at path: a TTF or OTF, or the first
// face of a TTC or OTC collection. The file is read as the font draws,
// not into memory, and stays open: a font's glyphs are parsed once text
// needs them, and a color emoji font's bitmaps read as they are drawn.
func LoadFontFile(path string) (*Font, error) {
	return LoadFontFileIndex(path, 0)
}

// LoadFontFileIndex loads face index from the font file at path (0 for TTF/OTF
// or the first face of a TTC/OTC collection). Only the requested face is
// opened and its outlines are parsed lazily on first draw.
func LoadFontFileIndex(path string, index int) (*Font, error) {
	f, err := fontsys.LoadFileIndex(path, index)
	if err != nil {
		return nil, fmt.Errorf("ggui: load font: %w", err)
	}
	return wrapFont(f), nil
}

// MustFont is LoadFont for embedded data that is known to be valid.
func MustFont(data []byte) *Font {
	f, err := LoadFont(data)
	if err != nil {
		panic(err)
	}
	return f
}

// WithWeight adds face as f's face for weight w: text whose style asks for
// a weight is drawn with the face nearest it, f itself among them. A
// variable font with a weight axis needs none, since it draws every weight
// on the axis.
//
//	inter := ggui.MustFont(interRegular).
//		WithWeight(ggui.WeightMedium, ggui.MustFont(interMedium)).
//		WithWeight(ggui.WeightBold, ggui.MustFont(interBold))
func (f *Font) WithWeight(w FontWeight, face *Font) *Font {
	reactive.CheckUIThread("Font.WithWeight")
	if f != nil {
		f.f.WithWeight(fontsys.Weight(w), face.engine())
	}
	return f
}

// WithItalic sets face as f's italic: text in f styled Italic is drawn
// in it, at the weight the style asks for among face's own. The
// platform's interface fonts, as an App draws in by default, have theirs
// already (see SystemItalicFonts); text styled Italic in a font with none
// is drawn upright.
//
//	inter := ggui.MustFont(interRegular).WithItalic(ggui.MustFont(interItalic))
func (f *Font) WithItalic(face *Font) *Font {
	reactive.CheckUIThread("Font.WithItalic")
	if f == nil {
		return nil
	}
	f.italic = face
	if face != nil && face.italic == nil {
		face.italic = face // its own italic, so that styling it again keeps it
	}
	if face != nil && face.f.Resolve() != f.f.Resolve() {
		// Its fallbacks with no italic lean beside it. A font that is its
		// own italic draws upright text too, which must not lean.
		face.f.SetItalic()
	}
	return f
}

// italicFace is the face f draws text styled Italic in: the one WithItalic
// set, the italic of the platform's interface font f is, or else f.
func (f *Font) italicFace() *Font {
	if f == nil {
		return nil
	}
	if f.italic != nil {
		return f.italic
	}
	if f == defaultMono {
		if m := monoFont(); m != f {
			return m.italicFace()
		}
		return f
	}
	sans, mono := systemUIFonts()
	switch f {
	case sans:
		if i, _ := systemItalicFonts(); i != nil {
			return i
		}
	case mono:
		if _, i := systemItalicFonts(); i != nil {
			return i
		}
	}
	return f
}

// Fallback appends fonts to draw the glyphs f lacks, in order of
// preference. A Font with none set falls back to SystemFonts.
func (f *Font) Fallback(fonts ...*Font) *Font {
	reactive.CheckUIThread("Font.Fallback")
	if f == nil {
		return nil
	}
	fs := make([]*fontsys.Font, 0, len(fonts))
	for _, fb := range fonts {
		if e := fb.engine(); e != nil {
			fs = append(fs, e)
		}
	}
	if len(fs) == 0 {
		return f
	}
	f.f.AddFallbacks(fs...)
	return f
}

// NoFallback draws only f's own glyphs, with no system fonts behind it.
func (f *Font) NoFallback() *Font {
	reactive.CheckUIThread("Font.NoFallback")
	if f != nil {
		f.f.SetNoFallback()
	}
	return f
}

// SystemFonts returns the fonts found on this machine that cover scripts
// the built-in font does not, mainly CJK, and then symbols interface fonts
// lack, such as the arrows, dingbats and technical symbols command-line
// programs print (❯ ⏵ ⏺ ⎿), found once by family in the index of the
// system's fonts that go-text's fontscan keeps. It is what every Font
// falls back to first; a glyph none of them has is then looked for in
// every font the system has. Call it to see what was found, and Fallback
// to choose differently. The GGUI_FONTS environment variable lists extra
// files, separated like PATH, tried first.
func SystemFonts() []*Font { return systemFonts() }

var systemFonts = sync.OnceValue(func() []*Font { return wrapFonts(fontsys.SystemFonts()) })

// systemUIFonts are the platform's interface fonts, loaded once, or nil
// for one it does not find; see fontsys.SystemUI.
var systemUIFonts = sync.OnceValues(func() (sans, mono *Font) {
	s, m := fontsys.SystemUI()
	return wrapFont(s), wrapFont(m)
})

// SystemItalicFonts returns the italic faces of the platform's interface
// fonts, with every weight it has of them, loaded once: SF Pro Italic and
// SF Mono Italic on macOS, Segoe UI Italic and Cascadia Mono Italic or
// Consolas Italic on Windows, and what fontconfig matches for sans-serif
// and monospace in italic elsewhere. Either is nil where the platform has
// no italic of that font, and fontconfig's match for an italic it does not
// have, an upright face, is not taken for one. Like any Font they fall back
// to SystemFonts. Text has no italic style of its own; a widget that draws
// italics, such as a terminal, chooses these for them.
func SystemItalicFonts() (sans, mono *Font) { return systemItalicFonts() }

var systemItalicFonts = sync.OnceValues(func() (sans, mono *Font) {
	s, m := fontsys.SystemItalic()
	sans, mono = wrapFont(s), wrapFont(m)
	for _, f := range []*Font{sans, mono} {
		if f != nil {
			f.italic = f
		}
	}
	return sans, mono
})

// DefaultTextSize is the size Text uses until Size is set.
const DefaultTextSize = 14

// builtinFont is Go Regular, parsed on first use so a program that draws
// no text never pays for it. It is the floor under every default: the font
// of a Probe, and of an App where no system font is found.
var builtinFont = sync.OnceValue(func() *Font { return wrapFont(fontsys.Builtin()) })

// defaultMono stands for the default monospaced font, which is chosen
// where it draws: see DefaultMonoFont.
var defaultMono = wrapFont(fontsys.Alias(func() *fontsys.Font { return monoFont().f }))

// DefaultFont is the font Text uses when none is set.
func DefaultFont() *Font { return fallbackFont() }

// DefaultMonoFont returns a Font that draws in the default monospaced font
// of whatever App or Probe it draws in: the one SetDefaultMonoFont set, or
// in an App the platform's own, such as SF Mono on macOS, or else the
// default text font. The theme's Mono style uses it.
func DefaultMonoFont() *Font { return defaultMono }

// SetDefaultFont replaces the font Text uses when none is set. An App
// draws in the platform's interface font, SF Pro on macOS, Segoe UI on
// Windows and fontconfig's sans-serif elsewhere, and a Probe, a browser, or
// an App on a machine without one, in Go Regular, which covers Latin, Greek
// and Cyrillic. fonts/gofont adds Go Medium and Go Bold for the same look
// everywhere.
//
// Like SetEnv, it sets the font of the App or Probe whose frames run on
// this goroutine, or, before any has, the one every App and Probe made on
// it uses until given its own. Nil goes back to that inherited font, or
// to the default above.
func SetDefaultFont(f *Font) {
	reactive.CheckUIThread("SetDefaultFont")
	w := activeWorld()
	w.font = f
	w.bumpFontGen()
}

// SetDefaultMonoFont replaces the font DefaultMonoFont draws in, in the
// same scope SetDefaultFont sets the text font in. Nil goes back to the
// default.
func SetDefaultMonoFont(f *Font) {
	reactive.CheckUIThread("SetDefaultMonoFont")
	w := activeWorld()
	w.mono = f
	w.bumpFontGen()
}

// fallbackFont returns the font Text uses when none is set.
func fallbackFont() *Font {
	native := false
	for w := range activeWorld().chain() {
		if w.font != nil {
			return w.font
		}
		native = native || w.nativeFonts
	}
	if native {
		if f, _ := systemUIFonts(); f != nil {
			return f
		}
	}
	return builtinFont()
}

// monoFont returns the font DefaultMonoFont draws in.
func monoFont() *Font {
	native := false
	for w := range activeWorld().chain() {
		if w.mono != nil {
			return w.mono
		}
		native = native || w.nativeFonts
	}
	if native {
		if _, f := systemUIFonts(); f != nil {
			return f
		}
	}
	return fallbackFont()
}

// face is f's face at size and weight, beside the emoji font the active
// world chose.
func (f *Font) face(size float64, weight FontWeight) text.Face {
	return f.f.Face(size, fontsys.Weight(weight), activeEmoji)
}

// face is the face st draws in at scale times its size, its tracking
// with it. st must be resolved.
func (st TextStyle) face(scale float64) text.Face {
	size := st.Size * scale
	return st.Font.f.SpacedFace(size, fontsys.Weight(st.Weight), st.Tracking*size, activeEmoji)
}

// A world retains its generation even after reverting to inherited fonts.
var worldFontOverrides atomic.Int32

func (w *world) bumpFontGen() {
	if w.fontGen == 0 {
		worldFontOverrides.Add(1)
	}
	w.fontGen++
}

// fontGen changes whenever a measurement made in the active world with the
// fonts it resolves may no longer hold: a Font changed (fontsys.Generation
// counts those, which reach every world that measures with it), or the
// active world or one it inherits from chose another default or emoji
// font. Every part only grows, so their sum changes whenever one does.
// CachedWidget and Text read it to decide whether a measurement still
// holds.
func fontGen() uint64 {
	g := fontsys.Generation()
	if worldFontOverrides.Load() == 0 {
		return g
	}
	for w := range activeWorld().chain() {
		g += w.fontGen
	}
	return g
}

// activeEmoji is the active world's emoji choice: what SetEmojiFont chose,
// nil font included, or nil when it was never called and the system font
// is used.
func activeEmoji() *fontsys.EmojiChoice {
	if worldFontOverrides.Load() == 0 {
		return nil
	}
	for w := range activeWorld().chain() {
		if w.emoji != nil {
			return w.emoji
		}
	}
	return nil
}

// engine is st as the text engine sets text in it: its font, size, weight,
// line height and tracking, beside the emoji font the active world chose. st must
// be resolved.
func (st TextStyle) engine() paragraph.Style {
	return paragraph.Style{Font: st.Font.engine(), Size: st.Size, Weight: fontsys.Weight(st.Weight), LineHeight: st.LineHeight, Tracking: st.Tracking, Emoji: activeEmoji()}
}

// textEngineStyle is what package widget, whose text widgets lay their text
// out with the engine directly, reaches through bridge.TextEngineStyle.
func textEngineStyle(st TextStyle) (style paragraph.Style, generation uint64) {
	return st.resolved().engine(), fontGen()
}

func init() { bridge.TextEngineStyle = textEngineStyle }

// RenderText draws s in st on the CPU, with no GPU, window or App, into an
// image just large enough to hold it: for icons, thumbnails, files and
// tests. Lines break at hard breaks and, when maxWidth is positive, wrap to
// maxWidth as Text wraps them. Fields st leaves unset are Text's defaults:
// the built-in font, DefaultTextSize, black, and 1.2 times the size between
// baselines. A pixel of the image is a pixel of st.Size; scale st.Size for a
// denser image.
//
// Glyphs come from st.Font and its fallbacks, as Text draws them, and emoji
// from the emoji font, in color. Text is shaped with go-text and drawn with
// go-text/render; emoji are drawn as Text draws them, from sbix, CBDT,
// COLRv0 or SVG glyphs, rasterized on the CPU.
func RenderText(s string, st TextStyle, maxWidth float64) *image.RGBA {
	st = st.resolved()
	return paragraph.Render(s, st.engine(), st.Color, maxWidth)
}

// SetEmojiFont selects a color emoji font for Text and widget.TextInput. It does not
// replace their Latin/CJK fonts. Use the fonts/notoemoji module for a portable embedded font,
// or LoadFont for another CBDT, sbix, COLRv0 or OpenType SVG font. Nil disables
// emoji substitution; SetEmojiFont(SystemEmojiFont()) restores system rendering.
// Like SetEnv, call on the UI thread or before creating the app: it sets the
// emoji font of the App or Probe whose frames run on this goroutine, or,
// before any has, the one every App and Probe made on it uses until given
// its own.
func SetEmojiFont(f *Font) {
	reactive.CheckUIThread("SetEmojiFont")
	setEmoji(activeWorld(), &fontsys.EmojiChoice{Font: f.engine()})
}

// setEmoji makes c w's emoji choice, nil to inherit its parent's.
func setEmoji(w *world, c *fontsys.EmojiChoice) {
	w.emoji = c
	w.bumpFontGen()
}

// SystemEmojiFont finds the platform color emoji font once, or returns nil.
// Browsers have no filesystem font access; load a remote or embedded font there.
func SystemEmojiFont() *Font { return systemEmojiFont() }

var systemEmojiFont = sync.OnceValue(func() *Font { return wrapFont(fontsys.SystemEmoji()) })

// InternalFontGeneration invalidates built-in controls' label measurements
// when a font or fallback changes.
func InternalFontGeneration(widgetseal.Token) uint64 { return fontGen() }
