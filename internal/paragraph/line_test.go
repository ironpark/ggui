package paragraph

import (
	"image/color"
	"math"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"unicode"
	"unsafe"

	"github.com/ggstaxx/ggfx"
	"github.com/ironpark/ggui/internal/fontsys"
	"github.com/ironpark/ggui/internal/grapheme"
	"github.com/ironpark/ggui/internal/third_party/text"
	"github.com/ironpark/ggui/internal/third_party/typesetting/bidi"
	"github.com/ironpark/ggui/internal/xutil"
	"golang.org/x/image/font/gofont/goregular"
)

// Even changing a test's own font bumps the process-wide ConfigGen. Call
// serialFontConfig before configuring a font or checking cache reuse. Setenv
// rejects t.Parallel in either order and restores the marker at cleanup.
// Use fresh fonts and restore any shared chain with t.Cleanup. Rewinding
// ConfigGen could make stale cache entries valid again.
func serialFontConfig(t *testing.T) {
	t.Helper()
	t.Setenv("GGUI_TEST_FONT_CONFIG", t.Name())
}

func TestVisualOrderAppliesRuleL2(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		levels []bidi.Level
		want   []int
	}{
		{[]bidi.Level{0, 1, 1, 0}, []int{0, 2, 1, 3}},
		{[]bidi.Level{1, 1, 1}, []int{2, 1, 0}},
		{[]bidi.Level{1, 2, 1}, []int{2, 1, 0}},
		{[]bidi.Level{1, 2, 2, 1}, []int{3, 1, 2, 0}},
		{[]bidi.Level{0, 0}, []int{0, 1}},
	} {
		if got := visualOrder(tc.levels); !slices.Equal(got, tc.want) {
			t.Errorf("visualOrder(%v) = %v, want %v", tc.levels, got, tc.want)
		}
	}
}

func oneStyle(s string) []LineStyle {
	return []LineStyle{{Start: 0, End: len(s), Style: Style{Font: fontsys.Builtin(), Size: 14}}}
}

func TestLayoutLineOrdersRunsByDirection(t *testing.T) {
	t.Parallel()
	s := "abc שלום"
	ltr := LayoutLine(s, oneStyle(s), false, "")
	if len(ltr) != 2 || ltr[0].RTL || !ltr[1].RTL || s[ltr[0].Start:ltr[0].End] != "abc " {
		t.Fatalf("LTR pieces %+v, want \"abc \" then the Hebrew", ltr)
	}
	rtl := LayoutLine(s, oneStyle(s), true, "")
	if len(rtl) != 2 || !rtl[0].RTL || rtl[1].RTL || s[rtl[1].Start:rtl[1].End] != "abc" {
		t.Fatalf("RTL pieces %+v, want the Hebrew on the left and \"abc\" on the right", rtl)
	}
	if rtl[0].X != 0 || math.Abs(rtl[1].X-rtl[0].W) > 1e-9 {
		t.Fatalf("pieces do not abut: %+v", rtl)
	}
	// Inside a right-to-left piece the text runs leftwards.
	p := &rtl[0]
	if a, b := p.OffsetX(s, oneStyle(s), p.Start), p.OffsetX(s, oneStyle(s), p.End); a <= b {
		t.Fatalf("Hebrew starts at x %v and ends at %v, want it to run leftwards", a, b)
	}
	// The Hebrew's first letter is at its right edge, under the RTL caret.
	if got := CaretAt(s, rtl, oneStyle(s), Width(rtl)+5); got != 3 {
		t.Fatalf("past the right edge the caret is at %d, want the end of abc (3)", got)
	}
}

func TestLatinTextNeedsNoReordering(t *testing.T) {
	t.Parallel()
	if NeedsBidi("hello, world 123", false) {
		t.Fatal("plain Latin text in a left-to-right paragraph was reordered")
	}
	if !NeedsBidi("hello", true) || !NeedsBidi("x مرحبا", false) {
		t.Fatal("text that needs reordering was left alone")
	}
}

func TestShapingLanguage(t *testing.T) {
	t.Parallel()
	if got := shapingLanguage("", "مرحبا").String(); got != "und-Arab" {
		t.Fatalf("Arabic sample gave %q", got)
	}
	if got := shapingLanguage("he-IL", "x").String(); got != "he-IL" {
		t.Fatalf("explicit language gave %q", got)
	}
}

