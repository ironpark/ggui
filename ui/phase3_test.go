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
	// Patch after Restyle(t, nil) must fall back to Base instead of panicking.
	nilRestyled := ui.ButtonPrimary.Restyle(base, nil)
	afterNil := ui.ButtonPrimary.Patch(nilRestyled, func(_ *uitheme.Theme, s *ui.ButtonStyle) {
		s.Shadow = true
	})
	if !ui.ButtonPrimary.Style(afterNil).Shadow {
		t.Fatal("Patch after Restyle(t, nil) did not fall back to Base")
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

	// Rebuild while completely hidden: the new instance must adopt the collapsed state
	// on the VERY FIRST frame (no 1-frame flash).
	rev.Set(1)
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleTab, "Inbox"); ok {
		t.Fatal("inline offcanvas Sidebar flashed expanded or lost collapsed state on rebuild")
	}
}

func TestInlineSidebarPreservesManualExpandFromCollapsedTrueAcrossRebuilds(t *testing.T) {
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
			).Collapsible(ui.SidebarCollapseOffcanvas).Collapsed(true)
			return widget.Row(latest, widget.Expanded(widget.Text("main"))).Stretch()
		})
	}, ggui.Sz(500, 300))
	defer p.Close()
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleTab, "Inbox"); ok {
		t.Fatal("sidebar configured Collapsed(true) should start hidden")
	}

	// Manually expand via Toggle, let it settle, then rebuild.
	latest.Toggle()
	p.Frame()
	p.Advance(time.Second)
	mainBefore, _ := p.Semantics().Find(ggui.RoleText, "main")
	if mainBefore.Rect.Origin.X < 200 {
		t.Fatalf("main text X = %v after Toggle(), want >= 200 (expanded sidebar)", mainBefore.Rect.Origin.X)
	}

	// Single frame after rebuild must NOT flash back to collapsed width!
	rev.Set(1)
	mainAfter, _ := p.Semantics().Find(ggui.RoleText, "main")
	if mainAfter.Rect.Origin.X != mainBefore.Rect.Origin.X {
		t.Fatalf("inline Sidebar flashed width on first rebuild frame: main X %v -> %v", mainBefore.Rect.Origin.X, mainAfter.Rect.Origin.X)
	}
	if _, ok := p.Semantics().Find(ggui.RoleTab, "Inbox"); !ok {
		t.Fatal("inline Sidebar lost manual expanded state across rebuild when configured Collapsed(true)")
	}
}

func TestUnownedDistinctSidebarsAtSameRectDoNotAdoptEachOther(t *testing.T) {
	t.Parallel()
	page := ggui.State("a")
	// Built outside any keyed builder owner: distinct instances must stay isolated.
	bar1 := ui.Sidebar(page, ui.SidebarItem("a", "Alpha"), ui.SidebarItem("b", "Beta"))
	bar2 := ui.Sidebar(page, ui.SidebarItem("a", "Alpha"), ui.SidebarItem("b", "Beta"))
	which := ggui.State(1)

	p := ggui.NewProbe(ggui.View(which, func(n int) ggui.Widget {
		if n == 1 {
			return bar1
		}
		return bar2
	}), ggui.Sz(300, 200))
	defer p.Close()
	p.Frame()
	alpha, ok := p.FindRole(ggui.RoleTab, "Alpha")
	if !ok {
		t.Fatal("Alpha tab not found")
	}
	p.Click(alpha.Center())
	p.Type(ggui.Mods{}, ggui.KeyEnd)
	p.Frame()

	// Swap to completely separate unowned bar2 at the same Rect.
	which.Set(2)
	p.Frame()
	// Pressing Enter should not activate Beta on bar2 because bar2 should not have
	// inherited bar1's focus or End highlight.
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	if got := ggui.Untrack(page.Get); got != "a" {
		t.Fatalf("unrelated Sidebar inherited focus/highlight and selected %q, want %q", got, "a")
	}
}

