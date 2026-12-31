package main

import (
	"archive/zip"
	"bytes"
	"debug/macho"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/ironpark/ggui/cmd/ggui/internal/config"
	"github.com/ironpark/ggui/cmd/ggui/internal/linux/linuxtest"
	"github.com/ironpark/ggui/cmd/ggui/internal/termui"
	"github.com/ironpark/ggui/cmd/ggui/internal/zzfxlib"
)

// zzfxModule creates a minimal Go module requiring github.com/ggstaxx/ggfx at
// the version ggui itself requires, so what is built and run is the driver
// library, and its ABI, that ggui's apps ship. If initHost is true, main
// prints the active ggfx driver implementation and graphics library via
// host.Init(nil).
func zzfxModule(t *testing.T, initHost bool) string {
	t.Helper()
	if testing.Short() {
		t.Skip("cross-compiles programs with ggfx")
	}
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "-mod=mod")
	t.Setenv("CGO_ENABLED", "0")

	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	sumData, err := os.ReadFile(filepath.Join(root, "go.sum"))
	if err != nil {
		t.Skipf("cannot read root go.sum: %v", err)
	}

	rootMod, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Skipf("cannot read root go.mod: %v", err)
	}
	version := requiredVersion(string(rootMod), zzfxlib.GGFXModule)
	if version == "" {
		t.Fatalf("root go.mod requires no %s", zzfxlib.GGFXModule)
	}

	dir := t.TempDir()
	goMod := "module example.com/zzfxtiny\n\ngo 1.27\n\nrequire " + zzfxlib.GGFXModule + " " + version + "\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(goMod), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "go.sum"), sumData, 0o644); err != nil {
		t.Fatal(err)
	}
	mainSrc := "package main\n\nimport _ \"github.com/ggstaxx/ggfx/host\"\n\nfunc main() {}\n"
	if initHost {
		mainSrc = `package main

import (
	"fmt"
	"os"

	"github.com/ggstaxx/ggfx/host"
)

func main() {
	if err := host.Init(nil); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer func() { _ = host.Terminate() }()
	fmt.Println(host.DriverImplementation(), host.CurrentDriver().Library)
}
`
	}
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(mainSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	toml := "[app]\nname = \"ZZFXTiny\"\nid = \"com.example.zzfxtiny\"\n"
	if err := os.WriteFile(filepath.Join(dir, config.FileName), []byte(toml), 0o644); err != nil {
		t.Fatal(err)
	}
	// Resolve transitive go.mod requirements (e.g. purego) from the local cache.
	tidy := exec.Command("go", "mod", "tidy")
	tidy.Dir = dir
	if out, err := tidy.CombinedOutput(); err != nil {
		t.Skipf("go mod tidy against ggfx %s unavailable in this environment: %v\n%s", version, err, out)
	}
	return dir
}

// requiredVersion returns the version of module the go.mod text requires,
// or "" when it requires none.
func requiredVersion(goMod, module string) string {
	for line := range strings.Lines(goMod) {
		fields := strings.Fields(strings.TrimPrefix(strings.TrimSpace(line), "require "))
		if len(fields) >= 2 && fields[0] == module {
			return fields[1]
		}
	}
	return ""
}

func runBuildCapture(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var said, stdout, stderr bytes.Buffer
	saved := termui.Stderr
	termui.Stderr = termui.New(&said)
	defer func() { termui.Stderr = saved }()
	code := run(args, &stdout, &stderr)
	return code, stdout.String(), said.String() + stderr.String()
}

func TestBuildMacOSUniversalZZFXRenderer(t *testing.T) {
	dir := zzfxModule(t, true)
	out := t.TempDir()
	code, _, said := runBuildCapture(t, "build", dir, "--target", "macos", "--universal", "--renderer", "zzfx", "--out", out)
	if code != 0 {
		t.Fatalf("ggui build exited %d:\n%s", code, said)
	}
	if !strings.Contains(said, "zzfx,zzfxnoembed") {
		t.Errorf("build command did not pass zzfx,zzfxnoembed:\n%s", said)
	}

	app := filepath.Join(out, "ZZFXTiny.app")
	dylib := filepath.Join(app, "Contents", "Frameworks", zzfxlib.FileName("darwin"))
	f, err := macho.OpenFat(dylib)
	if err != nil {
		t.Fatalf("Contents/Frameworks/%s is not a universal Mach-O: %v", zzfxlib.FileName("darwin"), err)
	}
	var cpus []string
	for _, a := range f.Arches {
		cpus = append(cpus, a.Cpu.String())
	}
	f.Close()
	if strings.Join(cpus, " ") != "CpuAmd64 CpuArm64" {
		t.Errorf("dylib slices = %v, want [CpuAmd64 CpuArm64]", cpus)
	}

	if runtime.GOOS != "darwin" {
		return
	}
	if msg, err := exec.Command("codesign", "--verify", "--strict", "--deep", "-vv", app).CombinedOutput(); err != nil {
		t.Fatalf("codesign --verify failed:\n%s", msg)
	}
	exe := filepath.Join(app, "Contents", "MacOS", filepath.Base(dir))
	msg, err := exec.Command(exe).CombinedOutput()
	if err != nil {
		t.Fatalf("running bundled macOS zzfx binary failed: %v\n%s", err, msg)
	}
	if got := strings.TrimSpace(string(msg)); got != "zzfx Metal" {
		t.Errorf("bundled app reported %q, want %q", got, "zzfx Metal")
	}
}

