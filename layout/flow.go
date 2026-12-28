package layout

import (
	"math"
	"slices"
)

// Justify distributes slack along the main axis. Values other than JustifyStart
// make a flow fill its bounded main axis.
type Justify int

const (
	JustifyStart Justify = iota
	JustifyCenter
	JustifyEnd
	SpaceBetween
	SpaceAround
	SpaceEvenly
)

// CrossAlign positions children across the main axis.
type CrossAlign int

const (
	AlignStart CrossAlign = iota
	AlignCenter
	AlignEnd
	// AlignStretch gives every child the flow's cross size. When that is
	// bounded each child is measured at it; when it is not, the flow is as
	// big as its biggest child and the smaller ones are measured again at
	// that size, as CSS stretches the items of a flex line with an auto
	// cross size.
	AlignStretch
	AlignBaseline // horizontal flows only; vertical flows treat it as AlignStart
)

// FlowStyle configures a Row or Column. Gaps are resolved pixel values.
// The zero value is a vertical, start-aligned flow that hugs its children.
type FlowStyle struct {
	Axis      Axis
	Gap       float64
	Justify   Justify
	Align     CrossAlign
	Direction TextDirection
}

func (f FlowStyle) main(s Size) float64  { return f.Axis.Main(s) }
func (f FlowStyle) cross(s Size) float64 { return f.Axis.Cross(s) }
func (f FlowStyle) size(main, cross float64) Size {
	return f.Axis.Size(main, cross)
}
func (f FlowStyle) constraints(mainMin, mainMax, crossMin, crossMax float64) Constraints {
	return f.Axis.Constraints(mainMin, mainMax, crossMin, crossMax)
}
func (f FlowStyle) stretched(crossMax, fallback float64) float64 {
	return f.Align.Stretched(crossMax, fallback)
}

// Fraction is where a child sits in the free cross space: 0 at the start,
// .5 centered, 1 at the end. Stretch and baseline report 0.
func (a CrossAlign) Fraction() float64 {
	switch a {
	case AlignCenter:
		return .5
	case AlignEnd:
		return 1
	}
	return 0
}

// Stretched returns a bounded crossMax under AlignStretch, else natural: the
// cross size a stretched flow, or each of its children, takes.
func (a CrossAlign) Stretched(crossMax, natural float64) float64 {
	if a == AlignStretch {
		return bounded(crossMax, natural)
	}
	return natural
}

// baselineOrBottom is where m sits on a shared baseline: its own, or its
// bottom edge when it has none.
func baselineOrBottom(m Measurement) float64 {
	if m.HasBaseline && isFinite(m.Baseline) {
		return m.Baseline
	}
	return sanitizeNonNegFinite(m.Size.H)
}

// Flow measures rigid children in input order against remaining space, then
// weighted children against their shares. It preserves input order in Result.
// Children with Item.Shrink come between the two: measured at what they ask
// for of the space the rigid ones left, and again smaller when together they
// ask for more than that.
// Under AlignStretch with an unbounded or hugging cross axis, it then measures
// each present child smaller across than the biggest once more, tight across
// at that size and with the main-axis bounds it was first given.
// A child with Item.Stretch is measured like the others first, but is left
// out of how big across the flow is. Unless the flow is AlignStretch with a
// bounded cross axis it does not hug, which gives it the flow's size the
// first time, it is then measured once more: tight across at the flow's
// size and tight along the main axis at the length it first came out.
func (s *Scratch) Flow(c Constraints, f FlowStyle, items []Item, measure MeasureFunc) Result {
	f.Gap = sanitizeNonNegFinite(f.Gap)
	n := len(items)
	if n > 1 && math.IsInf(f.Gap*float64(n-1), 1) {
		f.Gap = 0
	}
	s.reset(n)
	s.mainBounds = slices.Grow(s.mainBounds[:0], n)[:n]
	mainHug := (c.Hug & f.Axis.HugAxis()) != AxisNone
	crossHugAxis := c.Hug &^ f.Axis.HugAxis()
	crossHug := crossHugAxis != AxisNone
	b := flowBounds{
		mainMax:  sanitizeMax(f.main(c.Max())),
		crossMax: sanitizeMax(f.cross(c.Max())),
		crossHug: crossHugAxis,
		mainHug:  mainHug,
	}
	if f.Align == AlignStretch && !math.IsInf(b.crossMax, 1) && !crossHug {
		b.crossMin = b.crossMax
		b.crossHug = AxisNone
	}
	space := s.measureRigid(f, items, measure, b)
	if space.totalFlex > 0 {
		s.measureFlexible(f, items, measure, space, b)
	}
	switch {
	case f.Align == AlignStretch && (math.IsInf(b.crossMax, 1) || crossHug):
		s.stretchUnbounded(f, items, space, b, f.cross(Size{W: c.MinW, H: c.MinH}), measure)
	case f.Align != AlignStretch && space.hasStretch:
		s.stretchItems(f, c, items, b, measure)
	}
	return s.place(f, c, items, b, space)
}

