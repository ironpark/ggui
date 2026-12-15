package ui_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

// semantics paints w at size and returns the tree the frame published.
func semantics(t *testing.T, w ggui.Widget, size ggui.Size) *ggui.SemTree {
	t.Helper()
	p := ggui.NewProbe(w, size)
	t.Cleanup(p.Close)
	return p.Semantics()
}

// wantTree fails unless the tree's shape is exactly want.
func wantTree(t *testing.T, tree *ggui.SemTree, want string) {
	t.Helper()
	if got := tree.String(); got != strings.TrimLeft(want, "\n") {
		t.Fatalf("tree =\n%s\nwant\n%s", got, strings.TrimLeft(want, "\n"))
	}
}

// node returns the one node with role and name, or fails.
func node(t *testing.T, tree *ggui.SemTree, role ggui.Role, name string) ggui.SemNode {
	t.Helper()
	n, ok := tree.Find(role, name)
	if !ok {
		t.Fatalf("no %s named %q in\n%s", role, name, tree)
	}
	return n
}

// TestSemanticsDisabledButtonIsPresent covers the case the hit regions
// cannot: Interactive.Hit registers nothing for an Inert control, so a
// disabled button used to vanish from everything that could see it.
func TestSemanticsDisabledButtonIsPresent(t *testing.T) {
	t.Parallel()
	tree := semantics(t, ui.Button("Save", nil).Disabled(true), ggui.Sz(200, 60))
	n := node(t, tree, ggui.RoleButton, "Save")
	if !n.Disabled {
		t.Error("the button is present but not marked disabled")
	}
	wantTree(t, tree, `
button "Save" disabled
`)
}

// TestSemanticsTextFieldIsOneNode covers the other verified bug: the box
// and the editor inside it both describe the same field, and one field is
// one element.
func TestSemanticsTextFieldIsOneNode(t *testing.T) {
	t.Parallel()
	value := ggui.State("Ada")
	tree := semantics(t, ui.TextField(value).Name("Name"), ggui.Sz(200, 60))
	n := 0
	for range tree.Nodes(ggui.RoleTextField) {
		n++
	}
	if n != 1 {
		t.Fatalf("%d text field nodes, want 1:\n%s", n, tree)
	}
	if n := node(t, tree, ggui.RoleTextField, "Name"); n.Value != "Ada" {
		t.Errorf("value = %q, want %q", n.Value, "Ada")
	}
}

func TestSemanticsFieldNamesItsInput(t *testing.T) {
	t.Parallel()
	tree := semantics(t, ui.Field("Email", ui.TextField(ggui.State(""))), ggui.Sz(200, 100))
	wantTree(t, tree, `
text "Email"
textfield "Email"
`)
}

func TestSemanticsTabsHoldTheirTabs(t *testing.T) {
	t.Parallel()
	sel := ggui.State(1)
	tabs := ui.Tabs(sel, ui.Tab("One", widget.Text("first")), ui.Tab("Two", widget.Text("second")))
	wantTree(t, semantics(t, tabs, ggui.Sz(300, 200)), `
tabs
  tab "One"
  tab "Two" selected
  text "second"
`)
}

func TestSemanticsDialogPanelIsTheNode(t *testing.T) {
	t.Parallel()
	// The scrim takes the clicks but is not an element; the panel is.
	tree := semantics(t, presentOverlay(ggui.State(true), ui.Dialog("Confirm", widget.Text("body"))), ggui.Sz(300, 300))
	wantTree(t, tree, `
dialog "Confirm"
  heading "Confirm"
  text "body"
  button "Close"
`)
}

func TestSemanticsSelectOwnsItsOptions(t *testing.T) {
	t.Parallel()
	value := ggui.State(2)
	sel := ui.Select(value).Options([]int{1, 2, 3}).Name("Count")
	p := ggui.NewProbe(widget.Column(sel), ggui.Sz(200, 200))
	defer p.Close()
	wantTree(t, p.Semantics(), `
select "Count" value="2" collapsed
`)
	sel.Popup().Show()
	// The list paints through an overlay, long after the tree did, and
	// still belongs to the combobox that opened it.
	wantTree(t, p.Semantics(), `
select "Count" value="2" expanded
  group
    option "1"
    option "2" selected
    option "3"
`)
}

func TestSemanticsMenuOwnsItsItems(t *testing.T) {
	t.Parallel()
	m := ui.Menu("File", ui.MenuItem("Open", nil), ui.MenuItem("Quit", nil).Disabled(true))
	p := ggui.NewProbe(m, ggui.Sz(200, 200))
	defer p.Close()
	p.Frame()
	m.Popup().Show()
	wantTree(t, p.Semantics(), `
menu "File" expanded
  menuitem "Open"
  menuitem "Quit" disabled
`)
}

func TestSemanticsComboboxOwnsItsOptions(t *testing.T) {
	t.Parallel()
	c := ui.Combobox(ggui.State(1)).Options([]int{1, 2})
	p := ggui.NewProbe(c, ggui.Sz(400, 400))
	defer p.Close()
	p.Frame()
	c.Popup().Show()
	tree := p.Semantics()
	input := node(t, tree, ggui.RoleCombobox, "Choose option")
	if !input.Expanded.Open() || input.Value != "1" {
		t.Fatalf("the input does not report its value and the open list:\n%s", tree)
	}
	if len(input.Children) == 0 {
		t.Fatalf("the list is not inside the input:\n%s", tree)
	}
	if n, ok := tree.Find(ggui.RoleOption, "1"); !ok || !n.Selected {
		t.Errorf("the chosen option is not selected:\n%s", tree)
	}
}

