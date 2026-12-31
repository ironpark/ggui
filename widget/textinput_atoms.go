package widget

import (
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/textedit"
	"github.com/ironpark/ggui/internal/textlayout"
	"github.com/ironpark/ggui/internal/xutil"
)

// TextAtom is a stretch of an editor's text that the editor shows and edits
// as one thing: a mention, a tag, an emoji that is a picture. The value keeps
// the bytes [Start, End) as they are, "<@1234>" say, and the editor shows
// Text or Widget in their place: the caret steps over it at once, a
// selection takes all of it or none, a delete beside it takes it whole, and
// a copy gives the bytes of the value.
type TextAtom struct {
	// Start and End are byte offsets of the value, on rune boundaries. The
	// stretch holds no line break.
	Start, End int
	// Text is what the editor shows for the stretch, in Color over
	// Background when they are set, as a chip is. It does not break across
	// lines at its spaces.
	Text string
	// Color and Background may be ones the environment resolves, as a
	// theme's.
	Color, Background color.Color
	// Widget is drawn for the stretch instead of Text, in room Width wide
	// and a line tall, in the middle of it. It only shows: it takes no
	// pointer and no keys. The editor keeps the first widget it is given
	// for the same bytes for as long as it lives, so a picture is loaded
	// once.
	Widget ggui.Widget
	// Width is the room of Widget in logical pixels: zero is a line's
	// height. The room is made of spaces, so it is the nearest number of
	// those, at least one.
	Width float64
}

// Atoms makes stretches of the text atoms: fn is asked with the value each
// time it changes, and returns its atoms in order, none overlapping. One out
// of order, overlapping the one before, off a rune boundary or over a line
// break is left out.
//
// The value, Filter, OnChange, OnSubmit, OnCommit, OnBlur, Select and the
// clipboard keep the text as the value has it. Colors, EditingState and the
// screen reader have it as the editor shows it, each atom as its Text, or
// as spaces for a Widget, with characters after it that show nothing and
// tell the atoms apart. A Password field has no atoms.
func (t *TextInputWidget) Atoms(fn func(text string) []TextAtom) *TextInputWidget {
	if fn == nil || t.password {
		return t
	}
	if t.atoms == nil {
		a := &atomSet{t: t, inner: t.value, atomTable: &atomTable{index: map[string]int{}}}
		t.atoms = a
		t.value = reactive.Bind(
			func() string { return a.show(reactive.Get(a.inner)) },
			func(v string) { reactive.Set(a.inner, a.source(v)) },
		)
	}
	t.atoms.fn = fn
	if v := reactive.Peek(t.value); v != t.ed.Text {
		t.ed.SetText(v)
		t.ed.MoveTo(len(v), false)
	}
	return t
}

// The characters an atom ends in as the editor holds it: its number in
// tag digits, then the tag that ends a tag sequence. They are as wide as
// nothing, draw nothing, and stay with the character before them. A flag
// is spelled with tag letters, never with digits alone after a space.
const (
	atomDigit  = '\U000E0030'
	atomEnd    = "\U000E007F"
	atomPrefix = "\xf3\xa0" // what every tag character starts with in UTF-8
	atomSpace  = "\u00a0"   // what the room of a Widget is made of
)

// atomEntry is one atom the editor has shown: what the value holds for it
// and what the editor holds.
type atomEntry struct {
	source     string // the bytes of the value
	text       string // TextAtom.Text
	width      float64
	color      color.Color
	background color.Color
	widget     ggui.Widget
	size       ggui.Size // of widget, as Layout last measured it
	body       string    // what shows: text, or spaces for a widget
	shown      string    // body and the tags after it
}

// atomSpan is an atom in a text the editor holds: its body at [start, mid)
// and its tags at [mid, end).
type atomSpan struct {
	start, mid, end int
	entry           int
}

// atomTable is the atoms an editor has shown, by the numbers its text names
// them by. An editor rebuilt over another shares the table with it: both
// may go on showing the value, and a number means the same atom in either.
type atomTable struct {
	entries []atomEntry
	index   map[string]int // by source, text and width
}

// atomSet is the atoms of an editor: the binding it edits through, which
// shows each atom of the value as its entry's shown and reads it back.
type atomSet struct {
	t     *TextInputWidget
	fn    func(string) []TextAtom
	inner ggui.Binding[string]

	*atomTable

	// The value last shown, the space its rooms were made of, and what it
	// was shown as.
	value, shown string
	space        float64
	// The texts last read back, and their atoms.
	parsed [2]struct {
		text  string
		spans []atomSpan
	}
	colors []TextColor
}

