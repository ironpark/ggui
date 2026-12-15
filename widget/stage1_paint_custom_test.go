package widget_test

import (
	"image/color"
	"slices"
	"strings"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

type widthProbeNode struct {
	id         int
	layoutW    float64
	paintW     float64
	paintRect  ggui.Rect
	baseOffset float64
	vacant     bool
}

func (n *widthProbeNode) Layout(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
	if n.vacant {
		return ggui.Size{}
	}
	lc.Present()
	if n.baseOffset > 0 {
		lc.Baseline(n.baseOffset)
	}
	w := 20.0
	if c.MinW == c.MaxW {
		w = c.MaxW
	}
	n.layoutW = w
	return c.Constrain(ggui.Sz(w, 30))
}

func (n *widthProbeNode) Paint(pc *ggui.Paint) {
	n.paintW = pc.Rect().Size.W
	n.paintRect = pc.Rect()
	pc.Canvas().FillRect(pc.Rect(), color.NRGBA{R: uint8(50 * n.id), G: 100, B: 200, A: 255})
}

// TestStage1RowExpandedReusedCustomIdentityAndPerSlotBaseline verifies that
// Row(Expanded(sep), sep) mounts two distinct instances of the same Custom
// blueprint, matches each instance's Layout and Paint widths even though Flow
// measures rigid child 1 before flex child 0, and preserves per-slot Baseline
// and Vacant queries.
func TestStage1RowExpandedReusedCustomIdentityAndPerSlotBaseline(t *testing.T) {
	t.Parallel()

	var nodes []*widthProbeNode
	sep := ggui.Custom(func(*ggui.Mount) *widthProbeNode {
		n := &widthProbeNode{id: len(nodes) + 1}
		nodes = append(nodes, n)
		return n
	})

	p := ggui.NewProbe(widget.Row(widget.Expanded(sep), sep), ggui.Sz(200, 40)).Strict()
	defer p.Close()

	p.Frame()
	if len(nodes) != 2 {
		t.Fatalf("expected 2 distinct mounts for reused sep, got %d", len(nodes))
	}
	if nodes[0] == nodes[1] {
		t.Fatal("reused blueprint shared the same mounted node pointer")
	}
	// Rigid child (slot 1) was measured first (width=20), flex child (slot 0) second (width=180).
	for i, n := range nodes {
		if n.layoutW != n.paintW {
			t.Fatalf("node[%d] swapped between layout and paint! layoutW=%v paintW=%v rect=%+v",
				i, n.layoutW, n.paintW, n.paintRect)
		}
	}
	if !((nodes[0].layoutW == 20 && nodes[1].layoutW == 180) || (nodes[0].layoutW == 180 && nodes[1].layoutW == 20)) {
		t.Fatalf("unexpected widths: node0=%v node1=%v", nodes[0].layoutW, nodes[1].layoutW)
	}

	// Verify per-slot Baseline() and Vacant() on Row(sep1, sep2) with AlignBaseline.
	callIdx := 0
	var bNodes []*widthProbeNode
	baseSep := ggui.Custom(func(*ggui.Mount) *widthProbeNode {
		callIdx++
		n := &widthProbeNode{id: callIdx, baseOffset: float64(callIdx * 10)}
		bNodes = append(bNodes, n)
		return n
	})
	pb := ggui.NewProbe(widget.Row(baseSep, baseSep).Align(widget.AlignBaseline), ggui.Sz(200, 60)).Loose().Strict()
	defer pb.Close()
	pb.Frame()
	if len(bNodes) != 2 {
		t.Fatalf("expected 2 baseline mounts, got %d", len(bNodes))
	}
	// Child 0 has baseline=10, child 1 has baseline=20 -> child 0 must shift down by 10px!
	if bNodes[0].paintRect.Origin.Y != 10 || bNodes[1].paintRect.Origin.Y != 0 {
		t.Fatalf("expected per-slot baselines to align Y=(10, 0), got Y=(%v, %v)",
			bNodes[0].paintRect.Origin.Y, bNodes[1].paintRect.Origin.Y)
	}
}

// TestStage1StackUnderCustomIdentityMatches verifies Stack(fg).Under(bg) matches
// layout and paint mount identity even though Stack lays out children->under
// and paints under->children.
func TestStage1StackUnderCustomIdentityMatches(t *testing.T) {
	t.Parallel()

	var nodes []*widthProbeNode
	shared := ggui.Custom(func(*ggui.Mount) *widthProbeNode {
		n := &widthProbeNode{id: len(nodes) + 1}
		nodes = append(nodes, n)
		return n
	})

	// Same blueprint placed in BOTH Stack base child (slot 0) and Under (slot -1)!
	// Wrap base child in Padding(8) so base child gets width=104 while Under gets full width=120:
	// if Layout and Paint ever swapped instances, layoutW != paintW would fail immediately!
	st := widget.Stack(widget.Box(shared).Size(120, 40).Pad(8)).Under(shared)
	p := ggui.NewProbe(st, ggui.Sz(200, 100)).Loose().Strict()
	defer p.Close()

	p.Frame()
	if len(nodes) != 2 {
		t.Fatalf("expected 2 distinct mounts in Stack(child).Under(bg), got %d", len(nodes))
	}
	if nodes[0].layoutW != 104 || nodes[0].paintW != 104 {
		t.Fatalf("Stack base child (slot 0) mismatch: layoutW=%v paintW=%v (want 104, 104)",
			nodes[0].layoutW, nodes[0].paintW)
	}
	if nodes[1].layoutW != 120 || nodes[1].paintW != 120 {
		t.Fatalf("Stack under child (slot -1) mismatch: layoutW=%v paintW=%v (want 120, 120)",
			nodes[1].layoutW, nodes[1].paintW)
	}

	// Subsequent frame must not remount either node.
	p.Frame()
	if len(nodes) != 2 {
		t.Fatalf("expected no remount on frame 2, got %d mounts", len(nodes))
	}
}

// TestStage1StableRowSiblingComponentCacheHit verifies that inside
// Stable(Row(Component(customA), Component(customB))), when only Component B
// re-lays out and Component A hits its layout cache, Component A's Custom mount
// is neither collided with nor swept by Row's EndParentLayout.
func TestStage1StableRowSiblingComponentCacheHit(t *testing.T) {
	t.Parallel()

	var (
		mountsA, cleanupsA int
		mountsB, cleanupsB int
	)
	wSig := ggui.State(40.0)

	customA := ggui.Custom(func(m *ggui.Mount) *widthProbeNode {
		mountsA++
		m.OnCleanup(func() { cleanupsA++ })
		return &widthProbeNode{id: 1}
	})
	customB := ggui.Leaf(
		func(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
			lc.Present()
			return c.Constrain(ggui.Sz(lc.Get(wSig), 30))
		},
		func(pc *ggui.Paint) {
			pc.Canvas().FillRect(pc.Rect(), color.NRGBA{B: 200, A: 255})
		},
	)
	trackedB := ggui.Custom(func(m *ggui.Mount) *widthProbeNode {
		mountsB++
		m.OnCleanup(func() { cleanupsB++ })
		return &widthProbeNode{id: 2}
	})

	scene := ggui.Stable(widget.Row(
		ggui.Component(func(ggui.Build) ggui.Widget { return customA }),
		ggui.Component(func(ggui.Build) ggui.Widget { return widget.Row(trackedB, customB) }),
	).Gap(8))

	p := ggui.NewProbe(scene, ggui.Sz(300, 80)).Loose().Strict()
	defer p.Close()

	p.Frame()
	if mountsA != 1 || cleanupsA != 0 || mountsB != 1 || cleanupsB != 0 {
		t.Fatalf("frame 1: A=(%d,%d) B=(%d,%d)", mountsA, cleanupsA, mountsB, cleanupsB)
	}

	reactive.Set(wSig, 90.0)
	p.Frame()
	if mountsA != 1 || cleanupsA != 0 {
		t.Fatalf("Component A Custom mount disturbed on cache hit: mountsA=%d cleanupsA=%d", mountsA, cleanupsA)
	}
	if mountsB != 1 || cleanupsB != 0 {
		t.Fatalf("Component B Custom mount remounted: mountsB=%d cleanupsB=%d", mountsB, cleanupsB)
	}
}

// TestStage1PopupCustomNoRemountAcrossFrames verifies that
// Popup(anchor, Column(customA, customB)) mounts each Custom node ONCE across
// 10 consecutive frames with 0 cleanups and 0 remounts.
func TestStage1PopupCustomNoRemountAcrossFrames(t *testing.T) {
	t.Parallel()

	var (
		mountsA, mountsB int
		cleanups         int
	)
	customA := ggui.Custom(func(m *ggui.Mount) *widthProbeNode {
		mountsA++
		m.OnCleanup(func() { cleanups++ })
		return &widthProbeNode{id: 1}
	})
	customB := ggui.Custom(func(m *ggui.Mount) *widthProbeNode {
		mountsB++
		m.OnCleanup(func() { cleanups++ })
		return &widthProbeNode{id: 2}
	})

	open := ggui.State(true)
	rev := ggui.State(0)
	popup := widget.Popup(
		widget.Textf("Anchor %d", rev),
		widget.Column(customA, customB).Gap(4),
	).BindOpen(open).Animated(false)

	p := ggui.NewProbe(popup, ggui.Sz(300, 300)).Loose()
	defer p.Close()

	for i := range 10 {
		reactive.Set(rev, i)
		p.Frame()
	}
	if mountsA != 1 || mountsB != 1 || cleanups != 0 {
		t.Fatalf("Popup remounted Custom children across 10 frames! mountsA=%d mountsB=%d cleanups=%d (want 1, 1, 0)",
			mountsA, mountsB, cleanups)
	}
}

// TestStage1SameFrameBindFillAndLegacyPaintReader verifies that mutating BOTH
// Box.BindFill(col) AND a legacy Paint reader (ui.Progress AND a custom Paint
// .Get() widget) in the same frame updates BOTH with no stale pixels and passes
// Probe.Strict().
func TestStage1SameFrameBindFillAndLegacyPaintReader(t *testing.T) {
	t.Parallel()

	t.Run("BoxBindFillAndUIProgress", func(t *testing.T) {
		col := ggui.State[color.Color](color.NRGBA{R: 220, A: 255})
		prog := ggui.State(0.25)

		scene := widget.Column(
			widget.EmptyBox().Size(60, 40).BindFill(col),
			widget.EmptyBox().Size(60, 80), // > damageReach separation
			ui.Progress(prog),
		)

		p := ggui.NewProbe(scene, ggui.Sz(200, 200)).Strict()
		defer p.Close()

		p.Frame()

		// Paint-only Box.BindFill alone -> 0 layouts!
		reactive.Set[color.Color](col, color.NRGBA{G: 200, A: 255})
		p.Frame()
		if p.LayoutCount() != 1 {
			t.Fatalf("pure BindFill update ran layout: LayoutCount=%d, want 1", p.LayoutCount())
		}

		// Same-frame mutation of BOTH Box.BindFill AND ui.Progress -> BOTH must update!
		reactive.Set[color.Color](col, color.NRGBA{B: 220, A: 255})
		reactive.Set(prog, 0.75)
		p.Frame() // Probe.Strict() verifies pixels AND semantics Now=0.75!

		sem, ok := p.Semantics().Find(ggui.RoleProgress, "")
		if !ok || sem.Node.Now != 0.75 {
			t.Fatalf("ui.Progress semantics stale after same-frame update: ok=%v Now=%v, want 0.75", ok, sem.Node.Now)
		}
	})

	t.Run("BoxBindFillAndCustomLegacyPaintGet", func(t *testing.T) {
		col := ggui.State[color.Color](color.NRGBA{R: 200, A: 255})
		legacyCol := ggui.State[color.Color](color.NRGBA{G: 100, A: 255})
		var lastLegacyPainted color.Color

		legacyWidget := ggui.FromFuncs(
			func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(50, 40)) },
			func(dst *ggui.Canvas, r ggui.Rect) {
				c := reactive.Get(legacyCol)
				lastLegacyPainted = c
				dst.FillRect(r, c)
			},
		)

		scene := widget.Row(
			widget.EmptyBox().Size(40, 40).BindFill(col),
			widget.EmptyBox().Size(120, 40), // > damageReach separation
			legacyWidget,
		)

		p := ggui.NewProbe(scene, ggui.Sz(300, 100)).Loose().Strict()
		defer p.Close()

		p.Frame()

		// Mutate BOTH Box.BindFill AND legacyWidget's Paint .Get() in the SAME frame.
		wantLegacy := color.NRGBA{R: 50, G: 200, B: 250, A: 255}
		reactive.Set[color.Color](col, color.NRGBA{B: 255, A: 255})
		reactive.Set[color.Color](legacyCol, wantLegacy)
		p.Frame() // Probe.Strict() verifies BOTH updated with zero stale draws!

		if lastLegacyPainted != wantLegacy {
			t.Fatalf("legacy Paint reader was skipped! lastLegacyPainted=%v, want %v", lastLegacyPainted, wantLegacy)
		}
	})
}

