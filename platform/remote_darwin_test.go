//go:build darwin && !ios

package platform

import (
	"testing"
	"time"
)

// A process that showed no dialog has no window on the screen, and then
// there is nothing for leaveScreen to wait for.
func TestLeaveScreenWaitsForNothingWithoutAWindow(t *testing.T) {
	if n := windowsOnScreen(); n != 0 {
		t.Fatalf("windowsOnScreen() = %d in a process that opened no window", n)
	}
	start := time.Now()
	leaveScreen()
	if took := time.Since(start); took > leaveWithin/2 {
		t.Fatalf("leaveScreen took %v with no window to wait for", took)
	}
}
