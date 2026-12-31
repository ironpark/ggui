package widget

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
)

func TestHugAndAlignBehavior(t *testing.T) {
	t.Parallel()

	t.Run("Column Center header does not crush body", func(t *testing.T) {
		var headerRect, bodyRect ggui.Rect
		col := Column(
			Center(probe(80, 24, &headerRect)),
			probe(200, 100, &bodyRect),
		).Stretch()
		size := col.Layout(ggui.Tight(ggui.Sz(400, 600)), ggui.Env{})
		col.Paint(nil, ggui.Rct(ggui.Point{}, size))

		// Center gets Hug: AxisY from Column and Stretched MinW=MaxW=400 across,
		// so it centers header horizontally in 400px and hugs vertically to 24px.
		if headerRect != ggui.Rct(ggui.Pt(160, 0), ggui.Sz(80, 24)) {
			t.Fatalf("headerRect = %+v, want (160,0) 80x24", headerRect)
		}
		if bodyRect.Origin.Y != 24 || bodyRect.Size.H != 100 {
			t.Fatalf("bodyRect = %+v, want y=24 h=100 (must not be crushed)", bodyRect)
		}
	})

	t.Run("Expanded Center fills full area and centers child", func(t *testing.T) {
		var emptyRect ggui.Rect
		col := Column(
			Expanded(Center(probe(80, 20, &emptyRect))),
		).Stretch()
		size := col.Layout(ggui.Tight(ggui.Sz(400, 600)), ggui.Env{})
		col.Paint(nil, ggui.Rct(ggui.Point{}, size))

		if emptyRect != ggui.Rct(ggui.Pt(160, 290), ggui.Sz(80, 20)) {
			t.Fatalf("emptyRect = %+v, want (160,290) 80x20", emptyRect)
		}
	})

	t.Run("Hug HugX HugY proxies control per-axis expansion on Align and Scroll", func(t *testing.T) {
		var childRect ggui.Rect
		loose := ggui.Loose(ggui.Sz(300, 200))

		if got := Hug(Align(probe(40, 20, &childRect))).Layout(loose, ggui.Env{}); got != ggui.Sz(40, 20) {
			t.Fatalf("Hug(Align) = %+v, want 40x20", got)
		}
		if got := HugX(Align(probe(40, 20, &childRect))).Layout(loose, ggui.Env{}); got != ggui.Sz(40, 200) {
			t.Fatalf("HugX(Align) = %+v, want 40x200", got)
		}
		if got := HugY(Align(probe(40, 20, &childRect))).Layout(loose, ggui.Env{}); got != ggui.Sz(300, 20) {
			t.Fatalf("HugY(Align) = %+v, want 300x20", got)
		}

		// Vertical Scroll hugs height with HugY and width with HugX.
		if got := HugY(Scroll(EmptyBox().Size(120, 45))).Layout(loose, ggui.Env{}); got != ggui.Sz(300, 45) {
			t.Fatalf("HugY(Scroll) = %+v, want 300x45", got)
		}
		if got := HugX(Scroll(EmptyBox().Size(120, 500))).Layout(loose, ggui.Env{}); got != ggui.Sz(120, 200) {
			t.Fatalf("HugX(Scroll) = %+v, want 120x200", got)
		}
		if got := Hug(Scroll(EmptyBox().Size(120, 45))).Layout(loose, ggui.Env{}); got != ggui.Sz(120, 45) {
			t.Fatalf("Hug(Scroll) = %+v, want 120x45", got)
		}
		// Horizontal Scroll hugs width with HugX.
		if got := HugX(Scroll(EmptyBox().Size(90, 30)).Horizontal()).Layout(loose, ggui.Env{}); got != ggui.Sz(90, 30) {
			t.Fatalf("HugX(Horizontal Scroll) = %+v, want 90x30", got)
		}
	})

	t.Run("Popup measures content with finite Hug constraints", func(t *testing.T) {
		var seen ggui.Constraints
		content := Align(ggui.FromFuncs(
			func(c ggui.Constraints, _ ggui.Env) ggui.Size {
				seen = c
				return c.Constrain(ggui.Sz(110, 42))
			},
			func(*ggui.Canvas, ggui.Rect) {},
		))
		pop := Popup(EmptyBox().Size(60, 24), content).MatchAnchorWidth(false).Animated(false)
		pop.Show()
		p := ggui.NewProbe(Align(pop).Top().Left(), ggui.Sz(500, 400))
		defer p.Close()
		p.Frame()

		if seen.Hug != ggui.AxisBoth {
			t.Fatalf("Popup content received Hug=%v, want AxisBoth", seen.Hug)
		}
		if pop.Rect().Size != ggui.Sz(110, 42) {
			t.Fatalf("Popup content size = %+v, want 110x42 (must hug, not inflate to screen)", pop.Rect().Size)
		}
	})
}

