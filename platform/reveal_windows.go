//go:build windows

package platform

import (
	"fmt"
	"os"
	"runtime"
	"unsafe"

	"github.com/ironpark/ggui/internal/platform/win32"
	"golang.org/x/sys/windows"
)

var (
	procILCreateFromPathW          = win32.Shell32.NewProc("ILCreateFromPathW")
	procILFree                     = win32.Shell32.NewProc("ILFree")
	procSHOpenFolderAndSelectItems = win32.Shell32.NewProc("SHOpenFolderAndSelectItems")
)

// revealWindows opens Explorer selecting abs via shell32.dll's
// SHOpenFolderAndSelectItems, avoiding explorer.exe command-line parsing and
// argument injection.
func revealWindows(abs string) error {
	if err := validateWindowsRevealPath(abs); err != nil {
		return err
	}
	if _, err := os.Lstat(abs); err != nil {
		return err
	}
	errCh := make(chan error, 1)
	go func() {
		errCh <- revealWindowsSTA(abs)
	}()
	return <-errCh
}

func revealWindowsSTA(abs string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hr, _, _ := win32.ProcCoInitializeEx.Call(0, win32.CoInitApartmentThreaded)
	if uint32(hr) == win32.SOK || uint32(hr) == win32.SFalse {
		defer win32.ProcCoUninitialize.Call()
	} else if uint32(hr) != win32.RPC_E_CHANGED_MODE && win32.HResultFailed(hr) {
		return fmt.Errorf("platform: reveal: CoInitializeEx failed: 0x%08x", uint32(hr))
	}

	u16, err := windows.UTF16PtrFromString(abs)
	if err != nil {
		return fmt.Errorf("platform: reveal %q: %w", abs, err)
	}
	pidl, _, _ := procILCreateFromPathW.Call(uintptr(unsafe.Pointer(u16)))
	runtime.KeepAlive(u16)
	if pidl == 0 {
		return fmt.Errorf("platform: reveal %q: ILCreateFromPathW returned nil", abs)
	}
	defer procILFree.Call(pidl)

	// Passing cidl == 0 with a full item PIDL (Vista+) opens the parent folder
	// and selects the item without invoking explorer.exe on a command line.
	hr, _, _ = procSHOpenFolderAndSelectItems.Call(pidl, 0, 0, 0)
	if win32.HResultFailed(hr) {
		return fmt.Errorf("platform: reveal %q: SHOpenFolderAndSelectItems failed: 0x%08x", abs, uint32(hr))
	}
	return nil
}
