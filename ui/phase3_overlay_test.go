package ui_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

func TestPhase3UIOverlaysAreNotWidgets(t *testing.T) {
	t.Parallel()

	widgetType := reflect.TypeFor[ggui.Widget]()
	overlayType := reflect.TypeFor[ggui.Overlay]()

	cases := []struct {
		name string
		val  any
	}{
		{"ModalOverlay", ui.ModalOverlay("Title", widget.Text("Body"))},
		{"AlertOverlay", ui.AlertOverlay("Delete?", "Cannot undo.").Confirm("Delete", nil).Destructive()},
		{"SheetOverlay", ui.SheetOverlay(ui.SheetRight, widget.Text("Sheet"))},
		{"DrawerOverlay", ui.DrawerOverlay(ui.DrawerBottom, widget.Text("Drawer"))},
		{"Toast.Overlay", ui.Toast("Saved", "OK").Overlay()},
	}
	for _, tc := range cases {
		rt := reflect.TypeOf(tc.val)
		if rt.Implements(widgetType) {
			t.Errorf("%s (%T) must NOT implement ggui.Widget", tc.name, tc.val)
		}
		if !rt.Implements(overlayType) {
			t.Errorf("%s (%T) must implement ggui.Overlay", tc.name, tc.val)
		}
	}
	if reflect.TypeOf(ui.Toast("Saved", "OK")).Implements(widgetType) {
		t.Error("ui.ToastMessage must NOT implement ggui.Widget")
	}
}

func TestPhase3ToastShowFrameClockExpirationWithoutIntermediateRepaints(t *testing.T) {
	t.Parallel()

	taps := 0
	p := ggui.NewProbe(ui.Button("Background", func() { taps++ }), ggui.Sz(500, 300))
	defer p.Close()
	p.Advance(0) // pin clock

	var actionRan bool
	p.Port().Post(func(u ggui.UI) {
		ui.Toast("Saved", "All changes synced.").
			Duration(4*time.Second).
			Action("Undo", func() { actionRan = true }).
			Show(u)
	})
	p.Frame()

	if _, ok := p.FindSemantics(ggui.RoleStatus, "Saved"); !ok {
		t.Fatal("Toast.Show did not render status node on LayerNotice")
	}
	if _, ok := p.FindText("All changes synced."); !ok {
		t.Fatal("Toast.Show description not found")
	}

	// Clicking the background button outside the toast card works (non-modal!).
	p.Tap("Background")
	if taps != 1 {
		t.Fatalf("Background button taps = %d, want 1 (toast must be non-modal)", taps)
	}

	// Advance directly past 4s with NO intermediate repaints -> expires via FrameClock!
	p.Advance(4 * time.Second)
	if _, ok := p.FindSemantics(ggui.RoleStatus, "Saved"); ok {
		t.Fatal("Toast did not auto-expire after Probe.Advance(4s)")
	}
	if actionRan {
		t.Fatal("Undo action should not have fired")
	}

	// Early dismissal via returned Cleanup.
	var dismiss ggui.Cleanup
	p.Port().Post(func(u ggui.UI) {
		dismiss = ui.Toast("Temp", "Dismiss me").Duration(10 * time.Second).Show(u)
	})
	p.Frame()
	if _, ok := p.FindSemantics(ggui.RoleStatus, "Temp"); !ok {
		t.Fatal("Temp toast not shown")
	}
	dismiss()
	p.Frame()
	if _, ok := p.FindSemantics(ggui.RoleStatus, "Temp"); ok {
		t.Fatal("Temp toast still visible after Cleanup")
	}
}

func TestPhase3ModalAlertSheetDrawerOverlays(t *testing.T) {
	t.Parallel()

	modalOpen := ggui.State(false)
	alertOpen := ggui.State(false)
	sheetOpen := ggui.State(false)
	drawerOpen := ggui.State(false)
	var confirmed bool

	p := ggui.ProbeBuilder(func() ggui.Widget {
		return ggui.ComponentB(func(b ggui.Build) ggui.Widget {
			b.Present(modalOpen, ui.ModalOverlay("Edit Item", widget.Text("Modal body")))
			b.Present(alertOpen, ui.AlertOverlay("Delete item?", "This cannot be undone.").
				Confirm("Delete", func() { confirmed = true }).
				Destructive())
			b.Present(sheetOpen, ui.SheetOverlay(ui.SheetRight, widget.Text("Sheet content")).Title("Filters"))
			b.Present(drawerOpen, ui.DrawerOverlay(ui.DrawerBottom, widget.Text("Drawer content")).Title("Actions"))
			return ui.Button("Page", nil)
		})
	}, ggui.Sz(600, 400))
	defer p.Close()
	p.Frame()

	// 1. ModalOverlay: scrim click dismisses.
	modalOpen.Set(true)
	p.Frame()
	if _, ok := p.FindText("Modal body"); !ok {
		t.Fatal("ModalOverlay not rendered")
	}
	p.Click(ggui.Pt(5, 5)) // scrim
	p.Frame()
	if ggui.Untrack(modalOpen.Get) {
		t.Fatal("ModalOverlay should dismiss on scrim click")
	}

	// 2. AlertOverlay: scrim click does NOT dismiss, Confirm button runs fn and closes.
	alertOpen.Set(true)
	p.Frame()
	if _, ok := p.FindText("Delete item?"); !ok {
		t.Fatal("AlertOverlay not rendered")
	}
	p.Click(ggui.Pt(5, 5)) // scrim
	p.Frame()
	if !ggui.Untrack(alertOpen.Get) {
		t.Fatal("AlertOverlay must NOT dismiss on scrim click")
	}
	p.Tap("Delete")
	p.Frame()
	if !confirmed || ggui.Untrack(alertOpen.Get) {
		t.Fatalf("AlertOverlay Confirm: confirmed=%v open=%v, want true/false", confirmed, ggui.Untrack(alertOpen.Get))
	}

	// 3. SheetOverlay: LayerSheet, Esc dismisses.
	if spec := ui.SheetOverlay(ui.SheetRight, widget.Text("x")).OverlaySpec(); spec.Layer != ggui.LayerSheet || !spec.Modal || !spec.TrapFocus || !spec.DismissOnEsc || !spec.DismissOnScrim {
		t.Fatalf("unexpected SheetOverlay spec: %+v", spec)
	}
	sheetOpen.Set(true)
	p.Frame()
	if _, ok := p.FindText("Sheet content"); !ok {
		t.Fatal("SheetOverlay not rendered")
	}
	p.Key("escape")
	p.Frame()
	if ggui.Untrack(sheetOpen.Get) {
		t.Fatal("SheetOverlay should dismiss on Escape")
	}

	// 4. DrawerOverlay: LayerSheet, scrim click dismisses.
	if spec := ui.DrawerOverlay(ui.DrawerBottom, widget.Text("x")).OverlaySpec(); spec.Layer != ggui.LayerSheet || !spec.Modal || !spec.TrapFocus || !spec.DismissOnEsc || !spec.DismissOnScrim {
		t.Fatalf("unexpected DrawerOverlay spec: %+v", spec)
	}
	drawerOpen.Set(true)
	p.Frame()
	if _, ok := p.FindText("Drawer content"); !ok {
		t.Fatal("DrawerOverlay not rendered")
	}
	p.Click(ggui.Pt(5, 5)) // scrim above bottom drawer
	p.Frame()
	if ggui.Untrack(drawerOpen.Get) {
		t.Fatal("DrawerOverlay should dismiss on scrim click")
	}
}

