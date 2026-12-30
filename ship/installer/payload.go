// Package installer implements a self-contained, ggui-based installer and
// uninstaller written in Go and packaged by `ggui build --installer` and
// `ggui release`.
//
// Create a main package (by convention ./cmd/installer or ./installer) and call
// installer.Main(&installer.App{...}). During `ggui build` and `ggui release`,
// ggui queries the package's build-time specification via GGUI_INSTALLER_DESCRIBE
// (Windows UAC scope, macOS .pkg options, license, shortcuts) and, on Windows,
// cross-compiles your package into Name-Setup.exe with the built application
// embedded automatically via -overlay. Running the same package with
// `ggui dev ./cmd/installer` opens an interactive preview in a safe sandbox so
// you can design and test custom wizard steps with hot reload.
package installer

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/png"
	"io"
	"io/fs"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

const (
	// ScopeUser installs into %LOCALAPPDATA%\Programs\<Name> without UAC.
	ScopeUser = "user"
	// ScopeMachine installs into %ProgramFiles%\<Name> for all users (UAC).
	ScopeMachine = "machine"

	metaEntryName  = "meta.json"
	iconEntryName  = "icon.png"
	filesPrefix    = "files/"
	manifestName   = "install-manifest.json"
	uninstallerExe = "Uninstall.exe"

	maxPayloadEntries    = 10000
	maxPayloadMetaBytes  = 1 << 20
	maxPayloadIconBytes  = 16 << 20
	maxPayloadFileBytes  = 512 << 20
	maxPayloadTotalBytes = 2 << 30
)

// Metadata describes the application bundled inside an installer payload.
type Metadata struct {
	Name              string `json:"name"`
	ID                string `json:"id"`
	Version           string `json:"version"`
	Executable        string `json:"executable"`
	Description       string `json:"description,omitempty"`
	Publisher         string `json:"publisher,omitempty"`
	Copyright         string `json:"copyright,omitempty"`
	Homepage          string `json:"homepage,omitempty"`
	Scope             string `json:"scope,omitempty"`
	InstallDir        string `json:"install_dir,omitempty"`
	License           string `json:"license,omitempty"`
	StartMenuShortcut bool   `json:"start_menu_shortcut"`
	DesktopShortcut   bool   `json:"desktop_shortcut"`
	LaunchAfter       bool   `json:"launch_after"`
}

// NormalizedScope returns ScopeMachine if Scope is "machine", else ScopeUser.
func (m Metadata) NormalizedScope() string {
	if strings.EqualFold(strings.TrimSpace(m.Scope), ScopeMachine) {
		return ScopeMachine
	}
	return ScopeUser
}

// PayloadFile is one application file stored inside the embedded archive.
type PayloadFile struct {
	// RelPath is the forward-slash path relative to the install directory.
	RelPath string
	Data    []byte
}

// Payload is the decoded installer archive.
type Payload struct {
	Meta       Metadata
	Icon       image.Image
	IconPNG    []byte
	Files      []PayloadFile
	TotalBytes int64
}

