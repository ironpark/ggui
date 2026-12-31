// Package bridge is where the root package leaves what package widget needs
// of it and nothing outside ggui may call: functions whose types name an
// internal package, which the root package cannot export without making a
// public API no other module can use.
//
// The root package fills each variable as it initializes, which is before
// any package importing it does. A variable holds a func typed in terms of
// the root package's own types, which this package cannot name; the reader
// asserts it to that type once, in a package variable of its own.
//
// Record goes the other way: package record, which imports the root
// package, fills it, and the root package calls it when it is set.
//
// A11yDetailClaimed and its Acquire/Release pair carry the process-wide text
// layout detail claim count between internal/platform/a11ybridge and package
// a11y so bridge refcounting stays internal.
package bridge

import "sync/atomic"

// TextEngineStyle is a func(ggui.TextStyle) (paragraph.Style, uint64): st as
// the text engine sets text in it, with what st leaves unset filled in as
// with no Env (Env.ResolveText's result is returned as it is), and the
// generation of the active world's fonts, which changes whenever a
// measurement made in them may no longer hold.
var TextEngineStyle any

// CanvasSpace is a func(*ggui.Canvas) any: the coordinate space the canvas
// paints in, nil for the window's and one value for each Transform or
// shape clip painting into it, so that two widgets can tell whether the
// Rects they were painted in can be compared. Package ggui sets it; its
// type names a root type, so it is typed by its user, package widget.
var CanvasSpace any

// PaintTextEffects composites glyph-level gradient fill, outline, and
// shadow/glow effects onto a *ggui.Canvas using its pooled layer textures
// and partial-paint damage tracking. Package ggui sets it at init; package
// widget asserts its exact signature.
var PaintTextEffects any

// RecordEnv is the environment variable ggui record starts an app with, to
// have it draw a tour registered with package record rather than open its
// windows. Its value is a request that package record reads.
const RecordEnv = "GGUI_RECORD"

// Record runs what the RecordEnv environment variable asks for, request
// being its value, and returns the status the process exits with. Package
// record sets it as it initializes; App.Run calls it in place of opening
// the app when the variable is set, which is how ggui record runs a tour
// the app registered. Its type names no root type, so it is typed here.
var Record func(request string) (exitCode int)

var a11yDetailRefs atomic.Int32

// AcquireA11yDetail records that a platform accessibility bridge wants
// detailed text layout. Pair each call with ReleaseA11yDetail when the bridge
// detaches or closes.
func AcquireA11yDetail() { a11yDetailRefs.Add(1) }

// ReleaseA11yDetail releases one detail claim previously taken with
// AcquireA11yDetail. Extra releases clamp at zero and never underflow.
func ReleaseA11yDetail() {
	for {
		n := a11yDetailRefs.Load()
		if n <= 0 {
			return
		}
		if a11yDetailRefs.CompareAndSwap(n, n-1) {
			return
		}
	}
}

// A11yDetailClaimed reports whether at least one platform accessibility bridge
// currently holds a detail claim.
func A11yDetailClaimed() bool { return a11yDetailRefs.Load() > 0 }
