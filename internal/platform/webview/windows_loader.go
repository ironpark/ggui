package webview

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
)

// PE COFF machine identifiers and flags from winnt.h used to verify
// WebView2Loader.dll matches the running process architecture before calling
// LoadLibraryExW.
const (
	peMachineI386       uint16 = 0x014c
	peMachineAMD64      uint16 = 0x8664
	peMachineARM64      uint16 = 0xAA64
	peCharacteristicDLL uint16 = 0x2000
)

const (
	peDOSHeaderSize  = 64
	peCOFFHeaderSize = 20
	peSignatureSize  = 4
)

// WebView2LoaderEnvOverride names the optional environment variable pointing
// directly to a local WebView2Loader.dll for development or testing.
const WebView2LoaderEnvOverride = "GGUI_WEBVIEW2_LOADER"

// Known official Microsoft.Web.WebView2 NuGet SDK WebView2Loader.dll SHA-256
// digests (v1.0.2903.40) recorded for reference and optional strict pinning.
const (
	OfficialWebView2Loader10290340AMD64SHA256 = "462b36fd1be6ca9f7563466a89e57c41ef4a4def3e0a84fa885d203aea4a3aaf"
	OfficialWebView2Loader10290340ARM64SHA256 = "cb561ae4537e39bba5dd8af1f648f189d9562b1003fd110a9e889ace527fb4e8"
)

var (
	ErrLoaderNotFound     = errors.New("webview: WebView2Loader.dll not found beside the program; ggui build and ggui dev put it there, or set " + WebView2LoaderEnvOverride + " to its path")
	ErrLoaderUnsafePath   = errors.New("webview: WebView2Loader.dll path must be a clean local absolute path")
	ErrLoaderInvalidPE    = errors.New("webview: invalid WebView2Loader.dll PE header")
	ErrLoaderArchMismatch = errors.New("webview: WebView2Loader.dll architecture mismatch")
	ErrLoaderDigestFailed = errors.New("webview: WebView2Loader.dll SHA-256 verification failed")
	ErrLoaderUntrusted    = errors.New("webview: WebView2Loader.dll Authenticode verification failed")
)

var (
	loaderCfgMu        sync.RWMutex
	loaderSearchDirs   []string
	loaderPinnedSHA256 = map[string][]string{}
	loaderConfigGen    atomic.Uint64
)

// shouldVerifyAuthenticode reports whether Windows Authenticode + Microsoft
// signer verification must run for a candidate WebView2Loader.dll.
// GGUI_WEBVIEW2_LOADER selects a candidate path ONLY and NEVER bypasses trust
// verification; only an explicit matching SHA-256 pin satisfies trust without
// Authenticode.
func shouldVerifyAuthenticode(pinned []string) bool {
	return len(pinned) == 0
}

// isTrustedMicrosoftSigner reports whether the leaf Authenticode signer's
// subject display name or organization identifies Microsoft Corporation.
func isTrustedMicrosoftSigner(subject string) bool {
	s := strings.TrimSpace(subject)
	return strings.EqualFold(s, "Microsoft Corporation")
}

// SetWebView2LoaderSearchDirs configures additional protected absolute
// directories (such as an extracted SDK cache directory) to search for
// WebView2Loader.dll after GGUI_WEBVIEW2_LOADER and beside the executable.
func SetWebView2LoaderSearchDirs(dirs []string) {
	clean := make([]string, 0, len(dirs))
	for _, d := range dirs {
		if d == "" {
			continue
		}
		if err := validateAbsoluteLocalPath(d); err != nil {
			continue
		}
		clean = append(clean, filepath.Clean(d))
	}
	loaderCfgMu.Lock()
	loaderSearchDirs = clean
	loaderCfgMu.Unlock()
	loaderConfigGen.Add(1)
}

// PinWebView2LoaderSHA256 configures the accepted lowercase SHA-256 hex digests
// for WebView2Loader.dll on the specified GOARCH ("amd64" or "arm64"). When one
// or more digests are pinned for the active architecture, the loader refuses to
// load any DLL whose SHA-256 does not match a pinned digest. Passing an empty
// slice clears the pin for arch.
func PinWebView2LoaderSHA256(arch string, hexDigests ...string) error {
	norm := make([]string, 0, len(hexDigests))
	for _, h := range hexDigests {
		h = strings.ToLower(strings.TrimSpace(h))
		if len(h) != 64 {
			return fmt.Errorf("%w: digest for %s must be 64 hex chars", ErrLoaderDigestFailed, arch)
		}
		if _, err := hex.DecodeString(h); err != nil {
			return fmt.Errorf("%w: invalid hex digest for %s: %v", ErrLoaderDigestFailed, arch, err)
		}
		norm = append(norm, h)
	}
	loaderCfgMu.Lock()
	if len(norm) == 0 {
		delete(loaderPinnedSHA256, arch)
	} else {
		loaderPinnedSHA256[arch] = norm
	}
	loaderCfgMu.Unlock()
	loaderConfigGen.Add(1)
	return nil
}

