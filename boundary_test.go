package ggui

import (
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// TestEnginePackagesStayBelowTheUI keeps the engines ggui is built on free
// of what ggui itself is: widgets, the reactive runtime and the frame. An
// engine that needs one of them has its boundary in the wrong place, and
// loses the benchmarks and tests that run it alone.
func TestEnginePackagesStayBelowTheUI(t *testing.T) {
	if testing.Short() {
		t.Skip("lists the module's packages")
	}
	t.Parallel()
	// The Taskfile's bench default, ENGINES, is these with reactive, less
	// gem, which has nothing to measure.
	engines := []string{"internal/fontsys", "internal/textlayout", "internal/paragraph", "internal/imgcache", "internal/render", "internal/region", "internal/framestats", "internal/textedit", "internal/editlayout", "kinetics", "internal/virtual", "geom", "gem", "layout", "ui/internal/markdown"}
	forbidden := []string{"github.com/ironpark/ggui", "github.com/ironpark/ggui/internal/reactive", "github.com/ironpark/ggui/property"}
	for _, pkg := range engines {
		out, err := exec.Command("go", "list", "-deps", "./"+pkg).Output()
		if err != nil {
			t.Fatalf("go list %s: %v", pkg, err)
		}
		deps := strings.Fields(string(out))
		for _, f := range forbidden {
			if slices.Contains(deps, f) {
				t.Errorf("%s depends on %s", pkg, f)
			}
		}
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
		"./a11y",
		"./gem",
		"./geom",
		"./inspect/...",
		"./kinetics",
		"./layout",
		"./property",
		"./runtime",
		"./router",
		"./i18n",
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
