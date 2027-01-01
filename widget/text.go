package widget

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strconv"

	"github.com/ggstaxx/ggfx"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/inspect"
	"github.com/ironpark/ggui/internal/bridge"
	"github.com/ironpark/ggui/internal/fontsys"
	"github.com/ironpark/ggui/internal/paragraph"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/textlayout"
	"github.com/ironpark/ggui/internal/third_party/text"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/internal/xutil"
	"github.com/ironpark/ggui/property"
)

// textBidi is a Text's lines in visual order, for the lines that need
// reordering: every line in a right-to-left paragraph, and a line holding
// right-to-left text in a left-to-right one. Other lines draw as they are.
//
// A Text keeps one only once it is laid out under DirRTL or with a line
// that needs reordering; most never do.
type textBidi struct {
	dir     ggui.TextDirection
	lang    string
	key     wrapKey
	laid    bool
	lines   [][]paragraph.Piece     // nil for a line drawn as it is
	styles  [][]paragraph.LineStyle // each reordered line's styles
	pieceOp text.DrawOptions        // reused by paragraph.Draw, which would allocate one a paint
}

// layoutBidi orders the lines Layout just wrapped for the Env's direction.
// rewrapped says the lines changed since the last call.
func (t *TextWidget) layoutBidi(env ggui.Env, rewrapped bool) {
	dir := env.Direction()
	if t.bidi == nil {
		// Under DirLTR, lines with no right-to-left text draw as they
		// are, whatever the language: they need no textBidi until the
		// lines or the direction change.
		if dir != ggui.DirRTL && (!rewrapped || !slices.ContainsFunc(t.lines, paragraph.HasRTL)) {
			return
		}
		t.bidi = new(textBidi)
	}
	b := t.bidi
	lang := env.Language()
	if !rewrapped && b.laid && b.dir == dir && b.lang == lang && b.key == t.wrapped {
		return
	}
	b.laid, b.dir, b.lang, b.key = true, dir, lang, t.wrapped
	b.lines, b.styles = b.lines[:0], b.styles[:0]
	rtl := dir == ggui.DirRTL
	for _, line := range t.lines {
		if !paragraph.NeedsBidi(line, rtl) {
			b.lines, b.styles = append(b.lines, nil), append(b.styles, nil)
			continue
		}
		styles := t.lineStyles(line)
		b.lines, b.styles = append(b.lines, paragraph.LayoutLine(line, styles, rtl, lang)), append(b.styles, styles)
	}
}

// sanitizeScale returns s when it is a finite positive display scale, else 1.
func sanitizeScale(s float64) float64 {
	if s > 0 && !math.IsNaN(s) && !math.IsInf(s, 0) {
		return s
	}
	return 1
}

// lineStyles is a line of a Text in its one style, scaled to the physical
// display scale the lines were wrapped at so bidi measurement matches paint.
func (t *TextWidget) lineStyles(line string) []paragraph.LineStyle {
	st, _ := t.engine()
	st.Size *= sanitizeScale(t.wrapped.scale)
	return []paragraph.LineStyle{{Start: 0, End: len(line), Style: st}}
}

// paintBidi draws line i in visual order, aligned at align in r, and
// reports whether it did; a line that needs no reordering is left to the
// caller.
func (t *TextWidget) paintBidi(batch *text.GlyphBatch, dst *ggui.Canvas, img *ggfx.Image, i int, r ggui.Rect, align float64, col color.Color, radians float64) bool {
	if t.bidi == nil || i >= len(t.bidi.lines) || t.bidi.lines[i] == nil {
		return false
	}
	ps, line := t.bidi.lines[i], t.lines[i]
	bidiScale := sanitizeScale(t.bidi.key.scale)
	scale := sanitizeScale(dst.Scale())
	lw := paragraph.Width(ps) / bidiScale
	x := r.Origin.X + (r.Size.W-lw)*align
	y := t.lineY(r, i)
	if line != "" && lw > 0 {
		lineBox := ggui.Rct(ggui.Pt(x, y), ggui.Sz(lw, t.spacing()))
		if radians != 0 {
			lineBox = rotatedAABB(lineBox, r.Center(), radians)
		}
		dst.NoteLoopCover(lineBox, col)
	}
	baseline := t.faceAt(scale).Metrics().HAscent
	placeFn := func(op *text.DrawOptions) { op.GeoM.Translate(x*scale, y*scale) }
	if radians != 0 {
		center := r.Center()
		placeFn = func(op *text.DrawOptions) {
			op.GeoM.Translate((x-center.X)*scale, (y-center.Y)*scale)
			op.GeoM.Rotate(radians)
			op.GeoM.Translate(center.X*scale, center.Y*scale)
		}
	}
	paragraph.DrawBatch(batch, img, &t.bidi.pieceOp, paragraph.DrawSpec{
		S: line, Pieces: ps, Styles: t.bidi.styles[i], Scale: scale / bidiScale, Baseline: baseline,
	}, func(int) color.Color { return col }, placeFn)
	return true
}

// PaintRotated paints already-laid-out text clockwise around the center of r.
// It uses the regular glyph cache without allocating an intermediate image.
// Layout is unchanged; the caller reserves space for the rotated bounds.
func (t *TextWidget) PaintRotated(dst *ggui.Canvas, r ggui.Rect, radians float64) {
	if radians == 0 {
		t.Paint(dst, r)
		return
	}
	if math.IsNaN(radians) || math.IsInf(radians, 0) {
		return
	}
	t.paintLines(dst, r, radians)
}

