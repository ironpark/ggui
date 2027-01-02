package ggui

import (
	"image"
	"image/color"
	"math"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
	"unsafe"
	"weak"

	"github.com/ggstaxx/ggfx"
	"github.com/ggstaxx/ggwd"
	"github.com/ironpark/ggui/internal/framestats"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/render"
	"github.com/ironpark/ggui/internal/widgetseal"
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
	_ []int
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
		cm := &customMount{world: w, key: k, scopeOwner: owner}
		r.mounts[k] = cm
		r.linkMount(cm, slotted)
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
	if b := r.parents[p1]; b == nil || b.slottedCount != 1 || b.slottedHead.key != keepK {
		t.Fatalf("unexpected parent bucket for p1: %+v", b)
	}
	if _, ok := r.parents[p2]; ok {
		t.Fatal("expected parent bucket for p2 to be deleted after scope disposal")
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

// --- 10. paintOnlyChange O(1) early return + immediate impure exit ---

type countingLayoutSource struct {
	ver   uint64
	calls int
}

func (c *countingLayoutSource) LayoutVersion() uint64 {
	c.calls++
	return c.ver
}

func TestPaintOnlyChangeEarlyReturnAndCustomDep(t *testing.T) {
	paintSig := State(1)
	layoutSrc := &countingLayoutSource{ver: 1}
	p := NewProbe(FromFuncs(
		func(cs Constraints, _ Env) Size {
			reactive.RecordLayout(layoutSrc, layoutSrc.LayoutVersion())
			return cs.Constrain(Sz(100, 100))
		},
		func(dst *Canvas, r Rect) {
			reactive.Measure(func(dep reactive.LayoutSource, _ uint64) {
				dst.RecordPaintRead(r, dep)
			}, func() {
				_ = reactive.Get(paintSig)
			})
		},
	), Sz(100, 100))
	defer p.Close()

	p.Frame()
	if p.hasCustomPaintDep || !p.laidStateGenValid {
		t.Fatalf("expected non-custom paint dep and valid laidStateGen, got custom=%v valid=%v", p.hasCustomPaintDep, p.laidStateGenValid)
	}
	callsAfterFirst := layoutSrc.calls

	// Unchanged frame: paintOnlyChange must return false in O(1) without walking rootCache.
	if p.paintOnlyChange(p.size) {
		t.Fatal("expected paintOnlyChange false when nothing changed")
	}
	if layoutSrc.calls != callsAfterFirst {
		t.Fatalf("paintOnlyChange walked rootCache on unchanged frame: calls %d -> %d", callsAfterFirst, layoutSrc.calls)
	}

	// Mutate paintSig: StateGen advances so paintOnlyChange detects the change and skips Layout.
	reactive.Set(paintSig, 2)
	p.Frame()
	if p.LayoutCount() != 1 {
		t.Fatalf("expected LayoutCount=1 after paint-only signal change, got %d", p.LayoutCount())
	}
	callsAfterSecond := layoutSrc.calls
	if p.paintOnlyChange(p.size) {
		t.Fatal("expected paintOnlyChange false after commitPaintDepVersions")
	}
	if layoutSrc.calls != callsAfterSecond {
		t.Fatalf("paintOnlyChange walked rootCache after commit: calls %d -> %d", callsAfterSecond, layoutSrc.calls)
	}

	// Custom LayoutSource registered via RecordPaintRead sets hasCustomPaintDep and is detected.
	customPaint := &countingLayoutSource{ver: 1}
	p2 := NewProbe(FromFuncs(
		func(cs Constraints, _ Env) Size { return cs.Constrain(Sz(100, 100)) },
		func(dst *Canvas, r Rect) {
			dst.RecordPaintRead(r, customPaint)
		},
	), Sz(100, 100))
	defer p2.Close()
	p2.Frame()
	if !p2.hasCustomPaintDep {
		t.Fatal("expected hasCustomPaintDep=true for custom LayoutSource")
	}
	customPaint.ver = 2
	if !p2.paintOnlyChange(p2.size) {
		t.Fatal("expected paintOnlyChange=true when custom LayoutSource changed")
	}
}

func TestCheckPaintDepsExitsImmediatelyOnImpureChange(t *testing.T) {
	var l frameLoop
	impure := &countingLayoutSource{ver: 1}
	tail := &countingLayoutSource{ver: 1}
	l.recordPaintDep(Rct(Pt(0, 0), Sz(10, 10)), impure, 1, false)
	for i := range 20 {
		l.recordPaintDep(Rct(Pt(float64(i+1)*10, 0), Sz(10, 10)), tail, 1, true)
	}
	impure.ver = 2
	tail.calls = 0
	if l.checkPaintDeps() {
		t.Fatal("expected checkPaintDeps false on impure change")
	}
	if tail.calls != 0 {
		t.Fatalf("checkPaintDeps scanned %d trailing deps after impure change, want 0", tail.calls)
	}
	if l.paintDirty || len(l.paintDamages) != 0 {
		t.Fatalf("expected cleared paintDirty/paintDamages, got %v / %d", l.paintDirty, len(l.paintDamages))
	}
}

// --- 11. FillPath needsCover guard ---

func TestFillPathNeedsCoverAndOcclusion(t *testing.T) {
	img := ggfx.NewImage(64, 64)
	defer img.Deallocate()
	c := &Canvas{Image: img, scale: 1}
	f := c.fs()
	f.logical = Sz(64, 64)

	if c.needsCover() {
		t.Fatal("expected needsCover false when no caret/loops/nativeSlots")
	}
	var path Path
	path.RoundRect(Rct(Pt(5, 5), Sz(30, 30)), 4)

	// With no caret/loops/nativeSlots, FillPath still draws without error.
	c.FillPath(&path, color.White)

	// Reporting a caret enables needsCover and FillPath over it occludes the caret.
	c.ReportCaret(Rct(Pt(10, 10), Sz(2, 14)))
	if !c.needsCover() {
		t.Fatal("expected needsCover true after ReportCaret")
	}
	c.FillPath(&path, color.RGBA{255, 0, 0, 255})
	if !f.caretOccluded {
		t.Fatal("expected FillPath to occlude caret")
	}
	if c.needsCover() {
		t.Fatal("expected needsCover false once caret is already occluded")
	}
}

// --- 12. Canvas.Clip RecyclableSubImage & same-bounds skip ---

func TestCanvasClipRecyclableSubImageAndSameBoundsSkip(t *testing.T) {
	img := ggfx.NewImage(100, 100)
	defer img.Deallocate()
	c := &Canvas{Image: img, scale: 1}
	f := c.fs()
	f.beginPass(nil)

	// Clip covering entire image skips RecyclableSubImage completely.
	full := c.Clip(Rct(Pt(0, 0), Sz(100, 100)))
	if full.Image != img {
		t.Fatal("expected same-bounds Clip to reuse parent Image directly")
	}
	if len(f.subImages) != 0 {
		t.Fatalf("expected 0 tracked subImages for same-bounds Clip, got %d", len(f.subImages))
	}

	// Smaller clip creates a tracked recyclable sub-image.
	sub := c.Clip(Rct(Pt(10, 10), Sz(40, 40)))
	if sub.Image == img || sub.Image.Bounds() != image.Rect(10, 10, 50, 50) {
		t.Fatalf("unexpected sub-image bounds: %v", sub.Image.Bounds())
	}
	if len(f.subImages) != 1 {
		t.Fatalf("expected 1 tracked subImage, got %d", len(f.subImages))
	}

	// endPass recycles all tracked sub-images cleanly.
	f.endPass()
	if len(f.subImages) != 0 {
		t.Fatalf("expected subImages cleared after endPass, got %d", len(f.subImages))
	}
}

// --- 13. LayerPool.EndPartialFrame wired on Window and Probe ---

func TestLayerPoolEndPartialFrameWindowAndProbe(t *testing.T) {
	// 1. Window (WindowProbe): layer outside dirty partial rect survives short
	// partial streaks and is freed after render.LayerShrink consecutive unused partial frames.
	t.Run("window", func(t *testing.T) {
		p := NewWindowProbe(func() Widget {
			return FromFuncs(
				func(cs Constraints, _ Env) Size { return cs.Max() },
				func(dst *Canvas, _ Rect) {
					// Rounded clip in top-left uses 1 pooled layer.
					dst.Paint(FromFuncs(
						func(cs Constraints, _ Env) Size { return Sz(40, 40) },
						func(d *Canvas, r Rect) {
							d.ClipRoundRect(r, 8, func(l *Canvas) {
								l.FillRect(r, color.RGBA{R: 200, A: 255})
							})
						},
					), Rct(Pt(0, 0), Sz(40, 40)))
					// Plain fill in bottom-right (far outside damageReach=48).
					dst.Paint(FromFuncs(
						func(cs Constraints, _ Env) Size { return Sz(20, 20) },
						func(d *Canvas, r Rect) {
							d.FillRect(r, color.RGBA{G: 200, A: 255})
						},
					), Rct(Pt(200, 200), Sz(20, 20)))
				},
			)
		}, Sz(240, 240))
		defer p.Close()

		p.Step(0)
		if got := p.w.canvas.fs().layers.Len(); got != 1 {
			t.Fatalf("after whole frame: layers = %d, want 1", got)
		}

		// Short burst of partial frames on bottom-right keeps the top-left layer pooled.
		for range 5 {
			p.w.RepaintRect(Rct(Pt(200, 200), Sz(20, 20)))
			fr := p.Step(16 * time.Millisecond)
			if fr.Painted != FramePartial {
				t.Fatalf("expected FramePartial, got %v", fr.Painted)
			}
		}
		if got := p.w.canvas.fs().layers.Len(); got != 1 {
			t.Fatalf("after 5 partial frames: layers = %d, want 1 (kept pooled)", got)
		}

		// After LayerShrink total consecutive unused partial frames, the untouched layer is freed.
		for range render.LayerShrink {
			p.w.RepaintRect(Rct(Pt(200, 200), Sz(20, 20)))
			fr := p.Step(16 * time.Millisecond)
			if fr.Painted != FramePartial {
				t.Fatalf("expected FramePartial during long streak, got %v", fr.Painted)
			}
		}
		if got := p.w.canvas.fs().layers.Len(); got != 0 {
			t.Fatalf("after LayerShrink unused partial frames: layers = %d, want 0", got)
		}
	})

	// 2. Probe: paint-only partial frames must NOT call EndFrame (thrashing layers),
	// and must age out unused layers via EndPartialFrame after LayerShrink frames.
	t.Run("probe", func(t *testing.T) {
		img := ggfx.NewImage(240, 240)
		defer img.Deallocate()
		sig := State(0)
		p := NewProbe(FromFuncs(
			func(cs Constraints, _ Env) Size { return cs.Max() },
			func(dst *Canvas, _ Rect) {
				dst.Paint(FromFuncs(
					func(cs Constraints, _ Env) Size { return Sz(40, 40) },
					func(d *Canvas, r Rect) {
						d.ClipRoundRect(r, 8, func(l *Canvas) {
							l.FillRect(r, color.RGBA{R: 200, A: 255})
						})
					},
				), Rct(Pt(0, 0), Sz(40, 40)))
				dst.Paint(FromFuncs(
					func(cs Constraints, _ Env) Size { return Sz(20, 20) },
					func(d *Canvas, r Rect) {
						var v uint8
						reactive.Measure(func(dep reactive.LayoutSource, _ uint64) {
							d.RecordPaintRead(r, dep)
						}, func() {
							v = uint8(reactive.Get(sig) & 0xff)
						})
						d.FillRect(r, color.RGBA{G: v, A: 255})
					},
				), Rct(Pt(200, 200), Sz(20, 20)))
			},
		), Sz(240, 240))
		defer p.Close()
		p.RenderTo(img)

		p.Frame()
		if got := p.Layers(); got != 1 {
			t.Fatalf("after whole Probe frame: layers = %d, want 1", got)
		}

		// 5 paint-only partial frames: layer must NOT be evicted by EndFrame!
		for i := 1; i <= 5; i++ {
			reactive.Set(sig, i)
			p.Frame()
			if len(p.LastPaintDamage()) == 0 {
				t.Fatalf("frame %d did not run partial paint", i)
			}
		}
		if got := p.Layers(); got != 1 {
			t.Fatalf("after 5 partial Probe frames: layers = %d, want 1", got)
		}

		// Reach LayerShrink consecutive unused partial frames -> aged out via EndPartialFrame.
		for i := 6; i <= render.LayerShrink+2; i++ {
			reactive.Set(sig, i)
			p.Frame()
		}
		if got := p.Layers(); got != 0 {
			t.Fatalf("after LayerShrink unused partial Probe frames: layers = %d, want 0", got)
		}
	})
}

// --- 14. Per-frame allocation & mutex cleanups ---

func TestShortcutSnapshotVersionGating(t *testing.T) {
	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(*Canvas, Rect) {})
	}, Sz(128, 128))
	defer p.Close()

	p.Step(0)
	s1 := p.ShortcutSnapshot()
	if s1 != emptyShortcutSnapshot {
		t.Fatalf("expected emptyShortcutSnapshot singleton when no shortcuts")
	}

	// Steady-state whole repaint reuses exact same snapshot pointer.
	p.w.Repaint()
	p.Step(16 * time.Millisecond)
	if s2 := p.ShortcutSnapshot(); s2 != s1 {
		t.Fatalf("expected unchanged snapshot pointer on steady-state frame")
	}

	// Adding a shortcut publishes a new snapshot.
	h := p.w.Shortcut("cmd+k", func() {})
	p.w.Repaint()
	p.Step(16 * time.Millisecond)
	s3 := p.ShortcutSnapshot()
	if s3 == s1 || len(s3.ModifiedChords) != 1 {
		t.Fatalf("expected new snapshot with 1 modified chord, got %+v", s3)
	}

	// Unchanged whole repaint with active shortcut reuses s3 (zero alloc).
	p.w.Repaint()
	p.Step(16 * time.Millisecond)
	if s4 := p.ShortcutSnapshot(); s4 != s3 {
		t.Fatalf("expected steady-state frame with shortcut to reuse snapshot pointer")
	}

	// Making shortcut exclusive or removing it immediately publishes a fresh snapshot.
	h.Exclusive()
	p.w.Repaint()
	p.Step(16 * time.Millisecond)
	s5 := p.ShortcutSnapshot()
	if s5 == s3 || len(s5.ExclusiveChords) != 1 {
		t.Fatalf("expected exclusive chord update, got %+v", s5)
	}

	h.Remove()
	p.w.Repaint()
	p.Step(16 * time.Millisecond)
	if s6 := p.ShortcutSnapshot(); s6 != emptyShortcutSnapshot {
		t.Fatalf("expected emptyShortcutSnapshot after removing last shortcut, got %+v", s6)
	}
}

