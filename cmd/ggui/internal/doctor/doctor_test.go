package doctor

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/ironpark/ggui/cmd/ggui/internal/config"
	"github.com/ironpark/ggui/cmd/ggui/internal/project"
)

// Away from a Mac a build of ggui without rcodesign does not sign, which
// matters only when ggui.toml asks for a signature.
func TestCheckSigningElsewhere(t *testing.T) {
	cannot := errors.New("this build of ggui cannot sign")
	m := config.Defaults().MacOS
	r := &Report{}
	checkSigningElsewhere(r, m, nil, cannot)
	m.SigningIdentity = "Developer ID Application"
	checkSigningElsewhere(r, m, nil, cannot)
	if len(r.Checks) != 2 || r.Checks[0].Status != OK || r.Checks[1].Status != Fail || !strings.Contains(r.Checks[1].Detail, cannot.Error()) {
		t.Errorf("checks = %v", r.Checks)
	}
}

// A build with rcodesign signs with a certificate and notarizes with an
// API key; a keychain identity, or notarizing without a key, fails.
func TestCheckSigningElsewhereWithRcodesign(t *testing.T) {
	statuses := func(r *Report) map[string]Status {
		s := map[string]Status{}
		for _, c := range r.Checks {
			s[c.Name] = c.Status
		}
		return s
	}
	m := config.Defaults().MacOS
	t.Setenv(m.P12Base64Env, "")
	r := &Report{}
	checkSigningElsewhere(r, m, nil, nil)
	if got := statuses(r); len(got) != 1 || got["macOS signing"] != OK {
		t.Errorf("ad hoc: %v", r.Checks)
	}

	m.SigningIdentity = "Developer ID Application"
	m.Notarize = true
	r = &Report{}
	checkSigningElsewhere(r, m, nil, nil)
	if got := statuses(r); got["signing identity"] != Fail || got["notarization"] != Fail {
		t.Errorf("a keychain identity, notarizing without a key: %v", r.Checks)
	}

	t.Setenv(m.P12Base64Env, "AAAA")
	t.Setenv(m.P12PasswordEnv, "secret")
	m.Notary.APIKeyFile = filepath.Join(t.TempDir(), "key.json")
	if err := os.WriteFile(m.Notary.APIKeyFile, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	r = &Report{}
	checkSigningElsewhere(r, m, nil, nil)
	if got := statuses(r); got["certificate"] != OK || got["notarization"] != OK || got["signing identity"] != "" {
		t.Errorf("a certificate and an API key: %v", r.Checks)
	}
}

func TestCompareVersions(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		want int
	}{
		{"1.27.3", "1.27.0", 1},
		{"1.27", "1.27.0", 0},
		{"1.26.9", "1.27.0", -1},
		{"1.27rc1", "1.27", 0},
		{"13.0", "13.0", 0},
		{"12.7.1", "13.0", -1},
	} {
		if got := compareVersions(tc.a, tc.b); got != tc.want {
			t.Errorf("compareVersions(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestCheckIcon(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, w, h int) string {
		p := filepath.Join(dir, name)
		var buf bytes.Buffer
		png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, w, h)))
		os.WriteFile(p, buf.Bytes(), 0o644)
		return p
	}
	for _, tc := range []struct {
		path string
		want Status
	}{
		{write("big.png", 1024, 1024), OK},
		{write("small.png", 256, 256), Warn},
		{write("tiny.png", 128, 128), Warn},
		{write("wide.png", 200, 100), Fail},
		{filepath.Join(dir, "missing.png"), Fail},
		{filepath.Join(dir, "missing.svg"), Fail},
		// The build draws an SVG; the doctor does not compile anything.
		{func() string {
			p := filepath.Join(dir, "icon.svg")
			os.WriteFile(p, []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1 1"/>`), 0o644)
			return p
		}(), OK},
	} {
		r := &Report{}
		checkIcon(r, tc.path)
		if got := r.Checks[0].Status; got != tc.want {
			t.Errorf("%s: %s (%s), want %s", filepath.Base(tc.path), got, r.Checks[0].Detail, tc.want)
		}
	}
}

