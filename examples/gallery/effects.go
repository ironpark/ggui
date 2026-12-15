package main

import (
	"image/color"
	"math"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

// effectsDemo shows the painting effects: a card that turns and still takes
// clicks where it is drawn, gradient fills, shape clips and blurs.
func effectsDemo() ggui.Widget {
	return ggui.Component(func(ggui.Build) ggui.Widget {
		turned := ggui.State(false)
		angle := ggui.Tween(0.0, 300*time.Millisecond)
		sigma := ggui.State(3.0)
		clicks := ggui.State(0)
		red, blue, green := color.NRGBA{R: 230, G: 72, B: 72, A: 255}, color.NRGBA{R: 64, G: 110, B: 230, A: 255}, color.NRGBA{R: 52, G: 180, B: 110, A: 255}
		swatch := func(g ggui.Gradient, radius float64) ggui.Widget {
			return widget.EmptyBox().Size(72, 72).Gradient(g).Radius(radius)
		}
		stripes := widget.Row(
			widget.EmptyBox().Size(12, 72).Fill(red), widget.EmptyBox().Size(12, 72).Fill(blue),
			widget.EmptyBox().Size(12, 72).Fill(red), widget.EmptyBox().Size(12, 72).Fill(blue),
			widget.EmptyBox().Size(12, 72).Fill(red), widget.EmptyBox().Size(12, 72).Fill(blue),
		)
		return widget.Column(
			widget.Wrap(
				widget.Transform(ui.Button("Click me", func(u ggui.UI) { u.Set(clicks, u.Peek(clicks)+1) })).BindRotate(angle),
				ui.Button("Turn", func(u ggui.UI) {
					u.Set(turned, !u.Peek(turned))
					target := 0.0
					if u.Peek(turned) {
						target = math.Pi / 10
					}
					u.Set(angle, target)
				}).Outline(),
				widget.Textf("%d clicks", clicks),
			).Gap(16),
			widget.Wrap(
				swatch(ggui.LinearGradient(math.Pi/4, ggui.Stops(red, green, blue)...), 12),
				swatch(ggui.RadialGradient(ggui.Stops(color.White, blue)...), 12),
				swatch(ggui.SweepGradient(ggui.Stops(red, green, blue, red)...), 36),
				widget.ClipOval(swatch(ggui.LinearGradient(math.Pi/2, ggui.Stops(green, blue)...), 0)),
				widget.Opacity(swatch(ggui.LinearGradient(0, ggui.Stops(red, blue)...), 12), 0.5),
			).Gap(16),
			widget.Wrap(
				widget.Blur(stripes, 0).BindSigma(sigma),
				widget.Stack(stripes, widget.Padding(widget.BackdropBlur(widget.EmptyBox().Size(48, 32).Fill(color.NRGBA{R: 255, G: 255, B: 255, A: 60}).Radius(8), 4).Radius(8), 20, 12)),
				widget.Box(ui.Slider(sigma, 0, 12)).Width(160),
			).Gap(16),
		).Gap(20)
	})
}
