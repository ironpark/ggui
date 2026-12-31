// Package build orchestrates release builds for macOS, Windows, Linux, web
// and native targets.
package build

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ironpark/ggui/cmd/ggui/internal/config"
	"github.com/ironpark/ggui/cmd/ggui/internal/gotool"
	"github.com/ironpark/ggui/cmd/ggui/internal/installer"
	"github.com/ironpark/ggui/cmd/ggui/internal/linux"
	"github.com/ironpark/ggui/cmd/ggui/internal/project"
	"github.com/ironpark/ggui/cmd/ggui/internal/svgicon"
	"github.com/ironpark/ggui/cmd/ggui/internal/termui"
	"github.com/ironpark/ggui/cmd/ggui/internal/web"
	"github.com/ironpark/ggui/cmd/ggui/internal/windows"
	"github.com/ironpark/ggui/cmd/ggui/internal/zzfxlib"
)

// buildIDVar is the variable of the ggui package the linker sets to the
// app's ID, which the program then knows itself by: on X11 its window
// class, which a desktop matches to the desktop entry of that name.
const buildIDVar = "github.com/ironpark/ggui.buildID"

// ResolvedInstaller caches the discovered Go installer package and its
// build-time description so multi-target releases inspect it only once.
type ResolvedInstaller struct {
	Package     *installer.Package
	Description *installer.Description
}

// Builder holds the resolved inputs for building one target.
type Builder struct {
	Proj              *project.Project
	Main              *project.Main
	Version           string // overrides Proj.Config.App.Version when non-empty
	Out               string
	Tags              []string
	LDFlags           string
	ZZFX              bool // build with ggfx's zzfx native graphics driver
	RendererFlagSet   bool // --renderer was passed on the command line
	Universal         bool
	Mac               MacOSOptions
	Installer         *bool   // nil when --installer was not set
	InstallerPkg      *string // nil when --installer-pkg was not set
	InstallerExtraDir string  // value of --installer-extra-dir
	ResolvedInstaller *ResolvedInstaller
	Console           bool     // link a Windows program for the console
	Arch              string   // the GOARCH of a Windows or Linux build
	Formats           []string // what a Linux build makes of its tree

	// WebView2Files are the WebView2Loader.dll and its license a Windows
	// build put beside the program, none when it needs no loader.
	WebView2Files []string

	// Log is where progress, warnings and steps are written; defaults to termui.Stderr.
	Log *termui.Output
	// ReportOut is where built artifact paths are printed; defaults to os.Stdout.
	ReportOut io.Writer
}

func (b *Builder) log() *termui.Output {
	if b.Log != nil {
		return b.Log
	}
	return termui.Stderr
}

func (b *Builder) reportOut() io.Writer {
	if b.ReportOut != nil {
		return b.ReportOut
	}
	return os.Stdout
}

func (b *Builder) version() string {
	if b.Version != "" {
		return b.Version
	}
	return b.Proj.Config.App.Version
}

func (b *Builder) checkVersion() error {
	if b.Version != "" {
		return config.ValidateVersion(b.Version)
	}
	return nil
}

func (b *Builder) instPkg() *installer.Package {
	if b.ResolvedInstaller == nil {
		return nil
	}
	return b.ResolvedInstaller.Package
}

func (b *Builder) instDesc() *installer.Description {
	if b.ResolvedInstaller == nil {
		return nil
	}
	return b.ResolvedInstaller.Description
}

// PlanTarget works out the go command's environment for the target, and
// the architecture a Windows or Linux build is for.
func (b *Builder) PlanTarget(ctx context.Context, tgt string) (gotool.ListOptions, error) {
	lo := gotool.ListOptions{Tags: b.Tags}
	switch tgt {
	case "macos":
		lo.GOOS = "darwin"
	case "windows":
		// The architecture is resolved first, as the files the
		// package is built from, its .syso files among them,
		// depend on it.
		env, err := gotool.Env(ctx, b.Proj.Root, []string{"GOOS=windows"}, "GOARCH")
		if err != nil {
			return lo, err
		}
		b.Arch = env["GOARCH"]
		if !slices.Contains(windows.Arches, b.Arch) {
			return lo, fmt.Errorf("GOARCH=%s: ggui builds Windows programs for %s; set GOARCH to one of them", b.Arch, strings.Join(windows.Arches, ", "))
		}
		lo.GOOS, lo.GOARCH = "windows", b.Arch
	case "linux":
		env, err := gotool.Env(ctx, b.Proj.Root, []string{"GOOS=linux"}, "GOARCH")
		if err != nil {
			return lo, err
		}
		b.Arch = env["GOARCH"]
		if !slices.Contains(linux.Arches, b.Arch) {
			return lo, fmt.Errorf("GOARCH=%s: ggui packages Linux programs for %s; set GOARCH to one of them", b.Arch, strings.Join(linux.Arches, ", "))
		}
		lo.GOOS, lo.GOARCH = "linux", b.Arch
	case "web":
		lo.GOOS, lo.GOARCH = "js", "wasm"
	case "native":
	default:
		return lo, fmt.Errorf("unknown --target %q: use macos, windows, linux, web or native", tgt)
	}
	return lo, nil
}