// TestStage1TransformBoxBindFillWindowDamageAndShadowMargin verifies:
//   - Transform(Box.BindFill(col)).Translate(100, 100) records partial damage in
//     window coordinates (x+100, y+100) and passes Probe.Strict() with 0 layouts.
//   - Box with Shadow + BindRadius expands partial damage to cover the shadow margin.
func TestStage1TransformBoxBindFillWindowDamageAndShadowMargin(t *testing.T) {
	t.Parallel()

	t.Run("TransformTranslateWindowDamage", func(t *testing.T) {
		col := ggui.State[color.Color](color.NRGBA{R: 255, A: 255})
		// Layout rect of transformed box is (10, 15 40x30) -> translated by (100, 100)
		// gives window-coordinate damage (110, 115 40x30).
		scene := widget.Padding(
			widget.Row(
				widget.Transform(widget.EmptyBox().Size(40, 30).BindFill(col)).Translate(100, 100),
				widget.EmptyBox().Size(160, 30),
				widget.EmptyBox().Size(40, 30).Fill(color.NRGBA{G: 180, A: 255}),
			).Align(widget.AlignStart),
			15, 0, 0, 10,
		)

		p := ggui.NewProbe(scene, ggui.Sz(300, 200)).Strict()
		defer p.Close()

		p.Frame()
		if p.LayoutCount() != 1 {
			t.Fatalf("frame 1 LayoutCount=%d, want 1", p.LayoutCount())
		}

		reactive.Set[color.Color](col, color.NRGBA{B: 255, A: 255})
		p.Frame()
		if p.LayoutCount() != 1 {
			t.Fatalf("Transform BindFill update ran layout: LayoutCount=%d, want 1", p.LayoutCount())
		}
		dmg := p.LastPaintDamage()
		want := ggui.Rct(ggui.Pt(110, 115), ggui.Sz(40, 30))
		if !slices.Contains(dmg, want) {
			t.Fatalf("expected window-coordinate damage %v, got %v", want, dmg)
		}
	})

	t.Run("ShadowMarginOnBindRadius", func(t *testing.T) {
		rad := ggui.State(4.0)
		sh := ggui.ShadowStyle{
			Offset: ggui.Pt(2, 4),
			Blur:   10,
			Spread: 3,
			Color:  color.NRGBA{A: 128},
		}
		box := widget.EmptyBox().Size(60, 40).
			Fill(color.NRGBA{R: 200, G: 200, B: 200, A: 255}).
			Shadow(sh).
			BindRadius(rad)

		p := ggui.NewProbe(widget.Padding(box, 30), ggui.Sz(200, 200)).Loose().Strict()
		defer p.Close()

		p.Frame()
		reactive.Set(rad, 14.0)
		p.Frame()
		if p.LayoutCount() != 1 {
			t.Fatalf("BindRadius with shadow ran layout: LayoutCount=%d, want 1", p.LayoutCount())
		}
		dmg := p.LastPaintDamage()
		if len(dmg) != 1 {
			t.Fatalf("expected 1 shadow-expanded damage rect, got %v", dmg)
		}
		// Box rect is (30, 30 60x40); shadow offset=(2,4), pad=3+10+1=14 ->
		// shadow rect covers (18, 20) to (106, 88), strictly larger than boxRect!
		if dmg[0].Origin.X > 18 || dmg[0].Origin.Y > 20 ||
			dmg[0].Origin.X+dmg[0].Size.W < 106 || dmg[0].Origin.Y+dmg[0].Size.H < 88 {
			t.Fatalf("damage rect %v did not expand for shadow margin", dmg[0])
		}
	})
}

