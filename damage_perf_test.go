package ggui

import (
	"fmt"
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/ironpark/ggui/internal/reactive"
)

// --- Item 3: Paint-dep BVH reuse across partial paints ---

func BenchmarkPaintDepPartialCycle(b *testing.B) {
	window := Rct(Pt(0, 0), Sz(4000, 4000))
	for _, n := range []int{32, 200, 2000} {
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			sources := make([]*StateValue[int], n)
			rects := make([]Rect, n)
			var l frameLoop
			for i := range n {
				sources[i] = State(i)
				col := i % 50
				row := i / 50
				rects[i] = Rct(Pt(float64(col*20), float64(row*20)), Sz(10, 10))
				l.recordPaintDep(rects[i], sources[i], 1, true)
			}
			damage := []Rect{rects[0]}
			// Warm up initial BVH build.
			l.markForgottenPaintDeps(damage, window)
			l.recordPaintDep(rects[0], sources[0], 2, true)
			l.sweepForgottenPaintDeps()
			buildsBefore := l.paintDepBVHBuilds
			ver := uint64(3)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				l.markForgottenPaintDeps(damage, window)
				l.recordPaintDep(rects[0], sources[0], ver, true)
				l.sweepForgottenPaintDeps()
				ver++
			}
			b.ReportMetric(float64(l.paintDepBVHBuilds-buildsBefore), "bvh-rebuilds")
		})
	}
}

func BenchmarkPaintDepPartialCycleWithOffWindow(b *testing.B) {
	window := Rct(Pt(0, 0), Sz(4000, 4000))
	for _, n := range []int{200, 2000} {
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			sources := make([]*StateValue[int], n)
			rects := make([]Rect, n)
			var l frameLoop
			for i := range n {
				sources[i] = State(i)
				col := i % 50
				row := i / 50
				rects[i] = Rct(Pt(float64(col*20), float64(row*20)), Sz(10, 10))
				l.recordPaintDep(rects[i], sources[i], 1, true)
			}
			offSig := State(999)
			l.recordPaintDep(Rct(Pt(10, 5000), Sz(20, 20)), offSig, 1, true)
			l.recordPaintDep(Rct(Pt(80, 5000), Sz(20, 20)), offSig, 1, true)

			damage := []Rect{rects[0]}
			l.markForgottenPaintDeps(damage, window)
			l.recordPaintDep(rects[0], sources[0], 2, true)
			l.sweepForgottenPaintDeps()
			buildsBefore := l.paintDepBVHBuilds
			ver := uint64(3)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				l.markForgottenPaintDeps(damage, window)
				l.recordPaintDep(rects[0], sources[0], ver, true)
				l.sweepForgottenPaintDeps()
				ver++
			}
			b.ReportMetric(float64(l.paintDepBVHBuilds-buildsBefore), "bvh-rebuilds")
		})
	}
}

func BenchmarkWindowPartialPaintDeps(b *testing.B) {
	for _, n := range []int{32, 200, 2000} {
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			sources := make([]*StateValue[int], n)
			rects := make([]Rect, n)
			for i := range n {
				sources[i] = State(i)
				col := i % 50
				row := i / 50
				rects[i] = Rct(Pt(float64(col*16), float64(row*16)), Sz(8, 8))
			}
			p := NewWindowProbe(func() Widget {
				return FromFuncs(
					func(c Constraints, _ Env) Size { return c.Max() },
					func(dst *Canvas, _ Rect) {
						f := dst.fs()
						if f.partial {
							// Paint only the changing widget when inside damage.
							var v int
							reactive.Measure(func(dep reactive.LayoutSource, _ uint64) {
								dst.RecordPaintRead(rects[0], dep)
							}, func() { v = reactive.Get(sources[0]) })
							dst.FillRect(rects[0], color.RGBA{R: uint8(v), A: 255})
							return
						}
						for i := range n {
							dst.RecordPaintRead(rects[i], sources[i])
						}
						dst.FillRect(rects[0], color.RGBA{R: 1, A: 255})
					},
				)
			}, Sz(800, 800))
			defer p.Close()

			p.Step(0)
			// Warm up first partial frame.
			reactive.Set(sources[0], 1)
			fr := p.Step(16 * time.Millisecond)
			if fr.Painted != FramePartial {
				b.Fatalf("warmup painted %v, want FramePartial", fr.Painted)
			}

			step := 2
			buildsBefore := p.w.paintDepBVHBuilds
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				reactive.Set(sources[0], step)
				step++
				fr = p.Step(16 * time.Millisecond)
				if fr.Painted != FramePartial {
					b.Fatalf("step=%d painted %v, want FramePartial", step-1, fr.Painted)
				}
			}
			b.ReportMetric(float64(p.w.paintDepBVHBuilds-buildsBefore), "bvh-rebuilds")
		})
	}
}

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

