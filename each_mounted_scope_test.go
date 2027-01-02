package ggui_test

import (
	"strconv"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/widget"
)

type rowCustomNode struct {
	c ggui.ChildSlot
}

func (n *rowCustomNode) Layout(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
	s := lc.Measure(n.c, c)
	lc.Place(n.c, ggui.Point{})
	return s
}

func (n *rowCustomNode) Paint(pc *ggui.Paint) { pc.Child(n.c) }

// Issue #122 exact reproducer: Custom nodes inside EachKeyed rows must end
// when their row is disposed rather than leaking on the enclosing Component.
func TestIssue122EachKeyedRowsEndTheirCustomNodes(t *testing.T) {
	t.Parallel()
	made, gone := 0, 0
	rows := ggui.State([]int{1, 2, 3})
	p := ggui.NewProbe(ggui.Component(func(ggui.Build) ggui.Widget {
		return widget.EachKeyed(rows, strconv.Itoa, func(_ ggui.Build, k string, _ ggui.Source[int]) ggui.Widget {
			return widget.Box(ggui.Custom(func(m *ggui.Mount) *rowCustomNode {
				made++
				m.OnCleanup(func() { gone++ })
				return &rowCustomNode{m.Slot(widget.Text(k))}
			}))
		})
	}), ggui.Sz(200, 400))
	defer p.Close()
	p.Frame()
	for i := range 50 {
		p.Do(ggui.SetTo(rows, []int{3*i + 4, 3*i + 5, 3*i + 6}))
		p.Frame()
	}
	if made != 153 || gone != 150 {
		t.Fatalf("made=%d gone=%d, want 153/150", made, gone)
	}
	mounts, parents, visits := ggui.CustomRegistryCounts(p)
	if mounts != 3 || parents != 3 || visits != 3 {
		t.Fatalf("custom registry stats: mounts=%d parents=%d visits=%d, want 3/3/3", mounts, parents, visits)
	}
}

// VirtualList eviction disposes Custom nodes, effects, and Mount.Keep state of
// evicted rows while keeping retained rows alive.
func TestVirtualListEvictionDisposesCustomNodes(t *testing.T) {
	t.Parallel()
	items := make([]int, 100)
	for i := range items {
		items[i] = i
	}
	sig := ggui.State(0)
	offset := ggui.State(0.0)
	made, gone, ticks := 0, 0, 0

	list := widget.VirtualList(ggui.State(items), func(v int) int { return v },
		func(_ ggui.Build, k int, _ ggui.Source[int]) ggui.Widget {
			return widget.Box(ggui.Custom(func(m *ggui.Mount) *rowCustomNode {
				made++
				m.Keep(func() int { return k })
				m.Build().Effect(func(r ggui.Read) ggui.Cleanup {
					_ = r.Get(sig)
					ticks++
					return nil
				})
				m.OnCleanup(func() { gone++ })
				return &rowCustomNode{m.Slot(widget.Text(strconv.Itoa(k)))}
			})).Height(20)
		}).ItemExtent(20).Retain(4)
	sc := widget.Scroll(list).BindOffset(offset)
	p := ggui.NewProbe(ggui.Component(func(ggui.Build) ggui.Widget { return sc }), ggui.Sz(200, 100))
	defer p.Close()
	p.Frame()

	initialMade := made
	if initialMade == 0 || gone != 0 {
		t.Fatalf("initial: made=%d gone=%d", made, gone)
	}

	// Scroll far down so earlier rows are evicted past Retain(4).
	p.Do(ggui.SetTo(offset, 1200.0))
	p.Frame()

	if gone == 0 {
		t.Fatalf("expected evicted rows to dispose Custom nodes: made=%d gone=%d", made, gone)
	}
	live := made - gone
	mounts, parents, visits := ggui.CustomRegistryCounts(p)
	if mounts != live || parents != live || visits != live {
		t.Fatalf("after eviction registry stats: mounts=%d parents=%d visits=%d, want %d/%d/%d", mounts, parents, visits, live, live, live)
	}
	ticksBefore := ticks
	p.Do(ggui.SetTo(sig, 1))
	p.Frame()
	if got := ticks - ticksBefore; got != live {
		t.Fatalf("effect ticks after eviction = %d, want %d (only live rows)", got, live)
	}
}

