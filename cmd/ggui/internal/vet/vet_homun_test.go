package vet

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
)

var (
	warmStdOnce  sync.Once
	warmPkgCache map[pkgCacheKey]*pkgCacheEntry
	warmDirCache map[string]*pkgCacheEntry
)

func getWarmStdlibCaches() (map[pkgCacheKey]*pkgCacheEntry, map[string]*pkgCacheEntry) {
	warmStdOnce.Do(func() {
		tc := newTypeChecker()
		_, _ = tc.importPackage(nil, nil, "fmt", "")
		_, _ = tc.importPackage(nil, nil, "time", "")
		warmPkgCache = tc.pkgCache
		warmDirCache = tc.dirCache
	})
	return warmPkgCache, warmDirCache
}

func analyzeSourceCached(fset *token.FileSet, filename string, src []byte) ([]diagnostic, error) {
	if hasBuildIgnore(src) {
		return nil, nil
	}
	file, err := parser.ParseFile(fset, filename, src, 0)
	if err != nil {
		return nil, err
	}
	pkgCache, dirCache := getWarmStdlibCaches()
	tc := newTypeChecker()
	maps.Copy(tc.pkgCache, pkgCache)
	maps.Copy(tc.dirCache, dirCache)
	_, info := tc.checkPackage(fset, "", "", []*ast.File{file}, false)
	fc := &fileContext{
		fset:    fset,
		file:    file,
		info:    info,
		imports: parseFileImports(file, ""),
	}
	var diags []diagnostic
	runAllChecks(fc, &diags)
	return diags, nil
}

func hasCheck(diags []diagnostic, name string) bool {
	return slices.ContainsFunc(diags, func(d diagnostic) bool { return d.check == name })
}

func TestDiscardedWidgetHomun(t *testing.T) {
	t.Parallel()
	homun.Check(t, func(t *homun.T) {
		defective := t.Draw("defective", gen.Bool())
		kind := t.Draw("kind", gen.OneOf("bare_ctor", "chained_ctor", "var_value_fluent", "ui_ctor", "ggui_ctor"))
		t.CoverBool("defective", 25, 25, defective)
		t.CoverOneOf("kind", 5, kind, "bare_ctor", "chained_ctor", "var_value_fluent", "ui_ctor", "ggui_ctor")

		var body strings.Builder
		switch kind {
		case "bare_ctor":
			ctor := t.Draw("wctor", gen.OneOf("Box", "Text", "Row", "Column", "Hug", "Fill", "Expanded", "Spacer"))
			arg := ""
			if ctor == "Text" {
				arg = `"hi"`
			} else if ctor != "Spacer" {
				arg = `widget.Text("x")`
			}
			if defective {
				fmt.Fprintf(&body, "\twidget.%s(%s)\n", ctor, arg)
			} else {
				fmt.Fprintf(&body, "\tw := widget.%s(%s)\n\t_ = w\n", ctor, arg)
			}
		case "chained_ctor":
			setter := t.Draw("setter", gen.OneOf("Pad(8)", "Fill(0)", "Bold()", "Disabled(true)", "BindName(nil)"))
			if defective {
				fmt.Fprintf(&body, "\twidget.Box(widget.Text(\"x\")).%s\n", setter)
			} else {
				fmt.Fprintf(&body, "\tw := widget.Box(widget.Text(\"x\")).%s\n\t_ = w\n", setter)
			}
		case "var_value_fluent":
			if defective {
				body.WriteString("\tvar b widget.BoxWidget\n\tb.Pad(8)\n")
			} else {
				// Pointer receiver mutates in place and must NOT be flagged.
				body.WriteString("\tvar b *widget.BoxWidget\n\tb.Pad(8)\n")
			}
		case "ui_ctor":
			if defective {
				body.WriteString("\tui.Button(\"Save\").Disabled(true)\n")
			} else {
				body.WriteString("\tui.Toast(\"Saved\").Show(u)\n")
			}
		case "ggui_ctor":
			if defective {
				body.WriteString("\tggui.Component(func() ggui.Widget { return widget.Text(\"x\") })\n")
			} else {
				body.WriteString("\treturn ggui.Component(func() ggui.Widget { return widget.Text(\"x\") })\n")
			}
		}

		ret := ""
		if !defective && kind == "ggui_ctor" {
			ret = " ggui.Widget"
		}
		src := fmt.Sprintf(`package sample
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)
func build(u ggui.UI)%s {
%s}
`, ret, body.String())
		fset := token.NewFileSet()
		diags, err := analyzeSourceCached(fset, "sample.go", []byte(src))
		if err != nil {
			t.Fatalf("analyzeSource failed: %v\n%s", err, src)
		}
		got := hasCheck(diags, "discardedwidget")
		if defective && !got {
			t.FailureID("vet:discardedwidget_missed")
			t.Fatalf("missed discardedwidget defect:\n%s\ndiags=%+v", src, diags)
		}
		if !defective && got {
			t.FailureID("vet:discardedwidget_fp")
			t.Fatalf("false positive discardedwidget:\n%s\ndiags=%+v", src, diags)
		}
	}, homun.WithChecks(200), homun.WithStrictCoverage())
}

