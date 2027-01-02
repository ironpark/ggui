package pixeltest_test

import (
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)

// A window's clock stands still while it is idle and then moves by 100ms at
// most, however long the pause was. An overlay dismissed after one still fades
// from what it showed, by a step in each frame, and is not taken off midway.
func TestADismissedOverlayFadesAfterAPause(t *testing.T) {
	size := ggui.Sz(300, 200)
	open := ggui.State(true)
	for name, dismiss := range map[string]func(*ggui.WindowProbe){
		"escape": func(p *ggui.WindowProbe) { p.Key("escape") },
		"scrim":  func(p *ggui.WindowProbe) { p.Click(ggui.Pt(5, 5)) },
		"open":   func(p *ggui.WindowProbe) { p.Window().Port().Post(func(u ggui.UI) { u.Set(open, false) }) },
	} {
		t.Run(name, func(t *testing.T) {
			p := ggui.NewWindowProbe(func() ggui.Widget {
				return ggui.Component(func(b ggui.Build) ggui.Widget {
					b.Present(open, ggui.NewOverlay(ggui.OverlaySpec{
						Layer: ggui.LayerModal, Modal: true, DismissOnEsc: true, DismissOnScrim: true,
						Scrim: color.Black,
						Leave: ggui.OverlayLeave{Duration: 250 * time.Millisecond, Easing: func(at float64) float64 { return at }},
						Build: func(func()) ggui.Widget {
							return ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size {
								return c.Constrain(ggui.Sz(100, 50))
							}, func(dst *ggui.Canvas, r ggui.Rect) { dst.FillRect(r, color.White) })
						},
					}))
					return wholeWindow(func(dst *ggui.Canvas) {
						dst.FillRect(ggui.Rct(ggui.Pt(0, 0), size), color.NRGBA{G: 200, A: 255})
					})
				})
			}, size)
			defer p.Close()
			p.Window().Port().Post(func(u ggui.UI) { u.Set(open, true) })
			p.Run(16*time.Millisecond, 10)
			at := func(x, y int) [3]int {
				px := pixels(p.Screen())[4*(y*int(size.W)+x):]
				return [3]int{int(px[0]), int(px[1]), int(px[2])}
			}
			if beside, in := at(20, 20), at(150, 100); beside != [3]int{} || in != [3]int{255, 255, 255} {
				t.Fatalf("it is up with %v beside it and %v in it", beside, in)
			}
			dismiss(p)
			step := 400 * time.Millisecond // the pause
			for i := range 10 {
				p.Step(step)
				step = 25 * time.Millisecond
				// The scrim goes from black to the window's green. In the
				// overlay, white goes as well: its blue is white's share alone.
				green, white := 200*i/10, 255*(10-i)/10
				if g := at(20, 20)[1]; g < green-3 || g > green+3 {
					t.Errorf("frame %d: green %d beside it, want %d", i, g, green)
				}
				if b := at(150, 100)[2]; b < white-3 || b > white+3 {
					t.Errorf("frame %d: blue %d in it, want %d", i, b, white)
				}
			}
			p.Step(step)
			if got := at(150, 100); got != [3]int{0, 200, 0} {
				t.Errorf("faded, it shows %v", got)
			}
			if frames := p.Idle(16*time.Millisecond, time.Second); len(frames) > 2 {
				t.Errorf("the window ran %d frames more", len(frames))
			}
		})
	}
}

// A Scale that is no size leaves the overlay at its size while it fades.
func TestADismissedOverlayWithoutASizeToGoTo(t *testing.T) {
	size := ggui.Sz(300, 200)
	for _, scale := range []float64{0, -1, math.Inf(1), math.NaN()} {
		p := ggui.NewWindowProbe(func() ggui.Widget {
			return wholeWindow(func(dst *ggui.Canvas) { dst.FillRect(ggui.Rct(ggui.Pt(0, 0), size), color.Black) })
		}, size)
		p.Window().Port().Post(func(u ggui.UI) {
			u.Present(ggui.NewOverlay(ggui.OverlaySpec{
				Layer: ggui.LayerModal, DismissOnEsc: true,
				Leave: ggui.OverlayLeave{Duration: 200 * time.Millisecond, Scale: scale},
				Build: func(func()) ggui.Widget { return widget.EmptyBox().Size(100, 50).Fill(color.White) },
			}))
		})
		p.Run(16*time.Millisecond, 10)
		p.Key("escape")
		for i := range 4 {
			p.Step(20 * time.Millisecond)
			px := pixels(p.Screen())
			in, beside := px[4*(100*300+104)], px[4*(100*300+96)]
			if in < 40 || beside != 0 {
				t.Errorf("scale %v, frame %d: %d at its edge and %d beside it", scale, i, in, beside)
			}
		}
		p.Close()
	}
}