// --- Item 3 unit tests ---

func assertPaintDepIdxSync(t *testing.T, l *frameLoop) {
	t.Helper()
	if len(l.paintDepIdx) == 0 {
		return
	}
	if len(l.paintDepIdx) != len(l.paintDeps) {
		t.Fatalf("paintDepIdx len=%d != paintDeps len=%d", len(l.paintDepIdx), len(l.paintDeps))
	}
	for i, dep := range l.paintDeps {
		got, ok := l.paintDepIdx[paintDepKey{src: dep.src, bounds: rectBitsKey(dep.bounds)}]
		if !ok || got != i {
			t.Fatalf("paintDepIdx out of sync at %d: ok=%v got=%d", i, ok, got)
		}
	}
}

func assertNoPendingPaintDeps(t *testing.T, l *frameLoop) {
	t.Helper()
	if len(l.paintDepPending) != 0 {
		t.Fatalf("paintDepPending len=%d, want 0", len(l.paintDepPending))
	}
	for i, dep := range l.paintDeps {
		if dep.pendingForget {
			t.Fatalf("paintDeps[%d] still has pendingForget=true", i)
		}
	}
}

func TestPaintDepBVHReuseAcrossMarkRecordSweep(t *testing.T) {
	t.Parallel()
	window := Rct(Pt(0, 0), Sz(4000, 4000))
	for _, n := range []int{32, 200, 2000} {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			sources := make([]*StateValue[int], n)
			rects := make([]Rect, n)
			var l frameLoop
			for i := range n {
				sources[i] = State(i)
				col := i % 50
				row := i / 50
				rects[i] = Rct(Pt(float64(col*20), float64(row*20)), Sz(10, 10))
				l.recordPaintDep(rects[i], sources[i], sources[i].LayoutVersion(), true)
			}
			damage := []Rect{rects[0]}
			for step := 1; step <= 20; step++ {
				reactive.Set(sources[0], n+step)
				l.paintDirty = false
				l.paintDamages = l.paintDamages[:0]
				if !l.checkPaintDeps() {
					t.Fatalf("step %d: checkPaintDeps returned false", step)
				}
				if len(l.paintDamages) != 1 || l.paintDamages[0] != rects[0] {
					t.Fatalf("step %d: paintDamages = %v, want [%v]", step, l.paintDamages, rects[0])
				}
				l.commitPaintDepVersions()
				l.paintDirty = false
				if l.checkPaintDeps() {
					t.Fatalf("step %d: checkPaintDeps remained dirty after commitPaintDepVersions", step)
				}

				l.markForgottenPaintDeps(damage, window)
				l.recordPaintDep(rects[0], sources[0], sources[0].LayoutVersion(), true)
				l.sweepForgottenPaintDeps()

				if !l.paintDepBVHValid {
					t.Fatalf("step %d: paintDepBVHValid became false", step)
				}
				if l.paintDepBVHBuilds != 1 {
					t.Fatalf("step %d: paintDepBVHBuilds = %d, want 1", step, l.paintDepBVHBuilds)
				}
				if len(l.paintDeps) != n {
					t.Fatalf("step %d: len(paintDeps) = %d, want %d", step, len(l.paintDeps), n)
				}
				assertNoPendingPaintDeps(t, &l)
				assertPaintDepIdxSync(t, &l)
			}
		})
	}
}

