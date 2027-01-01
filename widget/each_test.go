package widget

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/widget/internal/virtual"
)

// layoutFor lays a EachKeyed out with room for everything, which is when its
// children are built.
func layoutFor(w ggui.Widget) {
	ggui.MeasureWidget(w, ggui.Loose(ggui.Sz(500, ggui.Unbounded)), ggui.Env{})
}

func mountEachTest(t *testing.T, fn func()) *reactive.Runtime {
	t.Helper()
	rt := reactive.NewRuntime()
	dispose := rt.Root(func() {
		reactive.Observe(fn)
	})
	t.Cleanup(dispose)
	return rt
}

type todo struct {
	ID   int
	Name string
}

func TestForReusesChildrenByKey(t *testing.T) {
	t.Parallel()
	items := ggui.State([]todo{{1, "a"}, {2, "b"}})
	setups := 0
	var f ggui.Widget
	shown := map[ggui.Widget]*TextWidget{} // each row's text, by the row's widget
	rt := mountEachTest(t, func() {
		f = EachKeyed(items, func(t todo) int { return t.ID }, func(_ ggui.Build, _ int, rowItem ggui.Source[todo]) ggui.Widget {
			it := rowItem
			var row ggui.Widget
			row = ggui.Component(func(ggui.Build) ggui.Widget {
				setups++
				return ggui.Reactive(func() ggui.Widget { shown[row] = Text(reactive.Get(it).Name); return shown[row] })
			})
			return row
		})
	})
	layoutFor(f)
	reactive.Set(items, []todo{{2, "b"}, {1, "a"}, {3, "c"}})
	rt.Flush()
	layoutFor(f)
	if setups != 3 {
		t.Fatalf("setups = %d after reorder plus one new item, want 3", setups)
	}
	names := func() []string {
		var out []string
		for _, w := range f.(*EachWidget[todo, int]).children {
			if p, ok := w.(ggui.ProxyWidget); ok {
				w = p.ProxyChild()
			}
			out = append(out, shown[w].value)
		}
		return out
	}
	if got := names(); len(got) != 3 || got[0] != "b" || got[1] != "a" || got[2] != "c" {
		t.Fatalf("order = %v, want [b a c]", got)
	}
}

func TestForUpdatesItemSignalInPlace(t *testing.T) {
	t.Parallel()
	items := ggui.State([]todo{{1, "a"}})
	builds := 0
	var f ggui.Widget
	var shown *TextWidget // the text the row built last
	rt := mountEachTest(t, func() {
		f = EachKeyed(items, func(t todo) int { return t.ID }, func(_ ggui.Build, _ int, rowItem ggui.Source[todo]) ggui.Widget {
			it := rowItem
			return ggui.Reactive(func() ggui.Widget { builds++; shown = Text(reactive.Get(it).Name); return shown })
		})
	})
	layoutFor(f)
	reactive.Set(items, []todo{{1, "renamed"}})
	rt.Flush()
	layoutFor(f)
	if len(f.(*EachWidget[todo, int]).children) != 1 {
		t.Fatalf("%d rows, want the one kept", len(f.(*EachWidget[todo, int]).children))
	}
	got := shown.value
	if got != "renamed" || builds != 2 {
		t.Fatalf("child shows %q after %d builds, want renamed after 2", got, builds)
	}
}

func TestForDisposesRemovedAndAllOnParentRebuild(t *testing.T) {
	t.Parallel()
	items := ggui.State([]todo{{1, "a"}, {2, "b"}})
	parentDep := ggui.State(0)
	cleanups := 0
	var f ggui.Widget
	rt := mountEachTest(t, func() {
		reactive.Get(parentDep)
		f = EachKeyed(items, func(t todo) int { return t.ID }, func(_ ggui.Build, _ int, rowItem ggui.Source[todo]) ggui.Widget {
			reactive.OnCleanup(func() { cleanups++ })
			return EmptyBox()
		})
	})
	layoutFor(f)
	reactive.Set(items, []todo{{1, "a"}})
	rt.Flush()
	if cleanups != 1 {
		t.Fatalf("cleanups = %d after removing one item, want 1", cleanups)
	}
	reactive.Set(parentDep, 1)
	rt.Flush()
	if cleanups != 2 {
		t.Fatalf("cleanups = %d after the parent rebuilt, want 2 (the survivor disposed)", cleanups)
	}
}

func TestForDoesNotRebuildOnParentSignals(t *testing.T) {
	t.Parallel()
	items := ggui.State([]todo{{1, "a"}})
	setups := 0
	var f ggui.Widget
	rt := mountEachTest(t, func() {
		f = EachKeyed(items, func(t todo) int { return t.ID }, func(_ ggui.Build, _ int, rowItem ggui.Source[todo]) ggui.Widget {
			setups++
			return EmptyBox()
		})
	})
	layoutFor(f)
	reactive.Set(items, []todo{{1, "a"}}) // equal slice contents, new slice: notifies
	rt.Flush()
	layoutFor(f)
	if setups != 1 {
		t.Fatalf("setups = %d, want 1: same key must reuse the child", setups)
	}
}

func TestForIsolatesDuplicateKeysWithDiagnostic(t *testing.T) {
	t.Parallel()
	items := ggui.State([]todo{{1, "a"}, {1, "b"}, {2, "c"}})
	var rendered []string
	list := EachKeyed(items, func(t todo) int { return t.ID }, func(_ ggui.Build, _ int, it ggui.Source[todo]) ggui.Widget {
		return ggui.FromFuncs(
			func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(50, 10)) },
			func(*ggui.Canvas, ggui.Rect) { rendered = append(rendered, reactive.Get(it).Name) },
		)
	})
	p := ggui.NewProbe(list, ggui.Sz(100, 100))
	defer p.Close()
	p.Frame()
	if list.Len() != 2 {
		t.Fatalf("len = %d, want 2 (duplicate isolated)", list.Len())
	}
	if !slices.Equal(rendered, []string{"a", "c"}) {
		t.Fatalf("rendered = %v, want [a c] (first-wins deterministic isolation)", rendered)
	}
	diags := p.Diagnostics()
	if len(diags) != 1 || diags[0].Kind != "duplicate-key" || !strings.Contains(diags[0].Message, "duplicate key 1") {
		t.Fatalf("diagnostics = %+v, want 1 duplicate-key diagnostic for key 1", diags)
	}
}

func TestRootOutlivesOwnerRerunsUntilDisposed(t *testing.T) {
	t.Parallel()
	dep, inner := ggui.State(0), ggui.State(0)
	innerRuns := 0
	var disposeRoot func()
	rt := mountEachTest(t, func() {
		reactive.Get(dep)
		if disposeRoot == nil {
			disposeRoot = ggui.Root(func() {
				reactive.Observe(func() { reactive.Get(inner); innerRuns++ })
			})
		}
	})
	reactive.Set(dep, 1) // owner reruns; its persistent Root remains alive
	rt.Flush()
	reactive.Set(inner, 1)
	rt.Flush()
	if innerRuns != 2 {
		t.Fatalf("innerRuns = %d, want 2: Root survives owner reruns", innerRuns)
	}
}

func TestForWithItemExtentBuildsOnlyTheViewport(t *testing.T) {
	t.Parallel()
	var list []todo
	for i := range 1000 {
		list = append(list, todo{i, "x"})
	}
	items := ggui.State(list)
	builds := 0
	var f *EachWidget[todo, int]
	rects := make([]ggui.Rect, len(list)) // where each row was painted, by ID
	mountEachTest(t, func() {
		f = EachKeyed(items, func(t todo) int { return t.ID }, func(_ ggui.Build, _ int, rowItem ggui.Source[todo]) ggui.Widget {
			it := rowItem
			builds++
			return probe(50, 20, &rects[reactive.Get(it).ID])
		}).setItemExtent(20).Gap(4)
	})
	offset := ggui.State(0.0)
	s := Scroll(f).BindOffset(offset)
	size := s.Layout(ggui.Tight(ggui.Sz(100, 100)), ggui.Env{})
	s.Paint(nil, ggui.Rct(ggui.Pt(0, 0), size))
	// 1000 rows of 24 pitch: 23996 tall; a 100-tall window shows rows 0..5.
	if f.Len() != 1000 || len(f.entries) != 5 || builds != 5 {
		t.Fatalf("len %d built %d builds %d, want 1000, 5, 5", f.Len(), len(f.entries), builds)
	}
	if s.childSize.H != 23996 {
		t.Fatalf("content height %v, want 23996", s.childSize.H)
	}
	if rects[1] != ggui.Rct(ggui.Pt(0, 24), ggui.Sz(50, 20)) {
		t.Fatalf("row 1 painted at %+v, want (0,24) 50x20", rects[1])
	}
	reactive.Set(offset, 12000) // exactly row 500: rows 500..504 come into view
	size = s.Layout(ggui.Tight(ggui.Sz(100, 100)), ggui.Env{})
	s.Paint(nil, ggui.Rct(ggui.Pt(0, 0), size))
	if len(f.entries) != 10 || f.first != 500 || f.last != 505 {
		t.Fatalf("built %d, range [%d,%d); want 10 built and [500,505)", len(f.entries), f.first, f.last)
	}
	if rects[500] != ggui.Rct(ggui.Pt(0, 500*24-12000), ggui.Sz(50, 20)) {
		t.Fatalf("row 500 painted at %+v, want y=0 with the offset applied", rects[500])
	}
}

