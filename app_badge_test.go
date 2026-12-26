package ggui

import (
	"math"
	"sync"
	"testing"

	"github.com/ironpark/ggui/internal/platform/taskbar"
)

type recordedProgress struct {
	state taskbar.ProgressState
	value float64
}

type fakeTaskbarRecorder struct {
	mu       sync.Mutex
	appIDs   []string
	badges   []string
	shared   []recordedProgress
	winProgs []recordedProgress
}

func installFakeTaskbar(t *testing.T) *fakeTaskbarRecorder {
	t.Helper()
	rec := &fakeTaskbarRecorder{}

	prevAppID := taskbarSetAppID
	prevBadge := taskbarSetBadge
	prevShared := taskbarSetSharedProgress
	prevWin := taskbarSetWindowProgress
	prevOpened := taskbarWindowOpened
	prevClosed := taskbarWindowClosed

	taskbarSetAppID = func(id string) {
		rec.mu.Lock()
		rec.appIDs = append(rec.appIDs, id)
		rec.mu.Unlock()
	}
	taskbarSetBadge = func(label string) {
		rec.mu.Lock()
		rec.badges = append(rec.badges, label)
		rec.mu.Unlock()
	}
	taskbarSetSharedProgress = func(state taskbar.ProgressState, value float64) {
		rec.mu.Lock()
		rec.shared = append(rec.shared, recordedProgress{state: state, value: value})
		rec.mu.Unlock()
	}
	taskbarSetWindowProgress = func(_ uintptr, state taskbar.ProgressState, value float64) {
		rec.mu.Lock()
		rec.winProgs = append(rec.winProgs, recordedProgress{state: state, value: value})
		rec.mu.Unlock()
	}
	taskbarWindowOpened = func(uintptr, taskbar.ProgressState, float64) {}
	taskbarWindowClosed = func(uintptr) {}

	t.Cleanup(func() {
		taskbarSetAppID = prevAppID
		taskbarSetBadge = prevBadge
		taskbarSetSharedProgress = prevShared
		taskbarSetWindowProgress = prevWin
		taskbarWindowOpened = prevOpened
		taskbarWindowClosed = prevClosed
	})
	return rec
}

func (r *fakeTaskbarRecorder) lastShared(t *testing.T) recordedProgress {
	t.Helper()
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.shared) == 0 {
		t.Fatal("no shared progress updates recorded")
	}
	return r.shared[len(r.shared)-1]
}

func (r *fakeTaskbarRecorder) lastBadge(t *testing.T) string {
	t.Helper()
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.badges) == 0 {
		t.Fatal("no badge updates recorded")
	}
	return r.badges[len(r.badges)-1]
}

func TestProgressNormalizationAndPreRunCaching(t *testing.T) {
	rec := installFakeTaskbar(t)

	a := New(Config{Title: "badge-norm"}, func() Widget { return Empty() })
	t.Cleanup(func() {
		runAppHooks(&appBeforeCloseHooks, a)
		runAppHooks(&appClosedHooks, a)
	})

	// Pre-Run calls should cache without hitting platform yet.
	a.SetBadge("7")
	a.MainWindow().SetProgress(ProgressNormal, math.NaN())

	rec.mu.Lock()
	if len(rec.badges) != 0 || len(rec.shared) != 0 {
		rec.mu.Unlock()
		t.Fatalf("pre-Run should not call platform early: badges=%v shared=%v", rec.badges, rec.shared)
	}
	rec.mu.Unlock()

	// Start app: cached badge and normalized progress (NaN -> 0) are flushed.
	runAppHooks(&appBeforeSetupHooks, a)
	if got := rec.lastBadge(t); got != "7" {
		t.Fatalf("flushed badge = %q, want %q", got, "7")
	}
	if got := rec.lastShared(t); got.state != taskbar.ProgressNormal || got.value != 0 {
		t.Fatalf("flushed NaN progress = %+v, want {Normal 0}", got)
	}

	// Clamp tests: -Inf -> 0, +Inf -> 1, -0.2 -> 0, 2.5 -> 1, 0.42 -> 0.42.
	cases := []struct {
		in   float64
		want float64
	}{
		{math.Inf(-1), 0},
		{math.Inf(1), 1},
		{-0.2, 0},
		{2.5, 1},
		{0.42, 0.42},
	}
	for _, tc := range cases {
		a.MainWindow().SetProgress(ProgressPaused, tc.in)
		got := rec.lastShared(t)
		if got.state != taskbar.ProgressPaused || got.value != tc.want {
			t.Errorf("SetProgress(Paused, %v) -> %+v, want {Paused %v}", tc.in, got, tc.want)
		}
	}

	// Clearing badge works immediately.
	a.SetBadge("")
	if got := rec.lastBadge(t); got != "" {
		t.Fatalf("cleared badge = %q, want empty", got)
	}
}

