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

// The tests here hold frames painted in part, in and around content that a
// clip cuts, to what painting them whole shows: what a widget draws past
// its clip is no part of what the widgets around the clip draw.

// striped are n rows 30 tall, every third with a shadow that reaches over
// its neighbours.
func striped(n int, w float64) []ggui.Widget {
	rows := make([]ggui.Widget, n)
	for i := range rows {
		b := widget.EmptyBox().Size(w-20, 24).Fill([]color.RGBA{gray, green, blue}[i%3])
		if i%3 == 0 {
			b.Shadow(ggui.ShadowStyle{Blur: 14, Spread: 3, Color: shade})
		}
		rows[i] = widget.Padding(b, 3)
	}
	return rows
}

// toggled runs a scene that alternates turning on over with scrolling
// offset, a few frames apart, so that what fades is painted in part from
// where every scroll left it.
func toggled(on *ggui.StateValue[bool], offset *ggui.StateValue[float64], to ...float64) func(*ggui.WindowProbe, int) bool {
	return func(_ *ggui.WindowProbe, i int) bool {
		if i%6 != 0 {
			return true
		}
		if k := i / 12; i%12 == 0 {
			reactive.Set(offset, to[k])
			return true
		}
		reactive.Set(on, !reactive.Peek(on))
		return i/12 < len(to)-1
	}
}

func TestWhatFadesInAScrolledColumnShowsAsPaintedWhole(t *testing.T) {
	frames := sameAsWholeAlong(t, ggui.Sz(200, 240), func() (ggui.Builder, func(*ggui.WindowProbe, int) bool) {
		on, offset := ggui.State(false), ggui.State(0.)
		return func() ggui.Widget {
			rows := striped(80, 160)
			rows[12] = fadingBox(on, ggui.Sz(120, 30))
			pane := widget.Box(widget.Scroll(widget.Column(rows...)).BindOffset(offset)).Size(160, 180)
			return widget.Column(widget.EmptyBox().Size(180, 30).Fill(red), widget.Box(pane).Shadow(ggui.ShadowStyle{Blur: 16, Color: shade}))
		}, toggled(on, offset, 200, 345, 362, 230)
	})
	if countPainted(frames, ggui.FramePartial) < 6 {
		t.Fatalf("frames %v, want the fades painted in part", frames)
	}
}

// The row that fades lies in a Scroll across inside a Scroll down, each
// cutting what the other shows.
func TestWhatFadesInNestedScrollsShowsAsPaintedWhole(t *testing.T) {
	frames := sameAsWholeAlong(t, ggui.Sz(200, 240), func() (ggui.Builder, func(*ggui.WindowProbe, int) bool) {
		on, offset, across := ggui.State(false), ggui.State(0.), ggui.State(35.)
		return func() ggui.Widget {
			inner := striped(20, 160)
			inner[6] = fadingBox(on, ggui.Sz(150, 30))
			rows := striped(60, 160)
			rows[5] = widget.Box(widget.Scroll(widget.Row(widget.Column(inner...), widget.EmptyBox().Size(200, 600).Fill(red))).Horizontal().BindOffset(across)).Width(150)
			rows[9] = widget.Box(widget.Scroll(widget.Column(striped(30, 140)...)).Offset(400)).Size(150, 90)
			return topLeft(widget.Box(widget.Scroll(widget.Column(rows...)).BindOffset(offset)).Size(170, 200))
		}, toggled(on, offset, 180, 310, 352, 240)
	})
	if countPainted(frames, ggui.FramePartial) < 6 {
		t.Fatalf("frames %v, want the fades painted in part", frames)
	}
}

// A Scroll's window grows, shrinks and moves while a row in it fades: the
// bounds a frame kept were cut to the window as it was.
func TestWhatFadesInAScrollThatResizesShowsAsPaintedWhole(t *testing.T) {
	frames := sameAsWholeAlong(t, ggui.Sz(200, 260), func() (ggui.Builder, func(*ggui.WindowProbe, int) bool) {
		on, tall, lead := ggui.State(false), ggui.State(60.), ggui.State(10.)
		return func() ggui.Widget {
				rows := striped(40, 160)
				rows[2] = fadingBox(on, ggui.Sz(120, 30))
				scroll := widget.Scroll(widget.Column(rows...))
				pane := ggui.View(tall, func(h float64) ggui.Widget { return widget.Box(scroll).Size(160, h) })
				return widget.Column(ggui.View(lead, func(h float64) ggui.Widget { return widget.EmptyBox().Size(180, h).Fill(red) }), pane)
			}, func(_ *ggui.WindowProbe, i int) bool {
				switch i {
				case 0, 8, 20:
					reactive.Set(on, !reactive.Peek(on))
				case 3:
					reactive.Set(tall, 200.)
				case 11:
					reactive.Set(lead, 45.)
				case 14:
					reactive.Set(tall, 80.)
				}
				return i < 20
			}
	})
	if countPainted(frames, ggui.FramePartial) < 6 {
		t.Fatalf("frames %v, want the fades painted in part", frames)
	}
}

