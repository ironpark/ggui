package gotool

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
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
