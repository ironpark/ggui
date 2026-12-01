//go:build ggwd_remote && ((unix && !android && !ios) || windows) && !nintendosdk && !playstation5

package remotedisplay_test

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ironpark/ggui/internal/platform/remotedisplay"
)

func TestRemoteNoticeOnceAndErrOneWindow(t *testing.T) {
	t.Setenv("GGWD_REMOTE_SOCKET", filepath.Join(t.TempDir(), "viewer.sock"))
	if !remotedisplay.On() {
		t.Fatal("On() = false with GGWD_REMOTE_SOCKET set")
	}

	base := errors.New("ui: an app shown by a remote viewer has one window")
	err := remotedisplay.ErrOneWindow(base)
	if !errors.Is(err, base) || !strings.Contains(err.Error(), "--display=window") {
		t.Errorf("ErrOneWindow = %v; want it to wrap the cause and name ggui dev --display=window", err)
	}

	r, w, pipeErr := os.Pipe()
	if pipeErr != nil {
		t.Fatal(pipeErr)
	}
	stderr := os.Stderr
	os.Stderr = w
	remotedisplay.Notice("test-only remote feature does not show")
	remotedisplay.Notice("test-only remote feature does not show")
	os.Stderr = stderr
	w.Close()
	out, _ := io.ReadAll(r)
	r.Close()
	if got := strings.Count(string(out), "test-only remote feature does not show"); got != 1 {
		t.Errorf("Notice printed %d times, want 1; output=%q", got, string(out))
	}
}
