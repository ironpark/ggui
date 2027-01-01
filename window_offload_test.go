package ggui

import (
	"image"
	"image/color"
	"maps"
	"math"
	"runtime"
	"slices"
	"testing"
	"time"
	"weak"

	"github.com/ggstaxx/ggfx"
	"github.com/ggstaxx/ggwd"
	"github.com/ironpark/ggui/internal/framestats"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
)

func TestOffloadSubmissionTracksAcceptedGroupsPerPass(t *testing.T) {
	c := Canvas{window: true, scale: 1}
	f := c.fs()
	f.offloadEnabled = true
	f.logical = Sz(80, 80)
	f.beginPass(nil)
	r := Rct(Pt(8, 8), Sz(16, 16))
	spec := OffloadSpec{ID: 1, Layers: []MotionLayer{{ID: 1}}}
	submitted := func() bool { return c.InternalOffloadSubmitted(spec.ID, widgetseal.Token{}) }
	if !c.Offload(Rct(Pt(100, 100), r.Size), spec) || submitted() {
		t.Fatal("a fully clipped offload must not claim the ID")
	}
	if !c.Offload(r, spec) || !submitted() {
		t.Fatal("the accepted group did not claim the ID")
	}
	// A second damage rect revisits this placement. Only the final
	// group's callback should run if the pass is published.
	spec.OnUploaded = func() { t.Fatal("discarded upload callback ran") }
	c.Offload(r, spec)
	uploads := 0
	spec.OnUploaded = func() { uploads++ }
	if !c.Offload(r, spec) || len(f.offloads) != 1 {
		t.Fatal("damage revisit did not replace the same group")
	}
	var w Window
	w.finishOffloads(f, image.Rectangle{}, offloadSink{set: func([]MotionLayer, MotionCommit) bool { return true }})
	if uploads != 1 {
		t.Fatalf("upload callbacks = %d, want 1", uploads)
	}
	f.beginPass(nil)
	if submitted() {
		t.Fatal("a prior pass still blocks transfer")
	}
}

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

func TestPartialDamageKeepsOffloadWithReachOverlapAndPreservesCoverage(t *testing.T) {
	// BUG-3a: an offloaded layer whose Reach overlaps partial damage while its
	// resting Rect r misses damage must not vanish from activeOffloads.
	t.Run("reach_overlap_outside_resting_rect", func(t *testing.T) {
		rest := Rct(Pt(10, 10), Sz(10, 10))
		damage := Rct(Pt(30, 10), Sz(16, 16))
		var published []int
		p := NewWindowProbe(func() Widget {
			return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(dst *Canvas, _ Rect) {
				dst.Offload(rest, OffloadSpec{
					ID:     11,
					Layers: []MotionLayer{{ID: 11, Frame: image.Rect(0, 0, 10, 10)}},
					Reach:  image.Rect(0, 0, 40, 10), // overlaps damage [30..46]
				})
			})
		}, Sz(200, 200))
		defer p.Close()
		p.SetMotionHook(func(l []MotionLayer) bool { published = append(published, len(l)); return true })
		p.Step(0)
		if len(p.w.activeOffloads) != 1 {
			t.Fatalf("initial activeOffloads = %d, want 1", len(p.w.activeOffloads))
		}
		p.Window().RepaintRect(damage)
		fr := p.Step(0)
		if fr.Painted != FramePartial {
			t.Fatalf("expected FramePartial, got %v", fr.Painted)
		}
		if len(p.w.activeOffloads) != 1 || published[len(published)-1] != 1 {
			t.Fatalf("offload vanished on partial frame: active=%d published=%v", len(p.w.activeOffloads), published)
		}
	})

	// BUG-3b: a covered loop only partially overlapping damage must NOT have its
	// coveredLoops entry cleared when the covering sibling sits outside damage.
	t.Run("partial_damage_preserves_coverage_outside_damage", func(t *testing.T) {
		loopRect := Rct(Pt(10, 10), Sz(40, 20))  // [10..50, 10..30]
		coverRect := Rct(Pt(35, 10), Sz(20, 20)) // covers right half [35..55]
		damage := Rct(Pt(10, 10), Sz(12, 20))    // touches left half only [10..22]
		var accepted []bool
		loop := FromFuncs(func(c Constraints, _ Env) Size { return c.Constrain(loopRect.Size) }, func(dst *Canvas, r Rect) {
			ok := dst.NativeLoop(r, NativeLoopSpec{ID: 21, Kind: NativeLoopRotate, Period: time.Second, Color: color.White})
			accepted = append(accepted, ok)
			if !ok {
				dst.FillRect(r, color.White)
			}
		})
		p := NewWindowProbe(func() Widget {
			return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(dst *Canvas, _ Rect) {
				dst.Paint(loop, loopRect)
				dst.FillRect(coverRect, color.Black)
			})
		}, Sz(200, 200))
		defer p.Close()
		p.SetMotionHook(func([]MotionLayer) bool { return true })
		p.Step(0)
		if !p.w.coveredLoops[21] {
			t.Fatal("expected loop 21 to be marked covered after initial frame")
		}
		p.Window().RepaintRect(damage)
		fr := p.Step(0)
		if fr.Painted != FramePartial {
			t.Fatalf("expected FramePartial, got %v", fr.Painted)
		}
		if !p.w.coveredLoops[21] {
			t.Fatal("partial damage touching only uncovered slice prematurely cleared coveredLoops[21]")
		}
		if accepted[len(accepted)-1] {
			t.Fatal("expected covered loop to stay in fallback mode during partial frame")
		}
	})
}

func testOffloadSprite(w, h int, r, g, b, a uint8) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = r, g, b, a
	}
	return img
}

func TestFlushOffloadsSkipsUnchangedSteadyState(t *testing.T) {
	t0 := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	sprite := testOffloadSprite(8, 8, 255, 255, 255, 255)
	f0 := testOffloadSprite(4, 4, 255, 0, 0, 255)
	f1 := testOffloadSprite(4, 4, 0, 255, 0, 255)
	spec := OffloadSpec{
		ID: 100,
		Layers: []MotionLayer{
			{
				ID:         100,
				Frame:      image.Rect(0, 0, 24, 24),
				ClipRadius: 4,
				ClipFade:   MotionInsets{Top: 2, Bottom: 2},
				AnchorX:    12,
				AnchorY:    12,
				Content:    MotionContent{Kind: MotionRect, Color: color.NRGBA{R: 10, G: 20, B: 30, A: 255}, CornerRadius: 3},
				Tracks: []MotionTrack{{
					Property:  MotionOpacity,
					Values:    []float32{1, 0.4, 1},
					Times:     []float32{0, 0.5, 1},
					Eases:     []MotionEase{{Kind: MotionBezier, X1: 0.4, Y1: 0, X2: 0.6, Y2: 1}, {Kind: MotionLinear}},
					Duration:  time.Second,
					Repeat:    math.Inf(1),
					Alternate: true,
					Hold:      true,
					Begin:     t0,
				}},
			},
			{
				ID:      101,
				Parent:  100,
				Frame:   image.Rect(4, 4, 12, 12),
				Content: MotionContent{Kind: MotionSprite, SpriteID: 77, SpriteVersion: 1, Sprite: sprite, Color: color.NRGBA{R: 255, G: 255, B: 255, A: 255}},
			},
			{
				ID:      102,
				Parent:  100,
				Frame:   image.Rect(0, 0, 4, 4),
				Content: MotionContent{Kind: MotionFrames, SpriteID: 88, SpriteVersion: 1, Frames: []*image.RGBA{f0, f1}},
				Tracks: []MotionTrack{{
					Property: MotionFrame,
					Values:   []float32{0, 1, 1},
					Times:    []float32{0, 0.5, 1},
					Eases:    []MotionEase{{Kind: MotionStep}, {Kind: MotionStep}},
					Duration: 500 * time.Millisecond,
					Repeat:   math.Inf(1),
					Hold:     true,
					Begin:    t0,
				}},
			},
		},
	}

	r := Rct(Pt(10, 10), Sz(24, 24))
	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(dst *Canvas, _ Rect) {
			if !dst.Offload(r, spec) {
				t.Error("expected Offload to be accepted")
			}
		})
	}, Sz(160, 120))
	defer p.Close()

	calls := 0
	var lastLen int
	p.SetMotionHook(func(l []MotionLayer) bool {
		calls++
		lastLen = len(l)
		return true
	})

	// Initial frame submits once.
	p.Step(0)
	if calls != 1 || lastLen != 3 {
		t.Fatalf("after frame 1: calls=%d len=%d, want 1 and 3", calls, lastLen)
	}

	// Repeated whole frames with unchanged layers skip SetMotionLayers.
	for i := range 5 {
		p.Window().Repaint()
		fr := p.Step(16 * time.Millisecond)
		if fr.Painted != FrameWhole {
			t.Fatalf("whole step %d painted %v, want whole", i, fr.Painted)
		}
	}
	if calls != 1 {
		t.Fatalf("unchanged whole frames called SetMotionLayers %d times, want 1", calls)
	}

	// Partial frame repainting unrelated area skips SetMotionLayers.
	p.Window().RepaintRect(Rct(Pt(100, 80), Sz(20, 20)))
	if fr := p.Step(16 * time.Millisecond); fr.Painted != FramePartial {
		t.Fatalf("expected FramePartial, got %v", fr.Painted)
	}
	if calls != 1 {
		t.Fatalf("unrelated partial frame called SetMotionLayers %d times, want 1", calls)
	}

	// Partial frame repainting over the offload itself with identical spec also skips.
	p.Window().RepaintRect(r)
	if fr := p.Step(16 * time.Millisecond); fr.Painted != FramePartial {
		t.Fatalf("expected FramePartial, got %v", fr.Painted)
	}
	if calls != 1 {
		t.Fatalf("unchanged overlapping partial frame called SetMotionLayers %d times, want 1", calls)
	}

	// Contained frame with unchanged layers also skips SetMotionLayers.
	p.w.frameLoop.contained = append(p.w.frameLoop.contained, Rct(Pt(0, 0), Sz(40, 40)))
	p.w.draw(p.screen, 1, true, nil, p.setOffload)
	if p.w.drew != FrameContained {
		t.Fatalf("expected FrameContained, got %v", p.w.drew)
	}
	if calls != 1 {
		t.Fatalf("unchanged contained frame called SetMotionLayers %d times, want 1", calls)
	}
}

