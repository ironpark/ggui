package ggui

import (
	"errors"
	"testing"

	"github.com/ironpark/ggui/platform"
)

// TestAppDirsMatchesAppID is not parallel: it mutates package-level app IDs.
func TestAppDirsMatchesAppID(t *testing.T) {
	if platform.BundleID() != "" {
		t.Skip("the test runs from a bundle, whose identifier names it")
	}

	setAppID(t, "", "com.example.ggui-dirs-test")
	got, err := AppDirs()
	if err != nil {
		if errors.Is(err, platform.ErrUnsupported) {
			t.Skip("AppDirs unsupported on this platform")
		}
		t.Fatalf("ggui.AppDirs(): %v", err)
	}
	want, err := platform.AppDirs("com.example.ggui-dirs-test")
	if err != nil {
		t.Fatalf("platform.AppDirs: %v", err)
	}
	if got != want {
		t.Errorf("ggui.AppDirs() = %+v; want %+v", got, want)
	}

	setAppID(t, "com.example.ggui-linked-id", "com.example.ggui-dirs-test")
	got, err = AppDirs()
	if err != nil {
		t.Fatalf("ggui.AppDirs() with buildID: %v", err)
	}
	want, err = platform.AppDirs("com.example.ggui-linked-id")
	if err != nil {
		t.Fatalf("platform.AppDirs with buildID: %v", err)
	}
	if got != want {
		t.Errorf("ggui.AppDirs() with buildID = %+v; want %+v", got, want)
	}
}
