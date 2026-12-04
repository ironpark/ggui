//go:build !(darwin && !ios) && !windows && !((linux && !android) || freebsd || netbsd || openbsd || dragonfly)

package platform

func preventSleep(SleepKind, string) (func(), error) {
	return nil, ErrUnsupported
}