func TestTakeRepaintsDoubleBufferZeroAlloc(t *testing.T) {
	var w Window
	r := Rct(Pt(10, 10), Sz(20, 20))
	// Warm both buffers.
	w.RepaintRect(r)
	_ = w.takeRepaints()
	w.RepaintRect(r)
	_ = w.takeRepaints()

	allocs := testing.AllocsPerRun(100, func() {
		w.repaintMu.Lock()
		w.addRepaintLocked(r, 0)
		w.repaintMu.Unlock()
		got := w.takeRepaints()
		if len(got) != 1 || got[0] != r {
			t.Fatalf("unexpected repaints: %v", got)
		}
	})
	if allocs != 0 {
		t.Fatalf("takeRepaints allocated %v times per run, want 0", allocs)
	}
}

func TestGradientDeviceZeroAlloc(t *testing.T) {
	c := &Canvas{scale: 2}
	stops := Stops(color.RGBA{R: 255, A: 255}, color.RGBA{B: 255, A: 255})
	r := Rct(Pt(0, 0), Sz(100, 50))
	for _, g := range []Gradient{
		LinearGradient(math.Pi/4, stops...),
		LinearGradientTo(1, 1, stops...).Repeat(40).Offset(12),
		RadialGradient(stops...).Repeat(20).Offset(5),
	} {
		allocs := testing.AllocsPerRun(100, func() {
			d := g.device(c, r)
			if d.StopCount != 2 {
				t.Fatalf("StopCount = %d, want 2", d.StopCount)
			}
		})
		if allocs != 0 {
			t.Fatalf("Gradient.device allocated %v times, want 0", allocs)
		}
	}
}

