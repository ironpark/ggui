package ggui

import (
	"github.com/ironpark/ggui/internal/reactive"
	"testing"
)

// Regression tests for #48: an overlay presented from Probe.Do must be laid
// out under the surface Env (the root's providers applied), as one presented
// from Port.Post or a tap is, and not pinned to the probe's base Env.

var probeDoEnvKey = NewEnvKey[string]("test.probeDoEnv")

// envRecorder returns an overlay whose body records the probeDoEnvKey value
// of the Env it is laid out under into *got ("<unset>" when absent).
func envRecorder(got *string) Overlay {
	return NewOverlay(OverlaySpec{Layer: LayerNotice, Build: func(func()) Widget {
		return Leaf(func(lc *Layout, _ Constraints) Size {
			v, ok := lc.Env().Get(probeDoEnvKey)
			if !ok {
				v = "<unset>"
			}
			*got = v
			return Sz(10, 10)
		}, nil)
	}})
}

func TestProbeDoPresentInheritsRootProvide(t *testing.T) {
	t.Parallel()
	var got string
	o := envRecorder(&got)
	present := func(u UI) { u.Present(o) }

	cases := []struct {
		name string
		show func(p *Probe)
	}{
		{"Port.Post", func(p *Probe) { p.Port().Post(present) }},
		{"RunAction", func(p *Probe) { p.Do(func(UI) { RunAction(present) }) }},
		{"Probe.Do", func(p *Probe) { p.Do(present) }},
	}
	for _, tc := range cases {
		got = ""
		p := NewProbe(Provide(probeDoEnvKey, "root", sized(100, 100)), Sz(300, 200))
		p.Frame()
		tc.show(p)
		p.Frame()
		p.Frame()
		if got != "root" {
			t.Errorf("%s: overlay Env value = %q, want %q (the root's Provide)", tc.name, got, "root")
		}
		p.Close()
	}
}

func TestProbeDoPresentBeforeFirstFrameInheritsRootProvide(t *testing.T) {
	t.Parallel()
	var got string
	p := NewProbe(Provide(probeDoEnvKey, "root", sized(100, 100)), Sz(300, 200))
	defer p.Close()
	// No frame has laid the root out yet, so there is no surface Env to pin.
	p.Do(func(u UI) { u.Present(envRecorder(&got)) })
	p.Frame()
	p.Frame()
	if got != "root" {
		t.Fatalf("overlay Env value = %q, want %q once the root is laid out", got, "root")
	}
}

func TestProbeDoPresentFollowsReactiveRootProvide(t *testing.T) {
	t.Parallel()
	var got string
	mode := State("dark")
	root := WithEnv(func(e Env) Env {
		return e.With(probeDoEnvKey, reactive.Get(mode))
	}, sized(100, 100))
	p := NewProbe(root, Sz(300, 200))
	defer p.Close()
	p.Frame()
	p.Do(func(u UI) { u.Present(envRecorder(&got)) })
	p.Frame()
	if got != "dark" {
		t.Fatalf("overlay Env value = %q, want %q", got, "dark")
	}
	p.Set(mode, "light")
	p.Frame()
	p.Frame()
	if got != "light" {
		t.Fatalf("after the root provider changed, overlay Env value = %q, want %q", got, "light")
	}
}

func TestInvokeActionPresentKeepsSubtreeEnv(t *testing.T) {
	t.Parallel()
	var inner Env
	leaf := Leaf(func(lc *Layout, _ Constraints) Size {
		inner = lc.Env()
		return Sz(10, 10)
	}, nil)
	// A non-transparent widget between the two providers keeps the inner one
	// out of the surface Env (rootProvidedEnv follows only a chain of wrappers).
	p := NewProbe(Provide(probeDoEnvKey, "root", sizedWrap(Provide(probeDoEnvKey, "inner", leaf), Sz(100, 100))), Sz(300, 200))
	defer p.Close()
	p.Frame()
	if v, _ := inner.Get(probeDoEnvKey); v != "inner" {
		t.Fatalf("leaf Env value = %q, want %q", v, "inner")
	}

	var fromSubtree, fromDo string
	p.Do(func(UI) {
		InvokeAction(inner, func(u UI) { u.Present(envRecorder(&fromSubtree)) })
	})
	p.Do(func(u UI) { u.Present(envRecorder(&fromDo)) })
	p.Frame()
	p.Frame()
	if fromSubtree != "inner" {
		t.Errorf("InvokeAction overlay Env value = %q, want the subtree's %q", fromSubtree, "inner")
	}
	if fromDo != "root" {
		t.Errorf("Probe.Do overlay Env value = %q, want the root's %q", fromDo, "root")
	}
}

func TestProbeDoReadsResolveAgainstProbeEnv(t *testing.T) {
	t.Parallel()
	p := NewProbe(Provide(probeDoEnvKey, "root", sized(100, 100)), Sz(300, 200))
	defer p.Close()
	p.SetEnv(p.Env().With(probeDoEnvKey, "base"))
	p.Frame()

	envValue := Bind(func(r Read) string {
		v, _ := r.Env().Get(probeDoEnvKey)
		return v
	}, func(UI, string) {})

	if v := p.Read(envValue); v != "base" {
		t.Errorf("Probe.Read Env value = %q, want the probe's %q", v, "base")
	}
	var peeked string
	p.Do(func(u UI) { peeked = u.Peek(envValue) })
	if peeked != "base" {
		t.Errorf("UI.Peek in Probe.Do Env value = %q, want the probe's %q", peeked, "base")
	}

	n := State(1)
	p.Set(n, 2)
	p.Update(n, func(v int) int { return v + 1 })
	if v := p.Read(n); v != 3 {
		t.Errorf("Probe.Read after Set/Update = %d, want 3", v)
	}
}
