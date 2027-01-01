package ggui_test

import (
	"fmt"
	"testing"

	"github.com/ggstaxx/ggfx"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui/chat"
	"github.com/ironpark/ggui/widget"
)

// A row that builds itself again while out of sight is laid out before it
// is painted: on the way into view by a scroll, which paints without a new
// layout, and in a headless frame, which paints every row.
func TestMessageScrollerLaysOutARowBuiltAgainOutOfView(t *testing.T) {
	t.Parallel()
	for _, headless := range []bool{false, true} {
		for _, grown := range []bool{false, true} {
			t.Run(fmt.Sprint("headless ", headless, " grown ", grown), func(t *testing.T) {
				t.Parallel()
				full := ggui.State(false)
				rows := make([]chat.MessageEntry, 12)
				for i := range rows {
					rows[i] = chat.MessageEntry{ID: fmt.Sprint(i), Content: ggui.View(full, func(on bool) ggui.Widget {
						if !on {
							return widget.EmptyBox().Height(40)
						}
						h := 40.0
						if grown {
							h = 60
						}
						return widget.Row(widget.EmptyBox().Size(20, h), widget.EmptyBox().Size(20, h))
					})}
				}
				s := chat.MessageScroller(ggui.State(rows)).Height(200).Gap(0).Animation(0).Opening(chat.ScrollStart)
				p := ggui.NewProbe(s, ggui.Sz(300, 200))
				defer p.Close()
				frame := func() {
					if headless {
						p.Frame()
						return
					}
					img := ggfx.NewImage(300, 200)
					defer img.Deallocate()
					p.Draw(img)
				}
				frame()
				p.Do(func(u ggui.UI) { u.Set(full, true) })
				for range 12 {
					frame()
					p.ScrollPixels(ggui.Pt(150, 100), ggui.Pt(0, -45), ggui.Mods{})
				}
				frame()
			})
		}
	}
}

// A row measured by a paint, as a scroll brings it into view, lies where
// one measured by a layout does, also once the window has another width.
func TestMessageScrollerRowMeasuredInPaintFollowsTheWidth(t *testing.T) {
	t.Parallel()
	for _, headless := range []bool{false, true} {
		t.Run(fmt.Sprint("headless ", headless), func(t *testing.T) {
			t.Parallel()
			rows := make([]chat.MessageEntry, 30)
			wide := make([]float64, len(rows))
			for i := range rows {
				rows[i] = chat.MessageEntry{ID: fmt.Sprint(i), Content: widget.Box(widget.Column(
					widget.EmptyBox().Height(10),
					widget.Box(ggui.Custom(func(*ggui.Mount) *paintedWidth { return &paintedWidth{&wide[i]} })).Height(50),
				)).Padding(ggui.Insets(10))}
			}
			s := chat.MessageScroller(ggui.State(rows)).Gap(0).Animation(0).Opening(chat.ScrollStart)
			p := ggui.NewProbe(widget.Column(widget.Expanded(s)), ggui.Sz(300, 300))
			defer p.Close()
			// The far end is where the next width is laid out, so that each
			// row has been measured both ways by the last.
			step := -170.0
			for _, w := range []float64{300, 600, 400} {
				p.Resize(ggui.Sz(w, 300))
				for range 20 {
					clear(wide)
					if headless {
						p.Frame()
					} else {
						img := ggfx.NewImage(int(w), 300)
						p.Draw(img)
						img.Deallocate()
					}
					for i, got := range wide {
						if got != 0 && got != w-20 {
							t.Fatalf("at %v wide row %d is %v wide", w, i, got)
						}
					}
					p.ScrollPixels(ggui.Pt(150, 100), ggui.Pt(0, step), ggui.Mods{})
				}
				step = -step
			}
		})
	}
}

// paintedWidth fills its room and notes how wide it is painted.
type paintedWidth struct{ w *float64 }

func (*paintedWidth) Layout(_ *ggui.Layout, c ggui.Constraints) ggui.Size { return c.Max() }

func (n *paintedWidth) Paint(pc *ggui.Paint) { *n.w = pc.Rect().Size.W }
