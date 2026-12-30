package robustio

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// syncDir is a no-op on Windows because directory handles cannot be opened
// and flushed with Sync via os.Open.
func syncDir(string) error { return nil }

// renameMoveAside renames oldpath over newpath, cleaning up stale moved-aside
// files from earlier runs. If newpath is held open by a running process, it
// moves newpath aside first so the replacement still succeeds.
func renameMoveAside(oldpath, newpath string) error {
	cleanupOldAside(newpath)
	err := Rename(oldpath, newpath)
	if err == nil {
		return nil
	}
	aside := fmt.Sprintf("%s.old-%d", newpath, time.Now().UnixNano())
	if os.Rename(newpath, aside) == nil {
		if retryErr := Rename(oldpath, newpath); retryErr == nil {
			_ = os.Remove(aside)
			return nil
		}
		_ = os.Rename(aside, newpath)
	}
	return err
}

func cleanupOldAside(path string) {
	dir := filepath.Dir(path)
	prefix := filepath.Base(path) + ".old-"
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), prefix) {
			_ = os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}
