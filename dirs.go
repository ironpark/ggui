package ggui

import "github.com/ironpark/ggui/platform"

// AppDirs returns the platform-standard Config, Data, Cache, and Logs
// directories for AppID(), without creating them on disk.
//
// Because AppDirs derives its directory name from AppID(), timing relative to
// App.SingleInstance matters outside a bundled or ggui-build-linked binary:
// during development (go run or go build), AppID() falls back to the running
// executable's name until SingleInstance has been called. Applications that
// store files under AppDirs() should call SingleInstance first so that
// development runs use the same directory name as release builds.
func AppDirs() (platform.Dirs, error) {
	return platform.AppDirs(AppID())
}
