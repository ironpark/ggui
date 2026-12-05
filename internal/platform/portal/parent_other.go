//go:build !((linux && !android) || freebsd || netbsd)

package portal

// ParentWindow returns "" on non-freedesktop platforms.
func ParentWindow(uintptr) string { return "" }
