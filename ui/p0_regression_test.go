package ui_test

import (
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

func TestButtonAndBadgeNilVariantAndSizeSafe(t *testing.T) {
	t.Parallel()
	root := widget.Column(
		ui.Button("Action", nil).Variant(nil).Size(nil),
		ui.Badge("Tag").Variant(nil),
	)
	p := ggui.NewProbe(root, ggui.Sz(320, 160))
	defer p.Close()
	p.Frame()
}

func TestTableNilCellSafe(t *testing.T) {
	t.Parallel()
	rows := ggui.State([]string{"a", "b"})
	root := ui.Table(
		rows,
		func(s string) string { return s },
		ui.TableColumn[string]{Header: widget.Text("MissingCell"), Cell: nil},
	)
	p := ggui.NewProbe(root, ggui.Sz(320, 160))
	defer p.Close()
	p.Frame()
}

func TestToggleUsesCurrentThemeOnFirstLayout(t *testing.T) {
	t.Parallel()
	checked := ggui.State(false)
	wide := *theme.Default()
	wide.ControlGap = 40
	narrow := *theme.Default()
	narrow.ControlGap = 4

	wWide := ui.Checkbox(checked, "Agree")
	wNarrow := ui.Checkbox(checked, "Agree")
	var base ggui.Env
	szWide := ggui.MeasureWidget(wWide, ggui.Loose(ggui.Sz(400, 100)), wide.Apply(base))
	szNarrow := ggui.MeasureWidget(wNarrow, ggui.Loose(ggui.Sz(400, 100)), narrow.Apply(base))
	if szWide.W-szNarrow.W < 30 {
		t.Fatalf("first layout ignored theme ControlGap: wide=%v narrow=%v", szWide.W, szNarrow.W)
	}
}

func TestEditorTabPostMountMutationInvalidates(t *testing.T) {
	t.Parallel()
	tab := ui.EditorTab("main.go", nil).Name("InitialTab")
	p := ggui.NewProbe(tab, ggui.Sz(240, 60))
	defer p.Close()
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleButton, "InitialTab"); !ok {
		t.Fatal("expected initial tab name")
	}
	tab.Name("RenamedTab")
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleButton, "RenamedTab"); !ok {
		t.Fatal("post-mount EditorTab.Name mutation did not rebuild tree")
	}
}

func TestMarkdownExtensionBlockAndShrinkingTableUpdate(t *testing.T) {
	t.Parallel()
	src := ggui.State("| A | B |\n|---|---|\n| 1 | 2 |\n\n$$x$$\n")
	md := ui.Markdown("").BindContent(src).OnMath(func(tex string, display bool) ggui.Widget {
		return widget.Text("MATH:" + tex)
	})
	p := ggui.NewProbe(md, ggui.Sz(400, 300))
	defer p.Close()
	p.Frame()
	if _, ok := p.FindText("MATH:x"); !ok {
		t.Fatal("expected initial math block")
	}
	// Shrink table row and change math block inside cached mdMathBlock.
	p.Set(src, "| A | B |\n|---|---|\n| 1 |\n\n$$y+z$$\n")
	p.Frame()
	if _, ok := p.FindText("MATH:y+z"); !ok {
		t.Fatal("updated math block did not invalidate cache")
	}
	if _, ok := p.FindText("2"); ok {
		t.Fatal("stale trailing cell '2' remained after table row shrank")
	}
}
