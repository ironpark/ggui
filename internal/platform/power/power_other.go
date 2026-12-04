//go:build !(darwin && !ios) && !windows && !((linux && !android) || freebsd || netbsd || openbsd || dragonfly)

package power

func hasSyncRead() bool { return true }

func readSource() Source {
	return Unknown
}

func watchSource(func(Source)) func() {
	return func() {}
}

func watchEvents(func(Event)) func() {
	return func() {}
}
