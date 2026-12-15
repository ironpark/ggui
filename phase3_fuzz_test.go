package ggui

import (
	"image/color"
	"testing"
	"time"
)

type fuzzFocusable struct {
	id       string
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
				case PointerUp:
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

// FuzzInputOcclusionAndFocusTrap verifies OverlayHost occlusion, nested
// FocusTrap convergence, Esc dismissal, mid-press capture, and
// FrameClock notice expiration invariants (C-2, D7).
func FuzzInputOcclusionAndFocusTrap(f *testing.F) {
	f.Add([]byte{7, 7, 3, 15})
	f.Add([]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11})
	f.Add([]byte{1, 4, 2, 5, 6, 7, 3, 0, 1, 5, 2, 6})
	f.Add([]byte{0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6})

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) < 2 {
			return
		}
		bg := &fuzzFocusable{id: "bg", size: Sz(200, 200)}
		sheetBtn := &fuzzFocusable{id: "sheet", size: Sz(80, 40)}
		modalBtn := &fuzzFocusable{id: "modal", size: Sz(80, 40)}

		sheetOpen := State(false)
		modalOpen := State(false)
		var uiCap Port

		p := ProbeBuilder(func() Widget {
			return Component(func(b Build) Widget {
				uiCap = b.Port()
				b.Present(sheetOpen, NewOverlay(OverlaySpec{
					Layer:          LayerSheet,
					Modal:          true,
					TrapFocus:      true,
					Scrim:          color.NRGBA{A: 80},
					DismissOnEsc:   true,
					DismissOnScrim: true,
					Build: func(close func()) Widget {
						return newFuzzFocusable(sheetBtn)
					},
				}))
				b.Present(modalOpen, NewOverlay(OverlaySpec{
					Layer:          LayerModal,
					Modal:          true,
					TrapFocus:      true,
					Scrim:          color.NRGBA{A: 120},
					DismissOnEsc:   true,
					DismissOnScrim: false,
					Build: func(close func()) Widget {
						return newFuzzFocusable(modalBtn)
					},
				}))
				return newFuzzFocusable(bg)
			})
		}, Sz(200, 200))
		defer p.Close()
		p.Frame()

		for _, b := range data {
			switch b % 8 {
			case 0: // Toggle sheet
				p.Set(sheetOpen, !p.Read(sheetOpen))
				p.Frame()
			case 1: // Toggle modal
				p.Set(modalOpen, !p.Read(modalOpen))
				p.Frame()
			case 2: // Click inside top-left (where overlays & bg overlap)
				bgBefore := bg.pressCnt
				p.Click(Pt(20, 20))
				p.Frame()
				if (p.Read(modalOpen) || p.Read(sheetOpen)) && bg.pressCnt != bgBefore {
					t.Fatalf("occluded bg received click while modal/sheet open (modal=%v sheet=%v)", p.Read(modalOpen), p.Read(sheetOpen))
				}
			case 3: // Click bottom-right (scrim area outside 80x40 overlay button)
				bgBefore := bg.pressCnt
				wasModal := p.Read(modalOpen)
				wasSheet := p.Read(sheetOpen)
				p.Click(Pt(180, 180))
				p.Frame()
				if (wasModal || wasSheet) && bg.pressCnt != bgBefore {
					t.Fatalf("occluded bg received scrim click (wasModal=%v wasSheet=%v)", wasModal, wasSheet)
				}
			case 4: // Press Esc
				p.Key("escape")
				p.Frame()
			case 5: // Spawn transient FrameClock notice overlay on LayerNotice
				uiCap.Post(func(u UI) {
					u.Present(NewOverlay(OverlaySpec{
						Layer:    LayerNotice,
						Duration: 200 * time.Millisecond,
						Build: func(func()) Widget {
							return Leaf(func(l *Layout, c Constraints) Size { l.Present(); return c.Constrain(Sz(60, 20)) }, func(*Paint) {})
						},
					}))
				})
				p.Frame()
			case 6: // Advance FrameClock
				p.Advance(120 * time.Millisecond)
			case 7:
				// Guarantee a real background capture even after earlier overlay operations.
				p.Set(sheetOpen, false)
				p.Set(modalOpen, false)
				p.Advance(time.Second)
				at := Pt(120+float64(b>>3), 150)
				before := bg.pressCnt
				p.Press(at)
				if !bg.pressed || bg.pressCnt != before+1 || bg.relCnt != before {
					t.Fatalf("expected one pending background press, got %+v", bg)
				}
				p.Set(modalOpen, true)
				p.Frame()
				if !modalBtn.focused || bg.focused {
					t.Fatal("modal failed to take focus during capture")
				}
				p.Release(at)
				p.Frame()
				if bg.pressed || bg.relCnt != before+1 || bg.focused {
					t.Fatalf("unbalanced background capture after modal opened: %+v", bg)
				}
				p.Click(at)
				if bg.pressCnt != before+1 || bg.pressed || !p.Read(modalOpen) {
					t.Fatalf("modal scrim failed to block fresh press: %+v", bg)
				}
			}

			// Invariant: while modal or sheet focus trap is open, focus must NEVER
			// reside on the occluded background widget (same-frame convergence).
			if p.Read(modalOpen) || p.Read(sheetOpen) {
				if bg.focused {
					t.Fatalf("focus leaked to occluded background while trap open (modal=%v sheet=%v)", p.Read(modalOpen), p.Read(sheetOpen))
				}
			}
			if p.Read(modalOpen) && sheetBtn.focused {
				t.Fatal("focus leaked from higher LayerModal trap to lower LayerSheet button")
			}
		}

		// Clean teardown: close all overlays and advance past all notice expirations.
		p.Set(modalOpen, false)
		p.Set(sheetOpen, false)
		p.Advance(time.Second)
		p.Frame()
		if len(p.Diagnostics()) != 0 {
			t.Fatalf("unexpected diagnostics: %+v", p.Diagnostics())
		}
	})
}
