// Package vet runs stdlib-only go/types-backed static checks for common ggui mistakes.
//
// Checks:
//   - paintdirect: direct child.Paint(dst, ...) calls inside a Widget.Paint method
//     instead of dst.Paint(child, ...).
//   - snapshotread: signal.Get() called directly inside untracked builder closures
//     (Component, Remount, If, ElseIf, Else, Each, EachKeyed, VirtualList,
//     Reorderable, Switcher, List, NewApp, OpenWindow, View, ViewOf, ListBox,
//     Tree, Col, Column) instead of a reactive scope.
//   - offthread: signal.Set()/Update() or Store.Edit() called inside a goroutine
//     (go func(){...}(), go worker(...), or go s.Set(...)) without marshaling back
//     to the UI thread via a ggui Post(...) method or post callback.
//   - ctxescape: turn-bound capability tokens (Build, Read, UI, Layout, Paint, Mount)
//     escaping their synchronous turn directly or via escaping closures.
//   - sourcefmt: Textf/Captionf/Titlef/Headingf/Monof/Sprintf capability args,
//     argument count mismatches, and verb vs unwrapped Source[T]/expression types.
//   - discardedwidget: expression statements calling fluent widget/entry builder
//     constructors or value-type fluent setters whose returned value is discarded.
//   - discardedfluent: expression statements discarding immutable value-fluent
//     results on UI Entry/Overlay types/constructors, theme.Tokens/*theme.Theme,
//     i18n.Message, ggui.Env, and ggui.Constraints/layout.Constraints.
//   - misplacedrole: Expanded/Flexible/Flex/Shrinkable/Spacer (directly, via
//     transparent ProxyWidget wrappers, or local FlexItem bindings) placed inside
//     non-Flow containers instead of Row/Column.
//   - missingname: ui.ButtonWith, ui.ToggleWith, ui.MenuWith, and
//     ui.NavigationMenuLinkWith constructed without .Name/.BindName/.SetName
//     or a naming wrapper (ui.Field, ui.FieldCard, ui.FormLabel(...).For(...),
//     widget.Semantics).
//   - selfchild: a builder run at mount (View, Reactive, Component, If, Each, ...)
//     that returns or places the variable its own widget is assigned to, so the
//     widget becomes its own child.
package vet

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Diagnostic is a single static check finding.
type Diagnostic struct {
	Pos   token.Position
	Check string
	Msg   string
}

func (d Diagnostic) String() string {
	return fmt.Sprintf("%s:%d:%d: [%s] %s", d.Pos.Filename, d.Pos.Line, d.Pos.Column, d.Check, d.Msg)
}

// Options configures a vet analysis run.
type Options struct {
	IncludeTests bool
}

type targetDir struct {
	dir           string
	explicitFiles []string // non-empty when specific files were passed; empty when scanning dir
	scanDir       bool     // true when the directory itself was targeted
}

// AnalyzePaths analyzes each root (files, directories, or dir/... patterns)
// and returns all diagnostics sorted deterministically by file, line, column.
func AnalyzePaths(roots []string, opts Options) ([]Diagnostic, error) {
	if len(roots) == 0 {
		roots = []string{"."}
	}

	targets, err := collectTargets(roots, opts.IncludeTests)
	if err != nil {
		return nil, err
	}

	tc := newTypeChecker()
	var raw []diagnostic
	seenReportedFile := make(map[string]bool)

	for _, td := range targets {
		found, err := analyzeTargetDir(tc, td, opts.IncludeTests, seenReportedFile)
		if err != nil {
			return nil, err
		}
		raw = append(raw, found...)
	}

	slices.SortFunc(raw, func(a, b diagnostic) int {
		if a.pos.Filename != b.pos.Filename {
			return strings.Compare(a.pos.Filename, b.pos.Filename)
		}
		if a.pos.Line != b.pos.Line {
			return a.pos.Line - b.pos.Line
		}
		if a.pos.Column != b.pos.Column {
			return a.pos.Column - b.pos.Column
		}
		if a.check != b.check {
			return strings.Compare(a.check, b.check)
		}
		return strings.Compare(a.msg, b.msg)
	})

	out := make([]Diagnostic, len(raw))
	for i, d := range raw {
		out[i] = Diagnostic{Pos: d.pos, Check: d.check, Msg: d.msg}
	}
	return out, nil
}

type diagnostic struct {
	pos   token.Position
	check string
	msg   string
}

func (d diagnostic) String() string {
	return fmt.Sprintf("%s:%d:%d: [%s] %s", d.pos.Filename, d.pos.Line, d.pos.Column, d.check, d.msg)
}

