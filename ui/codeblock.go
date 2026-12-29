package ui

import (
	"fmt"
	"image/color"
	"maps"
	"math"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/sumtree"
	"github.com/ironpark/ggui/syntax"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// CodeLineStyle decorates a logical source line without changing its contents.
type CodeLineStyle uint8

// The decorations of a source line.
const (
	CodeLineNormal      CodeLineStyle = iota // no decoration
	CodeLineHighlighted                      // a muted band behind the line
	CodeLineAdded                            // a muted band and a + before the line
	CodeLineRemoved                          // a destructive band and a − before the line
)

// codeCopiedFor is how long the copy action shows that it copied.
const codeCopiedFor = 2 * time.Second

// CodeBlockWidget presents selectable code with a copy action, optional wrapping
// and line decorations, and scrolling along both axes. It is a bordered surface
// with no fill of its own on a light page. A Header or Language gives it a
// header row holding the copy action; without one the action floats over the
// top end corner and shows while the pointer or focus is in the block. Build
// one with CodeBlock.
type CodeBlockWidget struct {
	widgetseal.Impl
	inter                    ggui.Interactive
	wrap                     bool
	rtl                      bool
	viewportW                float64
	lineStyles               map[int]CodeLineStyle
	lineStylesGen            int // counts LineStyles calls, for the body to tell one map from the next
	startLine                int
	xController, yController widget.ScrollController
	props                    property.Owner
	code                     property.Value[string]
	language, header         string
	lineNumbers, copyButton  bool
	destructive, small       bool
	height                   float64
	onCopy                   func(string)
	highlighter              syntax.Highlighter
	registry                 syntax.Registry
	syntaxPal                syntax.Palette
	resolvedHL               syntax.Highlighter
	resolvedReg              syntax.Registry
	resolvedLang             string
	resolvedHeader           string
	footer                   ggui.Widget
	text                     *widget.RichTextWidget
	title, lang              *widget.TextWidget
	glyph                    *codeCopyGlyph
	copy                     *ButtonWidget
	xScroll, yScroll         *widget.ScrollWidget
	body                     *codeBlockBody
	theme                    *theme.Theme
	motion                   time.Duration
	codeStyle                ggui.TextStyle
	// The header row, the code's padding and the footer, as last laid out.
	hasHeader                       bool
	pad, padTop, padBottom, headerH float64
	titleSize, langSize, copySize   ggui.Size
	bodySize, footerSize            ggui.Size
	laidCode                        string
	// Where the code was last painted, and paintBody as a value, so that
	// painting it behind a fade makes no closure a frame.
	viewport    ggui.Rect
	paintBodyFn func(*ggui.Canvas)
	copied      bool
	copiedAt    time.Time
	words       *Strings // the Strings of the last layout
}

// CodeBlock creates a code surface. The language is a label, not a syntax
// highlighter. Code remains selectable and Copy code writes the original
// string, without the optional line numbers, to the current window's clipboard.
func CodeBlock(code string) *CodeBlockWidget {
	c := &CodeBlockWidget{copyButton: true, height: 320, startLine: 1}
	c.inter.Role = ggui.RoleGroup
	c.inter.AutoKey()
	c.code.Set(code)
	c.text = widget.RichText().Selectable()
	c.title = widget.Text("").NoWrap().Ellipsis()
	c.lang = widget.Text("").NoWrap().Ellipsis()
	c.glyph = &codeCopyGlyph{owner: c}
	c.copy = ButtonWith(c.glyph, func(ggui.UI) { c.copyCode() }).Ghost().Size(ButtonIconExtraSmall)
	c.body = &codeBlockBody{owner: c, measure: widget.RichText()}
	c.xScroll = widget.Scroll(c.body).Horizontal().Controller(&c.xController)
	c.yScroll = widget.Scroll(c.xScroll).Controller(&c.yController)
	c.paintBodyFn = c.paintBody
	return c
}

// CodeBlockOf follows code without rebuilding the block.
func CodeBlockOf(code ggui.Readable[string]) *CodeBlockWidget { return CodeBlock("").BindCode(code) }

// Key gives the focusable viewport a stable identity across rebuilds.
func (c *CodeBlockWidget) Key(key any) *CodeBlockWidget { c.inter.SetKey(key); return c }

// HitID implements ggui.Identified.
func (c *CodeBlockWidget) HitID() any { return c.inter.HitID() }

// Adopt implements ggui.Adopter.
func (c *CodeBlockWidget) Adopt(prev any) {
	if p, ok := prev.(*CodeBlockWidget); ok {
		c.inter.Adopt(&p.inter)
		c.resolvedHL = p.resolvedHL
		c.resolvedReg = p.resolvedReg
		c.resolvedLang = p.resolvedLang
		c.resolvedHeader = p.resolvedHeader
		p.resolvedHL = nil
		p.resolvedReg = nil
		return
	}
	c.inter.Adopt(prev)
}

// SetName implements Named.
func (c *CodeBlockWidget) SetName(s string) { c.inter.SetName(s) }

// HasName implements Named.
func (c *CodeBlockWidget) HasName() bool { return c.inter.HasName() }

// Wrap wraps long source lines to the viewport width. Gutter numbers and diff
// markers remain aligned to the first visual row of each logical source line.
func (c *CodeBlockWidget) Wrap(wrap bool) *CodeBlockWidget {
	defer property.Watch(&c.props, &c.wrap)()
	c.wrap = wrap
	return c
}

// LineStyles decorates 1-based source lines, as ggui.HardLines splits the
// code into them: a line ends at every line break, a "\r\n" once, as it
// does in the text shown. Indices are independent of StartLine;
// missing entries are normal. The map is copied. Added and removed lines have
// visible + and − markers as well as tinted backgrounds and accessible labels.
func (c *CodeBlockWidget) LineStyles(styles map[int]CodeLineStyle) *CodeBlockWidget {
	defer property.Watch(&c.props, &c.lineStyles)()
	c.lineStyles = maps.Clone(styles)
	c.lineStylesGen++
	return c
}

// Code replaces the source and detaches any BindCode reader.
func (c *CodeBlockWidget) Code(code string) *CodeBlockWidget {
	property.Set(&c.props, &c.code, code)
	return c
}

// BindCode follows a source reader during layout and when copying.
func (c *CodeBlockWidget) BindCode(code ggui.Readable[string]) *CodeBlockWidget {
	property.Bind(&c.props, &c.code, code, "BindCode")
	return c
}

// Language sets the language label, drawn muted in the header row. Unknown
// languages render as plain code.
func (c *CodeBlockWidget) Language(language string) *CodeBlockWidget {
	defer property.Watch(&c.props, &c.language)()
	c.language = language
	return c
}

// Header sets an optional title, such as a filename, before the language
// label. A block with neither has no header row.
func (c *CodeBlockWidget) Header(header string) *CodeBlockWidget {
	defer property.Watch(&c.props, &c.header)()
	c.header = header
	return c
}

// Footer places a row under the code, such as a caption or a show-more
// action, inset as the header is and drawn in the muted color. Nil removes it.
func (c *CodeBlockWidget) Footer(w ggui.Widget) *CodeBlockWidget {
	defer property.Watch(&c.props, &c.footer)()
	c.footer = w
	return c
}

// Destructive draws the block as an error's output: a destructive border,
// title and code.
func (c *CodeBlockWidget) Destructive() *CodeBlockWidget {
	defer property.Watch(&c.props, &c.destructive)()
	c.destructive = true
	return c
}

// Small sets the code and the title at the caption size, in tighter padding.
func (c *CodeBlockWidget) Small() *CodeBlockWidget {
	defer property.Watch(&c.props, &c.small)()
	c.small = true
	return c
}

// LineNumbers shows a non-selectable gutter, starting at one.
func (c *CodeBlockWidget) LineNumbers(show bool) *CodeBlockWidget {
	defer property.Watch(&c.props, &c.lineNumbers)()
	c.lineNumbers = show
	return c
}

// StartLine sets the first gutter number, clamped to one. It does not change code.
func (c *CodeBlockWidget) StartLine(line int) *CodeBlockWidget {
	defer property.Watch(&c.props, &c.startLine)()
	c.startLine = max(1, line)
	return c
}

// CopyButton controls the built-in copy action; code remains selectable.
func (c *CodeBlockWidget) CopyButton(show bool) *CodeBlockWidget {
	defer property.Watch(&c.props, &c.copyButton)()
	c.copyButton = show
	return c
}

// Height caps the code viewport in logical pixels, excluding the header and
// the footer. Zero lets the parent alone constrain its height. The default
// is 320.
func (c *CodeBlockWidget) Height(px float64) *CodeBlockWidget {
	defer property.Watch(&c.props, &c.height)()
	c.height = max(0, px)
	return c
}

// OnCopy runs after copying, with the exact source that was written.
func (c *CodeBlockWidget) OnCopy(fn func(string)) *CodeBlockWidget { c.onCopy = fn; return c }

// Highlighter installs an explicit syntax highlighter for this block, taking
// precedence over Syntax and any syntax.Registry inherited from ggui.Env.
func (c *CodeBlockWidget) Highlighter(h syntax.Highlighter) *CodeBlockWidget {
	c.highlighter = h
	return c
}

// Syntax installs a syntax.Registry used to resolve a highlighter from the
// block's Language and Header. When nil, the block checks syntax.RegistryOf(env).
func (c *CodeBlockWidget) Syntax(reg syntax.Registry) *CodeBlockWidget {
	c.registry = reg
	return c
}

// SyntaxPalette overrides the syntax color palette for this block. When nil,
// the block checks syntax.PaletteOf(env) and then the active theme.
func (c *CodeBlockWidget) SyntaxPalette(pal syntax.Palette) *CodeBlockWidget {
	c.syntaxPal = pal
	return c
}

func sameRegistry(a, b syntax.Registry) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	ta, tb := reflect.TypeOf(a), reflect.TypeOf(b)
	if ta != tb || !ta.Comparable() {
		return false
	}
	return a == b
}

