package ui

import (
	"image/color"
	"math"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/layout"
	"github.com/ironpark/ggui/ui/theme"
)

// TooltipStyle is what a design has of its own about tooltips, for one whose
// tips are not shadcn/ui's inverse of the page. It travels with a theme, and
// what is left at its zero value is as it is without a TooltipStyle:
//
//	th = th.Set(ui.TooltipStyleKey, ui.TooltipStyle{
//		Fill:   th.Popover,
//		Text:   ggui.TextStyle{Size: 14, Color: th.PopoverFg},
//		Border: th.Border,
//		Pad:    ggui.Insets(8, 12),
//		Radius: layout.Px(8),
//	})
//
// Every Tooltip and OverflowTooltip under the theme follows it. The tips of
// a railed Sidebar keep their own look.
type TooltipStyle struct {
	// Fill is the ground of the tip and its arrow. Nil is the theme's Fg.
	Fill color.Color
	// Text is laid over the theme's Caption. Its Color nil is the theme's
	// Bg, for a tip on the inverse of the page.
	Text ggui.TextStyle
	// Border outlines the tip and its arrow, within the tip's edges. Nil
	// draws none.
	Border color.Color
	// Shadow is the tip's shadow. Its zero value draws none.
	Shadow ggui.ShadowStyle
	// Pad is the room around the text, the theme's Space*.75 and Space*1.5
	// at the zero EdgeInsets.
	Pad ggui.EdgeInsets
	// Radius is the corner radius, RadiusSm unset.
	Radius layout.Length
	// Gap is the room between the tip and what it explains, and Arrow how
	// far the arrow stands out into it, zero for no arrow. Both are 4 unset.
	Gap, Arrow layout.Length
	// Motion is how the tip comes and goes, nil for the way every floating
	// panel does.
	Motion *TooltipMotion
}

// TooltipMotion is how the tips of a TooltipStyle come and go: they fade
// and grow from 95% either way, over Duration along Easing. Styles with the
// same *TooltipMotion are equal, so keep one rather than making it anew for
// each theme:
//
//	var quick = &ui.TooltipMotion{Duration: 80 * time.Millisecond, InPlace: true}
//
// Under reduced motion there is none, whatever it says.
type TooltipMotion struct {
	// Duration is the time a tip takes, the theme's MotionFast at zero.
	Duration time.Duration
	// Easing is the curve of both ways, ggui.EaseOut when nil. What goes
	// past the end of an overshooting one is cut off.
	Easing ggui.Easing
	// InPlace has the tip grow where it stands, from the edge that faces
	// what it explains, without the few pixels a floating panel travels.
	InPlace bool
}

// TooltipStyleKey is the token a theme keeps its TooltipStyle under.
var TooltipStyleKey = ggui.NewEnvKey[TooltipStyle]("tooltip style")

// tooltipLook is a theme's TooltipStyle with everything it leaves unset
// filled in.
type tooltipLook struct {
	TooltipStyle
	inverse     bool // on the inverse of the page, where a key cap is too
	radius      float64
	gap, reach  float64
	half, inset float64 // half the side of the arrow's square, and how far its center is inside the body
}

// tooltipLookOf resolves the TooltipStyle of t, its colors as env has them.
func tooltipLookOf(t *theme.Theme, env ggui.Env) tooltipLook {
	s, _ := t.Get(TooltipStyleKey)
	s.Pad = finiteInsets(s.Pad)
	l := tooltipLook{TooltipStyle: s, inverse: s.Fill == nil, radius: t.RadiusSm, gap: tooltipGap, reach: tooltipGap, half: 5, inset: 3}
	if l.Fill == nil {
		l.Fill = t.Fg
	}
	if l.Text.Color == nil {
		l.Text.Color = t.Bg
	}
	if l.Pad == (ggui.EdgeInsets{}) {
		l.Pad = ggui.Insets(t.Space*.75, t.Space*1.5)
	}
	if s.Radius.IsSet() {
		l.radius = s.Radius.Value()
	}
	if s.Gap.IsSet() {
		l.gap = s.Gap.Value()
	}
	if s.Arrow.IsSet() {
		l.reach = s.Arrow.Value()
		// Its corner, rounded by 2, reaches as far as asked from a center
		// on the body's edge.
		l.half, l.inset = (l.reach+2*(math.Sqrt2-1))/math.Sqrt2, 0
	}
	// The arrow and the line around it are painted straight on the canvas,
	// which would resolve a theme's color as the window has it.
	for _, c := range []*color.Color{&l.Fill, &l.Text.Color, &l.Border} {
		if *c != nil {
			*c = ggui.ResolveColor(*c, env)
		}
	}
	return l
}
