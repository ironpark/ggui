package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/ironpark/ggui/cmd/ggui/internal/vet"
)

var vetCmd = &command{
	name:    "vet",
	args:    "[path...]",
	summary: "run static checks for common ggui mistakes",
	help: `Vet scans Go source files with stdlib-only go/types static checks for
ggui-specific mistakes. Exits 0 when clean, 1 when diagnostics are found, and 2
on usage, parse, or I/O errors. With no paths named, vet checks the current
directory (non-recursively). Paths may be files, directories, or recursive
dir/... patterns.

Checks:
  paintdirect      direct child.Paint(dst, ...) instead of dst.Paint(child, ...)
  snapshotread     signal.Get() read directly inside untracked builder closures
  offthread        signal.Set()/Update() or Store.Edit() inside a goroutine without Post(...)
  ctxescape        turn-bound tokens (Build, Read, UI, Layout, Paint, Mount) escaping
  sourcefmt        Textf/Captionf/Titlef/Headingf/Monof/Sprintf args, count, or verb mismatch
  discardedwidget  discarded fluent widget builder or value-setter results
  discardedfluent  discarded immutable value-fluent results (Entry, Theme, i18n, Env, Constraints)
  misplacedrole    Expanded/Flexible/Flex/Shrinkable/Spacer outside Row/Column
  missingname      ui.*With controls (ButtonWith, ToggleWith, MenuWith, NavigationMenuLinkWith) without Name/BindName
  selfchild        mount-time builders (View, Reactive, Component, If, Each, ...) returning the variable assigned to`,
	flags: func(fs *flag.FlagSet) func(context.Context, []string, []string) error {
		includeTests := fs.Bool("tests", false, "analyze *_test.go files as well")
		return func(_ context.Context, pos, rest []string) error {
			return runVet(pos, rest, vet.Options{IncludeTests: *includeTests}, os.Stdout, os.Stderr)
		}
	},
}

func runVet(pos, rest []string, opts vet.Options, stdout, stderr io.Writer) error {
	if len(rest) > 0 {
		fmt.Fprintln(stderr, "ggui vet: unexpected arguments after --")
		return errUsage
	}
	diags, err := vet.AnalyzePaths(pos, opts)
	if err != nil {
		return &exitError{code: 2, err: err}
	}
	for _, d := range diags {
		fmt.Fprintln(stdout, d.String())
	}
	if len(diags) > 0 {
		return errFailed
	}
	return nil
}