func TestFlushOffloadsResendsOnEveryFieldChange(t *testing.T) {
	t0 := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

	type fixture struct {
		layers []MotionLayer
		sprite *image.RGBA
		frames []*image.RGBA
	}
	newFixture := func() *fixture {
		sp := testOffloadSprite(6, 6, 200, 100, 50, 255)
		f0 := testOffloadSprite(4, 4, 10, 20, 30, 255)
		f1 := testOffloadSprite(4, 4, 40, 50, 60, 255)
		frames := []*image.RGBA{f0, f1}
		return &fixture{
			sprite: sp,
			frames: frames,
			layers: []MotionLayer{
				{
					ID:         1,
					Frame:      image.Rect(10, 10, 30, 30),
					Clip:       image.Rect(0, 0, 100, 100),
					ClipRadius: 2,
					ClipFade:   MotionInsets{Top: 1, Bottom: 2, Left: 3, Right: 4},
					Scale:      1,
					AnchorX:    10,
					AnchorY:    10,
					Content:    MotionContent{Kind: MotionSprite, SpriteID: 10, SpriteVersion: 1, Sprite: sp, Color: color.NRGBA{R: 255, G: 255, B: 255, A: 255}},
					Tracks: []MotionTrack{{
						Property:  MotionOpacity,
						Values:    []float32{1, 0.5, 1},
						Times:     []float32{0, 0.5, 1},
						Eases:     []MotionEase{{Kind: MotionBezier, X1: 0.4, Y1: 0, X2: 0.6, Y2: 1}, {Kind: MotionLinear}},
						Duration:  time.Second,
						Repeat:    2,
						Alternate: false,
						Hold:      true,
						Begin:     t0,
					}},
				},
				{
					ID:      2,
					Parent:  1,
					Frame:   image.Rect(0, 0, 4, 4),
					Scale:   1,
					Content: MotionContent{Kind: MotionFrames, SpriteID: 20, SpriteVersion: 1, Frames: frames},
				},
			},
		}
	}

	cases := []struct {
		name   string
		setup  func(fx *fixture) // optional tweak before initial flush
		mutate func(fx *fixture)
	}{
		{"id", nil, func(fx *fixture) { fx.layers[1].ID = 99 }},
		{"parent", nil, func(fx *fixture) { fx.layers[1].Parent = 0 }},
		{"frame", nil, func(fx *fixture) { fx.layers[0].Frame = fx.layers[0].Frame.Add(image.Pt(1, 0)) }},
		{"clip", nil, func(fx *fixture) { fx.layers[0].Clip = image.Rect(0, 0, 90, 100) }},
		{"clip_radius", nil, func(fx *fixture) { fx.layers[0].ClipRadius = 5 }},
		{"clip_fade", nil, func(fx *fixture) { fx.layers[0].ClipFade.Bottom = 8 }},
		{"scale", nil, func(fx *fixture) { fx.layers[0].Scale = 2 }},
		{"anchor_x", nil, func(fx *fixture) { fx.layers[0].AnchorX = 11 }},
		{"anchor_y", nil, func(fx *fixture) { fx.layers[0].AnchorY = 11 }},
		{"content_kind", nil, func(fx *fixture) { fx.layers[0].Content.Kind = MotionRect }},
		{"content_color", nil, func(fx *fixture) { fx.layers[0].Content.Color.R = 128 }},
		{"content_corner_radius", nil, func(fx *fixture) { fx.layers[0].Content.CornerRadius = 6 }},
		{"sprite_id", nil, func(fx *fixture) { fx.layers[0].Content.SpriteID = 11 }},
		{"sprite_version", nil, func(fx *fixture) { fx.layers[0].Content.SpriteVersion = 2 }},
		{"keyed_sprite_dims", nil, func(fx *fixture) { fx.layers[0].Content.Sprite = testOffloadSprite(8, 8, 200, 100, 50, 255) }},
		{"unversioned_sprite_pointer", func(fx *fixture) { fx.layers[0].Content.SpriteVersion = 0 }, func(fx *fixture) {
			fx.layers[0].Content.Sprite = testOffloadSprite(6, 6, 200, 100, 50, 255)
		}},
		{"unkeyed_sprite_pixels_in_place", func(fx *fixture) { fx.layers[0].Content.SpriteID = 0 }, func(fx *fixture) {
			fx.sprite.Pix[0] ^= 0xff
		}},
		{"unversioned_frames_element_mutated_in_place", func(fx *fixture) { fx.layers[1].Content.SpriteVersion = 0 }, func(fx *fixture) {
			fx.frames[1] = testOffloadSprite(4, 4, 99, 99, 99, 255)
		}},
		{"frames_len", nil, func(fx *fixture) {
			fx.layers[1].Content.Frames = fx.frames[:1]
		}},
		{"keyed_frames_dims", nil, func(fx *fixture) {
			fx.layers[1].Content.Frames = []*image.RGBA{
				testOffloadSprite(6, 6, 10, 20, 30, 255),
				testOffloadSprite(6, 6, 40, 50, 60, 255),
			}
		}},
		{"unkeyed_frames_pixels_in_place", func(fx *fixture) { fx.layers[1].Content.SpriteID = 0 }, func(fx *fixture) {
			fx.frames[0].Pix[0] ^= 0xff
		}},
		{"track_count", nil, func(fx *fixture) { fx.layers[0].Tracks = nil }},
		{"track_property", nil, func(fx *fixture) { fx.layers[0].Tracks[0].Property = MotionRotate }},
		{"track_duration", nil, func(fx *fixture) { fx.layers[0].Tracks[0].Duration = 2 * time.Second }},
		{"track_repeat", nil, func(fx *fixture) { fx.layers[0].Tracks[0].Repeat = math.Inf(1) }},
		{"track_alternate", nil, func(fx *fixture) { fx.layers[0].Tracks[0].Alternate = true }},
		{"track_hold", nil, func(fx *fixture) { fx.layers[0].Tracks[0].Hold = false }},
		{"track_begin_1ms", nil, func(fx *fixture) { fx.layers[0].Tracks[0].Begin = t0.Add(time.Millisecond) }},
		{"track_values_mutated_in_place", nil, func(fx *fixture) { fx.layers[0].Tracks[0].Values[1] = 0.25 }},
		{"track_times_mutated_in_place", nil, func(fx *fixture) { fx.layers[0].Tracks[0].Times[1] = 0.4 }},
		{"track_times_nil_vs_explicit", nil, func(fx *fixture) { fx.layers[0].Tracks[0].Times = nil }},
		{"track_eases_mutated_in_place", nil, func(fx *fixture) { fx.layers[0].Tracks[0].Eases[0].X1 = 0.2 }},
		{"track_eases_nil_vs_explicit", nil, func(fx *fixture) { fx.layers[0].Tracks[0].Eases = nil }},
		{"layer_order", nil, func(fx *fixture) {
			fx.layers[1].Parent = 0
			fx.layers[0], fx.layers[1] = fx.layers[1], fx.layers[0]
		}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fx := newFixture()
			if tc.setup != nil {
				tc.setup(fx)
			}
			var w Window
			calls := 0
			sink := offloadSink{
				set:  func([]MotionLayer, MotionCommit) bool { calls++; return true },
				caps: MotionCaps{Tracks: true, Frames: true, ClipFade: true},
			}
			flush := func() {
				f := frameState{
					offloadEnabled: true,
					offloads:       []offloadGroup{{id: 1, layers: fx.layers}},
				}
				w.finishOffloads(&f, image.Rectangle{}, sink)
			}

			flush()
			if calls != 1 {
				t.Fatalf("initial flush calls = %d, want 1", calls)
			}
			// Second identical flush skips.
			flush()
			if calls != 1 {
				t.Fatalf("unchanged flush calls = %d, want 1", calls)
			}
			// Mutate the single field and flush again: must re-send immediately.
			tc.mutate(fx)
			flush()
			if calls != 2 {
				t.Fatalf("after mutating %s: calls = %d, want 2", tc.name, calls)
			}
			// Subsequent identical flush skips again.
			flush()
			if calls != 2 {
				t.Fatalf("steady after %s mutation: calls = %d, want 2", tc.name, calls)
			}
		})
	}
}