func (c *CodeBlockWidget) activeHighlighter(env ggui.Env) syntax.Highlighter {
	if c.destructive {
		return nil
	}
	if c.highlighter != nil {
		return c.highlighter
	}
	reg := c.registry
	if reg == nil {
		reg = syntax.RegistryOf(env)
	}
	if reg == nil || (c.language == "" && c.header == "") {
		if c.resolvedHL != nil {
			_ = syntax.CloseHighlighter(c.resolvedHL)
			c.resolvedHL, c.resolvedReg, c.resolvedLang, c.resolvedHeader = nil, nil, "", ""
		}
		return nil
	}
	if c.resolvedHL != nil && c.resolvedLang == c.language && c.resolvedHeader == c.header && sameRegistry(c.resolvedReg, reg) {
		return c.resolvedHL
	}
	if c.resolvedHL != nil {
		_ = syntax.CloseHighlighter(c.resolvedHL)
		c.resolvedHL = nil
	}
	c.resolvedReg, c.resolvedLang, c.resolvedHeader = reg, c.language, c.header
	if h, _, ok := reg.Open(syntax.DocumentSpec{Language: c.language, Path: c.header}); ok {
		c.resolvedHL = h
	}
	return c.resolvedHL
}

func highlightedTextSpans(code string, spans []syntax.Span, pal syntax.Palette) []widget.TextSpan {
	if len(spans) == 0 {
		return []widget.TextSpan{widget.Span(code)}
	}
	out := make([]widget.TextSpan, 0, len(spans)*2+1)
	pos := 0
	for _, s := range spans {
		if s.Start > pos {
			out = append(out, widget.Span(code[pos:s.Start]))
		}
		sp := widget.Span(code[s.Start:s.End])
		col := s.Color
		if col == nil && pal != nil {
			col = pal.SyntaxColor(s.Token)
		}
		if col != nil {
			sp = sp.Color(col)
		}
		out = append(out, sp)
		pos = s.End
	}
	if pos < len(code) {
		out = append(out, widget.Span(code[pos:]))
	}
	return out
}

