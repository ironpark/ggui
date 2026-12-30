package widget

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/gif"
	"slices"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/widget/internal/imgcache"
)

// The colors of the GIFs the tests make; index 0 is transparent.
var (
	gifRed   = color.RGBA{R: 255, A: 255}
	gifGreen = color.RGBA{G: 255, A: 255}
	gifBlue  = color.RGBA{B: 255, A: 255}
	gifClear = color.RGBA{}
	gifPal   = color.Palette{gifClear, gifRed, gifGreen, gifBlue}
)

// gifFrame is a frame over r filled with the palette's index.
func gifFrame(r image.Rectangle, index uint8) *image.Paletted {
	m := image.NewPaletted(r, gifPal)
	for i := range m.Pix {
		m.Pix[i] = index
	}
	return m
}

// encodeGIF is g as a file's bytes.
func encodeGIF(t testing.TB, g *gif.GIF) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := gif.EncodeAll(&b, g); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// solidGIF is a wxh GIF whose frames are red, green and blue in turn, as
// many as there are delays, in hundredths of a second.
func solidGIF(t testing.TB, w, h, loopCount int, delays ...int) []byte {
	g := &gif.GIF{Delay: delays, LoopCount: loopCount, Config: image.Config{Width: w, Height: h}}
	for i := range delays {
		g.Image = append(g.Image, gifFrame(image.Rect(0, 0, w, h), uint8(1+i%3)))
	}
	return encodeGIF(t, g)
}

// played are the first n frames of the animation img, each as a copy,
// their delays, and which of them was said to be the last.
func played(t testing.TB, img image.Image, n int) (frames []*image.RGBA, delays []time.Duration, last int) {
	t.Helper()
	a, ok := img.(*Animation)
	if !ok {
		t.Fatalf("%T is not an animation", img)
	}
	d, last := newFrameDecoder(a.file), -1
	for i := range n {
		delay, isLast, ok := d.next()
		if !ok {
			break
		}
		c := image.NewRGBA(d.canvas.Rect)
		copy(c.Pix, d.canvas.Pix)
		frames, delays = append(frames, c), append(delays, delay)
		if isLast {
			last = i
		}
	}
	return frames, delays, last
}

func TestDecodeFramesComposesAGIF(t *testing.T) {
	t.Parallel()
	// A 4x2 picture: red all over; then green over the left half, put
	// back as it was; then blue over the right half, cleared after; then
	// one transparent pixel, which changes nothing.
	left, right := image.Rect(0, 0, 2, 2), image.Rect(2, 0, 4, 2)
	data := encodeGIF(t, &gif.GIF{
		Image: []*image.Paletted{
			gifFrame(image.Rect(0, 0, 4, 2), 1),
			gifFrame(left, 2),
			gifFrame(right, 3),
			gifFrame(image.Rect(0, 0, 1, 1), 0),
		},
		Delay:    []int{5, 0, 1, 20},
		Disposal: []byte{gif.DisposalNone, gif.DisposalPrevious, gif.DisposalBackground, gif.DisposalNone},
		Config:   image.Config{Width: 4, Height: 2},
	})
	img, err := DecodeFrames(data)
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds() != image.Rect(0, 0, 4, 2) {
		t.Fatalf("bounds %v, want 4x2", img.Bounds())
	}
	if got := color.RGBAModel.Convert(img.At(3, 1)); got != gifRed {
		t.Errorf("as an image it is %v at (3,1), want its first frame's red", got)
	}
	// Twice through: the second time as the first.
	frames, delays, _ := played(t, img, 8)
	want := [][2]color.RGBA{ // the left and the right half of each frame
		{gifRed, gifRed},
		{gifGreen, gifRed},
		{gifRed, gifBlue},
		{gifRed, gifClear},
	}
	ms := time.Millisecond
	wantDelays := []time.Duration{50 * ms, 100 * ms, 100 * ms, 200 * ms} // a hundredth or less is a tenth
	if len(frames) != 2*len(want) {
		t.Fatalf("%d frames, want %d", len(frames), 2*len(want))
	}
	for i, m := range frames {
		w := want[i%len(want)]
		if l, r := m.RGBAAt(1, 1), m.RGBAAt(2, 0); l != w[0] || r != w[1] {
			t.Errorf("frame %d: left %v right %v, want %v and %v", i, l, r, w[0], w[1])
		}
		if delays[i] != wantDelays[i%len(want)] {
			t.Errorf("frame %d: shown for %v, want %v", i, delays[i], wantDelays[i%len(want)])
		}
	}
}

