package pixeltest_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/widget"
)

// beside stands w over a row of others, on a filled ground: what a frame
// painted in part must leave as it was.
func beside(w ggui.Widget) ggui.Widget {
	return widget.Box(topLeft(widget.Column(
		widget.Row(widget.EmptyBox().Size(30, 30).Fill(blue), w, widget.EmptyBox().Size(30, 30).Fill(green)),
		widget.Text("what lies below"),
		widget.EmptyBox().Size(1, 60), // a rounded corner cut by a region may round a pixel the other way
		widget.Box(widget.Text("a panel")).Pad(12).Fill(gray).Radius(8),
	))).Fill(color.RGBA{0xf0, 0xe8, 0xd8, 0xff})
}

// A tween, a spring or a timeline writes a signal as it steps, and the
// frame is painted as for any write: in part where a paint alone reads it,
// whole where a layout does. Either way it shows what painting it whole
// would, from the first step to the one it lands on.
func TestAnAnimationShowsAsPaintedWhole(t *testing.T) {
	const d = 200 * time.Millisecond
	tile := func() *widget.BoxWidget { return widget.EmptyBox().Size(60, 40).Fill(red) }
	for _, tc := range []struct {
		name     string
		part     bool // whether its middle frames are painted in part
		maxWhole int  // optional cap on whole frames when part is true (defaults to 1)
		make     func() (w ggui.Widget, start func())
	}{
		{"opacity", true, 1, func() (ggui.Widget, func()) {
			v := ggui.Tween(0.2, d)
			return widget.Opacity(widget.Box(widget.Text("fades")).Pad(10).Fill(red), 1).BindOpacity(v), func() { reactive.Set(v, 0.9) }
		}},
		{"opacity to one", true, 1, func() (ggui.Widget, func()) {
			v := ggui.Tween(0.2, d)
			return widget.Opacity(tile(), 1).BindOpacity(v), func() { reactive.Set(v, 1) }
		}},
		{"bound fill", true, 1, func() (ggui.Widget, func()) {
			v := ggui.TweenColor(red, d)
			return tile().BindFill(v), func() { reactive.Set[color.Color](v, blue) }
		}},
		{"bound text color", true, 1, func() (ggui.Widget, func()) {
			v := ggui.TweenColor(red, d)
			return widget.Text("colored").BindColor(v), func() { reactive.Set[color.Color](v, blue) }
		}},
		{"a spring settling", true, 1, func() (ggui.Widget, func()) {
			v := ggui.Spring(4).Stiffness(300).Damping(18)
			return tile().BindRadius(v), func() { reactive.Set(v, 16) }
		}},
		{"a timeline there and back", true, 1, func() (ggui.Widget, func()) {
			tl := ggui.Timeline(d).Alternate().Repeat(1)
			return tile().BindRadius(ggui.Interpolate(tl, 2.0, 18.0, ggui.LerpFloat)), tl.Play
		}},
		{"transform", false, 0, func() (ggui.Widget, func()) {
			v := ggui.Spring(0)
			return widget.Transform(tile()).BindRotate(v).Offset(ggui.Pt(20, 30)), func() { reactive.Set(v, 1.2) }
		}},
		{"a size", false, 0, func() (ggui.Widget, func()) {
			v := ggui.Tween(20, d)
			return tile().BindWidth(v), func() { reactive.Set(v, 120) }
		}},
		{"a size and a fill", false, 0, func() (ggui.Widget, func()) {
			size, fill := ggui.Tween(20, d/2), ggui.TweenColor(red, d)
			return tile().BindWidth(size).BindFill(fill), func() { reactive.Set(size, 80); reactive.Set[color.Color](fill, blue) }
		}},
		{"rebuilt with each step", false, 0, func() (ggui.Widget, func()) {
			v := ggui.Tween(20, d)
			return ggui.View(v, func(v float64) ggui.Widget { return widget.EmptyBox().Size(v, 40).Fill(red) }), func() { reactive.Set(v, 90) }
		}},
		{"leaving", true, 2, func() (ggui.Widget, func()) {
			show := ggui.State(true)
			return widget.Presence(show, widget.Transition(tile()).Fade().Slide(0, 12).Duration(d)), func() { reactive.Set(show, false) }
		}},
		{"a delay", true, 1, func() (ggui.Widget, func()) {
			v := ggui.TweenColor(red, d).Delay(80 * time.Millisecond)
			return tile().BindFill(v), func() { reactive.Set[color.Color](v, blue) }
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frames := sameAsWhole(t, ggui.Sz(320, 240), func() (ggui.Builder, func(*ggui.WindowProbe)) {
				var start func()
				return func() ggui.Widget {
						return ggui.Component(func(ggui.Build) ggui.Widget {
							var w ggui.Widget
							w, start = tc.make()
							return beside(w)
						})
					}, func(*ggui.WindowProbe) {
						start()
					}
			})
			c := counts(frames)
			if tc.part && (c[ggui.FramePartial] < 8 || c[ggui.FrameWhole] > tc.maxWhole) {
				t.Errorf("frames %v, want them painted in part", c)
			}
			if !tc.part && c[ggui.FrameWhole] < 5 {
				t.Errorf("frames %v, want them painted whole", c)
			}
		})
	}
}