// copyCode writes the source to the clipboard. The action's icon turns to a
// check for codeCopiedFor, or until the source changes.
func (c *CodeBlockWidget) copyCode() {
	code := reactive.Untrack(c.code.Get)
	ggui.CurrentClipboard().Write(code)
	c.copied, c.copiedAt = true, ggui.Now()
	if c.onCopy != nil {
		c.onCopy(code)
	}
}

// caption names the block for assistive technology.
func (c *CodeBlockWidget) caption() string {
	if c.header != "" && c.language != "" {
		return c.header + " · " + c.language
	}
	if c.header != "" {
		return c.header
	}
	if c.language != "" {
		return c.language
	}
	return c.words.orDefault().CodeName
}

// viewportName is what the focusable viewport is called: its name, or the
// Strings' CodeContent.
func (c *CodeBlockWidget) viewportName() string {
	return pick(c.inter.SemanticName() != "", c.inter.SemanticName(), c.words.orDefault().CodeContent)
}

// Semantics implements ggui.Semantic, including the built-in fallback name.
func (c *CodeBlockWidget) Semantics() (ggui.Role, string) { return c.inter.Role, c.viewportName() }

// ink is the color of the code and the title.
func (c *CodeBlockWidget) ink() color.Color {
	th := themeOrDefault(c.theme)
	return pick(c.destructive, th.Destructive, th.Fg)
}

// Layout implements Widget.
func (c *CodeBlockWidget) Layout(cs ggui.Constraints, env ggui.Env) ggui.Size {
	defer c.props.Layout().EndLayout()
	c.viewportW = cs.MaxW
	c.rtl = env.Direction() == ggui.DirRTL
	c.words = stringsOf(env)
	c.copy.Name(c.words.CopyCode)
	c.theme = themeOf(env)
	t := c.theme
	c.motion = env.Motion(t.MotionFast)
	code := c.code.Get()
	if code != c.laidCode {
		c.copied = false
	}
	c.laidCode = code
	// Small is the caption's share of the text size; the code keeps a
	// relaxed line either way.
	scale := 1.0
	if c.small && t.Text.Size > 0 && t.Caption.Size > 0 {
		scale = t.Caption.Size / t.Text.Size
	}
	c.codeStyle = t.Text.Merge(t.Mono)
	c.codeStyle.Size *= scale
	c.codeStyle.LineHeight = 1.625
	if hl := c.activeHighlighter(env); hl != nil && code != "" {
		if ah, ok := hl.(syntax.AsyncHighlighter); ok {
			if rev := ah.Revision(); rev != nil {
				_ = reactive.Get(rev)
			}
		}
		spans := syntax.NormalizeSpans(hl.Highlight(code, 0, len(code)), len(code))
		pal := c.syntaxPal
		if pal == nil {
			pal = syntax.PaletteOf(env)
		}
		if pal == nil {
			pal = t
		}
		c.text.Spans(highlightedTextSpans(code, spans, pal)...).Style(c.codeStyle).Color(c.ink())
	} else {
		c.text.Spans(widget.Span(code)).Style(c.codeStyle).Color(c.ink())
	}
	c.pad = t.Space * pick(c.small, 1.25, 1.5)
	c.padTop, c.padBottom = c.pad, c.pad
	innerW := max(0, cs.MaxW-2*c.pad)

	c.copySize = ggui.Size{}
	if c.copyButton {
		c.copy.Radius(min(t.RadiusSm, 10))
		c.copySize = c.copy.Layout(ggui.Loose(ggui.Sz(cs.MaxW, cs.MaxH)), env)
	}
	c.hasHeader = c.header != "" || c.language != ""
	c.headerH, c.titleSize, c.langSize = 0, ggui.Size{}, ggui.Size{}
	if c.hasHeader {
		label := t.Text
		label.Size *= scale
		c.title.Content(c.header).Style(label.Merge(t.Label)).Size(label.Size).Color(c.ink())
		c.lang.Content(c.language).Style(label).Color(pick(c.destructive, t.Destructive, t.MutedFg))
		avail := innerW
		if c.copyButton {
			// The action hangs half a space into the padding.
			avail = max(0, avail-c.copySize.W+t.Space*.75-t.Space)
		}
		if c.language != "" {
			share := avail
			if c.header != "" {
				share = avail / 2
			}
			c.langSize = c.lang.Layout(ggui.Loose(ggui.Sz(share, cs.MaxH)), env)
			avail = max(0, avail-c.langSize.W-t.Space)
		}
		if c.header != "" {
			c.titleSize = c.title.Layout(ggui.Loose(ggui.Sz(avail, cs.MaxH)), env)
		}
		c.headerH = min(cs.MaxH, c.pad+max(c.titleSize.H, c.langSize.H))
		c.padTop = t.Space * pick(c.small, .75, 1.0)
	}
	c.footerSize = ggui.Size{}
	footerH := 0.0
	if c.footer != nil {
		c.footerSize = ggui.MeasureWidget(c.footer, ggui.Loose(ggui.Sz(innerW, max(0, cs.MaxH-c.headerH))), env.WithText(ggui.TextStyle{Color: t.MutedFg, Size: t.Text.Size * scale}))
		footerH = min(max(0, cs.MaxH-c.headerH), c.footerSize.H+c.pad)
		c.padBottom = t.Space
	}
	bodyH := max(0, cs.MaxH-c.headerH-footerH)
	if c.height > 0 {
		bodyH = min(bodyH, c.height)
	}
	c.bodySize = c.yScroll.Layout(ggui.Constraints{MinW: cs.MinW, MaxW: cs.MaxW, MaxH: bodyH}.Hugging(ggui.AxisY), env.With(ggui.DirectionKey, ggui.DirLTR))
	headW := c.titleSize.W + c.langSize.W + c.copySize.W + 2*c.pad + t.Space
	return cs.Constrain(ggui.Sz(max(c.bodySize.W, headW, c.footerSize.W+2*c.pad), c.headerH+c.bodySize.H+footerH))
}