func collectTargets(roots []string, includeTests bool) ([]*targetDir, error) {
	byDir := make(map[string]*targetDir)
	var dirOrder []string

	getDir := func(dir string) *targetDir {
		cleanDir := filepath.Clean(dir)
		td, ok := byDir[cleanDir]
		if !ok {
			td = &targetDir{dir: cleanDir}
			byDir[cleanDir] = td
			dirOrder = append(dirOrder, cleanDir)
		}
		return td
	}

	for _, root := range roots {
		recursive := root == "..." || strings.HasSuffix(root, "/...") || strings.HasSuffix(root, string(filepath.Separator)+"...")
		clean := root
		if recursive {
			clean = strings.TrimSuffix(clean, "/...")
			clean = strings.TrimSuffix(clean, string(filepath.Separator)+"...")
			if clean == "" || clean == "..." {
				clean = "."
			}
		}
		clean = filepath.Clean(clean)

		info, err := os.Stat(clean)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			if !strings.HasSuffix(clean, ".go") {
				return nil, fmt.Errorf("%s: expected a .go file or directory", clean)
			}
			td := getDir(filepath.Dir(clean))
			td.explicitFiles = append(td.explicitFiles, clean)
			continue
		}
		if !recursive {
			td := getDir(clean)
			td.scanDir = true
			continue
		}

		// Recursive walk for dir/... patterns.
		err = filepath.WalkDir(clean, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() {
				if path != clean && shouldSkipDirName(entry.Name()) {
					return filepath.SkipDir
				}
				return nil
			}
			if !shouldIncludeGoFile(entry.Name(), includeTests) {
				return nil
			}
			td := getDir(filepath.Dir(path))
			td.scanDir = true
			return nil
		})
		if err != nil {
			return nil, err
		}
	}

	slices.Sort(dirOrder)
	out := make([]*targetDir, 0, len(dirOrder))
	for _, d := range dirOrder {
		out = append(out, byDir[d])
	}
	return out, nil
}

func shouldSkipDirName(name string) bool {
	if name == "." || name == ".." {
		return false
	}
	if strings.HasPrefix(name, ".") {
		return true
	}
	switch name {
	case "vendor", "testdata", "third_party":
		return true
	}
	return false
}

func shouldIncludeGoFile(name string, includeTests bool) bool {
	if strings.HasPrefix(name, ".") || !strings.HasSuffix(name, ".go") {
		return false
	}
	if !includeTests && strings.HasSuffix(name, "_test.go") {
		return false
	}
	return true
}

type parsedFile struct {
	path      string
	absPath   string
	astFile   *ast.File
	requested bool
	isTest    bool
	matched   bool // matches build.Default (active OS/arch/tags)
}