// spaceWidth is how wide atomSpace is in the editor's face, in logical
// pixels.
func (a *atomSet) spaceWidth() float64 {
	scale := a.t.measureScale()
	return textlayout.Width(atomSpace, a.t.face(scale)) / scale
}

// show returns value as the editor holds it.
func (a *atomSet) show(value string) string {
	if a.t.password {
		return value
	}
	space := a.spaceWidth()
	if value == a.value && space == a.space && (a.shown != "" || value == "") {
		return a.shown
	}
	a.value, a.space = value, space
	atoms := a.fn(value)
	if len(atoms) == 0 {
		a.shown = value
		return value
	}
	var b strings.Builder
	at := 0
	for _, atom := range atoms {
		if atom.Start < at || atom.End <= atom.Start || atom.End > len(value) ||
			!utf8.RuneStart(value[atom.Start]) || atom.End < len(value) && !utf8.RuneStart(value[atom.End]) ||
			strings.ContainsAny(value[atom.Start:atom.End], "\n\r") || (atom.Text == "" && atom.Widget == nil) {
			continue
		}
		b.WriteString(value[at:atom.Start])
		b.WriteString(a.entries[a.intern(value[atom.Start:atom.End], atom, space)].shown)
		at = atom.End
	}
	b.WriteString(value[at:])
	a.shown = b.String()
	return a.shown
}

// intern returns the entry of atom, whose bytes of the value are source,
// making it when there is none.
func (a *atomSet) intern(source string, atom TextAtom, space float64) int {
	text, width := atom.Text, 0.0
	if atom.Widget != nil {
		text, width = "", atom.Width
		if !(width > 0) || math.IsInf(width, 0) {
			width = a.t.height()
		}
	}
	key := source + "\x00" + text + "\x00" + strconv.FormatFloat(width, 'g', -1, 64) + "\x00" + strconv.FormatFloat(space, 'g', -1, 64)
	i, ok := a.index[key]
	if !ok {
		i = len(a.entries)
		a.index[key] = i
		e := atomEntry{source: source, text: text, width: width, widget: atom.Widget}
		if atom.Widget != nil {
			n := 1
			if space > 0 {
				n = max(int(math.Round(width/space)), 1)
			}
			e.body = strings.Repeat(atomSpace, n)
		} else {
			// The text of an atom stays on one line of the editor.
			e.body = strings.NewReplacer(" ", atomSpace, "\n", atomSpace, "\r", atomSpace).Replace(text)
			// Tag digits it ends in would read as part of its number. Other
			// tags stay: the flag of England is spelled with them.
			e.body = strings.TrimRightFunc(e.body, func(r rune) bool { return r >= atomDigit && r <= atomDigit+9 })
		}
		var tags []rune
		for _, d := range strconv.Itoa(i) {
			tags = append(tags, atomDigit+d-'0')
		}
		e.shown = e.body + string(tags) + atomEnd
		a.entries = append(a.entries, e)
	}
	e := &a.entries[i]
	e.color, e.background = atom.Color, atom.Background
	return i
}

// spans returns the atoms of s, a text as the editor holds it. The result
// is shared: callers must not change it or keep it.
func (a *atomSet) spans(s string) []atomSpan {
	p := &a.parsed
	switch {
	case p[0].text == s:
		return p[0].spans
	case p[1].text == s:
		p[0], p[1] = p[1], p[0]
		return p[0].spans
	}
	p[0], p[1] = p[1], p[0]
	p[0].text, p[0].spans = s, a.parse(p[0].spans[:0], s)
	return p[0].spans
}

// parse appends the atoms of s to out.
func (a *atomSet) parse(out []atomSpan, s string) []atomSpan {
	done := 0 // the end of the atom before
	for i := 0; ; {
		j := strings.Index(s[i:], atomPrefix)
		if j < 0 {
			return out
		}
		mid := i + j
		// The digits, then the end.
		n, k, digits := 0, mid, 0
		for k < len(s) {
			r, size := utf8.DecodeRuneInString(s[k:])
			if r < atomDigit || r > atomDigit+9 || n >= len(a.entries) {
				break
			}
			n, k, digits = n*10+int(r-atomDigit), k+size, digits+1
		}
		if digits == 0 || !strings.HasPrefix(s[k:], atomEnd) || n >= len(a.entries) {
			// Not one of ours: go past this character.
			_, size := utf8.DecodeRuneInString(s[mid:])
			i = mid + size
			continue
		}
		end := k + len(atomEnd)
		body := a.entries[n].body
		if start := mid - len(body); start >= done && s[start:mid] == body {
			out = append(out, atomSpan{start: start, mid: mid, end: end, entry: n})
			done = end
		}
		i = end
	}
}