func TestPhase3TooltipPreservesHoverStateAcrossTriggerRectShift(t *testing.T) {
	t.Parallel()

	offsetY := ggui.State(0.0)
	p := ggui.ProbeBuilder(func() ggui.Widget {
		return ggui.View(offsetY, func(y float64) ggui.Widget {
			trigger := widget.EmptyBox().Size(100, 60)
			tip := ui.Tooltip(trigger, "Persistent tip").Delay(400 * time.Millisecond)
			return widget.Box(tip).Padding(ggui.EdgeInsets{Top: y})
		})
	}, ggui.Sz(300, 300))
	defer p.Close()
	p.Advance(0)

	// Start hovering at (50, 40), which is inside [0..60] AND inside shifted [20..80].
	p.Move(ggui.Pt(50, 40))
	p.Advance(250 * time.Millisecond)
	if _, ok := p.FindText("Persistent tip"); ok {
		t.Fatal("tooltip opened too early (before 400ms delay)")
	}

	// Shift trigger rect down by 20px (e.g. scroll/layout shift) while pointer stays at (50, 40).
	offsetY.Set(20)
	p.Frame()

	// Advance only 200ms more (total 450ms >= 400ms). If state were keyed by Rect,
	// the timer would have reset at the shift and 200ms would NOT be enough to open!
	p.Advance(200 * time.Millisecond)
	if _, ok := p.FindText("Persistent tip"); !ok {
		t.Fatal("tooltip lost hover timer state when trigger rect moved")
	}
}

func TestPhase3HoverCardPreservesOpenStateAcrossTriggerRectShift(t *testing.T) {
	t.Parallel()

	offsetY := ggui.State(0.0)
	p := ggui.ProbeBuilder(func() ggui.Widget {
		return ggui.View(offsetY, func(y float64) ggui.Widget {
			anchor := widget.Box(widget.Text("@ada")).Size(100, 60)
			card := ui.HoverCard(anchor, widget.Text("Ada Lovelace")).Delay(300 * time.Millisecond)
			return widget.Box(card).Padding(ggui.EdgeInsets{Top: y})
		})
	}, ggui.Sz(400, 300))
	defer p.Close()
	p.Advance(0)

	// Hover for 350ms to open the hover card.
	p.Move(ggui.Pt(50, 40))
	p.Advance(350 * time.Millisecond)
	if _, ok := p.FindText("Ada Lovelace"); !ok {
		t.Fatal("HoverCard did not open after delay")
	}

	// Shift anchor rect down by 20px while pointer remains at (50, 40) inside the shifted anchor.
	offsetY.Set(20)
	p.Frame()
	if _, ok := p.FindText("Ada Lovelace"); !ok {
		t.Fatal("HoverCard dropped open state when trigger rect shifted")
	}
}

func TestPhase3PopoverPreservesOpenStateAcrossTriggerRectShift(t *testing.T) {
	t.Parallel()

	offsetY := ggui.State(0.0)
	p := ggui.ProbeBuilder(func() ggui.Widget {
		return ggui.View(offsetY, func(y float64) ggui.Widget {
			pop := ui.Popover("Options", widget.Text("Popover body"))
			return widget.Box(pop).Padding(ggui.EdgeInsets{Top: y})
		})
	}, ggui.Sz(400, 300))
	defer p.Close()

	p.Tap("Options")
	p.Frame()
	if _, ok := p.FindText("Popover body"); !ok {
		t.Fatal("Popover did not open")
	}

	// Shift trigger rect and rebuild inside View -> Popover stays open by mount identity!
	offsetY.Set(30)
	p.Frame()
	if _, ok := p.FindText("Popover body"); !ok {
		t.Fatal("Popover dropped open state when trigger rect shifted")
	}
}