func analyzeTargetDir(tc *typeChecker, td *targetDir, includeTests bool, seenReported map[string]bool) ([]diagnostic, error) {
	reqMap := make(map[string]bool)
	var reqPaths []string

	addReq := func(p string) {
		abs, err := filepath.Abs(p)
		if err != nil {
			abs = filepath.Clean(p)
		}
		if !reqMap[abs] {
			reqMap[abs] = true
			reqPaths = append(reqPaths, p)
		}
	}

	for _, f := range td.explicitFiles {
		addReq(f)
	}
	if td.scanDir {
		entries, err := os.ReadDir(td.dir)
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			if !shouldIncludeGoFile(entry.Name(), includeTests) {
				continue
			}
			addReq(filepath.Join(td.dir, entry.Name()))
		}
	}

	if len(reqPaths) == 0 {
		return nil, nil
	}
	slices.Sort(reqPaths)

	fset := token.NewFileSet()
	pkgPath := tc.packageImportPath(td.dir)

	// Parse requested files first (syntax/IO errors here are fatal -> exit 2).
	var allFiles []*parsedFile
	parsedByAbs := make(map[string]*parsedFile)

	for _, p := range reqPaths {
		abs, err := filepath.Abs(p)
		if err != nil {
			abs = filepath.Clean(p)
		}
		if seenReported[abs] {
			continue
		}
		src, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		if hasBuildIgnore(src) {
			seenReported[abs] = true
			continue
		}
		file, err := parser.ParseFile(fset, p, src, 0)
		if err != nil {
			return nil, err
		}
		matched, _ := tc.bctx.MatchFile(td.dir, filepath.Base(p))
		pf := &parsedFile{
			path:      p,
			absPath:   abs,
			astFile:   file,
			requested: true,
			isTest:    strings.HasSuffix(p, "_test.go"),
			matched:   matched,
		}
		allFiles = append(allFiles, pf)
		parsedByAbs[abs] = pf
	}

	if len(allFiles) == 0 {
		return nil, nil
	}

	// Load sibling non-test package files for type-checking context (e.g. when a
	// single file or test file was requested so cross-file declarations resolve).
	if entries, err := os.ReadDir(td.dir); err == nil {
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			name := entry.Name()
			if strings.HasPrefix(name, ".") || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				continue
			}
			full := filepath.Join(td.dir, name)
			abs, err := filepath.Abs(full)
			if err != nil {
				abs = filepath.Clean(full)
			}
			if _, exists := parsedByAbs[abs]; exists {
				continue
			}
			matched, err := tc.bctx.MatchFile(td.dir, name)
			if err != nil || !matched {
				continue
			}
			src, err := os.ReadFile(full)
			if err != nil || hasBuildIgnore(src) {
				continue
			}
			file, err := parser.ParseFile(fset, full, src, 0)
			if err != nil {
				continue
			}
			pf := &parsedFile{
				path:      full,
				absPath:   abs,
				astFile:   file,
				requested: false,
				isTest:    false,
				matched:   true,
			}
			allFiles = append(allFiles, pf)
			parsedByAbs[abs] = pf
		}
	}

	// Group build-matched files by package name (e.g. `widget` vs `widget_test`)
	// so go/types checks each package cleanly without duplicate declarations.
	matchedByPkg := make(map[string][]*parsedFile)
	var unmatchedRequested []*parsedFile

	for _, pf := range allFiles {
		if pf.matched {
			name := pf.astFile.Name.Name
			matchedByPkg[name] = append(matchedByPkg[name], pf)
		} else if pf.requested {
			unmatchedRequested = append(unmatchedRequested, pf)
		}
	}

	fileInfos := make(map[*parsedFile]*types.Info)
	pkgNames := make([]string, 0, len(matchedByPkg))
	for name := range matchedByPkg {
		pkgNames = append(pkgNames, name)
	}
	slices.Sort(pkgNames)

	for _, pkgName := range pkgNames {
		group := matchedByPkg[pkgName]
		astFiles := make([]*ast.File, len(group))
		hasTests := false
		for i, pf := range group {
			astFiles[i] = pf.astFile
			if pf.isTest {
				hasTests = true
			}
		}
		checkPath := pkgPath
		if strings.HasSuffix(pkgName, "_test") && pkgPath != "" {
			checkPath = pkgPath + "_test"
		}
		cacheResult := !hasTests && pkgName != "main" && !strings.HasSuffix(pkgName, "_test")
		_, info := tc.checkPackage(fset, td.dir, checkPath, astFiles, cacheResult)
		for _, pf := range group {
			fileInfos[pf] = info
		}
	}

	// Non-matching platform files (e.g. *_windows.go on macOS) are type-checked
	// individually so they still receive import/type resolution without colliding
	// with active platform files.
	for _, pf := range unmatchedRequested {
		checkPath := pkgPath
		if strings.HasSuffix(pf.astFile.Name.Name, "_test") && pkgPath != "" {
			checkPath = pkgPath + "_test"
		}
		_, info := tc.checkPackage(fset, td.dir, checkPath, []*ast.File{pf.astFile}, false)
		fileInfos[pf] = info
	}

	var diags []diagnostic
	for _, pf := range allFiles {
		if !pf.requested {
			continue
		}
		seenReported[pf.absPath] = true
		filePkgPath := pkgPath
		if strings.HasSuffix(pf.astFile.Name.Name, "_test") && pkgPath != "" {
			filePkgPath = pkgPath + "_test"
		}
		fc := &fileContext{
			fset:    fset,
			file:    pf.astFile,
			fileDir: td.dir,
			pkgPath: filePkgPath,
			info:    fileInfos[pf],
			imports: parseFileImports(pf.astFile, filePkgPath),
		}
		runAllChecks(fc, &diags)
	}
	return diags, nil
}

func analyzePath(root string, includeTests bool) ([]diagnostic, error) {
	ds, err := AnalyzePaths([]string{root}, Options{IncludeTests: includeTests})
	if err != nil {
		return nil, err
	}
	out := make([]diagnostic, len(ds))
	for i, d := range ds {
		out[i] = diagnostic{pos: d.Pos, check: d.Check, msg: d.Msg}
	}
	return out, nil
}

func analyzeSource(fset *token.FileSet, filename string, src []byte) ([]diagnostic, error) {
	if hasBuildIgnore(src) {
		return nil, nil
	}
	file, err := parser.ParseFile(fset, filename, src, 0)
	if err != nil {
		return nil, err
	}
	tc := newTypeChecker()
	_, info := tc.checkPackage(fset, "", "", []*ast.File{file}, false)
	fc := &fileContext{
		fset:    fset,
		file:    file,
		info:    info,
		imports: parseFileImports(file, ""),
	}
	var diags []diagnostic
	runAllChecks(fc, &diags)
	return diags, nil
}

func runAllChecks(fc *fileContext, diags *[]diagnostic) {
	checkPaintDirect(fc, diags)
	checkSnapshotRead(fc, diags)
	checkOffThread(fc, diags)
	checkCtxEscape(fc, diags)
	checkSourceFmt(fc, diags)
	checkDiscardedWidget(fc, diags)
	checkDiscardedFluent(fc, diags)
	checkMisplacedRole(fc, diags)
	checkMissingName(fc, diags)
	checkSelfChild(fc, diags)
}

