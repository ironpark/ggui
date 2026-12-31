package widget

import (
	"image"
	"image/color"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/grapheme"
	"github.com/ironpark/ggui/internal/paragraph"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/textedit"
	"github.com/ironpark/ggui/internal/textlayout"
	"github.com/ironpark/ggui/internal/third_party/text"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/internal/xutil"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/widget/internal/editlayout"
)

// TextInputWidget is a text editor bound to a StateValue[string]: typing writes
// the signal, and writing the signal updates the text. Build one with
// TextInput. It is one line that scrolls sideways until Multiline makes it
// wrap and grow. It draws only the text, selection and caret; ui.TextField
// adds the themed box around it.
//
// Text comes in through the platform IME (a patched copy of Ebitengine's
// exp/textinput, in internal/platform/ime), so composed
// scripts such as Korean and Japanese work, with the composition shown
// underlined in place. Keys: arrows (with Shift to select, Alt or Ctrl to
// jump words, ⌘ on macOS to reach the ends), Home and End, Backspace and
// Delete (Alt or Ctrl by word, ⌘ to the line ends), ⌘/Ctrl+A, C, X and V,
// Enter for OnSubmit. Double-click selects a
// word, triple-click the line up to its break, dragging selects a range. A Multiline
// editor adds Up and Down, Home and End within the line, Enter for a line
// break and ⌘/Ctrl+Enter for OnSubmit.
type TextInputWidget struct {
	widgetseal.Impl
	props property.Owner

	// inter carries the identity, name and disabled state every
	// control shares. The editor drives focus itself rather than through
	// Keyboard: a caret and an IME session are not a press.
	inter ggui.Interactive

	value             ggui.Binding[string]
	placeholder       property.Value[string]
	style             ggui.TextStyle
	password          bool
	multiline         bool
	obsStarted        bool
	noWrap            bool
	minLines          int
	minWidth          float64
	onSubmit          func(string)
	onCommit          func(string)
	onBlur            func(string)
	onChange          func(string)
	onKey             func(ggui.KeyEvent) bool
	claims            func(ggui.KeyEvent) bool
	onPasteImage      func(png []byte) bool
	onDescribe        func(*ggui.SemanticsNode)
	onAction          func(ggui.SemanticsAction) bool
	filter            func(string) string
	passUsed          bool
	inheritedDisabled bool

	ed textedit.Editor

	ime         ggui.IME
	imeFor      *imeOwner // the editor ime serves, which Adopt hands on
	composition string
	compCaret   int // caret inside composition, in bytes
	imeStart    int // the byte range of ed.Text the IME was told about
	imeEnd      int
	imeReplaced bool // true while ed's selection holds a pending ReplaceComposition span
	imeErr      error

	scroll          float64 // how far the text is shifted left, or up when multiline, to show the caret
	scrollX         float64 // horizontal scroll offset when multiline with NoWrap
	freeScroll      bool    // true after wheel/thumb scroll until caret or text changes
	scrollText      string  // last rendered text seen by paintLines
	scrollCaret     int     // last caret byte offset seen by paintLines
	contentH        float64 // last painted multiline content height
	contentW        float64 // max width of visible lines when multiline with NoWrap
	thumbHit        ggui.Rect
	thumbID         any
	thumbHovered    bool
	thumbDragging   bool
	thumbDragStart  float64
	thumbDragOffset float64
	width           float64 // the wrap width from the last Layout, when multiline
	blink           time.Time
	caretLayer      uint64 // the compositor's layer for the caret's blink, once asked
	winBlurred      bool   // tracks OS window blur to restart caret blink on focus return
	clicks          textedit.Clicks
	oneLines        [2]oneLineText // the text and the text being composed, as one line shows them
	plainLine       oneLineText    // a text with no line break, which is its own line

	// layout caches the wraps of the texts last asked for, which layout,
	// paint, the caret's blink and hit testing all ask for again, and each
	// hard line's wrap and visual layout by its text, so that an edit lays
	// out again only the lines it changed; see editlayout.
	layout    editlayout.Cache
	lang      string           // the Env's language, which right-to-left text is shaped in
	pieceOp   text.DrawOptions // reused by paragraph.Draw
	drawOp    text.DrawOptions // reused by Paint and paintLines
	pieceClip ggui.Canvas      // reused by drawText per colored piece
	// described caches what runs last measured for the screen reader, and
	// holds what it last handed out, moved to where the editor is.
	described struct {
		key                  runsKey
		rev                  uint64
		measured, spare, out []ggui.TextRun
	}
	// composed caches the text with the composition in it, which every
	// paint, tick and EditingState asks for while the IME composes: built
	// again only when the text, the selection or the composition change,
	// not copied each time.
	composed struct {
		text, composition string
		lo, hi            int
		out               string
	}

	// env is the last Layout's: an edit that changes the editor's height,
	// or a write to its binding, tells ggui.Invalidate about it, and the
	// Cached above the editor measures it again.
	env      ggui.Env
	resolved ggui.TextStyle
	// colors colours stretches of the text shown; see Colors. pieces is
	// the scratch colorPieces cuts a line into, and pieceColors the same as
	// the text engine takes them.
	colors      func(text string) []TextColor
	atoms       *atomSet // the atoms of the text, and the binding under value; see Atoms
	pieces      []TextColor
	pieceColors []text.GlyphColor
	muted       color.Color
	selection   color.Color
	rect        ggui.Rect       // where it was last painted, in logical pixels
	scale       float64         // the Canvas scale at that paint
	caretBounds image.Rectangle // the caret in logical pixels, for the IME
	caretRect   ggui.Rect       // the caret's visible rectangle from the last Paint, in window coordinates
}