// TestRightToLeftFallbackRunsAreReversed checks a Hebrew phrase set in a
// font without Hebrew: each word comes from the fallback, the space from
// the font itself, and the words must still run right to left.
func TestRightToLeftFallbackRunsAreReversed(t *testing.T) {
	serialFontConfig(t)
	const path = "/System/Library/Fonts/SFHebrew.ttf"
	if _, err := os.Stat(path); err != nil {
		t.Skip("no Hebrew system font")
	}
	he, err := fontsys.LoadFile(path)
	if err != nil {
		t.Skip(err)
	}
	he.SetNoFallback()
	f, err := fontsys.Load(goregular.TTF)
	if err != nil {
		t.Fatal(err)
	}
	f.AddFallbacks(he)
	s := "שלום עולם"
	ps := LayoutLine(s, []LineStyle{{Start: 0, End: len(s), Style: Style{Font: f, Size: 14}}}, true, "he")
	if len(ps) != 1 || !ps[0].RTL {
		t.Fatalf("pieces %+v, want one right-to-left piece", ps)
	}
	segs := ps[0].segs
	if len(segs) != 3 || segs[0].face != 1 || segs[1].face != 0 || segs[2].face != 1 {
		t.Fatalf("segs %+v, want the fallback, the space in the font, the fallback", segs)
	}
	first := ps[0].OffsetX(s, []LineStyle{{Start: 0, End: len(s), Style: Style{Font: f, Size: 14}}}, 0)
	if math.Abs(first-ps[0].W) > 1e-6 {
		t.Fatalf("the first word starts at %v, want the right edge %v", first, ps[0].W)
	}
}

// Chains at two sizes each find the system fonts in the order their own
// picks need them, so a segment measured with one is drawn with the face
// the other picks for it, not the face at its index there.
func TestARightToLeftSegmentDrawsInItsOwnFontAtAnotherSize(t *testing.T) {
	f := fontsys.Builtin()
	tag := newShapeLang("", "שלום").tag
	measured := newRTLChain(f, 14, 400, 0, nil, tag)
	own := len(measured.faces)
	hebrew, arabic := "שלום", "مرحبا"
	if measured.pick(hebrew) < own || measured.pick(arabic) < own {
		t.Skip("the built-in font draws Hebrew or Arabic itself, or no system font does")
	}
	segs, _ := rtlSegs(arabic, 0, measured, 1)
	drawn := newRTLChain(f, 28, 400, 0, nil, tag) // has found no system font yet
	for _, sg := range segs {
		seg := arabic[sg.Start:sg.End]
		face, rtl := drawn.faceOf(seg)
		if !rtl {
			t.Fatalf("segment %q reported non-RTL face", seg)
		}
		font := measured.picker.Font(sg.face).Font
		j := slices.IndexFunc(drawn.faces, func(f text.Face) bool { return f == face })
		if j < 0 || drawn.picker.Font(j).Font != font {
			t.Fatalf("segment %q drawn in another font than it was measured in", seg)
		}
	}
}

func TestRTLChainFaceOfLazyFaceReportsRTL(t *testing.T) {
	serialFontConfig(t)
	const path = "/System/Library/Fonts/SFHebrew.ttf"
	if _, err := os.Stat(path); err != nil {
		t.Skip("no Hebrew system font")
	}
	he, err := fontsys.LoadFile(path)
	if err != nil {
		t.Skip(err)
	}
	he.SetNoFallback()
	chain := newRTLChain(he, 14, 400, 0, nil, newShapeLang("he", "שלום").tag)
	face, rtl := chain.faceOf("שלום")
	if !rtl {
		t.Fatalf("file-loaded RTL face %T reported rtl=false", face)
	}
	if _, ok := face.(*text.LazyFace); !ok {
		t.Logf("note: face type is %T", face)
	}
}

func TestShapeLangsCacheBounded(t *testing.T) {
	// Populate a fresh cache without evicting other tests' language tags.
	shapeLangs.Lock()
	cur, prev := shapeLangs.cur, shapeLangs.prev
	shapeLangs.cur, shapeLangs.prev = nil, nil
	shapeLangs.Unlock()
	t.Cleanup(func() {
		shapeLangs.Lock()
		shapeLangs.cur, shapeLangs.prev = cur, prev
		shapeLangs.Unlock()
	})
	for i := range shapeLangsMin * 5 {
		newShapeLang("x-test-"+string(rune('a'+i%26))+string(rune('0'+(i/26)%10))+string(rune('0'+(i/260)%10)), "مرحبا")
	}
	shapeLangs.Lock()
	total := len(shapeLangs.cur) + len(shapeLangs.prev)
	shapeLangs.Unlock()
	if total > 2*shapeLangsMin {
		t.Fatalf("shapeLangs grew to %d entries, want <= %d", total, 2*shapeLangsMin)
	}
}

