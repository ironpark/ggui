package paragraph

import (
	"image/color"
	"testing"

	"github.com/ironpark/ggui/internal/fontsys"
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
