package widget

import (
	"testing"

	"github.com/ironpark/ggui"
)

// The baseline a baseline-aligned row reports is not a stretched child's,
// even when that comes first and has one.
func TestRowBaselineSkipsAStretchedChild(t *testing.T) {
	t.Parallel()
	free := ggui.Loose(ggui.Sz(400, 300))
	plain := Row(Text("a").Size(16), Text("b").Size(10)).Align(AlignBaseline)
	plain.Layout(free, ggui.Env{})
	want, ok := plain.Baseline()
	if !ok {
		t.Fatalf("a row of text has no baseline")
	}
	row := Row(&filler{axes: ggui.AxisY}, Text("a").Size(16), Text("b").Size(10)).Align(AlignBaseline)
	size := row.Layout(free, ggui.Env{})
	if got, ok := row.Baseline(); !ok || got != want {
		t.Errorf("row baseline = %v (%v), want %v as without the filler", got, ok, want)
	}
	if size.H != plain.Layout(free, ggui.Env{}).H {
		t.Errorf("row with the filler is %v, want as tall as without it", size)
	}
}
