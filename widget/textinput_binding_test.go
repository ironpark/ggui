package widget

import (
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
)

// An external write can reach an existing editor through its effect or the
// next input event, or reach a rebuilt one when it adopts the old editor.
func TestTextInputBindingSelection(t *testing.T) {
	for _, tc := range []struct {
		name, old, next                      string
		focused                              bool
		anchor, caret, wantAnchor, wantCaret int
	}{
		{"end", "가", "가나", true, 3, 3, 6, 6},
		{"unfocused end", "a", "abc", false, 1, 1, 3, 3},
		{"empty focused", "", "한", true, 0, 0, 3, 3},
		{"empty idle", "", "한", false, 0, 0, 0, 0},
		{"middle", "abc", "abcdef", true, 2, 2, 2, 2},
		{"reverse", "abcd", "가나", true, 4, 2, 3, 0},
		{"line break", "abcd", "a\r\nb", true, 2, 4, 1, 4},
		{"clear", "가", "", true, 3, 3, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			useFakeIME(t)
			for _, path := range []string{"observe", "input", "adopt"} {
				rt := reactive.NewRuntime()
				value := ggui.State(tc.old)
				var w *TextInputWidget
				dispose := rt.Root(func() {
					w = TextInput(value).Multiline()
				})
				defer dispose()
				w.inter.Focused = tc.focused
				w.ed.Anchor, w.ed.Caret = tc.anchor, tc.caret
				w.freeScroll = true
				f := w.ime.(*fakeIME)
				reactive.Set(value, tc.next)
				want := TextInputState{Text: tc.next, Anchor: tc.wantAnchor, Caret: tc.wantCaret, Focused: tc.focused}
				if got := w.EditingState(); got != want {
					t.Fatalf("%s preview %+v, want %+v", path, got, want)
				}
				switch path {
				case "observe":
					rt.Flush()
				case "input":
					w.syncFromBindingIfPending()
				case "adopt":
					prev := w
					rt.Root(func() {
						w = TextInput(value).Multiline()
					})
					w.Adopt(prev)
				}
				if w.ed.Text != tc.next || w.ed.Anchor != tc.wantAnchor || w.ed.Caret != tc.wantCaret || w.Focused() != tc.focused {
					t.Errorf("%s: %q selection (%d,%d) focused %t, want %+v", path, w.ed.Text, w.ed.Anchor, w.ed.Caret, w.Focused(), want)
				}
				if w.freeScroll || w.imeStart != 0 || w.imeEnd != len(tc.next) {
					t.Errorf("%s: scroll %t, IME range [%d,%d]", path, w.freeScroll, w.imeStart, w.imeEnd)
				}
				shouldRebase := path == "observe" || path == "adopt" && tc.focused
				if shouldRebase {
					lo, hi := min(tc.wantAnchor, tc.wantCaret), max(tc.wantAnchor, tc.wantCaret)
					wantContext := [2]string{tc.next[:lo], tc.next[hi:]}
					if len(f.rebased) != 1 || f.rebased[0] != wantContext {
						t.Errorf("%s: rebased %q, want %q", path, f.rebased, wantContext)
					}
				} else if len(f.rebased) != 0 {
					t.Errorf("%s: unexpected rebase %q", path, f.rebased)
				}
			}
		})
	}
}

func TestTextInputPreviewPreservesRedo(t *testing.T) {
	useFakeIME(t)
	value := ggui.State("가")
	w := TextInput(value)
	w.ed.Replace("나")
	if !w.ed.Undo() {
		t.Fatal("expected undo")
	}
	reactive.Set(value, "다라")
	for range 2 {
		if got := w.EditingState(); got.Text != "다라" || got.Caret != len("다라") {
			t.Fatalf("preview %+v", got)
		}
	}
	if w.ed.Text != "가" || !w.ed.Redo() || w.ed.Text != "가나" {
		t.Fatalf("preview changed editor or redo history: %q", w.ed.Text)
	}
}

func BenchmarkTextInputPendingSelection(b *testing.B) {
	value := ggui.State("한")
	w := TextInput(value)
	reactive.Set(value, "한글")
	b.ReportAllocs()
	for b.Loop() {
		w.EditingState()
	}
}

