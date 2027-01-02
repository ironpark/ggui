package widget

import (
	"image/color"
	"slices"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
)

func TestDragSourceRebuiltMidDragLaysOutPreviewBeforePaint(t *testing.T) {
	t.Parallel()
	previewLaid := 0
	preview := ggui.FromFuncs(
		func(c ggui.Constraints, _ ggui.Env) ggui.Size {
			previewLaid++
			return c.Constrain(ggui.Sz(40, 20))
		},
		func(*ggui.Canvas, ggui.Rect) {},
	)
	prev := DragSource(EmptyBox().Size(40, 20), "v")
	prev.DragMoved(ggui.Pt(30, 10), ggui.Pt(5, 5))

	// A rebuilt DragSource lays out before Adopt runs, so its preview is not laid
	// out in Layout; Paint must lay out the preview before painting the overlay.
	rebuilt := DragSource(EmptyBox().Size(40, 20), "v").Preview(preview)
	rebuilt.Layout(ggui.Loose(ggui.Sz(200, 100)), ggui.Env{})
	if previewLaid != 0 {
		t.Fatalf("preview laid out %d times before dragging, want 0", previewLaid)
	}
	rebuilt.Adopt(prev)
	p := ggui.NewProbe(ggui.FromFuncs(
		func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(40, 20)) },
		func(dst *ggui.Canvas, r ggui.Rect) { rebuilt.Paint(dst, r) },
	), ggui.Sz(200, 100))
	defer p.Close()
	p.Frame()
	if previewLaid != 1 {
		t.Fatalf("rebuilt DragSource preview laid out %d times before painting overlay, want 1", previewLaid)
	}
}

func TestReorderableRebuiltMidDragAdoptsAndCommitsOnLiveInstance(t *testing.T) {
	t.Parallel()
	items := ggui.State([]int{1, 2, 3})
	rebuild := ggui.State(0)
	reordered := 0
	p := ggui.NewProbe(ggui.View(rebuild, func(int) ggui.Widget {
		return Reorderable(items, func(v int) int { return v }, func(it EachItem[int]) ggui.Widget {
			return EmptyBox().Size(100, 20)
		}).Key("list").OnReorder(func(from, to int) { reordered++ })
	}), ggui.Sz(100, 100))
	defer p.Close()
	p.Frame()
	p.Press(ggui.Pt(50, 10)) // row 0 (item 1)
	p.Move(ggui.Pt(50, 55))  // drag past row 2
	reactive.Set(rebuild, 1) // rebuild Reorderable mid-drag
	p.Frame()
	p.Release(ggui.Pt(50, 55))
	p.Frame()
	got := reactive.Peek(items)
	if !slices.Equal(got, []int{2, 3, 1}) || reordered != 1 {
		t.Fatalf("after mid-drag rebuild and drop: items=%v reordered=%d, want [2 3 1] and 1", got, reordered)
	}
}

type reorderMountProbe struct{}

func (*reorderMountProbe) Layout(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
	lc.Present()
	return c.Constrain(ggui.Sz(100, 20))
}
func (*reorderMountProbe) Paint(*ggui.Paint) {}

// BUG-57: Reorderable rows must paint through PaintSlot(e, 0, ...) in both
// resting and lifted overlays so ggui.Custom mounts preserve identity across
// lift, drag, and drop.
func TestReorderableCustomSlotIdentityAndLiftedPaint(t *testing.T) {
	t.Parallel()
	items := ggui.State([]int{1, 2, 3})
	mounts := map[int]int{}
	cleanups := map[int]int{}

	list := Reorderable(items, func(v int) int { return v }, func(it EachItem[int]) ggui.Widget {
		id := reactive.Peek(it.Value)
		return ggui.Custom(func(m *ggui.Mount) *reorderMountProbe {
			mounts[id]++
			m.OnCleanup(func() { cleanups[id]++ })
			return &reorderMountProbe{}
		})
	})
	p := ggui.NewProbe(list, ggui.Sz(100, 100))
	defer p.Close()
	p.Frame()
	if mounts[1] != 1 || mounts[2] != 1 || mounts[3] != 1 || cleanups[1] != 0 {
		t.Fatalf("initial mounts=%v cleanups=%v, want 1 each / 0 cleanups", mounts, cleanups)
	}

	// Lift row 0 (id=1), drag past row 2 (paints through paintLifted overlay), and drop.
	p.Press(ggui.Pt(50, 10))
	p.Move(ggui.Pt(50, 55))
	p.Frame()
	if mounts[1] != 1 || cleanups[1] != 0 {
		t.Fatalf("while lifted: id=1 mounts=%d cleanups=%d, want 1/0", mounts[1], cleanups[1])
	}
	p.Release(ggui.Pt(50, 55))
	p.Frame()
	if !slices.Equal(reactive.Peek(items), []int{2, 3, 1}) {
		t.Fatalf("items after drop = %v, want [2 3 1]", reactive.Peek(items))
	}
	if mounts[1] != 1 || mounts[2] != 1 || mounts[3] != 1 || cleanups[1] != 0 || cleanups[2] != 0 || cleanups[3] != 0 {
		t.Fatalf("after reorder: mounts=%v cleanups=%v, want 1 each and 0 cleanups", mounts, cleanups)
	}
}

