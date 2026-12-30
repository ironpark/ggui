package chart

import (
	"math"
	"sort"

	"github.com/ironpark/ggui"
)

type chartGeometry struct {
	lo, hi        float64
	series        []chartSeriesGeometry
	levels        stackLevels // reusable scratch buffers across data revisions
	firstPos      []int
	lastPos       []int
	firstNeg      []int
	lastNeg       []int
	baseSamples   []int
	mergedSamples []int
}

const (
	barFlagNeg uint8 = 1 << iota
	barFlagBefore
	barFlagAfter
)

type chartSeriesGeometry struct {
	top, base     []ggui.Point
	baseY         float64 // normalized baseline Y when base is omitted (unstacked charts)
	valid         []bool
	barFlags      []uint8 // precomputed for stacked bar charts
	indices       []int
	sampled       bool // false when identity indices 0..len(top)-1 apply without downsampling
	topTree       m4Tree
	baseTree      m4Tree
	topTreeBuilt  bool
	baseTreeBuilt bool
}

func (s *chartSeriesGeometry) baseYAt(i int) float64 {
	if len(s.base) > 0 {
		return s.base[i].Y
	}
	return s.baseY
}

func (s *chartSeriesGeometry) basePointAt(i int) ggui.Point {
	if len(s.base) > 0 {
		return s.base[i]
	}
	return ggui.Pt(s.top[i].X, s.baseY)
}

func (s *chartSeriesGeometry) sampleCount() int {
	if !s.sampled {
		return len(s.top)
	}
	return len(s.indices)
}

func (s *chartSeriesGeometry) sampleAt(k int) int {
	if !s.sampled {
		return k
	}
	return s.indices[k]
}

// stackLevels is where each category's next stacked value starts, above zero
// for a positive value and below it for a negative one, and the magnitude an
// expanded stack divides each category by.
type stackLevels struct {
	pos, neg, sums []float64
}

// push stacks v on category i and returns the level it starts from.
func (l stackLevels) push(i int, v float64) float64 {
	if v >= 0 {
		base := l.pos[i]
		l.pos[i] += v
		return base
	}
	base := l.neg[i]
	l.neg[i] += v
	return base
}

// geometryFor prepares normalized points once per data revision and resamples
// display-resolution indices only when the data or pixel bucket count changes.
// Paint only transforms those points; input lookup never scans Cartesian data.
func (c *chartCore) geometryFor(size ggui.Size) {
	if c.cacheSize == size && c.cacheRevision == c.revision {
		return
	}
	c.cacheSize = size
	c.cacheRevision = c.revision
	if c.kind == KindPie {
		c.dataCacheRev = c.revision
		return
	}
	if c.dataCacheRev != c.revision {
		c.buildDataGeometry()
		c.dataCacheRev = c.revision
		c.sampleCacheBuckets = -1
		c.curvesValid = false
	}
	if c.kind.polar() {
		return
	}
	pixels := size.W
	if c.horizontal {
		pixels = size.H
	}
	buckets := int(max(1, pixels))
	if c.sampleCacheRev == c.revision && c.sampleCacheBuckets == buckets && c.sampleCacheHoriz == c.horizontal {
		return
	}
	c.sampleCacheRev = c.revision
	c.sampleCacheBuckets = buckets
	c.sampleCacheHoriz = c.horizontal
	c.curvesValid = false
	for j := range c.geometry.series {
		s := &c.geometry.series[j]
		if len(s.top) <= buckets*4 {
			s.sampled = false
			continue
		}
		s.sampled = true
		if !s.topTreeBuilt {
			s.topTree.build(s.top, s.valid)
			s.topTreeBuilt = true
		}
		s.indices = s.topTree.samplesInto(s.indices[:0], s.top, s.valid, buckets)
		if c.stack != StackUnstacked {
			if !s.baseTreeBuilt {
				s.baseTree.build(s.base, s.valid)
				s.baseTreeBuilt = true
			}
			c.geometry.baseSamples = s.baseTree.samplesInto(c.geometry.baseSamples[:0], s.base, s.valid, buckets)
			merged := mergeChartSamplesInto(c.geometry.mergedSamples[:0], s.indices, c.geometry.baseSamples)
			c.geometry.mergedSamples = s.indices
			s.indices = merged
		}
	}
}

func resizeSlice[T any](s []T, n int) []T {
	if cap(s) < n {
		return make([]T, n)
	}
	return s[:n]
}

