package main

import (
	"bytes"
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/ironpark/ggui/cmd/ggui/internal/scaffold"
)

var (
	helloFixtureOnce sync.Once
	helloFixtureRoot string
	helloFixtureDir  string
	helloFixtureLog  string
	helloFixtureErr  error
	helloFixtureSkip string
)

func TestMain(m *testing.M) {
	code := m.Run()
	if helloFixtureDir != "" {
		_ = os.RemoveAll(helloFixtureDir)
	}
	os.Exit(code)
}

// initHelloFixture scaffolds the "Hello World" ggui project once per test
// binary invocation (avoiding repeated full-graph go mod tidy runs) and copies
// it into an isolated per-test directory.
func initHelloFixture(t *testing.T, skipOnInitErr bool) (root, dir string) {
	t.Helper()
	buildEnv(t)
	helloFixtureOnce.Do(func() {
		r, err := filepath.Abs("../..")
		if err != nil {
			helloFixtureErr = err
			return
		}
		if data, err := os.ReadFile(filepath.Join(r, "go.mod")); err != nil || !strings.HasPrefix(string(data), "module "+scaffold.GGUI+"\n") {
			helloFixtureSkip = "not inside a ggui checkout: " + r
			return
		}
		tmp, err := os.MkdirTemp("", "ggui-hello-fixture-*")
		if err != nil {
			helloFixtureErr = err
			return
		}
		tpl := filepath.Join(tmp, "hello")
		var log bytes.Buffer
		if _, err := scaffold.Init(context.Background(), scaffold.Options{Dir: tpl, Name: "Hello World", Replace: r, Log: &log}); err != nil {
			_ = os.RemoveAll(tmp)
			helloFixtureErr = err
			helloFixtureLog = log.String()
			return
		}
		helloFixtureRoot = r
		helloFixtureDir = tmp
	})
	if helloFixtureSkip != "" {
		t.Skip(helloFixtureSkip)
	}
	if helloFixtureErr != nil {
		if skipOnInitErr {
			t.Skipf("a ggui project against %s needs the modules ggui requires, from the module cache or the network: %v\n%s", helloFixtureRoot, helloFixtureErr, helloFixtureLog)
		}
		t.Fatalf("%v\n%s", helloFixtureErr, helloFixtureLog)
	}
	dir = filepath.Join(t.TempDir(), "hello")
	copyFixtureTree(t, filepath.Join(helloFixtureDir, "hello"), dir)
	return helloFixtureRoot, dir
}

func copyFixtureTree(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}
