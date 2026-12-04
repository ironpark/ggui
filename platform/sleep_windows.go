//go:build windows

package platform

import (
	"fmt"
	"runtime"
	"unsafe"

	"github.com/ironpark/ggui/internal/platform/win32"
	"golang.org/x/sys/windows"
)

const (
	powerRequestContextVersion      uint32 = 0
	powerRequestContextSimpleString uint32 = 1

	powerRequestDisplayRequired uintptr = 0
	powerRequestSystemRequired  uintptr = 1
)

var (
	procPowerCreateRequest = win32.Kernel32.NewProc("PowerCreateRequest")
	procPowerSetRequest    = win32.Kernel32.NewProc("PowerSetRequest")
	procPowerClearRequest  = win32.Kernel32.NewProc("PowerClearRequest")
)

// powerReasonContext matches Win32 REASON_CONTEXT on both 32-bit and 64-bit
// Windows, preserving the full union size of Reason.Detailed.
type powerReasonContext struct {
	version            uint32
	flags              uint32
	simpleReasonString *uint16
	_                  uint32  // Detailed.LocalizedReasonId
	_                  uint32  // Detailed.ReasonStringCount
	_                  uintptr // Detailed.ReasonStrings
}

func preventSleep(kind SleepKind, reason string) (func(), error) {
	if err := procPowerCreateRequest.Find(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnsupported, err)
	}
	if err := procPowerSetRequest.Find(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnsupported, err)
	}
	if err := procPowerClearRequest.Find(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnsupported, err)
	}

	reasonPtr, err := windows.UTF16PtrFromString(sanitizeSleepReason(reason))
	if err != nil {
		return nil, fmt.Errorf("platform: encode sleep reason: %w", err)
	}
	ctx := powerReasonContext{
		version:            powerRequestContextVersion,
		flags:              powerRequestContextSimpleString,
		simpleReasonString: reasonPtr,
	}
	handle, _, callErr := procPowerCreateRequest.Call(uintptr(unsafe.Pointer(&ctx)))
	runtime.KeepAlive(&ctx)
	runtime.KeepAlive(reasonPtr)
	if handle == 0 || handle == uintptr(windows.InvalidHandle) {
		return nil, fmt.Errorf("platform: PowerCreateRequest: %w", callErr)
	}

	r, _, callErr := procPowerSetRequest.Call(handle, powerRequestSystemRequired)
	if r == 0 {
		_ = windows.CloseHandle(windows.Handle(handle))
		return nil, fmt.Errorf("platform: PowerSetRequest(SystemRequired): %w", callErr)
	}

	if kind == SleepDisplay {
		r, _, callErr = procPowerSetRequest.Call(handle, powerRequestDisplayRequired)
		if r == 0 {
			_, _, _ = procPowerClearRequest.Call(handle, powerRequestSystemRequired)
			_ = windows.CloseHandle(windows.Handle(handle))
			return nil, fmt.Errorf("platform: PowerSetRequest(DisplayRequired): %w", callErr)
		}
	}

	return func() {
		if kind == SleepDisplay {
			_, _, _ = procPowerClearRequest.Call(handle, powerRequestDisplayRequired)
		}
		_, _, _ = procPowerClearRequest.Call(handle, powerRequestSystemRequired)
		_ = windows.CloseHandle(windows.Handle(handle))
	}, nil
}
