package text

import (
	"bytes"
	"image"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"unsafe"

	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/math/fixed"

	"github.com/ironpark/ggui/internal/third_party/text/internal/chunk"
	"github.com/ironpark/ggui/internal/third_party/text/internal/textutil"
	"github.com/ironpark/ggui/internal/third_party/typesetting/bidi"
	"github.com/ironpark/ggui/internal/third_party/typesetting/font"
	"github.com/ironpark/ggui/internal/third_party/typesetting/font/opentype"
)

// TestTotalAdvanceFastPathMatchesBuildAdvances verifies that full-line and
// multi-chunk advanceAt returns the exact same result as buildAdvances while
// skipping ensureAdvances on non-target chunks.
func TestTotalAdvanceFastPathMatchesBuildAdvances(t *testing.T) {
	t.Parallel()
	src, err := NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		t.Fatal(err)
	}
	cases := []string{
		"",
		"Hello world",
		"Hello. World! How are you? Fine.",
		"First sentence. Second sentence. Third sentence.",
		"Hello مرحبا world! שלום again.",
		"Line one\nLine two",
		"fi fl ffi AVATAR To We",
	}
	for _, spacing := range []float64{0, 1.5, -0.5} {
		for _, dir := range []Direction{DirectionLeftToRight, DirectionRightToLeft} {
			face := &GoTextFace{Source: src, Size: 16, Direction: dir, LetterSpacing: spacing}
			for _, s := range cases {
				gotTotal := src.advanceAt(s, face, len(s))
				// Verify every chunk in s did not eagerly populate advances
				// on a fresh source when measuring full width.
				chunks := src.chunks(s, face)
				var levelsArr [16]bidi.Level
				var orderArr [16]int
				order := appendChunksVisualOrder(orderArr[:0], levelsArr[:0], chunks)
				var wantTotal fixed.Int26_6
				for _, li := range order {
					ch := chunks[li]
					ct := s[ch.Start:ch.End]
					v := src.outputCacheValue(ct, face)
					a := v.ensureAdvances(ct)
					wantTotal += a[len(ct)]
					if v.totalAdvance() != a[len(ct)] {
						t.Errorf("%q chunk %q: totalAdvance=%v != a[len]=%v", s, ct, v.totalAdvance(), a[len(ct)])
					}
				}
				if gotTotal != wantTotal {
					t.Errorf("%q (dir=%v, spacing=%v): advanceAt(len)=%v, want %v", s, dir, spacing, gotTotal, wantTotal)
				}
			}
		}
	}

	// On a fresh source, full-line advanceAt must not allocate v.advances.
	freshSrc, err := NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		t.Fatal(err)
	}
	freshFace := &GoTextFace{Source: freshSrc, Size: 16}
	const plain = "Hello world without punctuation"
	_ = freshSrc.advanceAt(plain, freshFace, len(plain))
	v := freshSrc.outputCacheValue(plain, freshFace)
	if v.advances != nil {
		t.Fatal("full-line advanceAt populated v.advances; expected totalAdvance fast path")
	}

	// Multi-chunk: querying an index in the first chunk must not build advances
	// for the second chunk.
	const multi = "First sentence. Second sentence."
	_ = freshSrc.advanceAt(multi, freshFace, 5)
	chunks := freshSrc.chunks(multi, freshFace)
	if len(chunks) < 2 {
		t.Fatalf("expected multi-chunk plan for %q, got %d chunks", multi, len(chunks))
	}
	v0 := freshSrc.outputCacheValue(multi[chunks[0].Start:chunks[0].End], freshFace)
	v1 := freshSrc.outputCacheValue(multi[chunks[1].Start:chunks[1].End], freshFace)
	if v0.advances == nil {
		t.Error("expected target chunk 0 to build advances")
	}
	if v1.advances != nil {
		t.Error("non-target chunk 1 should not build advances")
	}
}

