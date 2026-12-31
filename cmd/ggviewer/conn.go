//go:build (unix && !ios && !android) || windows

package main

import (
	"fmt"
	"log"
	"net"
	"slices"
	"sync"
	"time"

	"github.com/ggstaxx/ggwd"
	"github.com/ggstaxx/ggwd/remote"
)

// handshakeTimeout is how long an app that connected has to say hello
// and describe its window.
const handshakeTimeout = 5 * time.Second

// pendingBatch pairs a received batch with the shared memory mapping that was
// active when it arrived, so replacing shm does not corrupt or unmap memory
// still needed by queued batches.
type pendingBatch struct {
	batch *remote.Batch
	shm   []byte
}

// app is an app process attached to the viewer.
type app struct {
	id        int
	pid       int
	conn      *remote.Conn
	opts      remote.OpenWindow
	monGen    uint64
	colorMode uint8

	mu      sync.Mutex
	shm     []byte
	oldShm  [][]byte // replaced, to unmap on the main thread after replay
	pending []pendingBatch

	// shown reports that a frame of the app's was shown. Main thread only.
	shown bool
}

// handshake welcomes an app, exchanges v6 handshake messages (Hello, Monitors,
// SystemColorMode), and reads the app's first OpenWindow.
func (v *session) handshake(c *net.UnixConn) (*app, error) {
	_ = c.SetDeadline(time.Now().Add(handshakeTimeout))
	conn := remote.NewConn(c)
	if err := conn.Send(&remote.Welcome{Version: remote.Version, Driver: v.info}); err != nil {
		return nil, err
	}
	m, err := conn.Receive()
	if err != nil {
		return nil, err
	}
	h, ok := m.(*remote.Hello)
	if !ok {
		return nil, fmt.Errorf("an app said %T before hello", m)
	}
	if h.Version != remote.Version {
		// The app refuses the viewer too, and says why.
		return nil, fmt.Errorf("app %d speaks protocol version %d, the viewer %d: build the viewer and the app with the same ggwd", h.PID, h.Version, remote.Version)
	}
	v.mu.Lock()
	mons := slices.Clone(v.lastMonitors)
	monGen := v.monGen
	colorMode := v.lastColorMode
	v.mu.Unlock()
	if err := conn.Send(&remote.Monitors{Monitors: mons}); err != nil {
		return nil, err
	}
	if err := conn.Send(&remote.SystemColorMode{Mode: colorMode}); err != nil {
		return nil, err
	}
	if m, err = conn.Receive(); err != nil {
		return nil, err
	}
	o, ok := m.(*remote.OpenWindow)
	if !ok {
		return nil, fmt.Errorf("app %d said %T before its window", h.PID, m)
	}
	if o.WindowID == 0 {
		o.WindowID = 1
	}
	_ = c.SetDeadline(time.Time{})
	return &app{pid: h.PID, conn: conn, opts: *o, monGen: monGen, colorMode: colorMode}, nil
}

// attach makes a the app shown, in place of the one before. When queueOpen is
// true (every app after the one that opened the initial window in start), a's
// initial OpenWindow is queued for the main thread to match against reusable
// windows or open fresh, and a fallback reaper timer is armed.
func (v *session) attach(a *app, queueOpen bool) {
	v.mu.Lock()
	select {
	case <-v.quitting:
		v.mu.Unlock()
		_ = a.conn.Close()
		return
	default:
	}
	v.nextID++
	a.id = v.nextID
	old := v.cur
	v.cur = a
	clear(v.closeAskedIDs)
	v.apps[a] = struct{}{}
	v.stopReapTimerLocked()
	// What the app before asked of the window is not this one's.
	v.resetRequests(old != nil || queueOpen)
	v.req.closeSecondary = false
	if queueOpen {
		o := a.opts
		if o.WindowID == 0 {
			o.WindowID = 1
		}
		v.req.winOps = append(v.req.winOps, winReq{app: a, msg: &o})
		v.armReapLocked(a, reapFallbackDelay)
	}
	if v.monGen != a.monGen {
		a.monGen = v.monGen
		v.req.syncMonitors = true
	}
	if v.lastColorMode != a.colorMode {
		a.colorMode = v.lastColorMode
		v.req.syncColorMode = true
	}
	v.mu.Unlock()

	if old != nil {
		_ = old.conn.Close()
	}
	v.events.send(event{Type: evAppAttached, PID: a.pid})
	go v.read(a)
}