func (c *chartCore) buildDataGeometry() {
	n := c.dataLen()
	nSeries := len(c.config)
	g := &c.geometry
	g.lo, g.hi = 0, 0
	if cap(g.series) < nSeries {
		old := g.series
		g.series = make([]chartSeriesGeometry, nSeries)
		copy(g.series, old)
	} else {
		if len(g.series) > nSeries {
			clear(g.series[nSeries:])
		}
		g.series = g.series[:nSeries]
	}
	var levels stackLevels
	if c.stack != StackUnstacked {
		g.levels.pos = resizeSlice(g.levels.pos, n)
		g.levels.neg = resizeSlice(g.levels.neg, n)
		clear(g.levels.pos)
		clear(g.levels.neg)
		levels.pos = g.levels.pos
		levels.neg = g.levels.neg
		if c.stack == StackExpanded {
			g.levels.sums = resizeSlice(g.levels.sums, n)
			clear(g.levels.sums)
			levels.sums = g.levels.sums
			c.sumMagnitudes(levels.sums)
		}
	}
	needBarFlags := c.kind == KindBar && c.stack != StackUnstacked
	var firstPos, lastPos, firstNeg, lastNeg []int
	if needBarFlags {
		g.firstPos = resizeSlice(g.firstPos, n)
		g.lastPos = resizeSlice(g.lastPos, n)
		g.firstNeg = resizeSlice(g.firstNeg, n)
		g.lastNeg = resizeSlice(g.lastNeg, n)
		firstPos, lastPos, firstNeg, lastNeg = g.firstPos, g.lastPos, g.firstNeg, g.lastNeg
		for i := range n {
			firstPos[i], lastPos[i], firstNeg[i], lastNeg[i] = -1, -1, -1, -1
		}
	}
	for j := range c.config {
		c.seriesGeometry(j, &g.series[j], levels, g, needBarFlags, firstPos, lastPos, firstNeg, lastNeg)
	}
	if needBarFlags {
		for j := range g.series {
			s := &g.series[j]
			for i := range n {
				if !s.valid[i] {
					continue
				}
				var before, after bool
				if s.barFlags[i]&barFlagNeg != 0 {
					before = firstNeg[i] >= 0 && firstNeg[i] < j
					after = lastNeg[i] > j
				} else if s.top[i].Y != s.base[i].Y {
					before = firstPos[i] >= 0 && firstPos[i] < j
					after = lastPos[i] > j
				} else {
					before = (firstPos[i] >= 0 && firstPos[i] < j) || (firstNeg[i] >= 0 && firstNeg[i] < j)
					after = lastPos[i] > j || lastNeg[i] > j
				}
				if before {
					s.barFlags[i] |= barFlagBefore
				}
				if after {
					s.barFlags[i] |= barFlagAfter
				}
			}
		}
	}
	g.lo, g.hi = c.valueDomain(g.lo, g.hi)
	g.normalize()
}

// sumMagnitudes adds each category's total magnitude across the series to
// sums, which an expanded stack divides its values by.
func (c *chartCore) sumMagnitudes(sums []float64) {
	m := c.mat
	if m == nil || m.n == 0 || m.nSeries == 0 {
		return
	}
	n := m.n
	values := m.values
	bits := m.validBits
	for j := range m.nSeries {
		off := j * n
		for i := range n {
			idx := off + i
			if bits[idx>>6]&(1<<(uint(idx)&63)) != 0 {
				sums[i] += math.Abs(values[idx])
			}
		}
	}
}

