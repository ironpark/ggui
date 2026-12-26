package pixeltest_test

import (
	"image/color"
	"math/rand"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

// What changes inside an overlay is placed by the widget that changes, as in
// the tree: a frame paints it again with what lies under and over it, the
// widget that opened the overlay among it. These tests hold each such frame
// to what painting it whole shows.

// What moves inside a presented overlay is painted alone.
func TestMotionInsideAPresentedOverlayPaintsInPart(t *testing.T) {
	size := ggui.Sz(24, 24)
	for name, overlay := range map[string]func(ggui.Widget) ggui.Overlay{
		"dialog": func(w ggui.Widget) ggui.Overlay { return ui.Dialog("Settings", w) },
		"sheet":  func(w ggui.Widget) ggui.Overlay { return ui.Sheet(ui.SheetRight, w) },
		"drawer": func(w ggui.Widget) ggui.Overlay { return ui.Drawer(ui.DrawerBottom, w) },
		"turned": func(w ggui.Widget) ggui.Overlay {
			return ui.Dialog("Settings", widget.Box(widget.Transform(w).Rotate(0.4)).Pad(20))
		},
		"notice": func(w ggui.Widget) ggui.Overlay {
			return ggui.NewOverlay(ggui.OverlaySpec{Layer: ggui.LayerNotice, Build: func(func()) ggui.Widget {
				return widget.Box(w).Pad(10).Fill(color.NRGBA{200, 60, 60, 190})
			}})
		},
	} {
		t.Run(name, func(t *testing.T) {
			frames := sameAsWhole(t, ggui.Sz(600, 400), func() (ggui.Builder, func(*ggui.WindowProbe)) {
				start, open := new(bool), ggui.State(true)
				content := flasher(size, start)
				return func() ggui.Widget {
						return ggui.Component(func(b ggui.Build) ggui.Widget {
							b.Present(open, overlay(content))
							return placed(ggui.Rct(ggui.Pt(250, 150), ggui.Sz(100, 100)), widget.EmptyBox().Fill(green))
						})
					}, func(p *ggui.WindowProbe) {
						*start = true
						p.Window().Repaint()
					}
			})
			if c := counts(frames[1:]); c[ggui.FrameWhole] != 0 || c[ggui.FramePartial] < 10 {
				t.Fatalf("frames %v, want all but the first painted in part", c)
			}
		})
	}
}

// A button in a dialog easing its hover paints the button.
func TestHoverInsideADialogPaintsInPart(t *testing.T) {
	frames := sameAsWhole(t, ggui.Sz(600, 400), func() (ggui.Builder, func(*ggui.WindowProbe)) {
		open := ggui.State(true)
		return func() ggui.Widget {
				return ggui.Component(func(b ggui.Build) ggui.Widget {
					b.Present(open, ui.Dialog("Settings", ui.Button("Save", ggui.Action(nil))))
					return placed(ggui.Rct(ggui.Pt(250, 150), ggui.Sz(100, 100)), widget.EmptyBox().Fill(green))
				})
			}, func(p *ggui.WindowProbe) {
				f, ok := p.Find("Save")
				if !ok {
					t.Fatal("no button")
				}
				p.Move(f.Rect.Origin.Add(ggui.Pt(8, 8)))
			}
	})
	if c := counts(frames); c[ggui.FrameWhole] != 0 || c[ggui.FramePartial] < 3 {
		t.Fatalf("frames %v, want painted in part", c)
	}
}

// The rows of an open menu or list and the buttons of a popover ease their
// hover in part: the opener and the panel, not the window.
func TestHoverInsideAnOpenPopupPaintsInPart(t *testing.T) {
	for name, build := range map[string]func() ggui.Widget{
		"popover": func() ggui.Widget {
			return ui.Popover("Open", widget.Column(ui.Button("One", ggui.Action(nil)), ui.Button("Two", ggui.Action(nil))))
		},
		"menu": func() ggui.Widget {
			return ui.Menu("Open", ui.MenuItem("One", nil), ui.MenuItem("Two", nil), ui.MenuItem("Three", nil))
		},
		"select": func() ggui.Widget {
			return ui.Select(ggui.State("One")).Options([]string{"One", "Two", "Three"})
		},
	} {
		t.Run(name, func(t *testing.T) {
			frames := sameAsWholeAlong(t, ggui.Sz(900, 700), func() (ggui.Builder, func(*ggui.WindowProbe, int) bool) {
				return func() ggui.Widget {
						return topLeft(widget.Column(build(), widget.EmptyBox().Size(500, 600).Fill(green)))
					}, func(p *ggui.WindowProbe, i int) bool {
						switch {
						case i == 0:
							p.Click(ggui.Pt(20, 15))
						case i > 40 && i <= 80:
							p.Move(ggui.Pt(40, 40+float64(i-40)*2.5))
						}
						return i < 100
					}
			})
			if c := counts(frames[42:]); c[ggui.FrameWhole] != 0 || c[ggui.FramePartial] < 10 {
				t.Errorf("frames %v, want painted in part", c)
			}
		})
	}
}

// opening is a size-sized panel that queues an overlay while *open.
func opening(size ggui.Size, open *bool, paint func(dst *ggui.Canvas)) ggui.Widget {
	return ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size {
		return c.Constrain(size)
	}, func(dst *ggui.Canvas, r ggui.Rect) {
		dst.FillRect(r, gray)
		if *open {
			dst.Overlay(paint)
		}
	})
}

