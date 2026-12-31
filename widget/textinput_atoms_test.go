package widget

import (
	"image/color"
	"math"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
)

var (
	testMention = regexp.MustCompile(`<@(\w+)>`)
	testEmoji   = regexp.MustCompile(`<:(\w+):>`)
)

// testAtoms makes "<@name>" an atom shown as "@name", and "<:name:>" one
// shown as a widget 20 wide.
func testAtoms(s string) []TextAtom {
	var out []TextAtom
	for _, m := range testMention.FindAllStringSubmatchIndex(s, -1) {
		out = append(out, TextAtom{Start: m[0], End: m[1], Text: "@" + s[m[2]:m[3]], Color: color.NRGBA{0, 0, 255, 255}, Background: color.NRGBA{0, 0, 255, 40}})
	}
	for _, m := range testEmoji.FindAllStringSubmatchIndex(s, -1) {
		out = append(out, TextAtom{Start: m[0], End: m[1], Widget: Box(EmptyBox()).Size(20, 16).Fill(color.NRGBA{255, 0, 0, 255}), Width: 20})
	}
	// In order: the two kinds are found apart.
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j].Start < out[j-1].Start; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// atomInput is focusedInput with testAtoms, the caret at the end.
func atomInput(t *testing.T, value *ggui.StateValue[string]) (*TextInputWidget, *ggui.Probe) {
	t.Helper()
	useFakeIME(t)
	w := TextInput(value).Atoms(testAtoms)
	p := ggui.NewProbe(w, ggui.Sz(300, 20))
	t.Cleanup(p.Close)
	p.Click(ggui.Pt(295, 10))
	if !w.Focused() {
		t.Fatal("click did not focus the input")
	}
	return w, p
}

