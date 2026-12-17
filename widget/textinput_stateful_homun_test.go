package widget_test

import (
	"fmt"
	"image"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/textedit"
	"github.com/ironpark/ggui/widget"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/stateful"
)

// homunIME stands in for the platform's input method. A rule queues what
// the input method does next; the editor's tick on the next frame with
// input delivers it, and a frame on which it delivers something reports
// the frame's keys taken, as an input method does.
type homunIME struct {
	h     ggui.IMEHandler
	shown string // the composition last shown

	preedit   *imePreedit
	commit    string
	cancelled bool
}

type imePreedit struct {
	Text  string
	Caret int
}

func (f *homunIME) show(s string, caret int) {
	f.shown = s
	f.h.Composition(s, caret)
}

func (f *homunIME) Update(image.Rectangle) (bool, error) {
	switch {
	case f.commit != "":
		c := f.commit
		f.commit = ""
		f.h.Session()
		f.h.Commit(c)
		f.show("", 0)
	case f.cancelled:
		f.cancelled = false
		f.shown = ""
		f.h.CancelComposition()
	case f.preedit != nil:
		p := *f.preedit
		f.preedit = nil
		f.show(p.Text, p.Caret)
	default:
		return false, nil
	}
	return true, nil
}

// Confirm commits what is shown, as an input method ending its session does.
func (f *homunIME) Confirm() {
	if s := f.shown; s != "" {
		f.shown = ""
		f.h.Session()
		f.h.Commit(s)
	}
	f.show("", 0)
}

func (f *homunIME) Cancel()               { f.show("", 0) }
func (f *homunIME) Rebase(string, string) {}

// Typed is typing with no composition to convert: it ends the one shown,
// then commits the text.
func (f *homunIME) Typed(s string) {
	f.Confirm()
	f.h.Session()
	f.h.Commit(s)
}

// drop forgets what a rule queued that no tick delivered: the editor was
// not focused, or disabled.
func (f *homunIME) drop() { f.preedit, f.commit, f.cancelled = nil, "", false }

// tiSUT is a TextInput in a probe beside an empty box to click for blur, a
// widget Shortcut on F5 around it, and window shortcuts on ⌘S, F2 and K.
type tiSUT struct {
	p        *ggui.Probe
	w        *widget.TextInputWidget
	value    *ggui.StateValue[string]
	disabled *ggui.StateValue[bool]
	ime      *homunIME
	restore  func()
	ran      map[string]int
}

const (
	shortcutCmdS = "cmd+s"
	shortcutF2   = "f2"
	shortcutF5   = "f5"
	shortcutK    = "k"
)

// outside is a point in the empty box below the editor.
var outside = ggui.Pt(150, 100)

func newTISUT(initial string) *tiSUT {
	s := &tiSUT{ran: map[string]int{}}
	s.restore = ggui.SetIME(func(h ggui.IMEHandler) ggui.IME {
		s.ime = &homunIME{h: h}
		return s.ime
	})
	s.value, s.disabled = ggui.State(initial), ggui.State(false)
	s.w = widget.TextInput(s.value).BindDisabled(s.disabled)
	field := widget.Shortcut(s.w, ggui.MustChord(shortcutF5), func() { s.ran[shortcutF5]++ })
	s.p = ggui.NewProbe(widget.Column(field, widget.EmptyBox().Size(300, 100)), ggui.Sz(300, 140))
	for _, c := range []string{shortcutCmdS, shortcutF2, shortcutK} {
		s.p.Shortcut(c, func() { s.ran[c]++ })
	}
	// Pin the probe's clock: undo coalescing reads it, and the reference
	// editor reads a clock of its own that moves with it.
	s.p.Advance(0)
	if s.ime == nil {
		panic("TextInput did not start the test's IME")
	}
	// Start focused, as most of what is checked happens in a focused field.
	s.p.Type(ggui.Mods{}, ggui.KeyTab)
	return s
}

func (s *tiSUT) close() {
	s.p.Close()
	s.restore()
}

// tiModel is the reference: an editor driven with the edits the widget
// must make, the composition shown, focus, disabled, and the shortcuts
// that must have run.
type tiModel struct {
	ref   *textedit.Editor
	clock *time.Time

	focused, disabled bool
	comp              string
	compCaret         int
	ran               map[string]int

	imeCommit, imeCancelOrBlur, disabledMidIME, fkeyFocused, cmdFocused bool
}

