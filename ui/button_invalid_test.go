package ui

import (
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// shadcn's button and toggle take aria-invalid, eased as the rest of a
// transition-all control is: Invalid and BindInvalid, as the other
// controls have them.
func TestButtonAndToggleInvalid(t *testing.T) {
	t.Parallel()
	bad := ggui.State(false)
	b := Button("Pick a date", nil).Outline().BindInvalid(bad)
	g := Toggle(ggui.State(false), "Bold").Outline().Invalid(true)
	var button, toggle float64
	root := widget.Column(
		watched(b, &b.inter, buttonInvalidSlot, &button),
		watched(g, &g.btn.inter, buttonInvalidSlot, &toggle),
	).Gap(12).Align(widget.AlignStart)
	p := ggui.NewProbe(root, ggui.Sz(240, 120))
	defer p.Close()
	th := theme.Default()
	p.Advance(0)
	p.Advance(time.Second)
	p.Advance(0)
	if button > 0 {
		t.Fatalf("a valid button has its invalid state at %v", button)
	}
	if toggle != 1 {
		t.Fatalf("an invalid toggle has its invalid state at %v, want 1", toggle)
	}
	reactive.Set(bad, true)
	p.Advance(0)
	p.Advance(th.MotionFast / 2)
	if button <= 0 || button >= 1 {
		t.Fatalf("the invalid state is at %v half way through MotionFast, want between 0 and 1", button)
	}
	p.Advance(time.Second)
	p.Advance(0)
	if button != 1 {
		t.Fatalf("the invalid state settled at %v, want 1", button)
	}
	reactive.Set(bad, false)
	p.Advance(0)
	p.Advance(time.Second)
	p.Advance(0)
	if button != 0 {
		t.Fatalf("the invalid state stayed at %v once the button was valid again", button)
	}
	// Static Invalid(true) on a mounted button also marks dirty and updates.
	b.Invalid(true)
	p.Advance(0)
	p.Advance(time.Second)
	p.Advance(0)
	if button != 1 {
		t.Fatalf("after static Invalid(true) on mounted button, invalid state = %v, want 1", button)
	}
}