// seriesGeometry places series j's values on their categories, stacked on
// levels, and widens g's lo and hi to cover them.
func (c *chartCore) seriesGeometry(j int, s *chartSeriesGeometry, levels stackLevels, g *chartGeometry, needBarFlags bool, firstPos, lastPos, firstNeg, lastNeg []int) {
	n := c.dataLen()
	s.top = resizeSlice(s.top, n)
	s.valid = resizeSlice(s.valid, n)
	s.topTreeBuilt = false
	s.baseTreeBuilt = false
	stacked := c.stack != StackUnstacked
	if stacked {
		s.base = resizeSlice(s.base, n)
	} else {
		s.base = nil
	}
	if needBarFlags {
		s.barFlags = resizeSlice(s.barFlags, n)
		clear(s.barFlags)
	} else {
		s.barFlags = nil
	}
	if n == 0 {
		return
	}
	m := c.mat
	off := j * n
	values := m.values
	bits := m.validBits
	isBar := c.kind == KindBar
	invBarN := 1.0 / float64(n)
	var invSpan float64
	if n > 1 {
		invSpan = 1.0 / float64(n-1)
	}
	for i := range n {
		idx := off + i
		ok := bits[idx>>6]&(1<<(uint(idx)&63)) != 0
		s.valid[i] = ok
		if !ok {
			s.top[i] = ggui.Point{}
			if stacked {
				s.base[i] = ggui.Point{}
			}
			continue
		}
		v := values[idx]
		if needBarFlags {
			if v > 0 {
				if firstPos[i] < 0 {
					firstPos[i] = j
				}
				lastPos[i] = j
			} else if v < 0 {
				s.barFlags[i] = barFlagNeg
				if firstNeg[i] < 0 {
					firstNeg[i] = j
				}
				lastNeg[i] = j
			}
		}
		if c.stack == StackExpanded && levels.sums[i] > 0 {
			v /= levels.sums[i]
		}
		base := 0.
		if stacked {
			base = levels.push(i, v)
		}
		g.lo = min(g.lo, base, base+v)
		g.hi = max(g.hi, base, base+v)
		var x float64
		if isBar {
			x = (float64(i) + .5) * invBarN
		} else if n > 1 {
			x = float64(i) * invSpan
		} else {
			x = .5
		}
		s.top[i] = ggui.Pt(x, base+v)
		if stacked {
			s.base[i] = ggui.Pt(x, base)
		}
	}
}

// valueDomain is the value range the plot spans, given the data's lo and hi:
// the domain set on the chart, the unit range of an expanded stack, or the
// data's range widened to round steps.
func (c *chartCore) valueDomain(lo, hi float64) (float64, float64) {
	switch {
	case c.domainSet:
		lo, hi = c.domainMin, c.domainMax
	case c.stack == StackExpanded:
		if hi > 0 {
			hi = 1
		}
		if lo < 0 {
			lo = -1
		}
	case hi > lo:
		// Four equal, round-number intervals match the reference axes.
		step := niceChartStep(hi/4 - lo/4)
		roundLo := math.Floor(lo/step) * step
		roundHi := math.Ceil(hi/step) * step
		if finite(roundLo) && finite(roundHi) && roundHi > roundLo {
			lo, hi = roundLo, roundHi
		}
	}
	if hi <= lo {
		hi = lo + 1
	}
	return lo, hi
}

// normalize maps every point's value onto 0..1 across lo..hi, halving both
// first where the span itself overflows.
func (g *chartGeometry) normalize() {
	span := g.hi - g.lo
	if math.IsInf(span, 0) {
		halfLo := g.lo / 2
		halfSpan := g.hi/2 - halfLo
		invHalfSpan := 1 / halfSpan
		useMul := finite(invHalfSpan) && invHalfSpan != 0
		var zeroY float64
		if useMul {
			zeroY = -halfLo * invHalfSpan
		} else {
			zeroY = -halfLo / halfSpan
		}
		for j := range g.series {
			s := &g.series[j]
			s.baseY = zeroY
			if useMul {
				for i := range s.top {
					s.top[i].Y = (s.top[i].Y/2 - halfLo) * invHalfSpan
				}
				for i := range s.base {
					s.base[i].Y = (s.base[i].Y/2 - halfLo) * invHalfSpan
				}
			} else {
				for i := range s.top {
					s.top[i].Y = (s.top[i].Y/2 - halfLo) / halfSpan
				}
				for i := range s.base {
					s.base[i].Y = (s.base[i].Y/2 - halfLo) / halfSpan
				}
			}
		}
		return
	}
	invSpan := 1 / span
	useMul := finite(invSpan) && invSpan != 0
	var zeroY float64
	if useMul {
		zeroY = -g.lo * invSpan
	} else {
		zeroY = -g.lo / span
	}
	for j := range g.series {
		s := &g.series[j]
		s.baseY = zeroY
		if useMul {
			for i := range s.top {
				s.top[i].Y = (s.top[i].Y - g.lo) * invSpan
			}
			for i := range s.base {
				s.base[i].Y = (s.base[i].Y - g.lo) * invSpan
			}
		} else {
			for i := range s.top {
				s.top[i].Y = (s.top[i].Y - g.lo) / span
			}
			for i := range s.base {
				s.base[i].Y = (s.base[i].Y - g.lo) / span
			}
		}
	}
}
func niceChartStep(v float64) float64 {
	if v <= 0 || math.IsNaN(v) || math.IsInf(v, 0) {
		return 1
	}
	p := math.Pow(10, math.Floor(math.Log10(v)))
	if p <= 0 || math.IsNaN(p) || math.IsInf(p, 0) {
		return v
	}
	f := v / p
	switch {
	case f <= 1:
		return p
	case f <= 2:
		return 2 * p
	case f <= 2.5:
		return 2.5 * p
	case f <= 5:
		return 5 * p
	default:
		if step := 10 * p; !math.IsInf(step, 0) {
			return step
		}
		return v
	}
}

