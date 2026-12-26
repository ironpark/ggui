package ggui

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/ironpark/ggui/internal/a11y"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
)

// described paints w at size through a Probe and returns the published tree.
func described(t *testing.T, w Widget, size Size) *SemTree {
	t.Helper()
	p := NewProbe(w, size)
	t.Cleanup(p.Close)
	return p.Semantics()
}

func TestSemanticsNestingComesFromTheBuilder(t *testing.T) {
	t.Parallel()
	// A column registers nothing, so paint depth would fold the leaf under
	// the group beside it; the explicit scope is what says otherwise.
	inner := FromFuncs(
		func(c Constraints, _ Env) Size { return c.Constrain(Sz(50, 20)) },
		func(dst *Canvas, r Rect) {
			dst.Leaf(r, SemanticsNode{Role: RoleButton, Name: "one"})
			dst.Node(r, SemanticsNode{Role: RoleGroup, Name: "box"}, func(dst *Canvas) {
				dst.Leaf(r, SemanticsNode{Role: RoleButton, Name: "two"})
			})
			dst.Leaf(r, SemanticsNode{Role: RoleButton, Name: "three"})
		})
	got := described(t, column(inner), Sz(100, 100)).String()
	want := `button "one"
group "box"
  button "two"
button "three"
`
	if got != want {
		t.Fatalf("tree =\n%s\nwant\n%s", got, want)
	}
}

func TestSemanticsKeepsClippedNodesWithTheirBounds(t *testing.T) {
	t.Parallel()
	// A node scrolled out of view is present, flagged, and still says where
	// it is, so an assistive technology can ask to be taken there.
	tall := FromFuncs(
		func(c Constraints, _ Env) Size { return Sz(c.MaxW, 400) },
		func(dst *Canvas, r Rect) {
			dst.Leaf(Rct(r.Origin, Sz(r.Size.W, 20)), SemanticsNode{Role: RoleButton, Name: "top"})
			dst.Leaf(Rct(Pt(r.Origin.X, r.Origin.Y+300), Sz(r.Size.W, 20)), SemanticsNode{Role: RoleButton, Name: "far"})
		})
	tree := described(t, &scroller{child: tall}, Sz(100, 50))
	far, ok := tree.Find(RoleButton, "far")
	if !ok {
		t.Fatal("the clipped node was dropped instead of flagged")
	}
	if !far.Offscreen {
		t.Error("far.Offscreen = false, want true")
	}
	if far.Full.Origin.Y != 300 || far.Full.Size.H != 20 {
		t.Errorf("far.Full = %v, want the bounds it painted at", far.Full)
	}
	if top, _ := tree.Find(RoleButton, "top"); top.Offscreen {
		t.Error("the visible node was flagged offscreen")
	}
}

// twice describes itself from two places, as ui.TextField does around the
// editor inside it.
type twice struct {
	widgetseal.Impl
	Interactive
}

func (t *twice) Layout(c Constraints, _ Env) Size { return c.Constrain(Sz(40, 20)) }
func (t *twice) Paint(dst *Canvas, r Rect) {
	t.Hit(dst, r, t, CursorShapeText)
	dst.Describe(Rct(r.Origin, Sz(20, 10)), t)
}
func (t *twice) HandlePointer(PointerEvent) bool { return true }
func (t *twice) HandleKey(KeyEvent)              {}

func TestSemanticsDescribesOneHandlerOnce(t *testing.T) {
	t.Parallel()
	w := &twice{}
	w.Role = RoleTextField
	w.SetName("Name")
	tree := described(t, w, Sz(100, 100))
	n := 0
	for range tree.Nodes(RoleTextField) {
		n++
	}
	if n != 1 {
		t.Fatalf("%d textfield nodes, want 1:\n%s", n, tree)
	}
	if got := tree.At(0).Rect.Size; got == (Size{W: 20, H: 10}) {
		t.Error("kept the inner node; the first description of a handler wins")
	}
}

func TestSemanticsSnapshotIsFrozen(t *testing.T) {
	t.Parallel()
	label := State("a")
	p := ProbeBuilder(func() Widget { return View(label, func(s string) Widget { return labelled(s) }) }, Sz(100, 100))
	defer p.Close()
	first := p.Semantics()
	before := first.String()
	reactive.Set(label, "b")
	second := p.Semantics()
	if first == second {
		t.Fatal("the same tree was published twice")
	}
	if first.String() != before {
		t.Errorf("the published tree changed under its reader:\n%s", first)
	}
	if !strings.Contains(second.String(), `"b"`) {
		t.Errorf("the new tree missed the new text:\n%s", second)
	}
}

