package widget

import (
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui"
)

func TestStackPositionedDoesNotInflateBase(t *testing.T) {
	t.Parallel()
	var baseRect, toolbarRect ggui.Rect
	base := probe(300, 120, &baseRect)
	toolbar := probe(60, 24, &toolbarRect)
	overlay := Positioned(Align(toolbar).Right().Top())
	st := Stack(base, overlay)

	if overlay.Child() == nil {
		t.Fatal("Positioned.Child returned nil")
	}

	// Inside a bounded loose container (like Column in a 800x600 viewport),
	// Stack hugs base (300x120) instead of inflating to 800x600.
	got := st.Layout(ggui.Loose(ggui.Sz(800, 600)), ggui.Env{})
	if got != ggui.Sz(300, 120) {
		t.Fatalf("Stack size = %+v, want {300 120}", got)
	}
	st.Paint(nil, ggui.Rct(ggui.Pt(10, 20), got))
	if baseRect != ggui.Rct(ggui.Pt(10, 20), ggui.Sz(300, 120)) {
		t.Fatalf("base painted at %+v, want (10,20) 300x120", baseRect)
	}
	if toolbarRect != ggui.Rct(ggui.Pt(250, 20), ggui.Sz(60, 24)) {
		t.Fatalf("toolbar painted at %+v, want (250,20) 60x24", toolbarRect)
	}

	// Inside an unbounded vertical Scroll, bottom-right overlay still anchors to base's height.
	var badgeRect ggui.Rect
	inScroll := Stack(probe(200, 90, &baseRect), Positioned(Align(probe(30, 16, &badgeRect)).Right().Bottom()))
	sc := Scroll(inScroll)
	scSize := sc.Layout(ggui.Loose(ggui.Sz(200, 400)), ggui.Env{})
	sc.Paint(nil, ggui.Rct(ggui.Pt(0, 0), scSize))
	if badgeRect != ggui.Rct(ggui.Pt(170, 74), ggui.Sz(30, 16)) {
		t.Fatalf("badge in Scroll painted at %+v, want (170,74) 30x16", badgeRect)
	}

	// Fallback: when every non-vacant child is Positioned, Stack sizes normally.
	onlyPos := Stack(
		ggui.If(ggui.Const(false), func() ggui.Widget { return Box().Size(500, 500) }),
		Positioned(Box().Size(80, 45)),
		Positioned(Box().Size(50, 70)),
	)
	if sz := onlyPos.Layout(ggui.Loose(ggui.Sz(400, 400)), ggui.Env{}); sz != ggui.Sz(80, 70) {
		t.Fatalf("all-positioned fallback size = %+v, want {80 70}", sz)
	}
}