func TestSemanticsDisclosuresReportOpen(t *testing.T) {
	t.Parallel()
	open := ggui.State([]string{"a"})
	acc := ui.Accordion(open,
		ui.AccordionItem("a", "A", widget.Text("ac")),
		ui.AccordionItem("b", "B", widget.Text("bc")).Disabled(true),
	)
	wantTree(t, semantics(t, acc, ggui.Sz(200, 200)), `
accordion "Accordion"
  disclosure "A" expanded
  text "ac"
  disclosure "B" collapsed disabled
`)

	tree := semantics(t, ui.Collapsible(ggui.State(true), "More", widget.Text("body")), ggui.Sz(200, 200))
	n := node(t, tree, ggui.RoleDisclosure, "More")
	if !n.Expanded.Open() {
		t.Errorf("the collapsible does not report itself open:\n%s", tree)
	}
	if !n.Actions.Has(ggui.ActionCollapse) {
		t.Error("an open disclosure should offer to collapse")
	}
}

func TestSemanticsSliderReportsItsRange(t *testing.T) {
	t.Parallel()
	tree := semantics(t, ui.Slider(ggui.State(4.0), 0, 10).Name("Volume"), ggui.Sz(200, 40))
	n := node(t, tree, ggui.RoleSlider, "Volume")
	if n.Min != 0 || n.Max != 10 || n.Now != 4 {
		t.Errorf("range = %g..%g at %g, want 0..10 at 4", n.Min, n.Max, n.Now)
	}
	if !n.Actions.Has(ggui.ActionIncrement | ggui.ActionDecrement) {
		t.Error("a slider should offer increment and decrement")
	}
}

func TestSemanticsTogglesReportChecked(t *testing.T) {
	t.Parallel()
	on, off := ggui.State(true), ggui.State(false)
	chosen := ggui.State("b")
	w := widget.Column(
		ui.Checkbox(on, "Ready"),
		ui.Switch(off, "Dark"),
		ui.Radio(chosen, "a", "A"),
		ui.Radio(chosen, "b", "B"),
	)
	wantTree(t, semantics(t, w, ggui.Sz(200, 200)), `
checkbox "Ready" checked
switch "Dark" unchecked
radio "A" unchecked
radio "B" checked selected
`)
}

func TestSemanticsRadiosAreOneGroup(t *testing.T) {
	t.Parallel()
	tree := semantics(t, ui.Radios(ggui.State(1)).Options([]int{1, 2}), ggui.Sz(200, 100))
	wantTree(t, tree, `
group 0 of 1..2
  radio "1" checked selected
  radio "2" unchecked
`)
}

func TestSemanticsTableRowsHoldTheirCells(t *testing.T) {
	t.Parallel()
	rows := ggui.State([]string{"Ada", "Alan"})
	table := ui.Table(rows, func(s string) string { return s },
		ui.TextCol("Name", func(s string) string { return s })).BindSelected(ggui.State("Alan"))
	wantTree(t, semantics(t, table, ggui.Sz(300, 200)), `
table
  columnheader
    text "Name"
  row "Ada" 1 of 1..2
    cell
      text "Ada"
  row "Alan" selected 2 of 1..2
    cell
      text "Alan"
`)
}

func TestSemanticsCardGroupsAndProgressReports(t *testing.T) {
	t.Parallel()
	wantTree(t, semantics(t, ui.Card(widget.Text("inside")), ggui.Sz(200, 100)), `
group
  text "inside"
`)
	tree := semantics(t, ui.Progress(ggui.State(0.5)), ggui.Sz(200, 40))
	if n := node(t, tree, ggui.RoleProgress, ""); n.Max != 1 {
		t.Errorf("progress = %g of %g, want a 0..1 range", n.Now, n.Max)
	}
	ring := semantics(t, widget.Center(ui.ProgressRing(ggui.State(0.25)).Size(12)), ggui.Sz(200, 40))
	if n := node(t, ring, ggui.RoleProgress, ""); n.Max != 1 || n.Rect.Size != ggui.Sz(12, 12) {
		t.Errorf("ring = %g of %g in %v, want a 0..1 range in 12×12", n.Now, n.Max, n.Rect)
	}
}

func TestSemanticsToastIsALiveRegion(t *testing.T) {
	t.Parallel()
	p := ggui.NewProbe(widget.EmptyBox().Size(400, 300), ggui.Sz(400, 300))
	defer p.Close()
	p.Port().Post(func(u ggui.UI) {
		ui.Toast("Saved", "the file is on disk").Show(u)
	})
	p.Frame()
	tree := p.Semantics()
	n := node(t, tree, ggui.RoleStatus, "Saved")
	if len(n.Children) == 0 {
		t.Errorf("the notice holds nothing:\n%s", tree)
	}
}

func TestSemanticsScrolledRowsStayWithTheirBounds(t *testing.T) {
	t.Parallel()
	rows := make([]string, 200)
	for i := range rows {
		rows[i] = "row " + strconv.Itoa(i)
	}
	list := widget.VirtualList(ggui.State(rows), func(s string) string { return s }, func(_ ggui.Build, _ string, s ggui.Source[string]) ggui.Widget {
		return ui.Button(reactive.Get(s), nil)
	}).ItemExtent(20)
	tree := semantics(t, widget.Scroll(list), ggui.Sz(200, 60))
	n, ok := tree.Find(ggui.RoleList, "")
	if !ok || n.Max != 200 {
		t.Fatalf("list = %v, want 200 items:\n%s", n.Node, tree)
	}
	// Only the rows in view are built at all, and each says where it sits.
	last := tree.At(n.Children[len(n.Children)-1])
	if last.Now < 1 || last.Now > 200 {
		t.Errorf("last item = %g of %g", last.Now, last.Max)
	}
}