// TextInput creates an editor bound to value.
func TextInput(value ggui.Binding[string]) *TextInputWidget {
	t := &TextInputWidget{value: value, minWidth: 120}
	t.inter.Role = ggui.RoleTextField
	t.inter.AutoKey()
	// The IME edits whichever editor owns it now: one rebuilt over this
	// one takes it over, with what it composes (Adopt).
	o := &imeOwner{t: t}
	t.imeFor = o
	t.ime = ggui.NewIME(ggui.IMEHandler{
		Session:            func() (image.Rectangle, string, string) { return o.t.imeSession() },
		Composition:        func(text string, caret int) { o.t.imeComposition(text, caret) },
		ReplaceComposition: func(before, text, after string, caret int) { o.t.imeReplaceComposition(before, text, after, caret) },
		Commit:             func(text string) { o.t.imeCommit(text) },
		Replace:            func(before, text, after string) { o.t.imeReplace(before, text, after) },
		CancelComposition:  func() { o.t.imeCancelComposition() },
		End:                func() { o.t.inter.Focused = false },
	})
	t.layout.Face = func() text.Face { return t.face(t.measureScale()) }
	t.layout.Style = func() paragraph.Style { return t.bidiStyle() }
	t.ed.Now = ggui.ClockTime // Probe.Advance reaches typing coalesced into one undo
	t.ed.SetText(reactive.Peek(value))
	t.ed.MoveTo(len(t.ed.Text), false)
	if reactive.CurrentOwner() != nil {
		t.obsStarted = true
		reactive.Observe(t.syncFromBinding)
	}
	return t
}

func (t *TextInputWidget) syncFromBinding() {
	v := reactive.Get(t.value)
	if v == t.ed.Text {
		return
	}
	t.cancelForBinding(v)
	t.applyBinding(v)
	ggui.Invalidate(t.env)
	t.rebaseIME()
}

// BindDisabled follows r for Disabled without a rebuild. Like every other
// control the editor reads r through Sync in Layout and Paint: Disabled
// changes colour and whether input is accepted, both settled in Paint, so
// nothing has to be measured again.
func (t *TextInputWidget) BindDisabled(r ggui.Readable[bool]) *TextInputWidget {
	t.inter.BindInert(r)
	return t
}

// Disabled shows the text in the muted color and takes no input while v
// is true.
func (t *TextInputWidget) Disabled(v bool) *TextInputWidget {
	t.inter.SetInert(v)
	return t
}

// Placeholder sets the muted text shown while the value is empty.
func (t *TextInputWidget) Placeholder(s string) *TextInputWidget {
	property.Set(&t.props, &t.placeholder, s)
	return t
}

// BindPlaceholder follows r for Placeholder without a rebuild.
func (t *TextInputWidget) BindPlaceholder(r ggui.Readable[string]) *TextInputWidget {
	property.Bind(&t.props, &t.placeholder, r, "BindPlaceholder")
	return t
}

// Name names the field for Probe.Find and the inspector; the placeholder
// serves until one is set.
func (t *TextInputWidget) Name(s string) *TextInputWidget { t.inter.SetName(s); return t }

// SetName sets the explicit accessible name, for containers such as Field.
func (t *TextInputWidget) SetName(s string) { t.inter.SetName(s) }