// Produce runs the build for the target.
func (b *Builder) Produce(ctx context.Context, tgt string) error {
	if err := b.checkVersion(); err != nil {
		return err
	}
	switch tgt {
	case "macos":
		return b.MacOS(ctx)
	case "windows":
		return b.Windows(ctx)
	case "linux":
		return b.Linux(ctx)
	case "web":
		return b.Web(ctx)
	default:
		return b.Native(ctx)
	}
}

// ResolveInstaller discovers any Go installer package (from --installer-pkg,
// build.installer, or conventional ./cmd/installer or ./installer) and reads
// its build-time Description via GGUI_INSTALLER_DESCRIBE.
func (b *Builder) ResolveInstaller(ctx context.Context, tgt string) (*ResolvedInstaller, error) {
	if b.ResolvedInstaller != nil {
		return b.ResolvedInstaller, nil
	}
	res := &ResolvedInstaller{}
	if b.Installer != nil && !*b.Installer {
		b.ResolvedInstaller = res
		return res, nil
	}
	if tgt == "macos" && b.Mac.PKG != nil && !*b.Mac.PKG {
		b.ResolvedInstaller = res
		return res, nil
	}
	mainDir := ""
	if b.Main != nil {
		mainDir = b.Main.Dir
	}
	pkgFlag := ""
	if b.InstallerPkg != nil {
		pkgFlag = *b.InstallerPkg
	}
	pkg, err := installer.Discover(ctx, b.Proj.Root, mainDir, b.Proj.Config.Build.Installer, pkgFlag)
	if err != nil {
		return nil, err
	}
	if pkg == nil {
		b.ResolvedInstaller = res
		return res, nil
	}
	res.Package = pkg
	label := shortPath(pkg.Dir)
	if label == "" {
		label = pkg.Arg
	}
	log := b.log()
	var desc *installer.Description
	err = b.step(ctx, "Reading installer "+label, "Read installer "+label, func() error {
		var err error
		desc, err = installer.Describe(ctx, b.Proj.Root, pkg, func(format string, args ...any) {
			log.Println(log.Dim(fmt.Sprintf(format, args...)))
		}, log)
		return err
	})
	if err != nil {
		return nil, err
	}
	res.Description = desc
	b.ResolvedInstaller = res
	return res, nil
}

func (b *Builder) wantMacOSInstaller() bool {
	if b.Mac.PKG != nil {
		return *b.Mac.PKG
	}
	if b.Installer != nil {
		return *b.Installer
	}
	if b.InstallerPkg != nil {
		return true
	}
	if desc := b.instDesc(); desc != nil && desc.MacOS.Enabled {
		return true
	}
	return b.Proj.Config.MacOS.PKG.Make
}

func (b *Builder) wantWindowsInstaller() bool {
	if b.Installer != nil {
		return *b.Installer
	}
	if b.InstallerPkg != nil {
		return true
	}
	if desc := b.instDesc(); desc != nil {
		return desc.Windows.Enabled
	}
	return false
}

// buildInstaller runs an installer.Builder as a step and logs any warnings.
func (b *Builder) buildInstaller(ctx context.Context, ib installer.Builder, spec installer.Spec) (string, error) {
	out := ib.OutputPath(spec)
	var res installer.Result
	err := b.step(ctx, "Making "+filepath.Base(out), "Made "+filepath.Base(out), func() error {
		var err error
		res, err = ib.Build(ctx, spec)
		return err
	})
	if err != nil {
		return "", err
	}
	log := b.log()
	for _, w := range res.Warnings {
		log.Warn("%s", w)
	}
	return res.Path, nil
}

// release returns the options every release build shares: stripped, the
// app's ID set in the ggui package, after build.ldflags so that it is
// the ID the files of a bundle are named for.
func (b *Builder) release(output string) gotool.BuildOptions {
	ld := "-s -w"
	if b.LDFlags != "" {
		ld += " " + b.LDFlags
	}
	ld += " -X " + buildIDVar + "=" + b.Main.ID
	return gotool.BuildOptions{
		Dir: b.Proj.Root, Package: b.Main.Package, Output: output,
		Tags: b.Tags, LDFlags: ld, Trimpath: true,
	}
}

