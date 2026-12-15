package ui_test

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/chart"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

func TestTextInputAndTextFieldOnBlurOnlyFiresWhenFocusLeaves(t *testing.T) {
	t.Parallel()
	rawVal := ggui.State("")
	fieldVal := ggui.State("")
	var rawSubmits, rawCommits, rawBlurs []string
	var fieldSubmits, fieldCommits, fieldBlurs []string

	raw := widget.TextInput(rawVal).Name("Raw").
		OnSubmit(func(s string) { rawSubmits = append(rawSubmits, s) }).
		OnCommit(func(s string) { rawCommits = append(rawCommits, s) }).
		OnBlur(func(s string) { rawBlurs = append(rawBlurs, s) })

	field := ui.TextField(fieldVal).Name("Field").
		OnSubmit(func(s string) { fieldSubmits = append(fieldSubmits, s) }).
		OnCommit(func(s string) { fieldCommits = append(fieldCommits, s) }).
		OnBlur(func(s string) { fieldBlurs = append(fieldBlurs, s) })

	comboVal := ggui.State("Alpha")
	combo := ui.Combobox(comboVal).Options([]string{"Alpha", "Beta"}).Name("Combo")

	p := ggui.NewProbe(widget.Column(ui.Button("Done", nil), raw, field, combo), ggui.Sz(360, 320))
	defer p.Close()

	// Edit and press Enter in raw TextInput: OnSubmit + OnCommit fire, OnBlur does NOT.
	p.Tap("Raw")
	p.Text("one")
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	if !slices.Equal(rawSubmits, []string{"one"}) || !slices.Equal(rawCommits, []string{"one"}) {
		t.Fatalf("after Enter on raw: submits=%q commits=%q, want [one]", rawSubmits, rawCommits)
	}
	if len(rawBlurs) != 0 {
		t.Fatalf("OnBlur fired on Enter submit for TextInput: %q", rawBlurs)
	}

	// Moving focus to Field fires raw's OnBlur + OnCommit with updated text.
	p.Text("!")
	p.Tap("Field")
	if !slices.Equal(rawBlurs, []string{"one!"}) || !slices.Equal(rawCommits, []string{"one", "one!"}) {
		t.Fatalf("after blur on raw: blurs=%q commits=%q", rawBlurs, rawCommits)
	}

	// Edit and press Enter in TextField: OnSubmit + OnCommit fire, OnBlur does NOT.
	p.Text("two")
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	if !slices.Equal(fieldSubmits, []string{"two"}) || !slices.Equal(fieldCommits, []string{"two"}) {
		t.Fatalf("after Enter on field: submits=%q commits=%q, want [two]", fieldSubmits, fieldCommits)
	}
	if len(fieldBlurs) != 0 {
		t.Fatalf("OnBlur fired on Enter submit for TextField: %q", fieldBlurs)
	}

	// Blurring TextField into Combobox fires field's OnBlur.
	p.Text("?")
	p.Tap("Combo")
	if !slices.Equal(fieldBlurs, []string{"two?"}) || !slices.Equal(fieldCommits, []string{"two", "two?"}) {
		t.Fatalf("after blur on field: blurs=%q commits=%q", fieldBlurs, fieldCommits)
	}

	// Combobox uses OnBlur to close its popup and restore the selected option's label.
	p.Type(ggui.Mods{}, ggui.KeyBackspace)
	p.Text("zzz")
	if !combo.Popup().IsOpen() {
		t.Fatal("typing in Combobox did not open popup")
	}
	p.Tap("Done")
	if combo.Popup().IsOpen() {
		t.Fatal("blurring Combobox left popup open")
	}
	if n := node(t, p.Semantics(), ggui.RoleCombobox, "Combo"); n.Value != "Alpha" {
		t.Fatalf("Combobox value after blur = %q, want restored %q", n.Value, "Alpha")
	}
}

