package widget

import (
	"image/color"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/textlayout"
	"github.com/ironpark/ggui/internal/widgetseal"
	"golang.org/x/image/font/gofont/goregular"
)

// lineTexts returns what each line of a laid-out RichText draws.
func lineTexts(t *RichTextWidget) []string {
	var out []string
	for _, ln := range t.para.Lines {
		out = append(out, ln.S)
	}
	return out
}

func TestRichTextWrapsAcrossSpans(t *testing.T) {
	t.Parallel()
	w := RichText(Span("aaa "), Span("bbb").Weight(ggui.WeightBold), Span(" ccc"))
	wide := w.Layout(ggui.Loose(ggui.Sz(1000, 1000)), ggui.Env{})
	if got := lineTexts(w); len(got) != 1 || got[0] != "aaa bbb ccc" {
		t.Fatalf("wide: lines = %q, want one", got)
	}
	if w.Text() != "aaa bbb ccc" {
		t.Fatalf("Text = %q", w.Text())
	}
	narrow := w.Layout(ggui.Loose(ggui.Sz(wide.W*0.7, 1000)), ggui.Env{})
	if got := lineTexts(w); len(got) != 2 || got[0] != "aaa bbb" || got[1] != "ccc" {
		t.Fatalf("narrow: lines = %q, want [aaa bbb, ccc]", got)
	}
	if narrow.W > wide.W*0.7 || narrow.H <= wide.H {
		t.Fatalf("narrow = %+v, want no wider than %v and taller than %v", narrow, wide.W*0.7, wide.H)
	}
	// The first line holds the regular and the bold span, the bold one
	// in a style of its own.
	if n := len(w.para.Lines[0].Styles); n != 2 {
		t.Fatalf("first line has %d styles, want 2", n)
	}
}

func TestRichTextOneSpanMeasuresAsText(t *testing.T) {
	t.Parallel()
	for _, s := range []string{"hello world", "a\nb\nc", ""} {
		got := RichText(Span(s)).Layout(ggui.Loose(ggui.Sz(1000, 1000)), ggui.Env{})
		want := Text(s).Layout(ggui.Loose(ggui.Sz(1000, 1000)), ggui.Env{})
		if math.Abs(got.W-want.W) > 0.01 || math.Abs(got.H-want.H) > 0.01 {
			t.Fatalf("%q: RichText %v, Text %v", s, got, want)
		}
	}
}

func TestRichTextBaselineIsTheTallestSpans(t *testing.T) {
	t.Parallel()
	small := RichText(Span("x"))
	small.Layout(ggui.Loose(ggui.Sz(1000, 1000)), ggui.Env{})
	mixed := RichText(Span("x"), Span("Y").Size(40))
	mixed.Layout(ggui.Loose(ggui.Sz(1000, 1000)), ggui.Env{})
	sb, ok1 := small.Baseline()
	mb, ok2 := mixed.Baseline()
	if !ok1 || !ok2 || mb <= sb {
		t.Fatalf("baselines %v (%v) and %v (%v), want the large span's to sit lower", sb, ok1, mb, ok2)
	}
	text := Text("x")
	text.Layout(ggui.Loose(ggui.Sz(1000, 1000)), ggui.Env{})
	if tb, _ := text.Baseline(); math.Abs(tb-sb) > 0.01 {
		t.Fatalf("one span's baseline %v, Text's %v", sb, tb)
	}
}

func TestRichTextMaxLinesAndEllipsis(t *testing.T) {
	t.Parallel()
	w := RichText(Span("aaa bbb "), Span("ccc ddd").Weight(ggui.WeightBold)).MaxLines(1)
	full := RichText(Span("aaa bbb ccc ddd")).Layout(ggui.Loose(ggui.Sz(1000, 1000)), ggui.Env{})
	w.Layout(ggui.Loose(ggui.Sz(full.W/2, 1000)), ggui.Env{})
	got := lineTexts(w)
	if len(got) != 1 || !strings.HasSuffix(got[0], "…") || strings.HasSuffix(got[0], " …") {
		t.Fatalf("lines = %q, want one cut with an ellipsis", got)
	}
	if w.para.Lines[0].Width > full.W/2+0.01 {
		t.Fatalf("cut line is %v wide, want at most %v", w.para.Lines[0].Width, full.W/2)
	}

	e := RichText(Span("aaa bbb ccc ddd")).NoWrap().Ellipsis()
	e.Layout(ggui.Loose(ggui.Sz(full.W/2, 1000)), ggui.Env{})
	if got := lineTexts(e); len(got) != 1 || !strings.HasSuffix(got[0], "…") {
		t.Fatalf("NoWrap Ellipsis lines = %q", got)
	}
	fits := RichText(Span("aaa")).Ellipsis()
	fits.Layout(ggui.Loose(ggui.Sz(1000, 1000)), ggui.Env{})
	if got := lineTexts(fits); got[0] != "aaa" {
		t.Fatalf("text that fits was cut: %q", got)
	}
}

