// Package remotedisplay says whether the app's window is shown by another
// process: ggui dev's viewer (see cmd/ggviewer and ggwd.Remote). Such an
// app opens no window of its own: its window, native menu bar (on macOS),
// and system tray icons are forwarded to the viewer, while native popup
// menus and the accessibility tree remain local-only. The packages that use
// those ask On and take their in-window or empty path instead, and what
// still cannot be done is said once on stderr with Notice.
//
// It is known before Run, from the build and the environment, by the rule
// ggwd decides by when Run starts: an app built with the ggwd_remote tag
// and started with ggwd/remote.EnvSocket set.
package remotedisplay

import (
	"fmt"
	"os"
	"sync"
)

// On reports whether the app's window is shown by a viewer.
func On() bool { return on() }

// notices holds the notices already given.
var notices sync.Map

// Notice says, once per what, that what does not happen while ggui dev's
// viewer shows the app. It does nothing in any other app.
func Notice(what string) {
	if !On() {
		return
	}
	if _, dup := notices.LoadOrStore(what, true); !dup {
		fmt.Fprintf(os.Stderr, "ggui: %s while ggui dev's viewer shows the app; ggui dev --display=window or a release build does\n", what)
	}
}

// ErrOneWindow wraps the error of a window the viewer cannot show.
func ErrOneWindow(err error) error {
	if !On() {
		return err
	}
	return fmt.Errorf("ggui: ggui dev's viewer shows one window; ggui dev --display=window opens more: %w", err)
}
