//go:build !js

package ime

import (
	"image"
	"testing"
	"unicode/utf8"

	"github.com/ironpark/ggwd"
)

func TestTextBeforeFocusSeedsTheSameFrameSession(t *testing.T) {
	w := new(ggwd.Window)
	defer delete(windowInputs, w)
	if HandleEvent(ggwd.TextEvent{Window: w, Text: "t"}) {
		t.Fatal("text was consumed before an editable target existed")
	}
	input := inputFor(w)
	input.impl.enabled = true
	ch, _ := input.events.start()
	select {
	case s := <-ch:
		if s.Text != "t" || s.CommitKind != commitRegular {
			t.Fatalf("first input: %+v", s)
		}
	default:
		t.Fatal("first character disappeared while focus was being dispatched")
	}
}

func testWindowInput(t *testing.T, w *ggwd.Window) *textInput {
	t.Helper()
	input := inputFor(w)
	input.impl.enabled = true
	t.Cleanup(func() { delete(windowInputs, w) })
	return input
}

func TestNativeCommitCarriesNextKoreanComposition(t *testing.T) {
	w := new(ggwd.Window)
	input := testWindowInput(t, w)
	ch, _ := input.events.start()
	HandleEvent(ggwd.CompositionEvent{Window: w, Text: "한", Start: 3, End: 3})
	HandleEvent(ggwd.CompositionEvent{Window: w, Done: true})
	HandleEvent(ggwd.TextEvent{Window: w, Text: "한"})
	HandleEvent(ggwd.CompositionEvent{Window: w, Text: "ㄱ", Start: 3, End: 3})
	var states []textInputState
	for s := range ch {
		states = append(states, s)
	}
	if len(states) != 3 || states[0].Text != "한" || states[1].Text != "" || states[2].CommitKind != commitRegular {
		t.Fatalf("first session: %+v", states)
	}
	next, _ := input.events.start()
	select {
	case s := <-next:
		if s.Text != "ㄱ" || s.CommitKind != commitNone {
			t.Fatalf("next composition lost: %+v", s)
		}
	default:
		t.Fatal("next session has no composition")
	}
}

func TestNativeEventsStayWithOwningWindow(t *testing.T) {
	a, b := new(ggwd.Window), new(ggwd.Window)
	ia, ib := testWindowInput(t, a), testWindowInput(t, b)
	ca, _ := ia.events.start()
	cb, _ := ib.events.start()
	HandleEvent(ggwd.TextEvent{Window: b, Text: "乙"})
	HandleEvent(ggwd.TextEvent{Window: a, Text: "甲"})
	if got := <-ca; got.Text != "甲" {
		t.Fatalf("first window: %+v", got)
	}
	if got := <-cb; got.Text != "乙" {
		t.Fatalf("second window: %+v", got)
	}
}

func TestNativeReplacementIsRelativeToReceivingCaret(t *testing.T) {
	w := new(ggwd.Window)
	input := testWindowInput(t, w)
	ch, _ := input.events.start()
	HandleEvent(ggwd.TextEvent{Window: w, Text: "é", Replacement: &ggwd.TextRange{Start: -1, End: 0}})
	s := <-ch
	if !s.ReplacementRelativeToCaret || s.ReplacementStartInBytes != -1 || s.ReplacementEndInBytes != 0 {
		t.Fatalf("replacement: %+v", s)
	}
}

func TestNativeTargetWithoutEditorDoesNotConsumeText(t *testing.T) {
	w := new(ggwd.Window)
	input := inputFor(w)
	defer delete(windowInputs, w)
	if HandleEvent(ggwd.TextEvent{Window: w, Text: "x"}) {
		t.Fatal("unfocused target consumed text")
	}
	restore := WithWindow(w)
	restore()
	if len(input.events.queuedStates) != 0 {
		t.Fatal("unfocused target retained text after its frame")
	}
}

type fakeTextInputWindow struct {
	scale    float64
	rects    [][4]float64
	contexts [][2]string
	enabled  bool
}

func (f *fakeTextInputWindow) DeviceScaleFactor() float64 { return f.scale }
func (f *fakeTextInputWindow) SetTextInputContext(before, after string) {
	f.contexts = append(f.contexts, [2]string{before, after})
}
func (f *fakeTextInputWindow) SetTextInputEnabled(on bool) { f.enabled = on }
func (f *fakeTextInputWindow) SetTextInputRect(x, y, w, h float64) {
	f.rects = append(f.rects, [4]float64{x, y, w, h})
}