// visible is s without the characters that show nothing.
func visible(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r < 0xE0000 || r > 0xE007F {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func TestTextInputAtomsShowAndKeepTheValue(t *testing.T) {
	t.Parallel()
	value := ggui.State("hi <@june> and <:tea:>!")
	w, p := atomInput(t, value)
	if got := visible(w.ed.Text); !strings.HasPrefix(got, "hi @june and \u00a0") || !strings.HasSuffix(got, "\u00a0!") {
		t.Fatalf("shown as %q", got)
	}
	if got := w.atoms.source(w.ed.Text); got != "hi <@june> and <:tea:>!" {
		t.Fatalf("read back as %q", got)
	}
	// The atoms take no more room than what they show.
	if a, b := w.advance(w.ed.Text), w.advance(visible(w.ed.Text)); !closeTo(a, b) {
		t.Fatalf("the text is %v wide, what it shows %v", a, b)
	}
	// Typing after them leaves the value's own bytes for them.
	f := w.ime.(*fakeIME)
	f.commit = "?"
	p.Move(ggui.Pt(5, 5))
	if got := reactive.Peek(value); got != "hi <@june> and <:tea:>!?" {
		t.Fatalf("value = %q after typing", got)
	}
	var changed, submitted string
	w.OnChange(func(s string) { changed = s }).OnSubmit(func(s string) { submitted = s })
	f.commit = "x"
	p.Move(ggui.Pt(5, 5))
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	if want := "hi <@june> and <:tea:>!?x"; changed != want || submitted != want {
		t.Fatalf("OnChange got %q, OnSubmit %q", changed, submitted)
	}
}

func TestTextInputAtomsEditAsOne(t *testing.T) {
	t.Parallel()
	value := ggui.State("a<@june>b")
	w, p := atomInput(t, value)
	spans := w.atoms.spans(w.ed.Text)
	if len(spans) != 1 {
		t.Fatalf("%d atoms in %q", len(spans), w.ed.Text)
	}
	atom := spans[0]
	// Left from the end: over "b", then over the atom at once.
	p.Type(ggui.Mods{}, ggui.KeyArrowLeft)
	if w.ed.Caret != atom.end {
		t.Fatalf("caret at %d, want the atom's end %d", w.ed.Caret, atom.end)
	}
	p.Type(ggui.Mods{}, ggui.KeyArrowLeft)
	if w.ed.Caret != atom.start {
		t.Fatalf("caret at %d, want the atom's start %d", w.ed.Caret, atom.start)
	}
	p.Type(ggui.Mods{}, ggui.KeyArrowRight)
	if w.ed.Caret != atom.end {
		t.Fatalf("caret at %d after Right, want the atom's end %d", w.ed.Caret, atom.end)
	}
	// Shift+Left selects all of it, and a copy gives the value's bytes.
	p.Type(ggui.Mods{Shift: true}, ggui.KeyArrowLeft)
	if lo, hi := w.ed.Selection(); lo != atom.start || hi != atom.end {
		t.Fatalf("selected %d to %d, want %d to %d", lo, hi, atom.start, atom.end)
	}
	p.Type(cmd, ggui.KeyC)
	if got := p.Clipboard().Read(); got != "<@june>" {
		t.Fatalf("copied %q", got)
	}
	// Backspace after it takes it whole; undo brings it back.
	p.Type(ggui.Mods{}, ggui.KeyArrowRight)
	p.Type(ggui.Mods{}, ggui.KeyBackspace)
	if got := reactive.Peek(value); got != "ab" {
		t.Fatalf("value = %q after Backspace", got)
	}
	p.Type(cmd, ggui.KeyZ)
	if got := reactive.Peek(value); got != "a<@june>b" {
		t.Fatalf("value = %q after undo", got)
	}
	// Delete before it takes it whole as well.
	p.Type(ggui.Mods{}, ggui.KeyHome)
	p.Type(ggui.Mods{}, ggui.KeyArrowRight)
	p.Type(ggui.Mods{}, ggui.KeyDelete)
	if got := reactive.Peek(value); got != "ab" {
		t.Fatalf("value = %q after Delete", got)
	}
}

func TestTextInputAtomsClickAndSelect(t *testing.T) {
	t.Parallel()
	value := ggui.State("a<@juniper>b")
	w, p := atomInput(t, value)
	atom := w.atoms.spans(w.ed.Text)[0]
	x0, x1 := w.advance(w.ed.Text[:atom.start]), w.advance(w.ed.Text[:atom.end])
	// A click in an atom leaves the caret at its nearer end.
	p.Click(ggui.Pt(x0+(x1-x0)*0.3, 10))
	if w.ed.Caret != atom.start || w.ed.HasSelection() {
		t.Fatalf("caret at %d after a click in its first half, want %d", w.ed.Caret, atom.start)
	}
	p.Advance(time.Second) // not a double click
	p.Click(ggui.Pt(x0+(x1-x0)*0.7, 10))
	if w.ed.Caret != atom.end || w.ed.HasSelection() {
		t.Fatalf("caret at %d after a click in its second half, want %d", w.ed.Caret, atom.end)
	}
	// A double click on it selects all of it, with the word it is in.
	p.Click(ggui.Pt(x0+(x1-x0)*0.7, 10))
	if lo, hi := w.ed.Selection(); lo > atom.start || hi < atom.end {
		t.Fatalf("a double click selected %d to %d, the atom is %d to %d", lo, hi, atom.start, atom.end)
	}
	// Select takes offsets of the value.
	w.Select(1, len("a<@juniper>"))
	if lo, hi := w.ed.Selection(); lo != atom.start || hi != atom.end {
		t.Fatalf("Select chose %d to %d, want %d to %d", lo, hi, atom.start, atom.end)
	}
	w.Select(4, 4)
	if w.ed.Caret != atom.start {
		t.Fatalf("Select inside the atom put the caret at %d", w.ed.Caret)
	}
}

func TestTextInputAtomsFollowTheValue(t *testing.T) {
	t.Parallel()
	value := ggui.State("see ")
	w, p := atomInput(t, value)
	// A write that adds an atom, as a picker makes: the caret stays after
	// it.
	reactive.Set(value, "see <@june>")
	p.Frame()
	if n := len(w.atoms.spans(w.ed.Text)); n != 1 || w.ed.Caret != len(w.ed.Text) {
		t.Fatalf("%d atoms, caret %d of %d", n, w.ed.Caret, len(w.ed.Text))
	}
	// A paste of the value's bytes makes an atom, with the caret after it
	// and before what was there.
	p.Type(ggui.Mods{}, ggui.KeyHome)
	p.Clipboard().Write("<:tea:> ")
	p.Type(cmd, ggui.KeyV)
	if got := reactive.Peek(value); got != "<:tea:> see <@june>" {
		t.Fatalf("value = %q after the paste", got)
	}
	spans := w.atoms.spans(w.ed.Text)
	if len(spans) != 2 || w.ed.Caret != spans[0].end+1 {
		t.Fatalf("%d atoms, caret %d, the first ends at %d", len(spans), w.ed.Caret, spans[0].end)
	}
	// The picture has its room on the line.
	e := w.atoms.entries[spans[0].entry]
	if e.widget == nil || e.size.W != 20 {
		t.Fatalf("the picture: %+v", e)
	}
	if room := w.advance(e.body); room < 15 || room > 25 {
		t.Fatalf("room of %v for a picture 20 wide", room)
	}
}

func TestTextInputAtomsSurviveRebuild(t *testing.T) {
	t.Parallel()
	useFakeIME(t)
	value := ggui.State("x<@june>y")
	tick := ggui.State(0)
	var cur *TextInputWidget
	p := ggui.NewProbe(ggui.View(tick, func(int) ggui.Widget {
		cur = TextInput(value).Atoms(testAtoms)
		return cur
	}), ggui.Sz(300, 20))
	t.Cleanup(p.Close)
	p.Click(ggui.Pt(295, 10))
	p.Type(ggui.Mods{}, ggui.KeyArrowLeft)
	first := cur
	p.Set(tick, 1)
	p.Frame()
	if cur == first || !cur.Focused() {
		t.Fatal("the editor was not rebuilt with the focus")
	}
	if got := cur.atoms.source(cur.ed.Text); got != "x<@june>y" {
		t.Fatalf("read back as %q after the rebuild", got)
	}
	p.Type(ggui.Mods{}, ggui.KeyBackspace)
	if got := reactive.Peek(value); got != "xy" {
		t.Fatalf("value = %q after Backspace in the rebuilt editor", got)
	}
}

func TestTextInputAtomsMultiline(t *testing.T) {
	t.Parallel()
	useFakeIME(t)
	value := ggui.State("one <@june> two\nthree <:tea:> four")
	w := TextInput(value).Multiline().Atoms(testAtoms)
	p := ggui.NewProbe(w, ggui.Sz(300, 80))
	t.Cleanup(p.Close)
	p.Click(ggui.Pt(295, 70))
	spans := w.atoms.spans(w.ed.Text)
	if len(spans) != 2 {
		t.Fatalf("%d atoms", len(spans))
	}
	// Up from the end lands on the first line, never inside its atom.
	p.Type(ggui.Mods{}, ggui.KeyArrowUp)
	if _, in := atomWithin(spans, w.ed.Caret); in {
		t.Fatalf("caret at %d, inside an atom", w.ed.Caret)
	}
	p.Type(cmd, ggui.KeyA)
	p.Type(cmd, ggui.KeyX)
	if got := p.Clipboard().Read(); got != "one <@june> two\nthree <:tea:> four" {
		t.Fatalf("cut %q", got)
	}
	if reactive.Peek(value) != "" || w.ed.Text != "" {
		t.Fatalf("value %q, text %q after the cut", reactive.Peek(value), w.ed.Text)
	}
}

func TestTextInputAtomsFollowTheFace(t *testing.T) {
	t.Parallel()
	useFakeIME(t)
	value := ggui.State("<:tea:>")
	size := ggui.State(12.0)
	var cur *TextInputWidget
	p := ggui.NewProbe(ggui.View(size, func(size float64) ggui.Widget {
		cur = TextInput(value).Atoms(testAtoms).Style(ggui.TextStyle{Size: size})
		return cur
	}), ggui.Sz(300, 40))
	t.Cleanup(p.Close)
	p.Frame()
	room := func() float64 {
		spans := cur.atoms.spans(cur.ed.Text)
		if len(spans) != 1 {
			t.Fatalf("%d atoms in %q", len(spans), cur.ed.Text)
		}
		return cur.advance(cur.ed.Text[spans[0].start:spans[0].mid])
	}
	if got := room(); got < 16 || got > 24 {
		t.Fatalf("room of %v at 12 for a picture 20 wide", got)
	}
	// In a larger face a space is wider: fewer of them make the room.
	p.Set(size, 30)
	p.Frame()
	if got := room(); got < 12 || got > 28 {
		t.Fatalf("room of %v at 30 for a picture 20 wide", got)
	}
	if got := reactive.Peek(value); got != "<:tea:>" {
		t.Fatalf("value = %q", got)
	}
}

// A flag spelled with tag characters, as England's is, stays whole in an
// atom's text beside the tags the editor adds.
func TestTextInputAtomTextKeepsItsOwnTags(t *testing.T) {
	t.Parallel()
	const flag = "\U0001F3F4\U000E0067\U000E0062\U000E0065\U000E006E\U000E0067\U000E007F"
	for _, text := range []string{flag, "a\U000E0031"} {
		w := TextInput(ggui.State("a<x>b")).Atoms(func(s string) []TextAtom {
			return []TextAtom{{Start: 1, End: 4, Text: text}}
		})
		if !utf8.ValidString(w.ed.Text) {
			t.Fatalf("%+q is shown as %+q, which is not UTF-8", text, w.ed.Text)
		}
		if got := w.atoms.source(w.ed.Text); got != "a<x>b" {
			t.Fatalf("%+q read back as %+q", text, got)
		}
		if text == flag && !strings.Contains(w.ed.Text, flag) {
			t.Fatalf("the flag is shown as %+q", w.ed.Text)
		}
	}
}

// An input method that deletes or rewrites part of an atom takes all of it:
// the value is not left with half of what the editor shows.
func TestTextInputAtomsUnderAnInputMethod(t *testing.T) {
	t.Parallel()
	setup := func() (*ggui.StateValue[string], *TextInputWidget, atomSpan) {
		value := ggui.State("a<@june>b")
		w := TextInput(value).Atoms(testAtoms)
		w.imeSession()
		return value, w, w.atoms.spans(w.ed.Text)[0]
	}
	// The character before the caret, which shows nothing.
	value, w, atom := setup()
	_, n := utf8.DecodeLastRuneInString(w.ed.Text[:atom.end])
	w.imeReplace(w.ed.Text[:atom.end-n], "", w.ed.Text[atom.end:])
	if got := reactive.Peek(value); got != "ab" || w.ed.Caret != 1 {
		t.Fatalf("value = %+q, caret %d after a delete", got, w.ed.Caret)
	}
	// The word it shows, without the "@".
	value, w, atom = setup()
	w.imeReplace(w.ed.Text[:atom.start+1], "July", w.ed.Text[atom.mid:])
	if got := reactive.Peek(value); got != "aJulyb" || w.ed.Caret != 5 {
		t.Fatalf("value = %+q, caret %d after a correction", got, w.ed.Caret)
	}
	// The same, composed in place first.
	value, w, atom = setup()
	w.imeReplaceComposition(w.ed.Text[:atom.start+1], "J", w.ed.Text[atom.mid:], 1)
	if lo, hi := w.ed.Selection(); lo != atom.start || hi != atom.end {
		t.Fatalf("the composition replaces %d to %d, the atom is %d to %d", lo, hi, atom.start, atom.end)
	}
	w.imeCommit("J")
	if got := reactive.Peek(value); got != "aJb" {
		t.Fatalf("value = %+q after the composition", got)
	}
}

// Filter is given the text as the value has it, so that it neither counts
// nor removes the characters the editor keeps an atom with.
func TestTextInputAtomsFilter(t *testing.T) {
	t.Parallel()
	value := ggui.State("<@june>")
	w := TextInput(value).Atoms(testAtoms).Filter(func(s string) string { return s[:min(len(s), 8)] })
	w.imeCommit("ab")
	if got := reactive.Peek(value); got != "<@june>a" || w.ed.Caret != len(w.ed.Text) {
		t.Fatalf("value = %+q, caret %d of %d, want 8 bytes of it", got, w.ed.Caret, len(w.ed.Text))
	}
	value = ggui.State("<@june>")
	w = TextInput(value).Atoms(testAtoms).Filter(func(s string) string {
		return strings.Map(func(r rune) rune {
			if r > unicode.MaxASCII {
				return -1
			}
			return r
		}, s)
	})
	w.Select(0, 0)
	w.imeCommit("x\u00e9y")
	if got := reactive.Peek(value); got != "xy<@june>" || w.ed.Caret != 2 {
		t.Fatalf("value = %+q, caret %d", got, w.ed.Caret)
	}
}

// A delete Filter refuses leaves the caret where it was, the atom it would
// have taken not selected.
func TestTextInputAtomsRefusedDelete(t *testing.T) {
	t.Parallel()
	value := ggui.State("a<@june>b")
	w, p := atomInput(t, value)
	w.Filter(func(string) string { return "a<@june>b" })
	p.Type(ggui.Mods{}, ggui.KeyArrowLeft)
	caret := w.ed.Caret
	p.Type(ggui.Mods{}, ggui.KeyBackspace)
	if reactive.Peek(value) != "a<@june>b" || w.ed.HasSelection() || w.ed.Caret != caret {
		t.Fatalf("value %q, selected %q, caret %d, was %d", reactive.Peek(value), w.ed.Selected(), w.ed.Caret, caret)
	}
}

// Two editors that take over from one another share the atoms: one that
// comes with a later write is the same in both.
func TestTextInputAtomsSurviveSwappedEditors(t *testing.T) {
	t.Parallel()
	useFakeIME(t)
	value := ggui.State("x<@june>y")
	which := ggui.State(0)
	var editors [2]*TextInputWidget
	p := ggui.NewProbe(ggui.View(ggui.State(0), func(int) ggui.Widget {
		for i := range editors {
			editors[i] = TextInput(value).Atoms(testAtoms).Key("editor")
		}
		return ggui.View(which, func(i int) ggui.Widget { return editors[i] })
	}), ggui.Sz(300, 20))
	t.Cleanup(p.Close)
	p.Click(ggui.Pt(295, 10))
	p.Set(which, 1)
	p.Frame()
	p.Set(value, "x<@june>y<@bob>")
	p.Frame()
	p.Set(which, 0)
	p.Frame()
	for i, w := range editors {
		if got := w.atoms.source(w.ed.Text); got != "x<@june>y<@bob>" {
			t.Errorf("editor %d reads back %q", i, got)
		}
	}
}

// A commit that makes an atom does not cancel the input method committing it.
func TestTextInputAtomFromACommit(t *testing.T) {
	t.Parallel()
	value := ggui.State("<@june")
	w, p := atomInput(t, value)
	f := w.ime.(*fakeIME)
	f.compose = ">"
	p.Move(ggui.Pt(5, 5))
	if w.composition != ">" {
		t.Fatalf("composing %q", w.composition)
	}
	cancelled := f.cancelled
	w.ime.Confirm()
	if f.cancelled != cancelled {
		t.Error("the commit cancelled its own input method")
	}
	if got := reactive.Peek(value); got != "<@june>" || len(w.atoms.spans(w.ed.Text)) != 1 || w.ed.Caret != len(w.ed.Text) {
		t.Errorf("value %q shown as %+q, caret %d", got, w.ed.Text, w.ed.Caret)
	}
}

// numberTags is the tags an atom numbered digits would end in.
func numberTags(digits string) string {
	var b strings.Builder
	for _, d := range digits {
		b.WriteRune(atomDigit + d - '0')
	}
	return b.String() + atomEnd
}

// Text from outside that is spelled as the editor spells an atom is not one:
// it is kept byte for byte, in the value and when it is put in.
func TestTextInputAtomsAreNotForged(t *testing.T) {
	t.Parallel()
	forged := "@june" + numberTags("0")
	for _, v := range []string{
		"<@june> " + forged,
		forged + "<@june>",
		"<@june>" + numberTags("0") + numberTags("1"),
		"<@june>" + string(atomDigit) + "<@june>",
		"<@june>" + atomEnd + atomEnd,
		"\U0001F3F4\U000E006A\U000E0070" + numberTags("13") + "<@june>" + numberTags("00"),
		"<@june>\U000E0067" + string(atomDigit), // a flag with no end
		forged,
	} {
		value := ggui.State(v)
		w, p := atomInput(t, value)
		if got := w.atoms.source(w.ed.Text); got != v {
			t.Errorf("%q reads back as %q", v, got)
		}
		w.ime.(*fakeIME).commit = forged
		p.Move(ggui.Pt(5, 5))
		if got := reactive.Peek(value); got != v+forged {
			t.Errorf("%q with %q put in is %q", v, forged, got)
		}
	}
	value := ggui.State("<@june>")
	w, _ := atomInput(t, value)
	// A screen reader gives the text as shown back: its atoms are kept.
	w.Act(ggui.SemanticsAction{Kind: ggui.ActionSetValue, Text: w.ed.Text + "!" + numberTags("7")})
	if got, want := reactive.Peek(value), "<@june>!"+numberTags("7"); got != want {
		t.Errorf("value = %q, want %q", got, want)
	}
}

// A flag at the end of an atom's text is spelled with tags as well.
func TestTextInputAtomEndsInAFlag(t *testing.T) {
	t.Parallel()
	flag := "\U0001F3F4\U000E0067\U000E0062\U000E0065\U000E006E\U000E0067\U000E007F"
	value := ggui.State("a<x>b")
	useFakeIME(t)
	w := TextInput(value).Atoms(func(string) []TextAtom { return []TextAtom{{Start: 1, End: 4, Text: flag}} })
	if spans := w.atoms.spans(w.ed.Text); len(spans) != 1 || w.atoms.source(w.ed.Text) != "a<x>b" {
		t.Fatalf("%d atoms in %q", len(spans), w.ed.Text)
	}
}

// A long run of tags takes time in its length, not in its square.
func TestTextInputAtomsLongTagRun(t *testing.T) {
	t.Parallel()
	v := "<@june>" + strings.Repeat(string(atomDigit), 1<<18)
	useFakeIME(t)
	w := TextInput(ggui.State(v)).Atoms(testAtoms)
	raw := strings.Repeat(string(atomDigit), 1<<18)
	start := time.Now()
	w.atoms.parse(nil, raw)
	if d := time.Since(start); d > 5*time.Second {
		t.Fatalf("reading %d tags took %v", 1<<18, d)
	}
	if w.atoms.source(w.ed.Text) != v {
		t.Fatal("the value did not read back")
	}
}

func TestTextInputAtomsAreBounded(t *testing.T) {
	t.Parallel()
	useFakeIME(t)
	for _, width := range []float64{1e300, 1e12, math.MaxFloat64, math.NaN(), math.Inf(1), -1} {
		w := TextInput(ggui.State("abc")).Atoms(func(string) []TextAtom {
			return []TextAtom{{Start: 1, End: 2, Widget: EmptyBox(), Width: width}}
		})
		if n := len(w.ed.Text); n > (maxAtomSpaces+10)*len(atomSpace) {
			t.Errorf("a widget %v wide is %d bytes", width, n)
		}
	}
	// What breaks a line is in no atom, and an atom that shows nothing is none.
	for _, br := range []string{"\n", "\r", "\v", "\f", "\u0085", "\u2028", "\u2029"} {
		v := "a" + br + "b"
		w := TextInput(ggui.State(v)).Multiline().Atoms(func(string) []TextAtom {
			return []TextAtom{{Start: 0, End: len(v), Text: "x"}}
		})
		if len(w.atoms.spans(w.ed.Text)) != 0 {
			t.Errorf("an atom over %q", br)
		}
	}
	w := TextInput(ggui.State("abc")).Atoms(func(string) []TextAtom {
		return []TextAtom{{Start: 0, End: 1, Text: numberTags("12")}}
	})
	if w.ed.Text != "abc" {
		t.Errorf("an atom of tags alone is shown as %q", w.ed.Text)
	}
}

// Entries are told apart by what they are of, whatever bytes that has.
func TestTextInputAtomKeysDoNotRunTogether(t *testing.T) {
	t.Parallel()
	useFakeIME(t)
	v := "a\x00b|a"
	w := TextInput(ggui.State(v)).Atoms(func(string) []TextAtom {
		return []TextAtom{{Start: 0, End: 3, Text: "c"}, {Start: 4, End: 5, Text: "b\x00c"}}
	})
	if got := w.atoms.source(w.ed.Text); got != v {
		t.Fatalf("read back as %q", got)
	}
}

// An editor rebuilt without its atoms has the value's text, and none of the
// history that names atoms by number.
func TestTextInputAtomsDroppedByARebuild(t *testing.T) {
	t.Parallel()
	value := ggui.State("hi <@june>")
	on := ggui.State(true)
	useFakeIME(t)
	var w *TextInputWidget
	p := ggui.NewProbe(ggui.View(on, func(on bool) ggui.Widget {
		w = TextInput(value)
		if on {
			w.Atoms(testAtoms)
		}
		return w
	}), ggui.Sz(300, 20))
	defer p.Close()
	p.Click(ggui.Pt(295, 10))
	w.ime.(*fakeIME).commit = "!"
	p.Move(ggui.Pt(5, 5))
	p.Set(on, false)
	p.Frame()
	if w.atoms != nil || w.ed.Text != "hi <@june>!" || w.ed.Caret != len(w.ed.Text) {
		t.Fatalf("holds %q, the caret at %d", w.ed.Text, w.ed.Caret)
	}
	if w.ed.Undo() {
		t.Fatalf("undo went back to %q", w.ed.Text)
	}
}

func TestTextInputPasswordHasNoAtoms(t *testing.T) {
	t.Parallel()
	useFakeIME(t)
	w := TextInput(ggui.State("a<@june>")).Atoms(testAtoms).Password()
	if w.atoms != nil || w.ed.Text != "a<@june>" {
		t.Fatalf("a password holds %q", w.ed.Text)
	}
}

// What an input method puts inside an atom goes beside it.
func TestTextInputAtomsInsertByAnInputMethod(t *testing.T) {
	t.Parallel()
	value := ggui.State("a<@june>b")
	w, _ := atomInput(t, value)
	sp := w.atoms.spans(w.ed.Text)[0]
	at := sp.start + 2 // after "@j"
	w.imeStart, w.imeEnd = 0, len(w.ed.Text)
	w.imeReplace(w.ed.Text[:at], "x", w.ed.Text[at:])
	if got := reactive.Peek(value); got != "ax<@june>b" {
		t.Fatalf("value = %q", got)
	}
}

// Colors has the text around an atom, and the atom its own colour.
func TestTextInputAtomColorsCutColors(t *testing.T) {
	t.Parallel()
	w, _ := atomInput(t, ggui.State("aa<@june>bb"))
	red := color.NRGBA{255, 0, 0, 255}
	sp := w.atoms.spans(w.ed.Text)[0]
	got := w.atomColors(w.ed.Text, []TextColor{{Start: 1, End: len(w.ed.Text), Color: red}})
	want := []TextColor{{1, sp.start, red}, {sp.start, sp.mid, color.NRGBA{0, 0, 255, 255}}, {sp.mid, len(w.ed.Text), red}}
	if !slices.Equal(got, want) {
		t.Fatalf("colours %v, want %v", got, want)
	}
}

// The widget of an atom takes no pointer, though it would elsewhere.
func TestTextInputAtomWidgetTakesNoPointer(t *testing.T) {
	t.Parallel()
	useFakeIME(t)
	tapped := false
	w := TextInput(ggui.State("x")).Atoms(func(string) []TextAtom {
		return []TextAtom{{Start: 0, End: 1, Width: 40, Widget: Tap(Box(EmptyBox()).Size(40, 16), func(ggui.UI) { tapped = true })}}
	})
	p := ggui.NewProbe(w, ggui.Sz(300, 20))
	defer p.Close()
	p.Click(ggui.Pt(12, 10))
	if tapped || !w.Focused() {
		t.Fatalf("tapped %v, focused %v", tapped, w.Focused())
	}
}