func TestFlushOffloadsInvalidationAndRejection(t *testing.T) {
	t0 := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	layer := MotionLayer{
		ID:      7,
		Frame:   image.Rect(0, 0, 16, 16),
		Content: MotionContent{Kind: MotionRect, Color: color.NRGBA{R: 255, G: 255, B: 255, A: 255}},
		Tracks: []MotionTrack{{
			Property: MotionOpacity,
			Values:   []float32{1, 0},
			Duration: time.Second,
			Repeat:   math.Inf(1),
			Begin:    t0,
		}},
	}

	t.Run("empty_to_empty_stays_skipped", func(t *testing.T) {
		var w Window
		calls := 0
		sink := offloadSink{set: func([]MotionLayer, MotionCommit) bool { calls++; return true }}
		empty := frameState{offloadEnabled: true}
		w.finishOffloads(&empty, image.Rectangle{}, sink)
		w.finishOffloads(&empty, image.Rectangle{}, sink)
		w.clearOffloads(sink)
		w.Hide()
		w.Show()
		w.finishOffloads(&empty, image.Rectangle{}, sink)
		if calls != 0 {
			t.Fatalf("empty->empty called SetMotionLayers %d times, want 0", calls)
		}
	})

	t.Run("clear_and_readd_same_layer", func(t *testing.T) {
		var w Window
		var counts []int
		sink := offloadSink{set: func(l []MotionLayer, _ MotionCommit) bool { counts = append(counts, len(l)); return true }}
		active := frameState{offloadEnabled: true, offloads: []offloadGroup{{id: 7, layers: []MotionLayer{layer}}}}
		w.finishOffloads(&active, image.Rectangle{}, sink)
		w.finishOffloads(&active, image.Rectangle{}, sink)
		w.clearOffloads(sink)
		w.clearOffloads(sink)
		w.finishOffloads(&active, image.Rectangle{}, sink)
		w.finishOffloads(&active, image.Rectangle{}, sink)
		if !slices.Equal(counts, []int{1, 0, 1}) {
			t.Fatalf("counts = %v, want [1 0 1]", counts)
		}
	})

	t.Run("resize_scale_hide_show_minimize_and_sink_swap", func(t *testing.T) {
		r := Rct(Pt(4, 4), Sz(16, 16))
		spec := OffloadSpec{ID: 7, Layers: []MotionLayer{layer}}
		p := NewWindowProbe(func() Widget {
			return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(dst *Canvas, _ Rect) {
				dst.Offload(r, spec)
			})
		}, Sz(120, 100))
		defer p.Close()

		calls1, calls2 := 0, 0
		p.SetMotionHook(func([]MotionLayer) bool { calls1++; return true })

		// Frame 1 sends; frame 2 skips.
		p.Step(0)
		p.Window().Repaint()
		p.Step(16 * time.Millisecond)
		if calls1 != 1 {
			t.Fatalf("baseline calls1 = %d, want 1", calls1)
		}

		// Surface size change (even when layer frame at (4,4,16,16) is unchanged) forces re-send.
		oldScreen := p.screen
		p.screen = ggfx.NewImage(180, 140)
		oldScreen.Deallocate()
		p.Window().Repaint()
		p.Step(16 * time.Millisecond)
		if calls1 != 2 {
			t.Fatalf("after screen resize calls1 = %d, want 2", calls1)
		}
		p.Window().Repaint()
		p.Step(16 * time.Millisecond)
		if calls1 != 2 {
			t.Fatalf("steady after resize calls1 = %d, want 2", calls1)
		}

		// ResizeEvent alone also invalidates.
		_ = p.w.handle(ggwd.ResizeEvent{Width: 180, Height: 140})
		p.Window().Repaint()
		p.Step(16 * time.Millisecond)
		if calls1 != 3 {
			t.Fatalf("after ResizeEvent calls1 = %d, want 3", calls1)
		}

		// Hide + Show forces re-send once, then skips again.
		p.Window().Hide()
		p.Window().Show()
		p.Step(16 * time.Millisecond)
		if calls1 != 4 {
			t.Fatalf("after Hide+Show calls1 = %d, want 4", calls1)
		}
		p.Window().Repaint()
		p.Step(16 * time.Millisecond)
		if calls1 != 4 {
			t.Fatalf("steady after Show calls1 = %d, want 4", calls1)
		}

		// Minimize + restore forces re-send once.
		_ = p.w.handle(ggwd.WindowStateEvent{State: ggwd.WindowStateMinimized})
		p.Step(16 * time.Millisecond)
		_ = p.w.handle(ggwd.WindowStateEvent{State: ggwd.WindowStateNormal})
		p.Step(16 * time.Millisecond)
		if calls1 != 5 {
			t.Fatalf("after minimize+restore calls1 = %d, want 5", calls1)
		}

		// Caps change forces re-send.
		p.SetMotionCaps(MotionCaps{Tracks: true})
		p.Window().Repaint()
		p.Step(16 * time.Millisecond)
		if calls1 != 6 {
			t.Fatalf("after SetMotionCaps calls1 = %d, want 6", calls1)
		}

		// Direct sink replacement (without nil in between) forces re-send to the new sink.
		p.SetMotionHook(func([]MotionLayer) bool { calls2++; return true })
		p.Window().Repaint()
		p.Step(16 * time.Millisecond)
		if calls2 != 1 {
			t.Fatalf("after sink swap calls2 = %d, want 1", calls2)
		}
		p.Window().Repaint()
		p.Step(16 * time.Millisecond)
		if calls2 != 1 {
			t.Fatalf("steady on new sink calls2 = %d, want 1", calls2)
		}

		// Nil sink clears flush state so restoring a hook re-sends immediately.
		p.SetMotionHook(nil)
		p.Window().Repaint()
		p.Step(16 * time.Millisecond)
		p.SetMotionHook(func([]MotionLayer) bool { calls2++; return true })
		p.Window().Repaint()
		p.Step(16 * time.Millisecond)
		if calls2 != 2 {
			t.Fatalf("after nil->hook calls2 = %d, want 2", calls2)
		}

		// Scale change invalidates flush state.
		p.w.setScale(2)
		p.Window().Repaint()
		p.w.draw(p.screen, 2, false, nil, p.setOffload)
		if calls2 != 3 {
			t.Fatalf("after setScale calls2 = %d, want 3", calls2)
		}

		// Window.release clears all cached offload snapshots and sink references.
		p.w.release()
		if p.w.offloadFlush.valid || p.w.offloadFlush.set != nil || len(p.w.offloadFlush.layers) != 0 ||
			len(p.w.activeOffloads) != 0 || len(p.w.offloadLayers) != 0 || len(p.w.passOffloadLayers) != 0 || p.w.hadOffloads {
			t.Fatalf("release left offload state retained: valid=%v set=%v active=%d layers=%d pass=%d had=%v",
				p.w.offloadFlush.valid, p.w.offloadFlush.set != nil, len(p.w.activeOffloads), len(p.w.offloadLayers), len(p.w.passOffloadLayers), p.w.hadOffloads)
		}
	})

	t.Run("rejected_submit_retries_next_frame", func(t *testing.T) {
		var w Window
		accept := false
		var counts []int
		sink := offloadSink{
			set: func(l []MotionLayer, _ MotionCommit) bool {
				counts = append(counts, len(l))
				return accept
			},
		}
		active := frameState{offloadEnabled: true, offloads: []offloadGroup{{id: 7, layers: []MotionLayer{layer}}}}
		empty := frameState{offloadEnabled: true}

		// Rejected send must NOT be cached: next frame retries.
		w.finishOffloads(&active, image.Rectangle{}, sink)
		w.finishOffloads(&active, image.Rectangle{}, sink)
		if !slices.Equal(counts, []int{1, 1}) || w.hadOffloads {
			t.Fatalf("rejected send: counts=%v hadOffloads=%v, want [1 1] and false", counts, w.hadOffloads)
		}

		// Once accepted, steady state skips.
		accept = true
		w.finishOffloads(&active, image.Rectangle{}, sink)
		w.finishOffloads(&active, image.Rectangle{}, sink)
		if !slices.Equal(counts, []int{1, 1, 1}) || !w.hadOffloads {
			t.Fatalf("accepted send: counts=%v hadOffloads=%v, want [1 1 1] and true", counts, w.hadOffloads)
		}

		// Rejected clear keeps hadOffloads=true and retries until accepted.
		accept = false
		w.finishOffloads(&empty, image.Rectangle{}, sink)
		w.finishOffloads(&empty, image.Rectangle{}, sink)
		if !slices.Equal(counts, []int{1, 1, 1, 0, 0}) || !w.hadOffloads {
			t.Fatalf("rejected clear: counts=%v hadOffloads=%v, want [1 1 1 0 0] and true", counts, w.hadOffloads)
		}
		accept = true
		w.finishOffloads(&empty, image.Rectangle{}, sink)
		w.finishOffloads(&empty, image.Rectangle{}, sink)
		if !slices.Equal(counts, []int{1, 1, 1, 0, 0, 0}) || w.hadOffloads {
			t.Fatalf("accepted clear: counts=%v hadOffloads=%v, want [1 1 1 0 0 0] and false", counts, w.hadOffloads)
		}
	})
}

