// Copyright 2026 The ggfx Authors
// SPDX-License-Identifier: Apache-2.0

//go:build !js

package ime

import (
	"image"
	"slices"
	"testing"

	"github.com/ironpark/ggwd"
)

type fakeTarget struct {
	scale    float64
	enabled  bool
	enables  []bool
	rects    []image.Rectangle
	contexts []contextCall
	resets   []uint64
}

type contextCall struct {
	before, after string
	seq           uint64
}

func (f *fakeTarget) DeviceScaleFactor() float64 {
	if f.scale == 0 {
		return 1
	}
	return f.scale
}

func (f *fakeTarget) SetTextInputEnabled(enabled bool) {
	f.enabled = enabled
	f.enables = append(f.enables, enabled)
}

func (f *fakeTarget) SetTextInputRect(x, y, width, height float64) {
	f.rects = append(f.rects, image.Rect(int(x), int(y), int(x+width), int(y+height)))
}

func (f *fakeTarget) SetTextInputContextAt(before, after string, seq uint64) {
	f.contexts = append(f.contexts, contextCall{before: before, after: after, seq: seq})
}

func (f *fakeTarget) ResetTextInput(upToSeq uint64) {
	f.resets = append(f.resets, upToSeq)
}

type fakeEditor struct {
	text        string
	caret       int
	selAnchor   int
	comp        string
	compCaret   int
	imeReplaced bool
	changes     []string
	compCalls   int
	cancels     int
	commits     []string
	filter      func(string) string
}

func (e *fakeEditor) handler() Handler {
	return Handler{
		Session: func() (image.Rectangle, string, string) {
			lo, hi := min(e.selAnchor, e.caret), max(e.selAnchor, e.caret)
			return image.Rect(10, 20, 11, 36), e.text[:lo], e.text[hi:]
		},
		Composition: func(text string, caret int) {
			e.compCalls++
			if text == "" && e.imeReplaced {
				e.imeReplaced = false
				lo, hi := min(e.selAnchor, e.caret), max(e.selAnchor, e.caret)
				e.text = e.text[:lo] + e.text[hi:]
				e.selAnchor, e.caret = lo, lo
				e.changes = append(e.changes, e.text)
			}
			e.comp, e.compCaret = text, caret
		},
		ReplaceComposition: func(before, text, after string, caret int) {
			if text == "" {
				e.imeReplaced = false
				e.text = before + after
				e.selAnchor, e.caret = len(before), len(before)
				e.changes = append(e.changes, e.text)
				e.comp, e.compCaret = "", 0
				return
			}
			lo := len(before)
			hi := len(e.text) - len(after)
			e.selAnchor, e.caret = lo, hi
			e.imeReplaced = lo < hi
			e.comp, e.compCaret = text, caret
		},
		Commit: func(text string) {
			e.imeReplaced = false
			lo, hi := min(e.selAnchor, e.caret), max(e.selAnchor, e.caret)
			e.text = e.text[:lo] + text + e.text[hi:]
			e.selAnchor, e.caret = lo+len(text), lo+len(text)
			if e.filter != nil {
				e.text = e.filter(e.text)
				e.selAnchor, e.caret = len(e.text), len(e.text)
			}
			e.commits = append(e.commits, text)
			e.changes = append(e.changes, e.text)
		},
		Replace: func(before, text, after string) {
			e.imeReplaced = false
			e.text = before + text + after
			e.selAnchor, e.caret = len(before)+len(text), len(before)+len(text)
			e.commits = append(e.commits, text)
			e.changes = append(e.changes, e.text)
		},
		CancelComposition: func() {
			e.cancels++
			if e.imeReplaced {
				e.imeReplaced = false
				e.selAnchor = e.caret
			}
			e.comp, e.compCaret = "", 0
		},
	}
}

