package layout

import (
	"math"
)

// WrapStyle lays children left to right, starting another line at MaxW.
// Align places children vertically within a line; baseline and stretch are
// treated as start. Gap separates children, RunGap separates lines.
type WrapStyle struct {
	Gap, RunGap float64
	Align       CrossAlign
}

// Wrap measures count children once and packs them into lines.
func (s *Scratch) Wrap(c Constraints, style WrapStyle, count int, measure MeasureFunc) Result {
	s.reset(count)
	gap := sanitizeNonNegFinite(style.Gap)
	runGap := sanitizeNonNegFinite(style.RunGap)
	if count > 1 {
		if math.IsInf(gap*float64(count-1), 1) {
			gap = 0
		}
		if math.IsInf(runGap*float64(count-1), 1) {
			runGap = 0
		}
	}
	maxW := sanitizeMax(c.MaxW)
	loose := c.Loosen()
	for i := range count {
		m := measure(i, loose)
		m.Size = Size{W: sanitizeNonNegFinite(m.Size.W), H: sanitizeNonNegFinite(m.Size.H)}
		s.measured[i] = m
		s.rects[i].Size = m.Size
	}
	var x, y, lineH, width float64
	start := 0
	hasOnLine := false
	place := func(end int) {
		for i := start; i < end; i++ {
			s.rects[i].Origin.Y = y + (lineH-s.measured[i].Size.H)*style.Align.Fraction()
		}
	}
	for i, m := range s.measured {
		if m.Absent {
			s.rects[i].Origin.X = x
			continue
		}
		if hasOnLine && x+m.Size.W > maxW {
			place(i)
			width = max(width, x-gap)
			y += lineH + runGap
			x, lineH, start, hasOnLine = 0, 0, i, false
		}
		s.rects[i].Origin.X = x
		x += m.Size.W + gap
		lineH = max(lineH, m.Size.H)
		hasOnLine = true
	}
	place(count)
	if hasOnLine {
		width = max(width, x-gap)
		y += lineH
	}
	return s.result(c.Constrain(Size{W: width, H: y}), nil)
}

// GridStyle makes equal-width columns. Rows take their tallest child's height.
// Columns below one are treated as one. Grid reserves a cell even for an absent
// child. An unbounded width uses the widest child's natural width for each cell.
type GridStyle struct {
	Columns     int
	Gap, RowGap float64
}

// GridResult is a grid's Result and the width given to each of its cells.
type GridResult struct {
	Result
	CellWidth float64
}

// Grid measures count children into equal-width columns.
func (s *Scratch) Grid(c Constraints, style GridStyle, count int, measure MeasureFunc) GridResult {
	s.reset(count)
	cols := max(style.Columns, 1)
	gap := sanitizeNonNegFinite(style.Gap)
	rowGap := sanitizeNonNegFinite(style.RowGap)
	if cols > 1 && math.IsInf(gap*float64(cols-1), 1) {
		gap = 0
	}
	rows := (count + cols - 1) / cols
	if rows > 1 && math.IsInf(rowGap*float64(rows-1), 1) {
		rowGap = 0
	}
	maxW := sanitizeMax(c.MaxW)
	cellW := 0.0
	inf := math.Inf(1)
	if math.IsInf(maxW, 1) {
		for i := range count {
			m := measure(i, Constraints{MaxW: inf, MaxH: inf})
			cellW = max(cellW, sanitizeNonNegFinite(m.Size.W))
		}
	} else {
		cellW = max((maxW-gap*float64(cols-1))/float64(cols), 0)
	}
	cell := Constraints{MinW: cellW, MaxW: cellW, MaxH: inf}
	y := 0.0
	for row := 0; row*cols < count; row++ {
		rowH := 0.0
		for col := 0; col < cols && row*cols+col < count; col++ {
			i := row*cols + col
			m := measure(i, cell)
			m.Size = Size{W: sanitizeNonNegFinite(m.Size.W), H: sanitizeNonNegFinite(m.Size.H)}
			s.measured[i] = m
			s.rects[i] = Rect{Origin: Point{X: float64(col) * (cellW + gap), Y: y}, Size: m.Size}
			rowH = max(rowH, m.Size.H)
		}
		y += rowH
		if (row+1)*cols < count {
			y += rowGap
		}
	}
	usedCols := min(cols, count)
	width := float64(usedCols)*cellW + gap*float64(max(usedCols-1, 0))
	return GridResult{Result: s.result(c.Constrain(Size{W: width, H: y}), nil), CellWidth: cellW}
}

