package ui_test

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"maps"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

// receiverType returns the base type name of a method receiver, dropping the
// pointer and any type parameters: "*ToggleGroupWidget[T]" is "ToggleGroupWidget".
func receiverType(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) != 1 {
		return ""
	}
	expr := fn.Recv.List[0].Type
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = star.X
	}
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.IndexExpr:
		if id, ok := e.X.(*ast.Ident); ok {
			return id.Name
		}
	case *ast.IndexListExpr:
		if id, ok := e.X.(*ast.Ident); ok {
			return id.Name
		}
	}
	return ""
}

// Controls built on Interactive, including indirect embeddings, must expose
// their own fluent Key rather than only the implementation-level SetKey.
func TestPublicKeySettersReturnTheirOwnControl(t *testing.T) {
	t.Parallel()
	checked := 0
	for _, dir := range controlDirs {
		fset := token.NewFileSet()
		types := map[string]*ast.StructType{}
		keys := map[string]*ast.FuncDecl{}
		for _, file := range parseSourcesIn(t, dir, fset, 0, false) {
			for _, decl := range file.Decls {
				switch d := decl.(type) {
				case *ast.FuncDecl:
					if d.Name.Name == "Key" && receiverType(d) != "" {
						keys[receiverType(d)] = d
					}
				case *ast.GenDecl:
					for _, spec := range d.Specs {
						if ts, ok := spec.(*ast.TypeSpec); ok {
							if st, ok := ts.Type.(*ast.StructType); ok {
								types[ts.Name.Name] = st
							}
						}
					}
				}
			}
		}
		var base func(ast.Expr) string
		base = func(e ast.Expr) string {
			switch e := e.(type) {
			case *ast.Ident:
				return e.Name
			case *ast.StarExpr:
				return base(e.X)
			case *ast.IndexExpr:
				return base(e.X)
			case *ast.IndexListExpr:
				return base(e.X)
			case *ast.SelectorExpr:
				return base(e.X) + "." + e.Sel.Name
			}
			return ""
		}
		var hasKey func(string, map[string]bool) bool
		hasKey = func(name string, visiting map[string]bool) bool {
			if name == "ggui.Interactive" || keys[name] != nil {
				return true
			}
			if visiting[name] || types[name] == nil {
				return false
			}
			visiting[name] = true
			defer delete(visiting, name)
			for _, f := range types[name].Fields.List {
				if len(f.Names) == 0 && hasKey(base(f.Type), visiting) {
					return true
				}
			}
			return false
		}
		printed := func(e ast.Expr) string {
			var b bytes.Buffer
			if err := format.Node(&b, fset, e); err != nil {
				t.Fatal(err)
			}
			return b.String()
		}
		for name := range types {
			if !ast.IsExported(name) || !hasKey(name, map[string]bool{}) {
				continue
			}
			checked++
			method := keys[name]
			if method == nil {
				t.Errorf("%s/%s inherits Key without returning its own pointer type", dir, name)
				continue
			}
			if method.Type.Results == nil || len(method.Type.Results.List) != 1 ||
				printed(method.Type.Results.List[0].Type) != printed(method.Recv.List[0].Type) {
				t.Errorf("%s/%s.Key must return its receiver type", dir, name)
			}
		}
	}
	if checked == 0 {
		t.Fatal("no keyed controls found")
	}
}

// TestDisabledSettersComeInPairs checks every exported pointer-receiver
// Disabled setter, including wrappers and indirectly embedded controls.
// Description values such as CommandEntry and AccordionSection have value
// receivers and intentionally keep their static Disabled option.
func TestDisabledSettersComeInPairs(t *testing.T) {
	t.Parallel()
	checked := 0
	for _, dir := range controlDirs {
		fset := token.NewFileSet()
		setters := map[string]map[string]*ast.FuncDecl{}
		for _, file := range parseSourcesIn(t, dir, fset, 0, false) {
			for _, decl := range file.Decls {
				switch d := decl.(type) {
				case *ast.FuncDecl:
					if d.Name.Name != "Disabled" && d.Name.Name != "BindDisabled" {
						continue
					}
					recv := receiverType(d)
					if recv == "" {
						continue
					}
					if _, pointer := d.Recv.List[0].Type.(*ast.StarExpr); !pointer || !ast.IsExported(recv) {
						continue
					}
					if setters[recv] == nil {
						setters[recv] = map[string]*ast.FuncDecl{}
					}
					setters[recv][d.Name.Name] = d
				}
			}
		}
		checked += len(setters)
		for name, got := range setters {
			_, hasSet := got["Disabled"]
			_, hasBind := got["BindDisabled"]
			switch {
			case hasSet && !hasBind:
				t.Errorf("%s/%s has Disabled but no BindDisabled: a caller cannot follow a signal without rebuilding it", dir, name)
			case hasBind && !hasSet:
				t.Errorf("%s/%s has BindDisabled but no Disabled: a caller cannot set the state outright", dir, name)
			}
		}
	}
	if checked == 0 {
		t.Fatal("no controls found; the scan is broken, not the package")
	}
}

