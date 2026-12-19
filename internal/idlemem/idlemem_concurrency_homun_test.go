package idlemem

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/sched"
)

type idlememOpKind uint8

const (
	imDrew idlememOpKind = iota
	imStop
	imAdvance
	imSetSpare
)

type idlememOp struct {
	kind  idlememOpKind
	step  time.Duration
	spare uint64
}

func TestIdleMemSyncTestHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		afterMs := t.Draw("afterMs", gen.OneOf(10, 40, 100))
		after := time.Duration(afterMs) * time.Millisecond
		nOps := t.Draw("nOps", gen.IntRange(4, 10))
		ops := make([]idlememOp, nOps)
		for i := range nOps {
			kind := idlememOpKind(t.Draw(fmt.Sprintf("op.k%d", i), gen.IntRange(0, int(imSetSpare))))
			advFrac := t.Draw(fmt.Sprintf("op.a%d", i), gen.OneOf(
				0,
				afterMs/4,
				afterMs/2,
				afterMs-1,
				afterMs,
				afterMs+1,
				afterMs*2,
			))
			sp := t.Draw(fmt.Sprintf("op.s%d", i), gen.OneOf(
				uint64(0),
				uint64(worthIt-1),
				uint64(worthIt),
				uint64(worthIt+1024),
			))
			ops[i] = idlememOp{
				kind:  kind,
				step:  time.Duration(advFrac) * time.Millisecond,
				spare: sp,
			}
		}

		homun.SyncTest(t, func(t *homun.T) {
			var spareVal atomic.Uint64
			spareVal.Store(t.Draw("initSpare", gen.OneOf(uint64(0), uint64(worthIt))))
			var releases atomic.Int64
			var lastRelease time.Time
			r := &Releaser{
				after:   after,
				spare:   spareVal.Load,
				release: func() { releases.Add(1); lastRelease = time.Now() },
			}
			defer func() {
				r.Stop()
				homun.Settle()
			}()

			armed := false
			var deadline time.Time
			var expectedReleases int64
			sawRelease := false
			sawSkippedLowSpare := false
			sawReset := false
			sawStop := false

			for _, op := range ops {
				switch op.kind {
				case imDrew:
					if armed {
						sawReset = true
					}
					armed = true
					deadline = time.Now().Add(after)
					r.Drew()
					homun.Settle()
				case imStop:
					if armed {
						sawStop = true
					}
					armed = false
					r.Stop()
					homun.Settle()
				case imSetSpare:
					spareVal.Store(op.spare)
				case imAdvance:
					target := time.Now().Add(op.step)
					if armed && !target.Before(deadline) {
						homun.AdvanceUntil(deadline)
						if spareVal.Load() >= worthIt {
							expectedReleases++
							sawRelease = true
						} else {
							sawSkippedLowSpare = true
						}
						armed = false
					}
					if remaining := time.Until(target); remaining > 0 {
						homun.Advance(remaining)
					} else {
						homun.Settle()
					}
				}
				if got := releases.Load(); got != expectedReleases {
					t.Fatal(homun.WithFailureID("idlemem:release_count_mismatch",
						fmt.Errorf("releases=%d want=%d armed=%v now=%v deadline=%v lastRelease=%v",
							got, expectedReleases, armed, time.Now(), deadline, lastRelease)))
				}
			}

			t.Sometimes("saw_release", sawRelease)
			t.Sometimes("saw_skipped_low_spare", sawSkippedLowSpare)
			t.Sometimes("saw_reset", sawReset)
			t.Sometimes("saw_stop", sawStop)
		})
	}, homun.WithChecks(120), homun.WithPropID("idlemem_synctest"))
}

// staleQuietRaceProp deterministically tests whether a quiet() callback that
// already fired when Drew() or Stop() runs can still call release() after
// Drew() reset the timer or after Stop() returned.
func staleQuietRaceProp(t *homun.T) {
	action := t.Draw("action", gen.OneOf("drew", "stop"))
	homun.SyncTest(t, func(t *homun.T) {
		inSpare := make(chan struct{})
		proceed := make(chan struct{})
		var released atomic.Bool
		r := &Releaser{
			after: 10 * time.Millisecond,
			spare: func() uint64 {
				close(inSpare)
				<-proceed
				return worthIt
			},
			release: func() {
				released.Store(true)
			},
		}
		r.Drew()
		// Advance virtual clock right to timer expiration so quiet() enters spare().
		homun.Advance(10 * time.Millisecond)
		<-inSpare

		if action == "drew" {
			r.Drew()
			close(proceed)
			homun.Settle()
			if released.Load() {
				t.Fatal(homun.WithFailureID("idlemem:stale_release_after_drew",
					fmt.Errorf("quiet() called release() even after Drew() reset the idle window")))
			}
		} else {
			stopDone := make(chan struct{})
			go func() {
				r.Stop()
				close(stopDone)
			}()
			homun.Settle()
			select {
			case <-stopDone:
				// Stop returned while quiet() is still blocked in spare()!
				close(proceed)
				homun.Settle()
				if released.Load() {
					t.Fatal(homun.WithFailureID("idlemem:release_after_stop",
						fmt.Errorf("quiet() called release() after Stop() returned")))
				}
			default:
				// Stop waited for in-flight quiet() to complete.
				close(proceed)
				<-stopDone
				homun.Settle()
				if released.Load() {
					t.Fatal(homun.WithFailureID("idlemem:release_after_stop",
						fmt.Errorf("quiet() called release() after Stop() was called")))
				}
			}
		}
		r.Stop()
		homun.Settle()
	})
}

