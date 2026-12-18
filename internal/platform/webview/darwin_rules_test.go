//go:build darwin && !ios

package webview

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"github.com/ironpark/ggwd"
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

func TestTranslateCocoaKeyKeyAIsNotAbsent(t *testing.T) {
	if k, ok := translateCocoaKey(0x00); !ok || k != ggwd.KeyA {
		t.Fatalf("translateCocoaKey(0x00) = (%v, %v), want (KeyA, true)", k, ok)
	}
	if k, ok := translateCocoaKey(0x3F); ok {
		t.Fatalf("translateCocoaKey(0x3F, Fn) = (%v, true), want unmapped", k)
	}
	if _, ok := translateCocoaKey(0x200); ok {
		t.Fatal("translateCocoaKey(0x200) mapped, want unmapped")
	}
	if k, ok := translateCocoaKey(0x6F); !ok || k != ggwd.KeyF12 {
		t.Fatalf("translateCocoaKey(0x6F) = (%v, %v), want (KeyF12, true)", k, ok)
	}
}

func TestResolveStorePlan(t *testing.T) {
	all := darwinCaps{perViewProxy: true, tlsProxy: true, dataStoreID: true}
	tests := []struct {
		name    string
		cfg     Config
		caps    darwinCaps
		want    storeKind
		tls     bool
		wantErr string
	}{
		{name: "default", cfg: Config{}, caps: all, want: storeDefault},
		{name: "default refuses a proxy", cfg: Config{ProxyURL: "http://127.0.0.1:8080"}, caps: all, wantErr: "Ephemeral or StoreID"},
		{name: "default refuses restricted", cfg: Config{Restricted: true}, caps: all, wantErr: "Ephemeral or StoreID"},
		{name: "ephemeral wins over StoreID", cfg: Config{Ephemeral: true, StoreID: "a"}, caps: all, want: storeEphemeral},
		{name: "ephemeral with proxy", cfg: Config{Ephemeral: true, ProxyURL: "http://127.0.0.1:8080"}, caps: all, want: storeEphemeral},
		{name: "https proxy", cfg: Config{Ephemeral: true, ProxyURL: "https://proxy.example:8443"}, caps: all, want: storeEphemeral, tls: true},
		{name: "https proxy without TLS options", cfg: Config{Ephemeral: true, ProxyURL: "https://proxy.example:8443"}, caps: darwinCaps{perViewProxy: true, dataStoreID: true}, wantErr: "TLS"},
		{name: "socks5 refused", cfg: Config{Ephemeral: true, ProxyURL: "socks5://127.0.0.1:1080"}, caps: all, wantErr: "socks5"},
		{name: "proxy credentials in URL refused", cfg: Config{Ephemeral: true, ProxyURL: "http://u:p@127.0.0.1:1"}, caps: all, wantErr: "credentials"},
		{name: "identified", cfg: Config{StoreID: "node-a"}, caps: all, want: storeIdentified},
		{name: "identified never falls back to default", cfg: Config{StoreID: "node-a"}, caps: darwinCaps{perViewProxy: true}, wantErr: "macOS 14"},
		{name: "proxy needs macOS 14", cfg: Config{Ephemeral: true, ProxyURL: "http://127.0.0.1:8080"}, caps: darwinCaps{}, wantErr: "macOS 14"},
		{name: "restricted needs macOS 14", cfg: Config{Ephemeral: true, Restricted: true}, caps: darwinCaps{}, wantErr: "macOS 14"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			plan, err := resolveStorePlan(tc.cfg, tc.caps)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("err = %v, want one mentioning %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
			if plan.kind != tc.want {
				t.Fatalf("kind = %v, want %v", plan.kind, tc.want)
			}
			if tc.cfg.ProxyURL == "" && (plan.proxy != nil || plan.proxyKey != "") {
				t.Fatalf("plan has a proxy without ProxyURL: %+v", plan)
			}
			if tc.cfg.ProxyURL != "" && (plan.proxy == nil || plan.proxy.tls != tc.tls || plan.proxyKey == "") {
				t.Fatalf("proxy = %+v (key %q), want tls=%v", plan.proxy, plan.proxyKey, tc.tls)
			}
			if plan.kind == storeIdentified && plan.id != storeUUIDBytes(tc.cfg.StoreID) {
				t.Fatalf("id = %x, want the StoreID's UUID", plan.id)
			}
		})
	}

	// The proxy key tells proxies apart, credentials included.
	key := func(url, user, pass string) string {
		p, err := resolveStorePlan(Config{StoreID: "s", ProxyURL: url, ProxyUser: user, ProxyPass: pass}, all)
		if err != nil {
			t.Fatal(err)
		}
		return p.proxyKey
	}
	base := key("http://127.0.0.1:1", "u", "p")
	for _, other := range []string{key("http://127.0.0.1:2", "u", "p"), key("https://127.0.0.1:1", "u", "p"), key("http://127.0.0.1:1", "v", "p"), key("http://127.0.0.1:1", "u", "q")} {
		if other == base {
			t.Fatalf("distinct proxies share key %q", base)
		}
	}
	if key("HTTP://127.0.0.1:1", "u", "p") != base {
		t.Fatal("proxy key depends on scheme case")
	}
	if strings.Contains(base, "|p|") || strings.HasSuffix(base, "|p") {
		t.Fatalf("proxy key %q carries the password in clear", base)
	}
}