// BUG-57: ReorderHandleWidget.Layout must resolve h.ring via env.ResolveText
// so default Env{} gets a concrete focus ring color and themed EnvColor resolves.
func TestReorderHandleResolvesFocusRingColor(t *testing.T) {
	t.Parallel()
	h := ReorderHandle(EmptyBox().Size(16, 16))
	h.Layout(ggui.Loose(ggui.Sz(100, 40)), ggui.Env{})
	if h.ring == nil {
		t.Fatal("ReorderHandle with default Env{} left h.ring == nil")
	}

	accent := color.NRGBA{R: 12, G: 134, B: 245, A: 255}
	themed := ggui.Env{}.With(testColorKey, color.Color(accent)).WithText(ggui.TextStyle{Color: testColor{}})
	h.Layout(ggui.Loose(ggui.Sz(100, 40)), themed)
	if h.ring != accent {
		t.Fatalf("ReorderHandle themed EnvColor resolved to %v, want %v", h.ring, accent)
	}
}

func TestDragPreviewMeasuresInOverlay(t *testing.T) {
	t.Parallel()
	var order []string
	preview := ggui.FromFuncs(func(cs ggui.Constraints, e ggui.Env) ggui.Size {
		ggui.StoreSlotStateIn(e, t, true)
		order = append(order, "measure")
		return cs.Max()
	}, func(dst *ggui.Canvas, _ ggui.Rect) {
		if _, ok := ggui.LoadSlotStateFrom[bool](dst, t); !ok {
			t.Fatal("preview painted outside its measurement slot")
		}
		order = append(order, "preview")
	})
	source := DragSource(EmptyBox().Size(40, 20), "v").Preview(preview)
	source.DragMoved(ggui.Pt(30, 10), ggui.Pt(5, 5))
	sibling := ggui.FromFuncs(func(cs ggui.Constraints, _ ggui.Env) ggui.Size {
		return cs.Constrain(ggui.Sz(40, 20))
	}, func(*ggui.Canvas, ggui.Rect) { order = append(order, "sibling") })
	p := ggui.NewProbe(Column(source, sibling), ggui.Sz(100, 100))
	defer p.Close()
	for range 2 {
		order = order[:0]
		p.Frame()
		if !slices.Equal(order, []string{"sibling", "measure", "preview"}) {
			t.Fatalf("drag preview order = %v", order)
		}
	}
}

func TestDragPreviewCustomKeepsItsMount(t *testing.T) {
	t.Parallel()
	var mounts, ended [2]int
	custom := func(i int) ggui.Widget {
		return ggui.Custom(func(m *ggui.Mount) *reorderMountProbe {
			mounts[i]++
			m.OnCleanup(func() { ended[i]++ })
			return &reorderMountProbe{}
		})
	}
	source := DragSource(custom(0), "v").Preview(custom(1))
	root := ggui.Component(func(ggui.Build) ggui.Widget { return source })
	p := ggui.NewProbe(root, ggui.Sz(100, 100))
	defer p.Close()
	p.Frame()
	if mounts != [2]int{1, 0} {
		t.Fatalf("mounts before dragging = %v", mounts)
	}
	source.DragMoved(ggui.Pt(30, 10), ggui.Pt(5, 5))
	for range 3 {
		p.Frame()
	}
	if mounts != [2]int{1, 1} || ended != [2]int{} {
		t.Fatalf("source and preview mounts=%v cleanups=%v during one drag", mounts, ended)
	}
	rebuilt := DragSource(EmptyBox(), "v")
	rebuilt.Adopt(source)
	if !rebuilt.Dragging() || ended != [2]int{0, 1} {
		t.Fatalf("after adoption: dragging=%t cleanups=%v", rebuilt.Dragging(), ended)
	}
	source.DragEnded(false)
	p.Frame()
	if mounts != [2]int{1, 1} || ended != [2]int{0, 1} {
		t.Fatalf("drag replaced the source: mounts=%v cleanups=%v", mounts, ended)
	}
}

func TestDragPreviewCustomCleanupAcrossRebuilds(t *testing.T) {
	t.Parallel()
	rebuild := ggui.State(0)
	var mounts, cleanups int
	root := ggui.View(rebuild, func(i int) ggui.Widget {
		return DragSource(EmptyBox().Size(40, 20), i).Preview(ggui.Custom(func(m *ggui.Mount) *reorderMountProbe {
			mounts++
			m.OnCleanup(func() { cleanups++ })
			return &reorderMountProbe{}
		}))
	})
	p := ggui.NewProbe(root, ggui.Sz(100, 100))
	defer p.Close()
	for i := 1; i <= 20; i++ {
		p.Press(ggui.Pt(5, 5))
		p.Move(ggui.Pt(30, 10))
		p.Frame()
		if mounts != i || cleanups != i-1 {
			t.Fatalf("during drag %d: mounts=%d cleanups=%d", i, mounts, cleanups)
		}
		p.Release(ggui.Pt(30, 10))
		if cleanups != i {
			t.Fatalf("after drag %d: cleanups=%d", i, cleanups)
		}
		p.Set(rebuild, i)
		p.Frame()
	}
	if mounts != 20 || cleanups != 20 {
		t.Fatalf("after 20 rebuilds: mounts=%d cleanups=%d", mounts, cleanups)
	}
}
