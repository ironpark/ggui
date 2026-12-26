package widget

import (
	"image/color"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
)

// The tests here are of Cached, and the caches If, Key and View keep, with
// widgets that keep layout state of their own around and inside them: a
// scroll, a contained pane and a keyed list.

// measured is a leaf that counts its layouts.
type measured struct {
	widgetseal.Impl
	layouts int
}

func (m *measured) Layout(ggui.Constraints, ggui.Env) ggui.Size { m.layouts++; return ggui.Sz(10, 10) }
func (m *measured) Paint(*ggui.Canvas, ggui.Rect)               {}

func TestCachedNestsAndFollowsScrollAndFor(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	leaf := &measured{}
	items := ggui.State([]todo{{1, "a"}})
	var list ggui.Widget
	dispose := rt.Root(func() {
		reactive.Observe(func() {
			list = EachKeyed(items, func(t todo) int { return t.ID }, func(ggui.Build, int, ggui.Source[todo]) ggui.Widget { return leaf })
		})
	})
	defer dispose()
	inner := ggui.Cached(list)
	offset := ggui.State(0.0)
	s := Scroll(Column(inner, EmptyBox().Size(10, 500))).BindOffset(offset)
	outer := ggui.Cached(s)
	env := ggui.Env{}
	outer.Layout(ggui.Tight(ggui.Sz(100, 100)), env)
	outer.Layout(ggui.Tight(ggui.Sz(100, 100)), env)
	if leaf.layouts != 1 {
		t.Fatalf("leaf laid out %d times, want 1", leaf.layouts)
	}
	reactive.Set(items, []todo{{1, "a"}, {2, "b"}})
	rt.Flush()
	outer.Layout(ggui.Tight(ggui.Sz(100, 100)), env)
	if leaf.layouts != 3 {
		t.Fatalf("leaf laid out %d times after the list grew through two caches, want 3", leaf.layouts)
	}
	// A scroll through the bound signal changes the viewport the inner
	// cache saw, so it lays out again when the outer one is asked.
	reactive.Set(offset, 40)
	s.Paint(nil, ggui.Rct(ggui.Pt(0, 0), ggui.Sz(100, 100)))
	outer.Layout(ggui.Tight(ggui.Sz(100, 100)), env)
	if leaf.layouts != 5 {
		t.Fatalf("leaf laid out %d times after scrolling, want 5", leaf.layouts)
	}
	outer.Layout(ggui.Tight(ggui.Sz(100, 100)), env)
	if leaf.layouts != 5 {
		t.Fatalf("leaf laid out %d times on a still frame, want 5", leaf.layouts)
	}
}

// A Scroll and a Contain laid out again, as their parent is, hand down
// the Env they did last time, carrying their boundaries, so a cache inside
// either, with nothing changed in it, keeps its measurement.
func TestACacheInsideABoundaryLaidOutAgainHolds(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		wrap func(ggui.Widget) ggui.Widget
	}{
		{"scroll", func(w ggui.Widget) ggui.Widget { return Scroll(w) }},
		{"contain", func(w ggui.Widget) ggui.Widget { return Contain(Box(w).Size(100, 50)) }},
		{"contain in a scroll", func(w ggui.Widget) ggui.Widget { return Scroll(Contain(Box(w).Size(100, 50))) }},
		{"scroll in a contain", func(w ggui.Widget) ggui.Widget { return Contain(Box(Scroll(w)).Size(100, 50)) }},
	} {
		leaf := &measured{}
		dep := ggui.State(0)
		boundary, laid := tc.wrap(ggui.Cached(Column(leaf))), 0
		// A sibling rebuilt at the same size: the boundary is laid out
		// again under the constraints it had.
		p := ggui.NewProbe(Column(
			ggui.Reactive(func() ggui.Widget { return EmptyBox().Size(10, 10).Fill(color.Gray{uint8(reactive.Get(dep))}) }),
			ggui.FromFuncs(func(c ggui.Constraints, env ggui.Env) ggui.Size { laid++; return ggui.MeasureWidget(boundary, c, env) }, func(dst *ggui.Canvas, r ggui.Rect) { dst.Paint(boundary, r) }),
		), ggui.Sz(100, 100))
		p.Frame()
		p.Frame()
		was, wasLaid := leaf.layouts, laid
		reactive.Set(dep, 1)
		p.Frame()
		reactive.Set(dep, 2)
		p.Frame()
		p.Close()
		if laid != wasLaid+2 {
			t.Fatalf("%s: the boundary was laid out %d times for two rebuilds beside it, want 2", tc.name, laid-wasLaid)
		}
		if was != 1 || leaf.layouts != was {
			t.Fatalf("%s: the leaf was laid out %d times, then %d more as the boundary was laid out again; want once, then none", tc.name, was, leaf.layouts-was)
		}
	}
}

