package ui_test

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"maps"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/icons"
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
// Description values such as CommandEntry and AccordionEntry have value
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
				if base != "ggui.Readable" && base != "ggui.Binding" && base != "ggui.Source" {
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
		{"input group", func() namedControl { return ui.InputGroup(ui.BareTextInput(ggui.State("")).Placeholder("Hint")) }},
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
		checkDisabled(t, ui.InputGroup(ui.BareTextInput(ggui.State("")).Name("E")), ggui.RoleTextField, "E")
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
	group := ui.InputGroup(ui.GroupTextInput(editor)).BindDisabled(groupDisabled).Trailing(ui.Button("Addon", func() { clicks++ }))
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
	w := ggui.Provide(ggui.InputDisabledKey, true, ggui.Provide(ggui.InputDisabledKey, false, ui.InputGroup(ui.GroupTextInput(editor)).Disabled(false)))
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
	group := ui.InputGroup(ui.GroupTextInput(editor))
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

func assertPanicsAPI(t *testing.T, name string, fn func()) {
	t.Helper()
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("%s: expected panic, got none", name)
		}
	}()
	fn()
}

// TestPhase4EntryTypesAreNotWidgets verifies U-1 / D6: none of the 7 immutable
// Entry description types implement ggui.Widget (neither value nor pointer).
func TestPhase4EntryTypesAreNotWidgets(t *testing.T) {
	t.Parallel()
	widgetIface := reflect.TypeFor[ggui.Widget]()
	entries := []struct {
		name string
		typ  reflect.Type
	}{
		{"TabEntry", reflect.TypeFor[ui.TabEntry]()},
		{"MenuEntry", reflect.TypeFor[ui.MenuEntry]()},
		{"CommandEntry", reflect.TypeFor[ui.CommandEntry]()},
		{"SidebarEntry", reflect.TypeFor[ui.SidebarEntry]()},
		{"AccordionEntry", reflect.TypeFor[ui.AccordionEntry]()},
		{"ColumnEntry", reflect.TypeFor[ui.ColumnEntry[int]]()},
		{"ToastEntry", reflect.TypeFor[ui.ToastEntry]()},
	}
	for _, tc := range entries {
		if tc.typ.Implements(widgetIface) {
			t.Errorf("%s must not implement ggui.Widget", tc.name)
		}
		if reflect.PointerTo(tc.typ).Implements(widgetIface) {
			t.Errorf("*%s must not implement ggui.Widget", tc.name)
		}
	}
}

