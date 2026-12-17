//go:build windows

package webview

import (
	"errors"

	"golang.org/x/sys/windows"
)

const stillActiveExitCode = 259

// osProcessAlive reports whether pid refers to a currently running Windows
// process. Errors such as ERROR_ACCESS_DENIED fail safe (return true) so the
// startup stale-UDF sweep never deletes a live process's ephemeral folder.
func osProcessAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		// ERROR_INVALID_PARAMETER indicates no process with that PID exists.
		if errors.Is(err, windows.ERROR_INVALID_PARAMETER) {
			return false
		}
		// Access denied or transient failure: assume alive (fail-safe).
		return true
	}
	defer windows.CloseHandle(h)
	var code uint32
	if err := windows.GetExitCodeProcess(h, &code); err != nil {
		return true
	}
	return code == stillActiveExitCode
}