func TestForWithoutViewportLaysOutEverything(t *testing.T) {
	t.Parallel()
	items := ggui.State([]todo{{1, "a"}, {2, "b"}, {3, "c"}})
	var f *EachWidget[todo, int]
	mountEachTest(t, func() {
		f = EachKeyed(items, func(t todo) int { return t.ID }, func(ggui.Build, int, ggui.Source[todo]) ggui.Widget { return EmptyBox().Size(10, 5) }).setItemExtent(30)
	})
	got := f.Layout(ggui.Loose(ggui.Sz(100, 1000)), ggui.Env{})
	if got != ggui.Sz(10, 90) || len(f.entries) != 3 {
		t.Fatalf("size %v built %d, want 10x90 and 3", got, len(f.entries))
	}
}

func TestForRowsLeaveThroughTheirTransition(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	defer ggui.SetClock(func() time.Time { return now })()
	items := ggui.State([]int{1, 2, 3})
	painted := map[int]ggui.Rect{}
	list := EachKeyed(items, func(i int) int { return i }, func(_ ggui.Build, _ int, rowItem ggui.Source[int]) ggui.Widget {
		r := rowItem
		i := reactive.Get(r)
		return ggui.FromFuncs(
			func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(50, 10)) },
			func(_ *ggui.Canvas, rect ggui.Rect) { painted[i] = rect },
		)
	}).Transition(func(w ggui.Widget) *TransitionWidget {
		return Transition(w).Slide(-20, 0).Easing(ggui.EaseLinear).Duration(100 * time.Millisecond)
	})
	p := ggui.NewProbe(list, ggui.Sz(100, 100))
	defer p.Close()
	p.Frame()
	now = now.Add(time.Second)
	p.Frame()
	if painted[2].Origin.X != 0 || painted[2].Origin.Y != 10 {
		t.Fatalf("row 2 at %+v once settled, want in place", painted[2])
	}
	reactive.Remove(items, func(i int) bool { return i == 2 })
	clear(painted)
	p.Frame()
	if _, ok := painted[2]; !ok {
		t.Fatal("the removed row vanished at once instead of leaving")
	}
	if painted[3].Origin.Y != 20 {
		t.Fatalf("row 3 at %+v while row 2 leaves, want still below it", painted[3])
	}
	now = now.Add(50 * time.Millisecond)
	clear(painted)
	p.Frame()
	if r := painted[2]; r.Origin.X != -10 {
		t.Fatalf("leaving row at %+v halfway, want slid 10 out", r)
	}
	now = now.Add(time.Second)
	clear(painted)
	p.Frame()
	p.Frame()
	if _, ok := painted[2]; ok || painted[3].Origin.Y != 10 {
		t.Fatalf("after leaving: row 2 painted %v, row 3 at %+v", ok, painted[3])
	}
}

func TestForPaintGroupsFollowRows(t *testing.T) {
	t.Parallel()
	for _, animate := range []bool{false, true} {
		name := "immediate"
		if animate {
			name = "transition"
		}
		t.Run(name, func(t *testing.T) {
			items := ggui.State([]int{1, 2, 3})
			var list *EachWidget[int, int]
			var painted []int
			groups := map[int]any{}
			p := ggui.ProbeBuilder(func() ggui.Widget {
				list = EachKeyed(items, func(id int) int { return id }, func(_ ggui.Build, _ int, rowItem ggui.Source[int]) ggui.Widget {
					item := rowItem
					id := reactive.Get(item)
					return ggui.FromFuncs(
						func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(20, 10)) },
						func(dst *ggui.Canvas, _ ggui.Rect) { painted = append(painted, id); groups[id] = dst.Grouped() },
					)
				})
				if animate {
					list.Transition(func(w ggui.Widget) *TransitionWidget {
						return Transition(w).Slide(-10, 0).Duration(100 * time.Millisecond)
					})
				}
				return list
			}, ggui.Sz(100, 100))
			defer p.Close()
			p.Advance(0)
			p.Advance(time.Second)
			original := map[int]*eachEntry[int, int]{}
			maps.Copy(original, list.entries)
			check := func(want ...int) {
				t.Helper()
				painted = nil
				clear(groups)
				p.Frame()
				if len(painted) != len(want) {
					t.Fatalf("painted %v, want %v", painted, want)
				}
				for i, id := range want {
					if painted[i] != id || groups[id] != original[id] {
						t.Fatalf("painted %v: row %d has group %v, want %p", painted, id, groups[id], original[id])
					}
				}
			}
			check(1, 2, 3)
			reactive.Set(items, []int{3, 2, 1})
			check(3, 2, 1)
			reactive.Set(items, []int{3, 1})
			if animate {
				check(3, 2, 1)
				p.Advance(50 * time.Millisecond)
				check(3, 2, 1)
				// Restoring a leaving key reuses its entry without duplicating it.
				reactive.Set(items, []int{2, 1, 3})
				check(2, 1, 3)
				reactive.Set(items, []int{1, 3})
				check(2, 1, 3)
				p.Advance(time.Second)
				check(1, 3)
			} else {
				check(3, 1)
			}
			reactive.Set(items, nil)
			p.Frame()
			p.Advance(time.Second)
			check()
		})
	}
}

func TestForEvictionReleasesOwnerChildren(t *testing.T) {
	t.Parallel()
	ids := make([]int, 1000)
	for i := range ids {
		ids[i] = i
	}
	var f *EachWidget[int, int]
	created, cleaned := 0, 0
	rt := reactive.NewRuntime()
	dispose := rt.Root(func() {
		f = EachKeyed(ggui.State(ids), func(i int) int { return i }, func(ggui.Build, int, ggui.Source[int]) ggui.Widget {
			created++
			reactive.OnCleanup(func() { cleaned++ })
			return EmptyBox().Size(10, 20)
		}).setItemExtent(20).setRetain(2)
	})
	defer dispose()
	offset := ggui.State(0.0)
	scroll := Scroll(f).BindOffset(offset)
	for i := 0; i < len(ids); i += 5 {
		reactive.Set(offset, float64(i*20))
		scroll.Layout(ggui.Tight(ggui.Sz(100, 100)), ggui.Env{})
		// The visible and retained rows are alive, and every row let go of
		// was disposed; that what a Scope disposed is let go of by its
		// owner is the kernel's, see TestScopeLetsGoOfWhatItsCleanupDisposed.
		if live := created - cleaned; live != len(f.entries) || len(f.entries) > 7 {
			t.Fatalf("after row %d: %d rows alive, %d entries", i, live, len(f.entries))
		}
	}
	dispose()
	if created != cleaned {
		t.Fatalf("created %d rows but cleaned %d", created, cleaned)
	}
}

// estimatedRows is a list of rows from 10 to 50 tall, by ID, virtualized
// on an estimate of 30, whose rows note where they are painted.
func estimatedRows(t *testing.T, items *ggui.StateValue[[]todo], painted map[int]ggui.Rect, builds *int) (*EachWidget[todo, int], *reactive.Runtime) {
	t.Helper()
	var f *EachWidget[todo, int]
	rt := mountEachTest(t, func() {
		f = EachKeyed(items, func(t todo) int { return t.ID }, func(_ ggui.Build, id int, _ ggui.Source[todo]) ggui.Widget {
			*builds++
			return ggui.FromFuncs(
				func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(50, rowHeight(id))) },
				func(_ *ggui.Canvas, r ggui.Rect) { painted[id] = r },
			)
		}).setEstimatedExtent(30)
	})
	return f, rt
}

func rowHeight(id int) float64 { return float64(10 + (id%5+5)%5*10) }

func todos(from, to int) []todo {
	var list []todo
	for i := from; i < to; i++ {
		list = append(list, todo{i, "x"})
	}
	return list
}

// frame lays out and paints s in a 100 by 100 window, noting afresh where
// each row is painted.
func frame(s *ScrollWidget, painted map[int]ggui.Rect) {
	clear(painted)
	size := s.Layout(ggui.Tight(ggui.Sz(100, 100)), ggui.Env{})
	s.Paint(nil, ggui.Rct(ggui.Pt(0, 0), size))
}

func TestEstimatedRowsBuildOnlyNearTheWindow(t *testing.T) {
	t.Parallel()
	items := ggui.State(todos(0, 1000))
	painted, builds := map[int]ggui.Rect{}, 0
	f, _ := estimatedRows(t, items, painted, &builds)
	s := Scroll(f)
	frame(s, painted)
	// Rows 0 to 4 are 10 to 50 tall: 150 of them, the window and half again.
	if builds != 5 || len(f.entries) != 5 {
		t.Fatalf("built %d rows, %d kept; want 5 of 1000", builds, len(f.entries))
	}
	if painted[2] != ggui.Rct(ggui.Pt(0, 30), ggui.Sz(50, 30)) {
		t.Fatalf("row 2 painted at %+v, want (0,30) 50x30, below rows of 10 and 20", painted[2])
	}
	// Those laid out at their size, the rest at the estimate.
	if want := 150 + 995*30.0; s.childSize.H != want {
		t.Fatalf("content height %v, want %v", s.childSize.H, want)
	}
}