// ParsePayload decodes the ZIP archive produced by ggui build.
func ParsePayload(zipBytes []byte) (*Payload, error) {
	if len(zipBytes) == 0 {
		return nil, errors.New("installer: empty payload")
	}
	zr, err := zip.NewReader(bytes.NewReader(zipBytes), int64(len(zipBytes)))
	if err != nil {
		return nil, fmt.Errorf("installer: reading payload archive: %w", err)
	}
	if len(zr.File) > maxPayloadEntries {
		return nil, fmt.Errorf("installer: payload has too many entries (%d > %d)", len(zr.File), maxPayloadEntries)
	}
	p := &Payload{}
	var hasMeta bool
	seen := make(map[string]struct{})
	for _, f := range zr.File {
		mode := f.Mode()
		if mode&fs.ModeSymlink != 0 {
			return nil, fmt.Errorf("installer: symlink entry %q is not allowed in payload", f.Name)
		}
		if f.FileInfo().IsDir() {
			continue
		}
		if !mode.IsRegular() && mode.Type() != 0 {
			return nil, fmt.Errorf("installer: non-regular entry %q is not allowed in payload", f.Name)
		}
		name, err := normalizeRawZipPath(f.Name)
		if err != nil {
			return nil, err
		}
		switch {
		case name == metaEntryName:
			data, err := readZipFileLimited(f, maxPayloadMetaBytes)
			if err != nil {
				return nil, fmt.Errorf("installer: reading %s: %w", metaEntryName, err)
			}
			if err := json.Unmarshal(data, &p.Meta); err != nil {
				return nil, fmt.Errorf("installer: decoding %s: %w", metaEntryName, err)
			}
			hasMeta = true
		case name == iconEntryName:
			data, err := readZipFileLimited(f, maxPayloadIconBytes)
			if err != nil {
				return nil, fmt.Errorf("installer: reading %s: %w", iconEntryName, err)
			}
			img, _, err := image.Decode(bytes.NewReader(data))
			if err != nil {
				return nil, fmt.Errorf("installer: decoding %s: %w", iconEntryName, err)
			}
			p.Icon = img
			p.IconPNG = data
		case strings.HasPrefix(name, filesPrefix):
			rel := strings.TrimPrefix(name, filesPrefix)
			if !validRelPath(rel) {
				return nil, fmt.Errorf("installer: unsafe payload path %q", f.Name)
			}
			if _, dup := seen[rel]; dup {
				return nil, fmt.Errorf("installer: duplicate payload path %q", rel)
			}
			remaining := maxPayloadTotalBytes - p.TotalBytes
			if remaining < 0 {
				return nil, fmt.Errorf("installer: payload exceeds maximum uncompressed size (%d bytes)", maxPayloadTotalBytes)
			}
			limit := min(int64(maxPayloadFileBytes), remaining)
			data, err := readZipFileLimited(f, limit)
			if err != nil {
				return nil, fmt.Errorf("installer: reading %s: %w", rel, err)
			}
			seen[rel] = struct{}{}
			p.Files = append(p.Files, PayloadFile{RelPath: rel, Data: data})
			p.TotalBytes += int64(len(data))
		}
	}
	if !hasMeta {
		return nil, fmt.Errorf("installer: payload missing %s", metaEntryName)
	}
	if err := validateMetadata(p.Meta); err != nil {
		return nil, err
	}
	if len(p.Files) == 0 {
		return nil, errors.New("installer: payload contains no application files")
	}
	p.Meta.Scope = p.Meta.NormalizedScope()
	slices.SortFunc(p.Files, func(a, b PayloadFile) int {
		return strings.Compare(a.RelPath, b.RelPath)
	})
	return p, nil
}

