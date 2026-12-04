// Package openurl implements OS-level deep-link URL and file-association
// delivery for ggui.
//
// On macOS, Apple Events (GURL/GURL and aevt/odoc) are intercepted via
// NSAppleEventManager after AppKit installs its default core-suite handlers
// during NSApplicationWillFinishLaunchingNotification. On Windows, Linux, and
// BSDs, command-line arguments from cold launches and SingleInstance handovers
// are classified into custom-scheme URLs and local file paths.
package openurl

import (
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Apple Event four-character code constants used on macOS.
const (
	// KInternetEventClass is the Apple Event class 'GURL'.
	KInternetEventClass uint32 = 0x4755524C
	// KAEGetURL is the Apple Event ID 'GURL' (open custom URL).
	KAEGetURL uint32 = 0x4755524C
	// KCoreEventClass is the Apple Event class 'aevt'.
	KCoreEventClass uint32 = 0x61657674
	// KAEOpenDocuments is the Apple Event ID 'odoc' (open files).
	KAEOpenDocuments uint32 = 0x6F646F63
	// KeyDirectObject is the Apple Event direct parameter keyword '----'.
	KeyDirectObject uint32 = 0x2D2D2D2D
	// TypeFileURL is the Apple Event descriptor type 'furl' (UTF-8 file:// URL).
	TypeFileURL uint32 = 0x6675726C
)

// FourCC encodes four ASCII bytes into a big-endian Apple Event FourCharCode.
func FourCC(a, b, c, d byte) uint32 {
	return uint32(a)<<24 | uint32(b)<<16 | uint32(c)<<8 | uint32(d)
}

// UsesOSArgs reports whether this operating system delivers cold-launch deep
// links and associated files via os.Args[1:].
//
// macOS delivers them via Apple Events instead (and Finder passes -psn_...
// flags in os.Args), and js/wasm has no desktop OS argv delivery.
func UsesOSArgs() bool {
	switch runtime.GOOS {
	case "windows", "linux", "freebsd", "openbsd", "netbsd", "dragonfly":
		return true
	default:
		return false
	}
}

// DefaultStat reports whether path exists on the filesystem using os.Lstat.
func DefaultStat(path string) bool {
	if path == "" {
		return false
	}
	_, err := os.Lstat(path)
	return err == nil
}

// ClassifyArgs classifies command-line arguments into custom-scheme URLs and
// resolved local file paths.
//
// Rules:
//   - Arguments starting with "-" before a "--" sentinel are skipped as flags;
//     flags that take a separate value argument should be parsed by the app or
//     placed before "--". Everything after "--" is treated as an operand.
//   - file:// URIs (such as Linux .desktop %U arguments) with a local authority
//     (empty host or "localhost") are percent-decoded and emitted in files,
//     stripping a leading "/" before a Windows drive letter ("/C:/..."). Remote
//     file://otherhost/... URIs are emitted in urls.
//   - Valid RFC 3986 URL schemes matching ^[a-zA-Z][a-zA-Z0-9+.-]{1,}: (minimum
//     two characters, so single-letter Windows drive prefixes like C:\foo or
//     D:bar are never treated as URL schemes) are emitted in urls, excluding
//     file: which is handled above.
//   - All other operands are resolved against baseDir (preserving absolute
//     POSIX paths, Windows drive paths, and Windows UNC paths \\server\share\...)
//     and emitted in files only when stat returns true.
func ClassifyArgs(args []string, baseDir string, stat func(string) bool) (urls []string, files []string) {
	afterDashDash := false
	for _, arg := range args {
		if arg == "" {
			continue
		}
		if !afterDashDash {
			if arg == "--" {
				afterDashDash = true
				continue
			}
			if strings.HasPrefix(arg, "-") {
				continue
			}
		}

		// Handle file: URIs first (Linux .desktop %U, etc.).
		if hasFilePrefix(arg) {
			p, local, remote := parseFileURI(arg)
			if local {
				files = append(files, p)
				continue
			}
			if remote {
				urls = append(urls, arg)
				continue
			}
			// Malformed or opaque file: URI is rejected rather than classified
			// as a custom URL scheme.
			continue
		}

		// Detect valid RFC 3986 URL schemes (minimum 2 scheme characters).
		if scheme, ok := parseURLScheme(arg); ok {
			if !strings.EqualFold(scheme, "file") {
				urls = append(urls, arg)
			}
			continue
		}

		// Otherwise resolve as a filesystem path against baseDir and verify
		// existence via stat.
		resolved := resolvePath(arg, baseDir)
		if stat != nil && stat(resolved) {
			files = append(files, resolved)
		}
	}
	return urls, files
}

func hasFilePrefix(s string) bool {
	return len(s) >= 5 && strings.EqualFold(s[:5], "file:")
}

// parseFileURI parses a file: URI. Local authorities (empty host or
// "localhost") return local=true and the decoded filesystem path. Non-local
// authorities return remote=true.
func parseFileURI(raw string) (path string, local bool, remote bool) {
	u, err := url.Parse(raw)
	if err != nil || !strings.EqualFold(u.Scheme, "file") {
		return "", false, false
	}
	if u.Opaque != "" {
		return "", false, false
	}
	if u.Host != "" && !strings.EqualFold(u.Host, "localhost") {
		return "", false, true
	}
	p := u.Path
	if p == "" || strings.IndexByte(p, 0) >= 0 {
		return "", false, false
	}
	// Strip leading "/" from Windows file URIs like file:///C:/Users/me/a.txt.
	if len(p) >= 3 && p[0] == '/' && isASCIILetter(p[1]) && p[2] == ':' {
		p = p[1:]
	}
	return filepath.FromSlash(p), true, false
}

// parseURLScheme checks whether s begins with a valid RFC 3986 URL scheme of
// length >= 2 followed by ':': ^[a-zA-Z][a-zA-Z0-9+.-]{1,}:
func parseURLScheme(s string) (string, bool) {
	colon := strings.IndexByte(s, ':')
	if colon < 2 {
		return "", false
	}
	if !isASCIILetter(s[0]) {
		return "", false
	}
	for i := 1; i < colon; i++ {
		if !isSchemeChar(s[i]) {
			return "", false
		}
	}
	return s[:colon], true
}

func isASCIILetter(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func isSchemeChar(b byte) bool {
	return isASCIILetter(b) || (b >= '0' && b <= '9') || b == '+' || b == '-' || b == '.'
}

// resolvePath resolves arg against baseDir while preserving Windows UNC paths,
// Windows drive paths, and POSIX absolute paths cleanly across platforms.
func resolvePath(arg, baseDir string) string {
	// Windows UNC path: \\server\share\...
	if strings.HasPrefix(arg, `\\`) {
		return cleanUNC(arg)
	}
	// Windows drive-root-relative path: \foo\bar resolved against baseDir's
	// volume (e.g. C: or \\server\share) when applicable.
	if strings.HasPrefix(arg, `\`) {
		if vol := volumeName(baseDir); vol != "" {
			if strings.HasPrefix(vol, `\\`) {
				return cleanUNC(vol + arg)
			}
			return cleanWindowsDrive(vol + arg)
		}
	}
	// Windows drive-prefixed path: C:\..., C:/..., or D:relative.
	if len(arg) >= 2 && isASCIILetter(arg[0]) && arg[1] == ':' {
		if runtime.GOOS == "windows" {
			return filepath.Clean(arg)
		}
		return arg
	}
	// Absolute POSIX path or OS-native absolute path.
	if strings.HasPrefix(arg, "/") || filepath.IsAbs(arg) {
		return filepath.Clean(arg)
	}
	if baseDir != "" {
		return filepath.Clean(filepath.Join(baseDir, arg))
	}
	return filepath.Clean(arg)
}

func volumeName(p string) string {
	if vol := filepath.VolumeName(p); vol != "" {
		return vol
	}
	if len(p) >= 2 && isASCIILetter(p[0]) && p[1] == ':' {
		return p[:2]
	}
	if strings.HasPrefix(p, `\\`) {
		rest := p[2:]
		if sep1 := strings.IndexByte(rest, '\\'); sep1 > 0 {
			afterHost := rest[sep1+1:]
			if sep2 := strings.IndexByte(afterHost, '\\'); sep2 > 0 {
				return p[:2+sep1+1+sep2]
			}
			if len(afterHost) > 0 {
				return p
			}
		}
	}
	return ""
}

func cleanWindowsDrive(p string) string {
	if runtime.GOOS == "windows" {
		return filepath.Clean(p)
	}
	drive := p[:2]
	rest := strings.ReplaceAll(p[2:], `\`, "/")
	cleaned := strings.ReplaceAll(filepath.Clean(rest), "/", `\`)
	return drive + cleaned
}

// cleanUNC normalizes a Windows UNC path while preserving its leading "\\"
// prefix on all operating systems.
func cleanUNC(p string) string {
	if runtime.GOOS == "windows" {
		return filepath.Clean(p)
	}
	// Preserve leading \\ and clean forward-slash/backslash segments without
	// mangling the UNC prefix on POSIX hosts.
	rest := strings.TrimPrefix(p, `\\`)
	cleaned := strings.ReplaceAll(filepath.Clean(strings.ReplaceAll(rest, `\`, "/")), "/", `\`)
	return `\\` + cleaned
}
