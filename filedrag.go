package ggui

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"sync"

	"github.com/ggstaxx/ggwd"
	"github.com/ggstaxx/ggwd/native"
	"github.com/ironpark/ggui/internal/platform/filedrag"
	"github.com/ironpark/ggui/internal/platform/remotedisplay"
	"github.com/ironpark/ggui/platform"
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

type probeFileDragState struct {
	active bool
	drags  []FileDrag
}

func (p *Probe) fileDragStateLocked(create bool) *probeFileDragState {
	if p.fileDrag == nil && create {
		p.fileDrag = &probeFileDragState{}
	}
	return p.fileDrag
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

var (
	remoteFileDragSupported = ggwd.RemoteFileDragSupported
	startRemoteFileDrag     = ggwd.StartRemoteFileDrag
)

func (w *Window) startFileDrag(d FileDrag, promoted bool) error {
	if w == nil || w.Closed() {
		return platform.ErrNotRunning
	}
	nw := w.window.Load()
	if nw == nil {
		return platform.ErrNotRunning
	}
	remote := remotedisplay.On()
	if remote && !remoteFileDragSupported() {
		return platform.ErrUnsupported
	}
	paths, err := validateFileDragPaths(d.Paths)
	if err != nil {
		return err
	}
	icon := d.Icon
	onEnd := d.OnEnd

	if w.fileDragActive.Load() {
		return ErrDragActive
	}

	hasPress := promoted ||
		w.input.dispatchingLeftDown ||
		(w.input.pressed != nil && w.input.pressedBtn == MouseButtonLeft) ||
		w.input.drag != nil ||
		(!remote && native.MouseDownEvent(nw) != 0)
	if !hasPress {
		return ErrNoDragGesture
	}

	if !w.fileDragActive.CompareAndSwap(false, true) {
		return ErrDragActive
	}

	var once sync.Once
	app := w.app
	finish := func(dropped bool) {
		once.Do(func() {
			w.fileDragActive.Store(false)
			if onEnd == nil {
				return
			}
			if app != nil {
				app.postHandler(func() { onEnd(dropped) })
			} else {
				w.Post(func() { onEnd(dropped) })
			}
		})
	}

	if remote {
		var iconPNG []byte
		if icon != nil {
			b := icon.Bounds()
			if b.Dx() > 0 && b.Dy() > 0 {
				var buf bytes.Buffer
				if encErr := png.Encode(&buf, icon); encErr == nil {
					iconPNG = buf.Bytes()
				}
			}
		}
		status, err := startRemoteFileDrag(nw, paths, iconPNG, finish)
		if err != nil || status != ggwd.RemoteFileDragOK {
			w.fileDragActive.Store(false)
			switch status {
			case ggwd.RemoteFileDragNoGesture:
				return ErrNoDragGesture
			case ggwd.RemoteFileDragInProgress:
				return ErrDragActive
			case ggwd.RemoteFileDragUnsupported:
				return platform.ErrUnsupported
			}
			if err != nil {
				if errors.Is(err, errors.ErrUnsupported) {
					return platform.ErrUnsupported
				}
				return err
			}
			return errors.New("ggui: remote file drag failed")
		}
		w.input.cancelAppDrag()
		w.input.releasePress(w.pos, w.keyboard.Mods())
		return nil
	}

	if err := filedrag.Start(nw, paths, icon, finish); err != nil {
		w.fileDragActive.Store(false)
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

	p.fileDragMu.Lock()
	st := p.fileDragStateLocked(true)
	if st.active {
		p.fileDragMu.Unlock()
		return ErrDragActive
	}
	st.active = true
	p.fileDragMu.Unlock()

	p.input.cancelAppDrag()
	p.input.releasePress(p.pointer, Mods{})

	snapPaths := slices.Clone(paths)
	var once sync.Once
	queued := p.tryPost(func() {
		once.Do(func() {
			p.fileDragMu.Lock()
			if cur := p.fileDragStateLocked(false); cur != nil {
				cur.active = false
			}
			p.fileDragMu.Unlock()
			if p.hasPointer && (Rect{Size: p.size}).Contains(p.pointer) {
				p.input.dispatchDrop(frameInput{pos: p.pointer, drop: droppedPaths(snapPaths)})
			}
			if onEnd != nil {
				onEnd(true)
			}
		})
	})
	if !queued {
		p.fileDragMu.Lock()
		if cur := p.fileDragStateLocked(false); cur != nil {
			cur.active = false
		}
		p.fileDragMu.Unlock()
		return platform.ErrNotRunning
	}
	p.fileDragMu.Lock()
	if cur := p.fileDragStateLocked(false); cur != nil {
		cur.drags = append(cur.drags, FileDrag{
			Paths: snapPaths,
			Icon:  icon,
			OnEnd: onEnd,
		})
	}
	p.fileDragMu.Unlock()
	return nil
}

// FileDrags returns a snapshot of every accepted StartFileDrag call recorded
// on p, in order.
func (p *Probe) FileDrags() []FileDrag {
	if p == nil {
		return nil
	}
	p.fileDragMu.Lock()
	defer p.fileDragMu.Unlock()
	st := p.fileDragStateLocked(false)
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
