package ui_test

import (
	"image/color"
	"slices"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

func TestNativeLoopSpinnerAndSkeletonReachIdle(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 250_000_000, time.UTC) // 250ms into second
	defer ggui.SetClock(func() time.Time { return now })()

	reduced := ggui.State(false)
	p := ggui.NewWindowProbe(func() ggui.Widget {
		return ggui.Reactive(func() ggui.Widget {
			return ggui.Provide(ggui.ReducedMotionKey, reactive.Get(reduced),
				widget.Row(ui.Spinner().Size(24), ui.Skeleton(80, 16)).Gap(8),
			)
		})
	}, ggui.Sz(200, 60))
	defer p.Close()

	var latest []ggui.MotionLayer
	p.SetMotionHook(func(loops []ggui.MotionLayer) bool {
		latest = slices.Clone(loops)
		return true
	})

	fr := p.Step(0)
	if fr.Next || !fr.Wake.IsZero() {
		t.Fatalf("native-composited Spinner+Skeleton asked Next=%v Wake=%v, want 0 fps idle", fr.Next, fr.Wake)
	}
	if len(latest) != 2 {
		t.Fatalf("registered %d NativeLoops, want 2 (Spinner + Skeleton)", len(latest))
	}
	// A turn a second, begun on the second as the frame's time says, so
	// the next frame gives the compositor the same turn to keep.
	spin := latest[0].Tracks
	if latest[0].Content.Kind != ggui.MotionSprite || len(spin) != 1 || spin[0].Property != ggui.MotionRotate ||
		spin[0].Duration != time.Second || !spin[0].Begin.Equal(now.Truncate(time.Second)) {
		t.Fatalf("spinner layer = %+v", latest[0])
	}
	pulse := latest[1].Tracks
	if latest[1].Content.Kind != ggui.MotionRect || len(pulse) != 1 || pulse[0].Property != ggui.MotionOpacity ||
		pulse[0].Duration != 2*time.Second || pulse[0].Values[1] != 0.5 {
		t.Fatalf("skeleton layer = %+v", latest[1])
	}

	// Reduced motion disables native loops and stays idle.
	reactive.Set(reduced, true)
	fr = p.Step(16 * time.Millisecond)
	if fr.Next || !fr.Wake.IsZero() {
		t.Fatalf("reduced motion asked Next=%v Wake=%v, want idle", fr.Next, fr.Wake)
	}
	if len(latest) != 0 {
		t.Fatalf("reduced motion left %d active NativeLoops, want 0", len(latest))
	}
}

func TestNativeLoopIneligibleContextsFallbackToGPU(t *testing.T) {
	cases := []struct {
		name string
		wrap func(inner ggui.Widget) ggui.Widget
	}{
		{
			name: "opacity_layer",
			wrap: func(inner ggui.Widget) ggui.Widget {
				return ggui.FromFuncs(
					func(c ggui.Constraints, env ggui.Env) ggui.Size { return ggui.MeasureWidget(inner, c, env) },
					func(dst *ggui.Canvas, r ggui.Rect) {
						dst.Layer(ggui.LayerOptions{Fade: 0.3}, func(layer *ggui.Canvas) {
							layer.Paint(inner, r)
						})
					},
				)
			},
		},
		{
			name: "clip_round_rect",
			wrap: func(inner ggui.Widget) ggui.Widget {
				return ggui.FromFuncs(
					func(c ggui.Constraints, env ggui.Env) ggui.Size { return ggui.MeasureWidget(inner, c, env) },
					func(dst *ggui.Canvas, r ggui.Rect) {
						dst.ClipRoundRect(r, 8, func(clipped *ggui.Canvas) {
							clipped.Paint(inner, r)
						})
					},
				)
			},
		},
		{
			name: "transform",
			wrap: func(inner ggui.Widget) ggui.Widget {
				return ggui.FromFuncs(
					func(c ggui.Constraints, env ggui.Env) ggui.Size { return ggui.MeasureWidget(inner, c, env) },
					func(dst *ggui.Canvas, r ggui.Rect) {
						dst.Transform((ggui.Affine{}).Scale(1.2, 1.2), func(tr *ggui.Canvas) {
							tr.Paint(inner, r)
						})
					},
				)
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := ggui.NewWindowProbe(func() ggui.Widget {
				return tc.wrap(ui.Spinner().Size(24))
			}, ggui.Sz(80, 80))
			defer p.Close()

			var latest []ggui.MotionLayer
			p.SetMotionHook(func(loops []ggui.MotionLayer) bool {
				latest = slices.Clone(loops)
				return true
			})

			fr := p.Step(0)
			if len(latest) != 0 {
				t.Fatalf("%s registered %d NativeLoops, want 0 (GPU fallback)", tc.name, len(latest))
			}
			if fr.Wake.IsZero() {
				t.Fatalf("%s GPU fallback did not schedule Paced wake", tc.name)
			}
		})
	}
}

