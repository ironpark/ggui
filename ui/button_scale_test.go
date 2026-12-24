package ui_test

import (
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/inspect"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

// A button sizes itself to its label and lays the label out in that width.
// On a display whose scale is not a power of two, a Wayland output at 150%
// or one at 160% that reaches the app as a float32, the width came back a
// rounding error short and the label broke in two: "Refres" over "h".
func TestButtonLabelStaysOnOneLineAtFractionalScales(t *testing.T) {
	t.Parallel()
	for _, scale := range []float64{1.25, 1.5, 1.75, float64(float32(1.6))} {
		for _, word := range []string{"Refresh", "Install", "Reset defaults"} {
			for size := 10.0; size <= 16; size += 0.5 {
				label := widget.Text(word).Size(size)
				cut := widget.Text(word).Size(size).NoWrap().Ellipsis()
				p := ggui.NewProbe(widget.Row(
					widget.Expanded(widget.Text("x")),
					ui.ButtonWith(widget.Row(widget.EmptyBox().Size(13, 13), label).Gap(5), func(ggui.UI) {}).Pad(4, 8),
					ui.ButtonWith(widget.Row(widget.EmptyBox().Size(13, 13), cut).Gap(5), func(ggui.UI) {}).Pad(4, 8),
				).Gap(8), ggui.Sz(600, 100))
				p.SetScale(scale)
				lines := map[string]int{}
				p.OnInspect(func(f *inspect.Frame) {
					for i := range f.Nodes {
						if n := f.Describe(i); n.Name == "Text" && n.Label == word {
							for _, field := range f.Source.Fields(i) {
								if field.Key == "lines" {
									lines[field.Value]++
								}
							}
						}
					}
				})
				p.Frame()
				if lines["1"] != 2 || len(lines) != 1 {
					t.Errorf("scale %v size %v: %q label lines %v, want both labels on one line", scale, size, word, lines)
				}
				if cut.Truncated() {
					t.Errorf("scale %v size %v: %q was cut short in the width it measured", scale, size, word)
				}
				p.Close()
			}
		}
	}
}
