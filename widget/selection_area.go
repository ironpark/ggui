package widget

import (
	"slices"
	"sort"
	"strings"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/bvh"
	"github.com/ironpark/ggui/internal/grapheme"
	"github.com/ironpark/ggui/internal/textedit"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/internal/xutil"
)

// SelectionAreaWidget lets a drag select across the Selectable texts inside
// it, as a page in a browser does. Build one with SelectionArea.
type SelectionAreaWidget struct {
	widgetseal.Impl
	child ggui.Widget

	// The Selectable texts inside, in the order they were painted, which
	// is the order a selection runs through them; painting gathers the
	// next frame's.
	texts, painting []*RichTextWidget
	spatial         bvh.OrderedIndex
	spatialValid    bool
	yOrdered        bool // true when texts are non-decreasing in Origin.Y and Origin.Y+Size.H

	// The selection runs from the anchor, where it began, to the focus,
	// where it ends, each a text and an offset in it.
	anchor, focus     *RichTextWidget
	anchorAt, focusAt int
	selLo, selEnd     int  // half-open dirty index range [selLo, selEnd) in texts
	spans             bool // the selection spans more than one text
}

var selectionAreaKey = ggui.NewEnvKey[*SelectionAreaWidget]("selection area")

// SelectionArea lets the reader select across the Selectable texts inside
// child at once: a drag from one runs through those painted after it, ⌘A
// or Ctrl+A in one selects them all, and ⌘C or Ctrl+C copies what is
// selected of each, a line apart. A conversation of many paragraphs, each
// a text of its own, then copies as it reads.
//
//	widget.SelectionArea(widget.Column(
//		widget.Text(question).Selectable(),
//		widget.Text(answer).Selectable(),
//	))
func SelectionArea(child ggui.Widget) *SelectionAreaWidget {
	mustChild("SelectionArea", child)
	return &SelectionAreaWidget{child: child}
}

// Layout implements Widget.
func (a *SelectionAreaWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	return ggui.MeasureWidget(a.child, c, env.With(selectionAreaKey, a))
}

// Paint implements Widget. A press on the area between its texts clears
// the selection.
//
// A frame painted in part paints inert, around what changed, and keeps the
// texts the last whole frame found, as it keeps that frame's hit regions:
// gathered from it, they would be the few around a hovered row, and a
// click would clear the selection of those alone.
func (a *SelectionAreaWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	if !dst.TakesInput() {
		dst.Paint(a.child, r)
		return
	}
	dst.HitPointer(r, a)
	a.painting = a.painting[:0]
	dst.Paint(a.child, r)
	if a.selEnd > a.selLo && !slices.Equal(a.texts, a.painting) {
		a.selLo, a.selEnd = 0, len(a.painting)
	}
	a.texts, a.painting = a.painting, a.texts
	a.spatialValid = false
	clear(a.painting)
}

// HandlePointer implements PointerHandler: a press that reaches the area,
// past every text, clears the selection and lets the press go on. The
// area looks the same for any event reaching it: a cleared selection
// repaints the window itself.
func (a *SelectionAreaWidget) HandlePointer(ev ggui.PointerEvent) bool {
	if ev.Kind == ggui.PointerDown && ev.Button == ggui.MouseButtonLeft && !ev.Mods.Shift {
		a.clear(nil)
	}
	ggui.NoRepaint()
	return false
}

// SelectedText returns what is selected in the area, each text's part a
// line apart, in the order the texts were painted.
func (a *SelectionAreaWidget) SelectedText() string {
	var parts []string
	for _, t := range a.texts {
		if t.ed.HasSelection() {
			parts = append(parts, t.SelectedText())
		}
	}
	return strings.Join(parts, "\n")
}

// painted notes t, a Selectable text inside the area, as painted now.
func (a *SelectionAreaWidget) painted(t *RichTextWidget) {
	t.areaIdx = int32(len(a.painting))
	a.painting = append(a.painting, t)
}

// indexOf returns t's index in a.texts in O(1) using the index stamped during
// painted, falling back to slices.Index if t was never stamped or rebuilt.
func (a *SelectionAreaWidget) indexOf(t *RichTextWidget) int {
	if t == nil {
		return -1
	}
	if idx := int(t.areaIdx); idx >= 0 && idx < len(a.texts) && a.texts[idx] == t {
		return idx
	}
	return slices.Index(a.texts, t)
}

