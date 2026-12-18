//go:build darwin && !ios

package webview

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/ironpark/ggui/internal/platform/cocoa"
	"github.com/ironpark/ggwd"
)

var (
	// errMainThreadGone reports that no AppKit main-thread loop ran a call:
	// ggwd.Run has not started or has ended.
	errMainThreadGone = errors.New("webview: the AppKit main thread is not running")
	// errOnMainThread is what EvalJS and Snapshot return on the AppKit main
	// thread, which must stay free to deliver their result.
	errOnMainThread = errors.New("webview: EvalJS and Snapshot must not be called on the AppKit main thread")
)

// defaultMainWait caps how long EvalJS and Snapshot wait when their context
// carries no deadline of its own.
const defaultMainWait = 30 * time.Second

var (
	pthreadOnce   sync.Once
	pthreadMainNP func() int32

	gcdOnce       sync.Once
	gcdMainQ      uintptr
	gcdAsyncBlock func(queue uintptr, block objc.Block)
)

func loadLibSystem() {
	pthreadOnce.Do(func() {
		lib, err := purego.Dlopen("/usr/lib/libSystem.B.dylib", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		purego.RegisterLibFunc(&pthreadMainNP, lib, "pthread_main_np")
	})
}

// isMainThread reports whether the caller runs on the process's main thread,
// the one AppKit and WebKit live on.
func isMainThread() bool {
	loadLibSystem()
	return pthreadMainNP != nil && pthreadMainNP() != 0
}

// mainDispatchHook, when set, hands a function to the main thread to run
// later and reports whether it took it. ggwd.Run owns the main thread in an
// application; a test binary, where ggwd never runs, installs a hook that
// its own main-thread loop serves (see runPlatformTests).
var mainDispatchHook atomic.Pointer[func(func()) bool]

func setMainDispatchHook(h func(func()) bool) {
	if h == nil {
		mainDispatchHook.Store(nil)
		return
	}
	mainDispatchHook.Store(&h)
}

// callOnMain runs fn on the main thread and returns once it has run, at once
// when called there. It reports false, without running fn, when no main-thread
// loop is there to run it.
func callOnMain(fn func()) bool {
	if fn == nil {
		return true
	}
	if isMainThread() {
		cocoa.WithAutoreleasePool(fn)
		return true
	}
	if h := mainDispatchHook.Load(); h != nil {
		done := make(chan struct{})
		if !(*h)(func() {
			defer close(done)
			cocoa.WithAutoreleasePool(fn)
		}) {
			return false
		}
		<-done
		return true
	}
	ran := false
	ggwd.RunOnMainThread(func() {
		ran = true
		fn()
	})
	return ran
}

// runOnMain is callOnMain for the view's fire-and-forget operations, which
// have nothing to do when the main thread is gone.
func runOnMain(fn func()) bool { return callOnMain(fn) }

// callOnMainCtx runs fn on the main thread unless ctx ends first. Once fn
// has started it runs to completion and callOnMainCtx waits for it; if ctx
// ends before then, fn never runs.
func callOnMainCtx(ctx context.Context, fn func()) error {
	if isMainThread() {
		cocoa.WithAutoreleasePool(fn)
		return nil
	}
	const (
		pending int32 = iota
		started
		abandoned
	)
	var state atomic.Int32
	ran := make(chan bool, 1)
	go func() {
		ran <- callOnMain(func() {
			if state.CompareAndSwap(pending, started) {
				fn()
			}
		})
	}()
	select {
	case ok := <-ran:
		if !ok {
			return errMainThreadGone
		}
		return nil
	case <-ctx.Done():
		if state.CompareAndSwap(pending, abandoned) {
			return ctx.Err()
		}
		// fn is running: it is short, and leaves nothing behind to clean
		// up if it is waited for.
		if !<-ran {
			return errMainThreadGone
		}
		return nil
	}
}

// postMain runs fn on the main thread later, from a fresh goroutine, without
// waiting for it. When no main-thread loop takes it, dropped runs instead, on
// that goroutine, so the caller can release what fn would have.
func postMain(fn func(), dropped func()) {
	go func() {
		if !callOnMain(fn) && dropped != nil {
			dropped()
		}
	}()
}

// withMainWait returns ctx bounded by defaultMainWait when it has no deadline.
func withMainWait(ctx context.Context) (context.Context, context.CancelFunc) {
	if ctx == nil {
		ctx = context.Background()
	}
	if _, ok := ctx.Deadline(); ok {
		return context.WithCancel(ctx)
	}
	return context.WithTimeout(ctx, defaultMainWait)
}

// dispatchAsyncGCD queues fn on the main dispatch queue. Only a main thread
// that runs its run loop serves the queue, so the backend itself never relies
// on it; the test harness's dispatch hook does, as its loop pumps NSRunLoop.
func dispatchAsyncGCD(fn func()) bool {
	gcdOnce.Do(func() {
		lib, err := purego.Dlopen("/usr/lib/libSystem.B.dylib", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		q, err := purego.Dlsym(lib, "_dispatch_main_q")
		if err != nil || q == 0 {
			return
		}
		gcdMainQ = q
		purego.RegisterLibFunc(&gcdAsyncBlock, lib, "dispatch_async")
	})
	if gcdMainQ == 0 || gcdAsyncBlock == nil {
		return false
	}
	blk := objc.NewBlock(func(_ objc.Block) { fn() })
	gcdAsyncBlock(gcdMainQ, blk)
	blk.Release()
	return true
}