func TestParagraphBinarySearchRuns(t *testing.T) {
	t.Parallel()
	st := Style{Font: fontsys.Builtin(), Size: 14, Weight: 400, LineHeight: 1.2}
	p := &Paragraph{
		Text: "hello world test",
		Runs: []Run{
			{Start: 0, End: 0, Style: st, Span: 0},
			{Start: 0, End: 5, Style: st, Span: 1},
			{Start: 5, End: 5, Style: st, Span: 2},
			{Start: 5, End: 11, Style: st, Span: 3},
			{Start: 11, End: 16, Style: st, Span: 4},
			{Start: 16, End: 16, Style: st, Span: 5},
		},
		Base: st,
	}
	for pos, want := range map[int]int{
		-1: -1, 0: 1, 4: 1, 5: 3, 10: 3, 11: 4, 15: 4, 16: 5, 20: 5,
	} {
		if got := p.RunAt(pos); got != want {
			t.Errorf("RunAt(%d) = %d, want %d", pos, got, want)
		}
	}
	full := p.width(0, len(p.Text))
	if got := p.width(0, 5) + p.width(5, 11) + p.width(11, 16); math.Abs(got-full) > 1e-6 {
		t.Fatalf("partitioned width %v != full width %v", got, full)
	}
	pref := p.prefix(0, len(p.Text))
	if math.Abs(pref(len(p.Text))-full) > 1e-6 || math.Abs(pref(5)-p.width(0, 5)) > 1e-6 || pref(0) != 0 {
		t.Fatalf("prefix widths mismatch: pref(0)=%v pref(5)=%v pref(end)=%v full=%v", pref(0), pref(5), pref(len(p.Text)), full)
	}
	p.Layout(50, true, 0, false)
	if len(p.Lines) < 2 {
		t.Fatalf("expected wrapped lines, got %d", len(p.Lines))
	}
}

func TestRenderEmojiIncludesTracking(t *testing.T) {
	if fontsys.SystemEmoji() == nil {
		t.Skip("no system emoji font")
	}
	base := Style{Font: fontsys.Builtin(), Size: 20, Weight: 400, LineHeight: 1.2}
	tracked := base
	tracked.Tracking = 0.5
	w0 := Render("😀😀", base, nil, 0).Bounds().Dx()
	w1 := Render("😀😀", tracked, nil, 0).Bounds().Dx()
	if w1 <= w0 {
		t.Fatalf("tracked emoji width %d <= untracked %d", w1, w0)
	}
}

func TestParagraphScaleMatchesScaledFace(t *testing.T) {
	serialFontConfig(t)
	f, err := fontsys.Load(goregular.TTF)
	if err != nil {
		t.Fatal(err)
	}
	f.SetNoFallback()
	st := Style{Font: f, Size: 13, LineHeight: 1.4}

	for _, sc := range []float64{1, 1.25, 1.5, 1.75, 2} {
		p := Paragraph{
			Text: "func render(buf []byte)",
			Runs: []Run{
				{Start: 0, End: 5, Style: st, Span: 0},
				{Start: 5, End: 11, Style: st, Span: 1},
				{Start: 11, End: 23, Style: st, Span: 2},
			},
			Base:  st,
			Scale: sc,
		}
		p.Layout(0, false, 0, false)
		if len(p.Lines) != 1 {
			t.Fatalf("scale %g: got %d lines, want 1", sc, len(p.Lines))
		}
		ln := &p.Lines[0]
		face := st.Face(sc)
		for i := range ln.Pieces {
			pc := &ln.Pieces[i]
			sub := ln.S[pc.Start:pc.End]
			wantW := text.AdvanceAt(sub, len(sub), face) / sc
			if math.Abs(pc.W-wantW) > 1e-9 {
				t.Fatalf("scale %g piece %d %q: W=%v, want %v", sc, i, sub, pc.W, wantW)
			}
			// OffsetX at piece end must equal pc.X + pc.W (caret/selection alignment).
			if endX := pc.OffsetX(ln.S, ln.Styles, pc.End); math.Abs(endX-(pc.X+pc.W)) > 1e-9 {
				t.Fatalf("scale %g piece %d: OffsetX(end)=%v, want %v", sc, i, endX, pc.X+pc.W)
			}
		}
	}
}

