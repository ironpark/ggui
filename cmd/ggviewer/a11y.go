//go:build (unix && !ios && !android) || windows

package main

import (
	"log"

	"github.com/ggstaxx/ggwd"
	"github.com/ggstaxx/ggwd/remote"
	"github.com/ironpark/ggui/internal/a11y"
	"github.com/ironpark/ggui/internal/platform/a11ybridge"
)

// axBridge is the per-window accessibility bridge hosted by the viewer on its
// real native window. Replaced in tests so semantics bridging and action
// forwarding can be verified without VoiceOver or Windows UI Automation.
type axBridge interface {
	Start(act func(a11y.NodeID, a11y.Action), mode a11y.Mode)
	SetWindow(w *ggwd.Window)
	SetOnQuery(fn func())
	PollActive() bool
	PollActiveNow() bool
	Publish(t *a11y.SemTree, notices []a11y.Announcement, always bool)
	Reset()
	Close()
}

type nativeAXBridge struct {
	a11ybridge.Bridge
}

func (b *nativeAXBridge) Publish(t *a11y.SemTree, notices []a11y.Announcement, always bool) {
	if always {
		b.Bridge.PublishForced(t, notices)
		return
	}
	b.Bridge.Publish(t, notices)
}

func (v *session) makeAX() axBridge {
	if v.newAX != nil {
		return v.newAX()
	}
	return &nativeAXBridge{}
}

func (vw *viewerWindow) setAXBinding(owner *app, id uint32) {
	vw.axMu.Lock()
	vw.axOwner = owner
	vw.axWinID = id
	vw.axMu.Unlock()
}

func (v *session) initWindowAX(vw *viewerWindow) {
	if vw == nil || vw.ax != nil {
		return
	}
	ax := v.makeAX()
	if ax == nil {
		return
	}
	ax.Start(func(id a11y.NodeID, act a11y.Action) {
		v.sendPerformAction(vw, id, act)
	}, a11y.Auto)
	ax.SetOnQuery(v.requestAXSync)
	ax.SetWindow(vw.win)
	vw.ax = ax
}

// requestAXSync wakes the viewer main loop to check whether an assistive
// technology attached to an idle host window.
func (v *session) requestAXSync() {
	v.mu.Lock()
	already := v.req.syncAX
	v.req.syncAX = true
	v.mu.Unlock()
	if !already {
		v.wake()
	}
}

// sendPerformAction forwards an assistive technology command from the host
// window's accessibility bridge back to the attached app without blocking the
// OS accessibility callback thread on socket I/O.
func (v *session) sendPerformAction(vw *viewerWindow, id a11y.NodeID, act a11y.Action) {
	vw.axMu.Lock()
	owner, winID := vw.axOwner, vw.axWinID
	vw.axMu.Unlock()
	if owner == nil || winID == 0 || !v.isCurrent(owner) {
		return
	}
	data := a11y.EncodeAction(id, act)
	go func() {
		_ = owner.conn.Send(&remote.PerformAction{WindowID: winID, Data: data})
	}()
}

// syncSemanticsWanted checks whether an assistive technology is attached to
// vw's native window and notifies the bound app on state transitions.
// Main thread only.
func (v *session) syncSemanticsWanted(vw *viewerWindow) {
	v.syncSemanticsWantedWith(vw, false)
}

// syncSemanticsWantedNow immediately polls the platform accessibility state
// for vw, bypassing the periodic poll cooldown. Main thread only.
func (v *session) syncSemanticsWantedNow(vw *viewerWindow) {
	v.syncSemanticsWantedWith(vw, true)
}

func (v *session) syncSemanticsWantedWith(vw *viewerWindow, immediate bool) {
	if vw == nil || vw.ax == nil || vw.owner == nil || vw.id == 0 {
		return
	}
	var active bool
	if immediate {
		active = vw.ax.PollActiveNow()
	} else {
		active = vw.ax.PollActive()
	}
	if active == vw.axWanted {
		return
	}
	vw.axWanted = active
	if v.isCurrent(vw.owner) {
		_ = vw.owner.conn.Send(&remote.SemanticsWanted{WindowID: vw.id, Active: active})
	}
}

func (v *session) applySetSemantics(m *remote.SetSemantics) {
	vw := v.wins[m.WindowID]
	if vw == nil || vw.ax == nil {
		return
	}
	tree, notices, always, err := a11y.DecodeSnapshot(m.Data)
	if err != nil {
		if v.opts.debug {
			log.Printf("window %d: decode semantics: %v", m.WindowID, err)
		}
		return
	}
	vw.ax.Publish(tree, notices, always)
}
