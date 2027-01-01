package widget

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io/fs"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ggstaxx/ggfx"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/inspect"
	"github.com/ironpark/ggui/internal/framestats"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/widget/internal/imgcache"
)

func TestImageLayoutKeepsAspect(t *testing.T) {
	t.Parallel()
	img := ggfx.NewImage(200, 100)
	cases := []struct {
		name string
		w    *ImageWidget
		c    ggui.Constraints
		want ggui.Size
	}{
		{"natural", Image(img), ggui.Loose(ggui.Sz(ggui.Unbounded, ggui.Unbounded)), ggui.Sz(200, 100)},
		{"shrinks to width", Image(img), ggui.Loose(ggui.Sz(100, ggui.Unbounded)), ggui.Sz(100, 50)},
		{"shrinks to height", Image(img), ggui.Loose(ggui.Sz(ggui.Unbounded, 25)), ggui.Sz(50, 25)},
		{"width follows", Image(img).Height(50), ggui.Loose(ggui.Sz(ggui.Unbounded, ggui.Unbounded)), ggui.Sz(100, 50)},
		{"height follows", Image(img).Width(50), ggui.Loose(ggui.Sz(ggui.Unbounded, ggui.Unbounded)), ggui.Sz(50, 25)},
		{"fixed", Image(img).Size(30, 30), ggui.Loose(ggui.Sz(ggui.Unbounded, ggui.Unbounded)), ggui.Sz(30, 30)},
	}
	for _, tc := range cases {
		if got := tc.w.Layout(tc.c, ggui.Env{}); got != tc.want {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
}

// encodedImages returns a tiny image in each format DecodeImage reads.
func encodedImages(t testing.TB) map[string][]byte {
	t.Helper()
	src := image.NewRGBA(image.Rect(0, 0, 3, 2))
	for i := range src.Pix {
		src.Pix[i] = byte(i * 17)
	}
	pal := image.NewPaletted(image.Rect(0, 0, 3, 2), color.Palette{color.Black, color.White})
	pal.SetColorIndex(1, 1, 1)
	var p, j, g bytes.Buffer
	if err := png.Encode(&p, src); err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(&j, src, nil); err != nil {
		t.Fatal(err)
	}
	if err := gif.Encode(&g, pal, nil); err != nil {
		t.Fatal(err)
	}
	return map[string][]byte{"png": p.Bytes(), "jpeg": j.Bytes(), "gif": g.Bytes()}
}

// largestFuzzImage bounds the pixels a fuzzed header may ask for: the
// standard decoders allocate what the header says before reading the
// data, so a few bytes could otherwise ask for gigabytes.
const largestFuzzImage = 1 << 20

func FuzzDecodeImage(f *testing.F) {
	for _, data := range encodedImages(f) {
		f.Add(data)
		f.Add(data[:len(data)/2])
	}
	f.Add([]byte{})
	f.Add([]byte("GIF89a"))
	f.Add([]byte("\x89PNG\r\n\x1a\n"))
	f.Add([]byte{0xff, 0xd8, 0xff})
	f.Add(emptyGIF)
	f.Fuzz(func(t *testing.T, data []byte) {
		cfg, _, cfgErr := image.DecodeConfig(bytes.NewReader(data))
		if cfgErr == nil && cfg.Width*cfg.Height > largestFuzzImage {
			return
		}
		want, _, stdErr := image.Decode(bytes.NewReader(data))
		if stdErr == nil && want.Bounds().Empty() {
			if _, err := DecodeImage(data); err == nil {
				t.Fatal("DecodeImage accepted an image with no pixels")
			}
			return
		}
		img, err := DecodeImage(data)
		if (err == nil) != (stdErr == nil) {
			t.Fatalf("DecodeImage error %v, but image.Decode error %v", err, stdErr)
		}
		if err != nil {
			if img != nil {
				t.Fatalf("DecodeImage returned an image with the error %v", err)
			}
			if !strings.HasPrefix(err.Error(), "ggui: decode image: ") {
				t.Fatalf("error %q does not say what failed", err)
			}
			return
		}
		if got, wantB := img.Bounds(), want.Bounds(); got.Dx() != wantB.Dx() || got.Dy() != wantB.Dy() {
			t.Fatalf("decoded image is %v, want the %v image.Decode reads", got, wantB)
		}
	})
}

// emptyGIF is a well-formed GIF whose one frame is 0x0: image.Decode
// accepts it as an image with no pixels.
var emptyGIF = []byte("GIF89a\x00\x00\x00\x00\x80\x00\x00\x00\x00\x00\xff\xff\xff" +
	"\x2c\x00\x00\x00\x00\x00\x00\x00\x00\x00\x02\x01\x2c\x00\x3b")

func TestDecodeImageRejectsAnEmptyImage(t *testing.T) {
	t.Parallel()
	if _, err := DecodeImage(emptyGIF); err == nil {
		t.Fatal("DecodeImage of a 0x0 GIF succeeded, want an error: there is nothing to draw")
	}
}

func TestDecodeImageReadsEveryRegisteredFormat(t *testing.T) {
	t.Parallel()
	for name, data := range encodedImages(t) {
		img, err := DecodeImage(data)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if b := img.Bounds(); b.Dx() != 3 || b.Dy() != 2 {
			t.Errorf("%s decoded to %v, want 3x2", name, b)
		}
	}
	_, err := DecodeImage([]byte("not an image"))
	if !errors.Is(err, image.ErrFormat) {
		t.Fatalf("DecodeImage of text = %v, want an error wrapping image.ErrFormat", err)
	}
}

func TestLoadImageFileReadsTheFileAndReportsWhatFailed(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "icon.png")
	if err := os.WriteFile(path, encodedImages(t)["png"], 0o600); err != nil {
		t.Fatal(err)
	}
	img, err := LoadImageFile(path)
	if err != nil || img.Bounds().Dx() != 3 {
		t.Fatalf("LoadImageFile = %v, %v; want the 3x2 image written", img, err)
	}
	if _, err := LoadImageFile(filepath.Join(dir, "missing.png")); !errors.Is(err, fs.ErrNotExist) || !strings.HasPrefix(err.Error(), "ggui: load image: ") {
		t.Fatalf("a missing file gave %v, want a load error wrapping fs.ErrNotExist", err)
	}
	junk := filepath.Join(dir, "junk.png")
	if err := os.WriteFile(junk, []byte("junk"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadImageFile(junk); err == nil || !strings.HasPrefix(err.Error(), "ggui: decode image: ") {
		t.Fatalf("a file that is not an image gave %v, want a decode error", err)
	}
}

// loosely lays w out loosely and records the size it asked for, which a
// probe's root, laid out tight, does not tell.
type loosely struct {
	widgetseal.Impl
	w    ggui.Widget
	size ggui.Size
}

func (m *loosely) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	m.size = ggui.MeasureWidget(m.w, c.Loosen(), env)
	return c.Constrain(m.size)
}
func (m *loosely) Paint(dst *ggui.Canvas, r ggui.Rect) { dst.Paint(m.w, ggui.Rct(r.Origin, m.size)) }

// measure is a probe around w and a function running a frame and returning
// w's size.
func measure(w ggui.Widget, size ggui.Size) (*ggui.Probe, func() ggui.Size) {
	m := &loosely{w: w}
	p := ggui.NewProbe(m, size)
	return p, func() ggui.Size { p.Frame(); return m.size }
}

// pumpUntil runs frames until done reports true, failing after a second.
func pumpUntil(t *testing.T, p *ggui.Probe, done func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !done() {
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for the image")
		}
		p.Frame()
		time.Sleep(time.Millisecond)
	}
	p.Frame()
}

// sized returns a loader of w×h images that counts its calls.
func sized(w, h int, calls *atomic.Int32) ImageLoader {
	return func(ctx context.Context, src string) (image.Image, error) {
		calls.Add(1)
		return image.NewRGBA(image.Rect(0, 0, w, h)), nil
	}
}

func TestAsyncImageDecodesOffTheUIThread(t *testing.T) {
	t.Parallel()
	ui := reactive.GoroutineID()
	release := make(chan struct{})
	var loaderGoroutine atomic.Int64
	a := AsyncImage(t.Name()).Loader(func(ctx context.Context, src string) (image.Image, error) {
		loaderGoroutine.Store(reactive.GoroutineID())
		<-release
		return image.NewRGBA(image.Rect(0, 0, 40, 20)), nil
	}).Placeholder(EmptyBox().Size(7, 7))
	a.cache = newImageCache(1 << 20)
	p, size := measure(a, ggui.Sz(300, 300))
	defer p.Close()
	if got := size(); got != ggui.Sz(7, 7) || a.Status() != ggui.Pending {
		t.Fatalf("before ready: size %v status %v, want the placeholder", got, a.Status())
	}
	close(release)
	pumpUntil(t, p, func() bool { return a.Status() == ggui.Ready })
	if got := size(); got != ggui.Sz(40, 20) {
		t.Fatalf("ready: size %v, want 40x20", got)
	}
	if id := loaderGoroutine.Load(); id == 0 || id == ui {
		t.Fatalf("loader ran on goroutine %d, the UI goroutine is %d", id, ui)
	}
}

func TestAsyncImageSameSrcDecodesOnce(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	cache := newImageCache(1 << 20)
	a := AsyncImage("same").Loader(sized(10, 10, &calls))
	b := AsyncImage("same").Loader(sized(10, 10, &calls))
	a.cache, b.cache = cache, cache
	p := ggui.NewProbe(Column(a, b), ggui.Sz(300, 300))
	defer p.Close()
	pumpUntil(t, p, func() bool { return a.Status() == ggui.Ready && b.Status() == ggui.Ready })
	if calls.Load() != 1 {
		t.Fatalf("loaded %d times, want once", calls.Load())
	}
	// A third, shown later at the same size, finds it ready.
	c := AsyncImage("same").Loader(sized(10, 10, &calls))
	c.cache = cache
	q := ggui.NewProbe(Column(c), ggui.Sz(300, 300))
	defer q.Close()
	q.Frame()
	if c.Status() != ggui.Ready || calls.Load() != 1 {
		t.Fatalf("a cached src: status %v after %d loads", c.Status(), calls.Load())
	}
}

func TestAsyncImageMaxSizeDownscales(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	a := AsyncImage(t.Name()).Loader(sized(400, 100, &calls)).MaxSize(80)
	a.cache = newImageCache(1 << 20)
	p, size := measure(a, ggui.Sz(300, 300))
	defer p.Close()
	pumpUntil(t, p, func() bool { return a.Status() == ggui.Ready })
	if got := size(); got != ggui.Sz(80, 20) {
		t.Fatalf("size %v, want 80x20", got)
	}
}

func TestAsyncImageSrcChangeCancelsStaleLoad(t *testing.T) {
	t.Parallel()
	cancelled := make(chan string, 4)
	loader := func(ctx context.Context, src string) (image.Image, error) {
		if src == "slow" {
			<-ctx.Done()
			cancelled <- src
			return nil, ctx.Err()
		}
		return image.NewRGBA(image.Rect(0, 0, 12, 34)), nil
	}
	src := ggui.State("slow")
	a := AsyncImage("").BindSrc(src).Loader(loader)
	a.cache = newImageCache(1 << 20)
	p, size := measure(a, ggui.Sz(300, 300))
	defer p.Close()
	p.Frame()
	reactive.Set(src, "fast")
	pumpUntil(t, p, func() bool { return a.Status() == ggui.Ready })
	select {
	case got := <-cancelled:
		if got != "slow" {
			t.Fatalf("cancelled %q", got)
		}
	case <-time.After(time.Second):
		t.Fatal("the stale load was not cancelled")
	}
	if got := size(); got != ggui.Sz(12, 34) {
		t.Fatalf("size %v, want the new image's", got)
	}
	if a.cache.Has(imgcache.Key{Src: "slow"}) {
		t.Fatal("the abandoned load is still cached")
	}
}

func TestAsyncImageErrorShowsFallback(t *testing.T) {
	t.Parallel()
	a := AsyncImage(t.Name()).Loader(func(context.Context, string) (image.Image, error) {
		return nil, errors.New("nope")
	}).Placeholder(EmptyBox().Size(5, 5)).Fallback(EmptyBox().Size(9, 3))
	a.cache = newImageCache(1 << 20)
	p, size := measure(a, ggui.Sz(300, 300))
	defer p.Close()
	pumpUntil(t, p, func() bool { return a.Status() == ggui.Failed })
	if got := size(); got != ggui.Sz(9, 3) || a.Err() == nil {
		t.Fatalf("failed: size %v err %v", got, a.Err())
	}
}

func TestAsyncImageReleasesWhenItsOwnerGoes(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	cache := newImageCache(0)
	var a *AsyncImageWidget
	p := ggui.ProbeBuilder(func() ggui.Widget {
		a = AsyncImage("x").Loader(sized(4, 4, &calls))
		a.cache = cache
		return a
	}, ggui.Sz(100, 100))
	p.Frame()
	pumpUntil(t, p, func() bool { return a.Status() == ggui.Ready })
	p.Close()
	if n := cache.Len(); n != 0 {
		t.Fatalf("%d entries left after the probe closed with a zero limit", n)
	}
}

func TestAsyncImageDefaultLoaderReadsFiles(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "x.png")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, image.NewRGBA(image.Rect(0, 0, 6, 3))); err != nil {
		t.Fatal(err)
	}
	f.Close()
	a := AsyncImage(path)
	a.cache = newImageCache(1 << 20)
	p, size := measure(a, ggui.Sz(100, 100))
	defer p.Close()
	pumpUntil(t, p, func() bool { return a.Status() != ggui.Pending })
	if got := size(); a.Status() != ggui.Ready || got != ggui.Sz(6, 3) {
		t.Fatalf("status %v size %v err %v", a.Status(), got, a.Err())
	}
}

