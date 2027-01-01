package chat

import (
	"image"
	"image/color"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/widget"
)

func TestTraceShimmerOffloadsToCompositorAndReachesIdle(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 500_000_000, time.UTC)
	defer ggui.SetClock(func() time.Time { return now })()

	steps := ggui.State([]TraceStep{{ID: "run", Title: "Compiling shaders", Status: TraceRunning}})
	reduced := ggui.State(false)
	trace := Trace().BindSteps(steps)
	p := ggui.NewWindowProbe(func() ggui.Widget {
		return ggui.Reactive(func() ggui.Widget {
			return ggui.Provide(ggui.ReducedMotionKey, reactive.Get(reduced), widget.Column(trace))
		})
	}, ggui.Sz(320, 120))
	defer p.Close()

	var latest []ggui.MotionLayer
	p.SetMotionHook(func(loops []ggui.MotionLayer) bool {
		latest = slices.Clone(loops)
		return true
	})

	// Running trace title offloads into 4 parented layers and stays 0 fps idle.
	fr := p.Step(0)
	if fr.Next || !fr.Wake.IsZero() {
		t.Fatalf("offloaded shimmer asked Next=%v Wake=%v, want 0 fps idle", fr.Next, fr.Wake)
	}
	if !trace.rows["run"].shimmering {
		t.Fatal("running trace row did not record shimmering=true")
	}
	if len(latest) != 4 {
		t.Fatalf("shimmer registered %d layers, want 4", len(latest))
	}
	root, sweep, band, glyphs := latest[0], latest[1], latest[2], latest[3]
	if sweep.Parent != root.ID || band.Parent != sweep.ID || glyphs.Parent != band.ID {
		t.Fatalf("unexpected parent chain: %+v", latest)
	}
	if band.ClipFade.Left <= 0 || band.ClipFade.Right <= 0 ||
		len(band.Tracks) != 1 || band.Tracks[0].Property != ggui.MotionOpacity || band.Tracks[0].Values[0] != 0.8 {
		t.Fatalf("shimmer band layer = %+v", band)
	}
	if len(sweep.Tracks) != 1 || len(glyphs.Tracks) != 1 {
		t.Fatalf("expected TranslateX tracks on sweep and glyphs: %+v, %+v", sweep.Tracks, glyphs.Tracks)
	}
	if sweep.Tracks[0].Property != ggui.MotionTranslateX || glyphs.Tracks[0].Property != ggui.MotionTranslateX ||
		sweep.Tracks[0].Values[1] <= 0 || sweep.Tracks[0].Values[1] != -glyphs.Tracks[0].Values[1] ||
		!math.IsInf(sweep.Tracks[0].Repeat, 1) || sweep.Tracks[0].Duration != shimmerPeriod {
		t.Fatalf("shimmer sweep/counter-sweep tracks mismatch: %+v vs %+v", sweep.Tracks[0], glyphs.Tracks[0])
	}
	if glyphs.Content.Kind != ggui.MotionSprite || glyphs.Content.Sprite == nil || glyphs.Content.SpriteID == 0 || glyphs.Content.SpriteVersion == 0 {
		t.Fatalf("shimmer glyph sprite missing: %+v", glyphs.Content)
	}
	nonZero := false
	for i := 3; i < len(glyphs.Content.Sprite.Pix); i += 4 {
		if glyphs.Content.Sprite.Pix[i] > 0 {
			nonZero = true
			break
		}
	}
	if !nonZero {
		t.Fatal("shimmer glyph sprite has all-zero alpha")
	}

	// Without ClipFade support, shimmer falls back cleanly to GPU stepping.
	p.SetMotionCaps(ggui.MotionCaps{Tracks: true})
	reactive.Set(steps, []TraceStep{{ID: "run", Title: "Compiling shaders", Status: TraceRunning}})
	fr = p.Step(16 * time.Millisecond)
	if len(latest) != 0 {
		t.Fatalf("without ClipFade support shimmer registered %d layers, want 0", len(latest))
	}
	if fr.Wake.IsZero() {
		t.Fatal("shimmer GPU fallback without ClipFade did not schedule paced wake")
	}

	// Restore ClipFade and mark step completed: shimmer layers and CPU sprite clear.
	p.SetMotionCaps(ggui.MotionCaps{Tracks: true, Frames: true, ClipFade: true})
	reactive.Set(steps, []TraceStep{{ID: "run", Title: "Compiling shaders", Status: TraceCompleted}})
	fr = p.Step(16 * time.Millisecond)
	if len(latest) != 0 || fr.Next || !fr.Wake.IsZero() {
		t.Fatalf("completed step: loops=%d Next=%v Wake=%v, want 0 loops and idle", len(latest), fr.Next, fr.Wake)
	}
	if trace.rows["run"].shimmer.sprite != nil {
		t.Fatal("completed trace row retained CPU shimmer sprite")
	}
}

