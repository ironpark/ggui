package layout

import "math"

// Length separates an unset dimension (Auto) from an explicit pixel length
// including zero (Px(0)).
type Length struct {
	val float64
	set bool
}

// Auto represents an unset dimension that sizes from content or parent bounds.
var Auto = Length{}

// Px returns an explicit logical-pixel Length. Non-finite or negative inputs clamp to 0.
func Px(v float64) Length {
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		v = 0
	}
	return Length{val: v, set: true}
}

// IsAuto reports whether l is unset.
func (l Length) IsAuto() bool { return !l.set }

// IsSet reports whether l holds an explicit pixel length.
func (l Length) IsSet() bool { return l.set }

// Value returns l's pixel value (0 when Auto).
func (l Length) Value() float64 { return l.val }

// Limits holds optional explicit dimensions and min/max bounds for a box.
type Limits struct {
	Width, Height Length
	MinW, MaxW    Length
	MinH, MaxH    Length
}

// HasExplicitCap reports whether any explicit Width/Height/MaxW/MaxH is set.
func (l Limits) HasExplicitCap() bool {
	return l.Width.set || l.Height.set || l.MaxW.set || l.MaxH.set
}

// resolveAxis computes a box's own effective [lo, hi] bounds for one axis
// under parent bounds [cMin, cMax]. Explicit MaxW/Width caps are respected
// even when parent cMin is larger (two-layer invariant: the box renders at its
// capped size while its returned slot size still satisfies [cMin, cMax]).
func resolveAxis(cMin, cMax float64, explicit, minL, maxL Length) (lo, hi float64, fixed bool) {
	cMin = sanitizeNonNegFinite(cMin)
	cMax = sanitizeMax(cMax)
	lo = 0
	hi = math.Inf(1)
	if !math.IsInf(cMax, 1) {
		hi = cMax
	}
	if maxL.set {
		hi = min(hi, sanitizeNonNegFinite(maxL.val))
	}
	if minL.set {
		lo = max(lo, sanitizeNonNegFinite(minL.val))
		if !math.IsInf(hi, 1) {
			lo = min(lo, hi)
		}
	}
	if explicit.set {
		v := sanitizeNonNegFinite(explicit.val)
		if maxL.set {
			v = min(v, sanitizeNonNegFinite(maxL.val))
		}
		if minL.set {
			v = max(v, sanitizeNonNegFinite(minL.val))
		}
		if !math.IsInf(hi, 1) {
			v = min(v, hi)
		}
		lo, hi, fixed = v, v, true
		return lo, hi, fixed
	}
	// If no explicit cap limits the box below cMin, honor parent cMin directly
	// so stretched boxes without MaxW/Width still stretch their inner content.
	if !maxL.set {
		if cMin > lo {
			lo = cMin
		}
		if lo > hi {
			hi = lo
		}
	} else if cMin > lo {
		// Parent demands at least cMin, but box has MaxL: box grows up to min(cMin, hi)
		// (e.g. Column.Stretch() with MaxWidth(640) in 1200px becomes 640px, in 480px becomes 480px).
		lo = min(cMin, hi)
	}
	return lo, hi, false
}

// Resolve returns the box's own resolved Constraints (respecting Limits and
// parent maximums under the two-layer invariant).
func (l Limits) Resolve(c Constraints) Constraints {
	minW, maxW, fixedW := resolveAxis(c.MinW, c.MaxW, l.Width, l.MinW, l.MaxW)
	minH, maxH, fixedH := resolveAxis(c.MinH, c.MaxH, l.Height, l.MinH, l.MaxH)
	hug := c.Hug
	cMinW, cMaxW := sanitizeNonNegFinite(c.MinW), sanitizeMax(c.MaxW)
	cMinH, cMaxH := sanitizeNonNegFinite(c.MinH), sanitizeMax(c.MaxH)
	if fixedW || (!l.MaxW.set && cMinW > 0 && cMinW == cMaxW) {
		hug &^= AxisX
	}
	if fixedH || (!l.MaxH.set && cMinH > 0 && cMinH == cMaxH) {
		hug &^= AxisY
	}
	return Constraints{MinW: minW, MaxW: maxW, MinH: minH, MaxH: maxH, Hug: hug}
}

// BoxResult is the outcome of BoxWithLimits: Size is the slot size returned to
// the parent (always satisfying c.Min <= Size <= c.Max), while RenderSize is
// the box's own visual/layout box respecting explicit Width/Height/MaxW/MaxH.
type BoxResult struct {
	Size        Size
	RenderSize  Size
	Child       Rect
	HasChild    bool
	Baseline    float64
	HasBaseline bool
}

// BoxWithLimits measures an optional child inside inset (padding + border)
// under Limits, enforcing the two-layer invariant:
//   - RenderSize respects explicit Width/Height/Min*/Max* (including Px(0))
//     capped by parent MaxW/MaxH.
//   - Size (the slot size returned to the parent) always satisfies c.Constrain.
func BoxWithLimits(c Constraints, inset EdgeInsets, limits Limits, measure MeasureFunc) BoxResult {
	inset = inset.sanitize()
	boxC := limits.Resolve(c)
	inner := inset.Shrink(boxC)
	if !limits.Width.set {
		inner.MinW = 0
	}
	if !limits.Height.set {
		inner.MinH = 0
	}
	var m Measurement
	if measure != nil {
		m = sanitizeMeasurement(measure(0, inner))
	}
	want := inset.Inflate(m.Size)
	if limits.Width.set {
		want.W = boxC.MaxW
	}
	if limits.Height.set {
		want.H = boxC.MaxH
	}
	renderSize := boxC.Constrain(want)
	slotSize := c.Constrain(renderSize)
	if measure == nil {
		return BoxResult{Size: slotSize, RenderSize: renderSize}
	}
	child := Rect{Origin: Point{X: inset.Left, Y: inset.Top}, Size: m.Size}
	hasBase := m.HasBaseline && !m.Absent
	base := 0.0
	if hasBase {
		base = sanitizeFinite(m.Baseline + child.Origin.Y)
	}
	return BoxResult{
		Size:        slotSize,
		RenderSize:  renderSize,
		Child:       child,
		HasChild:    true,
		Baseline:    base,
		HasBaseline: hasBase,
	}
}