// HasName reports whether an explicit name was set or bound.
func (t *TextInputWidget) HasName() bool { return t.inter.HasName() }

// SemanticName returns the resolved explicit name without placeholder fallback.
func (t *TextInputWidget) SemanticName() string { return t.inter.SemanticName() }

// HitID implements ggui.Identified.
func (t *TextInputWidget) HitID() any { return t.inter.HitID() }

// BindName binds the field's name to r; see Interactive.BindName.
func (t *TextInputWidget) BindName(r ggui.Readable[string]) *TextInputWidget {
	t.inter.BindName(r)
	return t
}

// IsDisabled reports the effective state, including InputDisabledKey inherited at
// the most recent Layout. It does not subscribe to the disabled binding.
func (t *TextInputWidget) IsDisabled() bool { return t.inter.IsInert() || t.inheritedDisabled }

// Key gives the editor an identity, so a rebuilt one that also moved keeps
// its caret and focus. Without one the keyed component it was built in
// identifies it, else its Rect.
func (t *TextInputWidget) Key(k any) *TextInputWidget { t.inter.SetKey(k); return t }

// TextColor colours the bytes [Start, End) of the text an editor shows.
// Color may be one the environment resolves, as a theme's.
type TextColor struct {
	Start, End int
	Color      color.Color
}

// Colors colours stretches of the text as fn says, asked with the text
// shown, the IME's composition in it, each time it is drawn, so it should
// be cheap or remember its last answer; the rest has the style's colour.
// Stretches are in order and do not overlap. A password keeps the one
// colour. An atom has the colour Atoms gives it.
func (t *TextInputWidget) Colors(fn func(text string) []TextColor) *TextInputWidget {
	t.colors = fn
	return t
}

// Password masks every rune with a bullet.
func (t *TextInputWidget) Password() *TextInputWidget {
	t.password = true
	if t.atoms != nil { // a password has none, whichever was called first
		t.value, t.atoms = t.atoms.inner, nil
		v := reactive.Peek(t.value)
		t.ed.SetText(v)
		t.ed.MoveTo(len(v), false)
	}
	return t
}

// Style merges ts onto the widget's own text style.
func (t *TextInputWidget) Style(ts ggui.TextStyle) *TextInputWidget {
	defer property.Watch(&t.props, &t.style)()
	t.style = t.style.Merge(ts)
	return t
}

// MinWidth sets the width the editor asks for when its parent leaves the
// width to it; it fills a bounded width.
func (t *TextInputWidget) MinWidth(w float64) *TextInputWidget {
	defer property.Watch(&t.props, &t.minWidth)()
	t.minWidth = w
	return t
}

// Multiline wraps the text at the editor's width and grows it by the line,
// starting at three lines tall; see Lines. Enter inserts a line break and
// ⌘/Ctrl+Enter submits.
func (t *TextInputWidget) Multiline() *TextInputWidget {
	t.multiline = true
	if t.minLines == 0 {
		t.minLines = 3
	}
	return t
}

// NoWrap makes the editor Multiline with each line as long as it runs,
// broken only where the text breaks it, as a code editor's are. Nothing is
// measured to find the lines, so a long text stays cheap to edit.
func (t *TextInputWidget) NoWrap() *TextInputWidget {
	defer property.Watch(&t.props, &t.noWrap)()
	t.noWrap = true
	return t.Multiline()
}

// Replace puts s in place of the selection, as typing or a paste does: it
// is one step of the undo history and reaches the binding and OnChange.
// It lets a caller build commands of its own, such as an Enter that
// indents the new line.
func (t *TextInputWidget) Replace(s string) {
	if t.IsDisabled() {
		return
	}
	t.syncBeforeEdit()
	t.ime.Confirm()
	if t.replace(t.in(s)) {
		t.commit()
	}
	t.rebaseIME()
}

// Lines sets the fewest lines a Multiline editor is tall, and makes the
// editor Multiline.
func (t *TextInputWidget) Lines(n int) *TextInputWidget {
	defer property.Watch(&t.props, &t.minLines)()
	defer property.Watch(&t.props, &t.multiline)()
	t.multiline, t.minLines = true, max(n, 1)
	return t
}

// OnSubmit fires with the value when Enter is pressed.
func (t *TextInputWidget) OnSubmit(fn func(string)) *TextInputWidget { t.onSubmit = fn; return t }

