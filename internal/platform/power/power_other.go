//go:build !(darwin && !ios) && !windows && !((linux && !android) || freebsd || netbsd || openbsd || dragonfly)

package power

func readSource() Source {
	return Unknown
}

func watchSource(func(Source)) func() {
	return func() {}
}

func watchEvents(func(Event)) func() {
	return func() {}
}
