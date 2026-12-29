// Package syntax defines theme-independent interfaces and helpers for source
// code syntax highlighting in ggui widgets.
//
// The package carries no embedded grammars or parser runtimes. Applications
// that want out-of-the-box highlighting opt in via github.com/ironpark/ggui/syntax/builtin
// or supply their own Highlighter / Registry implementation.
package syntax

import (
	"image/color"
	"io"
	"slices"
	"strings"

	"github.com/ironpark/ggui"
)

// Token identifies a semantic syntax highlight category. Returning semantic
// tokens rather than concrete colors lets light, dark, and custom themes
// recolor highlighted code without re-parsing.
type Token uint8

const (
	TokenPlain Token = iota
	TokenComment
	TokenKeyword
	TokenOperator
	TokenPunctuation
	TokenString
	TokenStringEscape
	TokenNumber
	TokenConstant
	TokenType
	TokenFunction
	TokenMethod
	TokenProperty
	TokenVariable
	TokenParameter
	TokenTag
	TokenAttribute
	TokenNamespace
	TokenDiffAdd
	TokenDiffDelete
	TokenHeading
	TokenEmphasis
	TokenStrong
	TokenLink
	TokenCode
)

var tokenNames = [...]string{
	TokenPlain:        "plain",
	TokenComment:      "comment",
	TokenKeyword:      "keyword",
	TokenOperator:     "operator",
	TokenPunctuation:  "punctuation",
	TokenString:       "string",
	TokenStringEscape: "string.escape",
	TokenNumber:       "number",
	TokenConstant:     "constant",
	TokenType:         "type",
	TokenFunction:     "function",
	TokenMethod:       "method",
	TokenProperty:     "property",
	TokenVariable:     "variable",
	TokenParameter:    "parameter",
	TokenTag:          "tag",
	TokenAttribute:    "attribute",
	TokenNamespace:    "namespace",
	TokenDiffAdd:      "diff.add",
	TokenDiffDelete:   "diff.delete",
	TokenHeading:      "heading",
	TokenEmphasis:     "emphasis",
	TokenStrong:       "strong",
	TokenLink:         "link",
	TokenCode:         "code",
}

// String returns the canonical dotted name of tok.
func (tok Token) String() string {
	if int(tok) < len(tokenNames) {
		return tokenNames[tok]
	}
	return "plain"
}

// Span assigns a highlight token (or explicit color override) to the byte
// range [Start, End) in a source string.
type Span struct {
	Start, End int
	Token      Token
	// Color optionally overrides Palette.SyntaxColor(Token) when non-nil.
	Color color.Color
}

// Highlighter computes syntax highlight spans overlapping the byte range
// [from, to) of src.
//
// Implementations must be non-blocking when called from UI layout or paint:
// asynchronous highlighters may return stale or empty spans while parsing on a
// background worker and signal completion through AsyncHighlighter.Revision.
// Returned spans should be sorted and disjoint; callers may pass them through
// NormalizeSpans to enforce that invariant.
//
// A Highlighter that holds background resources may also implement io.Closer.
type Highlighter interface {
	Highlight(src string, from, to int) []Span
}

// HighlighterFunc adapts a function to Highlighter.
type HighlighterFunc func(src string, from, to int) []Span

// Highlight implements Highlighter.
func (f HighlighterFunc) Highlight(src string, from, to int) []Span {
	if f == nil {
		return nil
	}
	return f(src, from, to)
}

// AsyncHighlighter is optionally implemented by background-parsing
// highlighters (such as tree-sitter engines) so widgets subscribe to Revision
// and repaint once updated spans are ready.
type AsyncHighlighter interface {
	Highlighter
	// Revision monotonically increases on the UI thread (or via a thread-safe
	// ggui.Readable) whenever newly parsed spans become available.
	Revision() ggui.Readable[uint64]
}

// IncrementalHighlighter is optionally implemented by stateful highlighters
// used inside editors to notify an incremental parser of byte-level edits
// before the next Highlight call.
type IncrementalHighlighter interface {
	Highlighter
	Edit(startByte, oldEndByte, newEndByte int)
}

