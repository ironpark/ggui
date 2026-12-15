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

type pkgCacheKey struct {
	modRoot    string // "" for stdlib packages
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
	defaultImp       types.Importer
	defaultImpFailed bool

	modByDir map[string]*moduleInfo
	pkgCache map[pkgCacheKey]*pkgCacheEntry
	dirCache map[string]*pkgCacheEntry
	loading  map[string]bool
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
		bctx:       bctx,
		sizes:      types.SizesFor("gc", bctx.GOARCH),
		goroot:     goroot,
		modCache:   modCache,
		defaultImp: importer.Default(),
		modByDir:   make(map[string]*moduleInfo),
		pkgCache:   make(map[pkgCacheKey]*pkgCacheEntry),
		dirCache:   make(map[string]*pkgCacheEntry),
		loading:    make(map[string]bool),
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
		line := stripGoModComment(sc.Text())
		line = strings.TrimSpace(line)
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
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		switch fields[0] {
		case "module":
			if len(fields) >= 2 {
				mod.path = unquoteGoModToken(fields[1])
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

func stripGoModComment(line string) string {
	inQuote := false
	for i := 0; i < len(line); i++ {
		if line[i] == '"' {
			inQuote = !inQuote
		} else if !inQuote && line[i] == '/' && i+1 < len(line) && line[i+1] == '/' {
			return line[:i]
		}
	}
	return line
}

func unquoteGoModToken(tok string) string {
	return strings.Trim(tok, `"`)
}

func parseGoModDirectiveLine(mod *moduleInfo, kind, line string) {
	switch kind {
	case "require":
		fields := strings.Fields(line)
		if len(fields) >= 2 {
			mod.requires[unquoteGoModToken(fields[0])] = unquoteGoModToken(fields[1])
		}
	case "replace":
		left, right, ok := strings.Cut(line, "=>")
		if !ok {
			return
		}
		lfields := strings.Fields(strings.TrimSpace(left))
		rfields := strings.Fields(strings.TrimSpace(right))
		if len(lfields) == 0 || len(rfields) == 0 {
			return
		}
		oldPath := unquoteGoModToken(lfields[0])
		newTarget := unquoteGoModToken(rfields[0])
		rep := modReplace{oldPath: oldPath}
		if len(rfields) == 1 {
			localDir := newTarget
			if !filepath.IsAbs(localDir) {
				localDir = filepath.Join(mod.root, filepath.FromSlash(localDir))
			}
			rep.localDir = filepath.Clean(localDir)
		} else {
			rep.newPath = newTarget
			rep.newVer = unquoteGoModToken(rfields[1])
		}
		mod.replaces = append(mod.replaces, rep)
	}
}

// checkPackage type-checks files belonging to a target package and returns
// partial or complete types.Info. It never fails on missing external imports.
func (tc *typeChecker) checkPackage(fset *token.FileSet, dir, pkgPath string, files []*ast.File, cacheResult bool) (*types.Package, *types.Info) {
	if tc == nil || len(files) == 0 {
		return nil, nil
	}
	rootMod := tc.moduleForDir(dir)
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

	imp := &modImporter{tc: tc, rootMod: rootMod}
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
	if cacheResult && pkg != nil && rootMod != nil && pkgPath != "" {
		entry := &pkgCacheEntry{pkg: pkg}
		key := pkgCacheKey{modRoot: rootMod.root, importPath: pkgPath}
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
	return m.tc.importPackage(m.rootMod, importPath, srcDir)
}

func isStdlibImport(importPath string) bool {
	if importPath == "" || strings.HasPrefix(importPath, ".") {
		return false
	}
	first, _, _ := strings.Cut(importPath, "/")
	return !strings.Contains(first, ".")
}

func (tc *typeChecker) importPackage(rootMod *moduleInfo, importPath, srcDir string) (*types.Package, error) {
	isStd := isStdlibImport(importPath)

	// Handle stdlib vendor imports (e.g. golang.org/x/net/... imported by stdlib net).
	if !isStd && tc.goroot != "" && srcDir != "" && isWithinDir(srcDir, filepath.Join(tc.goroot, "src")) {
		vendorDir := filepath.Join(tc.goroot, "src", "vendor", filepath.FromSlash(importPath))
		if isDir(vendorDir) {
			key := pkgCacheKey{modRoot: "", importPath: "vendor/" + importPath}
			return tc.loadAndCacheDir(key, nil, importPath, vendorDir)
		}
	}

	if isStd {
		key := pkgCacheKey{modRoot: "", importPath: importPath}
		if entry, ok := tc.pkgCache[key]; ok {
			return entry.pkg, entry.err
		}
		if tc.goroot != "" {
			stdDir := filepath.Join(tc.goroot, "src", filepath.FromSlash(importPath))
			if isDir(stdDir) {
				return tc.loadAndCacheDir(key, nil, importPath, stdDir)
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

	modRoot := ""
	if rootMod != nil {
		modRoot = rootMod.root
	}
	key := pkgCacheKey{modRoot: modRoot, importPath: importPath}
	if entry, ok := tc.pkgCache[key]; ok {
		return entry.pkg, entry.err
	}

	dir, depRootMod := tc.resolveImportDir(rootMod, importPath, srcDir)
	if dir == "" {
		tc.pkgCache[key] = &pkgCacheEntry{err: errImportMiss}
		return nil, errImportMiss
	}
	return tc.loadAndCacheDir(key, depRootMod, importPath, dir)
}

func (tc *typeChecker) loadAndCacheDir(key pkgCacheKey, rootMod *moduleInfo, importPath, dir string) (*types.Package, error) {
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
	astFiles := tc.parseDependencyDir(fset, absDir)
	if len(astFiles) == 0 {
		entry := &pkgCacheEntry{err: errImportMiss}
		tc.pkgCache[key] = entry
		tc.dirCache[absDir] = entry
		return nil, errImportMiss
	}

	imp := &modImporter{tc: tc, rootMod: rootMod}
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

func (tc *typeChecker) parseDependencyDir(fset *token.FileSet, dir string) []*ast.File {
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
		pruneDependencyFile(f)
		files = append(files, f)
	}
	return files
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

// pruneDependencyFile strips function bodies and imports only used inside
// function bodies from a dependency AST file that will be type-checked with
// IgnoreFuncBodies: true. This preserves 100% of exported and package-level
// type signatures while avoiding loading heavy transitive body-only packages.
func pruneDependencyFile(f *ast.File) {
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

func importPathMaybeUsed(importPath string, used map[string]bool) bool {
	parts := strings.Split(importPath, "/")
	for i := len(parts) - 1; i >= 0 && i >= len(parts)-2; i-- {
		seg := parts[i]
		if used[seg] {
			return true
		}
		if base, _, ok := strings.Cut(seg, "."); ok && used[base] {
			return true
		}
		if _, after, ok := strings.Cut(seg, "-"); ok && used[after] {
			return true
		}
		if before, _, ok := strings.Cut(seg, "-"); ok && used[before] {
			return true
		}
		cleaned := strings.ReplaceAll(seg, "-", "")
		if used[cleaned] {
			return true
		}
	}
	return false
}

func (tc *typeChecker) resolveImportDir(rootMod *moduleInfo, importPath, srcDir string) (dir string, nextRootMod *moduleInfo) {
	var srcMod *moduleInfo
	if srcDir != "" {
		srcMod = tc.moduleForDir(srcDir)
	}

	// 1. Check rootMod replaces first (in Go, main module replace directives win).
	if rootMod != nil {
		if d := tc.resolveReplace(rootMod, importPath); d != "" {
			// If replaced by a local module (e.g. examples/sqlite -> ../..), keep
			// rootMod for MVS resolution while allowing the replaced dir's own go.mod
			// to be discovered via srcDir on transitive imports.
			return d, rootMod
		}
	}

	// 2. Check srcMod local package and replaces (when inside a different module).
	if srcMod != nil && srcMod != rootMod {
		if d := tc.resolveReplace(srcMod, importPath); d != "" {
			return d, rootMod
		}
		if d := resolveLocalModule(srcMod, importPath); d != "" {
			return d, rootMod
		}
	}

	// 3. Check rootMod local package and vendor.
	if rootMod != nil {
		if d := resolveLocalModule(rootMod, importPath); d != "" {
			return d, rootMod
		}
		vendorDir := filepath.Join(rootMod.root, "vendor", filepath.FromSlash(importPath))
		if isDir(vendorDir) {
			return vendorDir, rootMod
		}
	}

	// 4. Check rootMod requires in GOMODCACHE.
	if rootMod != nil {
		if d := tc.resolveRequire(rootMod, importPath); d != "" {
			return d, rootMod
		}
	}

	// 5. Fallback to srcMod requires in GOMODCACHE (e.g. deps of a local replace).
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

func (tc *typeChecker) resolveReplace(mod *moduleInfo, importPath string) string {
	var best *modReplace
	for i := range mod.replaces {
		rep := &mod.replaces[i]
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
	fun := unwrapParens(call.Fun)
	switch f := fun.(type) {
	case *ast.IndexExpr:
		fun = unwrapParens(f.X)
	case *ast.IndexListExpr:
		fun = unwrapParens(f.X)
	}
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