func TestNilAndTypedNilChildPanics(t *testing.T) {
	t.Parallel()

	ok := EmptyBox()
	if ok.Child() != nil {
		t.Fatal("EmptyBox().Child() != nil")
	}

	var typedNil *BoxWidget
	var nilColorSrc *ggui.StateValue[color.Color]
	var nilFloatSrc *ggui.StateValue[float64]

	constructors := []struct {
		name string
		fn   func(ggui.Widget)
	}{
		{"Box", func(w ggui.Widget) { Box(w) }},
		{"Padding", func(w ggui.Widget) { Padding(w, 4) }},
		{"Align", func(w ggui.Widget) { Align(w) }},
		{"Center", func(w ggui.Widget) { Center(w) }},
		{"Contain", func(w ggui.Widget) { Contain(w) }},
		{"Hug", func(w ggui.Widget) { Hug(w) }},
		{"HugX", func(w ggui.Widget) { HugX(w) }},
		{"HugY", func(w ggui.Widget) { HugY(w) }},
		{"Fill", func(w ggui.Widget) { Fill(w) }},
		{"FillX", func(w ggui.Widget) { FillX(w) }},
		{"FillY", func(w ggui.Widget) { FillY(w) }},
		{"Scroll", func(w ggui.Widget) { Scroll(w) }},
		{"Pointer", func(w ggui.Widget) { Pointer(w) }},
		{"Tap", func(w ggui.Widget) { Tap(w, func(ggui.UI) {}) }},
		{"Focus", func(w ggui.Widget) { Focus(w) }},
		{"Styled", func(w ggui.Widget) { Styled(w) }},
		{"Opacity", func(w ggui.Widget) { Opacity(w, 0.5) }},
		{"Blur", func(w ggui.Widget) { Blur(w, 4) }},
		{"Transform", func(w ggui.Widget) { Transform(w) }},
		{"ClipPath", func(w ggui.Widget) { ClipPath(w, func(ggui.Rect) *ggui.Path { return &ggui.Path{} }) }},
		{"ClipOval", func(w ggui.Widget) { ClipOval(w) }},
		{"ClipRoundRect", func(w ggui.Widget) { ClipRoundRect(w, 4) }},
		{"Mask.shape", func(w ggui.Widget) { Mask(w, ok) }},
		{"Mask.fill", func(w ggui.Widget) { Mask(ok, w) }},
		{"AspectRatio", func(w ggui.Widget) { AspectRatio(1, w) }},
		{"Transition", func(w ggui.Widget) { Transition(w) }},
		{"PopIn", func(w ggui.Widget) { PopIn(w) }},
		{"Presence", func(w ggui.Widget) { Presence(ggui.Const(true), w) }},
		{"Reveal", func(w ggui.Widget) { Reveal(ggui.Const(true), w) }},
		{"Popup.anchor", func(w ggui.Widget) { Popup(w, ok) }},
		{"Popup.content", func(w ggui.Widget) { Popup(ok, w) }},
		{"AutoFocus", func(w ggui.Widget) { AutoFocus(w) }},
		{"Shortcut", func(w ggui.Widget) { Shortcut(w, ggui.MustChord("escape"), func() {}) }},
		{"FadeEdges", func(w ggui.Widget) { FadeEdges(w, 8) }},
		{"Semantics", func(w ggui.Widget) { Semantics(w, ggui.RoleGroup, "g") }},
		{"Within", func(w ggui.Widget) { Within(w) }},
		{"Sticky.header", func(w ggui.Widget) { Sticky(w, ok) }},
		{"Sticky.body", func(w ggui.Widget) { Sticky(ok, w) }},
		{"SelectionArea", func(w ggui.Widget) { SelectionArea(w) }},
		{"DragSource", func(w ggui.Widget) { DragSource(w, 1) }},
		{"DropZone", func(w ggui.Widget) { DropZone(w, func(Dropped[int]) {}) }},
		{"ReorderHandle", func(w ggui.Widget) { ReorderHandle(w) }},
		{"Responsive.wide", func(w ggui.Widget) { Responsive(600, w, ok) }},
		{"Responsive.narrow", func(w ggui.Widget) { Responsive(600, ok, w) }},
		{"Flex", func(w ggui.Widget) { Flex(w, 1) }},
		{"Expanded", func(w ggui.Widget) { Expanded(w) }},
		{"Flexible", func(w ggui.Widget) { Flexible(w) }},
		{"Shrinkable", func(w ggui.Widget) { Shrinkable(w) }},
		{"Stack.Over", func(w ggui.Widget) { Stack(ok).Over(w) }},
		{"Stack.Under", func(w ggui.Widget) { Stack(ok).Under(w) }},
		{"Column", func(w ggui.Widget) { Column(ok, w) }},
		{"Row", func(w ggui.Widget) { Row(w) }},
		{"Stack", func(w ggui.Widget) { Stack(ok, w) }},
		{"Wrap", func(w ggui.Widget) { Wrap(w) }},
		{"Grid", func(w ggui.Widget) { Grid(2, ok, w) }},
	}

	assertPanics := func(t *testing.T, label string, fn func()) {
		t.Helper()
		defer func() {
			if recover() == nil {
				t.Errorf("%s did not panic", label)
			}
		}()
		fn()
	}

	for _, tc := range constructors {
		assertPanics(t, tc.name+"(nil)", func() { tc.fn(nil) })
		assertPanics(t, tc.name+"(typedNil)", func() { tc.fn(typedNil) })
	}

	// Paint-channel Bind* setters must also reject nil / typed-nil sources.
	assertPanics(t, "Box.BindFill(nil)", func() { EmptyBox().BindFill(nil) })
	assertPanics(t, "Box.BindFill(typedNil)", func() { EmptyBox().BindFill(nilColorSrc) })
	assertPanics(t, "Box.BindBorderColor(nil)", func() { EmptyBox().BindBorderColor(nil) })
	assertPanics(t, "Box.BindBorderColor(typedNil)", func() { EmptyBox().BindBorderColor(nilColorSrc) })
	assertPanics(t, "Box.BindRadius(nil)", func() { EmptyBox().BindRadius(nil) })
	assertPanics(t, "Box.BindRadius(typedNil)", func() { EmptyBox().BindRadius(nilFloatSrc) })
	assertPanics(t, "Box.BindOutlineColor(nil)", func() { EmptyBox().BindOutlineColor(nil) })
	assertPanics(t, "Box.BindOutlineColor(typedNil)", func() { EmptyBox().BindOutlineColor(nilColorSrc) })
	assertPanics(t, "Text.BindColor(nil)", func() { Text("hi").BindColor(nil) })
	assertPanics(t, "Text.BindColor(typedNil)", func() { Text("hi").BindColor(nilColorSrc) })
}