// resetRequests clears any pending app-originated requests and, when reset
// is true, asks the main thread to park old windows and reset per-app viewer
// state (cursor, text input, icon, color mode, dock icon, menu bar). Launcher
// control-channel requests are preserved. v.mu is held.
func (v *session) resetRequests(reset bool) {
	v.req = requests{
		reset:          v.req.reset || reset,
		actions:        v.req.actions,
		inputs:         v.req.inputs,
		dumps:          v.req.dumps,
		close:          v.req.close,
		closeSecondary: v.req.closeSecondary,
	}
}

// accept attaches the apps that connect after the first, until the
// listener closes. Each connection handshakes in its own goroutine so a
// stalled peer cannot block subsequent reconnects.
func (v *session) accept() {
	for c := range v.conns {
		go func(c *net.UnixConn) {
			a, err := v.handshake(c)
			if err != nil {
				log.Print(err)
				_ = c.Close()
				return
			}
			select {
			case <-v.quitting:
				_ = a.conn.Close()
				return
			default:
			}
			v.attach(a, true)
			v.wake()
		}(c)
	}
}

// detachAll closes every app's connection, which ends the apps.
func (v *session) detachAll() {
	v.mu.Lock()
	apps := make([]*app, 0, len(v.apps))
	for a := range v.apps {
		apps = append(apps, a)
	}
	v.mu.Unlock()
	for _, a := range apps {
		_ = a.conn.Close()
	}
}

// read reads a's messages until it goes away.
func (v *session) read(a *app) {
	for {
		m, err := a.conn.Receive()
		if err != nil {
			v.forget(a)
			return
		}
		v.dispatchMessage(a, m)
	}
}

// forget detaches a, which went away, and tells the main thread.
func (v *session) forget(a *app) {
	v.mu.Lock()
	delete(v.apps, a)
	if v.cur == a {
		v.cur = nil
		clear(v.closeAskedIDs)
		v.stopReapTimerLocked()
		v.resetRequests(true)
	}
	v.gone = append(v.gone, a)
	v.mu.Unlock()
	v.events.send(event{Type: evAppDetached, PID: a.pid})
	v.wake()
	v.kick()
}

// dispatchMessage does what one message from a asks of the viewer.
func (v *session) dispatchMessage(a *app, m remote.Message) {
	switch m := m.(type) {
	case *remote.SharedMemory:
		v.mapSharedMemory(a, m)
	case *remote.Batch:
		v.queueBatch(a, m)
	case *remote.Idle:
	case *remote.ClipboardRequest:
		v.answerClipboard(a, m)
	case *remote.SetClipboard:
		v.setClipboard(a, m)
	case *remote.ShowContextMenu:
		go v.handleShowContextMenu(a, m)
	case *remote.ShowDialog:
		go v.handleShowDialog(a, m)
	case *remote.StartFileDrag:
		go v.handleStartFileDrag(a, m)
	case *remote.Closed:
		v.noteClosed(a)
		v.wake()
	default:
		v.request(a, m)
		v.wake()
	}
}

// mapSharedMemory maps the app's new shared memory, keeping the one it
// replaces until the main thread has replayed the batches that used it.
func (v *session) mapSharedMemory(a *app, m *remote.SharedMemory) {
	b, err := m.Map()
	if err != nil {
		log.Printf("app %d: mapping its shared memory: %v", a.pid, err)
		_ = a.conn.Close()
		return
	}
	a.mu.Lock()
	if a.shm != nil {
		a.oldShm = append(a.oldShm, a.shm)
	}
	a.shm = b
	a.mu.Unlock()
	v.wake()
}

