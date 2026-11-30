// Package textedit is the editing model behind widget.TextInput: a string,
// a selection, undo history, and caret movement by grapheme cluster and by
// word, and the clicks that select (Clicks). It knows nothing of layout,
// painting or input events: a click's offset, time and place come from
// its caller.
package textedit

import (
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
	"unsafe"

	"github.com/ironpark/ggui/internal/third_party/typesetting/segmenter"

	"github.com/ironpark/ggui/internal/gem"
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

// push makes the current state the latest one undo returns to, keeping the
// one before it as a delta.
func (e *Editor) push() {
	if e.pending != nil {
		e.undo = append(e.undo, diff(e.Text, *e.pending))
		if len(e.undo) >= maxUndo {
			copy(e.undo, e.undo[1:])
			e.undo[len(e.undo)-1] = delta{}
			e.undo = e.undo[:len(e.undo)-1]
		}
	}
	s := e.state()
	e.pending = &s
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
	e.redo = append(e.redo, diff(to.text, e.state()))
	e.pending = nil
	if n := len(e.undo); n > 0 {
		s := e.undo[n-1].apply(to.text)
		e.pending = &s
		e.undo[n-1] = delta{}
		e.undo = e.undo[:n-1]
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
	to := e.redo[n-1].apply(e.Text)
	e.redo[n-1] = delta{}
	e.redo = e.redo[:n-1]
	e.push()
	e.restore(to)
	return true
}

func (e *Editor) restore(s snapshot) {
	e.Text, e.Anchor, e.Caret = s.text, s.anchor, s.caret
	e.lastInsert = false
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
	e.Anchor, e.Caret = e.Snap(e.Anchor), e.Snap(e.Caret)
}

// Snap clamps i into the text and back to the start of the rune it is in.
func (e *Editor) Snap(i int) int {
	i = min(max(i, 0), len(e.Text))
	for i > 0 && i < len(e.Text) && !utf8.RuneStart(e.Text[i]) {
		i--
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
	lo, hi := e.Selection()
	from := e.sync()
	// The edit makes a new string: Text is shared, as it is, with the undo
	// history, the state it is bound to and the layout made of it, none of
	// which may see it change.
	e.Text = e.Text[:lo] + s + e.Text[hi:]
	e.Caret = lo + len(s)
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
		e.MoveTo(gem.Pick(dir < 0, lo, hi), false)
		return
	}
	pos := e.Caret
	switch {
	case dir < 0 && word:
		pos = prevWord(e.Text, pos)
	case dir < 0:
		pos = PrevGrapheme(e.Text, pos)
	case word:
		pos = nextWord(e.Text, pos)
	default:
		pos = NextGrapheme(e.Text, pos)
	}
	e.MoveTo(pos, extend)
}

// Backspace deletes the selection, or the grapheme or word before the caret.
func (e *Editor) Backspace(word bool) {
	if !e.HasSelection() {
		if e.Caret <= 0 {
			return
		}
		e.Anchor = gem.Pick(word, prevWord(e.Text, e.Caret), PrevGrapheme(e.Text, e.Caret))
		if e.Anchor == e.Caret {
			return
		}
	}
	e.Replace("")
}

// DeleteForward deletes the selection, or the grapheme or word after the caret.
func (e *Editor) DeleteForward(word bool) {
	if !e.HasSelection() {
		if e.Caret >= len(e.Text) {
			return
		}
		e.Anchor = gem.Pick(word, nextWord(e.Text, e.Caret), NextGrapheme(e.Text, e.Caret))
		if e.Anchor == e.Caret {
			return
		}
	}
	e.Replace("")
}

// Grapheme clusters are the extended grapheme clusters of UAX #29, which
// go-text's segmenter finds: the caret and Backspace step over a base rune
// together with what attaches to it, a Hangul syllable written in jamo, an
// emoji ZWJ sequence or a flag. A cluster never spans a line break but CR LF,
// so each line is segmented apart.

// clusterCache holds the cluster boundaries of the strings last stepped
// through: lines, for NextGrapheme and PrevGrapheme. An entry holds a copy
// of its string, found again by its contents. Holding the caller's string
// would keep alive the whole text it was cut from, an editor's document,
// which each keystroke copies anew; and a line an edit left alone is
// found again in the text the edit made.
var clusterCache struct {
	mu      sync.Mutex
	seg     segmenter.Segmenter
	runes   []rune
	offsets []int
	entries [32]clusterEntry
	next    int

	// last is the line NextGrapheme or PrevGrapheme stepped in last, in
	// the string it was found in, which it keeps alive: one string, the
	// one being stepped through. A caret walking a long line finds it
	// here, where finding the line's ends again would cost a scan of the
	// line a step.
	last lineEntry
}

// lineEntry is a line of s, s[start:end], and the bounds of its clusters.
type lineEntry struct {
	s          string
	start, end int
	bounds     []int
}

type clusterEntry struct {
	s      string
	bounds []int
}

// clusterBounds returns the byte offsets where the clusters of s start, and
// len(s), in order.
func clusterBounds(s string) []int {
	c := &clusterCache
	c.mu.Lock()
	defer c.mu.Unlock()
	return clusterBoundsLocked(s)
}

// clusterBoundsLocked is clusterBounds for a caller that holds the cache's
// lock.
func clusterBoundsLocked(s string) []int {
	c := &clusterCache
	for _, e := range c.entries {
		if e.bounds != nil && len(e.s) == len(s) && e.s == s { // an empty slot is no empty string
			return e.bounds
		}
	}
	// One more than the runes is the most bounds there can be, so the
	// slice is allocated once.
	bounds := appendBoundsLocked(make([]int, 0, utf8.RuneCountInString(s)+1), s)
	c.entries[c.next] = clusterEntry{s: strings.Clone(s), bounds: bounds}
	c.next = (c.next + 1) % len(c.entries)
	return bounds
}

const maxClusterScratch = 65536

// appendBoundsLocked appends the bounds of s to bounds, segmenting with the
// cache's buffers, whose lock the caller holds.
func appendBoundsLocked(bounds []int, s string) []int {
	c := &clusterCache
	for start := 0; start < len(s); {
		end := len(s)
		if i := strings.IndexByte(s[start:], '\n'); i >= 0 {
			end = start + i + 1
		}
		// Decode by hand rather than with InitWithString, so that a byte of
		// invalid UTF-8 is one rune and every rune has its offset.
		c.runes, c.offsets = c.runes[:0], c.offsets[:0]
		for i := start; i < end; {
			r, n := utf8.DecodeRuneInString(s[i:end])
			c.runes = append(c.runes, r)
			c.offsets = append(c.offsets, i)
			i += n
		}
		c.seg.Init(c.runes)
		first := len(bounds)
		for it := c.seg.GraphemeIterator(); it.Next(); {
			bounds = append(bounds, it.Grapheme().Offset)
		}
		bounds = append(bounds[:first], joinEmojiSequences(c.runes, bounds[first:])...)
		for k := first; k < len(bounds); k++ {
			bounds[k] = c.offsets[bounds[k]]
		}
		start = end
	}
	bounds = append(bounds, len(s))
	if cap(c.runes) > maxClusterScratch {
		c.runes = nil
	}
	if cap(c.offsets) > maxClusterScratch {
		c.offsets = nil
	}
	return bounds
}

// joinEmojiSequences mends the cluster starts of runes, as rune indices,
// that go-text's segmenter (v0.3.5) puts inside an emoji ZWJ sequence: after
// a sequence ends with a pictograph, it does not start a new one at the
// pictograph that follows, so the next "👩🏽‍💻" splits after its joiner
// (UAX #29 GB11). A segmenter started afresh at the cluster before the
// joiner finds the whole sequence.
func joinEmojiSequences(runes []rune, starts []int) []int {
	out := starts[:0]
	for k := 0; k < len(starts); k++ {
		b := starts[k]
		if len(out) == 0 || b == 0 || runes[b-1] != 0x200D {
			out = append(out, b)
			continue
		}
		var seg segmenter.Segmenter
		from := out[len(out)-1]
		seg.Init(runes[from:])
		it := seg.GraphemeIterator()
		it.Next()
		end := from + len(it.Grapheme().Text)
		if end <= b {
			out = append(out, b)
			continue
		}
		// Drop the starts inside the sequence, and start a cluster after it
		// unless one already does.
		for k+1 < len(starts) && starts[k+1] < end {
			k++
		}
		if end < len(runes) && (k+1 == len(starts) || starts[k+1] != end) {
			out = append(out, end)
		}
	}
	return out
}

// Bounds returns the byte offsets where the clusters of s start, and len(s)
// last: what stepping through s with NextGrapheme finds, found at once. The
// slice is shared: do not change it.
func Bounds(s string) []int {
	return clusterBounds(s)
}

// AppendBounds appends what Bounds returns to dst, without keeping it: for
// a caller that steps through each string once and reuses dst, as a
// terminal drawing new rows every frame does.
func AppendBounds(dst []int, s string) []int {
	c := &clusterCache
	c.mu.Lock()
	defer c.mu.Unlock()
	return appendBoundsLocked(dst, s)
}

// NextGrapheme returns the byte offset after the cluster starting at i.
func NextGrapheme(s string, i int) int {
	i = max(i, 0)
	if i >= len(s) {
		return len(s)
	}
	start, bounds := lineClusters(s, i)
	return start + bounds[sort.SearchInts(bounds, i-start+1)]
}

// PrevGrapheme returns the byte offset of the cluster ending at i.
func PrevGrapheme(s string, i int) int {
	i = min(i, len(s))
	if i <= 0 {
		return 0
	}
	start, bounds := lineClusters(s, i-1)
	return start + bounds[sort.SearchInts(bounds, i-start)-1]
}

// lineClusters returns where the line holding byte i of s starts, and the
// bounds of its clusters from there.
func lineClusters(s string, i int) (int, []int) {
	c := &clusterCache
	c.mu.Lock()
	defer c.mu.Unlock()
	if l := &c.last; len(l.s) == len(s) && unsafe.StringData(l.s) == unsafe.StringData(s) && l.start <= i && i < l.end {
		return l.start, l.bounds
	}
	start, end := lineAround(s, i)
	bounds := clusterBoundsLocked(s[start:end])
	c.last = lineEntry{s: s, start: start, end: end, bounds: bounds}
	return start, bounds
}

// lineAround returns the line that holds byte i of s, its line break
// included, as appendBoundsLocked segments s: no cluster crosses its ends,
// so stepping by cluster segments that line alone. Segmenting all of s
// instead would cost a keystroke in a long text as much as the text,
// since each one makes a new string.
func lineAround(s string, i int) (start, end int) {
	start = strings.LastIndexByte(s[:i], '\n') + 1
	end = len(s)
	if k := strings.IndexByte(s[i:], '\n'); k >= 0 {
		end = i + k + 1
	}
	return start, end
}

// SelectLine selects the line around i, from the hard line break before
// it to the one after, which stays unselected: what a triple-click selects.
func (e *Editor) SelectLine(i int) {
	i = e.Snap(i)
	start := strings.LastIndexByte(e.Text[:i], '\n') + 1
	end := len(e.Text)
	if n := strings.IndexByte(e.Text[i:], '\n'); n >= 0 {
		end = i + n
	}
	e.Anchor, e.Caret = start, end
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
	pos = PrevGrapheme(e.Text, NextRune(e.Text, pos))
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

// runeClass groups runes for word movement: spaces, word characters and
// punctuation each form their own runs. A rune that extends a cluster, a
// combining mark or a joiner, has no class of its own: it goes with the
// rune it is attached to; see runStart and runEnd.
func runeClass(r rune) int {
	switch {
	case unicode.IsSpace(r):
		return spaceClass
	case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_':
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
	r, _ := utf8.DecodeRuneInString(s[PrevGrapheme(s, i):])
	return runStart(s, i, runeClass(r))
}

// runStart returns the start of the run of class that ends at i, cluster
// by cluster, each taking the class of its first rune. The clusters are
// found forward from the start of each line, as NextGrapheme finds them, so
// the edges agree with the arrows'.
func runStart(s string, i, class int) int {
	for i > 0 {
		line := i - 1
		for line > 0 && s[line-1] != '\n' {
			line--
		}
		var starts []int
		for j := line; j < i; j = NextGrapheme(s, j) {
			starts = append(starts, j)
		}
		for _, start := range slices.Backward(starts) {
			if r, _ := utf8.DecodeRuneInString(s[start:]); runeClass(r) != class {
				return i
			}
			i = start
		}
	}
	return i
}

// runEnd returns the end of the run of class that starts at i, cluster by
// cluster, each taking the class of its first rune.
func runEnd(s string, i, class int) int {
	for i < len(s) {
		if r, _ := utf8.DecodeRuneInString(s[i:]); runeClass(r) != class {
			break
		}
		i = NextGrapheme(s, i)
	}
	return i
}

// nextWord returns the end of the word after i: the run of same-class runes
// at i, then the spaces after it.
func nextWord(s string, i int) int {
	if i >= len(s) {
		return len(s)
	}
	r, _ := utf8.DecodeRuneInString(s[i:])
	return runEnd(s, runEnd(s, i, runeClass(r)), spaceClass)
}

// GraphemeRuns yields the maximal runs of s, as byte ranges, whose
// graphemes pick maps to one value, with that value; it stops when yield
// returns false.
func GraphemeRuns[K comparable](s string, pick func(g string) K, yield func(start, end int, k K) bool) {
	start := 0
	var cur K
	bounds := Bounds(s)
	for j := 0; j+1 < len(bounds); j++ {
		i, end := bounds[j], bounds[j+1]
		k := pick(s[i:end])
		if i > 0 && k != cur {
			if !yield(start, i, cur) {
				return
			}
			start = i
		}
		cur = k
	}
	if len(s) > 0 {
		yield(start, len(s), cur)
	}
}
