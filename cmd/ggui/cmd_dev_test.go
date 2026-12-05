package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/ironpark/ggui/cmd/ggui/internal/config"
	"github.com/ironpark/ggui/cmd/ggui/internal/project"
	"github.com/ironpark/ggui/cmd/ggui/internal/termui"
)

func TestResolveBundleDir(t *testing.T) {
	root := t.TempDir()
	proj := &project.Project{Root: root, Config: config.Defaults()}
	outDir := proj.Path(proj.Config.Build.Output)

	// Default is build.output.
	got, err := resolveBundleDir(proj, outDir, "", false)
	if err != nil || got != outDir {
		t.Fatalf("default = %q, %v; want %q", got, err, outDir)
	}

	// dev.bundle_dir resolves relative to project root.
	proj.Config.Dev.BundleDir = "dev-out"
	got, err = resolveBundleDir(proj, outDir, "", false)
	want := filepath.Join(root, "dev-out")
	if err != nil || got != want {
		t.Fatalf("dev.bundle_dir = %q, %v; want %q", got, err, want)
	}

	// --bundle-dir flag takes precedence over dev.bundle_dir.
	flagDir := filepath.Join(t.TempDir(), "custom")
	got, err = resolveBundleDir(proj, outDir, flagDir, true)
	if err != nil || got != flagDir {
		t.Fatalf("--bundle-dir = %q, %v; want %q", got, err, flagDir)
	}
}

func TestDevHelpMentionsBundleAndMenuBar(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"help", "dev"}, &out, &errOut); code != 0 {
		t.Fatalf("help dev exited %d: %s", code, errOut.String())
	}
	help := out.String()
	for _, want := range []string{"--bundle-dir", "--sign", "Name.dev.app", "dev.bundle_dir", "dev.identity"} {
		if !strings.Contains(help, want) {
			t.Errorf("ggui help dev lacks %q", want)
		}
	}
	if strings.Contains(help, "no tray icon") {
		t.Error("ggui help dev still claims tray icon is unsupported in remote mode")
	}
}

func TestDevCompanionBinariesEndToEnd(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs a multi-binary project")
	}
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "-mod=mod")

	dir := t.TempDir()
	reportFile := filepath.Join(dir, "report.txt")
	files := map[string]string{
		"go.mod": "module example.com/multidev\n\ngo 1.24\n",
		"ggui.toml": `[app]
name = "Multi"
id = "com.example.multi"
version = "0.1.0"
package = "./cmd/app"

[build]
output = "bin"
ldflags = "-X main.ver=from-build"

[[build.binaries]]
name = "helperd"
package = "./cmd/helperd"
`,
		"cmd/helperd/main.go": `package main

import "fmt"

var ver = "unset"

func main() {
	fmt.Println("helperd-ran", ver)
}
`,
		"cmd/app/main.go": `package main

import (
	"os"
	"os/exec"
)

func main() {
	out, err := exec.Command("helperd").CombinedOutput()
	if err != nil {
		os.WriteFile(os.Args[1], []byte("ERR: "+err.Error()+"\n"+string(out)), 0o644)
		os.Exit(1)
	}
	os.WriteFile(os.Args[1], out, 0o644)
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

	code := run([]string{"dev", "--no-watch", "--display", "window", "--sign", "-", "--", reportFile}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("ggui dev exited %d:\n%s%s", code, said.String(), stderr.String())
	}
	gotBytes, err := os.ReadFile(reportFile)
	if err != nil {
		t.Fatalf("reading report: %v", err)
	}
	if got := strings.TrimSpace(string(gotBytes)); got != "helperd-ran from-build" {
		t.Errorf("app report = %q, want %q", got, "helperd-ran from-build")
	}

	helperName := "helperd"
	if runtime.GOOS == "windows" {
		helperName += ".exe"
	}
	if _, err := os.Stat(filepath.Join(dir, "bin", helperName)); err != nil {
		t.Errorf("expected companion binary in bin/%s: %v", helperName, err)
	}
	if runtime.GOOS == "darwin" {
		if _, err := os.Stat(filepath.Join(dir, "bin", "Multi.dev.app", "Contents", "MacOS", "helperd")); err != nil {
			t.Errorf("expected companion binary inside Multi.dev.app/Contents/MacOS/helperd: %v", err)
		}
	}
}

func TestDevCompanionCollisionRejected(t *testing.T) {
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "-mod=mod")
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/clash\n\ngo 1.24\n"), 0o644)
	os.MkdirAll(filepath.Join(dir, "cmd", "app"), 0o755)
	os.WriteFile(filepath.Join(dir, "cmd", "app", "main.go"), []byte("package main\nfunc main() {}\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "ggui.toml"), []byte(`[app]
package = "./cmd/app"

[[build.binaries]]
name = "app"
package = "./cmd/app"
`), 0o644)

	var said, stdout, stderr bytes.Buffer
	saved := termui.Stderr
	termui.Stderr = termui.New(&said)
	defer func() { termui.Stderr = saved }()

	code := run([]string{"dev", filepath.Join(dir, "cmd", "app"), "--no-watch", "--display", "window"}, &stdout, &stderr)
	if code == 0 || !strings.Contains(stderr.String(), "conflicts with main executable") {
		t.Fatalf("code=%d stderr=%q, want collision error", code, stderr.String())
	}
}