// TestPhase4FluentSettersReturnConcreteReceiver verifies U-4 via reflection:
// every fluent setter on concrete *Widget and ...Entry types returns its exact
// concrete receiver type, and ToggleWidget / NavigationMenuItemWidget have no
// anonymous *ButtonWidget struct embedding.
func TestPhase4FluentSettersReturnConcreteReceiver(t *testing.T) {
	t.Parallel()
	widgetIface := reflect.TypeFor[ggui.Widget]()
	allowedNonSelf := map[string]bool{
		"Input": true, "Trigger": true, "Popup": true, "Calendar": true,
		"Overlay": true, "Show": true, "Layout": true, "Describe": true,
		"Semantics": true, "Baseline": true, "Rect": true, "HitID": true,
		"ShortcutChord": true, "CaretRect": true, "HasName": true,
		"IsInert": true, "IsDisabled": true, "IsOpen": true, "Focused": true,
		"Vacant": true, "Act": true, "ConsumesKey": true, "HandlePointer": true,
		"TabStop": true, "CaptureDrag": true, "CaptureTouchDrag": true,
		"ClaimsChord": true,
	}

	widgetTypes := []reflect.Type{
		reflect.TypeFor[*ui.ToggleWidget](),
		reflect.TypeFor[*ui.ButtonWidget](),
		reflect.TypeFor[*ui.DrawerWidget](),
		reflect.TypeFor[*ui.SheetWidget](),
		reflect.TypeFor[*ui.DatePickerWidget](),
		reflect.TypeFor[*ui.DateRangePickerWidget](),
		reflect.TypeFor[*ui.TextFieldWidget](),
		reflect.TypeFor[*ui.TextAreaWidget](),
		reflect.TypeFor[*ui.SelectWidget[int]](),
		reflect.TypeFor[*ui.ComboboxWidget[int]](),
		reflect.TypeFor[*ui.NumberInputWidget](),
		reflect.TypeFor[*ui.SliderWidget](),
		reflect.TypeFor[*ui.CheckboxWidget](),
		reflect.TypeFor[*ui.SwitchWidget](),
		reflect.TypeFor[*ui.RadioGroupWidget[int]](),
		reflect.TypeFor[*ui.NavigationMenuItemWidget](),
		reflect.TypeFor[*ui.InputGroupWidget](),
		reflect.TypeFor[*ui.FormLabelWidget](),
		reflect.TypeFor[*ui.TableWidget[int, int]](),
	}
	for _, rt := range widgetTypes {
		for i := range rt.NumMethod() {
			m := rt.Method(i)
			if allowedNonSelf[m.Name] {
				continue
			}
			mt := m.Type
			if mt.NumOut() == 1 && mt.Out(0).Implements(widgetIface) && mt.Out(0) != rt {
				t.Errorf("%s.%s returns %s, want concrete receiver %s", rt, m.Name, mt.Out(0), rt)
			}
		}
	}

	// Verify ToggleWidget and NavigationMenuItemWidget do not publicly embed *ButtonWidget.
	for _, st := range []reflect.Type{
		reflect.TypeFor[ui.ToggleWidget](),
		reflect.TypeFor[ui.NavigationMenuItemWidget](),
	} {
		for i := range st.NumField() {
			f := st.Field(i)
			if f.Anonymous && f.Type == reflect.TypeFor[*ui.ButtonWidget]() {
				t.Errorf("%s must not embed *ButtonWidget", st.Name())
			}
		}
	}

	// Every fluent setter on the 7 value Entry types returns its exact value type.
	entryTypes := []reflect.Type{
		reflect.TypeFor[ui.TabEntry](),
		reflect.TypeFor[ui.MenuEntry](),
		reflect.TypeFor[ui.CommandEntry](),
		reflect.TypeFor[ui.SidebarEntry](),
		reflect.TypeFor[ui.AccordionEntry](),
		reflect.TypeFor[ui.ColumnEntry[int]](),
		reflect.TypeFor[ui.ToastEntry](),
	}
	for _, et := range entryTypes {
		for i := range et.NumMethod() {
			m := et.Method(i)
			if allowedNonSelf[m.Name] {
				continue
			}
			mt := m.Type
			if mt.NumOut() != 1 || mt.Out(0) != et {
				t.Errorf("%s.%s returns %v, want exact value receiver %s", et, m.Name, mt, et)
			}
		}
	}
}

