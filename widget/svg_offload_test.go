package widget

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"weak"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/svgx"
)

// A clock (1 s round), its hand turning and a dot on it bobbing and
// fading, over a dial and under a cap drawn after the hand.
const svgOffloadDoc = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="-10 -10 120 120">
  <circle cx="50" cy="50" r="45" fill="#246"/>
  <g transform="translate(50 50)">
    <animateTransform attributeName="transform" type="rotate" additive="sum" values="0;360" dur="2s" repeatCount="indefinite"/>
    <rect x="-4" y="-40" width="8" height="40" fill="#e84"/>
    <g>
      <animateTransform attributeName="transform" type="translate" values="0 -36;0 -26;0 -36" keyTimes="0;0.5;1" dur="1s" repeatCount="indefinite" calcMode="spline" keySplines="0.4 0 0.6 1;0.4 0 0.6 1"/>
      <animate attributeName="opacity" values="1;0.3;1" dur="1s" repeatCount="indefinite"/>
      <circle r="7" fill="#8e4"/>
    </g>
  </g>
  <circle cx="50" cy="50" r="9" fill="#fd4"/>
</svg>`

func offloadProbe(t *testing.T, src string) (*ggui.WindowProbe, *[]ggui.MotionLayer, *time.Time) {
	t.Helper()
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	t.Cleanup(ggui.SetClock(func() time.Time { return now }))
	doc, err := ParseSVG([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	p := ggui.NewWindowProbe(func() ggui.Widget {
		return Align(SVG(doc).Size(120, 120)).At(0, 0)
	}, ggui.Sz(200, 200))
	t.Cleanup(p.Close)
	layers := new([]ggui.MotionLayer)
	p.SetMotionHook(func(l []ggui.MotionLayer) bool {
		for _, layer := range l {
			for _, tr := range layer.Tracks {
				if err := trackShape(tr); err != nil {
					t.Errorf("layer %d: track of %v: %v", layer.ID, tr.Property, err)
				}
			}
		}
		*layers = append((*layers)[:0], l...)
		return true
	})
	return p, layers, &now
}

// trackShape is what a compositor refuses in the keys of tr: times not
// from 0 to 1 in order, one to each value, and an ease between each two.
func trackShape(tr ggui.MotionTrack) error {
	n := len(tr.Values)
	switch {
	case n == 0:
		return errors.New("no values")
	case n == 1:
		return nil
	case tr.Duration <= 0:
		return fmt.Errorf("lasts %v", tr.Duration)
	case tr.Times != nil && (len(tr.Times) != n || tr.Times[0] != 0 || tr.Times[n-1] != 1 || !slices.IsSorted(tr.Times)):
		return fmt.Errorf("times %v for %d values", tr.Times, n)
	case tr.Eases != nil && len(tr.Eases) != n-1:
		return fmt.Errorf("%d eases for %d values", len(tr.Eases), n)
	}
	return nil
}

// An SVG that turns, moves and fades its groups plays in the compositor:
// the window asks for no frames, and its layers loop as the document does.
func TestAnAnimatedSVGPlaysInTheCompositor(t *testing.T) {
	p, layers, _ := offloadProbe(t, svgOffloadDoc)
	fr := p.Step(0)
	if fr.Next || !fr.Wake.IsZero() {
		t.Fatalf("an SVG in the compositor asked Next=%v Wake=%v, want no frames", fr.Next, fr.Wake)
	}
	var turns, fades, sprites int
	for _, l := range *layers {
		if l.Content.Kind == ggui.MotionSprite {
			sprites++
		}
		for _, tr := range l.Tracks {
			switch {
			case tr.Property == ggui.MotionRotate && len(tr.Values) > 1:
				turns++
				if tr.Duration != 2*time.Second || !math.IsInf(tr.Repeat, 1) {
					t.Errorf("the hand turns over %v, %v times, want 2s without end", tr.Duration, tr.Repeat)
				}
			case tr.Property == ggui.MotionOpacity && len(tr.Values) > 1:
				fades++
			}
		}
	}
	if turns != 1 || fades != 1 || sprites != 4 {
		t.Fatalf("%d turning, %d fading and %d drawn of %d layers, want 1, 1 and 4", turns, fades, sprites, len(*layers))
	}
}

// What the compositor shows, moving the layers by their tracks, is the
// picture the SVG draws, at every moment of its loop.
func TestTheCompositorShowsWhatTheSVGDraws(t *testing.T) {
	p, layers, _ := offloadProbe(t, svgOffloadDoc)
	p.Step(0)
	if len(*layers) == 0 {
		t.Fatal("no layers")
	}
	doc, _ := ParseSVG([]byte(svgOffloadDoc))
	root := (*layers)[0]
	for _, at := range []time.Duration{0, 90 * time.Millisecond, 333 * time.Millisecond, 777 * time.Millisecond, 1250 * time.Millisecond, 1999 * time.Millisecond} {
		want := image.NewRGBA(image.Rect(0, 0, root.Frame.Dx(), root.Frame.Dy()))
		k := float64(root.Frame.Dx()) / 120
		if err := doc.Draw(want, svgx.NewMatrix(k, 0, 0, k, 10*k, 10*k), &svgx.DrawOptions{Time: at}); err != nil {
			t.Fatal(err)
		}
		got := compose(*layers, at)
		if f := offPixels(got, want, 40); f > 0.005 {
			t.Errorf("at %v %.2f%% of the compositor's pixels are off from the SVG's", at, 100*f)
		}
	}
}

// compose draws layers as a compositor would at d after their tracks
// began, in the pixels of the first, the root.
func compose(layers []ggui.MotionLayer, d time.Duration) *image.RGBA {
	root := layers[0]
	out := image.NewRGBA(image.Rect(0, 0, root.Frame.Dx(), root.Frame.Dy()))
	byID := map[uint64]int{}
	for i, l := range layers {
		byID[l.ID] = i
	}
	// toParent maps a point of layer i's Frame to its parent's.
	type affine struct{ a, b, c, d, e, f float64 } // x' = a x + c y + e, y' = b x + d y + f
	mul := func(p, q affine) affine {
		return affine{p.a*q.a + p.c*q.b, p.b*q.a + p.d*q.b, p.a*q.c + p.c*q.d, p.b*q.c + p.d*q.d, p.a*q.e + p.c*q.f + p.e, p.b*q.e + p.d*q.f + p.f}
	}
	local := func(l ggui.MotionLayer) (affine, float64) {
		tx, ty, rot, sx, sy, op := 0.0, 0.0, 0.0, 1.0, 1.0, 1.0
		for _, tr := range l.Tracks {
			v := trackAt(tr, d)
			switch tr.Property {
			case ggui.MotionTranslateX:
				tx = v
			case ggui.MotionTranslateY:
				ty = v
			case ggui.MotionRotate:
				rot = v
			case ggui.MotionScale:
				sx, sy = v, v
			case ggui.MotionScaleX:
				sx = v
			case ggui.MotionScaleY:
				sy = v
			case ggui.MotionOpacity:
				op = v
			}
		}
		ax, ay := float64(l.AnchorX), float64(l.AnchorY)
		cos, sin := math.Cos(rot), math.Sin(rot)
		rs := affine{cos * sx, sin * sx, -sin * sy, cos * sy, 0, 0}
		toAnchor := affine{1, 0, 0, 1, -ax, -ay}
		back := affine{1, 0, 0, 1, float64(l.Frame.Min.X) + ax + tx, float64(l.Frame.Min.Y) + ay + ty}
		return mul(back, mul(rs, toAnchor)), op
	}
	for _, l := range layers[1:] {
		sp := l.Content.Sprite
		if l.Content.Kind == ggui.MotionFrames {
			j := 0
			for _, tr := range l.Tracks {
				if tr.Property == ggui.MotionFrame {
					j = min(max(int(trackAt(tr, d)), 0), len(l.Content.Frames)-1)
				}
			}
			sp = l.Content.Frames[j]
		}
		if sp == nil {
			continue
		}
		m, alpha := local(l)
		for p := l.Parent; p != root.ID; p = layers[byID[p]].Parent {
			pm, pa := local(layers[byID[p]])
			m, alpha = mul(pm, m), alpha*pa
		}
		det := m.a*m.d - m.b*m.c
		inv := affine{m.d / det, -m.b / det, -m.c / det, m.a / det, 0, 0}
		inv.e, inv.f = -(inv.a*m.e + inv.c*m.f), -(inv.b*m.e + inv.d*m.f)
		for y := range out.Rect.Dy() {
			for x := range out.Rect.Dx() {
				px, py := float64(x)+0.5, float64(y)+0.5
				sx := inv.a*px + inv.c*py + inv.e
				sy := inv.b*px + inv.d*py + inv.f
				ix, iy := int(math.Floor(sx)), int(math.Floor(sy))
				if ix < 0 || iy < 0 || ix >= sp.Rect.Dx() || iy >= sp.Rect.Dy() {
					continue
				}
				s := sp.Pix[iy*sp.Stride+ix*4:]
				o := out.Pix[y*out.Stride+x*4:]
				sa := float64(s[3]) * alpha / 255
				for c := range 4 {
					o[c] = uint8(math.Round(float64(s[c])*alpha + float64(o[c])*(1-sa)))
				}
			}
		}
	}
	return out
}

// trackAt is tr's value d after it began, between keyframes in a straight
// line, and once played through its last if held, else its first.
func trackAt(tr ggui.MotionTrack, d time.Duration) float64 {
	if len(tr.Values) == 1 || tr.Duration <= 0 {
		return float64(tr.Values[0])
	}
	f := math.Mod(d.Seconds()/tr.Duration.Seconds(), 1)
	if !math.IsInf(tr.Repeat, 1) && d >= time.Duration(float64(tr.Duration)*max(tr.Repeat, 1)) {
		if !tr.Hold {
			return float64(tr.Values[0]) // played through, and let go
		}
		f = 1
	}
	for j := 1; j < len(tr.Values); j++ {
		t0, t1 := float64(tr.Times[j-1]), float64(tr.Times[j])
		if f <= t1 {
			if len(tr.Eases) >= j && tr.Eases[j-1].Kind == ggui.MotionStep {
				if f < t1 {
					return float64(tr.Values[j-1])
				}
				continue
			}
			u := (f - t0) / (t1 - t0)
			return float64(tr.Values[j-1]) + (float64(tr.Values[j])-float64(tr.Values[j-1]))*u
		}
	}
	return float64(tr.Values[len(tr.Values)-1])
}

// offPixels is the share of a's pixels a channel of which is further than
// by from b's: resampling a sprite leaves the edges of shapes a little
// off, and nothing more.
func offPixels(a, b *image.RGBA, by int) float64 {
	off := 0
	for i := 0; i < len(a.Pix); i += 4 {
		for c := range 4 {
			if d := int(a.Pix[i+c]) - int(b.Pix[i+c]); d > by || d < -by {
				off++
				break
			}
		}
	}
	return float64(off) / float64(len(a.Pix)/4)
}

// Overrides that change at every paint, as a gaze following the pointer,
// play by frames; once they rest, the compositor plays it again.
func TestAnSVGMovedByOverridesPlaysByFramesUntilTheyRest(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	defer ggui.SetClock(func() time.Time { return now })()
	doc, err := ParseSVG([]byte(strings.Replace(svgOffloadDoc, `<circle cx="50" cy="50" r="9"`, `<circle id="cap" cx="50" cy="50" r="9"`, 1)))
	if err != nil {
		t.Fatal(err)
	}
	ctrl := &SVGController{}
	look := ggui.State(0.0)
	p := ggui.NewWindowProbe(func() ggui.Widget {
		return ggui.Reactive(func() ggui.Widget {
			ctrl.Node("cap").Offset(ggui.Pt(reactive.Get(look), 0))
			return Align(SVG(doc).Size(120, 120).Controller(ctrl)).At(0, 0)
		})
	}, ggui.Sz(200, 200))
	defer p.Close()
	var layers []ggui.MotionLayer
	p.SetMotionHook(func(l []ggui.MotionLayer) bool { layers = append(layers[:0], l...); return true })
	p.Step(0)
	for i := range 3 {
		reactive.Set(look, float64(i+1))
		now = now.Add(16 * time.Millisecond)
		if p.Step(16 * time.Millisecond); len(layers) != 0 {
			t.Fatalf("with the cap moving at every paint the compositor has %d layers", len(layers))
		}
	}
	for range 2 {
		now = now.Add(16 * time.Millisecond)
		p.Step(16 * time.Millisecond)
	}
	if len(layers) == 0 {
		t.Fatal("with the cap at rest the compositor has no layers")
	}
}

// flipDoc is the clock with a ribbon drawn on round the dial and swelling
// as the hand turns, by dash and r: what only frames can draw.
func flipDoc(dash, r string) string {
	return strings.Replace(svgOffloadDoc, `  <circle cx="50" cy="50" r="9"`, `  <circle cx="50" cy="50" r="20" fill="none" stroke="#fff" stroke-width="6" stroke-dasharray="220" stroke-dashoffset="220">
    <animate attributeName="stroke-dashoffset" `+dash+`/>
    <animate attributeName="r" `+r+`/>
  </circle>
  <circle cx="50" cy="50" r="9"`, 1)
}

// The compositor plays what only frames can draw as a flip book, from
// where the document is when it takes it, and holds its last frame once
// played through.
func TestWhatOnlyFramesDrawPlaysAsAFlipBook(t *testing.T) {
	for _, tc := range []struct {
		name, dash, r string
		from          time.Duration // when the compositor takes it
		frames        int
		at            []time.Duration
	}{
		// Drawn on, at rest a while, and drawn off: a book of what it
		// shows, the rest once.
		{"looping",
			`values="220;0;0;220" keyTimes="0;0.4;0.6;1" begin="0.5s" dur="2s" repeatCount="indefinite"`,
			`values="20;35;35;20" keyTimes="0;0.4;0.6;1" begin="0.5s" dur="2s" repeatCount="indefinite"`,
			500 * time.Millisecond, 2*svgFlipRate - 12 + 1,
			[]time.Duration{500 * time.Millisecond, 900 * time.Millisecond, 1350 * time.Millisecond, 1700 * time.Millisecond, 2450 * time.Millisecond, 3100 * time.Millisecond}},
		{"once", `values="220;0" dur="1s" fill="freeze"`, `values="20;35" dur="1s" fill="freeze"`, 0, svgFlipRate + 1,
			[]time.Duration{0, 300 * time.Millisecond, 950 * time.Millisecond, 1500 * time.Millisecond, 2600 * time.Millisecond}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := flipDoc(tc.dash, tc.r)
			p, layers, now := offloadProbe(t, src)
			p.Step(0)
			for *now = now.Add(16 * time.Millisecond); now.Sub(time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)) <= tc.from; *now = now.Add(16 * time.Millisecond) {
				p.Step(16 * time.Millisecond)
			}
			if fr := p.Step(16 * time.Millisecond); fr.Next {
				t.Fatalf("an SVG with a flip book asked for the next frame, with %d layers", len(*layers))
			}
			var book ggui.MotionLayer
			for _, l := range *layers {
				if l.Content.Kind == ggui.MotionFrames {
					book = l
				}
			}
			if tc.name == "looping" {
				// Canonical LoopStart sampling also deduplicates mirrored
				// frames on symmetric keyTimes, so unique frames stay well
				// below the un-deduplicated plateau bound.
				if n := len(book.Content.Frames); n == 0 || n > tc.frames {
					t.Fatalf("the ribbon's book has %d frames, want in (0, %d]", n, tc.frames)
				}
			} else if n := len(book.Content.Frames); n != tc.frames {
				t.Fatalf("the ribbon's book has %d frames, want %d", n, tc.frames)
			}
			began := book.Tracks[0].Begin.Sub(time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC))
			gridStart := began
			if tc.name == "looping" {
				gridStart = tc.from
			}
			doc, _ := ParseSVG([]byte(src))
			root := (*layers)[0]
			k := float64(root.Frame.Dx()) / 120
			for _, at := range tc.at {
				if at < began {
					continue
				}
				// Sampled and held: the book shows what was at its frame's
				// start, the last after it ends.
				held := gridStart + (at - gridStart).Truncate(time.Second/svgFlipRate)
				if held < began {
					continue
				}
				want := image.NewRGBA(image.Rect(0, 0, root.Frame.Dx(), root.Frame.Dy()))
				if err := doc.Draw(want, svgx.NewMatrix(k, 0, 0, k, 10*k, 10*k), &svgx.DrawOptions{Time: held}); err != nil {
					t.Fatal(err)
				}
				got := compose(*layers, held-began+time.Millisecond) // off the frame's edge
				if f := offPixels(got, want, 40); f > 0.005 {
					t.Errorf("at %v %.2f%% of the compositor's pixels are off from the SVG's", at, 100*f)
				}
			}
		})
	}
}

// Where the compositor shows no flip books, such an SVG plays by frames.
func TestWhereNoFlipBooksShowAnSVGThatNeedsThemPlaysByFrames(t *testing.T) {
	p, layers, _ := offloadProbe(t, flipDoc(`values="220;0" dur="2s" repeatCount="indefinite"`, `values="20;35" dur="2s" repeatCount="indefinite"`))
	p.SetMotionCaps(ggui.MotionCaps{Tracks: true})
	if fr := p.Step(0); !fr.Next && fr.Wake.IsZero() {
		t.Fatal("an SVG the compositor could not have asked for no frames")
	}
	if len(*layers) != 0 {
		t.Fatalf("the compositor was given %d layers it cannot show", len(*layers))
	}
}

// Flip books past what an SVG may keep of them play by frames instead.
func TestAnSVGWhoseFlipBooksWouldBeTooBigPlaysByFrames(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	defer ggui.SetClock(func() time.Time { return now })()
	doc, err := ParseSVG([]byte(flipDoc(`values="220;0" dur="4s" repeatCount="indefinite"`, `values="20;35" dur="4s" repeatCount="indefinite"`)))
	if err != nil {
		t.Fatal(err)
	}
	// The ribbon's 120 frames of some 330 pixels square: some 50 MB.
	p := ggui.NewWindowProbe(func() ggui.Widget { return Align(SVG(doc).Size(800, 800)).At(0, 0) }, ggui.Sz(800, 800))
	defer p.Close()
	var layers []ggui.MotionLayer
	p.SetMotionHook(func(l []ggui.MotionLayer) bool { layers = append(layers[:0], l...); return true })
	if fr := p.Step(0); !fr.Next && fr.Wake.IsZero() {
		t.Fatal("an SVG too big for the compositor asked for no frames")
	}
	if len(layers) != 0 {
		t.Fatalf("the compositor was given %d layers over budget", len(layers))
	}
}

// An SVG in a list that fades at its foot plays in the compositor while
// it is clear of the fade, scrolled half out of the top as much as not:
// what the list clips away the compositor clips too.
func TestAnSVGScrolledHalfOutOfAFadingListPlaysInTheCompositor(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	defer ggui.SetClock(func() time.Time { return now })()
	doc, err := ParseSVG([]byte(svgOffloadDoc))
	if err != nil {
		t.Fatal(err)
	}
	p := ggui.NewWindowProbe(func() ggui.Widget {
		rows := []ggui.Widget{SVG(doc).Size(40, 40)}
		for range 30 {
			rows = append(rows, EmptyBox().Height(40))
		}
		return FadeEdges(Scroll(Column(rows...)), 0, 0, 56, 0)
	}, ggui.Sz(200, 400))
	defer p.Close()
	var layers []ggui.MotionLayer
	p.SetMotionHook(func(l []ggui.MotionLayer) bool { layers = append(layers[:0], l...); return true })
	p.Step(0)
	if len(layers) == 0 {
		t.Fatal("an SVG at the top of a list fading at its foot is not in the compositor")
	}
	p.Scroll(ggui.Pt(100, 200), ggui.Pt(0, -0.25))
	for range 3 {
		now = now.Add(16 * time.Millisecond)
		p.Step(16 * time.Millisecond)
	}
	if len(layers) == 0 {
		t.Fatal("an SVG scrolled half out of the top of the list is not in the compositor")
	}
	if clip := layers[0].Clip; clip.Min.Y != 0 || layers[0].Frame.Min.Y >= 0 {
		t.Fatalf("the SVG at %v clipped to %v, want it half above the list and cut at its top", layers[0].Frame, clip)
	}
}

// Issue #52: an animated SVG inside a FadeEdges scrollable list covered by an
// overlay must not rebuild its compositor offload on every paint while covered,
// must resume seamlessly when coverage clears with a continuous playhead, and
// must still invalidate and rebuild when its geometry changes.
func TestAnSVGCoveredInAFadingListDoesNotRebuildOffloadAndResumesContinuously(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	start := now
	defer ggui.SetClock(func() time.Time { return now })()
	doc, err := ParseSVG([]byte(svgOffloadDoc))
	if err != nil {
		t.Fatal(err)
	}

	covered := ggui.State(true)
	svgSize := ggui.State(60.0)
	var svgA, svgB *SVGWidget
	p := ggui.NewWindowProbe(func() ggui.Widget {
		return ggui.Reactive(func() ggui.Widget {
			sz := reactive.Get(svgSize)
			svgA = SVG(doc).Key("avatar-a").Size(sz, sz)
			svgB = SVG(doc).Key("avatar-b").Size(sz, sz)
			rows := []ggui.Widget{svgA, svgB}
			for range 12 {
				rows = append(rows, EmptyBox().Height(40))
			}
			base := FadeEdges(Scroll(Column(rows...)), 0, 0, 56, 0)
			if reactive.Get(covered) {
				return Stack(base).Over(EmptyBox().Size(200, 400).Fill(color.NRGBA{R: 10, G: 10, B: 20, A: 120}))
			}
			return base
		})
	}, ggui.Sz(200, 400))
	defer p.Close()

	var layers []ggui.MotionLayer
	p.SetMotionHook(func(l []ggui.MotionLayer) bool { layers = append(layers[:0], l...); return true })

	p.Step(0)
	// Step 60 frames (~1s) while the covering overlay persists.
	for range 60 {
		now = now.Add(16 * time.Millisecond)
		fr := p.Step(16 * time.Millisecond)
		if !fr.Next && fr.Wake.IsZero() {
			t.Fatal("covered SVG stopped requesting fallback frames")
		}
		if len(layers) != 0 {
			t.Fatalf("covered SVGs published %d compositor layers, want 0", len(layers))
		}
	}
	if svgA.slot.offloadBuilds != 1 || svgB.slot.offloadBuilds != 1 {
		t.Fatalf("buildOffload ran %d and %d times across 60 covered frames, want 1 each", svgA.slot.offloadBuilds, svgB.slot.offloadBuilds)
	}

	// Clear coverage: frame 1 observes no cover and drops coveredLoops;
	// frame 2 resumes compositor offload without rebuilding.
	reactive.Set(covered, false)
	now = now.Add(16 * time.Millisecond)
	p.Step(16 * time.Millisecond)
	now = now.Add(16 * time.Millisecond)
	fr := p.Step(16 * time.Millisecond)
	if len(layers) == 0 {
		t.Fatal("SVGs did not resume compositor offload after coverage cleared")
	}
	if fr.Next || !fr.Wake.IsZero() {
		t.Fatalf("resumed offloaded SVGs asked Next=%v Wake=%v, want idle", fr.Next, fr.Wake)
	}
	if svgA.slot.offloadBuilds != 1 || svgB.slot.offloadBuilds != 1 {
		t.Fatalf("resuming offload rebuilt layers: builds=%d, %d; want 1 each", svgA.slot.offloadBuilds, svgB.slot.offloadBuilds)
	}

	// Verify continuous playhead: the first SVG's re-anchored layers at `now`
	// match doc.Draw at the elapsed document time.
	var firstGroup []ggui.MotionLayer
	firstGroup = append(firstGroup, layers[0])
	for _, l := range layers[1:] {
		if l.Parent == 0 {
			break
		}
		firstGroup = append(firstGroup, l)
	}
	var trackBegin time.Time
	for _, l := range firstGroup {
		for _, tr := range l.Tracks {
			if tr.Duration > 0 && !tr.Begin.IsZero() {
				trackBegin = tr.Begin
				break
			}
		}
		if !trackBegin.IsZero() {
			break
		}
	}
	if trackBegin.IsZero() {
		t.Fatal("resumed offload layers have no timed track")
	}
	elapsed := now.Sub(start)
	// Playhead advances in 16ms frame quanta; allow up to one frame step.
	wantAt := now.Sub(trackBegin)
	if d := elapsed - wantAt; d < -32*time.Millisecond || d > 64*time.Millisecond {
		t.Fatalf("re-anchored playhead at %v, want near elapsed %v", wantAt, elapsed)
	}
	root := firstGroup[0]
	wantImg := image.NewRGBA(image.Rect(0, 0, root.Frame.Dx(), root.Frame.Dy()))
	k := float64(root.Frame.Dx()) / 120
	if err := doc.Draw(wantImg, svgx.NewMatrix(k, 0, 0, k, 10*k, 10*k), &svgx.DrawOptions{Time: wantAt}); err != nil {
		t.Fatal(err)
	}
	gotImg := compose(firstGroup, wantAt)
	if f := offPixels(gotImg, wantImg, 40); f > 0.005 {
		t.Errorf("resumed compositor frame differs by %.2f%% pixels from SVG at %v", 100*f, wantAt)
	}

	// Changing geometry must invalidate the cached offload and rebuild once.
	reactive.Set(svgSize, 80.0)
	now = now.Add(16 * time.Millisecond)
	p.Step(16 * time.Millisecond)
	if svgA.slot.offloadBuilds != 2 || svgB.slot.offloadBuilds != 2 {
		t.Fatalf("after size change, buildOffload counts = %d, %d; want 2 each", svgA.slot.offloadBuilds, svgB.slot.offloadBuilds)
	}
	if got := layers[0].Frame.Size(); got != image.Pt(80, 80) {
		t.Fatalf("resized root layer frame size = %v, want 80x80", got)
	}
}

// Issue #52: when a FadeEdges layer cannot offload an SVG in its fade band
// (e.g. a 4-sided fade or a compositor without ClipFade), CanOffload refuses
// before buildOffload samples or rasterizes anything.
func TestAnSVGRefusedByFadeEligibilityDoesNotSampleBeforeRefusal(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	defer ggui.SetClock(func() time.Time { return now })()
	doc, err := ParseSVG([]byte(svgOffloadDoc))
	if err != nil {
		t.Fatal(err)
	}

	var svg *SVGWidget
	p := ggui.NewWindowProbe(func() ggui.Widget {
		svg = SVG(doc).Key("faded").Size(40, 40)
		return FadeEdges(Align(svg).At(0, 0), 24, 0, 24, 0)
	}, ggui.Sz(200, 200))
	defer p.Close()

	var layers []ggui.MotionLayer
	p.SetMotionHook(func(l []ggui.MotionLayer) bool { layers = append(layers[:0], l...); return true })
	// Without ClipFade, an SVG inside the top 24px fade band cannot offload.
	p.SetMotionCaps(ggui.MotionCaps{Tracks: true, Frames: true, ClipFade: false})

	p.Step(0)
	for range 30 {
		now = now.Add(16 * time.Millisecond)
		p.Step(16 * time.Millisecond)
	}
	if len(layers) != 0 {
		t.Fatalf("fade-refused SVG published %d layers, want 0", len(layers))
	}
	if svg.slot.offloadBuilds != 0 {
		t.Fatalf("fade-refused SVG called buildOffload %d times, want 0", svg.slot.offloadBuilds)
	}

	// Enabling ClipFade lets the same SVG offload with a single build.
	p.SetMotionCaps(ggui.MotionCaps{Tracks: true, Frames: true, ClipFade: true})
	now = now.Add(16 * time.Millisecond)
	fr := p.Step(16 * time.Millisecond)
	if len(layers) == 0 || fr.Next {
		t.Fatalf("with ClipFade enabled: layers=%d Next=%v, want offloaded idle", len(layers), fr.Next)
	}
	if svg.slot.offloadBuilds != 1 {
		t.Fatalf("after ClipFade enabled, buildOffload ran %d times, want 1", svg.slot.offloadBuilds)
	}
}

const svgFiniteOffloadDoc = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100">
  <g transform="translate(50 50)">
    <animateTransform attributeName="transform" type="rotate" additive="sum" values="0;180" dur="1s" fill="freeze"/>
    <rect x="-5" y="-30" width="10" height="30" fill="#e84"/>
  </g>
</svg>`

