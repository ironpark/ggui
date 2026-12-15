package ggui_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/stateful"
)

type capabilityModel struct {
	count, edits, key, mounts int
	visible, open             bool
}

type capabilityHarness struct {
	p                          *ggui.Probe
	visible, open              *ggui.StateValue[bool]
	key, n                     *ggui.StateValue[int]
	store                      *ggui.Store[int]
	sum                        ggui.Source[int]
	effects, watches           [2]int
	mounts, cleanups, overlays int
	port                       ggui.Port
	disposed                   []ggui.Port
}

func newCapabilityHarness() *capabilityHarness {
	h := &capabilityHarness{visible: ggui.State(true), open: ggui.State(false), key: ggui.State(0), n: ggui.State(0), store: ggui.NewStore(0)}
	tag := ggui.NewEnvKey[int]("capability-offset")
	extra := ggui.Select(h.store, func(v *int) int { return *v })
	twice := ggui.Derived(func(r ggui.Read) int { return 2 * r.Get(h.n) })
	h.sum = ggui.Derived(func(r ggui.Read) int { return r.Get(twice) + r.Get(h.n) + r.Get(extra) })
	scoped := ggui.Derived(func(r ggui.Read) int { offset, _ := r.Env().Get(tag); return offset + r.Get(h.sum) })
	observer := func(i int) ggui.Widget {
		offset := (i + 1) * 1000
		return ggui.Provide(tag, offset, ggui.Component(func(b ggui.Build) ggui.Widget {
			h.effects[i], h.watches[i] = -1, -1
			b.Effect(func(r ggui.Read) ggui.Cleanup {
				h.effects[i] = r.Get(scoped)
				if want := offset + 3*r.Get(h.n) + r.Get(extra); h.effects[i] != want {
					panic(fmt.Sprintf("subtree %d saw %d want %d", i, h.effects[i], want))
				}
				return nil
			})
			b.Watch(scoped, func(_ ggui.UI, v int) ggui.Cleanup { h.watches[i] = v; return nil })
			return widget.EmptyBox().Size(20, 20)
		}))
	}
	root := ggui.If(h.visible, func() ggui.Widget {
		return ggui.Remount(h.key, func(b ggui.Build, k int) ggui.Widget {
			h.mounts++
			own := b.Port()
			h.port = own
			cleaned := false
			b.OnCleanup(func() {
				if cleaned {
					panic(fmt.Sprintf("key %d cleaned twice", k))
				}
				cleaned = true
				h.cleanups++
				h.disposed = append(h.disposed, own)
			})
			b.Present(h.open, ggui.NewOverlay(ggui.OverlaySpec{Layer: ggui.LayerNotice, Build: func(func()) ggui.Widget {
				return ggui.Component(func(b ggui.Build) ggui.Widget {
					h.overlays++
					b.OnCleanup(func() { h.overlays-- })
					return widget.EmptyBox().Size(10, 10)
				})
			}}))
			return widget.Row(observer(0), observer(1))
		})
	})
	h.p = ggui.NewProbe(root, ggui.Sz(160, 100))
	h.p.Frame()
	return h
}

func (h *capabilityHarness) checkDisposed() error {
	for _, old := range h.disposed {
		if old.Post(func(ggui.UI) { panic("disposed post ran") }) {
			return fmt.Errorf("disposed port accepted post")
		}
	}
	h.disposed = nil
	return nil
}

func (h *capabilityHarness) check(m capabilityModel) error {
	live, overlays := 0, 0
	if m.visible {
		live = 1
		if m.open {
			overlays = 1
		}
	}
	if h.mounts != m.mounts || h.cleanups != m.mounts-live || h.overlays != overlays {
		return fmt.Errorf("mounts/cleanups/overlays %d/%d/%d want %d/%d/%d", h.mounts, h.cleanups, h.overlays, m.mounts, m.mounts-live, overlays)
	}
	if h.p.Read(h.open) != m.open || h.p.Read(h.key) != m.key || h.p.Read(h.n) != m.count {
		return fmt.Errorf("bindings diverged from %+v", m)
	}
	want := 3*m.count + m.edits
	if got := h.p.Read(h.sum); got != want {
		return fmt.Errorf("sum=%d want %d", got, want)
	}
	expected := [2]int{1000 + want, 2000 + want}
	if m.visible && (h.effects != expected || h.watches != expected) {
		return fmt.Errorf("effects=%v watches=%v want %v", h.effects, h.watches, expected)
	}
	return h.checkDisposed()
}