func TestAlignPerAxisShrink(t *testing.T) {
	t.Parallel()
	var childRect ggui.Rect

	// ShrinkHeight in a Column: fills width so Right() works, hugs child height.
	ah := Align(probe(40, 24, &childRect)).Right().ShrinkHeight()
	sz := ah.Layout(ggui.Loose(ggui.Sz(200, 500)), ggui.Env{})
	if sz != ggui.Sz(200, 24) {
		t.Fatalf("ShrinkHeight size = %+v, want {200 24}", sz)
	}
	ah.Paint(nil, ggui.Rct(ggui.Pt(0, 0), sz))
	if childRect != ggui.Rct(ggui.Pt(160, 0), ggui.Sz(40, 24)) {
		t.Fatalf("ShrinkHeight childRect = %+v, want (160,0) 40x24", childRect)
	}

	// ShrinkWidth: hugs child width, fills height so Bottom() works.
	aw := Align(probe(40, 24, &childRect)).Bottom().ShrinkWidth()
	sz = aw.Layout(ggui.Loose(ggui.Sz(200, 500)), ggui.Env{})
	if sz != ggui.Sz(40, 500) {
		t.Fatalf("ShrinkWidth size = %+v, want {40 500}", sz)
	}
	aw.Paint(nil, ggui.Rct(ggui.Pt(0, 0), sz))
	if childRect != ggui.Rct(ggui.Pt(0, 476), ggui.Sz(40, 24)) {
		t.Fatalf("ShrinkWidth childRect = %+v, want (0,476) 40x24", childRect)
	}

	// Shrink both axes under loose and minimum-constrained parents.
	ab := Align(probe(40, 24, &childRect)).At(0.25, 0.5).Shrink()
	if got := ab.Layout(ggui.Loose(ggui.Sz(200, 500)), ggui.Env{}); got != ggui.Sz(40, 24) {
		t.Fatalf("Shrink loose size = %+v, want {40 24}", got)
	}
	gotMin := ab.Layout(ggui.Constraints{MinW: 120, MinH: 64, MaxW: 200, MaxH: 500}, ggui.Env{})
	if gotMin != ggui.Sz(120, 64) {
		t.Fatalf("Shrink min-constrained size = %+v, want {120 64}", gotMin)
	}
	ab.Paint(nil, ggui.Rct(ggui.Pt(0, 0), gotMin))
	if childRect != ggui.Rct(ggui.Pt(20, 20), ggui.Sz(40, 24)) {
		t.Fatalf("Shrink min-constrained childRect = %+v, want (20,20) 40x24", childRect)
	}

	// Property watching invalidates cached layout.
	dyn := Align(Box().Size(30, 18)).Right()
	p, measured, _ := measuredPropertyProbe(dyn)
	defer p.Close()
	p.Frame()
	if *measured != ggui.Sz(600, 400) {
		t.Fatalf("before ShrinkHeight = %+v, want {600 400}", *measured)
	}
	dyn.ShrinkHeight()
	p.Frame()
	if *measured != ggui.Sz(600, 18) {
		t.Fatalf("after ShrinkHeight = %+v, want {600 18}", *measured)
	}
}

func TestScrollCrossAxisSizingAndShrinkCross(t *testing.T) {
	t.Parallel()
	// Horizontal scroll shrinks cross-axis height by default when MinH == 0.
	hScroll := Scroll(Box().Size(900, 36)).Horizontal()
	if got := hScroll.Layout(ggui.Loose(ggui.Sz(300, 500)), ggui.Env{}); got != ggui.Sz(300, 36) {
		t.Fatalf("Horizontal Scroll in loose bounds = %+v, want {300 36}", got)
	}
	// Honors tight MinH when parent demands it.
	if got := hScroll.Layout(ggui.Tight(ggui.Sz(300, 90)), ggui.Env{}); got != ggui.Sz(300, 90) {
		t.Fatalf("Horizontal Scroll in tight bounds = %+v, want {300 90}", got)
	}
	// Includes gutter lane on horizontal cross-axis height.
	hGutter := Scroll(Box().Size(900, 36)).Horizontal().Gutter()
	gSz := hGutter.Layout(ggui.Loose(ggui.Sz(300, 500)), ggui.Env{})
	if gSz.W != 300 || gSz.H <= 36 {
		t.Fatalf("Horizontal Scroll with Gutter = %+v, want W=300 and H>36", gSz)
	}

	// Vertical Scroll fills MaxW by default, and shrinks width with ShrinkCross().
	vScroll := Scroll(Box().Size(140, 900))
	p, measured, _ := measuredPropertyProbe(vScroll)
	defer p.Close()
	p.Frame()
	if *measured != ggui.Sz(600, 400) {
		t.Fatalf("Vertical Scroll default = %+v, want {600 400}", *measured)
	}
	vScroll.ShrinkCross()
	p.Frame()
	if *measured != ggui.Sz(140, 400) {
		t.Fatalf("Vertical Scroll ShrinkCross = %+v, want {140 400}", *measured)
	}
}

