package ui

import (
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

func TestBaseNovaControlGeometry(t *testing.T) {
	t.Parallel()
	for _, th := range []*theme.Theme{theme.Default(), theme.Dark(), (theme.Preset{}).Light(), (theme.Preset{}).Dark()} {
		env := th.Apply(ggui.Env{})
		c := ggui.Loose(ggui.Sz(500, 200))
		for _, tc := range []struct {
			text, icon *ButtonSizeVariant
			height     float64
		}{
			{ButtonExtraSmall, ButtonIconExtraSmall, 24}, {ButtonSmall, ButtonIconSmall, 28}, {ButtonDefault, ButtonIcon, 32}, {ButtonLarge, ButtonIconLarge, 36},
		} {
			text := Button("Action", nil).Size(tc.text).Layout(c, env)
			icon := ButtonWith(Icon(icons.Plus), nil).Size(tc.icon).Layout(c, env)
			if text.H != tc.height || icon != ggui.Sz(tc.height, tc.height) {
				t.Errorf("%s: text=%v icon=%v, want height %v", tc.text, text, icon, tc.height)
			}
		}
		if size := TextField(ggui.State("")).Layout(c, env); size.H != 32 {
			t.Errorf("input height=%v", size.H)
		}
		if size := Badge("New").Layout(c, env); size.H != 20 {
			t.Errorf("badge height=%v", size.H)
		}
		if size := Switch(ggui.State(false), "").Layout(c, env); size != ggui.Sz(32, 18.4) {
			t.Errorf("switch=%v", size)
		}
		largeText := Button("Readable", nil).Layout(c, env.With(ggui.TextScaleKey, 2.0))
		if largeText.H <= 32 {
			t.Fatalf("text scaling clipped to default height: %v", largeText)
		}
	}
}

func TestBaseNovaModalCloseAction(t *testing.T) {
	t.Parallel()
	for _, sheet := range []bool{false, true} {
		open := ggui.State(true)
		var ov ggui.Overlay = Dialog("", widget.Text("Body"))
		if sheet {
			ov = Sheet(SheetRight, widget.Text("Body"))
		}
		p := ggui.NewProbe(ggui.Component(func(b ggui.Build) ggui.Widget {
			b.Present(open, ov)
			return ggui.Empty()
		}), ggui.Sz(800, 600))
		p.Frame()
		p.Tap("Close")
		if reactive.Get(open) {
			t.Errorf("sheet=%v: close action left modal open", sheet)
		}
		p.Close()
	}
}
