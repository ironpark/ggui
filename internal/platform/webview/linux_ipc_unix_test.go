//go:build unix && !js

package webview

import (
	"bytes"
	"errors"
	"io"
	"os"
	"testing"

	"golang.org/x/sys/unix"
)

func assertFDClosed(t *testing.T, fd int) {
	t.Helper()
	_, err := unix.FcntlInt(uintptr(fd), unix.F_GETFD, 0)
	if !errors.Is(err, unix.EBADF) {
		t.Fatalf("fd %d expected closed (EBADF), got err=%v", fd, err)
	}
}

func assertFDCloexec(t *testing.T, fd int) {
	t.Helper()
	flags, err := unix.FcntlInt(uintptr(fd), unix.F_GETFD, 0)
	if err != nil {
		t.Fatalf("fcntl F_GETFD(%d): %v", fd, err)
	}
	if flags&unix.FD_CLOEXEC == 0 {
		t.Fatalf("fd %d missing FD_CLOEXEC flag (flags=0x%x)", fd, flags)
	}
}

func TestUnixSocketPairSCMRightsRoundTripAndEOF(t *testing.T) {
	parent, child, err := newUnixIPCConnPair()
	if err != nil {
		t.Fatalf("newUnixIPCConnPair: %v", err)
	}
	defer parent.Close()
	defer child.Close()

	// Create two pipes (simulating a DMA-BUF plane FD and a sync_file FD) and
	// a backing SHM temp file (simulating a memfd SHM frame).
	var planePipe, syncPipe [2]int
	if err := unix.Pipe(planePipe[:]); err != nil {
		t.Fatalf("pipe plane: %v", err)
	}
	if err := unix.Pipe(syncPipe[:]); err != nil {
		_ = unix.Close(planePipe[0])
		_ = unix.Close(planePipe[1])
		t.Fatalf("pipe sync: %v", err)
	}
	unix.CloseOnExec(planePipe[0])
	unix.CloseOnExec(planePipe[1])
	unix.CloseOnExec(syncPipe[0])
	unix.CloseOnExec(syncPipe[1])

	planePayload := []byte("dmabuf-plane-0-bytes")
	syncPayload := []byte("sync-fence-ready")
	if _, err := unix.Write(planePipe[1], planePayload); err != nil {
		t.Fatalf("write plane pipe: %v", err)
	}
	if _, err := unix.Write(syncPipe[1], syncPayload); err != nil {
		t.Fatalf("write sync pipe: %v", err)
	}
	_ = unix.Close(planePipe[1])
	_ = unix.Close(syncPipe[1])

	shmFile, err := os.CreateTemp(t.TempDir(), "shm-frame-*")
	if err != nil {
		t.Fatalf("create temp shm: %v", err)
	}
	shmPixels := bytes.Repeat([]byte{0x10, 0x20, 0x30, 0xff}, 4*4)
	if _, err := shmFile.Write(shmPixels); err != nil {
		t.Fatalf("write shm file: %v", err)
	}

	errCh := make(chan error, 1)
	go func() {
		// 1. Send DMA-BUF frame carrying 2 FDs (plane + sync_file).
		dmaMsg, err := makeIPCMessage(EventFrameDMABuf, 1, IPCFrameDMABuf{
			ViewID:      10,
			BufferID:    5,
			Gen:         2,
			Width:       320,
			Height:      240,
			FourCC:      DRMFormatARGB8888,
			Planes:      []IPCPlaneMeta{{Stride: 1280, Offset: 0, Modifier: DRMFormatModLinear}},
			HasSyncFile: true,
		})
		if err != nil {
			errCh <- err
			return
		}
		sendFDs := []int{planePipe[0], syncPipe[0]}
		err = child.Send(dmaMsg, sendFDs)
		// Sender immediately closes its copies once Send returns (zero leak).
		closeFDs(sendFDs)
		if err != nil {
			errCh <- err
			return
		}

		// 2. Send a 0-FD control event interleaved between FD-bearing frames.
		titleMsg, err := makeIPCMessage(EventTitle, 2, IPCTitle{ViewID: 10, Title: "WPE Test"})
		if err != nil {
			errCh <- err
			return
		}
		if err := child.Send(titleMsg, nil); err != nil {
			errCh <- err
			return
		}

		// 3. Send SHM frame carrying 1 FD.
		shmMsg, err := makeIPCMessage(EventFrameSHM, 3, IPCFrameSHM{
			ViewID:  10,
			Seq:     1,
			Width:   4,
			Height:  4,
			Stride:  16,
			Format:  DRMFormatABGR8888,
			SHMSize: int64(len(shmPixels)),
		})
		if err != nil {
			errCh <- err
			return
		}
		shmFD := int(shmFile.Fd())
		err = child.Send(shmMsg, []int{shmFD})
		_ = shmFile.Close()
		if err != nil {
			errCh <- err
			return
		}

		// 4. Close child socket to test clean EOF detection.
		errCh <- child.Close()
	}()

	// Receive 1: DMA-BUF frame + 2 FDs.
	msg1, fds1, err := parent.Recv()
	if err != nil {
		t.Fatalf("recv 1: %v", err)
	}
	if msg1.Method != EventFrameDMABuf || len(fds1) != 2 {
		closeFDs(fds1)
		t.Fatalf("msg1 = (%s, %d fds), want frame_dmabuf + 2 fds", msg1.Method, len(fds1))
	}
	assertFDCloexec(t, fds1[0])
	assertFDCloexec(t, fds1[1])

	bufA := make([]byte, 64)
	nA, err := unix.Read(fds1[0], bufA)
	if err != nil || !bytes.Equal(bufA[:nA], planePayload) {
		t.Fatalf("plane fd readback = (%q, %v), want %q", bufA[:nA], err, planePayload)
	}
	bufB := make([]byte, 64)
	nB, err := unix.Read(fds1[1], bufB)
	if err != nil || !bytes.Equal(bufB[:nB], syncPayload) {
		t.Fatalf("sync fd readback = (%q, %v), want %q", bufB[:nB], err, syncPayload)
	}
	closeFDs(fds1)
	assertFDClosed(t, fds1[0])
	assertFDClosed(t, fds1[1])

	// Receive 2: 0-FD control event.
	msg2, fds2, err := parent.Recv()
	if err != nil {
		t.Fatalf("recv 2: %v", err)
	}
	if msg2.Method != EventTitle || len(fds2) != 0 {
		t.Fatalf("msg2 = (%s, %d fds), want title + 0 fds", msg2.Method, len(fds2))
	}
	tp, err := decodeIPCParams[IPCTitle](msg2)
	if err != nil || tp.Title != "WPE Test" {
		t.Fatalf("title params = (%+v, %v)", tp, err)
	}

	// Receive 3: SHM frame + 1 FD.
	msg3, fds3, err := parent.Recv()
	if err != nil {
		t.Fatalf("recv 3: %v", err)
	}
	if msg3.Method != EventFrameSHM || len(fds3) != 1 {
		closeFDs(fds3)
		t.Fatalf("msg3 = (%s, %d fds), want frame_shm + 1 fd", msg3.Method, len(fds3))
	}
	assertFDCloexec(t, fds3[0])
	gotRGBA, err := readSHMFDToRGBA(fds3[0], 4, 4, 16, DRMFormatABGR8888, int64(len(shmPixels)))
	if err != nil {
		t.Fatalf("readSHMFDToRGBA: %v", err)
	}
	if !bytes.Equal(gotRGBA.Pix, shmPixels) {
		t.Fatalf("shm readback mismatch")
	}
	// readSHMFDToRGBA must have closed fds3[0].
	assertFDClosed(t, fds3[0])

	// Receive 4: Clean EOF when peer closed.
	if _, fds4, err := parent.Recv(); !errors.Is(err, io.EOF) || len(fds4) != 0 {
		t.Fatalf("recv 4 = (fds=%d, err=%v), want io.EOF", len(fds4), err)
	}

	if err := <-errCh; err != nil {
		t.Fatalf("sender goroutine error: %v", err)
	}
}

