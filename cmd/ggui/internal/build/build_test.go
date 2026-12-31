package build

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ironpark/ggui/cmd/ggui/internal/config"
	"github.com/ironpark/ggui/cmd/ggui/internal/installer"
	"github.com/ironpark/ggui/cmd/ggui/internal/macos"
	"github.com/ironpark/ggui/cmd/ggui/internal/project"
)

// A macOS bundle names the languages of the project's catalogs in
// CFBundleLocalizations, en first, unless [macos.plist] names them.
func TestPlistLocalizations(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"go.mod": "module example.com/app\n",
		"main.go": `package main

import "github.com/ironpark/ggui/i18n"

var ko = i18n.Catalog{Lang: "ko"}

func main() { _ = i18n.T("Hello") }
`,
		"locales/ja.json": `{"lang": "ja"}`,
		"locales/en.json": `{"lang": "en"}`,
	}
	for name, src := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	given := map[string]any{"LSUIElement": true}
	extra, langs := PlistExtra(dir, given)
	if !slices.Equal(langs, []string{"en", "ja", "ko"}) {
		t.Errorf("langs = %q", langs)
	}
	if _, ok := given["CFBundleLocalizations"]; ok {
		t.Error("the configured keys were changed in place")
	}
	if extra["LSUIElement"] != true {
		t.Error("lost a configured key")
	}

	bin := filepath.Join(dir, "prog")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	app, _, err := macos.Assemble(macos.Bundle{
		Name: "App", Executable: "app", ID: "com.example.app", Version: "1.0", Extra: extra,
		Binary: bin, OutDir: filepath.Join(dir, "build"),
	})
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(app, "Contents", "Info.plist"))
	if err != nil {
		t.Fatal(err)
	}
	want := "<key>CFBundleLocalizations</key>\n\t<array>\n\t\t<string>en</string>\n\t\t<string>ja</string>\n\t\t<string>ko</string>\n\t</array>"
	if !strings.Contains(string(data), want) {
		t.Errorf("Info.plist lacks %q:\n%s", want, data)
	}

	// Set by hand, it wins.
	mine := map[string]any{"CFBundleLocalizations": []any{"en", "de"}}
	if extra, langs := PlistExtra(dir, mine); langs != nil || len(extra["CFBundleLocalizations"].([]any)) != 2 {
		t.Errorf("an explicit value was replaced: %v", extra)
	}
	// No catalogs, no key.
	if extra, langs := PlistExtra(t.TempDir(), nil); langs != nil || extra != nil {
		t.Errorf("without catalogs: %v, %v", extra, langs)
	}
}

func TestParseLinuxFormats(t *testing.T) {
	for in, want := range map[string][]string{
		"":              nil,
		"tar":           {"tar"},
		"deb, RPM,deb,": {"deb", "rpm"},
	} {
		if got, err := ParseLinuxFormats(in); err != nil || !slices.Equal(got, want) {
			t.Errorf("ParseLinuxFormats(%q) = %v, %v; want %v", in, got, err, want)
		}
	}
	if _, err := ParseLinuxFormats("tar,zip"); err == nil || !strings.Contains(err.Error(), `--format "zip"`) {
		t.Errorf("ParseLinuxFormats(tar,zip) err = %v", err)
	}
}

func TestLinuxPackage(t *testing.T) {
	for _, tc := range []struct {
		m    project.Main
		want string
	}{
		{project.Main{Name: "Hello World", Executable: "hello", ID: "com.example.hello"}, "hello-world"},
		{project.Main{Name: "!!!", Executable: "my_app", ID: "com.example.hello"}, "my-app"},
		{project.Main{Name: "!!!", Executable: "!!!", ID: "com.example.cool"}, "cool"},
		{project.Main{Name: "!!!", Executable: "!!!", ID: "!!!"}, "app"},
	} {
		if got := LinuxPackage(&tc.m); got != tc.want {
			t.Errorf("LinuxPackage(%+v) = %q, want %q", tc.m, got, tc.want)
		}
	}
}

