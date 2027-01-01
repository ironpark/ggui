package theme_test

import (
	"image/color"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui/theme"
)

// A token Set on a theme whose menus are drawn in another is there in the
// menus too, and in neither of the theme it was derived from.
func TestSetReachesTheMenuTheme(t *testing.T) {
	t.Parallel()
	key := ggui.NewEnvKey[int]("test token")
	base := theme.Config{MenuColor: theme.MenuColorInverted}.Light()
	th := base.Set(key, 7)
	if v, ok := th.Menu().Get(key); !ok || v != 7 {
		t.Fatalf("the menu theme has %v, %v, want 7", v, ok)
	}
	if _, ok := base.Menu().Get(key); ok {
		t.Fatal("Set changed the menu theme of the theme it was called on")
	}
	if th.Menu().Popover == th.Popover {
		t.Fatal("the menus are no longer inverted")
	}
}

func TestWithMenuTokenOrder(t *testing.T) {
	t.Parallel()
	key := ggui.NewEnvKey[int]("menu token")
	override := func(m *theme.Theme) *theme.Theme { return m.Set(key, 2) }
	for _, base := range []*theme.Theme{
		theme.Default(), theme.Config{MenuColor: theme.MenuColorInverted}.Light(),
	} {
		th := base.Set(key, 1).WithMenu(override)
		if got, _ := th.Get(key); got != 1 {
			t.Fatalf("WithMenu changed the page token to %d", got)
		}
		if got, _ := th.Menu().Get(key); got != 2 {
			t.Fatalf("WithMenu after Set gave the menu %d, want 2", got)
		}
		if got, _ := th.Set(key, 3).Menu().Get(key); got != 3 {
			t.Fatalf("Set after WithMenu gave the menu %d, want 3", got)
		}
	}
}

func TestMenuColorPolarity(t *testing.T) {
	t.Parallel()
	cfg := theme.Config{MenuColor: theme.MenuColorInverted}
	light, dark := cfg.Light(), cfg.Dark()
	brand := color.RGBA{R: 123, A: 255}
	custom := theme.Var("menu-warning")
	th := light.SetColor(theme.Primary, brand).SetColor(custom, brand)
	if th.Primary != brand || th.Menu().Primary != dark.Primary {
		t.Fatal("built-in color did not preserve the inverted menu palette")
	}
	if got := custom.Resolve(th.Menu().Apply(ggui.Env{})); got != brand {
		t.Fatalf("custom color on inverted menu = %v, want %v", got, brand)
	}
	if got := dark.SetColor(theme.Primary, brand).Menu().Primary; got != brand {
		t.Fatal("MenuColorInverted separated an already dark theme's menu")
	}
	th = th.WithMenu(func(m *theme.Theme) *theme.Theme {
		return m.SetColor(theme.Primary, color.White).SetColor(custom, color.Black)
	}).SetColor(theme.Primary, color.Black).SetColor(custom, brand)
	if m := th.Menu(); m.Primary != color.White || custom.Resolve(m.Apply(ggui.Env{})) != brand {
		t.Fatal("only the custom color should propagate after WithMenu")
	}
}

func TestWithMenuCopiesAndResolves(t *testing.T) {
	t.Parallel()
	base := theme.Config{MenuColor: theme.MenuColorInverted}.Light()
	before := base.Menu()
	result := theme.Config{MenuColor: theme.MenuColorInverted}.Light()
	result.Radius = 20
	result.RadiusSm = 0
	th := base.WithMenu(func(m *theme.Theme) *theme.Theme {
		if !m.Equal(before) {
			t.Fatal("WithMenu did not start with the current menu")
		}
		m.Radius = 50
		return result
	})
	result.Radius = 99
	menu := th.Menu()
	if !base.Menu().Equal(before) || menu.Radius != 20 || menu.RadiusSm != 16 {
		t.Fatal("WithMenu must isolate the input and resolve a copy of the result")
	}
	if !menu.Equal(menu.Menu()) || result.Equal(result.Menu()) {
		t.Fatal("WithMenu must drop nested menus only on its own copy")
	}
	for _, copy := range []*theme.Theme{
		base.WithMenu(nil),
		base.WithMenu(func(m *theme.Theme) *theme.Theme { m.Radius = 50; return nil }),
	} {
		if copy == base || !copy.Equal(base) {
			t.Fatal("nil callback or result must return an unchanged copy")
		}
	}
}
