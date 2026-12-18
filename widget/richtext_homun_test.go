package widget

import (
	"fmt"
	"image/color"
	"math"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/grapheme"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/stateful"
)

var richTextFragments = []string{
	"",
	"hello world",
	"foo\tbar\tbaz",
	"line1\nline2\nline3",
	"crlf1\r\ncrlf2\r\nend",
	"한국어 테스트 문자열",
	"漢字テスト文章",
	"cafe\u0301 re\u0301sume\u0301 na\u0308ive",
	"\U0001F468\u200d\U0001F469\u200d\U0001F467 \U0001F44D\U0001F3FD \U0001F1F0\U0001F1F7",
	"مرحبا بالعالم",
	"שלום עולם",
	"mixed 한글 e\u0301 \U0001F468\u200d\U0001F469\u200d\U0001F467 שלום!",
	"   leading and trailing   ",
}

type richSpanSpec struct {
	text       string
	bold       bool
	italic     bool
	size       float64
	underline  bool
	strike     bool
	background bool
	pad        bool
	border     bool
	link       bool
	isWidget   bool
	alt        string
}

func richSpanSpecGen() homun.Gen[richSpanSpec] {
	return homun.Custom(func(src *homun.Source) richSpanSpec {
		isLink := src.Draw(gen.Weighted(gen.Weight(3, gen.Const(false)), gen.Weight(1, gen.Const(true))))
		isWidget := !isLink && src.Draw(gen.Weighted(gen.Weight(7, gen.Const(false)), gen.Weight(1, gen.Const(true))))
		txt := src.Draw(gen.OneOf(richTextFragments...))
		if isLink && txt == "" && src.Draw(gen.Bool()) {
			txt = "clickable link span"
		}
		return richSpanSpec{
			text:       txt,
			bold:       src.Draw(gen.Bool()),
			italic:     src.Draw(gen.Bool()),
			size:       src.Draw(gen.OneOf(0.0, 11.0, 14.0, 20.0)),
			underline:  src.Draw(gen.Bool()),
			strike:     src.Draw(gen.Bool()),
			background: src.Draw(gen.Bool()),
			pad:        src.Draw(gen.Bool()),
			border:     src.Draw(gen.Bool()),
			link:       isLink,
			isWidget:   isWidget,
			alt:        src.Draw(gen.OneOf("", "[img]", "한글")),
		}
	})
}

func buildTextSpans(specs []richSpanSpec, onLink func()) []TextSpan {
	out := make([]TextSpan, 0, len(specs))
	for i, sp := range specs {
		var ts TextSpan
		if sp.isWidget {
			ts = WidgetSpan(EmptyBox().Size(16, 12).Fill(color.RGBA{0x60, 0x80, 0xa0, 0xff})).Alt(sp.alt)
		} else {
			ts = Span(sp.text)
		}
		if sp.bold {
			ts = ts.Weight(ggui.WeightBold)
		}
		if sp.italic {
			ts = ts.Italic()
		}
		if sp.size > 0 {
			ts = ts.Size(sp.size)
		}
		if sp.underline {
			ts = ts.Underline()
		}
		if sp.strike {
			ts = ts.Strike()
		}
		if sp.background {
			ts = ts.Background(color.RGBA{0xe8, 0xe8, 0xf4, 0xff})
		}
		if sp.pad {
			ts = ts.Pad(3, 1)
		}
		if sp.border {
			ts = ts.Border(1, color.RGBA{0x40, 0x40, 0x80, 0xff})
		}
		if sp.link && !sp.isWidget {
			ts = ts.Color(color.RGBA{0x10, 0x40, 0xc0, 0xff}).Underline().OnTap(onLink).Name(fmt.Sprintf("link-%d", i))
		}
		out = append(out, ts)
	}
	return out
}

type richTextSceneCfg struct {
	rtl      bool
	noWrap   bool
	ellipsis bool
	maxLines int
	align    float64
	alignSet bool
	width    float64
}