func TestOffloadPassScratchSurvivesPartialFramesAndFadeRefusal(t *testing.T) {
	t0 := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	rA := Rct(Pt(8, 8), Sz(16, 16))
	rB := Rct(Pt(100, 8), Sz(16, 16))
	colorB := color.NRGBA{R: 10, G: 20, B: 30, A: 255}
	specA := OffloadSpec{
		ID: 1,
		Layers: []MotionLayer{
			{ID: 1, Content: MotionContent{Kind: MotionRect, Color: color.NRGBA{R: 255, G: 0, B: 0, A: 255}}},
			{ID: 11, Parent: 1, Frame: image.Rect(2, 2, 6, 6), Content: MotionContent{Kind: MotionRect, Color: color.NRGBA{R: 200, G: 0, B: 0, A: 255}}},
		},
	}

	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(dst *Canvas, _ Rect) {
			dst.Offload(rA, specA)
			dst.Offload(rB, OffloadSpec{
				ID: 2,
				Layers: []MotionLayer{{
					ID:      2,
					Content: MotionContent{Kind: MotionRect, Color: colorB},
					Tracks:  []MotionTrack{{Property: MotionOpacity, Values: []float32{1, 0.5}, Duration: time.Second, Repeat: math.Inf(1), Begin: t0}},
				}},
			})
		})
	}, Sz(200, 80))
	defer p.Close()

	var latest []MotionLayer
	calls := 0
	p.SetMotionHook(func(l []MotionLayer) bool {
		calls++
		latest = slices.Clone(l)
		return true
	})

	p.Step(0)
	if calls != 1 || len(latest) != 3 {
		t.Fatalf("initial: calls=%d layers=%d, want 1 and 3", calls, len(latest))
	}

	// Partial repaint touching only rB with a color change: group A's two layers
	// must survive intact in w.activeOffloads without being clobbered by pass scratch.
	colorB = color.NRGBA{R: 40, G: 50, B: 60, A: 255}
	p.Window().RepaintRect(rB)
	fr := p.Step(16 * time.Millisecond)
	if fr.Painted != FramePartial {
		t.Fatalf("expected FramePartial, got %v", fr.Painted)
	}
	if calls != 2 || len(latest) != 3 {
		t.Fatalf("after partial B change: calls=%d layers=%d, want 2 and 3", calls, len(latest))
	}
	if latest[0].ID != 1 || latest[0].Content.Color.R != 255 || latest[1].ID != 11 || latest[1].Parent != 1 || latest[2].ID != 2 || latest[2].Content.Color != colorB {
		t.Fatalf("unexpected layers after partial merge: %+v", latest)
	}

	// Repeating the same partial repaint skips SetMotionLayers.
	p.Window().RepaintRect(rB)
	fr = p.Step(16 * time.Millisecond)
	if fr.Painted != FramePartial || calls != 2 {
		t.Fatalf("unchanged partial B: painted=%v calls=%d, want partial and 2", fr.Painted, calls)
	}

	// Fade refusal inside a non-window Canvas rewinds w.passOffloadLayers without
	// corrupting earlier accepted groups in the same pass.
	var fadeWin Window
	fadeWin.canvas.window = true
	fadeWin.canvas.scale = 1
	ffs := fadeWin.canvas.fs()
	ffs.beginPass(nil)
	ffs.offloadEnabled = true
	ffs.offloadCaps = MotionCaps{Tracks: true, Frames: true, ClipFade: false}
	ffs.logical = Sz(200, 200)
	ffs.nativeWindow = &fadeWin
	if !fadeWin.canvas.Offload(rA, specA) {
		t.Fatal("expected initial Offload to succeed")
	}
	if len(fadeWin.passOffloadLayers) != 2 {
		t.Fatalf("passOffloadLayers = %d, want 2", len(fadeWin.passOffloadLayers))
	}
	fadedCanvas := fadeWin.canvas
	fadedCanvas.window = false
	fadedCanvas.clear = image.Rect(0, 40, 200, 160) // rA (8..24) lies outside clear
	fadedCanvas.fade = &fadeClip{rect: image.Rect(0, 0, 200, 200), lead: 40, trail: 40}
	if fadedCanvas.Offload(rA, OffloadSpec{ID: 99, Layers: []MotionLayer{{ID: 99}}}) {
		t.Fatal("expected fade-ineligible Offload to be refused")
	}
	if len(fadeWin.passOffloadLayers) != 2 || len(ffs.offloads) != 1 || ffs.offloads[0].layers[0].ID != 1 || ffs.offloads[0].layers[1].ID != 11 {
		t.Fatalf("fade refusal corrupted pass scratch: passLen=%d offloads=%+v", len(fadeWin.passOffloadLayers), ffs.offloads)
	}

	// Fade acceptance with ClipFade enabled applies ClipFade without allocating
	// on steady-state passes and skips redundant SetMotionLayers.
	ffs.offloadCaps = MotionCaps{Tracks: true, Frames: true, ClipFade: true}
	fadeSinkCalls := 0
	fadeSink := offloadSink{
		set:  func([]MotionLayer, MotionCommit) bool { fadeSinkCalls++; return true },
		caps: ffs.offloadCaps,
	}
	fadeStep := func() {
		ffs.beginPass(nil)
		ffs.offloadEnabled = true
		ffs.coveredLoops = fadeWin.coveredLoops
		if !fadedCanvas.Offload(rA, specA) {
			t.Fatal("expected fade-eligible Offload with ClipFade to succeed")
		}
		fadeWin.finishOffloads(ffs, image.Rectangle{}, fadeSink)
	}
	fadeStep()
	if fadeSinkCalls != 1 || len(fadeWin.offloadLayers) != 2 || fadeWin.offloadLayers[0].ClipFade != (MotionInsets{Top: 40, Bottom: 40}) {
		t.Fatalf("fade offload state: calls=%d layers=%+v", fadeSinkCalls, fadeWin.offloadLayers)
	}
	if allocs := testing.AllocsPerRun(100, fadeStep); allocs != 0 {
		t.Fatalf("steady-state faded Offload allocated %.2f allocs/run, want 0", allocs)
	}
	if fadeSinkCalls != 1 {
		t.Fatalf("steady-state faded Offload calls = %d, want 1", fadeSinkCalls)
	}

	// Standalone Canvas with nil nativeWindow still accepts Offload cleanly.
	var c Canvas
	c.window = true
	c.scale = 1
	fs := c.fs()
	fs.offloadEnabled = true
	fs.logical = Sz(100, 100)
	if !c.Offload(rA, specA) || len(fs.offloads) != 1 || len(fs.offloads[0].layers) != 2 {
		t.Fatalf("standalone Canvas.Offload failed: offloads=%+v", fs.offloads)
	}
}

func TestOffloadSteadyStateZeroAllocs(t *testing.T) {
	t0 := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	spec := OffloadSpec{
		ID: 42,
		Layers: []MotionLayer{
			{
				ID:      42,
				Frame:   image.Rect(0, 0, 20, 20),
				Content: MotionContent{Kind: MotionRect, Color: color.NRGBA{R: 255, G: 255, B: 255, A: 255}},
				Tracks: []MotionTrack{{
					Property: MotionOpacity,
					Values:   []float32{1, 0, 1},
					Times:    []float32{0, 0.5, 1},
					Eases:    []MotionEase{{Kind: MotionStep}, {Kind: MotionStep}},
					Duration: time.Second,
					Repeat:   10,
					Hold:     true,
					Begin:    t0,
				}},
			},
			{
				ID:      43,
				Parent:  42,
				Frame:   image.Rect(2, 2, 10, 10),
				Content: MotionContent{Kind: MotionRect, Color: color.NRGBA{R: 0, G: 128, B: 255, A: 255}},
			},
		},
	}

	var w Window
	w.canvas.window = true
	w.canvas.scale = 1
	fs := w.canvas.fs()
	fs.logical = Sz(200, 200)
	fs.offloadCaps = MotionCaps{Tracks: true, Frames: true, ClipFade: true}
	fs.nativeWindow = &w
	calls := 0
	sink := offloadSink{
		set:  func([]MotionLayer, MotionCommit) bool { calls++; return true },
		caps: fs.offloadCaps,
	}
	r := Rct(Pt(10, 10), Sz(20, 20))
	step := func() {
		fs.beginPass(nil)
		fs.offloadEnabled = true
		fs.coveredLoops = w.coveredLoops
		if !w.canvas.Offload(r, spec) {
			t.Fatal("Offload refused")
		}
		w.finishOffloads(fs, image.Rectangle{}, sink)
	}
	// Warm up backing buffers.
	step()
	if calls != 1 {
		t.Fatalf("warmup calls = %d, want 1", calls)
	}
	allocs := testing.AllocsPerRun(100, step)
	if calls != 1 {
		t.Fatalf("steady-state calls = %d, want 1 (all unchanged frames skipped)", calls)
	}
	if allocs != 0 {
		t.Fatalf("steady-state Canvas.Offload + finishOffloads allocated %.2f allocs/run, want 0", allocs)
	}
}

