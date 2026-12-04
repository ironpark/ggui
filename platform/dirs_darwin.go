//go:build darwin && !ios

package platform

import "os"

func appDirs(id string) (Dirs, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Dirs{}, err
	}
	return darwinAppDirs(home, id), nil
}