func TestImageBucket(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		n     float64
		cover bool
		want  int
	}{
		{0, false, 64}, // a box with no room still has a floor
		{0, true, 0},   // but a side asking nothing of a cover asks nothing
		{1, false, 64},
		{64, false, 64},
		{64.5, false, 128},
		{400, false, 512},
		{512, true, 512},
		{513, true, 1024},
		{math.Inf(1), false, 0}, // unbounded
		{1 << 15, false, 0},     // past the largest bucket: its own size
	} {
		if got := bucket(tt.n, tt.cover); got != tt.want {
			t.Errorf("bucket(%v, cover %v) = %d, want %d", tt.n, tt.cover, got, tt.want)
		}
	}
}

func TestImageGrownKey(t *testing.T) {
	t.Parallel()
	k := func(w, h int, cover bool) imgcache.Key { return imgcache.Key{Src: "x", W: w, H: h, Cover: cover} }
	for _, tt := range []struct {
		name            string
		cur, want, then imgcache.Key
	}{
		{"same", k(512, 512, false), k(512, 512, false), k(512, 512, false)},
		{"a little smaller", k(512, 512, false), k(256, 256, false), k(512, 512, false)},
		{"smaller on one side only", k(512, 512, false), k(64, 512, false), k(512, 512, false)},
		{"a quarter on every side", k(512, 512, false), k(128, 128, false), k(128, 128, false)},
		{"larger", k(512, 512, false), k(1024, 1024, false), k(1024, 1024, false)},
		{"larger on one side keeps the other", k(512, 512, false), k(1024, 128, false), k(1024, 512, false)},
		{"unbounded", k(512, 512, false), k(512, 0, false), k(512, 0, false)},
		{"unbounded holds any", k(0, 0, false), k(0, 1024, false), k(0, 0, false)},
		{"unbounded to a small box", k(0, 0, false), k(64, 64, false), k(64, 64, false)},
		{"covering more", k(512, 0, true), k(512, 1024, true), k(512, 1024, true)},
		{"covering less", k(512, 512, true), k(256, 0, true), k(512, 512, true)},
		{"another fit", k(512, 512, false), k(512, 512, true), k(512, 512, true)},
		{"another src", k(512, 512, false), imgcache.Key{Src: "y", W: 64, H: 64}, imgcache.Key{Src: "y", W: 64, H: 64}},
	} {
		if got := grownKey(tt.cur, tt.want); got != tt.then {
			t.Errorf("%s: grownKey(%v, %v) = %v, want %v", tt.name, tt.cur, tt.want, got, tt.then)
		}
	}
}

