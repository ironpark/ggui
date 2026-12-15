package ui_test

import (
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/chart"
	"github.com/ironpark/ggui/ui/chat"
	"github.com/ironpark/ggui/widget"
)

type columnSelectionRow struct {
	ID   int
	Name string
	Role string
	H    float64
}

func TestTableBindColumnsNoLeak(t *testing.T) {
	t.Parallel()
	rows := ggui.State([]columnSelectionRow{
		{ID: 1, Name: "Ada", Role: "Engineer"},
		{ID: 2, Name: "Grace", Role: "Admiral"},
		{ID: 3, Name: "Linus", Role: "Maintainer"},
	})
	colsA := func() []ui.ColumnEntry[columnSelectionRow] {
		return []ui.ColumnEntry[columnSelectionRow]{
			ui.TextCol("Name", func(r columnSelectionRow) string { return r.Name }),
			ui.TextCol("Role", func(r columnSelectionRow) string { return r.Role }),
		}
	}
	colsB := func() []ui.ColumnEntry[columnSelectionRow] {
		return []ui.ColumnEntry[columnSelectionRow]{
			ui.TextCol("Role", func(r columnSelectionRow) string { return r.Role }),
			ui.TextCol("Name", func(r columnSelectionRow) string { return r.Name }),
		}
	}
	cols := ggui.State(colsA())
	tbl := ui.Table(rows, func(r columnSelectionRow) int { return r.ID }).BindColumns(cols)
	p := ggui.NewProbe(tbl, ggui.Sz(400, 300))
	p.Frame()
	baseline := p.LiveComputations()
	if baseline <= 0 {
		t.Fatalf("baseline LiveComputations() = %d, want > 0", baseline)
	}
	for i := range 20 {
		if i%2 == 0 {
			reactive.Set(cols, colsB())
		} else {
			reactive.Set(cols, colsA())
		}
		p.Frame()
		if got := p.LiveComputations(); got > baseline {
			t.Fatalf("after BindColumns swap %d: LiveComputations() = %d, want <= %d (leaked)", i+1, got, baseline)
		}
	}
	p.AssertCleanClose(t)
}

func TestTableBindColumnsUnmountCleanup(t *testing.T) {
	t.Parallel()
	show := ggui.State(true)
	rows := ggui.State([]columnSelectionRow{{ID: 1, Name: "Ada", Role: "Engineer"}})
	cols := ggui.State([]ui.ColumnEntry[columnSelectionRow]{
		ui.TextCol("Name", func(r columnSelectionRow) string { return r.Name }),
	})
	root := ggui.View(show, func(on bool) ggui.Widget {
		if !on {
			return widget.EmptyBox()
		}
		return ui.Table(rows, func(r columnSelectionRow) int { return r.ID }).BindColumns(cols)
	})
	p := ggui.NewProbe(root, ggui.Sz(400, 300))
	p.Frame()
	mounted := p.LiveComputations()
	reactive.Set(cols, []ui.ColumnEntry[columnSelectionRow]{
		ui.TextCol("Role", func(r columnSelectionRow) string { return r.Role }),
	})
	p.Frame()
	if got := p.LiveComputations(); got > mounted {
		t.Fatalf("after column swap inside View: LiveComputations() = %d, want <= %d", got, mounted)
	}
	reactive.Set(show, false)
	p.Frame()
	if got := p.LiveComputations(); got >= mounted {
		t.Fatalf("after unmounting Table branch: LiveComputations() = %d, want < %d", got, mounted)
	}
	p.AssertCleanClose(t)
}

