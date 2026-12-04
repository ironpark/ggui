//go:build !(darwin && !ios) && !windows && !js && !((linux && !android) || freebsd || netbsd || openbsd || dragonfly)

package syspref

func hasSyncRead() bool { return true }

func readSnapshot() Snapshot {
	return Snapshot{}
}

func watch(func(Snapshot)) func() {
	return func() {}
}
