package ui_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/chart"
	"github.com/ironpark/ggui/ui/chat"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

func TestControlCursorFollowsTheTheme(t *testing.T) {
	t.Parallel()
	for _, want := range []ggui.CursorShape{ggui.CursorShapeDefault, ggui.CursorShapePointer} {
		th := theme.Default().Set(ui.ControlCursorKey, want)
		page := widget.Column(
			ui.Button("Press", func(ggui.UI) {}),
			ui.Button("Off", func(ggui.UI) {}).Disabled(true),
			ui.Menu("File", ui.MenuItem("Open", nil)),
		).Gap(8)
		p := ggui.NewProbe(theme.ProvideStatic(th, widget.Padding(page, 20)), ggui.Sz(300, 300))
		over := func(role ggui.Role, name string) ggui.CursorShape {
			p.Move(find(t, p, role, name).Center())
			return p.Cursor()
		}
		if got := over(ggui.RoleButton, "Press"); got != want {
			t.Errorf("cursor = %v over a button, want %v", got, want)
		}
		off, ok := p.FindText("Off")
		if !ok {
			t.Fatal("no text of the disabled button")
		}
		p.Move(off.Rect.Center())
		if got := p.Cursor(); got != ggui.CursorShapeDefault {
			t.Errorf("cursor = %v over a disabled button, want default", got)
		}
		p.Tap("File")
		p.Advance(time.Second)
		if got := over(ggui.RoleMenuItem, "Open"); got != want {
			t.Errorf("cursor = %v over a menu row, want %v", got, want)
		}
		p.Close()
	}
}

// Every control that is pressed follows the token, not buttons alone.
func TestControlCursorReachesEveryPressedControl(t *testing.T) {
	t.Parallel()
	th := theme.Default().Set(ui.ControlCursorKey, ggui.CursorShapePointer)
	files := ui.ListBox(ggui.Const([]string{"main.go"}), func(f string) string { return f },
		func(f ggui.Readable[string]) ggui.Widget { return widget.TextOf(f) }).Name("Files")
	for name, c := range map[string]struct {
		w  ggui.Widget
		at string
	}{
		"accordion header": {ui.Accordion(ggui.State([]string{}), ui.AccordionItem("a", "Section", widget.Text("Body"))), "Section"},
		"menubar menu":     {ui.Menubar(ui.Menu("File", ui.MenuItem("Open", nil))), "File"},
		"list row":         {files, "main.go"},
		"select":           {ui.Select(ggui.State("Apple")).Options([]string{"Apple"}).Name("Fruit"), "Fruit"},
		"tab":              {ui.Tabs(ggui.State(0), ui.Tab("First", widget.Text("One")), ui.Tab("Second", widget.Text("Two"))), "Second"},
		"toggle":           {ui.Toggle(ggui.State(false), "Bold"), "Bold"},
		"toggle group":     {ui.ToggleGroup(ggui.State("a")).Options([]string{"a", "b"}), "b"},
	} {
		p := ggui.NewProbe(theme.ProvideStatic(th, widget.Padding(c.w, 20)), ggui.Sz(300, 300))
		n, ok := p.FindText(c.at)
		if !ok {
			t.Fatalf("%s: not found:\n%s", name, p.Semantics())
		}
		p.Move(n.Rect.Center())
		if got := p.Cursor(); got != ggui.CursorShapePointer {
			t.Errorf("cursor = %v over the %s, want the hand", got, name)
		}
		p.Close()
	}

	// The steppers of a number input, at its right.
	number := widget.Column(ui.NumberInput(ggui.State(3.0)).Name("Count")).Align(widget.AlignStart)
	p := ggui.NewProbe(theme.ProvideStatic(th, number), ggui.Sz(320, 200))
	defer p.Close()
	field, ok := p.Find("Count")
	if !ok {
		t.Fatal("no number input named Count")
	}
	seen := map[ggui.CursorShape]bool{}
	for x := field.Rect.Origin.X + 1; x < field.Rect.Origin.X+field.Rect.Size.W; x += 2 {
		p.Move(ggui.Pt(x, field.Rect.Center().Y))
		seen[p.Cursor()] = true
	}
	if !seen[ggui.CursorShapePointer] {
		t.Errorf("cursors across a number input = %v, want the hand over its steppers", seen)
	}
}

