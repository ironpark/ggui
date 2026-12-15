package ggui

import (
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
)

// --- Helpers for Phase 2 Engine Tests ---

type testRowNode struct {
	slots []ChildSlot
	gap   float64
	sizes []Size
}

func (r *testRowNode) Layout(lc *Layout, c Constraints) Size {
	r.sizes = r.sizes[:0]
	x := 0.0
	maxH := 0.0
	presentCount := 0
	for i, s := range r.slots {
		sz := lc.Measure(s, Loose(c.Max()))
		r.sizes = append(r.sizes, sz)
		if sz.W == 0 && sz.H == 0 && r.isSlotAbsent(lc, i) {
			lc.Place(s, Pt(x, 0))
			continue
		}
		if presentCount > 0 {
			x += r.gap
		}
		lc.Place(s, Pt(x, 0))
		x += sz.W
		if sz.H > maxH {
			maxH = sz.H
		}
		presentCount++
	}
	return c.Constrain(Sz(x, maxH))
}

func (r *testRowNode) isSlotAbsent(lc *Layout, idx int) bool {
	return lc.node.slots[idx].absent
}

func (r *testRowNode) Paint(pc *Paint) {
	for _, s := range r.slots {
		pc.Child(s)
	}
}

func testRow(gap float64, children ...Widget) Widget {
	return Custom(func(m *Mount) *testRowNode {
		n := &testRowNode{gap: gap}
		for _, ch := range children {
			n.slots = append(n.slots, m.Slot(ch))
		}
		return n
	})
}

type legacyRowWidget struct {
	widgetseal.Impl
	children []Widget
	rects    []Rect
	gap      float64
}

func (r *legacyRowWidget) Layout(c Constraints, env Env) Size {
	r.rects = r.rects[:0]
	x := 0.0
	maxH := 0.0
	for i, ch := range r.children {
		sz := MeasureWidget(ch, Loose(c.Max()), env)
		if i > 0 {
			x += r.gap
		}
		r.rects = append(r.rects, Rct(Pt(x, 0), sz))
		x += sz.W
		if sz.H > maxH {
			maxH = sz.H
		}
	}
	return c.Constrain(Sz(x, maxH))
}

func (r *legacyRowWidget) Paint(dst *Canvas, rect Rect) {
	for i, ch := range r.children {
		cr := r.rects[i]
		cr.Origin = cr.Origin.Add(rect.Origin)
		dst.Paint(ch, cr)
	}
}

func expectPanicMsg(t *testing.T, name string, fn func()) string {
	t.Helper()
	var msg string
	panicked := false
	func() {
		defer func() {
			if r := recover(); r != nil {
				panicked = true
				switch v := r.(type) {
				case string:
					msg = v
				case error:
					msg = v.Error()
				default:
					msg = "panic"
				}
			}
		}()
		fn()
	}()
	if !panicked {
		t.Fatalf("%s: expected panic, did not panic", name)
	}
	return msg
}

// --- 1. Custom & Leaf Immutable Blueprint Reuse ---

type sepNode struct {
	id     int
	clicks int
	rect   Rect
}

func (n *sepNode) Layout(lc *Layout, c Constraints) Size {
	lc.Present()
	return c.Constrain(Sz(20, 30))
}

func (n *sepNode) Paint(pc *Paint) {
	n.rect = pc.Rect()
	pc.Canvas().FillRect(pc.Rect(), color.NRGBA{R: 128, G: 128, B: 128, A: 255})
}

func TestCustomImmutableBlueprintReuse(t *testing.T) {
	t.Parallel()

	var nodes []*sepNode
	sep := Custom(func(m *Mount) *sepNode {
		n := &sepNode{id: len(nodes) + 1}
		nodes = append(nodes, n)
		m.Handle(Handlers{
			Pointer: func(_ UI, ev PointerEvent) bool {
				if ev.Kind == PointerTap {
					n.clicks++
				}
				return true
			},
		})
		return n
	})

	var leafRects []Rect
	leaf := Leaf(
		func(lc *Layout, c Constraints) Size {
			lc.Present()
			return c.Constrain(Sz(40, 30))
		},
		func(pc *Paint) {
			leafRects = append(leafRects, pc.Rect())
		},
	)

	// Place the SAME immutable blueprint values twice inside a Custom row AND legacy row.
	t.Run("CustomRow", func(t *testing.T) {
		nodes = nil
		leafRects = nil
		p := NewProbe(testRow(10, leaf, sep, leaf, sep), Sz(300, 100)).Loose()
		defer p.Close()

		p.Frame()
		if len(nodes) != 2 {
			t.Fatalf("expected 2 independent mounted sep nodes, got %d", len(nodes))
		}
		if nodes[0] == nodes[1] {
			t.Fatal("reused blueprint mounted the same node pointer twice")
		}
		if nodes[0].rect == nodes[1].rect {
			t.Fatalf("expected distinct rects for reused blueprint, both got %v", nodes[0].rect)
		}
		if nodes[0].rect.Origin.X != 50 || nodes[1].rect.Origin.X != 130 {
			t.Fatalf("unexpected sep origins: first=%v second=%v", nodes[0].rect, nodes[1].rect)
		}
		if len(leafRects) != 2 || leafRects[0] == leafRects[1] {
			t.Fatalf("expected 2 distinct leaf rects, got %v", leafRects)
		}

		// Clicking first separator mutates only first separator's state.
		p.Click(Pt(nodes[0].rect.Origin.X+5, nodes[0].rect.Origin.Y+5))
		if nodes[0].clicks != 1 || nodes[1].clicks != 0 {
			t.Fatalf("expected clicks (1, 0), got (%d, %d)", nodes[0].clicks, nodes[1].clicks)
		}

		// Subsequent frames must NOT re-mount either node.
		p.Frame()
		if len(nodes) != 2 {
			t.Fatalf("expected no re-mount on subsequent frame, got %d mounts", len(nodes))
		}
	})

	t.Run("LegacyRow", func(t *testing.T) {
		nodes = nil
		leafRects = nil
		row := &legacyRowWidget{gap: 10, children: []Widget{leaf, sep, leaf, sep}}
		p := NewProbe(row, Sz(300, 100)).Loose()
		defer p.Close()

		p.Frame()
		if len(nodes) != 2 {
			t.Fatalf("expected 2 independent mounted sep nodes in legacy row, got %d", len(nodes))
		}
		if nodes[0].rect.Origin.X != 50 || nodes[1].rect.Origin.X != 130 {
			t.Fatalf("unexpected sep origins in legacy row: first=%v second=%v", nodes[0].rect, nodes[1].rect)
		}
		p.Click(Pt(nodes[1].rect.Origin.X+5, nodes[1].rect.Origin.Y+5))
		if nodes[0].clicks != 0 || nodes[1].clicks != 1 {
			t.Fatalf("expected clicks (0, 1), got (%d, %d)", nodes[0].clicks, nodes[1].clicks)
		}
	})
}