func TestKeyedDrawerReleaseWithoutDragFrameKeepsReleaseHeight(t *testing.T) {
	t.Parallel()
	open := ggui.State(true)
	var drawer *ui.SheetWidget

	p := ggui.ProbeBuilder(func() ggui.Widget {
		drawer = ui.Drawer(open, widget.Box().Size(300, 200)).Size(200).HandleBar(true).Key("d")
		return widget.Column(widget.Text("page"), drawer)
	}, ggui.Sz(400, 400))
	defer p.Close()
	p.Advance(0)
	p.Advance(time.Second)

	grip, ok := p.Semantics().Find(ggui.RoleSlider, "")
	if !ok {
		t.Fatal("drawer grip not found")
	}
	start := grip.Rect.Center()
	// Press then release 140px down (leaving 60px visible, below dismiss half=100)
	// with NO intermediate PointerDrag frame.
	p.Press(start)
	p.Release(ggui.Pt(start.X, start.Y+140))
	if ggui.Untrack(open.Get) {
		t.Fatal("drawer should close when released 140px below 200px top")
	}
	// First exit frame must start near y = 400 - 60 = 340, NOT jump back to y = 200.
	p.Advance(10 * time.Millisecond)
	if top := drawer.Rect().Origin.Y; top < 330 {
		t.Fatalf("drawer jumped back to y=%v on close after release without drag frame, want >= 330", top)
	}
}

