//go:build darwin && !ios

package platform

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/ironpark/ggui/internal/platform/cocoa"
)

const (
	// LAErrorDomain from LocalAuthentication/LAError.h.
	laErrorDomain = "com.apple.LocalAuthentication"

	// LAPolicyDeviceOwnerAuthentication: Touch ID / Apple Watch / device passcode fallback.
	laPolicyDeviceOwnerAuthentication int = 2

	// LocalAuthentication LAError codes (LocalAuthentication/LAError.h).
	laErrorAuthenticationFailed int = -1
	laErrorUserCancel           int = -2
	laErrorUserFallback         int = -3
	laErrorSystemCancel         int = -4
	laErrorPasscodeNotSet       int = -5
	laErrorBiometryNotAvailable int = -6
	laErrorBiometryNotEnrolled  int = -7
	laErrorBiometryLockout      int = -8
	laErrorAppCancel            int = -9
	laErrorInvalidContext       int = -10
)

var (
	selCanEvaluatePolicyError = objc.RegisterName("canEvaluatePolicy:error:")
	selEvaluatePolicyReply    = objc.RegisterName("evaluatePolicy:localizedReason:reply:")
	selInvalidate             = objc.RegisterName("invalidate")
	selErrorDomain            = objc.RegisterName("domain")
	selErrorCode              = objc.RegisterName("code")
	selLocalizedDescription   = objc.RegisterName("localizedDescription")

	laOnce  sync.Once
	laClass objc.ID

	laAuthInFlight atomic.Bool
)

func loadLAContextClass() objc.ID {
	laOnce.Do(func() {
		if _, err := purego.Dlopen("/System/Library/Frameworks/LocalAuthentication.framework/LocalAuthentication", purego.RTLD_LAZY|purego.RTLD_GLOBAL); err != nil {
			return
		}
		laClass = objc.ID(objc.GetClass("LAContext"))
	})
	return laClass
}

func nativeCanAuthenticate(_ func() uintptr) bool {
	cls := loadLAContextClass()
	if cls == 0 {
		return false
	}
	var ok bool
	cocoa.WithAutoreleasePool(func() {
		laCtx := cls.Send(cocoa.SelAlloc).Send(cocoa.SelInit)
		if laCtx == 0 {
			return
		}
		defer laCtx.Send(cocoa.SelRelease)
		var nsErr objc.ID
		ok = objc.Send[bool](laCtx, selCanEvaluatePolicyError, laPolicyDeviceOwnerAuthentication, unsafe.Pointer(&nsErr))
	})
	return ok
}

type laAuthResult struct {
	ok     bool
	domain string
	code   int
	desc   string
}

func nativeAuthenticate(ctx context.Context, reason string, _ func() uintptr) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	cls := loadLAContextClass()
	if cls == 0 {
		return ErrAuthUnavailable
	}
	if !laAuthInFlight.CompareAndSwap(false, true) {
		return ErrAuthBusy
	}
	defer laAuthInFlight.Store(false)

	if reason == "" {
		reason = "Authenticate to continue"
	}

	var (
		laCtx   objc.ID
		canEval bool
		preErr  laAuthResult
	)
	cocoa.WithAutoreleasePool(func() {
		laCtx = cls.Send(cocoa.SelAlloc).Send(cocoa.SelInit)
		if laCtx == 0 {
			return
		}
		var nsErr objc.ID
		canEval = objc.Send[bool](laCtx, selCanEvaluatePolicyError, laPolicyDeviceOwnerAuthentication, unsafe.Pointer(&nsErr))
		if !canEval {
			if nsErr != 0 {
				preErr.domain = cocoa.GoString(nsErr.Send(selErrorDomain))
				preErr.code = objc.Send[int](nsErr, selErrorCode)
				preErr.desc = cocoa.GoString(nsErr.Send(selLocalizedDescription))
			}
			laCtx.Send(cocoa.SelRelease)
			laCtx = 0
		}
	})
	if !canEval {
		return mapLACanEvaluateError(preErr)
	}

	// Retain a second reference for the asynchronous reply block so that
	// neither early ctx cancellation (calling invalidate) nor a late reply
	// callback can release laCtx while the other still holds it.
	cocoa.WithAutoreleasePool(func() {
		laCtx.Send(cocoa.SelRetain)
	})
	defer func() {
		cocoa.WithAutoreleasePool(func() {
			laCtx.Send(cocoa.SelRelease)
		})
	}()

	ch := make(chan laAuthResult, 1)
	replyDone := make(chan struct{})
	block := objc.NewBlock(func(_ objc.Block, ok bool, nsErr objc.ID) {
		defer close(replyDone)
		res := laAuthResult{ok: ok}
		if nsErr != 0 {
			res.domain = cocoa.GoString(nsErr.Send(selErrorDomain))
			res.code = objc.Send[int](nsErr, selErrorCode)
			res.desc = cocoa.GoString(nsErr.Send(selLocalizedDescription))
		}
		ch <- res
	})

	// Keep laCtx (second ref) and block alive until after the reply callback
	// has returned, even when ctx is canceled early.
	go func() {
		<-replyDone
		cocoa.WithAutoreleasePool(func() {
			laCtx.Send(cocoa.SelRelease)
		})
		block.Release()
	}()

	cocoa.WithAutoreleasePool(func() {
		laCtx.Send(selEvaluatePolicyReply, laPolicyDeviceOwnerAuthentication, cocoa.String(reason), block)
	})

	select {
	case res := <-ch:
		if res.ok {
			return nil
		}
		return mapLAError(res.domain, res.code, res.desc)
	case <-ctx.Done():
		cocoa.WithAutoreleasePool(func() {
			laCtx.Send(selInvalidate)
		})
		return ctx.Err()
	}
}

func mapLACanEvaluateError(res laAuthResult) error {
	if mapped := mapLAErrorCode(res.domain, res.code); mapped == ErrAuthUnavailable || mapped == ErrAuthFailed {
		return mapped
	}
	return ErrAuthUnavailable
}

func mapLAError(domain string, code int, desc string) error {
	if mapped := mapLAErrorCode(domain, code); mapped != nil {
		return mapped
	}
	if desc != "" {
		return fmt.Errorf("%w: %s (%s %d)", ErrAuthFailed, desc, domain, code)
	}
	return fmt.Errorf("%w: local authentication error %s (%d)", ErrAuthFailed, domain, code)
}

func mapLAErrorCode(domain string, code int) error {
	if domain != laErrorDomain {
		return nil
	}
	switch code {
	case laErrorUserCancel, laErrorSystemCancel, laErrorAppCancel:
		return ErrCanceled
	case laErrorBiometryNotAvailable, laErrorBiometryNotEnrolled, laErrorPasscodeNotSet:
		return ErrAuthUnavailable
	case laErrorAuthenticationFailed, laErrorBiometryLockout:
		return ErrAuthFailed
	default:
		return nil
	}
}