// --- 2. Slot Validation, Constraint Enforcement, Update, and Turn Guard ---

type slotTestNode struct {
	slot       ChildSlot
	measureRaw Size
	skipPlace  bool
	skipMeas   bool
	otherSlot  ChildSlot
}

func (n *slotTestNode) Layout(lc *Layout, c Constraints) Size {
	if n.otherSlot != (ChildSlot{}) {
		return lc.Measure(n.otherSlot, c)
	}
	if !n.skipMeas {
		sz := lc.Measure(n.slot, c)
		n.measureRaw = sz
		if !n.skipPlace {
			lc.Place(n.slot, Point{})
		}
		return sz
	}
	return Size{}
}

func (n *slotTestNode) Paint(pc *Paint) {
	pc.Child(n.slot)
}

func TestCustomSlotGuardsAndConstraintClamping(t *testing.T) {
	t.Parallel()

	// Nil / typed-nil guards.
	var typedNil *ComponentWidget
	expectPanicMsg(t, "Custom(nil)", func() { Custom[*sepNode](nil) })
	expectPanicMsg(t, "Leaf(nil)", func() { Leaf(nil, nil) })
	expectPanicMsg(t, "Stable(nil)", func() { Stable(nil) })
	expectPanicMsg(t, "Stable(typed-nil)", func() { Stable(typedNil) })

	// m.Slot(nil) and m.Slot(typed-nil) panic.
	expectPanicMsg(t, "Mount.Slot(nil)", func() {
		w := Custom(func(m *Mount) *sepNode {
			m.Slot(nil)
			return &sepNode{}
		})
		p := NewProbe(w, Sz(100, 100))
		defer p.Close()
		p.Frame()
	})
	expectPanicMsg(t, "Mount.Slot(typed-nil)", func() {
		w := Custom(func(m *Mount) *sepNode {
			m.Slot(typedNil)
			return &sepNode{}
		})
		p := NewProbe(w, Sz(100, 100))
		defer p.Close()
		p.Frame()
	})

	// Zero ChildSlot{} panics in Measure, Place, Child, Update.
	expectPanicMsg(t, "Layout.Measure(zero)", func() {
		w := Leaf(func(lc *Layout, c Constraints) Size {
			return lc.Measure(ChildSlot{}, c)
		}, nil)
		p := NewProbe(w, Sz(100, 100))
		defer p.Close()
		p.Frame()
	})
	expectPanicMsg(t, "Layout.Place(zero)", func() {
		w := Leaf(func(lc *Layout, c Constraints) Size {
			lc.Place(ChildSlot{}, Point{})
			return Size{}
		}, nil)
		p := NewProbe(w, Sz(100, 100))
		defer p.Close()
		p.Frame()
	})
	expectPanicMsg(t, "Paint.Child(zero)", func() {
		w := Leaf(func(lc *Layout, c Constraints) Size {
			lc.Present()
			return Sz(10, 10)
		}, func(pc *Paint) {
			pc.Child(ChildSlot{})
		})
		p := NewProbe(w, Sz(100, 100))
		defer p.Close()
		p.Frame()
	})
	expectPanicMsg(t, "Paint.Child(unplaced)", func() {
		w := Custom(func(m *Mount) *slotTestNode {
			s := m.Slot(Leaf(func(lc *Layout, _ Constraints) Size { lc.Present(); return Sz(10, 10) }, nil))
			return &slotTestNode{slot: s, skipPlace: true}
		})
		p := NewProbe(w, Sz(100, 100))
		defer p.Close()
		p.Frame()
	})

	// Escaped Mount / Layout / Paint panic after turn expires.
	var escapedMount *Mount
	var escapedLayout *Layout
	var escapedPaint *Paint
	escWidget := Custom(func(m *Mount) *leafNode {
		escapedMount = m
		return &leafNode{
			layout: func(lc *Layout, c Constraints) Size {
				escapedLayout = lc
				lc.Present()
				return Sz(20, 20)
			},
			paint: func(pc *Paint) {
				escapedPaint = pc
			},
		}
	})
	p := NewProbe(escWidget, Sz(100, 100))
	p.Frame()
	p.Close()
	expectPanicMsg(t, "escaped Mount", func() { escapedMount.Port() })
	expectPanicMsg(t, "escaped Layout", func() { escapedLayout.Env() })
	expectPanicMsg(t, "escaped Paint", func() { escapedPaint.Rect() })

	// Passing a slot from node A to node B panics.
	expectPanicMsg(t, "foreign ChildSlot", func() {
		var slotFromA ChildSlot
		a := Custom(func(m *Mount) *slotTestNode {
			slotFromA = m.Slot(Leaf(func(lc *Layout, _ Constraints) Size { lc.Present(); return Sz(10, 10) }, nil))
			return &slotTestNode{slot: slotFromA}
		})
		b := Custom(func(m *Mount) *slotTestNode {
			return &slotTestNode{otherSlot: slotFromA}
		})
		p := NewProbe(testRow(0, a, b), Sz(100, 100))
		defer p.Close()
		p.Frame()
	})

	// m.Update replaces slot child and runs old child's cleanup.
	oldCleaned := false
	var updateSlot func(Widget)
	host := Custom(func(m *Mount) *slotTestNode {
		first := Custom(func(cm *Mount) *sepNode {
			cm.OnCleanup(func() { oldCleaned = true })
			return &sepNode{}
		})
		s := m.Slot(first)
		updateSlot = func(w Widget) {
			// Verify Update works during mount; let's test immediate update during mount below.
			_ = w
		}
		_ = updateSlot
		second := Leaf(func(lc *Layout, _ Constraints) Size { lc.Present(); return Sz(33, 22) }, nil)
		m.Update(s, second)
		return &slotTestNode{slot: s}
	})
	pUpd := NewProbe(host, Sz(100, 100)).Loose()
	defer pUpd.Close()
	if sz := pUpd.Frame(); sz != Sz(33, 22) {
		t.Fatalf("expected updated slot size (33, 22), got %v", sz)
	}
	if !oldCleaned {
		t.Fatal("expected Mount.Update to destroy previous custom slot mount")
	}

	// Constraint clamping: child returning 500x500 under Max 80x40 is clamped to 80x40.
	oversized := FromFuncs(func(Constraints, Env) Size { return Sz(500, 500) }, func(*Canvas, Rect) {})
	var got Size
	clampHost := Custom(func(m *Mount) *slotTestNode {
		return &slotTestNode{slot: m.Slot(oversized)}
	})
	p2 := NewProbe(clampHost, Sz(80, 40)).Loose()
	defer p2.Close()
	got = p2.Frame()
	if got != Sz(80, 40) {
		t.Fatalf("expected Measure to clamp child to (80, 40), got %v", got)
	}
}