// PackPayload creates an installer ZIP archive from meta, optional PNG icon
// bytes, and a map of relative slash-separated file paths to file contents.
func PackPayload(meta Metadata, iconPNG []byte, files map[string][]byte) ([]byte, error) {
	if err := validateMetadata(meta); err != nil {
		return nil, err
	}
	meta.Scope = meta.NormalizedScope()
	metaBytes, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	writeEntry := func(name string, data []byte) error {
		w, err := zw.Create(name)
		if err != nil {
			return err
		}
		_, err = w.Write(data)
		return err
	}
	if err := writeEntry(metaEntryName, metaBytes); err != nil {
		return nil, err
	}
	if len(iconPNG) > 0 {
		if err := writeEntry(iconEntryName, iconPNG); err != nil {
			return nil, err
		}
	}
	keys := make([]string, 0, len(files))
	for k := range files {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	seen := make(map[string]struct{}, len(keys))
	for _, k := range keys {
		clean, err := normalizeRawZipPath(k)
		if err != nil || !validRelPath(clean) {
			return nil, fmt.Errorf("installer: invalid payload file path %q", k)
		}
		if _, dup := seen[clean]; dup {
			return nil, fmt.Errorf("installer: duplicate payload file path %q (normalized %q)", k, clean)
		}
		seen[clean] = struct{}{}
		if err := writeEntry(filesPrefix+clean, files[k]); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func readZipFileLimited(f *zip.File, maxBytes int64) ([]byte, error) {
	if f.UncompressedSize64 > uint64(maxBytes) {
		return nil, fmt.Errorf("entry %q exceeds size limit (%d > %d bytes)", f.Name, f.UncompressedSize64, maxBytes)
	}
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	data, err := io.ReadAll(io.LimitReader(rc, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("entry %q exceeds size limit (%d bytes)", f.Name, maxBytes)
	}
	return data, nil
}

// normalizeRawZipPath rejects traversal segments (".."), absolute paths,
// drive prefixes, and NUL bytes BEFORE calling path.Clean so paths such as
// "files/sub/../../meta.json" cannot masquerade as legitimate entries.
func normalizeRawZipPath(raw string) (string, error) {
	if raw == "" || strings.ContainsRune(raw, 0) {
		return "", fmt.Errorf("installer: unsafe payload path %q", raw)
	}
	slash := strings.ReplaceAll(raw, "\\", "/")
	if strings.HasPrefix(slash, "/") {
		return "", fmt.Errorf("installer: unsafe payload path %q", raw)
	}
	if len(slash) >= 2 && isASCIIAlpha(slash[0]) && slash[1] == ':' {
		return "", fmt.Errorf("installer: unsafe payload path %q", raw)
	}
	for seg := range strings.SplitSeq(slash, "/") {
		if seg == ".." {
			return "", fmt.Errorf("installer: unsafe payload path %q", raw)
		}
	}
	clean := path.Clean(slash)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") || strings.HasPrefix(clean, "/") {
		return "", fmt.Errorf("installer: unsafe payload path %q", raw)
	}
	return clean, nil
}

func validateMetadata(m Metadata) error {
	if strings.TrimSpace(m.Name) == "" {
		return errors.New("installer: metadata missing application name")
	}
	if !validMetaName(m.Name) {
		return fmt.Errorf("installer: unsafe application name %q", m.Name)
	}
	if strings.TrimSpace(m.ID) == "" {
		return errors.New("installer: metadata missing application ID")
	}
	if !validMetaID(m.ID) {
		return fmt.Errorf("installer: unsafe application ID %q", m.ID)
	}
	if strings.TrimSpace(m.Executable) == "" {
		return errors.New("installer: metadata missing executable name")
	}
	if !validExecutablePath(m.Executable) {
		return fmt.Errorf("installer: unsafe executable path %q", m.Executable)
	}
	return nil
}

func validMetaName(name string) bool {
	s := strings.TrimSpace(name)
	if s == "" || s == "." || s == ".." || strings.Contains(s, "..") {
		return false
	}
	if strings.HasSuffix(name, ".") || strings.HasSuffix(name, " ") {
		return false
	}
	for _, r := range name {
		if r < 0x20 || r == 0x7f || strings.ContainsRune(`/\:*?"<>|`, r) {
			return false
		}
	}
	base := strings.ToUpper(s)
	if dot := strings.IndexByte(base, '.'); dot >= 0 {
		base = base[:dot]
	}
	switch base {
	case "CON", "PRN", "AUX", "NUL":
		return false
	}
	if len(base) == 4 && (base[:3] == "COM" || base[:3] == "LPT") && base[3] >= '1' && base[3] <= '9' {
		return false
	}
	return true
}

func validMetaID(id string) bool {
	s := strings.TrimSpace(id)
	if s == "" || s == "." || s == ".." || strings.Contains(s, "..") {
		return false
	}
	for _, r := range id {
		if r < 0x20 || r == 0x7f || r == '/' || r == '\\' {
			return false
		}
	}
	return true
}

func validExecutablePath(exe string) bool {
	if strings.ContainsRune(exe, 0) || strings.Contains(exe, `\`) {
		return false
	}
	return validRelPath(path.Clean(exe)) && validRelPath(exe)
}

func validRelPath(rel string) bool {
	if rel == "" || rel == "." || rel == ".." {
		return false
	}
	if strings.ContainsRune(rel, 0) || strings.Contains(rel, `\`) {
		return false
	}
	if strings.HasPrefix(rel, "/") || strings.HasPrefix(rel, "../") || strings.Contains(rel, "/../") || strings.HasSuffix(rel, "/..") {
		return false
	}
	// Reject Windows drive-letter prefixes (e.g. C:/evil or C:evil) on all OSes.
	if len(rel) >= 2 && isASCIIAlpha(rel[0]) && rel[1] == ':' {
		return false
	}
	return filepath.IsLocal(filepath.FromSlash(rel))
}
