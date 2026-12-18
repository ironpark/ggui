package ui_test

import (
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

func TestPopoverFocusDismissalAndBinding(t *testing.T) {
	t.Parallel()
	open := ggui.State(false)
	disabled := ggui.State(false)
	closes, outside := 0, 0
	pover := ui.Popover("Settings", widget.Column(ui.Button("First", nil), ui.Button("Second", nil))).Modal(true).BindOpen(open).BindDisabled(disabled).OnClose(func() { closes++ })
	p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, widget.Column(pover, widget.EmptyBox().Height(160), ui.Button("Outside", func(ggui.UI) { outside++ }))), ggui.Sz(440, 380))
	defer p.Close()
	p.Key("tab")
	p.Key("enter")
	if !reactive.Get(open) {
		t.Fatal("Enter did not open bound popup")
	}
	p.Move(ggui.Pt(430, 370))
	focused, _ := p.Semantics().Focused()
	if focused.Name != "First" {
		t.Fatalf("initial focus = %s", focused.Name)
	}
	p.Key("shift+tab")
	focused, _ = p.Semantics().Focused()
	if focused.Name != "Second" {
		t.Fatalf("focus escaped panel: %s", focused.Name)
	}
	p.Key("escape")
	p.Move(ggui.Pt(430, 370))
	focused, _ = p.Semantics().Focused()
	if reactive.Get(open) || focused.Name != "Settings" || closes != 1 {
		t.Fatalf("Escape: open=%v focused=%s closes=%d", reactive.Get(open), focused.Name, closes)
	}
	p.Key("space")
	p.Tap("Outside")
	if reactive.Get(open) || outside != 0 || closes != 2 {
		t.Fatal("outside click leaked or failed to dismiss")
	}
	reactive.Set(open, true)
	p.Frame()
	reactive.Set(disabled, true)
	p.Frame()
	if reactive.Get(open) {
		t.Fatal("disabling trigger did not close bound popup")
	}
	pover.Show()
	if pover.IsOpen() {
		t.Fatal("disabled Show opened popup")
	}
}

func TestPopoverKeyedRebuildAndComposition(t *testing.T) {
	t.Parallel()
	revision := ggui.State(0)
	var pop *ui.PopoverWidget
	p := ggui.ProbeBuilder(func() ggui.Widget {
		_ = reactive.Get(revision)
		pop = ui.PopoverWith(widget.Text("Open custom"), ui.Button("Close content", func(ggui.UI) { pop.Hide() })).Name("Custom").Key("custom").Width(240).Pad(12)
		return widget.Column(pop)
	}, ggui.Sz(360, 320))
	defer p.Close()
	p.Tap("Custom")
	p.Advance(time.Second)
	reactive.Set(revision, 1)
	p.Frame()
	if !pop.IsOpen() {
		t.Fatal("keyed rebuild lost popup state")
	}
	if got := pop.Popup().Rect().Size.W; got != 240 {
		t.Fatalf("popup width=%v", got)
	}
	p.Tap("Close content")
	if pop.IsOpen() {
		t.Fatal("composed close did not dismiss")
	}
}

func TestPopoverAccessibleActionsAndSmallViewport(t *testing.T) {
	t.Parallel()
	pop := ui.Popover("Open", widget.Column(ui.Button("A", nil), widget.EmptyBox().Height(500), ui.Button("Z", nil)))
	p := ggui.NewProbe(widget.Column(widget.EmptyBox().Height(140), pop), ggui.Sz(180, 180))
	defer p.Close()
	act(t, p, ggui.RoleButton, "Open", ggui.SemanticsAction{Kind: ggui.ActionExpand})
	p.Advance(time.Second)
	r := pop.Popup().Rect()
	if r.Origin.X < 0 || r.Origin.Y < 0 || r.Origin.X+r.Size.W > 180 || r.Origin.Y+r.Size.H > 180 {
		t.Fatalf("popup outside viewport: %v", r)
	}
	act(t, p, ggui.RoleButton, "Open", ggui.SemanticsAction{Kind: ggui.ActionCollapse})
	if pop.IsOpen() {
		t.Fatal("accessible collapse failed")
	}
}

