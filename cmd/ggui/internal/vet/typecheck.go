package vet

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/build"
	"go/build/constraint"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
)

const (
	pkgPathGGUI     = "github.com/ironpark/ggui"
	pkgPathWidget   = "github.com/ironpark/ggui/widget"
	pkgPathUI       = "github.com/ironpark/ggui/ui"
	pkgPathTheme    = "github.com/ironpark/ggui/ui/theme"
	pkgPathI18n     = "github.com/ironpark/ggui/i18n"
	pkgPathLayout   = "github.com/ironpark/ggui/layout"
	pkgPathReactive = "github.com/ironpark/ggui/internal/reactive"
)

// fileContext bundles parsed AST, package identity, and optional go/types
// information for a single analyzed Go source file.
type fileContext struct {
	fset    *token.FileSet
	file    *ast.File
	fileDir string
	pkgPath string
	info    *types.Info
	imports fileImports
}

type modReplace struct {
	oldPath  string
	newPath  string
	newVer   string
	localDir string // non-empty when replacing with a local filesystem directory
}

type moduleInfo struct {
	root     string
	path     string
	requires map[string]string // module path -> version
	replaces []modReplace
}

type workspaceInfo struct {
	root     string
	filePath string
	modules  []*moduleInfo
	replaces []modReplace
}

type pkgCacheKey struct {
	scopeRoot  string // "" for stdlib packages, go.work path when in workspace, or go.mod root
	importPath string
}

type pkgCacheEntry struct {
	pkg *types.Package
	err error
}

// typeChecker provides cached, stdlib-only go/types package type-checking
// within a single AnalyzePaths run.
type typeChecker struct {
	bctx             build.Context
	sizes            types.Sizes
	goroot           string
	modCache         string
	gowork           string
	defaultImp       types.Importer
	defaultImpFailed bool

	modByDir     map[string]*moduleInfo
	workByDir    map[string]*workspaceInfo
	workByPath   map[string]*workspaceInfo
	pkgCache     map[pkgCacheKey]*pkgCacheEntry
	dirCache     map[string]*pkgCacheEntry
	pkgNameCache map[string]string
	loading      map[string]bool
}

var (
	goEnvOnce     sync.Once
	cachedModDir  string
	cachedGoRoot  string
	errImportMiss = errors.New("package not found")
)

func detectGoEnv() (goroot, modCache string) {
	goEnvOnce.Do(func() {
		cachedGoRoot = build.Default.GOROOT
		cachedModDir = os.Getenv("GOMODCACHE")
		if cachedModDir == "" {
			if gp := os.Getenv("GOPATH"); gp != "" {
				if parts := filepath.SplitList(gp); len(parts) > 0 && parts[0] != "" {
					cachedModDir = filepath.Join(parts[0], "pkg", "mod")
				}
			}
		}
		if cachedGoRoot == "" || cachedModDir == "" {
			out, err := exec.Command("go", "env", "GOROOT", "GOMODCACHE").Output()
			if err == nil {
				lines := strings.Split(strings.TrimSpace(string(out)), "\n")
				if len(lines) >= 1 && cachedGoRoot == "" {
					cachedGoRoot = strings.TrimSpace(lines[0])
				}
				if len(lines) >= 2 && cachedModDir == "" {
					cachedModDir = strings.TrimSpace(lines[1])
				}
			}
		}
		if cachedModDir == "" {
			if home, err := os.UserHomeDir(); err == nil && home != "" {
				cachedModDir = filepath.Join(home, "go", "pkg", "mod")
			}
		}
	})
	return cachedGoRoot, cachedModDir
}

func newTypeChecker() *typeChecker {
	goroot, modCache := detectGoEnv()
	bctx := build.Default
	bctx.CgoEnabled = false
	if goroot != "" {
		bctx.GOROOT = goroot
	}
	return &typeChecker{
		bctx:         bctx,
		sizes:        types.SizesFor("gc", bctx.GOARCH),
		goroot:       goroot,
		modCache:     modCache,
		gowork:       os.Getenv("GOWORK"),
		defaultImp:   importer.Default(),
		modByDir:     make(map[string]*moduleInfo),
		workByDir:    make(map[string]*workspaceInfo),
		workByPath:   make(map[string]*workspaceInfo),
		pkgCache:     make(map[pkgCacheKey]*pkgCacheEntry),
		dirCache:     make(map[string]*pkgCacheEntry),
		pkgNameCache: make(map[string]string),
		loading:      make(map[string]bool),
	}
}

