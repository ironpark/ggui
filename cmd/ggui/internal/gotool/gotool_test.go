package gotool

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBuildStderrReceivesSuccessOutput(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the go command")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module m\n\ngo 1.24\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "")

	var stderr bytes.Buffer
	err := Build(t.Context(), BuildOptions{
		Dir:     dir,
		Package: ".",
		Output:  filepath.Join(dir, "out"),
		LDFlags: "-v",
		Stderr:  &stderr,
	})
	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}
	if stderr.Len() == 0 {
		t.Error("expected linker output on BuildOptions.Stderr, got empty buffer")
	}
}

func TestWithExperimentCachesAndInvalidatesOnGoModChange(t *testing.T) {
	dir := t.TempDir()
	modPath := filepath.Join(dir, "go.mod")
	if err := os.WriteFile(modPath, []byte("module m\n\ngo 1.24\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOWORK", "off")

	k1, ok := makeExpCacheKey(dir, nil)
	if !ok {
		t.Fatal("expected cacheable key")
	}
	expCacheMu.Lock()
	expCache[k1] = expCacheVal{version: "go1.27.5", experiment: ""}
	expCacheMu.Unlock()
	t.Cleanup(func() {
		expCacheMu.Lock()
		delete(expCache, k1)
		expCacheMu.Unlock()
	})

	// Cache hit must return GOEXPERIMENT=simd without spawning go env.
	got := withExperiment(t.Context(), dir, nil)
	if len(got) != 1 || got[0] != "GOEXPERIMENT=simd" {
		t.Fatalf("withExperiment cached = %q, want [GOEXPERIMENT=simd]", got)
	}

	// Updating go.mod mtime produces a distinct cache key.
	if err := os.WriteFile(modPath, []byte("module m\n\ngo 1.25\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	nextTime := time.Unix(0, k1.goModMtime).Add(2 * time.Second)
	if err := os.Chtimes(modPath, nextTime, nextTime); err != nil {
		t.Fatal(err)
	}
	k2, ok := makeExpCacheKey(dir, nil)
	if !ok || k2 == k1 {
		t.Fatalf("expected cache key change after go.mod mtime update: k1=%+v k2=%+v", k1, k2)
	}
}
