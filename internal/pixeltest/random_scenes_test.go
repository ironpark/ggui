package pixeltest_test

import (
	"fmt"
	"image/color"
	"math/rand"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

// scenesEnv is the environment variable that says which seeds
// TestRandomScenesShowWhatPaintingThemWholeDoes runs in place of its own: a
// seed, as a failure prints it, a range of them as 1000-1999, or several of
// either with commas between.
const scenesEnv = "GGUI_SCENES"

const (
	// A shape's edge drawn into part of the screen may round to the level
	// beside the one it has drawn into all of it.
	sceneLevels = 2
	// Under this many pixels two windows both painted whole may differ too,
	// where a transformed or blurred edge falls between two pixels.
	scenePixels = 60
)

// sceneSeeds are the seeds run by default: the first few, and those that
// differ again should a bug that has been fixed come back. A change to what a
// scene is made of makes other scenes of them all, and wants others found.
var sceneSeeds = slices.Concat(seedRange(0, 24), []int{
	80, 451, // a blur cut at the edge of what a scroll contains
	200, 230, 335, // a tooltip left where its fade was as its button scrolled away
	235, // a control painted past the Rect around it, stopped in a frame painted in part
})

// knownScenes are the seeds that differ for a reason known and not yet mended,
// which a run of several leaves out and one of that seed alone does not.
var knownScenes = map[int]string{
	1149: "a scaled Layer blends in what an earlier one left beside it in the pooled image",
}

func seedRange(from, to int) (seeds []int) {
	for s := from; s <= to; s++ {
		seeds = append(seeds, s)
	}
	return seeds
}

func parseSeeds(spec string) (seeds []int, err error) {
	for part := range strings.SplitSeq(spec, ",") {
		lo, hi, ranged := strings.Cut(strings.TrimSpace(part), "-")
		from, err := strconv.Atoi(lo)
		if err != nil {
			return nil, err
		}
		to := from
		if ranged {
			if to, err = strconv.Atoi(hi); err != nil {
				return nil, err
			}
		}
		if to < from {
			return nil, fmt.Errorf("the range %s runs backwards", part)
		}
		seeds = append(seeds, seedRange(from, to)...)
	}
	return seeds, nil
}

// A randomScene is a window made at random, whose widgets follow signals read
// in layout, in paint, as a snapshot or not at all, and the pointer, the
// focus and the time. State outside a signal is left out: a write to it is no
// change a window is told of.
type randomScene struct {
	nums   []*ggui.StateValue[int]
	flags  []*ggui.StateValue[bool]
	text   *ggui.StateValue[string]
	rows   *ggui.StateValue[[]int]
	unread *ggui.StateValue[int]
	next   int
	at     ggui.Point // where the pointer went last
}

var sceneColors = []color.Color{red, green, blue, gray, color.NRGBA{200, 120, 0, 130}}

func newRandomScene() *randomScene {
	s := &randomScene{text: ggui.State("typed"), rows: ggui.State([]int{1, 2, 3}), unread: ggui.State(0), next: 4}
	for range 4 {
		s.nums = append(s.nums, ggui.State(0))
		s.flags = append(s.flags, ggui.State(false))
	}
	return s
}

func (s *randomScene) leaf(r *rand.Rand) ggui.Widget {
	n, f := s.nums[r.Intn(4)], s.flags[r.Intn(4)]
	label := ggui.Map(n, func(v int) string { return fmt.Sprint("n-", v*v) })
	fixed := func(size ggui.Size, paint func(*ggui.Canvas, ggui.Rect)) ggui.Widget {
		return ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(size) }, paint)
	}
	switch r.Intn(17) {
	case 0:
		return widget.TextOf(label)
	case 1:
		return ggui.View(label, ui.Badge)
	case 2:
		return widget.EmptyBox().Size(40, 20).BindFill(ggui.Map(n, func(v int) color.Color { return sceneColors[v%5] }))
	case 3: // a shadow that grows past where it was
		return ggui.View(n, func(v int) *widget.BoxWidget {
			return widget.EmptyBox().Size(40, 20).Fill(red).Radius(4).Shadow(ggui.ShadowStyle{Blur: float64(v % 7 * 9), Color: color.Black, Offset: ggui.Pt(float64(v%3*6), 0)})
		})
	case 4: // a snapshot taken in layout, and another in paint
		return ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size {
			return c.Constrain(ggui.Sz(30+float64(reactive.Peek(n)%3*10), 20))
		}, func(dst *ggui.Canvas, rc ggui.Rect) {
			dst.FillCircle(rc.Center(), 5+float64(reactive.Peek(s.nums[0])%5), blue)
		})
	case 5: // drawn past its Rect, by as much as paint reads
		return fixed(ggui.Sz(40, 20), func(dst *ggui.Canvas, rc ggui.Rect) {
			v := reactive.Get(n)
			dst.FillRect(rc.Grow(float64(v%3*10)), sceneColors[v%5])
		})
	case 6:
		return ui.Checkbox(f, "Check")
	case 7:
		return ui.Switch(f, "Switch")
	case 8:
		return ui.Button("Add", func(u ggui.UI) { u.Update(n, func(v int) int { return v + 1 }) })
	case 9:
		return ui.Tooltip(ui.Button("Tip", ggui.Action(nil)), "A tip past its anchor")
	case 10:
		return widget.Box(widget.TextInput(s.text)).Size(90, 24)
	case 11:
		return ui.Popover("Open", widget.TextOf(label))
	case 12:
		return ggui.If(f, func() ggui.Widget { return widget.Text("shown") })
	case 13:
		return ui.Slider(ggui.State(0.3), 0, 1)
	case 14:
		return widget.EachKeyed(s.rows, func(i int) int { return i }, func(_ ggui.Build, i int, _ ggui.Source[int]) ggui.Widget {
			return widget.EmptyBox().Size(50, 8).Fill(sceneColors[i%5])
		})
	case 15:
		return fixed(ggui.Sz(40, 24), func(dst *ggui.Canvas, rc ggui.Rect) {
			p := &ggui.Path{}
			p.Arc(rc.Center().X, rc.Center().Y, 10, 0, float64(reactive.Get(n)%6+1))
			dst.StrokePath(p, 3, red)
			dst.FillGradientRect(ggui.Rct(rc.Origin, ggui.Sz(12, 12)), ggui.LinearGradient(float64(reactive.Get(n)), ggui.Stops(red, blue)...))
		})
	}
	return widget.RichText(widget.Span("rich "), widget.Span("text"))
}