// BUG-54: Reverse playback must leave compositor offload and step backward.
func TestSVGOffloadRejectsReverseAndPlaysBackward(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	defer ggui.SetClock(func() time.Time { return now })()
	doc, err := ParseSVG([]byte(svgFiniteOffloadDoc))
	if err != nil {
		t.Fatal(err)
	}
	ctrl := &SVGController{}
	p := ggui.NewWindowProbe(func() ggui.Widget {
		return Align(SVG(doc).Size(100, 100).Controller(ctrl)).At(0, 0)
	}, ggui.Sz(200, 200))
	defer p.Close()
	var layers []ggui.MotionLayer
	p.SetMotionHook(func(l []ggui.MotionLayer) bool { layers = append(layers[:0], l...); return true })

	p.Step(0)
	if len(layers) == 0 {
		t.Fatal("finite forward SVG was not offloaded")
	}

	ctrl.Reverse()
	fr := p.Step(16 * time.Millisecond)
	if len(layers) != 0 {
		t.Fatalf("reversed SVG still published %d compositor layers, want 0", len(layers))
	}
	if !ctrl.Playing() || (!fr.Next && fr.Wake.IsZero()) {
		t.Fatalf("reversed SVG did not keep frame-driven playback: playing=%v Next=%v Wake=%v", ctrl.Playing(), fr.Next, fr.Wake)
	}
	before := ctrl.Time()
	p.Step(100 * time.Millisecond)
	if after := ctrl.Time(); after >= before {
		t.Fatalf("reverse playback did not move backward: before=%v after=%v", before, after)
	}
	for range 12 {
		p.Step(100 * time.Millisecond)
	}
	if ctrl.Playing() || ctrl.Time() != 0 {
		t.Fatalf("reverse playback did not finish at 0: playing=%v time=%v", ctrl.Playing(), ctrl.Time())
	}
}