func TestSetRectResendsWhenWindowScaleChanges(t *testing.T) {
	win := &fakeTextInputWindow{scale: 1}
	input := &textInput{}
	input.impl.events = &input.events
	input.impl.window = win
	useTextInput(t, input)

	bounds := image.Rect(10, 20, 12, 36)
	input.impl.Start(bounds, "", "")
	if len(win.rects) != 1 || win.rects[0] != [4]float64{10, 20, 2, 16} {
		t.Fatalf("initial Start rects = %v, want [[10 20 2 16]]", win.rects)
	}

	// Same logical bounds and same scale: must skip the main-thread hop.
	UpdateCaret(bounds)
	if len(win.rects) != 1 {
		t.Fatalf("unchanged caret+scale sent %d rects, want 1", len(win.rects))
	}

	// Scale changes while logical bounds stay identical: must re-send.
	win.scale = 1.5
	UpdateCaret(bounds)
	if len(win.rects) != 2 || win.rects[1] != [4]float64{10, 20, 2, 16} {
		t.Fatalf("after scale change 1->1.5 rects = %v, want 2 calls", win.rects)
	}

	// Repeated tick at the new scale with same bounds: must skip again.
	UpdateCaret(bounds)
	if len(win.rects) != 2 {
		t.Fatalf("steady 1.5x scale sent %d rects, want 2", len(win.rects))
	}

	// Start after another scale change also re-sends.
	win.scale = 2
	input.impl.Start(bounds, "", "")
	if len(win.rects) != 3 {
		t.Fatalf("Start after scale change 1.5->2 sent %d rects, want 3", len(win.rects))
	}

	// Moving the caret at the same scale still sends.
	moved := image.Rect(30, 40, 32, 56)
	UpdateCaret(moved)
	if len(win.rects) != 4 || win.rects[3] != [4]float64{30, 40, 2, 16} {
		t.Fatalf("moved caret rects = %v, want 4 calls ending in [30 40 2 16]", win.rects)
	}
}

func TestSetCaretOccludedSuppressesRectUntilVisible(t *testing.T) {
	win := &fakeTextInputWindow{scale: 2}
	input := &textInput{}
	input.impl.events = &input.events
	input.impl.window = win
	useTextInput(t, input)

	bounds := image.Rect(10, 20, 11, 38)
	input.impl.Start(bounds, "", "")
	if len(win.rects) != 1 || win.rects[0] != [4]float64{10, 20, 1, 18} {
		t.Fatalf("Start rects = %v", win.rects)
	}

	// Mark occluded: must send an empty rect to hide cursor-anchored indicators.
	SetCaret(image.Rectangle{}, true)
	if len(win.rects) != 2 || win.rects[1] != [4]float64{0, 0, 0, 0} {
		t.Fatalf("after SetCaret(occluded=true) rects = %v, want trailing zero rect", win.rects)
	}

	// A subsequent tick from HandleTick must not re-show the occluded caret.
	UpdateCaret(bounds)
	if len(win.rects) != 2 {
		t.Fatalf("UpdateCaret while occluded sent extra rect: %v", win.rects)
	}

	// Uncover the caret at a new position: must immediately send the visible rect.
	moved := image.Rect(25, 45, 26, 63)
	SetCaret(moved, false)
	if len(win.rects) != 3 || win.rects[2] != [4]float64{25, 45, 1, 18} {
		t.Fatalf("after SetCaret(occluded=false) rects = %v, want trailing [25 45 1 18]", win.rects)
	}
}

func TestDisableTurnsOffNativeTextInput(t *testing.T) {
	win := &fakeTextInputWindow{scale: 1}
	input := &textInput{}
	input.impl.events = &input.events
	input.impl.window = win
	useTextInput(t, input)

	sess, err := startSession(&SessionOptions{CaretBounds: image.Rect(5, 5, 6, 20)})
	if err != nil || sess == nil {
		t.Fatalf("startSession = (%v, %v)", sess, err)
	}
	if !win.enabled {
		t.Fatal("expected text input enabled after startSession")
	}

	Disable()
	if win.enabled {
		t.Fatal("Disable left native text input enabled")
	}
	if !sess.IsClosed() {
		t.Fatal("Disable left active IME session open")
	}
}

