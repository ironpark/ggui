package ui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)

func toastRect(t *testing.T, p *ggui.Probe, title string) ggui.Rect {
	t.Helper()
	n, ok := p.Semantics().Find(ggui.RoleStatus, title)
	if !ok {
		t.Fatalf("no notice titled %q in:\n%s", title, p.Semantics())
	}
	return n.Full
}

func TestToastTypesPickTheLeadingIcon(t *testing.T) {
	t.Parallel()
	cases := []struct {
		entry ToastEntry
		want  ToastType
	}{
		{Toast("Plain", ""), ToastPlain},
		{Toast("Ok", "").Success(), ToastSuccess},
		{Toast("Note", "").Info(), ToastInfo},
		{Toast("Careful", "").Warning(), ToastWarning},
		{Toast("Broke", "").Error(), ToastError},
		{Toast("Old", "").Destructive(), ToastError},
		{Toast("Wait", "").Loading(), ToastLoading},
	}
	for _, tc := range cases {
		if tc.entry.kind != tc.want {
			t.Fatalf("%s kind = %v, want %v", tc.entry.title, tc.entry.kind, tc.want)
		}
		w := newToastOverlayWidget(tc.entry, func() {})
		if tc.want == ToastLoading && tc.entry.duration != 0 {
			t.Fatal("Loading toast should default to persistent duration 0")
		}
		// Ensure layout succeeds for all toast types.
		sz := w.Layout(ggui.Loose(ggui.Sz(500, 400)), ggui.Env{})
		if sz.W <= 0 || sz.H <= 0 {
			t.Fatalf("%s layout size = %v", tc.entry.title, sz)
		}
	}
}

func TestToastPositionAnchorsNotices(t *testing.T) {
	t.Parallel()
	p := ggui.NewProbe(widget.EmptyBox().Size(600, 500), ggui.Sz(600, 500))
	defer p.Close()
	p.Advance(0)

	var dismissTop ggui.Cleanup
	p.Port().Post(func(u ggui.UI) {
		dismissTop = Toast("TopLeft", "").Position(ToastTopLeft).Duration(0).Show(u)
	})
	p.Frame()
	r := toastRect(t, p, "TopLeft")
	if r.Origin != ggui.Pt(16, 16) {
		t.Fatalf("ToastTopLeft origin = %v, want (16, 16)", r.Origin)
	}
	dismissTop()
	p.Frame()

	p.Port().Post(func(u ggui.UI) {
		Toast("BottomCenter", "").Position(ToastBottomCenter).Duration(0).Show(u)
	})
	p.Frame()
	r = toastRect(t, p, "BottomCenter")
	if got, want := r.Origin.X, (600-toastWidth)/2; got != want {
		t.Fatalf("ToastBottomCenter X = %v, want %v", got, want)
	}
}

func TestToastLifecycleAndNonmodalActions(t *testing.T) {
	t.Parallel()
	clicks := 0
	p := ggui.NewProbe(Button("Background", func(ggui.UI) { clicks++ }), ggui.Sz(500, 500))
	defer p.Close()
	p.Advance(0)

	p.Tap("Background")
	p.Port().Post(func(u ggui.UI) {
		Toast("Saved", "Changes stored").Duration(time.Second).Show(u)
	})
	p.Frame()
	p.Type(ggui.Mods{}, ggui.KeySpace)
	if clicks != 2 {
		t.Fatal("toast stole keyboard focus")
	}
	p.Advance(2 * time.Second)
	if _, ok := p.Semantics().Find(ggui.RoleStatus, "Saved"); ok {
		t.Fatal("toast did not expire")
	}

	p.Port().Post(func(u ggui.UI) {
		Toast("Persistent", "Undo available").Duration(0).Action("Undo", func(ggui.UI) { clicks += 10 }).Show(u)
	})
	p.Frame()
	p.Tap("Undo")
	if clicks != 12 {
		t.Fatalf("action clicks = %d, want 12", clicks)
	}
	if _, ok := p.Semantics().Find(ggui.RoleStatus, "Persistent"); ok {
		t.Fatal("action did not dismiss toast")
	}

	p.Port().Post(func(u ggui.UI) {
		Toast("Manual", "Dismiss me").Duration(0).Show(u)
	})
	p.Frame()
	p.Tap("Dismiss Manual")
	if _, ok := p.Semantics().Find(ggui.RoleStatus, "Manual"); ok {
		t.Fatal("manual dismiss failed")
	}
}