// BUG-54: Seek, SeekProgress, and Stop+Play while offloaded must reanchor or
// rebuild compositor tracks instead of overwriting ph.pos or reusing stale layers.
func TestSVGOffloadSeekAndStopWhilePlaying(t *testing.T) {
	t.Run("infinite_seek_and_stop_play", func(t *testing.T) {
		now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
		defer ggui.SetClock(func() time.Time { return now })()
		doc, err := ParseSVG([]byte(svgOffloadDoc))
		if err != nil {
			t.Fatal(err)
		}
		ctrl := &SVGController{}
		p := ggui.NewWindowProbe(func() ggui.Widget {
			return Align(SVG(doc).Size(120, 120).Controller(ctrl)).At(0, 0)
		}, ggui.Sz(200, 200))
		defer p.Close()
		var layers []ggui.MotionLayer
		p.SetMotionHook(func(l []ggui.MotionLayer) bool { layers = append(layers[:0], l...); return true })

		p.Step(0)
		if len(layers) == 0 {
			t.Fatal("infinite SVG not offloaded")
		}
		trackBegin := func() time.Time {
			for _, l := range layers {
				for _, tr := range l.Tracks {
					if tr.Duration > 0 && !tr.Begin.IsZero() {
						return tr.Begin
					}
				}
			}
			return time.Time{}
		}

		// Advance 300ms, then Seek to 1200ms while playing.
		ctrl.Seek(1200 * time.Millisecond)
		fr := p.Step(300 * time.Millisecond)
		if len(layers) == 0 {
			t.Fatal("seek while playing dropped offload")
		}
		if got := fr.At.Sub(trackBegin()); got != 1200*time.Millisecond {
			t.Fatalf("after Seek(1200ms), reanchored doc time = %v, want 1200ms", got)
		}
		if got := ctrl.Time(); got != 1200*time.Millisecond {
			t.Fatalf("after Seek(1200ms), ctrl.Time() = %v, want 1200ms", got)
		}

		// Stop + Play without an intervening frame must restart at 0.
		ctrl.Stop()
		ctrl.Play()
		fr = p.Step(100 * time.Millisecond)
		if len(layers) == 0 {
			t.Fatal("Stop+Play dropped offload")
		}
		if got := fr.At.Sub(trackBegin()); got != 0 {
			t.Fatalf("after Stop+Play, reanchored doc time = %v, want 0", got)
		}
		if got := ctrl.Time(); got != 0 {
			t.Fatalf("after Stop+Play, ctrl.Time() = %v, want 0", got)
		}
	})

	t.Run("finite_seek_progress_rebuilds", func(t *testing.T) {
		now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
		defer ggui.SetClock(func() time.Time { return now })()
		doc, err := ParseSVG([]byte(svgFiniteOffloadDoc))
		if err != nil {
			t.Fatal(err)
		}
		ctrl := &SVGController{}
		done := 0
		p := ggui.NewWindowProbe(func() ggui.Widget {
			return Align(SVG(doc).Size(100, 100).Controller(ctrl).OnDone(func() { done++ })).At(0, 0)
		}, ggui.Sz(200, 200))
		defer p.Close()
		var layers []ggui.MotionLayer
		p.SetMotionHook(func(l []ggui.MotionLayer) bool { layers = append(layers[:0], l...); return true })

		p.Step(0)
		if len(layers) == 0 {
			t.Fatal("finite SVG not offloaded")
		}
		ctrl.SeekProgress(0.8) // 800ms -> 200ms remaining
		fr := p.Step(200 * time.Millisecond)
		if len(layers) == 0 {
			t.Fatal("finite SeekProgress(0.8) dropped offload prematurely")
		}
		if fr.Wake != fr.At.Add(200*time.Millisecond) {
			t.Fatalf("wake after SeekProgress(0.8) = %v, want %v", fr.Wake, fr.At.Add(200*time.Millisecond))
		}
		p.Step(200 * time.Millisecond)
		if len(layers) != 0 || ctrl.Playing() {
			t.Fatalf("completion after SeekProgress(0.8): layers=%d playing=%v, want 0/false", len(layers), ctrl.Playing())
		}
		p.Step(0) // drain posted OnDone callback
		if done != 1 {
			t.Fatalf("OnDone count after SeekProgress(0.8) completion = %d, want 1", done)
		}
	})
}

// BUG-54: Finite offloaded SVG reaching off.end must complete before dst.Offload,
// publish 0 compositor layers, mark done on that same frame, and allow Play() restart.
func TestSVGOffloadFiniteCompletionFiresOnDoneImmediately(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	defer ggui.SetClock(func() time.Time { return now })()
	doc, err := ParseSVG([]byte(svgFiniteOffloadDoc))
	if err != nil {
		t.Fatal(err)
	}
	ctrl := &SVGController{}
	done := 0
	p := ggui.NewWindowProbe(func() ggui.Widget {
		return Align(SVG(doc).Size(100, 100).Controller(ctrl).OnDone(func() { done++ })).At(0, 0)
	}, ggui.Sz(200, 200))
	defer p.Close()
	var layers []ggui.MotionLayer
	p.SetMotionHook(func(l []ggui.MotionLayer) bool { layers = append(layers[:0], l...); return true })

	fr0 := p.Step(0)
	if len(layers) == 0 {
		t.Fatal("finite SVG did not offload on frame 0")
	}
	if fr0.Wake != fr0.At.Add(time.Second) {
		t.Fatalf("frame 0 Wake = %v, want %v", fr0.Wake, fr0.At.Add(time.Second))
	}

	// Jump straight to off.end: must finish immediately without offloading, and
	// post OnDone (which sets Next=true to drain posted work on the next tick).
	fr1 := p.Step(time.Second)
	if len(layers) != 0 {
		t.Fatalf("completion frame still submitted %d layers to compositor, want 0", len(layers))
	}
	if ctrl.Playing() || ctrl.Time() != time.Second {
		t.Fatalf("after completion: playing=%v time=%v, want false/1s", ctrl.Playing(), ctrl.Time())
	}
	if !fr1.Next {
		t.Fatalf("completion frame did not post OnDone (Next=%v), want Next=true for posted callback", fr1.Next)
	}
	fr2 := p.Step(0) // drain posted OnDone
	if done != 1 {
		t.Fatalf("OnDone count after completion drain = %d, want 1", done)
	}
	if fr2.Next || !fr2.Wake.IsZero() {
		t.Fatalf("completed finite SVG requested Next=%v Wake=%v, want idle", fr2.Next, fr2.Wake)
	}

	// Play() restarts from 0 and offloads again.
	ctrl.Play()
	p.Step(0)
	if len(layers) == 0 || !ctrl.Playing() || ctrl.Time() != 0 {
		t.Fatalf("restart Play(): layers=%d playing=%v time=%v", len(layers), ctrl.Playing(), ctrl.Time())
	}
	p.Step(time.Second)
	p.Step(0)
	if done != 2 || ctrl.Playing() || len(layers) != 0 {
		t.Fatalf("second completion: done=%d playing=%v layers=%d, want 2/false/0", done, ctrl.Playing(), len(layers))
	}
}

func splitMotionGroups(layers []ggui.MotionLayer) [][]ggui.MotionLayer {
	var groups [][]ggui.MotionLayer
	for _, l := range layers {
		if l.Parent == 0 {
			groups = append(groups, []ggui.MotionLayer{l})
		} else if len(groups) > 0 {
			groups[len(groups)-1] = append(groups[len(groups)-1], l)
		}
	}
	return groups
}

// Multiple identical offloaded SVGWidgets must share rasterized flipbook frame
// buffers, static sprite buffers, and SpriteIDs while keeping unique layer IDs.
func TestSVGOffloadSharesFlipbookAndSpritesAcrossWidgets(t *testing.T) {
	svgOffloadAssets.drain()
	t.Cleanup(svgOffloadAssets.drain)

	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	t.Cleanup(ggui.SetClock(func() time.Time { return now }))

	src := flipDoc(`values="220;0" dur="2s" repeatCount="indefinite"`, `values="20;35" dur="2s" repeatCount="indefinite"`)
	doc, err := ParseSVG([]byte(src))
	if err != nil {
		t.Fatal(err)
	}

	const n = 5
	widgets := make([]*SVGWidget, n)
	var layers []ggui.MotionLayer
	p := ggui.NewWindowProbe(func() ggui.Widget {
		kids := make([]ggui.Widget, n)
		for i := range kids {
			widgets[i] = SVG(doc).Key(i).Size(120, 120)
			kids[i] = widgets[i]
		}
		return Align(Row(kids...)).At(0, 0)
	}, ggui.Sz(120*n, 140))
	t.Cleanup(func() {
		p.Close()
		for _, w := range widgets {
			if w != nil && w.slot != nil && w.slot.offload != nil {
				w.slot.offload.release()
			}
		}
	})
	p.SetMotionHook(func(l []ggui.MotionLayer) bool {
		layers = append(layers[:0], l...)
		return true
	})

	fr := p.Step(0)
	if fr.Next || !fr.Wake.IsZero() {
		t.Fatalf("offloaded flipbook widgets asked Next=%v Wake=%v, want idle", fr.Next, fr.Wake)
	}
	groups := splitMotionGroups(layers)
	if len(groups) != n {
		t.Fatalf("got %d motion layer groups, want %d", len(groups), n)
	}

	// Verify unique Layer.ID across all widgets, while SpriteID & pixel pointers
	// are shared identically across every widget.
	seenLayerIDs := make(map[uint64]struct{}, len(layers))
	for _, l := range layers {
		if l.ID == 0 {
			t.Fatal("layer has zero ID")
		}
		if _, dup := seenLayerIDs[l.ID]; dup {
			t.Fatalf("duplicate MotionLayer.ID %d across widgets", l.ID)
		}
		seenLayerIDs[l.ID] = struct{}{}
	}

	first := groups[0]
	var flipIdx int = -1
	contentCount := 0
	for i, l := range first {
		switch l.Content.Kind {
		case ggui.MotionSprite:
			contentCount++
			if l.Content.SpriteID == 0 || l.Content.SpriteVersion != 1 || l.Content.Sprite == nil {
				t.Fatalf("widget 0 layer %d invalid sprite content: %+v", i, l.Content)
			}
		case ggui.MotionFrames:
			contentCount++
			flipIdx = i
			if l.Content.SpriteID == 0 || l.Content.SpriteVersion != 1 || len(l.Content.Frames) == 0 {
				t.Fatalf("widget 0 layer %d invalid flipbook content: %+v", i, l.Content)
			}
		}
	}
	if flipIdx < 0 || contentCount < 2 {
		t.Fatalf("unexpected content layers in flipDoc: contentCount=%d flipIdx=%d", contentCount, flipIdx)
	}

	for gIdx := 1; gIdx < len(groups); gIdx++ {
		g := groups[gIdx]
		if len(g) != len(first) {
			t.Fatalf("widget %d has %d layers, want %d", gIdx, len(g), len(first))
		}
		for i := range g {
			a, b := first[i].Content, g[i].Content
			if a.Kind != b.Kind || a.SpriteID != b.SpriteID || a.SpriteVersion != b.SpriteVersion {
				t.Fatalf("widget %d layer %d content identity mismatch: got (%v, id=%d, ver=%d), want (%v, id=%d, ver=%d)",
					gIdx, i, b.Kind, b.SpriteID, b.SpriteVersion, a.Kind, a.SpriteID, a.SpriteVersion)
			}
			if a.Kind == ggui.MotionSprite && a.Sprite != b.Sprite {
				t.Fatalf("widget %d layer %d did not share *image.RGBA Sprite pointer", gIdx, i)
			}
			if a.Kind == ggui.MotionFrames {
				if len(a.Frames) != len(b.Frames) {
					t.Fatalf("widget %d layer %d frames len = %d, want %d", gIdx, i, len(b.Frames), len(a.Frames))
				}
				for j := range a.Frames {
					if a.Frames[j] != b.Frames[j] {
						t.Fatalf("widget %d layer %d frame %d did not share *image.RGBA pointer", gIdx, i, j)
					}
				}
			}
		}
	}

	st := svgOffloadAssets.stats()
	if st.rasters == 0 || st.hits < uint64((n-1)*contentCount) {
		t.Fatalf("unexpected cache stats for %d identical widgets: %+v", n, st)
	}
	if _, uniqueSprites := uniqueMotionLayerStats(layers); uniqueSprites != contentCount {
		t.Fatalf("unique SpriteIDs across %d widgets = %d, want %d", n, uniqueSprites, contentCount)
	}

	// Verify last widget renders identically to doc.Draw.
	lastGroup := groups[n-1]
	root := lastGroup[0]
	k := float64(root.Frame.Dx()) / 120
	want := image.NewRGBA(image.Rect(0, 0, root.Frame.Dx(), root.Frame.Dy()))
	if err := doc.Draw(want, svgx.NewMatrix(k, 0, 0, k, 10*k, 10*k), &svgx.DrawOptions{Time: 0}); err != nil {
		t.Fatal(err)
	}
	// Translate root back to origin for compose helper.
	shifted := slices.Clone(lastGroup)
	shifted[0].Frame = image.Rect(0, 0, root.Frame.Dx(), root.Frame.Dy())
	got := compose(shifted, time.Millisecond)
	if f := offPixels(got, want, 40); f > 0.005 {
		t.Errorf("shared widget %d differs by %.2f%% pixels from SVG", n-1, 100*f)
	}
}

