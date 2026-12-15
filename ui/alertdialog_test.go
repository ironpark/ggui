package ui_test

import (
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

func TestInlineAlertDialogPreservesExitMotionAcrossRebuilds(t *testing.T) {
	t.Parallel()
	open := ggui.State(true)
	rev := ggui.State(0)
	paints := 0

	p := ggui.ProbeBuilder(func() ggui.Widget {
		return ggui.Reactive(func() ggui.Widget {
			_ = rev.Get()
			return widget.Column(
				widget.Text("page"),
				ui.AlertDialog(open, "Delete?", "Cannot be undone.").
					Media(countPaints(widget.EmptyBox().Size(16, 16), &paints)).
					Confirm("Delete", nil),
			)
		})
	}, ggui.Sz(480, 320))
	defer p.Close()
	p.Frame()
	p.Advance(time.Second)

	open.Set(false)
	rev.Set(1)
	p.Frame()
	paints = 0
	p.Advance(30 * time.Millisecond)
	if paints == 0 {
		t.Fatal("inline AlertDialog lost its exit animation across rebuild")
	}
	p.Advance(time.Second)
	paints = 0
	p.Frame()
	if paints != 0 {
		t.Fatalf("inline AlertDialog still painted (%d times) after exit animation completed", paints)
	}
}

func TestInlineAlertDialogPreservesButtonFocusAcrossRebuilds(t *testing.T) {
	t.Parallel()
	open := ggui.State(true)
	rev := ggui.State(0)
	confirmed := false

	p := ggui.ProbeBuilder(func() ggui.Widget {
		return ggui.Reactive(func() ggui.Widget {
			_ = rev.Get()
			return widget.Column(
				widget.Text("page"),
				ui.AlertDialog(open, "Delete?", "Cannot be undone.").
					Confirm("Delete", func() { confirmed = true }).
					Destructive(),
			)
		})
	}, ggui.Sz(480, 320))
	defer p.Close()
	p.Frame()
	p.Advance(time.Second)

	// Focus starts on Cancel (first button); Tab moves focus to Delete.
	p.Type(ggui.Mods{}, ggui.KeyTab)
	p.Frame()
	// Rebuild while Delete is focused, then press Enter.
	rev.Set(1)
	p.Frame()
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	if !confirmed {
		t.Fatal("inline AlertDialog lost focus on Delete button across rebuild")
	}
}
