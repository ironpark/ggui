// Package taskbar implements OS-level dock/taskbar badge labels and progress
// indicators without cgo.
package taskbar

import (
	"math"
	"strconv"
	"strings"
)

// ProgressState mirrors ggui.ProgressState for platform taskbar backends.
type ProgressState uint8

const (
	ProgressNone ProgressState = iota
	ProgressNormal
	ProgressIndeterminate
	ProgressPaused
	ProgressError
)

// NormalizeProgress normalizes a progress value: NaN maps to 0, and values are
// clamped to [0, 1].
func NormalizeProgress(v float64) float64 {
	if math.IsNaN(v) || v <= 0 {
		return 0
	}
	if math.IsInf(v, 1) || v >= 1 {
		return 1
	}
	return v
}

// ParseBadgeCount extracts a leading non-negative integer from label for
// backends that only display numeric counts (such as Unity LauncherEntry on
// Linux). Examples: "3" -> (3, true), "99+" -> (99, true), "new" -> (0, false),
// "" -> (0, false).
func ParseBadgeCount(label string) (int64, bool) {
	s := strings.TrimSpace(label)
	if s == "" {
		return 0, false
	}
	end := 0
	for end < len(s) && s[end] >= '0' && s[end] <= '9' {
		end++
	}
	if end == 0 {
		return 0, false
	}
	n, err := strconv.ParseInt(s[:end], 10, 64)
	if err != nil {
		if errorsIsRange(err) {
			return math.MaxInt64, true
		}
		return 0, false
	}
	return n, true
}

func errorsIsRange(err error) bool {
	if ne, ok := err.(*strconv.NumError); ok {
		return ne.Err == strconv.ErrRange
	}
	return false
}

// SetAppID configures the desktop application identifier used by backends that
// identify the app via a desktop file (Linux LauncherEntry).
func SetAppID(id string) {
	setAppID(id)
}

// SetBadge sets the app-level dock or taskbar badge label. An empty string
// clears the badge.
func SetBadge(label string) {
	setBadge(label)
}

// SetSharedProgress updates the aggregated app-level progress indicator on
// platforms with a shared app tile (macOS Dock, Linux LauncherEntry).
func SetSharedProgress(state ProgressState, value float64) {
	setSharedProgress(state, NormalizeProgress(value))
}

// SetWindowProgress updates the per-window taskbar progress indicator on
// platforms that support per-window tiles (Windows).
func SetWindowProgress(hwnd uintptr, state ProgressState, value float64) {
	setWindowProgress(hwnd, state, NormalizeProgress(value))
}

// WindowOpened notifies the taskbar backend that a native window handle has
// opened so cached badge and progress state can be applied to it.
func WindowOpened(hwnd uintptr, state ProgressState, value float64) {
	windowOpened(hwnd, state, NormalizeProgress(value))
}

// WindowClosed notifies the taskbar backend that a native window handle is
// closing so it can stop tracking it.
func WindowClosed(hwnd uintptr) {
	windowClosed(hwnd)
}