// source returns s, a text as the editor holds it, as the value has it.
func (a *atomSet) source(s string) string {
	spans := a.spans(s)
	if len(spans) == 0 {
		return s
	}
	var b strings.Builder
	at := 0
	for _, sp := range spans {
		b.WriteString(s[at:sp.start])
		b.WriteString(a.entries[sp.entry].source)
		at = sp.end
	}
	b.WriteString(s[at:])
	return b.String()
}

// toSource maps the offset i of s, a text as the editor holds it, to the
// same place in the value: inside an atom, to its start.
func (a *atomSet) toSource(s string, i int) int {
	shift := 0
	for _, sp := range a.spans(s) {
		if i <= sp.start {
			break
		}
		n := len(a.entries[sp.entry].source)
		if i < sp.end {
			return sp.start + shift
		}
		shift += n - (sp.end - sp.start)
	}
	return i + shift
}

// fromSource maps the offset i of the value s is shown for to the same
// place in s: inside an atom, to its start.
func (a *atomSet) fromSource(s string, i int) int {
	shift := 0 // of the value against s
	for _, sp := range a.spans(s) {
		start := sp.start + shift
		if i <= start {
			break
		}
		n := len(a.entries[sp.entry].source)
		if i < start+n {
			return sp.start
		}
		shift += n - (sp.end - sp.start)
	}
	return min(max(i-shift, 0), len(s))
}

// within returns the atom of spans that i is inside, not at an end of.
func atomWithin(spans []atomSpan, i int) (atomSpan, bool) {
	k, _ := slices.BinarySearchFunc(spans, i, func(sp atomSpan, i int) int {
		if sp.end <= i {
			return -1
		}
		return 1
	})
	if k < len(spans) && spans[k].start < i && i < spans[k].end {
		return spans[k], true
	}
	return atomSpan{}, false
}

// out returns s, the editor's text, as the value has it: what the editor's
// callbacks are given.
func (t *TextInputWidget) out(s string) string {
	if t.atoms == nil {
		return s
	}
	return t.atoms.source(s)
}

// settleAtoms takes the caret and the anchor out of the atoms they stand
// inside. A caret alone goes to the nearer end, or with stepped the way it
// came from before; a selection grows to take the atom in, but for a caret
// that stepped, which goes on over it.
func (t *TextInputWidget) settleAtoms(before int, stepped bool) {
	if t.atoms == nil {
		return
	}
	spans := t.atoms.spans(t.ed.Text)
	if len(spans) == 0 {
		return
	}
	ed := &t.ed
	selecting := ed.HasSelection()
	if sp, ok := atomWithin(spans, ed.Caret); ok {
		switch {
		case stepped && ed.Caret != before:
			ed.Caret = xutil.Pick(ed.Caret > before, sp.end, sp.start)
		case selecting:
			ed.Caret = xutil.Pick(ed.Caret > ed.Anchor, sp.end, sp.start)
		default:
			// By what shows of it: the tags after that are as wide as nothing.
			ed.Caret = xutil.Pick(ed.Caret-sp.start < sp.mid-ed.Caret, sp.start, sp.end)
		}
		if !selecting {
			ed.Anchor = ed.Caret
		}
	}
	if sp, ok := atomWithin(spans, ed.Anchor); ok {
		ed.Anchor = xutil.Pick(ed.Anchor > ed.Caret, sp.end, sp.start)
	}
}

// deleteAtoms selects, ahead of a delete with no selection, what the delete
// takes when that reaches into an atom: all of the atom with it.
func (t *TextInputWidget) deleteAtoms(run func(*textedit.Editor) bool) {
	if t.atoms == nil || t.ed.HasSelection() {
		return
	}
	spans := t.atoms.spans(t.ed.Text)
	if len(spans) == 0 {
		return
	}
	probe := textedit.Editor{Text: t.ed.Text, Anchor: t.ed.Anchor, Caret: t.ed.Caret}
	if !run(&probe) {
		return
	}
	lo := probe.Caret
	hi := lo + len(t.ed.Text) - len(probe.Text)
	a, b := lo, hi
	for _, sp := range spans {
		if sp.start < hi && sp.end > lo {
			a, b = min(a, sp.start), max(b, sp.end)
		}
	}
	if a != lo || b != hi {
		t.ed.Anchor, t.ed.Caret = a, b
	}
}