func TestDiscardedFluentHomun(t *testing.T) {
	t.Parallel()
	homun.Check(t, func(t *homun.T) {
		defective := t.Draw("defective", gen.Bool())
		kind := t.Draw("kind", gen.OneOf("entry", "toast", "theme", "i18n", "env", "constraints"))
		t.CoverBool("defective", 25, 25, defective)
		t.CoverOneOf("kind", 5, kind, "entry", "toast", "theme", "i18n", "env", "constraints")

		var stmt string
		switch kind {
		case "entry":
			if defective {
				stmt = `ui.Tab("Home").Disabled(true)`
			} else {
				stmt = `tab := ui.Tab("Home").Disabled(true); _ = tab`
			}
		case "toast":
			if defective {
				stmt = `ui.Toast("Saved").Title("OK")`
			} else {
				stmt = `ui.Toast("Saved").Title("OK").Show(u)`
			}
		case "theme":
			if defective {
				stmt = `theme.Default().Derive(nil)`
			} else {
				stmt = `th := theme.Default().Derive(nil); _ = th`
			}
		case "i18n":
			if defective {
				stmt = `i18n.T("Open").Context("verb")`
			} else {
				stmt = `msg := i18n.T("Open").Context("verb"); _ = msg`
			}
		case "env":
			if defective {
				stmt = `env.With(nil, "v")`
			} else {
				stmt = `env = env.With(nil, "v"); _ = env`
			}
		case "constraints":
			if defective {
				stmt = `c.Hugging(true)`
			} else {
				stmt = `c = c.Hugging(true); _ = c`
			}
		}

		src := fmt.Sprintf(`package sample
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/i18n"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/theme"
)
func build(u ggui.UI, env ggui.Env, c ggui.Constraints) {
	%s
}
`, stmt)
		fset := token.NewFileSet()
		diags, err := analyzeSourceCached(fset, "sample.go", []byte(src))
		if err != nil {
			t.Fatalf("analyzeSource failed: %v\n%s", err, src)
		}
		got := hasCheck(diags, "discardedfluent")
		if defective && !got {
			t.FailureID("vet:discardedfluent_missed")
			t.Fatalf("missed discardedfluent defect:\n%s\ndiags=%+v", src, diags)
		}
		if !defective && got {
			t.FailureID("vet:discardedfluent_fp")
			t.Fatalf("false positive discardedfluent:\n%s\ndiags=%+v", src, diags)
		}
	}, homun.WithChecks(200), homun.WithStrictCoverage())
}