func TestMultiWindowProgressAggregationAndFallback(t *testing.T) {
	rec := installFakeTaskbar(t)

	a := New(Config{Title: "multi-main"}, func() Widget { return Empty() })
	w1 := a.MainWindow()
	w2, err := a.OpenWindow(Config{Title: "multi-2"}, func() Widget { return Empty() })
	if err != nil {
		t.Fatalf("OpenWindow w2: %v", err)
	}
	w3, err := a.OpenWindow(Config{Title: "multi-3"}, func() Widget { return Empty() })
	if err != nil {
		t.Fatalf("OpenWindow w3: %v", err)
	}

	runAppHooks(&appBeforeSetupHooks, a)
	t.Cleanup(func() {
		runAppHooks(&appBeforeCloseHooks, a)
		runAppHooks(&appClosedHooks, a)
	})

	// w1 sets Normal 0.25 -> shared tile shows w1.
	w1.SetProgress(ProgressNormal, 0.25)
	if got := rec.lastShared(t); got != (recordedProgress{taskbar.ProgressNormal, 0.25}) {
		t.Fatalf("after w1: got %+v, want {Normal 0.25}", got)
	}

	// w2 sets Paused 0.50 -> most recent is w2.
	w2.SetProgress(ProgressPaused, 0.50)
	if got := rec.lastShared(t); got != (recordedProgress{taskbar.ProgressPaused, 0.50}) {
		t.Fatalf("after w2: got %+v, want {Paused 0.50}", got)
	}

	// w3 sets Error 0.90 -> most recent is w3.
	w3.SetProgress(ProgressError, 0.90)
	if got := rec.lastShared(t); got != (recordedProgress{taskbar.ProgressError, 0.90}) {
		t.Fatalf("after w3: got %+v, want {Error 0.90}", got)
	}

	// w1 updates to Normal 0.75 -> now w1 is most recent (seq order: w2 < w3 < w1).
	w1.SetProgress(ProgressNormal, 0.75)
	if got := rec.lastShared(t); got != (recordedProgress{taskbar.ProgressNormal, 0.75}) {
		t.Fatalf("after w1 update: got %+v, want {Normal 0.75}", got)
	}

	// w1 clears to ProgressNone -> immediately falls back to w3 (Error 0.90).
	w1.SetProgress(ProgressNone, 0)
	if got := rec.lastShared(t); got != (recordedProgress{taskbar.ProgressError, 0.90}) {
		t.Fatalf("after w1 clear: got %+v, want fallback {Error 0.90}", got)
	}

	// w3 closes (windowReleasingHook) -> immediately falls back to w2 (Paused 0.50).
	runWindowHooks(&windowReleasingHooks, w3)
	if got := rec.lastShared(t); got != (recordedProgress{taskbar.ProgressPaused, 0.50}) {
		t.Fatalf("after w3 close: got %+v, want fallback {Paused 0.50}", got)
	}

	// w2 closes -> no active windows remain -> falls back to ProgressNone.
	runWindowHooks(&windowReleasingHooks, w2)
	if got := rec.lastShared(t); got != (recordedProgress{taskbar.ProgressNone, 0}) {
		t.Fatalf("after w2 close: got %+v, want {None 0}", got)
	}

	// Late SetProgress on a closed window must not resurrect progress.
	w2.Close()
	w2.SetProgress(ProgressNormal, 0.8)
	if got := rec.lastShared(t); got != (recordedProgress{taskbar.ProgressNone, 0}) {
		t.Fatalf("late SetProgress on closed w2 resurrected progress: got %+v, want {None 0}", got)
	}
}

func TestBadgeAndProgressThreadSafety(t *testing.T) {
	_ = installFakeTaskbar(t)

	a := New(Config{Title: "concurrent"}, func() Widget { return Empty() })
	runAppHooks(&appBeforeSetupHooks, a)
	t.Cleanup(func() {
		runAppHooks(&appBeforeCloseHooks, a)
		runAppHooks(&appClosedHooks, a)
	})

	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := range 25 {
				if j%2 == 0 {
					a.SetBadge("99+")
					a.MainWindow().SetProgress(ProgressNormal, float64(j)/25.0)
				} else {
					a.SetBadge("")
					a.MainWindow().SetProgress(ProgressIndeterminate, float64(id))
				}
			}
		}(i)
	}
	wg.Wait()
}

func TestSetProgressRaceWithWindowReleaseDoesNotPinClosedWindow(t *testing.T) {
	// BUG-10: concurrent SetProgress racing against Window.release() must never
	// re-insert the closing window into st.windows or pin shared taskbar progress.
	rec := installFakeTaskbar(t)
	a := New(Config{Title: "race-release"}, func() Widget { return Empty() })
	runAppHooks(&appBeforeSetupHooks, a)
	t.Cleanup(func() {
		runAppHooks(&appBeforeCloseHooks, a)
		runAppHooks(&appClosedHooks, a)
	})

	for range 20 {
		w, err := a.OpenWindow(Config{Title: "child"}, func() Widget { return Empty() })
		if err != nil {
			t.Fatalf("OpenWindow: %v", err)
		}
		w.SetProgress(ProgressNormal, 0.5)

		start := make(chan struct{})
		var wg sync.WaitGroup
		for range 4 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				for j := range 50 {
					w.SetProgress(ProgressNormal, float64(j)/50.0)
				}
			}()
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			w.release()
		}()
		close(start)
		wg.Wait()

		st := getAppBadgeState(a, false)
		st.mu.Lock()
		_, pinned := st.windows[w]
		st.mu.Unlock()
		if pinned {
			t.Fatal("closing/released window was re-inserted and pinned in appBadgeState.windows")
		}
		if got := rec.lastShared(t); got != (recordedProgress{taskbar.ProgressNone, 0}) {
			t.Fatalf("shared progress remained pinned after release: got %+v, want None", got)
		}
	}
}
