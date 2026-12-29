package chart

import (
	"testing"

	"github.com/ironpark/ggui"
)

func TestHeatmapLayoutAndSelection(t *testing.T) {
	var picked HeatmapSelection
	var sel [2]int
	sel = [2]int{-1, -1}
	hm := Heatmap([]HeatmapRow{
		{Label: "Mon", Values: []float64{1, 5, 9}},
		{Label: "Tue", Values: []float64{2, 4, 8}},
	}, []string{"A", "B", "C"}).
		Name("Activity").
		SelectionState(&sel).
		OnSelect(func(s HeatmapSelection) { picked = s })

	p := ggui.NewProbe(hm, ggui.Sz(360, 180))
	p.Frame()

	cell, ok := p.FindSemantics(ggui.RoleCell, "Tue C: 8")
	if !ok {
		t.Fatal("expected cell semantics for Tue C: 8")
	}
	p.Click(cell.Rect.Center())
	p.Frame()

	if picked.Row != 1 || picked.Col != 2 || picked.Series != "Tue" || picked.Label != "C" || picked.Value != 8 {
		t.Fatalf("unexpected selection: %+v", picked)
	}
	if sel != [2]int{1, 2} {
		t.Fatalf("SelectionState = %v, want [1 2]", sel)
	}
}

func TestHeatmapEmptyState(t *testing.T) {
	hm := Heatmap(nil, nil).Name("Empty").EmptyText("Nothing here")
	p := ggui.NewProbe(hm, ggui.Sz(240, 120))
	p.Frame()
	if _, ok := p.FindText("Nothing here"); !ok {
		t.Fatal("expected empty text node")
	}
}
