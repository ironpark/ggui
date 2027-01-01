package pixeltest_test

import (
	"image/color"
	"slices"
	"testing"
	"time"

	"github.com/ggstaxx/ggfx"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

// A context menu opened from a button inside it shows no ring around the
// whole as it closes and the button has the focus back.
func TestContextMenuShowsNoRingAsItCloses(t *testing.T) {
	menu := ui.ContextMenu(widget.Box(ui.Button("One", nil)).Padding(ggui.Insets(20)), ui.MenuItem("Act", nil))
	p := ggui.NewProbe(widget.Box(menu).Padding(ggui.Insets(10)), ggui.Sz(320, 300))
	defer p.Close()
	img := ggfx.NewImage(320, 300)
	defer img.Deallocate()
	p.RenderTo(img)
	p.Type(ggui.Mods{}, ggui.KeyTab)
	// Across the left side of the ring, after step.
	look := func(step func()) []color.Color {
		img.Clear()
		step()
		var px []color.Color
		for x := range 20 {
			px = append(px, img.At(x, 30))
		}
		return px
	}
	frame := func() { p.Frame() }
	was := look(frame)
	p.Type(ggui.Mods{Shift: true}, ggui.KeyF10)
	p.Settle(time.Second)
	for i, step := range []func(){func() { p.Type(ggui.Mods{}, ggui.KeyEscape) }, frame, frame, frame} {
		if got := look(step); !slices.Equal(got, was) {
			t.Fatalf("a ring shows around the whole %d frames after Escape:\n%v, want\n%v", i, got, was)
		}
	}
}