// The rows of a menu and of a select's list have the cursor of the theme
// where that draws its menus in another theme, and a link button always has
// the hand.
func TestControlCursorInAnInvertedMenu(t *testing.T) {
	t.Parallel()
	th := theme.Config{MenuColor: theme.MenuColorInverted}.Light().Set(ui.ControlCursorKey, ggui.CursorShapePointer)
	for name, c := range map[string]struct {
		w         ggui.Widget
		open, row string
		role      ggui.Role
	}{
		"menu":   {ui.Menu("File", ui.MenuItem("Open", nil)), "File", "Open", ggui.RoleMenuItem},
		"select": {ui.Select(ggui.State("Apple")).Options([]string{"Apple", "Pear"}).Name("Fruit"), "Fruit", "Pear", ggui.RoleOption},
	} {
		p := ggui.NewProbe(theme.ProvideStatic(th, widget.Padding(c.w, 20)), ggui.Sz(300, 300))
		p.Tap(c.open)
		p.Advance(time.Second)
		p.Move(find(t, p, c.role, c.row).Center())
		if got := p.Cursor(); got != ggui.CursorShapePointer {
			t.Errorf("cursor = %v over a row of the %s, want the hand", got, name)
		}
		p.Close()
	}
	p := ggui.NewProbe(widget.Padding(ui.Button("Link", func(ggui.UI) {}).Variant(ui.ButtonLink), 20), ggui.Sz(300, 100))
	defer p.Close()
	p.Move(find(t, p, ggui.RoleButton, "Link").Center())
	if got := p.Cursor(); got != ggui.CursorShapePointer {
		t.Errorf("cursor = %v over a link button, want the hand", got)
	}
}

// Inspect every declaration. A cursor may reach Hit, HitReach, HitCursor
// or widget.Pointer through an alias, a helper or a field set during layout.
func TestControlCursorExceptions(t *testing.T) {
	t.Parallel()
	type exception struct {
		shape  string
		count  int
		reason string
	}
	const hand, arrow = "CursorShapePointer", "CursorShapeDefault"
	allowed := map[string]exception{
		"breadcrumb.go breadcrumbLink.Paint":               {hand, 1, "link to an ancestor page"},
		"button.go ButtonWidget.Paint":                     {hand, 1, "ButtonLink variant"},
		"menu.go menuTrigger.Paint":                        {hand, 1, "ButtonLink trigger"},
		"navigationmenu.go NavigationMenuItemWidget.Paint": {hand, 1, "link without a panel"},
		"card.go BadgeWidget.takeHover":                    {hand, 1, "an actionable badge has RoleLink"},
		"item.go ItemWidget.Paint":                         {hand, 1, "an actionable item has RoleLink"},
		"chat/bubble.go BubbleWidget.Paint":                {hand, 1, "Bubble.Link only"},
		"chart/heatmap.go HeatmapWidget.Paint":             {arrow, 1, "passive or empty heatmap"},
		"chart/paint.go chartCore.Paint":                   {arrow, 1, "no chart data to select"},
		"codeblock.go CodeBlockWidget.Paint":               {arrow, 1, "empty viewport around selectable text"},
		"hovercard.go HoverCardWidget.Paint":               {arrow, 1, "panel masks the cursor below"},
		"toast.go toastOverlayWidget.paintCard":            {arrow, 1, "toast surface behind its actions"},
		"select_list.go selectScrollArrow.paint":           {arrow, 1, "hover scroll strip"},
		"menu_item.go menuItemWidget.paintHighlight":       {arrow, 1, "draggable menu slider row"},
		"slider.go SliderWidget.Paint":                     {arrow, 1, "draggable slider"},
		"rangeslider.go RangeSliderWidget.Paint":           {arrow, 2, "draggable track and thumbs"},
	}
	fset := token.NewFileSet()
	for file, f := range parseControlSources(t, fset, parser.SkipObjectResolution, false) {
		for _, decl := range f.Decls {
			var shapes []*ast.Ident
			for n := range ast.Preorder(decl) {
				if id, ok := n.(*ast.Ident); ok && (id.Name == hand || id.Name == arrow) {
					shapes = append(shapes, id)
				}
			}
			if len(shapes) == 0 {
				continue
			}
			key := filepath.ToSlash(file)
			if fn, ok := decl.(*ast.FuncDecl); ok {
				name := fn.Name.Name
				if recv := receiverType(fn); recv != "" {
					name = recv + "." + name
				}
				key += " " + name
			}
			ex := allowed[key]
			for _, shape := range shapes {
				if shape.Name != ex.shape || ex.count == 0 || ex.reason == "" {
					t.Errorf("%s: %s hardcodes %s, use the control cursor or document an exception", fset.Position(shape.Pos()), key, shape)
					continue
				}
				ex.count--
			}
			if ex.count != 0 {
				t.Errorf("%s has %d unused cursor exceptions (%s)", key, ex.count, ex.reason)
			}
			delete(allowed, key)
		}
	}
	for key, ex := range allowed {
		t.Errorf("stale cursor exception for %s (%s)", key, ex.reason)
	}
}