func TestEditActionFor(t *testing.T) {
	const (
		cmd   = nsEventModifierFlagCommand
		shift = nsEventModifierFlagShift
		opt   = nsEventModifierFlagOption
		ctrl  = nsEventModifierFlagControl
	)
	tests := []struct {
		chars  string
		key    ggwd.Key
		hasKey bool
		flags  uintptr
		want   string
	}{
		{"c", ggwd.KeyC, true, cmd, "copy:"},
		{"v", ggwd.KeyV, true, cmd, "paste:"},
		{"x", ggwd.KeyX, true, cmd, "cut:"},
		{"a", ggwd.KeyA, true, cmd, "selectAll:"},
		{"z", ggwd.KeyZ, true, cmd, "undo:"},
		{"Z", ggwd.KeyZ, true, cmd | shift, "redo:"},
		{"V", ggwd.KeyV, true, cmd | opt | shift, "pasteAsPlainText:"},
		{"a", ggwd.KeyA, true, cmd | 1<<16 /* caps lock */ | 1<<23 /* fn */, "selectAll:"},
		// A non-Latin layout types no ASCII letter: the key position decides.
		{"ф", ggwd.KeyA, true, cmd, "selectAll:"},
		{"c", ggwd.KeyC, true, cmd | shift, ""},
		{"c", ggwd.KeyC, true, cmd | ctrl, ""},
		{"v", ggwd.KeyV, true, cmd | opt, ""},
		{"c", ggwd.KeyC, true, 0, ""},
		{"k", ggwd.KeyK, true, cmd, ""},
		{"", 0, false, cmd, ""},
	}
	for _, tc := range tests {
		if got := editActionFor(tc.chars, tc.key, tc.hasKey, tc.flags); got != tc.want {
			t.Errorf("editActionFor(%q, %v, %#x) = %q, want %q", tc.chars, tc.key, tc.flags, got, tc.want)
		}
	}
}

// webKitFilters compiles a rule list's url-filters as Go regular
// expressions, which read WebKit's subset the same way, case-insensitively
// as WebKit matches by default.
func webKitFilters(t *testing.T, raw string) []*regexp.Regexp {
	t.Helper()
	var rules []contentRule
	if err := json.Unmarshal([]byte(raw), &rules); err != nil {
		t.Fatalf("invalid rule list JSON: %v", err)
	}
	if len(rules) == 0 {
		t.Fatal("empty rule list")
	}
	out := make([]*regexp.Regexp, 0, len(rules))
	for i, r := range rules {
		if r.Action.Type != "block" {
			t.Fatalf("rule %d action = %q, want block", i, r.Action.Type)
		}
		// Gate 0A finding: WebKit WKContentRuleList rejects '|' alternation and '{m,n}' quantifiers.
		if strings.ContainsAny(r.Trigger.URLFilter, "|{}") {
			t.Fatalf("rule %d uses unsupported WebKit regex operator in %q", i, r.Trigger.URLFilter)
		}
		out = append(out, regexp.MustCompile("(?i)"+r.Trigger.URLFilter))
	}
	return out
}

