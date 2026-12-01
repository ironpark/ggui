package updater

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"testing"
	"time"
)

type cliCompatFixture struct {
	PublicKeyBase64 string `json:"public_key_base64"`
	Feed            struct {
		Title       string `json:"title"`
		Link        string `json:"link"`
		Description string `json:"description"`
		Language    string `json:"language"`
	} `json:"feed"`
}

type cliCompatVersionCase struct {
	A    string `json:"a"`
	B    string `json:"b"`
	Want int    `json:"want"`
}

func TestCLICompatAppcast(t *testing.T) {
	dir := filepath.Join("testdata", "cli_appcast")

	rawFix, err := os.ReadFile(filepath.Join(dir, "fixture.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fix cliCompatFixture
	if err := json.Unmarshal(rawFix, &fix); err != nil {
		t.Fatal(err)
	}

	rawXML, err := os.ReadFile(filepath.Join(dir, "appcast.xml"))
	if err != nil {
		t.Fatal(err)
	}
	feed, err := ParseAppcast(bytes.NewReader(rawXML))
	if err != nil {
		t.Fatalf("ParseAppcast: %v", err)
	}

	if feed.Title != fix.Feed.Title || feed.Link != fix.Feed.Link ||
		feed.Description != fix.Feed.Description || feed.Language != fix.Feed.Language {
		t.Fatalf("feed metadata = %+v, want %+v", feed, fix.Feed)
	}

	stableDate := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	betaDate := time.Date(2026, 6, 20, 18, 30, 0, 0, time.UTC)

	type wantItem struct {
		title                 string
		version               string
		shortVersion          string
		pubDate               time.Time
		minSystemVersion      string
		channel               string
		phasedRolloutInterval time.Duration
		criticalUpdate        bool
		criticalBelowVersion  string
		releaseNotes          string
		releaseNotesLink      string
		url                   string
		os                    string
		arch                  string
		installerArgs         string
		artifact              string
	}
	want := []wantItem{
		{
			title:            "Acme 2.2.0 Beta 1",
			version:          "2.2.0-beta.1",
			shortVersion:     "2.2.0-beta.1",
			pubDate:          betaDate,
			minSystemVersion: "14.0",
			channel:          "beta",
			releaseNotes:     "Beta preview 1",
			releaseNotesLink: "https://downloads.acme.example/notes/2.2.0-beta.1.html",
			url:              "https://downloads.acme.example/v2.2.0-beta.1/acme-2.2.0-beta.1-macos-arm64.dmg",
			os:               "macos",
			arch:             "arm64",
			artifact:         "acme-2.2.0-beta.1-macos-arm64.dmg",
		},
		{
			title:                 "Acme 2.1.0",
			version:               "2.1.0",
			shortVersion:          "2.1.0",
			pubDate:               stableDate,
			channel:               "",
			phasedRolloutInterval: 24 * time.Hour,
			criticalUpdate:        true,
			criticalBelowVersion:  "2.0.0",
			releaseNotes:          "<p>Fixes & improvements in 2.1.0</p>",
			releaseNotesLink:      "https://downloads.acme.example/notes/2.1.0.html",
			url:                   "https://downloads.acme.example/v2.1.0/acme-2.1.0-linux-amd64.tar.gz",
			os:                    "linux",
			arch:                  "amd64",
			artifact:              "acme-2.1.0-linux-amd64.tar.gz",
		},
		{
			title:                 "Acme 2.1.0",
			version:               "2.1.0",
			shortVersion:          "2.1.0",
			pubDate:               stableDate,
			minSystemVersion:      "13.0",
			channel:               "",
			phasedRolloutInterval: 24 * time.Hour,
			criticalUpdate:        true,
			criticalBelowVersion:  "2.0.0",
			releaseNotes:          "<p>Fixes & improvements in 2.1.0</p>",
			releaseNotesLink:      "https://downloads.acme.example/notes/2.1.0.html",
			url:                   "https://downloads.acme.example/v2.1.0/acme-2.1.0-macos-universal.zip",
			os:                    "macos",
			arch:                  "universal",
			artifact:              "acme-2.1.0-macos-universal.zip",
		},
		{
			title:                 "Acme 2.1.0",
			version:               "2.1.0",
			shortVersion:          "2.1.0",
			pubDate:               stableDate,
			channel:               "",
			phasedRolloutInterval: 24 * time.Hour,
			criticalUpdate:        true,
			criticalBelowVersion:  "2.0.0",
			releaseNotes:          "<p>Fixes & improvements in 2.1.0</p>",
			releaseNotesLink:      "https://downloads.acme.example/notes/2.1.0.html",
			url:                   "https://downloads.acme.example/v2.1.0/acme-2.1.0-windows-amd64-setup.exe",
			os:                    "windows",
			arch:                  "amd64",
			installerArgs:         "--silent",
			artifact:              "acme-2.1.0-windows-amd64-setup.exe",
		},
	}

	if len(feed.Items) != len(want) {
		t.Fatalf("got %d items, want %d", len(feed.Items), len(want))
	}

	tamperedDir := t.TempDir()
	for i, w := range want {
		got := feed.Items[i]
		if got.Title != w.title {
			t.Errorf("item[%d].Title = %q, want %q", i, got.Title, w.title)
		}
		if got.Version != w.version {
			t.Errorf("item[%d].Version = %q, want %q", i, got.Version, w.version)
		}
		if got.ShortVersion != w.shortVersion {
			t.Errorf("item[%d].ShortVersion = %q, want %q", i, got.ShortVersion, w.shortVersion)
		}
		if !got.PubDate.Equal(w.pubDate) {
			t.Errorf("item[%d].PubDate = %v, want %v", i, got.PubDate, w.pubDate)
		}
		if got.MinimumSystemVersion != w.minSystemVersion {
			t.Errorf("item[%d].MinimumSystemVersion = %q, want %q", i, got.MinimumSystemVersion, w.minSystemVersion)
		}
		if got.Channel != w.channel {
			t.Errorf("item[%d].Channel = %q, want %q", i, got.Channel, w.channel)
		}
		if got.PhasedRolloutInterval != w.phasedRolloutInterval {
			t.Errorf("item[%d].PhasedRolloutInterval = %v, want %v", i, got.PhasedRolloutInterval, w.phasedRolloutInterval)
		}
		if got.CriticalUpdate != w.criticalUpdate || got.CriticalBelowVersion != w.criticalBelowVersion {
			t.Errorf("item[%d] critical = (%v, %q), want (%v, %q)", i, got.CriticalUpdate, got.CriticalBelowVersion, w.criticalUpdate, w.criticalBelowVersion)
		}
		if got.ReleaseNotes != w.releaseNotes {
			t.Errorf("item[%d].ReleaseNotes = %q, want %q", i, got.ReleaseNotes, w.releaseNotes)
		}
		if got.ReleaseNotesLink != w.releaseNotesLink {
			t.Errorf("item[%d].ReleaseNotesLink = %q, want %q", i, got.ReleaseNotesLink, w.releaseNotesLink)
		}

		if len(got.Enclosures) != 1 {
			t.Fatalf("item[%d] has %d enclosures, want 1", i, len(got.Enclosures))
		}
		enc := got.Enclosures[0]
		if enc.URL != w.url {
			t.Errorf("item[%d].URL = %q, want %q", i, enc.URL, w.url)
		}
		if enc.Type != "application/octet-stream" {
			t.Errorf("item[%d].Type = %q, want application/octet-stream", i, enc.Type)
		}
		if enc.OS != w.os || enc.Arch != w.arch {
			t.Errorf("item[%d] platform = (%q, %q), want (%q, %q)", i, enc.OS, enc.Arch, w.os, w.arch)
		}
		if enc.InstallerArguments != w.installerArgs {
			t.Errorf("item[%d].InstallerArguments = %q, want %q", i, enc.InstallerArguments, w.installerArgs)
		}

		u, err := url.Parse(enc.URL)
		if err != nil {
			t.Fatalf("item[%d] invalid URL %q: %v", i, enc.URL, err)
		}
		if base := path.Base(u.Path); base != w.artifact {
			t.Errorf("item[%d] URL base = %q, want %q", i, base, w.artifact)
		}

		artifactPath := filepath.Join(dir, "artifacts", w.artifact)
		rawArtifact, err := os.ReadFile(artifactPath)
		if err != nil {
			t.Fatalf("reading artifact %s: %v", artifactPath, err)
		}
		if enc.Length != int64(len(rawArtifact)) {
			t.Errorf("item[%d].Length = %d, want %d", i, enc.Length, len(rawArtifact))
		}
		sum := sha256.Sum256(rawArtifact)
		if enc.SHA256 != hex.EncodeToString(sum[:]) {
			t.Errorf("item[%d].SHA256 = %q, want %q", i, enc.SHA256, hex.EncodeToString(sum[:]))
		}

		if err := VerifyFile(fix.PublicKeyBase64, artifactPath, enc.EdSignature); err != nil {
			t.Errorf("VerifyFile(%s) failed: %v", w.artifact, err)
		}

		tampered := append([]byte(nil), rawArtifact...)
		tampered[len(tampered)-1] ^= 0xff
		tamperedPath := filepath.Join(tamperedDir, w.artifact)
		if err := os.WriteFile(tamperedPath, tampered, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := VerifyFile(fix.PublicKeyBase64, tamperedPath, enc.EdSignature); !errors.Is(err, ErrInvalidSignature) {
			t.Errorf("VerifyFile(tampered %s) err = %v, want ErrInvalidSignature", w.artifact, err)
		}
	}
}

func TestCLICompatCompareVersion(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "cli_appcast", "version_cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []cliCompatVersionCase
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("version_cases.json has no test cases")
	}

	for _, tc := range cases {
		if got := CompareVersion(tc.A, tc.B); got != tc.Want {
			t.Errorf("CompareVersion(%q, %q) = %d, want %d", tc.A, tc.B, got, tc.Want)
		}
		if got := CompareVersion(tc.B, tc.A); got != -tc.Want {
			t.Errorf("CompareVersion(%q, %q) = %d, want %d (antisymmetry)", tc.B, tc.A, got, -tc.Want)
		}
		if got := CompareVersion(tc.A, tc.A); got != 0 {
			t.Errorf("CompareVersion(%q, %q) = %d, want 0 (reflexivity)", tc.A, tc.A, got)
		}
	}
}
