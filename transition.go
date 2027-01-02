package ggui

import (
	"image/color"
	"math"
	"time"

	"github.com/ironpark/ggui/internal/xutil"
)

// TransitionFrame describes the visual state of a widget at one point along a
// Transition. The zero value is the identity: in place, fully opaque,
// unscaled, and unblurred.
type TransitionFrame struct {
	// Fade is transparency in [0, 1]: 0 is opaque and 1 is invisible, matching
	// LayerOptions.Fade.
	Fade float64
	// Offset shifts the widget in logical pixels from its laid-out Rect.
	Offset Point
	// Scale sizes the widget around Origin. Zero is treated as 1 (unscaled).
	Scale float64
	// Origin is the scale anchor as fractions of the widget's size: (0, 0) is
	// top-left, (0.5, 0.5) center, and (1, 1) bottom-right.
	Origin Point
	// Blur blurs the widget by a Gaussian of Blur logical pixels.
	Blur float64
}

// IsIdentity reports whether f leaves the widget visually unchanged.
func (f TransitionFrame) IsIdentity() bool {
	s := f.sanitized()
	return s.Fade <= 0 && s.Offset == (Point{}) && s.Scale == 1 && s.Blur <= 0
}

func (f TransitionFrame) sanitized() TransitionFrame {
	out := TransitionFrame{
		Fade:   0,
		Scale:  1,
		Origin: Pt(0.5, 0.5),
	}
	if !math.IsNaN(f.Fade) && !math.IsInf(f.Fade, 0) {
		out.Fade = xutil.Clamp(f.Fade, 0, 1)
	}
	if !math.IsNaN(f.Offset.X) && !math.IsInf(f.Offset.X, 0) {
		out.Offset.X = f.Offset.X
	}
	if !math.IsNaN(f.Offset.Y) && !math.IsInf(f.Offset.Y, 0) {
		out.Offset.Y = f.Offset.Y
	}
	if f.Scale > 0 && !math.IsNaN(f.Scale) && !math.IsInf(f.Scale, 0) {
		out.Scale = f.Scale
	}
	if !math.IsNaN(f.Origin.X) && !math.IsInf(f.Origin.X, 0) {
		out.Origin.X = f.Origin.X
	}
	if !math.IsNaN(f.Origin.Y) && !math.IsInf(f.Origin.Y, 0) {
		out.Origin.Y = f.Origin.Y
	}
	if f.Blur > 0 && !math.IsNaN(f.Blur) && !math.IsInf(f.Blur, 0) {
		out.Blur = f.Blur
	}
	return out
}

// Lerp interpolates linearly from f toward to at k in [0, 1], used when an
// asymmetric exit interrupts an in-progress entrance without visually snapping.
func (f TransitionFrame) Lerp(to TransitionFrame, k float64) TransitionFrame {
	a, b := f.sanitized(), to.sanitized()
	if math.IsNaN(k) || math.IsInf(k, 0) {
		k = 1
	}
	k = xutil.Clamp(k, 0, 1)
	return TransitionFrame{
		Fade:   a.Fade + (b.Fade-a.Fade)*k,
		Offset: Pt(a.Offset.X+(b.Offset.X-a.Offset.X)*k, a.Offset.Y+(b.Offset.Y-a.Offset.Y)*k),
		Scale:  a.Scale + (b.Scale-a.Scale)*k,
		Origin: Pt(a.Origin.X+(b.Origin.X-a.Origin.X)*k, a.Origin.Y+(b.Origin.Y-a.Origin.Y)*k),
		Blur:   a.Blur + (b.Blur-a.Blur)*k,
	}
}

// Paint composites paintChild into dst at r according to f, avoiding offscreen
// Layer allocations whenever only Offset or identity applies.
//
// Note that Canvas.BackdropBlur inside a faded or scaled Transition reads only
// the transition's own Layer rather than what lies behind it; prefer pure
// Offset slides for glass/blurred surfaces.
func (f TransitionFrame) Paint(dst *Canvas, r Rect, paintChild func(*Canvas, Rect)) {
	if dst == nil || paintChild == nil {
		return
	}
	s := f.sanitized()
	if s.Fade >= 1 {
		if !dst.explicitInert {
			paintChild(dst.Invisible(), r)
		}
		return
	}
	at := Rct(r.Origin.Add(s.Offset), r.Size)
	if s.Fade <= 0 && s.Scale == 1 && s.Blur <= 0 {
		paintChild(dst, at)
		return
	}
	if s.Fade <= 0 && s.Scale == 1 && s.Blur > 0 {
		dst.Blur(at, s.Blur, func(b *Canvas) { paintChild(b, at) })
		return
	}
	bounds := at
	if s.Blur > 0 {
		bounds = bounds.Grow(s.Blur * 3)
	}
	o := LayerOptions{
		Fade:   s.Fade,
		Bounds: bounds,
	}
	if s.Scale != 1 {
		o.Scale = s.Scale
		o.About = Pt(at.Origin.X+at.Size.W*s.Origin.X, at.Origin.Y+at.Size.H*s.Origin.Y)
		// When overshooting past scale 1 (e.g. EaseOutBack), expand bounds so
		// the grown silhouette is not clipped at the unscaled rect.
		if s.Scale > 1 {
			o.Bounds = scaledRect(at, s.Scale, o.About)
			if s.Blur > 0 {
				o.Bounds = o.Bounds.Grow(s.Blur * 3)
			}
		}
	}
	dst.Layer(o, func(layer *Canvas) {
		if s.Blur > 0 {
			layer.Blur(at, s.Blur, func(b *Canvas) { paintChild(b, at) })
			return
		}
		paintChild(layer, at)
	})
}

