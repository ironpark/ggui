package pixeltest_test

import (
	"image/color"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/icons/facet"
	"github.com/ironpark/ggui/widget"
)

// A duotone icon draws its shade in the color ToneKey or Tone gives it, and
// in its own color without one.
func TestADuotoneIconDrawsItsSecondLayerInItsTone(t *testing.T) {
	red, blue, green := color.NRGBA{R: 255, A: 255}, color.NRGBA{B: 255, A: 255}, color.NRGBA{G: 255, A: 255}
	p := ggui.NewWindowProbe(func() ggui.Widget {
		icon := func() *icons.Widget { return facet.Stop.With(facet.Duotone).Size(48).Color(red) }
		return widget.Row(icon(), icon().Tone(blue), ggui.Provide(icons.ToneKey, color.Color(green), icon()),
			facet.Stop.With(facet.Outline).Size(48).Color(red).Tone(blue))
	}, ggui.Sz(192, 48))
	defer p.Close()
	for range 3 {
		p.Step(refresh)
	}
	screen := p.Screen()
	scale := float64(screen.Bounds().Dx()) / 192
	at := func(x, y float64) color.RGBA {
		return color.RGBAModel.Convert(screen.At(int(x*scale), int(y*scale))).(color.RGBA)
	}
	near := func(a, b color.RGBA) bool {
		d := func(x, y uint8) int { return max(int(x), int(y)) - min(int(x), int(y)) }
		return max(d(a.R, b.R), d(a.G, b.G), d(a.B, b.B)) <= 4
	}
	// On white: its own color at Duotone's Tone, the two tones, and nothing.
	for n, shade := range []color.RGBA{{255, 166, 166, 255}, {0, 0, 255, 255}, {0, 255, 0, 255}, {255, 255, 255, 255}} {
		x := float64(48 * n)
		if c := at(x+9, 24); !near(c, color.RGBA{255, 0, 0, 255}) {
			t.Errorf("icon %d: its line is %v, want red", n, c)
		}
		if c := at(x+16, 32); !near(c, shade) {
			t.Errorf("icon %d: its shade is %v, want %v", n, c, shade)
		}
	}
}
