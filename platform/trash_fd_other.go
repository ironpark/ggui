//go:build unix && !js && !(linux && !android)

package platform

import "golang.org/x/sys/unix"

// openDirForPortalTrash opens a directory without following symlinks on
// non-Linux Unix systems (BSDs and macOS, which lack Linux O_PATH).
func openDirForPortalTrash(abs string) (int, error) {
	return openNoFollow(abs, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC)
}
