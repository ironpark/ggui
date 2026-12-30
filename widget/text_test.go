package widget

import (
	"fmt"
	"image/color"
	"math"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/paragraph"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/textlayout"
	"github.com/ironpark/ggui/internal/third_party/text"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/internal/xutil"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
)

func TestTextHeightFollowsLines(t *testing.T) {
	t.Parallel()
	one := Text("a").Layout(ggui.Loose(ggui.Sz(1000, 1000)), ggui.Env{})
	two := Text("a\nb").Layout(ggui.Loose(ggui.Sz(1000, 1000)), ggui.Env{})
	if one.H <= 0 || two.H <= one.H {
		t.Fatalf("heights %v and %v, want one line shorter than two", one.H, two.H)
	}
	if d := two.H - one.H - ggui.DefaultTextSize*1.2; d > 1e-9 || d < -1e-9 {
		t.Fatalf("second line added %v, want the line spacing %v", two.H-one.H, ggui.DefaultTextSize*1.2)
	}
}

func TestTextWrapsAtSpaces(t *testing.T) {
	t.Parallel()
	w := Text("aaa bbb ccc")
	wide := w.Layout(ggui.Loose(ggui.Sz(1000, 1000)), ggui.Env{})
	if len(w.lines) != 1 {
		t.Fatalf("wide: %d lines, want 1", len(w.lines))
	}
	narrow := w.Layout(ggui.Loose(ggui.Sz(wide.W*0.7, 1000)), ggui.Env{})
	if len(w.lines) != 2 || w.lines[0] != "aaa bbb" || w.lines[1] != "ccc" {
		t.Fatalf("narrow: lines = %q, want [aaa bbb, ccc]", w.lines)
	}
	if narrow.W > wide.W*0.7 || narrow.H <= wide.H {
		t.Fatalf("narrow = %+v, want no wider than %v and taller than %v", narrow, wide.W*0.7, wide.H)
	}
}

func TestTextBreaksLongWordsBetweenRunes(t *testing.T) {
	t.Parallel()
	w := Text(strings.Repeat("x", 40))
	full := w.Layout(ggui.Loose(ggui.Sz(1000, 1000)), ggui.Env{})
	w.Layout(ggui.Loose(ggui.Sz(full.W/4, 1000)), ggui.Env{})
	if len(w.lines) < 4 {
		t.Fatalf("%d lines, want at least 4", len(w.lines))
	}
	for _, l := range w.lines {
		if textlayout.Width(l, w.faceAt(1)) > full.W/4 {
			t.Fatalf("line %q is wider than the limit", l)
		}
	}
}

func TestTextNoWrapKeepsOneLine(t *testing.T) {
	t.Parallel()
	w := Text("aaa bbb ccc").NoWrap()
	w.Layout(ggui.Loose(ggui.Sz(5, 1000)), ggui.Env{})
	if len(w.lines) != 1 {
		t.Fatalf("%d lines, want 1", len(w.lines))
	}
}

func TestTextSizeScalesLayout(t *testing.T) {
	t.Parallel()
	small := Text("hello").Size(10).Layout(ggui.Loose(ggui.Sz(1000, 1000)), ggui.Env{})
	big := Text("hello").Size(20).Layout(ggui.Loose(ggui.Sz(1000, 1000)), ggui.Env{})
	if big.W <= small.W || big.H <= small.H {
		t.Fatalf("size 20 = %+v not larger than size 10 = %+v", big, small)
	}
}

func TestTextHeightFollowsInheritedLineHeight(t *testing.T) {
	t.Parallel()
	w := Text("first\nsecond\nthird")
	c := ggui.Loose(ggui.Sz(1000, 1000))
	env := ggui.Env{}.WithText(ggui.TextStyle{Size: 20, LineHeight: 1})
	before := w.Layout(c, env)
	after := w.Layout(c, env.WithText(ggui.TextStyle{LineHeight: 2}))
	// Each of the three lines is a box of its line height: 20 at 1, 40 at 2.
	// Font metrics can leave a rounding residual when the heights are subtracted.
	if after.W != before.W || math.Abs(before.H-60) > 1e-9 || math.Abs(after.H-120) > 1e-9 {
		t.Fatalf("line spacing: before=%v after=%v; want unchanged width, 60 high and then 120", before, after)
	}
}

