package pixeltest_test

import (
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

// A dialog opened from the keyboard hands the focus to its first control once
// it has painted it: the frame after shows the ring, whether or not something
// else in the dialog moves, and the window then rests.
func TestADialogOpenedFromTheKeyboardShowsWhereTheFocusWent(t *testing.T) {
	for name, more := range map[string]func() ggui.Widget{
		"still": func() ggui.Widget { return widget.EmptyBox().Size(20, 20) },
		"moving": func() ggui.Widget {
			start := true
			return flasher(ggui.Sz(20, 20), &start)
		},
	} {
		t.Run(name, func(t *testing.T) {
			frames := sameAsWholeAlong(t, ggui.Sz(500, 400), func() (ggui.Builder, func(*ggui.WindowProbe, int) bool) {
				open := ggui.State(false)
				return func() ggui.Widget {
						return ggui.Component(func(b ggui.Build) ggui.Widget {
							b.Present(open, ui.Dialog("Settings", widget.Column(ui.Button("First", ggui.Action(nil)), widget.EmptyBox().Size(20, 120), more())))
							return topLeft(ui.Button("Open", ggui.SetTo(open, true)))
						})
					}, func(p *ggui.WindowProbe, i int) bool {
						switch i {
						case 0:
							p.Key("tab")
						case 2:
							p.Key("enter")
						}
						return i < 40
					}
			})
			if c := counts(frames[20:40]); c[ggui.FrameWhole] != 0 {
				t.Errorf("frames %v once the dialog had opened, want none whole", c)
			}
		})
	}
}
