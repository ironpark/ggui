package render

import (
	"image"
	"testing"
)

// fakeTex stands in for a GPU image.
type fakeTex struct {
	b     image.Rectangle
	freed bool
}

func (t *fakeTex) Bounds() image.Rectangle { return t.b }
func (t *fakeTex) SetOrigin(pt image.Point) {
	t.b = t.b.Sub(t.b.Min).Add(pt)
}
func (t *fakeTex) Deallocate() { t.freed = true }

func allocFake(b image.Rectangle) *fakeTex { return &fakeTex{b: b} }

var window = image.Rect(0, 0, 1000, 800)

func TestLayerPoolReusesWhatHoldsTheArea(t *testing.T) {
	var p LayerPool[*fakeTex]
	a := p.Borrow(window, image.Rect(10, 10, 50, 40), allocFake)
	if a.b.Size() != image.Pt(64, 64) || a.b.Min != image.Pt(10, 10) {
		t.Fatalf("bounds %v, want 64x64 at (10,10)", a.b)
	}
	p.Return()
	// Siblings at one depth share the same texture at different screen coordinates via SetOrigin.
	if b := p.Borrow(window, image.Rect(520, 320, 580, 380), allocFake); b != a || b.b != image.Rect(520, 320, 584, 384) {
		t.Fatalf("distant sibling: same=%v bounds=%v, want same texture moved to (520,320)", b == a, b.b)
	}
	p.Return()
	// Scrolling a card across many partial frames allocates only one texture.
	for y := 0; y < 700; y += 37 {
		if got := p.Borrow(window, image.Rect(20, y, 60, y+30), allocFake); got != a {
			t.Fatalf("scroll y=%d allocated a new texture", y)
		}
		p.Return()
		p.EndPartialFrame()
	}
	// A nested layer takes the next depth.
	p.Borrow(window, image.Rect(0, 0, 10, 10), allocFake)
	if n := p.Borrow(window, image.Rect(0, 0, 10, 10), allocFake); n == a || p.Depth() != 2 {
		t.Fatalf("nested: same image %v, depth %d", n == a, p.Depth())
	}
	p.Return()
	p.Return()
	if p.Depth() != 0 || p.Len() != 2 {
		t.Fatalf("depth %d, %d images; want 0 and 2", p.Depth(), p.Len())
	}
}

// A larger area's image replaces the ones it holds; an empty area is the
// whole window.
func TestLayerPoolGrowsAndReplaces(t *testing.T) {
	var p LayerPool[*fakeTex]
	small := p.Borrow(window, image.Rect(0, 0, 10, 10), allocFake)
	p.Return()
	big := p.Borrow(window, image.Rectangle{}, allocFake)
	p.Return()
	if big.b != window || !small.freed || p.Len() != 1 {
		t.Fatalf("whole window: bounds %v, small freed %v, %d kept", big.b, small.freed, p.Len())
	}
	// Incomparable shapes (wide-short vs narrow-tall) coexist without merging into whole.
	p.FreeAll()
	wide := p.Borrow(window, image.Rect(0, 0, 800, 40), allocFake)
	p.Return()
	tall := p.Borrow(window, image.Rect(0, 0, 40, 600), allocFake)
	p.Return()
	if wide == tall || wide.freed || tall.freed || p.Len() != 2 {
		t.Fatalf("pareto pair: same=%v wideFreed=%v tallFreed=%v len=%d", wide == tall, wide.freed, tall.freed, p.Len())
	}
	// A layer dominating both replaces both.
	both := p.Borrow(window, image.Rect(0, 0, 800, 600), allocFake)
	p.Return()
	if !wide.freed || !tall.freed || p.Len() != 1 || both.b.Size() != image.Pt(832, 640) {
		t.Fatalf("dominating replace: wide=%v tall=%v len=%d size=%v", wide.freed, tall.freed, p.Len(), both.b.Size())
	}
}

