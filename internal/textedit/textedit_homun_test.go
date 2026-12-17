package textedit

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/ironpark/ggui/internal/grapheme"
	"github.com/ironpark/ggui/internal/xutil"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/stateful"
)

// clusterPalette is what the stateful editor test types: plain ASCII first,
// so a failure shrinks towards it, then clusters of several runes and the
// scripts whose clusters and words are not one rune each.
var clusterPalette = []string{
	"a", "Z", " ", "_", ".", "e",
	"\u0301", "e\u0301", "\u0323\u0302", // combining marks, alone and on a base
	"한", "글", "\u1100\u1161\u11a8", "\u1112\u1161", "\u11ab", // syllables and conjoining jamo
	"\U0001F468\u200d\U0001F469\u200d\U0001F467", "\U0001F44D\U0001F3FD", "\u200d", // ZWJ family, a skin tone, a lone joiner
	"\U0001F1F0\U0001F1F7", "\U0001F1FA", "\U0001F1F8", // a flag, and lone regional indicators that pair up
	"שלום", "مرحبا", "\u05b4", // right-to-left words and a Hebrew point
	"\r\n", "\n", "\r", // line breaks, the first a single cluster
}

// homunUndoState is the editor as the reference history keeps it.
type homunUndoState = editorState

// editorModel is the reference: the state the editor must be in, and its
// undo history as whole snapshots, where the editor keeps deltas.
type editorModel struct {
	cur     homunUndoState
	initial string

	undo, redo []homunUndoState
	now        time.Time
	lastEdit   time.Time
	lastInsert bool

	multiCluster, undid, redid, wordMoved, selReplaced bool
}

// editorSUT is the editor under test and the clock it reads.
type editorSUT struct {
	e   Editor
	now time.Time
}

var homunEpoch = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

func newEditorSUT(initial string) *editorSUT {
	s := &editorSUT{now: homunEpoch}
	s.e.Now = func() time.Time { return s.now }
	s.e.SetText(initial)
	s.e.MoveTo(len(initial), false)
	return s
}

func newEditorModel(initial string) editorModel {
	return editorModel{cur: homunUndoState{initial, len(initial), len(initial)}, initial: initial, now: homunEpoch}
}

func (m *editorModel) hasSel() bool { return m.cur.anchor != m.cur.caret }

func (m *editorModel) sel() (int, int) {
	return min(m.cur.anchor, m.cur.caret), max(m.cur.anchor, m.cur.caret)
}

// record mirrors what the editor promises of its history: a step before
// every edit, but for a single typed rune right after another within the
// coalescing window, which joins the step before it.
func (m *editorModel) record(s string) {
	insert := s != "" && !m.hasSel() && utf8.RuneCountInString(s) == 1
	if insert && m.lastInsert && m.now.Sub(m.lastEdit) < undoCoalesce && len(m.undo) > 0 {
		m.lastEdit = m.now
		return
	}
	m.push()
	m.redo = nil
	m.lastEdit, m.lastInsert = m.now, insert
}

func (m *editorModel) push() {
	m.undo = append(m.undo, m.cur)
	if len(m.undo) > maxUndo {
		m.undo = slices.Delete(m.undo, 0, 1)
	}
}

// clusterBoundaries returns the cluster boundaries of s, as grapheme.Next
// walks them from the start.
func clusterBoundaries(s string) []int { return boundaries(s) }

func onClusterBoundary(s string, i int) bool {
	_, ok := slices.BinarySearch(clusterBoundaries(s), i)
	return ok
}

// multiRune reports whether s holds a cluster of more than one rune.
func multiRune(s string) bool {
	return utf8.RuneCountInString(s) > len(clusterBoundaries(s))-1
}

// snapRef is Snap, written again from its contract: in [0, len], on a rune
// start, and never between the two bytes of a "\r\n".
func snapRef(s string, i int) int {
	i = min(max(i, 0), len(s))
	for i > 0 && i < len(s) && !utf8.RuneStart(s[i]) {
		i--
	}
	if i > 0 && i < len(s) && s[i-1] == '\r' && s[i] == '\n' {
		i--
	}
	return i
}

