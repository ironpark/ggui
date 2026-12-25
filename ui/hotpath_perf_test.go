package ui

import (
	"fmt"
	"math"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

type layoutCountWidget struct {
	widgetseal.Impl
	want    ggui.Size
	layouts int
	lastC   ggui.Constraints
}

func (w *layoutCountWidget) Layout(c ggui.Constraints, _ ggui.Env) ggui.Size {
	w.layouts++
	w.lastC = c
	return c.Constrain(w.want)
}

func (w *layoutCountWidget) Paint(*ggui.Canvas, ggui.Rect) {}

func TestButtonLayoutPassCountAndInvariants(t *testing.T) {
	t.Parallel()
	env := theme.Default().Apply(ggui.Env{})
	th := theme.Default()

	// Loose ButtonWith: at most 2 child layouts (measure + final tight box), never 3-4.
	child := &layoutCountWidget{want: ggui.Sz(50, 18)}
	btn := ButtonWith(child, func(ggui.UI) {})
	out := btn.Layout(ggui.Loose(ggui.Sz(300, 100)), env)
	if child.layouts > 2 {
		t.Fatalf("loose ButtonWith laid out child %d times, want <= 2", child.layouts)
	}
	wantH := ButtonDefault.controlStyle(th).Height
	if out.H != wantH {
		t.Fatalf("ButtonWith height = %v, want %v", out.H, wantH)
	}

	// Tight ButtonWith: exactly 1 child layout.
	child.layouts = 0
	out = btn.Layout(ggui.Tight(ggui.Sz(120, 44)), env)
	if child.layouts != 1 {
		t.Fatalf("tight ButtonWith laid out child %d times, want 1", child.layouts)
	}
	if out != ggui.Sz(120, 44) {
		t.Fatalf("tight ButtonWith size = %v, want 120x44", out)
	}

	// Square icon button: stays square and at most 2 child layouts even under loose constraints.
	sqChild := &layoutCountWidget{want: ggui.Sz(16, 16)}
	sq := ButtonWith(sqChild, func(ggui.UI) {}).Size(ButtonIcon)
	sqOut := sq.Layout(ggui.Loose(ggui.Sz(300, 100)), env)
	if sqChild.layouts > 2 {
		t.Fatalf("square ButtonWith laid out child %d times, want <= 2", sqChild.layouts)
	}
	if sqOut.W != sqOut.H || sqOut.H != ButtonIcon.controlStyle(th).Height {
		t.Fatalf("square icon button size = %v, want square %v", sqOut, ButtonIcon.controlStyle(th).Height)
	}

	// Text button baseline and content height preserved with 1-pass label reuse.
	txtBtn := Button("Run", nil)
	txtOut := txtBtn.Layout(ggui.Loose(ggui.Sz(300, 100)), env)
	if txtOut.H != wantH {
		t.Fatalf("default button height = %v, want %v", txtOut.H, wantH)
	}
	if got := txtBtn.content.height; math.Abs(got-(txtOut.H-txtBtn.pad.Vertical())) > 1e-6 {
		t.Fatalf("content.height = %v, want %v", got, txtOut.H-txtBtn.pad.Vertical())
	}
	if base, ok := txtBtn.Baseline(); !ok || base <= 0 || base >= txtOut.H {
		t.Fatalf("button baseline = (%v, %v), want inside (0, %v)", base, ok, txtOut.H)
	}

	// Toggle button minimum width equals height.
	pressed := ggui.State(false)
	tog := Toggle(pressed, "B")
	togOut := tog.Layout(ggui.Loose(ggui.Sz(300, 100)), env)
	if togOut.W < togOut.H {
		t.Fatalf("toggle size = %v, want width >= height", togOut)
	}
}

func TestAccordionLazyLinedAndResizeInvalidation(t *testing.T) {
	t.Parallel()
	title := "A very long accordion header title that wraps when narrow"
	a := Accordion(ggui.State([]string(nil)),
		AccordionItem("a", title, widget.Text("body a")),
		AccordionItem("b", "Disabled header", widget.Text("body b")).Disabled(true),
	)
	p := ggui.NewProbe(widget.Column(a).Align(widget.AlignStretch), ggui.Sz(500, 300))
	defer p.Close()
	p.Frame()

	h0, h1 := a.headers[0], a.headers[1]
	if h0.lined != nil || h1.lined != nil {
		t.Fatal("h.lined was eagerly created before any hover")
	}

	// Hovering disabled header must not allocate or lay out h1.lined.
	p.Move(h1.at.Center())
	p.Frame()
	if h1.lined != nil {
		t.Fatal("disabled header created h.lined on hover")
	}

	// Hovering enabled header lazily creates and lays out h0.lined matching h0.size.
	p.Move(h0.at.Center())
	p.Frame()
	if h0.lined == nil || !h0.linedReady {
		t.Fatal("enabled header did not lazily lay out h.lined on hover")
	}
	if math.Abs(h0.linedSize.W-h0.size.W) > 1e-6 || math.Abs(h0.linedSize.H-h0.size.H) > 1e-6 {
		t.Fatalf("wide: linedSize=%v != size=%v", h0.linedSize, h0.size)
	}
	wideH := h0.size.H

	// Resizing narrower invalidates linedReady and re-lays out h0.lined on next paint.
	p.Resize(ggui.Sz(180, 300))
	p.Frame()
	if h0.size.H <= wideH {
		t.Fatalf("narrow header did not wrap: wide=%v narrow=%v", wideH, h0.size.H)
	}
	if math.Abs(h0.linedSize.W-h0.size.W) > 1e-6 || math.Abs(h0.linedSize.H-h0.size.H) > 1e-6 {
		t.Fatalf("narrow: linedSize=%v != size=%v", h0.linedSize, h0.size)
	}
}

func TestCarouselLazySlideLayoutAndCachedNames(t *testing.T) {
	t.Parallel()
	const n = 200
	slides := make([]ggui.Widget, n)
	counters := make([]*layoutCountWidget, n)
	for i := range n {
		counters[i] = &layoutCountWidget{want: ggui.Sz(300, 200)}
		slides[i] = CarouselItem(counters[i])
	}
	sel := ggui.State(100)
	c := Carousel(sel, slides...).Animation(0)
	p := ggui.NewProbe(c, ggui.Sz(416, 240))
	defer p.Close()
	p.Frame()

	laid := 0
	for i, w := range counters {
		if w.layouts > 0 {
			laid++
			if i != 100 {
				t.Fatalf("offscreen slide %d was laid out %d times", i, w.layouts)
			}
		}
	}
	if laid != 1 {
		t.Fatalf("laid out %d slides initially, want 1", laid)
	}

	// Scrolling to slide 101 lazily lays it out before painting.
	c.Next()
	p.Frame()
	if counters[101].layouts == 0 {
		t.Fatal("newly visible slide 101 was not laid out lazily")
	}
	if counters[0].layouts != 0 || counters[199].layouts != 0 {
		t.Fatal("far offscreen slides were unexpectedly laid out")
	}

	// Cached slide names update if SlideFormat changes.
	if got := c.slideName(101); got != "Slide 102 of 200" {
		t.Fatalf("slideName(101) = %q, want %q", got, "Slide 102 of 200")
	}
	custom := DefaultStrings()
	custom.SlideFormat = "Card %d/%d"
	c.words = &custom
	if got := c.slideName(101); got != "Card 102/200" {
		t.Fatalf("slideName(101) after format change = %q, want %q", got, "Card 102/200")
	}
}

func TestMenuColumnFitLayoutPreservesSizesAndSubmenuWidth(t *testing.T) {
	t.Parallel()
	env := theme.Default().Apply(ggui.Env{})
	entries := menuEntriesToWidgets([]MenuEntry{
		MenuLabel("Section"),
		MenuItem("Short", nil),
		MenuItem("A much longer action title", nil).Shortcut("cmd+k"),
		MenuSeparator(),
		Submenu("More", MenuItem("Nested", nil)),
	})
	col := newMenuColumn(entries)
	con := ggui.Constraints{MinW: 144, MaxW: 400, MaxH: ggui.Unbounded}
	got := col.Layout(con, env)

	// Verify every entry's final size has width == got.W and positive height.
	sumH := 0.0
	for i, sz := range col.sizes {
		if sz.W != got.W {
			t.Errorf("entry %d width = %v, want %v", i, sz.W, got.W)
		}
		if sz.H <= 0 {
			t.Errorf("entry %d height = %v, want > 0", i, sz.H)
		}
		if col.tops[i] != sumH {
			t.Errorf("entry %d top = %v, want %v", i, col.tops[i], sumH)
		}
		sumH += sz.H
	}
	if math.Abs(got.H-sumH) > 1e-6 {
		t.Fatalf("column height = %v, want %v", got.H, sumH)
	}
}

func BenchmarkButtonLayoutDefault(b *testing.B) {
	btn := Button("Save changes", func(ggui.UI) {}).Icon(icons.RoleSpec(icons.Check))
	env := theme.Default().Apply(ggui.Env{})
	c := ggui.Loose(ggui.Sz(400, 100))
	btn.Layout(c, env)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		btn.Layout(c, env)
	}
}

