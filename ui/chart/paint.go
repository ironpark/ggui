package chart

import (
	"fmt"
	"image/color"
	"math"
	"sort"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

type chartTextKey struct {
	text   string
	size   float64
	rgba   uint64
	face   chartFace
	font   *ggui.Font
	weight ggui.FontWeight
}

// chartFace is the cut of a chart label: most are the regular body face.
type chartFace uint8

const (
	chartRegular chartFace = iota
	chartMedium            // the theme's label weight, for a tooltip's heading
	chartMono              // the theme's mono face at the label weight, for a tooltip's values
)

type chartText struct {
	widget *widget.TextWidget
	size   ggui.Size
	layout uint64 // the chart's textLayout this was measured at
}

func (c *chartCore) text(dst *ggui.Canvas, text string, p ggui.Point, size float64, col color.Color, align float64) {
	if col == nil {
		return
	}
	t := c.measuredText(text, size, col)
	dst.Paint(t.widget, ggui.Rct(ggui.Pt(p.X-align*t.size.W, p.Y), t.size))
}

// textMiddle is text in face, centered vertically on p.Y: the rows of a
// tooltip and a legend place their labels by the middle of the row.
func (c *chartCore) textMiddle(dst *ggui.Canvas, text string, p ggui.Point, face chartFace, col color.Color, align float64) {
	if col == nil {
		return
	}
	t := c.measuredFace(text, 12, col, face)
	dst.Paint(t.widget, ggui.Rct(ggui.Pt(p.X-align*t.size.W, p.Y-t.size.H/2), t.size))
}
func (c *chartCore) measuredText(text string, size float64, col color.Color) *chartText {
	return c.measuredFace(text, size, col, chartRegular)
}

const chartTextGenCap = 256 // 2 generations -> up to 512 entries bounded

func (c *chartCore) putTextCache(key chartTextKey, t *chartText) {
	if c.textCache == nil {
		c.textCache = make(map[chartTextKey]*chartText, 32)
	} else if len(c.textCache) >= chartTextGenCap {
		c.textCachePrev, c.textCache = c.textCache, c.textCachePrev
		if c.textCache == nil {
			c.textCache = make(map[chartTextKey]*chartText, chartTextGenCap)
		} else {
			clear(c.textCache)
		}
	}
	c.textCache[key] = t
}

// These cached labels are text leaves shared by Layout and Paint. The
// floating tooltip asks for them on the overlay that draws the labels.
func (c *chartCore) measuredFace(text string, size float64, col color.Color, face chartFace) *chartText {
	if col == nil {
		col = color.Transparent
	}
	r, g, b, a := col.RGBA()
	th := theme.Of(c.env)
	var font *ggui.Font
	var weight ggui.FontWeight
	switch face {
	case chartMedium:
		weight = th.Label.Weight
	case chartMono:
		font, weight = th.Mono.Font, th.Label.Weight
	}
	key := chartTextKey{text, size, uint64(r)<<48 | uint64(g)<<32 | uint64(b)<<16 | uint64(a), face, font, weight}
	free := ggui.Loose(ggui.Sz(ggui.Unbounded, ggui.Unbounded))
	var t *chartText
	if c.textCache != nil {
		t = c.textCache[key]
	}
	if t == nil && c.textCachePrev != nil {
		if prev := c.textCachePrev[key]; prev != nil {
			// Promote warm static label (e.g. axis/legend) into current generation
			// so ephemeral tooltip scrubbing cannot evict it.
			t = prev
			delete(c.textCachePrev, key)
			c.putTextCache(key, t)
		}
	}
	if t == nil {
		w := widget.Text(text).Size(size).Color(col)
		if font != nil {
			w.Font(font)
		}
		if weight != 0 {
			w.Weight(weight)
		}
		t = &chartText{widget: w, size: w.Layout(free, c.env), layout: c.textLayout}
		c.putTextCache(key, t)
	} else if t.layout != c.textLayout {
		// Measured under an earlier Layout: lay it out again under this
		// one's env. A Text keeps its lines while its value, resolved style
		// and fonts are unchanged, so this is cheap unless a theme, font or
		// text scale moved, and then it is the measurement that changed.
		t.size, t.layout = t.widget.Layout(free, c.env), c.textLayout
	}
	return t
}

// paintClosedPolyline fills and strokes a closed polyline reusing c.scratchPath.
func (c *chartCore) paintClosedPolyline(dst *ggui.Canvas, points []ggui.Point, fill, stroke color.Color, width float64) {
	if dst == nil || dst.Image == nil || len(points) < 2 {
		return
	}
	path := &c.scratchPath
	path.Reset()
	path.MoveTo(points[0].X, points[0].Y)
	for _, p := range points[1:] {
		path.LineTo(p.X, p.Y)
	}
	path.Close()
	chartDrawPath(dst, path, fill, stroke, width)
}
func chartDrawPath(dst *ggui.Canvas, path *ggui.Path, fill, stroke color.Color, width float64) {
	dst.FillPath(path, fill)
	dst.StrokePath(path, width, stroke)
}
func (c *chartCore) Paint(dst *ggui.Canvas, r ggui.Rect) {
	n := c.dataLen()
	hasData := n > 0 && len(c.config) > 0
	th := theme.Of(c.env)
	cursor := ggui.CursorShapeDefault
	if hasData {
		cursor = controlkit.ControlCursor(&th, ui.ControlCursorKey)
	}
	c.inter.Hit(dst, r, c, cursor)
	if c.customTip != nil && (r.Empty() || c.active < 0 || c.active >= c.dataLen() || c.tooltip.Disabled || len(c.config) == 0) {
		c.clearCustomTooltip()
	}
	if r.Empty() {
		return
	}
	c.geometryFor(r.Size)
	legendH := c.placePlot(r)
	if c.plot.Empty() {
		c.clearCustomTooltip()
		return
	}
	progress := c.progress()
	if !hasData {
		c.text(dst, c.words.OrDefault().ChartNoData, r.Center().Add(ggui.Pt(0., -7.)), 12, th.MutedFg, .5)
		return
	}
	if c.kind.polar() {
		c.paintPolar(dst, &th, progress)
	} else {
		c.paintAxes(dst, &th)
		c.paintCartesian(dst, &th, progress)
	}
	if c.legend {
		c.paintLegend(dst, ggui.Rct(ggui.Pt(r.Origin.X, r.Origin.Y+r.Size.H-legendH), ggui.Sz(r.Size.W, legendH)))
	}
	controlkit.FocusRing(dst, &c.inter, &th, r, th.RadiusSm, th.Ring, c.env.Motion(th.MotionFast))
	if c.active >= 0 && c.active < n && !c.tooltip.Disabled {
		c.paintTooltip(dst, r)
	}
}

// placePlot insets the plot within r, leaving room for the legend and the
// axes, and returns the legend's height. Measuring the legend shapes every
// label, so it is done once and the height reused for both the plot inset
// and the legend rect.
func (c *chartCore) placePlot(r ggui.Rect) float64 {
	c.plot = ggui.Rct(r.Origin.Add(ggui.Pt(12., 12.)), ggui.Sz(max(0, r.Size.W-24), max(0, r.Size.H-24)))
	if c.kind.polar() {
		c.plot = r
	}
	legendH := 0.
	if c.legend {
		legendH = c.legendHeight(r.Size.W)
		c.plot.Size.H = max(0, c.plot.Size.H-legendH)
	}
	if c.kind.polar() {
		return legendH
	}
	if c.xAxis {
		c.plot.Size.H = max(0, c.plot.Size.H-28)
	}
	if c.yAxis || c.horizontal && c.xAxis {
		c.plot.Origin.X += 40
		c.plot.Size.W = max(0, c.plot.Size.W-40)
	}
	return legendH
}

// paintBars draws one series of bars. Bars and curves are unrelated algorithms,
// so paintCartesian dispatches here rather than inlining both in one loop.
func (c *chartCore) paintBars(dst, clipped *ggui.Canvas, j int, progress float64) {
	r := c.plot
	s := &c.geometry.series[j]
	n := c.dataLen()
	band := r.Size.W / float64(n)
	if c.horizontal {
		band = r.Size.H / float64(n)
	}
	groups := len(c.config)
	group := j
	if c.stack != StackUnstacked {
		groups, group = 1, 0
	}
	width := max(.75, (band*.8)/float64(groups)-2)
	offset := -band*.4 + float64(group)*band*.8/float64(groups) + 1
	zero := s.baseY
	count := s.sampleCount()
	for k := range count {
		i := s.sampleAt(k)
		if !s.valid[i] {
			continue
		}
		top, base := s.top[i], s.basePointAt(i)
		top.Y = zero + (top.Y-zero)*progress
		base.Y = zero + (base.Y-zero)*progress
		p, q := chartPosition(r, top), chartPosition(r, base)
		bar := ggui.Rct(ggui.Pt(p.X+offset, min(p.Y, q.Y)), ggui.Sz(width, math.Abs(q.Y-p.Y)))
		if c.horizontal {
			x0 := r.Origin.X + base.Y*r.Size.W
			x1 := r.Origin.X + top.Y*r.Size.W
			bar = ggui.Rct(ggui.Pt(min(x0, x1), r.Origin.Y+top.X*r.Size.H+offset), ggui.Sz(math.Abs(x1-x0), width))
			p = ggui.Pt(x1, bar.Origin.Y+width/2)
		} else {
			p.X = bar.Origin.X + width/2
		}
		col := c.pointColor(i, j)
		if c.selected >= 0 && c.selected != i {
			col = fade(col, .45)
		}
		c.paintBar(clipped, bar, i, j, col)
		if c.labels && progress == 1 {
			c.paintLabelAt(dst, i, j, p)
		}
	}
}

// yAxisTickLabels returns cached formatted strings for ticks 0..count across
// the chart's current value domain.
func (c *chartCore) yAxisTickLabels(count int, expanded bool) []string {
	g := &c.geometry
	cache := &c.yTickCache
	if !cache.valid || cache.lo != g.lo || cache.hi != g.hi || cache.count != count || cache.expanded != expanded {
		cache.lo = g.lo
		cache.hi = g.hi
		cache.count = count
		cache.expanded = expanded
		cache.valid = true
		n := count + 1
		if cap(cache.labels) < n {
			cache.labels = make([]string, n)
		} else {
			cache.labels = cache.labels[:n]
		}
		span := g.hi - g.lo
		for k := 0; k <= count; k++ {
			v := g.lo + span*float64(k)/float64(count)
			if expanded {
				cache.labels[k] = fmt.Sprintf("%.0f%%", v*100)
			} else {
				cache.labels[k] = chartNumber(v)
			}
		}
	}
	return cache.labels
}

func (c *chartCore) paintAxes(dst *ggui.Canvas, th *theme.Theme) {
	r := c.plot
	var yLabels []string
	if c.yAxis && !c.horizontal {
		yLabels = c.yAxisTickLabels(4, c.stack == StackExpanded)
	}
	for k := 0; k <= 4; k++ {
		f := float64(k) / 4
		y := r.Origin.Y + r.Size.H*(1-f)
		if c.grid {
			if c.horizontal {
				x := r.Origin.X + r.Size.W*f
				dst.StrokeLine(ggui.Pt(x, r.Origin.Y), ggui.Pt(x, r.Origin.Y+r.Size.H), th.BorderWidth, c.gridLine)
			} else {
				dst.StrokeLine(ggui.Pt(r.Origin.X, y), ggui.Pt(r.Origin.X+r.Size.W, y), th.BorderWidth, c.gridLine)
			}
		}
		if yLabels != nil {
			c.text(dst, yLabels[k], ggui.Pt(r.Origin.X-10, y-6), 12, th.MutedFg, 1)
		}
	}
	if c.xAxis {
		c.paintCategoryAxis(dst, th)
	}
}

// paintCategoryAxis names the categories along the axis, every one that
// fits, evenly apart.
func (c *chartCore) paintCategoryAxis(dst *ggui.Canvas, th *theme.Theme) {
	r := c.plot
	n := c.dataLen()
	span := r.Size.W
	if c.horizontal {
		span = r.Size.H
	}
	var names []string // the formatted names, where they were measured
	gap := 60.
	if c.horizontal {
		gap = 24
	} else if th.MutedFg != nil && float64(n)*24 <= span {
		// Few enough categories that every name may fit: space them by the
		// widest, so six months are not thinned to five.
		if cap(c.catLabels) < n {
			c.catLabels = make([]string, n)
		} else {
			c.catLabels = c.catLabels[:n]
		}
		widest := 0.
		for i := range n {
			s := c.labelAt(i)
			if c.tickFormat != nil {
				s = c.tickFormat(s)
			}
			c.catLabels[i] = s
			widest = max(widest, c.measuredText(s, 12, th.MutedFg).size.W)
		}
		names = c.catLabels
		gap = widest + 16
	}
	// Every stride-th category from the first, so the names stay evenly
	// apart whatever is left out.
	stride := max(1, int(math.Ceil(float64(n)/float64(max(2, int(span/gap))))))
	for i := 0; i < n; i += stride {
		f := c.categoryFraction(i)
		var lbl string
		if names != nil {
			lbl = names[i]
		} else if c.tickFormat != nil {
			lbl = c.tickFormat(c.labelAt(i))
		} else {
			lbl = c.labelAt(i)
		}
		if c.horizontal {
			c.text(dst, lbl, ggui.Pt(r.Origin.X-10, r.Origin.Y+f*r.Size.H-6), 12, th.MutedFg, 1)
		} else {
			c.text(dst, lbl, ggui.Pt(r.Origin.X+f*r.Size.W, r.Origin.Y+r.Size.H+10), 12, th.MutedFg, .5)
		}
	}
}
func (c *chartCore) context(i, j int, p ggui.Point) PointContext {
	v, _ := c.value(i, j)
	return PointContext{c.plot, c.env, i, j, c.datumAt(i), c.config[j], v, p, c.pointColor(i, j), c.active == i || c.selected == i}
}
func (c *chartCore) paintLabelAt(dst *ggui.Canvas, i, j int, p ggui.Point) {
	if c.labelPaint != nil {
		c.labelPaint(dst, c.context(i, j, p))
		return
	}
	var label string
	if c.labelFormat != nil {
		label = c.labelFormat(c.context(i, j, p))
	} else {
		v, _ := c.value(i, j)
		label = chartNumber(v)
	}
	fg := theme.Of(c.env).Fg
	if c.kind == KindBar && c.horizontal {
		c.text(dst, label, p.Add(ggui.Pt(8., -7.)), 12, fg, 0)
	} else {
		c.text(dst, label, p.Add(ggui.Pt(0., -22.)), 12, fg, .5)
	}
}
func (c *chartCore) paintDotAt(dst *ggui.Canvas, i, j int, p ggui.Point) {
	if c.dotPaint != nil {
		c.dotPaint(dst, c.context(i, j, p))
		return
	}
	col := c.pointColor(i, j)
	dst.FillCircle(p, 3, col)
	if c.active == i || c.selected == i {
		dst.FillCircle(p, 5, theme.Of(c.env).Card)
		dst.FillCircle(p, 3.5, col)
	}
}
func (c *chartCore) paintCartesian(dst *ggui.Canvas, th *theme.Theme, progress float64) {
	c.paintCursor(dst, th)
	if c.kind != KindBar {
		c.prepareCurves(c.kind == KindLine && progress < 1)
	}
	clipped := dst.Clip(c.plot)
	for j := range c.geometry.series {
		if c.kind == KindBar {
			c.paintBars(dst, clipped, j, progress)
			continue
		}
		c.paintCurveSeries(dst, clipped, j, progress)
	}
}

// paintCursor marks the active category behind the series: a muted band
// across a bar chart, a line across any other.
func (c *chartCore) paintCursor(dst *ggui.Canvas, th *theme.Theme) {
	r := c.plot
	n := c.dataLen()
	if c.active < 0 || c.active >= n || !c.tooltipCursor {
		return
	}
	if c.kind == KindBar {
		band := r.Size.W / float64(n)
		h := ggui.Rct(ggui.Pt(r.Origin.X+float64(c.active)*band, r.Origin.Y), ggui.Sz(band, r.Size.H))
		if c.horizontal {
			band = r.Size.H / float64(n)
			h = ggui.Rct(ggui.Pt(r.Origin.X, r.Origin.Y+float64(c.active)*band), ggui.Sz(r.Size.W, band))
		}
		dst.FillRect(h, th.Muted)
		return
	}
	// A line or area chart's cursor is one border-coloured line behind the
	// series, drawn once: a translucent border stroked again for each series
	// would brighten with their number.
	for _, s := range c.geometry.series {
		if s.valid[c.active] {
			x := chartPosition(r, s.top[c.active]).X
			dst.StrokeLine(ggui.Pt(x, r.Origin.Y), ggui.Pt(x, r.Origin.Y+r.Size.H), th.BorderWidth, th.Border)
			return
		}
	}
}

// paintCurveSeries draws series j's line or area, as much of it as the
// entrance at progress has revealed, and its dots and labels.
func (c *chartCore) paintCurveSeries(dst, clipped *ggui.Canvas, j int, progress float64) {
	r := c.plot
	reveal := clipped
	if progress < 1 && c.kind == KindArea {
		reveal = dst.Clip(ggui.Rct(r.Origin, ggui.Sz(r.Size.W*progress, r.Size.H)))
	}
	col, opacity := c.seriesColor(j), c.seriesOpacity(j)
	reveal.Transform(ggui.Affine{}.Translate(r.Origin.X, r.Origin.Y), func(dst *ggui.Canvas) {
		if c.kind == KindLine && progress < 1 {
			c.strokeLineEntrance(dst, c.curves[j], progress, col)
			return
		}
		for k := range c.curves[j] {
			c.paintCurvePaths(dst, &c.curves[j][k], col, opacity)
		}
	})
	c.paintCurveMarks(dst, j, progress)
}

// strokeLineEntrance strokes the share progress of a line's length, chunk
// by chunk from its start, as a line chart's entrance draws it.
func (c *chartCore) strokeLineEntrance(dst *ggui.Canvas, chunks []chartCurvePaths, progress float64, col color.Color) {
	total := 0.
	for k := range chunks {
		total += chunks[k].length
	}
	remaining := total * progress
	for k := range chunks {
		paths := &chunks[k]
		if remaining <= 0 {
			return
		}
		if remaining < paths.length {
			paths.strokePrefix(dst, remaining, c.stroke, col)
			return
		}
		remaining -= paths.length
		dst.StrokePath(&paths.line, c.stroke, col)
	}
}

// paintCurveMarks draws series j's dots and labels once the entrance is
// over, and the active point's dot throughout.
func (c *chartCore) paintCurveMarks(dst *ggui.Canvas, j int, progress float64) {
	r := c.plot
	s := &c.geometry.series[j]
	if progress == 1 && (c.dots || c.labels) {
		count := s.sampleCount()
		for k := range count {
			i := s.sampleAt(k)
			if !s.valid[i] {
				continue
			}
			p := chartPosition(r, s.top[i])
			if c.dots {
				c.paintDotAt(dst, i, j, p)
			}
			if c.labels {
				c.paintLabelAt(dst, i, j, p)
			}
		}
	}
	if c.active >= 0 && c.active < c.dataLen() && s.valid[c.active] {
		p := chartPosition(r, s.top[c.active])
		c.paintDotAt(dst, c.active, j, p)
	}
}

// curvePath uses natural cubic splines (the reference's default), monotone
// Hermite tangents, straight lines, or midpoint steps. Coordinates are logical.
func curvePath(path *ggui.Path, points []ggui.Point, curve Curve, move bool, trace func(ggui.Point)) {
	n := len(points)
	if n == 0 {
		return
	}
	if move {
		path.MoveTo(points[0].X, points[0].Y)
	} else {
		path.LineTo(points[0].X, points[0].Y)
	}
	if trace != nil {
		trace(points[0])
	}
	previous := points[0]
	lineTo := func(x, y float64) {
		path.LineTo(x, y)
		previous = ggui.Pt(x, y)
		if trace != nil {
			trace(previous)
		}
	}
	cubicTo := func(x1, y1, x2, y2, x3, y3 float64) {
		path.CubicTo(x1, y1, x2, y2, x3, y3)
		if trace != nil {
			for k := 1; k <= 12; k++ {
				t := float64(k) / 12
				u := 1 - t
				trace(ggui.Pt(u*u*u*previous.X+3*u*u*t*x1+3*u*t*t*x2+t*t*t*x3, u*u*u*previous.Y+3*u*u*t*y1+3*u*t*t*y2+t*t*t*y3))
			}
		}
		previous = ggui.Pt(x3, y3)
	}

	if n == 1 {
		return
	}
	if curve == CurveNatural && n > 2 {
		var ctrlBuf [25]ggui.Point
		var rhsBuf [25]ggui.Point
		var diagBuf [25]float64
		var control []ggui.Point
		if n-1 <= len(ctrlBuf) {
			control = naturalControlsInto(points, ctrlBuf[:n-1], rhsBuf[:n-1], diagBuf[:n-1])
		} else {
			control = naturalControls(points)
		}
		for i := 0; i < n-1; i++ {
			q := ggui.Pt((points[n-1].X+control[n-2].X)/2, (points[n-1].Y+control[n-2].Y)/2)
			if i < n-2 {
				q = ggui.Pt(2*points[i+1].X-control[i+1].X, 2*points[i+1].Y-control[i+1].Y)
			}
			p := points[i+1]
			cubicTo(control[i].X, control[i].Y, q.X, q.Y, p.X, p.Y)
		}
		return
	}
	var slopeBuf [25]float64
	var slopes []float64
	if curve == CurveMonotone {
		if n <= len(slopeBuf) {
			slopes = monotoneSlopesInto(points, slopeBuf[:n])
		} else {
			slopes = monotoneSlopes(points)
		}
	}
	for i := 1; i < n; i++ {
		p, q := points[i-1], points[i]
		switch curve {
		case CurveStep:
			mid := (p.X + q.X) / 2
			lineTo(mid, p.Y)
			lineTo(mid, q.Y)
			lineTo(q.X, q.Y)
		case CurveMonotone:
			dx := (q.X - p.X) / 3
			cubicTo(p.X+dx, p.Y+slopes[i-1]*dx, q.X-dx, q.Y-slopes[i]*dx, q.X, q.Y)
		default:
			lineTo(q.X, q.Y)
		}
	}
}

// naturalControls returns the first Bezier control point of each segment of
// the natural cubic spline through points, by solving the tridiagonal system
// the spline's continuity conditions give. It expects at least three points.
func naturalControls(points []ggui.Point) []ggui.Point {
	n := len(points)
	return naturalControlsInto(points, make([]ggui.Point, n-1), make([]ggui.Point, n-1), make([]float64, n-1))
}

func naturalControlsInto(points, control, rhs []ggui.Point, diag []float64) []ggui.Point {
	n := len(points)
	rhs[0] = ggui.Pt(points[0].X+2*points[1].X, points[0].Y+2*points[1].Y)
	diag[0] = 2
	// Forward sweep: eliminate the sub-diagonal, carrying the elimination
	// into the right-hand side. The last row has the free-end coefficients.
	for i := 1; i < n-1; i++ {
		a, b := 1., 4.
		rhs[i] = ggui.Pt(4*points[i].X+2*points[i+1].X, 4*points[i].Y+2*points[i+1].Y)
		if i == n-2 {
			a = 2
			b = 7
			rhs[i] = ggui.Pt(8*points[i].X+points[i+1].X, 8*points[i].Y+points[i+1].Y)
		}
		factor := a / diag[i-1]
		diag[i] = b - factor
		rhs[i].X -= factor * rhs[i-1].X
		rhs[i].Y -= factor * rhs[i-1].Y
	}
	// Back substitution.
	control[n-2] = ggui.Pt(rhs[n-2].X/diag[n-2], rhs[n-2].Y/diag[n-2])
	for i := n - 3; i >= 0; i-- {
		control[i] = ggui.Pt((rhs[i].X-control[i+1].X)/diag[i], (rhs[i].Y-control[i+1].Y)/diag[i])
	}
	return control
}

// monotoneSlopes returns the tangent at each point for a Fritsch-Carlson
// monotone cubic: the harmonic-mean slope where the neighbouring segments
// agree in direction, and zero at a turning point, so the curve never
// overshoots a value the data does not have.
func monotoneSlopes(points []ggui.Point) []float64 {
	return monotoneSlopesInto(points, make([]float64, len(points)))
}

func monotoneSlopesInto(points []ggui.Point, slopes []float64) []float64 {
	n := len(points)
	for i := range n {
		switch {
		case i == 0:
			slopes[i] = (points[1].Y - points[0].Y) / (points[1].X - points[0].X)
		case i == n-1:
			slopes[i] = (points[i].Y - points[i-1].Y) / (points[i].X - points[i-1].X)
		default:
			a := (points[i].Y - points[i-1].Y) / (points[i].X - points[i-1].X)
			b := (points[i+1].Y - points[i].Y) / (points[i+1].X - points[i].X)
			if a*b > 0 {
				slopes[i] = math.Copysign(min(math.Abs(a), math.Abs(b), .5*math.Abs(a+b)), a)
			} else {
				slopes[i] = 0
			}
		}
	}
	return slopes
}

type chartCurvePaths struct {
	line, fill, partial ggui.Path
	samples             []ggui.Point
	lengths             []float64
	length              float64
}

func (c *chartCore) prepareCurves(needTrace bool) {
	if c.curvesValid && c.curveSize == c.plot.Size && (!needTrace || c.curvesTraced) {
		return
	}
	c.curveSize = c.plot.Size
	c.curvesValid = true
	c.curvesTraced = needTrace
	nSeries := len(c.geometry.series)
	if cap(c.curves) < nSeries {
		old := c.curves
		c.curves = make([][]chartCurvePaths, nSeries)
		copy(c.curves, old)
	} else {
		if len(c.curves) > nSeries {
			clear(c.curves[nSeries:])
		}
		c.curves = c.curves[:nSeries]
	}
	for j := range c.geometry.series {
		s := &c.geometry.series[j]
		count := s.sampleCount()
		chunkIdx := 0
		for start := 0; start < count; {
			for start < count && !s.valid[s.sampleAt(start)] {
				start++
			}
			end := start
			for end < count && s.valid[s.sampleAt(end)] {
				end++
			}
			if end-start > 1 {
				c.curves[j], chunkIdx = c.appendCurveRun(c.curves[j], chunkIdx, s, start, end, needTrace)
			}
			start = end + 1
		}
		c.curves[j] = c.curves[j][:chunkIdx]
	}
}

// appendCurveRun populates chunks starting at chunkIdx with paths through
// sample indices [start, end), an unbroken stretch of the series s's sampled
// points. Chunks bound stencil winding complexity for dense, oscillating
// curves; adjacent chunks share their endpoint so the chart stays continuous.
func (c *chartCore) appendCurveRun(chunks []chartCurvePaths, chunkIdx int, s *chartSeriesGeometry, start, end int, needTrace bool) ([]chartCurvePaths, int) {
	localPlot := ggui.Rct(ggui.Pt(0, 0), c.plot.Size)
	var topBuf [25]ggui.Point
	var baseBuf [25]ggui.Point
	for first := start; first < end-1; {
		last := min(first+25, end)
		cnt := last - first
		top := topBuf[:cnt]
		var base []ggui.Point
		if c.kind == KindArea {
			base = baseBuf[:cnt]
		}
		for k := range cnt {
			i := s.sampleAt(first + k)
			top[k] = chartPosition(localPlot, s.top[i])
			if c.kind == KindArea {
				base[cnt-1-k] = chartPosition(localPlot, s.basePointAt(i))
			}
		}
		if chunkIdx < cap(chunks) {
			chunks = chunks[:chunkIdx+1]
		} else {
			chunks = append(chunks, chartCurvePaths{})
		}
		paths := &chunks[chunkIdx]
		paths.line.Reset()
		paths.fill.Reset()
		paths.partial.Reset()
		paths.samples = paths.samples[:0]
		paths.lengths = paths.lengths[:0]
		paths.length = 0
		if needTrace {
			curvePath(&paths.line, top, c.curve, true, func(p ggui.Point) {
				if len(paths.samples) > 0 {
					q := paths.samples[len(paths.samples)-1]
					paths.length += math.Hypot(p.X-q.X, p.Y-q.Y)
				}
				paths.samples = append(paths.samples, p)
				paths.lengths = append(paths.lengths, paths.length)
			})
		} else {
			curvePath(&paths.line, top, c.curve, true, nil)
		}
		if c.kind == KindArea {
			curvePath(&paths.fill, top, c.curve, true, nil)
			curvePath(&paths.fill, base, c.curve, false, nil)
			paths.fill.Close()
		}
		chunkIdx++
		first = last - 1
	}
	return chunks, chunkIdx
}
func (c *chartCore) paintCurvePaths(dst *ggui.Canvas, paths *chartCurvePaths, col color.Color, opacity float64) {
	if c.kind == KindArea {
		if c.gradient {
			dst.FillPathGradient(&paths.fill, ggui.Rct(ggui.Pt(0, 0), c.plot.Size), fade(col, .8), fade(col, .05))
		} else {
			dst.FillPath(&paths.fill, fade(col, opacity))
		}
	}
	dst.StrokePath(&paths.line, c.stroke, col)
}

func (c *chartCore) paintBar(dst *ggui.Canvas, bar ggui.Rect, i, j int, col color.Color) {
	radius := min(c.corner, bar.Size.W/2, bar.Size.H/2)
	dst.FillRoundRect(bar, radius, col)
	if c.stack == StackUnstacked || radius <= 0 {
		return
	}
	var neg, before, after bool
	if flags := c.geometry.series[j].barFlags; i < len(flags) {
		f := flags[i]
		neg = f&barFlagNeg != 0
		before = f&barFlagBefore != 0
		after = f&barFlagAfter != 0
	} else {
		v, _ := c.value(i, j)
		neg = v < 0
		before, after = c.stackNeighbours(i, j, v)
	}
	// Square only internal joins. The two exposed ends retain their rounding.
	first, last := before, after
	if (!c.horizontal && !neg) || (c.horizontal && neg) {
		first, last = after, before
	}
	if c.horizontal {
		if first {
			dst.FillRect(ggui.Rct(bar.Origin, ggui.Sz(radius, bar.Size.H)), col)
		}
		if last {
			dst.FillRect(ggui.Rct(bar.Origin.Add(ggui.Pt(bar.Size.W-radius, 0.)), ggui.Sz(radius, bar.Size.H)), col)
		}
	} else {
		if first {
			dst.FillRect(ggui.Rct(bar.Origin, ggui.Sz(bar.Size.W, radius)), col)
		}
		if last {
			dst.FillRect(ggui.Rct(bar.Origin.Add(ggui.Pt(0., bar.Size.H-radius)), ggui.Sz(bar.Size.W, radius)), col)
		}
	}
}

// stackNeighbours reports whether category i holds, in a series before j
// and in one after it, a nonzero value whose sign does not oppose v's: the
// bars stacked against bar (i, j) on either side.
func (c *chartCore) stackNeighbours(i, j int, v float64) (before, after bool) {
	for k := range c.config {
		other, ok := c.value(i, k)
		if !ok || other == 0 || v*other < 0 {
			continue
		}
		if k < j {
			before = true
		}
		if k > j {
			after = true
		}
	}
	return before, after
}

func (p *chartCurvePaths) strokePrefix(dst *ggui.Canvas, length, width float64, col color.Color) {
	if len(p.samples) < 2 {
		return
	}
	end := sort.SearchFloat64s(p.lengths, length)
	if end >= len(p.samples) {
		dst.StrokePath(&p.line, width, col)
		return
	}
	p.partial.Reset()
	p.partial.MoveTo(p.samples[0].X, p.samples[0].Y)
	for _, q := range p.samples[1:end] {
		p.partial.LineTo(q.X, q.Y)
	}
	if end > 0 {
		a, b := p.samples[end-1], p.samples[end]
		span := p.lengths[end] - p.lengths[end-1]
		f := 0.
		if span > 0 {
			f = (length - p.lengths[end-1]) / span
		}
		p.partial.LineTo(a.X+(b.X-a.X)*f, a.Y+(b.Y-a.Y)*f)
	}
	dst.StrokePath(&p.partial, width, col)
}
