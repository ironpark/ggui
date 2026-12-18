//go:build linux

package webview

import (
	"fmt"
	"os"
	"strconv"

	"golang.org/x/sys/unix"
)

// openInheritedIPCConn opens the helper end of the socketpair inherited from
// the parent process (via GGUI_WEBVIEW_HELPER_FD, defaulting to fd 3).
// It immediately sets CLOEXEC on the FD so WebKit subprocesses cannot inherit it.
func openInheritedIPCConn() (*ipcConn, error) {
	fd := DefaultHelperFD
	if raw := os.Getenv(HelperFDEnv); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 3 {
			return nil, fmt.Errorf("webview/ipc: invalid %s=%q", HelperFDEnv, raw)
		}
		fd = v
	}
	unix.CloseOnExec(fd)
	if _, err := unix.GetsockoptInt(fd, unix.SOL_SOCKET, unix.SO_TYPE); err != nil {
		return nil, fmt.Errorf("webview/ipc: fd %d is not a valid socket: %w", fd, err)
	}
	return newIPCConnFromFD(fd, "webview-ipc-helper")
}
