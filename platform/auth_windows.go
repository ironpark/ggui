//go:build windows

package platform

import (
	"context"
	"fmt"
	"runtime"
	"time"
	"unsafe"

	"github.com/ironpark/ggui/internal/platform/win32"
)

const (
	userConsentVerifierClass = "Windows.Security.Credentials.UI.UserConsentVerifier"

	// Windows.Security.Credentials.UI.UserConsentVerifierAvailability values.
	userConsentAvailabilityAvailable uint32 = 0

	// Windows.Security.Credentials.UI.UserConsentVerificationResult values.
	userConsentResultVerified             uint32 = 0
	userConsentResultDeviceNotPresent     uint32 = 1
	userConsentResultNotConfiguredForUser uint32 = 2
	userConsentResultDisabledByPolicy     uint32 = 3
	userConsentResultRetriesExhausted     uint32 = 4
	userConsentResultDeviceBusy           uint32 = 5
	userConsentResultCanceled             uint32 = 6
)

var (
	iidUserConsentVerifierStatics = win32.MustGUID("{AF4F3F91-564C-4DDC-B8B5-973447627C65}")
	iidUserConsentVerifierInterop = win32.MustGUID("{39E050C3-4E74-441A-8DC0-B81104DF949C}")
	iidAsyncOpVerificationResult  = win32.MustGUID("{FD596FFD-2318-558F-9DBE-D21DF43764A5}")
)

// runInMTA executes fn on a dedicated OS thread initialized in the WinRT
// multithreaded apartment (RO_INIT_MULTITHREADED).
func runInMTA(fn func()) error {
	var initErr error
	done := make(chan struct{})
	go func() {
		defer close(done)
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		if err := win32.ProcRoInitialize.Find(); err != nil {
			initErr = err
			return
		}
		hr, _, _ := win32.ProcRoInitialize.Call(win32.RoInitMultiThreaded)
		if win32.HResultFailed(hr) {
			if uint32(hr) == win32.RPC_E_CHANGED_MODE {
				initErr = win32.ErrChangedMode
			} else {
				initErr = fmt.Errorf("win32: RoInitialize failed: 0x%08x", uint32(hr))
			}
			return
		}
		defer win32.ProcRoUninitialize.Call()
		fn()
	}()
	<-done
	return initErr
}

func nativeCanAuthenticate(window func() uintptr) bool {
	if window == nil {
		return false
	}
	var available bool
	_ = runInMTA(func() {
		statics, err := win32.RoGetActivationFactory(userConsentVerifierClass, &iidUserConsentVerifierStatics)
		if err != nil || statics == 0 {
			return
		}
		defer win32.ComRelease(statics)

		// Verify IUserConsentVerifierInterop is queryable so Authenticate can
		// bind to a Win32 HWND (available on Windows 10/11 desktop builds).
		interop, hr := win32.ComQueryInterface(statics, &iidUserConsentVerifierInterop)
		if win32.HResultFailed(hr) || interop == 0 {
			return
		}
		win32.ComRelease(interop)

		// IUserConsentVerifierStatics::CheckAvailabilityAsync (vtable index 6).
		var op uintptr
		hr = win32.ComCall(statics, 6, uintptr(unsafe.Pointer(&op)))
		if win32.HResultFailed(hr) || op == 0 {
			return
		}
		defer win32.ComRelease(op)

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		status, _, err := win32.AwaitAsyncOperation(ctx, op)
		if err != nil || status != win32.AsyncStatusCompleted {
			return
		}

		// IAsyncOperation<UserConsentVerifierAvailability>::GetResults (vtable index 8).
		var avail uint32
		hr = win32.ComCall(op, 8, uintptr(unsafe.Pointer(&avail)))
		if win32.HResultFailed(hr) {
			return
		}
		available = avail == userConsentAvailabilityAvailable
	})
	return available
}

func nativeAuthenticate(ctx context.Context, reason string, window func() uintptr) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if window == nil {
		return ErrUnsupported
	}
	hwnd := window()
	if hwnd == 0 {
		return ErrUnsupported
	}

	var authErr error
	if err := runInMTA(func() {
		interop, err := win32.RoGetActivationFactory(userConsentVerifierClass, &iidUserConsentVerifierInterop)
		if err != nil || interop == 0 {
			authErr = ErrUnsupported
			return
		}
		defer win32.ComRelease(interop)

		hs, err := win32.NewHString(reason)
		if err != nil {
			authErr = fmt.Errorf("%w: %v", ErrAuthFailed, err)
			return
		}
		defer win32.DeleteHString(hs)

		// IUserConsentVerifierInterop::RequestVerificationForWindowAsync (vtable index 6).
		var op uintptr
		hr := win32.ComCall(
			interop,
			6,
			hwnd,
			hs,
			uintptr(unsafe.Pointer(&iidAsyncOpVerificationResult)),
			uintptr(unsafe.Pointer(&op)),
		)
		if win32.HResultFailed(hr) || op == 0 {
			if uint32(hr) == win32.ENoInterface {
				authErr = ErrUnsupported
				return
			}
			authErr = fmt.Errorf("%w: RequestVerificationForWindowAsync failed: 0x%08x", ErrAuthUnavailable, uint32(hr))
			return
		}
		defer win32.ComRelease(op)

		status, errCode, err := win32.AwaitAsyncOperation(ctx, op)
		if cerr := ctx.Err(); cerr != nil {
			authErr = cerr
			return
		}
		if err != nil {
			authErr = fmt.Errorf("%w: %v", ErrAuthFailed, err)
			return
		}
		switch status {
		case win32.AsyncStatusCompleted:
			// IAsyncOperation<UserConsentVerificationResult>::GetResults (vtable index 8).
			var result uint32
			hr = win32.ComCall(op, 8, uintptr(unsafe.Pointer(&result)))
			if win32.HResultFailed(hr) {
				authErr = fmt.Errorf("%w: GetResults failed: 0x%08x", ErrAuthFailed, uint32(hr))
				return
			}
			authErr = mapWinUserConsentResult(result)
		case win32.AsyncStatusCanceled:
			authErr = ErrCanceled
		default:
			authErr = fmt.Errorf("%w: winrt async error (status %d, hr 0x%08x)", ErrAuthFailed, status, uint32(errCode))
		}
	}); err != nil {
		return ErrUnsupported
	}
	return authErr
}

func mapWinUserConsentResult(result uint32) error {
	switch result {
	case userConsentResultVerified:
		return nil
	case userConsentResultDeviceNotPresent,
		userConsentResultNotConfiguredForUser,
		userConsentResultDisabledByPolicy:
		return ErrAuthUnavailable
	case userConsentResultRetriesExhausted:
		return ErrAuthFailed
	case userConsentResultDeviceBusy:
		return ErrAuthBusy
	case userConsentResultCanceled:
		return ErrCanceled
	default:
		return fmt.Errorf("%w: unknown verification result %d", ErrAuthFailed, result)
	}
}
