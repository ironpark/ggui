package widget

import (
	"errors"
	"image"
	"image/color"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/svgx"
)

// testMediaSVG exercises @media (prefers-color-scheme: dark),
// <style media="(prefers-color-scheme: dark)">, and
// @media (prefers-reduced-motion: no-preference|reduce).
//
// Expected fills of #bg:
//   - light + motion:  #112233 (animated)
//   - dark  + motion:  #224466 (animated)
//   - light + reduced: #336699 (static)
//   - dark  + reduced: #4488cc (static)
//
// Expected fill of #badge (via <style media="(prefers-color-scheme: dark)">):
//   - light: #ff0000
//   - dark:  #00ff00
const testMediaSVG = `<svg viewBox="0 0 40 40" xmlns="http://www.w3.org/2000/svg">
  <style>
    @keyframes pulse { from { opacity: 0.4; } to { opacity: 1; } }
    #bg { fill: #112233; }
    #badge { fill: #ff0000; }
    @media (prefers-color-scheme: dark) {
      #bg { fill: #224466; }
    }
    @media (prefers-reduced-motion: no-preference) {
      #bg { animation: pulse 1s linear infinite; }
    }
    @media (prefers-reduced-motion: reduce) {
      #bg { fill: #336699; animation: none; }
    }
  </style>
  <style media="(prefers-color-scheme: dark)">
    #badge { fill: #00ff00; }
    @media (prefers-reduced-motion: reduce) {
      #bg { fill: #4488cc; }
    }
  </style>
  <rect id="bg" x="0" y="0" width="40" height="40"/>
  <rect id="badge" x="20" y="0" width="20" height="20"/>
</svg>`

func drawTestSVGDoc(t *testing.T, doc *svgx.Document) *image.RGBA {
	t.Helper()
	buf := image.NewRGBA(image.Rect(0, 0, 40, 40))
	var m svgx.Matrix
	m.Scale(1, 1)
	if err := doc.Draw(buf, m, &svgx.DrawOptions{Static: true}); err != nil {
		t.Fatalf("doc.Draw failed: %v", err)
	}
	return buf
}

