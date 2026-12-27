package ui_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

func TestTextFieldCallbacksFollowEditsSubmitAndBlur(t *testing.T) {
	t.Parallel()
	value := ggui.State("")
	var changes, submits, commits []string
	field := ui.TextField(value).Name("Code").
		Filter(func(s string) string { return strings.Map(dropDigits, s) }).
		OnChange(func(s string) { changes = append(changes, s) }).
		OnSubmit(func(s string) { submits = append(submits, s) }).
		OnCommit(func(s string) { commits = append(commits, s) })
	p := ggui.NewProbe(widget.Column(field, ui.Button("Elsewhere", nil)), ggui.Sz(300, 120))
	defer p.Close()
	p.Tap("Code")
	paste(p, "a1b2")
	if got := reactive.Peek(value); got != "ab" {
		t.Fatalf("Filter left %q, want %q", got, "ab")
	}
	if len(changes) == 0 || changes[len(changes)-1] != "ab" {
		t.Fatalf("OnChange saw %q, want it to end with the filtered value", changes)
	}
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	if len(submits) != 1 || submits[0] != "ab" {
		t.Fatalf("Enter submitted %q, want [ab]", submits)
	}
	paste(p, "c")
	p.Tap("Elsewhere")
	if len(commits) < 2 || commits[len(commits)-1] != "abc" {
		t.Fatalf("OnCommit saw %q, want a commit on submit and on blur ending with abc", commits)
	}
}

// paste enters s into the focused editor by pasting it: headless probes have
// no IME, which is how editors receive typed text.
func paste(p *ggui.Probe, s string) {
	p.Clipboard().Write(s)
	p.Key("cmd+v")
}

// dropDigits is a strings.Map function that removes ASCII digits.
func dropDigits(r rune) rune {
	if r >= '0' && r <= '9' {
		return -1
	}
	return r
}

func TestTextFieldMultilineBreaksOnEnterAndSubmitsOnCmdEnter(t *testing.T) {
	t.Parallel()
	value := ggui.State("")
	submitted := ""
	single := ui.TextField(ggui.State("")).Name("Single")
	multi := ui.TextField(value).Name("Notes").Multiline().Lines(3).OnSubmit(func(s string) { submitted = s })
	p := ggui.NewProbe(widget.Column(single, multi), ggui.Sz(300, 300))
	defer p.Close()
	one, _ := p.FindRole(ggui.RoleTextField, "Single")
	three, _ := p.FindRole(ggui.RoleTextField, "Notes")
	if three.Rect.Size.H < 1.5*one.Rect.Size.H {
		t.Fatalf("a three-line field is %v tall next to a single line's %v", three.Rect.Size.H, one.Rect.Size.H)
	}
	p.Tap("Notes")
	paste(p, "a")
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	paste(p, "b")
	if got := reactive.Peek(value); got != "a\nb" || submitted != "" {
		t.Fatalf("Enter in a multiline field gave %q and submitted %q; want a line break and no submit", got, submitted)
	}
	p.Key("cmd+enter")
	if submitted != "a\nb" {
		t.Fatalf("cmd+enter submitted %q, want %q", submitted, "a\nb")
	}
}

func TestTextFieldBindPlaceholderFollowsItsReader(t *testing.T) {
	t.Parallel()
	hint := ggui.State("Message #general")
	p := ggui.NewProbe(ui.TextField(ggui.State("")).BindPlaceholder(hint), ggui.Sz(300, 60))
	defer p.Close()
	if _, ok := p.FindRole(ggui.RoleTextField, "Message #general"); !ok {
		t.Fatal("a field is not found by its bound placeholder")
	}
	reactive.Set(hint, "Message #random")
	if _, ok := p.FindRole(ggui.RoleTextField, "Message #random"); !ok {
		t.Fatal("the field's placeholder did not follow its binding")
	}
}