func TestDriverDirectDeliveryAndResetSeq(t *testing.T) {
	target := &fakeTarget{scale: 2}
	win := NewWindow(target)
	ed := &fakeEditor{text: "hello", caret: 5, selAnchor: 5}
	drv := NewDriver(ed.handler())

	caret := image.Rect(10, 20, 12, 36)
	drv.Update(win, caret)
	if !win.Enabled() || win.Owner() != drv {
		t.Fatalf("enabled=%v owner=%v, want true and drv", win.Enabled(), win.Owner())
	}
	if len(target.contexts) != 1 || target.contexts[0] != (contextCall{before: "hello", after: "", seq: 0}) {
		t.Fatalf("contexts = %+v", target.contexts)
	}

	// Repeated Update with unchanged caret and clean context does not re-push.
	drv.Update(win, caret)
	if len(target.contexts) != 1 || len(target.rects) != 1 {
		t.Fatalf("unexpected redundant sync: contexts=%d rects=%d", len(target.contexts), len(target.rects))
	}

	win.NoteSeq(7)
	drv.Composition(Composition{Text: "한", Start: len("한"), End: len("한"), Seq: 7})
	if !drv.Composing() || ed.comp != "한" {
		t.Fatalf("composing=%v comp=%q", drv.Composing(), ed.comp)
	}

	// Confirm commits active preedit once and resets native IME at seq 7.
	drv.Confirm()
	if drv.Composing() || ed.text != "hello한" {
		t.Fatalf("after Confirm: composing=%v text=%q", drv.Composing(), ed.text)
	}
	if !slices.Equal(target.resets, []uint64{7}) {
		t.Fatalf("resets = %v, want [7]", target.resets)
	}
}

func TestDriverThreeWayEmptyComposition(t *testing.T) {
	t.Run("commit replaces atomically in one change", func(t *testing.T) {
		target := &fakeTarget{}
		win := NewWindow(target)
		ed := &fakeEditor{text: "가ㅁ다", caret: len("가ㅁ"), selAnchor: len("가ㅁ")}
		drv := NewDriver(ed.handler())
		drv.Update(win, image.Rect(0, 0, 1, 16))

		// Replace "ㅁ" with marked "매".
		drv.Composition(Composition{
			Text:        "매",
			Start:       len("매"),
			End:         len("매"),
			Replacement: &ggwd.TextRange{Start: -len("ㅁ"), End: 0},
			Seq:         1,
		})
		if len(ed.changes) != 0 {
			t.Fatalf("premature changes during ReplaceComposition: %v", ed.changes)
		}

		// Commit "맥" -> exactly 1 change.
		drv.Text(Text{Text: "맥", Seq: 2})
		if ed.text != "가맥다" || ed.comp != "" {
			t.Fatalf("text=%q comp=%q, want 가맥다 / empty", ed.text, ed.comp)
		}
		if !slices.Equal(ed.changes, []string{"가맥다"}) {
			t.Fatalf("changes = %v, want [가맥다]", ed.changes)
		}
	})

	t.Run("user backspace deletion removes replaced span", func(t *testing.T) {
		target := &fakeTarget{}
		win := NewWindow(target)
		ed := &fakeEditor{text: "한글다", caret: len("한글"), selAnchor: len("한글")}
		drv := NewDriver(ed.handler())
		drv.Update(win, image.Rect(0, 0, 1, 16))

		drv.Composition(Composition{
			Text:        "그",
			Start:       len("그"),
			End:         len("그"),
			Replacement: &ggwd.TextRange{Start: -len("글"), End: 0},
			Seq:         1,
		})
		// Case B1: Done=true with Deleted=true (e.g. macOS setMarkedText("") on Backspace).
		drv.Composition(Composition{Text: "", Done: true, Deleted: true, Seq: 2})
		if ed.text != "한다" {
			t.Fatalf("after deleted empty composition text = %q, want 한다", ed.text)
		}

		// Case B2: Done=true with explicit Replacement and empty text.
		ed.text, ed.caret, ed.selAnchor = "가나다", len("가나"), len("가나")
		drv.Composition(Composition{
			Text:        "",
			Done:        true,
			Replacement: &ggwd.TextRange{Start: -len("나"), End: 0},
			Seq:         3,
		})
		if ed.text != "가다" {
			t.Fatalf("after replacement empty composition text = %q, want 가다", ed.text)
		}
	})

	t.Run("cancel and done-without-delete preserve original text", func(t *testing.T) {
		target := &fakeTarget{}
		win := NewWindow(target)
		ed := &fakeEditor{text: "가나다", caret: len("가나"), selAnchor: len("가나")}
		drv := NewDriver(ed.handler())
		drv.Update(win, image.Rect(0, 0, 1, 16))

		// Platform Done without Deleted or Replacement (cancel / reset / blur).
		drv.Composition(Composition{
			Text:        "너",
			Start:       len("너"),
			End:         len("너"),
			Replacement: &ggwd.TextRange{Start: -len("나"), End: 0},
			Seq:         1,
		})
		drv.Composition(Composition{Text: "", Done: true, Seq: 2})
		if ed.text != "가나다" || ed.comp != "" || ed.selAnchor != ed.caret {
			t.Fatalf("after cancel Done: text=%q comp=%q sel=%d..%d", ed.text, ed.comp, ed.selAnchor, ed.caret)
		}

		// Explicit Cancel().
		win.NoteSeq(5)
		drv.Composition(Composition{
			Text:        "너",
			Start:       len("너"),
			End:         len("너"),
			Replacement: &ggwd.TextRange{Start: -len("나"), End: 0},
			Seq:         5,
		})
		drv.Cancel()
		if ed.text != "가나다" || ed.comp != "" || ed.selAnchor != ed.caret {
			t.Fatalf("after Cancel(): text=%q comp=%q sel=%d..%d", ed.text, ed.comp, ed.selAnchor, ed.caret)
		}
		if !slices.Equal(target.resets, []uint64{5}) {
			t.Fatalf("resets = %v, want [5]", target.resets)
		}
	})
}

