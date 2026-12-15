package pixeltest_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

// A row that appears with a write eases in through its Transition over
// frames painted in part, as only time moves it after the first: each
// frame reads where it started from what the frame before kept, and it
// comes to rest.
func TestARowAppearingEasesInInPart(t *testing.T) {
	frames := sameAsWhole(t, ggui.Sz(200, 160), func() (ggui.Builder, func(*ggui.WindowProbe)) {
		rows := ggui.State([]int{1})
		return func() ggui.Widget {
				list := widget.EachKeyed(rows, func(i int) int { return i }, func(_ ggui.Build, _ int, item ggui.Source[int]) ggui.Widget {
					return widget.EmptyBox().Size(120, 24).Fill(red)
				}).Space(0.5).Transition(func(w ggui.Widget) *widget.TransitionWidget { return widget.Transition(w).Fade().Slide(-16, 0) })
				return widget.Column(widget.EmptyBox().Size(100, 20).Fill(blue), widget.Expanded(widget.Scroll(list)))
			}, func(*ggui.WindowProbe) {
				reactive.Append(rows, 2)
			}
	})
	if len(frames) < 4 {
		t.Fatalf("%d frames, want an easing over several", len(frames))
	}
	for i, fr := range frames[1:] {
		if fr.Painted != ggui.FramePartial {
			t.Fatalf("frame %d was painted %v, want in part: %v", i+1, fr.Painted, frames)
		}
	}
}

// A tooltip that opens after its delay, at a frame only time asked for,
// shows all of itself, though it opens over what lies beside its anchor.
func TestATooltipOpeningAtItsDelayShowsWhole(t *testing.T) {
	sameAsWhole(t, ggui.Sz(240, 160), func() (ggui.Builder, func(*ggui.WindowProbe)) {
		return func() ggui.Widget {
				anchor := widget.EmptyBox().Size(60, 24).Fill(blue)
				return topLeft(widget.Column(ui.Tooltip(anchor, "A tip that runs past its anchor"), widget.EmptyBox().Size(200, 80).Fill(green)))
			}, func(p *ggui.WindowProbe) {
				p.Move(ggui.Pt(30, 12))
			}
	})
}

// A row removed with a write eases out through its Transition, inert, as
// the rows below close up, and shows at every frame what painting it whole
// does.
func TestARowLeavingEasesOut(t *testing.T) {
	frames := sameAsWhole(t, ggui.Sz(200, 160), func() (ggui.Builder, func(*ggui.WindowProbe)) {
		rows := ggui.State([]int{1, 2, 3})
		return func() ggui.Widget {
				list := widget.EachKeyed(rows, func(i int) int { return i }, func(_ ggui.Build, k int, _ ggui.Source[int]) ggui.Widget {
					return widget.EmptyBox().Size(120, 24).Fill([]color.Color{red, green, blue}[k-1])
				}).Space(0.5).Transition(func(w ggui.Widget) *widget.TransitionWidget { return widget.Transition(w).Fade().Slide(-16, 0) })
				return widget.Column(widget.EmptyBox().Size(100, 20).Fill(gray), widget.Expanded(widget.Scroll(list)))
			}, func(*ggui.WindowProbe) {
				reactive.Remove(rows, func(i int) bool { return i == 2 })
			}
	})
	if len(frames) < 4 {
		t.Fatalf("%d frames, want an easing over several", len(frames))
	}
}

// Text drawn past a widget's own Rect via DrawText, DrawTextStyle, or
// DrawTextCells must contribute its glyph ink bounds to partial-frame damage
// so a timed color change repaints every pixel identically to a whole frame.
func TestDrawTextOverflowRepaintsCleanlyInPart(t *testing.T) {
	for _, mode := range []string{"DrawText", "DrawTextStyle", "DrawTextCells"} {
		t.Run(mode, func(t *testing.T) {
			frames := sameAsWhole(t, ggui.Sz(220, 60), func() (ggui.Builder, func(*ggui.WindowProbe)) {
				active := ggui.State(false)
				var m ggui.Motion
				return func() ggui.Widget {
						w := ggui.FromFuncs(
							func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(12, 12)) },
							func(dst *ggui.Canvas, r ggui.Rect) {
								v := m.Toggle(reactive.Get(active), ggui.FrameTime(), 48*time.Millisecond)
								col := color.Color(red)
								if v >= 0.5 {
									col = blue
								}
								at := ggui.Pt(r.Origin.X+2, r.Origin.Y+4)
								st := ggui.TextStyle{Size: 18, Color: col}
								switch mode {
								case "DrawText":
									dst.DrawText("OVERFLOW TEXT", nil, 18, at, col)
								case "DrawTextStyle":
									dst.DrawTextStyle("OVERFLOW TEXT", st, at)
								case "DrawTextCells":
									dst.DrawTextCells("OVERFLOW TEXT", st, at, 11)
								}
							},
						)
						return topLeft(widget.Padding(w, 8))
					}, func(*ggui.WindowProbe) {
						reactive.Set(active, true)
					}
			})
			partial := 0
			for _, fr := range frames {
				if fr.Painted == ggui.FramePartial {
					partial++
				}
			}
			if partial == 0 {
				t.Fatalf("%s: frames = %v, want at least one FramePartial", mode, frames)
			}
		})
	}
}
