package ggui

import (
	"image/color"
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
)

// --- 1. Canvas.into & widgetCaller ---

func BenchmarkCanvasIntoOffloadEnabled(b *testing.B) {
	c := &Canvas{}
	f := c.fs()
	f.offloadEnabled = true
	// Warm canvasPool.
	f.resetCanvases()
	_ = c.into(nil)

	b.ReportAllocs()
	for b.Loop() {
		f.resetCanvases()
		_ = c.into(nil)
	}
}

func BenchmarkWidgetCaller(b *testing.B) {
	b.ReportAllocs()
	var sink uintptr
	for b.Loop() {
		sink ^= widgetCaller()
	}
	if sink == 1 {
		b.Fatal("unreachable")
	}
}

// --- 2. frameState.adopt unchanged frame ---

type benchAdopter struct {
	id      int
	adopted int
}

func (a *benchAdopter) HandlePointer(PointerEvent) bool { return false }
func (a *benchAdopter) HandleKey(KeyEvent)              {}
func (a *benchAdopter) Adopt(any)                       { a.adopted++ }

func BenchmarkFrameStateAdoptUnchanged(b *testing.B) {
	const n = 200
	handlers := make([]*benchAdopter, n)
	prev := make([]hitRegion, n)
	for i := range n {
		h := &benchAdopter{id: i}
		handlers[i] = h
		prev[i] = hitRegion{
			rect:    Rct(Pt(0, float64(i*10)), Sz(100, 10)),
			pointer: h,
			key:     h,
		}
	}
	var f frameState
	f.prev = prev
	f.hits = make([]hitRegion, 0, n)

	b.ReportAllocs()
	for b.Loop() {
		f.adoptIndex.reset()
		f.hits = f.hits[:0]
		for i := range n {
			h := hitRegion{
				rect:    Rct(Pt(0, float64(i*10)), Sz(100, 10)),
				pointer: handlers[i],
				key:     handlers[i],
			}
			f.adopt(&h)
			f.hits = append(f.hits, h)
		}
	}
}

// --- 3. frameLoop.recordPaintDep & checkPaintDeps ---

func BenchmarkRecordPaintDep(b *testing.B) {
	const n = 200
	sources := make([]*StateValue[int], n)
	rects := make([]Rect, n)
	for i := range n {
		sources[i] = State(i)
		rects[i] = Rct(Pt(float64(i*10), 0), Sz(8, 8))
	}
	var l frameLoop

	b.ReportAllocs()
	for b.Loop() {
		clear(l.paintDeps)
		l.paintDeps = l.paintDeps[:0]
		l.resetPaintDepIndex()
		for i := range n {
			l.recordPaintDep(rects[i], sources[i], uint64(i), true)
		}
		// Duplicate pass simulating multiple reads of the same bounds/sources.
		for i := range n {
			l.recordPaintDep(rects[i], sources[i], uint64(i), true)
		}
	}
}

func BenchmarkCheckPaintDeps(b *testing.B) {
	const n = 200
	sources := make([]*StateValue[int], n)
	var l frameLoop
	for i := range n {
		sources[i] = State(i)
		l.recordPaintDep(Rct(Pt(float64(i*10), 0), Sz(8, 8)), sources[i], 999, true)
	}

	b.ReportAllocs()
	for b.Loop() {
		l.paintDirty = false
		l.paintDamages = l.paintDamages[:0]
		if !l.checkPaintDeps() {
			b.Fatal("expected dirty paint deps")
		}
	}
}

// --- 4. CachedWidget.inputsEqual & Env.onlyUnreadViewportChanged & WithTextReplaced ---

type benchRowContainer struct {
	widgetseal.Impl
	kids []Widget
}

func (r *benchRowContainer) Layout(cs Constraints, env Env) Size {
	for _, k := range r.kids {
		MeasureWidget(k, cs, env)
	}
	return cs.Constrain(Sz(100, 100))
}

func (r *benchRowContainer) Paint(dst *Canvas, rect Rect) {
	for _, k := range r.kids {
		dst.Paint(k, rect)
	}
}