func TestAttachmentShimmerResidentSpritesAndRebuildStability(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	defer ggui.SetClock(func() time.Time { return now })()

	tick := ggui.State(0)
	state := ggui.State(AttachmentUploading)
	var cur *AttachmentWidget
	p := ggui.NewWindowProbe(func() ggui.Widget {
		return ggui.Reactive(func() ggui.Widget {
			_ = reactive.Get(tick)
			cur = Attachment("report.pdf", "1.2 MB").BindState(state)
			return cur
		})
	}, ggui.Sz(320, 100))
	defer p.Close()

	type spriteKey struct{ id, ver uint64 }
	resident := map[spriteKey]bool{}
	setCalls := 0
	var latest []ggui.MotionLayer
	p.SetMotionHook(func(loops []ggui.MotionLayer) bool {
		setCalls++
		latest = slices.Clone(loops)
		for _, l := range loops {
			if l.Content.Kind == ggui.MotionSprite && l.Content.Sprite != nil && l.Content.SpriteID != 0 && l.Content.SpriteVersion != 0 {
				resident[spriteKey{l.Content.SpriteID, l.Content.SpriteVersion}] = true
			}
		}
		return true
	})
	p.SetMotionSpriteResidency(func(id, ver uint64) bool {
		return resident[spriteKey{id, ver}]
	})

	// First frame uploads the sprite, reaches idle, and drops CPU pixel buffer via OnUploaded.
	fr := p.Step(0)
	if fr.Next || !fr.Wake.IsZero() || len(latest) != 4 || setCalls != 1 {
		t.Fatalf("frame 1: loops=%d setCalls=%d Next=%v Wake=%v, want 4 loops, 1 submit, idle", len(latest), setCalls, fr.Next, fr.Wake)
	}
	if cur.shimmer.sprite != nil {
		t.Fatal("resident upload did not drop CPU shimmer sprite via OnUploaded")
	}
	firstRootID := latest[0].ID
	firstSpriteID := latest[3].Content.SpriteID
	firstSpriteVer := latest[3].Content.SpriteVersion

	// Reactive rebuild allocates a brand-new AttachmentWidget; retained slot
	// keeps layer IDs, skips CPU rasterization, and elides redundant SetMotionLayers.
	reactive.Set(tick, 1)
	fr = p.Step(16 * time.Millisecond)
	if fr.Next || !fr.Wake.IsZero() {
		t.Fatalf("frame 2: Next=%v Wake=%v, want idle", fr.Next, fr.Wake)
	}
	if cur.shimmer.ids[0] != firstRootID || cur.shimmer.spriteID != firstSpriteID || cur.shimmer.spriteVer != firstSpriteVer {
		t.Fatalf("reactive rebuild changed shimmer IDs: got (%d, %d, %d), want (%d, %d, %d)",
			cur.shimmer.ids[0], cur.shimmer.spriteID, cur.shimmer.spriteVer,
			firstRootID, firstSpriteID, firstSpriteVer)
	}
	if cur.shimmer.sprite != nil {
		t.Fatal("resident rebuild re-rasterized CPU sprite pixels")
	}
	if setCalls != 1 {
		t.Fatalf("unchanged resident rebuild submitted SetMotionLayers %d times, want 1", setCalls)
	}

	// Moving to AttachmentDone removes shimmer layers.
	reactive.Set(state, AttachmentDone)
	fr = p.Step(16 * time.Millisecond)
	if len(latest) != 0 || fr.Next || !fr.Wake.IsZero() {
		t.Fatalf("done attachment: loops=%d Next=%v Wake=%v, want 0 loops and idle", len(latest), fr.Next, fr.Wake)
	}
}