// TestHasGlyphMatchesCmapAndConcurrent verifies that the lock-free ASCII
// bitmap and Cmap.Lookup fallback agree with Cmap.Lookup for all rune ranges
// and are concurrency-safe with zero allocations.
func TestHasGlyphMatchesCmapAndConcurrent(t *testing.T) {
	src, err := NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		t.Fatal(err)
	}
	// Check all ASCII runes plus negative, BMP, and SMP runes.
	testRunes := make([]rune, 0, 200)
	for r := rune(0); r < 128; r++ {
		testRunes = append(testRunes, r)
	}
	testRunes = append(testRunes, -1, -100, 0x0080, 0x00E9, 0x03B1, 0x20AC, 0x3042, 0xAC00, 0xFFFD, 0x1F600, 0x10FFFF)

	for _, r := range testRunes {
		want := false
		if r >= 0 {
			_, want = src.f.Cmap.Lookup(r)
		}
		if got := src.hasGlyph(r); got != want {
			t.Errorf("hasGlyph(%U) = %v, want %v", r, got, want)
		}
		if got := src.HasRune(r); got != want {
			t.Errorf("HasRune(%U) = %v, want %v", r, got, want)
		}
	}

	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 100 {
				for _, r := range testRunes {
					_ = src.hasGlyph(r)
					_ = src.HasRune(r)
				}
			}
		})
	}
	wg.Wait()

	allocs := testing.AllocsPerRun(100, func() {
		for _, r := range testRunes {
			_ = src.hasGlyph(r)
		}
	})
	if allocs != 0 {
		t.Errorf("hasGlyph allocated %v times/op, want 0", allocs)
	}
}

// TestSingleChunkFastPathMatchesAppendChunks exhaustively checks that
// singleChunk agrees with chunk.AppendChunks on every ASCII byte, line breaks,
// punctuation, RTL, vertical, and length boundaries around 4 KiB.
func TestSingleChunkFastPathMatchesAppendChunks(t *testing.T) {
	t.Parallel()
	src, err := NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		t.Fatal(err)
	}

	inputs := []string{
		"",
		"a",
		"hello world 12345",
		"hello, world; (foo) [bar] {baz} -_=+/@#$%^&*~`\"':<>|",
		"hello. world",
		"hello.world",
		"hello! world",
		"hello? world",
		"hello\nworld",
		"hello\r\nworld",
		"hello\vworld",
		"hello\fworld",
		"hello\rworld",
		"hello\u0085world",
		"hello\u2028world",
		"hello\u2029world",
		"café",
		"한글 텍스트",
		"שלום עולם",
		"hello مرحبا",
		strings.Repeat("a", 4095),
		strings.Repeat("a", 4096),
		strings.Repeat("a", 4097),
		strings.Repeat("a", 4095) + " ",
		strings.Repeat("a", 4096) + " ",
		strings.Repeat("a", 4096) + " tail",
	}
	for b := range 128 {
		inputs = append(inputs, string([]byte{'x', byte(b), 'y'}))
	}

	for _, dir := range []Direction{
		DirectionLeftToRight,
		DirectionRightToLeft,
		DirectionTopToBottomAndLeftToRight,
		DirectionTopToBottomAndRightToLeft,
	} {
		face := &GoTextFace{Source: src, Size: 14, Direction: dir}
		for _, s := range inputs {
			ch, ok := src.singleChunk(s, face)
			if !ok {
				continue
			}
			var want []chunk.Chunk
			if face.diDirection().IsVertical() {
				want = []chunk.Chunk{{Start: 0, End: textutil.FirstLineLen(s)}}
			} else {
				var level bidi.Level
				if dir == DirectionRightToLeft {
					level = 1
				}
				want = chunk.AppendChunks(nil, s, level)
			}
			if len(want) != 1 || want[0] != ch {
				t.Errorf("dir=%v s=%q (len=%d): singleChunk=%+v, AppendChunks=%+v", dir, s[:min(len(s), 32)], len(s), ch, want)
			}
		}
	}

	// Verify plain ASCII LTR bypasses chunkPlanCache completely.
	freshSrc, err := NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		t.Fatal(err)
	}
	face := &GoTextFace{Source: freshSrc, Size: 14}
	_ = freshSrc.advanceAt("plain ascii string", face, len("plain ascii string"))
	if len(freshSrc.chunkPlanCache.values) != 0 {
		t.Errorf("chunkPlanCache has %d entries after plain ASCII LTR, want 0", len(freshSrc.chunkPlanCache.values))
	}
}