func TestRichTextAlignAndSpansSetter(t *testing.T) {
	t.Parallel()
	w := RichText(Span("ab")).Align(1)
	w.Layout(ggui.Tight(ggui.Sz(200, 20)), ggui.Env{})
	var box ggui.Rect
	w.para.Rects(0, 2, 200, w.alignment(), func(r ggui.Rect) { box = r })
	if math.Abs(box.Origin.X+box.Size.W-200) > 0.01 {
		t.Fatalf("right-aligned text covers %v, want it to end at 200", box)
	}
	w.Spans(Span("one "), Span("two"))
	w.Layout(ggui.Loose(ggui.Sz(1000, 1000)), ggui.Env{})
	if w.Text() != "one two" {
		t.Fatalf("after Spans, Text = %q", w.Text())
	}
	spans := ggui.State([]TextSpan{Span("bound")})
	w.BindSpans(spans)
	w.Layout(ggui.Loose(ggui.Sz(1000, 1000)), ggui.Env{})
	if w.Text() != "bound" {
		t.Fatalf("after BindSpans, Text = %q", w.Text())
	}
}

func TestRichTextSpansInheritAndOverride(t *testing.T) {
	t.Parallel()
	red := color.RGBA{R: 255, A: 255}
	blue := color.RGBA{B: 255, A: 255}
	env := ggui.Env{}.WithText(ggui.TextStyle{Color: red, Size: 20})
	w := RichText(Span("a"), Span("b").Color(blue).Size(10))
	w.Layout(ggui.Loose(ggui.Sz(1000, 1000)), env)
	a, b := w.styles[0], w.styles[1]
	if a.Color != red || a.Size != 20 {
		t.Fatalf("plain span drew in %v at %v, want the inherited red at 20", a.Color, a.Size)
	}
	if b.Color != blue || b.Size != 10 {
		t.Fatalf("styled span drew in %v at %v, want blue at 10", b.Color, b.Size)
	}
	if Span("x").Underline().Name("n").Text() != "x" {
		t.Fatal("Span setters lost the text")
	}
}

func TestRichTextLinkTapsWithPointerCursorAndA11y(t *testing.T) {
	t.Parallel()
	taps := 0
	p := ggui.NewProbe(RichText(Span("Read the "), Span("guide").Underline().OnTap(func() { taps++ }), Span(" first.")), ggui.Sz(400, 40))
	defer p.Close()
	link, ok := p.FindRole(ggui.RoleLink, "guide")
	if !ok {
		t.Fatal("the tappable span registered no link")
	}
	p.Move(link.Center())
	if c := p.Cursor(); c != ggui.CursorShapePointer {
		t.Fatalf("cursor over the link is %v, want the pointer", c)
	}
	p.Click(link.Center())
	if taps != 1 {
		t.Fatalf("%d taps after a click, want 1", taps)
	}
	tree := p.Semantics()
	if _, ok := tree.Find(ggui.RoleText, "Read the guide first."); !ok {
		t.Fatal("the paragraph is missing from the semantics tree")
	}
	node, ok := tree.Find(ggui.RoleLink, "guide")
	if !ok || node.Actions&ggui.ActionPress == 0 {
		t.Fatalf("link node %+v, want a pressable link", node)
	}
	if node.Parent < 0 || tree.At(node.Parent).Role != ggui.RoleText {
		t.Fatal("the link is not a child of its paragraph")
	}
	p.PerformAction(node.ID, ggui.SemanticsAction{Kind: ggui.ActionPress})
	if taps != 2 {
		t.Fatalf("%d taps after ActionPress, want 2", taps)
	}
}

