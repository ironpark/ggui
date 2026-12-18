package webview

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestExactProxyURIMatch(t *testing.T) {
	cases := []struct {
		name      string
		challenge string
		proxy     string
		want      bool
	}{
		{"exact_ipv4_port", "http://127.0.0.1:18080", "http://127.0.0.1:18080", true},
		{"trailing_slash_challenge", "http://127.0.0.1:18080/", "http://127.0.0.1:18080", true},
		{"trailing_slash_proxy", "http://127.0.0.1:18080", "http://127.0.0.1:18080/", true},
		{"case_insensitive_scheme", "HTTP://127.0.0.1:18080/", "http://127.0.0.1:18080", true},
		{"default_http_port", "http://127.0.0.1:80/", "http://127.0.0.1", true},
		{"default_https_port", "https://127.0.0.1:443", "https://127.0.0.1/", true},
		{"ipv6_exact", "http://[::1]:18080/", "http://[0:0:0:0:0:0:0:1]:18080", true},

		// Security-critical rejections (origin 401, port/scheme mismatch, spoofing):
		{"different_port", "http://127.0.0.1:18081", "http://127.0.0.1:18080", false},
		{"different_scheme", "https://127.0.0.1:18080", "http://127.0.0.1:18080", false},
		{"origin_401_remote", "https://api.example.com/", "http://127.0.0.1:18080", false},
		{"origin_401_synthetic_node", "http://n-nodea.localhost:3000/", "http://127.0.0.1:18080", false},
		{"localhost_does_not_alias_ipv4", "http://localhost:18080", "http://127.0.0.1:18080", false},
		{"ipv4_mapped_ipv6_does_not_alias", "http://[::ffff:127.0.0.1]:18080", "http://127.0.0.1:18080", false},
		{"non_root_path_rejected", "http://127.0.0.1:18080/api/secret", "http://127.0.0.1:18080", false},
		{"query_rejected", "http://127.0.0.1:18080/?a=1", "http://127.0.0.1:18080", false},
		{"fragment_rejected", "http://127.0.0.1:18080/#frag", "http://127.0.0.1:18080", false},
		{"userinfo_spoofing", "http://127.0.0.1:18080@evil.example/", "http://127.0.0.1:18080", false},
		{"challenge_with_userinfo", "http://user:pass@127.0.0.1:18080/", "http://127.0.0.1:18080", false},
		{"leading_zero_port", "http://127.0.0.1:018080", "http://127.0.0.1:18080", false},
		{"control_char", "http://127.0.0.1:18080\r\n", "http://127.0.0.1:18080", false},
		{"whitespace", " http://127.0.0.1:18080", "http://127.0.0.1:18080", false},
		{"empty_challenge", "", "http://127.0.0.1:18080", false},
		{"empty_proxy", "http://127.0.0.1:18080", "", false},
		{"socks_scheme_unsupported", "socks5://127.0.0.1:1080", "socks5://127.0.0.1:1080", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := exactProxyURIMatch(tc.challenge, tc.proxy); got != tc.want {
				t.Errorf("exactProxyURIMatch(%q, %q) = %v, want %v", tc.challenge, tc.proxy, got, tc.want)
			}
		})
	}
}