// codeActionsSlot keeps the floating action's fade across frames.
var codeActionsSlot = ggui.NewSlot[*ggui.Motion]("code block actions")

// Paint implements Widget.
func (c *CodeBlockWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	t := themeOrDefault(c.theme)
	dark := controlkit.IsDark(t.Bg)
	if c.copied {
		// The check turns back into the copy icon by itself.
		if until := c.copiedAt.Add(codeCopiedFor); ggui.FrameTime().Before(until) {
			ggui.WakeAt(until)
		} else {
			c.copied = false
		}
	}
	// The floating action shows while the pointer or focus is in the block.
	shown := 1.0
	if c.copyButton && !c.hasHeader {
		shown = controlkit.Ease(dst, t, c.inter.Anchor(r), codeActionsSlot, pick(dst.PointerIn(r) || dst.FocusWithin(r), 1.0, 0.0), c.motion)
	}
	border := t.InputBorder
	if c.destructive {
		border = fade(t.Destructive, pick(dark, .4, .3))
	} else if dark {
		dst.FillRoundRect(r, t.Radius, fade(t.InputBorder, .3))
	}
	outer := dst
	dst = dst.Clip(r)
	dst.Node(r, ggui.SemanticsNode{Role: ggui.RoleGroup, Name: c.caption(), Description: c.words.orDefault().CodeBlockName}, func(dst *ggui.Canvas) {
		line := max(0, c.headerH-c.pad)
		c.paintHeader(dst, r, line)
		if c.copied {
			dst.Leaf(r, ggui.SemanticsNode{Role: ggui.RoleStatus, Name: c.words.orDefault().CodeCopied})
		}
		viewport := ggui.Rct(r.Origin.Add(ggui.Pt(0, c.headerH)), ggui.Sz(r.Size.W, c.bodySize.H))
		c.inter.Hit(dst, viewport, c, ggui.CursorShapeDefault)
		// shadcn's scroll-fade-x, and scroll-fade-y for wrapped code: the
		// code fades out toward an end there is more beyond, by as much as
		// there is, as a mask over whatever the block stands on.
		c.viewport = viewport
		lead, trail := codeFade(&c.xController, 2*t.Space)
		if c.wrap {
			lead, trail = codeFade(&c.yController, 3*t.Space)
		}
		dst.FadeEdges(viewport, !c.wrap, lead, trail, c.paintBodyFn)
		if c.footer != nil {
			at := ggui.Pt(c.side(r, c.pad, c.footerSize.W), c.headerH+c.bodySize.H)
			dst.Paint(c.footer, ggui.Rct(r.Origin.Add(at), c.footerSize))
		}
		if c.copyButton {
			c.paintCopy(dst, r, line, shown)
		}
	})
	focused := c.inter.Focused && c.inter.FocusVisible && !c.inter.IsInert()
	outer.StrokeRoundRect(r, t.Radius, t.BorderWidth, pick(focused && !c.destructive, t.Ring, border))
	if focused {
		controlkit.FieldHalo(outer, t, r, t.Radius, pick(c.destructive, destructiveRing(t), t.Ring))
	}
}

