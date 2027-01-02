package widget_test

import (
	"image/color"
	"math"
	"testing"

	"github.com/ggstaxx/ggfx"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/widget"
)

type testEnvColor struct {
	key      ggui.EnvKey[color.Color]
	fallback color.Color
}

func (c testEnvColor) RGBA() (uint32, uint32, uint32, uint32) {
	if c.fallback == nil {
		return 0, 0, 0, 0
	}
	return c.fallback.RGBA()
}

func (c testEnvColor) Resolve(env ggui.Env) color.Color {
	if v, ok := env.Get(c.key); ok && v != nil {
		return v
	}
	return c.fallback
}

func TestGradientEqual(t *testing.T) {
	t.Parallel()
	red := color.NRGBA{255, 0, 0, 255}
	blue := color.NRGBA{0, 0, 255, 255}
	keyA := ggui.NewEnvKey[color.Color]("grad-eq-a")
	keyB := ggui.NewEnvKey[color.Color]("grad-eq-b")
	envA := testEnvColor{key: keyA, fallback: red}
	envB := testEnvColor{key: keyB, fallback: red}

	g1 := ggui.LinearGradient(0, ggui.Stops(red, blue)...)
	g2 := ggui.LinearGradient(0, ggui.Stops(red, blue)...)
	if !g1.Equal(g2) {
		t.Fatal("identical linear gradients should be equal")
	}
	if g1.Equal(ggui.Gradient{}) {
		t.Fatal("non-zero gradient should not equal zero gradient")
	}
	if !(ggui.Gradient{}).Equal(ggui.Gradient{}) {
		t.Fatal("zero gradients should be equal")
	}
	if g1.Equal(ggui.LinearGradient(math.Pi/2, ggui.Stops(red, blue)...)) {
		t.Fatal("different linear angles should not be equal")
	}
	if g1.Equal(ggui.RadialGradient(ggui.Stops(red, blue)...)) {
		t.Fatal("linear and radial gradients should not be equal")
	}
	if ggui.RadialGradient(ggui.Stops(red, blue)...).Center(0.2, 0.3).Equal(ggui.RadialGradient(ggui.Stops(red, blue)...)) {
		t.Fatal("different radial centers should not be equal")
	}
	if ggui.RadialGradient(ggui.Stops(red, blue)...).Radius(0.8).Equal(ggui.RadialGradient(ggui.Stops(red, blue)...)) {
		t.Fatal("different radial radii should not be equal")
	}
	if ggui.SweepGradient(ggui.Stops(red, blue)...).StartAngle(1).Equal(ggui.SweepGradient(ggui.Stops(red, blue)...)) {
		t.Fatal("different sweep angles should not be equal")
	}
	// Distinct EnvColor keys with identical fallback RGBA must remain unequal.
	ge1 := ggui.LinearGradient(0, ggui.Stops(envA, blue)...)
	ge2 := ggui.LinearGradient(0, ggui.Stops(envB, blue)...)
	if ge1.Equal(ge2) {
		t.Fatal("gradients with distinct EnvColors should not be equal")
	}
	if !ge1.Equal(ggui.LinearGradient(0, ggui.Stops(envA, blue)...)) {
		t.Fatal("gradients with same EnvColor should be equal")
	}
	// NaN angles compare equal to NaN so repeated setters do not thrash dirty state.
	gn1 := ggui.LinearGradient(math.NaN(), ggui.Stops(red, blue)...)
	gn2 := ggui.LinearGradient(math.NaN(), ggui.Stops(red, blue)...)
	if !gn1.Equal(gn2) {
		t.Fatal("NaN gradient angles should compare equal to avoid thrashing")
	}
	// LinearGradientTo, Repeat, and Offset equality and normalization.
	to1 := ggui.LinearGradientTo(1, 1, ggui.Stops(red, blue)...)
	to2 := ggui.LinearGradientTo(1, 1, ggui.Stops(red, blue)...)
	if !to1.Equal(to2) {
		t.Fatal("identical LinearGradientTo values should be equal")
	}
	if to1.Equal(ggui.LinearGradientTo(-1, 1, ggui.Stops(red, blue)...)) {
		t.Fatal("different LinearGradientTo directions should not be equal")
	}
	if g1.Equal(ggui.LinearGradientTo(1, 0, ggui.Stops(red, blue)...)) {
		t.Fatal("LinearGradient and LinearGradientTo should not be equal")
	}
	if !ggui.LinearGradientTo(math.NaN(), 1, ggui.Stops(red, blue)...).Equal(ggui.LinearGradientTo(math.NaN(), 1, ggui.Stops(red, blue)...)) {
		t.Fatal("NaN LinearGradientTo directions should compare equal")
	}
	if g1.Repeat(100).Equal(g1) {
		t.Fatal("repeating gradient should not equal non-repeating gradient")
	}
	if g1.Repeat(100).Equal(g1.Repeat(80)) {
		t.Fatal("different repeat lengths should not be equal")
	}
	if !g1.Repeat(100).Repeat(0).Equal(g1) {
		t.Fatal("Repeat(0) should clear repeating back to equal")
	}
	if g1.Offset(12).Equal(g1) {
		t.Fatal("offset gradient should not equal unshifted gradient")
	}
	if g1.Offset(12).Equal(g1.Offset(24)) {
		t.Fatal("different offsets should not be equal")
	}
	if !g1.Offset(12).Offset(0).Equal(g1) {
		t.Fatal("Offset(0) should clear offset back to equal")
	}
	// Resolve preserves direction, repeat, and offset.
	env := ggui.Env{}.With(keyA, color.Color(blue))
	resolved := ggui.LinearGradientTo(1, 1, ggui.Stops(envA, red)...).Repeat(60).Offset(15).Resolve(env)
	wantResolved := ggui.LinearGradientTo(1, 1, ggui.Stops(blue, red)...).Repeat(60).Offset(15)
	if !resolved.Equal(wantResolved) {
		t.Fatalf("Resolve did not preserve LinearGradientTo/Repeat/Offset: got %+v, want %+v", resolved, wantResolved)
	}
}

