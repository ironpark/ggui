package widget

import (
	"slices"
	"sort"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/grapheme"
	"github.com/ironpark/ggui/internal/textedit"
	"github.com/ironpark/ggui/widget/internal/editlayout"
)

// Semantics implements Semantic.
func (t *TextInputWidget) Semantics() (ggui.Role, string) {
	if t.SemanticName() != "" {
		return ggui.RoleTextField, t.SemanticName()
	}
	return ggui.RoleTextField, t.placeholder.Current()
}

// Describe implements Describer: the field, its contents and whether it
// takes input. A password's contents are the bullets drawn for it, which
// tell a screen reader its length and where the caret is, but not what it
// says. ui.TextField describes the padded box it draws around this
// editor with the same handler, which is why the two are one node and not
// two: the first description of a handler in a frame is the one kept.
func (t *TextInputWidget) Describe() ggui.SemanticsNode {
	role, name := t.Semantics()
	lo, hi := t.ed.Selection()
	n := ggui.SemanticsNode{
		Role:     role,
		Name:     name,
		Value:    t.display(t.ed.Text),
		Disabled: t.IsDisabled(),
		Actions:  ggui.ActionFocus | ggui.ActionSetValue | ggui.ActionSetSelection,
		SelStart: t.toDisplay(lo),
		SelEnd:   t.toDisplay(hi),
	}
	// A screen reader reads a field character by character and line by
	// line, and needs to know where each of them went. Working that out
	// costs a measurement per character, so it is only done while
	// something is attached that will ask; see ggui.AccessibilityDetail. A
	// password is
	// left out of it entirely: its shape on screen is bullets, and its
	// contents are not for reading out.
	if ggui.AccessibilityDetail() && !t.password {
		n.Runs = t.runs()
	}
	if t.onDescribe != nil {
		// The runs are kept for the next description, so the callback is
		// not handed them to change: copying them for it each frame would
		// cost what keeping them saves. Runs it sets are its own.
		runs := n.Runs
		n.Runs = nil
		t.onDescribe(&n)
		if n.Runs == nil {
			n.Runs = runs
		}
	}
	return n
}

// runs freezes the editor's layout into the tree: one entry per line, with
// the position of every character boundary on it.
//
// The geometry is where the editor last painted, not where it is about to:
// describing happens before the paint that would move it, and ui.TextField
// describes this widget from the box around it, a step earlier still. A
// field that moved or scrolled this frame therefore reports character
// positions one frame behind, which is a frame that has not been shown yet.
func (t *TextInputWidget) runs() []ggui.TextRun {
	d := &t.described
	key := runsKey{t.ed.Text, t.wrapStyle(), t.textStyle().LineHeight, t.measureScale()}
	if d.measured == nil || d.key != key {
		measured := t.updateRuns(key)
		d.key, d.rev, d.measured = key, t.ed.Rev(t.ed.Text), measured
	}
	// The runs are measured from the editor's top left, unscrolled, and
	// moved to where it was painted here: a scroll moves them all, and
	// measures none of them again.
	d.out = append(d.out[:0], d.measured...)
	for i := range d.out {
		r := &d.out[i].Rect
		r.Origin = r.Origin.Add(t.rect.Origin)
		if t.multiline {
			r.Origin.X -= t.scrollX
			r.Origin.Y -= t.scroll
		} else {
			r.Origin.X -= t.scroll
		}
	}
	return d.out
}

// runsKey is what the runs' measures depend on: the text, how it is
// wrapped and in what, how far apart its lines are, and the display scale.
type runsKey struct {
	text       string
	style      editlayout.Style
	lineHeight float64
	scale      float64
}

// updateRuns incrementally updates d.measured when only the text changed in a
// multiline non-password editor, reusing unchanged hard lines' measured stops
// and shifting trailing lines' byte offsets and y-coordinates instead of
// re-shaping the entire document on every keystroke.
func (t *TextInputWidget) updateRuns(key runsKey) []ggui.TextRun {
	d := &t.described
	if d.measured == nil || !t.multiline || t.password ||
		d.key.style != key.style || d.key.lineHeight != key.lineHeight || d.key.scale != key.scale {
		return t.measureRuns()
	}
	old, s := d.key.text, key.text
	r := t.wrap(s)
	a, cut, _, ok := t.ed.Changed(d.rev, s)
	z := len(old) - a - cut
	if !ok {
		a = textedit.CommonPrefix(old, s)
		z = textedit.CommonSuffix(old[a:], s[a:])
	}
	delta := len(s) - len(old)
	from := 0
	if at, n := grapheme.LineBreakBefore(s, a); n > 0 {
		from = at + n
	}
	nLines := r.LineCount()
	head := sort.Search(len(d.measured), func(k int) bool { return d.measured[k].Start >= from })
	newHead := sort.Search(nLines, func(k int) bool { return r.Span(k).Start >= from })
	if head != newHead || (head > 0 && d.measured[head-1].End >= from) {
		return t.measureRuns()
	}
	oldTail, newTail := len(d.measured), nLines
	if at, n := grapheme.NextLineBreak(s, len(s)-z); n > 0 {
		to := at
		oldTail = sort.Search(len(d.measured), func(k int) bool { return d.measured[k].Start > to-delta })
		newTail = sort.Search(nLines, func(k int) bool { return r.Span(k).Start > to })
		if oldTail < head || newTail < head || len(d.measured)-oldTail != nLines-newTail {
			return t.measureRuns()
		}
	}
	next := slices.Grow(d.spare[:0], nLines)[:nLines]
	copy(next[:head], d.measured[:head])
	h := t.height()
	spacing := t.spacing()
	scale := t.measureScale()
	for i := head; i < newTail; i++ {
		next[i] = t.measureRun(r, i, h, spacing, scale)
	}
	for m := 0; m < nLines-newTail; m++ {
		run := d.measured[oldTail+m]
		newIdx := newTail + m
		run.Start += delta
		run.End += delta
		run.Rect.Origin.Y = float64(newIdx) * spacing
		if delta != 0 && len(run.Stops) > 0 {
			stops := slices.Clone(run.Stops)
			for k := range stops {
				stops[k].Byte += delta
			}
			run.Stops = stops
		}
		next[newIdx] = run
	}
	clear(d.measured)
	d.spare = d.measured[:0]
	return next
}

