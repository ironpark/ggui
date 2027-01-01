package ggui_test

import (
	"fmt"
	"testing"
	"time"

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

// EndFade(false) paints the rows as they are, with no layer to mask them in.
func TestMessageScrollerEndFade(t *testing.T) {
	t.Parallel()
	rows := make([]chat.MessageEntry, 12)
	for i := range rows {
		rows[i] = chat.MessageEntry{ID: fmt.Sprint(i), Content: widget.EmptyBox().Height(40)}
	}
	s := chat.MessageScroller(ggui.State(rows)).Height(200).Opening(chat.ScrollStart).Animation(0).
		StartButton(false).EndButton(false)
	p := ggui.NewProbe(s, ggui.Sz(300, 200))
	defer p.Close()
	img := ggfx.NewImage(300, 200)
	defer img.Deallocate()
	p.Draw(img)
	if !s.Visibility().CanScrollEnd {
		t.Fatal("there is nothing beyond the end")
	}
	if n := p.Layers(); n != 1 {
		t.Fatalf("the rows that fade out took %d layers, want 1", n)
	}
	s.EndFade(false)
	p.Draw(img)
	if n := p.Layers(); n != 0 {
		t.Fatalf("EndFade(false) took %d layers, want none", n)
	}
}

// A transcript with no width left, as in a narrow window, lays its rows out
// before it paints them as any other does.
func TestMessageScrollerPaintsWithNoWidth(t *testing.T) {
	t.Parallel()
	for _, headless := range []bool{false, true} {
		t.Run(fmt.Sprint("headless ", headless), func(t *testing.T) {
			t.Parallel()
			rows := make([]chat.MessageEntry, 60)
			for i := range rows {
				rows[i] = chat.MessageEntry{ID: fmt.Sprint(i), Content: widget.Box(widget.Column(
					widget.EmptyBox().Height(20), widget.EmptyBox().Height(20),
				))}
			}
			s := chat.MessageScroller(ggui.State(rows)).Gap(0).Animation(60 * time.Millisecond).Opening(chat.ScrollStart)
			p := ggui.NewProbe(widget.Row(widget.EmptyBox().Width(300), widget.Expanded(s)), ggui.Sz(300, 200))
			defer p.Close()
			if !headless {
				img := ggfx.NewImage(300, 200)
				defer img.Deallocate()
				p.RenderTo(img)
			}
			p.Frame()
			// The rows on the way to the end come into view in a paint.
			s.ScrollToEnd()
			for range 12 {
				p.Advance(10 * time.Millisecond)
			}
		})
	}
}
