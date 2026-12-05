//go:build darwin && !ios

package platform

import (
	"os"
	"sync"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/ironpark/ggui/internal/platform/cocoa"
	"github.com/ironpark/ggui/internal/platform/remotedisplay"
)

// An app ggui dev shows in its viewer has no window of its own and is not
// the active application: the viewer is. Its dialogs are still its own,
// standing alone, since there is no window of the app's to attach them
// to; for one to come to the front and take the keyboard, the process
// turns into an accessory application, which has neither a Dock icon nor
// a menu bar, and activates while the dialog is up. The application that
// was active before, the viewer when the user worked in its window, is
// activated again after.
//
// A dialog that closed is taken off the screen at the end of the animation
// of its leaving, and what ends an animation is the main thread's run loop.
// An app with a window runs it between dialogs; this process waits on a
// channel there, and the dialog would stay where it was: invisible, in
// front of the viewer's window, and taking every click and every turn of
// the wheel meant for what is under it. So the run loop turns here until
// the dialog is gone.

var (
	selSetActivationPolicy       = objc.RegisterName("setActivationPolicy:")
	selActivateIgnoringOtherApps = objc.RegisterName("activateIgnoringOtherApps:")
	selFrontmostApplication      = objc.RegisterName("frontmostApplication")
	selActivateWithOptions       = objc.RegisterName("activateWithOptions:")

	selObjectForKey                 = objc.RegisterName("objectForKey:")
	selIntValue                     = objc.RegisterName("intValue")
	selCurrentRunLoop               = objc.RegisterName("currentRunLoop")
	selRunUntilDate                 = objc.RegisterName("runUntilDate:")
	selDateWithTimeIntervalSinceNow = objc.RegisterName("dateWithTimeIntervalSinceNow:")

	classNSWorkspace = objc.ID(objc.GetClass("NSWorkspace"))
	classNSRunLoop   = objc.ID(objc.GetClass("NSRunLoop"))
	classNSDate      = objc.ID(objc.GetClass("NSDate"))
)

// leaveWithin is how long a closed dialog is given to leave the screen.
// One leaves in a quarter of a second; the limit is for a window server
// that never says it has.
const leaveWithin = 2 * time.Second

// nsApplicationActivationPolicyAccessory is NSApplicationActivationPolicyAccessory.
const nsApplicationActivationPolicyAccessory = 1

// inFront runs fn, which shows a modal dialog, with the app in front when
// a viewer shows its window. It must run on the main thread.
func inFront(fn func()) {
	if !remotedisplay.On() {
		fn()
		return
	}
	app := cocoa.App()
	app.Send(selSetActivationPolicy, nsApplicationActivationPolicyAccessory)
	prev := classNSWorkspace.Send(cocoa.SelSharedWorkspace).Send(selFrontmostApplication)
	if prev != 0 {
		prev.Send(cocoa.SelRetain)
		defer prev.Send(cocoa.SelRelease)
		defer prev.Send(selActivateWithOptions, uint(0))
	}
	app.Send(selActivateIgnoringOtherApps, true)
	fn()
	leaveScreen()
}

// leaveScreen turns the main thread's run loop until the process has no
// window on the screen, which is when the dialog fn showed has left it, or
// until leaveWithin has passed. It must run on the main thread.
func leaveScreen() {
	loop := classNSRunLoop.Send(selCurrentRunLoop)
	for deadline := time.Now().Add(leaveWithin); windowsOnScreen() > 0 && time.Now().Before(deadline); {
		cocoa.WithAutoreleasePool(func() {
			loop.Send(selRunUntilDate, classNSDate.Send(selDateWithTimeIntervalSinceNow, 0.02))
		})
	}
}

// windowsOnScreen counts the windows of the process that the window server
// has on the screen. A dialog AppKit has closed is among them while it
// leaves, which no window of AppKit's says: there it is closed already.
func windowsOnScreen() int {
	copyWindowInfo := windowList()
	if copyWindowInfo == nil {
		return 0
	}
	n := 0
	cocoa.WithAutoreleasePool(func() {
		list := copyWindowInfo(cgWindowListOptionOnScreenOnly, 0)
		if list == 0 {
			return
		}
		defer list.Send(cocoa.SelRelease)
		pid := os.Getpid()
		owner := cocoa.String("kCGWindowOwnerPID")
		for w := range cocoa.Objects(list) {
			if v := w.Send(selObjectForKey, owner); v != 0 && objc.Send[int](v, selIntValue) == pid {
				n++
			}
		}
	})
	return n
}

// cgWindowListOptionOnScreenOnly is kCGWindowListOptionOnScreenOnly.
const cgWindowListOptionOnScreenOnly = 1

// windowList is CGWindowListCopyWindowInfo, which gives an array, the
// caller's to release, of a dictionary for each window; or nil when
// CoreGraphics does not open.
var windowList = sync.OnceValue(func() func(option, relativeTo uint32) objc.ID {
	lib, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
	if err != nil {
		return nil
	}
	var fn func(option, relativeTo uint32) objc.ID
	purego.RegisterLibFunc(&fn, lib, "CGWindowListCopyWindowInfo")
	return fn
})
