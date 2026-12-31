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
	// stretch holds no line break of any kind.
	Start, End int
	// Text is what the editor shows for the stretch, in Color over
	// Background when they are set, as a chip is. It does not break across
	// lines at its spaces.
	Text string
	// Color and Background may be ones the environment resolves, as a
	// theme's. Atoms of the same bytes and Text share theirs, the last given.
	Color, Background color.Color
	// Widget is drawn for the stretch instead of Text, in room Width wide
	// and a line tall, in the middle of it. It only shows: it takes no
	// pointer and no keys. The editor keeps the first widget it is given
	// for the same bytes for as long as it lives, so a picture is loaded
	// once.
	Widget ggui.Widget
	// Width is the room of Widget in logical pixels: zero is a line's
	// height. The room is made of spaces, so it is the nearest number of
	// those, at least one, and no wider than 4096 pixels.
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
		a := &atomSet{t: t, inner: t.value, atomTable: &atomTable{index: map[atomKey]int{}}}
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
// nothing, draw nothing, and stay with the character before them.
//
// Text from outside, the value's or what is typed or pasted, may hold such
// characters too. A stretch of them is made an atom of its own (literal),
// which shows nothing and stands for those bytes, so that whatever the editor
// holds reads back as what it was made of. A flag, spelled with tag letters
// before its end, is left as it is and is never read as ours.
const (
	atomDigit  = '\U000E0030'
	atomEnd    = "\U000E007F"
	atomPrefix = "\xf3\xa0" // what every tag character starts with in UTF-8
	atomSpace  = "\u00a0"   // what the room of a Widget is made of

	atomBreaks = "\n\r\v\f\u0085\u2028\u2029" // what no atom holds

	// The most room a Widget has, in logical pixels and in spaces.
	maxAtomWidth  = 4096
	maxAtomSpaces = 4096
)

// atomTags returns the first stretch of tags in s at or after i that is not
// a flag's, or ok false. A stretch runs up to an end and with it, or to the
// last of the tags; a flag's has a letter in it, and its end.
func atomTags(s string, i int) (start, end int, ok bool) {
	for {
		j := strings.Index(s[i:], atomPrefix)
		if j < 0 {
			return 0, 0, false
		}
		start = i + j
		end = start
		letters, ended := false, false
		for end < len(s) && !ended {
			r, size := utf8.DecodeRuneInString(s[end:])
			if r < '\U000E0020' || r > '\U000E007F' {
				break
			}
			ended = r == '\U000E007F'
			letters = letters || !ended && (r < atomDigit || r > atomDigit+9)
			end += size
		}
		switch {
		case end == start: // another character that starts as a tag does
			_, size := utf8.DecodeRuneInString(s[start:])
			i = start + size
		case letters && ended:
			i = end
		default:
			return start, end, true
		}
	}
}

// atomEntry is one atom the editor has shown: what the value holds for it
// and what the editor holds.
type atomEntry struct {
	source     string // the bytes of the value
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
	index   map[atomKey]int
}

// atomKey is what an entry is found by. width and space are those of a
// Widget's room, and zero for an atom of text.
type atomKey struct {
	source, text string
	width, space float64
	widget       bool
}

// add returns the number of the entry of key, making it with body when there
// is none.
func (a *atomTable) add(key atomKey, body string, w ggui.Widget) int {
	if i, ok := a.index[key]; ok {
		return i
	}
	// The entry outlives the text its strings are cut from.
	key.source, key.text = strings.Clone(key.source), strings.Clone(key.text)
	i := len(a.entries)
	a.index[key] = i
	var tags strings.Builder
	for _, d := range strconv.Itoa(i) {
		tags.WriteRune(atomDigit + d - '0')
	}
	a.entries = append(a.entries, atomEntry{
		source: key.source, width: key.width, widget: w, body: body, shown: body + tags.String() + atomEnd,
	})
	return i
}

