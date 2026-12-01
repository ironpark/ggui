//go:build !(darwin && !ios) && !windows && !js

package platform

import "os"

// systemLanguages reads the POSIX environment, where Linux and the BSDs
// keep the user's languages.
func systemLanguages() []string { return posixLanguages(os.Getenv) }
