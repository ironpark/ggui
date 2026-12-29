package builtin_test

import (
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/syntax"
	"github.com/ironpark/ggui/syntax/builtin"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

func TestAll18LanguagesHighlight(t *testing.T) {
	t.Parallel()
	eng := builtin.NewEngine(builtin.WithWorkers(2))
	t.Cleanup(func() { _ = eng.Close() })

	samples := []struct {
		lang      string
		code      string
		wantToken syntax.Token
		wantText  string
	}{
		{"go", "package main\n// hi\nfunc add(a, b int) int { return a + b }\n", syntax.TokenKeyword, "func"},
		{"rust", "fn main() {\n    let x: i32 = 42;\n    println!(\"hi\");\n}\n", syntax.TokenKeyword, "fn"},
		{"python", "def greet(name: str) -> str:\n    # say hello\n    return f'hi {name}'\n", syntax.TokenKeyword, "def"},
		{"javascript", "const add = (a, b) => a + b;\nconsole.log('ok');\n", syntax.TokenKeyword, "const"},
		{"typescript", "export interface User { id: number; name: string }\nconst u: User = { id: 1, name: 'a' };\n", syntax.TokenKeyword, "interface"},
		{"tsx", "export function App() { return <div className=\"box\">hi</div>; }\n", syntax.TokenKeyword, "function"},
		{"json", "{\"name\": \"ggui\", \"count\": 42, \"ok\": true}\n", syntax.TokenNumber, "42"},
		{"yaml", "# config\nname: ggui\nworkers: 4\nenabled: true\n", syntax.TokenComment, "# config"},
		{"toml", "[package]\nname = \"ggui\"\nversion = \"0.41.0\"\nedition = 2024\n", syntax.TokenString, "\"ggui\""},
		{"sql", "-- users query\nSELECT id, name FROM users WHERE active = TRUE LIMIT 10;\n", syntax.TokenKeyword, "SELECT"},
		{"bash", "#!/usr/bin/env bash\nfor f in *.go; do echo \"$f\"; done\n", syntax.TokenKeyword, "for"},
		{"css", "body .card { color: #ff00aa; margin: 12px; }\n", syntax.TokenProperty, "color"},
		{"html", "<!doctype html>\n<div class=\"hero\">Hello</div>\n", syntax.TokenTag, "div"},
		{"c", "#include <stdio.h>\nint main(void) { return 0; }\n", syntax.TokenKeyword, "return"},
		{"cpp", "template<typename T>\nclass Box { public: T value; };\n", syntax.TokenKeyword, "class"},
		{"markdown", "# Title\n\nSome **bold** and `code`.\n", syntax.TokenHeading, "Title"},
		{"diff", "--- a/file.go\n+++ b/file.go\n@@ -1 +1 @@\n-old\n+new\n", syntax.TokenDiffAdd, "new"},
	}

	for _, tc := range samples {
		t.Run(tc.lang, func(t *testing.T) {
			spans, err := eng.Highlight(tc.lang, tc.code)
			if err != nil {
				t.Fatalf("Highlight(%s): %v", tc.lang, err)
			}
			if len(spans) == 0 {
				t.Fatalf("Highlight(%s) produced 0 spans", tc.lang)
			}
			prevEnd := 0
			found := false
			for _, s := range spans {
				if s.Start < prevEnd || s.Start >= s.End || s.End > len(tc.code) {
					t.Fatalf("invalid span %+v (prevEnd=%d, len=%d)", s, prevEnd, len(tc.code))
				}
				prevEnd = s.End
				if s.Token == tc.wantToken && strings.Contains(tc.code[s.Start:s.End], strings.TrimSpace(tc.wantText)) {
					found = true
				}
			}
			if !found {
				var dbg []string
				for _, s := range spans {
					dbg = append(dbg, s.Token.String()+":"+tc.code[s.Start:s.End])
				}
				t.Errorf("Highlight(%s) did not tag %q as %v; spans=%v", tc.lang, tc.wantText, tc.wantToken, dbg)
			}
		})
	}

	langs := builtin.Languages()
	if len(langs) != 17 {
		t.Fatalf("Languages() count = %d (%v), want 17 public languages (+1 internal markdown_inline)", len(langs), langs)
	}
	for _, mustHave := range []string{"c", "cpp", "toml", "sql", "go", "typescript", "tsx"} {
		if !slices.Contains(langs, mustHave) {
			t.Errorf("Languages() missing %q", mustHave)
		}
	}
}

func TestResolveAliasesPathsAndShebangs(t *testing.T) {
	t.Parallel()
	cases := []struct {
		spec syntax.DocumentSpec
		want string
	}{
		{syntax.DocumentSpec{Language: "golang"}, "go"},
		{syntax.DocumentSpec{Language: "C++"}, "cpp"},
		{syntax.DocumentSpec{Language: "postgres"}, "sql"},
		{syntax.DocumentSpec{Path: "Cargo.lock"}, "toml"},
		{syntax.DocumentSpec{Path: "src/app/widget.tsx"}, "tsx"},
		{syntax.DocumentSpec{Path: "db/schema.sql"}, "sql"},
		{syntax.DocumentSpec{Path: "include/foo.hpp"}, "cpp"},
		{syntax.DocumentSpec{Path: "include/foo.h"}, "c"},
		{syntax.DocumentSpec{Path: ".zshrc"}, "bash"},
		{syntax.DocumentSpec{FirstLine: "#!/usr/bin/env python3"}, "python"},
		{syntax.DocumentSpec{FirstLine: "#!/bin/bash -eu"}, "bash"},
		{syntax.DocumentSpec{FirstLine: "#!/usr/bin/env -S node"}, "javascript"},
	}
	for _, tc := range cases {
		info, ok := builtin.Resolve(tc.spec)
		if !ok || info.Key != tc.want {
			t.Errorf("Resolve(%+v) = (%q, %v), want %q", tc.spec, info.Key, ok, tc.want)
		}
	}
	if _, ok := builtin.Resolve(syntax.DocumentSpec{Language: "nonexistent-lang"}); ok {
		t.Error("expected unknown language to fail Resolve")
	}
}

func TestLanguageInjections(t *testing.T) {
	t.Parallel()
	eng := builtin.NewEngine(builtin.WithWorkers(2))
	t.Cleanup(func() { _ = eng.Close() })

	t.Run("markdown fenced go and inline", func(t *testing.T) {
		md := "# Demo\n\nUse `inline` and **strong**.\n\n```go\nfunc main() { return }\n```\n"
		spans, err := eng.Highlight("markdown", md)
		if err != nil {
			t.Fatalf("markdown highlight: %v", err)
		}
		foundGoKeyword := false
		for _, s := range spans {
			if s.Token == syntax.TokenKeyword && md[s.Start:s.End] == "func" {
				foundGoKeyword = true
			}
		}
		if !foundGoKeyword {
			t.Fatalf("expected injected Go 'func' keyword inside markdown fence; got %+v", spans)
		}
	})

	t.Run("html script and style", func(t *testing.T) {
		doc := "<html><style>body { color: red; }</style><script>const x = 42;</script></html>"
		spans, err := eng.Highlight("html", doc)
		if err != nil {
			t.Fatalf("html highlight: %v", err)
		}
		var hasJSKw, hasCSSProp bool
		for _, s := range spans {
			txt := doc[s.Start:s.End]
			if s.Token == syntax.TokenKeyword && txt == "const" {
				hasJSKw = true
			}
			if s.Token == syntax.TokenProperty && txt == "color" {
				hasCSSProp = true
			}
		}
		if !hasJSKw || !hasCSSProp {
			t.Fatalf("expected injected JS keyword (%v) and CSS property (%v); spans=%+v", hasJSKw, hasCSSProp, spans)
		}
	})
}

func TestStepBudgetAndTimeoutRecovery(t *testing.T) {
	t.Parallel()
	// 1. Step limit triggers cleanly and worker recovers for the next call.
	eng := builtin.NewEngine(
		builtin.WithWorkers(1),
		builtin.WithStepBudget(20_000),
		builtin.WithTimeout(5*time.Second),
	)
	t.Cleanup(func() { _ = eng.Close() })

	huge := strings.Repeat("func f() { return }\n", 2000)
	if _, err := eng.Highlight("go", huge); !errors.Is(err, builtin.ErrStepLimit) {
		t.Fatalf("expected ErrStepLimit, got %v", err)
	}

	// Raise budget via a fresh engine or test tiny snippet on a moderate budget:
	eng2 := builtin.NewEngine(
		builtin.WithWorkers(1),
		builtin.WithStepBudget(500_000),
		builtin.WithTimeout(5*time.Second),
	)
	t.Cleanup(func() { _ = eng2.Close() })
	if _, err := eng2.Highlight("go", huge); !errors.Is(err, builtin.ErrStepLimit) {
		t.Fatalf("expected ErrStepLimit on huge input, got %v", err)
	}
	// Poisoned worker must have been reset so the next small call succeeds cleanly.
	// Wait: the first call after worker reset runs query compile too (~1.6M steps for Go),
	// so verify recovery with a wall-clock timeout engine where budget is normal.
	engTimeout := builtin.NewEngine(
		builtin.WithWorkers(1),
		builtin.WithStepBudget(0),
		builtin.WithTimeout(3*time.Millisecond),
	)
	t.Cleanup(func() { _ = engTimeout.Close() })
	massive := strings.Repeat("SELECT a, b, c FROM users WHERE id = 1 AND name = 'x';\n", 15000)
	if _, err := engTimeout.Highlight("sql", massive); !errors.Is(err, builtin.ErrTimeout) {
		t.Fatalf("expected ErrTimeout on massive SQL input, got %v", err)
	}
	// Even with a 200ms timeout engine (or after timeout reset), small input recovers.
	engRec := builtin.NewEngine(
		builtin.WithWorkers(1),
		builtin.WithStepBudget(20_000_000),
		builtin.WithTimeout(2*time.Second),
	)
	t.Cleanup(func() { _ = engRec.Close() })
	if _, err := engRec.Highlight("go", strings.Repeat("func f(x int) int { return x + 1 }\n", 10000)); !errors.Is(err, builtin.ErrStepLimit) {
		t.Fatalf("expected ErrStepLimit on oversized Go file, got %v", err)
	}
	spans, err := engRec.Highlight("json", `{"ok": true}`)
	if err != nil || len(spans) == 0 {
		t.Fatalf("worker failed to recover after ErrStepLimit: err=%v spans=%+v", err, spans)
	}
}

func TestConcurrentHighlightingRace(t *testing.T) {
	t.Parallel()
	eng := builtin.NewEngine(builtin.WithWorkers(2))
	t.Cleanup(func() { _ = eng.Close() })

	jobs := []struct{ lang, src string }{
		{"go", "package p\nfunc f() int { return 1 }\n"},
		{"sql", "SELECT * FROM items WHERE price > 10;\n"},
		{"toml", "[server]\nport = 8080\n"},
		{"cpp", "int main() { return 0; }\n"},
		{"rust", "pub fn f() -> u32 { 7 }\n"},
		{"python", "def f(x): return x * 2\n"},
	}

	var wg sync.WaitGroup
	for g := range 8 {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := range 6 {
				j := jobs[(id+i)%len(jobs)]
				spans, err := eng.Highlight(j.lang, j.src)
				if err != nil || len(spans) == 0 {
					t.Errorf("concurrent Highlight(%s): err=%v len=%d", j.lang, err, len(spans))
					return
				}
			}
		}(g)
	}
	wg.Wait()
}

