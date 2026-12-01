package main

import (
	"bytes"
	"debug/macho"
	"debug/pe"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/ironpark/ggui/cmd/ggui/internal/linux/linuxtest"
	"github.com/ironpark/ggui/cmd/ggui/internal/termui"
)

func tinyWithHelper(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"go.mod": "module example.com/tinyapp\n\ngo 1.24\n",
		"ggui.toml": `[app]
name = "Tiny"
id = "com.example.tiny"
version = "0.1.0"
package = "./cmd/app"

[[build.binaries]]
name = "helperd"
package = "./cmd/helperd"
`,
		"cmd/app/main.go": "package main\n\nfunc main() {}\n",
		"cmd/helperd/main.go": `package main

import "fmt"

var version = "dev"

func main() {
	fmt.Println("helperd", version)
}
`,
	}
	for rel, content := range files {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestBuildCompanionBinariesAcrossTargets(t *testing.T) {
	if testing.Short() {
		t.Skip("cross-compiles programs for macOS, Linux, and Windows")
	}
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "-mod=mod")
	t.Setenv("CGO_ENABLED", "0")
	dir := tinyWithHelper(t)

	runBuild := func(t *testing.T, args ...string) (string, string) {
		t.Helper()
		out := t.TempDir()
		var said, stdout, stderr bytes.Buffer
		saved := termui.Stderr
		termui.Stderr = termui.New(&said)
		defer func() { termui.Stderr = saved }()
		wd, err := os.Getwd()
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Chdir(dir); err != nil {
			t.Fatal(err)
		}
		defer func() { _ = os.Chdir(wd) }()
		fullArgs := append([]string{"build", "--out", out, "--ldflags", "-X main.version=v1.2.3"}, args...)
		if code := run(fullArgs, &stdout, &stderr); code != 0 {
			t.Fatalf("ggui %v exited %d:\n%s%s", fullArgs, code, said.String(), stderr.String())
		}
		return out, said.String()
	}

	t.Run("macos_universal", func(t *testing.T) {
		out, _ := runBuild(t, "--target", "macos", "--universal")
		app := filepath.Join(out, "Tiny.app")
		helper := filepath.Join(app, "Contents", "MacOS", "helperd")
		f, err := macho.OpenFat(helper)
		if err != nil {
			t.Fatalf("helper is not a universal Mach-O binary: %v", err)
		}
		var cpus []string
		for _, a := range f.Arches {
			cpus = append(cpus, a.Cpu.String())
		}
		f.Close()
		if strings.Join(cpus, " ") != "CpuAmd64 CpuArm64" {
			t.Errorf("helper slices = %v", cpus)
		}
		if runtime.GOOS == "darwin" {
			if msg, err := exec.Command("codesign", "--verify", "--strict", "--deep", "-vv", app).CombinedOutput(); err != nil {
				t.Errorf("codesign --verify failed: %s", msg)
			}
			outBytes, err := exec.Command(helper).CombinedOutput()
			if err != nil {
				t.Fatalf("running helper %s: %v (%s)", helper, err, outBytes)
			}
			if got := strings.TrimSpace(string(outBytes)); got != "helperd v1.2.3" {
				t.Errorf("helper output = %q, want %q", got, "helperd v1.2.3")
			}
		}
	})

	t.Run("linux_tar_deb_rpm", func(t *testing.T) {
		t.Setenv("GOARCH", "amd64")
		out, _ := runBuild(t, "--target", "linux", "--format", "tar,deb,rpm")
		treeHelper := filepath.Join(out, "tiny-linux-amd64", "usr", "bin", "helperd")
		checkELF(t, treeHelper)
		names := tarNames(t, filepath.Join(out, "tiny-0.1.0-linux-amd64.tar.gz"))
		if !slices.Contains(names, "usr/bin/helperd") {
			t.Errorf("tarball missing usr/bin/helperd: %v", names)
		}
		deb, err := linuxtest.ReadDeb(filepath.Join(out, "tiny_0.1.0_amd64.deb"))
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := deb.Files["usr/bin/helperd"]; !ok {
			if _, okSlash := deb.Files["/usr/bin/helperd"]; !okSlash {
				t.Errorf("deb missing usr/bin/helperd: %v", deb.Files)
			}
		}
		rpm, err := linuxtest.ReadRPM(filepath.Join(out, "tiny-0.1.0-1.x86_64.rpm"))
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := rpm.Files["/usr/bin/helperd"]; !ok {
			t.Errorf("rpm missing /usr/bin/helperd: %v", rpm.Files)
		}
	})

	t.Run("windows", func(t *testing.T) {
		t.Setenv("GOARCH", "amd64")
		out, _ := runBuild(t, "--target", "windows")
		helper := filepath.Join(out, "helperd.exe")
		f, err := pe.Open(helper)
		if err != nil {
			t.Fatalf("helperd.exe is not a PE binary: %v", err)
		}
		f.Close()
	})
}
