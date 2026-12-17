//go:build !windows && !unix

package webview

// osProcessAlive defaults to true (fail-safe) on platforms without OS PID probes.
func osProcessAlive(pid int) bool {
	return pid > 0
}
