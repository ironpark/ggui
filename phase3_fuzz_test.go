package ggui

import (
	"image/color"
	"testing"
	"time"

	"github.com/ironpark/ggui/internal/reactive"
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
// FocusTrap convergence, Esc dismissal, mid-press unmount safety, and
// FrameClock notice expiration invariants (C-2, D7).
func FuzzInputOcclusionAndFocusTrap(f *testing.F) {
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
				reactive.Set(sheetOpen, !reactive.Peek(sheetOpen))
				p.Frame()
			case 1: // Toggle modal
				reactive.Set(modalOpen, !reactive.Peek(modalOpen))
				p.Frame()
			case 2: // Click inside top-left (where overlays & bg overlap)
				bgBefore := bg.pressCnt
				p.Click(Pt(20, 20))
				p.Frame()
				if (reactive.Peek(modalOpen) || reactive.Peek(sheetOpen)) && bg.pressCnt != bgBefore {
					t.Fatalf("occluded bg received click while modal/sheet open (modal=%v sheet=%v)", reactive.Peek(modalOpen), reactive.Peek(sheetOpen))
				}
			case 3: // Click bottom-right (scrim area outside 80x40 overlay button)
				bgBefore := bg.pressCnt
				wasModal := reactive.Peek(modalOpen)
				wasSheet := reactive.Peek(sheetOpen)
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
							return sized(60, 20)
						},
					}))
				})
				p.Frame()
			case 6: // Advance FrameClock
				p.Advance(120 * time.Millisecond)
			case 7: // Mid-press unmount: press on bg, open modal, release
				p.dispatch(frameInput{pos: Pt(150, 150), down: []MouseButton{MouseButtonLeft}})
				reactive.Set(modalOpen, true)
				p.Frame()
				p.dispatch(frameInput{pos: Pt(150, 150), up: []MouseButton{MouseButtonLeft}})
				p.Frame()
			}

			// Invariant: while modal or sheet focus trap is open, focus must NEVER
			// reside on the occluded background widget (same-frame convergence).
			if reactive.Peek(modalOpen) || reactive.Peek(sheetOpen) {
				if bg.focused {
					t.Fatalf("focus leaked to occluded background while trap open (modal=%v sheet=%v)", reactive.Peek(modalOpen), reactive.Peek(sheetOpen))
				}
			}
			if reactive.Peek(modalOpen) && sheetBtn.focused {
				t.Fatal("focus leaked from higher LayerModal trap to lower LayerSheet button")
			}
		}

		// Clean teardown: close all overlays and advance past all notice expirations.
		reactive.Set(modalOpen, false)
		reactive.Set(sheetOpen, false)
		p.Advance(time.Second)
		p.Frame()
		if len(p.Diagnostics()) != 0 {
			t.Fatalf("unexpected diagnostics: %+v", p.Diagnostics())
		}
	})
}