type richTextSUT struct {
	p       *ggui.Probe
	w       *RichTextWidget
	spans   *ggui.StateValue[[]TextSpan]
	now     time.Time
	restore func()

	width    float64
	height   float64
	linkTaps int
}

type richTextModel struct {
	expectedTaps int

	// Coverage flags
	hitDragSelect     bool
	hitDoubleClick    bool
	hitTripleClick    bool
	hitKeyboardSelect bool
	hitCopy           bool
	hitLinkClick      bool
	hitLinkDragNoTap  bool
	hitDynamicUpdate  bool
	hitWidthResize    bool
}

func newRichTextSUT(cfg richTextSceneCfg, initial []richSpanSpec) *richTextSUT {
	s := &richTextSUT{
		now:    time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		width:  cfg.width,
		height: 260,
	}
	s.restore = ggui.SetClock(func() time.Time { return s.now })

	onTap := func() { s.linkTaps++ }
	s.spans = ggui.State(buildTextSpans(initial, onTap))
	s.w = RichText().BindSpans(s.spans).Selectable()
	if cfg.noWrap {
		s.w.NoWrap()
	}
	if cfg.ellipsis {
		s.w.Ellipsis()
	}
	if cfg.maxLines > 0 {
		s.w.MaxLines(cfg.maxLines)
	}
	if cfg.alignSet {
		s.w.Align(cfg.align)
	}

	var root ggui.Widget = Box(s.w).Pad(8, 8)
	if cfg.rtl {
		root = ggui.Directionality(ggui.DirRTL, root)
	}

	s.p = ggui.NewProbe(root, ggui.Sz(s.width, s.height)).Strict()
	s.p.Frame()
	return s
}

func (s *richTextSUT) close() {
	s.p.Close()
	s.restore()
}

func (s *richTextSUT) tick(d time.Duration) {
	s.now = s.now.Add(d)
	s.p.Frame()
}

func (s *richTextSUT) pointInText(fx, fy float64) ggui.Point {
	r := s.w.rect
	if r.Empty() {
		return ggui.Pt(10, 10)
	}
	return ggui.Pt(r.Origin.X+fx*r.Size.W, r.Origin.Y+fy*r.Size.H)
}

func (s *richTextSUT) canHandleKey() bool {
	return s.w.focused || s.w.linkSelecting()
}

func (s *richTextSUT) focusText() {
	r := s.w.rect
	if !r.Empty() {
		// Advance past double-click window before focusing.
		s.now = s.now.Add(500 * time.Millisecond)
		s.p.Click(ggui.Pt(r.Origin.X+1, r.Origin.Y+1))
	}
}

type rtDragArgs struct {
	X0, Y0 float64
	X1, Y1 float64
}

type rtClickArgs struct {
	FX, FY float64
	Clicks int // 1, 2, or 3
	Shift  bool
}

type rtKeyArgs struct {
	Kind  int // 0=Left, 1=Right, 2=Up, 3=Down, 4=Home, 5=End, 6=CmdA, 7=CmdC, 8=Esc
	Shift bool
	Word  bool
}

type rtOutcome struct {
	dragSelect     bool
	doubleClick    bool
	tripleClick    bool
	keyboardSelect bool
	copied         bool
	clipboardText  string
	wantClipboard  string
	linkClicked    bool
	linkDragNoTap  bool
	tapsBefore     int
	tapsAfter      int
	dynamicUpdate  bool
	widthResize    bool
	dragFiredLink  bool
	copyMismatch   bool
	selectAllErr   string
}

