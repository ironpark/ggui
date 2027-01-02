package ggui

import "testing"

type cancelRecorder struct {
	Interactive
	cancels, ups, taps, drags int
	onCancel                  func()
}

func (h *cancelRecorder) HandlePointer(ev PointerEvent) bool {
	switch ev.Kind {
	case PointerCancel:
		h.cancels++
		if h.onCancel != nil {
			h.onCancel()
		}
	case PointerUp:
		h.ups++
	case PointerDrag:
		h.drags++
	}
	return h.Pointer(ev, func() { h.taps++ })
}

func TestCancelPressAfterPaint(t *testing.T) {
	for _, mode := range []string{"removed", "inert", "adopted", "moved by ID", "lost up"} {
		t.Run(mode, func(t *testing.T) {
			top, below := new(cancelRecorder), new(cancelRecorder)
			// Deliberately no ID on either handler. The now-exposed region
			// occupies the same rectangle, but held its own region all along.
			show, inert, moved := true, false, false
			if mode == "moved by ID" {
				top.SetKey("moving")
			}
			root := FromFuncs(sized(80, 40).Layout, func(c *Canvas, r Rect) {
				c.HitPointer(r, below)
				if show {
					if inert {
						c = c.Inert()
					}
					if moved {
						r.Origin.X++
					}
					c.HitPointer(r, top)
				}
			})
			p := NewProbe(root, Sz(80, 40))
			defer p.Close()
			at := Pt(10, 10)
			p.Press(at)
			first := top
			if mode == "adopted" || mode == "moved by ID" {
				top = new(cancelRecorder)
				moved = mode == "moved by ID"
				if mode == "moved by ID" {
					top.SetKey("moving")
				}
				p.Frame()
				if !top.Pressed || p.input.pressed.pointer != top {
					t.Fatal("capture did not follow Adopt")
				}
			}
			top.onCancel = func() {
				if p.input.pressed != nil {
					t.Fatal("capture still held during cancellation")
				}
				p.input.cancelPress(at, Mods{})
			}
			inert = mode == "inert"
			show = inert
			p.Frame()
			if top.cancels != 0 {
				t.Fatal("paint dispatched cancellation")
			}
			p.Move(at)
			p.Move(at)
			if top.cancels != 1 || top.Pressed || top.Hovered || top.ups+top.taps != 0 || first != top && first.cancels != 0 {
				t.Fatalf("bad cancellation: %+v", top)
			}
			if mode != "lost up" {
				p.ClickButton(at, MouseButtonRight)
				p.Release(at)
				if below.ups != 1 || p.input.canceledBtns != 0 {
					t.Fatalf("right release lost or late left leaked: ups=%d pending=%b", below.ups, p.input.canceledBtns)
				}
			}
			p.Click(at)
			if below.taps != 1 || p.input.canceledBtns != 0 {
				t.Fatal("new gesture failed")
			}
		})
	}
}

func TestCustomPressAcrossModal(t *testing.T) {
	for _, tc := range []struct {
		name                string
		modal, trap, opener bool
	}{
		{"focus only", false, true, false}, {"modal", true, false, false}, {"modal with trap", true, true, false}, {"opener", true, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var cancels, ups, taps int
			o := NewOverlay(OverlaySpec{Modal: tc.modal, TrapFocus: tc.trap, Build: func(func()) Widget { return sized(30, 30) }})
			child := Custom(func(m *Mount) *fuzzFocusableNode {
				m.Handle(Handlers{CaptureDrag: true, Pointer: func(u UI, e PointerEvent) bool {
					switch e.Kind {
					case PointerDown:
						if tc.opener {
							u.Present(o)
						}
					case PointerCancel:
						cancels++
					case PointerUp:
						ups++
					case PointerTap:
						taps++
					}
					return true
				}})
				return &fuzzFocusableNode{state: &fuzzFocusable{size: Sz(100, 100)}}
			})
			p := NewProbe(child, Sz(100, 100))
			defer p.Close()
			at := Pt(20, 20)
			p.Press(at)
			if !tc.opener {
				p.Do(func(u UI) { u.Present(o) })
			}
			p.Move(at)
			p.Release(at)
			if tc.modal && !tc.opener {
				if cancels != 1 || ups+taps != 0 {
					t.Fatalf("blocked: cancel/up/tap=%d/%d/%d", cancels, ups, taps)
				}
			} else if cancels != 0 || ups != 1 || taps != 1 {
				t.Fatalf("unblocked: cancel/up/tap=%d/%d/%d", cancels, ups, taps)
			}
		})
	}
}

func TestNativePointerCancelBalancesButtonsAndLeaves(t *testing.T) {
	v := &mockNativeView{mode: nativeTexture}
	h := newNativeHost(v).input
	h.ptrSink, h.inside, h.hover = v, true, true
	h.captureBtn, h.buttons = nativeButtonLeft, nativeButtonLeft.mask()|nativeButtonRight.mask()
	if !h.HandlePointer(PointerEvent{Kind: PointerCancel}) || h.buttons != 0 || h.captureBtn != nativeButtonNone || h.inside || h.hover {
		t.Fatal("native capture left active")
	}
	if len(v.pointers) != 3 || v.pointers[0].kind != nativePointerUp || v.pointers[1].kind != nativePointerUp || v.pointers[1].buttons != 0 || v.pointers[2].kind != nativePointerLeave {
		t.Fatalf("native events: %+v", v.pointers)
	}
}

