package webview

import (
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
		{"different_proxy", func(c *Config) { c.ProxyURL = "http://127.0.0.1:18081" }},
		{"no_proxy", func(c *Config) { c.ProxyURL = "" }},
		{"restricted", func(c *Config) { c.Restricted = true }},
		{"disable_webrtc", func(c *Config) { c.DisableWebRTC = true }},
		{"allow_file_urls", func(c *Config) { c.AllowFileURLs = true }},
		{"custom_scheme", func(c *Config) {
			c.CustomSchemes = map[string]http.Handler{
				"mako-artifact": http.NotFoundHandler(),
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

	// Restricted implies WebRTC non-proxied UDP hardening even if DisableWebRTC is false.
	rArgs, err := buildWebView2BrowserArgs(Config{Restricted: true})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rArgs, "--force-webrtc-ip-handling-policy=disable_non_proxied_udp") {
		t.Errorf("Restricted args %q missing WebRTC hardening flag", rArgs)
	}

	// Malformed or injection-attempting ProxyURLs must fail closed.
	for _, bad := range []string{
		"http://127.0.0.1:8080 --disable-web-security",
		`http://127.0.0.1:8080"`,
		"javascript:alert(1)",
		"http://127.0.0.1:99999",
		"http://127.0.0.1:8080/path",
	} {
		if _, err := buildWebView2BrowserArgs(Config{ProxyURL: bad}); err == nil {
			t.Errorf("expected error for invalid ProxyURL %q", bad)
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
		pid, ok := parseEphemeralUDFName(filepath.Base(d))
		if !ok || pid != os.Getpid() {
			t.Fatalf("ephemeral dir %q failed parse: pid=%d ok=%v", d, pid, ok)
		}
	}

	// Create fixtures inside a clean sweep root: dead PID, live PID, self PID,
	// unrelated directory, and a symlink pointing outside.
	sweepRoot := t.TempDir()
	deadDir := filepath.Join(sweepRoot, "mako-wv2-ephemeral-10001-deadbeef01020304")
	liveDir := filepath.Join(sweepRoot, "mako-wv2-ephemeral-10002-abcdef0123456789")
	selfDir := filepath.Join(sweepRoot, "mako-wv2-ephemeral-10003-1122334455667788")
	otherDir := filepath.Join(sweepRoot, "keep-me-not-ephemeral")
	badNameDir := filepath.Join(sweepRoot, "mako-wv2-ephemeral-notpid-11223344")
	targetDir := t.TempDir()
	symlinkDir := filepath.Join(sweepRoot, "mako-wv2-ephemeral-10004-deadbeef99887766")

	for _, d := range []string{deadDir, liveDir, selfDir, otherDir, badNameDir} {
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
	if len(removed) != 1 || removed[0] != deadDir {
		t.Fatalf("removed = %v, want [%s]", removed, deadDir)
	}

	if _, err := os.Stat(deadDir); !os.IsNotExist(err) {
		t.Errorf("deadDir still exists after sweep")
	}
	for _, keep := range []string{liveDir, selfDir, otherDir, badNameDir, targetDir} {
		if _, err := os.Stat(keep); err != nil {
			t.Errorf("directory %q was unexpectedly removed: %v", keep, err)
		}
	}
}

func FuzzParseEphemeralUDFName(f *testing.F) {
	for _, s := range []string{
		"mako-wv2-ephemeral-1234-0123456789abcdef",
		"mako-wv2-ephemeral-0-01234567",
		"mako-wv2-ephemeral--01234567",
		"mako-wv2-ephemeral-123-short",
		"mako-wv2-ephemeral-123-GGGGGGGG",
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
