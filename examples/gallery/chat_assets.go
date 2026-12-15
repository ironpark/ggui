package main

import (
	"embed"

	_ "image/jpeg"
	_ "image/png"
	"sync"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

//go:embed assets/chat/*
var chatAssets embed.FS

// chatFont is Geist, with its medium face drawing every heavier weight.
var chatFont = sync.OnceValue(func() *ggui.Font {
	load := func(name string) *ggui.Font {
		data, err := chatAssets.ReadFile("assets/chat/" + name)
		if err != nil {
			panic(err)
		}
		return ggui.MustFont(data)
	}
	return load("Geist-Regular.ttf").WithWeight(ggui.WeightMedium, load("Geist-Medium.ttf"))
})

func chatImage(b ggui.Build, name string) *ggfx.Image {
	data, err := chatAssets.ReadFile("assets/chat/" + name)
	if err != nil {
		panic(err)
	}
	img, err := widget.DecodeImage(data)
	if err != nil {
		panic(err)
	}
	b.OnCleanup(img.Deallocate)
	return img
}

// Reference scenes inherit the selected preset, whose fonts main.go installs.
func chatSurface(base *theme.Theme, content ggui.Widget, maxWidth ...float64) ggui.Widget {
	t := base.Clone()
	t.Card = t.Bg // reaction rings cut out against the actual conversation surface
	width := 384.0
	if len(maxWidth) > 0 {
		width = maxWidth[0]
	}
	scene := widget.Row(widget.Spacer(), widget.Box(theme.ProvideStatic(t, content)).Width(width), widget.Spacer())
	return widget.Box(widget.Padding(scene, 24, 20, 32, 20)).Fill(t.Bg).Radius(12)
}

// Small outline icons use logical coordinates so they stay crisp at any scale.
func chatIcon(kind string) ggui.Widget {
	return ggui.Leaf(func(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
		lc.Present()
		return c.Constrain(ggui.Sz(16, 16))
	}, func(pc *ggui.Paint) {
		c, r, col := pc.Canvas(), pc.Rect(), pc.Env().Text().Color
		line := func(x, y, u, v float64) {
			c.StrokeLine(r.Origin.Add(ggui.Pt(x, y)), r.Origin.Add(ggui.Pt(u, v)), 1.25, col)
		}
		circle := func(x, y, rad float64) {
			c.StrokeRoundRect(ggui.Rct(r.Origin.Add(ggui.Pt(x-rad, y-rad)), ggui.Sz(rad*2, rad*2)), rad, 1.25, col)
		}
		switch kind {
		case "branch":
			line(4, 2, 4, 11)
			circle(4, 13, 2)
			circle(12, 3, 2)
			line(12, 5, 12, 7)
			line(12, 7, 10, 10)
			line(10, 10, 6, 12)
		case "search":
			circle(7, 7, 5.5)
			line(11, 11, 15, 15)
		case "close":
			line(5, 5, 11, 11)
			line(11, 5, 5, 11)
		case "file":
			line(3, 1, 9, 1)
			line(9, 1, 13, 5)
			line(13, 5, 13, 15)
			line(13, 15, 3, 15)
			line(3, 15, 3, 1)
			line(9, 1, 9, 5)
			line(9, 5, 13, 5)
			line(6, 8, 4.5, 10)
			line(4.5, 10, 6, 12)
			line(10, 8, 11.5, 10)
			line(11.5, 10, 10, 12)
		}
	})
}