func FuzzExactProxyURIMatch(f *testing.F) {
	seeds := [][2]string{
		{"http://127.0.0.1:8080", "http://127.0.0.1:8080"},
		{"http://127.0.0.1:8080/", "http://127.0.0.1:8080"},
		{"http://127.0.0.1:8080/login", "http://127.0.0.1:8080"},
		{"http://127.0.0.1:8080@evil.com", "http://127.0.0.1:8080"},
		{"https://example.com", "http://127.0.0.1:8080"},
		{"http://[::1]:8080", "http://[::1]:8080"},
		{"http://localhost:8080", "http://127.0.0.1:8080"},
		{"", ""},
	}
	for _, s := range seeds {
		f.Add(s[0], s[1])
	}

	f.Fuzz(func(t *testing.T, challenge, proxy string) {
		if !exactProxyURIMatch(challenge, proxy) {
			return
		}
		// Any match MUST satisfy strict structural invariants.
		if hasControlOrSpace(challenge) || hasControlOrSpace(proxy) {
			t.Fatalf("matched URI with control/space: %q vs %q", challenge, proxy)
		}
		cu, err1 := url.Parse(challenge)
		pu, err2 := url.Parse(proxy)
		if err1 != nil || err2 != nil {
			t.Fatalf("matched unparseable URL: %q (%v) vs %q (%v)", challenge, err1, proxy, err2)
		}
		if cu.User != nil || pu.User != nil {
			t.Fatalf("matched URI containing userinfo: %q vs %q", challenge, proxy)
		}
		if cu.RawQuery != "" || cu.Fragment != "" {
			t.Fatalf("matched challenge with query/fragment: %q", challenge)
		}
		if cu.Path != "" && cu.Path != "/" {
			t.Fatalf("matched challenge with non-root path: %q", challenge)
		}
		if !strings.EqualFold(cu.Scheme, pu.Scheme) {
			t.Fatalf("matched differing schemes: %q vs %q", cu.Scheme, pu.Scheme)
		}
		// Appending a path must ALWAYS invalidate the match.
		if exactProxyURIMatch(strings.TrimRight(challenge, "/")+"/origin-401", proxy) {
			t.Fatalf("non-root origin path unexpectedly matched proxy %q", proxy)
		}
	})
}

func TestProxyAuthGuardBoundedRetriesAndNoOriginLeak(t *testing.T) {
	g := newProxyAuthGuard(Config{
		ProxyURL:  "http://127.0.0.1:19001",
		ProxyUser: "proxy-user",
		ProxyPass: "secret-token-xyz",
	})

	// Origin 401 challenges MUST NEVER receive proxy credentials and MUST cancel OS prompt.
	for _, origin := range []string{
		"https://example.com/",
		"http://n-nodea.localhost:3000/",
		"http://127.0.0.1:19002/",
		"http://127.0.0.1:19001/api/v1",
		"http://localhost:19001/",
	} {
		dec := g.evaluate(origin)
		if dec.Respond || dec.User != "" || dec.Pass != "" || !dec.Cancel {
			t.Fatalf("origin %q: got %+v, want Respond=false, empty creds, Cancel=true", origin, dec)
		}
	}

	// Exact proxy URI gets credentials up to maxProxyAuthAttempts, then cancels.
	for i := 1; i <= maxProxyAuthAttempts; i++ {
		dec := g.evaluate("http://127.0.0.1:19001/")
		if !dec.Respond || dec.Cancel || dec.User != "proxy-user" || dec.Pass != "secret-token-xyz" {
			t.Fatalf("attempt %d: got %+v, want credentials", i, dec)
		}
	}
	decOver := g.evaluate("http://127.0.0.1:19001")
	if decOver.Respond || !decOver.Cancel || decOver.User != "" || decOver.Pass != "" {
		t.Fatalf("over-limit attempt: got %+v, want Cancel=true and no credentials", decOver)
	}

	// Reset after successful navigation re-enables proxy auth for subsequent connections.
	g.reset()
	decAfterReset := g.evaluate("http://127.0.0.1:19001/")
	if !decAfterReset.Respond || decAfterReset.Cancel {
		t.Fatalf("after reset: got %+v, want Respond=true", decAfterReset)
	}

	// Empty proxy config fails closed with Cancel=true.
	empty := newProxyAuthGuard(Config{})
	if dec := empty.evaluate("http://127.0.0.1:19001"); dec.Respond || !dec.Cancel {
		t.Fatalf("empty guard: got %+v, want Cancel=true", dec)
	}
}

