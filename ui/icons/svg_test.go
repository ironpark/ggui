package icons

import (
	"image"
	"image/color"
	"math"
	"runtime"
	"testing"
	"time"
	"weak"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/inspect"
	"github.com/ironpark/ggui/ui/theme"
)

func TestSVGCurrentColorAndViewBox(t *testing.T) {
	t.Parallel()
	a, err := Parse([]byte(`<svg viewBox="10 20 20 10" xmlns="http://www.w3.org/2000/svg"><rect x="10" y="20" width="20" height="10" fill="currentColor"/></svg>`))
	if err != nil {
		t.Fatal(err)
	}
	img := a.rasterize(40)
	if got := img.RGBAAt(20, 20); got.A != 255 || got.R != 255 {
		t.Fatalf("center coverage %v", got)
	}
	if img.RGBAAt(20, 2).A != 0 || img.RGBAAt(20, 37).A != 0 {
		t.Fatal("non-square SVG was stretched or viewBox origin ignored")
	}
	for _, source := range []string{`<svg>`, `<svg viewBox="0 0 0 24"/>`, `<svg viewBox="0 0 -24 24"/>`} {
		if _, err := Parse([]byte(source)); err == nil {
			t.Fatalf("invalid SVG accepted: %s", source)
		}
	}
}
func TestSetResolutionPrecedenceAndFallback(t *testing.T) {
	t.Parallel()
	a, b, c := &SVG{}, &SVG{}, &SVG{}
	th := theme.Default().Set(SetKey, Set(Map{Check: b, Close: b}))
	env := th.Apply(ggui.Env{}).With(SetKey, Set(Map{Check: a}))
	fallback := Map{Check: c, Close: c, Search: c}
	for role, want := range map[Role]*SVG{Check: a, Close: b, Search: c, Role("missing"): nil} {
		if got := Resolve(env, fallback, role); got != want {
			t.Fatalf("%s resolved to %p, want %p", role, got, want)
		}
	}
}

func TestSVGImageIsAWhiteMask(t *testing.T) {
	t.Parallel()
	a, err := Parse([]byte(`<svg viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg"><circle cx="12" cy="12" r="6" stroke="currentColor" fill="none" stroke-width="2"/></svg>`))
	if err != nil {
		t.Fatal(err)
	}
	img := a.Image(36)
	if img.Bounds().Dx() != 36 || img.Bounds().Dy() != 36 {
		t.Fatalf("image is %v, want 36 square", img.Bounds())
	}
	if got := img.RGBAAt(18, 9); got.A == 0 || got.R != got.A || got.G != got.A || got.B != got.A {
		t.Fatalf("on the ring %v, want white of its coverage", got)
	}
	if img.RGBAAt(18, 18).A != 0 || img.RGBAAt(1, 1).A != 0 {
		t.Fatal("inside or outside the ring is not clear")
	}
	if (*SVG)(nil).Image(36) != nil || a.Image(0) != nil {
		t.Fatal("an image from no icon, or of no size")
	}
}

// An icon whose size animates misses the cache on every frame.
func BenchmarkSVGDrawAnimatedSize(b *testing.B) {
	asset, err := Parse([]byte(squareSVG))
	if err != nil {
		b.Fatal(err)
	}
	img := ggfx.NewImage(256, 256)
	defer img.Deallocate()
	c := &ggui.Canvas{Image: img}
	i := 0
	b.ReportAllocs()
	for b.Loop() {
		s := 100 + float64(i%40)
		i++
		asset.Draw(c, ggui.Rct(ggui.Pt(0, 0), ggui.Sz(s, s)), color.White, 0)
	}
}

// drain frees every raster of the SVGs given.
func drain(svgs ...*SVG) {
	rasters.mu.Lock()
	defer rasters.mu.Unlock()
	if rasters.cache == nil {
		return
	}
	for _, s := range svgs {
		if s != nil && s.rasterID != 0 {
			if rasters.cache.DeleteOwner(s.rasterID, nil) > 0 {
				rasters.epoch++
			}
		}
	}
}

// BenchmarkSVGDrawWarmHit measures repeated draws of the same SVG at the same
// device size hitting the 1-slot per-SVG hint.
func BenchmarkSVGDrawWarmHit(b *testing.B) {
	asset, err := Parse([]byte(squareSVG))
	if err != nil {
		b.Fatal(err)
	}
	defer drain(asset)
	img := ggfx.NewImage(64, 64)
	defer img.Deallocate()
	c := &ggui.Canvas{Image: img}
	r := ggui.Rct(ggui.Pt(0, 0), ggui.Sz(24, 24))
	asset.Draw(c, r, color.White, 0)
	asset.Draw(c, r, color.White, 0)
	b.ReportAllocs()
	for b.Loop() {
		asset.Draw(c, r, color.White, 0)
	}
}

