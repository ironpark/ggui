package ggui

import (
	"image"
	"image/color"
	"maps"
	"slices"
	"testing"
	"time"
)

func TestOffloadReplacement(t *testing.T) {
	for _, tc := range []struct {
		name string
		mode FramePaint
		want []uint64
	}{
		{"whole", FrameWhole, []uint64{2, 0}},
		{"contained", FrameContained, []uint64{0, 3, 4, 2, 0}},
		{"partial", FramePartial, []uint64{0, 3, 2, 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var w Window
			w.canvas.scale = 1.5
			w.coveredLoops = map[uint64]bool{5: true, 6: true}
			for id, x := range []int{10, 1, 14, 22, 30} {
				w.activeOffloads = append(w.activeOffloads, offloadGroup{id: uint64(id), reach: image.Rect(x, 0, x+1, 1)})
			}
			f := frameState{offloadEnabled: true, offloads: []offloadGroup{{id: 2}, {id: 0}}, loopWatches: []loopWatch{{id: 5}, {id: 7, covered: true}}}
			switch tc.mode {
			case FrameWhole:
				w.finishOffloads(&f, image.Rectangle{}, offloadSink{})
			case FrameContained:
				w.finishOffloads(&f, image.Rect(0, 0, 3, 3), offloadSink{})
			case FramePartial:
				w.finishPartialOffloads(&f, []Rect{Rct(Pt(0, 0), Sz(2, 2)), Rct(Pt(20, 0), Sz(2, 2))}, offloadSink{})
			}
			var got []uint64
			for _, g := range w.activeOffloads {
				got = append(got, g.id)
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("groups %v, want %v", got, tc.want)
			}
			covered := map[uint64]bool{7: true}
			if tc.mode != FrameWhole {
				covered[6] = true
			}
			if !maps.Equal(w.coveredLoops, covered) {
				t.Fatalf("covered %v, want %v", w.coveredLoops, covered)
			}
		})
	}
}

func TestOffloadDisabledAndLastLayer(t *testing.T) {
	var w Window
	var calls []int
	sink := offloadSink{set: func(l []MotionLayer, _ MotionCommit) bool { calls = append(calls, len(l)); return true }}
	f := frameState{offloadEnabled: true, offloads: []offloadGroup{{id: 1, layers: []MotionLayer{{}}}}}
	w.finishOffloads(&f, image.Rectangle{}, sink)
	f.offloadEnabled = false
	w.finishPartialOffloads(&f, nil, sink)
	if len(w.activeOffloads) != 1 || len(calls) != 1 {
		t.Fatal("disabled partial pass changed active layers")
	}
	w.finishOffloads(&f, image.Rect(0, 0, 2, 2), sink)
	w.finishOffloads(&f, image.Rectangle{}, sink)
	if len(w.activeOffloads) != 0 || !slices.Equal(calls, []int{1, 0}) {
		t.Fatalf("host layer counts %v, want [1 0]", calls)
	}
}

func TestContainedOffloadPromotion(t *testing.T) {
	p := NewWindowProbe(func() Widget { return sized(10, 10) }, Sz(128, 128))
	defer p.Close()
	p.Step(0)
	w, screen := p.w, p.screen
	w.activeOffloads = []offloadGroup{{id: 1, reach: image.Rect(40, 40, 50, 50)}}
	w.frameLoop.unheld = true
	w.drawWhole(screen, screen, image.Rect(0, 0, 10, 10), nil, offloadSink{set: func([]MotionLayer, MotionCommit) bool { return true }})
	if w.drew != FrameWhole || len(w.activeOffloads) != 0 {
		t.Fatalf("frame %v, surviving groups %v", w.drew, w.activeOffloads)
	}
}

func BenchmarkWindowDrawRetained(b *testing.B) {
	for _, mode := range []FramePaint{FramePartial, FrameContained} {
		name := "partial"
		if mode == FrameContained {
			name = "contained"
		}
		b.Run(name, func(b *testing.B) {
			p := NewWindowProbe(func() Widget { return sized(10, 10) }, Sz(128, 128))
			defer p.Close()
			p.Step(0)
			w, screen := p.w, p.screen
			r := Rct(Pt(1, 1), Sz(5, 5))
			draw := func() {
				if mode == FrameContained {
					w.frameLoop.contained = append(w.frameLoop.contained, r)
				} else {
					w.RepaintRect(r)
				}
				w.draw(screen, 1, true, nil, offloadSink{})
			}
			draw()
			if w.drew != mode {
				b.Fatalf("frame %v, want %v", w.drew, mode)
			}
			b.ReportAllocs()
			for b.Loop() {
				draw()
			}
			if w.drew != mode {
				b.Fatalf("frame %v, want %v", w.drew, mode)
			}
		})
	}
}

func BenchmarkWindowDrawOffloadMerge(b *testing.B) {
	var w Window
	w.activeOffloads = []offloadGroup{{id: 1, reach: image.Rect(40, 40, 50, 50)}}
	f := frameState{offloadEnabled: true, offloads: []offloadGroup{{id: 2, layers: []MotionLayer{{}}}}, loopWatches: []loopWatch{{id: 3, covered: true}}}
	sink := offloadSink{set: func([]MotionLayer, MotionCommit) bool { return true }}
	damage := []Rect{Rct(Pt(0, 0), Sz(10, 10))}
	w.finishPartialOffloads(&f, damage, sink)
	b.ReportAllocs()
	for b.Loop() {
		w.finishPartialOffloads(&f, damage, sink)
	}
	if len(w.activeOffloads) != 2 {
		b.Fatal("unstable offload groups")
	}
}

func TestPartialOffloadKeepsCoverageForWholeFallback(t *testing.T) {
	var covered bool
	var accepted, partial []bool
	var published []int
	r := Rct(Pt(10, 10), Sz(12, 12))
	loop := FromFuncs(func(c Constraints, _ Env) Size { return c.Constrain(r.Size) }, func(dst *Canvas, r Rect) {
		ok := dst.NativeLoop(r, NativeLoopSpec{ID: 1, Kind: NativeLoopRotate, Period: time.Second, Color: color.White})
		accepted = append(accepted, ok)
		partial = append(partial, dst.fs().partial)
		if !ok {
			dst.FillRect(r, color.White)
		}
	})
	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(dst *Canvas, _ Rect) {
			dst.Paint(loop, r)
			if covered {
				dst.FillRect(r, color.Black)
			}
		})
	}, Sz(256, 256))
	defer p.Close()
	p.SetMotionHook(func(l []MotionLayer) bool { published = append(published, len(l)); return true })
	p.Step(0)
	covered = true
	p.Window().RepaintRect(r)
	frame := p.Step(0)
	// The partial pass accepts the loop before seeing the covering fill.
	// The first whole pass must already know to draw the fallback.
	if frame.Painted != FrameWhole || !slices.Equal(partial, []bool{false, true, false}) || !slices.Equal(accepted, []bool{true, true, false}) || !slices.Equal(published, []int{1, 0}) {
		t.Fatalf("frame %v, partial %v, accepted %v, published %v", frame.Painted, partial, accepted, published)
	}
}