func TestParseSVGWithOptionsAndLoadSVGFileWithOptions(t *testing.T) {
	t.Parallel()

	lightDoc, err := ParseSVGWithOptions([]byte(testMediaSVG), &svgx.ParseOptions{
		ColorScheme:   svgx.ColorSchemeLight,
		ReducedMotion: false,
	})
	if err != nil {
		t.Fatalf("ParseSVGWithOptions light: %v", err)
	}
	if !lightDoc.Animated() {
		t.Fatal("lightDoc.Animated() = false, want true")
	}
	lightImg := drawTestSVGDoc(t, lightDoc)
	if got, want := lightImg.RGBAAt(5, 30), (color.RGBA{0x11, 0x22, 0x33, 0xff}); got != want {
		t.Fatalf("light #bg pixel = %v, want %v", got, want)
	}
	if got, want := lightImg.RGBAAt(30, 10), (color.RGBA{0xff, 0x00, 0x00, 0xff}); got != want {
		t.Fatalf("light #badge pixel = %v, want %v", got, want)
	}

	darkDoc, err := ParseSVGWithOptions([]byte(testMediaSVG), &svgx.ParseOptions{
		ColorScheme:   svgx.ColorSchemeDark,
		ReducedMotion: false,
	})
	if err != nil {
		t.Fatalf("ParseSVGWithOptions dark: %v", err)
	}
	if !darkDoc.Animated() {
		t.Fatal("darkDoc.Animated() = false, want true")
	}
	darkImg := drawTestSVGDoc(t, darkDoc)
	if got, want := darkImg.RGBAAt(5, 30), (color.RGBA{0x22, 0x44, 0x66, 0xff}); got != want {
		t.Fatalf("dark #bg pixel = %v, want %v", got, want)
	}
	if got, want := darkImg.RGBAAt(30, 10), (color.RGBA{0x00, 0xff, 0x00, 0xff}); got != want {
		t.Fatalf("dark #badge pixel = %v, want %v", got, want)
	}

	darkReducedDoc, err := ParseSVGWithOptions([]byte(testMediaSVG), &svgx.ParseOptions{
		ColorScheme:   svgx.ColorSchemeDark,
		ReducedMotion: true,
	})
	if err != nil {
		t.Fatalf("ParseSVGWithOptions dark+reduced: %v", err)
	}
	if darkReducedDoc.Animated() {
		t.Fatal("darkReducedDoc.Animated() = true, want false")
	}
	darkReducedImg := drawTestSVGDoc(t, darkReducedDoc)
	if got, want := darkReducedImg.RGBAAt(5, 30), (color.RGBA{0x44, 0x88, 0xcc, 0xff}); got != want {
		t.Fatalf("dark+reduced #bg pixel = %v, want %v", got, want)
	}

	// LoadSVGFileWithOptions forwards opts and preserves error prefixes.
	dir := t.TempDir()
	svgPath := filepath.Join(dir, "media.svg")
	if err := os.WriteFile(svgPath, []byte(testMediaSVG), 0o600); err != nil {
		t.Fatal(err)
	}
	loadedDark, err := LoadSVGFileWithOptions(svgPath, &svgx.ParseOptions{
		ColorScheme:   svgx.ColorSchemeDark,
		ReducedMotion: true,
	})
	if err != nil {
		t.Fatalf("LoadSVGFileWithOptions: %v", err)
	}
	if loadedDark.Animated() {
		t.Fatal("loadedDark.Animated() = true, want false")
	}
	if got, want := drawTestSVGDoc(t, loadedDark).RGBAAt(30, 10), (color.RGBA{0x00, 0xff, 0x00, 0xff}); got != want {
		t.Fatalf("loadedDark #badge pixel = %v, want %v", got, want)
	}

	if _, err := LoadSVGFileWithOptions(filepath.Join(dir, "missing.svg"), nil); !errors.Is(err, fs.ErrNotExist) || !strings.HasPrefix(err.Error(), "ggui: load SVG: ") {
		t.Fatalf("missing file err = %v, want ggui: load SVG wrapping fs.ErrNotExist", err)
	}
	if _, err := ParseSVGWithOptions([]byte(`<svg viewBox="0 0 0 0"/>`), &svgx.ParseOptions{ColorScheme: svgx.ColorSchemeDark}); err == nil || !strings.HasPrefix(err.Error(), "ggui: parse SVG: ") {
		t.Fatalf("invalid viewBox err = %v, want ggui: parse SVG error", err)
	}
}

func TestSVGParseOptionsFromEnv(t *testing.T) {
	t.Parallel()

	// Default zero Env has white background and no reduced motion.
	opts := SVGParseOptionsFrom(ggui.Env{})
	if opts.ColorScheme != svgx.ColorSchemeLight || opts.ReducedMotion {
		t.Fatalf("default Env options = %+v, want light & reduced=false", opts)
	}

	// Dark background + ReducedMotion.
	darkEnv := (ggui.Env{}).
		With(ggui.BackgroundKey, color.Color(color.RGBA{0x12, 0x12, 0x14, 0xff})).
		With(ggui.ReducedMotionKey, true)
	darkOpts := SVGParseOptionsFrom(darkEnv)
	if darkOpts.ColorScheme != svgx.ColorSchemeDark || !darkOpts.ReducedMotion {
		t.Fatalf("dark Env options = %+v, want dark & reduced=true", darkOpts)
	}

	// Transparent background defaults to light rather than black.
	transEnv := (ggui.Env{}).With(ggui.BackgroundKey, color.Color(color.Transparent))
	if got := SVGParseOptionsFrom(transEnv).ColorScheme; got != svgx.ColorSchemeLight {
		t.Fatalf("transparent background scheme = %v, want ColorSchemeLight", got)
	}

	// EnvColor in BackgroundKey is resolved before computing luminance.
	bgKey := ggui.NewEnvKey[color.Color]("test-svg-bg")
	envCol := testEnvColor{key: bgKey, def: color.White}
	resolvedDarkEnv := (ggui.Env{}).
		With(bgKey, color.Color(color.Black)).
		With(ggui.BackgroundKey, color.Color(envCol))
	if got := SVGParseOptionsFrom(resolvedDarkEnv).ColorScheme; got != svgx.ColorSchemeDark {
		t.Fatalf("EnvColor dark background scheme = %v, want ColorSchemeDark", got)
	}
}

