package gen

import (
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type goModInfo struct {
	root       string
	modulePath string
	replaces   map[string]string // old import prefix -> local filesystem directory
}

func resolveFileImports(file *ast.File, fileTypes []typeSpec, pkg *packageSpec) {
	if len(file.Imports) == 0 {
		return
	}

	typeRefs, allRefs := collectFileSelectorRefs(file)
	for _, ts := range fileTypes {
		for _, decl := range ts.ParamDecls {
			collectPkgRefs(decl, typeRefs)
			collectPkgRefs(decl, allRefs)
		}
		for _, p := range ts.Props {
			collectPkgRefs(p.TypeExpr, typeRefs)
			collectPkgRefs(p.TypeExpr, allRefs)
		}
		for _, a := range ts.Asserts {
			for _, pt := range a.ParamTypes {
				collectPkgRefs(pt, typeRefs)
				collectPkgRefs(pt, allRefs)
			}
		}
		if ts.FieldsGen != nil {
			for _, f := range ts.FieldsGen.Fields {
				collectPkgRefs(f.TypeExpr, typeRefs)
				collectPkgRefs(f.TypeExpr, allRefs)
			}
		}
		if ts.explicitSource {
			collectPkgRefs(ts.SourceType, typeRefs)
			collectPkgRefs(ts.SourceType, allRefs)
		}
		if ts.explicitConst {
			collectPkgRefs(ts.ConstFunc, typeRefs)
			collectPkgRefs(ts.ConstFunc, allRefs)
		}
	}

	fileClaimed := make(map[string]bool)
	var unaliasedPaths []string

	// Pass 1: explicit import aliases.
	for _, imp := range file.Imports {
		importPath, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		if imp.Name != nil {
			alias := imp.Name.Name
			if alias == "_" || alias == "." {
				continue
			}
			fileClaimed[alias] = true
			if _, exists := pkg.Imports[alias]; !exists {
				pkg.Imports[alias] = importInfo{
					Alias: alias,
					Path:  importPath,
					Name:  alias,
				}
			}
			continue
		}
		unaliasedPaths = append(unaliasedPaths, importPath)
	}

	// Pass 2: resolve unaliased imports from disk (local module, replace, vendor, stdlib/GOPATH).
	var remaining []string
	for _, importPath := range unaliasedPaths {
		if diskName := resolveImportPkgNameFromDisk(pkg, importPath); diskName != "" {
			fileClaimed[diskName] = true
			if _, exists := pkg.Imports[diskName]; !exists {
				pkg.Imports[diskName] = importInfo{
					Path: importPath,
					Name: diskName,
				}
			}
			continue
		}
		remaining = append(remaining, importPath)
	}

	// Pass 3: match remaining unaliased imports using stripped /vN, .vN, and normalized
	// candidates against identifiers actually referenced in this file's AST and directives.
	type pendingImport struct {
		path       string
		candidates []string
	}
	var unmatched []pendingImport
	for _, importPath := range remaining {
		candidates := importNameCandidates(importPath)
		matched := ""
		for _, cand := range candidates {
			if typeRefs[cand] && !fileClaimed[cand] {
				matched = cand
				break
			}
		}
		if matched == "" {
			for _, cand := range candidates {
				if allRefs[cand] && !fileClaimed[cand] {
					matched = cand
					break
				}
			}
		}
		if matched != "" {
			fileClaimed[matched] = true
			if _, exists := pkg.Imports[matched]; !exists {
				pkg.Imports[matched] = importInfo{
					Path: importPath,
					Name: matched,
				}
			}
			continue
		}
		unmatched = append(unmatched, pendingImport{
			path:       importPath,
			candidates: candidates,
		})
	}

	// Pass 4: if exactly one unaliased import in this file remains unmatched and exactly
	// one selector identifier in this file is unclaimed, pair them directly.
	if len(unmatched) == 1 {
		unclaimedType := unclaimedIdents(typeRefs, fileClaimed)
		if len(unclaimedType) == 1 {
			id := unclaimedType[0]
			fileClaimed[id] = true
			if _, exists := pkg.Imports[id]; !exists {
				pkg.Imports[id] = importInfo{
					Path: unmatched[0].path,
					Name: id,
				}
			}
			unmatched = nil
		} else {
			unclaimedAll := unclaimedIdents(allRefs, fileClaimed)
			if len(unclaimedAll) == 1 {
				id := unclaimedAll[0]
				fileClaimed[id] = true
				if _, exists := pkg.Imports[id]; !exists {
					pkg.Imports[id] = importInfo{
						Path: unmatched[0].path,
						Name: id,
					}
				}
				unmatched = nil
			}
		}
	}

	// Record fallback candidates and still-unmatched imports for cross-file resolution.
	for _, u := range unmatched {
		for _, cand := range u.candidates {
			if _, exists := pkg.FallbackImports[cand]; !exists {
				pkg.FallbackImports[cand] = importInfo{
					Path: u.path,
					Name: cand,
				}
			}
		}
		alreadyRecorded := false
		for _, existing := range pkg.UnmatchedImports {
			if existing.Path == u.path {
				alreadyRecorded = true
				break
			}
		}
		if !alreadyRecorded {
			pkg.UnmatchedImports = append(pkg.UnmatchedImports, importInfo{Path: u.path})
		}
	}
}

func unclaimedIdents(refs, claimed map[string]bool) []string {
	var out []string
	for id := range refs {
		if !claimed[id] {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return out
}

func importNameCandidates(importPath string) []string {
	base := path.Base(importPath)
	var cands []string
	add := func(s string) {
		if token.IsIdentifier(s) && s != "_" && !slices.Contains(cands, s) {
			cands = append(cands, s)
		}
	}

	dirBase := ""
	if dir := path.Dir(importPath); dir != "." && dir != "/" {
		dirBase = path.Base(dir)
	}

	// Go module semantic import versioning: .../pkg/v2 -> prefer pkg, keep v2 as fallback.
	if isMajorVersionSegment(base) && dirBase != "" && !strings.Contains(dirBase, ".") {
		addNormalizedCandidates(dirBase, add)
		add(base)
		return cands
	}

	// Dot-versioned packages: gopkg.in/yaml.v3 -> yaml, gopkg.in/ini.v1 -> ini.
	if idx := strings.LastIndexByte(base, '.'); idx > 0 && isVersionSegment(base[idx+1:]) {
		addNormalizedCandidates(base[:idx], add)
		return cands
	}

	addNormalizedCandidates(base, add)
	if isVersionSegment(base) && dirBase != "" && !strings.Contains(dirBase, ".") {
		addNormalizedCandidates(dirBase, add)
	}
	return cands
}

func addNormalizedCandidates(seg string, add func(string)) {
	if token.IsIdentifier(seg) && seg != "_" {
		add(seg)
		return
	}
	trimmed := strings.TrimPrefix(seg, "go-")
	trimmed = strings.TrimSuffix(trimmed, "-go")
	trimmed = strings.TrimSuffix(trimmed, ".go")
	if trimmed != seg {
		add(strings.ReplaceAll(strings.ReplaceAll(trimmed, "-", ""), ".", ""))
		add(strings.ReplaceAll(strings.ReplaceAll(trimmed, "-", "_"), ".", "_"))
	}
	add(strings.ReplaceAll(strings.ReplaceAll(seg, "-", ""), ".", ""))
	add(strings.ReplaceAll(strings.ReplaceAll(seg, "-", "_"), ".", "_"))
	if idx := strings.LastIndexAny(seg, "-."); idx >= 0 && idx+1 < len(seg) {
		add(seg[idx+1:])
	}
	if idx := strings.IndexAny(seg, "-."); idx > 0 {
		add(seg[:idx])
	}
}

func isVersionSegment(s string) bool {
	if len(s) < 2 || s[0] != 'v' {
		return false
	}
	if s[1] < '1' || s[1] > '9' {
		return false
	}
	for i := 2; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func isMajorVersionSegment(s string) bool {
	if !isVersionSegment(s) {
		return false
	}
	return s != "v1"
}

func resolveImportPkgNameFromDisk(pkg *packageSpec, importPath string) string {
	if pkg.Dir == "" {
		return ""
	}
	if pkg.diskPkgCache == nil {
		pkg.diskPkgCache = make(map[string]string)
	}
	if cached, ok := pkg.diskPkgCache[importPath]; ok {
		return cached
	}

	name := lookupImportPkgName(pkg, importPath)
	pkg.diskPkgCache[importPath] = name
	return name
}

func lookupImportPkgName(pkg *packageSpec, importPath string) string {
	absDir, err := filepath.Abs(pkg.Dir)
	if err != nil {
		return ""
	}
	if !pkg.modLoaded {
		pkg.modLoaded = true
		pkg.modInfo = findGoMod(absDir)
	}
	if pkg.modInfo != nil {
		// 1. Check local replace directives (longest prefix wins).
		bestOld := ""
		bestDir := ""
		for oldPrefix, localDir := range pkg.modInfo.replaces {
			if importPath == oldPrefix || strings.HasPrefix(importPath, oldPrefix+"/") {
				if len(oldPrefix) > len(bestOld) {
					bestOld = oldPrefix
					bestDir = localDir
				}
			}
		}
		if bestOld != "" {
			rel := strings.TrimPrefix(strings.TrimPrefix(importPath, bestOld), "/")
			targetDir := filepath.Join(bestDir, filepath.FromSlash(rel))
			if name := readPackageName(targetDir); name != "" {
				return name
			}
		}

		// 2. Check current module directory.
		if pkg.modInfo.modulePath != "" &&
			(importPath == pkg.modInfo.modulePath || strings.HasPrefix(importPath, pkg.modInfo.modulePath+"/")) {
			rel := strings.TrimPrefix(strings.TrimPrefix(importPath, pkg.modInfo.modulePath), "/")
			targetDir := filepath.Join(pkg.modInfo.root, filepath.FromSlash(rel))
			if name := readPackageName(targetDir); name != "" {
				return name
			}
		}

		// 3. Check module vendor directory.
		vendorDir := filepath.Join(pkg.modInfo.root, "vendor", filepath.FromSlash(importPath))
		if name := readPackageName(vendorDir); name != "" {
			return name
		}
	}

	// 4. Fallback to go/build (handles stdlib GOROOT and GOPATH).
	if bp, err := build.Default.Import(importPath, absDir, build.FindOnly); err == nil && bp.Dir != "" {
		if name := readPackageName(bp.Dir); name != "" {
			return name
		}
	}
	return ""
}

func findGoMod(startDir string) *goModInfo {
	cur := startDir
	for {
		modPath := filepath.Join(cur, "go.mod")
		data, err := os.ReadFile(modPath)
		if err == nil {
			return parseGoMod(cur, data)
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return nil
		}
		cur = parent
	}
}

func parseGoMod(root string, data []byte) *goModInfo {
	info := &goModInfo{
		root:     root,
		replaces: make(map[string]string),
	}
	inReplaceBlock := false
	for _, rawLine := range strings.Split(string(data), "\n") {
		line := rawLine
		if idx := strings.Index(line, "//"); idx >= 0 {
			line = line[:idx]
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if inReplaceBlock {
			if line == ")" {
				inReplaceBlock = false
				continue
			}
			parseGoModReplaceLine(root, line, info.replaces)
			continue
		}
		if strings.HasPrefix(line, "module ") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				info.modulePath = unquoteModToken(fields[1])
			}
			continue
		}
		if strings.HasPrefix(line, "replace ") {
			rest := strings.TrimSpace(strings.TrimPrefix(line, "replace"))
			if rest == "(" {
				inReplaceBlock = true
				continue
			}
			parseGoModReplaceLine(root, rest, info.replaces)
		}
	}
	return info
}

func parseGoModReplaceLine(root, line string, replaces map[string]string) {
	lhs, rhs, ok := strings.Cut(line, "=>")
	if !ok {
		return
	}
	lFields := strings.Fields(lhs)
	rFields := strings.Fields(rhs)
	if len(lFields) == 0 || len(rFields) != 1 {
		return
	}
	oldMod := unquoteModToken(lFields[0])
	target := unquoteModToken(rFields[0])
	if !filepath.IsAbs(target) && !strings.HasPrefix(target, ".") {
		return
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(root, target)
	}
	replaces[oldMod] = filepath.Clean(target)
}

func unquoteModToken(tok string) string {
	if u, err := strconv.Unquote(tok); err == nil {
		return u
	}
	return tok
}

func readPackageName(dir string) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	fset := token.NewFileSet()
	var fallback string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, parser.PackageClauseOnly|parser.ParseComments)
		if err != nil || f.Name == nil {
			continue
		}
		if hasIgnoreBuildTag(f) {
			continue
		}
		if f.Name.Name != "main" {
			return f.Name.Name
		}
		if fallback == "" {
			fallback = f.Name.Name
		}
	}
	return fallback
}

