package appcast

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ironpark/ggui/cmd/ggui/internal/release"
)

// BuildOptions controls how BuildFromAssets builds and signs appcast items.
type BuildOptions struct {
	Version               string
	ShortVersion          string
	Title                 string
	PubDate               time.Time
	MinimumSystemVersion  string // applied to all items unless overridden by MinMacOSVersion
	MinMacOSVersion       string // applied only to macOS items
	Channel               string
	PhasedRolloutInterval int64
	CriticalUpdate        bool
	ReleaseNotes          string
	ReleaseNotesLink      string
	PrivateKey            string // base64 Ed25519 private key (seed or full)
	AllowUnsigned         bool
	DownloadURL           func(release.Asset) string
	BaseURL               string // used when DownloadURL is nil
	AppcastFile           string // skipped if encountered in assets; default "appcast.xml"
}

// BuildFromAssets selects eligible updatable assets, signs them with Ed25519
// (unless AllowUnsigned is set and PrivateKey is empty), and builds appcast
// items ready for Merge and Marshal.
//
// Eligible artifacts:
//   - macOS: .zip and .dmg (.pkg is skipped)
//   - Windows: -setup.exe (with installerArguments="--silent") and .zip
//   - Linux: .tar.gz (.deb and .rpm are skipped)
//
// SHA256SUMS and the appcast XML file itself are always skipped.
func BuildFromAssets(assets []release.Asset, opts BuildOptions) ([]Item, error) {
	if strings.TrimSpace(opts.Version) == "" {
		return nil, errors.New("appcast: version is required")
	}
	privKey := strings.TrimSpace(opts.PrivateKey)
	if privKey == "" && !opts.AllowUnsigned {
		return nil, errors.New("appcast: Ed25519 private key is required")
	}
	if privKey != "" {
		if _, err := ParsePrivateKey(privKey); err != nil {
			return nil, err
		}
	}
	if opts.DownloadURL == nil && strings.TrimSpace(opts.BaseURL) == "" {
		return nil, errors.New("appcast: download URL or base URL is required")
	}

	shortVer := opts.ShortVersion
	if shortVer == "" {
		shortVer = opts.Version
	}
	title := opts.Title
	if title == "" {
		title = "Version " + opts.Version
	}
	pubDate := opts.PubDate
	if pubDate.IsZero() {
		pubDate = time.Now().UTC()
	}
	skipFile := opts.AppcastFile
	if skipFile == "" {
		skipFile = DefaultFileName
	}
	baseURL := strings.TrimRight(opts.BaseURL, "/")
	channel := normalizeChannel(opts.Channel)

	var items []Item
	for _, a := range assets {
		if shouldSkipAsset(a.Name, skipFile) {
			continue
		}
		osName, arch := a.Target, a.Arch
		if osName == "" || arch == "" {
			inferredOS, inferredArch := InferPlatform(a.Name)
			if osName == "" {
				osName = inferredOS
			}
			if arch == "" {
				arch = inferredArch
			}
		}
		osName = normalizeOS(osName)
		arch = normalizeArch(arch)
		if arch == "universal" && osName != "macos" {
			arch = ""
		}

		eligible, installerArgs := assetEligibility(osName, a.Name)
		if !eligible {
			continue
		}

		var (
			sig  string
			size int64
			sum  string
			err  error
		)
		if privKey != "" {
			sig, size, sum, err = SignFile(privKey, a.Path)
			if err != nil {
				return nil, fmt.Errorf("signing %s: %w", a.Name, err)
			}
		} else {
			cp := a
			if cp.SHA256 == "" || cp.Size == 0 {
				if err := cp.Hash(); err != nil {
					return nil, fmt.Errorf("hashing %s: %w", a.Name, err)
				}
			}
			size, sum = cp.Size, cp.SHA256
		}

		dlURL := ""
		if opts.DownloadURL != nil {
			dlURL = opts.DownloadURL(a)
		} else {
			dlURL = baseURL + "/" + url.PathEscape(a.Name)
		}

		minOS := opts.MinimumSystemVersion
		if osName == "macos" && opts.MinMacOSVersion != "" {
			minOS = opts.MinMacOSVersion
		}

		items = append(items, Item{
			Title:                 title,
			Version:               opts.Version,
			ShortVersion:          shortVer,
			PubDate:               pubDate.UTC(),
			MinimumSystemVersion:  minOS,
			Channel:               channel,
			PhasedRolloutInterval: opts.PhasedRolloutInterval,
			CriticalUpdate:        opts.CriticalUpdate,
			ReleaseNotes:          opts.ReleaseNotes,
			ReleaseNotesLink:      opts.ReleaseNotesLink,
			Enclosure: Enclosure{
				URL:                dlURL,
				Length:             size,
				Type:               DefaultEnclosureType,
				EdSignature:        sig,
				SHA256:             sum,
				OS:                 osName,
				Arch:               arch,
				InstallerArguments: installerArgs,
			},
		})
	}
	return items, nil
}

