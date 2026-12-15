package ui_test

import (
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

func TestNoticeActionsAndKeyboard(t *testing.T) {
	t.Parallel()
	retries, creates := 0, 0
	p := ggui.ProbeBuilder(func() ggui.Widget {
		return widget.Column(
			ui.Alert("Upload failed", "Try again when connected.").Destructive().Action(ui.Button("Retry", func(ggui.UI) { retries++ })),
			ui.EmptyState("No files", "Create your first file.").Media(ui.Kbd("N")).Action(ui.Button("Create", func(ggui.UI) { creates++ })),
			ui.Skeleton(120, 16), ui.Spinner(),
		)
	}, ggui.Sz(320, 400))
	defer p.Close()
	p.Type(ggui.Mods{}, ggui.KeyTab)
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	if retries != 1 {
		t.Fatal("alert action is not keyboard reachable")
	}
	p.Type(ggui.Mods{}, ggui.KeyTab)
	p.Type(ggui.Mods{}, ggui.KeySpace)
	if creates != 1 {
		t.Fatal("empty-state action is not keyboard reachable")
	}
	p.Resize(ggui.Sz(160, 800))
	for _, label := range []string{"Retry", "Create"} {
		r := find(t, p, ggui.RoleButton, label).Rect
		if r.Origin.X < 0 || r.Origin.X+r.Size.W > 160 {
			t.Fatalf("%s overflows narrow panel: %+v", label, r)
		}
	}
	p.Tap("Retry")
	if retries != 2 {
		t.Fatal("alert pointer action failed")
	}
}