func TestPopoverDefaultsAreNonmodalAndCentered(t *testing.T) {
	t.Parallel()
	clicks := 0
	pop := ui.Popover("Open", ui.Button("Inside", nil))
	p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, widget.Column(widget.Padding(pop, 0, 200), widget.EmptyBox().Height(150), ui.Button("Outside", func(ggui.UI) { clicks++ }))), ggui.Sz(600, 350))
	defer p.Close()
	p.Tap("Open")
	p.Frame()
	trigger, _ := p.Find("Open")
	r := pop.Popup().Rect()
	if r.Size.W != 288 || r.Center().X != trigger.Rect.Center().X {
		t.Fatalf("default panel=%v trigger=%v", r, trigger.Rect)
	}
	p.Move(ggui.Pt(590, 340))
	p.Key("shift+tab")
	p.Frame()
	if pop.IsOpen() {
		t.Fatal("focus leaving nonmodal panel did not dismiss")
	}
	p.Tap("Open")
	p.Tap("Outside")
	if pop.IsOpen() || clicks != 1 {
		t.Fatalf("outside click: open=%v calls=%d", pop.IsOpen(), clicks)
	}
}

func TestPopoverNestedPanelsKeepParentOpen(t *testing.T) {
	t.Parallel()
	inner := ui.Popover("Inner", ui.Button("Deep action", nil))
	outer := ui.Popover("Outer", widget.Column(inner, ui.Button("Sibling", nil)))
	p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, widget.Column(outer)), ggui.Sz(600, 500))
	defer p.Close()
	p.Tap("Outer")
	p.Tap("Inner")
	p.Move(ggui.Pt(590, 490))
	p.Frame()
	if !outer.IsOpen() || !inner.IsOpen() {
		t.Fatalf("nested focus closed a popup: outer=%v inner=%v", outer.IsOpen(), inner.IsOpen())
	}
	p.Key("escape")
	p.Frame()
	if !outer.IsOpen() || inner.IsOpen() {
		t.Fatalf("Escape should close only inner: outer=%v inner=%v", outer.IsOpen(), inner.IsOpen())
	}
}

func TestPopoverTextOnlyDialogSemanticsAndEscape(t *testing.T) {
	t.Parallel()
	pop := ui.Popover("Info", widget.Text("Read only content")).Title("Details").Description("More information")
	p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, widget.Column(pop)), ggui.Sz(450, 300))
	defer p.Close()
	p.Tap("Info")
	p.Frame()
	dialog, ok := p.Semantics().Find(ggui.RoleDialog, "Details")
	if !ok || dialog.Description != "More information" {
		t.Fatalf("dialog semantics: %+v", dialog)
	}
	p.Key("escape")
	p.Frame()
	if pop.IsOpen() {
		t.Fatal("text-only popup did not dismiss")
	}
	focused, ok := p.Semantics().Focused()
	if !ok || focused.Name != "Info" {
		t.Fatalf("text-only Escape did not return focus: %+v", focused)
	}
}

