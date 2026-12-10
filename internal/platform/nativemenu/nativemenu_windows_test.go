//go:build windows

package nativemenu

import (
	"image"
	"image/color"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

func TestResolveTrayIconSize(t *testing.T) {
	// Explicit DPI (e.g., from WM_DPICHANGED) uses GetSystemMetricsForDpi directly.
	var gotIndex int
	var gotDPI uint32
	size := resolveTrayIconSize(
		144,
		func() uint32 { t.Fatal("getWindowDPI should not be called when dpi is given"); return 96 },
		func(index int, dpi uint32) int {
			gotIndex, gotDPI = index, dpi
			return 24
		},
		func(int) int { t.Fatal("fallback GetSystemMetrics should not be called"); return 16 },
	)
	if size != 24 || gotIndex != smCxSmIcon || gotDPI != 144 {
		t.Fatalf("explicit DPI: size=%d index=%d dpi=%d, want 24, %d, 144", size, gotIndex, gotDPI, smCxSmIcon)
	}

	// Zero DPI queries GetDpiForWindow first, then GetSystemMetricsForDpi.
	gotDPI = 0
	size = resolveTrayIconSize(
		0,
		func() uint32 { return 192 },
		func(index int, dpi uint32) int {
			gotDPI = dpi
			return 32
		},
		func(int) int { return 16 },
	)
	if size != 32 || gotDPI != 192 {
		t.Fatalf("window DPI: size=%d dpi=%d, want 32, 192", size, gotDPI)
	}

	// Missing GetSystemMetricsForDpi falls back to GetSystemMetrics.
	size = resolveTrayIconSize(144, nil, nil, func(index int) int {
		if index != smCxSmIcon {
			t.Fatalf("fallback index=%d, want %d", index, smCxSmIcon)
		}
		return 20
	})
	if size != 20 {
		t.Fatalf("fallback metrics: size=%d, want 20", size)
	}

	// All queries returning 0 fall back to 16.
	size = resolveTrayIconSize(0, func() uint32 { return 0 }, func(int, uint32) int { return 0 }, func(int) int { return 0 })
	if size != 16 {
		t.Fatalf("default fallback: size=%d, want 16", size)
	}
}

func TestDPIFromWParam(t *testing.T) {
	// WM_DPICHANGED packs X DPI in LOWORD and Y DPI in HIWORD.
	wparam := uintptr(144)<<16 | uintptr(144)
	if got := dpiFromWParam(wparam); got != 144 {
		t.Fatalf("dpiFromWParam = %d, want 144", got)
	}
}

func TestComposeTrayTooltip(t *testing.T) {
	cases := []struct {
		tooltip, title, want string
	}{
		{"", "", ""},
		{"Mako", "", "Mako"},
		{"", "3", "3"},
		{"Mako", "3", "Mako — 3"},
		{"Mako", "Mako", "Mako"},
		{"  Mako  ", "  2 running ", "Mako — 2 running"},
	}
	for _, tc := range cases {
		if got := composeTrayTooltip(tc.tooltip, tc.title); got != tc.want {
			t.Errorf("composeTrayTooltip(%q, %q) = %q, want %q", tc.tooltip, tc.title, got, tc.want)
		}
	}
}

func TestCopyUTF16Z(t *testing.T) {
	var buf [6]uint16 // max 5 UTF-16 code units + NUL
	copyUTF16Z(buf[:], "hello")
	if got := windows.UTF16ToString(buf[:]); got != "hello" {
		t.Fatalf("exact fit: got %q, want %q", got, "hello")
	}

	// Emoji is 2 UTF-16 code units (surrogate pair); putting it at index 4..5
	// would split the surrogate pair if truncated naively at 5 code units.
	copyUTF16Z(buf[:], "abcd🚀")
	if got := windows.UTF16ToString(buf[:]); got != "abcd" {
		t.Fatalf("surrogate boundary: got %q, want %q", got, "abcd")
	}

	var tip [128]uint16
	long := strings.Repeat("a", 200)
	copyUTF16Z(tip[:], long)
	if got := windows.UTF16ToString(tip[:]); len(got) != 127 {
		t.Fatalf("truncated length = %d, want 127", len(got))
	}
	if tip[127] != 0 {
		t.Fatal("tip buffer not NUL-terminated")
	}
}

func TestDecodeTrayMessage(t *testing.T) {
	// NOTIFYICON_VERSION_4 with positive coordinates.
	v4 := decodeTrayMessage(uintptr(640)|uintptr(480)<<16, uintptr(ninSelect)|uintptr(3)<<16)
	if v4.key != 3 || v4.event != ninSelect || v4.x != 640 || v4.y != 480 || v4.legacyFormat || v4.needCursorPos {
		t.Fatalf("v4 message = %+v", v4)
	}

	// Negative coordinates on a secondary monitor left of primary.
	negX := int16(-120)
	negY := int16(-40)
	neg := decodeTrayMessage(uintptr(uint16(negX))|uintptr(uint16(negY))<<16, uintptr(wmContextMenu)|uintptr(2)<<16)
	if neg.key != 2 || neg.x != -120 || neg.y != -40 || neg.needCursorPos {
		t.Fatalf("negative coords = %+v", neg)
	}

	// Zero coordinates (e.g. keyboard activation) trigger GetCursorPos fallback.
	zero := decodeTrayMessage(0, uintptr(ninKeySelect)|uintptr(1)<<16)
	if zero.key != 1 || !zero.needCursorPos || zero.legacyFormat {
		t.Fatalf("zero coords = %+v", zero)
	}

	// Legacy shell message: wparam=key, lparam=WM_LBUTTONUP (HIWORD == 0).
	legacy := decodeTrayMessage(uintptr(5), uintptr(wmLButtonUp))
	if legacy.key != 5 || legacy.event != wmLButtonUp || !legacy.legacyFormat || !legacy.needCursorPos {
		t.Fatalf("legacy message = %+v", legacy)
	}
}

func TestResolveTrayAction(t *testing.T) {
	// Left-click with both Menu and ClickID invokes ClickID; right-click opens Menu.
	if got := resolveTrayAction(ninSelect, false, true, 7); got != trayActionClick {
		t.Fatalf("ninSelect with menu+click = %v, want trayActionClick", got)
	}
	if got := resolveTrayAction(ninKeySelect, false, true, 7); got != trayActionClick {
		t.Fatalf("ninKeySelect with menu+click = %v, want trayActionClick", got)
	}
	if got := resolveTrayAction(wmContextMenu, false, true, 7); got != trayActionMenu {
		t.Fatalf("wmContextMenu with menu+click = %v, want trayActionMenu", got)
	}

	// Left-click with Menu only opens Menu.
	if got := resolveTrayAction(ninSelect, false, true, 0); got != trayActionMenu {
		t.Fatalf("ninSelect with menu only = %v, want trayActionMenu", got)
	}

	// Right-click with ClickID only does nothing.
	if got := resolveTrayAction(wmContextMenu, false, false, 7); got != trayActionNone {
		t.Fatalf("wmContextMenu with click only = %v, want trayActionNone", got)
	}

	// Under v4 (allowLegacy=false), WM_LBUTTONUP/WM_RBUTTONUP are ignored so
	// Explorer does not fire actions twice before NIN_SELECT/WM_CONTEXTMENU.
	if got := resolveTrayAction(wmLButtonUp, false, true, 7); got != trayActionNone {
		t.Fatalf("v4 wmLButtonUp = %v, want trayActionNone", got)
	}
	if got := resolveTrayAction(wmRButtonUp, false, true, 7); got != trayActionNone {
		t.Fatalf("v4 wmRButtonUp = %v, want trayActionNone", got)
	}

	// Legacy fallback (allowLegacy=true) dispatches WM_LBUTTONUP/WM_RBUTTONUP.
	if got := resolveTrayAction(wmLButtonUp, true, true, 7); got != trayActionClick {
		t.Fatalf("legacy wmLButtonUp with menu+click = %v, want trayActionClick", got)
	}
	if got := resolveTrayAction(wmLButtonUp, true, true, 0); got != trayActionMenu {
		t.Fatalf("legacy wmLButtonUp with menu only = %v, want trayActionMenu", got)
	}
	if got := resolveTrayAction(wmRButtonUp, true, true, 7); got != trayActionMenu {
		t.Fatalf("legacy wmRButtonUp with menu+click = %v, want trayActionMenu", got)
	}
}

func TestTintTemplateNRGBAZerosTransparentRGB(t *testing.T) {
	for _, tc := range []struct {
		name    string
		light   bool
		wantInk uint8
	}{
		{"dark taskbar", false, 0xFF},
		{"light taskbar", true, 0x00},
	} {
		t.Run(tc.name, func(t *testing.T) {
			img := image.NewNRGBA(image.Rect(0, 0, 2, 1))
			img.SetNRGBA(0, 0, color.NRGBA{R: 12, G: 34, B: 56, A: 0})
			img.SetNRGBA(1, 0, color.NRGBA{R: 12, G: 34, B: 56, A: 180})

			tintTemplateNRGBA(img, tc.light)

			transparent := img.NRGBAAt(0, 0)
			if transparent != (color.NRGBA{R: 0, G: 0, B: 0, A: 0}) {
				t.Fatalf("transparent pixel = %+v, want zeroed RGBA", transparent)
			}
			tinted := img.NRGBAAt(1, 0)
			want := color.NRGBA{R: tc.wantInk, G: tc.wantInk, B: tc.wantInk, A: 180}
			if tinted != want {
				t.Fatalf("opaque/semi pixel = %+v, want %+v", tinted, want)
			}
		})
	}
}
