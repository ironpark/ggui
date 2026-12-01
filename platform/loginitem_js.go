package platform

import "fmt"

// errNoLoginItem is what the login item calls return in a browser, which
// opens no page at login.
var errNoLoginItem = fmt.Errorf("platform: open at login in a browser: %w", ErrUnsupported)

func setOpenAtLogin(string, bool, []string) error { return errNoLoginItem }

func openAtLogin(string) (bool, error) { return false, errNoLoginItem }
