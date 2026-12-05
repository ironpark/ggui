//go:build !(darwin && !ios) && !windows && !js && !((linux && !android) || freebsd || netbsd || openbsd || dragonfly)

package platform

import (
	"os"
	"path/filepath"
	"strings"
)

// userAutostartDir is the user's XDG autostart directory.
func userAutostartDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return autostartDir(os.Getenv, home), nil
}

func setOpenAtLogin(id string, enabled bool, args []string) error {
	dir, err := userAutostartDir()
	if err != nil {
		return err
	}
	var data []byte
	if enabled {
		exe, err := loginExecutable()
		if err != nil {
			return err
		}
		name := strings.TrimSuffix(filepath.Base(exe), filepath.Ext(exe))
		data = autostartEntry(name, exe, args...)
	}
	return setLoginFile(autostartPath(dir, id), data, enabled)
}

func openAtLogin(id string) (bool, error) {
	dir, err := userAutostartDir()
	if err != nil {
		return false, err
	}
	return loginFileExists(autostartPath(dir, id))
}
