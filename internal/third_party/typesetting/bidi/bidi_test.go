package bidi

import (
	"slices"
	"strings"
	"testing"
)

func collectRuns(r Runs) []Run {
	out := make([]Run, r.NumRuns())
	for i := range out {
		out[i] = r.Run(i)
	}
	return out
}

func TestParagraphReuseMatchesFresh(t *testing.T) {
	t.Parallel()
	samples := []string{
		"",
		"Hello, world!",
		"שלום עולם",
		"مرحبا بالعالم",
		"Reply from שלום עולם at 10:42 — مرحبا بالعالم, see you soon.",
		"אבג (123) [hello] {שלום} (אבג (def) זחט)",
		"שלום \u2329abc\u3009 \u3008def\u232A עולם",
		"nested " + strings.Repeat("(", 70) + "שלום" + strings.Repeat(")", 70) + " end",
		"isolates \u2066abc \u2067שלום\u2069 def\u2069 \u2068مرحبا\u2069",
		"embeddings \u202Aabc \u202Bשלום\u202C \u202E123\u202C end",
		"unmatched )) ( [ ) ] שלום ( ( (",
		"numbers 123-456 +789 (123) שלום 456",
		"sep שלום\x1e world",
	}

	var reused Paragraph
	for _, dir := range []Direction{Neutral, LeftToRight, RightToLeft} {
		for _, s := range samples {
			var fresh Paragraph
			want := collectRuns(fresh.SegmentString(s, dir))
			got := collectRuns(reused.SegmentString(s, dir))
			if !slices.Equal(got, want) {
				t.Errorf("dir=%d %q:\n reused=%+v\n fresh =%+v", dir, s, got, want)
			}
		}
	}
}

func TestParagraphReuseZeroAllocsSteady(t *testing.T) {
	var p Paragraph
	samples := []string{
		"Reply from שלום עולם at 10:42 — مرحبا بالعالم (test [123]), see you soon.",
		"isolates \u2066abc \u2067שלום (123)\u2069 def\u2069 \u2068مرحبا [456]\u2069",
	}
	// Warm up scratch buffers.
	for _, s := range samples {
		p.SegmentString(s, LeftToRight)
		p.SegmentString(s, RightToLeft)
	}
	allocs := testing.AllocsPerRun(100, func() {
		for _, s := range samples {
			p.SegmentString(s, LeftToRight)
			p.SegmentString(s, RightToLeft)
		}
	})
	if allocs != 0 {
		t.Fatalf("reused bidi.Paragraph allocated %v times/run, want 0", allocs)
	}
}
