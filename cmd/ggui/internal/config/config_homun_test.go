package config

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
)

func checkParseConfigProperty(t *homun.T) {
	mode := t.Draw("mode", gen.IntRange(0, 3))
	t.CoverOneOf("mode", 10, mode, 0, 1, 2, 3)

	var data []byte
	switch mode {
	case 0:
		// Valid TOML config generated from schema with varied formatting/quoting/Unicode.
		appName := t.Draw("app_name", gen.OneOf("", "Hello World", "한글 앱", "App 'Quoted'", "my-app_2"))
		appID := t.Draw("app_id", gen.OneOf("com.example.app", "io.ggui.test-1", "a.b.c"))
		ver := t.Draw("ver", gen.OneOf("0.1.0", "1.2", "3", "2.0.10"))
		renderer := t.Draw("renderer", gen.OneOf(RendererGo, RendererZZFX))
		display := t.Draw("display", gen.OneOf("", "remote", "window"))
		loader := t.Draw("loader", gen.OneOf(WebView2LoaderAuto, WebView2LoaderAlways, WebView2LoaderNever))
		useCRLF := t.Draw("crlf", gen.Bool())
		useSingle := t.Draw("single_quote", gen.Bool())
		quoteStr := func(s string) string {
			if useSingle && !strings.ContainsAny(s, "'\r\n") {
				return "'" + s + "'"
			}
			return strconv.Quote(s)
		}
		var b strings.Builder
		b.WriteString("# top comment 한글\n\n[app] # section comment\n")
		fmt.Fprintf(&b, "name = %s\n", quoteStr(appName))
		fmt.Fprintf(&b, "id = %s\n", quoteStr(appID))
		fmt.Fprintf(&b, "version = %s\n", quoteStr(ver))
		if t.Draw("has_icon", gen.Bool()) {
			fmt.Fprintf(&b, "icon = %s\n", quoteStr(t.Draw("icon", gen.OneOf("icon.png", "art/logo.SVG"))))
		}
		fmt.Fprintf(&b, "\n[build]\nrenderer = %s\n", quoteStr(renderer))
		if t.Draw("has_bin", gen.Bool()) {
			b.WriteString("[[build.binaries]]\npackage = \"./cmd/helper\"\n")
		}
		fmt.Fprintf(&b, "\n[dev]\ndisplay = %s\nenv = { \"KEY_1\" = \"val 한글\", \"DEBUG\" = \"1\" }\n", quoteStr(display))
		fmt.Fprintf(&b, "\n[windows]\nwebview2_loader = %s\n", quoteStr(loader))
		if t.Draw("has_plist", gen.Bool()) {
			b.WriteString("\n[macos.plist]\nNSUsage = \"설명 🚀\"\nLSUIElement = true\n\"CFBundle.Custom\" = 42\n")
			b.WriteString("CFBundleURLTypes = [{ CFBundleURLSchemes = [\"myapp\"] }]\n")
		}
		if t.Draw("has_dmg", gen.Bool()) {
			b.WriteString("\n[macos.dmg]\n# empty asks for DMG\n")
		}
		if t.Draw("has_pkg", gen.Bool()) {
			b.WriteString("\n[macos.pkg]\n")
		}
		if t.Draw("has_appcast", gen.Bool()) {
			b.WriteString("\n[release.appcast]\nchannel = \"beta\"\nphased_rollout = \"24h\"\n")
		}
		text := b.String()
		if useCRLF {
			text = strings.ReplaceAll(text, "\n", "\r\n")
		}
		data = []byte(text)

		cfg, err := Parse("ggui.toml", data)
		if err != nil {
			t.FailureID("config:valid_toml_rejected")
			t.Fatalf("valid TOML rejected:\n%s\nerr=%v", text, err)
		}
		if cfg.App.Name != appName || cfg.App.ID != appID || cfg.App.Version != ver || cfg.Build.Renderer != renderer {
			t.FailureID("config:valid_toml_field_drift")
			t.Fatalf("field mismatch: got %+v %+v", cfg.App, cfg.Build)
		}
		if cfg.Dev.Display != display || cfg.Windows.WebView2Loader != loader {
			t.FailureID("config:valid_toml_field_drift")
			t.Fatalf("field mismatch: dev=%+v win=%+v", cfg.Dev, cfg.Windows)
		}
		return

	case 1:
		// Seeded invalid TOML configs must always be rejected cleanly.
		bad := t.Draw("bad_toml", gen.OneOf(
			"[app]\nversion = \"1.2.3.4\"\n",
			"[app]\nid = \"not_a_bundle\"\n",
			"[app]\nname = \"bad/name\"\n",
			"[app]\nname = \"a..b\"\n",
			"[app]\nicon = \"icon.jpg\"\n",
			"[app]\nicon = \"icon.svgz\"\n",
			"[app]\npackage = \"\"\n",
			"[build]\nrenderer = \"metal\"\n",
			"[build]\ntags = [\"bad tag\"]\n",
			"[build]\noutput = \"\"\n",
			"[dev]\ndisplay = \"invalid\"\n",
			"[dev]\nenv = { \"BAD=KEY\" = \"1\" }\n",
			"[windows]\nwebview2_loader = \"sometimes\"\n",
			"[macos]\nminimum_system_version = \"13.x\"\n",
			"[macos]\ncategory = \"productivity\"\n",
			"[macos]\nsigning_identity = \"\"\n",
			"[macos.plist]\nBadFloat = nan\n",
			"[macos.plist]\nBadInf = inf\n",
			"[macos.plist]\nBadDate = 2026-01-01\n",
			"[macos.notary]\napple_id = \"a@b.com\"\n",
			"[macos.notary]\ntimeout = \"-1s\"\n",
			"[macos.dmg]\napp_position = [1]\n",
			"[linux]\nformats = [\"zip\"]\n",
			"[linux]\nformats = [\"deb\", \"deb\"]\n",
			"[release]\ntargets = []\n",
			"[release]\npublish = [\"homebrew\"]\n",
			"[release.appcast]\nfile = \"../evil.xml\"\n",
			"[release.appcast]\nmax_items = 0\n",
			"[unknown_section]\nfoo = 1\n",
			"[app]\ntypo_name = \"x\"\n",
			"[app]\nname = 123\n",
		))
		data = []byte(bad)
		if _, err := Parse("ggui.toml", data); err == nil {
			t.FailureID("config:invalid_toml_accepted")
			t.Fatalf("invalid TOML was accepted:\n%s", bad)
		} else {
			assertConfigErrorBounds(t, data, err)
		}
		return

	case 2:
		// Template round-trip for valid metadata (and arbitrary Unicode/quotes/backslashes in name).
		name := t.Draw("tpl_name", gen.OneOf("MyApp", "한글 앱", "App \"Q\" \\ S", "a\tb", "a\nb", "a\x00b", "a\x07b", "a\vb"))
		id := t.Draw("tpl_id", gen.OneOf("com.example.app", "org.test.my-app"))
		ver := t.Draw("tpl_ver", gen.OneOf("0.1.0", "1.0.0", "2.3"))
		data = Template(name, id, ver)
		cfg, err := Parse("ggui.toml", data)
		if !validAppName(name) {
			// Control characters are rejected by validation, not TOML syntax!
			if err == nil {
				t.FailureID("config:template_bad_name_accepted")
				t.Fatalf("Template accepted invalid app.name %q", name)
			}
			var e *Error
			if errors.As(err, &e) {
				t.FailureID("config:template_invalid_toml_syntax")
				t.Fatalf("Template(%q) produced unparseable TOML: %v", name, err)
			}
			return
		}
		if err != nil {
			t.FailureID("config:template_roundtrip_failed")
			t.Fatalf("Template(%q, %q, %q) failed Parse: %v", name, id, ver, err)
		}
		if cfg.App.Name != name || cfg.App.ID != id || cfg.App.Version != ver {
			t.FailureID("config:template_field_mismatch")
			t.Fatalf("Template round-trip mismatch: got %+v", cfg.App)
		}
		return

	case 3:
		// Arbitrary fuzz bytes: Parse must never panic and line numbers must stay in bounds.
		data = t.Draw("raw_bytes", gen.Bytes(0, 128))
		if _, err := Parse("ggui.toml", data); err != nil {
			assertConfigErrorBounds(t, data, err)
		}
	}
}

