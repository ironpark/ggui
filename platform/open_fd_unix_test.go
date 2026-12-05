//go:build unix && !js

package platform

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

func TestOpenPathFDFlagsAndFIFO(t *testing.T) {
	dir := t.TempDir()

	// Regular file: must open O_RDONLY|O_CLOEXEC|O_NONBLOCK (never O_PATH).
	filePath := filepath.Join(dir, "sample.txt")
	if err := os.WriteFile(filePath, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	fd, err := openPathFD(filePath)
	if err != nil {
		t.Fatalf("openPathFD(file): %v", err)
	}
	defer unix.Close(fd)

	fl, err := unix.FcntlInt(uintptr(fd), unix.F_GETFL, 0)
	if err != nil {
		t.Fatalf("F_GETFL: %v", err)
	}
	if fl&unix.O_ACCMODE != unix.O_RDONLY {
		t.Fatalf("O_ACCMODE = %#x, want O_RDONLY", fl&unix.O_ACCMODE)
	}
	if fl&unix.O_NONBLOCK == 0 {
		t.Fatalf("expected O_NONBLOCK to be set, flags=%#x", fl)
	}
	fdFlags, err := unix.FcntlInt(uintptr(fd), unix.F_GETFD, 0)
	if err != nil {
		t.Fatalf("F_GETFD: %v", err)
	}
	if fdFlags&unix.FD_CLOEXEC == 0 {
		t.Fatalf("expected FD_CLOEXEC to be set, fdFlags=%#x", fdFlags)
	}

	// Directory: must open cleanly with openPathFD.
	dfd, err := openPathFD(dir)
	if err != nil {
		t.Fatalf("openPathFD(dir): %v", err)
	}
	_ = unix.Close(dfd)

	// FIFO with no writer: must not block thanks to O_NONBLOCK.
	fifoPath := filepath.Join(dir, "pipe.fifo")
	if err := unix.Mkfifo(fifoPath, 0o600); err != nil {
		t.Fatalf("Mkfifo: %v", err)
	}
	ffd, err := openPathFD(fifoPath)
	if err != nil {
		t.Fatalf("openPathFD(fifo): %v", err)
	}
	_ = unix.Close(ffd)
}

func closeTestOOBFDs(oob []byte) {
	if len(oob) == 0 {
		return
	}
	scms, err := unix.ParseSocketControlMessage(oob)
	if err != nil {
		return
	}
	for _, scm := range scms {
		fds, err := unix.ParseUnixRights(&scm)
		if err != nil {
			continue
		}
		for _, fd := range fds {
			if fd >= 0 {
				_ = unix.Close(fd)
			}
		}
	}
}
