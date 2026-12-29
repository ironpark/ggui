package ui

import (
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)

func TestMarkdownExtensionHooks(t *testing.T) {
	var openedURL string
	var openedExt bool
	var codeCalls int
	var mathSrc string
	var imgDest string
	var ruleCalls int
	var menuDest string

	src := "See [Guide](https://example.com/guide)\n\n" +
		"![Diagram](arch.png)\n\n" +
		"```go\nfmt.Println(1)\n```\n\n" +
		"```math\nx^2 + y^2 = z^2\n```\n\n" +
		"---\n"

	md := Markdown(src).
		OwnSelectionArea(false).
		OnLinkOpen(func(u string, ext bool) { openedURL, openedExt = u, ext }).
		OnLinkMenu(func(u string) []MenuEntry {
			menuDest = u
			return []MenuEntry{MenuItem("Copy", func(ggui.UI) {})}
		}).
		OnCode(func(n int, s, lang string) ggui.Widget {
			codeCalls++
			return widget.Text("CUSTOM_CODE:" + lang)
		}).
		OnImage(func(dest, alt string) ggui.Widget {
			imgDest = dest
			return widget.Text("CUSTOM_IMG:" + alt)
		}).
		OnMath(func(s string, display bool) ggui.Widget {
			mathSrc = s
			return widget.Text("CUSTOM_MATH:" + s)
		}).
		OnRule(func(string) ggui.Widget {
			ruleCalls++
			return widget.Text("CUSTOM_RULE")
		})

	p := ggui.NewProbe(widget.SelectionArea(md), ggui.Sz(500, 400))
	defer p.Close()
	p.Frame()

	if codeCalls != 1 {
		t.Fatalf("codeCalls = %d, want 1", codeCalls)
	}
	if imgDest != "arch.png" {
		t.Fatalf("imgDest = %q, want arch.png", imgDest)
	}
	if mathSrc != "x^2 + y^2 = z^2" {
		t.Fatalf("mathSrc = %q, want x^2 + y^2 = z^2", mathSrc)
	}
	if ruleCalls != 1 {
		t.Fatalf("ruleCalls = %d, want 1", ruleCalls)
	}
	for _, want := range []string{"CUSTOM_CODE:go", "CUSTOM_IMG:Diagram", "CUSTOM_MATH:x^2 + y^2 = z^2", "CUSTOM_RULE"} {
		if _, ok := p.FindText(want); !ok {
			t.Errorf("missing rendered custom widget %q", want)
		}
	}

	link, ok := p.FindSemantics(ggui.RoleLink, "Guide")
	if !ok {
		t.Fatal("link Guide not found")
	}
	if link.Value != "https://example.com/guide" {
		t.Fatalf("link Value = %q, want https://example.com/guide", link.Value)
	}
	p.Click(link.Rect.Center())
	p.Frame()
	if openedURL != "https://example.com/guide" || openedExt {
		t.Fatalf("opened = (%q, %v), want (https://example.com/guide, false)", openedURL, openedExt)
	}

	p.ClickButton(link.Rect.Center(), ggui.MouseButtonRight)
	p.Frame()
	if menuDest != "https://example.com/guide" {
		t.Fatalf("menuDest = %q, want https://example.com/guide", menuDest)
	}
}