func checkMisplacedRoleProperty(t *homun.T) {
	defective := t.Draw("defective", gen.Bool())
	role := t.Draw("role", gen.OneOf("Expanded", "Flexible", "Flex", "Shrinkable", "Spacer"))
	container := t.Draw("container", gen.OneOf(
		"widget.Box", "widget.Stack", "widget.StackOver", "widget.StackUnder",
		"widget.Wrap", "widget.Grid", "widget.Scroll", "widget.Align",
		"widget.Center", "widget.Padding", "ui.Card", "ui.Tooltip",
	))
	depth := t.Draw("proxy_depth", gen.IntRange(0, 3))
	useLocalVar := t.Draw("use_local_var", gen.Bool())
	useClosureProxy := t.Draw("use_closure_proxy", gen.Chance(1, 5))

	t.CoverBool("defective", 25, 25, defective)
	t.CoverOneOf("role", 5, role, "Expanded", "Flexible", "Flex", "Shrinkable", "Spacer")
	t.CoverBool("proxy_wrapped", 20, 10, depth > 0)

	inner := `widget.Text("leaf")`
	if defective {
		if role == "Spacer" {
			inner = `widget.Spacer()`
		} else if role == "Flex" {
			inner = `widget.Flex(1, widget.Text("leaf"))`
		} else {
			inner = fmt.Sprintf(`widget.%s(widget.Text("leaf"))`, role)
		}
	}

	// Wrap inner through 0..depth transparent proxy wrappers (incl. Hug/Fill!).
	expr := inner
	if useClosureProxy && defective {
		expr = fmt.Sprintf(`ggui.If(cond, func() ggui.Widget { return %s })`, expr)
	}
	for i := range depth {
		w := t.Draw(fmt.Sprintf("wrap_%d", i), gen.OneOf("widget.Hug", "widget.HugX", "widget.HugY", "widget.Fill", "widget.FillX", "widget.FillY", "widget.Opacity", "widget.ClipRoundRect"))
		switch w {
		case "widget.Opacity":
			expr = fmt.Sprintf(`widget.Opacity(%s, 0.5)`, expr)
		case "widget.ClipRoundRect":
			expr = fmt.Sprintf(`widget.ClipRoundRect(%s, 8)`, expr)
		default:
			expr = fmt.Sprintf(`%s(%s)`, w, expr)
		}
	}

	// Valid case: optionally wrap a Flow role inside Row/Column nested inside the non-Flow container.
	if !defective && t.Draw("valid_inside_row", gen.Bool()) {
		roleExpr := fmt.Sprintf(`widget.%s(widget.Text("ok"))`, role)
		if role == "Spacer" {
			roleExpr = `widget.Spacer()`
		} else if role == "Flex" {
			roleExpr = `widget.Flex(1, widget.Text("ok"))`
		}
		flow := t.Draw("flow", gen.OneOf("widget.Row", "widget.Column"))
		expr = fmt.Sprintf(`widget.Hug(%s(widget.Fill(%s)))`, flow, roleExpr)
	}

	pre := ""
	if useLocalVar {
		pre = fmt.Sprintf("\tw := %s\n", expr)
		expr = "w"
	}

	var root string
	switch container {
	case "widget.Grid":
		root = fmt.Sprintf(`widget.Grid(2, %s)`, expr)
	case "widget.StackOver":
		root = fmt.Sprintf(`widget.Stack(widget.Text("base")).Over(%s)`, expr)
	case "widget.StackUnder":
		root = fmt.Sprintf(`widget.Stack(widget.Text("base")).Under(%s)`, expr)
	default:
		root = fmt.Sprintf(`%s(%s)`, container, expr)
	}

	src := fmt.Sprintf(`package sample
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)
func build(cond bool) ggui.Widget {
%s	return %s
}
`, pre, root)
	fset := token.NewFileSet()
	diags, err := analyzeSourceCached(fset, "sample.go", []byte(src))
	if err != nil {
		t.Fatalf("analyzeSource failed: %v\n%s", err, src)
	}
	got := hasCheck(diags, "misplacedrole")
	if defective && !got {
		t.FailureID("vet:misplacedrole_missed")
		t.Fatalf("missed misplacedrole defect (useLocalVar=%v, useClosureProxy=%v):\n%s\ndiags=%+v", useLocalVar, useClosureProxy, src, diags)
	}
	if !defective && got {
		t.FailureID("vet:misplacedrole_fp")
		t.Fatalf("false positive misplacedrole:\n%s\ndiags=%+v", src, diags)
	}
}