func TestComposerRegularCommitThenPassthroughCommitInSameFrame(t *testing.T) {
	win := &fakeTextInputWindow{scale: 1}
	input := &textInput{}
	input.impl.events = &input.events
	input.impl.window = win
	useTextInput(t, input)

	var commits []string
	c := &Composer{
		OnNewSession: func() *SessionOptions {
			return &SessionOptions{CaretBounds: image.Rect(0, 0, 1, 16)}
		},
		OnCommit: func(cm *Commit) {
			commits = append(commits, cm.Text())
		},
	}

	// Open the initial session.
	if handled, err := c.Update(); err != nil || handled {
		t.Fatalf("initial Update = (%v, %v), want (false, nil)", handled, err)
	}

	// Same frame: Korean jamo commits "하" (regular), composes "ㄴ", then Enter
	// commits "ㄴ" with passthrough.
	input.events.send(textInputState{
		Text: "하", CommitKind: commitRegular,
		ReplacementStartInBytes: noReplacement, ReplacementEndInBytes: noReplacement,
	})
	input.events.end()
	input.events.send(textInputState{
		Text: "ㄴ", CompositionSelectionStartInBytes: 3, CompositionSelectionEndInBytes: 3,
		ReplacementStartInBytes: noReplacement, ReplacementEndInBytes: noReplacement,
	})
	input.events.send(textInputState{
		Text: "ㄴ", CommitKind: commitWithPassthroughKey,
		ReplacementStartInBytes: noReplacement, ReplacementEndInBytes: noReplacement,
	})
	input.events.end()

	handled, err := c.Update()
	if err != nil {
		t.Fatalf("Update error: %v", err)
	}
	if handled {
		t.Fatal("Update returned handled=true when the final commit in the frame was a passthrough key")
	}
	if len(commits) != 2 || commits[0] != "하" || commits[1] != "ㄴ" {
		t.Fatalf("commits = %q, want [\"하\" \"ㄴ\"]", commits)
	}
	if Composing() {
		t.Fatal("Composing() = true after all commits drained")
	}
}

func TestComposerPassthroughCommitThenCompositionInSameFrameIsHandled(t *testing.T) {
	win := &fakeTextInputWindow{scale: 1}
	input := &textInput{}
	input.impl.events = &input.events
	input.impl.window = win
	useTextInput(t, input)

	var preedit string
	c := &Composer{
		OnNewSession: func() *SessionOptions {
			return &SessionOptions{CaretBounds: image.Rect(0, 0, 1, 16)}
		},
		OnComposition: func(comp *Composition) { preedit = comp.Text() },
	}
	if _, err := c.Update(); err != nil {
		t.Fatalf("initial Update: %v", err)
	}

	input.events.send(textInputState{
		Text: "하", CommitKind: commitWithPassthroughKey,
		ReplacementStartInBytes: noReplacement, ReplacementEndInBytes: noReplacement,
	})
	input.events.end()
	input.events.send(textInputState{
		Text: "ㄴ", CompositionSelectionStartInBytes: 3, CompositionSelectionEndInBytes: 3,
		ReplacementStartInBytes: noReplacement, ReplacementEndInBytes: noReplacement,
	})

	handled, err := c.Update()
	if err != nil {
		t.Fatalf("Update error: %v", err)
	}
	if !handled {
		t.Fatal("Update returned handled=false while ending in an active composition")
	}
	if preedit != "ㄴ" || !Composing() {
		t.Fatalf("preedit=%q Composing()=%v, want \"ㄴ\" and true", preedit, Composing())
	}
}

func TestSetContextResendsAfterNativeCommitMutatesContext(t *testing.T) {
	nw := new(ggwd.Window)
	defer delete(windowInputs, nw)
	win := &fakeTextInputWindow{scale: 1}
	ti := inputFor(nw)
	ti.impl.window = win
	useTextInput(t, ti)

	bounds := image.Rect(0, 0, 1, 16)
	ti.impl.Start(bounds, "abc", "")
	if len(win.contexts) != 1 || win.contexts[0] != [2]string{"abc", ""} {
		t.Fatalf("initial contexts = %v", win.contexts)
	}

	// Steady tick with identical context must not re-send.
	ti.impl.setContext("abc", "")
	if len(win.contexts) != 1 {
		t.Fatalf("steady setContext sent %d calls, want 1", len(win.contexts))
	}

	// Native TextEvent mutates native before="abcd", but editor Filter rejects "d"
	// so the next Start still passes ("abc", ""). setContext MUST resync native.
	HandleEvent(ggwd.TextEvent{Window: nw, Text: "d"})
	ti.impl.Start(bounds, "abc", "")
	if len(win.contexts) != 2 || win.contexts[1] != [2]string{"abc", ""} {
		t.Fatalf("post-rejected-commit contexts = %v, want 2 calls ending in [abc \"\"]", win.contexts)
	}
}

