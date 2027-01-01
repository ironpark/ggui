package ggui

import "testing"

type hoverCapture struct{ cancelRecorder }

func (h *hoverCapture) IsolatesHover() bool { return h.Pressed }

func TestHoverIsolationUsesPressPathWithinInputBatch(t *testing.T) {
	ancestor, held, other := new(cancelRecorder), new(hoverCapture), new(countingMoveHandler)
	r, next := Rct(Pt(0, 0), Sz(40, 40)), Rct(Pt(50, 0), Sz(40, 40))
	var in inputState
	in.setRegions([]hitRegion{
		{rect: r, pointer: ancestor},
		{rect: r, pointer: held, parent: 1, shaped: true, cursor: CursorShapeEWResize},
		{rect: next, pointer: other, shaped: true, cursor: CursorShapeText},
	}, nil, regionIndex{scopeAt: -1, cursors: true})
	f := frameInput{pos: next.Center()}
	f.addButton(MouseButtonLeft, true, r.Center(), Mods{})
	in.dispatch(f)
	if !ancestor.Hovered || !held.Hovered || other.moves != 0 || in.cursor != CursorShapeEWResize {
		t.Fatalf("wrong frozen path: ancestor=%v held=%v other=%v cursor=%v", ancestor.Hovered, held.Hovered, other.moves, in.cursor)
	}
	in.dispatch(frameInput{pos: f.pos, up: []MouseButton{MouseButtonLeft}})
	if ancestor.Hovered || held.Hovered || other.moves != 1 || in.cursor != CursorShapeText {
		t.Fatal("stationary release did not restore hover")
	}
}

func TestCustomDragKeepsHoverRouting(t *testing.T) {
	drags := 0
	h := &customHandler{h: Handlers{CaptureDrag: true, Pointer: func(_ UI, ev PointerEvent) bool {
		if ev.Kind == PointerDrag {
			drags++
		}
		return true
	}}}
	other := new(cancelRecorder)
	var in inputState
	in.regions = []hitRegion{
		{rect: Rct(Pt(0, 0), Sz(40, 40)), pointer: h},
		{rect: Rct(Pt(50, 0), Sz(40, 40)), pointer: other, shaped: true, cursor: CursorShapeText},
	}
	in.dispatch(frameInput{pos: Pt(10, 10), down: []MouseButton{MouseButtonLeft}})
	in.dispatch(frameInput{pos: Pt(60, 10)})
	if drags != 1 || !other.Hovered || in.cursor != CursorShapeText {
		t.Fatal("custom drag blocked hover")
	}
}
