//go:build unix && !js

package portal

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/ironpark/ggui/internal/platform/dbus"
	"golang.org/x/sys/unix"
)

type ftTestReader struct {
	uc  *net.UnixConn
	fds []int
}

func (r *ftTestReader) Read(p []byte) (int, error) {
	oob := make([]byte, unix.CmsgSpace(4*32))
	n, oobn, _, _, err := r.uc.ReadMsgUnix(p, oob)
	if oobn > 0 {
		if scms, perr := unix.ParseSocketControlMessage(oob[:oobn]); perr == nil {
			for _, scm := range scms {
				if fds, uerr := unix.ParseUnixRights(&scm); uerr == nil {
					for _, fd := range fds {
						unix.CloseOnExec(fd)
						r.fds = append(r.fds, fd)
					}
				}
			}
		}
	}
	return n, err
}

func (r *ftTestReader) takeFDs() []int {
	out := append([]int(nil), r.fds...)
	r.fds = r.fds[:0]
	return out
}

func (r *ftTestReader) closeAll() {
	for _, fd := range r.fds {
		_ = unix.Close(fd)
	}
	r.fds = nil
}

func readFTAuthLine(c net.Conn) (string, error) {
	var line []byte
	var one [1]byte
	for len(line) < 4096 {
		n, err := c.Read(one[:])
		if n > 0 {
			line = append(line, one[0])
			if one[0] == '\n' {
				return string(line), nil
			}
		}
		if err != nil {
			return "", err
		}
	}
	return "", errors.New("auth line too long")
}

type fakeFTTransfer struct {
	autostop bool
	files    []string
}

type fakeFTServer struct {
	mu           sync.Mutex
	nextKey      int
	transfers    map[string]*fakeFTTransfer
	batchSizes   []int
	failOnBatchN int // if >0, fail the Nth AddFiles call (1-based)
	addCallCount atomic.Int32
}

