// Command audio demonstrates ggui/audio playback, waveform scrubbing, live
// level meters, microphone recording, and device state using github.com/ggstaxx/ggau.
package main

import (
	"fmt"
	"log"
	"math"
	"time"

	"github.com/ggstaxx/ggau"
	"github.com/ggstaxx/ggau/peaks"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/audio"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

func synthDemoClip() *ggau.Clip {
	const (
		rate     = 48000
		channels = 2
		secs     = 4
		frames   = rate * secs
	)
	notes := [4]float64{261.63, 329.63, 392.00, 523.25} // C4 E4 G4 C5
	samples := make([]float32, frames*channels)
	for i := range frames {
		t := float64(i) / rate
		seg := int(t) % len(notes)
		local := t - math.Floor(t)
		env := math.Sin(math.Pi*min(local/0.04, 1)) * math.Exp(-2.2*local)
		freq := notes[seg]
		l := 0.45 * env * (math.Sin(2*math.Pi*freq*t) + 0.3*math.Sin(2*math.Pi*2*freq*t))
		r := 0.45 * env * (math.Sin(2*math.Pi*(freq*1.003)*t) + 0.25*math.Sin(2*math.Pi*1.5*freq*t))
		samples[i*2] = float32(l)
		samples[i*2+1] = float32(r)
	}
	clip, err := ggau.NewClip(samples, ggau.Format{SampleRate: rate, Channels: channels})
	if err != nil {
		panic(err)
	}
	return clip
}

func formatTime(d time.Duration) string {
	d = max(0, d).Truncate(100 * time.Millisecond)
	mins := int(d / time.Minute)
	secs := int((d % time.Minute) / time.Second)
	tenths := int((d % time.Second) / (100 * time.Millisecond))
	return fmt.Sprintf("%02d:%02d.%d", mins, secs, tenths)
}

func buildAudioDemo(eng *ggau.Engine, clip *ggau.Clip) func(ggui.Build) ggui.Widget {
	return func(b ggui.Build) ggui.Widget {
		engState := audio.NewEngineState(b, eng)
		track := audio.NewController(b, eng, clip.Source())
		waveJob := audio.BuildPeaks(b, clip.Source(), peaks.Config{Resolution: 256})
		rec := audio.NewRecorderController(b, eng)
		recPeaks := ggui.State(peaks.New(peaks.Config{}))

		playLabel := ggui.Map(track.Playing(), func(playing bool) string {
			if playing {
				return "Pause"
			}
			return "Play"
		})
		timeLabel := ggui.Combine(track.Position(), track.Duration(), func(pos, dur time.Duration) string {
			return formatTime(pos) + " / " + formatTime(dur)
		})
		recStatus := ggui.Combine(rec.State(), rec.Err(), func(st audio.RecorderState, err error) string {
			if err != nil {
				return fmt.Sprintf("Recorder: %s (%v)", st, err)
			}
			return fmt.Sprintf("Recorder: %s", st)
		})
		devSummary := ggui.Combine(engState.Outputs(), engState.Inputs(), func(out, in ggau.DeviceList) string {
			suffix := ""
			if in.Incomplete || out.Incomplete {
				suffix = " (device labels hidden until mic permission)"
			}
			return fmt.Sprintf("%d output(s), %d input(s)%s", len(out.Devices), len(in.Devices), suffix)
		})

		return widget.Scroll(
			widget.Box(
				widget.Column(
					ui.Title("Audio"),
					ui.Caption("Pure-Go playback, waveform scrubbing, level metering, and microphone recording via ggau."),

					// Playback card
					ui.Card(
						widget.Column(
							ui.Heading("Playback"),
							audio.Waveform(waveJob.Peaks()).
								Controller(track).
								Clip(clip).
								SplitStereo().
								Height(84).
								Name("Playback waveform"),
							ui.Slider(track.Progress(), 0, 1).
								Step(0).
								OnCommit(track.SeekProgress).
								Name("Playback progress"),
							widget.Row(
								ui.ButtonWith(widget.TextOf(playLabel), track.Toggle).Name("PlayToggle"),
								widget.TextOf(timeLabel),
								widget.Spacer(),
								ui.Checkbox(track.Loop(), "Loop"),
								ui.Checkbox(track.Muted(), "Mute"),
							).Gap(10).Align(widget.AlignCenter),
							widget.Row(
								ui.Caption("Volume"),
								widget.Expanded(ui.Slider(track.Volume(), 0, 1.5).Step(0.05).Name("Volume")),
								audio.LevelMeter(eng).BindActive(track.Playing()).Width(120).Name("Output level"),
							).Gap(10).Align(widget.AlignCenter),
							ggui.If(track.Blocked(), func() ggui.Widget {
								return widget.Row(
									ui.Caption("Audio output was blocked by the browser. Click Play to resume."),
									ui.Button("Resume audio", track.Play).Outline(),
								).Gap(8).Align(widget.AlignCenter)
							}),
						).Gap(10).Stretch(),
					),

					// Microphone recording card
					ui.Card(
						widget.Column(
							ui.Heading("Microphone Recording"),
							ggui.View(recPeaks, func(pk *peaks.Peaks) ggui.Widget {
								return audio.Waveform(pk).Height(56).Name("Recording waveform")
							}),
							widget.Row(
								ui.Button("Record", func(u ggui.UI) {
									pk := peaks.New(peaks.Config{})
									u.Set(recPeaks, pk)
									rec.Start(u, pk, ggau.RecordConfig{})
								}).BindDisabled(rec.Recording()),
								ui.Button("Stop", func(u ggui.UI) {
									rec.Stop(u)
								}).Outline().BindDisabled(ggui.Not(rec.Recording())),
								widget.Expanded(audio.LevelMeter(rec).BindActive(rec.Recording()).Name("Microphone level")),
							).Gap(10).Align(widget.AlignCenter),
							ui.CaptionOf(recStatus),
						).Gap(10).Stretch(),
					),

					// Devices card
					ui.Card(
						widget.Column(
							ui.Heading("Devices & Master"),
							widget.Row(
								ui.CaptionOf(devSummary),
								widget.Spacer(),
								ui.Button("Refresh", engState.RefreshDevices).Outline(),
							).Gap(8).Align(widget.AlignCenter),
							widget.Row(
								ui.Caption("Master"),
								widget.Expanded(ui.Slider(engState.Volume(), 0, 1.5).Step(0.05).Name("Master volume")),
								ui.Checkbox(engState.Muted(), "Mute all"),
							).Gap(10).Align(widget.AlignCenter),
						).Gap(8).Stretch(),
					),
				).Gap(14).Stretch(),
			).Pad(20),
		)
	}
}

func main() {
	eng := ggau.New(ggau.Config{})
	defer eng.Close()

	clip := synthDemoClip()
	app := ggui.NewApp(ggui.AppConfig{
		ID:        "io.github.ironpark.ggui.audio",
		Title:     "ggui · audio",
		Width:     640,
		Height:    580,
		Resizable: true,
	}, buildAudioDemo(eng, clip))
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