func TestCompositionReplacementUpdatesSessionSurroundingText(t *testing.T) {
	nw := new(ggwd.Window)
	defer delete(windowInputs, nw)
	win := &fakeTextInputWindow{scale: 1}
	ti := inputFor(nw)
	ti.impl.window = win
	useTextInput(t, ti)

	var gotReplaced bool
	var gotBefore, gotComp, gotAfter string
	var commits []*Commit
	c := &Composer{
		OnNewSession: func() *SessionOptions {
			return &SessionOptions{
				CaretBounds:     image.Rect(0, 0, 1, 16),
				TextBeforeCaret: "가ㅁ",
				TextAfterCaret:  "다",
			}
		},
		OnComposition: func(comp *Composition) {
			if comp.IsSurroundingTextReplaced() {
				gotReplaced = true
				gotBefore, gotAfter = comp.SurroundingText()
			}
			gotComp = comp.Text()
		},
		OnCommit: func(cm *Commit) {
			commits = append(commits, cm)
		},
	}

	if _, err := c.Update(); err != nil {
		t.Fatal(err)
	}

	// setMarkedText("매", replacementRange={-3, 0}) replaces "ㅁ" before caret.
	HandleEvent(ggwd.CompositionEvent{
		Window:      nw,
		Text:        "매",
		Start:       3,
		End:         3,
		Replacement: &ggwd.TextRange{Start: -3, End: 0},
	})
	if _, err := c.Update(); err != nil {
		t.Fatal(err)
	}
	if !gotReplaced || gotBefore != "가" || gotComp != "매" || gotAfter != "다" {
		t.Fatalf("composition replacement = (replaced=%v before=%q comp=%q after=%q), want (true, \"가\", \"매\", \"다\")",
			gotReplaced, gotBefore, gotComp, gotAfter)
	}

	// Subsequent commit with no further replacement commits cleanly against the rebased session.
	HandleEvent(ggwd.TextEvent{Window: nw, Text: "맥"})
	if _, err := c.Update(); err != nil {
		t.Fatal(err)
	}
	if len(commits) != 1 || commits[0].Text() != "맥" {
		t.Fatalf("commits = %+v", commits)
	}
	if b, a := commits[0].IsSurroundingTextReplaced(); b || a {
		t.Fatalf("unexpected secondary replacement on plain commit after rebased composition")
	}
}

func TestReplacementOffsetsSnapToUTF8RuneBoundaries(t *testing.T) {
	nw := new(ggwd.Window)
	defer delete(windowInputs, nw)
	win := &fakeTextInputWindow{scale: 1}
	ti := inputFor(nw)
	ti.impl.window = win
	useTextInput(t, ti)

	var gotBefore, gotAfter string
	var commits []*Commit
	c := &Composer{
		OnNewSession: func() *SessionOptions {
			return &SessionOptions{
				CaretBounds:     image.Rect(0, 0, 1, 16),
				TextBeforeCaret: "한글",
				TextAfterCaret:  "다라",
			}
		},
		OnComposition: func(comp *Composition) {
			if comp.IsSurroundingTextReplaced() {
				gotBefore, gotAfter = comp.SurroundingText()
			}
		},
		OnCommit: func(cm *Commit) {
			commits = append(commits, cm)
		},
	}

	if _, err := c.Update(); err != nil {
		t.Fatal(err)
	}

	// Unaligned relative offsets (-1 inside 3-byte "글", +2 inside 3-byte "다")
	// must snap to UTF-8 rune boundaries rather than splitting Hangul bytes.
	HandleEvent(ggwd.CompositionEvent{
		Window:      nw,
		Text:        "새",
		Start:       3,
		End:         3,
		Replacement: &ggwd.TextRange{Start: -1, End: 2},
	})
	if _, err := c.Update(); err != nil {
		t.Fatal(err)
	}
	if !utf8.ValidString(gotBefore) || !utf8.ValidString(gotAfter) {
		t.Fatalf("composition replacement produced invalid UTF-8: before=%x after=%x", gotBefore, gotAfter)
	}
	if gotBefore != "한" || gotAfter != "라" {
		t.Fatalf("composition replacement = (%q, %q), want (\"한\", \"라\")", gotBefore, gotAfter)
	}

	// Commit with unaligned relative offset (-2 inside "한") must also snap cleanly.
	HandleEvent(ggwd.TextEvent{
		Window:      nw,
		Text:        "끝",
		Replacement: &ggwd.TextRange{Start: -2, End: 1},
	})
	if _, err := c.Update(); err != nil {
		t.Fatal(err)
	}
	if len(commits) != 1 {
		t.Fatalf("commits = %d, want 1", len(commits))
	}
	cb, ca := commits[0].SurroundingText()
	if !utf8.ValidString(cb) || !utf8.ValidString(ca) {
		t.Fatalf("commit replacement produced invalid UTF-8: before=%x after=%x", cb, ca)
	}
	if cb != "" || ca != "" {
		t.Fatalf("commit replacement = (%q, %q), want (\"\", \"\")", cb, ca)
	}
}
