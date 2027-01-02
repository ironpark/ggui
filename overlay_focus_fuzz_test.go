package ggui

import (
	"fmt"
	"image/color"
	"testing"
	"time"

	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/stateful"
)

type fuzzFocusable struct {
	size     Size
	focused  bool
	pressed  bool
	pressCnt int
	relCnt   int
}

type fuzzFocusableNode struct {
	state *fuzzFocusable
}

func (n *fuzzFocusableNode) Layout(lc *Layout, c Constraints) Size {
	lc.Present()
	return c.Constrain(n.state.size)
}
func (n *fuzzFocusableNode) Paint(*Paint) {}

func newFuzzFocusable(state *fuzzFocusable) Widget {
	return Custom(func(m *Mount) *fuzzFocusableNode {
		m.Handle(Handlers{
			Focus: func(focused bool) { state.focused = focused },
			Key:   func(UI, KeyEvent) bool { return false },
			Pointer: func(_ UI, e PointerEvent) bool {
				switch e.Kind {
				case PointerDown:
					state.pressed = true
					state.pressCnt++
					return true
				case PointerUp, PointerCancel:
					if state.pressed {
						state.pressed = false
						state.relCnt++
					}
					return true
				}
				return false
			},
		})
		return &fuzzFocusableNode{state: state}
	})
}

var trapLayers = [...]OverlayLayer{LayerPopover, LayerSheet, LayerModal, LayerNotice, LayerInspector}

type trapSUT struct {
	p       *Probe
	port    Port
	open    [5]*StateValue[bool]
	buttons [6]fuzzFocusable // background, then ascending layer order
}

func newTrapSUT() *trapSUT {
	s := new(trapSUT)
	s.buttons[0].size = Sz(200, 200)
	for i := range trapLayers {
		s.open[i] = State(false)
		s.buttons[i+1].size = Sz(80, 40)
	}
	s.p = ProbeBuilder(func() Widget {
		return Component(func(b Build) Widget {
			s.port = b.Port()
			for i, layer := range trapLayers {
				b.Present(s.open[i], NewOverlay(OverlaySpec{
					Layer: layer, Modal: true, TrapFocus: true, Scrim: color.NRGBA{A: 80},
					DismissOnEsc: true, DismissOnScrim: layer != LayerModal,
					Build: func(func()) Widget { return newFuzzFocusable(&s.buttons[i+1]) },
				}))
			}
			return newFuzzFocusable(&s.buttons[0])
		})
	}, Sz(200, 200))
	s.p.Advance(0)
	return s
}

type trapModel struct {
	open      [5]bool
	presses   [6]int
	capture   string
	now       time.Duration
	deadlines []time.Duration
}

func (m trapModel) top() int {
	for i := len(m.open) - 1; i >= 0; i-- {
		if m.open[i] {
			return i + 1
		}
	}
	return 0
}

type trapAction string

func (a trapAction) String() string     { return string(a) }
func (a trapAction) Pre(trapModel) bool { return true }

var toggleTraps = [...]trapAction{"Popover", "Sheet", "Modal", "NoticeTrap", "Inspector"}

func (a trapAction) Invoke(s *trapSUT) stateful.Observation[trapModel] {
	p := s.p
	outside := Pt(180, 180)
	const ttl = 200 * time.Millisecond
	var dt time.Duration
	switch a {
	case "BeginBgPress":
		p.Press(outside)
	case "OpenModal":
		p.Set(s.open[2], true)
	case "ReleaseBgPress":
		p.Release(outside)
	case "Click":
		p.Click(outside)
	case "Inside":
		p.Click(Pt(100, 100))
	case "Esc":
		p.Key("escape")
	case "Notice":
		s.port.Post(func(u UI) {
			u.Present(NewOverlay(OverlaySpec{Layer: LayerNotice, Duration: ttl, Build: func(func()) Widget { return Empty() }}))
		})
	case "Tick":
		dt = 100 * time.Millisecond
	case "Jump":
		dt = time.Hour
	default:
		for i, name := range toggleTraps {
			if a == name {
				p.Set(s.open[i], !p.Read(s.open[i]))
			}
		}
	}
	p.Advance(dt)
	return stateful.Observe(a.String(), func(m *trapModel) error {
		top := m.top()
		m.capture = ""
		switch a {
		case "BeginBgPress":
			m.presses[0]++
			m.capture = "OpenModal"
		case "OpenModal":
			m.open[2] = true
			m.capture = "ReleaseBgPress"
		case "ReleaseBgPress":
			m.capture = "Click"
		case "Inside":
			m.presses[top]++
		case "Click", "Esc":
			if top == 0 {
				if a == "Click" {
					m.presses[0]++
				}
			} else if a == "Esc" || trapLayers[top-1] != LayerModal {
				m.open[top-1] = false
			}
		case "Notice":
			m.deadlines = append(m.deadlines, m.now+ttl)
		case "Tick", "Jump":
			m.now += dt
			for len(m.deadlines) > 0 && m.deadlines[0] <= m.now {
				m.deadlines = m.deadlines[1:]
			}
		default:
			for i, name := range toggleTraps {
				if a == name {
					m.open[i] = !m.open[i]
				}
			}
		}
		return nil
	})
}