// stretchItems measures each present child with Item.Stretch again, as
// measureAcross does, at the cross size the flow takes. Under AlignStretch
// the flow stretches every child instead.
func (s *Scratch) stretchItems(f FlowStyle, c Constraints, items []Item, b flowBounds, measure MeasureFunc) {
	total, _ := s.crossExtent(f, items, b)
	cross := sanitizeNonNegFinite(f.cross(c.Constrain(f.size(0, total))))
	for i, item := range items {
		if item.Stretch && !s.measured[i].Absent {
			s.measureAcross(f, i, cross, measure)
		}
	}
}

// measureAcross measures child i again tight across at cross, and tight
// along the main axis at the length it came out, so that the children
// after it keep their places whatever its new cross size does to it.
func (s *Scratch) measureAcross(f FlowStyle, i int, cross float64, measure MeasureFunc) {
	main := sanitizeNonNegFinite(f.main(s.measured[i].Size))
	s.mainBounds[i] = [2]float64{main, main}
	s.measured[i] = measure(i, f.constraints(main, main, cross, cross))
}

// crossExtent is how big across the flow is for its measured children,
// before its constraints have a say, and under AlignBaseline how far the
// shared baseline is below its top.
func (s *Scratch) crossExtent(f FlowStyle, items []Item, b flowBounds) (total, above float64) {
	var crossUsed float64
	if f.Axis == Horizontal && f.Align == AlignBaseline {
		var below float64
		above, below = s.baselineExtents(items)
		crossUsed = above + below
	} else {
		for i, m := range s.measured {
			if !items[i].Stretch {
				crossUsed = max(crossUsed, sanitizeNonNegFinite(f.cross(m.Size)))
			}
		}
	}
	if b.crossHug == AxisNone {
		return f.stretched(b.crossMax, crossUsed), above
	}
	return crossUsed, above
}

func sanitizeNonNegFinite(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return 0
	}
	return v
}

func sanitizeMax(v float64) float64 {
	if math.IsNaN(v) || v < 0 {
		return 0
	}
	return v
}

// flowBounds are the main- and cross-axis limits Flow measures
// against.
type flowBounds struct {
	mainMax, crossMin, crossMax float64
	crossHug                    Axes
	mainHug                     bool
}

// flowSpace is what measuring the rigid children left for placing: the
// free main-axis space the flexible children share, and the gaps and
// count the absent ones left.
type flowSpace struct {
	free, totalFlex float64
	gaps            float64
	present         int
	flexible        bool
	hasStretch      bool
}

func remSpace(budget, used float64) float64 {
	if math.IsInf(budget, 1) {
		return budget
	}
	if math.IsNaN(used) || math.IsInf(used, 1) {
		return 0
	}
	return max(budget-used, 0)
}