// Lines says how tall a multiline field is at least: one line is about as
// tall as a single-line field and each line more adds a line, where
// Multiline alone, and a TextArea, keep a textarea's least height.
func TestTextFieldLinesSetsItsLeastHeight(t *testing.T) {
	t.Parallel()
	env := theme.Default().Apply(ggui.Env{})
	height := func(f *ui.TextFieldWidget) float64 {
		return f.Layout(ggui.Loose(ggui.Sz(300, ggui.Unbounded)), env).H
	}
	field := func() *ui.TextFieldWidget { return ui.TextField(ggui.State("")) }
	single, area := height(field()), height(ui.TextArea(ggui.State("")))
	if got := height(field().Multiline()); got != area || area != 64 {
		t.Fatalf("a Multiline field is %v tall and a TextArea %v, want both a textarea's 64", got, area)
	}
	one, two, three := height(field().Lines(1)), height(field().Lines(2)), height(field().Lines(3))
	if one < single || one > single+1 {
		t.Fatalf("Lines(1) is %v tall, want about a single-line field's %v", one, single)
	}
	if step := two - one; step < 12 || three-two < step-.01 || three-two > step+.01 || two >= area {
		t.Fatalf("Lines(1), (2) and (3) are %v, %v and %v tall, want a line more each and two lines under a textarea's %v", one, two, three, area)
	}
	// Multiline neither undoes Lines nor is undone by it, in either order.
	if got := height(field().Multiline().Lines(1)); got != one {
		t.Fatalf("Multiline().Lines(1) is %v tall, want %v", got, one)
	}
	if got := height(field().Lines(1).Multiline()); got != one {
		t.Fatalf("Lines(1).Multiline() is %v tall, want %v", got, one)
	}
	// One line grows by the line as its text does.
	if got := height(ui.TextField(ggui.State("a\nb\nc")).Lines(1)); got != three {
		t.Fatalf("Lines(1) holding three lines is %v tall, want %v", got, three)
	}
}

func TestTextFieldMinWidthStyleAndBaselineShapeTheBox(t *testing.T) {
	t.Parallel()
	plain := ui.TextField(ggui.State("x")).Name("Plain")
	wide := ui.TextField(ggui.State("x")).Name("Wide").MinWidth(260)
	big := ui.TextField(ggui.State("x")).Name("Big").Style(ggui.TextStyle{Size: 40})
	p := ggui.NewProbe(widget.Column(widget.Row(plain), widget.Row(wide), widget.Row(big)), ggui.Sz(600, 400))
	defer p.Close()
	a, _ := p.FindRole(ggui.RoleTextField, "Plain")
	b, _ := p.FindRole(ggui.RoleTextField, "Wide")
	c, _ := p.FindRole(ggui.RoleTextField, "Big")
	// Left to choose its width, a field asks for its MinWidth.
	env := theme.Default().Apply(ggui.Env{})
	free := ggui.Loose(ggui.Sz(ggui.Unbounded, 100))
	if got, plainW := wide.Layout(free, env).W, plain.Layout(free, env).W; got < 260 || got <= plainW {
		t.Fatalf("MinWidth(260) field asks for %v (plain %v)", got, plainW)
	}
	if b.Rect.Size.W != 600 {
		t.Fatalf("MinWidth field is %v wide in a bounded 600 row, want it to fill", b.Rect.Size.W)
	}
	if c.Rect.Size.H <= a.Rect.Size.H {
		t.Fatalf("a 40px text style left the field %v tall (plain %v)", c.Rect.Size.H, a.Rect.Size.H)
	}
	base, ok := big.Baseline()
	if !ok || base <= 0 || base >= c.Rect.Size.H {
		t.Fatalf("baseline %v (%v) is not inside the %v tall field", base, ok, c.Rect.Size.H)
	}
	if small, _ := plain.Baseline(); small >= base {
		t.Fatalf("the larger style's baseline %v is not below the plain one's %v", base, small)
	}
}

func TestTextFieldPasswordHidesValueFromSemantics(t *testing.T) {
	t.Parallel()
	p := ggui.NewProbe(ui.TextField(ggui.State("hunter2")).Name("Password").Password(), ggui.Sz(300, 60))
	defer p.Close()
	node, _ := p.Semantics().Find(ggui.RoleTextField, "Password")
	if strings.Contains(node.Value, "hunter2") {
		t.Fatalf("the password field exposes its secret as %q", node.Value)
	}
}

// Under a Probe, which has no platform IME, typed text reaches a focused
// text field at its caret, as it would on a platform without one.
func TestProbeTextTypesIntoAFocusedTextField(t *testing.T) {
	t.Parallel()
	v := ggui.State("")
	p := ggui.NewProbe(ui.TextField(v), ggui.Sz(200, 40))
	defer p.Close()
	size := p.Frame()
	p.Text("ab")
	if got := reactive.Peek(v); got != "" {
		t.Fatalf("an unfocused field took %q", got)
	}
	p.Click(ggui.Pt(size.W/2, size.H/2))
	p.Text("ab")
	p.Type(ggui.Mods{}, ggui.KeyArrowLeft)
	p.Text("c")
	if got := reactive.Peek(v); got != "acb" {
		t.Fatalf("value %q, want acb: the c at the caret", got)
	}
}

