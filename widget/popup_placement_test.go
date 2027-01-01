package widget_test

import (
	"math"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)

// Floating panels are placed as a Base UI positioner places its popup:
// 5px inside the window's edges, flipping when the side asked for has no
// room that far inside.
func TestPlacePopupKeepsCollisionPaddingFromEdges(t *testing.T) {
	t.Parallel()
	screen, size := ggui.Sz(400, 300), ggui.Sz(100, 50)
	for _, c := range []struct {
		name   string
		anchor ggui.Rect
		side   widget.PopupSide
		align  widget.PopupAlignment
		rtl    bool
		want   ggui.Point
		on     widget.PopupSide
	}{
		{"centered over an anchor at the left edge", ggui.Rct(ggui.Pt(0, 100), ggui.Sz(40, 20)), widget.PopupTop, widget.PopupCenter, false, ggui.Pt(5, 46), widget.PopupTop},
		{"centered over an anchor at the right edge", ggui.Rct(ggui.Pt(360, 100), ggui.Sz(40, 20)), widget.PopupTop, widget.PopupCenter, false, ggui.Pt(295, 46), widget.PopupTop},
		// 56px above the anchor less the 4px gap is room for 50 flush
		// against the top, and not 5px inside it.
		{"over an anchor with room only flush against the top", ggui.Rct(ggui.Pt(150, 56), ggui.Sz(40, 20)), widget.PopupTop, widget.PopupCenter, false, ggui.Pt(120, 80), widget.PopupBottom},
		{"beside an anchor at the bottom edge", ggui.Rct(ggui.Pt(150, 280), ggui.Sz(40, 20)), widget.PopupRight, widget.PopupStart, false, ggui.Pt(194, 245), widget.PopupRight},
		{"inline end resolves right in LTR", ggui.Rct(ggui.Pt(150, 100), ggui.Sz(40, 20)), widget.PopupInlineEnd, widget.PopupStart, false, ggui.Pt(194, 100), widget.PopupRight},
		{"inline end resolves left in RTL", ggui.Rct(ggui.Pt(150, 100), ggui.Sz(40, 20)), widget.PopupInlineEnd, widget.PopupStart, true, ggui.Pt(46, 100), widget.PopupLeft},
	} {
		got, on, _ := widget.PlacePopup(screen, widget.PopupPlacement{
			Anchor: c.anchor,
			Size:   size,
			Side:   c.side,
			Align:  c.align,
			Gap:    4,
			RTL:    c.rtl,
		})
		if got.Origin != c.want || on != c.on {
			t.Errorf("%s: at %v on side %v, want %v on side %v", c.name, got.Origin, on, c.want, c.on)
		}
	}
}

// SpareHeight takes no number that is none, and leaves a low window's popup a
// quarter of it.
func TestPopupSpareHeight(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ spare, want float64 }{
		{96, 204}, {math.NaN(), 290}, {math.Inf(1), 290}, {math.Inf(-1), 290}, {-5, 290}, {300, 75}, {1000, 75},
	} {
		for _, side := range []widget.PopupSide{widget.PopupRight, widget.PopupBottom} {
			popup := widget.Popup(widget.EmptyBox().Size(0, 0), widget.EmptyBox().Size(100, 1000)).Gap(0).Side(side).SpareHeight(c.spare).Open(true)
			p := ggui.NewProbe(widget.Column(popup), ggui.Sz(400, 300))
			p.Frame()
			want := c.want
			if side == widget.PopupBottom && want == 290 {
				want = 295 // the anchor is at the window's top, with no gap
			}
			if got := popup.Rect().Size.H; got != want {
				t.Errorf("SpareHeight(%v) on side %v is %v high, want %v", c.spare, side, got, want)
			}
			p.Close()
		}
	}
}
