// Package layout computes constrained box layouts without widgets, rendering,
// signals, fonts or a frame loop. Callers supply child measurements and consume
// parent-relative rectangles. Geometry is expressed in logical pixels.
package layout

import (
	"math"
	"slices"
)

// Axis is the main axis of a flow.
type Axis uint8

const (
	Vertical Axis = iota
	Horizontal
)

// Main returns the extent of s along a.
func (a Axis) Main(s Size) float64 {
	if a == Horizontal {
		return s.W
	}
	return s.H
}

// Cross returns the extent of s across a.
func (a Axis) Cross(s Size) float64 {
	if a == Horizontal {
		return s.H
	}
	return s.W
}

// Size returns the Size with main along a and cross across it.
func (a Axis) Size(main, cross float64) Size {
	if a == Horizontal {
		return Size{W: main, H: cross}
	}
	return Size{W: cross, H: main}
}

// Point returns the Point at main along a and cross across it.
func (a Axis) Point(main, cross float64) Point {
	if a == Horizontal {
		return Point{X: main, Y: cross}
	}
	return Point{X: cross, Y: main}
}

// HugAxis returns the Axes bit corresponding to a's main axis.
func (a Axis) HugAxis() Axes {
	if a == Horizontal {
		return AxisX
	}
	return AxisY
}

// Constraints returns bounds given along and across a.
func (a Axis) Constraints(mainMin, mainMax, crossMin, crossMax float64) Constraints {
	if a == Horizontal {
		return Constraints{MinW: mainMin, MaxW: mainMax, MinH: crossMin, MaxH: crossMax}
	}
	return Constraints{MinH: mainMin, MaxH: mainMax, MinW: crossMin, MaxW: crossMax}
}

// TextDirection is a flow's reading direction. It mirrors horizontal positions.
type TextDirection uint8

const (
	LTR TextDirection = iota
	RTL
)

// String returns "ltr" or "rtl".
func (d TextDirection) String() string {
	if d == RTL {
		return "rtl"
	}
	return "ltr"
}

// Item describes a child's allocation in a flow. A positive Weight shares
// remaining bounded space; Loose permits the child to use less than its share.
// Weighted children reserve a slot and must not report Absent on a bounded axis.
// On an unbounded main axis, weighted children are measured like rigid children.
//
// A positive Shrink, on a child without a Weight, makes it one that gives
// way: it is measured at the size it asks for once the rigid children have
// theirs, whatever its place among them, and when the shrinking children
// together ask for more than is left, each gives up the excess in proportion
// to its Shrink times the size it asked for, as CSS flex-shrink does. On an
// unbounded main axis it is rigid.
//
// Stretch makes the child as big across the flow as the flow comes out,
// whatever the flow's Align, as CSS's align-self: stretch does. It is
// measured as any other child is first, but what it comes out across is
// left out of the flow's cross size and baseline, so it never makes the
// flow bigger across than the other children and the flow's constraints
// do. Then it is measured again tight across at the flow's size and tight
// along the main axis at the length it first came out, so the children
// after it keep their places. Under AlignStretch with a bounded cross axis
// the flow does not hug it is measured once, already tight across.
//
// Stretch is for a child whose length along the flow does not depend on
// its size across, such as a divider: the second measure keeps the first
// length whatever the child would make of its new size. And as only the
// other children size the flow across, a flow whose present children all
// stretch comes out at its cross minimum, unlike CSS, which still counts
// the content of a stretched child.
type Item struct {
	Weight  float64
	Loose   bool
	Shrink  float64
	Stretch bool
}

// Measurement is a child's response to constraints. Baseline is measured from
// its top. Absent removes its adjacent gap; a zero-sized present child keeps it.
// An absent child should return a zero Size and no baseline.
type Measurement struct {
	Size        Size
	Baseline    float64
	HasBaseline bool
	Absent      bool
}

// MeasureFunc measures child index under c. It must return a size satisfying c,
// except that absent children may return zero. Wrap, Stack, Box and Align
// measure each child once. Flow does too, except that:
//   - under AlignStretch with an unbounded or hugging cross axis it measures
//     a second time each present child smaller across than the biggest, and
//     each present Item with Stretch;
//   - under any other Align but AlignStretch it measures each present Item
//     with Stretch a second time;
//   - an Item with Shrink may be measured again, a bounded number of times,
//     while the flow works out what each gives up.
//
// Under AlignStretch with a bounded cross axis the flow does not hug, no
// child is measured a second time for stretching. Grid measures twice when
// its width is unbounded.
// Measurement may update caller-owned state, but must not mutate the active
// layout's inputs or reenter the same Scratch.
type MeasureFunc func(index int, c Constraints) Measurement

// Result describes the container and its children, in input order. Children
// contains parent-relative rectangles, including entries for absent children.
// Its slice is borrowed from Scratch until the next call using that Scratch.
// Copy the slice if it must outlive that call. Scalar fields remain valid.
// Baseline is the first present child baseline translated by its position.
type Result struct {
	Size        Size
	Baseline    float64
	HasBaseline bool
	Children    []Rect
}

// Scratch reuses working storage. Its zero value is ready to use. Use one per
// container for recursive layout; it is not safe for concurrent or reentrant use.
// Do not copy a Scratch after first use. Child counts must be nonnegative.
// It does not cache measurements or retain callbacks or caller objects.
type Scratch struct {
	measured     []Measurement
	rects        []Rect
	mainBounds   [][2]float64 // Flow: each child's main-axis min and max
	giving       []giving     // Flow: the children that give way, as shrink works them out
	activeShrink []int32      // Flow: compact list of still-unfixed shrinking child indices
}

// giving is a child that gives way in a Flow: what it asked for, and
// whether what it gets is settled, having given all it has or come back
// bigger than it was told to be.
type giving struct {
	asked float64
	fixed bool
}

func (s *Scratch) reset(n int) {
	// Every algorithm writes each measurement; rects are cleared because
	// some fill only part of one.
	s.measured = slices.Grow(s.measured[:0], n)[:n]
	s.rects = slices.Grow(s.rects[:0], n)[:n]
	clear(s.rects)
}

// result is the layout at size, its baseline the first present child's
// that has one, but for a child items marks Stretch.
func (s *Scratch) result(size Size, items []Item) Result {
	r := Result{Size: size, Children: s.rects}
	for i, m := range s.measured {
		if !m.Absent && m.HasBaseline && (items == nil || !items[i].Stretch) {
			b := m.Baseline
			if !isFinite(b) {
				b = sanitizeNonNegFinite(m.Size.H)
			}
			r.Baseline, r.HasBaseline = b+s.rects[i].Origin.Y, true
			break
		}
	}
	return r
}
func bounded(v, fallback float64) float64 {
	if math.IsInf(v, 1) {
		return fallback
	}
	return v
}