func TestEstimatedExtentJumpAndScrollToKeyConvergence(t *testing.T) {
	t.Parallel()
	const count = 200
	const gap = 4.0
	items := make([]int, count)
	for i := range items {
		items[i] = i
	}
	// Deterministic variable heights averaging ~58px, very different from estimate 24px.
	heightOf := func(i int) float64 {
		return 22 + float64((i*7)%9)*9
	}

	t.Run("JumpToKey converges onto row 150 from cold start", func(t *testing.T) {
		painted := map[int]ggui.Rect{}
		built := 0
		each := EachKeyed(ggui.State(items), func(v int) int { return v }, func(it EachItem[int]) ggui.Widget {
			id := it.Initial()
			built++
			return ggui.FromFuncs(
				func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(180, heightOf(id))) },
				func(_ *ggui.Canvas, r ggui.Rect) { painted[id] = r },
			)
		}).Gap(gap).EstimatedExtent(24)

		var sc ScrollController
		p := ggui.NewProbe(Scroll(each).Controller(&sc), ggui.Sz(200, 120))
		defer p.Close()
		p.Frame()

		clear(painted)
		sc.JumpToKey(150)
		if !p.Settle(time.Second) {
			t.Fatal("JumpToKey(150) did not settle")
		}
		clear(painted)
		p.Frame()

		r150, ok := painted[150]
		if !ok {
			t.Fatalf("row 150 was not painted in viewport; painted keys: %d", len(painted))
		}
		if math.Abs(r150.Origin.Y) > 1e-6 {
			t.Fatalf("row 150 Origin.Y = %v, want 0 (top of viewport)", r150.Origin.Y)
		}
		wantPlaced, _ := each.est.Start(150)
		if math.Abs(sc.Offset()-wantPlaced) > 1e-6 {
			t.Fatalf("sc.Offset() = %v, want exact placed offset %v", sc.Offset(), wantPlaced)
		}
		if built >= count {
			t.Fatalf("built %d/%d rows; virtualization was bypassed", built, count)
		}

		// Jump upward to row 40: must also converge onto exact top of row 40.
		sc.JumpToKey(40)
		if !p.Settle(time.Second) {
			t.Fatal("JumpToKey(40) did not settle")
		}
		clear(painted)
		p.Frame()
		if r40, ok := painted[40]; !ok || math.Abs(r40.Origin.Y) > 1e-6 {
			t.Fatalf("row 40 painted=%v rect=%+v, want Origin.Y == 0", ok, r40)
		}

		// Jump to last row 199: clamps cleanly to MaxOffset without looping.
		sc.JumpToKey(199)
		if !p.Settle(time.Second) {
			t.Fatal("JumpToKey(199) did not settle")
		}
		if math.Abs(sc.Offset()-sc.MaxOffset()) > 1e-6 {
			t.Fatalf("JumpToKey(199) offset = %v, want MaxOffset %v", sc.Offset(), sc.MaxOffset())
		}
	})

	t.Run("JumpToKey lands on exact cumulative pixel offset when rows measured", func(t *testing.T) {
		painted := map[int]ggui.Rect{}
		each := EachKeyed(ggui.State(items), func(v int) int { return v }, func(it EachItem[int]) ggui.Widget {
			id := it.Initial()
			return ggui.FromFuncs(
				func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(180, heightOf(id))) },
				func(_ *ggui.Canvas, r ggui.Rect) { painted[id] = r },
			)
		}).Gap(gap).EstimatedExtent(24)

		var sc ScrollController
		p := ggui.NewProbe(Scroll(each).Controller(&sc), ggui.Sz(200, 120))
		defer p.Close()
		p.Frame()

		// Sweep down so all rows 0..149 have been measured at least once,
		// then return to 0 and verify JumpToKey(150) hits the exact sum.
		for off := 0.0; off <= sc.MaxOffset(); off += 100 {
			sc.JumpTo(off)
			p.Frame()
		}
		sc.JumpTo(0)
		p.Frame()

		wantExact := 0.0
		for i := range 150 {
			wantExact += heightOf(i) + gap
		}

		sc.JumpToKey(150)
		if !p.Settle(time.Second) {
			t.Fatal("JumpToKey(150) did not settle")
		}
		clear(painted)
		p.Frame()
		if math.Abs(sc.Offset()-wantExact) > 1e-6 {
			t.Fatalf("JumpToKey(150) offset = %v, want exact cumulative pixel offset %v", sc.Offset(), wantExact)
		}
		if r150, ok := painted[150]; !ok || math.Abs(r150.Origin.Y) > 1e-6 {
			t.Fatalf("row 150 painted=%v rect=%+v, want Origin.Y == 0", ok, r150)
		}
	})

	t.Run("ScrollToKey animates and converges; user input cancels convergence", func(t *testing.T) {
		painted := map[int]ggui.Rect{}
		each := EachKeyed(ggui.State(items), func(v int) int { return v }, func(it EachItem[int]) ggui.Widget {
			id := it.Initial()
			return ggui.FromFuncs(
				func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(180, heightOf(id))) },
				func(_ *ggui.Canvas, r ggui.Rect) { painted[id] = r },
			)
		}).Gap(gap).EstimatedExtent(24)

		var sc ScrollController
		p := ggui.NewProbe(Scroll(each).Controller(&sc), ggui.Sz(200, 120))
		defer p.Close()
		p.Frame()

		sc.ScrollToKey(150)
		if !p.Settle(2 * time.Second) {
			t.Fatal("ScrollToKey(150) did not settle")
		}
		clear(painted)
		p.Frame()
		if r150, ok := painted[150]; !ok || math.Abs(r150.Origin.Y) > 1e-6 {
			t.Fatalf("ScrollToKey(150): row 150 painted=%v rect=%+v, want Origin.Y == 0", ok, r150)
		}

		// User wheel input cancels an in-flight key convergence immediately.
		sc.ScrollToKey(10)
		p.Advance(16 * time.Millisecond)
		p.Scroll(ggui.Pt(100, 60), ggui.Pt(0, -2))
		if sc.keyed {
			t.Fatal("wheel scroll did not cancel pending key convergence")
		}

		// Explicit JumpTo also cancels key convergence immediately.
		sc.JumpToKey(120)
		sc.JumpTo(50)
		if sc.keyed {
			t.Fatal("JumpTo did not cancel pending key convergence")
		}
	})
}

