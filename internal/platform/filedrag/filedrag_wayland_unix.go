//go:build (darwin && !ios) || (linux && !android) || freebsd || netbsd || openbsd || dragonfly

package filedrag

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/ironpark/ggui/internal/platform/dbus"
	"github.com/ironpark/ggui/internal/platform/platerr"
	"github.com/ironpark/ggui/internal/platform/portal"
	"github.com/ironpark/ggwd"
	"github.com/ironpark/ggwd/native"
	"golang.org/x/sys/unix"
)

const (
	portalFileTransferMIME     = "application/vnd.portal.filetransfer"
	waylandFileTransferTimeout = 1 * time.Second
	waylandStopTransferTimeout = 500 * time.Millisecond
	// maxWaylandURIListBytes caps the Wayland text/uri-list payload streamed
	// over wl_data_source.send pipes, matching ggwd's 16 MiB pipe buffer limit.
	maxWaylandURIListBytes = 16 << 20
)

// Injectable hooks and tuning knobs for unit tests.
var (
	dialSessionForDrag = func(ctx context.Context) (*dbus.Conn, error) {
		return dbus.DialSessionContext(ctx, nil)
	}
	inSandboxForDrag       = portal.InSandbox
	startWaylandDragFn     = native.StartWaylandDrag
	waylandDropGracePeriod = 10 * time.Second

	waylandFTBusMu   sync.Mutex
	waylandFTBusConn *dbus.Conn
)

func getWaylandFTConn(ctx context.Context) (*dbus.Conn, error) {
	waylandFTBusMu.Lock()
	if c := waylandFTBusConn; c != nil && c.Err() == nil {
		waylandFTBusMu.Unlock()
		return c, nil
	}
	waylandFTBusMu.Unlock()

	c, err := dialSessionForDrag(ctx)
	if err != nil {
		return nil, err
	}

	waylandFTBusMu.Lock()
	if existing := waylandFTBusConn; existing != nil && existing.Err() == nil {
		waylandFTBusMu.Unlock()
		_ = c.Close()
		return existing, nil
	}
	waylandFTBusConn = c
	waylandFTBusMu.Unlock()
	return c, nil
}

func invalidateWaylandFTConn(c *dbus.Conn) {
	if c == nil {
		return
	}
	waylandFTBusMu.Lock()
	if waylandFTBusConn == c {
		waylandFTBusConn = nil
	}
	waylandFTBusMu.Unlock()
}

func resetWaylandFTBus() {
	waylandFTBusMu.Lock()
	c := waylandFTBusConn
	waylandFTBusConn = nil
	waylandFTBusMu.Unlock()
	if c != nil {
		_ = c.Close()
	}
}

func startWaylandFileDrag(nw *ggwd.Window, paths []string, onEnd func(dropped bool)) error {
	if nw == nil {
		return platerr.ErrNotRunning
	}
	uriPayload, err := encodeURIListLimit(paths, maxWaylandURIListBytes)
	if err != nil {
		return err
	}

	ftConn, ftKey, ftErr := startPortalFileTransfer(paths)
	if ftErr != nil && inSandboxForDrag() {
		if portal.IsUnavailable(ftErr) || errors.Is(ftErr, dbus.ErrUnixFDUnsupported) {
			return fmt.Errorf("filedrag: portal file transfer: %w: %w", platerr.ErrUnsupported, ftErr)
		}
		return fmt.Errorf("filedrag: portal file transfer: %w", ftErr)
	}

	offers := make([]native.DragOffer, 0, 2)
	if ftConn != nil && ftKey != "" {
		offers = append(offers, native.DragOffer{
			MIME: portalFileTransferMIME,
			Data: []byte(ftKey),
		})
	}
	offers = append(offers, native.DragOffer{
		MIME: "text/uri-list",
		Data: uriPayload,
	})

	var stopOnce sync.Once
	scheduleStop := func(delay time.Duration) {
		stopOnce.Do(func() {
			if ftConn == nil || ftKey == "" {
				return
			}
			if delay <= 0 {
				go stopPortalTransferAsync(ftConn, ftKey)
				return
			}
			time.AfterFunc(delay, func() {
				stopPortalTransferAsync(ftConn, ftKey)
			})
		})
	}

	var endOnce sync.Once
	wrappedEnd := func(dropped bool) {
		endOnce.Do(func() {
			if dropped {
				// Keep the transfer key alive briefly after dnd_finished so
				// receivers that call RetrieveFiles asynchronously after
				// wl_data_offer.finish do not hit Invalid transfer.
				scheduleStop(waylandDropGracePeriod)
			} else {
				scheduleStop(0)
			}
			if onEnd != nil {
				onEnd(dropped)
			}
		})
	}

	if err := startWaylandDragFn(nw, offers, wrappedEnd); err != nil {
		scheduleStop(0)
		switch {
		case errors.Is(err, native.ErrNoDragGesture):
			return ErrNoDragGesture
		case errors.Is(err, native.ErrUnsupported):
			return platerr.ErrUnsupported
		case errors.Is(err, native.ErrDragInProgress):
			return ErrDragInProgress
		default:
			return fmt.Errorf("filedrag: wayland start drag: %w", err)
		}
	}
	return nil
}