// Not parallel: other tests rasterize through the same pool, and one
// could take a and grow it before b is taken.
func TestScratchIsClearAndSized(t *testing.T) {
	a := scratchRGBA(20)
	for i := range a.Pix {
		a.Pix[i] = 0xff
	}
	releaseScratch(a)
	b := scratchRGBA(10)
	if b.Bounds() != image.Rect(0, 0, 10, 10) || b.Stride != 40 || len(b.Pix) != 400 {
		t.Fatalf("scratch %v stride %d len %d", b.Bounds(), b.Stride, len(b.Pix))
	}
	for _, v := range b.Pix {
		if v != 0 {
			t.Fatal("a reused scratch image is not clear")
		}
	}
	if b == a && cap(b.Pix) != 1600 {
		t.Fatal("the reused scratch did not keep its buffer")
	}
	releaseScratch(b)

	// A buffer past mostScratch is let go, not kept for every small one.
	big := scratchRGBA(1024)
	releaseScratch(big)
	if c := scratchRGBA(10); c == big {
		t.Fatal("scratch kept a buffer past mostScratch")
	}
}

// An SVG keeps eight sizes; every SVG's rasters together keep to the
// budget, evicted via S3-FIFO; the Icons gauge holds the bytes of the
// rasters kept. Not parallel: the cache and gauge are shared.
func TestSVGRasterBudgetAndGauge(t *testing.T) {
	img := ggfx.NewImage(64, 64)
	defer img.Deallocate()
	c := &ggui.Canvas{Image: img}
	base := inspect.ReadTextureBytes().Icons
	svgs := make([]*SVG, 4)
	for i := range svgs {
		s, err := Parse([]byte(squareSVG))
		if err != nil {
			t.Fatal(err)
		}
		svgs[i] = s
	}
	defer drain(svgs...)
	draw := func(s *SVG, size float64) { s.Draw(c, ggui.Rct(ggui.Pt(0, 0), ggui.Sz(size, size)), color.White, 0) }
	gauge := func() int64 { return inspect.ReadTextureBytes().Icons - base }

	var want int64
	for size := 10; size < 20; size++ {
		draw(svgs[0], float64(size))
	}
	// A raster is alpha-only, a byte a pixel.
	for size := 12; size < 20; size++ {
		want += int64(size * size)
	}
	rasters.mu.Lock()
	for size := 12; size < 20; size++ {
		v, ok := rasters.cache.Peek(rasterKey{owner: svgs[0].rasterID, size: int32(size)})
		if !ok {
			rasters.mu.Unlock()
			t.Fatalf("missing cached raster for size %d", size)
		}
		if f := v.img.Format(); f != ggfx.PixelFormatAlpha {
			rasters.mu.Unlock()
			t.Fatalf("a raster of %d of format %v, want alpha", size, f)
		}
	}
	rasters.mu.Unlock()
	if got := rasters.ownerLen(svgs[0]); got != 8 || gauge() != want {
		t.Fatalf("ten sizes: %d kept, gauge %d want %d", got, gauge(), want)
	}
	drain(svgs[0])
	if gauge() != 0 {
		t.Fatalf("drained: gauge %d", gauge())
	}

	one := int64(32 * 32)
	rasters.setBudget(rasters.bytes() + 3*one)
	defer rasters.setBudget(0)
	draw(svgs[0], 32)
	draw(svgs[1], 32)
	draw(svgs[2], 32)
	draw(svgs[0], 32) // drawn again: promoted to Main; svgs[1] is evicted next
	draw(svgs[3], 32)
	if rasters.ownerLen(svgs[1]) != 0 {
		t.Fatal("past the budget, the least recently drawn raster was kept")
	}
	// Evicted SVG must also have its 1-slot hint cleared so no stale image can be reused.
	rasters.mu.Lock()
	staleHint := svgs[1].lastImg != nil || svgs[1].lastSize != 0
	rasters.mu.Unlock()
	if staleHint {
		t.Fatal("evicted SVG retained stale 1-slot raster hint")
	}
	for _, i := range []int{0, 2, 3} {
		if rasters.ownerLen(svgs[i]) != 1 {
			t.Fatalf("svg %d lost its raster", i)
		}
	}
	if gauge() != 3*one {
		t.Fatalf("gauge %d, want three rasters' %d", gauge(), 3*one)
	}
	// Redrawing evicted svgs[1] cleanly re-uploads without touching deallocated images.
	draw(svgs[1], 32)
	if rasters.ownerLen(svgs[1]) != 1 {
		t.Fatal("re-drawn evicted SVG was not re-cached")
	}
	drain(svgs...)
	if gauge() != 0 {
		t.Fatalf("drained: gauge %d", gauge())
	}
}

