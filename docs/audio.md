# Audio (`ggui/audio`)

[Documentation](README.md) · [Examples](../examples/audio) · [Testing](testing.md)

Play, record, meter, and draw waveforms in GGUI using
[`github.com/ggstaxx/ggau`](https://github.com/ggstaxx/ggau), without cgo.

`github.com/ironpark/ggui/audio` is an optional package built strictly on
ggui's public API. Applications that do not import it link no audio code.

## Playback

Bind a `*ggau.Engine` and any `ggau.Source` (WAV, FLAC, MP3, Ogg Vorbis, Ogg Opus, AAC, or an
in-memory `*ggau.Clip`) to a component with `audio.NewController`:

```go
eng := ggau.New(ggau.Config{})
defer eng.Close()

// Inside a ggui.Component(func(b ggui.Build) ggui.Widget { ... }):
track := audio.NewController(b, eng, src) // closed off the UI thread on unmount
ui.Button("Play", track.Toggle)
ui.Slider(track.Progress(), 0, 1).Step(0).OnCommit(track.SeekProgress)
```

- **Visibility-gated pacing:** `Progress()`, `Waveform`, and `LevelMeter` use
  `ggui.Paced` (not `PacedDecorative` and not `Host.OnFrame`), so off-screen,
  hidden, or paused controls wake zero frames while active audio keeps updating
  even under `IdleMotion`.
- **Drag preview without jitter:** Dragging a `ui.Slider` bound to
  `track.Progress()` updates the preview position smoothly without fighting
  playback and performs a single `Seek` when `OnCommit(track.SeekProgress)`
  fires. Canceling a slider or waveform drag restores the live playhead
  without seeking. A custom scrubber can call `track.CancelScrub(u)` on
  `PointerCancel`.
- **App-scoped players:** Use `audio.AttachController(b, eng, player)` or
  `audio.AttachPlayer(app.Port(), eng, player)` to observe a player whose
  lifetime outlives individual windows or views.
- **Text-only playheads:** If a screen displays `track.Position()` without a
  `Slider` or `Waveform`, include `track.Ticker()` alongside it.
- **Browser autoplay (`js/wasm`):** When a browser blocks audio before user
  interaction, `track.Blocked()` and `engState.Blocked()` become `true`. Calling
  `track.Play` or `track.Toggle` from a click/key handler retries and clears
  the flag.

## Waveforms and level meters

```go
wave := audio.BuildPeaks(b, clip.Source(), peaks.Config{})
audio.Waveform(wave.Peaks()).
	Controller(track).
	Clip(clip).     // optional: exact sample rendering when zoomed past bucket size
	SplitStereo().  // optional: upper/lower L/R lanes
	Height(80)

audio.LevelMeter(eng).BindActive(track.Playing())
```

- `Waveform` supports live-growing `*peaks.Peaks` (from `peaks.New` during
  recording or `audio.BuildPeaks` in the background), click/drag/keyboard
  scrubbing (`RoleSlider`), zooming via `.Range(from, to)` / `.BindRange`, and
  exact sub-bucket sample rendering when `.Clip(clip)` is provided.
- `LevelMeter` accepts any `audio.LevelSource` (`*ggau.Engine`,
  `*ggau.Recorder`, `*ggau.Bus`, `*audio.RecorderController`, or
  `audio.LevelFunc(call.InputLevel)`), with horizontal/vertical layout,
  stereo/mono bars, dB or linear scale, and smooth peak-hold decay.

## Recording and voice calls

Opening a microphone or duplex call session can block while the OS waits for
permission or hardware. `audio.RecorderController`, `audio.SessionController`,
and the low-level helpers `audio.OpenSession`, `audio.StartRecording`, and
`audio.OpenAsync` open streams through `UI.Async` and guarantee that a stream
opened just as its component unmounts is closed off the UI thread without
leaking.

- `RecorderController.Stop(u)` runs `rec.Stop()` off the UI thread and lets it
  finish flushing/finalizing sinks (such as WAV headers) even if the component
  unmounts while stopping.
- `NewEngineState(b, eng)` (or `WatchEngine(app.Port(), eng)`) mirrors
  `Outputs()`, `Inputs()` (including `DeviceList.Incomplete` in browsers),
  `Volume()`, `Muted()`, `Output()`, `Blocked()`, and `LastError()` onto the UI
  thread via `Port.Post`.

## macOS microphone permissions

Add `NSMicrophoneUsageDescription` under `[macos.plist]` in `ggui.toml`:

```toml
[macos.plist]
NSMicrophoneUsageDescription = "This app records microphone audio."
```

When signing with hardened runtime, also specify an entitlements plist via
`macos.entitlements` containing `com.apple.security.device.audio-input`.

## Deterministic tests (`ggui/audio/audiotest`)

Drive `ggautest.World` and `ggui.Probe` together without audio hardware:

```go
w := ggautest.NewWorld()
eng := w.Engine(ggau.Config{})
defer eng.Close()

p := ggui.NewProbe(view, ggui.Sz(320, 140))
defer p.Close()

p.Tap("Play")
audiotest.Advance(p, w, 250*time.Millisecond)
```
