package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"

	"github.com/ironpark/ggui/cmd/ggui/internal/build"
	"github.com/ironpark/ggui/cmd/ggui/internal/config"
	"github.com/ironpark/ggui/cmd/ggui/internal/project"
	"github.com/ironpark/ggui/cmd/ggui/internal/termui"
	"github.com/ironpark/ggui/cmd/ggui/internal/zzfxlib"
)

// reportOut is where ggui build prints the path of what it built: standard
// output, where a script takes it (tests may override it).
var reportOut io.Writer = os.Stdout

var buildCmd = &command{
	name:    "build",
	args:    "[package]",
	summary: "build a release: a macOS .app, a Windows .exe, a web bundle or a program",
	help: `Build makes a release build of the application, without the development
tags: -trimpath, and -ldflags "-s -w" followed by build.ldflags.

Targets:

  macos    Name.app in the output directory: the program, Info.plist from
           [app] and [macos], the icon made from app.icon, signed with
           macos.signing_identity (ad hoc by default). With --dmg or
           [macos.dmg] also Name.dmg, and with --installer, --pkg, a Go
           installer package (./cmd/installer, ./installer or
           build.installer) or [macos.pkg] Name.pkg; with --notarize each
           is notarized and stapled. A build signed with an identity is
           verified at the end. The default on macOS.
  windows  Name.exe in the output directory, for the go command's GOARCH
           (amd64, arm64 or 386), with the icon made from app.icon,
           version information from [app] and [windows], and a manifest,
           linked as a GUI program that opens no console (--console keeps
           it). With --installer or a Go installer package (./cmd/installer,
           ./installer or build.installer) also Name-Setup.exe, a ggui-based
           installer and uninstaller. The default on Windows.
  linux    an install tree, name-linux-arch, in the output directory: the
           program in usr/bin, built for the go command's GOARCH (amd64,
           arm64 or riscv64) without cgo, a desktop entry, the icon made
           from app.icon in the hicolor sizes, and AppStream metadata,
           from [app] and [linux]. Beside it what --format or
           linux.formats names: tar, the tarball
           name-version-linux-arch.tar.gz (the default); deb, a Debian
           package; rpm, an RPM package.
  web      a directory for any static host: index.html, main.wasm and the
           Go toolchain's wasm_exec.js, each with a precompressed .gz copy,
           the binary run through wasm-opt (web.wasm_opt) when installed.
  native   the program for the go command's GOOS and GOARCH. The default
           elsewhere.

The output directory is build.output, build/ by default; the web bundle
goes in its web/ subdirectory. --out names the directory instead.

Signing with an identity uses the keychain on macOS, or a certificate:
--p12-file, macos.p12_file, or base64 text in $GGUI_P12_BASE64, its
password in --p12-password-file or $GGUI_P12_PASSWORD. Notarizing uses
a notarytool profile, an App Store Connect API key, or an Apple ID with
its app-specific password in $GGUI_NOTARY_PASSWORD. Signing ad hoc, and
--universal, work on any host. On Linux and Windows a build of ggui with
zapp's rcodesign library, as the release binaries are, signs with a
certificate and notarizes with an API key; elsewhere signing with an
identity takes a Mac. docs/cli.md has the details.`,
	flags: func(fs *flag.FlagSet) func(context.Context, []string, []string) error {
		f := newBuildFlags(fs)
		return f.run
	},
}

// macFlags are the flags that sign, notarize and package a macOS build.
type macFlags struct {
	identity, p12File, p12Password          *string
	notarize                                *bool
	notaryProf, apiKeyFile, appleID, teamID *string
	dmg, pkg                                *bool
	isSet                                   func(string) bool
	macOnlyFlags                            []string
}

// buildFlags are the flags of ggui build: the ones that pick the target
// and the ones macFlags gathers for signing a macOS build.
type buildFlags struct {
	cfgPath, tgt, out, version      *string
	universal, console, installer   *bool
	installerPkg, installerExtraDir *string
	format, tags, ldflags, renderer *string
	dylibs                          []string
	mac                             macFlags
	isSet                           func(string) bool
}

