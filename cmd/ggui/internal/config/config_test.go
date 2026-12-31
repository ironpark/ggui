package config

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestParseEmptyIsDefaults(t *testing.T) {
	cfg, err := Parse("ggui.toml", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(cfg, Defaults()) {
		t.Fatalf("empty file = %+v, want the defaults %+v", cfg, Defaults())
	}
}

func TestParseFull(t *testing.T) {
	src := `
[app]
name = "Hello World"
id = "com.example.hello"
version = "1.2.3"
icon = "assets/icon.png"
package = "./cmd/hello"

[build]
tags = ["prod"]
ldflags = "-X main.version=1.2.3"
output = "dist"
renderer = "zzfx"

[dev]
tags = []
args = ["--verbose"]
env = { LOG_LEVEL = "debug" }
watch = ["assets"]
bundle_dir = "tmp/bundles"
identity = "Apple Development"

[macos]
minimum_system_version = "14.0"
category = "public.app-category.productivity"
signing_identity = "Developer ID Application: Example (ABCDE12345)"
entitlements = "app.entitlements"
universal = true

[macos.plist]
NSCameraUsageDescription = "Scans documents."
LSUIElement = true
CFBundleURLTypes = [{ CFBundleURLSchemes = ["hello"] }]

[windows]
description = "Says hello"
company = "Example Ltd"
copyright = "© 2026 Example Ltd"
console = true
manifest = "app.manifest"

[web]
title = "Hello"
base = "/app/"
wasm_opt = "-Oz"
`
	cfg, err := Parse("ggui.toml", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.App.Name != "Hello World" || cfg.App.Package != "./cmd/hello" || cfg.Build.Output != "dist" || cfg.Build.Renderer != RendererZZFX {
		t.Errorf("app/build = %+v %+v", cfg.App, cfg.Build)
	}
	// tags = [] replaces the default rather than leaving it.
	if cfg.Dev.Tags == nil || len(cfg.Dev.Tags) != 0 {
		t.Errorf("dev.tags = %#v, want empty", cfg.Dev.Tags)
	}
	if cfg.Dev.Env["LOG_LEVEL"] != "debug" || cfg.Dev.BundleDir != "tmp/bundles" || cfg.Dev.Identity != "Apple Development" || !cfg.MacOS.Universal || cfg.Web.Base != "/app/" {
		t.Errorf("dev/macos/web = %+v %+v %+v", cfg.Dev, cfg.MacOS, cfg.Web)
	}
	if cfg.MacOS.Plist["LSUIElement"] != true {
		t.Errorf("plist = %#v", cfg.MacOS.Plist)
	}
	want := Windows{Description: "Says hello", Company: "Example Ltd", Copyright: "© 2026 Example Ltd", Console: true, Manifest: "app.manifest", WebView2Loader: WebView2LoaderAuto}
	if cfg.Windows != want {
		t.Errorf("windows = %+v, want %+v", cfg.Windows, want)
	}
}

func TestDefaultsKeptForUnsetKeys(t *testing.T) {
	cfg, err := Parse("ggui.toml", []byte("[app]\nname = \"x\"\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.Dev.Tags; !reflect.DeepEqual(got, defaultDevTags) {
		t.Errorf("dev.tags = %v, want the default %v", got, defaultDevTags)
	}
	if cfg.MacOS.SigningIdentity != "-" || cfg.Web.WasmOpt != "-O2" {
		t.Errorf("defaults lost: %+v %+v", cfg.MacOS, cfg.Web)
	}
}

// An SVG icon is taken, as the build draws it; a compressed one is
// refused with what to do instead.
func TestSVGIcon(t *testing.T) {
	cfg, err := Parse("ggui.toml", []byte("[app]\nicon = \"art/icon.SVG\"\n"))
	if err != nil || cfg.App.Icon != "art/icon.SVG" {
		t.Errorf("an SVG icon: %q, %v", cfg.App.Icon, err)
	}
	es := errorsOf(t, "[app]\nicon = \"art/icon.svgz\"\n")
	if len(es) != 1 || es[0].Line != 2 || !strings.Contains(es[0].Msg, "gunzip -c icon.svgz > icon.svg") {
		t.Errorf("errors = %v", es)
	}
	es = errorsOf(t, "[app]\nicon = \"icon.jpg\"\n")
	if len(es) != 1 || !strings.Contains(es[0].Msg, "or an SVG") {
		t.Errorf("errors = %v", es)
	}
	es = errorsOf(t, "[build]\nrenderer = \"metal\"\n")
	if len(es) != 1 || es[0].Line != 2 || !strings.HasPrefix(es[0].Msg, `build.renderer "metal"`) {
		t.Errorf("renderer errors = %v", es)
	}
	es = errorsOf(t, "[windows]\nwebview2_loader = \"yes\"\n")
	if len(es) != 1 || es[0].Line != 2 || !strings.HasPrefix(es[0].Msg, `windows.webview2_loader "yes"`) {
		t.Errorf("webview2_loader errors = %v", es)
	}
	cfg, err = Parse("ggui.toml", []byte("[windows]\nwebview2_loader = \"never\"\n"))
	if err != nil || cfg.Windows.WebView2Loader != WebView2LoaderNever {
		t.Errorf("webview2_loader: %q, %v", cfg.Windows.WebView2Loader, err)
	}
	cfg, err = Parse("ggui.toml", []byte("[macos]\nicon_inset = true\n"))
	if err != nil || !cfg.MacOS.IconInset || Defaults().MacOS.IconInset {
		t.Errorf("icon_inset: %v, %v", cfg.MacOS.IconInset, err)
	}
}

// errorsOf returns the problems Parse reported.
func errorsOf(t *testing.T, src string) Errors {
	t.Helper()
	_, err := Parse("ggui.toml", []byte(src))
	if err == nil {
		t.Fatalf("no error for:\n%s", src)
	}
	if es, ok := errors.AsType[Errors](err); ok {
		return es
	}
	if e, ok := errors.AsType[*Error](err); ok {
		return Errors{e}
	}
	t.Fatalf("error %T %v is not a config error", err, err)
	return nil
}

func TestUnknownKeys(t *testing.T) {
	for _, tc := range []struct {
		name, src string
		line      int
		want      string
	}{
		{"misspelt key", "[app]\nname = \"a\"\nnmae = \"b\"\n", 3, `unknown key "app.nmae" (did you mean "app.name"?)`},
		{"key in the wrong table", "[app]\nwasm_opt = \"-O2\"\n", 2, `unknown key "app.wasm_opt"; [app] takes name, id, version, icon, package`},
		{"unknown table, reported once", "[app]\n\n[mac]\nfoo = 1\nbar = 2\n", 3, `unknown key "mac" (did you mean "macos"?)`},
		{"unknown top-level key", "titel = \"x\"\n", 1, `unknown key "titel"; the tables are [app], [build], [dev], [macos], [windows], [linux], [web]`},
		{"misspelt Windows key", "[windows]\nconsle = true\n", 2, `unknown key "windows.consle" (did you mean "windows.console"?)`},
		{"dotted key", "web.titel = \"x\"\n", 1, `unknown key "web.titel" (did you mean "web.title"?)`},
		{"quoted key", "[dev]\n\"tag\" = [\"a\"]\n", 2, `unknown key "dev.tag" (did you mean "dev.tags"?)`},
		{"after a multi-line array", "[dev]\nargs = [\n  \"a=b\",\n]\nwach = []\n", 5, `unknown key "dev.wach"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			es := errorsOf(t, tc.src)
			if len(es) != 1 {
				t.Fatalf("got %d errors, want 1: %v", len(es), es)
			}
			if es[0].Line != tc.line {
				t.Errorf("line = %d, want %d (%v)", es[0].Line, tc.line, es[0])
			}
			if !strings.HasPrefix(es[0].Msg, tc.want) {
				t.Errorf("message = %q, want it to start with %q", es[0].Msg, tc.want)
			}
		})
	}
}

func TestSyntaxAndTypeErrorsHaveLines(t *testing.T) {
	es := errorsOf(t, "[app]\nname = \"a\"\nversion = 1\n")
	if es[0].Line != 3 {
		t.Errorf("type error at line %d, want 3: %v", es[0].Line, es[0])
	}
	es = errorsOf(t, "[app]\nname = \"a\n")
	if es[0].Line != 2 {
		t.Errorf("syntax error at line %d, want 2: %v", es[0].Line, es[0])
	}
	if !strings.HasPrefix(es[0].Error(), "ggui.toml:2: ") {
		t.Errorf("error %q does not lead with file:line", es[0].Error())
	}
}

func TestValidation(t *testing.T) {
	src := `[app]
id = "not an id"
version = "1.0-beta"
icon = "icon.jpg"

[dev]
tags = ["a b"]
display = "viewer"

[macos]
category = "games"

[web]
base = "app"
wasm_opt = "O2"
`
	es := errorsOf(t, src)
	want := map[int]string{
		2:  "app.id",
		3:  "app.version",
		4:  "app.icon",
		7:  "dev.tags",
		8:  "dev.display",
		11: "macos.category",
		14: "web.base",
		15: "web.wasm_opt",
	}
	if len(es) != len(want) {
		t.Fatalf("got %d errors, want %d:\n%v", len(es), len(want), es)
	}
	for _, e := range es {
		if !strings.HasPrefix(e.Msg, want[e.Line]) {
			t.Errorf("line %d: %q, want a message about %s", e.Line, e.Msg, want[e.Line])
		}
	}
}

func TestLinux(t *testing.T) {
	cfg, err := Parse("ggui.toml", []byte(`[linux]
formats = ["tar", "deb", "rpm"]
description = "Says hello"
generic_name = "Greeter"
categories = ["Utility", "X-Example"]
mime_types = ["image/png", "x-scheme-handler/hello"]
maintainer = "Jane Doe <jane@example.com>"
homepage = "https://example.com"
license = "MIT OR Apache-2.0"
depends_deb = ["libx11-6", "libgl1 | libgles2"]
depends_rpm = []
recommends_deb = ["libwayland-client0", "libxkbcommon0"]
recommends_rpm = []
`))
	if err != nil {
		t.Fatal(err)
	}
	want := Linux{
		Formats:       []string{"tar", "deb", "rpm"},
		Description:   "Says hello",
		GenericName:   "Greeter",
		Categories:    []string{"Utility", "X-Example"},
		MIMETypes:     []string{"image/png", "x-scheme-handler/hello"},
		Maintainer:    "Jane Doe <jane@example.com>",
		Homepage:      "https://example.com",
		License:       "MIT OR Apache-2.0",
		DependsDeb:    []string{"libx11-6", "libgl1 | libgles2"},
		DependsRPM:    []string{},
		RecommendsDeb: []string{"libwayland-client0", "libxkbcommon0"},
		RecommendsRPM: []string{},
	}
	if !reflect.DeepEqual(cfg.Linux, want) {
		t.Errorf("got %+v\nwant %+v", cfg.Linux, want)
	}

	d := Defaults().Linux
	wantRPMRecs := []string{"libwayland-client", "libwayland-egl", "libwayland-cursor", "libxkbcommon"}
	if !reflect.DeepEqual(d.Formats, []string{"tar"}) || !reflect.DeepEqual(d.Categories, []string{"Utility"}) ||
		!reflect.DeepEqual(d.DependsDeb, DefaultDependsDeb) || !reflect.DeepEqual(d.DependsRPM, DefaultDependsRPM) ||
		!reflect.DeepEqual(d.RecommendsDeb, DefaultWaylandRecommendsDeb) || !reflect.DeepEqual(d.RecommendsRPM, DefaultWaylandRecommendsRPM) ||
		!reflect.DeepEqual(d.RecommendsRPM, wantRPMRecs) {
		t.Errorf("defaults: %+v", d)
	}
}

func TestLinuxValidation(t *testing.T) {
	es := errorsOf(t, `[linux]
formats = ["tar", "zip", "tar"]
description = "two\nlines"
categories = ["Utility;Graphics"]
mime_types = ["png"]
maintainer = "jane@example.com"
homepage = "example.com"
license = "MIT/X11"
depends_deb = ["libx11-6, libxi6"]
depends_rpm = [""]
recommends_deb = ["libwayland-client0, libxkbcommon0"]
recommends_rpm = [""]
`)
	want := []string{
		`linux.formats: "zip"`,
		`linux.formats names "tar" twice`,
		"linux.description",
		"linux.categories",
		"linux.mime_types",
		"linux.maintainer",
		"linux.homepage",
		"linux.license",
		"linux.depends_deb",
		"linux.depends_rpm",
		"linux.recommends_deb",
		"linux.recommends_rpm",
	}
	if len(es) != len(want) {
		t.Fatalf("got %d errors, want %d:\n%v", len(es), len(want), es)
	}
	for i, e := range es {
		if !strings.HasPrefix(e.Msg, want[i]) {
			t.Errorf("error %d: %q, want one about %s", i, e.Msg, want[i])
		}
	}
}

func TestMacOSDistribution(t *testing.T) {
	cfg, err := Parse("ggui.toml", []byte(`[macos]
signing_identity = "Developer ID Application"
notarize = true
p12_base64_env = "CI_P12"

[macos.notary]
profile = "ggui"

[macos.dmg]

[macos.dmg.window]
width = 700
`))
	if err != nil {
		t.Fatal(err)
	}
	m := cfg.MacOS
	if !m.Notarize || m.Notary.Profile != "ggui" || !m.Notary.Staple || m.Notary.Timeout != "1h" {
		t.Errorf("notarization = %v %+v", m.Notarize, m.Notary)
	}
	if m.P12Base64Env != "CI_P12" || m.P12PasswordEnv != "GGUI_P12_PASSWORD" {
		t.Errorf("certificate variables = %q, %q", m.P12Base64Env, m.P12PasswordEnv)
	}
	// An empty table asks for a disk image; the window keeps the default
	// height when only its width is set.
	if !m.DMG.Make || m.DMG.Window != (Window{700, DefaultDMGHeight}) || m.DMG.IconSize != DefaultDMGIconSize {
		t.Errorf("dmg = %+v", m.DMG)
	}
	if m.PKG.Make {
		t.Error("an installer was asked for without [macos.pkg]")
	}
	if d := Defaults().MacOS; d.DMG.Make || d.PKG.Make || d.Notarize {
		t.Error("the defaults ask for a disk image, an installer or notarization")
	}
}

func TestMacOSValidation(t *testing.T) {
	src := `[macos]
p12_password_env = "MY PASSWORD"

[macos.notary]
apple_id = "me@example.com"
timeout = "soon"

[macos.dmg]
background = "bg.gif"
icon_size = 8
app_position = [10]
fs = "fat32"
format = "zip"

[macos.pkg]
install_location = "Applications"
`
	es := errorsOf(t, src)
	want := map[int]string{
		2:  "macos.p12_password_env",
		5:  "macos.notary.apple_id",
		6:  "macos.notary.timeout",
		9:  "macos.dmg.background",
		10: "macos.dmg.icon_size",
		11: "macos.dmg.app_position",
		12: "macos.dmg.fs",
		13: "macos.dmg.format",
		16: "macos.pkg.install_location",
	}
	if len(es) != len(want) {
		t.Fatalf("got %d errors, want %d:\n%v", len(es), len(want), es)
	}
	for _, e := range es {
		if !strings.HasPrefix(e.Msg, want[e.Line]) {
			t.Errorf("line %d: %q, want a message about %s", e.Line, e.Msg, want[e.Line])
		}
	}

	es = errorsOf(t, "[macos.notary]\napple_id = \"me@example.com\"\nteam_id = \"abc\"\n")
	if len(es) != 1 || es[0].Line != 3 || !strings.HasPrefix(es[0].Msg, "macos.notary.team_id") {
		t.Errorf("bad team ID: %v", es)
	}
	es = errorsOf(t, "[macos.dmg]\nbackgrund = \"bg.png\"\n")
	if len(es) != 1 || es[0].Line != 2 || !strings.Contains(es[0].Msg, `did you mean "macos.dmg.background"`) {
		t.Errorf("misspelt dmg key: %v", es)
	}
	es = errorsOf(t, "[macos.plist]\nRatio = nan\n")
	if len(es) != 1 || es[0].Line != 2 {
		t.Errorf("NaN in Info.plist: %v", es)
	}
}

// The file init writes must parse, to the values it was given and the
// defaults otherwise, and must mention every key of the schema.
func TestTemplate(t *testing.T) {
	data := Template(`Say "Hi"`, "com.example.hi", "0.1.0")
	cfg, err := Parse("ggui.toml", data)
	if err != nil {
		t.Fatalf("%v\n%s", err, data)
	}
	want := Defaults()
	want.App.Name, want.App.ID = `Say "Hi"`, "com.example.hi"
	if !reflect.DeepEqual(cfg, want) {
		t.Errorf("template parses to %+v, want %+v", cfg, want)
	}
	for _, table := range []string{"app", "build", "dev", "macos", "macos.notary", "macos.dmg", "macos.pkg", "windows", "linux", "web", "i18n", "release", "release.homebrew", "release.chocolatey", "release.appcast"} {
		for _, key := range knownKeys(strings.Split(table, ".")) {
			if !strings.Contains(string(data), "\n"+key+" =") && !strings.Contains(string(data), "\n# "+key+" =") &&
				!strings.Contains(string(data), "["+table+"."+key+"]") {
				t.Errorf("template does not document %s.%s", table, key)
			}
		}
	}

	// The defaults [linux] shows commented out are the defaults.
	src := string(data)
	for _, key := range []string{"formats", "categories", "depends_deb", "depends_rpm", "recommends_deb", "recommends_rpm"} {
		src = strings.Replace(src, "\n# "+key+" = [", "\n"+key+" = [", 1)
	}
	if cfg, err = Parse("ggui.toml", []byte(src)); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(cfg.Linux, Defaults().Linux) {
		t.Errorf("the template's [linux] is %+v, the defaults %+v", cfg.Linux, Defaults().Linux)
	}
}

func TestFind(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "cmd", "app")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(root, "go.mod"), []byte("module x\n"), 0o644)
	if got, err := Find(sub); err != nil || got != "" {
		t.Fatalf("Find without a file = %q, %v", got, err)
	}
	file := filepath.Join(root, FileName)
	os.WriteFile(file, nil, 0o644)
	if got, _ := Find(sub); got != file {
		t.Errorf("Find from below = %q, want %q", got, file)
	}
	// The search stops at the module root: a file above it is another
	// project's.
	inner := filepath.Join(root, "inner")
	os.MkdirAll(inner, 0o755)
	os.WriteFile(filepath.Join(inner, "go.mod"), []byte("module y\n"), 0o644)
	if got, _ := Find(inner); got != "" {
		t.Errorf("Find crossed a module root: %q", got)
	}
}

func TestAppNameValidation(t *testing.T) {
	for _, bad := range []string{
		"../evil",
		"a/b",
		`a\b`,
		"..",
		".",
		"foo..bar",
		"bad\nname",
		"bad\x00name",
	} {
		esc := strings.NewReplacer(`\`, `\\`, "\n", `\n`, "\x00", `\u0000`).Replace(bad)
		es := errorsOf(t, "[app]\nname = \""+esc+"\"\n")
		if len(es) != 1 || !strings.HasPrefix(es[0].Msg, "app.name") {
			t.Errorf("bad name %q: got %v", bad, es)
		}
	}
}

func TestPlistTakesAnArrayOfTables(t *testing.T) {
	src := "[[macos.plist.CFBundleURLTypes]]\nCFBundleURLName = \"com.example.app\"\nCFBundleURLSchemes = [\"example\"]\n"
	if _, err := Parse("ggui.toml", []byte(src)); err != nil {
		t.Fatalf("an array of tables in Info.plist was rejected: %v", err)
	}
}

func TestBuildInstallerKey(t *testing.T) {
	cfg, err := Parse("ggui.toml", []byte("[build]\ninstaller = \"./cmd/setup\"\n"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Build.Installer != "./cmd/setup" {
		t.Errorf("build.installer = %q, want ./cmd/setup", cfg.Build.Installer)
	}
	if Defaults().Build.Installer != "" {
		t.Errorf("default build.installer = %q, want empty", Defaults().Build.Installer)
	}
}

func TestReleaseAppcast(t *testing.T) {
	if d := Defaults().Release.Appcast; d.Make || d.File != "appcast.xml" || d.PrivateKeyEnv != "GGUI_UPDATE_PRIVATE_KEY" || d.MaxItems != 20 {
		t.Errorf("default release.appcast = %+v", d)
	}

	// An empty [release.appcast] table enables generation with defaults.
	cfg, err := Parse("ggui.toml", []byte("[release.appcast]\n"))
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Release.Appcast.Make || cfg.Release.Appcast.File != "appcast.xml" || cfg.Release.Appcast.PrivateKeyEnv != "GGUI_UPDATE_PRIVATE_KEY" || cfg.Release.Appcast.MaxItems != 20 {
		t.Errorf("empty [release.appcast] = %+v", cfg.Release.Appcast)
	}

	// Full configuration.
	cfg, err = Parse("ggui.toml", []byte(`[release.appcast]
file = "beta-appcast.xml"
channel = "beta"
private_key_env = "CI_SPARKLE_KEY"
merge_from = "https://example.com/appcast.xml"
max_items = 10
phased_rollout = "24h"
critical = true
release_notes_link = "https://example.com/releases/1.2.0"
`))
	if err != nil {
		t.Fatal(err)
	}
	want := Appcast{
		Make:             true,
		File:             "beta-appcast.xml",
		Channel:          "beta",
		PrivateKeyEnv:    "CI_SPARKLE_KEY",
		MergeFrom:        "https://example.com/appcast.xml",
		MaxItems:         10,
		PhasedRollout:    "24h",
		Critical:         true,
		ReleaseNotesLink: "https://example.com/releases/1.2.0",
	}
	if cfg.Release.Appcast != want {
		t.Errorf("got %+v, want %+v", cfg.Release.Appcast, want)
	}
}

func TestReleaseAppcastValidation(t *testing.T) {
	src := `[release.appcast]
file = "../appcast.xml"
private_key_env = "not a var"
max_items = 0
phased_rollout = "soon"
release_notes_link = "ftp://example.com/notes"
channel = "beta 1"
`
	es := errorsOf(t, src)
	want := map[int]string{
		2: "release.appcast.file",
		3: "release.appcast.private_key_env",
		4: "release.appcast.max_items",
		5: "release.appcast.phased_rollout",
		6: "release.appcast.release_notes_link",
		7: "release.appcast.channel",
	}
	if len(es) != len(want) {
		t.Fatalf("got %d errors, want %d:\n%v", len(es), len(want), es)
	}
	for _, e := range es {
		if !strings.HasPrefix(e.Msg, want[e.Line]) {
			t.Errorf("line %d: %q, want prefix %q", e.Line, e.Msg, want[e.Line])
		}
	}

	for _, bad := range []string{
		"[release.appcast]\nfile = \"\"\n",
		"[release.appcast]\nfile = \"sub/appcast.xml\"\n",
		"[release.appcast]\nfile = \"..\"\n",
		"[release.appcast]\nprivate_key_env = \"\"\n",
		"[release.appcast]\nmax_items = -1\n",
		"[release.appcast]\nphased_rollout = \"-1h\"\n",
		"[release.appcast]\nphased_rollout = \"0s\"\n",
		"[release.appcast]\nphased_rollout = \"500ms\"\n",
		"[release.appcast]\nchannel = \"beta\\n2\"\n",
		"[release.appcast]\nrelease_notes_link = \"https://\"\n",
		"[release.appcast]\nrelease_notes_link = \"http:///notes\"\n",
		"[release.appcast]\nrelease_notes_link = \"https://example.com\\nnotes\"\n",
		"[release.appcast]\nrelease_notes_link = \"https://example.com\\u0000\"\n",
		"[release.appcast]\nmerge_from = \"https://\"\n",
		"[release.appcast]\nmerge_from = \"http:///appcast.xml\"\n",
		"[release.appcast]\nmerge_from = \"ftp://example.com/appcast.xml\"\n",
		"[release.appcast]\nmerge_from = \"https://example.com/a\\nb\"\n",
		"[release.appcast]\nmerge_from = \"appcast\\u0000.xml\"\n",
		"[linux]\nhomepage = \"https://\"\n",
		"[release]\ngithub_api = \"http:///api\"\n",
	} {
		if es := errorsOf(t, bad); len(es) != 1 {
			t.Errorf("%q: got %v, want 1 error", bad, es)
		}
	}

	// 1s rollout and local merge_from path remain valid.
	if _, err := Parse("ggui.toml", []byte("[release.appcast]\nphased_rollout = \"1s\"\nmerge_from = \"dist/appcast.xml\"\n")); err != nil {
		t.Errorf("valid 1s rollout / local merge_from rejected: %v", err)
	}
}

func TestBuildBinaries(t *testing.T) {
	cfg, err := Parse("ggui.toml", []byte(`
[[build.binaries]]
name = "makod"
package = "./cmd/makod"

[[build.binaries]]
package = "./cmd/helper"
tags = ["purego"]
ldflags = "-X main.mode=helper"
`))
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Build.Binaries) != 2 {
		t.Fatalf("got %d binaries, want 2", len(cfg.Build.Binaries))
	}
	if got := cfg.Build.Binaries[0].EffectiveName(); got != "makod" {
		t.Errorf("bin[0].EffectiveName() = %q, want makod", got)
	}
	if got := cfg.Build.Binaries[1].EffectiveName(); got != "helper" {
		t.Errorf("bin[1].EffectiveName() = %q, want helper", got)
	}

	for _, bad := range []string{
		"[[build.binaries]]\nname = \"helper\"\n",
		"[[build.binaries]]\npackage = \".\"\n",
		"[[build.binaries]]\nname = \"a/b\"\npackage = \"./cmd/helper\"\n",
		"[[build.binaries]]\nname = \"helper.exe\"\npackage = \"./cmd/helper\"\n",
		"[[build.binaries]]\nname = \"helper\"\npackage = \"./cmd/helper\"\ntags = [\"bad tag\"]\n",
		"[[build.binaries]]\nname = \"helper\"\npackage = \"./cmd/a\"\n[[build.binaries]]\nname = \"HELPER\"\npackage = \"./cmd/b\"\n",
	} {
		if _, err := Parse("ggui.toml", []byte(bad)); err == nil {
			t.Errorf("expected validation error for:\n%s", bad)
		}
	}
}

func FuzzValidateVersion(f *testing.F) {
	for _, seed := range []string{"", "0", "0.1.0", "1.2", "1.2.3.4", "v1.2.3", "1.0-rc1", "99999.0.1", "1..2", "1.2\n"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, v string) {
		gotErr := ValidateVersion(v)
		_, parseErr := Parse("ggui.toml", []byte("[app]\nversion = "+strconv.Quote(v)+"\n"))
		if (gotErr == nil) != (parseErr == nil) {
			t.Fatalf("ValidateVersion(%q) err=%v disagrees with Parse err=%v", v, gotErr, parseErr)
		}
	})
}