// OnCommit fires with the value when the editor loses focus or submits,
// for work too costly to do on every keystroke.
func (t *TextInputWidget) OnCommit(fn func(string)) *TextInputWidget { t.onCommit = fn; return t }

// OnBlur fires with the value when the editor loses focus. Unlike OnCommit,
// it does not fire on Enter submit.
func (t *TextInputWidget) OnBlur(fn func(string)) *TextInputWidget { t.onBlur = fn; return t }

// committer is the binding's way to hold an edit back, where it has one.
func (t *TextInputWidget) committer() (ggui.Committer, bool) {
	value := t.value
	if t.atoms != nil {
		value = t.atoms.inner
	}
	c, ok := value.(ggui.Committer)
	return c, ok
}

func (t *TextInputWidget) committed() {
	if c, ok := t.committer(); ok {
		c.Commit()
	}
	if t.onCommit != nil {
		t.onCommit(t.out(t.ed.Text))
	}
}

// OnChange fires with the value after every edit, after the signal is set.
func (t *TextInputWidget) OnChange(fn func(string)) *TextInputWidget { t.onChange = fn; return t }

// OnKey handles a key press before editor commands when no IME composition is
// active. Return true to consume it. Focus, text and IME events stay with the
// editor. This lets searchable lists use Up, Down and Enter without replacing
// the editor's platform input driver.
func (t *TextInputWidget) OnKey(fn func(ggui.KeyEvent) bool) *TextInputWidget { t.onKey = fn; return t }

// ClaimKeys keeps the keys fn reports with the editor while it has the
// focus, ahead of what the runtime does with them first: Tab moving the
// focus, a shortcut or a menu action on the same chord. They reach OnKey,
// then the editor. fn is asked at each press, so it can claim a key only
// while it means something, as Tab while a completion list shows.
func (t *TextInputWidget) ClaimKeys(fn func(ggui.KeyEvent) bool) *TextInputWidget {
	t.claims = fn
	return t
}

// OnPasteImage takes a paste of a clipboard that holds an image and no
// text, as a screenshot leaves it: fn gets the image as PNG and reports
// whether it took it. The editor holds text alone, so without it such a
// paste pastes nothing.
func (t *TextInputWidget) OnPasteImage(fn func(png []byte) bool) *TextInputWidget {
	t.onPasteImage = fn
	return t
}

// OnDescribe lets a control built around the editor say what it is: fn
// amends the node the editor describes, which already carries its text,
// caret and character positions. A number field makes it a spin button with
// a range and the actions that step it; OnAction then carries those out.
// The editor stays the element, so its focus, input and text interface are
// the control's without anything forwarding them.
func (t *TextInputWidget) OnDescribe(fn func(*ggui.SemanticsNode)) *TextInputWidget {
	t.onDescribe = fn
	return t
}

// OnAction gives fn the first say on an action an assistive technology aims
// at the editor: one it returns true for is done, and any other the editor
// carries out as it would without it. It is not called while the editor is
// disabled.
func (t *TextInputWidget) OnAction(fn func(ggui.SemanticsAction) bool) *TextInputWidget {
	t.onAction = fn
	return t
}

// Focused reports whether the editor has keyboard focus.
func (t *TextInputWidget) Focused() bool { return t.inter.Focused }

// display returns s as drawn: itself, or bullets in password mode. In a
// field of one line a line break is drawn as a space: a value set with a
// line break in it, which typing and pasting do not put there, is
// measured, drawn, hit and read as the one line the field shows, and is
// not changed.
func (t *TextInputWidget) display(s string) string {
	if t.password {
		return strings.Repeat(bullet, utf8.RuneCountInString(s))
	}
	if !t.multiline {
		return t.oneLine(s).line
	}
	return s
}

// oneLineText is a text as a field of one line shows it, and the map from
// its offsets to the line's.
type oneLineText struct {
	text, line string
	offsets    textlayout.OneLineMap
}

// oneLine returns s as a field of one line shows it. The text and the
// text with a composition in it are kept, so a frame that changes neither
// makes neither again; another string, a part of one, is made each time.
func (t *TextInputWidget) oneLine(s string) *oneLineText {
	if _, n := grapheme.NextLineBreak(s, 0); n == 0 {
		t.plainLine = oneLineText{text: s, line: s}
		return &t.plainLine
	}
	k := &t.oneLines
	switch {
	case k[0].text == s:
	case k[1].text == s:
		k[0], k[1] = k[1], k[0]
	default:
		k[0], k[1] = k[1], k[0]
		k[0].text, k[0].line = s, textlayout.OneLine(s)
		k[0].offsets = textlayout.MapOneLine(s, k[0].offsets)
	}
	return &k[0]
}

