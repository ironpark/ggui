// This catalog contains the shadcn chart examples, separate from the public
// chart API. Data and example names follow shadcn/ui (MIT; see NOTICE).
package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"image/color"
	"strings"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/chart"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

//go:embed fixtures.json
var fixtureJSON []byte

type chartExample struct {
	Stacked     bool               `json:"stacked"`
	Opacities   map[string]float64 `json:"opacities"`
	Name        string             `json:"name"`
	Title       string             `json:"title"`
	Description string             `json:"description"`
	Curve       string             `json:"curve"`
	Subtitle    string             `json:"subtitle"`
	Data        []map[string]any   `json:"data"`
	Keys        []string           `json:"keys"`
	Colors      map[string]int     `json:"colors"`
}

var chartExamples = load()

func load() []chartExample {
	var out []chartExample
	if err := json.Unmarshal(fixtureJSON, &out); err != nil {
		panic(err)
	}
	return out
}
func chartNames() []string {
	out := make([]string, len(chartExamples))
	for i, e := range chartExamples {
		out[i] = e.Name
	}
	return out
}
func findChart(name string) chartExample {
	for _, e := range chartExamples {
		if e.Name == name {
			return e
		}
	}
	return chartExamples[0]
}
func title(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
func short(s string) string {
	if t, err := time.Parse("2006-01-02", s); err == nil {
		return t.Format("Jan 2")
	}
	if len(s) > 3 {
		return title(s[:3])
	}
	return title(s)
}
func buildChart(e chartExample) chart.Chart {
	kind := chart.KindArea
	switch strings.Split(e.Name, "-")[1] {
	case "bar", "tooltip":
		kind = chart.KindBar
	case "line":
		kind = chart.KindLine
	case "pie":
		kind = chart.KindPie
	case "radar":
		kind = chart.KindRadar
	case "radial":
		kind = chart.KindRadial
	}
	data := nextData(e)
	config := make(chart.Config, len(e.Keys))
	for i, k := range e.Keys {
		config[i] = chart.Series{Key: k, Label: title(k)}
		if idx, ok := e.Colors[k]; ok && idx > 0 {
			config[i] = config[i].WithColorIndex(idx - 1)
		}
		if opacity, ok := e.Opacities[k]; ok {
			config[i].FillOpacity = &opacity
		}
	}
	name := e.Name
	has := func(s string) bool { return strings.Contains(name, s) }
	if has("icons") {
		roles := []icons.Role{"chart-trending-down", "chart-trending-up"}
		if kind == chart.KindRadar {
			roles = []icons.Role{"chart-arrow-down", "chart-arrow-up"}
		}
		if has("tooltip") {
			roles = []icons.Role{"chart-footprints", "chart-waves"}
		}
		for i := range config {
			config[i].Icon = roles[i%2]
		}
	}
	if has("pie-stacked") {
		config[0].OuterRadius = .6
		config[1].InnerRadius = .7
		config[1].OuterRadius = .9
	}
	if has("stacked-expand") {
		v := .1
		config[0].FillOpacity = &v
	}
	if has("bar-negative") {
		for i := range data {
			if data[i].Values[e.Keys[0]] < 0 {
				data[i] = data[i].WithColorIndex(1)
			} else {
				data[i] = data[i].WithColorIndex(0)
			}
		}
	}

	tooltip := chart.TooltipOptions{}
	if kind == chart.KindPie || kind == chart.KindRadar || kind == chart.KindRadial {
		return buildRadialChart(kind, e, data, config, tooltip)
	}
	return buildCartesianChart(kind, e, data, config, tooltip)
}

func buildCartesianChart(kind chart.Kind, e chartExample, data []chart.Datum, config chart.Config, tooltip chart.TooltipOptions) *chart.CartesianChartWidget {
	name := e.Name
	has := func(s string) bool { return strings.Contains(name, s) }
	c := chart.Cartesian(kind, data, config).Name(e.Title).Height(240).TickFormatter(short)
	if kind == chart.KindArea {
		tooltip.Indicator = chart.IndicatorLine
		c.TooltipCursor(false)
	}
	switch e.Curve {
	case "linear":
		c.Curve(chart.CurveLinear)
	case "step":
		c.Curve(chart.CurveStep)
	case "monotone":
		c.Curve(chart.CurveMonotone)
	}
	if e.Stacked || has("stacked") || has("tooltip") {
		c.Stack(chart.StackStacked)
	}
	if has("expand") {
		c.Stack(chart.StackExpanded)
	}
	if has("gradient") || has("area-interactive") {
		c.Gradient(true)
	}
	if has("legend") || has("icons") && kind == chart.KindArea || has("bar-stacked") || has("area-interactive") {
		c.Legend(true)
	}
	if has("axes") {
		c.Axes(true, true)
	}
	if has("horizontal") || has("bar-mixed") || has("bar-label-custom") {
		c.Horizontal(true).Grid(false)
	}
	if has("mixed") || has("bar-active") || has("dots-colors") {
		c.CategoryColors(true)
	}
	if has("active") {
		c.ActiveIndex(2)
	}
	if has("dots") || has("line-label") {
		c.Dots(true)
	}
	if has("label") && !has("tooltip") {
		c.Labels(true)
	}
	if has("line-label-custom") {
		c.LabelFormatter(func(ctx chart.PointContext) string { return title(ctx.Datum.Label) })
	}
	if has("dots-custom") {
		c.DotPainter(func(dst *ggui.Canvas, ctx chart.PointContext) {
			chartIcons["chart-commit"].Draw(dst, ggui.Rct(ctx.Position.Add(ggui.Pt(-10., -10.)), ggui.Sz(20., 20.)), ctx.Color, 0)
		})
	}
	if has("bar-default") || has("bar-active") || has("bar-label") {
		c.CornerRadius(8)
	}
	if has("horizontal") || has("mixed") {
		c.CornerRadius(5)
	}
	if has("bar-negative") {
		c.Grid(false).Axes(false, false).LabelFormatter(func(ctx chart.PointContext) string { return short(ctx.Datum.Label) })
	}
	if has("bar-label-custom") {
		c.Axes(false, false).Grid(true).LabelPainter(func(dst *ggui.Canvas, ctx chart.PointContext) {
			t := theme.Of(ctx.Env)
			demoText(dst, ctx.Env, short(ctx.Datum.Label), ggui.Pt(ctx.Plot.Origin.X+8, ctx.Position.Y-7), t.PrimaryFg, 0)
			demoText(dst, ctx.Env, fmt.Sprintf("%g", ctx.Value), ctx.Position.Add(ggui.Pt(8., -7.)), t.Fg, 0)
		})
	}
	if has("tooltip") {
		c.DefaultTooltipIndex(1)
		c.Grid(false).TooltipCursor(false).TickFormatter(func(s string) string {
			d, err := time.Parse("2006-01-02", s)
			if err == nil {
				return d.Format("Mon")
			}
			return s
		})
		switch {
		case has("indicator-line"):
			tooltip.Indicator = chart.IndicatorLine
		case has("indicator-none"):
			tooltip.HideIndicator = true
		case has("label-none"):
			tooltip.HideLabel = true
			tooltip.HideIndicator = true
		case has("label-custom"):
			tooltip.Label = "Activities"
			tooltip.Indicator = chart.IndicatorLine
		case has("label-formatter"):
			tooltip.FormatLabel = func(s string) string {
				d, err := time.Parse("2006-01-02", s)
				if err == nil {
					return d.Format("January 2, 2006")
				}
				return s
			}
		case has("formatter") || has("advanced"):
			tooltip.HideLabel = true
			tooltip.FormatValue = func(v float64, _ chart.Series, _ chart.Datum) string { return fmt.Sprintf("%g kcal", v) }
		}
	}
	if has("tooltip-icons") {
		tooltip.HideLabel = true
	}
	if has("advanced") {
		tooltip.ShowTotal = true
	}
	return c.Tooltip(tooltip)
}

func buildRadialChart(kind chart.Kind, e chartExample, data []chart.Datum, config chart.Config, tooltip chart.TooltipOptions) *chart.RadialChartWidget {
	name := e.Name
	has := func(s string) bool { return strings.Contains(name, s) }
	var c *chart.RadialChartWidget
	switch kind {
	case chart.KindPie:
		c = chart.Pie(data, config)
	case chart.KindRadar:
		c = chart.Radar(data, config)
	default:
		c = chart.Radial(data, config)
	}
	c.Name(e.Title).Height(250).TickFormatter(short)
	if has("legend") || has("icons") && kind == chart.KindRadar {
		c.Legend(true)
	}
	if has("active") {
		c.ActiveIndex(2)
	}
	if has("dots") {
		c.Dots(true)
	}
	if has("label") && !has("radar-label") {
		c.Labels(true)
	}
	if has("pie-label-list") {
		c.LabelFormatter(func(ctx chart.PointContext) string { return title(ctx.Datum.Label) }).InsideLabels(true)
	}
	if kind == chart.KindPie {
		c.CategoryColors(true)
		tooltip.HideLabel = true
		if has("donut") || has("interactive") {
			c.InnerRadius(.6)
		}
		if has("separator-none") {
			c.Separators(false)
		}
		if has("donut-text") {
			total := 0.
			for _, d := range data {
				total += d.Values[e.Keys[0]]
			}
			c.CenterText(comma(total), "Visitors")
		}
		if has("interactive") {
			c.ActiveIndex(0).ActiveRing(true).CenterText(fmt.Sprintf("%g", data[0].Values[e.Keys[0]]), "Visitors")
		}
	}
	if kind == chart.KindRadar {
		c.StrokeWidth(0).TickFormatter(func(s string) string { return s })
		grid := chart.PolarGrid{Circle: has("circle"), Fill: has("fill"), HideSpokes: has("no-lines") || has("grid-custom")}
		if has("grid-custom") {
			grid.Rings = 1
		}
		c.PolarGrid(grid)
		if has("grid-none") {
			c.RadialGrid(false)
		}
		if has("lines-only") {
			c.FillOpacity(0).StrokeWidth(2)
		}
		if has("radius") {
			c.RadiusAxis(true)
		}
		if has("dots") || has("circle") || has("grid-none") {
			c.Dots(true)
		}
		if has("radar-label-custom") {
			c.TickPainter(func(dst *ggui.Canvas, ctx chart.PointContext) {
				env := ctx.Env
				w := widget.Column(widget.Text(fmt.Sprintf("%g / %g", ctx.Datum.Values["desktop"], ctx.Datum.Values["mobile"])).Size(12).Color(ctx.Color), ui.Caption(ctx.Datum.Label).Size(11)).Align(widget.AlignCenter)
				size := w.Layout(ggui.Loose(ggui.Sz(120, 50)), env)
				dst.Paint(w, ggui.Rct(ctx.Position.Add(ggui.Pt(-size.W/2, -size.H/2)), size))
			})
		}
	}
	if kind == chart.KindRadial {
		c.OuterRadius(.88).CategoryColors(true).InnerRadius(.27).CornerRadius(0).RadialGrid(false)
		tooltip.HideLabel = true
		if has("grid") {
			c.RadialGrid(true).OuterRadius(.8)
		}
		if has("label") {
			c.Angles(ggui.Deg(-90), ggui.Deg(380))
		}
		if has("text") || has("shape") {
			c.OuterRadius(.72).InnerRadius(.8889).Angles(ggui.Deg(0), ggui.Deg(250)).CornerRadius(10).CenterText("1,260", "Visitors")
		}
		if has("shape") {
			c.OuterRadius(.76).InnerRadius(.6842).Angles(ggui.Deg(0), ggui.Deg(100)).CornerRadius(0)
		}
		if e.Stacked || has("stacked") {
			c.RadialStacked(true).RadialTrack(false).InnerRadius(.7273).Angles(ggui.Deg(0), ggui.Deg(180)).CornerRadius(5).CategoryColors(false).CenterText("1,830", "Visitors")
		}
	}
	return c.Tooltip(tooltip)
}

// chartCard builds a complete example with interactive controls where the reference
// exposes a date range, series selector or persistent active category.
func chartCard(e chartExample) ggui.Widget {
	c := buildChart(e)
	description := "January - June 2024"
	footer := "Showing total visitors for the last 6 months"
	if strings.Contains(e.Name, "area") || strings.Contains(e.Name, "radar") {
		description = "Showing total visitors for the last 6 months"
		footer = "January - June 2024"
	}
	if strings.Contains(e.Name, "tooltip") {
		description = e.Description
	}
	if e.Subtitle != "" {
		description = e.Subtitle
	}
	widgets := []ggui.Widget{ui.Title(e.Title).Size(16), ui.Caption(description)}
	if strings.Contains(e.Name, "interactive") {
		if strings.Contains(e.Name, "area") {
			area := c.(*chart.CartesianChartWidget)
			days := ggui.State("Last 3 months")
			widgets = append(widgets, ui.Select(days).Options([]string{"Last 3 months", "Last 30 days", "Last 7 days"}).OnChange(func(v string) {
				copy := e
				if v == "Last 30 days" {
					copy.Data = e.Data[max(0, len(e.Data)-30):]
				} else if v == "Last 7 days" {
					copy.Data = e.Data[max(0, len(e.Data)-7):]
				}
				area.Data(nextData(copy))
			}))
		} else if strings.Contains(e.Name, "pie") {
			pie := c.(*chart.RadialChartWidget)
			names := make([]string, len(e.Data))
			for i, d := range nextData(e) {
				names[i] = d.Label
			}
			selected := ggui.State(names[0])
			widgets = append(widgets, ui.Select(selected).Options(names).OnChange(func(s string) {
				for i, name := range names {
					if s == name {
						pie.ActiveIndex(i)
						pie.CenterText(fmt.Sprintf("%g", nextData(e)[i].Values[e.Keys[0]]), "Visitors")
					}
				}
			}))
		} else {
			desktop := e
			desktop.Keys = []string{"desktop"}
			mobile := e
			mobile.Keys = []string{"mobile"}
			selection := ggui.State("desktop")
			widgets = append(widgets, widget.Row(ui.Button("Desktop", func(u ggui.UI) { u.Set(selection, "desktop") }), ui.Button("Mobile", func(u ggui.UI) { u.Set(selection, "mobile") })).Gap(8))
			widgets = append(widgets, ggui.View(selection, func(s string) chart.Chart {
				if s == "mobile" {
					return buildChart(mobile)
				}
				return buildChart(desktop)
			}))
			c = nil
		}
	}
	if c != nil {
		widgets = append(widgets, c)
	}
	if !strings.Contains(e.Name, "tooltip") {
		widgets = append(widgets, widget.Text("Trending up by 5.2% this month ↗").Size(14), ui.Caption(footer))
	}
	if strings.Contains(e.Name, "pie") || strings.Contains(e.Name, "radial") || strings.Contains(e.Name, "radar") {
		for i, w := range widgets {
			if text, ok := w.(*widget.TextWidget); ok {
				widgets[i] = text.Align(.5)
			}
		}
	}
	column := widget.Column(widgets...).Gap(12).Stretch()
	return decorateChart(ui.Card(column).Pad(24))
}
func nextData(e chartExample) []chart.Datum {
	data := make([]chart.Datum, len(e.Data))
	for i, row := range e.Data {
		data[i] = chart.Datum{Values: map[string]float64{}}
		for k, v := range row {
			switch v := v.(type) {
			case float64:
				data[i].Values[k] = v
			case string:
				if k != "fill" {
					data[i].Label = title(v)
				} else {
					key := strings.TrimSuffix(strings.TrimPrefix(v, "var(--color-"), ")")
					if idx, ok := e.Colors[key]; ok && idx > 0 {
						data[i] = data[i].WithColorIndex(idx - 1)
					}
				}
			}
		}
	}
	return data
}

func comma(v float64) string {
	s := fmt.Sprintf("%.0f", v)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

func demoText(dst *ggui.Canvas, env ggui.Env, s string, p ggui.Point, col color.Color, align float64) {
	w := widget.Text(s).Size(12).Color(col)
	size := w.Layout(ggui.Loose(ggui.Sz(200, 30)), env)
	p.X -= size.W * align
	dst.Paint(w, ggui.Rct(p, size))
}

// decorateChart supplies the exact Lucide icons used by the reference examples.
func decorateChart(w ggui.Widget) ggui.Widget {
	return ggui.Provide(icons.SetKey, icons.Set(chartIcons), w)
}
