package textlayout

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/ironpark/ggui/internal/fontsys"
	"github.com/ironpark/ggui/internal/third_party/text"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
)

func TestWrapLimitMatchesWrapPrefixExhaustive(t *testing.T) {
	t.Parallel()
	system := fontsys.Builtin()
	faces := []struct {
		name string
		face text.Face
	}{
		{"builtin", wrapFace()},
		{"fallback", system.Face(14, 0, nil)},
		{"emoji", fontsys.WithEmoji(wrapFace(), 14, testEmoji(t))},
		{"track_pos", system.SpacedFace(14, 0, 2.5, nil)},
		{"track_neg", system.SpacedFace(14, 0, -1.0, nil)},
	}

	samples := []struct {
		name string
		s    string
	}{
		{"empty", ""},
		{"single_space", " "},
		{"single_newline", "\n"},
		{"double_newline", "\n\n"},
		{"crlf", "\r\n"},
		{"double_crlf", "\r\n\r\n"},
		{"trailing_nl", "a\n"},
		{"two_lines", "a\nb"},
		{"two_lines_trailing_nl", "a\nb\n"},
		{"three_lines", "a\nb\nc"},
		{"blank_lines", "\n\na\n\nb\n\n"},
		{"all_hard_breaks", "a\r\nb\rc\u2028d\u2029e\u0085f\vg\fh"},
		{"single_word", "hello"},
		{"korean", "빠른 갈색 여우가 게으른 개를 뛰어넘습니다. 한글은 공백에서만 줄바꿈이 일어나야 합니다.\n두 번째 문단도 길게 작성해서 테스트합니다.\n세 번째 문단"},
		{"korean_long_word", strings.Repeat("가나다라마바사아자차카타파하", 120)},
		{"emoji_zwj", "Hello 👍🏽 world 👩‍👩‍👧‍👦 👩🏽‍💻 🇰🇷🇺🇸 café e\u0301\nSecond line 👨‍👩‍👧‍👦🎉🔥\nThird"},
		{"emoji_long_word", strings.Repeat("👩\u200d💻👨\u200d👩\u200d👧🇰🇷👍🏽", 80)},
		{"bidi_rtl", "مرحبا بالعالم هذا نص عربي طويل لاختبار التفاف الأسطر بدقة عالية\nשלום עולם mixed English 12345 and العربية\nסוף"},
		{"cjk", "日本語のテキストは空白なしで折り返すことができます。次の文も長く続けて確認しましょう。\n漢字とひらがなとカタカナ。"},
		{"single_massive_ascii", strings.Repeat("the quick brown fox jumps over the lazy dog ", 150)},
		{"single_massive_korean_mixed", strings.Repeat("빠른 갈색 여우 jumps over 👩\u200d💻 مرحبا ", 150)},
		{"leading_spaces_then_words", strings.Repeat(" ", 2150) + "hello world foo bar baz"},
		{"words_then_trailing_spaces", "a b c d e f " + strings.Repeat(" ", 2200)},
		{"single_huge_ascii_word", strings.Repeat("abcdefghij", 400)},
		{"all_spaces_massive", strings.Repeat(" ", 2500)},
		{"cut_boundary_combining", strings.Repeat("word ", 204) + "ab\u0301cd " + strings.Repeat("tail ", 260)},
		{"cut_boundary_invalid_utf8", strings.Repeat("word ", 204) + "\xff\xfe\xc3" + strings.Repeat("more ", 260)},
		{"many_paragraphs", strings.Repeat("Paragraph with several words to wrap cleanly.\n", 40)},
	}

	widths := []float64{
		0, math.Copysign(0, -1), -1, 1, 10, 35, 80, 140, 240, 600, 10000,
		math.Inf(1), math.Inf(-1), math.NaN(),
	}

	for _, fs := range faces {
		for _, sm := range samples {
			ws := widths
			if len(sm.s) > 1500 && fs.name != "builtin" {
				ws = []float64{0, 10, 80, 240, 10000}
			}
			for _, maxW := range ws {
				fullSpans := WrapSpans(sm.s, fs.face, maxW)
				full := make([]string, len(fullSpans))
				for i, sp := range fullSpans {
					full[i] = sm.s[sp.Start:sp.End]
				}
				if fs.name == "builtin" {
					if wrapLines := Wrap(sm.s, fs.face, maxW); !slices.Equal(wrapLines, full) {
						t.Fatalf("%s/%s w=%v: Wrap != WrapSpans", fs.name, sm.name, maxW)
					}
				}

				limits := []int{-1, 0, 1, 2, 3, 5, len(full) - 1, len(full), len(full) + 1, math.MaxInt}
				seenLimit := map[int]bool{}
				for _, lim := range limits {
					if seenLimit[lim] {
						continue
					}
					seenLimit[lim] = true

					wantLines := full
					wantSpans := fullSpans
					wantTrunc := false
					if lim > 0 && len(full) > lim {
						wantLines = full[:lim]
						wantSpans = fullSpans[:lim]
						wantTrunc = true
					}

					// Run twice to exercise both cold and cached line-break paths.
					for pass := range 2 {
						gotLines, gotTrunc := WrapLimit(sm.s, fs.face, maxW, lim)
						if gotTrunc != wantTrunc || !slices.Equal(gotLines, wantLines) {
							t.Fatalf("%s/%s w=%v lim=%d pass=%d: WrapLimit=(%q, %v), want (%q, %v)",
								fs.name, sm.name, maxW, lim, pass, gotLines, gotTrunc, wantLines, wantTrunc)
						}
						gotSpans, gotSTrunc := WrapSpansLimit(sm.s, fs.face, maxW, lim)
						if gotSTrunc != wantTrunc || !slices.Equal(gotSpans, wantSpans) {
							t.Fatalf("%s/%s w=%v lim=%d pass=%d: WrapSpansLimit=(%v, %v), want (%v, %v)",
								fs.name, sm.name, maxW, lim, pass, gotSpans, gotSTrunc, wantSpans, wantTrunc)
						}
					}
				}
			}
		}
	}
}

