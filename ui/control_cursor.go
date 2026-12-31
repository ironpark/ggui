package ui

import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui/theme"
)

// ControlCursorKey is the token for the cursor over what can be pressed:
// buttons, menu and list rows, tabs, toggles, checkboxes, radios, switches,
// selects, steppers and the headers of an accordion. What is dragged, as a
// slider is, keeps the arrow. Unset it is the arrow, as shadcn/ui and
// desktops have it; a design that shows the hand over them sets it on its
// theme:
//
//	th = th.Set(ui.ControlCursorKey, ggui.CursorShapePointer)
//
// A disabled control keeps the cursor of what it lies on, and a link button
// always shows the hand.
var ControlCursorKey = ggui.NewEnvKey[ggui.CursorShape]("control cursor")

// controlCursor is the cursor t has over a control.
func controlCursor(t *theme.Theme) ggui.CursorShape {
	if t == nil {
		return ggui.CursorShapeDefault
	}
	if c, ok := t.Get(ControlCursorKey); ok {
		return c
	}
	return ggui.CursorShapeDefault
}

// hitControlCursor shows t's cursor over r, for a control that asks for none
// where the theme does not.
func hitControlCursor(dst *ggui.Canvas, r ggui.Rect, t *theme.Theme) {
	if c := controlCursor(t); c != ggui.CursorShapeDefault {
		dst.HitCursor(r, c)
	}
}