// CloseHighlighter closes h if it implements io.Closer.
func CloseHighlighter(h Highlighter) error {
	if c, ok := h.(io.Closer); ok {
		return c.Close()
	}
	return nil
}

// DocumentSpec describes a snippet or file when resolving a language in a
// Registry. Any subset of fields may be populated.
type DocumentSpec struct {
	Language  string // explicit language name or alias, e.g. "go", "ts", "bash"
	Path      string // optional file path or base name, e.g. "main.go", "Makefile"
	FirstLine string // optional shebang or modeline
}

// LanguageMetadata carries optional editor ergonomics for a resolved language.
type LanguageMetadata struct {
	Name    string // human-readable language name, e.g. "Go"
	Comment string // line comment prefix, e.g. "// ", "# "
	TabSize int    // preferred tab width; 0 leaves the editor default
}

// Registry resolves a DocumentSpec into a per-document Highlighter session.
// Callers should close the returned Highlighter via CloseHighlighter when the
// document or widget is disposed.
type Registry interface {
	Open(spec DocumentSpec) (Highlighter, LanguageMetadata, bool)
}

// Palette maps semantic highlight tokens to concrete colors. Returning nil for
// TokenPlain (or any unrecognized token) tells the widget to keep its base
// foreground ink.
type Palette interface {
	SyntaxColor(tok Token) color.Color
}

// PaletteFunc adapts a function to Palette.
type PaletteFunc func(tok Token) color.Color

// SyntaxColor implements Palette.
func (f PaletteFunc) SyntaxColor(tok Token) color.Color {
	if f == nil {
		return nil
	}
	return f(tok)
}

// Chain returns a Registry that tries regs in order and returns the first
// match. Nil entries are ignored.
func Chain(regs ...Registry) Registry {
	out := make(chainRegistry, 0, len(regs))
	for _, r := range regs {
		if r != nil {
			out = append(out, r)
		}
	}
	if len(out) == 0 {
		return nil
	}
	if len(out) == 1 {
		return out[0]
	}
	return out
}

type chainRegistry []Registry

func (c chainRegistry) Open(spec DocumentSpec) (Highlighter, LanguageMetadata, bool) {
	for _, r := range c {
		if h, meta, ok := r.Open(spec); ok {
			return h, meta, true
		}
	}
	return nil, LanguageMetadata{}, false
}

// RegistryKey supplies a default syntax Registry through ggui.Env so widgets
// such as ui.CodeBlock can highlight automatically without global state.
var RegistryKey = ggui.NewEnvKeyFunc[Registry]("syntax registry", func(a, b Registry) bool {
	return a == nil && b == nil
})

// PaletteKey optionally supplies a custom syntax Palette through ggui.Env,
// overriding the active theme's built-in syntax colors.
var PaletteKey = ggui.NewEnvKeyFunc[Palette]("syntax palette", func(a, b Palette) bool {
	return a == nil && b == nil
})

// RegistryOf returns the syntax Registry installed in env, or nil if none.
func RegistryOf(env ggui.Env) Registry {
	r, _ := env.Get(RegistryKey)
	return r
}

// WithRegistry installs reg in the ggui.Env inherited by child.
func WithRegistry(reg Registry, child ggui.Widget) *ggui.EnvWidget {
	return ggui.Provide(RegistryKey, reg, child)
}

// PaletteOf returns the syntax Palette installed in env, or nil if none.
func PaletteOf(env ggui.Env) Palette {
	p, _ := env.Get(PaletteKey)
	return p
}

// WithPalette installs p in the ggui.Env inherited by child.
func WithPalette(p Palette, child ggui.Widget) *ggui.EnvWidget {
	return ggui.Provide(PaletteKey, p, child)
}

