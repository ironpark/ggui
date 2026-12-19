//go:build (unix && !ios && !android) || windows

package main

import (
	"image"
	"log"
	"net"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ironpark/ggfx"
	ggfxremote "github.com/ironpark/ggfx/remote"
	"github.com/ironpark/ggui/internal/platform/nativemenu"
	"github.com/ironpark/ggui/wdfx"
	"github.com/ironpark/ggwd"
	"github.com/ironpark/ggwd/remote"
	"github.com/ironpark/ggwd/remote/viewer"
)

// placeholder are the options of a window opened before any app came, to
// show a failure in.
var placeholder = remote.OpenWindow{
	WindowID:  1,
	Title:     "ggviewer",
	Width:     800,
	Height:    600,
	Resizable: true,
	MinWidth:  -1, MinHeight: -1, MaxWidth: -1, MaxHeight: -1,
	Decorated: true,
}

const (
	// reapGraceDelay is how long unclaimed reusable windows stay open after
	// a reconnected app presents its first frame, giving startup OpenWindow
	// calls time to claim them without flicker.
	reapGraceDelay = 250 * time.Millisecond
	// reapFallbackDelay bounds how long unclaimed reusable windows stay open
	// after a reconnected app attaches if it never presents a first frame.
	reapFallbackDelay = 2 * time.Second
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

// viewerWindow owns all per-window main-thread state for one host ggwd.Window.
type viewerWindow struct {
	owner       *app   // currently bound app, or nil when unbound/reusable
	screenOwner *app   // app that last rendered into screen
	id          uint32 // 0 when unbound/reusable; >= 1 when bound in v.wins[id]
	identity    string // from OpenWindow.Identity (Config.Remember)
	title       string
	win         *ggwd.Window
	screen      *ggfx.Image
	cfg         remote.Config
	haveCfg     bool
	lastOpts    *remote.OpenWindow
	appHid      bool
	persistGeom bool // true only for the initial main window; never transferred on promotion
	restored    bool
	focused     bool
	state       ggwd.WindowState
	scale       float64
	pixels      image.Point
	ovImage     *ggfx.Image
	ovLayout    overlayLayout
	ovKey       [4]float64
	mouse       [2]float64
	scrolled    float64
}

// setAppHidden records whether the app currently hides vw and keeps
// vw.lastOpts.Hidden in sync so subsequent planOptions calls see the window's
// real visibility. Main thread only.
func (vw *viewerWindow) setAppHidden(hidden bool) {
	vw.appHid = hidden
	if vw.lastOpts != nil {
		vw.lastOpts.Hidden = hidden
	}
}

// session is the viewer: its windows, the app it shows, and what the
// launcher told it.
type session struct {
	opts      options
	events    *events
	statePath string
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
		trayKeys:         map[int]struct{}{},
		wins:             map[uint32]*viewerWindow{},
		byNative:         map[*ggwd.Window]*viewerWindow{},
		closedIDs:        map[uint32]struct{}{},
		disposedSurfaces: map[uint32]struct{}{},
		orphanedScreens:  map[uint32]*ggfx.Image{},
		replayers:        map[*app]*ggfxremote.Replayer{},
	}
}

// quit ends the viewer: it closes all windows, or, before there is one,
// ends at once.
func (v *session) quit() {
	v.quitOnce.Do(func() { close(v.quitting) })
	v.mu.Lock()
	v.req.close = true
	if v.saveTimer != nil {
		v.saveTimer.Stop()
	}
	v.stopReapTimerLocked()
	v.mu.Unlock()
	v.wake()
}