func TestHiddenDepthTransitionAndPanicRecovery(t *testing.T) {
	c := &Canvas{scale: 1}
	clk := &activeWorld().frame
	f := c.fs()
	f.beginPass(clk)
	defer f.endPass()
	clipped := c.Clip(Rct(Pt(0, 0), Sz(50, 50)))

	// Nested hidden widgets keep clock.hidden == 1 (only 0->1 transition increments).
	inner := FromFuncs(func(Constraints, Env) Size { return Sz(10, 10) }, func(*Canvas, Rect) {
		clk.mu.Lock()
		h := clk.hidden
		clk.mu.Unlock()
		if h != 1 || f.hiddenDepth != 2 {
			t.Fatalf("nested hidden: clock.hidden=%d hiddenDepth=%d, want 1 and 2", h, f.hiddenDepth)
		}
	})
	outer := FromFuncs(func(Constraints, Env) Size { return Sz(10, 10) }, func(dst *Canvas, r Rect) {
		dst.Paint(inner, r)
	})
	clipped.Paint(outer, Rct(Pt(100, 100), Sz(10, 10)))
	clk.mu.Lock()
	afterNormal := clk.hidden
	clk.mu.Unlock()
	if afterNormal != 0 || f.hiddenDepth != 0 {
		t.Fatalf("after normal hidden paint: clock.hidden=%d hiddenDepth=%d, want 0", afterNormal, f.hiddenDepth)
	}

	// Panic inside nested hidden widget unwinds both hiddenDepth and clock.hidden cleanly.
	panicker := FromFuncs(func(Constraints, Env) Size { return Sz(10, 10) }, func(*Canvas, Rect) {
		panic("hidden boom")
	})
	wrapper := FromFuncs(func(Constraints, Env) Size { return Sz(10, 10) }, func(dst *Canvas, r Rect) {
		dst.Paint(panicker, r)
	})
	func() {
		defer func() { _ = recover() }()
		clipped.Paint(wrapper, Rct(Pt(100, 100), Sz(10, 10)))
	}()
	clk.mu.Lock()
	afterPanic := clk.hidden
	clk.mu.Unlock()
	if afterPanic != 0 || f.hiddenDepth != 0 {
		t.Fatalf("after panicked hidden paint: clock.hidden=%d hiddenDepth=%d, want 0", afterPanic, f.hiddenDepth)
	}
}

