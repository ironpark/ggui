package pixeltest_test

import (
	"image/color"
	"slices"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/dev/uitest"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/widget"
)

// fadedCard paints a card with a shadow at half opacity, through a Layer
// on the card's Rect when bounded, else on the whole window.
type fadedCard struct {
	widgetseal.Impl
	card    ggui.Widget
	bounded bool
}

func (f fadedCard) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	return ggui.MeasureWidget(f.card, c, env)
}
func (f fadedCard) Paint(dst *ggui.Canvas, r ggui.Rect) {
	o := ggui.LayerOptions{Fade: .5}
	if f.bounded {
		o.Bounds = r
	}
	dst.Layer(o, func(l *ggui.Canvas) { l.Paint(f.card, r) })
}

// A Layer bounded to what it paints shows the same as one on the whole
// window, a shadow drawn past the Rect included, scaled or not.
func TestALayerBoundedToItsRectShowsAsTheWholeWindowsDoes(t *testing.T) {
	render := func(bounded bool, scale float64) []uint8 {
		card := widget.EmptyBox().Size(40, 20).Fill(color.White).Radius(4).Shadow(ggui.ShadowStyle{Offset: ggui.Pt(0, 6), Blur: 16, Color: color.NRGBA{0, 0, 0, 0xa0}})
		size := ggui.Sz(200, 120)
		p := ggui.NewProbe(widget.Box(widget.Center(fadedCard{card: card, bounded: bounded})).Fill(color.NRGBA{40, 60, 80, 255}), size)
		defer p.Close()
		return uitest.Render(p, size, scale).Pix
	}
	for _, scale := range []float64{1, 2} {
		if !slices.Equal(render(true, scale), render(false, scale)) {
			t.Errorf("at scale %v the bounded layer shows otherwise", scale)
		}
	}
}
