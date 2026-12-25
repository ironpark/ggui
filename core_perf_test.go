package ggui

import (
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui/internal/framestats"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/xutil"
	"github.com/ironpark/ggui/property"
)

// --- 1. Canvas.into & widgetCaller & offloadCallers ---

func TestCanvasIntoOffloadAllocatesNothing(t *testing.T) {
	c := &Canvas{}
	f := c.fs()
	f.offloadEnabled = true
	run := func() {
		f.resetCanvases()
		_ = c.into(nil)
	}
	run()
	if allocs := testing.AllocsPerRun(100, run); allocs != 0 {
		t.Fatalf("Canvas.into with offloadEnabled allocated %v times, want 0", allocs)
	}
}

func TestWidgetCallerWarmAllocatesNothing(t *testing.T) {
	// Warm the PC classification cache on this call stack.
	if pc := widgetCaller(); pc == 0 {
		t.Fatal("expected non-zero widgetCaller PC")
	}
	if allocs := testing.AllocsPerRun(100, func() {
		if widgetCaller() == 0 {
			t.Fatal("unexpected zero PC")
		}
	}); allocs != 0 {
		t.Fatalf("warm widgetCaller allocated %v times, want 0", allocs)
	}
}

func testLayerOpenerHelper(c *Canvas, inner func(*Canvas)) {
	c.Layer(LayerOptions{Fade: 0.2}, inner)
}

func testOffloadRefuseInner(c *Canvas) {
	_ = c.SupportsOffload()
}

func TestOffloadRefusalResolvesLayerOpenerLazily(t *testing.T) {
	img := ggfx.NewImage(32, 32)
	defer img.Deallocate()
	c := &Canvas{Image: img, scale: 1, window: true}
	f := c.fs()
	f.offloadEnabled = true
	f.logical = Sz(32, 32)

	// Direct refusal on window Canvas (e.g. inert) must report empty Layer.
	c.Inert().SupportsOffload()
	foundInert := false
	for _, r := range framestats.ReadOffloadRefusals() {
		if r.Reason == "inert" && strings.Contains(r.Site, "TestOffloadRefusalResolvesLayerOpenerLazily") && r.Layer == "" {
			foundInert = true
			break
		}
	}
	if !foundInert {
		t.Fatalf("expected inert refusal with empty Layer, got %+v", framestats.ReadOffloadRefusals())
	}

	// Refusal inside Layer must resolve both mover (inner) and layerAt (opener).
	testLayerOpenerHelper(c, func(dst *Canvas) {
		testOffloadRefuseInner(dst)
	})
	foundLayer := false
	for _, r := range framestats.ReadOffloadRefusals() {
		if r.Reason == "in a layer" &&
			strings.Contains(r.Site, "testOffloadRefuseInner") &&
			strings.Contains(r.Layer, "testLayerOpenerHelper") {
			foundLayer = true
			break
		}
	}
	if !foundLayer {
		t.Fatalf("expected layer refusal naming testOffloadRefuseInner and testLayerOpenerHelper, got %+v", framestats.ReadOffloadRefusals())
	}
}

// --- 2. frameState.adopt fast-path ---

func TestAdoptFastPathSkipsIndexPrevOnUnchangedFrame(t *testing.T) {
	h1 := &benchAdopter{id: 1}
	h2 := &benchAdopter{id: 2}
	var f frameState
	f.prev = []hitRegion{
		{rect: Rct(Pt(0, 0), Sz(50, 20)), pointer: h1, key: h1},
		{rect: Rct(Pt(0, 20), Sz(50, 20)), pointer: h2, key: h2},
	}

	// Simulate HitPointer followed by HitKey at the same Rect (which merges into hits[0]).
	r1p := hitRegion{rect: Rct(Pt(0, 0), Sz(50, 20)), pointer: h1}
	f.adopt(&r1p)
	f.mergeOrAppend(&r1p)
	r1k := hitRegion{rect: Rct(Pt(0, 0), Sz(50, 20)), key: h1}
	f.adopt(&r1k)
	f.mergeOrAppend(&r1k)

	r2 := hitRegion{rect: Rct(Pt(0, 20), Sz(50, 20)), pointer: h2, key: h2}
	f.adopt(&r2)
	f.mergeOrAppend(&r2)

	if f.prevIndexed {
		t.Fatal("expected adopt fast-path to skip indexPrev on unchanged frame")
	}
	if h1.adopted != 0 || h2.adopted != 0 {
		t.Fatalf("unexpected Adopt calls on unchanged handlers: h1=%d h2=%d", h1.adopted, h2.adopted)
	}
}

