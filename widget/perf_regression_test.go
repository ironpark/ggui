package widget

import (
	"fmt"
	"image/color"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
)

// TestNoRepaintOnIdlePointerEvents verifies that no-op pointer events (idle
// moves, redundant hover checks, taps/ups that change nothing) call
// ggui.NoRepaint() so the window skips painting completely (FrameSkipped),
// and that TextInput wheel scroll triggers scoped partial damage rather than
// RepaintAll.
// Runs without t.Parallel because WindowProbe inspects global frame paint state.
func TestNoRepaintOnIdlePointerEvents(t *testing.T) {
	t.Run("TextInput", func(t *testing.T) {
		var sb strings.Builder
		for i := range 30 {
			if i > 0 {
				sb.WriteByte('\n')
			}
			fmt.Fprintf(&sb, "line %02d of multiline editor", i)
		}
		var ti *TextInputWidget
		p := ggui.NewWindowProbe(func() ggui.Widget {
			ti = TextInput(ggui.State(sb.String())).Multiline()
			return Column(Box(ti).Size(200, 80))
		}, ggui.Sz(400, 300))
		defer p.Close()
		p.Step(0)

		// Idle pointer move inside the text input should skip painting completely.
		p.Move(ggui.Pt(40, 20))
		if fr := p.Step(16 * time.Millisecond); fr.Painted != ggui.FrameSkipped {
			t.Fatalf("idle PointerMove over TextInput painted %v (damage=%v), want FrameSkipped", fr.Painted, fr.Damage)
		}
		p.Move(ggui.Pt(45, 22))
		if fr := p.Step(16 * time.Millisecond); fr.Painted != ggui.FrameSkipped {
			t.Fatalf("second idle PointerMove over TextInput painted %v (damage=%v), want FrameSkipped", fr.Painted, fr.Damage)
		}

		// Wheel scroll should damage only the text input rect (FramePartial, not FrameWhole).
		p.Scroll(ggui.Pt(40, 20), ggui.Pt(0, -4))
		if fr := p.Step(16 * time.Millisecond); fr.Painted != ggui.FramePartial {
			t.Fatalf("TextInput wheel scroll painted %v (damage=%v), want FramePartial", fr.Painted, fr.Damage)
		}
		if ti.scroll <= 0 {
			t.Fatalf("TextInput did not scroll on wheel event")
		}
	})

	t.Run("Lines", func(t *testing.T) {
		items := ggui.State([]string{"alpha", "beta", "gamma", "delta"})
		p := ggui.NewWindowProbe(func() ggui.Widget {
			return Scroll(Lines(items, func(s string) []TextSpan { return []TextSpan{Span(s)} }))
		}, ggui.Sz(200, 100))
		defer p.Close()
		p.Step(0)
		p.Run(16*time.Millisecond, 10)

		p.Move(ggui.Pt(30, 15))
		if fr := p.Step(16 * time.Millisecond); fr.Painted != ggui.FrameSkipped {
			t.Fatalf("idle PointerMove over Lines painted %v (damage=%v), want FrameSkipped", fr.Painted, fr.Damage)
		}
	})

	t.Run("Within", func(t *testing.T) {
		hovered := false
		p := ggui.NewWindowProbe(func() ggui.Widget {
			return Column(Within(EmptyBox().Size(100, 60)).OnHover(func(v bool) { hovered = v }))
		}, ggui.Sz(200, 100))
		defer p.Close()
		p.Step(0)

		// Enter triggers OnHover(true).
		p.Move(ggui.Pt(20, 20))
		p.Step(16 * time.Millisecond)
		if !hovered {
			t.Fatal("Within OnHover(true) did not fire on PointerEnter")
		}
		// Subsequent moves inside the same Within should skip painting.
		p.Move(ggui.Pt(30, 25))
		if fr := p.Step(16 * time.Millisecond); fr.Painted != ggui.FrameSkipped {
			t.Fatalf("idle PointerMove inside Within painted %v (damage=%v), want FrameSkipped", fr.Painted, fr.Damage)
		}
		// Exit triggers OnHover(false).
		p.Move(ggui.Pt(150, 80))
		p.Step(16 * time.Millisecond)
		if hovered {
			t.Fatal("Within OnHover(false) did not fire on PointerExit")
		}
	})

	t.Run("PopupSink", func(t *testing.T) {
		open := ggui.State(true)
		var pop *PopupWidget
		p := ggui.NewWindowProbe(func() ggui.Widget {
			pop = Popup(EmptyBox().Size(60, 20), EmptyBox().Size(120, 80)).BindOpen(open)
			return pop
		}, ggui.Sz(300, 200))
		defer p.Close()
		p.Step(0)

		// Move over popup content (hits popupSink): should skip painting.
		at := pop.rect.Origin.Add(ggui.Pt(20, 20))
		p.Move(at)
		if fr := p.Step(16 * time.Millisecond); fr.Painted != ggui.FrameSkipped {
			t.Fatalf("idle PointerMove over popupSink painted %v (damage=%v), want FrameSkipped", fr.Painted, fr.Damage)
		}
		p.Move(at.Add(ggui.Pt(5, 5)))
		if fr := p.Step(16 * time.Millisecond); fr.Painted != ggui.FrameSkipped {
			t.Fatalf("second idle PointerMove over popupSink painted %v (damage=%v), want FrameSkipped", fr.Painted, fr.Damage)
		}
	})

	t.Run("ScrollThumb", func(t *testing.T) {
		var s *ScrollWidget
		p := ggui.NewWindowProbe(func() ggui.Widget {
			s = Scroll(EmptyBox().Size(200, 1000))
			return s
		}, ggui.Sz(200, 100))
		defer p.Close()
		p.Step(0)
		if s.thumbHit.Empty() {
			t.Fatal("expected visible scroll thumb")
		}
		// Enter thumb once and let hover animation settle.
		at := s.thumbHit.Origin.Add(ggui.Pt(s.thumbHit.Size.W/2, 4))
		p.Move(at)
		p.Run(16*time.Millisecond, 60)

		// Moving slightly along the already-hovered thumb should skip painting.
		p.Move(at.Add(ggui.Pt(0, 2)))
		if fr := p.Step(16 * time.Millisecond); fr.Painted != ggui.FrameSkipped {
			t.Fatalf("idle PointerMove on hovered scrollThumb painted %v (damage=%v), want FrameSkipped", fr.Painted, fr.Damage)
		}
	})

	t.Run("SelectionAreaUnchangedExtend", func(t *testing.T) {
		a := SelectionArea(Column(
			RichText(Span("first paragraph")).Selectable(),
			RichText(Span("second paragraph")).Selectable(),
		))
		p := ggui.NewProbe(a, ggui.Sz(200, 100))
		defer p.Close()
		p.Frame()
		a.anchor = a.texts[0]
		a.anchorAt = 2
		a.extend(a.texts[1], 5)
		p.Frame()
		beforeWhole := p.WholeRepaints()
		a.extend(a.texts[1], 5)
		if p.WholeRepaints() != beforeWhole {
			t.Fatalf("unchanged SelectionArea.extend triggered RepaintAll")
		}
	})
}

