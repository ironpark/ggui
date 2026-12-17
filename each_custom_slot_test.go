package ggui_test

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)

// These tests cover #47: a Custom node a View builds as the content of an
// EachKeyed row is mounted under the row, not under the row's index, so
// rows that come, go or move keep their nodes, laid out, with their state.

const slotRowH = 20

type slotRow struct {
	Key string
	Ver int
}

func rowKey(r slotRow) string { return r.Key }

func rowsOf(keys ...string) []slotRow {
	out := make([]slotRow, len(keys))
	for i, k := range keys {
		out[i] = slotRow{Key: k}
	}
	return out
}

// rowLog records what the row nodes of one list did. Each row instance (a
// row's build running once) gets an id; its node's Mount.Keep state starts
// as that id, so a node painting another row's state, or a row whose state
// started twice, shows up.
type rowLog struct {
	t       testing.TB
	rows    int            // row instances built
	inits   map[int]int    // Keep inits per row instance
	alive   int            // node mounts not yet cleaned up
	mounts  map[string]int // node mounts per key
	layouts map[string]int // node layouts per key since reset
	painted map[string]ggui.Rect
	keep    map[string]int // the Keep state each key painted with
	rowOf   map[string]int // the row instance each key painted as
}

func newRowLog(t testing.TB) *rowLog {
	return &rowLog{
		t: t, inits: map[int]int{}, mounts: map[string]int{}, layouts: map[string]int{},
		painted: map[string]ggui.Rect{}, keep: map[string]int{}, rowOf: map[string]int{},
	}
}

func (l *rowLog) reset() {
	clear(l.layouts)
	clear(l.painted)
	clear(l.keep)
	clear(l.rowOf)
}

// rowNode is a custom node with one child, a fixed height, and state kept
// in its mount: the #47 node, which panics in Paint.Child unless laid out.
type rowNode struct {
	log   *rowLog
	key   string
	row   int
	child ggui.ChildSlot
	keep  *int
}

func (n *rowNode) Layout(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
	n.log.layouts[n.key]++
	lc.Measure(n.child, ggui.Loose(c.Max()))
	lc.Place(n.child, ggui.Point{})
	return c.Constrain(ggui.Sz(100, slotRowH))
}

func (n *rowNode) Paint(pc *ggui.Paint) {
	n.log.painted[n.key] = pc.Rect()
	n.log.keep[n.key] = *n.keep
	n.log.rowOf[n.key] = n.row
	if *n.keep != n.row {
		n.log.t.Errorf("row %q (instance %d) painted with the Keep state of instance %d", n.key, n.row, *n.keep)
	}
	pc.Child(n.child)
}

func (l *rowLog) node(key string, row int) ggui.Widget {
	return ggui.Custom(func(m *ggui.Mount) *rowNode {
		l.mounts[key]++
		l.alive++
		m.OnCleanup(func() { l.alive-- })
		keep := m.Keep(func() int {
			l.inits[row]++
			if l.inits[row] > 1 {
				l.t.Errorf("row %q (instance %d) lost its Keep state: started %d times", key, row, l.inits[row])
			}
			return row
		})
		return &rowNode{log: l, key: key, row: row, child: m.Slot(widget.Text(key)), keep: keep}
	})
}

// viewRow is the row of #47: a View whose content is the custom node.
func (l *rowLog) viewRow(_ ggui.Build, _ string, item ggui.Source[slotRow]) ggui.Widget {
	l.rows++
	row := l.rows
	return ggui.View(item, func(r slotRow) ggui.Widget { return l.node(r.Key, row) })
}

// checkOrder fails unless the keys painted are those of items, each at
// its index's place below where the first one is.
func (l *rowLog) checkOrder(items []slotRow, top float64) {
	l.t.Helper()
	for i, r := range items {
		rc, ok := l.painted[r.Key]
		if !ok {
			l.t.Fatalf("row %q at %d was not painted; painted %v", r.Key, i, l.painted)
		}
		if want := top + float64(i*slotRowH); rc.Origin.Y != want || rc.Size.H != slotRowH {
			l.t.Fatalf("row %q at %d painted at %+v, want y %v", r.Key, i, rc, want)
		}
	}
	if len(l.painted) != len(items) {
		l.t.Fatalf("painted %d rows, want %d: %v", len(l.painted), len(items), l.painted)
	}
}