func TestInlineDrawerPreservesActiveDragAndUncontrolledSnapAcrossRebuilds(t *testing.T) {
	t.Parallel()
	open := ggui.State(true)
	rev := ggui.State(0)

	p := ggui.ProbeBuilder(func() ggui.Widget {
		return ggui.Reactive(func() ggui.Widget {
			_ = rev.Get()
			return widget.Column(
				widget.Text("page"),
				ui.Drawer(open, widget.Text("body")).SnapPoints(80, 160).HandleBar(true),
			)
		})
	}, ggui.Sz(400, 400))
	defer p.Close()
	p.Advance(0)
	p.Advance(time.Second)

	// 1. Keyboard snap selection (80 -> 160) must survive parent rebuild.
	grip, ok := p.Semantics().Find(ggui.RoleSlider, "")
	if !ok {
		t.Fatal("drawer grip not found")
	}
	p.Click(grip.Rect.Center())
	p.Type(ggui.Mods{}, ggui.KeyArrowUp)
	p.Advance(time.Second)
	if n, _ := p.Semantics().Find(ggui.RoleSlider, ""); n.Now != 1 {
		t.Fatalf("snap index = %v before rebuild, want 1", n.Now)
	}
	rev.Set(1)
	p.Frame()
	p.Advance(time.Second)
	if n, _ := p.Semantics().Find(ggui.RoleSlider, ""); n.Now != 1 {
		t.Fatalf("uncontrolled drawer snap index reset to %v after rebuild, want 1", n.Now)
	}

	// 2. Active drag across rebuild must still honor release to dismiss.
	grip, _ = p.Semantics().Find(ggui.RoleSlider, "")
	start := grip.Rect.Center()
	p.Press(start)
	rev.Set(2)
	p.Frame()
	p.Release(ggui.Pt(start.X, start.Y+140))
	if ggui.Untrack(open.Get) {
		t.Fatal("drawer release after mid-drag rebuild was ignored")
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

func TestFieldCardUnwrapsBoxWrappedCheckbox(t *testing.T) {
	t.Parallel()
	accepted := ggui.State(false)
	card := ui.Field("Accept terms", widget.Box(ui.Checkbox(accepted, "")).Pad(2)).
		Help("Required to continue.").
		Card()

	p := ggui.NewProbe(card, ggui.Sz(320, 120))
	defer p.Close()
	p.Frame()

	title, ok := p.Semantics().Find(ggui.RoleText, "Accept terms")
	if !ok {
		t.Fatalf("FieldCard title not found; tree:\n%s", p.Semantics())
	}
	p.Click(title.Rect.Center())
	if !ggui.Untrack(accepted.Get) {
		t.Fatal("clicking FieldCard title did not toggle Box-wrapped Checkbox")
	}
}

func TestUnhashableKeyOnModalsAndControlsDoesNotPanic(t *testing.T) {
	t.Parallel()
	open := ggui.State(false)
	page := ggui.State("a")
	day := ggui.State(time.Date(2026, time.March, 15, 0, 0, 0, 0, time.UTC))
	badKey := []int{1}
	bgClicks, modalClicks := 0, 0

	p := ggui.ProbeBuilder(func() ggui.Widget {
		return widget.Column(
			ui.Button("Open BadKey", func() { bgClicks++; open.Set(true) }),
			ui.Dialog(open, ui.Button("Modal Confirm", func() { modalClicks++ })).CloseButton(false).Key(badKey),
			ui.Sheet(ggui.State(false), widget.Text("s")).Key(badKey),
			ui.Sidebar(page, ui.SidebarItem("a", "A")).Key(badKey),
			ui.DatePicker(day).Key(badKey),
		)
	}, ggui.Sz(400, 300))
	defer p.Close()
	p.Frame()
	btn, ok := p.Find("Open BadKey")
	if !ok {
		t.Fatal("Open BadKey button not found")
	}
	p.Click(btn.Center())
	p.Advance(time.Second)
	// Even with an unhashable user key, FocusTrap must still contain focus inside the dialog.
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	if modalClicks != 1 || bgClicks != 1 {
		t.Fatalf("unhashable-key modal FocusTrap leaked: modalClicks=%d bgClicks=%d, want 1, 1", modalClicks, bgClicks)
	}
}

func TestInlineFieldCardPressRebuildReleasePreservesClick(t *testing.T) {
	t.Parallel()
	on := ggui.State(false)
	rev := ggui.State(0)

	p := ggui.ProbeBuilder(func() ggui.Widget {
		return ggui.Reactive(func() ggui.Widget {
			_ = rev.Get()
			return ui.Field("Agree", ui.Switch(on, "")).Help("Terms").Card()
		})
	}, ggui.Sz(320, 120))
	defer p.Close()
	p.Frame()
	title, ok := p.Semantics().Find(ggui.RoleText, "Agree")
	if !ok {
		t.Fatal("FieldCard title not found")
	}
	p.Press(title.Rect.Center())
	rev.Set(1)
	p.Frame()
	p.Release(title.Rect.Center())
	if !ggui.Untrack(on.Get) {
		t.Fatal("Field.Card lost Press -> rebuild -> Release click (Layout AutoID drift)")
	}
}

func TestSidebarAndDatePickerExplicitKeyAlternatingInstancesAdoptEveryTime(t *testing.T) {
	t.Parallel()
	// 1. Alternating pre-built Sidebar instances A -> B -> A with shared explicit Key.
	page := ggui.State("inbox")
	which := ggui.State(0)
	barA := ui.Sidebar(page, ui.SidebarItem("inbox", "Inbox")).Key("shared-nav")
	barB := ui.Sidebar(page, ui.SidebarItem("inbox", "Inbox")).Key("shared-nav")

	p := ggui.NewProbe(ggui.View(which, func(n int) ggui.Widget {
		if n%2 == 0 {
			return barA
		}
		return barB
	}), ggui.Sz(400, 300))
	defer p.Close()
	p.Frame()
	barA.Toggle()
	p.Frame()
	p.Advance(time.Second)
	// Switch A -> B: B adopts collapsed state from A.
	which.Set(1)
	p.Frame()
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleTab, "Inbox"); ok {
		t.Fatal("barB did not adopt collapsed state from barA")
	}
	// Expand barB, then switch B -> A: A must adopt expanded state back from B.
	barB.Toggle()
	p.Frame()
	p.Advance(time.Second)
	which.Set(2)
	p.Frame()
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleTab, "Inbox"); !ok {
		t.Fatal("barA did not re-adopt expanded state from barB on second switch")
	}

	// 2. Alternating pre-built DatePicker instances A -> B -> A with shared explicit Key.
	sel := ggui.State(time.Date(2026, time.March, 15, 0, 0, 0, 0, time.UTC))
	whichDP := ggui.State(0)
	dpA := ui.DatePicker(sel).Name("Pick").Key("shared-dp")
	dpB := ui.DatePicker(sel).Name("Pick").Key("shared-dp")
	p2 := ggui.NewProbe(widget.Padding(ggui.View(whichDP, func(n int) ggui.Widget {
		if n%2 == 0 {
			return widget.Align(dpA).At(0, 0)
		}
		return widget.Align(dpB).At(0, 0)
	}), 16), ggui.Sz(480, 420))
	defer p2.Close()
	p2.Frame()
	// Browse A to April, close, switch to B, browse B to May, close, switch back to A.
	trig, _ := p2.Semantics().Find(ggui.RoleButton, "Pick")
	p2.Click(trig.Rect.Center())
	p2.Advance(time.Second)
	nextBtn, _ := p2.Semantics().Find(ggui.RoleButton, "Next month")
	p2.Click(nextBtn.Rect.Center())
	p2.Type(ggui.Mods{}, ggui.KeyEscape)
	p2.Advance(time.Second)

	whichDP.Set(1)
	p2.Frame()
	trig, _ = p2.Semantics().Find(ggui.RoleButton, "Pick")
	p2.Click(trig.Rect.Center())
	p2.Advance(time.Second)
	nextBtn, _ = p2.Semantics().Find(ggui.RoleButton, "Next month")
	p2.Click(nextBtn.Rect.Center())
	p2.Type(ggui.Mods{}, ggui.KeyEscape)
	p2.Advance(time.Second)

	whichDP.Set(2)
	p2.Frame()
	trig, _ = p2.Semantics().Find(ggui.RoleButton, "Pick")
	p2.Click(trig.Rect.Center())
	p2.Advance(time.Second)
	if _, ok := p2.Semantics().Find(ggui.RoleText, "May 2026"); !ok {
		t.Fatalf("dpA did not re-adopt May 2026 from dpB; tree:\n%s", p2.Semantics())
	}
}

