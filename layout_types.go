package ggui

import "github.com/ironpark/ggui/layout"

// Axes identifies horizontal and/or vertical layout axes for Constraints.Hug.
type Axes = layout.Axes

const (
	AxisNone = layout.AxisNone
	AxisX    = layout.AxisX
	AxisY    = layout.AxisY
	AxisBoth = layout.AxisBoth
)

// Length separates an unset dimension (Auto) from an explicit pixel length
// including zero (Px(0)).
type Length = layout.Length

// Limits holds optional explicit dimensions and min/max bounds for a box.
type Limits = layout.Limits

// Auto is an unset Length.
var Auto = layout.Auto

// Px returns an explicit logical-pixel Length.
func Px(v float64) Length { return layout.Px(v) }
