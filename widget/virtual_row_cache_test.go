package widget

import (
	"fmt"
	"maps"
	"slices"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
)

// upTo are the numbers below n, the items of a list.
func upTo(n int) *ggui.StateValue[[]int] {
	ids := make([]int, n)
	for i := range ids {
		ids[i] = i
	}
	return ggui.State(ids)
}

// cachedRow is a row behind a cache of its own, as a Component is, whose
// layout is layout's.
func cachedRow(layout func(c ggui.Constraints, env ggui.Env) ggui.Size, paint func(*ggui.Canvas, ggui.Rect)) ggui.Widget {
	if paint == nil {
		paint = func(*ggui.Canvas, ggui.Rect) {}
	}
	return ggui.Component(func(ggui.Build) ggui.Widget { return ggui.FromFuncs(layout, paint) })
}

// eachVirtual runs fn for a list of rows of a fixed extent and one of an
// estimated one.
func eachVirtual(t *testing.T, fn func(t *testing.T, extent func(*VirtualListWidget[int, int]) *VirtualListWidget[int, int])) {
	for name, extent := range map[string]func(*VirtualListWidget[int, int]) *VirtualListWidget[int, int]{
		"fixed":     func(l *VirtualListWidget[int, int]) *VirtualListWidget[int, int] { return l.ItemExtent(20) },
		"estimated": func(l *VirtualListWidget[int, int]) *VirtualListWidget[int, int] { return l.EstimatedExtent(20) },
	} {
		t.Run(name, func(t *testing.T) { fn(t, extent) })
	}
}

func identity(i int) int { return i }

// A list reads where the window is to choose its rows. That is no reading
// of the rows': a step of the Scroll lays out those that come into view and
// leaves the others as they were.
func TestAVirtualListsScrollLeavesTheRowsInViewLaidOut(t *testing.T) {
	eachVirtual(t, func(t *testing.T, extent func(*VirtualListWidget[int, int]) *VirtualListWidget[int, int]) {
		laid := map[int]int{}
		offset := ggui.State(0.)
		list := extent(VirtualList(upTo(500), identity, func(_ ggui.Build, id int, _ ggui.Source[int]) ggui.Widget {
			return cachedRow(func(c ggui.Constraints, _ ggui.Env) ggui.Size {
				laid[id]++
				return c.Constrain(ggui.Sz(80, 20))
			}, nil)
		}))
		p := ggui.NewProbe(Scroll(list).BindOffset(offset), ggui.Sz(100, 200))
		defer p.Close()
		p.Frame()
		for at := 1.; at < 100; at += 7 {
			reactive.Set(offset, at)
			p.Frame()
		}
		if len(laid) < 14 {
			t.Fatalf("rows %v laid out, want those that came into view too", slices.Sorted(maps.Keys(laid)))
		}
		for id, n := range laid {
			if n != 1 {
				t.Errorf("row %d was laid out %d times as the window moved, want once", id, n)
			}
		}
	})
}

// A row that reads where the window is, as it is laid out or from the Env
// it keeps as it paints, reads where it is now, however deep it does.
func TestAVirtualRowThatReadsTheViewportFollowsIt(t *testing.T) {
	eachVirtual(t, func(t *testing.T, extent func(*VirtualListWidget[int, int]) *VirtualListWidget[int, int]) {
		laid, painted := map[int]float64{}, map[int]float64{}
		offset := ggui.State(0.)
		list := extent(VirtualList(upTo(500), identity, func(_ ggui.Build, id int, _ ggui.Source[int]) ggui.Widget {
			var kept ggui.Env
			return cachedRow(func(c ggui.Constraints, env ggui.Env) ggui.Size {
				kept = env
				if id%2 == 0 {
					vp, _ := ScrollViewportOf(env)
					along, _ := viewportAlong(env, false)
					if vp != along {
						t.Errorf("row %d reads %v and %v along the list", id, vp, along)
					}
					laid[id] = vp.Offset
				}
				return c.Constrain(ggui.Sz(80, 20))
			}, func(*ggui.Canvas, ggui.Rect) {
				vp, _ := viewportAlong(kept, false)
				painted[id] = vp.Offset
			})
		}))
		p := ggui.NewProbe(Scroll(ggui.Component(func(ggui.Build) ggui.Widget { return Column(list) })).BindOffset(offset), ggui.Sz(100, 200))
		defer p.Close()
		p.Frame()
		for _, at := range []float64{3, 10, 45, 400, 398, 0} {
			reactive.Set(offset, at)
			clear(painted)
			p.Frame()
			if len(painted) < 10 {
				t.Fatalf("at %v, %d rows painted", at, len(painted))
			}
			for id, got := range painted {
				if got != at || id%2 == 0 && laid[id] != at {
					t.Fatalf("at %v, row %d was laid out at %v and painted at %v", at, id, laid[id], got)
				}
			}
		}
	})
}