// Reactive property methods are discoverable by one prefix and keep chaining
// on the concrete widget. The literal counterpart uses the same value type.
func TestBindingSettersHaveTypedFluentCounterparts(t *testing.T) {
	t.Parallel()
	checked := 0
	for _, dir := range controlDirs {
		fset := token.NewFileSet()
		methods := map[string]map[string]*ast.FuncDecl{}
		print := func(n ast.Node) string { var b bytes.Buffer; format.Node(&b, fset, n); return b.String() }
		for _, file := range parseSourcesIn(t, dir, fset, 0, false) {
			for _, decl := range file.Decls {
				f, ok := decl.(*ast.FuncDecl)
				if !ok || f.Recv == nil {
					continue
				}
				typ := receiverType(f)
				if methods[typ] == nil {
					methods[typ] = map[string]*ast.FuncDecl{}
				}
				methods[typ][f.Name.Name] = f
			}
		}
		for typ, ms := range methods {
			for name, f := range ms {
				if !strings.HasPrefix(name, "Bind") || f.Type.Params == nil || len(f.Type.Params.List) != 1 {
					continue
				}
				arg, ok := f.Type.Params.List[0].Type.(*ast.IndexExpr)
				if !ok {
					continue
				}
				base := print(arg.X)
				if base != "ggui.Readable" && base != "ggui.Binding" {
					continue
				}
				checked++
				if f.Type.Results == nil || len(f.Type.Results.List) != 1 || print(f.Type.Results.List[0].Type) != print(f.Recv.List[0].Type) {
					t.Errorf("%s/%s.%s must return its concrete receiver", dir, typ, name)
				}
				literal := ms[strings.TrimPrefix(name, "Bind")]
				if literal == nil || literal.Type.Params == nil || len(literal.Type.Params.List) != 1 {
					t.Errorf("%s/%s.%s has no literal counterpart", dir, typ, name)
					continue
				}
				if print(literal.Type.Params.List[0].Type) != print(arg.Index) {
					t.Errorf("%s/%s.%s literal type mismatch", dir, typ, name)
				}
			}
		}
	}
	if checked == 0 {
		t.Fatal("no bindings checked")
	}
}

var controlDirs = []string{".", "chart", "chat"}

// parseSourcesIn parses the Go files in dir, the tests among them only when
// tests is set, keyed by path relative to ui. It reads every file whatever its
// build constraints, as a check of the source's shape wants.
func parseSourcesIn(t *testing.T, dir string, fset *token.FileSet, mode parser.Mode, tests bool) map[string]*ast.File {
	t.Helper()
	pattern := "*.go"
	if dir != "." {
		pattern = filepath.Join(dir, "*.go")
	}
	names, err := filepath.Glob(pattern)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]*ast.File{}
	for _, name := range names {
		if !tests && strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, mode)
		if err != nil {
			t.Fatal(err)
		}
		files[name] = f
	}
	return files
}

// parseControlSources parses the Go files across ui, ui/chart and ui/chat.
func parseControlSources(t *testing.T, fset *token.FileSet, mode parser.Mode, tests bool) map[string]*ast.File {
	t.Helper()
	files := map[string]*ast.File{}
	for _, dir := range controlDirs {
		maps.Copy(files, parseSourcesIn(t, dir, fset, mode, tests))
	}
	return files
}

type namedControl interface {
	ggui.Widget
	ggui.Semantic
	ui.Named
}