func TestControlCursorAcrossPackages(t *testing.T) {
	t.Parallel()
	for _, want := range []ggui.CursorShape{ggui.CursorShapeDefault, ggui.CursorShapePointer} {
		th, mode := theme.Default(), "default"
		if want == ggui.CursorShapePointer {
			mode = "pointer"
			th = th.Set(ui.ControlCursorKey, want)
		}
		rows := ggui.Const([]string{"First"})
		key := func(s string) string { return s }
		sidebar := func() *ui.SidebarWidget {
			return ui.Sidebar(ggui.State("a"), ui.SidebarSection("Group").Collapsible().Open(true), ui.SidebarItem("a", "Alpha"))
		}
		question := func() *chat.QuestionnaireWidget {
			return chat.Questionnaire(ggui.State(chat.QuestionAnswers{}), chat.Question{
				Name: "size", Title: "Size", Choices: []chat.QuestionOption{{Value: "s", Label: "Small"}},
			}).SubmitLabel("Send")
		}
		heat := func() *chart.HeatmapWidget {
			return chart.Heatmap([]chart.HeatmapRow{{Label: "Row", Values: []float64{1}}}, []string{"A"}).Name("Heat")
		}
		for _, c := range []struct {
			name   string
			w      ggui.Widget
			at     string
			cursor ggui.CursorShape
		}{
			{"card", ui.Card(widget.Text("Body")).Name("Project").OnTap(func() {}), "Project", want},
			{"disclosure", ui.Collapsible(ggui.State(false), "More", widget.Text("Body")), "More", want},
			{"custom disclosure", ui.CollapsibleWith(ggui.State(false), widget.Text("Details"), widget.Text("Body")).Name("Details"), "Details", want},
			{"tree", ui.Tree(rows, key, func(string) []string { return nil }, func(v ggui.Readable[string]) ggui.Widget { return widget.TextOf(v) }), "First", want},
			{"table", ui.Table(rows, key, ui.TextCol("Name", key)).OnSelect(func(string) {}), "First", want},
			{"sidebar section", sidebar(), "Group", want},
			{"sidebar item", sidebar(), "Alpha", want},
			{"day", ui.Calendar(ggui.State(time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC))), "2026-06-15", want},
			{"shortcut", ui.ShortcutInput(widget.Box(widget.Text("Record"))).Name("Record"), "Record", want},
			{"checkbox", ui.Checkbox(ggui.State(false), "Check"), "Check", want},
			{"attachment", chat.Attachment("file.txt", "Text").Trigger("Open", func() {}), "Open", want},
			{"bubble action", chat.Bubble(widget.Text("Edit")).Action("Edit", func() {}), "Edit", want},
			{"bubble link", chat.Bubble(widget.Text("Visit")).Link("Visit", func() {}), "Visit", ggui.CursorShapePointer},
			{"choice", question(), "Small", want},
			{"question button", question(), "Send", want},
			{"trace", chat.Trace(chat.TraceStep{ID: "1", Title: "Run", Details: widget.Text("Detail")}), "Run", want},
			{"chart", chart.Bar([]chart.Datum{{Label: "One", Values: map[string]float64{"a": 1}}}, chart.Config{{Key: "a"}}).Name("Bar"), "Bar", want},
			{"empty chart", chart.Bar(nil, nil).Name("Bar"), "Bar", ggui.CursorShapeDefault},
			{"empty heatmap", chart.Heatmap(nil, nil).Selectable(true).Name("Heat"), "Heat", ggui.CursorShapeDefault},
			{"heatmap", heat().Selectable(true), "Heat", want},
			{"passive heatmap", heat(), "Heat", ggui.CursorShapeDefault},
		} {
			t.Run(mode+"/"+c.name, func(t *testing.T) {
				p := ggui.NewProbe(theme.ProvideStatic(th, widget.Padding(c.w, 20)), ggui.Sz(480, 500))
				defer p.Close()
				n, ok := p.FindText(c.at)
				if !ok {
					t.Fatalf("missing %q in %s", c.at, p.Semantics())
				}
				p.Move(n.Rect.Center())
				if got := p.Cursor(); got != c.cursor {
					t.Errorf("cursor at %q = %v, want %v", c.at, got, c.cursor)
				}
			})
		}
		t.Run(mode+"/menu slider", func(t *testing.T) {
			menu := ui.Menu("Sound", ui.MenuItem("Mute", nil), ui.MenuSlider("Volume", ggui.State(50.), 0, 100))
			p := ggui.NewProbe(theme.ProvideStatic(th, widget.Column(menu)), ggui.Sz(400, 300))
			defer p.Close()
			openMenu(p, "Sound")
			p.Move(find(t, p, ggui.RoleMenuItem, "Mute").Center())
			if got := p.Cursor(); got != want {
				t.Errorf("cursor over menu action = %v, want %v", got, want)
			}
			p.Move(find(t, p, ggui.RoleSlider, "Volume").Center())
			if got := p.Cursor(); got != ggui.CursorShapeDefault {
				t.Errorf("cursor over menu slider = %v, want the arrow", got)
			}
		})
	}
}
