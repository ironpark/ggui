package webview

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUDFIsolationDeterminismAndDistinctness(t *testing.T) {
	baseDir := t.TempDir()
	base := Config{
		StoreID:             "node-a",
		DataDir:             baseDir,
		ProxyURL:            "http://127.0.0.1:18080",
		ProxyUser:           "u1",
		ProxyPass:           "super-secret-pass-1",
		Restricted:          false,
		DisableWebRTC:       false,
		BlockDirectLoopback: true,
	}

	d1, err := resolveUserDataFolder(base)
	if err != nil {
		t.Fatalf("resolveUserDataFolder(base): %v", err)
	}
	d2, err := resolveUserDataFolder(base)
	if err != nil {
		t.Fatalf("resolveUserDataFolder(base again): %v", err)
	}
	if d1 != d2 {
		t.Fatalf("persistent UDF not deterministic: %q != %q", d1, d2)
	}
	if strings.Contains(d1, "super-secret-pass") {
		t.Fatalf("UDF path leaked ProxyPass: %q", d1)
	}

	// Rotating proxy credentials for the same (StoreID, ProxyURL, policy) keeps the same UDF.
	sameCredsRotated := base
	sameCredsRotated.ProxyUser = "u2"
	sameCredsRotated.ProxyPass = "different-secret-2"
	dCreds, err := resolveUserDataFolder(sameCredsRotated)
	if err != nil {
		t.Fatal(err)
	}
	if dCreds != d1 {
		t.Errorf("credential rotation changed UDF: %q vs %q", dCreds, d1)
	}

	// Distinct (StoreID, ProxyURL, Restricted, DisableWebRTC, CustomSchemes) MUST map to distinct UDFs.
	variants := []struct {
		name string
		mod  func(*Config)
	}{
		{"different_store", func(c *Config) { c.StoreID = "node-b" }},
		{"slash_vs_underscore", func(c *Config) { c.StoreID = "node/a" }},
		{"different_proxy", func(c *Config) { c.ProxyURL = "http://127.0.0.1:18081" }},
		{"no_proxy", func(c *Config) { c.ProxyURL = "" }},
		{"restricted", func(c *Config) { c.Restricted = true }},
		{"disable_webrtc", func(c *Config) { c.DisableWebRTC = true }},
		{"allow_file_urls", func(c *Config) { c.AllowFileURLs = true }},
		{"custom_scheme", func(c *Config) {
			c.CustomSchemes = map[string]http.Handler{
				"app-artifact": http.NotFoundHandler(),
			}
		}},
	}

	seen := map[string]string{d1: "base"}
	for _, v := range variants {
		c := base
		v.mod(&c)
		dir, err := resolveUserDataFolder(c)
		if err != nil {
			t.Fatalf("%s: %v", v.name, err)
		}
		if prev, dup := seen[dir]; dup {
			t.Errorf("variant %q collided with %q at UDF %q", v.name, prev, dir)
		}
		seen[dir] = v.name
	}
}

func TestBuildWebView2BrowserArgs(t *testing.T) {
	args, err := buildWebView2BrowserArgs(Config{
		ProxyURL:      "http://127.0.0.1:18080",
		DisableWebRTC: true,
	})
	if err != nil {
		t.Fatalf("buildWebView2BrowserArgs: %v", err)
	}
	for _, want := range []string{
		"--proxy-server=http://127.0.0.1:18080",
		"--proxy-bypass-list=<-loopback>",
		"--force-webrtc-ip-handling-policy=disable_non_proxied_udp",
	} {
		if !strings.Contains(args, want) {
			t.Errorf("args %q missing %q", args, want)
		}
	}

	// IPv6 proxy and socks5h normalization.
	v6Args, err := buildWebView2BrowserArgs(Config{ProxyURL: "socks5h://[::1]:1080"})
	if err != nil {
		t.Fatalf("ipv6 socks5h proxy failed: %v", err)
	}
	if !strings.Contains(v6Args, "--proxy-server=socks5://[::1]:1080") {
		t.Errorf("unexpected ipv6 socks5h args: %q", v6Args)
	}

	// Restricted implies WebRTC non-proxied UDP hardening even if DisableWebRTC is false.
	rArgs, err := buildWebView2BrowserArgs(Config{Restricted: true})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rArgs, "--force-webrtc-ip-handling-policy=disable_non_proxied_udp") {
		t.Errorf("Restricted args %q missing WebRTC hardening flag", rArgs)
	}

	// Malformed, userinfo, delimiter, or injection-attempting ProxyURLs must fail closed.
	for _, bad := range []string{
		"http://127.0.0.1:8080 --disable-web-security",
		`http://127.0.0.1:8080"`,
		"http://user:pass@127.0.0.1:8080",
		"http://127.0.0.1:8080,direct://",
		"http://http=127.0.0.1:8080",
		`http://127.0.0.1\evil:8080`,
		"http://127.0.0.1%20:8080",
		"http://127.0.0.1",
		"http://127.0.0.1:0",
		"javascript:alert(1)",
		"http://127.0.0.1:99999",
		"http://127.0.0.1:8080/path",
	} {
		if _, err := buildWebView2BrowserArgs(Config{ProxyURL: bad}); !errors.Is(err, ErrInvalidProxyURL) {
			t.Errorf("ProxyURL %q: err = %v, want ErrInvalidProxyURL", bad, err)
		}
	}
}

