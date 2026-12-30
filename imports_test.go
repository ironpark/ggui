package ggui

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// enginePackages are the engines ggui is built on, below widgets, the
// reactive runtime and the frame. The Taskfile's bench default, ENGINES, is
// these with internal/reactive added and internal/xutil omitted (xutil has
// nothing to measure); TestBoundaryEnginesMatchTaskfile keeps them in step.
var enginePackages = []string{
	"internal/grapheme",
	"internal/fontsys",
	"internal/textlayout",
	"internal/paragraph",
	"widget/internal/imgcache",
	"internal/render",
	"internal/framestats",
	"internal/textedit",
	"widget/internal/editlayout",
	"internal/kinetics",
	"widget/internal/virtual",
	"internal/shape",
	"internal/xutil",
	"bvh",
	"region",
	"sumtree",
	"wcache",
	"internal/unicodeprop",
	"layout",
	"ui/internal/markdown",
}

// TestEnginePackagesStayBelowTheUI keeps the engines ggui is built on free
// of what ggui itself is: widgets, the reactive runtime and the frame. An
// engine that needs one of them has its boundary in the wrong place, and
// loses the benchmarks and tests that run it alone. It also keeps single-
// symbol edges like reactive -> layout and fontsys -> textedit from
// creeping back in.
func TestEnginePackagesStayBelowTheUI(t *testing.T) {
	if testing.Short() {
		t.Skip("lists the module's packages")
	}
	t.Parallel()
	const modPrefix = "github.com/ironpark/ggui/"
	uiForbidden := []string{
		"github.com/ironpark/ggui",
		"github.com/ironpark/ggui/internal/reactive",
		"github.com/ironpark/ggui/property",
	}
	extraForbidden := map[string][]string{
		"internal/fontsys":    {"github.com/ironpark/ggui/internal/textedit"},
		"internal/grapheme":   {"github.com/ironpark/ggui/internal/textedit", "github.com/ironpark/ggui/layout"},
		"internal/paragraph":  {"github.com/ironpark/ggui/internal/textedit"},
		"internal/textlayout": {"github.com/ironpark/ggui/internal/textedit"},
		"internal/reactive":   {"github.com/ironpark/ggui", "github.com/ironpark/ggui/layout", "github.com/ironpark/ggui/property"},
		"inspect":             {"github.com/ironpark/ggui/internal/a11y"},
	}

	// Query engines and packages with their own dependency rules in one go list call.
	targets := make([]string, 0, len(enginePackages)+3)
	isEngine := make(map[string]bool, len(enginePackages))
	for _, pkg := range enginePackages {
		targets = append(targets, "./"+pkg)
		isEngine[pkg] = true
	}
	targets = append(targets, "./internal/reactive", "./inspect", "./internal/placement")

	args := append([]string{"list", "-f", `{{.ImportPath}} {{join .Deps " "}}`}, targets...)
	out, err := exec.Command("go", args...).Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	seen := 0
	for line := range strings.SplitSeq(strings.TrimSpace(string(out)), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		seen++
		rel := strings.TrimPrefix(fields[0], modPrefix)
		deps := fields[1:]
		if rel == "internal/placement" {
			// Placement uses geometry and local storage only. Keep platform
			// discovery and developer overrides at the window boundary.
			for _, prefix := range []string{
				modPrefix + "internal/devstate", modPrefix + "internal/platform", modPrefix + "platform",
				"github.com/ironpark/ggfx", "github.com/ironpark/ggwd",
			} {
				for _, dep := range deps {
					if dep == prefix || strings.HasPrefix(dep, prefix+"/") {
						t.Errorf("%s depends on %s", rel, dep)
					}
				}
			}
		}
		if isEngine[rel] || rel == "internal/placement" {
			for _, f := range uiForbidden {
				if slices.Contains(deps, f) {
					t.Errorf("%s depends on %s", rel, f)
				}
			}
		}
		for _, f := range extraForbidden[rel] {
			if slices.Contains(deps, f) {
				t.Errorf("%s depends on %s", rel, f)
			}
		}
	}
	if seen != len(targets) {
		t.Fatalf("go list returned %d packages, want %d", seen, len(targets))
	}
}

// TestBoundaryEnginesMatchTaskfile keeps Taskfile.yml's ENGINES variable in
// sync with enginePackages (accounting for ENGINES including
// internal/reactive and omitting internal/xutil).
func TestBoundaryEnginesMatchTaskfile(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("Taskfile.yml")
	if err != nil {
		t.Fatalf("read Taskfile.yml: %v", err)
	}
	var raw string
	found := false
	for line := range strings.SplitSeq(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if after, ok := strings.CutPrefix(trimmed, "ENGINES:"); ok {
			raw = strings.TrimSpace(after)
			raw = strings.Trim(raw, `"'`)
			found = true
			break
		}
	}
	if !found || raw == "" {
		t.Fatal("Taskfile.yml: ENGINES variable not found")
	}

	var got []string
	for field := range strings.FieldsSeq(raw) {
		pkg, ok := strings.CutPrefix(field, "./")
		if !ok {
			t.Errorf("Taskfile.yml ENGINES entry %q should start with ./", field)
			pkg = field
		}
		got = append(got, pkg)
	}
	slices.Sort(got)
	if compact := slices.Compact(slices.Clone(got)); len(compact) != len(got) {
		t.Errorf("Taskfile.yml ENGINES contains duplicate entries: %v", got)
	}

	want := make([]string, 0, len(enginePackages))
	for _, pkg := range enginePackages {
		if pkg == "internal/xutil" {
			continue
		}
		want = append(want, pkg)
	}
	want = append(want, "internal/reactive")
	slices.Sort(want)

	if !slices.Equal(got, want) {
		var onlyTaskfile, onlyBoundary []string
		for _, p := range got {
			if !slices.Contains(want, p) {
				onlyTaskfile = append(onlyTaskfile, p)
			}
		}
		for _, p := range want {
			if !slices.Contains(got, p) {
				onlyBoundary = append(onlyBoundary, p)
			}
		}
		t.Errorf("Taskfile.yml ENGINES does not match imports_test.go enginePackages (+internal/reactive -internal/xutil):\n  only in Taskfile.yml:    %v\n  only in imports_test.go: %v", onlyTaskfile, onlyBoundary)
	}
}