func TestSVGSourceCachingAndConcurrency(t *testing.T) {
	t.Parallel()

	// Nil receiver is safe.
	var nilSrc *SVGSource
	if nilSrc.Document(ggui.Env{}) != nil || nilSrc.DocumentFor(svgx.ColorSchemeDark, true) != nil {
		t.Fatal("nil SVGSource returned non-nil Document")
	}

	// SVG without <style> shares one Document across all 4 variants and does not retain raw bytes.
	plainSrc, err := ParseSVGSource([]byte(testSquareSVG))
	if err != nil {
		t.Fatalf("ParseSVGSource plain: %v", err)
	}
	if plainSrc.data != nil {
		t.Fatal("plain SVG without <style> unexpectedly retained raw XML bytes")
	}
	d0 := plainSrc.DocumentFor(svgx.ColorSchemeLight, false)
	if plainSrc.DocumentFor(svgx.ColorSchemeDark, false) != d0 ||
		plainSrc.DocumentFor(svgx.ColorSchemeLight, true) != d0 ||
		plainSrc.DocumentFor(svgx.ColorSchemeDark, true) != d0 {
		t.Fatal("plain SVG without <style> did not share a single cached Document across variants")
	}

	// Caller mutations to input byte slice and options do not affect lazy variant parsing.
	raw := []byte(testMediaSVG)
	inOpts := &svgx.ParseOptions{MaxNestingDepth: 64}
	mediaSrc, err := ParseSVGSourceWithOptions(raw, inOpts)
	if err != nil {
		t.Fatalf("ParseSVGSourceWithOptions: %v", err)
	}
	clear(raw)
	inOpts.MaxNestingDepth = 1

	// Concurrent DocumentFor calls across all 4 variants must be race-free and return stable pointers.
	var wg sync.WaitGroup
	var results [4]*svgx.Document
	var mu sync.Mutex
	for g := range 8 {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := range 4 {
				scheme := svgx.ColorSchemeLight
				if i&2 != 0 {
					scheme = svgx.ColorSchemeDark
				}
				reduced := i&1 != 0
				doc := mediaSrc.DocumentFor(scheme, reduced)
				if doc == nil {
					t.Errorf("goroutine %d variant %d returned nil doc", id, i)
					return
				}
				mu.Lock()
				if results[i] == nil {
					results[i] = doc
				} else if results[i] != doc {
					t.Errorf("variant %d returned inconsistent Document pointers", i)
				}
				mu.Unlock()
			}
		}(g)
	}
	wg.Wait()

	// All 4 media variants are distinct and match expected animation state.
	for i := range 4 {
		for j := i + 1; j < 4; j++ {
			if results[i] == results[j] {
				t.Fatalf("variants %d and %d unexpectedly shared Document pointer", i, j)
			}
		}
	}
	if !results[0].Animated() || results[1].Animated() || !results[2].Animated() || results[3].Animated() {
		t.Fatalf("variant Animated() = [%v, %v, %v, %v], want [true, false, true, false]",
			results[0].Animated(), results[1].Animated(), results[2].Animated(), results[3].Animated())
	}

	// LoadSVGSourceFile loads and wraps errors properly.
	dir := t.TempDir()
	path := filepath.Join(dir, "adaptive.svg")
	if err := os.WriteFile(path, []byte(testMediaSVG), 0o600); err != nil {
		t.Fatal(err)
	}
	fileSrc, err := LoadSVGSourceFile(path)
	if err != nil {
		t.Fatalf("LoadSVGSourceFile: %v", err)
	}
	if fileSrc.DocumentFor(svgx.ColorSchemeDark, true).Animated() {
		t.Fatal("LoadSVGSourceFile dark+reduced should not be animated")
	}
	if _, err := LoadSVGSourceFile(filepath.Join(dir, "missing.svg")); !errors.Is(err, fs.ErrNotExist) || !strings.HasPrefix(err.Error(), "ggui: load SVG: ") {
		t.Fatalf("LoadSVGSourceFile missing err = %v", err)
	}
}

