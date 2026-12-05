package ggui

import (
	"errors"
	"image"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"weak"

	"github.com/ironpark/ggui/internal/platform/filedrag"
	"github.com/ironpark/ggui/internal/platform/remotedisplay"
	"github.com/ironpark/ggui/platform"
	"github.com/ironpark/ggwd/native"
)

var (
	// ErrNoDragGesture is returned by Window.StartFileDrag when no active
	// primary pointer press is in progress on the window.
	ErrNoDragGesture = errors.New("ggui: file drag requires an active pointer press")
	// ErrDragActive is returned by StartFileDrag when an outbound file drag is
	// already in progress on the host.
	ErrDragActive = errors.New("ggui: a file drag is already in progress")
)

// FileDrag describes an outbound OS file drag (copy-only).
//
// Pass a FileDrag directly to StartFileDrag / Window.StartFileDrag inside a
// pointer handler, or pass a FileDrag (or *FileDrag) as the value of
// widget.DragSource so moving past the drag threshold promotes automatically
// into a native OS file drag:
//
//	widget.DragSource(row, ggui.FileDrag{
//		Paths: []string{item.Path},
//		OnEnd: func(dropped bool) { ... },
//	})
type FileDrag struct {
	// Paths are files or directories to drag out (resolved to absolute paths; must exist).
	Paths []string
	// Icon is an optional preview image; nil uses the platform default file icon.
	Icon image.Image
	// OnEnd is called on the UI thread exactly once when an accepted drag ends.
	// dropped is true when a drop target accepted the copy.
	// Never called if StartFileDrag returned a non-nil error.
	OnEnd func(dropped bool)
}

// FileDragHost is the optional sub-interface of Window and Probe for starting
// outbound OS file drags from widgets without growing Host.
type FileDragHost interface {
	StartFileDrag(d FileDrag) error
}

var (
	_ FileDragHost = (*App)(nil)
	_ FileDragHost = (*Window)(nil)
	_ FileDragHost = (*Probe)(nil)
)

// StartFileDrag starts an outbound OS file drag on the active Host (Window or
// Probe). It is a convenience for widgets and pointer handlers that do not hold
// a *Window directly; outside any running host it returns platform.ErrNotRunning.
func StartFileDrag(d FileDrag) error {
	h, ok := LookupHost()
	if !ok {
		return platform.ErrNotRunning
	}
	fh, ok := h.(FileDragHost)
	if !ok || fh == nil {
		return platform.ErrUnsupported
	}
	return fh.StartFileDrag(d)
}

type windowFileDragState struct {
	active bool
}

type probeFileDragState struct {
	active bool
	drags  []FileDrag
}

var (
	windowFileDragsMu sync.Mutex
	windowFileDrags   = map[*Window]*windowFileDragState{}

	probeFileDragsMu sync.Mutex
	probeFileDrags   = map[weak.Pointer[Probe]]*probeFileDragState{}
)

func getProbeFileDragState(p *Probe, create bool) *probeFileDragState {
	wp := weak.Make(p)
	st := probeFileDrags[wp]
	if st == nil && create {
		st = &probeFileDragState{}
		probeFileDrags[wp] = st
		runtime.AddCleanup(p, func(k weak.Pointer[Probe]) {
			probeFileDragsMu.Lock()
			delete(probeFileDrags, k)
			probeFileDragsMu.Unlock()
		}, wp)
	}
	return st
}

func init() {
	registerWindowReleasingHook(func(w *Window) {
		windowFileDragsMu.Lock()
		delete(windowFileDrags, w)
		windowFileDragsMu.Unlock()
	})
}

// validateFileDragPaths verifies that paths is non-empty, contains no empty
// entries, resolves each entry to an absolute path, and confirms each exists
// via os.Lstat (without following symlinks).
func validateFileDragPaths(paths []string) ([]string, error) {
	if len(paths) == 0 {
		return nil, errors.New("ggui: file drag requires at least one path")
	}
	resolved := make([]string, len(paths))
	for i, p := range paths {
		if p == "" {
			return nil, errors.New("ggui: file drag path must not be empty")
		}
		abs, err := filepath.Abs(p)
		if err != nil {
			return nil, err
		}
		if _, err := os.Lstat(abs); err != nil {
			return nil, err
		}
		resolved[i] = abs
	}
	return resolved, nil
}

// StartFileDrag initiates an asynchronous copy-only OS file drag from w.
//
// Validation and platform readiness checks run synchronously; if StartFileDrag
// returns a non-nil error, d.OnEnd is never called. Otherwise StartFileDrag
// returns nil immediately and invokes d.OnEnd exactly once on the UI thread
// when the OS drag completes.
func (w *Window) StartFileDrag(d FileDrag) error {
	return w.startFileDrag(d, false)
}

func (w *Window) startPromotedFileDrag(d FileDrag) error {
	return w.startFileDrag(d, true)
}