func TestPopoverNonmodalSurvivesPartialRepaintHoverAndSliderDrag(t *testing.T) {
	val := ggui.State(0.0)
	slider := ui.Slider(val, 0, 3).Step(1).Name("Effort level")
	pop := ui.Popover("Effort", widget.Column(slider).Stretch()).
		Width(240).Pad(12).Side(widget.PopupTop).Align(widget.PopupStart)
	wp := ggui.NewWindowProbe(func() ggui.Widget {
		return widget.Column(widget.Spacer(), widget.Padding(pop, 20)).Stretch()
	}, ggui.Sz(480, 320))
	defer wp.Close()
	wp.SetFocused(true)
	wp.Step(0)

	trigger, ok := wp.Find("Effort")
	if !ok {
		t.Fatal("missing Effort trigger")
	}
	wp.Click(trigger.Rect.Center())
	wp.Run(16*time.Millisecond, 20)

	sl, ok := wp.Find("Effort level")
	if !ok {
		t.Fatal("popover did not open")
	}

	// Move pointer from trigger up to the slider across several frames;
	// partial repaints (inert damage canvas) must not wipe contentKeys or
	// close the nonmodal popover via trackFocus.
	sawPartial := false
	for i := 1; i <= 6; i++ {
		f := float64(i) / 6.0
		pt := ggui.Pt(
			trigger.Rect.Center().X+(sl.Rect.Origin.X+10-trigger.Rect.Center().X)*f,
			trigger.Rect.Center().Y+(sl.Rect.Center().Y-trigger.Rect.Center().Y)*f,
		)
		wp.Move(pt)
		fr := wp.Step(16 * time.Millisecond)
		if fr.Painted == ggui.FramePartial {
			sawPartial = true
		}
		if !pop.IsOpen() {
			t.Fatalf("popover closed on hover step %d (painted=%s)", i, fr.Painted)
		}
	}
	if !sawPartial {
		t.Fatal("expected at least one FramePartial during hover")
	}

	// Press and drag the slider across the range.
	midY := sl.Rect.Center().Y
	startX := sl.Rect.Origin.X + 6
	wp.Press(ggui.Pt(startX, midY))
	wp.Step(16 * time.Millisecond)
	for i := 1; i <= 6; i++ {
		x := startX + (sl.Rect.Size.W-12)*float64(i)/6.0
		wp.Move(ggui.Pt(x, midY))
		wp.Step(16 * time.Millisecond)
		if !pop.IsOpen() {
			t.Fatalf("popover closed during slider drag step %d", i)
		}
	}
	wp.Release(ggui.Pt(sl.Rect.Origin.X+sl.Rect.Size.W-6, midY))
	wp.Step(16 * time.Millisecond)
	if !pop.IsOpen() {
		t.Fatal("popover closed on slider release")
	}
	if got := reactive.Peek(val); got != 3 {
		t.Fatalf("slider value after drag = %v, want 3", got)
	}
}

func TestPopoverNonmodalDismissSyncsAnchorExpandedSameFrame(t *testing.T) {
	t.Parallel()
	dialogOpen := ggui.State(false)
	pop := ui.Popover("Menu", ui.Button("Item", nil))
	root := ggui.Provide(ggui.ReducedMotionKey, true, ggui.Component(func(b ggui.Build) ggui.Widget {
		b.Present(dialogOpen, ui.Dialog("Modal", ui.Button("Done", func(ggui.UI) {
			reactive.Set(dialogOpen, false)
		})))
		return widget.Column(pop)
	}))
	p := ggui.NewProbe(root, ggui.Sz(400, 300)).Strict()
	defer p.Close()

	p.Tap("Menu")
	p.Frame()
	if !pop.IsOpen() {
		t.Fatal("popover did not open")
	}
	if btn, ok := p.Semantics().Find(ggui.RoleButton, "Menu"); !ok || !btn.Expanded.Open() {
		t.Fatalf("expected Expanded.Open()==true while open, got ok=%v node=%+v", ok, btn)
	}

	// Opening a modal dialog traps focus away from the nonmodal popover.
	// On the frame that dismisses the popover, the anchor's Expanded semantics
	// must already be closed (verified by both assertion and Probe.Strict).
	p.Set(dialogOpen, true)
	p.Frame()
	p.Frame()
	if pop.IsOpen() {
		t.Fatal("nonmodal popover did not dismiss when modal dialog stole focus")
	}
	if btn, ok := p.Semantics().Find(ggui.RoleButton, "Menu"); ok && btn.Expanded.Open() {
		t.Fatalf("anchor Expanded stayed open on dismiss frame: %+v", btn)
	}
}