func TestWrapLimitEarlyStopsWork(t *testing.T) {
	t.Parallel()
	face := wrapFace()

	t.Run("many_paragraphs", func(t *testing.T) {
		var sb strings.Builder
		for i := range 500 {
			if i > 0 {
				sb.WriteByte('\n')
			}
			fmt.Fprintf(&sb, "Paragraph %03d has enough words to wrap across multiple lines cleanly.", i)
		}
		doc := sb.String()
		fullCalls := 0
		full := WrapSpansBy(doc, func(a, b int) float64 {
			fullCalls++
			return Width(doc[a:b], face)
		}, 160)

		limCalls := 0
		got, trunc := WrapSpansByLimit(doc, func(a, b int) float64 {
			limCalls++
			return Width(doc[a:b], face)
		}, 160, 3)
		if !trunc || !slices.Equal(got, full[:3]) {
			t.Fatalf("got (%v, %v), want (%v, true)", got, trunc, full[:3])
		}
		if limCalls > 30 || limCalls*20 >= fullCalls {
			t.Fatalf("WrapSpansByLimit made %d width calls (full=%d); expected early stop", limCalls, fullCalls)
		}
	})

	t.Run("single_huge_paragraph", func(t *testing.T) {
		doc := strings.Repeat("alpha beta gamma delta epsilon zeta eta theta iota kappa ", 400)
		fullCalls := 0
		full := WrapSpansBy(doc, func(a, b int) float64 {
			fullCalls++
			return Width(doc[a:b], face)
		}, 180)

		limCalls := 0
		got, trunc := WrapSpansByLimit(doc, func(a, b int) float64 {
			limCalls++
			return Width(doc[a:b], face)
		}, 180, 3)
		if !trunc || !slices.Equal(got, full[:3]) {
			t.Fatalf("got (%v, %v), want (%v, true)", got, trunc, full[:3])
		}
		if limCalls > 40 || limCalls*20 >= fullCalls {
			t.Fatalf("WrapSpansByLimit made %d width calls (full=%d); expected O(maxLines)", limCalls, fullCalls)
		}
	})

	t.Run("single_huge_unbreakable_words", func(t *testing.T) {
		for name, doc := range map[string]string{
			"ascii":  strings.Repeat("abcdefghij", 400),
			"korean": strings.Repeat("가나다라마바사아자차", 250),
		} {
			fullCalls := 0
			full := WrapSpansBy(doc, func(a, b int) float64 {
				fullCalls++
				return Width(doc[a:b], face)
			}, 120)

			limCalls := 0
			got, trunc := WrapSpansByLimit(doc, func(a, b int) float64 {
				limCalls++
				return Width(doc[a:b], face)
			}, 120, 2)
			if !trunc || !slices.Equal(got, full[:2]) {
				t.Fatalf("%s: got (%v, %v), want (%v, true)", name, got, trunc, full[:2])
			}
			if limCalls > 40 || limCalls*10 >= fullCalls {
				t.Fatalf("%s: WrapSpansByLimit made %d width calls (full=%d); expected O(maxLines)", name, limCalls, fullCalls)
			}
		}
	})

	t.Run("nowrap_bounds_allocation", func(t *testing.T) {
		doc := strings.Repeat("a short line of text\n", 5000)
		lines, trunc := WrapLimit(doc, face, 0, 3)
		if !trunc || len(lines) != 3 {
			t.Fatalf("got len=%d trunc=%v, want 3/true", len(lines), trunc)
		}
		if cap(lines) > 16 {
			t.Fatalf("cap(lines) = %d, want bounded O(maxLines)", cap(lines))
		}
	})
}