func TestEnvBloomMaskProvideAndLayoutEnvCaching(t *testing.T) {
	k1 := NewEnvKey[int]("bloom1")
	k2 := NewEnvKey[string]("bloom2")
	kAbsent := NewEnvKey[float64]("bloomAbsent")
	w := activeWorld()
	env := Env{w: w, rev: nextRev()}.With(k1, 42).With(k2, "ok")

	if v, ok := env.Get(k1); !ok || v != 42 {
		t.Fatalf("Get(k1) = %v, %v", v, ok)
	}
	if v, ok := env.Get(k2); !ok || v != "ok" {
		t.Fatalf("Get(k2) = %v, %v", v, ok)
	}
	if _, ok := env.Get(kAbsent); ok {
		t.Fatal("expected kAbsent missing")
	}

	// Provide caches (lastInRev, lastOut) without re-invoking envMemo on repeated layouts.
	pw := Provide(k1, 99, sized(10, 10))
	pw.Layout(Loose(Sz(100, 100)), env)
	firstOut := pw.env
	pw.Layout(Loose(Sz(100, 100)), env)
	if pw.env.rev != firstOut.rev {
		t.Fatalf("Provide did not reuse cached rev: %d vs %d", pw.env.rev, firstOut.rev)
	}

	// WithEnv is NOT cached (arbitrary closure can read external state).
	calls := 0
	we := WithEnv(func(e Env) Env {
		calls++
		return e.With(k1, calls)
	}, sized(10, 10))
	we.Layout(Loose(Sz(100, 100)), env)
	we.Layout(Loose(Sz(100, 100)), env)
	if calls != 2 {
		t.Fatalf("WithEnv calls = %d, want 2", calls)
	}

	// frameLoop.layoutEnv() caches across repeated calls and invalidates on SetEnv/ReducedMotion/DecorativePaused.
	p := NewProbe(sized(10, 10), Sz(100, 100))
	defer p.Close()
	p.Frame()
	eA := p.layoutEnv()
	eB := p.layoutEnv()
	if eA.rev != eB.rev {
		t.Fatalf("layoutEnv rev drifted: %d vs %d", eA.rev, eB.rev)
	}
	p.SetReducedMotion(true)
	eC := p.layoutEnv()
	if !eC.ReducedMotion() || eC.rev == eA.rev {
		t.Fatalf("layoutEnv did not invalidate on ReducedMotion change")
	}
	p.SetEnv(Env{}.With(k2, "updated"))
	eD := p.layoutEnv()
	if v, ok := eD.Get(k2); !ok || v != "updated" {
		t.Fatalf("layoutEnv did not invalidate on SetEnv: %q, %v", v, ok)
	}
}

