//go:build (linux && !android) || freebsd || netbsd || openbsd || dragonfly

package main

import (
	"github.com/ggstaxx/ggwd"
	"github.com/ggstaxx/ggwd/native"
	"github.com/ggstaxx/ggwd/remote"
	"github.com/ironpark/ggui/platform"
)

// ShowDialog resolves the owner window handle (and exports any Wayland portal
// parent handle) on the main thread, then runs XDG Desktop Portal / zenity /
// kdialog off the main thread so the viewer stays responsive while the dialog
// is open.
func (nativeDialogHost) ShowDialog(onMain func(func()), resolve func() (*ggwd.Window, bool), m *remote.ShowDialog) remote.DialogResult {
	var (
		ran       bool
		ok        bool
		owner     uintptr
		parentStr string
		release   func()
	)
	onMain(func() {
		ran = true
		var win *ggwd.Window
		win, ok = resolve()
		if !ok || win == nil {
			return
		}
		owner = native.Handle(win)
		if native.CurrentPlatform() == native.PlatformWayland {
			h, rel := native.ExportWaylandHandle(win)
			if h != "" {
				parentStr = "wayland:" + h
				release = rel
			} else if rel != nil {
				rel()
			}
		}
	})
	if !ran {
		return remote.DialogResult{Seq: m.Seq, Status: remote.DialogCanceled}
	}
	if !ok {
		return remote.DialogResult{
			Seq:    m.Seq,
			Status: remote.DialogError,
			Error:  "window not found",
		}
	}
	if release != nil {
		defer onMain(release)
	}
	dlg := platform.NativeDialogsForPortalParent(
		func() uintptr { return owner },
		func() (string, func()) { return parentStr, func() {} },
	)
	return runDialogRequest(dlg, m)
}
