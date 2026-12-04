//go:build (linux && !android) || freebsd || netbsd || openbsd || dragonfly

package platform

import "os"

func appDirs(id string) (Dirs, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Dirs{}, err
	}
	return xdgAppDirs(os.Getenv, home, id), nil
}
