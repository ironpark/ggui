package webview

import (
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"sync"
)

const maxProxyAuthAttempts = 2

// webRTCHardeningScript is injected via AddScriptToExecuteOnDocumentCreated
// whenever DisableWebRTC or Restricted is enabled, providing defense-in-depth
// on top of Chromium's --force-webrtc-ip-handling-policy=disable_non_proxied_udp.
const webRTCHardeningScript = `(function(){
  const deny = function(){ throw new DOMException("WebRTC disabled by security policy", "SecurityError"); };
  for (const name of ["RTCPeerConnection", "webkitRTCPeerConnection", "mozRTCPeerConnection", "RTCDataChannel"]) {
    try { Object.defineProperty(window, name, { value: deny, configurable: false, writable: false }); } catch (_) {}
  }
  try {
    if (navigator && navigator.mediaDevices) {
      Object.defineProperty(navigator.mediaDevices, "getUserMedia", {
        value: function(){ return Promise.reject(new DOMException("Media capture disabled by security policy", "NotAllowedError")); },
        configurable: false, writable: false
      });
    }
  } catch (_) {}
})();`

func hasControlOrSpace(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c <= 0x20 || c == 0x7f {
			return true
		}
	}
	return false
}

// canonicalAuthority parses rawURI as an http/https authority (no path other
// than "" or "/", no query, no fragment, no userinfo) and returns normalized
// (scheme, host, port). Rejects malformed or spoofed URIs fail-closed.
func canonicalAuthority(rawURI string, allowUserinfo bool) (scheme, host string, port int, ok bool) {
	if rawURI == "" || hasControlOrSpace(rawURI) {
		return "", "", 0, false
	}
	u, err := url.Parse(rawURI)
	if err != nil || u.Opaque != "" {
		return "", "", 0, false
	}
	if !allowUserinfo && u.User != nil {
		return "", "", 0, false
	}
	if u.RawQuery != "" || u.Fragment != "" {
		return "", "", 0, false
	}
	if u.Path != "" && u.Path != "/" {
		return "", "", 0, false
	}
	scheme = strings.ToLower(u.Scheme)
	var defaultPort int
	switch scheme {
	case "http":
		defaultPort = 80
	case "https":
		defaultPort = 443
	default:
		return "", "", 0, false
	}
	rawHost := u.Hostname()
	if rawHost == "" {
		return "", "", 0, false
	}
	// Reject hostnames containing '@' or backslash tricks.
	if strings.ContainsAny(u.Host, `@\`) {
		return "", "", 0, false
	}
	portStr := u.Port()
	if portStr == "" {
		port = defaultPort
	} else {
		// Reject leading zeros or non-digits in port.
		if len(portStr) > 5 || (len(portStr) > 1 && portStr[0] == '0') {
			return "", "", 0, false
		}
		for i := 0; i < len(portStr); i++ {
			if portStr[i] < '0' || portStr[i] > '9' {
				return "", "", 0, false
			}
		}
		p, err := strconv.Atoi(portStr)
		if err != nil || p < 1 || p > 65535 {
			return "", "", 0, false
		}
		port = p
	}
	if addr, err := netip.ParseAddr(rawHost); err == nil {
		return scheme, addr.String(), port, true
	}
	return scheme, strings.ToLower(rawHost), port, true
}

// exactProxyURIMatch reports whether challengeURI from WebView2's
// BasicAuthenticationRequested event strictly matches the configured proxyURL's
// scheme, host, and port. Any mismatch (origin 401, different port, different
// scheme, non-root path, userinfo spoofing, localhost vs 127.0.0.1 alias)
// returns false so proxy credentials can NEVER leak to an origin server.
func exactProxyURIMatch(challengeURI, proxyURL string) bool {
	cScheme, cHost, cPort, cOK := canonicalAuthority(challengeURI, false)
	if !cOK {
		return false
	}
	pScheme, pHost, pPort, pOK := canonicalAuthority(proxyURL, false)
	if !pOK {
		return false
	}
	if cScheme != pScheme || cPort != pPort {
		return false
	}
	// If either side is an IP literal, require exact netip.Addr equality so
	// 127.0.0.1 never aliases localhost or ::ffff:127.0.0.1.
	cAddr, cErr := netip.ParseAddr(cHost)
	pAddr, pErr := netip.ParseAddr(pHost)
	cIsIP, pIsIP := cErr == nil, pErr == nil
	if cIsIP || pIsIP {
		return cIsIP && pIsIP && cAddr == pAddr
	}
	return cHost == pHost
}

type proxyAuthDecision struct {
	Respond bool
	User    string
	Pass    string
	Cancel  bool
}

// proxyAuthGuard enforces exact-proxy-URI matching and bounded authentication
// retries for WebView2 BasicAuthenticationRequested callbacks.
type proxyAuthGuard struct {
	proxyURL  string
	proxyUser string
	proxyPass string
	maxTries  int

	mu       sync.Mutex
	attempts map[string]int
}

func newProxyAuthGuard(cfg Config) *proxyAuthGuard {
	return &proxyAuthGuard{
		proxyURL:  cfg.ProxyURL,
		proxyUser: cfg.ProxyUser,
		proxyPass: cfg.ProxyPass,
		maxTries:  maxProxyAuthAttempts,
		attempts:  make(map[string]int),
	}
}

// evaluate decides how BasicAuthenticationRequested must respond for
// challengeURI. Credentials are supplied ONLY when challengeURI strictly
// matches proxyURL and retry count has not been exceeded. All non-matching
// (origin 401) or exhausted challenges return Cancel=true so Windows never
// presents an OS credential dialog or leaks proxy tokens.
func (g *proxyAuthGuard) evaluate(challengeURI string) proxyAuthDecision {
	if g == nil || g.proxyURL == "" || g.proxyUser == "" {
		return proxyAuthDecision{Cancel: true}
	}
	if !exactProxyURIMatch(challengeURI, g.proxyURL) {
		return proxyAuthDecision{Cancel: true}
	}
	scheme, host, port, ok := canonicalAuthority(challengeURI, false)
	if !ok {
		return proxyAuthDecision{Cancel: true}
	}
	key := scheme + "://" + host + ":" + strconv.Itoa(port)
	g.mu.Lock()
	g.attempts[key]++
	n := g.attempts[key]
	g.mu.Unlock()
	if n > g.maxTries {
		return proxyAuthDecision{Cancel: true}
	}
	return proxyAuthDecision{
		Respond: true,
		User:    g.proxyUser,
		Pass:    g.proxyPass,
		Cancel:  false,
	}
}

// reset clears accumulated retry counters after a navigation completes
// successfully so long-lived sessions can re-authenticate new proxy connections.
func (g *proxyAuthGuard) reset() {
	if g == nil {
		return
	}
	g.mu.Lock()
	clear(g.attempts)
	g.mu.Unlock()
}

// parseLegacyIPv4 parses legacy BSD inet_aton IPv4 forms accepted by browser URL
// parsers (single integer like "2130706433", hex like "0x7f000001", octal like
// "0177.0.0.1", and 2/3-part shorthand like "127.1" or "127.0.1").
func parseLegacyIPv4(host string) ([4]byte, bool) {
	var out [4]byte
	if host == "" {
		return out, false
	}
	parts := strings.Split(host, ".")
	if len(parts) < 1 || len(parts) > 4 {
		return out, false
	}
	vals := make([]uint64, len(parts))
	for i, p := range parts {
		if p == "" {
			return out, false
		}
		var base int
		digits := p
		switch {
		case strings.HasPrefix(p, "0x") || strings.HasPrefix(p, "0X"):
			base = 16
			digits = p[2:]
		case len(p) > 1 && p[0] == '0':
			base = 8
			digits = p[1:]
		default:
			base = 10
		}
		if digits == "" {
			return out, false
		}
		v, err := strconv.ParseUint(digits, base, 64)
		if err != nil {
			return out, false
		}
		vals[i] = v
	}
	var ip uint32
	switch len(vals) {
	case 1:
		if vals[0] > 0xffffffff {
			return out, false
		}
		ip = uint32(vals[0])
	case 2:
		if vals[0] > 0xff || vals[1] > 0xffffff {
			return out, false
		}
		ip = uint32(vals[0]<<24 | vals[1])
	case 3:
		if vals[0] > 0xff || vals[1] > 0xff || vals[2] > 0xffff {
			return out, false
		}
		ip = uint32(vals[0]<<24 | vals[1]<<16 | vals[2])
	case 4:
		if vals[0] > 0xff || vals[1] > 0xff || vals[2] > 0xff || vals[3] > 0xff {
			return out, false
		}
		ip = uint32(vals[0]<<24 | vals[1]<<16 | vals[2]<<8 | vals[3])
	}
	out[0] = byte(ip >> 24)
	out[1] = byte(ip >> 16)
	out[2] = byte(ip >> 8)
	out[3] = byte(ip)
	return out, true
}

// isDirectLoopbackURL reports whether rawURL targets a literal loopback or
// unspecified host (localhost, localhost., 127.0.0.0/8, legacy octal/hex/int
// IPv4 loopback forms, 0.0.0.0/8, [::1], [::], IPv4-mapped loopback).
// Synthetic node authorities such as n-nodea.localhost return false because
// they are routed through the authenticated in-process proxy rather than
// bypassing directly to host loopback.
func isDirectLoopbackURL(rawURL string) bool {
	if rawURL == "" {
		return false
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	host := u.Hostname()
	if host == "" {
		return false
	}
	// Strip single or multiple trailing DNS root dots (e.g. "localhost.").
	trimmed := strings.TrimRight(host, ".")
	if strings.EqualFold(trimmed, "localhost") {
		return true
	}
	if addr, err := netip.ParseAddr(host); err == nil {
		unmapped := addr.Unmap()
		if unmapped.IsLoopback() || unmapped.IsUnspecified() {
			return true
		}
		if unmapped.Is4() && unmapped.As4()[0] == 0 {
			return true
		}
		return false
	}
	if ip4, ok := parseLegacyIPv4(trimmed); ok {
		return ip4[0] == 127 || ip4[0] == 0
	}
	return false
}

func isBuiltInWebScheme(scheme string) bool {
	switch scheme {
	case "http", "https", "ws", "wss", "about", "blob", "data":
		return true
	default:
		return false
	}
}

func lookupCustomScheme(cfg Config, scheme string) http.Handler {
	if len(cfg.CustomSchemes) == 0 || scheme == "" {
		return nil
	}
	if h, ok := cfg.CustomSchemes[scheme]; ok && h != nil {
		return h
	}
	lower := strings.ToLower(scheme)
	for k, h := range cfg.CustomSchemes {
		if strings.EqualFold(k, lower) && h != nil {
			return h
		}
	}
	return nil
}

// evaluateWebViewNavigation decides whether a WebView2 NavigationStarting or
// popup request is allowed under cfg's security policy.
func evaluateWebViewNavigation(cfg Config, rawURL string, isMainFrame, isPopup bool) bool {
	if rawURL == "" {
		return false
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme == "" {
		return false
	}
	// Always permit blank/srcdoc internal documents.
	if scheme == "about" && (strings.EqualFold(u.Opaque, "blank") || strings.EqualFold(u.Opaque, "srcdoc")) {
		return true
	}
	if scheme == "file" {
		if !cfg.AllowFileURLs || cfg.Restricted {
			return false
		}
	}
	if (cfg.BlockDirectLoopback || cfg.Restricted) && isDirectLoopbackURL(rawURL) {
		return false
	}
	hasCustom := lookupCustomScheme(cfg, scheme) != nil
	isExternal := !isBuiltInWebScheme(scheme) && scheme != "file" && !hasCustom
	if cfg.Restricted && isExternal {
		return false
	}
	if cfg.CheckNavigate != nil {
		return cfg.CheckNavigate(NavigationRequest{
			URL:              rawURL,
			IsMainFrame:      isMainFrame,
			IsExternalScheme: isExternal,
			IsPopup:          isPopup,
		})
	}
	// Without an explicit CheckNavigate approval, fail-closed on unknown
	// external OS schemes (e.g. shell:, ms-msdt:, mailto:).
	return !isExternal
}

// evaluateWebViewResource evaluates a WebView2 WebResourceRequested event.
// It returns block=true when the request must be denied (for example a blocked
// literal loopback or disallowed file:// subresource) and customHandler != nil
// when the request should be served by a registered CustomSchemes http.Handler.
func evaluateWebViewResource(cfg Config, rawURL string) (block bool, customHandler http.Handler) {
	if rawURL == "" {
		return false, nil
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return true, nil
	}
	scheme := strings.ToLower(u.Scheme)
	if h := lookupCustomScheme(cfg, scheme); h != nil {
		return false, h
	}
	if scheme == "file" && (!cfg.AllowFileURLs || cfg.Restricted) {
		return true, nil
	}
	if (cfg.BlockDirectLoopback || cfg.Restricted) && isDirectLoopbackURL(rawURL) {
		return true, nil
	}
	return false, nil
}

// WebView2 COREWEBVIEW2_PERMISSION_STATE values.
const (
	wv2PermissionDefault uint32 = 0
	wv2PermissionAllow   uint32 = 1
	wv2PermissionDeny    uint32 = 2
)

// evaluateWebViewPermission returns the COREWEBVIEW2_PERMISSION_STATE to set
// for a PermissionRequested event. Restricted and DisableWebRTC profiles deny
// all permission requests by default.
func evaluateWebViewPermission(cfg Config) uint32 {
	if cfg.Restricted || cfg.DisableWebRTC {
		return wv2PermissionDeny
	}
	return wv2PermissionDefault
}
