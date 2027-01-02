package pixeltest_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/transition"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

// After an idle pause longer than maxFrameStep (100ms), dismissing an overlay
// via Escape, scrim click, or open=false must fade smoothly through all steps
// on the unified FrameClock and settle to idle once gone.
func TestOverlayTransitionFadeAfterIdlePause(t *testing.T) {
	size := ggui.Sz(300, 200)
	for name, dismiss := range map[string]func(*ggui.WindowProbe, *ggui.StateValue[bool]){
		"escape": func(p *ggui.WindowProbe, _ *ggui.StateValue[bool]) { p.Key("escape") },
		"scrim":  func(p *ggui.WindowProbe, _ *ggui.StateValue[bool]) { p.Click(ggui.Pt(5, 5)) },
		"open": func(p *ggui.WindowProbe, open *ggui.StateValue[bool]) {
			p.Window().Port().Post(func(u ggui.UI) { u.Set(open, false) })
		},
	} {
		t.Run(name, func(t *testing.T) {
			open := ggui.State(true)
			p := ggui.NewWindowProbe(func() ggui.Widget {
				return ggui.Component(func(b ggui.Build) ggui.Widget {
					b.Present(open, ggui.NewOverlay(ggui.OverlaySpec{
						Layer:          ggui.LayerModal,
						Modal:          true,
						DismissOnEsc:   true,
						DismissOnScrim: true,
						Scrim:          color.Black,
						ScrimOut:       transition.Fade(250 * time.Millisecond).WithEasing(ggui.EaseLinear),
						Build: func(func()) ggui.Widget {
							return widget.Transition(
								widget.EmptyBox().Size(100, 50).Fill(color.White),
							).Out(transition.Fade(250 * time.Millisecond).WithEasing(ggui.EaseLinear))
						},
					}))
					return widget.EmptyBox().Size(size.W, size.H).Fill(color.NRGBA{G: 200, A: 255})
				})
			}, size)
			defer p.Close()
			p.Run(16*time.Millisecond, 10)

			at := func(x, y int) [3]int {
				px := pixels(p.Screen())[4*(y*int(size.W)+x):]
				return [3]int{int(px[0]), int(px[1]), int(px[2])}
			}
			if beside, in := at(20, 20), at(150, 100); beside != [3]int{} || in != [3]int{255, 255, 255} {
				t.Fatalf("open: beside=%v in=%v, want black / white", beside, in)
			}

			dismiss(p, open)
			// Idle pause > maxFrameStep (100ms) before the dismiss frame runs.
			step := 400 * time.Millisecond
			for i := range 10 {
				p.Step(step)
				step = 25 * time.Millisecond
				green, white := 200*i/10, 255*(10-i)/10
				if g := at(20, 20)[1]; g < green-4 || g > green+4 {
					t.Errorf("frame %d: scrim green=%d, want ~%d", i, g, green)
				}
				if b := at(150, 100)[2]; b < white-4 || b > white+4 {
					t.Errorf("frame %d: card blue=%d, want ~%d", i, b, white)
				}
			}
			p.Step(step)
			if got := at(150, 100); got != [3]int{0, 200, 0} {
				t.Fatalf("after fade: center=%v, want green [0 200 0]", got)
			}
			if frames := p.Idle(16*time.Millisecond, time.Second); len(frames) > 2 {
				t.Fatalf("window did not go idle after exit: %d extra frames", len(frames))
			}
		})
	}
}

// A dismissing top modal stays above a lower live modal in original (layer, order)
// z-order while fading out, rather than teleporting behind the lower modal.
func TestOverlayLeavePreservesOriginalZOrderAboveLowerModal(t *testing.T) {
	size := ggui.Sz(200, 200)
	baseOpen := ggui.State(true)
	topOpen := ggui.State(true)

	p := ggui.NewWindowProbe(func() ggui.Widget {
		return ggui.Component(func(b ggui.Build) ggui.Widget {
			b.Present(baseOpen, ggui.NewOverlay(ggui.OverlaySpec{
				Layer: ggui.LayerModal, Modal: true,
				Build: func(func()) ggui.Widget {
					return widget.EmptyBox().Size(120, 120).Fill(color.NRGBA{B: 255, A: 255})
				},
			}))
			b.Present(topOpen, ggui.NewOverlay(ggui.OverlaySpec{
				Layer: ggui.LayerModal, Modal: true,
				Build: func(func()) ggui.Widget {
					return widget.Transition(
						widget.EmptyBox().Size(80, 80).Fill(color.NRGBA{R: 255, A: 255}),
					).Out(transition.Fade(200 * time.Millisecond).WithEasing(ggui.EaseLinear))
				},
			}))
			return widget.EmptyBox().Size(size.W, size.H).Fill(color.Black)
		})
	}, size)
	defer p.Close()
	p.Run(16*time.Millisecond, 5)

	atCenter := func() [3]int {
		px := pixels(p.Screen())[4*(100*int(size.W)+100):]
		return [3]int{int(px[0]), int(px[1]), int(px[2])}
	}
	if got := atCenter(); got != [3]int{255, 0, 0} {
		t.Fatalf("both open: center=%v, want red", got)
	}

	p.Window().Port().Post(func(u ggui.UI) { u.Set(topOpen, false) })
	p.Step(16 * time.Millisecond)  // t = 1.0 (start)
	p.Step(100 * time.Millisecond) // t = 0.5 (50% red over 100% blue)
	mid := atCenter()
	if mid[0] < 100 || mid[2] < 100 {
		t.Fatalf("mid-fade z-order broken (top jumped behind base): center=%v, want purple (~128,0,128)", mid)
	}

	p.Step(120 * time.Millisecond) // done
	if got := atCenter(); got != [3]int{0, 0, 255} {
		t.Fatalf("after top gone: center=%v, want blue base modal", got)
	}
}

