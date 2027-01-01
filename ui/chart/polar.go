package chart

import (
	"image/color"
	"math"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/theme"
)

// sectorSpec is an annular wedge: the ring between inner and outer about
// center, swept from start to end degrees, its corners rounded by up to
// rounded.
type sectorSpec struct {
	center                            ggui.Point
	inner, outer, start, end, rounded float64
}

func (c *chartCore) paintSector(dst *ggui.Canvas, s sectorSpec, col color.Color, separator color.Color) {
	center, inner, outer, start, end := s.center, s.inner, s.outer, s.start, s.end
	if dst == nil || dst.Image == nil || outer <= inner || end == start {
		return
	}
	sweep := end - start
	sign := math.Copysign(1, sweep)
	corner := min(max(0, s.rounded), (outer-inner)/2, math.Abs(sweep)*math.Pi/180*max(inner, 1)/2)
	if math.Abs(sweep) >= 359.9 {
		corner = 0
	}
	outsideOffset := corner / outer * 180 / math.Pi * sign
	insideOffset := corner / max(inner, 1) * 180 / math.Pi * sign
	path := &c.scratchPath
	path.Reset()
	first := polarPoint(center, outer, start+outsideOffset)
	path.MoveTo(first.X, first.Y)
	// Approximate each circular arc with at most one cubic Bezier per quarter
	// turn (within 0.03% of the true circle), avoiding dense polylines whose
	// many tiny corners multiply StrokePath round-join vertices.
	arc := func(radius, aDeg, bDeg float64) {
		delta := (bDeg - aDeg) * math.Pi / 180
		if math.Abs(delta) < 1e-9 || radius <= 0 {
			p := polarPoint(center, radius, bDeg)
			path.LineTo(p.X, p.Y)
			return
		}
		n := max(1, int(math.Ceil(math.Abs(delta)/(math.Pi/2)-1e-9)))
		step := delta / float64(n)
		k := 4.0 / 3.0 * math.Tan(step/4.0) * radius
		a0 := aDeg * math.Pi / 180
		for range n {
			a1 := a0 + step
			x0, y0 := center.X+radius*math.Cos(a0), center.Y-radius*math.Sin(a0)
			x1, y1 := center.X+radius*math.Cos(a1), center.Y-radius*math.Sin(a1)
			path.CubicTo(
				x0-k*math.Sin(a0), y0-k*math.Cos(a0),
				x1+k*math.Sin(a1), y1+k*math.Cos(a1),
				x1, y1,
			)
			a0 = a1
		}
	}
	line := func(p ggui.Point) { path.LineTo(p.X, p.Y) }
	if corner <= 0 {
		arc(outer, start, end)
		if inner > 0 {
			line(polarPoint(center, inner, end))
			arc(inner, end, start)
		} else {
			line(center)
		}
		path.Close()
		chartDrawPath(dst, path, col, separator, 2)
		return
	}
	quad := func(control, end ggui.Point) { path.QuadTo(control.X, control.Y, end.X, end.Y) }
	arc(outer, start+outsideOffset, end-outsideOffset)
	quad(polarPoint(center, outer, end), polarPoint(center, outer-corner, end))
	line(polarPoint(center, inner+corner, end))
	quad(polarPoint(center, inner, end), polarPoint(center, inner, end-insideOffset))
	arc(inner, end-insideOffset, start+insideOffset)
	quad(polarPoint(center, inner, start), polarPoint(center, inner+corner, start))
	line(polarPoint(center, outer-corner, start))
	quad(polarPoint(center, outer, start), first)
	path.Close()
	chartDrawPath(dst, path, col, separator, 2)
}
func (c *chartCore) paintPolar(dst *ggui.Canvas, th *theme.Theme, progress float64) {
	frame := c.polarFrame()
	if frame.radius <= 0 {
		return
	}
	switch c.kind {
	case KindRadar:
		c.paintRadar(dst, th, frame, progress)
	case KindPie:
		c.paintPie(dst, th, frame, progress)
	case KindRadial:
		c.paintRadial(dst, th, frame, progress)
	}
	if c.centerValue != "" {
		c.text(dst, c.centerValue, frame.center.Add(ggui.Pt(0., -22.)), 28, th.Fg, .5)
		c.text(dst, c.centerLabel, frame.center.Add(ggui.Pt(0., 12.)), 12, th.MutedFg, .5)
	}
}

