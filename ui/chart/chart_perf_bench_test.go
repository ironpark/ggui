package chart_test

import (
	"fmt"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui/chart"
	"github.com/ironpark/ggui/ui/theme"
)

func makeChartData(n, seriesCount int) ([]chart.Datum, chart.Config) {
	cfg := make(chart.Config, seriesCount)
	keys := make([]string, seriesCount)
	for j := range seriesCount {
		keys[j] = fmt.Sprintf("s%d", j)
		cfg[j] = chart.Series{Key: keys[j], Label: fmt.Sprintf("Series %d", j)}
	}
	data := make([]chart.Datum, n)
	for i := range n {
		vals := make(map[string]float64, seriesCount)
		for j, k := range keys {
			vals[k] = float64((i+1)*(j+1)%100 + 1)
		}
		data[i] = chart.Datum{Label: fmt.Sprintf("C%d", i), Values: vals}
	}
	return data, cfg
}

func BenchmarkChartBoundRelayout10K(b *testing.B) {
	data, cfg := makeChartData(10_000, 2)
	src := ggui.State(data)
	c := chart.Line(nil, cfg).BindData(src).Animation(0)
	env := theme.Default().Apply(ggui.Env{})
	cs := ggui.Tight(ggui.Sz(600, 240))
	c.Layout(cs, env)
	b.ReportAllocs()
	for b.Loop() {
		c.Layout(cs, env)
	}
}

func BenchmarkChartResize10K(b *testing.B) {
	data, cfg := makeChartData(10_000, 2)
	c := chart.Line(data, cfg).Animation(0).Axes(false, false)
	env := theme.Default().Apply(ggui.Env{})
	w := 600.0
	b.ReportAllocs()
	for b.Loop() {
		if w == 600 {
			w = 604
		} else {
			w = 600
		}
		sz := ggui.Sz(w, 240)
		c.Layout(ggui.Tight(sz), env)
		c.Paint(nil, ggui.Rct(ggui.Pt(0, 0), sz))
	}
}

func BenchmarkChartStackedBarsPaint(b *testing.B) {
	data, cfg := makeChartData(400, 8)
	c := chart.Bar(data, cfg).Stack(chart.StackStacked).CornerRadius(4).Animation(0).Axes(false, false)
	p := ggui.NewProbe(c, ggui.Sz(800, 300))
	defer p.Close()
	p.Frame()
	b.ReportAllocs()
	for b.Loop() {
		p.Frame()
	}
}

func BenchmarkChartRadarGridPaint(b *testing.B) {
	data, cfg := makeChartData(8, 2)
	c := chart.Radar(data, cfg).Animation(0)
	p := ggui.NewProbe(c, ggui.Sz(320, 320))
	defer p.Close()
	p.Frame()
	b.ReportAllocs()
	for b.Loop() {
		p.Frame()
	}
}

func BenchmarkChartTooltipContentBound10K(b *testing.B) {
	data, cfg := makeChartData(10_000, 2)
	src := ggui.State(data)
	c := chart.Line(nil, cfg).BindData(src).Animation(0)
	tip := chart.Tooltip(c, 500)
	env := theme.Default().Apply(ggui.Env{})
	cs := ggui.Loose(ggui.Sz(400, 200))
	ggui.MeasureWidget(tip, cs, env)
	b.ReportAllocs()
	for b.Loop() {
		ggui.MeasureWidget(tip, cs, env)
	}
}