// photo loads a w×h image as a JPEG decoder gives it, counting the loads;
// a load after the first waits for gate, when it is not nil.
func photo(w, h int, calls *atomic.Int32, gate chan struct{}) ImageLoader {
	return func(ctx context.Context, src string) (image.Image, error) {
		if calls.Add(1) > 1 && gate != nil {
			select {
			case <-gate:
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
		return image.NewYCbCr(image.Rect(0, 0, w, h), image.YCbCrSubsampleRatio420), nil
	}
}

// texSize is the size of the texture a shows.
func texSize(a *AsyncImageWidget) image.Point {
	if a.inner.img == nil {
		return image.Point{}
	}
	return a.inner.img.Bounds().Size()
}

// hiDPI is a probe of a on a canvas of two device pixels per logical one.
func hiDPI(a ggui.Widget, size ggui.Size) (*ggui.Probe, func() ggui.Size) {
	p, measure := measure(a, size)
	p.SetScale(2)
	return p, measure
}

func TestAsyncImageDecodesForItsDisplay(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name string
		fit  ggui.ImageFit
		tex  image.Point
	}{
		// 50×50 at 2× is 100 device pixels, rounded up to 128.
		{"contain", ggui.FitContain, image.Pt(128, 96)},
		{"cover", ggui.FitCover, image.Pt(171, 128)},
		{"fill", ggui.FitFill, image.Pt(171, 128)},
		{"none", ggui.FitNone, image.Pt(1000, 750)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var calls atomic.Int32
			a := AsyncImage(t.Name()).Loader(photo(1000, 750, &calls, nil)).Size(50, 50).Fit(tt.fit)
			a.cache = newImageCache(1 << 30)
			p, size := hiDPI(a, ggui.Sz(300, 300))
			defer p.Close()
			pumpUntil(t, p, func() bool { return a.Status() == ggui.Ready })
			if got := texSize(a); got != tt.tex {
				t.Errorf("texture %v, want %v", got, tt.tex)
			}
			if got := size(); got != ggui.Sz(50, 50) {
				t.Errorf("size %v, want 50x50", got)
			}
			if calls.Load() != 1 {
				t.Errorf("%d loads, want 1: the first frame knew the size", calls.Load())
			}
		})
	}
}