func TestUnixIPCFDLeakPreventionOnProtocolError(t *testing.T) {
	parent, child, err := newUnixIPCConnPair()
	if err != nil {
		t.Fatalf("newUnixIPCConnPair: %v", err)
	}
	defer parent.Close()
	defer child.Close()

	// Send a frame declaring 1 FD for a method that expects 0 FDs (protocol error).
	// Recv must reject the frame AND close the received FD without leaking it.
	var p [2]int
	if err := unix.Pipe(p[:]); err != nil {
		t.Fatalf("pipe: %v", err)
	}
	defer unix.Close(p[1])

	msg, err := makeIPCMessage(EventTitle, 1, IPCTitle{ViewID: 1, Title: "bad"})
	if err != nil {
		t.Fatal(err)
	}
	if err := child.Send(msg, []int{p[0]}); err != nil {
		_ = unix.Close(p[0])
		t.Fatalf("send: %v", err)
	}
	_ = unix.Close(p[0])

	_, fds, err := parent.Recv()
	if err == nil {
		closeFDs(fds)
		t.Fatal("expected protocol error for unexpected FD on EventTitle")
	}
	if len(fds) != 0 {
		t.Fatalf("expected nil fds on error, got %v", fds)
	}
	// Because both sender's p[0] and receiver's received copy were closed,
	// writing to p[1] must observe EPIPE (proving zero leaked read-end FDs).
	_, werr := unix.Write(p[1], []byte("x"))
	if !errors.Is(werr, unix.EPIPE) {
		t.Fatalf("expected EPIPE proving zero leaked FDs, got err=%v", werr)
	}
}