// A paragraph laid out again with the same spans, as one in a long chat is
// whenever anything above it is, keeps what it made: its spans, its text
// and its run keys are not made again.
func TestRichTextRelayoutKeepsWhatItMade(t *testing.T) {
	spans := []TextSpan{Span("The agent ran "), Span("go test ./...").Weight(ggui.WeightBold), Span(" and every package passed.")}
	rt := RichText(spans...)
	env := ggui.Env{}
	cs := ggui.Loose(ggui.Sz(400, 1e6))
	rt.Layout(cs, env)
	if allocs := testing.AllocsPerRun(100, func() { rt.Layout(cs, env) }); allocs != 0 {
		t.Errorf("laying out unchanged spans allocates %v times, want 0", allocs)
	}
}

// A span struck out, or set apart by a background, is another span than
// the same text without: a paragraph changing one is laid out again, its
// background resolved for the paint.
func TestASpanStruckOutAndOneSetApart(t *testing.T) {
	t.Parallel()
	plain := Span("x")
	if sameSpan(plain, plain.Strike()) || sameSpan(plain, plain.Background(color.Black)) {
		t.Fatal("a span struck out or set apart is the same as the plain one")
	}
	if !sameSpan(plain.Strike(), Span("x").Strike()) {
		t.Fatal("two spans struck out alike differ")
	}
	r := RichText(Span("code").Background(color.RGBA{1, 2, 3, 255}).Strike())
	p := ggui.NewProbe(topLeft(r), ggui.Sz(200, 40))
	defer p.Close()
	p.Frame()
	if len(r.cur) != 1 || r.cur[0].background == nil || !r.cur[0].strike {
		t.Fatalf("laid out as %+v", r.cur)
	}
}

func TestSelectableRichTextLinkStillTaps(t *testing.T) {
	t.Parallel()
	taps := 0
	p := ggui.NewProbe(RichText(Span("Read the "), Span("guide").OnTap(func() { taps++ }), Span(" first.")).Selectable(), ggui.Sz(400, 40))
	defer p.Close()
	link, ok := p.FindRole(ggui.RoleLink, "guide")
	if !ok {
		t.Fatal("no link")
	}
	p.Move(link.Center())
	if c := p.Cursor(); c != ggui.CursorShapePointer {
		t.Errorf("cursor %v", c)
	}
	p.Click(link.Center())
	if taps != 1 {
		t.Fatalf("taps %d", taps)
	}
}

func TestRichTextRelayoutsWhenASpanResizes(t *testing.T) {
	t.Parallel()
	w := RichText(Span("abc").Size(10))
	a := w.Layout(ggui.Loose(ggui.Sz(1000, 1000)), ggui.Env{})
	w.Spans(Span("abc").Size(30))
	b := w.Layout(ggui.Loose(ggui.Sz(1000, 1000)), ggui.Env{})
	if b.W <= a.W || b.H <= a.H {
		t.Fatalf("size 10 %v, size 30 %v", a, b)
	}
}

func TestSelectableRTLWordsHitWhereTheyAreDrawn(t *testing.T) {
	t.Parallel()
	w := RichText(Span("שלום עולם")).Selectable()
	p := ggui.NewProbe(ggui.Directionality(ggui.DirRTL, w), ggui.Sz(300, 30))
	defer p.Close()
	p.Frame()
	node, ok := p.Semantics().Find(ggui.RoleText, "שלום עולם")
	if !ok {
		t.Fatal("no node")
	}
	r := node.Rect
	at := ggui.Pt(r.Origin.X+r.Size.W-3, r.Origin.Y+r.Size.H/2)
	p.Click(at)
	p.Click(at)
	if got := w.SelectedText(); got != "שלום" {
		t.Fatalf("double click at the right selected %q", got)
	}
	left := ggui.Pt(r.Origin.X+r.Size.W-w.para.Lines[0].Width+3, r.Origin.Y+r.Size.H/2)
	p.Frame()
	p.Click(left)
	p.Click(left)
	if got := w.SelectedText(); got != "עולם" {
		t.Fatalf("double click at the left selected %q", got)
	}
}

