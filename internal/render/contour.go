package render

import (
	"math"

	"github.com/ironpark/ggui/layout"
)

// Contour appends to pts the line that runs depth inside the outline of a
// rectangle of half size half about centre whose corners are k: the line
// down the middle of a border twice depth wide. It is a closed polyline
// that goes round clockwise on screen from where the top edge meets the
// top right corner, with points close enough along a curve that a stroke
// over them shows no corners of its own.
//
// The line is a level set of the estimate corner_distance makes of a
// corner's distance, so what is stroked along it lies in the band a
// Field's Stroke fills whatever the corners' radii and Exponent. It stays
// that curve deep in a corner too, where corner_distance holds its
// estimate to the square corner's distance and the band's inner edge is
// square: a stroke about the curve still reaches the band's rounded outer
// edge, which one about a line with that corner in it would fall short
// of. A corner whose radius depth reaches is square, as the inner edge of
// a border wider than the radius is.
func (k Corners) Contour(pts []layout.Point, centre layout.Point, half layout.Size, depth float64) []layout.Point {
	k = k.Fit(half)
	// The corners as the line meets them, each with the side of the centre
	// it is on and whether the line comes into it along the top or bottom
	// edge, where cornerPoint's curve ends.
	for _, c := range [4]struct {
		radius float64
		x, y   float64
		level  bool
	}{
		{k.Radii[1], 1, -1, true},
		{k.Radii[2], 1, 1, false},
		{k.Radii[3], -1, 1, true},
		{k.Radii[0], -1, -1, false},
	} {
		// The centre the corner curves about, where corner_distance
		// measures from.
		ox, oy := centre.X+c.x*(half.W-c.radius), centre.Y+c.y*(half.H-c.radius)
		in := c.radius - depth
		if !(in > 0) {
			pts = append(pts, layout.Pt(ox+c.x*in, oy+c.y*in))
			continue
		}
		n := contourSteps(in)
		for i := range n + 1 {
			at := i
			if c.level {
				at = n - i
			}
			x, y := cornerPoint(float64(at)/float64(n), c.radius, depth, k.Exponent)
			pts = append(pts, layout.Pt(ox+c.x*x, oy+c.y*y))
		}
	}
	return pts
}

// contourSteps is how many chords a corner's curve of the given radius is
// cut into: enough that none bows a hundredth of a pixel from it.
func contourSteps(radius float64) int {
	return min(max(int(math.Ceil(6*math.Sqrt(radius))), 8), 192)
}

// cornerPoint is the point a fraction t of the way round a corner's curve
// depth inside its outline, from where the curve leaves the rectangle's
// left or right edge at 0 to where it meets the top or bottom one at 1, as
// its distance from the corner's centre along each axis.
//
// It is where corner_distance is -depth. The superellipse of exponent n
// is the points whose n-norm is the radius, and corner_distance is that
// norm less the radius over the length of the norm's gradient, which
// depends on direction alone: so along the direction u of a point of the
// unit superellipse, the level set is at u times the radius less depth
// times that length. For a circle the length is one and the level sets are
// concentric.
func cornerPoint(t, radius, depth, exponent float64) (x, y float64) {
	sin, cos := math.Sincos(t * math.Pi / 2)
	switch t {
	case 0:
		sin, cos = 0, 1
	case 1:
		sin, cos = 1, 0
	}
	ux, uy := math.Pow(cos, 2/exponent), math.Pow(sin, 2/exponent)
	slope := math.Hypot(math.Pow(ux, exponent-1), math.Pow(uy, exponent-1))
	reach := radius - depth*slope
	return ux * reach, uy * reach
}