func TestPaintDepPureTransitionAndEmptyBounds(t *testing.T) {
	t.Parallel()
	const n = 48
	window := Rct(Pt(0, 0), Sz(1000, 1000))
	sources := make([]*StateValue[int], n)
	rects := make([]Rect, n)
	var l frameLoop
	for i := range n {
		sources[i] = State(i)
		rects[i] = Rct(Pt(float64(i*15), 10), Sz(10, 10))
		l.recordPaintDep(rects[i], sources[i], sources[i].LayoutVersion(), true)
	}
	emptySrc := State(100)
	l.recordPaintDep(Rct(Pt(5, 5), Sz(0, 10)), emptySrc, emptySrc.LayoutVersion(), true)

	// Build BVH once via initial mark/record/sweep.
	l.markForgottenPaintDeps([]Rect{rects[0]}, window)
	l.recordPaintDep(rects[0], sources[0], sources[0].LayoutVersion(), true)
	l.sweepForgottenPaintDeps()
	if !l.paintDepBVHValid || l.paintDepBVHBuilds != 1 {
		t.Fatalf("initial BVH valid=%v builds=%d, want true, 1", l.paintDepBVHValid, l.paintDepBVHBuilds)
	}

	// Updating version of an empty-bounds dep keeps BVH valid and builds == 1.
	l.recordPaintDep(Rct(Pt(99, 99), Sz(-5, 0)), emptySrc, emptySrc.LayoutVersion()+1, true)
	if !l.paintDepBVHValid || l.paintDepBVHBuilds != 1 {
		t.Fatalf("empty-bounds version update invalidated BVH: valid=%v builds=%d", l.paintDepBVHValid, l.paintDepBVHBuilds)
	}

	// Pure -> impure transition on dep[5] updates BVH in place (EmptyBox) without full rebuild.
	l.recordPaintDep(rects[5], sources[5], sources[5].LayoutVersion(), false)
	if l.paintDeps[5].pure {
		t.Fatal("dep[5] stayed pure after pure=false")
	}
	if !l.paintDepBVHValid || l.paintDepBVHBuilds != 1 {
		t.Fatalf("pure->impure triggered rebuild: valid=%v builds=%d", l.paintDepBVHValid, l.paintDepBVHBuilds)
	}
	// Impure is sticky even if recorded pure=true again.
	l.recordPaintDep(rects[5], sources[5], sources[5].LayoutVersion(), true)
	if l.paintDeps[5].pure {
		t.Fatal("dep[5] reverted from impure to pure")
	}

	// Impure dep[5] must NOT be forgotten even when damage holds rects[5].
	l.markForgottenPaintDeps([]Rect{rects[5]}, window)
	assertNoPendingPaintDeps(t, &l)
	l.sweepForgottenPaintDeps()
	if l.paintDepBVHBuilds != 1 {
		t.Fatalf("unexpected rebuild after impure query: builds=%d", l.paintDepBVHBuilds)
	}

	// Mutating sources[5] must now return false from checkPaintDeps (requires whole repaint).
	reactive.Set(sources[5], 999)
	l.paintDirty = false
	l.paintDamages = l.paintDamages[:0]
	if l.checkPaintDeps() {
		t.Fatal("checkPaintDeps returned true for mutated impure dep")
	}
}

