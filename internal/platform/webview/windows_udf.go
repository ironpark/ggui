package webview

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const (
	ephemeralUDFPrefix       = "ggui-wv2-ephemeral-"
	legacyEphemeralUDFPrefix = "mako-wv2-ephemeral-"
)

// normalizeProxyServerFlag validates and canonicalizes a proxy URL into a safe
// "<scheme>://<host>:<port>" token suitable for Chromium's --proxy-server flag.
// It delegates strict syntax, userinfo, and delimiter checks (rejecting
// credentials, ',', '=', '@', '\', '%', whitespace, controls, paths, queries,
// and missing/zero ports) to the shared ParseProxyURL helper.
func normalizeProxyServerFlag(raw string) (string, error) {
	if raw == "" {
		return "", nil
	}
	scheme, host, port, err := ParseProxyURL(raw)
	if err != nil {
		return "", err
	}
	if scheme == "socks5h" {
		scheme = "socks5"
	}
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	return fmt.Sprintf("%s://%s:%d", scheme, host, port), nil
}

// buildWebView2BrowserArgs builds the AdditionalBrowserArguments string passed
// to ICoreWebView2EnvironmentOptions. Because Chromium applies these flags per
// User Data Folder (browser process), every distinct policy combination MUST
// also receive a distinct UDF via udfPolicyFingerprint.
func buildWebView2BrowserArgs(cfg Config) (string, error) {
	var args []string
	if cfg.ProxyURL != "" {
		proxyFlag, err := normalizeProxyServerFlag(cfg.ProxyURL)
		if err != nil {
			return "", err
		}
		args = append(args,
			"--proxy-server="+proxyFlag,
			"--proxy-bypass-list=<-loopback>",
		)
	}
	if cfg.DisableWebRTC || cfg.Restricted {
		args = append(args, "--force-webrtc-ip-handling-policy=disable_non_proxied_udp")
	}
	return strings.Join(args, " "), nil
}

// udfPolicyFingerprint produces a deterministic 32-hex-char isolation key over
// (StoreID, ProxyURL, Restricted, DisableWebRTC, BlockDirectLoopback,
// AllowFileURLs, CustomSchemes) using length-prefixed SHA-256 framing so
// distinct browser-process policies never share a WebView2 User Data Folder.
// Proxy credentials are intentionally excluded from the directory key.
func udfPolicyFingerprint(cfg Config) string {
	h := sha256.New()
	writeField := func(s string) {
		var lenBuf [4]byte
		binary.LittleEndian.PutUint32(lenBuf[:], uint32(len(s)))
		h.Write(lenBuf[:])
		h.Write([]byte(s))
	}
	writeBool := func(b bool) {
		if b {
			h.Write([]byte{1})
		} else {
			h.Write([]byte{0})
		}
	}

	proxyNorm := cfg.ProxyURL
	if norm, err := normalizeProxyServerFlag(cfg.ProxyURL); err == nil {
		proxyNorm = norm
	}

	writeField(cfg.StoreID)
	writeField(proxyNorm)
	writeBool(cfg.Restricted)
	writeBool(cfg.DisableWebRTC)
	writeBool(cfg.BlockDirectLoopback)
	writeBool(cfg.AllowFileURLs)

	if len(cfg.CustomSchemes) > 0 {
		schemes := make([]string, 0, len(cfg.CustomSchemes))
		for k := range cfg.CustomSchemes {
			schemes = append(schemes, strings.ToLower(strings.TrimRight(strings.TrimSpace(k), ": ")))
		}
		sort.Strings(schemes)
		var countBuf [4]byte
		binary.LittleEndian.PutUint32(countBuf[:], uint32(len(schemes)))
		h.Write(countBuf[:])
		for _, s := range schemes {
			writeField(s)
		}
	} else {
		h.Write([]byte{0, 0, 0, 0})
	}

	sum := h.Sum(nil)
	return hex.EncodeToString(sum[:16])
}

func defaultWebView2DataDir() (string, error) {
	if base, err := os.UserCacheDir(); err == nil && base != "" {
		return filepath.Join(base, "ggui", "webview2"), nil
	}
	return filepath.Join(os.TempDir(), "ggui-webview2"), nil
}

func ephemeralUDFRoot(cfg Config) string {
	if cfg.DataDir != "" {
		return filepath.Join(cfg.DataDir, "ephemeral")
	}
	return os.TempDir()
}

