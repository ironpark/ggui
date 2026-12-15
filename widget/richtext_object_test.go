package widget

import (
	"image/color"
	"math"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/widgetseal"
)

// A WidgetSpan sets a widget in the line: the paragraph is wider by the
// widget's own width, the widget is painted where the text leaves off, on
// the line it ends, and what it registers is there to be found and pressed
// though the paragraph has nothing to draw into.
func TestAWidgetSpanSetsAWidgetInTheLine(t *testing.T) {
	pressed := 0
	var at ggui.Rect
	caret := Tap(spy{size: ggui.Sz(9, 12), painted: &at}, func(ggui.UI) { pressed++ })
	plain := RichText(Span("streaming text")).Size(14)
	rich := RichText(Span("streaming text"), WidgetSpan(caret)).Size(14)
	loose := ggui.Loose(ggui.Sz(1000, 1000))
	base, with := plain.Layout(loose, ggui.Env{}), rich.Layout(loose, ggui.Env{})
	if got, want := with.W, base.W+9; math.Abs(got-want) > 1e-6 {
		t.Fatalf("the paragraph with a widget is %v wide, want the text's %v and the widget's 9", got, want)
	}
	if with.H != base.H {
		t.Fatalf("a widget shorter than the text made the line %v tall, the text's is %v", with.H, base.H)
	}
	p := ggui.NewProbe(Row(rich), ggui.Sz(300, 60))
	defer p.Close()
	p.Frame()
	// Where the widget is in the paragraph, wherever the Row put that.
	in := ggui.Rct(at.Origin.Sub(rich.rect.Origin), at.Size)
	if math.Abs(in.Origin.X-base.W) > 1e-6 || in.Size != ggui.Sz(9, 12) {
		t.Fatalf("the widget was painted at %v, want its own size where the text ends, %v", in, base.W)
	}
	// Centred on the text's height, it lies within the line.
	if in.Origin.Y < 0 || in.Origin.Y+in.Size.H > with.H+1e-6 {
		t.Fatalf("the widget at %v reaches outside its line, %v tall", in, with.H)
	}
	p.Click(at.Center())
	if pressed != 1 {
		t.Fatalf("the widget took %d presses, want 1", pressed)
	}
	// The paragraph is read as its text: the widget speaks for itself.
	if _, ok := p.Semantics().Find(ggui.RoleText, "streaming text"); !ok {
		t.Fatal("the paragraph is not read as its text alone")
	}
}

// A widget that wraps goes to the next line whole, and a tall one makes its
// line taller rather than run into the lines around it.
func TestAWidgetSpanWrapsAndGrowsItsLine(t *testing.T) {
	var at ggui.Rect
	tall := spy{size: ggui.Sz(40, 50), painted: &at}
	rich := RichText(Span("one two three "), WidgetSpan(tall), Span(" four")).Size(14)
	text := RichText(Span("one two three ")).Size(14)
	line := text.Layout(ggui.Loose(ggui.Sz(1000, 1000)), ggui.Env{})
	// Room for the text and not the widget beside it.
	size := rich.Layout(ggui.Loose(ggui.Sz(line.W+20, 1000)), ggui.Env{})
	p := ggui.NewProbe(Row(Box(rich).Width(line.W+20)), ggui.Sz(400, 200))
	defer p.Close()
	p.Frame()
	in := ggui.Rct(at.Origin.Sub(rich.rect.Origin), at.Size)
	// Lines are as far apart as their line height, which a font's
	// descenders may reach past: the widget's line starts below the first
	// line's baseline, and the paragraph ends no higher than the widget.
	first, _ := text.Baseline()
	if in.Origin.X != 0 || in.Origin.Y <= first {
		t.Fatalf("the widget was painted at %v, want the start of a second line, below the first's baseline at %v", in, first)
	}
	if size.H < in.Origin.Y+50-1e-6 {
		t.Fatalf("the paragraph is %v tall, and the widget in its last line ends at %v", size.H, in.Origin.Y+50)
	}
}

// A paragraph is laid out again when the widget in it changes size, as it
// is when its text does: nothing else about the spans has changed.
func TestAWidgetSpanThatResizesRelaysTheParagraph(t *testing.T) {
	size := ggui.Sz(10, 10)
	grow := growing{size: &size}
	rich := RichText(Span("ab"), WidgetSpan(grow), Span("cd")).Size(14)
	loose := ggui.Loose(ggui.Sz(1000, 1000))
	before := rich.Layout(loose, ggui.Env{})
	size = ggui.Sz(25, 10)
	after := rich.Layout(loose, ggui.Env{})
	if got, want := after.W, before.W+15; math.Abs(got-want) > 1e-6 {
		t.Fatalf("after the widget grew by 15 the paragraph is %v wide, was %v", after.W, before.W)
	}
}

// spy is a widget of a fixed size that records where it was painted.
type spy struct {
	widgetseal.Impl
	size    ggui.Size
	painted *ggui.Rect
}