func TestWindowEndFrameContextRetryOnStaleSeq(t *testing.T) {
	target := &fakeTarget{}
	win := NewWindow(target)
	ed := &fakeEditor{text: "ab", caret: 2, selAnchor: 2}
	drv := NewDriver(ed.handler())

	win.NoteSeq(10)
	drv.Update(win, image.Rect(0, 0, 1, 16))
	// Frame 1: app Backspace deletes 'b' -> Rebase("a", "") pushed with seq 10.
	ed.text, ed.caret, ed.selAnchor = "a", 1, 1
	drv.Rebase("a", "")
	win.EndFrame()
	if got := target.contexts[len(target.contexts)-1]; got != (contextCall{before: "a", after: "", seq: 10}) {
		t.Fatalf("initial rebase push = %+v", got)
	}
	pushesBefore := len(target.contexts)

	// Frame 2: user had typed "ㄱ" (seq 11) before SetTextInputContextAt(seq 10) landed,
	// so ggwd dropped seq 10. While composing, EndFrame defers the retry.
	win.NoteSeq(11)
	drv.Composition(Composition{Text: "ㄱ", Start: len("ㄱ"), End: len("ㄱ"), Seq: 11})
	win.EndFrame()
	if len(target.contexts) != pushesBefore {
		t.Fatalf("EndFrame pushed during active composition: %+v", target.contexts)
	}

	// Frame 3: commit "가" (seq 12) finishes composition -> EndFrame re-pushes latest context with seq 12.
	win.NoteSeq(12)
	drv.Text(Text{Text: "가", Seq: 12})
	win.EndFrame()
	if len(target.contexts) != pushesBefore+1 {
		t.Fatalf("expected EndFrame retry push, contexts = %+v", target.contexts)
	}
	if got := target.contexts[len(target.contexts)-1]; got != (contextCall{before: "a가", after: "", seq: 12}) {
		t.Fatalf("retry push = %+v, want {a가 '' 12}", got)
	}

	// Two clean frames without newer seq clear pending; subsequent frames do not push.
	win.EndFrame()
	win.EndFrame()
	win.NoteSeq(13)
	win.EndFrame()
	if len(target.contexts) != pushesBefore+1 {
		t.Fatalf("unexpected push after clean frames settled: %+v", target.contexts)
	}
}

func TestWindowCaretOcclusionScaleAndDisable(t *testing.T) {
	target := &fakeTarget{scale: 1}
	win := NewWindow(target)
	ed := &fakeEditor{text: "x", caret: 1, selAnchor: 1}
	drv := NewDriver(ed.handler())

	r := image.Rect(10, 20, 12, 36)
	drv.Update(win, r)
	win.SetCaret(r, true)
	if got := target.rects[len(target.rects)-1]; got != (image.Rectangle{}) {
		t.Fatalf("occluded rect = %v, want empty", got)
	}

	// Scale change while visible re-sends the rect.
	target.scale = 2
	win.SetCaret(r, false)
	if got := target.rects[len(target.rects)-1]; got != r {
		t.Fatalf("unoccluded rect = %v, want %v", got, r)
	}

	drv.Composition(Composition{Text: "ㄱ", Start: 3, End: 3, Seq: 1})
	win.Disable()
	if win.Enabled() || win.Owner() != nil || drv.Composing() || ed.cancels != 1 {
		t.Fatalf("Disable did not cleanly tear down: enabled=%v owner=%v composing=%v cancels=%d",
			win.Enabled(), win.Owner(), drv.Composing(), ed.cancels)
	}
}