func BenchmarkCachedWidgetInputsEqualDeep(b *testing.B) {
	// Build a tree of depth 16 with 8 cached siblings per level; 1 leaf signal changes.
	const depth = 16
	const width = 8
	leafSig := State(0)
	var staticSigs []*StateValue[int]

	var buildLevel func(d int) Widget
	buildLevel = func(d int) Widget {
		if d == 0 {
			return Cached(FromFuncs(func(cs Constraints, _ Env) Size {
				_ = reactive.Get(leafSig)
				return cs.Constrain(Sz(10, 10))
			}, func(*Canvas, Rect) {}))
		}
		kids := make([]Widget, width)
		for i := 0; i < width-1; i++ {
			s := State(i)
			staticSigs = append(staticSigs, s)
			kids[i] = Cached(FromFuncs(func(cs Constraints, _ Env) Size {
				_ = reactive.Get(s)
				return cs.Constrain(Sz(10, 10))
			}, func(*Canvas, Rect) {}))
		}
		kids[width-1] = buildLevel(d - 1)
		return Cached(&benchRowContainer{kids: kids})
	}

	root := buildLevel(depth).(*CachedWidget)
	env := Env{w: activeWorld(), rev: nextRev()}
	cs := Tight(Sz(200, 200))
	root.Layout(cs, env)

	b.ReportAllocs()
	step := 0
	for b.Loop() {
		step++
		reactive.Set(leafSig, step)
		// Simulate paintOnlyChange checking rootCache followed by layout pass.
		_ = root.inputsEqual()
		root.Layout(cs, env)
	}
	_ = staticSigs
}

type benchViewport int

func (benchViewport) GGUIViewport(widgetseal.Token) {}

func BenchmarkEnvOnlyUnreadViewportChanged(b *testing.B) {
	w := activeWorld()
	vpKey1 := NewEnvKey[benchViewport]("vp1")
	vpKey2 := NewEnvKey[benchViewport]("vp2")
	strKey := NewEnvKey[string]("str")
	base := Env{w: w, text: TextStyle{Size: 14, Color: color.RGBA{R: 10, G: 20, B: 30, A: 255}}, rev: nextRev()}
	base = base.With(strKey, "theme")
	e1 := base.With(vpKey1, benchViewport(1)).With(vpKey2, benchViewport(10))
	e2 := base.With(vpKey1, benchViewport(2)).With(vpKey2, benchViewport(20))

	b.ReportAllocs()
	for b.Loop() {
		if !e1.onlyUnreadViewportChanged(e2) {
			b.Fatal("expected unread viewport change")
		}
	}
}

func BenchmarkEnvWithTextReplacedSame(b *testing.B) {
	w := activeWorld()
	st := TextStyle{Size: 14, LineHeight: 1.4, Color: color.RGBA{R: 255, G: 128, B: 64, A: 255}}
	e := Env{w: w, text: st, rev: nextRev()}

	b.ReportAllocs()
	for b.Loop() {
		out := e.WithTextReplaced(st)
		if out.rev != e.rev {
			b.Fatal("expected same env")
		}
	}
}

// --- 5. overlapsTransform, closeScope unarmedLoops, noteCover ---

func BenchmarkOverlapsTransform(b *testing.B) {
	var f frameState
	for i := range 50 {
		f.recordTransformSpan(
			Rct(Pt(float64(i*20), 0), Sz(10, 10)),
			Rct(Pt(float64(i*20), 0), Sz(15, 15)),
		)
	}
	damage := Rct(Pt(5000, 5000), Sz(20, 20))
	query := Rct(Pt(10, 10), Sz(10, 10))

	b.ReportAllocs()
	for b.Loop() {
		f.setDamageForBench(damage)
		hit := false
		for range 500 {
			if f.overlapsTransform(query, damage) {
				hit = true
			}
		}
		if hit {
			b.Fatal("unexpected overlap")
		}
	}
}

func BenchmarkCloseScopeWithArmedLoops(b *testing.B) {
	c := &Canvas{}
	f := c.fs()
	for i := range 16 {
		f.loopWatches = append(f.loopWatches, loopWatch{
			id:         uint64(i + 1),
			rect:       Rct(Pt(float64(i*20), 0), Sz(10, 10)),
			ownerScope: 0,
			armed:      true,
		})
	}
	w := sized(10, 10)
	r := Rct(Pt(0, 0), Sz(10, 10))

	b.ReportAllocs()
	for b.Loop() {
		for range 500 {
			f.openScopeAt(c, r, r, 0)
			f.closeScope(w, 0)
		}
	}
}

