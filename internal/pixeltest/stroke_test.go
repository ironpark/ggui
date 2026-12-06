package pixeltest_test

import (
	"image/color"
	"testing"

	"github.com/ironpark/ggui"
)

// A line's ends are capped as its stroke says: cut where the line ends by
// default, rounded past it by half the line's width, or squared off that
// far past it.
func TestAStrokedLinesEndsAreCappedAsAsked(t *testing.T) {
	size := ggui.Sz(80, 40)
	line := new(ggui.Path)
	line.MoveTo(20, 20)
	line.LineTo(60, 20)
	draw := func(cap ggui.LineCap) func(x, y int) float64 {
		alpha, _ := paintedAlpha(size, 1, painter(func(dst *ggui.Canvas, _ ggui.Rect) {
			dst.StrokePathStyle(line, ggui.StrokeStyle{Width: 10, Cap: cap}, color.White)
		}))
		return alpha
	}
	butt, round, square := draw(ggui.CapButt), draw(ggui.CapRound), draw(ggui.CapSquare)
	// 3 px past the end, on the line: inside a cap of 5, and past a butt.
	if butt(16, 19) > 0.1 || round(16, 19) < 0.9 || square(16, 19) < 0.9 {
		t.Fatalf("3 px past the end the line covers %.2f cut, %.2f rounded and %.2f squared", butt(16, 19), round(16, 19), square(16, 19))
	}
	// The corner of the square end is past the round one's curve.
	if round(15, 15) > 0.1 || square(15, 15) < 0.9 {
		t.Fatalf("at the cap's corner the line covers %.2f rounded and %.2f squared", round(15, 15), square(15, 15))
	}
	// Along the line all three are the same line.
	if butt(40, 19) < 0.9 || round(40, 19) < 0.9 || square(40, 19) < 0.9 || round(40, 10) > 0.1 {
		t.Fatal("the line's middle is not the line")
	}
}