// startPortalFileTransfer initiates a read-only FileTransfer session on
// org.freedesktop.portal.Documents over a shared session D-Bus connection and
// attaches all paths in batches of at most portal.FileTransferMaxFDsPerCall so
// open FDs remain bounded.
//
// autostop is set to false (matching KDE KUrlMimeData) because a single static
// transfer key is offered for every wl_data_source.send during the drag: hover
// or preview reads must not invalidate the key before the final drop target
// calls RetrieveFiles. Cleanup is performed via explicit StopTransfer.
func startPortalFileTransfer(paths []string) (*dbus.Conn, string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), waylandFileTransferTimeout)
	defer cancel()

	conn, err := getWaylandFTConn(ctx)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %w", portal.ErrUnavailable, err)
	}

	startOpts := map[string]dbus.Variant{
		"writable": {Sig: "b", Val: false},
		"autostop": {Sig: "b", Val: false},
	}
	key, err := portal.StartTransfer(ctx, conn, startOpts)
	if err != nil && conn.Err() != nil {
		// Cached shared connection died; reconnect once within the same budget.
		invalidateWaylandFTConn(conn)
		conn, err = getWaylandFTConn(ctx)
		if err != nil {
			return nil, "", fmt.Errorf("%w: %w", portal.ErrUnavailable, err)
		}
		key, err = portal.StartTransfer(ctx, conn, startOpts)
	}
	if err != nil {
		if conn.Err() != nil {
			invalidateWaylandFTConn(conn)
		}
		return nil, "", err
	}

	for off := 0; off < len(paths); off += portal.FileTransferMaxFDsPerCall {
		end := min(off+portal.FileTransferMaxFDsPerCall, len(paths))
		batch := paths[off:end]
		fds, openErr := openFileDragBatch(batch)
		if openErr != nil {
			go stopPortalTransferAsync(conn, key)
			return nil, "", openErr
		}
		addErr := portal.AddFiles(ctx, conn, key, fds, nil)
		closeFDs(fds)
		if addErr != nil {
			if conn.Err() != nil {
				invalidateWaylandFTConn(conn)
			}
			go stopPortalTransferAsync(conn, key)
			return nil, "", addErr
		}
	}

	return conn, key, nil
}

func stopPortalTransferAsync(conn *dbus.Conn, key string) {
	if conn == nil || key == "" || conn.Err() != nil {
		return
	}
	stopCtx, cancel := context.WithTimeout(context.Background(), waylandStopTransferTimeout)
	defer cancel()
	_ = portal.StopTransfer(stopCtx, conn, key)
}

func openFileDragBatch(paths []string) ([]int, error) {
	fds := make([]int, 0, len(paths))
	for _, p := range paths {
		fd, err := openFileDragFD(p)
		if err != nil {
			closeFDs(fds)
			return nil, err
		}
		fds = append(fds, fd)
	}
	return fds, nil
}

// openFileDragFD opens a regular file or directory read-only for
// org.freedesktop.portal.FileTransfer.AddFiles.
//
// Pre-open Stat rejects FIFOs, sockets, and device nodes before calling open
// (preventing driver side effects on device nodes and avoiding portal batch
// rejection on non-regular entries) while following valid symlinks consistently
// with GTK's FileTransfer portal integration. O_RDONLY|O_CLOEXEC|O_NONBLOCK
// works across host Linux, Flatpak, Snap (which rejects O_PATH), and BSDs.
// Post-open Fstat verifies device/inode identity and file type against TOCTOU.
func openFileDragFD(path string) (int, error) {
	var st unix.Stat_t
	for {
		err := unix.Stat(path, &st)
		if errors.Is(err, unix.EINTR) {
			continue
		}
		if err != nil {
			return -1, err
		}
		break
	}
	mode := st.Mode & unix.S_IFMT
	if mode != unix.S_IFREG && mode != unix.S_IFDIR {
		return -1, fmt.Errorf("filedrag: unsupported file type for portal transfer: %s", path)
	}

	var fd int
	for {
		var err error
		fd, err = unix.Open(path, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_NONBLOCK, 0)
		if errors.Is(err, unix.EINTR) {
			continue
		}
		if err != nil {
			return -1, err
		}
		break
	}

	var fst unix.Stat_t
	for {
		err := unix.Fstat(fd, &fst)
		if errors.Is(err, unix.EINTR) {
			continue
		}
		if err != nil {
			_ = unix.Close(fd)
			return -1, err
		}
		break
	}
	fmode := fst.Mode & unix.S_IFMT
	if (fmode != unix.S_IFREG && fmode != unix.S_IFDIR) || fst.Dev != st.Dev || fst.Ino != st.Ino {
		_ = unix.Close(fd)
		return -1, fmt.Errorf("filedrag: file changed during portal open: %s", path)
	}
	return fd, nil
}

func closeFDs(fds []int) {
	for _, fd := range fds {
		if fd >= 0 {
			_ = unix.Close(fd)
		}
	}
}
