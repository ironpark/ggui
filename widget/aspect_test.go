package widget_test

import (
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)

func TestAspectRatioDerivesTheMissingSide(t *testing.T) {
	t.Parallel()
	a := widget.AspectRatio(2, widget.EmptyBox())
	if got := a.Layout(ggui.Loose(ggui.Sz(200, 500)), ggui.Env{}); got != ggui.Sz(200, 100) {
		t.Fatalf("width leads: %+v", got)
	}
	if got := a.Layout(ggui.Loose(ggui.Sz(200, 50)), ggui.Env{}); got != ggui.Sz(100, 50) {
		t.Fatalf("height leads when the derived one would not fit: %+v", got)
	}
	tall := ggui.Constraints{MaxW: ggui.Unbounded, MaxH: 90}
	if got := a.Layout(tall, ggui.Env{}); got != ggui.Sz(180, 90) {
		t.Fatalf("unbounded width: %+v", got)
	}
	free := ggui.Constraints{MaxW: ggui.Unbounded, MaxH: ggui.Unbounded}
	if got := a.Layout(free, ggui.Env{}); got != (ggui.Size{}) {
		t.Fatalf("nothing bounds it, so there is nothing to divide: %+v", got)
	}
	if got := widget.AspectRatio(0, widget.EmptyBox()).Layout(ggui.Loose(ggui.Sz(80, 500)), ggui.Env{}); got != ggui.Sz(80, 80) {
		t.Fatalf("a ratio of zero falls back to square: %+v", got)
	}
}