// advanceTo is the logical width of s up to its byte b as drawn: advance
// of that much of it, without making the line it is drawn as again in a
// field of one line.
func (t *TextInputWidget) advanceTo(s string, b int) float64 {
	if t.password || t.multiline {
		return t.advance(s[:b])
	}
	shown := t.oneLine(s)
	scale := t.measureScale()
	return textlayout.Width(shown.line[:shown.offsets.To(b)], t.face(scale)) / scale
}

// bullet is what a password field draws for each character.
const bullet = "•"

// toDisplay maps the byte offset b in the text to the same place in what
// display returns for it.
func (t *TextInputWidget) toDisplay(b int) int {
	if !t.password {
		if !t.multiline {
			return t.oneLine(t.ed.Text).offsets.To(b)
		}
		return b
	}
	return len(bullet) * utf8.RuneCountInString(t.ed.Text[:b])
}

// fromDisplay maps the byte offset b in the displayed text back to the
// text, the inverse of toDisplay.
func (t *TextInputWidget) fromDisplay(b int) int {
	if !t.password {
		if !t.multiline {
			return t.oneLine(t.ed.Text).offsets.From(b)
		}
		return b
	}
	i := 0
	for n := b / len(bullet); n > 0 && i < len(t.ed.Text); n-- {
		i = textedit.NextRune(t.ed.Text, i)
	}
	return i
}

// engine is the style the text is set in, as the text engine sets it, and
// the generation of its fonts: what Layout resolved, or before any Layout,
// the editor's own.
func (t *TextInputWidget) engine() (paragraph.Style, uint64) {
	if t.resolved.Font == nil {
		return textEngineStyle(t.style)
	}
	return textEngineStyle(t.resolved)
}

// textStyle is the style engine returns, without the generation.
func (t *TextInputWidget) textStyle() paragraph.Style {
	st, _ := t.engine()
	return st
}

// measureScale is the display scale used for measuring, wrapping, caret
// positioning and hit-testing so they match the face Paint draws in.
func (t *TextInputWidget) measureScale() float64 {
	if t.scale > 0 && !math.IsNaN(t.scale) && !math.IsInf(t.scale, 0) {
		return t.scale
	}
	return sanitizeScale(ggui.CurrentScale())
}

// bidiStyle is textStyle with Size scaled to physical pixels so paragraph
// lays out and measures bidi lines in the same face Paint draws them in.
func (t *TextInputWidget) bidiStyle() paragraph.Style {
	st := t.textStyle()
	st.Size *= t.measureScale()
	return st
}

// face is the face the text is drawn in at scale times its size, its
// tracking with it.
func (t *TextInputWidget) face(scale float64) text.Face {
	return faceOf(t.textStyle(), scale)
}

// advance is the logical width of s as drawn.
func (t *TextInputWidget) advance(s string) float64 {
	scale := t.measureScale()
	return textlayout.Width(t.display(s), t.face(scale)) / scale
}

// prefixWidths measures the line sp once and returns the width of its text
// up to a byte offset b of the text within it, where advance would
// measure each prefix.
func (t *TextInputWidget) prefixWidths(sp textlayout.Span) func(b int) float64 {
	return t.prefixWidthsOf(t.ed.Text, sp)
}

// prefixWidthsOf is prefixWidths for an arbitrary string s (such as the
// composed text shown during paint).
func (t *TextInputWidget) prefixWidthsOf(s string, sp textlayout.Span) func(b int) float64 {
	scale := t.measureScale()
	width := textlayout.PrefixWidths(t.display(s[sp.Start:sp.End]), t.face(scale))
	if !t.password && !t.multiline {
		// The one line is all of the text, shown with a space for each
		// line break: the offsets are those of that line.
		offsets := t.oneLine(s).offsets
		return func(b int) float64 { return width(offsets.To(b)) / scale }
	}
	if !t.password {
		from := sp.Start
		return func(b int) float64 { return width(b-from) / scale }
	}
	from := len(bullet) * utf8.RuneCountInString(s[:sp.Start])
	return func(b int) float64 { return width(len(bullet)*utf8.RuneCountInString(s[:b])-from) / scale }
}

