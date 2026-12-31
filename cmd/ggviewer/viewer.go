//go:build (unix && !ios && !android) || windows

package main

import (
	"log"
	"net"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ggstaxx/ggfx"
	ggfxremote "github.com/ggstaxx/ggfx/remote"
	"github.com/ggstaxx/ggwd"
	"github.com/ggstaxx/ggwd/remote"
	"github.com/ggstaxx/ggwd/remote/viewer"
	"github.com/ironpark/ggui/internal/platform/nativemenu"
)

const (
	// reapGraceDelay is how long unclaimed reusable windows stay open after
	// a reconnected app presents its first frame, giving startup OpenWindow
	// calls time to claim them without flicker.
	reapGraceDelay = 250 * time.Millisecond
	// reapFallbackDelay bounds how long unclaimed reusable windows stay open
	// after a reconnected app attaches if it never presents a first frame.
	reapFallbackDelay = 2 * time.Second
	// saveDebounce is how long window geometry changes wait before persisting.
	saveDebounce = time.Second
)

type trayOp struct {
	set    *remote.SetTray
	remove int
}

type winReq struct {
	app *app
	msg remote.Message
}

type dumpReq struct {
	path     string
	windowID uint32
}

// requests are what the other goroutines ask of the main thread, which
// owns all host windows.
type requests struct {
	reset          bool
	syncMonitors   bool
	syncColorMode  bool
	syncAX         bool
	colorMode      *remote.SetColorMode
	dockIcon       *remote.SetDockIcon
	menu           *remote.SetMenu
	menuUpdates    []*remote.UpdateMenuItem
	trays          []trayOp
	winOps         []winReq
	reapPending    bool
	closeSecondary bool
	actions        []command
	inputs         []command
	dumps          []dumpReq
	close          bool
}

// session is the viewer: its windows, the app it shows, and what the
// launcher told it.
type session struct {
	opts   options
	events *events

	// State persistence: statePath is immutable after setup; saveMu serializes
	// disk writes and guards saved/haveSaved once the session is running.
	// Lock order when both are acquired: saveMu before mu.
	statePath string
	saveMu    sync.Mutex
	saved     geometry
	haveSaved bool

	// first is the first app's connection, which Run starts with; conns are
	// the ones after it.
	first *net.UnixConn
	conns chan *net.UnixConn
	info  []byte

	needWindow chan struct{}
	needOnce   sync.Once
	quitting   chan struct{}
	quitOnce   sync.Once
	running    atomic.Bool
	// win mirrors mainWin.win for lock-free RequestFrame wakes from non-main goroutines.
	win atomic.Pointer[ggwd.Window]

	// modalMu serializes modal sheets, dialogs, and popup menus across request
	// goroutines so concurrent requests never nest inside each other's OS modal
	// run loops. Lock order when both are held: modalMu before mu.
	modalMu sync.Mutex

	mu  sync.Mutex
	cur *app
	// closeAskedIDs tracks bound window IDs whose close button was handed to
	// the active app and not yet answered by CloseWindow. If the app sends a
	// final Closed while any ID remains here (last window [X] or [X] -> App.Quit),
	// the viewer closes too; otherwise App.Quit closes secondary windows and
	// keeps mainWin open for the next app.
	closeAskedIDs map[uint32]struct{}
	apps          map[*app]struct{} // attached, for detachAll
	nextID        int
	gone          []*app
	req           requests
	ov            overlay
	ovSerial      int
	geom          geometry
	geomSet       bool
	saveTimer     *time.Timer
	saveDelay     time.Duration // zero uses saveDebounce
	reapTimer     *time.Timer
	reapApp       *app
	lastMonitors  []remote.Monitor
	monGen        uint64
	lastColorMode uint8

	// Main thread only.
	menu             menuBar
	dialogs          dialogHost
	drags            fileDragHost
	newAX            func() axBridge
	runOnMain        func(func())
	trayKeys         map[int]struct{}
	wins             map[uint32]*viewerWindow
	byNative         map[*ggwd.Window]*viewerWindow
	reusable         []*viewerWindow
	mainWin          *viewerWindow
	closedIDs        map[uint32]struct{}
	closedApp        *app
	disposedSurfaces map[uint32]struct{}
	orphanedScreens  map[uint32]*ggfx.Image
	replayers        map[*app]*ggfxremote.Replayer
	dumps            []dumpReq
	seq              uint64
	// scripted reports that debug-input commands came, after which the
	// windows' own input is not forwarded.
	scripted bool
}

