package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ironpark/ggui/cmd/ggui/internal/linux/linuxtest"
	"github.com/ironpark/ggui/cmd/ggui/internal/termui"
	"github.com/ironpark/zapp/pkg/plist"
)

func TestBuildVersionFlagValidation(t *testing.T) {
	dir := tiny(t)
	badVersions := []string{"", "v1.2.3", "1.2.3.4", "1.0-beta", "abc", "1..2", ".1.0"}
	targets := []string{"macos", "windows", "linux", "web", "native"}

	for _, bad := range badVersions {
		for _, tgt := range targets {
			var said, stdout, stderr bytes.Buffer
			saved := termui.Stderr
			termui.Stderr = termui.New(&said)
			code := run([]string{"build", dir, "--target", tgt, "--version", bad, "--out", t.TempDir()}, &stdout, &stderr)
			termui.Stderr = saved
			if code != 1 {
				t.Errorf("ggui build --target %s --version %q exited %d, want 1", tgt, bad, code)
			}
			if !strings.Contains(stderr.String(), "--version:") || !strings.Contains(stderr.String(), "one to three numbers") {
				t.Errorf("ggui build --target %s --version %q stderr = %q, want --version validation error", tgt, bad, stderr.String())
			}
		}
	}
}

func TestBuildVersionFlagPropagatesAcrossTargets(t *testing.T) {
	if testing.Short() {
		t.Skip("cross-compiles programs across targets")
	}
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "-mod=mod")
	t.Setenv("CGO_ENABLED", "0")
	dir := tinyWithHelper(t)

	runBuild := func(t *testing.T, args ...string) string {
		t.Helper()
		out := t.TempDir()
		var said, stdout, stderr bytes.Buffer
		saved := termui.Stderr
		termui.Stderr = termui.New(&said)
		defer func() { termui.Stderr = saved }()
		pkg := filepath.Join(dir, "cmd", "app")
		full := append([]string{"build", pkg, "--out", out, "--version", "2.4.6"}, args...)
		if code := run(full, &stdout, &stderr); code != 0 {
			t.Fatalf("ggui %v exited %d:\n%s%s", full, code, said.String(), stderr.String())
		}
		return out
	}

	t.Run("macos", func(t *testing.T) {
		out := runBuild(t, "--target", "macos", "--dmg")
		plistData, err := os.ReadFile(filepath.Join(out, "Tiny.app", "Contents", "Info.plist"))
		if err != nil {
			t.Fatal(err)
		}
		d, err := plist.ParseDict(plistData)
		if err != nil {
			t.Fatal(err)
		}
		if got := d["CFBundleShortVersionString"]; got != "2.4.6" {
			t.Errorf("CFBundleShortVersionString = %v, want 2.4.6", got)
		}
		if got := d["CFBundleVersion"]; got != "2.4.6" {
			t.Errorf("CFBundleVersion = %v, want 2.4.6", got)
		}
		if _, err := os.Stat(filepath.Join(out, "Tiny.dmg")); err != nil {
			t.Errorf("Tiny.dmg missing: %v", err)
		}
		if _, err := os.Stat(filepath.Join(out, "Tiny.app", "Contents", "MacOS", "helperd")); err != nil {
			t.Errorf("companion helperd missing in Tiny.app: %v", err)
		}
	})

	t.Run("windows", func(t *testing.T) {
		t.Setenv("GOARCH", "amd64")
		out := runBuild(t, "--target", "windows")
		info := readExe(t, filepath.Join(out, "Tiny.exe"))
		if !info.has("2.4.6") {
			t.Error("Tiny.exe version resource lacks overridden version 2.4.6")
		}
		if info.has("0.1.0") {
			t.Error("Tiny.exe version resource still holds ggui.toml version 0.1.0")
		}
		if _, err := os.Stat(filepath.Join(out, "helperd.exe")); err != nil {
			t.Errorf("companion helperd.exe missing: %v", err)
		}
	})

	t.Run("linux", func(t *testing.T) {
		t.Setenv("GOARCH", "amd64")
		out := runBuild(t, "--target", "linux", "--format", "tar,deb,rpm")
		metainfo, err := os.ReadFile(filepath.Join(out, "tiny-linux-amd64", "usr", "share", "metainfo", "com.example.tiny.metainfo.xml"))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(metainfo, []byte(`version="2.4.6"`)) {
			t.Errorf("metainfo lacks version 2.4.6:\n%s", metainfo)
		}
		if _, err := os.Stat(filepath.Join(out, "tiny-2.4.6-linux-amd64.tar.gz")); err != nil {
			t.Errorf("tarball with overridden version missing: %v", err)
		}
		deb, err := linuxtest.ReadDeb(filepath.Join(out, "tiny_2.4.6_amd64.deb"))
		if err != nil {
			t.Fatal(err)
		}
		if deb.Control["Version"] != "2.4.6" {
			t.Errorf("deb Version = %q, want 2.4.6", deb.Control["Version"])
		}
		rpm, err := linuxtest.ReadRPM(filepath.Join(out, "tiny-2.4.6-1.x86_64.rpm"))
		if err != nil {
			t.Fatal(err)
		}
		if rpm.Version != "2.4.6" {
			t.Errorf("rpm Version = %q, want 2.4.6", rpm.Version)
		}
	})

	t.Run("web", func(t *testing.T) {
		out := runBuild(t, "--target", "web")
		if _, err := os.Stat(filepath.Join(out, "main.wasm")); err != nil {
			t.Errorf("web main.wasm missing: %v", err)
		}
	})

	t.Run("native", func(t *testing.T) {
		out := runBuild(t, "--target", "native")
		entries, err := os.ReadDir(out)
		if err != nil || len(entries) < 2 {
			t.Fatalf("native output entries = %v, err = %v", entries, err)
		}
	})
}
