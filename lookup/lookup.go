// Package lookup connects platform force-click dictionary look-ups (macOS
// Trackpad force click) to ggui's selectable text areas and text inputs.
package lookup

import (
	"cmp"
	"math"
	"slices"
	"sort"
	"strings"
	"sync/atomic"
	"unicode"
	"unicode/utf8"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)

// ForceClick is a press that went on to be a force click.
type ForceClick struct {
	Down uint64
	// At is where the press began, as a fraction of its window from the top left.
	At ggui.Point
	// Show displays the definition of word painted at box in a window of size.
	Show func(word string, box ggui.Rect, size ggui.Size)
}

// Tracker ties the force clicks the platform reports to the presses ggui
// routes. The two arrive on different queues, in either order, so neither
// waits for the other: each notes which press it was, and the frame that
// paints the text pressed, after its input is routed, puts them together.
//
// Its zero value is ready to use; call SetPost to schedule callbacks onto the
// UI thread before calling Watch.
type Tracker struct {
	downs atomic.Uint64 // left presses the platform has seen, in any window
	post  atomic.Pointer[func(func())]

	press  pressState // the latest press to reach text that can be looked up
	forced ForceClick // the latest force click
	taken  uint64     // the press that looked a word up, and is over for the text
}

type pressState struct {
	down   uint64 // which of downs it is
	window *ggui.Window
	field  any // the HitID of the editor it is headed for, nil in an area
	pos    ggui.Point
}

// New creates a Tracker that delivers callbacks via post (or synchronously if nil).
func New(post func(func())) *Tracker {
	t := &Tracker{}
	t.SetPost(post)
	return t
}

// SetPost configures the UI-thread dispatch callback used by Watch and lookup
// actions. Passing nil runs callbacks synchronously.
func (t *Tracker) SetPost(post func(func())) {
	if post == nil {
		t.post.Store(nil)
		return
	}
	t.post.Store(&post)
}

func (t *Tracker) dispatch(fn func()) {
	if p := t.post.Load(); p != nil && *p != nil {
		(*p)(fn)
		return
	}
	fn()
}

// Down increments and returns the platform left-press sequence number.
func (t *Tracker) Down() uint64 { return t.downs.Add(1) }

// CurrentDown returns the latest platform left-press sequence number.
func (t *Tracker) CurrentDown() uint64 { return t.downs.Load() }

// Idle reports whether no press or looked-up press state is currently held.
func (t *Tracker) Idle() bool { return t.taken == 0 && t.press.down == 0 }

// Force looks up the word under f's press once that press reaches a text.
func (t *Tracker) Force(f ForceClick) {
	t.forced = f
	if t.press.down == f.Down && t.press.window != nil {
		t.press.window.Repaint()
	}
}

// note keeps ev, a press headed for text in window, and reports whether its
// force click came first.
func (t *Tracker) note(ev ggui.PointerEvent, window *ggui.Window, field any) bool {
	t.press = pressState{}
	t.taken = 0
	if ev.Button != ggui.MouseButtonLeft {
		return false
	}
	t.press = pressState{down: t.downs.Load(), window: window, field: field, pos: ev.Pos}
	return t.forced.Down == t.press.down
}

// holds reports whether the latest press is one on the text painted at r,
// and still held. One let go is forgotten.
func (t *Tracker) holds(dst *ggui.Canvas, r ggui.Rect, window *ggui.Window, field any) bool {
	p := t.press
	if p.down == 0 || p.window != window || p.field != field || !r.Contains(p.pos) {
		return false
	}
	if !dst.PointerPressed() || p.down != t.downs.Load() {
		t.press = pressState{}
		if t.taken == p.down {
			t.taken = 0
		}
		return false
	}
	return true
}

// claim hands over the force click of the press held, in a window of size,
// unless the platform saw it begin elsewhere.
func (t *Tracker) claim(size ggui.Size) (ForceClick, bool) {
	f, pos := t.forced, t.press.pos
	t.forced = ForceClick{}
	return f, math.Hypot(f.At.X*size.W-pos.X, f.At.Y*size.H-pos.Y) <= slop
}

