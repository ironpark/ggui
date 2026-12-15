package ui_test

import (
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

func TestAlertDialogPreservesButtonFocusAcrossPageRebuilds(t *testing.T) {
	t.Parallel()
	open := ggui.State(true)
	rev := ggui.State(0)
	confirmed := false

	p := ggui.ProbeBuilder(func() ggui.Widget {
		return ggui.Component(func(b ggui.Build) ggui.Widget {
			b.Present(open, ui.AlertDialog("Delete?", "Cannot be undone.").
				Confirm("Delete", func(ggui.UI) { confirmed = true }).
				Destructive())
			return ggui.Reactive(func() ggui.Widget {
				_ = reactive.Get(rev)
				return widget.Text("page")
			})
		})
	}, ggui.Sz(480, 320))
	defer p.Close()
	p.Frame()

	// Focus starts on Cancel (first button); Tab moves focus to Delete.
	p.Type(ggui.Mods{}, ggui.KeyTab)
	p.Frame()
	// Rebuild page while Delete is focused, then press Enter.
	reactive.Set(rev, 1)
	p.Frame()
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	if !confirmed {
		t.Fatal("AlertDialog lost focus on Delete button across page rebuild")
	}
}

func TestStage24AlertDialogEscCancelConfirmAndNoMidLayoutMutation(t *testing.T) {
	t.Parallel()
	open := ggui.State(true)
	var confirms, cancels, dismisses int

	p := ggui.ProbeBuilder(func() ggui.Widget {
		return ggui.Component(func(b ggui.Build) ggui.Widget {
			b.Present(open, ui.AlertDialog("Delete item?", "Cannot be undone.").
				Confirm("Delete", func(ggui.UI) { confirms++ }).
				OnCancel(func(ggui.UI) { cancels++ }).
				OnDismiss(func() { dismisses++ }).
				Destructive())
			return widget.Text("page")
		})
	}, ggui.Sz(480, 320))
	defer p.Close()
	p.Frame()

	// 1. Clicking scrim must NOT dismiss or fire OnCancel.
	p.Click(ggui.Pt(5, 5))
	p.Frame()
	if !reactive.Peek(open) || cancels != 0 || confirms != 0 || dismisses != 0 {
		t.Fatalf("scrim click affected alert: open=%v cancels=%d confirms=%d dismisses=%d",
			reactive.Peek(open), cancels, confirms, dismisses)
	}

	// 2. Pressing Escape must close and invoke OnCancel exactly once.
	p.Key("escape")
	p.Frame()
	if reactive.Peek(open) || cancels != 1 || confirms != 0 || dismisses != 1 {
		t.Fatalf("Esc: open=%v cancels=%d confirms=%d dismisses=%d, want false/1/0/1",
			reactive.Peek(open), cancels, confirms, dismisses)
	}

	// 3. Reopen and click Cancel button: OnCancel fires once (no double-fire).
	reactive.Set(open, true)
	p.Frame()
	p.Tap("Cancel")
	p.Frame()
	if reactive.Peek(open) || cancels != 2 || confirms != 0 || dismisses != 2 {
		t.Fatalf("Cancel click: open=%v cancels=%d confirms=%d dismisses=%d, want false/2/0/2",
			reactive.Peek(open), cancels, confirms, dismisses)
	}

	// 4. Reopen and click Confirm button: OnConfirm fires, OnCancel must NOT fire.
	reactive.Set(open, true)
	p.Frame()
	p.Tap("Delete")
	p.Frame()
	if reactive.Peek(open) || cancels != 2 || confirms != 1 || dismisses != 3 {
		t.Fatalf("Confirm click: open=%v cancels=%d confirms=%d dismisses=%d, want false/2/1/3",
			reactive.Peek(open), cancels, confirms, dismisses)
	}

	// 5. Reopen after Confirm and press Escape again: answered state reset, OnCancel fires.
	reactive.Set(open, true)
	p.Frame()
	p.Key("escape")
	p.Frame()
	if reactive.Peek(open) || cancels != 3 || confirms != 1 || dismisses != 4 {
		t.Fatalf("Esc after Confirm: open=%v cancels=%d confirms=%d dismisses=%d, want false/3/1/4",
			reactive.Peek(open), cancels, confirms, dismisses)
	}
}