func BenchmarkOffloadSteadyStateFlush(b *testing.B) {
	t0 := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	spec := OffloadSpec{
		ID: 42,
		Layers: []MotionLayer{
			{
				ID:      42,
				Frame:   image.Rect(0, 0, 24, 24),
				Content: MotionContent{Kind: MotionRect, Color: color.NRGBA{R: 255, G: 255, B: 255, A: 255}},
				Tracks: []MotionTrack{{
					Property: MotionOpacity,
					Values:   []float32{1, 0, 1},
					Times:    []float32{0, 0.5, 1},
					Eases:    []MotionEase{{Kind: MotionStep}, {Kind: MotionStep}},
					Duration: time.Second,
					Repeat:   10,
					Hold:     true,
					Begin:    t0,
				}},
			},
			{
				ID:      43,
				Parent:  42,
				Frame:   image.Rect(2, 2, 10, 10),
				Content: MotionContent{Kind: MotionRect, Color: color.NRGBA{R: 0, G: 128, B: 255, A: 255}},
			},
			{
				ID:      44,
				Parent:  42,
				Frame:   image.Rect(6, 6, 18, 18),
				Content: MotionContent{Kind: MotionRect, Color: color.NRGBA{R: 128, G: 255, B: 0, A: 255}},
			},
		},
	}
	r := Rct(Pt(10, 10), Sz(24, 24))

	b.Run("unchanged", func(b *testing.B) {
		var w Window
		w.canvas.window = true
		w.canvas.scale = 1
		fs := w.canvas.fs()
		fs.logical = Sz(200, 200)
		fs.offloadCaps = MotionCaps{Tracks: true, Frames: true, ClipFade: true}
		fs.nativeWindow = &w
		submits := 0
		sink := offloadSink{
			set:  func([]MotionLayer, MotionCommit) bool { submits++; return true },
			caps: fs.offloadCaps,
		}
		step := func() {
			fs.beginPass(nil)
			fs.offloadEnabled = true
			fs.coveredLoops = w.coveredLoops
			w.canvas.Offload(r, spec)
			w.finishOffloads(fs, image.Rectangle{}, sink)
		}
		step()
		submits = 0
		b.ReportAllocs()
		for b.Loop() {
			step()
		}
		b.ReportMetric(float64(submits)/float64(b.N), "submits/op")
	})

	b.Run("changed", func(b *testing.B) {
		var w Window
		w.canvas.window = true
		w.canvas.scale = 1
		fs := w.canvas.fs()
		fs.logical = Sz(200, 200)
		fs.offloadCaps = MotionCaps{Tracks: true, Frames: true, ClipFade: true}
		fs.nativeWindow = &w
		submits := 0
		sink := offloadSink{
			set:  func([]MotionLayer, MotionCommit) bool { submits++; return true },
			caps: fs.offloadCaps,
		}
		var x float64
		step := func() {
			fs.beginPass(nil)
			fs.offloadEnabled = true
			fs.coveredLoops = w.coveredLoops
			x = 10 + float64(submits&1)
			w.canvas.Offload(Rct(Pt(x, 10), Sz(24, 24)), spec)
			w.finishOffloads(fs, image.Rectangle{}, sink)
		}
		step()
		step()
		submits = 0
		b.ReportAllocs()
		for b.Loop() {
			step()
		}
		b.ReportMetric(float64(submits)/float64(b.N), "submits/op")
	})

	b.Run("partial_unchanged", func(b *testing.B) {
		var w Window
		w.canvas.window = true
		w.canvas.scale = 1
		fs := w.canvas.fs()
		fs.logical = Sz(200, 200)
		fs.offloadCaps = MotionCaps{Tracks: true, Frames: true, ClipFade: true}
		fs.nativeWindow = &w
		submits := 0
		sink := offloadSink{
			set:  func([]MotionLayer, MotionCommit) bool { submits++; return true },
			caps: fs.offloadCaps,
		}
		otherSpec := OffloadSpec{
			ID:     99,
			Layers: []MotionLayer{{ID: 99, Frame: image.Rect(0, 0, 12, 12), Content: MotionContent{Kind: MotionRect, Color: color.NRGBA{R: 255, G: 0, B: 0, A: 255}}}},
		}
		rOther := Rct(Pt(140, 10), Sz(12, 12))
		damage := []Rect{r}

		// Initial whole pass installs both groups.
		fs.beginPass(nil)
		fs.offloadEnabled = true
		fs.coveredLoops = w.coveredLoops
		w.canvas.Offload(r, spec)
		w.canvas.Offload(rOther, otherSpec)
		w.finishOffloads(fs, image.Rectangle{}, sink)

		step := func() {
			fs.beginPass(nil)
			fs.offloadEnabled = true
			fs.partial = true
			fs.regions = damage
			fs.coveredLoops = w.coveredLoops
			w.canvas.Offload(r, spec)
			w.finishPartialOffloads(fs, damage, sink)
		}
		step()
		submits = 0
		b.ReportAllocs()
		for b.Loop() {
			step()
		}
		b.ReportMetric(float64(submits)/float64(b.N), "submits/op")
	})

	b.Run("fade_unchanged", func(b *testing.B) {
		var w Window
		w.canvas.window = true
		w.canvas.scale = 1
		fs := w.canvas.fs()
		fs.logical = Sz(200, 200)
		fs.offloadCaps = MotionCaps{Tracks: true, Frames: true, ClipFade: true}
		fs.nativeWindow = &w
		faded := w.canvas
		faded.window = false
		faded.clear = image.Rect(0, 40, 200, 160)
		faded.fade = &fadeClip{rect: image.Rect(0, 0, 200, 200), lead: 40, trail: 40}
		submits := 0
		sink := offloadSink{
			set:  func([]MotionLayer, MotionCommit) bool { submits++; return true },
			caps: fs.offloadCaps,
		}
		step := func() {
			fs.beginPass(nil)
			fs.offloadEnabled = true
			fs.coveredLoops = w.coveredLoops
			faded.Offload(r, spec)
			w.finishOffloads(fs, image.Rectangle{}, sink)
		}
		step()
		submits = 0
		b.ReportAllocs()
		for b.Loop() {
			step()
		}
		b.ReportMetric(float64(submits)/float64(b.N), "submits/op")
	})
}

func TestOffloadResidentSpritesZeroPinningAndSkip(t *testing.T) {
	t0 := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	const (
		spriteID   uint64 = 701
		flipbookID uint64 = 702
	)

	resident := make(map[[2]uint64]bool)
	setCalls := 0
	uploadedCalls := 0
	var gotSupportsResident, gotHasBefore, gotHasAfter bool
	var spriteWP, frame0WP, frame1WP weak.Pointer[image.RGBA]
	var spritePixWP, frame0PixWP weak.Pointer[byte]

	spec := OffloadSpec{
		ID: 700,
		Layers: []MotionLayer{
			{
				ID:      700,
				Frame:   image.Rect(0, 0, 24, 24),
				Content: MotionContent{Kind: MotionSprite, SpriteID: spriteID, SpriteVersion: 1},
			},
			{
				ID:      701,
				Parent:  700,
				Frame:   image.Rect(0, 0, 16, 16),
				Content: MotionContent{Kind: MotionFrames, SpriteID: flipbookID, SpriteVersion: 1},
				Tracks: []MotionTrack{{
					Property: MotionFrame,
					Values:   []float32{0, 1, 1},
					Times:    []float32{0, 0.5, 1},
					Eases:    []MotionEase{{Kind: MotionStep}, {Kind: MotionStep}},
					Duration: 500 * time.Millisecond,
					Repeat:   math.Inf(1),
					Hold:     true,
					Begin:    t0,
				}},
			},
		},
	}

	r := Rct(Pt(10, 10), Sz(24, 24))
	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(dst *Canvas, _ Rect) {
			gotSupportsResident = dst.SupportsResidentOffloadSprites()
			hasSp := dst.HasOffloadSprite(spriteID, 1)
			hasFb := dst.HasOffloadSprite(flipbookID, 1)
			if !hasSp && !hasFb {
				gotHasBefore = false
				sp := testOffloadSprite(16, 16, 255, 0, 0, 255)
				f0 := testOffloadSprite(16, 16, 0, 255, 0, 255)
				f1 := testOffloadSprite(16, 16, 0, 0, 255, 255)
				spriteWP = weak.Make(sp)
				frame0WP = weak.Make(f0)
				frame1WP = weak.Make(f1)
				spritePixWP = weak.Make(&sp.Pix[0])
				frame0PixWP = weak.Make(&f0.Pix[0])
				spec.Layers[0].Content.Sprite = sp
				spec.Layers[1].Content.Frames = []*image.RGBA{f0, f1}
				spec.OnUploaded = func() {
					uploadedCalls++
					spec.Layers[0].Content.Sprite = nil
					spec.Layers[1].Content.Frames = nil
					spec.OnUploaded = nil
				}
			} else {
				gotHasAfter = hasSp && hasFb
			}
			if !dst.Offload(r, spec) {
				t.Error("expected Offload to be accepted")
			}
		})
	}, Sz(160, 120))
	defer p.Close()

	p.SetMotionHook(func(layers []MotionLayer) bool {
		setCalls++
		for _, l := range layers {
			switch l.Content.Kind {
			case MotionSprite:
				if l.Content.Sprite == nil {
					if !resident[[2]uint64{l.Content.SpriteID, l.Content.SpriteVersion}] {
						return false
					}
				} else {
					resident[[2]uint64{l.Content.SpriteID, l.Content.SpriteVersion}] = true
				}
			case MotionFrames:
				if len(l.Content.Frames) == 0 {
					if !resident[[2]uint64{l.Content.SpriteID, l.Content.SpriteVersion}] {
						return false
					}
				} else {
					resident[[2]uint64{l.Content.SpriteID, l.Content.SpriteVersion}] = true
				}
			}
		}
		return true
	})
	p.SetMotionSpriteResidency(func(id, version uint64) bool {
		return resident[[2]uint64{id, version}]
	})

	// Frame 1: uploads CPU pixels, runs OnUploaded, strips all Window/flush pixel refs.
	p.Step(0)
	if !gotSupportsResident || gotHasBefore {
		t.Fatalf("frame 1 residency flags: supports=%v hasBefore=%v, want true and false", gotSupportsResident, gotHasBefore)
	}
	if setCalls != 1 || uploadedCalls != 1 {
		t.Fatalf("frame 1 counts: setCalls=%d uploadedCalls=%d, want 1 and 1", setCalls, uploadedCalls)
	}
	// Verify Window and offloadFlush retain zero *image.RGBA references.
	for i, l := range p.w.offloadLayers {
		if l.Content.Sprite != nil || l.Content.Frames != nil {
			t.Fatalf("w.offloadLayers[%d] still retains CPU pixels", i)
		}
	}
	for i, l := range p.w.offloadFlush.layers {
		if l.Content.Sprite != nil || l.Content.Frames != nil {
			t.Fatalf("w.offloadFlush.layers[%d] still retains CPU pixels", i)
		}
	}
	if len(p.w.offloadFlush.frames) != 0 {
		t.Fatalf("w.offloadFlush.frames has %d retained entries, want 0", len(p.w.offloadFlush.frames))
	}
	for i := range p.w.activeOffloads {
		if p.w.activeOffloads[i].onUploaded != nil {
			t.Fatalf("w.activeOffloads[%d] retained onUploaded closure", i)
		}
	}
	// Prove CPU *image.RGBA buffers and pixel backing arrays are GC-collected right after upload.
	for range 40 {
		runtime.GC()
		runtime.Gosched()
		if spriteWP.Value() == nil && frame0WP.Value() == nil && frame1WP.Value() == nil &&
			spritePixWP.Value() == nil && frame0PixWP.Value() == nil {
			break
		}
	}
	if spriteWP.Value() != nil || frame0WP.Value() != nil || frame1WP.Value() != nil ||
		spritePixWP.Value() != nil || frame0PixWP.Value() != nil {
		t.Fatalf("CPU pixels still pinned after upload: sprite=%v f0=%v f1=%v spPix=%v f0Pix=%v",
			spriteWP.Value() != nil, frame0WP.Value() != nil, frame1WP.Value() != nil,
			spritePixWP.Value() != nil, frame0PixWP.Value() != nil)
	}

	// Frame 2+: newly-stripped resident refs must match uploaded flush state and skip SetMotionLayers.
	for range 3 {
		p.Window().Repaint()
		p.Step(16 * time.Millisecond)
	}
	if !gotHasAfter {
		t.Fatal("expected HasOffloadSprite == true on subsequent frames")
	}
	if setCalls != 1 {
		t.Fatalf("resident refs triggered SetMotionLayers %d times, want 1", setCalls)
	}

	// Steady-state flush with keyed resident layers allocates 0 allocs/run.
	var sw Window
	sw.canvas.window = true
	sw.canvas.scale = 1
	sfs := sw.canvas.fs()
	sfs.logical = Sz(200, 200)
	sfs.offloadCaps = MotionCaps{Tracks: true, Frames: true, ClipFade: true, ResidentSprites: true}
	hasFn := func(id, version uint64) bool { return resident[[2]uint64{id, version}] }
	sfs.nativeWindow = &sw
	steadySubmits := 0
	steadySink := offloadSink{
		set:       func([]MotionLayer, MotionCommit) bool { steadySubmits++; return true },
		hasSprite: hasFn,
		caps:      sfs.offloadCaps,
	}
	steadyStep := func() {
		sfs.beginPass(nil)
		sfs.offloadEnabled = true
		sfs.offloadHasSprite = hasFn
		sfs.coveredLoops = sw.coveredLoops
		if !sw.canvas.Offload(r, spec) {
			t.Fatal("steady resident Offload refused")
		}
		sw.finishOffloads(sfs, image.Rectangle{}, steadySink)
	}
	steadyStep()
	if steadySubmits != 1 {
		t.Fatalf("steady warmup submits = %d, want 1", steadySubmits)
	}
	if allocs := testing.AllocsPerRun(100, steadyStep); allocs != 0 {
		t.Fatalf("steady-state keyed resident Offload allocated %.2f allocs/run, want 0", allocs)
	}
	if steadySubmits != 1 {
		t.Fatalf("steady-state keyed resident submits = %d, want 1", steadySubmits)
	}
}

