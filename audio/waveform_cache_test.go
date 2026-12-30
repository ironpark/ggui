package audio

import (
	"testing"

	"github.com/ggstaxx/ggau"
	"github.com/ggstaxx/ggau/peaks"
)

func TestWaveformClipFullIntervalAndCache(t *testing.T) {
	t.Parallel()
	// 8192 mono frames with an impulse at frame 6000 (beyond the 4096-frame
	// chunk size) verifies full-interval chunked peak reduction and caching.
	const totalFrames = 8192
	pcm := make([]float32, totalFrames)
	pcm[6000] = 0.8
	pcm[6001] = -0.6
	clip, err := ggau.NewClip(pcm, ggau.Format{SampleRate: 48000, Channels: 1})
	if err != nil {
		t.Fatal(err)
	}

	var n waveformNode
	n.fillPeaks(nil, clip, 0, 0, totalFrames, 1, &n.bufL, &n.clipCacheL, &n.clipCacheLValid)
	if !n.clipCacheLValid {
		t.Fatal("expected clip peak cache valid after fillPeaks")
	}
	if len(n.bufL) != 1 {
		t.Fatalf("len(bufL) = %d, want 1", len(n.bufL))
	}
	if n.bufL[0].Max < 0.79 || n.bufL[0].Min > -0.59 {
		t.Fatalf("peak missed impulse past frame 4096: got %+v", n.bufL[0])
	}

	// Mutating bufL in place and calling fillPeaks with the same key must hit
	// the cache without re-scanning PCM.
	n.bufL[0] = peaks.Peak{Max: 0.42}
	n.fillPeaks(nil, clip, 0, 0, totalFrames, 1, &n.bufL, &n.clipCacheL, &n.clipCacheLValid)
	if n.bufL[0].Max != 0.42 {
		t.Fatalf("expected cache hit preserving bufL[0].Max=0.42, got %v", n.bufL[0].Max)
	}

	// Changing the visible range invalidates the cache and recomputes.
	n.fillPeaks(nil, clip, 0, 0, 4096, 1, &n.bufL, &n.clipCacheL, &n.clipCacheLValid)
	if n.bufL[0].Max != 0 {
		t.Fatalf("expected quiet first half [0,4096), got %+v", n.bufL[0])
	}
}