// moduleForDir locates and caches the nearest enclosing go.mod for dir.
func (tc *typeChecker) moduleForDir(dir string) *moduleInfo {
	if tc == nil || dir == "" {
		return nil
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil
	}
	if mod, ok := tc.modByDir[abs]; ok {
		return mod
	}

	var visited []string
	cur := abs
	var found *moduleInfo
	for {
		if mod, ok := tc.modByDir[cur]; ok {
			found = mod
			break
		}
		visited = append(visited, cur)
		goModPath := filepath.Join(cur, "go.mod")
		if info, err := os.Stat(goModPath); err == nil && !info.IsDir() {
			found = parseGoMod(cur, goModPath)
			break
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		cur = parent
	}
	for _, d := range visited {
		tc.modByDir[d] = found
	}
	return found
}

// workspaceForDir locates and caches the active go.work for dir, respecting
// GOWORK=off, GOWORK=/path/to/go.work, or walking up to find go.work.
func (tc *typeChecker) workspaceForDir(dir string) *workspaceInfo {
	if tc == nil {
		return nil
	}
	if tc.gowork == "off" {
		return nil
	}
	if tc.gowork != "" && tc.gowork != "auto" {
		return tc.loadGoWork(tc.gowork)
	}
	if dir == "" {
		return nil
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil
	}
	if work, ok := tc.workByDir[abs]; ok {
		return work
	}

	var visited []string
	cur := abs
	var found *workspaceInfo
	for {
		if work, ok := tc.workByDir[cur]; ok {
			found = work
			break
		}
		visited = append(visited, cur)
		goWorkPath := filepath.Join(cur, "go.work")
		if info, err := os.Stat(goWorkPath); err == nil && !info.IsDir() {
			found = tc.loadGoWork(goWorkPath)
			break
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		cur = parent
	}
	for _, d := range visited {
		tc.workByDir[d] = found
	}
	return found
}

func (tc *typeChecker) loadGoWork(workPath string) *workspaceInfo {
	abs, err := filepath.Abs(workPath)
	if err != nil {
		abs = filepath.Clean(workPath)
	}
	if work, ok := tc.workByPath[abs]; ok {
		return work
	}
	info, err := os.Stat(abs)
	if err != nil || info.IsDir() {
		tc.workByPath[abs] = nil
		return nil
	}
	work := parseGoWork(abs)
	if work != nil {
		for _, mod := range work.modules {
			if mod != nil && mod.root != "" {
				if _, exists := tc.modByDir[mod.root]; !exists {
					tc.modByDir[mod.root] = mod
				}
			}
		}
	}
	tc.workByPath[abs] = work
	return work
}

// packageImportPath returns the module-relative Go import path for dir, or ""
// if dir is not inside a module with a go.mod file.
func (tc *typeChecker) packageImportPath(dir string) string {
	if tc == nil || dir == "" {
		return ""
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return ""
	}
	mod := tc.moduleForDir(abs)
	if mod == nil || mod.path == "" {
		return ""
	}
	rel, err := filepath.Rel(mod.root, abs)
	if err != nil || rel == "." {
		return mod.path
	}
	if strings.HasPrefix(rel, "..") {
		return ""
	}
	return mod.path + "/" + filepath.ToSlash(rel)
}

func parseGoMod(modRoot, goModPath string) *moduleInfo {
	f, err := os.Open(goModPath)
	if err != nil {
		return nil
	}
	defer f.Close()

	mod := &moduleInfo{
		root:     modRoot,
		requires: make(map[string]string),
	}

	var block string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(stripGoModComment(sc.Text()))
		if line == "" {
			continue
		}
		if block != "" {
			if line == ")" {
				block = ""
				continue
			}
			parseGoModDirectiveLine(mod, block, line)
			continue
		}
		fields := splitGoModTokens(line)
		if len(fields) == 0 {
			continue
		}
		switch fields[0] {
		case "module":
			if len(fields) >= 2 {
				mod.path = fields[1]
			}
		case "require":
			if len(fields) >= 2 && fields[1] == "(" {
				block = "require"
			} else if len(fields) >= 3 {
				parseGoModDirectiveLine(mod, "require", strings.TrimSpace(strings.TrimPrefix(line, "require")))
			}
		case "replace":
			if len(fields) >= 2 && fields[1] == "(" {
				block = "replace"
			} else {
				parseGoModDirectiveLine(mod, "replace", strings.TrimSpace(strings.TrimPrefix(line, "replace")))
			}
		}
	}
	if mod.path == "" {
		return nil
	}
	return mod
}

func parseGoWork(workPath string) *workspaceInfo {
	f, err := os.Open(workPath)
	if err != nil {
		return nil
	}
	defer f.Close()

	workRoot := filepath.Dir(workPath)
	work := &workspaceInfo{
		root:     workRoot,
		filePath: workPath,
	}

	addUse := func(rawDir string) {
		if rawDir == "" {
			return
		}
		useDir := filepath.FromSlash(rawDir)
		if !filepath.IsAbs(useDir) {
			useDir = filepath.Join(workRoot, useDir)
		}
		useDir = filepath.Clean(useDir)
		goModPath := filepath.Join(useDir, "go.mod")
		if info, err := os.Stat(goModPath); err == nil && !info.IsDir() {
			if mod := parseGoMod(useDir, goModPath); mod != nil {
				work.modules = append(work.modules, mod)
			}
		}
	}

	var block string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(stripGoModComment(sc.Text()))
		if line == "" {
			continue
		}
		if block != "" {
			if line == ")" {
				block = ""
				continue
			}
			switch block {
			case "use":
				if toks := splitGoModTokens(line); len(toks) >= 1 {
					addUse(toks[0])
				}
			case "replace":
				if rep, ok := parseGoModReplaceLine(workRoot, line); ok {
					work.replaces = append(work.replaces, rep)
				}
			}
			continue
		}
		fields := splitGoModTokens(line)
		if len(fields) == 0 {
			continue
		}
		switch fields[0] {
		case "use":
			if len(fields) >= 2 && fields[1] == "(" {
				block = "use"
			} else if len(fields) >= 2 {
				addUse(fields[1])
			}
		case "replace":
			if len(fields) >= 2 && fields[1] == "(" {
				block = "replace"
			} else if rep, ok := parseGoModReplaceLine(workRoot, strings.TrimSpace(strings.TrimPrefix(line, "replace"))); ok {
				work.replaces = append(work.replaces, rep)
			}
		}
	}
	return work
}

func stripGoModComment(line string) string {
	inQuote := false
	escaped := false
	for i := 0; i < len(line); i++ {
		c := line[i]
		if escaped {
			escaped = false
			continue
		}
		if inQuote && c == '\\' {
			escaped = true
			continue
		}
		if c == '"' {
			inQuote = !inQuote
		} else if !inQuote && c == '/' && i+1 < len(line) && line[i+1] == '/' {
			return line[:i]
		}
	}
	return line
}

// splitGoModTokens splits a go.mod / go.work directive line into unquoted
// tokens, preserving spaces inside double-quoted or backtick-quoted strings.
func splitGoModTokens(line string) []string {
	var out []string
	i := 0
	for i < len(line) {
		for i < len(line) && (line[i] == ' ' || line[i] == '\t' || line[i] == '\r') {
			i++
		}
		if i >= len(line) {
			break
		}
		switch line[i] {
		case '"':
			start := i
			i++
			for i < len(line) {
				if line[i] == '\\' && i+1 < len(line) {
					i += 2
					continue
				}
				if line[i] == '"' {
					i++
					break
				}
				i++
			}
			tok := line[start:i]
			if uq, err := strconv.Unquote(tok); err == nil {
				out = append(out, uq)
			} else {
				out = append(out, strings.Trim(tok, `"`))
			}
		case '`':
			start := i
			i++
			for i < len(line) && line[i] != '`' {
				i++
			}
			if i < len(line) {
				i++
			}
			out = append(out, strings.Trim(line[start:i], "`"))
		default:
			start := i
			for i < len(line) && line[i] != ' ' && line[i] != '\t' && line[i] != '\r' {
				i++
			}
			out = append(out, line[start:i])
		}
	}
	return out
}

