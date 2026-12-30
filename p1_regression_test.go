package ggui

import (
	"testing"
)

func TestShortcutRemoveCompactsAndAutoCleans(t *testing.T) {
	t.Parallel()
	p := ProbeBuilder(func() Widget { return sized(10, 10) }, Sz(10, 10))
	defer p.Close()

	// Repeated add + Remove must compact in.chords without waiting for a keypress.
	for range 32 {
		h := p.Shortcut("cmd+k", func() {})
		h.Remove()
		if h.fn != nil {
			t.Fatal("ShortcutHandle.Remove retained callback closure")
		}
	}
	if n := len(p.input.chords); n != 0 {
		t.Fatalf("len(p.input.chords) = %d after Remove, want 0", n)
	}

	// Registering a shortcut inside a reactive owner must auto-remove on dispose.
	fired := 0
	dispose := p.rt.Root(func() {
		p.Shortcut("cmd+j", func() { fired++ })
	})
	if n := len(p.input.chords); n != 1 {
		t.Fatalf("len(p.input.chords) = %d before dispose, want 1", n)
	}
	p.Key("cmd+j")
	if fired != 1 {
		t.Fatalf("fired = %d before dispose, want 1", fired)
	}
	dispose()
	if n := len(p.input.chords); n != 0 {
		t.Fatalf("len(p.input.chords) = %d after owner dispose, want 0", n)
	}
	p.Key("cmd+j")
	if fired != 1 {
		t.Fatalf("fired = %d after owner dispose, want 1", fired)
	}
}

func TestDerivedHostClearsGotEnv(t *testing.T) {
	t.Parallel()
	key := NewEnvKey[int]("derived-gotenv-test")
	h := &derivedHost[int]{
		fn: func(r Read) int {
			v, _ := r.Env().Get(key)
			return v + 1
		},
	}
	p := ProbeBuilder(func() Widget {
		return Provide(key, 41, FromFuncs(func(c Constraints, env Env) Size {
			if got := h.computePrimary(); got != 42 {
				t.Errorf("derived value = %d, want 42", got)
			}
			return Sz(10, 10)
		}, func(*Canvas, Rect) {}))
	}, Sz(20, 20))
	defer p.Close()
	p.Frame()

	if h.gotEnv.vals != nil || h.gotEnv.w != nil || h.gotEnv.rev != 0 {
		t.Fatalf("derivedHost.gotEnv retained Env after computePrimary: %+v", h.gotEnv)
	}
}
