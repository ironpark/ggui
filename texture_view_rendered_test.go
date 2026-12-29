package ggui

import (
	"image"
	"image/color"
	"testing"

	"github.com/ironpark/ggfx"
)

// A picture of the slot's size is on the screen pixel for pixel, and one of
// another shape is where its fit puts it, over what is behind the view.
func TestRenderedTextureViewFits(t *testing.T) {
	needRenderer(t)
	red, behind := color.RGBA{R: 255, A: 255}, color.RGBA{B: 255, A: 255}
	slot := Rct(Pt(20, 10), Sz(80, 40))
	for _, scale := range []float64{1, 1.5, 2} {
		px := func(v float64) int { return int(v * scale) }
		for _, c := range []struct {
			name string
			fit  ImageFit
			size image.Point // of the picture, in device pixels
			want image.Rectangle
		}{
			{"contain, wide", FitContain, image.Pt(80, 20), image.Rect(px(20), px(20), px(100), px(40))},
			{"contain, tall", FitContain, image.Pt(20, 40), image.Rect(px(50), px(10), px(70), px(50))},
			{"cover", FitCover, image.Pt(20, 40), image.Rect(px(20), px(10), px(100), px(50))},
			{"fill", FitFill, image.Pt(20, 40), image.Rect(px(20), px(10), px(100), px(50))},
			{"none", FitNone, image.Pt(20, 10), image.Rect(px(60)-10, px(30)-5, px(60)+10, px(30)+5)},
			{"none, between pixels", FitNone, image.Pt(21, 11), image.Rect(px(60)-10, px(30)-5, px(60)+11, px(30)+6)},
			{"none, past the slot", FitNone, image.Pt(400, 400), image.Rect(px(20), px(10), px(100), px(50))},
		} {
			ctrl := NewTextureViewController(TextureViewConfig{Fit: c.fit})
			p := NewWindowProbe(func() Widget {
				return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
					c.FillRect(r, behind)
					c.Paint(TextureView(ctrl), slot)
				})
			}, Sz(240, 120))
			img := image.NewRGBA(image.Rectangle{Max: c.size})
			for i := 0; i < len(img.Pix); i += 4 {
				img.Pix[i], img.Pix[i+3] = 255, 255
			}
			stepScaled(p, scale)
			ctrl.ShowPixels(img)
			for range 3 {
				stepScaled(p, scale)
			}
			got := shownBy(p)
			wrong := 0
			blur := 0
			if c.want.Size() != c.size && c.fit != FitNone {
				blur = 1 + max(c.want.Dx()/c.size.X, c.want.Dy()/c.size.Y)
			}
			for y := range px(60) {
				for x := range px(120) {
					want := behind
					if image.Pt(x, y).In(c.want) {
						want = red
					}
					// A picture scaled up fades at its edges, as any image.
					if at := image.Pt(x, y); at.In(c.want.Inset(-blur)) && !at.In(c.want.Inset(blur)) {
						continue
					}
					if got.RGBAAt(x, y) != want {
						wrong++
					}
				}
			}
			if wrong != 0 {
				t.Errorf("scale %v, %s: %d pixels are not as they should be", scale, c.name, wrong)
			}
			p.Close()
			ctrl.Close()
		}
	}
}

// ShowPixels takes what img holds as it is called, whatever the caller does
// to it next, a part of a larger image too, and draws it unscaled. The first
// frame that paints the view shows it, in a window or a Probe.
func TestRenderedTextureViewShowsPixels(t *testing.T) {
	needRenderer(t)
	large := checkers(image.Pt(90, 70))
	want := image.NewRGBA(image.Rect(0, 0, 60, 40))
	part := large.SubImage(image.Rect(7, 11, 67, 51)).(*image.RGBA)
	for y := range 40 {
		for x := range 60 {
			want.SetRGBA(x, y, part.RGBAAt(7+x, 11+y))
		}
	}
	at := Rct(Pt(10, 10), Sz(60, 40))
	view := func(ctrl *TextureViewController) Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
			c.Paint(TextureView(ctrl), at)
		})
	}
	check := func(what string, screen *ggfx.Image) {
		t.Helper()
		got := image.NewRGBA(screen.Bounds())
		screen.ReadPixels(got.Pix)
		wrong := 0
		for y := range 40 {
			for x := range 60 {
				if got.RGBAAt(10+x, 10+y) != want.RGBAAt(x, y) {
					wrong++
				}
			}
		}
		if wrong != 0 {
			t.Errorf("%s: %d of %d pixels differ from the picture", what, wrong, 60*40)
		}
	}

	ctrl := NewTextureViewController(TextureViewConfig{})
	defer ctrl.Close()
	ctrl.ShowPixels(part)
	clear(large.Pix)
	p := NewWindowProbe(func() Widget { return view(ctrl) }, Sz(100, 80))
	defer p.Close()
	p.Step(0)
	check("window", p.screen)

	other := NewTextureViewController(TextureViewConfig{})
	defer other.Close()
	other.ShowPixels(want)
	screen := ggfx.NewImage(100, 80)
	pr := NewProbe(view(other), Sz(100, 80))
	defer pr.Close()
	pr.Draw(screen)
	check("no window", screen)
}
