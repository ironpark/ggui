package build

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/ironpark/ggui/cmd/ggui/internal/gotool"
	"github.com/ironpark/ggui/cmd/ggui/internal/i18n"
	"github.com/ironpark/ggui/cmd/ggui/internal/installer"
	"github.com/ironpark/ggui/cmd/ggui/internal/macos"
	"github.com/ironpark/ggui/cmd/ggui/internal/termui"
	"github.com/ironpark/ggui/cmd/ggui/internal/zzfxlib"
)

// MacOSOptions are the CLI flag overrides for signing, notarizing and
// packaging a macOS build. A nil pointer leaves the ggui.toml setting in place.
type MacOSOptions struct {
	Dylibs          []string
	Identity        *string
	P12File         *string
	P12PasswordFile *string
	Notarize        *bool
	NotaryProfile   *string
	APIKeyFile      *string
	AppleID         *string
	TeamID          *string
	DMG             *bool
	PKG             *bool
}

func optStr(flag *string, configured string) string {
	if flag != nil {
		return *flag
	}
	return configured
}

// optFile returns a path flag's value, made absolute against the working
// directory, when it was given and non-empty, else the configured path,
// which the caller has resolved against the project.
func optFile(flag *string, configured string) string {
	if flag != nil && *flag != "" {
		if abs, err := filepath.Abs(*flag); err == nil {
			return abs
		}
	}
	return optStr(flag, configured)
}

func optBool(flag *bool, configured bool) bool {
	if flag != nil {
		return *flag
	}
	return configured
}

// signing gathers how to sign and notarize from ggui.toml, the flags,
// which take precedence, and the environment, which holds the secrets.
func (b *Builder) signing() (s macos.Signing, notarize bool, err error) {
	m, f := b.Proj.Config.MacOS, b.Mac
	pkgIdentity := m.PKG.SigningIdentity
	if desc := b.instDesc(); desc != nil && desc.MacOS.SigningIdentity != "" {
		pkgIdentity = desc.MacOS.SigningIdentity
	}
	s = macos.Signing{
		Identity:     optStr(f.Identity, m.SigningIdentity),
		Entitlements: b.Proj.Path(m.Entitlements),
		PKGIdentity:  pkgIdentity,
	}
	for _, bin := range b.Proj.Config.Build.Binaries {
		if bin.MacOSEntitlements == "" {
			continue
		}
		data, err := os.ReadFile(b.Proj.Path(bin.MacOSEntitlements))
		if err != nil {
			return s, false, fmt.Errorf("reading entitlements for %s: %w", bin.EffectiveName(), err)
		}
		if s.HelperEntitlements == nil {
			s.HelperEntitlements = make(map[string][]byte)
		}
		s.HelperEntitlements["MacOS/"+bin.EffectiveName()] = data
	}
	if s.Identity == "" {
		return s, false, errors.New(`--identity must name an identity, or "-" to sign ad hoc`)
	}
	if file := optFile(f.P12File, b.Proj.Path(m.P12File)); file != "" {
		s.P12File, s.P12Source = file, file
	} else if v := os.Getenv(m.P12Base64Env); m.P12Base64Env != "" && v != "" {
		s.P12Base64, s.P12Source = v, "$"+m.P12Base64Env
	}
	if s.HasCertificate() {
		s.P12PasswordFile = optFile(f.P12PasswordFile, b.Proj.Path(m.P12PasswordFile))
		if s.P12PasswordFile == "" && m.P12PasswordEnv != "" {
			s.P12Password = os.Getenv(m.P12PasswordEnv)
		}
	} else if f.P12PasswordFile != nil {
		return s, false, errors.New("--p12-password-file opens a certificate: give it with --p12-file, macos.p12_file or $" + m.P12Base64Env)
	}

	n := m.Notary
	timeout, err := time.ParseDuration(n.Timeout)
	if err != nil {
		return s, false, err // validated with the file
	}
	s.Notary = macos.Notary{
		Profile:     optStr(f.NotaryProfile, n.Profile),
		APIKeyFile:  optFile(f.APIKeyFile, b.Proj.Path(n.APIKeyFile)),
		AppleID:     optStr(f.AppleID, n.AppleID),
		TeamID:      optStr(f.TeamID, n.TeamID),
		PasswordVar: n.PasswordEnv,
		Staple:      n.Staple,
		Timeout:     timeout,
	}
	if n.PasswordEnv != "" {
		s.Notary.Password = os.Getenv(n.PasswordEnv)
	}
	return s, optBool(f.Notarize, m.Notarize), nil
}