// checkRegistry fails unless every live custom mount is a row's node, each
// in a row of its own, and nothing is kept for a row or node gone.
func (l *rowLog) checkRegistry(p *ggui.Probe) {
	l.t.Helper()
	mounts, parents, visits := ggui.CustomRegistryCounts(p)
	if mounts != l.alive || parents != l.alive || visits != l.alive {
		l.t.Fatalf("custom registry holds %d mounts, %d parents, %d visit records; want %d each, one per live node", mounts, parents, visits, l.alive)
	}
}

func TestEachCustomUnderViewSurvivesRowsShifting(t *testing.T) {
	// The exact tree and changes of #47, both of which panicked.
	for _, tc := range []struct {
		name     string
		from, to []string
	}{
		{"first row goes", []string{"a", "b", "c"}, []string{"b", "c"}},
		{"row comes first", []string{"b", "c"}, []string{"a", "b", "c"}},
		{"middle row goes", []string{"a", "b", "c", "d"}, []string{"a", "c", "d"}},
		{"rows swap", []string{"a", "b"}, []string{"b", "a"}},
		{"rows rotate", []string{"a", "b", "c", "d"}, []string{"d", "a", "b", "c"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l := newRowLog(t)
			items := ggui.State(rowsOf(tc.from...))
			p := ggui.NewProbe(widget.Scroll(widget.EachKeyed(items, rowKey, l.viewRow)), ggui.Sz(300, 200))
			defer p.Close()
			p.Frame()
			l.checkOrder(p.Read(items), 0)
			l.reset()
			p.Set(items, rowsOf(tc.to...))
			p.Frame()
			l.checkOrder(p.Read(items), 0)
			p.StrictDiagnostics(t)
			l.checkRegistry(p)
			p.Frame()
			l.checkOrder(p.Read(items), 0)
		})
	}
}

func TestEachCustomUnderViewMovedRowsStayCached(t *testing.T) {
	// A row that moves is laid out from its View's cache: its node is
	// neither laid out nor mounted again, and still paints in its new place.
	l := newRowLog(t)
	items := ggui.State(rowsOf("a", "b", "c", "d"))
	p := ggui.NewProbe(widget.Scroll(widget.EachKeyed(items, rowKey, l.viewRow)), ggui.Sz(300, 200))
	defer p.Close()
	p.Frame()
	mounted := len(l.mounts)
	for _, to := range [][]string{{"b", "c", "d"}, {"d", "c", "b"}, {"x", "d", "c", "b"}} {
		l.reset()
		p.Set(items, rowsOf(to...))
		p.Frame()
		l.checkOrder(p.Read(items), 0)
		for _, k := range to {
			if k == "x" {
				continue
			}
			if l.layouts[k] != 0 {
				t.Fatalf("%v: row %q moved and its node was laid out %d times; want its View's cache to hold", to, k, l.layouts[k])
			}
			if l.mounts[k] != 1 {
				t.Fatalf("%v: row %q mounted %d times", to, k, l.mounts[k])
			}
		}
	}
	if got := len(l.mounts); got != mounted+1 {
		t.Fatalf("%d keys mounted, want %d", got, mounted+1)
	}
	p.StrictDiagnostics(t)
	l.checkRegistry(p)
}

func TestEachCustomKeepsStateAcrossReorderAndRebuild(t *testing.T) {
	// The rows swap places as their Views build them again: each node
	// must keep its own row's Mount.Keep state, not the state of the row
	// that had its index.
	l := newRowLog(t)
	items := ggui.State([]slotRow{{"a", 0}, {"b", 0}, {"c", 0}})
	p := ggui.NewProbe(widget.Scroll(widget.EachKeyed(items, rowKey, l.viewRow)), ggui.Sz(300, 200))
	defer p.Close()
	p.Frame()
	want := maps(l.keep)
	steps := [][]slotRow{
		{{"b", 1}, {"a", 1}, {"c", 1}},
		{{"c", 2}, {"b", 2}, {"a", 2}},
		{{"a", 2}, {"c", 3}, {"b", 2}},
	}
	for _, s := range steps {
		l.reset()
		p.Set(items, s)
		p.Frame()
		l.checkOrder(s, 0)
		for k, v := range want {
			if l.keep[k] != v {
				t.Fatalf("after %v row %q painted Keep state %d, want its own %d", s, k, l.keep[k], v)
			}
		}
	}
	p.StrictDiagnostics(t)
	l.checkRegistry(p)
}

