//go:build !((linux && !android) || freebsd || netbsd || openbsd || dragonfly)

package platform

func showDialogWithPortalParent(k dialogKind, d FileDialog, owner uintptr, _ func() (string, func())) ([]string, error) {
	return showDialog(k, d, owner)
}
