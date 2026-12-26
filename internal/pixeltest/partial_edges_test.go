package pixeltest_test

import (
	"fmt"
	"image/color"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/widget"
)

// eased is a widget of size that draws paint with how far it has eased,
// from 0 to 1 once on is set, with no signal of it read in layout.
func eased(size ggui.Size, on ggui.Source[bool], paint func(dst *ggui.Canvas, r ggui.Rect, v float64)) ggui.Widget {
	var m ggui.Motion
	return ggui.FromFuncs(
		func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(size) },
		func(dst *ggui.Canvas, r ggui.Rect) {
			paint(dst, r, m.Toggle(reactive.Get(on), ggui.FrameTime(), 64*time.Millisecond))
		})
}

// shaded is a widget of size that eases from blue to red.
func shaded(size ggui.Size, on ggui.Source[bool]) ggui.Widget {
	return eased(size, on, func(dst *ggui.Canvas, r ggui.Rect, v float64) {
		dst.FillRect(r, color.RGBA{uint8(255 * v), 0, uint8(255 * (1 - v)), 255})
	})
}

// stripes is a widget of size drawn in columns 4 wide.
func stripes(size ggui.Size) ggui.Widget {
	return ggui.FromFuncs(
		func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(size) },
		func(dst *ggui.Canvas, r ggui.Rect) {
			for x := 0.0; x < r.Size.W; x += 8 {
				dst.FillRect(ggui.Rct(r.Origin.Add(ggui.Pt(x, 0)), ggui.Sz(4, r.Size.H)), green)
			}
		})
}

func at(x, y float64, w ggui.Widget) ggui.Widget {
	return topLeft(widget.Box(w).Padding(ggui.EdgeInsets{Left: x, Top: y}))
}

// setOn is a scene whose one write sets on.
func setOn(build func(on ggui.Source[bool]) ggui.Widget) scene {
	return func() (ggui.Builder, func(*ggui.WindowProbe)) {
		on := ggui.State(false)
		return func() ggui.Widget { return build(on) }, func(*ggui.WindowProbe) { reactive.Set(on, true) }
	}
}

// paintedAs fails t unless one of frames was painted as want.
func paintedAs(t *testing.T, frames []ggui.WindowFrame, want ggui.FramePaint) {
	t.Helper()
	for _, fr := range frames {
		if fr.Painted == want {
			return
		}
	}
	t.Fatalf("no frame was painted %v: %v", want, frames)
}

// What changes under or in a blur shows as far as the blur spreads it, and
// a blur reads as far around what is painted again: a frame painted in part
// paints all a blur it reaches reads.
func TestABlurReachedByAFrameInPart(t *testing.T) {
	size := ggui.Sz(260, 200)
	for _, tc := range []struct {
		name  string
		build func(on ggui.Source[bool]) ggui.Widget
	}{
		{"glass beside", func(on ggui.Source[bool]) ggui.Widget {
			return widget.Stack(at(0, 0, stripes(ggui.Sz(260, 200))), at(60, 60, shaded(ggui.Sz(20, 20), on)),
				at(86, 40, widget.BackdropBlur(widget.EmptyBox().Size(80, 80), 6)))
		}},
		{"glass over", func(on ggui.Source[bool]) ggui.Widget {
			return widget.Stack(at(0, 0, stripes(ggui.Sz(260, 200))), at(100, 60, shaded(ggui.Sz(20, 20), on)),
				at(70, 40, widget.BackdropBlur(widget.EmptyBox().Size(80, 80), 6)))
		}},
		{"glass on glass", func(on ggui.Source[bool]) ggui.Widget {
			return widget.Stack(at(0, 0, stripes(ggui.Sz(260, 200))), at(20, 60, shaded(ggui.Sz(20, 20), on)),
				at(30, 40, widget.BackdropBlur(widget.EmptyBox().Size(50, 80), 4)),
				at(84, 40, widget.BackdropBlur(widget.EmptyBox().Size(50, 80), 4)))
		}},
		{"on glass", func(on ggui.Source[bool]) ggui.Widget {
			return widget.Stack(at(0, 0, stripes(ggui.Sz(260, 200))),
				at(70, 40, widget.BackdropBlur(widget.Align(shaded(ggui.Sz(20, 20), on)), 6)))
		}},
		{"in a blur", func(on ggui.Source[bool]) ggui.Widget {
			return at(60, 50, widget.Blur(widget.Row(stripes(ggui.Sz(50, 40)), shaded(ggui.Sz(20, 20), on), stripes(ggui.Sz(50, 40))), 4))
		}},
		{"in a clip in a blur", func(on ggui.Source[bool]) ggui.Widget {
			return at(60, 50, widget.Blur(widget.Box(widget.Row(stripes(ggui.Sz(50, 40)), shaded(ggui.Sz(20, 20), on), stripes(ggui.Sz(50, 40)))).Clip(), 4))
		}},
		{"beside a clip in a blur", func(on ggui.Source[bool]) ggui.Widget {
			return widget.Stack(at(60, 50, widget.Blur(widget.Box(stripes(ggui.Sz(80, 60))).Clip(), 4)), at(50, 70, shaded(ggui.Sz(20, 20), on)))
		}},
		{"glass that drifts", func(on ggui.Source[bool]) ggui.Widget {
			return widget.Stack(at(0, 0, stripes(ggui.Sz(260, 200))), at(80, 60, eased(ggui.Sz(60, 40), on, func(dst *ggui.Canvas, r ggui.Rect, v float64) {
				dst.BackdropBlur(ggui.Rct(r.Origin.Add(ggui.Pt(8*v, 0)), r.Size), 0, 4)
			})))
		}},
		{"a blur that widens", func(on ggui.Source[bool]) ggui.Widget {
			return widget.Stack(at(0, 0, stripes(ggui.Sz(260, 200))), at(80, 60, eased(ggui.Sz(60, 40), on, func(dst *ggui.Canvas, r ggui.Rect, v float64) {
				dst.Blur(r, 1+3*v, func(dst *ggui.Canvas) { dst.FillRect(r, red) })
			})))
		}},
		{"glass that thickens", func(on ggui.Source[bool]) ggui.Widget {
			return widget.Stack(at(0, 0, stripes(ggui.Sz(260, 200))), at(80, 60, eased(ggui.Sz(60, 40), on, func(dst *ggui.Canvas, r ggui.Rect, v float64) {
				dst.BackdropBlur(r, 0, 1+9*v)
			})))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) { sameAsWhole(t, size, setOn(tc.build)) })
	}
}