// pieRing is one series' ring of a pie: its radii, and the positive total
// its slices share.
type pieRing struct {
	series              int
	inner, outer, total float64
}

// pieRingFor places series j's ring: the series split the disc's band
// evenly, the first outermost, unless a series sets its own radii.
func (c *chartCore) pieRingFor(j int, frame polarFrame) pieRing {
	radius := frame.radius
	rings := len(c.config)
	outer := radius - float64(j)*(radius*(1-c.inner))/float64(rings)
	inner := frame.inner
	if rings > 1 {
		inner = outer - radius*(1-c.inner)/float64(rings) + 3
	}
	series := c.config[j]
	if series.OuterRadius > 0 {
		outer = radius * clamp(series.OuterRadius, 0, 1)
		inner = radius * clamp(series.InnerRadius, 0, series.OuterRadius)
	}
	return pieRing{series: j, inner: inner, outer: outer, total: c.positiveTotal(j)}
}
func (c *chartCore) paintPie(dst *ggui.Canvas, th *theme.Theme, frame polarFrame, progress float64) {
	for j := range c.config {
		if ring := c.pieRingFor(j, frame); ring.total > 0 {
			c.paintPieRing(dst, th, frame, ring, progress)
		}
	}
}

// paintPieRing draws a ring's slices, the selected one pulled out and, with
// an active ring, circled, and their labels once the entrance is over.
func (c *chartCore) paintPieRing(dst *ggui.Canvas, th *theme.Theme, frame polarFrame, ring pieRing, progress float64) {
	j := ring.series
	var sep color.Color
	if c.separators {
		sep = th.Card
	}
	startDeg, endDeg := c.startAngle.Degrees(), c.endAngle.Degrees()
	angle := startDeg
	n := c.dataLen()
	for i := range n {
		v, ok := c.value(i, j)
		if !ok || v <= 0 {
			continue
		}
		sweep := (endDeg - startDeg) * v / ring.total * progress
		end := angle + sweep
		slice := sectorSpec{center: frame.center, inner: ring.inner, outer: ring.outer, start: angle, end: end}
		if i == c.selected {
			slice.outer += 10
		}
		c.paintSector(dst, slice, c.pointColor(i, j), sep)
		if c.activeRing && i == c.selected {
			c.paintSector(dst, sectorSpec{center: frame.center, inner: ring.outer + 12, outer: ring.outer + 25, start: angle, end: end}, c.pointColor(i, j), nil)
		}
		if c.labels && progress == 1 {
			mid := (angle + end) / 2
			p := polarPoint(frame.center, (slice.inner+slice.outer)/2, mid)
			if !c.labelInside {
				p = polarPoint(frame.center, slice.outer+18, mid)
			}
			p.Y += 16
			c.paintLabelAt(dst, i, j, p)
		}
		angle = end
	}
}
func (c *chartCore) paintRadial(dst *ggui.Canvas, th *theme.Theme, frame polarFrame, progress float64) {
	if c.grid {
		for k := 1; k <= 5; k++ {
			c.radarPoints = circlePointsInto(c.radarPoints, frame.center, frame.radius*float64(k)/5)
			c.paintClosedPolyline(dst, c.radarPoints, nil, th.Border, 1)
		}
	}
	if c.stack != StackUnstacked {
		c.paintRadialStacks(dst, th, frame, progress)
		return
	}
	c.paintRadialBands(dst, th, frame, progress)
}

