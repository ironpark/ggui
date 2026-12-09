package remotedisplay_test

import (
	"os"
	"testing"

	"github.com/ironpark/ggui/internal/platform/remotedisplay"
)

// Outside ggui dev's viewer, Notice says nothing.
func TestNoticesOnlyInARemoteApp(t *testing.T) {
	if remotedisplay.On() {
		t.Skip("runs as a remote app")
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stderr := os.Stderr
	os.Stderr = w
	remotedisplay.Notice("something does not show")
	os.Stderr = stderr
	w.Close()
	if n, _ := r.Read(make([]byte, 1)); n != 0 {
		t.Error("Notice wrote to stderr in an ordinary app")
	}
	r.Close()
}
