package gotool

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestExperimentIsSimdForGo127Alone(t *testing.T) {
	for _, c := range []struct{ version, have, want string }{
		{"go1.27.0", "", "simd"},
		{"go1.27.4", "", "simd"},
		{"go1.27", "", "simd"},
		{"go1.27rc1", "", "simd"},
		{"go1.27.4 X:greenteagc", "greenteagc", "greenteagc,simd"},
		{"go1.27.4", "simd", "simd"},
		{"go1.27.4", "nosimd", "nosimd"},
		{"go1.27.4", "greenteagc, simd", "greenteagc, simd"},
		{"go1.26.3", "", ""},
		{"go1.28.0", "", ""},
		{"go1.28.0", "greenteagc", "greenteagc"},
		{"go1.270.0", "", ""},
		{"devel go1.28-0123abc", "", ""},
		{"", "", ""},
	} {
		if got := Experiment(c.version, c.have); got != c.want {
			t.Errorf("Experiment(%q, %q) = %q, want %q", c.version, c.have, got, c.want)
		}
	}
}

// A program that says which of its two files it was built from: the one
// for the simd experiment or the one without.
func experimentProgram(t *testing.T) string {
	t.Helper()
	if testing.Short() {
		t.Skip("runs the go command")
	}
	dir := t.TempDir()
	for name, src := range map[string]string{
		"go.mod":   "module m\n\ngo 1.24\n",
		"main.go":  "package main\n\nfunc main() { print(built) }\n",
		"simd.go":  "//go:build goexperiment.simd\n\npackage main\n\nconst built = \"simd\"\n",
		"plain.go": "//go:build !goexperiment.simd\n\npackage main\n\nconst built = \"plain\"\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOEXPERIMENT", "")
	return dir
}

func buildAndRun(t *testing.T, dir string) string {
	t.Helper()
	exe := filepath.Join(t.TempDir(), "out")
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	if err := Build(t.Context(), BuildOptions{Dir: dir, Package: ".", Output: exe}); err != nil {
		t.Fatalf("Build failed: %v", err)
	}
	out, err := exec.Command(exe).CombinedOutput()
	if err != nil {
		t.Fatalf("running what was built: %v\n%s", err, out)
	}
	return string(out)
}

// What Build makes is what Experiment says of the toolchain that is
// here, whichever that is: with simd under Go 1.27 and without under
// another.
func TestBuildRunsWithTheToolchainsExperiment(t *testing.T) {
	dir := experimentProgram(t)
	env, err := Env(t.Context(), dir, nil, "GOVERSION")
	if err != nil {
		t.Fatal(err)
	}
	want := "plain"
	if Experiment(env["GOVERSION"], "") == "simd" {
		want = "simd"
	}
	if got := buildAndRun(t, dir); got != want {
		t.Errorf("%s built the %s program, want %s", env["GOVERSION"], got, want)
	}

	pkgs, err := Deps(t.Context(), ListOptions{Dir: dir}, ".")
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(pkgs, func(p Package) bool { return p.ImportPath == "m" })
	if i < 0 {
		t.Fatalf("the listing has no package m: %v", pkgs)
	}
	if files := strings.Join(pkgs[i].GoFiles, " "); !strings.Contains(files, want+".go") {
		t.Errorf("the listing is of %s, want the %s build's files", files, want)
	}
}

func TestBuildLeavesAnExperimentTurnedOffAlone(t *testing.T) {
	dir := experimentProgram(t)
	t.Setenv("GOEXPERIMENT", "nosimd")
	if got := buildAndRun(t, dir); got != "plain" {
		t.Errorf("with GOEXPERIMENT=nosimd the %s program was built, want plain", got)
	}
}