func parseGoModDirectiveLine(mod *moduleInfo, kind, line string) {
	switch kind {
	case "require":
		fields := splitGoModTokens(line)
		if len(fields) >= 2 {
			mod.requires[fields[0]] = fields[1]
		}
	case "replace":
		if rep, ok := parseGoModReplaceLine(mod.root, line); ok {
			mod.replaces = append(mod.replaces, rep)
		}
	}
}

func parseGoModReplaceLine(baseDir, line string) (modReplace, bool) {
	left, right, ok := strings.Cut(line, "=>")
	if !ok {
		return modReplace{}, false
	}
	lfields := splitGoModTokens(strings.TrimSpace(left))
	rfields := splitGoModTokens(strings.TrimSpace(right))
	if len(lfields) == 0 || len(rfields) == 0 {
		return modReplace{}, false
	}
	oldPath := lfields[0]
	newTarget := rfields[0]
	rep := modReplace{oldPath: oldPath}
	if len(rfields) == 1 {
		localDir := filepath.FromSlash(newTarget)
		if !filepath.IsAbs(localDir) {
			localDir = filepath.Join(baseDir, localDir)
		}
		rep.localDir = filepath.Clean(localDir)
	} else {
		rep.newPath = newTarget
		rep.newVer = rfields[1]
	}
	return rep, true
}

func cacheScopeRoot(rootMod *moduleInfo, work *workspaceInfo) string {
	if work != nil && work.filePath != "" {
		return "work:" + work.filePath
	}
	if rootMod != nil {
		return rootMod.root
	}
	return ""
}

// checkPackage type-checks files belonging to a target package and returns
// partial or complete types.Info. It never fails on missing external imports.
func (tc *typeChecker) checkPackage(fset *token.FileSet, dir, pkgPath string, files []*ast.File, cacheResult bool) (*types.Package, *types.Info) {
	if tc == nil || len(files) == 0 {
		return nil, nil
	}
	rootMod := tc.moduleForDir(dir)
	work := tc.workspaceForDir(dir)
	checkPath := pkgPath
	if checkPath == "" {
		checkPath = files[0].Name.Name
	}

	info := &types.Info{
		Types:      make(map[ast.Expr]types.TypeAndValue),
		Defs:       make(map[*ast.Ident]types.Object),
		Uses:       make(map[*ast.Ident]types.Object),
		Selections: make(map[*ast.SelectorExpr]*types.Selection),
	}

	checkFiles := make([]*ast.File, len(files))
	for i, f := range files {
		checkFiles[i] = stripBlankImports(f)
	}

	imp := &modImporter{tc: tc, rootMod: rootMod, work: work}
	cfg := types.Config{
		Importer:         imp,
		Sizes:            tc.sizes,
		IgnoreFuncBodies: false,
		Error:            func(error) {},
	}
	pkg, _ := cfg.Check(checkPath, fset, checkFiles, info)
	if pkg != nil && !pkg.Complete() {
		pkg.MarkComplete()
	}
	if cacheResult && pkg != nil && (rootMod != nil || work != nil) && pkgPath != "" {
		entry := &pkgCacheEntry{pkg: pkg}
		key := pkgCacheKey{scopeRoot: cacheScopeRoot(rootMod, work), importPath: pkgPath}
		if _, exists := tc.pkgCache[key]; !exists {
			tc.pkgCache[key] = entry
		}
		if absDir, err := filepath.Abs(dir); err == nil {
			if _, exists := tc.dirCache[absDir]; !exists {
				tc.dirCache[absDir] = entry
			}
		}
	}
	return pkg, info
}

type modImporter struct {
	tc      *typeChecker
	rootMod *moduleInfo
	work    *workspaceInfo
}

func (m *modImporter) Import(importPath string) (*types.Package, error) {
	return m.ImportFrom(importPath, "", 0)
}

func (m *modImporter) ImportFrom(importPath, srcDir string, _ types.ImportMode) (*types.Package, error) {
	if importPath == "unsafe" {
		return types.Unsafe, nil
	}
	if importPath == "C" {
		return nil, fmt.Errorf("cgo import %q not supported", importPath)
	}
	return m.tc.importPackage(m.rootMod, m.work, importPath, srcDir)
}

func isStdlibImport(importPath string) bool {
	if importPath == "" || strings.HasPrefix(importPath, ".") {
		return false
	}
	first, _, _ := strings.Cut(importPath, "/")
	return !strings.Contains(first, ".")
}

func (tc *typeChecker) importPackage(rootMod *moduleInfo, work *workspaceInfo, importPath, srcDir string) (*types.Package, error) {
	isStd := isStdlibImport(importPath)

	// Handle stdlib vendor imports (e.g. golang.org/x/net/... imported by stdlib net).
	if !isStd && tc.goroot != "" && srcDir != "" && isWithinDir(srcDir, filepath.Join(tc.goroot, "src")) {
		vendorDir := filepath.Join(tc.goroot, "src", "vendor", filepath.FromSlash(importPath))
		if isDir(vendorDir) {
			key := pkgCacheKey{scopeRoot: "", importPath: "vendor/" + importPath}
			return tc.loadAndCacheDir(key, nil, nil, importPath, vendorDir)
		}
	}

	if isStd {
		key := pkgCacheKey{scopeRoot: "", importPath: importPath}
		if entry, ok := tc.pkgCache[key]; ok {
			return entry.pkg, entry.err
		}
		if tc.goroot != "" {
			stdDir := filepath.Join(tc.goroot, "src", filepath.FromSlash(importPath))
			if isDir(stdDir) {
				return tc.loadAndCacheDir(key, nil, nil, importPath, stdDir)
			}
		}
		if !tc.defaultImpFailed && tc.defaultImp != nil {
			if pkg, err := tc.defaultImp.Import(importPath); err == nil && pkg != nil {
				tc.pkgCache[key] = &pkgCacheEntry{pkg: pkg}
				return pkg, nil
			}
			tc.defaultImpFailed = true
		}
		tc.pkgCache[key] = &pkgCacheEntry{err: errImportMiss}
		return nil, errImportMiss
	}

	key := pkgCacheKey{scopeRoot: cacheScopeRoot(rootMod, work), importPath: importPath}
	if entry, ok := tc.pkgCache[key]; ok {
		return entry.pkg, entry.err
	}

	dir, depRootMod := tc.resolveImportDir(rootMod, work, importPath, srcDir)
	if dir == "" {
		tc.pkgCache[key] = &pkgCacheEntry{err: errImportMiss}
		return nil, errImportMiss
	}
	return tc.loadAndCacheDir(key, depRootMod, work, importPath, dir)
}

