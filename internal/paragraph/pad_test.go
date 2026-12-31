package paragraph

import (
	"math"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/ironpark/ggui/internal/fontsys"
)

// runsOf is a paragraph of text cut into runs at cuts, byte offsets in
// ascending order, each run padded by the pad of its index in pads, the
// last pad repeating.
func runsOf(text string, cuts []int, pads ...float64) *Paragraph {
	st := Style{Font: fontsys.Builtin(), Size: 14}
	p := &Paragraph{Text: text, Base: st}
	start := 0
	for i, end := range append(cuts, len(text)) {
		if end <= start {
			continue
		}
		pad := 0.0
		if len(pads) > 0 {
			pad = pads[min(i, len(pads)-1)]
		}
		p.Runs = append(p.Runs, Run{Start: start, End: end, Style: st, Span: i, Pad: pad})
		start = end
	}
	return p
}

// A padded run takes its padding from the line on both sides: what follows
// it starts that much later, and the line is that much wider.
func TestARunsPaddingMakesRoomOnItsLine(t *testing.T) {
	t.Parallel()
	const text = "one two three"
	plain := runsOf(text, []int{4, 7})
	plain.Layout(0, false, 0, false)
	padded := runsOf(text, []int{4, 7}, 0, 6, 0)
	padded.Layout(0, false, 0, false)
	if got, want := padded.Size.W, plain.Size.W+12; math.Abs(got-want) > 1e-9 {
		t.Fatalf("the padded paragraph is %v wide, want the plain one's %v and 12", got, want)
	}
	a, b := plain.Lines[0].Pieces, padded.Lines[0].Pieces
	if len(b) != 3 || b[1].Before != 6 || b[1].After != 6 {
		t.Fatalf("pieces %+v, want the middle one padded by 6 on both sides", b)
	}
	if math.Abs(b[1].X-(a[1].X+6)) > 1e-9 || math.Abs(b[2].X-(a[2].X+12)) > 1e-9 {
		t.Fatalf("the padded run starts at %v and what follows at %v, want %v and %v", b[1].X, b[2].X, a[1].X+6, a[2].X+12)
	}
}

// A line breaks around padding as around the text it pads: a paragraph
// that fits its width by less than the padding wraps once it is padded.
func TestALineBreaksForARunsPadding(t *testing.T) {
	t.Parallel()
	const text = "alpha beta gamma"
	plain := runsOf(text, []int{6, 10})
	plain.Layout(0, false, 0, false)
	maxW := plain.Size.W + 4
	plain.Layout(maxW, true, 0, false)
	padded := runsOf(text, []int{6, 10}, 0, 6, 0)
	padded.Layout(maxW, true, 0, false)
	if len(plain.Lines) != 1 || len(padded.Lines) != 2 {
		t.Fatalf("%d plain lines and %d padded ones in %v, want 1 and 2", len(plain.Lines), len(padded.Lines), maxW)
	}
	for i, ln := range padded.Lines {
		if ln.Width > maxW+1e-9 {
			t.Fatalf("padded line %d is %v wide, over %v", i, ln.Width, maxW)
		}
	}
}

// A padded run that a line break cuts keeps its padding where it starts
// and where it ends, and has none across the cut: the pieces either side
// of the break are open there.
func TestAWrappedRunIsPaddedAtItsOwnEndsOnly(t *testing.T) {
	t.Parallel()
	const text = "see the quick brown fox jump over it"
	// The run is "the quick brown fox jump over", cut somewhere inside.
	p := runsOf(text, []int{4, 33}, 0, 8, 0)
	p.Layout(120, true, 0, false)
	if len(p.Lines) < 2 {
		t.Fatalf("%d lines, want the run wrapped", len(p.Lines))
	}
	var before, after int
	for li, ln := range p.Lines {
		for _, pc := range ln.Pieces {
			if ln.Styles[pc.Style].Run != 1 {
				if pc.Before != 0 || pc.After != 0 {
					t.Fatalf("line %d: an unpadded run's piece is padded: %+v", li, pc)
				}
				continue
			}
			starts, ends := ln.Start+pc.Start == 4, ln.Start+pc.End == 33
			if (pc.Before != 0) != starts || (pc.After != 0) != ends {
				t.Fatalf("line %d: piece %+v is padded where the run does not start or end (starts %v, ends %v)", li, pc, starts, ends)
			}
			if pc.Before != 0 {
				before++
			}
			if pc.After != 0 {
				after++
			}
		}
	}
	if before != 1 || after != 1 {
		t.Fatalf("the run is padded at %d starts and %d ends, want one of each", before, after)
	}
}

