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

// keys takes keys, and has a size so that two are told apart.
type keys struct{ _ int }

func (*keys) HandleKey(ggui.KeyEvent) {}

// Two widgets that take the focus from each other at every paint have the
// window run one frame more, and rest.
func TestWidgetsThatTakeTheFocusFromEachOtherLetTheWindowRest(t *testing.T) {
	a, b := &keys{}, &keys{}
	p := ggui.NewWindowProbe(func() ggui.Widget {
		return ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(c.Max()) }, func(dst *ggui.Canvas, _ ggui.Rect) {
			dst.HitKey(ggui.Rct(ggui.Pt(0, 0), ggui.Sz(20, 20)), a)
			dst.HitKey(ggui.Rct(ggui.Pt(0, 50), ggui.Sz(20, 20)), b)
			if dst.HasFocus(a) {
				dst.RequestFocus(b)
			} else {
				dst.RequestFocus(a)
			}
		})
	}, ggui.Sz(100, 100))
	defer p.Close()
	for range 3 { // as it opens, and painted again for something else
		p.Window().Repaint()
		if frames := p.Run(refresh, 50); len(frames) > 3 || frames[len(frames)-1].Next {
			t.Fatalf("%d frames %v, want the window at rest after a few", len(frames), counts(frames))
		}
	}
}

// A widget that takes the focus as it paints shows that it has it in the
// frame after, which nothing else asks for.
func TestTheFocusAPaintAskedForShows(t *testing.T) {
	k, focused := &keys{}, false
	p := ggui.NewWindowProbe(func() ggui.Widget {
		return ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(c.Max()) }, func(dst *ggui.Canvas, r ggui.Rect) {
			dst.HitKey(r, k)
			if focused = dst.HasFocus(k); !focused {
				dst.RequestFocus(k)
			}
		})
	}, ggui.Sz(100, 100))
	defer p.Close()
	frames := p.Run(refresh, 50)
	if !focused || frames[len(frames)-1].Next {
		t.Errorf("focus shown %v after %d frames, want it shown and the window at rest", focused, len(frames))
	}
}
