package pipeline

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"slices"

	"github.com/ironpark/ggui/cmd/ggui/internal/build"
	"github.com/ironpark/ggui/cmd/ggui/internal/gotool"
	"github.com/ironpark/ggui/cmd/ggui/internal/linux"
	"github.com/ironpark/ggui/cmd/ggui/internal/release"
	"github.com/ironpark/ggui/cmd/ggui/internal/termui"
	"github.com/ironpark/ggui/cmd/ggui/internal/windows"
	"github.com/ironpark/ggui/cmd/ggui/internal/zzfxlib"
)

// Arch is one build of a target.
type Arch struct {
	Target, Arch string // Arch is "universal" for a macOS build of both
}

// Builds lists the builds to make, saying which combinations a target
// has no build for.
func (p *Plan) Builds() []Arch {
	log := p.log()
	var out []Arch
	for _, t := range p.Targets {
		var have []string
		switch t {
		case "macos":
			have = []string{"amd64", "arm64"}
		case "windows":
			have = windows.Arches
		case "linux":
			have = linux.Arches
		}
		var arches []string
		for _, a := range p.Arches {
			if slices.Contains(have, a) {
				arches = append(arches, a)
			} else {
				log.Note("%s", log.Dim("no "+t+" build for "+a))
			}
		}
		// Both macOS architectures join into one universal binary via pure-Go lipo.
		if t == "macos" && slices.Contains(arches, "amd64") && slices.Contains(arches, "arm64") {
			arches = []string{"universal"}
		}
		for _, a := range arches {
			out = append(out, Arch{t, a})
		}
	}
	return out
}

// Build makes each build in its own directory under work and moves what
// it publishes to p.Dir under its release name.
func (p *Plan) Build(ctx context.Context, work string) error {
	for _, ra := range p.Builds() {
		if err := p.buildArch(ctx, work, ra); err != nil {
			return err
		}
	}
	return nil
}

// buildArch makes one build of the release in its own directory under
// work and moves what it publishes to p.Dir under its release name.
func (p *Plan) buildArch(ctx context.Context, work string, ra Arch) error {
	log := p.log()
	log.Info("%s", log.Bold("Building "+ra.Target+" "+ra.Arch))
	cfg := p.Proj.Config
	dir := filepath.Join(work, ra.Target+"-"+ra.Arch)
	b := &build.Builder{
		Proj: p.Proj, Out: dir, Tags: p.Tags, LDFlags: cfg.Build.LDFlags, ZZFX: p.ZZFX,
		Console: cfg.Windows.Console, Formats: cfg.Linux.Formats,
		Log: p.Log, ReportOut: io.Discard,
	}
	lo := gotool.ListOptions{Tags: b.Tags}
	switch ra.Target {
	case "macos":
		lo.GOOS = "darwin"
		b.Universal = ra.Arch == "universal"
	case "windows":
		lo.GOOS, lo.GOARCH, b.Arch = "windows", ra.Arch, ra.Arch
	case "linux":
		lo.GOOS, lo.GOARCH, b.Arch = "linux", ra.Arch, ra.Arch
	}
	var err error
	if b.Main, err = resolveMain(ctx, log, p.Proj, p.Arg, lo); err != nil {
		return err
	}
	if p.Main == nil {
		p.Main = b.Main
		p.Slug = release.Slug(b.Main.Name)
		if p.Slug == "" {
			p.Slug = build.LinuxPackage(b.Main)
		}
	}
	if p.Inst != nil {
		b.ResolvedInstaller = p.Inst
	} else if ra.Target == "macos" || ra.Target == "windows" {
		inst, err := b.ResolveInstaller(ctx, ra.Target)
		if err != nil {
			return err
		}
		p.Inst = inst
	}
	runBuild := func() error {
		switch ra.Target {
		case "macos":
			return p.buildMac(ctx, b, ra.Arch, dir)
		case "windows":
			return p.buildWindows(ctx, b, ra.Arch, dir)
		}
		return p.buildLinux(ctx, b, ra.Arch, dir)
	}
	if ra.Arch == "universal" {
		return runBuild()
	}
	return withGOARCH(log, ra.Arch, runBuild)
}