// EachKeyed.Else disposes its Custom nodes when items appear, and transitioning
// back to Else disposes row Custom nodes and clears stale row references.
func TestEachKeyedElseDisposesCustomNodes(t *testing.T) {
	t.Parallel()
	rows := ggui.State([]int{})
	emptyMade, emptyGone := 0, 0
	rowMade, rowGone := 0, 0

	p := ggui.NewProbe(ggui.Component(func(ggui.Build) ggui.Widget {
		return widget.EachKeyed(rows, strconv.Itoa, func(_ ggui.Build, k string, _ ggui.Source[int]) ggui.Widget {
			return widget.Box(ggui.Custom(func(m *ggui.Mount) *rowCustomNode {
				rowMade++
				m.OnCleanup(func() { rowGone++ })
				return &rowCustomNode{m.Slot(widget.Text(k))}
			}))
		}).Else(func() ggui.Widget {
			return widget.Box(ggui.Custom(func(m *ggui.Mount) *rowCustomNode {
				emptyMade++
				m.OnCleanup(func() { emptyGone++ })
				return &rowCustomNode{m.Slot(widget.Text("empty"))}
			}))
		})
	}), ggui.Sz(200, 200))
	defer p.Close()
	p.Frame()

	if emptyMade != 1 || emptyGone != 0 {
		t.Fatalf("empty state: emptyMade=%d emptyGone=%d, want 1/0", emptyMade, emptyGone)
	}

	p.Do(ggui.SetTo(rows, []int{1, 2}))
	p.Frame()
	if emptyGone != 1 || rowMade != 2 || rowGone != 0 {
		t.Fatalf("populated: emptyGone=%d row=%d/%d, want 1 and 2/0", emptyGone, rowMade, rowGone)
	}

	p.Do(ggui.SetTo(rows, []int{}))
	p.Frame()
	if rowGone != 2 || emptyMade != 2 || emptyGone != 1 {
		t.Fatalf("back to empty: rowGone=%d empty=%d/%d, want 2 and 2/1", rowGone, emptyMade, emptyGone)
	}
	mounts, _, visits := ggui.CustomRegistryCounts(p)
	if mounts != 1 || visits != 1 {
		t.Fatalf("back to empty registry: mounts=%d visits=%d, want 1/1", mounts, visits)
	}
}

// EachKeyed with row transitions keeps Custom nodes alive while fading out and
// disposes them once the exit transition finishes.
func TestEachKeyedTransitionDisposesCustomOnExitFinish(t *testing.T) {
	t.Parallel()
	rows := ggui.State([]int{1, 2})
	made, gone := 0, 0
	p := ggui.NewProbe(ggui.Component(func(ggui.Build) ggui.Widget {
		return widget.EachKeyed(rows, strconv.Itoa, func(_ ggui.Build, k string, _ ggui.Source[int]) ggui.Widget {
			return widget.Box(ggui.Custom(func(m *ggui.Mount) *rowCustomNode {
				made++
				m.OnCleanup(func() { gone++ })
				return &rowCustomNode{m.Slot(widget.Text(k))}
			})).Height(20)
		}).Transition(func(child ggui.Widget) *widget.TransitionWidget {
			return widget.Transition(child).Fade().Duration(100 * time.Millisecond)
		})
	}), ggui.Sz(200, 200))
	defer p.Close()
	p.Frame()
	if made != 2 || gone != 0 {
		t.Fatalf("initial: made=%d gone=%d", made, gone)
	}

	p.Do(ggui.SetTo(rows, []int{2}))
	p.Frame()
	if gone != 0 {
		t.Fatalf("leaving row disposed too early: gone=%d", gone)
	}

	p.Advance(200 * time.Millisecond)
	p.Frame()
	if made != 2 || gone != 1 {
		t.Fatalf("after exit transition: made=%d gone=%d, want 2/1", made, gone)
	}
}