func TestBoxBorderInsetOutlineLimitsAndZeroLength(t *testing.T) {
	t.Parallel()

	t.Run("Border reserves border-box inset and shifts child and baseline", func(t *testing.T) {
		var childRect ggui.Rect
		b := Box(probe(80, 40, &childRect)).Pad(6).Border(4, color.Black)
		got := b.Layout(ggui.Loose(ggui.Sz(400, 400)), ggui.Env{})
		if got != ggui.Sz(100, 60) {
			t.Fatalf("Border box size = %+v, want 100x60", got)
		}
		b.Paint(nil, ggui.Rct(ggui.Pt(5, 7), got))
		if childRect != ggui.Rct(ggui.Pt(15, 17), ggui.Sz(80, 40)) {
			t.Fatalf("child painted at %+v, want (15,17) 80x40", childRect)
		}

		// Baseline includes both top padding and border width.
		txt := Text("Hello")
		bt := Box(txt).Pad(6).Border(4, color.Black)
		bt.Layout(ggui.Loose(ggui.Sz(200, 100)), ggui.Env{})
		tb, ok1 := txt.Baseline()
		bb, ok2 := bt.Baseline()
		if !ok1 || !ok2 || !closeTo(bb, tb+10) {
			t.Fatalf("box baseline = %v (%v), want text baseline %v + 10", bb, ok2, tb)
		}
	})

	t.Run("Outline does not reserve layout space", func(t *testing.T) {
		var childRect ggui.Rect
		b := Box(probe(80, 40, &childRect)).Pad(6).Outline(4, color.Black)
		got := b.Layout(ggui.Loose(ggui.Sz(400, 400)), ggui.Env{})
		if got != ggui.Sz(92, 52) {
			t.Fatalf("Outline box size = %+v, want 92x52", got)
		}
		b.Paint(nil, ggui.Rct(ggui.Pt(5, 7), got))
		if childRect != ggui.Rct(ggui.Pt(11, 13), ggui.Sz(80, 40)) {
			t.Fatalf("child painted at %+v, want (11,13) 80x40", childRect)
		}
	})

	t.Run("Two-layer invariant under Column.Stretch in 1200px vs 480px", func(t *testing.T) {
		var formRect ggui.Rect
		form := ggui.FromFuncs(
			func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(c.MaxW, 50)) },
			func(_ *ggui.Canvas, r ggui.Rect) { formRect = r },
		)
		box := Box(form).MaxWidth(640).Fill(color.White)
		col := Column(box).Stretch()

		// In 1200px window: Column slot is 1200, box renders at 640, form is 640 wide.
		szWide := col.Layout(ggui.Tight(ggui.Sz(1200, 400)), ggui.Env{})
		col.Paint(nil, ggui.Rct(ggui.Point{}, szWide))
		if szWide.W != 1200 {
			t.Fatalf("wide Column width = %v, want 1200", szWide.W)
		}
		if box.renderSize.W != 640 {
			t.Fatalf("wide box.renderSize.W = %v, want 640", box.renderSize.W)
		}
		if formRect.Size.W != 640 {
			t.Fatalf("wide form width = %v, want 640", formRect.Size.W)
		}

		// In 480px window: box shrinks cleanly to 480.
		szNarrow := col.Layout(ggui.Tight(ggui.Sz(480, 400)), ggui.Env{})
		col.Paint(nil, ggui.Rct(ggui.Point{}, szNarrow))
		if szNarrow.W != 480 || box.renderSize.W != 480 || formRect.Size.W != 480 {
			t.Fatalf("narrow widths = col:%v render:%v form:%v, want all 480", szNarrow.W, box.renderSize.W, formRect.Size.W)
		}
	})

	t.Run("Px(0) is distinct from Auto and MinWidth/MinHeight apply", func(t *testing.T) {
		var r ggui.Rect
		loose := ggui.Loose(ggui.Sz(300, 200))

		// Auto sizes to child (80x40).
		b := Box(probe(80, 40, &r))
		if got := b.Layout(loose, ggui.Env{}); got != ggui.Sz(80, 40) {
			t.Fatalf("Auto size = %+v, want 80x40", got)
		}

		// Width(0) is explicit Px(0), not Auto.
		b.Width(0)
		if got := b.Layout(loose, ggui.Env{}); got != ggui.Sz(0, 40) {
			t.Fatalf("Width(0) size = %+v, want 0x40", got)
		}
		b.AutoWidth()
		if got := b.Layout(loose, ggui.Env{}); got != ggui.Sz(80, 40) {
			t.Fatalf("after AutoWidth size = %+v, want 80x40", got)
		}

		// Height(0) is explicit Px(0), not Auto.
		b.Height(0)
		if got := b.Layout(loose, ggui.Env{}); got != ggui.Sz(80, 0) {
			t.Fatalf("Height(0) size = %+v, want 80x0", got)
		}
		b.AutoHeight()

		// MaxWidth(0) caps to 0px; AutoMaxWidth removes cap.
		b.MaxWidth(0)
		if got := b.Layout(loose, ggui.Env{}); got != ggui.Sz(0, 40) {
			t.Fatalf("MaxWidth(0) size = %+v, want 0x40", got)
		}
		b.AutoMaxWidth()
		if got := b.Layout(loose, ggui.Env{}); got != ggui.Sz(80, 40) {
			t.Fatalf("after AutoMaxWidth size = %+v, want 80x40", got)
		}

		// MinWidth and MinHeight expand small child up to minimums.
		b.MinWidth(120).MinHeight(65)
		if got := b.Layout(loose, ggui.Env{}); got != ggui.Sz(120, 65) {
			t.Fatalf("MinWidth/MinHeight size = %+v, want 120x65", got)
		}
	})
}

