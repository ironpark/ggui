package ggui

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/ironpark/ggui/internal/reactive"
)

func TestDebouncedWaitsForAPauseByTheProbeClock(t *testing.T) {
	t.Parallel()
	query := State("a")
	var q Readable[string]
	p := ProbeBuilder(func() Widget { return sized(0, 0) }, Sz(10, 10)).Setup(func() {
		q = Debounced(query, 250*time.Millisecond)
	})
	defer p.Close()
	p.Advance(0) // Pin the clock before the first keystroke.
	if got := reactive.Peek(q); got != "a" {
		t.Fatalf("first value = %q, want it at once", got)
	}
	// Each keystroke is a frame of its own, as typing into a probe is.
	reactive.Set(query, "ab")
	p.Frame()
	p.Advance(200 * time.Millisecond)
	reactive.Set(query, "abc")
	p.Frame()
	p.Advance(200 * time.Millisecond)
	if got := reactive.Peek(q); got != "a" {
		t.Fatalf("value while typing = %q, want the first", got)
	}
	p.Advance(60 * time.Millisecond)
	if got := reactive.Peek(q); got != "abc" {
		t.Fatalf("value after the pause = %q, want abc", got)
	}
}

func TestDebouncedIsPendingUntilItsWaitEnds(t *testing.T) {
	t.Parallel()
	query := State("a")
	var q *DebouncedValue[string]
	var runs int
	p := ProbeBuilder(func() Widget { return sized(0, 0) }, Sz(10, 10)).Setup(func() {
		q = Debounced(query, 250*time.Millisecond)
		reactive.Watch[string](q, func(string) { runs++ })
	})
	defer p.Close()
	p.Frame()
	if reactive.Untrack(q.Pending) {
		t.Fatal("pending before any change")
	}
	runs = 0

	// Typing that comes back to where it started: pending from the first
	// change until the wait ends, and nothing new comes out.
	reactive.Set(query, "ab")
	p.Frame()
	if !reactive.Untrack(q.Pending) {
		t.Fatal("not pending after a change")
	}
	p.Advance(100 * time.Millisecond)
	reactive.Set(query, "a")
	p.Frame()
	p.Advance(200 * time.Millisecond)
	if !reactive.Untrack(q.Pending) {
		t.Fatal("not pending before the wait ends")
	}
	p.Advance(60 * time.Millisecond)
	if reactive.Untrack(q.Pending) {
		t.Fatal("still pending after the wait ended")
	}
	if got := reactive.Peek[string](q); got != "a" || runs != 0 {
		t.Fatalf("value = %q after %d runs, want a unchanged", got, runs)
	}

	// A change that sticks: the value comes out as pending ends.
	reactive.Set(query, "abc")
	p.Frame()
	p.Advance(250 * time.Millisecond)
	if reactive.Untrack(q.Pending) || reactive.Peek[string](q) != "abc" || runs != 1 {
		t.Fatalf("pending %v, value %q, %d runs; want abc once, nothing pending", reactive.Untrack(q.Pending), reactive.Peek[string](q), runs)
	}
}

func TestDebouncedPendingTracks(t *testing.T) {
	t.Parallel()
	query := State(0)
	var seen []bool
	p := ProbeBuilder(func() Widget { return sized(0, 0) }, Sz(10, 10)).Setup(func() {
		q := Debounced(query, 100*time.Millisecond)
		reactive.Effect(func() Cleanup { seen = append(seen, q.Pending()); return nil })
	})
	defer p.Close()
	p.Frame()
	reactive.Set(query, 1)
	p.Frame()
	p.Advance(100 * time.Millisecond)
	if want := []bool{false, true, false}; !slices.Equal(seen, want) {
		t.Fatalf("an effect reading Pending saw %v, want %v", seen, want)
	}
}

