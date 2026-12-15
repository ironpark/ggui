package ui_test

import (
	"slices"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

func TestAccordionSelectionAndKeyboard(t *testing.T) {
	t.Parallel()
	open := ggui.State([]string{})
	calls := 0
	a := ui.Accordion(open,
		ui.AccordionItem("a", "Alpha", ui.Button("Inside Alpha", func(ggui.UI) { calls++ })),
		ui.AccordionItem("b", "Disabled", widget.Text("Hidden")).Disabled(true),
		ui.AccordionItem("c", "Charlie", widget.Text("Content")),
	)
	p := ggui.NewProbe(a, ggui.Sz(300, 300))
	defer p.Close()
	p.Tap("Alpha")
	if !slices.Equal(ggui.Untrack(open.Get), []string{"a"}) {
		t.Fatal(ggui.Untrack(open.Get))
	}
	p.Type(ggui.Mods{}, ggui.KeyArrowDown, ggui.KeyEnter)
	if !slices.Equal(ggui.Untrack(open.Get), []string{"c"}) {
		t.Fatalf("single mode/disabled skip: %v", ggui.Untrack(open.Get))
	}
	p.Type(ggui.Mods{}, ggui.KeyHome, ggui.KeySpace)
	if !slices.Equal(ggui.Untrack(open.Get), []string{"a"}) {
		t.Fatal("Home failed", ggui.Untrack(open.Get))
	}
	p.Advance(time.Second) // content takes focus once it has opened
	p.Type(ggui.Mods{}, ggui.KeyTab, ggui.KeyEnter)
	if calls != 1 {
		t.Fatal("open content is not keyboard reachable")
	}
	p.Tap("Alpha")
	if len(ggui.Untrack(open.Get)) != 0 {
		t.Fatal("second click did not collapse")
	}
	a.Multiple()
	p.Tap("Alpha")
	p.Tap("Charlie")
	if !slices.Equal(ggui.Untrack(open.Get), []string{"a", "c"}) {
		t.Fatal("multiple mode", ggui.Untrack(open.Get))
	}
	p.Tap("Alpha")
	if !slices.Equal(ggui.Untrack(open.Get), []string{"c"}) {
		t.Fatal("independent collapse", ggui.Untrack(open.Get))
	}
	open.Set([]string{"a"})
	p.Frame()
	find(t, p, ggui.RoleButton, "Inside Alpha")
}

func TestAccordionHeadersAreIndependentTabStops(t *testing.T) {
	t.Parallel()
	open := ggui.State([]string{})
	a := ui.Accordion(open, ui.AccordionItem("a", "Alpha", widget.Text("A")), ui.AccordionItem("b", "Disabled", widget.Text("B")).Disabled(true), ui.AccordionItem("c", "Charlie", widget.Text("C")))
	p := ggui.NewProbe(a, ggui.Sz(400, 300))
	defer p.Close()
	p.Key("tab")
	p.Key("tab")
	if n, ok := p.Semantics().Focused(); !ok || n.Name != "Charlie" {
		t.Fatalf("Tab must skip disabled header: %+v", n)
	}
	p.Key("enter")
	if len(open.Get()) != 1 || open.Get()[0] != "c" {
		t.Fatal("Enter did not expand the focused header")
	}
	p.Advance(time.Second)
	p.Key("shift+tab")
	if n, ok := p.Semantics().Focused(); !ok || n.Name != "Alpha" {
		t.Fatalf("Shift-Tab did not return to Alpha: %+v", n)
	}
}