func TestFieldNamePriority(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		make func() namedControl
	}{
		{"input OTP", func() namedControl { return ui.InputOTP(ggui.State(""), 6) }},
		{"editor", func() namedControl { return widget.TextInput(ggui.State("")).Placeholder("Hint") }},
		{"textfield", func() namedControl { return ui.TextField(ggui.State("")).Placeholder("Hint") }},
		{"combobox", func() namedControl { return ui.Combobox(ggui.State(1)).Options([]int{1, 2}) }},
		{"datepicker", func() namedControl { return ui.DatePicker(ggui.State(time.Time{})) }},
		{"menu", func() namedControl { return ui.MenuWith(widget.Text("Icon"), ui.MenuItem("Open", nil)) }},
		{"radios", func() namedControl { return ui.Radios(ggui.State(1)).Options([]int{1, 2}) }},
		{"toggle group", func() namedControl { return ui.ToggleGroup(ggui.State(1)).Options([]int{1, 2}) }},
		{"calendar", func() namedControl { return ui.Calendar(ggui.State(time.Time{})) }},
		{"accordion", func() namedControl {
			return ui.Accordion(ggui.State([]string{}), ui.AccordionItem("a", "A", widget.Text("Body")))
		}},
		{"input group", func() namedControl { return ui.InputGroup(widget.TextInput(ggui.State("")).Placeholder("Hint")) }},
	}
	for _, tc := range cases {
		for _, explicit := range []bool{false, true} {
			t.Run(tc.name+strconv.FormatBool(explicit), func(t *testing.T) {
				control := tc.make()
				if control.HasName() {
					t.Fatal("fallback counted as explicit name")
				}
				want := "Field name"
				if explicit {
					control.SetName("Custom")
					want = "Custom"
				}
				field := ui.Field("Field name", control)
				role, name := control.Semantics()
				if name != want || !control.HasName() {
					t.Fatalf("name=%q, want %q", name, want)
				}
				p := ggui.NewProbe(field, ggui.Sz(600, 700))
				defer p.Close()
				node(t, p.Semantics(), role, want)
				if role == ggui.RoleTextField || role == ggui.RoleCombobox || role == ggui.RoleMenu {
					if _, ok := p.Find(want); !ok {
						t.Fatalf("Probe missing %q", want)
					}
				}
			})
		}
	}
	// User-provided visible labels count as explicit names.
	b := ui.Button("Visible", nil)
	ui.Field("Outer", b)
	if _, name := b.Semantics(); name != "Visible" {
		t.Fatal(name)
	}
}

func TestNamingDoesNotChangeOptionFormatting(t *testing.T) {
	t.Parallel()
	selected := ggui.State(2)
	s := ui.Select(selected).Options([]int{1, 2}).Format(func(n int) string { return "Option " + strconv.Itoa(n) }).Name("Choice")
	p := ggui.NewProbe(ui.Field("Outer", s), ggui.Sz(300, 300))
	defer p.Close()
	if n := node(t, p.Semantics(), ggui.RoleSelect, "Choice"); n.Value != "Option 2" {
		t.Fatal(n)
	}
	s.Popup().Show()
	node(t, p.Semantics(), ggui.RoleOption, "Option 1")
}

// Exercise the public fluent setters, including their last-setting-wins contract,
// on each implementation instead of merely checking that the methods exist.
func checkDisabled[W interface {
	ggui.Widget
	Disabled(bool) W
	BindDisabled(ggui.Readable[bool]) W
}](t *testing.T, w W, role ggui.Role, name string) {
	t.Helper()
	busy := ggui.State(false)
	w.BindDisabled(busy)
	p := ggui.NewProbe(w, ggui.Sz(500, 500))
	defer p.Close()
	check := func(want bool) {
		t.Helper()
		if n := node(t, p.Semantics(), role, name); n.Disabled != want {
			t.Fatalf("disabled=%v, want %v", n.Disabled, want)
		}
	}
	check(false)
	busy.Set(true)
	check(true)
	w.Disabled(false)
	check(false)
	busy.Set(false)
	busy.Set(true)
	check(false)
	w.Disabled(true).BindDisabled(busy)
	check(true)
	busy.Set(false)
	check(false)
	replacement := ggui.State(false)
	w.BindDisabled(replacement)
	busy.Set(true)
	check(false)
	replacement.Set(true)
	check(true)
}