func TestTraceShimmerResidentSpriteMovedReusesWithoutCPUPixels(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	defer ggui.SetClock(func() time.Time { return now })()

	pad := ggui.State(0.0)
	trace := Trace(TraceStep{ID: "run", Title: "Compiling shaders", Status: TraceRunning})
	p := ggui.NewWindowProbe(func() ggui.Widget {
		return ggui.Reactive(func() ggui.Widget {
			return widget.Padding(widget.Column(trace), reactive.Get(pad), 0, 0, 0)
		})
	}, ggui.Sz(320, 120))
	defer p.Close()

	type spriteKey struct{ id, ver uint64 }
	resident := map[spriteKey]bool{}
	setCalls := 0
	var latest []ggui.MotionLayer
	p.SetMotionHook(func(loops []ggui.MotionLayer) bool {
		setCalls++
		latest = slices.Clone(loops)
		for _, l := range loops {
			if l.Content.Kind == ggui.MotionSprite && l.Content.Sprite != nil && l.Content.SpriteID != 0 && l.Content.SpriteVersion != 0 {
				resident[spriteKey{l.Content.SpriteID, l.Content.SpriteVersion}] = true
			}
		}
		return true
	})
	p.SetMotionSpriteResidency(func(id, ver uint64) bool {
		return resident[spriteKey{id, ver}]
	})

	p.Step(0)
	if len(latest) != 4 || setCalls != 1 || latest[3].Content.Sprite == nil {
		t.Fatalf("frame 1: loops=%d setCalls=%d sprite=%v", len(latest), setCalls, latest[3].Content.Sprite)
	}

	// Shifting the trace row forces a new SetMotionLayers submission, which
	// must reference the resident GPU sprite with Sprite == nil.
	reactive.Set(pad, 20.0)
	fr := p.Step(16 * time.Millisecond)
	if fr.Next || !fr.Wake.IsZero() || len(latest) != 4 || setCalls != 2 {
		t.Fatalf("frame 2: loops=%d setCalls=%d Next=%v Wake=%v", len(latest), setCalls, fr.Next, fr.Wake)
	}
	if latest[3].Content.Sprite != nil {
		t.Fatal("moved shimmer re-uploaded CPU sprite instead of referencing resident GPU sprite")
	}
}

func TestTraceShimmerPrependRunningRowKeepsDistinctIDs(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	defer ggui.SetClock(func() time.Time { return now })()

	steps := ggui.State([]TraceStep{
		{ID: "step-a", Title: "Compiling shaders", Status: TraceRunning},
	})
	trace := Trace().BindSteps(steps)
	p := ggui.NewWindowProbe(func() ggui.Widget {
		return widget.Column(trace)
	}, ggui.Sz(320, 160))
	defer p.Close()

	var latest []ggui.MotionLayer
	p.SetMotionHook(func(loops []ggui.MotionLayer) bool {
		latest = slices.Clone(loops)
		return true
	})

	p.Step(0)
	if len(latest) != 4 {
		t.Fatalf("frame 1 layers = %d, want 4", len(latest))
	}
	aRootID := latest[0].ID
	aSpriteID := latest[3].Content.SpriteID

	// Prepend a new running step with the exact same title and geometry at
	// step-a's previous rect. Both rows must have distinct root and sprite IDs.
	reactive.Set(steps, []TraceStep{
		{ID: "step-b", Title: "Compiling shaders", Status: TraceRunning},
		{ID: "step-a", Title: "Compiling shaders", Status: TraceRunning},
	})
	fr := p.Step(16 * time.Millisecond)
	if fr.Next || !fr.Wake.IsZero() {
		t.Fatalf("prepended running trace asked Next=%v Wake=%v, want idle", fr.Next, fr.Wake)
	}
	if len(latest) != 8 {
		t.Fatalf("frame 2 layers = %d, want 8 (two independent 4-layer shimmers)", len(latest))
	}
	rootIDs := map[uint64]bool{}
	spriteIDs := map[uint64]bool{}
	for _, l := range latest {
		if l.Parent == 0 {
			rootIDs[l.ID] = true
		}
		if l.Content.Kind == ggui.MotionSprite {
			spriteIDs[l.Content.SpriteID] = true
		}
	}
	if len(rootIDs) != 2 || !rootIDs[aRootID] {
		t.Fatalf("expected 2 distinct root IDs including %d, got %v", aRootID, rootIDs)
	}
	if len(spriteIDs) != 2 || !spriteIDs[aSpriteID] {
		t.Fatalf("expected 2 distinct sprite IDs including %d, got %v", aSpriteID, spriteIDs)
	}
}