func TestTableColumnSwapSameTitleAndFactoryUpdatesCells(t *testing.T) {
	t.Parallel()
	rows := ggui.State([]columnSelectionRow{
		{ID: 1, Name: "Ada", Role: "Engineer"},
		{ID: 2, Name: "Grace", Role: "Admiral"},
	})
	cols := ggui.State([]ui.ColumnEntry[columnSelectionRow]{
		ui.TextCol("Value", func(r columnSelectionRow) string { return r.Name }),
	})
	tbl := ui.Table(rows, func(r columnSelectionRow) int { return r.ID }).BindColumns(cols)
	p := ggui.NewProbe(tbl, ggui.Sz(320, 200))
	defer p.AssertCleanClose(t)

	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleText, "Ada"); !ok {
		t.Fatalf("initial cell text Ada missing:\n%s", p.Semantics())
	}

	// Swap to a new TextCol with the exact same title and same factory function PC.
	reactive.Set(cols, []ui.ColumnEntry[columnSelectionRow]{
		ui.TextCol("Value", func(r columnSelectionRow) string { return r.Role }),
	})
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleText, "Engineer"); !ok {
		t.Fatalf("updated cell text Engineer missing after same-title TextCol swap:\n%s", p.Semantics())
	}
	if _, ok := p.Semantics().Find(ggui.RoleText, "Ada"); ok {
		t.Fatalf("stale cell text Ada still rendered after same-title TextCol swap:\n%s", p.Semantics())
	}

	// Static Columns(...) swap with same title also updates.
	tbl.Columns([]ui.ColumnEntry[columnSelectionRow]{
		ui.TextCol("Value", func(r columnSelectionRow) string { return r.Name }),
	})
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleText, "Ada"); !ok {
		t.Fatalf("cell text Ada missing after static Columns swap:\n%s", p.Semantics())
	}
}

func TestTableMeasureNaturalRowHeightReactiveAndNoLeak(t *testing.T) {
	t.Parallel()
	rows := ggui.State([]columnSelectionRow{
		{ID: 1, Name: "Row1", H: 16},
		{ID: 2, Name: "Row2", H: 16},
	})
	tbl := ui.Table(rows, func(r columnSelectionRow) int { return r.ID },
		ui.Col("Item", func(r ggui.Readable[columnSelectionRow]) ggui.Widget {
			h := ggui.Map(r, func(x columnSelectionRow) float64 { return x.H })
			return widget.EmptyBox().BindHeight(h)
		}),
	).RowName(func(r columnSelectionRow) string { return r.Name }).MaxRows(5)

	p := ggui.NewProbe(tbl, ggui.Sz(300, 400))
	p.Frame()
	r1, ok := p.Semantics().Find(ggui.RoleRow, "Row1")
	if !ok {
		t.Fatalf("Row1 missing:\n%s", p.Semantics())
	}
	initialH := r1.Rect.Size.H
	baseline := p.LiveComputations()

	// Update row 0 to a taller natural height; ggui.Map inside measureNaturalRowHeight must react.
	reactive.Set(rows, []columnSelectionRow{
		{ID: 1, Name: "Row1", H: 64},
		{ID: 2, Name: "Row2", H: 64},
	})
	p.Frame()
	r1Tall, ok := p.Semantics().Find(ggui.RoleRow, "Row1")
	if !ok {
		t.Fatalf("Row1 missing after resize:\n%s", p.Semantics())
	}
	if r1Tall.Rect.Size.H <= initialH || r1Tall.Rect.Size.H < 64 {
		t.Fatalf("scrolling row height = %v after row 0 grew to 64, initial was %v (measureNaturalRowHeight froze)", r1Tall.Rect.Size.H, initialH)
	}

	// Repeated updates must not accumulate sample-row computations.
	for i := range 10 {
		reactive.Set(rows, []columnSelectionRow{
			{ID: 1, Name: "Row1", H: 20 + float64(i)*4},
			{ID: 2, Name: "Row2", H: 20 + float64(i)*4},
		})
		p.Frame()
	}
	if got := p.LiveComputations(); got > baseline {
		t.Fatalf("LiveComputations() = %d after 10 natural height re-measures, want <= %d", got, baseline)
	}
	p.AssertCleanClose(t)
}