func (tc *typeChecker) loadAndCacheDir(key pkgCacheKey, rootMod *moduleInfo, work *workspaceInfo, importPath, dir string) (*types.Package, error) {
	if entry, ok := tc.pkgCache[key]; ok {
		return entry.pkg, entry.err
	}
	absDir, err := filepath.Abs(dir)
	if err != nil {
		absDir = filepath.Clean(dir)
	}
	if entry, ok := tc.dirCache[absDir]; ok {
		tc.pkgCache[key] = entry
		return entry.pkg, entry.err
	}
	if tc.loading[absDir] {
		return nil, fmt.Errorf("import cycle for %q", importPath)
	}
	tc.loading[absDir] = true
	defer delete(tc.loading, absDir)

	fset := token.NewFileSet()
	astFiles := tc.parseDependencyDir(fset, rootMod, work, absDir)
	if len(astFiles) == 0 {
		entry := &pkgCacheEntry{err: errImportMiss}
		tc.pkgCache[key] = entry
		tc.dirCache[absDir] = entry
		return nil, errImportMiss
	}

	imp := &modImporter{tc: tc, rootMod: rootMod, work: work}
	cfg := types.Config{
		Importer:         imp,
		Sizes:            tc.sizes,
		IgnoreFuncBodies: true,
		Error:            func(error) {},
	}
	pkg, err := cfg.Check(importPath, fset, astFiles, nil)
	if pkg == nil {
		if err == nil {
			err = errImportMiss
		}
		entry := &pkgCacheEntry{err: err}
		tc.pkgCache[key] = entry
		tc.dirCache[absDir] = entry
		return nil, err
	}
	if !pkg.Complete() {
		pkg.MarkComplete()
	}
	entry := &pkgCacheEntry{pkg: pkg}
	tc.pkgCache[key] = entry
	tc.dirCache[absDir] = entry
	return pkg, nil
}

func (tc *typeChecker) parseDependencyDir(fset *token.FileSet, rootMod *moduleInfo, work *workspaceInfo, dir string) []*ast.File {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || strings.HasPrefix(name, ".") {
			continue
		}
		names = append(names, name)
	}
	slices.Sort(names)

	var files []*ast.File
	var pkgName string
	for _, name := range names {
		match, err := tc.bctx.MatchFile(dir, name)
		if err != nil || !match {
			continue
		}
		fullPath := filepath.Join(dir, name)
		src, err := os.ReadFile(fullPath)
		if err != nil || hasBuildIgnore(src) {
			continue
		}
		f, err := parser.ParseFile(fset, fullPath, src, parser.SkipObjectResolution)
		if err != nil {
			continue
		}
		if pkgName == "" {
			if f.Name.Name == "main" {
				continue
			}
			pkgName = f.Name.Name
		} else if f.Name.Name != pkgName {
			continue
		}
		tc.pruneDependencyFile(rootMod, work, dir, f)
		files = append(files, f)
	}
	if pkgName != "" {
		tc.pkgNameCache[dir] = pkgName
	}
	return files
}

// declaredPackageName reads and caches the declared `package <name>` of dir
// using parser.PackageClauseOnly so pruneDependencyFile can match imports whose
// declared package name differs from their import path.
func (tc *typeChecker) declaredPackageName(dir string) string {
	if tc == nil || dir == "" {
		return ""
	}
	absDir, err := filepath.Abs(dir)
	if err != nil {
		absDir = filepath.Clean(dir)
	}
	if name, ok := tc.pkgNameCache[absDir]; ok {
		return name
	}
	entries, err := os.ReadDir(absDir)
	if err != nil {
		tc.pkgNameCache[absDir] = ""
		return ""
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || strings.HasPrefix(name, ".") {
			continue
		}
		names = append(names, name)
	}
	slices.Sort(names)

	fset := token.NewFileSet()
	for _, name := range names {
		match, err := tc.bctx.MatchFile(absDir, name)
		if err != nil || !match {
			continue
		}
		fullPath := filepath.Join(absDir, name)
		src, err := os.ReadFile(fullPath)
		if err != nil || hasBuildIgnore(src) {
			continue
		}
		f, err := parser.ParseFile(fset, fullPath, src, parser.PackageClauseOnly)
		if err != nil || f.Name == nil || f.Name.Name == "main" {
			continue
		}
		tc.pkgNameCache[absDir] = f.Name.Name
		return f.Name.Name
	}
	tc.pkgNameCache[absDir] = ""
	return ""
}

func (tc *typeChecker) resolveImportPackageName(rootMod *moduleInfo, work *workspaceInfo, importPath, srcDir string) string {
	if tc == nil || importPath == "" || importPath == "unsafe" || importPath == "C" {
		return ""
	}
	if isStdlibImport(importPath) {
		if tc.goroot != "" {
			stdDir := filepath.Join(tc.goroot, "src", filepath.FromSlash(importPath))
			if isDir(stdDir) {
				return tc.declaredPackageName(stdDir)
			}
		}
		return ""
	}
	if tc.goroot != "" && srcDir != "" && isWithinDir(srcDir, filepath.Join(tc.goroot, "src")) {
		vendorDir := filepath.Join(tc.goroot, "src", "vendor", filepath.FromSlash(importPath))
		if isDir(vendorDir) {
			return tc.declaredPackageName(vendorDir)
		}
	}
	depDir, _ := tc.resolveImportDir(rootMod, work, importPath, srcDir)
	if depDir == "" {
		return ""
	}
	return tc.declaredPackageName(depDir)
}