// paintHeader paints the title and the language along the header, line
// tall under the padding, from the start side.
func (c *CodeBlockWidget) paintHeader(dst *ggui.Canvas, r ggui.Rect, line float64) {
	if !c.hasHeader {
		return
	}
	t := themeOrDefault(c.theme)
	x := c.pad
	if c.header != "" {
		dst.Paint(c.title, ggui.Rct(r.Origin.Add(ggui.Pt(c.side(r, x, c.titleSize.W), c.pad+(line-c.titleSize.H)/2)), c.titleSize))
		x += c.titleSize.W + t.Space
	}
	if c.language != "" {
		dst.Paint(c.lang, ggui.Rct(r.Origin.Add(ggui.Pt(c.side(r, x, c.langSize.W), c.pad+(line-c.langSize.H)/2)), c.langSize))
	}
}

// paintCopy paints the copy action: at the end of the header, or floating
// in the block's corner, faded by shown.
func (c *CodeBlockWidget) paintCopy(dst *ggui.Canvas, r ggui.Rect, line, shown float64) {
	t := themeOrDefault(c.theme)
	if c.hasHeader {
		// In the header the action hangs into the padding, so its icon
		// lines up with the code's edge.
		x := r.Size.W - c.pad + t.Space*.75 - c.copySize.W
		dst.Paint(c.copy, ggui.Rct(r.Origin.Add(ggui.Pt(c.side(r, x, c.copySize.W), c.pad+(line-c.copySize.H)/2)), c.copySize))
		return
	}
	inset := t.Space * pick(c.small, .75, 1.0)
	at := ggui.Rct(r.Origin.Add(ggui.Pt(c.side(r, r.Size.W-inset-c.copySize.W, c.copySize.W), inset)), c.copySize)
	if shown <= 0 {
		// Out of sight it still takes Tab and a click, which bring it back.
		c.copy.inter.Hit(dst, at, c.copy, ggui.CursorShapeDefault)
		return
	}
	float := func(dst *ggui.Canvas) {
		radius := min(t.RadiusSm, 10)
		dst.FillRoundRect(at, radius, t.Bg)
		dst.StrokeRoundRect(at.Grow(1), radius+1, 1, fade(t.Fg, .1))
		dst.Paint(c.copy, at)
	}
	if shown < 1 {
		dst.Layer(ggui.LayerOptions{Fade: 1 - shown}, float)
	} else {
		float(dst)
	}
}

// paintBody paints the scrolling code into the viewport Paint noted.
func (c *CodeBlockWidget) paintBody(dst *ggui.Canvas) { dst.Paint(c.yScroll, c.viewport) }

// codeFade is how long the faded ends of a scrolled axis are: what lies
// beyond each end, up to limit.
func codeFade(axis *widget.ScrollController, limit float64) (lead, trail float64) {
	at := axis.Offset()
	return clamp(at, 0, limit), clamp(axis.MaxOffset()-at, 0, limit)
}

// side places a run w wide x in from the block's start edge: from the left,
// or from the right under a right-to-left direction.
func (c *CodeBlockWidget) side(r ggui.Rect, x, w float64) float64 {
	if c.rtl {
		return max(0, r.Size.W-x-w)
	}
	return x
}

// Describe exposes the focusable code viewport separately from its copy action.
func (c *CodeBlockWidget) Describe() ggui.SemanticsNode {
	return ggui.SemanticsNode{Role: ggui.RoleGroup, Name: c.viewportName(), Description: c.words.orDefault().CodeScrollHelp, Actions: ggui.ActionFocus}
}

// HandlePointer focuses empty space in the code viewport; the selectable text
// and scrollbars paint above it and keep their own pointer behavior.
func (c *CodeBlockWidget) HandlePointer(ev ggui.PointerEvent) bool { return c.inter.Pointer(ev, nil) }

// HandleKey scrolls the viewport. Copy and select-all use the RichText selection;
// Shift-arrow keeps selecting text.
func (c *CodeBlockWidget) HandleKey(ev ggui.KeyEvent) {
	c.inter.Keyboard(ev, nil)
	if ev.Kind != ggui.KeyPress || ev.Mods.Shift {
		c.text.HandleKey(ev)
		return
	}
	switch ev.Key {
	case ggui.KeyArrowLeft:
		c.xController.JumpTo(c.xController.Offset() - 40)
	case ggui.KeyArrowRight:
		c.xController.JumpTo(c.xController.Offset() + 40)
	case ggui.KeyArrowUp:
		c.yController.JumpTo(c.yController.Offset() - 40)
	case ggui.KeyArrowDown:
		c.yController.JumpTo(c.yController.Offset() + 40)
	case ggui.KeyPageUp:
		c.yController.JumpTo(c.yController.Offset() - c.bodySize.H)
	case ggui.KeyPageDown:
		c.yController.JumpTo(c.yController.Offset() + c.bodySize.H)
	case ggui.KeyHome:
		c.xController.JumpTo(0)
		c.yController.JumpTo(0)
	case ggui.KeyEnd:
		c.yController.JumpTo(c.yController.MaxOffset())
	default:
		c.text.HandleKey(ev)
	}
}

// codeCopyGlyph is the copy action's icon: a copy sign that is a check
// while the block shows it copied.
type codeCopyGlyph struct {
	widgetseal.Impl
	owner *CodeBlockWidget
	env   ggui.Env
}

func (g *codeCopyGlyph) Layout(cs ggui.Constraints, env ggui.Env) ggui.Size {
	g.env = env
	side := themeOf(env).IconSize * .75
	return cs.Constrain(ggui.Sz(side, side))
}

