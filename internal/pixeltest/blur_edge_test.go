package pixeltest_test

import (
	"fmt"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)

// A wide blur is worked on a smaller copy scaled back up, which reads no
// further than that copy: beside it on the texture lies what another blur
// left, which a window painted again would show otherwise than at first. The
// copy may lie elsewhere on the texture then, for which a driver may round a
// level otherwise, as Mesa does.
func TestAWideBlurShowsTheSamePaintedAgain(t *testing.T) {
	for _, sigma := range []float64{4.5, 6, 7.9} {
		p := ggui.NewWindowProbe(func() ggui.Widget {
			return widget.Stack(at(60, 60, widget.Blur(stripes(ggui.Sz(40, 40)), sigma)), at(150, 40, widget.Blur(stripes(ggui.Sz(90, 100)), sigma)))
		}, ggui.Sz(300, 220))
		p.Step(0)
		first := pixels(p.Screen())
		p.Window().Repaint()
		p.Step(refresh)
		if diff := pixelDiff(first, pixels(p.Screen()), p.Screen().Bounds().Dx(), 1, 0); diff != "" {
			t.Errorf("sigma %v: painted again, %s differ", sigma, diff)
		}
		p.Close()
	}
}

// Glass that ends at an edge of the window is blurred up to it, like the
// glass beside that edge: nothing of what lies under it shows through sharp.
func TestGlassIsBlurredUpToEveryEdgeOfTheWindow(t *testing.T) {
	const w, h = 160, 120
	for _, down := range []bool{false, true} {
		p := ggui.NewWindowProbe(func() ggui.Widget {
			lines := stripes(ggui.Sz(w, h))
			if down {
				lines = ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(w, h)) }, func(dst *ggui.Canvas, r ggui.Rect) {
					for y := 0.0; y < h; y += 8 {
						dst.FillRect(ggui.Rct(ggui.Pt(0, y+4), ggui.Sz(w, 4)), green)
					}
				})
			}
			return widget.Stack(at(0, 0, lines), widget.BackdropBlur(widget.EmptyBox().Size(w, h), 7))
		}, ggui.Sz(w, h))
		p.Step(0)
		px := pixels(p.Screen())
		red := func(x, y int) int { return int(px[4*(y*w+x)]) }
		for _, e := range []struct {
			name         string
			x, y, dx, dy int
		}{{"left", 0, h / 2, 1, 0}, {"right", w - 1, h / 2, -1, 0}, {"top", w / 2, 0, 0, 1}, {"bottom", w / 2, h - 1, 0, -1}} {
			if d := red(e.x, e.y) - red(e.x+e.dx, e.y+e.dy); d < -3 || d > 3 {
				t.Errorf("%s edge, lines %s: %d there, %d beside it", e.name, fmt.Sprint(down), red(e.x, e.y), red(e.x+e.dx, e.y+e.dy))
			}
		}
		p.Close()
	}
}