// TestTextInputA11yIncrementalMatchesFresh verifies that incremental runs()
// updates match full measureRuns() bit-for-bit across random edits, line
// splits/joins, CRLF, wrap width changes, and RTL text.
func TestTextInputA11yIncrementalMatchesFresh(t *testing.T) {
	t.Parallel()
	r := rand.New(rand.NewPCG(7, 13))
	var sb strings.Builder
	for i := range 25 {
		if i > 0 {
			sb.WriteByte('\n')
		}
		fmt.Fprintf(&sb, "line %02d hello world foo bar baz", i)
	}
	w := TextInput(ggui.State(sb.String())).Multiline()
	paintFrame(w, ggui.Sz(180, 120))
	_ = w.runs()

	checkSame := func(step int, op string) {
		t.Helper()
		got, want := w.runs(), w.measureRuns()
		for i := range want {
			want[i].Rect.Origin = want[i].Rect.Origin.Add(w.rect.Origin).Sub(ggui.Pt(w.scrollX, w.scroll))
		}
		if !slices.EqualFunc(got, want, func(a, b ggui.TextRun) bool {
			return a.Start == b.Start && a.End == b.End && a.Rect == b.Rect && slices.Equal(a.Stops, b.Stops)
		}) {
			t.Fatalf("step %d (%s): incremental runs != fresh measureRuns\ngot len=%d want len=%d", step, op, len(got), len(want))
		}
	}

	snippets := []string{"a", "xyz ", "\n", "\r\n", "longer wrapped words here ", "שלום ", "é", ""}
	for step := range 150 {
		n := len(w.ed.Text)
		switch r.IntN(6) {
		case 0, 1: // insert at random valid rune offset
			pos := w.ed.Snap(r.IntN(n + 1))
			w.ed.MoveTo(pos, false)
			w.ed.Replace(snippets[r.IntN(len(snippets))])
			checkSame(step, "insert")
		case 2: // replace random range
			a := w.ed.Snap(r.IntN(n + 1))
			b := w.ed.Snap(r.IntN(n + 1))
			w.ed.MoveTo(a, false)
			w.ed.MoveTo(b, true)
			w.ed.Replace(snippets[r.IntN(len(snippets))])
			checkSame(step, "replace")
		case 3: // undo
			w.ed.Undo()
			checkSame(step, "undo")
		case 4: // redo
			w.ed.Redo()
			checkSame(step, "redo")
		case 5: // change wrap width
			paintFrame(w, ggui.Sz(float64(100+r.IntN(160)), 120))
			checkSame(step, "resize")
		}
	}
}

// simplifySamplesRef is the original brute-force reference for simplifySamples.
func simplifySamplesRef(v []float64, tol float64) []int {
	lo, hi := v[0], v[0]
	for _, x := range v {
		lo, hi = min(lo, x), max(hi, x)
	}
	if hi-lo <= tol {
		return []int{0}
	}
	fitsRef := func(i, j int) bool {
		for m := i + 1; m < j; m++ {
			f := float64(m-i) / float64(j-i)
			if math.Abs(v[i]+(v[j]-v[i])*f-v[m]) > tol {
				return false
			}
		}
		return true
	}
	keep := []int{0}
	from := 0
	for from < len(v)-1 {
		to := from + 1
		for next := to + 1; next < len(v) && fitsRef(from, next); next++ {
			to = next
		}
		keep = append(keep, to)
		from = to
	}
	return keep
}