func TestEstimatedRowsScrollByWhatTheReaderScrolls(t *testing.T) {
	t.Parallel()
	items := ggui.State(todos(0, 1000))
	painted, builds := map[int]ggui.Rect{}, 0
	f, rt := estimatedRows(t, items, painted, &builds)
	offset := ggui.State(20000.0)
	s := Scroll(f).BindOffset(offset)
	frame(s, painted)
	frame(s, painted)
	// Scrolling up through rows laid out for the first time, whose sizes
	// are not the estimate: a row in view before and after a step moves by
	// the step, and the rows painted meet.
	for range 200 {
		before := maps.Clone(painted)
		reactive.Set(offset, reactive.Peek(offset)-37)
		rt.Flush()
		frame(s, painted)
		ids := sortedIDs(painted)
		for i, id := range ids[1:] {
			prev := painted[ids[i]]
			if got := painted[id].Origin.Y; got != prev.Origin.Y+prev.Size.H {
				t.Fatalf("at offset %v row %d starts at %v, want %v, where row %d ends", reactive.Peek(offset), id, got, prev.Origin.Y+prev.Size.H, ids[i])
			}
		}
		moved := false
		for id, r := range painted {
			if b, ok := before[id]; ok && r.Origin.Y >= 0 && r.Origin.Y < 100 {
				if r.Origin.Y-b.Origin.Y != 37 && reactive.Peek(offset) > 0 {
					t.Fatalf("at offset %v row %d moved %v on screen, want 37", reactive.Peek(offset), id, r.Origin.Y-b.Origin.Y)
				}
				moved = true
			}
		}
		if !moved {
			t.Fatalf("at offset %v no row stayed in view across a step of 37", reactive.Peek(offset))
		}
	}
}

func TestEstimatedRowsKeepTheirPlaceAsRowsComeInAbove(t *testing.T) {
	t.Parallel()
	items := ggui.State(todos(0, 1000))
	painted, builds := map[int]ggui.Rect{}, 0
	f, rt := estimatedRows(t, items, painted, &builds)
	offset := ggui.State(3000.0)
	s := Scroll(f).BindOffset(offset)
	frame(s, painted)
	frame(s, painted)
	before := maps.Clone(painted)
	// Older rows read in above, as a conversation pages back.
	reactive.Set(items, append(todos(-40, 0), reactive.Peek(items)...))
	rt.Flush()
	frame(s, painted)
	kept := 0
	for id, r := range before {
		got, ok := painted[id]
		if !ok || r.Origin.Y+r.Size.H <= 0 || r.Origin.Y >= 100 {
			continue
		}
		if got != r {
			t.Fatalf("row %d painted at %+v once rows came in above, want %+v where it was", id, got, r)
		}
		kept++
	}
	if kept == 0 {
		t.Fatal("no row in view stayed in view once rows came in above")
	}
}

func TestEstimatedRowsFollowWhereTheListStarts(t *testing.T) {
	t.Parallel()
	items := ggui.State(todos(0, 1000))
	painted, builds := map[int]ggui.Rect{}, 0
	f, _ := estimatedRows(t, items, painted, &builds)
	var head ggui.Rect
	offset := ggui.State(5000.0)
	s := Scroll(Column(probe(100, 400, &head), f)).BindOffset(offset)
	frame(s, painted)
	frame(s, painted)
	// The list starts 400 into the content: the window, 5000 in, shows
	// rows from 4600 into the list.
	ids := sortedIDs(painted)
	if len(ids) == 0 {
		t.Fatal("no rows painted under a header")
	}
	var covered bool
	for _, id := range ids {
		r := painted[id]
		if r.Origin.Y <= 0 && r.Origin.Y+r.Size.H > 0 {
			covered = true
		}
	}
	if !covered {
		t.Fatalf("rows %v painted at %v.., none at the window's top", ids, painted[ids[0]])
	}
}

func sortedIDs(m map[int]ggui.Rect) []int {
	ids := make([]int, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

func TestEstimatedRowsAreWindowedThroughAScrollAcross(t *testing.T) {
	t.Parallel()
	items := ggui.State(todos(0, 1000))
	painted, builds := map[int]ggui.Rect{}, 0
	f, _ := estimatedRows(t, items, painted, &builds)
	// A diff's long lines scroll sideways inside its scroll down.
	s := Scroll(Scroll(f).Horizontal())
	frame(s, painted)
	if builds == 0 || builds > 20 {
		t.Fatalf("built %d of 1000 rows inside a scroll across, want only those near the window", builds)
	}
}

func TestFixedRowsUnderAHeaderFillTheWindow(t *testing.T) {
	t.Parallel()
	items := ggui.State(todos(0, 1000))
	painted := map[int]ggui.Rect{}
	var f *EachWidget[todo, int]
	mountEachTest(t, func() {
		f = EachKeyed(items, func(t todo) int { return t.ID }, func(_ ggui.Build, id int, _ ggui.Source[todo]) ggui.Widget {
			return ggui.FromFuncs(
				func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(50, 20)) },
				func(_ *ggui.Canvas, r ggui.Rect) { painted[id] = r },
			)
		}).setItemExtent(20)
	})
	var head ggui.Rect
	offset := ggui.State(5000.0)
	s := Scroll(Column(probe(100, 410, &head), f)).BindOffset(offset)
	frame(s, painted)
	frame(s, painted)
	// The list starts 410 into the content, so the window, 5000 in, shows
	// it from 4590: rows 229 to 234, the first from 10 above the window's
	// top, the last to 10 below its foot.
	for id := 229; id <= 234; id++ {
		if _, ok := painted[id]; !ok {
			t.Fatalf("row %d, in the window, not painted; painted %v", id, sortedIDs(painted))
		}
	}
	if r := painted[229]; r.Origin.Y != -10 {
		t.Fatalf("row 229 painted at %v, want 10 above the window's top", r.Origin.Y)
	}
}

func BenchmarkForFrame(b *testing.B) {
	for _, n := range []int{1000, 10000} {
		for _, changed := range []bool{false, true} {
			b.Run(fmt.Sprintf("rows=%d/changed=%t", n, changed), func(b *testing.B) {
				values := make([]*ggui.StateValue[int], n)
				ids := make([]int, n)
				for i := range ids {
					ids[i], values[i] = i, ggui.State(0)
				}
				items := ggui.State(ids)
				p := ggui.ProbeBuilder(func() ggui.Widget {
					return EachKeyed(items, func(id int) int { return id }, func(_ ggui.Build, _ int, rowItem ggui.Source[int]) ggui.Widget {
						item := rowItem
						return ggui.Reactive(func() ggui.Widget { return EmptyBox().Size(float64(reactive.Get(values[reactive.Get(item)])%7+1), 1) })
					})
				}, ggui.Sz(100, 100))
				defer p.Close()
				p.Frame()
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					if changed {
						reactive.Set(values[i%n], i+1)
					}
					p.Frame()
				}
				b.StopTimer()
			})
		}
	}
}

// Many rows removed at once with a Transition each leave from their own
// place: the leaving rows are merged back among the rest in the order of
// the places they left, however the removals were ranged over, and a row
// whose item comes back mid-leave returns to the list.
func TestForManyRowsLeaveInTheirPlaces(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	defer ggui.SetClock(func() time.Time { return now })()
	ids := make([]int, 20)
	for i := range ids {
		ids[i] = i
	}
	items := ggui.State(ids)
	painted := map[int]ggui.Rect{}
	list := EachKeyed(items, func(i int) int { return i }, func(_ ggui.Build, i int, _ ggui.Source[int]) ggui.Widget {
		return ggui.FromFuncs(
			func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(50, 10)) },
			func(_ *ggui.Canvas, rect ggui.Rect) { painted[i] = rect },
		)
	}).Transition(func(w ggui.Widget) *TransitionWidget {
		return Transition(w).Fade().Duration(100 * time.Millisecond)
	})
	p := ggui.NewProbe(list, ggui.Sz(100, 400))
	defer p.Close()
	p.Frame()
	now = now.Add(time.Second)
	p.Frame()
	gone := map[int]bool{0: true, 1: true, 2: true, 7: true, 8: true, 13: true, 19: true}
	reactive.Remove(items, func(i int) bool { return gone[i] })
	clear(painted)
	p.Frame()
	for i := range ids {
		if r, ok := painted[i]; !ok || r.Origin.Y != float64(i*10) {
			t.Fatalf("row %d painted at %+v (painted %t) while rows leave, want at y=%d", i, r, ok, i*10)
		}
	}
	// 8 comes back before it has gone; the rest finish leaving.
	reactive.Append(items, 8)
	now = now.Add(time.Second)
	clear(painted)
	p.Frame()
	p.Frame()
	if len(list.leaving) != 0 || len(list.leaveKeys) != 0 {
		t.Fatalf("%d rows still leaving after their Transition ended", len(list.leaving))
	}
	if _, ok := painted[8]; !ok || len(painted) != len(ids)-len(gone)+1 {
		t.Fatalf("painted %d rows, with 8 %v, want %d with 8 back", len(painted), painted[8], len(ids)-len(gone)+1)
	}
	for k := range gone {
		if _, ok := painted[k]; ok && k != 8 {
			t.Fatalf("row %d painted after it left", k)
		}
	}
}

// Clearing a list whose rows have a Transition: every removed row's place
// is found in one map rather than by searching the list for each.
func BenchmarkForClearWithTransition(b *testing.B) {
	for _, n := range []int{1000, 4000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			ids := make([]int, n)
			for i := range ids {
				ids[i] = i
			}
			items := ggui.State(ids)
			p := ggui.ProbeBuilder(func() ggui.Widget {
				return EachKeyed(items, func(id int) int { return id }, func(ggui.Build, int, ggui.Source[int]) ggui.Widget {
					return EmptyBox().Size(1, 1)
				}).Transition(func(w ggui.Widget) *TransitionWidget { return Transition(w).Fade().Duration(time.Hour) })
			}, ggui.Sz(100, 100))
			defer p.Close()
			p.Frame()
			b.ReportAllocs()
			for b.Loop() {
				reactive.Set(items, nil)
				p.Frame()
				b.StopTimer()
				reactive.Set(items, ids)
				p.Frame()
				b.StartTimer()
			}
		})
	}
}