func TestASelectionRunsThroughTheTextsOfAnArea(t *testing.T) {
	t.Parallel()
	a, b, c := Text("first line").Selectable(), Text("second line").Selectable(), Text("third line").Selectable()
	area := SelectionArea(Column(a, b, c).Gap(10).Stretch())
	p := ggui.NewProbe(area, ggui.Sz(300, 200))
	defer p.Close()
	p.Frame()
	// From inside the first paragraph to inside the third.
	p.Press(textAt(&a.rich.w, a.rich.w.rect, 6))
	p.Move(textAt(&c.rich.w, c.rich.w.rect, 5))
	p.Release(textAt(&c.rich.w, c.rich.w.rect, 5))
	p.Frame()
	if got, want := area.SelectedText(), "line\nsecond line\nthird"; got != want {
		t.Fatalf("drag across three paragraphs selected %q, want %q", got, want)
	}
	p.Key("cmd+c")
	if got := p.Clipboard().Read(); got != "line\nsecond line\nthird" {
		t.Fatalf("copy put %q on the clipboard", got)
	}
	// Back up into the first: the selection runs the other way.
	p.Press(textAt(&c.rich.w, c.rich.w.rect, 5))
	p.Move(textAt(&a.rich.w, a.rich.w.rect, 6))
	p.Release(textAt(&a.rich.w, a.rich.w.rect, 6))
	p.Frame()
	if got, want := area.SelectedText(), "line\nsecond line\nthird"; got != want {
		t.Fatalf("drag up across three paragraphs selected %q, want %q", got, want)
	}
	p.Key("cmd+a", "cmd+c")
	if got := p.Clipboard().Read(); got != "first line\nsecond line\nthird line" {
		t.Fatalf("select all copied %q", got)
	}
	p.Key("escape")
	if got := area.SelectedText(); got != "" {
		t.Fatalf("escape left %q selected", got)
	}
}

// A click in one paragraph clears what a drag selected of the others, and
// has them painted again, not only the paragraph clicked.
func TestAClickClearsTheSelectionOfTheOtherTexts(t *testing.T) {
	t.Parallel()
	a, b := Text("first line").Selectable(), Text("second line").Selectable()
	area := SelectionArea(Column(a, b).Gap(10).Stretch())
	p := ggui.NewProbe(area, ggui.Sz(300, 100))
	defer p.Close()
	p.Frame()
	p.Press(textAt(&a.rich.w, a.rich.w.rect, 2))
	p.Move(textAt(&b.rich.w, b.rich.w.rect, 4))
	p.Release(textAt(&b.rich.w, b.rich.w.rect, 4))
	p.Frame()
	if area.SelectedText() == "" {
		t.Fatal("the drag selected nothing")
	}
	before := p.WholeRepaints()
	p.Press(textAt(&a.rich.w, a.rich.w.rect, 3))
	p.Release(textAt(&a.rich.w, a.rich.w.rect, 3))
	p.Frame()
	if got := area.SelectedText(); got != "" {
		t.Fatalf("a click left %q selected", got)
	}
	if p.WholeRepaints() == before {
		t.Fatal("the other paragraph was left to show its selection")
	}
}

func TestADragWithinOneTextOfAnAreaSelectsAsItsOwn(t *testing.T) {
	t.Parallel()
	a, b := Text("hello world").Selectable(), Text("other").Selectable()
	area := SelectionArea(Column(a, b).Gap(10))
	p := ggui.NewProbe(area, ggui.Sz(300, 100))
	defer p.Close()
	p.Frame()
	p.Press(textAt(&a.rich.w, a.rich.w.rect, 0))
	p.Move(textAt(&a.rich.w, a.rich.w.rect, 5))
	p.Release(textAt(&a.rich.w, a.rich.w.rect, 5))
	if got := area.SelectedText(); got != "hello" {
		t.Fatalf("drag within one paragraph selected %q, want hello", got)
	}
	p.Key("cmd+c")
	if got := p.Clipboard().Read(); got != "hello" {
		t.Fatalf("copy put %q on the clipboard", got)
	}
}

