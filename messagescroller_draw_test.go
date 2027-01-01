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
			root := widget.Row(widget.EmptyBox().Width(300), widget.Expanded(s))
			p := strictTranscriptProbe(t, root, ggui.Sz(300, 200), headless)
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
			p := strictTranscriptProbe(t, widget.Column(widget.Expanded(s)), ggui.Sz(300, 300), headless)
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

// Probe.Strict paints its reference on a headless canvas. Give that pass
// its own target in GPU tests so both paints visit just the visible rows.
// A headless transcript also emits every offscreen row for accessibility.
func strictTranscriptProbe(t *testing.T, root ggui.Widget, size ggui.Size, headless bool) *ggui.Probe {
	if headless {
		return ggui.NewProbe(root, size).Strict()
	}
	var ref *ggfx.Image
	var refSize ggui.Size
	t.Cleanup(func() {
		if ref != nil {
			ref.Deallocate()
		}
	})
	return ggui.NewProbe(ggui.FromFuncs(func(cs ggui.Constraints, env ggui.Env) ggui.Size {
		return ggui.MeasureWidget(root, cs, env)
	}, func(dst *ggui.Canvas, r ggui.Rect) {
		if dst.Image == nil {
			if ref == nil || refSize != r.Size {
				if ref != nil {
					ref.Deallocate()
				}
				refSize = r.Size
				ref = ggfx.NewImage(int(r.Size.W), int(r.Size.H))
			}
			dst.Image = ref
			defer func() { dst.Image = nil }()
		}
		dst.Paint(root, r)
	}), size).Strict()
}

type customMessageRow struct{ paints int }

func (*customMessageRow) Layout(l *ggui.Layout, cs ggui.Constraints) ggui.Size {
	l.Present()
	return cs.Constrain(ggui.Sz(200, 40))
}
func (row *customMessageRow) Paint(*ggui.Paint) { row.paints++ }

func TestMessageScrollerBareCustomRowsKeepTheirMounts(t *testing.T) {
	t.Parallel()
	for _, headless := range []bool{false, true} {
		t.Run(fmt.Sprint("headless ", headless), func(t *testing.T) {
			t.Parallel()
			const n = 20
			var mounts, ended [n]int
			var nodes [n]customMessageRow
			rows := make([]chat.MessageEntry, n)
			for i := range rows {
				rows[i] = chat.MessageEntry{ID: fmt.Sprint(i), Content: ggui.Custom(func(m *ggui.Mount) *customMessageRow {
					mounts[i]++
					m.OnCleanup(func() { ended[i]++ })
					return &nodes[i]
				})}
			}
			src := ggui.State(rows)
			s := chat.MessageScroller(src).Gap(0).Animation(0).Opening(chat.ScrollStart)
			p := ggui.NewProbe(s, ggui.Sz(200, 160))
			defer p.Close()
			if !headless {
				img := ggfx.NewImage(200, 160)
				defer img.Deallocate()
				p.RenderTo(img)
			}
			p.Frame()
			for _, step := range []float64{-80, 80} {
				for range 12 {
					p.ScrollPixels(ggui.Pt(100, 80), ggui.Pt(0, step), ggui.Mods{})
					p.Frame()
				}
			}
			for i := range rows {
				if mounts[i] != 1 || ended[i] != 0 || nodes[i].paints == 0 {
					t.Fatalf("row %d after scrolling: mounts=%d cleanups=%d paints=%d", i, mounts[i], ended[i], nodes[i].paints)
				}
			}
			history := append([]chat.MessageEntry{{ID: "older", Content: widget.EmptyBox().Height(40)}}, rows...)
			p.Do(ggui.SetTo(src, history))
			p.Frame()
			for i := range rows {
				if mounts[i] != 1 || ended[i] != 0 {
					t.Fatalf("history prepend replaced row %d: mounts=%d cleanups=%d", i, mounts[i], ended[i])
				}
			}
			p.Do(ggui.SetTo(src, history[2:]))
			p.Frame()
			if ended[0] != 1 {
				t.Fatalf("removed row cleaned up %d times, want once", ended[0])
			}
		})
	}
}