func hasIgnoreBuildTag(file *ast.File) bool {
	for _, cg := range file.Comments {
		if cg.Pos() > file.Package {
			continue
		}
		for _, c := range cg.List {
			text := strings.TrimSpace(c.Text)
			if text == "//go:build ignore" || text == "// +build ignore" {
				return true
			}
		}
	}
	return false
}

// collectFileSelectorRefs scans file for selector prefixes (X in X.Sel) that
// are not shadowed by file-level or local declarations.
func collectFileSelectorRefs(file *ast.File) (typeRefs map[string]bool, allRefs map[string]bool) {
	typeRefs = make(map[string]bool)
	allRefs = make(map[string]bool)

	topDecls := make(map[string]bool)
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Recv == nil && d.Name != nil && d.Name.Name != "_" && d.Name.Name != "init" {
				topDecls[d.Name.Name] = true
			}
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					if s.Name != nil && s.Name.Name != "_" {
						topDecls[s.Name.Name] = true
					}
				case *ast.ValueSpec:
					for _, n := range s.Names {
						if n.Name != "_" {
							topDecls[n.Name] = true
						}
					}
				}
			}
		}
	}

	w := &selectorRefWalker{
		topDecls: topDecls,
		typeRefs: typeRefs,
		allRefs:  allRefs,
	}
	for _, decl := range file.Decls {
		w.walkDecl(decl)
	}
	return typeRefs, allRefs
}