func TestSemanticsMirrorsFocus(t *testing.T) {
	t.Parallel()
	one, two := onKey(sized(40, 20), nil), onKey(sized(40, 20), nil)
	p := NewProbe(column(one, two), Sz(100, 100))
	defer p.Close()
	p.Click(Pt(20, 10))
	if _, ok := p.Semantics().Focused(); ok {
		t.Error("a bare Focus describes nothing, so nothing can be focused in the tree")
	}
	// A described control is found by its handler, whatever it moved to.
	w := &twice{}
	w.Role = RoleTextField
	w.SetName("Name")
	q := NewProbe(w, Sz(100, 100))
	defer q.Close()
	q.Click(Pt(10, 5))
	n, ok := q.Semantics().Focused()
	if !ok || n.Name != "Name" {
		t.Fatalf("focused node = %v, %v; want the text field", n, ok)
	}
}

type uncomparableFocus []int

func (uncomparableFocus) HandleKey(KeyEvent) {}

func TestFocusedNodePrefersHandlerAndFallsBackAfterRebuild(t *testing.T) {
	t.Parallel()
	c := Canvas{}
	r := Rct(Pt(0, 0), Sz(100, 20))
	first, exact, rebuilt := &twice{}, &twice{}, &twice{}
	for _, w := range []*twice{first, exact, rebuilt} {
		w.Role = RoleTextField
		w.SetKey("shared")
	}
	c.Describe(r, first)
	c.Describe(r, exact)
	for _, test := range []struct {
		name string
		hit  hitRegion
		want int
	}{
		{"exact before identity", hitRegion{key: exact, id: "shared", rect: r}, 1},
		{"rebuilt identity", hitRegion{key: rebuilt, id: "shared", rect: Rct(Pt(0, 50), r.Size)}, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := focusedNode(&c, &test.hit); got != test.want {
				t.Fatalf("focused node = %d, want %d", got, test.want)
			}
		})
	}
	// No handler index entry exists for a noncomparable handler; the
	// unkeyed geometry fallback must still work without a map-key panic.
	c.resetSemantics()
	h := uncomparableFocus{1}
	c.addSem(r, SemanticsNode{Role: RoleTextField}, h)
	if got := focusedNode(&c, &hitRegion{key: h, rect: r}); got != 0 {
		t.Fatalf("uncomparable handler fallback = %d, want 0", got)
	}
	if got := focusedNode(&c, &hitRegion{key: &twice{}, rect: r}); got != 0 {
		t.Fatalf("rebuilt unkeyed handler fallback = %d, want 0", got)
	}
}

func TestFocusedNodeUncomparableIDAndContainerRectFallback(t *testing.T) {
	t.Parallel()
	type ifaceWrap struct{ v any }
	r := Rct(Pt(0, 0), Sz(100, 20))

	t.Run("uncomparable SetKey IDs never panic", func(t *testing.T) {
		c := Canvas{}
		w1, w2 := &twice{}, &twice{}
		w1.Role, w2.Role = RoleButton, RoleButton
		w1.SetKey([]int{1, 2})
		w2.SetKey(ifaceWrap{v: []int{3}})
		c.Describe(r, w1)
		c.Describe(r, w2)

		// Uncomparable IDs must not panic in focusedNode even when handler misses semIndex.
		if got := focusedNode(&c, &hitRegion{key: &twice{}, id: []int{1, 2}, rect: r}); got != -1 {
			t.Fatalf("slice id fallback = %d, want -1", got)
		}
		if got := focusedNode(&c, &hitRegion{key: &twice{}, id: ifaceWrap{v: []int{3}}, rect: r}); got != -1 {
			t.Fatalf("wrapped slice id fallback = %d, want -1", got)
		}
		// Exact handler lookup via semIndex still succeeds for both pointer handlers.
		if got := focusedNode(&c, &hitRegion{key: w1, id: []int{1, 2}, rect: r}); got != 0 {
			t.Fatalf("exact pointer handler with slice id = %d, want 0", got)
		}
		if got := focusedNode(&c, &hitRegion{key: w2, id: ifaceWrap{v: []int{3}}, rect: r}); got != 1 {
			t.Fatalf("exact pointer handler with wrapped slice id = %d, want 1", got)
		}
	})

	t.Run("rect fallback prefers innermost control over enclosing container", func(t *testing.T) {
		c := Canvas{}
		btn := &twice{}
		btn.Role = RoleButton
		c.Node(r, SemanticsNode{Role: RoleListItem, Name: "row"}, func(dst *Canvas) {
			dst.Node(r, SemanticsNode{Role: RoleGroup, Name: "inner"}, func(dst *Canvas) {
				dst.Describe(r, btn)
			})
		})
		// Rebuilt unkeyed handler at the same rect must resolve to btn (index 2),
		// not the enclosing RoleListItem (index 0).
		if got := focusedNode(&c, &hitRegion{key: &twice{}, rect: r}); got != 2 {
			t.Fatalf("rect fallback = %d, want 2 (innermost button)", got)
		}

		// Conversely, a control wrapping a plain text leaf at identical bounds
		// must resolve to the control (index 0), not the text leaf (index 1).
		c.resetSemantics()
		field := &twice{}
		field.Role = RoleTextField
		c.DescribeNode(r, field, func(dst *Canvas) {
			dst.Leaf(r, SemanticsNode{Role: RoleText, Name: "label"})
		})
		if got := focusedNode(&c, &hitRegion{key: &twice{}, rect: r}); got != 0 {
			t.Fatalf("control wrapping text fallback = %d, want 0 (textfield)", got)
		}
	})
}

