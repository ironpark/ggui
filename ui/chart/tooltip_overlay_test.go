package chart

import (
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)

func TestCustomTooltipMeasuresInOverlayAndOwnsOnePayload(t *testing.T) {
	t.Parallel()
	var builds, made, ended, painted int
	var siblingPainted bool
	var last TooltipPayload
	build := func(payload TooltipPayload) ggui.Widget {
		builds++
		last = payload
		return ggui.Component(func(b ggui.Build) ggui.Widget {
			made++
			b.OnCleanup(func() { ended++ })
			return ggui.FromFuncs(func(cs ggui.Constraints, env ggui.Env) ggui.Size {
				if !siblingPainted {
					t.Fatal("tooltip measured before the tree finished painting")
				}
				size := cs.Constrain(ggui.Sz(60, 24))
				ggui.StoreSlotStateIn(env, t, size)
				return size
			}, func(dst *ggui.Canvas, r ggui.Rect) {
				if size, ok := ggui.LoadSlotStateFrom[ggui.Size](dst, t); !ok || r.Size != size {
					t.Fatalf("tooltip measured %v, found=%v, painted %v", size, ok, r.Size)
				}
				painted++
			})
		})
	}
	c := Bar(chartTestData(), chartTestConfig).Animation(0).DefaultTooltipIndex(0).Tooltip(TooltipOptions{Content: build})
	sibling := ggui.FromFuncs(func(cs ggui.Constraints, _ ggui.Env) ggui.Size {
		return cs.Constrain(ggui.Sz(40, 20))
	}, func(*ggui.Canvas, ggui.Rect) { siblingPainted = true })
	shown := ggui.State(true)
	p := ggui.NewProbe(ggui.If(shown, func() ggui.Widget {
		return widget.Column(c, sibling)
	}), ggui.Sz(400, 320))
	defer p.Close()
	frame := func(wantMade, wantEnded int) {
		t.Helper()
		siblingPainted = false
		p.Frame()
		if builds != wantMade || made != wantMade || ended != wantEnded {
			t.Fatalf("builds=%d mounts=%d cleanups=%d, want %d/%d/%d", builds, made, ended, wantMade, wantMade, wantEnded)
		}
	}
	frame(1, 0)
	p.Resize(ggui.Sz(410, 320))
	frame(1, 0)
	if painted != 2 {
		t.Fatalf("painted %d times, want 2", painted)
	}
	c.DefaultTooltipIndex(1)
	frame(2, 1)
	if last.Index != 1 {
		t.Fatalf("stale tooltip index %d", last.Index)
	}
	data := chartTestData()
	data[1].Label = "changed"
	c.Data(data).DefaultTooltipIndex(1)
	frame(3, 2)
	if last.Datum.Label != "changed" {
		t.Fatalf("stale tooltip payload %v", last)
	}
	c.Tooltip(TooltipOptions{Content: func(p TooltipPayload) ggui.Widget { return build(p) }})
	frame(4, 3)
	c.DefaultTooltipIndex(-1)
	frame(4, 4)
	c.DefaultTooltipIndex(0)
	frame(5, 4)
	p.Do(ggui.SetTo(shown, false))
	frame(5, 5)
}