type selectorRefWalker struct {
	topDecls map[string]bool
	scopes   []map[string]bool
	typeRefs map[string]bool
	allRefs  map[string]bool
}

func (w *selectorRefWalker) pushScope() {
	w.scopes = append(w.scopes, make(map[string]bool))
}

func (w *selectorRefWalker) popScope() {
	w.scopes = w.scopes[:len(w.scopes)-1]
}

func (w *selectorRefWalker) declare(name string) {
	if name == "" || name == "_" || len(w.scopes) == 0 {
		return
	}
	w.scopes[len(w.scopes)-1][name] = true
}

func (w *selectorRefWalker) declareFieldList(fl *ast.FieldList) {
	if fl == nil {
		return
	}
	for _, f := range fl.List {
		for _, n := range f.Names {
			w.declare(n.Name)
		}
	}
}

func (w *selectorRefWalker) isDeclared(name string) bool {
	if name == "_" || w.topDecls[name] {
		return true
	}
	for i := len(w.scopes) - 1; i >= 0; i-- {
		if w.scopes[i][name] {
			return true
		}
	}
	return false
}

func (w *selectorRefWalker) walkDecl(decl ast.Decl) {
	switch d := decl.(type) {
	case *ast.GenDecl:
		for _, spec := range d.Specs {
			switch s := spec.(type) {
			case *ast.TypeSpec:
				w.pushScope()
				w.declareFieldList(s.TypeParams)
				w.walkFieldListTypes(s.TypeParams)
				w.walkExpr(s.Type, true)
				w.popScope()
			case *ast.ValueSpec:
				if s.Type != nil {
					w.walkExpr(s.Type, true)
				}
				for _, val := range s.Values {
					w.walkExpr(val, false)
				}
				for _, n := range s.Names {
					w.declare(n.Name)
				}
			}
		}
	case *ast.FuncDecl:
		w.pushScope()
		if d.Type != nil {
			w.declareFieldList(d.Type.TypeParams)
			w.walkFieldListTypes(d.Type.TypeParams)
		}
		if d.Recv != nil {
			w.walkFieldListTypes(d.Recv)
			w.declareFieldList(d.Recv)
		}
		if d.Type != nil {
			w.walkFieldListTypes(d.Type.Params)
			w.walkFieldListTypes(d.Type.Results)
			w.declareFieldList(d.Type.Params)
			w.declareFieldList(d.Type.Results)
		}
		if d.Body != nil {
			for _, st := range d.Body.List {
				w.walkStmt(st)
			}
		}
		w.popScope()
	}
}