// TestPooledRasterizerDeterminism verifies outline and COLRv0 rasterization
// produce identical pixels across repeated and concurrent invocations, as well
// as for glyphs exceeding the pool pixel cap.
func TestPooledRasterizerDeterminism(t *testing.T) {
	t.Parallel()
	src, err := NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		t.Fatal(err)
	}
	face := &GoTextFace{Source: src, Size: 24}
	gs := AppendLazyGlyphs(nil, "The quick brown fox jumps 0123456789", face, nil)
	want := make([][]byte, len(gs))
	for i, g := range gs {
		if px := g.Pixels(); px != nil {
			want[i] = slices.Clone(px.(*image.RGBA).Pix)
		}
	}
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 10 {
				for i, g := range gs {
					px := g.Pixels()
					if want[i] == nil {
						if px != nil {
							t.Errorf("glyph %d: expected nil pixels", i)
						}
						continue
					}
					if !bytes.Equal(px.(*image.RGBA).Pix, want[i]) {
						t.Errorf("glyph %d: pooled rasterizer produced different pixels", i)
					}
				}
			}
		})
	}
	wg.Wait()

	// Oversized glyph (> 128x128) bypasses pool cleanly.
	hugeFace := &GoTextFace{Source: src, Size: 260}
	hugeGlyphs := AppendLazyGlyphs(nil, "W", hugeFace, nil)
	if len(hugeGlyphs) != 1 {
		t.Fatalf("expected 1 glyph, got %d", len(hugeGlyphs))
	}
	px1 := hugeGlyphs[0].Pixels().(*image.RGBA)
	px2 := hugeGlyphs[0].Pixels().(*image.RGBA)
	if px1.Bounds().Dx()*px1.Bounds().Dy() <= maxPooledRasterizerPixels {
		t.Fatalf("expected oversized glyph (> %d px), got %v", maxPooledRasterizerPixels, px1.Bounds())
	}
	if !bytes.Equal(px1.Pix, px2.Pix) {
		t.Error("oversized glyph rasterization was not deterministic")
	}

	// COLRv0 multi-layer determinism.
	colrFile, err := os.Open(filepath.Join("testdata", "chromacheck-colr.ttf"))
	if err != nil {
		t.Fatal(err)
	}
	defer colrFile.Close()
	colrSrc, err := NewGoTextFaceSource(colrFile)
	if err != nil {
		t.Fatal(err)
	}
	colrFace := &GoTextFace{Source: colrSrc, Size: 32}
	colrGlyphs := AppendLazyGlyphs(nil, "\uE900", colrFace, nil)
	c1 := colrGlyphs[0].Pixels().(*image.RGBA)
	c2 := colrGlyphs[0].Pixels().(*image.RGBA)
	if !bytes.Equal(c1.Pix, c2.Pix) {
		t.Error("COLRv0 pooled rasterization was not deterministic")
	}
}

type slicingBytes []byte

func (s slicingBytes) ReadAt(p []byte, off int64) (int, error) {
	if off < 0 || off >= int64(len(s)) {
		return 0, io.EOF
	}
	n := copy(p, s[off:])
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}

func (s slicingBytes) Slice(off, n int64) ([]byte, bool) {
	if off < 0 || n < 0 || off+n > int64(len(s)) {
		return nil, false
	}
	return s[off : off+n : off+n], true
}

var _ opentype.Slicer = slicingBytes(nil)

