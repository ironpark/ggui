package pixeltest_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/widget"
)

// A frame painted in part keeps the overlays of the last whole one where
// it paints neither them nor the widgets that queued them. These tests
// move the pointer beside, under and across open overlays and hold each
// frame to what painting it whole shows.

// card is a size-sized panel that, while the pointer is in it or always
// when open, floats a card of col at at over everything, as a hover card
// does: the card lies apart from the widget that queues it.
func card(size ggui.Size, at ggui.Rect, col color.Color, open bool) ggui.Widget {
	return ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size {
		return c.Constrain(size)
	}, func(dst *ggui.Canvas, r ggui.Rect) {
		dst.FillRect(r, gray)
		if open || dst.PointerIn(r) {
			dst.Overlay(func(dst *ggui.Canvas) { dst.FillRect(at, col) })
		}
	})
}

// An open overlay away from what follows the pointer is kept: the frames
// the pointer moves in are painted in part.
func TestAMoveBesideAnOpenOverlayPaintsInPart(t *testing.T) {
	frames := sameAsWholeAlong(t, ggui.Sz(400, 200), along(func() ggui.Widget {
		return topLeft(widget.Row(
			card(ggui.Sz(60, 60), ggui.Rct(ggui.Pt(0, 120), ggui.Sz(80, 60)), red, true),
			widget.EmptyBox().Size(80, 10),
			follower(ggui.Sz(150, 100), blue),
		))
	}, path(ggui.Pt(200, 30), ggui.Pt(260, 70), 8), nil))
	for i, fr := range frames[1:8] {
		if fr.Painted == ggui.FrameWhole {
			t.Fatalf("frame %d was painted whole: %v", i+1, counts(frames))
		}
	}
}

// What follows the pointer under an open overlay, or beside the widget
// that queued it, has the frame painted whole: the overlay stays over it.
func TestAMoveUnderAnOpenOverlayShowsAsPaintedWhole(t *testing.T) {
	sameAsWholeAlong(t, ggui.Sz(400, 200), along(func() ggui.Widget {
		return topLeft(widget.Row(
			card(ggui.Sz(60, 60), ggui.Rct(ggui.Pt(200, 20), ggui.Sz(60, 40)), red, true),
			widget.EmptyBox().Size(80, 10),
			follower(ggui.Sz(150, 100), blue),
		))
	}, path(ggui.Pt(150, 10), ggui.Pt(280, 70), 10), nil))
}

// An overlay that closes as the pointer leaves the widget that queued it,
// with the card far from both, is cleared: no frame keeps it.
func TestAnOverlayClosingAsThePointerLeavesItsWidgetIsCleared(t *testing.T) {
	frames := sameAsWholeAlong(t, ggui.Sz(400, 200), along(func() ggui.Widget {
		return topLeft(widget.Row(
			card(ggui.Sz(60, 60), ggui.Rct(ggui.Pt(300, 140), ggui.Sz(80, 40)), red, false),
			follower(ggui.Sz(150, 100), blue),
		))
	}, append(path(ggui.Pt(10, 10), ggui.Pt(40, 40), 3), path(ggui.Pt(40, 40), ggui.Pt(150, 50), 6)...), nil))
	if c := counts(frames); c[ggui.FramePartial] == 0 {
		t.Fatalf("no frame was painted in part: %v", c)
	}
}

// pulsingCard is card, open, whose own panel flashes for half a second once
// on is set, as a button eases its hover under an open tooltip, and whose
// card shows how far it is along.
func pulsingCard(size ggui.Size, at ggui.Rect, on ggui.Readable[bool]) ggui.Widget {
	var start time.Time
	return ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size {
		return c.Constrain(size)
	}, func(dst *ggui.Canvas, r ggui.Rect) {
		now := ggui.FrameTime()
		if reactive.Get(on) && start.IsZero() {
			start = now
		}
		col, k := gray, 0.0
		if !start.IsZero() && now.Sub(start) < 500*time.Millisecond {
			now = ggui.Now()
			k = float64(now.Sub(start)) / float64(500*time.Millisecond)
			if now.Sub(start)/(64*time.Millisecond)%2 == 0 {
				col = blue
			}
		}
		dst.FillRect(r, col)
		dst.Overlay(func(dst *ggui.Canvas) {
			dst.FillRect(at, red)
			dst.FillRect(ggui.Rct(at.Origin, ggui.Sz(at.Size.W*k, at.Size.H)), green)
		})
	})
}

// A widget that moves with time under the overlay it keeps open, the card
// changing with it, is painted in part, the card with it.
func TestAWidgetMovingUnderItsOpenOverlayPaintsInPart(t *testing.T) {
	frames := sameAsWhole(t, ggui.Sz(400, 300), func() (ggui.Builder, func(*ggui.WindowProbe)) {
		on := ggui.State(false)
		return func() ggui.Widget {
				return topLeft(widget.Row(
					pulsingCard(ggui.Sz(60, 40), ggui.Rct(ggui.Pt(10, 60), ggui.Sz(80, 30)), on),
					widget.EmptyBox().Size(300, 250).Fill(green),
				))
			}, func(*ggui.WindowProbe) {
				reactive.Set(on, true)
			}
	})
	if c := counts(frames); c[ggui.FrameWhole] > 1 || c[ggui.FramePartial] < 10 {
		t.Fatalf("frames %v, want all but the first painted in part", c)
	}
}