// stripBlankImports returns a shallow copy of f without blank `_` import specs
// so go/types does not load side-effect-only driver dependencies (e.g. sqlite).
func stripBlankImports(f *ast.File) *ast.File {
	if f == nil || len(f.Imports) == 0 {
		return f
	}
	hasBlank := false
	for _, imp := range f.Imports {
		if imp.Name != nil && imp.Name.Name == "_" {
			hasBlank = true
			break
		}
	}
	if !hasBlank {
		return f
	}
	cp := *f
	cp.Imports = make([]*ast.ImportSpec, 0, len(f.Imports))
	for _, imp := range f.Imports {
		if imp.Name != nil && imp.Name.Name == "_" {
			continue
		}
		cp.Imports = append(cp.Imports, imp)
	}
	cp.Decls = make([]ast.Decl, 0, len(f.Decls))
	for _, decl := range f.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.IMPORT {
			cp.Decls = append(cp.Decls, decl)
			continue
		}
		var kept []ast.Spec
		for _, spec := range gd.Specs {
			imp, ok := spec.(*ast.ImportSpec)
			if ok && imp.Name != nil && imp.Name.Name == "_" {
				continue
			}
			kept = append(kept, spec)
		}
		if len(kept) > 0 {
			gdCopy := *gd
			gdCopy.Specs = kept
			cp.Decls = append(cp.Decls, &gdCopy)
		}
	}
	return &cp
}

func (tc *typeChecker) pruneDependencyFile(rootMod *moduleInfo, work *workspaceInfo, srcDir string, f *ast.File) {
	pruneDependencyFileWithResolver(f, func(importPath string) string {
		return tc.resolveImportPackageName(rootMod, work, importPath, srcDir)
	})
}

// pruneDependencyFile strips function bodies and imports only used inside
// function bodies from a dependency AST file that will be type-checked with
// IgnoreFuncBodies: true.
func pruneDependencyFile(f *ast.File) {
	pruneDependencyFileWithResolver(f, nil)
}

// pruneDependencyFileWithResolver strips function bodies and body-only imports.
// When resolvePkgName is non-nil and returns a package's declared Go package
// name (e.g. `package yaml` for `gopkg.in/yaml.v3`, or an arbitrary name that
// differs from the import path), it matches against that exact identifier;
// otherwise it falls back to importPathMaybeUsed heuristics.
func pruneDependencyFileWithResolver(f *ast.File, resolvePkgName func(importPath string) string) {
	if f == nil {
		return
	}
	usedIdents := make(map[string]bool)
	recordIdents := func(n ast.Node) {
		if n == nil {
			return
		}
		ast.Inspect(n, func(node ast.Node) bool {
			if id, ok := node.(*ast.Ident); ok {
				usedIdents[id.Name] = true
			}
			return true
		})
	}
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			d.Body = nil
			if d.Recv != nil {
				recordIdents(d.Recv)
			}
			if d.Type != nil {
				recordIdents(d.Type)
			}
		case *ast.GenDecl:
			if d.Tok == token.IMPORT {
				continue
			}
			recordIdents(d)
		}
	}

	if len(f.Imports) == 0 {
		return
	}
	keepImport := func(imp *ast.ImportSpec) bool {
		if imp.Name != nil {
			switch imp.Name.Name {
			case "_":
				return false
			case ".":
				return true
			default:
				return usedIdents[imp.Name.Name]
			}
		}
		rawPath := strings.Trim(imp.Path.Value, `"`)
		if resolvePkgName != nil {
			if declName := resolvePkgName(rawPath); declName != "" {
				return usedIdents[declName]
			}
		}
		return importPathMaybeUsed(rawPath, usedIdents)
	}

	var keptImports []*ast.ImportSpec
	var keptDecls []ast.Decl
	for _, decl := range f.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.IMPORT {
			keptDecls = append(keptDecls, decl)
			continue
		}
		var specs []ast.Spec
		for _, spec := range gd.Specs {
			imp, ok := spec.(*ast.ImportSpec)
			if ok && keepImport(imp) {
				specs = append(specs, imp)
				keptImports = append(keptImports, imp)
			}
		}
		if len(specs) > 0 {
			gd.Specs = specs
			keptDecls = append(keptDecls, gd)
		}
	}
	f.Imports = keptImports
	f.Decls = keptDecls
}

func isMajorVersionSegment(seg string) bool {
	if len(seg) < 2 || seg[0] != 'v' {
		return false
	}
	for i := 1; i < len(seg); i++ {
		if seg[i] < '0' || seg[i] > '9' {
			return false
		}
	}
	return true
}

func segmentMatchesUsed(seg string, used map[string]bool) bool {
	if seg == "" {
		return false
	}
	if used[seg] {
		return true
	}
	// Handle dotted segments such as "yaml.v3", "go.uuid", "foo.bar.v2".
	if strings.Contains(seg, ".") {
		for part := range strings.SplitSeq(seg, ".") {
			if part != "" && !isMajorVersionSegment(part) && segmentMatchesUsed(part, used) {
				return true
			}
		}
	}
	// Handle hyphenated segments such as "go-foo", "go-foo-bar", "foo-v2".
	if strings.Contains(seg, "-") {
		parts := strings.Split(seg, "-")
		if used[strings.Join(parts, "")] || used[strings.Join(parts, "_")] {
			return true
		}
		for i := range parts {
			if parts[i] != "" && !isMajorVersionSegment(parts[i]) && used[parts[i]] {
				return true
			}
			// Suffixes such as "go-foo-bar" -> "foobar", "foo_bar", "bar".
			if i > 0 {
				suffix := parts[i:]
				if used[strings.Join(suffix, "")] || used[strings.Join(suffix, "_")] {
					return true
				}
			}
			// Prefixes such as "foo-bar-v2" -> "foobar", "foo_bar".
			if i > 0 && i < len(parts) {
				prefix := parts[:i]
				if used[strings.Join(prefix, "")] || used[strings.Join(prefix, "_")] {
					return true
				}
			}
		}
	}
	// Handle underscore-suffixed version segments such as "foo_v2" or "go_foo".
	if strings.Contains(seg, "_") {
		if before, after, ok := strings.Cut(seg, "_"); ok {
			if before == "go" && after != "" && used[after] {
				return true
			}
			if isMajorVersionSegment(after) && used[before] {
				return true
			}
		}
	}
	return false
}