func TestMisplacedRoleHomun(t *testing.T) {
	t.Parallel()
	homun.Check(t, checkMisplacedRoleProperty, homun.WithChecks(300), homun.WithStrictCoverage())
}

func TestMisplacedRoleClosureVarRegressionHomun(t *testing.T) {
	t.Parallel()
	homun.Replay(t, "v1:f3beecbc:6:9001ce75bec37640:010000000101", checkMisplacedRoleProperty, homun.WithPropID("TestMisplacedRoleHomun"))
}

func TestCtxEscapeHomun(t *testing.T) {
	t.Parallel()
	homun.Check(t, func(t *homun.T) {
		defective := t.Draw("defective", gen.Bool())
		capName := t.Draw("cap", gen.OneOf("Build", "Read", "UI", "Layout", "Paint", "Mount"))
		t.CoverBool("defective", 25, 25, defective)
		t.CoverOneOf("cap", 5, capName, "Build", "Read", "UI", "Layout", "Paint", "Mount")

		var imports, body, sigRet string
		if defective {
			sink := t.Draw("sink", gen.OneOf(
				"go_capture", "go_arg", "return_cap", "return_closure",
				"chan_send", "slice_append", "field_assign", "pkg_assign",
				"time_afterfunc", "post_closure", "composite_lit",
			))
			switch sink {
			case "go_capture":
				body = "\tgo func() { _ = c }()\n"
			case "go_arg":
				body = "\tgo consume(c)\n"
			case "return_cap":
				sigRet = " ggui." + capName
				body = "\treturn c\n"
			case "return_closure":
				sigRet = " func()"
				body = "\treturn func() { _ = c }\n"
			case "chan_send":
				body = "\tch <- c\n"
			case "slice_append":
				body = "\ts = append(s, c)\n\t_ = s\n"
			case "field_assign":
				body = "\th.f = c\n"
			case "pkg_assign":
				body = "\tglobalAny = c\n"
			case "time_afterfunc":
				imports = "\t\"time\"\n"
				body = "\ttime.AfterFunc(0, func() { _ = c })\n"
			case "post_closure":
				body = "\tu.Post(func() { _ = c })\n"
			case "composite_lit":
				body = "\tm := []any{c}\n\t_ = m\n"
			}
		} else {
			safe := t.Draw("safe", gen.OneOf("sync_use", "sync_closure", "defer_use", "shadowed_go"))
			switch safe {
			case "sync_use":
				body = "\t_ = c\n"
			case "sync_closure":
				body = "\tcb := func() { _ = c }\n\tcb()\n"
			case "defer_use":
				body = "\tdefer func() { _ = c }()\n"
			case "shadowed_go":
				body = "\tgo func(c int) { _ = c }(1)\n"
			}
		}

		src := fmt.Sprintf(`package sample
import (
	"github.com/ironpark/ggui"
%s)
var globalAny any
type holder struct{ f any }
func consume(any) {}
func f(c ggui.%s, u ggui.UI, ch chan any, s []any, h *holder)%s {
%s}
`, imports, capName, sigRet, body)
		fset := token.NewFileSet()
		diags, err := analyzeSourceCached(fset, "sample.go", []byte(src))
		if err != nil {
			t.Fatalf("analyzeSource failed: %v\n%s", err, src)
		}
		got := hasCheck(diags, "ctxescape")
		if defective && !got {
			t.FailureID("vet:ctxescape_missed")
			t.Fatalf("missed ctxescape defect:\n%s\ndiags=%+v", src, diags)
		}
		if !defective && got {
			t.FailureID("vet:ctxescape_fp")
			t.Fatalf("false positive ctxescape:\n%s\ndiags=%+v", src, diags)
		}
	}, homun.WithChecks(250), homun.WithStrictCoverage())
}