// A line cut to fit ends in "…" within its width with the padding counted:
// the padding before the run it is cut in is on the line, and the padding
// after that run, which the cut dropped, is not.
func TestACutLineFitsWithItsPadding(t *testing.T) {
	t.Parallel()
	const text = "a long padded run that does not fit"
	p := runsOf(text, []int{2}, 0, 10)
	for _, maxW := range []float64{60, 90, 140} {
		p.Layout(maxW, false, 0, true)
		ln := p.Lines[0]
		if ln.Width > maxW+1e-9 {
			t.Fatalf("cut to %v the line is %v wide", maxW, ln.Width)
		}
		for _, pc := range ln.Pieces {
			if pc.After != 0 {
				t.Fatalf("cut to %v a piece is padded after its end, which the cut dropped: %+v", maxW, pc)
			}
		}
	}
}

// Padding is before a run's first character in reading order: to the right
// of a right-to-left piece.
func TestPaddingFollowsTheDirectionAPieceIsReadIn(t *testing.T) {
	t.Parallel()
	const s = "שלום"
	st := []LineStyle{{Start: 0, End: len(s), Style: Style{Font: fontsys.Builtin(), Size: 14}, PadStart: 5}}
	ps := LayoutLine(s, st, true, "")
	if len(ps) != 1 || !ps[0].RTL || ps[0].Before != 0 || ps[0].After != 5 {
		t.Fatalf("pieces %+v, want one right-to-left piece padded by 5 on its right", ps)
	}
	if got, want := Width(ps), ps[0].W+5; math.Abs(got-want) > 1e-9 {
		t.Fatalf("the line is %v wide, want the piece's %v and its padding", got, want)
	}
}