func TestNavigationAndResourcePolicy(t *testing.T) {
	artifactHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	// Without a proxy, *.localhost resolves directly to loopback and MUST be blocked.
	cfgNoProxy := Config{
		BlockDirectLoopback: true,
		CustomSchemes:       map[string]http.Handler{"app-artifact": artifactHandler},
	}

	if evaluateWebViewNavigation(cfgNoProxy, "file:///C:/Windows/win.ini", true, false) {
		t.Error("file:// allowed when AllowFileURLs=false")
	}
	if evaluateWebViewNavigation(cfgNoProxy, "http://127.0.0.1:3000/", true, false) {
		t.Error("direct loopback allowed when BlockDirectLoopback=true")
	}
	if evaluateWebViewNavigation(cfgNoProxy, "http://evil.localhost:3000/", true, false) {
		t.Error("*.localhost allowed when BlockDirectLoopback=true and ProxyURL is empty")
	}
	if block, _ := evaluateWebViewResource(cfgNoProxy, "ws://evil.localhost:3000/ws"); !block {
		t.Error("*.localhost WebSocket subresource allowed without proxy")
	}
	if !evaluateWebViewNavigation(cfgNoProxy, "app-artifact://bundle/index.html", true, false) {
		t.Error("registered custom scheme blocked")
	}
	if evaluateWebViewNavigation(cfgNoProxy, "ms-msdt:/id", true, false) {
		t.Error("unknown external scheme allowed without CheckNavigate approval")
	}
	if !evaluateWebViewNavigation(cfgNoProxy, "about:blank", true, false) {
		t.Error("about:blank blocked")
	}

	// With a configured proxy, synthetic *.localhost authorities are allowed through the proxy,
	// while literal loopback (localhost, 127.0.0.1, ::1, octal/hex) remains blocked.
	cfgProxied := Config{
		BlockDirectLoopback: true,
		ProxyURL:            "http://127.0.0.1:18080",
		CustomSchemes:       map[string]http.Handler{"app-artifact": artifactHandler},
	}
	if !evaluateWebViewNavigation(cfgProxied, "http://n-nodea.localhost:3000/", true, false) {
		t.Error("synthetic *.localhost authority blocked when proxied")
	}
	if block, _ := evaluateWebViewResource(cfgProxied, "ws://n-nodea.localhost:3000/hmr"); block {
		t.Error("synthetic *.localhost WebSocket blocked when proxied")
	}
	if evaluateWebViewNavigation(cfgProxied, "http://localhost:3000/", true, false) {
		t.Error("literal localhost allowed when proxied")
	}
	if evaluateWebViewNavigation(cfgProxied, "http://0177.0.0.1:3000/", true, false) {
		t.Error("octal loopback allowed when proxied")
	}

	// Custom scheme handler resolved in resource evaluation; loopback/file blocked.
	block, h := evaluateWebViewResource(cfgNoProxy, "app-artifact://bundle/app.js")
	if block || h == nil {
		t.Fatalf("custom scheme resource: block=%v handler=%v, want false, non-nil", block, h)
	}
	if block, _ := evaluateWebViewResource(cfgNoProxy, "http://0177.0.0.1:3000/api"); !block {
		t.Error("octal loopback subresource was not blocked")
	}
	if block, _ := evaluateWebViewResource(cfgNoProxy, "file:///C:/secret.txt"); !block {
		t.Error("file:// subresource was not blocked")
	}

	// Restricted mode forces file:// and external schemes off even if AllowFileURLs/CheckNavigate approve.
	cfgRestricted := Config{
		Restricted:    true,
		AllowFileURLs: true,
		CheckNavigate: func(NavigationRequest) bool { return true },
	}
	if evaluateWebViewNavigation(cfgRestricted, "file:///C:/test.html", true, false) {
		t.Error("Restricted mode allowed file://")
	}
	if evaluateWebViewNavigation(cfgRestricted, "mailto:user@example.com", true, false) {
		t.Error("Restricted mode allowed external scheme")
	}
	if evaluateWebViewNavigation(cfgRestricted, "http://[::1]:8080/", true, false) {
		t.Error("Restricted mode allowed literal IPv6 loopback")
	}
	if evaluateWebViewNavigation(cfgRestricted, "http://sub.localhost:8080/", true, false) {
		t.Error("Restricted mode without proxy allowed *.localhost")
	}
	if got := evaluateWebViewPermission(cfgRestricted); got != wv2PermissionDeny {
		t.Errorf("Restricted permission state = %d, want Deny (%d)", got, wv2PermissionDeny)
	}
	if got := evaluateWebViewPermission(Config{DisableWebRTC: true}); got != wv2PermissionDeny {
		t.Errorf("DisableWebRTC permission state = %d, want Deny (%d)", got, wv2PermissionDeny)
	}
	if got := evaluateWebViewPermission(Config{}); got != wv2PermissionDefault {
		t.Errorf("default permission state = %d, want Default (%d)", got, wv2PermissionDefault)
	}

	// Non-restricted CheckNavigate can explicitly allow an external scheme.
	var seenReq NavigationRequest
	cfgApproved := Config{
		CheckNavigate: func(req NavigationRequest) bool {
			seenReq = req
			return req.URL == "vscode://file/a.go"
		},
	}
	if !evaluateWebViewNavigation(cfgApproved, "vscode://file/a.go", true, false) {
		t.Error("CheckNavigate-approved external scheme was blocked")
	}
	if !seenReq.IsExternalScheme || !seenReq.IsMainFrame {
		t.Errorf("unexpected NavigationRequest: %+v", seenReq)
	}
}