func checkSourceFmtProperty(t *homun.T) {
	mode := t.Draw("mode", gen.IntRange(0, 2))
	t.CoverOneOf("mode", 10, mode, 0, 1, 2)

	if mode == 2 {
		// Fuzz parseFormatVerbs and analyzeSource with arbitrary format strings: never panic.
		raw := t.Draw("raw_fmt", gen.StringUTF8(0, 32))
		_, _, _ = parseFormatVerbs(raw)
		src := fmt.Sprintf(`package sample
import "github.com/ironpark/ggui/widget"
func f() { _ = widget.Textf(%s, 1, "a") }
`, strconv.Quote(raw))
		fset := token.NewFileSet()
		if _, err := analyzeSourceCached(fset, "sample.go", []byte(src)); err != nil {
			t.Fatalf("analyzeSource failed for %q: %v", raw, err)
		}
		return
	}

	defective := mode == 1
	fn := t.Draw("fn", gen.OneOf("widget.Textf", "ui.Captionf", "ui.Titlef", "ui.Headingf", "ui.Monof", "ggui.Sprintf"))
	var call string
	if !defective {
		okCase := t.Draw("ok_case", gen.OneOf("str_int", "pct", "indexed", "star_width", "state_wrap", "fmt_negative_ctrl"))
		switch okCase {
		case "str_int":
			call = fmt.Sprintf(`%s("%%s: %%d", "a", 1)`, fn)
		case "pct":
			call = fmt.Sprintf(`%s("100%%%% ok")`, fn)
		case "indexed":
			call = fmt.Sprintf(`%s("%%[2]s %%[1]d", 42, "hi")`, fn)
		case "star_width":
			call = fmt.Sprintf(`%s("%%*d", 4, 7)`, fn)
		case "state_wrap":
			call = fmt.Sprintf(`%s("%%d", n)`, fn)
		case "fmt_negative_ctrl":
			// stdlib fmt.Sprintf must never be flagged by sourcefmt.
			call = `fmt.Sprintf("%d", "not-an-int")`
		}
	} else {
		badCase := t.Draw("bad_case", gen.OneOf(
			"cap_arg", "too_few", "too_many", "unused_indexed",
			"bad_verb_d_str", "bad_verb_s_int", "bad_verb_t_int",
			"bad_verb_star_str", "trailing_pct", "bad_index_zero", "bad_index_plus",
			"bad_index_before_width", "bad_index_before_prec_star",
		))
		switch badCase {
		case "cap_arg":
			call = fmt.Sprintf(`%s("%%v", u)`, fn)
		case "too_few":
			call = fmt.Sprintf(`%s("%%s %%d", "hi")`, fn)
		case "too_many":
			call = fmt.Sprintf(`%s("%%s", "hi", 1)`, fn)
		case "unused_indexed":
			call = fmt.Sprintf(`%s("%%[2]s", "unused", "hi")`, fn)
		case "bad_verb_d_str":
			call = fmt.Sprintf(`%s("%%d", "hi")`, fn)
		case "bad_verb_s_int":
			call = fmt.Sprintf(`%s("%%s", 42)`, fn)
		case "bad_verb_t_int":
			call = fmt.Sprintf(`%s("%%t", 1)`, fn)
		case "bad_verb_star_str":
			call = fmt.Sprintf(`%s("%%*d", "w", 1)`, fn)
		case "trailing_pct":
			call = fmt.Sprintf(`%s("100%%")`, fn)
		case "bad_index_zero":
			call = fmt.Sprintf(`%s("%%[0]s", "hi")`, fn)
		case "bad_index_plus":
			call = fmt.Sprintf(`%s("%%[+1]s", "hi")`, fn)
		case "bad_index_before_width":
			call = fmt.Sprintf(`%s("%%[1]4v", "hi")`, fn)
		case "bad_index_before_prec_star":
			call = fmt.Sprintf(`%s("%%[2].*d", 1, 2)`, fn)
		}
	}

	src := fmt.Sprintf(`package sample
import (
	"fmt"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)
func build(u ggui.UI, n *ggui.StateValue[int]) {
	_ = fmt.Sprint(u, n)
	_ = %s
}
`, call)
	fset := token.NewFileSet()
	diags, err := analyzeSourceCached(fset, "sample.go", []byte(src))
	if err != nil {
		t.Fatalf("analyzeSource failed: %v\n%s", err, src)
	}
	got := hasCheck(diags, "sourcefmt")
	if defective && !got {
		t.FailureID("vet:sourcefmt_missed")
		t.Fatalf("missed sourcefmt defect:\n%s\ndiags=%+v", src, diags)
	}
	if !defective && got {
		t.FailureID("vet:sourcefmt_fp")
		t.Fatalf("false positive sourcefmt:\n%s\ndiags=%+v", src, diags)
	}
}

