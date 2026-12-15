# Charts

`ui/chart` provides native GPU-rendered charts for ggui: area, bar, line, pie,
radar, and radial. All chart kinds share data/series configuration, theme
tokens (`Theme.Chart`), tooltips, legends, keyboard navigation, accessibility
actions, and reduced-motion support.

```go
import (
	"github.com/ironpark/ggui/ui/chart"
)

config := chart.Config{
	{Key: "desktop", Label: "Desktop", ColorIndex: 0},
	{Key: "mobile", Label: "Mobile", ColorIndex: 1},
}
data := []chart.Datum{
	{Label: "January", Values: map[string]float64{"desktop": 186, "mobile": 80}},
	{Label: "February", Values: map[string]float64{"desktop": 305, "mobile": 200}},
}

bars := chart.Bar(data, config).
	Height(240).
	Stack(chart.StackStacked).
	Legend(true).
	Tooltip(chart.TooltipOptions{Indicator: chart.IndicatorLine})
```

## Chart kinds

Cartesian charts (`*CartesianChartWidget`) and radial charts (`*RadialChartWidget`)
are distinct concrete types so mode-specific setters are checked at compile time:

| Constructor | Return Type | Kind | Defaults |
| --- | --- | --- | --- |
| `chart.Area(data, config)` | `*CartesianChartWidget` | `KindArea` | 1px stroke, natural curve, 0.4 fill opacity |
| `chart.Bar(data, config)` | `*CartesianChartWidget` | `KindBar` | 400ms entrance, 4px corner radius |
| `chart.Line(data, config)` | `*CartesianChartWidget` | `KindLine` | 2px stroke, natural curve |
| `chart.Pie(data, config)` | `*RadialChartWidget` | `KindPie` | category colors, 400ms entrance delay |
| `chart.Donut(data, config)` | `*RadialChartWidget` | `KindPie` | 0.6 inner radius, category colors, 400ms entrance delay |
| `chart.Radar(data, config)` | `*RadialChartWidget` | `KindRadar` | 0.6 fill opacity, 5-ring polygon grid |
| `chart.Radial(data, config)` | `*RadialChartWidget` | `KindRadial` | 0.25 inner radius, category colors, background track |

Standalone legend and tooltip widgets reuse the chart's labels, colors, icons,
and formatters without sharing interactive or animation state:

- `chart.Legend(c)` / `chart.LegendContent(c)`
- `chart.Tooltip(c, index)` / `chart.TooltipContent(c, index)`

See [docs/charts.md](../../docs/charts.md) and [examples/charts](../../examples/charts) for full usage and examples.