func TestSVGSimplifySamplesEquivalence(t *testing.T) {
	t.Parallel()
	rng := rand.New(rand.NewPCG(101, 202))
	curves := []struct {
		name string
		v    []float64
		tol  float64
	}{
		{"single", []float64{5}, 0.1},
		{"two_same", []float64{5, 5.05}, 0.1},
		{"two_diff", []float64{0, 10}, 0.1},
		{"linear_1200", func() []float64 {
			v := make([]float64, 1200)
			for i := range v {
				v[i] = float64(i) * 0.75
			}
			return v
		}(), svgTolPixels},
		{"sine_1200", func() []float64 {
			v := make([]float64, 1200)
			for i := range v {
				v[i] = 100 * math.Sin(float64(i)*2*math.Pi/1200)
			}
			return v
		}(), svgTolPixels},
		{"step_100", func() []float64 {
			v := make([]float64, 100)
			for i := 50; i < 100; i++ {
				v[i] = 42
			}
			return v
		}(), 0.2},
	}
	for c := range 30 {
		n := 2 + rng.IntN(200)
		v := make([]float64, n)
		val := 0.0
		for i := range v {
			val += (rng.Float64() - 0.5) * 4
			v[i] = val
		}
		curves = append(curves, struct {
			name string
			v    []float64
			tol  float64
		}{fmt.Sprintf("rand_%d", c), v, 0.01 + rng.Float64()*2})
	}
	for _, tc := range curves {
		got := simplifySamples(tc.v, tc.tol)
		want := simplifySamplesRef(tc.v, tc.tol)
		if !slices.Equal(got, want) {
			t.Errorf("%s: got %v, want %v", tc.name, got, want)
		}
		// Verify error bound on every kept segment.
		for k := 0; k+1 < len(got); k++ {
			i, j := got[k], got[k+1]
			for m := i + 1; m < j; m++ {
				f := float64(m-i) / float64(j-i)
				if err := math.Abs(tc.v[i] + (tc.v[j]-tc.v[i])*f - tc.v[m]); err > tc.tol+1e-9 {
					t.Fatalf("%s: segment [%d,%d] error at %d is %v > tol %v", tc.name, i, j, m, err, tc.tol)
				}
			}
		}
	}
}

func TestTextInputColorsMultiAndSinglePiece(t *testing.T) {
	t.Parallel()
	doc := "hello world\nsecond line\nthird line"
	red := color.RGBA{R: 255, A: 255}
	blue := color.RGBA{B: 255, A: 255}
	w := TextInput(ggui.State(doc)).Multiline().Colors(func(s string) []TextColor {
		return []TextColor{
			{Start: 0, End: 5, Color: red},
			{Start: 6, End: 11, Color: blue},
			{Start: 12, End: 23, Color: red}, // whole line 2 single piece
		}
	})
	p := ggui.NewProbe(w, ggui.Sz(200, 100))
	defer p.Close()
	p.Frame()
	// Also test single-line with Colors.
	w1 := TextInput(ggui.State("abc def ghi")).Colors(func(s string) []TextColor {
		return []TextColor{{Start: 0, End: 3, Color: red}, {Start: 8, End: 11, Color: blue}}
	})
	p1 := ggui.NewProbe(w1, ggui.Sz(200, 40))
	defer p1.Close()
	p1.Frame()
}

// TestStickyDoesNotInvalidateCachedSiblingOnScroll verifies that StickyWidget
// reads horizontal orientation from scrollPortOf(env) rather than calling
// ScrollViewportOf(env), so it does not set viewportRead=true and invalidate
// CachedWidget siblings or descendants on every scroll frame.
func TestStickyDoesNotInvalidateCachedSiblingOnScroll(t *testing.T) {
	t.Parallel()
	t.Run("vertical", func(t *testing.T) {
		t.Parallel()
		siblingLayouts := 0
		bodyLayouts := 0
		cachedSibling := ggui.Cached(ggui.FromFuncs(
			func(c ggui.Constraints, _ ggui.Env) ggui.Size {
				siblingLayouts++
				return c.Constrain(ggui.Sz(100, 40))
			},
			func(*ggui.Canvas, ggui.Rect) {},
		))
		cachedBody := ggui.Cached(ggui.FromFuncs(
			func(c ggui.Constraints, _ ggui.Env) ggui.Size {
				bodyLayouts++
				return c.Constrain(ggui.Sz(100, 300))
			},
			func(*ggui.Canvas, ggui.Rect) {},
		))
		sticky := Sticky(EmptyBox().Size(100, 20), cachedBody)
		offset := ggui.State(0.0)
		p := ggui.NewProbe(Scroll(Column(sticky, cachedSibling)).BindOffset(offset), ggui.Sz(100, 100))
		defer p.Close()
		p.Frame()
		if siblingLayouts != 1 || bodyLayouts != 1 {
			t.Fatalf("initial layouts: sibling=%d body=%d, want 1, 1", siblingLayouts, bodyLayouts)
		}
		if sticky.Pinned() {
			t.Fatal("sticky pinned at offset 0")
		}
		for _, off := range []float64{30, 60, 120} {
			reactive.Set(offset, off)
			p.Frame()
			if !sticky.Pinned() {
				t.Fatalf("sticky not pinned at offset %v", off)
			}
			if siblingLayouts != 1 {
				t.Fatalf("Cached sibling invalidated on scroll to %v: layouts=%d, want 1", off, siblingLayouts)
			}
			if bodyLayouts != 1 {
				t.Fatalf("Cached sticky body invalidated on scroll to %v: layouts=%d, want 1", off, bodyLayouts)
			}
		}
	})

	t.Run("horizontal", func(t *testing.T) {
		t.Parallel()
		siblingLayouts := 0
		cachedSibling := ggui.Cached(ggui.FromFuncs(
			func(c ggui.Constraints, _ ggui.Env) ggui.Size {
				siblingLayouts++
				return c.Constrain(ggui.Sz(40, 100))
			},
			func(*ggui.Canvas, ggui.Rect) {},
		))
		sticky := Sticky(EmptyBox().Size(20, 100), EmptyBox().Size(300, 100))
		offset := ggui.State(0.0)
		p := ggui.NewProbe(Scroll(Row(sticky, cachedSibling)).Horizontal().BindOffset(offset), ggui.Sz(100, 100))
		defer p.Close()
		p.Frame()
		if siblingLayouts != 1 {
			t.Fatalf("initial horizontal sibling layouts=%d, want 1", siblingLayouts)
		}
		reactive.Set(offset, 50)
		p.Frame()
		if !sticky.Pinned() {
			t.Fatal("horizontal sticky did not pin")
		}
		if siblingLayouts != 1 {
			t.Fatalf("Cached sibling invalidated on horizontal scroll: layouts=%d, want 1", siblingLayouts)
		}
	})

	t.Run("viewport_fallback_without_port", func(t *testing.T) {
		t.Parallel()
		sticky := Sticky(EmptyBox().Size(20, 40), EmptyBox().Size(80, 40))
		env := (ggui.Env{}).With(viewportKey, ScrollViewport{Horizontal: true})
		got := sticky.Layout(ggui.Loose(ggui.Sz(200, 200)), env)
		if !sticky.horizontal || got != ggui.Sz(100, 200) {
			t.Fatalf("fallback horizontal=%v size=%v, want true (100x200)", sticky.horizontal, got)
		}
	})
}