func TestSHMFallbackUploadFDAndClose(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "shm-upload-*")
	if err != nil {
		t.Fatalf("CreateTemp: %v", err)
	}
	// 2x2 ARGB8888 (little-endian BGRA)
	bgra := []byte{
		0x30, 0x20, 0x10, 0xff, 0x60, 0x50, 0x40, 0xff,
		0x90, 0x80, 0x70, 0xff, 0xc0, 0xb0, 0xa0, 0xff,
	}
	wantRGBA := []byte{
		0x10, 0x20, 0x30, 0xff, 0x40, 0x50, 0x60, 0xff,
		0x70, 0x80, 0x90, 0xff, 0xa0, 0xb0, 0xc0, 0xff,
	}
	if _, err := f.Write(bgra); err != nil {
		_ = f.Close()
		t.Fatalf("write: %v", err)
	}
	fd, err := dupFD(int(f.Fd()))
	_ = f.Close()
	if err != nil {
		t.Fatalf("dupFD: %v", err)
	}

	surf := newSHMSurface()
	defer surf.Close()

	img, err := surf.UploadFD(fd, 2, 2, 8, DRMFormatARGB8888, int64(len(bgra)))
	if err != nil {
		t.Fatalf("UploadFD: %v", err)
	}
	// UploadFD must always close the passed FD.
	assertFDClosed(t, fd)

	snap := surf.SnapshotRGBA()
	if snap == nil || !bytes.Equal(snap.Pix, wantRGBA) {
		t.Fatalf("UploadFD snapshot mismatch:\ngot  %x\nwant %x", snap.Pix, wantRGBA)
	}
	if img == nil || img.Bounds().Dx() != 2 || img.Bounds().Dy() != 2 {
		t.Fatalf("unexpected image bounds: %v", img)
	}
}