func TestAdoptRebuiltAndMovedHandlers(t *testing.T) {
	old1 := &benchAdopter{id: 1}
	old2 := &benchAdopter{id: 2}
	new1 := &benchAdopter{id: 10}
	var f frameState
	f.prev = []hitRegion{
		{rect: Rct(Pt(0, 0), Sz(50, 20)), pointer: old1},
		{rect: Rct(Pt(0, 20), Sz(50, 20)), pointer: old2},
	}

	// Rebuilt handler at rect 0 must adopt old1.
	hNew := hitRegion{rect: Rct(Pt(0, 0), Sz(50, 20)), pointer: new1}
	f.adopt(&hNew)
	f.hits = append(f.hits, hNew)
	if new1.adopted != 1 {
		t.Fatalf("rebuilt handler adopted %d times, want 1", new1.adopted)
	}

	// Existing handler old1 moved to rect 1 must NOT adopt old2.
	hMoved := hitRegion{rect: Rct(Pt(0, 20), Sz(50, 20)), pointer: old1}
	f.adopt(&hMoved)
	if old1.adopted != 0 {
		t.Fatalf("moved existing handler adopted %d times, want 0", old1.adopted)
	}
}

type valueAdopter struct {
	log *[]any
}

func (v valueAdopter) HandlePointer(PointerEvent) bool { return false }
func (v valueAdopter) Adopt(prev any)                  { *v.log = append(*v.log, prev) }

func TestAdoptValueReceiverHandlerNotSkippedByFastPath(t *testing.T) {
	var log []any
	vOld := valueAdopter{log: &log}
	vNew := valueAdopter{log: &log}
	var f frameState
	// Even though vNew's value is at prev[0] with a different pointer target,
	// value-receiver handlers are never pointer-kind so fast-path must defer to lastFrame.
	f.prev = []hitRegion{
		{rect: Rct(Pt(0, 0), Sz(50, 20)), pointer: &benchAdopter{id: 99}},
		{rect: Rct(Pt(0, 0), Sz(50, 20)), pointer: vOld},
	}
	var log2 []any
	vOther := valueAdopter{log: &log2}
	h := hitRegion{rect: Rct(Pt(0, 0), Sz(50, 20)), pointer: vOther}
	f.adopt(&h)
	if len(log2) != 1 {
		t.Fatalf("value-receiver adopter adopted %d times, want 1", len(log2))
	}
	_ = vNew
}

// --- 3. recordPaintDep & checkPaintDeps ---