func TestSVGFromAdaptsToEnvColorSchemeAndReducedMotion(t *testing.T) {
	t.Parallel()

	src, err := ParseSVGSource([]byte(testMediaSVG))
	if err != nil {
		t.Fatalf("ParseSVGSource: %v", err)
	}

	// Nil source lays out to zero (or fixed size) and paints safely.
	if got := SVGFrom(nil).Layout(ggui.Loose(ggui.Sz(100, 100)), ggui.Env{}); got != (ggui.Size{}) {
		t.Fatalf("SVGFrom(nil) natural size = %v, want 0x0", got)
	}
	if got := SVGFrom(nil).Size(32, 24).Layout(ggui.Loose(ggui.Sz(100, 100)), ggui.Env{}); got != ggui.Sz(32, 24) {
		t.Fatalf("SVGFrom(nil).Size(32,24) = %v, want 32x24", got)
	}

	bgSig := ggui.State[color.Color](color.White)
	reducedSig := ggui.State(false)

	w := SVGFrom(src).Size(40, 40)
	target := ggfx.NewImage(40, 40)
	defer target.Deallocate()

	p := ggui.ProbeBuilder(func() ggui.Widget {
		return ggui.Reactive(func() ggui.Widget {
			return ggui.Provide(ggui.BackgroundKey, reactive.Get(bgSig),
				ggui.Provide(ggui.ReducedMotionKey, reactive.Get(reducedSig), w),
			)
		})
	}, ggui.Sz(40, 40))
	defer p.Close()
	p.RenderTo(target)

	// 1. Light + motion: animated dark-blue-gray #112233, red badge #ff0000.
	p.Frame()
	lightDoc := src.DocumentFor(svgx.ColorSchemeLight, false)
	if w.doc != lightDoc {
		t.Fatal("initial frame did not select light animated Document")
	}
	if w.slot == nil || w.slot.doc != lightDoc || w.slot.surface == nil {
		t.Fatalf("initial animated slot invalid: slot=%+v", w.slot)
	}
	oldLightSurf := w.slot.surface

	// 2. Switch Env background to dark: must switch w.doc, release old light surface, and rasterize dark variant.
	reactive.Set[color.Color](bgSig, color.RGBA{0x10, 0x10, 0x14, 0xff})
	p.Frame()
	darkDoc := src.DocumentFor(svgx.ColorSchemeDark, false)
	if w.doc != darkDoc {
		t.Fatal("dark background did not switch w.doc to dark animated Document")
	}
	if !oldLightSurf.h.released {
		t.Fatal("switching Document on SVGFrom did not release previous svgSurface")
	}
	if w.slot == nil || w.slot.doc != darkDoc || w.slot.surface == nil || w.slot.surface.h.doc != darkDoc {
		t.Fatalf("dark slot did not bind new dark renderer: slot=%+v", w.slot)
	}
	// Verify the new dark renderer draws dark pixels.
	var darkBadgePix color.RGBA
	w.slot.surface.onRaster = func(buf *image.RGBA) {
		darkBadgePix = buf.RGBAAt(30, 10)
	}
	// Force a fresh raster on the dark surface by advancing time.
	p.Advance(100 * time.Millisecond)
	if want := (color.RGBA{0x00, 0xff, 0x00, 0xff}); darkBadgePix != want {
		t.Fatalf("dark variant #badge pixel = %v, want %v", darkBadgePix, want)
	}

	// 3. Enable ReducedMotion: switches to static dark+reduced Document (no private dynamic surface).
	darkSurf := w.slot.surface
	reactive.Set(reducedSig, true)
	p.Frame()
	darkReducedDoc := src.DocumentFor(svgx.ColorSchemeDark, true)
	if w.doc != darkReducedDoc {
		t.Fatal("ReducedMotion=true did not switch w.doc to dark+reduced Document")
	}
	if !darkSurf.h.released {
		t.Fatal("switching from animated to static reduced Document did not release animated svgSurface")
	}
	if w.slot == nil || w.slot.doc != darkReducedDoc || w.slot.surface != nil {
		t.Fatalf("static reduced Document should use static cache without private surface: slot=%+v", w.slot)
	}

	// 4. Switch back to light + motion: returns to cached lightDoc cleanly.
	reactive.Set[color.Color](bgSig, color.White)
	reactive.Set(reducedSig, false)
	p.Frame()
	if w.doc != lightDoc {
		t.Fatal("restoring light + motion did not return to cached lightDoc")
	}
}