// afterBreak is where an edit leaves a caret that would stand at i of s:
// i, unless the edit joined a "\r" and a "\n" around i into one line
// break, which the caret goes past.
func afterBreak(s string, i int) int {
	if i > 0 && i < len(s) && s[i-1] == '\r' && s[i] == '\n' {
		return i + 1
	}
	return i
}

// expectState checks got against want, the state the model computed.
func expectState(op string, got, want homunUndoState) error {
	if got != want {
		return fmt.Errorf("%s gave %q anchor %d caret %d, want %q anchor %d caret %d",
			op, got.text, got.anchor, got.caret, want.text, want.anchor, want.caret)
	}
	return nil
}

// editRes is what an edit reports and the state it left.
type editRes struct {
	St editorState
	OK bool
}

func (r editRes) String() string {
	return fmt.Sprintf("%q a=%d c=%d ok=%v", r.St.text, r.St.anchor, r.St.caret, r.OK)
}

// deleteStep is the reference for Backspace and Delete: the selection, or
// the cluster or word on one side of the caret.
func deleteStep(m *editorModel, name string, forward, word bool, got editRes) error {
	old := m.cur
	lo, hi := m.sel()
	hadSel := m.hasSel()
	if !hadSel {
		switch {
		case forward && word:
			hi = nextWord(old.text, old.caret)
		case forward:
			hi = grapheme.Next(old.text, old.caret)
		case word:
			lo = prevWord(old.text, old.caret)
		default:
			lo = grapheme.Prev(old.text, old.caret)
		}
		// From a caret on a cluster boundary, a cluster step stops on the
		// next boundary either way: exactly one cluster goes.
		if !word && onClusterBoundary(old.text, old.caret) && old.caret != xutil.Pick(forward, hi, lo) {
			b := clusterBoundaries(old.text)
			at, _ := slices.BinarySearch(b, old.caret)
			want := xutil.Pick(forward, b[min(at+1, len(b)-1)], b[max(at-1, 0)])
			if xutil.Pick(forward, hi, lo) != want {
				return fmt.Errorf("%s from boundary %d of %q stopped at %d, not the adjacent boundary %d", name, old.caret, old.text, xutil.Pick(forward, hi, lo), want)
			}
		}
	}
	if lo == hi {
		if got.OK {
			return fmt.Errorf("%s at %d of %q reported an edit with nothing to delete", name, old.caret, old.text)
		}
		return expectState(name, got.St, old)
	}
	if !got.OK {
		return fmt.Errorf("%s of [%d,%d) in %q reported no edit", name, lo, hi, old.text)
	}
	m.multiCluster = m.multiCluster || multiRune(old.text[lo:hi])
	m.selReplaced = m.selReplaced || hadSel
	m.record("")
	next := old.text[:lo] + old.text[hi:]
	at := afterBreak(next, lo)
	m.cur = homunUndoState{next, at, at}
	return expectState(name, got.St, m.cur)
}

// motionStep is the reference for a caret motion to pos: the text stays,
// and a selection anchored on cluster boundaries stays on them.
func motionStep(m *editorModel, name string, pos int, extend bool, got editorState) error {
	old := m.cur
	want := old
	want.caret = snapRef(old.text, pos)
	if !extend {
		want.anchor = want.caret
	}
	if err := expectState(name, got, want); err != nil {
		return err
	}
	if onClusterBoundary(old.text, old.anchor) && onClusterBoundary(old.text, old.caret) &&
		!(onClusterBoundary(got.text, got.anchor) && onClusterBoundary(got.text, got.caret)) {
		return fmt.Errorf("%s from aligned %+v left anchor %d caret %d inside a cluster of %q", name, old, got.anchor, got.caret, got.text)
	}
	m.cur = got
	return nil
}

// moveArgs are the arguments of a motion: which way, and whether it
// extends the selection.
type moveArgs struct {
	Left, Extend bool
}

var noArgs = gen.Const(struct{}{})

func moveArgsGen() homun.Gen[moveArgs] {
	return homun.Custom(func(s *homun.Source) moveArgs {
		return moveArgs{Left: s.Draw(gen.Bool()), Extend: s.Draw(gen.Bool())}
	})
}

