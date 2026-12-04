//go:build darwin && !ios

package platform

import (
	"errors"
	"fmt"
	"os"
	"syscall"
	"unsafe"

	"github.com/ebitengine/purego/objc"
	"github.com/ironpark/ggui/internal/platform/cocoa"
)

var (
	trashSelDefaultManager       = objc.RegisterName("defaultManager")
	trashSelFileURLWithPath      = objc.RegisterName("fileURLWithPath:isDirectory:")
	trashSelTrashItemAtURL       = objc.RegisterName("trashItemAtURL:resultingItemURL:error:")
	trashSelDomain               = objc.RegisterName("domain")
	trashSelCode                 = objc.RegisterName("code")
	trashSelLocalizedDescription = objc.RegisterName("localizedDescription")

	trashClassNSFileManager = objc.ID(objc.GetClass("NSFileManager"))
	trashClassNSURL         = objc.ID(objc.GetClass("NSURL"))
)

const (
	nsFileNoSuchFileError     = 4
	nsFileReadNoSuchFileError = 260
)

func moveToTrash(path string) error {
	abs, info, err := resolveTrashPath(path)
	if err != nil {
		return err
	}

	var moveErr error
	cocoa.WithAutoreleasePool(func() {
		fm := trashClassNSFileManager.Send(trashSelDefaultManager)
		url := trashClassNSURL.Send(trashSelFileURLWithPath, cocoa.String(abs), info.IsDir())

		var nsErr objc.ID
		ok := objc.Send[bool](fm, trashSelTrashItemAtURL, url, unsafe.Pointer(nil), unsafe.Pointer(&nsErr))
		if ok {
			return
		}
		if nsErr == 0 {
			moveErr = errors.New("platform: move to trash failed")
			return
		}
		domain := cocoa.GoString(nsErr.Send(trashSelDomain))
		code := objc.Send[int](nsErr, trashSelCode)
		desc := cocoa.GoString(nsErr.Send(trashSelLocalizedDescription))
		moveErr = mapCocoaTrashError(domain, code, desc)
	})
	return moveErr
}

// mapCocoaTrashError translates an NSError from NSFileManager into a Go error,
// wrapping os.ErrNotExist for missing-file Cocoa and POSIX codes.
func mapCocoaTrashError(domain string, code int, desc string) error {
	isNotExist := (domain == "NSCocoaErrorDomain" && (code == nsFileNoSuchFileError || code == nsFileReadNoSuchFileError)) ||
		(domain == "NSPOSIXErrorDomain" && code == int(syscall.ENOENT))
	if isNotExist {
		if desc != "" {
			return fmt.Errorf("platform: move to trash: %s: %w", desc, os.ErrNotExist)
		}
		return fmt.Errorf("platform: move to trash: %w", os.ErrNotExist)
	}
	if desc != "" {
		return fmt.Errorf("platform: move to trash: %s (%s code %d)", desc, domain, code)
	}
	return fmt.Errorf("platform: move to trash failed (%s code %d)", domain, code)
}