func TestPaintDepIndexAndPureDowngrade(t *testing.T) {
	var l frameLoop
	const n = 64
	sources := make([]*StateValue[int], n)
	rects := make([]Rect, n)
	for i := range n {
		sources[i] = State(i)
		rects[i] = Rct(Pt(float64(i*10), 0), Sz(8, 8))
		l.recordPaintDep(rects[i], sources[i], sources[i].LayoutVersion(), true)
	}
	if len(l.paintDeps) != n {
		t.Fatalf("paintDeps len = %d, want %d", len(l.paintDeps), n)
	}
	if len(l.paintDepIdx) != n {
		t.Fatalf("paintDepIdx len = %d, want %d", len(l.paintDepIdx), n)
	}

	// Duplicate pure read updates version without adding new entry.
	l.recordPaintDep(rects[10], sources[10], 5, true)
	if len(l.paintDeps) != n || l.paintDeps[10].version != 5 || !l.paintDeps[10].pure {
		t.Fatalf("unexpected dep[10] after pure update: %+v", l.paintDeps[10])
	}

	// Duplicate impure read must downgrade pure -> false.
	l.recordPaintDep(rects[50], sources[50], 0, false)
	if len(l.paintDeps) != n || l.paintDeps[50].pure {
		t.Fatalf("expected dep[50] to downgrade to impure, got %+v", l.paintDeps[50])
	}

	// Mutate 40 pure sources (some sharing duplicate bounds) and check deduplication.
	sharedRect := Rct(Pt(999, 0), Sz(8, 8))
	extraSrc := State(0)
	l.recordPaintDep(sharedRect, extraSrc, extraSrc.LayoutVersion(), true)
	extraSrc2 := State(0)
	l.recordPaintDep(sharedRect, extraSrc2, extraSrc2.LayoutVersion(), true)
	for i := range 40 {
		reactive.Set(sources[i], i+100)
	}
	reactive.Set(extraSrc, 1)
	reactive.Set(extraSrc2, 1)

	if !l.checkPaintDeps() {
		t.Fatal("expected checkPaintDeps true for pure changes")
	}
	if len(l.paintDamages) != 41 {
		t.Fatalf("paintDamages len = %d, want 41 (40 unique + 1 deduped shared)", len(l.paintDamages))
	}

	// Now mutate the impure source (index 50): checkPaintDeps must return false and clear damages.
	reactive.Set(sources[50], 999)
	if l.checkPaintDeps() {
		t.Fatal("expected checkPaintDeps false when impure dep changed")
	}
	if len(l.paintDamages) != 0 || l.paintDirty {
		t.Fatalf("expected cleared paintDamages/paintDirty after impure change, got %d / %v", len(l.paintDamages), l.paintDirty)
	}
}

// --- 4. CachedWidget inputsEqual memoization, kids hysteresis, sameTextStyle ---

type customMockLayoutSource struct {
	ver uint64
}

func (m *customMockLayoutSource) LayoutVersion() uint64 { return m.ver }

func TestCachedWidgetInputsEqualCustomSourceNotStaleAcrossCalls(t *testing.T) {
	mock := &customMockLayoutSource{ver: 1}
	layouts := 0
	cw := Cached(FromFuncs(func(cs Constraints, _ Env) Size {
		layouts++
		reactive.RecordLayout(mock, mock.LayoutVersion())
		return cs.Constrain(Sz(float64(mock.ver*10), 10))
	}, func(*Canvas, Rect) {}))

	env := Env{w: activeWorld(), rev: nextRev()}
	cs := Loose(Sz(200, 200))
	if sz := cw.Layout(cs, env); sz.W != 10 || layouts != 1 {
		t.Fatalf("first layout: sz=%v layouts=%d", sz, layouts)
	}
	// Unchanged mock hits cache.
	if sz := cw.Layout(cs, env); sz.W != 10 || layouts != 1 {
		t.Fatalf("cached layout: sz=%v layouts=%d", sz, layouts)
	}
	// Mutate mock directly without touching StateGen, LayoutGen, or property.ChangeGen.
	mock.ver = 2
	if sz := cw.Layout(cs, env); sz.W != 20 || layouts != 2 {
		t.Fatalf("mutated custom LayoutSource was missed: sz=%v layouts=%d", sz, layouts)
	}
}

func TestCachedWidgetInputsEqualDetectsPropertyChangeDuringLayout(t *testing.T) {
	var owner property.Owner
	width := 10.0
	childLayouts := 0
	child := Cached(FromFuncs(func(cs Constraints, _ Env) Size {
		defer owner.Layout().EndLayout()
		childLayouts++
		return cs.Constrain(Sz(width, 10))
	}, func(*Canvas, Rect) {}))

	// A parent configures child's property during Layout and re-measures child within the same pass.
	step := 0
	parent := Cached(FromFuncs(func(cs Constraints, env Env) Size {
		// First check child (populates memo inside the active pass).
		_ = MeasureWidget(child, cs, env)
		// Mutate property.Owner inside the same layout pass.
		step++
		width = float64(10 + step*5)
		owner.Changed()
		return MeasureWidget(child, cs, env)
	}, func(*Canvas, Rect) {}))

	env := Env{w: activeWorld(), rev: nextRev()}
	cs := Loose(Sz(200, 200))
	sz := parent.Layout(cs, env)
	if sz.W != 15 || childLayouts != 2 {
		t.Fatalf("property.Owner.Changed during Layout missed: sz=%v childLayouts=%d", sz, childLayouts)
	}
}

