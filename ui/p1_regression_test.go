package ui_test

import (
	"image/color"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

func TestBoundControlsUpdateAlongsidePaintChannelWidget(t *testing.T) {
	t.Parallel()
	checked := ggui.State(false)
	level := ggui.State(0.25)
	opacityFromChecked := ggui.Map(checked, func(on bool) float64 {
		if on {
			return 0.9
		}
		return 0.4
	})

	tree := widget.Column(
		// Pure Paint-channel widget sharing the same underlying signals.
		widget.Opacity(widget.Box(widget.EmptyBox().Size(20, 20)).Fill(color.NRGBA{R: 20, G: 120, B: 220, A: 255}), 1).BindOpacity(opacityFromChecked),
		widget.Opacity(widget.Box(widget.EmptyBox().Size(20, 20)).Fill(color.NRGBA{R: 220, G: 80, B: 20, A: 255}), 1).BindOpacity(level),
		ui.Checkbox(checked, "Agree"),
		ui.Switch(checked, "Enable"),
		ui.Toggle(checked, "Bold"),
		ui.Slider(level, 0, 1).Name("Volume"),
	).Gap(8)

	p := ggui.NewProbe(tree, ggui.Sz(320, 240))
	defer p.Close()
	p.Strict()
	p.Frame()

	p.Set(checked, true)
	p.Set(level, 0.75)
	p.Frame()

	cb, ok := p.Semantics().Find(ggui.RoleCheckbox, "Agree")
	if !ok || cb.Checked != ggui.Tri(true) {
		t.Fatalf("checkbox semantics = (%+v, %v), want Checked=Tri(true)", cb, ok)
	}
	sw, ok := p.Semantics().Find(ggui.RoleSwitch, "Enable")
	if !ok || sw.Checked != ggui.Tri(true) {
		t.Fatalf("switch semantics = (%+v, %v), want Checked=Tri(true)", sw, ok)
	}
	sl, ok := p.Semantics().Find(ggui.RoleSlider, "Volume")
	if !ok || sl.Now != 0.75 {
		t.Fatalf("slider semantics = (%+v, %v), want Now=0.75", sl, ok)
	}
}

func TestDataTableColumnToggleViaBindColumns(t *testing.T) {
	t.Parallel()
	type row struct {
		ID    int
		Name  string
		Email string
	}
	rows := ggui.State([]row{
		{ID: 1, Name: "Alice", Email: "alice@example.com"},
		{ID: 2, Name: "Bob", Email: "bob@example.com"},
	})
	m := ui.NewTableModel(rows, func(r row) int { return r.ID },
		ui.TextCol("Name", func(r row) string { return r.Name }).Identified("name"),
		ui.TextCol("Email", func(r row) string { return r.Email }).Identified("email"),
	)
	p := ggui.NewProbe(ui.DataTable(m), ggui.Sz(720, 400))
	defer p.Close()
	p.Strict()
	p.Frame()

	if _, ok := p.FindText("alice@example.com"); !ok {
		t.Fatal("expected email column visible initially")
	}
	m.SetColumnVisible("email", false)
	p.Frame()
	if _, ok := p.FindText("alice@example.com"); ok {
		t.Fatal("expected email column hidden after SetColumnVisible(false)")
	}
	if _, ok := p.FindText("Alice"); !ok {
		t.Fatal("expected name column still visible")
	}
	m.SetColumnVisible("email", true)
	p.Frame()
	if _, ok := p.FindText("alice@example.com"); !ok {
		t.Fatal("expected email column visible again after SetColumnVisible(true)")
	}
}