func TestEphemeralUDFLifecycleAndDeadPIDSweep(t *testing.T) {
	root := t.TempDir()
	cfg := Config{
		StoreID:   "agent-verify-1",
		Ephemeral: true,
		DataDir:   root,
	}

	e1, err := resolveUserDataFolder(cfg)
	if err != nil {
		t.Fatalf("resolveUserDataFolder(ephemeral 1): %v", err)
	}
	e2, err := resolveUserDataFolder(cfg)
	if err != nil {
		t.Fatalf("resolveUserDataFolder(ephemeral 2): %v", err)
	}
	if e1 == e2 {
		t.Fatalf("ephemeral UDFs must be unique, got same %q", e1)
	}
	for _, d := range []string{e1, e2} {
		base := filepath.Base(d)
		if !strings.HasPrefix(base, ephemeralUDFPrefix) {
			t.Fatalf("ephemeral dir %q missing prefix %q", base, ephemeralUDFPrefix)
		}
		pid, ok := parseEphemeralUDFName(base)
		if !ok || pid != os.Getpid() {
			t.Fatalf("ephemeral dir %q failed parse: pid=%d ok=%v", d, pid, ok)
		}
	}

	// Create fixtures inside a clean sweep root: current prefix dead PID,
	// legacy prefix dead PID, live PID, self PID, unrelated directory, and symlink.
	sweepRoot := t.TempDir()
	deadDir := filepath.Join(sweepRoot, "ggui-wv2-ephemeral-10001-deadbeef01020304")
	legacyDeadDir := filepath.Join(sweepRoot, "mako-wv2-ephemeral-10005-deadbeef01020305")
	liveDir := filepath.Join(sweepRoot, "ggui-wv2-ephemeral-10002-abcdef0123456789")
	selfDir := filepath.Join(sweepRoot, "ggui-wv2-ephemeral-10003-1122334455667788")
	otherDir := filepath.Join(sweepRoot, "keep-me-not-ephemeral")
	badNameDir := filepath.Join(sweepRoot, "ggui-wv2-ephemeral-notpid-11223344")
	targetDir := t.TempDir()
	symlinkDir := filepath.Join(sweepRoot, "ggui-wv2-ephemeral-10004-deadbeef99887766")

	for _, d := range []string{deadDir, legacyDeadDir, liveDir, selfDir, otherDir, badNameDir} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(d, "sentinel"), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(targetDir, symlinkDir); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}

	removed, err := sweepStaleEphemeralUDFs(sweepRoot, 10003, func(pid int) bool {
		return pid == 10002
	})
	if err != nil {
		t.Fatalf("sweepStaleEphemeralUDFs: %v", err)
	}
	if len(removed) != 2 {
		t.Fatalf("removed = %v, want 2 dirs (%s, %s)", removed, deadDir, legacyDeadDir)
	}

	for _, gone := range []string{deadDir, legacyDeadDir} {
		if _, err := os.Stat(gone); !os.IsNotExist(err) {
			t.Errorf("dead dir %q still exists after sweep", gone)
		}
	}
	for _, keep := range []string{liveDir, selfDir, otherDir, badNameDir, targetDir} {
		if _, err := os.Stat(keep); err != nil {
			t.Errorf("directory %q was unexpectedly removed: %v", keep, err)
		}
	}
}

func FuzzParseEphemeralUDFName(f *testing.F) {
	for _, s := range []string{
		"ggui-wv2-ephemeral-1234-0123456789abcdef",
		"mako-wv2-ephemeral-1234-0123456789abcdef",
		"ggui-wv2-ephemeral-0-01234567",
		"ggui-wv2-ephemeral--01234567",
		"ggui-wv2-ephemeral-123-short",
		"ggui-wv2-ephemeral-123-GGGGGGGG",
		"other-dir",
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, name string) {
		pid, ok := parseEphemeralUDFName(name)
		if ok && pid <= 0 {
			t.Fatalf("accepted non-positive pid %d for %q", pid, name)
		}
	})
}