// literal returns s, text from outside the editor, with the tags in it that
// spell no flag made atoms that stand for them.
func (a *atomTable) literal(s string) string {
	start, end, ok := atomTags(s, 0)
	if !ok {
		return s
	}
	var b strings.Builder
	at := 0
	for ok {
		b.WriteString(s[at:start])
		b.WriteString(a.entries[a.add(atomKey{source: s[start:end]}, "", nil)].shown)
		at = end
		start, end, ok = atomTags(s, at)
	}
	b.WriteString(s[at:])
	return b.String()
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
	space := a.spaceWidth()
	if value == a.value && space == a.space && (a.shown != "" || value == "") {
		return a.shown
	}
	a.value, a.space = value, space
	atoms := a.fn(value)
	if len(atoms) == 0 {
		a.shown = a.literal(value)
		return a.shown
	}
	var b strings.Builder
	at := 0
	for _, atom := range atoms {
		if atom.Start < at || atom.End <= atom.Start || atom.End > len(value) ||
			!utf8.RuneStart(value[atom.Start]) || atom.End < len(value) && !utf8.RuneStart(value[atom.End]) ||
			strings.ContainsAny(value[atom.Start:atom.End], atomBreaks) {
			continue
		}
		i, ok := a.intern(value[atom.Start:atom.End], atom, space)
		if !ok {
			continue
		}
		b.WriteString(a.literal(value[at:atom.Start]))
		b.WriteString(a.entries[i].shown)
		at = atom.End
	}
	b.WriteString(a.literal(value[at:]))
	a.shown = b.String()
	return a.shown
}

// intern returns the entry of atom, whose bytes of the value are source,
// making it when there is none. ok is false for an atom that shows nothing.
func (a *atomSet) intern(source string, atom TextAtom, space float64) (i int, ok bool) {
	if atom.Widget != nil {
		width := atom.Width
		if !(width > 0) || math.IsInf(width, 0) {
			width = a.t.height()
		}
		width = min(width, maxAtomWidth)
		n := 1.0
		if space > 0 {
			n = min(max(math.Round(width/space), 1), maxAtomSpaces)
		}
		i = a.add(atomKey{source, "", width, space, true}, strings.Repeat(atomSpace, int(n)), atom.Widget)
	} else {
		body := atomBody(atom.Text)
		if body == "" {
			return 0, false
		}
		i = a.add(atomKey{source: source, text: atom.Text}, body, nil)
	}
	e := &a.entries[i]
	e.color, e.background = atom.Color, atom.Background
	return i, true
}

var atomSpaces = strings.NewReplacer(" ", atomSpace, "\n", atomSpace, "\r", atomSpace, "\v", atomSpace,
	"\f", atomSpace, "\u0085", atomSpace, "\u2028", atomSpace, "\u2029", atomSpace)

// atomBody is text as the body of an atom: on one line of the editor, and
// with no tags that would read as part of an atom's number. A flag's stay.
func atomBody(text string) string {
	text = atomSpaces.Replace(text)
	var b strings.Builder
	at := 0
	for start, end, ok := atomTags(text, 0); ok; start, end, ok = atomTags(text, at) {
		b.WriteString(text[at:start])
		at = end
	}
	b.WriteString(text[at:])
	return b.String()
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
	for mid, end, ok := atomTags(s, 0); ok; mid, end, ok = atomTags(s, end) {
		digits, ended := strings.CutSuffix(s[mid:end], atomEnd)
		i, ours := a.number(digits)
		if !ended || !ours {
			continue
		}
		body := a.entries[i].body
		if start := mid - len(body); start >= done && s[start:mid] == body {
			out = append(out, atomSpan{start: start, mid: mid, end: end, entry: i})
			done = end
		}
	}
	return out
}

