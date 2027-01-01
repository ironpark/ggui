package chart

import (
	"image/color"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/internal/controlkit"
)

// TooltipContent is reusable tooltip content configured for a chart. It
// uses the same data/config labels, colors, icons and formatters as hover.
func TooltipContent(c Chart, index int) ggui.Widget {
	return &chartContent{chart: c, index: index}
}

// Tooltip is the standalone form of TooltipContent. The chart's
// Tooltip setter controls the built-in floating tooltip.
func Tooltip(c Chart, index int) ggui.Widget {
	return TooltipContent(c, index)
}

// LegendContent renders the chart's series or category legend on its own.
func LegendContent(c Chart) ggui.Widget {
	return &chartContent{chart: c, legend: true}
}

// Legend renders the chart's series or category legend on its own.
func Legend(c Chart) ggui.Widget { return LegendContent(c) }

type chartContent struct {
	widgetseal.Impl
	chart   Chart
	index   int
	legend  bool
	context chartCore
	rows    []chartContentRow
}

func (w *chartContent) Layout(cs ggui.Constraints, env ggui.Env) ggui.Size {
	if w.chart == nil || w.chart.chartCore() == nil {
		return ggui.Size{}
	}
	// The legend and tooltip renderers are chartCore methods, but they read
	// only the fields below. Listing them beats copying the whole core: the
	// standalone content then shares no interaction, animation or geometry
	// state with the live chart, and a new chartCore field cannot silently
	// join the copy.
	c := w.chart.chartCore()
	mat := c.mat
	if c.dataDerived != nil {
		mat = reactive.Get(c.dataDerived).mat
	} else if c.dataProp.Bound() {
		mat = packMatrix(c.dataProp.Get(), c.config)
	}
	th := themeOf(env)
	w.context = chartCore{
		kind:           c.kind,
		mat:            mat,
		config:         c.config,
		tooltip:        c.tooltip,
		categoryColors: c.categoryColors,
		active:         c.active,
		words:          ui.StringsOf(env),
		env:            env,
		theme:          th,
		// The labels measured at the last layout carry over, to re-measure
		// only when env's theme/text/font/scale changed.
		textCache:     w.context.textCache,
		textCachePrev: w.context.textCachePrev,
		textLayout:    w.context.textLayout,
		textEnv:       w.context.textEnv,
		textEnvValid:  w.context.textEnvValid,
	}
	w.context.syncTextEnv(env, th, th.ID())
	if w.legend {
		return cs.Constrain(ggui.Sz(bounded(cs.MaxW, 240), w.context.legendHeight(bounded(cs.MaxW, 240))))
	}
	rows, size := w.context.tooltipRows(w.index)
	w.rows = rows
	return cs.Constrain(size)
}
func (w *chartContent) Paint(dst *ggui.Canvas, r ggui.Rect) {
	if w.chart == nil || w.chart.chartCore() == nil {
		return
	}
	if w.legend {
		w.context.paintLegend(dst, r)
	} else {
		w.context.paintTooltipContent(dst, r, w.index, w.rows)
	}
}

// categoryLegend reports whether the legend and tooltip name categories rather
// than series, which pie and radial charts do when colored per category.
func (c *chartCore) categoryLegend() bool {
	return c.categoryColors && (c.kind == KindPie || c.kind == KindRadial)
}

type chartContentRow struct {
	label, value string
	col          color.Color
	icon         icons.Role
}

func (c *chartCore) legendRows() []chartContentRow {
	rows := c.legendRowsBuf[:0]
	if c.categoryLegend() {
		if len(c.config) > 0 {
			n := c.dataLen()
			if cap(rows) < n {
				rows = make([]chartContentRow, 0, n)
			}
			for i := range n {
				rows = append(rows, chartContentRow{label: c.labelAt(i), col: c.pointColor(i, 0), icon: c.iconAt(i)})
			}
		}
	} else {
		if cap(rows) < len(c.config) {
			rows = make([]chartContentRow, 0, len(c.config))
		}
		for j, s := range c.config {
			rows = append(rows, chartContentRow{label: seriesLabel(s), col: c.seriesColor(j), icon: s.Icon})
		}
	}
	if len(rows) < len(c.legendRowsBuf) {
		clear(c.legendRowsBuf[len(rows):])
	}
	c.legendRowsBuf = rows
	return rows
}
func (c *chartCore) legendHeight(width float64) float64 {
	x := 0.
	lines := 1
	for _, row := range c.legendRows() {
		w := c.measuredText(row.label, 12, c.theme.Fg).size.W + chartLegendItem
		if x > 0 && x+w > width {
			lines++
			x = 0
		}
		x += w
	}
	return chartLegendInset + float64(lines)*chartLegendPitch - (chartLegendPitch - chartLine)
}