func TestAttachmentShimmerPrependIdenticalTitleKeepsDistinctIDs(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	defer ggui.SetClock(func() time.Time { return now })()

	a := Attachment("report.pdf", "1.2 MB").State(AttachmentUploading)
	b := Attachment("report.pdf", "1.2 MB").State(AttachmentUploading)
	showTwo := ggui.State(false)
	p := ggui.NewWindowProbe(func() ggui.Widget {
		return ggui.Reactive(func() ggui.Widget {
			if reactive.Get(showTwo) {
				return widget.Column(b, a)
			}
			return widget.Column(a)
		})
	}, ggui.Sz(320, 200))
	defer p.Close()

	var latest []ggui.MotionLayer
	p.SetMotionHook(func(loops []ggui.MotionLayer) bool {
		latest = slices.Clone(loops)
		return true
	})

	p.Step(0)
	if len(latest) != 4 {
		t.Fatalf("frame 1 layers = %d, want 4", len(latest))
	}

	// Prepend b with identical title at a's old rect; move semantics must prevent
	// b and a from ever sharing compositor root or sprite IDs.
	reactive.Set(showTwo, true)
	p.Step(16 * time.Millisecond)
	if len(latest) != 8 {
		t.Fatalf("frame 2 layers = %d, want 8", len(latest))
	}
	rootIDs := map[uint64]bool{}
	spriteIDs := map[uint64]bool{}
	for _, l := range latest {
		if l.Parent == 0 {
			rootIDs[l.ID] = true
		}
		if l.Content.Kind == ggui.MotionSprite {
			spriteIDs[l.Content.SpriteID] = true
		}
	}
	if len(rootIDs) != 2 || len(spriteIDs) != 2 {
		t.Fatalf("prepended attachments collided: roots=%v sprites=%v", rootIDs, spriteIDs)
	}
}

