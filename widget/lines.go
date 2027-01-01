package widget

import (
	"image/color"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/textedit"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
)

// linesRetain is how many rows out of view a Lines keeps built: a row has
// no state of its own, so one that scrolls back in is as it was.
const linesRetain = 64

// LinesWidget shows a list of lines of text, a row each, and lets the
// reader select across them. Build one with Lines or LinesKeyed.
type LinesWidget[T any, K comparable] struct {
	widgetseal.Impl
	props property.Owner
	items ggui.Readable[[]T]
	key   func(int, T) K
	line  func(T) []TextSpan
	list  *EachWidget[T, K]

	style         ggui.TextStyle
	styleKey      ggui.EnvKey[ggui.TextStyle]
	styleFallback ggui.TextStyle
	wrap          property.Value[bool]

	// What the last Layout found.
	env      ggui.Env
	own      ggui.TextStyle // the rows' style, before what they inherit
	wrapped  bool
	pitch    float64 // a row of one line's height
	count    int
	widest   float64 // the widest row laid out so far, unwrapped
	last     K       // the key of the last line, by which the next items are known for the same list
	selColor color.Color
	probe    RichTextWidget // one line, laid out for its height

	// The rows in view, top down, as painted; painting gathers the next
	// frame's.
	rows, painting []*lineRow[T, K]

	// The selection runs from the anchor, where it began, to the focus,
	// where it ends: each a line and an offset in its text. It is kept by
	// line, so that it holds through lines no row is built for.
	anchor, focus linePos[K]
	selected      bool
	dragging      bool // a drag moves the focus: not after a double click
	clicks        textedit.Clicks
}

// linePos is a place in a Lines: an offset in the text of the line at
// index, which had key when the place was taken.
type linePos[K comparable] struct {
	index, at int
	key       K
}

// Lines shows items as lines of text, one row each, in the inherited text
// style: line returns the spans of an item's line, so a line can have a
// dim time in front of it or be colored by its level. Inside a Scroll only
// the lines in view are built, laid out and painted, as with
// EachWidget.ItemExtent, so a log of a hundred thousand lines costs what
// its window does.
//
// The reader selects text as in one Selectable paragraph: a drag selects
// from where it began, across lines, a double click a word, a triple click
// the line, and a Shift-click extends the selection to where it lands,
// which reaches from one end of a long list to the other with a scroll
// between. Once a click has focused it ⌘A or Ctrl+A selects every line,
// ⌘C or Ctrl+C copies the selection, its lines a line apart, and Escape
// clears it. The selection is kept by line and offset, so it holds, and
// copies whole, through lines scrolled out of view.
//
// A line is not wrapped: the widget is as wide as the widest line it has
// laid out, for a horizontal Scroll to pan, and every row is as high as a
// line of the lines' style, with a span set larger cut to it. Wrap wraps
// lines instead, and a row is then as high as its text.
//
// The widget takes the width it is given, so a press beside a short line
// lands in it; in a horizontal Scroll, where it is given none, it is as
// wide as its widest line.
//
// Scrolling costs what the window holds. A change to items costs a pass
// over them besides, as it does an EachKeyed, which reads every key: a log
// that takes lines many times a second is better given them a batch at a
// time.
//
//	logs := widget.Lines(m.Output, func(l Entry) []widget.TextSpan {
//		return []widget.TextSpan{
//			widget.Span(l.Time.Format("15:04:05 ")).Color(theme.MutedFg),
//			widget.Span(l.Text),
//		}
//	})
//	widget.Scroll(logs).FollowEnd().Gutter()
//
// Lines are known by their position: a selection stays on the positions it
// covers when the items change. LinesKeyed keeps it on the lines.
func Lines[T any](items ggui.Readable[[]T], line func(T) []TextSpan) *LinesWidget[T, int] {
	property.Require(items, "Lines")
	return lines(items, func(i int, _ T) int { return i }, line,
		Each(items, func(_ int, it EachItem[T]) ggui.Widget { return nil }))
}