func BenchmarkNoteCoverNativeSlot(b *testing.B) {
	c := &Canvas{}
	f := c.fs()
	f.logical = Sz(800, 600)
	slotRect := Rct(Pt(100, 100), Sz(400, 300))
	coverRect := Rct(Pt(150, 150), Sz(200, 150))
	innerRect := Rct(Pt(160, 160), Sz(50, 20))
	col := color.RGBA{R: 255, G: 255, B: 255, A: 255}

	b.ReportAllocs()
	for b.Loop() {
		f.nativeSlots = f.nativeSlots[:0]
		f.nativeSlots = append(f.nativeSlots, paintedNativeSlot{clip: slotRect})
		c.noteCover(coverRect, col)
		for range 200 {
			c.noteCover(innerRect, col)
		}
	}
}

// --- 6. inputState.hoverChanged ---

type benchPointerHandler struct{ id int }

func (h *benchPointerHandler) HandlePointer(PointerEvent) bool { return true }

func BenchmarkHoverChanged(b *testing.B) {
	const totalRegions = 300
	var in inputState
	regions := make([]hitRegion, totalRegions)
	handlers := make([]*benchPointerHandler, totalRegions)
	for i := range totalRegions {
		handlers[i] = &benchPointerHandler{id: i}
		regions[i] = hitRegion{
			rect:    Rct(Pt(float64(i), 0), Sz(10, 10)),
			pointer: handlers[i],
		}
	}
	in.setRegions(regions, nil, regionIndex{scopeAt: -1})

	pathA := []int32{10, 5, 2, 0}
	pathB := []int32{11, 5, 2, 0}
	in.hover.set(in.regions, pathA)

	b.ReportAllocs()
	for b.Loop() {
		in.hoverChanged(pathB, Pt(11, 5))
		in.hover.set(in.regions, pathB)
		in.hoverChanged(pathA, Pt(10, 5))
		in.hover.set(in.regions, pathA)
	}
}

// --- 7. customRegistry.disposeScope & unslotted partial-paint lookup ---

func BenchmarkCustomDisposeScope(b *testing.B) {
	const n = 500
	parent := new(int)

	b.ReportAllocs()
	for b.Loop() {
		rt := reactive.NewRuntime()
		w := worldOf(rt)
		r := w.ensureCustomReg()
		owner := &reactive.Computation{}
		for i := range n {
			k := mountKey{parent: parent, slot: i}
			cm := &customMount{world: w, key: k, scopeOwner: owner}
			r.mounts[k] = cm
			r.linkMount(cm, true)
		}
		w.disposeScope(owner)
	}
}

type benchCustomBP struct {
	id uint64
}

func (b benchCustomBP) blueprintID() uint64             { return b.id }
func (b benchCustomBP) blueprintKey() any               { return nil }
func (b benchCustomBP) blueprintFuncPC() uintptr        { return 0 }
func (b benchCustomBP) blueprintNodeType() reflect.Type { return nil }
func (b benchCustomBP) instantiate(*Mount) CustomNode   { return nil }

func BenchmarkCustomResolvePartialPaint(b *testing.B) {
	rt := reactive.NewRuntime()
	w := worldOf(rt)
	r := w.ensureCustomReg()

	// Populate 500 mounts under unrelated parents.
	for i := range 500 {
		other := new(int)
		k := mountKey{parent: other, slot: 0, occ: i}
		cm := &customMount{world: w, key: k, bpID: uint64(1000 + i)}
		r.mounts[k] = cm
		r.linkMount(cm, true)
	}
	targetParent := &CachedWidget{}
	targetRect := Rct(Pt(40, 50), Sz(100, 30))
	tk := mountKey{parent: targetParent, slot: 0, occ: 0}
	tcm := &customMount{world: w, key: tk, bpID: 42, lastWinRect: targetRect}
	r.mounts[tk] = tcm
	r.linkMount(tcm, false)

	c := &Canvas{}
	c.fs().partial = true
	w.paintPass = paintPassToken{inPaintPass: true, paintCache: targetParent}
	bp := benchCustomBP{id: 42}

	b.ReportAllocs()
	for b.Loop() {
		cm := w.resolveCustomMountForPaint(bp, c, targetRect)
		if cm == nil || cm.bpID != 42 {
			b.Fatal("expected target custom mount")
		}
	}
}