func TestTextFieldGhostOmitsChromeAndPreservesEditing(t *testing.T) {
	t.Parallel()
	normalVal := ggui.State("hello")
	ghostVal := ggui.State("hello")
	normal := ui.TextField(normalVal).Name("Normal")
	ghost := ui.TextField(ghostVal).Name("Ghost").Ghost()

	// Wrap each field in a probe surface that reports a caret underneath its box
	// before painting the field: under Dark theme, a normal TextField's Input fill
	// occludes the underlying caret, whereas Ghost draws no fill/border/halo.
	probeCover := func(w ggui.Widget, occluded *bool) ggui.Widget {
		return ggui.FromFuncs(
			func(c ggui.Constraints, env ggui.Env) ggui.Size { return ggui.MeasureWidget(w, c, env) },
			func(dst *ggui.Canvas, r ggui.Rect) {
				dst.ReportCaret(ggui.Rct(r.Origin.Add(ggui.Pt(4, 4)), ggui.Sz(2, 10)))
				dst.Paint(w, r)
				_, vis := dst.CaretRect()
				*occluded = !vis
			},
		)
	}

	var normalCovered, ghostCovered bool
	root := theme.ProvideStatic(theme.Dark(), widget.Column(
		probeCover(normal, &normalCovered),
		probeCover(ghost, &ghostCovered),
	).Gap(12))
	p := ggui.NewProbe(root, ggui.Sz(300, 160))
	defer p.Close()
	p.Frame()

	if !normalCovered {
		t.Fatal("normal dark TextField did not paint an opaque/translucent Input fill")
	}
	if ghostCovered {
		t.Fatal("Ghost TextField painted a background fill over its container")
	}

	// Focusing Ghost keeps editing intact without scheduling focus-halo motion frames.
	p.Tap("Ghost")
	repaintsBefore := p.WholeRepaints()
	p.Advance(50 * time.Millisecond)
	if got := p.WholeRepaints() - repaintsBefore; got != 0 {
		t.Fatalf("focused Ghost TextField scheduled %d focus-chrome animation repaints, want 0", got)
	}
	p.Text("!")
	if got := reactive.Peek(ghostVal); got != "hello!" {
		t.Fatalf("Ghost TextField value = %q, want %q", got, "hello!")
	}
	if caret, ok := ghost.CaretRect(); !ok || caret.Empty() {
		t.Fatalf("Ghost TextField CaretRect = (%v, %v), want visible caret", caret, ok)
	}
}

func TestMenuTriggerCustomizationPreservesMenuBehavior(t *testing.T) {
	t.Parallel()
	ran := 0
	busy := ggui.State(false)
	plain := ui.Menu("Actions", ui.MenuItem("Run", nil)).Name("PlainMenu")
	custom := ui.Menu("Actions", ui.MenuItem("Run", func(ggui.UI) { ran++ })).Name("Actions").BindDisabled(busy)
	if custom.Trigger() == nil {
		t.Fatal("Menu.Trigger() returned nil")
	}
	custom.Trigger().Ghost().Pad(4)

	p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, widget.Row(plain, custom).Gap(8)), ggui.Sz(400, 260))
	defer p.Close()
	p.Frame()

	plainRect := find(t, p, ggui.RoleMenu, "PlainMenu").Rect
	customRect := find(t, p, ggui.RoleMenu, "Actions").Rect
	if customRect.Size.W >= plainRect.Size.W || customRect.Size.H >= plainRect.Size.H {
		t.Fatalf("Pad(4) trigger size %v was not smaller than default %v", customRect.Size, plainRect.Size)
	}

	// Renaming via Menu.Name and opening via tap/keyboard/accessibility still work.
	custom.Name("More actions")
	p.Frame()
	p.Tap("More actions")
	if !custom.Popup().IsOpen() {
		t.Fatal("customized menu trigger did not open popup on tap")
	}
	if n := node(t, p.Semantics(), ggui.RoleMenu, "More actions"); n.Expanded != ggui.Expandable(true) {
		t.Fatalf("open menu Expanded = %v, want Expandable(true)", n.Expanded)
	}
	p.Key("down", "enter")
	if ran != 1 || custom.Popup().IsOpen() {
		t.Fatalf("menu item activation: ran=%d open=%v", ran, custom.Popup().IsOpen())
	}

	// Accessibility expand + reactive BindDisabled close and block reopening.
	act(t, p, ggui.RoleMenu, "More actions", ggui.SemanticsAction{Kind: ggui.ActionExpand})
	if !custom.Popup().IsOpen() {
		t.Fatal("ActionExpand did not open customized menu")
	}
	reactive.Set(busy, true)
	p.Frame()
	if custom.Popup().IsOpen() || !node(t, p.Semantics(), ggui.RoleMenu, "More actions").Disabled {
		t.Fatal("BindDisabled did not disable trigger and close popup")
	}
}