func TestDownOpeningBoundModalKeepsItsTap(t *testing.T) {
	open := State(false)
	var ups, taps, cancels int
	p := ProbeBuilder(func() Widget {
		return Component(func(b Build) Widget {
			b.Present(open, NewOverlay(OverlaySpec{Modal: true, TrapFocus: true, Build: func(func()) Widget { return sized(20, 20) }}))
			return Custom(func(m *Mount) *fuzzFocusableNode {
				m.Handle(Handlers{Pointer: func(u UI, e PointerEvent) bool {
					switch e.Kind {
					case PointerDown:
						u.Set(open, true)
					case PointerCancel:
						cancels++
					case PointerUp:
						ups++
					case PointerTap:
						taps++
					}
					return true
				}})
				return &fuzzFocusableNode{state: &fuzzFocusable{size: Sz(100, 100)}}
			})
		})
	}, Sz(100, 100))
	defer p.Close()
	p.Click(Pt(10, 10))
	if ups != 1 || taps != 1 || cancels != 0 {
		t.Fatalf("bound modal opener: ups=%d taps=%d cancels=%d", ups, taps, cancels)
	}
}

type valuePointer struct{ fn func(PointerKind) }

func (h valuePointer) HandlePointer(e PointerEvent) bool {
	h.fn(e.Kind)
	return true
}

func TestNonComparableValuePress(t *testing.T) {
	var events [16]int
	h := valuePointer{func(k PointerKind) { events[k]++ }}
	p := NewProbe(FromFuncs(sized(60, 30).Layout, func(c *Canvas, r Rect) { c.HitPointer(r, h) }), Sz(60, 30))
	defer p.Close()
	at := Pt(10, 10)
	p.Press(at)
	p.Move(at)
	p.Release(at)
	for _, k := range []PointerKind{PointerDown, PointerDrag, PointerUp, PointerTap} {
		if events[k] != 1 || events[PointerCancel] != 0 {
			t.Fatalf("events = %v", events)
		}
	}
}

func TestPressSurvivesPartialRepaints(t *testing.T) {
	h := new(cancelRecorder)
	p := NewWindowProbe(func() Widget {
		return FromFuncs(sized(240, 160).Layout, func(c *Canvas, r Rect) {
			c.HitPointer(Rct(Pt(0, 0), Sz(40, 30)), h)
		})
	}, Sz(240, 160))
	defer p.Close()
	p.Step(0)
	p.Press(Pt(15, 15))
	p.Step(0)
	for i := range 10 {
		p.Window().RepaintRect(Rct(Pt(160, 100), Sz(10, 10)))
		if got := p.Step(0).Painted; got != FramePartial {
			t.Fatalf("frame %d painted %v", i, got)
		}
	}
	p.Release(Pt(15, 15))
	p.Step(0)
	if h.cancels != 0 || h.ups != 1 || h.taps != 1 {
		t.Fatalf("after partial paints: %+v", h)
	}
}

func TestUnmountSchedulesPressCancellation(t *testing.T) {
	h := new(cancelRecorder)
	show := true
	p := NewWindowProbe(func() Widget {
		return FromFuncs(sized(80, 40).Layout, func(c *Canvas, r Rect) {
			if show {
				c.HitPointer(r, h)
			}
		})
	}, Sz(80, 40))
	defer p.Close()
	p.Step(0)
	p.Press(Pt(15, 15))
	p.Step(0)
	show = false
	p.Window().Repaint()
	fr := p.Step(0)
	if fr.Next {
		p.Step(0)
	}
	if h.cancels != 1 || h.Pressed || p.w.input.pressed != nil {
		t.Fatalf("idle after removal: next=%v handler=%+v", fr.Next, h)
	}
}

func TestPressKeepsVisiblePartOfRepeatedHandler(t *testing.T) {
	h := new(cancelRecorder)
	p := NewProbe(FromFuncs(sized(80, 40).Layout, func(c *Canvas, r Rect) {
		c = c.Clip(r)
		c.HitPointer(r, h)
		c.HitPointer(Rct(Pt(0, 60), r.Size), h)
	}), Sz(80, 40))
	defer p.Close()
	at := Pt(12, 12)
	p.Press(at)
	p.Move(at)
	p.Release(at)
	if h.drags != 1 || h.ups != 1 || h.taps != 1 || h.cancels != 0 {
		t.Fatalf("visible capture lost: %+v", h)
	}
}

func TestPressDoesNotFollowNewRowAtSameRect(t *testing.T) {
	row := 1
	h := new(cancelRecorder)
	p := NewProbe(FromFuncs(sized(80, 40).Layout, func(c *Canvas, r Rect) {
		c.Group(row, func() { c.HitPointer(r, h) })
	}), Sz(80, 40))
	defer p.Close()
	at := Pt(12, 12)
	p.Press(at)
	old := h
	row, h = 21, new(cancelRecorder)
	p.Release(at)
	if old.cancels != 1 || h.taps != 0 || h.ups != 0 {
		t.Fatalf("row replacement: old=%+v new=%+v", old, h)
	}
}