func TestSnapSurroundingOffsetUTF8(t *testing.T) {
	// "가" is 3 bytes: [0, 1) snaps start down to 0 and end up to 3.
	if got := snapSurroundingOffset("가", "", 1, false); got != 0 {
		t.Fatalf("floor(1) = %d, want 0", got)
	}
	if got := snapSurroundingOffset("가", "", 1, true); got != 3 {
		t.Fatalf("ceil(1) = %d, want 3", got)
	}
	// 4-byte emoji in after text.
	if got := snapSurroundingOffset("a", "😀b", 3, false); got != 1 {
		t.Fatalf("floor(3 in emoji) = %d, want 1", got)
	}
	if got := snapSurroundingOffset("a", "😀b", 3, true); got != 5 {
		t.Fatalf("ceil(3 in emoji) = %d, want 5", got)
	}
}

func TestDriverCommitSkipsRedundantContextPushAndEmptyComposition(t *testing.T) {
	target := &fakeTarget{}
	win := NewWindow(target)
	ed := &fakeEditor{text: "", caret: 0, selAnchor: 0}
	drv := NewDriver(ed.handler())

	caret := image.Rect(0, 0, 1, 16)
	drv.Update(win, caret)
	if len(target.contexts) != 1 {
		t.Fatalf("initial contexts = %d, want 1", len(target.contexts))
	}

	// Plain ASCII commits without filter must not trigger extra SetTextInputContextAt
	// hops or redundant Composition("", 0) calls.
	win.NoteSeq(1)
	drv.Text(Text{Text: "a", Seq: 1})
	drv.Update(win, caret)
	win.NoteSeq(2)
	drv.Text(Text{Text: "b", Seq: 2})
	drv.Update(win, caret)
	if len(target.contexts) != 1 {
		t.Fatalf("plain commits pushed context %d times, want 1 (%+v)", len(target.contexts), target.contexts)
	}
	if ed.compCalls != 0 {
		t.Fatalf("plain commits called Composition %d times, want 0", ed.compCalls)
	}

	// Filtered commit that diverges from expected surrounding text MUST push updated context.
	ed.filter = func(s string) string { return "ab" }
	win.NoteSeq(3)
	drv.Text(Text{Text: "9", Seq: 3})
	drv.Update(win, caret)
	if len(target.contexts) != 2 {
		t.Fatalf("filtered commit contexts = %+v, want 2 pushes", target.contexts)
	}
	if got := target.contexts[1]; got != (contextCall{before: "ab", after: "", seq: 3}) {
		t.Fatalf("filtered context push = %+v, want {ab '' 3}", got)
	}
}

