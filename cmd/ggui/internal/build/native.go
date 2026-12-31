package build

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ironpark/ggui/cmd/ggui/internal/gotool"
	"github.com/ironpark/ggui/cmd/ggui/internal/webview2"
	"github.com/ironpark/ggui/cmd/ggui/internal/zzfxlib"
)

// Native builds the program and any companion binaries for the go command's
// GOOS and GOARCH.
func (b *Builder) Native(ctx context.Context) error {
	if err := b.checkVersion(); err != nil {
		return err
	}
	dir, err := b.Proj.OutDir(b.Out)
	if err != nil {
		return err
	}
	env, err := gotool.Env(ctx, b.Proj.Root, nil, "GOOS", "GOARCH")
	if err != nil {
		return err
	}
	goos, goarch := env["GOOS"], env["GOARCH"]
	name := b.Main.Executable
	if goos == "windows" {
		name += ".exe"
	}
	out := filepath.Join(dir, name)
	o := b.release(out)
	if b.ZZFX {
		if zzfxlib.Supported(goos, goarch) {
			if !slices.Contains(o.Tags, zzfxlib.NoEmbedTag) {
				if _, err := zzfxlib.Prebuilt(ctx, b.Proj.Root, goos, goarch); err != nil {
					return err
				}
			}
			o.Tags = zzfxlib.WithTags(o.Tags, true)
		} else {
			b.log().Warn("the zzfx renderer is not available for %s/%s; building with the Go renderer", goos, goarch)
			o.Tags = zzfxlib.WithoutTags(o.Tags)
		}
	}
	if err := b.build(ctx, o, goos+"/"+goarch); err != nil {
		return err
	}
	var helperPaths []string
	for _, bin := range b.Proj.Config.Build.Binaries {
		hName := bin.EffectiveName()
		if goos == "windows" {
			hName += ".exe"
		}
		if strings.EqualFold(hName, name) {
			return fmt.Errorf("build.binaries: %q conflicts with main executable %q", hName, name)
		}
		hOut := filepath.Join(dir, hName)
		ho := b.companionRelease(bin, hOut)
		if err := b.buildCompanion(ctx, hName, ho, goos+"/"+goarch); err != nil {
			return err
		}
		helperPaths = append(helperPaths, hOut)
	}
	if goos == "windows" && webview2.Supported(goarch) {
		loader, err := webview2.Place(b.Proj.Config.Windows.WebView2Loader, goarch, dir, append([]string{out}, helperPaths...)...)
		if err != nil {
			return fmt.Errorf("shipping %s: %w", webview2.FileName, err)
		}
		if len(loader) > 0 {
			b.log().Note("%s", b.log().Dim("bundled "+webview2.FileName+" "+webview2.SDKVersion+" and its license beside "+name+", for its WebViews"))
		}
	}
	if err := b.report(out, goos+"/"+goarch); err != nil {
		return err
	}
	for _, hp := range helperPaths {
		if err := b.report(hp, goos+"/"+goarch); err != nil {
			return err
		}
	}
	return nil
}
