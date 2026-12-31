//go:build (unix && !ios && !android) || windows

package main

import (
	"image"
	"log"

	"github.com/ggstaxx/ggwd"
	"github.com/ggstaxx/ggwd/remote"
	"github.com/ggstaxx/ggwd/remote/viewer"
	"github.com/ironpark/ggui/wdfx"
)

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
	v.syncSemanticsWanted(vw)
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
	if vw.persistGeom && vw.identity == "" && vw.state == ggwd.WindowStateNormal {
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
	if vw.persistGeom && vw.identity == "" && vw.state == ggwd.WindowStateNormal {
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
	v.syncSemanticsWanted(vw)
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

// closeRequest hands a bound window's close button to the app, keeping the
// window open. Unbound reusable windows close immediately.
func (v *session) closeRequest(ev ggwd.CloseEvent) {
	vw := v.byNative[ev.Window]
	if v.askClose(vw) {
		ev.KeepOpen()
	}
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
