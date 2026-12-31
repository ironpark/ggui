package ui_test

import (
	"fmt"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
)

// tallMenu opens a context menu of forty rows in a window 300 high, and is
// what finds a row in view.
func tallMenu(t *testing.T, ran *string, more ...ui.MenuEntry) (*ggui.Probe, func(string) (ggui.SemNode, bool)) {
	t.Helper()
	var rows []ui.MenuEntry
	for i := range 40 {
		name := fmt.Sprintf("Row %d", i)
		rows = append(rows, ui.MenuItem(name, func(ggui.UI) { *ran = name }))
	}
	size := ggui.Sz(400, 300)
	p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, ui.ContextMenu(ui.Button("Target", nil), append(rows, more...)...)), size)
	t.Cleanup(p.Close)
	p.ClickButton(find(t, p, ggui.RoleButton, "Target").Center(), ggui.MouseButtonRight)
	return p, func(name string) (ggui.SemNode, bool) {
		n, ok := p.FindSemantics(ggui.RoleMenuItem, name)
		in := ok && n.Rect.Origin.Y >= 0 && n.Rect.Origin.Y+n.Rect.Size.H <= size.H
		return n, in
	}
}

func TestMenuTallerThanTheWindowScrolls(t *testing.T) {
	var ran string
	p, row := tallMenu(t, &ran)
	first, ok := row("Row 0")
	if !ok {
		t.Fatal("the menu does not open at its first row")
	}
	if _, ok := row("Row 39"); ok {
		t.Fatal("forty rows fit a window 300 high")
	}
	p.Scroll(first.Rect.Center(), ggui.Pt(0, -400))
	last, ok := row("Row 39")
	if !ok {
		t.Fatal("the wheel does not get to the last row")
	}
	p.Click(last.Rect.Center())
	if ran != "Row 39" {
		t.Fatalf("a press on the last row ran %q", ran)
	}
	// Opened again it starts at its beginning.
	p.ClickButton(find(t, p, ggui.RoleButton, "Target").Center(), ggui.MouseButtonRight)
	if _, ok := row("Row 0"); !ok {
		t.Fatal("the menu opens where it was scrolled to before")
	}
}

func TestMenuKeysScrollToTheirRow(t *testing.T) {
	var ran string
	p, row := tallMenu(t, &ran)
	p.Key("End")
	p.Frame()
	if _, ok := row("Row 39"); !ok {
		t.Fatal("End does not show the last row")
	}
	for range 30 {
		p.Key("Up")
	}
	p.Frame()
	if _, ok := row("Row 9"); !ok {
		t.Fatal("Up does not show the row it moved to")
	}
	p.Key("Enter")
	if ran != "Row 9" {
		t.Fatalf("Enter ran %q", ran)
	}
}

func TestSubmenuOfAScrolledRow(t *testing.T) {
	var ran string
	p, row := tallMenu(t, &ran, ui.Submenu("More", ui.MenuItem("Inner", func(ggui.UI) { ran = "Inner" })))
	p.Key("End")
	p.Key("Right")
	p.Frame()
	inner, ok := row("Inner")
	if !ok {
		t.Fatal("the submenu of the last row does not open")
	}
	more, _ := row("More")
	if d := inner.Rect.Center().Y - more.Rect.Center().Y; d < -60 || d > 60 {
		t.Fatalf("the submenu opens %v from its row", d)
	}
	p.Click(inner.Rect.Center())
	if ran != "Inner" {
		t.Fatalf("ran %q", ran)
	}
}