func TestIsHashableAutoKeyAndPointers(t *testing.T) {
	rt := reactive.NewRuntime()
	var ak any
	dispose := rt.RootWith(new(int), func() {
		ak = reactive.AutoID()
	})
	defer dispose()
	if ak == nil || !isHashable(ak) {
		t.Fatalf("expected autoKey to be hashable: %#v", ak)
	}
	ptr := new(int)
	if !isHashable(ptr) {
		t.Fatal("expected pointer to be hashable")
	}
	// Non-hashable root inside autoKey must still be detected accurately.
	var badAK any
	dispose2 := rt.RootWith([]int{1, 2}, func() {
		badAK = reactive.AutoID()
	})
	defer dispose2()
	if isHashable(badAK) {
		t.Fatalf("expected autoKey with slice root to be non-hashable: %#v", badAK)
	}
}

type benchKeyHandler struct {
	id      int
	tabStop bool
}

func (h *benchKeyHandler) HandleKey(KeyEvent) {}
func (h *benchKeyHandler) TabStop() bool      { return h.tabStop }

func TestRegionOfLazyMapAndMoveFocusZeroAlloc(t *testing.T) {
	const n = 64
	handlers := make([]*benchKeyHandler, n)
	regions := make([]hitRegion, n)
	for i := range n {
		handlers[i] = &benchKeyHandler{id: i, tabStop: i%2 == 0}
		regions[i] = hitRegion{
			rect: Rct(Pt(0, float64(i*10)), Sz(100, 10)),
			key:  handlers[i],
		}
	}
	// Duplicate handler[4] at the end so topmost check is exercised.
	regions = append(regions, hitRegion{
		rect: Rct(Pt(0, 999), Sz(100, 10)),
		key:  handlers[4],
	})

	var in inputState
	in.setRegions(regions, nil, regionIndex{scopeAt: -1})

	// Lookup builds lazy keyMap and finds topmost region for handlers[4].
	r := in.regionOf(handlers[4], true)
	if r == nil || r.rect.Origin.Y != 999 {
		t.Fatalf("regionOf(handlers[4]) = %+v, want topmost at Y=999", r)
	}
	if !in.ix.keyMapReady {
		t.Fatal("expected keyMapReady=true for len(regions) > 32")
	}
	if got := in.regionOf(&benchKeyHandler{id: 999}, true); got != nil {
		t.Fatalf("expected nil for absent handler, got %+v", got)
	}

	// moveFocus steps forward/backward through TabStop regions with 0 allocs.
	in.focus(&in.regions[0], false)
	allocs := testing.AllocsPerRun(100, func() {
		in.moveFocus(1)
		in.moveFocus(-1)
	})
	if allocs != 0 {
		t.Fatalf("moveFocus allocated %v times, want 0", allocs)
	}
	if in.focused == nil || in.focused.key != handlers[0] {
		t.Fatalf("after Tab then Shift+Tab, focused = %+v, want handlers[0]", in.focused)
	}
}

// --- 12. Per-frame 0-alloc & core struct layout regressions ---

func TestSettleAllocatesNothing(t *testing.T) {
	p := NewWindowProbe(func() Widget { return sized(10, 10) }, Sz(64, 64))
	defer p.Close()
	p.Step(0)
	w := p.w
	if err := w.settle(Sz(64, 64)); err != nil {
		t.Fatalf("settle failed: %v", err)
	}
	allocs := testing.AllocsPerRun(100, func() {
		if err := w.settle(Sz(64, 64)); err != nil {
			t.Fatalf("settle failed: %v", err)
		}
	})
	if allocs != 0 {
		t.Fatalf("settle allocated %v times/call, want 0", allocs)
	}
}

func TestWindowFrameSkippedAllocatesNothing(t *testing.T) {
	p := NewWindowProbe(func() Widget { return sized(10, 10) }, Sz(64, 64))
	defer p.Close()
	p.Step(0)
	if fr := p.Step(16 * time.Millisecond); fr.Painted != FrameSkipped {
		t.Fatalf("got %v, want FrameSkipped", fr.Painted)
	}
	allocs, where := allocsPerRun(100, func() {
		fr := p.Step(16 * time.Millisecond)
		if fr.Painted != FrameSkipped {
			t.Fatalf("got %v, want FrameSkipped", fr.Painted)
		}
	})
	if allocs != 0 {
		t.Fatalf("skipped WindowProbe.Step allocated %v times/frame, want 0\n%s", allocs, where)
	}
}

