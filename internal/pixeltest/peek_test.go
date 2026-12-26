package pixeltest_test

import (
	"image/color"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

// A control peeks at what it is bound to as it paints. When a Box elsewhere
// binds its fill to the same signal, the frame that signal asks for is
// painted in part around the Box, and has to show the control's new value
// too.
func TestAControlFollowsASignalAFillBindingShares(t *testing.T) {
	for name, control := range map[string]func(*ggui.StateValue[bool]) ggui.Widget{
		"checkbox": func(on *ggui.StateValue[bool]) ggui.Widget { return ui.Checkbox(on, "Check me") },
		"switch":   func(on *ggui.StateValue[bool]) ggui.Widget { return ui.Switch(on, "Switch me") },
	} {
		t.Run(name, func(t *testing.T) {
			sameAsWhole(t, ggui.Sz(200, 120), func() (ggui.Builder, func(*ggui.WindowProbe)) {
				on := ggui.State(false)
				fill := ggui.Map(on, func(v bool) color.Color {
					if v {
						return green
					}
					return red
				})
				return func() ggui.Widget {
						return topLeft(widget.Column(widget.EmptyBox().Size(100, 40).BindFill(fill), control(on)))
					}, func(*ggui.WindowProbe) {
						reactive.Set(on, true)
					}
			})
		})
	}
}
