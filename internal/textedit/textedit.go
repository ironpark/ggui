// Package textedit is the editing model behind widget.TextInput: a string,
// a selection, undo history, and caret movement by grapheme cluster and by
// word, and the clicks that select (Clicks). It knows nothing of layout,
// painting or input events: a click's offset, time and place come from
// its caller.
package textedit

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
	"unsafe"

	"github.com/ironpark/ggui/internal/grapheme"
	"github.com/ironpark/ggui/internal/xutil"
)

// Editor is the model behind widget.TextInput: a string and a selection. The
// caret sits at Caret; Anchor is where the selection started, so Anchor ==
// Caret means no selection. Offsets are bytes on rune boundaries.
type Editor struct {
	Text   string
	Anchor int
	Caret  int

	// Now is the clock that decides whether typed insertions undo as one;
	// nil is time.Now.
	Now func() time.Time

	// Undo history. pending is the state before the latest step, whole.
	// Every older state is kept as the difference from the state after it,
	// and every undone one as the difference from the state before it, so
	// a long text costs one copy rather than one a step. Insertions typed
	// in quick succession share one step.
	pending    *snapshot
	undo, redo []delta
	lastEdit   time.Time
	lastInsert bool

	// Dirty span between pending.text and Text, tracked across Replace and
	// deleteRange so push() and Undo() compute deltas in O(edited span) rather
	// than scanning the full document. dirtyText is compared by identity with
	// Text; if Text was mutated externally, push() falls back to diff().
	dirtyValid bool
	dirtyPref  int // -1 means no edits since pending was captured
	dirtySuff  int
	dirtyText  string

	// rev names the text the editor holds: it changes whenever Text does,
	// so two texts with one rev are the same string. cur is the Text rev
	// was given to; Text is compared with it, not trusted, since Text is a
	// field anyone may assign. It is Text itself unless Text was assigned
	// since, so it keeps nothing alive beside it but for that moment.
	rev uint64
	cur string

	// replaced is what the last Replace did: the cut bytes at at of the
	// text at rev from became ins bytes, making the text at rev to.
	// Whoever lays the text out learns from it where the text changed
	// without comparing the texts. It names the texts by rev rather than
	// holding them: the one before would be a whole document kept alive
	// for nothing, and an address kept without it could be reused by
	// another string of the same length.
	replaced struct {
		from, to     uint64
		at, cut, ins int
	}
}

// snapshot is the editor's state at one point of the history.
type snapshot struct {
	text          string
	anchor, caret int
}

// delta turns one text into a snapshot: it replaces the cut bytes at at
// with text and sets the selection.
type delta struct {
	at, cut       int
	text          string
	anchor, caret int
}

// diff returns the delta from the text from to the state to, holding only
// the bytes that differ.
func diff(from string, to snapshot) delta {
	p := CommonPrefix(from, to.text)
	s := CommonSuffix(from[p:], to.text[p:])
	return delta{at: p, cut: len(from) - p - s, text: strings.Clone(to.text[p : len(to.text)-s]), anchor: to.anchor, caret: to.caret}
}

// CommonPrefix returns how many bytes a and b start with alike. A text
// an edit made is most of the text before it, so the bytes are compared a
// block at a time, as the runtime compares strings, before byte by byte.
func CommonPrefix(a, b string) int {
	n := min(len(a), len(b))
	p := 0
	for p+64 <= n && a[p:p+64] == b[p:p+64] {
		p += 64
	}
	for p < n && a[p] == b[p] {
		p++
	}
	return p
}

// CommonSuffix returns how many bytes a and b end with alike.
func CommonSuffix(a, b string) int {
	n := min(len(a), len(b))
	s := 0
	for s+64 <= n && a[len(a)-s-64:len(a)-s] == b[len(b)-s-64:len(b)-s] {
		s += 64
	}
	for s < n && a[len(a)-1-s] == b[len(b)-1-s] {
		s++
	}
	return s
}

func (d delta) apply(from string) snapshot {
	return snapshot{from[:d.at] + d.text + from[d.at+d.cut:], d.anchor, d.caret}
}

func (e *Editor) state() snapshot { return snapshot{e.Text, e.Anchor, e.Caret} }

