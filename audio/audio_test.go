package audio_test

import (
	"bytes"
	"context"
	"errors"
	"math"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ggstaxx/ggau"
	"github.com/ggstaxx/ggau/codec/wav"
	"github.com/ggstaxx/ggau/ggautest"
	"github.com/ggstaxx/ggau/peaks"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/audio"
	"github.com/ironpark/ggui/audio/audiotest"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

func makeToneClip(t testing.TB, secs float64, channels int, amp float32) *ggau.Clip {
	t.Helper()
	frames := int(math.Round(secs * ggautest.Rate))
	samples := make([]float32, frames*channels)
	for i := range frames {
		v := amp * float32(math.Sin(2*math.Pi*440*float64(i)/ggautest.Rate))
		for c := range channels {
			samples[i*channels+c] = v
		}
	}
	clip, err := ggau.NewClip(samples, ggau.Format{SampleRate: ggautest.Rate, Channels: channels})
	if err != nil {
		t.Fatalf("NewClip: %v", err)
	}
	return clip
}

type seekableBytes struct {
	buf []byte
	pos int
}

func (s *seekableBytes) Write(p []byte) (int, error) {
	end := s.pos + len(p)
	if end > len(s.buf) {
		grow := make([]byte, end)
		copy(grow, s.buf)
		s.buf = grow
	}
	copy(s.buf[s.pos:end], p)
	s.pos = end
	return len(p), nil
}

func (s *seekableBytes) Seek(offset int64, whence int) (int64, error) {
	var next int64
	switch whence {
	case 0:
		next = offset
	case 1:
		next = int64(s.pos) + offset
	case 2:
		next = int64(len(s.buf)) + offset
	default:
		return 0, errors.New("invalid whence")
	}
	if next < 0 {
		return 0, errors.New("negative seek")
	}
	s.pos = int(next)
	return next, nil
}

func (s *seekableBytes) Bytes() []byte { return s.buf }

func TestControllerSliderDesignSnippet(t *testing.T) {
	t.Parallel()
	w := ggautest.NewWorld()
	eng := w.Engine(ggau.Config{})
	defer eng.Close()

	clip := makeToneClip(t, 1.0, 2, 0.5)
	var track *audio.Controller

	p := ggui.NewProbe(ggui.Component(func(b ggui.Build) ggui.Widget {
		track = audio.NewController(b, eng, clip.Source())
		return widget.Column(
			ui.Button("Play", track.Toggle),
			ui.Slider(track.Progress(), 0, 1).Step(0).OnCommit(track.SeekProgress).Name("Seek"),
			widget.Textf("Pos: %v", track.Position()),
		).Gap(8)
	}), ggui.Sz(320, 140))
	p.Strict()
	p.Frame()

	if got := p.Read(track.State()); got != ggau.Paused {
		t.Fatalf("initial state = %v, want Paused", got)
	}
	if !p.Read(track.HasDuration()) || p.Read(track.Duration()) != time.Second {
		t.Fatalf("duration = %v (ok=%v), want 1s", p.Read(track.Duration()), p.Read(track.HasDuration()))
	}
	if !p.Read(track.CanSeek()) {
		t.Fatal("expected CanSeek to be true")
	}

	// Start playback via the Play button.
	p.Tap("Play")
	audiotest.Advance(p, w, 300*time.Millisecond)

	if !p.Read(track.Playing()) {
		t.Fatalf("expected Playing after Tap(Play), state=%v", p.Read(track.State()))
	}
	pos := p.Read(track.Position())
	prog := p.Read(track.Progress())
	if pos < 150*time.Millisecond || pos > 350*time.Millisecond {
		t.Fatalf("position after 300ms = %v, want in [150ms, 350ms]", pos)
	}
	if prog < 0.15 || prog > 0.35 {
		t.Fatalf("progress after 300ms = %.3f, want in [0.15, 0.35]", prog)
	}

	// Drag slider to ~75% without releasing: preview updates, player does not seek until release.
	slider, ok := p.FindRole(ggui.RoleSlider, "Seek")
	if !ok {
		t.Fatal("Seek slider not found")
	}
	midPt := ggui.Pt(slider.Rect.Origin.X+slider.Rect.Size.W*0.75, slider.Center().Y)
	beforePlayerPos := track.Player().Position()
	p.Press(midPt)
	p.Move(midPt)
	if got := p.Read(track.Progress()); got < 0.65 || got > 0.85 {
		t.Fatalf("scrub preview progress = %.3f, want ~0.75", got)
	}
	// Advance while still holding drag: playback must not overwrite the drag preview.
	audiotest.Advance(p, w, 60*time.Millisecond)
	if got := p.Read(track.Progress()); got < 0.65 || got > 0.85 {
		t.Fatalf("scrub preview overwritten during drag: got %.3f", got)
	}
	if track.Player().Position() >= 600*time.Millisecond {
		t.Fatalf("player seeked before drag commit: before=%v now=%v", beforePlayerPos, track.Player().Position())
	}

	// Release commits the seek once.
	p.Release(midPt)
	audiotest.Advance(p, w, 20*time.Millisecond)
	if got := track.Player().Position(); got < 650*time.Millisecond || got > 880*time.Millisecond {
		t.Fatalf("player position after commit = %v, want ~750ms", got)
	}

	// Play to the end -> Ended, then Tap(Play) restarts from 0.
	audiotest.Advance(p, w, 500*time.Millisecond)
	if !p.WaitFor(func() bool { return p.Read(track.State()) == ggau.Ended }, time.Second) {
		t.Fatalf("expected Ended state, got %v", p.Read(track.State()))
	}
	if p.Read(track.Playing()) {
		t.Fatal("expected Playing=false after Ended")
	}

	p.Tap("Play")
	audiotest.Advance(p, w, 100*time.Millisecond)
	if !p.Read(track.Playing()) {
		t.Fatalf("expected restart after Ended, state=%v", p.Read(track.State()))
	}

	p.AssertCleanClose(t)
}

func TestControllerVolumeMuteLoopBlockedAndAttach(t *testing.T) {
	t.Parallel()
	w := ggautest.NewWorld()
	w.FailOpens(ggau.ErrBlocked)
	eng := w.Engine(ggau.Config{})
	defer eng.Close()

	clip := makeToneClip(t, 0.5, 2, 0.5)
	extPlayer := eng.NewPlayer(clip.Source())
	defer extPlayer.Close()

	show := ggui.State(true)
	var ctrl *audio.Controller

	p := ggui.NewProbe(ggui.If(show, func() ggui.Widget {
		return ggui.Component(func(b ggui.Build) ggui.Widget {
			ctrl = audio.AttachController(b, eng, extPlayer)
			return widget.Column(
				ui.Button("Play", ctrl.Play),
				ctrl.Ticker(),
				widget.Textf("Vol: %.2f", ctrl.Volume()),
			)
		})
	}), ggui.Sz(240, 120))
	p.Frame()

	// First play triggers the injected ErrBlocked stream error.
	p.Tap("Play")
	audiotest.Advance(p, w, 40*time.Millisecond)
	if !p.WaitFor(func() bool { return p.Read(ctrl.Blocked()) }, time.Second) {
		t.Fatalf("expected Blocked=true after ErrBlocked, err=%v", p.Read(ctrl.Err()))
	}

	// User interaction retries Play and clears Blocked.
	p.Tap("Play")
	audiotest.Advance(p, w, 80*time.Millisecond)
	if p.Read(ctrl.Blocked()) {
		t.Fatal("expected Blocked=false after user Play retry")
	}
	if !p.Read(ctrl.Playing()) {
		t.Fatalf("expected Playing=true, state=%v", p.Read(ctrl.State()))
	}

	// Test Volume, Muted, Loop two-way bindings.
	p.Set(ctrl.Volume(), 0.4)
	p.Set(ctrl.Muted(), true)
	p.Set(ctrl.Loop(), true)
	p.Frame()
	if math.Abs(extPlayer.Volume()-0.4) > 1e-6 || !extPlayer.Muted() || !extPlayer.Loop() {
		t.Fatalf("player settings mismatch: vol=%.2f muted=%v loop=%v", extPlayer.Volume(), extPlayer.Muted(), extPlayer.Loop())
	}

	// Unmounting an attached controller must NOT close extPlayer.
	p.Set(show, false)
	p.Frame()
	if extPlayer.State() == ggau.Closed {
		t.Fatal("AttachController closed an externally-owned player on unmount")
	}

	p.AssertCleanClose(t)
}

func TestEngineStateDevicesAndEvents(t *testing.T) {
	t.Parallel()
	w := ggautest.NewWorld()
	eng := w.Engine(ggau.Config{})
	defer eng.Close()

	var engState *audio.EngineState
	var changeEvents atomic.Int32

	p := ggui.NewProbe(ggui.Component(func(b ggui.Build) ggui.Widget {
		engState = audio.NewEngineState(b, eng)
		audio.Subscribe(b, eng, func(_ ggui.UI, _ ggau.DevicesChanged) {
			changeEvents.Add(1)
		})
		return widget.Textf("Out: %d", ggui.Map(engState.Outputs(), func(l ggau.DeviceList) int { return len(l.Devices) }))
	}), ggui.Sz(200, 60))
	p.Frame()

	if !p.WaitFor(func() bool { return len(p.Read(engState.Outputs()).Devices) == 1 }, time.Second) {
		t.Fatalf("expected 1 initial output device, got %+v", p.Read(engState.Outputs()))
	}
	if !p.WaitFor(func() bool { return len(p.Read(engState.Inputs()).Devices) == 1 }, time.Second) {
		t.Fatalf("expected 1 initial input device, got %+v", p.Read(engState.Inputs()))
	}

	// Hot-plug a second speaker and verify reactive refresh.
	w.AddSpeaker("usb-dac")
	if !p.WaitFor(func() bool { return len(p.Read(engState.Outputs()).Devices) == 2 }, time.Second) {
		t.Fatalf("expected 2 output devices after AddSpeaker, got %+v", p.Read(engState.Outputs()))
	}
	if changeEvents.Load() == 0 {
		t.Fatal("expected Subscribe[DevicesChanged] to fire")
	}

	// Volume, Muted, Output two-way bindings.
	p.Set(engState.Volume(), 0.65)
	p.Set(engState.Muted(), true)
	p.Set(engState.Output(), "usb-dac")
	p.Frame()
	if math.Abs(eng.Volume()-0.65) > 1e-6 || !eng.Muted() || eng.Output() != "usb-dac" {
		t.Fatalf("engine state mismatch: vol=%.2f muted=%v out=%q", eng.Volume(), eng.Muted(), eng.Output())
	}

	p.AssertCleanClose(t)
}

func TestOpenAsyncClosesOnUnmountRace(t *testing.T) {
	t.Parallel()
	show := ggui.State(true)
	openEntered := make(chan struct{})
	releaseOpen := make(chan struct{})
	var closedCount atomic.Int32
	var doneCount atomic.Int32

	p := ggui.NewProbe(ggui.If(show, func() ggui.Widget {
		return ggui.Component(func(b ggui.Build) ggui.Widget {
			return ui.Button("Start", func(u ggui.UI) {
				audio.OpenAsync(
					u,
					"res-1",
					func(_ context.Context, id string) (string, error) {
						close(openEntered)
						<-releaseOpen
						return id, nil
					},
					func(string) {
						closedCount.Add(1)
					},
					func(_ ggui.UI, _ string, _ error) {
						doneCount.Add(1)
					},
				)
			})
		})
	}), ggui.Sz(200, 60))
	p.Frame()

	p.Tap("Start")
	<-openEntered

	// Release open so work succeeds and queues done on the UI post queue, then
	// flush the unmount BEFORE Frame() drains the post queue so UI.Async
	// suppresses done — exercising the exact post-open / pre-done leak window.
	close(releaseOpen)
	time.Sleep(15 * time.Millisecond)
	p.Set(show, false)
	p.Flush()
	p.Frame()

	deadline := time.Now().Add(time.Second)
	for closedCount.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(2 * time.Millisecond)
	}
	if got := closedCount.Load(); got != 1 {
		t.Fatalf("closedCount = %d (doneCount = %d), want closedCount=1", got, doneCount.Load())
	}
	if got := doneCount.Load(); got != 0 {
		t.Fatalf("doneCount = %d, want 0 after unmount", got)
	}

	p.AssertCleanClose(t)
}