// Render draws a variable font as Face does: text that asks for no weight
// at regular, not at the font's default, which for Noto Sans CJK is Thin.
func TestRenderDrawsNoWeightAsRegular(t *testing.T) {
	serialFontConfig(t)
	data, err := os.ReadFile("../../assets/testdata/cjk-vf-subset.otf")
	if err != nil {
		t.Fatal(err)
	}
	f, err := fontsys.Load(data)
	if err != nil {
		t.Fatal(err)
	}
	f.SetNoFallback()
	ink := func(w fontsys.Weight) int {
		img := Render("한", Style{Font: f, Size: 64, Weight: w, LineHeight: 1.2}, color.Black, 0)
		n := 0
		for i := 3; i < len(img.Pix); i += 4 {
			n += int(img.Pix[i])
		}
		return n
	}
	if ink(100) == ink(400) {
		t.Fatal("the test font draws Thin and Regular alike")
	}
	if got, want := ink(0), ink(400); got != want {
		t.Errorf("no weight drew %d of ink, want Regular's %d (Thin is %d)", got, want, ink(100))
	}
}

func TestCaretAtMatchesLinearScan(t *testing.T) {
	t.Parallel()
	caretLinear := func(s string, ps []Piece, styles []LineStyle, x float64) int {
		if len(ps) == 0 {
			return 0
		}
		edge := func(p *Piece, right bool) int { return xutil.Pick(p.RTL != right, p.End, p.Start) }
		if x <= ps[0].X {
			return edge(&ps[0], false)
		}
		if last := &ps[len(ps)-1]; x >= last.X+last.W {
			return edge(last, true)
		}
		for i := range ps {
			p := &ps[i]
			if x > p.X+p.W {
				continue
			}
			best, bestD := p.Start, -1.0
			for b := p.Start; ; b = grapheme.Next(s, b) {
				d := p.OffsetX(s, styles, b) - x
				d = max(d, -d)
				if bestD < 0 || d < bestD {
					best, bestD = b, d
				}
				if b >= p.End {
					break
				}
			}
			return best
		}
		return len(s)
	}
	st := Style{Font: fontsys.Builtin(), Size: 14, Weight: 400, LineHeight: 1.2}
	cases := []struct {
		name   string
		s      string
		styles []LineStyle
		rtl    bool
	}{
		{"latin", "The quick brown fox jumps over the lazy dog", []LineStyle{{Start: 0, End: 43, Style: st}}, false},
		{"mixed_ltr", "Reply from שלום עולם at 10:42 — مرحبا بالعالم!", nil, false},
		{"mixed_rtl", "Reply from שלום עולם at 10:42 — مرحبا بالعالم!", nil, true},
		{"emoji_combining", "Hello 👍🏽 e\u0301te\u0301 👩‍👩‍👧 world", nil, false},
		{"with_object", "ab" + ObjectText + "cd", []LineStyle{
			{Start: 0, End: 2, Style: st, PadEnd: 4},
			{Start: 2, End: 2 + len(ObjectText), Style: st, Object: &Object{W: 20, Ascent: 10, Descent: 2}},
			{Start: 2 + len(ObjectText), End: 4 + len(ObjectText), Style: st, PadStart: 4},
		}, false},
	}
	for _, tc := range cases {
		styles := tc.styles
		if styles == nil {
			styles = []LineStyle{{Start: 0, End: len(tc.s), Style: st}}
		}
		ps := LayoutLine(tc.s, styles, tc.rtl, "")
		w := Width(ps)
		for x := -10.0; x <= w+10.0; x += 2.5 {
			got := CaretAt(tc.s, ps, styles, x)
			want := caretLinear(tc.s, ps, styles, x)
			if got != want {
				t.Errorf("%s at x=%v: CaretAt=%d, linear=%d", tc.name, x, got, want)
			}
		}
	}
}

