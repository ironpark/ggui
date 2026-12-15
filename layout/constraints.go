package layout

import "math"

// Axes is a bitmask identifying horizontal and/or vertical layout axes.
type Axes uint8

const (
	AxisX Axes = 1 << iota
	AxisY
	AxisBoth      = AxisX | AxisY
	AxisNone Axes = 0
)

// Constraints bound the size a child may choose. Bounds are nonnegative;
// positive infinity is permitted for maximums. Minimums win if bounds conflict.
// Hug carries per-axis shrink-to-content intent from parent containers such as
// Column (AxisY) and Row (AxisX).
type Constraints struct {
	MinW, MinH float64
	MaxW, MaxH float64
	Hug        Axes
}

// Tight returns constraints that permit exactly one size.
func Tight(s Size) Constraints {
	return Constraints{MinW: s.W, MinH: s.H, MaxW: s.W, MaxH: s.H}
}

// Loose returns constraints that permit anything up to s.
func Loose(s Size) Constraints {
	return Constraints{MaxW: s.W, MaxH: s.H}
}

// Max returns the largest size c permits.
func (c Constraints) Max() Size { return Size{W: c.MaxW, H: c.MaxH} }

// Loosen returns c with its minimums dropped while preserving its Hug intent.
func (c Constraints) Loosen() Constraints {
	return Constraints{MaxW: c.MaxW, MaxH: c.MaxH, Hug: c.Hug}
}

// Hugging returns c with shrink-to-content intent added on axes a.
func (c Constraints) Hugging(a Axes) Constraints {
	c.Hug |= a
	return c
}

// Expanding returns c with shrink-to-content intent cleared on axes a.
func (c Constraints) Expanding(a Axes) Constraints {
	c.Hug &^= a
	return c
}

// Expand resolves a container's size from its content: axes with Hug set shrink
// to content, while non-Hug bounded axes expand to c's maximum. The result is
// always clamped by c.Constrain.
func (c Constraints) Expand(content Size) Size {
	w := content.W
	if c.Hug&AxisX == 0 && !math.IsInf(c.MaxW, 1) {
		w = c.MaxW
	}
	h := content.H
	if c.Hug&AxisY == 0 && !math.IsInf(c.MaxH, 1) {
		h = c.MaxH
	}
	return c.Constrain(Size{W: w, H: h})
}

// Constrain clamps s so that it satisfies c.
func (c Constraints) Constrain(s Size) Size {
	return Size{
		W: clamp(s.W, c.MinW, c.MaxW),
		H: clamp(s.H, c.MinH, c.MaxH),
	}
}

func clamp(v, lo, hi float64) float64 {
	if math.IsNaN(lo) || math.IsInf(lo, 0) || lo < 0 {
		lo = 0
	}
	if math.IsNaN(hi) || hi < 0 {
		hi = 0
	}
	if math.IsNaN(v) || math.IsInf(v, -1) {
		v = lo
	} else if math.IsInf(v, 1) {
		if math.IsInf(hi, 1) {
			v = lo
		} else {
			v = hi
		}
	}
	if v > hi {
		v = hi
	}
	if v < lo {
		v = lo
	}
	return v
}
