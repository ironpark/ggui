//go:build (darwin && !ios) || (linux && !android) || freebsd || netbsd || openbsd || dragonfly

package filedrag

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ironpark/ggui/internal/platform/dbus"
	"github.com/ironpark/ggui/internal/platform/portal"
	"github.com/ironpark/ggui/platform"
	"github.com/ironpark/ggwd"
	"github.com/ironpark/ggwd/native"
	"golang.org/x/sys/unix"
)

type wlTestFTReader struct {
	uc  *net.UnixConn
	fds []int
}

func (r *wlTestFTReader) Read(p []byte) (int, error) {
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

func (r *wlTestFTReader) takeFDs() []int {
	out := append([]int(nil), r.fds...)
	r.fds = r.fds[:0]
	return out
}

func (r *wlTestFTReader) closeAll() {
	for _, fd := range r.fds {
		_ = unix.Close(fd)
	}
	r.fds = nil
}

func readWLAuthLine(c net.Conn) (string, error) {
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

type fakeWLTransfer struct {
	autostop bool
	count    int
}

type fakeWaylandFTBus struct {
	mu           sync.Mutex
	startErr     string
	failAddBatch int // 1-based batch index to fail, 0 = succeed
	stallAuth    bool
	nextKey      int
	writableOpt  bool
	autostopOpt  bool
	gotStartOpts bool
	batchSizes   []int
	totalFiles   int
	transfers    map[string]*fakeWLTransfer
	stoppedKeys  []string
	stopCh       chan string
	dialCount    atomic.Int32
	addCalls     atomic.Int32
}

func startFakeWaylandFTBus(t *testing.T, state *fakeWaylandFTBus) (string, func(context.Context) (*dbus.Conn, error)) {
	t.Helper()
	state.transfers = map[string]*fakeWLTransfer{}
	state.stopCh = make(chan string, 16)

	dir, err := os.MkdirTemp("/tmp", "wl-ft-dbus-*")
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
		for {
			srv, err := ln.AcceptUnix()
			if err != nil {
				return
			}
			go handleFakeWLFTConn(srv, state)
		}
	}()

	return sock, func(ctx context.Context) (*dbus.Conn, error) {
		state.dialCount.Add(1)
		return dbus.DialContext(ctx, sock, nil)
	}
}

func handleFakeWLFTConn(srv *net.UnixConn, state *fakeWaylandFTBus) {
	defer srv.Close()

	var nul [1]byte
	if _, err := io.ReadFull(srv, nul[:]); err != nil {
		return
	}
	line, err := readWLAuthLine(srv)
	if err != nil || !strings.HasPrefix(line, "AUTH ") {
		return
	}
	state.mu.Lock()
	stall := state.stallAuth
	state.mu.Unlock()
	if stall {
		// Hold connection open without replying to test DialContext timeout.
		_, _ = io.Copy(io.Discard, srv)
		return
	}

	_, _ = srv.Write([]byte("OK 0123456789abcdef\r\n"))
	line, err = readWLAuthLine(srv)
	if err != nil {
		return
	}
	if strings.HasPrefix(line, "NEGOTIATE_UNIX_FD") {
		_, _ = srv.Write([]byte("AGREE_UNIX_FD\r\n"))
		line, err = readWLAuthLine(srv)
		if err != nil {
			return
		}
	}
	if strings.TrimSpace(line) != "BEGIN" {
		return
	}

	reader := &wlTestFTReader{uc: srv}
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

	var ownedKeys []string
	defer func() {
		// Mirror xdg-document-portal on_peer_disconnect behavior.
		state.mu.Lock()
		for _, k := range ownedKeys {
			delete(state.transfers, k)
		}
		state.mu.Unlock()
	}()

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
			reply(m, "s", ":1.99")
			continue
		}
		if m.Dest != portal.DocumentsDest || m.Path != portal.DocumentsPath || m.Interface != portal.FileTransferInterface {
			closeAllFDs()
			replyErr(m, "org.freedesktop.DBus.Error.UnknownObject", "wrong target")
			continue
		}
		switch m.Member {
		case "StartTransfer":
			closeAllFDs()
			state.mu.Lock()
			startErr := state.startErr
			opts := portal.DictToMap(m.Body[0])
			writable := true
			if v, ok := opts["writable"].Val.(bool); ok {
				writable = v
			}
			autostop := true
			if v, ok := opts["autostop"].Val.(bool); ok {
				autostop = v
			}
			state.writableOpt = writable
			state.autostopOpt = autostop
			state.gotStartOpts = true
			if startErr != "" {
				state.mu.Unlock()
				replyErr(m, startErr, "start failed")
				continue
			}
			state.nextKey++
			key := fmt.Sprintf("portal-drag-key-%d", state.nextKey)
			state.transfers[key] = &fakeWLTransfer{autostop: autostop}
			ownedKeys = append(ownedKeys, key)
			state.mu.Unlock()
			reply(m, "s", key)
		case "AddFiles":
			callNum := int(state.addCalls.Add(1))
			key, _ := m.Body[0].(string)
			rawHandles, _ := m.Body[1].([]any)
			if len(rawHandles) != len(fds) {
				closeAllFDs()
				replyErr(m, "org.freedesktop.DBus.Error.InvalidArgs", "fd count mismatch")
				continue
			}
			state.mu.Lock()
			failBatch := state.failAddBatch
			if failBatch > 0 && callNum == failBatch {
				state.mu.Unlock()
				closeAllFDs()
				replyErr(m, "org.freedesktop.DBus.Error.Failed", "injected batch failure")
				continue
			}
			tr := state.transfers[key]
			if tr == nil {
				state.mu.Unlock()
				closeAllFDs()
				replyErr(m, "org.freedesktop.DBus.Error.AccessDenied", "Invalid transfer")
				continue
			}
			tr.count += len(fds)
			state.batchSizes = append(state.batchSizes, len(fds))
			state.totalFiles += len(fds)
			state.mu.Unlock()
			closeAllFDs()
			reply(m, "")
		case "RetrieveFiles":
			closeAllFDs()
			key, _ := m.Body[0].(string)
			state.mu.Lock()
			tr := state.transfers[key]
			if tr == nil {
				state.mu.Unlock()
				replyErr(m, "org.freedesktop.DBus.Error.AccessDenied", "Invalid transfer")
				continue
			}
			files := make([]string, tr.count)
			for i := range files {
				files[i] = fmt.Sprintf("/run/user/1000/doc/%s/file-%d", key, i)
			}
			if tr.autostop {
				delete(state.transfers, key)
			}
			state.mu.Unlock()
			reply(m, "as", files)
		case "StopTransfer":
			closeAllFDs()
			key, _ := m.Body[0].(string)
			state.mu.Lock()
			delete(state.transfers, key)
			state.stoppedKeys = append(state.stoppedKeys, key)
			state.mu.Unlock()
			select {
			case state.stopCh <- key:
			default:
			}
			reply(m, "")
		default:
			closeAllFDs()
			replyErr(m, "org.freedesktop.DBus.Error.UnknownMethod", m.Member)
		}
	}
}