// An in-flight replacement owns the selected text until the observer or
// the new editor cancels it. A session read must not apply the write early.
func TestTextInputBindingDuringReplacement(t *testing.T) {
	for _, path := range []string{"observe", "adopt"} {
		t.Run(path, func(t *testing.T) {
			useFakeIME(t)
			rt := reactive.NewRuntime()
			value := ggui.State("한글")
			var w *TextInputWidget
			dispose := rt.Root(func() {
				w = TextInput(value)
			})
			defer dispose()
			w.inter.Focused = true
			f := w.ime.(*fakeIME)
			f.h.Session()
			f.h.ReplaceComposition("한", "ㄱ", "", len("ㄱ"))
			before := w.EditingState()
			if !before.Composing || before.Text != "한ㄱ" {
				t.Fatalf("preedit %+v", before)
			}
			w.OnChange(func(string) { t.Fatal("external write committed a user edit") })
			reactive.Set(value, "새로운")
			w.syncFromBindingIfPending()
			if got := w.EditingState(); got != before || f.cancelled != 0 || len(f.rebased) != 0 {
				t.Fatalf("pending write interrupted preedit: %+v", got)
			}
			if path == "adopt" {
				prev := w
				rt.Root(func() {
					w = TextInput(value).OnChange(func(string) { t.Fatal("adoption committed a user edit") })
				})
				w.Adopt(prev)
			} else {
				rt.Flush()
			}
			if w.ed.HasSelection() || w.ed.Caret != len("새로운") || len(f.rebased) != 1 || f.rebased[0] != [2]string{"새로운", ""} {
				t.Errorf("replacement selection leaked into new text: %+v, context %v", w.EditingState(), f.rebased)
			}
			if w.composition != "" || w.imeReplaced || w.ed.Text != "새로운" || reactive.Peek(value) != "새로운" || f.cancelled != 1 || len(f.rebased) != 1 || f.confirmed != 0 {
				t.Fatalf("after write: %+v, cancelled %d, confirmed %d, rebased %v", w.EditingState(), f.cancelled, f.confirmed, f.rebased)
			}
		})
	}
}

// A previous binding can still notify its observer after the replacement
// widget took ownership of the editor. It must not clear the new redo stack.
func TestTextInputAdoptOwnsRedo(t *testing.T) {
	useFakeIME(t)
	rt := reactive.NewRuntime()
	oldValue := ggui.State("가")
	var old, next *TextInputWidget
	dispose := rt.Root(func() {
		old = TextInput(oldValue)
		old.ed.Replace("나")
		if !old.ed.Undo() {
			t.Fatal("expected undo")
		}
		next = TextInput(ggui.State("가"))
	})
	defer dispose()
	next.Adopt(old)
	next.Adopt(old) // Multiple regions can offer the same predecessor.
	reactive.Set(oldValue, "다")
	rt.Flush()
	if !next.ed.Redo() || next.ed.Text != "가나" || next.ed.Caret != len("가나") {
		t.Fatalf("redo after rebuild: %q caret %d", next.ed.Text, next.ed.Caret)
	}
}

func TestTextInputExternalWriteBeforeDirectInput(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*TextInputWidget)
		want string
	}{
		{"replace", func(w *TextInputWidget) { w.Replace("!") }, "새!"},
		{"select", func(w *TextInputWidget) { w.Select(0, 0) }, "새"},
		{"accessibility", func(w *TextInputWidget) { w.Act(ggui.SemanticsAction{Kind: ggui.ActionSetSelection}) }, "새"},
		{"enter", func(w *TextInputWidget) { w.HandleKey(ggui.KeyEvent{Kind: ggui.KeyPress, Key: ggui.KeyEnter}) }, "새"},
		{"blur", func(w *TextInputWidget) { w.HandleKey(ggui.KeyEvent{Kind: ggui.KeyBlur}) }, "새"},
		{"pointer", func(w *TextInputWidget) {
			w.HandlePointer(ggui.PointerEvent{Kind: ggui.PointerDown, Button: ggui.MouseButtonLeft})
		}, "새"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			useFakeIME(t)
			rt := reactive.NewRuntime()
			value := ggui.State("가")
			var w *TextInputWidget
			dispose := rt.Root(func() {
				w = TextInput(value)
			})
			defer dispose()
			w.inter.Focused = true
			f := w.ime.(*fakeIME)
			f.show("ㄴ", len("ㄴ"))
			reactive.Set(value, "새")
			tc.edit(w)
			rt.Flush()
			if got := reactive.Peek(value); got != tc.want || w.ed.Text != tc.want || f.cancelled != 1 || w.composition != "" {
				t.Fatalf("binding %q editor %q preedit %q cancelled %d, want %q and one cancel", got, w.ed.Text, w.composition, f.cancelled, tc.want)
			}
		})
	}
}

func TestTextInputAdoptFirstFrameSelection(t *testing.T) {
	useFakeIME(t)
	value := ggui.State("한글")
	rebuild := ggui.State(false)
	var input *TextInputWidget
	p := ggui.ProbeBuilder(func() ggui.Widget {
		return ggui.Reactive(func() ggui.Widget {
			reactive.Get(rebuild)
			input = TextInput(value).Key("field")
			return input
		})
	}, ggui.Sz(200, 40))
	defer p.Close()
	p.Frame()
	input.Select(0, len("한"))
	reactive.Set(rebuild, true)
	node, ok := p.Semantics().Find(ggui.RoleTextField, "")
	if !ok || node.SelStart != 0 || node.SelEnd != len("한") {
		t.Fatalf("first frame selection [%d,%d], editor %+v", node.SelStart, node.SelEnd, input.EditingState())
	}
}