func TestDecodeFramesReadsTheLoopCount(t *testing.T) {
	t.Parallel()
	// A GIF's loop count is how often it starts again; -1 writes none.
	for loopCount, plays := range map[int]int{0: 0, -1: 1, 1: 2, 4: 5} {
		img, err := DecodeFrames(solidGIF(t, 2, 2, loopCount, 10, 10))
		if err != nil {
			t.Fatal(err)
		}
		if got := img.(*Animation).file.plays; got != plays {
			t.Errorf("loop count %d: %d plays, want %d", loopCount, got, plays)
		}
		// It ends on the last frame of its last play, or never.
		frames, _, last := played(t, img, 20)
		wantFrames, wantLast := 20, -1
		if plays > 0 {
			wantFrames, wantLast = 2*plays, 2*plays-1
		}
		if len(frames) != wantFrames || last != wantLast {
			t.Errorf("loop count %d: %d frames, the last being %d, want %d and %d", loopCount, len(frames), last, wantFrames, wantLast)
		}
	}
}

func TestDecodeFramesKeepsAStillImageStill(t *testing.T) {
	t.Parallel()
	for name, data := range encodedImages(t) {
		img, err := DecodeFrames(data)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if _, ok := img.(imgcache.Keeper); ok {
			t.Errorf("%s: a still image came back animated", name)
		}
		if img.Bounds().Size() != image.Pt(3, 2) {
			t.Errorf("%s: size %v, want 3x2", name, img.Bounds().Size())
		}
	}
	if _, err := DecodeFrames([]byte("GIF89a")); err == nil {
		t.Error("a GIF with no image decoded")
	}
}

func TestDecodeFramesPlaysAsMuchOfABrokenGIFAsIsWhole(t *testing.T) {
	t.Parallel()
	whole := func() []byte { return solidGIF(t, 8, 8, 0, 10, 10, 10) }
	colors := func(frames []*image.RGBA) (c []color.RGBA) {
		for _, m := range frames {
			c = append(c, m.RGBAAt(0, 0))
		}
		return c
	}
	// Cut inside the third frame, it is the first two, over and over.
	cut := whole()
	img, err := DecodeFrames(cut[:len(cut)-6])
	if err != nil {
		t.Fatal(err)
	}
	frames, _, _ := played(t, img, 5)
	if got, want := colors(frames), []color.RGBA{gifRed, gifGreen, gifRed, gifGreen, gifRed}; !slices.Equal(got, want) {
		t.Errorf("cut in its third frame it plays %v, want %v", got, want)
	}
	// So it is when the third frame is there but does not decode: found
	// out only as the frame is reached.
	bad := whole()
	f := parseGIF(bad)
	if f == nil || len(f.frames) != 3 {
		t.Fatalf("parsed %+v, want three frames", f)
	}
	f.frames[2][8+10+12] = 0x0C // a code size no GIF has, after the frame's extension, descriptor and colors
	if img, err = DecodeFrames(bad); err != nil {
		t.Fatal(err)
	}
	frames, _, _ = played(t, img, 5)
	if got, want := colors(frames), []color.RGBA{gifRed, gifGreen, gifRed, gifGreen, gifRed}; !slices.Equal(got, want) {
		t.Errorf("with a third frame that does not decode it plays %v, want %v", got, want)
	}
	// With one frame whole it is a still image.
	if img, err = DecodeFrames(cut[:len(cut)/2]); err != nil {
		t.Fatal(err)
	}
	if _, ok := img.(imgcache.Keeper); ok {
		t.Error("a GIF cut in its second frame came back animated")
	}
	if got := color.RGBAModel.Convert(img.At(0, 0)); got != gifRed {
		t.Errorf("its pixel is %v, want the first frame's red", got)
	}
}

