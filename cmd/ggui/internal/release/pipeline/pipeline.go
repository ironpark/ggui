// Package pipeline orchestrates ggui release: planning, preflight checks,
// multi-target builds, artifact packaging, and publishing.
package pipeline

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/ironpark/ggui/cmd/ggui/internal/build"
	"github.com/ironpark/ggui/cmd/ggui/internal/config"
	"github.com/ironpark/ggui/cmd/ggui/internal/gotool"
	"github.com/ironpark/ggui/cmd/ggui/internal/project"
	"github.com/ironpark/ggui/cmd/ggui/internal/release"
	"github.com/ironpark/ggui/cmd/ggui/internal/release/github"
	"github.com/ironpark/ggui/cmd/ggui/internal/termui"
	"github.com/ironpark/ggui/cmd/ggui/internal/zzfxlib"
)

// Options holds the command-line flags and I/O hooks for a release run.
type Options struct {
	Dir           string
	ConfigPath    string
	Version       string
	Notes         string
	Out           string
	Draft         bool
	Prerelease    bool
	DryRun        bool
	AllowDirty    bool
	ReplaceAssets bool

	TargetsSet   bool
	TargetsFlag  string
	ArchesSet    bool
	ArchesFlag   string
	PublishSet   bool
	PublishFlag  string
	RendererSet  bool
	RendererFlag string

	// Stdout receives the asset summary table and dry-run plan; defaults to os.Stdout.
	Stdout io.Writer
	// Log receives progress, steps and warnings; defaults to termui.Stderr.
	Log *termui.Output
	// Getenv resolves environment variables; defaults to os.Getenv.
	Getenv func(string) string
}

var versionRE = regexp.MustCompile(`^[0-9]+(\.[0-9]+){0,2}$`)

// Plan is a release worked out from the configuration and flags,
// before anything is built.
type Plan struct {
	Proj       *project.Project
	Arg        string
	Version    string
	Tag        string
	Targets    []string
	Arches     []string
	Publish    []string
	Tags       []string
	ZZFX       bool
	Repo       string // owner/repo, or "" when unknown in a dry run
	API, Web   string
	Head       string // the commit released, or "" outside git in a dry run
	Dir        string // build/release/VERSION
	Slug       string // the app's name in file names
	Main       *project.Main
	Inst       *build.ResolvedInstaller
	Assets     []release.Asset
	Sums       release.Asset
	Cask       string // the cask's path, when one was written
	CaskToken  string
	Nupkg      string // the .nupkg's path, when one was made
	ChocoID    string
	AppcastKey release.Token // Ed25519 private key from [release.appcast], never printed
	Appcast    string        // the appcast's path, when one was written
	DryRun     bool
	NotesFile  string // the release's description, from --notes or release.notes

	// Log receives progress, steps and warnings; defaults to termui.Stderr.
	Log *termui.Output
}

func (p *Plan) log() *termui.Output {
	if p.Log != nil {
		return p.Log
	}
	return termui.Stderr
}

// Publishes reports whether the release targets channel ch.
func (p *Plan) Publishes(ch string) bool { return slices.Contains(p.Publish, ch) }