// TextWidget draws text, wrapping it to the width it is given. Build one
// with Text. Its style is resolved at layout: the Env's inherited TextStyle,
// then the widget's own setters on top, then built-in defaults for whatever
// is still unset.
type TextWidget struct {
	widgetseal.Impl

	// Pointer-bearing fields are grouped at offset 0 so GC ptrdata stops at
	// resolved.Color instead of scanning the trailing scalar layout cache.
	opts  *textOpts       // set by dynamic Textf, BindContent, StyleKey, BindColor, BindSize
	bidi  *textBidi       // the lines in visual order, when the direction or the text needs it
	rich  *selectableText // what a Selectable Text lays out and paints as
	value string
	role  ggui.Role
	lines []string
	// glyphs are each line's compact (32 B) glyphs laid out at glyphScale,
	// font generation glyphGen, and face glyphFace, kept until the lines are
	// wrapped again: a frame that draws them as they were, as a scroll's does,
	// lays none out. glyphScale == 0 means the cache is empty or invalidated.
	glyphFace text.Face
	glyphs    [][]text.CachedGlyph
	widths    []float64
	style     ggui.TextStyle
	resolved  ggui.TextStyle

	// Pure-scalar fields below: zero pointers.
	props property.Owner
	// Layout caches the wrapped lines, their widths and the size they add up
	// to, and re-measures only when the text, the face or the width it must
	// fit in changes.
	wrapped    wrapKey
	natural    ggui.Size
	align      float64
	glyphScale float64
	glyphGen   uint64
	ascent     float64 // the first baseline, below the top
	lead       float64 // from the top to the first line's glyphs, in a line box; negative when they are taller than a line
	maxLines   int
	formatted  bool
	wrap       bool
	ellipsis   bool
	truncated  bool // the last layout cut a line short or left lines out
	oneLine    bool // the last layout set the whole text, as it is, on one line
	alignSet   bool
	lineBox    bool // a line height was set: every line is a box of it
	wrapDirty  bool // text, style, or wrap settings changed since wrapped
}

type textEmojiRun struct {
	glyphs []text.LazyGlyph
	dx     float64
	dy     float64
}

// textOpts are the setters of a Text that few Texts call, kept apart so
// that the rest do not carry them.
type textOpts struct {
	format          string
	formatArgs      []any
	contentSrc      ggui.Readable[string]
	styleKey        ggui.EnvKey[ggui.TextStyle]
	styleFallback   ggui.TextStyle
	colorSrc        ggui.Source[color.Color]
	sizeSrc         ggui.Source[float64]
	lazyGlyphs      [][]text.LazyGlyph // fallback per-line cache when a MultiFace line uses a non-primary face
	emojiRuns       [][]textEmojiRun   // per-line cached shaped runs when a line may contain color emoji
	env             ggui.Env
	effects         textEffects
	resolvedEffects textEffects
	effectsResolved bool
}

// options returns the Text's textOpts, making them on first use.
func (t *TextWidget) options() *textOpts {
	if t.opts == nil {
		t.opts = new(textOpts)
	}
	return t.opts
}

// selectableText is the RichText a Selectable Text lays out and paints
// as, and the width and Env it last laid out in, to lay its lines out
// when rotated.
type selectableText struct {
	w    RichTextWidget
	maxW float64
	env  ggui.Env
}

// wrapKey is the external input textlayout.Wrap was last run with (font
// generation, width limit, and display scale). Changes to text, resolved
// style, or wrap settings mark wrapDirty directly so wrapKey carries no
// duplicate strings or pointers.
type wrapKey struct {
	generation uint64
	maxW       float64
	scale      float64
}

// Text draws s in the inherited style, wrapping at spaces when it is wider
// than the space it gets.
func Text(s string) *TextWidget {
	return (&TextWidget{wrap: true}).Content(s)
}

// StyleKey selects an inherited text style, merged below explicit setters.
// An optional fallback is used when the environment has no value for key.
func (t *TextWidget) StyleKey(key ggui.EnvKey[ggui.TextStyle], fallback ...ggui.TextStyle) *TextWidget {
	o := t.options()
	defer property.Watch(&t.props, &o.styleKey)()
	defer property.Watch(&t.props, &o.styleFallback)()
	o.styleKey = key
	o.styleFallback = ggui.TextStyle{}
	if len(fallback) > 0 {
		o.styleFallback = fallback[0]
	}
	return t
}

// Role sets the accessibility role; the default is RoleText.
func (t *TextWidget) Role(role ggui.Role) *TextWidget {
	defer property.Watch(&t.props, &t.role)()
	t.role = role
	return t
}

// TextOf borrows r and follows it during layout without owning a subscription.
func TextOf(r ggui.Readable[string]) *TextWidget { return Text("").BindContent(r) }

// hasDynamicFormatArg reports whether any argument in args is a reactive or
// environment-dependent reader that ggui.FormatEnv resolves dynamically.
func hasDynamicFormatArg(args []any) bool {
	for _, arg := range args {
		if arg == nil {
			continue
		}
		if _, ok := arg.(reactive.AnyReader); ok {
			return true
		}
		if _, ok := arg.(reactive.ContextualAny); ok {
			return true
		}
	}
	return false
}

// formatStatic formats a static argument slice outside Textf so go vet's
// printf-wrapper inference does not reject reactive Source/Lifted arguments
// passed to Textf.
func formatStatic(format string, args []any) string {
	return fmt.Sprintf(format, args...)
}

// Textf formats during layout, reading Source/Lifted arguments in the widget's
// Env and AnyReader arguments via GetAny like [ggui.Sprintf]. It validates
// arguments immediately, copies args, and creates no computation; construction
// needs no owner. When all arguments are static literals, Textf formats once
// at construction so Layout allocates nothing.
func Textf(format string, args ...any) *TextWidget {
	ggui.ValidateFormatArgs("Textf", args)
	if !hasDynamicFormatArg(args) {
		return Text(formatStatic(format, args))
	}
	t := Text("")
	o := t.options()
	o.format = format
	o.formatArgs = append([]any(nil), args...)
	t.formatted = true
	return t
}

// Style merges ts onto the widget's own style.
func (t *TextWidget) Style(ts ggui.TextStyle) *TextWidget {
	defer property.Watch(&t.props, &t.style)()
	t.style = t.style.Merge(ts)
	return t
}

