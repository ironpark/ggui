package main

import (
	"math"
	"testing"
	"time"

	"github.com/ggstaxx/ggau"
	"github.com/ggstaxx/ggau/ggautest"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/audio/audiotest"
)

func TestAudioExamplePlaybackAndRecording(t *testing.T) {
	t.Parallel()
	w := ggautest.NewWorld()
	eng := w.Engine(ggau.Config{})
	defer eng.Close()

	clip := synthDemoClip()
	p := ggui.NewProbe(ggui.Component(buildAudioDemo(eng, clip)), ggui.Sz(640, 580))
	defer p.Close()
	p.Frame()

	// Start playback and verify speakers receive audio.
	p.Tap("PlayToggle")
	audiotest.Advance(p, w, 200*time.Millisecond)
	heard := w.Speaker("").Take()
	if len(heard) == 0 {
		t.Fatal("expected speaker to receive audio after tapping Play")
	}

	// Scrub on the waveform.
	wave, ok := p.FindRole(ggui.RoleSlider, "Playback waveform")
	if !ok {
		t.Fatal("Playback waveform slider missing")
	}
	p.Click(wave.Center())
	audiotest.Advance(p, w, 40*time.Millisecond)

	// Start microphone recording, feed samples, and stop cleanly.
	p.Tap("Record")
	if !p.WaitFor(func() bool {
		node, ok := p.Semantics().Find(ggui.RoleText, "Recorder: recording")
		return ok && node.Name != ""
	}, time.Second) {
		t.Fatal("recorder did not enter recording state")
	}
	mic := make([]float32, ggautest.Rate/10)
	for i := range mic {
		mic[i] = 0.5 * float32(math.Sin(2*math.Pi*440*float64(i)/ggautest.Rate))
	}
	w.Microphone("").Feed(mic)
	audiotest.Advance(p, w, 100*time.Millisecond)

	p.Tap("Stop")
	if !p.WaitFor(func() bool {
		_, ok := p.Semantics().Find(ggui.RoleText, "Recorder: idle")
		return ok
	}, time.Second) {
		t.Fatal("recorder did not return to idle after Stop")
	}

	p.AssertCleanClose(t)
}
