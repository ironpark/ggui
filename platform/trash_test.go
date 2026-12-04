package platform

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMoveToTrashValidation(t *testing.T) {
	t.Parallel()

	if err := MoveToTrash(""); err == nil {
		t.Error("MoveToTrash(\"\") = nil; want error")
	}
	if err := MoveToTrash("bad\x00path"); err == nil {
		t.Error("MoveToTrash with NUL byte = nil; want error")
	}

	root := "/"
	if runtime.GOOS == "windows" {
		root = filepath.VolumeName(t.TempDir()) + `\`
	}
	if err := MoveToTrash(root); err == nil {
		t.Errorf("MoveToTrash(%q) = nil; want root rejection error", root)
	}
	if !isRootPath(root) {
		t.Errorf("isRootPath(%q) = false; want true", root)
	}
	if isRootPath(filepath.Join(t.TempDir(), "file.txt")) {
		t.Error("isRootPath returned true for non-root path")
	}
}

func TestMoveToTrashMissingFile(t *testing.T) {
	t.Parallel()

	missing := filepath.Join(t.TempDir(), "does-not-exist.txt")
	err := MoveToTrash(missing)
	if err == nil {
		t.Fatal("MoveToTrash on missing file = nil; want error")
	}
	if runtime.GOOS == "js" || runtime.GOOS == "wasip1" {
		if !errors.Is(err, ErrUnsupported) {
			t.Errorf("MoveToTrash on missing file = %v; want error wrapping ErrUnsupported", err)
		}
		return
	}
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("MoveToTrash on missing file = %v; want error wrapping os.ErrNotExist", err)
	}
}

func TestTrashPercentEncode(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		in, want string
	}{
		{"/home/user/plain-file_1.txt~", "/home/user/plain-file_1.txt~"},
		{"/home/user/my file 100%.txt", "/home/user/my%20file%20100%25.txt"},
		{"sub/dir/a#b?c=d", "sub/dir/a%23b%3Fc%3Dd"},
		{"/tmp/한글.txt", "/tmp/%ED%95%9C%EA%B8%80.txt"},
		{"/tmp/line\nbreak", "/tmp/line%0Abreak"},
	} {
		if got := trashPercentEncode(c.in); got != c.want {
			t.Errorf("trashPercentEncode(%q) = %q; want %q", c.in, got, c.want)
		}
	}
}

func TestFormatTrashInfo(t *testing.T) {
	t.Parallel()

	ts := time.Date(2026, 12, 4, 9, 5, 3, 0, time.UTC)
	got := string(formatTrashInfo("/home/alice/My File 100%.txt", ts))
	want := "[Trash Info]\nPath=/home/alice/My%20File%20100%25.txt\nDeletionDate=2026-12-04T09:05:03\n"
	if got != want {
		t.Errorf("formatTrashInfo:\n got %q\nwant %q", got, want)
	}
}

func TestTrashCandidateName(t *testing.T) {
	t.Parallel()

	if got := trashCandidateName("report.txt", 1); got != "report.txt" {
		t.Errorf("attempt 1 = %q; want report.txt", got)
	}
	if got := trashCandidateName("report.txt", 2); got != "report.txt.2" {
		t.Errorf("attempt 2 = %q; want report.txt.2", got)
	}
	if got := trashCandidateName("report.txt", 15); got != "report.txt.15" {
		t.Errorf("attempt 15 = %q; want report.txt.15", got)
	}

	longASCII := strings.Repeat("a", 300)
	for _, attempt := range []int{1, 2, 100} {
		name := trashCandidateName(longASCII, attempt)
		if len(name)+len(trashInfoExt) > trashNameMax {
			t.Errorf("attempt %d: len(%q)+len(.trashinfo) = %d > %d",
				attempt, name, len(name)+len(trashInfoExt), trashNameMax)
		}
	}

	// Multibyte UTF-8 truncation must not produce invalid UTF-8 sequences.
	longUTF8 := strings.Repeat("가", 100) // 300 bytes
	name := trashCandidateName(longUTF8, 2)
	if len(name)+len(trashInfoExt) > trashNameMax {
		t.Errorf("UTF-8 candidate too long: %d", len(name)+len(trashInfoExt))
	}
	if !strings.HasSuffix(name, ".2") {
		t.Errorf("UTF-8 candidate %q missing .2 suffix", name)
	}
}

func TestMountPointFromMountInfo(t *testing.T) {
	t.Parallel()

	sample := strings.Join([]string{
		`22 1 8:1 / / rw,relatime - ext4 /dev/sda1 rw`,
		`35 22 8:17 / /mnt/usb rw,relatime - vfat /dev/sdb1 rw`,
		`36 22 8:18 / /mnt/usb\040drive rw,relatime - ext4 /dev/sdc1 rw`,
		`37 22 8:19 / /mnt/usbb rw,relatime - ext4 /dev/sdd1 rw`,
	}, "\n")

	for _, c := range []struct {
		abs, want string
	}{
		{"/home/user/a.txt", "/"},
		{"/mnt/usb/docs/a.txt", "/mnt/usb"},
		{"/mnt/usb drive/a.txt", "/mnt/usb drive"},
		{"/mnt/usbb/a.txt", "/mnt/usbb"},
	} {
		if got := mountPointFromMountInfo(sample, c.abs); got != c.want {
			t.Errorf("mountPointFromMountInfo(%q) = %q; want %q", c.abs, got, c.want)
		}
	}
}

func TestFreeDesktopMoveToTrashInDir(t *testing.T) {
	t.Parallel()

	home := filepath.Join(t.TempDir(), "home")
	if got := freeDesktopHomeDataDir(func(string) string { return "/var/xdg-data/" }, home); got != "/var/xdg-data" {
		t.Fatalf("freeDesktopHomeDataDir(abs) = %q; want /var/xdg-data", got)
	}
	wantFallback := filepath.Join(home, ".local", "share")
	if got := freeDesktopHomeDataDir(func(string) string { return "relative/xdg" }, home); got != wantFallback {
		t.Fatalf("freeDesktopHomeDataDir(rel) = %q; want %q", got, wantFallback)
	}

	tmp := t.TempDir()
	trashDir := filepath.Join(tmp, "xdg-data", "Trash")
	now := time.Date(2026, 12, 4, 12, 30, 0, 0, time.UTC)

	// 1. Move a regular file with spaces in name.
	work := filepath.Join(tmp, "work")
	if err := os.MkdirAll(work, 0o755); err != nil {
		t.Fatal(err)
	}
	f1 := filepath.Join(work, "my note.txt")
	if err := os.WriteFile(f1, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := moveToTrashInDir(f1, trashDir, f1, now); err != nil {
		t.Fatalf("moveToTrashInDir(f1): %v", err)
	}
	if _, err := os.Lstat(f1); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("f1 still exists after trash: %v", err)
	}
	gotData, err := os.ReadFile(filepath.Join(trashDir, "files", "my note.txt"))
	if err != nil || string(gotData) != "hello" {
		t.Fatalf("trashed file = %q, %v; want hello", gotData, err)
	}
	gotInfo, err := os.ReadFile(filepath.Join(trashDir, "info", "my note.txt.trashinfo"))
	if err != nil {
		t.Fatalf("read trashinfo: %v", err)
	}
	wantInfo := string(formatTrashInfo(f1, now))
	if string(gotInfo) != wantInfo {
		t.Errorf("trashinfo =\n%s\nwant\n%s", gotInfo, wantInfo)
	}

	// 2. Collision retries: recreate same name and trash again -> .2
	if err := os.WriteFile(f1, []byte("second"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := moveToTrashInDir(f1, trashDir, f1, now); err != nil {
		t.Fatalf("moveToTrashInDir collision 2: %v", err)
	}
	got2, err := os.ReadFile(filepath.Join(trashDir, "files", "my note.txt.2"))
	if err != nil || string(got2) != "second" {
		t.Fatalf("collision .2 file = %q, %v; want second", got2, err)
	}
	if _, err := os.Stat(filepath.Join(trashDir, "info", "my note.txt.2.trashinfo")); err != nil {
		t.Fatalf("missing .2.trashinfo: %v", err)
	}

	// 3. Orphaned file in files/my note.txt.3 (without .trashinfo) must be
	// skipped and must not leave behind a dangling .3.trashinfo.
	orphan := filepath.Join(trashDir, "files", "my note.txt.3")
	if err := os.WriteFile(orphan, []byte("orphan"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f1, []byte("fourth"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := moveToTrashInDir(f1, trashDir, f1, now); err != nil {
		t.Fatalf("moveToTrashInDir collision 4: %v", err)
	}
	if _, err := os.Stat(filepath.Join(trashDir, "info", "my note.txt.3.trashinfo")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("orphan .3.trashinfo should have been rolled back, got err=%v", err)
	}
	got4, err := os.ReadFile(filepath.Join(trashDir, "files", "my note.txt.4"))
	if err != nil || string(got4) != "fourth" {
		t.Fatalf("collision .4 file = %q, %v; want fourth", got4, err)
	}

	// 4. Symlink handling (live symlink and dangling symlink).
	if runtime.GOOS != "windows" {
		target := filepath.Join(work, "target.txt")
		if err := os.WriteFile(target, []byte("keep-me"), 0o644); err != nil {
			t.Fatal(err)
		}
		link := filepath.Join(work, "live-link")
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
		if err := moveToTrashInDir(link, trashDir, link, now); err != nil {
			t.Fatalf("moveToTrashInDir(live-link): %v", err)
		}
		if _, err := os.Lstat(link); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("live-link still exists: %v", err)
		}
		if data, err := os.ReadFile(target); err != nil || string(data) != "keep-me" {
			t.Fatalf("symlink target was modified or removed: %q, %v", data, err)
		}
		trashedLink := filepath.Join(trashDir, "files", "live-link")
		fi, err := os.Lstat(trashedLink)
		if err != nil || fi.Mode()&os.ModeSymlink == 0 {
			t.Fatalf("trashed live-link is not a symlink: fi=%v, err=%v", fi, err)
		}

		dangling := filepath.Join(work, "dangling-link")
		if err := os.Symlink(filepath.Join(work, "nonexistent-target"), dangling); err != nil {
			t.Fatal(err)
		}
		if err := moveToTrashInDir(dangling, trashDir, dangling, now); err != nil {
			t.Fatalf("moveToTrashInDir(dangling-link): %v", err)
		}
		if _, err := os.Lstat(dangling); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("dangling-link still exists: %v", err)
		}
		if fi, err := os.Lstat(filepath.Join(trashDir, "files", "dangling-link")); err != nil || fi.Mode()&os.ModeSymlink == 0 {
			t.Fatalf("trashed dangling-link is not a symlink: fi=%v, err=%v", fi, err)
		}
	}

	// 5. Rollback on rename failure: missing source leaves no .trashinfo.
	missingSrc := filepath.Join(work, "missing-rollback.txt")
	if err := moveToTrashInDir(missingSrc, trashDir, missingSrc, now); err == nil {
		t.Fatal("moveToTrashInDir(missing) = nil; want error")
	}
	if _, err := os.Stat(filepath.Join(trashDir, "info", "missing-rollback.txt.trashinfo")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("rollback failed: trashinfo still exists (err=%v)", err)
	}
}

func TestMoveToTrashRealDarwin(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS-specific real NSFileManager trash test")
	}

	dir := t.TempDir()
	home, _ := os.UserHomeDir()
	cleanupTrash := func(base string) {
		if home == "" {
			return
		}
		_ = os.Remove(filepath.Join(home, ".Trash", base))
	}

	// Regular file.
	fileName := "ggui-trash-test-" + filepath.Base(dir) + ".txt"
	filePath := filepath.Join(dir, fileName)
	if err := os.WriteFile(filePath, []byte("trash me"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cleanupTrash(fileName) })

	if err := MoveToTrash(filePath); err != nil {
		t.Fatalf("MoveToTrash(%q): %v", filePath, err)
	}
	if _, err := os.Lstat(filePath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("file still exists after MoveToTrash: %v", err)
	}

	// Symlink (must move link itself, leaving target intact).
	targetPath := filepath.Join(dir, "target.txt")
	if err := os.WriteFile(targetPath, []byte("stay"), 0o600); err != nil {
		t.Fatal(err)
	}
	linkName := "ggui-trash-link-" + filepath.Base(dir)
	linkPath := filepath.Join(dir, linkName)
	if err := os.Symlink(targetPath, linkPath); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cleanupTrash(linkName) })

	if err := MoveToTrash(linkPath); err != nil {
		t.Fatalf("MoveToTrash(symlink): %v", err)
	}
	if _, err := os.Lstat(linkPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("symlink still exists after MoveToTrash: %v", err)
	}
	if data, err := os.ReadFile(targetPath); err != nil || string(data) != "stay" {
		t.Fatalf("symlink target altered after MoveToTrash: %q, %v", data, err)
	}

	// Dangling symlink.
	danglingName := "ggui-trash-dangling-" + filepath.Base(dir)
	danglingPath := filepath.Join(dir, danglingName)
	if err := os.Symlink(filepath.Join(dir, "missing-target"), danglingPath); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cleanupTrash(danglingName) })

	if err := MoveToTrash(danglingPath); err != nil {
		t.Fatalf("MoveToTrash(dangling symlink): %v", err)
	}
	if _, err := os.Lstat(danglingPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("dangling symlink still exists after MoveToTrash: %v", err)
	}
}