func TestLayerPoolEndFrameFreesWhatWasNotTaken(t *testing.T) {
	var p LayerPool[*fakeTex]
	wide := p.Borrow(window, image.Rect(0, 0, 400, 40), allocFake)
	p.Return()
	tall := p.Borrow(window, image.Rect(500, 0, 540, 400), allocFake)
	deep := p.Borrow(window, image.Rect(500, 0, 510, 10), allocFake)
	p.Return()
	p.Return()
	p.EndFrame()
	if wide.freed || tall.freed || deep.freed || p.Len() != 3 {
		t.Fatal("an image taken this frame was freed")
	}
	// The next frame takes only wide, at depth 0.
	p.Borrow(window, image.Rect(0, 0, 400, 40), allocFake)
	p.Return()
	p.EndFrame()
	if wide.freed || !tall.freed || !deep.freed || p.Len() != 1 {
		t.Fatalf("wide freed %v, tall freed %v, deep freed %v, %d kept", wide.freed, tall.freed, deep.freed, p.Len())
	}
	p.FreeAll()
	if !wide.freed || p.Len() != 0 {
		t.Fatal("FreeAll kept an image")
	}
}

func TestLayerPoolEndPartialFrameKeepsShortBurstThenExpires(t *testing.T) {
	var p LayerPool[*fakeTex]
	wide := p.Borrow(window, image.Rect(0, 0, 400, 40), allocFake)
	p.Return()
	tall := p.Borrow(window, image.Rect(500, 0, 540, 400), allocFake)
	p.Return()
	p.EndFrame()

	// Partial frames touching only wide keep tall pooled for LayerShrink-1 frames.
	for range LayerShrink - 1 {
		p.Borrow(window, image.Rect(0, 0, 400, 40), allocFake)
		p.Return()
		p.EndPartialFrame()
	}
	if wide.freed || tall.freed || p.Len() != 2 {
		t.Fatalf("partial burst freed too soon: wide=%v tall=%v len=%d", wide.freed, tall.freed, p.Len())
	}
	// On the LayerShrink-th unused partial frame, tall is expired.
	p.Borrow(window, image.Rect(0, 0, 400, 40), allocFake)
	p.Return()
	p.EndPartialFrame()
	if wide.freed || !tall.freed || p.Len() != 1 {
		t.Fatalf("partial expiry: wide=%v tall=%v len=%d, want wide kept and tall freed", wide.freed, tall.freed, p.Len())
	}

	// An oversized layer borrowed only for a tiny spinner during partial frames
	// also shrinks after LayerShrink frames and frees the oversized texture.
	p.FreeAll()
	whole := p.Borrow(window, image.Rectangle{}, allocFake)
	p.Return()
	p.EndFrame()
	spinner := image.Rect(100, 100, 120, 120)
	for range LayerShrink - 1 {
		if got := p.Borrow(window, spinner, allocFake); got != whole {
			t.Fatal("oversized image let go too soon during partial frames")
		}
		p.Return()
		p.EndPartialFrame()
	}
	small := p.Borrow(window, spinner, allocFake)
	p.Return()
	p.EndPartialFrame()
	if small == whole || !whole.freed || p.Len() != 1 || small.b.Size() != image.Pt(64, 64) {
		t.Fatalf("partial shrink: same=%v wholeFreed=%v len=%d size=%v", small == whole, whole.freed, p.Len(), small.b.Size())
	}
	p.FreeAll()
}

// A frame as a window with a few panes draws it: at depth 0 a layer for
// each pane's tab bar, one with a nested blur, all reused from the frame
// before.
func BenchmarkLayerPoolFrame(b *testing.B) {
	var p LayerPool[*fakeTex]
	areas := []image.Rectangle{
		image.Rect(0, 0, 400, 60), image.Rect(400, 0, 800, 60),
		image.Rect(0, 400, 400, 460), image.Rect(400, 400, 800, 460),
	}
	frame := func() {
		for i, a := range areas {
			p.Borrow(window, a, allocFake)
			if i == 1 {
				p.Borrow(window, a, allocFake)
				p.Return()
			}
			p.Return()
		}
		p.EndFrame()
	}
	frame()
	b.ReportAllocs()
	for b.Loop() {
		frame()
	}
}

