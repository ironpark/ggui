package build

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/ironpark/ggui/cmd/ggui/internal/gotool"
	"github.com/ironpark/ggui/cmd/ggui/internal/web"
	"github.com/ironpark/ggui/cmd/ggui/internal/zzfxlib"
)

// Web builds a static js/wasm bundle directory.
func (b *Builder) Web(ctx context.Context) error {
	if err := b.checkVersion(); err != nil {
		return err
	}
	cfg := b.Proj.Config
	dir := filepath.Join(b.Proj.Path(cfg.Build.Output), "web")
	if b.Out != "" {
		var err error
		if dir, err = filepath.Abs(b.Out); err != nil {
			return err
		}
	}
	title := cfg.Web.Title
	if title == "" {
		title = b.Main.Name
	}
	o := b.release("")
	log := b.log()
	if b.ZZFX {
		if b.RendererFlagSet {
			log.Warn("web builds always use WebGL; ignoring --renderer zzfx")
		}
		o.Tags = zzfxlib.WithoutTags(o.Tags)
	}
	var r *web.Result
	err := b.step(ctx, "Building for js/wasm", "Built for js/wasm", func() error {
		var err error
		r, err = web.WriteBundle(ctx, web.BundleOptions{
			Dir: o.Dir, Package: o.Package, Tags: o.Tags, LDFlags: o.LDFlags, Trimpath: true,
			WasmOpt: cfg.Web.WasmOpt,
			Logf: func(format string, args ...any) {
				// The go command line, dimmed as for the other
				// targets; then what wasm-opt and gzip had to say.
				if format == "%s" && len(args) == 1 {
					if bo, ok := args[0].(gotool.BuildOptions); ok {
						log.Println(log.Dim(bo.String()))
						return
					}
				}
				log.Info(format, args...)
			},
			Stderr: log,
			OutDir: dir,
			Title:  title,
			Base:   cfg.Web.Base,
		})
		return err
	})
	if err != nil {
		return err
	}
	log.Success("%s, %s gzipped; serve %s at %s", web.MB(r.Size), web.MB(r.GzSize), log.Cyan(dir), web.CleanBase(cfg.Web.Base))
	_, err = fmt.Fprintln(b.reportOut(), dir)
	return err
}
