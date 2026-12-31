//go:build ggwd_remote && ((unix && !android && !ios) || windows)

package platform

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"github.com/ggstaxx/ggwd"
)

func TestRemoteDialogsForwarding(t *testing.T) {
	t.Setenv("GGWD_REMOTE_SOCKET", filepath.Join(t.TempDir(), "viewer.sock"))

	origSupported := remoteDialogsSupported
	origShow := showRemoteDialog
	t.Cleanup(func() {
		remoteDialogsSupported = origSupported
		showRemoteDialog = origShow
	})

	remoteDialogsSupported = func() bool { return true }

	var (
		dummyWin ggwd.Window
		gotWin   *ggwd.Window
		gotReq   ggwd.RemoteDialogRequest
		nextRes  ggwd.RemoteDialogResult
		nextErr  error
	)
	showRemoteDialog = func(w *ggwd.Window, req ggwd.RemoteDialogRequest) (ggwd.RemoteDialogResult, error) {
		gotWin = w
		gotReq = req
		return nextRes, nextErr
	}

	d := NativeDialogsForRemote(nil, nil, func() *ggwd.Window { return &dummyWin })

	// OpenFile success.
	nextRes = ggwd.RemoteDialogResult{Status: ggwd.RemoteDialogOK, Paths: []string{"/tmp/a.txt"}}
	gotPath, err := d.OpenFile(FileDialog{
		Title:     "Open",
		Directory: "/tmp",
		Filters:   []FileFilter{{Name: "Text", Extensions: []string{"txt"}}},
	})
	if err != nil || gotPath != "/tmp/a.txt" {
		t.Fatalf("OpenFile = %q, %v; want /tmp/a.txt, nil", gotPath, err)
	}
	if gotWin != &dummyWin || gotReq.Kind != ggwd.RemoteDialogOpenFile || gotReq.Title != "Open" || len(gotReq.Filters) != 1 {
		t.Fatalf("OpenFile forwarded win=%p req=%+v", gotWin, gotReq)
	}

	// OpenFiles success.
	nextRes = ggwd.RemoteDialogResult{Status: ggwd.RemoteDialogOK, Paths: []string{"/tmp/a.txt", "/tmp/b.txt"}}
	gotPaths, err := d.OpenFiles(FileDialog{Title: "Multi"})
	if err != nil || !slices.Equal(gotPaths, []string{"/tmp/a.txt", "/tmp/b.txt"}) || gotReq.Kind != ggwd.RemoteDialogOpenFiles {
		t.Fatalf("OpenFiles = %v, %v (kind=%d)", gotPaths, err, gotReq.Kind)
	}

	// PickFolder canceled.
	nextRes = ggwd.RemoteDialogResult{Status: ggwd.RemoteDialogCanceled}
	if _, err := d.PickFolder(FileDialog{}); !errors.Is(err, ErrCanceled) || gotReq.Kind != ggwd.RemoteDialogPickFolder {
		t.Fatalf("PickFolder canceled err = %v (kind=%d)", err, gotReq.Kind)
	}

	// SaveFile error + unsupported.
	nextRes = ggwd.RemoteDialogResult{Status: ggwd.RemoteDialogError, Error: "portal died"}
	if _, err := d.SaveFile(FileDialog{FileName: "out.txt"}); err == nil || err.Error() != "portal died" || gotReq.Kind != ggwd.RemoteDialogSaveFile || gotReq.FileName != "out.txt" {
		t.Fatalf("SaveFile error = %v (req=%+v)", err, gotReq)
	}
	nextRes = ggwd.RemoteDialogResult{Status: ggwd.RemoteDialogUnsupported}
	if _, err := d.SaveFile(FileDialog{}); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("SaveFile unsupported err = %v, want ErrUnsupported", err)
	}

	// Message dialog (unowned App.Dialogs() uses nil window).
	appDialogs := NativeDialogs()
	nextRes = ggwd.RemoteDialogResult{Status: ggwd.RemoteDialogOK, Button: 1}
	btn, err := appDialogs.Message(Message{
		Kind:    MessageWarning,
		Title:   "Overwrite?",
		Detail:  "Existing file will be replaced.",
		Buttons: []string{"Replace", "Cancel"},
	})
	if err != nil || btn != 1 {
		t.Fatalf("Message = %d, %v; want 1, nil", btn, err)
	}
	if gotWin != nil || gotReq.Kind != ggwd.RemoteDialogMessage || gotReq.MessageKind != ggwd.RemoteDialogMessageWarning || !slices.Equal(gotReq.Buttons, []string{"Replace", "Cancel"}) {
		t.Fatalf("Message forwarded win=%p req=%+v", gotWin, gotReq)
	}

	// ErrUnsupported from transport falls back (returns handled=false).
	nextErr = errors.ErrUnsupported
	p := d.(nativePicker)
	if _, handled, err := p.tryRemoteFileDialog(kindOpen, FileDialog{}); handled || err != nil {
		t.Fatalf("ErrUnsupported fallback file = handled=%v err=%v, want false, nil", handled, err)
	}
	if _, handled, err := p.tryRemoteMessageDialog(Message{Title: "Hi"}); handled || err != nil {
		t.Fatalf("ErrUnsupported fallback message = handled=%v err=%v, want false, nil", handled, err)
	}
}