// resolveUserDataFolder allocates or resolves the isolated WebView2 User Data
// Folder for cfg. Persistent profiles use a deterministic directory keyed by
// (StoreDirName(StoreID), policyFingerprint); ephemeral profiles always create
// a brand-new temporary directory named ggui-wv2-ephemeral-<pid>-<rand>.
func resolveUserDataFolder(cfg Config) (dir string, err error) {
	if cfg.Ephemeral {
		return createEphemeralUDF(ephemeralUDFRoot(cfg), os.Getpid())
	}
	base := cfg.DataDir
	if base == "" {
		base, err = defaultWebView2DataDir()
		if err != nil {
			return "", err
		}
	}
	fp := udfPolicyFingerprint(cfg)
	storeDir := StoreDirName(cfg.StoreID)
	dir = filepath.Join(base, "profiles", storeDir+"-"+fp)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return dir, nil
}

// createEphemeralUDF creates a unique ggui-wv2-ephemeral-<pid>-<rand> directory
// inside root with 0700 permissions.
func createEphemeralUDF(root string, pid int) (string, error) {
	if err := os.MkdirAll(root, 0o700); err != nil {
		return "", err
	}
	if pid <= 0 {
		pid = os.Getpid()
	}
	var rnd [8]byte
	for range 8 {
		if _, err := rand.Read(rnd[:]); err != nil {
			return "", err
		}
		name := fmt.Sprintf("%s%d-%s", ephemeralUDFPrefix, pid, hex.EncodeToString(rnd[:]))
		dir := filepath.Join(root, name)
		if err := os.Mkdir(dir, 0o700); err == nil {
			return dir, nil
		} else if !errors.Is(err, os.ErrExist) {
			return "", err
		}
	}
	return "", errors.New("webview: failed to allocate unique ephemeral UDF")
}

// parseEphemeralUDFName parses "ggui-wv2-ephemeral-<pid>-<randHex>" (and the
// legacy "mako-wv2-ephemeral-<pid>-<randHex>" prefix so stale leftovers from
// older builds are still cleaned up). Only strictly matching names return
// ok == true so crash sweep never touches unrelated directories.
func parseEphemeralUDFName(name string) (pid int, ok bool) {
	var rest string
	switch {
	case strings.HasPrefix(name, ephemeralUDFPrefix):
		rest = name[len(ephemeralUDFPrefix):]
	case strings.HasPrefix(name, legacyEphemeralUDFPrefix):
		rest = name[len(legacyEphemeralUDFPrefix):]
	default:
		return 0, false
	}
	dash := strings.IndexByte(rest, '-')
	if dash <= 0 || dash >= len(rest)-1 {
		return 0, false
	}
	pidStr := rest[:dash]
	randPart := rest[dash+1:]
	if len(randPart) < 8 || strings.Contains(randPart, "-") {
		return 0, false
	}
	for i := 0; i < len(pidStr); i++ {
		if pidStr[i] < '0' || pidStr[i] > '9' {
			return 0, false
		}
	}
	for i := 0; i < len(randPart); i++ {
		c := randPart[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return 0, false
		}
	}
	p, err := strconv.Atoi(pidStr)
	if err != nil || p <= 0 {
		return 0, false
	}
	return p, true
}

// sweepStaleEphemeralUDFs removes leftover ggui-wv2-ephemeral-<pid>-<rand> (and
// legacy mako-wv2-ephemeral-<pid>-<rand>) directories inside root whose owning
// PID is no longer alive. Directories belonging to selfPID or any live process,
// as well as symlinks and Windows NTFS junctions (ent.Type() != os.ModeDir),
// are never touched.
func sweepStaleEphemeralUDFs(root string, selfPID int, alive func(pid int) bool) ([]string, error) {
	if root == "" {
		return nil, nil
	}
	if alive == nil {
		alive = osProcessAlive
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var removed []string
	for _, ent := range entries {
		// Require a plain directory (excludes symlinks, Windows NTFS junctions /
		// reparse points, and regular files).
		if ent.Type() != os.ModeDir {
			continue
		}
		pid, ok := parseEphemeralUDFName(ent.Name())
		if !ok {
			continue
		}
		if pid == selfPID || alive(pid) {
			continue
		}
		full := filepath.Join(root, ent.Name())
		if err := os.RemoveAll(full); err == nil {
			removed = append(removed, full)
		}
	}
	return removed, nil
}
