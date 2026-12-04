package platform

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

// Dirs holds the platform-standard per-user directories for an application.
// It is a pure value struct: AppDirs computes paths without creating any
// directories on disk.
type Dirs struct {
	// Config holds user configuration and preferences.
	Config string
	// Data holds persistent application data.
	Data string
	// Cache holds non-essential, recreatable cached data.
	Cache string
	// Logs holds application log files.
	Logs string
}

// AppDirs returns the platform-standard directories for the application named
// id without creating them on disk.
//
// id is typically ggui.AppID() (a reverse-DNS identifier such as
// "com.example.editor"). Control characters and path/filename separators are
// sanitized using the same rules as SetOpenAtLogin, leading and trailing dots
// and spaces are trimmed, and empty values, multi-component paths, and Windows
// reserved device names (CON, PRN, AUX, NUL, COM1..COM9, LPT1..LPT9, with or
// without dot extensions) are rejected.
//
// Platform locations:
//   - macOS: ~/Library/Application Support/<id> (Config, Data),
//     ~/Library/Caches/<id> (Cache), ~/Library/Logs/<id> (Logs).
//   - Windows: %APPDATA%\<id> (Config), %LOCALAPPDATA%\<id> (Data),
//     %LOCALAPPDATA%\<id>\Cache (Cache), %LOCALAPPDATA%\<id>\Logs (Logs).
//   - Linux/BSD: XDG Base Directory Specification ($XDG_CONFIG_HOME/<id>,
//     $XDG_DATA_HOME/<id>, $XDG_CACHE_HOME/<id>, $XDG_STATE_HOME/<id>/logs),
//     ignoring relative XDG environment values per specification.
//   - Unsupported platforms (such as browsers): returns an error wrapping
//     ErrUnsupported.
func AppDirs(id string) (Dirs, error) {
	safeID, err := sanitizeAppDirID(id)
	if err != nil {
		return Dirs{}, err
	}
	return appDirs(safeID)
}

// sanitizeAppDirID normalizes id into a single safe directory component across
// macOS, Windows, and Unix filesystems.
func sanitizeAppDirID(id string) (string, error) {
	name := strings.Map(func(r rune) rune {
		switch {
		case r < ' ', r == 0x7f, strings.ContainsRune(`/\:*?"<>|`, r):
			return '_'
		}
		return r
	}, id)
	name = strings.Trim(name, ". ")
	if name == "" {
		return "", errors.New("platform: app id is empty")
	}
	if name == "." || name == ".." || filepath.Base(name) != name || strings.ContainsAny(name, `/\`) {
		return "", fmt.Errorf("platform: app id %q is not a single path component", id)
	}
	if isWindowsReservedName(name) {
		return "", fmt.Errorf("platform: app id %q is a reserved device name", id)
	}
	return name, nil
}

// isWindowsReservedName reports whether name (or its prefix before the first
// dot, ignoring trailing spaces) is a Windows DOS reserved device name.
func isWindowsReservedName(name string) bool {
	base, _, _ := strings.Cut(name, ".")
	base = strings.TrimRight(base, " ")
	switch strings.ToUpper(base) {
	case "CON", "PRN", "AUX", "NUL",
		"COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9",
		"LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9":
		return true
	}
	return false
}

func darwinAppDirs(home, id string) Dirs {
	appSupport := filepath.Join(home, "Library", "Application Support", id)
	return Dirs{
		Config: appSupport,
		Data:   appSupport,
		Cache:  filepath.Join(home, "Library", "Caches", id),
		Logs:   filepath.Join(home, "Library", "Logs", id),
	}
}

func windowsAppDirs(roaming, local, id string) Dirs {
	localApp := filepath.Join(local, id)
	return Dirs{
		Config: filepath.Join(roaming, id),
		Data:   localApp,
		Cache:  filepath.Join(localApp, "Cache"),
		Logs:   filepath.Join(localApp, "Logs"),
	}
}

// xdgAppDirs computes XDG Base Directory paths for id. Relative XDG_* values
// are ignored per the XDG Base Directory Specification and fall back to the
// defaults under home.
func xdgAppDirs(getenv func(string) string, home, id string) Dirs {
	xdgDir := func(envKey string, fallbackParts ...string) string {
		if v := getenv(envKey); strings.HasPrefix(v, "/") {
			return filepath.Clean(v)
		}
		parts := make([]string, 0, len(fallbackParts)+1)
		parts = append(parts, home)
		parts = append(parts, fallbackParts...)
		return filepath.Join(parts...)
	}

	return Dirs{
		Config: filepath.Join(xdgDir("XDG_CONFIG_HOME", ".config"), id),
		Data:   filepath.Join(xdgDir("XDG_DATA_HOME", ".local", "share"), id),
		Cache:  filepath.Join(xdgDir("XDG_CACHE_HOME", ".cache"), id),
		Logs:   filepath.Join(xdgDir("XDG_STATE_HOME", ".local", "state"), id, "logs"),
	}
}
