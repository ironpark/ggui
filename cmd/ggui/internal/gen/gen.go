// Package gen generates symmetric fluent X/BindX setters, compile-time
// fluent[W] return-type assertions, and reactive model field lenses/getters
// from //gguigen: directive comments and struct field tags.
//
// Directives:
//
//	//gguigen:fluent [receiver=value|pointer] [recv=w] [source=ggui.Source] [const=ggui.Const] [owner=props]
//	//gguigen:prop <Name> <Type> [bind] [field=<name>] [src=<name>] [storage=auto|value|dual|source|prop]
//	//gguigen:assert <Method>(<ParamTypes...>)
//	//gguigen:fields [get] [lens] [read] [store]
//
// Struct field tags are also supported:
//
//	fill color.Color `gguigen:"Fill,bind"`       // on fluent widget structs
//	tags []string    `gguigen:"readonly"`        // on //gguigen:fields model structs (-, readonly, shallow)
package gen

import (
	"bytes"
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ironpark/ggui/cmd/ggui/internal/robustio"
)

// DefaultOutFilename is the generated file written inside each target package directory.
const DefaultOutFilename = "ggui_gen.go"

// legacyOutFilename is the previous default filename; cleaned up automatically
// when running with DefaultOutFilename if it carries the gguigen header.
const legacyOutFilename = "zz_gguigen.go"

// Options configures a code generation run.
type Options struct {
	Check        bool   // verify generated files are up to date without writing
	OutName      string // output filename in each directory (defaults to DefaultOutFilename)
	IncludeTests bool   // include *_test.go files when scanning directories
}

// Drift records an output file that is missing or out of date during a Check run.
type Drift struct {
	Path   string
	Reason string
}

// Result reports what Run wrote, removed, or found drifted.
type Result struct {
	Written []string
	Removed []string
	Drifted []Drift
}

// Run processes roots (files, directories, or dir/... patterns) according to opts.
func Run(roots []string, opts Options) (Result, error) {
	outName := opts.OutName
	if outName == "" {
		outName = DefaultOutFilename
	}
	if len(roots) == 0 {
		roots = []string{"."}
	}

	dirFiles, err := collectTargets(roots, outName, opts.IncludeTests)
	if err != nil {
		return Result{}, err
	}

	dirs := make([]string, 0, len(dirFiles))
	for d := range dirFiles {
		dirs = append(dirs, d)
	}
	slices.Sort(dirs)

	var res Result
	for _, dir := range dirs {
		files := dirFiles[dir]
		slices.Sort(files)

		generated, hasTypes, err := generateDir(dir, files)
		if err != nil {
			return res, err
		}

		outPath := filepath.Join(dir, outName)
		if !hasTypes {
			if err := reconcileStaleOut(outPath, "is stale (no gguigen types remain)", opts.Check, &res); err != nil {
				return res, err
			}
			if outName == DefaultOutFilename {
				if err := reconcileStaleOut(filepath.Join(dir, legacyOutFilename), "is stale (renamed to ggui_gen.go)", opts.Check, &res); err != nil {
					return res, err
				}
			}
			continue
		}
		if opts.Check {
			existing, err := os.ReadFile(outPath)
			if err != nil {
				res.Drifted = append(res.Drifted, Drift{Path: outPath, Reason: err.Error()})
			} else if !bytes.Equal(existing, generated) {
				res.Drifted = append(res.Drifted, Drift{Path: outPath, Reason: "is out of date"})
			}
			if outName == DefaultOutFilename {
				if err := reconcileStaleOut(filepath.Join(dir, legacyOutFilename), "is stale (renamed to ggui_gen.go)", true, &res); err != nil {
					return res, err
				}
			}
			continue
		}

		existing, err := os.ReadFile(outPath)
		if err != nil || !bytes.Equal(existing, generated) {
			if err := robustio.ReplaceFile(outPath, generated, 0o644); err != nil {
				return res, fmt.Errorf("write %s: %w", outPath, err)
			}
			res.Written = append(res.Written, outPath)
		}
		if outName == DefaultOutFilename {
			if err := reconcileStaleOut(filepath.Join(dir, legacyOutFilename), "is stale (renamed to ggui_gen.go)", false, &res); err != nil {
				return res, err
			}
		}
	}

	return res, nil
}