// companionRelease returns release build options for a companion binary
// configured in [[build.binaries]]. It inherits build.ldflags / --ldflags
// unless the entry sets its own, strips zzfx graphics renderer tags, and
// omits the main app's buildIDVar linker flag.
func (b *Builder) companionRelease(bin config.Binary, output string) gotool.BuildOptions {
	ld := "-s -w"
	extraLD := b.LDFlags
	if bin.LDFlags != "" {
		extraLD = bin.LDFlags
	}
	if extraLD != "" {
		ld += " " + extraLD
	}
	tags := bin.Tags
	if len(tags) == 0 {
		tags = zzfxlib.WithoutTags(b.Tags)
	}
	return gotool.BuildOptions{
		Dir: b.Proj.Root, Package: bin.Package, Output: output,
		Tags: tags, LDFlags: ld, Trimpath: true,
	}
}

// buildCompanion compiles a companion binary for target, logging the go
// command line and step label with the binary's name.
func (b *Builder) buildCompanion(ctx context.Context, name string, o gotool.BuildOptions, target string) error {
	log := b.log()
	if o.Stderr == nil {
		o.Stderr = log
	}
	log.Println(log.Dim(o.String()))
	return b.step(ctx, "Compiling "+name+" for "+target, "Compiled "+name+" for "+target, func() error {
		return gotool.Build(ctx, o)
	})
}

// build compiles for target, GOOS/GOARCH, as a step under the go command
// line it runs.
func (b *Builder) build(ctx context.Context, o gotool.BuildOptions, target string) error {
	log := b.log()
	if o.Stderr == nil {
		o.Stderr = log
	}
	log.Println(log.Dim(o.String()))
	return b.step(ctx, "Compiling for "+target, "Compiled for "+target, func() error {
		return gotool.Build(ctx, o)
	})
}

// RunStep runs fn as a step called title on log, ending in done or in what
// went wrong, which the caller returns to report.
func RunStep(ctx context.Context, log *termui.Output, title, done string, fn func() error) error {
	if log == nil {
		log = termui.Stderr
	}
	s := log.Step(title)
	err := fn()
	switch {
	case err != nil && ctx.Err() != nil:
		s.Warn("Interrupted: " + title)
	case err != nil:
		s.Fail(title + " failed")
	default:
		s.Done(done)
	}
	return err
}

func (b *Builder) step(ctx context.Context, title, done string, fn func() error) error {
	return RunStep(ctx, b.log(), title, done, fn)
}

// icon returns the PNG the icons are made from, "" for none: app.icon
// itself, or for an SVG the PNG drawn from it in dir by the project's
// svgx.
func (b *Builder) icon(ctx context.Context, dir string) (string, error) {
	path := b.Proj.Path(b.Proj.Config.App.Icon)
	if path == "" || !svgicon.Is(path) {
		return path, nil
	}
	out := filepath.Join(dir, "icon.png")
	log := b.log()
	name := filepath.Base(path)
	size := fmt.Sprintf("%d×%d", svgicon.Size, svgicon.Size)
	return out, b.step(ctx, "Drawing "+name+" at "+size+" with the project's svgx", "Drew "+name+" at "+size, func() error {
		return svgicon.Draw(ctx, svgicon.Options{
			Dir: b.Proj.Root, SVG: path, Name: b.Proj.Config.App.Icon, Out: out,
			Logf:   func(format string, args ...any) { log.Println(log.Dim(fmt.Sprintf(format, args...))) },
			Stderr: log,
		})
	})
}

// report says what was built on the log stream, and prints its path on
// ReportOut, where a script can take it.
func (b *Builder) report(path, what string) error {
	size := ""
	if fi, err := os.Stat(path); err == nil && !fi.IsDir() {
		size = ", " + web.MB(fi.Size())
	}
	log := b.log()
	log.Success("Built %s (%s%s)", log.Cyan(shortPath(path)), what, size)
	_, err := fmt.Fprintln(b.reportOut(), path)
	return err
}

// shortPath names dir relative to the working directory when it is below it.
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

// targetLabel names the package for messages: its directory relative to the
// working directory when it is below it, its import path otherwise.
func targetLabel(m *project.Main) string {
	if wd, err := os.Getwd(); err == nil {
		if rel, err := filepath.Rel(wd, m.Dir); err == nil && rel == "." {
			return "."
		} else if err == nil && filepath.IsLocal(rel) {
			return "./" + filepath.ToSlash(rel)
		}
	}
	return m.ImportPath
}