func TestSourceFmtHomun(t *testing.T) {
	t.Parallel()
	homun.Check(t, checkSourceFmtProperty, homun.WithPropID("vet_sourcefmt"), homun.WithStrictCoverage())
}

func FuzzVetHomun(f *testing.F) {
	homun.Fuzz(f, checkSourceFmtProperty, homun.WithPropID("vet_sourcefmt"))
}

func TestSourceFmtPlusIndexRegressionHomun(t *testing.T) {
	t.Parallel()
	// Regression cases mined by TestSourceFmtHomun:
	//   %[+1]s  -> v1:9dc65d9b:3:2a7667682c1d81cc:01000a
	for _, tc := range []struct {
		name string
		call string
	}{
		{"plus_index", `widget.Textf("%[+1]s", "hi")`},
		{"index_before_width", `widget.Textf("%[1]4v", "hi")`},
		{"index_before_prec_star", `widget.Textf("%[2].*d", 1, 2)`},
		{"duplicate_index", `widget.Textf("%[1]5[2]d", 1, 2)`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			src := fmt.Sprintf(`package sample
import "github.com/ironpark/ggui/widget"
func build() { _ = %s }
`, tc.call)
			diags, err := analyzeSourceCached(token.NewFileSet(), "sample.go", []byte(src))
			if err != nil {
				t.Fatalf("analyzeSourceCached failed: %v", err)
			}
			if !hasCheck(diags, "sourcefmt") {
				t.Fatalf("expected sourcefmt diagnostic for %s, got %+v", tc.call, diags)
			}
		})
	}
}