// An image with no Size lays out at its own size, shrunk to fit, whatever
// size its texture was decoded at.
func TestAsyncImageUnsizedLaysOutAsTheImage(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	a := AsyncImage(t.Name()).Loader(photo(1000, 750, &calls, nil))
	a.cache = newImageCache(1 << 30)
	p, size := hiDPI(a, ggui.Sz(100, 100))
	defer p.Close()
	pumpUntil(t, p, func() bool { return a.Status() == ggui.Ready })
	if got := size(); got != ggui.Sz(100, 75) {
		t.Errorf("size %v, want 100x75", got)
	}
	if got := texSize(a); got != image.Pt(256, 192) { // 200 device pixels, rounded up
		t.Errorf("texture %v, want 256x192", got)
	}
}

func TestAsyncImageResizes(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	gate := make(chan struct{})
	a := AsyncImage(t.Name()).Loader(photo(1000, 750, &calls, gate)).Size(50, 50)
	a.cache = newImageCache(1 << 30)
	p, size := hiDPI(a, ggui.Sz(1000, 1000))
	defer p.Close()
	pumpUntil(t, p, func() bool { return a.Status() == ggui.Ready })
	first := a.inner.img

	// A little larger fits the bucket it has.
	a.Size(60, 60)
	for range 3 {
		size()
	}
	if calls.Load() != 1 || a.inner.img != first {
		t.Fatalf("grown a little: %d loads, texture %v", calls.Load(), texSize(a))
	}

	// Past it, a larger copy loads while the one it has stays on screen.
	a.Size(100, 100)
	pumpUntil(t, p, func() bool { return calls.Load() == 2 })
	if a.Status() != ggui.Ready || a.inner.img != first {
		t.Fatalf("while the larger loads: status %v, texture %v, want the first shown", a.Status(), texSize(a))
	}
	if got := size(); got != ggui.Sz(100, 100) {
		t.Fatalf("size %v, want 100x100", got)
	}
	close(gate)
	pumpUntil(t, p, func() bool { return a.inner.img != first })
	if got := texSize(a); got != image.Pt(256, 192) {
		t.Fatalf("texture %v, want 256x192", got)
	}

	// Smaller again keeps what it has.
	a.Size(50, 50)
	for range 3 {
		size()
	}
	if calls.Load() != 2 || texSize(a) != image.Pt(256, 192) {
		t.Fatalf("shrunk: %d loads, texture %v", calls.Load(), texSize(a))
	}
}

