package widget

import (
	"image/color"
	"math"
	"slices"
	"strings"

	"github.com/ggstaxx/ggfx"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/grapheme"
	"github.com/ironpark/ggui/internal/paragraph"
	"github.com/ironpark/ggui/internal/textedit"
	"github.com/ironpark/ggui/internal/third_party/text"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/internal/xutil"
	"github.com/ironpark/ggui/property"
)

// TextSpan is one stretch of a RichText in a style of its own. It is a
// description value: build one with Span, and each setter returns a
// changed copy.
type TextSpan struct {
	text       string
	style      ggui.TextStyle
	underline  bool
	strike     bool
	background color.Color // behind the span's text, nil for none
	box        spanBox
	effects    textEffects
	onTap      func()
	name       string
	url        string
	widget     ggui.Widget // set in the line in place of text; see WidgetSpan
	alt        string      // what a WidgetSpan is copied and found as; see Alt
}

// spanBox is how a span's box is drawn, the one its Background fills and
// its Border outlines: what Pad, Radius and Border set. A box with no
// padding set reaches a little past its text without moving it, and one
// with no radius set is rounded a little, as a bare Background draws.
type spanBox struct {
	padX, padY  float64
	radius      float64
	borderWidth float64
	borderColor color.Color // nil for none
	padSet      bool
	radiusSet   bool
}

// objectPad is the padding of a WidgetSpan's box, which is part of the
// object the line carries: none unless set, and never less than nothing,
// which would leave the widget outside its own box.
func (b spanBox) objectPad() (x, y float64) {
	if !b.padSet {
		return 0, 0
	}
	return max(b.padX, 0), max(b.padY, 0)
}

func init() {
	property.RegisterEqual(sameTextSpanSlice)
}

func sameColorValue(a, b color.Color) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	switch ca := a.(type) {
	case color.RGBA:
		cb, ok := b.(color.RGBA)
		return ok && ca == cb
	case color.NRGBA:
		cb, ok := b.(color.NRGBA)
		return ok && ca == cb
	case color.Gray:
		cb, ok := b.(color.Gray)
		return ok && ca == cb
	case color.RGBA64:
		cb, ok := b.(color.RGBA64)
		return ok && ca == cb
	case color.NRGBA64:
		cb, ok := b.(color.NRGBA64)
		return ok && ca == cb
	case color.Gray16:
		cb, ok := b.(color.Gray16)
		return ok && ca == cb
	case color.Alpha:
		cb, ok := b.(color.Alpha)
		return ok && ca == cb
	case color.Alpha16:
		cb, ok := b.(color.Alpha16)
		return ok && ca == cb
	}
	return xutil.Same(a, b)
}

func sameFloat64(a, b float64) bool {
	return a == b || (a != a && b != b)
}

func sameTextStyleValue(a, b ggui.TextStyle) bool {
	return a.Font == b.Font &&
		sameFloat64(a.Size, b.Size) &&
		sameFloat64(a.LineHeight, b.LineHeight) &&
		sameFloat64(a.Tracking, b.Tracking) &&
		a.Weight == b.Weight &&
		a.Italic == b.Italic &&
		sameColorValue(a.Color, b.Color)
}

// sameTextSpanSlice matches reflect.DeepEqual semantics for property.Equal[[]TextSpan]
// without reflection overhead (two non-nil onTap funcs are never equal).
func sameTextSpanSlice(a, b []TextSpan) bool {
	if len(a) != len(b) || (a == nil) != (b == nil) {
		return false
	}
	for i := range a {
		sa, sb := &a[i], &b[i]
		if sa.text != sb.text ||
			sa.underline != sb.underline ||
			sa.strike != sb.strike ||
			sa.name != sb.name ||
			sa.url != sb.url ||
			sa.alt != sb.alt ||
			sa.onTap != nil || sb.onTap != nil ||
			!sameTextStyleValue(sa.style, sb.style) ||
			!sameColorValue(sa.background, sb.background) ||
			!sa.box.same(sb.box) ||
			!sa.effects.same(sb.effects) ||
			!xutil.Same(sa.widget, sb.widget) {
			return false
		}
	}
	return true
}

// same reports whether b and o draw the same box.
func (b spanBox) same(o spanBox) bool {
	return sameFloat64(b.padX, o.padX) && sameFloat64(b.padY, o.padY) && b.padSet == o.padSet &&
		sameFloat64(b.radius, o.radius) && b.radiusSet == o.radiusSet &&
		sameFloat64(b.borderWidth, o.borderWidth) && sameColorValue(b.borderColor, o.borderColor)
}

// Span is s in the paragraph's style, until a setter changes it.
func Span(s string) TextSpan { return TextSpan{text: s} }

// WidgetSpan is a widget set in the line as a word of it is: a caret that
// blinks where streamed text ends, an icon, a chip. The line makes room for
// the widget's own size, laid out as small as it likes, and wraps around
// it as around a letter. A widget with a baseline sits on the line's; one
// with none is centred on the height of the text around it. The line grows
// to hold a widget taller than its text.
//
// The span takes Pad, Background, Radius and Border, and its box is the
// widget's own with the padding around it, as an inline block's is: the
// line makes room for all of it, above and below as well as beside, and
// the box of a span with no Pad is the widget's size with nothing past
// it. In the paragraph's text the widget is one object replacement
// character, U+FFFC, and in what is copied of it nothing, unless Alt
// gives the widget words. Keep the widget and pass the same one each time
// the spans are rebuilt: a new one starts over.
func WidgetSpan(w ggui.Widget) TextSpan { return TextSpan{text: paragraph.ObjectText, widget: w} }

// Text returns the span's text: for a WidgetSpan, the object replacement
// character that stands for the widget.
func (s TextSpan) Text() string { return s.text }

// URL attaches a link destination to a tappable span so accessibility and
// link context menus can recover the target URL independently of Name.
func (s TextSpan) URL(dest string) TextSpan { s.url = dest; return s }

// Alt sets the words that stand for a WidgetSpan where the paragraph is
// copied and searched, as an image's alt text does: a formula drawn in
// the line is copied as the source it was typeset from, and
// SelectionArea.Find finds it by that. The widget is selected whole or
// not at all. A screen reader is told nothing of them: the widget
// describes itself. A span of text has no use for one.
func (s TextSpan) Alt(text string) TextSpan { s.alt = text; return s }

// Plain returns the span as it is copied: its Text, or for a WidgetSpan
// its Alt.
func (s TextSpan) Plain() string {
	if s.widget != nil {
		return s.alt
	}
	return s.text
}

// Style merges ts onto the span's style.
func (s TextSpan) Style(ts ggui.TextStyle) TextSpan { s.style = s.style.Merge(ts); return s }

// Color sets the span's color; nil inherits the paragraph's.
func (s TextSpan) Color(c color.Color) TextSpan { s.style.Color = c; return s }

// Gradient fills the span's monochrome glyphs with g across the span's glyph
// bounds while preserving color emoji in their original colors. Passing a zero
// Gradient clears it.
func (s TextSpan) Gradient(g ggui.Gradient) TextSpan {
	s.effects.gradient = g
	return s
}

// Outline draws a circular stroke of width logical pixels in c behind the
// span's glyphs. Passing width <= 0 or a nil color clears the outline.
func (s TextSpan) Outline(width float64, c color.Color) TextSpan {
	if !(width > 0) || !finiteFloat64(width) || c == nil {
		width, c = 0, nil
	}
	s.effects.outlineWidth = width
	s.effects.outlineColor = c
	return s
}

// Shadow draws a glyph-shaped shadow or glow behind the span's glyphs. A zero
// Offset with positive Blur produces a glow around the glyphs; a nil Color
// clears the shadow.
func (s TextSpan) Shadow(sh ggui.ShadowStyle) TextSpan {
	s.effects.shadow = sh
	return s
}

// Font sets the span's face; nil inherits.
func (s TextSpan) Font(f *ggui.Font) TextSpan { s.style.Font = f; return s }

// Italic draws the span in its font's italic.
func (s TextSpan) Italic() TextSpan { s.style.Italic = ggui.ItalicOn; return s }

// Normal draws the span upright, overriding any inherited italic style.
func (s TextSpan) Normal() TextSpan { s.style.Italic = ggui.ItalicNormal; return s }

// Weight sets the span's font weight; zero inherits.
func (s TextSpan) Weight(w ggui.FontWeight) TextSpan { s.style.Weight = w; return s }

// Size sets the span's font size in pixels; zero inherits.
func (s TextSpan) Size(px float64) TextSpan { s.style.Size = px; return s }

// Underline draws a line under the span.
func (s TextSpan) Underline() TextSpan { s.underline = true; return s }

// Strike draws a line through the span, as struck out.
func (s TextSpan) Strike() TextSpan { s.strike = true; return s }