func TestTextEllipsisCutsWhatDoesNotFit(t *testing.T) {
	t.Parallel()
	w := Text("aaa bbb ccc\nshort").NoWrap().Ellipsis()
	full := w.Layout(ggui.Loose(ggui.Sz(1000, 1000)), ggui.Env{})
	if fmt.Sprint(w.lines) != "[aaa bbb ccc short]" {
		t.Fatalf("lines that fit were changed: %q", w.lines)
	}
	got := w.Layout(ggui.Loose(ggui.Sz(full.W*0.6, 1000)), ggui.Env{})
	if len(w.lines) != 2 || !strings.HasSuffix(w.lines[0], "…") || strings.HasSuffix(w.lines[0], " …") || w.lines[1] != "short" {
		t.Fatalf("lines = %q, want the first cut with an ellipsis and the second whole", w.lines)
	}
	if got.W > full.W*0.6 {
		t.Fatalf("width %v, want no more than %v", got.W, full.W*0.6)
	}
	w.Layout(ggui.Loose(ggui.Sz(1, 1000)), ggui.Env{})
	if w.lines[0] != "…" {
		t.Fatalf("with no room the line is %q, want the ellipsis alone", w.lines[0])
	}
}

func TestTextMaxLinesEndsTheLastShownLine(t *testing.T) {
	t.Parallel()
	w := Text("aaa bbb ccc ddd").MaxLines(2)
	wide := w.Layout(ggui.Loose(ggui.Sz(1000, 1000)), ggui.Env{})
	if len(w.lines) != 1 || w.lines[0] != "aaa bbb ccc ddd" {
		t.Fatalf("text that fits was cut: %q", w.lines)
	}
	narrow := w.Layout(ggui.Loose(ggui.Sz(wide.W*0.3, 1000)), ggui.Env{})
	if len(w.lines) != 2 || !strings.HasSuffix(w.lines[1], "…") {
		t.Fatalf("lines = %q, want two, the second ending in an ellipsis", w.lines)
	}
	for _, l := range w.lines {
		if textlayout.Width(l, w.faceAt(1)) > wide.W*0.3 {
			t.Fatalf("line %q is wider than the limit", l)
		}
	}
	two := Text("a\nb").Layout(ggui.Loose(ggui.Sz(1000, 1000)), ggui.Env{})
	if narrow.H != two.H {
		t.Fatalf("height %v, want two lines' %v", narrow.H, two.H)
	}
	p := ggui.NewProbe(w, ggui.Sz(wide.W*0.3, 100))
	defer p.Close()
	if _, ok := p.Semantics().Find(ggui.RoleText, "aaa bbb ccc ddd"); !ok {
		t.Fatal("the semantics tree lost the text that was cut")
	}
}

func TestDirectionalityMirrorsRowsAndColumns(t *testing.T) {
	t.Parallel()
	rtl := ggui.Env{}.With(ggui.DirectionKey, ggui.DirRTL)
	if rtl.Direction() != ggui.DirRTL || (ggui.Env{}).Direction() != ggui.DirLTR || ggui.DirRTL.String() != "rtl" {
		t.Fatal("Env.Direction does not follow DirectionKey")
	}
	row := Row(EmptyBox().Size(10, 10), EmptyBox().Size(20, 10))
	size := row.Layout(ggui.Loose(ggui.Sz(100, 100)), rtl)
	if row.rects[0].Origin.X != size.W-10 || row.rects[1].Origin.X != 0 {
		t.Fatalf("RTL row offsets %v in %v, want the first child rightmost", row.rects, size)
	}
	col := Column(EmptyBox().Size(10, 10), EmptyBox().Size(30, 10))
	col.Layout(ggui.Loose(ggui.Sz(100, 100)), rtl)
	if col.rects[0].Origin.X != 20 || col.rects[1].Origin.X != 0 {
		t.Fatalf("RTL column offsets %v, want AlignStart on the right", col.rects)
	}
	ltr := Row(EmptyBox().Size(10, 10), EmptyBox().Size(20, 10))
	ltr.Layout(ggui.Loose(ggui.Sz(100, 100)), ggui.Env{})
	if ltr.rects[0].Origin.X != 0 {
		t.Fatalf("LTR row moved: %v", ltr.rects)
	}
}

