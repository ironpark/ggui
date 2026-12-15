package ggui

import "math"

// Angle represents an opaque plane angle stored in radians.
//
// Construct values with Deg or Rad so untyped numeric literals (such as 90)
// cannot be passed directly and silently interpreted as radians.
type Angle struct {
	rad float64
}

// Deg converts degrees to an Angle.
func Deg(degrees float64) Angle { return Angle{rad: degrees * math.Pi / 180} }

// Rad converts radians to an Angle.
func Rad(radians float64) Angle { return Angle{rad: radians} }

// Radians returns the angle in radians.
func (a Angle) Radians() float64 { return a.rad }

// Degrees returns the angle in degrees.
func (a Angle) Degrees() float64 { return a.rad * 180 / math.Pi }

// Add returns the sum of two angles.
func (a Angle) Add(b Angle) Angle { return Angle{rad: a.rad + b.rad} }

// Sub returns the difference a - b.
func (a Angle) Sub(b Angle) Angle { return Angle{rad: a.rad - b.rad} }

// Scale returns the angle multiplied by k.
func (a Angle) Scale(k float64) Angle { return Angle{rad: a.rad * k} }

// IsZero reports whether the angle is zero radians.
func (a Angle) IsZero() bool { return a.rad == 0 }