// Two separate windows showing the same animated SVG share cached assets & SpriteIDs,
// and closing window 1 leaves window 2's pixel buffers intact for subsequent presentations.
func TestSVGOffloadMultiWindowSharingAndTeardown(t *testing.T) {
	svgOffloadAssets.drain()
	t.Cleanup(svgOffloadAssets.drain)

	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	t.Cleanup(ggui.SetClock(func() time.Time { return now }))

	src := flipDoc(`values="220;0" dur="2s" repeatCount="indefinite"`, `values="20;35" dur="2s" repeatCount="indefinite"`)
	doc, err := ParseSVG([]byte(src))
	if err != nil {
		t.Fatal(err)
	}

	var w1, w2 *SVGWidget
	var layers1, layers2 []ggui.MotionLayer

	p1 := ggui.NewWindowProbe(func() ggui.Widget {
		w1 = SVG(doc).Key("win1").Size(120, 120)
		return Align(w1).At(0, 0)
	}, ggui.Sz(200, 200))
	p1.SetMotionHook(func(l []ggui.MotionLayer) bool {
		layers1 = append(layers1[:0], l...)
		return true
	})

	shift2 := ggui.State(0.0)
	p2 := ggui.NewWindowProbe(func() ggui.Widget {
		return ggui.Reactive(func() ggui.Widget {
			w2 = SVG(doc).Key("win2").Size(120, 120)
			return Align(w2).At(reactive.Get(shift2), 0)
		})
	}, ggui.Sz(240, 200))
	t.Cleanup(func() {
		p2.Close()
		if w2 != nil && w2.slot != nil && w2.slot.offload != nil {
			w2.slot.offload.release()
		}
	})
	p2.SetMotionHook(func(l []ggui.MotionLayer) bool {
		layers2 = append(layers2[:0], l...)
		return true
	})

	p1.Step(0)
	rastersAfterW1 := svgOffloadAssets.stats().rasters
	p2.Step(0)
	rastersAfterW2 := svgOffloadAssets.stats().rasters
	if rastersAfterW2 != rastersAfterW1 {
		t.Fatalf("window 2 re-rasterized shared SVG: before=%d after=%d", rastersAfterW1, rastersAfterW2)
	}
	if len(layers1) == 0 || len(layers1) != len(layers2) {
		t.Fatalf("layer count mismatch across windows: win1=%d win2=%d", len(layers1), len(layers2))
	}
	for i := range layers1 {
		if layers1[i].Content.Kind != layers2[i].Content.Kind ||
			layers1[i].Content.SpriteID != layers2[i].Content.SpriteID {
			t.Fatalf("layer %d SpriteID mismatch across windows: win1=%d win2=%d",
				i, layers1[i].Content.SpriteID, layers2[i].Content.SpriteID)
		}
	}

	// Close window 1 and release its offload: window 2 must still have valid non-nil pixels.
	if w1.slot != nil && w1.slot.offload != nil {
		w1.slot.offload.release()
	}
	p1.Close()
	runtime.GC()

	// Force a repaint and re-submission on window 2 (simulating layout move / surface re-send).
	reactive.Set(shift2, 0.5)
	p2.Step(16 * time.Millisecond)
	if len(layers2) == 0 {
		t.Fatal("window 2 lost motion layers after window 1 closed")
	}
	for i, l := range layers2 {
		switch l.Content.Kind {
		case ggui.MotionSprite:
			if l.Content.Sprite == nil || len(l.Content.Sprite.Pix) == 0 {
				t.Fatalf("window 2 layer %d Sprite pixels missing after window 1 closed", i)
			}
		case ggui.MotionFrames:
			if len(l.Content.Frames) == 0 {
				t.Fatalf("window 2 layer %d Frames empty after window 1 closed", i)
			}
			for j, f := range l.Content.Frames {
				if f == nil || len(f.Pix) == 0 {
					t.Fatalf("window 2 layer %d frame %d pixels missing after window 1 closed", i, j)
				}
			}
		}
	}
}

// Overrides fingerprinting must hash actual override contents (not per-widget
// nodesRev): separate widgets with identical overrides share assets & SpriteIDs,
// while differing overrides (color, transform, pivot) stay isolated.
func TestSVGOffloadOverridesContentFingerprinting(t *testing.T) {
	svgOffloadAssets.drain()
	t.Cleanup(svgOffloadAssets.drain)

	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	t.Cleanup(ggui.SetClock(func() time.Time { return now }))

	src := strings.Replace(svgOffloadDoc, `<circle cx="50" cy="50" r="9"`, `<circle id="cap" cx="50" cy="50" r="9"`, 1)
	doc, err := ParseSVG([]byte(src))
	if err != nil {
		t.Fatal(err)
	}

	// 1. Two widgets with no active overrides share even when one bumped nodesRev via ResetNodes.
	var ctrlReset SVGController
	ctrlReset.Node("cap").Fill(color.RGBA{R: 255, G: 0, B: 0, A: 255})
	var wPlain, wReset *SVGWidget
	var layers []ggui.MotionLayer
	p := ggui.NewWindowProbe(func() ggui.Widget {
		wPlain = SVG(doc).Key("plain").Size(120, 120)
		wReset = SVG(doc).Key("reset").Size(120, 120).Controller(&ctrlReset)
		return Align(Row(wPlain, wReset)).At(0, 0)
	}, ggui.Sz(300, 140))
	t.Cleanup(func() {
		p.Close()
		for _, w := range []*SVGWidget{wPlain, wReset} {
			if w != nil && w.slot != nil && w.slot.offload != nil {
				w.slot.offload.release()
			}
		}
	})
	p.SetMotionHook(func(l []ggui.MotionLayer) bool { layers = append(layers[:0], l...); return true })
	p.Step(0) // wReset has nodesRev=1 (red cap)
	ctrlReset.ResetNodes()
	p.Step(16 * time.Millisecond) // nodesRev=2 (unsettled)
	p.Step(16 * time.Millisecond) // settled with len(overrides)==0, nodesRev=2 vs wPlain nodesRev=0

	if wPlain.slot.nodesRev == wReset.slot.nodesRev {
		t.Fatalf("expected distinct nodesRev: plain=%d reset=%d", wPlain.slot.nodesRev, wReset.slot.nodesRev)
	}
	groups := splitMotionGroups(layers)
	if len(groups) != 2 {
		t.Fatalf("got %d groups, want 2", len(groups))
	}
	for i := range groups[0] {
		if groups[0][i].Content.SpriteID != groups[1][i].Content.SpriteID ||
			groups[0][i].Content.Sprite != groups[1][i].Content.Sprite {
			t.Fatalf("layer %d not shared between plain (rev=%d) and reset (rev=%d)",
				i, wPlain.slot.nodesRev, wReset.slot.nodesRev)
		}
	}

	// 2. Two separate SVGControllers with identical resolved overrides (despite
	// different nodesRev, RGBA vs NRGBA, Scale vs ScaleXY) share assets; a third
	// with a different fill color gets distinct assets.
	var ctrlA, ctrlB, ctrlC SVGController
	ctrlA.Node("cap").Fill(color.RGBA{R: 10, G: 20, B: 30, A: 255}) // bump rev
	ctrlB.Node("cap").Fill(color.NRGBA{R: 255, G: 0, B: 0, A: 255}).ScaleXY(1.5, 1.5)
	ctrlC.Node("cap").Fill(color.RGBA{R: 0, G: 255, B: 0, A: 255}).Scale(1.5)

	var wA, wB, wC *SVGWidget
	var layers2 []ggui.MotionLayer
	p2 := ggui.NewWindowProbe(func() ggui.Widget {
		wA = SVG(doc).Key("a").Size(120, 120).Controller(&ctrlA)
		wB = SVG(doc).Key("b").Size(120, 120).Controller(&ctrlB)
		wC = SVG(doc).Key("c").Size(120, 120).Controller(&ctrlC)
		return Align(Row(wA, wB, wC)).At(0, 0)
	}, ggui.Sz(400, 140))
	t.Cleanup(func() {
		p2.Close()
		for _, w := range []*SVGWidget{wA, wB, wC} {
			if w != nil && w.slot != nil && w.slot.offload != nil {
				w.slot.offload.release()
			}
		}
	})
	p2.SetMotionHook(func(l []ggui.MotionLayer) bool { layers2 = append(layers2[:0], l...); return true })
	p2.Step(0) // ctrlA rev=1
	// Now change ctrlA to match ctrlB semantically, giving ctrlA rev=2 != ctrlB rev=1.
	ctrlA.Node("cap").Fill(color.RGBA{R: 255, G: 0, B: 0, A: 255}).Scale(1.5)
	p2.Step(16 * time.Millisecond) // ctrlA unsettled
	p2.Step(16 * time.Millisecond) // all three settled

	if wA.slot.nodesRev == wB.slot.nodesRev {
		t.Fatalf("expected distinct nodesRev: A=%d B=%d", wA.slot.nodesRev, wB.slot.nodesRev)
	}
	g2 := splitMotionGroups(layers2)
	if len(g2) != 3 {
		t.Fatalf("got %d groups, want 3", len(g2))
	}
	groupFor := func(w *SVGWidget) []ggui.MotionLayer {
		rootID := w.slot.offload.spec.Layers[0].ID
		for _, g := range g2 {
			if g[0].ID == rootID {
				return g
			}
		}
		t.Fatalf("missing motion group for widget root ID %d", rootID)
		return nil
	}
	gA, gB, gC := groupFor(wA), groupFor(wB), groupFor(wC)
	sameCount, diffFromC := 0, 0
	for i := range gA {
		a, b, c := gA[i].Content, gB[i].Content, gC[i].Content
		if a.Kind != ggui.MotionSprite && a.Kind != ggui.MotionFrames {
			continue
		}
		sameCount++
		if a.SpriteID != b.SpriteID || a.Sprite != b.Sprite {
			t.Fatalf("layer %d not shared between identical overrides A (rev=%d) and B (rev=%d)",
				i, wA.slot.nodesRev, wB.slot.nodesRev)
		}
		if a.SpriteID != c.SpriteID {
			diffFromC++
		}
	}
	if sameCount == 0 || diffFromC == 0 {
		t.Fatalf("expected shared sprites between A/B and distinct sprites for C: same=%d diff=%d", sameCount, diffFromC)
	}

	// 3. Distinct pivots hash distinctly and do not share.
	var ctrlP1, ctrlP2 SVGController
	ctrlP1.Node("cap").Rotate(0.5).Origin(0.2, 0.3)
	ctrlP2.Node("cap").Rotate(0.5).OriginAt(10, 20)
	var ov1, ov2 svgx.Overrides
	var rev1, rev2 uint64
	ctrlP1.resolveInto(&ov1, &rev1, ggui.Env{})
	ctrlP2.resolveInto(&ov2, &rev2, ggui.Env{})
	h1, ok1 := hashOverrides(ov1, &ctrlP1, ggui.Env{})
	h2, ok2 := hashOverrides(ov2, &ctrlP2, ggui.Env{})
	if !ok1 || !ok2 || h1 == h2 {
		t.Fatalf("distinct pivots produced identical hash: ok=(%v,%v) h=(%#x,%#x)", ok1, ok2, h1, h2)
	}

	// 4. Forced hash-bucket collision is still distinguished by overrides.Equal.
	var c svgOffloadCache
	key := svgOffloadAssetKey{
		doc:           weak.Make(doc),
		w:             120,
		h:             120,
		overridesHash: 0xdeadbeef,
		hasOverrides:  true,
		layer:         0,
	}
	b1 := svgMaxBookBytes
	a1, _, _, _, ok := c.getOrBuild(doc, key, ov1, &b1, nil, func(rem *int) (svgOffloadBuilt, bool) {
		img := image.NewRGBA(image.Rect(0, 0, 4, 4))
		*rem -= len(img.Pix)
		return svgOffloadBuilt{kind: ggui.MotionSprite, frame: img.Rect, sprite: img, bytes: int64(len(img.Pix))}, true
	})
	if !ok {
		t.Fatal("getOrBuild ov1 failed")
	}
	b2 := svgMaxBookBytes
	a2, _, _, _, ok := c.getOrBuild(doc, key, ov2, &b2, nil, func(rem *int) (svgOffloadBuilt, bool) {
		img := image.NewRGBA(image.Rect(0, 0, 4, 4))
		*rem -= len(img.Pix)
		return svgOffloadBuilt{kind: ggui.MotionSprite, frame: img.Rect, sprite: img, bytes: int64(len(img.Pix))}, true
	})
	if !ok {
		t.Fatal("getOrBuild ov2 failed")
	}
	if a1 == a2 || a1.spriteID == a2.spriteID {
		t.Fatal("hash collision returned wrong cached asset instead of distinguishing via overrides.Equal")
	}
	c.releaseAssets([]*svgOffloadAsset{a1, a2}, []*svgOffloadAsset{a1, a2}, false)
	runtime.KeepAlive(doc)
}

