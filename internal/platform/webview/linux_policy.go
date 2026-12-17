package webview

import (
	"fmt"
	"net/netip"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
)

const maxProxyAuthRetries = 3

// disableWebRTCUserScript is injected at document start across all frames
// (including about:blank and srcdoc iframes) when Config.DisableWebRTC is true,
// supplementing WebKitSettings enable-webrtc=false.
const disableWebRTCUserScript = `(function(){
  'use strict';
  const block = function() {
    throw new DOMException('WebRTC is disabled in this profile', 'SecurityError');
  };
  for (const name of ['RTCPeerConnection', 'webkitRTCPeerConnection', 'mozRTCPeerConnection', 'RTCDataChannel']) {
    try {
      Object.defineProperty(window, name, {
        value: block,
        writable: false,
        configurable: false
      });
    } catch (_) {}
  }
})();`

// isDirectLoopbackHost reports whether host refers to a literal loopback or
// unspecified address (localhost, localhost., 127.0.0.0/8, 0.0.0.0, ::1, ::,
// IPv4-mapped IPv6 loopback, or shorthand/decimal/octal/hex IPv4 literals).
//
// Synthetic node authorities such as "n-<node>.localhost" intentionally return
// false so they route through the authenticated per-node proxy.
func isDirectLoopbackHost(host string) bool {
	h := strings.TrimSpace(host)
	if h == "" {
		return false
	}
	// Strip IPv6 brackets if present.
	if strings.HasPrefix(h, "[") && strings.HasSuffix(h, "]") {
		h = h[1 : len(h)-1]
	}
	// Strip IPv6 zone ID (e.g. fe80::1%eth0 or ::1%lo0).
	if i := strings.IndexByte(h, '%'); i >= 0 {
		h = h[:i]
	}

	lower := strings.ToLower(h)
	// Literal localhost and trailing-dot localhost. are direct loopback;
	// subdomains like n-nodea.localhost are NOT literal localhost.
	trimmedDot := strings.TrimRight(lower, ".")
	if trimmedDot == "localhost" {
		return true
	}

	// Standard IPv4 / IPv6 parsing (handles ::1, 0:0:0:0:0:0:0:1, ::, ::ffff:127.0.0.1).
	if addr, err := netip.ParseAddr(lower); err == nil {
		return isLoopbackOrUnspecifiedIP(addr)
	}

	// Non-canonical / BSD inet_aton IPv4 forms: decimal integer (2130706433),
	// hex (0x7f000001), octal (0177.0.0.1), shorthand (127.1, 0, 127.0.1).
	if ip4, ok := parseLegacyIPv4(trimmedDot); ok {
		return isLoopbackOrUnspecifiedIP(ip4)
	}
	return false
}

func isLoopbackOrUnspecifiedIP(addr netip.Addr) bool {
	addr = addr.Unmap()
	if addr.IsLoopback() || addr.IsUnspecified() {
		return true
	}
	if addr.Is4() {
		b := addr.As4()
		return b[0] == 127 || (b[0] == 0 && b[1] == 0 && b[2] == 0 && b[3] == 0)
	}
	return false
}

// parseLegacyIPv4 parses POSIX/BSD inet_aton IPv4 literals (1 to 4 dot-separated
// decimal, 0x-hex, or 0-octal parts).
func parseLegacyIPv4(s string) (netip.Addr, bool) {
	if s == "" {
		return netip.Addr{}, false
	}
	parts := strings.Split(s, ".")
	if len(parts) < 1 || len(parts) > 4 {
		return netip.Addr{}, false
	}
	vals := make([]uint64, len(parts))
	for i, p := range parts {
		if p == "" {
			return netip.Addr{}, false
		}
		v, ok := parseLegacyIPv4Part(p)
		if !ok {
			return netip.Addr{}, false
		}
		vals[i] = v
	}
	var ip uint32
	switch len(vals) {
	case 1:
		if vals[0] > 0xffffffff {
			return netip.Addr{}, false
		}
		ip = uint32(vals[0])
	case 2:
		if vals[0] > 0xff || vals[1] > 0xffffff {
			return netip.Addr{}, false
		}
		ip = uint32(vals[0]<<24 | vals[1])
	case 3:
		if vals[0] > 0xff || vals[1] > 0xff || vals[2] > 0xffff {
			return netip.Addr{}, false
		}
		ip = uint32(vals[0]<<24 | vals[1]<<16 | vals[2])
	case 4:
		if vals[0] > 0xff || vals[1] > 0xff || vals[2] > 0xff || vals[3] > 0xff {
			return netip.Addr{}, false
		}
		ip = uint32(vals[0]<<24 | vals[1]<<16 | vals[2]<<8 | vals[3])
	}
	return netip.AddrFrom4([4]byte{byte(ip >> 24), byte(ip >> 16), byte(ip >> 8), byte(ip)}), true
}

