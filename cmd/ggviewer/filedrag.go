//go:build (unix && !ios && !android) || windows

package main

import (
	"bytes"
	"errors"
	"image"
	"image/png"

	"github.com/ggstaxx/ggwd"
	"github.com/ggstaxx/ggwd/remote"
	"github.com/ironpark/ggui/internal/platform/filedrag"
	"github.com/ironpark/ggui/platform"
)

// fileDragHost starts OS-native outbound copy-only file drags for an attached
// remote app. Replaced in tests so drag forwarding can be verified without OS
// drag sessions.
type fileDragHost interface {
	Start(win *ggwd.Window, paths []string, icon image.Image, onEnd func(dropped bool)) error
}

type nativeFileDragHost struct{}

func (nativeFileDragHost) Start(win *ggwd.Window, paths []string, icon image.Image, onEnd func(dropped bool)) error {
	return filedrag.Start(win, paths, icon, onEnd)
}

func (v *session) handleStartFileDrag(a *app, m *remote.StartFileDrag) {
	if !v.isCurrent(a) {
		_ = a.conn.Send(&remote.FileDragStarted{
			Seq:    m.Seq,
			Status: remote.FileDragError,
			Error:  "app is no longer active",
		})
		return
	}

	var iconImg image.Image
	if len(m.IconPNG) > 0 {
		if decoded, err := png.Decode(bytes.NewReader(m.IconPNG)); err == nil {
			iconImg = decoded
		}
	}

	// Ensure FileDragStarted always hits the wire before FileDragEnded even if
	// the host drag callback completes immediately, and never block the OS drag
	// callback thread on socket I/O.
	started := make(chan struct{})
	onEnd := func(dropped bool) {
		go func() {
			<-started
			_ = a.conn.Send(&remote.FileDragEnded{Seq: m.Seq, Dropped: dropped})
		}()
	}

	var (
		ran    bool
		status uint8 = remote.FileDragError
		errMsg       = "viewer not running"
	)
	v.onMain(func() {
		ran = true
		if !v.isCurrent(a) {
			status = remote.FileDragError
			errMsg = "app is no longer active"
			return
		}
		vw := v.wins[m.WindowID]
		if vw == nil || vw.owner != a {
			status = remote.FileDragError
			errMsg = "window not found"
			return
		}
		err := v.drags.Start(vw.win, m.Paths, iconImg, onEnd)
		switch {
		case err == nil:
			status = remote.FileDragOK
			errMsg = ""
		case errors.Is(err, filedrag.ErrNoDragGesture):
			status = remote.FileDragNoGesture
			errMsg = ""
		case errors.Is(err, filedrag.ErrDragInProgress):
			status = remote.FileDragInProgress
			errMsg = ""
		case errors.Is(err, platform.ErrUnsupported), errors.Is(err, errors.ErrUnsupported):
			status = remote.FileDragUnsupported
			errMsg = ""
		default:
			status = remote.FileDragError
			errMsg = err.Error()
		}
	})
	if !ran {
		status = remote.FileDragError
		errMsg = "viewer not running"
	}
	_ = a.conn.Send(&remote.FileDragStarted{Seq: m.Seq, Status: status, Error: errMsg})
	close(started)
}
