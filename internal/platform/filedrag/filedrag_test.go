package filedrag

import (
	"bytes"
	"encoding/binary"
	"errors"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/ironpark/ggwd/native"
)

func TestEncodeURIList(t *testing.T) {
	t.Parallel()

	t.Run("special characters and unicode", func(t *testing.T) {
		paths := []string{
			"/tmp/hello world/file%20#1?a=b.txt",
			"/tmp/한글/ファイル/🚀.png",
			"/tmp/unreserved-._~/ok.dat",
		}
		got, err := encodeURIList(paths)
		if err != nil {
			t.Fatalf("encodeURIList failed: %v", err)
		}
		want := strings.Join([]string{
			"file:///tmp/hello%20world/file%2520%231%3Fa%3Db.txt",
			"file:///tmp/%ED%95%9C%EA%B8%80/%E3%83%95%E3%82%A1%E3%82%A4%E3%83%AB/%F0%9F%9A%80.png",
			"file:///tmp/unreserved-._~/ok.dat",
		}, "\r\n") + "\r\n"
		if string(got) != want {
			t.Fatalf("encodeURIList mismatch:\ngot:  %q\nwant: %q", string(got), want)
		}
	})

	t.Run("empty input rejected", func(t *testing.T) {
		if _, err := encodeURIList(nil); err == nil {
			t.Fatal("expected error for nil paths")
		}
		if _, err := encodeURIList([]string{""}); err == nil {
			t.Fatal("expected error for empty path")
		}
	})

	t.Run("200 KiB payload cap", func(t *testing.T) {
		// Each entry is "file:///" + 990 'a's + "\r\n" = 1000 bytes.
		entry := "/" + strings.Repeat("a", 991)
		under := make([]string, 200) // 200,000 bytes <= 204,800
		for i := range under {
			under[i] = entry
		}
		if got, err := encodeURIList(under); err != nil {
			t.Fatalf("expected payload under 200 KiB to succeed, got %v", err)
		} else if len(got) > maxURIListBytes {
			t.Fatalf("payload len %d exceeded cap %d", len(got), maxURIListBytes)
		}

		over := make([]string, 210) // 210,000 bytes > 204,800
		for i := range over {
			over[i] = entry
		}
		_, err := encodeURIList(over)
		if !errors.Is(err, ErrPayloadTooLarge) {
			t.Fatalf("expected ErrPayloadTooLarge, got %v", err)
		}
	})
}

func TestEncodeDropFiles(t *testing.T) {
	t.Parallel()

	paths := []string{
		`C:\Users\Alice\my file.txt`,
		`D:\한글\🚀.png`,
	}
	raw := encodeDropFiles(paths)
	if len(raw) < 22 {
		t.Fatalf("DROPFILES buffer too short: %d", len(raw))
	}
	if pFiles := binary.LittleEndian.Uint32(raw[0:4]); pFiles != 20 {
		t.Fatalf("pFiles = %d, want 20", pFiles)
	}
	for i := 4; i < 16; i++ {
		if raw[i] != 0 {
			t.Fatalf("header byte %d = %d, want 0", i, raw[i])
		}
	}
	if fWide := binary.LittleEndian.Uint32(raw[16:20]); fWide != 1 {
		t.Fatalf("fWide = %d, want 1", fWide)
	}

	// Decode UTF-16LE body and verify double-NUL termination.
	body := raw[20:]
	if len(body)%2 != 0 {
		t.Fatalf("UTF-16 body has odd byte length %d", len(body))
	}
	units := make([]uint16, len(body)/2)
	for i := range units {
		units[i] = binary.LittleEndian.Uint16(body[i*2 : i*2+2])
	}
	if len(units) < 2 || units[len(units)-1] != 0 || units[len(units)-2] != 0 {
		t.Fatalf("missing double-NUL terminator: last units = %v", units[max(0, len(units)-3):])
	}

	var decoded []string
	start := 0
	for i := 0; i < len(units)-1; i++ {
		if units[i] == 0 {
			decoded = append(decoded, string(utf16.Decode(units[start:i])))
			start = i + 1
		}
	}
	if len(decoded) != len(paths) {
		t.Fatalf("decoded %d paths (%v), want %d (%v)", len(decoded), decoded, len(paths), paths)
	}
	for i := range paths {
		if decoded[i] != paths[i] {
			t.Fatalf("path[%d] = %q, want %q", i, decoded[i], paths[i])
		}
	}
}

