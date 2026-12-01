//go:build !(darwin && !ios)

package platform

// BundleID returns the bundle identifier from the Info.plist of the macOS
// application bundle the process runs from, or "" outside a bundle and on
// other platforms.
func BundleID() string { return "" }