// What only a whole frame can show inside an overlay is painted whole.
func TestAnOverlayAPartCannotShowPaintsWhole(t *testing.T) {
	always := true
	spot := ggui.Rct(ggui.Pt(210, 110), ggui.Sz(24, 24))
	panel := ggui.Rct(ggui.Pt(190, 90), ggui.Sz(120, 80))
	at := ggui.Rct(ggui.Pt(20, 20), ggui.Sz(30, 30))
	for name, build := range map[string]func(move ggui.Widget, start *bool) ggui.Widget{
		"blurs": func(move ggui.Widget, _ *bool) ggui.Widget {
			return opening(at.Size, &always, func(dst *ggui.Canvas) {
				dst.BackdropBlur(panel, 0, 8)
				dst.Paint(move, spot)
			})
		},
		"starts to blur": func(move ggui.Widget, start *bool) ggui.Widget {
			return opening(at.Size, &always, func(dst *ggui.Canvas) {
				dst.FillRect(panel, color.NRGBA{200, 60, 60, 90})
				if *start {
					dst.BackdropBlur(panel, 0, 8)
				}
				dst.Paint(move, spot)
			})
		},
		"reads the clock itself": func(_ ggui.Widget, start *bool) ggui.Widget {
			var began time.Time
			return opening(at.Size, &always, func(dst *ggui.Canvas) {
				w := 10.0
				if *start {
					if began.IsZero() {
						began = ggui.FrameTime()
					}
					if past := ggui.FrameTime().Sub(began); past < 300*time.Millisecond {
						ggui.Now()
						w += past.Seconds() * 200
					}
				}
				dst.FillRect(ggui.Rct(panel.Origin, ggui.Sz(w, 40)), red)
			})
		},
		"opens another within": func(move ggui.Widget, start *bool) ggui.Widget {
			inner := opening(ggui.Sz(20, 20), start, func(dst *ggui.Canvas) {
				dst.FillRect(ggui.Rct(ggui.Pt(230, 120), ggui.Sz(30, 20)), blue)
			})
			return opening(at.Size, &always, func(dst *ggui.Canvas) {
				dst.FillRect(panel, red)
				dst.Paint(move, spot)
				dst.Paint(inner, ggui.Rct(ggui.Pt(250, 100), ggui.Sz(20, 20)))
			})
		},
		"two of one call": func(move ggui.Widget, _ *bool) ggui.Widget {
			return ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size {
				return c.Constrain(at.Size)
			}, func(dst *ggui.Canvas, r ggui.Rect) {
				for i := range 2 {
					dst.Overlay(func(dst *ggui.Canvas) {
						dst.FillRect(ggui.Rct(panel.Origin.Add(ggui.Pt(float64(i)*60, 0)), ggui.Sz(50, 80)), color.NRGBA{200, 60, 60, 128})
						if i == 0 {
							dst.Paint(move, spot)
						}
					})
				}
			})
		},
	} {
		t.Run(name, func(t *testing.T) {
			frames := sameAsWhole(t, ggui.Sz(600, 400), func() (ggui.Builder, func(*ggui.WindowProbe)) {
				start := new(bool)
				opener := build(flasher(spot.Size, start), start)
				return func() ggui.Widget {
						return wholeWindow(func(dst *ggui.Canvas) {
							dst.FillRect(ggui.Rct(ggui.Pt(0, 0), ggui.Sz(240, 400)), green)
							dst.Paint(opener, at)
						})
					}, func(p *ggui.WindowProbe) {
						*start = true
						p.Window().RepaintRect(spot)
						p.Window().RepaintRect(at)
					}
			})
			// The first may find in part that the overlay now moves.
			if c := counts(frames[1:]); c[ggui.FramePartial] != 0 || c[ggui.FrameWhole] < 10 {
				t.Fatalf("frames %v and %v, want painted whole", frames[0].Painted, c)
			}
		})
	}
}

