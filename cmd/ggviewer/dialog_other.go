//go:build (unix && !ios && !android && !linux && !freebsd && !netbsd && !openbsd && !dragonfly) || windows

package main

import (
	"github.com/ggstaxx/ggwd"
	"github.com/ggstaxx/ggwd/native"
	"github.com/ggstaxx/ggwd/remote"
	"github.com/ironpark/ggui/platform"
)

// ShowDialog resolves the target window and runs the modal sheet/dialog inside
// the same main-thread callback so the host NSWindow/HWND cannot be closed
// between handle lookup and dialog presentation.
func (nativeDialogHost) ShowDialog(onMain func(func()), resolve func() (*ggwd.Window, bool), m *remote.ShowDialog) remote.DialogResult {
	res := remote.DialogResult{Seq: m.Seq, Status: remote.DialogCanceled}
	onMain(func() {
		win, ok := resolve()
		if !ok {
			res = remote.DialogResult{
				Seq:    m.Seq,
				Status: remote.DialogError,
				Error:  "window not found",
			}
			return
		}
		var owner uintptr
		if win != nil {
			owner = native.Handle(win)
		}
		res = runDialogRequest(platform.NativeDialogsForWindow(func() uintptr { return owner }), m)
	})
	return res
}