func TestAnimationRefusesTheLargestPicture(t *testing.T) {
	t.Parallel()
	// Its pixels are more than an int holds where that is 32 bits.
	f := parseGIF(solidGIF(t, 2, 2, 0, 10, 10))
	f.size = image.Pt(0xFFFF, 0xFFFF)
	if a := newAnimation(f.anim()); a != nil {
		t.Fatalf("a picture of %v is played", f.size)
	}
}

func TestDecodeFramesLeavesAHugePictureStill(t *testing.T) {
	t.Parallel()
	// A few bytes that say their picture is 8000x8000, of which each of
	// the two frames draws four pixels: to play it would take 256 MB.
	data := solidGIF(t, 2, 2, 0, 10, 10)
	data[6], data[7] = 8000&0xFF, 8000>>8
	data[8], data[9] = 8000&0xFF, 8000>>8
	if f := parseGIF(data); f == nil || f.size != image.Pt(8000, 8000) {
		t.Fatalf("parsed %+v, want a picture of 8000x8000", f)
	}
	img, err := DecodeFrames(data)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := img.(imgcache.Keeper); ok {
		t.Fatal("it came back animated")
	}
	if got := img.Bounds().Size(); got != image.Pt(2, 2) {
		t.Fatalf("it is %v, want the first frame's 2x2, as DecodeImage reads it", got)
	}
}