func TestRecorderControllerLifecycleAndStopAfterUnmount(t *testing.T) {
	t.Parallel()
	w := ggautest.NewWorld()
	eng := w.Engine(ggau.Config{})
	defer eng.Close()

	show := ggui.State(true)
	pk := peaks.New(peaks.Config{})
	wavBuf := &seekableBytes{}
	wavWriter := wav.NewWriter(wavBuf)
	sink := ggau.Tee(pk, wavWriter)

	var recCtrl *audio.RecorderController

	p := ggui.NewProbe(ggui.If(show, func() ggui.Widget {
		return ggui.Component(func(b ggui.Build) ggui.Widget {
			recCtrl = audio.NewRecorderController(b, eng)
			return widget.Column(
				ui.Button("Rec", func(u ggui.UI) {
					recCtrl.Start(u, sink, ggau.RecordConfig{})
				}),
				ui.Button("Stop", func(u ggui.UI) {
					recCtrl.Stop(u)
				}),
				audio.LevelMeter(recCtrl).BindActive(recCtrl.Recording()).Name("MicLevel"),
				audio.Waveform(pk).Name("LiveWave"),
			).Gap(6)
		})
	}), ggui.Sz(320, 180))
	p.Strict()
	p.Frame()

	p.Tap("Rec")
	if !p.WaitFor(func() bool { return p.Read(recCtrl.Recording()) }, time.Second) {
		t.Fatalf("expected Recording=true, state=%v err=%v", p.Read(recCtrl.State()), p.Read(recCtrl.Err()))
	}

	// Feed 200ms of audio into the virtual microphone and step clocks together.
	micSamples := make([]float32, ggautest.Rate/5) // mono 200ms
	for i := range micSamples {
		micSamples[i] = 0.6 * float32(math.Sin(2*math.Pi*330*float64(i)/ggautest.Rate))
	}
	w.Microphone("").Feed(micSamples)
	audiotest.Advance(p, w, 200*time.Millisecond)

	if pk.Frames() == 0 {
		t.Fatal("expected live peaks to grow during recording")
	}
	if recCtrl.Level().Peak[0] == 0 {
		t.Fatal("expected non-zero recorder level during recording")
	}

	// Click Stop, then unmount immediately: Stop MUST still finish finalizing
	// the WAV header and closing peaks off the UI thread.
	activeRec := p.Read(recCtrl.Recorder())
	if activeRec == nil {
		t.Fatal("expected non-nil active recorder")
	}
	p.Tap("Stop")
	p.Set(show, false)
	p.Frame()

	select {
	case <-activeRec.Done():
	case <-time.After(time.Second):
		t.Fatal("expected recorder to finish Stop and close sinks even after unmount")
	}
	if !pk.Complete() {
		t.Fatal("expected peaks sink to be finalized by Stop even after unmount")
	}

	// Verify the finalized WAV buffer parses cleanly!
	rd, err := wav.NewReader(bytes.NewReader(wavBuf.Bytes()))
	if err != nil {
		t.Fatalf("finalized WAV invalid: %v", err)
	}
	if frames, ok := rd.Frames(); !ok || frames == 0 {
		t.Fatalf("finalized WAV frames = %d (ok=%v), want > 0", frames, ok)
	}

	p.AssertCleanClose(t)
}