// Whatever the text, however it is cut into runs and whatever pads them, a
// laid-out paragraph holds together: the pieces of a line follow one
// another with their padding between and none overlapping, a line is as
// wide as its pieces and padding, each run is padded at the ends of it a
// line shows and nowhere else, and the width a cut is fitted in grows with
// the text it holds.
func FuzzPaddedParagraphHoldsTogether(f *testing.F) {
	f.Add("one two three", uint8(4), uint8(7), 6.0, 0.0, 80.0, true, false, uint8(0), false, uint8(1))
	f.Add("see the quick brown fox jump over it", uint8(4), uint8(33), 8.0, 3.0, 120.0, true, false, uint8(0), false, uint8(2))
	f.Add("a long padded run that does not fit", uint8(2), uint8(20), 10.0, 0.0, 90.0, false, true, uint8(0), false, uint8(3))
	f.Add("abc שלום עולם def", uint8(4), uint8(12), 5.0, 2.0, 70.0, true, false, uint8(0), false, uint8(4))
	f.Add("한글 줄바꿈과 인라인 코드", uint8(7), uint8(20), 4.0, 4.0, 60.0, true, true, uint8(2), false, uint8(0))
	f.Add("line\nbreak\n\nhere", uint8(3), uint8(9), 2.5, 0.0, 30.0, true, false, uint8(1), false, uint8(1))
	// Bidi paragraph separators in a line that is reordered.
	f.Add("\u05e9\u05dc\u05d5\u05dd\x1e world \x1c\u05e2\u05d5\u05dc\u05dd\x1d", uint8(8), uint8(16), 3.0, 4.0, 60.0, true, false, uint8(0), false, uint8(4))
	f.Add("ab\rcd efgh\r\nij\u2028kl\u2029mn\u0085op\vqr\fst", uint8(1), uint8(13), 4.0, 0.0, 40.0, true, false, uint8(0), false, uint8(2))
	f.Add("שלום\rעולם abc\u2028def", uint8(4), uint8(20), 3.0, 5.0, 50.0, true, true, uint8(0), true, uint8(3))
	f.Add("streamed text and a caret", uint8(25), uint8(25), 0.0, 9.0, 70.0, true, false, uint8(0), true, uint8(2))
	f.Add("an icon in שלום the middle", uint8(11), uint8(11), 3.0, 16.0, 60.0, true, true, uint8(2), true, uint8(3))
	// Text the shaper once panicked on: a combining mark with nothing
	// before it, and glyphs an AAT font inserts before it reverses them.
	f.Add("\u064cs", uint8(7), uint8(92), 58.0, 3.0, 353.0, true, false, uint8(0), false, uint8(4))
	f.Add("\u055d\u09a2\u09bc\u09c2", uint8(16), uint8(107), 17.5, 2.0, 131.0, false, true, uint8(132), false, uint8(0))
	f.Fuzz(func(t *testing.T, text string, c1, c2 uint8, pad1, pad2, maxW float64, wrap, ellipsis bool, maxLines uint8, object bool, scale uint8) {
		if !utf8.ValidString(text) || len(text) > 200 {
			t.Skip()
		}
		for _, v := range [...]float64{pad1, pad2, maxW} {
			if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v > 1e4 {
				t.Skip()
			}
		}
		// Runs are cut at rune boundaries, as spans of whole strings are.
		cut := func(c uint8) int {
			i := min(int(c), len(text))
			for i < len(text) && !utf8.RuneStart(text[i]) {
				i++
			}
			return i
		}
		a, b := cut(c1), cut(c2)
		if a > b {
			a, b = b, a
		}
		p := runsOf(text, []int{a, b}, pad1, pad2, 0)
		if object {
			// A box pad2 wide set in the text at a, padded by pad1.
			text = text[:a] + ObjectText + text[a:]
			p = runsOf(text, []int{a, a + len(ObjectText)}, 0, pad1, 0)
			for i := range p.Runs {
				if r := &p.Runs[i]; r.Start == a {
					r.Object = &Object{W: pad2, Ascent: 10, Descent: 3}
				}
			}
		}
		// Measured at a display scale, fractional ones among them, a
		// paragraph holds together in logical pixels all the same.
		p.Scale = [...]float64{1, 1.25, 1.5, 1.75, 2}[scale%5]
		p.Layout(maxW, wrap, int(maxLines), ellipsis)

		const eps = 1e-6
		padOf := map[int]float64{}
		widest := 0.0
		for li := range p.Lines {
			ln := &p.Lines[li]
			if at, ok := covered(ln.S, ln.Pieces); !ok {
				t.Fatalf("line %d %q: no piece holds byte %d: %+v", li, ln.S, at, ln.Pieces)
			}
			x := 0.0
			for _, pc := range ln.Pieces {
				run := ln.Styles[pc.Style].Run
				if pc.Before < 0 || pc.After < 0 || pc.W < 0 {
					t.Fatalf("line %d: a piece with a negative measure: %+v", li, pc)
				}
				if st := ln.Styles[pc.Style]; pc.Object != (st.Object != nil) || pc.Object && pc.W != st.Object.W {
					t.Fatalf("line %d: piece %+v is not the box its style is: %+v", li, pc, st.Object)
				}
				if math.Abs(pc.X-(x+pc.Before)) > eps {
					t.Fatalf("line %d: piece %+v starts at %v, want %v after what is before it", li, pc, pc.X, x+pc.Before)
				}
				x = pc.X + pc.W + pc.After
				if run < 0 {
					if pc.Before != 0 || pc.After != 0 {
						t.Fatalf("line %d: a piece in the base style is padded: %+v", li, pc)
					}
					continue
				}
				r := p.Runs[run]
				for _, got := range [...]float64{pc.Before, pc.After} {
					if got != 0 && got != r.Pad {
						t.Fatalf("line %d: piece %+v is padded by %v, its run by %v", li, pc, got, r.Pad)
					}
				}
				padOf[run] += pc.Before + pc.After
			}
			if math.Abs(ln.Width-x) > eps {
				t.Fatalf("line %d is %v wide, its pieces and padding end at %v", li, ln.Width, x)
			}
			widest = max(widest, ln.Width)
			// The width a cut is fitted in never shrinks as it takes in
			// more text, and ends at the width a break is measured by.
			prefix := p.prefix(ln.Start, ln.End)
			last := 0.0
			for at := ln.Start; at <= ln.End; at++ {
				if at < len(text) && !utf8.RuneStart(text[at]) {
					continue
				}
				w := prefix(at)
				if w < last-eps {
					t.Fatalf("line %d: the width to %d is %v, less than the %v before it", li, at, w, last)
				}
				last = w
			}
			if whole := p.width(ln.Start, ln.End); math.Abs(last-whole) > 0.5 {
				t.Fatalf("line %d: its prefix ends at %v, its width is %v", li, last, whole)
			}
		}
		if math.Abs(p.Size.W-widest) > eps {
			t.Fatalf("the paragraph is %v wide, its widest line %v", p.Size.W, widest)
		}
		// A run is padded once at each of its ends that a line shows.
		for i, r := range p.Runs {
			want := 0.0
			for _, ln := range p.Lines {
				lo, hi := max(ln.Start, r.Start), min(ln.End, r.End)
				if lo >= hi {
					continue
				}
				// An end is shown where the run has no more past it
				// but what a line break left out.
				if lo == r.Start || lo == ln.Start && strings.Trim(text[r.Start:lo], " \t\n\v\f\r\u0085\u2028\u2029") == "" {
					want += r.Pad
				}
				if hi == r.End || hi == ln.End && strings.Trim(text[hi:r.End], " \t\n\v\f\r\u0085\u2028\u2029") == "" {
					want += r.Pad
				}
			}
			if math.Abs(padOf[i]-want) > eps {
				t.Fatalf("run %d (%d:%d, padded %v) has %v of padding on its lines, want %v", i, r.Start, r.End, r.Pad, padOf[i], want)
			}
		}
	})
}

