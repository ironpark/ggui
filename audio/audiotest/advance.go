// Package audiotest synchronizes ggui.Probe's virtual clock with ggautest.World
// for deterministic, hardware-free audio UI tests.
package audiotest

import (
	"time"

	"github.com/ggstaxx/ggau/ggautest"
	"github.com/ironpark/ggui"
)

const defaultStep = 20 * time.Millisecond

// Advance moves both w (audio virtual clock) and p (UI probe virtual clock)
// forward by d in 20 ms steps, running Probe frames between steps so posted
// ggau events, paced controllers, waveforms, and meters stay synchronized
// deterministically.
func Advance(p *ggui.Probe, w *ggautest.World, d time.Duration) {
	AdvanceStep(p, w, d, defaultStep)
}

// AdvanceStep advances w and p together by d in increments of at most step.
// If step <= 0, 20 ms is used. If d <= 0, one Probe frame is run to flush
// pending posted work.
func AdvanceStep(p *ggui.Probe, w *ggautest.World, d, step time.Duration) {
	if step <= 0 {
		step = defaultStep
	}
	if d <= 0 {
		if p != nil {
			p.Frame()
		}
		return
	}
	for rem := d; rem > 0; {
		dt := min(rem, step)
		if w != nil {
			w.Advance(dt)
		}
		if p != nil {
			p.Advance(dt)
			// Drain any Port.Post queued by ggau callbacks or paced paint ticks.
			p.Frame()
		}
		rem -= dt
	}
}