// Scroll frames over rows already measured, in a list of 100k rows of any
// size: what a frame costs when only the window moved.
func BenchmarkEstimatedScrollFrame(b *testing.B) {
	items := ggui.State(todos(0, 100000))
	painted, builds := map[int]ggui.Rect{}, 0
	var f *EachWidget[todo, int]
	rt := reactive.NewRuntime()
	dispose := rt.Root(func() {
		reactive.Observe(func() {
			f = EachKeyed(items, func(t todo) int { return t.ID }, func(_ ggui.Build, id int, _ ggui.Source[todo]) ggui.Widget {
				builds++
				return ggui.FromFuncs(
					func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(50, rowHeight(id))) },
					func(_ *ggui.Canvas, r ggui.Rect) { painted[id] = r },
				)
			}).setEstimatedExtent(30)
		})
	})
	defer dispose()
	offset := ggui.State(1500000.0)
	s := Scroll(f).BindOffset(offset)
	for range 4 {
		frame(s, painted)
	}
	at := reactive.Peek(offset)
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		reactive.Set(offset, at+float64(i%2)*5)
		frame(s, painted)
	}
}

// tagged is an item == cannot compare, for its slice.
type tagged struct {
	ID   int
	Tags []string
}

// Without a comparison a list of items == cannot compare tells every row
// of every change; with ItemEqual only the rows whose items differ run
// again.
func TestItemEqualKeepsUnchangedRowsStill(t *testing.T) {
	t.Parallel()
	for _, withEq := range []bool{false, true} {
		list := make([]tagged, 50)
		for i := range list {
			list[i] = tagged{i, []string{"a"}}
		}
		items := ggui.State(list)
		runs := map[int]int{}
		p := ggui.ProbeBuilder(func() ggui.Widget {
			each := EachKeyed(items, func(r tagged) int { return r.ID }, func(_ ggui.Build, _ int, row ggui.Source[tagged]) ggui.Widget {
				return ggui.Reactive(func() ggui.Widget {
					r := reactive.Get(row)
					runs[r.ID]++
					return EmptyBox().Size(1, 1)
				})
			})
			if withEq {
				each.ItemEqual(func(a, b tagged) bool { return a.ID == b.ID && slices.Equal(a.Tags, b.Tags) })
			}
			return each
		}, ggui.Sz(100, 100))
		p.Frame()
		clear(runs)
		next := slices.Clone(list)
		next[7] = tagged{7, []string{"a", "b"}}
		next = append(next, tagged{50, nil})
		reactive.Set(items, next)
		p.Frame()
		p.Close()
		if runs[7] != 1 || runs[50] != 1 {
			t.Fatalf("withEq=%t: the changed row ran %d times and the new one %d, want 1 each", withEq, runs[7], runs[50])
		}
		if want := map[bool]int{false: 51, true: 2}[withEq]; len(runs) != want {
			t.Fatalf("withEq=%t: %d rows ran again, want %d", withEq, len(runs), want)
		}
	}
}

// Frames that only scroll an EstimatedExtent list keep its rows where
// placing them afresh puts them, and rows measured as they scroll in keep
// what is in view in place as before.
func TestEstimatedScrollFramesPlaceAsAFreshPlace(t *testing.T) {
	t.Parallel()
	items := ggui.State(todos(0, 2000))
	painted, builds := map[int]ggui.Rect{}, 0
	f, rt := estimatedRows(t, items, painted, &builds)
	f.setRetainAll()
	offset := ggui.State(30000.0)
	s := Scroll(f).BindOffset(offset)
	frame(s, painted)
	frame(s, painted)
	for step := range 120 {
		// Back and forth over rows measured, and on down into new ones.
		d := []float64{-23, 23, 41}[step%3]
		reactive.Set(offset, reactive.Peek(offset)+d)
		rt.Flush()
		frame(s, painted)
		var fresh virtual.Estimate[int]
		for i, k := range f.keys {
			if e := f.entries[k]; e != nil && e.seen > 0 {
				fresh.Measure(k, rowHeight(i))
			}
		}
		fresh.Place(f.keys, f.estimate, 0)
		for i := range len(f.keys) + 1 {
			got, _ := f.est.Start(i)
			want, _ := fresh.Start(i)
			if got != want {
				t.Fatalf("step %d: row %d starts at %v, a fresh Place puts it at %v", step, i, got, want)
			}
		}
	}
}

// Scroll frames deep into a list of 100k fixed rows with sticky headers
// far apart: finding the header of the section in view.
func BenchmarkStickyScrollFrame(b *testing.B) {
	ids := make([]int, 100000)
	for i := range ids {
		ids[i] = i
	}
	painted := map[int]ggui.Rect{}
	var f *EachWidget[int, int]
	rt := reactive.NewRuntime()
	dispose := rt.Root(func() {
		reactive.Observe(func() {
			f = EachKeyed(ggui.State(ids), func(i int) int { return i }, func(_ ggui.Build, id int, _ ggui.Source[int]) ggui.Widget {
				return ggui.FromFuncs(
					func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(50, 20)) },
					func(_ *ggui.Canvas, r ggui.Rect) { painted[id] = r },
				)
			}).setItemExtent(20).StickyHeaders(func(i int) bool { return i%50000 == 0 })
		})
	})
	defer dispose()
	offset := ggui.State(1900000.0)
	s := Scroll(f).BindOffset(offset)
	frame(s, painted)
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		reactive.Set(offset, 1900000+float64(i%2)*5)
		frame(s, painted)
	}
}

// The header rows a virtual list pins are found again when its items
// change, so the header pinned is the one now above the window.
func TestStickyHeadersFollowTheItems(t *testing.T) {
	t.Parallel()
	values := func(from int) []int {
		v := make([]int, 100)
		for i := range v {
			v[i] = from + i
		}
		return v
	}
	items := ggui.State(values(0))
	painted := map[int]ggui.Rect{}
	each := EachKeyed(items, func(v int) int { return v }, func(_ ggui.Build, v int, _ ggui.Source[int]) ggui.Widget {
		return ggui.FromFuncs(
			func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(100, 20)) },
			func(_ *ggui.Canvas, r ggui.Rect) { painted[v] = r },
		)
	}).setItemExtent(20).StickyHeaders(func(v int) bool { return v%10 == 0 })
	p := ggui.NewProbe(Scroll(each).BindOffset(ggui.State(250.0)), ggui.Sz(100, 60))
	defer p.Close()
	p.Frame()
	if painted[10].Origin.Y != 0 {
		t.Fatalf("header 10 at %v, want pinned at 0", painted[10])
	}
	// Now 10 is the row at index 7, and the row at index 10 is no header.
	reactive.Set(items, values(3))
	clear(painted)
	p.Frame()
	if r, ok := painted[10]; !ok || r.Origin.Y != 0 {
		t.Fatalf("after the items moved, header 10 at %v (painted %t), want pinned at 0", r, ok)
	}
	if r, ok := painted[13]; ok && r.Origin.Y == 0 {
		t.Fatal("the row where a header used to be is pinned")
	}
}

// ItemEqual(nil) tells every kept row of every change, even of items ==
// could compare, as WithEqual(nil) does for a State.
func TestItemEqualNilTellsEveryRow(t *testing.T) {
	t.Parallel()
	items := ggui.State([]int{1, 2, 3})
	runs := 0
	p := ggui.ProbeBuilder(func() ggui.Widget {
		return Each(items, func(_ int, row EachItem[int]) ggui.Widget {
			return ggui.Reactive(func() ggui.Widget { reactive.Get(row.Value); runs++; return EmptyBox().Size(1, 1) })
		}).ItemEqual(nil)
	}, ggui.Sz(100, 100))
	defer p.Close()
	p.Frame()
	runs = 0
	reactive.Set(items, []int{1, 2, 3, 4})
	p.Frame()
	if runs != 4 {
		t.Fatalf("%d rows ran after an append, want all 3 kept and the new one", runs)
	}
}

// Frames of a list of 5000 rows, every one laid out, with sticky headers,
// scrolled into its middle: finding the header pinned over the window.
func BenchmarkStickyPlainFrame(b *testing.B) {
	ids := make([]int, 5000)
	for i := range ids {
		ids[i] = i
	}
	painted := map[int]ggui.Rect{}
	var f *EachWidget[int, int]
	rt := reactive.NewRuntime()
	dispose := rt.Root(func() {
		reactive.Observe(func() {
			f = EachKeyed(ggui.State(ids), func(i int) int { return i }, func(_ ggui.Build, id int, _ ggui.Source[int]) ggui.Widget {
				return ggui.FromFuncs(
					func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(50, 20)) },
					func(_ *ggui.Canvas, r ggui.Rect) { painted[id] = r },
				)
			}).StickyHeaders(func(i int) bool { return i%1000 == 0 })
		})
	})
	defer dispose()
	offset := ggui.State(50000.0)
	s := Scroll(f).BindOffset(offset)
	frame(s, painted)
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		reactive.Set(offset, 50000+float64(i%2)*5)
		frame(s, painted)
	}
}