func richTextActions() []stateful.ActionSpec[*richTextSUT, richTextModel] {
	type S = *richTextSUT
	type M = richTextModel

	fracGen := gen.Weighted(
		gen.Weight(5, gen.FloatRange(0.0, 1.0)),
		gen.Weight(2, gen.OneOf(-0.2, 0.0, 0.5, 1.0, 1.3)),
	)

	dragGen := homun.Custom(func(src *homun.Source) rtDragArgs {
		return rtDragArgs{
			X0: src.Draw(fracGen),
			Y0: src.Draw(fracGen),
			X1: src.Draw(fracGen),
			Y1: src.Draw(fracGen),
		}
	})

	clickGen := homun.Custom(func(src *homun.Source) rtClickArgs {
		return rtClickArgs{
			FX:     src.Draw(gen.FloatRange(0.02, 0.98)),
			FY:     src.Draw(gen.FloatRange(0.05, 0.95)),
			Clicks: src.Draw(gen.IntRange(1, 3)),
			Shift:  src.Draw(gen.Bool()),
		}
	})

	keyGen := homun.Custom(func(src *homun.Source) rtKeyArgs {
		return rtKeyArgs{
			Kind:  src.Draw(gen.IntRange(0, 8)),
			Shift: src.Draw(gen.Bool()),
			Word:  src.Draw(gen.Bool()),
		}
	})

	spansUpdateGen := gen.SliceOf(richSpanSpecGen(), 0, 5)
	widthGen := gen.OneOf(24.0, 60.0, 120.0, 220.0, 420.0)

	return []stateful.ActionSpec[S, M]{
		stateful.StaticRule("DragSelect", 6, dragGen,
			func(s S, a rtDragArgs) rtOutcome {
				var out rtOutcome
				out.tapsBefore = s.linkTaps
				s.now = s.now.Add(500 * time.Millisecond)
				p0 := s.pointInText(a.X0, a.Y0)
				p1 := s.pointInText(a.X1, a.Y1)
				s.p.Press(p0)
				s.now = s.now.Add(16 * time.Millisecond)
				mid := ggui.Pt((p0.X+p1.X)/2, (p0.Y+p1.Y)/2)
				s.p.Move(mid)
				s.now = s.now.Add(16 * time.Millisecond)
				s.p.Move(p1)
				s.now = s.now.Add(16 * time.Millisecond)
				s.p.Release(p1)
				s.tick(16 * time.Millisecond)
				out.tapsAfter = s.linkTaps
				moved := math.Hypot(p1.X-p0.X, p1.Y-p0.Y)
				if moved >= 6 && out.tapsAfter > out.tapsBefore {
					out.dragFiredLink = true
				}
				lo, hi := s.w.Selection()
				if hi > lo {
					out.dragSelect = true
				}
				return out
			},
			func(m *M, _ rtDragArgs, out rtOutcome) error {
				if out.dragFiredLink {
					return fmt.Errorf("drag selection fired link OnTap (taps %d -> %d)", out.tapsBefore, out.tapsAfter)
				}
				m.expectedTaps = out.tapsAfter
				m.hitDragSelect = m.hitDragSelect || out.dragSelect
				return nil
			}),

		stateful.StaticRule("MultiClick", 5, clickGen,
			func(s S, a rtClickArgs) rtOutcome {
				var out rtOutcome
				// Reset click count window first so a fresh 1/2/3 click sequence runs cleanly.
				s.now = s.now.Add(500 * time.Millisecond)
				pt := s.pointInText(a.FX, a.FY)
				for i := range a.Clicks {
					if i > 0 {
						s.now = s.now.Add(80 * time.Millisecond)
					}
					if a.Shift && i == 0 {
						s.p.ClickWith(pt, ggui.Mods{Shift: true})
					} else {
						s.p.Click(pt)
					}
				}
				s.tick(16 * time.Millisecond)
				lo, hi := s.w.Selection()
				if a.Clicks == 2 && hi > lo {
					out.doubleClick = true
				}
				if a.Clicks == 3 && hi > lo {
					out.tripleClick = true
				}
				out.tapsAfter = s.linkTaps
				return out
			},
			func(m *M, _ rtClickArgs, out rtOutcome) error {
				m.expectedTaps = out.tapsAfter
				m.hitDoubleClick = m.hitDoubleClick || out.doubleClick
				m.hitTripleClick = m.hitTripleClick || out.tripleClick
				return nil
			}),

		stateful.StaticRule("Keyboard", 7, keyGen,
			func(s S, a rtKeyArgs) rtOutcome {
				var out rtOutcome
				if !s.canHandleKey() {
					s.focusText()
				}
				canHandle := s.canHandleKey()
				beforeLo, beforeHi := s.w.Selection()
				mods := ggui.Mods{Shift: a.Shift, Alt: a.Word}
				switch a.Kind {
				case 0:
					s.p.Type(mods, ggui.KeyArrowLeft)
				case 1:
					s.p.Type(mods, ggui.KeyArrowRight)
				case 2:
					s.p.Type(mods, ggui.KeyArrowUp)
				case 3:
					s.p.Type(mods, ggui.KeyArrowDown)
				case 4:
					s.p.Type(mods, ggui.KeyHome)
				case 5:
					s.p.Type(mods, ggui.KeyEnd)
				case 6:
					s.p.Key("cmd+a")
					if canHandle {
						want := s.w.copied(0, len(s.w.para.Text))
						if got := s.w.SelectedText(); got != want {
							out.selectAllErr = fmt.Sprintf("Cmd+A selected %q, want %q", got, want)
						}
					}
				case 7:
					wantSel := s.w.SelectedText()
					hasSel := s.w.ed.HasSelection()
					s.p.Key("cmd+c")
					if canHandle && hasSel {
						got := s.p.Clipboard().Read()
						out.copied = true
						out.clipboardText = got
						out.wantClipboard = wantSel
						if got != wantSel {
							out.copyMismatch = true
						}
					}
				case 8:
					s.p.Key("escape")
				}
				s.tick(16 * time.Millisecond)
				afterLo, afterHi := s.w.Selection()
				if afterLo != beforeLo || afterHi != beforeHi {
					out.keyboardSelect = true
				}
				out.tapsAfter = s.linkTaps
				return out
			},
			func(m *M, _ rtKeyArgs, out rtOutcome) error {
				if out.selectAllErr != "" {
					return fmt.Errorf("%s", out.selectAllErr)
				}
				if out.copyMismatch {
					return fmt.Errorf("Cmd+C clipboard=%q, want SelectedText=%q", out.clipboardText, out.wantClipboard)
				}
				m.expectedTaps = out.tapsAfter
				m.hitKeyboardSelect = m.hitKeyboardSelect || out.keyboardSelect
				m.hitCopy = m.hitCopy || out.copied
				return nil
			}),

		stateful.StaticRule("CopySelection", 4, gen.Const(struct{}{}),
			func(s S, _ struct{}) rtOutcome {
				var out rtOutcome
				canHandle := s.canHandleKey()
				wantSel := s.w.SelectedText()
				hasSel := s.w.ed.HasSelection()
				s.p.Key("cmd+c")
				if canHandle && hasSel {
					got := s.p.Clipboard().Read()
					out.copied = true
					out.clipboardText = got
					out.wantClipboard = wantSel
					if got != wantSel {
						out.copyMismatch = true
					}
				}
				s.tick(16 * time.Millisecond)
				out.tapsAfter = s.linkTaps
				return out
			},
			func(m *M, _ struct{}, out rtOutcome) error {
				if out.copyMismatch {
					return fmt.Errorf("Cmd+C clipboard=%q, want SelectedText=%q", out.clipboardText, out.wantClipboard)
				}
				m.expectedTaps = out.tapsAfter
				m.hitCopy = m.hitCopy || out.copied
				return nil
			}),

		stateful.StaticRule("LinkClickOrDrag", 5, gen.Bool(),
			func(s S, drag bool) rtOutcome {
				var out rtOutcome
				link, ok := s.p.FindRole(ggui.RoleLink, "")
				if !ok || link.Rect.Size.W < 4 || link.Rect.Size.H < 4 {
					out.tapsAfter = s.linkTaps
					return out
				}
				s.now = s.now.Add(500 * time.Millisecond)
				out.tapsBefore = s.linkTaps
				if !drag {
					s.p.Click(link.Center())
					s.tick(16 * time.Millisecond)
					out.tapsAfter = s.linkTaps
					out.linkClicked = out.tapsAfter == out.tapsBefore+1
					return out
				}
				// Drag horizontally across the link: press near left edge of link,
				// drag across by >= 12px (staying inside the link if wide, or exiting it).
				start := ggui.Pt(link.Rect.Origin.X+2, link.Rect.Origin.Y+link.Rect.Size.H/2)
				dragDist := max(12.0, min(link.Rect.Size.W-4, 24.0))
				end := ggui.Pt(start.X+dragDist, start.Y)
				s.p.Press(start)
				s.now = s.now.Add(16 * time.Millisecond)
				s.p.Move(ggui.Pt((start.X+end.X)/2, start.Y))
				s.now = s.now.Add(16 * time.Millisecond)
				s.p.Move(end)
				s.now = s.now.Add(16 * time.Millisecond)
				s.p.Release(end)
				s.tick(16 * time.Millisecond)
				out.tapsAfter = s.linkTaps
				if out.tapsAfter > out.tapsBefore {
					out.dragFiredLink = true
				} else {
					out.linkDragNoTap = true
				}
				return out
			},
			func(m *M, drag bool, out rtOutcome) error {
				if drag && out.dragFiredLink {
					return fmt.Errorf("dragging across link fired OnTap (taps %d -> %d)", out.tapsBefore, out.tapsAfter)
				}
				m.expectedTaps = out.tapsAfter
				m.hitLinkClick = m.hitLinkClick || out.linkClicked
				m.hitLinkDragNoTap = m.hitLinkDragNoTap || out.linkDragNoTap
				return nil
			}),

		stateful.StaticRule("UpdateSpans", 5, spansUpdateGen,
			func(s S, specs []richSpanSpec) rtOutcome {
				onTap := func() { s.linkTaps++ }
				s.p.Set(s.spans, buildTextSpans(specs, onTap))
				s.tick(16 * time.Millisecond)
				return rtOutcome{dynamicUpdate: true, tapsAfter: s.linkTaps}
			},
			func(m *M, _ []richSpanSpec, out rtOutcome) error {
				m.expectedTaps = out.tapsAfter
				m.hitDynamicUpdate = m.hitDynamicUpdate || out.dynamicUpdate
				return nil
			}),

		stateful.StaticRule("ResizeWidth", 4, widthGen,
			func(s S, w float64) rtOutcome {
				s.width = w
				s.p.Resize(ggui.Sz(w, s.height))
				s.tick(16 * time.Millisecond)
				return rtOutcome{widthResize: true, tapsAfter: s.linkTaps}
			},
			func(m *M, _ float64, out rtOutcome) error {
				m.expectedTaps = out.tapsAfter
				m.hitWidthResize = m.hitWidthResize || out.widthResize
				return nil
			}),

		stateful.StaticRule("SemanticsSelection", 2,
			homun.Custom(func(src *homun.Source) [2]int {
				return [2]int{
					src.Draw(gen.IntRange(-10, 200)),
					src.Draw(gen.IntRange(-10, 200)),
				}
			}),
			func(s S, rng [2]int) rtOutcome {
				s.w.Act(ggui.SemanticsAction{
					Kind:     ggui.ActionSetSelection,
					SelStart: rng[0],
					SelEnd:   rng[1],
				})
				s.tick(16 * time.Millisecond)
				return rtOutcome{tapsAfter: s.linkTaps}
			},
			func(m *M, _ [2]int, out rtOutcome) error {
				m.expectedTaps = out.tapsAfter
				return nil
			}),
	}
}

