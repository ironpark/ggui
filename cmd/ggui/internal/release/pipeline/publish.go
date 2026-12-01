package pipeline

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/ironpark/ggui/cmd/ggui/internal/build"
	"github.com/ironpark/ggui/cmd/ggui/internal/release"
	"github.com/ironpark/ggui/cmd/ggui/internal/release/choco"
	"github.com/ironpark/ggui/cmd/ggui/internal/release/github"
	"github.com/ironpark/ggui/cmd/ggui/internal/release/homebrew"
)

// PrintPlan prints what a real run would send.
func (p *Plan) PrintPlan(w io.Writer, pub github.Publish) {
	if len(p.Publish) == 0 {
		fmt.Fprintln(w, "\nDry run: nothing to publish.")
		return
	}
	fmt.Fprintln(w, "\nDry run: nothing was published. A real run would send:")
	if p.Publishes("github") {
		fmt.Fprintf(w, "\n# GitHub release %s of %s\n", p.Tag, p.Repo)
		for _, l := range github.Plan(p.API, pub) {
			fmt.Fprintln(w, l)
		}
	}
	if p.Publishes("homebrew") {
		tap := p.Proj.Config.Release.Homebrew.Tap
		fmt.Fprintf(w, "\n# Homebrew cask %s in %s, from %s\n", p.CaskToken, tap, shortPath(p.Cask))
		for _, l := range homebrew.Plan(p.API, tap, p.CaskToken, p.Version) {
			fmt.Fprintln(w, l)
		}
	}
	if p.Publishes("choco") {
		fmt.Fprintf(w, "\n# Chocolatey package %s %s\n", p.ChocoID, p.Version)
		fmt.Fprintf(w, "PUT    %s  (multipart/form-data, %s, X-NuGet-ApiKey from $CHOCOLATEY_API_KEY)\n",
			choco.PushURL(p.Proj.Config.Release.Chocolatey.Source), filepath.Base(p.Nupkg))
	}
}

// PublishAll publishes to each channel in turn: GitHub first, since the
// others download from it.
func (p *Plan) PublishAll(ctx context.Context, gh *github.Client, pub github.Publish, getenv func(string) string) error {
	if getenv == nil {
		getenv = os.Getenv
	}
	log := p.log()
	if p.Publishes("github") {
		rel, err := gh.Run(ctx, pub)
		if err != nil {
			return err
		}
		if rel.Draft {
			log.Success("Uploaded to the draft release %s: %s", p.Tag, log.Cyan(rel.HTMLURL))
		} else {
			log.Success("Published %s: %s", p.Tag, log.Cyan(rel.HTMLURL))
		}
	}
	if p.Publishes("homebrew") {
		tap := p.Proj.Config.Release.Homebrew.Tap
		c := gh
		if t := strings.TrimSpace(getenv("HOMEBREW_TAP_TOKEN")); t != "" {
			c = github.New(p.API, release.NewToken(t, "$HOMEBREW_TAP_TOKEN"))
		}
		ruby, err := os.ReadFile(p.Cask)
		if err != nil {
			return err
		}
		err = build.RunStep(ctx, log, "Committing "+homebrew.Path(p.CaskToken)+" to "+tap, "Committed "+homebrew.Path(p.CaskToken)+" to "+tap, func() error {
			return homebrew.Publish(ctx, c, tap, p.CaskToken, p.Version, ruby)
		})
		if err != nil {
			return fmt.Errorf("the tap %s (with the %v, which must be able to write it): %w", tap, c.Token, err)
		}
	}
	if p.Publishes("choco") {
		src := p.Proj.Config.Release.Chocolatey.Source
		err := build.RunStep(ctx, log, "Pushing "+filepath.Base(p.Nupkg)+" to "+src, "Pushed "+filepath.Base(p.Nupkg)+" to "+src, func() error {
			return choco.Push(ctx, nil, src, getenv("CHOCOLATEY_API_KEY"), p.Nupkg)
		})
		if err != nil {
			return err
		}
		log.Note("%s", log.Dim("a community package is checked by Chocolatey's moderators before it is listed"))
	}
	return nil
}
