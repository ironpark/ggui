package audio

import (
	"context"
	"sync"

	"github.com/ggstaxx/ggau"
	"github.com/ggstaxx/ggau/peaks"
	"github.com/ironpark/ggui"
)

// PeaksLoader builds a *peaks.Peaks from a ggau.Source in the background and
// exposes completion status as reactive signals. The Peaks value returned by
// Peaks() is safe to pass to Waveform immediately while it is still building.
type PeaksLoader struct {
	job  *peaks.Job
	done *ggui.StateValue[bool]
	err  *ggui.StateValue[error]

	cancelOnce sync.Once
	cancelFn   func()
}

// BuildPeaks starts a background peaks.Build job owned by b. Unmounting b
// cancels the build automatically.
func BuildPeaks(b ggui.Build, src ggau.Source, cfg peaks.Config) *PeaksLoader {
	ctx, cancel := context.WithCancel(context.Background())
	job := peaks.Build(ctx, src, cfg)
	port := b.Port()

	pl := &PeaksLoader{
		job:      job,
		done:     ggui.State(false),
		err:      ggui.State[error](nil).WithEqual(errorEqual),
		cancelFn: func() { cancel(); job.Cancel() },
	}

	stopWatch := make(chan struct{})
	b.OnCleanup(func() {
		pl.Cancel()
		close(stopWatch)
	})

	go func() {
		select {
		case <-job.Done():
			err := job.Err()
			port.Post(func(u ggui.UI) {
				u.Set(pl.done, true)
				if err != nil {
					u.Set(pl.err, err)
				}
			})
		case <-stopWatch:
		}
	}()

	return pl
}

// Peaks returns the growing *peaks.Peaks overview. It can be passed directly
// to Waveform before Done() becomes true.
func (p *PeaksLoader) Peaks() *peaks.Peaks { return p.job.Peaks() }

// Done reports whether the background peaks build has finished.
func (p *PeaksLoader) Done() ggui.Source[bool] { return p.done }

// Err returns the build error once finished, if any.
func (p *PeaksLoader) Err() ggui.Source[error] { return p.err }

// Progress returns the current frame count and total frame count from the
// underlying peaks.Job.
func (p *PeaksLoader) Progress() (frames, total int64, known bool) {
	return p.job.Progress()
}

// Cancel stops the background build if it is still running.
func (p *PeaksLoader) Cancel() {
	p.cancelOnce.Do(func() {
		if p.cancelFn != nil {
			p.cancelFn()
		}
	})
}
