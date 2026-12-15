package widget

import (
	"errors"
	"fmt"
	"image"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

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
			if n := len(book.Content.Frames); n != tc.frames {
				t.Fatalf("the ribbon's book has %d frames, want %d", n, tc.frames)
			}
			began := book.Tracks[0].Begin.Sub(time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC))
			doc, _ := ParseSVG([]byte(src))
			root := (*layers)[0]
			k := float64(root.Frame.Dx()) / 120
			for _, at := range tc.at {
				if at < began {
					continue
				}
				// Sampled and held: the book shows what was at its frame's
				// start, the last after it ends.
				held := began + (at - began).Truncate(time.Second/svgFlipRate)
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
