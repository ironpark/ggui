package pipeline

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ironpark/ggui/cmd/ggui/internal/config"
	"github.com/ironpark/ggui/cmd/ggui/internal/project"
	"github.com/ironpark/ggui/cmd/ggui/internal/release"
	"github.com/ironpark/ggui/cmd/ggui/internal/release/github"
	"github.com/ironpark/ggui/cmd/ggui/internal/termui"
)

func TestParseList(t *testing.T) {
	got, err := parseList("targets", " Linux, macos, linux, ", config.ReleaseTargets)
	if err != nil {
		t.Fatalf("parseList: %v", err)
	}
	want := []string{"linux", "macos"}
	if !slices.Equal(got, want) {
		t.Errorf("parseList = %v, want %v", got, want)
	}
	if _, err := parseList("targets", "freebsd", config.ReleaseTargets); err == nil || !strings.Contains(err.Error(), `--targets "freebsd"`) {
		t.Errorf("parseList invalid = %v", err)
	}
}

func TestNewPlan(t *testing.T) {
	var logBuf bytes.Buffer
	log := termui.New(&logBuf)

	proj := &project.Project{Root: t.TempDir(), Config: config.Defaults()}
	proj.Config.Release.Notes = "CHANGELOG.md"
	p, err := NewPlan(proj, Options{
		Version:     "v2.3.4",
		TargetsSet:  true,
		TargetsFlag: "windows,linux",
		ArchesSet:   true,
		ArchesFlag:  "amd64",
		PublishSet:  true,
		PublishFlag: "none",
		Log:         log,
	})
	if err != nil {
		t.Fatalf("NewPlan: %v", err)
	}
	if p.Version != "2.3.4" || p.Tag != "v2.3.4" || proj.Config.App.Version != "2.3.4" {
		t.Errorf("version/tag = %q / %q / cfg=%q", p.Version, p.Tag, proj.Config.App.Version)
	}
	if !slices.Equal(p.Targets, []string{"windows", "linux"}) || !slices.Equal(p.Arches, []string{"amd64"}) || len(p.Publish) != 0 {
		t.Errorf("targets=%v arches=%v publish=%v", p.Targets, p.Arches, p.Publish)
	}
	if want := filepath.Join(proj.Root, "CHANGELOG.md"); p.NotesFile != want {
		t.Errorf("NotesFile = %q, want %q", p.NotesFile, want)
	}

	// Bad version is rejected.
	proj2 := &project.Project{Root: t.TempDir(), Config: config.Defaults()}
	if _, err := NewPlan(proj2, Options{Version: "1.2.3.4", Log: log}); err == nil || !strings.Contains(err.Error(), "one to three numbers") {
		t.Errorf("invalid version err = %v", err)
	}

	// Empty targets is rejected.
	proj3 := &project.Project{Root: t.TempDir(), Config: config.Defaults()}
	if _, err := NewPlan(proj3, Options{TargetsSet: true, TargetsFlag: "", Log: log}); err == nil || !strings.Contains(err.Error(), "nothing to build") {
		t.Errorf("empty targets err = %v", err)
	}
}

func TestNotes(t *testing.T) {
	p := &Plan{
		Version: "1.2.0",
		Main:    &project.Main{Name: "Hello World"},
	}
	assets := []release.Asset{
		{Name: "hello-1.2.0.zip", Size: 2048, SHA256: "abcdef012345"},
	}
	got, err := p.Notes("", assets)
	if err != nil {
		t.Fatalf("default Notes: %v", err)
	}
	for _, want := range []string{"Hello World 1.2.0", "| File | Size | SHA-256 |", "| hello-1.2.0.zip | 2.0 kB | `abcdef012345` |"} {
		if !strings.Contains(got, want) {
			t.Errorf("default Notes missing %q:\n%s", want, got)
		}
	}

	notesFile := filepath.Join(t.TempDir(), "notes.md")
	if err := os.WriteFile(notesFile, []byte("# Release 1.2.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err = p.Notes(notesFile, assets)
	if err != nil {
		t.Fatalf("file Notes: %v", err)
	}
	if got != "# Release 1.2.0\n" {
		t.Errorf("file Notes = %q", got)
	}

	if _, err := p.Notes(filepath.Join(t.TempDir(), "missing.md"), assets); err == nil || !strings.Contains(err.Error(), "--notes:") {
		t.Errorf("missing Notes err = %v", err)
	}
}

func TestPrintPlan(t *testing.T) {
	cfg := config.Defaults()
	cfg.Release.Homebrew.Tap = "alice/homebrew-tap"
	p := &Plan{
		Proj:      &project.Project{Config: cfg},
		Version:   "1.2.0",
		Tag:       "v1.2.0",
		Repo:      "alice/hello",
		API:       "https://api.github.com",
		Cask:      "/tmp/Casks/hello.rb",
		CaskToken: "hello",
		Nupkg:     "/tmp/hello.1.2.0.nupkg",
		ChocoID:   "hello",
	}

	var buf bytes.Buffer
	p.PrintPlan(&buf, github.Publish{})
	if !strings.Contains(buf.String(), "Dry run: nothing to publish.") {
		t.Errorf("empty publish plan:\n%s", buf.String())
	}

	buf.Reset()
	p.Publish = []string{"github", "homebrew", "choco"}
	p.PrintPlan(&buf, github.Publish{Repo: p.Repo, Tag: p.Tag})
	out := buf.String()
	for _, want := range []string{
		"# GitHub release v1.2.0 of alice/hello",
		"# Homebrew cask hello in alice/homebrew-tap",
		"# Chocolatey package hello 1.2.0",
		"PUT    https://push.chocolatey.org/api/v2/package/",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("PrintPlan missing %q:\n%s", want, out)
		}
	}
}

func TestHomepageAndDownloadURL(t *testing.T) {
	cfg := config.Defaults()
	cfg.Linux.Homepage = "https://linux.example.com"
	p := &Plan{
		Proj: &project.Project{Config: cfg},
		Web:  "https://github.com",
		Repo: "alice/hello",
		Tag:  "v1.2.0",
	}
	if got := p.Homepage("https://custom.example.com"); got != "https://custom.example.com" {
		t.Errorf("Homepage(given) = %q", got)
	}
	if got := p.Homepage(""); got != "https://linux.example.com" {
		t.Errorf("Homepage(linux) = %q", got)
	}
	p.Proj.Config.Linux.Homepage = ""
	if got := p.Homepage(""); got != "https://github.com/alice/hello" {
		t.Errorf("Homepage(repo) = %q", got)
	}
	if got := p.DownloadURL(release.Asset{Name: "app.zip"}); got != "https://github.com/alice/hello/releases/download/v1.2.0/app.zip" {
		t.Errorf("DownloadURL = %q", got)
	}
}
