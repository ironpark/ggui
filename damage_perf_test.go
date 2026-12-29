package ggui

import (
	"image"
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

// --- Item 9: Physical rect reuse in withReads & forgetReads ---

func BenchmarkWithReads(b *testing.B) {
	window := Rct(Pt(0, 0), Sz(800, 600))
	makeRegions := func(k int) []Rect {
		rs := make([]Rect, k)
		for i := range k {
			rs[i] = Rct(Pt(float64(i*100+10), 10), Sz(30, 30))
		}
		return rs
	}

	b.Run("reads=0_regions=6", func(b *testing.B) {
		var w Window
		w.canvas.scale = 1.5
		w.motionSize = image.Pt(1200, 900)
		now := makeRegions(6)
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			_ = w.withReads(now, window)
		}
	})

	b.Run("reads=16_regions=6_nohit", func(b *testing.B) {
		var w Window
		w.canvas.scale = 1.5
		w.motionSize = image.Pt(1200, 900)
		f := w.canvas.fs()
		for i := range 16 {
			f.reads = append(f.reads, image.Rect(i*60, 300, i*60+45, 360))
		}
		now := makeRegions(6)
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			_ = w.withReads(now, window)
		}
	})

	b.Run("reads=16_regions=6_chained", func(b *testing.B) {
		var w Window
		w.canvas.scale = 1.5
		w.motionSize = image.Pt(1200, 900)
		f := w.canvas.fs()
		// 4 chained overlapping blur reads starting from (15, 15) in physical coords,
		// plus 12 distant non-overlapping blur reads.
		f.reads = append(f.reads,
			image.Rect(40, 15, 110, 80),
			image.Rect(100, 15, 170, 80),
			image.Rect(160, 15, 230, 80),
			image.Rect(220, 15, 290, 80),
		)
		for i := range 12 {
			f.reads = append(f.reads, image.Rect(i*80, 400, i*80+60, 460))
		}
		now := makeRegions(6)
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			_ = w.withReads(now, window)
		}
	})
}

func BenchmarkForgetReads(b *testing.B) {
	bounds := image.Rect(0, 0, 1200, 900)
	damage := make([]Rect, 6)
	for i := range 6 {
		damage[i] = Rct(Pt(float64(i*100+10), 10), Sz(30, 30))
	}

	b.Run("reads=0_regions=6", func(b *testing.B) {
		var w Window
		w.canvas.scale = 1.5
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			w.forgetReads(damage, bounds)
		}
	})

	b.Run("reads=16_regions=6_keep", func(b *testing.B) {
		var w Window
		w.canvas.scale = 1.5
		f := w.canvas.fs()
		for i := range 16 {
			f.reads = append(f.reads, image.Rect(i*60, 300, i*60+45, 360))
		}
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			w.forgetReads(damage, bounds)
		}
	})

	b.Run("reads=32_regions=6_drop_half", func(b *testing.B) {
		var w Window
		w.canvas.scale = 1.5
		f := w.canvas.fs()
		tmpl := make([]image.Rectangle, 0, 32)
		for i := range 16 {
			// Inside damage[i%6] in physical coords (scale=1.5).
			d := damage[i%6]
			px := w.canvas.physical(d)
			tmpl = append(tmpl, image.Rect(px.Min.X+1, px.Min.Y+1, px.Max.X-1, px.Max.Y-1))
		}
		for i := range 16 {
			// Outside damage.
			tmpl = append(tmpl, image.Rect(i*60, 400, i*60+45, 460))
		}
		f.reads = make([]image.Rectangle, len(tmpl))
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			f.reads = append(f.reads[:0], tmpl...)
			w.forgetReads(damage, bounds)
		}
	})
}