// TestPhase4InputControlsImplementInvalidAndBindInvalid verifies U-3: all 11
// input controls implement Invalid(bool) and BindInvalid(Readable[bool])
// (accepting Source[bool]) returning their exact concrete receiver type, and
// BindInvalid panics immediately on nil and typed-nil sources.
func TestPhase4InputControlsImplementInvalidAndBindInvalid(t *testing.T) {
	t.Parallel()
	boolType := reflect.TypeFor[bool]()
	sourceBoolType := reflect.TypeFor[ggui.Source[bool]]()

	controls := []struct {
		name string
		make func() any
	}{
		{"TextFieldWidget", func() any { return ui.TextField(ggui.State("")) }},
		{"TextAreaWidget", func() any { return ui.TextArea(ggui.State("")) }},
		{"SelectWidget", func() any { return ui.Select(ggui.State(1)) }},
		{"ComboboxWidget", func() any { return ui.Combobox(ggui.State(1)) }},
		{"DatePickerWidget", func() any { return ui.DatePicker(ggui.State(time.Time{})) }},
		{"DateRangePickerWidget", func() any { return ui.DateRangePicker(ggui.State(ui.DateRange{})) }},
		{"NumberInputWidget", func() any { return ui.NumberInput(ggui.State(0.0)) }},
		{"SliderWidget", func() any { return ui.Slider(ggui.State(0.0), 0, 10) }},
		{"CheckboxWidget", func() any { return ui.Checkbox(ggui.State(false), "C") }},
		{"SwitchWidget", func() any { return ui.Switch(ggui.State(false), "S") }},
		{"RadioGroupWidget", func() any { return ui.RadioGroup(ggui.State(1)) }},
	}

	var nilSrc ggui.Source[bool]
	var typedNilState *ggui.StateValue[bool]
	var typedNilSrc ggui.Source[bool] = typedNilState
	sig := ggui.State(true)

	for _, tc := range controls {
		t.Run(tc.name, func(t *testing.T) {
			inst := tc.make()
			rv := reflect.ValueOf(inst)
			rt := rv.Type()

			invM, ok := rt.MethodByName("Invalid")
			if !ok {
				t.Fatalf("%s missing Invalid method", tc.name)
			}
			if invM.Type.NumIn() != 2 || invM.Type.In(1) != boolType || invM.Type.NumOut() != 1 || invM.Type.Out(0) != rt {
				t.Fatalf("%s.Invalid signature = %v, want func(bool) %s", tc.name, invM.Type, rt)
			}

			bindM, ok := rt.MethodByName("BindInvalid")
			if !ok {
				t.Fatalf("%s missing BindInvalid method", tc.name)
			}
			if bindM.Type.NumIn() != 2 || !sourceBoolType.AssignableTo(bindM.Type.In(1)) || bindM.Type.NumOut() != 1 || bindM.Type.Out(0) != rt {
				t.Fatalf("%s.BindInvalid signature = %v, want accepting ggui.Source[bool] returning %s", tc.name, bindM.Type, rt)
			}

			// Exercise Invalid(true) and BindInvalid(sig).
			rv.MethodByName("Invalid").Call([]reflect.Value{reflect.ValueOf(true)})
			rv.MethodByName("BindInvalid").Call([]reflect.Value{reflect.ValueOf(sig)})

			// Nil and typed-nil must panic immediately.
			assertPanicsAPI(t, tc.name+".BindInvalid(nil)", func() {
				rv.MethodByName("BindInvalid").Call([]reflect.Value{reflect.Zero(bindM.Type.In(1))})
			})
			assertPanicsAPI(t, tc.name+".BindInvalid(typed-nil)", func() {
				rv.MethodByName("BindInvalid").Call([]reflect.Value{reflect.ValueOf(typedNilSrc)})
			})
			_ = nilSrc
		})
	}
}