func TestReduce(t *testing.T) {
	t.Parallel()
	// 5x3 with each pixel's red its column and green its row, by tens.
	src := image.NewRGBA(image.Rect(0, 0, 5, 3))
	for y := range 3 {
		for x := range 5 {
			src.SetRGBA(x, y, color.RGBA{R: uint8(10 * x), G: uint8(10 * y), A: 255})
		}
	}
	w, h := reducedSize(5, 3, 2)
	if w != 3 || h != 2 {
		t.Fatalf("a half of 5x3 is %dx%d, want 3x2", w, h)
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	reduce(dst, src, 2)
	// Each is the mean of the pixels it stands for: four, or the two or
	// the one there are at the edges.
	want := [][]color.RGBA{
		{{R: 5, G: 5, A: 255}, {R: 25, G: 5, A: 255}, {R: 40, G: 5, A: 255}},
		{{R: 5, G: 20, A: 255}, {R: 25, G: 20, A: 255}, {R: 40, G: 20, A: 255}},
	}
	for y := range h {
		for x := range w {
			if got := dst.RGBAAt(x, y); got != want[y][x] {
				t.Errorf("(%d,%d) is %v, want %v", x, y, got, want[y][x])
			}
		}
	}
	for _, tc := range []struct {
		w, h int
		k    imgcache.Key
		n    int
	}{
		{520, 628, imgcache.Key{W: 0, H: 512}, 1}, // shown a little smaller: as it is
		{520, 628, imgcache.Key{}, 1},             // at its own size
		{520, 628, imgcache.Max("", 256), 2},      // 212x256: a half is 260x314
		{2000, 1000, imgcache.Max("", 128), 15},   // 128x64: a fifteenth is 134x67
		{40, 20, imgcache.Key{W: 64, H: 64}, 1},   // never enlarged
		{100, 100, imgcache.Key{W: 10, Cover: true}, 10},
	} {
		if n := streamReduction(tc.w, tc.h, tc.k); n != tc.n {
			t.Errorf("%dx%d for %+v is reduced by %d, want %d", tc.w, tc.h, tc.k, n, tc.n)
		}
	}
}

func TestParseGIF(t *testing.T) {
	t.Parallel()
	two := encodeGIF(t, &gif.GIF{
		Image:  []*image.Paletted{gifFrame(image.Rect(0, 0, 10, 6), 1), gifFrame(image.Rect(2, 1, 5, 3), 2)},
		Delay:  []int{3, 3},
		Config: image.Config{Width: 10, Height: 6},
	})
	for _, tc := range []struct {
		name   string
		data   []byte
		frames int
	}{
		{"two frames", two, 2},
		{"three frames", solidGIF(t, 7, 5, 0, 1, 1, 1), 3},
		{"cut in the trailer", two[:len(two)-1], 2},
		{"cut in the second frame", two[:len(two)-4], 0},
		{"one frame", encodedImages(t)["gif"], 0},
		{"a header alone", []byte("GIF89a"), 0},
		{"a PNG", encodedImages(t)["png"], 0},
		{"nothing", nil, 0},
	} {
		f := parseGIF(tc.data)
		if tc.frames == 0 {
			if f != nil {
				t.Errorf("%s: parsed as %d frames, want it left alone", tc.name, len(f.frames))
			}
			continue
		}
		if f == nil || len(f.frames) != tc.frames {
			t.Errorf("%s: parsed %+v, want %d frames", tc.name, f, tc.frames)
		}
	}
}

func FuzzDecodeFrames(f *testing.F) {
	f.Add(solidGIF(f, 3, 2, 0, 1, 1))
	f.Add(solidGIF(f, 3, 2, 2, 1, 1, 1))
	f.Add([]byte("GIF89a\x01\x00\x01\x00\x87\x00\x00"))
	f.Add([]byte("GIF89a\x01\x00\x01\x00\x00\x00\x00\x21\xf9\x04"))
	f.Add([]byte("GIF89a\x01\x00\x01\x00\x00\x00\x00\x2c\x00\x00\x00\x00\xff\xff\xff\xff\x87"))
	half := color.NRGBA{G: 255, A: 128}
	f.Add(encodeAPNG(f, 0, nil,
		apngFrame{img: solidNRGBA(3, 2, half), num: 1, den: 100},
		apngFrame{img: solidNRGBA(2, 1, half), at: image.Pt(1, 1), num: 1, den: 100, dispose: 2, blend: 1},
		apngFrame{img: solidNRGBA(1, 2, half), num: 1, den: 100, dispose: 1}))
	f.Add(encodeAPNG(f, 2, solidNRGBA(3, 2, half),
		apngFrame{img: solidNRGBA(3, 2, half), num: 1}, apngFrame{img: solidNRGBA(1, 1, half), num: 1, blend: 1}))
	f.Add(encodeWebPAnim(f, 3, 2, 0,
		webpTestFrame{img: solidNRGBA(3, 2, half), delayMs: 20},
		webpTestFrame{img: solidNRGBA(2, 1, half), at: image.Pt(0, 0), delayMs: 20, disposeBg: true},
		webpTestFrame{img: solidNRGBA(2, 2, half), at: image.Pt(0, 0), delayMs: 20, noBlend: true}))
	f.Add([]byte("RIFF\x16\x00\x00\x00WEBPVP8X\x0a\x00\x00\x00\x02\x00\x00\x00\x02\x00\x00\x01\x00\x00"))
	f.Fuzz(func(t *testing.T, data []byte) {
		cfg, _, cfgErr := image.DecodeConfig(bytes.NewReader(data))
		if cfgErr == nil && cfg.Width*cfg.Height > largestFuzzImage {
			return
		}
		file := parseAnimation(data)
		if file == nil {
			return
		}
		if file.n > len(data) || file.size.X*file.size.Y > largestFuzzImage {
			t.Skip()
		}
		img, err := DecodeFrames(data)
		if err != nil {
			return
		}
		a, ok := img.(*Animation)
		if !ok {
			return
		}
		// Twice through and a frame more, or to its end.
		d := newFrameDecoder(a.file)
		for range 2*a.file.n + 1 {
			if _, _, ok := d.next(); !ok {
				break
			}
		}
	})
}

// playing is a window showing the GIF data in an AsyncImage, on a clock
// that only its Step moves, once the first frame is up: the AsyncImage,
// what plays it, and the frame that brought the first frame up.
func playing(t *testing.T, data []byte, wrap func(*AsyncImageWidget) ggui.Widget) (*ggui.WindowProbe, *AsyncImageWidget, *frameStream, ggui.WindowFrame) {
	t.Helper()
	p, a, fr := showing(t, data, wrap)
	for deadline := time.Now().Add(5 * time.Second); ; fr = p.Step(0) {
		if s := a.stream(); s != nil && s.frames() == 1 {
			settle(t, s)
			return p, a, s, fr
		}
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for the first frame")
		}
		time.Sleep(time.Millisecond)
	}
}