// An overlay whose opener a scroll takes out of view closes with it, and what
// moves in it until then shows as painted whole.
func TestMotionInAnOverlayWhoseOpenerScrollsAwayShowsAsPaintedWhole(t *testing.T) {
	sameAsWholeAlong(t, ggui.Sz(400, 300), func() (ggui.Builder, func(*ggui.WindowProbe, int) bool) {
		start, always := new(bool), true
		spot := ggui.Rct(ggui.Pt(250, 40), ggui.Sz(24, 24))
		move := flasher(spot.Size, start)
		opener := opening(ggui.Sz(60, 30), &always, func(dst *ggui.Canvas) {
			dst.FillRect(ggui.Rct(ggui.Pt(230, 20), ggui.Sz(100, 80)), red)
			dst.Paint(move, spot)
		})
		return func() ggui.Widget {
				return topLeft(widget.Box(widget.Scroll(widget.Column(opener, widget.EmptyBox().Size(200, 900).Fill(green)))).Size(220, 200))
			}, func(p *ggui.WindowProbe, i int) bool {
				*start = true
				switch {
				case i == 0:
					p.Window().RepaintRect(spot)
				case i > 4:
					p.Trackpad(ggui.Pt(50, 100), ggui.Pt(0, -12))
				}
				return i < 14
			}
	})
}