// TestBoxDashedBorderScrollReusesLocalDashes verifies that translating a
// dashed Box (e.g. while scrolling) keeps the local dash path untouched and
// translates its cached GPU stroke mask via StrokePathAt without re-running
// Contour/dashAlong or mutating Path.
func TestBoxDashedBorderScrollReusesLocalDashes(t *testing.T) {
	t.Parallel()
	red := color.NRGBA{R: 255, A: 255}
	box := EmptyBox().Size(120, 60).Radius(16).Border(4, red).Dashed(12, 8)
	box.Layout(ggui.Tight(ggui.Sz(120, 60)), ggui.Env{})

	img := ggfx.NewImage(200, 200)
	defer img.Deallocate()
	c := &ggui.Canvas{Image: img}

	r1 := ggui.Rct(ggui.Pt(10, 10), ggui.Sz(120, 60))
	box.Paint(c, r1)
	if box.deco == nil || box.deco.dashes.whole || box.deco.dashes.path.Bounds().Empty() {
		t.Fatal("expected local dash path to be cached")
	}
	key1 := box.deco.dashes.key
	bounds1 := box.deco.dashes.path.Bounds()

	// Stamp a sentinel into the cached contour line; if Contour runs again on
	// scroll, the sentinel will be overwritten.
	sentinel := ggui.Pt(-99999, -88888)
	box.deco.dashes.line[0] = sentinel

	r2 := ggui.Rct(ggui.Pt(10, 42), ggui.Sz(120, 60))
	box.Paint(c, r2)
	if box.deco.dashes.key != key1 {
		t.Fatalf("dashKey changed on origin shift: %+v -> %+v", key1, box.deco.dashes.key)
	}
	if box.deco.dashes.line[0] != sentinel {
		t.Fatal("Contour/dashAlong rebuilt on scroll origin shift")
	}
	if bounds2 := box.deco.dashes.path.Bounds(); bounds2 != bounds1 {
		t.Fatalf("local dash path bounds changed on scroll: got %+v, want %+v", bounds2, bounds1)
	}

	// Scrolling to another origin leaves the cached path untouched without rebuilding.
	box.deco.dashes.path.Reset()
	r3 := ggui.Rct(ggui.Pt(10, 74), ggui.Sz(120, 60))
	box.Paint(c, r3)
	if got := box.deco.dashes.path.Bounds(); got != (ggui.Rect{}) {
		t.Fatalf("scroll frame rebuilt dashed path: %+v", got)
	}
}

// TestPopupPlaceBesideNoCacheThrash verifies that PopupWidget.placeBeside
// probes max(room, other, 0) first so wide content does not thrash its layout
// cache twice per paint frame while open, while still flipping sides properly.
func TestPopupPlaceBesideNoCacheThrash(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		anchorAt ggui.Point
		side     PopupSide
		wantSide PopupSide
	}{
		{"right_stays_clamped", ggui.Pt(100, 100), PopupRight, PopupRight},
		{"right_flips_left", ggui.Pt(260, 100), PopupRight, PopupLeft},
		{"left_flips_right", ggui.Pt(40, 100), PopupLeft, PopupRight},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			layouts := 0
			content := ggui.Cached(ggui.FromFuncs(
				func(c ggui.Constraints, _ ggui.Env) ggui.Size {
					layouts++
					return c.Constrain(ggui.Sz(280, 60))
				},
				func(*ggui.Canvas, ggui.Rect) {},
			))
			pop := Popup(EmptyBox().Size(40, 20), content).Side(tc.side).Animated(false)
			root := Padding(pop, tc.anchorAt.Y, 0, 0, tc.anchorAt.X)
			p := ggui.NewProbe(Align(root).At(0, 0), ggui.Sz(340, 240))
			defer p.Close()
			pop.Show()
			p.Frame()
			if pop.placed != tc.wantSide {
				t.Fatalf("placed on %v, want %v", pop.placed, tc.wantSide)
			}
			if layouts != 1 {
				t.Fatalf("content laid out %d times on first open frame, want 1", layouts)
			}
			// Subsequent paint frames while open must hit the single-entry cache.
			p.Frame()
			p.Frame()
			if layouts != 1 {
				t.Fatalf("content layout cache thrashed across paint frames: layouts=%d, want 1", layouts)
			}
		})
	}
}