// LinesKeyed is Lines for items with a unique key each, as EachKeyed is
// Each: a selection stays on the lines it was made in as others are added
// or dropped around them, which a log that keeps only its last lines does
// with every line it takes. The selection is cleared when a line at either
// end of it is gone.
func LinesKeyed[T any, K comparable](items ggui.Readable[[]T], key func(T) K, line func(T) []TextSpan) *LinesWidget[T, K] {
	property.Require(items, "Lines")
	return lines(items, func(_ int, v T) K { return key(v) }, line,
		each(items, func(_ int, v T) K { return key(v) }, func(ggui.Build, K, *ggui.StateValue[T], *ggui.StateValue[int]) ggui.Widget { return nil }))
}

func lines[T any, K comparable](items ggui.Readable[[]T], key func(int, T) K, line func(T) []TextSpan, list *EachWidget[T, K]) *LinesWidget[T, K] {
	property.Require(items, "Lines")
	w := &LinesWidget[T, K]{items: items, key: key, line: line, list: list}
	list.build = func(_ ggui.Build, _ K, item *ggui.StateValue[T], pos *ggui.StateValue[int]) ggui.Widget {
		return &lineRow[T, K]{host: w, item: EachItem[T]{Value: item, Index: pos}}
	}
	// A line reads as text, not as an item of a list of thousands.
	list.Unlisted().setRetain(linesRetain)
	return w
}

// Style merges ts onto the lines' style; a span's own style goes on top.
func (w *LinesWidget[T, K]) Style(ts ggui.TextStyle) *LinesWidget[T, K] {
	defer property.Watch(&w.props, &w.style)()
	w.style = w.style.Merge(ts)
	return w
}

// StyleKey selects an inherited text style for the lines, merged below
// Style, as TextWidget.StyleKey does. An optional fallback is used when
// the environment has no value for key.
func (w *LinesWidget[T, K]) StyleKey(key ggui.EnvKey[ggui.TextStyle], fallback ...ggui.TextStyle) *LinesWidget[T, K] {
	defer property.Watch(&w.props, &w.styleKey)()
	defer property.Watch(&w.props, &w.styleFallback)()
	w.styleKey = key
	w.styleFallback = ggui.TextStyle{}
	if len(fallback) > 0 {
		w.styleFallback = fallback[0]
	}
	return w
}

// Wrap, when wrap is set, wraps a line wider than the space the widget
// gets onto as many rows as it takes, rather than leaving it to a
// horizontal Scroll. Lines then differ in height, and those out of view
// are placed as EachWidget.EstimatedExtent places rows: a line high until
// laid out. It replaces any reader BindWrap gave.
func (w *LinesWidget[T, K]) Wrap(wrap bool) *LinesWidget[T, K] {
	if w.wrap.Set(wrap) {
		w.props.Changed()
	}
	return w
}

// BindWrap follows r for whether lines wrap; see Wrap.
func (w *LinesWidget[T, K]) BindWrap(r ggui.Readable[bool]) *LinesWidget[T, K] {
	if w.wrap.Bind(r, "BindWrap") {
		w.props.Changed()
	}
	return w
}

// Len returns the number of lines the widget currently holds.
func (w *LinesWidget[T, K]) Len() int { return w.list.Len() }

// HasSelection reports whether any text is selected.
func (w *LinesWidget[T, K]) HasSelection() bool {
	return w.selected && (w.anchor.index != w.focus.index || w.anchor.at != w.focus.at)
}

// SelectedText returns the selected text, its lines a line apart: what
// ⌘C or Ctrl+C copies.
func (w *LinesWidget[T, K]) SelectedText() string {
	if !w.HasSelection() {
		return ""
	}
	// The items may have changed since the last layout found the lines
	// the selection is on.
	items := reactive.Peek(w.items)
	if !w.sync(items) || !w.HasSelection() {
		return ""
	}
	lo, hi := w.ends()
	var sb strings.Builder
	for i := lo.index; i <= hi.index && i < len(items); i++ {
		s := w.text(items[i])
		from, to := 0, len(s)
		if i == lo.index {
			from = runeStart(s, lo.at)
		}
		if i == hi.index {
			to = max(runeStart(s, hi.at), from)
		}
		if i > lo.index {
			sb.WriteByte('\n')
		}
		sb.WriteString(s[from:to])
	}
	return sb.String()
}