func TestFindSelectsTheMatchesOfAnAreaInTurn(t *testing.T) {
	t.Parallel()
	a, b := Text("Error: the path").Selectable(), Text("another error, and an ERROR").Selectable()
	area := SelectionArea(Column(a, b).Gap(10))
	p := ggui.NewProbe(area, ggui.Sz(400, 100))
	defer p.Close()
	p.Frame()
	for n, want := range []string{"Error", "error", "ERROR"} {
		at, ok := area.Find("error", 0, n)
		if !ok || area.SelectedText() != want {
			t.Fatalf("match %d: found %v, selected %q; want %q", n, ok, area.SelectedText(), want)
		}
		if at.Size.W <= 0 || (n == 0) != (at.Origin.Y < b.rich.w.rect.Origin.Y) {
			t.Fatalf("match %d painted at %v", n, at)
		}
	}
	if _, ok := area.Find("error", 0, 3); ok || area.SelectedText() != "ERROR" {
		t.Fatalf("a fourth match was found, or the third let go: %q", area.SelectedText())
	}
	// From below the first text, its match does not count.
	if _, ok := area.Find("error", b.rich.w.rect.Origin.Y, 0); !ok || area.SelectedText() != "error" {
		t.Fatalf("from the second text, the first match is %q", area.SelectedText())
	}
}

// textAt returns the window point over offset b of a laid-out paragraph
// painted at r, halfway down its line.
func textAt(w *RichTextWidget, r ggui.Rect, b int) ggui.Point {
	var at ggui.Point
	n := len(w.para.Text)
	lo, hi := b, min(b+1, n)
	if lo == hi {
		lo = max(b-1, 0)
	}
	w.para.Rects(lo, hi, r.Size.W, w.alignment(), func(box ggui.Rect) {
		x := box.Origin.X
		if b == n {
			x += box.Size.W
		}
		at = ggui.Pt(r.Origin.X+x+0.5, r.Origin.Y+box.Origin.Y+box.Size.H/2)
	})
	return at
}

func TestSelectableTextDoubleClickSelectsAWordAndCopies(t *testing.T) {
	t.Parallel()
	w := Text("hello world").Selectable()
	p := ggui.NewProbe(w, ggui.Sz(300, 30))
	defer p.Close()
	p.Frame()
	r := ggui.Rct(ggui.Pt(0, 0), ggui.Sz(300, 30))
	at := textAt(&w.rich.w, r, 7) // inside "world"
	p.Click(at)
	p.Click(at)
	if got := w.rich.w.SelectedText(); got != "world" {
		t.Fatalf("double click selected %q, want world", got)
	}
	p.Key("cmd+c")
	if got := p.Clipboard().Read(); got != "world" {
		t.Fatalf("copy put %q on the clipboard", got)
	}
	p.Key("cmd+a", "cmd+c")
	if got := p.Clipboard().Read(); got != "hello world" {
		t.Fatalf("select all copied %q", got)
	}
	p.Key("escape")
	if lo, hi := w.rich.w.Selection(); lo != hi {
		t.Fatalf("escape left %d..%d selected", lo, hi)
	}
}

func TestSelectableRichTextDragAndShiftClick(t *testing.T) {
	t.Parallel()
	w := RichText(Span("one "), Span("two").Weight(ggui.WeightBold), Span(" three")).Selectable()
	p := ggui.NewProbe(w, ggui.Sz(400, 30))
	defer p.Close()
	p.Frame()
	r := ggui.Rct(ggui.Pt(0, 0), ggui.Sz(400, 30))
	p.Press(textAt(w, r, 0))
	p.Move(textAt(w, r, 7))
	p.Release(textAt(w, r, 7))
	if got := w.SelectedText(); got != "one two" {
		t.Fatalf("drag selected %q, want across the spans to \"one two\"", got)
	}
	p.ClickWith(textAt(w, r, len("one two three")), ggui.Mods{Shift: true})
	if got := w.SelectedText(); got != "one two three" {
		t.Fatalf("shift-click extended to %q", got)
	}
	p.Key("cmd+c")
	if got := p.Clipboard().Read(); got != "one two three" {
		t.Fatalf("copy put %q on the clipboard", got)
	}
	if p.Cursor() != ggui.CursorShapeText {
		t.Fatalf("cursor over selectable text is %v, want the text cursor", p.Cursor())
	}
}