// rendered is the text with the composition inserted where the caret is,
// and the caret's offset into it.
func (t *TextInputWidget) rendered() (s string, caret int) {
	lo, hi := t.ed.Selection()
	if t.composition == "" {
		return t.ed.Text, t.ed.Caret
	}
	c := &t.composed
	if c.out == "" || c.text != t.ed.Text || c.composition != t.composition || c.lo != lo || c.hi != hi {
		c.text, c.composition, c.lo, c.hi = t.ed.Text, t.composition, lo, hi
		c.out = t.ed.Text[:lo] + t.composition + t.ed.Text[hi:]
	}
	return c.out, lo + snapPreeditCaret(t.composition, t.compCaret)
}

func (t *TextInputWidget) height() float64 {
	scale := t.measureScale()
	m := t.face(scale).Metrics()
	return (m.HAscent + m.HDescent) / scale
}

// Baseline implements Baseliner: the first line's, an ascent below the top.
func (t *TextInputWidget) Baseline() (float64, bool) {
	if t.resolved.Font == nil {
		return 0, false
	}
	scale := t.measureScale()
	return t.face(scale).Metrics().HAscent / scale, true
}

// spacing is the distance between baselines when multiline.
func (t *TextInputWidget) spacing() float64 {
	st := t.textStyle()
	return st.Size * st.LineHeight
}

// measureKey is what measuring the text depends on beside the text: the
// face and the language right-to-left text is shaped in.
func (t *TextInputWidget) measureKey() editlayout.Key {
	st, gen := t.engine()
	return editlayout.Key{
		Generation: gen,
		Font:       st.Font,
		Weight:     st.Weight,
		Size:       st.Size * t.measureScale(),
		Tracking:   st.Tracking,
		Lang:       t.lang,
	}
}

// wrapStyle is what the editor's wrap depends on now beside its text.
func (t *TextInputWidget) wrapStyle() editlayout.Style {
	ws := editlayout.Style{Key: t.measureKey()}
	switch {
	case !t.multiline:
		ws.Mode = editlayout.OneLine
	case t.noWrap:
		ws.Mode = editlayout.BreakOnly
	default:
		ws.Mode, ws.Width = editlayout.WrapWidth, t.width*t.measureScale()
	}
	return ws
}

// spans wraps s at the editor's width, or leaves it one line. The result
// is shared, and lasts until two other texts are wrapped, which reuse its
// memory: callers must not change it or keep it.
func (t *TextInputWidget) spans(s string) []textlayout.Span { return t.wrap(s).AllSpans() }

// wrap returns s wrapped as spans does, with what is known of each line.
func (t *TextInputWidget) wrap(s string) *editlayout.Wrap {
	return t.layout.Wrap(s, t.wrapStyle(), &t.ed)
}

// bidiAt returns line i of r laid out in visual order, or nil when it
// needs no reordering: it holds no right-to-left text, or is a password's
// bullets. The layout is kept with the line's wrap, so a line an edit did
// not change is not laid out again.
func (t *TextInputWidget) bidiAt(r *editlayout.Wrap, i int) *editlayout.Line {
	if t.password {
		return nil
	}
	return t.layout.Bidi(r, i)
}

// xAt is where the caret at offset b of r's text stands on its line i.
func (t *TextInputWidget) xAt(r *editlayout.Wrap, i, b int) float64 {
	sp := r.Span(i)
	if bl := t.bidiAt(r, i); bl != nil {
		return bl.X(b-sp.Start) / t.measureScale()
	}
	if b <= sp.Start {
		return 0
	}
	if !t.password && t.multiline && b <= sp.End {
		tbl := t.layout.PrefixTable(r, i)
		return tbl.X(r.Text()[sp.Start:sp.End], b-sp.Start) / t.measureScale()
	}
	if sp.Start == 0 {
		return t.advanceTo(r.Text(), b)
	}
	return t.advance(r.Text()[sp.Start:b])
}

// linesHeight is the height of n wrapped lines.
func (t *TextInputWidget) linesHeight(n int) float64 {
	return float64(max(n, 1)-1)*t.spacing() + t.height()
}