// Run executes the full release pipeline for o.
func Run(ctx context.Context, o Options) error {
	stdout := o.Stdout
	if stdout == nil {
		stdout = os.Stdout
	}
	getenv := o.Getenv
	if getenv == nil {
		getenv = os.Getenv
	}
	proj, err := project.Open(".", o.Dir, o.ConfigPath)
	if err != nil {
		return err
	}
	p, err := NewPlan(proj, o)
	if err != nil {
		return err
	}
	gh, err := p.CheckRelease(ctx, o, getenv)
	if err != nil {
		return err
	}

	out, err := proj.OutDir(o.Out)
	if err != nil {
		return err
	}
	p.Dir = filepath.Join(out, "release", p.Version)
	if err := os.RemoveAll(p.Dir); err != nil {
		return err
	}
	if err := os.MkdirAll(p.Dir, 0o755); err != nil {
		return err
	}
	work, err := os.MkdirTemp(out, ".release-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)

	if err := p.Build(ctx, work); err != nil {
		return err
	}
	all, body, err := p.Collect(ctx, stdout)
	if err != nil {
		return err
	}
	log := p.log()
	pub := github.Publish{
		Repo: p.Repo, Tag: p.Tag, Commitish: p.Head, Name: p.Main.Name + " " + p.Version, Body: body,
		Draft: o.Draft, Prerelease: o.Prerelease, ReplaceAssets: o.ReplaceAssets, Assets: all,
		Progress: func(format string, args ...any) { log.Info(format, args...) },
	}
	if o.DryRun {
		p.PrintPlan(stdout, pub)
		return nil
	}
	return p.PublishAll(ctx, gh, pub, getenv)
}

// NewPlan works out the release from the configuration and the
// flags: the version, the tag, the targets, architectures and channels
// to build and publish.
func NewPlan(proj *project.Project, o Options) (*Plan, error) {
	cfg := &proj.Config
	r := cfg.Release
	p := &Plan{
		Proj: proj, Arg: o.Dir, Version: cfg.App.Version,
		Targets: r.Targets, Arches: r.Arches, Publish: r.Publish,
		Log: o.Log,
	}
	var err error
	if o.Version != "" {
		p.Version = strings.TrimPrefix(o.Version, "v")
	}
	if !versionRE.MatchString(p.Version) {
		return nil, fmt.Errorf("version %q must be one to three numbers separated by dots, such as 1.2.0, as app.version is", p.Version)
	}
	// The builds stamp the version in: Info.plist, the Windows version
	// information, the Linux packages.
	cfg.App.Version = p.Version
	p.Tag = r.TagPrefix + p.Version
	if o.TargetsSet {
		if p.Targets, err = parseList("targets", o.TargetsFlag, config.ReleaseTargets); err != nil {
			return nil, err
		}
	}
	if o.ArchesSet {
		if p.Arches, err = parseList("arches", o.ArchesFlag, config.ReleaseArches); err != nil {
			return nil, err
		}
	}
	if o.PublishSet {
		if strings.TrimSpace(o.PublishFlag) == "none" {
			p.Publish = nil
		} else if p.Publish, err = parseList("publish", o.PublishFlag, config.ReleaseChannels); err != nil {
			return nil, err
		}
	}
	if len(p.Targets) == 0 || len(p.Arches) == 0 {
		return nil, errors.New("nothing to build: name at least one target and one architecture")
	}
	p.ZZFX, p.Tags, err = zzfxlib.ResolveRenderer(cfg.Build.Renderer, o.RendererFlag, o.RendererSet, cfg.Build.Tags)
	if err != nil {
		return nil, err
	}
	p.NotesFile = o.Notes
	if p.NotesFile == "" && r.Notes != "" {
		p.NotesFile = proj.Path(r.Notes)
	}
	if err := p.CheckChannels(o); err != nil {
		return nil, err
	}
	return p, nil
}

// Notes returns the release's description: the file's text, or a list of
// the files.
func (p *Plan) Notes(file string, all []release.Asset) (string, error) {
	if file != "" {
		data, err := os.ReadFile(file)
		if err != nil {
			return "", fmt.Errorf("--notes: %w", err)
		}
		return string(data), nil
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s\n\n| File | Size | SHA-256 |\n| --- | --- | --- |\n", p.Main.Name, p.Version)
	for _, a := range all {
		fmt.Fprintf(&b, "| %s | %s | `%s` |\n", a.Name, release.HumanSize(a.Size), a.SHA256)
	}
	return b.String(), nil
}

// parseList reads a comma-separated flag of names from allowed, each once.
func parseList(flagName, s string, allowed []string) ([]string, error) {
	var out []string
	for v := range strings.SplitSeq(s, ",") {
		v = strings.ToLower(strings.TrimSpace(v))
		switch {
		case v == "":
		case !slices.Contains(allowed, v):
			return nil, fmt.Errorf("--%s %q: choose from %s", flagName, v, strings.Join(allowed, ", "))
		case !slices.Contains(out, v):
			out = append(out, v)
		}
	}
	return out, nil
}

func resolveMain(ctx context.Context, log *termui.Output, proj *project.Project, arg string, lo gotool.ListOptions) (*project.Main, error) {
	s := log.Step("loading the package", termui.QuietStart())
	defer s.Stop()
	return proj.ResolveMain(ctx, arg, lo)
}

func shortPath(dir string) string {
	wd, err := os.Getwd()
	if err != nil {
		return dir
	}
	rel, err := filepath.Rel(wd, dir)
	if err != nil || strings.HasPrefix(rel, "..") {
		return dir
	}
	return rel
}

func shortSHA(sha string) string { return sha[:min(len(sha), 12)] }

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func isHTTPURL(s string) bool {
	if s == "" || strings.ContainsAny(s, "\r\n\x00") {
		return false
	}
	u, err := url.Parse(s)
	if err != nil {
		return false
	}
	scheme := strings.ToLower(u.Scheme)
	return (scheme == "http" || scheme == "https") && u.Host != ""
}