type rightClickProbe struct {
	widgetseal.Impl
	size   ggui.Size
	clicks []ggui.Point
}

func (r *rightClickProbe) Layout(c ggui.Constraints, _ ggui.Env) ggui.Size {
	return c.Constrain(r.size)
}

func (r *rightClickProbe) Paint(dst *ggui.Canvas, rect ggui.Rect) {
	dst.HitPointer(rect, r)
}

func (r *rightClickProbe) HandlePointer(ev ggui.PointerEvent) bool {
	if ev.Kind == ggui.PointerDown && ev.Button == ggui.MouseButtonRight {
		r.clicks = append(r.clicks, ev.Pos)
		return true
	}
	return false
}

func TestContextMenuAtLocalCoordinatesReevaluationAndEmptySuppression(t *testing.T) {
	t.Parallel()
	canvas := &rightClickProbe{size: ggui.Sz(200, 120)}
	var seenAt []ggui.Point
	var chosen string
	version := ggui.State(0)
	var ctx *ui.ContextMenuWidget

	p := ggui.NewProbe(ggui.Reactive(func() ggui.Widget {
		v := reactive.Get(version)
		ctx = ui.ContextMenuAt(canvas, func(at ggui.Point) []ui.MenuEntry {
			seenAt = append(seenAt, at)
			// Right half (X >= 100) represents empty canvas space -> suppress menu.
			if at.X >= 100 {
				return nil
			}
			label := fmt.Sprintf("Inspect %.0f,%.0f v%d", at.X, at.Y, v)
			return []ui.MenuEntry{ui.MenuItem(label, func(ggui.UI) { chosen = label })}
		}).Name("Canvas menu").Key("canvas-ctx")
		// Offset by (40, 50) inside the window so local != window coordinates.
		return widget.Box(ctx).Padding(ggui.EdgeInsets{Left: 40, Top: 50})
	}), ggui.Sz(400, 300))
	defer p.Close()
	p.Frame()

	// 1. Right-click on empty half: window (180, 90) -> local (140, 40).
	// Menu must NOT open, and HandlePointer must return false so canvas receives it.
	p.ClickButton(ggui.Pt(180, 90), ggui.MouseButtonRight)
	if ctx.Popup().IsOpen() {
		t.Fatal("ContextMenuAt opened an empty popup")
	}
	if len(seenAt) != 1 || seenAt[0] != ggui.Pt(140, 40) {
		t.Fatalf("empty right-click localAt = %v, want [(140, 40)]", seenAt)
	}
	if len(canvas.clicks) != 1 || canvas.clicks[0] != ggui.Pt(180, 90) {
		t.Fatalf("suppressed right-click did not pass through to underlying content: %v", canvas.clicks)
	}

	// 2. Right-click on active half: window (65, 80) -> local (25, 30).
	p.ClickButton(ggui.Pt(65, 80), ggui.MouseButtonRight)
	if !ctx.Popup().IsOpen() {
		t.Fatal("ContextMenuAt did not open for non-empty entries")
	}
	if got := seenAt[len(seenAt)-1]; got != ggui.Pt(25, 30) {
		t.Fatalf("right-click localAt = %v, want (25, 30)", got)
	}
	if len(canvas.clicks) != 1 {
		t.Fatal("consumed right-click still reached underlying content")
	}

	// Rebuilding while open re-evaluates entries at the same localAt.
	reactive.Set(version, 1)
	p.Frame()
	p.Frame()
	if !ctx.Popup().IsOpen() {
		t.Fatal("rebuilt open ContextMenuAt closed")
	}
	p.Key("down", "enter")
	if chosen != "Inspect 25,30 v1" {
		t.Fatalf("chosen = %q, want %q", chosen, "Inspect 25,30 v1")
	}

	// 3. Reopening at a different local spot re-evaluates with the new point:
	// window (90, 110) -> local (50, 60).
	p.ClickButton(ggui.Pt(90, 110), ggui.MouseButtonRight)
	p.Key("down", "enter")
	if chosen != "Inspect 50,60 v1" {
		t.Fatalf("reopened chosen = %q, want %q", chosen, "Inspect 50,60 v1")
	}

	// 4. Keyboard Shift+F10 and accessibility ActionExpand pass (0, content.H) = (0, 120).
	act(t, p, ggui.RoleMenu, "Canvas menu", ggui.SemanticsAction{Kind: ggui.ActionExpand})
	if got := seenAt[len(seenAt)-1]; got != ggui.Pt(0, 120) {
		t.Fatalf("ActionExpand localAt = %v, want (0, 120)", got)
	}
	p.Key("escape")
	p.Type(ggui.Mods{Shift: true}, ggui.KeyF10)
	if got := seenAt[len(seenAt)-1]; got != ggui.Pt(0, 120) || !ctx.Popup().IsOpen() {
		t.Fatalf("Shift+F10 localAt = %v, open = %v; want (0, 120), true", got, ctx.Popup().IsOpen())
	}
}