// A widget opens a clip over its child as time goes by, with no layout:
// each frame shows more of the child than the clip of the last let show,
// within the widget's Rect or, where the clip reached past it already,
// further past it.
func TestAClipThatOpensWithTimeShowsAsPaintedWhole(t *testing.T) {
	for _, tc := range []struct {
		name string
		size ggui.Size
	}{
		{"within its Rect", ggui.Sz(140, 180)},
		{"past its Rect", ggui.Sz(140, 20)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frames := sameAsWhole(t, ggui.Sz(480, 400), func() (ggui.Builder, func(*ggui.WindowProbe)) {
				on := ggui.State(false)
				return func() ggui.Widget {
					var m ggui.Motion
					child := widget.Column(striped(6, 140)...)
					opening := ggui.FromFuncs(
						func(c ggui.Constraints, env ggui.Env) ggui.Size {
							ggui.MeasureWidget(child, ggui.Loose(ggui.Sz(140, math.Inf(1))), env)
							return c.Constrain(tc.size)
						},
						func(dst *ggui.Canvas, r ggui.Rect) {
							v := m.Toggle(reactive.Get(on), ggui.FrameTime(), 120*time.Millisecond)
							dst.Clip(ggui.Rct(r.Origin, ggui.Sz(140, 25+150*v))).Paint(child, ggui.Rct(r.Origin, ggui.Sz(140, 180)))
						},
					)
					return topLeft(widget.Column(widget.EmptyBox().Size(180, 20).Fill(red), opening))
				}, func(*ggui.WindowProbe) { reactive.Set(on, true) }
			})
			if countPainted(frames, ggui.FramePartial) < 3 {
				t.Fatalf("frames %v, want the easing painted in part", frames)
			}
		})
	}
}

// A widget opens a clip over a child 40 tall whose own child hangs far below
// it. What changes its look down there once the clip is open is painted in
// part, and through the child, though none of it showed in the last frame
// painted whole: with the clip shut, or open within the child's Rect.
func TestWhatAClipOpenedOverChangesAsPaintedWhole(t *testing.T) {
	for _, tc := range []struct {
		name string
		shut float64 // how tall the clip is until it opens
	}{{"from shut", 0}, {"from within the child", 25}} {
		t.Run(tc.name, func(t *testing.T) {
			frames := sameAsWholeAlong(t, ggui.Sz(480, 400), func() (ggui.Builder, func(*ggui.WindowProbe, int) bool) {
				open, look := ggui.State(false), ggui.State(0.)
				leaf := ggui.Leaf(func(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
					lc.Present()
					return c.Constrain(ggui.Sz(60, 30))
				}, func(pc *ggui.Paint) { pc.Canvas().FillRect(pc.Rect(), lerpColor(red, blue, pc.Get(look))) })
				// over is a widget of size that paints child at its corner, as big as at.
				over := func(child ggui.Widget, size, at ggui.Size, clip func(*ggui.Canvas, ggui.Point) *ggui.Canvas) ggui.Widget {
					return ggui.FromFuncs(func(c ggui.Constraints, env ggui.Env) ggui.Size {
						ggui.MeasureWidget(child, ggui.Loose(ggui.Sz(140, math.Inf(1))), env)
						return c.Constrain(size)
					}, func(dst *ggui.Canvas, r ggui.Rect) { clip(dst, r.Origin).Paint(child, ggui.Rct(r.Origin, at)) })
				}
				return func() ggui.Widget {
						long := widget.Column(widget.EmptyBox().Size(100, 160).Fill(green), leaf)
						small := over(long, ggui.Sz(100, 40), ggui.Sz(100, 190), func(dst *ggui.Canvas, _ ggui.Point) *ggui.Canvas { return dst })
						var m ggui.Motion
						return topLeft(over(small, ggui.Sz(140, 300), ggui.Sz(100, 40), func(dst *ggui.Canvas, at ggui.Point) *ggui.Canvas {
							v := m.Toggle(reactive.Get(open), ggui.FrameTime(), 120*time.Millisecond)
							return dst.Clip(ggui.Rct(at, ggui.Sz(140, tc.shut+(300-tc.shut)*v)))
						}))
					}, func(_ *ggui.WindowProbe, i int) bool {
						switch i {
						case 0:
							reactive.Set(open, true)
						case 20:
							reactive.Set(look, 1.)
						}
						return i < 20
					}
			})
			if countPainted(frames, ggui.FramePartial) == 0 {
				t.Fatalf("frames %v, want some painted in part", frames)
			}
		})
	}
}