// SelectAll selects every line, in view or not.
func (w *LinesWidget[T, K]) SelectAll() {
	items := reactive.Peek(w.items)
	if len(items) == 0 {
		return
	}
	last := len(items) - 1
	w.anchor = linePos[K]{index: 0, at: 0, key: w.key(0, items[0])}
	w.focus = linePos[K]{index: last, at: len(w.text(items[last])), key: w.key(last, items[last])}
	w.selected, w.dragging = true, false
	w.changed()
}

// ClearSelection drops the selection.
func (w *LinesWidget[T, K]) ClearSelection() {
	if !w.selected {
		return
	}
	w.selected, w.dragging = false, false
	w.changed()
}

// changed shows a selection changed from code, where no input asks for a
// frame: a handler's own change is shown by ggui.RepaintAll alone, which
// paints the rows again without laying them out.
func (w *LinesWidget[T, K]) changed() {
	ggui.RepaintAll()
	w.props.Changed()
}

// text is the text of item's line: its spans', run together.
func (w *LinesWidget[T, K]) text(item T) string {
	spans := w.line(item)
	if len(spans) == 1 {
		return spans[0].text
	}
	var sb strings.Builder
	for _, sp := range spans {
		sb.WriteString(sp.text)
	}
	return sb.String()
}

// ends returns the selection's ends in the order the lines read.
func (w *LinesWidget[T, K]) ends() (lo, hi linePos[K]) {
	lo, hi = w.anchor, w.focus
	if hi.index < lo.index || hi.index == lo.index && hi.at < lo.at {
		lo, hi = hi, lo
	}
	return lo, hi
}

// selectionIn returns what of line i, whose text is s, is selected, and
// whether the selection goes on into the line after it.
func (w *LinesWidget[T, K]) selectionIn(i int, s string) (from, to int, on bool, ok bool) {
	if !w.HasSelection() {
		return 0, 0, false, false
	}
	lo, hi := w.ends()
	if i < lo.index || i > hi.index {
		return 0, 0, false, false
	}
	from, to = 0, len(s)
	if i == lo.index {
		from = runeStart(s, lo.at)
	}
	if i == hi.index {
		to = max(runeStart(s, hi.at), from)
	}
	return from, to, i < hi.index, true
}

// locate finds the line p was taken in among items, which changed since:
// where it was, else above, where a list that drops its first lines has
// moved it, else below. It reports whether the line is still there.
func (w *LinesWidget[T, K]) locate(p *linePos[K], items []T) bool {
	if p.index < len(items) && w.key(p.index, items[p.index]) == p.key {
		return true
	}
	for i := min(p.index, len(items)) - 1; i >= 0; i-- {
		if w.key(i, items[i]) == p.key {
			p.index = i
			return true
		}
	}
	for i := p.index + 1; i < len(items); i++ {
		if w.key(i, items[i]) == p.key {
			p.index = i
			return true
		}
	}
	return false
}

// sync finds the lines the selection is on among items, which may have
// changed since it was made, and drops it when a line at either end of it
// is gone. It reports whether there is still a selection.
func (w *LinesWidget[T, K]) sync(items []T) bool {
	if w.selected && !(w.locate(&w.anchor, items) && w.locate(&w.focus, items)) {
		w.selected, w.dragging = false, false
	}
	return w.selected
}

// runeStart is at, an offset taken in a line's text as it was, as an
// offset in s, the text as it is: within it, and not inside a character.
func runeStart(s string, at int) int {
	at = min(max(at, 0), len(s))
	for at > 0 && at < len(s) && !utf8.RuneStart(s[at]) {
		at--
	}
	return at
}