func (w *Window) startFileDrag(d FileDrag, promoted bool) error {
	if remotedisplay.On() {
		return platform.ErrUnsupported
	}
	if w == nil || w.Closed() {
		return platform.ErrNotRunning
	}
	nw := w.window.Load()
	if nw == nil {
		return platform.ErrNotRunning
	}
	paths, err := validateFileDragPaths(d.Paths)
	if err != nil {
		return err
	}
	icon := d.Icon
	onEnd := d.OnEnd

	windowFileDragsMu.Lock()
	if st := windowFileDrags[w]; st != nil && st.active {
		windowFileDragsMu.Unlock()
		return ErrDragActive
	}
	windowFileDragsMu.Unlock()

	hasPress := promoted ||
		w.input.dispatchingLeftDown ||
		(w.input.pressed != nil && w.input.pressedBtn == MouseButtonLeft) ||
		w.input.drag != nil ||
		native.MouseDownEvent(nw) != 0
	if !hasPress {
		return ErrNoDragGesture
	}

	windowFileDragsMu.Lock()
	st := windowFileDrags[w]
	if st == nil {
		st = &windowFileDragState{}
		windowFileDrags[w] = st
	}
	if st.active {
		windowFileDragsMu.Unlock()
		return ErrDragActive
	}
	st.active = true
	windowFileDragsMu.Unlock()

	var once sync.Once
	app := w.app
	finish := func(dropped bool) {
		once.Do(func() {
			windowFileDragsMu.Lock()
			if cur := windowFileDrags[w]; cur != nil {
				cur.active = false
			}
			windowFileDragsMu.Unlock()
			if onEnd == nil {
				return
			}
			if app != nil {
				app.postApp(func() { onEnd(dropped) })
			} else {
				w.Post(func() { onEnd(dropped) })
			}
		})
	}

	if err := filedrag.Start(nw, paths, icon, finish); err != nil {
		windowFileDragsMu.Lock()
		if cur := windowFileDrags[w]; cur != nil {
			cur.active = false
		}
		windowFileDragsMu.Unlock()
		if errors.Is(err, filedrag.ErrNoDragGesture) {
			return ErrNoDragGesture
		}
		if errors.Is(err, filedrag.ErrDragInProgress) {
			return ErrDragActive
		}
		return err
	}

	w.input.cancelAppDrag()
	w.input.releasePress(w.pos, w.keyboard.Mods())
	return nil
}

// StartFileDrag validates d, records it for FileDrags, clears any in-app
// pointer press or drag state, and schedules asynchronous completion via Post.
func (p *Probe) StartFileDrag(d FileDrag) error {
	if p == nil {
		return platform.ErrNotRunning
	}
	p.postMu.Lock()
	closed := p.closed
	p.postMu.Unlock()
	if closed {
		return platform.ErrNotRunning
	}

	paths, err := validateFileDragPaths(d.Paths)
	if err != nil {
		return err
	}
	icon := d.Icon
	onEnd := d.OnEnd

	probeFileDragsMu.Lock()
	st := getProbeFileDragState(p, true)
	if st.active {
		probeFileDragsMu.Unlock()
		return ErrDragActive
	}
	st.active = true
	probeFileDragsMu.Unlock()

	p.input.cancelAppDrag()
	p.input.releasePress(p.pointer, Mods{})

	snapPaths := slices.Clone(paths)
	var once sync.Once
	queued := p.tryPost(func() {
		once.Do(func() {
			probeFileDragsMu.Lock()
			if cur := getProbeFileDragState(p, false); cur != nil {
				cur.active = false
			}
			probeFileDragsMu.Unlock()
			if p.hasPointer && (Rect{Size: p.size}).Contains(p.pointer) {
				p.input.dispatchDrop(frameInput{pos: p.pointer, drop: droppedPaths(snapPaths)})
			}
			if onEnd != nil {
				onEnd(true)
			}
		})
	})
	if !queued {
		probeFileDragsMu.Lock()
		if cur := getProbeFileDragState(p, false); cur != nil {
			cur.active = false
		}
		probeFileDragsMu.Unlock()
		return platform.ErrNotRunning
	}
	probeFileDragsMu.Lock()
	if cur := getProbeFileDragState(p, false); cur != nil {
		cur.drags = append(cur.drags, FileDrag{
			Paths: snapPaths,
			Icon:  icon,
			OnEnd: onEnd,
		})
	}
	probeFileDragsMu.Unlock()
	return nil
}

// FileDrags returns a snapshot of every accepted StartFileDrag call recorded
// on p, in order.
func (p *Probe) FileDrags() []FileDrag {
	if p == nil {
		return nil
	}
	probeFileDragsMu.Lock()
	defer probeFileDragsMu.Unlock()
	st := getProbeFileDragState(p, false)
	if st == nil || len(st.drags) == 0 {
		return nil
	}
	out := make([]FileDrag, len(st.drags))
	for i, d := range st.drags {
		d.Paths = slices.Clone(d.Paths)
		out[i] = d
	}
	return out
}

func fileDragValue(v any) (FileDrag, bool) {
	switch d := v.(type) {
	case FileDrag:
		return d, true
	case *FileDrag:
		if d != nil {
			return *d, true
		}
	}
	return FileDrag{}, false
}

func promoteFileDrag(src Draggable, fd FileDrag) {
	h, ok := LookupHost()
	if !ok {
		src.DragEnded(false)
		return
	}
	host, ok := h.(FileDragHost)
	if !ok || host == nil {
		src.DragEnded(false)
		return
	}
	origEnd := fd.OnEnd
	fd.OnEnd = func(dropped bool) {
		if origEnd != nil {
			origEnd(dropped)
		}
		src.DragEnded(dropped)
	}
	var err error
	if w, ok := host.(*Window); ok {
		err = w.startPromotedFileDrag(fd)
	} else {
		err = host.StartFileDrag(fd)
	}
	if err != nil {
		src.DragEnded(false)
	}
}
