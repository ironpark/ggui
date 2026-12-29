package widget

import (
	"fmt"
	"image/color"
	"math"
	"strings"
	"testing"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
)

func BenchmarkEachEvictScroll(b *testing.B) {
	ids := make([]int, 20_000)
	for i := range ids {
		ids[i] = i
	}
	for _, retain := range []int{32, 512, 4096} {
		b.Run(fmt.Sprintf("retain=%d", retain), func(b *testing.B) {
			items := ggui.State(ids)
			offset := ggui.State(0.0)
			var f *EachWidget[int, int]
			rt := reactive.NewRuntime()
			dispose := rt.Root(func() {
				f = EachKeyed(items, func(id int) int { return id }, func(ggui.Build, int, ggui.Source[int]) ggui.Widget {
					return EmptyBox().Size(100, 20)
				}).setItemExtent(20).setRetain(retain)
			})
			defer dispose()
			s := Scroll(f).BindOffset(offset)
			c := ggui.Tight(ggui.Sz(120, 100))
			// Warm up well beyond Retain so every scroll step triggers eviction.
			warmup := retain + 64
			for i := range warmup {
				reactive.Set(offset, float64(i*20))
				s.Layout(c, ggui.Env{})
			}
			b.ReportAllocs()
			b.ResetTimer()
			pos := warmup
			for b.Loop() {
				pos++
				if pos >= 18_000 {
					pos = 0
				}
				reactive.Set(offset, float64(pos*20))
				s.Layout(c, ggui.Env{})
			}
		})
	}
	b.Run("retain=4096_busy_row", func(b *testing.B) {
		items := ggui.State(ids)
		offset := ggui.State(0.0)
		var f *EachWidget[int, int]
		focusable := func() ggui.Widget {
			h := &focusableBenchRow{}
			return ggui.FromFuncs(
				func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(100, 20)) },
				func(dst *ggui.Canvas, r ggui.Rect) {
					dst.HitPointer(r, h)
					dst.HitKey(r, h)
				},
			)
		}
		f = EachKeyed(items, func(id int) int { return id }, func(ggui.Build, int, ggui.Source[int]) ggui.Widget {
			return focusable()
		}).setItemExtent(20).setRetain(4096)
		p := ggui.NewProbe(Scroll(f).BindOffset(offset), ggui.Sz(120, 100))
		defer p.Close()
		p.Frame()
		// Focus row 0 so it stays busy after scrolling offscreen.
		p.Click(ggui.Pt(50, 10))
		p.Frame()
		warmup := 4096 + 64
		for i := 1; i < warmup; i++ {
			reactive.Set(offset, float64(i*20))
			p.Frame()
		}
		b.ReportAllocs()
		b.ResetTimer()
		pos := warmup
		for b.Loop() {
			pos++
			if pos >= 18_000 {
				pos = 1
			}
			reactive.Set(offset, float64(pos*20))
			p.Frame()
		}
	})
}

type focusableBenchRow struct{}

func (*focusableBenchRow) HandlePointer(ggui.PointerEvent) bool { return true }
func (*focusableBenchRow) HandleKey(ggui.KeyEvent)              {}

func BenchmarkEachSetItems(b *testing.B) {
	a := make([]int, 1000)
	c := make([]int, 1000)
	for i := range a {
		a[i] = i
		c[i] = i
	}
	c[999] = 1000
	items := ggui.State(a)
	var f *EachWidget[int, int]
	rt := reactive.NewRuntime()
	dispose := rt.Root(func() {
		f = EachKeyed(items, func(id int) int { return id }, func(ggui.Build, int, ggui.Source[int]) ggui.Widget {
			return EmptyBox().Size(100, 20)
		}).setItemExtent(20)
	})
	defer dispose()
	f.Layout(ggui.Tight(ggui.Sz(120, 100)), ggui.Env{})
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		if i&1 == 0 {
			f.setItems(c)
		} else {
			f.setItems(a)
		}
		i++
	}
}

