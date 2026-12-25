package pixeltest_test

import (
	"fmt"
	"image/color"
	"math/rand"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/dev/uitest"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

// A frame that only time or RepaintRect asks for is painted in part under a
// presented overlay too, a dialog or a toast, which is painted over each
// region again. These tests hold each such frame to what painting it whole
// shows.

// flasher fills its Rect with a color that changes for half a second from the
// first frame that paints it once go is set, with no signal written, as a
// spinner under a dialog does.
func flasher(size ggui.Size, start *bool) ggui.Widget {
	var began time.Time
	return ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size {
		return c.Constrain(size)
	}, func(dst *ggui.Canvas, r ggui.Rect) {
		if !*start {
			dst.FillRect(r, gray)
			return
		}
		if began.IsZero() {
			began = ggui.FrameTime()
		}
		past := ggui.FrameTime().Sub(began)
		if past < 500*time.Millisecond {
			ggui.Now()
		} else {
			past = 500 * time.Millisecond
		}
		dst.FillRect(r, color.NRGBA{uint8(past / (4 * time.Millisecond)), 200, 90, 255})
	})
}

// placed paints w at at over a filled window.
func placed(at ggui.Rect, w ggui.Widget) ggui.Widget {
	return wholeWindow(func(dst *ggui.Canvas) {
		dst.FillRect(ggui.Rct(ggui.Pt(0, 0), ggui.Sz(600, 200)), blue)
		dst.Paint(w, at)
	})
}

func hello() ggui.Widget { return widget.Text("Hello") }

func TestMotionUnderAPresentedOverlayPaintsInPart(t *testing.T) {
	size := ggui.Sz(600, 400)
	for name, overlay := range map[string]func() ggui.Overlay{
		"dialog":      func() ggui.Overlay { return ui.Dialog("Settings", hello()) },
		"alertdialog": func() ggui.Overlay { return ui.AlertDialog("Delete?", "It goes for good.") },
		"sheet":       func() ggui.Overlay { return ui.Sheet(ui.SheetRight, hello()) },
		"drawer":      func() ggui.Overlay { return ui.Drawer(ui.DrawerBottom, hello()) },
		"toast":       func() ggui.Overlay { return ui.Toast("Saved", "All of it.").Duration(0).Overlay() },
	} {
		// In a corner, across an edge of the panel, under it, and beside a
		// toast's corner.
		for _, at := range []ggui.Point{ggui.Pt(4, 4), ggui.Pt(150, 180), ggui.Pt(290, 190), ggui.Pt(560, 360)} {
			t.Run(fmt.Sprintf("%s/%v", name, at), func(t *testing.T) {
				spot := ggui.Rct(at, ggui.Sz(24, 24))
				frames := sameAsWhole(t, size, func() (ggui.Builder, func(*ggui.WindowProbe)) {
					start := new(bool)
					open := ggui.State(true)
					root := placed(spot, flasher(spot.Size, start))
					return func() ggui.Widget {
							return ggui.Component(func(b ggui.Build) ggui.Widget {
								b.Present(open, overlay())
								return root
							})
						}, func(p *ggui.WindowProbe) {
							*start = true
							p.Window().RepaintRect(spot)
						}
				})
				if c := counts(frames); c[ggui.FrameWhole] != 0 || c[ggui.FramePartial] < 10 {
					t.Fatalf("frames %v, want all painted in part", c)
				}
			})
		}
	}
}

// What a dialog holds is painted again by RepaintRect in part, with what
// lies under it.
func TestARepaintInsideADialogPaintsInPart(t *testing.T) {
	frames := sameAsWhole(t, ggui.Sz(600, 400), func() (ggui.Builder, func(*ggui.WindowProbe)) {
		shade, open := uint8(0), ggui.State(true)
		body := ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size {
			return c.Constrain(ggui.Sz(100, 40))
		}, func(dst *ggui.Canvas, r ggui.Rect) { dst.FillRect(r, color.NRGBA{shade, 90, 200, 128}) })
		return func() ggui.Widget {
				return ggui.Component(func(b ggui.Build) ggui.Widget {
					b.Present(open, ui.Dialog("Settings", body))
					return placed(ggui.Rct(ggui.Pt(250, 150), ggui.Sz(100, 100)), widget.EmptyBox().Fill(green))
				})
			}, func(p *ggui.WindowProbe) {
				shade = 200
				p.Window().RepaintRect(ggui.Rct(ggui.Pt(110, 150), ggui.Sz(380, 100)))
			}
	})
	if frames[0].Painted != ggui.FramePartial {
		t.Fatalf("painted %v, want in part", frames[0].Painted)
	}
}