func TestDebouncedStopsWithItsOwner(t *testing.T) {
	t.Parallel()
	query := State(1)
	show := State(true)
	var q *DebouncedValue[int]
	p := ProbeBuilder(func() Widget {
		return If(show, func() Widget {
			return Component(func(Build) Widget {
				q = Debounced(query, 100*time.Millisecond)
				return sized(0, 0)
			})
		})
	}, Sz(10, 10))
	defer p.Close()
	p.Frame()
	reactive.Set(query, 2)
	p.Frame()
	if !reactive.Untrack(q.Pending) {
		t.Fatal("not pending after a change")
	}
	reactive.Set(show, false)
	p.Frame()
	if reactive.Untrack(q.Pending) {
		t.Fatal("a disposed Debounced is still pending")
	}
	p.Advance(time.Second)
	if got := reactive.Peek[int](q); got != 1 {
		t.Fatalf("disposed Debounced took %d", got)
	}
}

func TestDebouncedPostsWhenNoFrameComes(t *testing.T) {
	t.Parallel()
	query := State(1)
	var q Readable[int]
	p := ProbeBuilder(func() Widget { return sized(0, 0) }, Sz(10, 10)).Setup(func() {
		q = Debounced(query, 10*time.Millisecond)
	})
	defer p.Close()
	p.Frame()
	reactive.Set(query, 2)
	p.Frame()
	// With the probe's clock on real time, the process's timer posts the
	// check, and the frame that runs it finds the time up.
	deadline := time.Now().Add(5 * time.Second)
	for !p.hasPosted() {
		if time.Now().After(deadline) {
			t.Fatal("no check was posted")
		}
		time.Sleep(time.Millisecond)
	}
	p.Frame()
	if got := reactive.Peek(q); got != 2 {
		t.Fatalf("value = %d, want 2", got)
	}
}

func TestDebouncedConcurrentTimers(t *testing.T) {
	t.Parallel()
	for _, n := range []int{1, 100, 1000} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			t.Parallel()
			srcs := make([]*StateValue[int], n)
			debounced := make([]*DebouncedValue[int], n)
			for i := range n {
				srcs[i] = State(0)
			}
			p := ProbeBuilder(func() Widget { return sized(0, 0) }, Sz(10, 10)).Setup(func() {
				for i := range n {
					d := time.Duration(10+(i%5)*10) * time.Millisecond
					debounced[i] = Debounced(srcs[i], d)
				}
			})
			defer p.Close()
			p.Advance(0)
			for i := range n {
				reactive.Set(srcs[i], i+1)
			}
			p.Frame()
			w := p.world()
			if len(w.timers) != n || !w.nextTimerDueSet {
				t.Fatalf("scheduled timers=%d nextTimerDueSet=%v, want %d true", len(w.timers), w.nextTimerDueSet, n)
			}

			// Before earliest deadline (5ms): none should fire.
			p.Advance(5 * time.Millisecond)
			if len(w.timers) != n {
				t.Fatalf("at 5ms: timers=%d, want %d", len(w.timers), n)
			}
			for i := range n {
				if reactive.Peek[int](debounced[i]) != 0 || !reactive.Untrack(debounced[i].Pending) {
					t.Fatalf("at 5ms: timer %d fired prematurely", i)
				}
			}

			// Step through each 10ms bucket up to 50ms.
			p.Advance(5 * time.Millisecond) // t = 10ms
			for bucket := 0; bucket < 5; bucket++ {
				if bucket > 0 {
					p.Advance(10 * time.Millisecond)
				}
				for i := range n {
					b := i % 5
					got := reactive.Peek[int](debounced[i])
					pend := reactive.Untrack(debounced[i].Pending)
					if b <= bucket {
						if got != i+1 || pend {
							t.Fatalf("bucket %d timer %d: got=%d pending=%v, want %d false", bucket, i, got, pend, i+1)
						}
					} else if got != 0 || !pend {
						t.Fatalf("bucket %d timer %d: got=%d pending=%v, want 0 true", bucket, i, got, pend)
					}
				}
			}
			if len(w.timers) != 0 || w.nextTimerDueSet {
				t.Fatalf("after all expired: timers=%d nextTimerDueSet=%v, want 0 false", len(w.timers), w.nextTimerDueSet)
			}
		})
	}
}

