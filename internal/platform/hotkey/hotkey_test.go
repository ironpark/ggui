package hotkey

import (
	"encoding/binary"
	"errors"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ironpark/ggui/internal/platform/x11"
	"github.com/ironpark/ggwd"
)

func TestKeymapCoverage(t *testing.T) {
	t.Parallel()

	commonKeys := []ggwd.Key{
		ggwd.KeyA, ggwd.KeyB, ggwd.KeyC, ggwd.KeyD, ggwd.KeyE, ggwd.KeyF, ggwd.KeyG,
		ggwd.KeyH, ggwd.KeyI, ggwd.KeyJ, ggwd.KeyK, ggwd.KeyL, ggwd.KeyM, ggwd.KeyN,
		ggwd.KeyO, ggwd.KeyP, ggwd.KeyQ, ggwd.KeyR, ggwd.KeyS, ggwd.KeyT, ggwd.KeyU,
		ggwd.KeyV, ggwd.KeyW, ggwd.KeyX, ggwd.KeyY, ggwd.KeyZ,
		ggwd.KeyDigit0, ggwd.KeyDigit1, ggwd.KeyDigit2, ggwd.KeyDigit3, ggwd.KeyDigit4,
		ggwd.KeyDigit5, ggwd.KeyDigit6, ggwd.KeyDigit7, ggwd.KeyDigit8, ggwd.KeyDigit9,
		ggwd.KeyF1, ggwd.KeyF2, ggwd.KeyF3, ggwd.KeyF4, ggwd.KeyF5, ggwd.KeyF6,
		ggwd.KeyF7, ggwd.KeyF8, ggwd.KeyF9, ggwd.KeyF10, ggwd.KeyF11, ggwd.KeyF12,
		ggwd.KeyF13, ggwd.KeyF14, ggwd.KeyF15, ggwd.KeyF16, ggwd.KeyF17, ggwd.KeyF18,
		ggwd.KeyF19, ggwd.KeyF20,
		ggwd.KeySpace, ggwd.KeyEnter, ggwd.KeyTab, ggwd.KeyEscape,
		ggwd.KeyBackspace, ggwd.KeyDelete,
		ggwd.KeyArrowUp, ggwd.KeyArrowDown, ggwd.KeyArrowLeft, ggwd.KeyArrowRight,
		ggwd.KeyHome, ggwd.KeyEnd, ggwd.KeyPageUp, ggwd.KeyPageDown,
		ggwd.KeyMinus, ggwd.KeyEqual, ggwd.KeyBracketLeft, ggwd.KeyBracketRight,
		ggwd.KeyBackslash, ggwd.KeySemicolon, ggwd.KeyQuote, ggwd.KeyBackquote,
		ggwd.KeyComma, ggwd.KeyPeriod, ggwd.KeySlash,
	}

	seenDarwin := map[uint32]ggwd.Key{}
	seenX11 := map[uint32]ggwd.Key{}
	for _, k := range commonKeys {
		dc, ok := darwinKeycode(k)
		if !ok {
			t.Errorf("darwinKeycode missing key %v", k)
		} else if prev, dup := seenDarwin[dc]; dup {
			t.Errorf("darwinKeycode duplicate 0x%x for %v and %v", dc, prev, k)
		} else {
			seenDarwin[dc] = k
		}

		we, ok := windowsKeyMapping(k)
		if !ok || we.vk == 0 {
			t.Errorf("windowsKeyMapping missing key %v", k)
		}

		xs, ok := x11Keysym(k)
		if !ok || xs == 0 {
			t.Errorf("x11Keysym missing key %v", k)
		} else if prev, dup := seenX11[xs]; dup {
			t.Errorf("x11Keysym duplicate 0x%x for %v and %v", xs, prev, k)
		} else {
			seenX11[xs] = k
		}
	}

	// F21..F24 must be mapped on Windows and X11.
	for _, k := range []ggwd.Key{ggwd.KeyF21, ggwd.KeyF22, ggwd.KeyF23, ggwd.KeyF24} {
		if _, ok := windowsKeyMapping(k); !ok {
			t.Errorf("windowsKeyMapping missing %v", k)
		}
		if _, ok := x11Keysym(k); !ok {
			t.Errorf("x11Keysym missing %v", k)
		}
	}
}

func TestX11DisplaySupported(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		env  map[string]string
		want bool
	}{
		{"x11", map[string]string{"DISPLAY": ":0"}, true},
		{"no display", map[string]string{}, false},
		{"wayland display", map[string]string{"DISPLAY": ":0", "WAYLAND_DISPLAY": "wayland-0"}, false},
		{"wayland socket", map[string]string{"DISPLAY": ":0", "WAYLAND_SOCKET": "3"}, false},
		{"wayland socket only", map[string]string{"WAYLAND_SOCKET": "3"}, false},
		{"xdg wayland", map[string]string{"DISPLAY": ":0", "XDG_SESSION_TYPE": "Wayland"}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := x11DisplaySupported(func(k string) string { return tc.env[k] })
			if got != tc.want {
				t.Fatalf("x11DisplaySupported = %v, want %v", got, tc.want)
			}
		})
	}
}