func TestAsyncImageMaxSizeAndFullResolutionAreKept(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	a := AsyncImage(t.Name()).Loader(photo(1000, 750, &calls, nil)).Size(200, 200).MaxSize(100)
	a.cache = newImageCache(1 << 30)
	p, _ := hiDPI(a, ggui.Sz(1000, 1000))
	defer p.Close()
	pumpUntil(t, p, func() bool { return a.Status() == ggui.Ready })
	if got := texSize(a); got != image.Pt(100, 75) {
		t.Fatalf("MaxSize 100: texture %v", got)
	}
	a.FullResolution()
	pumpUntil(t, p, func() bool { return texSize(a) != image.Pt(100, 75) })
	if got := texSize(a); got != image.Pt(1000, 750) {
		t.Fatalf("FullResolution: texture %v", got)
	}
	if calls.Load() != 2 {
		t.Fatalf("%d loads, want 2", calls.Load())
	}
}

// A widget showing a src the cache has at another size shows that copy at
// once, while its own loads.
func TestAsyncImageShowsAnotherSizeWhileItsOwnLoads(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	gate := make(chan struct{})
	cache := newImageCache(1 << 30)
	a := AsyncImage("photo").Loader(photo(1000, 750, &calls, gate)).Size(50, 50)
	a.cache = cache
	p, _ := hiDPI(a, ggui.Sz(1000, 1000))
	defer p.Close()
	pumpUntil(t, p, func() bool { return a.Status() == ggui.Ready })

	b := AsyncImage("photo").Loader(photo(1000, 750, &calls, gate)).Size(200, 200)
	b.cache = cache
	q, _ := hiDPI(b, ggui.Sz(1000, 1000))
	defer q.Close()
	q.Frame()
	if b.Status() != ggui.Ready || b.inner.img != a.inner.img {
		t.Fatalf("status %v, want the small copy shown", b.Status())
	}
	close(gate)
	pumpUntil(t, q, func() bool { return texSize(b) == image.Pt(512, 384) })
	if calls.Load() != 2 {
		t.Fatalf("%d loads, want 2", calls.Load())
	}
}

