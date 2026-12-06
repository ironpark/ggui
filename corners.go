package ggui

import (
	"math"

	"github.com/ironpark/ggui/internal/render"
)

// CornerShape is the curve a rounded corner follows, as CSS's corner-shape
// is: every shape a Canvas rounds takes it, a fill and its border, shadow,
// gradient, clip and backdrop alike, so the layers of one surface keep one
// silhouette. The zero value is CornerRound.
//
// A subtree's shape is its Env's CornerShapeKey, which a theme sets for a
// whole application; Canvas.WithCornerShape sets it for what one widget
// draws. A circle (FillCircle) and a Path are what they are in any shape.
type CornerShape float64

const (
	// CornerRound is a quarter of a circle: CSS's round.
	CornerRound CornerShape = 0
	// CornerSquircle is the superellipse |x|⁴ + |y|⁴ = r⁴, which leaves
	// its edges more gradually than a circle does and so hugs its corner
	// closer: CSS's squircle. At a radius of half its side a square is
	// the squircle itself.
	CornerSquircle CornerShape = 1
)

// Superellipse is the shape of CSS's superellipse(k), |x|ⁿ + |y|ⁿ = rⁿ
// with n = 2ᵏ: CornerRound at 1 and CornerSquircle at 2, nearer a square
// corner as k grows. A k below 1, which CSS draws bevelled or scooped out,
// is CornerRound.
func Superellipse(k float64) CornerShape { return CornerShape(k - 1) }

// Exponent is the n of the superellipse |x|ⁿ + |y|ⁿ = rⁿ that s follows:
// 2 for CornerRound, a circle, and 4 for CornerSquircle. It is what a
// Path of one's own is drawn by to curve as a Canvas's corners do.
func (s CornerShape) Exponent() float64 {
	if !(s > 0) {
		return render.RoundExponent
	}
	return math.Exp2(1 + min(float64(s), 5))
}

// CornerShapeKey holds the shape the subtree below it rounds corners in,
// CornerRound by default. Set it with Provide or WithEnv: it is read as a
// widget paints; see Canvas.CornerShape.
var CornerShapeKey = NewEnvKey[CornerShape]("corner shape")

// Corners is the radius of each corner of a rectangle, in logical pixels,
// for a shape whose corners differ: a chat bubble with one tight corner, a
// sheet rounded at the top alone. The zero value is square corners. A
// radius is at most half the rectangle's shorter side, where two corners
// meet in a semicircle; one beyond that draws as that.
type Corners struct {
	TopLeft, TopRight, BottomRight, BottomLeft float64
}

// AllCorners is every corner rounded by radius.
func AllCorners(radius float64) Corners {
	return Corners{TopLeft: radius, TopRight: radius, BottomRight: radius, BottomLeft: radius}
}

// IsZero reports whether k rounds no corner.
func (k Corners) IsZero() bool {
	return !(k.TopLeft > 0) && !(k.TopRight > 0) && !(k.BottomRight > 0) && !(k.BottomLeft > 0)
}

// Inset is the corners of an outline d inside k's: every radius less d,
// none below zero. That is the inner edge of a border d wide where corners
// are round. In another CornerShape the inner edge is no smaller corner of
// the same shape, and what is inside it is clipped with
// Canvas.ClipRoundedInset.
func (k Corners) Inset(d float64) Corners {
	return Corners{
		TopLeft:     max(k.TopLeft-d, 0),
		TopRight:    max(k.TopRight-d, 0),
		BottomRight: max(k.BottomRight-d, 0),
		BottomLeft:  max(k.BottomLeft-d, 0),
	}
}

// Uniform returns the radius every corner of k shares, and false when they
// differ.
func (k Corners) Uniform() (float64, bool) {
	return k.TopLeft, k.TopLeft == k.TopRight && k.TopLeft == k.BottomRight && k.TopLeft == k.BottomLeft
}

// WithCornerShape returns a Canvas like c that rounds corners in shape s,
// whatever the Env's CornerShapeKey says, for what a widget draws itself:
// paint a child with c for it to keep the shape it inherits. Like a
// Clip's, the Canvas is the frame's.
func (c *Canvas) WithCornerShape(s CornerShape) *Canvas {
	if c == nil || c.cornerSet && c.corner == s {
		return c
	}
	child := c.derive()
	child.corner, child.cornerSet = s, true
	return child
}

// CornerShape reports the shape c rounds corners in: the one
// WithCornerShape gave it, else the CornerShapeKey of the Env in force as
// the widget paints, which Provide, WithEnv or a theme above it put there.
//
// That is the Env the widget was laid out in unless a widget between
// changed the Env it handed its child's Layout: paint has no Env passed
// down, so a change made that way is not in force when the child paints.
// A widget that sets a shape for what is below it wraps it in Provide or
// WithEnv, as it does for any value its children read while painting.
func (c *Canvas) CornerShape() CornerShape {
	if c != nil && c.cornerSet {
		return c.corner
	}
	s, _ := CurrentEnv().Get(CornerShapeKey)
	return s
}

// rounding is k in c's pixels and in the shape c rounds corners in.
func (c *Canvas) rounding(k Corners) render.Corners {
	scale := c.Scale()
	out := render.Corners{
		Radii:    [4]float64{k.TopLeft * scale, k.TopRight * scale, k.BottomRight * scale, k.BottomLeft * scale},
		Exponent: render.RoundExponent,
	}
	if !out.Square() {
		out.Exponent = c.CornerShape().Exponent()
	}
	return out
}