// Pad puts x of space before the span's text and after it, which the line
// makes room for, and y above and below it, which it does not: the padding
// of an inline box, as CSS lays one out, inside the span's Background and
// Border. A span broken across lines keeps the space at the ends that are
// its own, and its box is open where the line cut it.
//
// Around a WidgetSpan the line makes room for y as well, as for the
// padding of an inline block, and neither is less than nothing.
func (s TextSpan) Pad(x, y float64) TextSpan {
	s.box.padX, s.box.padY, s.box.padSet = max(x, 0), y, true
	return s
}

// Radius rounds the corners of the span's box by r, in place of the slight
// rounding a Background has by default.
func (s TextSpan) Radius(r float64) TextSpan {
	s.box.radius, s.box.radiusSet = r, true
	return s
}

// Border draws a line of width w in color c just inside the edge of the
// span's box: around a chip, or as the ring of a highlight. It takes no
// room of its own; Pad makes it some.
func (s TextSpan) Border(w float64, c color.Color) TextSpan {
	s.box.borderWidth, s.box.borderColor = w, c
	return s
}

// Background fills the span's box with c, as inline code is set apart; nil
// fills nothing. The box is the height of the span's own text, and by
// default reaches a little past its ends without moving it and is rounded a
// little; Pad and Radius say otherwise. A WidgetSpan's box is its widget's
// size, and its Pad around that.
func (s TextSpan) Background(c color.Color) TextSpan { s.background = c; return s }

// OnTap makes the span a link: fn runs when it is clicked, or pressed
// with Enter or Space once Tab has reached it, and the pointer turns into
// a hand over it. A screen reader reads it as a link named by its text.
func (s TextSpan) OnTap(fn func()) TextSpan { s.onTap = fn; return s }

// Name sets the accessible name of a link span; its text by default.
func (s TextSpan) Name(name string) TextSpan { s.name = name; return s }

const (
	lineHasBox uint8 = 1 << iota
	lineHasDeco
	lineHasObj
	lineHasFX
)

// RichTextWidget draws a paragraph of styled spans. Build one with
// RichText.
type RichTextWidget struct {
	widgetseal.Impl
	props      property.Owner
	spans      property.Value[[]TextSpan]
	builder    ggui.Scope
	slots      *ggui.InternalSpanSlots
	style      ggui.TextStyle
	wrap       bool
	ellipsis   bool
	maxLines   int
	align      float64
	alignSet   bool
	role       ggui.Role
	selectable bool

	// Layout keeps the spans it read, the paragraph they made and what it
	// was laid out for.
	cur            []TextSpan
	backgrounds    []color.Color      // resolved background per span in cur, kept apart so sameSpan sees unresolved spans
	borders        []color.Color      // resolved border color per span in cur, as backgrounds is
	effects        []textEffects      // resolved glyph effects per span in cur
	objects        []paragraph.Object // the box of each span in cur that is a WidgetSpan
	hasObjects     bool               // a span in cur is a WidgetSpan
	hasBoxes       bool               // a span in cur has a resolved background or border
	hasDecorations bool               // a span in cur has underline or strikethrough
	hasEffects     bool               // a span in cur has a resolved gradient, outline, or shadow
	maxEffectReach float64            // max logical reach of any effect span, for line culling
	hasEnvColor    bool               // a span in cur uses an EnvColor in text, background, border, or effects
	lineFlags      []uint8            // per-line bitmask of lineHasBox|lineHasDeco|lineHasObj|lineHasFX
	runsEnvText    ggui.TextStyle     // env.Text() when resolveBoxes/layoutRuns last ran
	runsTextScale  float64            // env.TextScale() when layoutRuns last ran
	runsStyle      ggui.TextStyle     // t.style when resolveBoxes/layoutRuns last ran
	runsBase       ggui.TextStyle     // resolved base style when layoutRuns last ran
	runsGen        uint64             // font generation when layoutRuns last ran
	runsEnd        int                // total text length produced by last layoutRuns
	runsLineBox    bool               // lineBox produced by last layoutRuns
	runsValid      bool               // whether cached runs/boxes match current spans/env/style/gen
	para           paragraph.Paragraph
	styles         []ggui.TextStyle   // each of para.Runs' style, resolved, for what the engine does not take
	base           ggui.TextStyle     // the paragraph's style, resolved
	dir            ggui.TextDirection // what para was laid out in
	laid           richKey
	runKeys        []runKey
	keyBuf         []runKey // the other of runKeys' two arrays, which layouts take in turn
	selection      color.Color
	links          []*spanLink

	// The selection, for a Selectable paragraph.
	ed      textedit.Editor
	focused bool
	areaIdx int32                // cached index inside area.texts, stamped by SelectionAreaWidget.painted
	area    *SelectionAreaWidget // the SelectionArea it is in, if any
	clicks  textedit.Clicks
	rect    ggui.Rect

	// Optional paint-channel color override used when backing a selectable TextWidget.BindColor.
	colorSrc ggui.Source[color.Color]
	colorEnv ggui.Env

	pieceOp text.DrawOptions // reused by paragraph.Draw, which would allocate one a piece
}

// richKey is what the paragraph was last laid out for, beside its runs.
type richKey struct {
	generation uint64
	text       string
	maxW       float64
	scale      float64
	wrap       bool
	ellipsis   bool
	maxLines   int
	dir        ggui.TextDirection
	lang       string
	base       runKey
	lineBox    bool
}

// runKey is what of a run's style changes its measure: not its color.
type runKey struct {
	start, end int
	font       *ggui.Font
	size       float64
	lineHeight float64
	weight     ggui.FontWeight
	tracking   float64
	pad        float64
	object     paragraph.Object // a WidgetSpan's box
}

// RichText draws spans as one paragraph in the inherited style, each span
// drawn in its own on top: the paragraph wraps across span boundaries
// and lines its spans up on a shared baseline.
//
//	widget.RichText(
//		widget.Span("Read the "),
//		widget.Span("guide").Color(link).Underline().OnTap(openGuide),
//		widget.Span(" first.").Weight(ggui.WeightBold),
//	)
func RichText(spans ...TextSpan) *RichTextWidget {
	t := &RichTextWidget{wrap: true}
	t.spans.Set(slices.Clone(spans))
	return t
}

// Spans replaces the spans and any reader.
func (t *RichTextWidget) Spans(spans ...TextSpan) *RichTextWidget {
	if !t.spans.Bound() && sameTextSpanSlice(t.spans.Current(), spans) {
		return t
	}
	if t.spans.Set(slices.Clone(spans)) {
		t.builder = ggui.Scope{}
		t.props.Changed()
	}
	return t
}

// BindSpans follows r during layout without owning a subscription. An
// ownerless component used only in bound spans ends when its last paragraph
// drops it. Once also used outside them, it lasts until its layout parent ends.
func (t *RichTextWidget) BindSpans(r ggui.Readable[[]TextSpan]) *RichTextWidget {
	changed := t.spans.Bind(r, "BindSpans")
	if changed || t.builder.IsZero() {
		t.builder = ggui.CurrentScope()
	}
	if changed {
		t.props.Changed()
	}
	return t
}

// Style merges ts onto the style every span starts from.
func (t *RichTextWidget) Style(ts ggui.TextStyle) *RichTextWidget {
	defer property.Watch(&t.props, &t.style)()
	t.style = t.style.Merge(ts)
	return t
}

// Color sets the paragraph's text color; nil inherits.
func (t *RichTextWidget) Color(c color.Color) *RichTextWidget {
	defer property.Watch(&t.props, &t.style)()
	t.style.Color = c
	return t
}

// Font sets the paragraph's face; nil inherits.
func (t *RichTextWidget) Font(f *ggui.Font) *RichTextWidget {
	defer property.Watch(&t.props, &t.style)()
	t.style.Font = f
	return t
}

// Weight sets the paragraph's font weight; zero inherits.
func (t *RichTextWidget) Weight(w ggui.FontWeight) *RichTextWidget {
	defer property.Watch(&t.props, &t.style)()
	t.style.Weight = w
	return t
}

// Size sets the paragraph's font size in pixels.
func (t *RichTextWidget) Size(px float64) *RichTextWidget {
	defer property.Watch(&t.props, &t.style)()
	t.style.Size = px
	return t
}

// LineHeight sets the height of a line as a multiple of Size, as
// TextWidget.LineHeight does.
func (t *RichTextWidget) LineHeight(mult float64) *RichTextWidget {
	defer property.Watch(&t.props, &t.style)()
	t.style.LineHeight = mult
	return t
}

// NoWrap keeps the text on one line per hard line break, however wide.
func (t *RichTextWidget) NoWrap() *RichTextWidget {
	defer property.Watch(&t.props, &t.wrap)()
	t.wrap = false
	return t
}