// An object run is a box among the text: the line makes room for it as
// wide as it is whatever font its run names, grows to hold it, breaks
// around it as around a letter, and places a caret before and after it.
func TestALineCarriesAnObjectAmongItsText(t *testing.T) {
	t.Parallel()
	st := Style{Font: fontsys.Builtin(), Size: 14}
	text := "ab" + ObjectText + "cd"
	obj := &Object{W: 30, Ascent: 20, Descent: 6}
	p := &Paragraph{Text: text, Base: st, Runs: []Run{
		{Start: 0, End: 2, Style: st},
		{Start: 2, End: 2 + len(ObjectText), Style: st, Span: 1, Object: obj, Pad: 3},
		{Start: 2 + len(ObjectText), End: len(text), Style: st, Span: 2},
	}}
	p.Layout(0, false, 0, false)
	ln := p.Lines[0]
	if len(ln.Pieces) != 3 || !ln.Pieces[1].Object || ln.Pieces[1].W != 30 {
		t.Fatalf("pieces %+v, want the object between the text, 30 wide", ln.Pieces)
	}
	plain := &Paragraph{Text: "abcd", Base: st, Runs: []Run{{Start: 0, End: 4, Style: st}}}
	plain.Layout(0, false, 0, false)
	if got, want := ln.Width, plain.Lines[0].Width+36; math.Abs(got-want) > 0.5 {
		t.Fatalf("the line is %v wide, want its text's %v with the object's 30 and its padding's 6", got, want)
	}
	if ln.Ascent != 20 || ln.Descent != 6 {
		t.Fatalf("the line reaches %v above its baseline and %v below, want the object's 20 and 6", ln.Ascent, ln.Descent)
	}
	// The caret stands at either side of the box, never inside it: before
	// it, and after it and the padding that follows it, where "cd" starts.
	before, after := CaretX(ln.S, ln.Pieces, ln.Styles, 2), CaretX(ln.S, ln.Pieces, ln.Styles, 2+len(ObjectText))
	if math.Abs(after-before-33) > 1e-9 {
		t.Fatalf("the caret is at %v before the object and %v after it, want 33 apart", before, after)
	}
	// Too wide for the line with the object on it, the object goes to the
	// next line with the word it is part of, not off the edge.
	wrapped := &Paragraph{Text: "ab " + ObjectText, Base: st, Runs: []Run{
		{Start: 0, End: 3, Style: st},
		{Start: 3, End: 3 + len(ObjectText), Style: st, Span: 1, Object: obj},
	}}
	wrapped.Layout(35, true, 0, false)
	if len(wrapped.Lines) != 2 || !wrapped.Lines[1].Pieces[0].Object {
		t.Fatalf("%d lines, want the object wrapped to a second", len(wrapped.Lines))
	}
}

