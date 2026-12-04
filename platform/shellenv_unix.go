//go:build (darwin && !ios) || (linux && !android) || freebsd || netbsd || openbsd || dragonfly

package platform

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

const (
	shellEnvDefaultTimeout = 5 * time.Second
	shellEnvMaxOutputBytes = 2 << 20 // 2 MiB
	shellEnvWaitDelay      = 500 * time.Millisecond
)

var errShellEnvOutputLimit = errors.New("platform: shell env output exceeded limit")

func loadShellEnv() error {
	if shouldSkipLoadShellEnv(os.Getenv, isStdStreamTTY) {
		return nil
	}
	env, err := shellEnv(context.Background())
	if err != nil {
		return err
	}
	return mergeUnixShellEnv(env, os.LookupEnv, os.Setenv)
}

func isStdStreamTTY() bool {
	return isFileTTY(os.Stdout) || isFileTTY(os.Stderr)
}

func isFileTTY(f *os.File) bool {
	if f == nil {
		return false
	}
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

func shellEnv(ctx context.Context) (map[string]string, error) {
	if os.Getenv(ShellEnvVar) != "" {
		return nil, errors.New("platform: recursive shell env probe blocked")
	}

	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, shellEnvDefaultTimeout)
		defer cancel()
	}

	shellPath := os.Getenv("SHELL")
	if shellPath == "" {
		shellPath = "/bin/sh"
	}

	marker, err := randomShellEnvMarker()
	if err != nil {
		return nil, fmt.Errorf("platform: generate shell env marker: %w", err)
	}

	script := shellProbeScript(marker, runtime.GOOS == "openbsd")
	args, err := shellProbeArgs(shellPath, script)
	if err != nil {
		return nil, err
	}

	runCtx, runCancel := context.WithCancel(ctx)
	defer runCancel()

	buf := &limitedEnvBuffer{
		limit:  shellEnvMaxOutputBytes,
		cancel: runCancel,
	}

	cmd := exec.CommandContext(runCtx, shellPath, args...)
	cmd.Stdin = nil
	cmd.Stdout = buf
	cmd.Stderr = nil
	cmd.Env = append(os.Environ(), ShellEnvVar+"=1")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.WaitDelay = shellEnvWaitDelay
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}

	runErr := cmd.Run()

	if buf.overflow.Load() {
		return nil, errShellEnvOutputLimit
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, fmt.Errorf("platform: shell env probe: %w", ctxErr)
	}
	if runErr != nil && !errors.Is(runErr, exec.ErrWaitDelay) {
		var exitErr *exec.ExitError
		if errors.As(runErr, &exitErr) {
			return nil, fmt.Errorf("platform: shell env command exited with status %d", exitErr.ExitCode())
		}
		return nil, fmt.Errorf("platform: shell env command failed: %w", runErr)
	}

	return parseMarkedEnv(buf.bytes(), marker)
}

func randomShellEnvMarker() (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	return "__GGUI_ENV_" + hex.EncodeToString(raw[:]) + "__", nil
}

// limitedEnvBuffer captures up to limit bytes and cancels the command context
// if exceeded so a noisy shell profile cannot exhaust memory.
type limitedEnvBuffer struct {
	mu       sync.Mutex
	buf      bytes.Buffer
	limit    int
	cancel   context.CancelFunc
	overflow atomic.Bool
}

func (b *limitedEnvBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.overflow.Load() {
		return 0, errShellEnvOutputLimit
	}
	if b.buf.Len()+len(p) > b.limit {
		b.overflow.Store(true)
		if b.cancel != nil {
			b.cancel()
		}
		return 0, errShellEnvOutputLimit
	}
	return b.buf.Write(p)
}

func (b *limitedEnvBuffer) bytes() []byte {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]byte(nil), b.buf.Bytes()...)
}