func newSession(o options, ev *events) *session {
	return &session{
		opts:             o,
		events:           ev,
		needWindow:       make(chan struct{}),
		quitting:         make(chan struct{}),
		closeAskedIDs:    map[uint32]struct{}{},
		apps:             map[*app]struct{}{},
		menu:             nativeMenuBar{},
		dialogs:          nativeDialogHost{},
		drags:            nativeFileDragHost{},
		runOnMain:        ggwd.RunOnMainThread,
		trayKeys:         map[int]struct{}{},
		wins:             map[uint32]*viewerWindow{},
		byNative:         map[*ggwd.Window]*viewerWindow{},
		closedIDs:        map[uint32]struct{}{},
		disposedSurfaces: map[uint32]struct{}{},
		orphanedScreens:  map[uint32]*ggfx.Image{},
		replayers:        map[*app]*ggfxremote.Replayer{},
	}
}

// start initializes host display metadata and opens the initial window (for
// the first app if one connected, or as a reusable placeholder for an initial
// build failure).
func (v *session) start() error {
	first := v.first
	v.first = nil
	attached := false
	defer func() {
		if !attached && first != nil {
			_ = first.Close()
		}
	}()
	info, err := ggfxremote.LocalInfo()
	if err != nil {
		return err
	}
	if v.info, err = info.MarshalBinary(); err != nil {
		return err
	}
	v.mu.Lock()
	v.lastMonitors = viewer.Monitors()
	v.lastColorMode = uint8(ggwd.SystemColorMode())
	v.mu.Unlock()

	v.running.Store(true)
	select {
	case <-v.quitting:
		return ggwd.Termination
	default:
	}
	var a *app
	if first != nil {
		if a, err = v.handshake(first); err != nil {
			log.Print(err)
			_ = first.Close()
			first = nil
		}
	}
	o := placeholder
	if a != nil {
		o = a.opts
	}
	wo, useSaved := initialWindowOptions(&o, v.saved, v.haveSaved)
	w, err := ggwd.NewWindow(wo)
	if err != nil {
		return err
	}
	vw := &viewerWindow{
		title:       o.Title,
		win:         w,
		persistGeom: true,
		restored:    useSaved,
		scale:       1,
		ovKey:       [4]float64{-1},
	}
	v.mainWin = vw
	v.byNative[w] = vw
	v.win.Store(w)
	v.initWindowAX(vw)
	nativemenu.OnSelect(v.menuSelected)
	if a != nil {
		if a.opts.MousePassthrough {
			w.SetMousePassthrough(true)
		}
		last := a.opts
		vw.owner = a
		vw.id = a.opts.WindowID
		vw.identity = a.opts.Identity
		vw.lastOpts = &last
		vw.appHid = a.opts.Hidden
		vw.setAXBinding(a, vw.id)
		v.wins[vw.id] = vw
		v.closedApp = a
		v.attach(a, false)
		v.syncSemanticsWanted(vw)
		attached = true
	} else {
		// Placeholder window waits in reusable so the first app claims it.
		v.reusable = append(v.reusable, vw)
	}
	go v.accept()
	return nil
}

// quit ends the viewer: it closes all windows, or, before there is one,
// ends at once.
func (v *session) quit() {
	v.mu.Lock()
	v.quitLocked()
	v.mu.Unlock()
	v.wake()
}

