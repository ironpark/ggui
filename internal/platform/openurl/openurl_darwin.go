//go:build darwin && !ios

package openurl

import (
	"sync"
	"unsafe"

	"github.com/ebitengine/purego/objc"
	"github.com/ironpark/ggui/internal/platform/cocoa"
	"github.com/ironpark/ggwd"
)

const willFinishLaunchingNotification = "NSApplicationWillFinishLaunchingNotification"

var (
	selSharedAppleEventManager   = objc.RegisterName("sharedAppleEventManager")
	selSetEventHandler           = objc.RegisterName("setEventHandler:andSelector:forEventClass:andEventID:")
	selRemoveEventHandler        = objc.RegisterName("removeEventHandlerForEventClass:andEventID:")
	selParamDescriptorForKeyword = objc.RegisterName("paramDescriptorForKeyword:")
	selStringValue               = objc.RegisterName("stringValue")
	selNumberOfItems             = objc.RegisterName("numberOfItems")
	selDescriptorAtIndex         = objc.RegisterName("descriptorAtIndex:")
	selCoerceToDescriptorType    = objc.RegisterName("coerceToDescriptorType:")
	selFileURLValue              = objc.RegisterName("fileURLValue")
	selRespondsToSelector        = objc.RegisterName("respondsToSelector:")
	selData                      = objc.RegisterName("data")
	selBytes                     = objc.RegisterName("bytes")
	selLength                    = objc.RegisterName("length")
	selURLWithString             = objc.RegisterName("URLWithString:")
	selIsFileURL                 = objc.RegisterName("isFileURL")
	selPath                      = objc.RegisterName("path")
	selCurrentApplication        = objc.RegisterName("currentApplication")
	selIsFinishedLaunching       = objc.RegisterName("isFinishedLaunching")

	selHandleGetURL   = objc.RegisterName("gguiHandleGetURLEvent:withReplyEvent:")
	selHandleOpenDocs = objc.RegisterName("gguiHandleOpenDocsEvent:withReplyEvent:")

	aeClassOnce sync.Once
	aeClass     objc.Class

	aeMu       sync.Mutex
	aeHandlers = map[objc.ID]*appleEventRegistration{}
)

type appleEventRegistration struct {
	mu        sync.Mutex
	closed    bool
	installed bool
	target    objc.ID
	cancelObs func()
	onURL     func(string)
	onFiles   func([]string)
}

func initAppleEventClass() {
	aeClassOnce.Do(func() {
		cls, err := objc.RegisterClass(
			"GguiAppleEventHandler",
			objc.GetClass("NSObject"),
			nil,
			nil,
			[]objc.MethodDef{
				{
					Cmd: selHandleGetURL,
					Fn: func(self objc.ID, _ objc.SEL, event objc.ID, _ objc.ID) {
						handleGetURLEvent(self, event)
					},
				},
				{
					Cmd: selHandleOpenDocs,
					Fn: func(self objc.ID, _ objc.SEL, event objc.ID, _ objc.ID) {
						handleOpenDocsEvent(self, event)
					},
				},
			},
		)
		if err != nil {
			panic(err)
		}
		aeClass = cls
	})
}

func lookupRegistration(self objc.ID) *appleEventRegistration {
	aeMu.Lock()
	reg := aeHandlers[self]
	aeMu.Unlock()
	return reg
}

func handleGetURLEvent(self, event objc.ID) {
	if event == 0 {
		return
	}
	reg := lookupRegistration(self)
	if reg == nil || reg.onURL == nil {
		return
	}
	rawURL := extractURLFromEvent(event)
	if rawURL != "" {
		reg.onURL(rawURL)
	}
}

func handleOpenDocsEvent(self, event objc.ID) {
	if event == 0 {
		return
	}
	reg := lookupRegistration(self)
	if reg == nil || reg.onFiles == nil {
		return
	}
	paths := extractFilesFromEvent(event)
	if len(paths) > 0 {
		reg.onFiles(paths)
	}
}

func extractURLFromEvent(event objc.ID) string {
	param := event.Send(selParamDescriptorForKeyword, KeyDirectObject)
	if param == 0 {
		return ""
	}
	return cocoa.GoString(param.Send(selStringValue))
}

func extractFilesFromEvent(event objc.ID) []string {
	listDesc := event.Send(selParamDescriptorForKeyword, KeyDirectObject)
	if listDesc == 0 {
		return nil
	}
	n := objc.Send[int](listDesc, selNumberOfItems)
	if n <= 0 {
		// Some Apple Events deliver a single file descriptor rather than an AEDescList.
		if p := extractFilePathFromDescriptor(listDesc); p != "" {
			return []string{p}
		}
		return nil
	}
	paths := make([]string, 0, n)
	for i := 1; i <= n; i++ {
		item := listDesc.Send(selDescriptorAtIndex, i)
		if item == 0 {
			continue
		}
		if p := extractFilePathFromDescriptor(item); p != "" {
			paths = append(paths, p)
		}
	}
	return paths
}

