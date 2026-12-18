//go:build windows

package win32

import (
	"context"
	"errors"
	"fmt"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Common COM / WinRT HRESULTs and apartment constants.
const (
	SOK                = 0x00000000
	SFalse             = 0x00000001
	EAbort             = 0x80004004
	ENoInterface       = 0x80004002
	RPC_E_CHANGED_MODE = 0x80010106

	CoInitApartmentThreaded = 0x2
	CoInitMultiThreaded     = 0x0
	RoInitMultiThreaded     = 0x1
)

// WinRT AsyncStatus values.
const (
	AsyncStatusStarted   uint32 = 0
	AsyncStatusCompleted uint32 = 1
	AsyncStatusCanceled  uint32 = 2
	AsyncStatusError     uint32 = 3
)

var (
	Combase                    = windows.NewLazySystemDLL("combase.dll")
	ProcOleInitialize          = Ole32.NewProc("OleInitialize")
	ProcOleUninitialize        = Ole32.NewProc("OleUninitialize")
	ProcCoInitializeEx         = Ole32.NewProc("CoInitializeEx")
	ProcCoUninitialize         = Ole32.NewProc("CoUninitialize")
	ProcCoCreateInstance       = Ole32.NewProc("CoCreateInstance")
	ProcRoInitialize           = Combase.NewProc("RoInitialize")
	ProcRoUninitialize         = Combase.NewProc("RoUninitialize")
	ProcRoGetActivationFactory = Combase.NewProc("RoGetActivationFactory")
	ProcWindowsCreateString    = Combase.NewProc("WindowsCreateString")
	ProcWindowsDeleteString    = Combase.NewProc("WindowsDeleteString")

	IIDUnknown   = MustGUID("{00000000-0000-0000-C000-000000000046}")
	IIDAsyncInfo = MustGUID("{00000036-0000-0000-C000-000000000046}")
)

// MustGUID parses s into a windows.GUID or panics.
func MustGUID(s string) windows.GUID {
	g, err := windows.GUIDFromString(s)
	if err != nil {
		panic(err)
	}
	return g
}

// HResultFailed reports whether hr represents a COM failure (signed < 0).
func HResultFailed(hr uintptr) bool {
	return int32(hr) < 0
}

// ComMethod returns the function pointer at vtable slot index on obj.
func ComMethod(obj uintptr, index int) uintptr {
	vtbl := *Deref[uintptr](obj)
	return *(*uintptr)(Ptr(vtbl + uintptr(index)*unsafe.Sizeof(uintptr(0))))
}

// ComCall invokes vtable slot index on COM object obj with args.
//
//go:uintptrescapes
func ComCall(obj uintptr, index int, args ...uintptr) uintptr {
	fn := ComMethod(obj, index)
	var stack [16]uintptr
	if len(args)+1 <= len(stack) {
		stack[0] = obj
		copy(stack[1:], args)
		r, _, _ := syscall.SyscallN(fn, stack[:len(args)+1]...)
		return r
	}
	all := make([]uintptr, len(args)+1)
	all[0] = obj
	copy(all[1:], args)
	r, _, _ := syscall.SyscallN(fn, all...)
	return r
}

// StdCall invokes a stdcall/Windows-ABI function pointer fn with args while
// keeping Go pointer operands converted to uintptr alive across the call.
//
//go:uintptrescapes
func StdCall(fn uintptr, args ...uintptr) uintptr {
	r, _, _ := syscall.SyscallN(fn, args...)
	return r
}

// ComRelease calls IUnknown::Release (vtable index 2) if obj != 0.
func ComRelease(obj uintptr) {
	if obj != 0 {
		ComCall(obj, 2)
	}
}

// ComQueryInterface calls IUnknown::QueryInterface (vtable index 0).
func ComQueryInterface(obj uintptr, iid *windows.GUID) (uintptr, uintptr) {
	var out uintptr
	hr := ComCall(obj, 0, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&out)))
	return out, hr
}

// NewHString creates a WinRT HSTRING from s; free with DeleteHString.
func NewHString(s string) (uintptr, error) {
	u16, err := windows.UTF16FromString(s)
	if err != nil {
		return 0, err
	}
	var hs uintptr
	// Length excludes trailing NUL.
	hr, _, _ := ProcWindowsCreateString.Call(
		uintptr(unsafe.Pointer(&u16[0])),
		uintptr(len(u16)-1),
		uintptr(unsafe.Pointer(&hs)),
	)
	if HResultFailed(hr) {
		return 0, fmt.Errorf("win32: WindowsCreateString failed: 0x%08x", uint32(hr))
	}
	return hs, nil
}

// DeleteHString frees an HSTRING created by NewHString.
func DeleteHString(hs uintptr) {
	if hs != 0 {
		ProcWindowsDeleteString.Call(hs)
	}
}

// RoGetActivationFactory loads a WinRT activation factory for className and iid.
func RoGetActivationFactory(className string, iid *windows.GUID) (uintptr, error) {
	if err := ProcRoGetActivationFactory.Find(); err != nil {
		return 0, err
	}
	hs, err := NewHString(className)
	if err != nil {
		return 0, err
	}
	defer DeleteHString(hs)
	var factory uintptr
	hr, _, _ := ProcRoGetActivationFactory.Call(
		hs,
		uintptr(unsafe.Pointer(iid)),
		uintptr(unsafe.Pointer(&factory)),
	)
	if HResultFailed(hr) {
		return 0, fmt.Errorf("win32: RoGetActivationFactory(%s) failed: 0x%08x", className, uint32(hr))
	}
	return factory, nil
}

// AwaitAsyncOperation polls IAsyncInfo::get_Status (vtable index 7) on op
// until it completes, fails, or ctx is canceled (invoking IAsyncInfo::Cancel,
// vtable index 9). Call from a worker goroutine (never the UI thread).
//
// IAsyncInfo vtable:
//
//	0..2 IUnknown, 3..5 IInspectable,
//	6 get_Id, 7 get_Status, 8 get_ErrorCode, 9 Cancel, 10 Close.
func AwaitAsyncOperation(ctx context.Context, op uintptr) (uint32, uintptr, error) {
	info, hr := ComQueryInterface(op, &IIDAsyncInfo)
	if HResultFailed(hr) || info == 0 {
		return AsyncStatusError, hr, fmt.Errorf("win32: QI(IAsyncInfo) failed: 0x%08x", uint32(hr))
	}
	defer ComRelease(info)

	ticker := time.NewTicker(15 * time.Millisecond)
	defer ticker.Stop()
	for {
		var status uint32
		hr := ComCall(info, 7, uintptr(unsafe.Pointer(&status)))
		if HResultFailed(hr) {
			return AsyncStatusError, hr, fmt.Errorf("win32: IAsyncInfo.get_Status failed: 0x%08x", uint32(hr))
		}
		if status != AsyncStatusStarted {
			var errCode uintptr
			if status == AsyncStatusError {
				var ec int32
				_ = ComCall(info, 8, uintptr(unsafe.Pointer(&ec)))
				errCode = uintptr(uint32(ec))
			}
			return status, errCode, nil
		}
		select {
		case <-ctx.Done():
			_ = ComCall(info, 9) // Cancel
			return AsyncStatusCanceled, 0, ctx.Err()
		case <-ticker.C:
		}
	}
}

// ErrChangedMode is returned when CoInitializeEx/RoInitialize detects an
// incompatible COM apartment on the calling thread.
var ErrChangedMode = errors.New("win32: incompatible COM apartment mode")