// quitLocked marks the session as quitting and stops pending timers.
// v.mu must be held; the caller must call v.wake() after releasing v.mu.
func (v *session) quitLocked() {
	v.quitOnce.Do(func() { close(v.quitting) })
	v.req.close = true
	if v.saveTimer != nil {
		v.saveTimer.Stop()
		v.saveTimer = nil
	}
	v.stopReapTimerLocked()
}

func (v *session) wake() {
	if v.running.Load() {
		ggwd.Wake()
	}
}

func (v *session) onMain(fn func()) {
	if v.runOnMain != nil {
		v.runOnMain(fn)
		return
	}
	ggwd.RunOnMainThread(fn)
}

func (v *session) isCurrent(a *app) bool {
	v.mu.Lock()
	cur := v.cur
	v.mu.Unlock()
	return cur == a
}

// kick asks for the frames that replay an app's batches and show them.
func (v *session) kick() {
	if !v.running.Load() {
		return
	}
	if !v.opts.windowFramesOnly {
		ggwd.RequestBackgroundFrame()
		return
	}
	if w := v.win.Load(); w != nil {
		w.RequestFrame()
	}
	// Wake main thread so a visible secondary window can also be kicked if mainWin is hidden.
	ggwd.Wake()
}

// armReapLocked schedules a main-thread reap pass for a after d. v.mu must be held.
func (v *session) armReapLocked(a *app, d time.Duration) {
	v.stopReapTimerLocked()
	v.reapApp = a
	v.reapTimer = time.AfterFunc(d, func() {
		select {
		case <-v.quitting:
			return
		default:
		}
		v.mu.Lock()
		if v.reapApp == a && v.cur == a {
			v.req.reapPending = true
		}
		v.mu.Unlock()
		v.wake()
	})
}

func (v *session) stopReapTimerLocked() {
	if v.reapTimer != nil {
		v.reapTimer.Stop()
		v.reapTimer = nil
	}
	v.reapApp = nil
}

// pump applies all queued requests on the main thread in deterministic order.
func (v *session) pump() {
	v.mu.Lock()
	r := v.req
	cur := v.cur
	ovKind := v.ov.kind
	v.req = requests{}
	v.mu.Unlock()

	// Step 1: Idempotently park every bound window whose owner != cur into
	// reusable (with id=0) before handling any OpenWindow of cur.
	v.parkStaleWindows(cur)
	if r.reset {
		v.pumpResetProcess(cur, r)
	}
	if cur != nil && (r.syncMonitors || r.syncColorMode) {
		v.mu.Lock()
		var mons []remote.Monitor
		if r.syncMonitors {
			mons = slices.Clone(v.lastMonitors)
		}
		cm := v.lastColorMode
		stillCur := v.cur == cur
		v.mu.Unlock()
		if stillCur {
			if r.syncMonitors {
				_ = cur.conn.Send(&remote.Monitors{Monitors: mons})
			}
			if r.syncColorMode {
				_ = cur.conn.Send(&remote.SystemColorMode{Mode: cm})
			}
		}
	}

	// Step 2: Apply ordered per-window ops (OpenWindow, UpdateWindow,
	// CloseWindow, SetTitle, SetSize, SetPosition, SetIcon, SetCursor,
	// TextInput, WindowRequest, SetSemantics).
	v.pumpWinOps(cur, r.winOps)
	if r.syncAX {
		for _, id := range v.sortedBoundIDs() {
			v.syncSemanticsWantedNow(v.wins[id])
		}
	}

	// Step 3: Apply app-global requests (color mode, dock icon, menu, trays).
	if r.colorMode != nil {
		viewer.SetColorMode(r.colorMode)
	}
	if r.dockIcon != nil {
		viewer.SetDockIcon(r.dockIcon)
	}
	v.pumpMenu(r)

	// Step 4: Reveal mainWin if an error/exit overlay needs to be seen.
	if v.mainWin != nil && v.mainWin.appHid && (ovKind == overlayBuildFailed || ovKind == overlayAppExited) {
		v.mainWin.win.Show()
		v.mainWin.setAppHidden(false)
		v.reconfigureWindow(v.mainWin)
	}

	// Step 5: Reap unclaimed reusable windows or close secondary windows on App.Quit.
	if r.reapPending {
		v.reapReusable()
	}
	if r.closeSecondary {
		v.closeSecondaryWindows()
	}

	// Step 6: Launcher debug actions, debug inputs, dumps, and full viewer quit.
	v.pumpActions(r.actions)
	v.pumpScript(r)
	if r.close {
		v.closeAllWindows()
	}
}

