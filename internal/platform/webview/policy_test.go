package webview

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/netip"
	"strings"
	"testing"
)

func TestIsDirectLoopbackURLAlwaysBlocked(t *testing.T) {
	blocked := []string{
		"http://localhost",
		"http://localhost:3000/",
		"HTTP://LOCALHOST:3000/api",
		"http://localhost./",
		"http://localhost.../",
		"https://localhost/",
		"ws://localhost:8080/ws",
		"wss://localhost:8443/ws",
		"ftp://localhost/pub",
		"http://user:pass@localhost:3000/",
		"http://example.com@localhost/",
		"http://127.0.0.1:3000/",
		"http://127.0.0.1./",
		"http://127.0.0.2:8080/",
		"http://127.255.0.1:80/",
		"http://127.255.255.255/",
		"http://127.1:3000/",
		"http://127.0.1:3000/",
		"http://0177.0.0.1:3000/",
		"http://0177.1/",
		"http://0x7f000001:3000/",
		"http://0X7F000001/",
		"http://0x7f.0.0.1:3000/",
		"http://0x7f.1/",
		"http://2130706433:3000/",
		"http://017700000001/",
		"http://0.0.0.0:3000/",
		"http://0.1.2.3/",
		"http://0:3000/",
		"http://0x/",
		"http://0x0.0/",
		"http://00/",
		"http://[::1]:3000/",
		"http://[0:0:0:0:0:0:0:1]:3000/",
		"http://[::]:3000/",
		"http://[0:0:0:0:0:0:0:0]/",
		"http://[::ffff:127.0.0.1]:3000/",
		"http://[::ffff:127.9.8.7]/",
		"http://[::ffff:7f00:1]:3000/",
		"http://[::ffff:0.0.0.0]/",
		"http://[::ffff:0.9.9.9]/",
		"http://[::FFFF:7F00:1]/",
		"http://[::1%25lo0]/",
		"ws://127.0.0.1:5173/hmr",
		// Spellings net/url rejects and a browser resolves.
		"http:\\\\localhost\\admin",
		"http:/localhost/",
		"http:localhost/",
		"http:///localhost/",
		"  http://localhost/  ",
		"http://loc\talhost/",
		"ht\ntp://localhost/",
		"http://%6c%6f%63%61%6c%68%6f%73%74/",
		"http://%31%32%37.0.0.1/",
		"http://ｌｏｃａｌｈｏｓｔ/",
		"http://１２７.０.０.１/",
		"http://127。0。0。1/",
		"http://loc\u00adalhost/",
		"http://localhost\u200b/",
		"http://localhost:notaport/",
		"http://localhost?x=1",
		"http://localhost#frag",
	}
	for _, raw := range blocked {
		for _, proxied := range []bool{false, true} {
			if !IsDirectLoopbackURL(raw, proxied) {
				t.Errorf("IsDirectLoopbackURL(%q, proxied=%v) = false, want true", raw, proxied)
			}
		}
	}
}

func TestIsDirectLoopbackURLLocalhostSubdomains(t *testing.T) {
	subdomains := []string{
		"http://n-nodea.localhost:3000/",
		"https://n-nodea.localhost:3000/app",
		"https://n-prod-1.localhost:8443/dashboard",
		"ws://n-nodea.localhost:3000/ws",
		"http://foo.localhost/",
		"http://a.b.localhost./",
		"http://FOO.LocalHost/",
		"http://evil.localhost\\@example.com/",
	}
	for _, raw := range subdomains {
		if !IsDirectLoopbackURL(raw, false) {
			t.Errorf("IsDirectLoopbackURL(%q, proxied=false) = false, want true: every *.localhost is loopback without a proxy", raw)
		}
		if IsDirectLoopbackURL(raw, true) {
			t.Errorf("IsDirectLoopbackURL(%q, proxied=true) = true, want false: a proxied view routes *.localhost through its proxy", raw)
		}
	}
}