func editorActions() []stateful.ActionSpec[*editorSUT, editorModel] {
	type S = *editorSUT
	type M = editorModel
	return []stateful.ActionSpec[S, M]{
		stateful.StaticRule("Insert", 6, gen.OneOf(clusterPalette...),
			func(s S, text string) editRes { s.e.Replace(text); return editRes{stateOf(&s.e), true} },
			func(m *M, text string, got editRes) error {
				lo, hi := m.sel()
				m.multiCluster = m.multiCluster || multiRune(text) || multiRune(m.cur.text[lo:hi])
				m.selReplaced = m.selReplaced || lo != hi
				m.record(text)
				next := m.cur.text[:lo] + text + m.cur.text[hi:]
				at := afterBreak(next, lo+len(text))
				m.cur = homunUndoState{next, at, at}
				return expectState("Insert", got.St, m.cur)
			}),
		stateful.StaticRule("Backspace", 3, gen.Bool(),
			func(s S, word bool) editRes { ok := s.e.Backspace(word); return editRes{stateOf(&s.e), ok} },
			func(m *M, word bool, got editRes) error { return deleteStep(m, "Backspace", false, word, got) }),
		stateful.StaticRule("Delete", 2, gen.Bool(),
			func(s S, word bool) editRes { ok := s.e.DeleteForward(word); return editRes{stateOf(&s.e), ok} },
			func(m *M, word bool, got editRes) error { return deleteStep(m, "Delete", true, word, got) }),
		stateful.StaticRule("MoveLeftRight", 3, moveArgsGen(),
			func(s S, a moveArgs) editorState {
				s.e.MoveBy(xutil.Pick(a.Left, -1, 1), false, a.Extend)
				return stateOf(&s.e)
			},
			func(m *M, a moveArgs, got editorState) error {
				if !a.Extend && m.hasSel() {
					lo, hi := m.sel()
					return motionStep(m, "MoveLeftRight", xutil.Pick(a.Left, lo, hi), false, got)
				}
				pos := xutil.Pick(a.Left, grapheme.Prev(m.cur.text, m.cur.caret), grapheme.Next(m.cur.text, m.cur.caret))
				return motionStep(m, "MoveLeftRight", pos, a.Extend, got)
			}),
		stateful.StaticRule("MoveWord", 2, moveArgsGen(),
			func(s S, a moveArgs) editorState {
				s.e.MoveBy(xutil.Pick(a.Left, -1, 1), true, a.Extend)
				return stateOf(&s.e)
			},
			func(m *M, a moveArgs, got editorState) error {
				m.wordMoved = true
				pos := xutil.Pick(a.Left, prevWord(m.cur.text, m.cur.caret), nextWord(m.cur.text, m.cur.caret))
				// A word motion never goes the wrong way.
				if a.Left && pos > m.cur.caret || !a.Left && pos < m.cur.caret {
					return fmt.Errorf("word motion left=%v from %d of %q went to %d", a.Left, m.cur.caret, m.cur.text, pos)
				}
				return motionStep(m, "MoveWord", pos, a.Extend, got)
			}),
		stateful.StaticRule("HomeEnd", 1, moveArgsGen(),
			func(s S, a moveArgs) editorState {
				s.e.MoveTo(xutil.Pick(a.Left, 0, len(s.e.Text)), a.Extend)
				return stateOf(&s.e)
			},
			func(m *M, a moveArgs, got editorState) error {
				return motionStep(m, "HomeEnd", xutil.Pick(a.Left, 0, len(m.cur.text)), a.Extend, got)
			}),
		stateful.StaticRule("SelectAll", 1, noArgs,
			func(s S, _ struct{}) editorState { s.e.SelectAll(); return stateOf(&s.e) },
			func(m *M, _ struct{}, got editorState) error {
				want := homunUndoState{m.cur.text, 0, len(m.cur.text)}
				m.cur = want
				return expectState("SelectAll", got, want)
			}),
		// The clock decides which typed runes undo together; the window's
		// edges are drawn as often as the rest.
		stateful.StaticRule("AdvanceUndoCoalesceClock", 2,
			gen.OneOf(time.Duration(0), 100*time.Millisecond, undoCoalesce-time.Millisecond, undoCoalesce, undoCoalesce+time.Millisecond, 3*time.Second),
			func(s S, d time.Duration) struct{} { s.now = s.now.Add(d); return struct{}{} },
			func(m *M, d time.Duration, _ struct{}) error { m.now = m.now.Add(d); return nil }),
		stateful.StaticRule("Undo", 4, noArgs,
			func(s S, _ struct{}) editRes { ok := s.e.Undo(); return editRes{stateOf(&s.e), ok} },
			func(m *M, _ struct{}, got editRes) error {
				if len(m.undo) == 0 {
					if got.OK {
						return fmt.Errorf("Undo with an empty history reported a step")
					}
					return expectState("Undo", got.St, m.cur)
				}
				if !got.OK {
					return fmt.Errorf("Undo with %d steps reported none", len(m.undo))
				}
				m.undid = true
				m.redo = append(m.redo, m.cur)
				m.cur = m.undo[len(m.undo)-1]
				m.undo = m.undo[:len(m.undo)-1]
				m.lastInsert = false
				return expectState("Undo", got.St, m.cur)
			}),
		stateful.StaticRule("Redo", 3, noArgs,
			func(s S, _ struct{}) editRes { ok := s.e.Redo(); return editRes{stateOf(&s.e), ok} },
			func(m *M, _ struct{}, got editRes) error {
				if len(m.redo) == 0 {
					if got.OK {
						return fmt.Errorf("Redo with nothing undone reported a step")
					}
					return expectState("Redo", got.St, m.cur)
				}
				if !got.OK {
					return fmt.Errorf("Redo with %d undone steps reported none", len(m.redo))
				}
				m.redid = true
				m.push()
				m.cur = m.redo[len(m.redo)-1]
				m.redo = m.redo[:len(m.redo)-1]
				m.lastInsert = false
				return expectState("Redo", got.St, m.cur)
			}),
	}
}

