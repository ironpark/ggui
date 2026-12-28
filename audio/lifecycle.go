package audio

import (
	"context"
	"sync"

	"github.com/ggstaxx/ggau"
	"github.com/ironpark/ggui"
)

type asyncClaim[T any] struct {
	mu        sync.Mutex
	val       T
	hasVal    bool
	aborted   bool
	delivered bool
}

func (c *asyncClaim[T]) closeIfUnclaimed(closeOut func(T)) {
	c.mu.Lock()
	c.aborted = true
	var leak T
	doClose := c.hasVal && !c.delivered
	if doClose {
		leak = c.val
		c.hasVal = false
		var zero T
		c.val = zero
	}
	c.mu.Unlock()
	if doClose && closeOut != nil {
		go closeOut(leak)
	}
}

// OpenAsync runs open on a background goroutine through UI.Async and delivers
// the opened resource to done on the UI thread.
//
// Unlike raw UI.Async, if the owning mount unmounts or the returned Cleanup
// runs after open succeeded but before done executes (or after ctx is
// cancelled), OpenAsync guarantees closeOut is called off the UI thread so
// hardware streams such as *ggau.Session or *ggau.Recorder never leak.
func OpenAsync[In, Out any](
	u ggui.UI,
	in In,
	open func(context.Context, In) (Out, error),
	closeOut func(Out),
	done func(ggui.UI, Out, error),
) ggui.Cleanup {
	if open == nil {
		panic("audio: OpenAsync requires a non-nil open function")
	}
	claim := &asyncClaim[Out]{}
	doneCh := make(chan struct{})
	var finishOnce sync.Once
	finish := func() { finishOnce.Do(func() { close(doneCh) }) }

	stopWatch := u.Async(struct{}{}, func(wctx context.Context, _ struct{}) (struct{}, error) {
		select {
		case <-doneCh:
		case <-wctx.Done():
			claim.closeIfUnclaimed(closeOut)
		}
		return struct{}{}, nil
	}, nil)

	stopOpen := u.Async(in, func(ctx context.Context, arg In) (Out, error) {
		out, err := open(ctx, arg)
		if err != nil {
			finish()
			var zero Out
			return zero, err
		}
		claim.mu.Lock()
		if claim.aborted || ctx.Err() != nil {
			claim.aborted = true
			claim.mu.Unlock()
			finish()
			if closeOut != nil {
				closeOut(out)
			}
			var zero Out
			return zero, context.Canceled
		}
		claim.val = out
		claim.hasVal = true
		claim.mu.Unlock()
		return out, nil
	}, func(u ggui.UI, out Out, err error) {
		finish()
		stopWatch()
		if err != nil {
			if done != nil {
				var zero Out
				done(u, zero, err)
			}
			return
		}
		claim.mu.Lock()
		if !claim.hasVal || claim.aborted {
			claim.mu.Unlock()
			return
		}
		claim.hasVal = false
		claim.delivered = true
		var zero Out
		claim.val = zero
		claim.mu.Unlock()
		if done == nil {
			if closeOut != nil {
				go closeOut(out)
			}
			return
		}
		done(u, out, nil)
	})

	return func() {
		claim.closeIfUnclaimed(closeOut)
		stopOpen()
		stopWatch()
		finish()
	}
}

// OpenSession opens a duplex call session off the UI thread via UI.Async and
// delivers the session to done. If the owning mount unmounts or the returned
// Cleanup runs just as OpenSession finishes, the session is closed off the UI
// thread automatically.
func OpenSession(
	u ggui.UI,
	eng *ggau.Engine,
	cfg ggau.SessionConfig,
	done func(ggui.UI, *ggau.Session, error),
) ggui.Cleanup {
	if eng == nil {
		panic("audio: OpenSession requires a non-nil *ggau.Engine")
	}
	return OpenAsync(
		u,
		cfg,
		func(ctx context.Context, c ggau.SessionConfig) (*ggau.Session, error) {
			return eng.OpenSession(ctx, c)
		},
		func(s *ggau.Session) {
			if s != nil {
				_ = s.Close()
			}
		},
		done,
	)
}

// StartRecording opens a microphone recorder off the UI thread via UI.Async
// and delivers the recorder to done. If the owning mount unmounts or the
// returned Cleanup runs just as Record succeeds, the recorder is closed off
// the UI thread automatically.
func StartRecording(
	u ggui.UI,
	eng *ggau.Engine,
	sink ggau.Sink,
	cfg ggau.RecordConfig,
	done func(ggui.UI, *ggau.Recorder, error),
) ggui.Cleanup {
	if eng == nil {
		panic("audio: StartRecording requires a non-nil *ggau.Engine")
	}
	if sink == nil {
		panic("audio: StartRecording requires a non-nil ggau.Sink")
	}
	type req struct {
		sink ggau.Sink
		cfg  ggau.RecordConfig
	}
	return OpenAsync(
		u,
		req{sink: sink, cfg: cfg},
		func(ctx context.Context, r req) (*ggau.Recorder, error) {
			return eng.Record(ctx, r.sink, r.cfg)
		},
		func(r *ggau.Recorder) {
			if r != nil {
				_ = r.Close()
			}
		},
		done,
	)
}

// StartSessionRecording opens a recorder attached to an open *ggau.Session off
// the UI thread via UI.Async, closing the recorder if the owning mount unmounts
// before delivery.
func StartSessionRecording(
	u ggui.UI,
	sess *ggau.Session,
	sink ggau.Sink,
	done func(ggui.UI, *ggau.Recorder, error),
) ggui.Cleanup {
	if sess == nil {
		panic("audio: StartSessionRecording requires a non-nil *ggau.Session")
	}
	if sink == nil {
		panic("audio: StartSessionRecording requires a non-nil ggau.Sink")
	}
	return OpenAsync(
		u,
		sink,
		func(ctx context.Context, s ggau.Sink) (*ggau.Recorder, error) {
			return sess.Record(ctx, s)
		},
		func(r *ggau.Recorder) {
			if r != nil {
				_ = r.Close()
			}
		},
		done,
	)
}