func TestDisabledSettingsAcrossControls(t *testing.T) {
	t.Parallel()
	t.Run("input OTP", func(t *testing.T) {
		checkDisabled(t, ui.InputOTP(ggui.State(""), 6).Name("Code"), ggui.RoleTextField, "Code")
	})
	t.Run("carousel", func(t *testing.T) {
		checkDisabled(t, ui.Carousel(ggui.State(0), widget.Text("1"), widget.Text("2")).Name("Slides"), ggui.RoleGroup, "Slides")
	})
	t.Run("button", func(t *testing.T) { checkDisabled(t, ui.Button("B", nil), ggui.RoleButton, "B") })
	t.Run("checkbox", func(t *testing.T) { checkDisabled(t, ui.Checkbox(ggui.State(false), "C"), ggui.RoleCheckbox, "C") })
	t.Run("switch", func(t *testing.T) { checkDisabled(t, ui.Switch(ggui.State(false), "S"), ggui.RoleSwitch, "S") })
	t.Run("radio", func(t *testing.T) { checkDisabled(t, ui.Radio(ggui.State(1), 1, "R"), ggui.RoleRadio, "R") })
	t.Run("radios", func(t *testing.T) {
		checkDisabled(t, ui.Radios(ggui.State(1)).Options([]int{1, 2}), ggui.RoleRadio, "1")
	})
	t.Run("slider", func(t *testing.T) {
		checkDisabled(t, ui.Slider(ggui.State(0.0), 0, 10).Name("S"), ggui.RoleSlider, "S")
	})
	t.Run("editor", func(t *testing.T) {
		checkDisabled(t, widget.TextInput(ggui.State("")).Name("E"), ggui.RoleTextField, "E")
	})
	t.Run("textfield", func(t *testing.T) { checkDisabled(t, ui.TextField(ggui.State("")).Name("E"), ggui.RoleTextField, "E") })
	t.Run("input group", func(t *testing.T) {
		checkDisabled(t, ui.InputGroup(widget.TextInput(ggui.State("")).Name("E")), ggui.RoleTextField, "E")
	})
	t.Run("select", func(t *testing.T) {
		checkDisabled(t, ui.Select(ggui.State(1)).Options([]int{1, 2}).Name("S"), ggui.RoleSelect, "S")
	})
	t.Run("combobox", func(t *testing.T) {
		checkDisabled(t, ui.Combobox(ggui.State(1)).Options([]int{1, 2}), ggui.RoleCombobox, "Choose option")
	})
	t.Run("datepicker", func(t *testing.T) {
		checkDisabled(t, ui.DatePicker(ggui.State(time.Time{})), ggui.RoleButton, "Choose date")
	})
	t.Run("menu", func(t *testing.T) { checkDisabled(t, ui.Menu("M", ui.MenuItem("Open", nil)), ggui.RoleMenu, "M") })
	t.Run("menu item", func(t *testing.T) { checkDisabled(t, ui.MenuItem("Open", nil), ggui.RoleMenuItem, "Open") })
	t.Run("contextmenu", func(t *testing.T) {
		checkDisabled(t, ui.ContextMenu(widget.Text("Content"), ui.MenuItem("Open", nil)), ggui.RoleMenu, "Context menu")
	})
	t.Run("tabs", func(t *testing.T) {
		checkDisabled(t, ui.Tabs(ggui.State(0), ui.Tab("T", widget.Text("Page"))), ggui.RoleTab, "T")
	})
	t.Run("calendar", func(t *testing.T) {
		checkDisabled(t, ui.Calendar(ggui.State(time.Time{})), ggui.RoleButton, "Next month")
	})
	t.Run("pagination", func(t *testing.T) {
		checkDisabled(t, ui.Pagination(ggui.State(2), ggui.State(3)), ggui.RoleButton, "Next")
	})
	t.Run("sidebar", func(t *testing.T) {
		checkDisabled(t, ui.Sidebar(ggui.State("a"), ui.SidebarItem("a", "A")), ggui.RoleTab, "A")
	})
	t.Run("resizable", func(t *testing.T) {
		checkDisabled(t, ui.Resizable(ggui.State(.5), widget.Text("A"), widget.Text("B")), ggui.RoleSeparator, "Resize panels")
	})
	t.Run("collapsible", func(t *testing.T) {
		checkDisabled(t, ui.Collapsible(ggui.State(true), "C", widget.Text("Body")), ggui.RoleDisclosure, "C")
	})
	t.Run("toggle group", func(t *testing.T) {
		checkDisabled(t, ui.ToggleGroup(ggui.State(1)).Options([]int{1, 2}), ggui.RoleRadio, "1")
	})
}