func TestTextUnderRTLStartsAtTheRight(t *testing.T) {
	t.Parallel()
	rtl := ggui.Env{}.With(ggui.DirectionKey, ggui.DirRTL)
	w := Text("שלום world")
	w.Layout(ggui.Loose(ggui.Sz(300, 100)), rtl)
	if len(w.bidi.lines) != 1 || w.bidi.lines[0] == nil {
		t.Fatal("RTL text was not reordered")
	}
	if a := xutil.Pick(w.alignSet, w.align, startAlign(w.bidi.dir)); a != 1 {
		t.Fatalf("default alignment under RTL is %v, want 1", a)
	}
	w.Align(0)
	if a := xutil.Pick(w.alignSet, w.align, startAlign(w.bidi.dir)); a != 0 {
		t.Fatalf("explicit Align(0) gave %v", a)
	}
	// The Latin word comes first in the reordered line: it is on the left.
	ps := w.bidi.lines[0]
	if ps[0].RTL || w.lines[0][ps[0].Start:ps[0].End] != "world" {
		t.Fatalf("pieces %+v, want world on the left", ps)
	}

	r := RichText(Span("ab"))
	r.Layout(ggui.Tight(ggui.Sz(200, 20)), rtl)
	var box ggui.Rect
	r.para.Rects(0, 2, 200, r.alignment(), func(b ggui.Rect) { box = b })
	if math.Abs(box.Origin.X+box.Size.W-200) > 0.01 {
		t.Fatalf("RTL rich text covers %v, want it at the right edge", box)
	}
	// The reordered lines, a selection, an underline and a rotated line
	// all paint into an image.
	img := ggfx.NewImage(300, 120)
	defer img.Deallocate()
	sel := RichText(Span("שלום "), Span("bold").Weight(ggui.WeightBold).Underline().OnTap(func() {})).Selectable()
	rot := Text("مرحبا 😀 abc")
	p := ggui.NewProbe(ggui.Directionality(ggui.DirRTL, Column(Text("مرحبا بالعالم 123 😀"), sel, ggui.FromFuncs(
		func(c ggui.Constraints, env ggui.Env) ggui.Size { return rot.Layout(c, env) },
		func(dst *ggui.Canvas, r ggui.Rect) { rot.PaintRotated(dst, r, 0.3) },
	))), ggui.Sz(300, 120))
	defer p.Close()
	p.RenderTo(img)
	p.Frame()
	node, ok := p.Semantics().Find(ggui.RoleText, "שלום bold")
	if !ok || node.Rect.Origin.X+node.Rect.Size.W < 299 {
		t.Fatalf("selectable RTL text at %v, want it at the right of the column", node.Rect)
	}
	p.Click(ggui.Pt(node.Rect.Origin.X+node.Rect.Size.W-2, node.Rect.Origin.Y+node.Rect.Size.H/2))
	p.Key("cmd+a")
	p.Frame()
	if sel.SelectedText() != "שלום bold" {
		t.Fatalf("select all in RTL selected %q", sel.SelectedText())
	}
}

func TestTextRasterizesAtScaledSize(t *testing.T) {
	t.Parallel()
	w := Text("x").Font(ggui.MustFont(goregular.TTF).NoFallback()).Size(14)
	face, ok := w.faceAt(2).(*text.GoTextFace)
	if !ok || face.Size != 28 {
		t.Fatalf("face at scale 2 = %+v, want a GoTextFace of size 28", face)
	}
	if w.faceAt(1).(*text.GoTextFace).Size != 14 {
		t.Fatal("layout face must stay at the logical size")
	}
}

// TestTextSkipsLinesOutsideTheClip paints a long Text into a canvas that
// shows one line of it: the lines outside are not shaped or drawn.
func TestTextSkipsLinesOutsideTheClip(t *testing.T) {
	img := ggfx.NewImage(400, 400)
	defer img.Deallocate()
	var s strings.Builder
	for i := range 200 {
		fmt.Fprintf(&s, "line %d of a long text\n", i)
	}
	full := &ggui.Canvas{Image: img}
	shown := full.Clip(ggui.Rct(ggui.Pt(0, 0), ggui.Sz(400, 20)))

	// Paint into the 1-line clip on a fresh Text: only the visible lines near
	// the clip should be shaped into txt.glyphs, leaving off-clip lines untouched.
	clippedTxt := Text(s.String()).NoWrap()
	size := clippedTxt.Layout(ggui.Loose(ggui.Sz(400, 1e6)), ggui.Env{})
	shown.Paint(clippedTxt, ggui.Rct(ggui.Point{}, size))
	shapedClipped := 0
	for _, g := range clippedTxt.glyphs {
		if len(g) > 0 {
			shapedClipped++
		}
	}
	if shapedClipped == 0 || shapedClipped > 8 {
		t.Fatalf("clipped paint shaped %d of 200 lines, want 1..8", shapedClipped)
	}

	fullTxt := Text(s.String()).NoWrap()
	fullTxt.Layout(ggui.Loose(ggui.Sz(400, 1e6)), ggui.Env{})
	full.Paint(fullTxt, ggui.Rct(ggui.Point{}, size))
	shapedFull := 0
	for _, g := range fullTxt.glyphs {
		if len(g) > 0 {
			shapedFull++
		}
	}
	if shapedFull < shapedClipped*4 {
		t.Fatalf("full 400px paint shaped %d lines vs clipped %d, expected far more", shapedFull, shapedClipped)
	}

	// Verify steady-state clipped paint stays low-allocation as well.
	one := testing.AllocsPerRun(5, func() { shown.Paint(clippedTxt, ggui.Rct(ggui.Point{}, size)) })
	if one > 8 {
		t.Errorf("steady clipped paint allocated %v times, want <= 8", one)
	}
}

