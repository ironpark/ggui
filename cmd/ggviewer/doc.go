// Command ggviewer shows the window of a ggui app that runs in another
// process, so that the app can be rebuilt and restarted while its window
// stays: the dev mode of the ggui command.
// The app rebuilds its tree with ggui.NewApp on each restart.
// State marked with DevKeep can survive a restart. Build the viewer from
// the module of the app it shows so both speak the same protocol:
//
//	go build github.com/ironpark/ggui/cmd/ggviewer
//
// The viewer listens on a unix socket. An app built with -tags ggwd_remote
// and started with GGWD_REMOTE_SOCKET set to that socket opens no window
// and no GPU device of its own: it draws through a remote driver, whose
// batches the viewer replays into its window, and gets its input from the
// viewer's window (see github.com/ironpark/ggwd/remote). When the app ends,
// the viewer keeps its last frame; the next app that connects takes the
// window over, and its first frame replaces the last one. The window opens
// with the first app's options and applies the window and titlebar settings
// (title, size limits, resizability, decoration, hidden titlebar and traffic
// lights, floating, icon, appearance, dock icon, native menu bar and system
// tray icons) of every app that attaches; a new size or position only when an app asks for
// another than the one before. With -project, the window's position and size
// are kept for the project under the user's cache directory, and a later
// session opens the window there.
//
// Usage:
//
//	ggviewer -socket path [-project key] [-debug]
//
// # Control channel
//
// The launcher controls the viewer through its stdin and hears from it on
// its stdout, a JSON object a line each way. The viewer exits when its
// stdin closes, so it does not outlive a launcher that dies. Logs go to
// stderr.
//
// Commands, on stdin:
//
//	{"type":"building"}
//		A build runs: the window notes it in a corner.
//	{"type":"build-failed","output":"..."}
//		The build failed: the window shows the compiler's output over the
//		lower part of the app's last frame, scrolled with the wheel.
//	{"type":"app-exited","status":"exit status 2","output":"..."}
//		The app ended on its own: the window says how, with what it printed.
//	{"type":"clear"}
//		Removes what the window shows of these.
//	{"type":"quit"}
//		Closes the window and ends the viewer.
//
// An app's first frame removes what the window shows of them too. A
// build-failed or app-exited before any app connected opens a window to
// show it in. With -debug, the viewer also takes these, for tests:
//
//	{"type":"debug-dump","path":"/tmp/w.png","window_id":1}
//		Writes what the window (or main window when window_id is 0) shows to a PNG, then says dumped.
//	{"type":"debug-window","action":"hide","window_id":1}
//		hide, show, minimize, restore, focus, close, as the window's close
//		button does, or resize with "width" and "height".
//	{"type":"debug-input","window_id":1,"input":{"kind":2,"x":10,"y":20,"pressed":true}}
//		Sends the app an Input of package ggwd/remote as if the window got
//		it; after the first, the window's own input goes nowhere.
//
// Events, on stdout:
//
//	{"type":"ready","socket":"/abs/path"}       listening; start apps
//	{"type":"app-attached","pid":123}           an app connected
//	{"type":"first-frame","pid":123}            its first frame shows
//	{"type":"app-detached","pid":123}           it went away
//	{"type":"window-closed"}                    all viewer windows closed; the viewer ends
//	{"type":"dumped","path":"/tmp/w.png","window_id":1} a debug-dump is written
//
// Closing the window asks the app to close, which it may refuse; when it
// closes, or when no app is attached, the window closes and the viewer
// ends. An app that closes its window unasked, as App.Quit does, ends as
// one that exits: the window stays for the next. The viewer runs on unix
// systems and on Windows 10 1803 or later, whose unix sockets it listens
// on; an app's clipboard requests are answered from the system's
// clipboard, and on Windows the app's process may bring its dialogs to
// the front while the user works in the window.
package main