func (w *selectorRefWalker) walkFieldListTypes(fl *ast.FieldList) {
	if fl == nil {
		return
	}
	for _, f := range fl.List {
		w.walkExpr(f.Type, true)
	}
}

func (w *selectorRefWalker) walkStmt(stmt ast.Stmt) {
	if stmt == nil {
		return
	}
	switch s := stmt.(type) {
	case *ast.BlockStmt:
		w.pushScope()
		for _, st := range s.List {
			w.walkStmt(st)
		}
		w.popScope()
	case *ast.DeclStmt:
		w.walkDecl(s.Decl)
	case *ast.ExprStmt:
		w.walkExpr(s.X, false)
	case *ast.SendStmt:
		w.walkExpr(s.Chan, false)
		w.walkExpr(s.Value, false)
	case *ast.IncDecStmt:
		w.walkExpr(s.X, false)
	case *ast.AssignStmt:
		for _, rhs := range s.Rhs {
			w.walkExpr(rhs, false)
		}
		if s.Tok == token.DEFINE {
			for _, lhs := range s.Lhs {
				if id, ok := lhs.(*ast.Ident); ok {
					w.declare(id.Name)
				} else {
					w.walkExpr(lhs, false)
				}
			}
		} else {
			for _, lhs := range s.Lhs {
				w.walkExpr(lhs, false)
			}
		}
	case *ast.GoStmt:
		w.walkExpr(s.Call, false)
	case *ast.DeferStmt:
		w.walkExpr(s.Call, false)
	case *ast.ReturnStmt:
		for _, r := range s.Results {
			w.walkExpr(r, false)
		}
	case *ast.LabeledStmt:
		w.walkStmt(s.Stmt)
	case *ast.IfStmt:
		w.pushScope()
		w.walkStmt(s.Init)
		w.walkExpr(s.Cond, false)
		w.walkStmt(s.Body)
		w.walkStmt(s.Else)
		w.popScope()
	case *ast.SwitchStmt:
		w.pushScope()
		w.walkStmt(s.Init)
		w.walkExpr(s.Tag, false)
		w.walkStmt(s.Body)
		w.popScope()
	case *ast.TypeSwitchStmt:
		w.pushScope()
		w.walkStmt(s.Init)
		w.walkStmt(s.Assign)
		w.walkStmt(s.Body)
		w.popScope()
	case *ast.CaseClause:
		for _, e := range s.List {
			w.walkExpr(e, false)
		}
		w.pushScope()
		for _, st := range s.Body {
			w.walkStmt(st)
		}
		w.popScope()
	case *ast.SelectStmt:
		w.walkStmt(s.Body)
	case *ast.CommClause:
		w.pushScope()
		w.walkStmt(s.Comm)
		for _, st := range s.Body {
			w.walkStmt(st)
		}
		w.popScope()
	case *ast.ForStmt:
		w.pushScope()
		w.walkStmt(s.Init)
		w.walkExpr(s.Cond, false)
		w.walkStmt(s.Post)
		w.walkStmt(s.Body)
		w.popScope()
	case *ast.RangeStmt:
		w.pushScope()
		w.walkExpr(s.X, false)
		if s.Tok == token.DEFINE {
			if id, ok := s.Key.(*ast.Ident); ok {
				w.declare(id.Name)
			}
			if id, ok := s.Value.(*ast.Ident); ok {
				w.declare(id.Name)
			}
		} else {
			w.walkExpr(s.Key, false)
			w.walkExpr(s.Value, false)
		}
		w.walkStmt(s.Body)
		w.popScope()
	}
}

