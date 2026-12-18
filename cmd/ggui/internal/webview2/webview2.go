// Package webview2 ships Microsoft's WebView2Loader.dll beside a Windows
// program that shows a WebView.
//
// A ggui program finds the WebView2 Runtime installed with Windows through
// WebView2Loader.dll, a small library of the WebView2 SDK that is not part of
// the Runtime: without it beside the program, the program's WebViews stay
// blank. ggui cannot link the SDK's static loader without cgo, so ggui build
// and ggui dev write the DLL next to the program instead, only for a program
// that needs it: one that calls ggui.WebView, which leaves Marker in its data.
//
// The loaders under loader/ are those of the Microsoft.Web.WebView2 NuGet
// package 1.0.2903.40, as Microsoft signed them, under the license in
// loader/LICENSE.txt, which goes beside them.
package webview2

import (
	"bufio"
	"bytes"
	"debug/pe"
	"embed"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
)

//go:embed loader/amd64/WebView2Loader.dll loader/386/WebView2Loader.dll loader/arm64/WebView2Loader.dll loader/LICENSE.txt
var loaders embed.FS

const (
	// FileName is the loader's file name, which the program looks for
	// beside its executable.
	FileName = "WebView2Loader.dll"
	// LicenseFileName is the name the loader's license is written under
	// beside it.
	LicenseFileName = "WebView2Loader.LICENSE.txt"
	// SDKVersion is the WebView2 SDK the loaders come from.
	SDKVersion = "1.0.2903.40"

	// Marker is in a program's data when the program calls ggui.WebView.
	// It must match webViewMarker in the ggui package.
	Marker = "ggui:webview2-loader:v1"
)

// The values of ggui.toml's windows.webview2_loader.
const (
	// Auto ships the loader beside a program that shows a WebView.
	Auto = "auto"
	// Always ships it beside every program.
	Always = "always"
	// Never ships it.
	Never = "never"
)

// Modes lists the values windows.webview2_loader takes.
var Modes = []string{Auto, Always, Never}

// ValidMode reports whether mode is a value of windows.webview2_loader; the
// empty string is Auto.
func ValidMode(mode string) bool {
	return mode == "" || slices.Contains(Modes, mode)
}

// Supported reports whether there is a loader for goarch.
func Supported(goarch string) bool {
	switch goarch {
	case "amd64", "386", "arm64":
		return true
	}
	return false
}

// Loader returns the loader for goarch.
func Loader(goarch string) ([]byte, error) {
	if !Supported(goarch) {
		return nil, fmt.Errorf("no %s for windows/%s", FileName, goarch)
	}
	return loaders.ReadFile("loader/" + goarch + "/" + FileName)
}

// Arch returns the GOARCH of the Windows program at path, from its PE
// header.
func Arch(path string) (string, error) {
	f, err := pe.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	switch f.Machine {
	case pe.IMAGE_FILE_MACHINE_AMD64:
		return "amd64", nil
	case pe.IMAGE_FILE_MACHINE_I386:
		return "386", nil
	case pe.IMAGE_FILE_MACHINE_ARM64:
		return "arm64", nil
	}
	return "", fmt.Errorf("%s: unknown PE machine %#x", path, f.Machine)
}

// Uses reports whether the program at path calls ggui.WebView: whether
// Marker is in it.
func Uses(path string) (bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer f.Close()
	return contains(bufio.NewReaderSize(f, 1<<20), []byte(Marker))
}

// contains reports whether r holds needle, reading it in chunks that overlap
// by len(needle)-1 bytes so that a needle across two chunks is found.
func contains(r io.Reader, needle []byte) (bool, error) {
	buf := make([]byte, 1<<20+len(needle))
	keep := 0
	for {
		n, err := io.ReadFull(r, buf[keep:])
		chunk := buf[:keep+n]
		if bytes.Contains(chunk, needle) {
			return true, nil
		}
		if err == io.EOF || err == io.ErrUnexpectedEOF {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		keep = min(len(needle)-1, len(chunk))
		copy(buf, chunk[len(chunk)-keep:])
	}
}

// Needed reports whether mode asks to ship the loader beside programs, of
// which any that calls ggui.WebView needs it under Auto.
func Needed(mode string, programs ...string) (bool, error) {
	switch mode {
	case Never:
		return false, nil
	case Always:
		return true, nil
	case "", Auto:
	default:
		return false, fmt.Errorf("windows.webview2_loader is %q; use %q, %q or %q", mode, Auto, Always, Never)
	}
	for _, p := range programs {
		ok, err := Uses(p)
		if err != nil {
			return false, err
		}
		if ok {
			return true, nil
		}
	}
	return false, nil
}

// Write writes the loader for goarch and its license into dir, and returns
// their paths. A file already holding the same bytes is left as it is.
func Write(dir, goarch string) (dll, license string, err error) {
	b, err := Loader(goarch)
	if err != nil {
		return "", "", err
	}
	lic, err := loaders.ReadFile("loader/LICENSE.txt")
	if err != nil {
		return "", "", err
	}
	dll = filepath.Join(dir, FileName)
	if err := writeFile(dll, b); err != nil {
		return "", "", err
	}
	license = filepath.Join(dir, LicenseFileName)
	if err := writeFile(license, lic); err != nil {
		return "", "", err
	}
	return dll, license, nil
}

func writeFile(path string, b []byte) error {
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, b) {
		return nil
	}
	return os.WriteFile(path, b, 0o644)
}

// PlaceBeside is Place for the program at exe and the others beside it, with
// the loader of exe's own architecture.
func PlaceBeside(mode, exe string, others ...string) ([]string, error) {
	need, err := Needed(mode, append([]string{exe}, others...)...)
	if err != nil || !need {
		return nil, err
	}
	goarch, err := Arch(exe)
	if err != nil {
		return nil, err
	}
	dll, license, err := Write(filepath.Dir(exe), goarch)
	if err != nil {
		return nil, err
	}
	return []string{dll, license}, nil
}

// Place writes the loader for goarch and its license into dir when mode and
// programs need it (see Needed), and returns the paths written, none when
// they do not.
func Place(mode, goarch, dir string, programs ...string) ([]string, error) {
	need, err := Needed(mode, programs...)
	if err != nil || !need {
		return nil, err
	}
	dll, license, err := Write(dir, goarch)
	if err != nil {
		return nil, err
	}
	return []string{dll, license}, nil
}