// TestVetTypedFixtureHomun exercises real go/types resolution against a
// minimal stub module using CheckWithFixture and a reused typeChecker cache.
func TestVetTypedFixtureHomun(t *testing.T) {
	t.Parallel()
	type typedFixture struct {
		stubDir string
		tc      *typeChecker
	}
	homun.CheckWithFixture(t,
		func(tb testing.TB) (*typedFixture, func()) {
			root := tb.TempDir()
			files := map[string]string{
				"stub/go.mod": "module github.com/ironpark/ggui\n\ngo 1.27.0\n",
				"stub/ggui.go": `package ggui
type Widget interface{}
type Env struct{}
type Constraints struct{}
type UI struct{}
func (Env) With(any, any) Env { return Env{} }
func (Constraints) Hugging(bool) Constraints { return Constraints{} }
type StateValue[T any] struct{}
func (UI) Post(func()) {}
func Sprintf(string, ...any) string { return "" }
`,
				"stub/widget/widget.go": `package widget
import "github.com/ironpark/ggui"
type BoxWidget struct{}
func (BoxWidget) Pad(int) BoxWidget { return BoxWidget{} }
func Box(...ggui.Widget) BoxWidget { return BoxWidget{} }
func Row(...ggui.Widget) BoxWidget { return BoxWidget{} }
func Hug(ggui.Widget) ggui.Widget { return nil }
func Fill(ggui.Widget) ggui.Widget { return nil }
func Expanded(ggui.Widget) ggui.Widget { return nil }
func Text(string) ggui.Widget { return nil }
func Textf(string, ...any) ggui.Widget { return nil }
`,
				"stub/i18n/i18n.go": `package i18n
type Message struct{}
func T(string, ...any) Message { return Message{} }
func (Message) Context(string) Message { return Message{} }
`,
			}
			for rel, content := range files {
				full := filepath.Join(root, filepath.FromSlash(rel))
				if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
					panic(err)
				}
				if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
					panic(err)
				}
			}
			return &typedFixture{stubDir: filepath.Join(root, "stub"), tc: newTypeChecker()}, func() {}
		},
		func(t *homun.T, fix *typedFixture) {
			defective := t.Draw("defective", gen.Bool())
			check := t.Draw("check", gen.OneOf("misplacedrole", "discardedwidget", "discardedfluent", "ctxescape", "sourcefmt"))
			t.CoverOneOf("check", 5, check, "misplacedrole", "discardedwidget", "discardedfluent", "ctxescape", "sourcefmt")

			var body string
			switch check {
			case "misplacedrole":
				if defective {
					body = `_ = widget.Box(widget.Hug(widget.Expanded(widget.Text("x"))))`
				} else {
					body = `_ = widget.Box(widget.Row(widget.Fill(widget.Expanded(widget.Text("x")))))`
				}
			case "discardedwidget":
				if defective {
					body = `var b widget.BoxWidget; b.Pad(8)`
				} else {
					body = `var b widget.BoxWidget; b = b.Pad(8); _ = b`
				}
			case "discardedfluent":
				if defective {
					body = `i18n.T("Open").Context("verb")`
				} else {
					body = `m := i18n.T("Open").Context("verb"); _ = m`
				}
			case "ctxescape":
				if defective {
					body = `go func() { _ = u }()`
				} else {
					body = `_ = u`
				}
			case "sourcefmt":
				if defective {
					body = `_ = widget.Textf("%d", "wrong")`
				} else {
					body = `_ = widget.Textf("%d", 1)`
				}
			}
			pkgDir := t.TempDir()
			if err := os.WriteFile(filepath.Join(pkgDir, "go.mod"), []byte(
				"module example.com/case\n\ngo 1.27.0\n\nreplace github.com/ironpark/ggui => "+filepath.ToSlash(fix.stubDir)+"\n",
			), 0o644); err != nil {
				t.Fatalf("write go.mod: %v", err)
			}
			src := fmt.Sprintf(`package app
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/i18n"
	"github.com/ironpark/ggui/widget"
)
func run(u ggui.UI) {
	_ = u
	_ = i18n.T("")
	_ = widget.Text("")
	%s
}
`, body)
			file := filepath.Join(pkgDir, "main.go")
			if err := os.WriteFile(file, []byte(src), 0o644); err != nil {
				t.Fatalf("write main.go: %v", err)
			}
			ds, err := analyzeTargetDir(fix.tc, &targetDir{dir: pkgDir, scanDir: true}, false, make(map[string]bool))
			if err != nil {
				t.Fatalf("analyzeTargetDir failed: %v", err)
			}
			found := hasCheck(ds, check)
			if defective && !found {
				t.FailureID("vet:typed_missed_" + check)
				t.Fatalf("typed mode missed %s:\n%s\ndiags=%+v", check, src, ds)
			}
			if !defective && found {
				t.FailureID("vet:typed_fp_" + check)
				t.Fatalf("typed mode false positive %s:\n%s\ndiags=%+v", check, src, ds)
			}
		},
		homun.WithChecks(60),
		homun.WithStrictCoverage(),
	)
}