// Stack overlays children at the origin. Expand fills bounded axes; otherwise
// the container hugs its largest child. The input order is retained.
func (s *Scratch) Stack(c Constraints, expand bool, count int, measure MeasureFunc) Result {
	return s.StackWith(c, expand, nil, count, measure)
}

// StackWith overlays children at the origin like Stack, excluding positioned
// children (indices where positioned[i] is true) from the container's sizing
// pass unless every present child is positioned. Once the non-positioned
// children determine the stack's size, positioned children are measured
// tightly at that size.
func sanitizeMeasurement(m Measurement) Measurement {
	m.Size = Size{
		W: sanitizeNonNegFinite(m.Size.W),
		H: sanitizeNonNegFinite(m.Size.H),
	}
	if m.HasBaseline && (math.IsNaN(m.Baseline) || math.IsInf(m.Baseline, 0)) {
		m.Baseline = 0
		m.HasBaseline = false
	}
	return m
}

func sanitizeFinite(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return v
}

func (s *Scratch) StackWith(c Constraints, expand bool, positioned []bool, count int, measure MeasureFunc) Result {
	s.reset(count)
	isPos := func(i int) bool { return i < len(positioned) && positioned[i] }
	var size Size
	hasNonPos := false
	hasPos := false
	loose := c.Loosen()
	for i := range count {
		if isPos(i) {
			hasPos = true
			continue
		}
		m := sanitizeMeasurement(measure(i, loose))
		s.measured[i] = m
		s.rects[i].Size = m.Size
		if !m.Absent {
			hasNonPos = true
		}
		size.W = max(size.W, m.Size.W)
		size.H = max(size.H, m.Size.H)
	}
	if !hasNonPos {
		if hasPos {
			for i := range count {
				if !isPos(i) {
					continue
				}
				m := sanitizeMeasurement(measure(i, loose))
				s.measured[i] = m
				s.rects[i].Size = m.Size
				size.W = max(size.W, m.Size.W)
				size.H = max(size.H, m.Size.H)
			}
		}
		if expand {
			size = Size{W: bounded(c.MaxW, size.W), H: bounded(c.MaxH, size.H)}
		}
		return s.result(c.Constrain(size), nil)
	}
	if expand {
		size = Size{W: bounded(c.MaxW, size.W), H: bounded(c.MaxH, size.H)}
	}
	stackSize := c.Constrain(size)
	if hasPos {
		tight := Tight(stackSize)
		for i := range count {
			if !isPos(i) {
				continue
			}
			m := sanitizeMeasurement(measure(i, tight))
			s.measured[i] = m
			s.rects[i].Size = m.Size
		}
	}
	return s.result(stackSize, nil)
}

// SingleResult describes a container with at most one child. It owns all its
// data and needs no Scratch or heap-backed result slice.
type SingleResult struct {
	Size        Size
	Child       Rect
	HasChild    bool
	Baseline    float64
	HasBaseline bool
}

func singleResult(size Size, child Rect, m Measurement) SingleResult {
	hasBase := m.HasBaseline && !m.Absent && !math.IsNaN(m.Baseline) && !math.IsInf(m.Baseline, 0)
	base := 0.0
	if hasBase {
		base = sanitizeFinite(m.Baseline + child.Origin.Y)
	}
	return SingleResult{Size: size, Child: child, HasChild: true,
		Baseline: base, HasBaseline: hasBase}
}

// AlignStyle configures AlignWith's axis sizing and child placement.
type AlignStyle struct {
	X, Y                      float64
	ShrinkWidth, ShrinkHeight bool
}

// Align fills bounded axes and positions one child by fractions of free space:
// (0,0) is top-left, (.5,.5) center, (1,1) bottom-right. x and y are physical
// fractions independent of reading direction. Unbounded axes hug the child.
func Align(c Constraints, x, y float64, measure MeasureFunc) SingleResult {
	return AlignWith(c, AlignStyle{X: x, Y: y}, measure)
}

// AlignWith positions one child like Align, respecting c.Hug and any explicit
// ShrinkWidth or ShrinkHeight axes unless parent minimums demand more.
func AlignWith(c Constraints, style AlignStyle, measure MeasureFunc) SingleResult {
	eff := c
	if style.ShrinkWidth {
		eff = eff.Hugging(AxisX)
	}
	if style.ShrinkHeight {
		eff = eff.Hugging(AxisY)
	}
	m := sanitizeMeasurement(measure(0, eff.Loosen()))
	size := eff.Expand(m.Size)
	ax, ay := sanitizeFinite(style.X), sanitizeFinite(style.Y)
	child := Rect{
		Origin: Point{
			X: sanitizeFinite((size.W - m.Size.W) * ax),
			Y: sanitizeFinite((size.H - m.Size.H) * ay),
		},
		Size: m.Size,
	}
	return singleResult(size, child, m)
}

