//go:build linux

package webview

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ironpark/ggfx"
)

// probeArg starts this program as a probe: it exits 0 when the dynamic
// loader finds the library named after it, and 1 otherwise.
const probeArg = "--webview-probe"

func init() {
	if os.Getenv(helperMarker) == "1" && len(os.Args) > 1 {
		switch os.Args[1] {
		case "--webview-helper":
			os.Unsetenv(helperMarker)
			if err := RunLinuxHelper(); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			os.Exit(0)
		case probeArg:
			os.Unsetenv(helperMarker)
			if len(os.Args) < 3 {
				os.Exit(2)
			}
			if _, err := purego.Dlopen(os.Args[2], purego.RTLD_LAZY); err != nil {
				os.Exit(1)
			}
			os.Exit(0)
		}
	}
	RegisterDefault(&linuxDriver{probe: wpeLibrariesAvailable, spawn: spawnLinuxHelper, timeout: 10 * time.Second, upload: uploadLinuxFrame, release: (*ggfx.Image).Deallocate})
}

func uploadLinuxFrame(existing *ggfx.Image, frame *image.RGBA) *ggfx.Image {
	w, h := frame.Rect.Dx(), frame.Rect.Dy()
	if w <= 0 || h <= 0 {
		return nil
	}
	if limit := ggfx.MaxImageSize(); w > limit || h > limit {
		return nil
	}
	if existing != nil {
		b := existing.Bounds()
		if b.Dx() == w && b.Dy() == h {
			existing.WritePixels(frame.Pix)
			return existing
		}
	}
	img := ggfx.NewImage(w, h)
	img.WritePixels(frame.Pix)
	return img
}

const wpeSoname = "libWPEWebKit-2.0.so.1"

// wpeLibrariesAvailable reports whether the helper would find WPE WebKit.
var wpeLibrariesAvailable = sync.OnceValue(func() bool {
	return libraryInKnownPlace(wpeSoname) || loaderFinds(wpeSoname, 5*time.Second)
})

// libraryInKnownPlace reports whether soname is in the loader's cache or in
// one of the usual library directories, without loading anything. It misses
// a library that only LD_LIBRARY_PATH, the program's run path or a loader
// set up otherwise (as on NixOS) leads to.
func libraryInKnownPlace(soname string) bool {
	cache, _ := os.ReadFile("/etc/ld.so.cache")
	if bytes.Contains(cache, []byte(soname+"\x00")) {
		return true
	}
	for _, dir := range []string{"/usr/lib", "/usr/local/lib", "/lib", "/usr/lib64", "/lib64", "/usr/lib/*-linux-gnu", "/lib/*-linux-gnu"} {
		paths, _ := filepath.Glob(dir + "/" + soname)
		for _, path := range paths {
			if st, err := os.Stat(path); err == nil && st.Mode().IsRegular() {
				return true
			}
		}
	}
	return false
}

// loaderFinds asks the dynamic loader itself whether it can load soname, by
// the same call the helper makes and in a process started as the helper is,
// so that the answer holds wherever the library is. The library is loaded in
// that process and not in this one.
func loaderFinds(soname string, timeout time.Duration) bool {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/proc/self/exe", probeArg, soname)
	cmd.Env = append(os.Environ(), helperMarker+"=1")
	return cmd.Run() == nil
}

func spawnLinuxHelper(nonce string) (linuxIPC, func(), error) {
	parent, child, err := newUnixSocketPair()
	if err != nil {
		return nil, nil, err
	}
	defer child.Close()
	cmd := exec.Command("/proc/self/exe", "--webview-helper")
	cmd.Env = append(os.Environ(), helperMarker+"=1", helperNonce+"="+nonce, fmt.Sprintf("%s=%d", HelperFDEnv, DefaultHelperFD))
	cmd.ExtraFiles = []*os.File{child}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		parent.Close()
		return nil, nil, err
	}
	go func() { _ = cmd.Wait() }()
	return parent, func() { _ = cmd.Process.Kill() }, nil
}
