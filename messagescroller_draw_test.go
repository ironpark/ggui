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