func (v *session) pumpResetProcess(cur *app, r requests) {
	viewer.ResetProcess()
	if r.menu == nil {
		v.menu.Set(nil)
	}
	v.clearTrays()
	if v.closedApp != cur {
		clear(v.closedIDs)
		clear(v.disposedSurfaces)
		v.closedApp = cur
		v.deallocateOrphanedScreens()
	}
	if cur == nil && v.mainWin != nil && v.mainWin.appHid {
		v.mainWin.win.Show()
		v.mainWin.setAppHidden(false)
	}
}

// pumpMenu applies the app's requests for the menu bar, its dynamic items
// and the system tray.
func (v *session) pumpMenu(r requests) {
	if r.menu != nil {
		v.menu.Set(remoteToNativeMenu(r.menu.Items))
	}
	v.applyTrays(r.trays)
	for _, u := range r.menuUpdates {
		if u.SetEnabled {
			v.menu.SetEnabled(u.ID, u.Enabled)
		}
		if u.SetChecked {
			v.menu.SetChecked(u.ID, u.Checked)
		}
	}
}

// menuSelected forwards a native menu bar or tray action to the attached app.
func (v *session) menuSelected(id int) {
	v.mu.Lock()
	a := v.cur
	v.mu.Unlock()
	if a == nil {
		return
	}
	allowForeground(a.pid)
	_ = a.conn.Send(&remote.MenuSelected{ID: id})
}

// clearTrays removes all system tray icons installed for the previous app.
// Main thread only.
func (v *session) clearTrays() {
	for k := range v.trayKeys {
		v.menu.RemoveTray(k)
	}
	clear(v.trayKeys)
}

// applyTrays executes queued tray additions/updates/removals on the main thread.
func (v *session) applyTrays(ops []trayOp) {
	for _, op := range ops {
		if op.set != nil {
			v.menu.SetTray(op.set.Key, remoteToNativeTray(op.set))
			v.trayKeys[op.set.Key] = struct{}{}
		} else {
			v.menu.RemoveTray(op.remove)
			delete(v.trayKeys, op.remove)
		}
	}
}

// remember notes the main window's geometry, and keeps it a moment later, once
// the window stops moving.
func (v *session) remember(f func(*geometry)) {
	if v.statePath == "" {
		return
	}
	v.mu.Lock()
	f(&v.geom)
	v.geomSet = true
	delay := v.saveDelay
	if delay <= 0 {
		delay = saveDebounce
	}
	if v.saveTimer != nil {
		v.saveTimer.Reset(delay)
	} else {
		v.saveTimer = time.AfterFunc(delay, func() {
			select {
			case <-v.quitting:
				return
			default:
			}
			v.saveState()
		})
	}
	v.mu.Unlock()
}

// saveState keeps the window's geometry for the project, if it changed.
func (v *session) saveState() {
	if v.statePath == "" {
		return
	}
	v.saveMu.Lock()
	defer v.saveMu.Unlock()
	v.mu.Lock()
	g, set := v.geom, v.geomSet
	v.mu.Unlock()
	if !set || !g.valid() {
		return
	}
	if v.haveSaved && v.saved == g {
		return
	}
	if err := saveState(v.statePath, v.opts.project, g); err != nil {
		log.Printf("remembering the window: %v", err)
		return
	}
	v.saved, v.haveSaved = g, true
}
