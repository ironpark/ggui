package ui_test

import (
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

func TestPaginationPageButtonsAreSquareAndEllipsesAreIcons(t *testing.T) {
	t.Parallel()
	p := ggui.NewProbe(widget.Column(ui.Pagination(ggui.State(6), ggui.State(12))), ggui.Sz(600, 120))
	defer p.Close()
	tree := p.Semantics()
	page, ok := tree.Find(ggui.RoleButton, "Page 6")
	if !ok {
		t.Fatal("no button for the current page")
	}
	if page.Rect.Size.W != page.Rect.Size.H || page.Rect.Size.H != 32 {
		t.Fatalf("a page button is %v, want the 32px square of an icon button", page.Rect.Size)
	}
	next, _ := tree.Find(ggui.RoleButton, "Page 7")
	if gap := next.Rect.Origin.X - (page.Rect.Origin.X + page.Rect.Size.W); gap != 2 {
		t.Fatalf("page buttons are %v apart, want 2", gap)
	}
	if got := count(p, ggui.RoleImage); got != 2 {
		t.Fatalf("%d images stand for the pages left out, want one at each end", got)
	}
	if _, ok := tree.Find(ggui.RoleImage, "More pages"); !ok {
		t.Fatal("the ellipsis is not named")
	}
}

func TestPaginationLabelsRenameThePreviousAndNextButtons(t *testing.T) {
	t.Parallel()
	page := ggui.State(2)
	p := ggui.NewProbe(widget.Column(ui.Pagination(page, ggui.State(3)).Labels("Zurück", "Weiter")), ggui.Sz(600, 120))
	defer p.Close()
	if _, ok := p.Find("Previous"); ok {
		t.Fatal("the default label survived Labels")
	}
	p.Tap("Weiter")
	if got := reactive.Peek(page); got != 3 {
		t.Fatalf("the renamed Next moved to page %d, want 3", got)
	}
	p.Tap("Zurück")
	if got := reactive.Peek(page); got != 2 {
		t.Fatalf("the renamed Previous moved to page %d, want 2", got)
	}
}

func TestPaginationNavigation(t *testing.T) {
	t.Parallel()
	page, pages := ggui.State(1), ggui.State(12)
	changes := 0
	nav := ui.Pagination(page, pages).OnChange(func(int) { changes++ })
	p := ggui.NewProbe(nav, ggui.Sz(500, 120))
	defer p.Close()
	p.Frame()
	if _, ok := p.Find("Previous"); ok {
		t.Fatal("first page has an enabled Previous button")
	}
	if reactive.Peek(page) != 1 || changes != 0 {
		t.Fatal("previous changed the first page")
	}
	p.Tap("Page 3")
	if node, ok := p.Semantics().Find(ggui.RoleButton, "Page 3"); !ok || !node.Selected {
		t.Fatal("current page is not marked selected")
	}
	if reactive.Peek(page) != 3 || changes != 1 {
		t.Fatal("numbered navigation failed")
	}
	p.Type(ggui.Mods{}, ggui.KeySpace)
	if changes != 1 {
		t.Fatal("selecting the current page fired OnChange")
	}
	p.Tap("Next")
	p.Type(ggui.Mods{}, ggui.KeySpace)
	if reactive.Peek(page) != 5 || changes != 3 {
		t.Fatalf("keyboard navigation: page=%d changes=%d", reactive.Peek(page), changes)
	}
	reactive.Set(page, 12)
	p.Frame()
	if _, ok := p.Find("Next"); ok {
		t.Fatal("last page has an enabled Next button")
	}
	if reactive.Peek(page) != 12 {
		t.Fatal("next moved past the last page")
	}
	nav.Disabled(true)
	p.Frame()
	if _, ok := p.Find("Previous"); ok {
		t.Fatal("disabled navigation registers input")
	}
	if reactive.Peek(page) != 12 {
		t.Fatal("disabled navigation changed page")
	}
	nav.Disabled(false)
	reactive.Set(pages, 2)
	p.Frame()
	if reactive.Peek(page) != 12 {
		t.Fatal("layout wrote to the page binding")
	}
	if _, ok := p.Find("Page 3"); ok {
		t.Fatal("stale page button after page count shrank")
	}
	p.Tap("Previous")
	if reactive.Peek(page) != 1 {
		t.Fatal("navigation did not use clamped displayed page")
	}
	for _, n := range []int{0, -1} {
		reactive.Set(pages, n)
		p.Frame()
		if _, ok := p.Find("Next"); ok {
			t.Fatal("empty navigation enables Next")
		}
		if _, ok := p.Find("Previous"); ok {
			t.Fatal("empty navigation enables Previous")
		}
		if reactive.Peek(page) != 1 {
			t.Fatal("empty pagination changed the binding")
		}
		if _, ok := p.Find("Page 1"); ok {
			t.Fatal("empty pagination contains a page button")
		}
	}
	reactive.Set(pages, 1000000)
	reactive.Set(page, 500000)
	p.Frame()
	for _, label := range []string{"Page 499998", "Page 500000", "Page 500002"} {
		find(t, p, ggui.RoleButton, label)
	}
	if _, ok := p.Find("Page 500003"); ok {
		t.Fatal("pagination window is not bounded")
	}
}
