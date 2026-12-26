//go:build !js

package platform

import "testing"

func TestRevealFileURIEscapesComma(t *testing.T) {
	got := revealFileURI("/tmp/a,b c.txt")
	want := "file:///tmp/a%2Cb%20c.txt"
	if got != want {
		t.Fatalf("revealFileURI = %q, want %q", got, want)
	}
}

func TestValidateWindowsRevealPath(t *testing.T) {
	for _, bad := range []string{
		"",
		`C:\tmp\a" /e,"C:\evil`,
		"C:\\tmp\\line\nbreak.txt",
		"C:\\tmp\\cr\rbreak.txt",
		"C:\\tmp\\nul\x00byte.txt",
	} {
		if err := validateWindowsRevealPath(bad); err == nil {
			t.Errorf("validateWindowsRevealPath(%q) = nil, want error", bad)
		}
	}
	for _, good := range []string{
		`C:\Users\demo\My Folder\report, 2026.pdf`,
		`C:\Temp\a&b %TEMP%\file.txt`,
	} {
		if err := validateWindowsRevealPath(good); err != nil {
			t.Errorf("validateWindowsRevealPath(%q) = %v, want nil", good, err)
		}
	}
}

func TestRevealRejectsNulByte(t *testing.T) {
	if err := Reveal("/tmp/bad\x00path"); err == nil {
		t.Fatal("Reveal accepted NUL byte path")
	}
}
