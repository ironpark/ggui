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

// Charts draw paths in local coordinates and translate them into the plot.
// The source can lie entirely above the scroll viewport in window coordinates.
type translatedPlot struct{ widgetseal.Impl }

func (translatedPlot) Layout(c ggui.Constraints, _ ggui.Env) ggui.Size {
	return c.Constrain(ggui.Sz(100, 40))
}

func (translatedPlot) Paint(dst *ggui.Canvas, r ggui.Rect) {
	dst.Clip(r).Transform(ggui.Affine{}.Translate(r.Origin.X, r.Origin.Y), func(layer *ggui.Canvas) {
		layer.FillRect(ggui.Rct(ggui.Point{}, r.Size), red)
	})
}

func TestScrolledTransformMatchesWholeFrame(t *testing.T) {
	frames := sameAsWhole(t, ggui.Sz(200, 240), func() (ggui.Builder, func(*ggui.WindowProbe)) {
		return func() ggui.Widget {
				content := widget.Column(widget.EmptyBox().Size(100, 30), translatedPlot{}, widget.EmptyBox().Size(100, 200))
				return topLeft(widget.Column(widget.EmptyBox().Size(100, 100), widget.Box(widget.Scroll(content)).Size(120, 100)))
			}, func(p *ggui.WindowProbe) {
				p.Scroll(ggui.Pt(50, 150), ggui.Pt(0, -1))
			}
	})
	if frames[0].Painted != ggui.FrameContained {
		t.Fatalf("scroll painted %v, want contained", frames[0].Painted)
	}
}