// checkPaintDirect flags calls like child.Paint(dst, ...) inside a Widget.Paint
// method (func (r T) Paint(dst *ggui.Canvas, ...)) where the receiver is a
// Widget (not dst itself).
func checkPaintDirect(fc *fileContext, diags *[]diagnostic) {
	for _, decl := range fc.file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv == nil || fn.Name.Name != "Paint" || fn.Body == nil {
			continue
		}
		// Skip methods on Canvas itself.
		if isCanvasReceiver(fc, fn.Recv) {
			continue
		}
		canvasParam := canvasParamName(fc, fn.Type.Params)
		if canvasParam == "" {
			continue
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) < 1 {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "Paint" {
				return true
			}
			// Allowed: dst.Paint(child, r)
			if id, ok := sel.X.(*ast.Ident); ok && id.Name == canvasParam {
				return true
			}
			// Flag: child.Paint(dst, ...)
			arg0, ok := call.Args[0].(*ast.Ident)
			if !ok || arg0.Name != canvasParam {
				return true
			}
			if fc.info != nil {
				if recvT := fc.info.TypeOf(sel.X); isValidType(recvT) {
					if isGGUICanvasType(recvT) {
						return true
					}
					if !isGGUIWidgetType(recvT) {
						return true
					}
				}
			}
			*diags = append(*diags, diagnostic{
				pos:   fc.fset.Position(call.Pos()),
				check: "paintdirect",
				msg:   fmt.Sprintf("call %s.Paint(child, r) instead of calling Paint(%s, ...) directly", canvasParam, canvasParam),
			})
			return true
		})
	}
}

func isCanvasTypeExpr(fc *fileContext, expr ast.Expr) bool {
	if expr == nil {
		return false
	}
	if fc.info != nil {
		if tv, ok := fc.info.Types[expr]; ok && isValidType(tv.Type) {
			return isGGUICanvasType(tv.Type)
		}
	}
	expr = unwrapParens(expr)
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = unwrapParens(star.X)
	}
	switch t := expr.(type) {
	case *ast.Ident:
		return (fc.imports.inGGUI || fc.imports.gguiDotImport) && t.Name == "Canvas"
	case *ast.SelectorExpr:
		if pkg, ok := unwrapParens(t.X).(*ast.Ident); ok {
			return fc.imports.gguiAliases[pkg.Name] && t.Sel.Name == "Canvas"
		}
	}
	return false
}

func isCanvasReceiver(fc *fileContext, recv *ast.FieldList) bool {
	if recv == nil || len(recv.List) == 0 {
		return false
	}
	return isCanvasTypeExpr(fc, recv.List[0].Type)
}

func canvasParamName(fc *fileContext, params *ast.FieldList) string {
	if params == nil || len(params.List) == 0 {
		return ""
	}
	first := params.List[0]
	if !isCanvasTypeExpr(fc, first.Type) {
		return ""
	}
	if len(first.Names) == 0 || first.Names[0].Name == "_" {
		return ""
	}
	return first.Names[0].Name
}

func typeBaseName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.StarExpr:
		return typeBaseName(t.X)
	case *ast.Ident:
		return t.Name
	case *ast.SelectorExpr:
		return t.Sel.Name
	default:
		return ""
	}
}

// Per-package untracked builder fallback maps for untyped AST analysis.
var untrackedGGUIBuilders = map[string]bool{
	"Children":  true,
	"Component": true,
	"If":        true,
	"New":       true,
	"NewApp":    true,
	"Remount":   true,
	"Run":       true,
	"View":      true,
	"ViewOf":    true,
	"WithHost":  true,
}

var untrackedWidgetBuilders = map[string]bool{
	"Each":        true,
	"EachKeyed":   true,
	"List":        true,
	"Reorderable": true,
	"Switcher":    true,
	"VirtualList": true,
}

var untrackedUIBuilders = map[string]bool{
	"Col":     true,
	"Column":  true,
	"ListBox": true,
	"Tree":    true,
}

// untrackedBuilderMethods are methods accepting untracked widget-builder
// closures (e.g. IfWidget.ElseIf/Else, App.OpenWindow, AwaitWidget.Pending/Then/Catch).
var untrackedBuilderMethods = map[string]bool{
	"Catch":      true,
	"Else":       true,
	"ElseIf":     true,
	"OpenWindow": true,
	"Pending":    true,
	"Then":       true,
}

func isUntrackedBuilderFallback(pkgPath, name string) bool {
	switch pkgPath {
	case pkgPathGGUI:
		return untrackedGGUIBuilders[name] || untrackedBuilderMethods[name]
	case pkgPathWidget:
		return untrackedWidgetBuilders[name] || untrackedBuilderMethods[name]
	case pkgPathUI:
		return untrackedUIBuilders[name]
	default:
		return false
	}
}

// checkSnapshotRead flags direct .Get() calls inside untracked builder func
// literals passed to untracked ggui/widget/ui builders.
func checkSnapshotRead(fc *fileContext, diags *[]diagnostic) {
	ast.Inspect(fc.file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		name := matchUntrackedBuilderCall(fc, call)
		if name == "" {
			return true
		}
		for _, arg := range call.Args {
			fl, ok := arg.(*ast.FuncLit)
			if !ok || !returnsWidget(fc, fl.Type) {
				continue
			}
			walkUntrackedBody(fc, fl.Body, name, diags)
		}
		return true
	})
}