func TestPaintDepConditionalReadRemovedAndWindowResize(t *testing.T) {
	t.Parallel()
	window := Rct(Pt(0, 0), Sz(1000, 1000))
	for _, n := range []int{16, 64} {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			sources := make([]*StateValue[int], n)
			rects := make([]Rect, n)
			var l frameLoop
			for i := range n {
				sources[i] = State(i)
				rects[i] = Rct(Pt(float64(i*12), 10), Sz(10, 10))
				l.recordPaintDep(rects[i], sources[i], sources[i].LayoutVersion(), true)
			}
			// Cover rects[4] and rects[5]; re-record rects[4] and add a new dep,
			// but drop conditional read rects[5].
			cover := []Rect{Rct(Pt(4*12, 0), Sz(24, 30))}
			l.markForgottenPaintDeps(cover, window)
			l.recordPaintDep(rects[4], sources[4], sources[4].LayoutVersion(), true)
			extraSrc := State(777)
			extraRect := Rct(Pt(800, 800), Sz(10, 10))
			l.recordPaintDep(extraRect, extraSrc, extraSrc.LayoutVersion(), true)
			l.sweepForgottenPaintDeps()

			assertNoPendingPaintDeps(t, &l)
			assertPaintDepIdxSync(t, &l)
			if len(l.paintDeps) != n { // -1 dropped (rects[5]), +1 added (extraSrc)
				t.Fatalf("len(paintDeps)=%d, want %d", len(l.paintDeps), n)
			}
			// Mutating dropped sources[5] must NOT trigger paintDirty.
			reactive.Set(sources[5], 999)
			l.paintDirty = false
			l.paintDamages = l.paintDamages[:0]
			if l.checkPaintDeps() {
				t.Fatalf("removed conditional dep sources[5] still triggered checkPaintDeps")
			}
			// Mutating surviving sources[4] and extraSrc must still trigger damage.
			reactive.Set(sources[4], 888)
			reactive.Set(extraSrc, 778)
			l.paintDirty = false
			l.paintDamages = l.paintDamages[:0]
			if !l.checkPaintDeps() || len(l.paintDamages) != 2 {
				t.Fatalf("expected 2 damages for surviving + new dep, got dirty=%v damages=%v", l.paintDirty, l.paintDamages)
			}
		})
	}

	// Window resize shrinks window so previously visible deps become off-window
	// and collapse safely while rebuilding the BVH for the new window.
	t.Run("window_resize_collapses_and_rebuilds", func(t *testing.T) {
		const n = 64
		sources := make([]*StateValue[int], n)
		rects := make([]Rect, n)
		var l frameLoop
		for i := range n {
			sources[i] = State(i)
			rects[i] = Rct(Pt(float64(i*15), 10), Sz(10, 10))
			l.recordPaintDep(rects[i], sources[i], sources[i].LayoutVersion(), true)
		}
		bigWin := Rct(Pt(0, 0), Sz(2000, 200))
		l.markForgottenPaintDeps([]Rect{rects[0]}, bigWin)
		l.recordPaintDep(rects[0], sources[0], sources[0].LayoutVersion(), true)
		l.sweepForgottenPaintDeps()
		if l.paintDepBVHBuilds != 1 {
			t.Fatalf("builds=%d, want 1", l.paintDepBVHBuilds)
		}

		smallWin := Rct(Pt(0, 0), Sz(600, 200)) // deps with x >= 600 (i >= 40) are now off-window
		l.markForgottenPaintDeps([]Rect{rects[0]}, smallWin)
		l.recordPaintDep(rects[0], sources[0], sources[0].LayoutVersion(), true)
		l.sweepForgottenPaintDeps()
		if !l.paintDepBVHValid || l.paintDepBVHWindow != smallWin || l.paintDepBVHBuilds != 2 {
			t.Fatalf("after resize: valid=%v win=%v builds=%d", l.paintDepBVHValid, l.paintDepBVHWindow, l.paintDepBVHBuilds)
		}
		assertPaintDepIdxSync(t, &l)
		// Mutating newly off-window source 50 must produce 0 damage (collapsed to Rect{}).
		reactive.Set(sources[50], 5000)
		l.paintDirty = false
		l.paintDamages = l.paintDamages[:0]
		if !l.checkPaintDeps() || len(l.paintDamages) != 0 {
			t.Fatalf("off-window after resize: dirty=%v damages=%v, want true []", l.paintDirty, l.paintDamages)
		}
	})
}

