package main

import (
	"errors"
	"testing"
	"time"

	"github.com/ironpark/ggui"
)

// TestSettings edits through the lenses, saves through a worker and waits
// for the posted result to land on the probe's frame.
func TestSettings(t *testing.T) {
	t.Parallel()
	var stored Profile
	fail := false
	m := newModel(func(p Profile) error {
		if fail {
			return errors.New("offline")
		}
		stored = p
		return nil
	})
	var p *ggui.Probe
	p = ggui.ProbeBuilder(func() ggui.Widget { return m.build(p.Post) }, ggui.Sz(520, 480))
	defer p.Close()
	p.Frame()

	p.Tap("Email me about activity")
	draft := p.Read(m.Draft)
	if draft.Notify {
		t.Fatal("switch did not write through the lens")
	}
	if p.Read(m.Saved).Notify != true {
		t.Fatal("saved copy changed before saving")
	}
	p.Tap("Save")
	saved(t, p, m.Saving)
	if stored != draft || p.Read(m.Saved) != draft {
		t.Fatalf("persisted %+v, saved %+v, want %+v", stored, p.Read(m.Saved), draft)
	}

	p.Set(m.Draft, Profile{Name: "Ada", Email: "not-an-address"})
	before := p.Read(m.Saved)
	// Save is disabled while the address is invalid: a disabled button
	// takes no input, so it has no region for Tap to find.
	if _, ok := p.Find("Save"); ok {
		p.Tap("Save")
	}
	m.save(p.Post) // the shortcut path checks the same validation
	p.Frame()
	if p.Read(m.Saving) || p.Read(m.Saved) != before {
		t.Fatal("an invalid draft was saved")
	}
	p.Tap("Reset")
	if p.Read(m.Draft) != before {
		t.Fatal("reset did not restore the saved copy")
	}

	fail = true
	p.Set(m.Draft, Profile{Name: "Grace", Email: "grace@example.com"})
	p.Tap("Save")
	saved(t, p, m.Saving)
	if p.Read(m.Status) != "Could not save: offline" {
		t.Fatalf("status = %q after a failed save", p.Read(m.Status))
	}
}

// saved waits for the worker's result, which lands in a frame.
func saved(t *testing.T, p *ggui.Probe, saving ggui.Readable[bool]) {
	t.Helper()
	if !p.WaitFor(func() bool { return !p.Read(saving) }, 2*time.Second) {
		t.Fatal("timed out waiting for the worker")
	}
}