func BenchmarkTextInputDrawColored(b *testing.B) {
	var sb strings.Builder
	for i := range 30 {
		if i > 0 {
			sb.WriteByte('\n')
		}
		sb.WriteString("func example(alpha int, beta string, gamma float64) (bool, error) { return alpha > 0, nil }")
	}
	doc := sb.String()
	palette := []color.Color{
		color.RGBA{R: 200, G: 80, B: 80, A: 255},
		color.RGBA{R: 80, G: 160, B: 80, A: 255},
		color.RGBA{R: 80, G: 120, B: 220, A: 255},
	}
	// Precompute ~20 colored tokens per line.
	var spans []TextColor
	for pos := 0; pos < len(doc); {
		if doc[pos] == '\n' || doc[pos] == ' ' {
			pos++
			continue
		}
		end := pos
		for end < len(doc) && doc[end] != ' ' && doc[end] != '\n' {
			end++
		}
		spans = append(spans, TextColor{Start: pos, End: end, Color: palette[len(spans)%len(palette)]})
		pos = end
	}
	w := TextInput(ggui.State(doc)).NoWrap().Colors(func(string) []TextColor { return spans })
	img := ggfx.NewImage(600, 400)
	r := ggui.Rct(ggui.Pt(0, 0), ggui.Sz(600, 400))
	w.Layout(ggui.Tight(r.Size), ggui.Env{})
	w.Paint(&ggui.Canvas{Image: img}, r)
	b.ReportAllocs()
	for b.Loop() {
		w.Paint(&ggui.Canvas{Image: img}, r)
	}
}

func BenchmarkTextInputNoWrapScroll(b *testing.B) {
	var sb strings.Builder
	for i := range 200 {
		if i > 0 {
			sb.WriteByte('\n')
		}
		fmt.Fprintf(&sb, "line %03d: the quick brown fox jumps over the lazy dog and keeps going further right", i)
	}
	w := TextInput(ggui.State(sb.String())).NoWrap()
	img := ggfx.NewImage(400, 300)
	r := ggui.Rct(ggui.Pt(0, 0), ggui.Sz(400, 300))
	w.Layout(ggui.Tight(r.Size), ggui.Env{})
	w.Paint(&ggui.Canvas{Image: img}, r)
	w.freeScroll = true
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		w.scroll = float64((i % 100) * 10)
		w.Paint(&ggui.Canvas{Image: img}, r)
		i++
	}
}

func BenchmarkTextInputA11yKeystroke(b *testing.B) {
	var sb strings.Builder
	for i := range 500 {
		if i > 0 {
			sb.WriteByte('\n')
		}
		fmt.Fprintf(&sb, "line %03d: some paragraph text for accessibility runs measurement", i)
	}
	w := TextInput(ggui.State(sb.String())).Multiline()
	r := ggui.Rct(ggui.Pt(0, 0), ggui.Sz(400, 300))
	w.Layout(ggui.Tight(r.Size), ggui.Env{})
	w.Paint(&ggui.Canvas{}, r)
	_ = w.runs()
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		if i&1 == 0 {
			w.ed.MoveTo(len(w.ed.Text), false)
			w.ed.Replace("x")
		} else {
			w.ed.MoveTo(len(w.ed.Text)-1, false)
			w.ed.MoveTo(len(w.ed.Text), true)
			w.ed.Replace("")
		}
		_ = w.runs()
		i++
	}
}

func BenchmarkFlowLayoutPlain(b *testing.B) {
	children := make([]ggui.Widget, 200)
	for i := range children {
		children[i] = EmptyBox().Size(100, 20)
	}
	col := Column(children...).Gap(4)
	c := ggui.Loose(ggui.Sz(200, 10_000))
	col.Layout(c, ggui.Env{})
	b.ReportAllocs()
	for b.Loop() {
		col.Layout(c, ggui.Env{})
	}
}