// diffWithSpan returns the delta from from to to knowing that from[:p] == to.text[:p]
// and from[len(from)-sf:] == to.text[len(to.text)-sf:].
func diffWithSpan(from string, to snapshot, p, sf int) delta {
	if p < 0 {
		return delta{anchor: to.anchor, caret: to.caret}
	}
	fromMid := from[p : len(from)-sf]
	toMid := to.text[p : len(to.text)-sf]
	dp := CommonPrefix(fromMid, toMid)
	ds := CommonSuffix(fromMid[dp:], toMid[dp:])
	p += dp
	sf += ds
	return delta{
		at:     p,
		cut:    len(from) - p - sf,
		text:   strings.Clone(to.text[p : len(to.text)-sf]),
		anchor: to.anchor,
		caret:  to.caret,
	}
}

func (e *Editor) markDirty(oldText string, lo, hi int) {
	if !e.dirtyValid || !same(oldText, e.dirtyText) {
		e.dirtyValid = false
		e.dirtyText = ""
		return
	}
	suff := len(oldText) - hi
	if e.dirtyPref < 0 {
		e.dirtyPref = lo
		e.dirtySuff = suff
	} else {
		e.dirtyPref = min(e.dirtyPref, lo)
		e.dirtySuff = min(e.dirtySuff, suff)
	}
	e.dirtyText = e.Text
}

// push makes the current state the latest one undo returns to, keeping the
// one before it as a delta.
func (e *Editor) push() {
	if e.pending != nil {
		var d delta
		if e.dirtyValid && same(e.Text, e.dirtyText) {
			d = diffWithSpan(e.Text, *e.pending, e.dirtyPref, e.dirtySuff)
		} else {
			d = diff(e.Text, *e.pending)
		}
		e.undo = append(e.undo, d)
		if len(e.undo) >= maxUndo {
			copy(e.undo, e.undo[1:])
			e.undo[len(e.undo)-1] = delta{}
			e.undo = e.undo[:len(e.undo)-1]
		}
	}
	s := e.state()
	e.pending = &s
	e.dirtyValid = true
	e.dirtyPref = -1
	e.dirtySuff = 0
	e.dirtyText = e.Text
}

func (e *Editor) now() time.Time {
	if e.Now == nil {
		return time.Now()
	}
	return e.Now()
}

// maxUndo bounds the history.
const maxUndo = 200

// undoCoalesce is how close two typed insertions must be to undo as one.
const undoCoalesce = 700 * time.Millisecond

// record takes a snapshot before an edit that replaces the selection with
// s. A plain insertion right after another joins the previous step, so a
// word typed undoes at once, while deletions and pastes stand alone.
func (e *Editor) record(s string) {
	now := e.now()
	insert := s != "" && !e.HasSelection() && utf8.RuneCountInString(s) == 1
	if insert && e.lastInsert && now.Sub(e.lastEdit) < undoCoalesce && e.pending != nil {
		e.lastEdit = now
		return
	}
	e.push()
	clear(e.redo)
	e.redo = e.redo[:0]
	e.lastEdit, e.lastInsert = now, insert
}

// Undo restores the state before the last edit and reports whether there
// was one.
func (e *Editor) Undo() bool {
	if e.pending == nil {
		return false
	}
	to := *e.pending
	var redoDelta delta
	if e.dirtyValid && same(e.Text, e.dirtyText) {
		redoDelta = diffWithSpan(to.text, e.state(), e.dirtyPref, e.dirtySuff)
	} else {
		redoDelta = diff(to.text, e.state())
	}
	e.redo = append(e.redo, redoDelta)
	e.pending = nil
	if n := len(e.undo); n > 0 {
		d := e.undo[n-1]
		s := d.apply(to.text)
		e.pending = &s
		e.undo[n-1] = delta{}
		e.undo = e.undo[:n-1]
		e.restore(to)
		// to.text was transformed into s.text by d (cut d.cut at d.at, inserted d.text):
		// so to.text and s.text share prefix d.at and suffix len(to.text)-(d.at+d.cut).
		e.dirtyValid = true
		e.dirtyPref = d.at
		e.dirtySuff = len(to.text) - (d.at + d.cut)
		e.dirtyText = e.Text
		return true
	}
	e.restore(to)
	return true
}

// Redo reapplies the last undone edit and reports whether there was one.
func (e *Editor) Redo() bool {
	n := len(e.redo)
	if n == 0 {
		return false
	}
	d := e.redo[n-1]
	oldLen := len(e.Text)
	to := d.apply(e.Text)
	e.redo[n-1] = delta{}
	e.redo = e.redo[:n-1]
	e.push()
	e.restore(to)
	e.dirtyValid = true
	e.dirtyPref = d.at
	e.dirtySuff = oldLen - (d.at + d.cut)
	e.dirtyText = e.Text
	return true
}