// Layout implements Widget.
func (w *LinesWidget[T, K]) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer w.props.Layout().EndLayout()
	w.env = env
	items := reactive.Get(w.items)
	w.sync(items)

	base, ok := env.Get(w.styleKey)
	if !ok {
		base = w.styleFallback
	}
	own := base.Merge(w.style)
	wrap := w.wrap.Get()
	w.selColor = env.EditorStyle().Selection

	// A row is as high as a line of the style is, whatever it holds: an
	// empty line too.
	if len(w.probe.cur) == 0 {
		w.probe.spans.Set([]TextSpan{Span("M")})
	}
	w.probe.style = own
	pitch := w.probe.Layout(ggui.Constraints{MaxW: ggui.Unbounded, MaxH: ggui.Unbounded}, env).H

	if pitch != w.pitch || wrap != w.wrapped || !w.continues(items) {
		w.widest = 0
	}
	w.own, w.wrapped, w.pitch, w.count = own, wrap, pitch, len(items)
	if n := len(items); n > 0 {
		w.last = w.key(n-1, items[n-1])
	}
	if wrap {
		w.list.setItemExtent(0).setEstimatedExtent(pitch)
	} else {
		w.list.setItemExtent(pitch)
	}
	size := w.list.Layout(c, env)
	if !wrap {
		// As wide as the widest line seen, not the widest in view: a
		// horizontal Scroll's reach then grows as lines are met and does
		// not shrink as they leave.
		w.widest = max(w.widest, size.W)
		size.W = w.widest
	}
	// It takes the width it is given, where that is bounded, so that a
	// press beside a short line lands in the lines. In a horizontal
	// Scroll it is as wide as its lines and no wider: what is around it
	// there, a Padding say, would otherwise always be past the window.
	if !math.IsInf(c.MaxW, 1) {
		size.W = c.MaxW
	}
	return c.Constrain(size)
}

// continues reports whether items are the list last laid out, with lines
// added or dropped: the line that was last is still among them. Another
// list altogether, a log put in another's place, starts its width over.
func (w *LinesWidget[T, K]) continues(items []T) bool {
	if w.count == 0 {
		return true
	}
	for i := len(items) - 1; i >= 0; i-- {
		if w.key(i, items[i]) == w.last {
			return true
		}
	}
	return false
}

// Paint implements Widget.
//
// A frame painted in part paints inert, around what changed, and keeps the
// rows the last whole frame found, as it keeps that frame's hit regions.
func (w *LinesWidget[T, K]) Paint(dst *ggui.Canvas, r ggui.Rect) {
	if !dst.TakesInput() {
		dst.Paint(w.list, r)
		return
	}
	dst.HitPointer(r, w)
	dst.HitKey(r, w)
	dst.HitCursor(r, ggui.CursorShapeText)
	w.painting = w.painting[:0]
	dst.Paint(w.list, r)
	w.rows, w.painting = w.painting, w.rows
	clear(w.painting)
}

// posAt returns the place in the lines nearest the window point at, among
// the rows in view: above them the first one's start, below them the last
// one's end.
func (w *LinesWidget[T, K]) posAt(at ggui.Point) (linePos[K], bool) {
	if len(w.rows) == 0 {
		return linePos[K]{}, false
	}
	for _, r := range w.rows {
		if at.Y >= r.rect.Origin.Y+r.rect.Size.H {
			continue
		}
		if at.Y < r.rect.Origin.Y {
			return r.pos(0), true
		}
		return r.pos(r.text.offsetAt(at)), true
	}
	last := w.rows[len(w.rows)-1]
	return last.pos(len(last.text.ed.Text)), true
}

// rowAt returns the row in view the window point at is level with, or the
// nearest one.
func (w *LinesWidget[T, K]) rowAt(at ggui.Point) *lineRow[T, K] {
	for _, r := range w.rows {
		if at.Y < r.rect.Origin.Y+r.rect.Size.H {
			return r
		}
	}
	if len(w.rows) == 0 {
		return nil
	}
	return w.rows[len(w.rows)-1]
}

