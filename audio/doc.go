// Package audio integrates github.com/ggstaxx/ggau with ggui.
//
// It is an optional package built strictly on ggui's public API so applications
// that do not import github.com/ironpark/ggui/audio link no audio code.
//
// Playback:
//
//	track := audio.NewController(b, eng, src) // closed on unmount
//	ui.Button("Play", track.Toggle)
//	ui.Slider(track.Progress(), 0, 1).Step(0).OnCommit(track.SeekProgress)
//	audio.Waveform(pk).Controller(track)
//	audio.LevelMeter(eng)
//
// Engine, device, and event state:
//
//	engState := audio.NewEngineState(b, eng) // or audio.WatchEngine(app.Port(), eng)
//	// engState.Outputs(), engState.Inputs(), engState.Blocked(), engState.Volume()
//
// Recording and voice calls open microphones asynchronously and guarantee that
// a stream opened just as its owning component unmounts is closed off the UI
// thread without leaking:
//
//	rec := audio.NewRecorderController(b, eng)
//	call := audio.NewSessionController(b, eng)
//
// On macOS, add NSMicrophoneUsageDescription under [macos.plist] in ggui.toml
// and include com.apple.security.device.audio-input in macos.entitlements when
// signing with hardened runtime.
package audio
