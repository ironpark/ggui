//go:build !darwin || ios

package openurl

// Install is a no-op on non-macOS platforms, where deep links and opened files
// arrive via command-line arguments and SingleInstance handovers.
func Install(onURL func(string), onFiles func([]string)) func() {
	return func() {}
}