func TestOffloadResidentRefRejectionRecovery(t *testing.T) {
	t.Run("eviction_race_and_tint_mismatch_recover_in_one_frame", func(t *testing.T) {
		const spriteID uint64 = 801
		resident := make(map[[2]uint64]bool)
		rejectNextResidentRef := false
		xPos := 10.0
		setCalls := 0
		uploadedCalls := 0
		pixelsSent := 0

		spec := OffloadSpec{
			ID: 800,
			Layers: []MotionLayer{{
				ID:      800,
				Frame:   image.Rect(0, 0, 16, 16),
				Content: MotionContent{Kind: MotionSprite, SpriteID: spriteID, SpriteVersion: 1},
			}},
		}

		p := NewWindowProbe(func() Widget {
			return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(dst *Canvas, _ Rect) {
				if !dst.HasOffloadSprite(spriteID, 1) {
					spec.Layers[0].Content.Sprite = testOffloadSprite(16, 16, 255, 128, 0, 255)
					spec.OnUploaded = func() {
						uploadedCalls++
						spec.Layers[0].Content.Sprite = nil
						spec.OnUploaded = nil
					}
				} else {
					spec.Layers[0].Content.Sprite = nil
					spec.OnUploaded = nil
				}
				dst.Offload(Rct(Pt(xPos, 10), Sz(16, 16)), spec)
			})
		}, Sz(160, 120))
		defer p.Close()

		p.SetMotionHook(func(layers []MotionLayer) bool {
			setCalls++
			for _, l := range layers {
				if l.Content.Kind == MotionSprite {
					if l.Content.Sprite == nil {
						if rejectNextResidentRef || !resident[[2]uint64{l.Content.SpriteID, l.Content.SpriteVersion}] {
							rejectNextResidentRef = false
							return false
						}
					} else {
						pixelsSent++
						resident[[2]uint64{l.Content.SpriteID, l.Content.SpriteVersion}] = true
					}
				}
			}
			return true
		})
		p.SetMotionSpriteResidency(func(id, version uint64) bool {
			return resident[[2]uint64{id, version}]
		})

		// Frame 1: initial upload.
		fr1 := p.Step(0)
		if fr1.Next || setCalls != 1 || pixelsSent != 1 || uploadedCalls != 1 {
			t.Fatalf("frame 1: next=%v set=%d pix=%d up=%d", fr1.Next, setCalls, pixelsSent, uploadedCalls)
		}

		// Frame 2: simulate eviction/tint-mismatch race where HasOffloadSprite returned true,
		// layer moved so SetMotionLayers runs, and SetMotionLayers rejects the resident ref
		// EVEN WHILE resident[801,1] remains true (covering both eviction race and tint mismatch).
		xPos = 24.0
		rejectNextResidentRef = true
		p.Window().Repaint()
		fr2 := p.Step(16 * time.Millisecond)
		if !fr2.Next {
			t.Fatal("rejected resident ref did not request recovery frame (Next=false)")
		}
		if setCalls != 2 || pixelsSent != 1 || uploadedCalls != 1 {
			t.Fatalf("rejected frame 2: set=%d pix=%d up=%d, want 2/1/1", setCalls, pixelsSent, uploadedCalls)
		}
		if len(p.w.activeOffloads) != 0 {
			t.Fatalf("rejected frame 2 left %d active offloads, want 0", len(p.w.activeOffloads))
		}

		// Frame 3: recovery frame forces HasOffloadSprite=false -> widget supplies CPU pixels -> succeeds!
		fr3 := p.Step(16 * time.Millisecond)
		if fr3.Next {
			t.Fatal("recovery frame still requested Next=true")
		}
		if setCalls != 3 || pixelsSent != 2 || uploadedCalls != 2 {
			t.Fatalf("recovery frame 3: set=%d pix=%d up=%d, want 3/2/2", setCalls, pixelsSent, uploadedCalls)
		}
		if len(p.w.activeOffloads) != 1 || p.w.offloadLayers[0].Content.Sprite != nil {
			t.Fatalf("after recovery: active=%d spriteNil=%v", len(p.w.activeOffloads), p.w.offloadLayers[0].Content.Sprite == nil)
		}
	})

	t.Run("partial_pass_surviving_evicted_layer_recovers", func(t *testing.T) {
		const spriteID uint64 = 811
		resident := make(map[[2]uint64]bool)
		rA := Rct(Pt(8, 8), Sz(16, 16))
		rB := Rct(Pt(100, 8), Sz(16, 16))
		colB := color.NRGBA{R: 10, G: 20, B: 30, A: 255}
		pixelsSent := 0

		specA := OffloadSpec{
			ID: 810,
			Layers: []MotionLayer{{
				ID:      810,
				Frame:   image.Rect(0, 0, 16, 16),
				Content: MotionContent{Kind: MotionSprite, SpriteID: spriteID, SpriteVersion: 1},
			}},
		}
		widgetA := FromFuncs(func(c Constraints, _ Env) Size { return c.Constrain(rA.Size) }, func(dst *Canvas, r Rect) {
			if !dst.HasOffloadSprite(spriteID, 1) {
				specA.Layers[0].Content.Sprite = testOffloadSprite(16, 16, 255, 0, 0, 255)
				specA.OnUploaded = func() {
					specA.Layers[0].Content.Sprite = nil
					specA.OnUploaded = nil
				}
			} else {
				specA.Layers[0].Content.Sprite = nil
				specA.OnUploaded = nil
			}
			dst.Offload(r, specA)
		})
		widgetB := FromFuncs(func(c Constraints, _ Env) Size { return c.Constrain(rB.Size) }, func(dst *Canvas, r Rect) {
			dst.Offload(r, OffloadSpec{
				ID: 812,
				Layers: []MotionLayer{{
					ID:      812,
					Frame:   image.Rect(0, 0, 16, 16),
					Content: MotionContent{Kind: MotionRect, Color: colB},
				}},
			})
		})
		p := NewWindowProbe(func() Widget {
			return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(dst *Canvas, _ Rect) {
				dst.Paint(widgetA, rA)
				dst.Paint(widgetB, rB)
			})
		}, Sz(200, 80))
		defer p.Close()

		p.SetMotionHook(func(layers []MotionLayer) bool {
			for _, l := range layers {
				if l.Content.Kind == MotionSprite {
					if l.Content.Sprite == nil {
						if !resident[[2]uint64{l.Content.SpriteID, l.Content.SpriteVersion}] {
							return false
						}
					} else {
						pixelsSent++
						resident[[2]uint64{l.Content.SpriteID, l.Content.SpriteVersion}] = true
					}
				}
			}
			return true
		})
		p.SetMotionSpriteResidency(func(id, version uint64) bool {
			return resident[[2]uint64{id, version}]
		})

		p.Step(0)
		if pixelsSent != 1 || len(p.w.activeOffloads) != 2 {
			t.Fatalf("initial: pixelsSent=%d active=%d", pixelsSent, len(p.w.activeOffloads))
		}

		// Evict group A from GPU, then partially repaint only group B.
		delete(resident, [2]uint64{spriteID, 1})
		colB = color.NRGBA{R: 200, G: 100, B: 50, A: 255}
		p.Window().RepaintRect(rB)
		fr2 := p.Step(16 * time.Millisecond)
		if !fr2.Next {
			t.Fatal("partial pass with evicted surviving resident layer did not request whole recovery")
		}

		// Recovery whole frame re-uploads group A and preserves group B.
		fr3 := p.Step(16 * time.Millisecond)
		if fr3.Painted != FrameWhole || fr3.Next || pixelsSent != 2 || len(p.w.activeOffloads) != 2 {
			t.Fatalf("recovery: painted=%v next=%v pixelsSent=%d active=%d", fr3.Painted, fr3.Next, pixelsSent, len(p.w.activeOffloads))
		}
	})

	t.Run("permanent_rejection_does_not_spin_infinitely", func(t *testing.T) {
		const spriteID uint64 = 821
		failAll := false
		setCalls := 0
		resident := map[[2]uint64]bool{{spriteID, 1}: true}

		p := NewWindowProbe(func() Widget {
			return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(dst *Canvas, _ Rect) {
				var sp *image.RGBA
				if !dst.HasOffloadSprite(spriteID, 1) {
					sp = testOffloadSprite(8, 8, 255, 255, 255, 255)
				}
				dst.Offload(Rct(Pt(4, 4), Sz(8, 8)), OffloadSpec{
					ID: 820,
					Layers: []MotionLayer{{
						ID:      820,
						Frame:   image.Rect(0, 0, 8, 8),
						Content: MotionContent{Kind: MotionSprite, SpriteID: spriteID, SpriteVersion: 1, Sprite: sp},
					}},
				})
			})
		}, Sz(80, 80))
		defer p.Close()

		p.SetMotionHook(func(layers []MotionLayer) bool {
			setCalls++
			return !failAll
		})
		p.SetMotionSpriteResidency(func(id, version uint64) bool {
			return resident[[2]uint64{id, version}]
		})

		failAll = true
		fr1 := p.Step(0) // resident ref rejected -> schedules 1 recovery frame
		if !fr1.Next {
			t.Fatal("expected 1 recovery frame after resident ref rejection")
		}
		fr2 := p.Step(16 * time.Millisecond) // full CPU pixels still rejected -> must stop
		if fr2.Next {
			t.Fatal("permanent SetMotionLayers failure spun into infinite recovery loop")
		}
		if setCalls != 2 {
			t.Fatalf("setCalls = %d, want 2", setCalls)
		}
	})
}