// TestCompositeBoundVisualsSkipLayout verifies that bound visual properties on
// OpacityWidget, BackdropBlurWidget, and BlurWidget read on the Paint channel,
// skipping Layout and triggering FramePartial with proper damage bounds.
func TestCompositeBoundVisualsSkipLayout(t *testing.T) {
	t.Run("Opacity", func(t *testing.T) {
		alpha := ggui.State(0.8)
		layouts := 0
		tg := &tapTarget{size: ggui.Sz(40, 40)}
		var op *OpacityWidget
		p := ggui.NewWindowProbe(func() ggui.Widget {
			child := ggui.FromFuncs(
				func(c ggui.Constraints, env ggui.Env) ggui.Size {
					layouts++
					return tg.Layout(c, env)
				},
				tg.Paint,
			)
			op = Opacity(child, 1).BindOpacity(alpha)
			return Column(op, EmptyBox().Size(100, 100))
		}, ggui.Sz(300, 200))
		defer p.Close()
		p.Step(0)
		if layouts != 1 || op.shown != 0.8 {
			t.Fatalf("initial layouts=%d shown=%v, want 1, 0.8", layouts, op.shown)
		}

		// Active fades strictly within (0, 1) skip Layout and paint partially.
		for _, next := range []float64{0.5, 0.25, 0.6} {
			reactive.Set(alpha, next)
			fr := p.Step(16 * time.Millisecond)
			if fr.Painted != ggui.FramePartial {
				t.Fatalf("opacity=%v painted %v, want FramePartial", next, fr.Painted)
			}
			if layouts != 1 {
				t.Fatalf("opacity=%v triggered Layout (layouts=%d, want 1)", next, layouts)
			}
			if op.shown != next {
				t.Fatalf("opacity=%v: shown=%v", next, op.shown)
			}
		}

		// Crossing into endpoints 0 or 1 falls back to whole paint so child
		// transforms/shadows outside r.Grow(damageReach) stay exact.
		for _, next := range []float64{0.0, 1.0} {
			reactive.Set(alpha, next)
			fr := p.Step(16 * time.Millisecond)
			if fr.Painted != ggui.FrameWhole {
				t.Fatalf("opacity=%v painted %v, want FrameWhole", next, fr.Painted)
			}
			if op.shown != next {
				t.Fatalf("opacity=%v: shown=%v", next, op.shown)
			}
		}

		// Transition to 0 and verify child still takes input.
		reactive.Set(alpha, 0.0)
		p.Step(16 * time.Millisecond)
		p.Click(ggui.Pt(10, 10))
		p.Step(16 * time.Millisecond)
		if len(tg.taps()) != 1 {
			t.Fatalf("invisible bound Opacity child taps=%d, want 1", len(tg.taps()))
		}
	})

	t.Run("BackdropBlur", func(t *testing.T) {
		sigma := ggui.State(10.0)
		layouts := 0
		var bb *BackdropBlurWidget
		p := ggui.NewWindowProbe(func() ggui.Widget {
			child := ggui.FromFuncs(
				func(c ggui.Constraints, _ ggui.Env) ggui.Size {
					layouts++
					return c.Constrain(ggui.Sz(50, 30))
				},
				func(*ggui.Canvas, ggui.Rect) {},
			)
			bb = BackdropBlur(child, 0).Radius(8).BindSigma(sigma)
			return Column(bb, EmptyBox().Size(100, 100))
		}, ggui.Sz(300, 200))
		defer p.Close()
		p.Step(0)
		if layouts != 1 || bb.shown != 10 {
			t.Fatalf("initial layouts=%d shown=%v, want 1, 10", layouts, bb.shown)
		}
		// Shrinking sigma or turning off fits inside the previous halo and skips Layout.
		for _, next := range []float64{4.0, 2.0, 0.0} {
			reactive.Set(sigma, next)
			fr := p.Step(16 * time.Millisecond)
			if fr.Painted != ggui.FramePartial {
				t.Fatalf("backdrop sigma=%v painted %v, want FramePartial", next, fr.Painted)
			}
			if layouts != 1 {
				t.Fatalf("backdrop sigma=%v triggered Layout (layouts=%d, want 1)", next, layouts)
			}
			if bb.shown != next {
				t.Fatalf("backdrop sigma=%v: shown=%v", next, bb.shown)
			}
		}
		// Turning on from 0 or widening the blur halo falls back to FrameWhole.
		for _, next := range []float64{4.0, 10.0} {
			reactive.Set(sigma, next)
			fr := p.Step(16 * time.Millisecond)
			if fr.Painted != ggui.FrameWhole {
				t.Fatalf("backdrop sigma=%v painted %v, want FrameWhole", next, fr.Painted)
			}
			if bb.shown != next {
				t.Fatalf("backdrop sigma=%v: shown=%v", next, bb.shown)
			}
		}
	})

	t.Run("Blur", func(t *testing.T) {
		sigma := ggui.State(4.0)
		layouts := 0
		var bl *BlurWidget
		p := ggui.NewWindowProbe(func() ggui.Widget {
			child := ggui.FromFuncs(
				func(c ggui.Constraints, _ ggui.Env) ggui.Size {
					layouts++
					return c.Constrain(ggui.Sz(40, 30))
				},
				func(*ggui.Canvas, ggui.Rect) {},
			)
			bl = Blur(child, 0).BindSigma(sigma)
			return Padding(bl, 40)
		}, ggui.Sz(300, 200))
		defer p.Close()
		p.Step(0)
		if layouts != 1 || bl.shown != 4 {
			t.Fatalf("initial layouts=%d shown=%v, want 1, 4", layouts, bl.shown)
		}
		reactive.Set(sigma, 2.0)
		fr := p.Step(16 * time.Millisecond)
		if fr.Painted != ggui.FramePartial {
			t.Fatalf("blur sigma=2 painted %v, want FramePartial", fr.Painted)
		}
		if layouts != 1 {
			t.Fatalf("blur sigma=2 triggered Layout (layouts=%d, want 1)", layouts)
		}
		if bl.shown != 2 {
			t.Fatalf("blur shown=%v, want 2", bl.shown)
		}
		// Previous sigma was 4 -> damage must cover rect (40,40,40,30) grown by ceil(3*4)=12.
		wantHalo := ggui.Rct(ggui.Pt(40, 40), ggui.Sz(40, 30)).Grow(12)
		covered := false
		for _, d := range fr.Damage {
			if d.Intersect(wantHalo) == wantHalo {
				covered = true
			}
		}
		if !covered {
			t.Fatalf("blur partial damage %v does not cover 3*sigma halo %v", fr.Damage, wantHalo)
		}
	})

	t.Run("StrictDiff", func(t *testing.T) {
		t.Parallel()
		alpha := ggui.State(0.8)
		blurSigma := ggui.State(3.0)
		glassSigma := ggui.State(6.0)
		root := Column(
			Opacity(EmptyBox().Size(40, 20).Fill(color.White), 1).BindOpacity(alpha),
			Blur(EmptyBox().Size(40, 20).Fill(color.Black), 0).BindSigma(blurSigma),
			BackdropBlur(EmptyBox().Size(40, 20), 0).BindSigma(glassSigma),
		)
		p := ggui.NewProbe(topLeft(root), ggui.Sz(200, 200)).Strict()
		defer p.Close()
		p.Frame()
		reactive.Set(alpha, 0.3)
		reactive.Set(blurSigma, 1.5)
		reactive.Set(glassSigma, 10.0)
		p.Frame()
		reactive.Set(alpha, 0.0)
		reactive.Set(blurSigma, 0.0)
		reactive.Set(glassSigma, 0.0)
		p.Frame()
	})
}