func TestIsDirectLoopbackURLNeverFalsePositive(t *testing.T) {
	allowed := []string{
		"",
		"not a url",
		"://broken",
		"https://example.com/",
		"http://localhost.example.com/",
		"http://notlocalhost/",
		"http://xlocalhost/",
		"http://localhost.com/",
		"http://127.cafe/",
		"http://0.de/",
		"http://0x7f.example/",
		"http://127.0.0.1.example.com/",
		"http://1.2.3.4.5/",
		"http://8.8.8.8/",
		"http://128.0.0.1:3000/",
		"http://126.255.255.255/",
		"http://1.0.0.0/",
		"https://10.0.0.1:3000/",
		"http://192.168.1.10:8080/",
		"http://192.168.1.50:3000/",
		"http://169.254.169.254/",
		"http://2130706432.5/", // too large for a first part
		"http://4294967296/",   // past 32 bits: not an address
		"http://0x100000000/",
		"http://[2001:db8::1]/",
		"http://[fd7a:115c:a1e0::1]:3000/",
		"http://[fe80::1%25eth0]/",
		"http://[::ffff:8.8.8.8]/",
		"http://[::2]/",
		"http://example.com/?next=http://localhost/",
		"http://example.com/localhost",
		"http://example.com#@localhost",
		"http://localhost@example.com/",
		// No network host: governed by other policy, never by this one.
		"about:blank",
		"data:text/html,<h1>hi</h1>",
		"file:///etc/hosts",
		"file://localhost/etc/hosts",
		"blob:http://localhost:3000/uuid",
		"javascript:void(0)",
		"mailto:user@localhost",
		"mako-artifact://demo/index.html",
		"mako-artifact://localhost/index.html",
	}
	for _, raw := range allowed {
		for _, proxied := range []bool{false, true} {
			if IsDirectLoopbackURL(raw, proxied) {
				t.Errorf("IsDirectLoopbackURL(%q, proxied=%v) = true, want false", raw, proxied)
			}
		}
	}
}

func TestIsLoopbackHost(t *testing.T) {
	tests := []struct {
		host        string
		direct      bool // allowProxySubdomain == false
		viaProxyToo bool // allowProxySubdomain == true
	}{
		{"localhost", true, true},
		{"LOCALHOST", true, true},
		{"localhost.", true, true},
		{"localhost..", true, true},
		{" localhost ", true, true},
		{"127.0.0.1", true, true},
		{"127.1", true, true},
		{"0", true, true},
		{"0.0.0.0", true, true},
		{"::1", true, true},
		{"[::1]", true, true},
		{"::", true, true},
		{"::1%lo0", true, true},
		{"::ffff:127.0.0.1", true, true},
		{"::ffff:0.0.0.0", true, true},
		{"n-nodea.localhost", true, false},
		{"n-nodea.localhost.", true, false},
		{"a.b.LOCALHOST", true, false},
		{"", false, false},
		{".", false, false},
		{"example.com", false, false},
		{"localhost.example.com", false, false},
		{"mylocalhost", false, false},
		{"127.cafe", false, false},
		{"0.de", false, false},
		{"8.8.8.8", false, false},
		{"2001:db8::1", false, false},
		{"[2001:db8::1]", false, false},
	}
	for _, tc := range tests {
		if got := IsLoopbackHost(tc.host, false); got != tc.direct {
			t.Errorf("IsLoopbackHost(%q, false) = %v, want %v", tc.host, got, tc.direct)
		}
		if got := IsLoopbackHost(tc.host, true); got != tc.viaProxyToo {
			t.Errorf("IsLoopbackHost(%q, true) = %v, want %v", tc.host, got, tc.viaProxyToo)
		}
	}
}

func TestParseLegacyIPv4(t *testing.T) {
	valid := map[string]string{
		"127.0.0.1":    "127.0.0.1",
		"127.1":        "127.0.0.1",
		"127.0.1":      "127.0.0.1",
		"127.65535":    "127.0.255.255",
		"1.2.65535":    "1.2.255.255",
		"0177.0.0.1":   "127.0.0.1",
		"0x7f.0.0.1":   "127.0.0.1",
		"0x7f000001":   "127.0.0.1",
		"0X7F000001":   "127.0.0.1",
		"2130706433":   "127.0.0.1",
		"017700000001": "127.0.0.1",
		"0":            "0.0.0.0",
		"0x":           "0.0.0.0",
		"00":           "0.0.0.0",
		"4294967295":   "255.255.255.255",
		"8.8.8.8":      "8.8.8.8",
		"1.1":          "1.0.0.1",
		"192.168.257":  "192.168.1.1",
	}
	for in, want := range valid {
		got, ok := ParseLegacyIPv4(in)
		if !ok || got != netip.MustParseAddr(want) {
			t.Errorf("ParseLegacyIPv4(%q) = %v, %v; want %s, true", in, got, ok, want)
		}
	}
	invalid := []string{
		"", ".", "1.", ".1", "1..2", "1.2.3.4.5", "127.cafe", "0.de", "localhost", "08", "0x7g",
		"256.0.0.1", "1.256.0.1", "1.2.3.256", "1.2.65536", "1.16777216", "4294967296",
		"+1", "-1", "1_0", "1e3", " 1", "0x100000000", "99999999999999999999999",
	}
	for _, in := range invalid {
		if got, ok := ParseLegacyIPv4(in); ok {
			t.Errorf("ParseLegacyIPv4(%q) = %v, true; want false", in, got)
		}
	}
}