func TestDrawerSnapPointResetInvalidatesAndWindowProbeAnimatesOverlayMotion(t *testing.T) {
	t.Parallel()
	// 1. Normal motion WindowProbe: Drawer overlay snapMotion must not be skipped.
	open := ggui.State(true)
	var d *ui.SheetWidget
	wp := ggui.NewWindowProbe(func() ggui.Widget {
		d = ui.Drawer(open, widget.Text("body")).SnapPoints(80, 160).HandleBar(true)
		return widget.Column(widget.Text("page"), d)
	}, ggui.Sz(400, 400))
	defer wp.Close()
	wp.Step(0)
	// Request semantics once so WindowProbe publishes its accessibility tree.
	_ = wp.Window().Semantics()
	for range 40 {
		wp.Step(25 * time.Millisecond)
	}
	grip, ok := wp.Window().Semantics().Find(ggui.RoleSlider, "")
	if !ok {
		t.Fatal("drawer grip not found in WindowProbe")
	}
	wp.Window().PerformAction(grip.ID, ggui.Action{Kind: ggui.ActionIncrement})
	for range 60 {
		wp.Step(16 * time.Millisecond)
	}
	if top := d.Rect().Origin.Y; top > 245 {
		t.Fatalf("WindowProbe drawer stuck at y=%v after ActionIncrement, want ~240 (400-160)", top)
	}

	// 2. ReducedMotion: explicit SnapPoint(0) after user picked 1 must invalidate and return to 80.
	open2 := ggui.State(true)
	var d2 *ui.SheetWidget
	wp2 := ggui.NewWindowProbe(func() ggui.Widget {
		d2 = ui.Drawer(open2, widget.Text("body")).SnapPoints(80, 160).HandleBar(true)
		return ggui.Provide(ggui.ReducedMotionKey, true, widget.Column(widget.Text("page"), d2))
	}, ggui.Sz(400, 400))
	defer wp2.Close()
	wp2.Step(0)
	_ = wp2.Window().Semantics()
	wp2.Step(16 * time.Millisecond)
	grip2, ok := wp2.Window().Semantics().Find(ggui.RoleSlider, "")
	if !ok {
		t.Fatal("drawer2 grip not found in WindowProbe")
	}
	wp2.Window().PerformAction(grip2.ID, ggui.Action{Kind: ggui.ActionIncrement})
	wp2.Step(16 * time.Millisecond)
	wp2.Step(16 * time.Millisecond)
	if top := d2.Rect().Origin.Y; top != 240 {
		t.Fatalf("before SnapPoint(0), y=%v, want 240", top)
	}
	wp2.Window().Post(func() { d2.SnapPoint(0) })
	wp2.Step(16 * time.Millisecond)
	wp2.Step(16 * time.Millisecond)
	if top := d2.Rect().Origin.Y; top != 320 {
		t.Fatalf("after SnapPoint(0), y=%v, want 320 (400-80)", top)
	}
}

