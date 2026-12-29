package ggui

import (
	"image/color"
	"testing"
)

// --- Item 8: Partial paint overlay queue reuse ---

func BenchmarkPaintDamageOverlays(b *testing.B) {
	for _, tc := range []struct {
		name    string
		regions int
		dups    bool
	}{
		{"regions=1", 1, false},
		{"regions=6", 6, false},
		{"regions=6_shared_anchor", 6, true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			ovFn := func(dst *Canvas) {
				dst.FillRect(Rct(Pt(10, 10), Sz(10, 10)), color.RGBA{G: 200, A: 255})
			}
			ovFn2 := func(dst *Canvas) {
				dst.FillRect(Rct(Pt(30, 10), Sz(10, 10)), color.RGBA{B: 200, A: 255})
			}
			// Anchor covers the top strip so multiple damage regions repaint it and
			// queue the same overlay repeatedly before deduplication.
			p := NewWindowProbe(func() Widget {
				return FromFuncs(
					func(c Constraints, _ Env) Size { return c.Max() },
					func(dst *Canvas, r Rect) {
						dst.Overlay(ovFn)
						if tc.dups {
							dst.Overlay(ovFn2)
						}
					},
				)
			}, Sz(600, 400))
			defer p.Close()

			p.Step(0)
			if len(p.w.shown) == 0 {
				b.Fatal("expected initial whole frame to record shown overlays")
			}

			var damage []Rect
			if tc.regions == 1 {
				damage = []Rect{Rct(Pt(0, 0), Sz(60, 60))}
			} else {
				// 6 disjoint regions that together cover both overlays at (10,10,10,10) and (30,10,10,10).
				damage = []Rect{
					Rct(Pt(0, 0), Sz(25, 30)),
					Rct(Pt(26, 0), Sz(25, 30)),
					Rct(Pt(80, 0), Sz(20, 20)),
					Rct(Pt(140, 0), Sz(20, 20)),
					Rct(Pt(200, 0), Sz(20, 20)),
					Rct(Pt(260, 0), Sz(20, 20)),
				}
			}

			w := p.w
			setRunning(&w.frameLoop)
			w.aim(p.screen)

			runOnce := func() {
				f := w.beginPaint(&w.canvas)
				f.partial, f.regions = true, damage
				changed := w.paintDamage(f, damage, color.Black)
				f.partial, f.regions = false, nil
				endPaint(f)
				if changed {
					b.Fatal("paintDamage unexpectedly requested whole repaint")
				}
			}
			// Warm up once.
			runOnce()

			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				runOnce()
			}
		})
	}
}