func TestNativeContextMenuAtAndFuncEmptySuppression(t *testing.T) {
	t.Parallel()
	funcProbe := &rightClickProbe{size: ggui.Sz(120, 60)}
	nativeProbe := &rightClickProbe{size: ggui.Sz(120, 60)}
	allowFunc := false
	var nativePicked string
	var nativeAt ggui.Point

	cmFunc := ui.ContextMenuFunc(funcProbe, func() []ui.MenuEntry {
		if !allowFunc {
			return []ui.MenuEntry{}
		}
		return []ui.MenuEntry{ui.MenuItem("Act", nil)}
	}).Name("Func menu")

	cmNative := ui.NativeContextMenuAt(nativeProbe, func(at ggui.Point) []ggui.MenuItem {
		nativeAt = at
		if at.X > 60 {
			return nil
		}
		label := fmt.Sprintf("Native %.0f,%.0f", at.X, at.Y)
		return []ggui.MenuItem{ggui.MenuAction(label, "", func() { nativePicked = label })}
	}).Name("Native at")

	p := ggui.NewProbe(widget.Column(
		widget.Box(cmFunc).Padding(ggui.EdgeInsets{Left: 10, Top: 10}),
		widget.Box(cmNative).Padding(ggui.EdgeInsets{Left: 20, Top: 20}),
	), ggui.Sz(300, 260))
	defer p.Close()
	p.Frame()

	// Empty ContextMenuFunc suppresses popup and passes right-click through.
	p.ClickButton(ggui.Pt(30, 30), ggui.MouseButtonRight)
	if cmFunc.Popup().IsOpen() || len(funcProbe.clicks) != 1 {
		t.Fatalf("empty ContextMenuFunc: open=%v clicks=%d, want false and 1", cmFunc.Popup().IsOpen(), len(funcProbe.clicks))
	}
	allowFunc = true
	p.ClickButton(ggui.Pt(30, 30), ggui.MouseButtonRight)
	if !cmFunc.Popup().IsOpen() {
		t.Fatal("ContextMenuFunc did not open after state became non-empty")
	}
	p.Key("escape")

	// NativeContextMenuAt: empty slice on right half suppresses popup and passes click through.
	nativeOrigin := find(t, p, ggui.RoleMenu, "Native at").Rect.Origin
	p.ClickButton(nativeOrigin.Add(ggui.Pt(90, 25)), ggui.MouseButtonRight)
	if cmNative.Popup().IsOpen() || nativeAt != ggui.Pt(90, 25) || len(nativeProbe.clicks) != 1 {
		t.Fatalf("empty NativeContextMenuAt: open=%v at=%v clicks=%d", cmNative.Popup().IsOpen(), nativeAt, len(nativeProbe.clicks))
	}

	// Non-empty slice on left half opens fallback menu with local coordinates.
	p.ClickButton(nativeOrigin.Add(ggui.Pt(15, 25)), ggui.MouseButtonRight)
	if !cmNative.Popup().IsOpen() || nativeAt != ggui.Pt(15, 25) {
		t.Fatalf("NativeContextMenuAt: open=%v at=%v, want true and (15, 25)", cmNative.Popup().IsOpen(), nativeAt)
	}
	p.Key("down", "enter")
	if nativePicked != "Native 15,25" {
		t.Fatalf("NativeContextMenuAt picked %q, want %q", nativePicked, "Native 15,25")
	}
}