func pinnedDigestsForArch(arch string) []string {
	loaderCfgMu.RLock()
	defer loaderCfgMu.RUnlock()
	src := loaderPinnedSHA256[arch]
	if len(src) == 0 {
		return nil
	}
	out := make([]string, len(src))
	copy(out, src)
	return out
}

func configuredLoaderSearchDirs() []string {
	loaderCfgMu.RLock()
	defer loaderCfgMu.RUnlock()
	if len(loaderSearchDirs) == 0 {
		return nil
	}
	out := make([]string, len(loaderSearchDirs))
	copy(out, loaderSearchDirs)
	return out
}

// expectedPEMachine maps a Go GOARCH to its Windows PE COFF Machine header.
func expectedPEMachine(goarch string) (uint16, bool) {
	switch goarch {
	case "amd64":
		return peMachineAMD64, true
	case "arm64":
		return peMachineARM64, true
	case "386":
		return peMachineI386, true
	default:
		return 0, false
	}
}

// validateAbsoluteLocalPath rejects relative paths, NUL bytes, UNC/network
// shares (\\server\share or //server/share), and raw path traversal segments so
// LoadLibraryExW can never perform insecure relative or remote DLL resolution.
func validateAbsoluteLocalPath(p string) error {
	if p == "" || strings.ContainsRune(p, 0) {
		return ErrLoaderUnsafePath
	}
	// Reject UNC / extended network prefixes before cleaning.
	if strings.HasPrefix(p, `\\`) || strings.HasPrefix(p, `//`) {
		return ErrLoaderUnsafePath
	}
	// Reject Windows drive-relative paths like "C:foo.dll".
	if len(p) >= 2 && isASCIIAlpha(p[0]) && p[1] == ':' {
		if len(p) < 3 || (p[2] != '\\' && p[2] != '/') {
			return ErrLoaderUnsafePath
		}
	} else if !filepath.IsAbs(p) {
		return ErrLoaderUnsafePath
	}
	// Reject explicit ".." path segments.
	for _, seg := range strings.FieldsFunc(p, func(r rune) bool { return r == '/' || r == '\\' }) {
		if seg == ".." {
			return ErrLoaderUnsafePath
		}
	}
	return nil
}