// A run whose last characters are the spaces a line break fell on, or the
// line break itself, ends on the line before the break: nothing more of it
// is shown, so its box closes there, with its padding. So does one whose
// first characters are those spaces start on the line after.
func TestARunEndsOnTheLineItsTrailingSpaceWasDroppedFrom(t *testing.T) {
	t.Parallel()
	for _, text := range []string{"run the tests now", "run\nthe tests now"} {
		// "run " or "run\n" is padded; the break falls after it.
		p := runsOf(text, []int{4}, 6, 0)
		p.Layout(40, true, 0, false)
		if len(p.Lines) < 2 || p.Lines[0].End != 3 {
			t.Fatalf("%q: lines %+v, want the first to end after \"run\"", text, p.Lines)
		}
		pc := p.Lines[0].Pieces[0]
		if pc.Before != 6 || pc.After != 6 {
			t.Fatalf("%q: the run is padded by %v and %v on its line, want 6 on both sides", text, pc.Before, pc.After)
		}
		if got, want := p.Lines[0].Width, pc.W+12; math.Abs(got-want) > 1e-9 {
			t.Fatalf("%q: the line is %v wide, want the run's %v with its padding", text, got, want)
		}
	}
	// " the" is padded and starts the second line, its space dropped.
	p := runsOf("run the tests now", []int{3, 7}, 0, 6, 0)
	p.Layout(40, true, 0, false)
	if len(p.Lines) < 2 || p.Lines[1].Start != 4 {
		t.Fatalf("lines %+v, want the second to start at \"the\"", p.Lines)
	}
	if pc := p.Lines[1].Pieces[0]; pc.Before != 6 || pc.After != 6 {
		t.Fatalf("the run is padded by %v and %v on its line, want 6 on both sides", pc.Before, pc.After)
	}
}

// covered reports whether the pieces of a line hold every byte of s once,
// and the first byte that none or two do when they do not.
func covered(s string, pieces []Piece) (at int, ok bool) {
	held := make([]int, len(s))
	for _, pc := range pieces {
		for i := pc.Start; i < pc.End; i++ {
			held[i]++
		}
	}
	for i, n := range held {
		if n != 1 {
			return i, false
		}
	}
	return 0, true
}