// paintRadialStacks gives each category a band of its own, its sweep split
// among the series in proportion to their positive values.
func (c *chartCore) paintRadialStacks(dst *ggui.Canvas, th *theme.Theme, frame polarFrame, progress float64) {
	n := c.dataLen()
	band := (frame.radius - frame.inner) / float64(n)
	startDeg, endDeg := c.startAngle.Degrees(), c.endAngle.Degrees()
	for i := range n {
		total := 0.
		for j := range c.config {
			if v, ok := c.value(i, j); ok && v > 0 {
				total += v
			}
		}
		if total == 0 {
			continue
		}
		angle := startDeg
		in := frame.inner + float64(i)*band
		out := in + band*.8
		if c.radialTrack {
			c.paintSector(dst, sectorSpec{center: frame.center, inner: in, outer: out, start: 0, end: 360}, th.Muted, nil)
		}
		for j := range c.config {
			v, ok := c.value(i, j)
			if !ok || v <= 0 {
				continue
			}
			end := angle + (endDeg-startDeg)*v/total*progress
			c.paintSector(dst, sectorSpec{center: frame.center, inner: in, outer: out, start: angle, end: end, rounded: c.corner}, c.seriesColor(j), nil)
			angle = end
		}
	}
}

// radialMaximum is the value a full sweep of an unstacked radial chart
// stands for: the domain's maximum when set, else the largest value shown.
func (c *chartCore) radialMaximum() float64 {
	if c.domainSet {
		return c.domainMax
	}
	n := c.dataLen()
	maximum := max(0, c.geometry.hi)
	if n == 1 {
		maximum = 0
		for j := range c.config {
			if v, ok := c.value(0, j); ok {
				maximum = max(maximum, v)
			}
		}
	}
	for i := range n {
		if v, ok := c.value(i, 0); ok {
			maximum = max(maximum, v)
		}
	}
	return maximum
}

// paintRadialBands gives each category's first-series value an arc on a
// band of its own, over a track, and labels the bands along their arcs.
func (c *chartCore) paintRadialBands(dst *ggui.Canvas, th *theme.Theme, frame polarFrame, progress float64) {
	maximum := c.radialMaximum()
	if maximum <= 0 {
		return
	}
	n := c.dataLen()
	band := (frame.radius - frame.inner) / float64(n)
	startDeg, endDeg := c.startAngle.Degrees(), c.endAngle.Degrees()
	for i := range n {
		v, ok := c.value(i, 0)
		if !ok || v <= 0 {
			continue
		}
		in := frame.inner + float64(i)*band + band*.1
		out := in + band*.8
		if c.radialTrack {
			c.paintSector(dst, sectorSpec{center: frame.center, inner: in, outer: out, start: 0, end: 360}, th.Muted, nil)
		}
		end := startDeg + (endDeg-startDeg)*clamp(v/maximum, 0, 1)*progress
		c.paintSector(dst, sectorSpec{center: frame.center, inner: in, outer: out, start: startDeg, end: end, rounded: c.corner}, c.pointColor(i, 0), nil)
		if c.labels && progress == 1 {
			label := c.labelAt(i)
			if c.labelFormat != nil {
				label = c.labelFormat(c.context(i, 0, polarPoint(frame.center, (in+out)/2, startDeg)))
			}
			c.arcLabel(dst, label, frame.center, (in+out)/2, startDeg, th.Fg)
		}
	}
}
func (c *chartCore) paintRadar(dst *ggui.Canvas, th *theme.Theme, frame polarFrame, progress float64) {
	if c.dataLen() < 3 {
		return
	}
	rings := c.polarGrid.Rings
	if rings <= 0 {
		rings = 5
	}
	if c.grid {
		c.paintRadarGrid(dst, th, frame, rings)
	}
	c.paintRadarCategories(dst, th, frame)
	if c.yAxis {
		yLabels := c.yAxisTickLabels(rings, false)
		for k := 1; k <= rings; k++ {
			f := float64(k) / float64(rings)
			p := polarPoint(frame.center, frame.radius*f, 60)
			c.text(dst, yLabels[k], p, 11, th.Fg, .5)
		}
	}
	for j := range c.config {
		c.paintRadarSeries(dst, frame, j, progress)
	}
}