func TestWebResourceFilterNarrowingAndHeaderSanitization(t *testing.T) {
	// Only custom schemes active (AllowFileURLs=true, no loopback block, not restricted) -> narrow patterns!
	narrow := webResourceFilterPatterns(Config{
		AllowFileURLs: true,
		CustomSchemes: map[string]http.Handler{
			"Z-App": http.NotFoundHandler(),
			"a-doc": http.NotFoundHandler(),
		},
	})
	if len(narrow) != 2 || narrow[0] != "a-doc:*" || narrow[1] != "z-app:*" {
		t.Fatalf("narrow patterns = %v, want [a-doc:* z-app:*]", narrow)
	}

	// No restrictions and no custom schemes -> empty filter slice.
	if none := webResourceFilterPatterns(Config{AllowFileURLs: true}); len(none) != 0 {
		t.Fatalf("none patterns = %v, want empty", none)
	}

	// Loopback/Restricted/!AllowFileURLs -> wildcard "*".
	if wild := webResourceFilterPatterns(Config{BlockDirectLoopback: true}); len(wild) != 1 || wild[0] != "*" {
		t.Fatalf("wildcard patterns = %v, want [*]", wild)
	}

	// CR/LF header injection sanitization.
	h := http.Header{
		"Content-Type": []string{"text/html\r\nX-Injected: evil"},
		"X-Clean":      []string{"ok\x00value"},
		"Bad:Key":      []string{"ignored"},
	}
	got := formatWebResourceHeaders(h)
	if strings.Contains(got, "X-Injected:") && strings.Contains(got, "\r\nX-Injected:") {
		t.Fatalf("CR/LF injection survived in headers: %q", got)
	}
	if strings.Contains(got, "Bad:Key") {
		t.Fatalf("invalid header key survived: %q", got)
	}
	if !strings.Contains(got, "Content-Type: text/htmlX-Injected: evil\r\n") {
		t.Fatalf("unexpected sanitized Content-Type: %q", got)
	}
	if !strings.Contains(got, "X-Clean: okvalue\r\n") {
		t.Fatalf("unexpected sanitized X-Clean: %q", got)
	}
}
