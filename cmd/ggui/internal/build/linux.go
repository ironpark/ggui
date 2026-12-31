package build

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/ironpark/ggui/cmd/ggui/internal/config"
	"github.com/ironpark/ggui/cmd/ggui/internal/linux"
	"github.com/ironpark/ggui/cmd/ggui/internal/project"
	"github.com/ironpark/ggui/cmd/ggui/internal/svgicon"
	"github.com/ironpark/ggui/cmd/ggui/internal/zzfxlib"
)

// LinuxPackage is the package name, and the program's name in /usr/bin:
// made from the app's name, else the main package's, else the last part
// of the ID.
func LinuxPackage(m *project.Main) string {
	for _, s := range []string{m.Name, m.Executable, m.ID[strings.LastIndexByte(m.ID, '.')+1:]} {
		if p := linux.PackageName(s); p != "" {
			return p
		}
	}
	return "app"
}

// ParseLinuxFormats reads --format: Linux formats, comma-separated, each once.
// An empty value makes the install tree alone.
func ParseLinuxFormats(s string) ([]string, error) {
	var out []string
	for f := range strings.SplitSeq(s, ",") {
		f = strings.ToLower(strings.TrimSpace(f))
		switch {
		case f == "":
		case !slices.Contains(config.LinuxFormats, f):
			return nil, fmt.Errorf("--format %q: the formats are %s", f, strings.Join(config.LinuxFormats, ", "))
		case !slices.Contains(out, f):
			out = append(out, f)
		}
	}
	return out, nil
}

// linuxApp is what the Linux files say about the app.
func (b *Builder) linuxApp() linux.App {
	cfg := b.Proj.Config
	l := cfg.Linux
	return linux.App{
		Name:        b.Main.Name,
		GenericName: l.GenericName,
		Summary:     l.Description,
		ID:          b.Main.ID,
		Package:     LinuxPackage(b.Main),
		Version:     b.version(),
		Arch:        b.Arch,
		Categories:  l.Categories,
		MIMETypes:   l.MIMETypes,
		Homepage:    l.Homepage,
		License:     l.License,
		Maintainer:  l.Maintainer,
	}
}

// depends returns what a package in format, deb or rpm, depends on.
func (b *Builder) depends(format string, useZZFX bool) []string {
	if format == "deb" {
		deps := b.Proj.Config.Linux.DependsDeb
		if useZZFX && slices.Equal(deps, config.DefaultDependsDeb) {
			return append(slices.Clone(deps), config.VulkanDependsDeb)
		}
		return deps
	}
	deps := b.Proj.Config.Linux.DependsRPM
	if useZZFX && slices.Equal(deps, config.DefaultDependsRPM) {
		return append(slices.Clone(deps), config.VulkanDependsRPM)
	}
	return deps
}

// recommends returns what a package in format, deb or rpm, recommends.
func (b *Builder) recommends(format string) []string {
	if format == "deb" {
		return b.Proj.Config.Linux.RecommendsDeb
	}
	return b.Proj.Config.Linux.RecommendsRPM
}