// measureRigid measures each rigid child against the remaining main
// space, in input order, and returns the space the flexible children
// share.
func (s *Scratch) measureRigid(f FlowStyle, items []Item, measure MeasureFunc, b flowBounds) flowSpace {
	space := flowSpace{gaps: f.Gap * float64(max(len(items)-1, 0)), present: len(items), flexible: !math.IsInf(b.mainMax, 1)}
	childrenUsed := 0.0
	// settle takes child i's measurement out of what is left, and its gap
	// with it when it is absent.
	settle := func(i int, m Measurement) {
		s.measured[i] = m
		childrenUsed += sanitizeNonNegFinite(f.main(m.Size))
		if m.Absent {
			space.present--
			space.gaps = f.Gap * float64(max(space.present-1, 0))
		}
	}
	shrinking := false
	for i, item := range items {
		if item.Stretch {
			space.hasStretch = true
		}
		switch {
		case item.weight() > 0 && space.flexible:
			space.totalFlex += item.weight()
		case item.shrinks() && space.flexible:
			shrinking = true
		default:
			s.mainBounds[i] = [2]float64{0, remSpace(b.mainMax, childrenUsed+space.gaps)}
			settle(i, measure(i, f.constraints(0, s.mainBounds[i][1], b.crossMin, b.crossMax).Hugging(f.Axis.HugAxis()|b.crossHug)))
		}
	}
	if shrinking {
		// Each is offered all that the rigid children left, not what the
		// shrinking ones before it left: what it asks for is what the
		// excess is shared by.
		rigidChildren := childrenUsed
		for i, item := range items {
			if item.shrinks() {
				left := remSpace(b.mainMax, rigidChildren+space.gaps)
				s.mainBounds[i] = [2]float64{0, left}
				settle(i, measure(i, f.constraints(0, left, b.crossMin, b.crossMax).Hugging(f.Axis.HugAxis()|b.crossHug)))
			}
		}
		// One measured before an absent one after it was offered less by
		// that one's gap: it is asked again when the offer held it back.
		if left := remSpace(b.mainMax, rigidChildren+space.gaps); left > 0 {
			for i, item := range items {
				at := sanitizeNonNegFinite(f.main(s.measured[i].Size))
				if item.shrinks() && !s.measured[i].Absent && s.mainBounds[i][1] < left && at >= s.mainBounds[i][1] {
					s.mainBounds[i] = [2]float64{0, left}
					s.measured[i] = measure(i, f.constraints(0, left, b.crossMin, b.crossMax).Hugging(f.Axis.HugAxis()|b.crossHug))
					childrenUsed += sanitizeNonNegFinite(f.main(s.measured[i].Size)) - at
				}
			}
		}
		used := childrenUsed + space.gaps
		used -= s.shrink(f, items, measure, b, used-b.mainMax)
		space.free = remSpace(b.mainMax, used)
		return space
	}
	space.free = remSpace(b.mainMax, childrenUsed+space.gaps)
	return space
}

func (item Item) weight() float64 {
	return sanitizeNonNegFinite(item.Weight)
}

func (item Item) shrinkFactor() float64 {
	return sanitizeNonNegFinite(item.Shrink)
}

// shrinks reports whether the child gives way on a bounded main axis.
func (item Item) shrinks() bool {
	return item.weight() == 0 && item.shrinkFactor() > 0
}