// Ellipsis ends a line too wide for the widget with "…", as Text's does.
func (t *RichTextWidget) Ellipsis() *RichTextWidget {
	defer property.Watch(&t.props, &t.ellipsis)()
	t.ellipsis = true
	return t
}

// MaxLines shows at most n lines, ending the last with "…" when the text
// goes on past it; 0 shows them all.
func (t *RichTextWidget) MaxLines(n int) *RichTextWidget {
	defer property.Watch(&t.props, &t.maxLines)()
	t.maxLines = max(n, 0)
	return t
}

// Align places each line within the widget's width by fraction: 0 is left,
// 0.5 centered, 1 right. Unset, lines start at the reading direction's
// start: the left, or the right under DirRTL.
func (t *RichTextWidget) Align(x float64) *RichTextWidget {
	defer property.Watch(&t.props, &t.align)()
	defer property.Watch(&t.props, &t.alignSet)()
	t.align, t.alignSet = x, true
	return t
}

// Role sets the accessibility role; the default is RoleText.
func (t *RichTextWidget) Role(role ggui.Role) *RichTextWidget {
	defer property.Watch(&t.props, &t.role)()
	t.role = role
	return t
}

// Text returns the paragraph's text as last laid out: every span's, one
// after another.
func (t *RichTextWidget) Text() string { return t.para.Text }

// alignment is the fraction lines are placed at.
func (t *RichTextWidget) alignment() float64 {
	return xutil.Pick(t.alignSet, t.align, startAlign(t.dir))
}

// Layout implements Widget.
func (t *RichTextWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer t.props.Layout().EndLayout()
	t.area = nil
	if t.selectable {
		t.area, _ = env.Get(selectionAreaKey)
	}
	// The links outlive a layout that changed no span, so that one keeps
	// its focus and hover; a new tap func is picked up either way.
	spans := t.spans.Get()
	same := slices.EqualFunc(spans, t.cur, sameSpan)
	if !same {
		t.links = nil
	}
	// A paragraph is laid out far more often than its spans change, so
	// what it keeps is kept in arrays it reuses. The spans are copied in
	// either way, for their tap funcs.
	if n := len(spans); n < len(t.cur) {
		clear(t.cur[n:])
	}
	t.cur = append(t.cur[:0], spans...)
	base := env.ResolveText(t.style)
	p := &t.para
	var gen uint64
	p.Base, gen = textEngineStyle(base)
	t.base = base
	t.dir, p.Lang = env.Direction(), env.Language()
	p.RTL = t.dir == ggui.DirRTL
	t.selection = env.EditorStyle().Selection

	var keys []runKey
	var end int
	var lineBox bool
	runsRebuilt := false
	envText := env.Text()
	textScale := env.TextScale()
	if same && t.runsValid && !t.hasObjects && !t.hasEnvColor &&
		sameTextStyleValue(envText, t.runsEnvText) &&
		sameFloat64(textScale, t.runsTextScale) &&
		sameTextStyleValue(t.style, t.runsStyle) &&
		sameTextStyleValue(base, t.runsBase) &&
		gen == t.runsGen {
		keys = t.runKeys
		end = t.runsEnd
		lineBox = t.runsLineBox
	} else {
		t.runsValid = false
		t.hasEnvColor = false
		t.resolveBoxes(env)
		keys, end, lineBox = t.layoutRuns(env)
		t.runsEnvText = envText
		t.runsTextScale = textScale
		t.runsStyle = t.style
		t.runsBase = base
		t.runsGen = gen
		t.runsEnd = end
		t.runsLineBox = lineBox
		t.runsValid = true
		runsRebuilt = true
	}
	// The same spans hold the same text.
	text := p.Text
	if !same || len(text) != end {
		var sb strings.Builder
		sb.Grow(end)
		for _, sp := range t.cur {
			sb.WriteString(sp.text)
		}
		text = sb.String()
	}
	// As Text's: the width only matters when something wraps or cuts to it.
	// Measuring at the display scale keeps piece widths, wrapping, selection,
	// and decorations aligned with the faces Paint draws in at fractional scales.
	fits := t.wrap || t.ellipsis || t.maxLines > 0
	scale := sanitizeScale(ggui.CurrentScale())
	key := richKey{generation: gen, text: text, maxW: xutil.Pick(fits, c.MaxW, 0), scale: scale, wrap: t.wrap, ellipsis: t.ellipsis, maxLines: t.maxLines,
		dir: t.dir, lang: p.Lang, base: runKey{font: base.Font, size: base.Size, lineHeight: base.LineHeight, weight: base.Weight, tracking: base.Tracking}, lineBox: lineBox}
	p.LineBox = lineBox
	layoutRebuilt := false
	if key != t.laid || (runsRebuilt && !slices.Equal(keys, t.runKeys)) || p.Lines == nil {
		t.laid = key
		p.Text = key.text
		p.Scale = scale
		p.Layout(key.maxW, t.wrap, t.maxLines, t.ellipsis)
		layoutRebuilt = true
	}
	if runsRebuilt {
		t.runKeys, t.keyBuf = keys, t.runKeys
	}
	if layoutRebuilt || runsRebuilt {
		t.rebuildLineFlags()
	}
	if t.ed.Text != p.Text {
		t.ed.SetText(p.Text)
		t.ed.Anchor = snapCluster(p.Text, t.ed.Anchor)
		t.ed.Caret = snapCluster(p.Text, t.ed.Caret)
	}
	if t.links == nil {
		ri := 0
		for i, sp := range t.cur {
			for ri < len(p.Runs) && p.Runs[ri].Span < i {
				ri++
			}
			if sp.onTap != nil {
				runIdx := -1
				if ri < len(p.Runs) && p.Runs[ri].Span == i {
					runIdx = ri
				}
				l := &spanLink{w: t, span: i, run: runIdx}
				l.inter.Role = ggui.RoleLink
				// A widget's span has no text to be named by.
				l.inter.SetName(xutil.Pick(sp.name != "", sp.name, t.plain(sp.text)))
				t.links = append(t.links, l)
			}
		}
	}
	return c.Constrain(p.Size)
}

// resolveBoxes resolves each span's background, border, and glyph effect colors
// here for Paint, which has no Env.
func (t *RichTextWidget) resolveBoxes(env ggui.Env) {
	t.backgrounds = slices.Grow(t.backgrounds[:0], len(t.cur))[:len(t.cur)]
	t.borders = slices.Grow(t.borders[:0], len(t.cur))[:len(t.cur)]
	t.effects = slices.Grow(t.effects[:0], len(t.cur))[:len(t.cur)]
	t.hasBoxes = false
	t.hasEffects = false
	t.maxEffectReach = 0
	for i, sp := range t.cur {
		t.backgrounds[i], t.borders[i] = nil, nil
		t.effects[i] = textEffects{}
		if sp.background != nil {
			if ggui.IsEnvColor(sp.background) {
				t.hasEnvColor = true
			}
			t.backgrounds[i] = ggui.ResolveColor(sp.background, env)
			if t.backgrounds[i] != nil {
				t.hasBoxes = true
			}
		}
		if sp.box.borderColor != nil && sp.box.borderWidth > 0 {
			if ggui.IsEnvColor(sp.box.borderColor) {
				t.hasEnvColor = true
			}
			t.borders[i] = ggui.ResolveColor(sp.box.borderColor, env)
			if t.borders[i] != nil {
				t.hasBoxes = true
			}
		}
		if sp.effects.active() {
			if sp.effects.themed() {
				t.hasEnvColor = true
			}
			eff := sp.effects.resolve(env)
			t.effects[i] = eff
			if eff.active() {
				t.hasEffects = true
				reach := eff.outlineWidth
				if eff.shadow.Color != nil {
					sReach := max(eff.shadow.Spread, 0) + 1.5*max(eff.shadow.Blur, 0) + max(math.Abs(eff.shadow.Offset.X), math.Abs(eff.shadow.Offset.Y))
					reach = max(reach, sReach)
				}
				t.maxEffectReach = max(t.maxEffectReach, reach)
			}
		}
	}
}

