package pipeline

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/ironpark/ggui/cmd/ggui/internal/release"
	"github.com/ironpark/ggui/cmd/ggui/internal/release/appcast"
	"github.com/ironpark/ggui/cmd/ggui/internal/release/github"
)

// CheckRelease checks what can be checked before the build is, since a
// build takes minutes and a notarized one longer: the repository, the
// commit and the tag, the GitHub token, the Chocolatey key.
func (p *Plan) CheckRelease(ctx context.Context, o Options, getenv func(string) string) (*github.Client, error) {
	if getenv == nil {
		getenv = os.Getenv
	}
	p.DryRun = o.DryRun
	p.API = strings.TrimRight(p.Proj.Config.Release.GitHubAPI, "/")
	p.Web = github.WebURL(p.API)
	if err := p.CheckGit(ctx, o); err != nil {
		return nil, err
	}
	if err := p.CheckAppcastKey(o, getenv); err != nil {
		return nil, err
	}
	var gh *github.Client
	var err error
	if !o.DryRun && (p.Publishes("github") || p.Publishes("homebrew")) {
		if gh, err = p.preflight(ctx, o, getenv); err != nil {
			return nil, err
		}
	}
	if !o.DryRun && p.Publishes("choco") && getenv("CHOCOLATEY_API_KEY") == "" {
		return nil, errors.New("publishing to Chocolatey needs $CHOCOLATEY_API_KEY, your chocolatey.org account's API key")
	}
	return gh, nil
}

// CheckAppcastKey validates the Ed25519 signing key before any build starts.
// In a dry run without a key, it warns and lets Collect write an unsigned preview.
func (p *Plan) CheckAppcastKey(o Options, getenv func(string) string) error {
	if getenv == nil {
		getenv = os.Getenv
	}
	a := p.Proj.Config.Release.Appcast
	if !a.Make {
		return nil
	}
	raw := strings.TrimSpace(getenv(a.PrivateKeyEnv))
	if raw == "" {
		if !o.DryRun {
			return fmt.Errorf("generating %s needs $%s, a base64 Ed25519 private key (run 'ggui update keygen' to create one)", a.File, a.PrivateKeyEnv)
		}
		p.log().Warn("$%s is not set; generating an unsigned preview %s (a real run stops here)", a.PrivateKeyEnv, a.File)
		return nil
	}
	if _, err := appcast.ParsePrivateKey(raw); err != nil {
		return fmt.Errorf("$%s is not a valid Ed25519 private key: %w", a.PrivateKeyEnv, err)
	}
	p.AppcastKey = release.NewToken(raw, "$"+a.PrivateKeyEnv)
	return nil
}

// CheckChannels checks the channels can be published to with what is
// built.
func (p *Plan) CheckChannels(o Options) error {
	r := p.Proj.Config.Release
	if p.Publishes("homebrew") {
		if r.Homebrew.Tap == "" {
			return errors.New(`publishing to Homebrew needs release.homebrew.tap, "owner/homebrew-name"`)
		}
		if !slices.Contains(p.Targets, "macos") {
			return errors.New("publishing to Homebrew needs the macos target")
		}
	}
	if p.Publishes("choco") {
		if !slices.Contains(p.Targets, "windows") || !slices.Contains(p.Arches, "amd64") && !slices.Contains(p.Arches, "386") {
			return errors.New("publishing to Chocolatey needs the windows target for amd64 or 386")
		}
	}
	if o.Draft && (p.Publishes("homebrew") || p.Publishes("choco")) {
		return errors.New("--draft leaves the GitHub release's files private, which the cask and the Chocolatey package download: publish to github alone, or drop --draft")
	}
	if (p.Publishes("homebrew") || p.Publishes("choco")) && !p.Publishes("github") {
		p.log().Warn("the cask and the Chocolatey package download from the GitHub release %s, which this run does not publish: it must exist with these files", p.Tag)
	}
	return nil
}

// CheckGit finds the repository and the commit, and checks the tree is
// clean and the tag, if made, is at the commit. In a dry run what fails
// is said and passed over.
func (p *Plan) CheckGit(ctx context.Context, o Options) error {
	log := p.log()
	soft := func(err error) error {
		if o.DryRun {
			log.Warn("%v (a real run stops here)", err)
			return nil
		}
		return err
	}
	g := release.Git{Dir: p.Proj.Root}
	needGitHub := p.Publishes("github") || p.Publishes("homebrew") || p.Publishes("choco")
	needRepo := needGitHub || p.Proj.Config.Release.Appcast.Make

	p.Repo = p.Proj.Config.Release.GitHub
	if err := p.gitHead(ctx, g, needRepo, soft); err != nil {
		return err
	}
	if p.Head == "" {
		return nil
	}
	if err := p.gitRepo(ctx, g, needRepo, soft); err != nil {
		return err
	}
	if err := p.gitDirty(ctx, g, o, soft); err != nil {
		return err
	}
	if err := p.gitLocalTag(ctx, g, soft); err != nil {
		return err
	}
	if !needGitHub {
		return nil
	}
	return p.gitRemoteTag(ctx, g, soft)
}

