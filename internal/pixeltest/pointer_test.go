package pixeltest_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/framestats"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// A widget that reads where the pointer is in its Paint, as a tooltip
// does, is painted again as the pointer moves: in part, where it drew, as
// one that reads the time is. These tests move the pointer across such
// widgets with everything around them that could make that wrong, and
// hold each frame to what painting it whole shows.

// path is n points from a to b, the last at b.
func path(a, b ggui.Point, n int) []ggui.Point {
	out := make([]ggui.Point, n)
	for i := range out {
		f := float64(i+1) / float64(n)
		out[i] = ggui.Pt(a.X+(b.X-a.X)*f, a.Y+(b.Y-a.Y)*f)
	}
	return out
}

// along moves the pointer along points, one a frame, through the tree
// build makes; then, when given, does then.
func along(build func() ggui.Widget, points []ggui.Point, then func(p *ggui.WindowProbe, i int)) walk {
	return func() (ggui.Builder, func(*ggui.WindowProbe, int) bool) {
		return build, func(p *ggui.WindowProbe, i int) bool {
			if then != nil {
				then(p, i)
			}
			p.Move(points[i])
			return i+1 < len(points)
		}
	}
}

// follower is a size-sized panel that marks where the pointer is over it,
// within its own Rect, with a dot of col: a widget whose look follows the
// pointer and nothing else.
func follower(size ggui.Size, col color.Color) ggui.Widget {
	return ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size {
		return c.Constrain(size)
	}, func(dst *ggui.Canvas, r ggui.Rect) {
		dst.FillRect(r, gray)
		if p, ok := dst.Pointer(); ok && r.Grow(-6).Contains(p) {
			dst.FillCircle(p, 5, col)
		}
	})
}

// paintedIn counts the frames painted in part, and fails t unless each lies
// within area.
func paintedIn(t *testing.T, frames []ggui.WindowFrame, area ggui.Rect) int {
	t.Helper()
	n := 0
	for i, fr := range frames {
		if fr.Painted != ggui.FramePartial {
			continue
		}
		n++
		for _, d := range fr.Damage {
			if d.Intersect(area) != d {
				t.Fatalf("frame %d painted %v, want within %v", i, fr.Damage, area)
			}
		}
	}
	return n
}

// counts is how many frames were painted each way.
func counts(frames []ggui.WindowFrame) map[ggui.FramePaint]int {
	m := map[ggui.FramePaint]int{}
	for _, fr := range frames {
		m[fr.Painted]++
	}
	return m
}

// A pointer moving over a widget that follows it paints that widget alone,
// in part, and what lies beside it is left as it was.
func TestAMovingPointerPaintsWhatFollowsItInPart(t *testing.T) {
	before := framestats.Read().Pointer
	frames := sameAsWholeAlong(t, ggui.Sz(260, 120), along(func() ggui.Widget {
		return topLeft(widget.Row(follower(ggui.Sz(100, 80), red), widget.EmptyBox().Size(100, 80).Fill(green)))
	}, path(ggui.Pt(10, 10), ggui.Pt(90, 70), 12), nil))
	if n := paintedIn(t, frames, ggui.Rct(ggui.Pt(0, 0), ggui.Sz(110, 90))); n < 12 {
		t.Fatalf("%d frames painted in part, want each the pointer moved in: %v", n, counts(frames))
	}
	if got := framestats.Read().Pointer - before; got < 12 {
		t.Fatalf("%d frames counted as painted in part for the pointer, want 12", got)
	}
}

// A widget that draws at the pointer wherever it is, past its own Rect,
// draws where no region of a frame painted in part reaches: such a frame
// is painted whole.
func TestAPointerFollowerDrawingPastItsBoundsPaintsWhole(t *testing.T) {
	frames := sameAsWholeAlong(t, ggui.Sz(260, 120), along(func() ggui.Widget {
		spot := ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size { return ggui.Sz(40, 40) }, func(dst *ggui.Canvas, r ggui.Rect) {
			dst.FillRect(r, blue)
			if p, ok := dst.Pointer(); ok {
				dst.FillCircle(p, 6, red)
			}
		})
		return topLeft(widget.Row(spot, widget.EmptyBox().Size(160, 80).Fill(green)))
	}, path(ggui.Pt(20, 20), ggui.Pt(200, 60), 10), nil))
	if counts(frames)[ggui.FrameWhole] == 0 {
		t.Fatalf("no frame painted whole for a dot drawn past its widget: %v", counts(frames))
	}
}

