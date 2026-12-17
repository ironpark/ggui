package webview

import (
	"crypto/sha1"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
)

// webViewStoreNamespace is a fixed RFC 4122 namespace UUID used to derive
// deterministic UUIDv5 identifiers for WKWebsiteDataStore(forIdentifier:)
// from WebViewConfig.StoreID.
var webViewStoreNamespace = [16]byte{
	0x6b, 0xa7, 0xb8, 0x10, 0x9d, 0xad, 0x11, 0xd1,
	0x80, 0xb4, 0x00, 0xc0, 0x4f, 0xd4, 0x30, 0xc8,
}

// storeUUIDBytes returns a deterministic RFC 4122 UUIDv5 for storeID.
func storeUUIDBytes(storeID string) [16]byte {
	h := sha1.New()
	h.Write(webViewStoreNamespace[:])
	h.Write([]byte("ggui.webview.store:"))
	h.Write([]byte(storeID))
	sum := h.Sum(nil)
	var out [16]byte
	copy(out[:], sum[:16])
	out[6] = (out[6] & 0x0f) | 0x50 // version 5
	out[8] = (out[8] & 0x3f) | 0x80 // RFC 4122 variant
	return out
}

// parseProxyHostPort validates an HTTP CONNECT proxy URL and returns its host and port.
func parseProxyHostPort(raw string) (host, port string, err error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return "", "", fmt.Errorf("webview: invalid proxy URL: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", "", fmt.Errorf("webview: unsupported proxy scheme %q", u.Scheme)
	}
	host = u.Hostname()
	port = u.Port()
	if host == "" || port == "" {
		return "", "", errors.New("webview: proxy URL must include explicit host and port")
	}
	p, err := strconv.Atoi(port)
	if err != nil || p < 1 || p > 65535 {
		return "", "", fmt.Errorf("webview: invalid proxy port %q", port)
	}
	if strings.ContainsAny(host, "\x00\r\n ") {
		return "", "", errors.New("webview: invalid characters in proxy host")
	}
	return host, port, nil
}

// isDirectLoopbackURL reports whether rawURL targets a literal loopback or
// unspecified host (localhost, localhost., 127.0.0.0/8, 0.0.0.0, ::1, ::,
// IPv4-mapped IPv6 loopback, or non-canonical decimal/octal/hex IPv4 encodings
// such as 127.1, 0177.0.0.1, 0x7f000001, 2130706433).
//
// Synthetic subdomains such as "n-nodea.localhost" return false so they route
// through the authenticated proxy as designed.
func isDirectLoopbackURL(rawURL string) bool {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return false
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" && scheme != "ws" && scheme != "wss" {
		return false
	}
	host := strings.ToLower(strings.TrimSpace(u.Hostname()))
	if host == "" {
		return false
	}
	// Strip single or multiple trailing DNS root dots (e.g. "localhost.").
	trimmed := strings.TrimRight(host, ".")
	if trimmed == "localhost" {
		return true
	}
	if addr, err := netip.ParseAddr(host); err == nil {
		addr = addr.Unmap()
		if addr.IsLoopback() || addr.IsUnspecified() {
			return true
		}
		return false
	}
	// Check non-canonical BSD/WHATWG IPv4 numeric forms (127.1, 0177.0.0.1,
	// 0x7f000001, 2130706433, 0.0.0.0, etc.) that WebKit resolves to loopback.
	if ip4, ok := parseNonCanonicalIPv4(trimmed); ok {
		addr := netip.AddrFrom4(ip4)
		return addr.IsLoopback() || addr.IsUnspecified()
	}
	return false
}

// parseNonCanonicalIPv4 parses WHATWG/BSD inet_aton-style IPv4 hostnames
// (1 to 4 dot-separated decimal, octal 0..., or hex 0x... integers).
func parseNonCanonicalIPv4(host string) ([4]byte, bool) {
	var zero [4]byte
	if host == "" {
		return zero, false
	}
	parts := strings.Split(host, ".")
	if len(parts) < 1 || len(parts) > 4 {
		return zero, false
	}
	vals := make([]uint64, len(parts))
	for i, p := range parts {
		if p == "" {
			return zero, false
		}
		v, ok := parseInetAtonPart(p)
		if !ok {
			return zero, false
		}
		vals[i] = v
	}
	var ip uint32
	switch len(vals) {
	case 1:
		if vals[0] > 0xffffffff {
			return zero, false
		}
		ip = uint32(vals[0])
	case 2:
		if vals[0] > 0xff || vals[1] > 0xffffff {
			return zero, false
		}
		ip = uint32(vals[0]<<24 | vals[1])
	case 3:
		if vals[0] > 0xff || vals[1] > 0xff || vals[2] > 0xffff {
			return zero, false
		}
		ip = uint32(vals[0]<<24 | vals[1]<<16 | vals[2])
	case 4:
		if vals[0] > 0xff || vals[1] > 0xff || vals[2] > 0xff || vals[3] > 0xff {
			return zero, false
		}
		ip = uint32(vals[0]<<24 | vals[1]<<16 | vals[2]<<8 | vals[3])
	}
	return [4]byte{byte(ip >> 24), byte(ip >> 16), byte(ip >> 8), byte(ip)}, true
}

func parseInetAtonPart(s string) (uint64, bool) {
	if strings.HasPrefix(s, "0x") || strings.HasPrefix(s, "0X") {
		if len(s) == 2 {
			return 0, false
		}
		v, err := strconv.ParseUint(s[2:], 16, 64)
		return v, err == nil
	}
	if len(s) > 1 && s[0] == '0' {
		v, err := strconv.ParseUint(s[1:], 8, 64)
		return v, err == nil
	}
	v, err := strconv.ParseUint(s, 10, 64)
	return v, err == nil
}