func importPathMaybeUsed(importPath string, used map[string]bool) bool {
	parts := strings.Split(importPath, "/")
	end := len(parts) - 1
	// Skip trailing Go major-version path segments (e.g. foo/bar/v2 -> bar).
	for end > 0 && isMajorVersionSegment(parts[end]) {
		if used[parts[end]] {
			return true
		}
		end--
	}
	for i := end; i >= 0 && i >= end-1; i-- {
		if segmentMatchesUsed(parts[i], used) {
			return true
		}
	}
	return false
}

func (tc *typeChecker) resolveImportDir(rootMod *moduleInfo, work *workspaceInfo, importPath, srcDir string) (dir string, nextRootMod *moduleInfo) {
	var srcMod *moduleInfo
	if srcDir != "" {
		srcMod = tc.moduleForDir(srcDir)
	}

	// 1. Workspace go.work replace directives take highest precedence.
	if work != nil {
		if d := tc.resolveReplaces(work.replaces, importPath); d != "" {
			return d, rootMod
		}
	}

	// 2. Check rootMod replaces (in single-module mode, main module replace wins).
	if rootMod != nil {
		if d := tc.resolveReplaces(rootMod.replaces, importPath); d != "" {
			return d, rootMod
		}
	}

	// 3. Check workspace `use` modules (longest matching module path wins).
	if work != nil {
		var bestDir string
		bestLen := -1
		for _, useMod := range work.modules {
			if useMod == nil || len(useMod.path) <= bestLen {
				continue
			}
			if d := resolveLocalModule(useMod, importPath); d != "" {
				bestDir = d
				bestLen = len(useMod.path)
			}
		}
		if bestDir != "" {
			return bestDir, rootMod
		}
	}

	// 4. Check srcMod local package and replaces (when inside a different module).
	if srcMod != nil && srcMod != rootMod {
		if d := tc.resolveReplaces(srcMod.replaces, importPath); d != "" {
			return d, rootMod
		}
		if d := resolveLocalModule(srcMod, importPath); d != "" {
			return d, rootMod
		}
	}

	// 5. Check rootMod local package and vendor.
	if rootMod != nil {
		if d := resolveLocalModule(rootMod, importPath); d != "" {
			return d, rootMod
		}
		vendorDir := filepath.Join(rootMod.root, "vendor", filepath.FromSlash(importPath))
		if isDir(vendorDir) {
			return vendorDir, rootMod
		}
	}

	// 6. Check replace directives in other workspace modules.
	if work != nil {
		for _, useMod := range work.modules {
			if useMod == nil || useMod == rootMod || useMod == srcMod {
				continue
			}
			if d := tc.resolveReplaces(useMod.replaces, importPath); d != "" {
				return d, rootMod
			}
		}
	}

	// 7. Check rootMod requires in GOMODCACHE.
	if rootMod != nil {
		if d := tc.resolveRequire(rootMod, importPath); d != "" {
			return d, rootMod
		}
	}

	// 8. Check workspace module requires in GOMODCACHE.
	if work != nil {
		for _, useMod := range work.modules {
			if useMod == nil || useMod == rootMod {
				continue
			}
			if d := tc.resolveRequire(useMod, importPath); d != "" {
				return d, rootMod
			}
		}
	}

	// 9. Fallback to srcMod requires in GOMODCACHE (e.g. deps of a local replace).
	if srcMod != nil && srcMod != rootMod {
		if d := tc.resolveRequire(srcMod, importPath); d != "" {
			return d, rootMod
		}
	}

	return "", nil
}

func resolveLocalModule(mod *moduleInfo, importPath string) string {
	if mod == nil || mod.path == "" {
		return ""
	}
	if importPath == mod.path {
		if isDir(mod.root) {
			return mod.root
		}
		return ""
	}
	if strings.HasPrefix(importPath, mod.path+"/") {
		rel := strings.TrimPrefix(importPath, mod.path+"/")
		d := filepath.Join(mod.root, filepath.FromSlash(rel))
		if isDir(d) {
			return d
		}
	}
	return ""
}

func (tc *typeChecker) resolveReplaces(replaces []modReplace, importPath string) string {
	var best *modReplace
	for i := range replaces {
		rep := &replaces[i]
		if importPath == rep.oldPath || strings.HasPrefix(importPath, rep.oldPath+"/") {
			if best == nil || len(rep.oldPath) > len(best.oldPath) {
				best = rep
			}
		}
	}
	if best == nil {
		return ""
	}
	rel := strings.TrimPrefix(importPath, best.oldPath)
	rel = strings.TrimPrefix(rel, "/")
	if best.localDir != "" {
		d := best.localDir
		if rel != "" {
			d = filepath.Join(d, filepath.FromSlash(rel))
		}
		if isDir(d) {
			return d
		}
		return ""
	}
	if best.newPath != "" && best.newVer != "" && tc.modCache != "" {
		d := filepath.Join(tc.modCache, filepath.FromSlash(escapeModulePath(best.newPath))+"@"+best.newVer)
		if rel != "" {
			d = filepath.Join(d, filepath.FromSlash(rel))
		}
		if isDir(d) {
			return d
		}
	}
	return ""
}

func (tc *typeChecker) resolveRequire(mod *moduleInfo, importPath string) string {
	if mod == nil || tc.modCache == "" {
		return ""
	}
	var bestMod, bestVer string
	for reqMod, reqVer := range mod.requires {
		if importPath == reqMod || strings.HasPrefix(importPath, reqMod+"/") {
			if len(reqMod) > len(bestMod) {
				bestMod = reqMod
				bestVer = reqVer
			}
		}
	}
	if bestMod == "" || bestVer == "" {
		return ""
	}
	rel := strings.TrimPrefix(importPath, bestMod)
	rel = strings.TrimPrefix(rel, "/")
	d := filepath.Join(tc.modCache, filepath.FromSlash(escapeModulePath(bestMod))+"@"+bestVer)
	if rel != "" {
		d = filepath.Join(d, filepath.FromSlash(rel))
	}
	if isDir(d) {
		return d
	}
	return ""
}