func (e *Editor) restore(s snapshot) {
	e.Text, e.Anchor, e.Caret = s.text, s.anchor, s.caret
	e.lastInsert = false
	e.dirtyValid = false
	e.dirtyText = ""
}

// SetText replaces the text from outside the editor. What was undone can
// no longer be redone onto it; undo still returns to the states before.
func (e *Editor) SetText(s string) {
	if s != e.Text {
		clear(e.redo)
		e.redo = e.redo[:0]
		e.lastInsert = false
	}
	e.Text = s
	e.dirtyValid = false
	e.dirtyText = ""
	e.Anchor, e.Caret = e.Snap(e.Anchor), e.Snap(e.Caret)
}

// Snap clamps i into the text and back to the start of the rune it is in,
// or of the "\r\n" it is in: the two are one line break, which no caret
// stands inside and no edit splits.
func (e *Editor) Snap(i int) int {
	i = min(max(i, 0), len(e.Text))
	for i > 0 && i < len(e.Text) && !utf8.RuneStart(e.Text[i]) {
		i--
	}
	if i > 0 && i < len(e.Text) && e.Text[i] == '\n' && e.Text[i-1] == '\r' {
		i--
	}
	return i
}

// pastBreak returns i, or the end of the "\r\n" an edit just made i the
// middle of: a "\r" typed before a "\n", or the text between the two
// deleted. The two are one line break now, which no caret stands inside;
// the caret was after the "\r", on the line after it, and stays there.
func (e *Editor) pastBreak(i int) int {
	if i > 0 && i < len(e.Text) && e.Text[i-1] == '\r' && e.Text[i] == '\n' {
		return i + 1
	}
	return i
}

// Selection returns the selected byte range, lo <= hi.
func (e *Editor) Selection() (lo, hi int) {
	return min(e.Anchor, e.Caret), max(e.Anchor, e.Caret)
}

func (e *Editor) HasSelection() bool { return e.Anchor != e.Caret }

func (e *Editor) Selected() string {
	lo, hi := e.Selection()
	return e.Text[lo:hi]
}

// Replace puts s in place of the selection and leaves the caret after it.
func (e *Editor) Replace(s string) {
	e.record(s)
	oldText := e.Text
	lo, hi := e.Selection()
	from := e.sync()
	// The edit makes a new string: Text is shared, as it is, with the undo
	// history, the state it is bound to and the layout made of it, none of
	// which may see it change.
	e.Text = e.Text[:lo] + s + e.Text[hi:]
	e.markDirty(oldText, lo, hi)
	e.Caret = e.pastBreak(lo + len(s))
	e.Anchor = e.Caret
	e.replaced.from, e.replaced.to = from, e.sync()
	e.replaced.at, e.replaced.cut, e.replaced.ins = lo, hi-lo, len(s)
}

// sync returns the rev of Text, giving it a new one if Text is not the
// string the last rev was given to.
func (e *Editor) sync() uint64 {
	if e.rev == 0 || !same(e.Text, e.cur) {
		e.rev++
		e.cur = e.Text
	}
	return e.rev
}

// Rev returns a name for s if it is the text the editor holds, and 0 if
// not. Another string, even an equal one, has none. The name stays s's for
// as long as the editor lives: a later Changed knows it again.
func (e *Editor) Rev(s string) uint64 {
	if !same(s, e.Text) {
		return 0
	}
	return e.sync()
}

// Changed reports where after differs from the text Rev named from, when
// the editor's last Replace made the one from the other and after is that
// very string, still the editor's text: the cut bytes at at of the text
// before became ins bytes. ok is false for any other two texts, which the
// caller compares itself.
func (e *Editor) Changed(from uint64, after string) (at, cut, ins int, ok bool) {
	r := &e.replaced
	if from == 0 || from != r.from || !same(after, e.Text) || e.sync() != r.to {
		return 0, 0, 0, false
	}
	return r.at, r.cut, r.ins, true
}

// same reports whether a and b are the same string, not merely equal: one
// kept alive by the editor cannot share its memory with another.
func same(a, b string) bool {
	return len(a) == len(b) && unsafe.StringData(a) == unsafe.StringData(b)
}

// MoveTo puts the caret at pos, extending the selection or collapsing it.
func (e *Editor) MoveTo(pos int, extend bool) {
	e.Caret = e.Snap(pos)
	if !extend {
		e.Anchor = e.Caret
	}
}