func (s spy) Layout(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(s.size) }
func (s spy) Paint(dst *ggui.Canvas, r ggui.Rect) {
	*s.painted = r
	dst.FillRect(r, color.White)
}

// growing is a widget as large as the size it points at.
type growing struct {
	widgetseal.Impl
	size *ggui.Size
}

func (g growing) Layout(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(*g.size) }
func (growing) Paint(*ggui.Canvas, ggui.Rect)                     {}

// A widget set in selectable text is no text of it: what is selected,
// copied and read leaves out the character that holds the widget's place,
// and a screen reader's offsets are into the text it was given.
func TestAWidgetSpanIsLeftOutOfSelectedAndReadText(t *testing.T) {
	var at ggui.Rect
	rich := RichText(Span("Thinking"), WidgetSpan(spy{size: ggui.Sz(9, 12), painted: &at}), Span(" hard")).Size(14).Selectable()
	p := ggui.NewProbe(rich, ggui.Sz(300, 60))
	defer p.Close()
	p.Frame()
	rich.ed.SelectAll()
	if got := rich.SelectedText(); got != "Thinking hard" {
		t.Fatalf("the selected text is %q, want it without the widget's place", got)
	}
	d := rich.Describe()
	if d.Name != "Thinking hard" || d.SelStart != 0 || d.SelEnd != len("Thinking hard") {
		t.Fatalf("read as %q selected %d:%d, want the text alone, all of it selected", d.Name, d.SelStart, d.SelEnd)
	}
	// A screen reader selects " hard", which is past the widget.
	rich.Act(ggui.SemanticsAction{Kind: ggui.ActionSetSelection, SelStart: len("Thinking"), SelEnd: len("Thinking hard")})
	if got := rich.SelectedText(); got != " hard" {
		t.Fatalf("the screen reader selected %q, want \" hard\"", got)
	}
	if d := rich.Describe(); d.SelStart != len("Thinking") || d.SelEnd != len("Thinking hard") {
		t.Fatalf("the selection is read back as %d:%d", d.SelStart, d.SelEnd)
	}
}

// The padding of a WidgetSpan is part of what the line carries for it: the
// paragraph is wider by it on both sides and its line taller by it above
// and below, the widget is painted inside it at its own size, and a tap on
// the padding is a tap on the span.
func TestAWidgetSpansPaddingIsPartOfItsBox(t *testing.T) {
	var at ggui.Rect
	loose := ggui.Loose(ggui.Sz(1000, 1000))
	bare := RichText(Span("ab "), WidgetSpan(spy{size: ggui.Sz(40, 50), painted: &at})).Size(14)
	tapped := 0
	padded := RichText(Span("ab "), WidgetSpan(spy{size: ggui.Sz(40, 50), painted: &at}).Pad(6, 4).OnTap(func() { tapped++ })).Size(14)
	a, b := bare.Layout(loose, ggui.Env{}), padded.Layout(loose, ggui.Env{})
	if got, want := b.W, a.W+12; math.Abs(got-want) > 1e-6 {
		t.Fatalf("the padded paragraph is %v wide, want %v: the bare one's and 6 on either side", got, want)
	}
	if got, want := b.H, a.H+8; math.Abs(got-want) > 1e-6 {
		t.Fatalf("the padded paragraph is %v tall, want %v: the bare one's and 4 above and below", got, want)
	}
	p := ggui.NewProbe(Row(padded), ggui.Sz(300, 100))
	defer p.Close()
	p.Frame()
	in := ggui.Rct(at.Origin.Sub(padded.rect.Origin), at.Size)
	if in.Size != ggui.Sz(40, 50) {
		t.Fatalf("the widget was painted %v, want its own size", in.Size)
	}
	if math.Abs(in.Origin.X-(a.W-40+6)) > 1e-6 || math.Abs(in.Origin.Y-4) > 1e-6 {
		t.Fatalf("the widget was painted at %v, want it 6 and 4 inside its box, which starts at %v", in.Origin, a.W-40)
	}
	// In the padding, beside the widget and above it.
	p.Click(ggui.Pt(at.Origin.X-3, at.Center().Y))
	p.Click(ggui.Pt(at.Center().X, at.Origin.Y-2))
	if tapped != 2 {
		t.Fatalf("taps on the span's padding ran its OnTap %d times, want 2", tapped)
	}
	// A change of the padding is a change of the line.
	padded.Spans(Span("ab "), WidgetSpan(spy{size: ggui.Sz(40, 50), painted: &at}).Pad(6, 10))
	if got, want := padded.Layout(loose, ggui.Env{}).H, a.H+20; math.Abs(got-want) > 1e-6 {
		t.Fatalf("with 10 above and below the paragraph is %v tall, want %v", got, want)
	}
}

