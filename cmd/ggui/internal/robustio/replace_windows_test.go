package robustio

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestReplaceFileMoveAsideReplacesOpenFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "helper.exe")
	if err := os.WriteFile(path, []byte("v1"), 0o755); err != nil {
		t.Fatal(err)
	}
	stale := path + ".old-12345"
	if err := os.WriteFile(stale, []byte("stale"), 0o755); err != nil {
		t.Fatal(err)
	}

	// Hold path open with FILE_SHARE_DELETE (as Windows allows renaming a running image).
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	h, err := syscall.CreateFile(p, syscall.GENERIC_READ,
		syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE,
		nil, syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.CloseHandle(h)

	if err := ReplaceFileMoveAside(path, strings.NewReader("v2"), 0o755); err != nil {
		t.Fatalf("ReplaceFileMoveAside over open file: %v", err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "v2" {
		t.Fatalf("read = %q, %v; want v2", got, err)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Errorf("stale moved-aside file %s was not cleaned up: %v", stale, err)
	}
}