func startFakeFTBus(t *testing.T, state *fakeFTServer) *dbus.Conn {
	t.Helper()
	if state.transfers == nil {
		state.transfers = map[string]*fakeFTTransfer{}
	}
	dir, err := os.MkdirTemp("/tmp", "ft-dbus-*")
	if err != nil {
		t.Fatalf("MkdirTemp: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	sock := filepath.Join(dir, "b.sock")
	ln, err := net.ListenUnix("unix", &net.UnixAddr{Name: sock, Net: "unix"})
	if err != nil {
		t.Fatalf("ListenUnix: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })

	go func() {
		srv, err := ln.AcceptUnix()
		if err != nil {
			return
		}
		defer srv.Close()
		var nul [1]byte
		if _, err := io.ReadFull(srv, nul[:]); err != nil {
			return
		}
		line, err := readFTAuthLine(srv)
		if err != nil || !strings.HasPrefix(line, "AUTH ") {
			return
		}
		_, _ = srv.Write([]byte("OK 0123456789abcdef\r\n"))
		line, err = readFTAuthLine(srv)
		if err != nil {
			return
		}
		if strings.HasPrefix(line, "NEGOTIATE_UNIX_FD") {
			_, _ = srv.Write([]byte("AGREE_UNIX_FD\r\n"))
			line, err = readFTAuthLine(srv)
			if err != nil {
				return
			}
		}
		if strings.TrimSpace(line) != "BEGIN" {
			return
		}
		reader := &ftTestReader{uc: srv}
		defer reader.closeAll()

		var seq uint32 = 1
		reply := func(m *dbus.Message, sig string, body ...any) {
			seq++
			rep := &dbus.Message{Type: dbus.MsgReturn, ReplySerial: m.Serial, Sig: sig, Body: body}
			b, _ := rep.Marshal(seq)
			_, _ = srv.Write(b)
		}
		replyErr := func(m *dbus.Message, name, msg string) {
			seq++
			rep := &dbus.Message{Type: dbus.MsgError, ReplySerial: m.Serial, ErrorName: name, Sig: "s", Body: []any{msg}}
			b, _ := rep.Marshal(seq)
			_, _ = srv.Write(b)
		}
		for {
			m, err := dbus.ReadMessage(reader)
			if err != nil {
				return
			}
			fds := reader.takeFDs()
			closeAllFDs := func() {
				for _, fd := range fds {
					if fd >= 0 {
						_ = unix.Close(fd)
					}
				}
			}
			if m.Type == dbus.MsgCall && m.Member == "Hello" {
				closeAllFDs()
				reply(m, "s", ":1.42")
				continue
			}
			if m.Dest != DocumentsDest || m.Path != DocumentsPath || m.Interface != FileTransferInterface {
				closeAllFDs()
				replyErr(m, "org.freedesktop.DBus.Error.UnknownObject", "wrong target")
				continue
			}
			switch m.Member {
			case "StartTransfer":
				closeAllFDs()
				opts := DictToMap(m.Body[0])
				autostop := true
				if v, ok := opts["autostop"].Val.(bool); ok {
					autostop = v
				}
				state.mu.Lock()
				state.nextKey++
				key := fmt.Sprintf("transfer-key-%d", state.nextKey)
				state.transfers[key] = &fakeFTTransfer{autostop: autostop}
				state.mu.Unlock()
				reply(m, "s", key)
			case "AddFiles":
				callNum := int(state.addCallCount.Add(1))
				if m.Sig != "saha{sv}" {
					closeAllFDs()
					replyErr(m, "org.freedesktop.DBus.Error.InvalidArgs", "bad sig: "+m.Sig)
					continue
				}
				key, _ := m.Body[0].(string)
				rawHandles, _ := m.Body[1].([]any)
				if len(rawHandles) != len(fds) {
					closeAllFDs()
					replyErr(m, "org.freedesktop.DBus.Error.InvalidArgs", "handle count mismatch")
					continue
				}
				// Verify handles are exact dbus.UnixFD(0..len(batch)-1) and read via handle index.
				var batchNames []string
				badHandle := false
				for i, h := range rawHandles {
					idx, ok := h.(dbus.UnixFD)
					if !ok || int(idx) != i {
						badHandle = true
						break
					}
					fd := fds[idx]
					fds[idx] = -1
					f := os.NewFile(uintptr(fd), "ft")
					data, _ := io.ReadAll(f)
					_ = f.Close()
					batchNames = append(batchNames, "/run/user/1000/doc/"+key+"/"+string(data))
				}
				closeAllFDs()
				if badHandle {
					replyErr(m, "org.freedesktop.DBus.Error.InvalidArgs", "bad unix fd handle")
					continue
				}
				state.mu.Lock()
				tr := state.transfers[key]
				failN := state.failOnBatchN
				if tr == nil {
					state.mu.Unlock()
					replyErr(m, "org.freedesktop.DBus.Error.AccessDenied", "unknown transfer")
					continue
				}
				if failN > 0 && callNum == failN {
					state.mu.Unlock()
					replyErr(m, "org.freedesktop.DBus.Error.Failed", "simulated batch failure")
					continue
				}
				state.batchSizes = append(state.batchSizes, len(batchNames))
				tr.files = append(tr.files, batchNames...)
				state.mu.Unlock()
				reply(m, "")
			case "RetrieveFiles":
				closeAllFDs()
				key, _ := m.Body[0].(string)
				state.mu.Lock()
				tr := state.transfers[key]
				if tr == nil {
					state.mu.Unlock()
					replyErr(m, "org.freedesktop.DBus.Error.AccessDenied", "transfer closed")
					continue
				}
				files := slices.Clone(tr.files)
				if tr.autostop {
					delete(state.transfers, key)
				}
				state.mu.Unlock()
				reply(m, "as", files)
			case "StopTransfer":
				closeAllFDs()
				key, _ := m.Body[0].(string)
				state.mu.Lock()
				if _, ok := state.transfers[key]; !ok {
					state.mu.Unlock()
					replyErr(m, "org.freedesktop.DBus.Error.AccessDenied", "already stopped")
					continue
				}
				delete(state.transfers, key)
				state.mu.Unlock()
				reply(m, "")
			default:
				closeAllFDs()
				replyErr(m, "org.freedesktop.DBus.Error.UnknownMethod", m.Member)
			}
		}
	}()

	conn, err := dbus.Dial(sock, nil)
	if err != nil {
		t.Fatalf("dbus.Dial: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func TestFileTransferRoundTripAutoStopAndBatching(t *testing.T) {
	state := &fakeFTServer{}
	conn := startFakeFTBus(t, state)

	// 1. autostop=false allows RetrieveFiles followed by explicit StopTransfer.
	key, err := StartTransfer(context.Background(), conn, map[string]dbus.Variant{
		"autostop": {Sig: "b", Val: false},
		"writable": {Sig: "b", Val: false},
	})
	if err != nil || key == "" {
		t.Fatalf("StartTransfer: (%q, %v)", key, err)
	}

	tmp := t.TempDir()
	var fds []int
	var files []*os.File
	var wantPaths []string
	for i := range 20 {
		name := fmt.Sprintf("file-%02d", i)
		p := filepath.Join(tmp, name+".txt")
		if err := os.WriteFile(p, []byte(name), 0o600); err != nil {
			t.Fatal(err)
		}
		f, err := os.Open(p)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
		fds = append(fds, int(f.Fd()))
		wantPaths = append(wantPaths, "/run/user/1000/doc/"+key+"/"+name)
	}
	defer func() {
		for _, f := range files {
			_ = f.Close()
		}
	}()

	if err := AddFiles(context.Background(), conn, key, fds, nil); err != nil {
		t.Fatalf("AddFiles(20): %v", err)
	}
	// Empty fds slice must be a no-op (zero extra AddFiles calls).
	if err := AddFiles(context.Background(), conn, key, nil, nil); err != nil {
		t.Fatalf("AddFiles(nil): %v", err)
	}

	paths, err := RetrieveFiles(context.Background(), conn, key, nil)
	if err != nil {
		t.Fatalf("RetrieveFiles: %v", err)
	}
	if !slices.Equal(paths, wantPaths) {
		t.Fatalf("RetrieveFiles = %q, want %q", paths, wantPaths)
	}
	if err := StopTransfer(context.Background(), conn, key); err != nil {
		t.Fatalf("StopTransfer(autostop=false): %v", err)
	}

	state.mu.Lock()
	gotBatches := slices.Clone(state.batchSizes)
	state.mu.Unlock()
	if !slices.Equal(gotBatches, []int{16, 4}) {
		t.Fatalf("AddFiles batchSizes = %v, want [16 4]", gotBatches)
	}

	// 2. Default autostop=true closes the transfer on first RetrieveFiles; subsequent StopTransfer fails.
	key2, err := StartTransfer(context.Background(), conn, nil)
	if err != nil {
		t.Fatalf("StartTransfer(default autostop): %v", err)
	}
	if err := AddFiles(context.Background(), conn, key2, fds[:1], nil); err != nil {
		t.Fatalf("AddFiles(1): %v", err)
	}
	got2, err := RetrieveFiles(context.Background(), conn, key2, nil)
	if err != nil || len(got2) != 1 {
		t.Fatalf("RetrieveFiles(autostop=true) = (%q, %v), want 1 file", got2, err)
	}
	if err := StopTransfer(context.Background(), conn, key2); err == nil {
		t.Fatal("expected StopTransfer to fail after autostop=true RetrieveFiles")
	}
}

func TestFileTransferErrorsAndValidation(t *testing.T) {
	// Nil connection & empty key checks.
	if _, err := StartTransfer(context.Background(), nil, nil); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("StartTransfer(nil) = %v, want ErrUnavailable", err)
	}
	if err := AddFiles(context.Background(), nil, "k", []int{0}, nil); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("AddFiles(nil) = %v, want ErrUnavailable", err)
	}
	if _, err := RetrieveFiles(context.Background(), nil, "k", nil); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("RetrieveFiles(nil) = %v, want ErrUnavailable", err)
	}
	if err := StopTransfer(context.Background(), nil, "k"); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("StopTransfer(nil) = %v, want ErrUnavailable", err)
	}

	// Non-FD connection rejects AddFiles with ErrUnixFDUnsupported.
	pipeConn, _ := startFakePortalBus(t, nil)
	if err := AddFiles(context.Background(), pipeConn, "k", []int{0}, nil); !errors.Is(err, dbus.ErrUnixFDUnsupported) {
		t.Fatalf("AddFiles(non-FD) = %v, want ErrUnixFDUnsupported", err)
	}
	if err := AddFiles(context.Background(), pipeConn, "", []int{0}, nil); err == nil {
		t.Fatal("expected error for empty key in AddFiles")
	}
	if _, err := RetrieveFiles(context.Background(), pipeConn, "", nil); err == nil {
		t.Fatal("expected error for empty key in RetrieveFiles")
	}
	if err := StopTransfer(context.Background(), pipeConn, ""); err == nil {
		t.Fatal("expected error for empty key in StopTransfer")
	}

	// Pre-canceled context short-circuits before sending.
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := StartTransfer(canceled, pipeConn, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("StartTransfer(canceled) = %v, want context.Canceled", err)
	}
	if err := AddFiles(canceled, pipeConn, "k", []int{0}, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("AddFiles(canceled) = %v, want context.Canceled", err)
	}

	// Second-batch failure returns error and allows StopTransfer cleanup.
	state := &fakeFTServer{failOnBatchN: 2}
	conn := startFakeFTBus(t, state)
	key, err := StartTransfer(context.Background(), conn, nil)
	if err != nil {
		t.Fatalf("StartTransfer: %v", err)
	}
	tmp := t.TempDir()
	p := filepath.Join(tmp, "x.txt")
	if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	fds := make([]int, 17)
	for i := range fds {
		fds[i] = int(f.Fd())
	}
	if err := AddFiles(context.Background(), conn, key, fds, nil); err == nil {
		t.Fatal("expected error on 2nd batch failure")
	}
	if err := StopTransfer(context.Background(), conn, key); err != nil {
		t.Fatalf("StopTransfer after partial AddFiles failure: %v", err)
	}
}