func isASCIIAlpha(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

// parsePEMachine parses a PE/COFF header from data and returns its Machine
// field and Characteristics flags. It validates bounds strictly against
// truncated or crafted inputs.
func parsePEMachine(data []byte) (machine uint16, characteristics uint16, err error) {
	if len(data) < peDOSHeaderSize {
		return 0, 0, fmt.Errorf("%w: truncated DOS header", ErrLoaderInvalidPE)
	}
	if data[0] != 'M' || data[1] != 'Z' {
		return 0, 0, fmt.Errorf("%w: missing MZ signature", ErrLoaderInvalidPE)
	}
	peOffset := uint64(binary.LittleEndian.Uint32(data[0x3c:0x40]))
	if peOffset < peDOSHeaderSize || peOffset > uint64(len(data)) {
		return 0, 0, fmt.Errorf("%w: invalid e_lfanew offset", ErrLoaderInvalidPE)
	}
	minEnd := peOffset + peSignatureSize + peCOFFHeaderSize
	if minEnd < peOffset || minEnd > uint64(len(data)) {
		return 0, 0, fmt.Errorf("%w: truncated PE header", ErrLoaderInvalidPE)
	}
	off := int(peOffset)
	if data[off] != 'P' || data[off+1] != 'E' || data[off+2] != 0 || data[off+3] != 0 {
		return 0, 0, fmt.Errorf("%w: missing PE signature", ErrLoaderInvalidPE)
	}
	coff := data[off+peSignatureSize : off+peSignatureSize+peCOFFHeaderSize]
	machine = binary.LittleEndian.Uint16(coff[0:2])
	characteristics = binary.LittleEndian.Uint16(coff[18:20])
	return machine, characteristics, nil
}

// validateLoaderPE checks that data is a valid PE DLL targeting goarch.
func validateLoaderPE(data []byte, goarch string) error {
	wantMachine, ok := expectedPEMachine(goarch)
	if !ok {
		return fmt.Errorf("%w: unsupported architecture %q", ErrLoaderArchMismatch, goarch)
	}
	machine, chars, err := parsePEMachine(data)
	if err != nil {
		return err
	}
	if chars&peCharacteristicDLL == 0 {
		return fmt.Errorf("%w: IMAGE_FILE_DLL flag not set", ErrLoaderInvalidPE)
	}
	if machine != wantMachine {
		return fmt.Errorf("%w: got 0x%04x, want 0x%04x (%s)", ErrLoaderArchMismatch, machine, wantMachine, goarch)
	}
	return nil
}

// verifyLoaderDigest checks whether the SHA-256 hex digest of data matches at
// least one digest in pinned using constant-time comparison. If pinned is empty
// no digest pin check is performed and the computed hex digest is returned.
func verifyLoaderDigest(data []byte, pinned []string) (string, error) {
	sum := sha256.Sum256(data)
	gotHex := hex.EncodeToString(sum[:])
	if len(pinned) == 0 {
		return gotHex, nil
	}
	gotBytes := sum[:]
	for _, wantHex := range pinned {
		wantBytes, err := hex.DecodeString(strings.ToLower(strings.TrimSpace(wantHex)))
		if err != nil || len(wantBytes) != sha256.Size {
			continue
		}
		if subtle.ConstantTimeCompare(gotBytes, wantBytes) == 1 {
			return gotHex, nil
		}
	}
	return gotHex, fmt.Errorf("%w: got %s", ErrLoaderDigestFailed, gotHex)
}

// verifyWebView2LoaderFile validates path, ensures it is a regular local file,
// checks its PE DLL header against goarch, and verifies its SHA-256 against
// pinned digests when non-empty. It returns the verified SHA-256 hex digest.
func verifyWebView2LoaderFile(path, goarch string, pinned []string) (string, error) {
	if err := validateAbsoluteLocalPath(path); err != nil {
		return "", err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%w: %s is not a regular file", ErrLoaderUnsafePath, path)
	}
	// Cap read size at 16 MiB — official WebView2Loader.dll is ~160 KiB.
	const maxLoaderBytes = 16 << 20
	if info.Size() <= 0 || info.Size() > maxLoaderBytes {
		return "", fmt.Errorf("%w: unexpected file size %d", ErrLoaderInvalidPE, info.Size())
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxLoaderBytes+1))
	if err != nil {
		return "", err
	}
	if len(data) > maxLoaderBytes {
		return "", fmt.Errorf("%w: file exceeds size limit", ErrLoaderInvalidPE)
	}
	if err := validateLoaderPE(data, goarch); err != nil {
		return "", err
	}
	return verifyLoaderDigest(data, pinned)
}

// webView2LoaderCandidates returns ordered absolute candidate paths for
// WebView2Loader.dll given an optional explicit override path, executable path,
// and configured protected search directories.
func webView2LoaderCandidates(envOverride, exePath string, searchDirs []string, goarch string) []string {
	var out []string
	seen := make(map[string]struct{}, 8)
	add := func(p string) {
		if p == "" {
			return
		}
		if err := validateAbsoluteLocalPath(p); err != nil {
			return
		}
		c := filepath.Clean(p)
		if _, dup := seen[c]; dup {
			return
		}
		seen[c] = struct{}{}
		out = append(out, c)
	}

	if envOverride != "" {
		// Explicit override can point either directly to the DLL or to a dir containing it.
		if strings.EqualFold(filepath.Ext(envOverride), ".dll") {
			add(envOverride)
		} else {
			add(filepath.Join(envOverride, "WebView2Loader.dll"))
		}
	}

	if exePath != "" {
		exeDir := filepath.Dir(exePath)
		add(filepath.Join(exeDir, "WebView2Loader.dll"))
		if goarch != "" {
			add(filepath.Join(exeDir, "webview2", goarch, "WebView2Loader.dll"))
			add(filepath.Join(exeDir, goarch, "WebView2Loader.dll"))
		}
	}

	for _, dir := range searchDirs {
		if dir == "" {
			continue
		}
		add(filepath.Join(dir, "WebView2Loader.dll"))
		if goarch != "" {
			add(filepath.Join(dir, goarch, "WebView2Loader.dll"))
		}
	}
	return out
}

// resolveWebView2LoaderPath finds the first candidate WebView2Loader.dll that
// exists and passes PE architecture + SHA-256 pin verification.
func resolveWebView2LoaderPath(envOverride, exePath string, searchDirs []string, goarch string, pinned []string) (string, string, error) {
	if goarch == "" {
		goarch = runtime.GOARCH
	}
	candidates := webView2LoaderCandidates(envOverride, exePath, searchDirs, goarch)
	var lastErr error
	for _, c := range candidates {
		digest, err := verifyWebView2LoaderFile(c, goarch, pinned)
		if err == nil {
			return c, digest, nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			lastErr = err
		}
	}
	if lastErr != nil {
		return "", "", lastErr
	}
	return "", "", ErrLoaderNotFound
}