func TestPaintDepOffWindowCollapsePreservesBVHAndThresholdDrop(t *testing.T) {
	t.Parallel()
	window := Rct(Pt(0, 0), Sz(800, 200))

	t.Run("stays_above_threshold_and_reuses_bvh", func(t *testing.T) {
		const n = 48
		sources := make([]*StateValue[int], n)
		rects := make([]Rect, n)
		var l frameLoop
		for i := range n {
			sources[i] = State(i)
			rects[i] = Rct(Pt(float64(i*15), 10), Sz(10, 10))
			l.recordPaintDep(rects[i], sources[i], sources[i].LayoutVersion(), true)
		}
		off1, off2 := State(1000), State(2000)
		l.recordPaintDep(Rct(Pt(10, 400), Sz(20, 20)), off1, off1.LayoutVersion(), true)
		l.recordPaintDep(Rct(Pt(60, 500), Sz(20, 20)), off1, off1.LayoutVersion(), true) // dup source
		l.recordPaintDep(Rct(Pt(10, 600), Sz(20, 20)), off2, off2.LayoutVersion(), true)

		for range 10 {
			l.markForgottenPaintDeps([]Rect{rects[0]}, window)
			l.recordPaintDep(rects[0], sources[0], sources[0].LayoutVersion(), true)
			l.sweepForgottenPaintDeps()
		}
		if !l.paintDepBVHValid || l.paintDepBVHBuilds != 1 {
			t.Fatalf("off-window deps prevented BVH reuse: valid=%v builds=%d", l.paintDepBVHValid, l.paintDepBVHBuilds)
		}
		if len(l.paintDeps) != n+2 {
			t.Fatalf("len(paintDeps)=%d, want %d (48 visible + 2 deduped off-window)", len(l.paintDeps), n+2)
		}
		assertPaintDepIdxSync(t, &l)
		assertNoPendingPaintDeps(t, &l)

		reactive.Set(off1, 1001)
		l.paintDirty = false
		l.paintDamages = l.paintDamages[:0]
		if !l.checkPaintDeps() || len(l.paintDamages) != 0 {
			t.Fatalf("off1 mutation: dirty=%v damages=%v, want true []", l.paintDirty, l.paintDamages)
		}
	})

	t.Run("collapse_drops_below_bvh_threshold", func(t *testing.T) {
		// 20 visible + 20 off-window sharing 1 source = 40 (>= 32), collapses to 21 (< 32).
		var l frameLoop
		vis := make([]*StateValue[int], 20)
		for i := range 20 {
			vis[i] = State(i)
			l.recordPaintDep(Rct(Pt(float64(i*15), 10), Sz(10, 10)), vis[i], vis[i].LayoutVersion(), true)
		}
		off := State(99)
		for i := range 20 {
			l.recordPaintDep(Rct(Pt(float64(i*25), 500), Sz(20, 20)), off, off.LayoutVersion(), true)
		}
		l.forgetPaintDeps([]Rect{Rct(Pt(0, 0), Sz(45, 30))}, window) // drops vis[0..2]
		if l.paintDepBVHValid {
			t.Fatal("expected paintDepBVHValid=false after shrinking below threshold")
		}
		if len(l.paintDeps) != 18 { // 17 remaining visible + 1 collapsed off
			t.Fatalf("len(paintDeps)=%d, want 18", len(l.paintDeps))
		}
		assertPaintDepIdxSync(t, &l)
		assertNoPendingPaintDeps(t, &l)
	})
}