// HandlePointer implements PointerHandler: a press places the selection's
// start, a drag extends it, and repeated clicks select a word, then the
// line.
func (w *LinesWidget[T, K]) HandlePointer(ev ggui.PointerEvent) bool {
	switch ev.Kind {
	case ggui.PointerDown:
		if ev.Button != ggui.MouseButtonLeft {
			return false
		}
		r := w.rowAt(ev.Pos)
		if r == nil {
			return false
		}
		if ev.Mods.Shift && w.selected {
			w.focus, _ = w.posAt(ev.Pos)
			w.dragging = true
			ggui.RepaintAll()
			return true
		}
		// The row's own editor finds the word or the line a repeated
		// click selects; the selection it makes is then the widget's.
		ed := &r.text.ed
		w.clicks.Press(ed, ggui.ClockTime(), ev.Pos, r.text.offsetAt, false)
		w.anchor, w.focus = r.pos(ed.Anchor), r.pos(ed.Caret)
		w.selected, w.dragging = true, ed.Anchor == ed.Caret
		ggui.RepaintAll()
		return true
	case ggui.PointerDrag:
		if !w.selected || !w.dragging {
			ggui.NoRepaint()
			return true
		}
		if p, ok := w.posAt(ev.Pos); ok && p != w.focus {
			w.focus = p
			ggui.RepaintAll()
		} else {
			ggui.NoRepaint()
		}
		w.follow(ev.Pos)
		return true
	case ggui.PointerCancel:
		w.clicks = textedit.Clicks{}
		fallthrough
	case ggui.PointerUp:
		w.dragging = false
		ggui.NoRepaint()
		return true
	case ggui.PointerTap, ggui.PointerMove, ggui.PointerEnter, ggui.PointerExit:
		ggui.NoRepaint()
		return true
	}
	return false
}

// Adopt implements ggui.Adopter: lines rebuilt in the place of others
// keep their selection, which is found again among the items as they now
// are, and the width they had come to.
func (w *LinesWidget[T, K]) Adopt(prev any) {
	p, ok := prev.(*LinesWidget[T, K])
	if !ok || p == w {
		return
	}
	w.anchor, w.focus, w.selected, w.dragging = p.anchor, p.focus, p.selected, p.dragging
	w.clicks = p.clicks
	w.widest, w.count, w.last, w.pitch, w.wrapped = p.widest, p.count, p.last, p.pitch, p.wrapped
}

// follow scrolls the Scroll the lines are in by a line when a drag has
// gone past its window, above or below, so the selection can run on into
// lines that were out of view.
func (w *LinesWidget[T, K]) follow(at ggui.Point) {
	port := scrollPortAlong(w.env, false)
	if port == nil {
		return
	}
	top, bottom := port.rect.Origin.Y, port.rect.Origin.Y+port.rect.Size.H
	switch {
	case at.Y < top:
		port.scrollTo(port.position() - w.pitch)
	case at.Y > bottom:
		port.scrollTo(port.position() + w.pitch)
	}
}

// CaptureTouchDrag implements TouchDragCapturer: a touch drag that began
// on the lines selects rather than scrolls.
func (w *LinesWidget[T, K]) CaptureTouchDrag() bool { return true }

// CaptureDrag implements ggui.DragCapturer: a selection dragged in lines
// inside a drag source selects rather than drags the source.
func (w *LinesWidget[T, K]) CaptureDrag() bool { return true }

// TabStop implements TabStopper: the lines are focused by a click, never
// by Tab, as Selectable text is.
func (w *LinesWidget[T, K]) TabStop() bool { return false }

// ConsumesKey implements KeyConsumer: Escape clears a selection; with
// nothing selected it passes on.
func (w *LinesWidget[T, K]) ConsumesKey(ev ggui.KeyEvent) bool {
	return ev.Kind == ggui.KeyPress && ev.Key == ggui.KeyEscape && w.HasSelection()
}