func TestCachedWidgetKidsHysteresis(t *testing.T) {
	makeKids := func(n int) []Widget {
		out := make([]Widget, n)
		for i := range n {
			out[i] = Cached(sized(10, 10))
		}
		return out
	}
	container := &benchRowContainer{kids: makeKids(10)}
	root := Cached(container)
	env := Env{w: activeWorld(), rev: nextRev()}
	cs := Tight(Sz(100, 100))

	root.Layout(cs, env)
	capAfter10 := cap(root.kids)
	if capAfter10 < 10 {
		t.Fatalf("unexpected cap %d", capAfter10)
	}

	// Growing from 10 -> 11 should reuse spare capacity if cap > 10 (not Clipped to 10).
	container.kids = makeKids(200)
	root.invalidate()
	root.Layout(cs, env)
	if cap(root.kids) < 200 {
		t.Fatalf("expected cap >= 200, got %d", cap(root.kids))
	}

	// Shrinking drastically from 200 -> 2 should trigger hysteresis shrink (cap <= 4*2+16).
	container.kids = makeKids(2)
	root.invalidate()
	root.Layout(cs, env)
	if cap(root.kids) > 4*len(root.kids)+16 {
		t.Fatalf("expected hysteresis shrink, len=%d cap=%d", len(root.kids), cap(root.kids))
	}
}

type uncomparableColor struct {
	c color.RGBA
	s []int
}

func (u uncomparableColor) RGBA() (r, g, b, a uint32) { return u.c.RGBA() }

func TestSameTextStyleMatchesXutilSame(t *testing.T) {
	nan := math.NaN()
	cases := []struct {
		name string
		a, b TextStyle
	}{
		{"zero", TextStyle{}, TextStyle{}},
		{"rgba equal", TextStyle{Size: 14, Color: color.RGBA{1, 2, 3, 4}}, TextStyle{Size: 14, Color: color.RGBA{1, 2, 3, 4}}},
		{"rgba diff", TextStyle{Size: 14, Color: color.RGBA{1, 2, 3, 4}}, TextStyle{Size: 14, Color: color.RGBA{1, 2, 3, 5}}},
		{"rgba vs nrgba", TextStyle{Color: color.RGBA{255, 0, 0, 255}}, TextStyle{Color: color.NRGBA{255, 0, 0, 255}}},
		{"nrgba equal", TextStyle{Color: color.NRGBA{1, 2, 3, 4}}, TextStyle{Color: color.NRGBA{1, 2, 3, 4}}},
		{"gray equal", TextStyle{Color: color.Gray{128}}, TextStyle{Color: color.Gray{128}}},
		{"nil vs color", TextStyle{Color: nil}, TextStyle{Color: color.Black}},
		{"nan size", TextStyle{Size: nan}, TextStyle{Size: nan}},
		{"uncomparable color", TextStyle{Color: uncomparableColor{c: color.RGBA{1, 1, 1, 1}}}, TextStyle{Color: uncomparableColor{c: color.RGBA{1, 1, 1, 1}}}},
	}
	for _, tc := range cases {
		got := sameTextStyle(tc.a, tc.b)
		want := xutil.Same(tc.a, tc.b)
		if got != want {
			t.Errorf("%s: sameTextStyle=%v, xutil.Same=%v", tc.name, got, want)
		}
	}
}

