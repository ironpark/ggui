package dev

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/ironpark/ggui/cmd/ggui/internal/gotool"
	"github.com/ironpark/ggui/cmd/ggui/internal/termui"
	"github.com/ironpark/ggui/cmd/ggui/internal/viewer"
)

// RemoteTag is the build tag that links ggwd's remote backend into the
// app: with it, and the viewer's socket in its environment, the app shows
// its window in the viewer; without the socket it opens its own.
const RemoteTag = "ggwd_remote"

// A Display shows the app's window in a viewer, a process of its own
// whose window stays while the app is rebuilt and restarted: remote
// display. It is the fourth piece of the loop, beside the watcher, the
// builder and the runner, and knows nothing of them either.
type Display interface {
	// Start starts a viewer, building it first if it must, and returns
	// once it is ready for an app. An error means there is none to have
	// and the app opens its own window.
	Start(ctx context.Context) (Viewer, error)
	// Stale reports whether changes to paths, which built, call for
	// another viewer: one built from what they changed.
	Stale(ctx context.Context, paths []string) bool
}

// A Viewer is a running viewer.
type Viewer interface {
	// Socket is what the app finds in its environment to connect to.
	Socket() string
	Send(viewer.Command) error
	// Events delivers what the viewer says, and is closed once it exited.
	Events() <-chan viewer.Event
	// Exited describes how a viewer whose Events closed exited.
	Exited() string
	// Stop ends the viewer, killing it if it has not after timeout.
	Stop(timeout time.Duration)
}

// Bundler packages an executable into a platform application bundle (such as
// a macOS Name.dev.app) before it is started, and signs standalone binaries
// when a running viewer holds the bundle itself.
type Bundler interface {
	// Dir is the directory holding the bundle, ignored by the file watcher.
	Dir() string
	// Stage updates the bundle with exe and any companion helper executables
	// (refreshing Info.plist and icon only when missing or changed), re-signs
	// it, and returns the executable path inside the bundle to run with proc.Start.
	Stage(ctx context.Context, exe string, helpers ...string) (staged string, warnings []string, err error)
	// SignBinary signs an executable running outside the bundle (the app
	// process in remote display mode, while the viewer runs inside the bundle).
	SignBinary(ctx context.Context, exe string) error
	// NeedsRefresh reports whether bundle metadata or icon changed since the
	// last Stage, so a running viewer holding the bundle should restart.
	NeedsRefresh(changedPaths []string) bool
}

// RemoteDisplay is the Display of ggviewer, built from the project's
// module graph and kept in a cache.
type RemoteDisplay struct {
	Dir      string // the project's directory, where the go command runs
	CacheDir string // where the viewer's binaries are kept
	// Tags are build tags passed when building ggviewer (for example
	// "ggfxzig" when the Zig native renderer is enabled).
	Tags   []string
	Stderr io.Writer
	Log    io.Writer // ggui's own messages
	// Exe, when set, is the viewer to run instead of the project's: one
	// being worked on, from GGUI_VIEWER.
	Exe string
	// Bundle, when set (on macOS), stages the viewer executable inside
	// <bundle-dir>/<Name>.dev.app so the viewer carries the app's Dock icon,
	// menu bar name and Info.plist.
	Bundle Bundler

	bin  *viewer.Binary
	next *viewer.Binary // a binary Stale found, to start next
	proj string
}

// Start resolves the viewer of the project's module graph, builds it if
// the cache does not have it and starts it.
func (d *RemoteDisplay) Start(ctx context.Context) (Viewer, error) {
	if d.proj == "" {
		d.proj = d.Dir
		if env, err := gotool.Env(ctx, d.Dir, nil, "GOMOD"); err == nil {
			if m := env["GOMOD"]; filepath.IsAbs(m) {
				d.proj = filepath.Dir(m)
			}
		}
	}
	say := termui.For(d.Log).Prefixed("ggui")
	if d.Exe != "" {
		runExe, err := d.stage(ctx, say, d.Exe)
		if err != nil {
			return nil, err
		}
		p, err := viewer.Start(ctx, runExe, viewer.Options{Project: d.proj, Stderr: d.Stderr})
		if err != nil {
			return nil, fmt.Errorf("the viewer %s did not start: %w", d.Exe, err)
		}
		return p, nil
	}
	b := d.next
	d.next = nil
	if b == nil {
		var err error
		if b, err = viewer.Resolve(ctx, d.Dir, d.CacheDir, d.Tags...); err != nil {
			return nil, err
		}
	}
	if err := ensureViewer(ctx, say, b); err != nil {
		return nil, err
	}
	runExe, err := d.stage(ctx, say, b.Path)
	if err != nil {
		return nil, err
	}
	p, err := viewer.Start(ctx, runExe, viewer.Options{Project: d.proj, Stderr: d.Stderr})
	if err != nil {
		return nil, fmt.Errorf("the viewer did not start: %w", err)
	}
	d.bin = b
	return p, nil
}

// stage puts the viewer exe in the bundle, when there is a Bundle, and
// returns the executable to run.
func (d *RemoteDisplay) stage(ctx context.Context, say *termui.Output, exe string) (string, error) {
	if d.Bundle == nil {
		return exe, nil
	}
	staged, warnings, err := d.Bundle.Stage(ctx, exe)
	for _, w := range warnings {
		say.Warn("%s", w)
	}
	if err != nil {
		return "", fmt.Errorf("preparing the viewer bundle: %w", err)
	}
	return staged, nil
}

// ensureViewer builds the viewer b when the cache does not have it yet,
// and says how long that took.
func ensureViewer(ctx context.Context, say *termui.Output, b *viewer.Binary) error {
	// No app runs while the viewer is built, so its step may animate.
	var s *termui.Step
	if _, err := os.Stat(b.Path); err != nil {
		s = say.Step("building the viewer, once for these versions of ggui, ggwd and ggfx", termui.NoElapsed())
	}
	start := time.Now()
	b.Stderr = say
	built, err := b.Ensure(ctx)
	if err != nil {
		s.Stop()
		return err
	}
	if built {
		msg := fmt.Sprintf("built the viewer in %s; later sessions find it in %s", time.Since(start).Round(time.Millisecond), filepath.Dir(b.Path))
		if s != nil {
			s.Done(msg)
		} else {
			say.Success("%s", msg)
		}
	}
	s.Stop()
	return nil
}

// Stale resolves the viewer again when paths may change it, and reports
// whether that makes another binary or requires refreshing the viewer bundle.
func (d *RemoteDisplay) Stale(ctx context.Context, paths []string) bool {
	bundleStale := d.Bundle != nil && d.Bundle.NeedsRefresh(paths)
	if d.bin != nil && (d.bin.Affects(paths) || !slices.Equal(d.bin.Tags, d.Tags)) {
		b, err := viewer.Resolve(ctx, d.Dir, d.CacheDir, d.Tags...)
		if err == nil && b.Key != d.bin.Key {
			d.next = b
			return true
		}
	}
	if bundleStale {
		d.next = d.bin
		return true
	}
	return false
}
