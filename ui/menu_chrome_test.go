package ui

import (
	"image/color"
	"testing"

	"github.com/ironpark/ggui"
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
		env  ggui.Env
	}{
		{"default", defaultEnv},
		{"dark", darkEnv},
		{"inverted", invertedEnv},
		{"zero", ggui.Env{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Warm up BoxWidget decoration/extra slices and theme.Fade cache.
			m.chrome(tc.env)
			allocs := testing.AllocsPerRun(100, func() {
				_ = m.chrome(tc.env)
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

	m := benchmarkMenuFixture()
	panel := m.chrome(env)
	if panel != m.panel {
		t.Fatal("chrome did not return the menu's panel")
	}
	if got := theme.Of(m.env); !got.Equal(lightBefore) {
		t.Fatal("chrome did not retain the outer theme env")
	}
	gotMenu := theme.MenuOf(env)
	if !gotMenu.Equal(dark) || gotMenu.Popover != dark.Popover {
		t.Fatalf("MenuOf on inverted light theme got Popover=%v, want dark %v", gotMenu.Popover, dark.Popover)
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
	sz = m.chrome(wideEnv).Layout(ggui.Loose(ggui.Sz(600, 400)), wideEnv)
	if sz.W != 280 {
		t.Fatalf("derived MenuWidth panel width = %v, want 280", sz.W)
	}
	// Explicit MenuWidget.Width overrides theme.MenuWidth.
	m.Width(312)
	sz = m.chrome(env).Layout(ggui.Loose(ggui.Sz(600, 400)), theme.MenuEnv(env))
	if sz.W != 312 {
		t.Fatalf("explicit Width panel width = %v, want 312", sz.W)
	}
	// Zero env falls back cleanly to Default without panicking.
	mZero := benchmarkMenuFixture()
	mZero.chrome(ggui.Env{})
	if got := theme.Of(mZero.env); !got.Equal(theme.Default()) {
		t.Fatal("chrome(ggui.Env{}) did not fall back to default theme")
	}
	// Source themes and inverted menu must remain untouched.
	if !light.Equal(lightBefore) || !theme.Of(env).Equal(lightBefore) {
		t.Fatal("chrome mutated the outer light theme")
	}
	if !light.Menu().Equal(menuBefore) || !theme.MenuOf(env).Equal(menuBefore) {
		t.Fatal("chrome mutated the inverted menu theme")
	}
	// Mutating a Menu() clone must not affect subsequent chrome calls.
	mut := theme.Of(env).Menu()
	mut.Popover = color.NRGBA{0xff, 0, 0, 0xff}
	mut.MenuWidth = 999
	if got := theme.MenuOf(env); got.Popover != dark.Popover || got.MenuWidth != dark.MenuWidth {
		t.Fatal("mutating Menu() clone affected MenuOf")
	}
}

func BenchmarkMenuChromeDefault(b *testing.B) {
	m := benchmarkMenuFixture()
	env := theme.Default().Apply(ggui.Env{})
	m.chrome(env)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		m.chrome(env)
	}
}

func BenchmarkMenuChromeInverted(b *testing.B) {
	m := benchmarkMenuFixture()
	inv := (theme.Config{MenuColor: theme.MenuColorInverted}).Light()
	env := inv.Apply(ggui.Env{})
	m.chrome(env)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		m.chrome(env)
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