func TestTakeInputSmallTouchesAllocatesNothing(t *testing.T) {
	p := NewWindowProbe(func() Widget { return sized(10, 10) }, Sz(64, 64))
	defer p.Close()
	p.Step(0)
	w := p.w
	w.touches = map[ggwd.TouchID]Point{
		3: Pt(10, 20),
		1: Pt(5, 5),
		2: Pt(8, 9),
	}
	// Prime touch state so takeInput stays in active touch tracking (no down/up slice).
	_ = w.takeInput()
	allocs := testing.AllocsPerRun(100, func() {
		f := w.takeInput()
		if !f.touch {
			t.Fatal("expected active touch frame")
		}
	})
	if allocs != 0 {
		t.Fatalf("takeInput with 3 active touches allocated %v times, want 0", allocs)
	}
}

func TestPartialDamageMergeAllocatesNothing(t *testing.T) {
	p := NewWindowProbe(func() Widget { return sized(10, 10) }, Sz(200, 200))
	defer p.Close()
	p.Step(0)
	w := p.w
	window := Rct(Point{}, Sz(200, 200))
	asked := []Rect{Rct(Pt(10, 10), Sz(20, 20)), Rct(Pt(100, 100), Sz(15, 15))}
	w.canvas.fs().logical = window.Size
	w.canvas.fs().motion = append(w.canvas.fs().motion[:0], Rct(Pt(50, 50), Sz(12, 12)))
	// Warm scratch buffers.
	w.noteMotion(p.screen)
	if _, why := w.partialRegions(true, asked, window); why != "" {
		t.Fatalf("partialRegions refused: %s", why)
	}
	allocs := testing.AllocsPerRun(100, func() {
		w.noteMotion(p.screen)
		damage, why := w.partialRegions(true, asked, window)
		if why != "" || len(damage) == 0 {
			t.Fatalf("partialRegions: damage=%v why=%q", damage, why)
		}
	})
	if allocs != 0 {
		t.Fatalf("noteMotion+partialRegions allocated %v times, want 0", allocs)
	}
}

func TestTrackedViewportReadSharedAcrossPersistentCopies(t *testing.T) {
	w := activeWorld()
	vpKey := NewEnvKey[benchViewport]("vp-shared")
	k1 := NewEnvKey[int]("k1")
	base := Env{w: w, rev: nextRev()}.With(k1, 1)
	e1 := base.With(vpKey, benchViewport(1))
	e2 := base.With(vpKey, benchViewport(2))
	// Override k1 below e1 so withEnvValue copies the envNode chain containing vpKey.
	child1 := e1.With(k1, 2)
	child2 := e2.With(k1, 2)
	if !child1.onlyUnreadViewportChanged(child2) {
		t.Fatal("expected unread viewport change across persistent copies")
	}
	// Reading vpKey on child1 must mark the shared trackedViewport read on e1 too.
	if v, ok := child1.Get(vpKey); !ok || v != 1 {
		t.Fatalf("child1.Get(vpKey) = (%v, %v), want (1, true)", v, ok)
	}
	if e1.onlyUnreadViewportChanged(e2) {
		t.Fatal("reading viewport through persistent copy must invalidate parent unread status")
	}
	if child1.onlyUnreadViewportChanged(child2) {
		t.Fatal("reading viewport must make onlyUnreadViewportChanged return false")
	}
}

func typePtrData(t reflect.Type) uintptr {
	ptrSize := unsafe.Sizeof(uintptr(0))
	switch t.Kind() {
	case reflect.Pointer, reflect.UnsafePointer, reflect.Chan, reflect.Map, reflect.Func:
		return ptrSize
	case reflect.Interface:
		return 2 * ptrSize
	case reflect.String, reflect.Slice:
		return ptrSize
	case reflect.Array:
		if t.Len() == 0 {
			return 0
		}
		if elem := typePtrData(t.Elem()); elem > 0 {
			return uintptr(t.Len()-1)*t.Elem().Size() + elem
		}
		return 0
	case reflect.Struct:
		var maxEnd uintptr
		for i := range t.NumField() {
			f := t.Field(i)
			if fp := typePtrData(f.Type); fp > 0 {
				if end := f.Offset + fp; end > maxEnd {
					maxEnd = end
				}
			}
		}
		return maxEnd
	default:
		return 0
	}
}

func TestCoreStructSizesAndPtrData(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) != 8 {
		t.Skip("64-bit layout expectations")
	}
	cases := []struct {
		name       string
		typ        reflect.Type
		maxSize    uintptr
		maxPtrData uintptr
	}{
		{"envTable", reflect.TypeFor[envTable](), 48, 16},
		{"TextStyle", reflect.TypeFor[TextStyle](), 64, 24},
		{"Env", reflect.TypeFor[Env](), 104, 48},
		{"Canvas", reflect.TypeFor[Canvas](), 200, 80},
		{"CachedWidget", reflect.TypeFor[CachedWidget](), 344, 160},
		{"hitRegion", reflect.TypeFor[hitRegion](), 320, 120},
	}
	for _, tc := range cases {
		sz := tc.typ.Size()
		pd := typePtrData(tc.typ)
		t.Logf("%s: size=%d ptrdata=%d", tc.name, sz, pd)
		if sz > tc.maxSize {
			t.Errorf("%s: size=%d > max %d", tc.name, sz, tc.maxSize)
		}
		if pd > tc.maxPtrData {
			t.Errorf("%s: ptrdata=%d > max %d", tc.name, pd, tc.maxPtrData)
		}
	}
}

type bvhTestPointer struct {
	id      int
	consume bool
}

func (h *bvhTestPointer) HandlePointer(PointerEvent) bool { return h.consume }