// TestLazySbixZeroCopySlicer verifies that lazySbix.glyph returns a zero-copy
// subslice when the underlying reader implements opentype.Slicer, and identical
// bytes via ReadAt otherwise.
func TestLazySbixZeroCopySlicer(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "chromacheck-sbix.ttf"))
	if err != nil {
		t.Fatal(err)
	}

	slicingSrc, err := NewGoTextFaceSourceAt(slicingBytes(data), int64(len(data)), SourceOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if slicingSrc.sbix == nil || slicingSrc.sbix.slicer == nil {
		t.Fatal("expected lazySbix with non-nil slicer")
	}

	copyingSrc, err := NewGoTextFaceSourceAt(bytes.NewReader(data), int64(len(data)), SourceOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if copyingSrc.sbix == nil || copyingSrc.sbix.slicer != nil {
		t.Fatal("expected lazySbix with nil slicer for bytes.Reader")
	}

	gid, ok := slicingSrc.f.Cmap.Lookup('\uE901')
	if !ok {
		t.Fatal("missing test rune in chromacheck-sbix.ttf")
	}
	stSlice := slicingSrc.sbix.strike(300, 300)
	stCopy := copyingSrc.sbix.strike(300, 300)
	gSlice, ok1 := slicingSrc.sbix.glyph(stSlice, gid)
	gCopy, ok2 := copyingSrc.sbix.glyph(stCopy, gid)
	if !ok1 || !ok2 {
		t.Fatalf("lazySbix.glyph failed: slice=%v copy=%v", ok1, ok2)
	}
	if !bytes.Equal(gSlice.data, gCopy.data) || gSlice.originX != gCopy.originX || gSlice.originY != gCopy.originY || gSlice.graphic != gCopy.graphic {
		t.Fatal("slicing and copying lazySbix.glyph disagreed")
	}
	if len(gSlice.data) == 0 {
		t.Fatal("empty sbix glyph data")
	}
	basePtr := uintptr(unsafe.Pointer(&data[0]))
	dataPtr := uintptr(unsafe.Pointer(&gSlice.data[0]))
	if dataPtr < basePtr || dataPtr >= basePtr+uintptr(len(data)) {
		t.Errorf("expected zero-copy subslice inside backing array [%#x, %#x), got %#x", basePtr, basePtr+uintptr(len(data)), dataPtr)
	}
	// Verify zero allocations on slicing path.
	allocs := testing.AllocsPerRun(100, func() {
		_, _ = slicingSrc.sbix.glyph(stSlice, gid)
	})
	if allocs != 0 {
		t.Errorf("lazySbix.glyph with opentype.Slicer allocated %v times/op, want 0", allocs)
	}
}

// TestAppendClusterAdvancesMatchesLazyGlyphs verifies AppendClusterAdvances
// matches AppendLazyGlyphs across all Face implementations and avoids building
// goTextGlyphs / renderDataCache on GoTextFaceSource.
func TestAppendClusterAdvancesMatchesLazyGlyphs(t *testing.T) {
	t.Parallel()
	regSrc, err := NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		t.Fatal(err)
	}
	monoSrc, err := NewGoTextFaceSource(bytes.NewReader(gomono.TTF))
	if err != nil {
		t.Fatal(err)
	}
	boldSrc, err := NewGoTextFaceSource(bytes.NewReader(gobold.TTF))
	if err != nil {
		t.Fatal(err)
	}

	regFace := &GoTextFace{Source: regSrc, Size: 15}
	spacedFace := &GoTextFace{Source: regSrc, Size: 15, LetterSpacing: 1.25}
	rtlFace := &GoTextFace{Source: regSrc, Size: 15, Direction: DirectionRightToLeft}
	vertFace := &GoTextFace{Source: regSrc, Size: 15, Direction: DirectionTopToBottomAndLeftToRight}

	limFace := NewLimitedFace(regFace)
	limFace.AddUnicodeRange('a', 'z')
	limFace.AddUnicodeRange(' ', ' ')

	multiFace, err := NewMultiFace(limFace, &GoTextFace{Source: monoSrc, Size: 15})
	if err != nil {
		t.Fatal(err)
	}

	boldFace := &GoTextFace{Source: boldSrc, Size: 15}
	fbFace := NewFallbackFace(func(r rune) Face {
		if r >= 'A' && r <= 'Z' {
			return boldFace
		}
		return nil
	}, &GoTextFace{Source: monoSrc, Size: 15})
	chainWithFB, err := NewMultiFace(limFace, fbFace)
	if err != nil {
		t.Fatal(err)
	}
	lazyFace := NewLazyFace(regFace, func() Face { return regFace })
	goxFace := NewGoXFace(basicfont.Face7x13)

	faces := []struct {
		name string
		face Face
	}{
		{"GoTextFace", regFace},
		{"GoTextFaceSpaced", spacedFace},
		{"GoTextFaceRTL", rtlFace},
		{"GoTextFaceVert", vertFace},
		{"LimitedFace", limFace},
		{"MultiFace", multiFace},
		{"FallbackFace", fbFace},
		{"MultiWithFallback", chainWithFB},
		{"LazyFace", lazyFace},
		{"GoXFace", goxFace},
	}
	samples := []string{
		"",
		"Hello, world",
		"fi fl ffi AVATAR To We",
		"First sentence. Second sentence! Third?",
		"café e\u0301te\u0301",
		"Hello مرحبا שלום world",
		"line one\nline two\r\nline three",
		"a\xffb",
	}

	for _, fc := range faces {
		for _, s := range samples {
			got := AppendClusterAdvances(nil, s, fc.face)
			lgs := AppendLazyGlyphs(nil, s, fc.face, nil)
			if len(got) != len(lgs) {
				t.Fatalf("%s %q: len(got)=%d != len(lazy)=%d", fc.name, s, len(got), len(lgs))
			}
			for i := range lgs {
				want := ClusterAdvance{
					StartIndexInBytes: lgs[i].StartIndexInBytes,
					EndIndexInBytes:   lgs[i].EndIndexInBytes,
					AdvanceX:          lgs[i].AdvanceX,
				}
				if got[i] != want {
					t.Errorf("%s %q[%d]: got %+v, want %+v", fc.name, s, i, got[i], want)
				}
			}
		}
	}

	// On a fresh source, AppendClusterAdvances must NOT trigger buildGlyphs
	// or populate renderDataCache.
	freshSrc, err := NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		t.Fatal(err)
	}
	freshFace := &GoTextFace{Source: freshSrc, Size: 16}
	const sample = "The quick brown fox jumps over the lazy dog"
	advs := AppendClusterAdvances(nil, sample, freshFace)
	if len(advs) == 0 {
		t.Fatal("expected non-empty cluster advances")
	}
	v := freshSrc.outputCacheValue(sample, freshFace)
	if v.glyphs != nil {
		t.Error("AppendClusterAdvances populated v.glyphs; expected direct run walk")
	}
	if freshSrc.renderDataCache != nil {
		t.Error("AppendClusterAdvances initialized renderDataCache")
	}
}

