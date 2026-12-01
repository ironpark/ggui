//go:build darwin && !ios

package platform

import (
	"os"
	"path/filepath"
)

// launchAgentsDir is the user's ~/Library/LaunchAgents.
func launchAgentsDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Library", "LaunchAgents"), nil
}

func setOpenAtLogin(id string, enabled bool, args []string) error {
	dir, err := launchAgentsDir()
	if err != nil {
		return err
	}
	var data []byte
	if enabled {
		exe, err := loginExecutable()
		if err != nil {
			return err
		}
		data = launchAgent(id, exe, args...)
	}
	return setLoginFile(launchAgentPath(dir, id), data, enabled)
}

func openAtLogin(id string) (bool, error) {
	dir, err := launchAgentsDir()
	if err != nil {
		return false, err
	}
	return loginFileExists(launchAgentPath(dir, id))
}