func TestBuildWindowsZZFXRendererAndReleaseZip(t *testing.T) {
	dir := zzfxModule(t, false)
	t.Setenv("GOARCH", "amd64")

	// 1. Direct ggui build --target windows --renderer zzfx bundles zzfx_driver.dll beside Name.exe.
	out := t.TempDir()
	code, _, said := runBuildCapture(t, "build", dir, "--target", "windows", "--renderer", "zzfx", "--out", out)
	if code != 0 {
		t.Fatalf("ggui build windows exited %d:\n%s", code, said)
	}
	if !strings.Contains(said, "zzfx,zzfxnoembed") {
		t.Errorf("windows build did not pass zzfx,zzfxnoembed:\n%s", said)
	}
	dll := filepath.Join(out, zzfxlib.FileName("windows"))
	if fi, err := os.Stat(dll); err != nil || fi.Size() == 0 {
		t.Fatalf("expected %s beside exe: %v", dll, err)
	}

	// 2. Unsupported arch (386) warns and falls back to the Go renderer.
	t.Setenv("GOARCH", "386")
	out386 := t.TempDir()
	code, _, said386 := runBuildCapture(t, "build", dir, "--target", "windows", "--renderer", "zzfx", "--out", out386)
	if code != 0 {
		t.Fatalf("ggui build windows/386 exited %d:\n%s", code, said386)
	}
	if !strings.Contains(said386, "not available for windows/386") {
		t.Errorf("expected fallback warning for windows/386:\n%s", said386)
	}
	if _, err := os.Stat(filepath.Join(out386, zzfxlib.FileName("windows"))); err == nil {
		t.Error("unexpected zzfx_driver.dll for windows/386")
	}

	// 3. ggui release --dry-run includes zzfx_driver.dll in the Windows zip.
	t.Setenv("GOARCH", "amd64")
	relOut := t.TempDir()
	code, _, relSaid := runBuildCapture(t, "release", dir, "--dry-run", "--targets", "windows", "--arches", "amd64", "--publish", "none", "--renderer", "zzfx", "--out", relOut)
	if code != 0 {
		t.Fatalf("ggui release exited %d:\n%s", code, relSaid)
	}
	zipPath := filepath.Join(relOut, "release", "0.1.0", "zzfxtiny-0.1.0-windows-amd64.zip")
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		t.Fatalf("opening release zip %s: %v", zipPath, err)
	}
	defer zr.Close()
	var names []string
	for _, f := range zr.File {
		names = append(names, f.Name)
	}
	slices.Sort(names)
	want := []string{"ZZFXTiny.exe", "zzfx_driver.dll"}
	if !slices.Equal(names, want) {
		t.Errorf("windows release zip contains %v, want %v", names, want)
	}
}

func TestBuildLinuxZZFXRenderer(t *testing.T) {
	dir := zzfxModule(t, false)
	t.Setenv("GOARCH", "amd64")

	// Also verify auto-detection via manual --tags zzfx without --renderer.
	out := t.TempDir()
	code, _, said := runBuildCapture(t, "build", dir, "--target", "linux", "--format", "tar,deb,rpm", "--tags", "zzfx", "--out", out)
	if code != 0 {
		t.Fatalf("ggui build linux exited %d:\n%s", code, said)
	}
	if !strings.Contains(said, "zzfx,zzfxnoembed") {
		t.Errorf("linux build did not add zzfxnoembed:\n%s", said)
	}
	wantLDFlag := zzfxlib.LibraryPathLDFlag("../lib/zzfxtiny/libzzfx_driver.so")
	if !strings.Contains(said, wantLDFlag) {
		t.Errorf("linux build lacked LibraryPath ldflag %q:\n%s", wantLDFlag, said)
	}

	wantLib := "usr/lib/zzfxtiny/libzzfx_driver.so"
	gotTar := tarNames(t, filepath.Join(out, "zzfxtiny-0.1.0-linux-amd64.tar.gz"))
	if !slices.Contains(gotTar, wantLib) {
		t.Errorf("tarball %v missing %s", gotTar, wantLib)
	}

	deb, err := linuxtest.ReadDeb(filepath.Join(out, "zzfxtiny_0.1.0_amd64.deb"))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := deb.Files["/"+wantLib]; !ok {
		t.Errorf("deb missing /%s", wantLib)
	}
	if !strings.Contains(deb.Control["Depends"], config.VulkanDependsDeb) {
		t.Errorf("deb Depends = %q, want %s", deb.Control["Depends"], config.VulkanDependsDeb)
	}

	rpm, err := linuxtest.ReadRPM(filepath.Join(out, "zzfxtiny-0.1.0-1.x86_64.rpm"))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := rpm.Files["/"+wantLib]; !ok {
		t.Errorf("rpm missing /%s", wantLib)
	}
	if !slices.Contains(rpm.Requires, config.VulkanDependsRPM) {
		t.Errorf("rpm Requires = %v, want %s", rpm.Requires, config.VulkanDependsRPM)
	}

	// Explicit --renderer go overrides build.renderer = "zzfx".
	setTOML(t, dir, `id = "com.example.zzfxtiny"`, "id = \"com.example.zzfxtiny\"\n\n[build]\nrenderer = \"zzfx\"")
	outGo := t.TempDir()
	code, _, saidGo := runBuildCapture(t, "build", dir, "--target", "linux", "--renderer", "go", "--out", outGo)
	if code != 0 {
		t.Fatalf("ggui build --renderer go exited %d:\n%s", code, saidGo)
	}
	if strings.Contains(saidGo, "-tags") && strings.Contains(saidGo, "zzfx") {
		t.Errorf("--renderer go still passed zzfx tag:\n%s", saidGo)
	}
	if slices.Contains(tarNames(t, filepath.Join(outGo, "zzfxtiny-0.1.0-linux-amd64.tar.gz")), wantLib) {
		t.Errorf("--renderer go unexpectedly bundled %s", wantLib)
	}
}