// presented is a window with content over its tree, on LayerModal.
func presented(root, content ggui.Widget) ggui.Builder {
	open := ggui.State(true)
	return func() ggui.Widget {
		return ggui.Component(func(b ggui.Build) ggui.Widget {
			b.Present(open, ggui.NewOverlay(ggui.OverlaySpec{
				Layer: ggui.LayerModal, Modal: true, Scrim: color.NRGBA{A: 60},
				Build: func(func()) ggui.Widget { return content },
			}))
			return root
		})
	}
}

// A widget that queues an overlay of its own, in the tree or in what is
// presented, has the frame painted whole: the first shows under the dialog,
// the second over it.
func TestAnOverlayQueuedUnderOrInAPresentedOnePaintsWhole(t *testing.T) {
	spot := ggui.Rct(ggui.Pt(280, 180), ggui.Sz(40, 40))
	for _, inside := range []bool{false, true} {
		for _, before := range []bool{false, true} {
			t.Run(fmt.Sprintf("inside=%v/before=%v", inside, before), func(t *testing.T) {
				frames := sameAsWhole(t, ggui.Sz(600, 400), func() (ggui.Builder, func(*ggui.WindowProbe)) {
					show, start := before, new(bool)
					opener := ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size {
						return c.Constrain(spot.Size)
					}, func(dst *ggui.Canvas, r ggui.Rect) {
						dst.FillRect(r, green)
						if show {
							dst.Overlay(func(dst *ggui.Canvas) { dst.FillRect(ggui.Rct(ggui.Pt(300, 200), ggui.Sz(90, 60)), red) })
						}
					})
					move := flasher(spot.Size, start)
					root, content := placed(spot, move), ggui.Widget(widget.Box(opener).Pad(10).Fill(gray))
					if !inside {
						root = wholeWindow(func(dst *ggui.Canvas) {
							dst.Paint(move, spot)
							dst.Paint(opener, ggui.Rct(ggui.Pt(240, 180), spot.Size))
						})
						content = widget.EmptyBox().Size(60, 60).Fill(gray)
					}
					return presented(root, content), func(p *ggui.WindowProbe) {
						show, *start = true, true
						p.Window().RepaintRect(spot)
					}
				})
				if frames[0].Painted != ggui.FrameWhole {
					t.Fatalf("painted %v, want whole", frames[0].Painted)
				}
			})
		}
	}
}

// A presented overlay that blurs what lies under it reads beyond the region
// a frame paints, and has it painted whole.
func TestMotionUnderABlurringOverlayPaintsWhole(t *testing.T) {
	spot := ggui.Rct(ggui.Pt(250, 190), ggui.Sz(24, 24))
	wholly(t, sameAsWhole(t, ggui.Sz(600, 400), func() (ggui.Builder, func(*ggui.WindowProbe)) {
		start := new(bool)
		glass := widget.BackdropBlur(widget.EmptyBox().Size(120, 80), 8)
		return presented(placed(spot, flasher(spot.Size, start)), glass), func(p *ggui.WindowProbe) {
			*start = true
			p.Window().RepaintRect(spot)
		}
	}))
}

