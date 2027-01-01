package ui

import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
)

// ControlCursorKey is the token for the cursor over what can be pressed:
// buttons, menu and list rows, tabs, toggles, checkboxes, radios, switches,
// selects, steppers, disclosure headers, tappable cards, chat actions and
// chart selections. The default is the arrow. Sliders keep the arrow even
// when a theme chooses the hand for pressable controls.
//
//	th = th.Set(ui.ControlCursorKey, ggui.CursorShapePointer)
//
// A disabled control keeps the cursor of what it lies on, and links
// always show the hand.
var ControlCursorKey = ggui.NewEnvKey[ggui.CursorShape]("control cursor")

// controlCursor is the cursor t has over a control.
func controlCursor(t *theme.Theme) ggui.CursorShape {
	return controlkit.ControlCursor(t, ControlCursorKey)
}

func hitPressable(inter *ggui.Interactive, dst *ggui.Canvas, r ggui.Rect, h ggui.Control, t *theme.Theme) {
	inter.Hit(dst, r, h, controlCursor(t))
}

func hitPressableReach(inter *ggui.Interactive, dst *ggui.Canvas, r, reach ggui.Rect, h ggui.Control, t *theme.Theme) {
	inter.HitReach(dst, r, reach, h, controlCursor(t))
}
