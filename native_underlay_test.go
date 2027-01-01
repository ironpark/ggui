package ggui_test

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"slices"
	"testing"
	"time"

	. "github.com/ironpark/ggui"
)

// osView is a NativeView that writes down what it is asked.
type osView struct {
	name   string
	log    *[]string
	at     NativeAttachment
	placed NativePlacement
	fail   error
	hidden bool // it is not presentable
}

func (v *osView) say(s string) { *v.log = append(*v.log, v.name+s) }

func (v *osView) Attach(at NativeAttachment) error {
	v.at = at
	v.say("attach")
	return v.fail
}

func (v *osView) Place(p NativePlacement) {
	if p.Visible != v.placed.Visible {
		v.say(map[bool]string{true: "show", false: "hide"}[p.Visible])
	}
	v.placed = p
}

func (v *osView) Detach()           { v.say("detach") }
func (v *osView) Presentable() bool { return !v.hidden }

// osField is an osView that takes the keyboard.
type osField struct{ osView }

func (v *osField) SetFocused(focused bool) { v.say(fmt.Sprint("focus ", focused)) }

// took returns what was written down since it was last called.
func took(log *[]string) []string {
	l := *log
	*log = nil
	return l
}

func wantLog(t *testing.T, when string, log *[]string, want ...string) {
	t.Helper()
	if got := took(log); !slices.Equal(got, want) {
		t.Errorf("%s: %q, want %q", when, got, want)
	}
}

// underlayProbe is a window of 200 by 150 that shows h at the rectangle at.
func underlayProbe(t *testing.T, h *NativeHost, at *Rect, over ...Rect) *WindowProbe {
	t.Helper()
	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
			c.Clip(r).Paint(Native(h), *at)
			for _, o := range over {
				c.FillRect(o, color.White)
			}
		})
	}, Sz(200, 150))
	t.Cleanup(p.Close)
	p.SetSupportsUnderlay(true)
	return p
}

func paintAgain(t *testing.T, p *WindowProbe) {
	t.Helper()
	p.Window().Repaint()
	rest(t, p)
}

// A view is attached, shown where its slot is, cut where that is cut, hidden
// as it goes and attached anew as it comes back. The pointer is its own where
// nothing covers it.
func TestNativeViewFollowsItsSlot(t *testing.T) {
	var log []string
	v := &osView{log: &log}
	h := NewNativeHost(v)
	at := Rct(Pt(20, 10), Sz(100, 80))
	p := underlayProbe(t, h, &at, Rct(Pt(20, 10), Sz(100, 30)))
	rest(t, p)
	wantLog(t, "first shown", &log, "attach", "show")
	if want := image.Rect(20, 10, 120, 90); v.placed.Bounds != want || v.placed.Clip != want {
		t.Errorf("placed at %+v, want %v", v.placed, want)
	}
	if got, want := p.WebViewPassThrough(), []image.Rectangle{image.Rect(20, 40, 120, 90)}; !slices.Equal(got, want) {
		t.Errorf("the pointer passes through at %v, want %v", got, want)
	}
	if p.WebViewOpaque() {
		t.Error("the window is opaque over the view")
	}

	at.Origin = Pt(-40, 100)
	paintAgain(t, p)
	if v.placed.Bounds != image.Rect(-40, 100, 60, 180) || v.placed.Clip != image.Rect(0, 100, 60, 150) {
		t.Errorf("in part outside it is placed at %+v", v.placed)
	}
	wantLog(t, "moved", &log)

	first := v.at.Lease
	at.Origin = Pt(500, 500)
	paintAgain(t, p)
	wantLog(t, "gone", &log, "detach", "hide")
	if first.Live() || first.Post(func(UI) { t.Error("an ended lease ran a function") }) {
		t.Error("the lease lives on without its slot")
	}
	if !p.WebViewOpaque() || len(p.WebViewPassThrough()) != 0 {
		t.Error("the window keeps a hole for a view that is gone")
	}

	at.Origin = Pt(0, 0)
	paintAgain(t, p)
	wantLog(t, "back", &log, "attach", "show")
	h.Close()
	rest(t, p)
	wantLog(t, "closed", &log)
	if v.at.Lease.Live() {
		t.Error("the lease lives on after Close")
	}
}