// Rows leaving a list with sticky headers keep their places, and the
// header pinned over the window is still the one of the section it starts
// in, found among the live rows and pushed out by the next header's.
func TestStickyHeadersPinAmongLeavingRows(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	defer ggui.SetClock(func() time.Time { return now })()
	list := make([]int, 100)
	for i := range list {
		list[i] = i
	}
	items := ggui.State(list)
	painted := map[int]ggui.Rect{}
	each := EachKeyed(items, func(v int) int { return v }, func(_ ggui.Build, v int, _ ggui.Source[int]) ggui.Widget {
		return ggui.FromFuncs(
			func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(100, 20)) },
			func(_ *ggui.Canvas, r ggui.Rect) { painted[v] = r },
		)
	}).StickyHeaders(func(v int) bool { return v%10 == 0 }).Transition(func(w ggui.Widget) *TransitionWidget {
		return Transition(w).Fade().Duration(time.Hour)
	})
	offset := ggui.State(250.0)
	p := ggui.NewProbe(Scroll(each).BindOffset(offset), ggui.Sz(100, 60))
	defer p.Close()
	p.Frame()
	reactive.Remove(items, func(v int) bool { return v == 3 || v == 15 })
	clear(painted)
	p.Frame()
	if painted[10].Origin.Y != 0 {
		t.Fatalf("with rows leaving, header 10 at %v, want pinned at 0", painted[10])
	}
	reactive.Set(offset, 390)
	clear(painted)
	p.Frame()
	if painted[10].Origin.Y != -10 || painted[20].Origin.Y != 10 {
		t.Fatalf("with rows leaving at 390: header 10 at %v, 20 at %v; want 10 pushed to -10", painted[10], painted[20])
	}
}

// Rows leaving a list under a layout cache, as every Component is, slide
// out in a window's own frames, one layout a frame with no input, until
// they have gone and the window rests. The layout each frame asks for is
// asked as the list is laid out, within the measurement of the caches
// above it.
func TestForRowsLeaveInAWindowsFrames(t *testing.T) {
	items := ggui.State([]int{1, 2, 3})
	painted := map[int]ggui.Rect{}
	p := ggui.NewWindowProbe(func() ggui.Widget {
		list := EachKeyed(items, func(i int) int { return i }, func(_ ggui.Build, _ int, rowItem ggui.Source[int]) ggui.Widget {
			i := reactive.Get(rowItem)
			return ggui.FromFuncs(
				func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(50, 10)) },
				func(_ *ggui.Canvas, rect ggui.Rect) { painted[i] = rect },
			)
		}).Transition(func(w ggui.Widget) *TransitionWidget {
			return Transition(w).Slide(-20, 0).Easing(ggui.EaseLinear).Duration(100 * time.Millisecond)
		})
		return Column(ggui.Component(func(ggui.Build) ggui.Widget { return Column(list) }), EmptyBox().Size(50, 10))
	}, ggui.Sz(200, 200))
	defer p.Close()
	p.Run(16*time.Millisecond, 10)
	reactive.Remove(items, func(i int) bool { return i == 2 })
	var xs []float64
	var frames []ggui.WindowFrame
	for range 30 {
		clear(painted)
		fr := p.Step(16 * time.Millisecond)
		frames = append(frames, fr)
		if r, ok := painted[2]; ok {
			xs = append(xs, r.Origin.X)
		}
		if !fr.Next {
			break
		}
	}
	if n := len(frames); frames[n-1].Next {
		t.Fatalf("the window never came to rest: %v", frames)
	}
	if len(xs) < 4 || xs[len(xs)-1] > -15 {
		t.Fatalf("the leaving row was painted at %v, want it sliding out over several frames", xs)
	}
	if _, ok := painted[2]; ok || painted[3].Origin.Y != 10 {
		t.Fatalf("after leaving: row 2 painted %v, row 3 at %+v", ok, painted[3])
	}
}

func TestEachKeysByValue(t *testing.T) {
	t.Parallel()
	tags := ggui.State([]string{"a", "b"})
	builds := 0
	list := Each(tags, func(_ int, rowItem EachItem[string]) ggui.Widget { r := rowItem.Value; builds++; return TextOf(r) })
	p := ggui.NewProbe(list, ggui.Sz(100, 100))
	defer p.Close()
	p.Frame()
	reactive.Set(tags, []string{"b", "a", "c"})
	p.Frame()
	if builds != 3 {
		t.Fatalf("builds = %d, want 3: a and b are kept by value", builds)
	}
}

func TestForRetainEvictsOffscreenRows(t *testing.T) {
	t.Parallel()
	var items []int
	for i := range 100 {
		items = append(items, i)
	}
	src := ggui.State(items)
	var f *EachWidget[int, int]
	off := ggui.State(0.0)
	mountEachTest(t, func() {
		f = EachKeyed(src, func(i int) int { return i }, func(ggui.Build, int, ggui.Source[int]) ggui.Widget { return EmptyBox().Size(10, 10) }).setItemExtent(10).setRetain(2)
	})
	p := ggui.NewProbe(Scroll(f).BindOffset(off), ggui.Sz(10, 50))
	p.Frame()
	reactive.Set(off, 500)
	p.Frame()
	if n := len(f.entries); n != 5+2 {
		t.Fatalf("mounted rows = %d, want 7", n)
	}
}

func TestSemanticsListCountsItems(t *testing.T) {
	t.Parallel()
	items := ggui.State([]string{"a", "b", "c"})
	p := ggui.NewProbe(Each(items, func(_ int, rowItem EachItem[string]) ggui.Widget { s := rowItem.Value; return TextOf(s) }), ggui.Sz(100, 200))
	defer p.Close()
	tree := p.Semantics()
	list, ok := tree.Find(ggui.RoleList, "")
	if !ok {
		t.Fatalf("no list:\n%s", tree)
	}
	if list.Max != 3 {
		t.Errorf("list.Max = %g, want 3", list.Max)
	}
	if len(list.Children) != 3 {
		t.Fatalf("%d items, want 3:\n%s", len(list.Children), tree)
	}
	third := tree.At(list.Children[2])
	if third.Role != ggui.RoleListItem || third.Now != 3 || third.Max != 3 {
		t.Errorf("third item = %v, want item 3 of 3", third.Node)
	}
	if kids := third.Children; len(kids) != 1 || tree.At(kids[0]).Name != "c" {
		t.Errorf("the item does not hold its row:\n%s", tree)
	}
}

func TestEachBaselineVirtualAndEmpty(t *testing.T) {
	t.Parallel()
	items := ggui.State([]string{"a", "b", "c"})
	virt := Each(items, func(_ int, it EachItem[string]) ggui.Widget { return TextOf(it.Value) }).setItemExtent(20)
	p := ggui.NewProbe(Scroll(virt), ggui.Sz(100, 60))
	defer p.Close()
	p.Frame()
	if b, ok := virt.Baseline(); !ok || b <= 0 {
		t.Fatalf("virtual Each Baseline() = (%v, %v), want positive baseline without panicking", b, ok)
	}

	empty := ggui.State([]string(nil))
	withElse := Each(empty, func(_ int, it EachItem[string]) ggui.Widget { return TextOf(it.Value) }).
		Else(func() ggui.Widget { return Text("none") })
	p2 := ggui.NewProbe(withElse, ggui.Sz(100, 60))
	defer p2.Close()
	p2.Frame()
	if b, ok := withElse.Baseline(); !ok || b <= 0 {
		t.Fatalf("empty Each with Else Baseline() = (%v, %v), want positive baseline", b, ok)
	}
}

func TestEachZeroDurationLeaveCompletesImmediately(t *testing.T) {
	t.Parallel()
	items := ggui.State([]int{1, 2})
	list := EachKeyed(items, func(v int) int { return v }, func(ggui.Build, int, ggui.Source[int]) ggui.Widget {
		return EmptyBox().Size(50, 10)
	}).Transition(func(w ggui.Widget) *TransitionWidget {
		return Transition(w).Fade().Duration(0)
	})
	p := ggui.NewProbe(list, ggui.Sz(100, 100))
	defer p.Close()
	p.Frame()
	reactive.Set(items, []int{1})
	p.Frame()
	if len(list.leaving) != 0 {
		t.Fatalf("Duration(0) leaving row leaked: %d rows still leaving", len(list.leaving))
	}
}

func TestEachGapClearsSpaceAndPinnedKeepsCrossAlign(t *testing.T) {
	t.Parallel()
	items := ggui.State([]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9})
	list := EachKeyed(items, func(v int) int { return v }, func(_ ggui.Build, _ int, it ggui.Source[int]) ggui.Widget {
		return EmptyBox().Size(40, 20)
	}).Space(4).Gap(0).setItemExtent(20).Align(AlignCenter).StickyHeaders(func(v int) bool { return v == 0 })
	if list.space != 0 {
		t.Fatalf("Each.Gap did not clear space=%v", list.space)
	}
	off := ggui.State(60.0) // row 0 scrolled past f.first (row 3)
	p := ggui.NewProbe(Scroll(list).BindOffset(off), ggui.Sz(100, 40))
	defer p.Close()
	p.Frame()
	_, _, pinRect := list.pinned(ggui.Rct(ggui.Pt(0, -60), ggui.Sz(100, 200)))
	if pinRect.Origin.X != 30 {
		t.Fatalf("pinned header cross origin = %v, want centered at 30", pinRect.Origin.X)
	}
}

func TestEachKeyedPassesImmutableKey(t *testing.T) {
	t.Parallel()
	items := ggui.State([]todo{{42, "initial"}})
	var capturedKey int
	var reactiveName string
	var f ggui.Widget
	rt := mountEachTest(t, func() {
		f = EachKeyed(items, func(v todo) int { return v.ID }, func(_ ggui.Build, key int, it ggui.Source[todo]) ggui.Widget {
			capturedKey = key
			return ggui.Reactive(func() ggui.Widget {
				reactiveName = reactive.Get(it).Name
				return EmptyBox().Size(10, 10)
			})
		})
	})
	layoutFor(f)
	if capturedKey != 42 || reactiveName != "initial" {
		t.Fatalf("before update: key=%d reactive=%q", capturedKey, reactiveName)
	}
	reactive.Set(items, []todo{{42, "updated"}})
	rt.Flush()
	layoutFor(f)
	if capturedKey != 42 || reactiveName != "updated" {
		t.Fatalf("after update: key=%d reactive=%q, want 42/updated", capturedKey, reactiveName)
	}
}