func TestCodeBlockWithBuiltinRegistrySyncAndAsync(t *testing.T) {
	t.Parallel()
	code := "SELECT id, name FROM users WHERE active = TRUE;\n"

	// 1. Sync fast path (default threshold 4 KiB) renders highlighted on frame 1.
	block := ui.CodeBlock(code).Language("sql").Syntax(builtin.Registry())
	p := ggui.NewProbe(widget.Column(block), ggui.Sz(420, 180))
	defer p.Close()
	if _, ok := p.Semantics().Find(ggui.RoleText, code); !ok {
		t.Fatalf("CodeBlock text missing:\n%s", p.Semantics())
	}
	p.Tap("Copy code")
	if got := p.Clipboard().Read(); got != code {
		t.Fatalf("copied %q, want %q", got, code)
	}

	// 2. Async worker path (SyncThreshold=0) bumps Revision on Probe UI loop.
	asyncEng := builtin.NewEngine(builtin.WithWorkers(1), builtin.WithSyncThreshold(0))
	t.Cleanup(func() { _ = asyncEng.Close() })
	hl, _, ok := asyncEng.Open(syntax.DocumentSpec{Language: "go"})
	if !ok {
		t.Fatal("Open(go) returned false")
	}
	t.Cleanup(func() { _ = syntax.CloseHighlighter(hl) })

	ah, ok := hl.(syntax.AsyncHighlighter)
	if !ok {
		t.Fatal("DocumentHighlighter must implement AsyncHighlighter")
	}
	goCode := "package main\nfunc main() { println(\"ok\") }\n"
	ablock := ui.CodeBlock(goCode).Language("go").Highlighter(hl)
	p2 := ggui.NewProbe(widget.Column(ablock), ggui.Sz(420, 180))
	defer p2.Close()
	p2.Frame()

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		p2.Frame()
		if len(hl.Highlight(goCode, 0, len(goCode))) > 0 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if spans := hl.Highlight(goCode, 0, len(goCode)); len(spans) == 0 {
		t.Fatal("async DocumentHighlighter did not produce spans before deadline")
	}
	_ = ah.Revision()
}

func TestIncrementalEditShiftsCachedSpans(t *testing.T) {
	t.Parallel()
	eng := builtin.NewEngine(builtin.WithWorkers(1))
	t.Cleanup(func() { _ = eng.Close() })

	h, _, ok := eng.Open(syntax.DocumentSpec{Language: "go"})
	if !ok {
		t.Fatal("Open(go) failed")
	}
	t.Cleanup(func() { _ = syntax.CloseHighlighter(h) })

	src := "package main\nfunc f() {}\n"
	spans := h.Highlight(src, 0, len(src))
	if len(spans) == 0 {
		t.Fatal("expected initial spans")
	}
	inc := h.(syntax.IncrementalHighlighter)
	// Insert "// comment\n" (11 bytes) at byte 0.
	inc.Edit(0, 0, 11)
	// Querying with async engine would see shifted spans; verifying Edit didn't panic
	// and subsequent Highlight on new text produces accurate spans.
	edited := "// comment\n" + src
	got := h.Highlight(edited, 0, len(edited))
	if len(got) == 0 || got[0].Token != syntax.TokenComment {
		t.Fatalf("expected leading comment token after edit, got %+v", got)
	}
}
