package webview

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestDirectLoopbackHostDetection(t *testing.T) {
	blocked := []string{
		"localhost",
		"LOCALHOST",
		"localhost.",
		"127.0.0.1",
		"127.1",
		"127.0.1",
		"127.255.255.254",
		"0177.0.0.1",
		"2130706433",
		"0x7f000001",
		"0x7f.0.0.1",
		"0.0.0.0",
		"0",
		"0.0",
		"::1",
		"[::1]",
		"0:0:0:0:0:0:0:1",
		"[0:0:0:0:0:0:0:1]",
		"::",
		"[::]",
		"::ffff:127.0.0.1",
		"[::ffff:127.0.0.1]",
		"::ffff:7f00:1",
		"::ffff:0.0.0.0",
		"::1%lo0",
	}
	for _, h := range blocked {
		if !IsLoopbackHost(h, true) {
			t.Errorf("isDirectLoopbackHost(%q) = false, want true", h)
		}
	}

	allowed := []string{
		"n-nodea.localhost",
		"n-prod-1.localhost",
		"sub.localhost",
		"example.com",
		"192.168.1.10",
		"10.0.0.1",
		"8.8.8.8",
		"2001:db8::1",
		"128.0.0.1",
	}
	for _, h := range allowed {
		if IsLoopbackHost(h, true) {
			t.Errorf("isDirectLoopbackHost(%q) = true, want false", h)
		}
	}
}

func TestShouldBlockNavigation(t *testing.T) {
	custom := []string{"mako-artifact"}

	cases := []struct {
		name          string
		allowFile     bool
		blockLoopback bool
		url           string
		wantBlock     bool
	}{
		{"synthetic node authority allowed", false, true, "http://n-nodea.localhost:3000/app", false},
		{"synthetic node ws allowed", false, true, "ws://n-nodea.localhost:3000/hmr", false},
		{"literal localhost blocked", false, true, "http://localhost:3000/", true},
		{"trailing dot localhost blocked", false, true, "https://localhost.:8443/", true},
		{"decimal ip loopback blocked", false, true, "http://2130706433:3000/", true},
		{"hex ip loopback blocked", false, true, "http://0x7f000001:3000/", true},
		{"octal ip loopback blocked", false, true, "http://0177.0.0.1:3000/", true},
		{"ipv6 loopback blocked", false, true, "http://[::1]:3000/", true},
		{"ipv4 mapped ipv6 loopback blocked", false, true, "http://[::ffff:127.0.0.1]:3000/", true},
		{"ws literal localhost blocked", false, true, "ws://localhost:3000/ws", true},
		{"literal localhost allowed when disabled", false, false, "http://localhost:3000/", false},
		{"file blocked by default", false, true, "file:///etc/passwd", true},
		{"file allowed when enabled", true, true, "file:///tmp/preview.html", false},
		{"custom scheme allowed", false, true, "mako-artifact://view/index.html", false},
		{"external https allowed", false, true, "https://docs.example.com/", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, _ := shouldBlockNavigation(tc.allowFile, tc.blockLoopback, true, tc.url)
			if got != tc.wantBlock {
				t.Errorf("shouldBlockNavigation(%q) = %v, want %v", tc.url, got, tc.wantBlock)
			}
		})
	}

	if IsExternalScheme("mako-artifact://x", linuxSchemes(custom)) {
		t.Error("registered custom scheme should not be flagged external")
	}
	if !IsExternalScheme("mailto:dev@example.com", linuxSchemes(custom)) {
		t.Error("mailto: should be flagged external")
	}
	if IsExternalScheme("https://example.com", linuxSchemes(custom)) {
		t.Error("https: should not be flagged external")
	}
}

func TestProxyOnlyAuthPolicy(t *testing.T) {
	proxyURL := "http://127.0.0.1:18080"

	// Valid proxy challenge matching host & port.
	if !shouldRespondToProxyAuth(proxyURL, "mako-user", true, "127.0.0.1", 18080, 0) {
		t.Fatal("expected valid proxy auth challenge to be accepted")
	}

	// Origin 401 challenge MUST NEVER receive proxy credentials, even on same host/port!
	if shouldRespondToProxyAuth(proxyURL, "mako-user", false, "127.0.0.1", 18080, 0) {
		t.Fatal("origin 401 challenge must NEVER receive proxy credentials")
	}

	// Mismatched host or port MUST be rejected.
	if shouldRespondToProxyAuth(proxyURL, "mako-user", true, "127.0.0.1", 9999, 0) {
		t.Fatal("mismatched port must be rejected")
	}
	if shouldRespondToProxyAuth(proxyURL, "mako-user", true, "evil.example", 18080, 0) {
		t.Fatal("mismatched host must be rejected")
	}

	// Retry cap prevents infinite 407 loops.
	if shouldRespondToProxyAuth(proxyURL, "mako-user", true, "127.0.0.1", 18080, maxProxyAuthRetries) {
		t.Fatal("exceeded retry cap must be rejected")
	}

	// Missing credentials or URL.
	if shouldRespondToProxyAuth("", "mako-user", true, "127.0.0.1", 18080, 0) {
		t.Fatal("empty proxyURL must be rejected")
	}
	if shouldRespondToProxyAuth(proxyURL, "", true, "127.0.0.1", 18080, 0) {
		t.Fatal("empty proxyUser must be rejected")
	}
}

func TestSanitizeStoreDirsAndFormatNegotiation(t *testing.T) {
	root := filepath.Join(t.TempDir(), "profiles")
	dataDir, cacheDir := sanitizeStoreDirs(root, "../../evil/store:1")
	if !strings.HasPrefix(dataDir, root+string(filepath.Separator)) || !strings.HasPrefix(cacheDir, root+string(filepath.Separator)) {
		t.Fatalf("store dirs escaped root: data=%q cache=%q root=%q", dataDir, cacheDir, root)
	}

	info := VulkanDRMInfo{
		Available: true,
		Formats:   []uint32{DRMFormatXBGR8888, DRMFormatARGB8888},
		Modifiers: map[uint32][]uint64{
			DRMFormatARGB8888: {DRMFormatModLinear, 0x0100000000000001},
		},
	}
	fmt4cc, mods, ok := negotiatePreferredDMABufFormat(info)
	if !ok || fmt4cc != DRMFormatARGB8888 || len(mods) != 2 {
		t.Fatalf("negotiatePreferredDMABufFormat = (0x%x, %v, %v)", fmt4cc, mods, ok)
	}

	if _, _, ok := negotiatePreferredDMABufFormat(VulkanDRMInfo{Available: false}); ok {
		t.Fatal("expected unavailable DRMInfo to return ok=false")
	}
}

func TestLinuxPolicy(t *testing.T) {
	if StoreDirName("a:b") == StoreDirName("a/b") {
		t.Fatal("collision")
	}
	for _, proxy := range []string{"", "http://proxy:8080"} {
		c := IPCCreateView{ProxyURL: proxy, Restricted: true, AllowFileURLs: true}
		for u, want := range map[string]bool{"http://x.localhost": proxy == "", "http://0.1.2.3": true, "file:///tmp": true} {
			if got, _ := c.block(u); got != want {
				t.Errorf("%s proxy %q blocked=%v", u, proxy, got)
			}
		}
	}
}