func BenchmarkButtonLayoutSquareIcon(b *testing.B) {
	btn := ButtonWith(Icon(icons.Plus), func(ggui.UI) {}).Size(ButtonIcon)
	env := theme.Default().Apply(ggui.Env{})
	c := ggui.Loose(ggui.Sz(400, 100))
	btn.Layout(c, env)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		btn.Layout(c, env)
	}
}

func BenchmarkAccordionLayout50(b *testing.B) {
	items := make([]AccordionEntry, 50)
	for i := range items {
		items[i] = AccordionItem(
			fmt.Sprintf("item-%d", i),
			fmt.Sprintf("Accordion section title %d that may wrap on narrower viewports", i),
			widget.Text("Body content"),
		)
	}
	acc := Accordion(ggui.State([]string{"item-0"}), items...)
	env := theme.Default().Apply(ggui.Env{})
	c := ggui.Loose(ggui.Sz(320, 2000))
	acc.Layout(c, env)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		acc.Layout(c, env)
	}
}

func BenchmarkCarouselLayout1000(b *testing.B) {
	c := Carousel(ggui.State(500), carouselSlides(1000, 1)...).Loop(true)
	env := theme.Default().Apply(ggui.Env{})
	con := ggui.Tight(ggui.Sz(416, 240))
	c.Layout(con, env)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		c.Layout(con, env)
	}
}

func BenchmarkMenuColumnFitLayout50(b *testing.B) {
	entries := make([]MenuEntry, 0, 55)
	for i := range 50 {
		if i > 0 && i%10 == 0 {
			entries = append(entries, MenuSeparator(), MenuLabel(fmt.Sprintf("Group %d", i/10)))
		}
		entries = append(entries, MenuItem(fmt.Sprintf("Action item %d", i), nil).Shortcut("cmd+k"))
	}
	col := newMenuColumn(menuEntriesToWidgets(entries))
	env := theme.Default().Apply(ggui.Env{})
	c := ggui.Constraints{MinW: 144, MaxW: 400, MaxH: ggui.Unbounded}
	col.Layout(c, env)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		col.Layout(c, env)
	}
}