// What an OnDone callback changes with no signal written shows in the frame
// it ran in, wherever in the window it is drawn.
func TestWhatADoneCallbackChangesShows(t *testing.T) {
	frames := sameAsWhole(t, ggui.Sz(320, 240), func() (ggui.Builder, func(*ggui.WindowProbe)) {
		done, tl := false, (*ggui.TimelineValue)(nil)
		lamp := ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size {
			return c.Constrain(ggui.Sz(40, 40))
		}, func(dst *ggui.Canvas, r ggui.Rect) {
			if done {
				dst.FillRect(r, green)
			} else {
				dst.FillRect(r, gray)
			}
		})
		return func() ggui.Widget {
				return ggui.Component(func(ggui.Build) ggui.Widget {
					tl = ggui.Timeline(100 * time.Millisecond).OnDone(func() { done = true })
					bar := widget.EmptyBox().Size(60, 30).Fill(red).BindRadius(ggui.Interpolate(tl, 0.0, 15.0, ggui.LerpFloat))
					return topLeft(widget.Column(bar, widget.EmptyBox().Size(1, 120), lamp))
				})
			}, func(*ggui.WindowProbe) {
				tl.Play()
			}
	})
	if c := counts(frames); c[ggui.FrameWhole] != 1 || c[ggui.FramePartial] < 5 {
		t.Errorf("frames %v, want one painted whole, as the callback ran", c)
	}
}

// An animation beside what moves by itself: a wheel's scroll easing, held
// within its viewport, and a text field's caret, which blinks at instants of
// its own. Neither is left behind by the frames the animation asks for.
func TestAnAnimationBesideAScrollAndACaretShowsAsPaintedWhole(t *testing.T) {
	sameAsWholeAlong(t, ggui.Sz(320, 240), func() (ggui.Builder, func(*ggui.WindowProbe, int) bool) {
		var fill *ggui.TweenValue[color.Color]
		rows := make([]ggui.Widget, 30)
		for i := range rows {
			rows[i] = widget.EmptyBox().Size(80, 20).Fill([]color.Color{red, green, blue, gray}[i%4])
		}
		return func() ggui.Widget {
				return ggui.Component(func(ggui.Build) ggui.Widget {
					fill = ggui.TweenColor(red, 700*time.Millisecond)
					return topLeft(widget.Column(
						widget.Row(widget.Box(widget.Scroll(widget.Column(rows...))).Size(80, 120), widget.EmptyBox().Size(100, 1), widget.EmptyBox().Size(40, 40).BindFill(fill)),
						widget.EmptyBox().Size(1, 40),
						widget.Box(widget.TextInput(ggui.State("typed"))).Width(160),
					))
				})
			}, func(p *ggui.WindowProbe, i int) bool {
				switch i {
				case 0:
					p.Click(ggui.Pt(60, 170))
				case 2:
					reactive.Set[color.Color](fill, green)
				case 8:
					p.Wheel(ggui.Pt(20, 60), ggui.Pt(0, -1), 100)
				}
				return i < 60
			}
	})
}