// Color sets the text color and detaches any BindColor source; nil inherits.
// Changing one color for another is paint-only, so a control can recolor its
// label as the pointer moves over it without laying it out again.
func (t *TextWidget) Color(c color.Color) *TextWidget {
	hadSrc := false
	if t.opts != nil && t.opts.colorSrc != nil {
		t.opts.colorSrc = nil
		hadSrc = true
	}
	if hadSrc || t.rich != nil || (c == nil) != (t.style.Color == nil) || ggui.IsEnvColor(c) || ggui.IsEnvColor(t.style.Color) {
		defer property.Watch(&t.props, &t.style)()
		if hadSrc {
			t.props.Changed()
		}
	}
	t.style.Color = c
	return t
}

// BindColor follows a non-nil text color source on the Paint channel,
// triggering a partial repaint without re-running Layout when it changes.
func (t *TextWidget) BindColor(src ggui.Source[color.Color]) *TextWidget {
	property.Require(src, "BindColor")
	o := t.options()
	if !property.Same(o.colorSrc, src) {
		o.colorSrc = src
		t.props.Changed()
	}
	return t
}

// Gradient fills the text's monochrome glyphs with g across the text's own
// box while preserving color emoji in their original colors. Passing a zero
// Gradient clears it and restores solid Color rendering.
func (t *TextWidget) Gradient(g ggui.Gradient) *TextWidget {
	o := t.options()
	if !o.effects.gradient.Equal(g) {
		o.effects.gradient = g
		o.effectsResolved = false
		t.props.Changed()
	}
	return t
}

// Outline draws a circular stroke of width logical pixels in c behind the
// text's glyphs. Passing width <= 0 or a nil color clears the outline.
func (t *TextWidget) Outline(width float64, c color.Color) *TextWidget {
	if !(width > 0) || !finiteFloat64(width) || c == nil {
		width, c = 0, nil
	}
	o := t.options()
	if !sameFloat64(o.effects.outlineWidth, width) || !sameColorValue(o.effects.outlineColor, c) {
		o.effects.outlineWidth = width
		o.effects.outlineColor = c
		o.effectsResolved = false
		t.props.Changed()
	}
	return t
}

// Shadow draws a glyph-shaped shadow or glow behind the text. A zero Offset
// with positive Blur produces a glow around the glyphs; a nil Color clears
// the shadow.
func (t *TextWidget) Shadow(s ggui.ShadowStyle) *TextWidget {
	o := t.options()
	if !sameShadowStyleValue(o.effects.shadow, s) {
		o.effects.shadow = s
		o.effectsResolved = false
		t.props.Changed()
	}
	return t
}

// Font sets the face; nil inherits.
func (t *TextWidget) Font(f *ggui.Font) *TextWidget {
	defer property.Watch(&t.props, &t.style)()
	t.style.Font = f
	return t
}

// Weight sets the font weight, drawn with the Font's face nearest it; zero
// inherits.
func (t *TextWidget) Weight(w ggui.FontWeight) *TextWidget {
	defer property.Watch(&t.props, &t.style)()
	t.style.Weight = w
	return t
}

// Italic draws the text in its font's italic; see ggui.TextStyle.Italic.
func (t *TextWidget) Italic() *TextWidget {
	defer property.Watch(&t.props, &t.style)()
	t.style.Italic = ggui.ItalicOn
	return t
}

// Normal draws the text upright, overriding any inherited italic style;
// see ggui.TextStyle.Italic.
func (t *TextWidget) Normal() *TextWidget {
	defer property.Watch(&t.props, &t.style)()
	t.style.Italic = ggui.ItalicNormal
	return t
}

// Size sets the font size in pixels and detaches any BindSize source.
func (t *TextWidget) Size(px float64) *TextWidget {
	defer property.Watch(&t.props, &t.style)()
	if t.opts != nil && t.opts.sizeSrc != nil {
		t.opts.sizeSrc = nil
		t.props.Changed()
	}
	t.style.Size = px
	return t
}

// BindSize follows a non-nil font size source during layout without rebuilding
// the text widget.
func (t *TextWidget) BindSize(src ggui.Source[float64]) *TextWidget {
	property.Require(src, "BindSize")
	o := t.options()
	if !property.Same(o.sizeSrc, src) {
		o.sizeSrc = src
		t.props.Changed()
	}
	return t
}

// LineHeight sets the height of a line as a multiple of Size, as CSS's
// line-height does: every line is a box that high with its glyphs centered
// in it, so one line at LineHeight(1) is exactly Size high whatever the
// font's own ascent and descent, which then reach a little past it. Text
// that no line height was set for, its own or an inherited one, is as tall
// as its glyphs, with 1.2 times the size between baselines.
func (t *TextWidget) LineHeight(mult float64) *TextWidget {
	defer property.Watch(&t.props, &t.style)()
	t.style.LineHeight = mult
	return t
}

// Tracking sets the space added after each letter as a multiple of Size,
// as CSS letter-spacing in em: negative sets the text tighter. Zero
// inherits.
func (t *TextWidget) Tracking(em float64) *TextWidget {
	defer property.Watch(&t.props, &t.style)()
	t.style.Tracking = em
	return t
}

// Content replaces any literal, reader or formatted source and refreshes
// measurement when needed. Call it on the UI goroutine.
func (t *TextWidget) Content(s string) *TextWidget {
	var hadSrc bool
	if t.opts != nil {
		hadSrc = t.opts.contentSrc != nil
		t.opts.contentSrc = nil
		t.opts.format, t.opts.formatArgs = "", nil
	}
	valueChanged := t.value != s
	changed := hadSrc || t.formatted || valueChanged
	t.formatted = false
	t.value = s
	if valueChanged {
		t.wrapDirty = true
	}
	if changed {
		t.props.Changed()
	}
	return t
}