func shouldSkipAsset(name, appcastFile string) bool {
	base := filepath.Base(name)
	lower := strings.ToLower(base)
	return base == release.SumsName ||
		strings.EqualFold(base, appcastFile) ||
		strings.HasSuffix(lower, ".xml")
}

func assetEligibility(osName, name string) (ok bool, installerArgs string) {
	lower := strings.ToLower(filepath.Base(name))
	switch osName {
	case "macos":
		return strings.HasSuffix(lower, ".zip") || strings.HasSuffix(lower, ".dmg"), ""
	case "windows":
		if strings.HasSuffix(lower, "-setup.exe") || strings.HasSuffix(lower, "_setup.exe") || lower == "setup.exe" {
			return true, "--silent"
		}
		return strings.HasSuffix(lower, ".zip"), ""
	case "linux":
		return strings.HasSuffix(lower, ".tar.gz") || strings.HasSuffix(lower, ".tgz"), ""
	default:
		return false, ""
	}
}

// InferPlatform infers the target OS ("macos", "windows", "linux") and
// architecture ("universal", "amd64", "arm64", "386", "riscv64") from a
// release filename.
func InferPlatform(name string) (osName, arch string) {
	lower := strings.ToLower(filepath.Base(name))
	stem := lower
	var authOS, fallbackOS string
	switch {
	case strings.HasSuffix(lower, "-setup.exe"):
		stem = strings.TrimSuffix(lower, "-setup.exe")
		authOS = "windows"
	case strings.HasSuffix(lower, "_setup.exe"):
		stem = strings.TrimSuffix(lower, "_setup.exe")
		authOS = "windows"
	case lower == "setup.exe":
		stem = ""
		authOS = "windows"
	case strings.HasSuffix(lower, ".exe"):
		stem = strings.TrimSuffix(lower, ".exe")
		authOS = "windows"
	case strings.HasSuffix(lower, ".dmg"):
		stem = strings.TrimSuffix(lower, ".dmg")
		authOS = "macos"
	case strings.HasSuffix(lower, ".pkg"):
		stem = strings.TrimSuffix(lower, ".pkg")
		authOS = "macos"
	case strings.HasSuffix(lower, ".deb"), strings.HasSuffix(lower, ".rpm"):
		stem = strings.TrimSuffix(lower, filepath.Ext(lower))
		authOS = "linux"
	case strings.HasSuffix(lower, ".tar.gz"):
		stem = strings.TrimSuffix(lower, ".tar.gz")
		fallbackOS = "linux"
	case strings.HasSuffix(lower, ".tgz"):
		stem = strings.TrimSuffix(lower, ".tgz")
		fallbackOS = "linux"
	case strings.HasSuffix(lower, ".zip"):
		stem = strings.TrimSuffix(lower, ".zip")
	}

	osName = authOS
	tokens := strings.FieldsFunc(stem, func(r rune) bool {
		return r == '-' || r == '_' || r == '.'
	})
	// Scan right to left so app names containing OS-like words do not shadow
	// the platform suffix (e.g. macos-helper-1.0.0-windows-amd64.zip).
	for i := len(tokens) - 1; i >= 0; i-- {
		tok := tokens[i]
		if arch == "" {
			if tok == "64" && i > 0 && tokens[i-1] == "x86" {
				arch = "amd64"
				i--
				continue
			}
			if a := normalizeArch(tok); a != "" {
				if a != "universal" || authOS == "" || authOS == "macos" {
					arch = a
					continue
				}
			}
		}
		if tok == "win64" || tok == "win32" {
			if osName == "" {
				osName = "windows"
			}
			if osName == "windows" && arch == "" {
				if tok == "win64" {
					arch = "amd64"
				} else {
					arch = "386"
				}
			}
		} else if osName == "" {
			if o := normalizeOS(tok); o != "" {
				osName = o
			}
		}
		if osName != "" && arch != "" {
			break
		}
	}
	if osName == "" {
		osName = fallbackOS
	}
	if arch == "universal" && osName != "macos" {
		arch = ""
	}
	return osName, arch
}

func normalizeOS(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "macos", "darwin", "osx":
		return "macos"
	case "windows", "win":
		return "windows"
	case "linux":
		return "linux"
	default:
		return ""
	}
}

func normalizeArch(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "universal", "universal2", "fat":
		return "universal"
	case "amd64", "x86_64", "x86-64", "x64":
		return "amd64"
	case "arm64", "aarch64":
		return "arm64"
	case "386", "i386", "i686", "x86", "ia32":
		return "386"
	case "riscv64":
		return "riscv64"
	default:
		return ""
	}
}

// ScanDir reads regular files from dir into release.Asset entries with OS and
// architecture inferred from their filenames.
func ScanDir(dir string) ([]release.Asset, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var assets []release.Asset
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			continue
		}
		osName, arch := InferPlatform(e.Name())
		assets = append(assets, release.Asset{
			Name:   e.Name(),
			Path:   filepath.Join(dir, e.Name()),
			Target: osName,
			Arch:   arch,
		})
	}
	return assets, nil
}
