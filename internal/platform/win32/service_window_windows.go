//go:build windows

package win32

import (
	"runtime"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Shared hidden top-level service window for Windows platform services.
//
// Crucially, this is a WS_POPUP / WS_EX_TOOLWINDOW top-level window (NOT
// HWND_MESSAGE), because Windows does not deliver broadcast messages such as
// WM_POWERBROADCAST, WM_SETTINGCHANGE, WM_DWMCOLORIZATIONCOLORCHANGED, or
// TaskbarCreated to message-only windows.

const (
	wmDestroy     = 0x0002
	wmApp         = 0x8000
	wmRunOnPump   = wmApp + 1
	wmQuitService = wmApp + 2

	wsPopup        = 0x80000000
	wsExToolWindow = 0x00000080
)

var (
	procGetModuleHandleW       = Kernel32.NewProc("GetModuleHandleW")
	procRegisterClassExW       = User32.NewProc("RegisterClassExW")
	procCreateWindowExW        = User32.NewProc("CreateWindowExW")
	procDestroyWindow          = User32.NewProc("DestroyWindow")
	procDefWindowProcW         = User32.NewProc("DefWindowProcW")
	procGetMessageW            = User32.NewProc("GetMessageW")
	procTranslateMessage       = User32.NewProc("TranslateMessage")
	procDispatchMessageW       = User32.NewProc("DispatchMessageW")
	procPostMessageW           = User32.NewProc("PostMessageW")
	procPostQuitMessage        = User32.NewProc("PostQuitMessage")
	procRegisterWindowMessageW = User32.NewProc("RegisterWindowMessageW")
)

type serviceWndClassEx struct {
	size       uint32
	style      uint32
	wndProc    uintptr
	clsExtra   int32
	wndExtra   int32
	instance   windows.Handle
	icon       windows.Handle
	cursor     windows.Handle
	background windows.Handle
	menuName   *uint16
	className  *uint16
	iconSm     windows.Handle
}

type serviceMsg struct {
	hwnd    uintptr
	message uint32
	wparam  uintptr
	lparam  uintptr
	time    uint32
	pt      struct{ x, y int32 }
}

// MessageHandler handles one window message on the service window's pump thread.
// Returning handled=true stops further dispatch and returns result from WndProc.
type MessageHandler func(hwnd uintptr, msg uint32, wparam, lparam uintptr) (result uintptr, handled bool)

type serviceSub struct {
	id  uint64
	msg uint32
	fn  MessageHandler
}

type serviceWindowState struct {
	mu      sync.Mutex
	started bool
	hwnd    uintptr
	nextID  uint64
	subs    []serviceSub
	queue   []func(uintptr)
	ready   chan uintptr
}

var svc serviceWindowState

// EnsureServiceWindow starts the shared hidden top-level service window pump
// thread if not already running, and returns its HWND (or 0 on failure).
func EnsureServiceWindow() uintptr {
	svc.mu.Lock()
	if svc.started {
		h := svc.hwnd
		ready := svc.ready
		svc.mu.Unlock()
		if h != 0 {
			return h
		}
		if ready != nil {
			return <-ready
		}
		return 0
	}
	svc.started = true
	svc.ready = make(chan uintptr, 1)
	ready := svc.ready
	svc.mu.Unlock()

	go runServicePump(ready)
	h := <-ready
	return h
}

func runServicePump(ready chan uintptr) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	inst, _, _ := procGetModuleHandleW.Call(0)
	clsName, _ := windows.UTF16PtrFromString("GguiServiceWindow")
	wc := serviceWndClassEx{
		wndProc:   windows.NewCallback(serviceWndProc),
		instance:  windows.Handle(inst),
		className: clsName,
	}
	wc.size = uint32(unsafe.Sizeof(wc))
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	h, _, _ := procCreateWindowExW.Call(
		wsExToolWindow,
		uintptr(unsafe.Pointer(clsName)),
		uintptr(unsafe.Pointer(clsName)),
		wsPopup,
		0, 0, 0, 0, 0, 0, inst, 0,
	)

	svc.mu.Lock()
	svc.hwnd = h
	svc.mu.Unlock()
	ready <- h
	if h == 0 {
		return
	}

	var m serviceMsg
	for {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}

	svc.mu.Lock()
	svc.hwnd = 0
	svc.started = false
	svc.mu.Unlock()
}

func serviceWndProc(hwnd uintptr, msg uint32, wparam, lparam uintptr) uintptr {
	switch msg {
	case wmRunOnPump:
		svc.mu.Lock()
		fns := svc.queue
		svc.queue = nil
		svc.mu.Unlock()
		for _, fn := range fns {
			fn(hwnd)
		}
		return 0
	case wmQuitService:
		procDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}

	svc.mu.Lock()
	var matched []MessageHandler
	for _, s := range svc.subs {
		if s.msg == msg || s.msg == 0 {
			matched = append(matched, s.fn)
		}
	}
	svc.mu.Unlock()

	for _, fn := range matched {
		if res, ok := fn(hwnd, msg, wparam, lparam); ok {
			return res
		}
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wparam, lparam)
	return r
}

// SubscribeMessage registers fn to receive msg on the shared top-level service
// window (msg == 0 matches all messages). Returns an idempotent unsubscribe func.
func SubscribeMessage(msg uint32, fn MessageHandler) func() {
	if fn == nil {
		return func() {}
	}
	EnsureServiceWindow()
	svc.mu.Lock()
	svc.nextID++
	id := svc.nextID
	svc.subs = append(svc.subs, serviceSub{id: id, msg: msg, fn: fn})
	svc.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			svc.mu.Lock()
			for i, s := range svc.subs {
				if s.id == id {
					svc.subs = append(svc.subs[:i], svc.subs[i+1:]...)
					break
				}
			}
			svc.mu.Unlock()
		})
	}
}

// SubscribeBroadcast registers fn for a named Windows broadcast message such as
// "TaskbarCreated".
func SubscribeBroadcast(name string, fn MessageHandler) func() {
	p, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return func() {}
	}
	m, _, _ := procRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(p)))
	if m == 0 {
		return func() {}
	}
	return SubscribeMessage(uint32(m), fn)
}

// RunOnServicePump runs fn synchronously on the service window's pump thread,
// passing its HWND. Returns false if the service window could not be created.
func RunOnServicePump(fn func(hwnd uintptr)) bool {
	if fn == nil {
		return false
	}
	h := EnsureServiceWindow()
	if h == 0 {
		return false
	}
	done := make(chan struct{})
	svc.mu.Lock()
	svc.queue = append(svc.queue, func(hwnd uintptr) {
		defer close(done)
		fn(hwnd)
	})
	svc.mu.Unlock()
	procPostMessageW.Call(h, wmRunOnPump, 0, 0)
	<-done
	return true
}
