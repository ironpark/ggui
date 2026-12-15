package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/examples/internal/offscreen"
	"github.com/ironpark/ggui/ui/theme"
)

type controlsRender struct {
	directory string
	index     int
}

// step renders one control's four states.
func (g *controlsRender) step() (done bool, err error) {
	n := len(controlNames)
	name := controlNames[g.index%n]
	dark := g.index/n%2 == 1
	width := 560
	if g.index/(2*n) == 1 {
		width = 320
	}
	preset := theme.Preset{Base: theme.BaseNeutral, Accent: theme.AccentBlue}
	th := preset.For(dark)
	mode := "light"
	if dark {
		mode = "dark"
	}
	now := time.Unix(100, 0)
	restore := ggui.SetClock(func() time.Time { return now })
	defer restore()
	var demo controlDemo
	p := ggui.ProbeBuilder(func() ggui.Widget {
		demo = buildControl(name)
		return theme.ProvideStatic(th, demo.Widget)
	}, ggui.Sz(float64(width), 520))
	defer p.Close()
	p.Frame()
	env := th.Apply(ggui.Env{}).WithText(th.Text)
	size := ggui.MeasureWidget(demo.Widget, ggui.Loose(ggui.Sz(float64(width), 800)), env)
	img := ggfx.NewImage(width, int(size.H))
	defer img.Deallocate()
	for i, state := range []string{"initial", "active", "complete", "end"} {
		if i == 1 {
			if demo.Carousel != nil {
				demo.Carousel.Next()
			}
			if demo.OTP != nil {
				demo.OTP.Act(ggui.SemanticsAction{Kind: ggui.ActionSetValue, Text: "12"})
				demo.OTP.HandleKey(ggui.KeyEvent{Kind: ggui.KeyFocus})
				demo.OTP.Input().Select(2, 2)
			}
		}
		if i == 2 && demo.OTP != nil {
			demo.OTP.Act(ggui.SemanticsAction{Kind: ggui.ActionSetValue, Text: "123456"})
		}
		if i == 3 {
			if demo.Carousel != nil {
				demo.Carousel.ScrollTo(99)
			}
			if demo.OTP != nil {
				demo.OTP.Invalid(true)
				demo.OTP.HandleKey(ggui.KeyEvent{Kind: ggui.KeyBlur})
			}
		}
		delay := []time.Duration{0, 120 * time.Millisecond, 1800 * time.Millisecond, 3600 * time.Millisecond}[i]
		now = time.Unix(100, 0).Add(delay)
		ggui.SetClock(func() time.Time { return now })
		p.Frame()
		img.Fill(th.Bg)
		(&ggui.Canvas{Image: img}).Paint(demo.Widget, ggui.Rct(ggui.Point{}, size))
		name := filepath.Join(g.directory, fmt.Sprintf("%s-%s-%d-%s.png", name, mode, width, state))
		if err := offscreen.SavePNG(name, img); err != nil {
			return false, err
		}
	}
	g.index++
	return g.index == n*4, nil
}

func renderControls(directory string) error {
	if err := os.MkdirAll(directory, 0755); err != nil {
		return err
	}
	g := &controlsRender{directory: directory}
	return offscreen.Run(g.step)
}