// MoveBy moves the caret one rune or one word left (dir < 0) or right.
// Without extend, a selection collapses to its edge in that direction first,
// as every text field does.
func (e *Editor) MoveBy(dir int, word, extend bool) {
	if !extend && e.HasSelection() && !word {
		lo, hi := e.Selection()
		e.MoveTo(xutil.Pick(dir < 0, lo, hi), false)
		return
	}
	pos := e.Caret
	switch {
	case dir < 0 && word:
		pos = prevWord(e.Text, pos)
	case dir < 0:
		pos = grapheme.Prev(e.Text, pos)
	case word:
		pos = nextWord(e.Text, pos)
	default:
		pos = grapheme.Next(e.Text, pos)
	}
	e.MoveTo(pos, extend)
}

// deleteRange removes [lo, hi) while recording the pre-edit anchor and caret
// for undo, so undoing a non-selection delete restores the caret without
// selecting the restored text, while undoing a selection delete restores the
// original selection. Reports whether any text was removed.
func (e *Editor) deleteRange(lo, hi int) bool {
	if lo == hi {
		return false
	}
	e.record("")
	oldText := e.Text
	from := e.sync()
	e.Text = e.Text[:lo] + e.Text[hi:]
	e.markDirty(oldText, lo, hi)
	e.Caret = e.pastBreak(lo)
	e.Anchor = e.Caret
	e.replaced.from, e.replaced.to = from, e.sync()
	e.replaced.at, e.replaced.cut, e.replaced.ins = lo, hi-lo, 0
	return true
}

// Backspace deletes the selection, or the grapheme or word before the caret,
// and reports whether the text changed.
func (e *Editor) Backspace(word bool) bool {
	if e.HasSelection() {
		lo, hi := e.Selection()
		return e.deleteRange(lo, hi)
	}
	if e.Caret <= 0 {
		return false
	}
	lo := xutil.Pick(word, prevWord(e.Text, e.Caret), grapheme.Prev(e.Text, e.Caret))
	return e.deleteRange(lo, e.Caret)
}

// DeleteForward deletes the selection, or the grapheme or word after the caret,
// and reports whether the text changed.
func (e *Editor) DeleteForward(word bool) bool {
	if e.HasSelection() {
		lo, hi := e.Selection()
		return e.deleteRange(lo, hi)
	}
	if e.Caret >= len(e.Text) {
		return false
	}
	hi := xutil.Pick(word, nextWord(e.Text, e.Caret), grapheme.Next(e.Text, e.Caret))
	return e.deleteRange(e.Caret, hi)
}

// DeleteTo deletes the selection, or the text between the caret and pos:
// what deleting to the start or the end of a line does. pos is snapped to a
// rune boundary (callers should pass grapheme or line boundaries). Reports
// whether the text changed.
func (e *Editor) DeleteTo(pos int) bool {
	if e.HasSelection() {
		lo, hi := e.Selection()
		return e.deleteRange(lo, hi)
	}
	pos = e.Snap(pos)
	return e.deleteRange(min(pos, e.Caret), max(pos, e.Caret))
}

// SelectLine selects the line around i, from the hard line break before
// it to the one after, which stays unselected: what a triple-click selects.
func (e *Editor) SelectLine(i int) {
	i = e.Snap(i)
	at, n := grapheme.LineBreakBefore(e.Text, i)
	end, _ := grapheme.NextLineBreak(e.Text, i)
	e.Anchor, e.Caret = at+n, end
}

func (e *Editor) SelectAll() { e.Anchor, e.Caret = 0, len(e.Text) }

// SelectWord selects the word around pos, or the run of spaces it is in.
func (e *Editor) SelectWord(pos int) {
	pos = e.Snap(pos)
	if len(e.Text) == 0 {
		return
	}
	// The cluster holding pos, or at the end the last one; its first rune
	// gives the class.
	pos = grapheme.Prev(e.Text, NextRune(e.Text, pos))
	r, _ := utf8.DecodeRuneInString(e.Text[pos:])
	class := runeClass(r)
	e.Anchor, e.Caret = runStart(e.Text, pos, class), runEnd(e.Text, pos, class)
}

func prevRune(s string, i int) int {
	if i <= 0 {
		return 0
	}
	_, n := utf8.DecodeLastRuneInString(s[:i])
	return i - n
}

