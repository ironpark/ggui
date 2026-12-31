package platform

import (
	"errors"

	"github.com/ggstaxx/ggwd"
	"github.com/ironpark/ggui/internal/platform/remotedisplay"
)

// NativeDialogsForRemote binds dialogs to the caller's native window and
// portal parent exporter when running locally, and to remoteWindow when
// running under a remote viewer supporting forwarded dialogs.
func NativeDialogsForRemote(
	window func() uintptr,
	portalParent func() (string, func()),
	remoteWindow func() *ggwd.Window,
) Dialogs {
	return nativePicker{
		window:       window,
		portalParent: portalParent,
		remoteWindow: remoteWindow,
	}
}

var (
	remoteDialogsSupported = ggwd.RemoteDialogsSupported
	showRemoteDialog       = ggwd.ShowRemoteDialog
)

func (p nativePicker) remoteWin() *ggwd.Window {
	if p.remoteWindow != nil {
		return p.remoteWindow()
	}
	return nil
}

func (p nativePicker) tryRemoteFileDialog(k dialogKind, d FileDialog) ([]string, bool, error) {
	if !remotedisplay.On() || !remoteDialogsSupported() {
		return nil, false, nil
	}
	var rkind ggwd.RemoteDialogKind
	switch k {
	case kindOpen:
		rkind = ggwd.RemoteDialogOpenFile
	case kindOpenMultiple:
		rkind = ggwd.RemoteDialogOpenFiles
	case kindFolder:
		rkind = ggwd.RemoteDialogPickFolder
	case kindSave:
		rkind = ggwd.RemoteDialogSaveFile
	default:
		return nil, true, ErrUnsupported
	}
	var filters []ggwd.RemoteDialogFilter
	if len(d.Filters) > 0 {
		filters = make([]ggwd.RemoteDialogFilter, len(d.Filters))
		for i, f := range d.Filters {
			filters[i] = ggwd.RemoteDialogFilter{
				Name:       f.Name,
				Extensions: f.Extensions,
			}
		}
	}
	res, err := showRemoteDialog(p.remoteWin(), ggwd.RemoteDialogRequest{
		Kind:      rkind,
		Title:     d.Title,
		Directory: d.Directory,
		FileName:  d.FileName,
		Filters:   filters,
	})
	if err != nil {
		if errors.Is(err, errors.ErrUnsupported) {
			return nil, false, nil
		}
		return nil, true, err
	}
	switch res.Status {
	case ggwd.RemoteDialogOK:
		return res.Paths, true, nil
	case ggwd.RemoteDialogCanceled:
		return nil, true, ErrCanceled
	case ggwd.RemoteDialogUnsupported:
		return nil, true, ErrUnsupported
	default:
		if res.Error != "" {
			return nil, true, errors.New(res.Error)
		}
		return nil, true, errors.New("platform: remote dialog failed")
	}
}

func (p nativePicker) tryRemoteMessageDialog(m Message) (int, bool, error) {
	if !remotedisplay.On() || !remoteDialogsSupported() {
		return 0, false, nil
	}
	var mk ggwd.RemoteDialogMessageKind
	switch m.Kind {
	case MessageWarning:
		mk = ggwd.RemoteDialogMessageWarning
	case MessageError:
		mk = ggwd.RemoteDialogMessageError
	case MessageQuestion:
		mk = ggwd.RemoteDialogMessageQuestion
	default:
		mk = ggwd.RemoteDialogMessageInfo
	}
	res, err := showRemoteDialog(p.remoteWin(), ggwd.RemoteDialogRequest{
		Kind:        ggwd.RemoteDialogMessage,
		Title:       m.Title,
		MessageKind: mk,
		Detail:      m.Detail,
		Buttons:     m.Buttons,
	})
	if err != nil {
		if errors.Is(err, errors.ErrUnsupported) {
			return 0, false, nil
		}
		return 0, true, err
	}
	switch res.Status {
	case ggwd.RemoteDialogOK:
		return res.Button, true, nil
	case ggwd.RemoteDialogCanceled:
		return 0, true, ErrCanceled
	case ggwd.RemoteDialogUnsupported:
		return 0, true, ErrUnsupported
	default:
		if res.Error != "" {
			return 0, true, errors.New(res.Error)
		}
		return 0, true, errors.New("platform: remote dialog failed")
	}
}