func TestSemanticsStagingReusePreservesOldTree(t *testing.T) {
	t.Parallel()
	rows := State([]string{"one", "two", "three"})
	// A list that describes itself and each row, as Each does.
	list := func(items []string) Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Constrain(Sz(100, 20*float64(len(items)))) }, func(dst *Canvas, r Rect) {
			dst.Node(r, SemanticsNode{Role: RoleList, Max: float64(len(items))}, func(dst *Canvas) {
				for i, s := range items {
					dst.Leaf(Rct(r.Origin.Add(Pt(0, 20*float64(i))), Sz(100, 20)), SemanticsNode{Role: RoleText, Name: s})
				}
			})
		})
	}
	p := ProbeBuilder(func() Widget { return View(rows, list) }, Sz(100, 200))
	defer p.Close()
	old := p.Semantics()
	before := old.String()
	reactive.Set(rows, []string{"new"})
	current := p.Semantics()
	if old.String() != before || old.At(0).Max != 3 {
		t.Fatal("reusing staging nodes changed an already published tree")
	}
	if current.At(0).Max != 1 || !strings.Contains(current.String(), `"new"`) {
		t.Fatalf("new snapshot has stale nodes: %s", current)
	}
	// Shrinking must release references in unused staging slots as well.
	for _, n := range p.canvas.fs().sem[len(p.canvas.fs().sem):cap(p.canvas.fs().sem)] {
		if n.handler != nil || n.node.Name != "" || n.node.Runs != nil {
			t.Fatal("unused staging slot retains a previous frame's data")
		}
	}
}

func TestSemTreeReusesEqualValuesAndFreezesDescriptions(t *testing.T) {
	var b a11y.Builder
	runs := []TextRun{{Start: 0, End: 2, Rect: Rct(Pt(1, 2), Sz(20, 10)), Stops: []TextStop{{Byte: 0, X: 0}, {Byte: 2, X: 20}}}}
	n := SemanticsNode{Role: RoleTextField, Name: "editor", Expanded: Expandable(false), Runs: runs}
	c := &Canvas{}
	c.Leaf(Rct(Pt(0, 0), Sz(100, 20)), n)
	first := buildSemTree(c, nil, nil, new(a11y.Builder))
	// Equal contents in fresh buffers must compare by value.
	c.fs().sem[0].node = freezeNode(n)
	if next := buildSemTree(c, nil, first, new(a11y.Builder)); next != first {
		t.Fatal("equal description allocated a new snapshot")
	}
	// A custom widget may reuse the buffers supplied in the previous frame.
	n.Expanded = Expandable(true)
	runs[0].End = 3
	runs[0].Stops[1].X = 30
	c.fs().sem[0].node = n
	second := buildSemTree(c, nil, first, new(a11y.Builder))
	if second == first || !second.At(0).Expanded.Open() || second.At(0).Runs[0].Stops[1].X != 30 {
		t.Fatal("new frame lost changed description values")
	}
	if first.At(0).Expanded.Open() || first.At(0).Runs[0].End != 2 || first.At(0).Runs[0].Stops[1].X != 20 {
		t.Fatal("widget buffer reuse mutated an older snapshot")
	}
	if allocs := testing.AllocsPerRun(100, func() { buildSemTree(c, nil, second, &b) }); allocs != 0 {
		t.Fatalf("equal descriptions allocated %g times", allocs)
	}
}

