package webview

import (
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
)

const maxProxyAuthRetries = 3

func linuxSchemes(names []string) map[string]http.Handler {
	m := make(map[string]http.Handler, len(names))
	for _, n := range names {
		m[n] = nil
	}
	return m
}

func (c IPCCreateView) block(rawURL string) (bool, string) {
	return shouldBlockNavigation(c.AllowFileURLs && !c.Restricted, c.BlockDirectLoopback || c.Restricted, c.ProxyURL != "", rawURL)
}

func shouldBlockNavigation(allowFileURLs, blockDirectLoopback bool, proxied bool, rawURL string) (bool, string) {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Scheme == "" {
		return true, "invalid URL"
	}
	scheme := strings.ToLower(u.Scheme)
	switch scheme {
	case "file":
		if !allowFileURLs {
			return true, "file URLs disabled"
		}
		return false, ""
	case "http", "https", "ws", "wss":
		if blockDirectLoopback && IsDirectLoopbackURL(rawURL, proxied) {
			return true, "direct loopback blocked"
		}
		return false, ""
	case "about", "data", "blob":
		return false, ""
	default:
		return false, ""
	}
}

func parseProxyEndpoint(raw string) (string, string, int, error) {
	scheme, host, port, err := ParseProxyURL(raw)
	if err != nil {
		return "", "", 0, err
	}
	if scheme == "https" {
		return "", "", 0, ErrInvalidProxyURL
	}
	return raw, host, int(port), nil
}

func shouldRespondToProxyAuth(proxyURL, proxyUser string, isForProxy bool, challengeHost string, challengePort int, prevFailures int) bool {
	if !isForProxy || proxyURL == "" || proxyUser == "" || prevFailures >= maxProxyAuthRetries {
		return false
	}
	_, wantHost, wantPort, err := parseProxyEndpoint(proxyURL)
	if err != nil {
		return false
	}
	if challengePort != wantPort {
		return false
	}
	return strings.EqualFold(strings.Trim(challengeHost, "[]"), strings.Trim(wantHost, "[]"))
}

// sanitizeStoreDir derives deterministic, path-traversal-safe data and cache
// directories for a persistent StoreID under dataRoot.
func sanitizeStoreDirs(dataRoot, storeID string) (dataDir, cacheDir string) {
	safe := StoreDirName(storeID)
	base := filepath.Join(dataRoot, safe)
	return filepath.Join(base, "data"), filepath.Join(base, "cache")
}

// negotiatePreferredDMABufFormat selects a preferred 32-bit RGBA/BGRA DRM
// fourcc and its explicit (non-INVALID) modifiers from VulkanDRMInfo.
func negotiatePreferredDMABufFormat(info VulkanDRMInfo) (uint32, []uint64, bool) {
	if !info.Available || len(info.Formats) == 0 {
		return 0, nil, false
	}
	explicitMods := func(fourcc uint32) []uint64 {
		var out []uint64
		for _, m := range info.Modifiers[fourcc] {
			if m != DRMFormatModInvalid {
				out = append(out, m)
			}
		}
		return out
	}
	preference := []uint32{
		DRMFormatARGB8888,
		DRMFormatXRGB8888,
		DRMFormatABGR8888,
		DRMFormatXBGR8888,
	}
	supported := make(map[uint32]struct{}, len(info.Formats))
	for _, f := range info.Formats {
		supported[f] = struct{}{}
	}
	for _, want := range preference {
		if _, ok := supported[want]; ok {
			if mods := explicitMods(want); len(mods) > 0 {
				return want, mods, true
			}
		}
	}
	for _, f := range info.Formats {
		if !isSupportedDMABufFourCC(f) {
			continue
		}
		if mods := explicitMods(f); len(mods) > 0 {
			return f, mods, true
		}
	}
	return 0, nil, false
}