// TestStage1OffscreenScrolledBoxNoDirtyLoop verifies that mutating BindFill on
// a Box scrolled completely off-screen does NOT cause a permanent partial-repaint
// dirty loop on subsequent idle frames.
func TestStage1OffscreenScrolledBoxNoDirtyLoop(t *testing.T) {
	t.Parallel()

	col := ggui.State[color.Color](color.NRGBA{R: 255, A: 255})
	content := widget.Column(
		widget.EmptyBox().Size(100, 400).Fill(color.NRGBA{R: 40, G: 40, B: 40, A: 255}),
		widget.EmptyBox().Size(100, 40).BindFill(col), // off-screen at y=400..440
	)
	p := ggui.NewProbe(widget.Scroll(content), ggui.Sz(120, 100)).Strict()
	defer p.Close()

	p.Frame()

	// Mutate off-screen BindFill once.
	reactive.Set[color.Color](col, color.NRGBA{B: 255, A: 255})
	p.Frame()
	if p.LayoutCount() != 1 {
		t.Fatalf("off-screen BindFill ran layout: LayoutCount=%d, want 1", p.LayoutCount())
	}

	// Subsequent idle frames MUST NOT keep triggering partial repaints!
	p.Frame()
	if dmg := p.LastPaintDamage(); len(dmg) != 0 {
		t.Fatalf("permanent partial-repaint dirty loop on idle frame after off-screen BindFill change! damage=%v", dmg)
	}
	p.Frame()
	if dmg := p.LastPaintDamage(); len(dmg) != 0 {
		t.Fatalf("permanent partial-repaint dirty loop persisted on frame 4! damage=%v", dmg)
	}
}