// readsWidth is a leaf as wide as the signal it reads while laid out.
type readsWidth struct {
	widgetseal.Impl
	w       *ggui.StateValue[float64]
	layouts int
}

func (r *readsWidth) Layout(cs ggui.Constraints, _ ggui.Env) ggui.Size {
	r.layouts++
	return cs.Constrain(ggui.Sz(reactive.Get(r.w), 10))
}

func (r *readsWidth) Paint(*ggui.Canvas, ggui.Rect) {}

// A size a widget peeks at while laid out under a cache is measured again
// when the signal changes, as one it reads is, and is not when another does.
func TestACacheFollowsAPeekInLayout(t *testing.T) {
	t.Parallel()
	for name, read := range map[string]func(ggui.Readable[float64]) float64{
		"peek": func(r ggui.Readable[float64]) float64 { return reactive.Peek(r) },
		"untracked read": func(r ggui.Readable[float64]) float64 {
			return reactive.Untrack(func() float64 { return reactive.Get(r) })
		},
	} {
		width, other := ggui.State(10.0), ggui.State(0)
		half := ggui.Map(width, func(w float64) float64 { return w / 2 })
		layouts := 0
		var painted, beside ggui.Rect
		leaf := ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size {
			layouts++
			return c.Constrain(ggui.Sz(read(width), read(half)))
		}, func(_ *ggui.Canvas, r ggui.Rect) { painted = r })
		mark := ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(5, 5)) },
			func(_ *ggui.Canvas, r ggui.Rect) { beside = r })
		p := ggui.NewProbe(Row(ggui.Cached(Row(ggui.Cached(leaf))), mark), ggui.Sz(100, 100))
		p.Frame()
		p.Frame()
		reactive.Set(other, 1)
		p.Frame()
		if layouts != 1 {
			t.Errorf("%s: laid out %d times with its signal unchanged, want 1", name, layouts)
		}
		reactive.Set(width, 50)
		p.Frame()
		if painted.Size != ggui.Sz(50, 25) || beside.Origin.X != 50 {
			t.Errorf("%s: painted %v with its neighbour at %v, want 50x25 and 50", name, painted.Size, beside.Origin.X)
		}
		p.Close()
	}
}

// A signal read deep inside If, Key, Each, View and Cached, each a cache of
// its own, measures the root afresh when it changes, and nothing at all
// when it does not.
func TestADeepReadReachesTheRootThroughEveryCache(t *testing.T) {
	t.Parallel()
	width := ggui.State(10.0)
	other := ggui.State(0)
	show := ggui.State(true)
	key := ggui.State(1)
	rows := ggui.State([]todo{{1, "a"}})
	leaf := &readsWidth{w: width}
	rt := reactive.NewRuntime()
	var tree ggui.Widget
	dispose := rt.Root(func() {
		reactive.Observe(func() {
			tree = ggui.Cached(Column(
				ggui.View(other, func(int) ggui.Widget { return EmptyBox().Size(5, 5) }),
				ggui.If(show, func() ggui.Widget {
					return ggui.Remount(key, func(ggui.Build, int) ggui.Widget {
						return ggui.Cached(Column(EachKeyed(rows, func(t todo) int { return t.ID }, func(ggui.Build, int, ggui.Source[todo]) ggui.Widget {
							return ggui.View(rows, func([]todo) ggui.Widget { return ggui.Cached(Row(leaf)) })
						})))
					})
				}),
			))
		})
	})
	defer dispose()
	env := ggui.Env{}
	layout := func() ggui.Size {
		rt.Flush()
		return ggui.MeasureWidget(tree, ggui.Loose(ggui.Sz(500, 500)), env)
	}
	if got := layout(); got.W != 10 {
		t.Fatalf("width %v, want 10", got.W)
	}
	n := leaf.layouts
	layout()
	reactive.Set(other, 1) // a sibling rebuilds; the leaf's subtree stands
	layout()
	if leaf.layouts != n {
		t.Fatalf("the leaf was laid out %d more times with nothing it reads changed", leaf.layouts-n)
	}
	reactive.Set(width, 30)
	if got := layout(); got.W != 30 {
		t.Fatalf("width %v after the deep read changed, want 30", got.W)
	}
	reactive.Set(width, 20)
	if got := layout(); got.W != 20 {
		t.Fatalf("width %v after it changed again, want 20", got.W)
	}
	n = leaf.layouts
	layout()
	if leaf.layouts != n {
		t.Fatal("the leaf was laid out again after settling")
	}
}