// SlidePercent moves a docked sheet by 100% of its own laid-out width without
// allocating an offscreen Layer.
func TestOverlaySlidePercentUsesLaidOutSize(t *testing.T) {
	size := ggui.Sz(200, 100)
	open := ggui.State(true)

	p := ggui.NewWindowProbe(func() ggui.Widget {
		return ggui.Component(func(b ggui.Build) ggui.Widget {
			b.Present(open, ggui.NewOverlay(ggui.OverlaySpec{
				Layer: ggui.LayerSheet, Modal: true,
				Build: func(func()) ggui.Widget {
					return widget.Align(
						widget.Transition(
							widget.EmptyBox().Size(80, 100).Fill(color.NRGBA{R: 255, A: 255}),
						).Out(transition.SlidePercent(1, 0, 200*time.Millisecond).WithEasing(ggui.EaseLinear)),
					).At(1, 0)
				},
			}))
			return widget.EmptyBox().Size(size.W, size.H).Fill(color.NRGBA{G: 200, A: 255})
		})
	}, size)
	defer p.Close()
	p.Run(16*time.Millisecond, 5)

	at := func(x int) [3]int {
		px := pixels(p.Screen())[4*(50*int(size.W)+x):]
		return [3]int{int(px[0]), int(px[1]), int(px[2])}
	}
	// Open: sheet covers x in [120..200].
	if at(130) != [3]int{255, 0, 0} || at(180) != [3]int{255, 0, 0} {
		t.Fatalf("open sheet pixels: x=130 %v, x=180 %v", at(130), at(180))
	}

	p.Window().Port().Post(func(u ggui.UI) { u.Set(open, false) })
	p.Step(16 * time.Millisecond)  // t=1 -> offset 0
	p.Step(100 * time.Millisecond) // t=0.5 -> offset +40px -> sheet now covers [160..200]
	if at(130) != [3]int{0, 200, 0} {
		t.Fatalf("mid-slide x=130 = %v, want background green", at(130))
	}
	if at(180) != [3]int{255, 0, 0} {
		t.Fatalf("mid-slide x=180 = %v, want red sheet", at(180))
	}

	p.Step(120 * time.Millisecond) // done
	if at(180) != [3]int{0, 200, 0} {
		t.Fatalf("after slide x=180 = %v, want background green", at(180))
	}
}

// ScrimOut and the panel's own Out transition run independently and keep the
// overlay alive until the longest exit finishes.
func TestOverlayIndependentScrimOutAndCardOut(t *testing.T) {
	size := ggui.Sz(240, 160)
	open := ggui.State(true)

	p := ggui.NewWindowProbe(func() ggui.Widget {
		return ggui.Component(func(b ggui.Build) ggui.Widget {
			b.Present(open, ggui.NewOverlay(ggui.OverlaySpec{
				Layer:    ggui.LayerModal,
				Modal:    true,
				Scrim:    color.Black,
				ScrimOut: transition.Fade(100 * time.Millisecond).WithEasing(ggui.EaseLinear),
				Build: func(func()) ggui.Widget {
					return widget.Transition(
						widget.EmptyBox().Size(80, 60).Fill(color.White),
					).Out(transition.Fade(250 * time.Millisecond).WithEasing(ggui.EaseLinear))
				},
			}))
			return widget.EmptyBox().Size(size.W, size.H).Fill(color.NRGBA{G: 200, A: 255})
		})
	}, size)
	defer p.Close()
	p.Run(16*time.Millisecond, 5)

	at := func(x, y int) [3]int {
		px := pixels(p.Screen())[4*(y*int(size.W)+x):]
		return [3]int{int(px[0]), int(px[1]), int(px[2])}
	}

	p.Window().Port().Post(func(u ggui.UI) { u.Set(open, false) })
	p.Step(16 * time.Millisecond) // t = 0ms
	p.Step(50 * time.Millisecond) // t = 50ms
	p.Step(75 * time.Millisecond) // t = 125ms: scrim done (100ms), card at 50% (125/250ms)

	if got := at(15, 15); got != [3]int{0, 200, 0} {
		t.Fatalf("at 125ms scrim should be completely gone: corner=%v, want [0 200 0]", got)
	}
	// Card at 50% white over green [0, 200, 0] -> ~[128, 228, 128].
	card := at(120, 80)
	if card[0] < 100 || card[0] > 155 || card[2] < 100 || card[2] > 155 {
		t.Fatalf("at 125ms card should still be fading (~50%%): center=%v", card)
	}

	p.Step(75 * time.Millisecond) // t = 200ms
	p.Step(75 * time.Millisecond) // t = 275ms: card finished
	if got := at(120, 80); got != [3]int{0, 200, 0} {
		t.Fatalf("at 275ms card should be gone: center=%v, want [0 200 0]", got)
	}
}