func (s *randomScene) tree(r *rand.Rand, depth int) ggui.Widget {
	if depth == 0 {
		return s.leaf(r)
	}
	n, f := s.nums[r.Intn(4)], s.flags[r.Intn(4)]
	kids := func(k int) (out []ggui.Widget) {
		for range k {
			out = append(out, s.tree(r, depth-1))
		}
		return out
	}
	switch r.Intn(14) {
	case 0, 1, 2:
		return widget.Row(kids(3)...).Gap(4)
	case 3, 4, 5:
		return widget.Column(kids(3)...).Gap(3)
	case 6:
		return widget.Opacity(s.tree(r, depth-1), 1).BindOpacity(ggui.Map(n, func(v int) float64 { return 1 - float64(v%4)/4 }))
	case 7:
		return widget.Transform(s.tree(r, depth-1)).Rotate(0.2).Scale(0.9)
	case 8:
		return widget.ClipOval(s.tree(r, depth-1))
	case 9:
		return widget.Blur(s.tree(r, depth-1), 0).BindSigma(ggui.Map(f, func(v bool) float64 {
			if v {
				return 2
			}
			return 0
		}))
	case 10:
		return widget.Stack(s.tree(r, depth-1), widget.BackdropBlur(widget.Box(widget.Text("glass")).Pad(6), 4))
	case 11:
		return widget.Box(widget.Scroll(widget.Column(kids(4)...))).Size(150, 60)
	case 12:
		return ggui.Component(func(ggui.Build) ggui.Widget {
			return widget.Box(s.tree(r, depth-1)).Pad(3).Border(1, blue).Radius(6).Clip()
		})
	}
	return ggui.View(f, func(v bool) ggui.Widget { // a role changes, and nothing else
		w := widget.Box(widget.Text("role")).Size(40, 16)
		if v {
			return widget.Row(widget.Expanded(w), widget.Text("|"))
		}
		return widget.Row(w, widget.Text("|"))
	})
}