// A bidi paragraph separator in a line that is reordered ends no line: the
// text after it has its pieces, is measured and has a place for a caret.
// The algorithm stops at one, and the rest of the line once had no piece,
// so it was not drawn though the paragraph made room for it.
func TestALineIsLaidOutPastABidiParagraphSeparator(t *testing.T) {
	t.Parallel()
	st := Style{Font: fontsys.Builtin(), Size: 14}
	const shalom = "\u05e9\u05dc\u05d5\u05dd"
	for _, sep := range []string{"\x1c", "\x1d", "\x1e", "\r", "\u0085", "\u2029", "\n"} {
		for _, s := range []string{shalom + sep + " world", "abc" + sep + "def " + shalom, sep + shalom, shalom + sep, shalom + sep + sep + shalom} {
			for _, rtl := range []bool{false, true} {
				ps := LayoutLine(s, []LineStyle{{Start: 0, End: len(s), Style: st}}, rtl, "")
				if at, ok := covered(s, ps); !ok {
					t.Fatalf("%q, rtl %v: no piece holds byte %d: %+v", s, rtl, at, ps)
				}
				// The pieces follow one another across the line.
				x := 0.0
				for _, pc := range ps {
					if math.Abs(pc.X-x) > 1e-9 {
						t.Fatalf("%q, rtl %v: piece %+v starts at %v, want %v", s, rtl, pc, pc.X, x)
					}
					x += pc.W
				}
			}
		}
	}
	// What is before the separator is ordered as it was without what
	// follows, and what follows as it is alone: in a left-to-right line
	// the Hebrew word is first, read right to left, then " world".
	s := shalom + "\x1e world"
	ps := LayoutLine(s, []LineStyle{{Start: 0, End: len(s), Style: st}}, false, "")
	if len(ps) != 3 || !ps[0].RTL || ps[0].End != len(shalom) || ps[1].RTL || ps[2].RTL || ps[2].Start != len(shalom)+1 || ps[2].End != len(s) {
		t.Fatalf("%q is laid out as %+v, want the Hebrew word, the separator and \" world\"", s, ps)
	}
	alone := LayoutLine(" world", []LineStyle{{Start: 0, End: 6, Style: st}}, false, "")
	if ps[2].W != alone[0].W || ps[2].W == 0 {
		t.Fatalf("\" world\" after the separator is %v wide, alone %v", ps[2].W, alone[0].W)
	}
}

// Lines that objects make taller than their text is spaced are set no
// closer than the objects reach: one below another, each clear of the
// other, and inside the paragraph at its first line and its last when a
// line height is set. Their leading is less than nothing, and once took
// back the room the objects had made.
func TestLinesAnObjectMakesTallDoNotOverlap(t *testing.T) {
	t.Parallel()
	st := Style{Font: fontsys.Builtin(), Size: 14, LineHeight: 1.4}
	obj := &Object{W: 30, Ascent: 40, Descent: 10}
	n := len(ObjectText)
	text := ObjectText + "\n" + ObjectText + "\nabc"
	for _, lineBox := range []bool{false, true} {
		p := &Paragraph{Text: text, Base: st, LineBox: lineBox, Runs: []Run{
			{Start: 0, End: n, Style: st, Object: obj},
			{Start: n, End: n + 1, Style: st, Span: 1},
			{Start: n + 1, End: 2*n + 1, Style: st, Span: 2, Object: obj},
			{Start: 2*n + 1, End: len(text), Style: st, Span: 3},
		}}
		p.Layout(0, false, 0, false)
		if len(p.Lines) != 3 {
			t.Fatalf("%d lines, want 3", len(p.Lines))
		}
		a, b, c := &p.Lines[0], &p.Lines[1], &p.Lines[2]
		// Sums of metrics, which round as the machine adds them.
		const slack = 1e-9
		if a.Baseline < 40-slack {
			t.Errorf("line box %v: the first line's baseline is at %v, its object reaches 40 above it", lineBox, a.Baseline)
		}
		if got := b.Baseline - a.Baseline; got < 50-slack {
			t.Errorf("line box %v: two lines with an object 50 tall are %v apart", lineBox, got)
		}
		// The text below is clear of the object above it too.
		if got := c.Baseline - c.textAscent - b.Baseline; got < 10-slack {
			t.Errorf("line box %v: the text starts %v below the baseline of an object reaching 10 below it", lineBox, got)
		}
	}
	// Text alone is spaced as it was: by its line height.
	plain := &Paragraph{Text: "ab\ncd", Base: st, Runs: []Run{{Start: 0, End: 5, Style: st}}}
	plain.Layout(0, false, 0, false)
	if got := plain.Lines[1].Baseline - plain.Lines[0].Baseline; math.Abs(got-14*1.4) > 1e-9 {
		t.Fatalf("two lines of text are %v apart, want their line height %v", got, 14*1.4)
	}
}