// measureRun measures a single line i of r into a TextRun.
func (t *TextInputWidget) measureRun(r *editlayout.Wrap, i int, h, spacing, scale float64) ggui.TextRun {
	sp := r.Span(i)
	y := 0.0
	if t.multiline {
		y = float64(i) * spacing
	}
	var width func(b int) float64
	var w float64
	if bl := t.bidiAt(r, i); bl != nil {
		width, w = func(b int) float64 { return bl.X(b-sp.Start) / scale }, bl.Width()/scale
	} else if !t.password && t.multiline {
		tbl := t.layout.PrefixTable(r, i)
		line := t.ed.Text[sp.Start:sp.End]
		w = tbl.X(line, sp.End-sp.Start) / scale
		run := ggui.TextRun{
			Start: t.toDisplay(sp.Start),
			End:   t.toDisplay(sp.End),
			Rect:  ggui.Rct(ggui.Pt(0, y), ggui.Sz(w, h)),
			Stops: make([]ggui.TextStop, 0, sp.End-sp.Start+1),
		}
		for b, last := sp.Start, -1; ; b = textedit.NextRune(t.ed.Text, b) {
			if at := t.toDisplay(b); at != last {
				run.Stops = append(run.Stops, ggui.TextStop{Byte: at, X: tbl.X(line, b-sp.Start) / scale})
				last = at
			}
			if b >= sp.End {
				break
			}
		}
		return run
	} else {
		width = t.prefixWidths(sp)
		w = width(sp.End)
	}
	// In the offsets of the text as it is read, the Value: a field
	// of one line reads a line break as the space it shows, so the
	// bytes of a longer break are one stop there.
	run := ggui.TextRun{
		Start: t.toDisplay(sp.Start),
		End:   t.toDisplay(sp.End),
		Rect:  ggui.Rct(ggui.Pt(0, y), ggui.Sz(w, h)),
		Stops: make([]ggui.TextStop, 0, sp.End-sp.Start+1),
	}
	for b, last := sp.Start, -1; ; b = textedit.NextRune(t.ed.Text, b) {
		if at := t.toDisplay(b); at != last {
			run.Stops = append(run.Stops, ggui.TextStop{Byte: at, X: width(b)})
			last = at
		}
		if b >= sp.End {
			break
		}
	}
	return run
}

// measureRuns is runs, measured from the editor's top left, unscrolled.
func (t *TextInputWidget) measureRuns() []ggui.TextRun {
	r := t.wrap(t.ed.Text)
	nLines := r.LineCount()
	out := make([]ggui.TextRun, 0, nLines)
	h := t.height()
	spacing := t.spacing()
	scale := t.measureScale()
	for i := range nLines {
		out = append(out, t.measureRun(r, i, h, spacing, scale))
	}
	return out
}

// Act implements Actor: the platform's text API replaces the contents
// outright, which is what a dictation or a braille display does, and moves
// the caret, which is what a screen reader does as it reads along.
func (t *TextInputWidget) Act(a ggui.SemanticsAction) bool {
	if t.IsDisabled() {
		return false
	}
	if t.onAction != nil && t.onAction(a) {
		return true
	}
	switch a.Kind {
	case ggui.ActionSetValue:
		t.syncBeforeEdit()
		if t.composition != "" {
			t.imeReplaced = false
			t.ime.Cancel()
		}
		t.ed.SetText(t.inShown(a.Text))
		t.commit()
		t.rebaseIME()
		return true
	case ggui.ActionSetSelection:
		t.syncBeforeEdit()
		t.confirmComposition()
		t.ed.MoveTo(t.fromDisplay(a.SelStart), false)
		t.ed.MoveTo(t.fromDisplay(a.SelEnd), true)
		t.settleAtoms(t.ed.Caret, false)
		t.rebaseIME()
		t.freeScroll = false
		return true
	}
	return false
}