func TestSelectableTextDescribesItsSelection(t *testing.T) {
	t.Parallel()
	w := RichText(Span("abc def")).Selectable()
	p := ggui.NewProbe(w, ggui.Sz(300, 30))
	defer p.Close()
	tree := p.Semantics()
	node, ok := tree.Find(ggui.RoleText, "abc def")
	if !ok || node.Actions&ggui.ActionSetSelection == 0 {
		t.Fatalf("node %+v, want text that takes a selection", node)
	}
	p.PerformAction(node.ID, ggui.SemanticsAction{Kind: ggui.ActionSetSelection, SelStart: 4, SelEnd: 7})
	if got := w.SelectedText(); got != "def" {
		t.Fatalf("ActionSetSelection selected %q", got)
	}
	node, _ = p.Semantics().Find(ggui.RoleText, "abc def")
	if node.SelStart != 4 || node.SelEnd != 7 {
		t.Fatalf("node reports %d..%d, want 4..7", node.SelStart, node.SelEnd)
	}
}

func TestSelectableTextKeepsTextLayout(t *testing.T) {
	t.Parallel()
	plain := Text("aaa bbb ccc").MaxLines(1)
	sel := Text("aaa bbb ccc").MaxLines(1).Selectable()
	a := plain.Layout(ggui.Loose(ggui.Sz(60, 100)), ggui.Env{})
	b := sel.Layout(ggui.Loose(ggui.Sz(60, 100)), ggui.Env{})
	if a != b {
		t.Fatalf("selectable text measured %v, plain %v", b, a)
	}
	pb, _ := plain.Baseline()
	sb, _ := sel.Baseline()
	if pb != sb {
		t.Fatalf("baselines %v and %v", pb, sb)
	}
}

// hoverMark darkens while the pointer is over it, as a hovered control
// does: a move onto it paints a frame in part around it.
type hoverMark struct {
	widgetseal.Impl
}

func (hoverMark) Layout(c ggui.Constraints, _ ggui.Env) ggui.Size {
	return c.Constrain(ggui.Sz(300, 20))
}
func (hoverMark) Paint(dst *ggui.Canvas, r ggui.Rect) {
	if dst.PointerIn(r) {
		dst.FillRect(r, color.Black)
	}
}

// A frame painted in part around a hovered row leaves the area the texts
// the last whole frame found: a click then clears the selection of every
// text, not only of those painted around the pointer.
func TestAClickAfterAFramePaintedInPartClearsTheWholeSelection(t *testing.T) {
	t.Parallel()
	var texts []ggui.Widget
	for range 4 {
		texts = append(texts, Text("an item of a list").Selectable())
	}
	texts = append(texts, hoverMark{})
	for range 4 {
		texts = append(texts, Text("an item of a list").Selectable())
	}
	area := SelectionArea(Scroll(Column(texts...).Gap(30).Stretch()))
	p := ggui.NewWindowProbe(func() ggui.Widget { return area }, ggui.Sz(300, 500))
	defer p.Close()
	step := func() ggui.WindowFrame { return p.Step(16 * time.Millisecond) }
	step()
	first, last, mid := &texts[0].(*TextWidget).rich.w, &texts[8].(*TextWidget).rich.w, &texts[5].(*TextWidget).rich.w
	p.Move(textAt(first, first.rect, 2))
	step()
	p.Press(textAt(first, first.rect, 2))
	step()
	p.Move(textAt(last, last.rect, 4))
	step()
	p.Release(textAt(last, last.rect, 4))
	step()
	p.Idle(16*time.Millisecond, time.Second)
	if area.SelectedText() == "" {
		t.Fatal("the drag selected nothing")
	}
	p.Move(ggui.Pt(150, mid.rect.Origin.Y-40))
	if fr := step(); fr.Painted != ggui.FramePartial {
		t.Fatalf("hovering the mark painted the frame %v, want it in part", fr.Painted)
	}
	p.Click(textAt(mid, mid.rect, 3))
	step()
	if got := area.SelectedText(); got != "" {
		t.Fatalf("a click left %q selected", got)
	}
}

type testEnvBg struct{ c color.Color }

func (t testEnvBg) RGBA() (uint32, uint32, uint32, uint32) { return t.c.RGBA() }
func (t testEnvBg) ResolveColor(ggui.Env) color.Color      { return t.c }