// layoutRuns sets the paragraph's runs and their styles, one for each
// span with text, and returns the runs' keys, where the text ends, and
// whether a line height is set. The keys go in the array runKeys is not
// in, which Layout compares them with.
func (t *RichTextWidget) layoutRuns(env ggui.Env) (keys []runKey, end int, lineBox bool) {
	p := &t.para
	p.Runs, t.styles = p.Runs[:0], t.styles[:0]
	keys = t.keyBuf[:0]
	lineBox = lineHeightSet(env, t.style)
	// Sized before any run points into it, so that no run's Object moves.
	t.objects = slices.Grow(t.objects[:0], len(t.cur))[:len(t.cur)]
	t.hasObjects = false
	t.hasDecorations = false
	if t.slots != nil {
		defer t.slots.Begin(widgetseal.Token{}, env, t.builder, t.spans.Bound(), t.props.Changed)()
	}
	for i, sp := range t.cur {
		if sp.text == "" {
			continue
		}
		if sp.underline || sp.strike {
			t.hasDecorations = true
		}
		if sp.style.Color != nil && ggui.IsEnvColor(sp.style.Color) {
			t.hasEnvColor = true
		}
		lineBox = lineBox || sp.style.LineHeight != 0
		st := env.ResolveText(t.style.Merge(sp.style))
		start := end
		end += len(sp.text)
		run, _ := textEngineStyle(st)
		r := paragraph.Run{Start: start, End: end, Style: run, Span: i, Pad: sp.box.padX}
		key := runKey{start, end, st.Font, st.Size, st.LineHeight, st.Weight, st.Tracking, sp.box.padX, paragraph.Object{}}
		if sp.widget != nil {
			// The padding is part of the object, on every side: one
			// box for the line to make room for, to fill and to hit.
			padX, padY := sp.box.objectPad()
			if t.slots == nil && t.spans.Bound() {
				t.slots = &ggui.InternalSpanSlots{}
				defer t.slots.Begin(widgetseal.Token{}, env, t.builder, t.spans.Bound(), t.props.Changed)()
			}
			t.objects[i], t.hasObjects = layoutObject(sp.widget, run, env, padX, padY), true
			r.Object, key.object = &t.objects[i], t.objects[i]
			r.Pad, key.pad = 0, 0
		}
		p.Runs = append(p.Runs, r)
		t.styles = append(t.styles, st)
		keys = append(keys, key)
	}
	return keys, end, lineBox
}

// layoutObject lays w out as small as it likes and returns the box a line
// in st carries for it, with padX beside it and padY above and below: w on
// the line's baseline when it has one, else centred on the height of st's
// text.
func layoutObject(w ggui.Widget, st paragraph.Style, env ggui.Env, padX, padY float64) paragraph.Object {
	size := ggui.MeasureWidget(w, ggui.Loose(ggui.Sz(math.Inf(1), math.Inf(1))), env)
	if base, ok := ggui.BaselineOf(w); ok {
		return paragraph.Object{W: size.W + 2*padX, Ascent: base + padY, Descent: size.H - base + padY}
	}
	// At the display scale, as the paragraph measures the text beside it.
	sc := sanitizeScale(ggui.CurrentScale())
	m := st.Face(sc).Metrics()
	middle := (m.HAscent - m.HDescent) / 2 / sc
	return paragraph.Object{W: size.W + 2*padX, Ascent: size.H/2 + middle + padY, Descent: size.H/2 - middle + padY}
}

// runStyle returns run i's resolved style, or the paragraph's for -1.
func (t *RichTextWidget) runStyle(i int) ggui.TextStyle {
	if i < 0 {
		return t.base
	}
	return t.styles[i]
}

// sameSpan compares spans by what they show, and their tap by presence.
func sameSpan(a, b TextSpan) bool {
	return a.text == b.text && sameTextStyleValue(a.style, b.style) && a.underline == b.underline && a.strike == b.strike &&
		sameColorValue(a.background, b.background) && a.box.same(b.box) && a.effects.same(b.effects) && a.name == b.name && (a.onTap == nil) == (b.onTap == nil) &&
		xutil.Same(a.widget, b.widget) && a.alt == b.alt
}

func (t *RichTextWidget) rebuildLineFlags() {
	if !t.hasBoxes && !t.hasDecorations && !t.hasObjects && !t.hasEffects {
		t.lineFlags = t.lineFlags[:0]
		return
	}
	p := &t.para
	t.lineFlags = slices.Grow(t.lineFlags[:0], len(p.Lines))[:len(p.Lines)]
	for i := range p.Lines {
		ln := &p.Lines[i]
		var fl uint8
		for _, st := range ln.Styles {
			if st.Run < 0 {
				continue
			}
			spanIdx := p.Runs[st.Run].Span
			if t.hasBoxes && (t.backgrounds[spanIdx] != nil || t.borders[spanIdx] != nil) {
				fl |= lineHasBox
			}
			sp := &t.cur[spanIdx]
			if t.hasDecorations && (sp.underline || sp.strike) {
				fl |= lineHasDeco
			}
			if t.hasObjects && st.Object != nil {
				fl |= lineHasObj
			}
			if t.spanHasEffect(spanIdx) && st.Object == nil {
				fl |= lineHasFX
			}
		}
		t.lineFlags[i] = fl
	}
}

func (t *RichTextWidget) spanHasEffect(spanIdx int) bool {
	return t.hasEffects && spanIdx >= 0 && spanIdx < len(t.effects) && t.effects[spanIdx].active()
}

func (t *RichTextWidget) lineHasVisibleText(ln *paragraph.Line, overrideColor color.Color) bool {
	if overrideColor != nil {
		_, _, _, a := overrideColor.RGBA()
		return a != 0
	}
	if len(ln.Styles) == 0 {
		if t.base.Color == nil {
			return ln.S != ""
		}
		_, _, _, a := t.base.Color.RGBA()
		return a != 0
	}
	for _, st := range ln.Styles {
		if st.Object != nil {
			continue
		}
		col := t.runStyle(st.Run).Color
		if col == nil {
			return true
		}
		if _, _, _, a := col.RGBA(); a != 0 {
			return true
		}
	}
	return false
}

// Baseline implements Baseliner: the first line's baseline.
func (t *RichTextWidget) Baseline() (float64, bool) {
	if len(t.para.Lines) == 0 {
		return 0, false
	}
	return t.para.Lines[0].Baseline, true
}

// roleOr returns role, or fallback when it is unset.
func roleOr(role, fallback ggui.Role) ggui.Role { return xutil.Pick(role != "", role, fallback) }

// Paint implements Widget.
func (t *RichTextWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	t.rect = r
	p := &t.para
	align := t.alignment()
	described := func(dst *ggui.Canvas) {
		for _, l := range t.links {
			l.paint(dst, r, align)
		}
	}
	switch {
	case t.selectable:
		// The paragraph's regions go first, so that a link's, registered
		// after them, are on top and take the clicks and the cursor.
		dst.HitPointer(r, t)
		dst.HitKey(r, t)
		if t.area != nil && dst.TakesInput() {
			t.area.painted(t)
		}
		dst.HitCursor(r, ggui.CursorShapeText)
		dst.DescribeNode(r, t, described)
	case p.Text != "" && !dst.Named(r):
		// A widget in the line describes itself; the paragraph is read
		// as the text around it.
		dst.Node(r, ggui.SemanticsNode{Role: roleOr(t.role, ggui.RoleText), Name: t.plain(p.Text)}, described)
	default:
		described(dst)
	}
	// In a SelectionArea the selection shows wherever the focus is: one
	// selection runs through many texts, and only one has the focus.
	// Emit selection fills before the headless dst.Image guard so Probe.Strict
	// verifies selection highlight rects and partial-paint damage.
	if dst != nil && t.selectable && (t.focused || t.area != nil || t.linkSelecting()) && t.ed.HasSelection() {
		lo, hi := t.ed.Selection()
		p.Rects(lo, hi, r.Size.W, align, func(b ggui.Rect) {
			dst.FillRect(ggui.Rct(r.Origin.Add(b.Origin), b.Size), t.selection)
		})
	}
	var overrideColor color.Color
	if t.colorSrc != nil {
		overrideColor = ggui.ResolveColor(readPaintSource(dst, r, t.colorSrc), t.colorEnv)
	}
	if dst == nil {
		// With nothing to draw into, a span's widget is still painted
		// for what it registers.
		if t.hasObjects {
			for i := range p.Lines {
				if i < len(t.lineFlags) && t.lineFlags[i]&lineHasObj == 0 {
					continue
				}
				t.paintObjects(dst, r, &p.Lines[i], r.Origin.X+p.LineX(i, r.Size.W, align))
			}
		}
		return
	}
	scale := sanitizeScale(dst.Scale())
	firstLine, lastLine := 0, len(p.Lines)
	if lastLine > 32 {
		if clip, clipped := dst.ClipBounds(); clipped {
			pad := p.MaxLineH + t.maxEffectReach + 2
			visTop := clip.Origin.Y - r.Origin.Y - pad
			visBot := clip.Origin.Y + clip.Size.H - r.Origin.Y + pad
			firstLine = p.LineAt(visTop)
			for firstLine > 0 && p.Lines[firstLine-1].Baseline+p.Lines[firstLine-1].Descent >= visTop {
				firstLine--
			}
			lastLine = min(len(p.Lines), p.LineAt(visBot)+1)
			for lastLine < len(p.Lines) && p.Lines[lastLine].Baseline-p.Lines[lastLine].Ascent <= visBot {
				lastLine++
			}
		}
	}
	if t.hasEffects {
		t.paintWithEffects(dst, r, align, scale, firstLine, lastLine, overrideColor)
		return
	}
	var batch text.GlyphBatch
	for i := firstLine; i < lastLine; i++ {
		ln := &p.Lines[i]
		// A line wholly outside the clip is not shaped and drawn to be
		// clipped, with a line's height to spare for what reaches past it.
		top, h := ln.Baseline-ln.Ascent, ln.Ascent+ln.Descent
		if !richLineVisible(dst, r, top, h, 0) {
			continue
		}
		x := r.Origin.X + p.LineX(i, r.Size.W, align)
		visible := t.lineHasVisibleText(ln, overrideColor)
		if visible && ln.Width > 0 && (ln.S != "" || len(ln.Pieces) > 0) {
			dst.NoteLoopCover(ggui.Rct(ggui.Pt(x, r.Origin.Y+top), ggui.Sz(ln.Width, h)), overrideColor)
		}
		var flags uint8
		if i < len(t.lineFlags) {
			flags = t.lineFlags[i]
		}
		if flags&lineHasBox != 0 {
			batch.Flush(dst.Image)
			t.paintBoxes(dst, r, ln, x)
		}
		col := func(style int) color.Color {
			if overrideColor != nil {
				return overrideColor
			}
			return t.runStyle(ln.Styles[style].Run).Color
		}
		if visible && dst.Image != nil {
			paragraph.DrawBatch(&batch, dst.Image, &t.pieceOp, paragraph.DrawSpec{
				S: ln.S, Pieces: ln.Pieces, Styles: ln.Styles, Scale: scale, Baseline: ln.Baseline * scale,
			}, col, func(op *text.DrawOptions) {
				op.GeoM.Translate(x*scale, r.Origin.Y*scale)
			})
		}
		if flags&lineHasDeco != 0 {
			batch.Flush(dst.Image)
			t.paintDecorations(dst, r, ln, x)
		}
		if flags&lineHasObj != 0 {
			batch.Flush(dst.Image)
			t.paintObjects(dst, r, ln, x)
		}
	}
	batch.Flush(dst.Image)
}