// TestStaticTextfCachesFormatAndDynamicTracks verifies that Textf with only
// static arguments formats once without allocating textOpts, while Textf with
// reactive or env-dependent sources (State, Derived, Lifted, Bind) continues
// to evaluate dynamically on Layout.
func TestStaticTextfCachesFormatAndDynamicTracks(t *testing.T) {
	t.Parallel()
	c := ggui.Loose(ggui.Sz(300, 100))

	staticTxt := Textf("count=%d label=%s", 42, "ok")
	if staticTxt.opts != nil || staticTxt.formatted {
		t.Fatalf("static Textf allocated opts=%v formatted=%v", staticTxt.opts, staticTxt.formatted)
	}
	if staticTxt.String() != "count=42 label=ok" {
		t.Fatalf("static Textf String() = %q", staticTxt.String())
	}
	staticTxt.Layout(c, ggui.Env{})
	if staticTxt.String() != "count=42 label=ok" || staticTxt.opts != nil {
		t.Fatalf("static Textf after Layout: %q, opts=%v", staticTxt.String(), staticTxt.opts)
	}

	// Dynamic State + Derived.
	n := ggui.State(3)
	doubled := ggui.Map(n, func(v int) int { return v * 2 })
	dynTxt := Textf("%d->%d", n, doubled)
	if !dynTxt.formatted || dynTxt.opts == nil {
		t.Fatal("dynamic Textf should retain formatted opts")
	}
	dynTxt.Layout(c, ggui.Env{})
	if dynTxt.String() != "3->6" {
		t.Fatalf("dynamic Textf got %q, want 3->6", dynTxt.String())
	}
	reactive.Set(n, 5)
	dynTxt.Layout(c, ggui.Env{})
	if dynTxt.String() != "5->10" {
		t.Fatalf("dynamic Textf after update got %q, want 5->10", dynTxt.String())
	}

	// Env-dependent Lifted source.
	key := ggui.NewEnvKey[string]("tag")
	lift := ggui.NewLift(func(r ggui.Read, _ struct{}) string {
		v, _ := r.Env().Get(key)
		return v
	}).Bind(struct{}{})
	envTxt := Textf("tag=%s", lift)
	if !envTxt.formatted {
		t.Fatal("Lifted Textf should remain dynamic")
	}
	envTxt.Layout(c, (ggui.Env{}).With(key, "A"))
	if envTxt.String() != "tag=A" {
		t.Fatalf("Lifted Textf env A got %q", envTxt.String())
	}
	envTxt.Layout(c, (ggui.Env{}).With(key, "B"))
	if envTxt.String() != "tag=B" {
		t.Fatalf("Lifted Textf env B got %q", envTxt.String())
	}

	// Func binding (implements readAny and AnyReader).
	bVal := ggui.State("x")
	b := ggui.Bind(func(r ggui.Read) string { return r.Get(bVal) }, func(ggui.UI, string) {})
	bindTxt := Textf("b=%s", b)
	if !bindTxt.formatted {
		t.Fatal("Bind Textf should remain dynamic")
	}
	bindTxt.Layout(c, ggui.Env{})
	if bindTxt.String() != "b=x" {
		t.Fatalf("Bind Textf got %q, want b=x", bindTxt.String())
	}
	reactive.Set(bVal, "y")
	bindTxt.Layout(c, ggui.Env{})
	if bindTxt.String() != "b=y" {
		t.Fatalf("Bind Textf after update got %q, want b=y", bindTxt.String())
	}
}

// TestTextWrapDirtyInvalidation verifies that removing duplicate fields from
// wrapKey still rewraps whenever text, style, wrap mode, ellipsis, maxLines,
// lineHeight, or direction change.
func TestTextWrapDirtyInvalidation(t *testing.T) {
	t.Parallel()
	c := ggui.Loose(ggui.Sz(60, 400))
	w := Text("one two three four five six")
	s1 := w.Layout(c, ggui.Env{})
	if len(w.lines) < 2 {
		t.Fatalf("expected wrapped multiline text, got %d lines", len(w.lines))
	}

	w.MaxLines(1)
	s2 := w.Layout(c, ggui.Env{})
	if len(w.lines) != 1 || !w.Truncated() || !(s2.H < s1.H) {
		t.Fatalf("MaxLines(1): lines=%d truncated=%v size=%v vs %v", len(w.lines), w.Truncated(), s2, s1)
	}

	w.MaxLines(0).NoWrap().Ellipsis()
	w.Layout(c, ggui.Env{})
	if len(w.lines) != 1 || !w.Truncated() {
		t.Fatalf("NoWrap+Ellipsis: lines=%d truncated=%v", len(w.lines), w.Truncated())
	}

	w.Content("short")
	s3 := w.Layout(c, ggui.Env{})
	if w.Truncated() || len(w.lines) != 1 || w.lines[0] != "short" {
		t.Fatalf("Content(short): lines=%v truncated=%v", w.lines, w.Truncated())
	}

	w.Size(28)
	s4 := w.Layout(c, ggui.Env{})
	if !(s4.H > s3.H) {
		t.Fatalf("Size(28) did not remeasure: %v vs %v", s4, s3)
	}
}