// ClaimsChord implements ChordClaimer: select-all and copy stay with the
// focused lines, ahead of a shortcut on the same chord.
func (w *LinesWidget[T, K]) ClaimsChord(ev ggui.KeyEvent) bool {
	return ev.Kind == ggui.KeyPress && ev.Mods.Cmd() && (ev.Key == ggui.KeyA || ev.Key == ggui.KeyC)
}

// HandleKey implements KeyHandler.
func (w *LinesWidget[T, K]) HandleKey(ev ggui.KeyEvent) {
	if ev.Kind != ggui.KeyPress {
		return
	}
	switch ev.Key {
	case ggui.KeyA:
		if ev.Mods.Cmd() {
			w.SelectAll()
		}
	case ggui.KeyC:
		if ev.Mods.Cmd() && w.HasSelection() {
			ggui.CurrentClipboard().Write(w.SelectedText())
		}
	case ggui.KeyEscape:
		w.ClearSelection()
	}
}

// lineRow is one line of a Lines: its spans as a paragraph, with what of
// it is selected drawn behind.
type lineRow[T any, K comparable] struct {
	widgetseal.Impl
	host  *LinesWidget[T, K]
	item  EachItem[T]
	text  RichTextWidget
	index int
	key   K
	rect  ggui.Rect
	// over is a row its text is taller than, which is then cut to it; clip
	// is the Canvas that does, kept from frame to frame.
	over bool
	clip ggui.Canvas
}

// pos is the offset at of the row's line as a place in the lines.
func (r *lineRow[T, K]) pos(at int) linePos[K] {
	return linePos[K]{index: r.index, at: at, key: r.key}
}

// Layout implements Widget.
func (r *lineRow[T, K]) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	h := r.host
	v := reactive.Get(r.item.Value)
	r.index = reactive.Get(r.item.Index)
	r.key = h.key(r.index, v)
	r.text.spans.Set(h.line(v))
	r.text.style, r.text.wrap = h.own, h.wrapped
	size := r.text.Layout(c, env)
	size = c.Constrain(ggui.Sz(size.W, max(size.H, h.pitch)))
	r.over = r.text.para.Size.H > size.H
	return size
}

// Paint implements Widget.
func (r *lineRow[T, K]) Paint(dst *ggui.Canvas, rc ggui.Rect) {
	r.rect = rc
	h := r.host
	if dst.TakesInput() {
		h.painting = append(h.painting, r)
	}
	if r.over {
		// One line high, whatever a span's size makes of it: the text
		// does not run on over the line below.
		dst = dst.ClipReusing(&r.clip, rc)
	}
	if dst != nil && dst.Image != nil {
		r.paintSelection(dst, rc)
	}
	dst.Paint(&r.text, rc)
}

// paintSelection fills what of the row is selected, and a sliver past its
// end when the selection goes on into the next line: an empty line in a
// selection then shows as part of it.
func (r *lineRow[T, K]) paintSelection(dst *ggui.Canvas, rc ggui.Rect) {
	h := r.host
	p := &r.text.para
	from, to, on, ok := h.selectionIn(r.index, p.Text)
	if !ok {
		return
	}
	align := r.text.alignment()
	p.Rects(from, to, rc.Size.W, align, func(b ggui.Rect) {
		dst.FillRect(ggui.Rct(rc.Origin.Add(b.Origin), b.Size), h.selColor)
	})
	if !on {
		return
	}
	// The line break is selected with the line.
	x, y, height := 0.0, 0.0, h.pitch
	if n := len(p.Lines); n > 0 {
		ln := &p.Lines[n-1]
		x, y, height = p.LineX(n-1, rc.Size.W, align)+ln.Width, ln.Baseline-ln.Ascent, ln.Ascent+ln.Descent
	}
	dst.FillRect(ggui.Rct(rc.Origin.Add(ggui.Pt(x, y)), ggui.Sz(h.pitch/3, height)), h.selColor)
}