// A widget that reads the pointer under a Transform is placed in the window
// where the Transform takes what it draws: a move paints it in part, as a
// whole frame would.
func TestAPointerReaderUnderATransformPaintsInPart(t *testing.T) {
	frames := sameAsWholeAlong(t, ggui.Sz(260, 120), along(func() ggui.Widget {
		return topLeft(widget.Row(widget.Transform(follower(ggui.Sz(100, 80), red)).Rotate(0.1), widget.EmptyBox().Size(100, 80).Fill(green)))
	}, path(ggui.Pt(10, 10), ggui.Pt(90, 70), 8), nil))
	for i, fr := range frames[:8] {
		if fr.Painted != ggui.FramePartial {
			t.Fatalf("frame %d was painted %v, want partial: %v", i, fr.Painted, counts(frames))
		}
	}
}

// A pointer reader under a shape clip (identity affine transform) stays placed
// in window coordinates and paints in part with pixel-identical output.
func TestAPointerReaderUnderAShapeClipPaintsInPart(t *testing.T) {
	frames := sameAsWholeAlong(t, ggui.Sz(260, 120), along(func() ggui.Widget {
		return topLeft(widget.Row(widget.ClipOval(follower(ggui.Sz(100, 80), red)), widget.EmptyBox().Size(100, 80).Fill(green)))
	}, path(ggui.Pt(10, 10), ggui.Pt(90, 70), 8), nil))
	for i, fr := range frames[:8] {
		if fr.Painted != ggui.FramePartial {
			t.Fatalf("frame %d was painted %v, want partial: %v", i, fr.Painted, counts(frames))
		}
	}
}

// Painted in part, a pointer reader under another widget stays under it,
// and one over another stays over it.
func TestAPointerReaderUnderAndOverOthersInAStack(t *testing.T) {
	sameAsWholeAlong(t, ggui.Sz(260, 160), along(func() ggui.Widget {
		under := widget.Stack(follower(ggui.Sz(120, 100), red), widget.Align(widget.EmptyBox().Size(50, 50).Fill(shade)).At(0.5, 0.5))
		over := widget.Stack(widget.EmptyBox().Size(120, 100).Fill(blue), widget.Align(follower(ggui.Sz(60, 60), green)).At(0.5, 0.5))
		return topLeft(widget.Row(under, over).Gap(8))
	}, path(ggui.Pt(10, 10), ggui.Pt(240, 90), 16), nil))
}

// A pointer reader that draws a shadow around the dot, past the dot, and
// one inside a panel with a shadow of its own, show as painted whole.
func TestAPointerReaderWithShadows(t *testing.T) {
	sameAsWholeAlong(t, ggui.Sz(280, 160), along(func() ggui.Widget {
		lit := ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size { return ggui.Sz(120, 100) }, func(dst *ggui.Canvas, r ggui.Rect) {
			dst.FillRect(r, gray)
			if p, ok := dst.Pointer(); ok && r.Contains(p) {
				dst.Shadow(ggui.Rct(p.Add(ggui.Pt(-8, -8)), ggui.Sz(16, 16)), 4, ggui.ShadowStyle{Blur: 10, Spread: 2, Color: shade})
			}
		})
		framed := widget.Box(follower(ggui.Sz(100, 80), red)).Pad(4).Shadow(ggui.ShadowStyle{Blur: 14, Color: shade})
		return topLeft(widget.Row(lit, framed).Gap(24))
	}, path(ggui.Pt(5, 5), ggui.Pt(250, 90), 18), nil))
}

// A pointer reader painted through a layer, at half opacity, and one under
// a BackdropBlur that reads what lies behind it.
func TestAPointerReaderInALayerAndUnderABlur(t *testing.T) {
	sameAsWholeAlong(t, ggui.Sz(280, 140), along(func() ggui.Widget {
		faded := widget.Opacity(follower(ggui.Sz(100, 80), red), 0.5)
		glass := widget.Box(widget.BackdropBlur(widget.EmptyBox().Size(60, 40), 4)).Size(60, 40)
		blurred := widget.Stack(follower(ggui.Sz(120, 100), blue), widget.Align(glass).At(0.5, 0.5))
		return topLeft(widget.Row(faded, blurred).Gap(12))
	}, path(ggui.Pt(10, 10), ggui.Pt(220, 90), 16), nil))
}

