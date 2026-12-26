//go:build !windows && !js

package platform

// revealWindows is only reached on Windows; it is here so that Reveal's
// switch builds everywhere.
func revealWindows(string) error { panic("unreachable") }
