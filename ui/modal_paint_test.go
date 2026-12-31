package ui_test

import (
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

// The pointer moving across an open dialog's scrim and panel, over nothing
// that answers it, paints nothing: the scrim and the panel take every move
// so that nothing beneath answers, and look the same for it.
func TestAMoveAcrossAnOpenDialogPaintsNothing(t *testing.T) {
	open := ggui.State(true)
	p := ggui.NewWindowProbe(func() ggui.Widget {
		return presentOverlay(open, ui.Dialog("", widget.Text("Inside")).CloseButton(false), widget.Text("Beneath"))
	}, ggui.Sz(640, 480))
	defer p.Close()
	p.Step(0)
	p.Idle(16*time.Millisecond, 3*time.Second)
	p.Move(ggui.Pt(10, 10))
	p.Step(16 * time.Millisecond)
	p.Idle(16*time.Millisecond, time.Second)
	for i, at := range []ggui.Point{ggui.Pt(20, 14), ggui.Pt(320, 240), ggui.Pt(326, 244), ggui.Pt(600, 460)} {
		p.Move(at)
		if fr := p.Step(16 * time.Millisecond); fr.Painted != ggui.FrameSkipped {
			t.Fatalf("move %d to %v painted %v within %v", i, at, fr.Painted, fr.Damage)
		}
	}
}

func TestAMoveAcrossCustomHeaderNoScrimDialogPaintsNothing(t *testing.T) {
	open := ggui.State(true)
	p := ggui.NewWindowProbe(func() ggui.Widget {
		dlg := ui.Dialog("Custom", widget.Text("Inside")).
			Header(widget.Text("Custom Header")).
			Scrim(nil).
			CloseButton(false)
		return presentOverlay(open, dlg, widget.Text("Beneath"))
	}, ggui.Sz(640, 480))
	defer p.Close()
	p.Step(0)
	p.Idle(16*time.Millisecond, 3*time.Second)
	p.Move(ggui.Pt(10, 10))
	p.Step(16 * time.Millisecond)
	p.Idle(16*time.Millisecond, time.Second)
	for i, at := range []ggui.Point{ggui.Pt(20, 14), ggui.Pt(320, 240), ggui.Pt(600, 460)} {
		p.Move(at)
		if fr := p.Step(16 * time.Millisecond); fr.Painted != ggui.FrameSkipped {
			t.Fatalf("move %d to %v painted %v within %v", i, at, fr.Painted, fr.Damage)
		}
	}
}