func TestDrawPartialAbortAndPanicClearPendingPaintDeps(t *testing.T) {
	const n = 48
	sources := make([]*StateValue[int], n)
	rects := make([]Rect, n)
	for i := range n {
		sources[i] = State(i)
		rects[i] = Rct(Pt(float64((i%16)*20), float64((i/16)*20)), Sz(10, 10))
	}

	mode := "ok"
	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(dst *Canvas, _ Rect) {
			if dst.fs().partial {
				switch mode {
				case "overlay":
					dst.Overlay(func(*Canvas) {})
				case "spill":
					_, _ = dst.Pointer()
					dst.FillRect(Rct(Pt(0, 0), Sz(300, 300)), color.White)
				case "panic":
					panic("partial paint boom")
				}
				return
			}
			for i := range n {
				dst.RecordPaintRead(rects[i], sources[i])
			}
			dst.FillRect(rects[0], color.White)
		})
	}, Sz(400, 200))
	defer p.Close()

	p.Step(0)
	if len(p.w.paintDeps) != n {
		t.Fatalf("initial paintDeps = %d, want %d", len(p.w.paintDeps), n)
	}

	// Direct drawPartial abort (changed/overlay and spilled) without drawWhole:
	// cancelForgetPaintDeps must clear all pending marks and preserve all deps.
	for _, abortMode := range []string{"overlay", "spill"} {
		mode = abortMode
		ok := p.w.drawPartial(p.screen, p.screen, true, []Rect{rects[0]}, abortMode == "spill", nil, offloadSink{})
		if ok {
			t.Fatalf("mode %q: drawPartial unexpectedly committed", abortMode)
		}
		assertNoPendingPaintDeps(t, &p.w.frameLoop)
		if len(p.w.paintDeps) != n {
			t.Fatalf("mode %q: aborted drawPartial dropped deps: len=%d want %d", abortMode, len(p.w.paintDeps), n)
		}
		assertPaintDepIdxSync(t, &p.w.frameLoop)
	}

	// Panic inside paintDamage must also clear all pending marks via defer.
	mode = "panic"
	var caught any
	func() {
		defer func() { caught = recover() }()
		p.w.drawPartial(p.screen, p.screen, true, []Rect{rects[0]}, false, nil, offloadSink{})
	}()
	if caught != "partial paint boom" {
		t.Fatalf("panic = %v, want 'partial paint boom'", caught)
	}
	assertNoPendingPaintDeps(t, &p.w.frameLoop)
	if len(p.w.paintDeps) != n {
		t.Fatalf("panicked drawPartial dropped deps: len=%d want %d", len(p.w.paintDeps), n)
	}
}

func TestWindowPartialPaintDepsEndToEndReuseAndConditionalDrop(t *testing.T) {
	const n = 64
	sources := make([]*StateValue[int], n)
	rects := make([]Rect, n)
	for i := range n {
		sources[i] = State(i)
		rects[i] = Rct(Pt(float64((i%16)*20), float64((i/16)*20)), Sz(10, 10))
	}
	readDep0 := true
	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(dst *Canvas, _ Rect) {
			if dst.fs().partial {
				if readDep0 {
					var v int
					reactive.Measure(func(dep reactive.LayoutSource, _ uint64) {
						dst.RecordPaintRead(rects[0], dep)
					}, func() { v = reactive.Get(sources[0]) })
					dst.FillRect(rects[0], color.RGBA{R: uint8(v), A: 255})
				}
				return
			}
			for i := range n {
				if i == 0 && !readDep0 {
					continue
				}
				dst.RecordPaintRead(rects[i], sources[i])
			}
			dst.FillRect(rects[0], color.RGBA{R: 1, A: 255})
		})
	}, Sz(400, 200))
	defer p.Close()

	p.Step(0)
	for step := 1; step <= 15; step++ {
		reactive.Set(sources[0], 100+step)
		fr := p.Step(16 * time.Millisecond)
		if fr.Painted != FramePartial {
			t.Fatalf("step %d painted %v, want FramePartial", step, fr.Painted)
		}
	}
	if p.w.paintDepBVHBuilds != 1 {
		t.Fatalf("paintDepBVHBuilds = %d across 15 partial frames, want 1", p.w.paintDepBVHBuilds)
	}
	assertNoPendingPaintDeps(t, &p.w.frameLoop)

	// Conditionally stop reading sources[0]: next partial frame sweeps it.
	readDep0 = false
	reactive.Set(sources[0], 999)
	if fr := p.Step(16 * time.Millisecond); fr.Painted != FramePartial {
		t.Fatalf("drop frame painted %v, want FramePartial", fr.Painted)
	}
	if len(p.w.paintDeps) != n-1 {
		t.Fatalf("after conditional drop: len(paintDeps)=%d, want %d", len(p.w.paintDeps), n-1)
	}
	// Further writes to sources[0] no longer match any paintDep -> skipped!
	reactive.Set(sources[0], 1000)
	if fr := p.Step(16 * time.Millisecond); fr.Painted != FrameSkipped {
		t.Fatalf("write to swept source painted %v, want FrameSkipped", fr.Painted)
	}
}