func matchUntrackedBuilderCall(fc *fileContext, call *ast.CallExpr) string {
	if fc.info != nil {
		if pkgPath, fnName, fnObj, resolved := resolveCallFunc(fc.info, call); resolved {
			if pkgPath != pkgPathGGUI && pkgPath != pkgPathWidget && pkgPath != pkgPathUI {
				return ""
			}
			// Explicitly tracked or untracking scopes must never be flagged.
			if fnName == "Reactive" || fnName == "Untrack" {
				return ""
			}
			if signatureHasWidgetBuilderParam(fnObj) || isUntrackedBuilderFallback(pkgPath, fnName) {
				return fnName
			}
			return ""
		}
	}

	fun := stripIndexExpr(call.Fun)
	switch f := fun.(type) {
	case *ast.Ident:
		if (fc.imports.inGGUI || fc.imports.gguiDotImport) && untrackedGGUIBuilders[f.Name] {
			return f.Name
		}
		if (fc.imports.inWidget || fc.imports.widgetDotImport) && untrackedWidgetBuilders[f.Name] {
			return f.Name
		}
		if (fc.imports.inUI || fc.imports.uiDotImport) && untrackedUIBuilders[f.Name] {
			return f.Name
		}
		// Unqualified fallback in synthetic tests without imports.
		if !fc.imports.inGGUI && !fc.imports.inWidget && !fc.imports.inUI &&
			(untrackedGGUIBuilders[f.Name] || untrackedWidgetBuilders[f.Name] || untrackedUIBuilders[f.Name]) {
			return f.Name
		}
	case *ast.SelectorExpr:
		name := f.Sel.Name
		if pkg, isID := unwrapParens(f.X).(*ast.Ident); isID {
			if impPath, hasImp := fc.imports.importPaths[pkg.Name]; hasImp {
				switch impPath {
				case pkgPathGGUI:
					if untrackedGGUIBuilders[name] {
						return name
					}
				case pkgPathWidget:
					if untrackedWidgetBuilders[name] {
						return name
					}
				case pkgPathUI:
					if untrackedUIBuilders[name] {
						return name
					}
				}
				return ""
			}
		}
		if untrackedBuilderMethods[name] {
			return name
		}
	}
	return ""
}