func isClusterBoundary(s string, idx int) bool {
	if idx == 0 || idx == len(s) {
		return true
	}
	if idx < 0 || idx > len(s) {
		return false
	}
	if !utf8.RuneStart(s[idx]) {
		return false
	}
	// Walk grapheme boundaries using internal/grapheme.Next.
	for i := 0; i < len(s); {
		if i == idx {
			return true
		}
		next := grapheme.Next(s, i)
		if next <= i {
			return false
		}
		if next > idx {
			return false
		}
		i = next
	}
	return false
}

func checkRichTextInvariant(s *richTextSUT, _ richTextModel) error {
	w := s.w
	txt := w.para.Text
	if w.ed.Text != txt {
		return fmt.Errorf("editor text %q != paragraph text %q", w.ed.Text, txt)
	}
	if !utf8.ValidString(txt) {
		return fmt.Errorf("paragraph text is invalid UTF-8: %q", txt)
	}
	lo, hi := w.Selection()
	if lo < 0 || hi < lo || hi > len(txt) {
		return fmt.Errorf("selection [%d, %d] out of range [0, %d]", lo, hi, len(txt))
	}
	if w.ed.Anchor < 0 || w.ed.Anchor > len(txt) || w.ed.Caret < 0 || w.ed.Caret > len(txt) {
		return fmt.Errorf("anchor=%d caret=%d out of range [0, %d]", w.ed.Anchor, w.ed.Caret, len(txt))
	}
	if !isClusterBoundary(txt, lo) {
		return fmt.Errorf("selection lo=%d splits UTF-8 rune or grapheme cluster in %q", lo, txt)
	}
	if !isClusterBoundary(txt, hi) {
		return fmt.Errorf("selection hi=%d splits UTF-8 rune or grapheme cluster in %q", hi, txt)
	}
	// Verify SelectedText, Describe, and Rects never panic and produce valid UTF-8 / finite rects.
	sel := w.SelectedText()
	if !utf8.ValidString(sel) {
		return fmt.Errorf("SelectedText() returned invalid UTF-8: %q", sel)
	}
	sem := w.Describe()
	plain := w.plain(txt)
	if sem.SelStart < 0 || sem.SelEnd < sem.SelStart || sem.SelEnd > len(plain) {
		return fmt.Errorf("Describe selection [%d, %d] out of plain range [0, %d]", sem.SelStart, sem.SelEnd, len(plain))
	}
	if hi > lo {
		w.para.Rects(lo, hi, w.rect.Size.W, w.alignment(), func(b ggui.Rect) {
			if math.IsNaN(b.Origin.X) || math.IsNaN(b.Origin.Y) || math.IsNaN(b.Size.W) || math.IsNaN(b.Size.H) {
				panic(fmt.Sprintf("non-finite selection rect %+v", b))
			}
		})
	}
	if d := s.p.Diagnostics(); len(d) > 0 {
		var b strings.Builder
		for _, x := range d {
			b.WriteString(x.String() + "; ")
		}
		return fmt.Errorf("unexpected diagnostics: %s", b.String())
	}
	return nil
}

