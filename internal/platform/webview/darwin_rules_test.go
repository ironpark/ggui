package webview

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestStoreUUIDDeterministicAndUnique(t *testing.T) {
	a1 := storeUUIDBytes("node-a:dev")
	a2 := storeUUIDBytes("node-a:dev")
	b := storeUUIDBytes("node-b:dev")
	if a1 != a2 {
		t.Fatalf("UUIDv5 not deterministic: %x != %x", a1, a2)
	}
	if a1 == b {
		t.Fatalf("distinct store IDs collided: %x", a1)
	}
	// RFC 4122 UUIDv5 version & variant checks.
	if a1[6]>>4 != 5 {
		t.Fatalf("UUID version = %d, want 5", a1[6]>>4)
	}
	if a1[8]>>6 != 2 {
		t.Fatalf("UUID variant bits = %b, want 10", a1[8]>>6)
	}
}

func TestParseProxyHostPort(t *testing.T) {
	tests := []struct {
		raw      string
		wantHost string
		wantPort string
		wantErr  bool
	}{
		{"http://127.0.0.1:8080", "127.0.0.1", "8080", false},
		{"https://127.0.0.1:8443", "127.0.0.1", "8443", false},
		{"http://[::1]:12345", "::1", "12345", false},
		{"socks5://127.0.0.1:1080", "", "", true},
		{"http://127.0.0.1", "", "", true},
		{"http://127.0.0.1:0", "", "", true},
		{"http://127.0.0.1:70000", "", "", true},
		{"", "", "", true},
	}
	for _, tc := range tests {
		h, p, err := parseProxyHostPort(tc.raw)
		if (err != nil) != tc.wantErr {
			t.Errorf("parseProxyHostPort(%q) err=%v, wantErr=%v", tc.raw, err, tc.wantErr)
			continue
		}
		if !tc.wantErr && (h != tc.wantHost || p != tc.wantPort) {
			t.Errorf("parseProxyHostPort(%q) = (%q, %q), want (%q, %q)", tc.raw, h, p, tc.wantHost, tc.wantPort)
		}
	}
}

func TestIsDirectLoopbackURL(t *testing.T) {
	blocked := []string{
		"http://localhost:3000/",
		"HTTP://LOCALHOST:3000/api",
		"http://localhost./",
		"http://localhost.../",
		"https://localhost/",
		"ws://localhost:8080/ws",
		"wss://localhost:8443/ws",
		"http://user:pass@localhost:3000/",
		"http://127.0.0.1:3000/",
		"http://127.255.0.1:80/",
		"http://127.1:3000/",
		"http://127.0.1:3000/",
		"http://0177.0.0.1:3000/",
		"http://0x7f000001:3000/",
		"http://0x7f.0.0.1:3000/",
		"http://2130706433:3000/",
		"http://0.0.0.0:3000/",
		"http://0:3000/",
		"http://[::1]:3000/",
		"http://[0:0:0:0:0:0:0:1]:3000/",
		"http://[::]:3000/",
		"http://[::ffff:127.0.0.1]:3000/",
		"http://[::ffff:7f00:1]:3000/",
	}
	for _, u := range blocked {
		if !isDirectLoopbackURL(u) {
			t.Errorf("isDirectLoopbackURL(%q) = false, want true", u)
		}
	}

	allowed := []string{
		"http://n-nodea.localhost:3000/",
		"https://n-nodea.localhost:3000/app",
		"ws://n-nodea.localhost:3000/ws",
		"http://foo.localhost/",
		"http://example.com/",
		"https://10.0.0.1:3000/",
		"http://192.168.1.10:8080/",
		"http://[fd7a:115c:a1e0::1]:3000/",
		"about:blank",
		"data:text/html,<h1>hi</h1>",
		"file:///etc/hosts",
		"mako-artifact://demo/index.html",
	}
	for _, u := range allowed {
		if isDirectLoopbackURL(u) {
			t.Errorf("isDirectLoopbackURL(%q) = true, want false", u)
		}
	}
}

func TestLoopbackRuleListJSONValidAndWebKitCompatible(t *testing.T) {
	raw := loopbackBlockRuleListJSON()
	var rules []contentRule
	if err := json.Unmarshal([]byte(raw), &rules); err != nil {
		t.Fatalf("invalid rule list JSON: %v", err)
	}
	if len(rules) == 0 {
		t.Fatal("expected non-empty rule list")
	}
	for i, r := range rules {
		if r.Action.Type != "block" {
			t.Fatalf("rule %d action = %q, want block", i, r.Action.Type)
		}
		// Gate 0A finding: WebKit WKContentRuleList rejects '|' alternation and '{m,n}' quantifiers.
		if strings.ContainsAny(r.Trigger.URLFilter, "|{}") {
			t.Fatalf("rule %d uses unsupported WebKit regex operator in %q", i, r.Trigger.URLFilter)
		}
	}
}

func TestIsExternalScheme(t *testing.T) {
	custom := map[string]http.Handler{"mako-artifact": http.NotFoundHandler()}
	tests := []struct {
		raw  string
		want bool
	}{
		{"https://example.com", false},
		{"http://n-a.localhost:3000", false},
		{"about:blank", false},
		{"file:///tmp/a.html", false},
		{"mako-artifact://abc/index.html", false},
		{"mailto:user@example.com", true},
		{"vscode://file/tmp/a", true},
		{"cursor://open", true},
	}
	for _, tc := range tests {
		if got := isExternalScheme(tc.raw, custom); got != tc.want {
			t.Errorf("isExternalScheme(%q) = %v, want %v", tc.raw, got, tc.want)
		}
	}
}

func FuzzIsDirectLoopbackURL(f *testing.F) {
	seeds := []string{
		"http://localhost:3000",
		"http://n-a.localhost:3000",
		"http://127.0.0.1:80",
		"http://0177.0.0.1",
		"http://2130706433",
		"http://[::1]:8080",
		"http://[::ffff:127.0.0.1]:8080",
		"ws://0.0.0.0:1",
		"not a url",
		"://broken",
	}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		_ = isDirectLoopbackURL(raw)
		_ = isFileScheme(raw)
		_ = isExternalScheme(raw, nil)
		_ = hostFromURL(raw)
	})
}