// wholeAtoms widens what an input method replaces, the text between before
// and after in the editor's text from start to end, to all of each atom it
// reaches into, and returns what is left on either side.
func (t *TextInputWidget) wholeAtoms(start, end int, before, after string) (string, string) {
	window := t.ed.Text[start:end]
	if t.atoms == nil || len(before)+len(after) >= len(window) ||
		!strings.HasPrefix(window, before) || !strings.HasSuffix(window, after) {
		return before, after
	}
	lo, hi := start+len(before), end-len(after)
	a, b := lo, hi
	for _, sp := range t.atoms.spans(t.ed.Text) {
		if sp.start < hi && sp.end > lo {
			a, b = min(a, sp.start), max(b, sp.end)
		}
	}
	return t.ed.Text[start:max(a, start)], t.ed.Text[min(b, end):end]
}

// atomColors is colors, of the text shown, with the colours of its atoms
// that have one.
func (t *TextInputWidget) atomColors(shown string, colors []TextColor) []TextColor {
	if t.atoms == nil {
		return colors
	}
	a := t.atoms
	out := a.colors[:0]
	for _, sp := range a.spans(shown) {
		if c := a.entries[sp.entry].color; c != nil && a.entries[sp.entry].widget == nil {
			out = append(out, TextColor{Start: sp.start, End: sp.mid, Color: c})
		}
	}
	if len(out) == 0 {
		return colors
	}
	// colorPieces leaves out a stretch that overlaps the one before: an
	// atom's colour goes before another that starts where it does.
	if len(colors) > 0 {
		out = append(out, colors...)
		slices.SortStableFunc(out, func(x, y TextColor) int { return x.Start - y.Start })
	}
	a.colors = out
	return out
}

// layoutAtoms measures the widgets of the atoms the editor shows.
func (t *TextInputWidget) layoutAtoms(env ggui.Env) {
	if t.atoms == nil {
		return
	}
	a := t.atoms
	// The room of a widget is made of spaces of the face, which the style
	// Layout resolved may have changed: the value is shown again then.
	if t.composition == "" {
		if v := reactive.Peek(t.value); v != t.ed.Text {
			t.applyBinding(v)
		}
	}
	room := max(t.spacing(), t.height())
	for _, sp := range a.spans(t.ed.Text) {
		if e := &a.entries[sp.entry]; e.widget != nil {
			e.size = ggui.MeasureWidget(e.widget, ggui.Loose(ggui.Sz(max(e.width, 1), room)), env)
		}
	}
}

// paintAtomBackgrounds fills, behind the text, the backgrounds of the atoms
// on the lines of v in view.
func (t *TextInputWidget) paintAtomBackgrounds(v *inputView) {
	if t.atoms == nil {
		return
	}
	a := t.atoms
	for _, sp := range a.spans(v.shown) {
		e := &a.entries[sp.entry]
		if e.background == nil || e.widget != nil {
			continue
		}
		fill := ggui.ResolveColor(e.background, t.env)
		pad := t.textStyle().Size * 0.12
		t.eachLine(v, sp.start, sp.mid, func(i int, x0, x1 float64) {
			v.clip.FillRoundRect(ggui.Rct(ggui.Pt(v.x0+x0-pad, v.top(i)), ggui.Sz(x1-x0+2*pad, v.h)), 3, fill)
		})
	}
}

// paintAtomWidgets paints, over the text, the widgets of the atoms on the
// lines of v in view, each in the middle of its room.
func (t *TextInputWidget) paintAtomWidgets(dst *ggui.Canvas, v *inputView) {
	if t.atoms == nil {
		return
	}
	a := t.atoms
	for _, sp := range a.spans(v.shown) {
		e := &a.entries[sp.entry]
		if e.widget == nil {
			continue
		}
		painted := false
		t.eachLine(v, sp.start, sp.mid, func(i int, x0, x1 float64) {
			if painted {
				return
			}
			painted = true
			at := ggui.Pt(v.x0+(x0+x1-e.size.W)/2, v.top(i)+(v.h-e.size.H)/2)
			dst.Paint(e.widget, ggui.Rct(at, e.size))
		})
	}
}

// adoptAtoms carries the atoms of p, the editor t is rebuilt over, on: the
// text t takes from p names them by their numbers.
func (t *TextInputWidget) adoptAtoms(p *TextInputWidget) {
	if t.atoms == nil || p.atoms == nil {
		return
	}
	a, b := t.atoms, p.atoms
	a.atomTable = b.atomTable
	a.value, a.shown, a.space = "", "", 0
	a.parsed = [2]struct {
		text  string
		spans []atomSpan
	}{}
}
