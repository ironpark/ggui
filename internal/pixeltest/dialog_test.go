package pixeltest_test

import (
	"image/color"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/dev/uitest"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

type dialogEnvColor struct {
	key      ggui.EnvKey[color.Color]
	fallback color.Color
}

func (c dialogEnvColor) RGBA() (uint32, uint32, uint32, uint32) {
	if c.fallback == nil {
		return 0, 0, 0, 0
	}
	return c.fallback.RGBA()
}

func (c dialogEnvColor) Resolve(env ggui.Env) color.Color {
	if v, ok := env.Get(c.key); ok && v != nil {
		return v
	}
	return c.fallback
}

func TestDialogScrimPixelsAndDynamicEnvColor(t *testing.T) {
	size := ggui.Sz(480, 320)
	white := color.NRGBA{255, 255, 255, 255}
	red := color.NRGBA{255, 0, 0, 255}
	green := color.NRGBA{0, 255, 0, 255}

	t.Run("custom scrim paints backdrop", func(t *testing.T) {
		open := ggui.State(true)
		p := ggui.NewProbe(ggui.Component(func(b ggui.Build) ggui.Widget {
			b.Present(open, ui.Dialog("Title", widget.Text("Body")).Scrim(red))
			return widget.Box(ggui.Empty()).Size(size.W, size.H).Fill(white)
		}), size)
		defer p.Close()
		img := uitest.Render(p, size, 1)
		got := img.RGBAAt(6, 6)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Fatalf("corner pixel = %v, want opaque red scrim", got)
		}
	})

	for _, tc := range []struct {
		name  string
		scrim color.Color
	}{
		{"nil scrim omits fill", nil},
		{"transparent scrim omits fill", color.Transparent},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ggui.State(true)
			p := ggui.NewProbe(ggui.Component(func(b ggui.Build) ggui.Widget {
				b.Present(open, ui.Dialog("Title", widget.Text("Body")).Scrim(tc.scrim))
				return widget.Box(ggui.Empty()).Size(size.W, size.H).Fill(white)
			}), size)
			defer p.Close()
			img := uitest.Render(p, size, 1)
			got := img.RGBAAt(6, 6)
			if got.R < 245 || got.G < 245 || got.B < 245 || got.A < 245 {
				t.Fatalf("corner pixel = %v, want untouched white background", got)
			}
			// Clicking the transparent backdrop must still dismiss when Dismissible is true.
			p.Click(ggui.Pt(6, 6))
			p.Frame()
			if reactive.Peek(open) {
				t.Fatal("dialog did not dismiss on transparent backdrop click")
			}
		})
	}

	t.Run("dynamic EnvColor scrim updates on env change", func(t *testing.T) {
		key := ggui.NewEnvKey[color.Color]("pixel-dialog-scrim")
		dyn := dialogEnvColor{key: key, fallback: red}
		scrimState := ggui.State[color.Color](red)
		open := ggui.State(true)
		p := ggui.NewProbe(ggui.WithEnv(func(e ggui.Env) ggui.Env {
			return e.With(key, reactive.Get(scrimState))
		}, ggui.Component(func(b ggui.Build) ggui.Widget {
			b.Present(open, ui.Dialog("Title", widget.Text("Body")).Scrim(dyn))
			return widget.Box(ggui.Empty()).Size(size.W, size.H).Fill(white)
		})), size)
		defer p.Close()

		img1 := uitest.Render(p, size, 1)
		if got := img1.RGBAAt(6, 6); got.R < 240 || got.G > 15 {
			t.Fatalf("initial scrim pixel = %v, want red", got)
		}
		reactive.Set(scrimState, color.Color(green))
		img2 := uitest.Render(p, size, 1)
		if got := img2.RGBAAt(6, 6); got.G < 240 || got.R > 15 {
			t.Fatalf("updated scrim pixel = %v, want green", got)
		}
	})
}

func TestDialogCustomHeaderPixels(t *testing.T) {
	size := ggui.Sz(480, 320)
	blue := color.NRGBA{0, 64, 255, 255}
	open := ggui.State(true)
	p := ggui.NewProbe(ggui.Component(func(b ggui.Build) ggui.Widget {
		hdr := widget.Box(widget.Text("Banner")).Size(180, 36).Fill(blue)
		b.Present(open, ui.Dialog("Hidden Title", widget.Text("Body")).Header(hdr).CloseButton(false))
		return widget.EmptyBox().Size(size.W, size.H)
	}), size)
	defer p.Close()

	img := uitest.Render(p, size, 1)
	bluePx := 0
	for y := range img.Bounds().Dy() {
		for x := range img.Bounds().Dx() {
			c := img.RGBAAt(x, y)
			if c.B > 200 && c.R < 30 && c.G < 90 && c.A > 200 {
				bluePx++
			}
		}
	}
	if bluePx < 1000 {
		t.Fatalf("custom header blue pixels = %d, want rendered header banner", bluePx)
	}
}