// A modal that opens and closes, panels that come and go, and motion and
// repaints under and beside them, in random order, show at every frame what
// painting it whole does. The panels are plain: a soft shadow painted in part,
// in an overlay or not, may round a pixel the other way.
func TestRandomMotionUnderPresentedOverlaysShowsAsPaintedWhole(t *testing.T) {
	var partial int
	for seed := range int64(12) {
		frames := sameAsWholeAlong(t, ggui.Sz(600, 400), func() (ggui.Builder, func(*ggui.WindowProbe, int) bool) {
			rng := rand.New(rand.NewSource(seed))
			modal, side, notice := ggui.State(false), ggui.State(false), ggui.State(false)
			// The tree and the modal each hold a widget that keeps a card
			// open while its flag, which no signal tells of, is set.
			cards := [2]bool{}
			opener := func(i int, card ggui.Rect, col color.Color) ggui.Widget {
				return ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size {
					return c.Constrain(ggui.Sz(30, 30))
				}, func(dst *ggui.Canvas, r ggui.Rect) {
					dst.FillRect(r, gray)
					if cards[i] {
						dst.Overlay(func(dst *ggui.Canvas) { dst.FillRect(card, col) })
					}
				})
			}
			openers := [2]ggui.Rect{ggui.Rct(ggui.Pt(20, 330), ggui.Sz(30, 30)), ggui.Rct(ggui.Pt(200, 140), ggui.Sz(30, 30))}
			under := opener(0, ggui.Rct(ggui.Pt(60, 200), ggui.Sz(150, 90)), green)
			inside := opener(1, ggui.Rct(ggui.Pt(330, 60), ggui.Sz(120, 100)), color.NRGBA{40, 160, 80, 200})
			panel := func(layer ggui.OverlayLayer, at ggui.Rect, scrim color.Color) ggui.Overlay {
				return ggui.NewOverlay(ggui.OverlaySpec{
					Layer: layer, Modal: scrim != nil, Scrim: scrim,
					Build: func(func()) ggui.Widget {
						return wholeWindow(func(dst *ggui.Canvas) {
							dst.FillRoundRect(at, 9, color.NRGBA{200, 60, 60, 190})
							if layer == ggui.LayerModal && at.Origin.X > 0 {
								dst.Paint(inside, openers[1])
							}
						})
					},
				})
			}
			spots, starts := make([]ggui.Rect, 6), make([]*bool, 6)
			movers := make([]ggui.Widget, 6)
			for i := range spots {
				spots[i] = ggui.Rct(ggui.Pt(rng.Float64()*560, rng.Float64()*360), ggui.Sz(10+rng.Float64()*30, 10+rng.Float64()*30))
				starts[i] = new(bool)
				movers[i] = flasher(spots[i].Size, starts[i])
			}
			root := wholeWindow(func(dst *ggui.Canvas) {
				dst.FillRect(ggui.Rct(ggui.Pt(0, 0), ggui.Sz(300, 400)), blue)
				for i, m := range movers {
					dst.Paint(m, spots[i])
				}
				dst.Paint(under, openers[0])
			})
			return func() ggui.Widget {
					return ggui.Component(func(b ggui.Build) ggui.Widget {
						b.Present(modal, panel(ggui.LayerModal, ggui.Rct(ggui.Pt(180.5, 120), ggui.Sz(240, 150.5)), color.NRGBA{A: 90}))
						b.Present(side, panel(ggui.LayerModal, ggui.Rct(ggui.Pt(0, 0), ggui.Sz(210, 400)), color.NRGBA{R: 40, A: 40}))
						b.Present(notice, panel(ggui.LayerNotice, ggui.Rct(ggui.Pt(390, 290), ggui.Sz(200, 100)), nil))
						return root
					})
				}, func(p *ggui.WindowProbe, i int) bool {
					switch ev := rng.Intn(24); {
					case ev < 3:
						ggui.RunAction(ggui.SetTo([]*ggui.StateValue[bool]{modal, side, notice}[ev], rng.Intn(3) > 0))
					case ev < 12:
						at := rng.Intn(len(spots))
						*starts[at] = true
						p.Window().RepaintRect(spots[at])
					case ev < 16:
						p.Window().RepaintRect(ggui.Rct(ggui.Pt(rng.Float64()*500, rng.Float64()*300), ggui.Sz(80, 60)))
					case ev < 18:
						at := rng.Intn(2)
						cards[at] = !cards[at]
						p.Window().RepaintRect(openers[at])
					}
					return i < 60
				}
		})
		partial += counts(frames)[ggui.FramePartial]
	}
	if partial < 100 {
		t.Errorf("%d frames painted in part, want most", partial)
	}
}