// TestBoxWidthHeightBindingsInExtra verifies static Width/Height stay off
// boxExtra while BindWidth/BindHeight track reactive sources and detach cleanly.
func TestBoxWidthHeightBindingsInExtra(t *testing.T) {
	t.Parallel()
	b := EmptyBox().Width(40).Height(20)
	if b.extra != nil {
		t.Fatal("static Width/Height allocated boxExtra")
	}
	v0 := b.props.Version()
	b.Width(40).Height(20)
	if b.props.Version() != v0 {
		t.Fatal("redundant static Width/Height bumped props version")
	}
	if got := b.Layout(ggui.Loose(ggui.Sz(200, 200)), ggui.Env{}); got != ggui.Sz(40, 20) {
		t.Fatalf("static size = %v, want 40x20", got)
	}

	wSig := ggui.State(60.0)
	hSig := ggui.State(30.0)
	b.BindWidth(wSig).BindHeight(hSig)
	if b.extra == nil || b.extra.widthSrc == nil || b.extra.heightSrc == nil {
		t.Fatal("BindWidth/BindHeight did not store sources in boxExtra")
	}
	if got := b.Layout(ggui.Loose(ggui.Sz(200, 200)), ggui.Env{}); got != ggui.Sz(60, 30) {
		t.Fatalf("bound size = %v, want 60x30", got)
	}
	reactive.Set(wSig, 90)
	reactive.Set(hSig, 45)
	if got := b.Layout(ggui.Loose(ggui.Sz(200, 200)), ggui.Env{}); got != ggui.Sz(90, 45) {
		t.Fatalf("updated bound size = %v, want 90x45", got)
	}

	b.AutoWidth().Height(12)
	if b.extra.widthSrc != nil || b.extra.heightSrc != nil {
		t.Fatal("AutoWidth/Height did not clear bound sources")
	}
	if got := b.Layout(ggui.Loose(ggui.Sz(200, 200)), ggui.Env{}); got != ggui.Sz(0, 12) {
		t.Fatalf("detached size = %v, want 0x12", got)
	}
}

// TestEachRemoveGoneInterleavedLeavingOrder verifies that removing rows across
// multiple updates while earlier rows are still leaving preserves ascending
// index order and stable tie-breaking via mergeLeaving without allocating was.
func TestEachRemoveGoneInterleavedLeavingOrder(t *testing.T) {
	t.Parallel()
	items := ggui.State([]int{0, 1, 2, 3, 4, 5})
	var list *EachWidget[int, int]
	p := ggui.ProbeBuilder(func() ggui.Widget {
		list = EachKeyed(items, func(id int) int { return id }, func(ggui.Build, int, ggui.Source[int]) ggui.Widget {
			return EmptyBox().Size(20, 10)
		}).Transition(func(w ggui.Widget) *TransitionWidget {
			return Transition(w).Fade().Duration(time.Hour)
		})
		return list
	}, ggui.Sz(100, 200))
	defer p.Close()
	p.Frame()

	// Step 1: remove keys 2 and 4 (indices 2, 4).
	reactive.Set(items, []int{0, 1, 3, 5})
	p.Frame()
	if !slices.Equal(list.leaveKeys, []int{2, 4}) {
		t.Fatalf("after first removal leaveKeys = %v, want [2 4]", list.leaveKeys)
	}

	// Step 2: while 2 (idx 2) and 4 (idx 4) are still leaving, remove 0 (idx 0)
	// and 3 (idx 2, tying key 2's index). Stable merge must keep key 2 before key 3.
	reactive.Set(items, []int{1, 5})
	p.Frame()
	wantKeys := []int{0, 2, 3, 4}
	wantIdx := []int{0, 2, 2, 4}
	if !slices.Equal(list.leaveKeys, wantKeys) {
		t.Fatalf("after interleaved removal leaveKeys = %v, want %v", list.leaveKeys, wantKeys)
	}
	for i, e := range list.leaving {
		if e.index != wantIdx[i] {
			t.Fatalf("leaving[%d] (key %d) index = %d, want %d", i, list.leaveKeys[i], e.index, wantIdx[i])
		}
	}

	// Step 3: return key 2, then clear remaining rows 1 (idx 0) and 5 (idx 2).
	reactive.Set(items, []int{1, 2, 5})
	p.Frame()
	if !slices.Equal(list.leaveKeys, []int{0, 3, 4}) {
		t.Fatalf("after returning key 2 leaveKeys = %v, want [0 3 4]", list.leaveKeys)
	}
	reactive.Set(items, nil)
	p.Frame()
	if want := []int{0, 1, 2, 3, 5, 4}; !slices.Equal(list.leaveKeys, want) {
		t.Fatalf("after clear leaveKeys = %v, want %v", list.leaveKeys, want)
	}
}