func walkUntrackedBody(fc *fileContext, body *ast.BlockStmt, builderName string, diags *[]diagnostic) {
	if body == nil {
		return
	}
	ast.Inspect(body, func(n ast.Node) bool {
		// Stop descending into nested function literals (event handlers,
		// Derived/Effect/Reactive/Bind callbacks, etc.).
		if _, isLit := n.(*ast.FuncLit); isLit {
			return false
		}
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		// Skip Untrack(sig.Get) or Untrack(func() ...).
		if callTargetName(call.Fun) == "Untrack" {
			return false
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if ok && sel.Sel.Name == "Get" && len(call.Args) == 0 {
			if fc.info != nil {
				if recvT := fc.info.TypeOf(sel.X); isValidType(recvT) && !isGGUIReadableType(recvT) {
					return true
				}
			}
			*diags = append(*diags, diagnostic{
				pos:   fc.fset.Position(call.Pos()),
				check: "snapshotread",
				msg:   fmt.Sprintf(".Get() called directly inside untracked %s builder; read inside Derived/Reactive/Bind or use Untrack if snapshot is intentional", builderName),
			})
		}
		return true
	})
}

func isGGUIReadableType(t types.Type) bool {
	if _, ok := unwrapReactiveSourceType(t); ok {
		return true
	}
	pkgPath, name, _, _, ok := namedTypeInfo(t)
	if !ok {
		return false
	}
	if pkgPath == pkgPathGGUI || pkgPath == pkgPathReactive {
		return reactiveWrappers[name] || name == "Store"
	}
	return false
}

func returnsWidget(fc *fileContext, ft *ast.FuncType) bool {
	if ft == nil || ft.Results == nil || len(ft.Results.List) != 1 {
		return false
	}
	retExpr := ft.Results.List[0].Type
	if fc.info != nil {
		if tv, ok := fc.info.Types[retExpr]; ok && isValidType(tv.Type) {
			return isGGUIWidgetType(tv.Type)
		}
	}
	return typeBaseName(retExpr) == "Widget"
}

var gguiPostReceiverTypes = map[string]bool{
	"UI":          true,
	"Port":        true,
	"App":         true,
	"Window":      true,
	"Probe":       true,
	"NativeLease": true,
}

var gguiWritableTypes = map[string]bool{
	"StateValue":  true,
	"Store":       true,
	"Lens":        true,
	"Binding":     true,
	"Writable":    true,
	"TweenValue":  true,
	"SpringValue": true,
	"DraftValue":  true,
}

func isGGUIWritableType(t types.Type) bool {
	if findReactiveMethod(t, "setIn") != nil || findReactiveMethod(t, "update") != nil {
		return true
	}
	pkgPath, name, _, _, ok := namedTypeInfo(t)
	if !ok {
		return false
	}
	return (pkgPath == pkgPathGGUI || pkgPath == pkgPathReactive) && gguiWritableTypes[name]
}

// isGGUIPostMethodCall reports whether call invokes a ggui Post method
// (UI.Post, Port.Post, App.Post, Window.Post, Probe.Post, NativeLease.Post,
// frameLoop.Post/post) or a Post(func()) / Post(func(ggui.UI)) marshaling
// method on a wrapper type.
func isGGUIPostMethodCall(fc *fileContext, call *ast.CallExpr) bool {
	if call == nil || len(call.Args) != 1 {
		return false
	}
	sel, ok := unwrapParens(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	method := sel.Sel.Name
	if method != "Post" && !(fc.imports.inGGUI && method == "post") {
		return false
	}
	if fc.info != nil {
		if recvT := fc.info.TypeOf(sel.X); isValidType(recvT) {
			pkgPath, name, _, _, namedOK := namedTypeInfo(recvT)
			if namedOK && pkgPath == pkgPathGGUI && gguiPostReceiverTypes[name] {
				return true
			}
			// Allow wrapper/internal types exposing an exact Post(func()) or
			// Post(func(ggui.UI)) method (e.g. frameLoop.Post, ship/installer.(*Context).Post).
			if selObj := fc.info.Selections[sel]; selObj != nil {
				if fnObj, isFn := selObj.Obj().(*types.Func); isFn {
					if sig, isSig := fnObj.Type().(*types.Signature); isSig && isPostCallbackSig(sig) {
						return true
					}
				}
			}
			return false
		}
	}
	// Synthetic AST fallback when go/types did not resolve sel.X.
	return method == "Post"
}

// isPostCallbackSig reports whether sig has shape func(func()) or
// func(func(ggui.UI)) (optionally returning bool).
func isPostCallbackSig(sig *types.Signature) bool {
	if sig == nil || sig.Params().Len() != 1 || sig.Results().Len() > 1 {
		return false
	}
	if sig.Results().Len() == 1 {
		if basic, ok := types.Unalias(sig.Results().At(0).Type()).Underlying().(*types.Basic); !ok || basic.Info()&types.IsBoolean == 0 {
			return false
		}
	}
	cbSig, ok := types.Unalias(sig.Params().At(0).Type()).Underlying().(*types.Signature)
	if !ok || cbSig.Results().Len() != 0 {
		return false
	}
	switch cbSig.Params().Len() {
	case 0:
		return true
	case 1:
		pType := cbSig.Params().At(0).Type()
		if !isValidType(pType) {
			return true // unresolved ggui.UI in synthetic single-file test
		}
		pkgPath, name, _, _, namedOK := namedTypeInfo(pType)
		return namedOK && pkgPath == pkgPathGGUI && name == "UI"
	default:
		return false
	}
}

func isPostCallbackFuncTypeAST(fc *fileContext, ft *ast.FuncType) bool {
	if ft == nil || ft.Params == nil || len(ft.Params.List) != 1 {
		return false
	}
	inner, ok := unwrapParens(ft.Params.List[0].Type).(*ast.FuncType)
	if !ok {
		return false
	}
	if inner.Results != nil && len(inner.Results.List) > 0 {
		return false
	}
	if inner.Params == nil || len(inner.Params.List) == 0 {
		return true
	}
	if len(inner.Params.List) == 1 {
		if fc.imports.matchCapabilityType(inner.Params.List[0].Type, map[string]bool{"UI": true}) == "UI" {
			return true
		}
		return typeBaseName(inner.Params.List[0].Type) == "UI"
	}
	return false
}

// checkOffThread flags direct signal .Set()/.Update() or Store.Edit() calls
// inside goroutines (`go func() { ... }()`, `go worker(...)`, `go s.Set(1)`)
// when not marshaled through a real ggui Post(...) method or local post callback.
func checkOffThread(fc *fileContext, diags *[]diagnostic) {
	sameFileFuncs := make(map[string]*ast.FuncDecl)
	postHelperObjs := make(map[types.Object]bool)
	postHelperNames := make(map[string]bool)

	for _, decl := range fc.file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		if fn.Recv == nil {
			sameFileFuncs[fn.Name.Name] = fn
		}
		if isSameFilePostWrapper(fc, fn) {
			if fc.info != nil {
				if obj := fc.info.Defs[fn.Name]; obj != nil {
					postHelperObjs[obj] = true
				}
			}
			postHelperNames[fn.Name.Name] = true
		}
	}

	reported := make(map[token.Pos]bool)
	visitedFuncs := make(map[*ast.FuncDecl]bool)

	checkFuncDecl := func(fn *ast.FuncDecl) {
		localPostVars := collectLocalPostVars(fc, fn.Type, fn.Body)
		localClosures := collectLocalClosures(fn.Body)

		ast.Inspect(fn.Body, func(n ast.Node) bool {
			goStmt, ok := n.(*ast.GoStmt)
			if !ok || goStmt.Call == nil {
				return true
			}
			// 1. `go func(...) { ... }(...)`
			if fl, ok := unwrapParens(goStmt.Call.Fun).(*ast.FuncLit); ok && fl.Body != nil {
				walkGoroutineBody(fc, fl.Body, localPostVars, postHelperObjs, postHelperNames, sameFileFuncs, visitedFuncs, reported, diags)
				return true
			}
			// 2. Direct off-thread call: `go s.Set(1)`, `go s.Update(fn)`, `go st.Edit(fn)`
			if checkOffThreadCall(fc, goStmt.Call, reported, diags) {
				return true
			}
			// 3. `go worker(...)` where worker is a local closure or same-file function.
			if id, ok := stripIndexExpr(goStmt.Call.Fun).(*ast.Ident); ok {
				if fl, ok := localClosures[id.Name]; ok && fl.Body != nil {
					walkGoroutineBody(fc, fl.Body, localPostVars, postHelperObjs, postHelperNames, sameFileFuncs, visitedFuncs, reported, diags)
					return true
				}
				if targetFn, ok := sameFileFuncs[id.Name]; ok && targetFn.Body != nil && !visitedFuncs[targetFn] {
					visitedFuncs[targetFn] = true
					fnPosts := collectLocalPostVars(fc, targetFn.Type, targetFn.Body)
					walkGoroutineBody(fc, targetFn.Body, fnPosts, postHelperObjs, postHelperNames, sameFileFuncs, visitedFuncs, reported, diags)
					return true
				}
			}
			return true
		})
	}

	for _, decl := range fc.file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Body != nil {
			checkFuncDecl(fn)
		}
	}
}