func richTextStatefulProperty(t *homun.T) {
	cfg := richTextSceneCfg{
		rtl:      t.Draw("rtl", gen.Bool()),
		noWrap:   t.Draw("noWrap", gen.Bool()),
		ellipsis: t.Draw("ellipsis", gen.Bool()),
		maxLines: t.Draw("maxLines", gen.OneOf(0, 1, 2, 4)),
		align:    t.Draw("align", gen.OneOf(0.0, 0.5, 1.0)),
		alignSet: t.Draw("alignSet", gen.Bool()),
		width:    t.Draw("width", gen.OneOf(80.0, 180.0, 320.0)),
	}
	// Ensure initial spans often include a clickable link plus rich Unicode so every
	// interaction mode is reachable right away.
	initial := t.Draw("initial", gen.SliceOf(richSpanSpecGen(), 1, 4))
	hasLink := false
	for _, sp := range initial {
		if sp.link && !sp.isWidget && sp.text != "" {
			hasLink = true
			break
		}
	}
	if !hasLink {
		initial = append(initial, richSpanSpec{text: "click link here", link: true, underline: true})
	}

	stCfg := stateful.Config[*richTextSUT, richTextModel]{
		MaxSteps:       16,
		NewSUT:         func() *richTextSUT { return newRichTextSUT(cfg, initial) },
		CloseSUT:       (*richTextSUT).close,
		NewModel:       func() richTextModel { return richTextModel{} },
		Actions:        richTextActions(),
		CheckInvariant: checkRichTextInvariant,
		AfterStep: func(t *homun.T, _ *richTextSUT, m richTextModel) {
			t.Cover("drag_select", 10, m.hitDragSelect)
			t.Cover("double_click", 10, m.hitDoubleClick)
			t.Cover("triple_click", 10, m.hitTripleClick)
			t.Cover("keyboard_select", 10, m.hitKeyboardSelect)
			t.Cover("clipboard_copy", 8, m.hitCopy)
			t.Cover("link_click", 8, m.hitLinkClick)
			t.Cover("link_drag_no_tap", 10, m.hitLinkDragNoTap)
			t.Cover("dynamic_span_update", 15, m.hitDynamicUpdate)
			t.Cover("width_resize", 15, m.hitWidthResize)
		},
	}
	stateful.Property(stCfg)(t)
}

