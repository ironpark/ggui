package chat_test

import (
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/chat"
	"github.com/ironpark/ggui/widget"
)

func TestMessageScrollerBinarySearchAndVisibility(t *testing.T) {
	t.Parallel()
	entries := makeMessages(200)
	src := ggui.State(entries)
	var lastVis chat.TranscriptVisibility
	sc := chat.MessageScroller(src).Height(200).Opening(chat.ScrollStart).Animation(0).OnVisibility(func(v chat.TranscriptVisibility) {
		lastVis = v
	})
	p := ggui.NewWindowProbe(func() ggui.Widget { return sc }, ggui.Sz(400, 200))
	defer p.Close()
	p.Step(0)

	if len(lastVis.VisibleMessageIDs) == 0 || lastVis.VisibleMessageIDs[0] != "m-0" {
		t.Fatalf("initial visible IDs = %v, want m-0 first", lastVis.VisibleMessageIDs)
	}
	if lastVis.CurrentAnchorID != "m-0" {
		t.Fatalf("initial anchor = %q, want m-0", lastVis.CurrentAnchorID)
	}

	sc.ScrollToMessage("m-100", chat.ScrollAlignStart)
	p.Step(0)
	pos := sc.Save()
	if pos.MessageID != "m-100" {
		t.Fatalf("Save().MessageID = %q, want m-100", pos.MessageID)
	}
	if lastVis.CurrentAnchorID != "m-100" {
		t.Fatalf("anchor after scroll to m-100 = %q, want m-100", lastVis.CurrentAnchorID)
	}
}

func TestTraceMemoizationUpdatesOnStepsAndStringsChange(t *testing.T) {
	t.Parallel()
	steps := ggui.State([]chat.TraceStep{
		{ID: "s1", Title: "Plan", Status: chat.TraceRunning, Details: widget.Text("detail")},
	})
	words := ggui.State(ui.DefaultStrings())
	tr := chat.Trace().BindSteps(steps)
	p := ggui.NewProbe(ui.BindStrings(words, tr), ggui.Sz(400, 300))
	defer p.Close()
	p.Frame()

	if _, ok := p.Semantics().Find(ggui.RoleStatus, "Plan: running"); !ok {
		t.Fatalf("expected initial status 'Plan: running':\n%s", p.Semantics())
	}
	// Changing localized strings must invalidate trace row memoization.
	custom := ui.DefaultStrings()
	custom.TraceStatusRunning = "working"
	ggui.RunAction(ggui.SetTo(words, custom))
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleStatus, "Plan: working"); !ok {
		t.Fatalf("expected updated localized status 'Plan: working':\n%s", p.Semantics())
	}
	// Updating reactive steps must invalidate trace row memoization.
	ggui.RunAction(ggui.SetTo(steps, []chat.TraceStep{
		{ID: "s1", Title: "Done", Status: chat.TraceCompleted, Details: widget.Text("detail")},
	}))
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleStatus, "Done: completed"); !ok {
		t.Fatalf("expected updated step status 'Done: completed':\n%s", p.Semantics())
	}
}
