//go:build (linux && !android) || freebsd || netbsd || openbsd || dragonfly

package platform

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func moveToTrash(path string) error {
	abs, info, err := resolveTrashPath(path)
	if err != nil {
		return err
	}
	if trashInSandbox() {
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("%s: %w", portalTrashSymlinkErrMsg, ErrUnsupported)
		}
		return trashFilePortal(abs, info)
	}
	return moveToTrashFreeDesktop(abs, info)
}

func moveToTrashFreeDesktop(abs string, info os.FileInfo) error {
	itemDev, ok := fileInfoDev(info)
	if !ok {
		return errors.New("platform: move to trash: unable to determine filesystem device")
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("platform: move to trash: %w", err)
	}
	homeDataDir := freeDesktopHomeDataDir(os.Getenv, home)
	homeDev, err := existingAncestorDev(homeDataDir)
	if err != nil {
		return fmt.Errorf("platform: move to trash: stat home data dir: %w", err)
	}

	var trashDir, pathValue string
	if itemDev == homeDev {
		trashDir = filepath.Join(homeDataDir, "Trash")
		pathValue = abs
	} else {
		topdir, err := findMountTopDir(abs, itemDev)
		if err != nil {
			return fmt.Errorf("platform: move to trash: find mount root: %w", err)
		}
		trashDir, err = resolveVolumeTrashDir(topdir)
		if err != nil {
			return fmt.Errorf("platform: move to trash: %w", err)
		}
		rel, err := filepath.Rel(topdir, abs)
		if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, "../") {
			return fmt.Errorf("platform: move to trash: path %q is outside mount %q", abs, topdir)
		}
		pathValue = rel
	}

	return moveToTrashInDir(abs, trashDir, pathValue, time.Now())
}

func fileInfoDev(info os.FileInfo) (uint64, bool) {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || st == nil {
		return 0, false
	}
	return uint64(st.Dev), true
}

func statPathDev(p string) (uint64, error) {
	fi, err := os.Stat(p)
	if err != nil {
		return 0, err
	}
	dev, ok := fileInfoDev(fi)
	if !ok {
		return 0, errors.New("missing stat_t")
	}
	return dev, nil
}

// existingAncestorDev returns the device ID of dir or its closest existing
// ancestor directory.
func existingAncestorDev(dir string) (uint64, error) {
	cur := filepath.Clean(dir)
	for {
		dev, err := statPathDev(cur)
		if err == nil {
			return dev, nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return 0, err
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return 0, err
		}
		cur = parent
	}
}

// findMountTopDir locates the mountpoint directory containing abs on device
// itemDev. It checks /proc/self/mountinfo when available (Linux) and falls
// back to walking parent directories until stat.Dev changes.
func findMountTopDir(abs string, itemDev uint64) (string, error) {
	if data, err := os.ReadFile("/proc/self/mountinfo"); err == nil {
		if mp := mountPointFromMountInfo(string(data), abs); mp != "" {
			if dev, serr := statPathDev(mp); serr == nil && dev == itemDev {
				return mp, nil
			}
		}
	}

	cur := filepath.Dir(abs)
	if dev, err := statPathDev(cur); err != nil || dev != itemDev {
		return "", fmt.Errorf("platform: cannot determine mount topdir for %q", abs)
	}
	for {
		parent := filepath.Dir(cur)
		if parent == cur {
			return cur, nil
		}
		dev, err := statPathDev(parent)
		if err != nil {
			return cur, nil
		}
		if dev != itemDev {
			return cur, nil
		}
		cur = parent
	}
}

// resolveVolumeTrashDir implements FreeDesktop Trash Spec 1.0 section
// "Trash directories" for non-home mountpoints:
//  1. $topdir/.Trash/$uid if $topdir/.Trash is a sticky, non-symlink directory.
//  2. Otherwise $topdir/.Trash-$uid (mode 0700).
func resolveVolumeTrashDir(topdir string) (string, error) {
	uid := os.Getuid()
	uidStr := strconv.Itoa(uid)

	shared := filepath.Join(topdir, ".Trash")
	if fi, err := os.Lstat(shared); err == nil {
		if fi.IsDir() && fi.Mode()&os.ModeSymlink == 0 && fi.Mode()&os.ModeSticky != 0 {
			candidate := filepath.Join(shared, uidStr)
			if err := ensureOwnedTrashDir(candidate, uid); err == nil {
				return candidate, nil
			}
		}
	}

	perUser := filepath.Join(topdir, ".Trash-"+uidStr)
	if err := ensureOwnedTrashDir(perUser, uid); err != nil {
		return "", err
	}
	return perUser, nil
}

// ensureOwnedTrashDir creates dir (0700) if missing and verifies it is a
// non-symlink directory owned by uid.
func ensureOwnedTrashDir(dir string, uid int) error {
	if err := os.Mkdir(dir, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}
	fi, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if !fi.IsDir() || fi.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("trash directory %q is not a regular directory", dir)
	}
	if st, ok := fi.Sys().(*syscall.Stat_t); ok && int(st.Uid) != uid {
		return fmt.Errorf("trash directory %q is not owned by uid %d", dir, uid)
	}
	return nil
}