// The pixels reaching the UI thread are RGBA already: a JPEG's YCbCr was
// converted on the loader's goroutine.
func TestAsyncImageUploadsRGBA(t *testing.T) {
	t.Parallel()
	ui := reactive.GoroutineID()
	type upload struct {
		img image.Image
		gid int64
	}
	uploads := make(chan upload, 4)
	var calls atomic.Int32
	a := AsyncImage(t.Name()).Loader(photo(300, 200, &calls, nil))
	a.cache = imgcache.New(1<<20, func(img image.Image) (*ggfx.Image, int64) {
		uploads <- upload{img, reactive.GoroutineID()}
		return uploadImage(img)
	}, freeImage)
	p, _ := measure(a, ggui.Sz(1000, 1000))
	defer p.Close()
	pumpUntil(t, p, func() bool { return a.Status() == ggui.Ready })
	u := <-uploads
	if u.gid != ui {
		t.Fatalf("uploaded on goroutine %d, the UI goroutine is %d", u.gid, ui)
	}
	if _, ok := u.img.(*image.RGBA); !ok {
		t.Fatalf("upload was given %T, want *image.RGBA", u.img)
	}
}

// imageTextureGauge runs a top-level test alone in a new process. Even
// without t.Parallel, earlier tests' cleanups could change the gauge at
// any time. Only the child gets a counter, scoped to its own uploads.
func imageTextureGauge(t *testing.T) func() int64 {
	t.Helper()
	const marker = "GGUI_TEST_IMAGE_TEXTURES"
	if os.Getenv(marker) != t.Name() {
		cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^"+t.Name()+"$")
		cmd.Env = append(os.Environ(), marker+"="+t.Name())
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated image accounting: %v\n%s", err, out)
		}
		return nil
	}
	before := framestats.ReadTextures().Images
	return func() int64 {
		t.Helper()
		got := framestats.ReadTextures().Images
		if public := inspect.ReadTextureBytes().Images; public != got {
			t.Fatalf("inspect reports %d image bytes, framestats reports %d", public, got)
		}
		return got - before
	}
}