func TestPaintChannelZeroLayoutsAndPartialDamage(t *testing.T) {
	t.Parallel()

	fillSig := ggui.State[color.Color](color.NRGBA{R: 255, G: 0, B: 0, A: 255})
	borderSig := ggui.State[color.Color](color.NRGBA{R: 0, G: 0, B: 255, A: 255})
	outlineSig := ggui.State[color.Color](color.NRGBA{R: 0, G: 255, B: 0, A: 255})
	radiusSig := ggui.State(4.0)
	textColSig := ggui.State[color.Color](color.NRGBA{R: 255, G: 255, B: 255, A: 255})

	card := Box(Text("Hi").BindColor(textColSig)).
		Size(100, 40).
		BindFill(fillSig).
		Border(2, color.Black).
		BindBorderColor(borderSig).
		Outline(1, color.Black).
		BindOutlineColor(outlineSig).
		BindRadius(radiusSig)

	root := Column(
		EmptyBox().Size(200, 50).Fill(color.NRGBA{R: 30, G: 30, B: 30, A: 255}),
		card,
	)

	p := ggui.NewProbe(root, ggui.Sz(300, 200)).Strict()
	defer p.Close()

	p.Frame()
	if got := p.LayoutCount(); got != 1 {
		t.Fatalf("initial LayoutCount = %d, want 1", got)
	}

	// Updating BindFill triggers 0 layouts + partial damage covering the card alone.
	reactive.Set[color.Color](fillSig, color.NRGBA{R: 0, G: 200, B: 0, A: 255})
	p.Frame()
	if got := p.LayoutCount(); got != 1 {
		t.Fatalf("after BindFill update: LayoutCount = %d, want 1 (0 additional layouts)", got)
	}
	dmg := p.LastPaintDamage()
	if len(dmg) == 0 {
		t.Fatal("after BindFill update: expected non-empty partial paint damage")
	}
	wantCardRect := ggui.Rct(ggui.Pt(0, 50), ggui.Sz(100, 40))
	if !slices.Contains(dmg, wantCardRect) {
		t.Fatalf("after BindFill update: damage = %+v, want %+v", dmg, wantCardRect)
	}

	// Updating BindBorderColor, BindOutlineColor, BindRadius, and Text.BindColor all cost 0 layouts.
	reactive.Set[color.Color](borderSig, color.NRGBA{R: 255, G: 255, B: 0, A: 255})
	p.Frame()
	if p.LayoutCount() != 1 {
		t.Fatalf("after BindBorderColor update: LayoutCount = %d, want 1", p.LayoutCount())
	}

	reactive.Set[color.Color](outlineSig, color.NRGBA{R: 255, G: 0, B: 255, A: 255})
	p.Frame()
	if p.LayoutCount() != 1 {
		t.Fatalf("after BindOutlineColor update: LayoutCount = %d, want 1", p.LayoutCount())
	}

	reactive.Set(radiusSig, 12.0)
	p.Frame()
	if p.LayoutCount() != 1 {
		t.Fatalf("after BindRadius update: LayoutCount = %d, want 1", p.LayoutCount())
	}

	reactive.Set[color.Color](textColSig, color.NRGBA{R: 10, G: 20, B: 30, A: 255})
	p.Frame()
	if p.LayoutCount() != 1 {
		t.Fatalf("after Text.BindColor update: LayoutCount = %d, want 1", p.LayoutCount())
	}
	if len(p.LastPaintDamage()) == 0 {
		t.Fatal("after Text.BindColor update: expected partial paint damage")
	}

	// Verify actual drawn pixels reflect the updated BindFill color with 0 layouts.
	img := ggfx.NewImage(100, 40)
	defer img.Deallocate()
	pxSig := ggui.State[color.Color](color.NRGBA{R: 200, G: 0, B: 0, A: 255})
	pp := ggui.NewProbe(EmptyBox().Size(100, 40).BindFill(pxSig), ggui.Sz(100, 40))
	defer pp.Close()
	pp.Draw(img)
	beforeLayouts := pp.LayoutCount()
	reactive.Set[color.Color](pxSig, color.NRGBA{R: 0, G: 0, B: 220, A: 255})
	pp.Draw(img)
	if pp.LayoutCount() != beforeLayouts {
		t.Fatalf("Draw after BindFill update ran layout: %d -> %d", beforeLayouts, pp.LayoutCount())
	}
}