// BindContent follows r during layout without owning a subscription.
func (t *TextWidget) BindContent(r ggui.Readable[string]) *TextWidget {
	property.Require(r, "BindContent")
	o := t.options()
	changed := !property.Same(o.contentSrc, r) || t.formatted
	o.contentSrc = r
	t.formatted = false
	o.format, o.formatArgs = "", nil
	if changed {
		t.props.Changed()
	}
	return t
}

// NoWrap keeps the text on one line per hard line break, however wide.
func (t *TextWidget) NoWrap() *TextWidget {
	defer property.Watch(&t.props, &t.wrap)()
	if t.wrap {
		t.wrap = false
		t.wrapDirty = true
	}
	return t
}

// Ellipsis ends a line too wide for the widget with "…" instead of letting it
// run past the edge: with NoWrap, every line wider than the width it gets.
// A screen reader still reads the whole text.
func (t *TextWidget) Ellipsis() *TextWidget {
	defer property.Watch(&t.props, &t.ellipsis)()
	if !t.ellipsis {
		t.ellipsis = true
		t.wrapDirty = true
	}
	return t
}

// MaxLines shows at most n lines, ending the last with "…" when the text
// goes on past it; 0 shows them all. MaxLines(1) with wrapping on is one
// line cut to the width. A screen reader still reads the whole text.
func (t *TextWidget) MaxLines(n int) *TextWidget {
	defer property.Watch(&t.props, &t.maxLines)()
	n = max(n, 0)
	if t.maxLines != n {
		t.maxLines = n
		t.wrapDirty = true
	}
	return t
}

// Align places each line within the widget's width by fraction: 0 is left,
// 0.5 centered, 1 right. Unset, lines start at the reading direction's
// start: the left, or the right under DirRTL.
func (t *TextWidget) Align(x float64) *TextWidget {
	defer property.Watch(&t.props, &t.align)()
	defer property.Watch(&t.props, &t.alignSet)()
	t.align, t.alignSet = x, true
	return t
}

// current is the resolved style from the last Layout, or the widget's own
// style over the defaults before any Layout has run.
//
// An EnvColor is kept as it is then, with no Env to resolve it in, and
// paints its RGBA.
func (t *TextWidget) current() ggui.TextStyle {
	if t.resolved.Font == nil {
		st := ggui.Env{}.ResolveText(t.style)
		if t.style.Color != nil {
			st.Color = t.style.Color
		}
		return st
	}
	return t.resolved
}

// engine is the current style as the text engine sets text in it, and the
// generation of its fonts.
// textEngineStyle is the root package's: see bridge.TextEngineStyle.
var textEngineStyle = bridge.TextEngineStyle.(func(ggui.TextStyle) (paragraph.Style, uint64))

func (t *TextWidget) engine() (paragraph.Style, uint64) { return textEngineStyle(t.current()) }

// dir is the direction the lines were last ordered for: DirLTR, unless
// they were laid out in another.
func (t *TextWidget) dir() ggui.TextDirection {
	if t.bidi == nil {
		return ggui.DirLTR
	}
	return t.bidi.dir
}

// startAlign is where a line of text starts by default: the left edge, or
// the right one under DirRTL.
func startAlign(d ggui.TextDirection) float64 {
	if d == ggui.DirRTL {
		return 1
	}
	return 0
}

// faceAt returns the face at the resolved size times scale, so that on a
// HiDPI Canvas glyphs are rasterized at full resolution instead of scaled up.
func (t *TextWidget) faceAt(scale float64) text.Face {
	st, _ := t.engine()
	return faceOf(st, scale)
}

// faceOf is the face text in st is drawn in at scale times its size, its
// tracking with it.
func faceOf(st paragraph.Style, scale float64) text.Face {
	size := st.Size * scale
	return st.Font.SpacedFaceFor(size, st.Weight, st.Tracking*size, st.Emoji)
}

// spacing is the distance between baselines. It is rounded as it is
// returned, whether or not it is inlined: fused into the sums Layout makes
// of it, it would come out a rounding error off, and a line box of 20
// would be 20.000000000000004 tall.
func (t *TextWidget) spacing() float64 {
	st := t.current()
	return float64(st.Size * st.LineHeight)
}

// Layout implements Widget.
func (t *TextWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer t.props.Layout().EndLayout()
	prevValue := t.value
	prevResolved := t.resolved
	prevLineBox := t.lineBox
	var style ggui.TextStyle
	ts := t.style
	if o := t.opts; o != nil {
		o.env = env
		if t.formatted {
			t.value = ggui.FormatEnv(env, o.format, o.formatArgs)
		} else if o.contentSrc != nil {
			t.value = reactive.Get(o.contentSrc)
		}
		var ok bool
		style, ok = env.Get(o.styleKey)
		if !ok {
			style = o.styleFallback
		}
		if o.sizeSrc != nil {
			ts.Size = reactive.Get(o.sizeSrc)
		}
		o.resolvedEffects = o.effects.resolve(env)
		o.effectsResolved = true
	}
	own := style.Merge(ts)
	t.resolved = env.ResolveText(own)
	t.lineBox = lineHeightSet(env, own)
	if t.value != prevValue || t.lineBox != prevLineBox ||
		t.resolved.Font != prevResolved.Font ||
		t.resolved.Weight != prevResolved.Weight ||
		t.resolved.Size != prevResolved.Size ||
		t.resolved.LineHeight != prevResolved.LineHeight ||
		t.resolved.Tracking != prevResolved.Tracking ||
		t.resolved.Italic != prevResolved.Italic {
		t.wrapDirty = true
	}
	if t.rich != nil {
		// A Selectable Text lays out and paints as its RichText. Only
		// PaintRotated draws the lines, so they wait for it.
		t.rich.maxW, t.rich.env = c.MaxW, env
		return t.layoutRich(c, env, own)
	}
	t.layoutLines(c.MaxW, env, sanitizeScale(ggui.CurrentScale()))
	return c.Constrain(t.natural)
}

// lineHeightSet reports whether text in style s under env was given a line
// height, by s or by a style it inherits, rather than left the default:
// its lines are then boxes of that height.
func lineHeightSet(env ggui.Env, s ggui.TextStyle) bool {
	return s.LineHeight != 0 || env.Text().LineHeight != 0
}

