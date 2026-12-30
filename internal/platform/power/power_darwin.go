//go:build darwin && !ios

package power

import (
	"bytes"
	"runtime"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/ironpark/ggui/internal/platform/cocoa"
)

const kCFStringEncodingUTF8 uint32 = 0x08000100

var (
	iokitInitOnce sync.Once
	iokitReady    bool

	ioPSCopyPowerSourcesInfo            func() uintptr
	ioPSGetProvidingPowerSourceType     func(uintptr) uintptr
	ioPSNotificationCreateRunLoopSource func(uintptr, uintptr) uintptr

	cfRetain              func(uintptr) uintptr
	cfRelease             func(uintptr)
	cfStringGetCString    func(uintptr, *byte, int64, uint32) bool
	cfRunLoopGetCurrent   func() uintptr
	cfRunLoopAddSource    func(uintptr, uintptr, uintptr)
	cfRunLoopRemoveSource func(uintptr, uintptr, uintptr)
	cfRunLoopRunInMode    func(uintptr, float64, bool) int32
	cfRunLoopStop         func(uintptr)
	cfRunLoopWakeUp       func(uintptr)

	kCFRunLoopDefaultMode uintptr
)

func initIOKit() bool {
	iokitInitOnce.Do(func() {
		iokitLib, err := purego.Dlopen("/System/Library/Frameworks/IOKit.framework/IOKit", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		cfLib, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		modeSym, err := purego.Dlsym(cfLib, "kCFRunLoopDefaultMode")
		if err != nil || modeSym == 0 {
			return
		}
		kCFRunLoopDefaultMode = *(*uintptr)(*(*unsafe.Pointer)(unsafe.Pointer(&modeSym)))
		if kCFRunLoopDefaultMode == 0 {
			return
		}

		purego.RegisterLibFunc(&ioPSCopyPowerSourcesInfo, iokitLib, "IOPSCopyPowerSourcesInfo")
		purego.RegisterLibFunc(&ioPSGetProvidingPowerSourceType, iokitLib, "IOPSGetProvidingPowerSourceType")
		purego.RegisterLibFunc(&ioPSNotificationCreateRunLoopSource, iokitLib, "IOPSNotificationCreateRunLoopSource")

		purego.RegisterLibFunc(&cfRetain, cfLib, "CFRetain")
		purego.RegisterLibFunc(&cfRelease, cfLib, "CFRelease")
		purego.RegisterLibFunc(&cfStringGetCString, cfLib, "CFStringGetCString")
		purego.RegisterLibFunc(&cfRunLoopGetCurrent, cfLib, "CFRunLoopGetCurrent")
		purego.RegisterLibFunc(&cfRunLoopAddSource, cfLib, "CFRunLoopAddSource")
		purego.RegisterLibFunc(&cfRunLoopRemoveSource, cfLib, "CFRunLoopRemoveSource")
		purego.RegisterLibFunc(&cfRunLoopRunInMode, cfLib, "CFRunLoopRunInMode")
		purego.RegisterLibFunc(&cfRunLoopStop, cfLib, "CFRunLoopStop")
		purego.RegisterLibFunc(&cfRunLoopWakeUp, cfLib, "CFRunLoopWakeUp")

		iokitReady = true
	})
	return iokitReady
}

func hasSyncRead() bool { return true }

func readSource() Source {
	if !initIOKit() {
		return Unknown
	}
	info := ioPSCopyPowerSourcesInfo()
	if info == 0 {
		return Unknown
	}
	defer cfRelease(info)

	// IOPSGetProvidingPowerSourceType follows the CoreFoundation Get rule:
	// the returned CFStringRef is not owned by the caller.
	cfType := ioPSGetProvidingPowerSourceType(info)
	if cfType == 0 {
		return Unknown
	}
	var buf [128]byte
	if !cfStringGetCString(cfType, &buf[0], int64(len(buf)), kCFStringEncodingUTF8) {
		return Unknown
	}
	n := bytes.IndexByte(buf[:], 0)
	if n < 0 {
		n = len(buf)
	}
	return sourceFromIOKitType(string(buf[:n]))
}

type iopsWatcher struct {
	mu       sync.Mutex
	last     Source
	onSource func(Source)
	stopped  atomic.Bool

	rlMu sync.Mutex
	rl   uintptr
}

var (
	iopsCallbackOnce sync.Once
	iopsCallbackPtr  uintptr
	iopsWatchersMu   sync.Mutex
	iopsWatchers     = map[uintptr]*iopsWatcher{}
	iopsNextID       atomic.Uintptr
)

func initIOPSCallback() {
	iopsCallbackOnce.Do(func() {
		iopsCallbackPtr = purego.NewCallback(func(ctx uintptr) (ret uintptr) {
			defer func() {
				if recover() != nil {
					ret = 0
				}
			}()
			iopsWatchersMu.Lock()
			w := iopsWatchers[ctx]
			iopsWatchersMu.Unlock()
			if w == nil || w.stopped.Load() {
				return 0
			}
			cur := readSource()
			w.mu.Lock()
			changed := cur != w.last
			if changed {
				w.last = cur
			}
			w.mu.Unlock()
			if changed && !w.stopped.Load() {
				w.onSource(cur)
			}
			return 0
		})
	})
}

func watchSource(onSource func(Source)) func() {
	if !initIOKit() {
		return func() {}
	}
	initIOPSCallback()

	id := iopsNextID.Add(1)
	w := &iopsWatcher{
		last:     readSource(),
		onSource: onSource,
	}
	iopsWatchersMu.Lock()
	iopsWatchers[id] = w
	iopsWatchersMu.Unlock()

	ready := make(chan uintptr, 1)
	done := make(chan struct{})

	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer close(done)

		src := ioPSNotificationCreateRunLoopSource(iopsCallbackPtr, id)
		if src == 0 {
			ready <- 0
			return
		}
		rl := cfRunLoopGetCurrent()
		cfRetain(rl)
		w.rlMu.Lock()
		w.rl = rl
		w.rlMu.Unlock()
		cfRunLoopAddSource(rl, src, kCFRunLoopDefaultMode)
		ready <- rl

		for !w.stopped.Load() {
			// Wait indefinitely until an IOPS event fires or stop() calls
			// CFRunLoopStop + CFRunLoopWakeUp, avoiding a 2 Hz idle polling spin.
			cfRunLoopRunInMode(kCFRunLoopDefaultMode, 1e10, false)
		}

		// Clear w.rl under lock before removing the source and exiting the OS
		// thread so stop() can never call CFRunLoopStop/WakeUp on an exited thread.
		w.rlMu.Lock()
		w.rl = 0
		w.rlMu.Unlock()

		cfRunLoopRemoveSource(rl, src, kCFRunLoopDefaultMode)
		cfRelease(src)
	}()

	retainedRL := <-ready

	var once sync.Once
	return func() {
		once.Do(func() {
			w.stopped.Store(true)
			iopsWatchersMu.Lock()
			delete(iopsWatchers, id)
			iopsWatchersMu.Unlock()

			w.rlMu.Lock()
			if w.rl != 0 {
				cfRunLoopStop(w.rl)
				cfRunLoopWakeUp(w.rl)
			}
			w.rlMu.Unlock()

			<-done
			if retainedRL != 0 {
				cfRelease(retainedRL)
			}
		})
	}
}

func watchEvents(onEvent func(Event)) func() {
	var stopped atomic.Bool
	emit := func(kind EventKind) func(objc.ID) {
		return func(objc.ID) {
			if !stopped.Load() {
				onEvent(Event{Kind: kind})
			}
		}
	}

	cancelSleep := cocoa.ObserveNotification(cocoa.CenterWorkspace, "NSWorkspaceWillSleepNotification", 0, emit(Suspend))
	cancelWake := cocoa.ObserveNotification(cocoa.CenterWorkspace, "NSWorkspaceDidWakeNotification", 0, emit(Resume))
	cancelLock := cocoa.ObserveNotification(cocoa.CenterDistributed, "com.apple.screenIsLocked", 0, emit(LockScreen))
	cancelUnlock := cocoa.ObserveNotification(cocoa.CenterDistributed, "com.apple.screenIsUnlocked", 0, emit(UnlockScreen))

	var once sync.Once
	return func() {
		once.Do(func() {
			stopped.Store(true)
			cancelSleep()
			cancelWake()
			cancelLock()
			cancelUnlock()
		})
	}
}