func TestImageTexturesAreCounted(t *testing.T) {
	gauge := imageTextureGauge(t)
	if gauge == nil {
		return
	}
	img, n := uploadImage(image.NewRGBA(image.Rect(0, 0, 30, 20)))
	if got := gauge(); got != 30*20*4 || n != got {
		t.Fatalf("uploaded: gauge %+d, cost %d, want 2400", got, n)
	}
	freeImage(img)
	if got := gauge(); got != 0 {
		t.Fatalf("freed: gauge %+d, want 0", got)
	}
}

// Uploading a decoded photo: what the UI thread does once the cache has
// made it RGBA, against what it did with the JPEG's own pixels.
func BenchmarkUploadImage(b *testing.B) {
	ycc := image.NewYCbCr(image.Rect(0, 0, 1024, 768), image.YCbCrSubsampleRatio420)
	for _, bb := range []struct {
		name string
		img  image.Image
	}{{"RGBA", imgcache.RGBA(ycc)}, {"YCbCr", ycc}} {
		b.Run(bb.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				img, _ := uploadImage(bb.img)
				freeImage(img)
			}
		})
	}
}

// gated is a loader of a w by h image for "first" and of one twice as large for any
// other src, which waits for gate, fails with err when it is set, and
// counts the loads of each src.
func gated(w, h int, gate chan struct{}, err error, calls *sync.Map) ImageLoader {
	return func(ctx context.Context, src string) (image.Image, error) {
		n, _ := calls.LoadOrStore(src, new(atomic.Int32))
		n.(*atomic.Int32).Add(1)
		if src == "first" {
			return image.NewRGBA(image.Rect(0, 0, w, h)), nil
		}
		select {
		case <-gate:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		if err != nil {
			return nil, err
		}
		return image.NewRGBA(image.Rect(0, 0, 2*w, 2*h)), nil
	}
}

func loads(calls *sync.Map, src string) int32 {
	n, ok := calls.Load(src)
	if !ok {
		return 0
	}
	return n.(*atomic.Int32).Load()
}

// With KeepPrevious the image of the src before stays on screen while a
// new src loads, whether the image is decoded for its display or at a
// fixed size, and the new src is loaded once however many frames pass.
func TestAsyncImageKeepPreviousShowsTheOldImageUntilTheNewIsReady(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name  string
		setup func(*AsyncImageWidget)
	}{
		{"display", func(*AsyncImageWidget) {}},
		{"full resolution", func(a *AsyncImageWidget) { a.FullResolution() }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var calls sync.Map
			gate := make(chan struct{})
			src := ggui.State("first")
			a := AsyncImage("").BindSrc(src).Loader(gated(40, 20, gate, nil, &calls)).
				KeepPrevious().Placeholder(EmptyBox().Size(7, 7))
			tt.setup(a)
			a.cache = newImageCache(1 << 20)
			p, size := measure(a, ggui.Sz(300, 300))
			defer p.Close()
			pumpUntil(t, p, func() bool { return a.Status() == ggui.Ready })
			old := a.inner.img

			p.Set(src, "second")
			for range 5 {
				if got := size(); got != ggui.Sz(40, 20) || a.Status() != ggui.Ready || a.inner.img != old {
					t.Fatalf("while loading: size %v status %v, want the first image kept", got, a.Status())
				}
				time.Sleep(time.Millisecond)
			}
			close(gate)
			pumpUntil(t, p, func() bool { return a.inner.img != old })
			if got := size(); got != ggui.Sz(80, 40) || a.Status() != ggui.Ready {
				t.Fatalf("loaded: size %v status %v, want the second image", got, a.Status())
			}
			if n := loads(&calls, "second"); n != 1 {
				t.Fatalf("the new src was loaded %d times, want once", n)
			}
		})
	}
}

