package widget

import (
	"image"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/ironpark/ggui"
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
	p.SetMotionHook(func(l []ggui.MotionLayer) bool { *layers = append((*layers)[:0], l...); return true })
	return p, layers, &now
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
		if l.Content.Sprite == nil {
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
		sp := l.Content.Sprite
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
// line.
func trackAt(tr ggui.MotionTrack, d time.Duration) float64 {
	if len(tr.Values) == 1 || tr.Duration <= 0 {
		return float64(tr.Values[0])
	}
	f := math.Mod(d.Seconds()/tr.Duration.Seconds(), 1)
	if !math.IsInf(tr.Repeat, 1) && d >= time.Duration(float64(tr.Duration)*max(tr.Repeat, 1)) {
		f = 1
	}
	for j := 1; j < len(tr.Values); j++ {
		t0, t1 := float64(tr.Times[j-1]), float64(tr.Times[j])
		if f <= t1 {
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
			ctrl.Node("cap").Offset(ggui.Pt(look.Get(), 0))
			return Align(SVG(doc).Size(120, 120).Controller(ctrl)).At(0, 0)
		})
	}, ggui.Sz(200, 200))
	defer p.Close()
	var layers []ggui.MotionLayer
	p.SetMotionHook(func(l []ggui.MotionLayer) bool { layers = append(layers[:0], l...); return true })
	p.Step(0)
	for i := range 3 {
		look.Set(float64(i + 1))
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