// withGOARCH runs fn with $GOARCH set to arch: the macOS build takes the
// architecture of a single build from the go command's environment, and
// the others then know the architecture was asked for.
func withGOARCH(log *termui.Output, arch string, fn func() error) error {
	old, had := os.LookupEnv("GOARCH")
	if err := os.Setenv("GOARCH", arch); err != nil {
		return err
	}
	defer func() {
		var err error
		if had {
			err = os.Setenv("GOARCH", old)
		} else {
			err = os.Unsetenv("GOARCH")
		}
		if err != nil {
			log.Warn("restoring $GOARCH: %v", err)
		}
	}()
	return fn()
}

// AddAsset moves path into p.Dir as name and records it as a release asset.
func (p *Plan) AddAsset(path, name, target, arch string) error {
	dst, err := release.Move(path, p.Dir, name)
	if err != nil {
		return err
	}
	p.Assets = append(p.Assets, release.Asset{Name: name, Path: dst, Target: target, Arch: arch})
	return nil
}

func (p *Plan) buildMac(ctx context.Context, b *build.Builder, arch, dir string) error {
	if err := b.MacOS(ctx); err != nil {
		return err
	}
	name := b.Main.Name
	if dmg := filepath.Join(dir, name+".dmg"); exists(dmg) {
		if err := p.AddAsset(dmg, release.MacName(p.Slug, p.Version, arch, "dmg"), "macos", arch); err != nil {
			return err
		}
	} else {
		zip := filepath.Join(dir, release.MacName(p.Slug, p.Version, arch, "zip"))
		err := build.RunStep(ctx, p.log(), "Zipping "+name+".app", "Zipped "+name+".app", func() error {
			return release.ZipDir(filepath.Join(dir, name+".app"), zip)
		})
		if err != nil {
			return err
		}
		if err := p.AddAsset(zip, filepath.Base(zip), "macos", arch); err != nil {
			return err
		}
	}
	if pkg := filepath.Join(dir, name+".pkg"); exists(pkg) {
		return p.AddAsset(pkg, release.MacName(p.Slug, p.Version, arch, "pkg"), "macos", arch)
	}
	return nil
}

func (p *Plan) buildWindows(ctx context.Context, b *build.Builder, arch, dir string) error {
	if err := b.Windows(ctx); err != nil {
		return err
	}
	zip := filepath.Join(dir, release.WindowsName(p.Slug, p.Version, arch))
	exe := b.Main.Name + ".exe"
	files := []string{filepath.Join(dir, exe)}
	if dll := filepath.Join(dir, zzfxlib.FileName("windows")); exists(dll) {
		files = append(files, dll)
	}
	files = append(files, b.WebView2Files...)
	for _, bin := range b.Proj.Config.Build.Binaries {
		if hp := filepath.Join(dir, bin.EffectiveName()+".exe"); exists(hp) {
			files = append(files, hp)
		}
	}
	err := build.RunStep(ctx, p.log(), "Zipping "+exe, "Zipped "+exe, func() error {
		return release.ZipFiles(zip, files...)
	})
	if err != nil {
		return err
	}
	if err := p.AddAsset(zip, filepath.Base(zip), "windows", arch); err != nil {
		return err
	}
	if setup := filepath.Join(dir, b.Main.Name+"-Setup.exe"); exists(setup) {
		return p.AddAsset(setup, release.WindowsSetupName(p.Slug, p.Version, arch), "windows", arch)
	}
	return nil
}

func (p *Plan) buildLinux(ctx context.Context, b *build.Builder, arch, dir string) error {
	if len(b.Formats) == 0 {
		p.log().Warn("linux.formats is empty, so the Linux build makes no file to release; add \"tar\", \"deb\" or \"rpm\"")
	}
	if err := b.Linux(ctx); err != nil {
		return err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		// The install tree is a directory; the tarball and the packages
		// beside it are what is released.
		if e.Type().IsRegular() {
			if err := p.AddAsset(filepath.Join(dir, e.Name()), e.Name(), "linux", arch); err != nil {
				return err
			}
		}
	}
	return nil
}