func TestHeldByTwoZeroAllocAndExact(t *testing.T) {
	r := Rct(Pt(10, 10), Sz(40, 40))
	cases := []struct {
		name string
		a, b Rect
		want bool
	}{
		{"horiz_touch", Rct(Pt(0, 0), Sz(30, 60)), Rct(Pt(30, 0), Sz(30, 60)), true},
		{"horiz_overlap", Rct(Pt(10, 10), Sz(25, 40)), Rct(Pt(25, 10), Sz(25, 40)), true},
		{"horiz_gap", Rct(Pt(10, 10), Sz(19, 40)), Rct(Pt(31, 10), Sz(19, 40)), false},
		{"vert_touch", Rct(Pt(10, 10), Sz(40, 20)), Rct(Pt(10, 30), Sz(40, 20)), true},
		{"vert_gap", Rct(Pt(10, 10), Sz(40, 19)), Rct(Pt(10, 31), Sz(40, 19)), false},
		{"missing_corner", Rct(Pt(10, 10), Sz(20, 40)), Rct(Pt(30, 10), Sz(20, 39)), false},
		{"L_shape", Rct(Pt(10, 10), Sz(40, 20)), Rct(Pt(10, 30), Sz(20, 20)), false},
	}
	for _, tc := range cases {
		rs := []Rect{tc.a, tc.b}
		if got := heldBy(rs, r); got != tc.want {
			t.Fatalf("%s: heldBy = %v, want %v", tc.name, got, tc.want)
		}
		if allocs := testing.AllocsPerRun(100, func() {
			if heldBy(rs, r) != tc.want {
				t.Fatal("mismatch")
			}
		}); allocs != 0 {
			t.Fatalf("%s: heldBy(2 rects) allocated %v times, want 0", tc.name, allocs)
		}
	}
}

type batchDCustomLeaf struct{}

func (batchDCustomLeaf) Layout(_ *Layout, cs Constraints) Size { return cs.Constrain(Sz(40, 20)) }
func (batchDCustomLeaf) Paint(*Paint)                          {}

func TestCustomMountDescribeOnceAndSkippedWhenSemOff(t *testing.T) {
	describeCalls := 0
	w := Custom(func(m *Mount) CustomNode {
		m.Handle(Handlers{
			Pointer: func(UI, PointerEvent) bool { return false },
			Describe: func() Semantics {
				describeCalls++
				return Semantics{Role: RoleButton, Name: "custom-btn"}
			},
		})
		return batchDCustomLeaf{}
	})

	p := NewProbe(w, Sz(80, 40))
	defer p.Close()
	// Semantics ON (Probe default): Describe() must run exactly once per frame.
	describeCalls = 0
	p.Frame()
	if describeCalls != 1 {
		t.Fatalf("semOn: Describe() called %d times, want 1", describeCalls)
	}
	// Semantics OFF: Describe() must be skipped completely during paint.
	p.canvas.fs().semOff = true
	describeCalls = 0
	p.canvas.Paint(p.root, Rct(Point{}, Sz(80, 40)))
	if describeCalls != 0 {
		t.Fatalf("semOff: Describe() called %d times, want 0", describeCalls)
	}
}