// Layout implements Widget.
func (t *TextInputWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer t.props.Layout().EndLayout()
	if !t.obsStarted {
		if reactive.CurrentOwner() != nil {
			t.obsStarted = true
			reactive.Observe(t.syncFromBinding)
		} else {
			v := reactive.Peek(t.value)
			if v != t.ed.Text {
				t.cancelForBinding(v)
				t.applyBinding(v)
				t.rebaseIME()
			}
		}
	}
	t.inter.Sync()
	t.placeholder.Get()
	t.inheritedDisabled = env.Inert()
	t.resolved = env.ResolveText(t.style)
	t.lang = env.Language()
	t.env = env
	t.scale = sanitizeScale(ggui.CurrentScale())
	style := env.EditorStyle()
	if t.IsDisabled() {
		t.resolved.Color = style.Muted
	}
	t.muted, t.selection = style.Muted, style.Selection
	t.layoutAtoms(env)
	w := xutil.Bounded(c.MaxW, t.minWidth)
	if !t.multiline {
		return c.Constrain(ggui.Sz(w, t.height()))
	}
	t.width = max(c.MinW, w)
	shown, _ := t.rendered()
	var n int
	if t.noWrap {
		// Lines break only at line breaks, so counting them gives the
		// height without the line table, which paint makes if it draws.
		n = textlayout.LineCount(shown)
	} else {
		n = t.wrap(shown).LineCount()
	}
	n = max(n, t.minLines)
	return c.Constrain(ggui.Sz(t.width, t.linesHeight(n)))
}

// replace replaces the current selection with s while respecting Filter.
// When Filter rejects the edit completely (resulting text equals t.ed.Text),
// it leaves t.ed untouched so no ghost no-op undo entry is recorded.
func (t *TextInputWidget) replace(s string) bool {
	if t.filter != nil {
		lo, hi := t.ed.Selection()
		cand := t.ed.Text[:lo] + s + t.ed.Text[hi:]
		if t.filter(t.out(cand)) == t.out(t.ed.Text) {
			return false
		}
	}
	t.ed.Replace(s)
	return true
}

// applyDelete runs a deletion on t.ed while respecting Filter. When Filter
// rejects the deletion completely, t.ed is left untouched so no ghost no-op
// undo entry is recorded.
func (t *TextInputWidget) applyDelete(run func(*textedit.Editor) bool) bool {
	if t.filter != nil {
		probe := textedit.Editor{Text: t.ed.Text, Anchor: t.ed.Anchor, Caret: t.ed.Caret}
		if !run(&probe) || t.filter(t.out(probe.Text)) == t.out(t.ed.Text) {
			return false
		}
	}
	return run(&t.ed)
}

// commit writes the editor's text to the signal after an edit.
func (t *TextInputWidget) commit() {
	t.blink = ggui.Now()
	t.freeScroll = false
	if t.filter != nil {
		src := t.out(t.ed.Text)
		if filtered := t.filter(src); filtered != src {
			// Map both selection boundaries through the same normalization, so
			// removed characters cannot leave the caret beyond the accepted text.
			a, c := t.ed.Anchor, t.ed.Caret
			if t.atoms != nil {
				a, c = t.atoms.toSource(t.ed.Text, a), t.atoms.toSource(t.ed.Text, c)
			}
			a, c = len(t.filter(src[:a])), len(t.filter(src[:c]))
			if t.atoms != nil {
				filtered = t.atoms.show(filtered)
				a, c = t.atoms.fromSource(filtered, a), t.atoms.fromSource(filtered, c)
			}
			t.ed.SetText(filtered)
			t.ed.Anchor, t.ed.Caret = t.ed.Snap(a), t.ed.Snap(c)
		}
	}
	if t.ed.Text == reactive.Peek(t.value) {
		return
	}
	reactive.Set(t.value, t.ed.Text)
	if t.atoms != nil {
		// What was typed or pasted may be an atom now. The input method may
		// be the one committing, its composition still shown: it ends that
		// itself, and must not be cancelled from within its commit.
		if v := reactive.Peek(t.value); v != t.ed.Text {
			t.applyBinding(v)
			ggui.Invalidate(t.env)
		}
	}
	if t.multiline {
		ggui.Invalidate(t.env)
	}
	if t.onChange != nil {
		t.onChange(t.out(t.ed.Text))
	}
}

