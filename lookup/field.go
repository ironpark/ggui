package lookup

import (
	"math"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)

// ActiveField wraps input (shown by child) with force-click word lookup on any
// platform. Use Field in production UI so non-macOS builds incur zero overhead.
func (t *Tracker) ActiveField(input *widget.TextInputWidget, child ggui.Widget) ggui.Widget {
	f := &fieldWidget{tracker: t, window: ggui.CurrentWindow(), input: input, child: child}
	return ggui.Leaf(func(l *ggui.Layout, c ggui.Constraints) ggui.Size {
		sz := f.Layout(c, l.Env())
		l.Present()
		if b, ok := f.Baseline(); ok {
			l.Baseline(b)
		}
		return sz
	}, func(p *ggui.Paint) { f.Paint(p.Canvas(), p.Rect()) })
}

// fieldWidget is an editor whose words can be looked up, as an areaWidget's
// can. The press stays the editor's, which has the focus and the input
// method, so a word looked up is kept selected while the press is held.
type fieldWidget struct {
	tracker *Tracker
	window  *ggui.Window // nil under a Probe
	input   *widget.TextInputWidget
	child   ggui.Widget // what shows input
	painted bool
	looked  lookedUpWord
}

// lookedUpWord is a word looked up in an editor, and the press that did.
type lookedUpWord struct {
	down uint64
	text string // all the editor held
	at   textWord
	// What selecting the word selected: more than it, where it is part of an
	// atom of the editor.
	anchor, caret int
}

func (f *fieldWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	return ggui.MeasureWidget(f.child, c, env)
}

func (f *fieldWidget) Baseline() (float64, bool) { return ggui.BaselineOf(f.child) }

func (f *fieldWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	f.keepSelected()
	if dst.TakesInput() {
		dst.HitWithin(r, f)
		f.lookUp(dst, r)
		f.painted = true
	}
	dst.Paint(f.child, r)
}

func (f *fieldWidget) repaint() {
	if f.window != nil {
		f.window.Repaint()
	}
}

// HandlePointerWithin notes each press headed for the editor.
func (f *fieldWidget) HandlePointerWithin(ev ggui.PointerEvent) bool {
	if ev.Kind == ggui.PointerDown && f.tracker.note(ev, f.window, f.input.HitID()) {
		f.repaint()
	}
	return false
}

// keepSelected selects the word looked up again if the press that did has
// since dragged the selection, up to the frame it is let go in.
func (f *fieldWidget) keepSelected() {
	if f.looked.down == 0 {
		return
	}
	now := f.input.EditingState()
	if f.tracker.press.down != f.looked.down || now.Text != f.looked.text {
		f.looked = lookedUpWord{}
		return
	}
	if now.Anchor != f.looked.anchor || now.Caret != f.looked.caret {
		f.selectLooked()
	}
}

// selectLooked selects the word looked up. Its offsets are of the text the
// editor shows, as those of a SemanticsAction are, not of the value.
func (f *fieldWidget) selectLooked() {
	w := &f.looked
	f.input.Act(ggui.SemanticsAction{Kind: ggui.ActionSetSelection, SelStart: w.at.lo, SelEnd: w.at.hi})
	now := f.input.EditingState()
	w.anchor, w.caret = now.Anchor, now.Caret
}

// lookUp looks up the word under a force click still held in the editor.
func (f *fieldWidget) lookUp(dst *ggui.Canvas, r ggui.Rect) {
	l := f.tracker
	if !l.holds(dst, r, f.window, f.input.HitID()) || l.forced.Down != l.press.down || f.input.IsDisabled() {
		return
	}
	if !f.painted {
		f.repaint() // rebuilt under the press, and yet to be painted
		return
	}
	size := dst.Size()
	force, ok := l.claim(size)
	if !ok {
		return
	}
	text, w, box, ok := wordPainted(f.input, l.press.pos)
	if !ok {
		return
	}
	l.taken = l.press.down
	f.looked = lookedUpWord{down: l.press.down, text: text, at: w}
	f.selectLooked()
	l.dispatch(func() {
		if force.Show != nil {
			force.Show(text[w.lo:w.hi], box, size)
		}
	})
}

// wordPainted is the word of input painted at pos, in the text it is of,
// and where it is painted. A word broken over two lines is none: there is
// no one place to show it.
func wordPainted(input *widget.TextInputWidget, pos ggui.Point) (text string, w textWord, box ggui.Rect, ok bool) {
	if !ggui.AccessibilityDetail() {
		ggui.SetAccessibilityDetail(true)
		defer ggui.SetAccessibilityDetail(false)
	}
	said := input.Describe()
	for _, line := range said.Runs {
		if len(line.Stops) == 0 || !line.Rect.Contains(pos) {
			continue
		}
		x := pos.X - line.Rect.Origin.X
		near := line.Stops[0]
		for _, s := range line.Stops[1:] {
			if math.Abs(s.X-x) < math.Abs(near.X-x) {
				near = s
			}
		}
		for _, w := range wordsBeside(said.Value, near.Byte) {
			if w.lo < line.Start || w.hi > line.End {
				continue
			}
			// Right-to-left text has the word's first offset at its right.
			from, to := math.Inf(1), math.Inf(-1)
			for _, s := range line.Stops {
				if s.Byte >= w.lo && s.Byte <= w.hi {
					from, to = min(from, s.X), max(to, s.X)
				}
			}
			box := ggui.Rct(line.Rect.Origin.Add(ggui.Pt(from, 0)), ggui.Sz(to-from, line.Rect.Size.H))
			if box.Contains(pos) {
				return said.Value, w, box, true
			}
		}
	}
	return "", textWord{}, ggui.Rect{}, false
}