func TestDialogArrowKeyFocusSteppingAndSingleLineTextFieldRetention(t *testing.T) {
	t.Parallel()
	open := ggui.State(true)
	text := ggui.State("hello")
	checked := ggui.State(false)
	toggled := ggui.State(false)
	var pressed string

	field := ui.TextField(text).Name("Name")
	check := ui.Checkbox(checked, "Agree")
	sw := ui.Switch(toggled, "Notify")
	cancelBtn := ui.Button("Cancel", func(ggui.UI) { pressed = "cancel" }).Outline()
	saveBtn := ui.Button("Save", func(ggui.UI) { pressed = "save" })

	dlg := ui.Dialog("Settings", widget.Column(field, check, sw).Gap(8)).
		CloseButton(false).
		Footer(cancelBtn, saveBtn)

	p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, presentOverlay(open, dlg)), ggui.Sz(500, 400))
	defer p.Close()
	p.Frame()

	// 1. Focus single-line TextField: Left/Right/Up/Down stay inside the editor!
	p.Tap("Name")
	if !field.Input().Focused() {
		t.Fatal("TextField did not take focus")
	}
	p.Type(ggui.Mods{}, ggui.KeyArrowLeft, ggui.KeyArrowLeft, ggui.KeyArrowUp, ggui.KeyArrowDown)
	if !field.Input().Focused() {
		t.Fatal("arrow keys stole focus from single-line TextField inside Dialog")
	}
	p.Text("X")
	if got := reactive.Peek(text); got != "helXlo" {
		t.Fatalf("TextField text after Left*2 + X = %q, want %q", got, "helXlo")
	}

	// 2. Focus Checkbox, Switch, and Dialog Buttons: bare arrows step focus smoothly!
	p.Tap("Cancel")
	// Shift+ArrowLeft is modified with Shift, so it must NOT step focus.
	p.Type(ggui.Mods{Shift: true}, ggui.KeyArrowLeft)
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	if pressed != "cancel" {
		t.Fatalf("Shift+ArrowLeft moved focus off Cancel: pressed=%q", pressed)
	}

	// Right arrow steps Cancel -> Save.
	p.Type(ggui.Mods{}, ggui.KeyArrowRight, ggui.KeyEnter)
	if pressed != "save" {
		t.Fatalf("Right arrow from Cancel did not focus Save: pressed=%q", pressed)
	}

	// Left arrow steps Save -> Cancel; Up arrow steps Cancel -> Switch ("Notify").
	p.Type(ggui.Mods{}, ggui.KeyArrowLeft, ggui.KeyArrowUp, ggui.KeySpace)
	if !reactive.Peek(toggled) {
		t.Fatal("Left then Up from Save did not focus Switch")
	}

	// Left arrow steps Switch -> Checkbox ("Agree"); Down arrow steps back to Switch.
	p.Type(ggui.Mods{}, ggui.KeyArrowLeft, ggui.KeySpace)
	if !reactive.Peek(checked) {
		t.Fatal("Left from Switch did not focus Checkbox")
	}
	p.Type(ggui.Mods{}, ggui.KeyArrowDown, ggui.KeySpace)
	if reactive.Peek(toggled) {
		t.Fatal("Down from Checkbox did not focus Switch")
	}
}