func TestWantInstallers(t *testing.T) {
	yes, no := true, false
	pkg := "./cmd/installer"

	cfg := config.Defaults()
	cfg.MacOS.PKG.Make = true
	b := &Builder{Proj: &project.Project{Config: cfg}}
	if !b.wantMacOSInstaller() {
		t.Error("expected macOS installer from config")
	}
	b.Mac.PKG = &no
	if b.wantMacOSInstaller() {
		t.Error("expected --pkg=false to override config")
	}
	b.Mac.PKG = nil
	b.Installer = &no
	if b.wantMacOSInstaller() || b.wantWindowsInstaller() {
		t.Error("expected --installer=false to disable installers")
	}
	b.Installer = nil
	b.InstallerPkg = &pkg
	if !b.wantMacOSInstaller() || !b.wantWindowsInstaller() {
		t.Error("expected --installer-pkg to enable installers")
	}
	b.InstallerPkg = nil
	b.Proj.Config.MacOS.PKG.Make = false
	b.ResolvedInstaller = &ResolvedInstaller{
		Description: &installer.Description{
			MacOS:   installer.MacOSDescription{Enabled: true},
			Windows: installer.WindowsDescription{Enabled: true},
		},
	}
	if !b.wantMacOSInstaller() || !b.wantWindowsInstaller() {
		t.Error("expected discovered installer description to enable installers")
	}
	b.Installer = &yes
	if !b.wantWindowsInstaller() {
		t.Error("expected --installer=true to enable Windows installer")
	}
}

func TestSigningPrecedence(t *testing.T) {
	cfg := config.Defaults()
	cfg.MacOS.SigningIdentity = "-"
	proj := &project.Project{Root: t.TempDir(), Config: cfg}

	empty := ""
	b := &Builder{Proj: proj, Mac: MacOSOptions{Identity: &empty}}
	if _, _, err := b.signing(); err == nil || !strings.Contains(err.Error(), "--identity") {
		t.Errorf("empty --identity err = %v", err)
	}

	pwFile := "pw.txt"
	b = &Builder{Proj: proj, Mac: MacOSOptions{P12PasswordFile: &pwFile}}
	if _, _, err := b.signing(); err == nil || !strings.Contains(err.Error(), "--p12-password-file") {
		t.Errorf("orphan --p12-password-file err = %v", err)
	}

	notarize := true
	id := "Developer ID Application: Test"
	b = &Builder{
		Proj: proj,
		Mac:  MacOSOptions{Identity: &id, Notarize: &notarize},
		ResolvedInstaller: &ResolvedInstaller{
			Description: &installer.Description{
				MacOS: installer.MacOSDescription{SigningIdentity: "Developer ID Installer: Test"},
			},
		},
	}
	s, gotNotarize, err := b.signing()
	if err != nil {
		t.Fatalf("signing() err = %v", err)
	}
	if s.Identity != id || s.PKGIdentity != "Developer ID Installer: Test" || !gotNotarize {
		t.Errorf("signing() = %+v, notarize=%v", s, gotNotarize)
	}
}

func TestLinuxDependsAndRecommends(t *testing.T) {
	cfg := config.Defaults()
	b := &Builder{Proj: &project.Project{Config: cfg}}

	if got := b.depends("deb", false); !slices.Equal(got, config.DefaultDependsDeb) {
		t.Errorf("deb depends (go) = %v, want %v", got, config.DefaultDependsDeb)
	}
	if got := b.depends("deb", true); !slices.Contains(got, config.VulkanDependsDeb) {
		t.Errorf("deb depends (zzfx) = %v, missing %s", got, config.VulkanDependsDeb)
	}
	if got := b.depends("rpm", false); !slices.Equal(got, config.DefaultDependsRPM) {
		t.Errorf("rpm depends (go) = %v, want %v", got, config.DefaultDependsRPM)
	}
	if got := b.depends("rpm", true); !slices.Contains(got, config.VulkanDependsRPM) {
		t.Errorf("rpm depends (zzfx) = %v, missing %s", got, config.VulkanDependsRPM)
	}
	if got := b.recommends("deb"); !slices.Equal(got, config.DefaultWaylandRecommendsDeb) {
		t.Errorf("deb recommends = %v, want %v", got, config.DefaultWaylandRecommendsDeb)
	}
	wantRPMRecs := []string{"libwayland-client", "libwayland-egl", "libwayland-cursor", "libxkbcommon"}
	if got := b.recommends("rpm"); !slices.Equal(got, config.DefaultWaylandRecommendsRPM) || !slices.Equal(got, wantRPMRecs) {
		t.Errorf("rpm recommends = %v, want %v", got, wantRPMRecs)
	}
}