func TestStage24ToastVariableHeightNonOverlap(t *testing.T) {
	t.Parallel()
	p := ggui.NewProbe(widget.EmptyBox().Size(600, 600), ggui.Sz(600, 600))
	defer p.Close()
	p.Advance(0)

	longDesc := strings.Repeat("Detailed diagnostic text wrapping across multiple lines. ", 6)
	p.Port().Post(func(u ggui.UI) {
		Toast("ShortOlder", "One line").Duration(0).Show(u)
		Toast("TallMiddle", longDesc).Duration(0).Show(u)
		Toast("ShortNewest", "One line").Duration(0).Show(u)
	})
	p.Frame()

	newest := toastRect(t, p, "ShortNewest")
	middle := toastRect(t, p, "TallMiddle")
	older := toastRect(t, p, "ShortOlder")

	if middle.Size.H <= newest.Size.H {
		t.Fatalf("expected TallMiddle (%v) to be taller than ShortNewest (%v)", middle.Size.H, newest.Size.H)
	}
	// Newest is at the bottom, middle above it, older above middle, with >= 10px gap and zero overlap.
	if gap1 := newest.Origin.Y - (middle.Origin.Y + middle.Size.H); gap1 < 10 {
		t.Fatalf("ShortNewest (%v) and TallMiddle (%v) overlap or have insufficient gap %v", newest, middle, gap1)
	}
	if gap2 := middle.Origin.Y - (older.Origin.Y + older.Size.H); gap2 < 10 {
		t.Fatalf("TallMiddle (%v) and ShortOlder (%v) overlap or have insufficient gap %v", middle, older, gap2)
	}
}

func TestStage24ToastSevenToastStackingNeverCollides(t *testing.T) {
	t.Parallel()
	// 1. Tall viewport: all 7 toasts visible and non-overlapping.
	pTall := ggui.NewProbe(widget.EmptyBox().Size(600, 900), ggui.Sz(600, 900))
	defer pTall.Close()
	pTall.Advance(0)
	pTall.Port().Post(func(u ggui.UI) {
		for i := 1; i <= 7; i++ {
			Toast(fmt.Sprintf("Toast %d", i), "Notice body").Duration(0).Show(u)
		}
	})
	pTall.Frame()
	var rects []ggui.Rect
	for i := 7; i >= 1; i-- {
		rects = append(rects, toastRect(t, pTall, fmt.Sprintf("Toast %d", i)))
	}
	for i := 1; i < len(rects); i++ {
		lower, upper := rects[i-1], rects[i]
		if upper.Origin.Y+upper.Size.H > lower.Origin.Y {
			t.Fatalf("toast overlap in tall viewport: upper=%v lower=%v", upper, lower)
		}
		if upper.Origin.Y < 0 {
			t.Fatalf("toast %d went offscreen at %v", 7-i, upper)
		}
	}

	// 2. Short viewport (300px): overflow toasts must NOT pile up at y=0 and collide!
	pShort := ggui.NewProbe(widget.EmptyBox().Size(600, 300), ggui.Sz(600, 300))
	defer pShort.Close()
	pShort.Advance(0)
	var dismissNewest ggui.Cleanup
	pShort.Port().Post(func(u ggui.UI) {
		for i := 1; i <= 7; i++ {
			c := Toast(fmt.Sprintf("Short %d", i), "Body").Duration(0).Show(u)
			if i == 7 {
				dismissNewest = c
			}
		}
	})
	pShort.Frame()

	var visible []ggui.Rect
	for _, n := range pShort.Semantics().Nodes(ggui.RoleStatus) {
		visible = append(visible, n.Full)
	}
	if len(visible) == 0 || len(visible) >= 7 {
		t.Fatalf("expected bounded visible notices in 300px viewport, got %d", len(visible))
	}
	for i := range visible {
		if visible[i].Origin.Y < 16 {
			t.Fatalf("visible toast %d collided near top edge: %v", i, visible[i])
		}
		for j := i + 1; j < len(visible); j++ {
			a, b := visible[i], visible[j]
			overlapY := a.Origin.Y < b.Origin.Y+b.Size.H && b.Origin.Y < a.Origin.Y+a.Size.H
			if overlapY {
				t.Fatalf("visible toasts overlap in short viewport: %v vs %v", a, b)
			}
		}
	}

	// Dismissing the newest toast lets the next queued notice appear cleanly.
	dismissNewest()
	pShort.Frame()
	if _, ok := pShort.Semantics().Find(ggui.RoleStatus, "Short 6"); !ok {
		t.Fatal("Short 6 should remain visible after dismissing Short 7")
	}
}