func TestTableDuplicateKeyRowSelectionMatchesClickedRow(t *testing.T) {
	t.Parallel()
	rows := ggui.State([]columnSelectionRow{
		{ID: 1, Name: "Alpha"},
		{ID: 1, Name: "Alpha-dup"},
		{ID: 2, Name: "Beta"},
	})
	sel := ggui.State(map[int]bool{})
	tbl := ui.Table(rows, func(r columnSelectionRow) int { return r.ID },
		ui.TextCol("Name", func(r columnSelectionRow) string { return r.Name }),
	).RowName(func(r columnSelectionRow) string { return r.Name }).BindSelection(sel)

	p := ggui.NewProbe(tbl, ggui.Sz(320, 200)).ExpectDiagnostics("duplicate-key")
	defer p.AssertCleanClose(t)
	p.Frame()

	// Deduplicated row count should be 2: Alpha (key 1) and Beta (key 2).
	if got := len(p.FindAll(ggui.RoleRow)); got != 2 {
		t.Fatalf("rendered rows = %d, want 2", got)
	}
	betaNode, ok := p.Semantics().Find(ggui.RoleRow, "Beta")
	if !ok {
		t.Fatalf("Beta row missing:\n%s", p.Semantics())
	}
	if betaNode.Max != 2 {
		t.Fatalf("Beta row Max = %v, want 2 (deduplicated count)", betaNode.Max)
	}

	// Clicking Beta must select key 2 (Beta), NOT key 1 (Alpha).
	p.Tap("Beta")
	p.Frame()
	if got := reactive.Peek(sel); !got[2] || got[1] || len(got) != 1 {
		t.Fatalf("selection after tapping Beta = %v, want {2:true}", got)
	}

	// Pressing Space on focused Beta must toggle key 2 off, NOT toggle key 1.
	p.Type(ggui.Mods{}, ggui.KeySpace)
	p.Frame()
	if got := reactive.Peek(sel); len(got) != 0 {
		t.Fatalf("selection after Space on Beta = %v, want empty", got)
	}

	// Tapping Alpha then pressing ArrowDown must move selection to Beta (key 2), not stall on duplicate key 1.
	p.Tap("Alpha")
	p.Frame()
	if got := reactive.Peek(sel); !got[1] || len(got) != 1 {
		t.Fatalf("selection after tapping Alpha = %v, want {1:true}", got)
	}
	p.Type(ggui.Mods{}, ggui.KeyArrowDown)
	p.Frame()
	if got := reactive.Peek(sel); !got[2] || got[1] || len(got) != 1 {
		t.Fatalf("selection after ArrowDown from Alpha = %v, want {2:true}", got)
	}
}

func TestTableSelectionBindingsDetachConflictingSelection(t *testing.T) {
	t.Parallel()
	rows := ggui.State([]columnSelectionRow{
		{ID: 1, Name: "Ada"},
		{ID: 2, Name: "Grace"},
		{ID: 3, Name: "Linus"},
	})
	selectedNames := func(p *ggui.Probe) []string {
		var out []string
		for _, n := range p.Semantics().Nodes(ggui.RoleRow) {
			if n.Selected {
				out = append(out, n.Name)
			}
		}
		return out
	}

	// 1. BindSelection -> Selected must detach BindSelection and clear its highlight/write path.
	multi := ggui.State(map[int]bool{1: true})
	tbl := ui.Table(rows, func(r columnSelectionRow) int { return r.ID },
		ui.TextCol("Name", func(r columnSelectionRow) string { return r.Name }),
	).RowName(func(r columnSelectionRow) string { return r.Name }).BindSelection(multi).Selected(2)
	p := ggui.NewProbe(tbl, ggui.Sz(300, 200))
	p.Frame()
	if got := selectedNames(p); !slices.Equal(got, []string{"Grace"}) {
		t.Fatalf("after BindSelection->Selected(2): selected = %q, want [Grace]", got)
	}
	p.Tap("Linus")
	p.Frame()
	if got := selectedNames(p); !slices.Equal(got, []string{"Linus"}) {
		t.Fatalf("after tapping Linus: selected = %q, want [Linus]", got)
	}
	if m := reactive.Peek(multi); !m[1] || len(m) != 1 {
		t.Fatalf("detached BindSelection was mutated to %v, want untouched {1:true}", m)
	}
	p.AssertCleanClose(t)

	// 2. BindSelected -> BindSelection must detach BindSelected and clear its highlight/write path.
	single := ggui.State(1)
	multi2 := ggui.State(map[int]bool{2: true})
	tbl2 := ui.Table(rows, func(r columnSelectionRow) int { return r.ID },
		ui.TextCol("Name", func(r columnSelectionRow) string { return r.Name }),
	).RowName(func(r columnSelectionRow) string { return r.Name }).BindSelected(single).BindSelection(multi2)
	p2 := ggui.NewProbe(tbl2, ggui.Sz(300, 200))
	p2.Frame()
	if got := selectedNames(p2); !slices.Equal(got, []string{"Grace"}) {
		t.Fatalf("after BindSelected->BindSelection: selected = %q, want [Grace]", got)
	}
	p2.Tap("Linus")
	p2.Frame()
	if got := reactive.Peek(single); got != 1 {
		t.Fatalf("detached BindSelected was mutated to %d, want untouched 1", got)
	}
	if m := reactive.Peek(multi2); !m[3] || len(m) != 1 {
		t.Fatalf("active BindSelection = %v, want {3:true}", m)
	}
	p2.AssertCleanClose(t)

	// 3. BindSelection -> BindSelectedRows must detach BindSelection's write path.
	multi3 := ggui.State(map[int]bool{1: true})
	readOnly := ggui.State(map[int]bool{2: true})
	tbl3 := ui.Table(rows, func(r columnSelectionRow) int { return r.ID },
		ui.TextCol("Name", func(r columnSelectionRow) string { return r.Name }),
	).RowName(func(r columnSelectionRow) string { return r.Name }).BindSelection(multi3).BindSelectedRows(readOnly)
	p3 := ggui.NewProbe(tbl3, ggui.Sz(300, 200))
	p3.Frame()
	p3.Tap("Linus")
	p3.Frame()
	if m := reactive.Peek(multi3); !m[1] || len(m) != 1 {
		t.Fatalf("detached BindSelection was mutated after BindSelectedRows to %v, want {1:true}", m)
	}
	p3.AssertCleanClose(t)
}