// A Text laid out paints nothing, and fails nothing, on no Canvas or on
// one with no image.
func TestTextToleratesNilTargets(t *testing.T) {
	t.Parallel()
	w := Text("x")
	w.Layout(ggui.Loose(ggui.Sz(100, 100)), ggui.Env{})
	w.Paint(nil, ggui.Rct(ggui.Pt(0, 0), ggui.Sz(10, 10)))
	w.Paint(&ggui.Canvas{}, ggui.Rct(ggui.Pt(0, 0), ggui.Sz(10, 10)))
}

func TestTextWeightDrawsTheHeavierFace(t *testing.T) {
	t.Parallel()
	family := ggui.MustFont(goregular.TTF).WithWeight(ggui.WeightBold, ggui.MustFont(gobold.TTF))
	loose := ggui.Loose(ggui.Sz(1000, 1000))
	regular := Text("Weighty words").Font(family).Layout(loose, ggui.Env{})
	bold := Text("Weighty words").Font(family).Weight(ggui.WeightBold).Layout(loose, ggui.Env{})
	if bold.W <= regular.W {
		t.Fatalf("bold is %v wide, regular %v: want the bold face, which is wider", bold.W, regular.W)
	}
	inherited := Styled(Text("Weighty words")).Font(family).Weight(ggui.WeightBold)
	if got := inherited.Layout(loose, ggui.Env{}); got.W != bold.W {
		t.Fatalf("inherited bold is %v wide, want %v", got.W, bold.W)
	}
	// The built-in font has no bold, so it draws regular.
	if plain, heavy := Text("Weighty words").Layout(loose, ggui.Env{}), Text("Weighty words").Weight(ggui.WeightBold).Layout(loose, ggui.Env{}); plain != heavy {
		t.Fatalf("the built-in font drew bold %v against regular %v, want the same face", heavy, plain)
	}
}

func TestTextRecolorIsPaintOnly(t *testing.T) {
	t.Parallel()
	w := Text("x")
	w.Layout(ggui.Loose(ggui.Sz(100, 100)), ggui.Env{})
	v := w.props.Version()
	w.Color(color.RGBA{R: 255, A: 255})
	if w.props.Version() == v {
		t.Fatal("setting a color over the inherited one did not lay the text out again")
	}
	v = w.props.Version()
	w.Color(color.RGBA{G: 255, A: 255})
	if w.props.Version() != v {
		t.Fatal("swapping one color for another laid the text out again")
	}
	w.Color(nil)
	if w.props.Version() == v {
		t.Fatal("going back to the inherited color did not lay the text out again")
	}
}

// A Text a cache holds measures again when the emoji font changes. The
// font is set in a probe's world, which the probe's frames make the one
// its goroutine's widgets read, so that no other test's text sees it.
func TestEmojiSwitchInvalidatesCachedMeasurement(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("../assets/testdata/emoji-subset.ttf")
	if err != nil {
		t.Fatal(err)
	}
	w := Text("👩🏽‍💻")
	c := ggui.Cached(w)
	p := ggui.NewProbe(c, ggui.Sz(1000, 100)).Setup(func() { ggui.SetEmojiFont(ggui.MustFont(data)) })
	defer p.Close()
	p.Frame()
	constraints := ggui.Loose(ggui.Sz(1000, 100))
	env := ggui.Env{}
	c.Layout(constraints, env)
	old := w.wrapped.generation
	ggui.SetEmojiFont(nil)
	c.Layout(constraints, env)
	if w.wrapped.generation == old {
		t.Fatal("cached text did not remeasure after font switch")
	}
}