// layoutLines wraps, cuts and orders the lines for a width of maxW at scale,
// when any of what they depend on changed since the last time. Measuring at
// the display scale avoids advance drift between layout and paint caused by
// integer/fixed-point shaping rounding at fractional scales (125%/150%/175%).
func (t *TextWidget) layoutLines(maxW float64, env ggui.Env, scale float64) {
	st, gen := t.engine()
	fits := t.wrap || t.ellipsis || t.maxLines > 0
	key := wrapKey{generation: gen, maxW: xutil.Pick(fits, maxW, 0), scale: scale}
	rewrapped := t.wrapDirty || key != t.wrapped
	if rewrapped && t.fitsAlso(key) {
		rewrapped = false
		t.wrapped = key
		if t.bidi != nil {
			t.bidi.key = key // ordered for the same line
		}
	}
	if rewrapped {
		face := faceOf(st, scale)
		t.wrapped = key
		t.wrapDirty = false
		t.glyphScale = 0 // the lines' glyphs are of the lines before
		t.glyphFace = nil
		wrapW := xutil.Pick(t.wrap, key.maxW, 0) * scale
		var truncated bool
		if t.maxLines > 0 {
			t.lines, truncated = textlayout.WrapLimit(t.value, face, wrapW, t.maxLines)
		} else {
			t.lines = textlayout.Wrap(t.value, face, wrapW)
		}
		if len(t.lines) == 0 {
			t.glyphs = nil
			if t.opts != nil {
				t.opts.lazyGlyphs = nil
				t.opts.emojiRuns = nil
			}
		}
		t.truncated = false
		if truncated && len(t.lines) > 0 {
			last := len(t.lines) - 1
			t.lines[last] = textlayout.Ellipsize(t.lines[last], face, key.maxW*scale, true)
			t.truncated = true
		}
		if t.ellipsis {
			for i, line := range t.lines {
				t.lines[i] = textlayout.Ellipsize(line, face, key.maxW*scale, false)
				t.truncated = t.truncated || t.lines[i] != line
			}
		}
		t.oneLine = !t.truncated && len(t.lines) == 1 && len(t.lines[0]) == len(t.value)
		t.widths = t.widths[:0]
		var w float64
		for _, line := range t.lines {
			lw := textlayout.Width(line, face) / scale
			t.widths = append(t.widths, lw)
			w = max(w, lw)
		}
		m := face.Metrics()
		ascent, descent := m.HAscent/scale, m.HDescent/scale
		t.lead = 0
		if t.lineBox {
			// Half of what the line height leaves beside the glyphs goes
			// above them and half below, as CSS's half-leading does.
			t.lead = (t.spacing() - ascent - descent) / 2
		}
		t.natural = ggui.Sz(w, float64(len(t.lines)-1)*t.spacing()+ascent+descent+2*t.lead)
		t.ascent = t.lead + ascent
	}
	t.layoutBidi(env, rewrapped)
}

// fitsAlso reports whether the lines laid out last are what key asks for as
// well: key differs from the last in its width limit alone, and the text is
// one line that no limit cut, which the new one leaves whole too. A label is
// laid out so at every width of a window being resized.
func (t *TextWidget) fitsAlso(key wrapKey) bool {
	last := t.wrapped
	last.maxW = key.maxW
	if t.wrapDirty || !t.oneLine || last != key {
		return false
	}
	// A limit of zero is none to wrapping, and no room at all to Ellipsis.
	return textlayout.Fits(t.natural.W*key.scale, key.maxW*key.scale) ||
		!t.ellipsis && (!t.wrap || !(key.maxW > 0))
}

// Baseline implements Baseliner: the first line's baseline is its ascent
// below the top, where paintLines puts the line.
func (t *TextWidget) Baseline() (float64, bool) {
	if t.rich != nil {
		return t.rich.w.Baseline()
	}
	return t.ascent, t.resolved.Font != nil
}

// Paint implements Widget.
func (t *TextWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	// Text is half of what a screen reader reads, and none of it takes
	// input, so it goes in the semantics tree and never in the hit list,
	// which input scans backwards on every pointer event. Text a control
	// already painted as its own label is that control's name, not an
	// element of its own, so it stays quiet there.
	if t.rich != nil {
		dst.Paint(&t.rich.w, r)
		return
	}
	t.paintLines(dst, r, 0)
}

// InspectFields implements inspect.Fielder.
func (t *TextWidget) InspectFields() []inspect.Field {
	return []inspect.Field{{Key: "Typography"}, {Key: "font size", Value: inspect.Num(t.resolved.Size) + " px", Number: true}, {Key: "line height", Value: inspect.Num(t.resolved.LineHeight), Number: true}, {Key: "color", Value: inspect.Color(t.resolved.Color)}, {Key: "wrap", Value: strconv.FormatBool(t.wrap)}, {Key: "lines", Value: strconv.Itoa(len(t.lines)), Number: true}}
}

// Truncated reports whether the last layout cut the text short: a line
// ends in an ellipsis under Ellipsis, or lines were left out under
// MaxLines. Text that only its parent clips, or that is Selectable, is not
// counted. ui.OverflowTooltip shows the whole text while it holds.
func (t *TextWidget) Truncated() bool { return t.rich == nil && t.truncated }

// String returns the text as last laid out: the Content, what BindContent
// or TextOf followed, or what Textf formatted.
func (t *TextWidget) String() string { return t.value }

// InspectLabel implements inspect.Labeler: the text it shows.
func (t *TextWidget) InspectLabel() string { return t.value }