// The metrics of shadcn's chart legend and tooltip, which are set in 12px
// text on 16px lines whatever the theme's body text is.
const (
	chartLine        = 16. // a line of text-xs
	chartLegendInset = 12. // pt-3 between the plot and the legend
	chartLegendPitch = 24. // from one wrapped line of the legend to the next
	chartLegendItem  = 30. // an 8px swatch, 6px to its label, and gap-4 after it
	chartTipPadX     = 10. // px-2.5
	chartTipPadY     = 6.  // py-1.5
	chartTipGap      = 6.  // gap-1.5 between the heading and the rows
	chartTipRow      = 12. // a row is one leading-none line
	chartTipMinW     = 128.
)

// chartIndicatorWidth is how wide the mark before a tooltip row is.
func chartIndicatorWidth(kind Indicator, icon bool) float64 {
	switch {
	case icon:
		return 10
	case kind == IndicatorLine:
		return 4
	case kind == IndicatorDashed:
		return 3
	}
	return 10
}
func (c *chartCore) paintLegend(dst *ggui.Canvas, r ggui.Rect) {
	rows := c.legendRows()
	widths := resizeSlice(c.legendWidthsBuf, len(rows))
	c.legendWidthsBuf = widths
	for i, row := range rows {
		widths[i] = c.measuredText(row.label, 12, c.theme.Fg).size.W + chartLegendItem
	}
	y := r.Origin.Y + chartLegendInset + chartLine/2 // the middle of the first line
	for start := 0; start < len(rows); {
		end, total := start, 0.
		for end < len(rows) && (end == start || total+widths[end] <= r.Size.W) {
			total += widths[end]
			end++
		}
		x := r.Origin.X + max(0, (r.Size.W-total)/2)
		for i := start; i < end; i++ {
			row := rows[i]
			if row.icon != "" {
				ui.PaintIcon(dst, c.env, row.icon, ggui.Rct(ggui.Pt(x, y-6), ggui.Sz(12., 12.)), row.col, 0)
			} else {
				dst.FillRoundRect(ggui.Rct(ggui.Pt(x, y-4), ggui.Sz(8., 8.)), 2, row.col)
			}
			c.textMiddle(dst, row.label, ggui.Pt(x+14, y), chartRegular, c.theme.Fg, 0)
			x += widths[i]
		}
		y += chartLegendPitch
		start = end
	}
}
func (c *chartCore) tooltipRows(index int) ([]chartContentRow, ggui.Size) {
	if index < 0 || index >= c.dataLen() {
		return nil, ggui.Size{}
	}
	rows := make([]chartContentRow, 0, len(c.config))
	width := chartTipMinW
	var datum Datum
	datumBuilt := false
	getDatum := func() Datum {
		if !datumBuilt {
			datum = c.datumAt(index)
			datumBuilt = true
		}
		return datum
	}
	for j, s := range c.config {
		v, ok := c.value(index, j)
		if !ok {
			continue
		}
		label := seriesLabel(s)
		icon := s.Icon
		if c.categoryLegend() {
			label = c.labelAt(index)
			icon = c.iconAt(index)
		}
		if c.tooltip.FormatName != nil {
			label = c.tooltip.FormatName(s, getDatum())
		}
		var value string
		if c.tooltip.FormatValue != nil {
			value = c.tooltip.FormatValue(v, s, getDatum())
		} else {
			value = chartNumber(v)
		}
		rows = append(rows, chartContentRow{label, value, c.pointColor(index, j), icon})
		w := c.measuredText(label, 12, c.theme.MutedFg).size.W + 2*c.theme.Space + c.measuredFace(value, 12, c.theme.Fg, chartMono).size.W
		if !c.tooltip.HideIndicator {
			w += chartIndicatorWidth(c.tooltip.Indicator, icon != "") + c.theme.Space
		}
		width = max(width, w+2*chartTipPadX)
	}
	// Rows of one line each with a gap between, inside the padding; the
	// heading is a full line above them, the total a row under a rule.
	height := 2*chartTipPadY + float64(len(rows))*(chartTipRow+chartTipGap) - chartTipGap
	if c.tooltip.ShowTotal {
		height += 2*chartTipGap + chartTipRow
	}
	if !c.tooltip.HideLabel {
		width = max(width, c.measuredFace(c.tooltipLabel(index), 12, c.theme.Fg, chartMedium).size.W+2*chartTipPadX)
		height += chartLine + chartTipGap
	}
	return rows, ggui.Sz(width, height)
}
func (c *chartCore) tooltipLabel(index int) string {
	label := c.labelAt(index)
	if c.tooltip.Label != "" {
		label = c.tooltip.Label
	}
	if c.tooltip.FormatLabel != nil {
		label = c.tooltip.FormatLabel(label)
	}
	return label
}

