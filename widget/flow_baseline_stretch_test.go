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

// A row placed twice reports, for each placement, the baseline of that
// placement, though a child is stretched in one and not in the other: the
// text's in both, as the stretched child is skipped in one and sits on
// the shared baseline in the other.
func TestSharedRowBaselineIsPerPlacement(t *testing.T) {
	t.Parallel()
	row := Row(&envFiller{filler{axes: ggui.AxisY}}, Text("a").Size(16)).Align(AlignBaseline)
	parent := new(int)
	free := ggui.Loose(ggui.Sz(400, 300))
	var got [2]float64
	for slot, env := range []ggui.Env{ggui.Env{}.With(fillerKey, true), {}} {
		guard := ggui.EnterLayoutSlotIn(env, parent, slot)
		row.Layout(free, env)
		guard.Leave()
	}
	for slot := range got {
		leave := ggui.EnterLayoutSlot(parent, slot)
		got[slot], _ = row.Baseline()
		leave()
	}
	alone := Row(Text("a").Size(16)).Align(AlignBaseline)
	alone.Layout(free, ggui.Env{})
	text, _ := alone.Baseline()
	if got != [2]float64{text, text} {
		t.Errorf("placement baselines = %v, want the text's %v in both", got, text)
	}
}