// A row that never read where the window is holds its layout, and with it
// the Env it kept: asked as the row paints or is clicked, that still answers
// with where the window is, in a list inside a row of another too.
func TestTheEnvAVirtualRowKeptFollowsTheWindow(t *testing.T) {
	eachVirtual(t, func(t *testing.T, extent func(*VirtualListWidget[int, int]) *VirtualListWidget[int, int]) {
		for _, nested := range []bool{false, true} {
			laid, reads := 0, false
			kept, painted := map[int]ggui.Env{}, map[int]float64{}
			list := extent(VirtualList(upTo(100), identity, func(_ ggui.Build, id int, _ ggui.Source[int]) ggui.Widget {
				row := func() ggui.Widget {
					return cachedRow(func(c ggui.Constraints, env ggui.Env) ggui.Size {
						laid++
						kept[id] = env
						return c.Constrain(ggui.Sz(80, 20))
					}, func(*ggui.Canvas, ggui.Rect) {
						if reads {
							vp, _ := ScrollViewportOf(kept[id])
							painted[id] = vp.Offset
						}
					})
				}
				if !nested {
					return row()
				}
				return ggui.Component(func(ggui.Build) ggui.Widget {
					return VirtualList(upTo(1), identity, func(ggui.Build, int, ggui.Source[int]) ggui.Widget { return row() }).ItemExtent(80).Horizontal()
				})
			}))
			offset := ggui.State(0.)
			p := ggui.NewProbe(Scroll(list).BindOffset(offset), ggui.Sz(100, 200))
			defer p.Close()
			p.ExpectDiagnostics("virtual-list-unbounded") // the lists across are in no Scroll across
			to := func(at float64) {
				reactive.Set(offset, at)
				p.Frame()
				p.Frame()
			}
			p.Frame()
			to(3)
			laid = 0
			to(6)
			if laid != 0 {
				t.Errorf("nested %v: %d rows were laid out again as the window moved, want none", nested, laid)
			}
			if vp, _ := ScrollViewportOf(kept[5]); vp.Offset != 6 {
				t.Errorf("nested %v: a row clicked reads the window at %v, want 6", nested, vp.Offset)
			}
			// A write past the end is laid out for, then brought back.
			reads = true
			to(1790)
			clear(painted)
			to(1830)
			if len(painted) == 0 || reactive.Peek(offset) != 1800 {
				t.Fatalf("nested %v: at %v, painted %v", nested, reactive.Peek(offset), painted)
			}
			for id, got := range painted {
				if got != 1800 {
					t.Errorf("nested %v: row %d paints with the window at %v, want 1800", nested, id, got)
				}
			}
		}
	})
}

// A list down a page inside a row of a list across it is windowed by the
// page: its reading reaches the caches between the page and the list
// across, which has not read where the page is.
func TestAListInsideAListAcrossFollowsThePage(t *testing.T) {
	painted := map[string]bool{}
	offset := ggui.State(0.)
	component := func(w ggui.Widget) ggui.Widget {
		return ggui.Component(func(ggui.Build) ggui.Widget { return w })
	}
	columns := VirtualList(upTo(3), identity, func(_ ggui.Build, col int, _ ggui.Source[int]) ggui.Widget {
		return component(VirtualList(upTo(200), identity, func(_ ggui.Build, row int, _ ggui.Source[int]) ggui.Widget {
			return cachedRow(func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(50, 20)) }, func(_ *ggui.Canvas, r ggui.Rect) {
				if r.Origin.Y > -20 && r.Origin.Y < 200 {
					painted[fmt.Sprint(col, "/", r.Origin.Y, "/", row)] = true
				}
			})
		}).ItemExtent(20))
	}).ItemExtent(50).Horizontal()
	p := ggui.NewProbe(Scroll(component(Scroll(component(columns)).Horizontal())).BindOffset(offset), ggui.Sz(150, 200))
	defer p.Close()
	p.Frame()
	for _, at := range []float64{40, 1000, 3000} {
		clear(painted)
		reactive.Set(offset, at)
		p.Frame()
		p.Frame()
		for col := range 3 {
			for i := range 10 {
				if k := fmt.Sprint(col, "/", float64(20*i), "/", int(at)/20+i); !painted[k] {
					t.Fatalf("with the page at %v, row %s is not in view: %v", at, k, slices.Sorted(maps.Keys(painted)))
				}
			}
		}
	}
}