// TestCoreDoesNotImportShipOrDev keeps the UI framework, its kernel
// foundations, and its optional app packages independent of shipping
// (ship/...) and developer tooling (dev/...). Those layers sit above the
// framework; keeping the edge one-way ensures apps that do not import them
// pull in none of them.
func TestCoreDoesNotImportShipOrDev(t *testing.T) {
	if testing.Short() {
		t.Skip("lists the module's packages")
	}
	t.Parallel()
	pkgs := []string{
		".",
		"./widget/...",
		"./ui/...",
		"./internal/a11y",
		"./inspect/...",
		"./bvh",
		"./region",
		"./sumtree",
		"./wcache",
		"./layout",
		"./property",
		"./platform",
		"./router",
		"./i18n",
		"./audio/...",
	}
	args := append([]string{"list", "-f", `{{.ImportPath}} {{join .Deps " "}}`}, pkgs...)
	out, err := exec.Command("go", args...).Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	for line := range strings.SplitSeq(strings.TrimSpace(string(out)), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		pkg := fields[0]
		for _, dep := range fields[1:] {
			if dep == "github.com/ironpark/ggui/ship" ||
				strings.HasPrefix(dep, "github.com/ironpark/ggui/ship/") ||
				dep == "github.com/ironpark/ggui/dev" ||
				strings.HasPrefix(dep, "github.com/ironpark/ggui/dev/") {
				t.Errorf("%s depends on %s", pkg, dep)
			}
		}
	}
}

// Optional packages use the public API except for framework signal access.
// Examples must use only public capabilities, including in tests.
func TestOptionalAndShipPackagesUsePublicAPI(t *testing.T) {
	t.Parallel()
	roots := []string{
		"examples",
		"router",
		"i18n",
		"audio",
		"inspect/panel",
		"ship/installer",
		"ship/updater",
		"fonts/geist",
		"fonts/gofont",
		"fonts/inter",
		"fonts/webfont",
	}
	fset := token.NewFileSet()
	for _, root := range roots {
		checked := 0
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") || root != "examples" && strings.HasSuffix(path, "_test.go") {
				return nil
			}
			checked++
			f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
			if err != nil {
				return err
			}
			for _, imp := range f.Imports {
				impPath, err := strconv.Unquote(imp.Path.Value)
				if err != nil {
					continue
				}
				if impPath == "github.com/ironpark/ggui/internal/reactive" && (root == "router" || root == "i18n" || strings.HasPrefix(root, "ship/")) {
					continue
				}
				if impPath == "github.com/ironpark/ggui/internal" || strings.HasPrefix(impPath, "github.com/ironpark/ggui/internal/") {
					t.Errorf("%s imports %s; %s must stay on ggui's public API", fset.Position(imp.Pos()), imp.Path.Value, root)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if checked == 0 {
			t.Errorf("checked 0 non-test Go files under %s", root)
		}
	}
}

// TestPlatformAndWDFXBoundaries keeps wdfx decoupled from internal/platform/webview
// (shared DirectComposition lives in internal/platform/dcomp) and keeps
// internal/platform free of reverse imports of the public platform package.
func TestPlatformAndWDFXBoundaries(t *testing.T) {
	if testing.Short() {
		t.Skip("lists the module's packages")
	}
	t.Parallel()
	out, err := exec.Command("go", "list", "-deps", "./wdfx").Output()
	if err != nil {
		t.Fatalf("go list ./wdfx: %v", err)
	}
	for dep := range strings.FieldsSeq(string(out)) {
		if dep == "github.com/ironpark/ggui/internal/platform/webview" ||
			strings.HasPrefix(dep, "github.com/ironpark/ggui/internal/platform/webview/") {
			t.Errorf("wdfx must not depend on %s; share DirectComposition via internal/platform/dcomp", dep)
		}
	}

	fset := token.NewFileSet()
	err = filepath.WalkDir("internal/platform", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range f.Imports {
			impPath, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				continue
			}
			if impPath == "github.com/ironpark/ggui/platform" || strings.HasPrefix(impPath, "github.com/ironpark/ggui/platform/") {
				t.Errorf("%s imports %s; internal/platform must not import public platform", fset.Position(imp.Pos()), impPath)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