// PERF-3: readPaintEffect must allocate 0 bytes on leaf *reactive.StateValue
// sources (even without pooling) and reuse pooled collectors on derived sources.
func TestReadPaintEffectZeroAllocs(t *testing.T) {
	sig := ggui.State(0.5)
	derived := ggui.Map(sig, func(v float64) float64 { return v * 0.5 })
	r := ggui.Rct(ggui.Pt(10, 20), ggui.Sz(100, 40))

	// Warm up both paths.
	if got := readPaintEffect(nil, sig, 0.5, r, classifyOpacity); got != 0.5 {
		t.Fatalf("leaf readPaintEffect = %v, want 0.5", got)
	}
	if got := readPaintEffect(nil, derived, 0.25, r, classifyOpacity); got != 0.25 {
		t.Fatalf("derived readPaintEffect = %v, want 0.25", got)
	}

	// Leaf StateValue fast path must allocate strictly 0 even under -race.
	if allocs := testing.AllocsPerRun(50, func() {
		_ = readPaintEffect(nil, sig, 0.5, r, classifyOpacity)
	}); allocs != 0 {
		t.Fatalf("readPaintEffect leaf StateValue allocs = %v, want 0", allocs)
	}

	// Derived source path reuses pooled collector (0 allocs without -race;
	// sync.Pool randomly drops 25% of puts under -race so cap at 1).
	if allocs := testing.AllocsPerRun(50, func() {
		_ = readPaintEffect(nil, derived, 0.25, r, classifyOpacity)
	}); allocs > 1 {
		t.Fatalf("readPaintEffect derived source allocs = %v, want 0 (<=1 under -race)", allocs)
	}
}

// TestSpatialPartialPaintStrictEquivalence verifies that partial-paint culling
// via bvh.OrderedIndex (Grid, Wrap, Stack, non-monotone Column) and horizontal
// binary search (Row) matches a fresh full paint under Probe.Strict(), and
// never skips zero-size empty children.
func TestSpatialPartialPaintStrictEquivalence(t *testing.T) {
	t.Parallel()
	const n = 96

	checkContainer := func(t *testing.T, name string, build func(alpha *ggui.StateValue[float64], emptyCount *int) ggui.Widget, size ggui.Size) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			alpha := ggui.State(0.5)
			emptyPaints := 0
			root := build(alpha, &emptyPaints)
			p := ggui.NewProbe(topLeft(root), size).Strict()
			p.RenderTo(ggfx.NewImage(int(size.W), int(size.H)))
			defer p.Close()
			p.Frame()
			before := emptyPaints
			for _, next := range []float64{0.3, 0.7, 0.4} {
				reactive.Set(alpha, next)
				p.Frame()
			}
			if emptyPaints <= before {
				t.Fatalf("%s: empty zero-size child was skipped during partial paint (before=%d after=%d)", name, before, emptyPaints)
			}
		})
	}

	makeChildren := func(alpha *ggui.StateValue[float64], emptyCount *int, w, h float64) []ggui.Widget {
		kids := make([]ggui.Widget, n)
		for i := range kids {
			switch i {
			case 0, n - 1:
				// Zero-size sentinel children at start and end must never be skipped.
				kids[i] = ggui.FromFuncs(
					func(ggui.Constraints, ggui.Env) ggui.Size { return ggui.Size{} },
					func(*ggui.Canvas, ggui.Rect) { *emptyCount++ },
				)
			case n / 2:
				kids[i] = Opacity(EmptyBox().Size(w, h).Fill(color.RGBA{R: 200, G: 80, B: 80, A: 255}), 1).BindOpacity(alpha)
			default:
				kids[i] = EmptyBox().Size(w, h).Fill(color.RGBA{R: 40, G: 60, B: 90, A: 255})
			}
		}
		return kids
	}

	checkContainer(t, "Grid", func(alpha *ggui.StateValue[float64], ec *int) ggui.Widget {
		return Grid(8, makeChildren(alpha, ec, 20, 14)...).Gap(2)
	}, ggui.Sz(260, 400))

	checkContainer(t, "Wrap", func(alpha *ggui.StateValue[float64], ec *int) ggui.Widget {
		return Wrap(makeChildren(alpha, ec, 22, 14)...).Gap(2)
	}, ggui.Sz(260, 400))

	checkContainer(t, "Row", func(alpha *ggui.StateValue[float64], ec *int) ggui.Widget {
		return Row(makeChildren(alpha, ec, 12, 18)...).Gap(2)
	}, ggui.Sz(1600, 60))

	checkContainer(t, "Row_RTL", func(alpha *ggui.StateValue[float64], ec *int) ggui.Widget {
		return ggui.Provide(ggui.DirectionKey, ggui.DirRTL, Row(makeChildren(alpha, ec, 12, 18)...).Gap(2))
	}, ggui.Sz(1600, 60))

	checkContainer(t, "Stack", func(alpha *ggui.StateValue[float64], ec *int) ggui.Widget {
		kids := make([]ggui.Widget, n)
		for i := range kids {
			switch i {
			case 0, n - 1:
				kids[i] = ggui.FromFuncs(
					func(ggui.Constraints, ggui.Env) ggui.Size { return ggui.Size{} },
					func(*ggui.Canvas, ggui.Rect) { *ec++ },
				)
			case n / 2:
				kids[i] = Padding(Opacity(EmptyBox().Size(20, 16).Fill(color.RGBA{R: 220, G: 100, B: 40, A: 255}), 1).BindOpacity(alpha), 100, 0, 0, 120)
			default:
				x := float64((i % 8) * 24)
				y := float64((i / 8) * 18)
				kids[i] = Padding(EmptyBox().Size(16, 12).Fill(color.RGBA{R: 30, G: 90, B: 140, A: 255}), y, 0, 0, x)
			}
		}
		return Stack(kids...)
	}, ggui.Sz(320, 320))
}