func TestStackOverAndUnderOrderAndInsets(t *testing.T) {
	t.Parallel()

	var order []string
	var underRect, baseRect, over1Rect, over2Rect ggui.Rect

	rec := func(name string, w, h float64, dst *ggui.Rect) ggui.Widget {
		return ggui.FromFuncs(
			func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(w, h)) },
			func(_ *ggui.Canvas, r ggui.Rect) {
				order = append(order, name)
				*dst = r
			},
		)
	}

	st := Stack(rec("base", 200, 100, &baseRect)).
		Under(rec("under", 999, 999, &underRect)).
		Over(rec("over1", 999, 999, &over1Rect)).
		Over(rec("over2", 999, 999, &over2Rect), ggui.EdgeInsets{Top: 8, Right: 12, Bottom: 4, Left: 6})

	size := st.Layout(ggui.Loose(ggui.Sz(800, 600)), ggui.Env{})
	if size != ggui.Sz(200, 100) {
		t.Fatalf("Stack size = %+v, want 200x100 (Under/Over must not inflate base)", size)
	}
	st.Paint(nil, ggui.Rct(ggui.Pt(10, 20), size))

	wantOrder := []string{"under", "base", "over1", "over2"}
	if !slices.Equal(order, wantOrder) {
		t.Fatalf("paint order = %v, want %v", order, wantOrder)
	}
	if underRect != ggui.Rct(ggui.Pt(10, 20), ggui.Sz(200, 100)) {
		t.Fatalf("underRect = %+v, want (10,20) 200x100", underRect)
	}
	if baseRect != ggui.Rct(ggui.Pt(10, 20), ggui.Sz(200, 100)) {
		t.Fatalf("baseRect = %+v, want (10,20) 200x100", baseRect)
	}
	if over1Rect != ggui.Rct(ggui.Pt(10, 20), ggui.Sz(200, 100)) {
		t.Fatalf("over1Rect = %+v, want (10,20) 200x100", over1Rect)
	}
	if over2Rect != ggui.Rct(ggui.Pt(16, 28), ggui.Sz(182, 88)) {
		t.Fatalf("over2Rect = %+v, want (16,28) 182x88", over2Rect)
	}
}