func TestNativeLoopZOrderOcclusionFallbackAndRePromotion(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	defer ggui.SetClock(func() time.Time { return now })()

	covered := ggui.State(false)
	spinner := ui.Spinner().Size(24)
	p := ggui.NewWindowProbe(func() ggui.Widget {
		return ggui.FromFuncs(
			func(c ggui.Constraints, env ggui.Env) ggui.Size {
				spinner.Layout(ggui.Loose(c.Max()), env)
				return c.Max()
			},
			func(dst *ggui.Canvas, r ggui.Rect) {
				dst.Paint(spinner, ggui.Rct(ggui.Pt(10, 10), ggui.Sz(24, 24)))
				if reactive.Get(covered) {
					// A popup/toast painted later overlapping the spinner.
					dst.FillRect(ggui.Rct(ggui.Pt(20, 10), ggui.Sz(60, 40)), color.NRGBA{R: 30, G: 30, B: 30, A: 240})
				}
			},
		)
	}, ggui.Sz(120, 80))
	defer p.Close()

	var latest []ggui.MotionLayer
	p.SetMotionHook(func(loops []ggui.MotionLayer) bool {
		latest = slices.Clone(loops)
		return true
	})

	// 1. Uncovered: promoted to CA, 0 fps idle.
	fr := p.Step(0)
	if len(latest) != 1 || fr.Next || !fr.Wake.IsZero() {
		t.Fatalf("uncovered: loops=%d Next=%v Wake=%v, want 1 loop and idle", len(latest), fr.Next, fr.Wake)
	}

	// 2. Popup opens over spinner: immediately falls back on THIS frame with zero CA loop and Paced wake.
	reactive.Set(covered, true)
	fr = p.Step(16 * time.Millisecond)
	if len(latest) != 0 {
		t.Fatalf("when covered: loops=%d, want 0 (must not bleed above popup)", len(latest))
	}
	if fr.Wake.IsZero() {
		t.Fatal("when covered: GPU fallback did not schedule Paced wake")
	}

	// 3. Popup stays open: remains on GPU fallback.
	fr = p.Step(40 * time.Millisecond)
	if len(latest) != 0 || fr.Wake.IsZero() {
		t.Fatalf("while still covered: loops=%d Wake=%v, want 0 loops and Paced wake", len(latest), fr.Wake)
	}

	// 4. Popup closes: watch clears cover, next paced tick re-promotes back to CA (0 fps idle).
	reactive.Set(covered, false)
	fr = p.Step(16 * time.Millisecond)
	if !fr.Wake.IsZero() {
		fr = p.Step(fr.Wake.Sub(fr.At))
	}
	if len(latest) != 1 || fr.Next || !fr.Wake.IsZero() {
		t.Fatalf("after popup closed: loops=%d Next=%v Wake=%v, want 1 loop and idle", len(latest), fr.Next, fr.Wake)
	}
}