func BenchmarkGoTextHasGlyphASCII(b *testing.B) {
	src, err := NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	var sink bool
	for b.Loop() {
		for r := rune(' '); r < 127; r++ {
			sink = src.hasGlyph(r)
		}
	}
	_ = sink
}

func BenchmarkGoTextAdvanceAtPlainASCII(b *testing.B) {
	src, err := NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		b.Fatal(err)
	}
	face := &GoTextFace{Source: src, Size: 14}
	s := "The quick brown fox jumps over the lazy dog"
	_ = src.advanceAt(s, face, len(s))
	b.ReportAllocs()
	var sink fixed.Int26_6
	for b.Loop() {
		sink = src.advanceAt(s, face, len(s))
	}
	_ = sink
}

func BenchmarkLazySbixGlyphSlicer(b *testing.B) {
	data, err := os.ReadFile(filepath.Join("testdata", "chromacheck-sbix.ttf"))
	if err != nil {
		b.Fatal(err)
	}
	src, err := NewGoTextFaceSourceAt(slicingBytes(data), int64(len(data)), SourceOptions{})
	if err != nil {
		b.Fatal(err)
	}
	gid, _ := src.f.Cmap.Lookup('\uE901')
	st := src.sbix.strike(300, 300)
	b.ReportAllocs()
	for b.Loop() {
		_, _ = src.sbix.glyph(st, font.GID(gid))
	}
}

