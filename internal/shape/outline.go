// Package shape holds pure 2D shape and region helpers built on layout's
// primitives: path outlines of lines and Bézier curves (point containment
// and bounds) and repaint-region merging for partial-frame rendering.
package shape

import (
	"slices"

	"github.com/ironpark/ggui/layout"
)

type (
	// Point is layout's Point, which ggui's is.
	Point = layout.Point
	// Size is layout's Size, which ggui's is.
	Size = layout.Size
	// Rect is layout's Rect, which ggui's is.
	Rect = layout.Rect
)

// Outline is a path as its points: subpaths of lines and quadratic and
// cubic Bézier curves, as a vector renderer is given them. It answers what
// a renderer does not say: whether a point is inside and what it covers.
// The zero value is empty.
type Outline struct {
	ops []outlineOp

	// flat is the outline flattened into polygons, until it changes.
	flat        [][]Point
	bounds      Rect
	stale       bool
	boundsStale bool
}

// outlineOp is one step of an Outline as it was given.
type outlineOp struct {
	kind opKind
	pts  [3]Point
}

type opKind uint8

const (
	opMove opKind = iota
	opLine
	opQuad
	opCubic
	opClose
)

func (o *Outline) add(kind opKind, pts ...Point) {
	op := outlineOp{kind: kind}
	copy(op.pts[:], pts)
	o.ops = append(o.ops, op)
	o.stale = true
	o.boundsStale = true
}

// MoveTo starts a subpath at p.
func (o *Outline) MoveTo(p Point) { o.add(opMove, p) }

// LineTo adds a line to p.
func (o *Outline) LineTo(p Point) { o.add(opLine, p) }

// QuadTo adds a quadratic Bézier curve through control point c to p.
func (o *Outline) QuadTo(c, p Point) { o.add(opQuad, c, p) }

// CubicTo adds a cubic Bézier curve through control points c1 and c2 to p.
func (o *Outline) CubicTo(c1, c2, p Point) { o.add(opCubic, c1, c2, p) }

// Close closes the subpath, back to where it started.
func (o *Outline) Close() { o.add(opClose) }

// Reset empties the outline, keeping its storage.
func (o *Outline) Reset() {
	o.ops = o.ops[:0]
	o.stale = true
	o.boundsStale = true
}

// Empty reports whether the outline has no operations.
func (o *Outline) Empty() bool { return len(o.ops) == 0 }

// CurveSteps is how many lines a curve is flattened into.
const CurveSteps = 16

var (
	cubicBernstein [CurveSteps][4]float64
	quadBernstein  [CurveSteps][3]float64
)

func init() {
	for i := range CurveSteps {
		t := float64(i+1) / CurveSteps
		u := 1 - t
		cubicBernstein[i] = [4]float64{u * u * u, 3 * u * u * t, 3 * u * t * t, t * t * t}
		quadBernstein[i] = [3]float64{u * u, 2 * u * t, t * t}
	}
}

// Polygons returns the outline flattened into closed polygons, rebuilt only
// after a change. A rebuild makes new slices, so ones handed out before stay
// as they were: a hit region tests against the outline it was painted with.
func (o *Outline) Polygons() [][]Point {
	if !o.stale && o.flat != nil {
		return o.flat
	}
	// Pre-count subpaths and total vertices so all polygons share one backing
	// []Point slice.
	nPolys, totalPts, curLen := 0, 0, 0
	for _, op := range o.ops {
		switch op.kind {
		case opMove:
			if curLen > 1 {
				nPolys++
				totalPts += curLen
			}
			curLen = 1
		case opLine:
			if curLen == 0 {
				curLen = 1
			}
			curLen++
		case opQuad, opCubic:
			if curLen == 0 {
				curLen = 1
			}
			curLen += CurveSteps
		case opClose:
			if curLen > 1 {
				nPolys++
				totalPts += curLen
			}
			curLen = 0
		}
	}
	if curLen > 1 {
		nPolys++
		totalPts += curLen
	}
	if nPolys == 0 {
		o.flat = [][]Point{}
		o.bounds = Rect{}
		o.stale = false
		o.boundsStale = false
		return o.flat
	}
	pts := make([]Point, 0, totalPts)
	out := make([][]Point, 0, nPolys)
	var start, at Point
	polyStart := -1
	var minX, minY, maxX, maxY float64
	hasPt := false
	addPt := func(p Point) {
		pts = append(pts, p)
	}
	flush := func() {
		if polyStart >= 0 && len(pts)-polyStart > 1 {
			poly := pts[polyStart:len(pts):len(pts)]
			for _, q := range poly {
				if !hasPt {
					minX, maxX, minY, maxY = q.X, q.X, q.Y, q.Y
					hasPt = true
				} else {
					minX = min(minX, q.X)
					maxX = max(maxX, q.X)
					minY = min(minY, q.Y)
					maxY = max(maxY, q.Y)
				}
			}
			out = append(out, poly)
		} else if polyStart >= 0 {
			pts = pts[:polyStart]
		}
		polyStart = -1
	}
	begin := func() {
		if polyStart < 0 {
			polyStart = len(pts)
			addPt(at)
		}
	}
	for _, op := range o.ops {
		switch op.kind {
		case opMove:
			flush()
			start, at = op.pts[0], op.pts[0]
			polyStart = len(pts)
			addPt(at)
		case opLine:
			begin()
			at = op.pts[0]
			addPt(at)
		case opQuad:
			begin()
			p0, c, end := at, op.pts[0], op.pts[1]
			base := len(pts)
			pts = slices.Grow(pts, CurveSteps)[:base+CurveSteps]
			dst := pts[base : base+CurveSteps]
			for i := range CurveSteps {
				w := &quadBernstein[i]
				dst[i] = Point{
					X: w[0]*p0.X + w[1]*c.X + w[2]*end.X,
					Y: w[0]*p0.Y + w[1]*c.Y + w[2]*end.Y,
				}
			}
			at = end
		case opCubic:
			begin()
			p0, c1, c2, end := at, op.pts[0], op.pts[1], op.pts[2]
			base := len(pts)
			pts = slices.Grow(pts, CurveSteps)[:base+CurveSteps]
			dst := pts[base : base+CurveSteps]
			for i := range CurveSteps {
				w := &cubicBernstein[i]
				dst[i] = Point{
					X: w[0]*p0.X + w[1]*c1.X + w[2]*c2.X + w[3]*end.X,
					Y: w[0]*p0.Y + w[1]*c1.Y + w[2]*c2.Y + w[3]*end.Y,
				}
			}
			at = end
		case opClose:
			flush()
			at = start
		}
	}
	flush()
	if hasPt {
		o.bounds = layout.Rct(layout.Pt(minX, minY), layout.Sz(maxX-minX, maxY-minY))
	} else {
		o.bounds = Rect{}
	}
	o.flat, o.stale, o.boundsStale = out, false, false
	return out
}