func TestDriverReplacedTextMismatchGuard(t *testing.T) {
	t.Run("matching ReplacedText replaces normally", func(t *testing.T) {
		target := &fakeTarget{}
		win := NewWindow(target)
		ed := &fakeEditor{text: "가다", caret: len("가다"), selAnchor: len("가다")}
		drv := NewDriver(ed.handler())
		drv.Update(win, image.Rect(0, 0, 1, 16))

		win.NoteSeq(1)
		drv.Text(Text{
			Text:         "담",
			Replacement:  &ggwd.TextRange{Start: -len("다"), End: 0},
			ReplacedText: "다",
			Seq:          1,
		})
		if ed.text != "가담" {
			t.Fatalf("text = %q, want 가담", ed.text)
		}
	})

	t.Run("mismatched ReplacedText after Backspace inserts safely without deleting wrong rune", func(t *testing.T) {
		target := &fakeTarget{}
		win := NewWindow(target)
		ed := &fakeEditor{text: "가다", caret: len("가다"), selAnchor: len("가다")}
		drv := NewDriver(ed.handler())
		caret := image.Rect(0, 0, 1, 16)
		drv.Update(win, caret)
		pushesBefore := len(target.contexts)

		// App Backspace deleted "다" leaving "가", while main thread still built
		// Replacement{-3, 0} expecting to replace "다".
		ed.text, ed.caret, ed.selAnchor = "가", len("가"), len("가")
		win.NoteSeq(2)
		drv.Text(Text{
			Text:         "담",
			Replacement:  &ggwd.TextRange{Start: -3, End: 0},
			ReplacedText: "다",
			Seq:          2,
		})
		if ed.text != "가담" {
			t.Fatalf("text = %q, want 가담 (must not delete 가)", ed.text)
		}
		// Mismatch marks context dirty so next Update pushes updated context.
		drv.Update(win, caret)
		if len(target.contexts) != pushesBefore+1 {
			t.Fatalf("expected context resync after mismatch, contexts = %+v", target.contexts)
		}
		if got := target.contexts[len(target.contexts)-1]; got != (contextCall{before: "가담", after: "", seq: 2}) {
			t.Fatalf("resynced context = %+v, want {가담 '' 2}", got)
		}
	})

	t.Run("mismatched empty Composition deletion does not delete wrong rune", func(t *testing.T) {
		target := &fakeTarget{}
		win := NewWindow(target)
		ed := &fakeEditor{text: "가", caret: len("가"), selAnchor: len("가")}
		drv := NewDriver(ed.handler())
		drv.Update(win, image.Rect(0, 0, 1, 16))

		win.NoteSeq(3)
		drv.Composition(Composition{
			Text:         "",
			Done:         true,
			Replacement:  &ggwd.TextRange{Start: -3, End: 0},
			ReplacedText: "다",
			Seq:          3,
		})
		if ed.text != "가" {
			t.Fatalf("mismatched empty composition deleted wrong rune: text = %q, want 가", ed.text)
		}
	})

	t.Run("mismatched empty Text while imeReplaced active preserves original text", func(t *testing.T) {
		target := &fakeTarget{}
		win := NewWindow(target)
		ed := &fakeEditor{text: "가나다", caret: len("가나"), selAnchor: len("가나")}
		drv := NewDriver(ed.handler())
		drv.Update(win, image.Rect(0, 0, 1, 16))

		// Enter replaced composition selecting "나".
		drv.Composition(Composition{
			Text:        "너",
			Start:       len("너"),
			End:         len("너"),
			Replacement: &ggwd.TextRange{Start: -len("나"), End: 0},
			Seq:         1,
		})
		// Empty Text with mismatched ReplacedText must cancelLocal, preserving "가나다".
		drv.Text(Text{
			Text:         "",
			Replacement:  &ggwd.TextRange{Start: -len("나"), End: 0},
			ReplacedText: "마",
			Seq:          2,
		})
		if ed.text != "가나다" || ed.comp != "" || ed.selAnchor != ed.caret {
			t.Fatalf("mismatched empty Text mutated replaced text: text=%q comp=%q sel=%d..%d",
				ed.text, ed.comp, ed.selAnchor, ed.caret)
		}
	})
}