func TestNativeLoopRetainedAcrossPartialFrames(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	defer ggui.SetClock(func() time.Time { return now })()

	spinner := ui.Spinner().Size(24)
	mover := ggui.FromFuncs(
		func(c ggui.Constraints, _ ggui.Env) ggui.Size { return ggui.Sz(20, 20) },
		func(dst *ggui.Canvas, r ggui.Rect) {
			_ = ggui.Paced(50 * time.Millisecond)
			dst.FillRect(r, color.NRGBA{R: 200, G: 50, B: 50, A: 255})
		},
	)
	p := ggui.NewWindowProbe(func() ggui.Widget {
		return ggui.FromFuncs(
			func(c ggui.Constraints, env ggui.Env) ggui.Size {
				spinner.Layout(ggui.Loose(c.Max()), env)
				ggui.MeasureWidget(mover, ggui.Loose(c.Max()), env)
				return c.Max()
			},
			func(dst *ggui.Canvas, r ggui.Rect) {
				dst.Paint(spinner, ggui.Rct(ggui.Pt(8, 8), ggui.Sz(24, 24)))
				dst.Paint(mover, ggui.Rct(ggui.Pt(160, 8), ggui.Sz(20, 20)))
			},
		)
	}, ggui.Sz(220, 60))
	defer p.Close()

	var latest []ggui.MotionLayer
	p.SetMotionHook(func(loops []ggui.MotionLayer) bool {
		latest = slices.Clone(loops)
		return true
	})

	// Whole frame registers spinner's NativeLoop.
	fr1 := p.Step(0)
	if len(latest) != 1 {
		t.Fatalf("whole frame: loops=%d, want 1", len(latest))
	}
	if fr1.Wake.IsZero() {
		t.Fatal("mover did not schedule partial wake")
	}

	// Partial frame repaints only mover on the right; untouched spinner's NativeLoop must remain active!
	fr2 := p.Step(fr1.Wake.Sub(fr1.At))
	if fr2.Painted != ggui.FramePartial {
		t.Fatalf("frame 2 painted %v, want partial", fr2.Painted)
	}
	if len(latest) != 1 {
		t.Fatalf("partial frame dropped untouched spinner's NativeLoop: got %d, want 1", len(latest))
	}
	// Unclipped Spinner must leave Clip empty so rotation/hop is not truncated to Bounds.
	if !latest[0].Clip.Empty() {
		t.Fatalf("unclipped spinner Clip = %v, want empty", latest[0].Clip)
	}
}

func TestNativeLoopLayoutClipAndReactiveIDStability(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	defer ggui.SetClock(func() time.Time { return now })()

	tick := ggui.State(0)
	p := ggui.NewWindowProbe(func() ggui.Widget {
		return ggui.Reactive(func() ggui.Widget {
			_ = reactive.Get(tick)
			sp := ui.Spinner().Size(24)
			return ggui.FromFuncs(
				func(c ggui.Constraints, env ggui.Env) ggui.Size {
					sp.Layout(ggui.Loose(c.Max()), env)
					return c.Max()
				},
				func(dst *ggui.Canvas, r ggui.Rect) {
					// Enclosing clip (100x80) larger than spinner (24x24).
					dst.Clip(ggui.Rct(ggui.Pt(4, 4), ggui.Sz(100, 80))).Paint(sp, ggui.Rct(ggui.Pt(10, 10), ggui.Sz(24, 24)))
				},
			)
		})
	}, ggui.Sz(160, 120))
	defer p.Close()

	var latest []ggui.MotionLayer
	p.SetMotionHook(func(loops []ggui.MotionLayer) bool {
		latest = slices.Clone(loops)
		return true
	})

	p.Step(0)
	if len(latest) != 1 {
		t.Fatalf("frame 1 loops = %d, want 1", len(latest))
	}
	firstID := latest[0].ID
	if latest[0].Clip.Dx() != 100 || latest[0].Clip.Dy() != 80 {
		t.Fatalf("clipped spinner Clip = %v, want 100x80 enclosing clip (not 24x24 bounds)", latest[0].Clip)
	}

	// Reactive rebuild creates a fresh SpinnerWidget instance; retained slot must preserve ID.
	reactive.Set(tick, 1)
	p.Step(16 * time.Millisecond)
	if len(latest) != 1 || latest[0].ID != firstID {
		t.Fatalf("reactive rebuild changed loop ID: got %v, want %d", latest, firstID)
	}
}