// Contains reports whether pt is inside the outline by the nonzero rule,
// with every subpath closed. Curves are followed to within a sixteenth of
// their length.
func (o *Outline) Contains(pt Point) bool {
	if len(o.ops) == 0 {
		return false
	}
	b := o.Bounds()
	if pt.X < b.Origin.X || pt.X > b.Origin.X+b.Size.W || pt.Y < b.Origin.Y || pt.Y >= b.Origin.Y+b.Size.H {
		return false
	}
	polys := o.Polygons()
	if len(polys) == 0 {
		return false
	}
	return PolygonsContain(polys, pt)
}

// PolygonsContain is Contains for an outline already flattened.
func PolygonsContain(polys [][]Point, pt Point) bool {
	winding := 0
	px, py := pt.X, pt.Y
	for _, poly := range polys {
		n := len(poly)
		if n == 0 {
			continue
		}
		a := poly[n-1]
		for _, b := range poly {
			// The winding number counts the edges crossing the ray to the
			// right of pt, upwards as one and downwards as minus one.
			if a.Y <= py {
				if b.Y > py && (b.X-a.X)*(py-a.Y)-(px-a.X)*(b.Y-a.Y) > 0 {
					winding++
				}
			} else {
				if b.Y <= py && (b.X-a.X)*(py-a.Y)-(px-a.X)*(b.Y-a.Y) < 0 {
					winding--
				}
			}
			a = b
		}
	}
	return winding != 0
}

// Bounds returns the smallest Rect holding the outline, or the zero Rect
// for an empty one. It computes the bounding box directly from ops without
// flattening or allocating polygons.
func (o *Outline) Bounds() Rect {
	if !o.boundsStale {
		return o.bounds
	}
	o.bounds = o.computeBounds()
	o.boundsStale = false
	return o.bounds
}

func (o *Outline) computeBounds() Rect {
	if len(o.ops) == 0 {
		return Rect{}
	}
	var start, at Point
	subHasEdge := false
	hasPt := false
	var minX, minY, maxX, maxY float64
	include := func(x, y float64) {
		if !hasPt {
			minX, maxX, minY, maxY = x, x, y, y
			hasPt = true
			return
		}
		if x < minX {
			minX = x
		} else if x > maxX {
			maxX = x
		}
		if y < minY {
			minY = y
		} else if y > maxY {
			maxY = y
		}
	}
	begin := func() {
		if !subHasEdge {
			include(at.X, at.Y)
			subHasEdge = true
		}
	}
	for i := range o.ops {
		op := &o.ops[i]
		switch op.kind {
		case opMove:
			start, at = op.pts[0], op.pts[0]
			subHasEdge = false
		case opLine:
			begin()
			at = op.pts[0]
			include(at.X, at.Y)
		case opQuad:
			begin()
			p0, c, end := at, op.pts[0], op.pts[1]
			// By the convex hull property of Bézier curves, if control and
			// endpoint already lie inside the current bounds, every sample
			// on the curve does too.
			if !(c.X >= minX && c.X <= maxX && c.Y >= minY && c.Y <= maxY &&
				end.X >= minX && end.X <= maxX && end.Y >= minY && end.Y <= maxY) {
				for j := range CurveSteps {
					w := &quadBernstein[j]
					include(
						w[0]*p0.X+w[1]*c.X+w[2]*end.X,
						w[0]*p0.Y+w[1]*c.Y+w[2]*end.Y,
					)
				}
			}
			at = end
		case opCubic:
			begin()
			p0, c1, c2, end := at, op.pts[0], op.pts[1], op.pts[2]
			if !(c1.X >= minX && c1.X <= maxX && c1.Y >= minY && c1.Y <= maxY &&
				c2.X >= minX && c2.X <= maxX && c2.Y >= minY && c2.Y <= maxY &&
				end.X >= minX && end.X <= maxX && end.Y >= minY && end.Y <= maxY) {
				for j := range CurveSteps {
					w := &cubicBernstein[j]
					include(
						w[0]*p0.X+w[1]*c1.X+w[2]*c2.X+w[3]*end.X,
						w[0]*p0.Y+w[1]*c1.Y+w[2]*c2.Y+w[3]*end.Y,
					)
				}
			}
			at = end
		case opClose:
			subHasEdge = false
			at = start
		}
	}
	if !hasPt {
		return Rect{}
	}
	return layout.Rct(layout.Pt(minX, minY), layout.Sz(maxX-minX, maxY-minY))
}