// TestPhase4ConstructorsPanicOnNilAndTypedNil verifies U-3: all control
// constructors panic immediately on nil or typed-nil bindings/sources.
func TestPhase4ConstructorsPanicOnNilAndTypedNil(t *testing.T) {
	t.Parallel()
	var (
		nilStr      *ggui.StateValue[string]
		nilInt      *ggui.StateValue[int]
		nilFloat    *ggui.StateValue[float64]
		nilBool     *ggui.StateValue[bool]
		nilTime     *ggui.StateValue[time.Time]
		nilRange    *ggui.StateValue[ui.DateRange]
		nilStrSlice *ggui.StateValue[[]string]
		nilIntSlice *ggui.StateValue[[]int]
		nilFltSlice *ggui.StateValue[[]float64]
		nilTextIn   *widget.TextInputWidget
	)

	cases := []struct {
		name string
		fn   func()
	}{
		{"TextField(nil)", func() { _ = ui.TextField(nil) }},
		{"TextField(typed-nil)", func() { _ = ui.TextField(nilStr) }},
		{"TextArea(nil)", func() { _ = ui.TextArea(nil) }},
		{"TextArea(typed-nil)", func() { _ = ui.TextArea(nilStr) }},
		{"Select(nil)", func() { _ = ui.Select[int](nil) }},
		{"Select(typed-nil)", func() { _ = ui.Select[int](nilInt) }},
		{"Combobox(nil)", func() { _ = ui.Combobox[int](nil) }},
		{"Combobox(typed-nil)", func() { _ = ui.Combobox[int](nilInt) }},
		{"ComboboxMultiple(nil)", func() { _ = ui.ComboboxMultiple[int](nil) }},
		{"ComboboxMultiple(typed-nil)", func() { _ = ui.ComboboxMultiple[int](nilIntSlice) }},
		{"DatePicker(nil)", func() { _ = ui.DatePicker(nil) }},
		{"DatePicker(typed-nil)", func() { _ = ui.DatePicker(nilTime) }},
		{"DateRangePicker(nil)", func() { _ = ui.DateRangePicker(nil) }},
		{"DateRangePicker(typed-nil)", func() { _ = ui.DateRangePicker(nilRange) }},
		{"NumberInput(nil)", func() { _ = ui.NumberInput(nil) }},
		{"NumberInput(typed-nil)", func() { _ = ui.NumberInput(nilFloat) }},
		{"Slider(nil)", func() { _ = ui.Slider(nil, 0, 10) }},
		{"Slider(typed-nil)", func() { _ = ui.Slider(nilFloat, 0, 10) }},
		{"RangeSlider(nil)", func() { _ = ui.RangeSlider(nil, 0, 10) }},
		{"RangeSlider(typed-nil)", func() { _ = ui.RangeSlider(nilFltSlice, 0, 10) }},
		{"Checkbox(nil)", func() { _ = ui.Checkbox(nil, "C") }},
		{"Checkbox(typed-nil)", func() { _ = ui.Checkbox(nilBool, "C") }},
		{"Switch(nil)", func() { _ = ui.Switch(nil, "S") }},
		{"Switch(typed-nil)", func() { _ = ui.Switch(nilBool, "S") }},
		{"Radio(nil)", func() { _ = ui.Radio[int](nil, 1, "R") }},
		{"Radio(typed-nil)", func() { _ = ui.Radio[int](nilInt, 1, "R") }},
		{"Radios(nil)", func() { _ = ui.Radios[int](nil) }},
		{"Radios(typed-nil)", func() { _ = ui.Radios[int](nilInt) }},
		{"RadioGroup(nil)", func() { _ = ui.RadioGroup[int](nil) }},
		{"RadioGroup(typed-nil)", func() { _ = ui.RadioGroup[int](nilInt) }},
		{"Toggle(nil)", func() { _ = ui.Toggle(nil, "T") }},
		{"Toggle(typed-nil)", func() { _ = ui.Toggle(nilBool, "T") }},
		{"ToggleWith(nil)", func() { _ = ui.ToggleWith(nil, widget.Text("T")) }},
		{"ToggleWith(typed-nil)", func() { _ = ui.ToggleWith(nilBool, widget.Text("T")) }},
		{"ToggleGroup(nil)", func() { _ = ui.ToggleGroup[int](nil) }},
		{"ToggleGroup(typed-nil)", func() { _ = ui.ToggleGroup[int](nilInt) }},
		{"ToggleGroupMultiple(nil)", func() { _ = ui.ToggleGroupMultiple[int](nil) }},
		{"ToggleGroupMultiple(typed-nil)", func() { _ = ui.ToggleGroupMultiple[int](nilIntSlice) }},
		{"Tabs(nil)", func() { _ = ui.Tabs(nil) }},
		{"Tabs(typed-nil)", func() { _ = ui.Tabs(nilInt) }},
		{"Accordion(nil)", func() { _ = ui.Accordion(nil) }},
		{"Accordion(typed-nil)", func() { _ = ui.Accordion(nilStrSlice) }},
		{"Sidebar(nil)", func() { _ = ui.Sidebar(nil) }},
		{"Sidebar(typed-nil)", func() { _ = ui.Sidebar(nilStr) }},
		{"Command(nil)", func() { _ = ui.Command(nil) }},
		{"Command(typed-nil)", func() { _ = ui.Command(nilStr) }},
		{"InputOTP(nil)", func() { _ = ui.InputOTP(nil, 6) }},
		{"InputOTP(typed-nil)", func() { _ = ui.InputOTP(nilStr, 6) }},
		{"Collapsible(nil)", func() { _ = ui.Collapsible(nil, "C", widget.Text("B")) }},
		{"Collapsible(typed-nil)", func() { _ = ui.Collapsible(nilBool, "C", widget.Text("B")) }},
		{"Dialog(nil)", func() { _ = ui.Dialog(nil, widget.Text("B")) }},
		{"Dialog(typed-nil)", func() { _ = ui.Dialog(nilBool, widget.Text("B")) }},
		{"AlertDialog(nil)", func() { _ = ui.AlertDialog(nil, "T", "D") }},
		{"AlertDialog(typed-nil)", func() { _ = ui.AlertDialog(nilBool, "T", "D") }},
		{"Sheet(nil)", func() { _ = ui.Sheet(nil, widget.Text("B")) }},
		{"Sheet(typed-nil)", func() { _ = ui.Sheet(nilBool, widget.Text("B")) }},
		{"Drawer(nil)", func() { _ = ui.Drawer(nil, widget.Text("B")) }},
		{"Drawer(typed-nil)", func() { _ = ui.Drawer(nilBool, widget.Text("B")) }},
		{"BareTextInput(nil)", func() { _ = ui.BareTextInput(nil) }},
		{"BareTextInput(typed-nil)", func() { _ = ui.BareTextInput(nilStr) }},
		{"GroupTextInput(nil)", func() { _ = ui.GroupTextInput(nilTextIn) }},
		{"InputGroup(nil)", func() { _ = ui.InputGroup(nil) }},
		{"Table(nil rows)", func() { _ = ui.Table[int, int](nil, func(i int) int { return i }) }},
		{"Table(typed-nil rows)", func() { _ = ui.Table[int, int](nilIntSlice, func(i int) int { return i }) }},
		{"Table.BindColumns(nil)", func() {
			tbl := ui.Table(ggui.State([]int{1}), func(i int) int { return i })
			tbl.BindColumns(nil)
		}},
		{"Pagination(nil page)", func() { _ = ui.Pagination(nil, ggui.State(3)) }},
		{"Pagination(nil pages)", func() { _ = ui.Pagination(ggui.State(1), nil) }},
		{"Carousel(nil)", func() { _ = ui.Carousel(nil) }},
		{"Resizable(nil)", func() { _ = ui.Resizable(nil, widget.Text("A"), widget.Text("B")) }},
	}

	for _, tc := range cases {
		assertPanicsAPI(t, tc.name, tc.fn)
	}
}