// Overlays that lie over one another and open others, each holding and
// covering what moves, show at every frame what painting it whole does, in
// whatever order the regions reach the widgets that opened them.
func TestRandomMotionInOverlaysShowsAsPaintedWhole(t *testing.T) {
	var partial int
	for seed := range int64(20) {
		frames := sameAsWholeAlong(t, ggui.Sz(600, 400), func() (ggui.Builder, func(*ggui.WindowProbe, int) bool) {
			rng := rand.New(rand.NewSource(seed))
			rect := func(w, h float64) ggui.Rect {
				return ggui.Rct(ggui.Pt(rng.Float64()*560, rng.Float64()*360), ggui.Sz(10+rng.Float64()*w, 10+rng.Float64()*h))
			}
			const n = 5
			var (
				open   [n]bool
				ats    [n]ggui.Rect
				spots  [2 * n]ggui.Rect
				starts [2 * n]*bool
				panels [n]*float64
				tree   []func(dst *ggui.Canvas)
			)
			for i := range spots {
				starts[i] = new(bool)
				spots[i] = rect(30, 30)
			}
			for i := range n {
				ats[i] = rect(20, 20)
				panels[i] = new(float64)
				panel := rect(150, 120)
				// One mover lies in the panel, another in the tree.
				spots[i] = ggui.Rct(panel.Origin.Add(ggui.Pt(3, 3)), ggui.Sz(12, 12))
				in, under := flasher(spots[i].Size, starts[i]), flasher(spots[n+i].Size, starts[n+i])
				var child ggui.Widget
				if i == n-1 {
					child = opening(ggui.Sz(14, 14), &open[0], func(dst *ggui.Canvas) {
						dst.FillRect(ggui.Rct(panel.Origin.Add(ggui.Pt(40, 20)), ggui.Sz(70, 60)), color.NRGBA{30, 30, 200, 150})
					})
				}
				col := color.NRGBA{uint8(rng.Intn(256)), uint8(rng.Intn(256)), 60, 170}
				opener := opening(ats[i].Size, &open[i], func(dst *ggui.Canvas) {
					dst.FillRect(ggui.Rct(panel.Origin, ggui.Sz(panel.Size.W+*panels[i], panel.Size.H)), col)
					dst.Paint(in, spots[i])
					if child != nil {
						dst.Paint(child, ggui.Rct(panel.Origin.Add(ggui.Pt(20, 4)), ggui.Sz(14, 14)))
					}
				})
				tree = append(tree, func(dst *ggui.Canvas) {
					dst.Paint(under, spots[n+i])
					dst.Paint(opener, ats[i])
				})
			}
			root := wholeWindow(func(dst *ggui.Canvas) {
				dst.FillRect(ggui.Rct(ggui.Pt(0, 0), ggui.Sz(300, 400)), blue)
				for _, paint := range tree {
					paint(dst)
				}
			})
			return func() ggui.Widget { return root }, func(p *ggui.WindowProbe, i int) bool {
				switch at := rng.Intn(n); rng.Intn(8) {
				case 0:
					open[at] = !open[at]
					p.Window().RepaintRect(ats[at])
				case 1: // its panel grows or shrinks
					*panels[at] = rng.Float64() * 40
					p.Window().RepaintRect(ats[at])
				case 2, 3, 4:
					at = rng.Intn(len(spots))
					*starts[at] = true
					p.Window().RepaintRect(spots[at])
				}
				return i < 80
			}
		})
		partial += counts(frames)[ggui.FramePartial]
	}
	t.Logf("%d frames painted in part", partial)
	if partial < 200 {
		t.Errorf("%d frames painted in part, want most", partial)
	}
}

// Every overlay a frame reaches has it paint the next: a chain of them is
// followed to its end, and one apart from it left as it was.
func TestOverlaysLyingUnderOneAnotherAreAllPaintedAgain(t *testing.T) {
	const n = 12
	frames := sameAsWhole(t, ggui.Sz(1200, 800), func() (ggui.Builder, func(*ggui.WindowProbe)) {
		start, always := new(bool), true
		spot := ggui.Rct(ggui.Pt(405, 405), ggui.Sz(10, 10))
		move := flasher(spot.Size, start)
		var openers []ggui.Widget
		for i := range n {
			card := ggui.Rct(ggui.Pt(400+float64(i)*20, 400), ggui.Sz(30, 30))
			openers = append(openers, opening(ggui.Sz(10, 10), &always, func(dst *ggui.Canvas) {
				dst.FillRect(card, color.NRGBA{uint8(20 * i), 90, 120, 160})
				if i == 0 {
					dst.Paint(move, spot)
				}
			}))
		}
		apart := opening(ggui.Sz(10, 10), &always, func(dst *ggui.Canvas) {
			dst.FillRect(ggui.Rct(ggui.Pt(1000, 100), ggui.Sz(100, 100)), red)
		})
		return func() ggui.Widget {
				return wholeWindow(func(dst *ggui.Canvas) {
					for i, w := range openers {
						dst.Paint(w, ggui.Rct(ggui.Pt(20+float64(i)*30, 700), ggui.Sz(10, 10)))
					}
					dst.Paint(apart, ggui.Rct(ggui.Pt(1000, 20), ggui.Sz(10, 10)))
				})
			}, func(p *ggui.WindowProbe) {
				*start = true
				p.Window().RepaintRect(spot)
			}
	})
	if c := counts(frames); c[ggui.FrameWhole] != 0 || c[ggui.FramePartial] < 10 {
		t.Fatalf("frames %v, want painted in part", c)
	}
	for _, d := range frames[0].Damage {
		if d.Overlaps(ggui.Rct(ggui.Pt(1000, 0), ggui.Sz(200, 300))) {
			t.Errorf("the overlay apart was painted again, in %v", d)
		}
	}
}