// Another window that shows the view takes it, and what the first does later
// does not reach it.
func TestNativeViewMovesToAnotherWindow(t *testing.T) {
	var log []string
	v := &osField{osView{log: &log}}
	h := NewNativeHost(v)
	defer h.Close()
	inA, inB := Rct(Pt(0, 0), Sz(100, 80)), Rct(Pt(500, 500), Sz(100, 80))
	a, b := underlayProbe(t, h, &inA), underlayProbe(t, h, &inB)
	rest(t, a)
	rest(t, b)
	wantLog(t, "in the first", &log, "attach", "show")
	first := v.at.Lease

	inA.Origin, inB.Origin = Pt(500, 500), Pt(10, 10)
	paintAgain(t, b)
	paintAgain(t, a)
	wantLog(t, "in the second", &log, "focus false", "attach")
	if first.Live() || !v.at.Lease.Live() || !v.placed.Visible || v.placed.Bounds.Min != image.Pt(10, 10) {
		t.Errorf("after the move it is placed at %+v, its leases live %v and %v", v.placed, first.Live(), v.at.Lease.Live())
	}
	a.Window().Hide()
	wantLog(t, "the first hidden", &log)
	b.Window().Hide()
	wantLog(t, "the second hidden", &log, "focus false", "detach", "hide")
}

// A view with nothing to show is attached but not seen, until it has.
func TestNativeViewWaitsToBePresentable(t *testing.T) {
	var log []string
	v := &osView{log: &log, hidden: true}
	h := NewNativeHost(v)
	defer h.Close()
	at := Rct(Pt(0, 0), Sz(100, 80))
	p := underlayProbe(t, h, &at)
	rest(t, p)
	wantLog(t, "not ready", &log, "attach")
	if !p.WebViewOpaque() || len(p.WebViewPassThrough()) != 0 {
		t.Error("there is a hole for a view that is not ready")
	}
	v.hidden = false
	h.Invalidate()
	rest(t, p)
	wantLog(t, "ready", &log, "show")
	v.hidden = true
	h.Invalidate()
	rest(t, p)
	wantLog(t, "not ready again", &log, "hide")
}

// A window that has no underlay does not ask, and one that is refused does
// again.
func TestNativeViewNotShown(t *testing.T) {
	var log []string
	v := &osView{log: &log, fail: errors.New("not now")}
	h := NewNativeHost(v)
	defer h.Close()
	at := Rct(Pt(0, 0), Sz(100, 80))
	p := underlayProbe(t, h, &at)
	p.SetSupportsUnderlay(false)
	rest(t, p)
	wantLog(t, "no underlay", &log)
	p.SetSupportsUnderlay(true)
	paintAgain(t, p)
	if got := took(&log); len(got) == 0 || slices.ContainsFunc(got, func(s string) bool { return s != "attach" }) {
		t.Errorf("a view that fails to attach was asked %q", got)
	}
	v.fail = nil
	paintAgain(t, p)
	wantLog(t, "no failure any more", &log, "attach", "show")
}

// Tab stops at a view that takes the keyboard and at no other. As its slot
// goes the view gives the keyboard back while it is attached.
func TestNativeViewFocus(t *testing.T) {
	var log []string
	at := Rct(Pt(0, 0), Sz(100, 80))
	plain := NewNativeHost(&osView{log: &log})
	defer plain.Close()
	p := underlayProbe(t, plain, &at)
	rest(t, p)
	took(&log)
	p.Key("Tab")
	rest(t, p)
	wantLog(t, "Tab at a view without a use for it", &log)

	v := &osField{osView{log: &log}}
	h := NewNativeHost(v)
	defer h.Close()
	p = underlayProbe(t, h, &at)
	rest(t, p)
	took(&log)
	p.Key("Tab")
	rest(t, p)
	wantLog(t, "Tab", &log, "focus true")

	focused := func() (f bool) {
		RunAction(func(u UI) { f = u.Peek(h.Focused()) })
		return f
	}
	v.at.Lease.FocusChanged(true)
	rest(t, p)
	if !focused() {
		t.Error("the view has the keyboard and Focused does not say so")
	}
	old := v.at.Lease
	at.Origin = Pt(500, 500)
	paintAgain(t, p)
	wantLog(t, "gone", &log, "focus false", "detach", "hide")
	old.FocusChanged(true)
	rest(t, p)
	if focused() {
		t.Error("an ended lease focused the view")
	}
}

type attacherView struct {
	osView
	canAttach bool
	moved     int
}

func (v *attacherView) CanAttach() bool { return v.canAttach }
func (v *attacherView) WindowMoved()    { v.moved++ }