func TestSVGFromColorSchemeOverrideAndBindColorScheme(t *testing.T) {
	t.Parallel()

	src, err := ParseSVGSource([]byte(testMediaSVG))
	if err != nil {
		t.Fatalf("ParseSVGSource: %v", err)
	}

	// Explicit ColorScheme(ColorSchemeDark) overrides a light Env.Background().
	wStatic := SVGFrom(src).Size(40, 40).ColorScheme(svgx.ColorSchemeDark)
	p1 := ggui.NewProbe(ggui.Provide(ggui.BackgroundKey, color.Color(color.White), wStatic), ggui.Sz(40, 40))
	defer p1.Close()
	p1.Frame()
	if wStatic.doc != src.DocumentFor(svgx.ColorSchemeDark, false) {
		t.Fatal("ColorScheme(ColorSchemeDark) did not override light Env.Background()")
	}

	// BindColorScheme updates the mounted widget reactively without rebuilding,
	// while preserving attached SVGController node overrides.
	schemeSig := ggui.State(svgx.ColorSchemeLight)
	var ctrl SVGController
	ctrl.Node("bg").Opacity(0.5)

	wBound := SVGFrom(src).Size(40, 40).Controller(&ctrl).BindColorScheme(schemeSig)
	target := ggfx.NewImage(40, 40)
	defer target.Deallocate()
	p2 := ggui.NewProbe(ggui.Provide(ggui.BackgroundKey, color.Color(color.White), wBound), ggui.Sz(40, 40))
	defer p2.Close()
	p2.RenderTo(target)

	p2.Frame()
	if wBound.doc != src.DocumentFor(svgx.ColorSchemeLight, false) {
		t.Fatal("BindColorScheme initial frame did not select light Document")
	}
	if len(wBound.slot.overrides) != 1 {
		t.Fatalf("initial controller overrides len = %d, want 1", len(wBound.slot.overrides))
	}

	reactive.Set(schemeSig, svgx.ColorSchemeDark)
	p2.Frame()
	if wBound.doc != src.DocumentFor(svgx.ColorSchemeDark, false) {
		t.Fatal("BindColorScheme update did not switch to dark Document")
	}
	if len(wBound.slot.overrides) != 1 {
		t.Fatalf("controller overrides lost after ColorScheme switch: len=%d, want 1", len(wBound.slot.overrides))
	}
}