func checkTraps(s *trapSUT, m trapModel) error {
	for i, b := range s.open {
		if s.p.Read(b) != m.open[i] {
			return fmt.Errorf("layer %v open state differs, want %v", trapLayers[i], m.open[i])
		}
	}

	if m.capture == "ReleaseBgPress" && !s.buttons[3].focused {
		return fmt.Errorf("modal failed to take focus during capture")
	}
	for i, b := range s.buttons {
		if top := m.top(); top != 0 && b.focused && i != top {
			return fmt.Errorf("focus on button %d = %v, top %d", i, b.focused, top)
		}
		pending := i == 0 && (m.capture == "OpenModal" || m.capture == "ReleaseBgPress")
		releases := m.presses[i]
		if pending {
			releases--
		}
		if b.pressCnt != m.presses[i] || b.relCnt != releases || b.pressed != pending {
			return fmt.Errorf("button %d %+v, want %d downs %d ups", i, b, m.presses[i], releases)
		}
	}
	n := 0
	for _, e := range s.p.overlays.entries {
		if e.spec.Layer == LayerNotice && e.spec.Duration > 0 {
			n++
		}
	}
	if n != len(m.deadlines) {
		return fmt.Errorf("%d notices at %v, deadlines %v", n, m.now, m.deadlines)
	}
	return nil
}

func trapConfig(t testing.TB) stateful.Config[*trapSUT, trapModel] {
	return stateful.Config[*trapSUT, trapModel]{
		MaxSteps:       24,
		NewSUT:         newTrapSUT,
		NewModel:       func() trapModel { return trapModel{} },
		CloseSUT:       func(s *trapSUT) { s.p.AssertCleanClose(t) },
		CheckInvariant: checkTraps,
		AfterStep: func(t *homun.T, _ *trapSUT, m trapModel) {
			open := 0
			for _, active := range m.open {
				if active {
					open++
				}
			}
			t.TargetNamed("open_layers", float64(open))
			t.TargetNamed("notices", float64(len(m.deadlines)))
		},
		Actions: []stateful.ActionSpec[*trapSUT, trapModel]{
			stateful.Spec[*trapSUT, trapModel]("Input", 1, func(m trapModel) homun.Gen[trapAction] {
				if m.capture != "" {
					return gen.Const(trapAction(m.capture))
				}
				choices := append(toggleTraps[:], "Inside", "Click", "Esc", "Esc", "Notice", "Notice", "Tick", "Jump")
				if m.top() == 0 {
					choices = append(choices, "BeginBgPress", "BeginBgPress", "BeginBgPress")
				}
				return gen.OneOf(choices...)
			}),
		},
	}
}

func TestInputOcclusionAndFocusTrapStateful(t *testing.T) {
	stateful.Run(t, trapConfig(t), homun.WithChecks(50))
}

func FuzzInputOcclusionAndFocusTrap(f *testing.F) {
	// Seed all layers, then dismiss from the top. A forced capture step only
	// needs the continue bit, since it has no choice of action.
	f.Add([]byte{1, 0, 1, 1, 1, 2, 1, 3, 1, 4, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7})
	f.Add([]byte{1, 13, 1, 1, 1})
	f.Add([]byte{1, 9, 1, 11, 1, 9, 1, 11, 1, 11})
	// testing.F.Helper cannot run inside a fuzz target. Let Homun catch
	// assertion panics during cleanup and shrink the responsible sequence.
	cfg := trapConfig(&captureTB{TB: f})
	homun.Fuzz(f, stateful.Property(cfg))
}