func BenchmarkHitRectOf(b *testing.B) {
	w := ggui.Widget(Opacity(Pointer(Box(EmptyBox().Size(40, 20)).Size(50, 30)), 0.8))
	slot := ggui.Rct(ggui.Pt(10, 10), ggui.Sz(100, 100))
	ggui.MeasureWidget(w, ggui.Tight(slot.Size), ggui.Env{})
	b.ReportAllocs()
	for b.Loop() {
		_ = hitRectOf(w, slot)
	}
}

func BenchmarkSVGSimplifySamples(b *testing.B) {
	for _, tc := range []struct {
		name string
		fn   func(int) float64
	}{
		{"linear_1200", func(i int) float64 { return float64(i) * 0.5 }},
		{"sine_1200", func(i int) float64 { return 100 * math.Sin(float64(i)*2*math.Pi/1200) }},
	} {
		v := make([]float64, 1200)
		for i := range v {
			v[i] = tc.fn(i)
		}
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_ = simplifySamples(v, svgTolPixels)
			}
		})
	}
}

func BenchmarkSelectionAreaDrag(b *testing.B) {
	children := make([]ggui.Widget, 200)
	for i := range children {
		children[i] = RichText(Span(fmt.Sprintf("Paragraph %03d with selectable text inside an area.", i))).Selectable()
	}
	area := SelectionArea(Column(children...))
	p := ggui.NewProbe(area, ggui.Sz(400, 4000))
	defer p.Close()
	p.Frame()
	if len(area.texts) < 100 {
		b.Fatalf("expected 200 texts, got %d", len(area.texts))
	}
	area.anchor = area.texts[50]
	area.anchorAt = 5
	u1 := area.texts[52]
	u2 := area.texts[53]
	pos1 := u1.rect.Origin.Add(ggui.Pt(20, 4))
	b.Run("unchanged", func(b *testing.B) {
		area.extend(u1, 10)
		b.ReportAllocs()
		for b.Loop() {
			area.extend(u1, 10)
		}
	})
	b.Run("toggle_neighbor", func(b *testing.B) {
		b.ReportAllocs()
		i := 0
		for b.Loop() {
			if i&1 == 0 {
				area.extend(u1, 10)
			} else {
				area.extend(u2, 10)
			}
			i++
		}
	})
	b.Run("textAt", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_, _ = area.textAt(pos1)
		}
	})
}

func BenchmarkRichTextPlainPaint(b *testing.B) {
	w := RichText(
		Span("The quick brown fox jumps over the lazy dog. "),
		Span("Click here").OnTap(func() {}),
		Span(" to read more about rendering performance."),
	)
	img := ggfx.NewImage(300, 120)
	r := ggui.Rct(ggui.Pt(0, 0), ggui.Sz(300, 120))
	w.Layout(ggui.Loose(r.Size), ggui.Env{})
	w.Paint(&ggui.Canvas{Image: img}, r)
	b.ReportAllocs()
	for b.Loop() {
		w.Paint(&ggui.Canvas{Image: img}, r)
	}
}

func BenchmarkReorderableDragPaint(b *testing.B) {
	ids := make([]int, 200)
	for i := range ids {
		ids[i] = i
	}
	items := ggui.State(ids)
	list := Reorderable(items, func(v int) int { return v }, func(EachItem[int]) ggui.Widget {
		return EmptyBox().Size(200, 20)
	})
	p := ggui.NewProbe(list, ggui.Sz(200, 4000))
	defer p.Close()
	p.Frame()
	// Simulate dragging row 100 down by 2 rows (197 rows stay at target == 0).
	list.st.dragging = true
	list.st.key = 100
	list.st.grab = ggui.Pt(10, 10)
	list.st.at = ggui.Pt(10, 2050)
	p.Frame()
	b.ReportAllocs()
	for b.Loop() {
		p.Frame()
	}
}

