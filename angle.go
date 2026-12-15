package ggui

import "math"

// Angle represents a plane angle stored in radians. Construct one with Deg or
// Rad so degree/radian unit mismatches are impossible at call sites.
type Angle float64

// Deg converts degrees to an Angle.
func Deg(d float64) Angle { return Angle(d * math.Pi / 180) }

// Rad converts radians to an Angle.
func Rad(r float64) Angle { return Angle(r) }

// Radians returns the angle in radians.
func (a Angle) Radians() float64 { return float64(a) }

// Degrees returns the angle in degrees.
func (a Angle) Degrees() float64 { return float64(a) * 180 / math.Pi }