func TestIdleMemStaleQuietRaceHomun(t *testing.T) {
	homun.Check(t, staleQuietRaceProp, homun.WithChecks(8), homun.WithPropID("idlemem_stale_quiet_race"))
}

// TestIdleMemStaleQuietRaceStopRegressionHomun pins the shrunk replay where
// Stop() previously returned before quiet() finished and allowed release().
func TestIdleMemStaleQuietRaceStopRegressionHomun(t *testing.T) {
	homun.Replay(t, "v1:e4c3028f:1:622a1e890f237411:01",
		staleQuietRaceProp, homun.WithPropID("idlemem_stale_quiet_race"))
}

// TestIdleMemStaleQuietRaceDrewRegressionHomun pins the shrunk replay where
// Drew() reset the idle window during spare() yet quiet() still called release().
func TestIdleMemStaleQuietRaceDrewRegressionHomun(t *testing.T) {
	homun.Replay(t, "v1:e4c3028f:1:622a1e890f237411:00",
		staleQuietRaceProp, homun.WithPropID("idlemem_stale_quiet_race"))
}

// schedConcurrencyProp runs controlled PCT interleavings over concurrent
// Drew(), Stop(), and timer-driven quiet() callbacks inside sched.Run with
// Goodlock lock-order detection enabled.
func schedConcurrencyProp(t *homun.T) {
	afterMs := t.Draw("afterMs", gen.OneOf(10, 20))
	after := time.Duration(afterMs) * time.Millisecond
	nWorkers := t.Draw("workers", gen.IntRange(2, 3))
	steps := t.Draw("steps", gen.IntRange(3, 6))
	schedule := make([][]struct {
		stop  bool
		sleep time.Duration
	}, nWorkers)
	for w := range nWorkers {
		ops := make([]struct {
			stop  bool
			sleep time.Duration
		}, steps)
		for i := range steps {
			ops[i].stop = t.Draw(fmt.Sprintf("w%d.s%d", w, i), gen.BoolP(0.35))
			sl := t.Draw(fmt.Sprintf("w%d.d%d", w, i), gen.OneOf(0, 5, 10, 25))
			ops[i].sleep = time.Duration(sl) * time.Millisecond
		}
		schedule[w] = ops
	}

	var runErr error
	sawRelease := false
	sawStop := false

	sched.Run(t, sched.Config{
		PCTDepth:        2,
		DetectLockOrder: true,
		FailOnLockOrder: true,
		MaxSteps:        10_000,
	}, func(ctx context.Context) {
		var stateMu sync.Mutex
		var finalStopped atomic.Bool
		var inRelease atomic.Int32
		var activeQuiet atomic.Int32
		var releases atomic.Int32

		setErr := func(err error) {
			if err == nil {
				return
			}
			stateMu.Lock()
			if runErr == nil {
				runErr = err
			}
			stateMu.Unlock()
		}

		r := &Releaser{
			after: after,
			spare: func() uint64 {
				activeQuiet.Add(1)
				defer activeQuiet.Add(-1)
				runtime.Gosched()
				return worthIt
			},
			release: func() {
				activeQuiet.Add(1)
				defer activeQuiet.Add(-1)
				if inRelease.Add(1) != 1 {
					setErr(homun.WithFailureID("idlemem:concurrent_release",
						fmt.Errorf("overlapping release() calls detected")))
				}
				defer inRelease.Add(-1)
				if finalStopped.Load() {
					setErr(homun.WithFailureID("idlemem:release_after_stop",
						fmt.Errorf("release() ran after final Stop() returned")))
				}
				releases.Add(1)
				runtime.Gosched()
			},
		}

		var wg sched.WaitGroup
		for w := range nWorkers {
			ops := schedule[w]
			wg.Go(func() {
				for _, op := range ops {
					sched.Point()
					if op.stop {
						r.Stop()
						stateMu.Lock()
						sawStop = true
						stateMu.Unlock()
					} else {
						r.Drew()
					}
					if op.sleep > 0 {
						sched.Sleep(op.sleep)
					}
				}
			})
		}
		wg.Wait()
		r.Stop()
		finalStopped.Store(true)
		if activeQuiet.Load() != 0 {
			setErr(homun.WithFailureID("idlemem:active_quiet_after_stop",
				fmt.Errorf("quiet() still active (%d) after Stop() returned", activeQuiet.Load())))
		}
		if releases.Load() > 0 {
			sawRelease = true
		}
	})

	if runErr != nil {
		t.Fatal(runErr)
	}
	t.Sometimes("saw_release", sawRelease)
	t.Sometimes("saw_stop", sawStop)
}

func TestIdleMemSchedConcurrencyHomun(t *testing.T) {
	homun.Check(t, schedConcurrencyProp,
		homun.WithChecks(45), homun.WithWorkers(1), homun.WithPropID("idlemem_sched_concurrency"))
}

// TestIdleMemSchedActiveQuietRegressionHomun pins the shrunk PCT schedule where
// Stop() previously returned while quiet() remained active.
func TestIdleMemSchedActiveQuietRegressionHomun(t *testing.T) {
	homun.Replay(t, "v1:fed3e9d0:32:b4779a24bfdb5e3c:0000000000000000000000000000020000000000000000000000000000000000",
		schedConcurrencyProp, homun.WithPropID("idlemem_sched_concurrency"))
}