func TestSheetDrawerAndRTLModalArrowKeyFocusStepping(t *testing.T) {
	t.Parallel()
	// RTL Dialog: Cancel is painted first (visually on the right) and Save second (visually on the left).
	// Pressing ArrowLeft visually moves toward Save (forward in logical order).
	openRTL := ggui.State(true)
	var rtlPicked string
	rtlDlg := ui.Dialog("", widget.Text("RTL body")).
		CloseButton(false).
		Footer(
			ui.Button("Cancel", func(ggui.UI) { rtlPicked = "cancel" }).Outline(),
			ui.Button("Save", func(ggui.UI) { rtlPicked = "save" }),
		)
	pRTL := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, ggui.Provide(ggui.DirectionKey, ggui.DirRTL, presentOverlay(openRTL, rtlDlg))), ggui.Sz(480, 320))
	pRTL.Frame()
	pRTL.Tap("Cancel")
	pRTL.Type(ggui.Mods{}, ggui.KeyArrowLeft, ggui.KeyEnter)
	pRTL.Close()
	if rtlPicked != "save" {
		t.Fatalf("RTL Dialog ArrowLeft from Cancel picked %q, want %q", rtlPicked, "save")
	}

	// Sheet: footer buttons step focus on bare Up/Down/Left/Right.
	openSheet := ggui.State(true)
	var sheetPicked string
	sh := ui.Sheet(ui.SheetRight, widget.Text("Body")).
		Title("Panel").
		CloseButton(false).
		Footer(
			ui.Button("Apply", func(ggui.UI) { sheetPicked = "apply" }),
			ui.Button("Reset", func(ggui.UI) { sheetPicked = "reset" }).Outline(),
		)
	pSheet := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, presentOverlay(openSheet, sh)), ggui.Sz(500, 360))
	pSheet.Frame()
	pSheet.Tap("Apply")
	pSheet.Type(ggui.Mods{}, ggui.KeyArrowDown, ggui.KeyEnter)
	pSheet.Close()
	if sheetPicked != "reset" {
		t.Fatalf("Sheet ArrowDown from Apply picked %q, want %q", sheetPicked, "reset")
	}
}

func TestAlertDialogSecondaryActionAndArrowStepping(t *testing.T) {
	t.Parallel()
	open := ggui.State(true)
	var events []string
	closedOnSecondary := false

	ad := ui.AlertDialog("Unsaved changes", "Save changes before closing?").
		Cancel("Keep Editing").
		Secondary("Don't Save", func(ggui.UI) {
			closedOnSecondary = !reactive.Peek(open)
			events = append(events, "secondary")
		}).
		Confirm("Save", func(ggui.UI) { events = append(events, "confirm") }).
		OnCancel(func(ggui.UI) { events = append(events, "cancel") })

	p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, presentOverlay(open, ad)), ggui.Sz(520, 360))
	defer p.Close()
	p.Frame()

	cancelR := find(t, p, ggui.RoleButton, "Keep Editing").Rect
	secR := find(t, p, ggui.RoleButton, "Don't Save").Rect
	confirmR := find(t, p, ggui.RoleButton, "Save").Rect
	if !(cancelR.Origin.X < secR.Origin.X && secR.Origin.X < confirmR.Origin.X) {
		t.Fatalf("expected Cancel < Secondary < Confirm X order, got %v, %v, %v", cancelR.Origin.X, secR.Origin.X, confirmR.Origin.X)
	}

	// Focus starts on first button ("Keep Editing"); Right arrow steps to Secondary ("Don't Save").
	p.Type(ggui.Mods{}, ggui.KeyArrowRight, ggui.KeyEnter)
	if !closedOnSecondary || !slices.Equal(events, []string{"secondary"}) {
		t.Fatalf("Secondary activation: closedFirst=%v events=%q, want true and [secondary]", closedOnSecondary, events)
	}

	// Reopen and verify Escape still triggers OnCancel, not Secondary.
	reactive.Set(open, true)
	p.Frame()
	p.Key("escape")
	if !slices.Equal(events, []string{"secondary", "cancel"}) {
		t.Fatalf("after Escape: events=%q, want [secondary cancel]", events)
	}
}