// --- 8. Derived.getIn non-env-sensitive ---

func BenchmarkDerivedGetInNonSensitive(b *testing.B) {
	rt := reactive.NewRuntime()
	s := State(42)
	d := Derived(func(r Read) int { return r.Get(s) * 2 })
	env := Env{w: worldOf(rt), rev: nextRev()}

	// Warm up primary computation.
	withRead(env, true, func(r Read) int { return r.Get(d) })

	b.ReportAllocs()
	var sum int
	withRead(env, true, func(r Read) int {
		for b.Loop() {
			sum += r.Get(d)
		}
		return sum
	})
	if sum == 0 {
		b.Fatal("unexpected zero sum")
	}
}

// --- 9b. animator.remove ---

type benchStepper struct {
	s animSlot
}

func (b *benchStepper) step(time.Time) bool { return true }
func (b *benchStepper) active() bool        { return true }
func (b *benchStepper) slot() *animSlot     { return &b.s }

func BenchmarkAnimatorRemove(b *testing.B) {
	const n = 500
	steppers := make([]*benchStepper, n)
	for i := range n {
		steppers[i] = &benchStepper{}
	}
	var a animator

	b.ReportAllocs()
	for b.Loop() {
		for i := range n {
			steppers[i].s.index = i
			a.list = append(a.list, steppers[i])
			a.origins = append(a.origins, callStack{})
		}
		for i := range n {
			a.remove(steppers[i])
		}
	}
}

// Helpers that adapt cleanly before and after optimizations.
func (l *frameLoop) resetPaintDepIndex() {
	clear(l.paintDepIdx)
}
func (f *frameState) setDamageForBench(d Rect) {
	f.setDamage(d)
}

// --- 10. New microbenchmarks for Stage 1 core/render optimizations ---

func BenchmarkPaintOnlyChangeUnchanged(b *testing.B) {
	sig := State(0)
	p := NewProbe(FromFuncs(
		func(cs Constraints, _ Env) Size { return cs.Constrain(Sz(200, 200)) },
		func(dst *Canvas, r Rect) {
			for i := range 64 {
				dst.RecordPaintRead(Rct(Pt(float64(i*2), 0), Sz(2, 2)), sig)
			}
		},
	), Sz(200, 200))
	defer p.Close()
	p.Frame()

	b.ReportAllocs()
	for b.Loop() {
		if p.paintOnlyChange(p.size) {
			b.Fatal("unexpected paintOnlyChange")
		}
	}
}

func BenchmarkEnvLookupAbsentBloom(b *testing.B) {
	w := activeWorld()
	env := Env{w: w, rev: nextRev()}
	for i := range 12 {
		k := NewEnvKey[int]("present")
		env = env.With(k, i)
	}
	absent := NewEnvKey[string]("absent")

	b.ReportAllocs()
	for b.Loop() {
		if _, ok := env.Get(absent); ok {
			b.Fatal("unexpected hit")
		}
	}
}

func BenchmarkIsHashableAutoKey(b *testing.B) {
	rt := reactive.NewRuntime()
	var ak any
	dispose := rt.RootWith(new(int), func() { ak = reactive.AutoID() })
	defer dispose()

	b.ReportAllocs()
	for b.Loop() {
		if !isHashable(ak) {
			b.Fatal("expected hashable")
		}
	}
}

func BenchmarkRegionOfLarge(b *testing.B) {
	const n = 500
	handlers := make([]*benchKeyHandler, n)
	regions := make([]hitRegion, n)
	for i := range n {
		handlers[i] = &benchKeyHandler{id: i, tabStop: true}
		regions[i] = hitRegion{
			rect: Rct(Pt(0, float64(i*10)), Sz(100, 10)),
			key:  handlers[i],
		}
	}
	var in inputState
	in.setRegions(regions, nil, regionIndex{scopeAt: -1})

	b.ReportAllocs()
	i := 0
	for b.Loop() {
		h := handlers[i%n]
		if in.regionOf(h, true) == nil {
			b.Fatal("missing handler")
		}
		i++
	}
}