// Rows that fade a highlight in as the pointer crosses them, buttons, each
// painted again as it is touched and as it fades.
func TestHoverHighlightsFadingAsThePointerCrossesRows(t *testing.T) {
	sameAsWholeAlong(t, ggui.Sz(240, 200), along(func() ggui.Widget {
		return topLeft(widget.Column(
			ui.Tooltip(ui.Button("First", nil).Ghost(), "the first"),
			ui.Button("Second", nil).Ghost(),
			ui.Tooltip(ui.Button("Third", nil).Ghost(), "the third"),
			ui.Button("Fourth", nil).Ghost(),
		).Gap(4))
	}, path(ggui.Pt(20, 4), ggui.Pt(30, 150), 14), nil))
}

// A tooltip is painted again as the pointer moves onto its anchor, in
// part, and a move across the rest of the window, which changes nothing it
// shows, paints nothing; the frame it opens in is painted whole, as it opens
// past its anchor.
func TestATooltipIsPaintedInPartAsThePointerReachesItAndOpensWhole(t *testing.T) {
	frames := sameAsWholeAlong(t, ggui.Sz(260, 160), along(func() ggui.Widget {
		anchor := widget.EmptyBox().Size(60, 24).Fill(blue)
		return topLeft(widget.Column(ui.Tooltip(anchor, "A tip that runs past its anchor").Delay(500*time.Millisecond), widget.EmptyBox().Size(200, 80).Fill(green)))
	}, path(ggui.Pt(150, 100), ggui.Pt(30, 12), 8), nil))
	moves := counts(frames[:8])
	if moves[ggui.FrameWhole] != 0 || moves[ggui.FrameSkipped] < 4 || moves[ggui.FramePartial] == 0 {
		t.Fatalf("want the moves across the window skipped and the one onto the anchor painted in part: %v", moves)
	}
	if counts(frames)[ggui.FrameWhole] == 0 {
		t.Fatalf("the tooltip opening painted no frame whole: %v", counts(frames))
	}
}

// A hover card opens an overlay as the pointer rests on its anchor: the
// frame is painted whole.
func TestAHoverCardOpeningPaintsWhole(t *testing.T) {
	sameAsWholeAlong(t, ggui.Sz(300, 220), along(func() ggui.Widget {
		card := ui.HoverCard(widget.EmptyBox().Size(80, 24).Fill(blue), widget.EmptyBox().Size(120, 60).Fill(red))
		return topLeft(widget.Column(card, widget.EmptyBox().Size(200, 60).Fill(green)).Gap(8))
	}, path(ggui.Pt(200, 150), ggui.Pt(40, 12), 6), nil))
}

// A pointer reader that also paints a signal it reads, written as the
// pointer moves, is painted whole for the write.
func TestAPointerReaderReadingASignalWrittenAsItMoves(t *testing.T) {
	var level *ggui.StateValue[float64]
	frames := sameAsWholeAlong(t, ggui.Sz(260, 120), func() (ggui.Builder, func(*ggui.WindowProbe, int) bool) {
		level = ggui.State(0.0)
		lv := level
		build, act := along(func() ggui.Widget {
			bar := ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size { return ggui.Sz(100, 80) }, func(dst *ggui.Canvas, r ggui.Rect) {
				dst.FillRect(r, gray)
				dst.FillRect(ggui.Rct(r.Origin, ggui.Sz(r.Size.W*reactive.Peek(lv), 10)), blue)
				if p, ok := dst.Pointer(); ok && r.Contains(p) {
					dst.FillCircle(p, 4, red)
				}
			})
			return topLeft(widget.Row(bar, widget.EmptyBox().Size(100, 80).Fill(green)))
		}, path(ggui.Pt(10, 20), ggui.Pt(90, 70), 8), func(p *ggui.WindowProbe, i int) {
			if i == 3 {
				reactive.Set(lv, 0.7)
			}
		})()
		return build, act
	})
	if frames[3].Painted != ggui.FrameWhole {
		t.Fatalf("the frame after the write was painted %v, want whole", frames[3].Painted)
	}
}