// The gauge is told every image made and freed: what it holds is the bytes
// of the images kept, nothing once all are freed.
func TestLayerPoolGaugeBalances(t *testing.T) {
	var p LayerPool[*fakeTex]
	var gauge int64
	p.Gauge = func(_ *fakeTex, b int64) { gauge += b }
	kept := func() int64 {
		var n int64
		for _, pool := range p.depths {
			for _, l := range pool {
				n += textureBytes(l.img)
			}
		}
		return n
	}
	check := func(when string) {
		t.Helper()
		if k := kept(); gauge != k {
			t.Fatalf("%s: gauge %d, images kept %d bytes", when, gauge, k)
		}
	}
	p.Borrow(window, image.Rect(0, 0, 10, 10), allocFake)
	p.Borrow(window, image.Rect(0, 0, 100, 100), allocFake)
	p.Return()
	p.Return()
	check("nested")
	if gauge == 0 {
		t.Fatal("the gauge counted nothing")
	}
	p.Borrow(window, image.Rectangle{}, allocFake) // replaces the small one
	p.Return()
	check("replaced")
	p.EndFrame()
	check("frame end")
	p.EndFrame() // nothing taken: all freed
	check("idle frame")
	p.Borrow(window, image.Rect(0, 0, 300, 300), allocFake)
	p.Return()
	p.FreeAll()
	if gauge != 0 {
		t.Fatalf("after FreeAll the gauge holds %d", gauge)
	}
}

// An image taken only for areas far smaller than it, frame after frame, is
// let go for one of their size; one taken again for an area as large stays.
func TestLayerPoolShrinksWhatOnlySmallAreasTake(t *testing.T) {
	var p LayerPool[*fakeTex]
	whole := p.Borrow(window, image.Rectangle{}, allocFake)
	p.Return()
	p.EndFrame()
	spinner := image.Rect(100, 100, 120, 120)
	for range LayerShrink - 1 {
		if got := p.Borrow(window, spinner, allocFake); got != whole {
			t.Fatal("the whole window's image was let go too soon")
		}
		p.Return()
		p.EndFrame()
	}
	small := p.Borrow(window, spinner, allocFake)
	p.Return()
	p.EndFrame()
	if small == whole || small.b != image.Rect(100, 100, 164, 164) {
		t.Fatalf("after %d frames: bounds %v; want a 64x64 image at (100,100)", LayerShrink, small.b)
	}
	if !whole.freed || p.Len() != 1 {
		t.Fatalf("the whole window's image: freed %v, %d kept; want freed, 1", whole.freed, p.Len())
	}

	// Needed now and then, it stays.
	p.FreeAll()
	whole = p.Borrow(window, image.Rectangle{}, allocFake)
	p.Return()
	p.EndFrame()
	for f := range 3 * LayerShrink {
		area := spinner
		if f%(LayerShrink/2) == 0 {
			area = image.Rectangle{}
		}
		if got := p.Borrow(window, area, allocFake); got != whole {
			t.Fatalf("frame %d: the whole window's image was let go though needed every %d frames", f, LayerShrink/2)
		}
		p.Return()
		p.EndFrame()
	}
}

func TestLayerPoolBorrowAllocPanicDoesNotDoubleFreeOrLeakDepth(t *testing.T) {
	var p LayerPool[*fakeTex]
	var gauge int64
	p.Gauge = func(_ *fakeTex, b int64) { gauge += b }

	small := p.Borrow(window, image.Rect(0, 0, 10, 10), allocFake)
	p.Return()

	var recovered any
	func() {
		defer func() { recovered = recover() }()
		p.Borrow(window, image.Rectangle{}, func(image.Rectangle) *fakeTex {
			panic("oom")
		})
	}()
	if recovered != "oom" {
		t.Fatalf("recovered = %v, want oom", recovered)
	}
	if !small.freed {
		t.Fatal("replaced small layer was not freed")
	}
	if p.Depth() != 0 || p.Len() != 0 || gauge != 0 {
		t.Fatalf("after alloc panic: depth=%d len=%d gauge=%d, want 0 0 0", p.Depth(), p.Len(), gauge)
	}
	// EndFrame and FreeAll must not double-free small or decrement gauge below 0.
	p.EndFrame()
	p.FreeAll()
	if gauge != 0 {
		t.Fatalf("after cleanup gauge = %d, want 0", gauge)
	}
}