func TestRecorderPermissionDenied(t *testing.T) {
	t.Parallel()
	w := ggautest.NewWorld()
	w.DenyMicrophone(true)
	eng := w.Engine(ggau.Config{})
	defer eng.Close()

	var recCtrl *audio.RecorderController
	p := ggui.NewProbe(ggui.Component(func(b ggui.Build) ggui.Widget {
		recCtrl = audio.NewRecorderController(b, eng)
		return ui.Button("Rec", func(u ggui.UI) {
			recCtrl.Start(u, peaks.New(peaks.Config{}), ggau.RecordConfig{})
		})
	}), ggui.Sz(200, 60))
	p.Frame()

	p.Tap("Rec")
	if !p.WaitFor(func() bool { return p.Read(recCtrl.State()) == audio.RecorderError }, time.Second) {
		t.Fatalf("expected RecorderError on denied mic, state=%v", p.Read(recCtrl.State()))
	}
	if !errors.Is(p.Read(recCtrl.Err()), ggau.ErrPermission) {
		t.Fatalf("err = %v, want ErrPermission", p.Read(recCtrl.Err()))
	}

	p.AssertCleanClose(t)
}

func TestSessionControllerLifecycle(t *testing.T) {
	t.Parallel()
	w := ggautest.NewWorld()
	w.SetEcho(ggau.EchoActive)
	eng := w.Engine(ggau.Config{})
	defer eng.Close()

	show := ggui.State(true)
	var callCtrl *audio.SessionController

	p := ggui.NewProbe(ggui.If(show, func() ggui.Widget {
		return ggui.Component(func(b ggui.Build) ggui.Widget {
			callCtrl = audio.NewSessionController(b, eng)
			return widget.Column(
				ui.Button("Join", func(u ggui.UI) {
					callCtrl.Connect(u, ggau.SessionConfig{Echo: ggau.EchoPreferred})
				}),
				ui.Button("Leave", callCtrl.Close),
				audio.LevelMeter(audio.LevelFunc(callCtrl.InputLevel)).BindActive(callCtrl.Open()).Name("CallIn"),
				audio.LevelMeter(audio.LevelFunc(callCtrl.OutputLevel)).BindActive(callCtrl.Open()).Name("CallOut"),
			).Gap(6)
		})
	}), ggui.Sz(280, 140))
	p.Strict()
	p.Frame()

	p.Tap("Join")
	if !p.WaitFor(func() bool { return p.Read(callCtrl.Open()) }, time.Second) {
		t.Fatalf("expected session Open=true, state=%v err=%v", p.Read(callCtrl.State()), p.Read(callCtrl.Err()))
	}
	if got := p.Read(callCtrl.Echo()); got != ggau.EchoActive {
		t.Fatalf("echo state = %v, want EchoActive", got)
	}

	p.Set(callCtrl.Muted(), true)
	p.Frame()
	sess := p.Read(callCtrl.Session())
	if sess == nil || !sess.Muted() {
		t.Fatal("expected session to be muted via Muted() binding")
	}

	// Unmounting closes the open session off the UI thread.
	p.Set(show, false)
	p.Frame()
	select {
	case <-sess.Done():
	case <-time.After(time.Second):
		t.Fatal("session was not closed on component unmount")
	}

	p.AssertCleanClose(t)
}

