// Package transition provides composable enter and exit Transition presets
// inspired by svelte/transition. Pass them to widget.Transition(child).In(...),
// .Out(...), or .InOut(...), or to ggui.OverlaySpec.ScrimOut.
//
// Each preset returns a plain ggui.Transition value that can be customized
// with WithDuration, WithDelay, and WithEasing.
package transition

import (
	"time"

	"github.com/ironpark/ggui"
)

// Fade animates opacity between invisible (t=0) and opaque (t=1) over d.
func Fade(d time.Duration) ggui.Transition {
	return ggui.Transition{
		Duration: d,
		Easing:   ggui.EaseOut,
	}
}

// Fly fades opacity while translating from (dx, dy) logical pixels away to (0, 0).
func Fly(dx, dy float64, d time.Duration) ggui.Transition {
	return ggui.Transition{
		Duration: d,
		Easing:   ggui.EaseOut,
		Frame: func(t float64, _ ggui.Size) ggui.TransitionFrame {
			u := 1 - t
			return ggui.TransitionFrame{
				Fade:   u,
				Offset: ggui.Pt(dx*u, dy*u),
				Scale:  1,
				Origin: ggui.Pt(0.5, 0.5),
			}
		},
	}
}

// FlyPercent fades opacity while translating by fractions (fx*size.W, fy*size.H)
// of the widget's laid-out size.
func FlyPercent(fx, fy float64, d time.Duration) ggui.Transition {
	return ggui.Transition{
		Duration: d,
		Easing:   ggui.EaseOut,
		Frame: func(t float64, size ggui.Size) ggui.TransitionFrame {
			u := 1 - t
			return ggui.TransitionFrame{
				Fade:   u,
				Offset: ggui.Pt(fx*size.W*u, fy*size.H*u),
				Scale:  1,
				Origin: ggui.Pt(0.5, 0.5),
			}
		},
	}
}

// Slide translates from (dx, dy) logical pixels away without fading and without
// allocating an offscreen Layer.
func Slide(dx, dy float64, d time.Duration) ggui.Transition {
	return ggui.Transition{
		Duration: d,
		Easing:   ggui.EaseOut,
		Frame: func(t float64, _ ggui.Size) ggui.TransitionFrame {
			u := 1 - t
			return ggui.TransitionFrame{
				Offset: ggui.Pt(dx*u, dy*u),
				Scale:  1,
				Origin: ggui.Pt(0.5, 0.5),
			}
		},
	}
}

// SlidePercent translates by fractions (fx*size.W, fy*size.H) of the widget's
// laid-out size without fading and without allocating an offscreen Layer — ideal
// for docked sheets and drawers whose extent is determined at layout time.
func SlidePercent(fx, fy float64, d time.Duration) ggui.Transition {
	return ggui.Transition{
		Duration: d,
		Easing:   ggui.EaseOut,
		Frame: func(t float64, size ggui.Size) ggui.TransitionFrame {
			u := 1 - t
			return ggui.TransitionFrame{
				Offset: ggui.Pt(fx*size.W*u, fy*size.H*u),
				Scale:  1,
				Origin: ggui.Pt(0.5, 0.5),
			}
		},
	}
}

// Scale fades opacity while scaling from factor around the widget's center
// (0.5, 0.5) to 1.
func Scale(from float64, d time.Duration) ggui.Transition {
	return ScaleAt(from, 0.5, 0.5, d)
}

// ScaleAt fades opacity while scaling from factor around origin (ox, oy) in
// normalized widget coordinates (0..1) to 1.
func ScaleAt(from, ox, oy float64, d time.Duration) ggui.Transition {
	return ggui.Transition{
		Duration: d,
		Easing:   ggui.EaseOut,
		Frame: func(t float64, _ ggui.Size) ggui.TransitionFrame {
			u := 1 - t
			return ggui.TransitionFrame{
				Fade:   u,
				Scale:  from + (1-from)*t,
				Origin: ggui.Pt(ox, oy),
			}
		},
	}
}

// Blur fades opacity while blurring from sigma logical pixels to 0.
func Blur(sigma float64, d time.Duration) ggui.Transition {
	return ggui.Transition{
		Duration: d,
		Easing:   ggui.EaseOut,
		Frame: func(t float64, _ ggui.Size) ggui.TransitionFrame {
			u := 1 - t
			return ggui.TransitionFrame{
				Fade:   u,
				Scale:  1,
				Origin: ggui.Pt(0.5, 0.5),
				Blur:   sigma * u,
			}
		},
	}
}
