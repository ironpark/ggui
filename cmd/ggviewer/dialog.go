//go:build (unix && !ios && !android) || windows

package main

import (
	"errors"

	"github.com/ggstaxx/ggwd"
	"github.com/ggstaxx/ggwd/remote"
	"github.com/ironpark/ggui/platform"
)

// dialogHost presents modal file and message dialogs requested by an attached
// remote app. Replaced in tests so dialog forwarding and window ownership
// checks can be exercised without opening OS sheets or dialogs.
type dialogHost interface {
	ShowDialog(onMain func(func()), resolve func() (win *ggwd.Window, ok bool), m *remote.ShowDialog) remote.DialogResult
}

type nativeDialogHost struct{}

// handleShowDialog runs in its own goroutine so modal OS dialogs never stall
// the app's socket reader.
func (v *session) handleShowDialog(a *app, m *remote.ShowDialog) {
	if !v.isCurrent(a) {
		_ = a.conn.Send(&remote.DialogResult{
			Seq:    m.Seq,
			Status: remote.DialogError,
			Error:  "app is no longer active",
		})
		return
	}
	resolve := func() (*ggwd.Window, bool) {
		if !v.isCurrent(a) {
			return nil, false
		}
		if m.WindowID == 0 {
			return nil, true
		}
		vw := v.wins[m.WindowID]
		if vw == nil || vw.owner != a {
			return nil, false
		}
		return vw.win, true
	}
	v.modalMu.Lock()
	res := v.dialogs.ShowDialog(v.onMain, resolve, m)
	v.modalMu.Unlock()
	res.Seq = m.Seq
	_ = a.conn.Send(&res)
}

func runDialogRequest(d platform.Dialogs, m *remote.ShowDialog) remote.DialogResult {
	res := remote.DialogResult{Seq: m.Seq}
	if m.Kind == remote.DialogMessage {
		var mk platform.MessageKind
		switch m.MessageKind {
		case remote.DialogMessageWarning:
			mk = platform.MessageWarning
		case remote.DialogMessageError:
			mk = platform.MessageError
		case remote.DialogMessageQuestion:
			mk = platform.MessageQuestion
		default:
			mk = platform.MessageInfo
		}
		btn, err := d.Message(platform.Message{
			Kind:    mk,
			Title:   m.Title,
			Detail:  m.Detail,
			Buttons: m.Buttons,
		})
		if err != nil {
			res.Status, res.Error = mapDialogError(err)
			return res
		}
		res.Status = remote.DialogOK
		res.Button = int32(btn)
		return res
	}

	fd := platform.FileDialog{
		Title:     m.Title,
		Directory: m.Directory,
		FileName:  m.FileName,
	}
	if len(m.Filters) > 0 {
		fd.Filters = make([]platform.FileFilter, len(m.Filters))
		for i, f := range m.Filters {
			fd.Filters[i] = platform.FileFilter{
				Name:       f.Name,
				Extensions: f.Extensions,
			}
		}
	}

	var (
		paths []string
		err   error
	)
	switch m.Kind {
	case remote.DialogOpenFile:
		var p string
		p, err = d.OpenFile(fd)
		if err == nil {
			paths = []string{p}
		}
	case remote.DialogOpenFiles:
		paths, err = d.OpenFiles(fd)
	case remote.DialogPickFolder:
		var p string
		p, err = d.PickFolder(fd)
		if err == nil {
			paths = []string{p}
		}
	case remote.DialogSaveFile:
		var p string
		p, err = d.SaveFile(fd)
		if err == nil {
			paths = []string{p}
		}
	default:
		res.Status = remote.DialogUnsupported
		return res
	}
	if err != nil {
		res.Status, res.Error = mapDialogError(err)
		return res
	}
	res.Status = remote.DialogOK
	res.Paths = paths
	return res
}

func mapDialogError(err error) (status uint8, msg string) {
	switch {
	case errors.Is(err, platform.ErrCanceled):
		return remote.DialogCanceled, ""
	case errors.Is(err, platform.ErrUnsupported), errors.Is(err, errors.ErrUnsupported):
		return remote.DialogUnsupported, ""
	default:
		return remote.DialogError, err.Error()
	}
}
