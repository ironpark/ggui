package ui_test

import (
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

func TestCodeBlockCopiesOriginalAndFollowsSource(t *testing.T) {
	t.Parallel()
	source := ggui.State("package main\n\n// 한글\nfunc main() {}\n")
	var copied []string
	block := ui.CodeBlockOf(source).Language("go").Header("main.go").LineNumbers(true).
		OnCopy(func(code string) { copied = append(copied, code) })
	p := ggui.NewProbe(widget.Column(block), ggui.Sz(380, 260))
	defer p.Close()
	node(t, p.Semantics(), ggui.RoleGroup, "main.go · go")
	p.Tap("Copy code")
	node(t, p.Semantics(), ggui.RoleStatus, "Code copied")
	if got := p.Clipboard().Read(); got != reactive.Peek(source) || len(copied) != 1 || copied[0] != got {
		t.Fatalf("copy changed source or missed callback: %q, %q", got, copied)
	}
	reactive.Set(source, "changed\r\n\tvalue")
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleStatus, "Code copied"); ok {
		t.Fatal("copy feedback survived changed source")
	}
	node(t, p.Semantics(), ggui.RoleText, reactive.Peek(source))
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	if got := p.Clipboard().Read(); got != reactive.Peek(source) {
		t.Fatalf("keyboard copied stale source: %q", got)
	}
	block.Code("literal")
	reactive.Set(source, "detached reader")
	p.Tap("Copy code")
	if got := p.Clipboard().Read(); got != "literal" {
		t.Fatalf("literal failed to detach reader: %q", got)
	}
}

func TestCodeBlockKeyboardViewportAndSelection(t *testing.T) {
	t.Parallel()
	code := strings.Repeat(strings.Repeat("wide code ", 25)+"\n", 20)
	block := ui.CodeBlock(code).Height(100)
	p := ggui.NewProbe(widget.Column(block), ggui.Sz(260, 220))
	defer p.Close()
	// Without a header the copy action floats over the code, after it in the Tab order.
	p.Type(ggui.Mods{}, ggui.KeyTab)
	if focused, ok := p.Semantics().Focused(); !ok || focused.Name != "Code content" {
		t.Fatal("code viewport is not a Tab stop", focused)
	}
	before := node(t, p.Semantics(), ggui.RoleText, code)
	p.Type(ggui.Mods{}, ggui.KeyArrowRight, ggui.KeyPageDown)
	after := node(t, p.Semantics(), ggui.RoleText, code)
	if after.Full.Origin.X >= before.Full.Origin.X || after.Full.Origin.Y >= before.Full.Origin.Y {
		t.Fatal("keyboard did not scroll both axes")
	}
	p.Key("cmd+a", "cmd+c")
	if p.Clipboard().Read() != code {
		t.Fatal("focused viewport cannot select and copy code")
	}
	p.Type(ggui.Mods{}, ggui.KeyHome)
	if home := node(t, p.Semantics(), ggui.RoleText, code); home.Full.Origin != before.Full.Origin {
		t.Fatal("Home did not return to start")
	}
}

func TestCodeBlockKeepsCodeLTRInsideRTL(t *testing.T) {
	t.Parallel()
	code := "short\na much longer second line"
	block := ui.CodeBlock(code).LineNumbers(true).StartLine(50)
	p := ggui.NewProbe(ggui.Directionality(ggui.DirRTL, widget.Column(block)), ggui.Sz(360, 180))
	defer p.Close()
	text := node(t, p.Semantics(), ggui.RoleText, code)
	if copy := node(t, p.Semantics(), ggui.RoleButton, "Copy code"); copy.Rect.Origin.X != 8 {
		t.Fatal("floating copy action did not follow RTL", copy.Rect)
	}
	p.Click(text.Full.Origin.Add(ggui.Pt(1, 4)))
	text = node(t, p.Semantics(), ggui.RoleText, code)
	if text.SelStart != 0 || text.SelEnd != 0 {
		t.Fatal("RTL inherited into code alignment", text.SelStart, text.SelEnd)
	}
	p.Tap("Copy code")
	if p.Clipboard().Read() != code {
		t.Fatal("start line changed copied code")
	}
}