func TestDrawCachesPlainAndRTLGlyphs(t *testing.T) {
	serialFontConfig(t)
	st := Style{Font: fontsys.Builtin(), Size: 14, Weight: 400, LineHeight: 1.2}
	img := ggfx.NewImage(300, 32)
	var op text.DrawOptions
	col := func(int) color.Color { return color.Black }
	place := func(*text.DrawOptions) {}

	// Plain LTR caches plainState and glyphFace.
	sLTR := "Hello cached world"
	stLTR := []LineStyle{{Start: 0, End: len(sLTR), Style: st}}
	psLTR := LayoutLine(sLTR, stLTR, false, "")
	specLTR := DrawSpec{S: sLTR, Pieces: psLTR, Styles: stLTR, Scale: 1, Baseline: 20}
	Draw(img, &op, specLTR, col, place)
	if psLTR[0].glyphFace == nil || psLTR[0].plainState != 1 {
		t.Fatalf("LTR draw did not cache glyphFace=%v plainState=%d", psLTR[0].glyphFace, psLTR[0].plainState)
	}
	Draw(img, &op, specLTR, col, place)

	// RTL caches glyphs per segment and invalidates on scale change.
	sRTL := "مرحبا بالعالم שלום"
	stRTL := []LineStyle{{Start: 0, End: len(sRTL), Style: st}}
	psRTL := LayoutLine(sRTL, stRTL, true, "")
	specRTL := DrawSpec{S: sRTL, Pieces: psRTL, Styles: stRTL, Scale: 1, Baseline: 20}
	Draw(img, &op, specRTL, col, place)
	if len(psRTL) == 0 || len(psRTL[0].segs) == 0 || psRTL[0].segs[0].glyphFace == nil || psRTL[0].segs[0].glyphScale != 1 {
		t.Fatalf("RTL draw did not cache segment glyphs: %+v", psRTL)
	}
	specRTL.Scale = 2
	Draw(img, &op, specRTL, col, place)
	if psRTL[0].segs[0].glyphScale != 2 {
		t.Fatalf("RTL segment glyphScale = %v after scale change, want 2", psRTL[0].segs[0].glyphScale)
	}
}

func hasRTLScalar(s string) bool {
	for _, r := range s {
		if isRTLRune(r) {
			return true
		}
	}
	return false
}

func TestHasRTLSWARExhaustive(t *testing.T) {
	t.Parallel()

	// Every Unicode code point 0..unicode.MaxRune must agree with isRTLRune.
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if r >= 0xD800 && r <= 0xDFFF {
			continue
		}
		s := string(r)
		if got, want := HasRTL(s), isRTLRune(r); got != want {
			t.Fatalf("HasRTL(%U) = %v, want %v", r, got, want)
		}
		// Also test inside an 8-byte aligned and unaligned context.
		padded := "12345678" + s + "abcdefgh"
		if got, want := HasRTL(padded), isRTLRune(r); got != want {
			t.Fatalf("HasRTL(padded %U) = %v, want %v", r, got, want)
		}
	}

	// Every byte value 0x00..0xFF at every lane 0..7 with ASCII and CJK fill.
	for _, fill := range []byte{'a', 0xEA, 0xEE, 0xD5, 0x80} {
		for lane := range 8 {
			for bv := range 256 {
				var buf [16]byte
				for k := range buf {
					buf[k] = fill
				}
				buf[lane] = byte(bv)
				for _, n := range []int{lane + 1, 8, 9, 15, 16} {
					s := string(buf[:n])
					if got, want := HasRTL(s), hasRTLScalar(s); got != want {
						t.Fatalf("fill=%#02x lane=%d byte=%#02x len=%d: HasRTL=%v, want %v", fill, lane, bv, n, got, want)
					}
				}
			}
		}
	}

	// Boundary tokens at every offset 0..32 (CJK, Hangul, Latin, Hebrew, Arabic,
	// explicit bidi marks, U+058F/U+0590, U+FB1C/U+FB1D, 0xD5/0xD6/0xE2/0xEE/0xEF/0xF0/0xFF).
	tokens := []string{
		"\u058F", "\u0590", "\u08FF", "\u0900",
		"\u200E", "\u200F", "\u202B", "\u202E", "\u2067",
		"\uFB1C", "\uFB1D", "\uFE6F", "\uFE70", "\uFEFF", "\uFF00",
		"\U00010800", "\U0001E800", "😀", "한", "中", "あ",
		"\xd5\x80", "\xd6\x90", "\xe2\x80\x8f", "\xee\x80\x80", "\xef\xac\x9d", "\xf0\x90\xa0\x80", "\xff",
	}
	for preLen := 0; preLen <= 32; preLen++ {
		for _, pre := range []string{
			strings.Repeat("a", preLen),
			strings.Repeat("한", preLen/3) + strings.Repeat("a", preLen%3),
		} {
			for _, tok := range tokens {
				for _, suf := range []string{"", "x", "12345678", "한글"} {
					s := pre + tok + suf
					if got, want := HasRTL(s), hasRTLScalar(s); got != want {
						t.Fatalf("HasRTL(%q) = %v, want %v", s, got, want)
					}
				}
			}
		}
	}
}

