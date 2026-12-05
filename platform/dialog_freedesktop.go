//go:build (linux && !android) || freebsd || netbsd || openbsd || dragonfly

package platform

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"strings"

	"github.com/ironpark/ggui/internal/platform/portal"
)

// showDialog presents a file dialog via the XDG Desktop Portal FileChooser
// interface, falling back to zenity or kdialog when the portal or session bus
// is unavailable. It never marshals onto ggwd.RunOnMainThread because the
// portal runs out-of-process over D-Bus.
func showDialog(k dialogKind, d FileDialog, owner uintptr) ([]string, error) {
	return showDialogWithFallback(
		func() ([]string, error) {
			return portalDialog(context.Background(), k, d, portal.ParentWindow(owner))
		},
		func() ([]string, error) {
			return execDialog(k, d)
		},
	)
}

// execDialog runs the first dialog program found and returns the paths
// chosen, or ErrUnsupported where neither program is on PATH.
func execDialog(k dialogKind, d FileDialog) ([]string, error) {
	if path, err := exec.LookPath("zenity"); err == nil {
		return runDialog(path, zenityArgs(k, d))
	}
	if path, err := exec.LookPath("kdialog"); err == nil {
		return runDialog(path, kdialogArgs(k, d))
	}
	return nil, ErrUnsupported
}

// runDialog executes the program and splits its output into paths.
func runDialog(path string, args []string) ([]string, error) {
	cmd := exec.Command(path, args...)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() == 1 {
			return nil, ErrCanceled
		}
		return nil, err
	}
	var paths []string
	for line := range strings.SplitSeq(strings.TrimRight(out.String(), "\n"), "\n") {
		if line != "" {
			paths = append(paths, line)
		}
	}
	return all(paths, nil)
}