// NextRune returns the byte offset after the rune starting at i.
func NextRune(s string, i int) int {
	if i >= len(s) {
		return len(s)
	}
	_, n := utf8.DecodeRuneInString(s[i:])
	return i + n
}

// spaceClass is the runeClass of spaces.
const spaceClass = 0

// asciiWordClass maps ASCII bytes to their runeClass (0=space, 1=word, 2=other)
// for fast-path word movement without UTF-8 decoding or unicode range lookups.
var asciiWordClass = func() [utf8.RuneSelf]uint8 {
	var t [utf8.RuneSelf]uint8
	for b := range utf8.RuneSelf {
		r := rune(b)
		switch {
		case unicode.IsSpace(r):
			t[b] = spaceClass
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_':
			t[b] = 1
		default:
			t[b] = 2
		}
	}
	return t
}()

// isStandaloneCJKLetter reports whether r is a precomposed Hangul syllable,
// CJK Unified Ideograph, Hiragana letter, or Katakana letter that is always
// class 1 (letter) and never joins with an immediately following ASCII byte or
// another standalone CJK letter in UAX #29.
func isStandaloneCJKLetter(r rune) bool {
	return (r >= 0xAC00 && r <= 0xD7A3) ||
		(r >= 0x4E00 && r <= 0x9FFF) ||
		(r >= 0x3041 && r <= 0x3096) ||
		(r >= 0x30A1 && r <= 0x30FA)
}

// isNonASCIISpace reports whether r (>= utf8.RuneSelf) satisfies unicode.IsSpace.
func isNonASCIISpace(r rune) bool {
	switch {
	case r == 0x0085 || r == 0x00A0 || r == 0x1680 || r == 0x3000:
		return true
	case r >= 0x2000 && r <= 0x200A:
		return true
	case r == 0x2028 || r == 0x2029 || r == 0x202F || r == 0x205F:
		return true
	}
	return false
}

// isNonASCIISpaceLead reports whether lead byte b (>= 0x80) can start a UTF-8
// encoding of a Unicode whitespace rune.
func isNonASCIISpaceLead(b byte) bool {
	return b == 0xC2 || b == 0xE1 || b == 0xE2 || b == 0xE3
}

// isStandalonePunct reports whether r is in General Punctuation U+2010..U+2027
// (hyphens, dashes such as '—', quotes, bullets), which is always class 2 and
// never joins with a following ASCII byte in UAX #29.
func isStandalonePunct(r rune) bool {
	return r >= 0x2010 && r <= 0x2027
}

// runeClass groups runes for word movement: spaces, word characters and
// punctuation each form their own runs. A rune that extends a cluster, a
// combining mark or a joiner, has no class of its own: it goes with the
// rune it is attached to; see runStart and runEnd.
func runeClass(r rune) int {
	if uint32(r) < utf8.RuneSelf {
		return int(asciiWordClass[r])
	}
	if isStandaloneCJKLetter(r) {
		return 1
	}
	if isStandalonePunct(r) || (r >= 0x1F300 && r <= 0x1FAFF) {
		return 2
	}
	if isNonASCIISpace(r) {
		return spaceClass
	}
	if unicode.IsLetter(r) || unicode.IsDigit(r) {
		return 1
	}
	return 2
}

// prevWord returns the start of the word before i: spaces are skipped, then
// the run of same-class runes before them.
func prevWord(s string, i int) int {
	i = runStart(s, i, spaceClass)
	if i == 0 {
		return 0
	}
	if b := s[i-1]; b < utf8.RuneSelf && (i < 2 || s[i-2] < utf8.RuneSelf) {
		if b == '\n' && i >= 2 && s[i-2] == '\r' {
			return runStart(s, i-2, spaceClass)
		}
		return runStart(s, i-1, int(asciiWordClass[b]))
	}
	start := grapheme.Prev(s, i)
	r, _ := utf8.DecodeRuneInString(s[start:])
	return runStart(s, start, runeClass(r))
}

// runStart returns the start of the run of class that ends at i, cluster
// by cluster, each taking the class of its first rune.
func runStart(s string, i, class int) int {
	for i > 0 {
		if b := s[i-1]; b < utf8.RuneSelf && (i < 2 || s[i-2] < utf8.RuneSelf) {
			if b == '\n' && i >= 2 && s[i-2] == '\r' {
				if spaceClass != class {
					return i
				}
				i -= 2
				continue
			}
			if int(asciiWordClass[b]) != class {
				return i
			}
			i--
			continue
		}
		start := grapheme.Prev(s, i)
		if class == spaceClass {
			b := s[start]
			if b < utf8.RuneSelf {
				if asciiWordClass[b] != spaceClass {
					return i
				}
			} else if !isNonASCIISpaceLead(b) {
				return i
			} else {
				r, _ := utf8.DecodeRuneInString(s[start:])
				if !isNonASCIISpace(r) {
					return i
				}
			}
			i = start
			continue
		}
		if r, _ := utf8.DecodeRuneInString(s[start:]); runeClass(r) != class {
			return i
		}
		i = start
	}
	return i
}

