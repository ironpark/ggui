//go:build (unix && !ios && !android) || windows

package main

import "github.com/ironpark/ggwd"

// command does a command of the launcher's.
func (v *session) command(c command) {
	requestFrame := false
	v.mu.Lock()
	setOverlay := func(o overlay) {
		v.ov = o
		v.ovSerial++
		requestFrame = true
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
		v.quitLocked()
	case cmdDebugDump:
		v.req.dumps = append(v.req.dumps, dumpReq{path: c.Path, windowID: c.WindowID})
	case cmdDebugWindow:
		v.req.actions = append(v.req.actions, c)
	case cmdDebugInput:
		v.req.inputs = append(v.req.inputs, c)
	}
	v.mu.Unlock()
	if requestFrame {
		if w := v.win.Load(); w != nil {
			w.RequestFrame()
		}
	}
	v.wake()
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

// pumpScript does what the launcher's debug commands asked: scripted input
// and screenshot dumps.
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
}
