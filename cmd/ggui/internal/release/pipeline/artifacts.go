package pipeline

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/ironpark/ggui/cmd/ggui/internal/release"
	"github.com/ironpark/ggui/cmd/ggui/internal/release/appcast"
	"github.com/ironpark/ggui/cmd/ggui/internal/release/choco"
	"github.com/ironpark/ggui/cmd/ggui/internal/release/github"
	"github.com/ironpark/ggui/cmd/ggui/internal/release/homebrew"
)

// Collect checks the builds made something, hashes and lists the files,
// writes the appcast, cask and Chocolatey package when asked, and returns the
// assets and the release's description.
func (p *Plan) Collect(ctx context.Context, stdout io.Writer) ([]release.Asset, string, error) {
	log := p.log()
	if len(p.Assets) == 0 {
		return nil, "", errors.New("the builds made nothing to release")
	}
	for i := range p.Assets {
		if err := p.Assets[i].Hash(); err != nil {
			return nil, "", err
		}
	}
	if err := p.WriteAppcast(ctx); err != nil {
		return nil, "", err
	}
	var err error
	if p.Sums, err = release.WriteSums(p.Dir, p.Assets); err != nil {
		return nil, "", err
	}
	all := append(slices.Clone(p.Assets), p.Sums)
	log.Success("%s %s: %d files in %s", p.Main.Name, p.Version, len(all), log.Cyan(shortPath(p.Dir)))
	release.Summary(stdout, all)

	if err := p.WriteCask(); err != nil {
		return nil, "", err
	}
	if err := p.WriteChoco(); err != nil {
		return nil, "", err
	}
	body, err := p.Notes(p.NotesFile, all)
	if err != nil {
		return nil, "", err
	}
	return all, body, nil
}

// DownloadURL is where an asset will be downloaded from.
func (p *Plan) DownloadURL(a release.Asset) string {
	return github.DownloadURL(p.Web, p.Repo, p.Tag, a.Name)
}

// Homepage is the app's: the one given, else [linux]'s, else the
// repository's.
func (p *Plan) Homepage(given string) string {
	switch {
	case given != "":
		return given
	case p.Proj.Config.Linux.Homepage != "":
		return p.Proj.Config.Linux.Homepage
	}
	return p.Web + "/" + p.Repo
}

// WriteCask writes the cask to homebrew/Casks in the release directory,
// when publishing to Homebrew.
func (p *Plan) WriteCask() error {
	if !p.Publishes("homebrew") {
		return nil
	}
	cfg := p.Proj.Config
	h := cfg.Release.Homebrew
	c := homebrew.Cask{
		Token: h.Cask, Name: p.Main.Name, Version: p.Version, ID: p.Main.ID,
		Desc: h.Desc, Homepage: p.Homepage(h.Homepage), MinMacOS: cfg.MacOS.MinimumSystemVersion,
	}
	if c.Token == "" {
		c.Token = homebrew.Token(p.Main.Name)
	}
	if c.Desc == "" {
		c.Desc = cfg.Linux.Description
	}
	if v, ok := cfg.MacOS.Plist["LSMinimumSystemVersion"].(string); ok {
		c.MinMacOS = v
	}
	// The disk image if there is one, else the zip: the cask installs
	// the app from either, but not from the installer package.
	pick := map[string]release.Asset{}
	for _, a := range p.Assets {
		if a.Target != "macos" || strings.HasSuffix(a.Name, ".pkg") {
			continue
		}
		if cur, ok := pick[a.Arch]; !ok || strings.HasSuffix(a.Name, ".dmg") && !strings.HasSuffix(cur.Name, ".dmg") {
			pick[a.Arch] = a
		}
	}
	file := func(arch string) *homebrew.File {
		if a, ok := pick[arch]; ok {
			return &homebrew.File{URL: p.DownloadURL(a), SHA256: a.SHA256}
		}
		return nil
	}
	c.Universal, c.Arm, c.Intel = file("universal"), file("arm64"), file("amd64")
	ruby, err := c.Ruby()
	if err != nil {
		return err
	}
	path := filepath.Join(p.Dir, "homebrew", filepath.FromSlash(homebrew.Path(c.Token)))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(ruby), 0o644); err != nil {
		return err
	}
	p.Cask, p.CaskToken = path, c.Token
	log := p.log()
	log.Success("Wrote the cask %s", log.Cyan(shortPath(path)))
	if !p.notarized() {
		log.Warn("the app is not notarized, so macOS blocks its first launch from the cask; set macos.notarize, as docs/releasing.md says")
	}
	return nil
}

// notarized reports whether the macOS build is notarized, which a build
// asked to notarize is or fails.
func (p *Plan) notarized() bool { return p.Proj.Config.MacOS.Notarize }