// Lines that each hold a tall widget are set clear of one another.
func TestLinesOfTallWidgetSpansDoNotOverlap(t *testing.T) {
	var a, b ggui.Rect
	rich := RichText(WidgetSpan(spy{size: ggui.Sz(40, 50), painted: &a}), Span("\n"), WidgetSpan(spy{size: ggui.Sz(40, 50), painted: &b})).Size(14).LineHeight(1.4)
	p := ggui.NewProbe(Column(rich), ggui.Sz(300, 200))
	defer p.Close()
	p.Frame()
	if b.Origin.Y < a.Origin.Y+a.Size.H-1e-6 {
		t.Fatalf("the widget on the second line, at %v, starts above the end of the first, %v", b, a)
	}
	if a.Origin.Y < rich.rect.Origin.Y-1e-6 || b.Origin.Y+b.Size.H > rich.rect.Origin.Y+rich.rect.Size.H+1e-6 {
		t.Fatalf("the widgets at %v and %v reach outside their paragraph, %v", a, b, rich.rect)
	}
}

// A WidgetSpan with an Alt is copied as it: a formula drawn in a line is
// copied as the source it was typeset from. A screen reader is still told
// the text alone, for the widget describes itself.
func TestAWidgetSpanIsCopiedAsItsAlt(t *testing.T) {
	var at ggui.Rect
	formula := WidgetSpan(spy{size: ggui.Sz(30, 12), painted: &at}).Alt(`$\pi r^2$`)
	rich := RichText(Span("the area "), formula, Span(" of it")).Size(14).Selectable()
	p := ggui.NewProbe(rich, ggui.Sz(300, 60))
	defer p.Close()
	p.Frame()
	if got := formula.Plain(); got != `$\pi r^2$` {
		t.Fatalf("the span is plainly %q, want its Alt", got)
	}
	rich.ed.SelectAll()
	if got := rich.SelectedText(); got != `the area $\pi r^2$ of it` {
		t.Fatalf("the selected text is %q, want the widget as its Alt", got)
	}
	if d := rich.Describe(); d.Name != "the area  of it" || d.SelEnd != len("the area  of it") {
		t.Fatalf("read as %q selected to %d, want the text alone", d.Name, d.SelEnd)
	}
	// What is selected short of the widget, or past it, has none of the Alt.
	rich.ed.MoveTo(0, false)
	rich.ed.MoveTo(len("the area "), true)
	if got := rich.SelectedText(); got != "the area " {
		t.Fatalf("the text before the widget is selected as %q", got)
	}
	rich.ed.MoveTo(len(rich.para.Text)-len(" of it"), false)
	rich.ed.MoveTo(len(rich.para.Text), true)
	if got := rich.SelectedText(); got != " of it" {
		t.Fatalf("the text after the widget is selected as %q", got)
	}
}

// A SelectionArea finds a WidgetSpan by its Alt and selects the widget
// whole, wherever in the Alt the match is and however far into the text
// around it reaches; each match in the Alt counts, as it does in what is
// copied, and the text after the widget is found where it is.
func TestAWidgetSpanIsFoundByItsAlt(t *testing.T) {
	var at ggui.Rect
	formula := WidgetSpan(spy{size: ggui.Sz(30, 12), painted: &at}).Alt(`$\pi r^2$`)
	rich := RichText(Span("the area "), formula, Span(" of it"), WidgetSpan(spy{size: ggui.Sz(5, 5), painted: new(ggui.Rect)}), Span(" all")).Size(14).Selectable()
	area := SelectionArea(rich)
	p := ggui.NewProbe(area, ggui.Sz(400, 60))
	defer p.Close()
	p.Frame()
	for _, c := range []struct {
		needle string
		n      int
		want   string // selected, as copied; "" for no match
	}{
		{"PI", 0, `$\pi r^2$`},
		{"r", 0, "r"},             // of "area"
		{"r", 1, `$\pi r^2$`},     // of "\pi r^2"
		{"r", 2, ""},              // and no more
		{"$", 1, `$\pi r^2$`},     // the Alt's second dollar is the widget again
		{"a $", 0, `a $\pi r^2$`}, // from the text into the widget
		{"2$ of", 0, `$\pi r^2$ of`},
		{"of it", 0, "of it"},
		{"it all", 0, "it all"}, // across a widget with no Alt
		{"all", 0, "all"},
	} {
		found, ok := area.Find(c.needle, 0, c.n)
		if ok != (c.want != "") {
			t.Fatalf("Find(%q, %d) found: %v", c.needle, c.n, ok)
		}
		if !ok {
			continue
		}
		if got := area.SelectedText(); got != c.want {
			t.Fatalf("Find(%q, %d) selected %q, want %q", c.needle, c.n, got, c.want)
		}
		if c.want == `$\pi r^2$` && (math.Abs(found.Size.W-30) > 0.01 || math.Abs(found.Origin.X-at.Origin.X) > 0.01) {
			t.Fatalf("Find(%q, %d) is at %v, want the widget's place %v", c.needle, c.n, found, at)
		}
	}
}
