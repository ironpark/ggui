package editlayout_test

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/ironpark/ggui/internal/fontsys"
	"github.com/ironpark/ggui/internal/textedit"
	"github.com/ironpark/ggui/internal/textlayout"
	"github.com/ironpark/ggui/internal/third_party/text"
	"github.com/ironpark/ggui/widget/internal/editlayout"
)

func testStyle(mode editlayout.Mode, width float64) (editlayout.Style, text.Face) {
	f := fontsys.Builtin()
	face := f.Face(14, 400, nil)
	return editlayout.Style{
		Key: editlayout.Key{
			Font:   f,
			Weight: 400,
			Size:   14,
		},
		Width: width,
		Mode:  mode,
	}, face
}

func oracleSpans(s string, style editlayout.Style, face text.Face) []textlayout.Span {
	switch style.Mode {
	case editlayout.OneLine:
		return []textlayout.Span{{Start: 0, End: len(s)}}
	case editlayout.BreakOnly:
		var out []textlayout.Span
		for start, line := range textlayout.Lines(s) {
			out = append(out, textlayout.Span{Start: start, End: start + len(line)})
		}
		return out
	default:
		return textlayout.WrapSpans(s, face, style.Width)
	}
}

func verifyWrap(t *testing.T, r *editlayout.Wrap, s string, style editlayout.Style, face text.Face) {
	t.Helper()
	want := oracleSpans(s, style, face)
	if r.LineCount() != len(want) {
		t.Fatalf("LineCount(%q) = %d, want %d\ngot:  %v\nwant: %v", s, r.LineCount(), len(want), r.AllSpans(), want)
	}
	for i, w := range want {
		if got := r.Span(i); got != w {
			t.Fatalf("Span(%d) for %q = %v, want %v", i, s, got, w)
		}
	}
	if !slices.Equal(r.AllSpans(), want) {
		t.Fatalf("AllSpans(%q) = %v, want %v", s, r.AllSpans(), want)
	}
	for pos := 0; pos <= len(s); pos++ {
		if got, w := r.LineOf(pos), textlayout.LineOf(want, pos); got != w {
			t.Fatalf("LineOf(%d) for %q = %d, want %d (spans=%v)", pos, s, got, w, want)
		}
	}
}

func TestLineTreeDifferentialEditsAndIMEOverlay(t *testing.T) {
	t.Parallel()
	tokens := []string{
		"a", "word ", "longword_wrapping_here ", "한글 ", "\n", "\r\n", "\r", "\v", "\f", "\u0085", "\u2028", "\u2029", "",
	}
	for tcIdx, tc := range []struct {
		name  string
		mode  editlayout.Mode
		width float64
	}{
		{"WrapWidth_120", editlayout.WrapWidth, 120},
		{"BreakOnly", editlayout.BreakOnly, 0},
		{"OneLine", editlayout.OneLine, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			rng := rand.New(rand.NewPCG(12345+uint64(tcIdx), 67890))
			style, face := testStyle(tc.mode, tc.width)
			var c editlayout.Cache
			c.Face = func() text.Face { return face }
			var ed textedit.Editor

			// Initial empty text.
			r := c.Wrap(ed.Text, style, &ed)
			verifyWrap(t, r, ed.Text, style, face)

			for step := range 150 {
				// Perform random editor mutation.
				op := rng.IntN(4)
				switch op {
				case 0: // insert at random valid boundary
					pos := ed.Snap(rng.IntN(len(ed.Text) + 1))
					ed.MoveTo(pos, false)
					ed.Replace(tokens[rng.IntN(len(tokens))])
				case 1: // replace random range
					a := ed.Snap(rng.IntN(len(ed.Text) + 1))
					b := ed.Snap(rng.IntN(len(ed.Text) + 1))
					ed.MoveTo(min(a, b), false)
					ed.MoveTo(max(a, b), true)
					ed.Replace(tokens[rng.IntN(len(tokens))])
				case 2: // backspace
					if len(ed.Text) > 0 {
						pos := ed.Snap(1 + rng.IntN(len(ed.Text)))
						ed.MoveTo(pos, false)
						ed.Backspace(false)
					}
				case 3: // undo
					ed.Undo()
				}
				r := c.Wrap(ed.Text, style, &ed)
				verifyWrap(t, r, ed.Text, style, face)

				// Simulate IME composition alternating between committed ed.Text and composed text.
				if step%3 == 0 {
					pos := ed.Snap(rng.IntN(len(ed.Text) + 1))
					comp := ed.Text[:pos] + "조합중" + tokens[rng.IntN(len(tokens))] + ed.Text[pos:]
					if comp != ed.Text {
						rComp := c.Wrap(comp, style, &ed)
						verifyWrap(t, rComp, comp, style, face)
						// Committed wrap must still be cached and exact!
						rBack := c.Wrap(ed.Text, style, &ed)
						if rBack != r {
							t.Fatalf("step %d: IME overlay evicted primary wrap", step)
						}
						verifyWrap(t, rBack, ed.Text, style, face)
						// Composed wrap must still be cached on alternation!
						rComp2 := c.Wrap(comp, style, &ed)
						if rComp2 != rComp {
							t.Fatalf("step %d: IME overlay lost on alternation", step)
						}
					}
				}
			}
		})
	}
}

func BenchmarkWrapSplice50KLines(b *testing.B) {
	style, face := testStyle(editlayout.BreakOnly, 0)
	var c editlayout.Cache
	c.Face = func() text.Face { return face }

	var sb strings.Builder
	for i := range 50_000 {
		fmt.Fprintf(&sb, "line %05d: the quick brown fox jumps over the lazy dog\n", i)
	}
	var ed textedit.Editor
	ed.SetText(sb.String())
	_ = c.Wrap(ed.Text, style, &ed)

	// Repeatedly insert and delete a character on line 0 (worst case for O(L) tail shift).
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		ed.MoveTo(5, false)
		if i%2 == 0 {
			ed.Replace("x")
		} else {
			ed.Backspace(false)
		}
		r := c.Wrap(ed.Text, style, &ed)
		_ = r.Span(0)
		_ = r.LineOf(5)
	}
}