// --- 3. Absent & Baseline Auto-Derivation ---

type wrapNode struct {
	slot       ChildSlot
	offsetY    float64
	forcePres  bool
	hasBaseOvr bool
	baseOvr    float64
}

func (n *wrapNode) Layout(lc *Layout, c Constraints) Size {
	if n.forcePres {
		lc.Present()
	}
	if n.hasBaseOvr {
		lc.Baseline(n.baseOvr)
	}
	if n.slot != (ChildSlot{}) {
		sz := lc.Measure(n.slot, c)
		lc.Place(n.slot, Pt(0, n.offsetY))
		return c.Constrain(Sz(sz.W, sz.H+n.offsetY))
	}
	return c.Constrain(Sz(20, 20))
}

func (n *wrapNode) Paint(pc *Paint) {
	if n.slot != (ChildSlot{}) {
		pc.Child(n.slot)
	}
}

type baselineLeaf struct {
	widgetseal.Impl
	sz   Size
	base float64
}

func (b baselineLeaf) Layout(c Constraints, _ Env) Size { return c.Constrain(b.sz) }
func (b baselineLeaf) Paint(*Canvas, Rect)              {}
func (b baselineLeaf) Baseline() (float64, bool)        { return b.base, true }

func TestCustomAbsentAndBaselineAutoDerivation(t *testing.T) {
	t.Parallel()

	// Empty leaf without lc.Present() -> absent.
	absentLeaf := Leaf(func(lc *Layout, _ Constraints) Size { return Size{} }, nil)
	absentLeaf.Layout(Loose(Sz(100, 100)), Env{})
	if !IsVacant(absentLeaf) {
		t.Fatal("leaf without lc.Present() should be Vacant")
	}

	// Leaf with lc.Present() -> non-absent.
	presentLeaf := Leaf(func(lc *Layout, _ Constraints) Size {
		lc.Present()
		return Sz(10, 10)
	}, nil)
	presentLeaf.Layout(Loose(Sz(100, 100)), Env{})
	if IsVacant(presentLeaf) {
		t.Fatal("leaf with lc.Present() should not be Vacant")
	}

	// Wrapper around vacant child auto-derives Vacant == true.
	vacWrap := Custom(func(m *Mount) *wrapNode {
		return &wrapNode{slot: m.Slot(Empty())}
	})
	vacWrap.Layout(Loose(Sz(100, 100)), Env{})
	if !IsVacant(vacWrap) {
		t.Fatal("wrapper around Empty() should auto-derive Vacant == true")
	}

	// Wrapper around baseline child placed at y=12 auto-derives baseline = 14 + 12 = 26 and Vacant == false.
	baseWrap := Custom(func(m *Mount) *wrapNode {
		return &wrapNode{
			slot:    m.Slot(baselineLeaf{sz: Sz(50, 20), base: 14}),
			offsetY: 12,
		}
	})
	baseWrap.Layout(Loose(Sz(100, 100)), Env{})
	if IsVacant(baseWrap) {
		t.Fatal("wrapper around present child should not be Vacant")
	}
	if b, ok := BaselineOf(baseWrap); !ok || b != 26 {
		t.Fatalf("expected auto-derived baseline (26, true), got (%v, %v)", b, ok)
	}

	// Explicit lc.Baseline overrides child baseline.
	ovrWrap := Custom(func(m *Mount) *wrapNode {
		return &wrapNode{
			slot:       m.Slot(baselineLeaf{sz: Sz(50, 20), base: 14}),
			offsetY:    12,
			hasBaseOvr: true,
			baseOvr:    9.5,
		}
	})
	ovrWrap.Layout(Loose(Sz(100, 100)), Env{})
	if b, ok := BaselineOf(ovrWrap); !ok || b != 9.5 {
		t.Fatalf("expected explicit baseline override (9.5, true), got (%v, %v)", b, ok)
	}
}