// queueBatch queues a's batch for replay, with the shared memory that was
// active when it arrived.
func (v *session) queueBatch(a *app, m *remote.Batch) {
	a.mu.Lock()
	a.pending = append(a.pending, pendingBatch{batch: m, shm: a.shm})
	a.mu.Unlock()
	v.kick()
}

// answerClipboard answers an app's request for the clipboard, which the app
// may not reach itself (X11 needs a window of its own).
func (v *session) answerClipboard(a *app, m *remote.ClipboardRequest) {
	text, err := ggwd.ClipboardText()
	if err != nil && v.opts.debug {
		log.Printf("app %d: reading the clipboard: %v", a.pid, err)
	}
	_ = a.conn.Send(&remote.ClipboardText{Seq: m.Seq, Text: text, OK: err == nil})
}

// setClipboard puts an app's text on the clipboard.
func (v *session) setClipboard(a *app, m *remote.SetClipboard) {
	if err := ggwd.SetClipboardText(m.Text); err != nil {
		log.Printf("app %d: writing the clipboard: %v", a.pid, err)
	}
}

// handleShowContextMenu presents a native popup context menu on the main
// thread anchored to the requested window and replies with the chosen action.
func (v *session) handleShowContextMenu(a *app, m *remote.ShowContextMenu) {
	var (
		actionID  int
		supported bool
	)
	if m.WindowID != 0 && v.isCurrent(a) {
		items := remoteToNativeMenu(m.Items)
		v.modalMu.Lock()
		v.onMain(func() {
			if !v.isCurrent(a) {
				return
			}
			vw := v.wins[m.WindowID]
			if vw == nil || vw.owner != a {
				return
			}
			actionID, supported = v.menu.Popup(vw.win, m.X, m.Y, items)
		})
		v.modalMu.Unlock()
	}
	_ = a.conn.Send(&remote.ContextMenuResult{
		Seq:       m.Seq,
		ActionID:  int32(actionID),
		Supported: supported,
	})
}

// noteClosed records that the app closed its final window and is terminating.
// If the user requested closing any window of this app, the viewer closes all
// windows and exits; otherwise (e.g. App.Quit), secondary windows are closed
// while mainWin stays open for the app-exited overlay.
func (v *session) noteClosed(a *app) {
	v.mu.Lock()
	if v.cur == a {
		if len(v.closeAskedIDs) > 0 {
			v.req.close = true
		} else {
			v.req.closeSecondary = true
		}
	}
	v.mu.Unlock()
}

// request queues an app's request for the main thread if a is still active.
func (v *session) request(a *app, m remote.Message) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.cur != a {
		return
	}
	switch m := m.(type) {
	case *remote.SetMenu:
		v.req.menu = m
		v.req.menuUpdates = nil
	case *remote.UpdateMenuItem:
		v.req.menuUpdates = append(v.req.menuUpdates, m)
	case *remote.SetTray:
		v.req.trays = append(v.req.trays, trayOp{set: m})
	case *remote.RemoveTray:
		v.req.trays = append(v.req.trays, trayOp{remove: m.Key})
	case *remote.SetColorMode:
		v.req.colorMode = m
	case *remote.SetDockIcon:
		v.req.dockIcon = m
	case *remote.CloseWindow:
		delete(v.closeAskedIDs, m.WindowID)
		v.req.winOps = append(v.req.winOps, winReq{app: a, msg: m})
	case *remote.OpenWindow, *remote.UpdateWindow,
		*remote.SetTitle, *remote.SetSize, *remote.SetPosition,
		*remote.SetIcon, *remote.SetCursor, *remote.TextInput, *remote.WindowRequest,
		*remote.SetSemantics:
		v.req.winOps = append(v.req.winOps, winReq{app: a, msg: m})
	}
}