// CloseSUT has no iteration TB. Turn assertion failures into shrinkable
// property failures without calling the outer testing.F inside a fuzz target.
type closeAssertions struct{ testing.TB }

func (closeAssertions) Helper()                           {}
func (closeAssertions) Fatalf(format string, args ...any) { panic(fmt.Sprintf(format, args...)) }

func (h *capabilityHarness) close() {
	h.p.AssertCleanClose(closeAssertions{})
	if h.mounts != h.cleanups || h.overlays != 0 {
		panic("mount or overlay survived close")
	}
	if err := h.checkDisposed(); err != nil {
		panic(err)
	}
}

type capabilityAction struct {
	stateful.AlwaysPre[capabilityModel]
	kind  string
	delta int
}

func (a capabilityAction) String() string { return fmt.Sprintf("%s(%d)", a.kind, a.delta) }
func (a capabilityAction) Invoke(h *capabilityHarness) stateful.Observation[capabilityModel] {
	p, d := h.p, a.delta
	var before int
	var accepted bool
	switch a.kind {
	case "set":
		p.Set(h.n, d)
	case "add":
		p.Update(h.n, func(v int) int { return v + d })
	case "edit":
		p.Do(func(u ggui.UI) {
			before = u.Peek(h.n)
			u.Set(h.n, d)
			u.Update(h.n, func(v int) int { return v + 1 })
			u.Edit(h.store, func(v *int) { *v += d })
		})
	case "post":
		p.Do(func(u ggui.UI) { u.Post(ggui.AddBy(h.n, d)) })
	case "port":
		accepted = h.port.Post(ggui.AddBy(h.n, d))
	case "remount":
		p.Update(h.key, func(k int) int { return k + 1 })
	case "toggle":
		p.Set(h.visible, !p.Read(h.visible))
	case "present":
		p.Set(h.open, !p.Read(h.open))
	case "notice":
		p.Do(func(u ggui.UI) {
			u.Present(ggui.NewOverlay(ggui.OverlaySpec{Layer: ggui.LayerNotice, Duration: 20 * time.Millisecond, Build: func(func()) ggui.Widget { return widget.EmptyBox().Size(10, 10) }}))
		})
	case "advance":
		p.Advance(time.Duration(d) * time.Millisecond)
	case "frame":
		p.Frame()
	}
	p.Frame()
	return stateful.Observe(a.kind, func(m *capabilityModel) error {
		switch a.kind {
		case "set":
			m.count = d
		case "add", "post":
			m.count += d
		case "edit":
			if before != m.count {
				return fmt.Errorf("snapshot=%d want %d", before, m.count)
			}
			m.count = d + 1
			m.edits += d
		case "port":
			if accepted != m.visible {
				return fmt.Errorf("port accepted=%v visible=%v", accepted, m.visible)
			}
			if accepted {
				m.count += d
			}
		case "remount":
			m.key++
			if m.visible {
				m.mounts++
			}
		case "toggle":
			m.visible = !m.visible
			if m.visible {
				m.mounts++
			}
		case "present":
			m.open = !m.open
		}
		return nil
	})
}

func capabilityLifecycleConfig() stateful.Config[*capabilityHarness, capabilityModel] {
	cfg := stateful.Config[*capabilityHarness, capabilityModel]{
		MaxSteps:       32,
		NewSUT:         newCapabilityHarness,
		CloseSUT:       (*capabilityHarness).close,
		NewModel:       func() capabilityModel { return capabilityModel{visible: true, mounts: 1} },
		CheckInvariant: (*capabilityHarness).check,
	}
	for _, kind := range []string{"set", "add", "edit", "post", "port", "remount", "toggle", "present", "notice", "advance", "frame"} {
		action := gen.Const(capabilityAction{kind: kind})
		switch kind {
		case "set", "add", "edit", "post", "port", "advance":
			action = gen.IntRange(1, 24).Map(func(d int) capabilityAction { return capabilityAction{kind: kind, delta: d} })
		}
		cfg.Actions = append(cfg.Actions, stateful.StaticSpec[*capabilityHarness, capabilityModel](kind, 1, action))
	}
	return cfg
}

func TestCapabilityLifecycleStateful(t *testing.T) {
	stateful.Run(t, capabilityLifecycleConfig(), homun.WithChecks(40))
}

func FuzzCapabilityLifecycle(f *testing.F) {
	homun.Fuzz(f, stateful.Property(capabilityLifecycleConfig()))
}
