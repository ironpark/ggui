package pixeltest_test

import (
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// runToRest leaves p to itself for up to d of its time, with a frame at each
// refresh or wake it asks for and none it does not, and returns how many it
// painted anything in, and whether it stopped asking.
func runToRest(p *ggui.WindowProbe, d time.Duration) (frames int, rested bool) {
	step := refresh
	for d > 0 {
		fr := p.Step(step)
		if d -= step; fr.Painted != ggui.FrameSkipped {
			frames++
		}
		if step = refresh; !fr.Next {
			if fr.Wake.IsZero() {
				return frames, true
			}
			step = max(fr.Wake.Sub(fr.At), time.Millisecond)
		}
	}
	return frames, false
}

// anchorScene is a window with anchor at the top of a scroll that has room
// above it, so that what floats beside the anchor is still in the window once
// the anchor is scrolled out of the scroll's view.
func anchorScene(anchor func(open *ggui.StateValue[bool]) ggui.Widget) (p *ggui.WindowProbe, open *ggui.StateValue[bool], away *ggui.StateValue[float64]) {
	p = ggui.NewWindowProbe(func() ggui.Widget {
		open, away = ggui.State(false), ggui.State(0.0)
		return theme.Provide(ggui.State(theme.Default()), topLeft(widget.Column(
			widget.EmptyBox().Size(300, 140),
			widget.Box(widget.Scroll(widget.Column(anchor(open), widget.EmptyBox().Size(100, 900))).BindOffset(away)).Size(200, 60),
		)))
	}, ggui.Sz(400, 300))
	p.Move(ggui.Pt(390, 290))
	runToRest(p, 2*time.Second)
	return p, open, away
}

// What floats beside a widget goes on moving once a scroll has taken the
// widget out of view: the clock is hidden from the widget there, and what it
// moves is no part of the window, but what it left on screen is.
func TestWhatFloatsBesideAWidgetScrolledAwayFinishes(t *testing.T) {
	button := func() ggui.Widget { return ui.Button("Anchor", ggui.Action(nil)) }
	tooltip := func(*ggui.StateValue[bool]) ggui.Widget { return ui.Tooltip(button(), "A tip past its anchor") }
	card := func(*ggui.StateValue[bool]) ggui.Widget {
		return ui.HoverCard(button(), widget.Text("A card past its anchor"))
	}
	popup := func(open *ggui.StateValue[bool]) ggui.Widget {
		return widget.Popup(button(), widget.Box(widget.Text("A popup past its anchor")).Pad(8).Fill(red)).BindOpen(open)
	}
	hover := func(p *ggui.WindowProbe, _ *ggui.StateValue[bool]) {
		f, ok := p.Find("Anchor")
		if !ok {
			t.Fatal("no anchor")
		}
		p.Move(f.Rect.Center())
	}
	set := func(v bool) func(*ggui.WindowProbe, *ggui.StateValue[bool]) {
		return func(_ *ggui.WindowProbe, open *ggui.StateValue[bool]) { reactive.Set(open, v) }
	}
	for _, tc := range []struct {
		name   string
		anchor func(open *ggui.StateValue[bool]) ggui.Widget
		// before runs with the anchor in view, after once it is out of it.
		before, after func(*ggui.WindowProbe, *ggui.StateValue[bool])
		gone          bool // nothing floats in the end
	}{
		{"a tooltip closes", tooltip, hover, nil, true},
		{"a hover card closes", card, hover, nil, true},
		{"a popup closes", popup, set(true), set(false), true},
		{"a popup opens", popup, nil, set(true), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, open, away := anchorScene(tc.anchor)
			defer p.Close()
			if tc.before != nil {
				was := pixels(p.Screen())
				tc.before(p, open)
				runToRest(p, 2*time.Second)
				if screenDiff(was, p.Screen()) == "" {
					t.Fatal("nothing opened")
				}
			}
			reactive.Set(away, 100.0)
			frames := 0
			if tc.after != nil {
				frames, _ = runToRest(p, 2*time.Second)
				tc.after(p, open)
			}
			n, rested := runToRest(p, 2*time.Second)
			if frames += n; !rested || frames > 30 {
				t.Errorf("%d frames, at rest %v", frames, rested)
			}
			// What it rests at is what the time to come shows.
			shown := pixels(p.Screen())
			for range 60 {
				p.Window().Repaint()
				p.Step(refresh)
			}
			if diff := screenDiff(shown, p.Screen()); diff != "" {
				t.Errorf("at rest after %d frames, it is not where it was going: %s", frames, diff)
			}
			bare, _, bareAway := anchorScene(func(*ggui.StateValue[bool]) ggui.Widget { return button() })
			defer bare.Close()
			reactive.Set(bareAway, 100.0)
			runToRest(bare, 2*time.Second)
			if same := screenDiff(shown, bare.Screen()) == ""; same != tc.gone {
				t.Errorf("nothing floats at rest: %v, want %v", same, tc.gone)
			}
		})
	}
}

