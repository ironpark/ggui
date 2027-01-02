package paragraph

import (
	"bytes"
	"image/color"
	"math"
	"os"
	"sync"
	"testing"

	"github.com/ironpark/ggui/internal/fontsys"
	"github.com/ironpark/ggui/internal/textlayout"
)

func TestRenderLazyFallbackChain(t *testing.T) {
	t.Parallel()
	st := Style{Font: fontsys.Builtin(), Size: 14, Weight: 400, LineHeight: 1.2}

	// Plain Latin text should not materialize fallback faces or emoji face.
	r := newTextRenderer(st, fontsys.MayHoldEmoji("Hello world"))
	if r.emoji != nil {
		t.Fatal("plain Latin text unexpectedly initialized emoji face")
	}
	if len(r.chain) != 0 {
		t.Fatalf("newTextRenderer eagerly materialized %d faces, want 0", len(r.chain))
	}
	_, _ = r.shapeLine("Hello world")
	if len(r.chain) == 0 || r.chain[0] == nil {
		t.Fatal("expected primary face chain[0] to be materialized")
	}
	for i := 1; i < len(r.chain); i++ {
		if r.chain[i] != nil {
			t.Errorf("fallback face chain[%d] was materialized for pure Latin text", i)
		}
	}

	// Full Render on plain Latin, mixed CJK/Hebrew, and emoji should all
	// produce non-empty rendered pixels.
	for _, tc := range []struct {
		name string
		s    string
	}{
		{"latin", "The quick brown fox jumps over the lazy dog."},
		{"mixed", "Hello 한글 שלום world"},
		{"emoji", "Hello 😀 world"},
	} {
		img := Render(tc.s, st, color.Black, 200)
		if img.Bounds().Empty() {
			t.Errorf("%s: Render returned empty image", tc.name)
			continue
		}
		var nonZero bool
		for _, b := range img.Pix {
			if b != 0 {
				nonZero = true
				break
			}
		}
		if !nonZero {
			t.Errorf("%s: Render drew no visible pixels", tc.name)
		}
	}
}

// TestRenderConcurrentPoolSafety verifies pooled renderScratch is safe under
// -race and produces bit-for-bit identical pixels across concurrent goroutines,
// varying weights (variable font), scripts, colors, and widths.
func TestRenderConcurrentPoolSafety(t *testing.T) {
	serialFontConfig(t)
	vfData, err := os.ReadFile("../../assets/testdata/cjk-vf-subset.otf")
	if err != nil {
		t.Fatal(err)
	}
	vf, err := fontsys.Load(vfData)
	if err != nil {
		t.Fatal(err)
	}
	vf.SetNoFallback()

	type job struct {
		s    string
		st   Style
		col  color.Color
		maxW float64
		want []byte
		w, h int
	}
	jobs := []job{
		{s: "The quick brown fox jumps over the lazy dog, again and again.", st: Style{Font: fontsys.Builtin(), Size: 14, Weight: 400, LineHeight: 1.2}, col: color.Black, maxW: 180},
		{s: "Hello 한글 שלום مرحبا world!", st: Style{Font: fontsys.Builtin(), Size: 16, Weight: 400, LineHeight: 1.3}, col: color.RGBA{20, 90, 200, 255}, maxW: 200},
		{s: "한", st: Style{Font: vf, Size: 32, Weight: 100, LineHeight: 1.2}, col: color.Black, maxW: 0},
		{s: "한", st: Style{Font: vf, Size: 32, Weight: 400, LineHeight: 1.2}, col: color.Black, maxW: 0},
		{s: "한", st: Style{Font: vf, Size: 32, Weight: 700, LineHeight: 1.2}, col: color.RGBA{200, 10, 10, 255}, maxW: 0},
		{s: "Hello 😀 world", st: Style{Font: fontsys.Builtin(), Size: 14, Weight: 400, LineHeight: 1.2}, col: color.Black, maxW: 200},
	}
	// Compute deterministic reference outputs sequentially.
	for i := range jobs {
		img := Render(jobs[i].s, jobs[i].st, jobs[i].col, jobs[i].maxW)
		jobs[i].w, jobs[i].h = img.Bounds().Dx(), img.Bounds().Dy()
		jobs[i].want = append([]byte(nil), img.Pix...)
	}
	// Variable font weights must remain distinct when face is reused from pool.
	if bytes.Equal(jobs[2].want, jobs[3].want) {
		t.Fatal("variable font weights 100 and 400 rendered identically after pool reuse")
	}

	var wg sync.WaitGroup
	for g := range 8 {
		wg.Go(func() {
			for iter := range 12 {
				j := &jobs[(g+iter)%len(jobs)]
				img := Render(j.s, j.st, j.col, j.maxW)
				if img.Bounds().Dx() != j.w || img.Bounds().Dy() != j.h || !bytes.Equal(img.Pix, j.want) {
					t.Errorf("concurrent Render mismatch for job %q (weight=%d)", j.s, j.st.Weight)
				}
			}
		})
	}
	wg.Wait()
}

// BUG-53: shapeLine disables liga/clig features when Tracking != 0 so Render
// widths and glyph counts match textlayout/fontsys.SetLetterSpacing.
func TestRenderDisablesLigaturesWhenTracked(t *testing.T) {
	t.Parallel()
	// Use a font known to have standard 'fi' ligature (prefer system sans or fall back to builtin).
	f := fontsys.Builtin()
	if sans, _ := fontsys.SystemUI(); sans != nil {
		f = sans
	}
	base := Style{Font: f, Size: 20, Weight: 400, LineHeight: 1.2}
	tracked := base
	tracked.Tracking = 0.15

	const sample = "fi fl office affine"
	r := newTextRenderer(tracked, false)
	line, _ := r.shapeLine(sample)
	glyphs := 0
	shapedW := 0.0
	for _, run := range line {
		glyphs += len(run.Glyphs)
		shapedW += float64(run.Advance) / 64
	}
	if glyphs != len(sample) {
		t.Fatalf("tracked shapeLine(%q) produced %d glyphs, want %d (ligatures should be disabled)", sample, glyphs, len(sample))
	}
	wantW := textlayout.Width(sample, tracked.Face(1))
	if math.Abs(shapedW-wantW) > 1.0 {
		t.Fatalf("tracked shapeLine width = %v, want textlayout.Width %v", shapedW, wantW)
	}
	img := Render(sample, tracked, color.Black, 0)
	if math.Abs(float64(img.Bounds().Dx())-wantW) > 2.0 {
		t.Fatalf("tracked Render width = %d, want ~%v", img.Bounds().Dx(), wantW)
	}
}