func TestPiecePackingAndInPlaceBidiReorder(t *testing.T) {
	t.Parallel()
	if sz := unsafe.Sizeof(Piece{}); sz > 168 {
		t.Fatalf("unsafe.Sizeof(Piece{}) = %d, want <= 168", sz)
	}
	// All pointer-bearing fields must precede Start (ptrdata <= 96).
	if off := unsafe.Offsetof(Piece{}.Start); off > 96 {
		t.Fatalf("Piece.Start offset = %d, want <= 96 (all pointer fields packed first)", off)
	}
	// Verify LTR piece keeps lang == nil.
	sLTR := "Hello plain world"
	psLTR := LayoutLine(sLTR, oneStyle(sLTR), false, "")
	if len(psLTR) != 1 || psLTR[0].lang != nil {
		t.Fatalf("LTR piece lang = %v, want nil", psLTR[0].lang)
	}

	// Verify LayoutLineAtInto reuses dst and matches fresh LayoutLineAt across
	// LTR, RTL, mixed, multi-style, and Object lines (testing in-place bidi reorder).
	st := Style{Font: fontsys.Builtin(), Size: 14, Weight: 400, LineHeight: 1.2}
	cases := []struct {
		s      string
		styles []LineStyle
		rtl    bool
	}{
		{"Hello world", nil, false},
		{"Reply from שלום עולם at 10:42 — مرحبا بالعالم!", nil, false},
		{"Reply from שלום עולם at 10:42 — مرحبا بالعالم!", nil, true},
		{"אבג 123 דהו 456 xyz 789 זחט", nil, true},
		{"abc שלום def مرحبا ghi", []LineStyle{
			{Start: 0, End: 8, Style: st, PadStart: 2, PadEnd: 3},
			{Start: 8, End: 16, Style: st, PadStart: 1, PadEnd: 4},
			{Start: 16, End: len("abc שלום def مرحبا ghi"), Style: st, PadStart: 5, PadEnd: 6},
		}, true},
		{"שלום " + ObjectText + " עולם", []LineStyle{
			{Start: 0, End: len("שלום "), Style: st},
			{Start: len("שלום "), End: len("שלום " + ObjectText), Style: st, Object: &Object{W: 16, Ascent: 10, Descent: 2}},
			{Start: len("שלום " + ObjectText), End: len("שלום " + ObjectText + " עולם"), Style: st},
		}, true},
	}

	var reused []Piece
	for _, tc := range cases {
		styles := tc.styles
		if styles == nil {
			styles = []LineStyle{{Start: 0, End: len(tc.s), Style: st}}
		}
		want := LayoutLineAt(tc.s, styles, tc.rtl, "", 1.5)
		reused = LayoutLineAtInto(reused, tc.s, styles, tc.rtl, "", 1.5)
		if len(reused) != len(want) {
			t.Fatalf("%q (rtl=%v): len=%d, want %d", tc.s, tc.rtl, len(reused), len(want))
		}
		for i := range want {
			g, w := reused[i], want[i]
			if g.Start != w.Start || g.End != w.End || g.Style != w.Style || g.RTL != w.RTL || g.Object != w.Object ||
				math.Abs(g.X-w.X) > 1e-9 || math.Abs(g.W-w.W) > 1e-9 || g.Before != w.Before || g.After != w.After {
				t.Fatalf("%q (rtl=%v) piece[%d]: got %+v, want %+v", tc.s, tc.rtl, i, g, w)
			}
		}
	}
}

