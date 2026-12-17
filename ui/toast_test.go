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

	var top ToastHandle
	p.Port().Post(func(u ggui.UI) {
		top = Toast("TopLeft", "").Position(ToastTopLeft).Duration(0).Show(u)
	})
	p.Frame()
	r := toastRect(t, p, "TopLeft")
	if r.Origin != ggui.Pt(16, 16) {
		t.Fatalf("ToastTopLeft origin = %v, want (16, 16)", r.Origin)
	}
	top.Dismiss()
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

func TestToastVariableHeightNonOverlap(t *testing.T) {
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

func TestToastSevenToastStackingNeverCollides(t *testing.T) {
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
	var newest ToastHandle
	pShort.Port().Post(func(u ggui.UI) {
		for i := 1; i <= 7; i++ {
			c := Toast(fmt.Sprintf("Short %d", i), "Body").Duration(0).Show(u)
			if i == 7 {
				newest = c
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
	newest.Dismiss()
	pShort.Frame()
	if _, ok := pShort.Semantics().Find(ggui.RoleStatus, "Short 6"); !ok {
		t.Fatal("Short 6 should remain visible after dismissing Short 7")
	}
}

func TestToastCountdownDrawsProgressBarAndExpires(t *testing.T) {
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
				if bar, ok := tw.countdownBarRect(card, dst.Env()); ok {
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

// statusNames lists the notices up, in paint order.
func statusNames(p *ggui.Probe) []string {
	var names []string
	for _, n := range p.Semantics().Nodes(ggui.RoleStatus) {
		names = append(names, n.Name)
	}
	return names
}

func TestToastHandleLoadingProgressThenSuccess(t *testing.T) {
	t.Parallel()
	p := ggui.NewProbe(widget.EmptyBox().Size(600, 500), ggui.Sz(600, 500))
	defer p.Close()
	p.Advance(0)

	var notice ToastHandle
	p.Do(func(u ggui.UI) {
		notice = Toast("Uploading 0%", "Sending the file").Loading().Show(u)
	})
	p.Frame()
	if got := statusNames(p); len(got) != 1 || got[0] != "Uploading 0%" {
		t.Fatalf("notices = %v, want [Uploading 0%%]", got)
	}
	// A loading notice has no lifetime.
	p.Advance(30 * time.Second)
	if !notice.Active() {
		t.Fatal("loading notice expired")
	}
	for _, pct := range []int{10, 42, 99} {
		title := fmt.Sprintf("Uploading %d%%", pct)
		var ok bool
		p.Do(func(u ggui.UI) {
			ok = notice.Update(u, Toast(title, "Sending the file").Loading())
		})
		if !ok {
			t.Fatalf("Update to %q reported false", title)
		}
		p.Frame()
		if got := statusNames(p); len(got) != 1 || got[0] != title {
			t.Fatalf("after progress update notices = %v, want [%s]", got, title)
		}
		p.Advance(10 * time.Second)
	}

	var ok bool
	p.Do(func(u ggui.UI) {
		ok = notice.Update(u, Toast("Uploaded", "The file is stored.").Success().Duration(2*time.Second).Countdown())
	})
	if !ok {
		t.Fatal("Update to the result reported false")
	}
	p.Frame()
	if got := statusNames(p); len(got) != 1 || got[0] != "Uploaded" {
		t.Fatalf("after the result notices = %v, want [Uploaded]", got)
	}
	// The result's lifetime runs from the update, not from Show.
	p.Advance(1900 * time.Millisecond)
	if !notice.Active() {
		t.Fatal("result expired before its lifetime from the update ran out")
	}
	if _, ok := p.FindSemantics(ggui.RoleStatus, "Uploaded"); !ok {
		t.Fatal("result notice not shown before it expires")
	}
	p.Advance(200 * time.Millisecond)
	if notice.Active() {
		t.Fatal("result did not expire after its Duration")
	}
	if got := statusNames(p); len(got) != 0 {
		t.Fatalf("notices after expiry = %v, want none", got)
	}

	// An expired notice is not put back up.
	p.Do(func(u ggui.UI) {
		ok = notice.Update(u, Toast("Again", "").Loading())
	})
	if ok {
		t.Fatal("Update on an expired notice reported true")
	}
	p.Frame()
	if got := statusNames(p); len(got) != 0 {
		t.Fatalf("Update re-showed an expired notice: %v", got)
	}
}

func TestToastHandleCountdownFollowsTheUpdatedLifetime(t *testing.T) {
	t.Parallel()
	p := ggui.NewWindowProbe(func() ggui.Widget {
		return widget.EmptyBox().Size(500, 300)
	}, ggui.Sz(500, 300))
	defer p.Close()
	_ = p.Window().Semantics()
	p.Step(0)

	var notice ToastHandle
	p.Window().Port().Post(func(u ggui.UI) {
		notice = Toast("Working", "").Loading().Show(u)
	})
	p.Step(16 * time.Millisecond)
	p.Window().Port().Post(func(u ggui.UI) {
		notice.Update(u, Toast("Done", "").Success().Duration(time.Second).Countdown())
	})
	if fr := p.Step(16 * time.Millisecond); !fr.Next {
		t.Fatal("an updated countdown notice should keep frames coming while its bar runs")
	}
	if _, ok := p.Window().Semantics().Find(ggui.RoleStatus, "Done"); !ok {
		t.Fatal("updated notice not shown")
	}
	for range 80 {
		p.Step(16 * time.Millisecond)
	}
	if _, ok := p.Window().Semantics().Find(ggui.RoleStatus, "Done"); ok {
		t.Fatal("updated countdown notice did not expire")
	}
	if notice.Active() {
		t.Fatal("handle still active after expiry")
	}
}

func TestToastHandleUpdateRestartsOrClearsExpiry(t *testing.T) {
	t.Parallel()
	p := ggui.NewProbe(widget.EmptyBox().Size(600, 500), ggui.Sz(600, 500))
	defer p.Close()
	p.Advance(0)

	// A new Duration runs from the update.
	var timed ToastHandle
	p.Do(func(u ggui.UI) { timed = Toast("Timed", "").Duration(2 * time.Second).Show(u) })
	p.Frame()
	p.Advance(1500 * time.Millisecond)
	p.Do(func(u ggui.UI) {
		if !timed.Update(u, Toast("Timed again", "").Duration(2*time.Second)) {
			t.Error("Update on a live notice reported false")
		}
	})
	p.Advance(1 * time.Second) // 2.5s after Show: the old lifetime has run out
	if _, ok := p.FindSemantics(ggui.RoleStatus, "Timed again"); !ok {
		t.Fatal("updated notice expired on its old lifetime")
	}
	p.Advance(1100 * time.Millisecond)
	if _, ok := p.FindSemantics(ggui.RoleStatus, "Timed again"); ok || timed.Active() {
		t.Fatal("updated notice outlived its new Duration")
	}

	// Loading takes the lifetime away.
	var loading ToastHandle
	p.Do(func(u ggui.UI) { loading = Toast("Short", "").Duration(time.Second).Show(u) })
	p.Frame()
	p.Advance(500 * time.Millisecond)
	p.Do(func(u ggui.UI) { loading.Update(u, Toast("Waiting", "").Loading()) })
	p.Advance(10 * time.Second)
	if _, ok := p.FindSemantics(ggui.RoleStatus, "Waiting"); !ok || !loading.Active() {
		t.Fatal("a notice updated to Loading kept its old lifetime")
	}
	// And Duration(0) keeps it up too.
	p.Do(func(u ggui.UI) { loading.Update(u, Toast("Pinned", "").Duration(0)) })
	p.Advance(10 * time.Second)
	if _, ok := p.FindSemantics(ggui.RoleStatus, "Pinned"); !ok {
		t.Fatal("a notice updated to Duration(0) expired")
	}
}

func TestToastHandleUpdateKeepsStackSlot(t *testing.T) {
	t.Parallel()
	p := ggui.NewProbe(widget.EmptyBox().Size(600, 700), ggui.Sz(600, 700))
	defer p.Close()
	p.Advance(0)

	var middle ToastHandle
	p.Do(func(u ggui.UI) {
		Toast("Older", "One line").Duration(0).Show(u)
		middle = Toast("Middle", "One line").Duration(0).Show(u)
		Toast("Newest", "One line").Duration(0).Show(u)
	})
	p.Frame()
	olderBefore := toastRect(t, p, "Older")
	middleBefore := toastRect(t, p, "Middle")
	newestBefore := toastRect(t, p, "Newest")

	long := strings.Repeat("Detailed progress text wrapping across several lines. ", 6)
	p.Do(func(u ggui.UI) {
		if !middle.Update(u, Toast("Middle tall", long).Duration(0)) {
			t.Error("Update on the middle notice reported false")
		}
	})
	p.Frame()
	if got := statusNames(p); len(got) != 3 {
		t.Fatalf("notices after update = %v, want three", got)
	}
	older := toastRect(t, p, "Older")
	mid := toastRect(t, p, "Middle tall")
	newest := toastRect(t, p, "Newest")
	if newest != newestBefore {
		t.Fatalf("newest notice moved from %v to %v", newestBefore, newest)
	}
	if mid.Size.H <= middleBefore.Size.H {
		t.Fatalf("updated middle notice height %v, want taller than %v", mid.Size.H, middleBefore.Size.H)
	}
	// It stays between the other two: its bottom where it was, above the newest.
	if got, want := mid.Origin.Y+mid.Size.H, middleBefore.Origin.Y+middleBefore.Size.H; got != want {
		t.Fatalf("updated middle notice bottom = %v, want %v (its slot)", got, want)
	}
	if gap := newest.Origin.Y - (mid.Origin.Y + mid.Size.H); gap < 10 {
		t.Fatalf("updated middle notice %v overlaps newest %v", mid, newest)
	}
	// The older one moves up by the height the middle one gained.
	if gap := mid.Origin.Y - (older.Origin.Y + older.Size.H); gap < 10 {
		t.Fatalf("older notice %v overlaps the updated middle %v", older, mid)
	}
	if got, want := olderBefore.Origin.Y-older.Origin.Y, mid.Size.H-middleBefore.Size.H; got != want {
		t.Fatalf("older notice moved up %v, want %v", got, want)
	}
}

func TestToastHandleAfterDismissAndZeroValue(t *testing.T) {
	t.Parallel()
	p := ggui.NewProbe(widget.EmptyBox().Size(600, 500), ggui.Sz(600, 500))
	defer p.Close()
	p.Advance(0)

	var zero ToastHandle
	var ok bool
	p.Do(func(u ggui.UI) { ok = zero.Update(u, Toast("Zero", "")) })
	zero.Dismiss()
	if ok || zero.Active() {
		t.Fatal("zero ToastHandle reported a notice")
	}
	var zeroOverlay ggui.OverlayHandle
	p.Do(func(u ggui.UI) { ok = zeroOverlay.Update(u, Toast("Zero", "").Overlay()) })
	zeroOverlay.Dismiss()
	if ok || zeroOverlay.Active() {
		t.Fatal("zero OverlayHandle reported an overlay")
	}

	var h ToastHandle
	p.Do(func(u ggui.UI) { h = Toast("Gone", "").Duration(0).Show(u) })
	p.Frame()
	if !h.Active() {
		t.Fatal("shown notice not active")
	}
	var dismiss ggui.Cleanup = h.Dismiss
	dismiss()
	h.Dismiss()
	p.Frame()
	if h.Active() {
		t.Fatal("dismissed notice still active")
	}
	p.Do(func(u ggui.UI) { ok = h.Update(u, Toast("Back", "").Duration(0)) })
	p.Frame()
	if ok {
		t.Fatal("Update after Dismiss reported true")
	}
	if got := statusNames(p); len(got) != 0 {
		t.Fatalf("Update after Dismiss re-showed the notice: %v", got)
	}

	// A notice closed by its own button has gone too.
	p.Do(func(u ggui.UI) { h = Toast("Closable", "").Duration(0).Show(u) })
	p.Frame()
	p.Tap("Dismiss Closable")
	p.Do(func(u ggui.UI) { ok = h.Update(u, Toast("Back", "").Duration(0)) })
	if ok || h.Active() {
		t.Fatal("Update after the close button reported true")
	}
}

func TestToastHandleUpdateKeepsDismissButtonState(t *testing.T) {
	t.Parallel()
	p := ggui.NewProbe(Button("Background", func(ggui.UI) {}), ggui.Sz(600, 500))
	defer p.Close()
	p.Advance(0)

	var h ToastHandle
	p.Do(func(u ggui.UI) { h = Toast("Step 1", "").Loading().Show(u) })
	p.Frame()

	// Focus the notice's close button from the keyboard.
	for range 4 {
		if n, ok := p.Semantics().Focused(); ok && n.Name == "Dismiss Step 1" {
			break
		}
		p.Type(ggui.Mods{}, ggui.KeyTab)
	}
	if n, ok := p.Semantics().Focused(); !ok || n.Name != "Dismiss Step 1" {
		t.Fatalf("focused = %q, %v; want the notice's close button", n.Name, ok)
	}
	p.Do(func(u ggui.UI) { h.Update(u, Toast("Step 2", "").Loading()) })
	p.Frame()
	if n, ok := p.Semantics().Focused(); !ok || n.Name != "Dismiss Step 2" {
		t.Fatalf("after Update focused = %q, %v; want the updated close button", n.Name, ok)
	}

	// A press that began on the old close button finishes on the new one.
	btn, ok := p.Find("Dismiss Step 2")
	if !ok {
		t.Fatal("no close button")
	}
	p.Move(btn.Center())
	p.Press(btn.Center())
	p.Do(func(u ggui.UI) { h.Update(u, Toast("Step 3", "").Loading()) })
	p.Frame()
	p.Release(btn.Center())
	p.Frame()
	if h.Active() {
		t.Fatal("a press across Update did not close the notice")
	}
}

func TestToastAdoptCarriesIdentityAndButtonState(t *testing.T) {
	t.Parallel()
	a := newToastOverlayWidget(Toast("A", "").Action("Undo", nil), func() {})
	other := newToastOverlayWidget(Toast("Other", ""), func() {})
	if a.HitID() == other.HitID() || a.dismissBtn.HitID() == other.dismissBtn.HitID() {
		t.Fatal("two notices share an identity")
	}
	a.dismissBtn.inter.Hovered = true
	a.dismissBtn.inter.Focused, a.dismissBtn.inter.FocusVisible = true, true
	a.actionBtn.inter.Pressed = true

	b := newToastOverlayWidget(Toast("B", "").Action("Redo", nil), func() {})
	b.Adopt(a)
	if b.HitID() != a.HitID() {
		t.Fatal("updated notice did not take the identity of the one it replaced")
	}
	if b.dismissBtn.HitID() != a.dismissBtn.HitID() || b.actionBtn.HitID() != a.actionBtn.HitID() {
		t.Fatal("updated notice's buttons not keyed by the adopted identity")
	}
	if s := b.dismissBtn.inter; !s.Hovered || !s.Focused || !s.FocusVisible {
		t.Fatalf("close button state not carried: %+v", s)
	}
	if !b.actionBtn.inter.Pressed {
		t.Fatal("action button press not carried")
	}
	if b.dismissBtn.HitID() == other.dismissBtn.HitID() {
		t.Fatal("updated notice's close button shares a key with another notice")
	}
}