func TestTextEffectsHeadlessLifecycleAndClearing(t *testing.T) {
	t.Parallel()
	red := color.NRGBA{255, 0, 0, 255}
	blue := color.NRGBA{0, 0, 255, 255}
	green := color.NRGBA{0, 255, 0, 255}
	grad := ggui.LinearGradient(0, ggui.Stops(red, blue)...)
	shadow := ggui.ShadowStyle{Offset: ggui.Pt(2, 3), Blur: 6, Spread: 1, Color: green}

	w := widget.Text("Hero").Size(28).Gradient(grad).Outline(3, green).Shadow(shadow)
	empty := widget.Text("").Size(28).Gradient(grad).Outline(3, green).Shadow(shadow)
	multiPass := widget.Text("Wide").Size(28).Outline(16, red).Shadow(ggui.ShadowStyle{Spread: 14, Blur: 18, Color: blue})
	badNums := widget.Text("Bad").Size(20).
		Outline(math.NaN(), red).
		Shadow(ggui.ShadowStyle{Offset: ggui.Pt(math.Inf(1), 0), Blur: math.NaN(), Color: red})
	rot := widget.Text("Rot").Size(24).Gradient(grad).Outline(2, green).Shadow(shadow)

	root := widget.Column(
		w,
		empty,
		multiPass,
		badNums,
		ggui.FromFuncs(
			func(c ggui.Constraints, env ggui.Env) ggui.Size { return rot.Layout(c, env) },
			func(dst *ggui.Canvas, r ggui.Rect) { rot.PaintRotated(dst, r, math.Pi/4) },
		),
	)

	p := ggui.NewProbe(root, ggui.Sz(320, 240)).Strict()
	defer p.Close()
	p.Frame()

	// Also exercise the non-nil Image draw path (including multi-pass dilation
	// and rotated effects) against an offscreen ggfx.Image.
	img := ggfx.NewImage(320, 240)
	defer img.Deallocate()
	pImg := ggui.NewProbe(root, ggui.Sz(320, 240))
	defer pImg.Close()
	pImg.RenderTo(img)
	pImg.Frame()

	// Calling setters with equal values must not trigger extra layouts.
	before := reactive.LayoutGen()
	w.Gradient(grad).Outline(3, green).Shadow(shadow)
	if reactive.LayoutGen() != before {
		t.Fatal("setting identical effects should not mark widget dirty")
	}

	// Clearing effects must mark dirty and cleanly paint back to solid text.
	w.Gradient(ggui.Gradient{}).Outline(0, red).Shadow(ggui.ShadowStyle{})
	p.Frame()
	if _, ok := p.FindText("Hero"); !ok {
		t.Fatal("Hero text missing from semantics after clearing effects")
	}
	p.AssertCleanClose(t)
}

func TestSelectableTextAndRichTextSpanEffectsHeadless(t *testing.T) {
	t.Parallel()
	key := ggui.NewEnvKey[color.Color]("span-fx-color")
	dyn := testEnvColor{key: key, fallback: color.NRGBA{255, 0, 0, 255}}
	themeCol := ggui.State[color.Color](color.NRGBA{255, 0, 0, 255})
	useFX := ggui.State(true)

	grad := ggui.LinearGradient(0, ggui.Stops(dyn, color.NRGBA{0, 0, 255, 255})...)
	sel := widget.Text("Selectable FX").Size(24).Selectable().
		Gradient(grad).
		Outline(2, dyn).
		Shadow(ggui.ShadowStyle{Blur: 8, Color: dyn})

	makeSpans := func(withFX bool) []widget.TextSpan {
		sp := widget.Span("Accent").Underline().Strike()
		if withFX {
			sp = sp.Gradient(grad).Outline(2, dyn).Shadow(ggui.ShadowStyle{Offset: ggui.Pt(2, 2), Blur: 4, Color: dyn})
		}
		return []widget.TextSpan{
			widget.Span("Plain "),
			sp,
			widget.Span(" Tail"),
		}
	}
	rich := widget.RichText(makeSpans(true)...).Size(22).Selectable()

	p := ggui.NewProbe(ggui.WithEnv(func(e ggui.Env) ggui.Env {
		return e.With(key, reactive.Get(themeCol))
	}, ggui.Reactive(func() ggui.Widget {
		rich.Spans(makeSpans(reactive.Get(useFX))...)
		return widget.Column(sel, rich)
	})), ggui.Sz(320, 160)).Strict()
	defer p.Close()
	p.Frame()

	// Selectable Text must remain selectable when effects are attached.
	node, ok := p.Semantics().Find(ggui.RoleText, "Selectable FX")
	if !ok {
		t.Fatalf("Selectable FX missing from semantics:\n%s", p.Semantics())
	}
	p.Click(node.Rect.Center())
	p.Key("cmd+a")
	p.Frame()

	// Flipping only the EnvColor value must re-resolve effects without panic.
	reactive.Set(themeCol, color.Color(color.NRGBA{0, 200, 0, 255}))
	p.Frame()

	// Toggling only span effects (identical span text/style) must invalidate runsValid cleanly.
	reactive.Set(useFX, false)
	p.Frame()
	if got := rich.Text(); got != "Plain Accent Tail" {
		t.Fatalf("rich.Text() = %q, want %q", got, "Plain Accent Tail")
	}
	p.AssertCleanClose(t)
}