// A frame a Scroll contains paints all that a blur it reaches reads.
func TestABlurReachedByAContainedFrame(t *testing.T) {
	scrolled := func(w ggui.Widget) ggui.Widget {
		var rows []ggui.Widget
		for i := range 20 {
			rows = append(rows, widget.EmptyBox().Size(100, 10).Fill([]color.Color{red, green, blue}[i%3]))
			if i == 8 && w != nil {
				rows = append(rows, w)
			}
		}
		return widget.Box(widget.Scroll(widget.Column(rows...))).Size(100, 80)
	}
	for _, tc := range []struct {
		name  string
		build func(on ggui.Source[bool]) ggui.Widget
	}{
		{"glass over its edge", func(ggui.Source[bool]) ggui.Widget {
			return widget.Stack(at(0, 0, stripes(ggui.Sz(260, 200))), at(40, 40, scrolled(nil)), at(110, 50, widget.BackdropBlur(widget.EmptyBox().Size(60, 40), 5)))
		}},
		{"glass beside", func(ggui.Source[bool]) ggui.Widget {
			return widget.Stack(at(0, 0, stripes(ggui.Sz(260, 200))), at(40, 40, scrolled(nil)), at(146, 50, widget.BackdropBlur(widget.EmptyBox().Size(60, 40), 5)))
		}},
		{"in a blur", func(ggui.Source[bool]) ggui.Widget { return at(40, 40, widget.Blur(scrolled(nil), 4)) }},
		{"glass beside that thickens", func(on ggui.Source[bool]) ggui.Widget {
			return widget.Stack(at(0, 0, stripes(ggui.Sz(260, 200))), at(40, 40, scrolled(nil)), at(150, 50, eased(ggui.Sz(30, 40), on, func(dst *ggui.Canvas, r ggui.Rect, v float64) {
				dst.BackdropBlur(r, 0, 1+7*v)
			})))
		}},
		{"a blur beside", func(ggui.Source[bool]) ggui.Widget {
			return widget.Stack(at(40, 40, scrolled(nil)), at(130, 50, widget.Blur(stripes(ggui.Sz(60, 40)), 4)))
		}},
		{"a blur in it", func(ggui.Source[bool]) ggui.Widget {
			return at(40, 40, scrolled(widget.Blur(stripes(ggui.Sz(60, 30)), 4)))
		}},
		{"glass in it", func(ggui.Source[bool]) ggui.Widget {
			return at(40, 40, scrolled(widget.Stack(stripes(ggui.Sz(100, 30)), widget.BackdropBlur(widget.EmptyBox().Size(60, 30), 4))))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frames := sameAsWholeAlong(t, ggui.Sz(260, 200), func() (ggui.Builder, func(*ggui.WindowProbe, int) bool) {
				on := ggui.State(false)
				return func() ggui.Widget { return tc.build(on) }, func(p *ggui.WindowProbe, i int) bool {
					if i == 0 {
						reactive.Set(on, true)
					}
					p.Trackpad(ggui.Pt(60, 60), ggui.Pt(0, -7))
					return i < 8
				}
			})
			paintedAs(t, frames, ggui.FrameContained)
		})
	}
}

// A region that ends within a pixel paints that whole pixel row, and what
// a clip that starts further into it shows there.
func TestARegionEndingWithinAPixel(t *testing.T) {
	for _, frac := range []float64{0, 0.2, 0.3, 0.5, 0.7} {
		for _, off := range []float64{0.1, 0.2, 0.4, 0.6} {
			t.Run(fmt.Sprint(frac, "+", off), func(t *testing.T) {
				frames := sameAsWhole(t, ggui.Sz(160, 120), setOn(func(on ggui.Source[bool]) ggui.Widget {
					// The region ends motionSlack, 4, past the box.
					clipped := func() ggui.Widget {
						return widget.Box(widget.EmptyBox().Size(60, 30).Fill(green)).Size(60, 30).Clip()
					}
					return widget.Stack(at(40+frac, 40+frac, shaded(ggui.Sz(20, 20), on)),
						at(40, 64+frac+off, clipped()), at(64+frac+off, 30, clipped()))
				}))
				paintedAs(t, frames, ggui.FramePartial)
			})
		}
	}
}