func TestDriverVirtualSelectionAndCRLFReplacement(t *testing.T) {
	t.Run("forward and backward non-empty selection ab[XY]cd + {+1,+2}", func(t *testing.T) {
		for _, tc := range []struct {
			name   string
			anchor int
			caret  int
		}{
			{"forward", 2, 4},
			{"backward", 4, 2},
		} {
			t.Run(tc.name, func(t *testing.T) {
				target := &fakeTarget{}
				win := NewWindow(target)
				ed := &fakeEditor{text: "abXYcd", selAnchor: tc.anchor, caret: tc.caret}
				drv := NewDriver(ed.handler())
				drv.Update(win, image.Rect(0, 0, 1, 16))

				win.NoteSeq(1)
				drv.Text(Text{
					Text:         "Z",
					Replacement:  &ggwd.TextRange{Start: 1, End: 2},
					ReplacedText: "d",
					Seq:          1,
				})
				if ed.text != "abcZ" {
					t.Fatalf("%s ab[XY]cd + {+1,+2} 'Z' = %q, want abcZ", tc.name, ed.text)
				}
			})
		}
	})

	t.Run("before selection {-6,-3} on multibyte text", func(t *testing.T) {
		target := &fakeTarget{}
		win := NewWindow(target)
		ed := &fakeEditor{text: "가나XY다", selAnchor: len("가나"), caret: len("가나XY")}
		drv := NewDriver(ed.handler())
		drv.Update(win, image.Rect(0, 0, 1, 16))

		drv.Text(Text{
			Text:         "라",
			Replacement:  &ggwd.TextRange{Start: -6, End: -3},
			ReplacedText: "가",
			Seq:          1,
		})
		if ed.text != "라나다" {
			t.Fatalf("before selection {-6,-3} = %q, want 라나다", ed.text)
		}
	})

	t.Run("Hangul 3-byte and emoji 4-byte mid-rune floor/ceil", func(t *testing.T) {
		target := &fakeTarget{}
		win := NewWindow(target)
		ed := &fakeEditor{text: "가😀", selAnchor: 0, caret: 0}
		drv := NewDriver(ed.handler())
		drv.Update(win, image.Rect(0, 0, 1, 16))

		drv.Text(Text{Text: "X", Replacement: &ggwd.TextRange{Start: 1, End: 2}, Seq: 1})
		if ed.text != "X😀" {
			t.Fatalf("Hangul mid-rune [1,2) -> %q, want X😀", ed.text)
		}
		ed.text, ed.selAnchor, ed.caret = "가😀", 0, 0
		drv.Text(Text{Text: "Y", Replacement: &ggwd.TextRange{Start: 4, End: 5}, Seq: 2})
		if ed.text != "가Y" {
			t.Fatalf("Emoji mid-rune [4,5) -> %q, want 가Y", ed.text)
		}
	})

	t.Run("CRLF boundary snapping", func(t *testing.T) {
		target := &fakeTarget{}
		win := NewWindow(target)
		ed := &fakeEditor{text: "a\r\nb", selAnchor: len("a\r\nb"), caret: len("a\r\nb")}
		drv := NewDriver(ed.handler())
		drv.Update(win, image.Rect(0, 0, 1, 16))

		drv.Text(Text{Text: " ", Replacement: &ggwd.TextRange{Start: -2, End: -1}, Seq: 1})
		if ed.text != "a b" {
			t.Fatalf("CRLF [-2,-1) -> %q, want 'a b'", ed.text)
		}
		if got := snapCaret("a\r\nb", 2); got != 1 {
			t.Fatalf("snapCaret CRLF(2) = %d, want 1", got)
		}
	})
}

func TestDriverUpdateCancelsPreviousComposingOwner(t *testing.T) {
	t.Run("switching while previous driver is composing cancels and resets IME", func(t *testing.T) {
		target := &fakeTarget{}
		win := NewWindow(target)
		edA := &fakeEditor{text: "hello", caret: 5, selAnchor: 5}
		edB := &fakeEditor{text: "world", caret: 5, selAnchor: 5}
		drvA := NewDriver(edA.handler())
		drvB := NewDriver(edB.handler())

		drvA.Update(win, image.Rect(0, 0, 1, 16))
		win.NoteSeq(4)
		drvA.Composition(Composition{Text: "한", Start: len("한"), End: len("한"), Seq: 4})
		if !drvA.Composing() || edA.comp != "한" {
			t.Fatalf("drvA not composing: composing=%v comp=%q", drvA.Composing(), edA.comp)
		}

		// Directly switch ownership to drvB without Disable or drvA.Cancel.
		drvB.Update(win, image.Rect(0, 30, 1, 46))

		if drvA.Composing() || edA.comp != "" || edA.cancels != 1 {
			t.Fatalf("drvA composition not cancelled: composing=%v comp=%q cancels=%d",
				drvA.Composing(), edA.comp, edA.cancels)
		}
		if win.Owner() != drvB {
			t.Fatalf("win.Owner() = %p, want drvB (%p)", win.Owner(), drvB)
		}
		if !slices.Equal(target.resets, []uint64{4}) {
			t.Fatalf("target.resets = %v, want [4]", target.resets)
		}
		if len(target.contexts) < 2 || target.contexts[len(target.contexts)-1].before != "world" {
			t.Fatalf("drvB context not pushed: %+v", target.contexts)
		}
	})

	t.Run("switching from idle driver does not emit spurious ResetTextInput", func(t *testing.T) {
		target := &fakeTarget{}
		win := NewWindow(target)
		edA := &fakeEditor{text: "a", caret: 1, selAnchor: 1}
		edB := &fakeEditor{text: "b", caret: 1, selAnchor: 1}
		drvA := NewDriver(edA.handler())
		drvB := NewDriver(edB.handler())

		drvA.Update(win, image.Rect(0, 0, 1, 16))
		drvB.Update(win, image.Rect(0, 30, 1, 46))
		if len(target.resets) != 0 {
			t.Fatalf("idle switch triggered ResetTextInput: %v", target.resets)
		}
		if win.Owner() != drvB {
			t.Fatalf("win.Owner() = %p, want drvB", win.Owner())
		}
	})
}