func BenchmarkStickyCachedScrollFrame(b *testing.B) {
	heavy := make([]ggui.Widget, 100)
	for i := range heavy {
		heavy[i] = Padding(EmptyBox().Size(80, 12), 2)
	}
	sibling := ggui.Cached(Column(heavy...))
	sticky := Sticky(EmptyBox().Size(100, 24), EmptyBox().Size(100, 600))
	offset := ggui.State(0.0)
	p := ggui.NewProbe(Scroll(Column(sticky, sibling)).BindOffset(offset), ggui.Sz(120, 200))
	defer p.Close()
	p.Frame()
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		reactive.Set(offset, float64(50+i%200))
		p.Frame()
	}
}

func BenchmarkScrollEnvOrderFrame(b *testing.B) {
	child := ggui.Cached(EmptyBox().Size(100, 1000))
	offset := ggui.State(0.0)
	p := ggui.NewProbe(Scroll(child).BindOffset(offset), ggui.Sz(100, 100))
	defer p.Close()
	p.Frame()
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		reactive.Set(offset, float64(i%500))
		p.Frame()
	}
}

func BenchmarkBoxDashedBorderScrollPaint(b *testing.B) {
	red := color.NRGBA{R: 255, A: 255}
	box := EmptyBox().Size(160, 80).Radius(16).Border(3, red).Dashed(10, 6)
	box.Layout(ggui.Tight(ggui.Sz(160, 80)), ggui.Env{})
	img := ggfx.NewImage(200, 200)
	defer img.Deallocate()
	c := &ggui.Canvas{Image: img}
	box.Paint(c, ggui.Rct(ggui.Pt(10, 10), ggui.Sz(160, 80)))
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		box.Paint(c, ggui.Rct(ggui.Pt(10, float64(10+i%60)), ggui.Sz(160, 80)))
	}
}

func BenchmarkPopupPlaceBesidePaint(b *testing.B) {
	rows := make([]ggui.Widget, 30)
	for i := range rows {
		rows[i] = EmptyBox().Size(280, 14)
	}
	pop := Popup(EmptyBox().Size(40, 20), ggui.Cached(Column(rows...))).Side(PopupRight).Animated(false)
	p := ggui.NewProbe(Align(Padding(pop, 40, 0, 0, 80)).At(0, 0), ggui.Sz(340, 400))
	defer p.Close()
	pop.Show()
	p.Frame()
	b.ReportAllocs()
	for b.Loop() {
		p.Frame()
	}
}

func BenchmarkOpacityBoundFadeFrame(b *testing.B) {
	alpha := ggui.State(0.5)
	sibs := make([]ggui.Widget, 50)
	for i := range sibs {
		sibs[i] = Padding(EmptyBox().Size(40, 10), 2)
	}
	root := Column(Opacity(EmptyBox().Size(32, 32).Fill(color.White), 1).BindOpacity(alpha), Column(sibs...))
	p := ggui.NewProbe(topLeft(root), ggui.Sz(120, 800))
	p.RenderTo(ggfx.NewImage(120, 800))
	defer p.Close()
	for range 4 {
		p.Frame()
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		reactive.Set(alpha, 0.2+0.6*float64(i%10)/10)
		p.Frame()
	}
}

func BenchmarkBackdropBlurBoundFrame(b *testing.B) {
	sigma := ggui.State(4.0)
	sibs := make([]ggui.Widget, 50)
	for i := range sibs {
		sibs[i] = Padding(EmptyBox().Size(40, 10), 2)
	}
	root := Column(BackdropBlur(EmptyBox().Size(32, 32), 0).Radius(6).BindSigma(sigma), Column(sibs...))
	p := ggui.NewProbe(topLeft(root), ggui.Sz(120, 800))
	p.RenderTo(ggfx.NewImage(120, 800))
	defer p.Close()
	for range 4 {
		p.Frame()
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		reactive.Set(sigma, 2.0+float64(i%8))
		p.Frame()
	}
}