// A negative inset grows an Over layer past the stack's edge, the way a
// status dot hangs off the corner of an avatar; an inset that is no number
// counts for none.
func TestStackOverNegativeInsetsReachPastTheStack(t *testing.T) {
	t.Parallel()

	var base, out, bad ggui.Rect
	rec := func(dst *ggui.Rect) ggui.Widget {
		return ggui.FromFuncs(
			func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(999, 999)) },
			func(_ *ggui.Canvas, r ggui.Rect) { *dst = r },
		)
	}
	st := Stack(Box(rec(&base)).Size(32, 32)).
		Over(rec(&out), ggui.EdgeInsets{Top: -2, Right: -3, Bottom: -4, Left: -5}).
		Over(rec(&bad), ggui.EdgeInsets{Top: math.NaN(), Right: math.Inf(1), Bottom: math.Inf(-1), Left: 6})

	size := st.Layout(ggui.Loose(ggui.Sz(800, 600)), ggui.Env{})
	if size != ggui.Sz(32, 32) {
		t.Fatalf("Stack size = %+v, want 32x32: a layer reaching out must not grow it", size)
	}
	st.Paint(nil, ggui.Rct(ggui.Pt(10, 20), size))

	if want := ggui.Rct(ggui.Pt(5, 18), ggui.Sz(40, 38)); out != want {
		t.Fatalf("layer with negative insets = %+v, want %+v", out, want)
	}
	if want := ggui.Rct(ggui.Pt(16, 20), ggui.Sz(26, 32)); bad != want {
		t.Fatalf("layer with insets that are no number = %+v, want %+v", bad, want)
	}
}