// The theme changing as the pointer moves paints the frame whole.
func TestAThemeChangeAsThePointerMovesPaintsWhole(t *testing.T) {
	frames := sameAsWholeAlong(t, ggui.Sz(260, 160), func() (ggui.Builder, func(*ggui.WindowProbe, int) bool) {
		th := ggui.State(theme.Default())
		build, act := along(func() ggui.Widget {
			return theme.Provide(th, topLeft(widget.Column(ui.Tooltip(ui.Button("Themed", nil), "tip"), follower(ggui.Sz(100, 60), red)).Gap(8)))
		}, path(ggui.Pt(10, 60), ggui.Pt(90, 100), 6), func(p *ggui.WindowProbe, i int) {
			if i == 2 {
				reactive.Set(th, theme.Dark())
			}
		})()
		return build, act
	})
	if frames[2].Painted != ggui.FrameWhole {
		t.Fatalf("the frame after the theme changed was painted %v, want whole", frames[2].Painted)
	}
}

// A signal two windows share, written in the other's frame, paints whole
// the frame of this one that a pointer move would have painted in part,
// as the windows of an App run their frames on the one goroutine.
func TestAWriteInAnotherWindowPaintsThePointersFrameWhole(t *testing.T) {
	shared := ggui.State(0.2)
	reader := ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size { return ggui.Sz(100, 80) }, func(dst *ggui.Canvas, r ggui.Rect) {
		dst.FillRect(ggui.Rct(r.Origin, ggui.Sz(r.Size.W*reactive.Peek(shared), r.Size.H)), blue)
		if p, ok := dst.Pointer(); ok && r.Contains(p) {
			dst.FillCircle(p, 4, red)
		}
	})
	a := ggui.NewWindowProbe(func() ggui.Widget { return topLeft(widget.Row(reader, widget.EmptyBox().Size(100, 80).Fill(green))) }, ggui.Sz(220, 100))
	defer a.Close()
	b := ggui.NewWindowProbe(func() ggui.Widget { return widget.EmptyBox().Fill(gray) }, ggui.Sz(50, 50))
	defer b.Close()
	a.Run(refresh, 30)
	b.Run(refresh, 30)
	a.Move(ggui.Pt(20, 20))
	if fr := a.Step(refresh); fr.Painted != ggui.FramePartial {
		t.Fatalf("a move alone was painted %v, want in part", fr.Painted)
	}
	b.Step(refresh)
	reactive.Set(shared, 0.9)
	b.Step(refresh)
	a.Move(ggui.Pt(30, 30))
	if fr := a.Step(refresh); fr.Painted != ggui.FrameWhole {
		t.Fatalf("a move after the other window wrote what this one paints was painted %v, want whole", fr.Painted)
	}
}

// A property set between frames, as posted work or an image that finished
// loading sets one, paints the move's frame whole: one that changes the
// size asks for a layout, and one that changes only how the widget looks,
// set outside a rebuild, comes with the Repaint its documentation asks for.
func TestAPropertySetAsThePointerMovesPaintsWhole(t *testing.T) {
	for _, tc := range []struct {
		name string
		set  func(b *widget.BoxWidget, p *ggui.WindowProbe)
	}{
		{"a size", func(b *widget.BoxWidget, _ *ggui.WindowProbe) { b.Size(80, 60) }},
		{"a color, repainted", func(b *widget.BoxWidget, p *ggui.WindowProbe) {
			b.Fill(blue)
			p.Window().Repaint()
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frames := sameAsWholeAlong(t, ggui.Sz(260, 120), func() (ggui.Builder, func(*ggui.WindowProbe, int) bool) {
				beside := widget.EmptyBox().Size(100, 80).Fill(green)
				return along(func() ggui.Widget {
					return topLeft(widget.Row(follower(ggui.Sz(100, 80), red), beside))
				}, path(ggui.Pt(10, 10), ggui.Pt(90, 70), 6), func(p *ggui.WindowProbe, i int) {
					if i == 2 {
						tc.set(beside, p)
					}
				})()
			})
			if frames[2].Painted != ggui.FrameWhole {
				t.Fatalf("the frame after the property was set was painted %v, want whole", frames[2].Painted)
			}
		})
	}
}

// lane is a size-sized panel with a lane along its right edge that thickens
// while the pointer is in it, as a scrollbar does: a widget that reads only
// whether the pointer is over a part of it.
func lane(size ggui.Size, col color.Color) ggui.Widget {
	return ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size {
		return c.Constrain(size)
	}, func(dst *ggui.Canvas, r ggui.Rect) {
		dst.FillRect(r, gray)
		track := ggui.Rct(ggui.Pt(r.Origin.X+r.Size.W-12, r.Origin.Y), ggui.Sz(12, r.Size.H))
		w := 3.0
		if dst.PointerIn(track) {
			w = 8
		}
		dst.FillRect(ggui.Rct(ggui.Pt(track.Origin.X+track.Size.W-w-2, track.Origin.Y), ggui.Sz(w, track.Size.H)), col)
	})
}