func TestCodeBlockSelectionExcludesLineNumbers(t *testing.T) {
	t.Parallel()
	code := "first\nsecond\nthird\n"
	block := ui.CodeBlock(code).LineNumbers(true).CopyButton(false)
	p := ggui.NewProbe(widget.Column(block), ggui.Sz(300, 200))
	defer p.Close()
	if _, ok := p.Semantics().Find(ggui.RoleButton, "Copy code"); ok {
		t.Fatal("hidden copy action is present")
	}
	if _, ok := p.Semantics().Find(ggui.RoleText, "1\n2\n3\n4"); ok {
		t.Fatal("decorative gutter is announced")
	}
	text := node(t, p.Semantics(), ggui.RoleText, code)
	p.PerformAction(text.ID, ggui.SemanticsAction{Kind: ggui.ActionFocus})
	p.Key("cmd+a", "cmd+c")
	if got := p.Clipboard().Read(); got != code {
		t.Fatalf("selection copied %q, want source %q", got, code)
	}
	block.CopyButton(true)
	p.Frame()
	node(t, p.Semantics(), ggui.RoleButton, "Copy code")
}

func TestCodeBlockScrollsBothAxesWithFixedHeader(t *testing.T) {
	t.Parallel()
	code := strings.Repeat(strings.Repeat("long code ", 30)+"\n", 30)
	block := ui.CodeBlock(code).Header("output.log").Height(100).LineNumbers(true)
	p := ggui.NewProbe(widget.Column(block), ggui.Sz(260, 240))
	defer p.Close()
	before := node(t, p.Semantics(), ggui.RoleText, code)
	button := node(t, p.Semantics(), ggui.RoleButton, "Copy code")
	p.Scroll(ggui.Pt(140, 85), ggui.Pt(-8, 0))
	p.Advance(200 * time.Millisecond)
	horizontal := node(t, p.Semantics(), ggui.RoleText, code)
	if horizontal.Full.Origin.X >= before.Full.Origin.X {
		t.Fatal("long code did not scroll horizontally")
	}
	p.Scroll(ggui.Pt(140, 85), ggui.Pt(0, -8))
	p.Advance(200 * time.Millisecond)
	vertical := node(t, p.Semantics(), ggui.RoleText, code)
	if vertical.Full.Origin.Y >= before.Full.Origin.Y {
		t.Fatal("long code did not scroll vertically")
	}
	if after := node(t, p.Semantics(), ggui.RoleButton, "Copy code"); after.Rect != button.Rect {
		t.Fatal("copy header moved with the code")
	}
	p.Tap("Copy code")
	if p.Clipboard().Read() != code {
		t.Fatal("scrolling changed copied source")
	}
	block.Code("short")
	p.Frame()
	short := node(t, p.Semantics(), ggui.RoleText, "short")
	if short.Full.Origin.X < 0 || short.Full.Origin.Y < button.Rect.Origin.Y {
		t.Fatal("shrinking source did not clamp scroll offsets")
	}
}

func TestCodeBlockEmptyAndNarrowConstraints(t *testing.T) {
	t.Parallel()
	for _, size := range []ggui.Size{ggui.Sz(0, 0), ggui.Sz(24, 20), ggui.Sz(140, 120)} {
		block := ui.CodeBlock("").Header(strings.Repeat("long ", 30)).LineNumbers(true)
		got := block.Layout(ggui.Loose(size), ggui.Env{})
		if got.W < 0 || got.H < 0 || got.W > size.W || got.H > size.H {
			t.Fatalf("size %v escaped %v", got, size)
		}
	}
	p := ggui.NewProbe(widget.Column(ui.CodeBlock("")), ggui.Sz(180, 100))
	defer p.Close()
	p.Clipboard().Write("old")
	p.Tap("Copy code")
	if p.Clipboard().Read() != "" {
		t.Fatal("empty code did not clear clipboard")
	}
}

