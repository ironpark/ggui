package ui

import (
	"image/color"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/icons/lucideset"
)

// Icon is a shared semantic placeholder. Local Env and theme icon sets override
// Lucide defaults per role. Use Color, Size, and Alt to customize the widget.
func Icon(role icons.Role) *icons.Widget {
	return icons.Placeholder(role).Fallback(lucideset.Set())
}

// IconFromSpec creates an *icons.Widget from an icons.Spec using Lucide as
// fallback. A zero Spec returns nil.
func IconFromSpec(spec icons.Spec) *icons.Widget {
	return spec.Widget(lucideset.Set())
}

// PaintIcon resolves role under env (falling back to Lucide) and draws it into
// rect tinted with col and rotated clockwise by rotation radians.
func PaintIcon(dst *ggui.Canvas, env ggui.Env, role icons.Role, rect ggui.Rect, col color.Color, rotation float64) {
	icons.Resolve(env, lucideset.Set(), role).Draw(dst, rect, col, rotation)
}