func BenchmarkMoveFocus(b *testing.B) {
	const n = 100
	regions := make([]hitRegion, n)
	for i := range n {
		regions[i] = hitRegion{
			rect: Rct(Pt(0, float64(i*10)), Sz(100, 10)),
			key:  &benchKeyHandler{id: i, tabStop: true},
		}
	}
	var in inputState
	in.setRegions(regions, nil, regionIndex{scopeAt: -1})
	in.focus(&in.regions[0], false)

	b.ReportAllocs()
	for b.Loop() {
		in.moveFocus(1)
	}
}

func BenchmarkCanvasClipRecyclable(b *testing.B) {
	img := ggfx.NewImage(400, 400)
	defer img.Deallocate()
	c := &Canvas{Image: img, scale: 1}
	f := c.fs()
	full := Rct(Pt(0, 0), Sz(400, 400))
	sub := Rct(Pt(10, 10), Sz(100, 100))

	b.ReportAllocs()
	for b.Loop() {
		f.beginPass(nil)
		_ = c.Clip(full)
		_ = c.Clip(sub)
		f.endPass()
	}
}

func BenchmarkGradientDevice(b *testing.B) {
	c := &Canvas{scale: 2}
	g := LinearGradient(math.Pi/4, Stops(color.RGBA{R: 255, A: 255}, color.RGBA{G: 128, A: 255}, color.RGBA{B: 255, A: 255})...)
	r := Rct(Pt(0, 0), Sz(200, 100))

	b.ReportAllocs()
	for b.Loop() {
		d := g.device(c, r)
		if d.StopCount != 3 {
			b.Fatal("unexpected stops")
		}
	}
}

// --- 11. Spatial hit-testing benchmarks ---

func makeGridHitRegions(n int) []hitRegion {
	cols := max(int(math.Sqrt(float64(n))), 1)
	regions := make([]hitRegion, n)
	for i := range n {
		col := i % cols
		row := i / cols
		r := Rct(Pt(float64(col*24), float64(row*20)), Sz(20, 16))
		h := &benchPointerHandler{id: i}
		reg := hitRegion{
			rect:    r,
			full:    r,
			pointer: h,
		}
		if i%10 == 0 {
			reg.key = &benchKeyHandler{id: i, tabStop: true}
		}
		if i%10 == 5 {
			reg.shaped = true
			reg.cursor = CursorShapePointer
		}
		regions[i] = reg
	}
	return regions
}

func BenchmarkHitTestSendAt(b *testing.B) {
	for _, n := range []int{32, 128, 512, 2048} {
		regions := makeGridHitRegions(n)
		cols := max(int(math.Sqrt(float64(n))), 1)
		pts := make([]Point, 64)
		for i := range pts {
			idx := (i * 37) % n
			col := idx % cols
			row := idx / cols
			pts[i] = Pt(float64(col*24)+10, float64(row*20)+8)
		}
		b.Run(benchSizeName(n), func(b *testing.B) {
			var in inputState
			in.setRegions(regions, nil, regionIndex{scopeAt: -1, cursors: true})
			// Warm past the adaptive BVH threshold so steady-state query cost is isolated.
			for range regionBVHMinQueries {
				_ = in.sendAt(PointerEvent{Kind: PointerMove, Pos: pts[0]})
			}
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				ev := PointerEvent{Kind: PointerMove, Pos: pts[i&63]}
				if in.sendAt(ev) < 0 {
					b.Fatal("expected hit")
				}
				i++
			}
		})
	}
}

func BenchmarkHitTestFocusTargetAt(b *testing.B) {
	for _, n := range []int{128, 512, 2048} {
		regions := makeGridHitRegions(n)
		cols := max(int(math.Sqrt(float64(n))), 1)
		pts := make([]Point, 64)
		for i := range pts {
			idx := ((i * 37) % (n / 10)) * 10
			col := idx % cols
			row := idx / cols
			pts[i] = Pt(float64(col*24)+10, float64(row*20)+8)
		}
		b.Run(benchSizeName(n), func(b *testing.B) {
			var in inputState
			in.setRegions(regions, nil, regionIndex{scopeAt: -1, cursors: true})
			for range regionBVHMinQueries {
				_ = in.focusTargetAt(pts[0], -1)
			}
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				if in.focusTargetAt(pts[i&63], -1) == nil {
					b.Fatal("expected focus target")
				}
				i++
			}
		})
	}
}