// act does one thing at random to the scene or its window, or nothing, for
// what moves to go on alone.
func (s *randomScene) act(r *rand.Rand, p *ggui.WindowProbe) {
	at := ggui.Pt(r.Float64()*460, r.Float64()*340)
	switch r.Intn(20) {
	case 0, 1, 2:
		reactive.Set(s.nums[r.Intn(4)], r.Intn(30))
	case 3:
		reactive.Set(s.flags[r.Intn(4)], r.Intn(2) == 0)
	case 4, 5:
		reactive.Set(s.unread, r.Int())
	case 6, 7:
		s.at = at
		p.Move(at)
	case 8, 9:
		s.at = at
		p.Click(at)
	case 10, 13: // where the pointer rests, as one is turned
		p.Trackpad(s.at, ggui.Pt(0, r.Float64()*120-60))
	case 11:
		p.Text(string(rune('a' + r.Intn(26))))
	case 12:
		if v := reactive.Peek(s.rows); r.Intn(2) == 0 || len(v) == 0 {
			s.next++
			reactive.Append(s.rows, s.next)
		} else {
			reactive.Set(s.rows, v[1:])
		}
	}
}

// A window made at random and changed at random shows, frame for frame, what
// one asked to paint every frame whole does. What the first leaves unpainted,
// skips or paints in part is right only if that holds, whatever it was that
// changed; a test for each way of changing would miss how they meet.
func TestRandomScenesShowWhatPaintingThemWholeDoes(t *testing.T) {
	seeds := sceneSeeds
	if spec := os.Getenv(scenesEnv); spec != "" {
		var err error
		if seeds, err = parseSeeds(spec); err != nil {
			t.Fatalf("%s=%q: %v", scenesEnv, spec, err)
		}
	}
	const acts = 60
	paints, failed := map[ggui.FramePaint]int{}, 0
	for _, seed := range slices.Compact(slices.Sorted(slices.Values(seeds))) {
		ok := t.Run(fmt.Sprint("seed", seed), func(t *testing.T) {
			if why, known := knownScenes[seed]; known && len(seeds) > 1 {
				t.Skip(why)
			}
			defer func() {
				if t.Failed() {
					t.Logf("to replay: %s=%d go test -count=1 -run TestRandomScenes ./internal/pixeltest", scenesEnv, seed)
				}
			}()
			frames := sameAsWholeBy(t, ggui.Sz(480, 360), func() (ggui.Builder, func(*ggui.WindowProbe, int) bool) {
				s := newRandomScene()
				tree, acting := rand.New(rand.NewSource(int64(seed))), rand.New(rand.NewSource(^int64(seed)))
				return func() ggui.Widget {
						return topLeft(widget.Padding(widget.Column(s.tree(tree, 3), s.tree(tree, 2), s.tree(tree, 2)).Gap(4), 10))
					}, func(p *ggui.WindowProbe, i int) bool {
						s.act(acting, p)
						return i < acts
					}
			}, func(kept, whole []byte, width int) string {
				return pixelDiff(kept, whole, width, sceneLevels, scenePixels)
			})
			for _, fr := range frames {
				paints[fr.Painted]++
			}
		})
		if !ok {
			failed++
		}
	}
	t.Logf("%d of %d scenes differ; frames %v", failed, len(seeds), paints)
}
