package placement

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestSaveRepairsCorruptFileAndKeepsOtherWindows(t *testing.T) {
	path := filepath.Join(t.TempDir(), "windows.json")
	if _, ok, err := Load(path, "main"); ok || err != nil {
		t.Fatalf("missing file: found %t, error %v", ok, err)
	}
	if err := os.WriteFile(path, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Save(path, "main", Record{Width: 640}); err == nil {
		t.Fatal("missing read error for corrupt file")
	}
	if err := Save(path, "other", Record{Width: 320}); err != nil {
		t.Fatal(err)
	}
	p, ok, err := Load(path, "main")
	if !ok || err != nil || p.Width != 640 {
		t.Fatalf("original record: %+v, found %t, error %v", p, ok, err)
	}
	if runtime.GOOS != "windows" && runtime.GOOS != "js" {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0600 {
			t.Errorf("permissions %o, want 0600", info.Mode().Perm())
		}
	}
}