func TestButtonInvalidOnMountedMarksDirty(t *testing.T) {
	t.Parallel()
	b := ui.Button("Submit", nil).Outline()
	p := ggui.NewProbe(b, ggui.Sz(160, 60))
	defer p.AssertCleanClose(t)
	p.Frame()
	p.Advance(time.Second)

	// Setting Invalid on a mounted button must invalidate layout/paint via property.Set.
	before := p.LayoutCount()
	b.Invalid(true)
	p.Frame()
	if p.LayoutCount() <= before {
		t.Fatalf("Button.Invalid(true) did not trigger relayout: before=%d after=%d", before, p.LayoutCount())
	}

	// Clearing Invalid on a mounted button must also invalidate.
	before = p.LayoutCount()
	b.Invalid(false)
	p.Frame()
	if p.LayoutCount() <= before {
		t.Fatalf("Button.Invalid(false) did not trigger relayout: before=%d after=%d", before, p.LayoutCount())
	}

	// BindInvalid must invalidate on bind and when the bound signal changes.
	inv := ggui.State(false)
	before = p.LayoutCount()
	b.BindInvalid(inv)
	p.Frame()
	if p.LayoutCount() <= before {
		t.Fatalf("Button.BindInvalid did not trigger relayout: before=%d after=%d", before, p.LayoutCount())
	}
	before = p.LayoutCount()
	reactive.Set(inv, true)
	p.Frame()
	if p.LayoutCount() <= before {
		t.Fatalf("Bound invalid state change did not trigger relayout: before=%d after=%d", before, p.LayoutCount())
	}

	// BindInvalid must reject nil immediately.
	defer func() {
		if recover() == nil {
			t.Fatal("Button.BindInvalid(nil) did not panic")
		}
	}()
	b.BindInvalid(nil)
}

