//go:build windows

package win32

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func resetServiceWindowForTest(t *testing.T) {
	t.Helper()
	origCreate := serviceCreateWindowFn
	origLoop := serviceRunLoopFn
	origPost := servicePostMessageFn
	svc.mu.Lock()
	svc.started = false
	svc.hwnd = 0
	svc.threadID.Store(0)
	svc.ready = nil
	svc.done = nil
	svc.queue = nil
	svc.subs = nil
	svc.mu.Unlock()
	t.Cleanup(func() {
		svc.mu.Lock()
		done := svc.done
		svc.mu.Unlock()
		if done != nil {
			select {
			case <-done:
			case <-time.After(2 * time.Second):
				t.Errorf("service pump goroutine did not exit before test cleanup")
			}
		}
		serviceCreateWindowFn = origCreate
		serviceRunLoopFn = origLoop
		servicePostMessageFn = origPost
		svc.mu.Lock()
		svc.started = false
		svc.hwnd = 0
		svc.ready = nil
		svc.done = nil
		svc.queue = nil
		svc.subs = nil
		svc.mu.Unlock()
	})
}

func TestEnsureServiceWindowConcurrentStartup(t *testing.T) {
	resetServiceWindowForTest(t)

	gate := make(chan struct{})
	exitLoop := make(chan struct{})
	var creates atomic.Int32
	serviceCreateWindowFn = func() uintptr {
		creates.Add(1)
		<-gate
		return 0x1234
	}
	serviceRunLoopFn = func() {
		<-exitLoop
	}
	defer close(exitLoop)

	const callers = 8
	results := make(chan uintptr, callers)
	var wg sync.WaitGroup
	for range callers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results <- EnsureServiceWindow()
		}()
	}

	// Allow goroutines to park on <-ready, then release CreateWindowExW.
	time.Sleep(15 * time.Millisecond)
	close(gate)

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("concurrent EnsureServiceWindow deadlocked")
	}
	close(results)
	if creates.Load() != 1 {
		t.Fatalf("create count = %d, want 1", creates.Load())
	}
	for h := range results {
		if h != 0x1234 {
			t.Fatalf("EnsureServiceWindow() = %#x, want 0x1234", h)
		}
	}
}

func TestEnsureServiceWindowFailureResetsStateAndRetries(t *testing.T) {
	resetServiceWindowForTest(t)

	exitLoop := make(chan struct{})
	defer close(exitLoop)

	var attempt atomic.Int32
	serviceCreateWindowFn = func() uintptr {
		if attempt.Add(1) == 1 {
			return 0 // simulate CreateWindowExW failure
		}
		return 0x5678
	}
	serviceRunLoopFn = func() {
		<-exitLoop
	}

	if h := EnsureServiceWindow(); h != 0 {
		t.Fatalf("first EnsureServiceWindow() = %#x, want 0", h)
	}
	// Second attempt must retry instead of deadlocking with svc.started == true.
	resCh := make(chan uintptr, 1)
	go func() {
		resCh <- EnsureServiceWindow()
	}()
	select {
	case h := <-resCh:
		if h != 0x5678 {
			t.Fatalf("retry EnsureServiceWindow() = %#x, want 0x5678", h)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("EnsureServiceWindow retry deadlocked after initial CreateWindowExW failure")
	}
}

func TestRunOnServicePumpPostMessageFailureReturnsFalse(t *testing.T) {
	resetServiceWindowForTest(t)

	exitLoop := make(chan struct{})
	defer close(exitLoop)

	serviceCreateWindowFn = func() uintptr { return 0x9999 }
	serviceRunLoopFn = func() { <-exitLoop }
	servicePostMessageFn = func(uintptr, uint32, uintptr, uintptr) bool { return false }

	ran := false
	resCh := make(chan bool, 1)
	go func() {
		resCh <- RunOnServicePump(func(uintptr) { ran = true })
	}()
	select {
	case ok := <-resCh:
		if ok {
			t.Fatal("RunOnServicePump returned true on PostMessageW failure, want false")
		}
		if ran {
			t.Fatal("callback unexpectedly ran when PostMessageW failed")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("RunOnServicePump deadlocked when PostMessageW returned 0")
	}

	svc.mu.Lock()
	queued := len(svc.queue)
	svc.mu.Unlock()
	if queued != 0 {
		t.Fatalf("stale task left in svc.queue (%d), want 0", queued)
	}
}

func TestRunOnServicePumpUnblocksOnPumpExit(t *testing.T) {
	resetServiceWindowForTest(t)

	exitLoop := make(chan struct{})
	var exitOnce sync.Once
	stopLoop := func() { exitOnce.Do(func() { close(exitLoop) }) }
	defer stopLoop()
	posted := make(chan struct{})
	serviceCreateWindowFn = func() uintptr { return 0xAAAA }
	serviceRunLoopFn = func() { <-exitLoop }
	servicePostMessageFn = func(uintptr, uint32, uintptr, uintptr) bool {
		close(posted)
		return true
	}

	resCh := make(chan bool, 1)
	go func() {
		resCh <- RunOnServicePump(func(uintptr) {})
	}()

	<-posted
	// Simulate pump exiting before wmRunOnPump is dispatched.
	stopLoop()

	select {
	case ok := <-resCh:
		if ok {
			t.Fatal("RunOnServicePump returned true when pump exited before running task")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("RunOnServicePump deadlocked when service pump exited")
	}
}