// --- 4. Handlers (Pointer, Key, Focus, Hover, Scroll, CaptureDrag, Describe, OnAction) ---

type interactiveCustomNode struct {
	tween  *TweenValue[float64]
	spring *SpringValue[float64]
}

func (n *interactiveCustomNode) Layout(lc *Layout, c Constraints) Size {
	lc.Present()
	return c.Constrain(Sz(80, 40))
}

func (n *interactiveCustomNode) Paint(pc *Paint) {
	pc.Canvas().FillRect(pc.Rect(), color.NRGBA{R: 50, G: 100, B: 200, A: 255})
}

func TestCustomHandlersAndMountCapabilities(t *testing.T) {
	t.Parallel()

	var (
		taps       int
		hoverLog   []bool
		focusLog   []bool
		keysSeen   []KeyboardKey
		scrollSeen []ScrollEvent
		actions    []SemanticsAction
		cleanedUp  int
		effectRuns int
		port       Port
		tweenRef   *TweenValue[float64]
		springRef  *SpringValue[float64]
		consumeKey = true
		shortcutN  int
	)

	sig := State(1)

	w := Custom(func(m *Mount) *interactiveCustomNode {
		n := &interactiveCustomNode{
			tween:  m.Tween(0, 100*time.Millisecond),
			spring: m.Spring(0),
		}
		tweenRef, springRef = n.tween, n.spring
		port = m.Port()
		m.OnCleanup(func() { cleanedUp++ })
		m.Build().Effect(func(r Read) Cleanup {
			_ = r.Get(sig)
			effectRuns++
			return nil
		})
		m.Handle(Handlers{
			Pointer: func(_ UI, ev PointerEvent) bool {
				if ev.Kind == PointerTap {
					taps++
				}
				return true
			},
			Hover: func(h bool) { hoverLog = append(hoverLog, h) },
			Focus: func(f bool) { focusLog = append(focusLog, f) },
			Key: func(_ UI, ev KeyEvent) bool {
				if ev.Kind == KeyPress {
					keysSeen = append(keysSeen, ev.Key)
				}
				return consumeKey
			},
			Scroll: func(ev ScrollEvent) bool {
				scrollSeen = append(scrollSeen, ev)
				return true
			},
			CaptureDrag: true,
			Describe: func() Semantics {
				return Semantics{
					Role:    RoleSlider,
					Name:    "Volume",
					Actions: ActionIncrement | ActionDecrement,
				}
			},
			OnAction: func(a SemanticsAction) bool {
				actions = append(actions, a)
				return true
			},
		})
		return n
	})

	p := NewProbe(w, Sz(200, 100)).Loose()
	p.Shortcut("x", func() { shortcutN++ })

	// Initial frame mounts, runs Effect, publishes semantics.
	p.Frame()
	if effectRuns != 1 {
		t.Fatalf("expected 1 effect run, got %d", effectRuns)
	}

	// Describe + Find + Semantics.
	found, ok := p.FindRole(RoleSlider, "Volume")
	if !ok {
		t.Fatal("Probe.FindRole failed to find CustomNode described as Volume")
	}
	semNode, ok := p.FindSemantics(RoleSlider, "Volume")
	if !ok || semNode.Node.Actions != (ActionIncrement|ActionDecrement) {
		t.Fatalf("unexpected semantics node: ok=%v node=%+v", ok, semNode.Node)
	}

	// Hover enter & exit.
	p.Move(found.Center())
	p.Move(Pt(180, 90))
	if len(hoverLog) != 2 || !hoverLog[0] || hoverLog[1] {
		t.Fatalf("expected hover [true false], got %v", hoverLog)
	}

	// Click -> PointerTap + Focus(true).
	p.Click(found.Center())
	if taps != 1 {
		t.Fatalf("expected 1 tap, got %d", taps)
	}
	if len(focusLog) != 1 || !focusLog[0] {
		t.Fatalf("expected focus [true], got %v", focusLog)
	}

	// Key consumed -> shortcut does NOT fire.
	consumeKey = true
	p.Type(Mods{}, KeyX)
	if len(keysSeen) != 1 || keysSeen[0] != KeyX || shortcutN != 0 {
		t.Fatalf("expected key consumed without shortcut: keys=%v shortcutN=%d", keysSeen, shortcutN)
	}

	// Key NOT consumed -> bare-key shortcut fires!
	consumeKey = false
	p.Type(Mods{}, KeyX)
	if len(keysSeen) != 2 || shortcutN != 1 {
		t.Fatalf("expected unconsumed key to reach shortcut: keys=%v shortcutN=%d", keysSeen, shortcutN)
	}

	// Scroll event.
	p.Scroll(found.Center(), Pt(0, -3))
	if len(scrollSeen) != 1 || scrollSeen[0].Scroll.Y != -3 || scrollSeen[0].Delta.Y != -3*WheelLine {
		t.Fatalf("unexpected scroll event: %+v", scrollSeen)
	}

	// OnAction via PerformAction.
	p.PerformAction(semNode.ID, SemanticsAction{Kind: ActionIncrement})
	if len(actions) != 1 || actions[0].Kind != ActionIncrement {
		t.Fatalf("expected ActionIncrement, got %+v", actions)
	}

	// Verify CaptureDrag interface on registered pointer handler.
	if len(p.input.regions) == 0 {
		t.Fatal("expected hit region to be registered")
	}
	dc, ok := p.input.regions[0].pointer.(DragCapturer)
	if !ok || !dc.CaptureDrag() {
		t.Fatal("expected CaptureDrag() == true on customHandler")
	}

	// Port.Post works while mounted, Tween/Spring advance cleanly.
	postedRan := false
	if !port.Post(func(u UI) {
		postedRan = true
		u.Set(sig, 2)
	}) {
		t.Fatal("Port.Post returned false while mounted")
	}
	reactive.Set(tweenRef, 10)
	reactive.Set(springRef, 20)
	p.Advance(0)
	p.Advance(50 * time.Millisecond)
	if !postedRan || effectRuns != 2 {
		t.Fatalf("expected Port.Post + effect rerun: posted=%v effectRuns=%d", postedRan, effectRuns)
	}
	if reactive.Peek(tweenRef) <= 0 || reactive.Peek(springRef) <= 0 {
		t.Fatalf("expected tween/spring to advance: tween=%v spring=%v", reactive.Peek(tweenRef), reactive.Peek(springRef))
	}

	// Blur by clicking outside.
	p.Click(Pt(190, 90))
	if len(focusLog) != 2 || focusLog[1] {
		t.Fatalf("expected blur after outside click, focusLog=%v", focusLog)
	}

	// Close disposes mount owner -> OnCleanup runs and Port.Post returns false.
	p.Close()
	if cleanedUp != 1 {
		t.Fatalf("expected 1 cleanup on Close, got %d", cleanedUp)
	}
	if port.Post(func(UI) {}) {
		t.Fatal("expected Port.Post to return false after Close")
	}
}

