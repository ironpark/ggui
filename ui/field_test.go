package ui_test

import (
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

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
	if got := reactive.Peek(email); got != "a@b.c" {
		t.Fatalf("email = %q after clicking label of Box-wrapped TextField, want %q (input rect %v)", got, "a@b.c", inputNode.Rect)
	}
}