func TestResizableResponsiveSwitchesOrientationAndPreservesBinding(t *testing.T) {
	t.Parallel()
	ratio := ggui.State(0.25)
	split := ui.Resizable(ratio,
		ui.Button("First pane", nil),
		ui.Button("Second pane", nil),
	).Responsive(500).WithHandle()

	// Start wide (600 >= 500): horizontal split.
	p := ggui.NewProbe(split, ggui.Sz(600, 400))
	defer p.Close()
	p.Frame()

	first := find(t, p, ggui.RoleButton, "First pane").Rect
	second := find(t, p, ggui.RoleButton, "Second pane").Rect
	sep := find(t, p, ggui.RoleSeparator, "Resize panels").Rect
	if !(first.Origin.X == 0 && second.Origin.X > first.Size.W-2 && first.Size.H == 400 && second.Size.H == 400) {
		t.Fatalf("wide Responsive split not horizontal: first=%v second=%v", first, second)
	}
	p.Move(sep.Center())
	if got := p.Cursor(); got != ggui.CursorShapeEWResize {
		t.Fatalf("wide cursor = %v, want EWResize", got)
	}

	// Drag horizontally to ~50%.
	p.Press(sep.Center())
	p.Move(ggui.Pt(300, 200))
	p.Release(ggui.Pt(300, 200))
	if got := reactive.Peek(ratio); math.Abs(got-0.5) > 0.03 {
		t.Fatalf("ratio after horizontal drag = %v, want ~0.5", got)
	}

	// Narrow below breakpoint (400 < 500): same widget stacks vertically and keeps ratio ~0.5.
	p.Resize(ggui.Sz(400, 400))
	p.Frame()
	first = find(t, p, ggui.RoleButton, "First pane").Rect
	second = find(t, p, ggui.RoleButton, "Second pane").Rect
	sep = find(t, p, ggui.RoleSeparator, "Resize panels").Rect
	if !(first.Origin.Y == 0 && second.Origin.Y > first.Size.H-2 && first.Size.W == 400 && second.Size.W == 400) {
		t.Fatalf("narrow Responsive split not vertical: first=%v second=%v", first, second)
	}
	if math.Abs(first.Size.H-200) > 10 {
		t.Fatalf("vertical first pane height = %v, want ~200 from preserved 0.5 ratio", first.Size.H)
	}
	p.Move(sep.Center())
	if got := p.Cursor(); got != ggui.CursorShapeNSResize {
		t.Fatalf("narrow cursor = %v, want NSResize", got)
	}

	// Drag vertically to ~75%.
	p.Press(sep.Center())
	p.Move(ggui.Pt(200, 300))
	p.Release(ggui.Pt(200, 300))
	if got := reactive.Peek(ratio); math.Abs(got-0.75) > 0.03 {
		t.Fatalf("ratio after vertical drag = %v, want ~0.75", got)
	}

	// Widen back to 600 >= 500: returns to horizontal at the updated ~0.75 ratio.
	p.Resize(ggui.Sz(600, 400))
	p.Frame()
	first = find(t, p, ggui.RoleButton, "First pane").Rect
	if !(first.Size.H == 400 && math.Abs(first.Size.W-450) < 15) {
		t.Fatalf("restored horizontal first pane = %v, want ~450x400", first.Size)
	}
}

