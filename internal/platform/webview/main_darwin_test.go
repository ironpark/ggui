//go:build darwin && !ios

package webview

import (
	"runtime"
	"testing"

	"github.com/ebitengine/purego/objc"
	"github.com/ironpark/ggui/internal/platform/cocoa"
)

var (
	selMainRunLoop             = objc.RegisterName("mainRunLoop")
	selRunModeBeforeDate       = objc.RegisterName("runMode:beforeDate:")
	selDateWithTimeIntervalNow = objc.RegisterName("dateWithTimeIntervalSinceNow:")
	selSetActivationPolicy     = objc.RegisterName("setActivationPolicy:")
	classNSRunLoop             = objc.ID(objc.GetClass("NSRunLoop"))
	classNSDate                = objc.ID(objc.GetClass("NSDate"))
)

// runPlatformTests keeps the process's main thread, which AppKit and WebKit
// live on, and pumps NSRunLoop there while the tests run on another
// goroutine, as ggwd.Run would in an application. ggwd does not run in the
// tests, so the backend's main-thread calls reach this loop through a
// dispatch hook that queues them on the main dispatch queue, which the run
// loop serves.
func runPlatformTests(m *testing.M) int {
	runtime.LockOSThread()
	cocoa.WithAutoreleasePool(func() {
		// NSApplicationActivationPolicyProhibited (2): no Dock icon.
		cocoa.App().Send(selSetActivationPolicy, int64(2))
	})
	setMainDispatchHook(dispatchAsyncGCD)
	defer setMainDispatchHook(nil)

	done := make(chan int, 1)
	go func() { done <- m.Run() }()

	var mode objc.ID
	cocoa.WithAutoreleasePool(func() {
		mode = cocoa.String("kCFRunLoopDefaultMode").Send(cocoa.SelRetain)
	})
	for {
		select {
		case code := <-done:
			return code
		default:
			cocoa.WithAutoreleasePool(func() {
				rl := classNSRunLoop.Send(selMainRunLoop)
				until := classNSDate.Send(selDateWithTimeIntervalNow, float64(0.01))
				rl.Send(selRunModeBeforeDate, mode, until)
			})
		}
	}
}
