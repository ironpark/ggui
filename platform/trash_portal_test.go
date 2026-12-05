//go:build unix && !js

package platform

import (
	"context"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/ironpark/ggui/internal/platform/dbus"
	"github.com/ironpark/ggui/internal/platform/portal"
	"golang.org/x/sys/unix"
)

type testUnixFDReader struct {
	uc  *net.UnixConn
	fds []int
}

func (r *testUnixFDReader) Read(p []byte) (int, error) {
	oob := make([]byte, unix.CmsgSpace(4*16))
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

func (r *testUnixFDReader) takeFDs() []int {
	if len(r.fds) == 0 {
		return nil
	}
	out := append([]int(nil), r.fds...)
	r.fds = r.fds[:0]
	return out
}

func (r *testUnixFDReader) closeAll() {
	for _, fd := range r.fds {
		if fd >= 0 {
			_ = unix.Close(fd)
		}
	}
	r.fds = nil
}

func readTestAuthLine(c net.Conn) (string, error) {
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

// startFakeTrashPortalBus starts a real Unix-socket D-Bus daemon supporting
// NEGOTIATE_UNIX_FD and dispatches non-Hello calls to onCall.
func startFakeTrashPortalBus(t *testing.T, onCall func(m *dbus.Message, fds []int) *dbus.Message) (string, *dbus.Conn) {
	t.Helper()

	// Use /tmp so the Unix socket path never exceeds macOS's 104-byte sun_path limit.
	dir, err := os.MkdirTemp("/tmp", "dbus-*")
	if err != nil {
		t.Fatalf("MkdirTemp: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })

	sock := filepath.Join(dir, "b.sock")
	ln, err := net.ListenUnix("unix", &net.UnixAddr{Name: sock, Net: "unix"})
	if err != nil {
		t.Fatalf("ListenUnix(%q): %v", sock, err)
	}

	var (
		wg    sync.WaitGroup
		mu    sync.Mutex
		conns = map[*net.UnixConn]struct{}{}
	)

	handleConn := func(srv *net.UnixConn) {
		defer wg.Done()
		defer func() {
			mu.Lock()
			delete(conns, srv)
			mu.Unlock()
			_ = srv.Close()
		}()

		var nul [1]byte
		if _, err := io.ReadFull(srv, nul[:]); err != nil {
			return
		}
		line, err := readTestAuthLine(srv)
		if err != nil || !strings.HasPrefix(line, "AUTH ") {
			return
		}
		if _, err := srv.Write([]byte("OK 0123456789abcdef\r\n")); err != nil {
			return
		}

		line, err = readTestAuthLine(srv)
		if err != nil {
			return
		}
		if strings.HasPrefix(line, "NEGOTIATE_UNIX_FD") {
			if _, err := srv.Write([]byte("AGREE_UNIX_FD\r\n")); err != nil {
				return
			}
			line, err = readTestAuthLine(srv)
			if err != nil {
				return
			}
		}
		if strings.TrimSpace(line) != "BEGIN" {
			return
		}

		stream := &testUnixFDReader{uc: srv}
		defer stream.closeAll()

		var serial uint32 = 1
		for {
			m, err := dbus.ReadMessage(stream)
			if err != nil {
				return
			}
			fds := stream.takeFDs()
			closeFDs := func() {
				for _, fd := range fds {
					if fd >= 0 {
						_ = unix.Close(fd)
					}
				}
			}

			if m.Type == dbus.MsgCall && m.Member == "Hello" {
				closeFDs()
				serial++
				rep := &dbus.Message{
					Type:        dbus.MsgReturn,
					ReplySerial: m.Serial,
					Sig:         "s",
					Body:        []any{":1.42"},
				}
				raw, err := rep.Marshal(serial)
				if err != nil {
					return
				}
				if _, err := srv.Write(raw); err != nil {
					return
				}
				continue
			}

			var rep *dbus.Message
			if onCall != nil {
				rep = onCall(m, fds)
			}
			closeFDs()
			if rep != nil {
				if rep.ReplySerial == 0 {
					rep.ReplySerial = m.Serial
				}
				serial++
				raw, err := rep.Marshal(serial)
				if err != nil {
					return
				}
				if _, err := srv.Write(raw); err != nil {
					return
				}
			}
		}
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			srv, err := ln.AcceptUnix()
			if err != nil {
				return
			}
			mu.Lock()
			conns[srv] = struct{}{}
			mu.Unlock()
			wg.Add(1)
			go handleConn(srv)
		}
	}()

	conn, err := dbus.Dial(sock, nil)
	if err != nil {
		_ = ln.Close()
		wg.Wait()
		t.Fatalf("dbus.Dial(%q): %v", sock, err)
	}

	t.Cleanup(func() {
		_ = conn.Close()
		_ = ln.Close()
		mu.Lock()
		for c := range conns {
			_ = c.Close()
		}
		mu.Unlock()
		wg.Wait()
	})

	return sock, conn
}

func TestTrashPortalSuccessReceivesFD(t *testing.T) {
	t.Parallel()

	const wantContent = "hello xdg trash portal payload"
	var (
		gotMu      sync.Mutex
		gotContent string
		gotDest    string
		gotPath    string
		gotIface   string
		gotMember  string
		gotSig     string
	)

	_, conn := startFakeTrashPortalBus(t, func(m *dbus.Message, fds []int) *dbus.Message {
		gotMu.Lock()
		gotDest = m.Dest
		gotPath = m.Path
		gotIface = m.Interface
		gotMember = m.Member
		gotSig = m.Sig
		gotMu.Unlock()

		if len(fds) != 1 {
			t.Errorf("server received %d FDs, want 1", len(fds))
			return &dbus.Message{Type: dbus.MsgReturn, Sig: "u", Body: []any{uint32(0)}}
		}
		f := os.NewFile(uintptr(fds[0]), "portal-fd")
		fds[0] = -1
		data, err := io.ReadAll(f)
		_ = f.Close()
		if err != nil {
			t.Errorf("read received FD: %v", err)
			return &dbus.Message{Type: dbus.MsgReturn, Sig: "u", Body: []any{uint32(0)}}
		}
		gotMu.Lock()
		gotContent = string(data)
		gotMu.Unlock()

		return &dbus.Message{Type: dbus.MsgReturn, Sig: "u", Body: []any{uint32(1)}}
	})

	if !conn.SupportsUnixFD() {
		t.Fatal("SupportsUnixFD() = false, want true")
	}

	filePath := filepath.Join(t.TempDir(), "document.txt")
	if err := os.WriteFile(filePath, []byte(wantContent), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := trashPathPortalWithConn(context.Background(), conn, filePath); err != nil {
		t.Fatalf("trashPathPortalWithConn: %v", err)
	}

	gotMu.Lock()
	defer gotMu.Unlock()
	if gotDest != portal.Dest || gotPath != portal.Path || gotIface != portal.TrashInterface || gotMember != "TrashFile" || gotSig != "h" {
		t.Errorf("unexpected call header: dest=%q path=%q iface=%q member=%q sig=%q",
			gotDest, gotPath, gotIface, gotMember, gotSig)
	}
	if gotContent != wantContent {
		t.Errorf("server read FD content = %q, want %q", gotContent, wantContent)
	}
}

func TestTrashPortalFlagsDirectoryAndReadOnlyFile(t *testing.T) {
	t.Parallel()

	var (
		gotMu    sync.Mutex
		gotIsDir bool
		gotRW    bool
		gotNB    bool
	)

	_, conn := startFakeTrashPortalBus(t, func(m *dbus.Message, fds []int) *dbus.Message {
		if len(fds) != 1 {
			t.Errorf("server received %d FDs, want 1", len(fds))
			return &dbus.Message{Type: dbus.MsgReturn, Sig: "u", Body: []any{uint32(0)}}
		}
		fd := fds[0]
		fds[0] = -1
		defer unix.Close(fd)

		fl, err := unix.FcntlInt(uintptr(fd), unix.F_GETFL, 0)
		if err != nil {
			t.Errorf("F_GETFL: %v", err)
			return &dbus.Message{Type: dbus.MsgReturn, Sig: "u", Body: []any{uint32(0)}}
		}
		var st unix.Stat_t
		if err := unix.Fstat(fd, &st); err != nil {
			t.Errorf("Fstat: %v", err)
			return &dbus.Message{Type: dbus.MsgReturn, Sig: "u", Body: []any{uint32(0)}}
		}
		isDir := uint32(st.Mode)&unix.S_IFMT == unix.S_IFDIR
		gotMu.Lock()
		if isDir {
			gotIsDir = true
		} else {
			// Real xdg-desktop-portal trash.c requires writable (O_RDWR) for non-O_PATH FDs.
			if fl&unix.O_ACCMODE != unix.O_RDWR {
				gotMu.Unlock()
				return &dbus.Message{Type: dbus.MsgReturn, Sig: "u", Body: []any{uint32(0)}}
			}
			gotRW = true
			gotNB = fl&unix.O_NONBLOCK != 0
		}
		gotMu.Unlock()
		return &dbus.Message{Type: dbus.MsgReturn, Sig: "u", Body: []any{uint32(1)}}
	})

	tmp := t.TempDir()

	// 1. Writable regular file must open O_RDWR|O_NOFOLLOW|O_CLOEXEC|O_NONBLOCK.
	rwFile := filepath.Join(tmp, "writable.txt")
	if err := os.WriteFile(rwFile, []byte("rw"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := trashPathPortalWithConn(context.Background(), conn, rwFile); err != nil {
		t.Fatalf("trashPathPortalWithConn(writable file): %v", err)
	}

	// 2. Read-only regular file must NOT fall back to O_RDONLY (which sandboxed portals reject).
	roFile := filepath.Join(tmp, "readonly.txt")
	if err := os.WriteFile(roFile, []byte("read-only-bytes"), 0o444); err != nil {
		t.Fatal(err)
	}
	if os.Geteuid() != 0 {
		if err := trashPathPortalWithConn(context.Background(), conn, roFile); err == nil {
			t.Fatal("expected error opening read-only file for Trash portal without O_RDONLY fallback")
		}
	}

	// 3. Directory opens with OS-appropriate portal flags (Linux O_PATH|O_CLOEXEC, BSD/macOS O_RDONLY|O_DIRECTORY).
	subDir := filepath.Join(tmp, "folder")
	if err := os.Mkdir(subDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := trashPathPortalWithConn(context.Background(), conn, subDir); err != nil {
		t.Fatalf("trashPathPortalWithConn(dir): %v", err)
	}

	// 4. FIFO with no writer must not hang openForPortalTrash (O_NONBLOCK).
	fifoPath := filepath.Join(tmp, "pipe.fifo")
	if err := unix.Mkfifo(fifoPath, 0o600); err != nil {
		t.Fatalf("Mkfifo: %v", err)
	}
	fifoInfo, err := os.Lstat(fifoPath)
	if err != nil {
		t.Fatal(err)
	}
	if fd, err := openForPortalTrash(fifoPath, fifoInfo); err == nil {
		_ = unix.Close(fd)
	}

	gotMu.Lock()
	defer gotMu.Unlock()
	if !gotRW || !gotNB {
		t.Errorf("regular file flags: O_RDWR=%v O_NONBLOCK=%v, want true/true", gotRW, gotNB)
	}
	if !gotIsDir {
		t.Error("expected server to receive a directory FD")
	}
}

func TestTrashPortalRefusedAndErrorReplies(t *testing.T) {
	t.Parallel()

	tmp := t.TempDir()
	filePath := filepath.Join(tmp, "item.txt")
	if err := os.WriteFile(filePath, []byte("keep-on-failure"), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name      string
		reply     *dbus.Message
		wantInErr string
	}{
		{
			name:      "result 0 refused",
			reply:     &dbus.Message{Type: dbus.MsgReturn, Sig: "u", Body: []any{uint32(0)}},
			wantInErr: "portal refused to trash file",
		},
		{
			name:      "unexpected result 2",
			reply:     &dbus.Message{Type: dbus.MsgReturn, Sig: "u", Body: []any{uint32(2)}},
			wantInErr: "unexpected portal result 2",
		},
		{
			name:      "empty reply body",
			reply:     &dbus.Message{Type: dbus.MsgReturn, Sig: ""},
			wantInErr: "empty portal reply",
		},
		{
			name:      "wrong reply type",
			reply:     &dbus.Message{Type: dbus.MsgReturn, Sig: "s", Body: []any{"1"}},
			wantInErr: "unexpected portal reply type",
		},
		{
			name: "remote dbus error",
			reply: &dbus.Message{
				Type:      dbus.MsgError,
				ErrorName: "org.freedesktop.DBus.Error.AccessDenied",
				Sig:       "s",
				Body:      []any{"denied"},
			},
			wantInErr: "AccessDenied",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, conn := startFakeTrashPortalBus(t, func(m *dbus.Message, fds []int) *dbus.Message {
				return tc.reply
			})
			err := trashPathPortalWithConn(context.Background(), conn, filePath)
			if err == nil {
				t.Fatalf("trashPathPortalWithConn = nil, want error containing %q", tc.wantInErr)
			}
			if !strings.Contains(err.Error(), tc.wantInErr) {
				t.Errorf("error = %q, want substring %q", err.Error(), tc.wantInErr)
			}
			// Must never permanently delete the file on failure.
			if data, rerr := os.ReadFile(filePath); rerr != nil || string(data) != "keep-on-failure" {
				t.Fatalf("file altered or removed on portal error: data=%q err=%v", data, rerr)
			}
		})
	}

	if err := trashFilePortalWithConn(context.Background(), nil, 0); !errors.Is(err, portal.ErrUnavailable) {
		t.Errorf("trashFilePortalWithConn(nil) = %v, want ErrUnavailable", err)
	}
}

func TestTrashPortalRejectsSymlinkNeverFollowsTarget(t *testing.T) {
	t.Parallel()

	var called atomic.Bool
	_, conn := startFakeTrashPortalBus(t, func(m *dbus.Message, fds []int) *dbus.Message {
		called.Store(true)
		return &dbus.Message{Type: dbus.MsgReturn, Sig: "u", Body: []any{uint32(1)}}
	})

	tmp := t.TempDir()
	target := filepath.Join(tmp, "target.txt")
	if err := os.WriteFile(target, []byte("must-not-be-trashed"), 0o600); err != nil {
		t.Fatal(err)
	}
	liveLink := filepath.Join(tmp, "live-link")
	if err := os.Symlink(target, liveLink); err != nil {
		t.Fatal(err)
	}
	danglingLink := filepath.Join(tmp, "dangling-link")
	if err := os.Symlink(filepath.Join(tmp, "missing-target"), danglingLink); err != nil {
		t.Fatal(err)
	}
	targetDir := filepath.Join(tmp, "target-dir")
	if err := os.Mkdir(targetDir, 0o755); err != nil {
		t.Fatal(err)
	}
	dirLink := filepath.Join(tmp, "dir-link")
	if err := os.Symlink(targetDir, dirLink); err != nil {
		t.Fatal(err)
	}

	for _, link := range []string{liveLink, danglingLink, dirLink} {
		err := trashPathPortalWithConn(context.Background(), conn, link)
		if !errors.Is(err, ErrUnsupported) {
			t.Errorf("trashPathPortalWithConn(%q) = %v, want error wrapping ErrUnsupported", link, err)
		}
		if _, lerr := os.Lstat(link); lerr != nil {
			t.Errorf("symlink %q was modified or removed: %v", link, lerr)
		}
	}

	// Defense-in-depth: openForPortalTrash itself rejects symlinks and TOCTOU
	// dev/ino mismatches without passing the target FD to the portal.
	targetInfo, err := os.Lstat(target)
	if err != nil {
		t.Fatal(err)
	}
	targetDirInfo, err := os.Lstat(targetDir)
	if err != nil {
		t.Fatal(err)
	}
	if fd, err := openForPortalTrash(liveLink, targetInfo); !errors.Is(err, ErrUnsupported) {
		if fd >= 0 {
			_ = unix.Close(fd)
		}
		t.Errorf("openForPortalTrash(liveLink) = (%d, %v), want ErrUnsupported", fd, err)
	}
	if fd, err := openForPortalTrash(dirLink, targetDirInfo); !errors.Is(err, ErrUnsupported) {
		if fd >= 0 {
			_ = unix.Close(fd)
		}
		t.Errorf("openForPortalTrash(dirLink) = (%d, %v), want ErrUnsupported", fd, err)
	}
	// Simulate a parent-dir swap TOCTOU: Lstat info belongs to target, but we open another file.
	otherFile := filepath.Join(tmp, "other.txt")
	if err := os.WriteFile(otherFile, []byte("other"), 0o600); err != nil {
		t.Fatal(err)
	}
	if fd, err := openForPortalTrash(otherFile, targetInfo); err == nil || !strings.Contains(err.Error(), "changed while opening") {
		if fd >= 0 {
			_ = unix.Close(fd)
		}
		t.Errorf("openForPortalTrash(TOCTOU mismatch) = (%d, %v), want changed while opening error", fd, err)
	}

	if called.Load() {
		t.Fatal("portal TrashFile was invoked for a symlink")
	}
	if data, err := os.ReadFile(target); err != nil || string(data) != "must-not-be-trashed" {
		t.Fatalf("symlink target altered: data=%q err=%v", data, err)
	}
}

func TestTrashPortalViaSessionBusAndSandbox(t *testing.T) {
	var (
		result atomic.Uint32
		calls  atomic.Int32
	)
	result.Store(1)

	sock, _ := startFakeTrashPortalBus(t, func(m *dbus.Message, fds []int) *dbus.Message {
		calls.Add(1)
		return &dbus.Message{Type: dbus.MsgReturn, Sig: "u", Body: []any{result.Load()}}
	})

	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:path="+sock)

	tmp := t.TempDir()
	f := filepath.Join(tmp, "via-session.txt")
	if err := os.WriteFile(f, []byte("session-bus"), 0o600); err != nil {
		t.Fatal(err)
	}
	fInfo, err := os.Lstat(f)
	if err != nil {
		t.Fatal(err)
	}
	if err := trashFilePortal(f, fInfo); err != nil {
		t.Fatalf("trashFilePortal: %v", err)
	}
	if calls.Load() != 1 {
		t.Fatalf("portal call count = %d, want 1", calls.Load())
	}

	// On freedesktop Unix platforms, verify MoveToTrash checks portal.InSandbox()
	// BEFORE direct XDG_DATA_HOME/Trash moves and refuses to fall back on failure.
	if runtime.GOOS == "darwin" {
		return
	}

	xdgData := filepath.Join(tmp, "sandbox-xdg-data")
	t.Setenv("XDG_DATA_HOME", xdgData)
	prevInSandbox := trashInSandbox
	trashInSandbox = func() bool { return true }
	t.Cleanup(func() { trashInSandbox = prevInSandbox })

	if err := MoveToTrash(f); err != nil {
		t.Fatalf("MoveToTrash(sandbox regular file): %v", err)
	}
	if calls.Load() != 2 {
		t.Fatalf("sandbox MoveToTrash did not invoke portal (calls=%d, want 2)", calls.Load())
	}
	if _, err := os.Stat(filepath.Join(xdgData, "Trash")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("sandbox MoveToTrash created private XDG_DATA_HOME/Trash dir: err=%v", err)
	}

	// Symlink in sandbox must return ErrUnsupported and never invoke portal.
	link := filepath.Join(tmp, "sandbox-link")
	if err := os.Symlink(f, link); err != nil {
		t.Fatal(err)
	}
	if err := MoveToTrash(link); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("MoveToTrash(sandbox symlink) = %v, want ErrUnsupported", err)
	}
	if calls.Load() != 2 {
		t.Fatalf("sandbox MoveToTrash(symlink) invoked portal (calls=%d, want 2)", calls.Load())
	}

	// Portal refusal in sandbox must return error and NOT fall back to XDG_DATA_HOME/Trash.
	result.Store(0)
	if err := MoveToTrash(f); err == nil {
		t.Fatal("MoveToTrash(sandbox refusal) = nil, want error")
	}
	if _, err := os.Stat(filepath.Join(xdgData, "Trash")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("sandbox refusal fell back to XDG_DATA_HOME/Trash: err=%v", err)
	}
	if _, err := os.Lstat(f); err != nil {
		t.Fatalf("file disappeared after sandbox portal refusal: %v", err)
	}
}
