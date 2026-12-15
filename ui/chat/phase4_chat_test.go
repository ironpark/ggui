package chat_test

import (
	"slices"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui/chat"
)

func TestPhase4QuestionnaireFluentSettersAndNilChecks(t *testing.T) {
	t.Parallel()

	// Entry builders create clean values without mutating originals.
	baseOpt := chat.NewQuestionOption("a", "Alpha")
	descOpt := baseOpt.WithDescription("First option").WithDisabled(true)
	if baseOpt.Description != "" || baseOpt.Disabled {
		t.Fatal("QuestionOption fluent setters mutated original value")
	}
	if descOpt.Value != "a" || descOpt.Label != "Alpha" || descOpt.Description != "First option" || !descOpt.Disabled {
		t.Fatalf("unexpected QuestionOption: %+v", descOpt)
	}

	q1 := chat.NewQuestion("step1", "Choose one").
		WithDescription("Pick a starter option").
		WithRequired(true).
		WithChoices(
			chat.NewQuestionOption("x", "Disabled").WithDisabled(true),
			chat.NewQuestionOption("go", "Go").WithDescription("Compiled"),
		).
		WithInput("Other", "Describe...")

	q2 := chat.NewQuestion("step2", "Choose extras").
		WithMultiple(true).
		WithChoices(
			chat.NewQuestionOption("tests", "Tests"),
			chat.NewQuestionOption("docs", "Docs"),
		).
		WithValidate(func(a chat.QuestionAnswer) string {
			if len(a.Values) == 0 && !a.Skipped {
				return "Pick at least one"
			}
			return ""
		})

	answers := ggui.State(chat.QuestionAnswers{})
	var submitted chat.QuestionAnswers

	// Fluent Items(...) chaining on an initially empty Questionnaire.
	q := chat.Questionnaire(answers).
		Items(q1, q2).
		Name("Fluent survey").
		Shortcuts(chat.QuestionLetters).
		SubmitLabel("Finish").
		OnSubmit(func(a chat.QuestionAnswers) { submitted = a })

	p := ggui.NewProbe(q, ggui.Sz(450, 500))
	defer p.Close()

	if cur, total := q.Progress(); cur != 1 || total != 2 {
		t.Fatalf("Progress = (%d, %d), want (1, 2)", cur, total)
	}
	p.Tap("Go")
	p.Tap("Next")
	if cur, total := q.Progress(); cur != 2 || total != 2 {
		t.Fatalf("after Next Progress = (%d, %d), want (2, 2)", cur, total)
	}
	p.Tap("Tests")
	p.Tap("Finish")
	if len(submitted) != 2 || !slices.Equal(submitted["step1"].Values, []string{"go"}) || !slices.Equal(submitted["step2"].Values, []string{"tests"}) {
		t.Fatalf("submitted = %+v", submitted)
	}

	// Reset restores the first step even though items were attached fluently via Items(...).
	q.Reset()
	p.Frame()
	if cur, total := q.Progress(); cur != 1 || total != 2 {
		t.Fatalf("after Reset Progress = (%d, %d), want (1, 2)", cur, total)
	}

	// SetItems and SetError return *QuestionnaireWidget for chaining.
	if got := q.SetItems(q1).SetError("step1", "External error"); got != q {
		t.Fatal("SetItems/SetError did not return receiver")
	}
	if q.Error("step1") != "External error" {
		t.Fatalf("Error = %q, want %q", q.Error("step1"), "External error")
	}

	// Nil and typed-nil answers bindings panic immediately at construction time.
	var nilAnswers *ggui.StateValue[chat.QuestionAnswers]
	var nilActive *ggui.StateValue[string]
	assertPanics(t, "Questionnaire(nil)", func() { chat.Questionnaire(nil) })
	assertPanics(t, "Questionnaire(typed-nil)", func() { chat.Questionnaire(nilAnswers) })
	assertPanics(t, "Questionnaire.BindActive(nil)", func() { chat.Questionnaire(answers).BindActive(nil) })
	assertPanics(t, "Questionnaire.BindActive(typed-nil)", func() { chat.Questionnaire(answers).BindActive(nilActive) })
	assertPanics(t, "Questionnaire.Items empty name", func() { chat.Questionnaire(answers).Items(chat.Question{Title: "No name"}) })
	assertPanics(t, "Questionnaire.Items duplicate name", func() {
		chat.Questionnaire(answers).Items(chat.NewQuestion("dup", "A"), chat.NewQuestion("dup", "B"))
	})
}

func TestPhase4TraceConstructionTimeValidation(t *testing.T) {
	t.Parallel()

	// Invalid step IDs must panic immediately at construction time — NOT deferred to Layout!
	assertPanics(t, "Trace empty ID", func() {
		chat.Trace(chat.TraceStep{Title: "Missing ID"})
	})
	assertPanics(t, "Trace duplicate sibling ID", func() {
		chat.Trace(
			chat.TraceStep{ID: "dup", Title: "One"},
			chat.TraceStep{ID: "dup", Title: "Two"},
		)
	})
	assertPanics(t, "Trace duplicate nested child ID", func() {
		chat.Trace(chat.TraceStep{
			ID:    "root",
			Title: "Root",
			Children: []chat.TraceStep{
				{ID: "root", Title: "Duplicate descendant"},
			},
		})
	})
	assertPanics(t, "Trace empty nested child ID", func() {
		chat.Trace(chat.TraceStep{
			ID:       "root",
			Title:    "Root",
			Children: []chat.TraceStep{{Title: "Nameless child"}},
		})
	})

	// Steps(...) validates immediately without waiting for Layout.
	assertPanics(t, "Trace.Steps invalid", func() {
		chat.Trace().Steps([]chat.TraceStep{{Title: "Missing ID"}})
	})

	// BindSteps rejects nil, typed-nil, and invalid initial slices immediately.
	var nilSteps *ggui.StateValue[[]chat.TraceStep]
	assertPanics(t, "Trace.BindSteps(nil)", func() {
		chat.Trace().BindSteps(nil)
	})
	assertPanics(t, "Trace.BindSteps(typed-nil)", func() {
		chat.Trace().BindSteps(nilSteps)
	})
	assertPanics(t, "Trace.BindSteps invalid initial steps", func() {
		bad := ggui.State([]chat.TraceStep{{ID: "x"}, {ID: "x"}})
		chat.Trace().BindSteps(bad)
	})

	// BindExpanded rejects nil and typed-nil immediately.
	var nilExpanded *ggui.StateValue[map[string]bool]
	assertPanics(t, "Trace.BindExpanded(nil)", func() {
		chat.Trace().BindExpanded(nil)
	})
	assertPanics(t, "Trace.BindExpanded(typed-nil)", func() {
		chat.Trace().BindExpanded(nilExpanded)
	})

	// MessageScroller rejects nil and typed-nil immediately.
	var nilMsgs *ggui.StateValue[[]chat.MessageEntry]
	assertPanics(t, "MessageScroller(nil)", func() {
		chat.MessageScroller(nil)
	})
	assertPanics(t, "MessageScroller(typed-nil)", func() {
		chat.MessageScroller(nilMsgs)
	})
}

func assertPanics(t *testing.T, name string, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s did not panic", name)
		}
	}()
	fn()
}