// --- 5. Mount.Keep Across Rebuilds & Stable Across Depth Changes ---

type keptCounter struct {
	n int
}

type keepNode struct {
	st    *keptCounter
	label string
}

func (n *keepNode) Layout(lc *Layout, c Constraints) Size {
	lc.Present()
	return c.Constrain(Sz(60, 30))
}

func (n *keepNode) Paint(pc *Paint) {
	pc.Canvas().FillRect(pc.Rect(), color.NRGBA{R: 10, G: 20, B: 30, A: 255})
}

func TestCustomKeepPersistsAcrossRebuildsAndDisposesWithScope(t *testing.T) {
	t.Parallel()

	show := State(true)
	rev := State(1)
	initCalls := 0
	var lastPtr *keptCounter

	tree := If(show, func() Widget {
		return Reactive(func() Widget {
			r := reactive.Get(rev)
			return Custom(func(m *Mount) *keepNode {
				st := m.Keep(func() keptCounter {
					initCalls++
					return keptCounter{n: 100}
				})
				lastPtr = st
				return &keepNode{st: st, label: string(rune('0' + r))}
			})
		})
	})

	p := NewProbe(tree, Sz(200, 100)).Loose()
	defer p.Close()

	p.Frame()
	if initCalls != 1 || lastPtr == nil || lastPtr.n != 100 {
		t.Fatalf("initial Keep failed: initCalls=%d ptr=%v", initCalls, lastPtr)
	}
	firstPtr := lastPtr
	firstPtr.n = 42

	// Trigger Reactive rebuild -> Keep must return the EXACT same *keptCounter!
	reactive.Set(rev, 2)
	p.Frame()
	if initCalls != 1 || lastPtr != firstPtr || lastPtr.n != 42 {
		t.Fatalf("Keep lost state across Reactive rebuild: initCalls=%d same=%v n=%d",
			initCalls, lastPtr == firstPtr, lastPtr.n)
	}

	// Unmount If branch and remount -> Keep must start fresh!
	reactive.Set(show, false)
	p.Frame()
	reactive.Set(show, true)
	p.Frame()
	if initCalls != 2 || lastPtr == firstPtr || lastPtr.n != 100 {
		t.Fatalf("Keep should reset after owning If branch disposed: initCalls=%d same=%v n=%d",
			initCalls, lastPtr == firstPtr, lastPtr.n)
	}
}

type offsetBox struct {
	widgetseal.Impl
	dx, dy float64
	child  Widget
}

func (o offsetBox) Layout(c Constraints, env Env) Size {
	sz := MeasureWidget(o.child, Loose(c.Max()), env)
	return c.Constrain(Sz(sz.W+o.dx, sz.H+o.dy))
}

func (o offsetBox) Paint(dst *Canvas, r Rect) {
	dst.Paint(o.child, Rct(r.Origin.Add(Pt(o.dx, o.dy)), Sz(r.Size.W-o.dx, r.Size.H-o.dy)))
}