func BenchmarkFlowLayoutMixed(b *testing.B) {
	children := make([]ggui.Widget, 100)
	for i := range children {
		switch i % 4 {
		case 0:
			children[i] = EmptyBox().Size(100, 20)
		case 1:
			children[i] = Padding(EmptyBox().Size(80, 16), 2)
		case 2:
			children[i] = Expanded(EmptyBox().Size(60, 16))
		case 3:
			children[i] = Row(EmptyBox().Size(20, 16), Spacer(), EmptyBox().Size(20, 16))
		}
	}
	col := Column(children...).Gap(4)
	c := ggui.Tight(ggui.Sz(200, 4000))
	col.Layout(c, ggui.Env{})
	b.ReportAllocs()
	for b.Loop() {
		col.Layout(c, ggui.Env{})
	}
}

func benchPartialContainer(b *testing.B, build func(alpha *ggui.StateValue[float64]) ggui.Widget, size ggui.Size) {
	alpha := ggui.State(0.5)
	root := build(alpha)
	p := ggui.NewProbe(topLeft(root), size)
	p.RenderTo(ggfx.NewImage(int(size.W), int(size.H)))
	defer p.Close()
	for range 4 {
		p.Frame()
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		reactive.Set(alpha, 0.2+0.6*float64(i%10)/10)
		p.Frame()
	}
}

func BenchmarkPartialPaintGrid(b *testing.B) {
	for _, n := range []int{64, 512, 2048} {
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			benchPartialContainer(b, func(alpha *ggui.StateValue[float64]) ggui.Widget {
				kids := make([]ggui.Widget, n)
				for i := range kids {
					if i == n/2 {
						kids[i] = Opacity(EmptyBox().Size(20, 12).Fill(color.White), 1).BindOpacity(alpha)
					} else {
						kids[i] = EmptyBox().Size(20, 12)
					}
				}
				return Grid(16, kids...).Gap(2)
			}, ggui.Sz(400, 2000))
		})
	}
}

func BenchmarkPartialPaintWrap(b *testing.B) {
	for _, n := range []int{64, 512, 2048} {
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			benchPartialContainer(b, func(alpha *ggui.StateValue[float64]) ggui.Widget {
				kids := make([]ggui.Widget, n)
				for i := range kids {
					if i == n/2 {
						kids[i] = Opacity(EmptyBox().Size(24, 14).Fill(color.White), 1).BindOpacity(alpha)
					} else {
						kids[i] = EmptyBox().Size(24, 14)
					}
				}
				return Wrap(kids...).Gap(2)
			}, ggui.Sz(400, 2400))
		})
	}
}

func BenchmarkPartialPaintRow(b *testing.B) {
	for _, n := range []int{64, 512, 2048} {
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			benchPartialContainer(b, func(alpha *ggui.StateValue[float64]) ggui.Widget {
				kids := make([]ggui.Widget, n)
				for i := range kids {
					if i == n/2 {
						kids[i] = Opacity(EmptyBox().Size(10, 20).Fill(color.White), 1).BindOpacity(alpha)
					} else {
						kids[i] = EmptyBox().Size(10, 20)
					}
				}
				return Row(kids...).Gap(2)
			}, ggui.Sz(25000, 40))
		})
	}
}

func BenchmarkPartialPaintStack(b *testing.B) {
	for _, n := range []int{64, 512} {
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			benchPartialContainer(b, func(alpha *ggui.StateValue[float64]) ggui.Widget {
				kids := make([]ggui.Widget, n)
				cols := 16
				for i := range kids {
					x := float64((i % cols) * 24)
					y := float64((i / cols) * 20)
					var w ggui.Widget = EmptyBox().Size(20, 16)
					if i == n/2 {
						w = Opacity(EmptyBox().Size(20, 16).Fill(color.White), 1).BindOpacity(alpha)
					}
					kids[i] = Padding(w, y, 0, 0, x)
				}
				return Stack(kids...)
			}, ggui.Sz(500, 800))
		})
	}
}
