package bvh

import "math"

// Box is a 2D axis-aligned bounding box covering [MinX, MaxX] x [MinY, MaxY].
// A box with MinX > MaxX, MinY > MaxY, or any NaN coordinate is empty.
type Box struct {
	MinX, MinY float64
	MaxX, MaxY float64
}

var emptySentinel = Box{
	MinX: math.Inf(1),
	MinY: math.Inf(1),
	MaxX: math.Inf(-1),
	MaxY: math.Inf(-1),
}

// EmptyBox returns an empty Box that acts as the identity for Union and
// matches no point or finite box query.
func EmptyBox() Box { return emptySentinel }

// NewBox constructs a Box from minimum and maximum coordinates.
func NewBox(minX, minY, maxX, maxY float64) Box {
	return Box{MinX: minX, MinY: minY, MaxX: maxX, MaxY: maxY}
}

// FromXYWH constructs a Box from an origin (x, y) and extents (w, h).
// A negative width or height, or any NaN coordinate, produces an empty Box.
func FromXYWH(x, y, w, h float64) Box {
	if !(w >= 0 && h >= 0) || math.IsNaN(x) || math.IsNaN(y) {
		return emptySentinel
	}
	return Box{MinX: x, MinY: y, MaxX: x + w, MaxY: y + h}
}

// IsEmpty reports whether b has inverted bounds or any NaN coordinate.
// Zero-area boxes with MinX == MaxX and MinY == MaxY are non-empty points.
func (b Box) IsEmpty() bool {
	return !(b.MinX <= b.MaxX && b.MinY <= b.MaxY)
}

// sanitize converts any empty or NaN-containing box into the canonical
// NaN-free emptySentinel so internal tree unions stay branchless and safe.
func (b Box) sanitize() Box {
	if !(b.MinX <= b.MaxX && b.MinY <= b.MaxY) {
		return emptySentinel
	}
	return b
}

// Contains reports whether the point (x, y) lies inside b (inclusive of edges).
func (b Box) Contains(x, y float64) bool {
	return x >= b.MinX && x <= b.MaxX && y >= b.MinY && y <= b.MaxY
}

// ContainsBox reports whether b fully encloses o.
func (b Box) ContainsBox(o Box) bool {
	return !o.IsEmpty() &&
		b.MinX <= o.MinX && b.MinY <= o.MinY &&
		b.MaxX >= o.MaxX && b.MaxY >= o.MaxY
}

// Overlaps reports whether b and o intersect (inclusive of touching edges).
func (b Box) Overlaps(o Box) bool {
	if b.IsEmpty() || o.IsEmpty() {
		return false
	}
	return b.MinX <= o.MaxX && b.MaxX >= o.MinX &&
		b.MinY <= o.MaxY && b.MaxY >= o.MinY
}

// OverlapsStrict reports whether b and o share strictly positive area.
func (b Box) OverlapsStrict(o Box) bool {
	if b.IsEmpty() || o.IsEmpty() {
		return false
	}
	return b.MinX < o.MaxX && b.MaxX > o.MinX &&
		b.MinY < o.MaxY && b.MaxY > o.MinY
}

// Union returns the smallest Box enclosing both b and o.
// Empty boxes are ignored; if both are empty, EmptyBox is returned.
func (b Box) Union(o Box) Box {
	return unionRaw(b.sanitize(), o.sanitize())
}

// unionRaw computes the union of two already-sanitized (NaN-free) boxes.
// Using explicit comparisons avoids Go's float min/max NaN & -0.0 overhead.
func unionRaw(a, b Box) Box {
	if b.MinX < a.MinX {
		a.MinX = b.MinX
	}
	if b.MinY < a.MinY {
		a.MinY = b.MinY
	}
	if b.MaxX > a.MaxX {
		a.MaxX = b.MaxX
	}
	if b.MaxY > a.MaxY {
		a.MaxY = b.MaxY
	}
	return a
}

// Intersect returns the overlap of b and o, or EmptyBox if they do not overlap.
func (b Box) Intersect(o Box) Box {
	if !b.Overlaps(o) {
		return emptySentinel
	}
	out := b
	if o.MinX > out.MinX {
		out.MinX = o.MinX
	}
	if o.MinY > out.MinY {
		out.MinY = o.MinY
	}
	if o.MaxX < out.MaxX {
		out.MaxX = o.MaxX
	}
	if o.MaxY < out.MaxY {
		out.MaxY = o.MaxY
	}
	return out
}

// Expand returns b grown by margin on every side. Expanding an empty box returns
// EmptyBox. A negative margin that inverts either axis produces EmptyBox.
func (b Box) Expand(margin float64) Box {
	if b.IsEmpty() || math.IsNaN(margin) {
		return emptySentinel
	}
	out := Box{
		MinX: b.MinX - margin,
		MinY: b.MinY - margin,
		MaxX: b.MaxX + margin,
		MaxY: b.MaxY + margin,
	}
	return out.sanitize()
}

// Width returns MaxX - MinX, or 0 for an empty box.
func (b Box) Width() float64 {
	if b.IsEmpty() {
		return 0
	}
	return b.MaxX - b.MinX
}

// Height returns MaxY - MinY, or 0 for an empty box.
func (b Box) Height() float64 {
	if b.IsEmpty() {
		return 0
	}
	return b.MaxY - b.MinY
}

// Area returns the area of b, or 0 for an empty box.
func (b Box) Area() float64 {
	if b.IsEmpty() {
		return 0
	}
	return (b.MaxX - b.MinX) * (b.MaxY - b.MinY)
}

// HalfPerimeter returns (MaxX - MinX) + (MaxY - MinY), the 2D surface area
// metric used by SAH cost models, or 0 for an empty box.
func (b Box) HalfPerimeter() float64 {
	if b.IsEmpty() {
		return 0
	}
	return (b.MaxX - b.MinX) + (b.MaxY - b.MinY)
}

// Perimeter returns 2 * ((MaxX - MinX) + (MaxY - MinY)), or 0 for an empty box.
func (b Box) Perimeter() float64 {
	return 2 * b.HalfPerimeter()
}

// Center returns the midpoint of b, or (0, 0) for an empty box.
func (b Box) Center() (x, y float64) {
	if b.IsEmpty() {
		return 0, 0
	}
	return 0.5 * (b.MinX + b.MaxX), 0.5 * (b.MinY + b.MaxY)
}

// MinDistSq returns the squared Euclidean distance from point (x, y) to the
// closest point on b (0 if (x, y) is inside b), or +Inf if b is empty or
// (x, y) is NaN.
func (b Box) MinDistSq(x, y float64) float64 {
	if b.IsEmpty() || math.IsNaN(x) || math.IsNaN(y) {
		return math.Inf(1)
	}
	return b.minDistSqRaw(x, y)
}

func (b Box) minDistSqRaw(x, y float64) float64 {
	var dx, dy float64
	if x < b.MinX {
		dx = b.MinX - x
	} else if x > b.MaxX {
		dx = x - b.MaxX
	}
	if y < b.MinY {
		dy = b.MinY - y
	} else if y > b.MaxY {
		dy = y - b.MaxY
	}
	return dx*dx + dy*dy
}