func TestStablePreservesIdentityStateAndFocusAcrossDepthChange(t *testing.T) {
	t.Parallel()

	wide := State(true)
	mountCount := 0
	cleanupCount := 0
	focusCount := 0
	blurCount := 0
	var typed []KeyboardKey
	var keptState *keptCounter

	editor := Stable(Custom(func(m *Mount) *keepNode {
		mountCount++
		keptState = m.Keep(func() keptCounter { return keptCounter{n: 7} })
		m.OnCleanup(func() { cleanupCount++ })
		m.Handle(Handlers{
			Focus: func(focused bool) {
				if focused {
					focusCount++
				} else {
					blurCount++
				}
			},
			Key: func(_ UI, ev KeyEvent) bool {
				if ev.Kind == KeyPress {
					typed = append(typed, ev.Key)
				}
				return true
			},
			Describe: func() Semantics {
				return Semantics{Role: RoleTextField, Name: "Editor"}
			},
		})
		return &keepNode{st: keptState}
	}))

	tree := If(wide, func() Widget {
		// Depth 1: direct child at (0, 0)
		return editor
	}).Else(func() Widget {
		// Depth 3: wrapped in nested containers at (100, 50)
		return offsetBox{
			dx: 40, dy: 20,
			child: Cached(offsetBox{
				dx: 60, dy: 30,
				child: editor,
			}),
		}
	})

	p := NewProbe(tree, Sz(300, 200)).Loose()

	// Frame 1 (wide): click editor to focus and mutate state.
	p.Frame()
	if mountCount != 1 || keptState.n != 7 {
		t.Fatalf("unexpected initial mount: count=%d n=%d", mountCount, keptState.n)
	}
	f, ok := p.Find("Editor")
	if !ok {
		t.Fatal("could not find Editor")
	}
	p.Click(f.Center())
	keptState.n = 99
	if focusCount != 1 || blurCount != 0 || !p.Focused() {
		t.Fatalf("expected focus=1 blur=0 focused=true, got %d %d %v", focusCount, blurCount, p.Focused())
	}

	// Switch branch (depth 1 -> depth 3, rect moves from (0,0) to (100,50)).
	reactive.Set(wide, false)
	p.Frame()

	if mountCount != 1 {
		t.Fatalf("Stable remounted across depth change: mountCount=%d", mountCount)
	}
	if cleanupCount != 0 {
		t.Fatalf("Stable prematurely cleaned up across branch switch: cleanupCount=%d", cleanupCount)
	}
	if keptState.n != 99 {
		t.Fatalf("Stable lost Keep state: got %d, want 99", keptState.n)
	}
	if blurCount != 0 || !p.Focused() {
		t.Fatalf("Stable lost keyboard focus across depth change: blurCount=%d focused=%v", blurCount, p.Focused())
	}

	// Typing still goes straight to the focused editor at its new depth/position!
	p.Type(Mods{}, KeyA)
	if len(typed) != 1 || typed[0] != KeyA {
		t.Fatalf("expected KeyA delivered to stable editor, got %v", typed)
	}

	// Closing Probe cleans up the stable mount once.
	p.Close()
	if cleanupCount != 1 {
		t.Fatalf("expected 1 cleanup after Probe.Close, got %d", cleanupCount)
	}
}

// --- 6. Role[D] Transparent Proxy Penetration ---

type testFlexData struct {
	weight float64
	shrink float64
}

type customProxyWidget struct {
	widgetseal.Impl
	child Widget
}

func (p customProxyWidget) Layout(c Constraints, env Env) Size { return MeasureWidget(p.child, c, env) }
func (p customProxyWidget) Paint(dst *Canvas, r Rect)          { dst.Paint(p.child, r) }
func (p customProxyWidget) ProxyChild() Widget                 { return p.child }

type cyclicProxyWidget struct {
	widgetseal.Impl
	self *cyclicProxyWidget
}

func (c *cyclicProxyWidget) Layout(Constraints, Env) Size { return Size{} }
func (c *cyclicProxyWidget) Paint(*Canvas, Rect)          {}
func (c *cyclicProxyWidget) ProxyChild() Widget           { return c.self }

