package appcast

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ironpark/ggui/cmd/ggui/internal/release"
)

var update = flag.Bool("update", false, "rewrite the golden files")

type compatFixture struct {
	PrivateSeedBase64 string `json:"private_seed_base64"`
	PublicKeyBase64   string `json:"public_key_base64"`
	Feed              struct {
		Title       string `json:"title"`
		Link        string `json:"link"`
		Description string `json:"description"`
		Language    string `json:"language"`
	} `json:"feed"`
	Releases []compatRelease `json:"releases"`
}

type compatRelease struct {
	Version               string   `json:"version"`
	ShortVersion          string   `json:"short_version"`
	Title                 string   `json:"title"`
	PubDate               string   `json:"pub_date"`
	MinMacOSVersion       string   `json:"min_macos_version"`
	Channel               string   `json:"channel"`
	PhasedRolloutInterval int64    `json:"phased_rollout_interval"`
	CriticalUpdate        bool     `json:"critical_update"`
	CriticalBelowVersion  string   `json:"critical_below_version"`
	ReleaseNotes          string   `json:"release_notes"`
	ReleaseNotesLink      string   `json:"release_notes_link"`
	BaseURL               string   `json:"base_url"`
	Artifacts             []string `json:"artifacts"`
}

type compatVersionCase struct {
	A    string `json:"a"`
	B    string `json:"b"`
	Want int    `json:"want"`
}

func compatFixtureDir(t *testing.T) string {
	t.Helper()
	dir := filepath.Join("..", "..", "..", "..", "..", "ship", "updater", "testdata", "cli_appcast")
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		t.Skipf("shared ship/updater appcast fixture not present at %s", dir)
	}
	return dir
}

func TestUpdaterCompatAppcastGolden(t *testing.T) {
	dir := compatFixtureDir(t)

	rawFix, err := os.ReadFile(filepath.Join(dir, "fixture.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fix compatFixture
	if err := json.Unmarshal(rawFix, &fix); err != nil {
		t.Fatal(err)
	}

	derivedPub, err := PublicKeyFromPrivate(fix.PrivateSeedBase64)
	if err != nil {
		t.Fatalf("PublicKeyFromPrivate: %v", err)
	}
	if derivedPub != fix.PublicKeyBase64 {
		t.Fatalf("derived public key = %q, want %q", derivedPub, fix.PublicKeyBase64)
	}

	feed := &Feed{
		Title:       fix.Feed.Title,
		Link:        fix.Feed.Link,
		Description: fix.Feed.Description,
		Language:    fix.Feed.Language,
	}
	for _, rel := range fix.Releases {
		pubDate, err := time.Parse(time.RFC3339, rel.PubDate)
		if err != nil {
			t.Fatalf("parsing pub_date %q: %v", rel.PubDate, err)
		}
		var assets []release.Asset
		for _, name := range rel.Artifacts {
			assets = append(assets, release.Asset{
				Name: name,
				Path: filepath.Join(dir, "artifacts", name),
			})
		}
		items, err := BuildFromAssets(assets, BuildOptions{
			Version:               rel.Version,
			ShortVersion:          rel.ShortVersion,
			Title:                 rel.Title,
			PubDate:               pubDate,
			MinMacOSVersion:       rel.MinMacOSVersion,
			Channel:               rel.Channel,
			PhasedRolloutInterval: rel.PhasedRolloutInterval,
			CriticalUpdate:        rel.CriticalUpdate,
			ReleaseNotes:          rel.ReleaseNotes,
			ReleaseNotesLink:      rel.ReleaseNotesLink,
			PrivateKey:            fix.PrivateSeedBase64,
			BaseURL:               rel.BaseURL,
		})
		if err != nil {
			t.Fatalf("BuildFromAssets(%s): %v", rel.Version, err)
		}
		if len(items) != len(rel.Artifacts) {
			t.Fatalf("BuildFromAssets(%s) produced %d items, want %d", rel.Version, len(items), len(rel.Artifacts))
		}
		if rel.CriticalBelowVersion != "" {
			for i := range items {
				items[i].CriticalBelowVersion = rel.CriticalBelowVersion
			}
		}
		feed = Merge(feed, items, 0)
	}

	got, err := Marshal(feed)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	goldenPath := filepath.Join(dir, "appcast.xml")
	if *update {
		if err := os.WriteFile(goldenPath, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("regenerated appcast.xml differs from golden %s\ngot:\n%s\nwant:\n%s", goldenPath, got, want)
	}

	// Verify CLI Parse and VerifyFile round-trip the golden fixture as well.
	parsed, err := Parse(want)
	if err != nil {
		t.Fatalf("Parse(golden): %v", err)
	}
	if len(parsed.Items) != len(feed.Items) {
		t.Fatalf("parsed %d items, want %d", len(parsed.Items), len(feed.Items))
	}
	for _, it := range parsed.Items {
		artifact := filepath.Join(dir, "artifacts", urlBase(it.Enclosure.URL))
		if err := VerifyFile(fix.PublicKeyBase64, artifact, it.Enclosure.EdSignature); err != nil {
			t.Errorf("VerifyFile(%s): %v", artifact, err)
		}
	}
}

func TestUpdaterCompatCompareVersion(t *testing.T) {
	dir := compatFixtureDir(t)

	raw, err := os.ReadFile(filepath.Join(dir, "version_cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []compatVersionCase
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("version_cases.json has no test cases")
	}

	for _, tc := range cases {
		if got := compareVersions(tc.A, tc.B); got != tc.Want {
			t.Errorf("compareVersions(%q, %q) = %d, want %d", tc.A, tc.B, got, tc.Want)
		}
		if got := compareVersions(tc.B, tc.A); got != -tc.Want {
			t.Errorf("compareVersions(%q, %q) = %d, want %d (antisymmetry)", tc.B, tc.A, got, -tc.Want)
		}
		if got := compareVersions(tc.A, tc.A); got != 0 {
			t.Errorf("compareVersions(%q, %q) = %d, want 0 (reflexivity)", tc.A, tc.A, got)
		}
	}
}