func TestDebouncedRearmRightBeforeExpiry(t *testing.T) {
	t.Parallel()
	t.Run("pinned_clock", func(t *testing.T) {
		t.Parallel()
		src := State(0)
		var q *DebouncedValue[int]
		p := ProbeBuilder(func() Widget { return sized(0, 0) }, Sz(10, 10)).Setup(func() {
			q = Debounced(src, 100*time.Millisecond)
		})
		defer p.Close()
		p.Advance(0)
		reactive.Set(src, 1)
		p.Frame()

		// 1ms before expiry: still pending, old value.
		p.Advance(99 * time.Millisecond)
		if got := reactive.Peek[int](q); got != 0 || !reactive.Untrack(q.Pending) {
			t.Fatalf("at 99ms: value=%d pending=%v, want 0 true", got, reactive.Untrack(q.Pending))
		}

		// Re-arm right before expiry -> extends deadline to t=199ms.
		reactive.Set(src, 2)
		p.Frame()

		// At original deadline (t=100ms): must not fire.
		p.Advance(1 * time.Millisecond)
		if got := reactive.Peek[int](q); got != 0 || !reactive.Untrack(q.Pending) {
			t.Fatalf("at 100ms after re-arm: value=%d pending=%v, want 0 true", got, reactive.Untrack(q.Pending))
		}

		// At t=198ms: still must not fire.
		p.Advance(98 * time.Millisecond)
		if got := reactive.Peek[int](q); got != 0 || !reactive.Untrack(q.Pending) {
			t.Fatalf("at 198ms: value=%d pending=%v, want 0 true", got, reactive.Untrack(q.Pending))
		}

		// At t=199ms: fires with latest value.
		p.Advance(1 * time.Millisecond)
		if got := reactive.Peek[int](q); got != 2 || reactive.Untrack(q.Pending) {
			t.Fatalf("at 199ms: value=%d pending=%v, want 2 false", got, reactive.Untrack(q.Pending))
		}
		if len(p.world().timers) != 0 || p.world().nextTimerDueSet {
			t.Fatalf("timers not cleared after expiry: len=%d set=%v", len(p.world().timers), p.world().nextTimerDueSet)
		}
	})

	t.Run("real_timer_reuse", func(t *testing.T) {
		t.Parallel()
		const wait = 30 * time.Millisecond
		src := State(0)
		var q *DebouncedValue[int]
		var delivered []int
		p := ProbeBuilder(func() Widget { return sized(0, 0) }, Sz(10, 10)).Setup(func() {
			q = Debounced(src, wait)
			reactive.Watch[int](q, func(v int) { delivered = append(delivered, v) })
		})
		defer p.Close()
		p.Frame()
		settle := func() {
			deadline := time.Now().Add(5 * time.Second)
			for reactive.Untrack(q.Pending) {
				if time.Now().After(deadline) {
					t.Fatal("re-armed Debounced timer never settled")
				}
				if p.hasPosted() {
					p.Frame()
					continue
				}
				time.Sleep(time.Millisecond)
			}
		}

		// A slow attempt may expire before real.Reset. Use fresh values on
		// each retry so Watch sees a change even if the last attempt settled.
		for try := 1; ; try++ {
			want := 2 * try
			delivered = nil
			start := time.Now()
			reactive.Set(src, want-1)
			p.Frame()
			time.Sleep(wait / 3)
			reactive.Set(src, want)
			p.Frame()
			inTime := time.Since(start) < wait
			settle()
			if inTime {
				if got := reactive.Peek[int](q); got != want {
					t.Fatalf("value = %d, want %d", got, want)
				}
				if !slices.Equal(delivered, []int{want}) {
					t.Fatalf("delivered = %v, want [%d]", delivered, want)
				}
				return
			}
			if try == 50 {
				t.Skip("the machine is too busy to re-arm a timer in time")
			}
		}
	})
}