// A list that fades its ends draws through a layer, but between the ends
// the layer shows what was drawn as it was: a loop wholly there goes to
// the compositor, and one in a faded end, where the fade must touch it,
// is painted by the window where the compositor cannot fade a clip.
func TestNativeLoopThroughTheClearMiddleOfFadedEdges(t *testing.T) {
	for _, tc := range []struct {
		name    string
		top     float64 // where the skeleton sits in a 200-high list fading 40 at each end
		clipped bool    // painted through a Clip within the fade, as a scroll's rows are
		loops   int
	}{
		{"middle", 80, false, 1},
		{"middle_under_a_clip", 80, true, 1},
		{"faded_end", 170, false, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := ggui.NewWindowProbe(func() ggui.Widget {
				var inner ggui.Widget = widget.Align(widget.Padding(ui.Skeleton(80, 16), tc.top, 0, 0, 10)).At(0, 0)
				if tc.clipped {
					child := inner
					inner = ggui.FromFuncs(
						func(c ggui.Constraints, env ggui.Env) ggui.Size { return ggui.MeasureWidget(child, c, env) },
						func(dst *ggui.Canvas, r ggui.Rect) { dst.Clip(r).Paint(child, r) },
					)
				}
				return widget.FadeEdges(inner, 40, 0)
			}, ggui.Sz(200, 200))
			defer p.Close()
			var latest []ggui.MotionLayer
			p.SetMotionHook(func(loops []ggui.MotionLayer) bool {
				latest = slices.Clone(loops)
				return true
			})
			p.SetMotionCaps(ggui.MotionCaps{Tracks: true, Frames: true})
			fr := p.Step(0)
			if len(latest) != tc.loops {
				t.Fatalf("%d loops, want %d", len(latest), tc.loops)
			}
			if tc.loops == 1 && (fr.Next || !fr.Wake.IsZero()) {
				t.Fatalf("a loop in the clear middle asked Next=%v Wake=%v, want no frames", fr.Next, fr.Wake)
			}
			if tc.loops == 0 && !fr.Next && fr.Wake.IsZero() {
				t.Fatal("a loop in a faded end asked for no frames: it would not move")
			}
		})
	}
}

// A compositor that fades a layer's clip takes a loop in a faded end too:
// clipped to the list and faded at its ends as the frames fade what is
// painted there. A clip that cuts into a fade short of its edge would start
// the compositor's fade from the cut, so that loop is still painted.
func TestNativeLoopInAFadedEndFadesInTheCompositor(t *testing.T) {
	for _, tc := range []struct {
		name  string
		cut   float64 // the list's rows clipped this far above its foot, 0 for none
		loops int
	}{
		{"faded_end", 0, 1},
		{"cut_short_of_the_foot", 20, 0},
		{"cut_past_the_fade", 60, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			top := 170.0 // in the fade at the foot
			if tc.cut >= 40 {
				top = 10 // in the fade at the top, the foot's cut away
			}
			p := ggui.NewWindowProbe(func() ggui.Widget {
				child := widget.Align(widget.Padding(ui.Skeleton(80, 16), top, 0, 0, 10)).At(0, 0)
				inner := ggui.FromFuncs(
					func(c ggui.Constraints, env ggui.Env) ggui.Size { return child.Layout(c, env) },
					func(dst *ggui.Canvas, r ggui.Rect) {
						r.Size.H -= tc.cut
						dst.Clip(r).Paint(child, ggui.Rct(r.Origin, ggui.Sz(r.Size.W, r.Size.H+tc.cut)))
					},
				)
				return widget.FadeEdges(inner, 40, 0)
			}, ggui.Sz(200, 200))
			defer p.Close()
			var latest []ggui.MotionLayer
			p.SetMotionHook(func(loops []ggui.MotionLayer) bool {
				latest = slices.Clone(loops)
				return true
			})
			p.SetMotionCaps(ggui.MotionCaps{Tracks: true, Frames: true, ClipFade: true})
			p.Step(0)
			if len(latest) != tc.loops {
				t.Fatalf("%d loops, want %d", len(latest), tc.loops)
			}
			if tc.loops == 0 {
				return
			}
			l := latest[0]
			scale := float32(l.Scale)
			want := ggui.MotionInsets{Top: 40 * scale, Bottom: 40 * scale}
			if tc.cut > 0 {
				want.Bottom = 0
			}
			if l.ClipFade != want || l.Clip.Min.Y != 0 || l.Clip.Max.Y != int(float32(200-tc.cut)*scale) {
				t.Fatalf("clip %v faded %+v, want the list's faded %+v", l.Clip, l.ClipFade, want)
			}
		})
	}
}