func newTIModel(initial string) tiModel {
	clock := new(time.Time)
	*clock = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	m := tiModel{ref: &textedit.Editor{Now: func() time.Time { return *clock }}, clock: clock, ran: map[string]int{}, focused: true}
	m.ref.SetText(initial)
	m.ref.MoveTo(len(initial), false)
	return m
}

func (m *tiModel) live() bool { return m.focused && !m.disabled }

// confirm is the composition ending into the text, as Confirm commits it.
func (m *tiModel) confirm() {
	if m.comp != "" {
		m.ref.Replace(m.comp)
		m.comp, m.compCaret = "", 0
	}
}

// settle is what a frame with input does first: a disabled editor that
// kept the focus loses it, and blurring confirms its composition.
func (m *tiModel) settle() {
	if m.focused && m.disabled {
		m.blur()
	}
}

func (m *tiModel) blur() {
	if m.comp != "" {
		m.imeCancelOrBlur = true
	}
	m.confirm()
	m.focused = false
}

// snapPreedit is where a preedit's caret is drawn: in the preedit, on a
// rune start, outside any "\r\n".
func snapPreedit(s string, i int) int {
	i = min(max(i, 0), len(s))
	for i > 0 && i < len(s) && !utf8.RuneStart(s[i]) {
		i--
	}
	if i > 0 && i < len(s) && s[i-1] == '\r' && s[i] == '\n' {
		i--
	}
	return i
}

var (
	typedPalette   = []string{"a", "Z", " ", "한", "글", "e\u0301", "\U0001F44D\U0001F3FD", "\U0001F468\u200d\U0001F469\u200d\U0001F467", "\U0001F1F0\U0001F1F7", "x"}
	preeditPalette = []string{"ㅎ", "하", "한", "か", "かん", "漢字", "\U0001F44D", "e\u0301"}
	commitPalette  = []string{"한", "韓", "かん", "漢字", "\U0001F468\u200d\U0001F469\u200d\U0001F467", "a"}
)

type tiCursorKey struct {
	Key  ggui.KeyboardKey
	Name string
}

func (k tiCursorKey) String() string { return k.Name }

var cursorKeys = []tiCursorKey{
	{ggui.KeyArrowLeft, "Left"}, {ggui.KeyArrowRight, "Right"}, {ggui.KeyHome, "Home"},
	{ggui.KeyEnd, "End"}, {ggui.KeyBackspace, "Backspace"}, {ggui.KeyDelete, "Delete"},
}