// An overlay that asks itself whether the pointer is over it, through no
// widget it paints, follows a move.
func TestAnOverlayReadingThePointerItselfFollowsIt(t *testing.T) {
	always, panel := true, ggui.Rct(ggui.Pt(150, 60), ggui.Sz(100, 60))
	sameAsWholeAlong(t, ggui.Sz(400, 200), along(func() ggui.Widget {
		return topLeft(opening(ggui.Sz(40, 40), &always, func(dst *ggui.Canvas) {
			col := red
			if dst.PointerIn(panel) {
				col = green
			}
			dst.FillRect(panel, col)
		}))
	}, path(ggui.Pt(300, 80), ggui.Pt(100, 90), 10), nil))
}

// What is presented shows as painted whole as it enters and as it leaves,
// with something moving in it.
func TestAPresentedOverlayEnteringAndLeavingShowsAsPaintedWhole(t *testing.T) {
	for name, overlay := range map[string]func(ggui.Widget) ggui.Overlay{
		"dialog": func(w ggui.Widget) ggui.Overlay { return ui.Dialog("Settings", w) },
		"sheet":  func(w ggui.Widget) ggui.Overlay { return ui.Sheet(ui.SheetRight, w) },
		"drawer": func(w ggui.Widget) ggui.Overlay { return ui.Drawer(ui.DrawerBottom, w) },
		"toast":  func(ggui.Widget) ggui.Overlay { return ui.Toast("Saved", "All of it.").Duration(0).Overlay() },
	} {
		t.Run(name, func(t *testing.T) {
			sameAsWholeAlong(t, ggui.Sz(600, 400), func() (ggui.Builder, func(*ggui.WindowProbe, int) bool) {
				start, open := new(bool), ggui.State(false)
				content := flasher(ggui.Sz(24, 24), start)
				return func() ggui.Widget {
						return ggui.Component(func(b ggui.Build) ggui.Widget {
							b.Present(open, overlay(content))
							return placed(ggui.Rct(ggui.Pt(250, 150), ggui.Sz(100, 100)), widget.EmptyBox().Fill(green))
						})
					}, func(p *ggui.WindowProbe, i int) bool {
						switch i {
						case 0:
							ggui.RunAction(ggui.SetTo(open, true))
						case 5:
							*start = true
							p.Window().Repaint()
						case 25:
							ggui.RunAction(ggui.SetTo(open, false))
						}
						return i < 50
					}
			})
		})
	}
}

