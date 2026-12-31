// Package remotedisplay says whether the app's window is shown by another
// process: ggui dev's viewer (see cmd/ggviewer and ggwd.Remote). Such an
// app opens no local OS window of its own: windows, displays, native menu
// bars, context menus, tray icons, modal dialogs, outbound file drags, and
// accessibility trees are routed through the viewer over ggwd's remote
// protocol. Packages that bridge or adapt behavior ask On, and anything that
// cannot be forwarded is reported once on stderr with Notice.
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
