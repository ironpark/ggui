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

	"github.com/ironpark/ggui"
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