// pointer handles the pointer for t, a text inside the area: a press
// starts a selection in it, as a lone text's would, and a drag carries the
// selection into the texts it reaches.
func (a *SelectionAreaWidget) pointer(t *RichTextWidget, ev ggui.PointerEvent) bool {
	switch ev.Kind {
	case ggui.PointerDown:
		if ev.Button != ggui.MouseButtonLeft {
			return false
		}
		if ev.Mods.Shift && a.anchor != nil && a.indexOf(a.anchor) >= 0 && a.anchor != t {
			a.extend(t, t.offsetAt(ev.Pos))
			return true
		}
		a.clear(t)
		t.clicks.Press(&t.ed, ggui.ClockTime(), ev.Pos, t.offsetAt, ev.Mods.Shift)
		a.anchor, a.anchorAt = t, t.ed.Anchor
		a.focus, a.focusAt = t, t.ed.Caret
		if idx := a.indexOf(t); idx >= 0 {
			a.selLo, a.selEnd = idx, idx+1
		}
		return true
	case ggui.PointerDrag:
		u, at := a.textAt(ev.Pos)
		if u == nil || u == a.anchor || a.indexOf(a.anchor) < 0 {
			// Within the text it began in, the selection grows as a lone
			// text's does: by words after a double click.
			cleared := a.clear(t)
			moved := t.clicks.Drag(&t.ed, ev.Pos, t.offsetAt)
			a.anchor, a.anchorAt, a.focus, a.focusAt = t, t.ed.Anchor, t, t.ed.Caret
			if idx := a.indexOf(t); idx >= 0 {
				a.selLo, a.selEnd = idx, idx+1
			}
			if !cleared && !moved {
				ggui.NoRepaint()
			}
			return true
		}
		a.extend(u, at)
		return true
	case ggui.PointerUp, ggui.PointerTap, ggui.PointerMove, ggui.PointerEnter, ggui.PointerExit:
		ggui.NoRepaint() // taken so that nothing beneath answers, changing nothing
		return true
	}
	return false
}

// extend moves the selection's focus to offset at of u: the anchor's text
// is selected from the anchor on toward u, the texts between wholly, and
// u up to at.
func (a *SelectionAreaWidget) extend(u *RichTextWidget, at int) {
	i, j := a.indexOf(a.anchor), a.indexOf(u)
	if i < 0 || j < 0 {
		return
	}
	// Anchor text may have changed dynamically since anchorAt was recorded;
	// snap both endpoints to valid grapheme cluster boundaries.
	anchorAt := snapCluster(a.anchor.ed.Text, a.anchorAt)
	at = snapCluster(u.ed.Text, at)
	lo, hi := min(i, j), max(i, j)
	if a.anchorAt == anchorAt && a.focus == u && a.focusAt == at && a.spans == (i != j) &&
		a.selLo == lo && a.selEnd == hi+1 {
		ggui.NoRepaint()
		return
	}
	prevLo, prevEnd := a.selLo, a.selEnd
	a.anchorAt, a.focus, a.focusAt, a.spans = anchorAt, u, at, i != j
	a.selLo, a.selEnd = lo, hi+1
	start, stop := lo, hi+1
	if prevEnd > prevLo {
		start = min(start, max(prevLo, 0))
		stop = max(stop, min(prevEnd, len(a.texts)))
	}
	// The texts it runs through are not the one the pointer reached, which
	// alone the frame would paint again.
	ggui.RepaintAll()
	for k := start; k < stop; k++ {
		t := a.texts[k]
		switch {
		case k == i && i == j:
			t.ed.MoveTo(anchorAt, false)
			t.ed.MoveTo(at, true)
		case k == i:
			t.ed.MoveTo(anchorAt, false)
			t.ed.MoveTo(xutil.Pick(i < j, len(t.ed.Text), 0), true)
		case k == j:
			t.ed.MoveTo(xutil.Pick(i < j, 0, len(t.ed.Text)), false)
			t.ed.MoveTo(at, true)
		case k > lo && k < hi:
			t.ed.SelectAll()
		default:
			t.ed.MoveTo(t.ed.Caret, false)
		}
	}
}

// hasSelection reports whether any text in the area currently has a selection.
func (a *SelectionAreaWidget) hasSelection() bool {
	for _, t := range a.texts {
		if t.ed.HasSelection() {
			return true
		}
	}
	return false
}

// selectAll selects every text in the area.
func (a *SelectionAreaWidget) selectAll() {
	for _, t := range a.texts {
		t.ed.SelectAll()
	}
	if len(a.texts) > 0 {
		first, last := a.texts[0], a.texts[len(a.texts)-1]
		a.anchor, a.anchorAt, a.focus, a.focusAt = first, 0, last, len(last.ed.Text)
		a.selLo, a.selEnd = 0, len(a.texts)
		a.spans = len(a.texts) > 1
		ggui.RepaintAll()
	}
}

// clear drops the selection of every text but keep. A text it drops one
// in is painted again with the frame, though the pointer reached another
// or none: a click in one paragraph clears the rest of a selection.
func (a *SelectionAreaWidget) clear(keep *RichTextWidget) bool {
	cleared := false
	start, stop := 0, len(a.texts)
	if a.selEnd > a.selLo {
		start = max(a.selLo, 0)
		stop = min(a.selEnd, len(a.texts))
	}
	for k := start; k < stop; k++ {
		t := a.texts[k]
		if t != keep && t.ed.HasSelection() {
			t.ed.MoveTo(t.ed.Caret, false)
			cleared = true
		}
	}
	if cleared {
		ggui.RepaintAll()
	}
	a.spans = false
	if keep == nil {
		a.selLo, a.selEnd = 0, 0
	}
	return cleared
}

const selectionAreaBVHThreshold = 32