func TestCachedGlyphLayoutAndOverflow(t *testing.T) {
	t.Parallel()
	if sz := unsafe.Sizeof(CachedGlyph{}); sz > 32 {
		t.Fatalf("unsafe.Sizeof(CachedGlyph{}) = %d, want <= 32", sz)
	}
	if off := unsafe.Offsetof(CachedGlyph{}.glyph); off != 0 {
		t.Fatalf("CachedGlyph.glyph offset = %d, want 0 (ptrdata == 8)", off)
	}
	if off := unsafe.Offsetof(CachedGlyph{}.minX); off != 8 {
		t.Fatalf("CachedGlyph.minX offset = %d, want 8", off)
	}
	if fitsInt32(math.MaxInt32+1) || fitsInt32(math.MinInt32-1) {
		t.Fatal("fitsInt32 accepted out-of-range int")
	}
	if !fitsInt32(math.MaxInt32) || !fitsInt32(math.MinInt32) || !fitsInt32(0) {
		t.Fatal("fitsInt32 rejected valid int32 boundary")
	}

	// Verify coordinate overflow returns ok=false from appendCachedGlyphsForLine.
	src, err := NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		t.Fatal(err)
	}
	face := &GoTextFace{Source: src, Size: 16}
	if _, ok := face.appendCachedGlyphsForLine(nil, "A", float64(math.MaxInt32)+1000, 0); ok {
		t.Fatal("appendCachedGlyphsForLine returned ok=true for int32-overflowing origin")
	}

	// Verify every non-empty LazyGlyph maps field-for-field to CachedGlyph.
	const sample = "The quick brown fox — 0123456789!"
	lazy := AppendLazyGlyphs(nil, sample, face, nil)
	cached, ok := AppendCachedGlyphs(nil, sample, face)
	if !ok {
		t.Fatal("AppendCachedGlyphs returned ok=false")
	}
	ci := 0
	for _, lg := range lazy {
		if lg.ImageBounds.Empty() {
			continue
		}
		cg := cached[ci]
		ci++
		if cg.glyph != lg.imageArgs.glyph ||
			int(cg.minX) != lg.ImageBounds.Min.X || int(cg.minY) != lg.ImageBounds.Min.Y ||
			int(cg.maxX) != lg.ImageBounds.Max.X || int(cg.maxY) != lg.ImageBounds.Max.Y ||
			fixed.Int26_6(cg.subpixelX) != lg.imageArgs.subpixelOffset.X ||
			fixed.Int26_6(cg.subpixelY) != lg.imageArgs.subpixelOffset.Y {
			t.Fatalf("CachedGlyph[%d] = %+v, LazyGlyph = bounds=%v args=%+v", ci-1, cg, lg.ImageBounds, lg.imageArgs)
		}
	}
	if ci != len(cached) {
		t.Fatalf("checked %d cached glyphs, len=%d", ci, len(cached))
	}
}

func TestSWARIsSingleASCIIPlainChunkAndIsASCII(t *testing.T) {
	t.Parallel()
	plainScalar := func(s string) bool {
		if len(s) > maxInlineASCIIChunkBytes {
			return false
		}
		for i := 0; i < len(s); i++ {
			b := s[i]
			if b >= 0x80 || (b < 64 && asciiChunkSpecialMask&(1<<b) != 0) {
				return false
			}
		}
		return true
	}
	asciiScalar := func(s string) bool {
		for i := 0; i < len(s); i++ {
			if s[i] >= 0x80 {
				return false
			}
		}
		return true
	}

	// Test every byte 0x00..0xFF at every lane 0..7 across lengths 1..32.
	for _, n := range []int{1, 7, 8, 9, 15, 16, 17, 24, 31, 32} {
		for lane := 0; lane < min(n, 8); lane++ {
			for bv := range 256 {
				b := make([]byte, n)
				for k := range b {
					b[k] = 'a'
				}
				b[lane] = byte(bv)
				s := string(b)
				if got, want := isSingleASCIIPlainChunk(s), plainScalar(s); got != want {
					t.Fatalf("isSingleASCIIPlainChunk(len=%d lane=%d byte=%#02x) = %v, want %v", n, lane, bv, got, want)
				}
				if got, want := isASCIIString(s), asciiScalar(s); got != want {
					t.Fatalf("isASCIIString(len=%d lane=%d byte=%#02x) = %v, want %v", n, lane, bv, got, want)
				}
			}
		}
	}
	// Specifically check tab ('\t') returns true while '\n', '\v', '\f', '\r', '!', '.', '?' return false.
	if !isSingleASCIIPlainChunk("1234567\t89012345") {
		t.Fatal("tab in 8-byte word should remain a single ASCII plain chunk")
	}
	for _, ch := range []byte{'\n', '\v', '\f', '\r', '!', '.', '?'} {
		if isSingleASCIIPlainChunk("1234567" + string(ch) + "89012345") {
			t.Fatalf("special byte %#02x unexpectedly returned true", ch)
		}
	}
}