// Rasterize renders the laid-out text in col onto a CPU premultiplied
// *image.RGBA sized to size at scale device pixels per logical pixel, matching
// Paint's line placement. Returns nil for empty, rich, bidi, or effect-styled
// text.
func (t *TextWidget) Rasterize(size ggui.Size, scale float64, col color.Color) *image.RGBA {
	if t == nil || col == nil || t.value == "" || t.rich != nil || t.bidi != nil || len(t.lines) == 0 || t.activeEffects().active() {
		return nil
	}
	if !(size.W > 0) || !(size.H > 0) || math.IsNaN(size.W) || math.IsNaN(size.H) || math.IsInf(size.W, 0) || math.IsInf(size.H, 0) {
		return nil
	}
	scale = sanitizeScale(scale)
	wf, hf := math.Ceil(size.W*scale), math.Ceil(size.H*scale)
	if math.IsNaN(wf) || math.IsNaN(hf) || math.IsInf(wf, 0) || math.IsInf(hf, 0) || wf > 16384 || hf > 16384 {
		return nil
	}
	w, h := int(wf), int(hf)
	if w <= 0 || h <= 0 {
		return nil
	}
	st, _ := t.engine()
	st.Size *= scale
	align := xutil.Pick(t.alignSet, t.align, startAlign(t.dir()))
	var face text.Face
	xs := make([]float64, len(t.lines))
	ys := make([]float64, len(t.lines))
	sp := t.spacing()
	for i, line := range t.lines {
		lw := t.widths[i]
		if align != 0 && scale != t.wrapped.scale {
			if face == nil {
				face = faceOf(st, 1)
			}
			lw = textlayout.Width(line, face) / scale
		}
		xs[i] = (size.W - lw) * align * scale
		ys[i] = (t.lead + float64(i)*sp) * scale
	}
	return paragraph.RenderLines(t.lines, xs, ys, st, col, w, h)
}

// paintLines emits the semantics leaf, then draws every laid-out line with the
// shared style and line-advance math. place positions one line: it receives the
// freshly reset GeoM and the line's logical origin, so Paint translates and
// PaintRotated translates, rotates and translates back.
// paintLines draws the lines with place moving each to where it is drawn.
// upright says place only translates them, so that a line wholly outside
// the clip is skipped rather than shaped and drawn to be clipped: a long
// Text in a Scroll draws only what shows.
func (t *TextWidget) drawnRect(r ggui.Rect) ggui.Rect {
	if t.value == "" || t.natural.W <= 0 || t.natural.H <= 0 {
		return r
	}
	align := xutil.Pick(t.alignSet, t.align, startAlign(t.dir()))
	x := r.Origin.X + min(0, (r.Size.W-t.natural.W)*align)
	w := max(r.Size.W, t.natural.W)
	h := max(r.Size.H, t.natural.H)
	return ggui.Rct(ggui.Pt(x, r.Origin.Y), ggui.Sz(w, h))
}

func (t *TextWidget) activeEffects() textEffects {
	if t.opts == nil {
		return textEffects{}
	}
	if t.opts.effectsResolved {
		return t.opts.resolvedEffects
	}
	return t.opts.effects.resolve(t.opts.env)
}

func (t *TextWidget) paintLines(dst *ggui.Canvas, r ggui.Rect, radians float64) {
	if t.value != "" && !dst.Named(r) {
		dst.Leaf(r, ggui.SemanticsNode{Role: roleOr(t.role, ggui.RoleText), Name: t.value})
	}
	drawn := t.drawnRect(r)
	var col color.Color
	if t.opts != nil && t.opts.colorSrc != nil {
		col = ggui.ResolveColor(readPaintSource(dst, drawn, t.opts.colorSrc), t.opts.env)
	}
	if col == nil {
		col = xutil.Pick(t.style.Color != nil && !ggui.IsEnvColor(t.style.Color), t.style.Color, t.current().Color)
	}
	if t.value != "" {
		dst.RecordStrictText(drawn, col, t.value)
	}
	eff := t.activeEffects()
	if eff.active() && t.value != "" {
		if t.rich != nil && dst != nil {
			t.layoutLines(t.rich.maxW, t.rich.env, sanitizeScale(dst.Scale()))
		}
		align := xutil.Pick(t.alignSet, t.align, startAlign(t.dir()))
		gw, gh := t.natural.W, t.natural.H
		if !(gw > 0) || !(gh > 0) {
			gw, gh = r.Size.W, r.Size.H
		}
		gx := r.Origin.X + (r.Size.W-gw)*align
		gradBounds := ggui.Rct(ggui.Pt(gx, r.Origin.Y), ggui.Sz(gw, gh))
		bounds := gradBounds
		if radians != 0 {
			bounds = rotatedAABB(gradBounds, r.Center(), radians)
			gradBounds = bounds
		}
		overhang := max(4.0, t.current().Size*0.35)
		extraCull := max(eff.outlineWidth, max(eff.shadow.Spread, 0)+1.5*max(eff.shadow.Blur, 0)) + max(math.Abs(eff.shadow.Offset.X), math.Abs(eff.shadow.Offset.Y))
		paintTextEffectsBridge(
			dst,
			bounds,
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
				return t.drawLinesInto(dst, img, r, radians, color.White, filter, extraCull)
			},
			func(img *ggfx.Image) {
				t.drawLinesInto(dst, img, r, radians, color.White, text.GlyphsColorOnly, extraCull)
			},
			func(img *ggfx.Image) {
				t.drawLinesInto(dst, img, r, radians, col, text.GlyphsAll, 0)
			},
		)
		return
	}
	if dst == nil || dst.Image == nil || dst.Image.Bounds().Empty() {
		if dst != nil && t.value != "" && len(t.lines) > 0 {
			align := xutil.Pick(t.alignSet, t.align, startAlign(t.dir()))
			center := r.Center()
			sp := t.spacing()
			for i, line := range t.lines {
				if line == "" || i >= len(t.widths) || !(t.widths[i] > 0) {
					continue
				}
				x := r.Origin.X + (r.Size.W-t.widths[i])*align
				lineBox := ggui.Rct(ggui.Pt(x, t.lineY(r, i)), ggui.Sz(t.widths[i], sp))
				if radians != 0 {
					lineBox = rotatedAABB(lineBox, center, radians)
				}
				dst.NoteLoopCover(lineBox, col)
			}
		}
		return
	}
	t.drawLinesInto(dst, dst.Image, r, radians, col, text.GlyphsAll, 0)
}