func TestBoxDashedRoundedAndSharpBorder(t *testing.T) {
	t.Parallel()
	red := color.NRGBA{R: 255, A: 255}
	box := Box().Size(120, 60).Border(4, red).Dashed(12, 10)
	img := ggfx.NewImage(140, 80)
	defer img.Deallocate()
	p := ggui.NewProbe(topLeft(Padding(box, 10)), ggui.Sz(140, 80))
	defer p.Close()
	p.Draw(img)

	if box.deco == nil || box.deco.dashes.key == (dashKey{}) || box.deco.dashes.whole {
		t.Fatal("dashed border path was not built")
	}
	// Inset centerline is (12, 12) size 116x56.
	wantInset := ggui.Rct(ggui.Pt(12, 12), ggui.Sz(116, 56))
	if got := box.deco.dashes.path.Bounds(); math.Abs(got.Origin.X-wantInset.Origin.X) > 0.5 ||
		math.Abs(got.Origin.Y-wantInset.Origin.Y) > 0.5 ||
		math.Abs(got.Size.W-wantInset.Size.W) > 0.5 ||
		math.Abs(got.Size.H-wantInset.Size.H) > 0.5 {
		t.Fatalf("sharp dashPath.Bounds() = %+v, want ~%+v", got, wantInset)
	}

	// A steady frame strokes the path it has: one emptied behind the box's
	// back stays empty until what the dashes are built from changes.
	box.deco.dashes.path.Reset()
	p.Draw(img)
	if got := box.deco.dashes.path.Bounds(); got != (ggui.Rect{}) {
		t.Fatalf("a steady frame built the dashes again: %+v", got)
	}

	// Rounded dashed border: changing Radius + Dashed rebuilds the path and
	// keeps corner arcs inset from the sharp outer corner (12, 12).
	propP, _, layouts := measuredPropertyProbe(box)
	defer propP.Close()
	propP.Frame()
	beforeLayouts := *layouts
	box.Radius(18).Dashed(10, 8)
	propP.Frame()
	if *layouts == beforeLayouts {
		t.Fatal("Dashed property change was not tracked by property.Watch")
	}
	p.Draw(img)
	if key := box.deco.dashes.key; key.corners.Radii != [4]float64{18, 18, 18, 18} || key.dash != 10 || key.gap != 8 {
		t.Fatalf("the dashes were built from %+v, want the new radius of 18 and dashes of 10 and 8", key)
	}
	if got := box.deco.dashes.path.Bounds(); math.Abs(got.Size.W-wantInset.Size.W) > 0.5 || math.Abs(got.Size.H-wantInset.Size.H) > 0.5 {
		t.Fatalf("the dashes built for the new radius span %+v, want ~%+v", got, wantInset)
	}
	// On an unclosed path without sharp corners, (12, 12) lies outside the
	// rounded corner arc centered at (28, 28) with radius 16 (distance 22.6 > 16).
	if box.deco.dashes.path.Contains(ggui.Pt(12.5, 12.5)) {
		t.Fatal("rounded dashPath unexpectedly included sharp corner (12.5, 12.5)")
	}

	// Dashed(0, 0) on a fresh Box allocates no boxDeco.
	plain := Box().Size(40, 20).Border(2, red).Dashed(0, 0)
	if plain.deco != nil {
		t.Fatal("Dashed(0, 0) allocated boxDeco on plain Box")
	}
}

