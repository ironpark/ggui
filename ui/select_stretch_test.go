package ui_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/inspect"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

// A Select draws its frame over the height it has, as a TextField and a
// Button do: the 32px its label's line and padding come to, though the
// label's glyphs are shorter than the line, and whatever a parent
// stretches it to. The frame was as tall as the glyphs and padding alone,
// drawn at the top of the taller slot the label is centered in, which left
// the label low in a short frame.
func TestSelectFrameFillsItsHeight(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		hold func(w ggui.Widget) ggui.Widget
		want float64
	}{
		{"natural", func(w ggui.Widget) ggui.Widget { return widget.Align(w).At(0, 0) }, 32},
		{"stretched", func(w ggui.Widget) ggui.Widget { return widget.Align(widget.Box(w).Size(160, 40)).At(0, 0) }, 40},
		{"small", func(w ggui.Widget) ggui.Widget { return widget.Align(w).At(0, 0) }, 28},
	} {
		sel := ui.Select(ggui.State("Beta")).Options([]string{"Alpha", "Beta"})
		if tc.name == "small" {
			sel.Small()
		}
		p := ggui.NewProbe(tc.hold(sel), ggui.Sz(200, 80))
		var slot, frame float64
		p.OnInspect(func(f *inspect.Frame) {
			for i := range f.Nodes {
				n := f.Describe(i)
				if n.Name != "Box" || !strings.HasSuffix(f.Nodes[inspect.Ancestors(f.Nodes, i)[0]].Name, "selectAnchor") {
					continue
				}
				slot = n.Rect.Size.H
				for _, field := range f.Source.Fields(i) {
					if field.Key == "fixed height" {
						frame, _ = strconv.ParseFloat(strings.TrimSuffix(field.Value, " px"), 64)
					}
				}
			}
		})
		p.Frame()
		if slot != tc.want || frame != slot {
			t.Errorf("%s: the field is %v tall and its frame %v, want both %v", tc.name, slot, frame, tc.want)
		}
		p.Close()
	}
}