// showing is a window showing the GIF data in an AsyncImage, on a clock
// that only its Step moves, once the image has loaded.
func showing(t *testing.T, data []byte, wrap func(*AsyncImageWidget) ggui.Widget) (*ggui.WindowProbe, *AsyncImageWidget, ggui.WindowFrame) {
	t.Helper()
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	t.Cleanup(ggui.SetClock(func() time.Time { return now }))
	a := AsyncImage(t.Name()).Loader(func(context.Context, string) (image.Image, error) {
		return DecodeFrames(data)
	})
	a.cache = newImageCache(1 << 20)
	if wrap == nil {
		wrap = func(a *AsyncImageWidget) ggui.Widget { return a }
	}
	p := ggui.NewWindowProbe(func() ggui.Widget { return Column(wrap(a)) }, ggui.Sz(200, 120))
	t.Cleanup(func() {
		p.Close()
		a.hs.clear()
		a.cache.SetLimit(0)
	})
	fr := p.Step(0)
	for deadline := time.Now().Add(5 * time.Second); a.Status() != ggui.Ready; fr = p.Step(0) {
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for the image")
		}
		time.Sleep(time.Millisecond)
	}
	return p, a, fr
}

// settle waits until s has decoded the frame it shows next, so that the
// frame in which that is due finds it.
func settle(t *testing.T, s *frameStream) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); !s.settled(); time.Sleep(100 * time.Microsecond) {
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for a frame to be decoded")
		}
	}
}

func TestAsyncImagePlaysAnAnimatedGIF(t *testing.T) {
	ms := time.Millisecond
	p, a, s, fr := playing(t, solidGIF(t, 40, 20, 0, 10, 20, 30), nil)
	began := fr.At
	// Each frame is asked for when it is due and at no other time, and
	// after the last the first comes round again.
	for step, until := range []time.Duration{100 * ms, 300 * ms, 600 * ms, 700 * ms, 900 * ms} {
		// The first frame is the image as it was loaded; the others are
		// the stream's.
		if got := s.frames(); got != step+1 || (a.inner.frame == nil) != (step == 0) {
			t.Fatalf("step %d: %d frames shown, drawing %v, want %d", step, got, a.inner.frame, step+1)
		}
		if fr.Next || fr.Wake.Sub(began) != until {
			t.Fatalf("step %d: next %v, wake %v after the start, want a wake at %v", step, fr.Next, fr.Wake.Sub(began), until)
		}
		// A frame before then changes nothing.
		if mid := p.Step(10 * ms); s.frames() != step+1 || mid.Wake.Sub(began) != until {
			t.Fatalf("step %d: a frame 10ms on has shown %d and wakes at %v", step, s.frames(), mid.Wake.Sub(began))
		}
		settle(t, s)
		fr = p.Step(fr.Wake.Sub(fr.At) - 10*ms)
		// A frame that only the image's time asked for paints its box alone.
		if fr.Painted != ggui.FramePartial || len(fr.Damage) != 1 || fr.Damage[0].Size.W > 60 || fr.Damage[0].Size.H > 40 {
			t.Fatalf("step %d: painted %v over %v, want the image's box alone", step, fr.Painted, fr.Damage)
		}
	}
}