// What moves without end asks for no frame out of view, whether nothing
// floats beside it, a tip that closes, or a popup that stays open.
func TestWhatLoopsOutOfViewAsksForNoFrames(t *testing.T) {
	for _, tc := range []struct {
		name   string
		anchor func(open *ggui.StateValue[bool]) ggui.Widget
		open   bool
	}{
		{"a spinner", func(*ggui.StateValue[bool]) ggui.Widget { return ui.Spinner() }, false},
		{"a spinner with a tooltip", func(*ggui.StateValue[bool]) ggui.Widget { return ui.Tooltip(ui.Spinner(), "busy") }, false},
		{"a spinner with a popup open", func(open *ggui.StateValue[bool]) ggui.Widget {
			return widget.Popup(ui.Spinner(), widget.Box(widget.Text("still here")).Fill(red)).BindOpen(open)
		}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, open, away := anchorScene(tc.anchor)
			defer p.Close()
			if _, rested := runToRest(p, time.Second); rested {
				t.Fatal("the spinner in view asks for no frames")
			}
			reactive.Set(open, tc.open)
			runToRest(p, time.Second)
			reactive.Set(away, 100.0)
			if n, rested := runToRest(p, 2*time.Second); !rested || n > 3 {
				t.Errorf("out of view: %d frames, at rest %v", n, rested)
			}
			if n, rested := runToRest(p, 2*time.Second); !rested || n > 0 {
				t.Errorf("left alone: %d frames, at rest %v", n, rested)
			}
			reactive.Set(away, 0.0)
			if _, rested := runToRest(p, time.Second); rested {
				t.Error("scrolled back, the spinner stands still")
			}
		})
	}
}

// The pointer where a scroll keeps a widget out of view is not on it: what
// opens beside the widget stays closed.
func TestThePointerOverAWidgetOutOfViewOpensNothing(t *testing.T) {
	for _, tc := range []struct {
		name   string
		anchor ggui.Widget
	}{
		{"a tooltip", ui.Tooltip(ui.Button("Anchor", ggui.Action(nil)), "A tip past its anchor")},
		{"a hover card", ui.HoverCard(ui.Button("Anchor", ggui.Action(nil)), widget.Text("A card past its anchor"))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, _, _ := anchorScene(func(*ggui.StateValue[bool]) ggui.Widget {
				return widget.Column(widget.EmptyBox().Size(100, 80), tc.anchor)
			})
			defer p.Close()
			was := pixels(p.Screen())
			// The scroll is 60 high at 140, and the anchor 80 down in it.
			p.Move(ggui.Pt(20, 235))
			for range 90 { // past the delay of either, whatever asks for frames
				p.Window().Repaint()
				p.Step(refresh)
			}
			if diff := screenDiff(was, p.Screen()); diff != "" {
				t.Errorf("something opened: %s", diff)
			}
		})
	}
}

// A widget painted past the Rect of the one around it finishes moving: the
// frames that paint it alone leave that Rect out, which is not out of view.
func TestWhatMovesPastTheRectAroundItFinishes(t *testing.T) {
	var on *ggui.StateValue[bool]
	p := ggui.NewWindowProbe(func() ggui.Widget {
		on = ggui.State(false)
		moving := ui.Switch(on, "Switch")
		var size ggui.Size
		return theme.Provide(ggui.State(theme.Default()), topLeft(ggui.FromFuncs(func(c ggui.Constraints, env ggui.Env) ggui.Size {
			size = ggui.MeasureWidget(moving, ggui.Loose(ggui.Sz(200, 100)), env)
			return c.Constrain(ggui.Sz(20, 20))
		}, func(dst *ggui.Canvas, r ggui.Rect) {
			dst.Paint(moving, ggui.Rct(r.Origin.Add(ggui.Pt(50, 0)), size))
		})))
	}, ggui.Sz(300, 100))
	defer p.Close()
	runToRest(p, time.Second)
	reactive.Set(on, true)
	frames, rested := runToRest(p, 2*time.Second)
	if !rested || frames < 4 {
		t.Errorf("%d frames, at rest %v, want an easing over several", frames, rested)
	}
	shown := pixels(p.Screen())
	for range 30 {
		p.Window().Repaint()
		p.Step(refresh)
	}
	if diff := screenDiff(shown, p.Screen()); diff != "" {
		t.Errorf("at rest after %d frames, it is not where it was going: %s", frames, diff)
	}
}