// Distinct cache key dimensions (MaxFPS/flipRate, currentColor, size) stay properly
// isolated while unaffected static layers still share.
func TestSVGOffloadCacheKeyDimensions(t *testing.T) {
	svgOffloadAssets.drain()
	t.Cleanup(svgOffloadAssets.drain)

	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	t.Cleanup(ggui.SetClock(func() time.Time { return now }))

	// 1. Different MaxFPS -> different flipbook SpriteIDs and frame counts,
	//    while static sprite layers (window == 0) still share.
	src := flipDoc(`values="220;0" dur="1s" repeatCount="indefinite"`, `values="20;35" dur="1s" repeatCount="indefinite"`)
	doc, err := ParseSVG([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	var w10, w30 *SVGWidget
	var layers []ggui.MotionLayer
	p := ggui.NewWindowProbe(func() ggui.Widget {
		w10 = SVG(doc).Key("fps10").Size(120, 120).MaxFPS(10)
		w30 = SVG(doc).Key("fps30").Size(120, 120).MaxFPS(30)
		return Align(Row(w10, w30)).At(0, 0)
	}, ggui.Sz(260, 140))
	t.Cleanup(func() {
		p.Close()
		for _, w := range []*SVGWidget{w10, w30} {
			if w != nil && w.slot != nil && w.slot.offload != nil {
				w.slot.offload.release()
			}
		}
	})
	p.SetMotionHook(func(l []ggui.MotionLayer) bool { layers = append(layers[:0], l...); return true })
	p.Step(0)

	groups := splitMotionGroups(layers)
	if len(groups) != 2 {
		t.Fatalf("got %d groups, want 2", len(groups))
	}
	var sharedSprites, diffFlipbooks int
	for i := range groups[0] {
		a, b := groups[0][i].Content, groups[1][i].Content
		switch a.Kind {
		case ggui.MotionSprite:
			if a.SpriteID == b.SpriteID && a.Sprite == b.Sprite {
				sharedSprites++
			}
		case ggui.MotionFrames:
			if a.SpriteID != b.SpriteID && len(a.Frames) != len(b.Frames) {
				diffFlipbooks++
			}
		}
	}
	if sharedSprites == 0 || diffFlipbooks != 1 {
		t.Fatalf("MaxFPS isolation: sharedSprites=%d diffFlipbooks=%d, want >0 and 1", sharedSprites, diffFlipbooks)
	}

	// 2. currentColor SVG isolates different Colors; non-currentColor SVG shares across Colors.
	ccSrc := strings.Replace(svgOffloadDoc, `fill="#246"`, `fill="currentColor"`, 1)
	ccDoc, err := ParseSVG([]byte(ccSrc))
	if err != nil {
		t.Fatal(err)
	}
	nonCCDoc, err := ParseSVG([]byte(svgOffloadDoc))
	if err != nil {
		t.Fatal(err)
	}
	red := color.RGBA{R: 255, G: 0, B: 0, A: 255}
	blue := color.RGBA{R: 0, G: 0, B: 255, A: 255}
	var wCC1, wCC2, wNoCC1, wNoCC2 *SVGWidget
	var layers2 []ggui.MotionLayer
	p2 := ggui.NewWindowProbe(func() ggui.Widget {
		wCC1 = SVG(ccDoc).Key("cc1").Size(100, 100).Color(red)
		wCC2 = SVG(ccDoc).Key("cc2").Size(100, 100).Color(blue)
		wNoCC1 = SVG(nonCCDoc).Key("ncc1").Size(100, 100).Color(red)
		wNoCC2 = SVG(nonCCDoc).Key("ncc2").Size(100, 100).Color(blue)
		return Align(Row(wCC1, wCC2, wNoCC1, wNoCC2)).At(0, 0)
	}, ggui.Sz(440, 120))
	t.Cleanup(func() {
		p2.Close()
		for _, w := range []*SVGWidget{wCC1, wCC2, wNoCC1, wNoCC2} {
			if w != nil && w.slot != nil && w.slot.offload != nil {
				w.slot.offload.release()
			}
		}
	})
	p2.SetMotionHook(func(l []ggui.MotionLayer) bool { layers2 = append(layers2[:0], l...); return true })
	p2.Step(0)

	g2 := splitMotionGroups(layers2)
	if len(g2) != 4 {
		t.Fatalf("got %d groups, want 4", len(g2))
	}
	ccDiff := 0
	for i := range g2[0] {
		if g2[0][i].Content.Kind == ggui.MotionSprite && g2[0][i].Content.SpriteID != g2[1][i].Content.SpriteID {
			ccDiff++
		}
	}
	if ccDiff == 0 {
		t.Fatal("currentColor animated SVG erroneously shared SpriteID across red and blue")
	}
	for i := range g2[2] {
		if g2[2][i].Content.Kind == ggui.MotionSprite &&
			(g2[2][i].Content.SpriteID != g2[3][i].Content.SpriteID || g2[2][i].Content.Sprite != g2[3][i].Content.Sprite) {
			t.Fatalf("non-currentColor animated SVG layer %d failed to share across ambient colors", i)
		}
	}
}

// Leaving offload (e.g. covered or offscreen) detaches strong pixel references
// and unpins cache entries so LRU eviction reclaims CPU heap under budget;
// returning to offload seamlessly reattaches if still cached or rebuilds if evicted.
func TestSVGOffloadDetachLRUEvictionAndRebuild(t *testing.T) {
	svgOffloadAssets.drain()
	svgOffloadAssets.mu.Lock()
	prevBudget := svgOffloadAssets.budget
	svgOffloadAssets.mu.Unlock()
	t.Cleanup(func() {
		svgOffloadAssets.mu.Lock()
		svgOffloadAssets.budget = prevBudget
		svgOffloadAssets.mu.Unlock()
		svgOffloadAssets.drain()
	})

	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	t.Cleanup(ggui.SetClock(func() time.Time { return now }))

	src := flipDoc(`values="220;0" dur="1s" repeatCount="indefinite"`, `values="20;35" dur="1s" repeatCount="indefinite"`)
	docA, err := ParseSVG([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	docB, err := ParseSVG([]byte(src))
	if err != nil {
		t.Fatal(err)
	}

	covered := ggui.State(false)
	showB := ggui.State(false)
	var svgA, svgB *SVGWidget
	var layers []ggui.MotionLayer
	p := ggui.NewWindowProbe(func() ggui.Widget {
		return ggui.Reactive(func() ggui.Widget {
			svgA = SVG(docA).Key("a").Size(120, 120)
			var base ggui.Widget = Align(svgA).At(0, 0)
			if reactive.Get(showB) {
				svgB = SVG(docB).Key("b").Size(120, 120)
				base = Align(Row(svgA, svgB)).At(0, 0)
			}
			if reactive.Get(covered) {
				return Stack(base).Over(EmptyBox().Size(120, 120).Fill(color.NRGBA{R: 10, G: 10, B: 20, A: 120}))
			}
			return base
		})
	}, ggui.Sz(280, 160))
	t.Cleanup(func() {
		p.Close()
		for _, w := range []*SVGWidget{svgA, svgB} {
			if w != nil && w.slot != nil && w.slot.offload != nil {
				w.slot.offload.release()
			}
		}
	})
	p.SetMotionHook(func(l []ggui.MotionLayer) bool { layers = append(layers[:0], l...); return true })

	// Flush any pending cleanups from earlier tests before capturing baseline.
	for range 4 {
		runtime.GC()
		runtime.Gosched()
	}
	svgOffloadAssets.drain()
	// 1. Offload docA and inspect bytes relative to baseline.
	base := svgOffloadAssets.stats()
	p.Step(0)
	if len(layers) == 0 {
		t.Fatal("docA did not offload")
	}
	stA := svgOffloadAssets.stats()
	docABytes := stA.bytes - base.bytes
	if docABytes <= 0 || stA.pinned <= base.pinned {
		t.Fatalf("after docA offload: base=%+v stats=%+v, want bytes/pinned growth", base, stA)
	}

	// Set budget tight enough to hold baseline + ONE doc's flipbook, not two.
	tightBudget := base.bytes + docABytes + docABytes/4
	svgOffloadAssets.mu.Lock()
	svgOffloadAssets.budget = tightBudget
	svgOffloadAssets.mu.Unlock()

	// 2. Cover docA: leaveOffload must detach strong pixel refs & unpin docA.
	reactive.Set(covered, true)
	now = now.Add(16 * time.Millisecond)
	p.Step(16 * time.Millisecond)
	if svgA.slot.offload.hold != nil {
		t.Fatal("covered svgA still holds pinned offload assets")
	}
	for _, b := range svgA.slot.offload.bindings {
		l := svgA.slot.offload.spec.Layers[b.layerIdx]
		if l.Content.Sprite != nil || l.Content.Frames != nil {
			t.Fatal("covered svgA did not detach strong pixel references")
		}
	}
	docAPinned := func() int {
		svgOffloadAssets.mu.Lock()
		defer svgOffloadAssets.mu.Unlock()
		n := 0
		svgOffloadAssets.forEachDocAssetLocked(weak.Make(docA), func(e *svgOffloadAsset) {
			if e.refs > 0 {
				n++
			}
		})
		return n
	}
	if n := docAPinned(); n != 0 {
		t.Fatalf("after covering docA: docA pinned=%d, want 0", n)
	}

	// 3. Uncover docA while still cached: must reattach without rebuilding (offloadBuilds stays 1).
	reactive.Set(covered, false)
	now = now.Add(16 * time.Millisecond)
	p.Step(16 * time.Millisecond)
	now = now.Add(16 * time.Millisecond)
	p.Step(16 * time.Millisecond)
	if svgA.slot.offloadBuilds != 1 {
		t.Fatalf("reattaching still-cached docA rebuilt offload: builds=%d, want 1", svgA.slot.offloadBuilds)
	}
	if len(layers) == 0 {
		t.Fatal("docA did not resume offload")
	}

	// 4. Cover docA again and show docB (outside the 120x120 cover box): docB exceeds
	//    tight budget and evicts unpinned docA from svgOffloadAssets.
	reactive.Set(covered, true)
	reactive.Set(showB, true)
	now = now.Add(16 * time.Millisecond)
	p.Step(16 * time.Millisecond)
	stEvict := svgOffloadAssets.stats()
	if stEvict.evicts == 0 {
		t.Fatalf("expected LRU eviction of unpinned docA when docB exceeded budget: stats=%+v", stEvict)
	}
	if stEvict.bytes > tightBudget {
		t.Fatalf("cache bytes %d exceeded budget %d after evicting unpinned docA", stEvict.bytes, tightBudget)
	}

	// 5. Uncover docA (and hide docB): docA detects eviction in ensureAssets and rebuilds cleanly!
	reactive.Set(covered, false)
	reactive.Set(showB, false)
	now = now.Add(16 * time.Millisecond)
	p.Step(16 * time.Millisecond)
	now = now.Add(16 * time.Millisecond)
	p.Step(16 * time.Millisecond)
	if svgA.slot.offloadBuilds != 2 {
		t.Fatalf("evicted docA did not rebuild cleanly on resume: builds=%d, want 2", svgA.slot.offloadBuilds)
	}
	if len(layers) == 0 {
		t.Fatal("rebuilt docA published 0 layers")
	}
	for i, l := range layers {
		if l.Content.Kind == ggui.MotionFrames && (len(l.Content.Frames) == 0 || l.Content.Frames[0] == nil) {
			t.Fatalf("rebuilt docA layer %d missing flipbook pixels", i)
		}
	}
}

//go:noinline
func runEphemeralSVGOffload(t *testing.T, src string, base svgOffloadCacheStats) (weak.Pointer[svgx.Document], weak.Pointer[svgOffload]) {
	t.Helper()
	doc, err := ParseSVG([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	docWP := weak.Make(doc)
	w := SVG(doc).Size(100, 100)
	w.slot = &svgSlotState{doc: doc}
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	key := svgOffloadKey{
		doc: doc, w: 100, h: 100, scale: 1,
		color: packRGBA8(color.Black), flip: true,
	}
	off := w.buildOffload(ggui.NextNativeLoopID(), key, 0, svgFrame{color: color.Black}, now, true)
	if off.failed {
		t.Fatal("ephemeral buildOffload failed")
	}
	offWP := weak.Make(off)
	if st := svgOffloadAssets.stats(); st.bytes <= base.bytes || st.pinned <= base.pinned {
		t.Fatalf("ephemeral doc did not populate cache: base=%+v stats=%+v", base, st)
	}
	return docWP, offWP
}

// Dead documents and unmounted widgets must not leak cached flipbooks or pins.
func TestSVGOffloadNoLeakOnUnmountAndDocGC(t *testing.T) {
	svgOffloadAssets.drain()
	t.Cleanup(svgOffloadAssets.drain)

	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	t.Cleanup(ggui.SetClock(func() time.Time { return now }))

	// Flush any pending cleanups from earlier tests before capturing baseline.
	for range 4 {
		runtime.GC()
		runtime.Gosched()
	}
	svgOffloadAssets.drain()
	base := svgOffloadAssets.stats()
	src := flipDoc(`values="220;0" dur="1s" repeatCount="indefinite"`, `values="20;35" dur="1s" repeatCount="indefinite"`)

	// Part 1: Ephemeral doc + svgOffload collected by GC must run both svgOffload's
	// hold cleanup and doc's sweepDoc cleanup regardless of cleanup execution order,
	// sweeping every entry for docWP back to baseline.
	docWP, offWP := runEphemeralSVGOffload(t, src, base)

	var st svgOffloadCacheStats
	docEntries := -1
	for range 60 {
		runtime.GC()
		runtime.Gosched()
		st = svgOffloadAssets.stats()
		svgOffloadAssets.mu.Lock()
		docEntries = 0
		svgOffloadAssets.forEachDocAssetLocked(docWP, func(*svgOffloadAsset) { docEntries++ })
		svgOffloadAssets.mu.Unlock()
		if docWP.Value() == nil && offWP.Value() == nil && docEntries == 0 &&
			st.bytes == base.bytes && st.count == base.count && st.pinned == base.pinned {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if docWP.Value() != nil || offWP.Value() != nil || docEntries != 0 ||
		st.bytes != base.bytes || st.count != base.count || st.pinned != base.pinned {
		t.Fatalf("leaked offload cache entries after doc/offload GC: docLive=%v offLive=%v docEntries=%d base=%+v stats=%+v",
			docWP.Value() != nil, offWP.Value() != nil, docEntries, base, st)
	}

	// Unmounting a widget whose doc remains alive must still release its pins via
	// GC cleanup so tight LRU budgets evict the old flipbook when new docs arrive.
	svgOffloadAssets.mu.Lock()
	prevBudget := svgOffloadAssets.budget
	svgOffloadAssets.mu.Unlock()
	t.Cleanup(func() {
		svgOffloadAssets.mu.Lock()
		svgOffloadAssets.budget = prevBudget
		svgOffloadAssets.mu.Unlock()
		svgOffloadAssets.drain()
	})

	doc1, err := ParseSVG([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	doc2, err := ParseSVG([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	mode := ggui.State(1)
	var svgDoc1, svgDoc2 *SVGWidget
	p := ggui.NewWindowProbe(func() ggui.Widget {
		return ggui.Reactive(func() ggui.Widget {
			switch reactive.Get(mode) {
			case 1:
				svgDoc1 = SVG(doc1).Key("u1").Size(100, 100)
				return Align(svgDoc1).At(0, 0)
			case 2:
				svgDoc2 = SVG(doc2).Key("u2").Size(100, 100)
				return Align(svgDoc2).At(0, 0)
			case 3:
				return Column(EmptyBox().Size(10, 10), EmptyBox().Size(10, 10), EmptyBox().Size(10, 10))
			default:
				return Column(EmptyBox().Size(20, 20), EmptyBox().Size(20, 20), EmptyBox().Size(20, 20))
			}
		})
	}, ggui.Sz(140, 140))
	t.Cleanup(func() {
		p.Close()
		if svgDoc2 != nil && svgDoc2.slot != nil && svgDoc2.slot.offload != nil {
			svgDoc2.slot.offload.release()
		}
	})
	p.SetMotionHook(func(l []ggui.MotionLayer) bool { return true })

	p.Step(0)
	off1WP := weak.Make(svgDoc1.slot.offload)
	svgDoc1 = nil
	st1 := svgOffloadAssets.stats()
	doc1Bytes := st1.bytes - base.bytes
	if doc1Bytes <= 0 || st1.pinned <= base.pinned {
		t.Fatalf("doc1 mount stats=%+v base=%+v", st1, base)
	}

	// Unmount doc1 across two non-skipped whole frames so both keeps and
	// prevKeeps drop doc1's retained slot while p remains open.
	reactive.Set(mode, 0)
	fr1 := p.Step(16 * time.Millisecond)
	reactive.Set(mode, 3)
	fr2 := p.Step(16 * time.Millisecond)
	doc1Pinned := func() int {
		svgOffloadAssets.mu.Lock()
		defer svgOffloadAssets.mu.Unlock()
		n := 0
		svgOffloadAssets.forEachDocAssetLocked(weak.Make(doc1), func(e *svgOffloadAsset) {
			if e.refs > 0 {
				n++
			}
		})
		return n
	}
	for range 60 {
		runtime.GC()
		runtime.Gosched()
		if doc1Pinned() == 0 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if n := doc1Pinned(); n != 0 {
		t.Fatalf("unmounted doc1 kept pins: doc1Pinned=%d off1Live=%v fr1=%+v fr2=%+v",
			n, off1WP.Value() != nil, fr1, fr2)
	}

	// Enforce a tight budget and mount doc2: unpinned doc1 must be evicted.
	tightBudget := base.bytes + doc1Bytes + doc1Bytes/4
	svgOffloadAssets.mu.Lock()
	svgOffloadAssets.budget = tightBudget
	svgOffloadAssets.mu.Unlock()
	reactive.Set(mode, 2)
	p.Step(16 * time.Millisecond)
	if st2 := svgOffloadAssets.stats(); st2.bytes > tightBudget {
		t.Fatalf("after mounting doc2, cache bytes %d exceeded tight budget %d", st2.bytes, tightBudget)
	}
	runtime.KeepAlive(doc1)
	runtime.KeepAlive(doc2)
}

// Concurrent build/detach/reattach/eviction across multiple goroutines must be race-free.
func TestSVGOffloadCacheConcurrentRace(t *testing.T) {
	svgOffloadAssets.drain()
	svgOffloadAssets.mu.Lock()
	prevBudget := svgOffloadAssets.budget
	svgOffloadAssets.budget = 256 << 10 // force frequent concurrent LRU evictions
	svgOffloadAssets.mu.Unlock()
	t.Cleanup(func() {
		svgOffloadAssets.mu.Lock()
		svgOffloadAssets.budget = prevBudget
		svgOffloadAssets.mu.Unlock()
		svgOffloadAssets.drain()
	})

	src := flipDoc(`values="220;0" dur="1s" repeatCount="indefinite"`, `values="20;35" dur="1s" repeatCount="indefinite"`)
	docs := make([]*svgx.Document, 3)
	for i := range docs {
		d, err := ParseSVG([]byte(src))
		if err != nil {
			t.Fatal(err)
		}
		docs[i] = d
	}

	var wg sync.WaitGroup
	const workers = 6
	for g := range workers {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
			doc := docs[worker%len(docs)]
			for iter := range 12 {
				sz := 60 + (iter%3)*20
				w := SVG(doc).Size(float64(sz), float64(sz))
				w.slot = &svgSlotState{doc: doc}
				key := svgOffloadKey{
					doc: doc, w: sz, h: sz, scale: 1,
					color: packRGBA8(color.Black), flip: true,
				}
				off := w.buildOffload(ggui.NextNativeLoopID(), key, 0, svgFrame{color: color.Black}, now, true)
				if off.failed {
					t.Errorf("worker %d iter %d: buildOffload failed", worker, iter)
					return
				}
				// Verify every content layer has valid non-nil pixels while pinned.
				for _, l := range off.spec.Layers {
					if l.Content.Kind == ggui.MotionSprite && (l.Content.Sprite == nil || len(l.Content.Sprite.Pix) == 0) {
						t.Errorf("worker %d: nil Sprite while pinned", worker)
						return
					}
					if l.Content.Kind == ggui.MotionFrames {
						if len(l.Content.Frames) == 0 || l.Content.Frames[0] == nil {
							t.Errorf("worker %d: nil Frames while pinned", worker)
							return
						}
					}
				}
				// Simulate resident upload release on alternating iterations to stress
				// concurrent pixel drop and on-demand re-rasterization under -race.
				if iter%2 == 0 {
					off.onUploaded()
				}
				off.detachPixels()
				if off.ensureAssets(nil, nil) {
					for _, l := range off.spec.Layers {
						if l.Content.Kind == ggui.MotionFrames && len(l.Content.Frames) == 0 {
							t.Errorf("worker %d: reattached layer has empty Frames", worker)
							return
						}
					}
				}
				off.release()
			}
		}(g)
	}
	wg.Wait()

	for _, d := range docs {
		wp := weak.Make(d)
		svgOffloadAssets.mu.Lock()
		var badRefs, badPix int
		svgOffloadAssets.forEachDocAssetLocked(wp, func(e *svgOffloadAsset) {
			if e.refs != 0 || e.pixelRefs != 0 {
				badRefs, badPix = e.refs, e.pixelRefs
			}
		})
		svgOffloadAssets.mu.Unlock()
		if badRefs != 0 || badPix != 0 {
			t.Fatalf("after concurrent stress test: entry still pinned (refs=%d pixelRefs=%d)", badRefs, badPix)
		}
	}
	runtime.KeepAlive(docs)
}

func uniqueMotionLayerStats(layers []ggui.MotionLayer) (uniquePixBytes int64, uniqueSpriteIDs int) {
	seenImg := make(map[*image.RGBA]struct{})
	seenID := make(map[uint64]struct{})
	for _, l := range layers {
		switch l.Content.Kind {
		case ggui.MotionSprite:
			if l.Content.SpriteID != 0 {
				seenID[l.Content.SpriteID] = struct{}{}
			}
			if sp := l.Content.Sprite; sp != nil {
				if _, ok := seenImg[sp]; !ok {
					seenImg[sp] = struct{}{}
					uniquePixBytes += int64(len(sp.Pix))
				}
			}
		case ggui.MotionFrames:
			if l.Content.SpriteID != 0 {
				seenID[l.Content.SpriteID] = struct{}{}
			}
			for _, f := range l.Content.Frames {
				if f == nil {
					continue
				}
				if _, ok := seenImg[f]; !ok {
					seenImg[f] = struct{}{}
					uniquePixBytes += int64(len(f.Pix))
				}
			}
		}
	}
	return uniquePixBytes, len(seenID)
}

func BenchmarkSVGOffloadMultiFlipbook(b *testing.B) {
	src := flipDoc(`values="220;0" dur="2s" repeatCount="indefinite"`, `values="20;35" dur="2s" repeatCount="indefinite"`)
	doc, err := ParseSVG([]byte(src))
	if err != nil {
		b.Fatal(err)
	}
	const n = 10
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	b.Cleanup(ggui.SetClock(func() time.Time { return now }))
	b.Cleanup(svgOffloadAssets.drain)

	var lastPixBytes int64
	var lastSpriteIDs int
	svgOffloadAssets.drain()
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		var layers []ggui.MotionLayer
		widgets := make([]*SVGWidget, n)
		p := ggui.NewWindowProbe(func() ggui.Widget {
			kids := make([]ggui.Widget, n)
			for i := range kids {
				widgets[i] = SVG(doc).Key(i).Size(180, 180)
				kids[i] = widgets[i]
			}
			return Align(Row(kids...)).At(0, 0)
		}, ggui.Sz(180*n, 200))
		p.SetMotionHook(func(l []ggui.MotionLayer) bool {
			layers = append(layers[:0], l...)
			return true
		})
		p.Step(0)
		lastPixBytes, lastSpriteIDs = uniqueMotionLayerStats(layers)
		p.Close()

		b.StopTimer()
		for _, w := range widgets {
			if w != nil && w.slot != nil && w.slot.offload != nil {
				w.slot.offload.release()
			}
		}
		svgOffloadAssets.drain()
		b.StartTimer()
	}
	b.ReportMetric(float64(lastPixBytes)/(1<<20), "unique_pix_MiB")
	b.ReportMetric(float64(lastSpriteIDs), "unique_sprites")
}

func BenchmarkSVGOffloadMultiSprites(b *testing.B) {
	doc, err := ParseSVG([]byte(svgOffloadDoc))
	if err != nil {
		b.Fatal(err)
	}
	const n = 10
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	b.Cleanup(ggui.SetClock(func() time.Time { return now }))
	b.Cleanup(svgOffloadAssets.drain)

	var lastPixBytes int64
	var lastSpriteIDs int
	svgOffloadAssets.drain()
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		var layers []ggui.MotionLayer
		widgets := make([]*SVGWidget, n)
		p := ggui.NewWindowProbe(func() ggui.Widget {
			kids := make([]ggui.Widget, n)
			for i := range kids {
				widgets[i] = SVG(doc).Key(i).Size(120, 120)
				kids[i] = widgets[i]
			}
			return Align(Row(kids...)).At(0, 0)
		}, ggui.Sz(120*n, 140))
		p.SetMotionHook(func(l []ggui.MotionLayer) bool {
			layers = append(layers[:0], l...)
			return true
		})
		p.Step(0)
		lastPixBytes, lastSpriteIDs = uniqueMotionLayerStats(layers)
		p.Close()

		b.StopTimer()
		for _, w := range widgets {
			if w != nil && w.slot != nil && w.slot.offload != nil {
				w.slot.offload.release()
			}
		}
		svgOffloadAssets.drain()
		b.StartTimer()
	}
	b.ReportMetric(float64(lastPixBytes)/1024.0, "unique_pix_KiB")
	b.ReportMetric(float64(lastSpriteIDs), "unique_sprites")
}

func BenchmarkSVGOffloadBuildOnlyN10Flipbook(b *testing.B) {
	src := flipDoc(`values="220;0" dur="2s" repeatCount="indefinite"`, `values="20;35" dur="2s" repeatCount="indefinite"`)
	doc, err := ParseSVG([]byte(src))
	if err != nil {
		b.Fatal(err)
	}
	const n = 10
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	b.Cleanup(svgOffloadAssets.drain)

	key := svgOffloadKey{
		doc: doc, w: 180, h: 180, scale: 1,
		color: packRGBA8(color.Black), flip: true,
	}
	frame := svgFrame{color: color.Black}
	var lastPixBytes int64
	var lastSpriteIDs int
	svgOffloadAssets.drain()
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		offs := make([]*svgOffload, n)
		var allLayers []ggui.MotionLayer
		for i := range n {
			w := SVG(doc).Size(180, 180)
			w.slot = &svgSlotState{doc: doc}
			off := w.buildOffload(ggui.NextNativeLoopID(), key, 0, frame, now, true)
			if off.failed {
				b.Fatal("buildOffload failed")
			}
			offs[i] = off
			allLayers = append(allLayers, off.spec.Layers...)
		}
		lastPixBytes, lastSpriteIDs = uniqueMotionLayerStats(allLayers)

		b.StopTimer()
		for _, off := range offs {
			off.release()
		}
		svgOffloadAssets.drain()
		b.StartTimer()
	}
	b.ReportMetric(float64(lastPixBytes)/(1<<20), "unique_pix_MiB")
	b.ReportMetric(float64(lastSpriteIDs), "unique_sprites")
}

// residentMotionSurface simulates ggfx v0.17.0's per-surface GPU resident
// sprite/flipbook cache: SetMotionLayers uploads keyed CPU pixels into the
// surface's GPU set, accepts pixel-less resident refs iff currently resident,
// and returns false atomically without mutating state when a resident ref is
// missing or evicted.
type residentMotionSurface struct {
	mu                sync.Mutex
	resident          map[[2]uint64]int // (id, version) -> frame count (1 for sprite, N for flipbook)
	setCalls          int
	pixelUploads      int
	residentRefAccept int
	lastLayers        []ggui.MotionLayer
	weakImgs          []weak.Pointer[image.RGBA]
	weakPix           []weak.Pointer[byte]
	evictOnNextSet    bool // simulates an eviction race right as SetMotionLayers runs
}

func newResidentMotionSurface() *residentMotionSurface {
	return &residentMotionSurface{
		resident: make(map[[2]uint64]int),
	}
}

func (s *residentMotionSurface) attach(p *ggui.WindowProbe) {
	p.SetMotionHook(s.setMotion)
	p.SetMotionSpriteResidency(s.hasSprite)
}

func (s *residentMotionSurface) hasSprite(id, version uint64) bool {
	if id == 0 || version == 0 {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.resident[[2]uint64{id, version}] > 0
}

func (s *residentMotionSurface) evictAll() {
	s.mu.Lock()
	defer s.mu.Unlock()
	clear(s.resident)
}

func (s *residentMotionSurface) setMotion(layers []ggui.MotionLayer) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.setCalls++
	if s.evictOnNextSet {
		s.evictOnNextSet = false
		clear(s.resident)
	}
	// Validate atomically before committing any new resident entries.
	pending := make(map[[2]uint64]int)
	for _, l := range layers {
		switch l.Content.Kind {
		case ggui.MotionSprite:
			key := [2]uint64{l.Content.SpriteID, l.Content.SpriteVersion}
			if l.Content.Sprite == nil {
				if key[0] == 0 || key[1] == 0 || (s.resident[key] == 0 && pending[key] == 0) {
					return false
				}
			} else if key[0] != 0 && key[1] != 0 {
				pending[key] = 1
			}
		case ggui.MotionFrames:
			key := [2]uint64{l.Content.SpriteID, l.Content.SpriteVersion}
			if len(l.Content.Frames) == 0 {
				if key[0] == 0 || key[1] == 0 || (s.resident[key] == 0 && pending[key] == 0) {
					return false
				}
			} else if key[0] != 0 && key[1] != 0 {
				pending[key] = len(l.Content.Frames)
			}
		}
	}
	for k, n := range pending {
		s.resident[k] = n
	}
	for _, l := range layers {
		switch l.Content.Kind {
		case ggui.MotionSprite:
			if sp := l.Content.Sprite; sp != nil {
				s.pixelUploads++
				s.weakImgs = append(s.weakImgs, weak.Make(sp))
				if len(sp.Pix) > 0 {
					s.weakPix = append(s.weakPix, weak.Make(&sp.Pix[0]))
				}
			} else {
				s.residentRefAccept++
			}
		case ggui.MotionFrames:
			if len(l.Content.Frames) > 0 {
				s.pixelUploads++
				for _, f := range l.Content.Frames {
					if f != nil {
						s.weakImgs = append(s.weakImgs, weak.Make(f))
						if len(f.Pix) > 0 {
							s.weakPix = append(s.weakPix, weak.Make(&f.Pix[0]))
						}
					}
				}
			} else {
				s.residentRefAccept++
			}
		}
	}
	// Save metadata-only layer snapshot (strip CPU pixel pointers so the test
	// harness itself never pins *image.RGBA!).
	s.lastLayers = make([]ggui.MotionLayer, len(layers))
	copy(s.lastLayers, layers)
	for i := range s.lastLayers {
		s.lastLayers[i].Content.Sprite = nil
		s.lastLayers[i].Content.Frames = nil
	}
	return true
}

func assertAllWeakCollected(t *testing.T, imgs []weak.Pointer[image.RGBA], pix []weak.Pointer[byte]) {
	t.Helper()
	if len(imgs) == 0 || len(pix) == 0 {
		t.Fatalf("expected tracked CPU pixel buffers, got imgs=%d pix=%d", len(imgs), len(pix))
	}
	for range 60 {
		runtime.GC()
		runtime.Gosched()
		liveImg, livePix := 0, 0
		for _, wp := range imgs {
			if wp.Value() != nil {
				liveImg++
			}
		}
		for _, wp := range pix {
			if wp.Value() != nil {
				livePix++
			}
		}
		if liveImg == 0 && livePix == 0 {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	liveImg, livePix := 0, 0
	for _, wp := range imgs {
		if wp.Value() != nil {
			liveImg++
		}
	}
	for _, wp := range pix {
		if wp.Value() != nil {
			livePix++
		}
	}
	t.Fatalf("CPU pixel buffers were NOT garbage-collected after GPU upload: liveImgs=%d/%d livePix=%d/%d",
		liveImg, len(imgs), livePix, len(pix))
}

func drainSVGOffloadCacheForTest() svgOffloadCacheStats {
	for range 4 {
		runtime.GC()
		runtime.Gosched()
	}
	svgOffloadAssets.drain()
	return svgOffloadAssets.stats()
}

func docPixelBytes(doc *svgx.Document) int64 {
	svgOffloadAssets.mu.Lock()
	defer svgOffloadAssets.mu.Unlock()
	var total int64
	svgOffloadAssets.forEachDocAssetLocked(weak.Make(doc), func(e *svgOffloadAsset) {
		total += e.pixBytes
	})
	return total
}

// On ResidentSprites surfaces (ggfx v0.17.0+), CPU *image.RGBA buffers and pixel
// slices for both sprites and flipbooks must be released immediately after
// SetMotionLayers confirms upload — and be genuinely GC-reclaimed while the
// SVGWidgets stay actively playing and offloaded on screen.
func TestSVGOffloadResidentPixelsGCReclaimedAfterUpload(t *testing.T) {
	base := drainSVGOffloadCacheForTest()
	t.Cleanup(svgOffloadAssets.drain)

	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	t.Cleanup(ggui.SetClock(func() time.Time { return now }))

	src := flipDoc(`values="220;0" dur="2s" repeatCount="indefinite"`, `values="20;35" dur="2s" repeatCount="indefinite"`)
	doc, err := ParseSVG([]byte(src))
	if err != nil {
		t.Fatal(err)
	}

	count := ggui.State(5)
	var widgets []*SVGWidget
	p := ggui.NewWindowProbe(func() ggui.Widget {
		return ggui.Reactive(func() ggui.Widget {
			n := reactive.Get(count)
			widgets = make([]*SVGWidget, n)
			kids := make([]ggui.Widget, n)
			for i := range n {
				widgets[i] = SVG(doc).Key(i).Size(120, 120)
				kids[i] = widgets[i]
			}
			return Align(Row(kids...)).At(0, 0)
		})
	}, ggui.Sz(120*6, 140))
	t.Cleanup(func() {
		p.Close()
		for _, w := range widgets {
			if w != nil && w.slot != nil && w.slot.offload != nil {
				w.slot.offload.release()
			}
		}
	})

	surf := newResidentMotionSurface()
	surf.attach(p)

	// Frame 1: rasterizes once (shared across all 5 widgets), uploads to GPU,
	// and immediately releases all CPU pixel buffers.
	fr := p.Step(0)
	if fr.Next || !fr.Wake.IsZero() {
		t.Fatalf("offloaded resident SVGs asked Next=%v Wake=%v, want idle", fr.Next, fr.Wake)
	}
	if surf.setCalls != 1 {
		t.Fatalf("frame 1 setCalls = %d, want 1", surf.setCalls)
	}
	if got := docPixelBytes(doc); got != 0 {
		t.Fatalf("doc retained %d CPU pixel bytes after resident GPU upload, want 0", got)
	}
	if st := svgOffloadAssets.stats(); st.bytes != base.bytes {
		t.Fatalf("cache bytes = %d after resident GPU upload, want baseline %d", st.bytes, base.bytes)
	}
	for i, w := range widgets {
		off := w.slot.offload
		if off == nil || !off.active {
			t.Fatalf("widget %d not actively offloaded", i)
		}
		if off.hasSpecPixels() || off.spec.OnUploaded != nil {
			t.Fatalf("widget %d still holds CPU pixels or OnUploaded callback after upload", i)
		}
	}

	// Prove every single *image.RGBA and Pix slice is GC-reclaimed right after frame 1
	// while all 5 SVGWidgets remain mounted and playing on screen!
	assertAllWeakCollected(t, surf.weakImgs, surf.weakPix)

	// Steady-state repaints (whole + partial outside widgets) must skip SetMotionLayers and rasterize 0 times.
	rastersBefore := svgOffloadAssets.stats().rasters
	for range 3 {
		p.Window().Repaint()
		fr = p.Step(16 * time.Millisecond)
		if fr.Next || !fr.Wake.IsZero() {
			t.Fatalf("steady repaint asked Next=%v Wake=%v, want idle", fr.Next, fr.Wake)
		}
	}
	if surf.setCalls != 1 {
		t.Fatalf("steady whole repaints called SetMotionLayers %d times, want 1", surf.setCalls)
	}
	// Partial repaint touching an unrelated strip (outside all 5 SVGs' damageReach)
	// leaves activeOffloads order untouched and also skips SetMotionLayers.
	p.Window().RepaintRect(ggui.Rct(ggui.Pt(120*5+60, 0), ggui.Sz(40, 40)))
	if fr = p.Step(16 * time.Millisecond); fr.Painted != ggui.FramePartial {
		t.Fatalf("expected FramePartial, got %v", fr.Painted)
	}
	if surf.setCalls != 1 {
		t.Fatalf("steady partial repaint called SetMotionLayers %d times, want 1", surf.setCalls)
	}
	if got := svgOffloadAssets.stats().rasters; got != rastersBefore {
		t.Fatalf("steady repaints re-rasterized: before=%d after=%d", rastersBefore, got)
	}

	// Mounting a 6th identical SVGWidget on the SAME window after CPU pixels were
	// already GC-collected must reuse the resident GPU sprites with 0 rasterizations!
	reactive.Set(count, 6)
	fr = p.Step(16 * time.Millisecond)
	if fr.Next || !fr.Wake.IsZero() {
		t.Fatalf("6th widget asked Next=%v Wake=%v, want idle", fr.Next, fr.Wake)
	}
	if surf.setCalls != 2 {
		t.Fatalf("mounting 6th widget setCalls = %d, want 2", surf.setCalls)
	}
	if got := svgOffloadAssets.stats().rasters; got != rastersBefore {
		t.Fatalf("6th widget on warm surface re-rasterized: before=%d after=%d", rastersBefore, got)
	}
	if surf.residentRefAccept == 0 {
		t.Fatal("expected 6th widget to submit pixel-less resident refs")
	}
	if got := docPixelBytes(doc); got != 0 {
		t.Fatalf("doc pixel bytes after mounting 6th resident widget = %d, want 0", got)
	}
	runtime.KeepAlive(widgets)
}

// Multi-window with ResidentSprites: Window A uploads and releases CPU pixels
// (GC-reclaimed); Window B later opens cold, re-rasterizes CPU pixels on demand
// under the SAME (SpriteID, SpriteVersion), uploads, and releases CPU pixels right
// after upload. Both windows remain active with 0 retained CPU pixel bytes.
func TestSVGOffloadResidentMultiWindowColdOpenAndGC(t *testing.T) {
	base := drainSVGOffloadCacheForTest()
	t.Cleanup(svgOffloadAssets.drain)

	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	t.Cleanup(ggui.SetClock(func() time.Time { return now }))

	src := flipDoc(`values="220;0" dur="2s" repeatCount="indefinite"`, `values="20;35" dur="2s" repeatCount="indefinite"`)
	doc, err := ParseSVG([]byte(src))
	if err != nil {
		t.Fatal(err)
	}

	var wA, wB *SVGWidget
	pA := ggui.NewWindowProbe(func() ggui.Widget {
		wA = SVG(doc).Key("winA").Size(120, 120)
		return Align(wA).At(0, 0)
	}, ggui.Sz(200, 200))
	t.Cleanup(func() {
		pA.Close()
		if wA != nil && wA.slot != nil && wA.slot.offload != nil {
			wA.slot.offload.release()
		}
	})
	surfA := newResidentMotionSurface()
	surfA.attach(pA)

	// Window A uploads and releases CPU pixels completely.
	frA := pA.Step(0)
	if frA.Next || surfA.setCalls != 1 {
		t.Fatalf("window A frame 1: next=%v setCalls=%d", frA.Next, surfA.setCalls)
	}
	if got := docPixelBytes(doc); got != 0 {
		t.Fatalf("after window A upload: doc pixel bytes = %d, want 0", got)
	}
	if got := svgOffloadAssets.stats().bytes; got != base.bytes {
		t.Fatalf("after window A upload: cache bytes = %d, want baseline %d", got, base.bytes)
	}
	assertAllWeakCollected(t, surfA.weakImgs, surfA.weakPix)

	// Record Window A's (SpriteID, SpriteVersion) pairs.
	idsA := make([][2]uint64, 0)
	for _, l := range surfA.lastLayers {
		if l.Content.Kind == ggui.MotionSprite || l.Content.Kind == ggui.MotionFrames {
			idsA = append(idsA, [2]uint64{l.Content.SpriteID, l.Content.SpriteVersion})
		}
	}
	if len(idsA) == 0 {
		t.Fatal("window A had no keyed sprite/flipbook layers")
	}

	// Window B opens cold on a separate surface (HasMotionSprite == false for all sprites).
	pB := ggui.NewWindowProbe(func() ggui.Widget {
		wB = SVG(doc).Key("winB").Size(120, 120)
		return Align(wB).At(0, 0)
	}, ggui.Sz(200, 200))
	t.Cleanup(func() {
		pB.Close()
		if wB != nil && wB.slot != nil && wB.slot.offload != nil {
			wB.slot.offload.release()
		}
	})
	surfB := newResidentMotionSurface()
	surfB.attach(pB)

	frB := pB.Step(0)
	if frB.Next || surfB.setCalls != 1 {
		t.Fatalf("window B frame 1: next=%v setCalls=%d", frB.Next, surfB.setCalls)
	}
	if surfB.pixelUploads == 0 {
		t.Fatal("cold window B did not upload CPU pixels")
	}
	if got := docPixelBytes(doc); got != 0 {
		t.Fatalf("after window B upload: doc pixel bytes = %d, want 0", got)
	}
	// Verify Window B reused the EXACT SAME (SpriteID, SpriteVersion) pairs as Window A.
	idsB := make([][2]uint64, 0)
	for _, l := range surfB.lastLayers {
		if l.Content.Kind == ggui.MotionSprite || l.Content.Kind == ggui.MotionFrames {
			idsB = append(idsB, [2]uint64{l.Content.SpriteID, l.Content.SpriteVersion})
		}
	}
	if !slices.Equal(idsA, idsB) {
		t.Fatalf("window B SpriteID/Version pairs %v != window A %v", idsB, idsA)
	}
	// Prove Window B's freshly re-rasterized CPU pixels were ALSO GC-collected right after upload!
	assertAllWeakCollected(t, surfB.weakImgs, surfB.weakPix)

	// Both windows stay active and skip SetMotionLayers on repaints.
	pA.Window().Repaint()
	pA.Step(16 * time.Millisecond)
	pB.Window().Repaint()
	pB.Step(16 * time.Millisecond)
	if surfA.setCalls != 1 || surfB.setCalls != 1 {
		t.Fatalf("steady repaints resending: setCallsA=%d setCallsB=%d, want 1 and 1", surfA.setCalls, surfB.setCalls)
	}

	// Closing Window A leaves Window B completely intact with 0 CPU pixels retained.
	if wA.slot != nil && wA.slot.offload != nil {
		wA.slot.offload.release()
	}
	pA.Close()
	runtime.GC()
	pB.Window().Repaint()
	frB = pB.Step(16 * time.Millisecond)
	if frB.Next || surfB.setCalls != 1 || !wB.slot.offload.active {
		t.Fatalf("window B disrupted after window A closed: next=%v setCalls=%d active=%v",
			frB.Next, surfB.setCalls, wB.slot.offload.active)
	}
}

// GPU eviction recovery (both proactive HasOffloadSprite==false and race between
// HasOffloadSprite and SetMotionLayers), cover/uncover fast-path when still GPU-resident,
// and mixed resident + non-resident windows sharing one svgOffloadAsset.
func TestSVGOffloadResidentEvictionRaceAndMixedWindows(t *testing.T) {
	drainSVGOffloadCacheForTest()
	t.Cleanup(svgOffloadAssets.drain)

	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	t.Cleanup(ggui.SetClock(func() time.Time { return now }))

	src := flipDoc(`values="220;0" dur="2s" repeatCount="indefinite"`, `values="20;35" dur="2s" repeatCount="indefinite"`)
	doc, err := ParseSVG([]byte(src))
	if err != nil {
		t.Fatal(err)
	}

	t.Run("evict_before_repaint_and_cover_uncover", func(t *testing.T) {
		covered := ggui.State(false)
		var svgW *SVGWidget
		p := ggui.NewWindowProbe(func() ggui.Widget {
			return ggui.Reactive(func() ggui.Widget {
				svgW = SVG(doc).Key("evict").Size(120, 120)
				base := Align(svgW).At(0, 0)
				if reactive.Get(covered) {
					return Stack(base).Over(EmptyBox().Size(140, 140).Fill(color.NRGBA{R: 10, G: 10, B: 20, A: 120}))
				}
				return base
			})
		}, ggui.Sz(200, 200))
		t.Cleanup(func() {
			p.Close()
			if svgW != nil && svgW.slot != nil && svgW.slot.offload != nil {
				svgW.slot.offload.release()
			}
		})
		surf := newResidentMotionSurface()
		surf.attach(p)

		// Frame 1: upload and release CPU pixels.
		p.Step(0)
		assertAllWeakCollected(t, surf.weakImgs, surf.weakPix)
		initialIDs := make([][2]uint64, 0)
		for _, l := range surf.lastLayers {
			if l.Content.Kind == ggui.MotionSprite || l.Content.Kind == ggui.MotionFrames {
				initialIDs = append(initialIDs, [2]uint64{l.Content.SpriteID, l.Content.SpriteVersion})
			}
		}

		// Cover and uncover while GPU STILL holds sprites: must resume with 0 rasterizations and 0 builds!
		rastersBefore := svgOffloadAssets.stats().rasters
		buildsBefore := svgW.slot.offloadBuilds
		reactive.Set(covered, true)
		now = now.Add(16 * time.Millisecond)
		p.Step(16 * time.Millisecond)
		reactive.Set(covered, false)
		now = now.Add(16 * time.Millisecond)
		p.Step(16 * time.Millisecond)
		now = now.Add(16 * time.Millisecond)
		fr := p.Step(16 * time.Millisecond)
		if fr.Next || !svgW.slot.offload.active {
			t.Fatalf("uncover while GPU-resident did not resume idle: next=%v active=%v", fr.Next, svgW.slot.offload.active)
		}
		if svgW.slot.offloadBuilds != buildsBefore || svgOffloadAssets.stats().rasters != rastersBefore {
			t.Fatalf("uncover while GPU-resident rebuilt/re-rasterized: builds %d->%d rasters %d->%d",
				buildsBefore, svgW.slot.offloadBuilds, rastersBefore, svgOffloadAssets.stats().rasters)
		}

		// Now evict GPU cache while active and repaint: must transparently re-upload under same SpriteIDs
		// and immediately release CPU pixels again!
		surf.weakImgs = nil
		surf.weakPix = nil
		surf.evictAll()
		uploadsBefore := surf.pixelUploads
		p.Window().Repaint()
		now = now.Add(16 * time.Millisecond)
		fr = p.Step(16 * time.Millisecond)
		if fr.Next || !svgW.slot.offload.active {
			t.Fatalf("after eviction repaint: next=%v active=%v", fr.Next, svgW.slot.offload.active)
		}
		if surf.pixelUploads <= uploadsBefore {
			t.Fatalf("evicted sprites were not re-uploaded: uploadsBefore=%d after=%d", uploadsBefore, surf.pixelUploads)
		}
		afterIDs := make([][2]uint64, 0)
		for _, l := range surf.lastLayers {
			if l.Content.Kind == ggui.MotionSprite || l.Content.Kind == ggui.MotionFrames {
				afterIDs = append(afterIDs, [2]uint64{l.Content.SpriteID, l.Content.SpriteVersion})
			}
		}
		if !slices.Equal(initialIDs, afterIDs) {
			t.Fatalf("eviction recovery changed SpriteIDs: before=%v after=%v", initialIDs, afterIDs)
		}
		if got := docPixelBytes(doc); got != 0 {
			t.Fatalf("doc retained %d bytes after eviction re-upload, want 0", got)
		}
		assertAllWeakCollected(t, surf.weakImgs, surf.weakPix)
	})

	t.Run("eviction_race_between_hasSprite_and_SetMotionLayers", func(t *testing.T) {
		shift := ggui.State(0.0)
		var svgW *SVGWidget
		p := ggui.NewWindowProbe(func() ggui.Widget {
			return ggui.Reactive(func() ggui.Widget {
				svgW = SVG(doc).Key("race").Size(120, 120)
				return Align(svgW).At(reactive.Get(shift), 0)
			})
		}, ggui.Sz(240, 200))
		t.Cleanup(func() {
			p.Close()
			if svgW != nil && svgW.slot != nil && svgW.slot.offload != nil {
				svgW.slot.offload.release()
			}
		})
		surf := newResidentMotionSurface()
		surf.attach(p)

		p.Step(0)
		assertAllWeakCollected(t, surf.weakImgs, surf.weakPix)

		// Move SVG so SetMotionLayers runs, and arm evictOnNextSet so GPU evicts right
		// AFTER HasOffloadSprite returned true during Paint!
		surf.weakImgs = nil
		surf.weakPix = nil
		surf.evictOnNextSet = true
		reactive.Set(shift, 0.5)
		now = now.Add(16 * time.Millisecond)
		frRace := p.Step(16 * time.Millisecond)
		if !frRace.Next {
			t.Fatal("eviction race rejection did not request recovery frame")
		}

		// Recovery frame re-rasterizes CPU pixels, uploads, and drops them immediately.
		now = now.Add(16 * time.Millisecond)
		frRec := p.Step(16 * time.Millisecond)
		if frRec.Next || !svgW.slot.offload.active {
			t.Fatalf("race recovery frame did not settle: next=%v active=%v", frRec.Next, svgW.slot.offload.active)
		}
		if got := docPixelBytes(doc); got != 0 {
			t.Fatalf("doc retained %d bytes after race recovery, want 0", got)
		}
		assertAllWeakCollected(t, surf.weakImgs, surf.weakPix)
	})

	t.Run("mixed_resident_and_nonresident_windows", func(t *testing.T) {
		drainSVGOffloadCacheForTest()
		var wRes, wNonRes *SVGWidget
		pNonRes := ggui.NewWindowProbe(func() ggui.Widget {
			wNonRes = SVG(doc).Key("nonres").Size(100, 100)
			return Align(wNonRes).At(0, 0)
		}, ggui.Sz(160, 160))
		var nonResLayers []ggui.MotionLayer
		pNonRes.SetMotionHook(func(l []ggui.MotionLayer) bool {
			nonResLayers = append(nonResLayers[:0], l...)
			return true
		})

		pRes := ggui.NewWindowProbe(func() ggui.Widget {
			wRes = SVG(doc).Key("res").Size(100, 100)
			return Align(wRes).At(0, 0)
		}, ggui.Sz(160, 160))
		t.Cleanup(func() {
			pRes.Close()
			if wRes != nil && wRes.slot != nil && wRes.slot.offload != nil {
				wRes.slot.offload.release()
			}
			pNonRes.Close()
			if wNonRes != nil && wNonRes.slot != nil && wNonRes.slot.offload != nil {
				wNonRes.slot.offload.release()
			}
		})
		surfRes := newResidentMotionSurface()
		surfRes.attach(pRes)

		// Non-resident window populates cache and pins pixelRefs.
		pNonRes.Step(0)
		nonResBytes := docPixelBytes(doc)
		if nonResBytes <= 0 {
			t.Fatal("non-resident window did not retain CPU pixels")
		}

		// Resident window shares the asset and uploads: must NOT drop CPU pixels while
		// non-resident window still pins them!
		pRes.Step(0)
		if got := docPixelBytes(doc); got != nonResBytes {
			t.Fatalf("resident upload dropped pixels still pinned by non-resident window: got=%d want=%d", got, nonResBytes)
		}
		if wRes.slot.offload.hasSpecPixels() {
			t.Fatal("resident window's own spec still holds CPU pixels")
		}
		if !wNonRes.slot.offload.hasSpecPixels() || len(nonResLayers) == 0 {
			t.Fatal("non-resident window lost its CPU pixels")
		}

		// Once the non-resident window releases, remaining active holder is resident-only
		// so CPU pixels drop immediately to 0!
		wNonRes.slot.offload.release()
		pNonRes.Close()
		nonResLayers = nil
		if got := docPixelBytes(doc); got != 0 {
			t.Fatalf("after non-resident window closed, doc still retains %d bytes while only resident window is active, want 0", got)
		}
	})

	t.Run("resident_release_before_upload_drops_cpu_pixels", func(t *testing.T) {
		drainSVGOffloadCacheForTest()
		// Simulate a resident-surface offload whose hold is released before
		// SetMotionLayers/OnUploaded runs (e.g. slot resize or early abort).
		key := svgOffloadAssetKey{
			doc:   weak.Make(doc),
			w:     120,
			h:     120,
			layer: 0,
		}
		budget := svgMaxBookBytes
		a, _, _, pinnedPix, ok := svgOffloadAssets.getOrBuild(doc, key, nil, &budget, nil, func(rem *int) (svgOffloadBuilt, bool) {
			img := image.NewRGBA(image.Rect(0, 0, 64, 64))
			*rem -= len(img.Pix)
			return svgOffloadBuilt{kind: ggui.MotionSprite, frame: img.Rect, sprite: img, bytes: int64(len(img.Pix))}, true
		})
		if !ok || !pinnedPix {
			t.Fatalf("getOrBuild failed: ok=%v pinnedPix=%v", ok, pinnedPix)
		}
		if got := docPixelBytes(doc); got == 0 {
			t.Fatal("expected cached CPU pixels before release")
		}
		// Resident releaseAssets (e.g. fail() mid-build) must drop unpinned pixels immediately.
		svgOffloadAssets.releaseAssets([]*svgOffloadAsset{a}, []*svgOffloadAsset{a}, true)
		if got := docPixelBytes(doc); got != 0 {
			t.Fatalf("resident releaseAssets left %d CPU pixel bytes behind, want 0", got)
		}

		// Same for resident svgOffloadHold released prior to OnUploaded.
		budget = svgMaxBookBytes
		a2, _, _, pinnedPix2, ok2 := svgOffloadAssets.getOrBuild(doc, key, nil, &budget, nil, func(rem *int) (svgOffloadBuilt, bool) {
			img := image.NewRGBA(image.Rect(0, 0, 64, 64))
			*rem -= len(img.Pix)
			return svgOffloadBuilt{kind: ggui.MotionSprite, frame: img.Rect, sprite: img, bytes: int64(len(img.Pix))}, true
		})
		if !ok2 || !pinnedPix2 {
			t.Fatalf("second getOrBuild failed: ok=%v pinnedPix=%v", ok2, pinnedPix2)
		}
		hold := &svgOffloadHold{
			assets:      []*svgOffloadAsset{a2},
			pixelAssets: []*svgOffloadAsset{a2},
			resident:    true,
		}
		svgOffloadAssets.releaseHold(hold)
		if got := docPixelBytes(doc); got != 0 {
			t.Fatalf("resident releaseHold left %d CPU pixel bytes behind, want 0", got)
		}
		runtime.KeepAlive(doc)
	})
}

// Infinite periodic flipbooks started at arbitrary staggered timestamps share
// one canonical cached flipbook (zero duplicate rasters or GPU sprites) while
// playing at each widget's exact document phase.
func TestSVGOffloadStaggeredInfiniteFlipbookSharesCache(t *testing.T) {
	svgOffloadAssets.drain()
	t.Cleanup(svgOffloadAssets.drain)

	start := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	now := start
	t.Cleanup(ggui.SetClock(func() time.Time { return now }))

	src := flipDoc(`values="220;0" dur="2s" repeatCount="indefinite"`, `values="20;35" dur="2s" repeatCount="indefinite"`)
	doc, err := ParseSVG([]byte(src))
	if err != nil {
		t.Fatal(err)
	}

	buildAt := func(key string, docTime time.Duration) ([]ggui.MotionLayer, *SVGWidget, *ggui.WindowProbe) {
		ctrl := &SVGController{}
		ctrl.Seek(docTime)
		ctrl.Play()
		var svgW *SVGWidget
		var layers []ggui.MotionLayer
		p := ggui.NewWindowProbe(func() ggui.Widget {
			svgW = SVG(doc).Key(key).Size(120, 120).Controller(ctrl)
			return Align(svgW).At(0, 0)
		}, ggui.Sz(160, 160))
		p.SetMotionHook(func(l []ggui.MotionLayer) bool {
			layers = append(layers[:0], l...)
			return true
		})
		p.Step(0)
		return layers, svgW, p
	}

	l0, w0, p0 := buildAt("t0", 0)
	defer func() {
		p0.Close()
		if w0 != nil && w0.slot != nil && w0.slot.offload != nil {
			w0.slot.offload.release()
		}
	}()
	rastersAfterFirst := svgOffloadAssets.stats().rasters

	now = now.Add(417 * time.Millisecond)
	l1, w1, p1 := buildAt("t417", 417*time.Millisecond)
	defer func() {
		p1.Close()
		if w1 != nil && w1.slot != nil && w1.slot.offload != nil {
			w1.slot.offload.release()
		}
	}()

	now = now.Add(2414 * time.Millisecond)
	l2, w2, p2 := buildAt("t2831", 2831*time.Millisecond)
	defer func() {
		p2.Close()
		if w2 != nil && w2.slot != nil && w2.slot.offload != nil {
			w2.slot.offload.release()
		}
	}()

	if got := svgOffloadAssets.stats().rasters; got != rastersAfterFirst {
		t.Fatalf("staggered infinite flipbooks re-rasterized: rasters %d -> %d, want 0 new rasters", rastersAfterFirst, got)
	}

	flipSpriteID := func(layers []ggui.MotionLayer) uint64 {
		for _, l := range layers {
			if l.Content.Kind == ggui.MotionFrames {
				return l.Content.SpriteID
			}
		}
		return 0
	}
	id0, id1, id2 := flipSpriteID(l0), flipSpriteID(l1), flipSpriteID(l2)
	if id0 == 0 || id0 != id1 || id0 != id2 {
		t.Fatalf("staggered flipbooks did not share SpriteID: got (%d, %d, %d)", id0, id1, id2)
	}

	// Verify phase-shifted flipbook l1 (built at t=417ms) matches doc.Draw at
	// frame-aligned document times before and after the 2s loop wrap boundary.
	root := l1[0]
	k := float64(root.Frame.Dx()) / 120
	step := time.Second / svgFlipRate
	for _, frameIdx := range []int{13, 20, 58, 67} { // 433ms, 667ms, 1933ms, 2233ms (wraps past 2s)
		held := time.Duration(frameIdx) * step
		dt := held - 417*time.Millisecond
		want := image.NewRGBA(image.Rect(0, 0, root.Frame.Dx(), root.Frame.Dy()))
		if err := doc.Draw(want, svgx.NewMatrix(k, 0, 0, k, 10*k, 10*k), &svgx.DrawOptions{Time: held}); err != nil {
			t.Fatal(err)
		}
		got := compose(l1, dt+time.Millisecond)
		if f := offPixels(got, want, 40); f > 0.005 {
			t.Errorf("at frame %d (held=%v, dt=%v): %.2f%% pixels differ from SVG", frameIdx, held, dt, 100*f)
		}
	}
}

func BenchmarkSVGOffloadResidentMultiFlipbook(b *testing.B) {
	src := flipDoc(`values="220;0" dur="2s" repeatCount="indefinite"`, `values="20;35" dur="2s" repeatCount="indefinite"`)
	doc, err := ParseSVG([]byte(src))
	if err != nil {
		b.Fatal(err)
	}
	const n = 10
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	b.Cleanup(ggui.SetClock(func() time.Time { return now }))
	b.Cleanup(svgOffloadAssets.drain)

	b.Run("upload_and_release", func(b *testing.B) {
		var retainedBytes int64
		drainSVGOffloadCacheForTest()
		b.ReportAllocs()
		b.ResetTimer()
		for range b.N {
			widgets := make([]*SVGWidget, n)
			p := ggui.NewWindowProbe(func() ggui.Widget {
				kids := make([]ggui.Widget, n)
				for i := range kids {
					widgets[i] = SVG(doc).Key(i).Size(180, 180)
					kids[i] = widgets[i]
				}
				return Align(Row(kids...)).At(0, 0)
			}, ggui.Sz(180*n, 200))
			surf := newResidentMotionSurface()
			surf.attach(p)
			p.Step(0)
			retainedBytes = docPixelBytes(doc)
			p.Close()

			b.StopTimer()
			for _, w := range widgets {
				if w != nil && w.slot != nil && w.slot.offload != nil {
					w.slot.offload.release()
				}
			}
			svgOffloadAssets.drain()
			b.StartTimer()
		}
		b.ReportMetric(float64(retainedBytes), "retained_cpu_pix_B")
	})

	b.Run("steady_repaint", func(b *testing.B) {
		drainSVGOffloadCacheForTest()
		widgets := make([]*SVGWidget, n)
		p := ggui.NewWindowProbe(func() ggui.Widget {
			kids := make([]ggui.Widget, n)
			for i := range kids {
				widgets[i] = SVG(doc).Key(i).Size(180, 180)
				kids[i] = widgets[i]
			}
			return Align(Row(kids...)).At(0, 0)
		}, ggui.Sz(180*n, 200))
		defer func() {
			p.Close()
			for _, w := range widgets {
				if w != nil && w.slot != nil && w.slot.offload != nil {
					w.slot.offload.release()
				}
			}
		}()
		surf := newResidentMotionSurface()
		surf.attach(p)
		p.Step(0)
		runtime.GC()
		retainedBytes := docPixelBytes(doc)
		submitsBefore := surf.setCalls
		b.ReportAllocs()
		b.ResetTimer()
		for range b.N {
			p.Window().Repaint()
			p.Step(16 * time.Millisecond)
		}
		b.ReportMetric(float64(retainedBytes), "retained_cpu_pix_B")
		b.ReportMetric(float64(surf.setCalls-submitsBefore)/float64(b.N), "submits/op")
	})
}