type bvhTestDrag struct{ id int }

func (d *bvhTestDrag) DragValue() any         { return d.id }
func (d *bvhTestDrag) DragMoved(Point, Point) {}
func (d *bvhTestDrag) DragEnded(bool)         {}

// TestHitRegionBVHEquivalence verifies that the lazy OrderedIndex BVH over
// inputState.regions produces identical topmost results to brute-force reverse
// scanning across overlapping rects, HitReach, pass-through handlers, focus
// scopes, cursors, drag sources, empty rects, and exact half-open boundaries.
func TestHitRegionBVHEquivalence(t *testing.T) {
	const n = 220
	scopeA := &focusScope{owner: "A"}
	regions := make([]hitRegion, n)
	for i := range n {
		col := i % 15
		row := i / 15
		r := Rct(Pt(float64(col*16), float64(row*14)), Sz(20, 18)) // intentionally overlapping neighbors
		reg := hitRegion{rect: r, full: r}
		switch {
		case i%17 == 0:
			// Empty rect with non-empty reach.
			reg.rect = Rect{}
			reg.reach = Rct(Pt(float64(col*16)-4, float64(row*14)-4), Sz(10, 10))
			reg.pointer = &bvhTestPointer{id: i, consume: true}
		case i%19 == 0:
			// Completely empty region.
			reg.rect = Rect{}
			reg.pointer = &bvhTestPointer{id: i, consume: true}
		case i%3 == 0:
			// Pass-through pointer handler: BVH must continue to lower regions.
			reg.pointer = &bvhTestPointer{id: i, consume: false}
		default:
			reg.pointer = &bvhTestPointer{id: i, consume: true}
		}
		if i%5 == 0 {
			reg.reach = r.Grow(3)
		}
		if i%7 == 0 {
			reg.key = &benchKeyHandler{id: i, tabStop: true}
			if i%14 == 0 {
				reg.scope = scopeA
			}
		}
		if i%6 == 0 {
			reg.shaped = true
			reg.cursor = CursorShape(i%5 + 1)
		}
		if i%11 == 0 {
			reg.drag = &bvhTestDrag{id: i}
		}
		regions[i] = reg
	}

	var in inputState
	in.setRegions(regions, nil, regionIndex{scopeAt: -1, cursors: true})

	// Brute-force oracle functions matching pre-BVH reverse linear scans.
	oracleSend := func(p Point) int32 {
		for i := int32(len(regions)) - 1; i >= 0; i-- {
			r := &regions[i]
			if r.pointer != nil && r.contains(p) && r.pointer.HandlePointer(PointerEvent{Kind: PointerMove, Pos: p}) {
				return i
			}
		}
		return -1
	}
	oracleFocus := func(p Point, blocker int32) *hitRegion {
		scope := in.activeScope()
		for i := len(regions) - 1; i >= 0; i-- {
			r := &regions[i]
			if r.key == nil || !r.contains(p) || !r.inScope(scope) {
				continue
			}
			if blocker >= 0 && int32(i) < blocker && !in.isAncestorOf(int32(i), blocker) {
				continue
			}
			return r
		}
		return nil
	}
	oracleCursor := func(p Point) CursorShape {
		for i := len(regions) - 1; i >= 0; i-- {
			if r := &regions[i]; r.shaped && r.contains(p) {
				return r.cursor
			}
		}
		return CursorShapeDefault
	}
	oracleDrag := func(p Point) Draggable {
		for i := len(regions) - 1; i >= 0; i-- {
			if r := &regions[i]; r.drag != nil && r.contains(p) {
				return r.drag
			}
		}
		return nil
	}

	// Sweep a dense grid of query points including exact edges, negative coords, and misses.
	for y := -6; y <= 240; y += 7 {
		for x := -6; x <= 260; x += 8 {
			p := Pt(float64(x), float64(y))
			if got, want := in.sendAt(PointerEvent{Kind: PointerMove, Pos: p}), oracleSend(p); got != want {
				t.Fatalf("sendAt(%v) = %d, want %d", p, got, want)
			}
			if got, want := in.focusTargetAt(p, -1), oracleFocus(p, -1); got != want {
				t.Fatalf("focusTargetAt(%v) = %p, want %p", p, got, want)
			}
			in.updateCursor(p)
			if want := oracleCursor(p); in.cursor != want {
				t.Fatalf("updateCursor(%v) = %v, want %v", p, in.cursor, want)
			}
			in.drag = nil
			in.pressDrag(p, nil)
			var gotDrag Draggable
			if in.drag != nil {
				gotDrag = in.drag.candidate.drag
			}
			if want := oracleDrag(p); gotDrag != want {
				t.Fatalf("pressDrag(%v) = %v, want %v", p, gotDrag, want)
			}
		}
	}

	// Verify 0 allocations on warm BVH queries.
	warmPt := Pt(64, 56)
	if allocs := testing.AllocsPerRun(50, func() {
		_ = in.sendAt(PointerEvent{Kind: PointerMove, Pos: warmPt})
		_ = in.focusTargetAt(warmPt, -1)
		in.cursorCacheValid = false
		in.updateCursor(warmPt)
	}); allocs != 0 {
		t.Fatalf("warm hit-region BVH queries allocated %v times, want 0", allocs)
	}
}

// --- 13. Batch A: Env boxing, freeWriter cache, CoW listeners, Peek, GC retention ---

