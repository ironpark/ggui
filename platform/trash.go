package platform

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// MoveToTrash moves the file, directory, or symbolic link at path to the
// operating system's trash or recycle bin.
//
// An empty path, a path containing a NUL byte, or a filesystem root is
// rejected. Symbolic links (including dangling links) are moved as links
// rather than followed, except inside Linux sandboxes (Flatpak/Snap) where
// org.freedesktop.portal.Trash cannot trash a symlink without following it;
// there MoveToTrash refuses with ErrUnsupported and leaves the link untouched.
// If path does not exist, the returned error wraps os.ErrNotExist.
//
// MoveToTrash never silently falls back to permanent deletion: if the item
// cannot be moved to the trash (for example, when recycling is unavailable
// or across filesystems without a volume trash), it returns an error and
// leaves the item untouched.
//
// On unsupported platforms (such as browsers), MoveToTrash returns an error
// wrapping ErrUnsupported.
func MoveToTrash(path string) error {
	if path == "" {
		return errors.New("platform: trash path is empty")
	}
	if strings.IndexByte(path, 0) >= 0 {
		return errors.New("platform: trash path contains NUL byte")
	}
	return moveToTrash(path)
}

// resolveTrashPath resolves path to a cleaned absolute path, rejects
// filesystem roots, and stats the entry without following symlinks.
func resolveTrashPath(path string) (string, os.FileInfo, error) {
	if path == "" {
		return "", nil, errors.New("platform: trash path is empty")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", nil, fmt.Errorf("platform: resolve trash path: %w", err)
	}
	if isRootPath(abs) {
		return "", nil, fmt.Errorf("platform: cannot move filesystem root %q to trash", abs)
	}
	info, err := os.Lstat(abs)
	if err != nil {
		return "", nil, err
	}
	return abs, info, nil
}

// isRootPath reports whether abs (an absolute cleaned path) is a filesystem
// or volume root such as "/" or "C:\".
func isRootPath(abs string) bool {
	if abs == "" {
		return true
	}
	return filepath.Dir(abs) == abs
}

// FreeDesktop.org Trash Specification 1.0 helpers.
// Kept in the portable file so formatting, encoding, collision retries,
// mountinfo parsing, and directory operations are unit-tested on every OS.

const (
	trashInfoExt     = ".trashinfo"
	trashNameMax     = 255
	trashMaxAttempts = 10000
)

// trashPercentEncode encodes a path for a FreeDesktop .trashinfo Path= entry.
// Forward slashes and RFC 3986 unreserved characters stay literal; every other
// byte is percent-encoded as uppercase %XX.
func trashPercentEncode(p string) string {
	const hexDigits = "0123456789ABCDEF"
	var b strings.Builder
	b.Grow(len(p))
	for i := 0; i < len(p); i++ {
		c := p[i]
		if c == '/' ||
			(c >= 'A' && c <= 'Z') ||
			(c >= 'a' && c <= 'z') ||
			(c >= '0' && c <= '9') ||
			c == '-' || c == '.' || c == '_' || c == '~' {
			b.WriteByte(c)
		} else {
			b.WriteByte('%')
			b.WriteByte(hexDigits[c>>4])
			b.WriteByte(hexDigits[c&0x0f])
		}
	}
	return b.String()
}

// formatTrashInfo builds the contents of a FreeDesktop .trashinfo file.
func formatTrashInfo(pathValue string, deletionTime time.Time) []byte {
	var b strings.Builder
	b.WriteString("[Trash Info]\nPath=")
	b.WriteString(trashPercentEncode(pathValue))
	b.WriteString("\nDeletionDate=")
	b.WriteString(deletionTime.Format("2006-01-02T15:04:05"))
	b.WriteByte('\n')
	return []byte(b.String())
}

// trashCandidateName returns the attempt-th candidate entry name (1-based)
// for base, adding ".2", ".3", ... on retries while keeping
// len(name)+len(".trashinfo") <= NAME_MAX (255).
func trashCandidateName(base string, attempt int) string {
	suffix := ""
	if attempt > 1 {
		suffix = "." + strconv.Itoa(attempt)
	}
	maxBase := trashNameMax - len(trashInfoExt) - len(suffix)
	trimmed := truncateUTF8Bytes(base, maxBase)
	if trimmed == "" || trimmed == "." || trimmed == ".." {
		trimmed = "item"
	}
	return trimmed + suffix
}

// truncateUTF8Bytes truncates s to at most maxBytes bytes without splitting a
// valid UTF-8 rune when possible.
func truncateUTF8Bytes(s string, maxBytes int) string {
	if maxBytes <= 0 {
		return ""
	}
	if len(s) <= maxBytes {
		return s
	}
	n := maxBytes
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	if n == 0 {
		return s[:maxBytes]
	}
	return s[:n]
}