func (g *codeCopyGlyph) Paint(dst *ggui.Canvas, r ggui.Rect) {
	c := g.owner
	// In a header the action is muted until the pointer or focus is on it.
	ink := c.ink()
	if c.hasHeader && !c.destructive && !c.copy.inter.Hovered && !c.copy.inter.Focused {
		ink = themeOrDefault(c.theme).MutedFg
	}
	PaintIcon(dst, g.env, pick(c.copied, icons.Check, icons.Copy), r, ink, 0)
}

// The gutter is painted separately so selecting or copying code cannot include it.
type codeBlockBody struct {
	widgetseal.Impl
	owner                           *CodeBlockWidget
	measure                         *widget.RichTextWidget
	wrappedExtents                  sumtree.ExtentTree // sparse RLE wrapped line heights when wrapped & any line wraps
	hasWrappedLines                 bool               // true only when c.wrap && at least one source line wrapped
	lineCount                       int
	wrapped                         bool
	lineStride                      float64 // b.lineH + b.leading when !wrapped
	textSize                        ggui.Size
	gutter, numberW, markerW, lineH float64
	leading                         float64 // the space a line keeps under its glyphs
	laid                            codeBlockGutter
	env                             ggui.Env
	numMeasure                      *widget.TextWidget
	plusMarker, minusMarker         *widget.TextWidget
	numPool                         []codeNumSlot
	numGen                          uint64
	numKey                          codeNumKey
}

type codeNumKey struct {
	codeStyle        ggui.TextStyle
	envText          ggui.TextStyle
	scale, textScale float64
	fontGen          uint64
}

type codeNumSlot struct {
	widget *widget.TextWidget
	num    int
	gen    uint64
}

// codeBlockGutter is what the gutter's geometry was measured from. A view
// lays its content out at every step of a scroll, and shaping each line of
// a long file again for the same answer is most of what that cost.
type codeBlockGutter struct {
	code                string
	style               ggui.TextStyle // the code's, with its size and line height
	theme               *theme.Theme
	wrapW               float64 // the viewport's width when lines wrap, else 0
	pad                 float64 // the code's side padding, which a wrapped line's width leaves out
	lineNumbers         bool
	startLine, styleGen int
}

func (g codeBlockGutter) same(o codeBlockGutter) bool {
	return g.code == o.code && g.style.Equal(o.style) && g.theme == o.theme && g.wrapW == o.wrapW && g.pad == o.pad &&
		g.lineNumbers == o.lineNumbers && g.startLine == o.startLine && g.styleGen == o.styleGen
}

// codeNumberMin is the least width of the line number column, and
// codeNumberGap what parts it from the code.
const (
	codeNumberMin = 24
	codeNumberGap = 12
)