// Without KeepPrevious a new src shows the placeholder while it loads.
func TestAsyncImageSrcChangeShowsThePlaceholder(t *testing.T) {
	t.Parallel()
	var calls sync.Map
	gate := make(chan struct{})
	defer close(gate)
	src := ggui.State("first")
	a := AsyncImage("").BindSrc(src).Loader(gated(40, 20, gate, nil, &calls)).Placeholder(EmptyBox().Size(7, 7))
	a.cache = newImageCache(1 << 20)
	p, size := measure(a, ggui.Sz(300, 300))
	defer p.Close()
	pumpUntil(t, p, func() bool { return a.Status() == ggui.Ready })
	p.Set(src, "second")
	if got := size(); got != ggui.Sz(7, 7) || a.Status() != ggui.Pending {
		t.Fatalf("while loading: size %v status %v, want the placeholder", got, a.Status())
	}
}

// A new src that fails takes the place of the image kept for it.
func TestAsyncImageKeepPreviousShowsAFailure(t *testing.T) {
	t.Parallel()
	var calls sync.Map
	gate := make(chan struct{})
	src := ggui.State("first")
	a := AsyncImage("").BindSrc(src).Loader(gated(40, 20, gate, errors.New("nope"), &calls)).
		KeepPrevious().Fallback(EmptyBox().Size(9, 3))
	a.cache = newImageCache(1 << 20)
	p, size := measure(a, ggui.Sz(300, 300))
	defer p.Close()
	pumpUntil(t, p, func() bool { return a.Status() == ggui.Ready })
	p.Set(src, "second")
	if got := size(); got != ggui.Sz(40, 20) {
		t.Fatalf("while loading: size %v, want the first image kept", got)
	}
	close(gate)
	pumpUntil(t, p, func() bool { return a.Status() == ggui.Failed })
	if got := size(); got != ggui.Sz(9, 3) || a.Err() == nil {
		t.Fatalf("failed: size %v err %v, want the fallback", got, a.Err())
	}
}

// Going back to the src shown while another loads behind it drops that
// load, and the image never changes.
func TestAsyncImageKeepPreviousGoesBackToTheSrcShown(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name  string
		setup func(*AsyncImageWidget)
	}{
		{"display", func(*AsyncImageWidget) {}},
		{"full resolution", func(a *AsyncImageWidget) { a.FullResolution() }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var calls sync.Map
			gate := make(chan struct{})
			src := ggui.State("first")
			a := AsyncImage("").BindSrc(src).Loader(gated(40, 20, gate, nil, &calls)).KeepPrevious()
			tt.setup(a)
			a.cache = newImageCache(1 << 20)
			p, size := measure(a, ggui.Sz(300, 300))
			defer p.Close()
			pumpUntil(t, p, func() bool { return a.Status() == ggui.Ready })
			old := a.inner.img
			p.Set(src, "second")
			p.Frame()
			p.Set(src, "first")
			p.Frame()
			close(gate)
			for range 20 {
				if got := size(); got != ggui.Sz(40, 20) || a.inner.img != old {
					t.Fatalf("size %v, want the first image still", got)
				}
				time.Sleep(time.Millisecond)
			}
			if a.hs.nextKey != (imgcache.Key{}) {
				t.Fatalf("still holding %v behind the image", a.hs.nextKey)
			}
			if n := loads(&calls, "first"); n != 1 {
				t.Fatalf("the src shown was loaded %d times, want once", n)
			}
		})
	}
}
