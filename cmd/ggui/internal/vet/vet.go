// Package vet runs lightweight stdlib-only static checks for common ggui mistakes.
//
// Checks:
//   - paintdirect: direct child.Paint(dst, ...) calls inside a Widget.Paint method
//     instead of dst.Paint(child, ...).
//   - snapshotread: signal.Get() called directly inside untracked builder closures
//     (Component, View, If, Keyed, Each, EachKeyed) instead of a reactive scope.
//   - offthread: signal.Set()/Update() called directly inside a goroutine literal
//     without marshaling back to the UI thread via Post(...).
//   - ctxescape: turn-bound capability tokens (Build, Read, UI, Layout, Paint)
//     escaping their synchronous turn via goroutines, fields, outer/package vars,
//     maps/slices, append, channels, returns, or composite literals.
//   - sourcefmt: Textf/Captionf/Sprintf format argument capability tokens,
//     argument count mismatches, and verb vs unwrapped Source[T] type mismatches.
//   - discardedwidget: expression statements calling fluent widget/entry builder
//     constructors or value-type fluent setters whose returned value is discarded.
//   - discardedfluent: expression statements discarding immutable value-fluent
//     results on UI Entry types/constructors, theme.Tokens/*theme.Theme,
//     i18n.Message, ggui.Env, and ggui.Constraints/layout.Constraints.
//   - misplacedrole: Expanded/Flexible/Flex/Shrinkable/Spacer placed directly or
//     via transparent proxies inside non-Flow containers instead of Row/Column.
package vet

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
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

// AnalyzePaths analyzes each root (files, directories, or dir/... patterns)
// and returns all diagnostics sorted deterministically by file, line, column.
func AnalyzePaths(roots []string, opts Options) ([]Diagnostic, error) {
	if len(roots) == 0 {
		roots = []string{"."}
	}
	var raw []diagnostic
	for _, root := range roots {
		clean := strings.TrimSuffix(root, "/...")
		if clean == "" {
			clean = "."
		}
		found, err := analyzePath(clean, opts.IncludeTests)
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
		return a.pos.Column - b.pos.Column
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

func analyzePath(root string, includeTests bool) ([]diagnostic, error) {
	info, err := os.Stat(root)
	if err != nil {
		return nil, err
	}
	resolver := newPkgResolver(root)
	fset := token.NewFileSet()
	var diags []diagnostic
	if !info.IsDir() {
		d, err := analyzeFileWithResolver(fset, root, resolver)
		return d, err
	}
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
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
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		if !includeTests && strings.HasSuffix(path, "_test.go") {
			return nil
		}
		d, err := analyzeFileWithResolver(fset, path, resolver)
		if err != nil {
			return err
		}
		diags = append(diags, d...)
		return nil
	})
	return diags, err
}

func analyzeFile(fset *token.FileSet, filename string) ([]diagnostic, error) {
	return analyzeFileWithResolver(fset, filename, nil)
}

func analyzeFileWithResolver(fset *token.FileSet, filename string, resolver *pkgResolver) ([]diagnostic, error) {
	src, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	return analyzeSourceWithResolver(fset, filename, src, resolver)
}

func analyzeSource(fset *token.FileSet, filename string, src []byte) ([]diagnostic, error) {
	return analyzeSourceWithResolver(fset, filename, src, nil)
}

func analyzeSourceWithResolver(fset *token.FileSet, filename string, src []byte, resolver *pkgResolver) ([]diagnostic, error) {
	file, err := parser.ParseFile(fset, filename, src, 0)
	if err != nil {
		return nil, err
	}
	var diags []diagnostic
	checkPaintDirect(fset, file, &diags)
	checkSnapshotRead(fset, file, &diags)
	checkOffThread(fset, file, &diags)
	checkCtxEscape(fset, file, &diags)
	checkSourceFmt(fset, file, &diags)
	checkDiscardedWidget(fset, file, resolver, &diags)
	checkDiscardedFluent(fset, file, &diags)
	checkMisplacedRole(fset, file, &diags)
	return diags, nil
}

