//go:build windows

package power

import (
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/ironpark/ggui/internal/platform/win32"
	"golang.org/x/sys/windows"
)

const (
	wmPowerBroadcast   uint32 = 0x0218
	wmWTSSessionChange uint32 = 0x02B1

	notifyForThisSession uintptr = 0

	wtsSessionLock   uintptr = 7
	wtsSessionUnlock uintptr = 8
)

var (
	procGetSystemPowerStatus = win32.Kernel32.NewProc("GetSystemPowerStatus")

	wtsapi32                             = windows.NewLazySystemDLL("wtsapi32.dll")
	procWTSRegisterSessionNotification   = wtsapi32.NewProc("WTSRegisterSessionNotification")
	procWTSUnRegisterSessionNotification = wtsapi32.NewProc("WTSUnRegisterSessionNotification")

	wtsRegMu    sync.Mutex
	wtsRegCount int
	wtsRegOK    bool
)

// systemPowerStatus matches the Win32 SYSTEM_POWER_STATUS structure.
type systemPowerStatus struct {
	acLineStatus        byte
	batteryFlag         byte
	batteryLifePercent  byte
	systemStatusFlag    byte
	batteryLifeTime     uint32
	batteryFullLifeTime uint32
}

func hasSyncRead() bool { return true }

func readSource() Source {
	var sps systemPowerStatus
	r, _, _ := procGetSystemPowerStatus.Call(uintptr(unsafe.Pointer(&sps)))
	if r == 0 {
		return Unknown
	}
	return sourceFromACLineStatus(sps.acLineStatus)
}

func watchSource(onSource func(Source)) func() {
	var (
		mu      sync.Mutex
		last    = readSource()
		stopped atomic.Bool
	)
	unsub := win32.SubscribeMessage(wmPowerBroadcast, func(_ uintptr, _ uint32, wparam, _ uintptr) (uintptr, bool) {
		if stopped.Load() || wparam != pbtAPMPowerStatusChange {
			return 0, false
		}
		cur := readSource()
		mu.Lock()
		changed := cur != last
		if changed {
			last = cur
		}
		mu.Unlock()
		if changed && !stopped.Load() {
			onSource(cur)
		}
		return 0, false
	})
	var once sync.Once
	return func() {
		once.Do(func() {
			stopped.Store(true)
			unsub()
		})
	}
}

func acquireWTSSessionNotification() {
	wtsRegMu.Lock()
	defer wtsRegMu.Unlock()
	wtsRegCount++
	if wtsRegCount != 1 {
		return
	}
	if err := procWTSRegisterSessionNotification.Find(); err != nil {
		return
	}
	win32.RunOnServicePump(func(hwnd uintptr) {
		r, _, _ := procWTSRegisterSessionNotification.Call(hwnd, notifyForThisSession)
		wtsRegOK = r != 0
	})
}

func releaseWTSSessionNotification() {
	wtsRegMu.Lock()
	defer wtsRegMu.Unlock()
	if wtsRegCount == 0 {
		return
	}
	wtsRegCount--
	if wtsRegCount != 0 {
		return
	}
	if !wtsRegOK {
		return
	}
	wtsRegOK = false
	if err := procWTSUnRegisterSessionNotification.Find(); err != nil {
		return
	}
	win32.RunOnServicePump(func(hwnd uintptr) {
		procWTSUnRegisterSessionNotification.Call(hwnd)
	})
}

func watchEvents(onEvent func(Event)) func() {
	var (
		stopped atomic.Bool
		deduper winResumeDeduper
	)

	unsubPower := win32.SubscribeMessage(wmPowerBroadcast, func(_ uintptr, _ uint32, wparam, _ uintptr) (uintptr, bool) {
		if stopped.Load() {
			return 0, false
		}
		if ev, ok := deduper.handlePowerBroadcast(wparam); ok {
			onEvent(ev)
		}
		return 0, false
	})

	unsubWTS := win32.SubscribeMessage(wmWTSSessionChange, func(_ uintptr, _ uint32, wparam, _ uintptr) (uintptr, bool) {
		if stopped.Load() {
			return 0, false
		}
		switch wparam {
		case wtsSessionLock:
			onEvent(Event{Kind: LockScreen})
		case wtsSessionUnlock:
			onEvent(Event{Kind: UnlockScreen})
		}
		return 0, false
	})

	acquireWTSSessionNotification()

	var once sync.Once
	return func() {
		once.Do(func() {
			stopped.Store(true)
			unsubPower()
			unsubWTS()
			releaseWTSSessionNotification()
		})
	}
}