func TestCodeBlockWrappedDiffGutterAlignsAndCopiesSource(t *testing.T) {
	t.Parallel()
	first := strings.Repeat("long source with spaces ", 7)
	code := first + "\nadded source\nremoved source\n"
	styles := map[int]ui.CodeLineStyle{1: ui.CodeLineHighlighted, 2: ui.CodeLineAdded, 3: ui.CodeLineRemoved}
	block := ui.CodeBlock(code).LineNumbers(true).StartLine(10).Wrap(true).LineStyles(styles).Height(500)
	styles[2] = ui.CodeLineRemoved // the widget owns a copy
	p := ggui.NewProbe(widget.Column(block), ggui.Sz(260, 650))
	defer p.Close()
	firstLine := node(t, p.Semantics(), ggui.RoleText, "Highlighted line 10")
	added := node(t, p.Semantics(), ggui.RoleText, "Added line 11")
	removed := node(t, p.Semantics(), ggui.RoleText, "Removed line 12")
	text := node(t, p.Semantics(), ggui.RoleText, code)
	if text.Full.Size.W > 260 || firstLine.Full.Size.H <= added.Full.Size.H {
		t.Fatal("long first line did not wrap", text.Full, firstLine.Full, added.Full)
	}
	if added.Full.Origin.Y != firstLine.Full.Origin.Y+firstLine.Full.Size.H || removed.Full.Origin.Y != added.Full.Origin.Y+added.Full.Size.H {
		t.Fatal("logical line decorations overlap")
	}
	p.Click(ggui.Pt(text.Full.Origin.X+1, added.Full.Origin.Y+2))
	selected := node(t, p.Semantics(), ggui.RoleText, code)
	if selected.SelStart != len(first)+1 {
		t.Fatalf("wrapped gutter does not align with source: selected %d, want %d", selected.SelStart, len(first)+1)
	}
	p.Key("cmd+a", "cmd+c")
	if p.Clipboard().Read() != code {
		t.Fatal("selection included diff markers or line numbers")
	}
	block.Wrap(false)
	p.Frame()
	unwrapped := node(t, p.Semantics(), ggui.RoleText, code)
	if unwrapped.Full.Size.H >= text.Full.Size.H || unwrapped.Full.Size.W <= text.Full.Size.W {
		t.Fatal("Wrap(false) did not restore horizontal source layout")
	}
	block.LineStyles(nil)
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleText, "Added line 11"); ok {
		t.Fatal("clearing decorations left stale annotations")
	}
}

// Code is numbered and marked line for line as its text shows it: with
// "\r\n" or any other line break for its line ends as with "\n". A break
// the text ends a line at and the gutter does not left one number beside
// two lines.
func TestCodeBlockNumbersTheLinesItsTextShows(t *testing.T) {
	t.Parallel()
	styles := map[int]ui.CodeLineStyle{1: ui.CodeLineHighlighted, 2: ui.CodeLineAdded, 3: ui.CodeLineRemoved}
	rows := func(code string) (text, first, added, removed ggui.Rect) {
		block := ui.CodeBlock(code).LineNumbers(true).LineStyles(styles).Height(300)
		p := ggui.NewProbe(widget.Column(block), ggui.Sz(260, 400))
		defer p.Close()
		sem := p.Semantics()
		return node(t, sem, ggui.RoleText, code).Full, node(t, sem, ggui.RoleText, "Highlighted line 1").Full,
			node(t, sem, ggui.RoleText, "Added line 2").Full, node(t, sem, ggui.RoleText, "Removed line 3").Full
	}
	text, first, added, removed := rows("one\ntwo\nthree\n")
	for _, brk := range []string{"\r\n", "\r", "\v", "\f", "\u0085", "\u2028", "\u2029"} {
		gotText, gotFirst, gotAdded, gotRemoved := rows("one" + brk + "two" + brk + "three" + brk)
		if gotText.Size.H != text.Size.H || gotFirst != first || gotAdded != added || gotRemoved != removed {
			t.Fatalf("with %q the code is %v and its lines at %v, %v and %v; with LF %v and %v, %v and %v",
				brk, gotText, gotFirst, gotAdded, gotRemoved, text, first, added, removed)
		}
	}
}

