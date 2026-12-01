package theme_test

import (
	"image/color"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui/theme"
)

func same(a, b color.Color) bool {
	ar, ag, ab, aa := a.RGBA()
	br, bg, bb, ba := b.RGBA()
	return ar>>8 == br>>8 && ag>>8 == bg>>8 && ab>>8 == bb>>8 && aa>>8 == ba>>8
}

// A token is the color of the theme it is resolved under: a field, a field
// with no CSS variable, a variable an app added, and any of them faded.
func TestColorResolvesUnderItsTheme(t *testing.T) {
	light, dark := theme.Default().Resolve(), theme.Dark().Resolve()
	warning := color.RGBA{200, 150, 0, 255}
	dark = dark.Set(theme.CSSColor("warning"), color.Color(warning))
	light.Chart[1] = color.RGBA{10, 20, 30, 255}
	for _, tc := range []struct {
		token theme.Color
		in    *theme.Theme
		want  color.Color
	}{
		{theme.Primary, light, light.Primary},
		{theme.Primary, dark, dark.Primary},
		{theme.MutedFg, dark, dark.MutedFg},
		{theme.Selection, dark, dark.Selection},
		{theme.Var("chart-2"), light, light.Chart[1]},
		{theme.Var("warning"), dark, warning},
		{theme.Primary.Alpha(.5), dark, theme.Fade(dark.Primary, .5)},
		{theme.Primary.Alpha(.5).Alpha(.5), dark, theme.Fade(dark.Primary, .25)},
	} {
		if got := tc.token.In(tc.in); !same(got, tc.want) {
			t.Errorf("%v: got %v, want %v", tc.token, got, tc.want)
		}
	}
	if got := theme.Var("warning").In(light); got != nil {
		t.Errorf("a variable the theme lacks gave %v", got)
	}
	if theme.Fade(theme.Primary, .5) != theme.Primary.Alpha(.5) {
		t.Error("Fade of a token is not that token at the alpha")
	}
	mixed := theme.Mix(theme.Primary, color.White, .5)
	if got, want := ggui.ResolveColor(mixed, dark.Apply(ggui.Env{})), theme.Mix(dark.Primary, color.White, .5); !same(got, want) {
		t.Errorf("Mix of a token resolved to %v, want %v", got, want)
	}
}

// A token resolves in the new theme when the theme switches, while the
// builder that used it runs once.
func TestTokensFollowAThemeSwitchWithoutARebuild(t *testing.T) {
	dark := ggui.State(false)
	builds := 0
	var seen color.Color
	p := ggui.ProbeBuilder(func() ggui.Widget {
		builds++
		return ggui.FromFuncs(func(c ggui.Constraints, env ggui.Env) ggui.Size {
			seen = ggui.ResolveColor(theme.Primary, env)
			return c.Constrain(ggui.Sz(10, 10))
		}, func(*ggui.Canvas, ggui.Rect) {})
	}, ggui.Sz(40, 40))
	defer p.Close()
	p.Setup(func() { theme.Bind(dark, theme.Dark(), theme.Default()) })
	for _, d := range []bool{false, true, false} {
		dark.Set(d)
		p.Frame()
		want := theme.Default().Primary
		if d {
			want = theme.Dark().Primary
		}
		if !same(seen, want) {
			t.Errorf("dark=%v: resolved to %v, want %v", d, seen, want)
		}
	}
	if builds != 1 {
		t.Errorf("built %d times, want 1", builds)
	}
}

// A token is resolved for every fill and stroke a frame paints, so reading
// one must not copy the theme to the heap.
func TestColorInDoesNotAllocate(t *testing.T) {
	th := theme.Default().Resolve()
	if allocs := testing.AllocsPerRun(100, func() { _ = theme.MutedFg.In(th) }); allocs != 0 {
		t.Errorf("Color.In allocates %v times, want 0", allocs)
	}
}