func maps(m map[string]int) map[string]int {
	out := make(map[string]int, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func TestEachCustomUnderViewRemovedRowsLeaveNoMounts(t *testing.T) {
	l := newRowLog(t)
	items := ggui.State(rowsOf("a", "b", "c", "d", "e"))
	p := ggui.NewProbe(widget.Scroll(widget.EachKeyed(items, rowKey, l.viewRow)), ggui.Sz(300, 200))
	defer p.Close()
	p.Frame()
	l.checkRegistry(p)
	for _, to := range [][]string{{"b", "d", "e"}, {"e"}, {"f", "e", "g"}, {}} {
		p.Set(items, rowsOf(to...))
		p.Frame()
		l.checkRegistry(p)
	}
	if mounts, parents, visits := ggui.CustomRegistryCounts(p); mounts+parents+visits != 0 || l.alive != 0 {
		t.Fatalf("an empty list left %d mounts, %d parents, %d visit records, %d nodes alive", mounts, parents, visits, l.alive)
	}
}

// virtualList is a list of n rows of slotRowH in a Scroll, virtualized as
// mode says, keeping retain rows off screen.
func virtualList(l *rowLog, items *ggui.StateValue[[]slotRow], mode string, retain int) ggui.Widget {
	v := widget.VirtualList(items, rowKey, l.viewRow).Retain(retain)
	switch mode {
	case "fixed":
		v.ItemExtent(slotRowH)
	case "estimated":
		v.EstimatedExtent(slotRowH)
	}
	return widget.Scroll(v)
}

func keysOf(from, to int) []string {
	var out []string
	for i := from; i < to; i++ {
		out = append(out, fmt.Sprintf("r%03d", i))
	}
	return out
}

func TestEachCustomUnderViewVirtualRowsShiftScrollAndEvict(t *testing.T) {
	for _, mode := range []string{"fixed", "estimated"} {
		t.Run(mode, func(t *testing.T) {
			l := newRowLog(t)
			items := ggui.State(rowsOf(keysOf(0, 100)...))
			p := ggui.NewProbe(virtualList(l, items, mode, 4), ggui.Sz(300, 200))
			defer p.Close()
			p.Frame()
			if l.painted["r000"].Origin.Y != 0 || l.painted["r005"].Origin.Y != 5*slotRowH {
				t.Fatalf("first rows painted at %v", l.painted)
			}
			// Scroll well down: the first rows go off screen and, beyond
			// Retain, are evicted.
			for range 6 {
				l.reset()
				p.ScrollPixels(ggui.Pt(150, 100), ggui.Pt(0, -120), ggui.Mods{}) // down
				p.Frame()
				l.checkRegistry(p)
			}
			if _, ok := l.painted["r000"]; ok {
				t.Fatalf("row r000 still painted after scrolling down: %v", l.painted)
			}
			if l.alive > 30 {
				t.Fatalf("%d nodes alive after scrolling; rows off screen were not evicted", l.alive)
			}
			// Rows go above the window and the rows in it move up; then
			// they shuffle.
			list := p.Read(items)
			l.reset()
			p.Set(items, slices.Concat(list[:10], list[15:]))
			p.Frame()
			p.Frame()
			l.checkRegistry(p)
			list = p.Read(items)
			shuffled := slices.Clone(list)
			r := rand.New(rand.NewPCG(47, 1))
			r.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
			l.reset()
			p.Set(items, shuffled)
			p.Frame()
			p.Frame()
			if len(l.painted) == 0 {
				t.Fatal("nothing painted after the shuffle")
			}
			l.checkRegistry(p)
			// Scroll back to the top: evicted rows mount again, laid out.
			for range 10 {
				p.ScrollPixels(ggui.Pt(150, 100), ggui.Pt(0, 200), ggui.Mods{}) // up
				p.Frame()
			}
			l.reset()
			p.Frame()
			p.Frame()
			if rc, ok := l.painted[shuffled[0].Key]; !ok || rc.Origin.Y != 0 {
				t.Fatalf("back at the top, first row %q painted at %+v (%v)", shuffled[0].Key, rc, ok)
			}
			p.StrictDiagnostics(t)
			l.checkRegistry(p)
			p.Set(items, nil)
			p.Frame()
			if mounts, parents, visits := ggui.CustomRegistryCounts(p); mounts+parents+visits != 0 || l.alive != 0 {
				t.Fatalf("an empty list left %d mounts, %d parents, %d visit records, %d nodes alive", mounts, parents, visits, l.alive)
			}
		})
	}
}

func TestEachCustomUnderViewLeavesThroughTransition(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	defer ggui.SetClock(func() time.Time { return now })()
	l := newRowLog(t)
	items := ggui.State(rowsOf("a", "b", "c"))
	list := widget.EachKeyed(items, rowKey, l.viewRow).Transition(func(w ggui.Widget) *widget.TransitionWidget {
		return widget.Transition(w).Slide(-20, 0).Easing(ggui.EaseLinear).Duration(100 * time.Millisecond)
	})
	p := ggui.NewProbe(widget.Scroll(list), ggui.Sz(300, 200))
	defer p.Close()
	p.Frame()
	now = now.Add(time.Second)
	p.Frame()
	l.checkOrder(p.Read(items), 0)

	l.reset()
	p.Set(items, rowsOf("b", "c"))
	p.Frame()
	if _, ok := l.painted["a"]; !ok {
		t.Fatal("the removed row vanished at once instead of leaving")
	}
	if l.painted["b"].Origin.Y != slotRowH {
		t.Fatalf("row b at %+v while a leaves, want still below it", l.painted["b"])
	}
	now = now.Add(50 * time.Millisecond)
	l.reset()
	p.Frame()
	if rc := l.painted["a"]; rc.Origin.X != -10 {
		t.Fatalf("leaving row at %+v halfway, want slid 10 out", rc)
	}
	l.checkRegistry(p)
	// The row comes back before it has gone: it keeps its node and state.
	l.reset()
	p.Set(items, rowsOf("a", "b", "c"))
	p.Frame()
	if l.mounts["a"] != 1 {
		t.Fatalf("row a mounted %d times; a row coming back should keep its node", l.mounts["a"])
	}
	now = now.Add(time.Second)
	p.Frame()
	l.reset()
	p.Set(items, rowsOf("c", "b"))
	p.Frame()
	now = now.Add(time.Second)
	l.reset()
	p.Frame()
	p.Frame()
	l.checkOrder(p.Read(items), 0)
	p.StrictDiagnostics(t)
	l.checkRegistry(p)
	if l.alive != 2 {
		t.Fatalf("%d nodes alive once row a has left, want 2", l.alive)
	}
}

func TestEachCustomUnderViewRandomEdits(t *testing.T) {
	// Random inserts, removals, shuffles, edits and scrolls over every
	// way a list lays its rows out, a frame or two after each.
	modes := []string{"every", "transition", "fixed", "estimated"}
	for _, mode := range modes {
		for seed := range uint64(8) {
			t.Run(fmt.Sprintf("%s/%d", mode, seed), func(t *testing.T) {
				randomEdits(t, mode, seed, 60)
			})
		}
	}
}

func randomEdits(t *testing.T, mode string, seed uint64, steps int) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	defer ggui.SetClock(func() time.Time { return now })()
	r := rand.New(rand.NewPCG(seed, 47))
	l := newRowLog(t)
	next := 0
	fresh := func() slotRow {
		next++
		return slotRow{Key: fmt.Sprintf("k%d", next)}
	}
	start := make([]slotRow, 4+r.IntN(20))
	for i := range start {
		start[i] = fresh()
	}
	items := ggui.State(start)
	var root ggui.Widget
	switch mode {
	case "every":
		root = widget.Scroll(widget.EachKeyed(items, rowKey, l.viewRow))
	case "transition":
		root = widget.Scroll(widget.EachKeyed(items, rowKey, l.viewRow).Transition(func(w ggui.Widget) *widget.TransitionWidget {
			return widget.Transition(w).Fade().Duration(50 * time.Millisecond)
		}))
	default:
		root = virtualList(l, items, mode, r.IntN(6))
	}
	p := ggui.NewProbe(root, ggui.Sz(300, 200))
	defer p.Close()
	p.Frame()
	for step := range steps {
		list := slices.Clone(p.Read(items))
		op := r.IntN(7)
		switch op {
		case 0: // insert some
			for range 1 + r.IntN(3) {
				list = slices.Insert(list, r.IntN(len(list)+1), fresh())
			}
		case 1: // remove some
			for range 1 + r.IntN(3) {
				if len(list) > 0 {
					i := r.IntN(len(list))
					list = slices.Delete(list, i, i+1)
				}
			}
		case 2: // shuffle
			r.Shuffle(len(list), func(i, j int) { list[i], list[j] = list[j], list[i] })
		case 3: // swap two
			if len(list) > 1 {
				i, j := r.IntN(len(list)), r.IntN(len(list))
				list[i], list[j] = list[j], list[i]
			}
		case 4: // edit some, which builds their nodes again
			for range 1 + r.IntN(3) {
				if len(list) > 0 {
					list[r.IntN(len(list))].Ver++
				}
			}
		case 5: // scroll
			p.ScrollPixels(ggui.Pt(150, 100), ggui.Pt(0, float64(r.IntN(400)-200)), ggui.Mods{})
		case 6: // let time pass, as rows leave
			now = now.Add(time.Duration(r.IntN(80)) * time.Millisecond)
		}
		if op <= 4 {
			p.Set(items, list)
		}
		func() {
			defer func() {
				if e := recover(); e != nil {
					t.Fatalf("step %d (op %d): panic: %v", step, op, e)
				}
			}()
			p.Frame()
			if r.IntN(2) == 0 {
				p.Frame()
			}
		}()
		p.StrictDiagnostics(t)
		if t.Failed() {
			t.Fatalf("step %d (op %d) failed", step, op)
		}
		l.checkRegistry(p)
	}
	// Once every row has left and the list is empty, nothing remains.
	p.Set(items, nil)
	for range 4 {
		now = now.Add(time.Second)
		p.Frame()
	}
	if mounts, parents, visits := ggui.CustomRegistryCounts(p); mounts+parents+visits != 0 || l.alive != 0 {
		t.Fatalf("an empty list left %d mounts, %d parents, %d visit records, %d nodes alive", mounts, parents, visits, l.alive)
	}
}

func TestCustomPaintedUnlaidIsLaidOutAndReported(t *testing.T) {
	// A container that paints a Custom node its layout never reached is
	// buggy; the node is laid out at the rect it paints in and the bug is
	// reported, rather than the node's Paint.Child panicking.
	l := newRowLog(t)
	node := l.node("x", 0)
	host := ggui.FromFuncs(
		func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(100, 50)) },
		func(dst *ggui.Canvas, r ggui.Rect) { dst.Paint(node, ggui.Rct(r.Origin, ggui.Sz(80, slotRowH))) },
	)
	p := ggui.NewProbe(host, ggui.Sz(300, 200))
	defer p.Close()
	p.Frame()
	if l.layouts["x"] != 1 {
		t.Fatalf("node laid out %d times before its paint, want 1", l.layouts["x"])
	}
	if rc := l.painted["x"]; rc.Size != ggui.Sz(80, slotRowH) {
		t.Fatalf("node painted at %+v", rc)
	}
	var kinds []string
	for _, d := range p.Diagnostics() {
		kinds = append(kinds, d.Kind)
	}
	if !slices.Contains(kinds, "custom-paint-unlaid") {
		t.Fatalf("diagnostics %v, want custom-paint-unlaid", kinds)
	}
}