// ActiveArea wraps area with force-click word lookup on any platform.
// Use Area in production UI so non-macOS builds incur zero overhead.
func (t *Tracker) ActiveArea(area *widget.SelectionAreaWidget) ggui.Widget {
	a := &areaWidget{tracker: t, window: ggui.CurrentWindow(), area: area}
	return ggui.FromFuncs(a.Layout, a.Paint)
}

// areaWidget is selectable text whose words can be looked up: a force
// click on one selects it and shows what macOS knows of it.
type areaWidget struct {
	tracker *Tracker
	window  *ggui.Window // nil under a Probe
	area    *widget.SelectionAreaWidget
	keys    []ggui.KeyHandler // what the last whole frame painted in the area
}

func (a *areaWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	return ggui.MeasureWidget(a.area, c, env)
}

func (a *areaWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	if !dst.TakesInput() {
		dst.Paint(a.area, r)
		return
	}
	dst.HitWithin(r, a)
	if a.lookUp(dst, r) {
		// The press is over for the text. With no region of its own left to
		// go to, the pointer neither drags the selection nor taps the link
		// it is on when it is let go.
		dst.Inert().Paint(a.area, r)
		if h := dst.Focused(); h != nil && slices.Contains(a.keys, h) {
			dst.HitKey(r, h)
		}
		a.repaint() // until it is let go, which reaches nothing here
		return
	}
	mark := dst.HitMark()
	dst.Paint(a.area, r)
	clear(a.keys)
	a.keys = dst.KeysSince(mark, a.keys[:0])
}

func (a *areaWidget) repaint() {
	if a.window != nil {
		a.window.Repaint()
	}
}

// HandlePointerWithin notes each press headed for the area. One on a
// dialog over it is not, so what the dialog hides is never looked up.
func (a *areaWidget) HandlePointerWithin(ev ggui.PointerEvent) bool {
	if ev.Kind != ggui.PointerDown {
		return false
	}
	if a.tracker.note(ev, a.window, nil) {
		a.repaint()
	}
	return false
}

// lookUp looks up the word under a force click still held in the area, and
// reports whether the press held has looked one up.
func (a *areaWidget) lookUp(dst *ggui.Canvas, r ggui.Rect) bool {
	l := a.tracker
	if !l.holds(dst, r, a.window, nil) {
		return false
	}
	p := l.press
	if l.taken == p.down {
		return true
	}
	if l.forced.Down != p.down {
		return false
	}
	if len(a.keys) == 0 {
		a.repaint() // rebuilt under the press, and yet to be painted
		return false
	}
	size := dst.Size()
	f, ok := l.claim(size)
	if !ok {
		return false
	}
	word, box, ok := a.pressedWord(dst.Focused(), p.pos)
	if !ok {
		return false
	}
	l.taken = p.down
	l.dispatch(func() {
		if f.Show != nil {
			f.Show(word, box, size)
		}
	})
	return true
}

// slop is how far apart two points of one press may be.
const slop = 4

// pressedWord selects the word painted at press and returns it, with where
// it is painted.
func (a *areaWidget) pressedWord(focused ggui.KeyHandler, press ggui.Point) (word string, box ggui.Rect, ok bool) {
	i := slices.Index(a.keys, focused)
	if focused == nil || i < 0 {
		return "", ggui.Rect{}, false
	}
	var text *widget.RichTextWidget
	ev := ggui.PointerEvent{Kind: ggui.PointerDrag, Button: ggui.MouseButtonLeft, Pos: press}
	if t, isText := focused.(*widget.RichTextWidget); isText {
		text = t
	} else {
		// The links in a text come after it. The press went to the link, so
		// the text has yet to hear of it; Shift keeps it from counting as a
		// click of a double click.
		ev.Kind, ev.Mods.Shift = ggui.PointerDown, true
		for ; i >= 0 && text == nil; i-- {
			text, _ = a.keys[i].(*widget.RichTextWidget)
		}
	}
	if text == nil {
		return "", ggui.Rect{}, false
	}
	text.HandlePointer(ev)
	from, to := text.Selection()
	last := -1
	for _, at := range []int{from, to} {
		for _, near := range wordsBeside(text.Text(), at) {
			if near.lo == last {
				continue
			}
			last = near.lo
			if box, ok := a.find(text, near); ok && box.Contains(press) {
				return text.Text()[near.lo:near.hi], box, true
			}
		}
	}
	a.area.HandlePointer(ggui.PointerEvent{Kind: ggui.PointerDown, Button: ggui.MouseButtonLeft, Pos: press})
	return "", ggui.Rect{}, false
}