func TestAsyncImagePlaysAGIFAsOftenAsItSays(t *testing.T) {
	// A loop count of 1 plays it twice, and the last frame stays.
	p, _, s, fr := playing(t, solidGIF(t, 40, 20, 1, 10, 10), nil)
	steps := 0
	for ; !fr.Wake.IsZero() && steps < 10; steps++ {
		settle(t, s)
		fr = p.Step(fr.Wake.Sub(fr.At))
	}
	if steps != 3 || s.frames() != 4 {
		t.Fatalf("%d frames after the first showed %d in all, want one for each of the three changes", steps, s.frames())
	}
	if fr.Next || !fr.Wake.IsZero() {
		t.Fatalf("after its last play it still asks for frames: %+v", fr)
	}
	if frames := p.Idle(16*time.Millisecond, time.Second); len(frames) != 0 {
		t.Fatalf("%d frames were painted after the last, want none", len(frames))
	}
}

func TestAsyncImagePlaysTheSameOnAClockRunAhead(t *testing.T) {
	// Frames one after another at once, as a recording draws them, with
	// no time for a frame to be decoded in: each still comes up in the
	// frame it is due in, so that every run shows the same.
	p, _, s, _ := playing(t, solidGIF(t, 40, 20, 0, 10, 10, 10), nil)
	for step := 1; step <= 125; step++ { // two seconds, 16ms at a time
		p.Step(16 * time.Millisecond)
		if got, want := s.frames(), 1+step*16/100; got != want {
			t.Fatalf("%dms on: %d frames shown, want %d", step*16, got, want)
		}
	}
}

func TestAsyncImageBeginsWhenItComesIntoView(t *testing.T) {
	// A GIF that plays once, below what a scroll shows of its content.
	// Scrolling paints it each frame, out of view, for what it says of
	// itself: that is not to play it.
	offset := ggui.State(0.0)
	p, a, _ := showing(t, solidGIF(t, 40, 20, -1, 10, 10, 10), func(a *AsyncImageWidget) ggui.Widget {
		return Scroll(Column(EmptyBox().Size(10, 400), a, EmptyBox().Size(10, 400))).BindOffset(offset)
	})
	for i := 1; i <= 8; i++ {
		reactive.Set(offset, float64(10*i))
		if fr := p.Step(100 * time.Millisecond); fr.Painted != ggui.FrameWhole {
			t.Fatalf("scrolling to %d painted nothing", 10*i)
		}
	}
	s := a.stream()
	if s == nil {
		t.Fatal("the image has nothing to play it")
	}
	if got := s.frames(); got != 0 {
		t.Fatalf("out of view it showed %d frames, want it not begun", got)
	}

	// In view it begins, with its first frame, and plays to its last.
	reactive.Set(offset, 350)
	fr := p.Step(100 * time.Millisecond)
	if got := s.frames(); got != 1 {
		t.Fatalf("come into view it has shown %d frames, want the first", got)
	}
	for steps := 0; !fr.Wake.IsZero() && steps < 10; steps++ {
		settle(t, s)
		fr = p.Step(fr.Wake.Sub(fr.At))
	}
	if got := s.frames(); got != 3 {
		t.Fatalf("in view it showed %d frames, want all 3", got)
	}
}

func TestAsyncImageHoldsItsFrameWhileOutOfView(t *testing.T) {
	offset := ggui.State(0.0)
	p, _, s, _ := playing(t, solidGIF(t, 40, 20, 0, 10, 10, 10), func(a *AsyncImageWidget) ggui.Widget {
		return Scroll(Column(a, EmptyBox().Size(10, 800))).BindOffset(offset)
	})
	// Scrolled away, and painted there as the scroll goes on.
	for i := 1; i <= 8; i++ {
		reactive.Set(offset, float64(200+10*i))
		p.Step(100 * time.Millisecond)
	}
	if got := s.frames(); got != 1 {
		t.Fatalf("out of view it went on to frame %d, want it held at the first", got)
	}
	if frames := p.Idle(16*time.Millisecond, time.Second); len(frames) != 0 {
		t.Fatalf("out of view it had %d frames painted, want none", len(frames))
	}
	// Back in view it goes on.
	reactive.Set(offset, 0)
	fr := p.Step(100 * time.Millisecond)
	settle(t, s)
	if fr.Wake.IsZero() {
		t.Fatal("back in view it asks for no frame")
	}
	p.Step(fr.Wake.Sub(fr.At))
	if got := s.frames(); got < 2 {
		t.Fatalf("back in view it is at frame %d, want it gone on", got)
	}
}