func (a *SelectionAreaWidget) ensureSpatial() {
	n := len(a.texts)
	if a.spatialValid && a.spatial.Len() == n {
		return
	}
	boxes := a.spatial.Prepare(n)
	yOrd := true
	prevY0 := -1e308
	prevY1 := -1e308
	for i, t := range a.texts {
		rc := t.rect
		if rc.Empty() {
			boxes[i] = bvh.EmptyBox()
			yOrd = false
			continue
		}
		y0 := rc.Origin.Y
		y1 := y0 + rc.Size.H
		if !(y0 >= prevY0 && y1 >= prevY1) {
			yOrd = false
		}
		prevY0, prevY1 = y0, y1
		boxes[i] = bvh.Box{
			MinX: rc.Origin.X,
			MinY: y0,
			MaxX: rc.Origin.X + rc.Size.W,
			MaxY: y1,
		}
	}
	a.spatial.Finish()
	a.yOrdered = yOrd
	a.spatialValid = true
}

// textAt returns the text inside the area at the window point at, and the
// offset in it nearest at. Between texts it is the one level with at, or
// the one above it, at its end; above every text, the first, at its start.
func (a *SelectionAreaWidget) textAt(at ggui.Point) (*RichTextWidget, int) {
	n := len(a.texts)
	if n == 0 {
		return nil, 0
	}
	if n >= selectionAreaBVHThreshold {
		a.ensureSpatial()
		var hit *RichTextWidget
		a.spatial.QueryPoint(at.X, at.Y, 0, func(i int) bool {
			t := a.texts[i]
			if t.rect.Contains(at) {
				hit = t
				return false
			}
			return true
		})
		if hit != nil {
			return hit, hit.offsetAt(at)
		}
		if a.yOrdered {
			// Find first text whose bottom > at.Y (candidate for level).
			first := sort.Search(n, func(i int) bool {
				rc := a.texts[i].rect
				return rc.Origin.Y+rc.Size.H > at.Y
			})
			if first < n && a.texts[first].rect.Origin.Y <= at.Y {
				t := a.texts[first]
				return t, t.offsetAt(at)
			}
			// Find last text with Origin.Y <= at.Y.
			after := sort.Search(n, func(i int) bool {
				return a.texts[i].rect.Origin.Y > at.Y
			})
			if after > 0 {
				t := a.texts[after-1]
				return t, len(t.ed.Text)
			}
			return a.texts[0], 0
		}
	}
	var level, above *RichTextWidget
	for _, t := range a.texts {
		if t.rect.Contains(at) {
			return t, t.offsetAt(at)
		}
		if level == nil && at.Y >= t.rect.Origin.Y && at.Y < t.rect.Origin.Y+t.rect.Size.H {
			level = t
		}
		if t.rect.Origin.Y <= at.Y {
			above = t
		}
	}
	if level != nil {
		return level, level.offsetAt(at)
	}
	if above != nil {
		return above, len(above.ed.Text)
	}
	return a.texts[0], 0
}

// snapClusterEnd clamps i into s and advances past the end of the grapheme
// cluster containing i if i falls inside one.
func snapClusterEnd(s string, i int) int {
	if i <= 0 {
		return 0
	}
	if i >= len(s) {
		return len(s)
	}
	start := snapCluster(s, i)
	if start == i {
		return i
	}
	return grapheme.Next(s, start)
}

// Find selects the match of needle n places on, from 0, among the area's
// texts painted from the window's y top down, in paint order, and reports
// where it is painted, in window coordinates: a page's find, for a page
// whose rows are laid out only near the window. Case is ignored. ok is
// false, and the selection is left as it was, when there are no more than
// n matches. A widget set in a text is found by its span's Alt, and is
// selected whole: every match in the Alt counts, and each is the widget.
func (a *SelectionAreaWidget) Find(needle string, top float64, n int) (at ggui.Rect, ok bool) {
	if needle == "" || n < 0 {
		return ggui.Rect{}, false
	}
	matcher := textedit.CompileFold(needle)
	for idx, t := range a.texts {
		if t.rect.Origin.Y+t.rect.Size.H <= top {
			continue
		}
		text := t.copied(0, len(t.para.Text))
		for i := 0; ; {
			lo, hi := matcher.Index(text, i)
			if lo < 0 {
				break
			}
			if n > 0 {
				n--
				i = hi
				continue
			}
			lo, hi = t.uncopied(lo, hi)
			lo, hi = snapCluster(t.para.Text, lo), snapClusterEnd(t.para.Text, hi)
			a.clear(t)
			t.ed.MoveTo(lo, false)
			t.ed.MoveTo(hi, true)
			a.anchor, a.anchorAt, a.focus, a.focusAt = t, lo, t, hi
			a.selLo, a.selEnd = idx, idx+1
			ggui.RepaintAll()
			first := true
			t.para.Rects(lo, hi, t.rect.Size.W, t.alignment(), func(b ggui.Rect) {
				b.Origin = t.rect.Origin.Add(b.Origin)
				if first {
					at, first = b, false
				} else {
					at = at.Union(b)
				}
			})
			return at, true
		}
	}
	return ggui.Rect{}, false
}
