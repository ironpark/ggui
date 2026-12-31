package build

import (
	"cmp"
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/ironpark/ggui/cmd/ggui/internal/installer"
	"github.com/ironpark/ggui/cmd/ggui/internal/webview2"
	"github.com/ironpark/ggui/cmd/ggui/internal/windows"
	"github.com/ironpark/ggui/cmd/ggui/internal/zzfxlib"
)

// Windows builds Name.exe: the program for windows/arch with its icon,
// version information and manifest linked in, as a GUI program unless
// asked for the console. The resources go in a .syso file in the main
// package's directory, the one place the go command links them from,
// for the build only.
//
// Signing the program comes after this, from Name.exe as it is, and is
// not done here.
func (b *Builder) Windows(ctx context.Context) error {
	if err := b.checkVersion(); err != nil {
		return err
	}
	if err := b.Proj.CheckIcon(); err != nil {
		return err
	}
	if err := windows.CheckFileName(b.Main.Name); err != nil {
		return err
	}
	dir, err := b.Proj.OutDir(b.Out)
	if err != nil {
		return err
	}
	if _, err := b.ResolveInstaller(ctx, "windows"); err != nil {
		return err
	}
	exe := b.Main.Name + ".exe"
	log := b.log()
	useZZFX := false
	if b.ZZFX {
		if zzfxlib.Supported("windows", b.Arch) {
			if _, err := zzfxlib.Prebuilt(ctx, b.Proj.Root, "windows", b.Arch); err != nil {
				return err
			}
			useZZFX = true
		} else {
			log.Warn("the zzfx renderer is not available for windows/%s; building with the Go renderer", b.Arch)
		}
	}
	tmp, err := os.MkdirTemp("", "ggui-build-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	icon, err := b.icon(ctx, tmp)
	if err != nil {
		return err
	}

	cleanup, err := b.windowsResources(ctx, exe, icon)
	if err != nil {
		return err
	}
	defer cleanup()

	o := b.release(filepath.Join(dir, exe))
	o.GOOS, o.GOARCH = "windows", b.Arch
	if useZZFX {
		o.Tags = zzfxlib.WithTags(o.Tags, false)
	} else if b.ZZFX {
		o.Tags = zzfxlib.WithoutTags(o.Tags)
	}
	if !b.Console {
		// The GUI subsystem: Windows opens no console for the program,
		// and its standard streams go nowhere unless redirected.
		o.LDFlags += " -H=windowsgui"
	}
	if err := b.build(ctx, o, "windows/"+b.Arch); err != nil {
		return err
	}
	var extraFiles []string
	var helperFiles []string
	if useZZFX {
		dll := filepath.Join(dir, zzfxlib.FileName("windows"))
		if err := zzfxlib.Extract(ctx, b.Proj.Root, "windows", b.Arch, dll); err != nil {
			return err
		}
		extraFiles = append(extraFiles, dll)
		log.Note("%s", log.Dim("bundled zzfx driver library "+shortPath(dll)+" beside "+exe))
	}
	for _, bin := range b.Proj.Config.Build.Binaries {
		hName := bin.EffectiveName() + ".exe"
		if strings.EqualFold(hName, exe) {
			return fmt.Errorf("build.binaries: %q conflicts with main executable %q", hName, exe)
		}
		hOut := filepath.Join(dir, hName)
		ho := b.companionRelease(bin, hOut)
		ho.GOOS, ho.GOARCH = "windows", b.Arch
		if err := b.buildCompanion(ctx, hName, ho, "windows/"+b.Arch); err != nil {
			return err
		}
		extraFiles = append(extraFiles, hOut)
		helperFiles = append(helperFiles, hOut)
	}
	loader, err := webview2.Place(b.Proj.Config.Windows.WebView2Loader, b.Arch, dir, append([]string{o.Output}, helperFiles...)...)
	if err != nil {
		return fmt.Errorf("shipping %s: %w", webview2.FileName, err)
	}
	b.WebView2Files = loader
	if len(loader) > 0 {
		extraFiles = append(extraFiles, loader...)
		log.Note("%s", log.Dim("bundled "+webview2.FileName+" "+webview2.SDKVersion+" and its license beside "+exe+", for its WebViews"))
	}
	if runtime.GOOS != "windows" && b.Arch == runtime.GOARCH && b.Arch != "amd64" && os.Getenv("GOARCH") == "" {
		log.Note("%s", log.Dim("for "+b.Arch+", this machine's architecture; most PCs need GOARCH=amd64"))
	}
	var setupPath string
	if b.wantWindowsInstaller() {
		spec, err := b.windowsInstallerSpec(o.Output, icon, dir, extraFiles)
		if err != nil {
			return err
		}
		setupPath, err = b.buildInstaller(ctx, windows.SetupBuilder{}, spec)
		if err != nil {
			return err
		}
	}
	if err := b.report(o.Output, "windows/"+b.Arch); err != nil {
		return err
	}
	for _, hp := range helperFiles {
		if err := b.report(hp, "windows/"+b.Arch); err != nil {
			return err
		}
	}
	if setupPath != "" {
		return b.report(setupPath, "windows/"+b.Arch)
	}
	return nil
}

// windowsInstallerSpec gathers the metadata and payload inputs for building
// Name-Setup.exe.
func (b *Builder) windowsInstallerSpec(artifact, icon, dir string, extraFiles []string) (installer.Spec, error) {
	cfg := b.Proj.Config
	log := b.log()
	desc := cmp.Or(cfg.Windows.Description, cfg.Linux.Description)
	publisher := cfg.Windows.Company
	copyright := cfg.Windows.Copyright
	homepage := cfg.Linux.Homepage
	licPath, licText := "", ""
	winOpts := installer.WindowsOptions{
		Scope:             installer.ScopeUser,
		StartMenuShortcut: true,
		DesktopShortcut:   false,
		LaunchAfter:       true,
	}
	if instDesc := b.instDesc(); instDesc != nil {
		if instDesc.Description != "" {
			desc = instDesc.Description
		}
		if instDesc.Copyright != "" {
			copyright = instDesc.Copyright
		}
		if instDesc.Windows.Publisher != "" {
			publisher = instDesc.Windows.Publisher
		}
		if instDesc.Windows.URL != "" {
			homepage = instDesc.Windows.URL
		}
		if instDesc.Windows.Scope != "" {
			winOpts.Scope = instDesc.Windows.Scope
		}
		winOpts.InstallLocation = instDesc.Windows.InstallDir
		winOpts.StartMenuShortcut = instDesc.Windows.StartMenuShortcut
		winOpts.DesktopShortcut = instDesc.Windows.DesktopShortcut
		winOpts.LaunchAfter = instDesc.Windows.LaunchAfter
		if instDesc.Windows.License != "" {
			licText = instDesc.Windows.License
		} else if instDesc.Windows.LicenseFile != "" {
			licPath = b.Proj.Path(instDesc.Windows.LicenseFile)
		}
	}
	var extraEntries map[string]string
	if b.InstallerExtraDir != "" {
		extraRoot, absErr := filepath.Abs(b.InstallerExtraDir)
		if absErr != nil {
			return installer.Spec{}, fmt.Errorf("--installer-extra-dir: %w", absErr)
		}
		fi, statErr := os.Stat(extraRoot)
		if statErr != nil {
			return installer.Spec{}, fmt.Errorf("--installer-extra-dir: %w", statErr)
		}
		if !fi.IsDir() {
			return installer.Spec{}, fmt.Errorf("--installer-extra-dir %q is not a directory", b.InstallerExtraDir)
		}
		extraEntries = map[string]string{}
		err := filepath.WalkDir(extraRoot, func(p string, d fs.DirEntry, werr error) error {
			if werr != nil {
				return werr
			}
			if d.IsDir() {
				return nil
			}
			if !d.Type().IsRegular() {
				return nil
			}
			rel, relErr := filepath.Rel(extraRoot, p)
			if relErr != nil {
				return relErr
			}
			extraEntries[filepath.ToSlash(rel)] = p
			return nil
		})
		if err != nil {
			return installer.Spec{}, fmt.Errorf("--installer-extra-dir: %w", err)
		}
	}
	return installer.Spec{
		Name:         b.Main.Name,
		Executable:   b.Main.Executable,
		ID:           b.Main.ID,
		Version:      b.version(),
		Arch:         b.Arch,
		ProjectDir:   b.Proj.Root,
		Artifact:     artifact,
		ExtraFiles:   extraFiles,
		ExtraEntries: extraEntries,
		OutDir:       dir,
		Package:      b.instPkg(),
		Description:  desc,
		Publisher:    publisher,
		Copyright:    copyright,
		Homepage:     homepage,
		Icon:         icon,
		License:      licPath,
		LicenseText:  licText,
		Windows:      winOpts,
		Logf:         func(format string, args ...any) { log.Println(log.Dim(fmt.Sprintf(format, args...))) },
		Stderr:       log,
	}, nil
}

// windowsResources writes the .syso the go command links the program's
// icon, version information and manifest from, in the main package's
// directory, for the build only; a package that links resources of its
// own keeps them.
func (b *Builder) windowsResources(ctx context.Context, exe, icon string) (func(), error) {
	cfg := b.Proj.Config
	log := b.log()

	// The linker takes one resource section per program, so a package
	// that links resources of its own is built with them.
	var theirs []string
	for _, f := range b.Main.SysoFiles {
		if f != windows.SysoName(b.Arch) && windows.HasResources(filepath.Join(b.Main.Dir, f)) {
			theirs = append(theirs, f)
		}
	}
	if len(theirs) > 0 {
		log.Info("%s links resources of its own from %s, so %s has those rather than ggui's icon, version information and manifest",
			targetLabel(b.Main), strings.Join(theirs, ", "), exe)
		return func() {}, nil
	}
	w := cfg.Windows
	r := windows.Resources{
		Arch: b.Arch, Name: b.Main.Name, Executable: b.Main.Executable, ID: b.Main.ID,
		Version:     b.version(),
		Description: w.Description, Company: w.Company, Copyright: w.Copyright,
		Icon:     icon,
		Manifest: b.Proj.Path(w.Manifest),
	}
	what := "version and manifest"
	if r.Icon != "" {
		what = "icon, " + what
	}
	var (
		path     string
		leftover bool
		remove   func() error
		warnings []string
	)
	err := b.step(ctx, "Writing the "+what+" of "+exe, "Wrote the "+what+" of "+exe, func() error {
		obj, ws, err := windows.Object(r)
		if err != nil {
			return err
		}
		warnings = ws
		path, leftover, remove, err = windows.Place(b.Main.Dir, b.Arch, obj)
		return err
	})
	if err != nil {
		return nil, err
	}
	for _, w := range warnings {
		log.Warn("%s", w)
	}
	if leftover {
		log.Note("%s", log.Dim("replacing the "+filepath.Base(path)+" a build that was stopped left behind"))
	}
	log.Note("%s", log.Dim("linked from "+shortPath(path)+", which is removed after the build"))
	// Removed however the build ends, failed or interrupted too: the
	// file belongs to this build, not to the sources.
	return func() {
		if err := remove(); err != nil {
			log.Warn("removing %s: %v; delete it before building for another target", path, err)
		}
	}, nil
}