// gitHead finds the commit released, or says why there is none; p.Head
// stays "" outside a repository.
func (p *Plan) gitHead(ctx context.Context, g release.Git, needGitHub bool, soft func(error) error) error {
	head, err := g.Head(ctx)
	if errors.Is(err, release.ErrNotRepo) {
		if p.Repo == "" && needGitHub {
			if err := soft(errors.New("not in a git repository, and release.github is not set: ggui release publishes a commit of a GitHub repository")); err != nil {
				return err
			}
			p.Repo = "OWNER/REPO"
		}
		if needGitHub && p.Publishes("github") {
			return soft(errors.New("not in a git repository: a GitHub release is made at a commit"))
		}
		return nil
	} else if err != nil {
		return err
	}
	p.Head = head
	return nil
}

// gitRepo finds the repository released to when none is configured.
func (p *Plan) gitRepo(ctx context.Context, g release.Git, needGitHub bool, soft func(error) error) error {
	if p.Repo != "" || !needGitHub {
		return nil
	}
	origin, err := g.Origin(ctx)
	if err != nil {
		if err := soft(fmt.Errorf("no repository to release to: set release.github, or add an origin remote (%w)", err)); err != nil {
			return err
		}
		p.Repo = "OWNER/REPO"
		return nil
	}
	_, repo, err := release.ParseRepo(origin)
	if err != nil {
		if err := soft(fmt.Errorf("%w: set release.github", err)); err != nil {
			return err
		}
		p.Repo = "OWNER/REPO"
		return nil
	}
	p.Repo = repo
	return nil
}

// gitDirty checks the work tree is clean, or says what is not committed.
func (p *Plan) gitDirty(ctx context.Context, g release.Git, o Options, soft func(error) error) error {
	dirty, err := g.Dirty(ctx)
	if err != nil {
		return err
	}
	if len(dirty) == 0 || o.AllowDirty {
		return nil
	}
	shown := dirty[:min(len(dirty), 5)]
	more := ""
	if len(dirty) > len(shown) {
		more = fmt.Sprintf("\n  and %d more", len(dirty)-len(shown))
	}
	return soft(fmt.Errorf("the work tree has changes not committed, which the release would not be the commit of; commit them, or give --allow-dirty:\n  %s%s", strings.Join(shown, "\n  "), more))
}

// gitLocalTag checks a tag already made here is at the commit released.
func (p *Plan) gitLocalTag(ctx context.Context, g release.Git, soft func(error) error) error {
	sha, err := g.LocalTag(ctx, p.Tag)
	if err != nil {
		return err
	}
	if sha == "" || sha == p.Head {
		return nil
	}
	return soft(fmt.Errorf("the tag %s is at %s here, not at this commit %s: release from that commit, or bump the version", p.Tag, shortSHA(sha), shortSHA(p.Head)))
}

// gitRemoteTag checks the tag on origin is at the commit released, when
// the release publishes.
func (p *Plan) gitRemoteTag(ctx context.Context, g release.Git, soft func(error) error) error {
	sha, err := g.RemoteTag(ctx, p.Tag)
	switch {
	case err != nil:
		return soft(fmt.Errorf("checking origin for the tag %s: %w", p.Tag, err))
	case sha != "" && sha != p.Head:
		return soft(fmt.Errorf("the tag %s is at %s on origin, not at this commit %s: release from that commit, or bump the version", p.Tag, shortSHA(sha), shortSHA(p.Head)))
	}
	return nil
}

// preflight checks GitHub before the build: the token, that the commit
// is pushed, that the release is not published already.
func (p *Plan) preflight(ctx context.Context, o Options, getenv func(string) string) (*github.Client, error) {
	if t := strings.TrimSpace(getenv("HOMEBREW_TAP_TOKEN")); t != "" && !p.Publishes("github") {
		return github.New(p.API, release.NewToken(t, "$HOMEBREW_TAP_TOKEN")), nil
	}
	tok, err := release.GitHubToken(ctx, getenv, github.Host(p.API))
	if err != nil {
		return nil, err
	}
	log := p.log()
	gh := github.New(p.API, tok)
	gh.Logf = func(format string, args ...any) { log.Warn(format, args...) }
	if !p.Publishes("github") {
		return gh, nil
	}
	ok, err := gh.CommitExists(ctx, p.Repo, p.Head)
	if err != nil {
		return nil, fmt.Errorf("checking %s on GitHub (%v): %w", p.Repo, tok, err)
	}
	if !ok {
		return nil, fmt.Errorf("%s has no commit %s, which the release is made at: push it first, git push origin HEAD", p.Repo, shortSHA(p.Head))
	}
	rel, err := gh.FindRelease(ctx, p.Repo, p.Tag)
	if err != nil {
		return nil, err
	}
	if rel != nil && !rel.Draft && !o.ReplaceAssets {
		return nil, fmt.Errorf("the release %s of %s is published already (%s): bump app.version, or give --replace-assets to replace its files", p.Tag, p.Repo, rel.HTMLURL)
	}
	return gh, nil
}