// checkEditorInvariant holds after every step: valid UTF-8, a selection
// inside the text on rune starts outside any "\r\n", and the state the
// reference expects.
func checkEditorInvariant(s *editorSUT, m editorModel) error {
	e := &s.e
	if !utf8.ValidString(e.Text) {
		return fmt.Errorf("invalid UTF-8 %q", e.Text)
	}
	for name, i := range map[string]int{"anchor": e.Anchor, "caret": e.Caret} {
		if i < 0 || i > len(e.Text) || snapRef(e.Text, i) != i || e.Snap(i) != i {
			return fmt.Errorf("%s %d in %q is out of [0,%d], off a rune start or inside a CRLF", name, i, e.Text, len(e.Text))
		}
	}
	if got := stateOf(e); got != m.cur {
		return fmt.Errorf("editor %+v, reference %+v", got, m.cur)
	}
	if got := e.Selected(); got != m.cur.text[min(m.cur.anchor, m.cur.caret):max(m.cur.anchor, m.cur.caret)] {
		return fmt.Errorf("Selected() = %q for %+v", got, m.cur)
	}
	return nil
}

// finalSnapshot runs at the end of every sequence: undoing every step
// restores the initial text, and redoing them all the final state.
func finalSnapshot(t *homun.T, s *editorSUT, m editorModel) {
	t.Helper()
	if len(m.undo) >= maxUndo {
		return // the oldest steps are gone
	}
	final := stateOf(&s.e)
	undone := 0
	for s.e.Undo() {
		undone++
		if undone > len(m.undo) {
			t.Fatalf("more than the %d recorded steps undo", len(m.undo))
		}
	}
	if undone != len(m.undo) {
		t.Fatalf("undid %d steps, the reference recorded %d", undone, len(m.undo))
	}
	if s.e.Text != m.initial {
		t.Fatalf("undoing every edit left %q, want the initial %q", s.e.Text, m.initial)
	}
	for range undone {
		if !s.e.Redo() {
			t.Fatalf("redo ran out before restoring %d undone steps", undone)
		}
	}
	if got := stateOf(&s.e); got != final {
		t.Fatalf("redoing every undone step gave %+v, want %+v", got, final)
	}
	// What was undone before the end is still there to redo, and no more.
	for i := range len(m.redo) {
		if !s.e.Redo() {
			t.Fatalf("redo %d of the %d steps undone before the end found nothing", i+1, len(m.redo))
		}
	}
	if s.e.Redo() {
		t.Fatalf("redo found a step past the %d undone before the end", len(m.redo))
	}
}