// isSameFilePostWrapper reports whether fn is a same-file helper/method with a
// Post callback signature (func(func()) / func(func(ggui.UI))) whose body
// delegates to a Post(...) method or a `post` callback field/variable.
func isSameFilePostWrapper(fc *fileContext, fn *ast.FuncDecl) bool {
	if fn == nil || fn.Type == nil || fn.Body == nil {
		return false
	}
	hasPostSig := false
	if fc.info != nil {
		if obj := fc.info.Defs[fn.Name]; obj != nil {
			if sig, ok := obj.Type().(*types.Signature); ok {
				hasPostSig = isPostCallbackSig(sig)
			}
		}
	}
	if !hasPostSig {
		hasPostSig = isPostCallbackFuncTypeAST(fc, fn.Type)
	}
	if !hasPostSig {
		return false
	}
	delegates := false
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if delegates {
			return false
		}
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) != 1 {
			return true
		}
		if isGGUIPostMethodCall(fc, call) {
			delegates = true
			return false
		}
		switch fun := unwrapParens(call.Fun).(type) {
		case *ast.Ident:
			if fun.Name == "post" {
				delegates = true
				return false
			}
		case *ast.SelectorExpr:
			if fun.Sel.Name == "post" || fun.Sel.Name == "Post" {
				delegates = true
				return false
			}
		}
		return true
	})
	return delegates
}

func collectLocalPostVars(fc *fileContext, ft *ast.FuncType, body *ast.BlockStmt) map[string]bool {
	posts := make(map[string]bool)
	if ft != nil && ft.Params != nil {
		for _, field := range ft.Params.List {
			isPost := false
			if fc.info != nil {
				if tv, ok := fc.info.Types[field.Type]; ok && isValidType(tv.Type) {
					if sig, isSig := types.Unalias(tv.Type).Underlying().(*types.Signature); isSig {
						isPost = isPostCallbackSig(sig)
					}
				}
			}
			if !isPost {
				if paramFT, ok := unwrapParens(field.Type).(*ast.FuncType); ok {
					isPost = isPostCallbackFuncTypeAST(fc, paramFT)
				}
			}
			if isPost {
				for _, name := range field.Names {
					if name.Name == "post" {
						posts[name.Name] = true
					}
				}
			}
		}
	}
	if body != nil {
		ast.Inspect(body, func(n ast.Node) bool {
			s, ok := n.(*ast.AssignStmt)
			if !ok || s.Tok != token.DEFINE {
				return true
			}
			for i, lhs := range s.Lhs {
				id, ok := lhs.(*ast.Ident)
				if !ok || id.Name != "post" {
					continue
				}
				if fc.info != nil {
					if obj := fc.info.Defs[id]; obj != nil && isValidType(obj.Type()) {
						if sig, isSig := types.Unalias(obj.Type()).Underlying().(*types.Signature); isSig && isPostCallbackSig(sig) {
							posts[id.Name] = true
							continue
						}
					}
				}
				if i < len(s.Rhs) {
					if fl, ok := unwrapParens(s.Rhs[i]).(*ast.FuncLit); ok && isPostCallbackFuncTypeAST(fc, fl.Type) {
						posts[id.Name] = true
					}
				}
			}
			return true
		})
	}
	return posts
}