func checkPopupDisabled[W interface {
	ggui.Widget
	BindDisabled(ggui.Readable[bool]) W
	Popup() *widget.PopupWidget
}](t *testing.T, w W) {
	busy := ggui.State(false)
	w.BindDisabled(busy)
	p := ggui.NewProbe(w, ggui.Sz(500, 500))
	defer p.Close()
	p.Frame()
	w.Popup().Show()
	p.Frame()
	if !w.Popup().IsOpen() {
		t.Fatal("popup did not open")
	}
	busy.Set(true)
	p.Frame()
	if w.Popup().IsOpen() {
		t.Fatal("disabled popup stayed open")
	}
	w.Popup().Show()
	p.Frame()
	if w.Popup().IsOpen() {
		t.Fatal("disabled popup reopened")
	}
	busy.Set(false)
	p.Frame()
	w.Popup().Show()
	p.Frame()
	if !w.Popup().IsOpen() {
		t.Fatal("enabled popup could not reopen")
	}
}

func TestReactiveDisabledClosesPopups(t *testing.T) {
	t.Parallel()
	t.Run("select", func(t *testing.T) { checkPopupDisabled(t, ui.Select(ggui.State(1)).Options([]int{1, 2})) })
	t.Run("combobox", func(t *testing.T) { checkPopupDisabled(t, ui.Combobox(ggui.State(1)).Options([]int{1, 2})) })
	t.Run("datepicker", func(t *testing.T) { checkPopupDisabled(t, ui.DatePicker(ggui.State(time.Time{}))) })
	t.Run("menu", func(t *testing.T) { checkPopupDisabled(t, ui.Menu("M", ui.MenuItem("Open", nil))) })
	t.Run("contextmenu", func(t *testing.T) {
		checkPopupDisabled(t, ui.ContextMenu(widget.Text("Content"), ui.MenuItem("Open", nil)))
	})
}

func TestInputGroupPreservesEditorBindingAndAddon(t *testing.T) {
	t.Parallel()
	value := ggui.State("abc")
	childDisabled, groupDisabled := ggui.State(false), ggui.State(false)
	editor := widget.TextInput(value).Name("Editor").BindDisabled(childDisabled)
	clicks := 0
	group := ui.InputGroup(editor).BindDisabled(groupDisabled).Trailing(ui.Button("Addon", func() { clicks++ }))
	p := ggui.NewProbe(group, ggui.Sz(400, 50))
	defer p.Close()
	p.Tap("Editor")
	groupDisabled.Set(true)
	n := node(t, p.Semantics(), ggui.RoleTextField, "Editor")
	if !n.Disabled {
		t.Fatal("editor is enabled")
	}
	if _, ok := p.Find("Editor"); ok {
		t.Fatal("disabled editor has hit regions")
	}
	p.Click(ggui.Pt(2, 20))
	p.Type(ggui.Mods{}, ggui.KeyDelete)
	p.PerformAction(n.ID, ggui.Action{Kind: ggui.ActionSetValue, Text: "changed"})
	if ggui.Untrack(value.Get) != "abc" {
		t.Fatal("disabled editor accepted input")
	}
	p.Tap("Addon")
	if clicks != 1 {
		t.Fatal("addon should remain usable")
	}
	childDisabled.Set(true)
	groupDisabled.Set(false)
	if !node(t, p.Semantics(), ggui.RoleTextField, "Editor").Disabled {
		t.Fatal("group erased child disabled setting")
	}
	childDisabled.Set(false)
	if node(t, p.Semantics(), ggui.RoleTextField, "Editor").Disabled {
		t.Fatal("child binding no longer updates")
	}
	p.Tap("Editor")
	p.Type(ggui.Mods{}, ggui.KeyBackspace)
	if ggui.Untrack(value.Get) == "abc" {
		t.Fatal("re-enabled editor did not accept input")
	}
}

func TestInheritedInputDisabledCannotBeClearedByDescendant(t *testing.T) {
	t.Parallel()
	editor := widget.TextInput(ggui.State("value")).Name("Editor")
	w := ggui.Provide(ggui.InputDisabledKey, true, ggui.Provide(ggui.InputDisabledKey, false, ui.InputGroup(editor).Disabled(false)))
	p := ggui.NewProbe(w, ggui.Sz(300, 50))
	defer p.Close()
	if !node(t, p.Semantics(), ggui.RoleTextField, "Editor").Disabled {
		t.Fatal("descendant cleared inherited disabling")
	}
	if _, ok := p.Find("Editor"); ok {
		t.Fatal("disabled editor can receive focus")
	}
}