func tiActions() []stateful.ActionSpec[*tiSUT, tiModel] {
	type S = *tiSUT
	type M = tiModel
	none := gen.Const(struct{}{})
	ok := struct{}{}
	return []stateful.ActionSpec[S, M]{
		// Tab focuses the one field without moving its caret.
		stateful.StaticRule("Focus", 3, none,
			func(s S, _ struct{}) struct{} { s.p.Type(ggui.Mods{}, ggui.KeyTab); return ok },
			func(m *M, _ struct{}, _ struct{}) error {
				m.settle()
				m.focused = !m.disabled
				return nil
			},
			stateful.RuleOpts[M, struct{}]{Pre: func(m M, _ struct{}) bool { return !m.focused }}),
		stateful.StaticRule("Blur", 2, none,
			func(s S, _ struct{}) struct{} { s.p.Click(outside); return ok },
			func(m *M, _ struct{}, _ struct{}) error {
				m.settle()
				if m.focused {
					m.blur()
				}
				return nil
			}),
		// Disabling takes effect at once for keys; the focus it can no
		// longer hold goes with the next frame that has input.
		stateful.StaticRule("SetDisabled", 3, gen.Bool(),
			func(s S, v bool) struct{} { s.p.Set(s.disabled, v); return ok },
			func(m *M, v bool, _ struct{}) error {
				if v && m.focused && m.comp != "" {
					m.disabledMidIME = true
				}
				m.disabled = v
				return nil
			}),
		stateful.StaticRule("TypeText", 4, gen.OneOf(typedPalette...),
			func(s S, text string) struct{} { s.p.Text(text); return ok },
			func(m *M, text string, _ struct{}) error {
				m.settle()
				if m.live() {
					m.confirm()
					m.ref.Replace(text)
				}
				return nil
			}),
		stateful.StaticRule("IMEPreedit", 6,
			homun.Custom(func(src *homun.Source) imePreedit {
				text := src.Draw(gen.OneOf(preeditPalette...))
				return imePreedit{text, src.Draw(gen.IntRange(0, len(text)))}
			}),
			func(s S, pe imePreedit) struct{} {
				s.ime.preedit = &pe
				s.p.Move(outside)
				s.ime.drop()
				return ok
			},
			func(m *M, pe imePreedit, _ struct{}) error {
				m.settle()
				if m.live() {
					m.comp, m.compCaret = pe.Text, snapPreedit(pe.Text, pe.Caret)
				}
				return nil
			}),
		stateful.StaticRule("IMECommit", 3, gen.OneOf(commitPalette...),
			func(s S, text string) struct{} {
				s.ime.commit = text
				s.p.Move(outside)
				s.ime.drop()
				return ok
			},
			func(m *M, text string, _ struct{}) error {
				m.settle()
				if m.live() {
					m.imeCommit = true
					m.ref.Replace(text)
					m.comp, m.compCaret = "", 0
				}
				return nil
			}),
		// The input method cancels, or Escape does.
		stateful.StaticRule("IMECancel", 3, gen.Bool(),
			func(s S, escape bool) struct{} {
				if escape {
					s.p.Type(ggui.Mods{}, ggui.KeyEscape)
					return ok
				}
				s.ime.cancelled = true
				s.p.Move(outside)
				s.ime.drop()
				return ok
			},
			func(m *M, escape bool, _ struct{}) error {
				m.settle()
				if m.live() {
					if m.comp != "" {
						m.imeCancelOrBlur = true
					}
					m.comp, m.compCaret = "", 0
					if escape {
						m.ref.MoveTo(m.ref.Caret, false)
					}
				}
				return nil
			}),
		stateful.StaticRule("CursorKey", 4, gen.OneOf(cursorKeys...),
			func(s S, k tiCursorKey) struct{} { s.p.Type(ggui.Mods{}, k.Key); return ok },
			func(m *M, k tiCursorKey, _ struct{}) error {
				m.settle()
				if !m.live() {
					return nil
				}
				m.confirm()
				switch k.Key {
				case ggui.KeyArrowLeft:
					m.ref.MoveBy(-1, false, false)
				case ggui.KeyArrowRight:
					m.ref.MoveBy(1, false, false)
				case ggui.KeyHome:
					m.ref.MoveTo(0, false)
				case ggui.KeyEnd:
					m.ref.MoveTo(len(m.ref.Text), false)
				case ggui.KeyBackspace:
					m.ref.Backspace(false)
				case ggui.KeyDelete:
					m.ref.DeleteForward(false)
				}
				return nil
			}),
		// ⌘Z and ⇧⌘Z, the platform's command modifier, which the editor
		// claims ahead of any shortcut.
		stateful.StaticRule("UndoRedo", 3, gen.Bool(),
			func(s S, redo bool) struct{} {
				if redo {
					s.p.Key("cmd+shift+z")
				} else {
					s.p.Key("cmd+z")
				}
				return ok
			},
			func(m *M, redo bool, _ struct{}) error {
				m.settle()
				if !m.live() {
					return nil
				}
				m.confirm()
				if redo {
					m.ref.Redo()
				} else {
					m.ref.Undo()
				}
				return nil
			}),
		// F2 is a window shortcut, F5 a widget one: a focused field passes
		// both on (#45), but for a composition, whose input method may use them.
		stateful.StaticRule("PressFunctionKey", 3, gen.OneOf(shortcutF2, shortcutF5),
			func(s S, chord string) struct{} { s.p.Key(chord); return ok },
			func(m *M, chord string, _ struct{}) error {
				m.settle()
				if m.focused && m.comp != "" {
					return nil
				}
				m.fkeyFocused = m.fkeyFocused || m.focused
				m.ran[chord]++
				return nil
			}),
		// ⌘S goes before the focused field, composing or not.
		stateful.StaticRule("PressCmdShortcut", 2, none,
			func(s S, _ struct{}) struct{} { s.p.Key(shortcutCmdS); return ok },
			func(m *M, _ struct{}, _ struct{}) error {
				m.settle()
				m.cmdFocused = m.cmdFocused || m.focused
				m.ran[shortcutCmdS]++
				return nil
			}),
		// K types into a focused field and reaches the bare shortcut only
		// when no field takes it.
		stateful.StaticRule("PressBareShortcutKey", 3, none,
			func(s S, _ struct{}) struct{} { s.p.TypeText(ggui.Mods{}, ggui.KeyK, "k"); return ok },
			func(m *M, _ struct{}, _ struct{}) error {
				m.settle()
				if m.live() {
					m.confirm()
					m.ref.Replace("k")
					return nil
				}
				m.ran[shortcutK]++
				return nil
			}),
		// A pause long enough that the next typing undoes on its own.
		stateful.StaticRule("Pause", 1, gen.OneOf(300*time.Millisecond, time.Second),
			func(s S, d time.Duration) struct{} { s.p.Advance(d); return ok },
			func(m *M, d time.Duration, _ struct{}) error { *m.clock = m.clock.Add(d); return nil }),
	}
}