func TestDebouncedCallbackAfterWindowCloseAndDispose(t *testing.T) {
	t.Parallel()
	t.Run("race_close_with_firing", func(t *testing.T) {
		t.Parallel()
		for range 20 {
			src := State(1)
			var q *DebouncedValue[int]
			p := NewWindowProbe(func() Widget {
				return Component(func(Build) Widget {
					q = Debounced(src, time.Millisecond)
					return sized(10, 10)
				})
			}, Sz(20, 20))
			p.Step(0)
			reactive.Set(src, 2)
			p.Step(0)
			time.Sleep(time.Millisecond)
			p.Close()
			if reactive.Untrack(q.Pending) {
				t.Fatal("closed window left Debounced pending")
			}
			if got := reactive.Peek[int](q); got != 1 {
				t.Fatalf("closed window applied value %d, want 1", got)
			}
			if len(p.w.world().timers) != 0 {
				t.Fatalf("closed window left %d timers scheduled", len(p.w.world().timers))
			}
		}
	})

	t.Run("posted_callback_dropped_on_window_close", func(t *testing.T) {
		t.Parallel()
		src := State(1)
		var q *DebouncedValue[int]
		p := NewWindowProbe(func() Widget {
			return Component(func(Build) Widget {
				q = Debounced(src, 5*time.Millisecond)
				return sized(10, 10)
			})
		}, Sz(20, 20))
		p.Step(0)
		reactive.Set(src, 2)
		p.Step(0)

		deadline := time.Now().Add(5 * time.Second)
		for !p.w.hasPosted() {
			if time.Now().After(deadline) {
				t.Fatal("timer never posted callback")
			}
			time.Sleep(time.Millisecond)
		}
		// Close right after the timer posted its callback, before any frame runs it.
		p.Close()
		p.Step(10 * time.Millisecond)
		if reactive.Untrack(q.Pending) || reactive.Peek[int](q) != 1 {
			t.Fatalf("after close: pending=%v value=%d, want false 1", reactive.Untrack(q.Pending), reactive.Peek[int](q))
		}
		if len(p.w.world().timers) != 0 || p.w.world().nextTimerDueSet {
			t.Fatalf("after close: timers=%d set=%v", len(p.w.world().timers), p.w.world().nextTimerDueSet)
		}
	})

	t.Run("posted_callback_ignored_after_component_dispose", func(t *testing.T) {
		t.Parallel()
		src := State(1)
		show := State(true)
		var q *DebouncedValue[int]
		p := ProbeBuilder(func() Widget {
			return If(show, func() Widget {
				return Component(func(Build) Widget {
					q = Debounced(src, 5*time.Millisecond)
					return sized(10, 10)
				})
			})
		}, Sz(20, 20))
		defer p.Close()
		p.Frame()
		reactive.Set(src, 2)
		p.Frame()

		// Wait until the real timer has queued its posted callback.
		deadline := time.Now().Add(5 * time.Second)
		for !p.hasPosted() {
			if time.Now().After(deadline) {
				t.Fatal("timer never posted callback")
			}
			time.Sleep(time.Millisecond)
		}
		// Dispose the owning component via Flush before Frame drains posted work,
		// so the queued callback actually executes with disposed == true.
		reactive.Set(show, false)
		p.Flush()
		p.Frame()
		if reactive.Untrack(q.Pending) || reactive.Peek[int](q) != 1 {
			t.Fatalf("disposed Debounced changed: pending=%v value=%d, want false 1", reactive.Untrack(q.Pending), reactive.Peek[int](q))
		}
		if len(p.world().timers) != 0 || p.world().nextTimerDueSet {
			t.Fatalf("disposed Debounced left timers=%d set=%v", len(p.world().timers), p.world().nextTimerDueSet)
		}
	})
}

