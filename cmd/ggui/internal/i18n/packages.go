package i18n

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/ironpark/ggui/cmd/ggui/internal/gotool"
)

// AddPackages reads the messages of the packages outside the project
// that pkgs name, import paths or patterns of them, found as go list
// finds them from the project.
func AddPackages(ctx context.Context, src *Sources, pkgs []string, funcs []Func) error {
	if len(pkgs) == 0 {
		return nil
	}
	for _, p := range pkgs {
		if p == "" || strings.HasPrefix(p, "-") {
			return fmt.Errorf("--package %q is not an import path", p)
		}
	}
	// A line of its own form for each package: the go command may write
	// others, of a module it downloads.
	const mark = "ggui-i18n-package"
	var out bytes.Buffer
	args := append([]string{"list", "-e", "-f", mark + "\t{{.ImportPath}}\t{{.Dir}}\t{{with .Error}}{{.Err}}{{end}}"}, pkgs...)
	if err := gotool.Run(ctx, src.Root, nil, &out, args...); err != nil {
		if errors.Is(err, gotool.ErrNoGo) {
			return err
		}
		return fmt.Errorf("go list could not find the packages of --package and i18n.packages: %s", strings.TrimSpace(out.String()))
	}
	found := 0
	for line := range strings.Lines(out.String()) {
		// The error comes last and may have tabs of its own.
		fields := strings.SplitN(strings.TrimRight(line, "\r\n"), "\t", 4)
		if len(fields) != 4 || fields[0] != mark {
			continue
		}
		path, dir, lerr := fields[1], fields[2], fields[3]
		if dir == "" {
			if lerr == "" {
				lerr = "go list found no directory for it"
			}
			return fmt.Errorf("the package %s, of --package or i18n.packages, cannot be read: %s", path, lerr)
		}
		found++
		if err := src.AddPackage(dir, path, funcs...); err != nil {
			return fmt.Errorf("the package %s must parse to be read:\n%w", path, err)
		}
	}
	if found == 0 {
		return fmt.Errorf("go list found no package for %s", strings.Join(pkgs, ", "))
	}
	return nil
}
