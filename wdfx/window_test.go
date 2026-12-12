//go:build (unix && !ios && !android) || windows

package wdfx_test

import (
	"fmt"
	"os"
	"runtime"
	"testing"
)

func init() {
	// ggwd.Run runs on the main thread.
	runtime.LockOSThread()
}

// Each window loop needs the process's main thread and can run only once.
func TestMain(m *testing.M) {
	if os.Getenv("WDFX_WINDOW_CHILD") == "1" {
		if err := runWindowApp(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}