func TestIsExternalScheme(t *testing.T) {
	custom := map[string]http.Handler{"Mako-Artifact": http.NotFoundHandler(), "app:": http.NotFoundHandler()}
	tests := []struct {
		raw  string
		want bool
	}{
		{"https://example.com", false},
		{"HTTPS://example.com", false},
		{"http://n-a.localhost:3000", false},
		{"ws://example.com/ws", false},
		{"WSS://example.com/ws", false},
		{"about:blank", false},
		{"data:text/plain,hi", false},
		{"blob:https://example.com/uuid", false},
		{"javascript:void(0)", false},
		{"file:///tmp/a.html", false},
		{"FILE:///tmp/a.html", false},
		{"mako-artifact://abc/index.html", false},
		{"MAKO-ARTIFACT://abc/index.html", false},
		{"app://x", false},
		{"", false},
		{"/relative/path", false},
		{"no scheme here", false},
		{"1http://example.com", false},
		{"mailto:user@example.com", true},
		{"MAILTO:user@example.com", true},
		{"tel:+15551234567", true},
		{"ftp://example.com/", true},
		{"vscode://file/tmp/a", true},
		{"cursor://open", true},
		{"ms-msdt:/id", true},
		{" \tmailto:user@example.com", true},
	}
	for _, tc := range tests {
		if got := IsExternalScheme(tc.raw, custom); got != tc.want {
			t.Errorf("IsExternalScheme(%q) = %v, want %v", tc.raw, got, tc.want)
		}
	}
	if !IsExternalScheme("mako-artifact://abc/", nil) {
		t.Error("an unregistered custom scheme must be external")
	}
}

