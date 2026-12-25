package chart_test

import (
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui/chart"
	"github.com/ironpark/ggui/ui/theme"
)

func TestChartBoundDataDerivedAndResize(t *testing.T) {
	t.Parallel()
	data1 := []chart.Datum{
		{Label: "Jan", Values: map[string]float64{"a": 10, "b": -5}},
		{Label: "Feb", Values: map[string]float64{"a": 20, "b": 15}},
		{Label: "Mar", Values: map[string]float64{"a": 0, "b": 10}},
	}
	cfg := chart.Config{{Key: "a", Label: "A"}, {Key: "b", Label: "B"}}
	src := ggui.State(data1)
	c := chart.Bar(nil, cfg).BindData(src).Stack(chart.StackStacked).CornerRadius(4).Animation(0)
	tip := chart.Tooltip(c, 0)
	p := ggui.NewProbe(c, ggui.Sz(400, 240))
	defer p.Close()
	p.Frame()

	// Resize should reuse data geometry and repaint cleanly.
	p.Resize(ggui.Sz(480, 240))
	p.Frame()

	// Updating bound data with equal content should not break rendering.
	sameCopy := []chart.Datum{
		{Label: "Jan", Values: map[string]float64{"a": 10, "b": -5}},
		{Label: "Feb", Values: map[string]float64{"a": 20, "b": 15}},
		{Label: "Mar", Values: map[string]float64{"a": 0, "b": 10}},
	}
	ggui.RunAction(ggui.SetTo(src, sameCopy))
	p.Frame()

	// Updating bound data with new values should propagate to chart and standalone Tooltip.
	data2 := []chart.Datum{
		{Label: "Apr", Values: map[string]float64{"a": 99, "b": 1}},
	}
	ggui.RunAction(ggui.SetTo(src, data2))
	p.Frame()
	sz := ggui.MeasureWidget(tip, ggui.Loose(ggui.Sz(300, 200)), theme.Default().Apply(ggui.Env{}))
	if sz.W <= 0 || sz.H <= 0 {
		t.Fatalf("expected non-empty tooltip size after bound data update, got %v", sz)
	}
}