func scaledRect(r Rect, scale float64, about Point) Rect {
	x0 := about.X + (r.Origin.X-about.X)*scale
	y0 := about.Y + (r.Origin.Y-about.Y)*scale
	x1 := about.X + (r.Origin.X+r.Size.W-about.X)*scale
	y1 := about.Y + (r.Origin.Y+r.Size.H-about.Y)*scale
	return Rct(Pt(min(x0, x1), min(y0, y1)), Sz(math.Abs(x1-x0), math.Abs(y1-y0)))
}

// Transition describes an enter or exit visual animation. Normalized progress
// t runs from 0 (fully out) to 1 (fully in) after Easing. The zero Transition
// (Duration <= 0) is instant.
//
// Construct presets from package transition (transition.Fade, Fly, Slide,
// SlidePercent, Scale, Blur) or provide a custom Frame sampler.
type Transition struct {
	Duration time.Duration
	Delay    time.Duration
	Easing   Easing
	// Frame samples the visual state at eased progress t in [0, 1] for a
	// widget of logical size. When nil, defaults to a pure opacity fade
	// (Fade: 1 - t).
	Frame func(t float64, size Size) TransitionFrame
}

// IsZero reports whether tr has no positive Duration and therefore finishes
// instantaneously.
func (tr Transition) IsZero() bool { return tr.Duration <= 0 }

// TotalDuration returns Delay (clamped >= 0) plus Duration, or 0 when IsZero.
func (tr Transition) TotalDuration() time.Duration {
	if tr.Duration <= 0 {
		return 0
	}
	if tr.Delay > 0 {
		return tr.Delay + tr.Duration
	}
	return tr.Duration
}

// WithDuration returns a copy of tr with Duration set to d.
func (tr Transition) WithDuration(d time.Duration) Transition {
	tr.Duration = d
	return tr
}

// WithDelay returns a copy of tr with Delay set to d.
func (tr Transition) WithDelay(d time.Duration) Transition {
	tr.Delay = d
	return tr
}

// WithEasing returns a copy of tr with Easing set to e.
func (tr Transition) WithEasing(e Easing) Transition {
	tr.Easing = e
	return tr
}

// Sample evaluates tr at raw (uneased) progress rawT in [0, 1] for a widget
// of logical size. Easing is applied once here (nil defaults to linear).
func (tr Transition) Sample(rawT float64, size Size) TransitionFrame {
	if math.IsNaN(rawT) || math.IsInf(rawT, 0) {
		rawT = 1
	}
	t := xutil.Clamp(rawT, 0, 1)
	if tr.Easing != nil {
		t = tr.Easing(t)
	}
	if tr.Frame == nil {
		return TransitionFrame{Fade: xutil.Clamp(1-t, 0, 1), Scale: 1, Origin: Pt(0.5, 0.5)}
	}
	return tr.Frame(t, size).sanitized()
}

// PaintBounds returns a conservative bounding Rect covering the visual reach
// of tr over r across t in [0, 1] (including easing overshoot and blur sigma),
// for partial-paint damage tracking.
func (tr Transition) PaintBounds(r Rect) Rect {
	if tr.IsZero() {
		return r
	}
	out := r
	for _, sampleT := range [...]float64{0, 0.25, 0.5, 0.75, 1} {
		f := tr.Sample(sampleT, r.Size)
		at := Rct(r.Origin.Add(f.Offset), r.Size)
		if f.Scale != 1 {
			about := Pt(at.Origin.X+at.Size.W*f.Origin.X, at.Origin.Y+at.Size.H*f.Origin.Y)
			at = scaledRect(at, f.Scale, about)
		}
		if f.Blur > 0 {
			at = at.Grow(f.Blur * 3)
		}
		out = out.Union(at)
	}
	return out
}

// scaleColorAlpha scales c's alpha channel by factor in [0, 1] without
// allocating an offscreen Layer, used to fade solid overlay scrims directly.
func scaleColorAlpha(c color.Color, factor float64) color.Color {
	if c == nil || factor <= 0 || math.IsNaN(factor) {
		return color.RGBA{}
	}
	if factor >= 1 {
		return c
	}
	r, g, b, a := c.RGBA()
	if a == 0 {
		return color.RGBA{}
	}
	// Convert premultiplied 16-bit RGBA to non-premultiplied 8-bit NRGBA so
	// scaling alpha preserves exact hue.
	nr := uint8(min(255, (r*255+a/2)/a))
	ng := uint8(min(255, (g*255+a/2)/a))
	nb := uint8(min(255, (b*255+a/2)/a))
	na := uint8(math.Round(float64(a>>8) * factor))
	return color.NRGBA{R: nr, G: ng, B: nb, A: na}
}