func TestPaginationDisabledDoesNotSubscribeBuilder(t *testing.T) {
	t.Parallel()
	pages := ggui.State(3)
	builds := 0
	p := ggui.ProbeBuilder(func() ggui.Widget {
		builds++
		return ui.Pagination(ggui.State(1), pages).Disabled(false)
	}, ggui.Sz(500, 60))
	defer p.Close()
	p.Frame()
	pages.Set(4)
	p.Frame()
	if builds != 1 {
		t.Fatalf("pages triggered %d builds", builds)
	}
	node(t, p.Semantics(), ggui.RoleButton, "Page 4")
}

func TestDisabledMenuClosesSharedMenubarPopup(t *testing.T) {
	t.Parallel()
	busy := ggui.State(false)
	menu := ui.Menu("File", ui.MenuItem("Open", nil)).BindDisabled(busy)
	bar := ui.Menubar(menu)
	p := ggui.NewProbe(bar, ggui.Sz(400, 300))
	defer p.Close()
	p.Tap("File")
	if !bar.Popup().IsOpen() {
		t.Fatal("menu did not open")
	}
	busy.Set(true)
	p.Frame()
	if bar.Popup().IsOpen() {
		t.Fatal("shared popup stayed open after its menu was disabled")
	}
}

func TestTextFieldPreservesEditorDisabledBinding(t *testing.T) {
	t.Parallel()
	busy := ggui.State(true)
	field := ui.TextField(ggui.State("text")).Name("Field")
	field.Input().BindDisabled(busy)
	p := ggui.NewProbe(field, ggui.Sz(300, 50))
	defer p.Close()
	if !node(t, p.Semantics(), ggui.RoleTextField, "Field").Disabled {
		t.Fatal("editor binding lost")
	}
	field.Disabled(true)
	busy.Set(false)
	p.Frame()
	if !field.Input().IsDisabled() {
		t.Fatal("field did not disable editor")
	}
	field.Disabled(false)
	p.Frame()
	if field.Input().IsDisabled() {
		t.Fatal("inherited disabling was not cleared")
	}
	busy.Set(true)
	p.Frame()
	if !field.Input().IsDisabled() {
		t.Fatal("field erased editor binding")
	}
	if _, ok := p.Find("Field"); ok {
		t.Fatal("padding can focus disabled editor")
	}
}

func TestInputGroupNamesFollowEditor(t *testing.T) {
	t.Parallel()
	editor := widget.TextInput(ggui.State("")).Placeholder("Hint")
	group := ui.InputGroup(editor)
	p := ggui.NewProbe(group, ggui.Sz(300, 50))
	defer p.Close()
	role, name := group.Semantics()
	if group.HasName() || name != "Hint" {
		t.Fatal("placeholder must be a fallback")
	}
	node(t, p.Semantics(), role, name)
	editor.Name("Explicit")
	ui.Field("Outer", group)
	role, name = group.Semantics()
	if !group.HasName() || name != "Explicit" {
		t.Fatal("group did not preserve editor's current name")
	}
	node(t, p.Semantics(), role, name)
}

func TestDeprecatedAPIAliases(t *testing.T) {
	t.Parallel()
	open := ggui.State(false)
	pressed := ggui.State(false)
	var col ui.Column[int] = ui.TextCol("N", strconv.Itoa)
	var tableCol ui.TableColumn[int] = col
	widgets := []ggui.Widget{
		ui.ButtonOf(widget.Text("B"), nil),
		ui.MenuOf(widget.Text("M"), ui.MenuDivider(), ui.MenuItem("Item", nil)),
		ui.PopoverOf(widget.Text("P"), widget.Text("Body")),
		ui.ToggleOf(pressed, widget.Text("T")),
		ui.NavigationMenuLinkOf(widget.Text("L"), nil),
		ui.ButtonGroupTextOf(widget.Text("G")),
		ui.CollapsibleOf(open, widget.Text("C"), widget.Text("Body")),
		ui.Empty("None", "Nothing here"),
		ui.Table(ggui.Const([]int{1}), func(n int) int { return n }, tableCol),
	}
	for i, w := range widgets {
		if w == nil {
			t.Fatalf("deprecated wrapper %d returned nil", i)
		}
	}
}