// freeDesktopHomeDataDir returns $XDG_DATA_HOME when it is an absolute Unix
// path, or filepath.Join(home, ".local", "share") otherwise.
func freeDesktopHomeDataDir(getenv func(string) string, home string) string {
	if v := getenv("XDG_DATA_HOME"); strings.HasPrefix(v, "/") {
		return path.Clean(v)
	}
	return filepath.Join(home, ".local", "share")
}

// moveToTrashInDir moves abs into a FreeDesktop trash directory trashDir,
// recording pathValue in the .trashinfo metadata. It reserves a unique
// .trashinfo file with O_CREATE|O_EXCL before renaming and rolls back its own
// .trashinfo on any failure. It never falls back to copy+delete.
func moveToTrashInDir(abs, trashDir, pathValue string, now time.Time) error {
	infoDir := filepath.Join(trashDir, "info")
	filesDir := filepath.Join(trashDir, "files")
	if err := os.MkdirAll(trashDir, 0o700); err != nil {
		return fmt.Errorf("platform: create trash dir: %w", err)
	}
	if err := os.MkdirAll(infoDir, 0o700); err != nil {
		return fmt.Errorf("platform: create trash info dir: %w", err)
	}
	if err := os.MkdirAll(filesDir, 0o700); err != nil {
		return fmt.Errorf("platform: create trash files dir: %w", err)
	}

	base := filepath.Base(abs)
	payload := formatTrashInfo(pathValue, now)

	for attempt := 1; attempt <= trashMaxAttempts; attempt++ {
		name := trashCandidateName(base, attempt)
		infoPath := filepath.Join(infoDir, name+trashInfoExt)

		f, err := os.OpenFile(infoPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			if errors.Is(err, os.ErrExist) {
				continue
			}
			return fmt.Errorf("platform: create trashinfo: %w", err)
		}

		destPath := filepath.Join(filesDir, name)
		_, lerr := os.Lstat(destPath)
		if lerr == nil {
			// An orphaned entry already occupies files/<name>; release our
			// reservation and try the next collision suffix.
			_ = f.Close()
			_ = os.Remove(infoPath)
			continue
		}
		if !errors.Is(lerr, os.ErrNotExist) {
			_ = f.Close()
			_ = os.Remove(infoPath)
			return fmt.Errorf("platform: stat trash destination: %w", lerr)
		}

		_, werr := f.Write(payload)
		cerr := f.Close()
		if werr != nil {
			_ = os.Remove(infoPath)
			return fmt.Errorf("platform: write trashinfo: %w", werr)
		}
		if cerr != nil {
			_ = os.Remove(infoPath)
			return fmt.Errorf("platform: close trashinfo: %w", cerr)
		}

		if err := os.Rename(abs, destPath); err != nil {
			_ = os.Remove(infoPath)
			return fmt.Errorf("platform: move to trash: %w", err)
		}
		return nil
	}
	return errors.New("platform: move to trash: too many name collisions")
}

// mountPointFromMountInfo parses Linux /proc/self/mountinfo content and returns
// the longest mount point that is an ancestor of abs (or "" if none matches).
func mountPointFromMountInfo(content, abs string) string {
	best := ""
	for line := range strings.SplitSeq(content, "\n") {
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 5 {
			continue
		}
		mp := unescapeMountInfoPath(fields[4])
		if mp == "" || !strings.HasPrefix(mp, "/") {
			continue
		}
		mp = path.Clean(mp)
		if !isPathAncestor(mp, abs) {
			continue
		}
		if len(mp) > len(best) {
			best = mp
		}
	}
	return best
}

// isPathAncestor reports whether ancestor is equal to or a parent directory of
// target for cleaned POSIX paths.
func isPathAncestor(ancestor, target string) bool {
	if ancestor == "/" {
		return strings.HasPrefix(target, "/")
	}
	if target == ancestor {
		return true
	}
	return strings.HasPrefix(target, ancestor+"/")
}

// unescapeMountInfoPath decodes octal escapes (\040, \011, \012, \134, etc.)
// used in /proc/self/mountinfo mount point fields.
func unescapeMountInfoPath(s string) string {
	if !strings.ContainsRune(s, '\\') {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+3 < len(s) &&
			isOctalDigit(s[i+1]) && isOctalDigit(s[i+2]) && isOctalDigit(s[i+3]) {
			v := (s[i+1]-'0')<<6 | (s[i+2]-'0')<<3 | (s[i+3] - '0')
			b.WriteByte(v)
			i += 3
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func isOctalDigit(c byte) bool {
	return c >= '0' && c <= '7'
}
