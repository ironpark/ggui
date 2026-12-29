package ui_test

import (
	"image/color"
	"os/exec"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/syntax"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

type testAsyncHighlighter struct {
	rev   *ggui.StateValue[uint64]
	ready atomic.Bool
	calls atomic.Int32
}

func (h *testAsyncHighlighter) Revision() ggui.Readable[uint64] { return h.rev }

func (h *testAsyncHighlighter) Highlight(src string, from, to int) []syntax.Span {
	h.calls.Add(1)
	if !h.ready.Load() || len(src) < 4 {
		return nil
	}
	return []syntax.Span{
		{Start: 0, End: 4, Token: syntax.TokenKeyword},
	}
}

func TestCodeBlockSyncAndAsyncHighlightingPreservesTextAndCopy(t *testing.T) {
	t.Parallel()
	code := "func main() { return }"
	hl := &testAsyncHighlighter{rev: ggui.State(uint64(0))}

	block := ui.CodeBlock(code).Language("go").Highlighter(hl)
	p := ggui.NewProbe(widget.Column(block), ggui.Sz(400, 200))
	defer p.Close()

	node(t, p.Semantics(), ggui.RoleText, code)
	callsBefore := hl.calls.Load()
	if callsBefore == 0 {
		t.Fatal("expected initial Highlight call")
	}

	// Completing async highlight bumps Revision and triggers a reactive relayout.
	hl.ready.Store(true)
	reactive.Set(hl.rev, 1)
	p.Frame()
	if hl.calls.Load() <= callsBefore {
		t.Fatal("bumping AsyncHighlighter.Revision did not re-run Highlight")
	}
	node(t, p.Semantics(), ggui.RoleText, code)

	// Copying must still yield the exact original source.
	p.Tap("Copy code")
	if got := p.Clipboard().Read(); got != code {
		t.Fatalf("copied %q, want %q", got, code)
	}
}

type stubRegistry struct {
	opens atomic.Int32
}

func (r *stubRegistry) Open(spec syntax.DocumentSpec) (syntax.Highlighter, syntax.LanguageMetadata, bool) {
	r.opens.Add(1)
	if spec.Language != "go" {
		return nil, syntax.LanguageMetadata{}, false
	}
	return syntax.HighlighterFunc(func(src string, from, to int) []syntax.Span {
		return []syntax.Span{
			{Start: 0, End: min(7, len(src)), Token: syntax.TokenKeyword},
		}
	}), syntax.LanguageMetadata{Name: "Go", Comment: "// "}, true
}

func TestCodeBlockEnvRegistryAndPalette(t *testing.T) {
	t.Parallel()
	reg := &stubRegistry{}
	var palCalls atomic.Int32
	pal := syntax.PaletteFunc(func(tok syntax.Token) color.Color {
		palCalls.Add(1)
		if tok == syntax.TokenKeyword {
			return color.RGBA{R: 0xdd, G: 0x22, B: 0x88, A: 0xff}
		}
		return nil
	})
	code := "package main\n"
	block := ui.CodeBlock(code).Language("go")
	p := ggui.NewProbe(
		syntax.WithRegistry(reg, syntax.WithPalette(pal, widget.Column(block))),
		ggui.Sz(360, 180),
	)
	defer p.Close()
	p.Frame()

	if reg.opens.Load() != 1 {
		t.Fatalf("expected registry Open to be cached across frames, got %d opens", reg.opens.Load())
	}
	if palCalls.Load() == 0 {
		t.Fatal("expected custom syntax.Palette from Env to be consulted")
	}
	node(t, p.Semantics(), ggui.RoleText, code)
}

func TestThemeSyntaxColorLightAndDark(t *testing.T) {
	t.Parallel()
	light, dark := theme.Default(), theme.Dark()
	if light.SyntaxColor(syntax.TokenPlain) != nil || dark.SyntaxColor(syntax.TokenPlain) != nil {
		t.Fatal("TokenPlain must return nil to inherit base ink")
	}
	for _, tok := range []syntax.Token{
		syntax.TokenComment, syntax.TokenKeyword, syntax.TokenString,
		syntax.TokenNumber, syntax.TokenType, syntax.TokenFunction,
		syntax.TokenDiffAdd, syntax.TokenDiffDelete, syntax.TokenHeading,
	} {
		lc, dc := light.SyntaxColor(tok), dark.SyntaxColor(tok)
		if lc == nil || dc == nil {
			t.Fatalf("missing syntax color for %v: light=%v dark=%v", tok, lc, dc)
		}
		if lc == dc {
			t.Errorf("light and dark syntax color for %v should differ: %v", tok, lc)
		}
	}
}

func TestUIDoesNotEmbedSyntaxBuiltin(t *testing.T) {
	if testing.Short() {
		t.Skip("lists package dependencies")
	}
	t.Parallel()
	out, err := exec.Command("go", "list", "-deps", ".").Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	for dep := range strings.FieldsSeq(string(out)) {
		if strings.HasPrefix(dep, "github.com/ironpark/ggui/syntax/builtin") {
			t.Errorf("ui package must not depend on %s", dep)
		}
	}
}
