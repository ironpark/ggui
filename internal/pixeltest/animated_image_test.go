package pixeltest_test

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)

// animatedRuns counts the runs of TestAnAnimatedImageShowsEachFrame.
var animatedRuns atomic.Int32

// An AsyncImage playing an animated GIF shows each frame in turn, each
// drawn over what the ones before left, in frames it asks for itself, which
// paint its part of the window alone.
func TestAnAnimatedImageShowsEachFrame(t *testing.T) {
	// Three frames of 40x20, a tenth of a second each: red all over, then
	// green over the left half, then blue over the right.
	red, green, blue := color.RGBA{R: 255, A: 255}, color.RGBA{G: 255, A: 255}, color.RGBA{B: 255, A: 255}
	pal := color.Palette{red, green, blue}
	frame := func(r image.Rectangle, index uint8) *image.Paletted {
		m := image.NewPaletted(r, pal)
		for i := range m.Pix {
			m.Pix[i] = index
		}
		return m
	}
	var data bytes.Buffer
	if err := gif.EncodeAll(&data, &gif.GIF{
		Image:  []*image.Paletted{frame(image.Rect(0, 0, 40, 20), 0), frame(image.Rect(0, 0, 20, 20), 1), frame(image.Rect(20, 0, 40, 20), 2)},
		Delay:  []int{10, 10, 10},
		Config: image.Config{Width: 40, Height: 20},
	}); err != nil {
		t.Fatal(err)
	}
	// A src of its own for each run: the cache is the process's, and a
	// run that found the last one's image still held would join it where
	// it had got to.
	img := widget.AsyncImage(fmt.Sprint(t.Name(), animatedRuns.Add(1))).Loader(func(context.Context, string) (image.Image, error) {
		return widget.DecodeFrames(data.Bytes())
	})
	size := ggui.Sz(120, 60)
	const left, top = 30, 20 // where the image is put
	p := ggui.NewWindowProbe(func() ggui.Widget {
		return ggui.FromFuncs(func(c ggui.Constraints, env ggui.Env) ggui.Size {
			ggui.MeasureWidget(img, ggui.Loose(c.Max()), env)
			return c.Max()
		}, func(dst *ggui.Canvas, _ ggui.Rect) {
			dst.Paint(img, ggui.Rct(ggui.Pt(left, top), ggui.Sz(40, 20)))
		})
	}, size)
	defer p.Close()
	fr := p.Step(0)
	for deadline := time.Now().Add(5 * time.Second); img.Status() != ggui.Ready; fr = p.Step(0) {
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for the image")
		}
		time.Sleep(time.Millisecond)
	}
	at := func(x int) color.RGBA {
		px := pixels(p.Screen())[4*((top+10)*int(size.W)+left+x):]
		return color.RGBA{px[0], px[1], px[2], px[3]}
	}
	// Each frame is decoded while the one before shows, so one that is not
	// ready when it is due comes a little later: the window is run from
	// wake to wake until the picture is the next one.
	deadline := time.Now().Add(10 * time.Second)
	for i, want := range [][2]color.RGBA{{red, red}, {green, red}, {green, blue}, {red, red}, {green, red}} {
		for l, r := at(5), at(35); l != want[0] || r != want[1]; l, r = at(5), at(35) {
			if i == 0 || fr.Next || fr.Wake.IsZero() || time.Now().After(deadline) {
				t.Fatalf("frame %d: the image is %v on its left and %v on its right, want %v and %v; the window asks next %v, wake %v", i, l, r, want[0], want[1], fr.Next, fr.Wake)
			}
			fr = p.Step(fr.Wake.Sub(fr.At))
			if fr.Painted != ggui.FramePartial {
				t.Fatalf("frame %d: a frame the image's time asked for was painted %v, want in part", i, fr.Painted)
			}
		}
	}
}