func TestAsyncImageWithNoRoomAsksForNothing(t *testing.T) {
	// One that has begun and is then given no room, as in a pane that is
	// collapsed, has a next frame that is due and never comes up.
	size := ggui.State(ggui.Sz(40, 20))
	p, _, s, _ := playing(t, solidGIF(t, 40, 20, 0, 10, 10, 10), func(a *AsyncImageWidget) ggui.Widget {
		return ggui.Reactive(func() ggui.Widget {
			sz := reactive.Get(size)
			return Box(a).Size(sz.W, sz.H)
		})
	})
	for _, sz := range []ggui.Size{{}, ggui.Sz(0, 20), ggui.Sz(40, 0)} {
		reactive.Set(size, sz)
		p.Step(16 * time.Millisecond)
		if frames := p.Idle(16*time.Millisecond, time.Second); len(frames) != 0 {
			t.Fatalf("at %v it had %d frames painted, want none", sz, len(frames))
		}
	}
	// Given room again, it goes on.
	reactive.Set(size, ggui.Sz(40, 20))
	before := s.frames()
	p.Step(16 * time.Millisecond)
	if p.Idle(16*time.Millisecond, time.Second); s.frames() == before {
		t.Fatal("given room again it does not go on")
	}
}

func TestFrameStreamTellsAllWhoWaitForAFrame(t *testing.T) {
	t.Parallel()
	// Windows of tests that run side by side may show one GIF, and wait for
	// its last frame together: no other comes after it to wake them.
	img, err := DecodeFrames(solidGIF(t, 400, 400, -1, 10, 10))
	if err != nil {
		t.Fatal(err)
	}
	s := newFrameStream(img.(*Animation).file, imgcache.Key{})
	t.Cleanup(s.close)
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	s.at(now, true)
	const waiters = 4
	done := make(chan struct{}, waiters)
	for range waiters {
		go func() {
			s.at(now.Add(time.Second), true)
			done <- struct{}{}
		}()
	}
	for i := range waiters {
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatalf("%d of %d were told of the frame", i, waiters)
		}
	}
}

func TestAsyncImageRestsWithTheWindowsDecorativeMotion(t *testing.T) {
	rest := func(a *AsyncImageWidget) ggui.Widget {
		return ggui.WithEnv(func(e ggui.Env) ggui.Env { return e.With(ggui.DecorativePausedKey, true) }, a)
	}
	// One that plays for ever rests, and asks for nothing.
	p, a, _ := showing(t, solidGIF(t, 40, 20, 0, 10, 10, 10), rest)
	p.Step(100 * time.Millisecond)
	frames := p.Idle(16*time.Millisecond, time.Second)
	if s := a.stream(); s == nil || len(frames) != 0 || s.frames() != 0 {
		t.Fatalf("at rest %d frames were painted and %v has begun, want none", len(frames), s)
	}
}

func TestAsyncImagePlaysToItsEndWhileDecorativeMotionRests(t *testing.T) {
	// One that comes to an end is not decoration that goes on for ever.
	p, _, s, fr := playing(t, solidGIF(t, 40, 20, -1, 10, 10, 10), func(a *AsyncImageWidget) ggui.Widget {
		return ggui.WithEnv(func(e ggui.Env) ggui.Env { return e.With(ggui.DecorativePausedKey, true) }, a)
	})
	for steps := 0; !fr.Wake.IsZero() && steps < 10; steps++ {
		settle(t, s)
		fr = p.Step(fr.Wake.Sub(fr.At))
	}
	if got := s.frames(); got != 3 {
		t.Fatalf("it showed %d frames, want all 3", got)
	}
}

