package robustio

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestReplaceFileCreatesAndOverwritesAtomically(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "deep", "state.json")
	if err := ReplaceFile(path, []byte("v1"), 0o600); err != nil {
		t.Fatal(err)
	}
	var firstFile *os.File
	if runtime.GOOS != "windows" {
		var err error
		firstFile, err = os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer firstFile.Close()
	}
	firstInfo, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && firstInfo.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %o, want 0600", firstInfo.Mode().Perm())
	}

	if err := ReplaceFile(path, []byte("v2"), 0o640); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "v2" {
		t.Fatalf("read = %q, %v; want v2", got, err)
	}
	secondInfo, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		if secondInfo.Mode().Perm() != 0o640 {
			t.Fatalf("mode = %o, want 0640", secondInfo.Mode().Perm())
		}
		if os.SameFile(firstInfo, secondInfo) {
			t.Fatal("ReplaceFile kept the same inode; want atomic replacement with a fresh inode")
		}
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(entries) != 1 {
		t.Fatalf("dir holds %v, %v; want only state.json", entries, err)
	}
}

type failingReader struct {
	prefix string
	err    error
	sent   bool
}

func (r *failingReader) Read(p []byte) (int, error) {
	if !r.sent {
		r.sent = true
		n := copy(p, r.prefix)
		return n, nil
	}
	return 0, r.err
}

func TestReplaceFileFromAndCleanupOnError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "data.bin")
	if err := ReplaceFileFrom(path, strings.NewReader("initial"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "initial" {
		t.Fatalf("read = %q, %v; want initial", got, err)
	}

	boom := errors.New("stream interrupted")
	err := ReplaceFileFrom(path, &failingReader{prefix: "partial", err: boom}, 0o644)
	if !errors.Is(err, boom) {
		t.Fatalf("ReplaceFileFrom err = %v, want %v", err, boom)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "initial" {
		t.Fatalf("after failed stream, read = %q, %v; want initial untouched", got, err)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(entries) != 1 {
		t.Fatalf("dir holds %v, %v; want no stray temp files", entries, err)
	}
}

func TestReplaceFileFuncAndCleanupOnError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.txt")
	if err := ReplaceFileFunc(path, 0o644, func(w io.Writer) error {
		_, err := io.WriteString(w, "good")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "good" {
		t.Fatalf("read = %q, %v; want good", got, err)
	}

	boom := errors.New("checksum mismatch")
	err := ReplaceFileFunc(path, 0o644, func(w io.Writer) error {
		_, _ = io.WriteString(w, "corrupt")
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("ReplaceFileFunc err = %v, want %v", err, boom)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "good" {
		t.Fatalf("after failed callback, read = %q, %v; want good untouched", got, err)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(entries) != 1 {
		t.Fatalf("dir holds %v, %v; want no stray temp files", entries, err)
	}
}

func TestReplaceFileMoveAside(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bin", "helper")
	if err := ReplaceFileMoveAside(path, strings.NewReader("v1"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := ReplaceFileMoveAside(path, strings.NewReader("v2"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "v2" {
		t.Fatalf("read = %q, %v; want v2", got, err)
	}
	if runtime.GOOS != "windows" {
		fi, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if fi.Mode().Perm() != 0o755 {
			t.Fatalf("mode = %o, want 0755", fi.Mode().Perm())
		}
	}
}

func TestReplaceFileWithAndCleanupOnError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cache", "viewer")
	if err := ReplaceFileWith(path, func(tmp string) error {
		return os.WriteFile(tmp, []byte("exe-v1"), 0o755)
	}); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "exe-v1" {
		t.Fatalf("read = %q, %v; want exe-v1", got, err)
	}

	boom := errors.New("external tool failed")
	err := ReplaceFileWith(path, func(tmp string) error {
		_ = os.WriteFile(tmp, []byte("half-built"), 0o755)
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("ReplaceFileWith err = %v, want %v", err, boom)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "exe-v1" {
		t.Fatalf("after failed produce, read = %q, %v; want exe-v1 untouched", got, err)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(entries) != 1 {
		t.Fatalf("dir holds %v, %v; want no stray temp files", entries, err)
	}
}