func TestStage24ToastCountdownDrawsProgressBarAndExpires(t *testing.T) {
	t.Parallel()
	// Verify Countdown paints a bottom progress bar that shrinks with FrameClock
	// time and expires cleanly on schedule.
	p := ggui.NewWindowProbe(func() ggui.Widget {
		return widget.EmptyBox().Size(500, 300)
	}, ggui.Sz(500, 300))
	defer p.Close()
	_ = p.Window().Semantics()
	p.Step(0)

	p.Window().Port().Post(func(u ggui.UI) {
		Toast("Counting", "Watch the bar").Duration(4 * time.Second).Countdown().Show(u)
	})
	fr1 := p.Step(16 * time.Millisecond)
	if !fr1.Next {
		t.Fatal("Countdown toast should request continuous frames while counting down")
	}
	if _, ok := p.Window().Semantics().Find(ggui.RoleStatus, "Counting"); !ok {
		t.Fatal("Countdown toast not found in semantics")
	}

	// Verify countdown bar shrinks as time advances using a Probe with a pinned clock
	// and a custom wrapper capturing the countdown bar rect during Paint.
	var barWidths []float64
	probe := ggui.NewProbe(widget.EmptyBox().Size(500, 300), ggui.Sz(500, 300))
	defer probe.Close()
	probe.Advance(0)
	probe.Port().Post(func(u ggui.UI) {
		spec := Toast("Bar", "Desc").Duration(4 * time.Second).Countdown().Overlay().OverlaySpec()
		origBuild := spec.Build
		spec.Build = func(close func()) ggui.Widget {
			tw := origBuild(close).(*toastOverlayWidget)
			return ggui.FromFuncs(tw.Layout, func(dst *ggui.Canvas, r ggui.Rect) {
				tw.Paint(dst, r)
				card := ggui.Rct(ggui.Pt(0, 0), tw.cardSize)
				if bar, ok := tw.countdownBarRect(card, ggui.CurrentEnv()); ok {
					barWidths = append(barWidths, bar.Size.W)
				}
			})
		}
		u.Present(ggui.NewOverlay(spec))
	})
	probe.Frame()
	probe.Advance(2 * time.Second)
	if len(barWidths) < 2 {
		t.Fatalf("expected countdown bar draw rects at start and midpoint, got %v", barWidths)
	}
	firstW, midW := barWidths[0], barWidths[len(barWidths)-1]
	if !(firstW > 100 && midW > 0 && midW < firstW*0.65 && midW > firstW*0.35) {
		t.Fatalf("countdown bar widths = %v (first=%v, mid=%v), want mid ~50%% of first", barWidths, firstW, midW)
	}

	// Advance window probe past 4s: toast expires and window settles to rest.
	for range 260 {
		p.Step(16 * time.Millisecond)
	}
	if _, ok := p.Window().Semantics().Find(ggui.RoleStatus, "Counting"); ok {
		t.Fatal("Countdown toast did not expire after 4s")
	}
}
