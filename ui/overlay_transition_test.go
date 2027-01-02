package ui_test

import (
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/transition"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

func TestDialogAnimatedDismissAndReopen(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	defer ggui.SetClock(func() time.Time { return now })()

	open := ggui.State(true)
	dismissed, cleanups, taps := 0, 0, 0
	dlg := ui.Dialog("Confirm", ggui.Component(func(b ggui.Build) ggui.Widget {
		b.OnCleanup(func() { cleanups++ })
		return ui.Button("Action", func(ggui.UI) { taps++ })
	})).Animated().OnDismiss(func() { dismissed++ })

	p := ggui.NewProbe(presentOverlay(open, dlg), ggui.Sz(480, 320))
	defer p.Close()
	p.Frame()
	now = now.Add(250 * time.Millisecond)
	p.Frame()

	btn := find(t, p, ggui.RoleButton, "Action").Rect.Center()
	p.Click(btn)
	if taps != 1 {
		t.Fatalf("live dialog button taps = %d, want 1", taps)
	}

	// Dismiss via Escape: OnDismiss runs immediately, cleanup waits for exit.
	p.Key("escape")
	p.Frame()
	if reactive.Peek(open) || dismissed != 1 || cleanups != 0 {
		t.Fatalf("just dismissed: open=%v dismissed=%d cleanups=%d, want false/1/0",
			reactive.Peek(open), dismissed, cleanups)
	}

	// Mid-leave: button must be inert.
	now = now.Add(60 * time.Millisecond)
	p.Click(btn)
	if taps != 1 || cleanups != 0 {
		t.Fatalf("mid-leave: taps=%d cleanups=%d, want 1/0", taps, cleanups)
	}

	// Finish leave (140ms default exit).
	now = now.Add(100 * time.Millisecond)
	p.Frame()
	if cleanups != 1 {
		t.Fatalf("after exit finished: cleanups=%d, want 1", cleanups)
	}
}

func TestAlertDialogAnimatedConfirmAndCancelReopen(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	defer ggui.SetClock(func() time.Time { return now })()

	open := ggui.State(true)
	confirms, cancels := 0, 0
	alert := ui.AlertDialog("Delete?", "Cannot undo.").
		Confirm("Delete", func(ggui.UI) { confirms++ }).
		OnCancel(func(ggui.UI) { cancels++ }).
		Animated()

	p := ggui.NewProbe(presentOverlay(open, alert), ggui.Sz(480, 320))
	defer p.Close()
	p.Frame()
	now = now.Add(250 * time.Millisecond)
	p.Frame()

	// Click Delete -> confirms once, no cancel, starts leaving.
	p.Tap("Delete")
	p.Frame()
	if reactive.Peek(open) || confirms != 1 || cancels != 0 {
		t.Fatalf("after confirm: open=%v confirms=%d cancels=%d, want false/1/0",
			reactive.Peek(open), confirms, cancels)
	}

	// Reopen mid-leave, then cancel via Escape -> answered must reset so onCancel runs!
	p.Do(ggui.SetTo(open, true))
	p.Frame()
	p.Key("escape")
	p.Frame()
	if cancels != 1 {
		t.Fatalf("escape after reopen mid-leave: cancels=%d, want 1", cancels)
	}
	now = now.Add(200 * time.Millisecond)
	p.Frame()
}

func TestSheetAndDrawerAnimatedTransitionsAndReducedMotion(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	defer ggui.SetClock(func() time.Time { return now })()

	open := ggui.State(true)
	cleanups := 0
	sh := ui.Sheet(ui.SheetRight, ggui.Component(func(b ggui.Build) ggui.Widget {
		b.OnCleanup(func() { cleanups++ })
		return widget.Text("Filters")
	})).Extent(200).Animated()

	p := ggui.NewProbe(presentOverlay(open, sh), ggui.Sz(400, 300))
	defer p.Close()
	p.Frame()
	now = now.Add(300 * time.Millisecond)
	p.Frame()

	p.Do(ggui.SetTo(open, false))
	p.Frame()
	now = now.Add(100 * time.Millisecond)
	p.Frame()
	if cleanups != 0 {
		t.Fatalf("sheet disposed mid-slide: cleanups=%d, want 0", cleanups)
	}
	now = now.Add(150 * time.Millisecond)
	p.Frame()
	if cleanups != 1 {
		t.Fatalf("sheet did not dispose after slide: cleanups=%d, want 1", cleanups)
	}

	// Drawer under ReducedMotion disposes synchronously.
	openDr := ggui.State(true)
	drClean := 0
	dr := ui.Drawer(ui.DrawerBottom, ggui.Component(func(b ggui.Build) ggui.Widget {
		b.OnCleanup(func() { drClean++ })
		return widget.Text("Details")
	})).Extent(180).Animated()
	pRM := ggui.NewProbe(presentOverlay(openDr, dr), ggui.Sz(400, 300)).SetReducedMotion(true)
	defer pRM.Close()
	pRM.Frame()
	pRM.Do(ggui.SetTo(openDr, false))
	pRM.Frame()
	if drClean != 1 {
		t.Fatalf("drawer under ReducedMotion should dispose immediately: cleanups=%d", drClean)
	}
}

func TestToastAnimatedStackSlotReservationAndUpdate(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	defer ggui.SetClock(func() time.Time { return now })()

	var h1 ui.ToastHandle
	p := ggui.NewProbe(widget.EmptyBox().Size(480, 320), ggui.Sz(480, 320))
	defer p.Close()
	p.Frame()

	p.Do(func(u ggui.UI) {
		h1 = ui.Toast("Uploading", "0%").Loading().Animated().Show(u)
	})
	p.Frame()
	now = now.Add(250 * time.Millisecond)
	p.Frame()

	// In-place Update keeps the toast active.
	p.Do(func(u ggui.UI) {
		if !h1.Update(u, ui.Toast("Uploaded", "Done").Success().Animated()) {
			t.Errorf("ToastHandle.Update returned false")
		}
	})
	p.Frame()
	firstRect := sem(t, p, ggui.RoleStatus, "Uploaded")

	// Dismiss first toast into fade-out and show a second toast: second must
	// stack above the leaving toast's reserved slot rather than overlapping it.
	p.Do(func(u ggui.UI) {
		h1.Dismiss()
		ui.Toast("Second", "Stacked").Animated().Show(u)
	})
	p.Frame()
	now = now.Add(50 * time.Millisecond)
	p.Frame()
	secondRect := sem(t, p, ggui.RoleStatus, "Second")
	if secondRect.Origin.Y >= firstRect.Origin.Y-10 {
		t.Fatalf("second toast overlapped leaving first toast: first=%v second=%v", firstRect, secondRect)
	}

	// Once first finishes fading out (150ms), second settles down to slot 0.
	now = now.Add(150 * time.Millisecond)
	p.Frame()
	settledRect := sem(t, p, ggui.RoleStatus, "Second")
	if settledRect.Origin.Y <= secondRect.Origin.Y {
		t.Fatalf("second toast did not settle after first finished: before=%v settled=%v", secondRect, settledRect)
	}
}

func TestPopoverDeclarativeTransitions(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	defer ggui.SetClock(func() time.Time { return now })()

	pop := ui.Popover("Menu", widget.Text("Body")).
		In(transition.Fade(100 * time.Millisecond).WithEasing(ggui.EaseLinear)).
		Out(transition.Slide(0, 20, 200*time.Millisecond).WithEasing(ggui.EaseLinear))
	p := ggui.NewProbe(widget.Align(pop).At(0, 0), ggui.Sz(320, 240))
	defer p.Close()
	p.Frame()

	p.Tap("Menu")
	p.Frame()
	if !pop.IsOpen() {
		t.Fatal("popover did not open")
	}
	now = now.Add(120 * time.Millisecond)
	p.Frame()
	if _, ok := p.FindText("Body"); !ok {
		t.Fatal("popover body missing while open")
	}

	// Close and advance past 200ms Out duration.
	pop.Hide()
	p.Frame()
	now = now.Add(100 * time.Millisecond)
	p.Frame()
	if pop.IsOpen() {
		t.Fatal("popover still reports open while closing")
	}
	now = now.Add(150 * time.Millisecond)
	p.Frame()
}