// What a Windows build takes from ggui.toml that macOS does not check: a
// version in 16-bit parts, a name a file can have, a manifest that parses.
func TestCheckWindowsBuild(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "good.manifest"), []byte(`<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0"/>`), 0o644)
	os.WriteFile(filepath.Join(dir, "bad.manifest"), []byte(`<assembly`), 0o644)
	for _, tc := range []struct {
		name, src string
		want      Status
	}{
		{"defaults", "", OK},
		{"own manifest", "[windows]\nmanifest = \"good.manifest\"\nconsole = true\n", OK},
		{"date version", "[app]\nversion = \"20261118\"\n", Fail},
		{"name with a colon", "[app]\nname = \"Notes: Pro\"\n", Fail},
		{"broken manifest", "[windows]\nmanifest = \"bad.manifest\"\n", Fail},
		{"missing manifest", "[windows]\nmanifest = \"none.manifest\"\n", Fail},
	} {
		cfg, err := config.Parse("ggui.toml", []byte(tc.src))
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		r := &Report{}
		checkWindowsBuild(r, &project.Project{Root: dir, File: filepath.Join(dir, "ggui.toml"), Config: cfg})
		if len(r.Checks) != 1 || r.Checks[0].Status != tc.want {
			t.Errorf("%s: %+v, want %s", tc.name, r.Checks, tc.want)
		}
	}
}

// The Linux line names what a build makes, and warns of an ID, and for
// packages a maintainer and license, left unset.
func TestCheckLinuxBuild(t *testing.T) {
	for _, tc := range []struct {
		name, src string
		want      Status
		detail    string
	}{
		{"defaults", "", Warn, "the main package's name, version 0.1.0, a desktop entry named for an ID made from the import path; the install tree and tar"},
		{"tarball", "[app]\nname = \"Hello World\"\nid = \"com.example.hello\"\n", OK, "hello-world, version 0.1.0, desktop entry com.example.hello.desktop; the install tree and tar"},
		{"packages", "[app]\nid = \"com.example.hello\"\n[linux]\nformats = [\"deb\"]\n", Warn, "linux.maintainer"},
		{"shippable", "[app]\nid = \"com.example.hello\"\n[linux]\nformats = [\"deb\", \"rpm\"]\nmaintainer = \"J <j@example.com>\"\nlicense = \"MIT\"\n", OK, "deb, rpm"},
	} {
		cfg, err := config.Parse("ggui.toml", []byte(tc.src))
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		r := &Report{}
		checkLinuxBuild(r, &project.Project{Config: cfg})
		if len(r.Checks) != 1 || r.Checks[0].Status != tc.want || !strings.Contains(r.Checks[0].Detail+r.Checks[0].Fix, tc.detail) {
			t.Errorf("%s: %+v, want %s with %q", tc.name, r.Checks, tc.want, tc.detail)
		}
	}
}