// paintTooltipContent draws rows, which the caller sized with tooltipRows.
// Taking them as a parameter keeps that measuring pass to once per frame.
func (c *chartCore) paintTooltipContent(dst *ggui.Canvas, r ggui.Rect, index int, rows []chartContentRow) {
	if len(rows) == 0 {
		return
	}
	t := c.themeOrDefault()
	// shadcn's rounded-lg border-border/50 bg-background shadow-xl.
	controlkit.PaintShadows(dst, r, t.Radius, t.PanelShadow, t.PanelContact)
	dst.FillRoundRect(r, t.Radius, t.Bg)
	dst.StrokeRoundRect(r, t.Radius, t.BorderWidth, fade(t.Border, .5))
	left, right := r.Origin.X+chartTipPadX, r.Origin.X+r.Size.W-chartTipPadX
	y := r.Origin.Y + chartTipPadY // the top of the next line
	if !c.tooltip.HideLabel {
		c.textMiddle(dst, c.tooltipLabel(index), ggui.Pt(left, y+chartLine/2), chartMedium, t.Fg, 0)
		y += chartLine + chartTipGap
	}
	for _, row := range rows {
		x, mid := left, y+chartTipRow/2
		if !c.tooltip.HideIndicator {
			x += c.paintIndicator(dst, row, ggui.Pt(x, y)) + t.Space
		}
		c.textMiddle(dst, row.label, ggui.Pt(x, mid), chartRegular, t.MutedFg, 0)
		c.textMiddle(dst, row.value, ggui.Pt(right, mid), chartMono, t.Fg, 1)
		y += chartTipRow + chartTipGap
	}
	if c.tooltip.ShowTotal {
		c.paintTooltipTotal(dst, index, left, right, y)
	}
}

// paintIndicator draws the mark before a tooltip row whose line starts at
// top: the row's icon, or the swatch the tooltip's Indicator names. It
// returns the mark's width.
func (c *chartCore) paintIndicator(dst *ggui.Canvas, row chartContentRow, top ggui.Point) float64 {
	x, y := top.X, top.Y
	mid := y + chartTipRow/2
	w := chartIndicatorWidth(c.tooltip.Indicator, row.icon != "")
	switch {
	case row.icon != "":
		ui.PaintIcon(dst, c.env, row.icon, ggui.Rct(ggui.Pt(x, mid-w/2), ggui.Sz(w, w)), row.col, 0)
	case c.tooltip.Indicator == IndicatorLine:
		dst.FillRoundRect(ggui.Rct(ggui.Pt(x, y), ggui.Sz(w, chartTipRow)), 2, row.col)
	case c.tooltip.Indicator == IndicatorDashed:
		for k := range 3 {
			dst.FillRect(ggui.Rct(ggui.Pt(x, y+float64(k)*4.5), ggui.Sz(w, 3.)), row.col)
		}
	default:
		dst.FillRoundRect(ggui.Rct(ggui.Pt(x, mid-w/2), ggui.Sz(w, w)), 2, row.col)
	}
	return w
}