func BenchmarkHitTestUpdateCursor(b *testing.B) {
	for _, n := range []int{128, 512, 2048} {
		regions := makeGridHitRegions(n)
		cols := max(int(math.Sqrt(float64(n))), 1)
		pts := make([]Point, 64)
		for i := range pts {
			idx := (i * 37) % n
			col := idx % cols
			row := idx / cols
			pts[i] = Pt(float64(col*24)+10, float64(row*20)+8)
		}
		b.Run(benchSizeName(n), func(b *testing.B) {
			var in inputState
			in.setRegions(regions, nil, regionIndex{scopeAt: -1, cursors: true})
			for range regionBVHMinQueries {
				in.cursorCacheValid = false
				in.updateCursor(pts[0])
			}
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				in.updateCursor(pts[i&63])
				i++
			}
		})
	}
}

func BenchmarkHitTestSetRegionsAndQueryOnce(b *testing.B) {
	for _, n := range []int{128, 512, 2048} {
		regions := makeGridHitRegions(n)
		pos := Pt(10, 8) // index 0 (worst case for backwards linear scan)
		b.Run(benchSizeName(n), func(b *testing.B) {
			var in inputState
			b.ReportAllocs()
			for b.Loop() {
				in.setRegions(regions, nil, regionIndex{scopeAt: -1, cursors: true})
				if in.sendAt(PointerEvent{Kind: PointerMove, Pos: pos}) != 0 {
					b.Fatal("expected region 0")
				}
			}
		})
	}
}

func BenchmarkHitTestSetRegionsNoQuery(b *testing.B) {
	regions := makeGridHitRegions(2048)
	var in inputState
	b.ReportAllocs()
	for b.Loop() {
		in.setRegions(regions, nil, regionIndex{scopeAt: -1, cursors: true})
	}
}

func BenchmarkHitTestAdaptiveQueries(b *testing.B) {
	for _, n := range []int{128, 512, 2048} {
		regions := makeGridHitRegions(n)
		cols := max(int(math.Sqrt(float64(n))), 1)
		ptAt := func(idx int) Point {
			col := idx % cols
			row := idx / cols
			return Pt(float64(col*24)+10, float64(row*20)+8)
		}
		rotPts := make([]Point, 8)
		for i := range rotPts {
			rotPts[i] = ptAt((i * 37) % n)
		}
		patterns := []struct {
			name        string
			pos         Point
			cursorFirst bool
		}{
			{"worst", ptAt(0), false},
			{"mid", ptAt(n / 2), false},
			{"top", ptAt(n - 1), false},
			{"miss", Pt(-100, -100), false},
			{"cursor+hover", ptAt(n / 2), true},
		}
		for _, pat := range patterns {
			for _, q := range []int{0, 1, 2, 4, 8} {
				if q == 0 && pat.name != "worst" {
					continue
				}
				b.Run(benchSizeName(n)+"/"+pat.name+"/q="+benchCountName(q), func(b *testing.B) {
					var in inputState
					// Pre-allocate BVH slices once so benchmarks measure build + query cost.
					in.setRegions(regions, nil, regionIndex{scopeAt: -1, cursors: true})
					for range regionBVHMinQueries {
						_ = in.sendAt(PointerEvent{Kind: PointerMove, Pos: pat.pos})
					}
					ev := PointerEvent{Kind: PointerMove, Pos: pat.pos}
					b.ReportAllocs()
					for b.Loop() {
						in.setRegions(regions, nil, regionIndex{scopeAt: -1, cursors: true})
						if q == 0 {
							continue
						}
						if pat.cursorFirst {
							in.cursorCacheValid = false
							in.updateCursor(pat.pos)
							if q >= 2 {
								_ = in.sendAt(ev)
							}
							for k := 2; k < q; k++ {
								_ = in.sendAt(PointerEvent{Kind: PointerMove, Pos: rotPts[k]})
							}
						} else {
							for range q {
								_ = in.sendAt(ev)
							}
						}
					}
				})
			}
		}
	}
}

func benchCountName(q int) string {
	switch q {
	case 0:
		return "0"
	case 1:
		return "1"
	case 2:
		return "2"
	case 4:
		return "4"
	case 8:
		return "8"
	default:
		return "n"
	}
}

func benchSizeName(n int) string {
	switch n {
	case 32:
		return "n=32"
	case 128:
		return "n=128"
	case 512:
		return "n=512"
	case 2048:
		return "n=2048"
	default:
		return "n"
	}
}

var _ = property.Equal[int]
