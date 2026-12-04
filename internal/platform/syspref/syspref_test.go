package syspref

import (
	"image/color"
	"math"
	"runtime"
	"testing"

	"github.com/ironpark/ggui/internal/platform/dbus"
)

func TestUnwrapPortalVariant(t *testing.T) {
	t.Parallel()

	single := dbus.Variant{Sig: "u", Val: uint32(1)}
	if got := unwrapPortalVariant(single); got != uint32(1) {
		t.Fatalf("single variant = %#v, want uint32(1)", got)
	}

	double := dbus.Variant{Sig: "v", Val: dbus.Variant{Sig: "u", Val: uint32(2)}}
	if got := unwrapPortalVariant(double); got != uint32(2) {
		t.Fatalf("double variant = %#v, want uint32(2)", got)
	}

	if got := unwrapPortalVariant(true); got != true {
		t.Fatalf("plain bool = %#v, want true", got)
	}
}

func TestParsePortalAccentColor(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		in     any
		want   color.NRGBA
		wantOK bool
	}{
		{
			name:   "single variant valid sRGB",
			in:     dbus.Variant{Sig: "(ddd)", Val: []any{0.0, 0.5, 1.0}},
			want:   color.NRGBA{R: 0, G: 128, B: 255, A: 255},
			wantOK: true,
		},
		{
			name:   "double variant valid sRGB",
			in:     dbus.Variant{Sig: "v", Val: dbus.Variant{Sig: "(ddd)", Val: []any{1.0, 0.0, 0.2}}},
			want:   color.NRGBA{R: 255, G: 0, B: 51, A: 255},
			wantOK: true,
		},
		{
			name:   "negative component yields transparent zero",
			in:     dbus.Variant{Sig: "(ddd)", Val: []any{-0.1, 0.5, 0.5}},
			want:   color.NRGBA{},
			wantOK: true,
		},
		{
			name:   "component above 1 yields transparent zero",
			in:     dbus.Variant{Sig: "(ddd)", Val: []any{0.2, 1.01, 0.5}},
			want:   color.NRGBA{},
			wantOK: true,
		},
		{
			name:   "NaN component yields transparent zero",
			in:     dbus.Variant{Sig: "(ddd)", Val: []any{math.NaN(), 0.5, 0.5}},
			want:   color.NRGBA{},
			wantOK: true,
		},
		{
			name:   "Inf component yields transparent zero",
			in:     dbus.Variant{Sig: "(ddd)", Val: []any{0.2, math.Inf(1), 0.5}},
			want:   color.NRGBA{},
			wantOK: true,
		},
		{
			name:   "negative Inf component yields transparent zero",
			in:     dbus.Variant{Sig: "(ddd)", Val: []any{0.2, math.Inf(-1), 0.5}},
			want:   color.NRGBA{},
			wantOK: true,
		},
		{
			name:   "wrong tuple length rejected",
			in:     dbus.Variant{Sig: "(dd)", Val: []any{0.2, 0.5}},
			want:   color.NRGBA{},
			wantOK: false,
		},
		{
			name:   "wrong element type rejected",
			in:     dbus.Variant{Sig: "(uuu)", Val: []any{uint32(1), uint32(2), uint32(3)}},
			want:   color.NRGBA{},
			wantOK: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, ok := parsePortalAccentColor(tc.in)
			if ok != tc.wantOK || got != tc.want {
				t.Fatalf("parsePortalAccentColor(%#v) = (%+v, %v), want (%+v, %v)", tc.in, got, ok, tc.want, tc.wantOK)
			}
		})
	}
}

