//go:build !js && !((linux && !android) || freebsd || netbsd || openbsd || dragonfly)

package platform

func openURLFreedesktop(string) error { return ErrUnsupported }

func revealFreedesktop(string) error { return ErrUnsupported }
