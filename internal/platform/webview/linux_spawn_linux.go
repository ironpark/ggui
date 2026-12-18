//go:build linux

package webview

import (
	"bytes"
	"fmt"
	"image"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"github.com/ironpark/ggfx"
)

func init() {
	if os.Getenv(helperMarker) == "1" && len(os.Args) > 1 && os.Args[1] == "--webview-helper" {
		os.Unsetenv(helperMarker)
		if err := RunLinuxHelper(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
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

var wpeLibrariesAvailable = sync.OnceValue(func() bool {
	cache, _ := os.ReadFile("/etc/ld.so.cache")
	if bytes.Contains(cache, []byte(wpeSoname+"\x00")) {
		return true
	}
	for _, dir := range []string{"/usr/lib", "/usr/local/lib", "/lib", "/usr/lib64", "/lib64", "/usr/lib/*-linux-gnu", "/lib/*-linux-gnu"} {
		paths, _ := filepath.Glob(dir + "/" + wpeSoname)
		for _, path := range paths {
			if st, err := os.Stat(path); err == nil && st.Mode().IsRegular() {
				return true
			}
		}
	}
	return false
})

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