// A widget that asks only whether the pointer is in its lane is painted
// again as the pointer crosses into or out of the lane, in part, and a move
// across the rest of it paints nothing.
func TestAMovingPointerPaintsWhatAsksWhetherItIsInOnlyAsItCrosses(t *testing.T) {
	across := path(ggui.Pt(10, 40), ggui.Pt(150, 50), 8)  // over the panel, short of the lane
	into := path(ggui.Pt(150, 50), ggui.Pt(194, 52), 2)   // into the lane at the last
	within := path(ggui.Pt(194, 52), ggui.Pt(196, 70), 3) // along it
	out := path(ggui.Pt(196, 70), ggui.Pt(120, 70), 1)    // out
	points := append(append(append(across, into...), within...), out...)
	frames := sameAsWholeAlong(t, ggui.Sz(400, 200), along(func() ggui.Widget {
		return topLeft(widget.Row(lane(ggui.Sz(200, 100), blue), widget.EmptyBox().Size(40, 80).Fill(green)))
	}, points, nil))
	painted := 0
	for i, fr := range frames[:len(points)] {
		switch fr.Painted {
		case ggui.FrameWhole:
			t.Fatalf("frame %d was painted whole: %v", i, counts(frames))
		case ggui.FramePartial:
			painted++
		}
	}
	if painted != 2 {
		t.Fatalf("%d frames painted the panel again, want the two the pointer crossed the lane's edge in: %v", painted, counts(frames))
	}
}

// Under a Transform, whether the pointer is in the lane is read where the
// Transform takes it, and the frames show what painting them whole does.
func TestAPointerInReaderUnderATransformShowsAsPaintedWhole(t *testing.T) {
	sameAsWholeAlong(t, ggui.Sz(400, 200), along(func() ggui.Widget {
		return topLeft(widget.Row(widget.Transform(lane(ggui.Sz(200, 100), blue)).Rotate(0.08), widget.EmptyBox().Size(40, 80).Fill(green)))
	}, path(ggui.Pt(150, 20), ggui.Pt(215, 95), 16), nil))
}

// A panel that asks whether the pointer is in its lane, holding a widget
// that follows the pointer, is painted again around that widget as the
// pointer moves over it, and, its lane not crossed, shows what it showed:
// the frame stays painted in part.
func TestAPointerInReaderAroundWhatFollowsThePointerStaysInPart(t *testing.T) {
	frames := sameAsWholeAlong(t, ggui.Sz(400, 200), along(func() ggui.Widget {
		inner := widget.Align(follower(ggui.Sz(60, 50), red)).At(0.3, 0.5)
		return topLeft(widget.Row(widget.Stack(lane(ggui.Sz(200, 100), blue), inner), widget.EmptyBox().Size(40, 80).Fill(green)))
	}, path(ggui.Pt(45, 35), ggui.Pt(80, 60), 8), nil))
	for i, fr := range frames[:8] {
		if fr.Painted == ggui.FrameWhole {
			t.Fatalf("frame %d was painted whole: %v", i, counts(frames))
		}
	}
}

// A scroll's thumb thickening as the pointer reaches it repaints the bar's
// lane alone, in part, however much of the window the scroll fills.
func TestAScrollThumbEasingAsThePointerReachesItPaintsItsLane(t *testing.T) {
	points := append(path(ggui.Pt(100, 60), ggui.Pt(296, 60), 2), path(ggui.Pt(296, 60), ggui.Pt(296, 62), 10)...)
	frames := sameAsWholeAlong(t, ggui.Sz(300, 200), along(func() ggui.Widget {
		return topLeft(widget.Box(widget.Scroll(widget.Column(
			widget.EmptyBox().Size(300, 300).Fill(green), widget.EmptyBox().Size(300, 300).Fill(blue),
		))).Size(300, 200))
	}, points, nil))
	for i, fr := range frames[2:len(points)] {
		if fr.Painted == ggui.FrameWhole {
			t.Fatalf("frame %d was painted whole: %v", i+2, counts(frames))
		}
	}
	// The lane, with what the thumb's hit region reaches around it.
	if n := paintedIn(t, frames[2:], ggui.Rct(ggui.Pt(230, 0), ggui.Sz(70, 200))); n == 0 {
		t.Fatalf("no frame painted the thumb in part: %v", counts(frames))
	}
}