func saveWaylandDragHooks(t *testing.T) {
	t.Helper()
	prevDial := dialSessionForDrag
	prevSandbox := inSandboxForDrag
	prevStart := startWaylandDragFn
	prevGrace := waylandDropGracePeriod
	resetWaylandFTBus()
	t.Cleanup(func() {
		resetWaylandFTBus()
		dialSessionForDrag = prevDial
		inSandboxForDrag = prevSandbox
		startWaylandDragFn = prevStart
		waylandDropGracePeriod = prevGrace
	})
}

func makeTempFiles(t *testing.T, n int) []string {
	t.Helper()
	dir := t.TempDir()
	paths := make([]string, n)
	for i := range n {
		p := filepath.Join(dir, fmt.Sprintf("file-%02d.txt", i))
		if err := os.WriteFile(p, []byte("hello"), 0o600); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
		paths[i] = p
	}
	return paths
}

func TestStartWaylandFileDragPreviewThenPostFinishRetrieveAndGraceStop(t *testing.T) {
	saveWaylandDragHooks(t)
	state := &fakeWaylandFTBus{}
	sock, dialFn := startFakeWaylandFTBus(t, state)
	dialSessionForDrag = dialFn
	inSandboxForDrag = func() bool { return false }
	waylandDropGracePeriod = 80 * time.Millisecond

	paths := makeTempFiles(t, 20) // > 16 to verify FD batching (16 + 4)

	var gotOffers []native.DragOffer
	var capturedEnd func(bool)
	startWaylandDragFn = func(_ *ggwd.Window, offers []native.DragOffer, onEnd func(bool)) error {
		gotOffers = offers
		capturedEnd = onEnd
		return nil
	}

	var endCalls int
	var endDropped bool
	err := startWaylandFileDrag(new(ggwd.Window), paths, func(dropped bool) {
		endCalls++
		endDropped = dropped
	})
	if err != nil {
		t.Fatalf("startWaylandFileDrag: %v", err)
	}

	if len(gotOffers) != 2 {
		t.Fatalf("len(offers) = %d, want 2: %+v", len(gotOffers), gotOffers)
	}
	key := string(gotOffers[0].Data)
	if gotOffers[0].MIME != portalFileTransferMIME || key != "portal-drag-key-1" {
		t.Fatalf("offer[0] = (%q, %q), want (%q, portal-drag-key-1)", gotOffers[0].MIME, key, portalFileTransferMIME)
	}
	if gotOffers[1].MIME != "text/uri-list" || !strings.Contains(string(gotOffers[1].Data), "file://") {
		t.Fatalf("offer[1] = (%q, %q), want text/uri-list", gotOffers[1].MIME, string(gotOffers[1].Data))
	}

	// Verify writable=false, autostop=false, and 16+4 FD batching.
	state.mu.Lock()
	if !state.gotStartOpts || state.writableOpt || state.autostopOpt {
		t.Fatalf("start opts = (got=%v writable=%v autostop=%v), want (true, false, false)",
			state.gotStartOpts, state.writableOpt, state.autostopOpt)
	}
	if len(state.batchSizes) != 2 || state.batchSizes[0] != 16 || state.batchSizes[1] != 4 || state.totalFiles != 20 {
		t.Fatalf("batches = %v (total=%d), want [16 4] (total=20)", state.batchSizes, state.totalFiles)
	}
	state.mu.Unlock()

	// Separate receiver connection simulates Client A hovering/previewing before drop.
	recvConn, err := dbus.Dial(sock, nil)
	if err != nil {
		t.Fatalf("receiver dial: %v", err)
	}
	defer recvConn.Close()

	previewFiles, err := portal.RetrieveFiles(context.Background(), recvConn, key, nil)
	if err != nil || len(previewFiles) != 20 {
		t.Fatalf("preview RetrieveFiles = (%d files, %v), want (20, nil)", len(previewFiles), err)
	}

	// Drop completes (dnd_finished -> onEnd(true)). Double call must invoke onEnd once.
	capturedEnd(true)
	capturedEnd(false)
	if endCalls != 1 || !endDropped {
		t.Fatalf("onEnd = (calls=%d dropped=%v), want (1, true)", endCalls, endDropped)
	}

	// Receiver B calls RetrieveFiles AFTER dnd_finished during the grace period: MUST succeed.
	dropFiles, err := portal.RetrieveFiles(context.Background(), recvConn, key, nil)
	if err != nil || len(dropFiles) != 20 {
		t.Fatalf("post-finish RetrieveFiles = (%d files, %v), want (20, nil)", len(dropFiles), err)
	}

	// After the grace period expires, StopTransfer must be invoked automatically.
	select {
	case stopped := <-state.stopCh:
		if stopped != key {
			t.Fatalf("stopped key = %q, want %q", stopped, key)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("expected StopTransfer after drop grace period")
	}

	// Second drag reuses the shared D-Bus connection (dialCount stays 1).
	if err := startWaylandFileDrag(new(ggwd.Window), paths[:1], nil); err != nil {
		t.Fatalf("second startWaylandFileDrag: %v", err)
	}
	if got := state.dialCount.Load(); got != 1 {
		t.Fatalf("dialCount = %d, want 1 (shared session bus connection reused)", got)
	}
	capturedEnd(false)
	select {
	case stopped := <-state.stopCh:
		if stopped != "portal-drag-key-2" {
			t.Fatalf("second drag stopped key = %q, want portal-drag-key-2", stopped)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("expected immediate StopTransfer on cancel")
	}
}

func TestStartWaylandFileDragCancelCallsStopTransfer(t *testing.T) {
	saveWaylandDragHooks(t)
	state := &fakeWaylandFTBus{}
	_, dialFn := startFakeWaylandFTBus(t, state)
	dialSessionForDrag = dialFn
	inSandboxForDrag = func() bool { return true }

	paths := makeTempFiles(t, 2)
	var capturedEnd func(bool)
	startWaylandDragFn = func(_ *ggwd.Window, _ []native.DragOffer, onEnd func(bool)) error {
		capturedEnd = onEnd
		return nil
	}

	endDropped := true
	if err := startWaylandFileDrag(new(ggwd.Window), paths, func(dropped bool) {
		endDropped = dropped
	}); err != nil {
		t.Fatalf("startWaylandFileDrag: %v", err)
	}

	capturedEnd(false)
	if endDropped {
		t.Fatal("expected dropped=false on cancel")
	}

	select {
	case stopped := <-state.stopCh:
		if stopped != "portal-drag-key-1" {
			t.Fatalf("stopped key = %q, want portal-drag-key-1", stopped)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("StopTransfer was not called after cancel")
	}
}

func TestStartWaylandFileDragFallbackHostVsSandboxAndErrorClassification(t *testing.T) {
	paths := makeTempFiles(t, 1)

	t.Run("unsandboxed host degrades to text/uri-list when FileTransfer fails", func(t *testing.T) {
		saveWaylandDragHooks(t)
		state := &fakeWaylandFTBus{startErr: "org.freedesktop.DBus.Error.ServiceUnknown"}
		_, dialFn := startFakeWaylandFTBus(t, state)
		dialSessionForDrag = dialFn
		inSandboxForDrag = func() bool { return false }

		var gotOffers []native.DragOffer
		startWaylandDragFn = func(_ *ggwd.Window, offers []native.DragOffer, onEnd func(bool)) error {
			gotOffers = offers
			onEnd(true)
			return nil
		}

		var ended bool
		if err := startWaylandFileDrag(new(ggwd.Window), paths, func(dropped bool) { ended = dropped }); err != nil {
			t.Fatalf("startWaylandFileDrag: %v", err)
		}
		if !ended {
			t.Fatal("expected onEnd(true)")
		}
		if len(gotOffers) != 1 || gotOffers[0].MIME != "text/uri-list" {
			t.Fatalf("offers = %+v, want only text/uri-list", gotOffers)
		}
	})

	t.Run("sandboxed host wraps platform.ErrUnsupported when portal is unavailable", func(t *testing.T) {
		saveWaylandDragHooks(t)
		state := &fakeWaylandFTBus{startErr: "org.freedesktop.DBus.Error.ServiceUnknown"}
		_, dialFn := startFakeWaylandFTBus(t, state)
		dialSessionForDrag = dialFn
		inSandboxForDrag = func() bool { return true }

		dragCalled := false
		startWaylandDragFn = func(_ *ggwd.Window, _ []native.DragOffer, _ func(bool)) error {
			dragCalled = true
			return nil
		}
		onEndCalls := 0
		err := startWaylandFileDrag(new(ggwd.Window), paths, func(bool) { onEndCalls++ })
		if !errors.Is(err, platform.ErrUnsupported) {
			t.Fatalf("err = %v, want wrapping platform.ErrUnsupported", err)
		}
		if dragCalled {
			t.Fatal("startWaylandDragFn must not be called when FileTransfer fails in sandbox")
		}
		if onEndCalls != 0 {
			t.Fatalf("onEnd called %d times on error, want 0", onEndCalls)
		}
	})

	t.Run("sandboxed host returns non-ErrUnsupported error for FIFO or broken symlink", func(t *testing.T) {
		saveWaylandDragHooks(t)
		state := &fakeWaylandFTBus{}
		_, dialFn := startFakeWaylandFTBus(t, state)
		dialSessionForDrag = dialFn
		inSandboxForDrag = func() bool { return true }

		dir := t.TempDir()
		fifo := filepath.Join(dir, "pipe")
		if err := unix.Mkfifo(fifo, 0o600); err != nil {
			t.Fatalf("Mkfifo: %v", err)
		}
		broken := filepath.Join(dir, "broken-link")
		if err := os.Symlink(filepath.Join(dir, "does-not-exist"), broken); err != nil {
			t.Fatalf("Symlink: %v", err)
		}

		for _, tc := range []struct {
			name string
			path string
		}{
			{"fifo", fifo},
			{"broken symlink", broken},
		} {
			t.Run(tc.name, func(t *testing.T) {
				err := startWaylandFileDrag(new(ggwd.Window), []string{tc.path}, nil)
				if err == nil {
					t.Fatalf("expected error for %s in sandbox", tc.name)
				}
				if errors.Is(err, platform.ErrUnsupported) {
					t.Fatalf("%s error must not wrap platform.ErrUnsupported: %v", tc.name, err)
				}
			})
		}
	})

	t.Run("directory and valid symlink succeed in openFileDragFD", func(t *testing.T) {
		dir := t.TempDir()
		target := filepath.Join(dir, "real.txt")
		if err := os.WriteFile(target, []byte("ok"), 0o600); err != nil {
			t.Fatal(err)
		}
		link := filepath.Join(dir, "link.txt")
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
		for _, p := range []string{dir, target, link} {
			fd, err := openFileDragFD(p)
			if err != nil {
				t.Fatalf("openFileDragFD(%q) = %v", p, err)
			}
			_ = unix.Close(fd)
		}
	})

	t.Run("partial AddFiles batch failure stops transfer and degrades on host", func(t *testing.T) {
		saveWaylandDragHooks(t)
		state := &fakeWaylandFTBus{failAddBatch: 2}
		_, dialFn := startFakeWaylandFTBus(t, state)
		dialSessionForDrag = dialFn
		inSandboxForDrag = func() bool { return false }

		many := makeTempFiles(t, 18)
		var gotOffers []native.DragOffer
		startWaylandDragFn = func(_ *ggwd.Window, offers []native.DragOffer, onEnd func(bool)) error {
			gotOffers = offers
			onEnd(true)
			return nil
		}

		if err := startWaylandFileDrag(new(ggwd.Window), many, nil); err != nil {
			t.Fatalf("startWaylandFileDrag: %v", err)
		}
		if len(gotOffers) != 1 || gotOffers[0].MIME != "text/uri-list" {
			t.Fatalf("offers = %+v, want fallback to text/uri-list only", gotOffers)
		}
		select {
		case stopped := <-state.stopCh:
			if stopped != "portal-drag-key-1" {
				t.Fatalf("partial failure stopped key = %q, want portal-drag-key-1", stopped)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("partial AddFiles failure did not call StopTransfer")
		}
	})
}

func TestStartWaylandFileDragLargePayloadAndSlowAuthTimeout(t *testing.T) {
	t.Run("Wayland allows >200 KiB URI list without X11 ChangeProperty cap", func(t *testing.T) {
		saveWaylandDragHooks(t)
		dialSessionForDrag = func(context.Context) (*dbus.Conn, error) {
			return nil, errors.New("no bus")
		}
		inSandboxForDrag = func() bool { return false }

		// > 250 KiB URI list (exceeds X11 200 KiB cap, well below Wayland 16 MiB cap).
		entry := "/" + strings.Repeat("a", 991)
		many := make([]string, 260)
		for i := range many {
			many[i] = entry
		}

		var gotSize int
		startWaylandDragFn = func(_ *ggwd.Window, offers []native.DragOffer, onEnd func(bool)) error {
			gotSize = len(offers[0].Data)
			onEnd(true)
			return nil
		}
		if err := startWaylandFileDrag(new(ggwd.Window), many, nil); err != nil {
			t.Fatalf("Wayland large URI list failed: %v", err)
		}
		if gotSize <= maxURIListBytes {
			t.Fatalf("payload size = %d, expected > %d", gotSize, maxURIListBytes)
		}
	})

	t.Run("stalling D-Bus auth respects DialContext timeout", func(t *testing.T) {
		saveWaylandDragHooks(t)
		state := &fakeWaylandFTBus{stallAuth: true}
		sock, _ := startFakeWaylandFTBus(t, state)
		dialSessionForDrag = func(ctx context.Context) (*dbus.Conn, error) {
			shortCtx, cancel := context.WithTimeout(ctx, 120*time.Millisecond)
			defer cancel()
			return dbus.DialContext(shortCtx, sock, nil)
		}
		inSandboxForDrag = func() bool { return true }

		start := time.Now()
		err := startWaylandFileDrag(new(ggwd.Window), makeTempFiles(t, 1), nil)
		elapsed := time.Since(start)
		if !errors.Is(err, platform.ErrUnsupported) {
			t.Fatalf("err = %v, want wrapping platform.ErrUnsupported", err)
		}
		if elapsed > 1500*time.Millisecond {
			t.Fatalf("stalling auth took %v, expected bounded timeout", elapsed)
		}
	})
}

func TestStartWaylandFileDragErrorMappingAndCleanup(t *testing.T) {
	paths := makeTempFiles(t, 1)
	cases := []struct {
		name      string
		nativeErr error
		wantErr   error
	}{
		{"no drag gesture", native.ErrNoDragGesture, ErrNoDragGesture},
		{"unsupported", native.ErrUnsupported, platform.ErrUnsupported},
		{"drag in progress", native.ErrDragInProgress, ErrDragInProgress},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			saveWaylandDragHooks(t)
			state := &fakeWaylandFTBus{}
			_, dialFn := startFakeWaylandFTBus(t, state)
			dialSessionForDrag = dialFn
			inSandboxForDrag = func() bool { return true }

			startWaylandDragFn = func(_ *ggwd.Window, _ []native.DragOffer, _ func(bool)) error {
				return tc.nativeErr
			}

			onEndCalls := 0
			err := startWaylandFileDrag(new(ggwd.Window), paths, func(bool) { onEndCalls++ })
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if onEndCalls != 0 {
				t.Fatalf("onEnd called %d times on error, want 0", onEndCalls)
			}
			select {
			case stopped := <-state.stopCh:
				if stopped != "portal-drag-key-1" {
					t.Fatalf("stopped key = %q, want portal-drag-key-1", stopped)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("StopTransfer was not called after StartWaylandDrag error")
			}
		})
	}
}