func reconcileStaleOut(path, reason string, check bool, res *Result) error {
	info, statErr := os.Stat(path)
	if statErr != nil {
		if errors.Is(statErr, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("stat %s: %w", path, statErr)
	}
	if info.IsDir() {
		return nil
	}
	existing, readErr := os.ReadFile(path)
	if readErr != nil {
		return fmt.Errorf("read %s: %w", path, readErr)
	}
	if !hasGeneratedHeader(existing) {
		return nil
	}
	if check {
		res.Drifted = append(res.Drifted, Drift{Path: path, Reason: reason})
		return nil
	}
	if removeErr := robustio.Remove(path); removeErr != nil {
		return fmt.Errorf("remove %s: %w", path, removeErr)
	}
	res.Removed = append(res.Removed, path)
	return nil
}

func hasGeneratedHeader(data []byte) bool {
	for _, line := range bytes.Split(data, []byte("\n")) {
		if strings.HasPrefix(strings.TrimSpace(string(line)), generatedHeader) {
			return true
		}
	}
	return false
}

func collectTargets(roots []string, outName string, includeTests bool) (map[string][]string, error) {
	byDir := make(map[string][]string)
	seenFile := make(map[string]bool)
	scannedDir := make(map[string]bool)

	ensureDir := func(dir string) {
		cleanDir := filepath.Clean(dir)
		if _, ok := byDir[cleanDir]; !ok {
			byDir[cleanDir] = nil
		}
	}

	addFile := func(path string) {
		clean := filepath.Clean(path)
		if seenFile[clean] {
			return
		}
		seenFile[clean] = true
		dir := filepath.Dir(clean)
		byDir[dir] = append(byDir[dir], clean)
	}

	scanDir := func(dir string) error {
		cleanDir := filepath.Clean(dir)
		if scannedDir[cleanDir] {
			return nil
		}
		scannedDir[cleanDir] = true
		entries, err := os.ReadDir(cleanDir)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			if entry.Name() == outName {
				ensureDir(cleanDir)
				continue
			}
			if !shouldParseFile(entry.Name(), outName, includeTests) {
				continue
			}
			addFile(filepath.Join(cleanDir, entry.Name()))
		}
		return nil
	}

	for _, root := range roots {
		clean, recursive := splitRecursiveTarget(root)
		clean = filepath.Clean(clean)
		info, err := os.Stat(clean)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			if !strings.HasSuffix(clean, ".go") {
				return nil, fmt.Errorf("%s: expected a .go file or directory", clean)
			}
			if err := scanDir(filepath.Dir(clean)); err != nil {
				return nil, err
			}
			continue
		}
		if recursive {
			err = filepath.WalkDir(clean, func(path string, entry fs.DirEntry, walkErr error) error {
				if walkErr != nil {
					return walkErr
				}
				if entry.IsDir() {
					if path == clean {
						return nil
					}
					name := entry.Name()
					if strings.HasPrefix(name, ".") || name == "vendor" || name == "testdata" || name == "third_party" {
						return filepath.SkipDir
					}
					return nil
				}
				if entry.Name() == outName {
					ensureDir(filepath.Dir(path))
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
			if err := scanDir(clean); err != nil {
				return nil, err
			}
		}
	}
	return byDir, nil
}

// splitRecursiveTarget parses a target pattern such as ".", "./...", `.\...`,
// "pkg/...", `pkg\...`, or "..." into its base path and whether it is recursive.
func splitRecursiveTarget(root string) (string, bool) {
	if root == "..." {
		return ".", true
	}
	for _, suffix := range []string{"/...", `\...`} {
		if base, ok := strings.CutSuffix(root, suffix); ok {
			if base == "" {
				return string(suffix[0]), true
			}
			if len(base) == 2 && base[1] == ':' && ((base[0] >= 'A' && base[0] <= 'Z') || (base[0] >= 'a' && base[0] <= 'z')) {
				return base + string(suffix[0]), true
			}
			return base, true
		}
	}
	return root, false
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
	if len(out) == 0 {
		return nil, false, nil
	}
	return out, true, nil
}
