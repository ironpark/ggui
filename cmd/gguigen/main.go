// Command gguigen generates symmetric fluent X/BindX setters and compile-time
// fluent[W] return-type assertions from //gguigen: directive comments and
// struct field tags.
//
// Usage:
//
//	gguigen [-check] [-out zz_gguigen.go] [dir | file ...]
//
// Directives:
//
//	//gguigen:fluent [receiver=value|pointer] [recv=w] [source=ggui.Source] [const=ggui.Const] [owner=props]
//	//gguigen:prop <Name> <Type> [bind] [field=<name>] [src=<name>] [storage=auto|value|dual|source|prop]
//	//gguigen:assert <Method>(<ParamTypes...>)
//
// Struct field tags are also supported:
//
//	fill color.Color `gguigen:"Fill,bind"`
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const defaultOutFilename = "zz_gguigen.go"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fsFlags := flag.NewFlagSet("gguigen", flag.ContinueOnError)
	fsFlags.SetOutput(stderr)
	checkMode := fsFlags.Bool("check", false, "verify generated files are up to date without writing (exits non-zero on drift)")
	outName := fsFlags.String("out", defaultOutFilename, "output filename written in each generated package directory")
	includeTests := fsFlags.Bool("tests", false, "include *_test.go files when scanning directories")
	if err := fsFlags.Parse(args); err != nil {
		return 2
	}

	roots := fsFlags.Args()
	if len(roots) == 0 {
		roots = []string{"."}
	}

	dirFiles, err := collectTargets(roots, *outName, *includeTests)
	if err != nil {
		fmt.Fprintf(stderr, "gguigen: %v\n", err)
		return 2
	}

	dirs := make([]string, 0, len(dirFiles))
	for d := range dirFiles {
		dirs = append(dirs, d)
	}
	slices.Sort(dirs)

	drifted := false
	for _, dir := range dirs {
		files := dirFiles[dir]
		slices.Sort(files)

		generated, hasTypes, err := generateDir(dir, files)
		if err != nil {
			fmt.Fprintf(stderr, "gguigen: %v\n", err)
			return 2
		}
		if !hasTypes {
			continue
		}

		outPath := filepath.Join(dir, *outName)
		if *checkMode {
			existing, err := os.ReadFile(outPath)
			if err != nil {
				fmt.Fprintf(stderr, "gguigen: drift detected: %s (%v)\n", outPath, err)
				drifted = true
				continue
			}
			if !bytes.Equal(existing, generated) {
				fmt.Fprintf(stderr, "gguigen: drift detected: %s is out of date\n", outPath)
				drifted = true
			}
			continue
		}

		existing, err := os.ReadFile(outPath)
		if err == nil && bytes.Equal(existing, generated) {
			continue
		}
		if err := os.WriteFile(outPath, generated, 0o644); err != nil {
			fmt.Fprintf(stderr, "gguigen: write %s: %v\n", outPath, err)
			return 2
		}
		fmt.Fprintf(stdout, "gguigen: wrote %s\n", outPath)
	}

	if drifted {
		return 1
	}
	return 0
}

func collectTargets(roots []string, outName string, includeTests bool) (map[string][]string, error) {
	byDir := make(map[string][]string)
	seenFile := make(map[string]bool)

	addFile := func(path string) {
		clean := filepath.Clean(path)
		if seenFile[clean] {
			return
		}
		seenFile[clean] = true
		dir := filepath.Dir(clean)
		byDir[dir] = append(byDir[dir], clean)
	}

	for _, root := range roots {
		recursive := strings.HasSuffix(root, "/...") || root == "..."
		clean := strings.TrimSuffix(root, "/...")
		if clean == "" || clean == "..." {
			clean = "."
		}
		info, err := os.Stat(clean)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			if filepath.Base(clean) != outName {
				addFile(clean)
			}
			continue
		}
		if recursive {
			err = filepath.WalkDir(clean, func(path string, entry fs.DirEntry, walkErr error) error {
				if walkErr != nil {
					return walkErr
				}
				if entry.IsDir() {
					name := entry.Name()
					if name == ".git" || name == "vendor" || name == "testdata" || name == "third_party" {
						return filepath.SkipDir
					}
					return nil
				}
				if !shouldParseFile(entry.Name(), outName, includeTests) {
					return nil
				}
				addFile(path)
				return nil
			})
			if err != nil {
				return nil, err
			}
		} else {
			entries, err := os.ReadDir(clean)
			if err != nil {
				return nil, err
			}
			for _, entry := range entries {
				if entry.IsDir() {
					continue
				}
				if !shouldParseFile(entry.Name(), outName, includeTests) {
					continue
				}
				addFile(filepath.Join(clean, entry.Name()))
			}
		}
	}
	return byDir, nil
}

func shouldParseFile(name, outName string, includeTests bool) bool {
	if !strings.HasSuffix(name, ".go") {
		return false
	}
	if name == outName {
		return false
	}
	if !includeTests && strings.HasSuffix(name, "_test.go") {
		return false
	}
	return true
}

func generateDir(dir string, files []string) ([]byte, bool, error) {
	fset := token.NewFileSet()
	pkg := &packageSpec{Dir: dir}
	for _, filename := range files {
		src, err := os.ReadFile(filename)
		if err != nil {
			return nil, false, err
		}
		file, err := parser.ParseFile(fset, filename, src, parser.ParseComments)
		if err != nil {
			return nil, false, err
		}
		if err := parseFileSpec(fset, filename, file, pkg); err != nil {
			return nil, false, err
		}
	}
	if len(pkg.Types) == 0 {
		return nil, false, nil
	}
	out, err := emitPackage(pkg)
	if err != nil {
		return nil, false, err
	}
	return out, true, nil
}
