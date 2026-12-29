package syntax_test

import (
	"image/color"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/syntax"
)

func TestMapCapture(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		want syntax.Token
	}{
		{"keyword", syntax.TokenKeyword},
		{"keyword.function", syntax.TokenKeyword},
		{"@keyword.return", syntax.TokenKeyword},
		{"string.escape", syntax.TokenStringEscape},
		{"string.special.symbol", syntax.TokenString},
		{"function.method.call", syntax.TokenMethod},
		{"variable.parameter.builtin", syntax.TokenParameter},
		{"variable.member", syntax.TokenProperty},
		{"tag.attribute", syntax.TokenAttribute},
		{"markup.heading.1", syntax.TokenHeading},
		{"diff.plus", syntax.TokenDiffAdd},
		{"diff.minus", syntax.TokenDiffDelete},
		{"_internal", syntax.TokenPlain},
		{"unknown.capture", syntax.TokenPlain},
		{"", syntax.TokenPlain},
	}
	for _, tc := range cases {
		if got := syntax.MapCapture(tc.name); got != tc.want {
			t.Errorf("MapCapture(%q) = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestNormalizeSpans(t *testing.T) {
	t.Parallel()
	clean := []syntax.Span{
		{Start: 0, End: 4, Token: syntax.TokenKeyword},
		{Start: 5, End: 10, Token: syntax.TokenFunction},
	}
	got := syntax.NormalizeSpans(clean, 10)
	if len(got) != 2 || &got[0] != &clean[0] {
		t.Fatalf("clean input should return original slice without allocating: %+v", got)
	}

	messy := []syntax.Span{
		{Start: 5, End: 15, Token: syntax.TokenString},
		{Start: -3, End: 6, Token: syntax.TokenKeyword},
		{Start: 8, End: 8, Token: syntax.TokenNumber},
		{Start: 12, End: 20, Token: syntax.TokenString},
	}
	got = syntax.NormalizeSpans(messy, 12)
	want := []syntax.Span{
		{Start: 0, End: 6, Token: syntax.TokenKeyword},
		{Start: 6, End: 12, Token: syntax.TokenString},
	}
	if len(got) != len(want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func FuzzNormalizeSpans(f *testing.F) {
	f.Add(20, 0, 5, 3, 10, 8, 25)
	f.Fuzz(func(t *testing.T, limit, s1, e1, s2, e2, s3, e3 int) {
		if limit < -5 || limit > 1024 {
			return
		}
		spans := []syntax.Span{
			{Start: s1, End: e1, Token: syntax.TokenKeyword},
			{Start: s2, End: e2, Token: syntax.TokenString},
			{Start: s3, End: e3, Token: syntax.TokenComment},
		}
		out := syntax.NormalizeSpans(spans, limit)
		prevEnd := 0
		for _, s := range out {
			if s.Start < prevEnd || s.Start >= s.End || s.End > limit {
				t.Fatalf("invalid span %+v (prevEnd=%d, limit=%d)", s, prevEnd, limit)
			}
			prevEnd = s.End
		}
	})
}

type nonComparableRegistry struct {
	langs map[string]syntax.Token
}

func (r nonComparableRegistry) Open(spec syntax.DocumentSpec) (syntax.Highlighter, syntax.LanguageMetadata, bool) {
	tok, ok := r.langs[spec.Language]
	if !ok {
		return nil, syntax.LanguageMetadata{}, false
	}
	return syntax.HighlighterFunc(func(src string, from, to int) []syntax.Span {
		return []syntax.Span{{Start: from, End: to, Token: tok}}
	}), syntax.LanguageMetadata{Name: spec.Language}, true
}

func TestChainAndEnvHelpers(t *testing.T) {
	t.Parallel()
	r1 := nonComparableRegistry{langs: map[string]syntax.Token{"go": syntax.TokenKeyword}}
	r2 := nonComparableRegistry{langs: map[string]syntax.Token{"go": syntax.TokenComment, "sql": syntax.TokenString}}

	reg := syntax.Chain(nil, r1, r2)
	h, meta, ok := reg.Open(syntax.DocumentSpec{Language: "go"})
	if !ok || meta.Name != "go" {
		t.Fatalf("Open(go) = (%v, %+v, %v)", h, meta, ok)
	}
	if spans := h.Highlight("func", 0, 4); len(spans) != 1 || spans[0].Token != syntax.TokenKeyword {
		t.Fatalf("first registry should win: %+v", spans)
	}
	if h2, _, ok := reg.Open(syntax.DocumentSpec{Language: "sql"}); !ok || h2.Highlight("SELECT", 0, 6)[0].Token != syntax.TokenString {
		t.Fatalf("second registry fallback failed")
	}

	// Non-comparable Registry and Palette must work in ggui.Env without panicking.
	pal := syntax.PaletteFunc(func(tok syntax.Token) color.Color {
		if tok == syntax.TokenKeyword {
			return color.RGBA{R: 0xaa, A: 0xff}
		}
		return nil
	})
	var seenReg syntax.Registry
	var seenPal syntax.Palette
	probe := ggui.Custom(func(*ggui.Mount) *envProbeNode {
		return &envProbeNode{onLayout: func(env ggui.Env) {
			seenReg = syntax.RegistryOf(env)
			seenPal = syntax.PaletteOf(env)
		}}
	})
	p := ggui.NewProbe(
		syntax.WithRegistry(reg, syntax.WithPalette(pal, probe)),
		ggui.Sz(40, 40),
	)
	defer p.Close()
	p.Frame()
	if seenReg == nil || seenPal == nil {
		t.Fatalf("env missing syntax registry/palette: reg=%v pal=%v", seenReg, seenPal)
	}
	if got := seenPal.SyntaxColor(syntax.TokenKeyword); got != (color.RGBA{R: 0xaa, A: 0xff}) {
		t.Fatalf("SyntaxColor(Keyword) = %v", got)
	}
}

type envProbeNode struct {
	onLayout func(ggui.Env)
}

func (w *envProbeNode) Layout(lc *ggui.Layout, cs ggui.Constraints) ggui.Size {
	if w.onLayout != nil {
		w.onLayout(lc.Env())
	}
	return cs.Constrain(ggui.Sz(10, 10))
}

func (*envProbeNode) Paint(*ggui.Paint) {}
