//go:build (unix && !ios && !android) || windows

package main

import (
	"image"
	"log"
	"slices"
	"sync"

	"github.com/ggstaxx/ggfx"
	"github.com/ggstaxx/ggwd"
	"github.com/ggstaxx/ggwd/remote"
	"github.com/ggstaxx/ggwd/remote/viewer"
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
	ax          axBridge
	axWanted    bool
	axMu        sync.Mutex
	axOwner     *app
	axWinID     uint32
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
		vw.setAXBinding(nil, 0)
		vw.axWanted = false
		if vw.ax != nil {
			vw.ax.Reset()
		}
		viewer.ResetWindow(vw.win)
		if vw.lastOpts != nil {
			vw.lastOpts.MousePassthrough = false
		}
		if !slices.Contains(v.reusable, vw) {
			v.reusable = append(v.reusable, vw)
		}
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
		case *remote.SetSemantics:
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
		case *remote.SetSemantics:
			v.applySetSemantics(m)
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
		cand.setAXBinding(cur, o.WindowID)
		cand.axWanted = false
		v.wins[o.WindowID] = cand

		restored := cand.restored
		if cand.lastOpts == nil && o.Identity != "" {
			// The app manages this window's remembered placement via Config.Remember;
			// honor its OpenWindow geometry instead of the viewer's generic cache.
			restored = false
			cand.restored = false
		}
		c := planOptions(cand.lastOpts, o, cand.title, restored)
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
		v.syncSemanticsWanted(cand)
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
	v.initWindowAX(vw)
	vw.setAXBinding(cur, o.WindowID)
	v.syncSemanticsWanted(vw)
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
	vw.setAXBinding(nil, 0)
	vw.axWanted = false
	if vw.ax != nil {
		vw.ax.Reset()
	}
	if vw == v.mainWin {
		v.promoteMainWin(vw)
	}
	if vw.win != nil {
		vw.win.Close()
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
		vw.setAXBinding(nil, 0)
		vw.axWanted = false
		if vw.ax != nil {
			vw.ax.Close()
			vw.ax = nil
		}
		if vw.persistGeom && vw.identity == "" {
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

// closeAllWindows closes every open host window (used on full viewer quit).
func (v *session) closeAllWindows() {
	all := make([]*ggwd.Window, 0, len(v.byNative))
	for nw := range v.byNative {
		all = append(all, nw)
	}
	for _, nw := range all {
		nw.Close()
	}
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

// resolveWindow returns the viewerWindow for windowID (0 defaults to mainWin).
func (v *session) resolveWindow(windowID uint32) *viewerWindow {
	if windowID != 0 {
		return v.wins[windowID]
	}
	return v.mainWin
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
