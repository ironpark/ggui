package pixeltest_test

import (
	"bytes"
	"image/color"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/dev/uitest"
	"github.com/ironpark/ggui/widget"
)

// Labels in a window resized through widths they fit in and do not are
// drawn at each as in a window of that size from the start: aligned in it,
// cut and wrapped to it, in either direction.
func TestLabelsInAResizedWindowAreDrawnAsAfresh(t *testing.T) {
	tree := func() ggui.Widget {
		label := func(s string) *widget.TextWidget { return widget.Text(s).Size(14).Color(color.White) }
		labels := func() ggui.Widget {
			return widget.Column(
				label("a label at its start"),
				label("centered label").Align(0.5),
				label("cut when it must be").NoWrap().Ellipsis().Align(1),
				label("מקש at the end").MaxLines(1).Align(1),
			).Stretch()
		}
		return widget.Column(labels(), ggui.Directionality(ggui.DirRTL, labels())).Stretch()
	}
	for _, scale := range []float64{1, 1.5} {
		resized := ggui.NewProbe(tree(), ggui.Sz(300, 220))
		defer resized.Close()
		for _, w := range []float64{300, 260, 210, 170, 90, 40, 130, 171, 260.5, 300} {
			size := ggui.Sz(w, 220)
			got := uitest.Render(resized, size, scale)
			fresh := ggui.NewProbe(tree(), size)
			want := uitest.Render(fresh, size, scale)
			fresh.Close()
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Errorf("at %v wide, scale %v, the labels are not drawn as in a new window", w, scale)
			}
		}
	}
}