// shrink measures the children that give way again when the flow's
// children ask for excess more than it has: each at the size it asked for
// less its part of the excess, which is in proportion to that size times
// its Shrink. A child whose part is more than it has gives all it has, and
// one that comes back bigger than it was told to be, having a least size
// of its own, gives what it can: the others share what either could not
// give, as CSS flex-shrink has it. It returns how much they gave up.
func (s *Scratch) shrink(f FlowStyle, items []Item, measure MeasureFunc, b flowBounds, excess float64) float64 {
	if math.IsNaN(excess) || excess <= 0 {
		return 0
	}
	// A child's size is taken as told when it is within this of it.
	const slack = 1e-3
	s.giving = slices.Grow(s.giving[:0], len(items))[:len(items)]
	active := s.activeShrink[:0]
	for i, item := range items {
		asked := sanitizeNonNegFinite(f.main(s.measured[i].Size))
		fixed := !item.shrinks() || s.measured[i].Absent || asked <= 0
		s.giving[i] = giving{asked: asked, fixed: fixed}
		if !fixed {
			active = append(active, int32(i))
		}
	}
	defer func() { s.activeShrink = active[:0] }()
	if len(active) == 0 {
		return 0
	}
	at := func(i int, target float64) float64 {
		s.mainBounds[i] = [2]float64{0, target}
		s.measured[i] = measure(i, f.constraints(0, target, b.crossMin, b.crossMax).Hugging(f.Axis.HugAxis()|b.crossHug))
		return sanitizeNonNegFinite(f.main(s.measured[i].Size))
	}
	gave := 0.0
	// Each round settles at least one active child or is the last.
	for len(active) > 0 {
		left := excess - gave
		if left <= 0 {
			break
		}
		// Those whose part is all they have give it, and the rest share
		// what is left again.
		scaled := 0.0
		for len(active) > 0 {
			scaled = 0
			for _, idx := range active {
				scaled += s.giving[idx].asked * items[idx].shrinkFactor()
			}
			if scaled <= 0 || math.IsInf(scaled, 1) {
				break
			}
			spent := 0.0
			fixedAny := false
			w := 0
			for _, idx := range active {
				i := int(idx)
				g := &s.giving[i]
				if left*items[i].shrinkFactor()/scaled >= 1 {
					g.fixed = true
					fixedAny = true
					spent += g.asked - at(i, 0)
					continue
				}
				active[w] = idx
				w++
			}
			active = active[:w]
			if !fixedAny {
				break
			}
			gave += spent
			left -= spent
			if left <= 0 {
				break
			}
		}
		if scaled <= 0 || math.IsInf(scaled, 1) || left <= 0 || len(active) == 0 {
			break
		}
		round, held := 0.0, false
		w := 0
		for _, idx := range active {
			i := int(idx)
			g := &s.giving[i]
			target := sanitizeNonNegFinite(g.asked - left*(g.asked*items[i].shrinkFactor()/scaled))
			got := at(i, target)
			if got > target+slack {
				// It has a least size: what it gave is all it gives.
				g.fixed, held = true, true
				gave += g.asked - got
				continue
			}
			round += g.asked - got
			active[w] = idx
			w++
		}
		active = active[:w]
		if !held {
			gave += round
			break
		}
	}
	return gave
}

// measureFlexible measures each weighted child against its share of the
// free space. When the main axis is hugging, weighted children are measured
// loosely against the remaining main space rather than expanded to fill it.
func (s *Scratch) measureFlexible(f FlowStyle, items []Item, measure MeasureFunc, space flowSpace, b flowBounds) {
	rem := space.free
	for i, item := range items {
		w := item.weight()
		if w > 0 && space.flexible {
			if b.mainHug {
				childC := f.constraints(0, rem, b.crossMin, b.crossMax).Hugging(f.Axis.HugAxis() | b.crossHug)
				s.mainBounds[i] = [2]float64{0, rem}
				m := measure(i, childC)
				s.measured[i] = m
				rem = max(rem-sanitizeNonNegFinite(f.main(m.Size)), 0)
				continue
			}
			var extent float64
			if space.totalFlex > 0 && !math.IsInf(space.totalFlex, 1) {
				extent = sanitizeNonNegFinite(space.free * (w / space.totalFlex))
			}
			minimum := extent
			if item.Loose {
				minimum = 0
			}
			childC := f.constraints(minimum, extent, b.crossMin, b.crossMax).Hugging(b.crossHug)
			if item.Loose {
				childC = childC.Hugging(f.Axis.HugAxis())
			} else {
				childC = childC.Expanding(f.Axis.HugAxis())
			}
			s.mainBounds[i] = [2]float64{minimum, extent}
			s.measured[i] = measure(i, childC)
		}
	}
}

// place positions the measured children and returns the result.
func (s *Scratch) place(f FlowStyle, c Constraints, items []Item, b flowBounds, space flowSpace) Result {
	content, crossUsed := s.extent(f, items, space.gaps)
	baseline := f.Axis == Horizontal && f.Align == AlignBaseline
	var above float64
	if baseline {
		var below float64
		above, below = s.baselineExtents(items)
		crossUsed = above + below
	}
	crossTotal := crossUsed
	if b.crossHug == AxisNone {
		crossTotal = f.stretched(b.crossMax, crossUsed)
	}
	mainTotal := content
	if !b.mainHug && (space.totalFlex > 0 || f.Justify != JustifyStart) {
		mainTotal = bounded(b.mainMax, content)
	}
	size := c.Constrain(f.size(mainTotal, crossTotal))
	lead, between := s.leading(f, size, content, space)
	pos := lead
	for i, m := range s.measured {
		mSize := Size{W: sanitizeNonNegFinite(m.Size.W), H: sanitizeNonNegFinite(m.Size.H)}
		crossOff := (f.cross(size) - f.cross(mSize)) * f.Align.Fraction()
		if baseline && !items[i].Stretch {
			crossOff = above - baselineOrBottom(m)
			if !isFinite(crossOff) {
				crossOff = 0
			}
		}
		off := f.Axis.Point(pos, crossOff)
		if f.Direction == RTL {
			rtlX := size.W - off.X - mSize.W
			if math.IsInf(rtlX, 0) || math.IsNaN(rtlX) {
				rtlX = 0
			}
			off.X = rtlX
		}
		s.rects[i] = Rect{Origin: off, Size: mSize}
		if !m.Absent {
			if next := pos + f.main(mSize) + between; !math.IsInf(next, 0) && !math.IsNaN(next) {
				pos = next
			}
		}
	}
	// A stretched child takes no part in the flow's baseline, as it takes
	// none in where its children share one.
	return s.result(size, items)
}