func TestWaveformScrubKeyboardSemanticsZoomAndBuildPeaks(t *testing.T) {
	t.Parallel()
	w := ggautest.NewWorld()
	eng := w.Engine(ggau.Config{})
	defer eng.Close()

	clip := makeToneClip(t, 1.0, 2, 0.7)
	zoomRange := ggui.State(audio.FrameRange{})

	var track *audio.Controller
	var loader *audio.PeaksLoader
	var lastSeek float64
	var seekMu sync.Mutex

	p := ggui.NewProbe(ggui.Component(func(b ggui.Build) ggui.Widget {
		track = audio.NewController(b, eng, clip.Source())
		loader = audio.BuildPeaks(b, clip.Source(), peaks.Config{Resolution: 512})
		return widget.Column(
			audio.Waveform(loader.Peaks()).
				Controller(track).
				Clip(clip).
				BindRange(zoomRange).
				SplitStereo().
				OnSeek(func(f float64) {
					seekMu.Lock()
					lastSeek = f
					seekMu.Unlock()
				}).
				Height(72).
				Name("TrackWave"),
			audio.Waveform(loader.Peaks()).Height(32).Name("StaticWave"),
		).Gap(8)
	}), ggui.Sz(320, 140))
	p.Frame()

	if !p.WaitFor(func() bool { return p.Read(loader.Done()) }, time.Second) {
		t.Fatalf("BuildPeaks did not finish: err=%v", p.Read(loader.Err()))
	}
	// Not before: Strict paints a frame twice to compare the two, and peaks
	// still being built in the background may grow between them.
	p.Strict()
	p.Frame()
	if loader.Peaks().Frames() != ggautest.Rate {
		t.Fatalf("peaks frames = %d, want %d", loader.Peaks().Frames(), ggautest.Rate)
	}

	// Verify accessibility roles: interactive waveform is RoleSlider, static is RoleImage.
	waveRect, ok := p.FindRole(ggui.RoleSlider, "TrackWave")
	if !ok {
		t.Fatal("TrackWave RoleSlider not found")
	}
	if _, ok := p.Semantics().Find(ggui.RoleImage, "StaticWave"); !ok {
		t.Fatal("StaticWave RoleImage not found")
	}

	// Click in the middle of TrackWave to seek to ~0.5.
	p.Click(waveRect.Center())
	audiotest.Advance(p, w, 20*time.Millisecond)
	seekMu.Lock()
	gotSeek := lastSeek
	seekMu.Unlock()
	if gotSeek < 0.45 || gotSeek > 0.55 {
		t.Fatalf("waveform click seek = %.3f, want ~0.5", gotSeek)
	}

	// Keyboard arrow increments from focused waveform.
	p.Type(ggui.Mods{}, ggui.KeyArrowRight)
	audiotest.Advance(p, w, 20*time.Millisecond)
	seekMu.Lock()
	afterKey := lastSeek
	seekMu.Unlock()
	if afterKey <= gotSeek {
		t.Fatalf("expected arrow right to advance seek: before=%.3f after=%.3f", gotSeek, afterKey)
	}

	// Semantic ActionSetValue.
	node, ok := p.Semantics().Find(ggui.RoleSlider, "TrackWave")
	if !ok {
		t.Fatal("TrackWave semantic node missing")
	}
	p.PerformAction(node.ID, ggui.SemanticsAction{Kind: ggui.ActionSetValue, Num: 0.25})
	audiotest.Advance(p, w, 20*time.Millisecond)
	seekMu.Lock()
	afterAct := lastSeek
	seekMu.Unlock()
	if math.Abs(afterAct-0.25) > 0.02 {
		t.Fatalf("ActionSetValue seek = %.3f, want 0.25", afterAct)
	}

	// Zoom tightly below Peaks.Resolution (e.g. 200 frames across 320px) to exercise Clip exact-sample path.
	p.Set(zoomRange, audio.FrameRange{From: 1000, To: 1200})
	p.Frame()

	p.AssertCleanClose(t)
}