func (t *TextWidget) drawLinesInto(dst *ggui.Canvas, img *ggfx.Image, r ggui.Rect, radians float64, col color.Color, filter text.GlyphFilter, extraCull float64) bool {
	if dst == nil || img == nil || img.Bounds().Empty() {
		return false
	}
	scale := sanitizeScale(dst.Scale())
	if t.rich != nil {
		t.layoutLines(t.rich.maxW, t.rich.env, scale)
	}
	st, gen := t.engine()
	var face text.Face
	cachedGlyphs := t.glyphScale == scale && t.glyphGen == gen && t.glyphFace != nil && len(t.glyphs) == len(t.lines)
	var op text.DrawOptions
	op.ColorScale.ScaleWithColor(col)
	upright := radians == 0
	var center ggui.Point
	if !upright {
		center = r.Center()
	}
	align := xutil.Pick(t.alignSet, t.align, startAlign(t.dir()))
	firstLine, lastLine := 0, len(t.lines)
	if upright && lastLine > 32 {
		if clip, clipped := dst.ClipBounds(); clipped {
			if sp := t.spacing(); sp > 0 {
				visTop := clip.Origin.Y - r.Origin.Y - t.lead - sp - extraCull - 2
				visBot := clip.Origin.Y + clip.Size.H - r.Origin.Y - t.lead + sp + extraCull + 2
				firstLine = max(0, int(math.Floor(visTop/sp))-1)
				lastLine = min(len(t.lines), int(math.Ceil(visBot/sp))+1)
			}
		}
	}
	batch := text.GlyphBatch{Filter: filter}
	defer batch.Flush(img)
	for i := firstLine; i < lastLine; i++ {
		line := t.lines[i]
		lw := t.widths[i]
		if align != 0 && scale != t.wrapped.scale {
			if face == nil {
				face = faceOf(st, scale)
			}
			lw = textlayout.Width(line, face) / scale
		}
		x := r.Origin.X + (r.Size.W-lw)*align
		y := t.lineY(r, i)
		// A line's glyphs can reach past its box, by an accent, a tall
		// emoji or a long tail, by up to a line more (plus effect reach).
		if upright && !dst.Draws(ggui.Rct(ggui.Pt(x, y), ggui.Sz(max(r.Size.W, lw), t.spacing())), t.spacing()+extraCull) {
			continue
		}
		if t.paintBidi(&batch, dst, img, i, r, align, col, radians) {
			continue
		}
		op.GeoM.Reset()
		if upright {
			op.GeoM.Translate(x*scale, y*scale)
		} else {
			op.GeoM.Translate((x-center.X)*scale, (y-center.Y)*scale)
			op.GeoM.Rotate(radians)
			op.GeoM.Translate(center.X*scale, center.Y*scale)
		}
		if line == "" {
			continue
		}
		if lw > 0 {
			lineBox := ggui.Rct(ggui.Pt(x, y), ggui.Sz(lw, t.spacing()))
			if !upright {
				lineBox = rotatedAABB(lineBox, center, radians)
			}
			dst.NoteLoopCover(lineBox, col)
		}
		if cachedGlyphs {
			if len(t.glyphs[i]) > 0 {
				batch.AddCachedGlyphs(img, t.glyphs[i], t.glyphFace, &op)
				continue
			}
			if t.opts != nil {
				if i < len(t.opts.lazyGlyphs) && len(t.opts.lazyGlyphs[i]) > 0 {
					batch.AddLazyGlyphs(img, t.opts.lazyGlyphs[i], &op)
					continue
				}
				if i < len(t.opts.emojiRuns) && len(t.opts.emojiRuns[i]) > 0 {
					addEmojiRuns(&batch, img, t.opts.emojiRuns[i], &op)
					continue
				}
			}
		}
		if face == nil {
			face = faceOf(st, scale)
		}
		t.drawLine(&batch, img, i, line, face, scale, gen, &op)
		cachedGlyphs = t.glyphScale == scale && t.glyphGen == gen && t.glyphFace != nil && len(t.glyphs) == len(t.lines)
	}
	return batch.HasColored()
}

func addEmojiRuns(batch *text.GlyphBatch, dst *ggfx.Image, runs []textEmojiRun, op *text.DrawOptions) {
	for j := range runs {
		runOp := *op
		var local ggfx.GeoM
		local.Translate(runs[j].dx, runs[j].dy)
		local.Concat(runOp.GeoM)
		runOp.GeoM = local
		batch.AddLazyGlyphs(dst, runs[j].glyphs, &runOp)
	}
}

// lineY is where line i starts down r.
func (t *TextWidget) lineY(r ggui.Rect, i int) float64 {
	return r.Origin.Y + t.lead + float64(i)*t.spacing()
}

