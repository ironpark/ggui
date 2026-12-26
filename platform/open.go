//go:build !js

package platform

import (
	"fmt"
	"net/url"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// OpenURL hands url to the desktop: a web address opens in the default
// browser, a mailto: link in the mail client, and a file or folder path in
// the application the desktop associates with it. It returns once the
// desktop has the request, not when the application opens.
func OpenURL(url string) error {
	if url == "" || strings.HasPrefix(url, "-") {
		// The openers take a leading dash as one of their own options.
		return fmt.Errorf("platform: cannot open %q", url)
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "linux", "freebsd", "openbsd", "netbsd", "dragonfly":
		return openURLFreedesktop(url)
	default:
		return ErrUnsupported
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	// The opener exits once it has handed the request on; reap it.
	go cmd.Wait()
	return nil
}

// Reveal shows path in the desktop's file manager: selected in a Finder
// window on macOS and an Explorer window on Windows. Elsewhere it asks the
// XDG Desktop Portal (OpenURI.OpenDirectory) or file manager over D-Bus
// (freedesktop.org FileManager1) to select it, and opens the folder holding
// it when none answers. It returns once the desktop has the request.
func Reveal(path string) error {
	if path == "" || strings.HasPrefix(path, "-") || strings.ContainsRune(path, '\x00') {
		return fmt.Errorf("platform: cannot reveal %q", path)
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", "-R", abs)
	case "windows":
		return revealWindows(abs)
	case "linux", "freebsd", "openbsd", "netbsd", "dragonfly":
		return revealFreedesktop(abs)
	default:
		return ErrUnsupported
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}

// validateWindowsRevealPath rejects paths that are empty or contain quotes or
// control characters disallowed in Windows paths / shell commands.
func validateWindowsRevealPath(path string) error {
	if path == "" || strings.ContainsAny(path, "\"\r\n\x00") {
		return fmt.Errorf("platform: cannot reveal %q", path)
	}
	return nil
}

// revealFileURI formats abs as a file:// URI safe for dbus-send's array:string
// syntax, which splits array elements on literal commas.
func revealFileURI(abs string) string {
	uri := (&url.URL{Scheme: "file", Path: abs}).String()
	return strings.ReplaceAll(uri, ",", "%2C")
}