func TestReportOutput(t *testing.T) {
	r := &Report{}
	r.ok("go", "go1.27.3")
	r.warn("wasm-opt", "not on PATH", "brew install binaryen")
	var text bytes.Buffer
	r.Print(&text)
	if !strings.Contains(text.String(), "warn  wasm-opt  not on PATH") || !strings.Contains(text.String(), "→ brew install binaryen") {
		t.Errorf("text report:\n%s", text.String())
	}
	if r.Failed() {
		t.Error("a warning counted as a failure")
	}
	r.fail("display", "none", "")
	var js bytes.Buffer
	r.PrintJSON(&js)
	var got struct {
		OK     bool
		Checks []Check
	}
	if err := json.Unmarshal(js.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.OK || len(got.Checks) != 3 || got.Checks[2].Status != Fail {
		t.Errorf("JSON report = %+v", got)
	}
}

// Translations are checked only in a project with catalogs, and what is
// wrong with them is a warning: the app still runs.
func TestCheckTranslations(t *testing.T) {
	dir := t.TempDir()
	r := &Report{}
	checkTranslations(t.Context(), r, dir, config.I18n{})
	if len(r.Checks) != 0 {
		t.Errorf("a project without catalogs: %+v", r.Checks)
	}
	src := "package main\nimport \"github.com/ironpark/ggui/i18n\"\nvar _ = i18n.T(\"Hello\")\n"
	os.WriteFile(filepath.Join(dir, "main.go"), []byte(src), 0o644)
	os.MkdirAll(filepath.Join(dir, "locales"), 0o755)
	os.WriteFile(filepath.Join(dir, "locales", "ko.json"), []byte(`{"lang": "ko", "messages": {"Hello": "안녕"}}`), 0o644)
	checkTranslations(t.Context(), r, dir, config.I18n{})
	os.WriteFile(filepath.Join(dir, "locales", "ja.json"), []byte(`{"lang": "ja"}`), 0o644)
	checkTranslations(t.Context(), r, dir, config.I18n{})
	if len(r.Checks) != 2 || r.Checks[0].Status != OK || r.Checks[1].Status != Warn || r.Checks[1].Detail != "ja: 1 error" {
		t.Errorf("checks = %+v", r.Checks)
	}
}

func checkStatuses(r *Report) map[string]Check {
	out := map[string]Check{}
	for _, c := range r.Checks {
		out[c.Name] = c
	}
	return out
}

func TestCheckUnixDisplay(t *testing.T) {
	rtDir := t.TempDir()
	sock := filepath.Join(rtDir, "wayland-0")
	if err := os.WriteFile(sock, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	absSock := filepath.Join(t.TempDir(), "custom-wayland")
	if err := os.WriteFile(absSock, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name       string
		env        unixDisplayEnv
		wantStatus Status
		wantSubstr string
		wantWL     bool
		wantPureWL bool
	}{
		{
			name:       "pure wayland with live socket",
			env:        unixDisplayEnv{waylandDisplay: "wayland-0", xdgRuntimeDir: rtDir},
			wantStatus: OK,
			wantSubstr: "native Wayland",
			wantWL:     true,
			wantPureWL: true,
		},
		{
			name:       "pure wayland with absolute socket path",
			env:        unixDisplayEnv{waylandDisplay: absSock},
			wantStatus: OK,
			wantSubstr: absSock,
			wantWL:     true,
			wantPureWL: true,
		},
		{
			name:       "pure wayland with WAYLAND_SOCKET",
			env:        unixDisplayEnv{waylandSocket: "3"},
			wantStatus: OK,
			wantSubstr: "WAYLAND_SOCKET=3",
			wantWL:     true,
			wantPureWL: true,
		},
		{
			name:       "pure wayland with stale socket",
			env:        unixDisplayEnv{waylandDisplay: "wayland-99", xdgRuntimeDir: rtDir},
			wantStatus: Warn,
			wantSubstr: "stale",
			wantWL:     true,
			wantPureWL: true,
		},
		{
			name:       "hybrid session auto defaults to X11",
			env:        unixDisplayEnv{display: ":0", waylandDisplay: "wayland-0", xdgRuntimeDir: rtDir},
			wantStatus: OK,
			wantSubstr: "GGWD_PLATFORM=wayland",
			wantWL:     false,
			wantPureWL: false,
		},
		{
			name:       "hybrid session forced wayland",
			env:        unixDisplayEnv{display: ":0", waylandDisplay: "wayland-0", xdgRuntimeDir: rtDir, ggwdPlatform: "wayland"},
			wantStatus: OK,
			wantSubstr: "GGWD_PLATFORM=wayland forces Wayland",
			wantWL:     true,
			wantPureWL: false,
		},
		{
			name:       "hybrid session forced x11",
			env:        unixDisplayEnv{display: ":0", waylandDisplay: "wayland-0", xdgRuntimeDir: rtDir, ggwdPlatform: "x11"},
			wantStatus: OK,
			wantSubstr: "GGWD_PLATFORM=x11 forces X11",
			wantWL:     false,
			wantPureWL: false,
		},
		{
			name:       "x11 only",
			env:        unixDisplayEnv{display: ":0"},
			wantStatus: OK,
			wantSubstr: "X11 display :0",
			wantWL:     false,
			wantPureWL: false,
		},
		{
			name:       "no display",
			env:        unixDisplayEnv{},
			wantStatus: Fail,
			wantSubstr: "WAYLAND_SOCKET",
		},
		{
			name:       "forced wayland without wayland env",
			env:        unixDisplayEnv{display: ":0", ggwdPlatform: "wayland"},
			wantStatus: Fail,
			wantSubstr: "GGWD_PLATFORM=wayland",
			wantWL:     true,
		},
		{
			name:       "unknown GGWD_PLATFORM",
			env:        unixDisplayEnv{display: ":0", ggwdPlatform: "mir"},
			wantStatus: Fail,
			wantSubstr: `unknown GGWD_PLATFORM "mir"`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := &Report{}
			sess := checkUnixDisplay(r, tc.env, os.Stat)
			if len(r.Checks) != 1 {
				t.Fatalf("got %d checks (%+v), want 1", len(r.Checks), r.Checks)
			}
			c := r.Checks[0]
			if c.Status != tc.wantStatus || !strings.Contains(c.Detail, tc.wantSubstr) {
				t.Errorf("check = %+v; want status %s containing %q", c, tc.wantStatus, tc.wantSubstr)
			}
			if sess.waylandActive != tc.wantWL || sess.pureWayland != tc.wantPureWL {
				t.Errorf("sess = %+v; want waylandActive=%v pureWayland=%v", sess, tc.wantWL, tc.wantPureWL)
			}
		})
	}
}

func TestCheckRequiredLibrariesUnixModes(t *testing.T) {
	makeLibs := func(names ...string) *libIndex {
		cache := map[string]string{}
		for _, n := range names {
			cache[n] = "/usr/lib/" + n
		}
		return &libIndex{cache: cache}
	}

	t.Run("pure wayland without libX11 warns libX11 and passes with libOpenGL", func(t *testing.T) {
		libs := makeLibs(
			"libwayland-client.so.0", "libxkbcommon.so.0", "libwayland-egl.so.1", "libwayland-cursor.so.0",
			"libOpenGL.so.0", "libEGL.so.1",
		)
		r := &Report{}
		checkRequiredLibraries(r, libs, false, unixSession{hasWayland: true, waylandActive: true, pureWayland: true})
		got := checkStatuses(r)
		if got["libX11"].Status != Warn {
			t.Errorf("libX11 = %+v, want Warn", got["libX11"])
		}
		if got["Wayland"].Status != OK {
			t.Errorf("Wayland = %+v, want OK", got["Wayland"])
		}
		if got["OpenGL"].Status != OK || !strings.Contains(got["OpenGL"].Detail, "libOpenGL.so.0") {
			t.Errorf("OpenGL = %+v, want OK with libOpenGL.so.0", got["OpenGL"])
		}
		if got["context"].Status != OK {
			t.Errorf("context = %+v, want OK", got["context"])
		}
		if r.Failed() {
			t.Errorf("pure wayland report unexpectedly failed: %+v", r.Checks)
		}
	})

	t.Run("x11 only without wayland libraries warns Wayland", func(t *testing.T) {
		libs := makeLibs("libX11.so.6", "libGL.so.1", "libGLX.so.0")
		r := &Report{}
		checkRequiredLibraries(r, libs, false, unixSession{hasX11: true, x11Active: true})
		got := checkStatuses(r)
		if got["libX11"].Status != OK {
			t.Errorf("libX11 = %+v, want OK", got["libX11"])
		}
		if got["Wayland"].Status != Warn {
			t.Errorf("Wayland = %+v, want Warn", got["Wayland"])
		}
		if r.Failed() {
			t.Errorf("x11-only report unexpectedly failed: %+v", r.Checks)
		}
	})

	t.Run("neither x11 nor wayland libraries fails", func(t *testing.T) {
		libs := makeLibs("libGL.so.1", "libEGL.so.1")
		r := &Report{}
		checkRequiredLibraries(r, libs, false, unixSession{hasX11: true, x11Active: true})
		got := checkStatuses(r)
		if got["libX11"].Status != Fail || got["Wayland"].Status != Fail {
			t.Errorf("expected both libX11 and Wayland Fail, got %+v", got)
		}
	})

	t.Run("hybrid session with all libraries passes", func(t *testing.T) {
		libs := makeLibs(
			"libX11.so.6",
			"libwayland-client.so.0", "libxkbcommon.so.0", "libwayland-egl.so.1", "libwayland-cursor.so.0",
			"libGL.so.1", "libGLX.so.0", "libEGL.so.1",
		)
		r := &Report{}
		checkRequiredLibraries(r, libs, false, unixSession{hasX11: true, hasWayland: true, x11Active: true})
		if r.Failed() {
			t.Errorf("hybrid report failed: %+v", r.Checks)
		}
		got := checkStatuses(r)
		if got["libX11"].Status != OK || got["Wayland"].Status != OK {
			t.Errorf("libX11=%+v Wayland=%+v", got["libX11"], got["Wayland"])
		}
	})

	t.Run("pure wayland with wantZZFX but no libvulkan fails when libwayland-egl is missing", func(t *testing.T) {
		libs := makeLibs(
			"libwayland-client.so.0", "libxkbcommon.so.0", "libwayland-cursor.so.0",
			"libOpenGL.so.0", "libEGL.so.1",
		)
		r := &Report{}
		hasVulkan := checkRequiredLibraries(r, libs, true, unixSession{hasWayland: true, waylandActive: true, pureWayland: true})
		if hasVulkan {
			t.Errorf("hasVulkan = true, want false")
		}
		got := checkStatuses(r)
		if got["Wayland"].Status != Fail || !strings.Contains(got["Wayland"].Detail, "libwayland-egl.so.1") {
			t.Errorf("Wayland = %+v, want Fail mentioning libwayland-egl.so.1", got["Wayland"])
		}
		if runtime.GOOS == "linux" && !strings.Contains(got["Wayland"].Fix, "libwayland-client libwayland-egl libwayland-cursor libxkbcommon") {
			t.Errorf("Wayland Fix = %q, want Fedora libwayland-* packages", got["Wayland"].Fix)
		}
		if !r.Failed() {
			t.Errorf("expected report to fail when libwayland-egl is missing on OpenGL fallback: %+v", r.Checks)
		}
	})

	t.Run("pure wayland with wantZZFX and libvulkan warns when libwayland-egl is missing", func(t *testing.T) {
		libs := makeLibs(
			"libwayland-client.so.0", "libxkbcommon.so.0", "libwayland-cursor.so.0",
			"libvulkan.so.1", "libOpenGL.so.0", "libEGL.so.1",
		)
		r := &Report{}
		hasVulkan := checkRequiredLibraries(r, libs, true, unixSession{hasWayland: true, waylandActive: true, pureWayland: true})
		if !hasVulkan {
			t.Errorf("hasVulkan = false, want true")
		}
		got := checkStatuses(r)
		if got["Wayland"].Status != Warn {
			t.Errorf("Wayland = %+v, want Warn", got["Wayland"])
		}
		if got["Vulkan"].Status != OK {
			t.Errorf("Vulkan = %+v, want OK", got["Vulkan"])
		}
		if r.Failed() {
			t.Errorf("pure wayland with Vulkan unexpectedly failed: %+v", r.Checks)
		}
	})

	t.Run("pure wayland without wantZZFX fails when libwayland-egl is missing", func(t *testing.T) {
		libs := makeLibs(
			"libwayland-client.so.0", "libxkbcommon.so.0", "libwayland-cursor.so.0",
			"libOpenGL.so.0", "libEGL.so.1",
		)
		r := &Report{}
		checkRequiredLibraries(r, libs, false, unixSession{hasWayland: true, waylandActive: true, pureWayland: true})
		got := checkStatuses(r)
		if got["Wayland"].Status != Fail || !strings.Contains(got["Wayland"].Detail, "libwayland-egl.so.1") {
			t.Errorf("Wayland = %+v, want Fail mentioning libwayland-egl.so.1", got["Wayland"])
		}
	})
}

func TestCheckGLVersionWaylandAndVulkan(t *testing.T) {
	noTools := func(string) (string, error) { return "", errors.New("not found") }
	noopRun := func(context.Context, string, ...string) string { return "" }

	t.Run("pure wayland uses eglinfo when present", func(t *testing.T) {
		look := func(name string) (string, error) {
			if name == "eglinfo" {
				return "/usr/bin/eglinfo", nil
			}
			return "", errors.New("not found")
		}
		runCmd := func(_ context.Context, _ string, _ ...string) string {
			return "Wayland platform:\n    OpenGL core profile version string: 4.6 (Core Profile) Mesa 24.0\n"
		}
		r := &Report{}
		checkGLVersionWith(t.Context(), r, unixSession{hasWayland: true, waylandActive: true, pureWayland: true}, false, false, look, runCmd)
		if len(r.Checks) != 1 || r.Checks[0].Status != OK {
			t.Fatalf("got %+v, want OK", r.Checks)
		}
	})

	t.Run("pure wayland without eglinfo or glxinfo warns instead of failing", func(t *testing.T) {
		r := &Report{}
		checkGLVersionWith(t.Context(), r, unixSession{hasWayland: true, waylandActive: true, pureWayland: true}, false, false, noTools, noopRun)
		if len(r.Checks) != 1 || r.Checks[0].Status != Warn || !strings.Contains(r.Checks[0].Detail, "eglinfo") {
			t.Fatalf("got %+v, want Warn mentioning eglinfo", r.Checks)
		}
	})

	t.Run("vulkan available without glxinfo/eglinfo is ok", func(t *testing.T) {
		r := &Report{}
		checkGLVersionWith(t.Context(), r, unixSession{hasWayland: true, waylandActive: true, pureWayland: true}, true, true, noTools, noopRun)
		if len(r.Checks) != 1 || r.Checks[0].Status != OK || !strings.Contains(r.Checks[0].Detail, "Vulkan") {
			t.Fatalf("got %+v, want OK mentioning Vulkan", r.Checks)
		}
	})
}

// A call that passes its message too few arguments is an error of ggui
// i18n check with every catalog complete, and doctor says so.
func TestCheckTranslationsCountsArguments(t *testing.T) {
	dir := t.TempDir()
	src := "package main\nimport \"github.com/ironpark/ggui/i18n\"\nvar _ = i18n.T(\"%d of %d\", 1)\n"
	os.WriteFile(filepath.Join(dir, "main.go"), []byte(src), 0o644)
	os.MkdirAll(filepath.Join(dir, "locales"), 0o755)
	os.WriteFile(filepath.Join(dir, "locales", "ko.json"), []byte(`{"lang": "ko", "messages": {"%d of %d": "%d / %d"}}`), 0o644)
	r := &Report{}
	checkTranslations(t.Context(), r, dir, config.I18n{})
	if len(r.Checks) != 1 || r.Checks[0].Status != Warn || !strings.Contains(r.Checks[0].Detail, "1 call passes fewer arguments") {
		t.Errorf("checks = %+v", r.Checks)
	}
	// A package that cannot be read is said, not passed over.
	t.Setenv("GOWORK", "off")
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/m\n\ngo 1.24\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\nimport \"github.com/ironpark/ggui/i18n\"\nvar _ = i18n.T(\"Hello\")\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "locales", "ko.json"), []byte(`{"lang": "ko", "messages": {"Hello": "안녕"}}`), 0o644)
	r = &Report{}
	checkTranslations(t.Context(), r, dir, config.I18n{Packages: []string{"example.com/m/none"}})
	if len(r.Checks) != 1 || r.Checks[0].Status != Warn || !strings.Contains(r.Checks[0].Detail, "example.com/m/none") {
		t.Errorf("with a package that is not there: %+v", r.Checks)
	}
}