// NormalizeSpans clamps spans to [0, limit], drops empty or out-of-range
// spans, and trims overlaps so the result is strictly sorted and disjoint.
// When spans is already valid, sorted, disjoint, and within [0, limit],
// NormalizeSpans returns spans without allocating.
func NormalizeSpans(spans []Span, limit int) []Span {
	if limit <= 0 || len(spans) == 0 {
		return nil
	}
	at := 0
	clean := true
	for _, s := range spans {
		if s.Start < at || s.Start >= s.End || s.End > limit {
			clean = false
			break
		}
		at = s.End
	}
	if clean {
		return spans
	}

	sorted := make([]Span, 0, len(spans))
	for _, s := range spans {
		start := max(0, s.Start)
		end := min(limit, s.End)
		if start >= end {
			continue
		}
		s.Start, s.End = start, end
		sorted = append(sorted, s)
	}
	if len(sorted) == 0 {
		return nil
	}
	slices.SortStableFunc(sorted, func(a, b Span) int {
		if a.Start != b.Start {
			return a.Start - b.Start
		}
		return a.End - b.End
	})

	out := sorted[:0]
	at = 0
	for _, s := range sorted {
		start := max(s.Start, at)
		if start >= s.End {
			continue
		}
		s.Start = start
		if n := len(out); n > 0 && out[n-1].End == s.Start && out[n-1].Token == s.Token && out[n-1].Color == s.Color {
			out[n-1].End = s.End
		} else {
			out = append(out, s)
		}
		at = s.End
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// MapCapture maps a standard tree-sitter / Zed / Neovim highlight capture name
// (such as "keyword.function", "string.escape", "type.builtin", "markup.heading")
// to a semantic Token, falling back through dotted prefixes.
func MapCapture(name string) Token {
	name = strings.TrimPrefix(name, "@")
	if name == "" || strings.HasPrefix(name, "_") {
		return TokenPlain
	}
	for cur := name; cur != ""; {
		if tok, ok := captureTokens[cur]; ok {
			return tok
		}
		i := strings.LastIndexByte(cur, '.')
		if i < 0 {
			break
		}
		cur = cur[:i]
	}
	return TokenPlain
}

var captureTokens = map[string]Token{
	"comment":               TokenComment,
	"keyword":               TokenKeyword,
	"conditional":           TokenKeyword,
	"repeat":                TokenKeyword,
	"include":               TokenKeyword,
	"preproc":               TokenKeyword,
	"storageclass":          TokenKeyword,
	"operator":              TokenOperator,
	"punctuation":           TokenPunctuation,
	"string":                TokenString,
	"character":             TokenString,
	"string.escape":         TokenStringEscape,
	"string.special.escape": TokenStringEscape,
	"escape":                TokenStringEscape,
	"number":                TokenNumber,
	"float":                 TokenNumber,
	"boolean":               TokenConstant,
	"constant":              TokenConstant,
	"constant.builtin":      TokenConstant,
	"type":                  TokenType,
	"constructor":           TokenType,
	"class":                 TokenType,
	"struct":                TokenType,
	"enum":                  TokenType,
	"interface":             TokenType,
	"function":              TokenFunction,
	"function.method":       TokenMethod,
	"method":                TokenMethod,
	"property":              TokenProperty,
	"field":                 TokenProperty,
	"attribute":             TokenAttribute,
	"variable":              TokenVariable,
	"variable.parameter":    TokenParameter,
	"parameter":             TokenParameter,
	"variable.member":       TokenProperty,
	"tag":                   TokenTag,
	"tag.attribute":         TokenAttribute,
	"namespace":             TokenNamespace,
	"module":                TokenNamespace,
	"label":                 TokenNamespace,
	"diff.plus":             TokenDiffAdd,
	"diff.delta":            TokenKeyword,
	"diff.minus":            TokenDiffDelete,
	"text.diff.add":         TokenDiffAdd,
	"text.diff.delete":      TokenDiffDelete,
	"markup.heading":        TokenHeading,
	"title":                 TokenHeading,
	"text.title":            TokenHeading,
	"markup.italic":         TokenEmphasis,
	"emphasis":              TokenEmphasis,
	"text.emphasis":         TokenEmphasis,
	"markup.bold":           TokenStrong,
	"markup.strong":         TokenStrong,
	"emphasis.strong":       TokenStrong,
	"text.strong":           TokenStrong,
	"markup.link":           TokenLink,
	"link_uri":              TokenLink,
	"link_text":             TokenLink,
	"text.uri":              TokenLink,
	"text.reference":        TokenLink,
	"markup.raw":            TokenCode,
	"text.literal":          TokenCode,
	"embedded":              TokenPlain,
	"none":                  TokenPlain,
	"spell":                 TokenPlain,
}