func TestSameOSFDObjectAndRealFDClosing(t *testing.T) {
	f1, err := os.CreateTemp(t.TempDir(), "dmabuf-obj-a-*")
	if err != nil {
		t.Fatalf("CreateTemp a: %v", err)
	}
	defer f1.Close()

	f2, err := os.CreateTemp(t.TempDir(), "dmabuf-obj-b-*")
	if err != nil {
		t.Fatalf("CreateTemp b: %v", err)
	}
	defer f2.Close()

	dupA, err := dupFD(int(f1.Fd()))
	if err != nil {
		t.Fatalf("dupFD a: %v", err)
	}
	defer unix.Close(dupA)

	// Two distinct FDs pointing to the SAME underlying kernel object must compare equal.
	same, err := sameOSFDObject(int(f1.Fd()), dupA)
	if err != nil || !same {
		t.Fatalf("sameOSFDObject(f1, dupA) = (%v, %v), want (true, nil)", same, err)
	}

	// Two distinct kernel objects must be detected as disjoint.
	same, err = sameOSFDObject(int(f1.Fd()), int(f2.Fd()))
	if err != nil || same {
		t.Fatalf("sameOSFDObject(f1, f2) = (%v, %v), want (false, nil)", same, err)
	}

	// End-to-end real OS FD closing check through bufferCache.Present on both success and failure.
	imp := newFakeDMABufImporter()
	const tiledMod uint64 = 0x0100000000000001
	imp.info.Modifiers[DRMFormatARGB8888] = []uint64{DRMFormatModLinear, tiledMod}
	cache := newBufferCache(imp, nil)
	defer cache.Close()

	p0, err := dupFD(int(f1.Fd()))
	if err != nil {
		t.Fatal(err)
	}
	p1, err := dupFD(int(f1.Fd()))
	if err != nil {
		_ = unix.Close(p0)
		t.Fatal(err)
	}
	syncFD, err := dupFD(int(f2.Fd()))
	if err != nil {
		_ = unix.Close(p0)
		_ = unix.Close(p1)
		t.Fatal(err)
	}

	// Success path: two dup'd FDs of f1 (same object) + syncFD -> all 3 MUST be closed on return.
	if _, err := cache.Present(1, 1, DMABufDesc{
		Width:      16,
		Height:     16,
		FourCC:     DRMFormatARGB8888,
		SyncFileFD: syncFD,
		Planes: []DMABufPlane{
			{FD: p0, Stride: 64, Offset: 0, Modifier: tiledMod},
			{FD: p1, Stride: 16, Offset: 1024, Modifier: tiledMod},
		},
	}); err != nil {
		t.Fatalf("Present non-disjoint multi-plane: %v", err)
	}
	assertFDClosed(t, p0)
	assertFDClosed(t, p1)
	assertFDClosed(t, syncFD)

	// Failure path (disjoint real objects f1 vs f2): MUST reject and close both FDs!
	d0, err := dupFD(int(f1.Fd()))
	if err != nil {
		t.Fatal(err)
	}
	d1, err := dupFD(int(f2.Fd()))
	if err != nil {
		_ = unix.Close(d0)
		t.Fatal(err)
	}
	if _, err := cache.Present(2, 1, DMABufDesc{
		Width:      16,
		Height:     16,
		FourCC:     DRMFormatARGB8888,
		SyncFileFD: -1,
		Planes: []DMABufPlane{
			{FD: d0, Stride: 64, Offset: 0, Modifier: tiledMod},
			{FD: d1, Stride: 16, Offset: 0, Modifier: tiledMod},
		},
	}); !errors.Is(err, errDisjointDMABufPlanes) {
		t.Fatalf("Present disjoint real objects err = %v, want errDisjointDMABufPlanes", err)
	}
	assertFDClosed(t, d0)
	assertFDClosed(t, d1)
}

func TestIncrementalFDBudget(t *testing.T) {
	c := new(ipcConn)
	var all []int
	for i := 0; i <= maxIPCFrameFDs; i++ {
		fd, err := dupFD(1)
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, fd)
		err = c.collectFDs(unix.UnixRights(fd))
		if i == maxIPCFrameFDs {
			if !errors.Is(err, errIPCTooManyFDs) {
				t.Fatal(err)
			}
		} else if err != nil {
			t.Fatal(err)
		}
	}
	if len(c.pendingFDs) != 0 {
		t.Fatal("pending rights")
	}
	for _, fd := range all {
		assertFDClosed(t, fd)
	}
}

func TestUnsealedSHMRead(t *testing.T) {
	for _, n := range []int{3, 4} {
		fd, err := tempPayload(make([]byte, n))
		if err != nil {
			t.Fatal(err)
		}
		_, err = readSHMFDToRGBA(fd, 1, 1, 4, 0, 4)
		if (err == nil) != (n == 4) {
			t.Fatal(n, err)
		}
		assertFDClosed(t, fd)
	}
}

func TestSocketPairWrapFailure(t *testing.T) {
	reused := -1
	_, _, err := openSocketPair(func(fd int, _ string) (*ipcConn, error) {
		// Simulate a failing FileConn and immediate descriptor reuse.
		if err := unix.Close(fd); err != nil {
			t.Fatal(err)
		}
		var err error
		reused, err = unix.FcntlInt(1, unix.F_DUPFD_CLOEXEC, fd)
		if err != nil {
			t.Fatal(err)
		}
		return nil, io.ErrUnexpectedEOF
	})
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatal(err)
	}
	defer unix.Close(reused)
	assertFDCloexec(t, reused)
}