// Laid out again with the window where it was, as an item changes, a list
// gives its rows the Env they had: those that read the window hold too.
func TestAVirtualListLaidOutAgainLeavesRowsThatReadTheViewport(t *testing.T) {
	eachVirtual(t, func(t *testing.T, extent func(*VirtualListWidget[int, int]) *VirtualListWidget[int, int]) {
		laid := 0
		items := upTo(500)
		list := extent(VirtualList(items, identity, func(_ ggui.Build, id int, _ ggui.Source[int]) ggui.Widget {
			return cachedRow(func(c ggui.Constraints, env ggui.Env) ggui.Size {
				viewportAlong(env, false)
				laid++
				return c.Constrain(ggui.Sz(80, 20))
			}, nil)
		}))
		p := ggui.NewProbe(Scroll(list), ggui.Sz(100, 200))
		defer p.Close()
		p.Frame()
		p.Frame()
		laid = 0
		reactive.Set(items, append(slices.Clone(reactive.Get(items)), 500))
		p.Frame()
		if laid != 0 {
			t.Fatalf("%d rows were laid out as one was added out of view, want none", laid)
		}
	})
}

// A header pinned from out of view is laid out as the rows are, and stays
// at the window's start as it moves, as a Sticky inside a row does.
func TestPinnedHeadersFollowAsRowsHoldTheirLayout(t *testing.T) {
	at := map[int]ggui.Rect{}
	stuck := map[int]float64{}
	laid := 0
	offset := ggui.State(0.)
	box := func(id int, h float64) ggui.Widget {
		return cachedRow(func(c ggui.Constraints, _ ggui.Env) ggui.Size {
			laid++
			return c.Constrain(ggui.Sz(80, h))
		}, func(_ *ggui.Canvas, r ggui.Rect) { at[id] = r })
	}
	headers := EachKeyed(upTo(300), identity, func(_ ggui.Build, id int, _ ggui.Source[int]) ggui.Widget {
		return box(id, 20)
	}).setItemExtent(20).StickyHeaders(func(id int) bool { return id%30 == 0 })
	p := ggui.NewProbe(Scroll(headers).BindOffset(offset), ggui.Sz(100, 200))
	defer p.Close()
	p.Frame()
	for _, y := range []float64{100, 103, 250, 595, 1000} {
		reactive.Set(offset, y)
		p.Frame()
		h := int(y) / 600 * 30
		want := min(0, float64(h+30)*20-20-y)
		if got := at[h].Origin.Y; got != want {
			t.Fatalf("at %v the header of rows %d on is at %v, want %v", y, h, got, want)
		}
	}
	reactive.Set(offset, 1001.)
	p.Frame()
	laid = 0
	reactive.Set(offset, 1002.)
	p.Frame()
	if laid != 0 {
		t.Fatalf("%d rows laid out as the window moved a pixel, want none", laid)
	}

	sections := VirtualList(upTo(50), identity, func(_ ggui.Build, id int, _ ggui.Source[int]) ggui.Widget {
		head := ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(80, 20)) }, func(_ *ggui.Canvas, r ggui.Rect) { stuck[id] = r.Origin.Y })
		return ggui.Component(func(ggui.Build) ggui.Widget { return Sticky(head, box(1000+id, 130)) })
	}).ItemExtent(150)
	down := ggui.State(0.)
	q := ggui.NewProbe(Scroll(sections).BindOffset(down), ggui.Sz(100, 200))
	defer q.Close()
	q.Frame()
	for _, y := range []float64{10, 90, 140, 150, 420} {
		reactive.Set(down, y)
		q.Frame()
		id := int(y) / 150
		if got, want := stuck[id], min(0, float64(id+1)*150-20-y); got != want {
			t.Fatalf("at %v section %d's header is at %v, want %v", y, id, got, want)
		}
	}
}
