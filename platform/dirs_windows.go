//go:build windows

package platform

import (
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

func appDirs(id string) (Dirs, error) {
	roaming := os.Getenv("APPDATA")
	if roaming == "" || !filepath.IsAbs(roaming) {
		var err error
		roaming, err = windows.KnownFolderPath(windows.FOLDERID_RoamingAppData, 0)
		if err != nil {
			return Dirs{}, fmt.Errorf("platform: resolve APPDATA: %w", err)
		}
	}
	local := os.Getenv("LOCALAPPDATA")
	if local == "" || !filepath.IsAbs(local) {
		var err error
		local, err = windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0)
		if err != nil {
			return Dirs{}, fmt.Errorf("platform: resolve LOCALAPPDATA: %w", err)
		}
	}
	return windowsAppDirs(roaming, local, id), nil
}
