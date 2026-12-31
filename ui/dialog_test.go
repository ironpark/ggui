package ui_test

import (
	"image/color"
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

func TestDialogReopenWithViewBodyUpdatesLiveWithoutLeaks(t *testing.T) {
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

type dialogTestEnvColor struct {
	key      ggui.EnvKey[color.Color]
	fallback color.Color
}

func (c dialogTestEnvColor) RGBA() (uint32, uint32, uint32, uint32) {
	if c.fallback == nil {
		return 0, 0, 0, 0
	}
	return c.fallback.RGBA()
}

func (c dialogTestEnvColor) Resolve(env ggui.Env) color.Color {
	if v, ok := env.Get(c.key); ok && v != nil {
		return v
	}
	return c.fallback
}

func TestDialogCustomHeaderReplacesTitleBandAndKeepsAccessibleName(t *testing.T) {
	t.Parallel()
	open := ggui.State(true)
	dlg := ui.Dialog("Confirm delete", widget.Text("Body copy")).
		Description("Default description").
		Header(widget.Text("Custom banner"))

	p := ggui.NewProbe(presentOverlay(open, dlg), ggui.Sz(480, 320))
	defer p.Close()
	p.Frame()

	// Custom header replaces the default title and description band visually.
	if _, ok := p.FindText("Custom banner"); !ok {
		t.Fatalf("custom header text missing:\n%s", p.Semantics())
	}
	if _, ok := p.Semantics().Find(ggui.RoleHeading, "Confirm delete"); ok {
		t.Fatalf("default title heading should not be rendered when Header is set:\n%s", p.Semantics())
	}
	if _, ok := p.Semantics().Find(ggui.RoleText, "Confirm delete"); ok {
		t.Fatalf("default title text should not be rendered when Header is set:\n%s", p.Semantics())
	}
	if _, ok := p.FindText("Default description"); ok {
		t.Fatalf("default description should not be rendered when Header is set:\n%s", p.Semantics())
	}
	// Title still serves as the fallback accessible RoleDialog name.
	if _, ok := p.Semantics().Find(ggui.RoleDialog, "Confirm delete"); !ok {
		t.Fatalf("RoleDialog fallback accessible name missing:\n%s", p.Semantics())
	}
	// Close button remains shown by default and closes the dialog on click.
	closeBtn, ok := p.Semantics().Find(ggui.RoleButton, "Close")
	if !ok {
		t.Fatalf("close button missing with custom Header:\n%s", p.Semantics())
	}
	p.Click(closeBtn.Rect.Center())
	p.Frame()
	if reactive.Peek(open) {
		t.Fatal("clicking close button did not dismiss dialog with custom Header")
	}
	p.AssertCleanClose(t)
}

func TestDialogHeaderNameOverrideCloseButtonFalseAndNilFallback(t *testing.T) {
	t.Parallel()
	open := ggui.State(true)
	dlg := ui.Dialog("Fallback title", widget.Text("Body")).
		Name("Explicit name").
		Header(widget.Text("Custom")).
		CloseButton(false)

	p := ggui.NewProbe(presentOverlay(open, dlg), ggui.Sz(480, 320))
	defer p.Close()
	p.Frame()

	if _, ok := p.Semantics().Find(ggui.RoleDialog, "Explicit name"); !ok {
		t.Fatalf("explicit RoleDialog Name missing:\n%s", p.Semantics())
	}
	if _, ok := p.Semantics().Find(ggui.RoleButton, "Close"); ok {
		t.Fatalf("close button should be hidden when CloseButton(false) is set:\n%s", p.Semantics())
	}
	p.AssertCleanClose(t)

	// Passing Header(nil) restores the default title and description band.
	open2 := ggui.State(true)
	dlg2 := ui.Dialog("Restored title", widget.Text("Body")).
		Description("Restored description").
		Header(widget.Text("Temporary")).
		Header(nil)
	p2 := ggui.NewProbe(presentOverlay(open2, dlg2), ggui.Sz(480, 320))
	defer p2.Close()
	p2.Frame()
	if _, ok := p2.FindText("Restored title"); !ok {
		t.Fatalf("Header(nil) did not restore title:\n%s", p2.Semantics())
	}
	if _, ok := p2.FindText("Restored description"); !ok {
		t.Fatalf("Header(nil) did not restore description:\n%s", p2.Semantics())
	}
	p2.AssertCleanClose(t)
}

func TestDialogScrimDismissibleAndEnvColor(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name        string
		scrim       color.Color
		dismissible bool
		wantOpen    bool
	}{
		{"nil scrim dismissible", nil, true, false},
		{"nil scrim non-dismissible", nil, false, true},
		{"transparent scrim dismissible", color.Transparent, true, false},
		{"custom scrim dismissible", color.NRGBA{10, 20, 30, 128}, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			open := ggui.State(true)
			dlg := ui.Dialog("Scrim test", widget.Text("Body")).
				Scrim(tc.scrim).
				Dismissible(tc.dismissible)
			p := ggui.NewProbe(presentOverlay(open, dlg), ggui.Sz(480, 320)).Strict()
			defer p.Close()
			p.Frame()
			p.Click(ggui.Pt(4, 4))
			p.Frame()
			if got := reactive.Peek(open); got != tc.wantOpen {
				t.Fatalf("open after scrim click = %v, want %v", got, tc.wantOpen)
			}
			p.AssertCleanClose(t)
		})
	}

	t.Run("EnvColor scrim resolves cleanly in Probe.Strict", func(t *testing.T) {
		t.Parallel()
		key := ggui.NewEnvKey[color.Color]("ui-dialog-test-scrim")
		dyn := dialogTestEnvColor{key: key, fallback: color.NRGBA{0, 0, 0, 128}}
		col := ggui.State[color.Color](color.NRGBA{10, 20, 30, 200})
		open := ggui.State(true)
		p := ggui.NewProbe(ggui.WithEnv(func(e ggui.Env) ggui.Env {
			return e.With(key, reactive.Get(col))
		}, presentOverlay(open, ui.Dialog("Env", widget.Text("Body")).Scrim(dyn))), ggui.Sz(480, 320)).Strict()
		defer p.Close()
		p.Frame()
		reactive.Set(col, color.Color(color.NRGBA{40, 50, 60, 200}))
		p.Frame()
		p.AssertCleanClose(t)
	})
}