func TestDebouncedWakesIdleWindow(t *testing.T) {
	t.Parallel()
	src := State("init")
	var q *DebouncedValue[string]
	p := NewWindowProbe(func() Widget {
		return Component(func(Build) Widget {
			q = Debounced(src, 40*time.Millisecond)
			return View(q, func(v string) Widget { return labelled(v) })
		})
	}, Sz(80, 30))
	defer p.Close()

	wakeCh := make(chan struct{}, 8)
	p.w.wake = func() {
		select {
		case wakeCh <- struct{}{}:
		default:
		}
	}

	fr := p.Step(0)
	if fr.Next || !fr.Wake.IsZero() {
		t.Fatalf("initial window not idle: Next=%v Wake=%v", fr.Next, fr.Wake)
	}

	// Drain any wakes from initial mount before arming Debounced.
	for len(wakeCh) > 0 {
		<-wakeCh
	}

	// Trigger debounce; after settling this frame, the window is idle again.
	reactive.Set(src, "updated")
	fr = p.Step(0)
	if (fr.Next && !p.w.hasPosted()) || !fr.Wake.IsZero() {
		t.Fatalf("window not idle while waiting on Debounced: Next=%v hasPosted=%v Wake=%v", fr.Next, p.w.hasPosted(), fr.Wake)
	}
	if !reactive.Untrack(q.Pending) || reactive.Peek[string](q) != "init" {
		t.Fatalf("unexpected state before timer: pending=%v value=%q", reactive.Untrack(q.Pending), reactive.Peek[string](q))
	}

	select {
	case <-wakeCh:
	case <-time.After(5 * time.Second):
		t.Fatal("idle window was not woken by Debounced timer")
	}
	if !p.w.hasPosted() {
		t.Fatal("wake fired without posted callback")
	}

	// Drain before stepping: p.Step runs onTick which re-arms the timer, so
	// draining afterwards could race and discard the re-armed timer's wake.
	for len(wakeCh) > 0 {
		<-wakeCh
	}
	// Simulate an early wakeup (clock still before t.due): onTick must re-arm
	// the reused timer so the idle window wakes again rather than stalling.
	p.Step(10 * time.Millisecond)
	if !reactive.Untrack(q.Pending) || reactive.Peek[string](q) != "init" {
		t.Fatalf("early wakeup fired too soon: pending=%v value=%q", reactive.Untrack(q.Pending), reactive.Peek[string](q))
	}
	select {
	case <-wakeCh:
	case <-time.After(5 * time.Second):
		t.Fatal("re-armed Debounced timer did not wake idle window after early wakeup")
	}
	if !p.w.hasPosted() {
		t.Fatal("re-armed wake fired without posted callback")
	}

	// Advance past due: posted callback fires timer and updates the window.
	p.Step(40 * time.Millisecond)
	if reactive.Untrack(q.Pending) || reactive.Peek[string](q) != "updated" {
		t.Fatalf("after wake frame: pending=%v value=%q, want false %q", reactive.Untrack(q.Pending), reactive.Peek[string](q), "updated")
	}
}