// An asymmetric Out interrupting an in-progress In blends from the current
// sampled TransitionFrame to the Out endpoint instead of snapping.
func TestOverlayAsymmetricMidEnterInterruptBlendsSmoothly(t *testing.T) {
	size := ggui.Sz(200, 100)
	open := ggui.State(true)

	p := ggui.NewWindowProbe(func() ggui.Widget {
		return ggui.Component(func(b ggui.Build) ggui.Widget {
			b.Present(open, ggui.NewOverlay(ggui.OverlaySpec{
				Layer: ggui.LayerModal, Modal: true,
				Build: func(func()) ggui.Widget {
					return widget.Transition(
						widget.EmptyBox().Size(60, 60).Fill(color.White),
					).In(transition.Slide(-60, 0, 200*time.Millisecond).WithEasing(ggui.EaseLinear)).
						Out(transition.Fade(200 * time.Millisecond).WithEasing(ggui.EaseLinear))
				},
			}))
			return widget.EmptyBox().Size(size.W, size.H).Fill(color.Black)
		})
	}, size)
	defer p.Close()

	// Frame 1: enter starts at x offset -60 -> rect [10..70].
	p.Step(16 * time.Millisecond)
	// Frame 2: advance 100ms -> rawT = 0.5 -> x offset -30 -> rect [40..100].
	p.Step(100 * time.Millisecond)

	at := func(x int) int {
		px := pixels(p.Screen())[4*(50*int(size.W)+x):]
		return int(px[0])
	}
	// At offset -30, x=50 is inside the white box and x=120 is black.
	if at(50) < 240 || at(120) > 15 {
		t.Fatalf("mid-enter position unexpected: x=50 -> %d, x=120 -> %d", at(50), at(120))
	}

	// Interrupt with Out(Fade): on the first leave frame, the card must stay at
	// offset -30 (x=50 still white, x=120 still black) rather than snapping to 0.
	p.Window().Port().Post(func(u ggui.UI) { u.Set(open, false) })
	p.Step(16 * time.Millisecond)
	if at(50) < 240 || at(120) > 15 {
		t.Fatalf("first asymmetric leave frame snapped instead of starting at mid-enter frame: x=50 -> %d, x=120 -> %d", at(50), at(120))
	}

	// Halfway through the 200ms fade out, card has blended partway back toward
	// x=0 and faded to ~50% opacity.
	p.Step(100 * time.Millisecond)
	mid := at(95) // inside both offset -15 ([55..115]) and faded ~50%
	if mid < 80 || mid > 180 {
		t.Fatalf("mid asymmetric leave expected ~50%% white at x=95, got %d", mid)
	}

	p.Step(120 * time.Millisecond)
	if at(95) != 0 || at(50) != 0 {
		t.Fatalf("after asymmetric leave finished: x=50 -> %d, x=95 -> %d, want 0", at(50), at(95))
	}
}

