package ui

import (
	"fmt"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// Regression tests for #48: an overlay or toast presented from Probe.Do takes
// the theme the root provides, as one presented from a tap or Port.Post does.

func hexOf(t theme.Theme) string {
	r, g, b, _ := t.Bg.RGBA()
	return fmt.Sprintf("#%02x%02x%02x", r>>8, g>>8, b>>8)
}

func themeRecorder(got *string) ggui.Overlay {
	return ggui.NewOverlay(ggui.OverlaySpec{Layer: ggui.LayerNotice, Build: func(func()) ggui.Widget {
		return ggui.Leaf(func(lc *ggui.Layout, _ ggui.Constraints) ggui.Size {
			*got = hexOf(theme.Of(lc.Env()))
			return ggui.Sz(10, 10)
		}, nil)
	}})
}

func TestProbeDoOverlayTakesRootTheme(t *testing.T) {
	t.Parallel()
	dark := theme.Preset{Base: theme.BaseZinc, Accent: theme.AccentBlue}.Dark()
	light := theme.Preset{Base: theme.BaseZinc, Accent: theme.AccentBlue}.Light()
	want := hexOf(*dark.Resolve())
	if want == hexOf(*light.Resolve()) {
		t.Fatal("dark and light presets share a background")
	}

	var got string
	notice := themeRecorder(&got)
	show := func(u ggui.UI) { u.Present(notice) }
	cases := []struct {
		name  string
		frame bool // lay the root out before presenting
		show  func(p *ggui.Probe)
	}{
		{"tap", true, func(p *ggui.Probe) { p.Tap("show") }},
		{"Port.Post", true, func(p *ggui.Probe) { p.Port().Post(show) }},
		{"Probe.Do", true, func(p *ggui.Probe) { p.Do(show) }},
		{"Probe.Do before first frame", false, func(p *ggui.Probe) { p.Do(show) }},
	}
	for _, tc := range cases {
		got = ""
		p := ggui.NewProbe(theme.ProvideStatic(dark, widget.Column(Button("show", show))), ggui.Sz(600, 400))
		if tc.frame {
			p.Frame()
		}
		tc.show(p)
		p.Frame()
		p.Frame()
		if got != want {
			t.Errorf("%s: overlay Bg = %s, want the root theme's %s", tc.name, got, want)
		}
		p.Close()
	}
}

func TestProbeDoOverlayFollowsReactiveRootTheme(t *testing.T) {
	t.Parallel()
	dark := theme.Preset{Base: theme.BaseZinc, Accent: theme.AccentBlue}.Dark()
	light := theme.Preset{Base: theme.BaseZinc, Accent: theme.AccentBlue}.Light()
	current := ggui.State(dark)

	var got string
	p := ggui.NewProbe(theme.Provide(current, widget.EmptyBox().Size(100, 100)), ggui.Sz(600, 400))
	defer p.Close()
	p.Frame()
	p.Do(func(u ggui.UI) { u.Present(themeRecorder(&got)) })
	p.Frame()
	if want := hexOf(*dark.Resolve()); got != want {
		t.Fatalf("overlay Bg = %s, want dark %s", got, want)
	}
	p.Set(current, light)
	p.Frame()
	p.Frame()
	if want := hexOf(*light.Resolve()); got != want {
		t.Fatalf("after the root theme changed, overlay Bg = %s, want light %s", got, want)
	}
}

// A toast lays its card out with the theme's spacing, so a root theme with
// a wider Space gives a taller card: the card's height shows which theme
// the toast was laid out under.
func TestProbeDoToastTakesRootTheme(t *testing.T) {
	t.Parallel()
	roomy := theme.Preset{Base: theme.BaseZinc, Accent: theme.AccentBlue}.Dark()
	roomy.Space *= 3

	height := func(root bool, show func(p *ggui.Probe, fn ggui.Action)) float64 {
		var child ggui.Widget = widget.Column(Button("show", func(u ggui.UI) { Toast("Saved", "").Duration(0).Show(u) }))
		if root {
			child = theme.ProvideStatic(roomy, child)
		}
		p := ggui.NewProbe(child, ggui.Sz(600, 400))
		defer p.Close()
		p.Frame()
		show(p, func(u ggui.UI) { Toast("Saved", "").Duration(0).Show(u) })
		p.Frame()
		p.Frame()
		return toastRect(t, p, "Saved").Size.H
	}
	tap := func(p *ggui.Probe, _ ggui.Action) { p.Tap("show") }
	post := func(p *ggui.Probe, fn ggui.Action) { p.Port().Post(fn) }
	do := func(p *ggui.Probe, fn ggui.Action) { p.Do(fn) }

	plain := height(false, do)
	want := height(true, tap)
	if want <= plain {
		t.Fatalf("roomy theme card height %v, want taller than the default's %v", want, plain)
	}
	if got := height(true, post); got != want {
		t.Errorf("Port.Post toast height = %v, want %v", got, want)
	}
	if got := height(true, do); got != want {
		t.Errorf("Probe.Do toast height = %v, want the root theme's %v (default theme gives %v)", got, want, plain)
	}
}
