//go:build windows

package platform

import (
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/ironpark/ggui/internal/platform/clipimage"
	"github.com/ironpark/ggui/internal/platform/win32"
	"golang.org/x/sys/windows"
)

// The Windows clipboard is user32's. It is open to one caller at a time
// across the whole desktop, so opening it is retried briefly while another
// program holds it.

var (
	procOpenClipboard    = win32.User32.NewProc("OpenClipboard")
	procCloseClipboard   = win32.User32.NewProc("CloseClipboard")
	procEmptyClipboard   = win32.User32.NewProc("EmptyClipboard")
	procGetClipboardData = win32.User32.NewProc("GetClipboardData")
	procSetClipboardData = win32.User32.NewProc("SetClipboardData")

	procRegisterClipboardFormatW = win32.User32.NewProc("RegisterClipboardFormatW")
)

const (
	cfDIB             = 8
	cfUnicodeText     = 13
	cfDIBV5           = 17
	gmemMoveable      = 0x0002
	maxClipboardBytes = 64 << 20
)

// pngFormats are the clipboard formats apps put an image in as PNG, both
// registered by name: "PNG", which browsers, Office and the Snipping Tool
// use, and "image/png".
var pngFormats = sync.OnceValue(func() []uintptr {
	var ids []uintptr
	for _, name := range []string{"PNG", "image/png"} {
		p, err := windows.UTF16PtrFromString(name)
		if err != nil {
			continue
		}
		if id, _, _ := procRegisterClipboardFormatW.Call(uintptr(unsafe.Pointer(p))); id != 0 {
			ids = append(ids, id)
		}
	}
	return ids
})

func nativeClipboard() Clipboard { return winClipboard{} }

var clipboardMu sync.Mutex

// winClipboard is the system clipboard through user32.
type winClipboard struct{}

// open opens the clipboard, waiting up to about 100ms for another program
// to let go of it.
func open() bool {
	for range 20 {
		if r, _, _ := procOpenClipboard.Call(0); r != 0 {
			return true
		}
		time.Sleep(5 * time.Millisecond)
	}
	return false
}

func (winClipboard) Read() string {
	clipboardMu.Lock()
	defer clipboardMu.Unlock()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if !open() {
		return ""
	}
	defer procCloseClipboard.Call()
	h, _, _ := procGetClipboardData.Call(cfUnicodeText)
	if h == 0 {
		return ""
	}
	n, _, _ := win32.GlobalSize.Call(h)
	if n < 2 {
		return ""
	}
	if n > maxClipboardBytes {
		n = maxClipboardBytes
	}
	p, _, _ := win32.GlobalLock.Call(h)
	if p == 0 {
		return ""
	}
	defer win32.GlobalUnlock.Call(h)
	s := windows.UTF16ToString(unsafe.Slice(win32.Deref[uint16](p), n/2))
	// Text on the Windows clipboard ends its lines with CRLF; text fields
	// work in LF.
	return strings.ReplaceAll(s, "\r\n", "\n")
}

func (winClipboard) Write(s string) {
	s = strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\n", "\r\n")
	u, err := windows.UTF16FromString(s)
	if err != nil {
		// s holds a NUL, which the clipboard's text format cannot.
		u, _ = windows.UTF16FromString(strings.ReplaceAll(s, "\x00", ""))
	}
	clipboardMu.Lock()
	defer clipboardMu.Unlock()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if !open() {
		return
	}
	defer procCloseClipboard.Call()
	procEmptyClipboard.Call()
	size := uintptr(len(u)) * 2
	h, _, _ := win32.GlobalAlloc.Call(gmemMoveable, size)
	if h == 0 {
		return
	}
	p, _, _ := win32.GlobalLock.Call(h)
	if p == 0 {
		win32.GlobalFree.Call(h)
		return
	}
	copy(unsafe.Slice(win32.Deref[uint16](p), len(u)), u)
	win32.GlobalUnlock.Call(h)
	// On success the clipboard owns the memory; otherwise it is still ours.
	if r, _, _ := procSetClipboardData.Call(cfUnicodeText, h); r == 0 {
		win32.GlobalFree.Call(h)
	}
}

// ReadImage implements ImageClipboard: the PNG on the clipboard, or else
// its bitmap, which screenshots and most apps put there and Windows makes
// from any other bitmap format, turned into PNG. The clipboard is open only
// to copy the data out: it is closed to other programs while it is.
func (winClipboard) ReadImage() ([]byte, bool) {
	return readWindowsImage(pngFormats(), func(fn func(fetch func(uintptr) []byte)) {
		clipboardMu.Lock()
		defer clipboardMu.Unlock()
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		if !open() {
			return
		}
		defer procCloseClipboard.Call()
		fn(clipboardBytes)
	})
}

// readWindowsImage selects a PNG or DIB image from a Windows clipboard
// reader, fetching CF_DIB only if CF_DIBV5 is absent or fails to decode, so
// Windows does not synthesize both bitmaps unnecessarily.
func readWindowsImage(pngFmts []uintptr, withOpen func(func(fetch func(uintptr) []byte))) ([]byte, bool) {
	var pngData, dib []byte
	var triedDIBV5 bool
	withOpen(func(fetch func(uintptr) []byte) {
		for _, f := range pngFmts {
			if b, ok := clipimage.TrimPNG(fetch(f)); ok {
				pngData = b
				return
			}
		}
		// CF_DIBV5 keeps alpha, which CF_DIB has no place for.
		if b := fetch(cfDIBV5); b != nil {
			dib = b
			triedDIBV5 = true
			return
		}
		dib = fetch(cfDIB)
	})
	if pngData != nil {
		return pngData, true
	}
	if dib != nil {
		if b, err := clipimage.FromDIB(dib); err == nil {
			return b, true
		}
	}
	if triedDIBV5 {
		var fallback []byte
		withOpen(func(fetch func(uintptr) []byte) {
			fallback = fetch(cfDIB)
		})
		if fallback != nil {
			if b, err := clipimage.FromDIB(fallback); err == nil {
				return b, true
			}
		}
	}
	return nil, false
}

// clipboardBytes copies the data the clipboard holds in format, a format
// held in global memory, or is nil when it holds none or exceeds
// maxClipboardBytes. The clipboard is open.
func clipboardBytes(format uintptr) []byte {
	h, _, _ := procGetClipboardData.Call(format)
	if h == 0 {
		return nil
	}
	n, _, _ := win32.GlobalSize.Call(h)
	if n == 0 || n > maxClipboardBytes {
		return nil
	}
	p, _, _ := win32.GlobalLock.Call(h)
	if p == 0 {
		return nil
	}
	defer win32.GlobalUnlock.Call(h)
	return slices.Clone(unsafe.Slice(win32.Deref[byte](p), n))
}
