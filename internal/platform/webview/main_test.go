package webview

import (
	"os"
	"testing"
)

// TestMain is the package's only one. Each platform says how its tests run
// in runPlatformTests: on the calling goroutine where nothing else is needed
// (main_other_test.go), or beside a main thread that pumps the platform's
// run loop where a live backend needs one.
func TestMain(m *testing.M) { os.Exit(runPlatformTests(m)) }