// escapeModulePath encodes uppercase ASCII letters as '!' + lowercase per the
// Go module cache filesystem encoding specification.
func escapeModulePath(p string) string {
	var b strings.Builder
	b.Grow(len(p))
	for i := 0; i < len(p); i++ {
		c := p[i]
		if c >= 'A' && c <= 'Z' {
			b.WriteByte('!')
			b.WriteByte(c + ('a' - 'A'))
		} else {
			b.WriteByte(c)
		}
	}
	return b.String()
}

func isDir(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.IsDir()
}

func isWithinDir(path, root string) bool {
	absP, err1 := filepath.Abs(path)
	absR, err2 := filepath.Abs(root)
	if err1 != nil || err2 != nil {
		return false
	}
	rel, err := filepath.Rel(absR, absP)
	if err != nil {
		return false
	}
	return rel == "." || (!strings.HasPrefix(rel, ".."+string(filepath.Separator)) && rel != "..")
}

// hasBuildIgnore reports whether src has a //go:build or // +build directive
// that excludes the file when the "ignore" build tag is not set.
func hasBuildIgnore(src []byte) bool {
	var goBuildExpr constraint.Expr
	var plusBuildExprs []constraint.Expr

	sc := bufio.NewScanner(bytes.NewReader(src))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "//") {
			if constraint.IsGoBuild(line) {
				if expr, err := constraint.Parse(line); err == nil {
					goBuildExpr = expr
				}
			} else if constraint.IsPlusBuild(line) {
				if expr, err := constraint.Parse(line); err == nil {
					plusBuildExprs = append(plusBuildExprs, expr)
				}
			}
			continue
		}
		if strings.HasPrefix(line, "/*") {
			// Skip block comments before package clause.
			for !strings.Contains(line, "*/") && sc.Scan() {
				line = sc.Text()
			}
			continue
		}
		// Reached package clause or other non-comment code.
		break
	}

	evalNonIgnore := func(tag string) bool { return tag != "ignore" }
	if goBuildExpr != nil {
		return !goBuildExpr.Eval(evalNonIgnore)
	}
	for _, expr := range plusBuildExprs {
		if !expr.Eval(evalNonIgnore) {
			return true
		}
	}
	return false
}

// isValidType reports whether t is a non-nil, resolved (non-Invalid) go/types Type.
func isValidType(t types.Type) bool {
	if t == nil {
		return false
	}
	t = types.Unalias(t)
	if basic, ok := t.(*types.Basic); ok && basic.Kind() == types.Invalid {
		return false
	}
	if ptr, ok := t.(*types.Pointer); ok {
		return isValidType(ptr.Elem())
	}
	return true
}

// namedTypeInfo extracts the package path, type name, pointer-ness, and *types.Named
// from t (unwrapping aliases and a single pointer indirection).
func namedTypeInfo(t types.Type) (pkgPath, name string, isPtr bool, named *types.Named, ok bool) {
	if !isValidType(t) {
		return "", "", false, nil, false
	}
	t = types.Unalias(t)
	if ptr, pOK := t.(*types.Pointer); pOK {
		isPtr = true
		t = types.Unalias(ptr.Elem())
	}
	n, nOK := t.(*types.Named)
	if !nOK || n == nil || n.Obj() == nil {
		return "", "", isPtr, nil, false
	}
	if pkg := n.Obj().Pkg(); pkg != nil {
		pkgPath = pkg.Path()
	}
	return pkgPath, n.Obj().Name(), isPtr, n, true
}

// resolveCallFunc resolves the called *types.Func for a function or method call
// expression when go/types information is available.
func resolveCallFunc(info *types.Info, call *ast.CallExpr) (pkgPath, name string, fn *types.Func, ok bool) {
	if info == nil || call == nil {
		return "", "", nil, false
	}
	fun := stripIndexExpr(call.Fun)
	switch f := fun.(type) {
	case *ast.Ident:
		if obj, exists := info.Uses[f]; exists {
			if fnObj, isFn := obj.(*types.Func); isFn {
				if pkg := fnObj.Pkg(); pkg != nil {
					pkgPath = pkg.Path()
				}
				return pkgPath, fnObj.Name(), fnObj, true
			}
		}
	case *ast.SelectorExpr:
		if sel, exists := info.Selections[f]; exists {
			if fnObj, isFn := sel.Obj().(*types.Func); isFn {
				if pkg := fnObj.Pkg(); pkg != nil {
					pkgPath = pkg.Path()
				}
				return pkgPath, fnObj.Name(), fnObj, true
			}
		}
		if obj, exists := info.Uses[f.Sel]; exists {
			if fnObj, isFn := obj.(*types.Func); isFn {
				if pkg := fnObj.Pkg(); pkg != nil {
					pkgPath = pkg.Path()
				}
				return pkgPath, fnObj.Name(), fnObj, true
			}
		}
	}
	return "", "", nil, false
}

// isPointerType reports whether t is a resolved pointer type.
func isPointerType(t types.Type) bool {
	if !isValidType(t) {
		return false
	}
	_, ok := types.Unalias(t).Underlying().(*types.Pointer)
	return ok
}

// hasMethod checks whether t's method set (including pointer method set) has a
// method with the given name.
func hasMethod(t types.Type, name string) bool {
	if !isValidType(t) {
		return false
	}
	obj, _, _ := types.LookupFieldOrMethod(t, true, nil, name)
	_, ok := obj.(*types.Func)
	return ok
}

func isGGUICanvasType(t types.Type) bool {
	pkgPath, name, _, _, ok := namedTypeInfo(t)
	return ok && pkgPath == pkgPathGGUI && name == "Canvas"
}

func isGGUIWidgetType(t types.Type) bool {
	if !isValidType(t) {
		return false
	}
	t = types.Unalias(t)
	if tp, ok := t.(*types.TypeParam); ok {
		return isGGUIWidgetType(tp.Constraint())
	}
	if pkgPath, name, _, _, ok := namedTypeInfo(t); ok && pkgPath == pkgPathGGUI && name == "Widget" {
		return true
	}
	return hasMethod(t, "Layout") && hasMethod(t, "Paint")
}

