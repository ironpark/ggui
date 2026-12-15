package ui_test

import (
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

// presentOverlay mounts o onto the active OverlayHost while open is true,
// rendering child (or ggui.Empty() when nil) in the tree.
func presentOverlay(open ggui.Binding[bool], o ggui.Overlay, child ...ggui.Widget) ggui.Widget {
	return ggui.Component(func(b ggui.Build) ggui.Widget {
		b.Present(open, o)
		if len(child) == 1 && child[0] != nil {
			return child[0]
		}
		if len(child) > 1 {
			return widget.Column(child...)
		}
		return ggui.Empty()
	})
}

func TestDialogPreservesFocusAcrossParentRebuilds(t *testing.T) {
	t.Parallel()
	open := ggui.State(true)
	rev := ggui.State(0)
	text := ggui.State("")

	p := ggui.ProbeBuilder(func() ggui.Widget {
		return ggui.Component(func(b ggui.Build) ggui.Widget {
			b.Present(open, ui.Dialog("", ui.TextField(text).Name("Input")).Name("InlineDlg"))
			return ggui.Reactive(func() ggui.Widget {
				_ = reactive.Get(rev)
				return widget.Text("page")
			})
		})
	}, ggui.Sz(480, 320))
	defer p.Close()
	p.Frame()

	field, ok := p.Semantics().Find(ggui.RoleTextField, "Input")
	if !ok {
		t.Fatal("dialog TextField not found")
	}
	p.Click(field.Rect.Center())
	p.Text("hi")

	// Rebuild the page subtree while the dialog is open: focus and the
	// FocusTrap must survive untouched on the OverlayHost.
	reactive.Set(rev, 1)
	p.Frame()
	p.Text("!")
	if got := reactive.Peek(text); got != "hi!" {
		t.Fatalf("text = %q after rebuild while open, want %q", got, "hi!")
	}

	reactive.Set(open, false)
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleDialog, "InlineDlg"); ok {
		t.Fatal("Dialog stayed visible after open became false")
	}
}

func TestStage24DialogReopenWithViewBodyUpdatesLiveWithoutLeaks(t *testing.T) {
	t.Parallel()
	open := ggui.State(false)
	count := ggui.State(0)

	p := ggui.NewProbe(ggui.Component(func(b ggui.Build) ggui.Widget {
		b.Present(open, ui.Dialog("Counter", ggui.View(count, func(n int) ggui.Widget {
			return widget.Textf("Count: %d", n)
		})))
		return ui.Button("Open", func(ggui.UI) { reactive.Set(open, true) })
	}), ggui.Sz(480, 320))
	defer p.Close()
	p.Frame()
	baseLive := p.LiveComputations()

	// Open -> Count: 0
	reactive.Set(open, true)
	p.Frame()
	if _, ok := p.FindText("Count: 0"); !ok {
		t.Fatalf("Count: 0 missing on first open:\n%s", p.Semantics())
	}

	// Close -> 0 leaked computations
	reactive.Set(open, false)
	p.Frame()
	if got := p.LiveComputations(); got != baseLive {
		t.Fatalf("LiveComputations after close = %d, want %d", got, baseLive)
	}

	// Mutate while closed -> Reopen -> Count: 1
	reactive.Set(count, 1)
	reactive.Set(open, true)
	p.Frame()
	if _, ok := p.FindText("Count: 1"); !ok {
		t.Fatalf("Count: 1 missing on reopen:\n%s", p.Semantics())
	}

	// Mutate while reopened -> Count: 2
	reactive.Set(count, 2)
	p.Frame()
	if _, ok := p.FindText("Count: 2"); !ok {
		t.Fatalf("Count: 2 missing after live update:\n%s", p.Semantics())
	}

	// Close -> 0 leaked computations
	reactive.Set(open, false)
	p.Frame()
	if got := p.LiveComputations(); got != baseLive {
		t.Fatalf("LiveComputations after second close = %d, want %d", got, baseLive)
	}
	p.AssertCleanClose(t)
}