// richLineVisible records the same damage in both passes. Draws returns
// false without a target, but the line still paints its boxes, decorations
// and embedded widgets and reports loop coverage inside the logical clip.
func richLineVisible(dst *ggui.Canvas, r ggui.Rect, top, h, extra float64) bool {
	line := ggui.Rct(ggui.Pt(r.Origin.X, r.Origin.Y+top), ggui.Sz(r.Size.W, h))
	if dst.Draws(line, h+extra) {
		return true
	}
	return dst.Image == nil && !dst.Visible(line.Grow(h+extra+1/dst.Scale())).Empty()
}

func (t *RichTextWidget) paintWithEffects(dst *ggui.Canvas, r ggui.Rect, align, scale float64, firstLine, lastLine int, overrideColor color.Color) {
	p := &t.para
	// 1. Span background/border boxes sit behind every glyph shadow, outline, and fill.
	if t.hasBoxes {
		for i := firstLine; i < lastLine; i++ {
			if i < len(t.lineFlags) && t.lineFlags[i]&lineHasBox == 0 {
				continue
			}
			ln := &p.Lines[i]
			top, h := ln.Baseline-ln.Ascent, ln.Ascent+ln.Descent
			if !richLineVisible(dst, r, top, h, t.maxEffectReach) {
				continue
			}
			t.paintBoxes(dst, r, ln, r.Origin.X+p.LineX(i, r.Size.W, align))
		}
	}
	// 2. Effect spans (shadow -> outline -> gradient/fill).
	t.paintEffectSpans(dst, r, align, scale, firstLine, lastLine, overrideColor)
	// 3. Plain spans without effects, batched cleanly on top of adjacent glow/outline edges.
	var batch text.GlyphBatch
	for i := firstLine; i < lastLine; i++ {
		ln := &p.Lines[i]
		top, h := ln.Baseline-ln.Ascent, ln.Ascent+ln.Descent
		if !richLineVisible(dst, r, top, h, t.maxEffectReach) {
			continue
		}
		x := r.Origin.X + p.LineX(i, r.Size.W, align)
		col := func(style int) color.Color {
			if overrideColor != nil {
				return overrideColor
			}
			return t.runStyle(ln.Styles[style].Run).Color
		}
		// The effect pass owns the coverage of its spans. In particular a
		// transparent gradient or a shadow alone leaves no solid fill.
		filter := func(style int) bool {
			run := ln.Styles[style].Run
			return (run < 0 || !t.spanHasEffect(p.Runs[run].Span)) && visibleTextColor(col(style))
		}
		for _, piece := range ln.Pieces {
			if !piece.Object && filter(piece.Style) {
				dst.NoteLoopCover(ggui.Rct(ggui.Pt(x+piece.X, r.Origin.Y+top), ggui.Sz(piece.W, h)), nil)
			}
		}
		if dst.Image == nil {
			continue
		}
		paragraph.DrawBatch(&batch, dst.Image, &t.pieceOp, paragraph.DrawSpec{
			S: ln.S, Pieces: ln.Pieces, Styles: ln.Styles, Scale: scale, Baseline: ln.Baseline * scale, PieceFilter: filter,
		}, col, func(op *text.DrawOptions) {
			op.GeoM.Translate(x*scale, r.Origin.Y*scale)
		})
	}
	batch.Flush(dst.Image)
	// 4. Decorations and embedded WidgetSpans.
	for i := firstLine; i < lastLine; i++ {
		var flags uint8
		if i < len(t.lineFlags) {
			flags = t.lineFlags[i]
		}
		if flags&(lineHasDeco|lineHasObj) == 0 {
			continue
		}
		ln := &p.Lines[i]
		top, h := ln.Baseline-ln.Ascent, ln.Ascent+ln.Descent
		if !richLineVisible(dst, r, top, h, t.maxEffectReach) {
			continue
		}
		x := r.Origin.X + p.LineX(i, r.Size.W, align)
		if flags&lineHasDeco != 0 {
			t.paintDecorations(dst, r, ln, x)
		}
		if flags&lineHasObj != 0 {
			t.paintObjects(dst, r, ln, x)
		}
	}
}

func (t *RichTextWidget) spanPieceBounds(r ggui.Rect, align float64, fromLine, toLine, spanIdx int) (bounds ggui.Rect, maxSize float64) {
	p := &t.para
	for i := fromLine; i < toLine; i++ {
		if i < len(t.lineFlags) && t.lineFlags[i]&lineHasFX == 0 {
			continue
		}
		ln := &p.Lines[i]
		x := r.Origin.X + p.LineX(i, r.Size.W, align)
		for _, pc := range ln.Pieces {
			if pc.Object {
				continue
			}
			runIdx := ln.Styles[pc.Style].Run
			if runIdx < 0 || p.Runs[runIdx].Span != spanIdx {
				continue
			}
			rs := t.runStyle(runIdx)
			maxSize = max(maxSize, rs.Size)
			pr := ggui.Rct(
				ggui.Pt(x+pc.X, r.Origin.Y+ln.Baseline-ln.Ascent),
				ggui.Sz(pc.W, ln.Ascent+ln.Descent),
			)
			if bounds.Empty() {
				bounds = pr
			} else {
				bounds = bounds.Union(pr)
			}
		}
	}
	return bounds, maxSize
}

func (t *RichTextWidget) drawSpanInto(img *ggfx.Image, r ggui.Rect, align, scale float64, firstLine, lastLine, spanIdx int, colFn func(*paragraph.Line, int) color.Color, filter text.GlyphFilter) bool {
	if img == nil || img.Bounds().Empty() {
		return false
	}
	p := &t.para
	batch := text.GlyphBatch{Filter: filter}
	defer batch.Flush(img)
	for i := firstLine; i < lastLine; i++ {
		if i < len(t.lineFlags) && t.lineFlags[i]&lineHasFX == 0 {
			continue
		}
		ln := &p.Lines[i]
		x := r.Origin.X + p.LineX(i, r.Size.W, align)
		pieceFilter := func(style int) bool {
			runIdx := ln.Styles[style].Run
			return runIdx >= 0 && p.Runs[runIdx].Span == spanIdx
		}
		paragraph.DrawBatch(&batch, img, &t.pieceOp, paragraph.DrawSpec{
			S: ln.S, Pieces: ln.Pieces, Styles: ln.Styles, Scale: scale, Baseline: ln.Baseline * scale, PieceFilter: pieceFilter,
		}, func(style int) color.Color {
			return colFn(ln, style)
		}, func(op *text.DrawOptions) {
			op.GeoM.Translate(x*scale, r.Origin.Y*scale)
		})
	}
	return batch.HasColored()
}