func parseLegacyIPv4Part(p string) (uint64, bool) {
	base := 10
	digits := p
	if strings.HasPrefix(p, "0x") || strings.HasPrefix(p, "0X") {
		base = 16
		digits = p[2:]
	} else if len(p) > 1 && p[0] == '0' {
		base = 8
		digits = p[1:]
	}
	if digits == "" {
		return 0, false
	}
	for i := range len(digits) {
		c := digits[i]
		switch base {
		case 8:
			if c < '0' || c > '7' {
				return 0, false
			}
		case 10:
			if c < '0' || c > '9' {
				return 0, false
			}
		case 16:
			if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
				return 0, false
			}
		}
	}
	v, err := strconv.ParseUint(digits, base, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

// shouldBlockNavigation evaluates engine-level navigation restrictions for WPE.
// Returns (true, reason) when the navigation must be cancelled.
func shouldBlockNavigation(allowFileURLs, blockDirectLoopback bool, customSchemes []string, rawURL string) (bool, string) {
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
		if blockDirectLoopback && isDirectLoopbackHost(u.Hostname()) {
			return true, "direct loopback blocked"
		}
		return false, ""
	case "about", "data", "blob":
		return false, ""
	default:
		for _, cs := range customSchemes {
			if strings.EqualFold(cs, scheme) {
				return false, ""
			}
		}
		return false, ""
	}
}

// isExternalScheme reports whether rawURL uses a non-web, non-custom scheme
// (e.g. mailto:, vscode:, cursor:) for NavigationRequest.IsExternalScheme.
func isExternalScheme(rawURL string, customSchemes []string) bool {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Scheme == "" {
		return false
	}
	scheme := strings.ToLower(u.Scheme)
	switch scheme {
	case "http", "https", "ws", "wss", "about", "data", "blob", "file":
		return false
	}
	for _, cs := range customSchemes {
		if strings.EqualFold(cs, scheme) {
			return false
		}
	}
	return true
}

// parseProxyEndpoint validates a configured proxy URL and returns its canonical
// proxy URI (without embedded credentials), host, and numeric port.
func parseProxyEndpoint(rawProxyURL string) (cleanURI, host string, port int, err error) {
	if strings.TrimSpace(rawProxyURL) == "" {
		return "", "", 0, nil
	}
	u, err := url.Parse(strings.TrimSpace(rawProxyURL))
	if err != nil {
		return "", "", 0, fmt.Errorf("webview/linux: invalid proxy URL: %w", err)
	}
	scheme := strings.ToLower(u.Scheme)
	switch scheme {
	case "http", "https", "socks", "socks4", "socks4a", "socks5":
	default:
		return "", "", 0, fmt.Errorf("webview/linux: unsupported proxy scheme %q", u.Scheme)
	}
	host = u.Hostname()
	if host == "" {
		return "", "", 0, fmt.Errorf("webview/linux: proxy URL missing host")
	}
	if p := u.Port(); p != "" {
		port, err = strconv.Atoi(p)
		if err != nil || port <= 0 || port > 65535 {
			return "", "", 0, fmt.Errorf("webview/linux: invalid proxy port %q", p)
		}
	} else {
		switch scheme {
		case "https":
			port = 443
		case "http":
			port = 80
		default:
			port = 1080
		}
	}
	clean := &url.URL{
		Scheme: scheme,
		Host:   u.Host,
	}
	return clean.String(), host, port, nil
}

// shouldRespondToProxyAuth enforces strict proxy-only authentication:
//   - NEVER respond to origin HTTP 401 challenges (isForProxy must be true).
//   - NEVER respond unless ProxyURL and ProxyUser are configured.
//   - Challenge host and port must match the configured proxy endpoint.
//   - Stop retrying after maxProxyAuthRetries failures to prevent loops.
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
	safe := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			return r
		}
		return '_'
	}, storeID)
	if safe == "" {
		safe = "default"
	}
	base := filepath.Join(dataRoot, safe)
	return filepath.Join(base, "data"), filepath.Join(base, "cache")
}

// negotiatePreferredDMABufFormat selects a preferred 32-bit RGBA/BGRA DRM
// fourcc and its modifiers from VulkanDRMInfo.
func negotiatePreferredDMABufFormat(info VulkanDRMInfo) (uint32, []uint64, bool) {
	if !info.Available || len(info.Formats) == 0 {
		return 0, nil, false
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
			mods := info.Modifiers[want]
			return want, mods, true
		}
	}
	first := info.Formats[0]
	return first, info.Modifiers[first], true
}