// BUG-51: Paragraph.Layout with maxW <= 0 (unconstrained width) must not erase
// lines to "…" when ellipsis or maxLines is set.
func TestParagraphLayoutUnconstrainedMaxWWithEllipsisAndMaxLines(t *testing.T) {
	t.Parallel()
	st := Style{Font: fontsys.Builtin(), Size: 14, Weight: 400, LineHeight: 1.2}
	makePara := func(s string) *Paragraph {
		return &Paragraph{
			Text: s,
			Runs: []Run{{Start: 0, End: len(s), Style: st}},
			Base: st,
		}
	}

	for _, maxW := range []float64{0, -10, math.NaN()} {
		// ellipsis=true with unconstrained maxW must keep full text untouched.
		p := makePara("Hello unconstrained world")
		p.Layout(maxW, false, 0, true)
		if len(p.Lines) != 1 || p.Lines[0].S != "Hello unconstrained world" {
			t.Fatalf("maxW=%v ellipsis=true: got %+v, want full line preserved", maxW, p.Lines)
		}
		p.Layout(maxW, true, 0, true)
		if len(p.Lines) != 1 || p.Lines[0].S != "Hello unconstrained world" {
			t.Fatalf("maxW=%v wrap=true ellipsis=true: got %+v, want full line preserved", maxW, p.Lines)
		}

		// maxLines truncation with unconstrained maxW appends "…" to the last
		// kept line without erasing its text.
		pMulti := makePara("alpha\nbeta  \ngamma")
		pMulti.Layout(maxW, false, 2, false)
		if len(pMulti.Lines) != 2 || pMulti.Lines[0].S != "alpha" || pMulti.Lines[1].S != "beta…" {
			t.Fatalf("maxW=%v maxLines=2: got lines [%q, %q], want [\"alpha\", \"beta…\"]",
				maxW, pMulti.Lines[0].S, pMulti.Lines[1].S)
		}
		pMulti.Layout(maxW, true, 2, true)
		if len(pMulti.Lines) != 2 || pMulti.Lines[0].S != "alpha" || pMulti.Lines[1].S != "beta…" {
			t.Fatalf("maxW=%v wrap=true maxLines=2 ellipsis=true: got lines [%q, %q], want [\"alpha\", \"beta…\"]",
				maxW, pMulti.Lines[0].S, pMulti.Lines[1].S)
		}

		// When maxLines >= line count and maxW <= 0, no truncation happens.
		pTwo := makePara("alpha\nbeta")
		pTwo.Layout(maxW, true, 5, true)
		if len(pTwo.Lines) != 2 || pTwo.Lines[0].S != "alpha" || pTwo.Lines[1].S != "beta" {
			t.Fatalf("maxW=%v maxLines=5: got lines %+v, want unchanged", maxW, pTwo.Lines)
		}
	}
}

// BUG-51: CaretAt picks the closer visual edge inside inline Run.Pad gaps
// adjacent to RTL pieces instead of unconditionally picking the right piece.
func TestCaretAtPaddingGapAdjacentToRTL(t *testing.T) {
	t.Parallel()
	st := Style{Font: fontsys.Builtin(), Size: 14, Weight: 400, LineHeight: 1.2}
	const shalom = "שלום"

	// Case 1: LTR "abc " followed by padded RTL "שלום".
	// Visual order: [0] LTR "abc " (right edge=4) | gap | [1] RTL "שלום" (left edge=4+len(shalom)).
	s1 := "abc " + shalom
	st1 := []LineStyle{
		{Start: 0, End: 4, Style: st},
		{Start: 4, End: len(s1), Style: st, PadStart: 20, PadEnd: 20},
	}
	ps1 := LayoutLine(s1, st1, false, "")
	if len(ps1) != 2 || ps1[0].RTL || !ps1[1].RTL {
		t.Fatalf("unexpected pieces for %q: %+v", s1, ps1)
	}
	gapStart := ps1[0].X + ps1[0].W
	gapEnd := ps1[1].X
	if gapEnd-gapStart < 15 {
		t.Fatalf("expected padding gap >= 15px, got [%v, %v]", gapStart, gapEnd)
	}
	if got := CaretAt(s1, ps1, st1, gapStart+1); got != 4 {
		t.Errorf("click 1px right of LTR piece in RTL gap: got %d, want 4", got)
	}
	if got := CaretAt(s1, ps1, st1, gapEnd-1); got != len(s1) {
		t.Errorf("click 1px left of RTL piece in gap: got %d, want %d", got, len(s1))
	}

	// Case 2: padded RTL "שלום" followed by LTR " def".
	// Visual order: [0] RTL "שלום" (right edge=0) | gap | [1] LTR " def" (left edge=len(shalom)).
	s2 := shalom + " def"
	st2 := []LineStyle{
		{Start: 0, End: len(shalom), Style: st, PadStart: 20, PadEnd: 20},
		{Start: len(shalom), End: len(s2), Style: st},
	}
	ps2 := LayoutLine(s2, st2, false, "")
	if len(ps2) != 2 || !ps2[0].RTL || ps2[1].RTL {
		t.Fatalf("unexpected pieces for %q: %+v", s2, ps2)
	}
	gapStart = ps2[0].X + ps2[0].W
	gapEnd = ps2[1].X
	if gapEnd-gapStart < 15 {
		t.Fatalf("expected padding gap >= 15px, got [%v, %v]", gapStart, gapEnd)
	}
	if got := CaretAt(s2, ps2, st2, gapStart+1); got != 0 {
		t.Errorf("click 1px right of RTL piece in LTR gap: got %d, want 0", got)
	}
	if got := CaretAt(s2, ps2, st2, gapEnd-1); got != len(shalom) {
		t.Errorf("click 1px left of LTR piece in gap: got %d, want %d", got, len(shalom))
	}
}