// stamp paints its label twice in different colors, as a shimmer does.
type stamp struct {
	widgetseal.Impl
	label *TextWidget
}

func (s *stamp) Layout(c ggui.Constraints, env ggui.Env) ggui.Size { return s.label.Layout(c, env) }

func (s *stamp) Paint(dst *ggui.Canvas, r ggui.Rect) {
	s.label.Color(color.White)
	dst.Paint(s.label, r)
	s.label.Color(color.Black)
	dst.Paint(s.label, r)
}

func TestPaintTimeWritesScheduleNoLayout(t *testing.T) {
	t.Parallel()
	p := ggui.NewProbe(&stamp{label: Text("hi")}, ggui.Sz(100, 20))
	defer p.Close()
	p.Frame()
	p.Frame()
	// The layout generation is this goroutine's, so nothing another test
	// does moves it.
	before := reactive.LayoutGen()
	p.Frame()
	if reactive.LayoutGen() != before {
		t.Fatal("configuring a child while painting scheduled a layout")
	}
}

func TestSemanticsTextRoles(t *testing.T) {
	t.Parallel()
	p := ggui.NewProbe(Column(Text("Heading").Role(ggui.RoleHeading), Text("body"), Text("")), ggui.Sz(200, 200))
	defer p.Close()
	tree := p.Semantics()
	want := `heading "Heading"
text "body"
`
	if got := tree.String(); got != want {
		t.Fatalf("tree =\n%s\nwant\n%s", got, want)
	}
}

// A Text scrolled out of view, whose drawing the clip culls, is still in
// the semantics tree, flagged as off screen.
func TestTextOutOfViewKeepsItsSemantics(t *testing.T) {
	t.Parallel()
	p := ggui.NewProbe(Scroll(Column(EmptyBox().Size(100, 500), Text("offscreen text"))), ggui.Sz(100, 100))
	defer p.Close()
	n, ok := p.Semantics().Find(ggui.RoleText, "offscreen text")
	if !ok || !n.Offscreen {
		t.Fatalf("found %v, offscreen %v; want the text, flagged", ok, n.Offscreen)
	}
}

func TestTextFractionalScaleMatchesPaintFace(t *testing.T) {
	t.Parallel()
	const sample = "The quick brown fox jumps over the lazy dog 0123456789 repeatedly"
	font := ggui.MustFont(goregular.TTF).NoFallback()

	for _, scale := range []float64{1, 1.25, 1.5, 1.75, 2} {
		for _, size := range []float64{13, 14, 15} {
			// Single-line natural width must match the painted face at scale.
			single := Text(sample).Font(font).Size(size).NoWrap()
			p := ggui.NewProbe(single, ggui.Sz(1200, 100))
			p.SetScale(scale)
			p.Frame()
			face := single.faceAt(scale)
			wantW := textlayout.Width(sample, face) / scale
			if math.Abs(single.widths[0]-wantW) > 1e-9 || math.Abs(single.natural.W-wantW) > 1e-9 {
				t.Fatalf("scale %g size %g: measured width=%v natural=%v, want painted width %v",
					scale, size, single.widths[0], single.natural.W, wantW)
			}
			m := face.Metrics()
			if base, ok := single.Baseline(); !ok || math.Abs(base-m.HAscent/scale) > 1e-9 {
				t.Fatalf("scale %g size %g: baseline=%v ok=%v, want %v", scale, size, base, ok, m.HAscent/scale)
			}
			p.Close()

			// Wrapped + ellipsized lines must never exceed maxW when painted at scale.
			const maxW = 180.0
			wrapped := Text(sample).Font(font).Size(size).MaxLines(2).Ellipsis()
			pw := ggui.NewProbe(wrapped, ggui.Sz(maxW, 100))
			pw.SetScale(scale)
			img := ggfx.NewImage(int(math.Ceil(maxW*scale)), int(math.Ceil(100*scale)))
			pw.RenderTo(img)
			pw.Frame()
			wface := wrapped.faceAt(scale)
			for i, line := range wrapped.lines {
				paintedW := textlayout.Width(line, wface) / scale
				if paintedW > maxW+1e-9 {
					t.Fatalf("scale %g size %g line %d %q: painted width %v exceeds maxW %v",
						scale, size, i, line, paintedW, maxW)
				}
				if math.Abs(wrapped.widths[i]-paintedW) > 1e-9 {
					t.Fatalf("scale %g size %g line %d: cached width %v != painted width %v",
						scale, size, i, wrapped.widths[i], paintedW)
				}
			}
			img.Deallocate()
			pw.Close()
		}
	}
}