// find selects the word w of text and returns where it is painted.
func (a *areaWidget) find(text *widget.RichTextWidget, w textWord) (ggui.Rect, bool) {
	needle, order := text.Text()[w.lo:w.hi], slices.Index(a.keys, ggui.KeyHandler(text))
	var box ggui.Rect
	compare := func(n int) int {
		var ok bool
		if box, ok = a.area.Find(needle, math.Inf(-1), n); !ok {
			return 1
		}
		for i, h := range a.keys {
			if t, isText := h.(*widget.RichTextWidget); isText {
				if lo, hi := t.Selection(); lo < hi {
					return cmp.Or(cmp.Compare(i, order), cmp.Compare(lo, w.lo))
				}
			}
		}
		return 1
	}
	folded, before := strings.ToLower(needle), 0
	for i, h := range a.keys[:order+1] {
		if t, isText := h.(*widget.RichTextWidget); isText {
			said := t.Text()
			if i == order {
				said = said[:w.lo]
			}
			before += strings.Count(strings.ToLower(said), folded)
		}
	}
	if compare(before) == 0 {
		return box, true
	}
	beyond := 1
	for compare(beyond-1) < 0 {
		beyond *= 2
	}
	n, ok := sort.Find(beyond, func(n int) int { return -compare(n) })
	return box, ok && compare(n) == 0
}

// textWord is where a word is in a text.
type textWord struct{ lo, hi int }

// wordsBeside are the words of text that at is in or at an end of, those
// that hold a letter: none, one, or two that meet there.
func wordsBeside(text string, at int) []textWord {
	var words []textWord
	add := func(lo, hi int) {
		lo, hi = wordAround(text, lo, hi)
		if lo < hi && (len(words) == 0 || words[0].lo != lo) {
			words = append(words, textWord{lo, hi})
		}
	}
	if r, n := utf8.DecodeLastRuneInString(text[:at]); !notInWord(r) {
		add(at-n, at)
	}
	if r, n := utf8.DecodeRuneInString(text[at:]); !notInWord(r) {
		add(at, at+n)
	}
	return words
}

// wordAround is where the word text[lo:hi] is in, empty when that holds no
// letter. A dictionary's words keep the apostrophe inside them: "don't" is one.
func wordAround(text string, lo, hi int) (int, int) {
	for {
		lo = strings.LastIndexFunc(text[:lo], notInWord)
		if lo < 0 {
			lo = 0
			break
		}
		r, n := utf8.DecodeRuneInString(text[lo:])
		before, _ := utf8.DecodeLastRuneInString(text[:lo])
		after, _ := utf8.DecodeRuneInString(text[lo+n:])
		if !isApostrophe(r) || !unicode.IsLetter(before) || !unicode.IsLetter(after) {
			lo += n
			break
		}
	}
	for {
		end := strings.IndexFunc(text[hi:], notInWord)
		if end < 0 {
			hi = len(text)
			break
		}
		hi += end
		r, n := utf8.DecodeRuneInString(text[hi:])
		before, _ := utf8.DecodeLastRuneInString(text[:hi])
		after, _ := utf8.DecodeRuneInString(text[hi+n:])
		if !isApostrophe(r) || !unicode.IsLetter(before) || !unicode.IsLetter(after) {
			break
		}
		hi += n
	}
	if strings.IndexFunc(text[lo:hi], unicode.IsLetter) < 0 {
		return lo, lo
	}
	return lo, hi
}

func isApostrophe(r rune) bool { return r == '\'' || r == '’' }

// notInWord reports whether r ends a word, as a double click has it.
func notInWord(r rune) bool {
	return r == utf8.RuneError || !unicode.IsLetter(r) && !unicode.IsMark(r) && !unicode.IsDigit(r) && r != '_'
}