func TestRichTextEnvColorBackgroundPreservesLinks(t *testing.T) {
	t.Parallel()
	bg := testEnvBg{color.NRGBA{R: 200, G: 200, B: 200, A: 255}}
	rt := RichText(
		Span("code").Background(bg),
		Span(" link").OnTap(func() {}),
	)
	rt.Layout(ggui.Loose(ggui.Sz(200, 100)), ggui.Env{})
	if len(rt.links) != 1 {
		t.Fatalf("links = %d, want 1", len(rt.links))
	}
	firstLink := rt.links[0]
	rt.Layout(ggui.Loose(ggui.Sz(200, 100)), ggui.Env{})
	if len(rt.links) != 1 || rt.links[0] != firstLink {
		t.Fatal("EnvColor span background caused sameSpan to fail and recreate links on second layout")
	}
}

func TestSelectionAreaCopyAfterFindCopiesMatch(t *testing.T) {
	t.Parallel()
	first := Text("alpha one").Selectable()
	second := Text("beta needle gamma").Selectable()
	area := SelectionArea(Column(first, second))
	p := ggui.NewProbe(area, ggui.Sz(300, 100))
	defer p.Close()
	p.Frame()
	// Focus first paragraph, then Find in second paragraph.
	p.Click(textAt(&first.rich.w, first.rich.w.rect, 1))
	if _, ok := area.Find("needle", 0, 0); !ok {
		t.Fatal("Find did not locate needle")
	}
	cmdMod := ggui.Mods{Meta: isDarwin, Ctrl: !isDarwin}
	p.Type(cmdMod, ggui.KeyC)
	if got := p.Clipboard().Read(); got != "needle" {
		t.Fatalf("Cmd+C after Find copied %q, want \"needle\"", got)
	}
}

func TestRichTextFractionalScaleMatchesPaintFace(t *testing.T) {
	t.Parallel()
	font := ggui.MustFont(goregular.TTF).NoFallback()
	spans := []TextSpan{
		Span("func "),
		Span("renderSessionOutput").Color(color.NRGBA{R: 0x33, G: 0x66, B: 0xcc, A: 0xff}),
		Span("("),
		Span("ctx context.Context, "),
		Span("buf []byte").Color(color.NRGBA{R: 0x22, G: 0x88, B: 0x44, A: 0xff}),
		Span(") error { return nil }"),
	}

	for _, scale := range []float64{1, 1.25, 1.5, 1.75, 2} {
		for _, size := range []float64{13, 14, 15} {
			rt := RichText(spans...).Font(font).Size(size).NoWrap()
			p := ggui.NewProbe(rt, ggui.Sz(1200, 100))
			p.SetScale(scale)
			p.Frame()

			if len(rt.para.Lines) != 1 {
				t.Fatalf("scale %g size %g: got %d lines, want 1", scale, size, len(rt.para.Lines))
			}
			ln := &rt.para.Lines[0]
			expectedX := 0.0
			for i := range ln.Pieces {
				pc := &ln.Pieces[i]
				st := ln.Styles[pc.Style]
				paintedW := textlayout.Width(ln.S[pc.Start:pc.End], st.Style.Face(scale)) / scale
				if math.Abs(pc.W-paintedW) > 1e-9 {
					t.Fatalf("scale %g size %g piece %d %q: laid out W=%v, painted W=%v (drift=%v px)",
						scale, size, i, ln.S[pc.Start:pc.End], pc.W, paintedW, (paintedW-pc.W)*scale)
				}
				if math.Abs(pc.X-expectedX) > 1e-9 {
					t.Fatalf("scale %g size %g piece %d: X=%v, want %v", scale, size, i, pc.X, expectedX)
				}
				expectedX += paintedW
			}
			if math.Abs(rt.para.Size.W-expectedX) > 1e-9 {
				t.Fatalf("scale %g size %g: Size.W=%v, want %v", scale, size, rt.para.Size.W, expectedX)
			}
			m := ln.Styles[0].Style.Face(scale).Metrics()
			if base, ok := rt.Baseline(); !ok || math.Abs(base-m.HAscent/scale) > 1e-9 {
				t.Fatalf("scale %g size %g: baseline=%v ok=%v, want %v", scale, size, base, ok, m.HAscent/scale)
			}
			p.Close()

			// Wrapped + ellipsized multi-span lines must never exceed maxW when painted at scale.
			const maxW = 180.0
			wrapped := RichText(spans...).Font(font).Size(size).MaxLines(2).Ellipsis()
			pw := ggui.NewProbe(wrapped, ggui.Sz(maxW, 100))
			pw.SetScale(scale)
			img := ggfx.NewImage(int(math.Ceil(maxW*scale)), int(math.Ceil(100*scale)))
			pw.RenderTo(img)
			pw.Frame()
			for li := range wrapped.para.Lines {
				wln := &wrapped.para.Lines[li]
				paintedLineW := 0.0
				for _, pc := range wln.Pieces {
					st := wln.Styles[pc.Style]
					paintedLineW += textlayout.Width(wln.S[pc.Start:pc.End], st.Style.Face(scale)) / scale
				}
				if paintedLineW > maxW+1e-9 {
					t.Fatalf("scale %g size %g line %d %q: painted width %v exceeds maxW %v",
						scale, size, li, wln.S, paintedLineW, maxW)
				}
			}
			img.Deallocate()
			pw.Close()
		}
	}

	// Changing scale on a live RichTextWidget must re-measure at the new scale.
	live := RichText(spans...).Font(font).Size(14).NoWrap()
	pl := ggui.NewProbe(live, ggui.Sz(1200, 100))
	defer pl.Close()
	pl.SetScale(1)
	pl.Frame()
	pl.SetScale(1.5)
	pl.Frame()
	ln := &live.para.Lines[0]
	for i := range ln.Pieces {
		pc := &ln.Pieces[i]
		st := ln.Styles[pc.Style]
		paintedW := textlayout.Width(ln.S[pc.Start:pc.End], st.Style.Face(1.5)) / 1.5
		if math.Abs(pc.W-paintedW) > 1e-9 {
			t.Fatalf("after scale change to 1.5 piece %d: W=%v, want %v", i, pc.W, paintedW)
		}
	}
}

