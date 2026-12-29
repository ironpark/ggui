package widget

import (
	"image/color"
	"math"
	"time"

	"github.com/ironpark/ggui"
)

// AlwaysShowScrollbars controls whether auto-hiding scrollbars stay visible
// even while idle. Provide it in the widget environment to follow an OS or
// user preference.
var AlwaysShowScrollbars = ggui.NewEnvKey[bool]("always show scrollbars")

const (
	autoHideScrollHold = 650 * time.Millisecond
	autoHideScrollFade = 250 * time.Millisecond
)

// AutoHideScrollControls applies the auto-hide scrollbar policy to descendant
// controls whose scrolling is internal to ggui (such as multiline text inputs
// and popup lists).
func AutoHideScrollControls(child ggui.Widget) ggui.Widget {
	mustChild("AutoHideScrollControls", child)
	s := &autoHideScrollControls{child: child}
	return ggui.FromFuncs(s.Layout, s.Paint)
}

type autoHideScrollControls struct {
	child ggui.Widget
	ink   autoHideScrollInk
}

func (s *autoHideScrollControls) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	style := env.ScrollStyle()
	s.ink.base = style.Color
	style.Color = &s.ink
	return ggui.MeasureWidget(s.child, c, env.With(ggui.ScrollStyleKey, style))
}

func (s *autoHideScrollControls) Paint(dst *ggui.Canvas, r ggui.Rect) {
	dst.ObserveInput(r, s.ink.show)
	dst.Paint(s.child, r)
}

type autoHideScrollInk struct {
	base  color.Color
	until time.Time
}

func (s *autoHideScrollInk) show() { s.until = ggui.FrameTime().Add(autoHideScrollHold) }

func (s *autoHideScrollInk) RGBA() (r, g, b, a uint32) {
	return s.Resolve(ggui.Env{}).RGBA()
}

func (s *autoHideScrollInk) Resolve(env ggui.Env) color.Color {
	base := ggui.ResolveColor(s.base, env)
	if base == nil {
		return color.Transparent
	}
	always, _ := env.Get(AlwaysShowScrollbars)
	if always {
		return base
	}
	now := ggui.FrameTime()
	if now.Before(s.until) {
		ggui.WakeAt(s.until)
		return base
	}
	rem := s.until.Add(autoHideScrollFade).Sub(now)
	if rem <= 0 || env.ReducedMotion() {
		return color.Transparent
	}
	ggui.Now()
	return scaleColorAlpha(base, float64(rem)/float64(autoHideScrollFade))
}

func scaleColorAlpha(c color.Color, factor float64) color.Color {
	if c == nil || factor <= 0 {
		return color.Transparent
	}
	if factor >= 1 {
		return c
	}
	n := color.NRGBAModel.Convert(c).(color.NRGBA)
	n.A = uint8(math.Round(float64(n.A) * factor))
	return n
}