func TestOnlyUnreadViewportChangedSemantics(t *testing.T) {
	w := activeWorld()
	vpKey := NewEnvKey[benchViewport]("vp")
	otherKey := NewEnvKey[int]("other")
	base := Env{w: w, text: TextStyle{Size: 14, Color: color.RGBA{10, 20, 30, 255}}, rev: nextRev()}
	base = base.With(otherKey, 1)

	e1 := base.With(vpKey, benchViewport(1))
	e2 := base.With(vpKey, benchViewport(2))
	if !e1.onlyUnreadViewportChanged(e2) {
		t.Fatal("expected true when only unread viewport changed")
	}

	// Reading the viewport on e1 marks viewportRead true; change must now return false.
	_, _ = e1.Get(vpKey)
	if e1.onlyUnreadViewportChanged(e2) {
		t.Fatal("expected false after viewport was read")
	}

	// Changing a non-viewport binding must return false even if viewport is unread.
	e3 := base.With(vpKey, benchViewport(10))
	e4 := base.With(otherKey, 2).With(vpKey, benchViewport(20))
	if e3.onlyUnreadViewportChanged(e4) {
		t.Fatal("expected false when non-viewport binding changed")
	}
}

// --- 5. activeTransforms, unarmedLoops/activeLoops, noteCover ---

func TestOverlapsTransformCacheAndInvalidation(t *testing.T) {
	var f frameState
	a1 := Rct(Pt(0, 0), Sz(20, 20))
	r1 := Rct(Pt(100, 100), Sz(20, 20))
	f.recordTransformSpan(a1, r1)

	// Damage outside reach -> miss.
	if f.overlapsTransform(a1, Rct(Pt(500, 500), Sz(10, 10))) {
		t.Fatal("unexpected overlap for distant damage")
	}
	// Switch damage to overlap r1 -> hit.
	if !f.overlapsTransform(a1, Rct(Pt(105, 105), Sz(10, 10))) {
		t.Fatal("expected overlap after damage changed")
	}
	// Record a new span covering distant damage -> cache invalidates and hits.
	a2 := Rct(Pt(30, 30), Sz(20, 20))
	r2 := Rct(Pt(500, 500), Sz(20, 20))
	f.recordTransformSpan(a2, r2)
	if !f.overlapsTransform(a2, Rct(Pt(505, 505), Sz(10, 10))) {
		t.Fatal("expected overlap after new transform span recorded")
	}
}

func TestLoopWatchCountersAndNativeSlotOccluderSubset(t *testing.T) {
	c := &Canvas{}
	f := c.fs()
	f.logical = Sz(400, 400)
	w := sized(10, 10)
	r := Rct(Pt(10, 10), Sz(20, 20))

	f.openScopeAt(c, r, r, 0)
	f.addLoopWatch(loopWatch{id: 1, rect: r, ownerScope: len(f.scopes), armed: false})
	if f.unarmedLoops != 1 || f.activeLoops != 0 {
		t.Fatalf("counters before closeScope: unarmed=%d active=%d", f.unarmedLoops, f.activeLoops)
	}
	// Draw inside own scope must not cover unarmed watch.
	c.noteCover(r, color.RGBA{255, 255, 255, 255})
	if f.loopWatches[0].covered {
		t.Fatal("unarmed loop watch should not be covered")
	}
	f.closeScope(w, 0)
	if f.unarmedLoops != 0 || f.activeLoops != 1 || !f.loopWatches[0].armed {
		t.Fatalf("counters after closeScope: unarmed=%d active=%d armed=%v", f.unarmedLoops, f.activeLoops, f.loopWatches[0].armed)
	}
	// Transparent fill must not cover.
	c.noteCover(r, color.RGBA{255, 255, 255, 0})
	if f.loopWatches[0].covered || f.activeLoops != 1 {
		t.Fatal("transparent fill should not cover loop watch")
	}
	// Opaque overlapping fill covers watch and decrements activeLoops to 0.
	c.noteCover(r, color.RGBA{255, 255, 255, 255})
	if !f.loopWatches[0].covered || f.activeLoops != 0 {
		t.Fatalf("opaque fill failed to cover: covered=%v active=%d", f.loopWatches[0].covered, f.activeLoops)
	}

	// Native slot occluder subset & full-occlusion checks match subtractRects.
	slotClip := Rct(Pt(50, 50), Sz(100, 100))
	f.nativeSlots = []paintedNativeSlot{{clip: slotClip}}
	c.noteCover(Rct(Pt(60, 60), Sz(40, 40)), color.RGBA{255, 0, 0, 255})
	c.noteCover(Rct(Pt(65, 65), Sz(10, 10)), color.RGBA{255, 0, 0, 255}) // strict subset -> skipped
	if len(f.nativeSlots[0].occluders) != 1 {
		t.Fatalf("subset occluder not skipped: len=%d", len(f.nativeSlots[0].occluders))
	}
	// Full cover of slotClip collapses occluders and marks fullyOccluded.
	c.noteCover(Rct(Pt(40, 40), Sz(120, 120)), color.RGBA{0, 0, 0, 255})
	if !f.nativeSlots[0].fullyOccluded || len(f.nativeSlots[0].occluders) != 1 {
		t.Fatalf("expected fullyOccluded with 1 occluder, got fully=%v len=%d", f.nativeSlots[0].fullyOccluded, len(f.nativeSlots[0].occluders))
	}
	if rem := subtractRects(rectToImageRect(slotClip), f.nativeSlots[0].occluders); len(rem) != 0 {
		t.Fatalf("expected empty remaining rects, got %v", rem)
	}
}