func TestXDNDMessageHelpers(t *testing.T) {
	t.Parallel()

	t.Run("XdndEnter", func(t *testing.T) {
		ev := xdndEnterMsg(0x1001, 0x2002, 300, 400, 7)
		if ev[0] != x11EventClientMessage || ev[1] != 32 {
			t.Fatalf("unexpected header: type=%d format=%d", ev[0], ev[1])
		}
		if got := binary.LittleEndian.Uint32(ev[4:8]); got != 0x1001 {
			t.Fatalf("window = 0x%x, want 0x1001", got)
		}
		if got := binary.LittleEndian.Uint32(ev[8:12]); got != 300 {
			t.Fatalf("msgType = %d, want 300", got)
		}
		if got := binary.LittleEndian.Uint32(ev[12:16]); got != 0x2002 {
			t.Fatalf("d0(srcWin) = 0x%x, want 0x2002", got)
		}
		// Version capped at 5, bit 0 (more than 3 types) cleared.
		if got := binary.LittleEndian.Uint32(ev[16:20]); got != (5 << 24) {
			t.Fatalf("d1(flags) = 0x%x, want 0x%x", got, uint32(5<<24))
		}
		if got := binary.LittleEndian.Uint32(ev[20:24]); got != 400 {
			t.Fatalf("d2(uriListAtom) = %d, want 400", got)
		}
	})

	t.Run("XdndPosition", func(t *testing.T) {
		ev := xdndPositionMsg(0x1001, 0x2002, 301, 1234, -56, 99999, 500)
		coords := binary.LittleEndian.Uint32(ev[20:24])
		gotX := int16(uint16(coords >> 16))
		gotY := int16(uint16(coords & 0xffff))
		if gotX != 1234 || gotY != -56 {
			t.Fatalf("coords = (%d, %d), want (1234, -56)", gotX, gotY)
		}
		if got := binary.LittleEndian.Uint32(ev[24:28]); got != 99999 {
			t.Fatalf("timestamp = %d, want 99999", got)
		}
		if got := binary.LittleEndian.Uint32(ev[28:32]); got != 500 {
			t.Fatalf("action = %d, want 500", got)
		}
	})

	t.Run("XdndLeave and XdndDrop", func(t *testing.T) {
		leave := xdndLeaveMsg(0x1001, 0x2002, 302)
		if binary.LittleEndian.Uint32(leave[8:12]) != 302 || binary.LittleEndian.Uint32(leave[12:16]) != 0x2002 {
			t.Fatalf("unexpected XdndLeave: %v", leave)
		}
		drop := xdndDropMsg(0x1001, 0x2002, 303, 777)
		if binary.LittleEndian.Uint32(drop[8:12]) != 303 || binary.LittleEndian.Uint32(drop[20:24]) != 777 {
			t.Fatalf("unexpected XdndDrop: %v", drop)
		}
	})

	t.Run("XdndStatus and XdndFinished parsing", func(t *testing.T) {
		var statusData [20]byte
		binary.LittleEndian.PutUint32(statusData[0:4], 0x3003)
		binary.LittleEndian.PutUint32(statusData[4:8], 0x3) // accept | wantPosition
		binary.LittleEndian.PutUint32(statusData[8:12], (uint32(uint16(100))<<16)|uint32(uint16(200)))
		binary.LittleEndian.PutUint32(statusData[12:16], (uint32(uint16(300))<<16)|uint32(uint16(400)))
		binary.LittleEndian.PutUint32(statusData[16:20], 500)

		win, accept, wantPos, rect, action := parseXdndStatus(statusData)
		if win != 0x3003 || !accept || !wantPos || rect != [4]int16{100, 200, 300, 400} || action != 500 {
			t.Fatalf("parseXdndStatus = (%x, %v, %v, %v, %d)", win, accept, wantPos, rect, action)
		}

		var finData [20]byte
		binary.LittleEndian.PutUint32(finData[0:4], 0x3003)
		binary.LittleEndian.PutUint32(finData[4:8], 1)
		binary.LittleEndian.PutUint32(finData[8:12], 500)
		finWin, accepted, finAct := parseXdndFinished(finData)
		if finWin != 0x3003 || !accepted || finAct != 500 {
			t.Fatalf("parseXdndFinished = (%x, %v, %d)", finWin, accepted, finAct)
		}
	})

	t.Run("SelectionNotify", func(t *testing.T) {
		ev := buildSelectionNotify(42, 0x1111, 10, 20, 30)
		if ev[0] != x11EventSelectionNotify {
			t.Fatalf("opcode = %d, want %d", ev[0], x11EventSelectionNotify)
		}
		if binary.LittleEndian.Uint32(ev[4:8]) != 42 ||
			binary.LittleEndian.Uint32(ev[8:12]) != 0x1111 ||
			binary.LittleEndian.Uint32(ev[12:16]) != 10 ||
			binary.LittleEndian.Uint32(ev[16:20]) != 20 ||
			binary.LittleEndian.Uint32(ev[20:24]) != 30 {
			t.Fatalf("unexpected SelectionNotify bytes: %x", ev)
		}
		if !bytes.Equal(ev[24:32], make([]byte, 8)) {
			t.Fatalf("trailing SelectionNotify bytes not zero: %x", ev[24:32])
		}
	})
}

func TestFreedesktopDragSupported(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		plat    native.Platform
		display string
		want    bool
	}{
		{"x11 with display", native.PlatformX11, ":0", true},
		{"x11 without display", native.PlatformX11, "", false},
		{"wayland with xwayland display", native.PlatformWayland, ":0", false},
		{"pure wayland", native.PlatformWayland, "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := freedesktopDragSupported(tc.plat, tc.display); got != tc.want {
				t.Fatalf("freedesktopDragSupported(%v, %q) = %v, want %v", tc.plat, tc.display, got, tc.want)
			}
		})
	}
}