// BUG-58: Unmounting an empty EachKeyed with Else must clear f.empty and
// f.emptyDispose in OnCleanup so remounting renders fresh and never double-disposes.
func TestEachElseRemountAfterUnmountCleanup(t *testing.T) {
	t.Parallel()
	show := ggui.State(true)
	items := ggui.State([]int(nil))
	elseBuilds, elseCleanups := 0, 0
	var list *EachWidget[int, int]

	root := ggui.If(show, func() ggui.Widget {
		list = EachKeyed(items, func(v int) int { return v }, func(ggui.Build, int, ggui.Source[int]) ggui.Widget {
			return EmptyBox().Size(20, 10)
		}).Else(func() ggui.Widget {
			elseBuilds++
			reactive.OnCleanup(func() { elseCleanups++ })
			return Text("empty")
		})
		return list
	})

	p := ggui.NewProbe(root, ggui.Sz(100, 100))
	defer p.Close()
	p.Frame()
	if elseBuilds != 1 || elseCleanups != 0 {
		t.Fatalf("initial mount: builds=%d cleanups=%d, want 1/0", elseBuilds, elseCleanups)
	}

	// Unmount while empty.
	reactive.Set(show, false)
	p.Frame()
	if elseCleanups != 1 {
		t.Fatalf("after unmount: cleanups=%d, want 1", elseCleanups)
	}
	if list.empty != nil || list.emptyDispose != nil || len(list.children) != 0 || len(list.childEntries) != 0 || len(list.visible) != 0 {
		t.Fatalf("OnCleanup left stale state: empty=%v emptyDispose=%v children=%d childEntries=%d visible=%d",
			list.empty != nil, list.emptyDispose != nil, len(list.children), len(list.childEntries), len(list.visible))
	}

	// Remount while still empty: must create fresh Else branch.
	reactive.Set(show, true)
	p.Frame()
	if elseBuilds != 2 || elseCleanups != 1 {
		t.Fatalf("after remount empty: builds=%d cleanups=%d, want 2/1", elseBuilds, elseCleanups)
	}
	if _, ok := p.Semantics().Find(ggui.RoleText, "empty"); !ok {
		t.Fatal("remounted Else branch did not render")
	}

	// Transition from empty to populated: disposes Else exactly once.
	reactive.Set(items, []int{1})
	p.Frame()
	if elseCleanups != 2 {
		t.Fatalf("after populating items: cleanups=%d, want 2", elseCleanups)
	}
}

// BUG-62: Shrinking visible rows in layoutEstimated must nil backing pointers
// past len(f.visible) so evicted row entries can be garbage collected.
func TestEachLayoutEstimatedClearsVisibleTail(t *testing.T) {
	t.Parallel()
	items := ggui.State([]todo{{1, "a"}, {2, "b"}, {3, "c"}, {4, "d"}, {5, "e"}})
	painted := map[int]ggui.Rect{}
	builds := 0
	f, rt := estimatedRows(t, items, painted, &builds)

	// First layout in a tall viewport shows all 5 rows.
	f.Layout(ggui.Loose(ggui.Sz(100, 300)), ggui.Env{})
	if len(f.visible) != 5 {
		t.Fatalf("initial visible len = %d, want 5", len(f.visible))
	}
	origCap := cap(f.visible)

	// Shrink items to 1 row: backing tail [1:origCap] must be nilled.
	reactive.Set(items, []todo{{1, "a"}})
	rt.Flush()
	f.Layout(ggui.Loose(ggui.Sz(100, 300)), ggui.Env{})
	if len(f.visible) != 1 {
		t.Fatalf("shrunk visible len = %d, want 1", len(f.visible))
	}
	backing := f.visible[:origCap]
	for i := 1; i < len(backing); i++ {
		if backing[i] != nil {
			t.Fatalf("f.visible backing[%d] = %p after shrink, want nil", i, backing[i])
		}
	}
}

// BUG-63: While a row is leaving under Transition, live rows must carry their
// 1-based position within len(live) and leaving rows must not emit RoleListItem.
func TestEachLeavingRowsSemanticsPositions(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	defer ggui.SetClock(func() time.Time { return now })()

	items := ggui.State([]string{"a", "b", "c"})
	list := EachKeyed(items, func(s string) string { return s }, func(_ ggui.Build, _ string, it ggui.Source[string]) ggui.Widget {
		return TextOf(it)
	}).Transition(func(w ggui.Widget) *TransitionWidget {
		return Transition(w).Fade().Duration(200 * time.Millisecond)
	})
	p := ggui.NewProbe(list, ggui.Sz(100, 200))
	defer p.Close()
	p.Frame()
	now = now.Add(time.Second)
	p.Frame()

	// Remove middle item "b"; while it leaves, live count is 2 ("a", "c").
	reactive.Set(items, []string{"a", "c"})
	now = now.Add(50 * time.Millisecond)
	p.Frame()

	tree := p.Semantics()
	listNode, ok := tree.Find(ggui.RoleList, "")
	if !ok {
		t.Fatalf("missing RoleList in semantics:\n%s", tree)
	}
	if listNode.Max != 2 {
		t.Fatalf("RoleList.Max = %g, want 2", listNode.Max)
	}
	var itemPositions []struct {
		name string
		now  float64
		max  float64
	}
	for _, cid := range listNode.Children {
		n := tree.At(cid)
		if n.Role != ggui.RoleListItem {
			continue
		}
		if n.Now > n.Max || n.Now < 1 {
			t.Fatalf("invalid RoleListItem position Now=%g Max=%g in:\n%s", n.Now, n.Max, tree)
		}
		name := ""
		if len(n.Children) > 0 {
			name = tree.At(n.Children[0]).Name
		}
		itemPositions = append(itemPositions, struct {
			name string
			now  float64
			max  float64
		}{name, n.Now, n.Max})
	}
	if len(itemPositions) != 2 {
		t.Fatalf("got %d RoleListItem nodes (%+v), want 2 (leaving row must not emit RoleListItem):\n%s", len(itemPositions), itemPositions, tree)
	}
	if itemPositions[0].name != "a" || itemPositions[0].now != 1 || itemPositions[0].max != 2 ||
		itemPositions[1].name != "c" || itemPositions[1].now != 2 || itemPositions[1].max != 2 {
		t.Fatalf("RoleListItem positions = %+v, want [a:1/2 c:2/2]", itemPositions)
	}
}

// referenceEvict simulates the original O(Retain) lagging-pointer eviction on a
// snapshot of an EachWidget's LRU list (oldest-to-newest offscreen keys, plus
// whether each key is busy) and returns the exact sequence of evicted keys.
func referenceEvict(offscreenOldestFirst []int, busy map[int]bool, retain int) []int {
	kept := 0
	evIdx := 0
	var evicted []int
	for i := range offscreenOldestFirst {
		k := offscreenOldestFirst[i]
		if busy[k] {
			continue
		}
		if kept < retain {
			kept++
			continue
		}
		for evIdx < len(offscreenOldestFirst) && busy[offscreenOldestFirst[evIdx]] {
			evIdx++
		}
		evicted = append(evicted, offscreenOldestFirst[evIdx])
		evIdx++
	}
	return evicted
}

// checkEachLRUInvariants asserts that f.entries, f.lruHead..f.lruTail, and
// f.seenCount are consistent and no on-screen entry was evicted.
func checkEachLRUInvariants[T any, K comparable](t *testing.T, f *EachWidget[T, K]) {
	t.Helper()
	count := 0
	seenOnFrame := 0
	inOffscreen := false
	for cur := f.lruHead; cur != nil; cur = cur.lruNext {
		count++
		if !cur.inLRU {
			t.Fatalf("LRU node %v has inLRU=false", cur.key)
		}
		if f.entries[cur.key] != cur {
			t.Fatalf("LRU node %v missing or mismatched in f.entries", cur.key)
		}
		if cur.seen == f.frame {
			if inOffscreen {
				t.Fatalf("on-screen node %v appears after offscreen nodes in LRU", cur.key)
			}
			seenOnFrame++
		} else {
			inOffscreen = true
		}
		if cur.lruNext == nil && cur != f.lruTail {
			t.Fatalf("LRU tail mismatch: last=%v tail=%v", cur.key, f.lruTail.key)
		}
	}
	if count != len(f.entries) {
		t.Fatalf("LRU count=%d != len(entries)=%d", count, len(f.entries))
	}
	if seenOnFrame != f.seenCount {
		t.Fatalf("seenOnFrame=%d != f.seenCount=%d", seenOnFrame, f.seenCount)
	}
}

type testRowHandler struct {
	onScroll bool
}

func (h *testRowHandler) HandlePointer(e ggui.PointerEvent) bool {
	if e.Kind == ggui.PointerScroll {
		return h.onScroll
	}
	return true
}

func (h *testRowHandler) HandleKey(ggui.KeyEvent) {}

