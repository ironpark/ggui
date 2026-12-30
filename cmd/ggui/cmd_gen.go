package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ironpark/ggui/cmd/ggui/internal/gen"
)

var genCmd = &command{
	name:    "gen",
	args:    "[path...]",
	summary: "generate fluent setters, return-type assertions, and model field helpers",
	help: `Gen generates symmetric fluent X/BindX setters, compile-time fluent[W]
return-type assertions, and reactive model field helpers (getters, lenses,
read-only sources, and Store bindings) from //gguigen: directive comments
and struct field tags. With no paths named, gen scans the current directory.
Paths may be files, directories, or recursive dir/... patterns.

Directives:
  //gguigen:fluent [receiver=value|pointer] [recv=w] [source=ggui.Source] [const=ggui.Const] [owner=props]
  //gguigen:prop <Name> <Type> [bind] [field=<name>] [src=<name>] [storage=auto|value|dual|source|prop]
  //gguigen:assert <Method>(<ParamTypes...>)
  //gguigen:fields [get] [lens] [read] [store]

Struct field tags are also supported:
  fill color.Color ` + "`gguigen:\"Fill,bind\"`" + `
  tags []string    ` + "`gguigen:\"readonly\"`" + `  // for //gguigen:fields (-, readonly, shallow)

With --check, gen verifies that generated files are up to date without
writing them and exits with status 1 on drift.`,
	flags: func(fs *flag.FlagSet) func(context.Context, []string, []string) error {
		checkMode := fs.Bool("check", false, "verify generated files are up to date without writing (exits 1 on drift)")
		outName := fs.String("out", gen.DefaultOutFilename, "output `file` written in each generated package directory")
		includeTests := fs.Bool("tests", false, "include *_test.go files when scanning directories")
		return func(_ context.Context, pos, rest []string) error {
			opts := gen.Options{
				Check:        *checkMode,
				OutName:      *outName,
				IncludeTests: *includeTests,
			}
			return runGen(pos, rest, opts, os.Stdout, os.Stderr)
		}
	},
}

func runGen(pos, rest []string, opts gen.Options, stdout, stderr io.Writer) error {
	if len(rest) > 0 {
		fmt.Fprintln(stderr, "ggui gen: unexpected arguments after --")
		return errUsage
	}
	res, err := gen.Run(pos, opts)
	if err != nil {
		return err
	}
	for _, d := range res.Drifted {
		if strings.HasPrefix(d.Reason, "is ") {
			fmt.Fprintf(stderr, "ggui gen: drift detected: %s %s\n", d.Path, d.Reason)
		} else {
			fmt.Fprintf(stderr, "ggui gen: drift detected: %s (%s)\n", d.Path, d.Reason)
		}
	}
	for _, p := range res.Written {
		fmt.Fprintf(stdout, "ggui gen: wrote %s\n", p)
	}
	for _, p := range res.Removed {
		fmt.Fprintf(stdout, "ggui gen: removed %s\n", p)
	}
	if len(res.Drifted) > 0 {
		return errFailed
	}
	return nil
}