func TestNonModalPopupEscapePrecedence(t *testing.T) {
	t.Parallel()
	var events []string
	modalOpen := ggui.State(true)
	pop1 := Popup(Box().Size(40, 20), Box().Size(80, 40)).Modal(false).FocusOnOpen(false).OnClose(func() {
		events = append(events, "pop1")
	})
	nested := Popup(Box().Size(40, 20), Box().Size(60, 30)).Modal(false).FocusOnOpen(false).OnClose(func() {
		events = append(events, "nested")
	})
	pop2 := Popup(Box().Size(40, 20), nested).Modal(false).FocusOnOpen(false).OnClose(func() {
		events = append(events, "pop2")
	})

	col := Column(pop1, pop2)
	trap := ggui.FromFuncs(
		func(c ggui.Constraints, env ggui.Env) ggui.Size {
			return col.Layout(c, env)
		},
		func(dst *ggui.Canvas, r ggui.Rect) {
			paint := func(dst *ggui.Canvas) {
				dst.Paint(col, r)
			}
			if ggui.Untrack(modalOpen.Get) {
				dst.FocusTrap("dialog", func() {
					events = append(events, "dialog")
					modalOpen.Set(false)
				}, paint)
				return
			}
			paint(dst)
		},
	)

	pr := ggui.ProbeBuilder(func() ggui.Widget {
		return ggui.View(modalOpen, func(bool) ggui.Widget { return trap })
	}, ggui.Sz(300, 300))
	defer pr.Close()
	pr.Shortcut("escape", func() { events = append(events, "window") })

	pop1.Show()
	pop2.Show()
	nested.Show()
	pr.Frame()

	pr.Key("escape") // closes nested child popup inside pop2
	pr.Key("escape") // closes pop2
	pr.Key("escape") // closes pop1
	pr.Key("escape") // closes enclosing modal FocusTrap
	pr.Key("escape") // finally reaches window-level escape shortcut

	want := []string{"nested", "pop2", "pop1", "dialog", "window"}
	if !slices.Equal(events, want) {
		t.Fatalf("escape sequence = %v, want %v", events, want)
	}
}