// paintRadarGrid draws the radar's rings, the outermost first, as circles or
// as polygons through the spokes, and then the spokes, as PolarGrid asks.
func (c *chartCore) paintRadarGrid(dst *ggui.Canvas, th *theme.Theme, frame polarFrame, rings int) {
	grid := c.polarGrid
	n := c.dataLen()
	if !grid.HideRings {
		for k := rings; k >= 1; k-- {
			r := frame.radius * float64(k) / float64(rings)
			var fill color.Color
			if grid.Fill && k == rings {
				fill = fade(c.seriesColor(0), .2)
			}
			if !grid.Circle {
				points := resizeSlice(c.radarPoints, n)
				for i := range points {
					points[i] = polarPoint(frame.center, r, radarAngle(i, n))
				}
				c.radarPoints = points
			} else {
				c.radarPoints = circlePointsInto(c.radarPoints, frame.center, r)
			}
			c.paintClosedPolyline(dst, c.radarPoints, fill, th.Border, 1)
		}
	}
	if !grid.HideSpokes {
		for i := range n {
			dst.StrokeLine(frame.center, polarPoint(frame.center, frame.radius, radarAngle(i, n)), 1, th.Border)
		}
	}
}

// paintRadarCategories names each spoke past the rim: through the tick
// painter when set, else with the category's icon, else with its label.
func (c *chartCore) paintRadarCategories(dst *ggui.Canvas, th *theme.Theme, frame polarFrame) {
	n := c.dataLen()
	for i := range n {
		angle := radarAngle(i, n)
		p := polarPoint(frame.center, frame.radius+16, angle)
		if c.tickPaint != nil {
			c.tickPaint(dst, c.context(i, 0, p))
		} else if icon := c.iconAt(i); icon != "" {
			ui.PaintIcon(dst, c.env, icon, ggui.Rct(p.Add(ggui.Pt(-8., -8.)), ggui.Sz(16., 16.)), th.MutedFg, 0)
		} else {
			label := c.labelAt(i)
			if c.tickFormat != nil {
				label = c.tickFormat(label)
			}
			c.text(dst, label, p.Add(ggui.Pt(0., -6.)), 12, th.MutedFg, .5)
		}
	}
}

// paintRadarSeries draws series j's polygon, grown out from the center by
// progress, and once it is whole, its dots and labels.
func (c *chartCore) paintRadarSeries(dst *ggui.Canvas, frame polarFrame, j int, progress float64) {
	n := c.dataLen()
	points := resizeSlice(c.radarPoints, n)
	c.radarPoints = points
	span := c.geometry.hi - c.geometry.lo
	for i := range n {
		v, ok := c.value(i, j)
		if !ok {
			v = 0
		}
		f := clamp((v-c.geometry.lo)/span, 0, 1)
		points[i] = polarPoint(frame.center, frame.radius*f*progress, radarAngle(i, n))
	}
	col := c.seriesColor(j)
	c.paintClosedPolyline(dst, points, fade(col, c.seriesOpacity(j)), col, c.stroke)
	if progress != 1 {
		return
	}
	for i, p := range points {
		if _, ok := c.value(i, j); !ok {
			continue
		}
		if c.dots || c.active == i {
			c.paintDotAt(dst, i, j, p)
		}
		if c.labels {
			c.paintLabelAt(dst, i, j, p)
		}
	}
}

func (c *chartCore) arcLabel(dst *ggui.Canvas, label string, center ggui.Point, radius, start float64, col color.Color) {
	angle := start + 4
	for _, r := range label {
		text := c.measuredText(string(r), 10, col)
		advance := text.size.W / max(1, radius) * 180 / math.Pi
		a := angle + advance/2
		p := polarPoint(center, radius, a)
		rect := ggui.Rct(p.Add(ggui.Pt(-text.size.W/2, -text.size.H/2)), text.size)
		text.widget.PaintRotated(dst, rect, (-a-90)*math.Pi/180)
		angle += advance
	}
}