func TestCodeBlockWrappedSparseExtentTreeAlignment(t *testing.T) {
	t.Parallel()
	var sb strings.Builder
	for i := range 200 {
		if i == 0 || i == 100 || i == 199 {
			sb.WriteString(strings.Repeat("wrapped long line token ", 8))
			sb.WriteByte('\n')
		} else {
			sb.WriteString("short\n")
		}
	}
	code := sb.String()
	styles := map[int]ui.CodeLineStyle{1: ui.CodeLineHighlighted, 101: ui.CodeLineAdded, 200: ui.CodeLineRemoved}
	block := ui.CodeBlock(code).LineNumbers(true).Wrap(true).LineStyles(styles).Height(0)
	p := ggui.NewProbe(widget.Column(block), ggui.Sz(260, 8000))
	defer p.Close()
	sem := p.Semantics()
	l1 := node(t, sem, ggui.RoleText, "Highlighted line 1").Full
	l101 := node(t, sem, ggui.RoleText, "Added line 101").Full
	l200 := node(t, sem, ggui.RoleText, "Removed line 200").Full
	if l1.Size.H <= 0 || l101.Size.H <= 0 || l200.Size.H <= 0 {
		t.Fatalf("invalid wrapped line heights: %v %v %v", l1, l101, l200)
	}
	if l101.Origin.Y <= l1.Origin.Y+l1.Size.H || l200.Origin.Y <= l101.Origin.Y+l101.Size.H {
		t.Fatalf("wrapped line offsets not strictly ordered: l1=%v l101=%v l200=%v", l1, l101, l200)
	}
	// Verify line 101 clicks to the exact start byte offset of source line 101.
	text := node(t, sem, ggui.RoleText, code)
	wantOff := strings.Index(code, "short\n") // line 2 start
	for range 99 {
		wantOff += len("short\n")
	}
	p.Click(ggui.Pt(text.Full.Origin.X+1, l101.Origin.Y+2))
	sel := node(t, p.Semantics(), ggui.RoleText, code)
	if sel.SelStart != wantOff {
		t.Fatalf("wrapped line 101 click selected byte %d, want %d", sel.SelStart, wantOff)
	}
}

func TestCodeBlockSpansAndBindSpans(t *testing.T) {
	t.Parallel()
	code := "func main() { return }"
	spans := ggui.State([]widget.TextSpan(nil))
	block := ui.CodeBlock(code).Language("go").BindSpans(spans)
	p := ggui.NewProbe(widget.Column(block), ggui.Sz(400, 200))
	defer p.Close()

	// Nil spans fall back to the plain source string.
	node(t, p.Semantics(), ggui.RoleText, code)

	// Publishing styled spans updates rendering while preserving exact text & copy.
	reactive.Set(spans, []widget.TextSpan{
		widget.Span("func").Color(color.RGBA{R: 0x89, G: 0x30, B: 0xa8, A: 0xff}),
		widget.Span(" main() { return }"),
	})
	p.Frame()
	node(t, p.Semantics(), ggui.RoleText, code)

	p.Tap("Copy code")
	if got := p.Clipboard().Read(); got != code {
		t.Fatalf("copied %q, want %q", got, code)
	}

	// Clearing spans via Spans(nil) detaches the reader cleanly.
	block.Spans(nil)
	p.Frame()
	node(t, p.Semantics(), ggui.RoleText, code)
}