// paintTooltipTotal draws the tooltip's total row under a rule at y, the
// label from left and the summed value up to right.
func (c *chartCore) paintTooltipTotal(dst *ggui.Canvas, index int, left, right, y float64) {
	t := c.themeOrDefault()
	dst.StrokeLine(ggui.Pt(left, y), ggui.Pt(right, y), t.BorderWidth, fade(t.Border, .5))
	y += chartTipGap
	total := 0.
	for j := range c.config {
		if v, ok := c.value(index, j); ok {
			total += v
		}
	}
	label := c.tooltip.TotalLabel
	if label == "" {
		label = c.words.OrDefault().ChartTotal
	}
	value := chartNumber(total)
	if len(c.config) > 0 {
		value = c.formatValue(index, 0, total)
	}
	c.textMiddle(dst, label, ggui.Pt(left, y+chartTipRow/2), chartMedium, t.Fg, 0)
	c.textMiddle(dst, value, ggui.Pt(right, y+chartTipRow/2), chartMono, t.Fg, 1)
}

// A tooltip owns just the current payload. The matrix is immutable and
// replaced on data changes. setTooltip invalidates the builder separately.
type customTooltip struct {
	index   int
	mat     *chartMatrix
	child   ggui.Widget
	dispose ggui.Cleanup
}

func (c *chartCore) clearCustomTooltip() {
	if tip := c.customTip; tip != nil {
		c.customTip = nil
		tip.dispose()
	}
}

func (c *chartCore) customTooltip(index int) ggui.Widget {
	if tip := c.customTip; tip != nil {
		if tip.index == index && tip.mat == c.mat {
			return tip.child
		}
		c.clearCustomTooltip()
	}
	build := c.tooltip.Content
	if build == nil {
		return nil
	}
	payload := TooltipPayload{index, c.datumAt(index), append(Config(nil), c.config...)}
	scope := ggui.InternalScopeIn(widgetseal.Token{}, c.env)
	if scope.IsZero() {
		return build(payload)
	}
	tip := &customTooltip{index: index, mat: c.mat}
	tip.child, tip.dispose = scope.Mount(func() ggui.Widget {
		reactive.OnCleanup(func() {
			if c.customTip == tip {
				c.customTip = nil
			}
		})
		// Stable also gives a bare Custom its own slot and the tooltip's
		// lifetime, separate from the chart and the window overlay.
		if child := build(payload); child != nil {
			return ggui.Stable(child)
		}
		return nil
	})
	c.customTip = tip
	return tip.child
}

func (c *chartCore) paintTooltip(dst *ggui.Canvas, r ggui.Rect) {
	index := c.active
	p := c.plot.Center()
	if point, ok := dst.Pointer(); ok && c.inter.Hovered {
		p = point
	} else if !c.kind.polar() && len(c.geometry.series) > 0 {
		p = chartPosition(c.plot, c.geometry.series[0].top[index])
	}
	dst.Overlay(func(overlay *ggui.Canvas) {
		rows, size := c.tooltipRows(index)
		if len(rows) == 0 {
			c.clearCustomTooltip()
			return
		}
		bounds := overlay.Size()
		if bounds.W <= 0 || bounds.H <= 0 {
			bounds = r.Size
		}
		custom := c.customTooltip(index)
		if custom != nil {
			size = overlay.InternalMeasureChild(widgetseal.Token{}, custom, ggui.Loose(bounds), c.env)
		}
		x := p.X + 14
		if x+size.W > bounds.W-8 {
			x = p.X - size.W - 14
		}
		x = max(4, min(x, bounds.W-size.W-4))
		y := max(4, min(p.Y-size.H/2, bounds.H-size.H-4))
		box := ggui.Rct(ggui.Pt(x, y), size)
		if custom != nil {
			overlay.Paint(custom, box)
		} else {
			c.paintTooltipContent(overlay, box, index, rows)
		}
	})
}