func TestPortalStateReducedMotionPriorityOverGnomeFallback(t *testing.T) {
	t.Parallel()

	// GNOME fallback alone: enable-animations == false -> ReducedMotion true.
	var st portalState
	if !st.apply(portalNSGnome, portalKeyGnomeAnimations, dbus.Variant{Sig: "b", Val: false}) {
		t.Fatal("expected gnome enable-animations apply to succeed")
	}
	if !st.snapshot().ReducedMotion {
		t.Fatal("ReducedMotion = false, want true when GNOME enable-animations is false")
	}

	// Standard org.freedesktop.appearance/reduced-motion takes precedence over GNOME fallback.
	if !st.apply(portalNSAppearance, portalKeyReducedMotion, dbus.Variant{Sig: "v", Val: dbus.Variant{Sig: "u", Val: uint32(0)}}) {
		t.Fatal("expected appearance reduced-motion apply to succeed")
	}
	if st.snapshot().ReducedMotion {
		t.Fatal("ReducedMotion = true, want false when appearance/reduced-motion is 0")
	}

	// A later GNOME update must not override an explicit appearance/reduced-motion value.
	st.apply(portalNSGnome, portalKeyGnomeAnimations, dbus.Variant{Sig: "b", Val: false})
	if st.snapshot().ReducedMotion {
		t.Fatal("GNOME fallback overrode appearance/reduced-motion")
	}

	// Live update to appearance/reduced-motion == 1 flips ReducedMotion on.
	st.apply(portalNSAppearance, portalKeyReducedMotion, dbus.Variant{Sig: "u", Val: uint32(1)})
	if !st.snapshot().ReducedMotion {
		t.Fatal("ReducedMotion = false, want true after reduced-motion == 1")
	}

	// High contrast and accent color updates.
	st.apply(portalNSAppearance, portalKeyContrast, dbus.Variant{Sig: "u", Val: uint32(1)})
	st.apply(portalNSAppearance, portalKeyAccentColor, dbus.Variant{Sig: "(ddd)", Val: []any{0.0, 0.5, 1.0}})
	snap := st.snapshot()
	if !snap.HighContrast {
		t.Fatal("HighContrast = false, want true")
	}
	wantAccent := color.NRGBA{R: 0, G: 128, B: 255, A: 255}
	if snap.AccentColor != wantAccent {
		t.Fatalf("AccentColor = %+v, want %+v", snap.AccentColor, wantAccent)
	}

	// Out-of-range accent color clears accent to transparent zero.
	st.apply(portalNSAppearance, portalKeyAccentColor, dbus.Variant{Sig: "(ddd)", Val: []any{-1.0, -1.0, -1.0}})
	if got := st.snapshot().AccentColor; got != (color.NRGBA{}) {
		t.Fatalf("AccentColor after unset = %+v, want zero", got)
	}
}

func TestParseWindowsDWMColor(t *testing.T) {
	t.Parallel()

	// Windows blue: R=0x00, G=0x78, B=0xD4 stored as 0xFFD47800 (AABBGGRR).
	got := parseWindowsDWMColor(0xFFD47800)
	want := color.NRGBA{R: 0x00, G: 0x78, B: 0xD4, A: 255}
	if got != want {
		t.Fatalf("parseWindowsDWMColor(0xFFD47800) = %+v, want %+v", got, want)
	}

	// Alpha byte is normalized to 255 (opaque).
	got = parseWindowsDWMColor(0x00112233)
	want = color.NRGBA{R: 0x33, G: 0x22, B: 0x11, A: 255}
	if got != want {
		t.Fatalf("parseWindowsDWMColor(0x00112233) = %+v, want %+v", got, want)
	}
}

func TestReadSnapshotAndWatchSmoke(t *testing.T) {
	// Real OS smoke test: on macOS this exercises [NSWorkspace sharedWorkspace]
	// and [NSColor controlAccentColor] converted to sRGBColorSpace without
	// crashing on the catalog color.
	snap := ReadSnapshot()
	if runtime.GOOS == "darwin" && snap.AccentColor.A == 0 {
		t.Logf("macOS ReadSnapshot returned transparent accent color (headless/unusual environment): %+v", snap)
	}
	stop := Watch(func(Snapshot) {})
	stop()
	stop() // idempotent
}
