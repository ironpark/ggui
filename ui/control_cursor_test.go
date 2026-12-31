package ui_test

import (
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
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