func TestEachEvictMatchesReferenceAcrossRetainAndPatterns(t *testing.T) {
	t.Parallel()
	for _, retain := range []int{0, 2, 32, 512, 4096} {
		t.Run(fmt.Sprintf("retain=%d", retain), func(t *testing.T) {
			t.Parallel()
			total := max(retain+400, 600)
			ids := make([]int, total)
			for i := range ids {
				ids[i] = i
			}
			items := ggui.State(ids)
			offset := ggui.State(0.0)
			var evicted []int
			var f *EachWidget[int, int]
			rt := reactive.NewRuntime()
			dispose := rt.Root(func() {
				f = EachKeyed(items, func(id int) int { return id }, func(_ ggui.Build, id int, _ ggui.Source[int]) ggui.Widget {
					reactive.OnCleanup(func() { evicted = append(evicted, id) })
					return EmptyBox().Size(100, 20)
				}).setItemExtent(20).setRetain(retain)
			})
			defer dispose()
			s := Scroll(f).BindOffset(offset)
			c := ggui.Tight(ggui.Sz(120, 100)) // 5 visible rows per viewport

			// Model the LRU list independently from oldest to newest.
			var modelLRU []int // newest at index 0, oldest at end
			touch := func(id int) {
				if idx := slices.Index(modelLRU, id); idx >= 0 {
					modelLRU = append(modelLRU[:idx], modelLRU[idx+1:]...)
				}
				modelLRU = append([]int{id}, modelLRU...)
			}
			step := func(row int) {
				t.Helper()
				evicted = evicted[:0]
				reactive.Set(offset, float64(row*20))
				s.Layout(c, ggui.Env{})
				checkEachLRUInvariants(t, f)

				// Mirror layoutFixed's markSeen order: f.first .. f.last-1.
				visSet := map[int]bool{}
				for r := f.first; r < f.last; r++ {
					touch(r)
					visSet[r] = true
				}
				// Offscreen entries from oldest to newest.
				var offOldest []int
				for i := len(modelLRU) - 1; i >= 0; i-- {
					if !visSet[modelLRU[i]] {
						offOldest = append(offOldest, modelLRU[i])
					}
				}
				wantEvicted := referenceEvict(offOldest, nil, retain)
				if !slices.Equal(evicted, wantEvicted) {
					t.Fatalf("row=%d: evicted=%v, want %v", row, evicted, wantEvicted)
				}
				for _, k := range wantEvicted {
					if idx := slices.Index(modelLRU, k); idx >= 0 {
						modelLRU = append(modelLRU[:idx], modelLRU[idx+1:]...)
					}
				}
				if len(f.entries) != len(modelLRU) {
					t.Fatalf("row=%d: len(entries)=%d != model=%d", row, len(f.entries), len(modelLRU))
				}
				for _, k := range modelLRU {
					if f.entries[k] == nil {
						t.Fatalf("row=%d: expected key %d to survive eviction", row, k)
					}
				}
			}

			// Step forward past Retain to exercise O(1) steady-state eviction.
			limit := min(retain+25, total-20)
			for r := 0; r <= limit; r++ {
				step(r)
			}
			// Fast forward jump (large excess > 1).
			step(min(limit+80, total-10))
			// Reverse scroll back through retained + newly built rows.
			for r := min(limit+80, total-10) - 1; r >= max(0, limit+65); r-- {
				step(r)
			}
			// Fast jump back to 0.
			step(0)
		})
	}
}