// isExternalScheme reports whether rawURL uses a non-web external scheme
// (such as mailto:, tel:, vscode:) that is not a built-in browser scheme or a
// registered custom scheme.
func isExternalScheme(rawURL string, customSchemes map[string]http.Handler) bool {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Scheme == "" {
		return false
	}
	s := strings.ToLower(u.Scheme)
	switch s {
	case "http", "https", "ws", "wss", "about", "data", "blob", "javascript", "file":
		return false
	}
	if customSchemes != nil {
		if _, ok := customSchemes[s]; ok {
			return false
		}
	}
	return true
}

// isFileScheme reports whether rawURL uses the file:// scheme.
func isFileScheme(rawURL string) bool {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return false
	}
	return strings.EqualFold(u.Scheme, "file")
}

// hostFromURL extracts the hostname (without port or IPv6 brackets) for error reporting.
func hostFromURL(rawURL string) string {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return ""
	}
	if h := u.Hostname(); h != "" {
		return h
	}
	h, _, err := net.SplitHostPort(u.Host)
	if err == nil {
		return h
	}
	return u.Host
}

type contentRule struct {
	Trigger contentRuleTrigger `json:"trigger"`
	Action  contentRuleAction  `json:"action"`
}

type contentRuleTrigger struct {
	URLFilter string `json:"url-filter"`
}

type contentRuleAction struct {
	Type string `json:"type"`
}

// loopbackBlockRuleListJSON returns a WebKit WKContentRuleList JSON array that
// blocks all literal loopback subresources, fetches, iframes, EventSources,
// sendBeacons, and WebSockets while allowing synthetic "*.localhost" authorities
// (e.g. "http://n-nodea.localhost:3000").
//
// Per Gate 0A findings on macOS WebKit, WKContentRuleList regexes do NOT support
// '|' alternation or '{m,n}' quantifiers, so every scheme/host/terminator variant
// is expanded into simple character-class + '*'/'+'/'?' rules.
func loopbackBlockRuleListJSON() string {
	schemes := []string{"http://", "https://", "ws://", "wss://"}
	// Each hostPattern matches ONLY the authority (never a subdomain like n-a.localhost)
	// followed by an explicit port/path/end delimiter.
	hostPatterns := []string{
		// Literal localhost and trailing-dot variants (optional userinfo@).
		`localhost\.?`,
		// 127.0.0.0/8 dotted IPv4 and short BSD forms (127.1, 127.0.1, etc.).
		`127\.[0-9a-fxA-FX\.]+`,
		// 0.0.0.0 / 0.* unspecified addresses.
		`0\.[0-9a-fxA-FX\.]+`,
		`0`,
		// Octal/hex IPv4 encodings (0177.*, 0x7f*, 0x0*).
		`0+177\.[0-9a-fxA-FX\.]+`,
		`0[xX][0-9a-fA-F\.]+`,
		// Pure decimal integer IPv4 literals (e.g. 2130706433 = 127.0.0.1).
		`[0-9]+`,
		// IPv6 loopback and unspecified forms ([::1], [0:0:...:1], [::], [::ffff:127.*], [::ffff:7f*]).
		`\[[0:]+\]`,
		`\[[0:]+1\]`,
		`\[[0:]*[fF][fF][fF][fF]:127\.[0-9\.]+\]`,
		`\[[0:]*[fF][fF][fF][fF]:0\.[0-9\.]+\]`,
		`\[[0:]*[fF][fF][fF][fF]:7[fF][0-9a-fA-F]*:[0-9a-fA-F]+\]`,
		`\[[0:]*[fF][fF][fF][fF]:0+:[0-9a-fA-F]+\]`,
	}
	terminators := []string{`:`, `/`, `\?`, `#`, `$`}

	rules := make([]contentRule, 0, len(schemes)*len(hostPatterns)*len(terminators))
	for _, sc := range schemes {
		for _, hp := range hostPatterns {
			for _, term := range terminators {
				rules = append(rules, contentRule{
					Trigger: contentRuleTrigger{
						URLFilter: "^" + sc + "([^/@]*@)?" + hp + term,
					},
					Action: contentRuleAction{Type: "block"},
				})
			}
		}
	}
	b, _ := json.Marshal(rules)
	return string(b)
}

// disableWebRTCScript is injected at DocumentStart into all frames (including
// about:blank and srcdoc iframes) when DisableWebRTC or Restricted is enabled,
// preventing non-proxied STUN/TURN UDP leaks.
const disableWebRTCScript = `(function() {
  'use strict';
  var blocked = function() {
    throw new DOMException('WebRTC is disabled in this browser profile', 'NotAllowedError');
  };
  var names = [
    'RTCPeerConnection',
    'webkitRTCPeerConnection',
    'mozRTCPeerConnection',
    'RTCDataChannel',
    'RTCSessionDescription',
    'RTCIceCandidate'
  ];
  for (var i = 0; i < names.length; i++) {
    try {
      Object.defineProperty(window, names[i], {
        value: blocked,
        writable: false,
        configurable: false
      });
    } catch (e) {}
  }
  try {
    if (navigator && navigator.mediaDevices) {
      Object.defineProperty(navigator.mediaDevices, 'getUserMedia', {
        value: function() { return Promise.reject(new DOMException('Media capture disabled', 'NotAllowedError')); },
        writable: false,
        configurable: false
      });
    }
  } catch (e) {}
})();`