// --- 6. inputState.hoverChanged ---

type recordingHoverHandler struct {
	name   string
	events *[]string
}

func (h *recordingHoverHandler) HandlePointer(ev PointerEvent) bool {
	switch ev.Kind {
	case PointerEnter:
		*h.events = append(*h.events, "enter:"+h.name)
	case PointerExit:
		*h.events = append(*h.events, "exit:"+h.name)
	}
	return true
}

func TestHoverChangedExitEnterAndRebuild(t *testing.T) {
	var events []string
	root := &recordingHoverHandler{"root", &events}
	btnA := &recordingHoverHandler{"A", &events}
	btnB := &recordingHoverHandler{"B", &events}
	btnARebuilt := &recordingHoverHandler{"A2", &events}

	var in inputState
	regions := []hitRegion{
		{rect: Rct(Pt(0, 0), Sz(200, 200)), pointer: root},
		{rect: Rct(Pt(0, 0), Sz(50, 50)), pointer: btnA},
		{rect: Rct(Pt(60, 0), Sz(50, 50)), pointer: btnB},
	}
	in.setRegions(regions, nil, regionIndex{scopeAt: -1})
	in.hover.set(in.regions, []int32{1, 0})

	// Move from A -> B under same root.
	in.hoverChanged([]int32{2, 0}, Pt(70, 10))
	in.hover.set(in.regions, []int32{2, 0})
	if !slices.Equal(events, []string{"exit:A", "enter:B"}) {
		t.Fatalf("events = %v, want [exit:A enter:B]", events)
	}

	// Rebuild B in place (same rect, new handler): new handler hears enter, old hears no exit.
	events = events[:0]
	regions2 := []hitRegion{
		{rect: Rct(Pt(0, 0), Sz(200, 200)), pointer: root},
		{rect: Rct(Pt(60, 0), Sz(50, 50)), pointer: btnARebuilt},
	}
	in.setRegions(regions2, nil, regionIndex{scopeAt: -1})
	in.hoverChanged([]int32{1, 0}, Pt(70, 10))
	if !slices.Equal(events, []string{"enter:A2"}) {
		t.Fatalf("rebuild events = %v, want [enter:A2]", events)
	}
}

// --- 7. customRegistry.disposeScope & unslotted partial paint ---