// chartSamples keeps extrema in each pixel column, in source order, including
// gap boundaries. Large series are bounded by display resolution without losing
// isolated spikes. The original observations remain available to tooltips.
func chartSamples(points []ggui.Point, valid []bool, width int) []int {
	return chartSamplesInto(nil, points, valid, width)
}

func chartSamplesInto(dst []int, points []ggui.Point, valid []bool, width int) []int {
	n := len(points)
	if n <= width*4 {
		dst = resizeSlice(dst, n)
		for i := range dst {
			dst[i] = i
		}
		return dst
	}
	wantCap := width*4 + 2
	if cap(dst) < wantCap {
		dst = make([]int, 0, wantCap)
	} else {
		dst = dst[:0]
	}
	fw := float64(width)
	for start := 0; start < n; {
		end := start + 1
		bucket := int(points[start].X * fw)
		for end < n && int(points[end].X*fw) == bucket && valid[end] == valid[start] {
			end++
		}
		early, late := columnExtrema(points[start:end])
		last := -1
		for _, i := range [4]int{start, start + early, start + late, end - 1} {
			if i != last {
				dst = append(dst, i)
				last = i
			}
		}
		start = end
	}
	return dst
}

// columnExtrema returns the indices of the lowest and the highest of points,
// the earlier one first.
func columnExtrema(points []ggui.Point) (int, int) {
	low, high := 0, 0
	for i := 1; i < len(points); i++ {
		if points[i].Y < points[low].Y {
			low = i
		}
		if points[i].Y > points[high].Y {
			high = i
		}
	}
	return min(low, high), max(low, high)
}
func chartPosition(r ggui.Rect, p ggui.Point) ggui.Point {
	return ggui.Pt(r.Origin.X+p.X*r.Size.W, r.Origin.Y+(1-p.Y)*r.Size.H)
}
func polarPoint(center ggui.Point, radius, angle float64) ggui.Point {
	a := angle * math.Pi / 180
	return center.Add(ggui.Pt(radius*math.Cos(a), -radius*math.Sin(a)))
}

// circlePointsInto samples a full circle as a closed polyline into dst.
// The radial grid and the radar rings share it so both draw at one resolution.
func circlePointsInto(dst []ggui.Point, center ggui.Point, radius float64) []ggui.Point {
	const steps = 96
	points := resizeSlice(dst, steps+1)
	for i := range points {
		points[i] = polarPoint(center, radius, float64(i)*360/steps)
	}
	return points
}

// radarAngle is the angle of the i'th of n radar spokes: the first points
// straight up and the rest run clockwise. hitIndex inverts it.
func radarAngle(i, n int) float64 { return 90 - float64(i)*360/float64(n) }

// positiveTotal returns the cached sum of positive finite values of series j.
// Pie and radial share it with the hit test, so painting and hovering agree.
func (c *chartCore) positiveTotal(j int) float64 {
	return c.mat.positiveTotal(j)
}

// ensurePieCDF builds the prefix-sum CDF for series 0 once per data revision,
// reusing backing slices across revisions.
func (c *chartCore) ensurePieCDF() {
	if c.pieCDFRev == c.revision {
		return
	}
	c.pieCDFRev = c.revision
	c.pieCDFPrefix = c.pieCDFPrefix[:0]
	c.pieCDFIndex = c.pieCDFIndex[:0]
	m := c.mat
	if m == nil || m.n == 0 || m.nSeries == 0 {
		return
	}
	n := m.n
	values := m.values
	bits := m.validBits
	sum := 0.
	for i := range n {
		if bits[i>>6]&(1<<(uint(i)&63)) == 0 {
			continue
		}
		v := values[i]
		if v <= 0 {
			continue
		}
		sum += v
		c.pieCDFPrefix = append(c.pieCDFPrefix, sum)
		c.pieCDFIndex = append(c.pieCDFIndex, int32(i))
	}
}