// drawLine draws line i, from the glyphs it keeps when it can.
func (t *TextWidget) drawLine(batch *text.GlyphBatch, dst *ggfx.Image, i int, line string, face text.Face, scale float64, gen uint64, op *text.DrawOptions) {
	plainFace := face
	if ef, ok := face.(*fontsys.EmojiFace); ok {
		plainFace = ef.Face
	}
	if t.glyphScale != scale || t.glyphGen != gen || t.glyphFace != plainFace || len(t.glyphs) != len(t.lines) {
		for j := range t.glyphs {
			clear(t.glyphs[j])
			t.glyphs[j] = t.glyphs[j][:0]
		}
		if len(t.lines) < len(t.glyphs) {
			// Release tail slice headers so shrinking text does not pin old line glyph arrays.
			clear(t.glyphs[len(t.lines):])
		}
		t.glyphs = slices.Grow(t.glyphs[:0], len(t.lines))[:len(t.lines)]
		for j := range t.glyphs {
			t.glyphs[j] = t.glyphs[j][:0]
		}
		if t.opts != nil {
			if len(t.opts.lazyGlyphs) > 0 {
				for j := range t.opts.lazyGlyphs {
					clear(t.opts.lazyGlyphs[j])
					t.opts.lazyGlyphs[j] = t.opts.lazyGlyphs[j][:0]
				}
				t.opts.lazyGlyphs = t.opts.lazyGlyphs[:0]
			}
			if len(t.opts.emojiRuns) > 0 {
				for j := range t.opts.emojiRuns {
					clear(t.opts.emojiRuns[j])
					t.opts.emojiRuns[j] = t.opts.emojiRuns[j][:0]
				}
				t.opts.emojiRuns = t.opts.emojiRuns[:0]
			}
		}
		t.glyphScale, t.glyphGen, t.glyphFace = scale, gen, plainFace
	}
	plain := fontsys.PlainFace(face, line)
	if plain == nil {
		opts := t.options()
		if len(opts.emojiRuns) < len(t.lines) {
			opts.emojiRuns = slices.Grow(opts.emojiRuns, len(t.lines)-len(opts.emojiRuns))[:len(t.lines)]
		}
		runs := opts.emojiRuns[i]
		if len(runs) == 0 {
			x := 0.0
			baseline := face.Metrics().HAscent
			it := fontsys.NewTextRunIter(line, face)
			for {
				run, f, ok := it.Next()
				if !ok {
					break
				}
				glyphs := text.AppendLazyGlyphs(nil, run, f, nil)
				runs = append(runs, textEmojiRun{
					glyphs: glyphs,
					dx:     x,
					dy:     baseline - f.Metrics().HAscent,
				})
				x += text.AdvanceAt(run, len(run), f)
			}
			opts.emojiRuns[i] = runs
		}
		addEmojiRuns(batch, dst, runs, op)
		return
	}
	if len(t.glyphs[i]) == 0 && line != "" {
		if cg, ok := text.AppendCachedGlyphs(t.glyphs[i][:0], line, plain); ok {
			t.glyphs[i] = cg
			batch.AddCachedGlyphs(dst, cg, plain, op)
			return
		}
		opts := t.options()
		if len(opts.lazyGlyphs) < len(t.lines) {
			opts.lazyGlyphs = slices.Grow(opts.lazyGlyphs, len(t.lines)-len(opts.lazyGlyphs))[:len(t.lines)]
		}
		if len(opts.lazyGlyphs[i]) == 0 {
			opts.lazyGlyphs[i] = text.AppendLazyGlyphs(opts.lazyGlyphs[i][:0], line, plain, nil)
		}
		batch.AddLazyGlyphs(dst, opts.lazyGlyphs[i], op)
		return
	}
	batch.AddCachedGlyphs(dst, t.glyphs[i], plain, op)
}

// StyledWidget sets the text style its subtree inherits. Build one with
// Styled.
type StyledWidget struct {
	widgetseal.Impl
	props property.Owner
	style ggui.TextStyle
	child ggui.Widget
}

// Styled gives every Text below child a new base style: what the setters
// here set, over what was inherited from above. A Text's own setters still
// win over it.
//
//	Styled(Column(Text("a"), Text("b"))).Color(muted).Size(12)
func Styled(child ggui.Widget) *StyledWidget {
	mustChild("Styled", child)
	return &StyledWidget{child: child}
}

// Style merges ts onto the style the subtree inherits.
func (s *StyledWidget) Style(ts ggui.TextStyle) *StyledWidget {
	defer property.Watch(&s.props, &s.style)()
	s.style = s.style.Merge(ts)
	return s
}

// Color sets the inherited text color.
func (s *StyledWidget) Color(c color.Color) *StyledWidget {
	defer property.Watch(&s.props, &s.style)()
	s.style.Color = c
	return s
}

// Font sets the inherited font.
func (s *StyledWidget) Font(f *ggui.Font) *StyledWidget {
	defer property.Watch(&s.props, &s.style)()
	s.style.Font = f
	return s
}

// Weight sets the inherited font weight.
func (s *StyledWidget) Weight(w ggui.FontWeight) *StyledWidget {
	defer property.Watch(&s.props, &s.style)()
	s.style.Weight = w
	return s
}

// Size sets the inherited font size.
func (s *StyledWidget) Size(px float64) *StyledWidget {
	defer property.Watch(&s.props, &s.style)()
	s.style.Size = px
	return s
}

// LineHeight sets the inherited line height.
func (s *StyledWidget) LineHeight(mult float64) *StyledWidget {
	defer property.Watch(&s.props, &s.style)()
	s.style.LineHeight = mult
	return s
}

// Tracking sets the inherited letter spacing, as a multiple of Size.
func (s *StyledWidget) Tracking(em float64) *StyledWidget {
	defer property.Watch(&s.props, &s.style)()
	s.style.Tracking = em
	return s
}

// ProxyChild implements ggui.ProxyWidget so ggui.RoleOf sees through Styled.
func (s *StyledWidget) ProxyChild() ggui.Widget {
	if s == nil {
		return nil
	}
	return s.child
}

// ProxyChildIn implements ggui.EnvProxyWidget so ggui.RoleOfIn applies the
// styled text environment before descending into s.child.
func (s *StyledWidget) ProxyChildIn(env ggui.Env) (ggui.Widget, ggui.Env) {
	if s == nil {
		return nil, env
	}
	return s.child, env.WithText(s.style)
}

// Layout implements Widget.
func (s *StyledWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer s.props.Layout().EndLayout()
	return ggui.MeasureWidget(s.child, c, env.WithText(s.style))
}

// Baseline implements Baseliner: the child's.
func (s *StyledWidget) Baseline() (float64, bool) { return ggui.BaselineOf(s.child) }

// Paint implements Widget.
func (s *StyledWidget) Paint(dst *ggui.Canvas, r ggui.Rect) { dst.Paint(s.child, r) }