// ui.Dialog separates its scrim onto OverlaySpec.Scrim and wraps only the
// panel in TransitionWidget, so ScrimOut and panel Out fade independently.
func TestUIDialogAnimatedScrimAndPanelFadeIndependently(t *testing.T) {
	size := ggui.Sz(360, 240)
	open := ggui.State(true)

	p := ggui.NewWindowProbe(func() ggui.Widget {
		return ggui.Component(func(b ggui.Build) ggui.Widget {
			b.Present(open, ui.Dialog("Save", widget.EmptyBox().Size(120, 40)).
				Scrim(color.Black).
				CloseButton(false).
				Out(transition.Fade(240*time.Millisecond).WithEasing(ggui.EaseLinear)).
				ScrimOut(transition.Fade(100*time.Millisecond).WithEasing(ggui.EaseLinear)))
			return widget.EmptyBox().Size(size.W, size.H).Fill(color.NRGBA{G: 200, A: 255})
		})
	}, size)
	defer p.Close()
	p.Run(16*time.Millisecond, 5)

	at := func(x, y int) [3]int {
		px := pixels(p.Screen())[4*(y*int(size.W)+x):]
		return [3]int{int(px[0]), int(px[1]), int(px[2])}
	}
	if corner := at(10, 10); corner != [3]int{0, 0, 0} {
		t.Fatalf("open dialog corner = %v, want black scrim", corner)
	}
	if center := at(180, 120); center == [3]int{0, 200, 0} || center == [3]int{0, 0, 0} {
		t.Fatalf("open dialog center = %v, want dialog panel surface", center)
	}

	p.Window().Port().Post(func(u ggui.UI) { u.Set(open, false) })
	p.Step(16 * time.Millisecond) // t = 0ms
	p.Step(60 * time.Millisecond) // t = 60ms
	p.Step(60 * time.Millisecond) // t = 120ms: scrim done (100ms), panel at 50% (120/240ms)

	if corner := at(10, 10); corner != [3]int{0, 200, 0} {
		t.Fatalf("at 120ms scrim should be gone: corner=%v, want [0 200 0]", corner)
	}
	// Panel is still visibly fading at 50% over green [0, 200, 0].
	if center := at(180, 120); center == [3]int{0, 200, 0} {
		t.Fatalf("at 120ms panel vanished early: center=%v", center)
	}

	p.Step(70 * time.Millisecond) // t = 190ms
	p.Step(70 * time.Millisecond) // t = 260ms: panel finished
	if center := at(180, 120); center != [3]int{0, 200, 0} {
		t.Fatalf("at 260ms panel should be gone: center=%v, want [0 200 0]", center)
	}
	if frames := p.Idle(16*time.Millisecond, time.Second); len(frames) > 2 {
		t.Fatalf("window did not settle idle after ui.Dialog exit: %d frames", len(frames))
	}
}

// ui.Sheet.Animated uses SlidePercent against the sheet's own laid-out width
// (not the full viewport width), sliding cleanly off the right edge.
func TestUISheetAnimatedSlidesOwnWidth(t *testing.T) {
	size := ggui.Sz(320, 160)
	open := ggui.State(true)

	p := ggui.NewWindowProbe(func() ggui.Widget {
		return ggui.Component(func(b ggui.Build) ggui.Widget {
			b.Present(open, ui.Sheet(ui.SheetRight, widget.EmptyBox().Size(80, 40)).
				Extent(120).
				CloseButton(false).
				Out(transition.SlidePercent(1, 0, 200*time.Millisecond).WithEasing(ggui.EaseLinear)).
				ScrimOut(transition.Fade(200*time.Millisecond).WithEasing(ggui.EaseLinear)))
			return widget.EmptyBox().Size(size.W, size.H).Fill(color.NRGBA{G: 200, A: 255})
		})
	}, size)
	defer p.Close()
	p.Run(16*time.Millisecond, 5)

	at := func(x int) [3]int {
		px := pixels(p.Screen())[4*(80*int(size.W)+x):]
		return [3]int{int(px[0]), int(px[1]), int(px[2])}
	}
	// Sheet occupies x in [200..320]. At x=210 it is panel surface; at x=300 it is panel surface.
	openPanel := at(300)
	if openPanel == [3]int{0, 200, 0} {
		t.Fatalf("open sheet at x=300 unexpectedly green: %v", openPanel)
	}

	p.Window().Port().Post(func(u ggui.UI) { u.Set(open, false) })
	p.Step(16 * time.Millisecond)  // t = 0ms
	p.Step(100 * time.Millisecond) // t = 100ms: shifted +60px -> covers [260..320]
	// x=210 is now outside the sheet (showing faded scrim over green, NOT the panel).
	// x=300 is STILL inside the sheet panel!
	if at(300) != openPanel {
		t.Fatalf("at 100ms x=300 should still show sheet panel %v, got %v", openPanel, at(300))
	}
	if at(210) == openPanel {
		t.Fatalf("at 100ms x=210 should have slid past the sheet left edge, still panel %v", at(210))
	}

	p.Step(60 * time.Millisecond)
	p.Step(60 * time.Millisecond) // t = 220ms: gone
	if at(300) != [3]int{0, 200, 0} {
		t.Fatalf("after sheet exit x=300 = %v, want background green [0 200 0]", at(300))
	}
}