// TestPhase4TypeSeparationAndInputGroupSafety verifies U-2 and U-5:
// - *TextFieldWidget does not implement ui.GroupInput (rejected at compile time)
// - DrawerWidget != SheetWidget with disjoint mode-specific setters
// - DateRangePickerWidget != DatePickerWidget with disjoint mode-specific setters
func TestPhase4TypeSeparationAndInputGroupSafety(t *testing.T) {
	t.Parallel()
	groupInputIface := reflect.TypeFor[ui.GroupInput]()
	if reflect.TypeFor[*ui.TextFieldWidget]().Implements(groupInputIface) {
		t.Fatal("*ui.TextFieldWidget must NOT implement ui.GroupInput")
	}
	if !reflect.TypeFor[*ui.GroupTextInputWidget]().Implements(groupInputIface) {
		t.Fatal("*ui.GroupTextInputWidget must implement ui.GroupInput")
	}

	drawerT := reflect.TypeFor[*ui.DrawerWidget]()
	sheetT := reflect.TypeFor[*ui.SheetWidget]()
	if drawerT == sheetT {
		t.Fatal("DrawerWidget and SheetWidget must be distinct types")
	}
	for _, drawerOnly := range []string{"HandleBar", "Draggable", "SnapPoints", "SnapPoint", "BindSnapPoint", "OnSnapChange"} {
		if _, ok := sheetT.MethodByName(drawerOnly); ok {
			t.Errorf("SheetWidget must not have drawer-only method %s", drawerOnly)
		}
		if _, ok := drawerT.MethodByName(drawerOnly); !ok {
			t.Errorf("DrawerWidget missing expected method %s", drawerOnly)
		}
	}
	for _, sheetOnly := range []string{"Left", "Right", "Top", "Bottom"} {
		if _, ok := drawerT.MethodByName(sheetOnly); ok {
			t.Errorf("DrawerWidget must not have sheet-only method %s", sheetOnly)
		}
		if _, ok := sheetT.MethodByName(sheetOnly); !ok {
			t.Errorf("SheetWidget missing expected method %s", sheetOnly)
		}
	}

	pickerT := reflect.TypeFor[*ui.DatePickerWidget]()
	rangeT := reflect.TypeFor[*ui.DateRangePickerWidget]()
	if pickerT == rangeT {
		t.Fatal("DatePickerWidget and DateRangePickerWidget must be distinct types")
	}
	for _, rangeOnly := range []string{"FormatRange", "OnRangeChange"} {
		if _, ok := pickerT.MethodByName(rangeOnly); ok {
			t.Errorf("DatePickerWidget must not have range-only method %s", rangeOnly)
		}
		if _, ok := rangeT.MethodByName(rangeOnly); !ok {
			t.Errorf("DateRangePickerWidget missing expected method %s", rangeOnly)
		}
	}
	if _, ok := rangeT.MethodByName("OnChange"); ok {
		t.Errorf("DateRangePickerWidget must not have single-date OnChange method")
	}
	if _, ok := pickerT.MethodByName("OnChange"); !ok {
		t.Errorf("DatePickerWidget missing expected OnChange method")
	}
}