func TestCustomDisposeScopeMultiParentPreservesOtherScopes(t *testing.T) {
	rt := reactive.NewRuntime()
	w := worldOf(rt)
	r := w.ensureCustomReg()
	ownerA := &reactive.Computation{}
	ownerB := &reactive.Computation{}
	p1, p2 := new(int), new(int)

	add := func(parent any, slot int, owner *reactive.Computation, slotted bool) mountKey {
		k := mountKey{parent: parent, slot: slot}
		r.mounts[k] = &customMount{world: w, key: k, scopeOwner: owner}
		r.byScope[owner] = append(r.byScope[owner], k)
		if slotted {
			r.mountsByParent[parent] = append(r.mountsByParent[parent], k)
		} else {
			r.unslottedByParent[parent] = append(r.unslottedByParent[parent], k)
		}
		return k
	}

	add(p1, 0, ownerA, true)
	add(p1, 1, ownerA, true)
	keepK := add(p1, 2, ownerB, true)
	add(p2, 0, ownerA, false)

	w.disposeScope(ownerA)

	if len(r.mounts) != 1 || r.mounts[keepK] == nil {
		t.Fatalf("expected only ownerB's mount to remain, got %d mounts", len(r.mounts))
	}
	if len(r.mountsByParent[p1]) != 1 || r.mountsByParent[p1][0] != keepK {
		t.Fatalf("unexpected mountsByParent[p1]: %+v", r.mountsByParent[p1])
	}
	if _, ok := r.unslottedByParent[p2]; ok {
		t.Fatal("expected unslottedByParent[p2] to be deleted after scope disposal")
	}
}

// --- 8. Derived lazy Env detection & panic recovery ---

func TestDerivedLazyEnvDetectionAndPanicRecovery(t *testing.T) {
	rt := reactive.NewRuntime()
	w := worldOf(rt)
	themeKey := NewEnvKey[string]("theme")
	useEnv := State(false)
	shouldPanic := State(false)

	d := Derived(func(r Read) string {
		if r.Get(shouldPanic) {
			panic("boom")
		}
		if r.Get(useEnv) {
			v, _ := r.Env().Get(themeKey)
			return "env:" + v
		}
		return "plain"
	})

	envDark := Env{w: w, rev: nextRev()}.With(themeKey, "dark")
	envLight := Env{w: w, rev: nextRev()}.With(themeKey, "light")

	// Starts non-env-sensitive.
	if got := withRead(envDark, true, func(r Read) string { return r.Get(d) }); got != "plain" {
		t.Fatalf("got %q, want plain", got)
	}

	// Panic inside fn must recover internal activeParent/justDetected cleanly.
	reactive.Set(shouldPanic, true)
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic")
			}
		}()
		withRead(envDark, true, func(r Read) string { return r.Get(d) })
	}()
	reactive.Set(shouldPanic, false)

	// Flip to reading r.Env() -> dynamically transitions to env-sensitive and isolates Envs!
	reactive.Set(useEnv, true)
	if got := withRead(envDark, true, func(r Read) string { return r.Get(d) }); got != "env:dark" {
		t.Fatalf("dark got %q, want env:dark", got)
	}
	if got := withRead(envLight, true, func(r Read) string { return r.Get(d) }); got != "env:light" {
		t.Fatalf("light got %q, want env:light", got)
	}
}

// --- 9b. animator.remove swap-remove invariants ---

func TestAnimatorRemoveSwapInvariants(t *testing.T) {
	var a animator
	steppers := make([]*benchStepper, 5)
	for i := range steppers {
		steppers[i] = &benchStepper{}
		a.add(steppers[i])
	}

	// Remove middle, front, last, and already-removed.
	a.remove(steppers[2])
	a.remove(steppers[0])
	a.remove(steppers[4])
	a.remove(steppers[2]) // idempotent

	if len(a.list) != 2 || len(a.origins) != 2 {
		t.Fatalf("len(list)=%d len(origins)=%d, want 2", len(a.list), len(a.origins))
	}
	for i, s := range a.list {
		if s.slot().index != i {
			t.Fatalf("list[%d].slot().index = %d, want %d", i, s.slot().index, i)
		}
	}

	// Also verify safety when tests clear a.list = nil without clearing a.origins.
	a.list = nil
	sNew := &benchStepper{}
	a.add(sNew)
	a.remove(sNew)
	if len(a.list) != 0 {
		t.Fatalf("expected empty list, got %d", len(a.list))
	}
}
