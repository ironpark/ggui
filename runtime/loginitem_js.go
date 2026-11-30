package runtime

import "fmt"

// errNoLoginItem is what the login item calls return in a browser, which
// opens no page at login.
var errNoLoginItem = fmt.Errorf("runtime: open at login in a browser: %w", ErrUnsupported)

func setOpenAtLogin(string, bool, []string) error { return errNoLoginItem }

func openAtLogin(string) (bool, error) { return false, errNoLoginItem }