func TestTextBidiFractionalScaleConsistency(t *testing.T) {
	t.Parallel()
	const sample = "שלום world 12345"
	for _, scale := range []float64{1, 1.25, 1.5, 1.75, 2} {
		w := Text(sample).Size(13)
		p := ggui.NewProbe(ggui.Directionality(ggui.DirRTL, w), ggui.Sz(300, 60))
		p.SetScale(scale)
		img := ggfx.NewImage(int(math.Ceil(300*scale)), int(math.Ceil(60*scale)))
		p.RenderTo(img)
		p.Frame()
		if w.bidi == nil || len(w.bidi.lines) != 1 || w.bidi.lines[0] == nil {
			t.Fatalf("scale %g: RTL line was not reordered", scale)
		}
		if w.bidi.key.scale != scale {
			t.Fatalf("scale %g: bidi key scale=%v", scale, w.bidi.key.scale)
		}
		img.Deallocate()
		p.Close()
	}
}

func TestSelectableTextColorUpdatesConcreteColor(t *testing.T) {
	t.Parallel()
	red := color.NRGBA{R: 255, A: 255}
	blue := color.NRGBA{B: 255, A: 255}
	txt := Text("hello").Color(red).Selectable()
	p := ggui.NewProbe(txt, ggui.Sz(200, 60))
	defer p.Close()
	p.Frame()
	if got := txt.rich.w.styles[0].Color; got != red {
		t.Fatalf("initial selectable color = %v, want red", got)
	}
	txt.Color(blue)
	p.Frame()
	if got := txt.rich.w.styles[0].Color; got != blue {
		t.Fatalf("updated selectable color = %v, want blue", got)
	}
}

// ascentSpy notes the ascent its Canvas gives a font.
type ascentSpy struct {
	widgetseal.Impl
	font *ggui.Font
	size float64
	got  *float64
}

func (a ascentSpy) Layout(c ggui.Constraints, _ ggui.Env) ggui.Size {
	return c.Constrain(ggui.Sz(10, 10))
}
func (a ascentSpy) Paint(dst *ggui.Canvas, _ ggui.Rect) { *a.got = dst.TextAscent(a.font, a.size) }

// Canvas.TextAscent is where a Text in the same font and size has its
// baseline, at any scale: what a custom widget draws with DrawText that
// far above a line's baseline stands on it, as the text beside it does.
func TestCanvasTextAscentIsWhereATextHasItsBaseline(t *testing.T) {
	t.Parallel()
	font := ggui.MustFont(goregular.TTF).NoFallback()
	for _, scale := range []float64{1, 1.5, 2} {
		for _, size := range []float64{11, 14, 32} {
			var got float64
			text := Text("Hxg").Font(font).Size(size)
			p := ggui.NewProbe(Column(text, ascentSpy{font: font, size: size, got: &got}), ggui.Sz(200, 100))
			p.SetScale(scale)
			p.Frame()
			want, ok := ggui.BaselineOf(text)
			p.Close()
			if !ok || got <= 0 || math.Abs(got-want) > 0.01 {
				t.Errorf("at scale %v the ascent at size %v is %v, and a Text's baseline %v", scale, size, got, want)
			}
			if got < 0.6*size || got > 1.2*size {
				t.Errorf("at scale %v the ascent at size %v is %v, which is no ascent of a Latin font", scale, size, got)
			}
		}
	}
}