// checkPaintDirect flags calls like child.Paint(dst, ...) inside a Widget.Paint
// method (func (r T) Paint(dst *Canvas, ...)) where the receiver is not dst.
func checkPaintDirect(fset *token.FileSet, file *ast.File, diags *[]diagnostic) {
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv == nil || fn.Name.Name != "Paint" || fn.Body == nil {
			continue
		}
		// Skip methods on Canvas itself.
		if isCanvasReceiver(fn.Recv) {
			continue
		}
		canvasParam := canvasParamName(fn.Type.Params)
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
			if arg0, ok := call.Args[0].(*ast.Ident); ok && arg0.Name == canvasParam {
				*diags = append(*diags, diagnostic{
					pos:   fset.Position(call.Pos()),
					check: "paintdirect",
					msg:   fmt.Sprintf("call %s.Paint(child, r) instead of calling Paint(%s, ...) directly", canvasParam, canvasParam),
				})
			}
			return true
		})
	}
}

func isCanvasReceiver(recv *ast.FieldList) bool {
	if recv == nil || len(recv.List) == 0 {
		return false
	}
	return typeBaseName(recv.List[0].Type) == "Canvas"
}

func canvasParamName(params *ast.FieldList) string {
	if params == nil || len(params.List) == 0 {
		return ""
	}
	first := params.List[0]
	if typeBaseName(first.Type) != "Canvas" {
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

// untrackedBuilders are constructors whose Widget-returning builder func literal
// runs once untracked unless values are read inside a reactive/binding closure.
var untrackedBuilders = map[string]bool{
	"Component":   true,
	"View":        true,
	"If":          true,
	"Remount":     true,
	"Each":        true,
	"EachKeyed":   true,
	"VirtualList": true,
	"NewApp":      true,
}

// checkSnapshotRead flags direct .Get() calls inside untracked builder func
// literals passed to Component/View/If/Keyed/Each/EachKeyed.
func checkSnapshotRead(fset *token.FileSet, file *ast.File, diags *[]diagnostic) {
	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		name := callTargetName(call.Fun)
		if !untrackedBuilders[name] {
			return true
		}
		for _, arg := range call.Args {
			fl, ok := arg.(*ast.FuncLit)
			if !ok || !returnsWidget(fl.Type) {
				continue
			}
			walkUntrackedBody(fset, fl.Body, name, diags)
		}
		return true
	})
}

func walkUntrackedBody(fset *token.FileSet, body *ast.BlockStmt, builderName string, diags *[]diagnostic) {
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
			*diags = append(*diags, diagnostic{
				pos:   fset.Position(call.Pos()),
				check: "snapshotread",
				msg:   fmt.Sprintf(".Get() called directly inside untracked %s builder; read inside Derived/Reactive/Bind or use Untrack if snapshot is intentional", builderName),
			})
		}
		return true
	})
}

func returnsWidget(ft *ast.FuncType) bool {
	if ft == nil || ft.Results == nil || len(ft.Results.List) != 1 {
		return false
	}
	return typeBaseName(ft.Results.List[0].Type) == "Widget"
}

// checkOffThread flags direct .Set() or .Update() calls inside `go func() { ... }()`
// goroutines when not wrapped in a Post(...) callback.
func checkOffThread(fset *token.FileSet, file *ast.File, diags *[]diagnostic) {
	ast.Inspect(file, func(n ast.Node) bool {
		goStmt, ok := n.(*ast.GoStmt)
		if !ok || goStmt.Call == nil {
			return true
		}
		fl, ok := goStmt.Call.Fun.(*ast.FuncLit)
		if !ok || fl.Body == nil {
			return true
		}
		walkGoroutineBody(fset, fl.Body, diags)
		return true
	})
}

func walkGoroutineBody(fset *token.FileSet, node ast.Node, diags *[]diagnostic) {
	ast.Inspect(node, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		// Stop descending into Post/post/postUI(...) callbacks, which execute on the UI thread.
		if strings.HasPrefix(strings.ToLower(callTargetName(call.Fun)), "post") {
			return false
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if ok && (sel.Sel.Name == "Set" || sel.Sel.Name == "Update") && len(call.Args) == 1 {
			// Skip common non-signal receivers (e.g. HTTP headers, sync/atomic, map-like flags).
			if id, isIdent := sel.X.(*ast.Ident); isIdent && isNonSignalReceiver(id.Name) {
				return true
			}
			*diags = append(*diags, diagnostic{
				pos:   fset.Position(call.Pos()),
				check: "offthread",
				msg:   fmt.Sprintf(".%s() called inside goroutine; marshal UI state writes with Post(...)", sel.Sel.Name),
			})
		}
		return true
	})
}

func isNonSignalReceiver(name string) bool {
	switch name {
	case "flag", "flags", "header", "headers", "h", "env", "os", "http", "url", "query", "q":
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