func isGGUIOverlayType(t types.Type) bool {
	if !isValidType(t) {
		return false
	}
	if pkgPath, name, _, _, ok := namedTypeInfo(t); ok && pkgPath == pkgPathGGUI && name == "Overlay" {
		return true
	}
	return hasMethod(t, "OverlaySpec")
}

func isGGUIProxyWidgetType(t types.Type) bool {
	if !isValidType(t) {
		return false
	}
	return hasMethod(t, "ProxyChild") || hasMethod(t, "ProxyChildIn")
}

// sameNamedValueType reports whether a and b are both non-pointer named types
// referring to the same type declaration (including generic instantiations).
func sameNamedValueType(a, b types.Type) bool {
	if !isValidType(a) || !isValidType(b) {
		return false
	}
	if isPointerType(a) || isPointerType(b) {
		return false
	}
	na, okA := types.Unalias(a).(*types.Named)
	nb, okB := types.Unalias(b).(*types.Named)
	if !okA || !okB || na.Obj() == nil || nb.Obj() == nil {
		return false
	}
	return na.Origin().Obj() == nb.Origin().Obj()
}

// hasValueFluentMethod reports whether non-pointer named type t declares at
// least one exported value-receiver method returning the same value type t.
func hasValueFluentMethod(t types.Type) bool {
	if !isValidType(t) || isPointerType(t) {
		return false
	}
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || named == nil || named.Obj() == nil {
		return false
	}
	ms := types.NewMethodSet(named)
	for sel := range ms.Methods() {
		fn, isFn := sel.Obj().(*types.Func)
		if !isFn || !fn.Exported() {
			continue
		}
		sig, isSig := fn.Type().(*types.Signature)
		if !isSig || sig.Recv() == nil || isPointerType(sig.Recv().Type()) {
			continue
		}
		if sig.Results().Len() == 1 && sameNamedValueType(named, sig.Results().At(0).Type()) {
			return true
		}
	}
	return false
}

// findReactiveMethod searches the method set of t (and *t when t is not a
// pointer/interface) for an unexported reactive method in pkgPathReactive.
func findReactiveMethod(t types.Type, methodName string) *types.Func {
	if !isValidType(t) {
		return nil
	}
	checkSet := func(ms *types.MethodSet) *types.Func {
		for sel := range ms.Methods() {
			fn, ok := sel.Obj().(*types.Func)
			if !ok || fn.Name() != methodName || fn.Pkg() == nil {
				continue
			}
			if fn.Pkg().Path() == pkgPathReactive {
				return fn
			}
		}
		return nil
	}
	if fn := checkSet(types.NewMethodSet(t)); fn != nil {
		return fn
	}
	if !isPointerType(t) {
		if _, isIface := types.Unalias(t).Underlying().(*types.Interface); !isIface {
			return checkSet(types.NewMethodSet(types.NewPointer(t)))
		}
	}
	return nil
}

// unwrapReactiveSourceType checks whether t implements internal/reactive's
// sealed Source[T] interface (via its getIn(*Scope) T method), returning T.
func unwrapReactiveSourceType(t types.Type) (types.Type, bool) {
	fn := findReactiveMethod(t, "getIn")
	if fn == nil {
		return nil, false
	}
	sig, ok := fn.Type().(*types.Signature)
	if !ok || sig.Params().Len() != 1 || sig.Results().Len() != 1 {
		return nil, false
	}
	return sig.Results().At(0).Type(), true
}

// isWidgetCallbackType reports whether t is a function type whose single return
// value is ggui.Widget (or a type implementing/constrained by ggui.Widget).
func isWidgetCallbackType(t types.Type) bool {
	if !isValidType(t) {
		return false
	}
	sig, ok := types.Unalias(t).Underlying().(*types.Signature)
	if !ok || sig.Results().Len() != 1 {
		return false
	}
	return isGGUIWidgetType(sig.Results().At(0).Type())
}

// signatureHasWidgetBuilderParam reports whether fn's uninstantiated (origin)
// signature accepts a callback parameter returning ggui.Widget. Checking the
// origin avoids matching generic helpers like Derived[T](func(Read) T) when
// instantiated with T = ggui.Widget.
func signatureHasWidgetBuilderParam(fn *types.Func) bool {
	if fn == nil {
		return false
	}
	sig, ok := fn.Origin().Type().(*types.Signature)
	if !ok || sig.Params() == nil {
		return false
	}
	n := sig.Params().Len()
	for i := range n {
		pt := sig.Params().At(i).Type()
		if sig.Variadic() && i == n-1 {
			if sl, isSlice := types.Unalias(pt).(*types.Slice); isSlice {
				pt = sl.Elem()
			}
		}
		if isWidgetCallbackType(pt) {
			return true
		}
	}
	return false
}

// widgetArgExprsFromSignature returns the argument expressions in call whose
// corresponding parameter in sig accepts a ggui.Widget (or, when includeCallbacks
// is true, a callback returning ggui.Widget).
func widgetArgExprsFromSignature(sig *types.Signature, call *ast.CallExpr, includeCallbacks bool) []ast.Expr {
	if sig == nil || call == nil || sig.Params() == nil || len(call.Args) == 0 {
		return nil
	}
	nParams := sig.Params().Len()
	if nParams == 0 {
		return nil
	}
	var out []ast.Expr
	for i, arg := range call.Args {
		if call.Ellipsis.IsValid() && i == len(call.Args)-1 {
			break
		}
		var pt types.Type
		if sig.Variadic() && i >= nParams-1 {
			if sl, ok := types.Unalias(sig.Params().At(nParams - 1).Type()).(*types.Slice); ok {
				pt = sl.Elem()
			}
		} else if i < nParams {
			pt = sig.Params().At(i).Type()
		}
		if pt == nil {
			continue
		}
		if isGGUIWidgetType(pt) || (includeCallbacks && isWidgetCallbackType(pt)) {
			out = append(out, arg)
		}
	}
	return out
}