func TestShimmerPlacementOwnership(t *testing.T) {
	for _, order := range []string{"prepend", "reverse"} {
		t.Run(order, func(t *testing.T) {
			var a, b shimmerState
			oldText, newText := widget.Text("Old title"), widget.Text("New title")
			first := ggui.Rct(ggui.Pt(8, 8), ggui.Sz(180, 24))
			second := ggui.Rct(ggui.Pt(8, 56), first.Size)
			two := ggui.State(false)
			visits := 0
			p := ggui.NewWindowProbe(func() ggui.Widget {
				return ggui.FromFuncs(func(c ggui.Constraints, env ggui.Env) ggui.Size {
					ggui.MeasureWidget(oldText, ggui.Tight(first.Size), env)
					ggui.MeasureWidget(newText, ggui.Tight(first.Size), env)
					return c.Max()
				}, func(dst *ggui.Canvas, _ ggui.Rect) {
					paint := func(s *shimmerState, text *widget.TextWidget, r ggui.Rect) {
						if dst.Visible(r).Empty() {
							return
						}
						if !s.offload(dst, text, r, color.White, traceShimmerSlot, "same tag") {
							t.Fatal("shimmer offload refused")
						}
						if s == &b {
							visits++
						}
					}
					switch {
					case !reactive.Get(two):
						paint(&a, oldText, first)
					case order == "reverse":
						paint(&a, oldText, second)
						paint(&b, newText, first)
					default:
						paint(&b, newText, first)
						paint(&a, oldText, second)
					}
				})
			}, ggui.Sz(240, 120))
			defer p.Close()
			var layers []ggui.MotionLayer
			resident := map[uint64]uint64{}
			p.SetMotionHook(func(ls []ggui.MotionLayer) bool {
				layers = slices.Clone(ls)
				for _, l := range ls {
					if c := l.Content; c.Kind == ggui.MotionSprite {
						if c.Sprite != nil {
							resident[c.SpriteID] = c.SpriteVersion
						} else if resident[c.SpriteID] != c.SpriteVersion {
							t.Fatalf("unknown resident sprite %+v", c)
						}
					}
				}
				return true
			})
			p.SetMotionSpriteResidency(func(id, ver uint64) bool { return resident[id] == ver })
			p.Step(0)
			if len(layers) != 4 || a.sprite != nil || a.spriteVer != 1 {
				t.Fatalf("initial upload: layers=%d sprite=%p version=%d", len(layers), a.sprite, a.spriteVer)
			}
			ids, spriteID := a.ids, a.spriteID
			reactive.Set(two, true)
			p.Step(16 * time.Millisecond)
			if len(layers) != 8 || a.ids[0] == b.ids[0] || a.spriteID == b.spriteID {
				t.Fatalf("after move: layers=%d roots=%d/%d sprites=%d/%d", len(layers), a.ids[0], b.ids[0], a.spriteID, b.spriteID)
			}
			// The first painter owns the old IDs. A new title on those IDs
			// must upload version 2. Moving the old title can reuse version 1.
			owner, fresh := &b, &a
			wantVer := uint64(2)
			if order == "reverse" {
				owner, fresh = &a, &b
				wantVer = 1
			}
			if owner.ids != ids || owner.spriteID != spriteID || owner.spriteVer != wantVer || fresh.spriteVer != 1 {
				t.Fatalf("wrong ownership or versions: owner=%+v fresh=%+v", owner, fresh)
			}
			if owner.sprite != nil || fresh.sprite != nil || (layers[3].Content.Sprite != nil) != (wantVer == 2) || layers[7].Content.Sprite == nil {
				t.Fatal("incorrect resident upload or OnUploaded release after move")
			}
			visits = 0
			beforeA, beforeB := a, b
			p.Window().RepaintRect(ggui.Rct(ggui.Pt(10, 10), ggui.Sz(5, 5)))
			p.Window().RepaintRect(ggui.Rct(ggui.Pt(140, 10), ggui.Sz(5, 5)))
			fr := p.Step(16 * time.Millisecond)
			if fr.Painted != ggui.FramePartial || visits != 2 || len(layers) != 8 || a != beforeA || b != beforeB {
				t.Fatalf("multi-damage: paint=%v visits=%d layers=%d a=%+v b=%+v", fr.Painted, visits, len(layers), a, b)
			}
		})
	}
}

func TestShimmerUploadKeepsReplacementPixels(t *testing.T) {
	a := Attachment("report.pdf", "1.2 MB").State(AttachmentUploading)
	p := ggui.NewWindowProbe(func() ggui.Widget { return a }, ggui.Sz(320, 100))
	defer p.Close()
	replacement := image.NewRGBA(image.Rect(0, 0, 1, 1))
	p.SetMotionHook(func(layers []ggui.MotionLayer) bool {
		if len(layers) != 4 || layers[3].Content.Sprite == nil || a.shimmer.sprite != layers[3].Content.Sprite {
			t.Fatal("missing shimmer upload")
		}
		// Simulate a cache replacement between submission and OnUploaded.
		a.shimmer.spriteVer++
		a.shimmer.sprite = replacement
		return true
	})
	p.SetMotionSpriteResidency(func(id, ver uint64) bool { return false })
	p.Step(0)
	if a.shimmer.sprite != replacement {
		t.Fatal("the previous upload released the new sprite")
	}
}