func TestAsyncImageGoesOnFromNowAfterATimeUnpainted(t *testing.T) {
	// Nothing painted for a second: the next frame comes up then, for its
	// own time, not the frames missed all at once.
	p, _, s, fr := playing(t, solidGIF(t, 40, 20, 0, 10, 10, 10), nil)
	for range 12 { // a window moves its clock 100ms a frame at most
		fr = p.Step(100 * time.Millisecond)
		settle(t, s)
	}
	if fr.Wake.Sub(fr.At) != 100*time.Millisecond {
		t.Fatalf("the frame shown gives way in %v, want its own 100ms", fr.Wake.Sub(fr.At))
	}
}

func TestAsyncImageStaysStillWhenAskedTo(t *testing.T) {
	data := solidGIF(t, 40, 20, 0, 10, 10)
	t.Run("reduced motion", func(t *testing.T) {
		p, a, fr := showing(t, data, func(a *AsyncImageWidget) ggui.Widget {
			return ggui.Provide(ggui.ReducedMotionKey, true, a)
		})
		if fr.Next || !fr.Wake.IsZero() || a.inner.frame != nil {
			t.Fatalf("under reduced motion: drawing %v, %+v", a.inner.frame, fr)
		}
		if frames := p.Idle(16*time.Millisecond, time.Second); len(frames) != 0 {
			t.Fatalf("%d frames were painted, want none", len(frames))
		}
	})
	t.Run("Animated", func(t *testing.T) {
		p, a, fr := showing(t, data, func(a *AsyncImageWidget) ggui.Widget { return a.Animated(false) })
		if fr.Next || !fr.Wake.IsZero() || a.inner.frame != nil {
			t.Fatalf("with Animated(false): drawing %v, %+v", a.inner.frame, fr)
		}
		if frames := p.Idle(16*time.Millisecond, time.Second); len(frames) != 0 {
			t.Fatalf("%d frames were painted, want none", len(frames))
		}
		// Told to play, it does.
		a.Animated(true)
		if fr = p.Step(0); fr.Wake.Sub(fr.At) != 100*time.Millisecond {
			t.Fatalf("playing: the next frame is due in %v, want 100ms", fr.Wake.Sub(fr.At))
		}
		settle(t, a.stream())
		if fr = p.Step(100 * time.Millisecond); a.inner.frame == nil || fr.Wake.Sub(fr.At) != 100*time.Millisecond {
			t.Fatalf("100ms on: drawing %v, the next frame due in %v, want its second frame for 100ms", a.inner.frame, fr.Wake.Sub(fr.At))
		}
		// And stopped, it is back on its first frame and asks for nothing.
		a.Animated(false)
		if fr = p.Step(0); a.inner.frame != nil || !fr.Wake.IsZero() {
			t.Fatalf("stopped: drawing %v, wake %v", a.inner.frame, fr.Wake)
		}
	})
}

func TestAsyncImageReducesTheFramesOfAGIFShownSmall(t *testing.T) {
	// 40x20 shown no larger than 10: the entry's image is 10x5, and so
	// are the frames, a quarter of their size on a side.
	p, a, s, fr := playing(t, solidGIF(t, 40, 20, 0, 10, 10), func(a *AsyncImageWidget) ggui.Widget { return a.MaxSize(10) })
	if s.n != 4 {
		t.Fatalf("frames are reduced by %d, want 4", s.n)
	}
	p.Step(fr.Wake.Sub(fr.At))
	if a.inner.frame == nil || a.inner.frame.Bounds().Size() != image.Pt(10, 5) {
		t.Fatalf("the second frame is %v, want a texture of 10x5", a.inner.frame)
	}
}

func TestAsyncImageLetsGoOfWhatPlayedIt(t *testing.T) {
	p, a, s, fr := playing(t, solidGIF(t, 40, 20, 0, 10, 10), nil)
	if p.Step(fr.Wake.Sub(fr.At)); a.inner.frame == nil {
		t.Fatal("its second frame is not drawn")
	}
	a.Src("")
	p.Step(0)
	s.mu.Lock()
	closed, tex := s.closed, s.tex
	s.mu.Unlock()
	if !closed || tex != nil {
		t.Fatalf("with nothing showing the image: closed %v, texture %v", closed, tex)
	}
}