func TestLoopbackRuleListMatchesPolicy(t *testing.T) {
	// URLs as WebKit's URL parser serializes them, which is what rules see.
	alwaysBlocked := []string{
		"http://localhost:3000/",
		"http://localhost/",
		"http://localhost./x",
		"https://localhost",
		"ws://localhost:8080/ws",
		"wss://localhost:8443/ws",
		"http://user:pass@localhost:3000/",
		"http://127.0.0.1:3000/",
		"http://127.255.0.1/",
		"http://127.0.0.1?q",
		"http://0.0.0.0:3000/",
		"http://0.1.2.3/",
		"http://[::1]:3000/",
		"http://[::]:3000/",
		"http://[::ffff:7f00:1]:3000/",
		"http://[::ffff:0:0]/",
		"http://[::ffff:ff:ffff]/",
	}
	neverBlocked := []string{
		"http://127.cafe/",
		"http://0.de/",
		"http://127.example.com/",
		"http://localhost.example.com/",
		"http://notlocalhost/",
		"http://10.0.0.1:3000/",
		"http://192.168.1.10:8080/",
		"http://1.2.3.4/",
		"http://[fd7a:115c:a1e0::1]:3000/",
		"http://[::2]/",
		"http://[::ffff:a00:1]/", // 10.0.0.1
		"http://example.com/?u=http://127.0.0.1/",
		"http://example.com/127.0.0.1",
		"about:blank",
		"data:text/html,<h1>hi</h1>",
		"mako-artifact://localhost/index.html",
	}
	subdomains := []string{
		"http://n-nodea.localhost:3000/",
		"https://n-nodea.localhost/app",
		"ws://foo.localhost:3000/ws",
		"http://a.b.localhost./",
	}
	matches := func(filters []*regexp.Regexp, u string) bool {
		for _, f := range filters {
			if f.MatchString(u) {
				return true
			}
		}
		return false
	}
	for _, proxied := range []bool{false, true} {
		filters := webKitFilters(t, loopbackBlockRuleListJSON(proxied))
		for _, u := range alwaysBlocked {
			if !matches(filters, u) {
				t.Errorf("proxied=%v: rules allow %q", proxied, u)
			}
			if !IsDirectLoopbackURL(u, proxied) {
				t.Errorf("proxied=%v: policy allows %q, which the rules block", proxied, u)
			}
		}
		for _, u := range neverBlocked {
			if matches(filters, u) {
				t.Errorf("proxied=%v: rules block %q", proxied, u)
			}
		}
		for _, u := range subdomains {
			if got := matches(filters, u); got != !proxied {
				t.Errorf("proxied=%v: rules block %q = %v, want %v", proxied, u, got, !proxied)
			}
			if got := IsDirectLoopbackURL(u, proxied); got != !proxied {
				t.Errorf("proxied=%v: policy blocks %q = %v, want %v", proxied, u, got, !proxied)
			}
		}
	}
	if loopbackRuleListID(false) == loopbackRuleListID(true) {
		t.Fatal("both policies compile under one identifier")
	}
}

func TestSchemeResponseWriter(t *testing.T) {
	w := &schemeResponseWriter{header: make(map[string][]string)}
	w.Header().Set("X-A", "1")
	w.WriteHeader(201)
	w.WriteHeader(500)            // ignored
	w.Header().Set("X-B", "late") // after the header was written: ignored
	_, _ = w.Write([]byte("<!doctype html><p>hi"))
	status, hdr, body := w.result()
	if status != 201 {
		t.Fatalf("status = %d, want 201", status)
	}
	if hdr.Get("X-A") != "1" || hdr.Get("X-B") != "" {
		t.Fatalf("header = %v, want X-A only", hdr)
	}
	if ct := hdr.Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Fatalf("sniffed Content-Type = %q, want text/html", ct)
	}
	if string(body) != "<!doctype html><p>hi" {
		t.Fatalf("body = %q", body)
	}

	w = &schemeResponseWriter{header: make(map[string][]string)}
	w.Header().Set("Content-Type", "application/x-custom")
	_, _ = w.Write([]byte("{}"))
	if status, hdr, _ := w.result(); status != 200 || hdr.Get("Content-Type") != "application/x-custom" {
		t.Fatalf("got (%d, %v), want 200 with the handler's Content-Type", status, hdr)
	}

	w = &schemeResponseWriter{header: make(map[string][]string)}
	if status, hdr, body := w.result(); status != 200 || len(body) != 0 || hdr.Get("Content-Type") != "" {
		t.Fatalf("empty handler: got (%d, %v, %q), want 200 with nothing", status, hdr, body)
	}
}

func TestIsFileSchemeAndHostFromURL(t *testing.T) {
	if !isFileScheme("FILE:///etc/hosts") || isFileScheme("https://x/") {
		t.Fatal("isFileScheme misreads the scheme")
	}
	if h := hostFromURL("http://[::1]:3000/"); h != "::1" {
		t.Fatalf("hostFromURL = %q, want ::1", h)
	}
}