// NativeHost.Detach releases the active lease without closing the host, and
// NativeAttacher.CanAttach gates re-attach without stealing a live lease.
func TestNativeHostDetachAndCanAttach(t *testing.T) {
	var log []string
	v := &attacherView{osView: osView{log: &log}, canAttach: true}
	h := NewNativeHost(v)
	defer h.Close()

	at := Rct(Pt(10, 20), Sz(100, 80))
	p := underlayProbe(t, h, &at, Rct(Pt(10, 20), Sz(100, 30)))
	rest(t, p)
	wantLog(t, "initial", &log, "attach", "show")
	if v.at.Scale != 1 || v.placed.Scale != 1 {
		t.Errorf("scales = attach %v / place %v, want 1", v.at.Scale, v.placed.Scale)
	}
	wantRegion := []image.Rectangle{image.Rect(10, 50, 110, 100)}
	if !slices.Equal(v.placed.Region, wantRegion) {
		t.Errorf("placement Region = %v, want %v", v.placed.Region, wantRegion)
	}
	firstLease := v.at.Lease

	// Detach while CanAttach is true: old lease ends, next frame re-attaches.
	h.Detach()
	if firstLease.Live() {
		t.Error("lease stayed live after Detach")
	}
	rest(t, p)
	wantLog(t, "re-attached after Detach", &log, "attach")
	if !v.at.Lease.Live() || v.at.Lease == firstLease {
		t.Error("re-attach did not issue a fresh live lease")
	}

	// Detach while CanAttach is false: slot goes opaque and Attach waits for Invalidate.
	v.canAttach = false
	h.Detach()
	rest(t, p)
	wantLog(t, "suspended", &log)
	if !p.Opaque() || len(p.PassThrough()) != 0 {
		t.Errorf("suspended slot kept hole: opaque=%v pt=%v", p.Opaque(), p.PassThrough())
	}
	paintAgain(t, p)
	wantLog(t, "still suspended on repaint", &log)

	// Re-enabling CanAttach + Invalidate brings the view back.
	v.canAttach = true
	h.Invalidate()
	rest(t, p)
	wantLog(t, "resumed", &log, "attach")
	if p.Opaque() || !slices.Equal(p.PassThrough(), wantRegion) {
		t.Errorf("resumed slot state: opaque=%v pt=%v", p.Opaque(), p.PassThrough())
	}

	// Mutating NativePlacement.Region in place must not corrupt core's stored region.
	v.placed.Region[0] = image.Rect(999, 999, 1000, 1000)
	h.Invalidate()
	rest(t, p)
	if !slices.Equal(v.placed.Region, wantRegion) {
		t.Errorf("mutating placement Region corrupted stored region on re-place: got %v, want %v", v.placed.Region, wantRegion)
	}
	if !slices.Equal(p.PassThrough(), wantRegion) {
		t.Errorf("mutating placement Region altered pass-through: %v", p.PassThrough())
	}

	// Detach after Close is a harmless no-op and never re-attaches.
	h.Close()
	h.Detach()
	paintAgain(t, p)
	wantLog(t, "after Close+Detach", &log)
}

// A NativeHost created off-UI-thread whose CanAttach starts false must still
// wake its mounted window when Invalidate is called once ready.
func TestNativeHostInitialCanAttachFalseWakesOnInvalidate(t *testing.T) {
	var log []string
	v := &attacherView{osView: osView{log: &log}, canAttach: false}
	var h *NativeHost
	done := make(chan struct{})
	go func() {
		h = NewNativeHost(v)
		close(done)
	}()
	<-done
	defer h.Close()

	at := Rct(Pt(10, 20), Sz(100, 80))
	p := underlayProbe(t, h, &at)
	rest(t, p)
	wantLog(t, "initial refused", &log)
	if !p.Opaque() {
		t.Fatal("refused slot should remain opaque")
	}

	// Flip CanAttach and call Invalidate; the idle probe window must wake and attach.
	v.canAttach = true
	h.Invalidate()
	fr := p.Step(16 * time.Millisecond)
	if fr.Painted == FrameSkipped {
		t.Fatal("Invalidate did not wake window that refused initial CanAttach")
	}
	rest(t, p)
	wantLog(t, "attached after Invalidate", &log, "attach", "show")
	if p.Opaque() {
		t.Fatal("slot remained opaque after CanAttach became true and Invalidate ran")
	}
}

// Deferred present hooks and pass-through queries work via the generic
// WindowProbe API without WebView-named methods.
func TestWindowProbeGenericNativePresentHooks(t *testing.T) {
	var log []string
	v := &osView{log: &log}
	h := NewNativeHost(v)
	defer h.Close()

	at := Rct(Pt(0, 0), Sz(80, 60))
	p := underlayProbe(t, h, &at)
	p.SetDeferredPresents(true)
	p.Step(0)
	wantLog(t, "before flush", &log, "attach")
	if p.SyncPresents() == 0 {
		t.Fatal("expected at least one queued sync present")
	}
	p.DropPresents()
	wantLog(t, "after drop", &log)

	at.Origin = Pt(12, 14)
	p.Window().Repaint()
	p.Step(16 * time.Millisecond)
	p.FlushPresents()
	wantLog(t, "after flush", &log, "show")
	if p.Opaque() {
		t.Error("expected transparent surface after FlushPresents")
	}
	if got, want := p.PassThrough(), []image.Rectangle{image.Rect(12, 14, 92, 74)}; !slices.Equal(got, want) {
		t.Errorf("PassThrough() = %v, want %v", got, want)
	}
}