func TestDialogAndSheetWithSameExplicitKeyKeepSeparateFocusTraps(t *testing.T) {
	t.Parallel()
	dlgOpen := ggui.State(true)
	sheetOpen := ggui.State(true)
	dlgClicks, sheetClicks := 0, 0

	p := ggui.ProbeBuilder(func() ggui.Widget {
		return widget.Column(
			ui.Dialog(dlgOpen, ui.Button("DlgBtn", func() { dlgClicks++ })).CloseButton(false).Key("same"),
			ui.Sheet(sheetOpen, ui.Button("SheetBtn", func() { sheetClicks++ })).CloseButton(false).Key("same"),
		)
	}, ggui.Sz(480, 320))
	defer p.Close()
	p.Advance(0)
	p.Advance(time.Second)

	// Sheet painted second is on top: Tab must stay inside Sheet, Enter activates SheetBtn only.
	p.Type(ggui.Mods{}, ggui.KeyTab)
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	if sheetClicks != 1 || dlgClicks != 0 {
		t.Fatalf("same-key Dialog and Sheet shared FocusTrap: sheet=%d dlg=%d, want 1, 0", sheetClicks, dlgClicks)
	}
}

func TestNestedModalEscapeRestoresOuterOpenerFocus(t *testing.T) {
	t.Parallel()
	outerOpen := ggui.State(false)
	innerOpen := ggui.State(false)
	var clicks []string

	p := ggui.ProbeBuilder(func() ggui.Widget {
		return widget.Column(
			ui.Button("Open Outer", func() {
				clicks = append(clicks, "page")
				outerOpen.Set(true)
			}),
			ui.Dialog(outerOpen, widget.Column(
				ui.Button("First", func() { clicks = append(clicks, "first") }),
				ui.Button("Open Inner", func() {
					clicks = append(clicks, "opener")
					innerOpen.Set(true)
				}),
			)).Name("Outer").CloseButton(false).Key("outer"),
			ui.Dialog(innerOpen, ui.Button("Inner Action", func() {
				clicks = append(clicks, "inner")
			})).Name("Inner").CloseButton(false).Key("inner"),
		)
	}, ggui.Sz(480, 320))
	defer p.Close()
	p.Advance(0)

	// Open outer modal from page button.
	openOuter, ok := p.Find("Open Outer")
	if !ok {
		t.Fatal("Open Outer button not found")
	}
	p.Click(openOuter.Center())
	p.Advance(time.Second)

	// Move focus inside outer modal to "Open Inner" (second button) and activate it.
	openInner, ok := p.Find("Open Inner")
	if !ok {
		t.Fatal("Open Inner button not found")
	}
	p.Click(openInner.Center())
	p.Advance(time.Second)

	// Escape closes inner modal: focus must return to "Open Inner", NOT "First".
	p.Type(ggui.Mods{}, ggui.KeyEscape)
	p.Advance(time.Second)
	clicks = nil
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	if len(clicks) != 1 || clicks[0] != "opener" {
		t.Fatalf("after closing inner modal, Enter triggered %v, want [opener]", clicks)
	}

	// Closing inner again (reopened by Enter above), then closing outer must return focus to page button.
	p.Advance(time.Second)
	p.Type(ggui.Mods{}, ggui.KeyEscape)
	p.Advance(time.Second)
	p.Type(ggui.Mods{}, ggui.KeyEscape)
	p.Advance(time.Second)
	clicks = nil
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	if len(clicks) != 1 || clicks[0] != "page" {
		t.Fatalf("after closing outer modal, Enter triggered %v, want [page]", clicks)
	}
}
