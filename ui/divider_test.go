package ui_test

import (
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

// A vertical divider between a toolbar's buttons is as tall as the
// buttons make the row, and leaves the rest of the column to what is
// below it.
func TestVerticalDividerInAToolbarDoesNotInflateTheRow(t *testing.T) {
	t.Parallel()
	bar, rule, content := ggui.State(ggui.Size{}), ggui.State(ggui.Size{}), ggui.State(ggui.Size{})
	button := func(label string) ggui.Widget { return ui.Button(label, nil) }
	p := ggui.ProbeBuilder(func() ggui.Widget {
		return widget.Column(
			widget.Measured(widget.Row(
				button("Open"), widget.Measured(ui.Divider().Vertical(), rule), button("Save"),
				widget.Spacer(), button("Help"),
			).Align(widget.AlignCenter), bar),
			ui.Divider(),
			widget.Expanded(widget.Measured(widget.Scroll(widget.Text("content")), content)),
		).Stretch()
	}, ggui.Sz(400, 300))
	defer p.Close()
	p.Frame()
	open := find(t, p, ggui.RoleButton, "Open").Rect
	if got := p.Read(bar); got.H != open.Size.H {
		t.Errorf("toolbar row is %v, want as tall as its buttons (%v)", got, open.Size.H)
	}
	if got := p.Read(rule); got.H != open.Size.H || got.W <= 0 {
		t.Errorf("vertical divider is %v, want as tall as the buttons (%v)", got, open.Size.H)
	}
	if got := p.Read(content); got.H <= 300-open.Size.H-2 {
		t.Errorf("content below the toolbar is %v, want the rest of the column", got)
	}
}

// A horizontal divider in a column that hugs across is as wide as the
// column's other children make it.
func TestHorizontalDividerInAHuggingColumnDoesNotInflateIt(t *testing.T) {
	t.Parallel()
	col, rule := ggui.State(ggui.Size{}), ggui.State(ggui.Size{})
	p := ggui.ProbeBuilder(func() ggui.Widget {
		return widget.Row(
			widget.Measured(widget.Column(
				ui.Button("First", nil), widget.Measured(ui.Divider(), rule), ui.Button("Second item", nil),
			), col),
			widget.Expanded(widget.Measured(widget.Scroll(widget.Text("content")), ggui.State(ggui.Size{}))),
		).Stretch()
	}, ggui.Sz(400, 300))
	defer p.Close()
	p.Frame()
	second := find(t, p, ggui.RoleButton, "Second item").Rect
	if got := p.Read(col); got.W != second.Size.W {
		t.Errorf("column is %v, want as wide as its widest button (%v)", got, second.Size.W)
	}
	if got := p.Read(rule); got.W != second.Size.W || got.H <= 0 {
		t.Errorf("horizontal divider is %v, want as wide as the widest button (%v)", got, second.Size.W)
	}
}
