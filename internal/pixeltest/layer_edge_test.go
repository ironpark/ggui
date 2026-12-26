package pixeltest_test

import (
	"math"
	"testing"

	"github.com/ironpark/ggui"
)

// A layer shows what was painted into it and nothing else: beside its part of
// the pooled image lies what a layer before it left, which one scaled or
// turned would filter into its edges.
func TestALayerShowsNothingOfTheOneBefore(t *testing.T) {
	empty := func(*ggui.Canvas) {}
	turn := func(m ggui.Affine) func(*ggui.Canvas, ggui.Rect) {
		return func(dst *ggui.Canvas, r ggui.Rect) { dst.TransformBounds(r, m.About(r.Center()), empty) }
	}
	layer := func(o ggui.LayerOptions) func(*ggui.Canvas, ggui.Rect) {
		return func(dst *ggui.Canvas, r ggui.Rect) {
			o.Bounds, o.About = r, r.Center()
			dst.Layer(o, empty)
		}
	}
	for _, tc := range []struct {
		name string
		in   func(dst *ggui.Canvas, r ggui.Rect) // an empty layer at r
	}{
		{"faded", layer(ggui.LayerOptions{Fade: .5})},
		{"scaled down", layer(ggui.LayerOptions{Scale: .95})},
		{"scaled up", layer(ggui.LayerOptions{Scale: 1.3})},
		{"scaled and faded", layer(ggui.LayerOptions{Scale: .95, Fade: .5})},
		{"turned", turn(ggui.Affine{}.Rotate(.2))},
		{"turned a quarter", turn(ggui.Affine{}.Rotate(math.Pi / 2))},
		{"moved by half a pixel", turn(ggui.Affine{}.Translate(.5, .5))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// shown is the window with a layer full of ink painted first, or
			// not, and then ones with nothing in them, inside another or not.
			shown := func(inked, nested bool) []byte {
				p := ggui.NewWindowProbe(func() ggui.Widget {
					return ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Max() }, func(dst *ggui.Canvas, r ggui.Rect) {
						in := func(paint func(*ggui.Canvas)) { paint(dst) }
						if nested {
							in = func(paint func(*ggui.Canvas)) { dst.Layer(ggui.LayerOptions{Fade: .1}, paint) }
						}
						in(func(dst *ggui.Canvas) {
							if inked {
								dst.Layer(ggui.LayerOptions{Fade: .999}, func(dst *ggui.Canvas) { dst.FillRect(r, red) })
								dst.FillRect(r, gray)
							} else {
								dst.FillRect(r, gray)
							}
							// Which texels an edge is filtered from
							// hangs on where it falls.
							for i := range 12 {
								tc.in(dst, ggui.Rct(ggui.Pt(60+float64(i*30), 80), ggui.Sz(20+float64(4*i), 20+float64(4*i))))
							}
						})
					})
				}, ggui.Sz(480, 240))
				defer p.Close()
				p.Step(0)
				return pixels(p.Screen())
			}
			for _, nested := range []bool{false, true} {
				if diff := pixelDiff(shown(false, nested), shown(true, nested), 480, 0, 0); diff != "" {
					t.Errorf("nested %v: the empty layers drew %s", nested, diff)
				}
			}
		})
	}
}