// TestWrapSpansByLimitExtremeWidthEstimate guards wrapWideLimitInto's prefix
// byte-budget calculation against int overflow and divide-by-zero when
// maxW * bytesPerPx reaches 1<<61, (1<<61)+1, 1<<62, MaxFloat64, or tiny values.
func TestWrapSpansByLimitExtremeWidthEstimate(t *testing.T) {
	t.Parallel()
	// Paragraph >= 2048 bytes so wrapWideLimitInto enters its prefix budget check.
	doc := strings.Repeat("word ", 600) // 3000 bytes

	for _, tc := range []struct {
		name       string
		maxW       float64
		bytesPerPx float64
	}{
		{"prod_1<<61", float64(uint64(1) << 53), 256},
		{"prod_1<<61_plus_1", float64((uint64(1)<<61)+1) / 256, 256},
		{"prod_1<<62", float64(uint64(1) << 54), 256},
		{"prod_max_float", math.MaxFloat64, 256},
		{"prod_inf", math.Inf(1), 256},
		{"prod_near_len", float64(len(doc) - 1), 1},
		{"prod_tiny", 1e-12, 1e-12},
	} {
		t.Run(tc.name, func(t *testing.T) {
			width := func(a, b int) float64 {
				// Make spans > 200 bytes exceed maxW so wrapping produces multiple lines.
				if b-a > 200 {
					if math.IsInf(tc.maxW, 1) {
						return math.NaN()
					}
					return math.Inf(1)
				}
				return 0
			}
			full := wrapWideLimitInto(nil, doc, 0, width, tc.maxW, tc.bytesPerPx, 0)
			got := wrapWideLimitInto(nil, doc, 0, width, tc.maxW, tc.bytesPerPx, 2)
			if len(full) > 2 {
				if len(got) <= 2 || !slices.Equal(got[:2], full[:2]) {
					t.Fatalf("wrapWideLimitInto = %v, want prefix %v with len > 2", got, full[:2])
				}
			} else if !slices.Equal(got, full) {
				t.Fatalf("wrapWideLimitInto = %v, want %v", got, full)
			}

			// Also exercise via public WrapSpansByLimit.
			fullPub := WrapSpansBy(doc, width, tc.maxW)
			gotPub, trunc := WrapSpansByLimit(doc, width, tc.maxW, 2)
			wantTrunc := len(fullPub) > 2
			wantPub := fullPub
			if wantTrunc {
				wantPub = fullPub[:2]
			}
			if trunc != wantTrunc || !slices.Equal(gotPub, wantPub) {
				t.Fatalf("WrapSpansByLimit = (%v, %v), want (%v, %v)", gotPub, trunc, wantPub, wantTrunc)
			}
		})
	}
}

func TestAppendLineBreaksPrefixMatchesFull(t *testing.T) {
	t.Parallel()
	samples := []string{
		strings.Repeat("the quick brown fox ", 120),
		strings.Repeat("a .5 (  100%) \"quoted\" well-known ", 80),
		strings.Repeat("한글 텍스트와 日本語と emoji 👩\u200d💻 e\u0301 ", 80),
		strings.Repeat("word ", 60) + "a\u0301b " + strings.Repeat("tail ", 60),
		strings.Repeat("word ", 60) + "\xff\xfe\xc3" + strings.Repeat("more ", 60),
	}
	var scratch []int
	for _, s := range samples {
		full := findLineBreaks(s)
		for _, cut := range []int{10, 17, 63, 64, 65, 299, 300, 301, 302, 303, 304, 305, len(s) / 2, len(s) - 1} {
			if cut >= len(s) {
				continue
			}
			pref := appendLineBreaksPrefix(scratch[:0], s, cut)
			if len(pref) > len(full) || !slices.Equal(pref, full[:len(pref)]) {
				t.Fatalf("cut=%d on %q...: prefix=%v not a prefix of full=%v", cut, s[:min(40, len(s))], pref, full[:min(len(full), len(pref)+3)])
			}
		}
	}
}

