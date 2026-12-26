package ui

import (
	"image/color"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/layout"
	"github.com/ironpark/ggui/ui/theme"
)

func benchmarkMenuFixture() *MenuWidget {
	return Menu("File",
		MenuLabel("Document"),
		MenuItem("New", nil).Shortcut("cmd+n"),
		MenuItem("Open", nil).Shortcut("cmd+o"),
		MenuSeparator(),
		Submenu("Share",
			MenuItem("Email", nil),
			MenuItem("Copy Link", nil),
		),
		MenuItem("Quit", nil).Shortcut("cmd+q"),
	)
}

func TestMenuChromeZeroAllocs(t *testing.T) {
	m := benchmarkMenuFixture()
	defaultEnv := theme.Default().Apply(ggui.Env{})
	darkEnv := theme.Dark().Apply(ggui.Env{})
	inverted := (theme.Config{MenuColor: theme.MenuColorInverted}).Light()
	invertedEnv := inverted.Apply(ggui.Env{})

	cases := []struct {
		name string
		th   *theme.Theme
	}{
		{"default", themeOf(defaultEnv)},
		{"dark", themeOf(darkEnv)},
		{"inverted", themeOf(invertedEnv)},
		{"nil", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Warm up BoxWidget decoration/extra slices and theme.Fade cache.
			m.chrome(tc.th)
			allocs := testing.AllocsPerRun(100, func() {
				_ = m.chrome(tc.th)
			})
			if allocs != 0 {
				t.Fatalf("MenuWidget.chrome(%s) allocated %v allocs/op, want 0", tc.name, allocs)
			}
		})
	}
}

func TestMenuChromeAppliesMenuThemeWithoutMutatingSource(t *testing.T) {
	t.Parallel()
	cfg := theme.Config{Preset: theme.Preset{Accent: theme.AccentBlue}, MenuColor: theme.MenuColorInverted}
	light := cfg.Light()
	dark := cfg.Dark()
	lightBefore := light.Clone()
	menuBefore := light.Menu()

	env := light.Apply(ggui.Env{})
	borrowed := themeOf(env)

	m := benchmarkMenuFixture()
	panel := m.chrome(borrowed)
	if panel != m.panel {
		t.Fatal("chrome did not return the menu's panel")
	}
	if m.theme != borrowed {
		t.Fatal("chrome did not retain the borrowed outer theme")
	}
	gotMenu := borrowed.InternalMenu(widgetseal.Borrow())
	if !gotMenu.Equal(dark) || gotMenu.Popover != dark.Popover {
		t.Fatalf("InternalMenu on inverted light theme got Popover=%v, want dark %v", gotMenu.Popover, dark.Popover)
	}
	// Non-fit dropdown takes menuTheme.MenuWidth when width is unset.
	sz := panel.Layout(ggui.Loose(ggui.Sz(600, 400)), theme.MenuEnv(env))
	if sz.W != dark.MenuWidth {
		t.Fatalf("default menu panel width = %v, want MenuWidth %v", sz.W, dark.MenuWidth)
	}
	// Custom derived MenuWidth flows through chrome without cloning.
	wideTheme := theme.Default().Derive(func(tk *theme.Tokens) {
		tk.MenuWidth = layout.Px(280)
	})
	wideEnv := wideTheme.Apply(ggui.Env{})
	sz = m.chrome(themeOf(wideEnv)).Layout(ggui.Loose(ggui.Sz(600, 400)), wideEnv)
	if sz.W != 280 {
		t.Fatalf("derived MenuWidth panel width = %v, want 280", sz.W)
	}
	// Explicit MenuWidget.Width overrides theme.MenuWidth.
	m.Width(312)
	sz = m.chrome(borrowed).Layout(ggui.Loose(ggui.Sz(600, 400)), theme.MenuEnv(env))
	if sz.W != 312 {
		t.Fatalf("explicit Width panel width = %v, want 312", sz.W)
	}
	// nil theme falls back cleanly to Default without panicking.
	mNil := benchmarkMenuFixture()
	mNil.chrome(nil)
	if mNil.theme == nil || !mNil.theme.Equal(theme.Default()) {
		t.Fatal("chrome(nil) did not fall back to default theme")
	}
	// Source themes and inverted menu must remain untouched.
	if !light.Equal(lightBefore) || !borrowed.Equal(lightBefore) {
		t.Fatal("chrome mutated the outer light theme")
	}
	if !light.Menu().Equal(menuBefore) || !borrowed.Menu().Equal(menuBefore) {
		t.Fatal("chrome mutated the inverted menu theme")
	}
	// Mutating a Menu() clone must not affect subsequent chrome calls.
	mut := borrowed.Menu()
	mut.Popover = color.NRGBA{0xff, 0, 0, 0xff}
	mut.MenuWidth = 999
	if got := borrowed.InternalMenu(widgetseal.Borrow()); got.Popover != dark.Popover || got.MenuWidth != dark.MenuWidth {
		t.Fatal("mutating Menu() clone affected InternalMenu")
	}
}

func BenchmarkMenuChromeDefault(b *testing.B) {
	m := benchmarkMenuFixture()
	env := theme.Default().Apply(ggui.Env{})
	t := themeOf(env)
	m.chrome(t)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		m.chrome(t)
	}
}

func BenchmarkMenuChromeInverted(b *testing.B) {
	m := benchmarkMenuFixture()
	inv := (theme.Config{MenuColor: theme.MenuColorInverted}).Light()
	env := inv.Apply(ggui.Env{})
	t := themeOf(env)
	m.chrome(t)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		m.chrome(t)
	}
}

func BenchmarkMenuLayoutClosedDefault(b *testing.B) {
	m := benchmarkMenuFixture()
	env := theme.Default().Apply(ggui.Env{})
	c := ggui.Loose(ggui.Sz(400, 300))
	m.Layout(c, env)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		m.Layout(c, env)
	}
}

func BenchmarkMenuLayoutClosedInverted(b *testing.B) {
	m := benchmarkMenuFixture()
	inv := (theme.Config{MenuColor: theme.MenuColorInverted}).Light()
	env := inv.Apply(ggui.Env{})
	c := ggui.Loose(ggui.Sz(400, 300))
	m.Layout(c, env)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		m.Layout(c, env)
	}
}

func BenchmarkMenuLayoutAndPaintOpenDefault(b *testing.B) {
	m := benchmarkMenuFixture()
	m.popup.Show()
	p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, m), ggui.Sz(400, 300))
	defer p.Close()
	p.Frame()
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		p.Frame()
	}
}

func BenchmarkMenuLayoutAndPaintOpenInverted(b *testing.B) {
	m := benchmarkMenuFixture()
	m.popup.Show()
	inv := (theme.Config{MenuColor: theme.MenuColorInverted}).Light()
	p := ggui.NewProbe(theme.ProvideStatic(inv, ggui.Provide(ggui.ReducedMotionKey, true, m)), ggui.Sz(400, 300))
	defer p.Close()
	p.Frame()
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		p.Frame()
	}
}