// TextField wraps the editor and forwards its fluent setters one by one.
// This keeps the two from drifting: every chainable method on the editor
// must have a namesake on the field with the same parameters.
func TestTextFieldForwardsEditorSetters(t *testing.T) {
	t.Parallel()
	editor := reflect.TypeFor[*widget.TextInputWidget]()
	field := reflect.TypeFor[*ui.TextFieldWidget]()
	for m := range editor.Methods() {
		if m.Type.NumOut() != 1 || m.Type.Out(0) != editor {
			continue // not a fluent setter
		}
		fm, ok := field.MethodByName(m.Name)
		if !ok {
			t.Errorf("widget.TextInputWidget.%s has no TextFieldWidget counterpart", m.Name)
			continue
		}
		if fm.Type.NumIn() != m.Type.NumIn() || fm.Type.Out(0) != field {
			t.Errorf("TextFieldWidget.%s: got %v, want the editor's parameters and *TextFieldWidget", m.Name, fm.Type)
			continue
		}
		for j := 1; j < m.Type.NumIn(); j++ {
			if fm.Type.In(j) != m.Type.In(j) {
				t.Errorf("TextFieldWidget.%s parameter %d: got %v, want %v", m.Name, j, fm.Type.In(j), m.Type.In(j))
			}
		}
	}
}

// The field's Key reaches the editor, whose regions carry the identity.
func TestTextFieldKeyReachesEditor(t *testing.T) {
	t.Parallel()
	f := ui.TextField(ggui.State("")).Key("k")
	if f.Input().HitID() != "k" {
		t.Fatalf("editor id = %v", f.Input().HitID())
	}
}

func TestTextFieldCaretRect(t *testing.T) {
	t.Parallel()
	v := ggui.State("abc")
	f := ui.TextField(v)
	p := ggui.NewProbe(f, ggui.Sz(200, 60))
	defer p.Close()
	p.Click(ggui.Pt(20, 20))
	p.Frame()
	r, ok := f.CaretRect()
	if !ok || r.Empty() {
		t.Fatalf("TextField.CaretRect() = (%+v, %v), want visible non-empty rect", r, ok)
	}
	if inR, inOK := f.Input().CaretRect(); !inOK || inR != r {
		t.Fatalf("TextField.CaretRect() = %+v, Input().CaretRect() = (%+v, %v)", r, inR, inOK)
	}
}

func TestTextFieldMultilineScrollsWithWheel(t *testing.T) {
	t.Parallel()
	lines := ""
	for range 30 {
		lines += "multiline field line\n"
	}
	f := ui.TextField(ggui.State(lines)).Multiline()
	p := ggui.NewProbe(widget.Box(f).Width(200).Height(90), ggui.Sz(240, 120))
	defer p.Close()
	p.Frame()

	// Caret starts at bottom (visible); scrolling far up hides it from view.
	if _, ok := f.CaretRect(); !ok {
		t.Fatal("initial CaretRect() not visible")
	}
	p.Scroll(ggui.Pt(50, 45), ggui.Pt(0, 100))
	p.Frame()
	if _, ok := f.CaretRect(); ok {
		t.Fatal("CaretRect() still visible after wheeling multiline TextField to top")
	}
}

func TestTextFieldAdoptFirstFrameSelection(t *testing.T) {
	t.Parallel()
	value := ggui.State("한글")
	rebuild := ggui.State(false)
	var input *widget.TextInputWidget
	p := ggui.ProbeBuilder(func() ggui.Widget {
		return ggui.Reactive(func() ggui.Widget {
			reactive.Get(rebuild)
			field := ui.TextField(value).Key("field")
			input = field.Input()
			return field
		})
	}, ggui.Sz(200, 40))
	defer p.Close()
	p.Frame()
	input.Select(0, len("한"))
	reactive.Set(rebuild, true)
	node, ok := p.Semantics().Find(ggui.RoleTextField, "")
	if !ok || node.SelStart != 0 || node.SelEnd != len("한") {
		t.Fatalf("first frame selection [%d,%d], editor %+v", node.SelStart, node.SelEnd, input.EditingState())
	}
}