type wrapLimitDiffInput struct {
	s        string
	maxW     float64
	maxLines int
}

type wrapLimitDiffOutput struct {
	lines     []string
	truncated bool
}

func TestWrapLimitDiffHomun(t *testing.T) {
	spec := homun.DiffSpec[wrapLimitDiffInput, wrapLimitDiffOutput]{
		Gen: homun.Custom(func(s *homun.Source) wrapLimitDiffInput {
			parts := s.Draw(gen.SliceOf(gen.OneOfSlice(homunWrapTokens), 0, 18))
			return wrapLimitDiffInput{
				s:        strings.Join(parts, ""),
				maxW:     s.Draw(genWrapWidth()),
				maxLines: s.Draw(gen.OneOf(-1, 0, 1, 2, 3, 4, 8)),
			}
		}),
		Reference: func(in wrapLimitDiffInput) (wrapLimitDiffOutput, error) {
			lines := Wrap(in.s, wrapFace(), in.maxW)
			trunc := false
			if in.maxLines > 0 && len(lines) > in.maxLines {
				lines = lines[:in.maxLines]
				trunc = true
			}
			return wrapLimitDiffOutput{lines: lines, truncated: trunc}, nil
		},
		Candidate: func(in wrapLimitDiffInput) (wrapLimitDiffOutput, error) {
			lines, trunc := WrapLimit(in.s, wrapFace(), in.maxW, in.maxLines)
			return wrapLimitDiffOutput{lines: lines, truncated: trunc}, nil
		},
		Equal: func(a, b wrapLimitDiffOutput) bool {
			return a.truncated == b.truncated && slices.Equal(a.lines, b.lines)
		},
	}
	homun.CheckDiff(t, spec, homun.WithPropID("textlayout_wrap_limit_vs_wrap"), homun.WithChecks(400))
}

func BenchmarkWrapLimitMultiParagraph(b *testing.B) {
	face := wrapFace()
	var sb strings.Builder
	for i := range 200 {
		if i > 0 {
			sb.WriteByte('\n')
		}
		fmt.Fprintf(&sb, "Paragraph %03d: The quick brown fox jumps over the lazy dog and wraps nicely across lines.", i)
	}
	doc := sb.String()
	for _, maxLines := range []int{1, 3, 0} {
		name := fmt.Sprintf("max=%d", maxLines)
		if maxLines == 0 {
			name = "unlimited"
		}
		b.Run(name, func(b *testing.B) {
			w := 180.0
			b.ReportAllocs()
			for b.Loop() {
				w = 180 + math.Mod(w*1.618, 240)
				WrapLimit(doc, face, w, maxLines)
			}
		})
	}
}

func BenchmarkWrapLimitSingleLongParagraph(b *testing.B) {
	face := fontsys.Builtin().Face(14, 0, nil)
	asciiDoc := strings.Repeat("alpha beta gamma delta epsilon zeta eta theta iota kappa ", 400)
	koreanDoc := strings.Repeat("빠른 갈색 여우가 게으른 개를 뛰어넘습니다 한글 줄바꿈 테스트 ", 200)
	for _, tc := range []struct {
		name string
		doc  string
	}{
		{"ascii", asciiDoc},
		{"korean", koreanDoc},
	} {
		for _, maxLines := range []int{1, 3, 0} {
			limName := fmt.Sprintf("max=%d", maxLines)
			if maxLines == 0 {
				limName = "unlimited"
			}
			b.Run(tc.name+"/"+limName, func(b *testing.B) {
				w := 180.0
				b.ReportAllocs()
				for b.Loop() {
					w = 180 + math.Mod(w*1.618, 240)
					WrapLimit(tc.doc, face, w, maxLines)
				}
			})
		}
	}
}

func BenchmarkWrapLimitNoWrap(b *testing.B) {
	face := wrapFace()
	doc := strings.Repeat("one hard line of text in a large multi-line log or chat transcript\n", 500)
	for _, maxLines := range []int{1, 3, 0} {
		name := fmt.Sprintf("max=%d", maxLines)
		if maxLines == 0 {
			name = "unlimited"
		}
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				WrapLimit(doc, face, 0, maxLines)
			}
		})
	}
}
