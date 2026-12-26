package widget

import (
	"math"
	"slices"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/paragraph"
	"github.com/ironpark/ggui/internal/textlayout"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/goregular"
)

// sameTextLayout fails the test when got, laid out before at other widths,
// is not laid out as want, laid out afresh.
func sameTextLayout(t *testing.T, what string, got, want *TextWidget) {
	t.Helper()
	if !slices.Equal(got.lines, want.lines) || !slices.Equal(got.widths, want.widths) {
		t.Fatalf("%s: lines %q of widths %v, want %q of %v", what, got.lines, got.widths, want.lines, want.widths)
	}
	if got.natural != want.natural || got.ascent != want.ascent || got.lead != want.lead {
		t.Fatalf("%s: size %v, ascent %v, lead %v; want %v, %v, %v", what, got.natural, got.ascent, got.lead, want.natural, want.ascent, want.lead)
	}
	if got.Truncated() != want.Truncated() {
		t.Fatalf("%s: truncated %v, want %v", what, got.Truncated(), want.Truncated())
	}
	if got.wrapped != want.wrapped {
		t.Fatalf("%s: laid out for %+v, want %+v", what, got.wrapped, want.wrapped)
	}
	if got.dir() != want.dir() {
		t.Fatalf("%s: direction %v, want %v", what, got.dir(), want.dir())
	}
	// A Text keeps the place for reordered lines once it had some.
	pieces := func(w *TextWidget, i int) []paragraph.Piece {
		if w.bidi == nil {
			return nil
		}
		return w.bidi.lines[i]
	}
	for i := range want.lines {
		a, b := pieces(got, i), pieces(want, i)
		if len(a) != len(b) || paragraph.Width(a) != paragraph.Width(b) {
			t.Fatalf("%s: line %d is reordered in %d pieces, want %d", what, i, len(a), len(b))
		}
	}
}

// A Text laid out at one width after another is laid out at each as a new
// one is, whichever of its lines it could keep: down and up through the
// widths about its own, with no room and with no limit, at every setting
// that cuts or orders its lines.
func TestTextResizedIsLaidOutAsAFreshOne(t *testing.T) {
	t.Parallel()
	texts := []string{
		"", "one", "a label of words", "ends in spaces   ", "  starts with them", "two\nlines", "ends in a break\n",
		"unbreakablelabel", "שלום עולם", "mixed שלום and more", "…",
	}
	settings := map[string]func(*TextWidget){
		"wrapping":               func(*TextWidget) {},
		"no wrap":                func(w *TextWidget) { w.NoWrap() },
		"ellipsis":               func(w *TextWidget) { w.Ellipsis() },
		"no wrap, ellipsis":      func(w *TextWidget) { w.NoWrap().Ellipsis() },
		"one line at most":       func(w *TextWidget) { w.MaxLines(1) },
		"no wrap, one line":      func(w *TextWidget) { w.NoWrap().MaxLines(1) },
		"two lines, ellipsis":    func(w *TextWidget) { w.MaxLines(2).Ellipsis() },
		"line height, right":     func(w *TextWidget) { w.LineHeight(1.7).Align(1) },
		"tracked":                func(w *TextWidget) { w.Tracking(-0.05) },
		"no wrap, one, ellipsis": func(w *TextWidget) { w.NoWrap().MaxLines(1).Ellipsis() },
	}
	font := ggui.MustFont(goregular.TTF)
	envs := map[string]ggui.Env{
		"left to right": {},
		"right to left": ggui.Env{}.With(ggui.DirectionKey, ggui.DirRTL),
	}
	reused := 0
	for _, s := range texts {
		for name, set := range settings {
			build := func() *TextWidget {
				w := Text(s).Font(font).Size(13)
				set(w)
				return w
			}
			for _, scale := range []float64{1, 1.25, 1.5} {
				lay := func(w *TextWidget, maxW float64, env ggui.Env) {
					env = env.With(ggui.LanguageKey, "")
					w.resolved = env.ResolveText(w.style)
					w.lineBox = lineHeightSet(env, w.style)
					w.layoutLines(maxW, env, scale)
				}
				natural := build()
				lay(natural, math.Inf(1), ggui.Env{})
				own := natural.natural.W
				widths := []float64{math.Inf(1), 0, 1, own, 0, own + 50, math.Inf(1), -1, own}
				for w := own + 6; w > own-30; w -= 1.3 {
					widths = append(widths, w)
				}
				widths = append(widths, own-textlayout.Slack/2, own+30, own-textlayout.Slack*2, own+20, own+10, own/2, own+10)
				kept := build()
				var envName string
				for i, maxW := range widths {
					// The direction changes midway, at a width it fits in too.
					if envName = "left to right"; i > len(widths)-4 {
						envName = "right to left"
					}
					var before *string
					if len(kept.lines) > 0 {
						before = &kept.lines[0]
					}
					lay(kept, maxW, envs[envName])
					if before == &kept.lines[0] {
						reused++
					}
					fresh := build()
					lay(fresh, maxW, envs[envName])
					sameTextLayout(t, s+", "+name+", "+envName, kept, fresh)
				}
			}
		}
	}
	if reused == 0 {
		t.Fatal("no layout was reused: nothing is tested")
	}
}

// A label that fits is not wrapped and measured again at each width of a
// window being resized, nor are its glyphs laid out again. A change of
// what it is set in lays it out again though it fits.
func TestALabelThatFitsKeepsItsLineAcrossWidths(t *testing.T) {
	t.Parallel()
	for name, w := range map[string]*TextWidget{
		"wrapping": Text("a label"),
		"ellipsis": Text("a label").NoWrap().Ellipsis(),
		"RTL":      Text("שלום"),
	} {
		scale := 1.0
		// kept lays w out and reports whether it kept its line.
		kept := func(maxW float64) bool {
			w.glyphScale = scale // as painting it leaves it
			var before *string
			if len(w.lines) > 0 {
				before = &w.lines[0]
			}
			env := ggui.Env{}
			w.resolved = env.ResolveText(w.style)
			w.layoutLines(maxW, env, scale)
			same := before == &w.lines[0]
			if same != (w.glyphScale == scale) {
				t.Errorf("%s: the line was kept %v and its glyphs %v", name, same, !same)
			}
			return same
		}
		kept(300)
		for maxW := 290.0; maxW > 100; maxW -= 7.3 {
			if !kept(maxW) {
				t.Fatalf("%s: laid out again at %v", name, maxW)
			}
		}
		if kept(10) {
			t.Errorf("%s: kept at a width it does not fit in", name)
		}
		if kept(200) {
			t.Errorf("%s: kept its cut lines at a width it fits in", name)
		}
		if scale = 2; kept(210) {
			t.Errorf("%s: kept at another display scale", name)
		}
		w.wrapped.generation--
		if kept(220) {
			t.Errorf("%s: kept through a change of the fonts", name)
		}
		w.Font(ggui.MustFont(gomono.TTF))
		w.wrapDirty = true // as Layout finds
		if kept(230) {
			t.Errorf("%s: kept in another font", name)
		}
	}
}