func TestFlowRoleProxyPassThroughAndMisplacedPanic(t *testing.T) {
	t.Parallel()

	// Compile-time assertions on FlexItem value type.
	var fi FlexItem = Expanded(EmptyBox())
	var _ ggui.Widget = fi
	var _ ggui.Baseliner = fi
	var _ ggui.Vacant = fi
	var _ ggui.ProxyWidget = fi

	t.Run("RoleOf and Row transparently penetrate all transparent proxies", func(t *testing.T) {
		envKey := ggui.NewEnvKey[int]("test-env")
		show := ggui.State(true)

		var rIf, rOp, rTap, rComp, rStable, rHug, rCached, rProv, rTrans, rClip ggui.Rect
		row := Row(
			ggui.If(show, func() ggui.Widget { return Expanded(probe(1, 20, &rIf)) }),
			Opacity(Expanded(probe(1, 20, &rOp)), 0.5),
			Tap(Expanded(probe(1, 20, &rTap)), func(ggui.UI) {}),
			ggui.Component(func(ggui.Build) ggui.Widget { return Expanded(probe(1, 20, &rComp)) }),
			ggui.Stable(Expanded(probe(1, 20, &rStable))),
			Hug(Expanded(probe(1, 20, &rHug))),
			ggui.Cached(Expanded(probe(1, 20, &rCached))),
			ggui.Provide(envKey, 1, Expanded(probe(1, 20, &rProv))),
			Transition(Expanded(probe(1, 20, &rTrans))),
			ClipRoundRect(Expanded(probe(1, 20, &rClip)), 4),
		)

		p := ggui.NewProbe(row, ggui.Sz(500, 40))
		defer p.Close()
		p.Frame()

		// 10 Expanded children sharing 500px -> 50px each.
		for name, rect := range map[string]ggui.Rect{
			"If":         rIf,
			"Opacity":    rOp,
			"Tap":        rTap,
			"Component":  rComp,
			"Stable":     rStable,
			"Hug":        rHug,
			"Cached":     rCached,
			"Provide":    rProv,
			"Transition": rTrans,
			"Clip":       rClip,
		} {
			if !closeTo(rect.Size.W, 50) {
				t.Errorf("%s wrapped Expanded got width %v, want 50", name, rect.Size.W)
			}
		}

		// Toggling If to false redistributes 500px across the remaining 9 Expanded children.
		reactive.Set(show, false)
		p.Frame()
		if !closeTo(rOp.Size.W, 500.0/9.0) {
			t.Fatalf("after If=false, Opacity(Expanded) width = %v, want %v", rOp.Size.W, 500.0/9.0)
		}

		// Deeply nested proxies preserve Flex weight.
		nested := Opacity(Tap(ggui.Stable(ggui.Component(func(ggui.Build) ggui.Widget {
			return Flex(EmptyBox(), 3)
		})), func(ggui.UI) {}), 0.8)
		data, ok := ggui.RoleOf(FlexRole, nested)
		if !ok || data.Weight != 3 {
			t.Fatalf("RoleOf(FlexRole, nested) = (%+v, %v), want Weight=3, true", data, ok)
		}
	})

	t.Run("Misplaced Flex/Expanded/Flexible/Shrinkable/Spacer panics immediately", func(t *testing.T) {
		cases := []struct {
			name string
			w    ggui.Widget
		}{
			{"Box(Expanded)", Box(Expanded(EmptyBox()))},
			{"Box(Flexible)", Box(Flexible(EmptyBox()))},
			{"Box(Flex)", Box(Flex(EmptyBox(), 2))},
			{"Box(Shrinkable)", Box(Shrinkable(EmptyBox()))},
			{"Box(Spacer)", Box(Spacer())},
			{"Stack(Expanded)", Stack(Expanded(EmptyBox()))},
			{"Stack.Over(Expanded)", Stack(EmptyBox().Size(50, 50)).Over(Expanded(EmptyBox()))},
			{"Stack.Under(Spacer)", Stack(EmptyBox().Size(50, 50)).Under(Spacer())},
			{"Align(Expanded)", Align(Expanded(EmptyBox()))},
			{"Row(Box(Expanded))", Row(Box(Expanded(EmptyBox())))},
			{"Box(Opacity(Expanded))", Box(Opacity(Expanded(EmptyBox()), 0.5))},
			{"zero FlexItem", FlexItem{}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				defer func() {
					r := recover()
					if r == nil {
						t.Fatalf("%s did not panic", tc.name)
					}
					if msg := fmt.Sprint(r); !strings.Contains(msg, "must be placed inside a Row or Column") {
						t.Fatalf("%s panic = %q, want Row/Column placement message", tc.name, msg)
					}
				}()
				ggui.MeasureWidget(tc.w, ggui.Loose(ggui.Sz(200, 100)), ggui.Env{})
			})
		}
	})
}