func TestInputGroupRejectsTypedNilAddons(t *testing.T) {
	t.Parallel()
	var nilText *widget.TextWidget
	cases := []struct {
		name string
		call func(g *ui.InputGroupWidget)
	}{
		{"Leading", func(g *ui.InputGroupWidget) { g.Leading(nilText) }},
		{"Trailing", func(g *ui.InputGroupWidget) { g.Trailing(nilText) }},
		{"Top", func(g *ui.InputGroupWidget) { g.Top(nilText) }},
		{"Bottom", func(g *ui.InputGroupWidget) { g.Bottom(nilText) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := ui.InputGroup(ui.BareTextInput(ggui.State("")))
			defer func() {
				if recover() == nil {
					t.Fatalf("InputGroup.%s(typed nil) did not panic", tc.name)
				}
			}()
			tc.call(g)
		})
	}

	// Untyped nil clears addons cleanly without panicking.
	g := ui.InputGroup(ui.BareTextInput(ggui.State(""))).
		Leading(widget.Text("$")).Trailing(widget.Text("USD")).
		Top(widget.Text("Top")).Bottom(widget.Text("Bot"))
	g.Leading(nil).Trailing(nil).Top(nil).Bottom(nil)
	p := ggui.NewProbe(g, ggui.Sz(240, 80))
	p.Frame()
	p.AssertCleanClose(t)
}

func TestFieldErrorUnifiedSlot(t *testing.T) {
	t.Parallel()
	errs := ggui.State([]string{"Too short", "Missing digit"})
	single := ggui.State("Single error")

	f := ui.Field("Password", ui.TextField(ggui.State(""))).BindErrors(errs)
	p := ggui.NewProbe(f, ggui.Sz(320, 200))
	defer p.AssertCleanClose(t)
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleText, "Too short"); !ok {
		t.Fatalf("initial BindErrors text missing:\n%s", p.Semantics())
	}

	// Error replaces BindErrors completely.
	f.Error("Only this")
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleText, "Only this"); !ok {
		t.Fatalf("Error text missing after replacing BindErrors:\n%s", p.Semantics())
	}
	if _, ok := p.Semantics().Find(ggui.RoleText, "Too short"); ok {
		t.Fatalf("stale BindErrors text remained after Error:\n%s", p.Semantics())
	}

	// BindError replaces Error and ignores previous BindErrors updates.
	f.BindError(single)
	reactive.Set(errs, []string{"Should not appear"})
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleText, "Single error"); !ok {
		t.Fatalf("BindError text missing:\n%s", p.Semantics())
	}
	if _, ok := p.Semantics().Find(ggui.RoleText, "Should not appear"); ok {
		t.Fatalf("old BindErrors still rendered after BindError:\n%s", p.Semantics())
	}

	// Empty Error clears the unified slot.
	f.Error("")
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleText, "Single error"); ok {
		t.Fatalf("Error(\"\") did not clear BindError:\n%s", p.Semantics())
	}
}

func TestUnembeddedInteractiveAndSwitchPublicSurface(t *testing.T) {
	t.Parallel()
	forbiddenMethods := []string{"SetKey", "SetInert", "AutoKey", "Sync", "Hit", "HitReach", "BindInert", "IsInert", "Anchor", "Pointer", "Keyboard", "FocusRing"}
	types := []reflect.Type{
		reflect.TypeFor[*ui.InputGroupWidget](),
		reflect.TypeFor[*ui.ThemeSwitchWidget](),
		reflect.TypeFor[*widget.TextInputWidget](),
		reflect.TypeFor[*widget.ReorderHandleWidget](),
		reflect.TypeFor[*chat.BubbleWidget](),
		reflect.TypeFor[*chat.AttachmentGroupWidget](),
		reflect.TypeFor[*chat.MessageScrollerWidget](),
		reflect.TypeFor[*chat.QuestionnaireWidget](),
		reflect.TypeFor[*chart.CartesianChartWidget](),
		reflect.TypeFor[*chart.RadialChartWidget](),
	}
	interType := reflect.TypeFor[ggui.Interactive]()
	switchPtrType := reflect.TypeFor[*ui.SwitchWidget]()

	for _, typ := range types {
		st := typ.Elem()
		for i := range st.NumField() {
			f := st.Field(i)
			if f.Anonymous && (f.Type == interType || f.Type == switchPtrType) {
				t.Errorf("%s must not anonymously embed %s", st.Name(), f.Type)
			}
		}
		for _, m := range forbiddenMethods {
			if _, ok := typ.MethodByName(m); ok {
				t.Errorf("%s must not expose Interactive method %s", typ, m)
			}
		}
	}
}
