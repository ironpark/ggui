package theme

import (
	"image/color"
	"math"
	"sync"
	"testing"

	"github.com/ironpark/ggui"
)

type customEnvColor struct {
	key ggui.EnvKey[color.Color]
}

func (c customEnvColor) Resolve(env ggui.Env) color.Color {
	if v, ok := env.Get(c.key); ok {
		return v
	}
	return color.RGBA{R: 1, G: 2, B: 3, A: 255}
}

func (c customEnvColor) RGBA() (r, g, b, a uint32) { return 0, 0, 0, 0 }

// A Var with a fallback paints the theme's color by its name where the
// theme has one, and the fallback, faded as the color would be, where it
// has none; a fallback that is a token is the same theme's.
func TestOrStandsInForAColorTheThemeLacks(t *testing.T) {
	own := color.RGBA{R: 0x10, G: 0x20, B: 0x30, A: 0xff}
	fallback := color.RGBA{R: 0xff, A: 0xff}
	bare := Default()
	made := bare.Set(CSSColor("brand"), color.Color(own))
	brand := Var("brand").Or(fallback)
	if got := brand.In(made); got != color.Color(own) {
		t.Fatalf("under a theme with the color: %v", got)
	}
	if got := brand.In(bare); got != color.Color(fallback) {
		t.Fatalf("under one without: %v", got)
	}
	if got := Var("brand").In(bare); got != nil {
		t.Fatalf("with no fallback: %v", got)
	}
	if got, want := Var("brand").Or(Primary).In(bare), Primary.In(bare); got != want {
		t.Fatalf("a token's fallback is %v, not the theme's %v", got, want)
	}
	if got := brand.Alpha(.5).In(bare); got == color.Color(fallback) || got == nil {
		t.Fatalf("faded, the fallback is %v", got)
	}
	// Any ggui.EnvColor fallback resolves against the Env (and Theme).
	k := ggui.NewEnvKey[color.Color]("test-custom-fallback")
	envColor := color.RGBA{R: 0x44, G: 0x55, B: 0x66, A: 0xff}
	env := bare.Apply(ggui.Env{}).With(k, color.Color(envColor))
	if got := Var("brand").Or(customEnvColor{key: k}).Resolve(env); got != color.Color(envColor) {
		t.Fatalf("custom EnvColor fallback resolved to %v, want %v", got, envColor)
	}
	mixFb := Mix(Primary, Bg, 0.5)
	if got, want := Var("brand").Or(mixFb).Resolve(env), ggui.ResolveColor(mixFb, env); got != want {
		t.Fatalf("mixed fallback resolved to %v, want %v", got, want)
	}
}

func TestFadeNaNAndInternCache(t *testing.T) {
	var base color.Color = color.RGBA{R: 100, G: 150, B: 200, A: 255}
	got := Fade(base, math.NaN())
	r, g, b, a := got.RGBA()
	if r != 0 || g != 0 || b != 0 || a != 0 {
		t.Fatalf("Fade(base, NaN) = (%d,%d,%d,%d), want transparent", r, g, b, a)
	}
	static := Fade(base, 0.5)
	// Churn through hundreds of opacities while keeping static warm.
	for i := range 768 {
		_ = Fade(base, 0.01+float64(i)*0.0001)
		if i%64 == 0 {
			_ = Fade(base, 0.5)
		}
	}
	// A warm static color should still hit the cache (zero allocs).
	if allocs := testing.AllocsPerRun(20, func() {
		if Fade(base, 0.5) != static {
			t.Fatal("faded color mismatch")
		}
	}); allocs != 0 {
		t.Fatalf("warm Fade allocated %v times after opacity churn, want 0", allocs)
	}

	// Slightly different float alphas quantizing to identical 8-bit RGBA share the same slot (0 allocs).
	if allocs := testing.AllocsPerRun(20, func() {
		if Fade(base, 0.500001) != static {
			t.Fatal("quantized Fade mismatch")
		}
	}); allocs != 0 {
		t.Fatalf("quantized Fade allocated %v times, want 0", allocs)
	}

	// Mix shares the same intern table and allocates 0 on warm hits.
	var dst color.Color = color.RGBA{R: 20, G: 40, B: 60, A: 255}
	mixed := Mix(base, dst, 0.25)
	if _, ok := mixed.(color.RGBA); !ok {
		t.Fatalf("Mix returned %T, want color.RGBA", mixed)
	}
	if allocs := testing.AllocsPerRun(20, func() {
		if Mix(base, dst, 0.25) != mixed {
			t.Fatal("mixed color mismatch")
		}
	}); allocs != 0 {
		t.Fatalf("warm Mix allocated %v times, want 0", allocs)
	}

	// Concurrent Fade and Mix access must be race-free and exact.
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := range 200 {
				alpha := float64((i+id*7)%100) / 100.0
				c1 := Fade(base, alpha)
				c2 := Mix(base, dst, alpha)
				if c1 == nil || c2 == nil {
					t.Errorf("nil color for alpha=%v", alpha)
					return
				}
			}
		}(g)
	}
	wg.Wait()
}

func BenchmarkFadeHit(b *testing.B) {
	var base color.Color = color.RGBA{R: 100, G: 150, B: 200, A: 255}
	_ = Fade(base, 0.5)
	b.ReportAllocs()
	for b.Loop() {
		if Fade(base, 0.5) == nil {
			b.Fatal("nil")
		}
	}
}

func BenchmarkMixHit(b *testing.B) {
	var a color.Color = color.RGBA{R: 100, G: 150, B: 200, A: 255}
	var c color.Color = color.RGBA{R: 20, G: 40, B: 60, A: 255}
	_ = Mix(a, c, 0.25)
	b.ReportAllocs()
	for b.Loop() {
		if Mix(a, c, 0.25) == nil {
			b.Fatal("nil")
		}
	}
}

func BenchmarkFadeParallel(b *testing.B) {
	var base color.Color = color.RGBA{R: 100, G: 150, B: 200, A: 255}
	_ = Fade(base, 0.5)
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			if Fade(base, 0.5) == nil {
				b.Fatal("nil")
			}
		}
	})
}
