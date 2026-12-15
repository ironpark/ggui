package widget_test

import (
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/inspect"
	"github.com/ironpark/ggui/widget"
)

// A small box half faded takes a layer the size of the box and what it may
// draw around it, not one the size of the window.
func TestASmallFadedBoxTakesASmallLayer(t *testing.T) {
	p := ggui.NewWindowProbe(func() ggui.Widget {
		return widget.Center(widget.Opacity(widget.EmptyBox().Size(16, 6).Fill(color.Black), 0.5))
	}, ggui.Sz(1000, 600))
	defer p.Close()
	p.Step(0)
	p.Step(16 * time.Millisecond)
	window := int64(1000 * 600 * 4)
	for _, u := range inspect.ReadLayers() {
		if strings.Contains(u.Site, "OpacityWidget") && u.Images > 0 {
			if u.Bytes*10 > window {
				t.Fatalf("the faded box keeps %d bytes of layer, the window being %d", u.Bytes, window)
			}
			return
		}
	}
	t.Fatal("the faded box took no layer")
}