// WriteChoco writes the Chocolatey package's source to chocolatey/ in the
// release directory and packs it, when publishing to Chocolatey.
func (p *Plan) WriteChoco() error {
	if !p.Publishes("choco") {
		return nil
	}
	cfg := p.Proj.Config
	c := cfg.Release.Chocolatey
	owner, _, _ := strings.Cut(p.Repo, "/")
	pkg := choco.Package{
		ID: c.ID, Version: p.Version, Title: p.Main.Name, Authors: c.Authors,
		ProjectURL: p.Homepage(c.ProjectURL), LicenseURL: c.LicenseURL, IconURL: c.IconURL,
		PackageSourceURL: p.Web + "/" + p.Repo,
		Tags:             c.Tags, Summary: c.Summary, Description: c.Description,
		Exe: p.Main.Name + ".exe",
	}
	if pkg.ID == "" {
		pkg.ID = release.Slug(p.Main.Name)
	}
	if pkg.Authors == "" {
		pkg.Authors = cmpOr(cfg.Windows.Company, owner)
	}
	if pkg.Summary == "" {
		pkg.Summary = cfg.Linux.Description
	}
	if pkg.Description == "" {
		pkg.Description = cmpOr(pkg.Summary, p.Main.Name+" "+p.Version)
	}
	for _, a := range p.Assets {
		if a.Target != "windows" || !strings.HasSuffix(a.Name, ".zip") {
			continue
		}
		switch a.Arch {
		case "amd64":
			pkg.URL64, pkg.Checksum64 = p.DownloadURL(a), a.SHA256
		case "386":
			pkg.URL32, pkg.Checksum32 = p.DownloadURL(a), a.SHA256
		}
	}
	if err := pkg.Check(); err != nil {
		return err
	}
	dir := filepath.Join(p.Dir, "chocolatey")
	if err := pkg.Write(dir); err != nil {
		return err
	}
	p.Nupkg = filepath.Join(dir, pkg.FileName())
	if err := pkg.Pack(p.Nupkg, rand.Reader); err != nil {
		return err
	}
	p.ChocoID = pkg.ID
	log := p.log()
	log.Success("Made the Chocolatey package %s", log.Cyan(shortPath(p.Nupkg)))
	return nil
}

// WriteAppcast generates, signs, merges, and hashes the Sparkle 2 appcast.xml
// feed when [release.appcast] is configured, appending it to p.Assets so it is
// listed in SHA256SUMS and uploaded to GitHub Releases.
func (p *Plan) WriteAppcast(ctx context.Context) error {
	cfg := p.Proj.Config
	a := cfg.Release.Appcast
	if !a.Make {
		return nil
	}
	minMacOS := cfg.MacOS.MinimumSystemVersion
	if v, ok := cfg.MacOS.Plist["LSMinimumSystemVersion"].(string); ok {
		minMacOS = v
	}
	var rolloutSec int64
	if a.PhasedRollout != "" {
		d, err := time.ParseDuration(a.PhasedRollout)
		if err != nil || d < time.Second {
			return fmt.Errorf("release.appcast.phased_rollout %q must be a duration of at least 1s", a.PhasedRollout)
		}
		rolloutSec = int64(d / time.Second)
	}
	var notesText string
	if p.NotesFile != "" {
		data, err := os.ReadFile(p.NotesFile)
		if err != nil {
			return fmt.Errorf("--notes: %w", err)
		}
		notesText = string(data)
	}
	items, err := appcast.BuildFromAssets(p.Assets, appcast.BuildOptions{
		Version:               p.Version,
		ShortVersion:          p.Version,
		Title:                 "Version " + p.Version,
		PubDate:               time.Now().UTC(),
		MinMacOSVersion:       minMacOS,
		Channel:               a.Channel,
		PhasedRolloutInterval: rolloutSec,
		CriticalUpdate:        a.Critical,
		ReleaseNotes:          notesText,
		ReleaseNotesLink:      a.ReleaseNotesLink,
		PrivateKey:            p.AppcastKey.Value(),
		AllowUnsigned:         p.DryRun && p.AppcastKey.Value() == "",
		DownloadURL:           p.DownloadURL,
		AppcastFile:           a.File,
	})
	if err != nil {
		return err
	}
	if len(items) == 0 {
		return fmt.Errorf("no updatable release artifacts found for %s (expected macOS .zip/.dmg, Windows -setup.exe/.zip, or Linux .tar.gz)", a.File)
	}
	log := p.log()
	var existing *appcast.Feed
	if a.MergeFrom != "" {
		src := a.MergeFrom
		if !isHTTPURL(src) {
			src = p.Proj.Path(src)
		}
		var found bool
		existing, found, err = appcast.LoadSource(ctx, src)
		if err != nil {
			return fmt.Errorf("release.appcast.merge_from: %w", err)
		}
		if !found {
			log.Warn("appcast merge source %s was not found; starting a new feed", a.MergeFrom)
		}
	}
	feed := appcast.Merge(existing, items, a.MaxItems)
	if feed.Title == "" {
		feed.Title = p.Main.Name
	}
	if feed.Link == "" && p.Repo != "" {
		feed.Link = p.Homepage("")
	}
	if feed.Description == "" {
		feed.Description = "Updates for " + p.Main.Name
	}
	if feed.Language == "" {
		feed.Language = "en"
	}
	xmlData, err := appcast.Marshal(feed)
	if err != nil {
		return err
	}
	dst := filepath.Join(p.Dir, a.File)
	if err := os.WriteFile(dst, xmlData, 0o644); err != nil {
		return err
	}
	asset := release.Asset{Name: a.File, Path: dst}
	if err := asset.Hash(); err != nil {
		return err
	}
	p.Assets = append(p.Assets, asset)
	p.Appcast = dst
	log.Success("Wrote %s (%d items)", log.Cyan(shortPath(dst)), len(feed.Items))
	return nil
}