// Exercise every field, including nested structs/slices. A field added to
// SemanticsNode, TextRun or TextStop must participate in equality without having to
// remember to add a new test case beside the production comparison. An
// unexported field is what a11y.Build derives from the rest, not part of
// a description, so it is left out.
func semanticFieldChanges(v reflect.Value, visit func()) {
	switch v.Kind() {
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).IsExported() {
				semanticFieldChanges(v.Field(i), visit)
			}
		}
	case reflect.Bool:
		v.SetBool(true)
		visit()
		v.SetBool(false)
	case reflect.String:
		v.SetString("changed")
		visit()
		v.SetString("")
	case reflect.Int:
		v.SetInt(1)
		visit()
		v.SetInt(0)
	case reflect.Uint8, reflect.Uint32:
		v.SetUint(1)
		visit()
		v.SetUint(0)
	case reflect.Float64:
		v.SetFloat(1)
		visit()
		v.SetFloat(0)
	case reflect.Pointer:
		v.Set(reflect.New(v.Type().Elem()))
		visit()
		semanticFieldChanges(v.Elem(), visit)
		v.SetZero()
	case reflect.Slice:
		v.Set(reflect.MakeSlice(v.Type(), 0, 0))
		visit()
		v.Set(reflect.MakeSlice(v.Type(), 1, 1))
		visit()
		semanticFieldChanges(v.Index(0), visit)
		v.SetZero()
	default:
		panic("add equality coverage for " + v.Type().String())
	}
}

func TestNodeEqualityCoversEveryField(t *testing.T) {
	t.Parallel()
	var n SemanticsNode
	semanticFieldChanges(reflect.ValueOf(&n).Elem(), func() {
		// Use a populated baseline too, so changes inside a slice cannot
		// hide behind a difference in slice length or nilness.
		copy := freezeNode(n)
		if !sameNode(&n, &copy) {
			t.Fatalf("equal nodes compared unequal: %#v", n)
		}
		var zero SemanticsNode
		if sameNode(&zero, &n) != reflect.DeepEqual(zero, n) {
			t.Fatalf("equality missed changed field: %#v", n)
		}
	})
	for _, typ := range []reflect.Type{reflect.TypeFor[SemanticsNode](), reflect.TypeFor[TextRun](), reflect.TypeFor[TextStop]()} {
		for i := 0; i < typ.NumField(); i++ {
			if !typ.Field(i).IsExported() {
				continue
			}
			t.Run(typ.Name()+"/"+typ.Field(i).Name, func(t *testing.T) {
				a := SemanticsNode{Expanded: Expandable(false), Runs: []TextRun{{Stops: []TextStop{{}}}}}
				b := freezeNode(a)
				value := reflect.ValueOf(&b).Elem()
				if typ == reflect.TypeFor[TextRun]() {
					value = reflect.ValueOf(&b.Runs[0]).Elem()
				} else if typ == reflect.TypeFor[TextStop]() {
					value = reflect.ValueOf(&b.Runs[0].Stops[0]).Elem()
				}
				semanticFieldChanges(value.Field(i), func() {
					if sameNode(&a, &b) != reflect.DeepEqual(a, b) {
						t.Fatal("comparison disagrees with DeepEqual")
					}
				})
			})
		}
	}
}

func TestNodeEqualityMatchesDeepEqual(t *testing.T) {
	t.Parallel()
	rng := rand.New(rand.NewPCG(1, 2))
	for range 1000 {
		a := SemanticsNode{Role: RoleTextField, Name: "a", Value: "xy", Expanded: Expandable(rng.IntN(2) == 0),
			SelStart: rng.IntN(3), SelEnd: rng.IntN(3),
			Runs: []TextRun{{Start: rng.IntN(3), End: rng.IntN(3), Stops: []TextStop{{Byte: rng.IntN(3), X: rng.Float64()}}}}}
		b := freezeNode(a)
		if rng.IntN(2) == 0 {
			b.Runs[0].Stops[0].X = rng.Float64()
		}
		if sameNode(&a, &b) != reflect.DeepEqual(a, b) {
			t.Fatal("comparison disagrees with DeepEqual")
		}
	}
}