// TestPhase4MenuEntriesComboboxClearToFieldUnifiedErrorAndTable exercises the
// new Phase 4 Step 4 runtime behaviors.
func TestPhase4MenuEntriesComboboxClearToFieldUnifiedErrorAndTable(t *testing.T) {
	t.Parallel()

	t.Run("MenuFromEntries", func(t *testing.T) {
		ran := 0
		disabled := ggui.State(false)
		checked := ggui.State(true)
		base := ui.MenuEntryItem("Save", func() { ran++ })
		modified := base.Shortcut("cmd+s").BindDisabled(disabled).BindChecked(checked).Icon(icons.RoleSpec(icons.Check))
		// Immutability check: disabling a derived copy must not affect base.
		_ = base.Disabled(true)
		m := ui.MenuFromEntries("File",
			modified,
			ui.MenuEntrySeparator(),
			ui.SubmenuEntry("More", ui.MenuEntryItem("Delete", func() {}).Destructive()),
		)
		p := ggui.NewProbe(widget.Column(m), ggui.Sz(320, 260))
		defer p.Close()
		openMenu(p, "File")
		p.Tap("Save")
		if ran != 1 {
			t.Fatalf("ran = %d, want 1", ran)
		}
		disabled.Set(true)
		openMenu(p, "File")
		if n := node(t, p.Semantics(), ggui.RoleMenuItem, "Save"); !n.Disabled {
			t.Fatal("MenuEntry.BindDisabled did not propagate")
		}
	})

	t.Run("TabEntryIconAndFormLabel", func(t *testing.T) {
		sel := ggui.State(0)
		baseTab := ui.Tab("General", widget.Text("Body"))
		iconTab := baseTab.Icon(icons.RoleSpec(icons.Info)).Badge("2").Disabled(false)
		_ = baseTab.Disabled(true) // immutability: must not disable iconTab
		tabs := ui.Tabs(sel, iconTab, ui.Tab("Advanced", widget.Text("Adv")))
		box := ui.Checkbox(ggui.State(false), "")
		lbl := ui.FormLabel("Enable feature").For(box)
		p := ggui.NewProbe(widget.Column(tabs, lbl, box).Gap(8), ggui.Sz(320, 200))
		defer p.Close()
		p.Frame()
		node(t, p.Semantics(), ggui.RoleTab, "General")
		node(t, p.Semantics(), ggui.RoleCheckbox, "Enable feature")
	})

	t.Run("ComboboxClearTo", func(t *testing.T) {
		// 0 is a valid option ("Zero"), while -1 is the cleared sentinel.
		sel := ggui.State(0)
		cb := ui.Combobox(sel).
			Options([]int{0, 1, 2}).
			Format(func(n int) string { return "Item " + strconv.Itoa(n) }).
			ClearButton(true).
			ClearTo(-1)
		p := ggui.NewProbe(cb, ggui.Sz(300, 120))
		defer p.Close()
		p.Frame()
		p.Tap("Clear")
		if got := ggui.Untrack(sel.Get); got != -1 {
			t.Fatalf("cleared value = %d, want -1 sentinel (not zero value 0)", got)
		}
	})

	t.Run("FieldUnifiedErrorSlotLastCallWins", func(t *testing.T) {
		f := ui.Field("Name", ui.TextField(ggui.State(""))).
			Error("first").
			Errors([]string{"second", "third"})
		p := ggui.NewProbe(f, ggui.Sz(320, 200))
		defer p.Close()
		p.Frame()
		if _, ok := p.Semantics().Find(ggui.RoleText, "first"); ok {
			t.Fatal("Errors did not replace prior Error in unified slot")
		}
		if _, ok := p.Semantics().Find(ggui.RoleText, "second"); !ok {
			t.Fatal("Errors message missing")
		}
		f.Error("only")
		p.Frame()
		if _, ok := p.Semantics().Find(ggui.RoleText, "second"); ok {
			t.Fatal("Error did not replace prior Errors in unified slot")
		}
		if _, ok := p.Semantics().Find(ggui.RoleText, "only"); !ok {
			t.Fatal("Error message missing")
		}
	})

	t.Run("PopoverWithButtonNoNesting", func(t *testing.T) {
		taps := 0
		btn := ui.Button("Open Pop", func() { taps++ }).Secondary()
		pop := ui.PopoverWith(btn, widget.Text("Body"))
		if pop.Trigger() != btn {
			t.Fatal("PopoverWith wrapped *ButtonWidget in a nested button instead of using it directly")
		}
		p := ggui.NewProbe(pop, ggui.Sz(400, 300))
		defer p.Close()
		buttons := p.FindAll(ggui.RoleButton)
		if len(buttons) != 1 {
			t.Fatalf("found %d buttons, want 1 (no nested button)", len(buttons))
		}
		p.Tap("Open Pop")
		if !pop.IsOpen() || taps != 1 {
			t.Fatalf("open=%v taps=%d, want true and 1", pop.IsOpen(), taps)
		}
	})

	t.Run("ButtonLeadingTrailingIconSpec", func(t *testing.T) {
		b := ui.Button("Go", nil).
			IconSpec(icons.RoleSpec(icons.Check)).
			Trailing(widget.Text("→"))
		p := ggui.NewProbe(b, ggui.Sz(200, 60))
		defer p.Close()
		p.Frame()
		node(t, p.Semantics(), ggui.RoleButton, "Go")
	})

	t.Run("TableBindColumnsAndDividers", func(t *testing.T) {
		type item struct {
			ID   int
			Name string
			Role string
		}
		rows := ggui.State([]item{{1, "Ada", "Admin"}, {2, "Grace", "Lead"}})
		cols := ggui.State([]ui.ColumnEntry[item]{
			ui.Column("Name", func(r ggui.Readable[item]) ggui.Widget {
				return widget.TextOf(ggui.Map(r, func(x item) string { return x.Name }))
			}),
		})
		tbl := ui.Table(rows, func(x item) int { return x.ID }).BindColumns(cols).Dividers(true)
		p := ggui.NewProbe(tbl, ggui.Sz(400, 200))
		defer p.Close()
		p.Frame()
		if _, ok := p.Semantics().Find(ggui.RoleText, "Name"); !ok {
			t.Fatal("initial bound column missing")
		}
		if _, ok := p.Semantics().Find(ggui.RoleText, "Role"); ok {
			t.Fatal("unexpected second column before update")
		}
		cols.Set([]ui.ColumnEntry[item]{
			ui.TextCol("Name", func(x item) string { return x.Name }),
			ui.TextCol("Role", func(x item) string { return x.Role }),
		})
		p.Frame()
		if _, ok := p.Semantics().Find(ggui.RoleText, "Role"); !ok {
			t.Fatal("updated bound column missing")
		}
	})
}