// number reads tag digits as the number of an entry, spelled as add spells
// it.
func (a *atomSet) number(tags string) (int, bool) {
	const digit = len("\U000E0030")
	if len(tags) == 0 || len(tags) > 9*digit {
		return 0, false
	}
	n := 0
	for i, r := range tags {
		if i == digit && n == 0 {
			return 0, false // a leading zero
		}
		if r < atomDigit || r > atomDigit+9 {
			return 0, false
		}
		n = n*10 + int(r-atomDigit)
	}
	return n, n < len(a.entries)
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

// in returns s, text from outside the editor, as the editor is to hold it.
func (t *TextInputWidget) in(s string) string {
	if t.atoms == nil {
		return s
	}
	return t.atoms.literal(s)
}

// inShown is in for a whole text given as the editor shows it, by a screen
// reader: the atoms the editor holds now stay what they are in it.
func (t *TextInputWidget) inShown(s string) string {
	if t.atoms == nil {
		return s
	}
	a := t.atoms
	held := map[int]bool{}
	for _, sp := range a.spans(t.ed.Text) {
		held[sp.entry] = true
	}
	var b strings.Builder
	at := 0
	for _, sp := range slices.Clone(a.spans(s)) {
		if held[sp.entry] {
			b.WriteString(a.literal(s[at:sp.start]))
			b.WriteString(s[sp.start:sp.end])
			at = sp.end
		}
	}
	b.WriteString(a.literal(s[at:]))
	return b.String()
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
	if t.atoms == nil || len(before)+len(after) > len(window) ||
		!strings.HasPrefix(window, before) || !strings.HasSuffix(window, after) {
		return before, after
	}
	lo, hi := start+len(before), end-len(after)
	a, b := lo, hi
	if lo == hi {
		// What is put inside an atom goes beside it.
		if sp, ok := atomWithin(t.atoms.spans(t.ed.Text), lo); ok {
			a = xutil.Pick(lo-sp.start < sp.mid-lo, sp.start, sp.end)
			a = min(max(a, start), end)
		}
		return t.ed.Text[start:a], t.ed.Text[a:end]
	}
	for _, sp := range t.atoms.spans(t.ed.Text) {
		if sp.start < hi && sp.end > lo {
			a, b = min(a, sp.start), max(b, sp.end)
		}
	}
	return t.ed.Text[start:max(a, start)], t.ed.Text[min(b, end):end]
}

// atomColors is colors, of the text shown, with the colours of its atoms
// that have one, which go before those of colors.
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
	atoms := len(out)
	if atoms == 0 {
		return colors
	}
	// colorPieces leaves out a stretch that overlaps the one before, so each
	// of colors is cut where an atom has its own.
	for _, c := range colors {
		at := c.Start
		k, _ := slices.BinarySearchFunc(out[:atoms], at, func(x TextColor, at int) int { return x.End - at - 1 })
		for ; k < atoms && out[k].Start < c.End; k++ {
			if out[k].Start > at {
				out = append(out, TextColor{Start: at, End: out[k].Start, Color: c.Color})
			}
			at = out[k].End
		}
		if at < c.End {
			out = append(out, TextColor{Start: at, End: c.End, Color: c.Color})
		}
	}
	if len(out) > atoms {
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
			if t.Focused() {
				t.rebaseIME()
			}
		}
	}
	env = env.With(ggui.InputDisabledKey, true)
	room := max(t.spacing(), t.height())
	for _, sp := range a.spans(t.ed.Text) {
		if e := &a.entries[sp.entry]; e.widget != nil {
			e.size = ggui.MeasureWidget(e.widget, ggui.Loose(ggui.Sz(max(e.width, 1), room)), env)
		}
	}
}

// inView returns the atoms on the lines of v in view.
func (a *atomSet) inView(v *inputView) []atomSpan {
	spans := a.spans(v.shown)
	if len(spans) == 0 || v.first >= v.last {
		return nil
	}
	from, to := v.wrapped.Span(v.first).Start, v.wrapped.Span(v.last-1).End
	lo, _ := slices.BinarySearchFunc(spans, from, func(sp atomSpan, at int) int { return sp.end - at })
	hi, _ := slices.BinarySearchFunc(spans, to, func(sp atomSpan, at int) int { return sp.start - at })
	return spans[lo:max(lo, hi)]
}

// paintAtomBackgrounds fills, behind the text, the backgrounds of the atoms
// on the lines of v in view.
func (t *TextInputWidget) paintAtomBackgrounds(v *inputView) {
	if t.atoms == nil {
		return
	}
	a := t.atoms
	for _, sp := range a.inView(v) {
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
	dst = dst.Inert()
	for _, sp := range a.inView(v) {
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
// text t takes from p names them by their numbers. An editor with no atoms
// has that text as the value does: see dropAtoms.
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

// dropAtoms makes the text t has taken from p, an editor with atoms, that of
// an editor with none. The history of p names atoms by numbers that mean
// nothing to t, so it ends here.
func (t *TextInputWidget) dropAtoms(p *TextInputWidget) {
	if t.atoms != nil || p.atoms == nil {
		return
	}
	a, shown := p.atoms, t.ed.Text
	text := a.source(shown)
	if text != shown {
		// The input method was told of the text as it was shown.
		t.cancelForBinding(text)
	}
	t.ed = textedit.Editor{Text: text, Anchor: a.toSource(shown, t.ed.Anchor), Caret: a.toSource(shown, t.ed.Caret), Now: t.ed.Now}
	if text != shown {
		t.imeStart, t.imeEnd = 0, len(text)
		if t.Focused() {
			t.rebaseIME()
		}
	}
}