// TestStage1TextWidgetStrictHeadlessDrawVerification verifies that TextWidget
// records headless text draws via Canvas.RecordStrictText so Probe.Strict()
// catches color/text mismatches even without a GPU image.
func TestStage1TextWidgetStrictHeadlessDrawVerification(t *testing.T) {
	t.Parallel()

	// Positive: Text.BindColor partial paint passes Probe.Strict() with 0 layouts.
	colSig := ggui.State[color.Color](color.NRGBA{R: 255, A: 255})
	p := ggui.NewProbe(widget.Text("Hello Strict").BindColor(colSig), ggui.Sz(200, 40)).Loose().Strict()
	defer p.Close()

	p.Frame()
	reactive.Set[color.Color](colSig, color.NRGBA{G: 200, B: 100, A: 255})
	p.Frame()
	if p.LayoutCount() != 1 {
		t.Fatalf("Text.BindColor ran layout: LayoutCount=%d, want 1", p.LayoutCount())
	}

	// Negative: silently mutate a non-reactive TextWidget color while another
	// widget triggers a partial repaint -> Probe.Strict() MUST catch the stale
	// headless TextWidget draw!
	boxCol := ggui.State[color.Color](color.NRGBA{R: 100, A: 255})
	txt := widget.Text("Stale Target").Color(color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	scene := widget.Row(
		widget.EmptyBox().Size(40, 30).BindFill(boxCol),
		widget.EmptyBox().Size(120, 30), // > damageReach separation
		txt,
	)
	p2 := ggui.NewProbe(scene, ggui.Sz(300, 60)).Loose().Strict()
	defer p2.Close()

	p2.Frame()
	// Trigger partial repaint on box only, while mutating txt's color directly
	// (bypassing reactive layout invalidation so txt is skipped on partial paint).
	reactive.Set[color.Color](boxCol, color.NRGBA{B: 255, A: 255})
	txt.Color(color.NRGBA{R: 255, G: 0, B: 0, A: 255})

	var panicMsg string
	func() {
		defer func() {
			if r := recover(); r != nil {
				if s, ok := r.(string); ok {
					panicMsg = s
				}
			}
		}()
		p2.Frame()
	}()
	if !strings.Contains(panicMsg, "paint mismatch") {
		t.Fatalf("expected Probe.Strict() to catch headless TextWidget color mismatch, got panic=%q", panicMsg)
	}
}