func TestNativeLoopCoveredByTextAndRichTextWidgets(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	defer ggui.SetClock(func() time.Time { return now })()

	cases := []struct {
		name  string
		label func() ggui.Widget
		spot  ggui.Rect
		at    ggui.Rect
		cover bool
	}{
		{"Text_over_spinner", func() ggui.Widget { return widget.Text("Busy label") }, ggui.Rct(ggui.Pt(10, 10), ggui.Sz(24, 24)), ggui.Rct(ggui.Pt(8, 12), ggui.Sz(120, 24)), true},
		{"Text_beside_spinner", func() ggui.Widget { return widget.Text("Hi") }, ggui.Rct(ggui.Pt(90, 10), ggui.Sz(24, 24)), ggui.Rct(ggui.Pt(0, 12), ggui.Sz(120, 24)), false},
		{"Text_bidi_over_spinner", func() ggui.Widget { return widget.Text("שלום Busy") }, ggui.Rct(ggui.Pt(10, 10), ggui.Sz(24, 24)), ggui.Rct(ggui.Pt(8, 12), ggui.Sz(120, 24)), true},
		{"Text_outlined_over_spinner", func() ggui.Widget { return widget.Text("Busy").Outline(1, color.Black) }, ggui.Rct(ggui.Pt(10, 10), ggui.Sz(24, 24)), ggui.Rct(ggui.Pt(8, 12), ggui.Sz(120, 24)), true},
		{"Text_shadow_overhang_over_spinner", func() ggui.Widget {
			return widget.Text("Hi").Shadow(ggui.ShadowStyle{Offset: ggui.Pt(25, 0), Blur: 4, Color: color.Black})
		}, ggui.Rct(ggui.Pt(30, 10), ggui.Sz(24, 24)), ggui.Rct(ggui.Pt(0, 12), ggui.Sz(120, 24)), true},
		{"RichText_over_spinner", func() ggui.Widget { return widget.RichText(widget.Span("Busy rich")) }, ggui.Rct(ggui.Pt(10, 10), ggui.Sz(24, 24)), ggui.Rct(ggui.Pt(8, 12), ggui.Sz(120, 24)), true},
		{"RichText_transparent_over_spinner", func() ggui.Widget {
			return widget.RichText(widget.Span("Busy hidden").Color(color.Transparent))
		}, ggui.Rct(ggui.Pt(10, 10), ggui.Sz(24, 24)), ggui.Rct(ggui.Pt(8, 12), ggui.Sz(120, 24)), false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			spinner := ui.Spinner().Size(24)
			lbl := tc.label()
			p := ggui.NewWindowProbe(func() ggui.Widget {
				return ggui.FromFuncs(
					func(c ggui.Constraints, env ggui.Env) ggui.Size {
						spinner.Layout(ggui.Loose(c.Max()), env)
						ggui.MeasureWidget(lbl, ggui.Loose(tc.at.Size), env)
						return c.Max()
					},
					func(dst *ggui.Canvas, _ ggui.Rect) {
						dst.Paint(spinner, tc.spot)
						dst.Paint(lbl, tc.at)
					},
				)
			}, ggui.Sz(140, 60))
			defer p.Close()

			var latest []ggui.MotionLayer
			p.SetMotionHook(func(loops []ggui.MotionLayer) bool {
				latest = slices.Clone(loops)
				return true
			})

			fr := p.Step(0)
			if tc.cover {
				if len(latest) != 0 || fr.Wake.IsZero() {
					t.Fatalf("%s: loops=%d Wake=%v, want 0 loops (GPU fallback)", tc.name, len(latest), fr.Wake)
				}
			} else {
				if len(latest) != 1 || fr.Next || !fr.Wake.IsZero() {
					t.Fatalf("%s: loops=%d Next=%v Wake=%v, want 1 loop and idle", tc.name, len(latest), fr.Next, fr.Wake)
				}
			}
		})
	}
}