// MacOS builds Name.app, signs it, and optionally creates Name.dmg and Name.pkg.
func (b *Builder) MacOS(ctx context.Context) error {
	if err := b.checkVersion(); err != nil {
		return err
	}
	if err := b.Proj.CheckIcon(); err != nil {
		return err
	}
	dir, err := b.Proj.OutDir(b.Out)
	if err != nil {
		return err
	}
	if _, err := b.ResolveInstaller(ctx, "macos"); err != nil {
		return err
	}

	// Credentials that cannot sign or notarize fail here, before the
	// build, rather than after it.
	s, notarize, err := b.signing()
	if err != nil {
		return err
	}
	sg, err := macos.NewSigner(s, notarize)
	if err != nil {
		return err
	}
	log := b.log()
	defer func() {
		if err := sg.Close(); err != nil {
			log.Warn("cleaning up after signing: %v", err)
		}
	}()
	check := log.Step("Checking how to sign", termui.QuietStart())
	err = sg.Check(ctx)
	check.Stop()
	if err != nil {
		return err
	}
	if !sg.AdHoc() {
		log.Info("Signing as %s, from %s", sg.Identity, s.Describe())
	}
	if b.wantMacOSInstaller() {
		if err := sg.CheckInstaller(ctx); err != nil {
			return err
		}
	}

	tmp, err := os.MkdirTemp("", "ggui-build-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	arch, err := b.macosArch(ctx)
	if err != nil {
		return err
	}
	frameworks := slices.Clone(b.Mac.Dylibs)
	var useZZFX bool
	if b.ZZFX {
		dylib, ok, err := b.macosZZFXDriver(ctx, tmp, arch)
		if err != nil {
			return err
		}
		if ok {
			useZZFX = true
			frameworks = append(frameworks, dylib)
		}
	}
	icon, err := b.icon(ctx, tmp)
	if err != nil {
		return err
	}
	bin, archLabel, err := b.macosBinary(ctx, tmp, arch, useZZFX)
	if err != nil {
		return err
	}
	helpers, err := b.macosHelpers(ctx, tmp, arch)
	if err != nil {
		return err
	}
	app, err := b.assembleBundle(dir, icon, bin, helpers, frameworks)
	if err != nil {
		return err
	}
	artifacts, err := b.macosArtifacts(ctx, sg, app, dir, notarize)
	if err != nil {
		return err
	}
	return b.reportMacOS(ctx, sg, app, artifacts, notarize, archLabel)
}

func (b *Builder) macosArch(ctx context.Context) (string, error) {
	if b.Universal {
		return "universal", nil
	}
	env, err := gotool.Env(ctx, b.Proj.Root, []string{"GOOS=darwin"}, "GOARCH")
	if err != nil {
		return "", err
	}
	return env["GOARCH"], nil
}

// macosZZFXDriver unpacks ggfx's prebuilt libzzfx_driver.dylib for arch
// (joining arm64 and amd64 into a universal dylib when universal) into tmp.
func (b *Builder) macosZZFXDriver(ctx context.Context, tmp, arch string) (string, bool, error) {
	dst := filepath.Join(tmp, zzfxlib.FileName("darwin"))
	if b.Universal {
		var halves []string
		for _, a := range []string{"arm64", "amd64"} {
			h := filepath.Join(tmp, "libzzfx_driver-"+a+".dylib")
			if err := zzfxlib.Extract(ctx, b.Proj.Root, "darwin", a, h); err != nil {
				return "", false, err
			}
			halves = append(halves, h)
		}
		err := b.step(ctx, "Joining arm64 and amd64 zzfx driver libraries", "Joined arm64 and amd64 zzfx driver libraries", func() error {
			return macos.Lipo(dst, halves...)
		})
		if err != nil {
			return "", false, err
		}
		return dst, true, nil
	}
	if !zzfxlib.Supported("darwin", arch) {
		b.log().Warn("the zzfx renderer is not available for darwin/%s; building with the Go renderer", arch)
		return "", false, nil
	}
	if err := zzfxlib.Extract(ctx, b.Proj.Root, "darwin", arch, dst); err != nil {
		return "", false, err
	}
	return dst, true, nil
}

// macosBinary builds the program the bundle holds: for arm64 and amd64
// joined by lipo when the build is universal, else for arch. It returns
// the program's path and the architecture label built for.
func (b *Builder) macosBinary(ctx context.Context, tmp, arch string, useZZFX bool) (bin, archLabel string, err error) {
	bin = filepath.Join(tmp, b.Main.Executable)
	releaseOpts := func(out string) gotool.BuildOptions {
		o := b.release(out)
		if useZZFX {
			o.Tags = zzfxlib.WithTags(o.Tags, false)
		} else if b.ZZFX {
			o.Tags = zzfxlib.WithoutTags(o.Tags)
		}
		return o
	}
	if b.Universal {
		var halves []string
		for _, a := range []string{"arm64", "amd64"} {
			o := releaseOpts(bin + "-" + a)
			o.GOOS, o.GOARCH = "darwin", a
			if err := b.build(ctx, o, "darwin/"+a); err != nil {
				return "", "", err
			}
			halves = append(halves, o.Output)
		}
		err := b.step(ctx, "Joining arm64 and amd64 into a universal program", "Joined arm64 and amd64 into a universal program", func() error {
			return macos.Lipo(bin, halves...)
		})
		if err != nil {
			return "", "", err
		}
		return bin, "arm64 + amd64", nil
	}
	o := releaseOpts(bin)
	o.GOOS = "darwin"
	if err := b.build(ctx, o, "darwin/"+arch); err != nil {
		return "", "", err
	}
	return bin, arch, nil
}

// macosHelpers builds each companion binary configured in [[build.binaries]]
// for darwin/arch (joining arm64 and amd64 with lipo when universal).
func (b *Builder) macosHelpers(ctx context.Context, tmp, arch string) ([]string, error) {
	if len(b.Proj.Config.Build.Binaries) == 0 {
		return nil, nil
	}
	helperDir := filepath.Join(tmp, "helpers")
	if err := os.MkdirAll(helperDir, 0o755); err != nil {
		return nil, err
	}
	var out []string
	for _, bin := range b.Proj.Config.Build.Binaries {
		name := bin.EffectiveName()
		if name == b.Main.Executable {
			return nil, fmt.Errorf("build.binaries: %q conflicts with main executable %q", name, b.Main.Executable)
		}
		dst := filepath.Join(helperDir, name)
		if b.Universal {
			var halves []string
			for _, a := range []string{"arm64", "amd64"} {
				o := b.companionRelease(bin, dst+"-"+a)
				o.GOOS, o.GOARCH = "darwin", a
				if err := b.buildCompanion(ctx, name, o, "darwin/"+a); err != nil {
					return nil, err
				}
				halves = append(halves, o.Output)
			}
			err := b.step(ctx, "Joining "+name+" into a universal program", "Joined "+name+" into a universal program", func() error {
				return macos.Lipo(dst, halves...)
			})
			if err != nil {
				return nil, err
			}
		} else {
			o := b.companionRelease(bin, dst)
			o.GOOS = "darwin"
			if err := b.buildCompanion(ctx, name, o, "darwin/"+arch); err != nil {
				return nil, err
			}
		}
		out = append(out, dst)
	}
	return out, nil
}

// assembleBundle puts the program in Name.app in dir, with the icon,
// any bundled helper executables and framework libraries, and the
// Info.plist keys [macos.plist] and the translation catalogs give, and
// returns the bundle's path.
func (b *Builder) assembleBundle(dir, icon, bin string, helpers, frameworks []string) (string, error) {
	cfg := b.Proj.Config
	log := b.log()
	appName := b.Main.Name + ".app"
	extra, langs := PlistExtra(b.Proj.Root, cfg.MacOS.Plist)
	if langs != nil {
		log.Info("Info.plist names the localizations %s, from the translation catalogs", strings.Join(langs, ", "))
	}
	assemble := log.Step("Assembling " + appName)
	app, warnings, err := macos.Assemble(macos.Bundle{
		Name: b.Main.Name, Executable: b.Main.Executable, ID: b.Main.ID,
		Version:              b.version(),
		MinimumSystemVersion: cfg.MacOS.MinimumSystemVersion,
		Category:             cfg.MacOS.Category,
		Extra:                extra,
		Binary:               bin,
		Helpers:              helpers,
		Frameworks:           frameworks,
		Icon:                 icon,
		IconName:             b.Proj.Path(cfg.App.Icon),
		IconInset:            cfg.MacOS.IconInset,
		OutDir:               dir,
	})
	if err != nil {
		assemble.Fail("Assembling " + appName + " failed")
		return "", err
	}
	assemble.Done("Assembled " + appName)
	for _, w := range warnings {
		log.Warn("%s", w)
	}
	if b.Main.ID != cfg.App.ID {
		log.Warn("app.id is not set, so the bundle is %s; set it in ggui.toml before shipping, since macOS keys settings and permissions to it", b.Main.ID)
	}
	return app, nil
}

// macosArtifacts signs the bundle, notarizes it when asked, and makes
// the disk image and the installer package when their flags or the
// configuration ask for them. It returns the bundle and what was made
// beside it, in order.
func (b *Builder) macosArtifacts(ctx context.Context, sg *macos.Signer, app, dir string, notarize bool) ([]string, error) {
	if _, err := b.sign(ctx, sg, app); err != nil {
		return nil, err
	}
	log := b.log()
	if sg.AdHoc() {
		log.Note("%s", log.Dim("which macOS runs as it is, but opens once downloaded only after Open Anyway in System Settings; set macos.signing_identity and notarize to ship it to others"))
	}
	artifacts := []string{app}
	if notarize {
		if err := b.notarize(ctx, sg, app); err != nil {
			return nil, err
		}
	}
	cfg := b.Proj.Config
	if optBool(b.Mac.DMG, cfg.MacOS.DMG.Make) {
		out, err := b.macosDMG(ctx, sg, app, dir, notarize)
		if err != nil {
			return nil, err
		}
		artifacts = append(artifacts, out)
	}
	if b.wantMacOSInstaller() {
		out, err := b.macosPKG(ctx, sg, app, dir, notarize)
		if err != nil {
			return nil, err
		}
		artifacts = append(artifacts, out)
	}
	return artifacts, nil
}

// macosDMG makes Name.dmg holding the bundle, signed and notarized as
// the bundle was unless the signature is ad hoc.
func (b *Builder) macosDMG(ctx context.Context, sg *macos.Signer, app, dir string, notarize bool) (string, error) {
	d := b.Proj.Config.MacOS.DMG
	out := filepath.Join(dir, b.Main.Name+".dmg")
	title := d.Title
	if title == "" {
		title = b.Main.Name
	}
	err := b.step(ctx, "Making "+filepath.Base(out), "Made "+filepath.Base(out), func() error {
		return macos.MakeDMG(ctx, macos.DMG{
			App: app, Out: out, Title: title,
			Icon: b.Proj.Path(d.Icon), Background: b.Proj.Path(d.Background),
			Width: d.Window.Width, Height: d.Window.Height,
			IconSize: d.IconSize, LabelSize: d.LabelSize,
			AppPosition: d.AppPosition, ApplicationsPosition: d.ApplicationsPosition,
			FS: d.FS, Format: d.Format,
		})
	})
	if err != nil {
		return "", err
	}
	// An ad hoc signature on a disk image means nothing to another
	// Mac, and the app inside is signed already.
	if !sg.AdHoc() {
		if _, err := b.sign(ctx, sg, out); err != nil {
			return "", err
		}
		if notarize {
			if err := b.notarize(ctx, sg, out); err != nil {
				return "", err
			}
		}
	}
	return out, nil
}

// macosPKG makes the installer Name.pkg, signed and notarized as the
// bundle was; an ad hoc app leaves it unsigned, which macOS opens only
// after a warning.
func (b *Builder) macosPKG(ctx context.Context, sg *macos.Signer, app, dir string, notarize bool) (string, error) {
	cfg := b.Proj.Config
	m := cfg.MacOS
	installLoc := m.PKG.InstallLocation
	scripts := m.PKG.Scripts
	licPath := b.Proj.Path(m.PKG.License)
	licText := ""
	if desc := b.instDesc(); desc != nil {
		if desc.MacOS.InstallLocation != "" {
			installLoc = desc.MacOS.InstallLocation
		}
		if desc.MacOS.Scripts != "" {
			scripts = desc.MacOS.Scripts
		}
		if desc.MacOS.License != "" {
			licText = desc.MacOS.License
			licPath = ""
		} else if desc.MacOS.LicenseFile != "" {
			licPath = b.Proj.Path(desc.MacOS.LicenseFile)
		}
	}
	spec := installer.Spec{
		Name:        b.Main.Name,
		Executable:  b.Main.Executable,
		ID:          b.Main.ID,
		Version:     b.version(),
		ProjectDir:  b.Proj.Root,
		Artifact:    app,
		OutDir:      dir,
		License:     licPath,
		LicenseText: licText,
		MacOS: installer.MacOSOptions{
			MinOS:           m.MinimumSystemVersion,
			InstallLocation: installLoc,
			Scripts:         b.Proj.Path(scripts),
		},
	}
	out, err := b.buildInstaller(ctx, macos.PKGBuilder{}, spec)
	if err != nil {
		return "", err
	}
	signed, err := b.sign(ctx, sg, out)
	if err != nil {
		return "", err
	}
	if !signed {
		b.log().Warn("The installer is not signed, since the app is signed ad hoc; macOS opens an unsigned installer only after a warning")
	} else if notarize {
		if err := b.notarize(ctx, sg, out); err != nil {
			return "", err
		}
	}
	return out, nil
}

// reportMacOS verifies what was built when the signature is not ad hoc,
// and prints the bundle and what was made beside it.
func (b *Builder) reportMacOS(ctx context.Context, sg *macos.Signer, app string, artifacts []string, notarize bool, arch string) error {
	if !sg.AdHoc() {
		if err := b.verifyAll(ctx, artifacts, notarize); err != nil {
			return err
		}
		if !notarize {
			b.log().Warn("Not notarized, so Gatekeeper refuses it on other Macs; add --notarize, or macos.notarize = true, to ship it")
		}
	}
	if err := b.report(app, "macOS "+arch); err != nil {
		return err
	}
	for _, a := range artifacts[1:] {
		if err := b.report(a, "macOS "+arch); err != nil {
			return err
		}
	}
	return nil
}

// PlistExtra returns the Info.plist keys [macos.plist] sets, with
// CFBundleLocalizations, when it does not set that, made from the
// languages of the translation catalogs below root, found as ggui i18n
// check finds them: the development language, en, first, then the rest
// sorted. macOS shows the app's menus and dialogs, the ones it draws, in
// a language only when the bundle names it. It also returns the languages
// it named, or nil when it named none.
func PlistExtra(root string, plist map[string]any) (map[string]any, []string) {
	if _, set := plist["CFBundleLocalizations"]; set {
		return plist, nil
	}
	// A Go file that does not parse fails the build; the catalogs found
	// before it are as good as any.
	catalogs, _ := i18n.FindCatalogs(root, i18n.DefaultGlobs)
	if len(catalogs) == 0 {
		return plist, nil
	}
	found := i18n.Langs(catalogs)
	if len(found) == 0 {
		return plist, nil
	}
	found = slices.DeleteFunc(found, func(l string) bool { return l == "en" })
	slices.Sort(found)
	langs := append([]string{"en"}, found...)
	extra := maps.Clone(plist)
	if extra == nil {
		extra = map[string]any{}
	}
	list := make([]any, len(langs))
	for i, l := range langs {
		list[i] = l
	}
	extra["CFBundleLocalizations"] = list
	return extra, langs
}

// sign signs path as a step, reporting whether it was signed: a step that
// signs nothing, as away from a Mac, ends without a word.
func (b *Builder) sign(ctx context.Context, sg *macos.Signer, path string) (bool, error) {
	title := "Signing " + filepath.Base(path)
	s := b.log().Step(title)
	signed, err := sg.Sign(ctx, path)
	switch {
	case err != nil && ctx.Err() != nil:
		s.Warn("Interrupted: " + title)
	case err != nil:
		s.Fail(title + " failed")
	case !signed:
		s.Stop()
	case sg.AdHoc():
		s.Done("Signed " + filepath.Base(path) + " ad hoc")
	default:
		s.Done("Signed " + filepath.Base(path) + " as " + sg.Identity)
	}
	return signed, err
}

// notarize notarizes path, saying so, since it takes minutes.
func (b *Builder) notarize(ctx context.Context, sg *macos.Signer, path string) error {
	what := "Notarized"
	if sg.Staples() {
		what += " and stapled"
	}
	name := filepath.Base(path)
	return b.step(ctx, "Notarizing "+name+"; Apple's notary service usually takes a few minutes", what+" "+name, func() error {
		return sg.Notarize(ctx, path)
	})
}

// verifyAll checks each artifact as a release, printing what was found,
// and fails when a check does.
func (b *Builder) verifyAll(ctx context.Context, artifacts []string, notarized bool) error {
	var failed []string
	log := b.log()
	for _, a := range artifacts {
		s := log.Step("Verifying " + filepath.Base(a))
		r, fails := macos.Verify(ctx, a, notarized)
		if len(fails) > 0 {
			s.Fail("Verified " + filepath.Base(a) + ": " + fmt.Sprint(len(fails)) + " failed")
		} else {
			s.Done("Verified " + filepath.Base(a))
		}
		// The report's first line names the artifact; its checks follow.
		if _, checks, ok := strings.Cut(r, "\n"); ok && checks != "" {
			log.Printf("%s", log.Dim(checks))
		}
		for _, c := range fails {
			failed = append(failed, fmt.Sprintf("%s: %s: %s", filepath.Base(a), c.Name, c.Detail))
		}
	}
	if len(failed) > 0 {
		return fmt.Errorf("what was built failed verification:\n  %s", strings.Join(failed, "\n  "))
	}
	return nil
}