// Adopt implements Adopter: a rebuilt editor at the same Rect carries on
// with the previous one's focus, caret and selection, and its IME, with
// what the IME is composing. A form rebuilt by its own field's write, as
// each syllable a Korean IME commits writes it, so goes on composing the
// next one: confirming it there would commit its first letter alone.
func (t *TextInputWidget) Adopt(prev any) {
	p, ok := prev.(*TextInputWidget)
	if !ok || p == t || p.imeFor == nil {
		return
	}
	// Move the session and history once, even if several regions adopt.
	t.ime.Cancel()
	t.ime, t.imeFor = p.ime, p.imeFor
	t.adoptAtoms(p)
	t.imeFor.t = t
	t.composition, t.compCaret, t.imeStart, t.imeEnd, t.imeReplaced = p.composition, p.compCaret, p.imeStart, p.imeEnd, p.imeReplaced
	p.ime, p.imeFor, p.composition, p.imeReplaced = noIME{}, nil, "", false
	t.inter.Adopt(&p.inter)
	t.ed, t.scroll, t.scrollX, t.width = p.ed, p.scroll, p.scrollX, p.width
	// A late write to the previous binding must not clear the new
	// editor's redo entries through a shared backing array.
	p.ed = textedit.Editor{Text: p.ed.Text, Anchor: p.ed.Anchor, Caret: p.ed.Caret, Now: p.ed.Now}
	t.freeScroll, t.scrollText, t.scrollCaret = p.freeScroll, p.scrollText, p.scrollCaret
	t.contentH, t.contentW = p.contentH, p.contentW
	t.thumbHovered, t.thumbDragging = p.thumbHovered, p.thumbDragging
	t.thumbDragStart, t.thumbDragOffset = p.thumbDragStart, p.thumbDragOffset
	t.caretBounds, t.caretRect = p.caretBounds, p.caretRect
	t.clicks = p.clicks
	t.blink, t.winBlurred = p.blink, p.winBlurred
	t.dropAtoms(p)
	if v := reactive.Peek(t.value); t.ed.Text != v {
		t.cancelForBinding(v)
		t.applyBinding(v)
		if t.Focused() {
			t.rebaseIME()
		}
		t.blink = ggui.FrameTime()
	}
	if t.blink.IsZero() {
		t.blink = ggui.FrameTime()
	}
}

// TextInputState is a read-only snapshot for custom editor presentations.
// Offsets are UTF-8 byte boundaries in Text. Composing reports an IME preedit.
type TextInputState struct {
	Text               string
	Anchor, Caret      int
	Focused, Composing bool
	// CompStart and CompEnd are where the composition is in Text, while
	// Composing.
	CompStart, CompEnd int
}

// Filter normalizes edits before publishing them to the binding. It must be a
// pure, prefix-preserving function: removing characters and truncating a suffix
// are supported. External binding writes remain the application's responsibility.
// Filtering applies to typing, paste, IME commits, undo and accessibility edits.
func (t *TextInputWidget) Filter(fn func(string) string) *TextInputWidget {
	t.filter = fn
	return t
}

// EditingState returns the displayed text and selection, including IME
// preedit. A write to the binding is in it as soon as it is made, though the
// editor takes the write in only once the handler that made it returns: a
// presentation of its own, painted by PaintCustom in that frame, shows the
// text the editor is about to hold rather than the text it held.
func (t *TextInputWidget) EditingState() TextInputState {
	if v, ok := t.pendingWrite(); ok {
		a, c := t.bindingSelection(v)
		return TextInputState{Text: v, Anchor: a, Caret: c, Focused: t.Focused()}
	}
	s, caret := t.rendered()
	a := t.ed.Anchor
	if t.composition != "" {
		a = caret
	}
	st := TextInputState{Text: s, Anchor: a, Caret: caret, Focused: t.Focused(), Composing: t.composition != ""}
	if st.Composing {
		compCaret := snapPreeditCaret(t.composition, t.compCaret)
		st.CompStart = caret - compCaret
		st.CompEnd = st.CompStart + len(t.composition)
	}
	return st
}

// CaretRect returns the caret's visible rectangle from the last Paint, in
// window coordinates, and whether the caret was visible (not clipped or
// scrolled out of view).
func (t *TextInputWidget) CaretRect() (ggui.Rect, bool) {
	if t.caretRect.Empty() {
		return ggui.Rect{}, false
	}
	return t.caretRect, true
}

// Select sets the selection at UTF-8 byte offsets of the value, clamped to
// rune boundaries and to the ends of an atom.
func (t *TextInputWidget) Select(anchor, caret int) {
	if t.IsDisabled() {
		return
	}
	t.syncBeforeEdit()
	t.ime.Confirm()
	if t.atoms != nil {
		anchor, caret = t.atoms.fromSource(t.ed.Text, anchor), t.atoms.fromSource(t.ed.Text, caret)
	}
	t.ed.MoveTo(anchor, false)
	t.ed.MoveTo(caret, true)
	t.settleAtoms(t.ed.Caret, false)
	t.rebaseIME()
	t.freeScroll = false
	t.blink = ggui.Now()
}