func TestRichTextStatefulHomun(t *testing.T) {
	homun.Check(t, richTextStatefulProperty,
		homun.WithPropID("widget_richtext_stateful"),
		homun.WithChecks(40),
		homun.WithSwarm(),
		homun.WithWorkers(1),
	)
}

func FuzzRichTextStatefulHomun(f *testing.F) {
	homun.Fuzz(f, richTextStatefulProperty,
		homun.WithPropID("widget_richtext_stateful"),
	)
}

func richTextLayoutMappingProperty(t *homun.T) {
	specs := t.Draw("spans", gen.SliceOf(richSpanSpecGen(), 0, 6))
	maxW := t.Draw("maxW", gen.OneOf(16.0, 64.0, 180.0, 400.0, ggui.Unbounded))
	rtl := t.Draw("rtl", gen.Bool())
	noWrap := t.Draw("noWrap", gen.Bool())
	ellipsis := t.Draw("ellipsis", gen.Bool())
	maxLines := t.Draw("maxLines", gen.OneOf(0, 1, 2, 5))

	w := RichText(buildTextSpans(specs, func() {})...).Selectable()
	if noWrap {
		w.NoWrap()
	}
	if ellipsis {
		w.Ellipsis()
	}
	if maxLines > 0 {
		w.MaxLines(maxLines)
	}
	env := ggui.Env{}
	if rtl {
		env = env.With(ggui.DirectionKey, ggui.DirRTL)
	}
	sz := w.Layout(ggui.Loose(ggui.Sz(maxW, 1000)), env)
	if math.IsNaN(sz.W) || math.IsNaN(sz.H) || sz.W < 0 || sz.H < 0 || math.IsInf(sz.W, 0) || math.IsInf(sz.H, 0) {
		t.Fatalf("invalid laid-out size %+v", sz)
	}
	txt := w.Text()
	// Every offset returned by offsetAt must be a valid cluster boundary within [0, len(txt)].
	w.rect = ggui.Rct(ggui.Pt(0, 0), sz)
	for _, pt := range []ggui.Point{
		ggui.Pt(-10, -10),
		ggui.Pt(0, 0),
		ggui.Pt(sz.W/2, sz.H/2),
		ggui.Pt(sz.W, sz.H),
		ggui.Pt(sz.W+50, sz.H+50),
	} {
		off := w.offsetAt(pt)
		if off < 0 || off > len(txt) || !isClusterBoundary(txt, off) {
			t.Fatalf("offsetAt(%v) = %d invalid for %q", pt, off, txt)
		}
	}
	// plainOffset <-> textOffset consistency across all rune boundaries.
	plain := w.plain(txt)
	for i := range txt {
		po := w.plainOffset(i)
		if po < 0 || po > len(plain) {
			t.Fatalf("plainOffset(%d) = %d out of [0, %d] for %q", i, po, len(plain), txt)
		}
		to := w.textOffset(po)
		if to < 0 || to > len(txt) {
			t.Fatalf("textOffset(%d) = %d out of [0, %d] for %q", po, to, len(txt), txt)
		}
	}
	// copied / uncopied round-trip bounds safety.
	fullCopy := w.copied(0, len(txt))
	if !utf8.ValidString(fullCopy) {
		t.Fatalf("copied(0, len) invalid UTF-8: %q", fullCopy)
	}
	lo, hi := w.uncopied(0, len(fullCopy))
	if lo < 0 || hi < lo || hi > len(txt) {
		t.Fatalf("uncopied(0, %d) = [%d, %d] out of [0, %d]", len(fullCopy), lo, hi, len(txt))
	}
}