func newBuildFlags(fs *flag.FlagSet) *buildFlags {
	f := &buildFlags{isSet: func(name string) bool { return isSet(fs, name) }}
	f.cfgPath = fs.String("config", "", "read `file` instead of the ggui.toml found from the current directory")
	f.tgt = fs.String("target", defaultTarget(), "what to build: `macos`, windows, linux, web or native")
	f.out = fs.String("out", "", "the output `directory`, replacing build.output")
	f.version = fs.String("version", "", "override app.version from ggui.toml")
	fs.Func("dylib", "copy a macOS .dylib `file` into Contents/Frameworks and sign it (repeatable)", func(path string) error {
		if filepath.Ext(path) != ".dylib" {
			return fmt.Errorf("expected a .dylib file, got %q", path)
		}
		f.dylibs = append(f.dylibs, path)
		return nil
	})
	f.universal = fs.Bool("universal", false, "with --target macos, build for Apple silicon and Intel and join them into one universal program")
	f.console = fs.Bool("console", false, "with --target windows, link for the console, which Windows opens a window of, replacing windows.console")
	f.installer = fs.Bool("installer", false, "also make a platform installer (Name.pkg on macOS, Name-Setup.exe on Windows); --installer=false skips any Go installer package or [macos.pkg]")
	f.installerPkg = fs.String("installer-pkg", "", "Go main `package` defining the installer with github.com/ironpark/ggui/ship/installer, replacing build.installer and auto-discovery")
	f.installerExtraDir = fs.String("installer-extra-dir", "", "with --target windows, `directory` of extra files (preserving subdirectories) to embed into Name-Setup.exe")
	f.format = fs.String("format", "", "with --target linux, what to make of the install tree: `formats` from tar, deb and rpm, comma-separated, replacing linux.formats")
	f.tags = fs.String("tags", "", "build `tags`, comma-separated, replacing build.tags")
	f.ldflags = fs.String("ldflags", "", "linker `flags` after -s -w, replacing build.ldflags")
	f.renderer = fs.String("renderer", "", "graphics driver implementation: `go` (default) or zzfx (native Metal/DX12/Vulkan), replacing build.renderer")
	f.mac = macFlags{
		identity:     fs.String("identity", "", "sign the macOS bundle as `identity`, replacing macos.signing_identity; - signs ad hoc"),
		p12File:      fs.String("p12-file", "", "sign with the PKCS#12 certificate in `file`, replacing macos.p12_file"),
		p12Password:  fs.String("p12-password-file", "", "read the certificate's password from `file`, replacing macos.p12_password_file"),
		notarize:     fs.Bool("notarize", false, "notarize and staple what --target macos makes, replacing macos.notarize"),
		notaryProf:   fs.String("notary-profile", "", "notarize with the notarytool keychain `profile`, replacing macos.notary.profile"),
		apiKeyFile:   fs.String("api-key-file", "", "notarize with the App Store Connect API key in `file`, replacing macos.notary.api_key_file"),
		appleID:      fs.String("apple-id", "", "notarize as the Apple `ID`, replacing macos.notary.apple_id"),
		teamID:       fs.String("team-id", "", "the Apple ID's `team`, replacing macos.notary.team_id"),
		dmg:          fs.Bool("dmg", false, "also make Name.dmg; --dmg=false skips the one [macos.dmg] asks for"),
		pkg:          fs.Bool("pkg", false, "also make the installer Name.pkg; --pkg=false skips the one [macos.pkg] asks for"),
		isSet:        f.isSet,
		macOnlyFlags: []string{"dylib", "identity", "p12-file", "p12-password-file", "notarize", "notary-profile", "api-key-file", "apple-id", "team-id", "dmg", "pkg"},
	}
	return f
}

func (f *buildFlags) optStr(name string, p *string) *string {
	if f.isSet(name) {
		v := *p
		return &v
	}
	return nil
}

func (f *buildFlags) optBool(name string, p *bool) *bool {
	if f.isSet(name) {
		v := *p
		return &v
	}
	return nil
}