// An object reaches where its baseline puts it: one that stands on the
// baseline reaches nothing below it, and one that hangs from it nothing
// above. Its line is as tall for it either way, and the lines around it
// and the paragraph's ends keep clear of all of it. They were set clear of
// an object only on a side it reached past zero.
func TestAnObjectOnOneSideOfItsBaselineKeepsItsRoom(t *testing.T) {
	t.Parallel()
	st := Style{Font: fontsys.Builtin(), Size: 14, LineHeight: 1.4}
	n := len(ObjectText)
	stands, hangs := &Object{W: 30, Ascent: 50}, &Object{W: 30, Descent: 50}
	for _, lineBox := range []bool{false, true} {
		for _, pair := range [][2]*Object{{stands, hangs}, {hangs, stands}, {stands, stands}, {hangs, hangs}} {
			text := ObjectText + "\n" + ObjectText
			p := &Paragraph{Text: text, Base: st, LineBox: lineBox, Runs: []Run{
				{Start: 0, End: n, Style: st, Object: pair[0]},
				{Start: n, End: n + 1, Style: st, Span: 1},
				{Start: n + 1, End: len(text), Style: st, Span: 2, Object: pair[1]},
			}}
			p.Layout(0, false, 0, false)
			a, b := &p.Lines[0], &p.Lines[1]
			top, mid, low, end := a.Baseline-pair[0].Ascent, a.Baseline+pair[0].Descent, b.Baseline-pair[1].Ascent, b.Baseline+pair[1].Descent
			if top < -1e-9 || low < mid-1e-9 || end > p.Size.H+1e-9 {
				t.Errorf("line box %v, %+v over %+v: the objects are at %v to %v and %v to %v in a paragraph %v tall", lineBox, *pair[0], *pair[1], top, mid, low, end, p.Size.H)
			}
		}
		// Beside text, which keeps its own half leading too.
		for _, o := range []*Object{stands, hangs} {
			text := "ab" + ObjectText
			p := &Paragraph{Text: text, Base: st, LineBox: lineBox, Runs: []Run{
				{Start: 0, End: 2, Style: st},
				{Start: 2, End: len(text), Style: st, Span: 1, Object: o},
			}}
			p.Layout(0, false, 0, false)
			ln := &p.Lines[0]
			if top, end := ln.Baseline-o.Ascent, ln.Baseline+o.Descent; top < -1e-9 || end > p.Size.H+1e-9 {
				t.Errorf("line box %v, %+v beside text: the object is at %v to %v in a paragraph %v tall", lineBox, *o, top, end, p.Size.H)
			}
		}
	}
}

// An object no taller than the line height, centred on its text, leaves
// lines with a line height set where they are without it: every line is
// a box that tall. The line's leading, which the object had used up, once
// gave way to its neighbour's, half of it too much.
func TestAnObjectAsTallAsTheLineHeightLeavesTheLinesInPlace(t *testing.T) {
	t.Parallel()
	st := Style{Font: fontsys.Builtin(), Size: 16, LineHeight: 22.0 / 16}
	m := st.Face(1).Metrics()
	middle := (m.HAscent - m.HDescent) / 2
	obj := &Object{W: 22, Ascent: 11 + middle, Descent: 11 - middle}
	n := len(ObjectText)
	text := "ab\ncd" + ObjectText + "\nef"
	p := &Paragraph{Text: text, Base: st, LineBox: true, Runs: []Run{
		{Start: 0, End: 5, Style: st},
		{Start: 5, End: 5 + n, Style: st, Span: 1, Object: obj},
		{Start: 5 + n, End: len(text), Style: st, Span: 2},
	}}
	p.Layout(0, false, 0, false)
	for i := 1; i < len(p.Lines); i++ {
		if got := p.Lines[i].Baseline - p.Lines[i-1].Baseline; math.Abs(got-22) > 1e-9 {
			t.Errorf("line %d is %v under the one before it, want the line height 22", i, got)
		}
	}
	if math.Abs(p.Size.H-66) > 1e-9 {
		t.Errorf("three lines are %v tall, want 66", p.Size.H)
	}
}