// TestRichTextLayoutAndMappingHomun checks pure layout, offsetAt, copied/uncopied,
// and plainOffset/textOffset invariants across arbitrary multi-span paragraphs.
func TestRichTextLayoutAndMappingHomun(t *testing.T) {
	homun.Check(t, richTextLayoutMappingProperty,
		homun.WithPropID("widget_richtext_layout_mapping"),
		homun.WithChecks(100),
		homun.WithSwarm(),
	)
}

// TestRichTextHomunRegressions replays every shrunk counterexample mined by
// TestRichTextStatefulHomun and TestRichTextLayoutAndMappingHomun against
// widget/richtext.go, proving each stays fixed.
func TestRichTextHomunRegressions(t *testing.T) {
	statefulOpts := []homun.Option{homun.WithPropID("widget_richtext_stateful"), homun.WithWorkers(1)}
	statefulCases := []struct {
		name  string
		token string
	}{
		// R1: Dragging across a link span fired OnTap instead of drag-selecting.
		{"LinkDrag_DoesNotFireOnTap", "v1:ad603834:23:06fc7010f695cde4:0000000000000000010100000100000000000000010401"},
		{"DragSelect_AcrossLink_NoTap", "v1:ad603834:36:f8837712c2d534e0:00000001000000000101000000000000000000000100000000000000000001010001009ab3e6cc99b3e604"},
		// R2: Selection clamping split combining-mark grapheme clusters.
		{"Selection_SnapsGraphemeCluster", "v1:ad603834:25:59e5f2a9e3da23b3:00000000000000000000070000000000000000000001070011"},
		// R4: Narrowing truncated link left stale focus/dragged state when len(boxes)==0.
		{"TruncatedLink_ClearsStaleFocus", "v1:ad603834:43:808dd6920687545f:00000001000000000101000000000000000000000100000000000000000000000001000000000106000103"},
	}
	for _, tc := range statefulCases {
		t.Run(tc.name, func(t *testing.T) {
			homun.Replay(t, tc.token, richTextStatefulProperty, statefulOpts...)
		})
	}

	// R3: uncopied(0, 0) on an empty-Alt WidgetSpan returned inverted range [3, 0].
	t.Run("Uncopied_EmptyAltWidgetSpan", func(t *testing.T) {
		homun.Replay(t, "v1:b12a873b:19:95e08875e9091fc3:01000100000000000000000000000000000000",
			richTextLayoutMappingProperty, homun.WithPropID("widget_richtext_layout_mapping"))
	})

	// R2b: Dynamic span update while selected snaps selection to grapheme cluster boundaries.
	t.Run("DynamicSpanUpdate_SnapsGraphemeCluster", func(t *testing.T) {
		s := newRichTextSUT(richTextSceneCfg{width: 240}, []richSpanSpec{{text: "abcdefghijkl"}})
		defer s.close()
		s.w.Act(ggui.SemanticsAction{Kind: ggui.ActionSetSelection, SelStart: 0, SelEnd: 4})
		s.tick(16 * time.Millisecond)
		// Replace with combining mark at byte 3..6 ("cafe\u0301" has 'e' at 3, '\u0301' at 4..5).
		s.p.Set(s.spans, []TextSpan{Span("cafe\u0301")})
		s.tick(16 * time.Millisecond)
		lo, hi := s.w.Selection()
		if !isClusterBoundary(s.w.Text(), lo) || !isClusterBoundary(s.w.Text(), hi) {
			t.Fatalf("dynamic update left non-cluster selection [%d, %d] in %q", lo, hi, s.w.Text())
		}
	})
}
