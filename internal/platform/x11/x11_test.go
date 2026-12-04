package x11

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"testing"
	"time"
)

func buildFakeSetupReply(rootWin uint32) []byte {
	// Minimal X11 setup reply with 1 screen, 0 formats, 0 vendor, 0 depths.
	body := make([]byte, 32+40)
	binary.LittleEndian.PutUint32(body[4:8], 0x00400000)  // ResourceIDBase
	binary.LittleEndian.PutUint32(body[8:12], 0x001fffff) // ResourceIDMask
	body[20] = 1                                          // numScreens
	body[21] = 0                                          // numFormats
	body[26] = 8                                          // MinKeycode
	body[27] = 255                                        // MaxKeycode
	binary.LittleEndian.PutUint32(body[32:36], rootWin)   // RootWindow
	body[32+38] = 24                                      // RootDepth

	hdr := make([]byte, 8)
	hdr[0] = 1 // Success
	binary.LittleEndian.PutUint16(hdr[6:8], uint16(len(body)/4))
	return append(hdr, body...)
}

func startFakeX11Server(t *testing.T, onReq func(srv net.Conn, opcode uint8, seq uint16, req []byte)) *Conn {
	t.Helper()
	client, server := net.Pipe()
	t.Cleanup(func() {
		_ = client.Close()
		_ = server.Close()
	})
	go func() {
		// Read setup request.
		var setupHdr [12]byte
		if _, err := io.ReadFull(server, setupHdr[:]); err != nil {
			return
		}
		nameLen := int(binary.LittleEndian.Uint16(setupHdr[6:8]))
		dataLen := int(binary.LittleEndian.Uint16(setupHdr[8:10]))
		extra := make([]byte, pad4(nameLen)+pad4(dataLen))
		if _, err := io.ReadFull(server, extra); err != nil {
			return
		}
		_, _ = server.Write(buildFakeSetupReply(0x100))

		var seq uint16
		for {
			var rh [4]byte
			if _, err := io.ReadFull(server, rh[:]); err != nil {
				return
			}
			seq++
			words := int(binary.LittleEndian.Uint16(rh[2:4]))
			req := make([]byte, words*4)
			copy(req, rh[:])
			if words > 1 {
				if _, err := io.ReadFull(server, req[4:]); err != nil {
					return
				}
			}
			if rh[0] == 43 { // GetInputFocus barrier
				var rep [32]byte
				rep[0] = 1
				binary.LittleEndian.PutUint16(rep[2:4], seq)
				_, _ = server.Write(rep[:])
				continue
			}
			if onReq != nil {
				onReq(server, rh[0], seq, req)
			}
		}
	}()
	conn, err := NewConn(client, 0, "MIT-MAGIC-COOKIE-1", []byte{1, 2, 3, 4})
	if err != nil {
		t.Fatalf("NewConn: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func TestParseDisplayAndXAuth(t *testing.T) {
	d, err := ParseDisplay(":1.2")
	if err != nil || d.Host != "" || d.Display != 1 || d.Screen != 2 {
		t.Fatalf("ParseDisplay(:1.2) = %+v, %v", d, err)
	}
	d, err = ParseDisplay("localhost:10")
	if err != nil || d.Host != "localhost" || d.Display != 10 || d.Screen != 0 {
		t.Fatalf("ParseDisplay(localhost:10) = %+v, %v", d, err)
	}

	var buf bytes.Buffer
	writeEntry := func(fam uint16, addr, num, name string, data []byte) {
		_ = binary.Write(&buf, binary.BigEndian, fam)
		for _, s := range [][]byte{[]byte(addr), []byte(num), []byte(name), data} {
			_ = binary.Write(&buf, binary.BigEndian, uint16(len(s)))
			buf.Write(s)
		}
	}
	cookie := []byte{0xaa, 0xbb, 0xcc, 0xdd}
	writeEntry(256, "myhost", "0", "MIT-MAGIC-COOKIE-1", cookie)
	name, got := parseXAuth(&buf, "0", "", "myhost")
	if name != "MIT-MAGIC-COOKIE-1" || !bytes.Equal(got, cookie) {
		t.Fatalf("parseXAuth = %q, %x", name, got)
	}
}

func TestGrabKeyCheckedBadAccessAndEvents(t *testing.T) {
	conn := startFakeX11Server(t, func(srv net.Conn, opcode uint8, seq uint16, req []byte) {
		switch opcode {
		case 16: // InternAtom
			var rep [32]byte
			rep[0] = 1
			binary.LittleEndian.PutUint16(rep[2:4], seq)
			binary.LittleEndian.PutUint32(rep[8:12], 42)
			_, _ = srv.Write(rep[:])
		case 33: // GrabKey
			kc := req[10]
			if kc == 99 {
				// Simulate BadAccess error for keycode 99.
				var errPkt [32]byte
				errPkt[0] = 0
				errPkt[1] = ErrCodeAccess
				binary.LittleEndian.PutUint16(errPkt[2:4], seq)
				errPkt[10] = 33
				_, _ = srv.Write(errPkt[:])
			} else {
				// Emit a synthetic KeyPress event for keycode kc.
				var ev [32]byte
				ev[0] = EventKeyPress
				ev[1] = kc
				binary.LittleEndian.PutUint32(ev[4:8], 12345)
				binary.LittleEndian.PutUint16(ev[28:30], ModControl)
				_, _ = srv.Write(ev[:])
			}
		}
	})

	if conn.Setup.RootWindow != 0x100 {
		t.Fatalf("RootWindow = 0x%x, want 0x100", conn.Setup.RootWindow)
	}
	atom, err := conn.InternAtom("XdndSelection", false)
	if err != nil || atom != 42 {
		t.Fatalf("InternAtom = %d, %v", atom, err)
	}

	// Conflicting GrabKey returns *Error with ErrCodeAccess synchronously.
	err = conn.GrabKeyChecked(conn.Setup.RootWindow, ModControl, 99)
	var xerr *Error
	if !errors.As(err, &xerr) || xerr.Code != ErrCodeAccess {
		t.Fatalf("GrabKeyChecked(99) err = %v, want BadAccess", err)
	}

	// Succeeding GrabKey delivers KeyPress event.
	if err := conn.GrabKeyChecked(conn.Setup.RootWindow, ModControl, 38); err != nil {
		t.Fatalf("GrabKeyChecked(38): %v", err)
	}
	select {
	case ev := <-conn.Events():
		kc, ts, _, _, state := ev.KeyEventFields()
		if ev.Type != EventKeyPress || kc != 38 || ts != 12345 || state != ModControl {
			t.Fatalf("event = %+v (kc=%d ts=%d state=%d)", ev, kc, ts, state)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for KeyPress event")
	}
}