// editorProperty draws an initial text from the palette, runs the stateful
// sequence on it and then checks the whole history in finalSnapshot.
func editorProperty(t *homun.T) {
	parts := t.Draw("initial", gen.SliceOf(gen.OneOf(clusterPalette...), 0, 4))
	initial := strings.Join(parts, "")
	var sut *editorSUT
	var last editorModel
	cfg := stateful.Config[*editorSUT, editorModel]{
		MaxSteps:       28,
		NewSUT:         func() *editorSUT { sut = newEditorSUT(initial); return sut },
		NewModel:       func() editorModel { return newEditorModel(initial) },
		Actions:        editorActions(),
		CheckInvariant: checkEditorInvariant,
		AfterStep: func(t *homun.T, _ *editorSUT, m editorModel) {
			last = m
			t.Cover("multi_rune_cluster_edited", 20, m.multiCluster)
			t.Cover("undo_and_redo_used", 5, m.undid && m.redid)
			t.Cover("word_motion_used", 20, m.wordMoved)
			t.Cover("selection_replaced", 10, m.selReplaced)
		},
	}
	stateful.Property(cfg)(t)
	finalSnapshot(t, sut, last)
}

// TestEditorOperationsStatefulHomun drives the editor with sequences of
// typing, deletes, motions, clock steps, undo and redo over clusters of
// several runes, against a reference that keeps its history whole.
func TestEditorOperationsStatefulHomun(t *testing.T) {
	homun.Check(t, editorProperty, homun.WithChecks(45), homun.WithPropID("textedit_cluster_undo_stateful"))
}

func FuzzEditorOperationsStatefulHomun(f *testing.F) {
	homun.Fuzz(f, editorProperty, homun.WithPropID("textedit_cluster_undo_stateful"))
}

// TestEditorCaretNeverInsideCRLFHomunReplay replays what the stateful test
// first shrank to: Insert("\n"), MoveLeft, Insert("\r") left the caret
// between the "\r" and "\n" it joined, where a Backspace then split the
// line break.
func TestEditorCaretNeverInsideCRLFHomunReplay(t *testing.T) {
	homun.Replay(t, "v1:c61378d7:11:bb51e764532f3d84:0001001801030100010019", editorProperty,
		homun.WithPropID("textedit_cluster_undo_stateful"))
}

// TestEditsThatJoinACRLFLeaveTheCaretPastIt pins the same contract without
// the replay tape: an edit that joins a "\r" and a "\n" leaves the caret
// after the line break, and the next Backspace deletes all of it.
func TestEditsThatJoinACRLFLeaveTheCaretPastIt(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(e *Editor)
	}{
		{"type \\r before \\n", func(e *Editor) { e.SetText("\n"); e.MoveTo(0, false); e.Replace("\r") }},
		{"backspace between", func(e *Editor) { e.SetText("\rx\n"); e.MoveTo(2, false); e.Backspace(false) }},
		{"delete between", func(e *Editor) { e.SetText("\rx\n"); e.MoveTo(1, false); e.DeleteForward(false) }},
		{"replace a selection between", func(e *Editor) { e.SetText("\rxy\n"); e.MoveTo(1, false); e.MoveTo(3, true); e.Replace("") }},
	} {
		var e Editor
		tc.edit(&e)
		if e.Text != "\r\n" || e.Caret != 2 || e.Anchor != 2 {
			t.Fatalf("%s: got %q anchor %d caret %d, want \"\\r\\n\" with the caret at 2", tc.name, e.Text, e.Anchor, e.Caret)
		}
		if !e.Backspace(false) || e.Text != "" {
			t.Fatalf("%s: Backspace after it left %q, want the whole line break gone", tc.name, e.Text)
		}
	}
}