func TestNormalizeCustomSchemes(t *testing.T) {
	h := http.NotFoundHandler()
	if got, err := NormalizeCustomSchemes(nil); got != nil || err != nil {
		t.Fatalf("NormalizeCustomSchemes(nil) = %v, %v; want nil, nil", got, err)
	}
	got, err := NormalizeCustomSchemes(map[string]http.Handler{
		"Mako-Artifact": h,
		"app:":          h,
		" x+y.z-1 : ":   h,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, want := range []string{"mako-artifact", "app", "x+y.z-1"} {
		if got[want] == nil {
			t.Errorf("normalized schemes %v lack %q", got, want)
		}
	}
	if len(got) != 3 {
		t.Errorf("normalized %d schemes, want 3: %v", len(got), got)
	}

	bad := map[string]map[string]http.Handler{
		"empty name":        {"": h},
		"only a colon":      {":": h},
		"leading digit":     {"1app": h},
		"leading hyphen":    {"-app": h},
		"underscore":        {"my_app": h},
		"inner space":       {"my app": h},
		"authority":         {"app://": h},
		"non-ASCII":         {"äpp": h},
		"nil handler":       {"app": nil},
		"built-in http":     {"http": h},
		"built-in HTTPS":    {"HTTPS": h},
		"built-in file":     {"file": h},
		"built-in about":    {"about": h},
		"built-in data":     {"data": h},
		"built-in js":       {"javascript:": h},
		"built-in blob":     {"blob": h},
		"built-in ws":       {"ws": h},
		"built-in wss":      {"wss": h},
		"built-in ftp":      {"ftp": h},
		"built-in mailto":   {"mailto": h},
		"built-in tel":      {"Tel": h},
		"case duplicate":    {"app": h, "APP": h},
		"trimmed duplicate": {"app": h, "app:": h},
	}
	for name, in := range bad {
		got, err := NormalizeCustomSchemes(in)
		if err == nil || got != nil {
			t.Errorf("%s: NormalizeCustomSchemes(%v) = %v, %v; want an error", name, in, got, err)
			continue
		}
		if !errors.Is(err, ErrInvalidCustomScheme) {
			t.Errorf("%s: error %v does not wrap ErrInvalidCustomScheme", name, err)
		}
	}
}

func TestParseProxyURL(t *testing.T) {
	good := []struct {
		raw, scheme, host string
		port              uint16
	}{
		{"http://127.0.0.1:8080", "http", "127.0.0.1", 8080},
		{"http://127.0.0.1:8080/", "http", "127.0.0.1", 8080},
		{"HTTP://Proxy.Example.COM:3128", "http", "proxy.example.com", 3128},
		{"https://proxy.example.com:443", "https", "proxy.example.com", 443},
		{"socks5://localhost:1080", "socks5", "localhost", 1080},
		{"socks5h://10.0.0.2:1", "socks5h", "10.0.0.2", 1},
		{"http://[::1]:65535", "http", "::1", 65535},
		{"http://[2001:DB8::1]:8080", "http", "2001:db8::1", 8080},
	}
	for _, tc := range good {
		scheme, host, port, err := ParseProxyURL(tc.raw)
		if err != nil || scheme != tc.scheme || host != tc.host || port != tc.port {
			t.Errorf("ParseProxyURL(%q) = %q, %q, %d, %v; want %q, %q, %d", tc.raw, scheme, host, port, err, tc.scheme, tc.host, tc.port)
		}
	}
	bad := []string{
		"",
		"127.0.0.1:8080",
		"http:127.0.0.1:8080",
		"http://",
		"http://:8080",
		"http://127.0.0.1",                // no port
		"http://127.0.0.1:",               // empty port
		"http://127.0.0.1:0",              // port 0
		"http://127.0.0.1:00",             // still port 0
		"http://127.0.0.1:65536",          // past 16 bits
		"http://127.0.0.1:123456",         //
		"http://127.0.0.1:80a",            //
		"http://127.0.0.1:-1",             //
		"http://127.0.0.1:+80",            //
		"ftp://127.0.0.1:21",              // unsupported schemes
		"socks4://127.0.0.1:1080",         //
		"socks://127.0.0.1:1080",          //
		"file:///etc/passwd",              //
		"http://user@127.0.0.1:8080",      // userinfo
		"http://user:pass@127.0.0.1:8080", //
		"http://127.0.0.1:8080/path",      // path
		"http://127.0.0.1:8080//",         //
		"http://127.0.0.1:8080?x",         // query
		"http://127.0.0.1:8080/?x",        //
		"http://127.0.0.1:8080#f",         // fragment
		"http://127.0.0.1:8080 ",          // whitespace
		" http://127.0.0.1:8080",          //
		"http://127.0.0.1 :8080",          //
		"http://127.0.0.1:8080\n",         //
		"http://127.0.0.1:8080\t--flag",   //
		"http://127.0.0.1:8080\x00",       //
		"http://a:1,http://b:2",           // a proxy list
		"http://a:1;b=c",                  // a per-scheme rule
		"http=127.0.0.1:8080",             //
		"http://127.0.0.1\\@evil:8080",    // backslash
		"http://%31%32%37.0.0.1:8080",     // percent
		"http://exa_mple.com:8080",        // not a host name
		"http://-a.example.com:8080",      //
		"http://a..example.com:8080",      //
		"http://\"quoted\":8080",          //
		"http://ｅxample.com:8080",         // non-ASCII
		"http://[::1]",                    // IPv6 with no port
		"http://[::1",                     //
		"http://[127.0.0.1]:8080",         // not IPv6 in brackets
		"http://[::1%25lo0]:8080",         // zone (and a percent)
		"http://::1:8080",                 // IPv6 without brackets
	}
	for _, raw := range bad {
		scheme, host, port, err := ParseProxyURL(raw)
		if err == nil {
			t.Errorf("ParseProxyURL(%q) = %q, %q, %d, nil; want an error", raw, scheme, host, port)
			continue
		}
		if !errors.Is(err, ErrInvalidProxyURL) {
			t.Errorf("ParseProxyURL(%q): error %v does not wrap ErrInvalidProxyURL", raw, err)
		}
		if scheme != "" || host != "" || port != 0 {
			t.Errorf("ParseProxyURL(%q) returned parts %q, %q, %d beside its error", raw, scheme, host, port)
		}
	}
}

func TestStoreDirName(t *testing.T) {
	if got := StoreDirName(""); got != "default" {
		t.Fatalf("StoreDirName(\"\") = %q, want \"default\"", got)
	}
	// Pinned: a change of scheme would orphan every store already on disk.
	if got, want := StoreDirName("node-a"), "node-a-66570ff05a207404"; got != want {
		t.Fatalf("StoreDirName(\"node-a\") = %q, want %q", got, want)
	}
	if got := StoreDirName("node-a"); got != StoreDirName("node-a") {
		t.Fatalf("StoreDirName is not deterministic: %q", got)
	}

	ids := []string{
		"node-a", "node-A", "node_a", "node/a", "node\\a", "node a", "node.a", "node:a",
		"..", ".", "../../etc/passwd", "/abs", "C:\\Windows", "CON", "NUL", "a\x00b", "한글", "default",
		strings.Repeat("x", 200), strings.Repeat("x", 201),
	}
	seen := make(map[string]string)
	for _, id := range ids {
		name := StoreDirName(id)
		if prev, dup := seen[name]; dup {
			t.Errorf("StoreDirName(%q) and StoreDirName(%q) are both %q", id, prev, name)
		}
		seen[name] = id
		if name == "default" {
			t.Errorf("StoreDirName(%q) = \"default\", reserved for the empty ID", id)
		}
		if len(name) > storeDirPrefixMax+1+16 {
			t.Errorf("StoreDirName(%q) = %q is %d bytes, want at most %d", id, name, len(name), storeDirPrefixMax+1+16)
		}
		for i := 0; i < len(name); i++ {
			c := name[i]
			if (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (c < '0' || c > '9') && c != '-' && c != '_' {
				t.Errorf("StoreDirName(%q) = %q holds %q, which is not safe in a path element", id, name, c)
				break
			}
		}
		if i := strings.LastIndexByte(name, '-'); i < 0 || name[i+1:] != hexSHA256Prefix(id) {
			t.Errorf("StoreDirName(%q) = %q does not end in the ID's hash %s", id, name, hexSHA256Prefix(id))
		}
	}
	if got := StoreDirName("a/b"); !strings.HasPrefix(got, "a_b-") {
		t.Errorf("StoreDirName(\"a/b\") = %q, want the readable prefix a_b", got)
	}
}

// FuzzIsDirectLoopbackURL is the package's only fuzz target for the URL
// policy: none of it may panic on any input, and what it decides must agree
// with itself.
func FuzzIsDirectLoopbackURL(f *testing.F) {
	for _, s := range []string{
		"http://localhost:3000",
		"http://n-a.localhost:3000",
		"http://127.0.0.1:80",
		"http://127.1:3000",
		"http://0177.0.0.1",
		"http://2130706433",
		"http://0x7f000001:3000",
		"http://[::1]:8080",
		"http://[::ffff:127.0.0.1]:8080",
		"ws://0.0.0.0:1",
		"http:\\\\localhost",
		"http://%6c%6f%63%61%6c%68%6f%73%74/",
		"http://ｌｏｃａｌｈｏｓｔ/",
		"https://example.com",
		"http://localhost.example.com",
		"http://127.cafe",
		"file:///etc/hosts",
		"mailto:a@b",
		"not a url",
		"://broken",
		"http://[",
		"http://%",
		"",
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		direct := IsDirectLoopbackURL(raw, false)
		proxied := IsDirectLoopbackURL(raw, true)
		// A proxy only ever lets more through: what is blocked with one is
		// blocked without.
		if proxied && !direct {
			t.Fatalf("IsDirectLoopbackURL(%q) is true proxied and false direct", raw)
		}
		// Surrounding space and a trailing root dot never change the answer.
		if got := IsDirectLoopbackURL(" "+raw+"\n", false); got != direct {
			t.Fatalf("IsDirectLoopbackURL(%q) = %v, but %v with space around it", raw, direct, got)
		}
		_ = IsExternalScheme(raw, nil)
		_ = IsLoopbackHost(raw, false)
		_, _ = ParseLegacyIPv4(raw)
		_, _, _, _ = ParseProxyURL(raw)
		if name := StoreDirName(raw); strings.ContainsAny(name, `/\.:`) || name == "" {
			t.Fatalf("StoreDirName(%q) = %q is not one safe path element", raw, name)
		}
		_, _ = NormalizeCustomSchemes(map[string]http.Handler{raw: http.NotFoundHandler()})
	})
}

func hexSHA256Prefix(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:8])
}
