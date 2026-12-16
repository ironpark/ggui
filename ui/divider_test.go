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

// A padded vertical divider in a toolbar is as tall as the buttons, as a
// bare one is: Padding forwards that the divider fills its height.
func TestPaddedVerticalDividerInAToolbar(t *testing.T) {
	t.Parallel()
	bar, rule := ggui.State(ggui.Size{}), ggui.State(ggui.Size{})
	p := ggui.ProbeBuilder(func() ggui.Widget {
		return widget.Column(
			widget.Measured(widget.Row(
				ui.Button("Open", nil), widget.Measured(widget.Padding(ui.Divider().Vertical(), 0, 6), rule), ui.Button("Save", nil),
			).Align(widget.AlignCenter), bar),
			widget.Expanded(widget.Scroll(widget.Text("content"))),
		).Stretch()
	}, ggui.Sz(400, 300))
	defer p.Close()
	p.Frame()
	open := find(t, p, ggui.RoleButton, "Open").Rect
	if got := p.Read(bar); got.H != open.Size.H {
		t.Errorf("toolbar row is %v, want as tall as its buttons (%v)", got, open.Size.H)
	}
	if got := p.Read(rule); got.H != open.Size.H || got.W <= 12 {
		t.Errorf("padded divider is %v, want as tall as the buttons (%v) and wider than its padding", got, open.Size.H)
	}
}

// A padded horizontal divider in a column that hugs across is as wide as
// the column's widest button.
func TestPaddedHorizontalDividerInAHuggingColumn(t *testing.T) {
	t.Parallel()
	col, rule := ggui.State(ggui.Size{}), ggui.State(ggui.Size{})
	p := ggui.ProbeBuilder(func() ggui.Widget {
		return widget.Row(
			widget.Measured(widget.Column(
				ui.Button("First", nil), widget.Measured(widget.Padding(ui.Divider(), 4, 0), rule), ui.Button("Second item", nil),
			), col),
			widget.Expanded(widget.Scroll(widget.Text("content"))),
		).Stretch()
	}, ggui.Sz(400, 300))
	defer p.Close()
	p.Frame()
	second := find(t, p, ggui.RoleButton, "Second item").Rect
	if got := p.Read(col); got.W != second.Size.W {
		t.Errorf("column is %v, want as wide as its widest button (%v)", got, second.Size.W)
	}
	if got := p.Read(rule); got.W != second.Size.W || got.H <= 8 {
		t.Errorf("padded divider is %v, want as wide as the widest button (%v) and taller than its padding", got, second.Size.W)
	}
}

// A box that sets its own height keeps it: a vertical divider in it does
// not stretch to the row.
func TestBoxedVerticalDividerKeepsItsHeight(t *testing.T) {
	t.Parallel()
	rule := ggui.State(ggui.Size{})
	p := ggui.ProbeBuilder(func() ggui.Widget {
		return widget.Column(
			widget.Row(
				ui.Button("Open", nil), widget.Measured(widget.Box(ui.Divider().Vertical()).Height(20), rule), ui.Button("Save", nil),
			).Align(widget.AlignCenter),
			widget.Expanded(widget.Scroll(widget.Text("content"))),
		).Stretch()
	}, ggui.Sz(400, 300))
	defer p.Close()
	p.Frame()
	if open := find(t, p, ggui.RoleButton, "Open").Rect; open.Size.H == 20 {
		t.Fatalf("buttons are 20 tall; the test needs them not to be")
	}
	if got := p.Read(rule); got.H != 20 {
		t.Errorf("boxed divider is %v, want its own 20 tall", got)
	}
}

// A divider in a box with a minimum height keeps that minimum: the box sets
// its own size there, so it is not stretched to its siblings, nor shrunk to
// nothing when alone. Without a maximum it takes what it is offered, as a
// bare divider does outside a flow.
func TestDividerBoxKeepsItsMinHeight(t *testing.T) {
	t.Parallel()
	for _, capped := range []bool{true, false} {
		for _, alone := range []bool{false, true} {
			rule := ggui.State(ggui.Size{})
			p := ggui.ProbeBuilder(func() ggui.Widget {
				box := widget.Box(ui.Divider().Vertical()).MinHeight(60)
				if capped {
					box = box.MaxHeight(60)
				}
				boxed := widget.Measured(box, rule)
				row := widget.Row(widget.Text("a"), boxed, widget.Text("b"))
				if alone {
					row = widget.Row(boxed)
				}
				return widget.Column(row, widget.Expanded(widget.Text("content"))).Stretch()
			}, ggui.Sz(400, 300))
			p.Frame()
			got := p.Read(rule).H
			if capped && got != 60 || !capped && got < 60 {
				t.Errorf("capped %v, alone %v: boxed divider is %v tall, want at least its minimum 60", capped, alone, got)
			}
			p.Close()
		}
	}
}

// An Expanded horizontal divider in a row takes the width the others leave
// and does not make the row taller.
func TestExpandedDividerInARow(t *testing.T) {
	t.Parallel()
	row, rule := ggui.State(ggui.Size{}), ggui.State(ggui.Size{})
	p := ggui.ProbeBuilder(func() ggui.Widget {
		return widget.Column(
			widget.Measured(widget.Row(
				ui.Button("Left", nil), widget.Expanded(widget.Measured(ui.Divider(), rule)), ui.Button("Right", nil),
			).Align(widget.AlignCenter), row),
		)
	}, ggui.Sz(400, 300))
	defer p.Close()
	p.Frame()
	left, right := find(t, p, ggui.RoleButton, "Left").Rect, find(t, p, ggui.RoleButton, "Right").Rect
	if got := p.Read(rule); got.W != right.Origin.X-left.Origin.X-left.Size.W || got.W <= 0 {
		t.Errorf("expanded divider is %v, want the width between the buttons", got)
	}
	if got := p.Read(row); got.H != left.Size.H {
		t.Errorf("row is %v, want as tall as its buttons (%v)", got, left.Size.H)
	}
}

// A divider in a Stack is as wide as it is offered: the stack does not
// stretch its children, so the divider takes the width it is given.
func TestDividerInAStackInARow(t *testing.T) {
	t.Parallel()
	stack, rule := ggui.State(ggui.Size{}), ggui.State(ggui.Size{})
	p := ggui.ProbeBuilder(func() ggui.Widget {
		return widget.Column(
			widget.Row(widget.Measured(widget.Stack(widget.Text("Title"), widget.Measured(ui.Divider(), rule)), stack)),
		)
	}, ggui.Sz(400, 300))
	defer p.Close()
	p.Frame()
	if got := p.Read(rule); got.W != 400 || got.W != p.Read(stack).W {
		t.Errorf("divider in a stack is %v in a stack %v, want 400 wide", got, p.Read(stack))
	}
}
