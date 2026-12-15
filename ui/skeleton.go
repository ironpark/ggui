package ui

import (
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/theme"
)

// SkeletonWidget reserves space while content loads. It pulses unless motion is reduced.
type SkeletonWidget struct {
	widgetseal.Impl
	props           property.Owner
	width, height   float64
	theme           *theme.Theme
	reduced, circle bool
	loopID          uint64
}

var skeletonLoopSlot = ggui.NewSlot[uint64]("skeleton loop id")

func (s *SkeletonWidget) nativeLoopID(dst *ggui.Canvas, r ggui.Rect) uint64 {
	anchor := ggui.Anchor{Rect: r}
	if s.loopID == 0 {
		if prev, ok := dst.Retained(anchor, skeletonLoopSlot); ok && prev != 0 {
			s.loopID = prev
		} else {
			s.loopID = ggui.NextNativeLoopID()
		}
	}
	dst.Retain(anchor, skeletonLoopSlot, s.loopID)
	return s.loopID
}

// Skeleton creates a placeholder with a requested size in logical pixels.
func Skeleton(width, height float64) *SkeletonWidget {
	return &SkeletonWidget{width: max(0, width), height: max(0, height)}
}

// Circle rounds the placeholder into a pill, or a circle when square.
func (s *SkeletonWidget) Circle() *SkeletonWidget {
	defer property.Watch(&s.props, &s.circle)()
	s.circle = true
	return s
}

// Layout implements ggui.Widget.
func (s *SkeletonWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer s.props.Layout().EndLayout()
	s.theme, s.reduced = themeOf(env), env.ReducedMotion()
	return c.Constrain(ggui.Sz(s.width, s.height))
}

// Paint implements ggui.Widget.
func (s *SkeletonWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	radius := themeOrDefault(s.theme).RadiusSm
	if s.circle {
		radius = min(r.Size.W, r.Size.H) / 2
	}
	factor := 1.0
	if !s.reduced && !dst.Visible(r).Empty() {
		if dst.SupportsNativeLoop() {
			phaseOff := time.Duration(ggui.FrameTime().UnixMilli()%2000) * time.Millisecond
			if dst.NativeLoop(r, ggui.NativeLoopSpec{
				ID:           s.nativeLoopID(dst, r),
				Color:        themeOrDefault(s.theme).Muted,
				CornerRadius: radius,
				Kind:         ggui.NativeLoopPulse,
				Period:       2 * time.Second,
				Phase:        phaseOff,
				MinOpacity:   0.5,
			}) {
				return
			}
		}
		factor = pulse(.5)
	}
	dst.FillRoundRect(r, radius, fade(themeOrDefault(s.theme).Muted, factor))
}