// Switcher disposes the previous page's Custom nodes on settle without
// remounting the newly active page's Custom nodes.
func TestSwitcherDisposesCustomNodesWithoutRemountingNextPage(t *testing.T) {
	t.Parallel()
	page := ggui.State("a")
	made := map[string]int{}
	gone := map[string]int{}

	p := ggui.NewProbe(ggui.Component(func(ggui.Build) ggui.Widget {
		return widget.Switcher(page, func(k string) ggui.Widget {
			return widget.Box(ggui.Custom(func(m *ggui.Mount) *rowCustomNode {
				made[k]++
				m.OnCleanup(func() { gone[k]++ })
				return &rowCustomNode{m.Slot(widget.Text(k))}
			}))
		}).Fade().Duration(80 * time.Millisecond)
	}), ggui.Sz(200, 100))
	defer p.Close()
	p.Frame()

	if made["a"] != 1 || gone["a"] != 0 {
		t.Fatalf("initial a: made=%d gone=%d", made["a"], gone["a"])
	}

	p.Do(ggui.SetTo(page, "b"))
	p.Frame()
	if made["b"] != 1 || gone["a"] != 0 {
		t.Fatalf("mid-switch: made=%v gone=%v", made, gone)
	}

	p.Advance(150 * time.Millisecond)
	p.Frame()
	if gone["a"] != 1 || made["b"] != 1 || gone["b"] != 0 {
		t.Fatalf("settled: made=%v gone=%v, want a gone=1 and b made=1/gone=0", made, gone)
	}
}

// RichText.BindSpans inside an EachKeyed row attaches its span slots to the
// row's scope and disposes them when the row is removed.
func TestEachKeyedRowRichTextBindSpansDisposesOnRowRemoval(t *testing.T) {
	t.Parallel()
	rows := ggui.State([]int{1})
	made, gone := 0, 0
	p := ggui.NewProbe(ggui.Component(func(ggui.Build) ggui.Widget {
		return widget.EachKeyed(rows, strconv.Itoa, func(_ ggui.Build, k string, _ ggui.Source[int]) ggui.Widget {
			spans := ggui.State([]widget.TextSpan{
				widget.WidgetSpan(ggui.Component(func(b ggui.Build) ggui.Widget {
					made++
					b.OnCleanup(func() { gone++ })
					return widget.Text(k)
				})),
			})
			return widget.RichText().BindSpans(spans)
		})
	}), ggui.Sz(200, 100))
	defer p.Close()
	p.Frame()
	if made != 1 || gone != 0 {
		t.Fatalf("initial: made=%d gone=%d, want 1/0", made, gone)
	}

	p.Do(ggui.SetTo(rows, []int{}))
	p.Frame()
	if made != 1 || gone != 1 {
		t.Fatalf("after row removal: made=%d gone=%d, want 1/1", made, gone)
	}
}

// Scrolling A -> B -> A inside a VirtualList with View rows must hit the inner
// View layout cache rather than forcing every row to re-measure on rev bounce.
func TestVirtualListScrollBounceKeepsViewLayoutCache(t *testing.T) {
	t.Parallel()
	items := make([]int, 30)
	for i := range items {
		items[i] = i
	}
	vSig := ggui.State(0)
	offset := ggui.State(0.0)
	measures := map[int]int{}

	list := widget.VirtualList(ggui.State(items), func(v int) int { return v },
		func(_ ggui.Build, k int, _ ggui.Source[int]) ggui.Widget {
			return ggui.View(vSig, func(int) ggui.Widget {
				return ggui.FromFuncs(
					func(c ggui.Constraints, _ ggui.Env) ggui.Size {
						measures[k]++
						return c.Constrain(ggui.Sz(100, 20))
					},
					func(*ggui.Canvas, ggui.Rect) {},
				)
			})
		}).ItemExtent(20).Retain(10)
	sc := widget.Scroll(list).BindOffset(offset)
	p := ggui.NewProbe(ggui.Component(func(ggui.Build) ggui.Widget { return sc }), ggui.Sz(200, 100))
	defer p.Close()
	p.Frame()

	if measures[0] != 1 {
		t.Fatalf("row 0 initial measures = %d, want 1", measures[0])
	}
	// Scroll away slightly (row 0 still visible/retained) and scroll back to 0.
	p.Do(ggui.SetTo(offset, 20.0))
	p.Frame()
	p.Do(ggui.SetTo(offset, 0.0))
	p.Frame()
	_ = reactive.Peek(vSig)
	if measures[0] != 1 {
		t.Fatalf("row 0 re-measured on A->B->A scroll bounce: got %d, want 1", measures[0])
	}
}
