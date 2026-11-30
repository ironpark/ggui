package ui_test

import (
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	uitheme "github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

func TestVariantPatchComposesLazilyAndFollowsDerivedThemes(t *testing.T) {
	t.Parallel()
	base := uitheme.Default()
	patched := ui.ButtonPrimary.Patch(base, func(_ *uitheme.Theme, s *ui.ButtonStyle) {
		s.Shadow = true
	})
	patched = ui.ButtonPrimary.Patch(patched, func(_ *uitheme.Theme, s *ui.ButtonStyle) {
		s.Underline = true
	})
	got := ui.ButtonPrimary.Style(patched)
	if !got.Shadow {
		t.Fatal("first Patch (Shadow=true) was lost when second Patch ran")
	}
	if !got.Underline {
		t.Fatal("second Patch (Underline=true) did not apply")
	}
	// Original theme must be untouched.
	if orig := ui.ButtonPrimary.Style(base); orig.Shadow || orig.Underline {
		t.Fatalf("Patch mutated original theme: %+v", orig)
	}
	// Overriding theme colors after Patch must still flow into the patched style.
	recolored := patched.Clone()
	recolored.Primary = uitheme.Dark().Destructive
	if ui.ButtonPrimary.Style(recolored).Fill != recolored.Primary {
		t.Fatal("Patch froze colors at registration instead of evaluating against effective theme")
	}
}

func TestFieldAndLabelUnwrapBoxSizedInput(t *testing.T) {
	t.Parallel()
	email := ggui.State("")
	field := ui.Field("Email", widget.Box(ui.TextField(email)).Width(220))
	p := ggui.NewProbe(field, ggui.Sz(320, 120))
	defer p.Close()
	p.Frame()

	inputNode, ok := p.Semantics().Find(ggui.RoleTextField, "Email")
	if !ok {
		t.Fatalf("wrapped TextField did not inherit Field label; tree:\n%s", p.Semantics())
	}
	labelNode, ok := p.Semantics().Find(ggui.RoleText, "Email")
	if !ok {
		t.Fatal("Field label node not found")
	}
	// Clicking the label must focus the wrapped TextField.
	p.Click(labelNode.Rect.Center())
	p.Text("a@b.c")
	if got := ggui.Untrack(email.Get); got != "a@b.c" {
		t.Fatalf("email = %q after clicking label of Box-wrapped TextField, want %q (input rect %v)", got, "a@b.c", inputNode.Rect)
	}
}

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
					Media(countPaints(widget.Box().Size(16, 16), &paints)).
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

func TestInlineSheetPreservesMotionAcrossRebuilds(t *testing.T) {
	t.Parallel()
	open := ggui.State(true)
	rev := ggui.State(0)
	paints := 0

	p := ggui.ProbeBuilder(func() ggui.Widget {
		return ggui.Reactive(func() ggui.Widget {
			_ = rev.Get()
			return widget.Column(
				widget.Text("page"),
				ui.Sheet(open, countPaints(widget.Text("drawer body"), &paints)).Name("InlineSheet").Size(200),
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
		t.Fatal("inline Sheet lost its exit animation across rebuild")
	}
	p.Advance(time.Second)
	paints = 0
	p.Frame()
	if paints != 0 {
		t.Fatalf("inline Sheet still painted (%d times) after exit animation completed", paints)
	}
	if _, ok := p.Semantics().Find(ggui.RoleDialog, "InlineSheet"); ok {
		t.Fatal("inline Sheet stayed visible after exit animation completed")
	}
}

func TestInlineDatePickerPreservesBrowsedMonthAcrossClosedRebuild(t *testing.T) {
	t.Parallel()
	selected := ggui.State(time.Date(2026, time.March, 15, 0, 0, 0, 0, time.UTC))
	rev := ggui.State(0)

	p := ggui.ProbeBuilder(func() ggui.Widget {
		return ggui.Reactive(func() ggui.Widget {
			_ = rev.Get()
			return widget.Padding(ui.DatePicker(selected).Name("Due"), 16)
		})
	}, ggui.Sz(480, 420))
	defer p.Close()
	p.Frame()

	// Open the popup and step forward one month (March -> April 2026).
	trigger, ok := p.Semantics().Find(ggui.RoleButton, "Due")
	if !ok {
		t.Fatal("DatePicker trigger not found")
	}
	p.Click(trigger.Rect.Center())
	p.Advance(time.Second)
	nextBtn, ok := p.Semantics().Find(ggui.RoleButton, "Next month")
	if !ok {
		t.Fatalf("Next month button not found; tree:\n%s", p.Semantics())
	}
	p.Click(nextBtn.Rect.Center())
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleText, "April 2026"); !ok {
		t.Fatalf("expected April 2026 heading after clicking Next month; tree:\n%s", p.Semantics())
	}

	// Close the popup, rebuild the enclosing Reactive block while closed, then reopen.
	p.Type(ggui.Mods{}, ggui.KeyEscape)
	p.Advance(time.Second)
	rev.Set(1)
	p.Frame()

	trigger, _ = p.Semantics().Find(ggui.RoleButton, "Due")
	p.Click(trigger.Rect.Center())
	p.Advance(time.Second)
	if _, ok := p.Semantics().Find(ggui.RoleText, "April 2026"); !ok {
		t.Fatalf("rebuilt DatePicker lost browsed month April 2026 while closed; tree:\n%s", p.Semantics())
	}
}

func TestInlineOffcanvasSidebarPreservesCollapsedToggleAcrossRebuilds(t *testing.T) {
	t.Parallel()
	page := ggui.State("inbox")
	rev := ggui.State(0)
	var latest *ui.SidebarWidget

	p := ggui.ProbeBuilder(func() ggui.Widget {
		return ggui.Reactive(func() ggui.Widget {
			_ = rev.Get()
			latest = ui.Sidebar(page,
				ui.SidebarItem("inbox", "Inbox"),
				ui.SidebarItem("sent", "Sent"),
			).Collapsible(ui.SidebarCollapseOffcanvas)
			return widget.Row(latest, widget.Expanded(widget.Text("main"))).Stretch()
		})
	}, ggui.Sz(500, 300))
	defer p.Close()
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleTab, "Inbox"); !ok {
		t.Fatalf("sidebar should start expanded; tree:\n%s", p.Semantics())
	}

	// Collapse manually and let it hide completely (s.hidden == true).
	latest.Toggle()
	p.Frame()
	p.Advance(time.Second)
	if _, ok := p.Semantics().Find(ggui.RoleTab, "Inbox"); ok {
		t.Fatal("sidebar should be hidden after collapsing offcanvas")
	}

	// Rebuild while completely hidden: the new instance must adopt the collapsed state.
	rev.Set(1)
	p.Frame()
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleTab, "Inbox"); ok {
		t.Fatal("inline offcanvas Sidebar lost manual collapsed state across rebuild while hidden")
	}
}