// A FramePartial pass with multiple damage rects re-traverses the widget tree
// once per damage rect. Draws below an offloaded widget in a second damage
// rect must not falsely mark the watch armed by the first damage rect covered.
func TestPartialPaintMultiDamageDoesNotSelfCoverOffload(t *testing.T) {
	const loopID uint64 = 901
	var coverAbove bool
	rWrap := Rct(Pt(10, 40), Sz(200, 40))
	rLeft := Rct(Pt(15, 45), Sz(30, 30))
	rRight := Rct(Pt(160, 45), Sz(30, 30))

	p := NewWindowProbe(func() Widget {
		child := FromFuncs(func(c Constraints, _ Env) Size { return rWrap.Size }, func(dst *Canvas, r Rect) {
			// Background fills painted BELOW the wrapper's Offload call.
			dst.FillRect(rLeft, color.NRGBA{R: 40, G: 80, B: 120, A: 255})
			dst.FillRect(rRight, color.NRGBA{R: 80, G: 120, B: 40, A: 255})
		})
		wrapper := FromFuncs(func(c Constraints, env Env) Size {
			return MeasureWidget(child, Tight(rWrap.Size), env)
		}, func(dst *Canvas, r Rect) {
			dst.Paint(child, r)
			dst.Offload(r, OffloadSpec{
				ID: loopID,
				Layers: []MotionLayer{{
					ID:      loopID,
					Frame:   image.Rect(0, 0, int(r.Size.W), int(r.Size.H)),
					Content: MotionContent{Kind: MotionSprite, Sprite: testOffloadSprite(8, 8, 255, 255, 255, 255)},
				}},
			})
		})
		return FromFuncs(func(c Constraints, env Env) Size {
			MeasureWidget(wrapper, Tight(rWrap.Size), env)
			return c.Max()
		}, func(dst *Canvas, _ Rect) {
			dst.Paint(wrapper, rWrap)
			if coverAbove {
				dst.FillRect(rRight, color.NRGBA{R: 255, G: 0, B: 0, A: 255})
			}
		})
	}, Sz(240, 120))
	defer p.Close()

	var last []MotionLayer
	p.SetMotionHook(func(layers []MotionLayer) bool {
		last = append(last[:0], layers...)
		return true
	})

	p.Step(0)
	if len(last) != 1 {
		t.Fatalf("initial offload layers = %d, want 1", len(last))
	}

	// Dirty two disjoint rects both inside rWrap -> paintDamage iterates twice.
	p.Window().RepaintRect(rLeft)
	p.Window().RepaintRect(rRight)
	fr := p.Step(16 * time.Millisecond)
	if fr.Painted != FramePartial {
		t.Fatalf("expected FramePartial (no false self-cover retry), got %v", fr.Painted)
	}
	if len(last) != 1 || len(p.w.activeOffloads) != 1 || p.w.coveredLoops[loopID] {
		t.Fatalf("offload dropped on multi-damage partial pass: layers=%d active=%d covered=%v",
			len(last), len(p.w.activeOffloads), p.w.coveredLoops[loopID])
	}

	// Now paint a real occluder ABOVE wrapper in the second damage rect -> must detect cover.
	coverAbove = true
	p.Window().RepaintRect(rLeft)
	p.Window().RepaintRect(rRight)
	fr2 := p.Step(16 * time.Millisecond)
	if fr2.Painted != FrameWhole || !p.w.coveredLoops[loopID] {
		t.Fatalf("expected real occluder in second damage rect to trigger whole fallback and cover loop, got painted=%v covered=%v",
			fr2.Painted, p.w.coveredLoops[loopID])
	}
}

func TestOffloadCoverDetectsTextLinesAndStrokes(t *testing.T) {
	red := color.NRGBA{R: 220, G: 40, B: 40, A: 255}
	var strokePath Path
	strokePath.MoveTo(10, 22)
	strokePath.LineTo(60, 22)

	var localPath Path
	localPath.MoveTo(0, 0)
	localPath.LineTo(50, 0)

	cases := []struct {
		name string
		draw func(dst *Canvas)
	}{
		{"DrawText", func(dst *Canvas) { dst.DrawText("Overlay", nil, 14, Pt(14, 16), red) }},
		{"DrawTextStyle", func(dst *Canvas) { dst.DrawTextStyle("Overlay", TextStyle{Size: 14, Color: red}, Pt(14, 16)) }},
		{"DrawTextCells", func(dst *Canvas) { dst.DrawTextCells("Overlay", TextStyle{Size: 14, Color: red}, Pt(14, 16), 8) }},
		{"StrokeLine", func(dst *Canvas) { dst.StrokeLine(Pt(10, 22), Pt(60, 22), 2, red) }},
		{"StrokePath", func(dst *Canvas) { dst.StrokePath(&strokePath, 2, red) }},
		{"StrokePathAt", func(dst *Canvas) { dst.StrokePathAt(&localPath, Pt(10, 22), 2, red) }},
		{"StrokeRoundRect_crossing", func(dst *Canvas) { dst.StrokeRoundRect(Rct(Pt(20, 10), Sz(60, 40)), 4, 2, red) }},
		{"StrokeRoundRect_corner_arc", func(dst *Canvas) { dst.StrokeRoundRect(Rct(Pt(6, 2), Sz(100, 100)), 40, 2, red) }},
		{"StrokeCircle_crossing", func(dst *Canvas) { dst.StrokeCircle(Pt(40, 22), 14, 2, red) }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			loopID := NextNativeLoopID()
			covering := State(false)
			p := NewWindowProbe(func() Widget {
				return Reactive(func() Widget {
					on := reactive.Get(covering)
					loopWidget := FromFuncs(func(c Constraints, _ Env) Size {
						return Sz(24, 24)
					}, func(dst *Canvas, r Rect) {
						if !dst.Offload(r, OffloadSpec{
							ID: loopID,
							Layers: []MotionLayer{{
								ID:      loopID,
								Content: MotionContent{Kind: MotionRect, Color: red},
							}},
						}) {
							_ = Paced(16 * time.Millisecond)
						}
					})
					return FromFuncs(func(c Constraints, env Env) Size {
						MeasureWidget(loopWidget, Loose(c.Max()), env)
						return c.Max()
					}, func(dst *Canvas, _ Rect) {
						dst.Paint(loopWidget, Rct(Pt(16, 12), Sz(24, 24)))
						if on {
							tc.draw(dst)
						}
					})
				})
			}, Sz(120, 80))
			defer p.Close()

			var last []MotionLayer
			p.SetMotionHook(func(layers []MotionLayer) bool {
				last = append(last[:0], layers...)
				return true
			})

			p.Step(0)
			if len(last) != 1 || p.w.coveredLoops[loopID] {
				t.Fatalf("uncovered: layers=%d covered=%v, want 1 uncovered", len(last), p.w.coveredLoops[loopID])
			}

			reactive.Set(covering, true)
			p.Step(16 * time.Millisecond)
			if len(last) != 0 || !p.w.coveredLoops[loopID] {
				t.Fatalf("covered by %s: layers=%d covered=%v, want 0 and covered", tc.name, len(last), p.w.coveredLoops[loopID])
			}

			reactive.Set(covering, false)
			p.Step(16 * time.Millisecond)
			p.Step(16 * time.Millisecond)
			if len(last) != 1 || p.w.coveredLoops[loopID] {
				t.Fatalf("after %s removed: layers=%d covered=%v, want re-promoted", tc.name, len(last), p.w.coveredLoops[loopID])
			}
		})
	}
}