// EdgeInsets is padding on the four sides of a box.
type EdgeInsets struct{ Top, Right, Bottom, Left float64 }

// Horizontal returns the left and right padding together.
func (e EdgeInsets) Horizontal() float64 { return e.Left + e.Right }

// Vertical returns the top and bottom padding together.
func (e EdgeInsets) Vertical() float64 { return e.Top + e.Bottom }

func (e EdgeInsets) sanitize() EdgeInsets {
	return EdgeInsets{
		Top:    sanitizeNonNegFinite(e.Top),
		Right:  sanitizeNonNegFinite(e.Right),
		Bottom: sanitizeNonNegFinite(e.Bottom),
		Left:   sanitizeNonNegFinite(e.Left),
	}
}

func shrinkBound(bound, inset float64) float64 {
	if math.IsInf(bound, 1) {
		return bound
	}
	return max(bound-inset, 0)
}

// Shrink removes padding from the constraint bounds, flooring at zero and
// preserving Hug intent.
func (e EdgeInsets) Shrink(c Constraints) Constraints {
	e = e.sanitize()
	h := e.Left + e.Right
	v := e.Top + e.Bottom
	return Constraints{
		MinW: shrinkBound(sanitizeNonNegFinite(c.MinW), h),
		MinH: shrinkBound(sanitizeNonNegFinite(c.MinH), v),
		MaxW: shrinkBound(sanitizeMax(c.MaxW), h),
		MaxH: shrinkBound(sanitizeMax(c.MaxH), v),
		Hug:  c.Hug,
	}
}

// Inflate grows size by the padding.
func (e EdgeInsets) Inflate(size Size) Size {
	e = e.sanitize()
	return Size{
		W: sanitizeNonNegFinite(size.W) + e.Left + e.Right,
		H: sanitizeNonNegFinite(size.H) + e.Top + e.Bottom,
	}
}

// BoxStyle sets padding and optional fixed dimensions or maximums, including
// padding. Zero dimensions/caps are unset. Parent minimums take precedence.
type BoxStyle struct {
	Padding                            EdgeInsets
	Width, Height, MaxWidth, MaxHeight float64
}

// Box measures one child, or no child when measure is nil. Its rectangle starts
// inside the padding. Decoration and clipping are the caller's responsibility.
func Box(c Constraints, style BoxStyle, measure MeasureFunc) SingleResult {
	pad := style.Padding.sanitize()
	maxW := sanitizeNonNegFinite(style.MaxWidth)
	maxH := sanitizeNonNegFinite(style.MaxHeight)
	width := capped(sanitizeNonNegFinite(style.Width), maxW)
	height := capped(sanitizeNonNegFinite(style.Height), maxH)
	inner := pad.Shrink(c).Loosen()
	if maxW > 0 {
		inner.MaxW = min(inner.MaxW, max(maxW-pad.Horizontal(), 0))
	}
	if maxH > 0 {
		inner.MaxH = min(inner.MaxH, max(maxH-pad.Vertical(), 0))
	}
	if width > 0 {
		w := max(clamp(width, c.MinW, c.MaxW)-pad.Horizontal(), 0)
		inner.MinW, inner.MaxW = w, w
		inner = inner.Expanding(AxisX)
	} else if c.MinW > 0 && c.MinW == c.MaxW {
		inner = inner.Expanding(AxisX)
	}
	if height > 0 {
		h := max(clamp(height, c.MinH, c.MaxH)-pad.Vertical(), 0)
		inner.MinH, inner.MaxH = h, h
		inner = inner.Expanding(AxisY)
	} else if c.MinH > 0 && c.MinH == c.MaxH {
		inner = inner.Expanding(AxisY)
	}
	var m Measurement
	if measure != nil {
		m = measure(0, inner)
	}
	want := pad.Inflate(m.Size)
	if width > 0 {
		want.W = width
	} else if maxW > 0 {
		want.W = min(want.W, maxW)
	}
	if height > 0 {
		want.H = height
	} else if maxH > 0 {
		want.H = min(want.H, maxH)
	}
	size := c.Constrain(want)
	if measure == nil {
		return SingleResult{Size: size}
	}
	return singleResult(size, Rect{Origin: Point{X: pad.Left, Y: pad.Top}, Size: m.Size}, m)
}
func capped(v, limit float64) float64 {
	if v > 0 && limit > 0 {
		return min(v, limit)
	}
	return v
}