// PERF-12: LTR pieces containing emoji cache shaped LazyGlyph runs across frames
// and invalidate cleanly on scale change.
func TestDrawCachesLTREmojiRuns(t *testing.T) {
	serialFontConfig(t)
	data, err := os.ReadFile("../../assets/testdata/emoji-subset.ttf")
	if err != nil {
		t.Fatal(err)
	}
	em, err := fontsys.Load(data)
	if err != nil {
		t.Fatal(err)
	}
	st := Style{Font: fontsys.Builtin(), Size: 16, Weight: 400, LineHeight: 1.2, Emoji: &fontsys.EmojiChoice{Font: em}}
	s := "Hello 👍🏽 world 👩🏽\u200d💻!"
	styles := []LineStyle{{Start: 0, End: len(s), Style: st}}
	ps := LayoutLine(s, styles, false, "")
	img := ggfx.NewImage(300, 40)
	var op text.DrawOptions
	col := func(int) color.Color { return color.Black }
	place := func(*text.DrawOptions) {}

	spec := DrawSpec{S: s, Pieces: ps, Styles: styles, Scale: 1, Baseline: 24}
	Draw(img, &op, spec, col, place)
	if ps[0].plainState != 2 || len(ps[0].segs) < 3 || ps[0].drawFace == nil {
		t.Fatalf("expected cached emoji runs on LTR piece, got plainState=%d segs=%d drawFace=%v",
			ps[0].plainState, len(ps[0].segs), ps[0].drawFace)
	}
	cachedFace := ps[0].drawFace
	// Steady-frame draw reuses cached runs without rebuilding drawFace.
	Draw(img, &op, spec, col, place)
	if ps[0].drawFace != cachedFace {
		t.Fatal("steady-frame emoji draw unexpectedly replaced cached drawFace")
	}
	// Scale change invalidates and rebuilds cached emoji runs.
	spec.Scale = 2
	Draw(img, &op, spec, col, place)
	if ps[0].drawFace == cachedFace {
		t.Fatal("scale change did not invalidate cached LTR emoji runs")
	}
}

// PERF-26: rtlFaces releases rtlCache.Mutex during newRTLChain and is race-free
// under concurrent cache misses across goroutines.
func TestRTLFacesConcurrentCacheMiss(t *testing.T) {
	serialFontConfig(t)
	// Start cold even under -count, keeping the concurrent lookups below.
	rtlCache.Lock()
	cur, prev := rtlCache.cur, rtlCache.prev
	gen, config := rtlCache.gen, rtlCache.configGen
	rtlCache.cur, rtlCache.prev = nil, nil
	rtlCache.Unlock()
	t.Cleanup(func() {
		rtlCache.Lock()
		rtlCache.cur, rtlCache.prev = cur, prev
		rtlCache.gen, rtlCache.configGen = gen, config
		rtlCache.Unlock()
	})
	lang := newShapeLang("ar", "مرحبا")
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Go(func() {
			for k := range 8 {
				st := Style{Font: fontsys.Builtin(), Size: 10 + float64((g+k)%6), Weight: 400, LineHeight: 1.2}
				c := rtlFaces(st, 1+float64(k%2)*0.5, lang)
				if c == nil || len(c.faces) == 0 {
					t.Errorf("rtlFaces returned invalid chain: %v", c)
				}
			}
		})
	}
	wg.Wait()
}