func TestSemTreeInvalidatesGeometryIdentityHierarchyAndFocus(t *testing.T) {
	t.Parallel()
	w := &twice{}
	w.Role = RoleTextField
	c := &Canvas{}
	r := Rct(Pt(0, 0), Sz(100, 20))
	c.Node(r, SemanticsNode{Role: RoleGroup}, func(c *Canvas) { c.Describe(r, w) })
	base := buildSemTree(c, nil, nil, new(a11y.Builder))
	for _, test := range []struct {
		name string
		edit func(*Canvas)
	}{
		{"clipped rect", func(c *Canvas) { c.fs().sem[1].rect.Size.W-- }},
		{"full rect", func(c *Canvas) { c.fs().sem[1].full.Origin.Y++ }},
		{"identity", func(c *Canvas) { c.fs().sem[1].id = "new" }},
		{"uncomparable identity", func(c *Canvas) { c.fs().sem[1].id = []int{1} }},
		{"parent", func(c *Canvas) { c.fs().sem[1].parent = 0 }},
		{"removed", func(c *Canvas) { c.fs().sem = c.fs().sem[:1] }},
	} {
		t.Run(test.name, func(t *testing.T) {
			dst := *c
			dst.fs().sem = append([]semNode(nil), c.fs().sem...)
			test.edit(&dst)
			if buildSemTree(&dst, nil, base, new(a11y.Builder)) == base {
				t.Fatal("changed frame reused stale snapshot")
			}
		})
	}
	focus := &hitRegion{key: w, rect: r}
	next := buildSemTree(c, focus, base, new(a11y.Builder))
	if next == base || next.FocusIndex() != 1 || buildSemTree(c, nil, next, new(a11y.Builder)) == next {
		t.Fatal("focus changes were not published")
	}
	empty := &Canvas{}
	first := buildSemTree(empty, nil, next, new(a11y.Builder))
	if first.Len() != 0 || buildSemTree(empty, nil, first, new(a11y.Builder)) != first {
		t.Fatal("empty snapshot was not reusable")
	}
}

func TestSemTreeOldSnapshotCanBeReadDuringBufferReuse(t *testing.T) {
	t.Parallel()
	c := &Canvas{}
	n := SemanticsNode{Role: RoleTextField, Expanded: Expandable(false), Runs: []TextRun{{Stops: []TextStop{{}}}}}
	c.Leaf(Rect{}, n)
	old := buildSemTree(c, nil, nil, new(a11y.Builder))
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 1000 {
			e := old.At(0)
			if e.Expanded.Open() || e.Runs[0].Stops[0].X != 0 {
				t.Error("published snapshot changed")
				return
			}
		}
	}()
	for i := range 1000 {
		n.Runs[0].Stops[0].X = float64(i)
		buildSemTree(c, nil, old, new(a11y.Builder))
	}
	<-done
}

func TestAnnounceQueuesWithoutAConsumer(t *testing.T) {
	t.Parallel()
	a := New(Config{}, func() Widget { return sized(0, 0) })
	w := a.MainWindow()
	w.Announce("Saved", Polite)
	w.Announce("", Assertive) // nothing to say, nothing queued
	w.Announce("Disk full", Assertive)
	got := w.takeAnnouncements()
	if len(got) != 2 || got[0] != (Announcement{Text: "Saved"}) ||
		got[1] != (Announcement{Text: "Disk full", Politeness: Assertive}) {
		t.Fatalf("queue = %v", got)
	}
	if rest := w.takeAnnouncements(); rest != nil {
		t.Errorf("taking the queue left %v behind", rest)
	}
}

func TestPerformDoesNotWaitForTheUIGoroutine(t *testing.T) {
	t.Parallel()
	// An action is queued and returns at once: the platform thread that
	// asked is blocked, and so may the UI goroutine be, so nothing may
	// wait on anything. Without a frame, nothing has run.
	a := New(Config{}, func() Widget { return sized(0, 0) })
	w := a.MainWindow()
	done := make(chan struct{})
	go func() {
		w.PerformAction(NodeID{Rect: Rct(Pt(0, 0), Sz(10, 10))}, SemanticsAction{Kind: ActionPress})
		close(done)
	}()
	<-done
	w.postMu.Lock()
	queued := len(w.posted)
	w.postMu.Unlock()
	if queued != 1 {
		t.Fatalf("%d posted, want the action waiting for the UI goroutine", queued)
	}
}