func (w *selectorRefWalker) walkExpr(expr ast.Expr, inType bool) {
	if expr == nil {
		return
	}
	switch e := expr.(type) {
	case *ast.SelectorExpr:
		if id, ok := e.X.(*ast.Ident); ok {
			if !w.isDeclared(id.Name) {
				w.allRefs[id.Name] = true
				if inType {
					w.typeRefs[id.Name] = true
				}
			}
		} else {
			w.walkExpr(e.X, inType)
		}
	case *ast.StarExpr:
		w.walkExpr(e.X, inType)
	case *ast.ParenExpr:
		w.walkExpr(e.X, inType)
	case *ast.UnaryExpr:
		w.walkExpr(e.X, inType)
	case *ast.BinaryExpr:
		w.walkExpr(e.X, inType)
		w.walkExpr(e.Y, inType)
	case *ast.Ellipsis:
		w.walkExpr(e.Elt, true)
	case *ast.ArrayType:
		w.walkExpr(e.Len, false)
		w.walkExpr(e.Elt, true)
	case *ast.MapType:
		w.walkExpr(e.Key, true)
		w.walkExpr(e.Value, true)
	case *ast.ChanType:
		w.walkExpr(e.Value, true)
	case *ast.StructType:
		w.walkFieldListTypes(e.Fields)
	case *ast.InterfaceType:
		w.walkFieldListTypes(e.Methods)
	case *ast.FuncType:
		w.walkFieldListTypes(e.TypeParams)
		w.walkFieldListTypes(e.Params)
		w.walkFieldListTypes(e.Results)
	case *ast.FuncLit:
		w.pushScope()
		if e.Type != nil {
			w.walkFieldListTypes(e.Type.Params)
			w.walkFieldListTypes(e.Type.Results)
			w.declareFieldList(e.Type.Params)
			w.declareFieldList(e.Type.Results)
		}
		if e.Body != nil {
			for _, st := range e.Body.List {
				w.walkStmt(st)
			}
		}
		w.popScope()
	case *ast.CompositeLit:
		w.walkExpr(e.Type, true)
		for _, elt := range e.Elts {
			w.walkExpr(elt, false)
		}
	case *ast.KeyValueExpr:
		w.walkExpr(e.Key, false)
		w.walkExpr(e.Value, false)
	case *ast.IndexExpr:
		w.walkExpr(e.X, inType)
		w.walkExpr(e.Index, inType)
	case *ast.IndexListExpr:
		w.walkExpr(e.X, inType)
		for _, idx := range e.Indices {
			w.walkExpr(idx, inType)
		}
	case *ast.SliceExpr:
		w.walkExpr(e.X, false)
		w.walkExpr(e.Low, false)
		w.walkExpr(e.High, false)
		w.walkExpr(e.Max, false)
	case *ast.TypeAssertExpr:
		w.walkExpr(e.X, false)
		w.walkExpr(e.Type, true)
	case *ast.CallExpr:
		w.walkExpr(e.Fun, false)
		for _, arg := range e.Args {
			w.walkExpr(arg, false)
		}
	}
}
