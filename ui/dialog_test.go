package ui_test

import (
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

func countPaints(child ggui.Widget, count *int) ggui.Widget {
	return ggui.FromFuncs(child.Layout, func(dst *ggui.Canvas, r ggui.Rect) {
		*count++
		dst.Paint(child, r)
	})
}

func TestInlineDialogPreservesFocusAndExitMotionAcrossRebuilds(t *testing.T) {
	t.Parallel()
	open := ggui.State(true)
	rev := ggui.State(0)
	text := ggui.State("")
	paints := 0

	p := ggui.ProbeBuilder(func() ggui.Widget {
		return ggui.Reactive(func() ggui.Widget {
			_ = rev.Get()
			return widget.Column(
				widget.Text("page"),
				ui.Dialog(open, countPaints(ui.TextField(text).Name("Input"), &paints)).Name("InlineDlg"),
			)
		})
	}, ggui.Sz(480, 320))
	defer p.Close()
	p.Frame()
	p.Advance(time.Second)

	field, ok := p.Semantics().Find(ggui.RoleTextField, "Input")
	if !ok {
		t.Fatal("dialog TextField not found")
	}
	p.Click(field.Rect.Center())
	p.Text("hi")

	// Rebuild the enclosing Reactive block while the dialog is open: focus and
	// the FocusTrap must survive without hoisting the DialogWidget.
	rev.Set(1)
	p.Frame()
	p.Text("!")
	if got := ggui.Untrack(text.Get); got != "hi!" {
		t.Fatalf("text = %q after rebuild while open, want %q", got, "hi!")
	}

	// Closing and rebuilding in the same pass must still play the exit animation
	// (panel still paints mid-exit) instead of vanishing instantaneously.
	open.Set(false)
	rev.Set(2)
	p.Frame()
	paints = 0
	p.Advance(30 * time.Millisecond)
	if paints == 0 {
		t.Fatal("inline Dialog lost its exit animation across rebuild")
	}
	p.Advance(time.Second)
	paints = 0
	p.Frame()
	if paints != 0 {
		t.Fatalf("inline Dialog still painted (%d times) after exit animation completed", paints)
	}
	if _, ok := p.Semantics().Find(ggui.RoleDialog, "InlineDlg"); ok {
		t.Fatal("inline Dialog stayed visible after exit animation completed")
	}
}