func TestRichTextBatchBSpansEqualAndLineFlags(t *testing.T) {
	// 1. Unchanged Spans() must allocate 0 and leave props version untouched.
	rt := RichText(
		Span("plain "),
		Span("boxed").Background(color.RGBA{R: 255, A: 255}),
		Span("\nsecond line\n"),
		Span("underlined").Underline(),
	)
	v0 := rt.props.Version()
	if allocs := testing.AllocsPerRun(50, func() {
		rt.Spans(
			Span("plain "),
			Span("boxed").Background(color.RGBA{R: 255, A: 255}),
			Span("\nsecond line\n"),
			Span("underlined").Underline(),
		)
	}); allocs != 0 {
		t.Fatalf("unchanged RichText.Spans allocated %v times, want 0", allocs)
	}
	if rt.props.Version() != v0 {
		t.Fatalf("unchanged RichText.Spans bumped version from %d to %d", v0, rt.props.Version())
	}

	// Non-nil onTap callbacks must still trigger Changed (preserving reflect.DeepEqual semantics).
	rtTap := RichText(Span("go").OnTap(func() {}))
	vTap := rtTap.props.Version()
	rtTap.Spans(Span("go").OnTap(func() {}))
	if rtTap.props.Version() == vTap {
		t.Fatal("Spans with non-nil onTap must still advance props version")
	}

	// 2. Per-line lineFlags must mark only lines that actually carry boxes/decorations/objects.
	rt.Layout(ggui.Loose(ggui.Sz(400, 400)), ggui.Env{})
	if len(rt.lineFlags) != 3 {
		t.Fatalf("len(lineFlags) = %d, want 3", len(rt.lineFlags))
	}
	if rt.lineFlags[0]&lineHasBox == 0 || rt.lineFlags[0]&(lineHasDeco|lineHasObj) != 0 {
		t.Fatalf("line 0 flags = %b, want only lineHasBox", rt.lineFlags[0])
	}
	if rt.lineFlags[1] != 0 {
		t.Fatalf("line 1 flags = %b, want 0", rt.lineFlags[1])
	}
	if rt.lineFlags[2]&lineHasDeco == 0 || rt.lineFlags[2]&(lineHasBox|lineHasObj) != 0 {
		t.Fatalf("line 2 flags = %b, want only lineHasDeco", rt.lineFlags[2])
	}
}
