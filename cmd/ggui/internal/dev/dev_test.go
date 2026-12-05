package dev

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ironpark/ggui/cmd/ggui/internal/gotool"
)

// module writes a module with a main package that imports a package of
// its own, standing in for an app.
func module(t *testing.T, msg string) string {
	t.Helper()
	if testing.Short() {
		t.Skip("runs the go command")
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module app\n\ngo 1.24\n"), 0o644)
	os.MkdirAll(filepath.Join(dir, "msg"), 0o755)
	writeMsg(t, dir, msg)
	os.WriteFile(filepath.Join(dir, "main.go"), []byte(`package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"app/msg"
)

func main() {
	fmt.Println(msg.Text, os.Getenv("DEV_TEST"), len(os.Args)-1)
	c := make(chan os.Signal, 1)
	signal.Notify(c, syscall.SIGTERM, os.Interrupt)
	<-c
	fmt.Println("stopped", msg.Text)
}
`), 0o644)
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "")
	return dir
}

func writeMsg(t *testing.T, dir, msg string) {
	t.Helper()
	p := filepath.Join(dir, "msg", "msg.go")
	if err := os.WriteFile(p, []byte("package msg\n\nconst Text = "+`"`+msg+`"`+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Coarse file system clocks must still see a change.
	future := time.Now().Add(time.Duration(len(msg)) * time.Second)
	os.Chtimes(p, future, future)
}

func TestWatchSet(t *testing.T) {
	dir := module(t, "v1")
	extra := filepath.Join(dir, "ggui.toml")
	set, err := WatchSet(t.Context(), gotool.ListOptions{Dir: dir}, ".", []string{extra}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		filepath.Join(dir, "main.go"),
		filepath.Join(dir, "msg", "msg.go"),
		filepath.Join(dir, "msg"), // a file added there is seen
		filepath.Join(dir, "go.mod"),
		extra,
	} {
		if !slices.Contains(set, want) {
			t.Errorf("watch set lacks %s:\n%s", want, strings.Join(set, "\n"))
		}
	}
	for _, p := range set {
		if !strings.HasPrefix(p, dir) {
			t.Errorf("watch set holds %s, outside the module (the standard library?)", p)
		}
	}
}

// syncBuffer is a bytes.Buffer safe to write from the app's output copier
// while the test reads it.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

func waitFor(t *testing.T, buf *syncBuffer, want string) {
	t.Helper()
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		if strings.Contains(buf.String(), want) {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("no %q in:\n%s", want, buf.String())
}

// The whole loop: build and run, a change rebuilds and replaces the app,
// a broken change leaves it running, and cancelling stops it.
func TestNativeLoop(t *testing.T) {
	dir := module(t, "v1")
	var out, log syncBuffer
	n := &Native{
		Dir: dir, Package: ".", Watch: true,
		Args: []string{"a", "b"}, Env: map[string]string{"DEV_TEST": "env"},
		StopTimeout: 5 * time.Second,
		Log:         &log, Stdout: &out, Stderr: &out,
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- n.Run(ctx) }()

	// On Windows the request to stop is Ctrl-Break, which a test without
	// a console cannot deliver, and the app is killed instead.
	graceful := runtime.GOOS != "windows"

	waitFor(t, &out, "v1 env 2")
	writeMsg(t, dir, "v2")
	if graceful {
		waitFor(t, &out, "stopped v1") // asked to stop, and did
	}
	waitFor(t, &out, "v2 env 2")

	// A syntax error is found before the go command runs, when ggui's
	// parser is as new as the toolchain, as it is in a test.
	writeMsg(t, dir, "v3 broken\"")
	waitFor(t, &log, "syntax error; the app keeps running the last build that succeeded")
	if strings.Contains(out.String(), "stopped v2") {
		t.Error("a failed build stopped the running app")
	}

	// A comment changes nothing the compiler acts on.
	writeMsg(t, dir, "v2")
	for deadline := time.Now().Add(60 * time.Second); strings.Count(out.String(), "v2 env 2") < 2; {
		if time.Now().After(deadline) {
			t.Fatalf("not started again after the fix:\n%s", out.String())
		}
		time.Sleep(20 * time.Millisecond)
	}
	p := filepath.Join(dir, "msg", "msg.go")
	src, _ := os.ReadFile(p)
	os.WriteFile(p, append(src, "\n// A comment.\n"...), 0o644)
	waitFor(t, &log, filepath.Join("msg", "msg.go")+": comments only; not restarted")
	time.Sleep(300 * time.Millisecond)
	if n := strings.Count(out.String(), "v2 env 2"); n != 2 {
		t.Errorf("started %d times on v2, want 2: a comment restarted the app", n)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("Run = %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Run did not return after cancel")
	}
	if graceful && !strings.Contains(out.String(), "stopped v2") {
		t.Errorf("the app was not stopped gracefully on exit:\n%s", out.String())
	}
}

func TestDescribe(t *testing.T) {
	paths := []string{"/p/a.go", "/p/b/c.go", "/q/d.go", "/p/e.go", "/p/f.go"}
	for i, p := range paths {
		paths[i] = filepath.FromSlash(p)
	}
	got := describe(filepath.FromSlash("/p"), paths)
	if want := filepath.FromSlash("a.go, b/c.go, /q/d.go and 2 more"); got != want {
		t.Errorf("describe = %q, want %q", got, want)
	}
}

// ggui.toml edited while dev runs: its settings are read again, the app is
// rebuilt and started with them, and a file that cannot be read leaves
// the settings in use.
func TestNativeReloadsItsSettings(t *testing.T) {
	dir := module(t, "v1")
	cfg := filepath.Join(dir, "ggui.toml")
	write := func(s string) {
		t.Helper()
		if err := os.WriteFile(cfg, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
		future := time.Now().Add(time.Duration(len(s)) * time.Second)
		os.Chtimes(cfg, future, future)
	}
	write("one")
	var out, log syncBuffer
	n := &Native{
		Dir: dir, Package: ".", Watch: true,
		Args: []string{"a"}, Env: map[string]string{"DEV_TEST": "one"},
		Extra: []string{cfg}, Config: cfg,
		StopTimeout: 5 * time.Second,
		Log:         &log, Stdout: &out, Stderr: &out,
	}
	// The file's content stands for the settings it holds.
	n.Reload = func() (Settings, []string, error) {
		b, err := os.ReadFile(cfg)
		if err != nil {
			return Settings{}, nil, err
		}
		if string(b) == "broken" {
			return Settings{}, nil, os.ErrInvalid
		}
		return Settings{
			Args: []string{"a", "b"}, Env: map[string]string{"DEV_TEST": string(b)}, Extra: []string{cfg},
		}, []string{"dev.display changed: start ggui dev again"}, nil
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- n.Run(ctx) }()

	waitFor(t, &out, "v1 one 1")
	write("two")
	waitFor(t, &out, "v1 two 2")
	waitFor(t, &log, "read again")
	waitFor(t, &log, "dev.display changed")

	write("broken")
	waitFor(t, &log, "the settings it had stay in use")
	writeMsg(t, dir, "v2")
	waitFor(t, &out, "v2 two 2")

	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestPrependPathEnv(t *testing.T) {
	sep := string(os.PathListSeparator)
	got := prependPathEnv([]string{"FOO=bar", "PATH=/usr/bin" + sep + "/bin", "PATH=/custom" + sep + "/usr/bin"}, "/dev/bin")
	var pathVals []string
	for _, e := range got {
		if k, v, ok := strings.Cut(e, "="); ok && strings.EqualFold(k, "PATH") {
			pathVals = append(pathVals, v)
		}
	}
	if len(pathVals) != 1 {
		t.Fatalf("expected exactly 1 PATH entry, got %v", got)
	}
	want := strings.Join([]string{"/dev/bin", "/custom", "/usr/bin"}, sep)
	if pathVals[0] != want {
		t.Errorf("PATH = %q, want %q", pathVals[0], want)
	}
}

func FuzzPrependPathEnv(f *testing.F) {
	f.Add("PATH=/usr/bin:/bin", "/tmp/dev-bin", "/tmp/bundle-bin")
	f.Add("FOO=1\nPath=C:\\Windows;C:\\Tools", "C:\\Out", "")
	f.Add("", "/only/dir", "")
	f.Fuzz(func(t *testing.T, rawEnv, dir1, dir2 string) {
		if strings.ContainsRune(dir1, 0) || strings.ContainsRune(dir2, 0) ||
			strings.ContainsRune(dir1, os.PathListSeparator) || strings.ContainsRune(dir2, os.PathListSeparator) {
			return
		}
		var env []string
		if rawEnv != "" {
			env = strings.Split(rawEnv, "\n")
		}
		got := prependPathEnv(env, dir1, dir2)
		var pathEntries []string
		for _, e := range got {
			if k, v, ok := strings.Cut(e, "="); ok && (k == "PATH" || (runtime.GOOS == "windows" && strings.EqualFold(k, "PATH"))) {
				pathEntries = append(pathEntries, v)
			}
		}
		if dir1 == "" && dir2 == "" {
			return
		}
		if len(pathEntries) != 1 {
			t.Fatalf("got %d PATH entries in %v", len(pathEntries), got)
		}
		parts := strings.Split(pathEntries[0], string(os.PathListSeparator))
		wantFirst := dir1
		if wantFirst == "" {
			wantFirst = dir2
		}
		if len(parts) == 0 || parts[0] != wantFirst {
			t.Fatalf("first PATH entry = %v, want %q", parts, wantFirst)
		}
	})
}

func TestWatchSetWithCompanions(t *testing.T) {
	dir := module(t, "v1")
	helperDir := filepath.Join(dir, "cmd", "helperd")
	if err := os.MkdirAll(helperDir, 0o755); err != nil {
		t.Fatal(err)
	}
	helperMain := filepath.Join(helperDir, "main.go")
	if err := os.WriteFile(helperMain, []byte("package main\nfunc main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	set, err := WatchSet(t.Context(), gotool.ListOptions{Dir: dir}, ".", nil, nil, Companion{
		Name:    "helperd",
		Package: "./cmd/helperd",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(set, helperMain) {
		t.Errorf("WatchSet lacks companion source %s:\n%s", helperMain, strings.Join(set, "\n"))
	}
}

// Companion binaries in [[build.binaries]] are built into OutDir, prepended to
// PATH for the launched app, and rebuilt when companion sources change.
func TestNativeCompanionBinariesBuildPathAndRebuild(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the go command")
	}
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "")

	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module app\n\ngo 1.24\n"), 0o644)
	os.MkdirAll(filepath.Join(dir, "cmd", "app"), 0o755)
	os.MkdirAll(filepath.Join(dir, "cmd", "helperd"), 0o755)

	writeHelper := func(ver string) {
		p := filepath.Join(dir, "cmd", "helperd", "main.go")
		code := `package main

import "fmt"

var buildFlag = "unset"

func main() {
	fmt.Printf("helper=%s flag=%s\n", "` + ver + `", buildFlag)
}
`
		if err := os.WriteFile(p, []byte(code), 0o644); err != nil {
			t.Fatal(err)
		}
		future := time.Now().Add(time.Duration(len(ver)) * 2 * time.Second)
		os.Chtimes(p, future, future)
	}
	writeHelper("v1")

	appMain := `package main

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
)

func main() {
	path, err := exec.LookPath("helperd")
	if err != nil {
		fmt.Printf("lookpath-err=%v\n", err)
	} else {
		out, runErr := exec.Command("helperd").CombinedOutput()
		fmt.Printf("found=%s out=%s err=%v\n", path, strings.TrimSpace(string(out)), runErr)
	}
	c := make(chan os.Signal, 1)
	signal.Notify(c, syscall.SIGTERM, os.Interrupt)
	<-c
}
`
	os.WriteFile(filepath.Join(dir, "cmd", "app", "main.go"), []byte(appMain), 0o644)

	outDir := filepath.Join(dir, "build")
	var out, log syncBuffer
	n := &Native{
		Dir:        dir,
		Package:    "./cmd/app",
		Executable: "app",
		OutDir:     outDir,
		Binaries: []Companion{{
			Name:    "helperd",
			Package: "./cmd/helperd",
			LDFlags: "-X main.buildFlag=custom",
		}},
		Watch:       true,
		StopTimeout: 5 * time.Second,
		Log:         &log, Stdout: &out, Stderr: &out,
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- n.Run(ctx) }()
	defer cancel()

	waitFor(t, &out, "out=helper=v1 flag=custom err=<nil>")
	wantHelper := filepath.Join(outDir, exeFileName("helperd", ""))
	if _, err := os.Stat(wantHelper); err != nil {
		t.Errorf("expected staged companion binary at %s: %v", wantHelper, err)
	}
	if !strings.Contains(out.String(), "found="+wantHelper) {
		t.Errorf("expected LookPath to resolve %s from prepended PATH, got:\n%s", wantHelper, out.String())
	}

	// Editing only the companion binary's source triggers a rebuild and restart.
	writeHelper("v22")
	waitFor(t, &out, "out=helper=v22 flag=custom err=<nil>")

	cancel()
	if err := <-done; err != nil {
		t.Fatalf("Run = %v", err)
	}
}