// extent returns the content's main-axis length, gaps included, and the
// cross-axis size the children need: one with Item.Stretch takes what the
// others make the flow, so it needs none.
func (s *Scratch) extent(f FlowStyle, items []Item, gaps float64) (content, crossUsed float64) {
	content = sanitizeNonNegFinite(gaps)
	for i, m := range s.measured {
		content += sanitizeNonNegFinite(f.main(m.Size))
		if !items[i].Stretch {
			crossUsed = max(crossUsed, sanitizeNonNegFinite(f.cross(m.Size)))
		}
	}
	return content, crossUsed
}

// baselineExtents returns how far the shared baseline sits above the
// tops and below the bottoms of the children that do not stretch.
func (s *Scratch) baselineExtents(items []Item) (above, below float64) {
	for i, m := range s.measured {
		if !m.Absent && !items[i].Stretch {
			b := baselineOrBottom(m)
			h := sanitizeNonNegFinite(m.Size.H)
			above = max(above, b)
			if d := h - b; isFinite(d) {
				below = max(below, d)
			}
		}
	}
	return above, below
}

// leading returns where the first child starts and the gap between
// children, for the justification.
func (s *Scratch) leading(f FlowStyle, size Size, content float64, space flowSpace) (lead, between float64) {
	between = f.Gap
	if slack := max(f.main(size)-content, 0); space.present > 0 {
		switch f.Justify {
		case JustifyCenter:
			lead = slack / 2
		case JustifyEnd:
			lead = slack
		case SpaceBetween:
			if space.present > 1 {
				between += slack / float64(space.present-1)
			}
		case SpaceAround:
			lead = slack / float64(space.present) / 2
			between += slack / float64(space.present)
		case SpaceEvenly:
			lead = slack / float64(space.present+1)
			between += slack / float64(space.present+1)
		}
	}
	return lead, between
}

// stretchUnbounded measures again, tight across at the biggest present
// child's cross size (or floor, when that is bigger), every present child
// that came out smaller, keeping the main-axis bounds it was measured with.
// A child with Item.Stretch takes no part in that size, and is measured
// again at it whatever it came out, as measureAcross has it.
func (s *Scratch) stretchUnbounded(f FlowStyle, items []Item, space flowSpace, b flowBounds, floor float64, measure MeasureFunc) {
	minCross := sanitizeNonNegFinite(floor)
	cross := minCross
	for i, m := range s.measured {
		if !m.Absent && !items[i].Stretch {
			cross = max(cross, sanitizeNonNegFinite(f.cross(m.Size)))
		}
	}
	if !math.IsInf(b.crossMax, 1) && cross > b.crossMax && minCross <= b.crossMax {
		cross = b.crossMax
	}
	for i, m := range s.measured {
		if m.Absent {
			continue
		}
		if items[i].Stretch {
			s.measureAcross(f, i, cross, measure)
			continue
		}
		if sanitizeNonNegFinite(f.cross(m.Size)) >= cross {
			continue
		}
		mb := s.mainBounds[i]
		childC := f.constraints(mb[0], mb[1], cross, cross)
		isTightFlex := items[i].weight() > 0 && space.flexible && !b.mainHug && !items[i].Loose
		if !isTightFlex {
			childC = childC.Hugging(f.Axis.HugAxis())
		}
		s.measured[i] = measure(i, childC)
	}
}
