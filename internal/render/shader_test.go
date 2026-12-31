package render

import (
	"image"
	"math"
	"testing"
)

// A shader that fails to compile panics on its first use, which is the
// first shape of its kind painted.
func TestShadersCompile(t *testing.T) {
	for _, shader := range []func() any{
		func() any { return sharedRoundRect() },
		func() any { return sharedRoundRectMask() },
		func() any { return sharedEllipseMask() },
		func() any { return sharedRoundRectImage() },
		func() any { return sharedGradient() },
		func() any { return sharedBlur() },
		func() any { return sharedDilate() },
	} {
		if shader() == nil {
			t.Fatal("missing shader")
		}
	}
	if first, second := sharedRoundRect(), sharedRoundRect(); first != second {
		t.Fatal("shader not shared")
	}
}

func TestBlurFactorKeepsEachPassNarrow(t *testing.T) {
	for _, c := range []struct {
		sigma float64
		want  int
	}{
		{math.Inf(-1), 1},
		{-10, 1},
		{0, 1},
		{math.NaN(), 1},
		{BlurSigma, 1},
		{BlurSigma + 0.1, 2},
		{20, 5},
		{1e20, maxBlurFactor},
		{1e300, maxBlurFactor},
		{math.Inf(1), maxBlurFactor},
	} {
		got := BlurFactor(c.sigma)
		if got != c.want {
			t.Errorf("BlurFactor(%v) = %d, want %d", c.sigma, got, c.want)
		}
		if got < 1 {
			t.Errorf("BlurFactor(%v) = %d, must be >= 1", c.sigma, got)
		}
	}
}

func TestShrunkGuardsOverflowAndDegenerates(t *testing.T) {
	area := image.Rect(10, 20, 1010, 820)
	for _, k := range []int{0, -5, 1} {
		if got := Shrunk(area, k); got != area {
			t.Fatalf("Shrunk(area, %d) = %v, want %v", k, got, area)
		}
	}
	if got := Shrunk(image.Rectangle{}, 4); !got.Empty() {
		t.Fatalf("Shrunk(empty, 4) = %v, want empty", got)
	}
	for _, k := range []int{maxBlurFactor, math.MaxInt} {
		got := Shrunk(area, k)
		want := image.Rect(10, 20, 11, 21)
		if got != want {
			t.Fatalf("Shrunk(area, %d) = %v, want %v", k, got, want)
		}
	}
	if got, want := Shrunk(area, 4), image.Rect(10, 20, 260, 220); got != want {
		t.Fatalf("Shrunk(area, 4) = %v, want %v", got, want)
	}
}