// runEnd returns the end of the run of class that starts at i, cluster by
// cluster, each taking the class of its first rune.
func runEnd(s string, i, class int) int {
	n := len(s)
	if class == spaceClass {
		for i < n {
			b := s[i]
			if b < utf8.RuneSelf {
				if asciiWordClass[b] != spaceClass {
					return i
				}
				if b == '\r' {
					if i+1 < n && s[i+1] == '\n' {
						i += 2
					} else {
						i++
					}
					continue
				}
				if b == '\n' || i+1 == n || s[i+1] < utf8.RuneSelf {
					i++
					continue
				}
				i = grapheme.Next(s, i)
				continue
			}
			if !isNonASCIISpaceLead(b) {
				return i
			}
			r, sz := utf8.DecodeRuneInString(s[i:])
			if !isNonASCIISpace(r) {
				return i
			}
			if i+sz == n || s[i+sz] < utf8.RuneSelf {
				i += sz
				continue
			}
			i = grapheme.Next(s, i)
		}
		return i
	}
	for i < n {
		if b := s[i]; b < utf8.RuneSelf {
			if int(asciiWordClass[b]) != class {
				return i
			}
			if b == '\r' {
				if i+1 < n && s[i+1] == '\n' {
					i += 2
				} else {
					i++
				}
				continue
			}
			if b == '\n' || i+1 == n || s[i+1] < utf8.RuneSelf {
				i++
				continue
			}
			i = grapheme.Next(s, i)
			continue
		}
		r, sz := utf8.DecodeRuneInString(s[i:])
		if isStandaloneCJKLetter(r) {
			if class != 1 {
				return i
			}
			for {
				next := i + sz
				if next == n || s[next] < utf8.RuneSelf {
					i = next
					break
				}
				r2, sz2 := utf8.DecodeRuneInString(s[next:])
				if isStandaloneCJKLetter(r2) {
					i, sz = next, sz2
					continue
				}
				if isStandalonePunct(r2) || isNonASCIISpace(r2) {
					return next
				}
				i = grapheme.Next(s, i)
				break
			}
			continue
		}
		if isStandalonePunct(r) {
			if class != 2 {
				return i
			}
			if next := i + sz; next == n || s[next] < utf8.RuneSelf {
				i = next
				continue
			}
			i = grapheme.Next(s, i)
			continue
		}
		if runeClass(r) != class {
			return i
		}
		i = grapheme.Next(s, i)
	}
	return i
}

// nextWord returns the end of the word after i: the run of same-class runes
// at i, then the spaces after it.
func nextWord(s string, i int) int {
	n := len(s)
	if i >= n {
		return n
	}
	var class int
	if b := s[i]; b < utf8.RuneSelf {
		class = int(asciiWordClass[b])
		if b == '\r' {
			if i+1 < n && s[i+1] == '\n' {
				i += 2
			} else {
				i++
			}
		} else if b == '\n' || i+1 == n || s[i+1] < utf8.RuneSelf {
			i++
		} else {
			i = grapheme.Next(s, i)
		}
	} else {
		r, sz := utf8.DecodeRuneInString(s[i:])
		if isStandaloneCJKLetter(r) {
			class = 1
			next := i + sz
			if next == n || s[next] < utf8.RuneSelf {
				i = next
			} else if r2, _ := utf8.DecodeRuneInString(s[next:]); isStandaloneCJKLetter(r2) {
				i = next
			} else {
				i = grapheme.Next(s, i)
			}
		} else if isStandalonePunct(r) {
			class = 2
			if next := i + sz; next == n || s[next] < utf8.RuneSelf {
				i = next
			} else {
				i = grapheme.Next(s, i)
			}
		} else {
			class = runeClass(r)
			i = grapheme.Next(s, i)
		}
	}
	end := runEnd(s, i, class)
	if class == spaceClass {
		return end
	}
	return runEnd(s, end, spaceClass)
}