// referenceLayoutText mirrors TextWidget.layoutLines using unbounded
// textlayout.Wrap + slice so bounded MaxLines wrapping can be checked for 100%
// equivalence on lines, widths, natural size, truncation, oneLine, and bidi.
func referenceLayoutText(w *TextWidget, maxW float64, env ggui.Env, scale float64) {
	w.resolved = env.ResolveText(w.style)
	w.lineBox = lineHeightSet(env, w.style)
	st, gen := w.engine()
	fits := w.wrap || w.ellipsis || w.maxLines > 0
	key := wrapKey{generation: gen, maxW: xutil.Pick(fits, maxW, 0), scale: scale}
	face := faceOf(st, scale)
	w.wrapped = key
	w.wrapDirty = false
	w.lines = textlayout.Wrap(w.value, face, xutil.Pick(w.wrap, key.maxW, 0)*scale)
	w.truncated = false
	if n := w.maxLines; n > 0 && len(w.lines) > n {
		w.lines = w.lines[:n]
		w.lines[n-1] = textlayout.Ellipsize(w.lines[n-1], face, key.maxW*scale, true)
		w.truncated = true
	}
	if w.ellipsis {
		for i, line := range w.lines {
			w.lines[i] = textlayout.Ellipsize(line, face, key.maxW*scale, false)
			w.truncated = w.truncated || w.lines[i] != line
		}
	}
	w.oneLine = !w.truncated && len(w.lines) == 1 && len(w.lines[0]) == len(w.value)
	w.widths = w.widths[:0]
	var maxLW float64
	for _, line := range w.lines {
		lw := textlayout.Width(line, face) / scale
		w.widths = append(w.widths, lw)
		maxLW = max(maxLW, lw)
	}
	m := face.Metrics()
	ascent, descent := m.HAscent/scale, m.HDescent/scale
	w.lead = 0
	if w.lineBox {
		w.lead = (w.spacing() - ascent - descent) / 2
	}
	w.natural = ggui.Sz(maxLW, float64(len(w.lines)-1)*w.spacing()+ascent+descent+2*w.lead)
	w.ascent = w.lead + ascent
	w.layoutBidi(env, true)
}

func TestTextMaxLinesDifferentialMatchesReference(t *testing.T) {
	t.Parallel()
	font := ggui.MustFont(goregular.TTF)
	samples := []struct {
		name string
		s    string
	}{
		{"empty", ""},
		{"single_word", "hello"},
		{"empty_lines", "\n\na\n\nb\n\n"},
		{"trailing_nl", "first\nsecond\n"},
		{"trailing_crlf", "first\r\nsecond\r\nthird\r\n"},
		{"exact_three", "one\ntwo\nthree"},
		{"four_lines", "one\ntwo\nthree\nfour"},
		{"korean", "빠른 갈색 여우가 게으른 개를 뛰어넘습니다. 한글은 공백에서만 줄바꿈이 일어납니다.\n두 번째 문단도 확인합니다.\n세 번째 문단\n네 번째"},
		{"emoji_zwj", "Hello 👍🏽 world 👩\u200d💻 👨\u200d👩\u200d👧\u200d👦 🇰🇷🇺🇸 café e\u0301\nSecond line 🎉🔥\nThird line"},
		{"bidi_rtl", "مرحبا بالعالم هذا نص عربي طويل لاختبار التفاف الأسطر\nשלום עולם mixed English 12345\nסוף"},
		{"single_massive_para", strings.Repeat("alpha beta gamma delta epsilon zeta eta theta ", 120)},
		{"many_paragraphs", strings.Repeat("Paragraph line with several words to wrap cleanly.\n", 30)},
	}
	configs := []struct {
		name     string
		noWrap   bool
		ellipsis bool
		maxLines int
	}{
		{"wrap_max1", false, false, 1},
		{"wrap_max2", false, false, 2},
		{"wrap_max3", false, false, 3},
		{"wrap_unlimited", false, false, 0},
		{"wrap_max1_ellipsis", false, true, 1},
		{"wrap_max3_ellipsis", false, true, 3},
		{"nowrap_max1", true, false, 1},
		{"nowrap_max3", true, false, 3},
		{"nowrap_max1_ellipsis", true, true, 1},
		{"nowrap_max3_ellipsis", true, true, 3},
		{"nowrap_unlimited", true, false, 0},
	}
	envs := []struct {
		name string
		env  ggui.Env
	}{
		{"ltr", ggui.Env{}},
		{"rtl", ggui.Env{}.With(ggui.DirectionKey, ggui.DirRTL)},
	}
	widths := []float64{0, 1, 25, 80, 160, 320, 1000, math.Inf(1)}
	scales := []float64{1, 1.25, 1.5}

	for _, sm := range samples {
		for _, cfg := range configs {
			for _, ev := range envs {
				for _, scale := range scales {
					for _, maxW := range widths {
						build := func() *TextWidget {
							w := Text(sm.s).Font(font).Size(13).MaxLines(cfg.maxLines)
							if cfg.noWrap {
								w.NoWrap()
							}
							if cfg.ellipsis {
								w.Ellipsis()
							}
							return w
						}
						got := build()
						got.resolved = ev.env.ResolveText(got.style)
						got.lineBox = lineHeightSet(ev.env, got.style)
						got.layoutLines(maxW, ev.env, scale)

						want := build()
						referenceLayoutText(want, maxW, ev.env, scale)

						if !slices.Equal(got.lines, want.lines) || !slices.Equal(got.widths, want.widths) {
							t.Fatalf("%s/%s/%s scale=%g w=%v: lines=%q widths=%v, want lines=%q widths=%v",
								sm.name, cfg.name, ev.name, scale, maxW, got.lines, got.widths, want.lines, want.widths)
						}
						if got.natural != want.natural || got.ascent != want.ascent || got.lead != want.lead {
							t.Fatalf("%s/%s/%s scale=%g w=%v: natural=%v ascent=%v lead=%v, want %v %v %v",
								sm.name, cfg.name, ev.name, scale, maxW, got.natural, got.ascent, got.lead, want.natural, want.ascent, want.lead)
						}
						if got.truncated != want.truncated || got.oneLine != want.oneLine {
							t.Fatalf("%s/%s/%s scale=%g w=%v: truncated=%v oneLine=%v, want %v %v",
								sm.name, cfg.name, ev.name, scale, maxW, got.truncated, got.oneLine, want.truncated, want.oneLine)
						}
						if (got.bidi == nil) != (want.bidi == nil) {
							t.Fatalf("%s/%s/%s scale=%g w=%v: bidi nil mismatch got=%v want=%v",
								sm.name, cfg.name, ev.name, scale, maxW, got.bidi == nil, want.bidi == nil)
						}
						if got.bidi != nil {
							if len(got.bidi.lines) != len(want.bidi.lines) {
								t.Fatalf("%s/%s/%s scale=%g w=%v: bidi lines len %d != %d",
									sm.name, cfg.name, ev.name, scale, maxW, len(got.bidi.lines), len(want.bidi.lines))
							}
							for i := range want.bidi.lines {
								gp, wp := got.bidi.lines[i], want.bidi.lines[i]
								if len(gp) != len(wp) || paragraph.Width(gp) != paragraph.Width(wp) {
									t.Fatalf("%s/%s/%s scale=%g w=%v line %d: bidi pieces mismatch",
										sm.name, cfg.name, ev.name, scale, maxW, i)
								}
							}
						}
					}
				}
			}
		}
	}
}

