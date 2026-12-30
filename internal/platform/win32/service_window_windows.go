//go:build windows

package win32

import (
	"runtime"
	"sync"
	"sync/atomic"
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

type serviceTask struct {
	fn   func(uintptr)
	done chan struct{}
	ok   bool
}

type serviceWindowState struct {
	mu       sync.Mutex
	started  bool
	hwnd     uintptr
	threadID atomic.Uint32
	nextID   uint64
	subs     []serviceSub
	queue    []*serviceTask
	ready    chan struct{}
	done     chan struct{}
}

var (
	svc               serviceWindowState
	serviceWndProcCB  uintptr
	serviceWndProcOne sync.Once

	// Test hooks for deterministic unit tests on Windows without real HWNDs.
	serviceCreateWindowFn = createServiceWindow
	serviceRunLoopFn      = runServiceMessageLoop
	servicePostMessageFn  = postServiceMessage
)

func postServiceMessage(hwnd uintptr, msg uint32, wparam, lparam uintptr) bool {
	r, _, _ := procPostMessageW.Call(hwnd, uintptr(msg), wparam, lparam)
	return r != 0
}

func createServiceWindow() uintptr {
	serviceWndProcOne.Do(func() {
		serviceWndProcCB = windows.NewCallback(serviceWndProc)
	})
	inst, _, _ := procGetModuleHandleW.Call(0)
	clsName, _ := windows.UTF16PtrFromString("GguiServiceWindow")
	wc := serviceWndClassEx{
		wndProc:   serviceWndProcCB,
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
	runtime.KeepAlive(clsName)
	return h
}

func runServiceMessageLoop() {
	var m serviceMsg
	for {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}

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
			<-ready
			svc.mu.Lock()
			if svc.ready == ready {
				h = svc.hwnd
			}
			svc.mu.Unlock()
			return h
		}
		return 0
	}
	svc.started = true
	ready := make(chan struct{})
	done := make(chan struct{})
	svc.ready = ready
	svc.done = done
	svc.mu.Unlock()

	go runServicePump(ready, done)
	<-ready
	svc.mu.Lock()
	var h uintptr
	if svc.ready == ready {
		h = svc.hwnd
	}
	svc.mu.Unlock()
	return h
}

func runServicePump(ready, done chan struct{}) {
	defer close(done)
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	tid := windows.GetCurrentThreadId()
	h := serviceCreateWindowFn()

	svc.mu.Lock()
	owned := svc.ready == ready
	if owned {
		svc.hwnd = h
		if h == 0 {
			svc.started = false
			svc.ready = nil
		} else {
			svc.threadID.Store(tid)
		}
	}
	close(ready)
	svc.mu.Unlock()
	if h == 0 || !owned {
		return
	}

	serviceRunLoopFn()

	svc.mu.Lock()
	var pending []*serviceTask
	if svc.ready == ready {
		svc.threadID.Store(0)
		svc.hwnd = 0
		svc.started = false
		svc.ready = nil
		pending = svc.queue
		svc.queue = nil
	}
	svc.mu.Unlock()
	for _, t := range pending {
		close(t.done)
	}
}

func serviceWndProc(hwnd uintptr, msg uint32, wparam, lparam uintptr) (ret uintptr) {
	defer func() {
		if recover() != nil {
			ret = 0
		}
	}()
	switch msg {
	case wmRunOnPump:
		svc.mu.Lock()
		tasks := svc.queue
		svc.queue = nil
		svc.mu.Unlock()
		for _, t := range tasks {
			func() {
				defer close(t.done)
				defer func() { _ = recover() }()
				t.fn(hwnd)
				t.ok = true
			}()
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
// passing its HWND. Returns false if the service window could not be created
// or if posting the work message to the service window failed. Re-entrant calls
// from the service pump thread itself execute fn inline to avoid deadlocking.
func RunOnServicePump(fn func(hwnd uintptr)) bool {
	if fn == nil {
		return false
	}
	if tid := svc.threadID.Load(); tid != 0 && tid == windows.GetCurrentThreadId() {
		svc.mu.Lock()
		h := svc.hwnd
		svc.mu.Unlock()
		if h == 0 {
			return false
		}
		fn(h)
		return true
	}
	h := EnsureServiceWindow()
	if h == 0 {
		return false
	}
	task := &serviceTask{
		fn:   fn,
		done: make(chan struct{}),
	}
	svc.mu.Lock()
	if svc.hwnd != h {
		svc.mu.Unlock()
		return false
	}
	svc.queue = append(svc.queue, task)
	svc.mu.Unlock()

	if !servicePostMessageFn(h, wmRunOnPump, 0, 0) {
		svc.mu.Lock()
		removed := false
		for i, q := range svc.queue {
			if q == task {
				svc.queue = append(svc.queue[:i], svc.queue[i+1:]...)
				removed = true
				break
			}
		}
		svc.mu.Unlock()
		if removed {
			return false
		}
		// Another message already dequeued task (or the pump exited); wait for it.
		<-task.done
		return task.ok
	}
	<-task.done
	return task.ok
}