// What moves beside an overlay that blurs what lies under it, near enough to
// show in the blur, has the frame painted whole.
func TestMotionInReachOfAnOverlaysBlurPaintsWhole(t *testing.T) {
	always, spot := true, ggui.Rct(ggui.Pt(120, 100), ggui.Sz(24, 24))
	wholly(t, sameAsWhole(t, ggui.Sz(400, 300), func() (ggui.Builder, func(*ggui.WindowProbe)) {
		start := new(bool)
		move := flasher(spot.Size, start)
		opener := opening(ggui.Sz(20, 20), &always, func(dst *ggui.Canvas) {
			dst.BackdropBlur(ggui.Rct(ggui.Pt(150, 80), ggui.Sz(100, 80)), 0, 8)
		})
		return func() ggui.Widget {
				return wholeWindow(func(dst *ggui.Canvas) {
					dst.FillRect(ggui.Rct(ggui.Pt(0, 0), ggui.Sz(200, 300)), green)
					dst.Paint(move, spot)
					dst.Paint(opener, ggui.Rct(ggui.Pt(350, 250), ggui.Sz(20, 20)))
				})
			}, func(p *ggui.WindowProbe) {
				*start = true
				p.Window().RepaintRect(spot)
			}
	}))
}

// An overlay that grew within what a frame painted in part keeps what it
// grew over: a later frame there paints it again.
func TestAnOverlayThatGrewInAPartialFrameStaysOverWhatMoves(t *testing.T) {
	always, spot := true, ggui.Rct(ggui.Pt(200, 100), ggui.Sz(24, 24))
	frames := sameAsWholeAlong(t, ggui.Sz(400, 300), func() (ggui.Builder, func(*ggui.WindowProbe, int) bool) {
		start, w := new(bool), 40.0
		move := flasher(spot.Size, start)
		opener := opening(ggui.Sz(20, 20), &always, func(dst *ggui.Canvas) {
			dst.FillRect(ggui.Rct(ggui.Pt(130, 90), ggui.Sz(w, 50)), color.NRGBA{200, 60, 60, 160})
		})
		return func() ggui.Widget {
				return wholeWindow(func(dst *ggui.Canvas) {
					dst.Paint(move, spot)
					dst.Paint(opener, ggui.Rct(ggui.Pt(20, 20), ggui.Sz(20, 20)))
				})
			}, func(p *ggui.WindowProbe, i int) bool {
				if i == 0 {
					w = 110
					p.Window().RepaintRect(ggui.Rct(ggui.Pt(20, 20), ggui.Sz(20, 20)))
					p.Window().RepaintRect(ggui.Rct(ggui.Pt(120, 80), ggui.Sz(130, 70)))
				} else {
					*start = true
					p.Window().RepaintRect(spot)
				}
				return i < 1
			}
	})
	if c := counts(frames); c[ggui.FrameWhole] != 0 || c[ggui.FramePartial] < 10 {
		t.Fatalf("frames %v, want painted in part", c)
	}
}

// Overlays one widget queues by one call are not told apart: another opening
// or closing beside the first has the frame painted whole, as any that opens
// or closes does.
func TestASecondOverlayOfOneCallOpensAndClosesWhole(t *testing.T) {
	at := ggui.Rct(ggui.Pt(20, 20), ggui.Sz(30, 30))
	for _, n := range [][2]int{{1, 2}, {2, 1}} {
		frames := sameAsWhole(t, ggui.Sz(400, 300), func() (ggui.Builder, func(*ggui.WindowProbe)) {
			shown := n[0]
			opener := ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size {
				return c.Constrain(at.Size)
			}, func(dst *ggui.Canvas, r ggui.Rect) {
				for i := range shown {
					dst.Overlay(func(dst *ggui.Canvas) {
						dst.FillRect(ggui.Rct(ggui.Pt(100+float64(i)*20, 100), ggui.Sz(50, 40)), color.NRGBA{200, 60, 60, 128})
					})
				}
			})
			return func() ggui.Widget {
					return wholeWindow(func(dst *ggui.Canvas) { dst.Paint(opener, at) })
				}, func(p *ggui.WindowProbe) {
					shown = n[1]
					p.Window().RepaintRect(at)
					p.Window().RepaintRect(ggui.Rct(ggui.Pt(90, 90), ggui.Sz(90, 60)))
				}
		})
		if frames[0].Painted != ggui.FrameWhole {
			t.Errorf("from %d to %d: painted %v, want whole", n[0], n[1], frames[0].Painted)
		}
	}
}