func TestWrappersAutoFocusShortcutFadeEdgesSemantics(t *testing.T) {
	t.Parallel()

	t.Run("AutoFocus focuses once and never re-steals across rebuilds", func(t *testing.T) {
		focused := ""
		makeFocus := func(name string) *FocusWidget {
			return Focus(Box().Size(60, 24)).OnFocus(func(on bool) {
				if on {
					focused = name
				} else if focused == name {
					focused = ""
				}
			})
		}
		tick := ggui.State(0)
		disabled := ggui.State(true)

		pr := ggui.ProbeBuilder(func() ggui.Widget {
			return ggui.View(tick, func(n int) ggui.Widget {
				f1 := makeFocus("first")
				f2 := makeFocus("second")
				af := AutoFocus(f1).Key("primary-input").BindDisabled(disabled)
				if n%2 == 1 {
					// Move AutoFocus on odd rebuilds to verify Key retention.
					return Column(Box().Size(10, 20), af, f2)
				}
				return Column(af, f2)
			})
		}, ggui.Sz(200, 200))
		defer pr.Close()

		pr.Frame()
		if focused != "" {
			t.Fatalf("disabled AutoFocus focused %q", focused)
		}

		// Enabling AutoFocus focuses "first" on the next paint.
		disabled.Set(false)
		pr.Frame()
		if focused != "first" {
			t.Fatalf("after enabling AutoFocus, focused = %q, want first", focused)
		}

		// User moves focus to "second" via Tab, then component rebuilds and moves!
		pr.Key("tab")
		if focused != "second" {
			t.Fatalf("after Tab, focused = %q, want second", focused)
		}
		tick.Set(1)
		pr.Frame()
		tick.Set(2)
		pr.Frame()
		if focused != "second" {
			t.Fatalf("rebuild stole focus back to %q, want second", focused)
		}
	})

	t.Run("Shortcut registers primary and Added chords while painted", func(t *testing.T) {
		shown := ggui.State(true)
		saves, cancels := 0, 0
		saveChord := ggui.MustChord("ctrl+s")
		escChord := ggui.MustChord("escape")

		pr := ggui.ProbeBuilder(func() ggui.Widget {
			return ggui.If(shown, func() ggui.Widget {
				return Shortcut(Box().Size(80, 30), saveChord, func() { saves++ }).
					Add(escChord, func() { cancels++ })
			})
		}, ggui.Sz(200, 100))
		defer pr.Close()
		pr.Frame()

		pr.Key("ctrl+s")
		pr.Key("escape")
		if saves != 1 || cancels != 1 {
			t.Fatalf("saves=%d cancels=%d, want 1, 1", saves, cancels)
		}

		shown.Set(false)
		pr.Frame()
		pr.Key("ctrl+s")
		pr.Key("escape")
		if saves != 1 || cancels != 1 {
			t.Fatalf("unmounted Shortcut still fired: saves=%d cancels=%d", saves, cancels)
		}
	})

	t.Run("FadeEdges fades all configured sides and skips layers when zero", func(t *testing.T) {
		img := ggfx.NewImage(100, 80)
		defer img.Deallocate()
		fe := FadeEdges(Box().Size(100, 80).Fill(color.White), 0)
		pr := ggui.NewProbe(topLeft(fe), ggui.Sz(100, 80))
		defer pr.Close()
		pr.Draw(img)
		if pr.Layers() != 0 {
			t.Fatalf("zero FadeEdges used %d layers, want 0", pr.Layers())
		}

		// Vertical-only fade uses 1 layer.
		fe.Sides(16, 0)
		pr.Draw(img)
		if pr.Layers() != 1 || fe.insets != (ggui.EdgeInsets{Top: 16, Bottom: 16}) {
			t.Fatalf("vertical FadeEdges: layers=%d insets=%+v, want 1 and {16 0 16 0}", pr.Layers(), fe.insets)
		}

		// Horizontal-only fade uses 1 layer.
		fe.Sides(0, 24)
		pr.Draw(img)
		if pr.Layers() != 1 || fe.insets != (ggui.EdgeInsets{Left: 24, Right: 24}) {
			t.Fatalf("horizontal FadeEdges: layers=%d insets=%+v, want 1 and {0 24 0 24}", pr.Layers(), fe.insets)
		}

		// Four-sided fade composes vertical + horizontal fades in 2 layers.
		fe.Sides(10, 20, 30, 40)
		pr.Draw(img)
		if pr.Layers() != 2 || fe.insets != (ggui.EdgeInsets{Top: 10, Right: 20, Bottom: 30, Left: 40}) {
			t.Fatalf("4-sided FadeEdges: layers=%d insets=%+v, want 2 and {10 20 30 40}", pr.Layers(), fe.insets)
		}

		// Property watching invalidates cached layout when Insets change.
		mp, _, layouts := measuredPropertyProbe(fe)
		defer mp.Close()
		mp.Frame()
		before := *layouts
		fe.Insets(ggui.EdgeInsets{Top: 8, Right: 8, Bottom: 8, Left: 8})
		mp.Frame()
		if *layouts == before {
			t.Fatal("FadeEdges.Insets did not trigger property.Watch invalidation")
		}
	})

	t.Run("Semantics wraps child node and follows BindName", func(t *testing.T) {
		label := ggui.State("Primary nav")
		sw := Semantics(Text("Home"), ggui.RoleToolbar, "Initial").BindName(label)
		pr := ggui.NewProbe(sw, ggui.Sz(200, 60))
		defer pr.Close()

		tree := pr.Semantics().String()
		if !strings.Contains(tree, "Primary nav") || !strings.Contains(tree, "Home") {
			t.Fatalf("Semantics tree missing bound name or child:\n%s", tree)
		}
		label.Set("Updated nav")
		if got := pr.Semantics().String(); !strings.Contains(got, "Updated nav") {
			t.Fatalf("Semantics did not follow BindName:\n%s", got)
		}
		// Literal Name detaches BindName per api-conventions.md.
		sw.Name("Static nav")
		label.Set("Ignored")
		if got := pr.Semantics().String(); !strings.Contains(got, "Static nav") || strings.Contains(got, "Ignored") {
			t.Fatalf("Name did not detach BindName:\n%s", got)
		}

		defer func() {
			if v := recover(); v == nil || !strings.Contains(v.(string), "non-nil reader") {
				t.Fatalf("BindName(nil) panic = %v, want non-nil reader panic", v)
			}
		}()
		sw.BindName(nil)
	})
}