func TestDebouncedIndependentClocksAcrossWindows(t *testing.T) {
	t.Parallel()
	src1, src2 := State("a0"), State("b0")
	var q1, q2 *DebouncedValue[string]

	p1 := NewWindowProbe(func() Widget {
		return Component(func(Build) Widget {
			q1 = Debounced(src1, 100*time.Millisecond)
			return sized(10, 10)
		})
	}, Sz(20, 20))
	defer p1.Close()

	p2 := NewWindowProbe(func() Widget {
		return Component(func(Build) Widget {
			q2 = Debounced(src2, 100*time.Millisecond)
			return sized(10, 10)
		})
	}, Sz(20, 20))
	defer p2.Close()

	p1.Step(0)
	p2.Step(0)

	reactive.Set(src1, "a1")
	reactive.Set(src2, "b1")
	p1.Step(0)
	p2.Step(0)

	// Advance only window 1 past 100ms; window 2's clock must remain independent.
	p1.Step(60 * time.Millisecond)
	p1.Step(50 * time.Millisecond)
	if reactive.Peek[string](q1) != "a1" || reactive.Untrack(q1.Pending) {
		t.Fatalf("window 1 did not fire: value=%q pending=%v", reactive.Peek[string](q1), reactive.Untrack(q1.Pending))
	}
	if reactive.Peek[string](q2) != "b0" || !reactive.Untrack(q2.Pending) {
		t.Fatalf("window 2 affected by window 1 clock: value=%q pending=%v", reactive.Peek[string](q2), reactive.Untrack(q2.Pending))
	}
	if len(p1.w.world().timers) != 0 || len(p2.w.world().timers) != 1 {
		t.Fatalf("timer counts: w1=%d w2=%d, want 0 1", len(p1.w.world().timers), len(p2.w.world().timers))
	}

	// Step window 2 halfway (50ms -> still pending), then remaining 50ms -> fires.
	p2.Step(50 * time.Millisecond)
	if reactive.Peek[string](q2) != "b0" || !reactive.Untrack(q2.Pending) {
		t.Fatalf("window 2 fired early at 50ms: value=%q pending=%v", reactive.Peek[string](q2), reactive.Untrack(q2.Pending))
	}
	p2.Step(50 * time.Millisecond)
	if reactive.Peek[string](q2) != "b1" || reactive.Untrack(q2.Pending) {
		t.Fatalf("window 2 did not fire at 100ms: value=%q pending=%v", reactive.Peek[string](q2), reactive.Untrack(q2.Pending))
	}
}

func TestDebouncedPreservesScheduleOrderInSameFrame(t *testing.T) {
	t.Parallel()
	const n = 20
	srcs := make([]*StateValue[int], n)
	for i := range n {
		srcs[i] = State(0)
	}
	var order []int
	p := ProbeBuilder(func() Widget { return sized(0, 0) }, Sz(10, 10)).Setup(func() {
		for i := range n {
			idx := i
			// Vary durations so due order differs from schedule order; all
			// expire within a single 200ms frame advance.
			d := time.Duration(20+((n-i)%5)*20) * time.Millisecond
			q := Debounced(srcs[idx], d)
			reactive.Watch[int](q, func(int) { order = append(order, idx) })
		}
	})
	defer p.Close()
	p.Advance(0)
	order = nil

	// Schedule all timers in order 0..19.
	for i := range n {
		reactive.Set(srcs[i], 1)
		p.Frame()
	}
	// Re-arm timer 2 while still scheduled; it must keep its original slot.
	reactive.Set(srcs[2], 2)
	p.Frame()

	// Expire all 20 in one frame and verify exact schedule order.
	p.Advance(200 * time.Millisecond)
	want := make([]int, n)
	for i := range n {
		want[i] = i
	}
	if !slices.Equal(order, want) {
		t.Fatalf("same-frame fire order = %v, want %v", order, want)
	}
}