//go:noinline
func testInvokeFreeWriter() uintptr { return freeWriter() }

//go:noinline
func testInvokeFreeWriterOuter() uintptr { return testInvokeFreeWriter() }

func TestBatchAZeroAllocFastPaths(t *testing.T) {
	// 1. Env.With lastKey hit for non-pointer comparable values (float64/bool/int)
	// must avoid boxing into xutil.Same.
	kFloat := NewEnvKey[float64]("batchA-float")
	kBool := NewEnvKey[bool]("batchA-bool")
	base := Env{w: activeWorld(), rev: nextRev()}.With(kFloat, 1.5).With(kBool, true)
	if allocs := testing.AllocsPerRun(100, func() {
		e := base.With(kBool, true)
		if e.rev != base.rev {
			t.Fatal("expected same Env rev on unchanged lastKey")
		}
	}); allocs != 0 {
		t.Fatalf("Env.With unchanged bool lastKey allocated %v times, want 0", allocs)
	}
	baseFloat := Env{w: activeWorld(), rev: nextRev()}.With(kFloat, 3.25)
	if allocs := testing.AllocsPerRun(100, func() {
		e := baseFloat.With(kFloat, 3.25)
		if e.rev != baseFloat.rev {
			t.Fatal("expected same Env rev on unchanged float64 lastKey")
		}
	}); allocs != 0 {
		t.Fatalf("Env.With unchanged float64 lastKey allocated %v times, want 0", allocs)
	}

	// 2. Env.WithTextReplaced lastKey memo hit must allocate 0.
	ts := TextStyle{Size: 16, LineHeight: 1.4}
	envTS := Env{w: activeWorld(), rev: nextRev()}.WithTextReplaced(ts)
	if allocs := testing.AllocsPerRun(100, func() {
		e := envTS.WithTextReplaced(ts)
		if e.rev != envTS.rev {
			t.Fatal("expected same Env rev on unchanged WithTextReplaced")
		}
	}); allocs != 0 {
		t.Fatalf("Env.WithTextReplaced memo hit allocated %v times, want 0", allocs)
	}

	// 3. freeWriter() warm PC cache hit must allocate 0 and return stable PC.
	warmPC := testInvokeFreeWriterOuter()
	if warmPC == 0 {
		t.Fatal("freeWriter() returned 0")
	}
	if allocs := testing.AllocsPerRun(100, func() {
		if got := testInvokeFreeWriterOuter(); got != warmPC {
			t.Fatalf("freeWriter() = %#x, want %#x", got, warmPC)
		}
	}); allocs != 0 {
		t.Fatalf("warm freeWriter() allocated %v times, want 0", allocs)
	}

	// 4. listenerList.snapshot() must allocate 0 and return current slice.
	var list listenerList[func()]
	cancel := list.add(func() {})
	defer cancel()
	if allocs := testing.AllocsPerRun(100, func() {
		if len(list.snapshot()) != 1 {
			t.Fatal("expected 1 listener")
		}
	}); allocs != 0 {
		t.Fatalf("listenerList.snapshot() allocated %v times, want 0", allocs)
	}

	// 5. UI.Peek under reactive.Measure must allocate 0.
	s := State(42)
	withUI(nil, nil, func(u UI) {
		reactive.Measure(func(reactive.LayoutSource, uint64) {}, func() {
			if allocs := testing.AllocsPerRun(100, func() {
				if got := u.Peek(s); got != 42 {
					t.Fatalf("UI.Peek = %d, want 42", got)
				}
			}); allocs != 0 {
				t.Fatalf("UI.Peek under Measure allocated %v times, want 0", allocs)
			}
		})
	})
}

type gcRetainWidget struct {
	widgetseal.Impl
	sentinel *[64]byte
}

func (g *gcRetainWidget) Layout(Constraints, Env) Size { return Sz(10, 10) }
func (g *gcRetainWidget) Paint(*Canvas, Rect)          {}

func TestBatchAGCRetentionCleared(t *testing.T) {
	var wpPointer weak.Pointer[[64]byte]
	var wpSpace weak.Pointer[paintSpace]
	var view inputView
	var motion motionState
	func() {
		s1 := new([64]byte)
		sp := new(paintSpace)
		wpPointer = weak.Make(s1)
		wpSpace = weak.Make(sp)
		view.pointerAt = append(view.pointerAt, pointerReader{
			at: Rct(Point{}, Sz(10, 10)),
			w:  &gcRetainWidget{sentinel: s1},
		})
		var ps paintScope
		ps.pointer.within(sp, Rct(Point{}, Sz(10, 10)))
		motion.scopes = append(motion.scopes, ps)
		motion.scopes = motion.scopes[:0] // popped before startMotion, still in cap(scopes)
		var in inputState
		view.take(&in)
		motion.startMotion()
	}()
	for range 6 {
		runtime.GC()
		if wpPointer.Value() == nil && wpSpace.Value() == nil {
			break
		}
	}
	if wpPointer.Value() != nil {
		t.Fatal("inputView.take retained Widget reference in pointerAt backing array")
	}
	if wpSpace.Value() != nil {
		t.Fatal("motionState.startMotion retained paintSpace reference in scopes backing array")
	}
	runtime.KeepAlive(&view)
	runtime.KeepAlive(&motion)
}