func TestButtonStartAlignsContentInLTRAndRTL(t *testing.T) {
	t.Parallel()
	th := theme.Default()

	measureChild := func(out *ggui.Rect) ggui.Widget {
		return ggui.FromFuncs(
			func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(40, 16)) },
			func(_ *ggui.Canvas, r ggui.Rect) { *out = r },
		)
	}

	for _, rtl := range []bool{false, true} {
		dir := ggui.DirLTR
		if rtl {
			dir = ggui.DirRTL
		}
		var cText, sText, iText ggui.Rect

		centered := ui.ButtonWith(measureChild(&cText), nil).Name("Centered")
		started := ui.ButtonWith(measureChild(&sText), nil).Name("Started").Start()
		iconStarted := ui.ButtonWith(measureChild(&iText), nil).Name("IconStarted").Icon(icons.RoleSpec(icons.Plus)).Start()

		col := widget.Column(centered, started, iconStarted).Align(widget.AlignStretch).Gap(8)
		p := ggui.NewProbe(ggui.Provide(ggui.DirectionKey, dir, col), ggui.Sz(300, 200))
		p.Frame()

		btnRect := find(t, p, ggui.RoleButton, "Started").Rect

		if !rtl {
			wantX := btnRect.Origin.X + th.ButtonPad.Left
			if math.Abs(sText.Origin.X-wantX) > 1e-6 {
				t.Fatalf("LTR Start label X = %v, want %v", sText.Origin.X, wantX)
			}
			if !(sText.Origin.X < cText.Origin.X-50) {
				t.Fatalf("LTR Start label X (%v) not well left of centered (%v)", sText.Origin.X, cText.Origin.X)
			}
			if !(iText.Origin.X > sText.Origin.X) {
				t.Fatalf("LTR Start with leading icon did not offset label past icon: iconLabel=%v bareLabel=%v", iText.Origin.X, sText.Origin.X)
			}
		} else {
			wantRight := btnRect.Origin.X + btnRect.Size.W - th.ButtonPad.Right
			gotRight := sText.Origin.X + sText.Size.W
			if math.Abs(gotRight-wantRight) > 1e-6 {
				t.Fatalf("RTL Start label right edge = %v, want %v", gotRight, wantRight)
			}
			if !(gotRight > cText.Origin.X+cText.Size.W+50) {
				t.Fatalf("RTL Start label right (%v) not well right of centered (%v)", gotRight, cText.Origin.X+cText.Size.W)
			}
			if !(iText.Origin.X+iText.Size.W < gotRight) {
				t.Fatalf("RTL Start with leading icon did not place label left of start icon: iconLabelRight=%v bareRight=%v", iText.Origin.X+iText.Size.W, gotRight)
			}
		}
		p.Close()
	}
}

func TestChartFillsExpandedAndBoxHeightWhenUnset(t *testing.T) {
	t.Parallel()
	data := []chart.Datum{
		{Label: "Q1", Values: map[string]float64{"rev": 12}},
		{Label: "Q2", Values: map[string]float64{"rev": 24}},
	}
	cfg := chart.Config{{Key: "rev", Label: "Revenue"}}

	expandedChart := chart.Line(data, cfg).Animation(0).Name("Expanded chart")
	fixedChart := chart.Line(data, cfg).Animation(0).Height(110).Name("Fixed chart")

	p := ggui.NewProbe(widget.Column(
		fixedChart,
		widget.Expanded(expandedChart),
	).Gap(10), ggui.Sz(420, 460))
	defer p.Close()
	p.Frame()

	fixedNode := node(t, p.Semantics(), ggui.RoleGroup, "Fixed chart")
	expandedNode := node(t, p.Semantics(), ggui.RoleGroup, "Expanded chart")
	if fixedNode.Rect.Size.H != 110 {
		t.Fatalf("explicit Height(110) chart height = %v, want 110", fixedNode.Rect.Size.H)
	}
	if expandedNode.Rect.Size.H != 340 {
		t.Fatalf("Expanded chart height = %v, want remaining 340", expandedNode.Rect.Size.H)
	}
}
