//go:build !(darwin && !ios) && !windows && !((linux && !android) || freebsd || netbsd || openbsd || dragonfly)

package taskbar

func setAppID(string)                                   {}
func setBadge(string)                                   {}
func setSharedProgress(ProgressState, float64)          {}
func setWindowProgress(uintptr, ProgressState, float64) {}
func windowOpened(uintptr, ProgressState, float64)      {}
func windowClosed(uintptr)                              {}