func BenchmarkTextMaxLines(b *testing.B) {
	var multiSB strings.Builder
	for i := range 200 {
		if i > 0 {
			multiSB.WriteByte('\n')
		}
		fmt.Fprintf(&multiSB, "Paragraph %03d: The quick brown fox jumps over the lazy dog and 한글 텍스트 미리보기 tests wrapping cleanly.", i)
	}
	multiPara := multiSB.String()

	var singleSB strings.Builder
	for i := range 400 {
		if i > 0 {
			singleSB.WriteByte(' ')
		}
		fmt.Fprintf(&singleSB, "word%03d quick brown fox jumps over lazy dog", i)
	}
	singlePara := singleSB.String()

	cases := []struct {
		name   string
		text   string
		noWrap bool
	}{
		{"multi_para", multiPara, false},
		{"multi_para_nowrap", multiPara, true},
		{"single_long_para", singlePara, false},
	}
	for _, tc := range cases {
		for _, maxLines := range []int{1, 3, 0} {
			label := fmt.Sprintf("%s/max=%d", tc.name, maxLines)
			if maxLines == 0 {
				label = tc.name + "/unlimited"
			}
			b.Run(label+"/vary_width", func(b *testing.B) {
				w := Text(tc.text).MaxLines(maxLines)
				if tc.noWrap {
					w.NoWrap()
				}
				env := ggui.Env{}
				width := 180.0
				w.Layout(ggui.Loose(ggui.Sz(width, ggui.Unbounded)), env)
				b.ReportAllocs()
				b.ResetTimer()
				for b.Loop() {
					width = 180 + math.Mod(width*1.618, 240)
					w.Layout(ggui.Loose(ggui.Sz(width, ggui.Unbounded)), env)
				}
			})
			b.Run(label+"/cache_hit", func(b *testing.B) {
				w := Text(tc.text).MaxLines(maxLines)
				if tc.noWrap {
					w.NoWrap()
				}
				env := ggui.Env{}
				c := ggui.Loose(ggui.Sz(240, ggui.Unbounded))
				w.Layout(c, env)
				b.ReportAllocs()
				b.ResetTimer()
				for b.Loop() {
					w.Layout(c, env)
				}
			})
		}
	}
}