func TestOffloadHollowBorderAndRingDoNotCoverInteriorLoop(t *testing.T) {
	red := color.NRGBA{R: 220, G: 40, B: 40, A: 255}
	cases := []struct {
		name string
		draw func(dst *Canvas)
	}{
		{"StrokeRoundRect_around", func(dst *Canvas) { dst.StrokeRoundRect(Rct(Pt(4, 4), Sz(92, 92)), 8, 2, red) }},
		{"StrokeRoundRect_large_radius_around", func(dst *Canvas) { dst.StrokeRoundRect(Rct(Pt(4, 4), Sz(92, 92)), 46, 2, red) }},
		{"StrokeCircle_around", func(dst *Canvas) { dst.StrokeCircle(Pt(50, 50), 40, 2, red) }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			loopID := NextNativeLoopID()
			p := NewWindowProbe(func() Widget {
				loopWidget := FromFuncs(func(c Constraints, _ Env) Size {
					return Sz(16, 16)
				}, func(dst *Canvas, r Rect) {
					dst.Offload(r, OffloadSpec{
						ID: loopID,
						Layers: []MotionLayer{{
							ID:      loopID,
							Content: MotionContent{Kind: MotionRect, Color: red},
						}},
					})
				})
				return FromFuncs(func(c Constraints, env Env) Size {
					MeasureWidget(loopWidget, Loose(c.Max()), env)
					return c.Max()
				}, func(dst *Canvas, _ Rect) {
					dst.Paint(loopWidget, Rct(Pt(42, 42), Sz(16, 16)))
					tc.draw(dst)
				})
			}, Sz(100, 100))
			defer p.Close()

			var last []MotionLayer
			p.SetMotionHook(func(layers []MotionLayer) bool {
				last = append(last[:0], layers...)
				return true
			})

			p.Step(0)
			if len(last) != 1 || p.w.coveredLoops[loopID] {
				t.Fatalf("%s falsely covered interior loop: layers=%d covered=%v", tc.name, len(last), p.w.coveredLoops[loopID])
			}
		})
	}
}

func TestStrokeAndTextDoNotOccludeNativeViewPassThrough(t *testing.T) {
	v := &fakeUnderlayView{}
	host := NewNativeHost(v)
	defer host.Close()

	p := NewWindowProbe(func() Widget {
		slot := Native(host)
		return FromFuncs(func(c Constraints, env Env) Size {
			MeasureWidget(slot, Tight(Sz(100, 80)), env)
			return c.Max()
		}, func(dst *Canvas, _ Rect) {
			dst.Paint(slot, Rct(Pt(10, 10), Sz(100, 80)))
			dst.StrokeRoundRect(Rct(Pt(10, 10), Sz(100, 80)), 6, 2, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
			dst.StrokeLine(Pt(10, 50), Pt(110, 50), 1, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
			dst.DrawText("Overlay", nil, 14, Pt(20, 20), color.NRGBA{R: 255, G: 255, B: 255, A: 255})
		})
	}, Sz(140, 100))
	defer p.Close()
	p.SetSupportsUnderlay(true)

	p.Step(0)
	pt := p.WebViewPassThrough()
	want := image.Rect(10, 10, 110, 90)
	if len(pt) != 1 || pt[0] != want {
		t.Fatalf("pass-through rects = %v, want [%v] (strokes/text must not punch out underlay hit region)", pt, want)
	}
}

type fakeUnderlayView struct{}

func (*fakeUnderlayView) Attach(NativeAttachment) error { return nil }
func (*fakeUnderlayView) Place(NativePlacement)         {}
func (*fakeUnderlayView) Detach()                       {}

func TestOffloadStatsSkipDiscardedPassAndRejectedSink(t *testing.T) {
	red := color.NRGBA{R: 220, G: 40, B: 40, A: 255}
	loopID := NextNativeLoopID()
	cover := State(false)
	acceptSink := true

	p := NewWindowProbe(func() Widget {
		return Reactive(func() Widget {
			on := reactive.Get(cover)
			loopWidget := FromFuncs(func(c Constraints, _ Env) Size {
				return Sz(20, 20)
			}, func(dst *Canvas, r Rect) {
				if !dst.Offload(r, OffloadSpec{
					ID:     loopID,
					Layers: []MotionLayer{{ID: loopID, Content: MotionContent{Kind: MotionRect, Color: red}}},
				}) {
					_ = Paced(16 * time.Millisecond)
				}
			})
			return FromFuncs(func(c Constraints, env Env) Size {
				MeasureWidget(loopWidget, Loose(c.Max()), env)
				return c.Max()
			}, func(dst *Canvas, _ Rect) {
				dst.Paint(loopWidget, Rct(Pt(10, 10), Sz(20, 20)))
				if on {
					dst.FillRect(Rct(Pt(10, 10), Sz(20, 20)), color.Black)
				}
			})
		})
	}, Sz(100, 100))
	defer p.Close()

	p.SetMotionHook(func([]MotionLayer) bool { return acceptSink })

	// 1. Rejected sink must not increment Offloaded.
	acceptSink = false
	before := framestats.Read().Offloaded
	p.Step(0)
	if got := framestats.Read().Offloaded - before; got != 0 {
		t.Fatalf("rejected sink incremented Offloaded by %d, want 0", got)
	}

	// 2. Covered pass (retried to fallback) must not increment Offloaded.
	acceptSink = true
	reactive.Set(cover, true)
	before = framestats.Read().Offloaded
	p.Step(16 * time.Millisecond)
	if got := framestats.Read().Offloaded - before; got != 0 {
		t.Fatalf("covered retry incremented Offloaded by %d, want 0", got)
	}

	// 3. Uncovered accepted pass increments Offloaded once.
	reactive.Set(cover, false)
	before = framestats.Read().Offloaded
	p.Step(16 * time.Millisecond)
	p.Step(16 * time.Millisecond)
	if got := framestats.Read().Offloaded - before; got < 1 {
		t.Fatalf("accepted pass incremented Offloaded by %d, want >= 1", got)
	}
}

func TestOffloadCoveredWatchClaimsEndOnRetry(t *testing.T) {
	c := Canvas{window: true, scale: 1}
	f := c.fs()
	f.offloadEnabled = true
	f.logical = Sz(80, 80)
	f.beginPass(nil)
	f.coveredLoops = map[uint64]bool{1: true, 2: true}
	r := Rct(Pt(8, 8), Sz(16, 16))
	submit := func(id uint64) bool {
		return c.Offload(r, OffloadSpec{ID: id, Layers: []MotionLayer{{ID: id}}})
	}
	if c.CanOffload(r, 1) || submit(2) || !submit(3) {
		t.Fatal("expected two covered watches and one accepted group")
	}
	token := widgetseal.Token{}
	for _, id := range []uint64{1, 2, 3} {
		if !c.InternalOffloadSubmitted(id, token) {
			t.Errorf("ID %d must be reserved until retry", id)
		}
	}
	f.resetTreePass(&c, false)
	clear(f.coveredLoops)
	for _, id := range []uint64{1, 2, 3} {
		if c.InternalOffloadSubmitted(id, token) || !submit(id) {
			t.Fatalf("retry could not reuse ID %d", id)
		}
	}
	if len(f.offloads) != 3 {
		t.Fatalf("retry retained %d groups, want 3", len(f.offloads))
	}
}

func TestOffloadSubmissionWithoutCanvas(t *testing.T) {
	var c *Canvas
	if c.InternalOffloadSubmitted(1, widgetseal.Token{}) {
		t.Fatal("nil canvas reported a submitted ID")
	}
}
