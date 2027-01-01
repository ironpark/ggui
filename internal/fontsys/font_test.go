package fontsys

import (
	"image"
	"os"
	"sync"
	"testing"

	"github.com/ggstaxx/ggfx/vector"
	"github.com/ironpark/ggui/internal/third_party/text"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goitalic"
	"golang.org/x/image/font/gofont/gomedium"
	"golang.org/x/image/font/gofont/goregular"
)

// Even changing a test's own font bumps the process-wide ConfigGen. Call
// serialFontConfig before configuring a font or checking cache reuse. Setenv
// rejects t.Parallel in either order and restores the marker at cleanup.
// Use fresh fonts and restore any shared chain with t.Cleanup. Rewinding
// ConfigGen could make stale cache entries valid again.
func serialFontConfig(t *testing.T) {
	t.Helper()
	t.Setenv("GGUI_TEST_FONT_CONFIG", t.Name())
}

func mustLoad(t testing.TB, data []byte) *Font {
	t.Helper()
	f, err := Load(data)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// emojiChain is Go Regular with the emoji test subset as its fallback.
func emojiChain(t testing.TB) *Font {
	t.Helper()
	data, err := os.ReadFile("../../assets/testdata/emoji-subset.ttf")
	if err != nil {
		t.Fatal(err)
	}
	f := mustLoad(t, goregular.TTF)
	f.AddFallbacks(mustLoad(t, data))
	return f
}

func TestFontPicksTheNearestWeight(t *testing.T) {
	serialFontConfig(t)
	medium, bold := mustLoad(t, gomedium.TTF), mustLoad(t, gobold.TTF)
	f := mustLoad(t, goregular.TTF)
	f.WithWeight(500, medium)
	f.WithWeight(700, bold)
	for _, tc := range []struct {
		ask  Weight
		want *Font
	}{
		{0, f}, {300, f}, {400, f}, {450, medium}, {500, medium},
		{600, bold}, // equally near 500 and 700: the heavier, as CSS does
		{900, bold},
	} {
		if got, _ := f.ForWeight(tc.ask); got != tc.want {
			t.Errorf("weight %d drew the face of weight %d, want %d", tc.ask, got.weight, tc.want.weight)
		}
	}
	if f.weight != weightRegular || medium.weight != 500 {
		t.Fatalf("weights %d and %d, want the metadata's and the one WithWeight gave", f.weight, medium.weight)
	}
}

func TestFontConcurrentConfigAndRead(t *testing.T) {
	serialFontConfig(t)
	f := mustLoad(t, goregular.TTF)
	bold := mustLoad(t, gobold.TTF)
	med := mustLoad(t, gomedium.TTF)
	var wg sync.WaitGroup
	wg.Go(func() {
		f.WithWeight(500, med)
		f.WithWeight(700, bold)
		f.SetNoFallback()
	})
	for range 4 {
		wg.Go(func() {
			for range 20 {
				f.ForWeight(700)
				f.Face(14, 700, nil)
				f.SpacedFace(14, 400, 1, nil)
				f.DrawsEmoji()
				f.Picker(500)
			}
		})
	}
	wg.Wait()
}

func TestWeightAxisCachedZeroAllocs(t *testing.T) {
	f := mustLoad(t, goregular.TTF)
	f.weightAxis()
	if n := testing.AllocsPerRun(50, func() { f.weightAxis() }); n != 0 {
		t.Fatalf("weightAxis allocated %v times after warm-up", n)
	}
}

// The system's fonts stand in for fallbacks a font was given none of, and
// draw what it lacks without sizing its lines: text is as tall on a machine
// with a tall symbol font installed as on one without. Fallbacks a font
// was given are part of it, and do size them.
func TestSystemFallbacksDoNotSizeLines(t *testing.T) {
	serialFontConfig(t)
	const size = 14
	own := (&text.GoTextFace{Source: mustLoad(t, goregular.TTF).Source(), Size: size}).Metrics()

	if got := mustLoad(t, goregular.TTF).FaceFor(size, 400, nil).Metrics(); got != own {
		t.Errorf("with the system's fallbacks the metrics are %+v, want the font's own %+v", got, own)
	}
	given := emojiChain(t).FaceFor(size, 400, nil).Metrics()
	if given.HAscent+given.HDescent <= own.HAscent+own.HDescent {
		t.Errorf("with a taller fallback of its own the metrics are %+v, want more than the font's %+v", given, own)
	}
}

// A variable font draws text that asks for no weight at regular, as CSS
// does, and not at the font's default, which for Noto Sans CJK is Thin.
func TestVariableFontDrawsNoWeightAsRegular(t *testing.T) {
	serialFontConfig(t)
	data, err := os.ReadFile("../../assets/testdata/cjk-vf-subset.otf")
	if err != nil {
		t.Fatal(err)
	}
	f := mustLoad(t, data)
	f.SetNoFallback()
	outline := func(w Weight) image.Rectangle {
		var p vector.Path
		text.AppendVectorPath(&p, "한", f.Face(256, w, nil), nil)
		return p.Bounds()
	}
	if outline(100) == outline(400) {
		t.Fatal("the test font draws Thin and Regular alike")
	}
	if got, want := outline(0), outline(400); got != want {
		t.Errorf("no weight drew %v, want Regular's %v (Thin is %v)", got, want, outline(100))
	}
}

// A weight on a variable font's axis is clamped to the axis, and zero is
// regular.
func TestAxisWeight(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("../../assets/testdata/cjk-vf-subset.otf")
	if err != nil {
		t.Fatal(err)
	}
	f := mustLoad(t, data)
	if got, axis := f.ForWeight(0); got != f || !axis {
		t.Errorf("no weight drew %p on its axis %v, want the font on its axis", got, axis)
	}
	for _, tc := range []struct {
		ask  Weight
		want float32
	}{{0, 400}, {50, 100}, {100, 100}, {700, 700}, {950, 900}} {
		if got := f.AxisWeight(tc.ask); got != tc.want {
			t.Errorf("weight %d is %v on the axis, want %v", tc.ask, got, tc.want)
		}
	}
	staticFont := mustLoad(t, gobold.TTF)
	if got := staticFont.AxisWeight(0); got != 400 {
		t.Errorf("static font AxisWeight(0) = %v, want 400", got)
	}
	if got := staticFont.AxisWeight(700); got != 700 {
		t.Errorf("static font AxisWeight(700) = %v, want 700", got)
	}
}

func TestAliasAndNilFallbacksSafe(t *testing.T) {
	serialFontConfig(t)
	target := mustLoad(t, goregular.TTF)
	bold := mustLoad(t, gobold.TTF)
	med := mustLoad(t, gomedium.TTF)
	alias := Alias(func() *Font { return target })
	boldAlias := Alias(func() *Font { return bold })
	nilAlias := Alias(func() *Font { return nil })

	// Calling Font methods directly on an Alias must resolve cleanly without panicking.
	if alias.Source() != target.Source() {
		t.Fatal("alias.Source() != target.Source()")
	}
	if alias.Meta() != target.Meta() {
		t.Fatal("alias.Meta() != target.Meta()")
	}
	if got := alias.AxisWeight(0); got != 400 {
		t.Fatalf("alias.AxisWeight(0) = %v, want 400", got)
	}
	alias.WithWeight(700, boldAlias)
	if got, _ := alias.ForWeight(700); got != bold {
		t.Fatalf("alias.ForWeight(700) = %p, want bold %p", got, bold)
	}

	// AddFallbacks filters nil entries and leaves fallbacks == nil when only nil was passed.
	onlyNil := mustLoad(t, goregular.TTF)
	onlyNil.AddFallbacks(nil, nil)
	if onlyNil.fallbacks != nil {
		t.Fatalf("AddFallbacks(nil) made fallbacks non-nil: %v", onlyNil.fallbacks)
	}
	if !onlyNil.systemFallbackLocked() {
		t.Fatal("AddFallbacks(nil) disabled system fallback")
	}

	// Adding an Alias (and nil/nilAlias) as fallback resolves cleanly in resolveChain, Face, and Picker.
	host := mustLoad(t, gomedium.TTF)
	host.AddFallbacks(nil, alias, nilAlias, nil)
	if face := host.Face(14, 700, nil); face == nil {
		t.Fatal("host.Face with alias/nil fallbacks returned nil")
	}
	p := host.Picker(700)
	if p.Len() != 2 || p.Font(1).Font != bold {
		t.Fatalf("Picker with alias fallback = len %d font[1]=%v, want len 2 bold", p.Len(), p.Font(1))
	}

	// EmojiFace.ColorFace resolves Alias emoji fonts and handles nil-resolving aliases safely.
	efAlias := WithEmoji(med.FaceFor(14, 400, &EmojiChoice{}), 14, &EmojiChoice{Font: alias}).(*EmojiFace)
	if efAlias.ColorFace() == nil {
		t.Fatal("EmojiFace.ColorFace with alias font returned nil")
	}
	efNilAlias := WithEmoji(med.FaceFor(14, 400, &EmojiChoice{}), 14, &EmojiChoice{Font: nilAlias}).(*EmojiFace)
	if efNilAlias.ColorFace() != nil {
		t.Fatal("EmojiFace.ColorFace with nil-resolving alias returned non-nil")
	}

	// SetNoFallback on an Alias applies to the resolved target.
	alias.SetNoFallback()
	if target.DrawsEmoji() {
		t.Fatal("alias.SetNoFallback did not disable fallback on resolved target")
	}
}

// The face of a font said to be an italic leans the fonts it falls back to
// that are no italics: Korean in the middle of italic Latin is not left
// upright. Its own glyphs are drawn as they are, and nothing leans beside a
// font that is no italic.
func TestItalicLeansItsFallbacks(t *testing.T) {
	serialFontConfig(t)
	cjk, err := os.ReadFile("../../assets/testdata/cjk-vf-subset.otf")
	if err != nil {
		t.Fatal(err)
	}
	const size = 48
	chain := func(italic bool) text.Face {
		f := mustLoad(t, goitalic.TTF)
		f.AddFallbacks(mustLoad(t, cjk))
		if italic {
			f.SetItalic()
		}
		return f.FaceFor(size, 400, nil)
	}
	box := func(face text.Face, s string) image.Rectangle {
		t.Helper()
		gs := text.AppendLazyGlyphs(nil, s, face, nil)
		if len(gs) != 1 || gs[0].ImageBounds.Empty() {
			t.Fatalf("glyphs of %q: %d", s, len(gs))
		}
		return gs[0].ImageBounds
	}
	plain, leaning := chain(false), chain(true)

	up, lean := box(plain, "\ud55c"), box(leaning, "\ud55c")
	if up.Dy() != lean.Dy() {
		t.Fatalf("the fallback's glyph is %d tall upright and %d leaning", up.Dy(), lean.Dy())
	}
	if grew, want := lean.Dx()-up.Dx(), int(ObliqueSlant*float64(up.Dy())); grew < want-2 || grew > want+2 {
		t.Fatalf("the fallback's glyph grew by %d, want about %d: a quarter of its height", grew, want)
	}
	if a, b := box(plain, "f"), box(leaning, "f"); a != b {
		t.Fatalf("the italic's own glyph is %v, and %v once its fallbacks lean", a, b)
	}
	if a, b := text.AdvanceAt("\ud55c", 3, plain), text.AdvanceAt("\ud55c", 3, leaning); a != b {
		t.Fatalf("the fallback advances %v upright and %v leaning", a, b)
	}
}

// A fallback that is an italic by its own metadata does not lean on top of
// that, though nobody said it is one.
func TestItalicFallbackDoesNotLeanTwice(t *testing.T) {
	serialFontConfig(t)
	cjk, err := os.ReadFile("../../assets/testdata/cjk-vf-subset.otf")
	if err != nil {
		t.Fatal(err)
	}
	box := func(italic bool) image.Rectangle {
		f := mustLoad(t, cjk)
		f.AddFallbacks(mustLoad(t, goitalic.TTF))
		if italic {
			f.SetItalic()
		}
		gs := text.AppendLazyGlyphs(nil, "f", f.FaceFor(48, 400, nil), nil)
		if len(gs) != 1 || gs[0].ImageBounds.Empty() {
			t.Fatalf("%d glyphs", len(gs))
		}
		return gs[0].ImageBounds
	}
	if a, b := box(false), box(true); a != b {
		t.Fatalf("the italic fallback's glyph is %v, and %v behind an italic", a, b)
	}
}

// What text styled italic falls back to leans the same whichever way the
// italic was made: an Alias is not said to be an italic, the font it stands
// for being upright text's too, and a picker knows a fallback said to be one.
func TestItalicOfAnAliasAndAFallback(t *testing.T) {
	serialFontConfig(t)
	mono := mustLoad(t, goitalic.TTF)
	Alias(func() *Font { return mono }).SetItalic()
	if mono.italic.Load() {
		t.Fatal("an Alias said to be an italic made the font it stands for one")
	}
	cjk, err := os.ReadFile("../../assets/testdata/cjk-vf-subset.otf")
	if err != nil {
		t.Fatal(err)
	}
	f, said := mustLoad(t, goitalic.TTF), mustLoad(t, cjk)
	said.SetItalic()
	f.SetItalic()
	f.AddFallbacks(said)
	p := f.Picker(400)
	i, ok := p.Pick('\ud55c')
	if !ok || i <= 0 {
		t.Fatalf("picked font %d for Korean", i)
	}
	if got := p.Slant(i); got != 0 {
		t.Fatalf("a fallback said to be an italic leans by %v", got)
	}
	for _, i := range []int{-1, 0, p.Len()} {
		if got := p.Slant(i); got != 0 {
			t.Fatalf("Slant(%d) = %v", i, got)
		}
	}
}