// TestSVGGCCleanupDeletesOwner verifies that GC'ing an SVG invokes wcache's
// O(owned) DeleteOwner cleanup and returns its accounted texture bytes.
func TestSVGGCCleanupDeletesOwner(t *testing.T) {
	img := ggfx.NewImage(64, 64)
	defer img.Deallocate()
	c := &ggui.Canvas{Image: img}
	base := inspect.ReadTextureBytes().Icons

	var ownerID uint64
	func() {
		s, err := Parse([]byte(squareSVG))
		if err != nil {
			t.Fatal(err)
		}
		s.Draw(c, ggui.Rct(ggui.Pt(0, 0), ggui.Sz(24, 24)), color.White, 0)
		s.Draw(c, ggui.Rct(ggui.Pt(0, 0), ggui.Sz(32, 32)), color.White, 0)
		rasters.mu.Lock()
		ownerID = s.rasterID
		rasters.mu.Unlock()
	}()

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		runtime.GC()
		rasters.mu.Lock()
		n := 0
		if rasters.cache != nil {
			n = rasters.cache.OwnerLen(ownerID)
		}
		rasters.mu.Unlock()
		if n == 0 && inspect.ReadTextureBytes().Icons == base {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("GC cleanup did not reclaim SVG owner %d rasters (gauge delta=%d)", ownerID, inspect.ReadTextureBytes().Icons-base)
}

// TestSpriteMaskDoesNotLeakBackingArray verifies that cycling through more than
// 4 sprite mask sizes shifts in-place without retaining evicted *image.RGBA
// references in the underlying slice array.
func TestSpriteMaskDoesNotLeakBackingArray(t *testing.T) {
	a, err := Parse([]byte(squareSVG))
	if err != nil {
		t.Fatal(err)
	}
	var firstWeak weak.Pointer[image.RGBA]
	func() {
		_, first := a.SpriteMask(16)
		firstWeak = weak.Make(first)
	}()
	for _, sz := range []int{20, 24, 28, 32, 36} {
		_, _ = a.SpriteMask(sz)
	}
	if len(a.spriteMasks) != 4 || cap(a.spriteMasks) != 4 {
		t.Fatalf("spriteMasks len=%d cap=%d, want 4/4", len(a.spriteMasks), cap(a.spriteMasks))
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		runtime.GC()
		if firstWeak.Value() == nil {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("evicted SpriteMask *image.RGBA was still retained by spriteMasks backing array")
}

// An icon's lines are as wide as its size makes them: a third thinner at
// 16 pixels than at 24, where a 24 unit grid's two unit stroke is two
// pixels, and twice as wide again at 48. Drawn two pixels wide at every
// size, an icon is heavy on a display of one pixel a point and thin on a
// denser one.
func TestAnIconsLinesFollowItsSize(t *testing.T) {
	t.Parallel()
	const plus = `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" xmlns="http://www.w3.org/2000/svg"><path d="M12 5v14"/><path d="M5 12h14"/></svg>`
	asset, err := Parse([]byte(plus))
	if err != nil {
		t.Fatal(err)
	}
	for _, size := range []int{16, 24, 32, 48} {
		img := asset.Image(size)
		row, sum := size/3, 0 // a row that crosses the upright line alone
		for x := range size {
			sum += int(img.RGBAAt(x, row).A)
		}
		got, want := float64(sum)/255, 2*float64(size)/24
		if math.Abs(got-want) > 0.05 {
			t.Errorf("at %d pixels the line is %.2f pixels wide, want %.2f", size, got, want)
		}
	}
}

// Regression test pinning icons.Parse alpha output for a currentColor icon
// containing both filled and stroked shapes so svgx currentColor support
// never alters icon alpha coverage.
func TestParseCurrentColorAlphaRegression(t *testing.T) {
	t.Parallel()
	const iconXML = `<svg viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg">` +
		`<rect x="2" y="2" width="8" height="8" fill="currentColor"/>` +
		`<path d="M14 4v16" fill="none" stroke="currentColor" stroke-width="2"/>` +
		`</svg>`
	asset, err := Parse([]byte(iconXML))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	img := asset.Image(24)
	if img == nil || img.Bounds() != image.Rect(0, 0, 24, 24) {
		t.Fatalf("unexpected image bounds: %v", img)
	}
	// Inside the filled currentColor rect: opaque white mask (R==G==B==A==255).
	if got := img.RGBAAt(6, 6); got != (color.RGBA{R: 255, G: 255, B: 255, A: 255}) {
		t.Fatalf("filled rect center (6,6) = %v, want opaque white", got)
	}
	// On the stroked currentColor vertical line at x=14: full alpha coverage.
	if got := img.RGBAAt(14, 12); got.A < 250 || got.R != got.A || got.G != got.A || got.B != got.A {
		t.Fatalf("stroked path (14,12) = %v, want white coverage mask", got)
	}
	// Outside both shapes: completely transparent.
	for _, pt := range []image.Point{{0, 0}, {11, 11}, {20, 20}, {6, 18}} {
		if got := img.RGBAAt(pt.X, pt.Y); got.A != 0 {
			t.Fatalf("background (%d,%d) = %v, want transparent", pt.X, pt.Y, got)
		}
	}
}