// A NativeLoop a toast covers in part stays painted under it when a repaint
// reaches only what the toast leaves clear: the compositor would show the
// loop's layer over the toast. It is handed back once the toast goes.
func TestANativeLoopStaysUnderAToastARepaintMisses(t *testing.T) {
	loop := ggui.Rct(ggui.Pt(100, 100), ggui.Sz(200, 40))
	cover := ggui.Rct(ggui.Pt(250, 90), ggui.Sz(100, 60))
	open, layers := ggui.State(true), 0
	spinner := ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size {
		return c.Constrain(loop.Size)
	}, func(dst *ggui.Canvas, r ggui.Rect) {
		if !dst.NativeLoop(r, ggui.NativeLoopSpec{ID: 7, Color: color.White, Kind: ggui.NativeLoopPulse, Period: time.Second}) {
			dst.FillRect(r, green)
		}
	})
	p := ggui.NewWindowProbe(func() ggui.Widget {
		return ggui.Component(func(b ggui.Build) ggui.Widget {
			b.Present(open, ggui.NewOverlay(ggui.OverlaySpec{
				Layer: ggui.LayerNotice,
				Build: func(func()) ggui.Widget {
					return wholeWindow(func(dst *ggui.Canvas) { dst.FillRect(cover, red) })
				},
			}))
			return wholeWindow(func(dst *ggui.Canvas) { dst.Paint(spinner, loop) })
		})
	}, ggui.Sz(400, 200))
	defer p.Close()
	p.SetMotionHook(func(l []ggui.MotionLayer) bool { layers = len(l); return true })
	for range 4 {
		p.Step(refresh)
	}
	for i := range 4 {
		p.Window().RepaintRect(ggui.Rct(ggui.Pt(110, 110), ggui.Sz(20, 20)))
		if fr := p.Step(refresh); fr.Painted != ggui.FramePartial {
			t.Errorf("repaint %d was painted %v, want in part", i, fr.Painted)
		}
		if layers != 0 {
			t.Fatalf("after repaint %d the compositor shows %d layers over the toast", i, layers)
		}
	}
	if got := uitest.RenderWindow(p).RGBAAt(280, 120); got.R != red.R || got.G != red.G {
		t.Errorf("the toast shows %v over the loop, want %v", got, red)
	}
	ggui.RunAction(ggui.SetTo(open, false))
	p.Step(refresh)
	p.Window().Repaint()
	p.Step(refresh)
	if layers == 0 {
		t.Error("the loop was not handed back after the toast went")
	}
}

// A NativeLoop that paints itself at its own pace when the compositor will
// not run it, under a dialog closed, then open.
func BenchmarkNativeLoopUnderDialog(b *testing.B) {
	for _, shown := range []bool{false, true} {
		b.Run(fmt.Sprintf("dialog=%v", shown), func(b *testing.B) {
			open, id := ggui.State(shown), ggui.NextNativeLoopID()
			dot := ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size {
				return c.Constrain(ggui.Sz(12, 12))
			}, func(dst *ggui.Canvas, r ggui.Rect) {
				if !dst.NativeLoop(r, ggui.NativeLoopSpec{ID: id, Color: color.White, CornerRadius: 6, Kind: ggui.NativeLoopPulse, Period: time.Second}) {
					dst.FillRect(r, color.White)
					ggui.Paced(time.Second / 15)
				}
			})
			p := ggui.NewWindowProbe(func() ggui.Widget {
				return ggui.Component(func(b ggui.Build) ggui.Widget {
					b.Present(open, ui.Dialog("Settings", hello()))
					return topLeft(dot)
				})
			}, ggui.Sz(1440, 900))
			defer p.Close()
			p.SetMotionHook(func([]ggui.MotionLayer) bool { return true })
			p.Run(refresh, 120)
			whole := 0
			for b.Loop() {
				for _, f := range p.Idle(refresh, time.Second) {
					if f.Painted == ggui.FrameWhole {
						whole++
					}
				}
			}
			b.ReportMetric(float64(whole)/float64(b.N), "whole/s")
		})
	}
}
