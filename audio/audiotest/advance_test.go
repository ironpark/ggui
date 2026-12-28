package audiotest_test

import (
	"math"
	"testing"
	"time"

	"github.com/ggstaxx/ggau"
	"github.com/ggstaxx/ggau/ggautest"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/audio"
	"github.com/ironpark/ggui/audio/audiotest"
	"github.com/ironpark/ggui/ui"
)

func TestAdvanceSyncsProbeAndWorld(t *testing.T) {
	t.Parallel()
	w := ggautest.NewWorld()
	eng := w.Engine(ggau.Config{})
	defer eng.Close()

	samples := make([]float32, ggautest.Rate) // 1s mono
	for i := range samples {
		samples[i] = 0.5 * float32(math.Sin(2*math.Pi*440*float64(i)/ggautest.Rate))
	}
	clip, err := ggau.NewClip(samples, ggau.Format{SampleRate: ggautest.Rate, Channels: 1})
	if err != nil {
		t.Fatal(err)
	}

	var track *audio.Controller
	p := ggui.NewProbe(ggui.Component(func(b ggui.Build) ggui.Widget {
		track = audio.NewController(b, eng, clip.Source())
		return ui.Slider(track.Progress(), 0, 1).Step(0).OnCommit(track.SeekProgress)
	}), ggui.Sz(200, 40))
	defer p.Close()
	p.Frame()

	t0 := w.Now()
	p.Do(track.Play)
	audiotest.Advance(p, w, 400*time.Millisecond)
	if pos := p.Read(track.Position()); pos < 250*time.Millisecond || pos > 450*time.Millisecond {
		t.Fatalf("position after 400ms = %v, want ~400ms", pos)
	}

	// Zero duration flushes pending frames safely.
	audiotest.Advance(p, w, 0)
	if w.Now().Sub(t0) < 400*time.Millisecond {
		t.Fatalf("world elapsed = %v, want >= 400ms", w.Now().Sub(t0))
	}
}
