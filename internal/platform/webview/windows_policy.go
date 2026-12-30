package webview

import (
	"net/http"
	"net/netip"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
)

const maxProxyAuthAttempts = 2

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

func lookupCustomScheme(cfg Config, scheme string) http.Handler {
	if len(cfg.CustomSchemes) == 0 || scheme == "" {
		return nil
	}
	if h, ok := cfg.CustomSchemes[scheme]; ok && h != nil {
		return h
	}
	lower := strings.ToLower(strings.TrimRight(strings.TrimSpace(scheme), ": "))
	for k, h := range cfg.CustomSchemes {
		if strings.EqualFold(strings.TrimRight(strings.TrimSpace(k), ": "), lower) && h != nil {
			return h
		}
	}
	return nil
}

// evaluateWebViewNavigation decides whether a WebView2 NavigationStarting or
// popup request is allowed under cfg's security policy, using the shared
// policy.go loopback and external-scheme rules.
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
	proxied := cfg.ProxyURL != ""
	if (cfg.BlockDirectLoopback || cfg.Restricted) && IsDirectLoopbackURL(rawURL, proxied) {
		return false
	}
	isExternal := IsExternalScheme(rawURL, cfg.CustomSchemes)
	if cfg.Restricted && isExternal {
		return false
	}
	if cfg.CheckNavigate != nil {
		return callCheckNavigate(cfg.CheckNavigate, NavigationRequest{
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
	proxied := cfg.ProxyURL != ""
	if (cfg.BlockDirectLoopback || cfg.Restricted) && IsDirectLoopbackURL(rawURL, proxied) {
		return true, nil
	}
	return false, nil
}

// webResourceFilterPatterns returns the narrowest URI filter patterns to install
// on WebView2's WebResourceRequested event for cfg.
func webResourceFilterPatterns(cfg Config) []string {
	if cfg.BlockDirectLoopback || cfg.Restricted || !cfg.AllowFileURLs {
		return []string{"*"}
	}
	if len(cfg.CustomSchemes) == 0 {
		return nil
	}
	schemes := make([]string, 0, len(cfg.CustomSchemes))
	seen := make(map[string]struct{}, len(cfg.CustomSchemes))
	for k := range cfg.CustomSchemes {
		s := strings.ToLower(strings.TrimRight(strings.TrimSpace(k), ": "))
		if s == "" {
			continue
		}
		if _, dup := seen[s]; dup {
			continue
		}
		seen[s] = struct{}{}
		schemes = append(schemes, s+":*")
	}
	sort.Strings(schemes)
	return schemes
}

// sanitizeHeaderToken strips CR, LF, and NUL characters to prevent HTTP header
// injection when formatting WebView2 CreateWebResourceResponse header blocks.
func sanitizeHeaderToken(s string) string {
	if !strings.ContainsAny(s, "\r\n\x00") {
		return s
	}
	return strings.Map(func(r rune) rune {
		if r == '\r' || r == '\n' || r == 0 {
			return -1
		}
		return r
	}, s)
}

// formatWebResourceHeaders serializes an http.Header into a CRLF-delimited
// WebView2 response header string, sanitizing CR/LF/NUL and sorting keys for
// deterministic output.
func formatWebResourceHeaders(h http.Header) string {
	if len(h) == 0 {
		return ""
	}
	keys := make([]string, 0, len(h))
	for k := range h {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		cleanKey := strings.TrimSpace(sanitizeHeaderToken(k))
		if cleanKey == "" || strings.ContainsAny(cleanKey, ":\t ") {
			continue
		}
		for _, val := range h[k] {
			b.WriteString(cleanKey)
			b.WriteString(": ")
			b.WriteString(sanitizeHeaderToken(val))
			b.WriteString("\r\n")
		}
	}
	return b.String()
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