func checkTI(s *tiSUT, m tiModel) error {
	value := s.p.Read(s.value)
	if !utf8.ValidString(value) {
		return fmt.Errorf("the binding holds invalid UTF-8 %q", value)
	}
	if value != m.ref.Text {
		return fmt.Errorf("the binding holds %q, the reference %q", value, m.ref.Text)
	}
	if got := s.w.Focused(); got != m.focused {
		return fmt.Errorf("focused %v, want %v", got, m.focused)
	}
	if got := s.w.IsDisabled(); got != m.disabled {
		return fmt.Errorf("disabled %v, want %v", got, m.disabled)
	}
	st := s.w.EditingState()
	if !utf8.ValidString(st.Text) {
		return fmt.Errorf("the editor shows invalid UTF-8 %q", st.Text)
	}
	lo, hi := m.ref.Selection()
	if m.comp != "" {
		wantText := m.ref.Text[:lo] + m.comp + m.ref.Text[hi:]
		if !st.Composing || st.Text != wantText || st.CompStart != lo || st.CompEnd != lo+len(m.comp) || st.Caret != lo+m.compCaret {
			return fmt.Errorf("composing %q at %d (caret %d in it): the editor shows %+v, want %q", m.comp, lo, m.compCaret, st, wantText)
		}
	} else if st.Composing || st.Text != m.ref.Text || st.Anchor != m.ref.Anchor || st.Caret != m.ref.Caret {
		return fmt.Errorf("the editor shows %+v, want %q anchor %d caret %d and no composition", st, m.ref.Text, m.ref.Anchor, m.ref.Caret)
	}
	for _, c := range []string{shortcutCmdS, shortcutF2, shortcutF5, shortcutK} {
		if s.ran[c] != m.ran[c] {
			return fmt.Errorf("shortcut %s ran %d times, want %d (all: %v, want %v)", c, s.ran[c], m.ran[c], s.ran, m.ran)
		}
	}
	// What p.StrictDiagnostics checks, as an error the property shrinks.
	if d := s.p.Diagnostics(); len(d) > 0 {
		var b strings.Builder
		for _, x := range d {
			b.WriteString(x.String() + "; ")
		}
		return fmt.Errorf("unexpected diagnostics: %s", b.String())
	}
	return nil
}

func textInputProperty(t *homun.T) {
	parts := t.Draw("initial", gen.SliceOf(gen.OneOf(typedPalette...), 0, 3))
	initial := strings.Join(parts, "")
	cfg := stateful.Config[*tiSUT, tiModel]{
		MaxSteps:       28,
		NewSUT:         func() *tiSUT { return newTISUT(initial) },
		CloseSUT:       (*tiSUT).close,
		NewModel:       func() tiModel { return newTIModel(initial) },
		Actions:        tiActions(),
		CheckInvariant: checkTI,
		AfterStep: func(t *homun.T, _ *tiSUT, m tiModel) {
			t.Cover("ime_commit", 10, m.imeCommit)
			t.Cover("ime_cancel_or_blur", 8, m.imeCancelOrBlur)
			t.Cover("disabled_mid_ime", 1, m.disabledMidIME)
			t.Cover("function_key_shortcut_while_focused", 10, m.fkeyFocused)
			t.Cover("cmd_shortcut_while_focused", 10, m.cmdFocused)
		},
	}
	stateful.Property(cfg)(t)
}

// TestTextInputIMEShortcutStatefulHomun drives a focused, blurred and
// disabled TextInput with typing, compositions, editing keys, undo and the
// keys shortcuts sit on, against a reference editor and the shortcuts each
// key must run.
func TestTextInputIMEShortcutStatefulHomun(t *testing.T) {
	homun.Check(t, textInputProperty, homun.WithChecks(45), homun.WithPropID("textinput_ime_shortcut_stateful"))
}

func FuzzTextInputIMEShortcutStatefulHomun(f *testing.F) {
	homun.Fuzz(f, textInputProperty, homun.WithPropID("textinput_ime_shortcut_stateful"))
}