func assertConfigErrorBounds(t *homun.T, data []byte, err error) {
	maxLine := strings.Count(string(data), "\n") + 2
	checkOne := func(e *Error) {
		if e.Line < 0 || e.Line > maxLine {
			t.FailureID("config:error_line_out_of_bounds")
			t.Fatalf("error line %d out of bounds [0,%d] for %q: %v", e.Line, maxLine, data, e)
		}
	}
	var single *Error
	var multi Errors
	switch {
	case errors.As(err, &multi):
		if len(multi) == 0 {
			t.FailureID("config:empty_errors_slice")
			t.Fatalf("empty Errors returned")
		}
		for _, e := range multi {
			checkOne(e)
		}
	case errors.As(err, &single):
		checkOne(single)
	default:
		t.FailureID("config:unexpected_error_type")
		t.Fatalf("unexpected error type %T: %v", err, err)
	}
}

func TestParseAndValidateHomun(t *testing.T) {
	t.Parallel()
	homun.Check(t, checkParseConfigProperty, homun.WithPropID("config_parse"), homun.WithStrictCoverage())
}

func FuzzParseConfigHomun(f *testing.F) {
	homun.Fuzz(f, checkParseConfigProperty, homun.WithPropID("config_parse"))
}

func TestConfigTemplateRegressionHomun(t *testing.T) {
	t.Parallel()
	homun.Replay(t, "v1:f7bab6a7:4:c962ae79515cb37a:02060000", checkParseConfigProperty, homun.WithPropID("config_parse"))
}