func (b *codeBlockBody) Layout(cs ggui.Constraints, env ggui.Env) ggui.Size {
	c := b.owner
	b.env = env
	sides, ends := 2*c.pad, c.padTop+c.padBottom
	// Plain logs need no second pass over every source line for gutter geometry.
	if !c.lineNumbers && len(c.lineStyles) == 0 {
		b.hasWrappedLines, b.lineCount, b.gutter = false, 0, 0
		b.wrappedExtents.Reset(0, 0, 0)
		textW := ggui.Unbounded
		if c.wrap {
			textW = max(1, c.viewportW-sides)
		}
		b.textSize = c.text.Layout(ggui.Loose(ggui.Sz(textW, ggui.Unbounded)), env)
		return cs.Constrain(ggui.Sz(b.textSize.W+sides, b.textSize.H+ends))
	}
	style := c.codeStyle
	envText := env.Text()
	envText.Color = nil
	nk := codeNumKey{
		codeStyle: style,
		envText:   envText,
		scale:     ggui.CurrentScale(),
		textScale: env.TextScale(),
		fontGen:   ggui.InternalFontGeneration(widgetseal.Token{}),
	}
	if b.numGen == 0 || !nk.codeStyle.Equal(b.numKey.codeStyle) || !nk.envText.Equal(b.numKey.envText) ||
		nk.scale != b.numKey.scale || nk.textScale != b.numKey.textScale || nk.fontGen != b.numKey.fontGen {
		b.numGen++
		b.numKey = nk
	}
	resolved := env.ResolveText(style)
	textW := ggui.Unbounded
	inputs := codeBlockGutter{code: c.laidCode, style: resolved, theme: themeOrDefault(c.theme), pad: c.pad, lineNumbers: c.lineNumbers, startLine: c.startLine, styleGen: c.lineStylesGen}
	if c.wrap {
		inputs.wrapW = c.viewportW
		textW = max(1, c.viewportW-b.gutter-sides)
	}
	if b.lineCount > 0 && inputs.same(b.laid) {
		b.textSize = c.text.Layout(ggui.Loose(ggui.Sz(textW, ggui.Unbounded)), env)
		return cs.Constrain(ggui.Sz(b.textSize.W+b.gutter+sides, b.textSize.H+ends))
	}
	b.laid = inputs
	b.measure.Style(style)
	loose := ggui.Loose(ggui.Sz(ggui.Unbounded, ggui.Unbounded))
	b.lineH = b.measure.Spans(widget.Span("")).Layout(loose, env).H
	// Every line uses the same font metrics. A paragraph omits the final line's
	// leading; adding it back gives the next logical line's exact top offset.
	b.leading = resolved.Size*resolved.LineHeight - b.lineH
	b.lineStride = b.lineH + b.leading
	b.wrapped = c.wrap
	// The lines the text shows: it breaks at every line break, a "\r\n"
	// once, and each is a line to number and to style.
	n := 0
	for range ggui.HardLines(c.laidCode) {
		n++
	}
	b.lineCount = n
	b.layoutGutter(style, loose, env)
	if c.wrap {
		textW = max(1, c.viewportW-b.gutter-sides)
	}
	textCS := ggui.Loose(ggui.Sz(textW, ggui.Unbounded))
	b.textSize = c.text.Layout(textCS, env)
	b.hasWrappedLines = false
	if c.wrap && b.lineCount > 0 && b.lineStride > 0 {
		// Compare total laid-out visual lines against hard line count: if no
		// line wrapped, skip per-line measurement completely; otherwise use a
		// conservative single-char width upper bound to skip short ASCII lines
		// and record only wrapped lines in the sparse RLE ExtentTree, stopping
		// as soon as every extra visual line is accounted for.
		totalVis := int(math.Round((b.textSize.H + b.leading) / b.lineStride))
		extraVis := totalVis - b.lineCount
		if extraVis > 0 {
			b.hasWrappedLines = true
			b.wrappedExtents.Reset(b.lineCount, b.lineStride, 0)
			// Estimate a conservative upper bound for printable ASCII character width
			// so short unwrapped lines skip b.measure completely.
			const sample = "WWWWWWWWWW"
			charW := b.measure.Spans(widget.Span(sample)).Layout(loose, env).W / float64(len(sample))
			safeASCII := 0
			if charW > 0 {
				safeASCII = max(0, int(math.Floor(textW/(charW*1.08)))-1)
			}
			isShortPrintableASCII := func(s string) bool {
				if len(s) > safeASCII {
					return false
				}
				for i := 0; i < len(s); i++ {
					if s[i] < 0x20 || s[i] > 0x7e {
						return false
					}
				}
				return true
			}
			remExtra := extraVis
			idx := 0
			skippedAny := false
			for _, source := range ggui.HardLines(c.laidCode) {
				if remExtra <= 0 {
					break
				}
				if source != "" {
					if isShortPrintableASCII(source) {
						skippedAny = true
					} else {
						h := b.measure.Spans(widget.Span(source)).Layout(textCS, env).H + b.leading
						if visLines := int(math.Round(h / b.lineStride)); visLines > 1 {
							b.wrappedExtents.MeasureAt(idx, h)
							remExtra -= visLines - 1
						}
					}
				}
				idx++
			}
			// Exactness fallback for non-monospace fonts where a short ASCII line
			// contained a glyph wider than 'W': measure skipped lines until accounted.
			if remExtra > 0 && skippedAny {
				idx = 0
				for _, source := range ggui.HardLines(c.laidCode) {
					if remExtra <= 0 {
						break
					}
					if source != "" && isShortPrintableASCII(source) {
						h := b.measure.Spans(widget.Span(source)).Layout(textCS, env).H + b.leading
						if visLines := int(math.Round(h / b.lineStride)); visLines > 1 {
							b.wrappedExtents.MeasureAt(idx, h)
							remExtra -= visLines - 1
						}
					}
					idx++
				}
			}
		} else {
			b.wrappedExtents.Reset(0, b.lineStride, 0)
		}
	} else {
		b.wrappedExtents.Reset(0, b.lineStride, 0)
	}
	return cs.Constrain(ggui.Sz(b.textSize.W+b.gutter+sides, b.textSize.H+ends))
}

// layoutGutter measures the gutter's max-digit width and the shared + / −
// change markers once per layout change instead of shaping N line widgets.
func (b *codeBlockBody) layoutGutter(style ggui.TextStyle, loose ggui.Constraints, env ggui.Env) {
	c := b.owner
	th := themeOrDefault(c.theme)
	b.gutter, b.numberW, b.markerW = 0, 0, 0
	if c.lineNumbers && b.lineCount > 0 {
		if b.numMeasure == nil {
			b.numMeasure = widget.Text("").NoWrap().Align(1)
		}
		maxStr := strconv.Itoa(c.startLine + b.lineCount - 1)
		b.numMeasure.Content(maxStr).Style(style).Color(th.MutedFg)
		w := b.numMeasure.Layout(loose, env).W
		if digits := strings.Repeat("8", len(maxStr)); digits != maxStr {
			b.numMeasure.Content(digits)
			w = max(w, b.numMeasure.Layout(loose, env).W)
		}
		b.numberW = max(w, codeNumberMin)
		b.gutter = b.numberW + codeNumberGap
	}
	if len(c.lineStyles) > 0 {
		var hasAdded, hasRemoved bool
		for lineNum, ls := range c.lineStyles {
			if lineNum < 1 || lineNum > b.lineCount {
				continue
			}
			if ls == CodeLineAdded {
				hasAdded = true
			} else if ls == CodeLineRemoved {
				hasRemoved = true
			}
			if hasAdded && hasRemoved {
				break
			}
		}
		if hasAdded {
			if b.plusMarker == nil {
				b.plusMarker = widget.Text("+").NoWrap()
			}
			b.plusMarker.Style(style).Color(th.MutedFg)
			b.markerW = max(b.markerW, b.plusMarker.Layout(loose, env).W)
		}
		if hasRemoved {
			if b.minusMarker == nil {
				b.minusMarker = widget.Text("−").NoWrap()
			}
			b.minusMarker.Style(style).Color(th.Destructive)
			b.markerW = max(b.markerW, b.minusMarker.Layout(loose, env).W)
		}
	}
}

