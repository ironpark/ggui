package pixeltest_test

import (
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/widget"
)

// fadingBox is a box that eases from red to blue as on turns true: it
// reads the frame's time in its own Paint.
func fadingBox(on *ggui.StateValue[bool], size ggui.Size) ggui.Widget {
	var m ggui.Motion
	return ggui.FromFuncs(
		func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(size) },
		func(dst *ggui.Canvas, r ggui.Rect) {
			v := m.Toggle(reactive.Get(on), ggui.FrameTime(), 120*time.Millisecond)
			dst.FillRect(r, lerpColor(red, blue, v))
		},
	)
}

func lerpColor(a, b color.RGBA, t float64) color.RGBA {
	mix := func(x, y uint8) uint8 { return uint8(math.Round(float64(x) + (float64(y)-float64(x))*t)) }
	return color.RGBA{mix(a.R, b.R), mix(a.G, b.G), mix(a.B, b.B), 0xff}
}

// countPainted counts the frames painted as p.
func countPainted(frames []ggui.WindowFrame, p ggui.FramePaint) int {
	n := 0
	for _, fr := range frames {
		if fr.Painted == p {
			n++
		}
	}
	return n
}

// What moves under a Transform is placed in the window through it, and
// the frames that only it moves in are painted in part, as they would be
// painted whole; though the Transform moves it far from where it was laid
// out, so far that its own Rect would miss the region a frame paints.
func TestWhatMovesUnderATransformIsPaintedInPart(t *testing.T) {
	for _, tc := range []struct {
		name string
		wrap func(ggui.Widget) ggui.Widget
	}{
		{"moved far", func(w ggui.Widget) ggui.Widget { return widget.Transform(w).Translate(150, 90) }},
		{"turned", func(w ggui.Widget) ggui.Widget { return widget.Transform(w).Rotate(math.Pi / 7) }},
		{"scaled", func(w ggui.Widget) ggui.Widget { return widget.Transform(w).Scale(1.6) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frames := sameAsWhole(t, ggui.Sz(320, 220), func() (ggui.Builder, func(*ggui.WindowProbe)) {
				on := ggui.State(false)
				return func() ggui.Widget {
					return widget.Column(
						widget.EmptyBox().Size(300, 20).Fill(gray),
						widget.Padding(tc.wrap(fadingBox(on, ggui.Sz(30, 20))), 10),
					)
				}, func(*ggui.WindowProbe) { reactive.Set(on, true) }
			})
			if countPainted(frames, ggui.FramePartial) < 3 {
				t.Fatalf("frames %v, want the easing painted in part", frames)
			}
		})
	}
}

// What moves inside a ClipOval is painted in part too.
func TestWhatMovesInAClipOvalIsPaintedInPart(t *testing.T) {
	frames := sameAsWhole(t, ggui.Sz(200, 120), func() (ggui.Builder, func(*ggui.WindowProbe)) {
		on := ggui.State(false)
		return func() ggui.Widget {
			return topLeft(widget.Padding(widget.ClipOval(fadingBox(on, ggui.Sz(40, 40))), 20))
		}, func(*ggui.WindowProbe) { reactive.Set(on, true) }
	})
	if countPainted(frames, ggui.FramePartial) < 3 {
		t.Fatalf("frames %v, want the easing painted in part", frames)
	}
}

// A widget that turns its own drawing with Canvas.Transform as time goes,
// as a spinner might, repaints about itself, not the window.
func TestAWidgetTurningItsOwnDrawingRepaintsAboutItself(t *testing.T) {
	frames := sameAsWhole(t, ggui.Sz(320, 240), func() (ggui.Builder, func(*ggui.WindowProbe)) {
		on := ggui.State(false)
		var m ggui.Motion
		spinner := ggui.FromFuncs(
			func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(24, 24)) },
			func(dst *ggui.Canvas, r ggui.Rect) {
				v := m.Toggle(reactive.Get(on), ggui.FrameTime(), 200*time.Millisecond)
				turn := ggui.Affine{}.Rotate(v * math.Pi / 2).About(r.Center())
				dst.Transform(turn, func(dst *ggui.Canvas) {
					dst.FillRect(ggui.Rct(r.Origin.Add(ggui.Pt(4, 10)), ggui.Sz(16, 4)), blue)
				})
			},
		)
		return func() ggui.Widget {
			return widget.Column(widget.EmptyBox().Size(300, 200).Fill(gray), topLeft(spinner))
		}, func(*ggui.WindowProbe) { reactive.Set(on, true) }
	})
	partial := 0
	for _, fr := range frames {
		if fr.Painted != ggui.FramePartial {
			continue
		}
		partial++
		for _, d := range fr.Damage {
			if d.Size.W*d.Size.H > 0.25*320*240 {
				t.Fatalf("a frame painted %v, more than the spinner about: %v", d, frames)
			}
		}
	}
	if partial < 3 {
		t.Fatalf("frames %v, want the turn painted in part", frames)
	}
}