// Linux builds the install tree Package-linux-Arch: the program for
// linux/arch without cgo, as ggwd and ggfx load the system's libraries
// at run time, with its desktop entry, icons and AppStream metadata; and
// from the tree the archives asked for.
func (b *Builder) Linux(ctx context.Context) error {
	if err := b.checkVersion(); err != nil {
		return err
	}
	if err := b.Proj.CheckIcon(); err != nil {
		return err
	}
	cfg := b.Proj.Config
	dir, err := b.Proj.OutDir(b.Out)
	if err != nil {
		return err
	}
	app := b.linuxApp()

	tmp, err := os.MkdirTemp("", "ggui-build-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)

	var libs []string
	useZZFX := false
	if b.ZZFX {
		if zzfxlib.Supported("linux", b.Arch) {
			so := filepath.Join(tmp, zzfxlib.FileName("linux"))
			if err := zzfxlib.Extract(ctx, b.Proj.Root, "linux", b.Arch, so); err != nil {
				return err
			}
			libs = append(libs, so)
			useZZFX = true
		} else {
			b.log().Warn("the zzfx renderer is not available for linux/%s; building with the Go renderer", b.Arch)
		}
	}

	icon, err := b.icon(ctx, tmp)
	if err != nil {
		return err
	}
	svg := ""
	if p := b.Proj.Path(cfg.App.Icon); p != "" && svgicon.Is(p) {
		svg = p
	}

	bin := filepath.Join(tmp, app.Package)
	o := b.release(bin)
	o.GOOS, o.GOARCH = "linux", b.Arch
	o.Env = append(o.Env, "CGO_ENABLED=0")
	if useZZFX {
		o.Tags = zzfxlib.WithTags(o.Tags, false)
		o.LDFlags += " " + zzfxlib.LibraryPathLDFlag(linux.LibRelPath(app, zzfxlib.FileName("linux")))
	} else if b.ZZFX {
		o.Tags = zzfxlib.WithoutTags(o.Tags)
	}
	if err := b.build(ctx, o, "linux/"+b.Arch); err != nil {
		return err
	}
	helpers, err := b.linuxHelpers(ctx, tmp, app)
	if err != nil {
		return err
	}

	tree, err := b.linuxTree(ctx, dir, app, bin, helpers, libs, icon, svg)
	if err != nil {
		return err
	}
	archives, err := b.linuxArchives(ctx, app, tree, dir, useZZFX)
	if err != nil {
		return err
	}
	return b.reportLinux(tree, archives)
}

// reportLinux says what was built: the install tree and the archives,
// and notes when the architecture is this machine's but not amd64.
func (b *Builder) reportLinux(tree string, archives []string) error {
	log := b.log()
	if runtime.GOOS != "linux" && b.Arch == runtime.GOARCH && b.Arch != "amd64" && os.Getenv("GOARCH") == "" {
		log.Note("%s", log.Dim("for "+b.Arch+", this machine's architecture; most PCs need GOARCH=amd64"))
	}
	for _, a := range append([]string{tree}, archives...) {
		if err := b.report(a, "linux/"+b.Arch); err != nil {
			return err
		}
	}
	return nil
}

// linuxHelpers compiles each companion binary configured in [[build.binaries]]
// for linux/arch without cgo.
func (b *Builder) linuxHelpers(ctx context.Context, tmp string, app linux.App) ([]string, error) {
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
		if name == app.Package {
			return nil, fmt.Errorf("build.binaries: %q conflicts with main executable %q", name, app.Package)
		}
		dst := filepath.Join(helperDir, name)
		o := b.companionRelease(bin, dst)
		o.GOOS, o.GOARCH = "linux", b.Arch
		o.Env = append(o.Env, "CGO_ENABLED=0")
		if err := b.buildCompanion(ctx, name, o, "linux/"+b.Arch); err != nil {
			return nil, err
		}
		out = append(out, dst)
	}
	return out, nil
}

// linuxTree assembles the install tree in dir and says what the files
// leave out, returning the tree's path.
func (b *Builder) linuxTree(ctx context.Context, dir string, app linux.App, bin string, helpers, libs []string, icon, svg string) (string, error) {
	cfg := b.Proj.Config
	log := b.log()
	name := linux.TreeName(app)
	var (
		tree     string
		warnings []string
	)
	err := b.step(ctx, "Assembling "+name, "Assembled "+name, func() error {
		var err error
		tree, warnings, err = linux.Assemble(linux.Tree{
			App:       app,
			Binary:    bin,
			Helpers:   helpers,
			Libraries: libs,
			Icon:      icon,
			IconName:  b.Proj.Path(cfg.App.Icon),
			SVG:       svg,
			OutDir:    dir,
		})
		return err
	})
	if err != nil {
		return "", err
	}
	for _, w := range warnings {
		log.Warn("%s", w)
	}
	if icon == "" {
		log.Warn("app.icon is not set, so the desktop entry has no icon and desktops show a generic one")
	}
	if b.Main.ID != cfg.App.ID {
		log.Warn("app.id is not set, so the desktop entry is %s.desktop; set it in ggui.toml before shipping, since desktops match windows to entries by it", b.Main.ID)
	}
	if cfg.Linux.Maintainer == "" && slices.Contains(b.Formats, "deb") {
		log.Warn("linux.maintainer is not set, so the Debian package names a placeholder; set it to \"Name <email>\" before shipping")
	}
	return tree, nil
}

// linuxArchives makes each format of b.Formats from the tree, returning
// the files made.
func (b *Builder) linuxArchives(ctx context.Context, app linux.App, tree, dir string, useZZFX bool) ([]string, error) {
	var artifacts []string
	for _, f := range b.Formats {
		var (
			out   string
			write func() error
		)
		switch f {
		case "tar":
			out = filepath.Join(dir, linux.TarName(app))
			write = func() error { return linux.Tar(tree, out) }
		default:
			p := linux.Package{
				App:        app,
				Tree:       tree,
				Depends:    b.depends(f, useZZFX),
				Recommends: b.recommends(f),
				OutDir:     dir,
			}
			name, err := p.FileName(f)
			if err != nil {
				return nil, err
			}
			out = filepath.Join(dir, name)
			write = func() error {
				_, err := p.Make(f)
				return err
			}
		}
		if err := b.step(ctx, "Making "+filepath.Base(out), "Made "+filepath.Base(out), write); err != nil {
			return nil, err
		}
		artifacts = append(artifacts, out)
	}
	return artifacts, nil
}