func TestWorldTimerLowerBoundAndReentrantSchedule(t *testing.T) {
	t.Parallel()
	w := &world{}
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var fired []string

	t1 := &clockTimer{fire: func() { fired = append(fired, "t1") }}
	t2 := &clockTimer{fire: func() { fired = append(fired, "t2") }}
	t3 := &clockTimer{fire: func() { fired = append(fired, "t3") }}

	w.schedule(t1, base.Add(100*time.Millisecond))
	w.schedule(t2, base.Add(50*time.Millisecond))
	w.schedule(t3, base.Add(200*time.Millisecond))
	if !w.nextTimerDueSet || !w.nextTimerDue.Equal(base.Add(50*time.Millisecond)) {
		t.Fatalf("nextTimerDue = %v (set=%v), want +50ms", w.nextTimerDue, w.nextTimerDueSet)
	}

	// Unschedule earliest timer (t2); lower bound stays conservative (+50ms),
	// and a scan at +60ms fires nothing while tightening nextTimerDue to +100ms.
	w.unschedule(t2)
	if t2.scheduled {
		t.Fatal("unscheduled timer still marked scheduled")
	}
	w.fireTimers(base.Add(60 * time.Millisecond))
	if len(fired) != 0 {
		t.Fatalf("fired = %v at +60ms, want none", fired)
	}
	if !w.nextTimerDueSet || !w.nextTimerDue.Equal(base.Add(100*time.Millisecond)) {
		t.Fatalf("tightened nextTimerDue = %v (set=%v), want +100ms", w.nextTimerDue, w.nextTimerDueSet)
	}

	// Extending t1 past t3 keeps lower bound conservative until next scan tightens it.
	w.schedule(t1, base.Add(300*time.Millisecond))
	w.fireTimers(base.Add(150 * time.Millisecond))
	if len(fired) != 0 || !w.nextTimerDue.Equal(base.Add(200*time.Millisecond)) {
		t.Fatalf("after extension tighten: fired=%v next=%v, want [] +200ms", fired, w.nextTimerDue)
	}

	// Re-entrant schedule inside t3.fire must survive fireTimers cleanly.
	t4 := &clockTimer{fire: func() { fired = append(fired, "t4") }}
	t3.fire = func() {
		fired = append(fired, "t3")
		w.schedule(t4, base.Add(250*time.Millisecond))
	}
	w.fireTimers(base.Add(200 * time.Millisecond))
	if !slices.Equal(fired, []string{"t3"}) || !t4.scheduled || !w.nextTimerDue.Equal(base.Add(250*time.Millisecond)) {
		t.Fatalf("after reentrant schedule: fired=%v t4.scheduled=%v next=%v", fired, t4.scheduled, w.nextTimerDue)
	}

	// Fire remaining timers (t1 scheduled before t4, t4 due at 250ms, t1 due at 300ms).
	w.fireTimers(base.Add(300 * time.Millisecond))
	if !slices.Equal(fired, []string{"t3", "t1", "t4"}) {
		t.Fatalf("final fired order = %v, want [t3 t1 t4]", fired)
	}
	if len(w.timers) != 0 || w.nextTimerDueSet {
		t.Fatalf("after draining: timers=%d set=%v, want 0 false", len(w.timers), w.nextTimerDueSet)
	}
}

func BenchmarkDebouncedRearm(b *testing.B) {
	for _, n := range []int{1, 100, 1000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			src := State(0)
			others := make([]*StateValue[int], n-1)
			for i := range others {
				others[i] = State(0)
			}
			p := ProbeBuilder(func() Widget { return sized(0, 0) }, Sz(10, 10)).Setup(func() {
				for _, o := range others {
					_ = Debounced(o, time.Hour)
				}
				_ = Debounced(src, time.Hour)
			})
			defer p.Close()
			p.Advance(0)
			for _, o := range others {
				reactive.Set(o, 1)
			}
			p.Frame()
			reactive.Set(src, 1)
			p.Frame()
			rt := p.runtime()
			v := 2
			for b.Loop() {
				reactive.Set(src, v)
				v++
				rt.Flush()
			}
		})
	}
}

func BenchmarkWorldFireTimersIdle(b *testing.B) {
	for _, n := range []int{0, 1, 100, 1000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			w := &world{}
			base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
			for i := range n {
				w.schedule(&clockTimer{fire: func() {}}, base.Add(time.Duration(i+10)*time.Second))
			}
			now := base.Add(time.Second)
			for b.Loop() {
				w.fireTimers(now)
			}
		})
	}
}