func TestRoleTransparentProxyUnwrap(t *testing.T) {
	t.Parallel()

	flexRole := NewRole[testFlexData]()
	tagRole := NewRole[string]()
	envKey := NewEnvKey[int]("role-test-env")

	// Zero tag & nil/typed-nil child panic.
	var zeroTag RoleTag[int]
	var typedNil *ComponentWidget
	expectPanicMsg(t, "WithRole zero tag", func() { WithRole(zeroTag, 1, Empty()) })
	expectPanicMsg(t, "WithRole nil child", func() { WithRole(tagRole, "x", nil) })
	expectPanicMsg(t, "WithRole typed-nil child", func() { WithRole(tagRole, "x", typedNil) })

	leaf := Leaf(func(lc *Layout, _ Constraints) Size {
		lc.Present()
		return Sz(10, 10)
	}, nil)

	want := testFlexData{weight: 2.5, shrink: 0.5}
	// Wrap through EVERY proxy type: If -> Component -> Stable -> Cached -> Provide -> WithRole(other) -> customProxy -> WithRole(flexRole)
	wrapped := If(Const(true), func() Widget {
		return Component(func(Build) Widget {
			return Stable(
				Cached(
					Provide(envKey, 123,
						WithRole(tagRole, "outer-tag",
							customProxyWidget{
								child: WithRole(flexRole, want, leaf),
							},
						),
					),
				),
			)
		})
	})

	gotFlex, ok := RoleOf(flexRole, wrapped)
	if !ok || gotFlex != want {
		t.Fatalf("RoleOf(flexRole) = (%+v, %v), want (%+v, true)", gotFlex, ok, want)
	}
	gotTag, ok := RoleOf(tagRole, wrapped)
	if !ok || gotTag != "outer-tag" {
		t.Fatalf("RoleOf(tagRole) = (%q, %v), want (\"outer-tag\", true)", gotTag, ok)
	}

	// False If branch returns (_, false).
	hidden := If(Const(false), func() Widget {
		return WithRole(flexRole, want, leaf)
	})
	if _, ok := RoleOf(flexRole, hidden); ok {
		t.Fatal("expected RoleOf on false If branch to return false")
	}

	// Proxy cycle terminates cleanly and reports a diagnostic.
	cyc := &cyclicProxyWidget{}
	cyc.self = cyc
	p := NewProbe(Empty(), Sz(100, 100))
	defer p.Close()
	p.Frame() // activates probe's world as runningLoop
	if _, ok := RoleOf(flexRole, cyc); ok {
		t.Fatal("expected RoleOf on cyclic proxy to return false")
	}
	diags := p.Diagnostics()
	if len(diags) != 1 || diags[0].Kind != "role-proxy-depth" {
		t.Fatalf("expected role-proxy-depth diagnostic, got %+v", diags)
	}
}

// --- 7. 2-Channel Invalidation (Paint-only = 0 Layouts + Partial Damage) ---

type paintChannelNode struct {
	sizeSig  Source[float64]
	colorSig Source[color.NRGBA]
	paints   *int
	lastCol  *color.NRGBA
}

func (n *paintChannelNode) Layout(lc *Layout, c Constraints) Size {
	lc.Present()
	sz := lc.Get(n.sizeSig)
	return c.Constrain(Sz(sz, sz))
}

func (n *paintChannelNode) Paint(pc *Paint) {
	*n.paints++
	col := pc.Get(n.colorSig)
	*n.lastCol = col
	pc.Canvas().FillRect(pc.Rect(), col)
}

type staticPanelNode struct {
	col    *color.NRGBA
	paints *int
}

func (n *staticPanelNode) Layout(lc *Layout, c Constraints) Size {
	lc.Present()
	return c.Constrain(Sz(60, 60))
}

func (n *staticPanelNode) Paint(pc *Paint) {
	*n.paints++
	pc.Canvas().FillRect(pc.Rect(), *n.col)
}

func TestTwoChannelInvalidationPaintOnlyZeroLayouts(t *testing.T) {
	t.Parallel()

	sizeSig := State(50.0)
	red := color.NRGBA{R: 255, A: 255}
	blue := color.NRGBA{B: 255, A: 255}
	purple := color.NRGBA{R: 128, B: 128, A: 255}
	green := color.NRGBA{G: 255, A: 255}

	colorSig := State(red)
	derivedColor := Map(colorSig, func(c color.NRGBA) color.NRGBA { return c })

	paintA, paintB := 0, 0
	var lastColA color.NRGBA
	colB := green

	nodeA := Custom(func(*Mount) *paintChannelNode {
		return &paintChannelNode{
			sizeSig:  sizeSig,
			colorSig: derivedColor,
			paints:   &paintA,
			lastCol:  &lastColA,
		}
	})
	nodeB := Custom(func(*Mount) *staticPanelNode {
		return &staticPanelNode{col: &colB, paints: &paintB}
	})

	// Separate nodeA (x=0..50) and nodeB (x=200..260) by > damageReach (48px).
	scene := testRow(150, nodeA, nodeB)
	p := NewProbe(scene, Sz(400, 100)).Loose()
	defer p.Close()

	// Frame 1: initial layout + whole paint.
	p.Frame()
	if p.LayoutCount() != 1 || paintA != 1 || paintB != 1 || lastColA != red {
		t.Fatalf("frame 1: layouts=%d paintA=%d paintB=%d col=%v", p.LayoutCount(), paintA, paintB, lastColA)
	}

	// Paint-only signal change: 0 layouts, ONLY nodeA repaints, nodeB is skipped!
	reactive.Set(colorSig, blue)
	p.Frame()
	if p.LayoutCount() != 1 {
		t.Fatalf("Paint-only signal change triggered Layout! layouts=%d want 1", p.LayoutCount())
	}
	if paintA != 2 || lastColA != blue {
		t.Fatalf("expected nodeA to repaint with blue: paintA=%d col=%v", paintA, lastColA)
	}
	if paintB != 1 {
		t.Fatalf("expected unrelated nodeB outside damageReach to be skipped: paintB=%d want 1", paintB)
	}
	dmg := p.LastPaintDamage()
	if len(dmg) != 1 || dmg[0] != Rct(Pt(0, 0), Sz(50, 50)) {
		t.Fatalf("expected partial damage [(0,0 50x50)], got %v", dmg)
	}

	// Second Paint-only change: still 0 layouts!
	reactive.Set(colorSig, purple)
	p.Frame()
	if p.LayoutCount() != 1 || paintA != 3 || paintB != 1 || lastColA != purple {
		t.Fatalf("second paint-only change: layouts=%d paintA=%d paintB=%d col=%v",
			p.LayoutCount(), paintA, paintB, lastColA)
	}

	// Layout-channel signal change: Layout MUST run!
	reactive.Set(sizeSig, 70.0)
	p.Frame()
	if p.LayoutCount() != 2 {
		t.Fatalf("Layout-channel signal change must trigger Layout: layouts=%d want 2", p.LayoutCount())
	}
	if paintA != 4 || paintB != 2 {
		t.Fatalf("expected full repaint after layout change: paintA=%d paintB=%d", paintA, paintB)
	}
}

