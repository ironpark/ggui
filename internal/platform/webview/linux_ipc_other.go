//go:build !unix || js

package webview

func closeOSFD(int) error { return nil }

func sameOSFDObject(fdA, fdB int) (bool, error) {
	if fdA < 0 || fdB < 0 {
		return false, errInvalidDMABufDesc
	}
	return fdA == fdB, nil
}