// run is the build command once its flags are parsed.
func (f *buildFlags) run(ctx context.Context, pos, rest []string) error {
	if len(pos) > 1 || len(rest) > 0 {
		fmt.Fprintln(os.Stderr, "ggui build: takes one package")
		return errUsage
	}
	arg := ""
	if len(pos) == 1 {
		arg = pos[0]
	}
	proj, err := project.Open(".", arg, *f.cfgPath)
	if err != nil {
		return err
	}
	if f.isSet("version") {
		if err := config.ValidateVersion(*f.version); err != nil {
			return fmt.Errorf("--version: %w", err)
		}
		proj.Config.App.Version = *f.version
	}
	cfg := proj.Config
	b := &build.Builder{
		Proj:              proj,
		Version:           cfg.App.Version,
		Out:               *f.out,
		Tags:              cfg.Build.Tags,
		LDFlags:           cfg.Build.LDFlags,
		RendererFlagSet:   f.isSet("renderer"),
		Universal:         cfg.MacOS.Universal || *f.universal,
		Console:           cfg.Windows.Console,
		Installer:         f.optBool("installer", f.installer),
		InstallerPkg:      f.optStr("installer-pkg", f.installerPkg),
		InstallerExtraDir: *f.installerExtraDir,
		ReportOut:         reportOut,
	}
	if f.isSet("tags") {
		b.Tags = splitTags(*f.tags)
	}
	if f.isSet("ldflags") {
		b.LDFlags = *f.ldflags
	}
	b.ZZFX, b.Tags, err = zzfxlib.ResolveRenderer(cfg.Build.Renderer, *f.renderer, f.isSet("renderer"), b.Tags)
	if err != nil {
		return err
	}
	if f.isSet("console") {
		b.Console = *f.console
	}
	lo, err := b.PlanTarget(ctx, *f.tgt)
	if err != nil {
		return err
	}
	if err := f.checkTarget(b, *f.tgt); err != nil {
		return err
	}
	b.Mac = build.MacOSOptions{
		Dylibs:          f.dylibs,
		Identity:        f.optStr("identity", f.mac.identity),
		P12File:         f.optStr("p12-file", f.mac.p12File),
		P12PasswordFile: f.optStr("p12-password-file", f.mac.p12Password),
		Notarize:        f.optBool("notarize", f.mac.notarize),
		NotaryProfile:   f.optStr("notary-profile", f.mac.notaryProf),
		APIKeyFile:      f.optStr("api-key-file", f.mac.apiKeyFile),
		AppleID:         f.optStr("apple-id", f.mac.appleID),
		TeamID:          f.optStr("team-id", f.mac.teamID),
		DMG:             f.optBool("dmg", f.mac.dmg),
		PKG:             f.optBool("pkg", f.mac.pkg),
	}
	if b.Main, err = resolveMain(ctx, termui.Stderr, proj, arg, lo); err != nil {
		return err
	}
	return b.Produce(ctx, *f.tgt)
}

// checkTarget refuses the flags that do not go with the target, and
// plans what a Linux build makes of its install tree.
func (f *buildFlags) checkTarget(b *build.Builder, tgt string) error {
	if *f.universal && tgt != "macos" {
		return errors.New("--universal makes a macOS bundle: add --target macos")
	}
	if tgt != "macos" {
		for _, name := range f.mac.macOnlyFlags {
			if f.mac.isSet(name) {
				return fmt.Errorf("--%s is for a macOS build: add --target macos", name)
			}
		}
	}
	if tgt != "windows" && f.isSet("console") {
		return errors.New("--console is for a Windows build: add --target windows")
	}
	if tgt != "windows" && f.isSet("installer-extra-dir") {
		return errors.New("--installer-extra-dir is for a Windows build: add --target windows")
	}
	if (f.isSet("installer") || f.isSet("installer-pkg")) && tgt != "macos" && tgt != "windows" {
		return errors.New("--installer is for a macOS or Windows build: add --target macos or --target windows")
	}
	if f.isSet("installer-pkg") && f.isSet("installer") && !*f.installer {
		return errors.New("--installer-pkg and --installer=false disagree: pass one of them")
	}
	if tgt == "macos" && f.isSet("installer-pkg") && f.mac.isSet("pkg") && !*f.mac.pkg {
		return errors.New("--installer-pkg and --pkg=false disagree: pass one of them")
	}
	if tgt == "macos" && f.isSet("installer") && f.mac.isSet("pkg") && *f.installer != *f.mac.pkg {
		return errors.New("--installer and --pkg disagree: pass one of them")
	}
	b.Formats = b.Proj.Config.Linux.Formats
	if f.isSet("format") {
		if tgt != "linux" {
			return errors.New("--format is for a Linux build: add --target linux")
		}
		formats, err := build.ParseLinuxFormats(*f.format)
		if err != nil {
			return err
		}
		b.Formats = formats
	}
	return nil
}

// defaultTarget is the bundle the host makes most use of: on macOS and
// Windows the program as people there run it, elsewhere the program
// itself.
func defaultTarget() string {
	switch runtime.GOOS {
	case "darwin":
		return "macos"
	case "windows":
		return "windows"
	}
	return "native"
}

// step runs fn as a step called title, ending in done or in what went
// wrong, which the caller returns for main to print.
func step(ctx context.Context, title, done string, fn func() error) error {
	return build.RunStep(ctx, termui.Stderr, title, done, fn)
}