func (t *RichTextWidget) paintEffectSpans(dst *ggui.Canvas, r ggui.Rect, align, scale float64, firstLine, lastLine int, overrideColor color.Color) {
	p := &t.para
	// Layout emits one run per non-empty span, in resolved style order.
	for runIdx, run := range p.Runs {
		spanIdx := run.Span
		eff := t.effects[spanIdx]
		if !eff.active() {
			continue
		}
		visBounds, maxSize := t.spanPieceBounds(r, align, firstLine, lastLine, spanIdx)
		if visBounds.Empty() {
			continue
		}
		gradBounds := visBounds
		if !eff.gradient.IsZero() && (firstLine > 0 || lastLine < len(p.Lines)) {
			if full, _ := t.spanPieceBounds(r, align, 0, len(p.Lines), spanIdx); !full.Empty() {
				gradBounds = full
			}
		}
		overhang := max(4.0, maxSize*0.35)
		whiteCol := func(*paragraph.Line, int) color.Color { return color.White }
		fill := overrideColor
		if fill == nil {
			fill = t.runStyle(runIdx).Color
		}
		var paintFill func(*ggfx.Image)
		if visibleTextColor(fill) {
			paintFill = func(img *ggfx.Image) {
				t.drawSpanInto(img, r, align, scale, firstLine, lastLine, spanIdx,
					func(*paragraph.Line, int) color.Color { return fill }, text.GlyphsAll)
			}
		}
		paintTextEffectsBridge(
			dst,
			visBounds,
			gradBounds,
			overhang,
			eff.gradient,
			eff.outlineWidth,
			eff.outlineColor,
			eff.shadow,
			func(img *ggfx.Image, mono bool) bool {
				filter := text.GlyphsAll
				if mono {
					filter = text.GlyphsMonochrome
				}
				return t.drawSpanInto(img, r, align, scale, firstLine, lastLine, spanIdx, whiteCol, filter)
			},
			func(img *ggfx.Image) {
				t.drawSpanInto(img, r, align, scale, firstLine, lastLine, spanIdx, whiteCol, text.GlyphsColorOnly)
			},
			paintFill,
		)
	}
}

// paintObjects paints the widgets of the WidgetSpans on the line ln, laid
// in r from x, each in the box the line carries for it.
func (t *RichTextWidget) paintObjects(dst *ggui.Canvas, r ggui.Rect, ln *paragraph.Line, x float64) {
	for _, pc := range ln.Pieces {
		if !pc.Object {
			continue
		}
		run := &t.para.Runs[ln.Styles[pc.Style].Run]
		o := run.Object
		// Inside the padding, which is the object's too.
		padX, padY := t.cur[run.Span].box.objectPad()
		at := ggui.Pt(x+pc.X+padX, r.Origin.Y+ln.Baseline-o.Ascent+padY)
		dst.Paint(t.cur[run.Span].widget, ggui.Rct(at, ggui.Sz(o.W-2*padX, o.Ascent+o.Descent-2*padY)))
	}
}

// paintBoxes fills the backgrounds and draws the borders of the runs on
// the line ln, laid in r from x. A run's box is its text's own height, the
// run's ascent and descent and a little past them, with its padding around
// that. Where a line break cut the run its box is open, as CSS's inline box
// is sliced: square, with no padding and no border across the cut. The box
// of a WidgetSpan is the object the line carries for it, the widget and
// its padding, whatever the size of the text around it.
func (t *RichTextWidget) paintBoxes(dst *ggui.Canvas, r ggui.Rect, ln *paragraph.Line, x float64) {
	for _, pc := range ln.Pieces {
		st := ln.Styles[pc.Style]
		if st.Run < 0 {
			continue
		}
		run := &t.para.Runs[st.Run]
		fill, line := t.backgrounds[run.Span], t.borders[run.Span]
		if fill == nil && line == nil {
			continue
		}
		box := t.cur[run.Span].box
		rs := t.runStyle(st.Run)
		// Without padding of its own a box reaches a little past each
		// piece of its text, and is closed around every one.
		before, after, above := rs.Size*0.12, rs.Size*0.12, 0.0
		left, right := true, true
		if box.padSet {
			before, after, above = pc.Before, pc.After, box.padY
			// Where the run starts and ends as the line shows it, which
			// the padding is at: a line break after its last spaces
			// leaves it whole on the line before.
			starts, ends := pc.Start == st.Start && st.Starts, pc.End == st.End && st.Ends
			left, right = xutil.Pick(pc.RTL, ends, starts), xutil.Pick(pc.RTL, starts, ends)
		}
		radius := xutil.Pick(box.radiusSet, box.radius, rs.Size*0.2)
		at := ggui.Rct(ggui.Pt(x+pc.X-before, r.Origin.Y+ln.Baseline-rs.Size*0.92-above), ggui.Sz(pc.W+before+after, rs.Size*1.18+2*above))
		// The ellipsis that cuts a line short in the widget's run is
		// text, and boxed as text is.
		if o := run.Object; pc.Object && o != nil {
			at = ggui.Rct(ggui.Pt(x+pc.X, r.Origin.Y+ln.Baseline-o.Ascent), ggui.Sz(o.W, o.Ascent+o.Descent))
			left, right = true, true
		}
		var corners ggui.Corners
		if left {
			corners.TopLeft, corners.BottomLeft = radius, radius
		}
		if right {
			corners.TopRight, corners.BottomRight = radius, radius
		}
		dst.FillRounded(at, corners, fill)
		if line == nil {
			continue
		}
		if left && right {
			dst.StrokeRounded(at, corners, box.borderWidth, line)
			continue
		}
		// The border of an open end is drawn past it and cut off there,
		// which leaves the lines above and below running to the cut.
		past := box.borderWidth + 1
		whole := at
		if !left {
			whole.Origin.X -= past
			whole.Size.W += past
		}
		if !right {
			whole.Size.W += past
		}
		cut := ggui.Rct(ggui.Pt(at.Origin.X, at.Origin.Y-1), ggui.Sz(at.Size.W, at.Size.H+2))
		dst.Clip(cut).StrokeRounded(whole, corners, box.borderWidth, line)
	}
}

// paintDecorations underlines and strikes through the runs on the line ln,
// laid in r from x, whose spans ask for it.
func (t *RichTextWidget) paintDecorations(dst *ggui.Canvas, r ggui.Rect, ln *paragraph.Line, x float64) {
	scale := sanitizeScale(dst.Scale())
	for _, pc := range ln.Pieces {
		st := ln.Styles[pc.Style]
		if st.Run < 0 {
			continue
		}
		// A widget is not text to underline or strike through.
		if pc.Object {
			continue
		}
		spanIdx := t.para.Runs[st.Run].Span
		span := t.cur[spanIdx]
		if !span.underline && !span.strike {
			continue
		}
		rs := t.runStyle(st.Run)
		thick := max(1/scale, rs.Size/14)
		var grad ggui.Gradient
		var gradBounds ggui.Rect
		if t.spanHasEffect(spanIdx) && !t.effects[spanIdx].gradient.IsZero() {
			grad = t.effects[spanIdx].gradient
			gradBounds, _ = t.spanPieceBounds(r, t.alignment(), 0, len(t.para.Lines), spanIdx)
		}
		fillDeco := func(dr ggui.Rect) {
			if !grad.IsZero() && !gradBounds.Empty() {
				dst.Clip(dr).FillGradientRect(gradBounds, grad)
				return
			}
			dst.FillRect(dr, rs.Color)
		}
		if span.underline {
			y := r.Origin.Y + ln.Baseline + max(1, rs.Size*0.08)
			fillDeco(ggui.Rct(ggui.Pt(x+pc.X, y), ggui.Sz(pc.W, thick)))
		}
		if span.strike {
			// Through the middle of the lower case letters.
			y := r.Origin.Y + ln.Baseline - rs.Size*0.3
			fillDeco(ggui.Rct(ggui.Pt(x+pc.X, y), ggui.Sz(pc.W, thick)))
		}
	}
}

// spanLink is the control a tappable span is: every box the span covers
// takes the pointer, the first one the focus.
type spanLink struct {
	inter    ggui.Interactive
	w        *RichTextWidget
	span     int
	run      int         // index in w.para.Runs, or -1 for an empty span
	boxes    []ggui.Rect // reused across paints
	pressPos ggui.Point
	dragged  bool
}

func (l *spanLink) HitID() any { return l.inter.HitID() }

func (l *spanLink) Adopt(prev any) {
	if p, ok := prev.(*spanLink); ok {
		l.inter.Adopt(&p.inter)
		return
	}
	l.inter.Adopt(prev)
}