type fakeX11Grab struct {
	mods uint16
	kc   uint8
}

type fakeX11Server struct {
	mu          sync.Mutex
	srv         net.Conn
	grabs       map[fakeX11Grab]int
	grabLog     []fakeX11Grab
	ungrabLog   []fakeX11Grab
	failOnGrab  func(mods uint16, kc uint8) bool
	keymap      map[uint8]uint32
	numLockSlot int // 3..7 (Mod1..Mod5)
	numLockKC   uint8
}

func newFakeX11Server(t *testing.T) (*fakeX11Server, *x11.Conn) {
	t.Helper()
	client, server := net.Pipe()
	t.Cleanup(func() {
		_ = client.Close()
		_ = server.Close()
	})
	fs := &fakeX11Server{
		srv:         server,
		grabs:       map[fakeX11Grab]int{},
		keymap:      map[uint8]uint32{44: 'j', 45: 'k', 77: 0xff7f},
		numLockSlot: 4, // Mod2
		numLockKC:   77,
	}
	go fs.serve()

	conn, err := x11.NewConn(client, 0, "", nil)
	if err != nil {
		t.Fatalf("x11.NewConn: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return fs, conn
}

func (f *fakeX11Server) serve() {
	var setupHdr [12]byte
	if _, err := io.ReadFull(f.srv, setupHdr[:]); err != nil {
		return
	}
	nameLen := int(binary.LittleEndian.Uint16(setupHdr[6:8]))
	dataLen := int(binary.LittleEndian.Uint16(setupHdr[8:10]))
	pad4 := func(n int) int { return (n + 3) &^ 3 }
	extra := make([]byte, pad4(nameLen)+pad4(dataLen))
	if _, err := io.ReadFull(f.srv, extra); err != nil {
		return
	}

	body := make([]byte, 32+40)
	binary.LittleEndian.PutUint32(body[4:8], 0x00400000)
	binary.LittleEndian.PutUint32(body[8:12], 0x001fffff)
	body[20] = 1   // numScreens
	body[26] = 8   // MinKeycode
	body[27] = 100 // MaxKeycode
	binary.LittleEndian.PutUint32(body[32:36], 0x100)
	body[32+38] = 24
	hdr := make([]byte, 8)
	hdr[0] = 1
	binary.LittleEndian.PutUint16(hdr[6:8], uint16(len(body)/4))
	_, _ = f.srv.Write(append(hdr, body...))

	var seq uint16
	for {
		var rh [4]byte
		if _, err := io.ReadFull(f.srv, rh[:]); err != nil {
			return
		}
		seq++
		words := int(binary.LittleEndian.Uint16(rh[2:4]))
		req := make([]byte, words*4)
		copy(req, rh[:])
		if words > 1 {
			if _, err := io.ReadFull(f.srv, req[4:]); err != nil {
				return
			}
		}

		switch rh[0] {
		case 43: // GetInputFocus sync barrier
			var rep [32]byte
			rep[0] = 1
			binary.LittleEndian.PutUint16(rep[2:4], seq)
			_, _ = f.srv.Write(rep[:])

		case 101: // GetKeyboardMapping
			firstKC := req[4]
			count := int(req[5])
			const kpk = 1
			rep := make([]byte, 32+count*kpk*4)
			rep[0] = 1
			rep[1] = kpk
			binary.LittleEndian.PutUint16(rep[2:4], seq)
			binary.LittleEndian.PutUint32(rep[4:8], uint32(count*kpk))
			f.mu.Lock()
			for i := range count {
				kc := uint8(int(firstKC) + i)
				if sym, ok := f.keymap[kc]; ok {
					binary.LittleEndian.PutUint32(rep[32+i*4:36+i*4], sym)
				}
			}
			f.mu.Unlock()
			_, _ = f.srv.Write(rep)

		case 119: // GetModifierMapping
			const kpm = 2
			rep := make([]byte, 32+8*kpm)
			rep[0] = 1
			rep[1] = kpm
			binary.LittleEndian.PutUint16(rep[2:4], seq)
			binary.LittleEndian.PutUint32(rep[4:8], uint32((8*kpm)/4))
			f.mu.Lock()
			rep[32+f.numLockSlot*kpm] = f.numLockKC
			f.mu.Unlock()
			_, _ = f.srv.Write(rep)

		case 33: // GrabKey
			mods := binary.LittleEndian.Uint16(req[8:10])
			kc := req[10]
			f.mu.Lock()
			fail := f.failOnGrab != nil && f.failOnGrab(mods, kc)
			if !fail {
				g := fakeX11Grab{mods: mods, kc: kc}
				f.grabs[g]++
				f.grabLog = append(f.grabLog, g)
			}
			f.mu.Unlock()
			if fail {
				var errPkt [32]byte
				errPkt[0] = 0
				errPkt[1] = x11.ErrCodeAccess
				binary.LittleEndian.PutUint16(errPkt[2:4], seq)
				errPkt[10] = 33
				_, _ = f.srv.Write(errPkt[:])
			}

		case 34: // UngrabKey
			kc := req[1]
			mods := binary.LittleEndian.Uint16(req[8:10])
			f.mu.Lock()
			g := fakeX11Grab{mods: mods, kc: kc}
			f.ungrabLog = append(f.ungrabLog, g)
			if f.grabs[g] > 1 {
				f.grabs[g]--
			} else {
				delete(f.grabs, g)
			}
			f.mu.Unlock()
		}
	}
}

func (f *fakeX11Server) sendKeyEvent(evType, kc uint8, ts uint32, state uint16) {
	var ev [32]byte
	ev[0] = evType
	ev[1] = kc
	binary.LittleEndian.PutUint32(ev[4:8], ts)
	binary.LittleEndian.PutUint16(ev[28:30], state)
	_, _ = f.srv.Write(ev[:])
}

func TestX11ManagerGrabDispatchRepeatAndRollback(t *testing.T) {
	t.Parallel()

	srv, conn := newFakeX11Server(t)
	mgr := newX11Manager(conn)
	t.Cleanup(mgr.Close)

	if mgr.numLock != x11.Mod2 {
		t.Fatalf("numLock = 0x%x, want Mod2 (0x%x)", mgr.numLock, x11.Mod2)
	}

	// 1. Register Ctrl+Shift+K and verify all 4 lock-mask variants are grabbed.
	fired := make(chan struct{}, 8)
	var count atomic.Int32
	specK := Spec{Key: ggwd.KeyK, Mods: ggwd.Mods{Ctrl: true, Shift: true}}
	h, err := mgr.Register(specK, func() {
		count.Add(1)
		fired <- struct{}{}
	})
	if err != nil {
		t.Fatalf("Register(Ctrl+Shift+K): %v", err)
	}

	base := x11.ModControl | x11.ModShift
	wantMasks := []uint16{base, base | x11.ModLock, base | x11.Mod2, base | x11.ModLock | x11.Mod2}
	srv.mu.Lock()
	if len(srv.grabs) != 4 {
		srv.mu.Unlock()
		t.Fatalf("active grabs = %d, want 4", len(srv.grabs))
	}
	for _, m := range wantMasks {
		if srv.grabs[fakeX11Grab{mods: m, kc: 45}] != 1 {
			srv.mu.Unlock()
			t.Fatalf("missing grab for mask 0x%x keycode 45", m)
		}
	}
	srv.mu.Unlock()

	// Duplicate registration in same process returns ErrConflict.
	if _, err := mgr.Register(specK, func() {}); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate Register err = %v, want ErrConflict", err)
	}

	// 2. Dispatch with CapsLock+NumLock active in state.
	srv.sendKeyEvent(x11.EventKeyPress, 45, 100, base|x11.ModLock|x11.Mod2)
	select {
	case <-fired:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for hotkey dispatch")
	}

	// 3. Auto-repeat pair (KeyRelease + KeyPress with identical keycode & timestamp) must be ignored,
	// while a subsequent press with a new timestamp must fire.
	srv.sendKeyEvent(x11.EventKeyRelease, 45, 200, base)
	srv.sendKeyEvent(x11.EventKeyPress, 45, 200, base) // auto-repeat -> ignored
	srv.sendKeyEvent(x11.EventKeyPress, 45, 201, base) // real press -> fires
	select {
	case <-fired:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for post-repeat hotkey dispatch")
	}
	if got := count.Load(); got != 2 {
		t.Fatalf("dispatch count = %d, want 2 (auto-repeat must be filtered)", got)
	}

	// 4. Rollback on BadAccess on the 3rd lock mask (base|Mod2) for Ctrl+J (keycode 44).
	srv.mu.Lock()
	srv.failOnGrab = func(mods uint16, kc uint8) bool {
		return kc == 44 && mods == (x11.ModControl|x11.Mod2)
	}
	srv.mu.Unlock()

	_, err = mgr.Register(Spec{Key: ggwd.KeyJ, Mods: ggwd.Mods{Ctrl: true}}, func() {})
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("Register(Ctrl+J) with BadAccess err = %v, want ErrConflict", err)
	}

	srv.mu.Lock()
	for g := range srv.grabs {
		if g.kc == 44 {
			srv.mu.Unlock()
			t.Fatalf("leaked grab %+v after BadAccess rollback", g)
		}
	}
	var ungrabbedJ []uint16
	for _, g := range srv.ungrabLog {
		if g.kc == 44 {
			ungrabbedJ = append(ungrabbedJ, g.mods)
		}
	}
	srv.mu.Unlock()
	if len(ungrabbedJ) != 2 {
		t.Fatalf("rollback ungrabbed %d masks for keycode 44 (%v), want 2", len(ungrabbedJ), ungrabbedJ)
	}

	// 5. Remove() is idempotent and releases all 4 grabs for K.
	h.Remove()
	h.Remove()

	srv.mu.Lock()
	remaining := len(srv.grabs)
	srv.mu.Unlock()
	if remaining != 0 {
		t.Fatalf("remaining grabs after Remove = %d, want 0", remaining)
	}
}