// The accessibility tests that need a running app: a real widget tree, a
// Probe driving it, and the bridge reading what the frame published. The
// bridge's own unit tests live beside it, in the a11y package.

// axBell counts presses, and says so, which is what the round trip through
// the bridge has to arrive at.
type axBell struct {
	widgetseal.Impl
	Interactive
	rung int
}

func (b *axBell) Layout(c Constraints, _ Env) Size { return c.Constrain(Sz(40, 20)) }
func (b *axBell) Paint(dst *Canvas, r Rect)        { b.Hit(dst, r, b, 0) }
func (b *axBell) HandlePointer(PointerEvent) bool  { return true }
func (b *axBell) HandleKey(ev KeyEvent)            { b.Keyboard(ev, func() { b.rung++ }) }

// TestAXPressRingsTheWidget is the other half of the round trip: the app
// carries out the press an assistive technology asked for, and the widget
// hears it. The bridge's half, where the element finds the node and asks,
// is TestAXPressReachesTheApp in the a11y package.
func TestAXPressRingsTheWidget(t *testing.T) {
	t.Parallel()
	w := &axBell{}
	w.Role = RoleButton
	w.SetName("ring")
	p := NewProbe(w, Sz(100, 100))
	defer p.Close()

	node, ok := p.Semantics().Find(RoleButton, "ring")
	if !ok {
		t.Fatal("the button is not in the published tree")
	}
	if !node.Actions.Has(ActionPress) {
		t.Fatal("the button does not offer a press")
	}
	p.PerformAction(node.ID, SemanticsAction{Kind: ActionPress})
	if w.rung != 1 {
		t.Errorf("rung %d times, want 1", w.rung)
	}
}

// A tree is published once and never written again, though the next one
// shares every page of nodes that did not change with it: a reader holding
// an old tree across later frames sees exactly what it saw first.
func TestSemTreePublishedTreeNeverChanges(t *testing.T) {
	t.Parallel()
	names := make([]string, 1000)
	for i := range names {
		names[i] = fmt.Sprint("row ", i)
	}
	changed := State(0)
	w := FromFuncs(
		func(c Constraints, _ Env) Size { return c.Constrain(Sz(100, 100)) },
		func(dst *Canvas, r Rect) {
			at := reactive.Get(changed)
			dst.Node(r, SemanticsNode{Role: RoleList}, func(dst *Canvas) {
				for i, name := range names {
					if i == at && at != 0 {
						name += " (changed)"
					}
					dst.Leaf(Rct(Pt(0, float64(i)), Sz(10, 1)), SemanticsNode{Role: RoleListItem, Name: name})
				}
				if at%2 == 1 {
					dst.Leaf(r, SemanticsNode{Role: RoleButton, Name: "extra"})
				}
			})
		})
	p := NewProbe(w, Sz(100, 100))
	defer p.Close()
	type held struct {
		tree  *SemTree
		text  string
		nodes []SemNode
	}
	hold := func() held {
		tr := p.Semantics()
		return held{tr, tr.String(), slices.Collect(func(yield func(SemNode) bool) {
			for _, n := range tr.All() {
				if !yield(n) {
					return
				}
			}
		})}
	}
	var trees []held
	trees = append(trees, hold())
	for _, at := range []int{500, 501, 3, 998, 0} {
		reactive.Set(changed, at)
		p.Frame()
		trees = append(trees, hold())
	}
	for k, h := range trees {
		if got := h.tree.String(); got != h.text {
			t.Fatalf("tree %d changed after publication", k)
		}
		for i := range h.tree.Len() {
			if !reflect.DeepEqual(h.tree.At(i), h.nodes[i]) {
				t.Fatalf("tree %d node %d changed after publication", k, i)
			}
		}
	}
	// One changed row shares the pages that hold none of the change.
	a, b := trees[0].tree, trees[1].tree
	if a == b || b.At(501).Name != "row 500 (changed)" || a.At(501).Name != "row 500" {
		t.Fatal("the changed row was not published")
	}
	if a.Ref(1) != b.Ref(1) || a.Ref(1000) != b.Ref(1000) {
		t.Error("pages without a change were copied instead of shared")
	}
	// An added node changes its parent's children, which are on the first page.
	if c := trees[2].tree; c.Ref(0) == b.Ref(0) || len(c.At(0).Children) != 1001 || len(b.At(0).Children) != 1000 {
		t.Error("a parent whose children changed kept its old page")
	}
}