func TestLevelMeterVerticalLinearAndActiveGate(t *testing.T) {
	t.Parallel()
	var lvl atomic.Uint64
	setLevel := func(peak, rms float32) {
		lvl.Store(uint64(math.Float32bits(peak))<<32 | uint64(math.Float32bits(rms)))
	}
	src := audio.LevelFunc(func() ggau.Level {
		v := lvl.Load()
		pk := math.Float32frombits(uint32(v >> 32))
		rms := math.Float32frombits(uint32(v))
		return ggau.Level{Peak: [2]float32{pk, pk * 0.5}, RMS: [2]float32{rms, rms * 0.5}}
	})
	active := ggui.State(true)

	p := ggui.NewProbe(widget.Row(
		audio.LevelMeter(src).BindActive(active).Name("Horiz"),
		audio.LevelMeter(src).Vertical().Mono().Linear().BindActive(active).Name("Vert"),
	).Gap(12), ggui.Sz(240, 140))
	p.Strict()
	p.Frame()

	setLevel(0.85, 0.55)
	p.Advance(33 * time.Millisecond)

	if _, ok := p.Semantics().Find(ggui.RoleProgress, "Horiz"); !ok {
		t.Fatal("Horiz LevelMeter RoleProgress not found")
	}
	if _, ok := p.Semantics().Find(ggui.RoleProgress, "Vert"); !ok {
		t.Fatal("Vert LevelMeter RoleProgress not found")
	}

	// Drop signal to silence and turn active=false; decay and strict partial
	// repaints should settle cleanly with zero diagnostics.
	setLevel(0, 0)
	p.Set(active, false)
	for range 80 {
		p.Advance(33 * time.Millisecond)
	}
	if !p.Settle(time.Second) {
		t.Fatal("expected inactive decayed meter to settle cleanly")
	}

	p.AssertCleanClose(t)
}