func extractFilePathFromDescriptor(desc objc.ID) string {
	if desc == 0 {
		return ""
	}
	coerced := desc.Send(selCoerceToDescriptorType, TypeFileURL)
	if coerced == 0 {
		coerced = desc
	}
	// Prefer -[NSAppleEventDescriptor fileURLValue] (macOS 10.11+), which
	// directly returns an NSURL preserving spaces and Unicode in -[NSURL path].
	if objc.Send[bool](coerced, selRespondsToSelector, selFileURLValue) {
		if nsURL := coerced.Send(selFileURLValue); nsURL != 0 && objc.Send[bool](nsURL, selIsFileURL) {
			if p := cocoa.GoString(nsURL.Send(selPath)); p != "" {
				return p
			}
		}
	}
	// Fallback: read raw UTF-8 'furl' bytes and decode via NSURL / parseFileURI.
	data := coerced.Send(selData)
	if data == 0 {
		return ""
	}
	length := objc.Send[uint](data, selLength)
	bytesPtr := objc.Send[unsafe.Pointer](data, selBytes)
	if length == 0 || bytesPtr == nil {
		return ""
	}
	raw := string(unsafe.Slice((*byte)(bytesPtr), length))
	if clsNSURL := objc.ID(objc.GetClass("NSURL")); clsNSURL != 0 {
		if nsURL := clsNSURL.Send(selURLWithString, cocoa.String(raw)); nsURL != 0 && objc.Send[bool](nsURL, selIsFileURL) {
			if p := cocoa.GoString(nsURL.Send(selPath)); p != "" {
				return p
			}
		}
	}
	if p, local, _ := parseFileURI(raw); local {
		return p
	}
	return ""
}

func sharedAppleEventManager() objc.ID {
	cls := objc.ID(objc.GetClass("NSAppleEventManager"))
	if cls == 0 {
		return 0
	}
	return cls.Send(selSharedAppleEventManager)
}

func isFinishedLaunching() bool {
	var finished bool
	cocoa.WithAutoreleasePool(func() {
		cls := objc.ID(objc.GetClass("NSRunningApplication"))
		if cls == 0 {
			return
		}
		cur := cls.Send(selCurrentApplication)
		if cur == 0 {
			return
		}
		finished = objc.Send[bool](cur, selIsFinishedLaunching)
	})
	return finished
}

func runOnMainThread(fn func()) {
	ran := false
	ggwd.RunOnMainThread(func() {
		ran = true
		fn()
	})
	if !ran {
		fn()
	}
}

func (r *appleEventRegistration) installHandlers() {
	r.mu.Lock()
	if r.closed || r.installed || r.target == 0 {
		r.mu.Unlock()
		return
	}
	target := r.target
	r.installed = true
	r.mu.Unlock()

	cocoa.WithAutoreleasePool(func() {
		mgr := sharedAppleEventManager()
		if mgr == 0 {
			return
		}
		mgr.Send(selSetEventHandler, target, selHandleGetURL, KInternetEventClass, KAEGetURL)
		mgr.Send(selSetEventHandler, target, selHandleOpenDocs, KCoreEventClass, KAEOpenDocuments)
	})
}

// Install registers an NSApplicationWillFinishLaunchingNotification observer
// that installs NSAppleEventManager handlers for GURL/GURL (open URL) and
// aevt/odoc (open documents) after AppKit installs its default core-suite
// handlers and before ggwd emits StartEvent.
//
// The returned cleanup function is idempotent and removes both Apple Event
// handlers, cancels the notification observer, and releases the retained ObjC
// handler target.
func Install(onURL func(string), onFiles func([]string)) func() {
	initAppleEventClass()
	var target objc.ID
	cocoa.WithAutoreleasePool(func() {
		// alloc/init returns a +1 retained object. NSAppleEventManager does NOT
		// retain its handler, so we hold this reference until cleanup runs.
		target = objc.ID(aeClass).Send(cocoa.SelAlloc).Send(cocoa.SelInit)
	})
	if target == 0 {
		return func() {}
	}

	reg := &appleEventRegistration{
		target:  target,
		onURL:   onURL,
		onFiles: onFiles,
	}

	aeMu.Lock()
	aeHandlers[target] = reg
	aeMu.Unlock()

	cancelObs := cocoa.ObserveNotification(
		cocoa.CenterDefault,
		willFinishLaunchingNotification,
		0,
		func(objc.ID) { reg.installHandlers() },
	)

	reg.mu.Lock()
	reg.cancelObs = cancelObs
	reg.mu.Unlock()

	if isFinishedLaunching() {
		runOnMainThread(reg.installHandlers)
	}

	var once sync.Once
	return func() {
		once.Do(func() {
			reg.mu.Lock()
			reg.closed = true
			cancel := reg.cancelObs
			reg.cancelObs = nil
			t := reg.target
			reg.target = 0
			reg.mu.Unlock()

			if cancel != nil {
				cancel()
			}

			// Run Apple Event handler removal and target release on the macOS
			// main thread so cleanup never races with AppKit's main-thread
			// Apple Event dispatch. Falls back directly if ggwd.Run is not
			// running.
			runOnMainThread(func() {
				reg.mu.Lock()
				wasInstalled := reg.installed
				reg.installed = false
				reg.mu.Unlock()

				if t != 0 {
					aeMu.Lock()
					delete(aeHandlers, t)
					aeMu.Unlock()
				}
				cocoa.WithAutoreleasePool(func() {
					if wasInstalled {
						if mgr := sharedAppleEventManager(); mgr != 0 {
							mgr.Send(selRemoveEventHandler, KInternetEventClass, KAEGetURL)
							mgr.Send(selRemoveEventHandler, KCoreEventClass, KAEOpenDocuments)
						}
					}
					if t != 0 {
						t.Send(cocoa.SelRelease)
					}
				})
			})
		})
	}
}