func (t *RichTextWidget) linkSelecting() bool {
	for _, l := range t.links {
		if l.inter.Focused && l.dragged {
			return true
		}
	}
	return false
}

func (l *spanLink) Semantics() (ggui.Role, string) { return l.inter.Semantics() }

func (l *spanLink) ConsumesKey(ev ggui.KeyEvent) bool {
	if l.w.selectable && l.dragged && l.w.ConsumesKey(ev) {
		return true
	}
	return l.inter.ConsumesKey(ev)
}

func (l *spanLink) ClaimsChord(ev ggui.KeyEvent) bool {
	return l.w.selectable && l.dragged && l.w.ClaimsChord(ev)
}

// tap runs the span's OnTap.
func (l *spanLink) tap() {
	if l.span < len(l.w.cur) && l.w.cur[l.span].onTap != nil {
		l.w.cur[l.span].onTap()
	}
}

// HandlePointer implements PointerHandler. Dragging past click slop cancels
// the link tap and, on a selectable paragraph, delegates selection dragging
// to the paragraph so dragging across a link selects text instead of opening
// the link.
func (l *spanLink) HandlePointer(ev ggui.PointerEvent) bool {
	switch ev.Kind {
	case ggui.PointerDown:
		if ev.Button == ggui.MouseButtonLeft {
			l.pressPos = ev.Pos
			l.dragged = false
		}
		return l.inter.Pointer(ev, l.tap)
	case ggui.PointerDrag:
		if ev.Button == ggui.MouseButtonLeft {
			if !l.dragged {
				dx, dy := ev.Pos.X-l.pressPos.X, ev.Pos.Y-l.pressPos.Y
				if dx*dx+dy*dy >= 16 {
					l.dragged = true
					l.inter.Pressed = false
					if l.w.selectable {
						down := ev
						down.Kind = ggui.PointerDown
						down.Pos = l.pressPos
						l.w.HandlePointer(down)
					}
				}
			}
			if l.dragged {
				if l.w.selectable {
					return l.w.HandlePointer(ev)
				}
				return true
			}
		}
		return l.inter.Pointer(ev, l.tap)
	case ggui.PointerCancel:
		if l.dragged && l.w.selectable {
			l.w.HandlePointer(ev)
		}
		l.dragged = false
		return l.inter.Pointer(ev, nil)
	case ggui.PointerUp:
		if l.dragged {
			l.inter.Pressed = false
			if l.w.selectable {
				l.w.HandlePointer(ev)
			}
			return true
		}
		return l.inter.Pointer(ev, l.tap)
	case ggui.PointerTap:
		if l.dragged {
			return true
		}
		return l.inter.Pointer(ev, l.tap)
	}
	return l.inter.Pointer(ev, l.tap)
}

// HandleKey implements KeyHandler.
func (l *spanLink) HandleKey(ev ggui.KeyEvent) {
	if ev.Kind == ggui.KeyBlur {
		l.dragged = false
	}
	if l.w.selectable && l.dragged && ev.Kind == ggui.KeyPress && (l.w.ClaimsChord(ev) || l.w.ConsumesKey(ev)) {
		l.w.HandleKey(ev)
		return
	}
	l.inter.Keyboard(ev, l.tap)
}

// Describe implements Describer: a link that can be pressed and focused.
func (l *spanLink) Describe() ggui.SemanticsNode {
	var url string
	if l.span >= 0 && l.span < len(l.w.cur) {
		url = l.w.cur[l.span].url
	}
	return ggui.SemanticsNode{Role: ggui.RoleLink, Name: l.inter.SemanticName(), Value: url, Actions: ggui.ActionPress | ggui.ActionFocus}
}

// paint registers the span's boxes in a paragraph at r.
func (l *spanLink) paint(dst *ggui.Canvas, r ggui.Rect, align float64) {
	p := &l.w.para
	boxes := l.boxes[:0]
	if l.run >= 0 && l.run < len(p.Runs) {
		run := p.Runs[l.run]
		p.Rects(run.Start, run.End, r.Size.W, align, func(b ggui.Rect) {
			boxes = append(boxes, ggui.Rct(r.Origin.Add(b.Origin), b.Size))
		})
	}
	l.boxes = boxes
	if len(boxes) == 0 {
		l.inter.Focused, l.inter.FocusVisible = false, false
		l.inter.Hovered, l.inter.Pressed = false, false
		l.dragged = false
		return
	}
	all := boxes[0]
	for _, b := range boxes[1:] {
		all = all.Union(b)
	}
	dst.Describe(all, l)
	for i, b := range boxes {
		dst.HitPointer(b, l)
		if i == 0 {
			dst.HitKey(b, l)
		}
		dst.HitCursor(b, ggui.CursorShapePointer)
	}
	if l.inter.Focused && l.inter.FocusVisible && dst != nil && dst.Image != nil {
		col := l.w.base.Color
		if l.run >= 0 && l.run < len(l.w.styles) {
			col = l.w.styles[l.run].Color
		}
		for _, b := range boxes {
			dst.StrokeRoundRect(ggui.Rct(b.Origin.Add(ggui.Pt(-2, -1)), ggui.Sz(b.Size.W+4, b.Size.H+2)), 2, 1, col)
		}
	}
}

// Selectable lets the reader select the paragraph's text and copy it: a
// drag selects from where it began, a double click a word, a triple click
// the line, a Shift-click extends; once a click has focused it ⌘A or
// Ctrl+A selects everything and ⌘C or Ctrl+C copies the selection. The
// selection is drawn in the Env's EditorStyle Selection color while the
// text has the focus. It stays out of the Tab order.
func (t *RichTextWidget) Selectable() *RichTextWidget {
	defer property.Watch(&t.props, &t.selectable)()
	t.selectable = true
	return t
}

// Selectable makes the text selectable and copyable, as
// RichTextWidget.Selectable does.
func (t *TextWidget) Selectable() *TextWidget {
	if t.rich == nil {
		t.rich = &selectableText{w: RichTextWidget{wrap: true}}
		t.rich.w.Selectable()
		t.props.Changed()
	}
	return t
}

// Selection returns the selected byte range of Text, lo <= hi; lo == hi
// when nothing is selected.
func (t *RichTextWidget) Selection() (lo, hi int) { return t.ed.Selection() }

// SelectedText returns the selected text as it is copied: each widget set
// in it as its span's Alt, which is nothing unless set.
func (t *RichTextWidget) SelectedText() string {
	lo, hi := t.ed.Selection()
	return t.copied(lo, hi)
}

// copied is the paragraph's text from lo to hi as it is copied: the
// character that stands in it for each WidgetSpan replaced by the span's
// Alt.
func (t *RichTextWidget) copied(lo, hi int) string {
	s := t.para.Text
	if !t.hasObjects {
		return s[lo:hi]
	}
	var b strings.Builder
	for i := range t.para.Runs {
		r := &t.para.Runs[i]
		if r.Object == nil || r.Start < lo || r.End > hi {
			continue
		}
		b.WriteString(s[lo:r.Start])
		b.WriteString(t.cur[r.Span].alt)
		lo = r.End
	}
	b.WriteString(s[lo:hi])
	return b.String()
}

// uncopied maps the range lo to hi of copied(0, len(Text)) back to the
// paragraph's text: a range that reaches into a WidgetSpan's Alt takes in
// the whole of the widget, which is selected whole or not at all.
func (t *RichTextWidget) uncopied(lo, hi int) (int, int) {
	if !t.hasObjects {
		lo = xutil.Clamp(lo, 0, len(t.para.Text))
		hi = xutil.Clamp(hi, lo, len(t.para.Text))
		return lo, hi
	}
	empty := lo >= hi
	if empty {
		hi = lo
	}
	grown := 0 // how much longer the copy is than the text, so far
	from, to := lo, hi
	fromSet, toSet := false, false
	for i := range t.para.Runs {
		r := &t.para.Runs[i]
		if r.Object == nil {
			continue
		}
		start := r.Start + grown // of the Alt, in the copy
		end := start + len(t.cur[r.Span].alt)
		if !fromSet && (lo < end || empty && lo <= start) {
			from, fromSet = min(lo, start)-grown, true
		}
		if !toSet && hi <= start {
			to, toSet = hi-grown, true
		}
		if !toSet && hi <= end {
			to, toSet = r.End, true
		}
		grown = end - r.End
	}
	if !fromSet {
		from = lo - grown
	}
	if !toSet {
		to = hi - grown
	}
	from = xutil.Clamp(from, 0, len(t.para.Text))
	to = xutil.Clamp(to, from, len(t.para.Text))
	return from, to
}