// --- 8. Diagnostic Reporting & Probe.Strict() Differential Oracle ---

func TestDiagnosticReportingAndStrictChecks(t *testing.T) {
	t.Parallel()

	p := NewProbe(Empty(), Sz(100, 100))
	defer p.Close()
	p.Frame()

	ReportDiagnostic(Diagnostic{Kind: "dup-key", Message: "duplicate key foo"})
	diags := p.Diagnostics()
	if len(diags) != 1 || diags[0].Kind != "dup-key" {
		t.Fatalf("expected 1 dup-key diagnostic, got %+v", diags)
	}

	// ExpectDiagnostics allows the expected kind.
	p.ExpectDiagnostics("dup-key")
	p.StrictDiagnostics(t)

	// Unexpected diagnostic causes Strict() to panic on Frame.
	p.Strict()
	ReportDiagnostic(Diagnostic{Kind: "unexpected-issue", Message: "boom"})
	msg := expectPanicMsg(t, "Strict unexpected diagnostic", func() {
		p.Frame()
	})
	if !strings.Contains(msg, "unexpected-issue") {
		t.Fatalf("expected panic naming unexpected-issue, got %q", msg)
	}

	p.ClearDiagnostics()
	if len(p.Diagnostics()) != 0 {
		t.Fatal("ClearDiagnostics did not clear diagnostics")
	}
	p.Frame() // clean now
}

func TestProbeStrictOraclePositiveAndNegative(t *testing.T) {
	t.Parallel()

	t.Run("PositiveIncrementalAndPartial", func(t *testing.T) {
		sizeSig := State(50.0)
		colorSig := State(color.NRGBA{R: 255, A: 255})
		green := color.NRGBA{G: 255, A: 255}
		paintA, paintB := 0, 0
		var lastCol color.NRGBA

		nodeA := Custom(func(*Mount) *paintChannelNode {
			return &paintChannelNode{sizeSig: sizeSig, colorSig: colorSig, paints: &paintA, lastCol: &lastCol}
		})
		nodeB := Custom(func(*Mount) *staticPanelNode {
			return &staticPanelNode{col: &green, paints: &paintB}
		})

		p := NewProbe(testRow(150, nodeA, nodeB), Sz(400, 100)).Loose().Strict()
		defer p.Close()

		// Frame 1: whole layout + paint.
		p.Frame()
		// Frame 2: skipped layout (no changes) -> verified against reference pass!
		p.Frame()
		// Frame 3: Paint-only partial damage -> 0 layouts + verified against reference pass!
		reactive.Set(colorSig, color.NRGBA{B: 255, A: 255})
		p.Frame()
		if p.LayoutCount() != 1 {
			t.Fatalf("expected 0 extra layouts under Strict partial frame, got %d", p.LayoutCount())
		}
	})

	t.Run("NegativeStalePaintBugCaught", func(t *testing.T) {
		sizeSig := State(50.0)
		colorSig := State(color.NRGBA{R: 255, A: 255})
		buggyColB := color.NRGBA{G: 255, A: 255}
		paintA, paintB := 0, 0
		var lastCol color.NRGBA

		nodeA := Custom(func(*Mount) *paintChannelNode {
			return &paintChannelNode{sizeSig: sizeSig, colorSig: colorSig, paints: &paintA, lastCol: &lastCol}
		})
		nodeB := Custom(func(*Mount) *staticPanelNode {
			return &staticPanelNode{col: &buggyColB, paints: &paintB}
		})

		p := NewProbe(testRow(150, nodeA, nodeB), Sz(400, 100)).Loose().Strict()
		defer p.Close()

		p.Frame()

		// Mutate colorSig (triggers partial paint of nodeA ONLY) AND silently mutate
		// non-reactive buggyColB on nodeB (skipped in partial paint -> stale paint bug!).
		reactive.Set(colorSig, color.NRGBA{B: 255, A: 255})
		buggyColB = color.NRGBA{R: 255, G: 255, A: 255}

		msg := expectPanicMsg(t, "Strict stale paint bug", func() {
			p.Frame()
		})
		if !strings.Contains(msg, "paint mismatch") {
			t.Fatalf("expected Strict paint mismatch panic, got %q", msg)
		}
	})

	t.Run("NegativeStaleLayoutBugCaught", func(t *testing.T) {
		buggyW := 40.0
		w := Leaf(func(lc *Layout, c Constraints) Size {
			lc.Present()
			return c.Constrain(Sz(buggyW, 30))
		}, func(pc *Paint) {
			pc.Canvas().FillRect(pc.Rect(), color.NRGBA{R: 100, A: 255})
		})

		p := NewProbe(w, Sz(200, 100)).Loose().Strict()
		defer p.Close()

		p.Frame()
		// Silently mutate non-reactive layout field without calling Invalidate(env).
		buggyW = 120.0

		msg := expectPanicMsg(t, "Strict stale layout bug", func() {
			p.Frame()
		})
		if !strings.Contains(msg, "Probe.Strict mismatch") && !strings.Contains(msg, "layout rect mismatch") {
			t.Fatalf("expected Strict layout mismatch panic, got %q", msg)
		}
	})
}