func (b *codeBlockBody) Paint(dst *ggui.Canvas, r ggui.Rect) {
	c := b.owner
	// The gutter draws only the lines in view; a long log has few of them.
	visible, gutter := dst.Visible(r), dst.Inert()
	if !visible.Empty() {
		b.paintLineMarks(dst, gutter, r, visible)
	}
	dst.Paint(c.text, ggui.Rct(r.Origin.Add(ggui.Pt(c.pad+b.gutter, c.padTop)), b.textSize))
}

// paintLineMarks paints, for each line in visible, the band and the
// description of a highlighted, added or removed line, and into gutter its
// change marker and its number.
func (b *codeBlockBody) paintLineMarks(dst, gutter *ggui.Canvas, r, visible ggui.Rect) {
	if b.lineCount == 0 {
		return
	}
	c := b.owner
	th := themeOrDefault(c.theme)
	words := c.words.orDefault()
	hasStyles := len(c.lineStyles) > 0
	var first int
	var wrappedTop float64
	if !b.hasWrappedLines {
		if b.lineStride > 0 {
			relTop := visible.Origin.Y - (r.Origin.Y + c.padTop)
			first = max(0, int(math.Floor(relTop/b.lineStride))-1)
		}
	} else {
		relTop := max(0.0, visible.Origin.Y-(r.Origin.Y+c.padTop))
		first = b.wrappedExtents.RowAt(relTop)
		wrappedTop, _ = b.wrappedExtents.Start(first)
	}
	visBottom := visible.Origin.Y + visible.Size.H
	loose := ggui.Loose(ggui.Sz(ggui.Unbounded, ggui.Unbounded))
	var poolMask int
	if c.lineNumbers {
		need := 64
		if b.lineH > 0 {
			est := int(visible.Size.H/b.lineH) + 8
			for need < est {
				need <<= 1
			}
		}
		if len(b.numPool) < need {
			old := b.numPool
			b.numPool = make([]codeNumSlot, need)
			// Rehash any existing widgets so we don't lose cached slots.
			for k := range old {
				if old[k].widget != nil {
					b.numPool[k].widget = old[k].widget
				}
			}
		}
		poolMask = len(b.numPool) - 1
	}
	for i := first; i < b.lineCount; i++ {
		var top, height float64
		if !b.hasWrappedLines {
			top, height = float64(i)*b.lineStride, b.lineStride
		} else {
			top = wrappedTop
			height = b.wrappedExtents.SizeAt(i)
			wrappedTop += height
		}
		at := r.Origin.Add(ggui.Pt(c.pad, c.padTop+top))
		if at.Y+height < visible.Origin.Y {
			continue
		}
		if at.Y > visBottom {
			break
		}
		var ls CodeLineStyle
		if hasStyles {
			ls = c.lineStyles[i+1]
		}
		if ls != CodeLineNormal {
			var fill color.Color
			var annotation string
			switch ls {
			case CodeLineHighlighted:
				fill, annotation = th.Muted, words.HighlightedLineFormat
			case CodeLineAdded:
				fill, annotation = th.Muted, words.AddedLineFormat
			case CodeLineRemoved:
				fill, annotation = fade(th.Destructive, .1), words.RemovedLineFormat
			}
			if annotation != "" {
				// The band runs from edge to edge of the viewport or the longest
				// line, whichever is wider, with the line's leading shared above
				// and below its glyphs.
				dst.FillRect(ggui.Rct(ggui.Pt(r.Origin.X, at.Y-b.leading/2), ggui.Sz(max(r.Size.W, c.viewportW), height)), fill)
				dst.Leaf(ggui.Rct(at, ggui.Sz(max(0, r.Size.W-2*c.pad), height)), ggui.SemanticsNode{Role: ggui.RoleText, Name: fmt.Sprintf(annotation, c.startLine+i)})
			}
			if ls == CodeLineAdded && b.plusMarker != nil {
				gutter.Paint(b.plusMarker, ggui.Rct(ggui.Pt(r.Origin.X+th.Space/2, at.Y), ggui.Sz(b.markerW, b.lineH)))
			} else if ls == CodeLineRemoved && b.minusMarker != nil {
				gutter.Paint(b.minusMarker, ggui.Rct(ggui.Pt(r.Origin.X+th.Space/2, at.Y), ggui.Sz(b.markerW, b.lineH)))
			}
		}
		if c.lineNumbers {
			slot := &b.numPool[i&poolMask]
			if slot.widget == nil {
				slot.widget = widget.Text("").NoWrap().Align(1)
			}
			num := c.startLine + i
			if slot.num != num || slot.gen != b.numGen {
				slot.widget.Content(strconv.Itoa(num)).Style(c.codeStyle).Color(th.MutedFg)
				slot.widget.Layout(loose, b.env)
				slot.num, slot.gen = num, b.numGen
			} else {
				slot.widget.Color(th.MutedFg)
			}
			gutter.Paint(slot.widget, ggui.Rct(at, ggui.Sz(b.numberW, b.lineH)))
		}
	}
}