func TestEachEvictProtectsFocusedPressedTouchAndIgnoresUnrelatedBusy(t *testing.T) {
	t.Parallel()

	t.Run("focused_row_protected_then_evicted", func(t *testing.T) {
		t.Parallel()
		ids := make([]int, 200)
		for i := range ids {
			ids[i] = i
		}
		items := ggui.State(ids)
		offset := ggui.State(0.0)
		var evicted []int
		f := EachKeyed(items, func(id int) int { return id }, func(_ ggui.Build, id int, _ ggui.Source[int]) ggui.Widget {
			reactive.OnCleanup(func() { evicted = append(evicted, id) })
			h := &testRowHandler{}
			return ggui.FromFuncs(
				func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(100, 20)) },
				func(dst *ggui.Canvas, r ggui.Rect) {
					dst.HitPointer(r, h)
					dst.HitKey(r, h)
				},
			)
		}).setItemExtent(20).setRetain(2)

		p := ggui.NewProbe(Scroll(f).BindOffset(offset), ggui.Sz(100, 60)) // 3 visible rows
		defer p.Close()
		p.Frame() // visible: 0, 1, 2
		// Focus row 1 (y=30).
		p.Click(ggui.Pt(50, 30))
		p.Frame()
		if !ggui.GroupBusy(f.entries[1]) {
			t.Fatal("row 1 should be busy while focused")
		}

		// Scroll far away so rows 0, 1, 2 are all offscreen, then keep stepping.
		// Offscreen oldest->newest after jumping to row 10 (10,11,12): [0, 1(busy), 2]
		// Retain=2 non-busy -> 0 and 2 both kept, plus busy 1 -> 0 evicted!
		evicted = nil
		reactive.Set(offset, 200) // rows 10, 11, 12
		p.Frame()
		checkEachLRUInvariants(t, f)
		if len(evicted) != 0 || f.entries[1] == nil || len(f.entries) != 6 {
			t.Fatalf("after jump to 10: evicted=%v entries=%d row1=%v, want 0 evicted and 6 entries", evicted, len(f.entries), f.entries[1] != nil)
		}

		// Step by 1 row (rows 11, 12, 13): offscreen oldest->newest is [0, 1(busy), 2, 10]
		// Non-busy offscreen = [0, 2, 10] (3 > retain 2) -> evict 0!
		evicted = nil
		reactive.Set(offset, 220)
		p.Frame()
		checkEachLRUInvariants(t, f)
		if !slices.Equal(evicted, []int{0}) || f.entries[1] == nil {
			t.Fatalf("after step to 11: evicted=%v row1=%v, want [0] and row1 kept", evicted, f.entries[1] != nil)
		}

		// Step by 1 more row (rows 12, 13, 14): offscreen oldest->newest is [1(busy), 2, 10, 11]
		// Busy row 1 is now at lruTail! Must skip row 1 and evict row 2!
		evicted = nil
		reactive.Set(offset, 240)
		p.Frame()
		checkEachLRUInvariants(t, f)
		if !slices.Equal(evicted, []int{2}) || f.entries[1] == nil {
			t.Fatalf("after step to 12 (busy at tail): evicted=%v row1=%v, want [2] and row1 kept", evicted, f.entries[1] != nil)
		}

		// Move focus to visible row 12 (y=10); row 1 is no longer busy and sits at lruTail!
		// Next layout should evict row 1 immediately.
		evicted = nil
		p.Click(ggui.Pt(50, 10))
		reactive.Set(offset, 260) // rows 13, 14, 15 (offscreen: [1, 10, 11, 12(busy)])
		p.Frame()
		checkEachLRUInvariants(t, f)
		if !slices.Equal(evicted, []int{1}) || f.entries[1] != nil || f.entries[12] == nil {
			t.Fatalf("after moving focus to 12: evicted=%v row1=%v row12=%v, want [1] evicted and row12 kept",
				evicted, f.entries[1] != nil, f.entries[12] != nil)
		}
	})

	t.Run("pressed_dragged_row_and_simultaneous_focus", func(t *testing.T) {
		t.Parallel()
		ids := make([]int, 100)
		for i := range ids {
			ids[i] = i
		}
		items := ggui.State(ids)
		offset := ggui.State(0.0)
		var evicted []int
		f := EachKeyed(items, func(id int) int { return id }, func(_ ggui.Build, id int, _ ggui.Source[int]) ggui.Widget {
			reactive.OnCleanup(func() { evicted = append(evicted, id) })
			h := &testRowHandler{}
			return ggui.FromFuncs(
				func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(100, 20)) },
				func(dst *ggui.Canvas, r ggui.Rect) {
					dst.HitPointer(r, h)
					dst.HitKey(r, h)
				},
			)
		}).setItemExtent(20).setRetain(1)

		p := ggui.NewProbe(Scroll(f).BindOffset(offset), ggui.Sz(100, 60)) // 3 visible rows
		defer p.Close()
		p.Frame() // visible: 0, 1, 2
		// Focus row 0 via click, then press & hold (drag) on row 2 without releasing!
		// Now row 0 is focused AND row 2 is pressed (2 distinct busy groups).
		p.Click(ggui.Pt(50, 10)) // focus row 0
		p.Press(ggui.Pt(50, 50)) // press row 2 (also shifts focus to row 2 if keyable; test pointer-only row below too)
		p.Move(ggui.Pt(55, 50))
		p.Frame()
		if !ggui.GroupBusy(f.entries[2]) {
			t.Fatal("pressed row 2 should be busy")
		}

		// Jump far away while row 2 is pressed; Retain=1 non-busy + busy row 2 must survive.
		evicted = nil
		reactive.Set(offset, 400) // rows 20, 21, 22
		p.Frame()
		checkEachLRUInvariants(t, f)
		if f.entries[2] == nil {
			t.Fatal("pressed row 2 was evicted while still pressed")
		}
		// Offscreen were [0, 1, 2(busy)] -> retain 1 non-busy (row 1) -> evict [0].
		if !slices.Equal(evicted, []int{0}) {
			t.Fatalf("with pressed row 2: evicted=%v, want [0]", evicted)
		}

		// Release pointer; now row 2 still has focus, so move focus to row 20, then step to 21.
		p.Release(ggui.Pt(55, 50))
		p.Click(ggui.Pt(50, 10)) // focus row 20
		evicted = nil
		reactive.Set(offset, 420) // rows 21, 22, 23; offscreen: [1, 2, 20(busy)] -> evict [1]
		p.Frame()
		if !slices.Equal(evicted, []int{1}) {
			t.Fatalf("after release+refocus: evicted=%v, want [1]", evicted)
		}
		evicted = nil
		reactive.Set(offset, 440) // rows 22, 23, 24; offscreen: [2, 20(busy), 21] -> evict [2]
		p.Frame()
		if !slices.Equal(evicted, []int{2}) || f.entries[2] != nil {
			t.Fatalf("after stepping again: evicted=%v row2=%v, want [2] evicted", evicted, f.entries[2] != nil)
		}
	})

	t.Run("distinct_focused_and_pressed_rows_both_protected", func(t *testing.T) {
		t.Parallel()
		ids := make([]int, 100)
		for i := range ids {
			ids[i] = i
		}
		items := ggui.State(ids)
		offset := ggui.State(0.0)
		var evicted []int
		focusRow0 := false
		f := EachKeyed(items, func(id int) int { return id }, func(_ ggui.Build, id int, _ ggui.Source[int]) ggui.Widget {
			reactive.OnCleanup(func() { evicted = append(evicted, id) })
			h := &testRowHandler{}
			return ggui.FromFuncs(
				func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(100, 20)) },
				func(dst *ggui.Canvas, r ggui.Rect) {
					dst.HitPointer(r, h)
					dst.HitKey(r, h)
					if id == 0 && focusRow0 {
						dst.RequestFocus(h)
					}
				},
			)
		}).setItemExtent(20).setRetain(1)

		p := ggui.NewProbe(Scroll(f).BindOffset(offset), ggui.Sz(100, 80)) // 4 visible rows: 0,1,2,3
		defer p.Close()
		p.Frame()
		// Press & hold row 2, then request focus on row 0 so BOTH row 0 (focused)
		// and row 2 (pressed) are simultaneously busy!
		p.Press(ggui.Pt(50, 50)) // press row 2
		focusRow0 = true
		ggui.Invalidate(ggui.Env{})
		p.Frame()
		p.Move(ggui.Pt(52, 50)) // dispatch input so markBusyGroups records both focused(0) and pressed(2)
		focusRow0 = false
		if !ggui.GroupBusy(f.entries[0]) || !ggui.GroupBusy(f.entries[2]) {
			t.Fatalf("expected BOTH row 0 (focused=%v) and row 2 (pressed=%v) busy simultaneously",
				ggui.GroupBusy(f.entries[0]), ggui.GroupBusy(f.entries[2]))
		}

		// Jump to row 20 (20,21,22,23). Offscreen oldest->newest: [0(busy), 1, 2(busy), 3].
		// Retain=1 non-busy -> keeps row 3, plus busy rows 0 & 2 -> evicts ONLY [1]!
		evicted = nil
		reactive.Set(offset, 400)
		p.Frame()
		checkEachLRUInvariants(t, f)
		want := referenceEvict([]int{0, 1, 2, 3}, map[int]bool{0: true, 2: true}, 1)
		if !slices.Equal(evicted, want) || f.entries[0] == nil || f.entries[2] == nil || f.entries[3] == nil {
			t.Fatalf("simultaneous busy (0 & 2): evicted=%v want=%v, survivors 0=%v 2=%v 3=%v",
				evicted, want, f.entries[0] != nil, f.entries[2] != nil, f.entries[3] != nil)
		}
		p.Release(ggui.Pt(52, 50))
	})

	t.Run("touch_active_row_protected", func(t *testing.T) {
		t.Parallel()
		now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		defer ggui.SetClock(func() time.Time { return now })()

		ids := make([]int, 100)
		for i := range ids {
			ids[i] = i
		}
		items := ggui.State(ids)
		offset := ggui.State(0.0)
		var evicted []int
		f := EachKeyed(items, func(id int) int { return id }, func(_ ggui.Build, id int, _ ggui.Source[int]) ggui.Widget {
			reactive.OnCleanup(func() { evicted = append(evicted, id) })
			h := &testRowHandler{onScroll: true}
			return ggui.FromFuncs(
				func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(100, 20)) },
				func(dst *ggui.Canvas, r ggui.Rect) {
					dst.HitPointer(r, h)
				},
			)
		}).setItemExtent(20).setRetain(0)

		p := ggui.NewProbe(Scroll(f).BindOffset(offset), ggui.Sz(100, 60)) // 3 visible rows: 0,1,2
		defer p.Close()
		p.Frame()
		// Start a fast touch pan on row 1 (y=30) so touchMotion.target captures row 1 on release.
		p.TouchDown(ggui.Pt(50, 30))
		now = now.Add(16 * time.Millisecond)
		p.TouchMove(ggui.Pt(10, 30))
		now = now.Add(16 * time.Millisecond)
		p.TouchUp(ggui.Pt(5, 30))
		if !ggui.GroupBusy(f.entries[1]) {
			t.Fatal("row 1 should be busy via touchMotion.target after fling")
		}

		// Jump to row 20 with Retain=0: non-busy rows 0 and 2 must be evicted, busy touch row 1 kept!
		evicted = nil
		reactive.Set(offset, 400)
		p.Frame()
		checkEachLRUInvariants(t, f)
		if !slices.Equal(evicted, []int{0, 2}) || f.entries[1] == nil {
			t.Fatalf("touch-active row 1 with retain=0: evicted=%v row1=%v, want [0 2] and row1 kept", evicted, f.entries[1] != nil)
		}
	})

	t.Run("unrelated_busy_group_and_sibling_same_type_each", func(t *testing.T) {
		t.Parallel()
		ids := make([]int, 100)
		for i := range ids {
			ids[i] = i
		}
		itemsA := ggui.State(ids)
		itemsB := ggui.State(ids)
		offA := ggui.State(0.0)
		offB := ggui.State(0.0)
		var evictedA []int

		mkRow := func(ev *[]int) func(ggui.Build, int, ggui.Source[int]) ggui.Widget {
			return func(_ ggui.Build, id int, _ ggui.Source[int]) ggui.Widget {
				if ev != nil {
					reactive.OnCleanup(func() { *ev = append(*ev, id) })
				}
				h := &testRowHandler{}
				return ggui.FromFuncs(
					func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(100, 20)) },
					func(dst *ggui.Canvas, r ggui.Rect) {
						dst.HitPointer(r, h)
						dst.HitKey(r, h)
					},
				)
			}
		}

		// Two EachWidget[int, int] side by side with identical key spaces (0..99),
		// plus an unrelated focusable TextInput sibling.
		listA := EachKeyed(itemsA, func(id int) int { return id }, mkRow(&evictedA)).setItemExtent(20).setRetain(1)
		listB := EachKeyed(itemsB, func(id int) int { return id }, mkRow(nil)).setItemExtent(20).setRetain(1)
		otherInput := TextInput(ggui.State("search"))

		root := Column(
			Box(otherInput).Size(200, 20),
			Row(
				Box(Scroll(listA).BindOffset(offA)).Size(100, 60),
				Box(Scroll(listB).BindOffset(offB)).Size(100, 60),
			),
		)
		p := ggui.NewProbe(root, ggui.Sz(200, 80))
		defer p.Close()
		p.Frame()

		// Case 1: focus the unrelated TextInput sibling.
		p.Click(ggui.Pt(20, 10))
		p.Frame()
		evictedA = nil
		reactive.Set(offA, 200) // listA shows rows 10,11,12; offscreen [0,1,2] -> retain 1 -> evict [0,1]
		p.Frame()
		checkEachLRUInvariants(t, listA)
		if !slices.Equal(evictedA, []int{0, 1}) {
			t.Fatalf("unrelated TextInput busy: evictedA=%v, want [0 1]", evictedA)
		}

		// Case 2: focus row 0 in listB (same type *eachEntry[int,int] and same key 0!),
		// scroll listB so row 0 is offscreen in listB, and verify listA (which has
		// offscreen row 2, 10, 11, 12...) does NOT miscount listB's busy row!
		p.Click(ggui.Pt(150, 30)) // listB row 0 (y=20..40)
		p.Frame()
		if !ggui.GroupBusy(listB.entries[0]) {
			t.Fatal("listB row 0 should be busy")
		}
		reactive.Set(offB, 200) // listB row 0 is now offscreen and busy
		// Scroll listA back to 0..2 then jump to 20..22 so listA's OWN row 0 is offscreen!
		reactive.Set(offA, 0)
		p.Frame()
		evictedA = nil
		reactive.Set(offA, 400) // listA shows 20,21,22; offscreen oldest->newest includes listA's row 0!
		p.Frame()
		checkEachLRUInvariants(t, listA)
		if listA.entries[0] != nil {
			t.Fatal("listA row 0 was wrongly protected by listB's busy row 0")
		}
		if listB.entries[0] == nil {
			t.Fatal("listB row 0 was wrongly evicted while busy")
		}
	})

	t.Run("estimated_extent_evicts_exact_order", func(t *testing.T) {
		t.Parallel()
		ids := make([]int, 200)
		for i := range ids {
			ids[i] = i
		}
		items := ggui.State(ids)
		offset := ggui.State(0.0)
		var evicted []int
		f := EachKeyed(items, func(id int) int { return id }, func(_ ggui.Build, id int, _ ggui.Source[int]) ggui.Widget {
			reactive.OnCleanup(func() { evicted = append(evicted, id) })
			return EmptyBox().Size(100, 20)
		}).setEstimatedExtent(20).setRetain(4)

		p := ggui.NewProbe(Scroll(f).BindOffset(offset), ggui.Sz(100, 60))
		defer p.Close()
		p.Frame()
		for step := 1; step <= 40; step++ {
			reactive.Set(offset, float64(step*20))
			p.Frame()
			checkEachLRUInvariants(t, f)
			if off := len(f.entries) - f.seenCount; off > 4 {
				t.Fatalf("step %d: offscreen=%d > retain=4", step, off)
			}
		}
		if len(evicted) == 0 {
			t.Fatal("expected evictions during estimated-extent scroll")
		}
	})
}
