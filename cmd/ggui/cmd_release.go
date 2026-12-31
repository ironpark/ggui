package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/ironpark/ggui/cmd/ggui/internal/release/pipeline"
)

var releaseCmd = &command{
	name:    "release",
	args:    "[dir]",
	summary: "build the release files and publish them to GitHub, Homebrew and Chocolatey",
	help: `Release builds app.version of the application for each target and
architecture, collects the files in build/release/VERSION, and publishes
them.

  macos    Name.dmg when [macos.dmg] asks for one, else a zip of Name.app;
           one universal build when both amd64 and arm64 are built, plus
           Name.pkg when a Go installer package (./cmd/installer, ./installer
           or build.installer) or [macos.pkg] asks for one. Signed and
           notarized as [macos] says.
  windows  a zip of Name.exe for each architecture, plus Name-Setup.exe
           when a Go installer package asks for one.
  linux    the tarball and packages linux.formats names, for each
           architecture.

When [release.appcast] is present in ggui.toml, release also builds and
Ed25519-signs a Sparkle 2 appcast.xml feed (with $GGUI_UPDATE_PRIVATE_KEY or
release.appcast.private_key_env), merges prior versions from merge_from when
set, and includes it alongside the release files.

SHA256SUMS lists every file's checksum. Then, by --publish or
release.publish:

  github    a release at the tag v<version>, which GitHub makes at this
            commit, with the files: made as a draft, the files uploaded,
            and only then published. The token is $GITHUB_TOKEN,
            $GH_TOKEN or gh auth token's.
  homebrew  the cask Casks/<token>.rb, committed to release.homebrew.tap.
  choco     the Chocolatey package, pushed with $CHOCOLATEY_API_KEY.

The work tree must be clean, and the tag, if it exists, at this commit.
--dry-run builds and writes everything, the appcast, cask and Chocolatey
package too, and prints the requests it would send instead of sending
them. docs/releasing.md has the details.`,
	flags: func(fs *flag.FlagSet) func(context.Context, []string, []string) error {
		o := pipeline.Options{}
		fs.StringVar(&o.ConfigPath, "config", "", "read `file` instead of the ggui.toml found from the project directory")
		fs.StringVar(&o.Version, "version", "", "release `version` X.Y.Z, replacing app.version")
		targets := fs.String("targets", "", "the `targets` to build, comma-separated from macos, windows and linux, replacing release.targets")
		arches := fs.String("arches", "", "the `architectures` to build for, comma-separated, replacing release.arches")
		publish := fs.String("publish", "", "where to publish: `channels` from github, homebrew and choco, comma-separated, replacing release.publish; \"none\" publishes nothing")
		fs.BoolVar(&o.Draft, "draft", false, "leave the GitHub release a draft")
		fs.BoolVar(&o.Prerelease, "prerelease", false, "mark the GitHub release as a prerelease")
		fs.StringVar(&o.Notes, "notes", "", "the release's description, from the Markdown `file`, replacing release.notes")
		fs.BoolVar(&o.DryRun, "dry-run", false, "build and write everything, publish nothing, and print the requests it would send")
		fs.BoolVar(&o.AllowDirty, "allow-dirty", false, "release from a work tree with changes not committed")
		fs.BoolVar(&o.ReplaceAssets, "replace-assets", false, "upload to a GitHub release already published, replacing its files")
		fs.StringVar(&o.Out, "out", "", "the output `directory`, replacing build.output; the files go in its release/VERSION")
		renderer := fs.String("renderer", "", "graphics driver implementation: `go` (default) or zzfx (native Metal/DX12/Vulkan), replacing build.renderer")
		return func(ctx context.Context, pos, rest []string) error {
			if len(pos) > 1 || len(rest) > 0 {
				fmt.Fprintln(os.Stderr, "ggui release: takes one directory")
				return errUsage
			}
			if len(pos) == 1 {
				o.Dir = pos[0]
			}
			o.TargetsSet, o.ArchesSet, o.PublishSet = isSet(fs, "targets"), isSet(fs, "arches"), isSet(fs, "publish")
			o.TargetsFlag, o.ArchesFlag, o.PublishFlag = *targets, *arches, *publish
			o.RendererSet, o.RendererFlag = isSet(fs, "renderer"), *renderer
			o.Stdout = os.Stdout
			o.Getenv = os.Getenv
			return pipeline.Run(ctx, o)
		}
	},
}