func collectLocalClosures(body *ast.BlockStmt) map[string]*ast.FuncLit {
	closures := make(map[string]*ast.FuncLit)
	if body == nil {
		return closures
	}
	ast.Inspect(body, func(n ast.Node) bool {
		as, ok := n.(*ast.AssignStmt)
		if !ok || len(as.Lhs) != len(as.Rhs) {
			return true
		}
		for i, lhs := range as.Lhs {
			id, ok := unwrapParens(lhs).(*ast.Ident)
			if !ok || id.Name == "_" {
				continue
			}
			if fl, ok := unwrapParens(as.Rhs[i]).(*ast.FuncLit); ok {
				closures[id.Name] = fl
			}
		}
		return true
	})
	return closures
}

func isSafePostCall(fc *fileContext, call *ast.CallExpr, localPostVars map[string]bool, postHelperObjs map[types.Object]bool, postHelperNames map[string]bool) bool {
	if isGGUIPostMethodCall(fc, call) {
		return true
	}
	if len(call.Args) != 1 {
		return false
	}
	// Same-file Post wrapper method/function (e.g. Controller.postUI).
	if fc.info != nil {
		if _, _, fnObj, resolved := resolveCallFunc(fc.info, call); resolved && postHelperObjs[fnObj] {
			return true
		}
	} else if len(postHelperNames) > 0 {
		if sel, ok := unwrapParens(call.Fun).(*ast.SelectorExpr); ok && postHelperNames[sel.Sel.Name] {
			return true
		}
		if id, ok := unwrapParens(call.Fun).(*ast.Ident); ok && postHelperNames[id.Name] {
			return true
		}
	}
	// Local `post` callback parameter/variable of type func(func()) / func(func(ggui.UI)).
	if id, ok := unwrapParens(call.Fun).(*ast.Ident); ok && id.Name == "post" {
		if fc.info != nil {
			if obj := fc.info.Uses[id]; obj != nil {
				// Must be a local variable/parameter, NOT a package-level function.
				if v, isVar := obj.(*types.Var); isVar && isValidType(v.Type()) {
					if sig, isSig := types.Unalias(v.Type()).Underlying().(*types.Signature); isSig {
						return isPostCallbackSig(sig)
					}
					return false
				}
				return false
			}
		}
		return localPostVars[id.Name]
	}
	return false
}

func checkOffThreadCall(fc *fileContext, call *ast.CallExpr, reported map[token.Pos]bool, diags *[]diagnostic) bool {
	sel, ok := unwrapParens(call.Fun).(*ast.SelectorExpr)
	if !ok || len(call.Args) != 1 {
		return false
	}
	method := sel.Sel.Name
	if method != "Set" && method != "Update" && method != "Edit" {
		return false
	}
	if fc.info != nil {
		if recvT := fc.info.TypeOf(sel.X); isValidType(recvT) {
			if !isGGUIWritableType(recvT) {
				return false
			}
			if !reported[call.Pos()] {
				reported[call.Pos()] = true
				*diags = append(*diags, diagnostic{
					pos:   fc.fset.Position(call.Pos()),
					check: "offthread",
					msg:   fmt.Sprintf(".%s() called inside goroutine; marshal UI state writes with Post(...)", method),
				})
			}
			return true
		}
	}
	// AST fallback when go/types could not resolve sel.X.
	if id, isIdent := sel.X.(*ast.Ident); isIdent && isNonSignalReceiver(id.Name) {
		return false
	}
	if !reported[call.Pos()] {
		reported[call.Pos()] = true
		*diags = append(*diags, diagnostic{
			pos:   fc.fset.Position(call.Pos()),
			check: "offthread",
			msg:   fmt.Sprintf(".%s() called inside goroutine; marshal UI state writes with Post(...)", method),
		})
	}
	return true
}

func walkGoroutineBody(
	fc *fileContext,
	node ast.Node,
	localPostVars map[string]bool,
	postHelperObjs map[types.Object]bool,
	postHelperNames map[string]bool,
	sameFileFuncs map[string]*ast.FuncDecl,
	visitedFuncs map[*ast.FuncDecl]bool,
	reported map[token.Pos]bool,
	diags *[]diagnostic,
) {
	ast.Inspect(node, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		// Stop descending only into genuine ggui Post(...) methods or local post callbacks.
		if isSafePostCall(fc, call, localPostVars, postHelperObjs, postHelperNames) {
			return false
		}
		checkOffThreadCall(fc, call, reported, diags)
		return true
	})
}

func isNonSignalReceiver(name string) bool {
	switch name {
	case "flag", "flags", "header", "headers", "h", "env", "os", "http", "url", "query", "q", "atomic":
		return true
	default:
		return false
	}
}

func callTargetName(fun ast.Expr) string {
	switch f := fun.(type) {
	case *ast.Ident:
		return f.Name
	case *ast.SelectorExpr:
		return f.Sel.Name
	case *ast.IndexExpr:
		return callTargetName(f.X)
	case *ast.IndexListExpr:
		return callTargetName(f.X)
	default:
		return ""
	}
}