// categoryFraction maps a category index to its 0..1 position across the plot.
// Bars sit at the center of their band; every other kind sits on the gridline.
// categoryIndex inverts it, so geometry, axis ticks and hit-testing cannot drift.
func (c *chartCore) categoryFraction(i int) float64 {
	n := c.dataLen()
	if c.kind == KindBar {
		return (float64(i) + .5) / float64(n)
	}
	if n > 1 {
		return float64(i) / float64(n-1)
	}
	return .5
}

func (c *chartCore) categoryIndex(f float64) int {
	n := c.dataLen()
	i := int(math.Round(f * float64(n-1)))
	if c.kind == KindBar {
		i = int(f * float64(n))
	}
	return min(n-1, max(0, i))
}

// polarFrame is the disc a polar chart paints in and hit-tests against: its
// center and outer radius, and the radius of the hole at its middle.
type polarFrame struct {
	center        ggui.Point
	radius, inner float64
}

func (c *chartCore) polarBounds() (ggui.Point, float64) {
	return c.plot.Center(), max(0, min(c.plot.Size.W, c.plot.Size.H)/2*c.outer)
}
func (c *chartCore) polarFrame() polarFrame {
	center, radius := c.polarBounds()
	return polarFrame{center: center, radius: radius, inner: radius * c.inner}
}
func (c *chartCore) hitIndex(p ggui.Point) int {
	if !c.plot.Contains(p) || c.dataLen() == 0 || len(c.config) == 0 {
		return -1
	}
	if c.kind.polar() {
		return c.polarHitIndex(p)
	}
	f := (p.X - c.plot.Origin.X) / c.plot.Size.W
	if c.horizontal {
		f = (p.Y - c.plot.Origin.Y) / c.plot.Size.H
	}
	return c.categoryIndex(f)
}

// polarHitIndex is the category under p on a polar chart: a radar's nearest
// spoke, or the slice or band p falls in, or -1 outside them.
func (c *chartCore) polarHitIndex(p ggui.Point) int {
	n := c.dataLen()
	frame := c.polarFrame()
	if frame.radius <= 0 {
		return -1
	}
	dx, dy := p.X-frame.center.X, frame.center.Y-p.Y
	distance := math.Hypot(dx, dy)
	if distance > frame.radius+10 {
		return -1
	}
	angle := math.Atan2(dy, dx) * 180 / math.Pi
	if c.kind == KindRadar {
		return int(math.Round(math.Mod(90-angle+360, 360)/360*float64(n))) % n
	}
	if distance < frame.inner {
		return -1
	}
	startDeg, endDeg := c.startAngle.Degrees(), c.endAngle.Degrees()
	sweep := endDeg - startDeg
	if sweep == 0 {
		return -1
	}
	offset := math.Mod((angle-startDeg)*math.Copysign(1, sweep), 360)
	if offset < 0 {
		offset += 360
	}
	if offset > math.Abs(sweep) {
		return -1
	}
	if c.kind == KindRadial {
		span := frame.radius - frame.inner
		if span <= 0 {
			return -1
		}
		return min(n-1, max(0, int((distance-frame.inner)/span*float64(n))))
	}
	return c.sliceAt(offset / math.Abs(sweep))
}

// sliceAt is the category whose slice of the first series covers the share f
// of the series' positive total, or -1. Runs in O(log N) with zero allocations
// using the precomputed prefix-sum CDF.
func (c *chartCore) sliceAt(f float64) int {
	total := c.positiveTotal(0)
	if total <= 0 {
		return -1
	}
	c.ensurePieCDF()
	prefix := c.pieCDFPrefix
	if len(prefix) == 0 {
		return -1
	}
	target := f * total
	k := sort.SearchFloat64s(prefix, target)
	for k < len(prefix) && !(target < prefix[k]) {
		k++
	}
	if k >= len(prefix) {
		return -1
	}
	return int(c.pieCDFIndex[k])
}

func mergeChartSamplesInto(out, a, b []int) []int {
	need := len(a) + len(b)
	if cap(out) < need {
		out = make([]int, 0, need)
	} else {
		out = out[:0]
	}
	i, j := 0, 0
	for i < len(a) || j < len(b) {
		v := 0
		if j == len(b) || (i < len(a) && a[i] < b[j]) {
			v = a[i]
			i++
		} else {
			v = b[j]
			j++
		}
		if len(out) == 0 || out[len(out)-1] != v {
			out = append(out, v)
		}
	}
	return out
}