func (v *session) wake() {
	if v.running.Load() {
		ggwd.Wake()
	}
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

// command does a command of the launcher's.
func (v *session) command(c command) {
	v.mu.Lock()
	defer v.mu.Unlock()
	setOverlay := func(o overlay) {
		v.ov = o
		v.ovSerial++
		if w := v.win.Load(); w != nil {
			w.RequestFrame()
		}
	}
	switch c.Type {
	case cmdBuilding:
		setOverlay(overlay{kind: overlayBuilding})
	case cmdBuildFailed:
		setOverlay(overlay{kind: overlayBuildFailed, output: c.Output})
		if v.cur == nil {
			v.req.closeSecondary = true
		}
		v.needOnce.Do(func() { close(v.needWindow) })
	case cmdAppExited:
		setOverlay(overlay{kind: overlayAppExited, status: c.Status, output: c.Output})
		v.req.closeSecondary = true
		v.needOnce.Do(func() { close(v.needWindow) })
	case cmdClear:
		setOverlay(overlay{})
	case cmdQuit:
		go v.quit()
	case cmdDebugDump:
		v.req.dumps = append(v.req.dumps, dumpReq{path: c.Path, windowID: c.WindowID})
	case cmdDebugWindow:
		v.req.actions = append(v.req.actions, c)
	case cmdDebugInput:
		v.req.inputs = append(v.req.inputs, c)
	}
	v.wake()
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

// sendAppEvent forwards a process-level macOS event (quit / reopen) to the
// attached app.
func (v *session) sendAppEvent(ae remote.AppEvent) {
	v.mu.Lock()
	a := v.cur
	v.mu.Unlock()
	if a == nil {
		return
	}
	_ = a.conn.Send(&ae)
}

// askClose hands vw's close button to the app if vw is bound to the active
// app, and reports whether the app was asked. Main thread only.
func (v *session) askClose(vw *viewerWindow) bool {
	if vw == nil || vw.owner == nil || vw.id == 0 {
		return false
	}
	v.mu.Lock()
	a := v.cur
	if a != nil && a == vw.owner {
		v.closeAskedIDs[vw.id] = struct{}{}
	} else {
		a = nil
	}
	v.mu.Unlock()
	if a == nil {
		return false
	}
	_ = a.conn.Send(&remote.Close{WindowID: vw.id})
	return true
}

// HandleEvent handles all viewer window and process events.
func (v *session) HandleEvent(ev ggwd.Event) error {
	switch ev := ev.(type) {
	case ggwd.StartEvent:
		return v.start()
	case ggwd.FrameEvent:
		v.frame(ev)
	case ggwd.WakeEvent:
		v.pump()
		if v.opts.windowFramesOnly {
			v.kickVisibleWindow()
		}
	case ggwd.BackgroundFrameEvent:
		v.pump()
		v.service(false, nil)
	case ggwd.ResizeEvent:
		v.resize(ev)
	case ggwd.MoveEvent:
		v.move(ev)
	case ggwd.WindowStateEvent:
		if vw := v.byNative[ev.Window]; vw != nil {
			vw.state = ev.State
			v.reconfigureWindow(vw)
		}
	case ggwd.FocusEvent:
		v.focusChanged(ev)
	case ggwd.SystemColorModeEvent:
		v.systemColorModeChanged(ev.Mode)
	case ggwd.MonitorEvent:
		v.monitorsChanged()
	case ggwd.QuitEvent, ggwd.ReopenEvent:
		v.appEvent(ev)
	case ggwd.CloseEvent:
		v.closeRequest(ev)
	case ggwd.ClosedEvent:
		v.windowClosed(ev.Window)
	default:
		v.forwardInput(ev)
	}
	return nil
}

// kickVisibleWindow requests a frame on any visible bound window when
// -debug-window-frames-only is active and mainWin may be hidden.
func (v *session) kickVisibleWindow() {
	v.mu.Lock()
	a := v.cur
	v.mu.Unlock()
	if a == nil {
		return
	}
	a.mu.Lock()
	hasPending := len(a.pending) > 0
	a.mu.Unlock()
	if !hasPending {
		return
	}
	for _, id := range v.sortedBoundIDs() {
		vw := v.wins[id]
		if vw != nil && vw.win != nil && !vw.appHid && vw.win.IsVisible() && !vw.win.IsMinimized() {
			vw.win.RequestFrame()
			return
		}
	}
}

// frame shows the app's frames for one host window frame.
func (v *session) frame(ev ggwd.FrameEvent) {
	vw := v.byNative[ev.Window]
	if vw == nil {
		return
	}
	if ev.Scale > 0 {
		vw.scale = ev.Scale
	}
	v.pump()
	v.service(true, ev.Window)
	if view, ok := wdfx.Frame(ev); ok {
		v.compose(vw, view.Screen)
	}
}

// resize handles a viewer window's new size.
func (v *session) resize(ev ggwd.ResizeEvent) {
	vw := v.byNative[ev.Window]
	if vw == nil {
		return
	}
	vw.scale = ev.Scale
	cfg := viewer.Config(ev.Window, ev.Width, ev.Height, ev.Scale, vw.focused)
	vw.pixels = image.Pt(cfg.PixelWidth, cfg.PixelHeight)
	v.configureWindow(vw, cfg)
	if vw.persistGeom && vw.state == ggwd.WindowStateNormal {
		monID := cfg.MonitorID
		v.remember(func(g *geometry) {
			g.Width, g.Height = ev.Width, ev.Height
			if monID != "" {
				g.Monitor = monID
			}
		})
	}
}

// move handles a viewer window's new position.
func (v *session) move(ev ggwd.MoveEvent) {
	vw := v.byNative[ev.Window]
	if vw == nil {
		return
	}
	if vw.persistGeom && vw.state == ggwd.WindowStateNormal {
		var monID string
		if m := ev.Window.Monitor(); m != nil {
			monID = m.ID()
		}
		v.remember(func(g *geometry) {
			g.X, g.Y = ev.X, ev.Y
			if monID != "" {
				g.Monitor = monID
			}
		})
	}
	v.reconfigureWindow(vw)
}

// focusChanged handles a viewer window's focus change.
func (v *session) focusChanged(ev ggwd.FocusEvent) {
	vw := v.byNative[ev.Window]
	if vw == nil {
		return
	}
	vw.focused = ev.Focused
	if v.opts.debug {
		log.Printf("window %d focused: %t", vw.id, ev.Focused)
	}
	v.reconfigureWindow(vw)
}

// systemColorModeChanged broadcasts host color-mode changes app-wide once.
func (v *session) systemColorModeChanged(mode ggwd.ColorMode) {
	v.mu.Lock()
	v.lastColorMode = uint8(mode)
	a := v.cur
	v.mu.Unlock()
	if a != nil {
		_ = a.conn.Send(&remote.SystemColorMode{Mode: uint8(mode)})
	}
}

// monitorsChanged sends the updated monitor list and atomic per-window
// monitor assignments to the active app, then reconfigures all bound windows.
func (v *session) monitorsChanged() {
	mons := viewer.Monitors()
	v.mu.Lock()
	v.lastMonitors = mons
	v.monGen++
	a := v.cur
	v.mu.Unlock()
	ids := v.sortedBoundIDs()
	wms := make([]remote.WindowMonitor, 0, len(ids))
	for _, id := range ids {
		vw := v.wins[id]
		if vw == nil || vw.win == nil || vw.owner != a {
			continue
		}
		var monID string
		if m := vw.win.Monitor(); m != nil {
			monID = m.ID()
		}
		wms = append(wms, remote.WindowMonitor{WindowID: id, MonitorID: monID})
	}
	if a != nil {
		_ = a.conn.Send(&remote.Monitors{Monitors: mons, WindowMonitors: wms})
	}
	for _, id := range ids {
		if vw := v.wins[id]; vw != nil && vw.owner == a {
			v.reconfigureWindow(vw)
		}
	}
}

// appEvent forwards a quit or reopen of the process to the attached app.
func (v *session) appEvent(ev ggwd.Event) {
	if ae, ok := viewer.AppEvent(ev); ok {
		v.sendAppEvent(ae)
	}
}

// closeRequest hands a bound window's close button to the app, keeping the
// window open. Unbound reusable windows close immediately.
func (v *session) closeRequest(ev ggwd.CloseEvent) {
	vw := v.byNative[ev.Window]
	if v.askClose(vw) {
		ev.KeepOpen()
	}
}

// windowClosed cleans up a single closed host window. Menu/tray teardown and
// evWindowClosed fire ONLY when the last viewer window has closed.
func (v *session) windowClosed(nw *ggwd.Window) {
	vw := v.byNative[nw]
	delete(v.byNative, nw)
	if vw != nil {
		if vw.id != 0 && v.wins[vw.id] == vw {
			delete(v.wins, vw.id)
		}
		v.reusable = slices.DeleteFunc(v.reusable, func(c *viewerWindow) bool { return c == vw })
		if vw.screen != nil {
			vw.screen.Deallocate()
			vw.screen = nil
		}
		if vw.ovImage != nil {
			vw.ovImage.Deallocate()
			vw.ovImage = nil
		}
		if vw.persistGeom {
			v.saveState()
		}
		if vw == v.mainWin {
			v.promoteMainWin(vw)
		}
	}
	if len(v.byNative) == 0 {
		v.mainWin = nil
		v.win.Store(nil)
		v.menu.Set(nil)
		v.clearTrays()
		v.deallocateOrphanedScreens()
		v.events.send(event{Type: evWindowClosed})
	}
}

// promoteMainWin selects a surviving host window (other than exclude) as the
// overlay anchor without transferring persistGeom, so a small auxiliary window
// never overwrites the project's remembered main geometry.
func (v *session) promoteMainWin(exclude *viewerWindow) {
	for _, id := range v.sortedBoundIDs() {
		if vw := v.wins[id]; vw != nil && vw != exclude && vw.win != nil {
			v.mainWin = vw
			v.win.Store(vw.win)
			vw.ovKey = [4]float64{-1}
			vw.win.RequestFrame()
			return
		}
	}
	for _, vw := range v.byNative {
		if vw != nil && vw != exclude && vw.win != nil {
			v.mainWin = vw
			v.win.Store(vw.win)
			vw.ovKey = [4]float64{-1}
			vw.win.RequestFrame()
			return
		}
	}
	v.mainWin = nil
	v.win.Store(nil)
}

func (v *session) deallocateOrphanedScreens() {
	for id, img := range v.orphanedScreens {
		if img != nil {
			img.Deallocate()
		}
		delete(v.orphanedScreens, id)
	}
}

func (v *session) sortedBoundIDs() []uint32 {
	ids := make([]uint32, 0, len(v.wins))
	for id := range v.wins {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

// forwardInput forwards a bound window's input to the app, letting mainWin's
// overlay take scroll over it and dropping input from unbound reusable windows.
func (v *session) forwardInput(ev ggwd.Event) {
	nw := inputEventWindow(ev)
	if nw == nil {
		return
	}
	vw := v.byNative[nw]
	if vw == nil {
		return
	}
	switch ev := ev.(type) {
	case ggwd.MouseMoveEvent:
		vw.mouse = [2]float64{ev.X, ev.Y}
		v.forwardEvent(vw, ev)
	case ggwd.ScrollEvent:
		if !v.scrollOverlay(vw, ev) {
			v.forwardEvent(vw, ev)
		}
	default:
		v.forwardEvent(vw, ev)
	}
}

func inputEventWindow(ev ggwd.Event) *ggwd.Window {
	switch ev := ev.(type) {
	case ggwd.MouseMoveEvent:
		return ev.Window
	case ggwd.MouseButtonEvent:
		return ev.Window
	case ggwd.MouseEnterEvent:
		return ev.Window
	case ggwd.ScrollEvent:
		return ev.Window
	case ggwd.KeyEvent:
		return ev.Window
	case ggwd.TextEvent:
		return ev.Window
	case ggwd.CompositionEvent:
		return ev.Window
	case ggwd.DragEvent:
		return ev.Window
	case ggwd.DropEvent:
		return ev.Window
	}
	return nil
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
	wo := viewer.WindowOptions(&o)
	if v.haveSaved {
		wo.Width, wo.Height = v.saved.Width, v.saved.Height
		wo.Position = &ggwd.Point{X: v.saved.X, Y: v.saved.Y}
		if v.saved.Monitor != "" {
			for _, m := range ggwd.AppendMonitors(nil) {
				if m.ID() == v.saved.Monitor {
					wo.Monitor = m
					break
				}
			}
		}
	}
	w, err := ggwd.NewWindow(wo)
	if err != nil {
		return err
	}
	vw := &viewerWindow{
		title:       o.Title,
		win:         w,
		persistGeom: true,
		restored:    v.haveSaved,
		scale:       1,
		ovKey:       [4]float64{-1},
	}
	v.mainWin = vw
	v.byNative[w] = vw
	v.win.Store(w)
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
		v.wins[vw.id] = vw
		v.closedApp = a
		v.attach(a, false)
		attached = true
	} else {
		// Placeholder window waits in reusable so the first app claims it.
		v.reusable = append(v.reusable, vw)
	}
	go v.accept()
	return nil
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
	// TextInput, WindowRequest).
	v.pumpWinOps(cur, r.winOps)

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
}

// parkStaleWindows moves every bound window belonging to a previous app into
// v.reusable (marking it unbound with id=0) and resets its transient window
// state. Idempotent on the main thread regardless of attach/forget order.
func (v *session) parkStaleWindows(cur *app) {
	ids := v.sortedBoundIDs()
	for _, id := range ids {
		vw := v.wins[id]
		if vw == nil || vw.owner == cur {
			continue
		}
		delete(v.wins, id)
		vw.owner = nil
		vw.id = 0
		viewer.ResetWindow(vw.win)
		if vw.lastOpts != nil {
			vw.lastOpts.MousePassthrough = false
		}
		if !slices.Contains(v.reusable, vw) {
			v.reusable = append(v.reusable, vw)
		}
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

// elideWinOps identifies transient OpenWindow..CloseWindow pairs for windows
// that were not already open before pumpWinOps ran, avoiding OS window flicker
// without eliding a surviving final OpenWindow.
func elideWinOps(wins map[uint32]*viewerWindow, cur *app, ops []winReq) ([]bool, []uint32) {
	skip := make([]bool, len(ops))
	firstOpen := map[uint32]int{}
	lastOpen := map[uint32]int{}
	lastClose := map[uint32]int{}
	opIDs := make([]uint32, len(ops))
	for i, op := range ops {
		if op.app != cur {
			continue
		}
		switch m := op.msg.(type) {
		case *remote.OpenWindow:
			id := m.WindowID
			if id == 0 {
				id = 1
			}
			opIDs[i] = id
			if wins[id] == nil {
				if _, ok := firstOpen[id]; !ok {
					firstOpen[id] = i
				}
				lastOpen[id] = i
			}
		case *remote.CloseWindow:
			opIDs[i] = m.WindowID
			if _, ok := firstOpen[m.WindowID]; ok {
				lastClose[m.WindowID] = i
			}
		case *remote.UpdateWindow:
			opIDs[i] = m.WindowID
		case *remote.SetTitle:
			opIDs[i] = m.WindowID
		case *remote.SetSize:
			opIDs[i] = m.WindowID
		case *remote.SetPosition:
			opIDs[i] = m.WindowID
		case *remote.SetIcon:
			opIDs[i] = m.WindowID
		case *remote.SetCursor:
			opIDs[i] = m.WindowID
		case *remote.TextInput:
			opIDs[i] = m.WindowID
		case *remote.WindowRequest:
			opIDs[i] = m.WindowID
		}
	}
	var elidedClosed []uint32
	for id, closeIdx := range lastClose {
		openIdx := lastOpen[id]
		if closeIdx > openIdx {
			elidedClosed = append(elidedClosed, id)
			for i, op := range ops {
				if op.app == cur && opIDs[i] == id {
					skip[i] = true
				}
			}
		} else {
			// Window is reopened later in this batch: elide only up to closeIdx.
			for i := 0; i <= closeIdx; i++ {
				if ops[i].app == cur && opIDs[i] == id {
					skip[i] = true
				}
			}
		}
	}
	return skip, elidedClosed
}

func (v *session) pumpWinOps(cur *app, ops []winReq) {
	if cur == nil || len(ops) == 0 {
		return
	}
	if v.closedApp != cur {
		clear(v.closedIDs)
		clear(v.disposedSurfaces)
		v.closedApp = cur
	}
	skip, elidedClosed := elideWinOps(v.wins, cur, ops)
	for _, id := range elidedClosed {
		v.closedIDs[id] = struct{}{}
	}
	for i, op := range ops {
		if op.app != cur || skip[i] {
			continue
		}
		switch m := op.msg.(type) {
		case *remote.OpenWindow:
			v.applyOpenWindow(cur, m)
		case *remote.UpdateWindow:
			v.applyUpdateWindow(m)
		case *remote.CloseWindow:
			v.closedIDs[m.WindowID] = struct{}{}
			v.applyCloseWindow(m.WindowID)
		case *remote.SetTitle:
			if vw := v.wins[m.WindowID]; vw != nil && m.Title != vw.title {
				vw.win.SetTitle(m.Title)
				vw.title = m.Title
			}
		case *remote.SetSize:
			if vw := v.wins[m.WindowID]; vw != nil {
				viewer.SetSize(vw.win, m)
			}
		case *remote.SetPosition:
			if vw := v.wins[m.WindowID]; vw != nil {
				viewer.SetPosition(vw.win, m)
			}
		case *remote.SetIcon:
			if vw := v.wins[m.WindowID]; vw != nil {
				viewer.SetIcon(vw.win, m)
			}
		case *remote.SetCursor:
			if vw := v.wins[m.WindowID]; vw != nil {
				viewer.SetCursor(vw.win, m)
			}
		case *remote.TextInput:
			if vw := v.wins[m.WindowID]; vw != nil {
				if v.opts.debug {
					log.Printf("window %d text input: %+v", m.WindowID, *m)
				}
				viewer.SetTextInput(vw.win, m)
			}
		case *remote.WindowRequest:
			if vw := v.wins[m.WindowID]; vw != nil {
				viewer.Do(vw.win, m)
				switch m.Request {
				case remote.RequestHide:
					vw.setAppHidden(true)
					v.reconfigureWindow(vw)
				case remote.RequestShow:
					vw.setAppHidden(false)
					v.reconfigureWindow(vw)
				}
			}
		}
	}
}

// matchReusable finds an unclaimed reusable window for o using priority:
//  1. Exact non-empty Identity match.
//  2. First OpenWindow of the app claims mainWin when mainWin is a fresh
//     placeholder (lastOpts == nil) or both Identity fields are empty.
//  3. Exact non-empty Title match when both Identity fields are empty.
func (v *session) matchReusable(o *remote.OpenWindow, isFirst bool) *viewerWindow {
	if len(v.reusable) == 0 {
		return nil
	}
	if o.Identity != "" {
		for _, c := range v.reusable {
			if c.identity == o.Identity {
				return c
			}
		}
	}
	if isFirst && v.mainWin != nil && slices.Contains(v.reusable, v.mainWin) {
		if v.mainWin.lastOpts == nil || (o.Identity == "" && v.mainWin.identity == "") {
			return v.mainWin
		}
	}
	if o.Identity == "" && o.Title != "" {
		for _, c := range v.reusable {
			if c.identity == "" && (c.title == o.Title || (c.lastOpts != nil && c.lastOpts.Title == o.Title)) {
				return c
			}
		}
	}
	return nil
}

func (v *session) applyOpenWindow(cur *app, o *remote.OpenWindow) {
	if o.WindowID == 0 {
		o.WindowID = 1
	}
	delete(v.closedIDs, o.WindowID)
	if existing := v.wins[o.WindowID]; existing != nil {
		v.applyUpdateWindow(&remote.UpdateWindow{WindowID: o.WindowID, Options: *o})
		return
	}
	if cand := v.matchReusable(o, len(v.wins) == 0); cand != nil {
		v.reusable = slices.DeleteFunc(v.reusable, func(c *viewerWindow) bool { return c == cand })
		cand.owner = cur
		cand.id = o.WindowID
		cand.identity = o.Identity
		v.wins[o.WindowID] = cand

		c := planOptions(cand.lastOpts, o, cand.title, cand.restored)
		c.apply(cand.win)
		if c.title != nil {
			cand.title = *c.title
		}
		if c.hidden != nil {
			cand.appHid = *c.hidden
		} else if cand.appHid && !o.Hidden {
			cand.win.Show()
			cand.appHid = false
		}
		last := *o
		cand.lastOpts = &last

		// Immediately inform the newly attached app of the reused window's current Config.
		v.reconfigureWindow(cand)
		return
	}

	wo := viewer.WindowOptions(o)
	nw, err := ggwd.NewWindow(wo)
	if err != nil {
		log.Printf("opening window %d (%q): %v", o.WindowID, o.Title, err)
		return
	}
	if o.MousePassthrough {
		nw.SetMousePassthrough(true)
	}
	last := *o
	vw := &viewerWindow{
		owner:    cur,
		id:       o.WindowID,
		identity: o.Identity,
		title:    o.Title,
		win:      nw,
		lastOpts: &last,
		appHid:   o.Hidden,
		scale:    1,
		ovKey:    [4]float64{-1},
	}
	v.wins[o.WindowID] = vw
	v.byNative[nw] = vw
	if v.mainWin == nil {
		v.mainWin = vw
		v.win.Store(nw)
	}
}

func (v *session) applyUpdateWindow(u *remote.UpdateWindow) {
	if _, closed := v.closedIDs[u.WindowID]; closed {
		return
	}
	vw := v.wins[u.WindowID]
	if vw == nil {
		return
	}
	// Preserve creation-only fields (Identity, MonitorID) on live option updates.
	opts := u.Options
	opts.WindowID = u.WindowID
	opts.Identity = vw.identity
	if vw.lastOpts != nil {
		opts.MonitorID = vw.lastOpts.MonitorID
	}
	c := planOptions(vw.lastOpts, &opts, vw.title, vw.restored)
	c.apply(vw.win)
	if c.title != nil {
		vw.title = *c.title
	}
	reconfig := false
	if c.hidden != nil {
		vw.appHid = *c.hidden
		reconfig = true
	}
	last := opts
	vw.lastOpts = &last
	if reconfig {
		v.reconfigureWindow(vw)
	}
}

func (v *session) applyCloseWindow(id uint32) {
	vw := v.wins[id]
	if vw == nil {
		return
	}
	delete(v.wins, id)
	// Park vw.screen in orphanedScreens only when vw's current owner rendered
	// into it and opDisposeSurface has not already replayed for id. If a reused
	// window closes before the new app ever drew to it, deallocate immediately.
	if vw.screen != nil {
		_, disposed := v.disposedSurfaces[id]
		if !disposed && vw.screenOwner == vw.owner && vw.owner != nil {
			if old := v.orphanedScreens[id]; old != nil {
				old.Deallocate()
			}
			v.orphanedScreens[id] = vw.screen
		} else {
			vw.screen.Deallocate()
		}
		vw.screen = nil
		vw.screenOwner = nil
	}
	vw.owner = nil
	vw.id = 0
	if vw == v.mainWin {
		v.promoteMainWin(vw)
	}
	if vw.win != nil {
		vw.win.Close()
	}
}

// reapReusable closes unclaimed reusable windows once the rebuilt app has
// settled. If mainWin was not claimed and the new app opened at least one
// window, promote the new app's first bound window to mainWin first so the
// orphaned old mainWin is cleanly closed too.
func (v *session) reapReusable() {
	if len(v.reusable) == 0 {
		return
	}
	if len(v.wins) > 0 && v.mainWin != nil && v.mainWin.owner == nil {
		v.promoteMainWin(v.mainWin)
	}
	toClose := slices.Clone(v.reusable)
	for _, vw := range toClose {
		if len(v.wins) == 0 && vw == v.mainWin {
			// App hasn't opened any window yet; keep mainWin alive as host.
			continue
		}
		v.reusable = slices.DeleteFunc(v.reusable, func(c *viewerWindow) bool { return c == vw })
		if vw.win != nil {
			vw.win.Close()
		}
	}
}

// closeSecondaryWindows closes every host window other than mainWin (used on
// App.Quit / app-exited so mainWin alone stays open for the overlay).
func (v *session) closeSecondaryWindows() {
	var toClose []*ggwd.Window
	for nw, vw := range v.byNative {
		if vw != v.mainWin {
			toClose = append(toClose, nw)
		}
	}
	for _, nw := range toClose {
		nw.Close()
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

// resolveWindow returns the viewerWindow for windowID (0 defaults to mainWin).
func (v *session) resolveWindow(windowID uint32) *viewerWindow {
	if windowID != 0 {
		return v.wins[windowID]
	}
	return v.mainWin
}

// pumpActions does the debug-window actions.
func (v *session) pumpActions(actions []command) {
	for _, a := range actions {
		vw := v.resolveWindow(a.WindowID)
		if vw == nil || vw.win == nil {
			continue
		}
		if v.windowAction(vw, a) {
			v.reconfigureWindow(vw)
		}
	}
}

// windowAction does one debug-window action, reporting whether it changed the
// window's config.
func (v *session) windowAction(vw *viewerWindow, a command) bool {
	w := vw.win
	switch a.Action {
	case "resize":
		w.SetSize(a.Width, a.Height)
	case "hide":
		w.Hide()
		return true
	case "show":
		w.Show()
		return true
	case "minimize":
		w.Minimize()
	case "restore":
		w.Restore()
	case "focus":
		w.Focus()
	case "close":
		// As the window's close button: the app is asked if vw is bound.
		if !v.askClose(vw) {
			w.Close()
		}
	}
	return false
}

// pumpScript does what the launcher's debug commands asked: scripted input,
// dumps, and full viewer close.
func (v *session) pumpScript(r requests) {
	for _, c := range r.inputs {
		v.scripted = true
		in := *c.Input
		if in.WindowID == 0 {
			if c.WindowID != 0 {
				in.WindowID = c.WindowID
			} else if v.mainWin != nil && v.mainWin.id != 0 {
				in.WindowID = v.mainWin.id
			} else {
				in.WindowID = 1
			}
		}
		v.forward(nil, in)
	}
	if len(r.dumps) > 0 {
		v.dumps = append(v.dumps, r.dumps...)
		ggwd.RequestBackgroundFrame()
	}
	if r.close {
		all := make([]*ggwd.Window, 0, len(v.byNative))
		for nw := range v.byNative {
			all = append(all, nw)
		}
		for _, nw := range all {
			nw.Close()
		}
	}
}

func (v *session) forwardEvent(vw *viewerWindow, ev ggwd.Event) {
	if v.scripted || vw == nil || vw.owner == nil || vw.id == 0 {
		return
	}
	if in, ok := viewer.Input(ev); ok {
		in.WindowID = vw.id
		v.forward(vw.owner, in)
	}
}

// forward sends input to the active app, numbered. When owner is non-nil, the
// input is dropped if owner is no longer the active app (for example, between
// attach(new) and pump's parkStaleWindows).
func (v *session) forward(owner *app, in remote.Input) {
	v.mu.Lock()
	a := v.cur
	v.mu.Unlock()
	if a == nil || (owner != nil && a != owner) {
		return
	}
	v.seq++
	in.Seq = v.seq
	if (in.Kind == remote.InputMouseButton || in.Kind == remote.InputKey) && in.Pressed {
		// What the user does in the window may open a dialog of the app's.
		allowForeground(a.pid)
	}
	_ = a.conn.Send(&in)
}

// configureWindow keeps vw's Config and tells the app if vw is currently bound.
func (v *session) configureWindow(vw *viewerWindow, cfg remote.Config) {
	vw.cfg, vw.haveCfg = cfg, true
	if vw.owner == nil || vw.id == 0 {
		return
	}
	cfg.WindowID = vw.id
	v.mu.Lock()
	a := v.cur
	v.mu.Unlock()
	if a != nil && a == vw.owner {
		_ = a.conn.Send(&cfg)
	}
}

// reconfigureWindow tells the app vw's Config after something other than its
// size changed (or right after rebinding a reusable window to a new app).
func (v *session) reconfigureWindow(vw *viewerWindow) {
	if vw == nil || vw.win == nil || !vw.haveCfg {
		return
	}
	scale := vw.cfg.Scale
	if s := vw.win.DeviceScaleFactor(); s > 0 {
		scale = s
		vw.scale = s
	}
	next := viewer.Config(vw.win, vw.cfg.Width, vw.cfg.Height, scale, vw.focused)
	vw.pixels = image.Pt(next.PixelWidth, next.PixelHeight)
	v.configureWindow(vw, next)
}

const saveDebounce = time.Second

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

var saveMu sync.Mutex

// saveState keeps the window's geometry for the project, if it changed.
func (v *session) saveState() {
	v.mu.Lock()
	g, set := v.geom, v.geomSet
	v.mu.Unlock()
	if !set || !g.valid() {
		return
	}
	saveMu.Lock()
	defer saveMu.Unlock()
	if v.haveSaved && v.saved == g {
		return
	}
	if err := saveState(v.statePath, v.opts.project, g); err != nil {
		log.Printf("remembering the window: %v", err)
		return
	}
	v.saved, v.haveSaved = g, true
}