func checkKeyLineProperty(t *homun.T) {
	mode := t.Draw("kl_mode", gen.IntRange(0, 1))
	t.CoverOneOf("kl_mode", 20, mode, 0, 1)

	if mode == 1 {
		// Fuzz arbitrary TOML bytes and key parts: must never panic and line must stay in bounds.
		data := t.Draw("kl_raw", gen.Bytes(0, 128))
		keyParts := t.Draw("kl_parts", gen.SliceOf(gen.StringUTF8(0, 10), 1, 4))
		line := keyLine(data, toml.Key(keyParts))
		maxLine := strings.Count(string(data), "\n") + 1
		if line < 0 || line > maxLine {
			t.FailureID("config:keyline_out_of_bounds")
			t.Fatalf("keyLine=%d out of [0,%d] for key=%v data=%q", line, maxLine, keyParts, data)
		}
		return
	}

	// Construct documents with comments, unrelated sections, multi-line strings,
	// quoted keys, and Unicode; verify keyLine locates the exact defining line.
	useCRLF := t.Draw("kl_crlf", gen.Bool())
	hasDecoy := t.Draw("kl_decoy", gen.Bool())
	delim := t.Draw("kl_multi_delim", gen.OneOf(`"""`, `'''`))
	targetKeyStyle := t.Draw("kl_style", gen.OneOf("bare", "quoted_simple", "quoted_unicode", "quoted_escaped_quote", "table_quoted_bracket", "inline_table"))
	t.CoverOneOf("kl_style", 5, targetKeyStyle, "bare", "quoted_simple", "quoted_unicode", "quoted_escaped_quote", "table_quoted_bracket", "inline_table")

	var lines []string
	lines = append(lines, "# header comment")
	lines = append(lines, "# name = \"comment decoy\"")
	if hasDecoy {
		lines = append(lines, "[unrelated]")
		lines = append(lines, fmt.Sprintf("desc = %s", delim))
		lines = append(lines, "[app]")
		lines = append(lines, "name = \"decoy inside multiline\"")
		lines = append(lines, "\"a\\\"b\" = 1")
		lines = append(lines, delim)
		lines = append(lines, "")
	}

	var wantKey toml.Key
	var wantLine int
	switch targetKeyStyle {
	case "bare":
		lines = append(lines, "[app] # trailing comment")
		lines = append(lines, "name = \"real\"")
		wantKey = toml.Key{"app", "name"}
		wantLine = len(lines)
	case "quoted_simple":
		lines = append(lines, "[macos.plist]")
		lines = append(lines, `"CustomKey" = "val"`)
		wantKey = toml.Key{"macos", "plist", "CustomKey"}
		wantLine = len(lines)
	case "quoted_unicode":
		lines = append(lines, "[macos.plist]")
		lines = append(lines, `"키이름" = "값"`)
		wantKey = toml.Key{"macos", "plist", "키이름"}
		wantLine = len(lines)
	case "quoted_escaped_quote":
		lines = append(lines, "[macos.plist]")
		lines = append(lines, `"a\"b" = "val"`)
		wantKey = toml.Key{"macos", "plist", `a"b`}
		wantLine = len(lines)
	case "table_quoted_bracket":
		lines = append(lines, `[macos.plist."a]b"]`)
		lines = append(lines, `k = "val"`)
		wantKey = toml.Key{"macos", "plist", "a]b", "k"}
		wantLine = len(lines)
	case "inline_table":
		lines = append(lines, `[macos]`)
		lines = append(lines, `plist = { "InlineKey" = 1 }`)
		wantKey = toml.Key{"macos", "plist", "InlineKey"}
		wantLine = len(lines)
	}
	lines = append(lines, "# footer comment")

	sep := "\n"
	if useCRLF {
		sep = "\r\n"
	}
	data := []byte(strings.Join(lines, sep) + sep)
	if _, err := toml.Decode(string(data), new(map[string]any)); err != nil {
		t.Fatalf("generated TOML invalid: %v\n%s", err, data)
	}
	got := keyLine(data, wantKey)
	if got != wantLine {
		t.FailureID("config:keyline_wrong_line")
		t.Fatalf("keyLine(%v) = %d, want %d (style=%s):\n%s", wantKey, got, wantLine, targetKeyStyle, data)
	}
}

func TestKeyLineHomun(t *testing.T) {
	t.Parallel()
	homun.Check(t, checkKeyLineProperty, homun.WithPropID("config_keyline"), homun.WithStrictCoverage())
}

func FuzzKeyLineHomun(f *testing.F) {
	homun.Fuzz(f, checkKeyLineProperty, homun.WithPropID("config_keyline"))
}

func TestKeyLineEscapedQuoteRegressionHomun(t *testing.T) {
	t.Parallel()
	homun.Replay(t, "v1:2793d2c5:5:fd3c418d2ffc013f:0000000003", checkKeyLineProperty, homun.WithPropID("config_keyline"))
}