func TestCanceledScrubResumesProgress(t *testing.T) {
	for _, mode := range []string{"Slider", "Waveform"} {
		for _, cause := range []string{"modal", "blur"} {
			t.Run(mode+"/"+cause, func(t *testing.T) {
				w := ggautest.NewWorld()
				eng := w.Engine(ggau.Config{})
				defer eng.Close()
				clip := makeToneClip(t, 1, 2, 0.5)
				var track *audio.Controller
				p := ggui.NewWindowProbe(func() ggui.Widget {
					return ggui.Component(func(b ggui.Build) ggui.Widget {
						track = audio.NewController(b, eng, clip.Source())
						if mode == "Slider" {
							return ui.Slider(track.Progress(), 0, 1).Step(0).OnCommit(track.SeekProgress)
						}
						return audio.Waveform(nil).Controller(track).Clip(clip).Height(40)
					})
				}, ggui.Sz(300, 40))
				defer p.Close()
				p.Step(0)
				do := func(fn ggui.Action) {
					p.Window().Post(func() { ggui.RunAction(fn) })
					p.Step(0)
				}
				progress := func() (v float64) {
					do(func(u ggui.UI) { v = u.Peek(track.Progress()) })
					return v
				}
				do(track.Play)
				w.Advance(100 * time.Millisecond)
				p.Step(100 * time.Millisecond)
				at := ggui.Pt(225, 16)
				p.Press(at)
				p.Step(0)
				if preview := progress(); preview < 0.65 {
					t.Fatalf("scrub did not start: %f", preview)
				}
				if cause == "modal" {
					do(func(u ggui.UI) {
						u.Present(ggui.NewOverlay(ggui.OverlaySpec{Modal: true, Build: func(func()) ggui.Widget { return widget.Text("modal") }}))
					})
				} else {
					p.SetFocused(false)
				}
				p.Release(at)
				p.Step(0)
				after := progress()
				w.Advance(100 * time.Millisecond)
				p.Step(100 * time.Millisecond)
				if got := progress(); after > 0.15 || got <= after || got > 0.3 {
					t.Fatalf("playhead after cancellation: %.2f -> %.2f", after, got)
				}
			})
		}
	}
}