func TestMarkdownOptInDetailsFootnotesMathSVGRulesAndStrike(t *testing.T) {
	var mathCalls []string
	var svgSrc string
	var imgDests []string

	src := "Approx ~90 evals to ~4,340 evals and ~~struck~~.[^note]\n\n" +
		"Inline math $a^2 + b^2 = c^2$ and money $5 and $10.\n\n" +
		"$$\nE = mc^2\n$$\n\n" +
		"`★ Insight ─────────`\n\n" +
		"<details>\n<summary>More info</summary>\n\nHidden body text inside fold.\n\n</details>\n\n" +
		"<svg viewBox=\"0 0 10 10\"><circle cx=\"5\" cy=\"5\" r=\"4\"/></svg>\n\n" +
		"![Dark](logo-dark.png#gh-dark-mode-only) ![Light](logo-light.png#gh-light-mode-only)\n\n" +
		"[^note]: Footnote body text.\n"

	foldOpen := ggui.State(false)
	md := Markdown(src).
		Details(true).
		OnFold(func(_ int, _ bool) *ggui.StateValue[bool] { return foldOpen }).
		Footnotes(true).
		DrawnRules(true).
		DoubleTildeStrike(true).
		ThemeImages(true).
		OnMath(func(tex string, display bool) ggui.Widget {
			mathCalls = append(mathCalls, tex)
			return widget.Text("TEX:" + tex)
		}).
		OnSVG(func(raw string) ggui.Widget {
			svgSrc = raw
			return widget.Text("SVG_OK")
		}).
		OnImage(func(dest, alt string) ggui.Widget {
			imgDests = append(imgDests, dest)
			return widget.Text("IMG:" + alt)
		})

	p := ggui.NewProbe(md, ggui.Sz(640, 800))
	defer p.Close()
	p.Frame()

	// Default probe theme is Light, so only light-mode-only image renders.
	if len(imgDests) != 1 || imgDests[0] != "logo-light.png#gh-light-mode-only" {
		t.Fatalf("imgDests = %v, want [logo-light.png#gh-light-mode-only]", imgDests)
	}
	if svgSrc == "" {
		t.Fatal("expected OnSVG callback to fire")
	}
	if _, ok := p.FindText("SVG_OK"); !ok {
		t.Fatal("missing SVG_OK node")
	}
	if len(mathCalls) != 2 || mathCalls[0] != "a^2 + b^2 = c^2" || mathCalls[1] != "E = mc^2" {
		t.Fatalf("mathCalls = %v", mathCalls)
	}
	if _, ok := p.FindText("★ Insight"); !ok {
		t.Fatal("missing drawn rule title")
	}
	if _, ok := p.FindText("Footnote body text."); !ok {
		t.Fatal("missing footnote body")
	}
	// Single tildes must remain literal text, not strikethrough.
	foundApprox := false
	for _, n := range p.Semantics().All() {
		if n.Name != "" && containsSub(n.Name, "~90 evals to ~4,340 evals") {
			foundApprox = true
		}
	}
	if !foundApprox {
		t.Fatal("expected single-tilde prose to stay intact with DoubleTildeStrike(true)")
	}
	// Details summary exists; hidden body is closed until toggled.
	if _, ok := p.Find("More info"); !ok {
		t.Fatal("missing details summary trigger")
	}
}

func TestMarkdownPageAndFinder(t *testing.T) {
	var b []byte
	for range 30 {
		b = append(b, "Filler paragraph line for tall page scrolling.\n\n"...)
	}
	b = append(b, "Target alpha needle here.\n\nMore text with alpha again.\n"...)

	md := Markdown(string(b)).Details(true)
	finder := NewMarkdownFinder()
	p := ggui.NewProbe(MarkdownPage(md, finder), ggui.Sz(500, 260))
	defer p.Close()
	p.Frame()

	at, count := finder.Query("alpha")
	if at != 1 || count != 2 {
		t.Fatalf("Query(alpha) = (%d, %d), want (1, 2)", at, count)
	}
	p.Frame()
	p.Frame()
	if finder.ScrollOffset() <= 0 {
		t.Fatalf("expected finder to scroll to offscreen match, offset=%v", finder.ScrollOffset())
	}
	at, count = finder.Step(true)
	if at != 2 || count != 2 {
		t.Fatalf("Step(true) = (%d, %d), want (2, 2)", at, count)
	}
	finder.EndFind()
	if at, count := finder.Refresh(); at != 0 || count != 0 {
		t.Fatalf("Refresh after EndFind = (%d, %d), want (0, 0)", at, count)
	}
}

func containsSub(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