// snapCluster clamps i into s and back to the start of the grapheme cluster
// containing i, so selections never split UTF-8 sequences, combining marks,
// ZWJ emoji, regional indicators, or CRLF pairs.
func snapCluster(s string, i int) int {
	if i <= 0 {
		return 0
	}
	if i >= len(s) {
		return len(s)
	}
	return grapheme.Prev(s, grapheme.Next(s, i))
}

// plain is s, the paragraph's text or a part of it, without the character
// that stands in it for each WidgetSpan: a widget is no text to read, and
// describes itself.
func (t *RichTextWidget) plain(s string) string {
	if !t.hasObjects {
		return s
	}
	return strings.ReplaceAll(s, paragraph.ObjectText, "")
}

// plainOffset maps the byte offset b in the paragraph's text to the same
// place in what plain returns for it.
func (t *RichTextWidget) plainOffset(b int) int {
	if !t.hasObjects {
		return b
	}
	return b - len(paragraph.ObjectText)*strings.Count(t.para.Text[:b], paragraph.ObjectText)
}

// textOffset maps the byte offset n in the plain text back to the
// paragraph's, before a widget that stands there: the inverse of
// plainOffset.
func (t *RichTextWidget) textOffset(n int) int {
	if !t.hasObjects {
		return n
	}
	s, i := t.para.Text, 0
	for n > 0 && i < len(s) {
		if strings.HasPrefix(s[i:], paragraph.ObjectText) {
			i += len(paragraph.ObjectText)
			continue
		}
		i++
		n--
	}
	return i
}

// layoutRich lays a Selectable Text out as a one-span RichText in style,
// the Text's own merged onto the one it inherits.
func (t *TextWidget) layoutRich(c ggui.Constraints, env ggui.Env, style ggui.TextStyle) ggui.Size {
	r := &t.rich.w
	sp := Span(t.value)
	if t.opts != nil {
		sp.effects = t.opts.effects
	}
	if len(r.cur) != 1 || !sameSpan(r.cur[0], sp) {
		r.spans.Set([]TextSpan{sp})
	}
	r.style = style
	if t.opts != nil {
		r.colorSrc = t.opts.colorSrc
	} else {
		r.colorSrc = nil
	}
	r.colorEnv = env
	r.wrap, r.ellipsis, r.maxLines = t.wrap, t.ellipsis, t.maxLines
	r.align, r.alignSet, r.role = t.align, t.alignSet, t.role
	return r.Layout(c, env)
}

// Describe implements Describer: text whose selection a screen reader can
// read and move.
func (t *RichTextWidget) Describe() ggui.SemanticsNode {
	lo, hi := t.ed.Selection()
	return ggui.SemanticsNode{
		Role:     roleOr(t.role, ggui.RoleText),
		Name:     t.plain(t.para.Text),
		Actions:  ggui.ActionFocus | ggui.ActionSetSelection,
		SelStart: t.plainOffset(lo),
		SelEnd:   t.plainOffset(hi),
	}
}

// Act implements Actor: a screen reader moves the selection.
func (t *RichTextWidget) Act(a ggui.SemanticsAction) bool {
	if a.Kind != ggui.ActionSetSelection || !t.selectable {
		return false
	}
	t.ed.MoveTo(snapCluster(t.ed.Text, t.textOffset(a.SelStart)), false)
	t.ed.MoveTo(snapCluster(t.ed.Text, t.textOffset(a.SelEnd)), true)
	return true
}

// TabStop implements TabStopper: selectable text is focused by a click,
// never by Tab.
func (t *RichTextWidget) TabStop() bool { return false }

// ConsumesKey implements KeyConsumer: Escape clears a selection, and the
// arrows move one; with nothing selected Escape passes on.
func (t *RichTextWidget) ConsumesKey(ev ggui.KeyEvent) bool {
	if ev.Kind != ggui.KeyPress {
		return false
	}
	switch ev.Key {
	case ggui.KeyEscape:
		return t.ed.HasSelection() || t.area != nil && (t.area.spans || t.area.hasSelection())
	case ggui.KeyArrowLeft, ggui.KeyArrowRight, ggui.KeyHome, ggui.KeyEnd:
		return ev.Mods.Shift
	}
	return false
}

// ClaimsChord implements ChordClaimer: select-all and copy stay with the
// focused text, ahead of a shortcut on the same chord.
func (t *RichTextWidget) ClaimsChord(ev ggui.KeyEvent) bool {
	return ev.Kind == ggui.KeyPress && t.selectable && ev.Mods.Cmd() && (ev.Key == ggui.KeyA || ev.Key == ggui.KeyC)
}

// HandleKey implements KeyHandler.
func (t *RichTextWidget) HandleKey(ev ggui.KeyEvent) {
	switch ev.Kind {
	case ggui.KeyFocus:
		t.focused = true
	case ggui.KeyBlur:
		t.focused = false
	case ggui.KeyPress:
		t.key(ev.Key, ev.Mods)
	}
}

// key applies one key press: the clipboard chords, Escape, which clears
// the selection, and Shift with an arrow, Home or End, which extends it.
func (t *RichTextWidget) key(k ggui.KeyboardKey, m ggui.Mods) {
	switch k {
	case ggui.KeyA, ggui.KeyC:
		if m.Cmd() {
			t.clipboardKey(k)
		}
	case ggui.KeyEscape:
		if t.area != nil {
			t.area.clear(nil)
		}
		t.ed.MoveTo(t.ed.Caret, false)
	case ggui.KeyArrowLeft, ggui.KeyArrowRight:
		if m.Shift {
			t.ed.MoveBy(xutil.Pick(k == ggui.KeyArrowLeft, -1, 1), wordWise(m), true)
		}
	case ggui.KeyHome, ggui.KeyEnd:
		if m.Shift {
			t.ed.MoveTo(xutil.Pick(k == ggui.KeyHome, 0, len(t.ed.Text)), true)
		}
	}
}

// clipboardKey runs the chord ClaimsChord claims for k: select-all for A,
// copy for C, on the SelectionArea the text is in, else on the text
// itself.
func (t *RichTextWidget) clipboardKey(k ggui.KeyboardKey) {
	switch {
	case k == ggui.KeyA && t.area != nil:
		t.area.selectAll()
	case k == ggui.KeyA:
		t.ed.SelectAll()
	case t.area != nil:
		if sel := t.area.SelectedText(); sel != "" {
			ggui.CurrentClipboard().Write(sel)
		}
	case t.ed.HasSelection():
		ggui.CurrentClipboard().Write(t.SelectedText())
	}
}

// HandlePointer implements PointerHandler: a press places the selection's
// start, a drag extends it, and repeated clicks select a word, then the
// line.
func (t *RichTextWidget) HandlePointer(ev ggui.PointerEvent) bool {
	if ev.Kind == ggui.PointerCancel {
		t.clicks = textedit.Clicks{} // end selection drag, keep the selection
		return true
	}
	if t.area != nil {
		return t.area.pointer(t, ev)
	}
	switch ev.Kind {
	case ggui.PointerDown:
		if ev.Button != ggui.MouseButtonLeft {
			return false
		}
		t.clicks.Press(&t.ed, ggui.ClockTime(), ev.Pos, t.offsetAt, ev.Mods.Shift)
		return true
	case ggui.PointerDrag:
		t.clicks.Drag(&t.ed, ev.Pos, t.offsetAt)
		return true
	case ggui.PointerUp, ggui.PointerTap, ggui.PointerMove, ggui.PointerEnter, ggui.PointerExit:
		ggui.NoRepaint() // taken so that nothing beneath answers, changing nothing
		return true
	}
	return false
}

// CaptureTouchDrag implements TouchDragCapturer: a touch drag that began
// on selectable text selects rather than scrolls.
func (t *RichTextWidget) CaptureTouchDrag() bool { return t.selectable }

// CaptureDrag implements ggui.DragCapturer: a selection dragged in text
// inside a drag source selects rather than drags the source.
func (t *RichTextWidget) CaptureDrag() bool { return t.selectable }

// offsetAt returns the text offset nearest the window point at.
func (t *RichTextWidget) offsetAt(at ggui.Point) int {
	return t.para.OffsetAt(ggui.Pt(at.X-t.rect.Origin.X, at.Y-t.rect.Origin.Y), t.rect.Size.W, t.alignment())
}

// Adopt implements Adopter: a rebuilt paragraph at the same place keeps
// the previous one's focus and, while the text is the same, its selection.
// Each paragraph acquires its own references to shared mounts during layout.
func (t *RichTextWidget) Adopt(prev any) {
	p, ok := prev.(*RichTextWidget)
	if !ok || p == t {
		return
	}
	t.focused = p.focused
	t.clicks = p.clicks
	if p.ed.Text == t.ed.Text {
		t.ed.Anchor, t.ed.Caret = p.ed.Anchor, p.ed.Caret
	}
}