// The dashes of a border lie in the border whatever a box is asked for:
// along the middle of it, so nowhere outside the box, and nowhere at all
// rather than at a point that is not a number.
func FuzzBoxDashedBorderGeometry(f *testing.F) {
	f.Add(120.0, 60.0, 12.0, 12.0, 2.0, 8.0, 6.0, 0.0)
	f.Add(10.0, 10.0, 100.0, 0.0, 1.0, 0.001, 0.001, 1.0)
	f.Add(0.0, 50.0, -5.0, 9.0, 4.0, math.NaN(), 4.0, 0.0)
	f.Add(300.0, 80.0, 24.0, 40.0, 3.0, 20.0, math.Inf(1), 1.0)
	f.Add(90.0, 90.0, 45.0, 3.0, 30.0, 7.0, 5.0, 5.0)
	f.Add(64.0, 48.0, 8.0, 24.0, 16.0, 4.0, 4.0, math.Inf(1))

	red := color.NRGBA{R: 255, A: 255}
	f.Fuzz(func(t *testing.T, w, h, radius, other, border, dash, gap, shape float64) {
		// Two radii, on opposite corners, so that corners differ.
		corners := ggui.Corners{TopLeft: radius, TopRight: other, BottomRight: radius, BottomLeft: other}
		box := Box().Size(w, h).Corners(corners).Border(border, red).Dashed(dash, gap)
		sz := box.Layout(ggui.Loose(ggui.Sz(500, 500)), ggui.Env{})
		at := ggui.Rct(ggui.Pt(3, 5), sz)
		var dst ggui.Canvas
		box.Paint(dst.WithCornerShape(ggui.CornerShape(shape)), at)
		if box.deco == nil {
			return
		}
		b := box.deco.dashes.path.Bounds()
		if math.IsNaN(b.Origin.X) || math.IsNaN(b.Origin.Y) || math.IsNaN(b.Size.W) || math.IsNaN(b.Size.H) {
			t.Fatalf("dashes with bounds that are not numbers: %+v", b)
		}
		const slack = 1e-6
		if b != (ggui.Rect{}) && (b.Origin.X < at.Origin.X-slack || b.Origin.Y < at.Origin.Y-slack ||
			b.Origin.X+b.Size.W > at.Origin.X+at.Size.W+slack || b.Origin.Y+b.Size.H > at.Origin.Y+at.Size.H+slack) {
			t.Fatalf("dashes at %+v leave the box at %+v", b, at)
		}
	})
}
